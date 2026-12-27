# View a site or rack in NetBox

**Local preview for NetBox Community 4.7.8 only.** Open a site or rack and choose **Topology**. Follow a cable in Plan or switch to the isometric view. Choose **Show VLAN membership** to see the explicit tagged and untagged relationships. **Download project** saves the current layer for Studio. Editing the download does not change NetBox.

If a device, cable or permission changes, an old download URL may return 404. Open the site or rack again. If it has no matching diagram, ask an administrator to publish the current inventory.

## Install on a test instance

From this repository, install the integration dependencies and build the standalone importer and Python wheel.

```sh
npm ci --prefix integrations --ignore-scripts
node integrations/netbox/build.mjs dist/netbox
python -m pip wheel --no-deps integrations/netbox/plugin -w dist
```

Install the wheel into NetBox's virtual environment. Put the importer, Node 20+ and matching bridge-enabled CLI on the publishing host. Configure NetBox, preserving any other installed plugins. Use a dedicated directory outside static and media roots. Only administrators publishing diagrams and the NetBox service should have filesystem access.

```python
PLUGINS = ["isotopo_netbox"]
PLUGINS_CONFIG = {
    "isotopo_netbox": {"directory": "/srv/netbox-private/topologies"},
}
```

Run `python manage.py check` in the NetBox environment and restart the application. The plugin adds no database tables. To remove it, remove the configuration entries, restart, then uninstall the wheel. Protect or retire generated files separately.

## Publish a view

From the NetBox environment, run the following with the numeric site ID, an existing viewer's username and absolute file paths. Use `rack` and a rack ID for a rack page. Node must be on the publishing user's PATH.

```sh
python manage.py publish_topology site 1 --viewer operator \
  --importer /srv/tools/netbox/import.mjs --binary /srv/tools/isotopo
```

The command reads the objects visible to the named viewer. Run it once for each distinct scope of access and again after inventory changes. Every page, image and download request recalculates the signed-in user's visible inventory. Only an exact match can open the prebuilt files. Keep access to the artifact directory private and bypass shared caching on the plugin routes.

Each view supports up to 40 devices and VLANs combined, 10,000 interfaces and 10,000 explicit tagged memberships. It includes only point-to-point interface cables with both endpoints visible. IP addresses, implicit VLAN ranges, patch-panel paths and custom fields are omitted. The diagram is a snapshot. It does not trace live traffic.

For other server versions, use the standalone NetBox importer with a scoped export. Run `node import.mjs --file snapshot.json output` in the importer directory. Review the output before sharing it.
