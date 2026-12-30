# Getting started

Install the package for Laravel for Go 0.7.

```sh
go get github.com/bowerbird-si/laravel-go-zugferd@v0.1.0
```

This example builds a complete invoice, checks it and reads the totals back. It needs no Laravel application.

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

`QuickDescriptor` calculates the line totals, the VAT per rate and the invoice totals. Units and tax categories are the
codes of the standard: `HUR` is an hour, `C62` a piece and `S` the standard VAT category.

## Send a hybrid invoice from an application

A hybrid invoice is a normal PDF with the XML inside: people read the PDF, accounting software reads the XML.

Add `laravelzugferd.New` to `Packages` in `laravel.Options`, then call `laravelzugferd.From` in a handler.

```go
package main

import (
	"bytes"
	"net/http"
	"os"

	"github.com/bowerbird-si/laravel-go-zugferd"
	"github.com/bowerbird-si/laravel-go-zugferd/laravelzugferd"
	"go.laravel.com/web"
)

// Download sends the printed invoice with its XML inside.
func Download(r *web.Request) *web.Response {
	printed, err := os.ReadFile("storage/app/invoices/2026-001.pdf")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	xml, err := os.ReadFile("storage/app/invoices/2026-001.xml")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	service := laravelzugferd.From(r.Context())
	invoice, err := service.AttachPDF(printed, bytes.NewReader(xml), zugferd.PDFOptions{})
	if err != nil {
		return web.Abort(http.StatusUnprocessableEntity)
	}
	return web.Attachment("invoice-2026-001.pdf", bytes.NewReader(invoice))
}
```

The source must be a PDF/A file. [Hybrid PDF invoices](hybrid-pdf.md) explains what it has to look like and how
to read one that you receive.

## Configuration

`laravelzugferd.New` takes a function that changes the defaults, or nil to keep them.

| Field of `Config` | Default | What it does |
| --- | --- | --- |
| `Profile` | EN 16931 | The profile that `Service.Builder` starts with. |
| `MaxBytes` | 10 MiB | Largest invoice XML. It can only be lowered. |
| `MaxPDFBytes` | 32 MiB | Largest PDF. The maximum is 64 MiB. |

Continue with [Building and reading invoices](invoices.md).
