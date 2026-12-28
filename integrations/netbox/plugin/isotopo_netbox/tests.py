"""Run with NetBox's Django test runner and the local importer and CLI."""

import json
import os
from tempfile import TemporaryDirectory
from unittest import skipUnless

from django.conf import settings
from django.contrib.auth import get_user_model
from django.contrib.contenttypes.models import ContentType
from django.core.management import call_command
from django.test import Client, TestCase
from django.urls import reverse
from dcim.models import Cable, Device, DeviceRole, DeviceType, Interface, Manufacturer, Rack, Site
from ipam.models import VLAN
from users.models import ObjectPermission

from .inventory import snapshot


@skipUnless(os.environ.get("ISOTOPO_IMPORTER") and os.environ.get("ISOTOPO_BINARY"), "local CLI required")
class TopologyTest(TestCase):
    def user(self, name, devices):
        viewer = get_user_model().objects.create_user(username=name)
        for model, constraints in (
            (Site, {"pk": self.site.pk}), (Rack, {"pk": self.rack.pk}),
            (Device, {"pk__in": [d.pk for d in devices]}), (Interface, None), (DeviceRole, None),
            (Cable, None), (VLAN, {"pk": self.vlan.pk}),
        ):
            perm = ObjectPermission.objects.create(
                name=f"{name} {model.__name__}", actions=["view"], constraints=constraints,
            )
            perm.object_types.add(ContentType.objects.get_for_model(model))
            viewer.object_permissions.add(perm)
        client = Client()
        client.force_login(viewer, backend="netbox.authentication.ObjectPermissionBackend")
        return viewer, client

    def test_scoped_snapshots(self):
        self.site = Site.objects.create(name="West", slug="west")
        self.rack = Rack.objects.create(name="Compute", site=self.site)
        role = DeviceRole.objects.create(name="Server", slug="server")
        switch = DeviceRole.objects.create(name="Access", slug="access-switch")
        vendor = Manufacturer.objects.create(name="Example", slug="example")
        model = DeviceType.objects.create(manufacturer=vendor, model="Server", slug="server")
        self.vlan = VLAN.objects.create(name="Workloads", vid=10)
        secret = VLAN.objects.create(name="Restricted VLAN", vid=81)

        def device(name):
            return Device.objects.create(name=name, site=self.site, rack=self.rack,
                                         role=switch if name == "Access B" else role, device_type=model)

        def port(device, name):
            return Interface.objects.create(name=name, type="1000base-t", mode="tagged", device=device, untagged_vlan=self.vlan)

        a, b, hidden = map(device, ("Access B", "Build 02", "Restricted server"))
        p, q = port(a, "B08"), port(b, "eth0")
        p.tagged_vlans.add(secret)
        cable = Cable.objects.create(label="C17", a_terminations=[p], b_terminations=[q])
        Cable.objects.create(label="C99", a_terminations=[port(a, "B09")],
                             b_terminations=[port(hidden, "eth1")])
        full, engineer = self.user("engineer", [a, b, hidden])
        limited, operator = self.user("operator", [a, b])

        with TemporaryDirectory() as directory, self.settings(PLUGINS_CONFIG={
            **settings.PLUGINS_CONFIG, "isotopo_netbox": {"directory": directory},
        }):
            for kind, obj in [("site", self.site), ("rack", self.rack)]:
                scope = [kind, obj.pk]
                page = reverse("plugins:isotopo_netbox:diagram", args=scope)
                self.assertContains(operator.get(obj.get_absolute_url()), page)
                self.assertContains(operator.get(page), "No diagram")
                for user, client in [(full, engineer), (limited, operator)]:
                    revision, body = snapshot(user, *scope)
                    self.assertEqual([v["vid"] for v in body["vlans"]], [10])
                    self.assertEqual(len(body["cables"]), 2 if user == full else 1)
                    call_command("publish_topology", kind, str(obj.pk), viewer=user.username,
                                 importer=os.environ["ISOTOPO_IMPORTER"], binary=os.environ["ISOTOPO_BINARY"])
                    self.assertContains(client.get(page), "Download project")
                    for layer in ("physical", "logical"):
                        for suffix in ("-top.svg", "-iso.svg", ".isotopo.json"):
                            url = reverse("plugins:isotopo_netbox:download", args=[*scope, revision, layer + suffix])
                            response = client.get(url)
                            self.assertEqual(response.status_code, 200)
                            self.assertIn("no-store", response["Cache-Control"])
                            data = b"".join(response.streaming_content)
                            if user == full:
                                self.assertIn(b"Restricted server", data)
                                denied = operator.get(url)
                                self.assertEqual(denied.status_code, 404)
                                self.assertIn("no-store", denied["Cache-Control"])
                            else:
                                self.assertNotIn(b"Restricted server", data)
                                self.assertNotIn(b"C99", data)
                            self.assertNotIn(b"Restricted VLAN", data)
                            if suffix.endswith("json"):
                                self.assertIn("attachment", response["Content-Disposition"])
                                source = json.loads(data)["source"]
                                self.assertEqual("C17" in source, layer == "physical")
                                self.assertEqual("VLAN 10" in source, layer == "logical")
                                if layer == "logical":
                                    scene = json.loads(source)["nodes"]["scene"]
                                    self.assertEqual(len(scene["connectors"]), 3 if user == full else 2)
                self.assertEqual(operator.get(reverse("plugins:isotopo_netbox:download",
                                                       args=[*scope, revision, "inventory.json"])).status_code, 404)
            Cable.objects.filter(pk=cable.pk).update(label="C18")
            self.assertEqual(operator.get(url).status_code, 404)
            self.assertContains(operator.get(page), "No diagram")
            limited.object_permissions.clear()
            self.assertEqual(operator.get(page).status_code, 404)
