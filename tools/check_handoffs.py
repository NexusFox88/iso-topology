"""Verify the downloadable handoffs against the renderer and the input files."""
import io
import json
import os
from pathlib import Path
import subprocess
import tempfile
import zipfile
from xml.etree import ElementTree as ET

ROOT = Path(__file__).resolve().parents[1]
ASSETS = ROOT / "docs/assets/handoffs"


def extract(name, dest, folder=ASSETS):
    with zipfile.ZipFile(folder / (name + ".zip")) as bundle:
        for info in bundle.infolist():
            assert info.filename == Path(info.filename).name
            assert info.file_size < 8 << 20
        bundle.extractall(dest)


def check_deck(folder, name, count):
    assert (folder / "slides.json").read_bytes() == (ROOT / "integrations/export" / (name + ".json")).read_bytes()
    with zipfile.ZipFile(io.BytesIO((folder / (name + ".pptx")).read_bytes())) as deck:
        for i in range(1, count + 1):
            slide = deck.read(f"ppt/slides/slide{i}.xml")
            assert b"<p:pic>" in slide and slide.count(b"<a:t>") >= 2
            assert b".svg" in deck.read(f"ppt/notesSlides/notesSlide{i}.xml")


def check(temp):
    def run(*args):
        subprocess.run([cli, *args], check=True, cwd=temp)

    cli = temp / ("isotopo.exe" if os.name == "nt" else "isotopo")
    # Match the source build used for these downloads even in a tagged checkout.
    subprocess.run(["go", "build", "-buildvcs=false", "-o", cli, "./cmd/isotopo"], cwd=ROOT, check=True)
    for case, spec in [("rack", "rack-briefing"), ("aws", "aws-briefing"),
                       ("cache", "cache-change"), ("netbox", "netbox-racks"),
                       ("pay", "payment-views")]:
        extract(spec, temp / case)
    # Check the packaged data with the local binary. Do not execute downloaded scripts.
    handoff = temp / "handoff"
    extract("handoff", handoff, ASSETS.parent / "read-routing")
    run("verify", "handoff/studio.isotopo.json", "handoff/proposed.isotopo.json",
        "--expect", "handoff/expected.json")
    saved = json.loads((handoff / "studio.isotopo.json").read_bytes())
    proposed = json.loads((handoff / "proposed.isotopo.json").read_bytes())
    assert saved["layout_state"] == proposed["layout_state"]
    assert saved["layout_state"]["positions"]["reports"]["locked"]
    assert "label: Insights" in proposed["source"]

    # Compare directed connections, including multiplicity, independently of projection.
    def edges(svg):
        return sorted((e.get("data-from"), e.get("data-to")) for e in ET.parse(svg).iter() if e.get("data-from"))

    plates = ASSETS.parent / "plates"
    plan = ASSETS.parent / "solutions/aws-dual-az-plan.svg"
    expected = edges(plan)
    assert ("api_b", "db") in expected
    assert [src for src, dst in expected if dst == "standby"] == ["db"]
    for projection, reference in (("iso", plates / "aws-dual-az.svg"), ("top", plan)):
        run("render", "--projection", projection, plates / "aws-dual-az.isotopo.json", projection)
        assert edges(temp / projection / "topology.svg") == edges(reference) == expected

    check_deck(temp / "aws", "aws", 2)
    check_deck(temp / "rack", "rack", 3)
    for name in ("rack","aws"):
        for item in ("slides.json", name + ".pptx"):
            (temp / name / item).unlink()
    assert (temp / "pay/payments.yaml").read_bytes() == (ROOT / "docs/assets/checkout-views/payments.yaml").read_bytes()
    (temp / "pay/payments.yaml").unlink()
    run("network", "render", ROOT / "network/testdata/office.yaml", "rack",
        "--failure", "device:access_a", "--move", "C17", "access_a:A08", "access_b:B08", "--check")
    run("network", "render", "netbox/current.network.yaml", "racks")
    for p in (temp / "racks").iterdir():
        name = "racks.html" if p.name == "index.html" else p.name
        assert (temp / "netbox" / name).read_bytes() == p.read_bytes(), name
    run("bundle", ROOT / "docs/assets/plates/aws-dual-az.isotopo.json", "aws", "--check")
    pay = ROOT / "docs/assets/checkout-views"
    run("design", pay / "payments.yaml", "design")
    run("bundle", "design/project.isotopo.json", "pay", "--views", pay / "views.yaml", "--check")
    run("verify", "cache/before.isotopo.json", "cache/proposed.isotopo.json", "--expect", "cache/ticket.json")
    run("drift", "cache/proposed.isotopo.json", "cache/bindings.yaml",
        "--kubernetes", "cache/cluster.yaml", "--terraform", "cache/values.json")
    for state in ("before", "proposed"):
        run("design", "--width", "1600", f"cache/{state}.yaml", state)
        assert (temp / state / "topology.svg").read_bytes() == (temp / "cache" / (state + ".svg")).read_bytes()


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as work:
        check(Path(work))
