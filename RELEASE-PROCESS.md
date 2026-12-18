# Release process

There is only one released Sail Operator version at a time: it is built from the latest `release-X.Y` branch and
published to OperatorHub and as a Helm chart. Each operator release ships the Istio versions of its own minor and of
the two previous minors (n-1 and n-2) as operands. Older `release-X.Y` branches are not used for operator releases
anymore; they only keep receiving new Istio versions for midstream purposes, as long as they are not EOL.

For example, when Istio 1.31.5, 1.30.9 and 1.29.10 are released:

- `release-1.31` gets all three Istio versions and Sail Operator 1.31.5 is released from it, shipping them all.
- `release-1.30` gets 1.30.9 and 1.29.10, and `release-1.29` gets 1.29.10. No operator release is made from them.

## Z-stream release (x.y.z)

Z-stream releases ship new Istio patch versions (and fixes) from the latest release branch. They are driven by the
`Release Sail Operator <VERSION>` checklist issue, created from the
[release checklist template](.github/ISSUE_TEMPLATE/release-checklist.md). The checklist describes all release
steps; this section covers how the Istio versions get to the release branch and how the checklist issue is created.

1. **New Istio versions are added to all release branches that are not EOL**, not only to the latest one (see the
   example above). The daily [update-deps](.github/workflows/update-deps.yaml) automator opens an
   `Automator: Update dependencies in istio-ecosystem/sail-operator@release-X.Y` PR for each release branch listed in
   the workflow (one step per branch); the list defines which branches still receive Istio versions. Adding Istio
   versions never changes `VERSION` or `PREVIOUS_VERSION` in `Makefile.core.mk`.

   If the automator failed for a branch (the workflow run failed, or its PR does not pass CI and needs fixes), add the
   versions to that branch manually by running the same command the automator runs. Take the `--cmd` value of the
   branch's step in [update-deps](.github/workflows/update-deps.yaml) (it differs between branches) and run it on a
   checkout of the release branch. For example, for `release-1.31`:

   ```sh
   git switch -c update-deps-release-1.31 upstream/release-1.31
   # MIRROR_IMAGES=true mirrors the new Istio images to quay.io/sail-dev, so log in with push permissions first
   docker login quay.io
   BUILD_WITH_CONTAINER=0 UPDATE_BRANCH=release-1.31 PIN_MINOR=true MIRROR_IMAGES=true ./tools/update_deps.sh
   git add -A    # new Istio versions add new files (e.g. charts under resources/)
   git commit -s -m "Add Istio versions to release-1.31"
   ```

   Fix whatever made the automator fail (e.g. a `make gen` error), open a PR against `release-1.31` and close the
   failing automator PR.

   **When the versions are added manually to the latest release branch, the release checklist issue is not created
   automatically either.** Once your PR is merged, run the
   [Create release checklist issue](.github/workflows/create-release-issue.yaml) workflow (`Run workflow` from
   `main`) with `pr` set to your merged PR and `dry_run` unchecked (it is checked by default).
2. **The release checklist issue is created.** When an automator PR that changes `pkg/istioversion/versions.yaml` is
   merged on the latest `release-X.Y` branch (the active OLM release line), the
   [Create release checklist issue](.github/workflows/create-release-issue.yaml) workflow opens
   `Release Sail Operator <next patch version>` automatically. It is not triggered for manually created PRs (see
   step 1), nor for merges to older release branches, because no operator release is made from them.
3. **Follow the checklist issue** to prepare, publish and close the release.

## Minor release (x.y.0)

Minor releases follow new Istio minor versions and start from a new release branch. They are not covered by the
z-stream automation and are prepared manually. (so far)

### Release branch

Release branches have a name of `release-MAJOR.MINOR`. The repository is branched from `main` roughly 3 weeks prior to a new release.

Clone the latest "Prepare x.y release" issue (e.g. [Prepare 1.31 release](https://github.com/istio-ecosystem/sail-operator/issues/2257))
and follow all steps of the checklist. Among others, it creates the branch, sets the release `TAG`, `PREVIOUS_VERSION`
(the latest published version of the previous minor) and the OLM channels (`stable`, `stable-x.y`), adds the branch to
the update-deps automator on `main` and moves `main` to the next minor version.

### Feature freeze

One week before a release, the release branch goes into a state of code freeze. At this point only critical release
blocking bugs are addressed. Additional changes that are targeted for new features and capabilities will not be merged.

### Create the release

The checklist issue is not created automatically for a minor release (the automation only creates z-stream
checklists). Create a `Release Sail Operator x.y.0` issue with the content of the
[release checklist template](.github/ISSUE_TEMPLATE/release-checklist.md), replacing the `REPO_URL`,
`RELEASE_BRANCH` and `ADD_ISTIO_PR_URL` placeholders, and follow its steps with these differences:

- The release preparations are done by the branch preparation checklist above (`PREVIOUS_VERSION`, Istio versions
  and Go dependencies pinned to the Istio release tag), so the Release preparation workflow is not needed; it is
  meant for z-stream releases. Check that `VERSION` in `Makefile.core.mk` on the release branch is `x.y.0`.
- *The changelog is not part of the branch preparation*. Generate it with `hack/update-changelog.sh x.y.0` and merge
  it into the release branch before running the Release workflow, so the release notes can be prepared from it.
- After the release, the new branch is the latest release branch: z-stream releases are made from it by the
  automation described above, and the previous release branch only receives new Istio versions from then on.
