from pathlib import Path
import unittest
from unittest.mock import patch

import yaml

from service_route import ICONS, service_route


class ServiceRouteTest(unittest.TestCase):
    def setUp(self):
        self.deploy, self.service = yaml.safe_load_all(
            Path(__file__).with_name("deployment.yaml").read_text()
        )
        self.docs = [self.service, self.deploy]

    def test_subset_and_namespace(self):
        self.deploy["spec"]["template"]["metadata"]["labels"]["env"] = "prod"
        other = dict(self.deploy, metadata=dict(name="checkout", namespace="staging"))
        scene = service_route(self.docs + [other])["nodes"]["scene"]
        self.assertEqual(
            [part["label"] for part in scene["parts"]],
            [
                "Service\ndefault/ingress\nTCP 80",
                "Deployment\ndefault/checkout\nTCP 8080",
            ],
        )
        self.assertEqual(
            scene["connectors"],
            [{"from": "service", "to": "deployment", "arrow": "triangle"}],
        )

    def test_no_match(self):
        self.service["spec"]["selector"]["app"] = "other"
        with self.assertRaisesRegex(ValueError, "matched 0"):
            service_route(self.docs)

    def test_multiple_matches(self):
        second = dict(self.deploy, metadata=dict(name="canary"))
        with self.assertRaisesRegex(ValueError, "matched 2"):
            service_route(self.docs + [second])

    def test_inconclusive_port(self):
        self.service["spec"]["ports"][0]["targetPort"] = 8888
        with self.assertRaisesRegex(ValueError, "no declared TCP"):
            service_route(self.docs)

    def test_missing_icon(self):
        with (
            patch.dict(ICONS, {"Service": None}),
            self.assertRaisesRegex(ValueError, "missing icon"),
        ):
            service_route(self.docs)
