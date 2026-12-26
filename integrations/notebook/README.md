# Trace a cable in Jupyter

Install the wheel into your kernel environment and run `python -m playwright install chromium` once.
Use a trusted CLI built from this checkout. Set `ISOTOPO_BINARY` to its absolute path before starting Jupyter.
To build a wheel locally run `python -m build --wheel integrations/notebook`.

Put [the office project](../../docs/assets/office-network/office-network.isotopo.json) next to your notebook.

```python
from iso_topology_notebook import render

plan = render("office-network.isotopo.json", "top")
display(plan)
print([edge for edge in plan.connections if edge[1].startswith("build.")])
display(render("office-network.isotopo.json"))
```

Run the cells again after editing. `plan.save_project("copy.isotopo.json")` writes the
original bytes of that snapshot to a **new** file. The notebook stores PNG outputs, so
readers can see the wiring even without the kernel or trusted HTML. Share the project
separately if they need to edit it. Clear the outputs before sharing a sensitive diagram.
