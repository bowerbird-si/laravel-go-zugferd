package zugferd_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-zugferd"
)

func Example() {
	invoice := zugferd.NewBuilder(zugferd.EN16931)
	invoice.SetDocumentInformation(zugferd.SetDocumentInformationInput{
		DocumentNo: "DEMO-1", DocumentTypeCode: "380",
		DocumentDate: "2026-01-15", InvoiceCurrency: "EUR",
	})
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
	fmt.Println(document.GetDocumentInformation().DocumentNo)
	// Output: DEMO-1
}
