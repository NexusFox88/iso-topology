# Build an input adapter example and check its output

Unpack the offline adapter archive. Use Node 22 and a trusted local
`isotopo` with bridge protocol 1. Run from the directory containing
`cli.js` and `rules.cjs`.

```sh
export ISOTOPO_BINARY=/absolute/path/to/isotopo
node author/check.mjs shop-build
```

Open `shop-build/shop.isotopo.json` in Studio. The arrow from API to DB
records a Compose dependency. It does not establish network reachability.
Compare `pass.json`, `violation.json` and `unknown.json`. The exposure fact
comes from the inventory declaration in `author/rule.json`. Without that
fact, the rule cannot decide whether the database is private.

To build this archive from a public checkout, run `npm ci --prefix integrations --ignore-scripts`
and `node integrations/extensions/build.mjs dist/extensions`. The resulting
folder includes its YAML reader and licenses. The exercise does not need
a package registry, private repository or publishing key at runtime.

## Make a contribution

1. Copy `author/input.yaml` and `author/rule.json`. Use a small synthetic
   snapshot with no credentials. Add an example of missing information.
2. Give the descriptor in `check.mjs` a unique ID. Protocol 1 selects from
   the built-in adapter list. A new parser requires a reviewed code change
   and fixtures. A descriptor cannot execute scripts or add permissions.
3. Run the exercise in a new directory. Check `graph.json` for source IDs
   before changing the rule's target. Add a test for the intended semantics
   and a counterexample. Run the Node tests and inspect both views.
4. Include a maintainer, license, host version, data boundaries, compatibility
   file and uninstall steps in the contribution. State which fields can be lost.

**Protocol 1 · self-tested** means the exact pinned descriptor passed this local
exercise. It conveys no official endorsement. The example generates an ephemeral
key for the test only. Do not distribute its trust file or treat it as a release
signature. A consumer should verify the publisher and pin separately.

For updates, create a new version and compare contracts with `preview`.
Keep the old approved descriptor for rollback. When retiring a version,
announce its replacement, remove its pin with `remove` and mark the pin
revoked in the host's trust settings. The project remains usable after
uninstall. To transfer maintenance, have consumers review the new signer
before switching keys.
