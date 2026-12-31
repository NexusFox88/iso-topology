#!/usr/bin/env bash
# Run repository checks from any working directory. Fail at the first failed gate.
set -euo pipefail
cd "$(dirname "$0")/.."

core() {
  go build ./...
  go vet ./...
  go mod tidy -diff
  # Integration fixtures include repository-level manifests read after TestMain
  # changes directory. Do not reuse a result cached before those assets changed.
  go test -count=1 ./...
}

wasm() {
  GOOS=js GOARCH=wasm go build ./...
  env -i PATH="$PATH" HOME="$HOME" GOOS=js GOARCH=wasm \
    go test -timeout=20m -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./iso25d ./meshasset ./internal/style ./internal/geometry ./internal/layout ./internal/routing ./internal/svgdoc ./internal/motion ./cmd/isotopo-playground \
      -run 'TestBinding|TestAddMissingHold|TestScore|TestExerciseRoundTrip|TestNegotiated|TestReading|TestAssembly|TestAsset|TestGLB|TestModel|TestDesign|TestDisplay|TestSubmitted|TestBrowserDesign|TestFreeText|TestGroupCaption|TestStructured|TestIdentifierWrapping|TestProjectedTracks|TestFaceDetail|TestCylinderDetail|TestPrismDetail|TestShapeGeometry|TestRoundedSplitSurface|TestLayoutRing|TestSpatialPainterForegroundOrderWithoutRasterizer|TestSpatialClipParityAndOwnership|TestSpatialCylinder|TestSpatialRounded|TestSpatialPrism|TestSpatialFacesMatchActualSVG|TestSpatialCapabilityBoundary|TestIsoRouteCrowding|TestRegion|TestIsoSimpleRoutes|TestIsoDocumentationRoutingBenchmarks|TestPlanSimpleRoutes|TestPlanDocumentationRoutingBenchmarks|TestPlanSubstrate' \
      -count=1
  # Keep the same integration coverage in bounded groups. The expanding full
  # suite can exhaust one process's 20-minute timer on a busy WASM host.
  for pattern in \
    'TestCloud|TestNegotiated' \
    'TestReading|TestAssembly' \
    'TestAsset|TestGLB|TestModel' \
    'TestDesign' \
    'TestDisplay|TestSubmitted|TestBrowserDesign|TestFreeText|TestGroupCaption|TestStructured|TestIdentifierWrapping|TestProjectedTracks|TestFaceDetail|TestCylinderDetail|TestPrismDetail|TestShapeGeometry|TestRoundedSplitSurface|TestLayoutRing' \
    'TestSpatialPainterForegroundOrderWithoutRasterizer|TestSpatialClipParityAndOwnership|TestSpatialCylinder|TestSpatialRounded|TestSpatialPrism|TestSpatialFacesMatchActualSVG|TestSpatialCapabilityBoundary|TestIsoRouteCrowding|TestRegion|TestIsoSimpleRoutes|TestIsoDocumentationRoutingBenchmarks|TestPlanSimpleRoutes|TestPlanDocumentationRoutingBenchmarks|TestPlanSubstrate'; do
    env -i PATH="$PATH" HOME="$HOME" GOOS=js GOARCH=wasm \
      go test -timeout=20m -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./tests/integration -run "$pattern" -count=1
  done
}

studio() {
  python3 tools/viewer-test/cdp_test.py
  (
    # The subshell owns the temp path through EXIT, including failures.
    work=$(mktemp -d)
    trap 'rm -f "$work/isotopo" "$work/isotopo-mcp" && rmdir "$work"' EXIT
    go build -o "$work/isotopo" ./cmd/isotopo
    go build -o "$work/isotopo-mcp" ./cmd/isotopo-mcp
    python3 tools/viewer-test/motion.py "$work/isotopo" "$work/isotopo-mcp"
    for scenario in review copy_project export_bundle network privacy trace_import; do
      python3 "tools/viewer-test/$scenario.py" "$work/isotopo"
    done
  )
}

docs() {
  python3 tools/check_handoffs.py
  python3 tools/check_skill.py
  python3 tools/gallery/build.py --check
  python3 -m unittest discover -s tools/gallery -p 'test_*.py'
  python3 tools/check_doc_entrypoints.py
  python3 tools/agent-workflow/check.py
  python3 tools/claude-example/check.py
  python3 tools/motion/pack.py --check
  python3 tools/labs/pack.py
  python3 -m unittest discover -s tools/labs
  python3 tools/queue-edit/build.py
  python3 tools/queue-edit/pack.py
  python3 -m unittest discover -s tools/diagram_review
  python3 tools/diagram_review/check_examples.py
  python3 tools/home-workflow/check.py
  python3 tools/aws-example/build.py --check --output tmp/aws-example-review
  python3 tools/check_editable_comparison_projects.py
  python3 distribution/sync.py --check
  node tools/gen-playground-docs.mjs --check
  python3 tools/gen-doc-images/editorial/room-to-dream/check.py
  python3 tools/gen-doc-images/editorial/first-app/check.py
  python3 tools/gen-doc-images/editorial/eks/check.py
  python3 tools/gen-doc-images/editorial/cloud-traces/check.py
  python3 tools/gen-doc-images/editorial/mermaid-isometric/check.py
  go run ./tools/gen-docs
  python3 tools/reference.py --check
  python3 tools/test_reference.py
  python3 tools/site_i18n.py --check
  python3 tools/test_site_i18n.py
  go run ./tools/gen-discovery
  resvg --version
  go test ./tests/integration -run 'TestCanvasGrid|TestVerticalSeam|TestBackgroundPaintStrokeIsolation|Test(Iso|Plan)DocumentationRoutingBenchmarks' -count=1
  go run ./tools/gen-doc-images -check -review tmp/docs-images
  git diff --exit-code -- docs/agent docs/assets/icons llms.txt \
    docs/sitemap.xml docs/robots.txt docs/llms.txt docs/llms-full.txt
  python3 -m unittest discover -s tools -p 'test_seo_audit.py'
  (cd docs && mint validate --telemetry false && mint broken-links --check-anchors --check-redirects --telemetry false)
}

case "${1:-core}" in
  core) core ;;
  wasm) wasm ;;
  studio) studio ;;
  docs) docs ;;
  all) core; wasm; studio; docs ;;
  *) printf 'Usage: %s [core|wasm|studio|docs|all]\n' "$0" >&2; exit 2 ;;
esac
