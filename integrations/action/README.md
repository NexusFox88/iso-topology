# Review a diagram change

Keep one project in Git. Set the expected connections on the protected base branch. A pull request supplies only the proposed project blob. The composite action reads both revisions with Git, renders the four views and runs the CLI policy against the pair. A proposal cannot supply its own policy.

The [C17 example](https://iso-topology.beauty/solutions/office-network) starts with `before.isotopo.json`. Keep a copy at `network.isotopo.json` in a trusted checkout containing the action, SDK and the C17 policy. Propose replacing that copy with `office-network.isotopo.json`. The following job is for a public repository with a trusted base and a GitHub pull request head ref. Use a required workflow controlled by maintainers.

```yaml
name: Review wiring
on: pull_request
permissions:
  contents: read
jobs:
  diagram:
    runs-on: ubuntu-latest
    timeout-minutes: 10
    steps:
      - uses: actions/checkout@11d5960a326750d5838078e36cf38b85af677262
        with:
          ref: ${{ github.event.pull_request.base.sha }}
          persist-credentials: false
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
      - name: Prepare the trusted verifier and fetch proposed objects
        env:
          NUMBER: ${{ github.event.pull_request.number }}
        run: |
          go build -trimpath -ldflags="-X main.buildVersion=review" -o "$RUNNER_TEMP/isotopo" ./cmd/isotopo
          git fetch --no-tags --depth=1 origin "refs/pull/$NUMBER/head"
      - uses: ./integrations/action
        id: diagram
        with:
          base: ${{ github.event.pull_request.base.sha }}
          head: ${{ github.event.pull_request.head.sha }}
          project: network.isotopo.json
          policy: integrations/test/c17.policy.json
          binary: ${{ runner.temp }}/isotopo
          version: review
      - if: always() && steps.diagram.outputs.directory != ''
        uses: actions/upload-artifact@v4
        with:
          name: wiring-review
          path: ${{ steps.diagram.outputs.directory }}
          retention-days: 7
```

Open `summary.md` and `verification.json` first. A wrong switch violates the endpoint rule. A correct switch with the wrong jack label can pass topology verification. The optional `exactSourceSha256` pins the entire approved decoded source including the label. `keepLayout` also checks the complete saved layout. The optional `requiredLabels` field checks literal unquoted YAML labels for this lab. Do not use it alone to authorize a change.

For your own review, replace `expect` with your CLI policy and choose the other constraints deliberately. Store the policy on the base before opening a change. A tool failure, invalid policy, unavailable object or unverified change cannot produce a successful check. Restrict artifact access to the project audience. No comment permission is required.

## Optional summary comment

By default the action only produces files and the job summary. The
`comment.js` helper is opt-in. No write-enabled workflow is installed.

| Job | Credentials | Inputs and outputs |
| --- | --- | --- |
| Pull request | Read repository contents | Emit `receipt.json` with both Git object IDs, verdict and CLI version. |
| Trusted verification | Read repository contents | Resolve the current PR's base and head, recompute from blobs with the same trusted CLI and policy, and compare the full receipt. |
| Comment writer | PR read and comment write for the target repository | Use verified counts and hashes only. Update one existing bot summary. |

Load the helper from the protected branch. Use a separate trusted job
serialized by repository and PR number. Do not execute the PR tree,
downloaded scripts or user-controlled actions in the writer. Keep secrets
out of the review subprocess. Derive `expected` from trusted event metadata
and check its repository, workflow and branch. Limit the downloaded JSON
to the single expected receipt. Never use its fields to choose the PR.

```js
import { reconcile, githubComments } from './integrations/action/comment.js'

await reconcile({
  enabled: publish === true,
  expected, // {repository, number, base, head}
  report: receiptFromReadOnlyRun,
  recompute: readIndependentReceipt,
  api: githubComments(expected, scopedToken),
})
```

The trusted `readIndependentReceipt(base, head)` must run a fresh check
against those exact objects. Supplying the original receipt there defeats
the integrity check. The writer verifies the live PR again immediately
before a change. A later push can still occur, so the summary names the
reviewed SHA. Keep the required check authoritative.

See [workflow event security](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflow_run)
and the [comment API](https://docs.github.com/en/rest/issues/comments).
