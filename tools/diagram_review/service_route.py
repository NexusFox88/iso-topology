"""Map one selector-based TCP Service to a Deployment template in a small manifest."""

import base64
import sys
from pathlib import Path

import yaml

ICONS = {"Service": "svc.svg", "Deployment": "deploy.svg"}
ICON_DIR = Path(__file__).with_name("kubernetes")


def service_route(resources):
    services = [r for r in resources if r["kind"] == "Service"]
    if len(services) != 1:
        raise ValueError("expected exactly one Service")
    service = services[0]
    spec = service["spec"]
    ns = service["metadata"].get("namespace", "default")
    selector = spec.get("selector")
    if not selector or len(spec["ports"]) != 1:
        raise ValueError("expected a non-empty selector and one port")
    port = spec["ports"][0]
    target = port.get("targetPort", port["port"])
    if type(target) is not int or port.get("protocol", "TCP") != "TCP":
        raise ValueError("this example requires a numeric TCP target port")

    matches = []
    for item in resources:
        if (
            item["kind"] != "Deployment"
            or item["metadata"].get("namespace", "default") != ns
        ):
            continue
        template = item["spec"]["template"]
        labels = template["metadata"].get("labels", {})
        if all(labels.get(k) == v for k, v in selector.items()):
            matches.append(item)
    if len(matches) != 1:
        raise ValueError(
            f"selector in {ns} matched {len(matches)} Deployments, expected one"
        )
    deployment = matches[0]
    containers = deployment["spec"]["template"]["spec"]["containers"]
    if not any(
        p["containerPort"] == target and p.get("protocol", "TCP") == "TCP"
        for c in containers
        for p in c.get("ports", [])
    ):
        raise ValueError(f"manifest has no declared TCP container port {target}")

    def part(resource, number):
        kind = resource["kind"]
        icon = ICONS.get(kind)
        if not icon:
            raise ValueError(f"missing icon mapping for {kind}")
        data = (ICON_DIR / icon).read_bytes()
        name = resource["metadata"]["name"]
        return dict(
            id=kind.lower(),
            shape="rectangle",
            icon="data:image/svg+xml;base64," + base64.b64encode(data).decode("ascii"),
            label=f"{kind}\n{ns}/{name}\nTCP {number}",
            geom=dict(w=220, d=180, h=26),
        )

    parts = [part(service, port["port"]), part(deployment, target)]
    link = {"from": "service", "to": "deployment", "arrow": "triangle"}
    return {"nodes": {"scene": dict(shape="composite", parts=parts, connectors=[link])}}


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit("usage: python3 service_route.py manifest.yaml")
    try:
        docs = yaml.safe_load_all(Path(sys.argv[1]).read_text(encoding="utf-8"))
        print(
            yaml.safe_dump(service_route([doc for doc in docs if doc]), sort_keys=False)
        )
    except (OSError, KeyError, TypeError, ValueError, yaml.YAMLError) as exc:
        sys.exit(f"Cannot draw this route: {exc}")
