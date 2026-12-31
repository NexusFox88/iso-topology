"""Generate a local fixture without providers, access keys or an apply."""
from pathlib import Path
import sys

root = Path(sys.argv[1])
if sys.argv[2] not in ("east", "west"):
    raise SystemExit("Select east or west")
(root / "zone" / "inner").mkdir(parents=True)
(root / "zone" / "inner" / "main.tf").write_text('''
resource "terraform_data" "gateway" {
  input = "gateway"
}
output "target" {
  value = terraform_data.gateway.output
}
''')
(root / "zone" / "main.tf").write_text('''
module "subnet" {
  source = "./inner"
}
resource "terraform_data" "service" {
  input = module.subnet.target
}
output "target" {
  value = terraform_data.service.output
}
''')
(root / "main.tf").write_text('''
module "east" {
  source = "./zone"
}
module "west" {
  source = "./zone"
}
resource "terraform_data" "load_balancer" {
  input = module.%s.target
}
resource "terraform_data" "backend" {
  count = 55
  input = terraform_data.load_balancer.output
}
''' % sys.argv[2])
