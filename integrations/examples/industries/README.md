# Make one change to an existing diagram

These three projects are small change requests. Each one has a known starting point, an editable target and two rendered views. Start with the included mark. Use your own local artwork only if you can share it with everyone who receives the project. The artwork will be embedded in the outputs.

| Exercise | Change | Check |
| --- | --- | --- |
| campus | Put your mark on Build 02 and rename it CI 02 | C17 stays on Access B. The NAS keeps both paths. |
| cloud | Change Web A to Edge A with a new mark | Both zones still receive traffic. Check the standby link. |
| pipeline | Replace the Order events icon and name the input Cart events | The quality gate still separates rejected records from accepted records. |

## Install locally

Use Node 20+ and the matching build of `isotopo` with the bridge command. In an empty directory containing the tarball, run the following. Set `ISOTOPO_BINARY` to the absolute binary path if it is outside your PATH.

```sh
npm init -y
npm install --prefix "$PWD" --offline --ignore-scripts --no-fund --no-audit ./iso-topology-exercises-0.1.0-alpha.1.tgz
kit=node_modules/iso-topology-exercises
cp "$kit/demo.svg" logo.svg
digest=$(node -e "console.log(require('crypto').createHash('sha256').update(require('fs').readFileSync('logo.svg')).digest('hex'))")
node "$kit/run.mjs" make campus first "logo.svg" "$digest"
node "$kit/run.mjs" check campus first "logo.svg" "$digest"
```

Use `cloud` or `pipeline` in place of `campus` and choose a fresh output folder each time. The check regenerates both projects and both SVGs and compares every byte using your current binary and approved logo. A mismatch stops the check. Copy the exercise folder before making other changes in Studio. `tickets.json` lists the baseline checksums and target nodes.

```sh
npm uninstall --prefix "$PWD" --offline --ignore-scripts --no-audit --no-fund iso-topology-exercises
```

Open `first/edited.isotopo.json` after removal. Your diagrams stay in place.

To build the archive from the repository, install integration dependencies and run `node integrations/examples/industries/build.mjs dist/industries` with a fresh target under an existing directory. Then run `npm pack --offline` inside it.
