# Getting started

## Turn an invoice PDF into Factur-X in Laravel

Register `laravelzugferd.New(nil)` and inject the service. Supply the invoice XML and a matching PDF/A source.

```go
import (
    "bytes"
    "github.com/bowerbird-si/laravel-go-zugferd"
    "github.com/bowerbird-si/laravel-go-zugferd/laravelzugferd"
)

func facturX(service *laravelzugferd.Service, pdf, xml []byte) ([]byte, error) {
    return service.AttachPDF(pdf, bytes.NewReader(xml), zugferd.PDFOptions{})
}
```

Validate the result with veraPDF before distribution. Embedding the invoice
cannot repair missing fonts, colour spaces or other problems in the source.
Use a flat invoice PDF. The writer retains the original page tree and replaces
catalog metadata. Existing name trees and associated files are rejected.
Do not use signed, encrypted, interactive or tagged PDFs that must retain
their catalog features.


This page shows how to add laravel-go-zugferd to a project and where to go from there.

Add the module:

```sh
go get github.com/bowerbird-si/laravel-go-zugferd
```

Then follow the quick start in the [README](https://github.com/bowerbird-si/laravel-go-zugferd#quick-start).

## Choosing a profile

Choose Minimum, Basic WL, Basic, EN 16931, Extended or an XRechnung version
when creating the builder. A profile controls which fields reach the XML.
For example, Minimum omits invoice lines. The reader detects the guideline
from the document context.

Start a position before assigning its product, quantity, unit price, taxes
and line total. Add document taxes and supply the totals in the invoice
currency. The builder formats amounts and leaves the arithmetic to you.
Check the serialization result for errors before sending or storing XML.

## Reading an upload

Limit uploads before buffering them. The default XML limit is 10 MiB.
The reader rejects DTDs and external entities. An attachment filename is
metadata supplied by the sender. Choose your own destination if saving it.

Call `zugferd.Read` and range over `Lines()`, `Taxes()`,
`AllowancesAndCharges()` and `PaymentTerms()`. Check `Validate()` for
missing fields. Pass a function to `ValidateWith` for official validation.

The callback receives the detected profile and original XML. Select the
appropriate local rules, disable network access in the validator and return
an error if validation fails or the tool cannot run. A successful parse
alone gives no guarantee that a recipient will accept an invoice.

## Reading products and taxes

Use the typed getters for values. For example, after reading the document
in the quick start, you can list product names and tax amounts separately.

```go
for _, line := range document.Lines() {
    fmt.Println(line.GetDocumentPositionProductDetails().Name)
}
for _, tax := range document.GetDocumentTax() {
    fmt.Println(tax.CategoryCode, tax.CalculatedAmount)
}
```

A document with a header alone yields no products or taxes. A line with
a missing product name yields an empty string. Preserve the difference
between a missing amount and an explicit `0.00` when importing data.

## Laravel

Register `laravelzugferd.New(nil)` to use EN 16931, or pass a function
that sets `Config.Profile` and `Config.MaxBytes`. Resolve the shared
`*laravelzugferd.Service` and call `Builder()` or `ReadXML(reader)`.

## Reading and writing hybrid invoices

Use `ReadPDF` or `Service.ReadPDF`. Inspect `Document.XML()` and `Files`. Configure `PDFOptions` when writing.
The reader recognizes factur-x.xml, xrechnung.xml, ZUGFeRD-invoice.xml
and zugferd-invoice.xml. The writer chooses Data for Minimum and Basic WL
and Alternative for the other profiles. Choose Source explicitly when the
PDF was rendered from the XML and the recipient requires that relationship.

The default conformance level is B. Templates support `%s`, `%%` and
`%1$s` through `%4$s` for invoice number, document kind, seller and date.
A nonempty metadata callback result takes priority. Additional files use
Supplement by default. Names are metadata. Never open them as paths.

The PDF input limit is 64 MiB. The reader limits associated file traversal
to 256 visits and depth 12, with a combined attachment budget of 32 MiB.
The PDF parser also bounds object counts, nesting and decompression.

## Quick invoices and conversion

Use QuickDescriptor to group line totals, document adjustments and VAT.
Set the prepaid amount before finishing. Use identical rate strings within
a VAT group. Settings apply to subsequent fields on a single builder.
Converting to a narrower profile discards unsupported fields and extensions.
Check required fields and business rules after conversion. JSON export
preserves the element order in a tree of names, attributes, text and children.
