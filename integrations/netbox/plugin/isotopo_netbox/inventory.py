"""Generate the same bounded, permission-filtered input for publish and read."""

import hashlib
import json
from pathlib import Path

from django.conf import settings
from django.contrib.contenttypes.models import ContentType
from django.core.exceptions import ImproperlyConfigured
from dcim.models import Cable, CableTermination, Device, DeviceRole, Interface, Rack, Site
from ipam.models import VLAN
from netbox.plugins.utils import get_plugin_config


def root():
    path = Path(get_plugin_config("isotopo_netbox", "directory"))
    if not path.is_absolute():
        raise ImproperlyConfigured("Choose a private absolute directory.")
    return path


def visible(model, user, **filters):
    return model.objects.restrict(user, "view").filter(**filters).order_by("pk")


def bounded(rows, limit=10000):
    result = list(rows[:limit + 1])
    if len(result) > limit:
        raise ValueError("Scope too large")
    return result


def inventory(user, kind, pk):
    if not user.is_authenticated or not user.is_active or kind not in ("site", "rack"):
        return
    racks = []
    if kind == "rack":
        rack = visible(Rack, user, pk=pk).values("id", "name", "site_id").first()
        if not rack:
            return
        racks = [{"id": pk, "name": rack["name"], "site": rack["site_id"]}]
        site_id = rack["site_id"]
    else:
        site_id = pk
    site = visible(Site, user, pk=site_id).values("id", "name").first()
    if not site:
        return
    devices = visible(Device, user, site_id=site_id)
    if racks:
        devices = devices.filter(rack_id=pk)
    devices = bounded(devices.values("id", "name", "role_id"), 40)
    if not devices:
        return
    roles = dict(visible(DeviceRole, user, pk__in=[d["role_id"] for d in devices]).values_list("id", "slug"))
    for device in devices:
        role = roles.get(device.pop("role_id"))
        if role:
            device["role"] = {"slug": role}
        device["site"] = site_id
        if racks:
            device["rack"] = pk

    # Project only the fields used by the drawing. Never follow related
    # objects through unfiltered display strings, addresses or custom fields.
    interfaces = visible(Interface, user, device_id__in=[d["id"] for d in devices])
    ports = bounded(interfaces.values("id", "name", "device_id", "untagged_vlan_id"))
    ids = {p["id"] for p in ports}
    tags = {}
    memberships = interfaces.filter(tagged_vlans__isnull=False).values_list("id", "tagged_vlans__id")
    for port_id, vlan_id in bounded(memberships.order_by("id", "tagged_vlans__id")):
        tags.setdefault(port_id, []).append(vlan_id)
    vlan_ids = {p["untagged_vlan_id"] for p in ports} | {v for values in tags.values() for v in values}
    vlans = bounded(visible(VLAN, user, pk__in=vlan_ids).values("id", "name", "vid"))
    allowed = {v["id"] for v in vlans}
    for port in ports:
        port["device"] = port.pop("device_id")
        vlan = port.pop("untagged_vlan_id")
        if vlan in allowed:
            port["untagged_vlan"] = vlan
        port["tagged_vlans"] = [v for v in tags.get(port["id"], []) if v in allowed]

    # Only exact point-to-point cables with both ends visible can enter the snapshot.
    iface = ContentType.objects.get_for_model(Interface).pk
    candidates = CableTermination.objects.filter(termination_type_id=iface, termination_id__in=ids)
    cables = bounded(visible(Cable, user, pk__in=candidates.values("cable_id")).values("id", "label"))
    ends = {}
    terms = CableTermination.objects.filter(cable_id__in=[c["id"] for c in cables])
    for cable, side, model, port in bounded(terms.values_list(
        "cable_id", "cable_end", "termination_type_id", "termination_id"
    ), 20000):
        ends.setdefault(cable, []).append((side, model, port))
    physical = []
    for cable in cables:
        pair = ends.get(cable["id"], [])
        if len(pair) != 2 or {side for side, _, _ in pair} != {"A", "B"}:
            continue
        if all(model == iface and port in ids for _, model, port in pair):
            for side, _, port in pair:
                cable[side.lower() + "_terminations"] = [{"object_type": "dcim.interface", "object_id": port}]
            physical.append(cable)
    if len(devices) + len(vlans) > 40:
        raise ValueError("More than 40 devices and VLANs. Select a smaller scope.")
    return dict(version=settings.VERSION, complete=True, sites=[site], racks=racks, locations=[],
                devices=devices, interfaces=ports, cables=physical, vlans=vlans, addresses=[])


def snapshot(user, kind, pk):
    data = inventory(user, kind, pk)
    if not data:
        return None, None
    encoded = json.dumps(data, sort_keys=True).encode()
    return hashlib.sha256(encoded).hexdigest(), data
