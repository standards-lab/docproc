# docproc

The extraction library adjacent to Go Elemental, with the system tools it runs nested under
`tools/`, a `code` project managed with the marathon workflow.

- [`README.md`](README.md): the base module, `github.com/standards-lab/docproc`: its install,
  providers, and the system tools each stage needs; it links
  [`docs/packages.md`](docs/packages.md), [`docs/command.md`](docs/command.md),
  [`docs/limits.md`](docs/limits.md), and [`docs/development.md`](docs/development.md).
- [`docs/command.md`](docs/command.md): docproc/cmd/docproc, the docproc command,
  a nested module on its own tags; its changelog is
  [`cmd/docproc/CHANGELOG.md`](cmd/docproc/CHANGELOG.md).
- [`storage/README.md`](storage/README.md): docproc/storage, the content store over go-storage, a
  nested module on its own tags.
- [`postgres/README.md`](postgres/README.md): docproc/postgres, the index over sqlate on
  PostgreSQL, a nested module on its own tags.
- [`context/README.md`](context/README.md): the working context.
- [`docs/layers.md`](docs/layers.md): docproc's boundaries as signatures and schemas and the pages
  holding its built work's reasoning, the tool contract
  ([`docs/tool-contract.md`](docs/tool-contract.md)) and the design review
  ([`docs/design-review.md`](docs/design-review.md)) among them.
- [`STANDARDS.md`](STANDARDS.md): the judgement calls the standards-reviewer applies.
- [`tools/ooxml/README.md`](tools/ooxml/README.md): docproc-ooxml, its tasks run from
  `tools/ooxml`.
- [`tools/mail/README.md`](tools/mail/README.md): docproc-mail, its tasks run from `tools/mail`.
- [`tools/onenote/README.md`](tools/onenote/README.md): docproc-onenote, its tasks run from
  `tools/onenote`.
- [`tools/envelope/src/lib.rs`](tools/envelope/src/lib.rs): docproc-envelope, the Rust tools'
  shared envelope crate, tested by each Rust tool's check.
- `mise run check`: the check. `.claude/settings.json` sets `MISE_ENV=agent`, the agent profile,
  which adds the agent's tasks under `.agent/mise-tasks/`: one per check step (`check:go`,
  `check:sqlint`, `check:tools`, `check:lints`) and one per gate of the Go step (`test`, `vet`,
  `lint`); [`docs/development.md`](docs/development.md) states every task, a person's and an
  agent's.
- Tests: each package's tests sit in its `test/` directory, except `cmd/docproc/internal/run`'s
  one `export_test.go` with the test that uses it, and the built-binary `cmd/docproc/integration`
  package; [`docs/development.md`](docs/development.md#where-the-tests-sit) states where each sits.
- `mise run integration`: the providers' live tiers, `integration:postgres` and
  `integration:storage`, each against its own compose service; `mise run test:integration`, the
  pre-tag run, the tools tier and cmd/docproc's built-binary tier over this checkout's tool
  builds, then `integration`.
