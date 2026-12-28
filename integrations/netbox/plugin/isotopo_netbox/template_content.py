from django.urls import reverse
from django.utils.html import format_html
from netbox.plugins.templates import PluginTemplateExtension


class OpenTopology(PluginTemplateExtension):
    models = ["dcim.site", "dcim.rack"]

    def buttons(self):
        obj = self.context["object"]
        url = reverse("plugins:isotopo_netbox:diagram", args=[obj._meta.model_name, obj.pk])
        return format_html('<a class="btn btn-outline-primary" href="{}">Topology</a>', url)


template_extensions = [OpenTopology]
