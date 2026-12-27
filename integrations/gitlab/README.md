# Review a detached GitLab merge request

Use [diagram.yml](diagram.yml) as a job template. Run it in an isolated
Linux runner with a trusted tool image. The job expects Node 22, Git, an
absolute CLI path at `/opt/diagram/isotopo` and this checkout's `integrations/sdk`,
`integrations/action` and `integrations/gitlab` directories under `/opt/diagram`.
Set `VERSION` to the exact version of the trusted binary.

1. Keep `network.isotopo.json` and `network.policy.json` on the base branch.
   The [example policy](../test/c17.policy.json) is specific to the office cable move.
2. Place the job in CI configuration controlled by maintainers. Restrict the
   runner to clean, disposable workspaces without publishing credentials.
   The template alone cannot protect a pipeline that contributors can replace.
3. Use a detached merge request pipeline and require the review job to pass.
   Both Git objects must be available. The checker reads the policy at
   `CI_MERGE_REQUEST_DIFF_BASE_SHA` and the proposed project at `CI_COMMIT_SHA`.
4. Extract the job artifact and open `diagram-artifacts/review/index.html` offline. The two SVG pairs
   and a JSON decision are available in the same artifact. Only share the
   artifact with people allowed to read the diagrams.

A policy violation returns 1. Missing commits, a mismatched CLI version or
an invalid project return 2. No merge request note is posted. A fork that
lacks the base object must be checked again in a trusted environment.

See the [MR pipeline guide](https://docs.gitlab.com/ci/pipelines/merge_request_pipelines/)
and [CI variable reference](https://docs.gitlab.com/ci/variables/predefined_variables/).
Local contract tests exercise both outcomes. Verify the runner configuration and artifact access in your own instance before requiring this job.
