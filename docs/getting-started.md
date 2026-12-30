# Getting started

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
