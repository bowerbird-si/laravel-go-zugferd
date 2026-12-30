# Hybrid PDF invoices

A Factur-X or ZUGFeRD invoice is a PDF/A-3 file with the invoice XML attached.

## Prepare the PDF

Start from a flat, unencrypted PDF/A file that shows the same invoice. This package adds the XML and the PDF/A-3
description. It can't repair missing fonts or colour profiles.

These files are refused:

- PDFs that already have attachments
- forms, signed files and files with layers, unless you set `AllowCatalogLoss`. That option removes those parts, which breaks a
  signature and can show hidden layers.

The invoice needs a full issue date (format 102, `YYYYMMDD`). `IssueDate` shows the date and its format.

Check the result with [veraPDF](https://verapdf.org) before you send invoices to customers.

## Options

| Field of `PDFOptions` | Default | What it does |
| --- | --- | --- |
| `Conformance` | `B` | PDF/A conformance level. `A` and `U` need a source that already meets them. |
| `Relationship` | `Data` for Minimum and Basic WL, else `Alternative` | How the XML relates to the PDF. Set `Source` if the PDF was made from the XML and the receiver asks for it. |
| `Extra` | none | More files to attach, such as a timesheet |
| `Metadata` | none | A callback that sets the title, author, subject or keywords |

The title, author, subject and keywords are templates. `%1$s` is the invoice number, `%2$s` the document type, `%3$s`
the seller and `%4$s` the date.

## Read a hybrid invoice

```go
package main

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-zugferd"
)

func receive(pdf []byte) error {
	invoice, err := zugferd.ReadPDF(pdf)
	if err != nil {
		return err
	}
	fmt.Println(invoice.Document.GetDocumentInformation().DocumentNo)
	for _, file := range invoice.Files {
		fmt.Printf("%s: %d bytes\n", file.SafeName(), len(file.Data))
	}
	return nil
}
```

The reader finds attachments called `factur-x.xml`, `xrechnung.xml`, `zugferd-invoice.xml` or `zugferd.xml`, in any
letter case. The other attachments are in the list of files.

A file name in a PDF is chosen by the sender. Never use it as a path. `SafeName` returns a plain ASCII name for a
download.

A PDF can be up to 64 MiB, and all attachments together up to 32 MiB. The Laravel service has its own lower limit,
see [Configuration](getting-started.md#configuration).
