package zugferd

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func page(t testing.TB) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/page.pdf")
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func TestHybrid(t *testing.T) {
	for i := range guidelines {
		q := NewQuickDescriptor(Profile(i))
		q.CreateInvoice("TEST", "2026-01-02", "EUR", "").SetSeller("Test & Co", "00000", "Test", "Test", "DE", "", "", "").SetBuyer("Buyer", "00000", "Test", "Test", "DE", "", "", "", "")
		q.AddTradeLineItemWithDiscount("1", "Test", "12", "1", "Discount", "2", "C62", "S", "VAT", "20").SetPrepaidAmount("1")
		x, e := q.XML()
		if e != nil {
			t.Fatal(e)
		}
		d, e := Read(x)
		if e != nil {
			t.Fatal(e)
		}
		if d.GetDocumentSummation().GrandTotalAmount != "27.60" {
			t.Fatal(string(x))
		}
		data, e := json.Marshal(d)
		if e != nil || !json.Valid(data) {
			t.Fatal(e)
		}
		converted, e := d.Convert(Minimum)
		if e != nil {
			t.Fatal(e)
		}
		mini, e := Read(converted)
		if e != nil || mini.Profile() != Minimum || len(mini.Lines()) != 0 {
			t.Fatal(e)
		}
		options := PDFOptions{Title: "%3$s %1$s", ShowAttachments: true, Extra: []Attachment{{Name: "test.csv", MIME: "text/csv", Data: []byte("test")}}}
		src := page(t)
		b, e := d.AttachPDF(src, options)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.HasPrefix(b, src) || !bytes.Contains(b, []byte("Test &amp; Co TEST")) {
			t.Fatal("metadata")
		}
		r, e := ReadPDF(b)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(r.Document.XML(), x) || len(r.Files) != 1 || string(r.Files[0].Data) != "test" {
			t.Fatal("content")
		}
		if _, e = d.AttachPDF(b, options); e == nil {
			t.Fatal("duplicate")
		}
	}
}
func FuzzReadPDF(f *testing.F) {
	x, err := NewBuilder(EN16931).XML()
	if err != nil {
		f.Fatal(err)
	}
	doc, err := Read(x)
	if err != nil {
		f.Fatal(err)
	}
	hybrid, err := doc.AttachPDF(page(f), PDFOptions{})
	if err != nil {
		f.Fatal(err)
	}
	f.Add(hybrid)
	f.Add(page(f))
	f.Add([]byte("%PDF-1.7\n%%EOF"))
	f.Fuzz(func(t *testing.T, b []byte) { _, _ = ReadPDF(b) })
}
func FuzzAttachPDF(f *testing.F) {
	f.Add(page(f))
	f.Add([]byte("%PDF-1.7\n%%EOF"))
	x, _ := NewBuilder(EN16931).XML()
	d, e := Read(x)
	if e != nil {
		f.Fatal(e)
	}
	f.Fuzz(func(t *testing.T, b []byte) { _, _ = d.AttachPDF(b, PDFOptions{}) })
}

func TestNumberSettings(t *testing.T) {
	s := DefaultSettings()
	s.SetUnitAmountDecimals(4)
	s.Amount = 0
	s.Thousands = " "
	b := NewBuilder(Extended).WithSettings(s)
	b.AddNewPosition(AddNewPositionInput{Lineid: "1"})
	b.SetDocumentPositionNetPrice(SetDocumentPositionNetPriceInput{Amount: "2.34567"})
	b.SetDocumentPositionLineSummation("1234.56")
	x, err := b.XML()
	if err != nil || !bytes.Contains(x, []byte(">2.3457<")) || !bytes.Contains(x, []byte(">1 235<")) {
		t.Fatal(err, string(x))
	}
}
