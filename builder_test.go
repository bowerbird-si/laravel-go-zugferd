package zugferd

import (
	"errors"
	"testing"
)

func TestBuild(t *testing.T) {
	for i := range guidelines {
		p := Profile(i)
		b := NewBuilder(p)
		b.SetDocumentInformation(SetDocumentInformationInput{DocumentNo: "TEST-1 & 紙", DocumentTypeCode: "380", DocumentDate: "2024-02-29", InvoiceCurrency: "EUR"})
		b.SetDocumentSeller(SetDocumentSellerInput{Name: "Test Seller"})
		b.SetDocumentBuyer(SetDocumentBuyerInput{Name: "Test Buyer"})
		for _, id := range []string{"1", "2"} {
			b.AddNewPosition(AddNewPositionInput{Lineid: id})
			b.SetDocumentPositionProductDetails(SetDocumentPositionProductDetailsInput{Name: "Paper"})
			b.SetDocumentPositionNetPrice(SetDocumentPositionNetPriceInput{Amount: "2.00"})
			b.SetDocumentPositionQuantity(SetDocumentPositionQuantityInput{BilledQuantity: "1", BilledQuantityUnitCode: "C62"})
			b.AddDocumentPositionTax(AddDocumentPositionTaxInput{CategoryCode: "Z", TypeCode: "VAT", RateApplicablePercent: "0"})
			b.SetDocumentPositionLineSummation("2.00")
		}
		b.SetDocumentSummation(SetDocumentSummationInput{GrandTotalAmount: "4", DuePayableAmount: "4", TaxBasisTotalAmount: "4", LineTotalAmount: "4", TaxTotalAmount: "0"})
		xml, err := b.XML()
		if err != nil {
			t.Fatal(err)
		}
		d, err := Read(xml)
		if err != nil {
			t.Fatal(err)
		}
		if d.Profile() != p || d.GetDocumentInformation().DocumentNo != "TEST-1 & 紙" || d.GetDocumentSummation().GrandTotalAmount != "4.00" {
			t.Fatal("round trip")
		}
		if issues := d.Validate(); len(issues) > 0 {
			t.Fatal(issues)
		}
		want := 2
		if p == Minimum || p == BasicWL {
			want = 0
		}
		if len(d.Lines()) != want {
			t.Fatal("line count", p)
		}
	}
}
func TestBuilderFailure(t *testing.T) {
	if _, err := NewBuilder(Extended).SetDocumentSummation(SetDocumentSummationInput{GrandTotalAmount: "abc"}).XML(); !errors.Is(err, ErrDecimal) {
		t.Fatal(err)
	}
	xml, err := NewBuilder(Extended).XML()
	if err != nil {
		t.Fatal(err)
	}
	d, err := Read(xml)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Validate()) != 7 {
		t.Fatal(d.Validate())
	}
}
