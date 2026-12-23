# EKS placement plates

The four Studio projects in docs/assets/eks own the platform, worker and pod geometry.
Use the isometric view. Vertical stacks intentionally share footprints. Keep the six
worker positions fixed across all scenes. Run go run ./tools/gen-doc-images from the
repository root to rebuild the plain SVG files.

The figures add dashed Availability Zone boundaries, traffic, counts and headings.
Use the original [AWS architecture package](https://aws.amazon.com/architecture/icons/)
from July 31, 2026. The EKS service icon is read directly from the verified archive
member. The ALB icon uses the same package via tools/aws-example/icons. Use AWS
artwork according to its terms. Do not commit the package.

From an empty scratch directory, run the following with HERE pointing to this folder.
Use resvg 0.47.0 with Helvetica Neue and Menlo, Python 3.11+ and ffmpeg with libx264.

    python3 "$HERE/compose.py" /path/to/Icon-package_07312026.zip
    python3 "$HERE/film.py"

Review all five PNGs and the 25-second film before copying them into docs/assets/eks.
Check both failed stacks, the placement transition, surviving counts and caption timing.
Refresh manifest.json with the SHA-256 of each reviewed asset and run check.py with jq.
The jq test derives local Kubernetes-shaped fixtures from the Studio coordinates.

The two targets projects are separate, fully routed diagrams. Their SVG and PNG
files come directly from gen-doc-images. Keep all twelve IP targets in both views
and remove only the four A connections. The CLI review in check.py checks the
surviving routes. The routing benchmarks also check bends and visibility.

Run `python3 "$HERE/trace.py"` in a fresh scratch directory after generating the
native targets images. It follows the SVG data-route coordinates for each request.
Check that B3 stays fixed across the cut at 6 s and only A loses its paths.
Copy trace.mp4 to docs/assets/eks and refresh its digest in manifest.json.
