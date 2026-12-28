from netbox.plugins import PluginConfig


class TopologyConfig(PluginConfig):
    name = "isotopo_netbox"
    verbose_name = "iso-topology"
    version = "0.1.0a1"
    base_url = "iso-topology"
    min_version = "4.7.8"
    max_version = "4.7.8"
    required_settings = ["directory"]


config = TopologyConfig
