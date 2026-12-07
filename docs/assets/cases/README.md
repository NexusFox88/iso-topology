# Task-specific editorial examples

These are authored iso-topology JSON sources, rendered by the normal product.
They are teaching proposals, not diagrams of a community member's deployment.

| Case | Reader's question | Visual decision | Source of the question |
| --- | --- | --- | --- |
| Azure runtime + deployment | Does private outbound access also cover inbound access and CI? | Separate runtime and build views; blue inbound, teal outbound; endpoint subnet platforms | [Azure review](https://www.reddit.com/r/AZURE/comments/1wcvtz7/built_a_secure_azure_web_app_with_private/) |
| AWS iso + top | Which components share an availability-zone failure boundary? | Same graph and authored styles in two projections; original AWS icons and separate zone platforms | [AZ questions](https://www.reddit.com/r/aws/comments/1976hyr/) |
| Commerce migration | How do we explain the transition, not only the destination, to leadership? | Current / canary / target; warm existing system, green new capability; stable positions | [Roadmap discussion](https://www.reddit.com/r/EnterpriseArchitect/comments/1sq0p2x/templates_for_target_architectures_and_roadmapping/) |

Cloud-service behavior is linked to primary vendor documentation in the articles.
The Azure symbols are generic built-in glyphs, not official Azure icon assets.
The AWS ALB/ECS SVGs are embedded unchanged from `tools/aws-example/icons/`;
see its provenance and license notes. AWS owns those assets.

Regenerate from the repository root:

```bash
go run ./tools/gen-doc-images -review tmp/case-review
go test ./tools/gen-doc-images
go test ./tests/integration -run 'Test(Iso|Plan)DocumentationRoutingBenchmarks' -count=1
```

The maintained image manifest checks provenance, visible connector strokes and
arrowheads at 320/576/1600px. Inspect text and composition separately. At narrow
phone width, use the linked full SVG for detailed service labels. New cases
record their initial bend counts; they are not claimed routing improvements.

Use one case family per article. The Chinese translation shares its English
article's figures. Projection comparisons and migration stages intentionally
share content within their family. Keep older published assets available for
existing links, but do not reuse them as generic illustrations in new articles.
