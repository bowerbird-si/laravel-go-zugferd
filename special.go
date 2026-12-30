package zugferd

import (
	"encoding/base64"
	"errors"
	"io"
	"path/filepath"
	"strconv"
	"strings"
)

func attachmentType(name string, args []string) (string, error) {
	var filename, encoded string
	switch name {
	case "addDocumentAdditionalReferencedDocument":
		filename, encoded = args[6], args[7]
	case "addDocumentInvoiceSupportingDocumentWithBase64Data":
		filename, encoded = args[1], args[2]
	default:
		return "", nil
	}
	if filename == "" && encoded == "" {
		return "", nil
	}
	if filename == "" || strings.ContainsAny(filename, "/\\") || encoded == "" {
		return "", errors.New("zugferd: provide a plain filename and base64 attachment")
	}
	if _, err := base64.StdEncoding.Strict().DecodeString(encoded); err != nil {
		return "", errors.New("zugferd: invalid base64 attachment")
	}
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".csv":
		return "text/csv", nil
	case ".pdf":
		return "application/pdf", nil
	case ".png":
		return "image/png", nil
	case ".jpeg", ".jpg":
		return "image/jpeg", nil
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", nil
	case ".ods":
		return "application/vnd.oasis.opendocument.spreadsheet", nil
	}
	return "", errors.New("zugferd: unsupported attachment extension")
}

// AddDocumentInvoiceSupportingDocumentWithFile takes a caller-opened file.
// The name is metadata only. The builder never opens paths from an invoice.
func (b *Builder) AddDocumentInvoiceSupportingDocumentWithFile(id, filename, name string, file io.Reader) *Builder {
	if b.err != nil {
		return b
	}
	if file == nil {
		b.err = errors.New("zugferd: missing attachment reader")
		return b
	}
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		b.err = err
		return b
	}
	if len(data) > maxBytes {
		b.err = ErrDocumentTooLarge
		return b
	}
	return b.apply("addDocumentInvoiceSupportingDocumentWithBase64Data", id, filename, base64.StdEncoding.EncodeToString(data), name)
}

// Discount is one early-payment option in addDocumentPaymentTermXRechnung.
type Discount struct {
	// Days is the number of days available for this discount.
	Days uint32
	// Percent is the discount percentage.
	Percent string
	// Basis is the optional amount used to calculate the discount.
	Basis string
}

// AddDocumentPaymentTermXRechnung formats the structured discount lines in addDocumentPaymentTermXRechnung.
func (b *Builder) AddDocumentPaymentTermXRechnung(description, dueDate, mandate string, discounts []Discount) *Builder {
	if description == "" || b.err != nil {
		return b
	}
	var text strings.Builder
	for _, d := range discounts {
		pct, err := FormatDecimal(d.Percent)
		if err != nil {
			b.err = err
			return b
		}
		text.WriteString("#SKONTO#TAGE=" + strconv.FormatUint(uint64(d.Days), 10) + "#PROZENT=" + pct + "#")
		if d.Basis != "" {
			basis, err := FormatDecimal(d.Basis)
			if err != nil {
				b.err = err
				return b
			}
			text.WriteString("BASISBETRAG=" + basis + "#")
		}
		if text.Len() > maxBytes {
			b.err = ErrDocumentTooLarge
			return b
		}
		text.WriteByte('\n')
	}
	if len(description) > maxBytes {
		b.err = ErrDocumentTooLarge
		return b
	}
	text.WriteString(description)
	return b.apply("addDocumentPaymentTerm", strings.Trim(text.String(), " \t\r\n\x00\v"), dueDate, mandate)
}

// LogisticsTax groups the parallel tax arguments of addDocumentLogisticsServiceCharge.
type LogisticsTax struct {
	// TypeCode identifies the tax.
	TypeCode string
	// CategoryCode identifies the tax category.
	CategoryCode string
	// Rate is a decimal percentage.
	Rate string
}

// AddDocumentLogisticsServiceCharge adds a shipping or service charge and its taxes.
func (b *Builder) AddDocumentLogisticsServiceCharge(description, amount string, taxes []LogisticsTax) *Builder {
	b.apply("addDocumentLogisticsServiceCharge", description, amount)
	if b.mask == 16 {
		for _, tax := range taxes {
			if b.err != nil {
				break
			}
			b.apply("logisticsTax", tax.TypeCode, tax.CategoryCode, tax.Rate)
		}
	}
	return b
}
