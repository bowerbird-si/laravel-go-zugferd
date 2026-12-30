# laravel-go-zugferd

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-zugferd/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-zugferd/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-zugferd) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-zugferd/) [![PHP parity: core](https://img.shields.io/badge/parity-core%20%C2%B7%20229%20fixtures-green?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`horstoeko/zugferd`](https://github.com/horstoeko/zugferd): build, read and validate ZUGFeRD and Factur-X invoices in Cross Industry Invoice XML.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

Use the XML builder and reader independently or register the service in Laravel.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-zugferd
```

```go
package zugferd_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-zugferd"
)

func Example() {
	invoice := zugferd.NewBuilder(zugferd.EN16931)
	invoice.SetDocumentInformation(zugferd.SetDocumentInformationInput{
		DocumentNo: "DEMO-1", DocumentTypeCode: "380",
		DocumentDate: "2026-01-15", InvoiceCurrency: "EUR",
	})
	xml, err := invoice.XML()
	if err != nil {
		fmt.Println(err)
		return
	}
	document, err := zugferd.Read(xml)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(document.GetDocumentInformation().DocumentNo)
	// Output: DEMO-1
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [horstoeko/zugferd](https://github.com/horstoeko/zugferd) 1.0.138 (commit `8628699ab8e3`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| core | 692 | 321 | 79 | 292 | 229 | 2026-12-30 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-zugferd/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

The example builds only the header. Add the seller, buyer, lines, taxes and totals before validation.

- Supply amounts as decimal strings and dates as `YYYY-MM-DD`. The reader preserves the XML text.
- Iterate over collections in document order. Attachments stay in memory.
- Native checks cover required fields. Connect an external validator for XSD and Schematron.
- The package handles CII XML. PDF/A-3 embedding and extraction are outside this version.

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/laravel-go-zugferd/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-zugferd` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
16 tests · 229 PHP fixtures · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-zugferd`](https://github.com/bowerbird-si/laravel-rust-zugferd): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [horstoeko/zugferd](https://github.com/horstoeko/zugferd). The Laravel service follows [horstoeko/zugferd-laravel](https://github.com/horstoeko/zugferd-laravel). Both licence notices are in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
