# Repository guidance

## Project shape

- This is a deprecated DaVinci Terraform provider, maintained until 2027-04-30; replacement resources and data sources live in the PingOne Terraform provider.
- `main.go` serves a protocol-v6 mux of two implementations. SDKv2 resources/data sources are registered in `internal/provider/sdkv2/provider.go`; Framework ones are registered through `internal/service/davinci/service.go`. Provider-level configuration is duplicated in both provider implementations, but resource implementations are not.
- `go.work` contains three modules: the root provider, `dvgenerate` (connector documentation generator), and `tools` (tool dependencies). Root `./...` package patterns do not cover the nested modules.
- Go 1.26.10 is required by the module/workspace files. Terraform is needed for acceptance tests and some generation/formatting targets.

## Build and checks

- `make tools` installs the repository-pinned lint/documentation tools.
- `make build` runs `go mod tidy`, `go work vendor`, then `go build -v .`; `vendor/` is ignored. Do not mistake these side effects for generated files to commit.
- Offline tests: `make test`. Focus without the build target using `go test ./internal/provider/... -run '^TestName$' -count=1` (change the package/test as needed).
- Full lint is `make lint`; it runs golangci-lint, providerlint, import grouping, tflint, and embedded-HCL formatting checks. `make terrafmt` fixes HCL embedded in `internal/service/**/*_test.go`; `make fmt` also runs `terraform fmt -recursive ./examples/`, which modifies files despite the separate target name `fmtcheck`.
- `make depscheck` verifies that `go mod tidy` leaves root `go.mod`/`go.sum` unchanged. CI requires generated output to be clean after `make generate`.

## Acceptance tests

- `TF_ACC=1` enables live acceptance tests. They create real PingOne/DaVinci configuration; use a dedicated development tenant. A focused test is:
  ```sh
  TF_ACC=1 go test ./internal/service/davinci -v -run '^TestAccResourceFlow_Basic_Clean$' -timeout 120m -count=1
  ```
- Common prechecks in `internal/acctest/acctest.go` require `PINGONE_REGION` and `PINGONE_ENVIRONMENT_ID`, plus either `PINGONE_USERNAME`/`PINGONE_PASSWORD` or `PINGONE_DAVINCI_ACCESS_TOKEN`. Tests using `PreCheckClient` additionally require `PINGONE_CLIENT_ID`/`PINGONE_CLIENT_SECRET`; environment-creation tests also require `PINGONE_LICENSE_ID`.
- `make testacc` runs all client and service acceptance suites sequentially with 120-minute timeouts. `make sweep` destroys infrastructure and must only be used in development accounts.

## Generated documentation

- After changing a Terraform schema or any HCL example, run `make generate` and commit the resulting `docs/`, `examples/`, or `internal/` changes.
- `make generate` rebuilds first, deletes/recreates `examples/connectors/*.tf` from `dvgenerate/internal/connector_schema`, formats examples, and runs `tfplugindocs`. Do not hand-edit connector examples; use the generator inputs/templates instead. The checked-in connector schema is refreshed by the `refresh-connector-schema` workflow, not fetched by normal doc generation.

## Changelog and releases

- Schema changes require a changelog entry. Use `.changelog/<PR-number>.txt` (`tbc` if the number is unknown), with one fenced `release-note:<type>` block per change; follow `contributing/changelog-process.md`. Entries are past tense, punctuated, and prefixed with the affected `resource/davinci_*` or `data-source/davinci_*` where applicable.
- Direct dependency updates in root `go.mod` require a `release-note:note` entry formatted `bump \`<dependency>\` <old> => <new>`; nested-module-only dependency updates do not.
- For releases, update `VERSION` in `GNUmakefile`, add the version header in `CHANGELOG.md` (`Unreleased` instead of a date), and for minor/major releases update `examples/provider/*.tf`.
