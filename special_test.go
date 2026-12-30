package zugferd

import (
	"strings"
	"testing"
)

func TestSettlement(t *testing.T) {
	b := NewBuilder(Extended)
	b.SetDocumentInformation(SetDocumentInformationInput{InvoiceCurrency: "EUR"})
	b.SetDocumentSummation(SetDocumentSummationInput{TaxTotalAmount: "7"})
	b.AddDocumentPaymentTermXRechnung("Test", "", "", []Discount{{7, "1.23", "9"}, {14, "1", ""}})
	b.AddDocumentLogisticsServiceCharge("Test", "1.23", []LogisticsTax{{"VAT", "S", "21"}, {"VAT", "Z", "0"}})
	for _, tc := range []struct{ amount, rate, want string }{{"10.02", "", "1.43143"}, {"11", "", "1.57143"}, {"11", "1.20", "1.2"}} {
		b.SetForeignCurrency(SetForeignCurrencyInput{ForeignCurrencyCode: "USD", ForeignTaxAmount: tc.amount, ExchangeRate: tc.rate})
		xml, err := b.XML()
		if err != nil {
			t.Fatal(err)
		}
		s := string(xml)
		if strings.Count(s, `currencyID="USD"`) != 1 || !strings.Contains(s, "<ram:ConversionRate>"+tc.want+"</ram:ConversionRate>") || strings.Count(s, "<ram:AppliedTradeTax>") != 2 || !strings.Contains(s, "#SKONTO#TAGE=7#PROZENT=1.23#BASISBETRAG=9.00#\n#SKONTO#TAGE=14#PROZENT=1.00#\nTest") {
			t.Fatal(s)
		}
	}
}
func TestSupportingDocument(t *testing.T) {
	b := NewBuilder(EN16931)
	b.AddDocumentInvoiceSupportingDocumentWithFile("DATA", "test.csv", "Test", strings.NewReader("TEST"))
	xml, err := b.XML()
	if err != nil {
		t.Fatal(err)
	}
	d, err := Read(xml)
	if err != nil {
		t.Fatal(err)
	}
	refs := d.GetDocumentAdditionalReferencedDocument()
	if len(refs) != 1 || refs[0].Base64Data != "VEVTVA==" || refs[0].BinaryMimeCode != "text/csv" || refs[0].BinaryFilename != "test.csv" {
		t.Fatal(refs)
	}
	b.AddDocumentInvoiceSupportingDocumentWithFile("DATA", "../test.csv", "Test", strings.NewReader("TEST"))
	if _, err = b.XML(); err == nil {
		t.Fatal("expected invalid name")
	}
}

func TestRepeatedSetters(t *testing.T) {
	for _, p := range []Profile{EN16931, Extended} {
		b := NewBuilder(p)
		b.AddDocumentSellerId("UNUSED")
		b.SetDocumentPositionLineSummation("5")
		b.SetDocumentSeller(SetDocumentSellerInput{Name: "First", Id: "OLD"})
		b.SetDocumentSeller(SetDocumentSellerInput{Name: "Second"})
		b.SetDocumentSellerAddress(SetDocumentSellerAddressInput{Country: "DE"})
		b.SetDocumentSellerAddress(SetDocumentSellerAddressInput{})
		b.AddDocumentPaymentTerm(AddDocumentPaymentTermInput{Description: "First"})
		b.AddDocumentPaymentTerm(AddDocumentPaymentTermInput{Description: "Second"})
		b.AddDocumentPaymentTerm(AddDocumentPaymentTermInput{})
		xml, err := b.XML()
		if err != nil {
			t.Fatal(err)
		}
		d, err := Read(xml)
		if err != nil {
			t.Fatal(err)
		}
		want := 1
		if p == Extended {
			want = 2
		}
		if len(d.Lines()) != 0 || len(d.PaymentTerms()) != want || strings.Contains(string(xml), "OLD") || !strings.Contains(string(xml), "<ram:CountryID>DE</ram:CountryID>") {
			t.Fatal(string(xml))
		}
	}
}
