from django.http import FileResponse, HttpResponse
from django.shortcuts import render
from django.views.decorators.cache import never_cache
from django.views.decorators.http import require_safe

from .inventory import root, snapshot

LAYERS = {"physical": "Physical cables", "logical": "VLAN membership"}
VIEWS = {"top": "Plan", "iso": "Isometric"}
FILES = {f"{layer}-{view}.svg" for layer in LAYERS for view in VIEWS}
FILES.update(f"{layer}.isotopo.json" for layer in LAYERS)


@never_cache
@require_safe
def diagram(request, kind, pk):
    try:
        revision, data = snapshot(request.user, kind, pk)
    except ValueError:
        return HttpResponse("Scope too large. Use the offline importer.", status=422)
    if not revision:
        return HttpResponse(status=404)
    layer = request.GET.get("layer", "physical")
    view = request.GET.get("view", "top")
    if layer not in LAYERS or view not in VIEWS:
        return HttpResponse(status=404)
    return render(request, "isotopo_netbox/diagram.html", {
        "kind": kind, "pk": pk, "revision": revision,
        "scope": (data["racks"] or data["sites"])[0]["name"],
        "origin": f"dcim:{kind}",
        "published": (root() / revision).is_dir(),
        "title": LAYERS[layer], "projection": VIEWS[view],
        "layers": LAYERS, "views": VIEWS, "layer": layer, "view": view,
        "image": f"{layer}-{view}.svg", "project": f"{layer}.isotopo.json",
    })


@never_cache
@require_safe
def download(request, kind, pk, revision, filename):
    if filename not in FILES:
        return HttpResponse(status=404)
    try:
        current, _ = snapshot(request.user, kind, pk)
        if not current or current != revision:
            return HttpResponse(status=404)
        stream = (root() / current / filename).open("rb")
    except (OSError, ValueError):
        return HttpResponse(status=404)
    response = FileResponse(stream, as_attachment=filename.endswith(".json"), filename=filename)
    response["X-Content-Type-Options"] = "nosniff"
    response["Content-Security-Policy"] = "sandbox; default-src 'none'; img-src data:; style-src 'unsafe-inline'"
    return response
