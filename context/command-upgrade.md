# cmd/docproc on docproc v0.12.0

cmd/docproc requires docproc v0.11.0 ([go.mod](../cmd/docproc/go.mod)). Its move to v0.12.0 is
planned and needs two changes beyond the version:

- **The bounds tests.** v0.12.0's `settings` package assembles an unset `soffice_memory` to
  `tool_memory`'s value, so `startingBounds` in
  [bounds_test.go](../cmd/docproc/internal/app/test/bounds_test.go) sets
  `Stages.LibreOfficeMemory` to `Stages.Memory`. cmd/docproc reads no `soffice_memory`; its soffice
  runs in a container under `Memory`.
- **rsvg-convert.** v0.12.0's office and picture routes require rsvg-convert on the host
  ([README](../README.md#the-system-tools)), and `Options.Timeout` bounds its runs, so
  [docs/command.md](../docs/command.md)'s `DOCPROC_UNIT_TIMEOUT` row lists it.
