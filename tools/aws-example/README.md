# AWS example assets

The diagram uses AWS architecture icons from the July 2026 package linked by
[AWS Architecture Icons](https://aws.amazon.com/architecture/icons/).
The original SVGs are stored in `icons/`; `icons/provenance.json` records their
SHA-256 hashes and the source package. AWS owns these icons. They are third-party
assets, not covered by this repository's source-code license.

The YAML embeds the original SVG bytes so exported projects are self-contained.
Service colors come from those assets. White surfaces, neutral sides and gray
connectors keep the icons visually distinct. The isometric bases are our own
presentation, not an AWS reference-architecture template.

This example describes an application flow, not a deployment's subnets or
security boundaries. Its second revision adds SQS between the API and worker,
preserving existing node positions.

To reproduce both revisions and check the saved-project round trip:

```sh
python3 tools/aws-example/build.py --output tmp/aws-example-review
```

Use `--write` to refresh the published source, SVGs and projects; `--check`
compares them with a fresh run. PNG exports and image provenance are maintained
by `go run ./tools/gen-doc-images -review tmp/docs-images`. The docs gate runs
both checks. Review the 320, 576 and 1600px images before publication.
