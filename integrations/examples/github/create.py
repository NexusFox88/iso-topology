"""Create a standalone repository with one editable project and two checked views."""

import shutil
import sys
from pathlib import Path

from update import update

here = Path(__file__).resolve().parent
source = here.parents[2] / "docs/assets/office-network/office-network.isotopo.json"
target = Path(sys.argv[1]).resolve()
target.mkdir(parents=True, exist_ok=False)
workflow = target / ".github/workflows"
workflow.mkdir(parents=True)
shutil.copyfile(here / "README.md.in", target / "README.md")
shutil.copyfile(here / "update.py", target / "update.py")
shutil.copyfile(here.parents[2] / "LICENSE", target / "LICENSE")
shutil.copyfile(here / "check.yml", workflow / "diagrams.yml")
shutil.copyfile(source, target / "office.isotopo.json")
update(target, False)
