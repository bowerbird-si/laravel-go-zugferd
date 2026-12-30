# laravel-go-zugferd

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-zugferd/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-zugferd/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-zugferd) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-zugferd/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20229%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`horstoeko/zugferd`](https://github.com/horstoeko/zugferd): build, read and validate ZUGFeRD and Factur-X invoices in Cross Industry Invoice XML.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-zugferd@v0.1.0
```

```go
package zugferd_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-zugferd"
)

func Example() {
	invoice := zugferd.NewQuickDescriptor(zugferd.EN16931).
		CreateInvoice("2026-001", "2026-01-15", "EUR", "").
		SetSupplyChainEvent("2026-01-14").
		SetSeller("Example Studio", "9000", "Gent", "Voorbeeldstraat 1", "BE", "", "", "").
		AddSellerTaxRegistration("BE0000000000", "VA").
		SetBuyer("Sample Shop", "1000", "Brussels", "Rue Exemple 2", "BE", "PO-17", "", "", "").
		AddTradeLineItem("1", "Website design", "75.00", "8", "HUR", "", "", "S", "VAT", "21").
		AddTradeLineItem("2", "Printed manual", "12.50", "2", "C62", "", "", "S", "VAT", "6").
		SetPaymentTerms("Pay within 30 days", "2026-02-14")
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
	totals := document.GetDocumentSummation()
	fmt.Println("missing fields:", len(document.Validate()))
	fmt.Println(totals.TaxBasisTotalAmount, totals.TaxTotalAmount, totals.GrandTotalAmount)
	// Output:
	// missing fields: 0
	// 625.00 127.50 752.50
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [horstoeko/zugferd](https://github.com/horstoeko/zugferd) 1.0.138 (commit `8628699ab8e3`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 619 | 321 | 298 | 0 | 229 | 2026-12-30 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-zugferd/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- Amounts are exact decimals. PHP calculates with floating point and can be a cent off: 14.75 × 41.26 is 608.59 here
  and 608.58 in PHP.
- Supply amounts as decimal text and dates as `YYYY-MM-DD`. The reader keeps the text of the XML.
- Lines, taxes and attachments are lists in document order, in memory. The package never opens or writes files.
- The built-in check covers required fields. Connect your own validator for schema and business rules.
- A source PDF with attachments, forms, signatures or layers is refused by default.

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/laravel-go-zugferd/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-zugferd` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
22 tests · 229 PHP fixtures · 4 fuzz targets (counted by `kit readme`)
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
