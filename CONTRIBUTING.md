# Contributing

Use a branch and keep each behavioral change in a focused commit. Run `go test ./...`,
`go test -race ./pkg/...`, `go vet ./...`, `go build ./...`, and
`node --test pkg/api/web/view-utils.test.cjs` before submitting a change.

For a new tweak:

- Use a stable ID, plain-language effect, category, risk, and activation instructions.
- Prefer a typed preference implementation and direct argument execution.
- Capture the original value before writing; preserve missing keys and value types.
- Probe without mutation. Distinguish off, unsupported, denied, and failed checks.
- Add OS/architecture boundaries, provenance, and honest scoped test evidence.
- Test failure paths and exact restoration. Mutating OS integration checks belong
  in disposable VMs or dedicated test hardware, never ordinary unit tests.
- Update the compatibility matrix and explain any undocumented preference keys.
- Add wizard candidates only for reversible Low-risk preferences, with a reason
  linked to a profile answer. Do not recommend security reductions or maintenance
  commands as speculative performance improvements.

Do not include secrets, process environments, personal preference values, or local
rollback receipts in fixtures or issue reports. Report security concerns privately
through the repository owner's available contact channel.
