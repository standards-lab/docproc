# CI and releases

docproc's two workflows, [`ci.yml`](../.github/workflows/ci.yml) and
[`release.yml`](../.github/workflows/release.yml), run the tasks [development](development.md)
describes. Actions are pinned by their exact release tag, which `mise run currency` compares with
each action's latest release. The root mise.toml's 7zz is the integration tier's, which runs on the
developer's machine alone, so both workflows set `MISE_DISABLE_TOOLS` to it, and no job installs it,
through mise-action or a task's auto-install.

## CI

CI runs on every pull request into main, every push to main, and on demand. A newer run on the
same ref cancels the one it supersedes. The go and lints jobs run the check's step scripts under
`scripts/check/` directly, and the tool and integration jobs run a person's tasks; no job sets
`MISE_ENV=agent` or runs an agent's task.

- **changes** decides which of the tool, go, and integration jobs run, through one paths filter
  each.
- **tool**: each system tool's check runs once per runner, natively on x64 and arm64, followed by
  its third-party notices, but only when the tool's directory or the wiring every tool shares
  changed.
- **go**: the check's Go and sqlint steps on both runners, only when what the Go modules build or
  read changed.
- **lints**: the check's lints step, shellcheck and actionlint, the release workflow's tag-routing
  test, and lint-context and lint-references, on every run, since a lint reads the whole tree.
- **integration**: the provider modules' live tiers against the compose harness, on a push to main
  when what they build or run against changed and on demand, never on a pull request.
- **memory-floor** measures docproc-ooxml's memory floor on both runners, on demand alone
  ([below](#the-memory-floor)).
- **ci** always runs last and is the one check docproc's `main` ruleset requires: it fails when
  any job it needs failed or was cancelled, and passes when they succeeded or were skipped, by
  their paths or, the integration job, by a pull request, so a skipped job never blocks a merge.

### The paths filters

The tools filter has one filter per tool, named as its directory under `tools/`, so the filters that
match are the matrix's tools. Each begins with the wiring every tool shares, anchored on the first:
the CI workflow, the root mise.toml its check loads, the root's tasks and step scripts, and
`tools/`'s scripts and envelope table. A Rust tool's adds the Rust tools' shared files, anchored on
the first Rust tool: the shared envelope crate's directory, which each Rust tool's check tests
against its own lock, and the standard library's and musl's notices every Rust tool's notices end
with. So a change to either runs every Rust tool, and no .NET one.

The go filter is what the Go modules build or read: their sources, go.mod and go.sum files (the
storage, postgres, and cmd/docproc modules', and `tools/go.mod`, the boundary that keeps the tools
out of the base module, among them), any testdata, each module's lint config, the postgres module's
SQL and the `sqlint.toml` the sqlint step lints it under, the CI workflow, the root mise.toml the
steps run under, and the root's tasks and step scripts; and, in the tools' trees, only what the Go
tests read in place: the shared envelope cases and each tool's committed goldens and expected
outputs. A change to a tool's code alone doesn't run it.

The integration filter is what the provider modules' live tiers build or run against: the storage
and postgres modules' sources, go.mod and go.sum, testdata, and the postgres module's SQL, never
their docs; each requires the base module at its released version, not this tree's, so a change to
the base alone doesn't run them. Then the compose harness, the CI workflow, the root mise.toml that
sets the harness's environment, and the root's tasks, which define the integration tasks.

### The jobs' toolchains and caches

- The lints job needs only the root's shellcheck, actionlint, and marathon pin, which provides
  lint-context and lint-references, not its Go toolchain; the routing test needs bash alone.
- The go job needs only the root's Go toolchain and golangci-lint. Its cache holds the modules
  go.sum pins, as downloaded, and the build cache; both are keyed on go.sum, the build cache being
  only a speedup the go command checks entry by entry.
- A tool's job: NativeAOT links with clang against zlib, so a .NET tool (a `.slnx`) alone needs
  them; a Rust tool's musl targets come with its pinned toolchain. mise installs from the tool's
  directory, so the toolchain the tool's mise.toml pins is the one installed; the tool's tasks put
  it ahead of the runner's own dotnet on PATH. A .NET tool's cache holds the packages its lock files
  pin, as downloaded; `bin/` and `obj/` are built fresh. A Rust tool's holds the crates its
  Cargo.lock and the envelope's Cargo.lock pin, as downloaded, and any git sources; `target/` is built fresh.
  The notices a release would pack for the runner are written after the check, so a package the
  script can't give a notice for fails there, not at the tag.
- The integration job runs the provider modules' live tiers, each against its compose service,
  the same tasks a developer runs; never the base module's tools tier, nor cmd/docproc's
  built-binary tier, which runs the same tools: both are `test:integration`'s, on the developer's
  machine. It runs on a push to main whose paths need it, and always on demand, where the paths
  filter has no push to compare; it is skipped on a pull request, below the per-PR rate by design.
  Each task starts its service, prints its log on a failure, and stops it. The tasks need only the
  root's Go toolchain; docker is the runner's.

### The memory floor

docproc-ooxml's NativeAOT runtime reserves its address space at startup, so its floor under an
RLIMIT_AS bound is a property of each architecture's build, and only the runners give docproc an
arm64 host. The memory-floor job runs on a dispatch alone (`gh workflow run ci.yml --ref <branch>`),
never on a push or a pull request: it measures, and gates nothing, so the ci job doesn't need it.

On each runner it builds the release binary with the tool's own `publish` task, as a release
would, and `scripts/memory-floor.sh` runs it 20 times on one input at each bound, 128 MiB to
2 GiB, through util-linux's `prlimit --as=<bytes> --`, the way docproc's exec runner bounds it. The
input is `tools/ooxml/fixtures/realworld/docx/form-footnotes.docx`, docproc-ooxml's peak-memory
input in acceptance's ~/docs run. A run passes when it exits 0. The job writes each bound's passes,
each failure counted by its exit status and last stderr line, and the floor to its summary: the
lowest bound from which every bound up passed 20 of 20. It fails when no bound does.
[Limits](limits.md) states the floors and [Acceptance](acceptance.md) the runs that measured them.

## Releases

Release runs on a pushed tag, which the release procedure pushes only once main's CI has passed;
nothing in the workflow tags. Runs for one tag are serialized and never cancelled. The first job
routes the tag through `scripts/release-tag.sh`, which `release-tag-test.sh` holds to its routing,
and refuses any tag that is neither a system tool's nor a Go module's, so no job after it runs for
one; each later job runs for its kind alone. The routing reads the tree: a module tag needs its
go.mod and CHANGELOG.md, so a release is never made from another module's changelog. The first
job appends the script's key=value lines to `$GITHUB_OUTPUT`.

Each version is X.Y.Z, digits alone. A tool's `<format>` is lowercase letters and digits;
`tools/pack.sh` refuses a format that isn't a tool. A module directory is one or more path
segments, each beginning with a letter or digit, so none is empty, `.` or `..`, and the directory
is never absolute; it lies outside `tools/`, whose go.mod only keeps the tools' trees out of the
base module. A module's output names its directory (`module`, `.` for the base), its changelog,
the tag's prefix before its vX.Y.Z (`prefix`, empty for the base), and its version.

A system tool's tag, `tools/<format>/vX.Y.Z`, routes to `format` and `version`, from which the
workflow names the tool's directory, `tools/<format>`, and its changelog,
`tools/<format>/CHANGELOG.md`. Each runner builds the tool's release binary natively, linux-x64 and
linux-arm64, and `tools/pack.sh` refuses to pack it unless its `--version` is the tag's version and,
for a binary that links glibc, as docproc-ooxml's NativeAOT binary does, unless the newest glibc
symbol version it requires is within the floor the tool's mise.toml declares (`GLIBC_FLOOR`, 2.34
for docproc-ooxml); a binary that links glibc with no floor declared is refused too. NativeAOT links
with clang against zlib, and mise installs from the tool's directory, so the toolchain the tool's
mise.toml pins is the one installed. Each archive, `docproc-<format>-vX.Y.Z-<rid>.tar.gz`, holds the
binary, LICENSE, and the tool's `THIRD-PARTY-NOTICES.txt`; its entries are sorted, owned by root,
and dated by the commit, so the same binary packs to the same bytes. The tool's release job creates
the GitHub release as a draft from the tag's section of the tool's changelog, attaches both archives
and their SHA256SUMS, and only then publishes it, so a release appears only whole: a failed upload
leaves a draft, never a published release without its assets.

A Go module's tag is the base module's, `vX.Y.Z`, or a nested module's, `<module>/vX.Y.Z` for a
go.mod at `<module>/` outside `tools/`. The module job publishes its GitHub release from the tag's
section of the module's own changelog, CHANGELOG.md at the root or `<module>/CHANGELOG.md`, with
no assets: the module proxy serves the module from the tag itself.

In both release jobs, the release action's prefix is the tag's part before its `vX.Y.Z`, empty for
the base module, so the action finds the version's section in the tool's or module's own changelog.

docproc-envelope, the shared Rust crate at `tools/envelope`, is a path dependency of each Rust tool
and is never tagged; a change to it runs every Rust tool's check.
