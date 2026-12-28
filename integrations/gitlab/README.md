# Review a wiring change in GitLab

C17 should move from Access A to Access B. A reviewer needs to know whether
the new connection reaches the right port **and** whether the cable still
carries the approved label. The [detached merge request job](diagram.yml)
compares the two Git revisions and gives reviewers a plan, an isometric view
and a replay.

## Run the job locally

From the iso-topology checkout, use Docker, Bash, Go 1.26.2, Python 3,
Node 22 and Git. The build downloads dependencies and prepares a Linux
image for the host architecture. The tests run the YAML script offline in
disposable clones, with no working-tree checkout or GitLab credentials.

```sh
npm ci --prefix integrations --ignore-scripts --no-audit --no-fund
bash integrations/gitlab/build.sh local/network-review:trial
node integrations/test/gitlab-image.mjs local/network-review:trial ./review-results
```

Use a new output directory each time. Open `review-results/approved/index.html`,
then compare it with `wrong-port/index.html` and `wrong-label/index.html`.
Each folder also includes `player.html`. The test harness succeeds when all
six decisions match the expected results.

| Proposed change | Job exit | What to check |
| --- | --- | --- |
| Move C17 to B08 | 0 | Eight routes stay put. No device moves. |
| Connect the wrong port | 1 | The endpoint check fails. |
| Connect the right port but write B07 | 1 | The endpoints pass. The ticket requires B08. |
| Invalid project, broken diagram or missing base commit | 2 | No complete report. Check the inputs and rerun. |

## Set up a project

1. Build the image on a trusted machine. For a different runner architecture,
   pass `amd64` or `arm64` after the image name. Make the image available to
   the runner and pin its published digest in the job's `image:` field.
   The image contains Git, Node, the checker, the renderer and its notices.
2. Copy the [starting project](../../docs/assets/office-network/before.isotopo.json)
   to `network.isotopo.json` and the [ticket](../test/c17.policy.json) to
   `network.policy.json` on the base branch. This policy pins the C17 example.
   Replace it with the expected connections and checks for your own project.
3. Put [the job](diagram.yml) in CI configuration controlled by maintainers.
   Use an isolated runner with a clean workspace. Keep the review independent
   of repository scripts, inherited services, deployment secrets and write
   tokens. Running a fork's editable CI configuration in the parent project
   does not provide this isolation.
4. Open a [detached merge request](https://docs.gitlab.com/ci/pipelines/merge_request_pipelines/)
   replacing only the project with the [approved revision](../../docs/assets/office-network/office-network.isotopo.json).
   The job reads the policy and original diagram at `CI_MERGE_REQUEST_DIFF_BASE_SHA`
   and the proposed diagram at `CI_COMMIT_SHA`. Both objects must be available.
   Changes to the policy in the proposed revision have no effect on this review.
5. Check the [Network diagram review artifact](https://docs.gitlab.com/ci/yaml/#artifactsexpose_as)
   on the merge request or download the job artifact. Extract it and open
   `diagram-artifacts/review/index.html`. The two commit IDs and the decision
   are in `receipt.json`. Check access with your reviewer role before making
   the job required. Artifacts request Developer access and a seven-day expiry.
   Share them only with people allowed to see the diagrams.
6. Change just `C17 · B08` to `C17 · B07` in the candidate. Confirm the job
   fails with a readable artifact. Configure your project to require a
   successful pipeline before merging.

This job only runs on detached merge request events. A fork without the base
object needs another run in a trusted environment. Local container tests cover
the job script and files. Check the pipeline rules, merge gate and artifact
visibility on your GitLab instance.
