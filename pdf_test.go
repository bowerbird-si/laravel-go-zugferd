package zugferd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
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
	x, err := NewQuickDescriptor(EN16931).CreateInvoice("TEST", "2026-01-02", "EUR", "").XML()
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
	x, _ := NewQuickDescriptor(EN16931).CreateInvoice("TEST", "2026-01-02", "EUR", "").XML()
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

func TestQuickAmounts(t *testing.T) {
	for _, c := range [][3]string{{"10.991", "25", "274.78"}, {"3.135", "3205", "10047.68"}, {"1.005", "1", "1.01"}, {"14.75", "41.26", "608.59"}, {"5.00", "3.759", "18.80"}, {"-1.005", "1", "-1.01"}} {
		q := NewQuickDescriptor(EN16931)
		q.AddTradeLineItem("1", "Test", c[0], c[1], "C62", "0", "", "S", "VAT", "19")
		x, err := q.XML()
		if err != nil {
			t.Fatal(err)
		}
		d, err := Read(x)
		if err != nil {
			t.Fatal(err)
		}
		if got := d.GetDocumentSummation().LineTotalAmount; got != c[2] {
			t.Fatalf("%v: %s", c, got)
		}
	}
	q := NewQuickDescriptor(EN16931)
	for _, rate := range []string{"19", "19.0", "19.00"} {
		q.AddTradeLineItem("1", "Test", "0.03", "1", "C62", "0", "", "S", "VAT", rate)
	}
	x, err := q.XML()
	if err != nil {
		t.Fatal(err)
	}
	d, err := Read(x)
	if err != nil || len(d.Taxes()) != 1 || d.GetDocumentSummation().TaxTotalAmount != "0.02" {
		t.Fatalf("VAT: %s %v", x, err)
	}
	if _, err = NewQuickDescriptor(EN16931).AddTradeLineItem("1", "Test", "999999999999", "999999999999", "C62", "0", "", "S", "VAT", "19").XML(); err == nil {
		t.Fatal("line range")
	}
	if _, err = NewQuickDescriptor(EN16931).SetVatExemptionReason("E", "VAT", "0", "", "Test").XML(); err == nil {
		t.Fatal("missing group")
	}
}
func TestPDFCatalog(t *testing.T) {
	src := page(t)
	x, err := NewQuickDescriptor(EN16931).CreateInvoice("TEST", "2026-01-02", "EUR", "").XML()
	if err != nil {
		t.Fatal(err)
	}
	d, err := Read(x)
	if err != nil {
		t.Fatal(err)
	}
	form := bytes.Replace(src, []byte("/Metadata"), []byte("/AcroForm"), 1)
	for _, v := range [][]byte{append([]byte("X"), src...), bytes.Replace(src, []byte("/Size 7"), []byte("/Size 2"), 1), form} {
		if _, err = d.AttachPDF(v, PDFOptions{}); err == nil {
			t.Fatal("unexpected catalog")
		}
	}
	out, err := d.AttachPDF(form, PDFOptions{AllowCatalogLoss: true})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(out, []byte("/ID [<0123456789abcdef0123456789abcdef>")) {
		t.Fatal("ID")
	}
	varied := bytes.Replace(src, []byte("/Contents 4 0 R"), []byte("/Contents 9 0 R"), 1)
	varied = bytes.Replace(varied, []byte("<0123456789abcdef0123456789abcdef>"), []byte("<>"), 1)
	revised, err := d.AttachPDF(varied, PDFOptions{})
	if err != nil || !bytes.Contains(revised, []byte("xref\n10 6\n")) {
		t.Fatalf("revision: %v", err)
	}
	indirect := bytes.Replace(out, []byte("/F (factur-x.xml)"), []byte("/F 7 0 R         "), 1)
	start := bytes.Index(indirect, []byte("7 0 obj\n")) + len("7 0 obj\n")
	end := start + bytes.Index(indirect[start:], []byte("endobj"))
	copy(indirect[start:end], fmt.Sprintf("%-*s", end-start, "(factur-x.xml)"))
	if _, err = ReadPDF(indirect); err != nil {
		t.Fatal(err)
	}
	conflict := bytes.Replace(out, []byte("/UF 10 0 R"), []byte("/UF 11 0 R"), 1)
	if _, err = ReadPDF(conflict); err == nil {
		t.Fatal("streams")
	}
	other := bytes.Replace(out, []byte("/F (factur-x.xml)"), []byte("/F (different.xx)"), 1)
	if _, err = ReadPDF(other); err == nil {
		t.Fatal("names")
	}
	a := Attachment{Name: "../file\\a\r\n:"}
	if a.SafeName() != "_file_a___" {
		t.Fatal(a.SafeName())
	}
}

func TestAssociatedStreams(t *testing.T) {
	x, err := NewQuickDescriptor(EN16931).CreateInvoice("TEST", "2026-01-02", "EUR", "").XML()
	if err != nil {
		t.Fatal(err)
	}
	d, err := Read(x)
	if err != nil {
		t.Fatal(err)
	}
	var options PDFOptions
	for i := 0; i < 63; i++ {
		options.Extra = append(options.Extra, Attachment{Name: fmt.Sprintf("a%02d.txt", i), Data: []byte("test")})
	}
	out, err := d.AttachPDF(page(t), options)
	if err != nil {
		t.Fatal(err)
	}
	for i := 12; i <= 134; i += 2 {
		old := fmt.Sprintf("/EF << /F %d 0 R /UF %d 0 R", i, i)
		newRef := fmt.Sprintf("/EF << /F %*d 0 R /UF %*d 0 R", len(fmt.Sprint(i)), 10, len(fmt.Sprint(i)), 10)
		out = bytes.Replace(out, []byte(old), []byte(newRef), 1)
	}
	if _, err = ReadPDF(out); err == nil {
		t.Fatal("shared stream")
	}
}
func TestDocumentAttributes(t *testing.T) {
	var attrs strings.Builder
	for i := 0; i < 64; i++ {
		fmt.Fprintf(&attrs, " a%d=\"\"", i)
	}
	data := "<root>" + strings.Repeat("<a"+attrs.String()+"/>", 3126) + "</root>"
	if _, err := Read([]byte(data)); !errors.Is(err, ErrAttributeLimitExceeded) {
		t.Fatal(err)
	}
}
