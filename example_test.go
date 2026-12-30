package zugferd_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-zugferd"
)

func Example() {
	invoice := zugferd.NewQuickDescriptor(zugferd.EN16931).
		CreateInvoice("2026-001", "2026-01-15", "EUR", "").
		SetSupplyChainEvent("2026-01-14").
		SetSeller("Example Studio", "9000", "Gent", "Voorbeeldstraat 1", "BE", "", "", "").
		AddSellerTaxRegistration("BE0000000000", "VA").
		SetBuyer("Sample Shop", "1000", "Brussels", "Rue Exemple 2", "BE", "PO-17", "", "", "").
		AddTradeLineItem("1", "Website design", "75.00", "8", "HUR", "", "", "S", "VAT", "21").
		AddTradeLineItem("2", "Printed manual", "12.50", "2", "C62", "", "", "S", "VAT", "6").
		SetPaymentTerms("Pay within 30 days", "2026-02-14")
	xml, err := invoice.XML()
	if err != nil {
		fmt.Println(err)
		return
	}

	document, err := zugferd.Read(xml)
	if err != nil {
		fmt.Println(err)
		return
	}
	totals := document.GetDocumentSummation()
	fmt.Println("missing fields:", len(document.Validate()))
	fmt.Println(totals.TaxBasisTotalAmount, totals.TaxTotalAmount, totals.GrandTotalAmount)
	// Output:
	// missing fields: 0
	// 625.00 127.50 752.50
}
