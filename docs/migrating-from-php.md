# Migrating from PHP

| PHP | Go |
| --- | --- |
| `ZugferdDocumentBuilder::createNew` | `NewBuilder` |
| `setDocumentInformation` | `SetDocumentInformation` |
| `addNewPosition` | `AddNewPosition` |
| `getContent` | `XML` |
| `ZugferdDocumentReader::readAndGuessFromContent` | `Read` |
| `getDocumentInformation` | `GetDocumentInformation` |
| `firstDocumentPosition / nextDocumentPosition` | `Lines` |
| `validateDocument` | `Validate` |

Use input structures for methods with several optional arguments. Leave
unused strings empty. Use decimal text such as `"12.30"` for money and
`"0"` for an explicit zero. Call getters on each line to read its fields.
Repeated fields retain their order, including identifiers with the same scheme.

The file helper accepts caller-supplied content. It never opens a path from
an invoice. Supply a plain name ending in .pdf, .png, .jpg, .jpeg, .csv,
.xlsx or .ods. The extension determines the media type. Check the content
before serving it to anyone. The attachment getter returns base64 text.

See [Building and reading invoices](invoices.md) for validation and [Getting started](getting-started.md) for the
Laravel configuration.

## Ordering calls

Set a party before its address, identifiers and contacts. Setting that
party again replaces its previous details. Add a line before setting
its product or prices. Set a gross price before adding discounts to it.
Set document totals before supplying a foreign tax amount. If you omit
the exchange rate, the builder divides the foreign amount by the invoice
tax and rounds to five places. A zero invoice tax leaves the rate unset.

In Extended, successive payment terms create separate entries. In Basic WL,
Basic, EN 16931 and XRechnung, a later nonempty term replaces the previous
one. Minimum omits payment terms.
