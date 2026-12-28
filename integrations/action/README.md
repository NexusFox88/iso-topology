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

Download the wiring-review artifact, extract the whole directory and open `index.html` offline. For a single cable change, select **Focus on cable endpoints** to inspect both devices in the plan and isometric views. Clear it to see the whole network. The control appears only when both endpoints can be located unambiguously in all four drawings. It works without scripts and leaves the SVG downloads and print view at full extent. Follow the replay link to step through the change.

`result.json` gives the complete decision. `verification.json` covers the topology rules only. A wrong switch violates the endpoint rule. A correct switch with the wrong jack label can pass topology verification. The optional `exactSourceSha256` pins the entire approved decoded source including the label. `keepLayout` also checks the complete saved layout. The optional `requiredLabels` field checks literal unquoted YAML labels for this lab. Do not use it alone to authorize a change.

For your own review, replace `expect` with your CLI policy and choose the other constraints deliberately. Store the policy on the base before opening a change. A tool failure, invalid policy, unavailable object or unverified change cannot produce a successful check. Restrict artifact access to the project audience. No comment permission is required.

## Optional summary comment

The default workflow never writes to the PR. To see exactly what a comment
would contain, insert this step after `id: diagram` in the read-only job above.

```yaml
      - name: Preview a verified summary
        id: preview
        if: always() && !cancelled() && steps.diagram.outputs.directory != ''
        env:
          DIRECTORY: ${{ steps.diagram.outputs.directory }}
          PR_NUMBER: ${{ github.event.pull_request.number }}
          BASE_SHA: ${{ github.event.pull_request.base.sha }}
          HEAD_SHA: ${{ github.event.pull_request.head.sha }}
        run: |
          env -i PATH="$PATH" GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null \
            GITHUB_REPOSITORY="$GITHUB_REPOSITORY" PR_NUMBER="$PR_NUMBER" \
            BASE_SHA="$BASE_SHA" HEAD_SHA="$HEAD_SHA" \
            GITHUB_WORKSPACE="$GITHUB_WORKSPACE" GITHUB_OUTPUT="$GITHUB_OUTPUT" \
            RECEIPT="$DIRECTORY/receipt.json" PROJECT=network.isotopo.json \
            POLICY=policy.json BINARY="$RUNNER_TEMP/isotopo" VERSION=review \
            node .github/actions/review/action/summary.js verify
```

`verify` reads a single regular receipt file (at most 64 KiB), reruns both
projections against the exact Git objects and base policy, then compares the
entire receipt. It prints Markdown and emits a `summary` output containing
only repository, PR number, commits, decision and counts. Exit 0 means the
results agree. A confirmed violation still fails the original check.
Exit 2 means verification failed. Discard any output from a failed step.

### Enable writing on a protected runner

Use a maintainer-controlled workflow for this part. Keep the required PR
check authoritative. Never promote a PR workflow's preview or artifact to
a trusted job output.

| Job | Minimum access | Handoff |
| --- | --- | --- |
| PR check | Read contents | Produce the untrusted `receipt.json`. |
| Protected verification | Read contents and the expected receipt | Resolve the current PR from trusted metadata. Fetch the same objects and run the verification step above with pinned tools. Expose the successful step's `summary` as a job output. |
| Protected writer | Read the PR and write comments on this repository | Use only the verifier job output and independently resolved PR identity. No PR checkout or artifact access. |

Validate the source repository, workflow, run and target branch before
selecting the receipt. Never take the PR number or SHAs from that file.
Keep credentials out of the verification subprocess. Run the writer from
a trusted copy of the package. Serialize writers per repository and PR.

For example, in the protected workflow, name the verification job `verify`
and map its `summary` output to `${{ steps.preview.outputs.summary }}`.
Set `PR_NUMBER`, `BASE_SHA` and `HEAD_SHA` from trusted PR metadata in the
writer, then add this step. Leave the repository variable unset to disable
posting. Only the writer needs `pull-requests: write`.

```yaml
      - name: Update the diagram review comment
        if: success() && vars.POST_DIAGRAM_SUMMARY == 'true'
        env:
          POST_DIAGRAM_SUMMARY: ${{ vars.POST_DIAGRAM_SUMMARY }}
          VERIFIED_SUMMARY: ${{ needs.verify.outputs.summary }}
          DIAGRAM_COMMENT_TOKEN: ${{ github.token }}
        run: node .github/actions/review/action/summary.js publish
```

Without explicit opt-in, `publish` exits before any API request. It checks
the live PR before looking for a bot comment and again before a write.
An identical summary needs no update. Multiple matching bot comments or
a stale revision stop the writer. A later push can still occur, so each
comment identifies both reviewed commits. Custom hosts can also use
`reconcile` in `action/comment.js` with their own independent verifier.

See [workflow event security](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflow_run)
and the [comment API](https://docs.github.com/en/rest/issues/comments).
