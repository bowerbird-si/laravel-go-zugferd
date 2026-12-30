package zugferd

import (
	"errors"
	"strings"
	"testing"
)

func sample(id string) string {
	return `<CrossIndustryInvoice xmlns="` + rsm + `" xmlns:a="` + ram + `">
 <ExchangedDocumentContext><a:GuidelineSpecifiedDocumentContextParameter><a:ID>` + id + `</a:ID></a:GuidelineSpecifiedDocumentContextParameter></ExchangedDocumentContext>
 <ExchangedDocument><a:ID>TEST &amp; 紙</a:ID><a:IssueDateTime><d:DateTimeString xmlns:d="` + udt + `" format="102">20240229</d:DateTimeString></a:IssueDateTime></ExchangedDocument>
 <SupplyChainTradeTransaction>
 <a:IncludedSupplyChainTradeLineItem/><a:IncludedSupplyChainTradeLineItem/>
 <a:ApplicableHeaderTradeSettlement><a:ApplicableTradeTax/><a:SpecifiedTradeAllowanceCharge/><a:SpecifiedTradePaymentTerms/></a:ApplicableHeaderTradeSettlement>
 </SupplyChainTradeTransaction></CrossIndustryInvoice>`
}

func TestRead(t *testing.T) {
	for i := range guidelines {
		p := Profile(i)
		for _, id := range []string{p.Guideline(), strings.ReplaceAll(p.Guideline(), "factur-x.eu:1p0", "zugferd.de:2p0")} {
			xml := sample(id)
			d, err := Read([]byte(xml))
			if err != nil {
				t.Fatal(err)
			}
			if d.Profile() != p || d.Header().Field("ID").Text() != "TEST & 紙" {
				t.Fatal("header")
			}
			if date, format := d.IssueDate(); date != "20240229" || format != "102" {
				t.Fatal(date, format)
			}
			if len(d.Lines()) != 2 || len(d.Taxes()) != 1 || len(d.AllowancesAndCharges()) != 1 || len(d.PaymentTerms()) != 1 {
				t.Fatal("iteration")
			}
			err = d.ValidateWith(func(got Profile, input []byte) error {
				if string(input) != xml || got != p {
					t.Fatal("changed input")
				}
				return errors.ErrUnsupported
			})
			if !errors.Is(err, errors.ErrUnsupported) {
				t.Fatal(err)
			}
		}
	}
}
func TestInvalidInput(t *testing.T) {
	xml := sample(Extended.Guideline())
	for _, input := range []string{"", sample("unknown"), "<!DOCTYPE x>" + xml, xml + xml, strings.ReplaceAll(xml, ram, "urn:foreign"), strings.ReplaceAll(xml, "&amp;", "&undefined;"), strings.Repeat("<a>", 65) + strings.Repeat("</a>", 65)} {
		if _, err := Read([]byte(input)); err == nil {
			t.Fatal("accepted invalid XML")
		}
	}
}
func FuzzRead(f *testing.F) {
	f.Add([]byte(sample(EN16931.Guideline())))
	f.Add([]byte("<!DOCTYPE x>"))
	f.Fuzz(func(t *testing.T, data []byte) { _, _ = Read(data) })
}
func FuzzGuideline(f *testing.F) {
	f.Add(Minimum.Guideline())
	f.Add("&unknown;")
	f.Fuzz(func(t *testing.T, id string) {
		if len(id) < 65536 {
			_, _ = Read([]byte(sample(id)))
		}
	})
}

func TestFields(t *testing.T) {
	xml := strings.Replace(sample(Extended.Guideline()), "<a:ApplicableHeaderTradeSettlement>", `
 <a:ApplicableHeaderTradeAgreement><a:SellerTradeParty>
 <a:SpecifiedTaxRegistration><a:ID schemeID="VA">INVALID-TEST</a:ID></a:SpecifiedTaxRegistration>
 </a:SellerTradeParty></a:ApplicableHeaderTradeAgreement>
 <a:ApplicableHeaderTradeSettlement><a:TaxCurrencyCode>USD</a:TaxCurrencyCode><a:InvoiceCurrencyCode>EUR</a:InvoiceCurrencyCode>
 <a:SpecifiedTradeSettlementHeaderMonetarySummation>
 <a:TaxTotalAmount currencyID="USD">2.00</a:TaxTotalAmount>
 <a:TaxTotalAmount currencyID="EUR">1.80</a:TaxTotalAmount>
 </a:SpecifiedTradeSettlementHeaderMonetarySummation>`, 1)
	d, err := Read([]byte(xml))
	if err != nil {
		t.Fatal(err)
	}
	if d.GetDocumentInformation().DocumentDate != "20240229" || d.GetDocumentInformation().DocumentNo != "TEST & 紙" {
		t.Fatal("information")
	}
	if d.GetDocumentSummation().TaxTotalAmount != "1.80" || d.GetDocumentForeignCurrency().ForeignTaxAmount != "2.00" {
		t.Fatal("currency")
	}
	ids := d.GetDocumentSellerTaxRegistration()
	if len(ids) != 1 || ids[0].SchemeID != "VA" || ids[0].Identifier != "INVALID-TEST" {
		t.Fatal("registration")
	}
}

func TestDecimal(t *testing.T) {
	for in, want := range map[string]string{"-.005": "-0.01", "-0.004": "0.00", "+001.": "1.00", "999.999": "1000.00", " 1.005 ": "1.01", "0.125": "0.13", "12": "12.00"} {
		got, err := FormatDecimal(in)
		if got != want || err != nil {
			t.Fatal(in, got, err)
		}
	}
	for _, input := range []string{"", "+", ".", "0..", "1e3", "\x00", "０"} {
		if _, err := FormatDecimal(input); err == nil {
			t.Fatal("invalid number accepted")
		}
	}
}

func TestCharacterReferences(t *testing.T) {
	xml := sample(EN16931.Guideline())
	if _, err := Read([]byte(strings.Replace(xml, "&amp;", "&#xD800;", 1))); !errors.Is(err, ErrMalformedXML) {
		t.Fatal(err)
	}
	if _, err := Read([]byte(strings.Replace(xml, "&amp;", "<![CDATA[&#xD800;]]>", 1))); err != nil {
		t.Fatal(err)
	}
}
