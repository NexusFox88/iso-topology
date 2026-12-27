# Review a diagram change

Keep one project in Git. Set the expected connections on the protected base branch. A pull request supplies only the proposed project blob. The composite action reads both revisions with Git, renders the four views and runs the CLI policy against the pair. A proposal cannot supply its own policy.

## Try it in a public repository

1. From the iso-topology source tree, run
   `node integrations/action/package.mjs /tmp/review-action` with a new output
   directory. The standalone package includes the action, its Node modules and
   the license. No npm install is required.
2. Copy the **contents** of that directory into `.github/actions/review` in
   your repository. Copy `integrations/test/c17.policy.json` to `policy.json`
   and `docs/assets/office-network/before.isotopo.json` to
   `network.isotopo.json`. Commit all three on the trusted base.
3. Use the job below in a maintainer-controlled required workflow. It checks
   out the base, builds a pinned CLI separately and fetches the proposed Git
   objects by PR number. It never checks out the proposed tree. A workflow
   that contributors can edit in their PR cannot enforce these guarantees.
4. In a PR, replace the tracked project with the
   [Office example](https://iso-topology.beauty/solutions/office-network)
   from `docs/assets/office-network/office-network.isotopo.json`.
   Expect eight unchanged routes and no moved devices. Change only the
   label from `C17 · B08` to `C17 · B07` to see a rejection even though
   the endpoints still match.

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
      - uses: actions/checkout@11d5960a326750d5838078e36cf38b85af677262
        with:
          repository: NexusFox88/iso-topology
          ref: fe79969ebe311d0aedcd9f3b89e9497ef3727589
          path: .review-tools
          persist-credentials: false
      - uses: actions/setup-go@40f1582b2485089dde7abd97c1529aa768e1baff
        with:
          go-version: '1.26.2'
          cache: false
      - uses: actions/setup-node@49933ea5288caeca8642d1e84afbd3f7d6820020
        with:
          node-version: '22'
      - name: Prepare the trusted verifier and fetch proposed objects
        env:
          NUMBER: ${{ github.event.pull_request.number }}
        run: |
          go -C .review-tools build -trimpath -ldflags="-X main.buildVersion=review" -o "$RUNNER_TEMP/isotopo" ./cmd/isotopo
          git fetch --no-tags --depth=1 origin "refs/pull/$NUMBER/head"
      - uses: ./.github/actions/review
        id: diagram
        with:
          base: ${{ github.event.pull_request.base.sha }}
          head: ${{ github.event.pull_request.head.sha }}
          project: network.isotopo.json
          policy: policy.json
          binary: ${{ runner.temp }}/isotopo
          version: review
      - if: always() && steps.diagram.outputs.directory != ''
        uses: actions/upload-artifact@ea165f8d65b6e75b540449e92b4886f43607fa02
        with:
          name: wiring-review
          path: ${{ steps.diagram.outputs.directory }}
          retention-days: 7
```

Keep the last approved action folder and the CLI commit together. To
upgrade, replace both in a separate maintainer change and repeat the passing
and failing proposals. Revert that change to restore the previous pair.
If publishing the action in a dedicated repository, put `action.yml` at
its root and replace the local `uses` path with the repository and its
full reviewed commit SHA. The vendored workflow works without a marketplace listing.

Download the wiring-review artifact, extract the whole directory and open `index.html` offline. Compare the original and proposed ports, then follow the replay link. `result.json` gives the complete decision. `verification.json` covers the topology rules only. A wrong switch violates the endpoint rule. A correct switch with the wrong jack label can pass topology verification. The optional `exactSourceSha256` pins the entire approved decoded source including the label. `keepLayout` also checks the complete saved layout. The optional `requiredLabels` field checks literal unquoted YAML labels for this lab. Do not use it alone to authorize a change.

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
import { reconcile, githubComments } from './.github/actions/review/action/comment.js'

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
