# laravel-go-zugferd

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
The writer rejects forms, signature permissions and optional content by default.
Enabling `AllowCatalogLoss` discards those catalog entries, invalidates signatures
and can change which layers are visible. Use an unencrypted, flat source.
The issue date must be a complete calendar date (format 102, YYYYMMDD).

QuickDescriptor rounds exact decimal amounts half away from zero. For
example, 14.75 × 41.26 gives 608.59 even when PHP gives 608.58.


Go port of [`horstoeko/zugferd`](https://github.com/horstoeko/zugferd): build, read and validate ZUGFeRD and Factur-X invoices in Cross Industry Invoice XML.

| If you want to… | Read |
| --- | --- |
| Install the package and use it for the first time | [Getting started](getting-started.md) |
| Find the Go equivalent of a PHP call | [Migrating from PHP](migrating-from-php.md) |
Community package, not affiliated with Laravel.
