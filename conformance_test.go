package zugferd_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	z "github.com/bowerbird-si/laravel-go-zugferd"
)

func TestPHPSetters(t *testing.T) {
	data, err := os.ReadFile("testdata/conformance/setters.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			ID  string
			Out struct {
				Ops     [][]string
				Outputs []struct {
					Profile z.Profile
					SHA256  string
				}
			}
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Cases) != 182 {
		t.Fatal("unexpected setter count")
	}
	for _, c := range fixture.Cases {
		t.Run(c.ID, func(t *testing.T) {
			if len(c.Out.Outputs) != 6 {
				t.Fatal("missing profile")
			}
			for _, want := range c.Out.Outputs {
				xml := makeXML(want.Profile, c.Out.Ops)
				if fmt.Sprintf("%x", sha256.Sum256([]byte(xml))) != want.SHA256 {
					t.Errorf("different XML for profile %d", want.Profile)
				}
			}
		})
	}
}
func TestPHPReader(t *testing.T) {
	data, err := os.ReadFile("testdata/conformance/reader.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			ID  string
			Out struct {
				XML     string
				Profile *z.Profile
			}
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Cases) != 14 {
		t.Fatal("unexpected reader count")
	}
	for _, c := range fixture.Cases {
		doc, err := z.Read([]byte(c.Out.XML))
		if (err == nil) != (c.Out.Profile != nil) || err == nil && doc.Profile() != *c.Out.Profile {
			t.Errorf("%s: different reader result", c.ID)
		}
	}
}
func makeXML(profile z.Profile, ops [][]string) string {
	b := z.NewBuilder(profile)
	for _, op := range ops {
		arg := func(i int) string {
			if i+1 >= len(op) {
				return ""
			}
			return op[i+1]
		}
		switch op[0] {
		case "setDocumentInformation":
			b.SetDocumentInformation(z.SetDocumentInformationInput{DocumentNo: arg(0), DocumentTypeCode: arg(1), DocumentDate: arg(2), InvoiceCurrency: arg(3), DocumentName: arg(4), DocumentLanguage: arg(5), EffectiveSpecifiedPeriod: arg(6)})
		case "setDocumentGeneralPaymentInformation":
			b.SetDocumentGeneralPaymentInformation(z.SetDocumentGeneralPaymentInformationInput{CreditorReferenceID: arg(0), PaymentReference: arg(1)})
		case "setDocumentBuyerReference":
			b.SetDocumentBuyerReference(arg(0))
		case "setDocumentRoutingId":
			b.SetDocumentRoutingId(arg(0))
		case "setDocumentBusinessProcess":
			b.SetDocumentBusinessProcess(arg(0))
		case "setIsDocumentCopy":
			b.SetIsDocumentCopy()
		case "setIsTestDocument":
			b.SetIsTestDocument()
		case "setForeignCurrency":
			b.SetForeignCurrency(z.SetForeignCurrencyInput{ForeignCurrencyCode: arg(0), ForeignTaxAmount: arg(1), ExchangeRate: arg(2)})
		case "addDocumentNote":
			b.AddDocumentNote(z.AddDocumentNoteInput{Content: arg(0), ContentCode: arg(1), SubjectCode: arg(2)})
		case "setDocumentSeller":
			b.SetDocumentSeller(z.SetDocumentSellerInput{Name: arg(0), Id: arg(1), Description: arg(2)})
		case "addDocumentSellerId":
			b.AddDocumentSellerId(arg(0))
		case "addDocumentSellerGlobalId":
			b.AddDocumentSellerGlobalId(z.AddDocumentSellerGlobalIdInput{GlobalID: arg(0), GlobalIDType: arg(1)})
		case "addDocumentSellerTaxRegistration":
			b.AddDocumentSellerTaxRegistration(z.AddDocumentSellerTaxRegistrationInput{TaxRegType: arg(0), TaxRegId: arg(1)})
		case "addDocumentSellerVATRegistrationNumber":
			b.AddDocumentSellerVATRegistrationNumber(arg(0))
		case "addDocumentSellerTaxNumber":
			b.AddDocumentSellerTaxNumber(arg(0))
		case "setDocumentSellerAddress":
			b.SetDocumentSellerAddress(z.SetDocumentSellerAddressInput{LineOne: arg(0), LineTwo: arg(1), LineThree: arg(2), PostCode: arg(3), City: arg(4), Country: arg(5), SubDivision: arg(6)})
		case "setDocumentSellerLegalOrganisation":
			b.SetDocumentSellerLegalOrganisation(z.SetDocumentSellerLegalOrganisationInput{LegalOrgId: arg(0), LegalOrgType: arg(1), LegalOrgName: arg(2)})
		case "setDocumentSellerContact":
			b.SetDocumentSellerContact(z.SetDocumentSellerContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "addDocumentSellerContact":
			b.AddDocumentSellerContact(z.AddDocumentSellerContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "setDocumentSellerCommunication":
			b.SetDocumentSellerCommunication(z.SetDocumentSellerCommunicationInput{UriScheme: arg(0), Uri: arg(1)})
		case "setDocumentBuyer":
			b.SetDocumentBuyer(z.SetDocumentBuyerInput{Name: arg(0), Id: arg(1), Description: arg(2)})
		case "addDocumentBuyerId":
			b.AddDocumentBuyerId(arg(0))
		case "addDocumentBuyerGlobalId":
			b.AddDocumentBuyerGlobalId(z.AddDocumentBuyerGlobalIdInput{GlobalID: arg(0), GlobalIDType: arg(1)})
		case "addDocumentBuyerTaxRegistration":
			b.AddDocumentBuyerTaxRegistration(z.AddDocumentBuyerTaxRegistrationInput{TaxRegType: arg(0), TaxRegId: arg(1)})
		case "addDocumentBuyerVATRegistrationNumber":
			b.AddDocumentBuyerVATRegistrationNumber(arg(0))
		case "addDocumentBuyerTaxNumber":
			b.AddDocumentBuyerTaxNumber(arg(0))
		case "setDocumentBuyerAddress":
			b.SetDocumentBuyerAddress(z.SetDocumentBuyerAddressInput{LineOne: arg(0), LineTwo: arg(1), LineThree: arg(2), PostCode: arg(3), City: arg(4), Country: arg(5), SubDivision: arg(6)})
		case "setDocumentBuyerLegalOrganisation":
			b.SetDocumentBuyerLegalOrganisation(z.SetDocumentBuyerLegalOrganisationInput{LegalOrgId: arg(0), LegalOrgType: arg(1), LegalOrgName: arg(2)})
		case "setDocumentBuyerContact":
			b.SetDocumentBuyerContact(z.SetDocumentBuyerContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "addDocumentBuyerContact":
			b.AddDocumentBuyerContact(z.AddDocumentBuyerContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "setDocumentBuyerCommunication":
			b.SetDocumentBuyerCommunication(z.SetDocumentBuyerCommunicationInput{UriScheme: arg(0), Uri: arg(1)})
		case "setDocumentSellerTaxRepresentativeTradeParty":
			b.SetDocumentSellerTaxRepresentativeTradeParty(z.SetDocumentSellerTaxRepresentativeTradePartyInput{Name: arg(0), Id: arg(1), Description: arg(2)})
		case "addDocumentSellerTaxRepresentativeGlobalId":
			b.AddDocumentSellerTaxRepresentativeGlobalId(z.AddDocumentSellerTaxRepresentativeGlobalIdInput{GlobalID: arg(0), GlobalIDType: arg(1)})
		case "addDocumentSellerTaxRepresentativeTaxRegistration":
			b.AddDocumentSellerTaxRepresentativeTaxRegistration(z.AddDocumentSellerTaxRepresentativeTaxRegistrationInput{TaxRegType: arg(0), TaxRegId: arg(1)})
		case "setDocumentSellerTaxRepresentativeAddress":
			b.SetDocumentSellerTaxRepresentativeAddress(z.SetDocumentSellerTaxRepresentativeAddressInput{LineOne: arg(0), LineTwo: arg(1), LineThree: arg(2), PostCode: arg(3), City: arg(4), Country: arg(5), SubDivision: arg(6)})
		case "setDocumentSellerTaxRepresentativeLegalOrganisation":
			b.SetDocumentSellerTaxRepresentativeLegalOrganisation(z.SetDocumentSellerTaxRepresentativeLegalOrganisationInput{LegalOrgId: arg(0), LegalOrgType: arg(1), LegalOrgName: arg(2)})
		case "setDocumentSellerTaxRepresentativeContact":
			b.SetDocumentSellerTaxRepresentativeContact(z.SetDocumentSellerTaxRepresentativeContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "addDocumentSellerTaxRepresentativeContact":
			b.AddDocumentSellerTaxRepresentativeContact(z.AddDocumentSellerTaxRepresentativeContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "setDocumentBuyerTaxRepresentativeTradeParty":
			b.SetDocumentBuyerTaxRepresentativeTradeParty(z.SetDocumentBuyerTaxRepresentativeTradePartyInput{Name: arg(0), Id: arg(1), Description: arg(2)})
		case "addDocumentBuyerTaxRepresentativeGlobalId":
			b.AddDocumentBuyerTaxRepresentativeGlobalId(z.AddDocumentBuyerTaxRepresentativeGlobalIdInput{GlobalID: arg(0), GlobalIDType: arg(1)})
		case "addDocumentBuyerTaxRepresentativeTaxRegistration":
			b.AddDocumentBuyerTaxRepresentativeTaxRegistration(z.AddDocumentBuyerTaxRepresentativeTaxRegistrationInput{TaxRegType: arg(0), TaxRegId: arg(1)})
		case "setDocumentBuyerTaxRepresentativeAddress":
			b.SetDocumentBuyerTaxRepresentativeAddress(z.SetDocumentBuyerTaxRepresentativeAddressInput{LineOne: arg(0), LineTwo: arg(1), LineThree: arg(2), PostCode: arg(3), City: arg(4), Country: arg(5), SubDivision: arg(6)})
		case "setDocumentBuyerTaxRepresentativeLegalOrganisation":
			b.SetDocumentBuyerTaxRepresentativeLegalOrganisation(z.SetDocumentBuyerTaxRepresentativeLegalOrganisationInput{LegalOrgId: arg(0), LegalOrgType: arg(1), LegalOrgName: arg(2)})
		case "setDocumentBuyerTaxRepresentativeContact":
			b.SetDocumentBuyerTaxRepresentativeContact(z.SetDocumentBuyerTaxRepresentativeContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "addDocumentBuyerTaxRepresentativeContact":
			b.AddDocumentBuyerTaxRepresentativeContact(z.AddDocumentBuyerTaxRepresentativeContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "setDocumentProductEndUser":
			b.SetDocumentProductEndUser(z.SetDocumentProductEndUserInput{Name: arg(0), Id: arg(1), Description: arg(2)})
		case "addDocumentProductEndUserGlobalId":
			b.AddDocumentProductEndUserGlobalId(z.AddDocumentProductEndUserGlobalIdInput{GlobalID: arg(0), GlobalIDType: arg(1)})
		case "addDocumentProductEndUserTaxRegistration":
			b.AddDocumentProductEndUserTaxRegistration(z.AddDocumentProductEndUserTaxRegistrationInput{TaxRegType: arg(0), TaxRegId: arg(1)})
		case "setDocumentProductEndUserAddress":
			b.SetDocumentProductEndUserAddress(z.SetDocumentProductEndUserAddressInput{LineOne: arg(0), LineTwo: arg(1), LineThree: arg(2), PostCode: arg(3), City: arg(4), Country: arg(5), SubDivision: arg(6)})
		case "setDocumentProductEndUserLegalOrganisation":
			b.SetDocumentProductEndUserLegalOrganisation(z.SetDocumentProductEndUserLegalOrganisationInput{LegalOrgId: arg(0), LegalOrgType: arg(1), LegalOrgName: arg(2)})
		case "setDocumentProductEndUserContact":
			b.SetDocumentProductEndUserContact(z.SetDocumentProductEndUserContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "addDocumentProductEndUserContact":
			b.AddDocumentProductEndUserContact(z.AddDocumentProductEndUserContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "setDocumentShipTo":
			b.SetDocumentShipTo(z.SetDocumentShipToInput{Name: arg(0), Id: arg(1), Description: arg(2)})
		case "addDocumentShipTolId":
			b.AddDocumentShipTolId(arg(0))
		case "addDocumentShipToGlobalId":
			b.AddDocumentShipToGlobalId(z.AddDocumentShipToGlobalIdInput{GlobalID: arg(0), GlobalIDType: arg(1)})
		case "addDocumentShipToTaxRegistration":
			b.AddDocumentShipToTaxRegistration(z.AddDocumentShipToTaxRegistrationInput{TaxRegType: arg(0), TaxRegId: arg(1)})
		case "setDocumentShipToAddress":
			b.SetDocumentShipToAddress(z.SetDocumentShipToAddressInput{LineOne: arg(0), LineTwo: arg(1), LineThree: arg(2), PostCode: arg(3), City: arg(4), Country: arg(5), SubDivision: arg(6)})
		case "setDocumentShipToLegalOrganisation":
			b.SetDocumentShipToLegalOrganisation(z.SetDocumentShipToLegalOrganisationInput{LegalOrgId: arg(0), LegalOrgType: arg(1), LegalOrgName: arg(2)})
		case "setDocumentShipToContact":
			b.SetDocumentShipToContact(z.SetDocumentShipToContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "addDocumentShipToContact":
			b.AddDocumentShipToContact(z.AddDocumentShipToContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "setDocumentUltimateShipTo":
			b.SetDocumentUltimateShipTo(z.SetDocumentUltimateShipToInput{Name: arg(0), Id: arg(1), Description: arg(2)})
		case "addDocumentUltimateShipToId":
			b.AddDocumentUltimateShipToId(arg(0))
		case "addDocumentUltimateShipToGlobalId":
			b.AddDocumentUltimateShipToGlobalId(z.AddDocumentUltimateShipToGlobalIdInput{GlobalID: arg(0), GlobalIDType: arg(1)})
		case "addDocumentUltimateShipToTaxRegistration":
			b.AddDocumentUltimateShipToTaxRegistration(z.AddDocumentUltimateShipToTaxRegistrationInput{TaxRegType: arg(0), TaxRegId: arg(1)})
		case "setDocumentUltimateShipToAddress":
			b.SetDocumentUltimateShipToAddress(z.SetDocumentUltimateShipToAddressInput{LineOne: arg(0), LineTwo: arg(1), LineThree: arg(2), PostCode: arg(3), City: arg(4), Country: arg(5), SubDivision: arg(6)})
		case "setDocumentUltimateShipToLegalOrganisation":
			b.SetDocumentUltimateShipToLegalOrganisation(z.SetDocumentUltimateShipToLegalOrganisationInput{LegalOrgId: arg(0), LegalOrgType: arg(1), LegalOrgName: arg(2)})
		case "setDocumentUltimateShipToContact":
			b.SetDocumentUltimateShipToContact(z.SetDocumentUltimateShipToContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "addDocumentUltimateShipToContact":
			b.AddDocumentUltimateShipToContact(z.AddDocumentUltimateShipToContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "setDocumentShipFrom":
			b.SetDocumentShipFrom(z.SetDocumentShipFromInput{Name: arg(0), Id: arg(1), Description: arg(2)})
		case "addDocumentShipFromId":
			b.AddDocumentShipFromId(arg(0))
		case "addDocumentShipFromGlobalId":
			b.AddDocumentShipFromGlobalId(z.AddDocumentShipFromGlobalIdInput{GlobalID: arg(0), GlobalIDType: arg(1)})
		case "addDocumentShipFromTaxRegistration":
			b.AddDocumentShipFromTaxRegistration(z.AddDocumentShipFromTaxRegistrationInput{TaxRegType: arg(0), TaxRegId: arg(1)})
		case "setDocumentShipFromAddress":
			b.SetDocumentShipFromAddress(z.SetDocumentShipFromAddressInput{LineOne: arg(0), LineTwo: arg(1), LineThree: arg(2), PostCode: arg(3), City: arg(4), Country: arg(5), SubDivision: arg(6)})
		case "setDocumentShipFromLegalOrganisation":
			b.SetDocumentShipFromLegalOrganisation(z.SetDocumentShipFromLegalOrganisationInput{LegalOrgId: arg(0), LegalOrgType: arg(1), LegalOrgName: arg(2)})
		case "setDocumentShipFromContact":
			b.SetDocumentShipFromContact(z.SetDocumentShipFromContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "addDocumentShipFromContact":
			b.AddDocumentShipFromContact(z.AddDocumentShipFromContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "setDocumentInvoicer":
			b.SetDocumentInvoicer(z.SetDocumentInvoicerInput{Name: arg(0), Id: arg(1), Description: arg(2)})
		case "addDocumentInvoicerId":
			b.AddDocumentInvoicerId(arg(0))
		case "addDocumentInvoicerGlobalId":
			b.AddDocumentInvoicerGlobalId(z.AddDocumentInvoicerGlobalIdInput{GlobalID: arg(0), GlobalIDType: arg(1)})
		case "addDocumentInvoicerTaxRegistration":
			b.AddDocumentInvoicerTaxRegistration(z.AddDocumentInvoicerTaxRegistrationInput{TaxRegType: arg(0), TaxRegId: arg(1)})
		case "setDocumentInvoicerAddress":
			b.SetDocumentInvoicerAddress(z.SetDocumentInvoicerAddressInput{LineOne: arg(0), LineTwo: arg(1), LineThree: arg(2), PostCode: arg(3), City: arg(4), Country: arg(5), SubDivision: arg(6)})
		case "setDocumentInvoicerLegalOrganisation":
			b.SetDocumentInvoicerLegalOrganisation(z.SetDocumentInvoicerLegalOrganisationInput{LegalOrgId: arg(0), LegalOrgType: arg(1), LegalOrgName: arg(2)})
		case "setDocumentInvoicerContact":
			b.SetDocumentInvoicerContact(z.SetDocumentInvoicerContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "addDocumentInvoicerContact":
			b.AddDocumentInvoicerContact(z.AddDocumentInvoicerContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "setDocumentInvoicee":
			b.SetDocumentInvoicee(z.SetDocumentInvoiceeInput{Name: arg(0), Id: arg(1), Description: arg(2)})
		case "addDocumentInvoiceeId":
			b.AddDocumentInvoiceeId(arg(0))
		case "addDocumentInvoiceeGlobalId":
			b.AddDocumentInvoiceeGlobalId(z.AddDocumentInvoiceeGlobalIdInput{GlobalID: arg(0), GlobalIDType: arg(1)})
		case "addDocumentInvoiceeTaxRegistration":
			b.AddDocumentInvoiceeTaxRegistration(z.AddDocumentInvoiceeTaxRegistrationInput{TaxRegType: arg(0), TaxRegId: arg(1)})
		case "setDocumentInvoiceeAddress":
			b.SetDocumentInvoiceeAddress(z.SetDocumentInvoiceeAddressInput{LineOne: arg(0), LineTwo: arg(1), LineThree: arg(2), PostCode: arg(3), City: arg(4), Country: arg(5), SubDivision: arg(6)})
		case "setDocumentInvoiceeLegalOrganisation":
			b.SetDocumentInvoiceeLegalOrganisation(z.SetDocumentInvoiceeLegalOrganisationInput{LegalOrgId: arg(0), LegalOrgType: arg(1), LegalOrgName: arg(2)})
		case "setDocumentInvoiceeContact":
			b.SetDocumentInvoiceeContact(z.SetDocumentInvoiceeContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "addDocumentInvoiceeContact":
			b.AddDocumentInvoiceeContact(z.AddDocumentInvoiceeContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "setDocumentPayee":
			b.SetDocumentPayee(z.SetDocumentPayeeInput{Name: arg(0), Id: arg(1), Description: arg(2)})
		case "addDocumentPayeeId":
			b.AddDocumentPayeeId(arg(0))
		case "addDocumentPayeeGlobalId":
			b.AddDocumentPayeeGlobalId(z.AddDocumentPayeeGlobalIdInput{GlobalID: arg(0), GlobalIDType: arg(1)})
		case "addDocumentPayeeTaxRegistration":
			b.AddDocumentPayeeTaxRegistration(z.AddDocumentPayeeTaxRegistrationInput{TaxRegType: arg(0), TaxRegId: arg(1)})
		case "setDocumentPayeeAddress":
			b.SetDocumentPayeeAddress(z.SetDocumentPayeeAddressInput{LineOne: arg(0), LineTwo: arg(1), LineThree: arg(2), PostCode: arg(3), City: arg(4), Country: arg(5), SubDivision: arg(6)})
		case "setDocumentPayeeLegalOrganisation":
			b.SetDocumentPayeeLegalOrganisation(z.SetDocumentPayeeLegalOrganisationInput{LegalOrgId: arg(0), LegalOrgType: arg(1), LegalOrgName: arg(2)})
		case "setDocumentPayeeContact":
			b.SetDocumentPayeeContact(z.SetDocumentPayeeContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "addDocumentPayeeContact":
			b.AddDocumentPayeeContact(z.AddDocumentPayeeContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "setDocumentDeliveryTerms":
			b.SetDocumentDeliveryTerms(arg(0))
		case "setDocumentSellerOrderReferencedDocument":
			b.SetDocumentSellerOrderReferencedDocument(z.SetDocumentSellerOrderReferencedDocumentInput{IssuerAssignedId: arg(0), IssueDate: arg(1)})
		case "setDocumentBuyerOrderReferencedDocument":
			b.SetDocumentBuyerOrderReferencedDocument(z.SetDocumentBuyerOrderReferencedDocumentInput{IssuerAssignedId: arg(0), IssueDate: arg(1)})
		case "setDocumentQuotationReferencedDocument":
			b.SetDocumentQuotationReferencedDocument(z.SetDocumentQuotationReferencedDocumentInput{IssuerAssignedId: arg(0), IssueDate: arg(1)})
		case "setDocumentContractReferencedDocument":
			b.SetDocumentContractReferencedDocument(z.SetDocumentContractReferencedDocumentInput{IssuerAssignedId: arg(0), IssueDate: arg(1)})
		case "addDocumentInvoiceSupportingDocumentWithUri":
			b.AddDocumentInvoiceSupportingDocumentWithUri(z.AddDocumentInvoiceSupportingDocumentWithUriInput{IssuerAssignedId: arg(0), UriId: arg(1), Name: arg(2)})
		case "addDocumentTenderOrLotReferenceDocument":
			b.AddDocumentTenderOrLotReferenceDocument(arg(0))
		case "addDocumentInvoicedObjectReferenceDocument":
			b.AddDocumentInvoicedObjectReferenceDocument(z.AddDocumentInvoicedObjectReferenceDocumentInput{IssuerAssignedId: arg(0), RefTypeCode: arg(1)})
		case "setDocumentInvoiceReferencedDocument":
			b.SetDocumentInvoiceReferencedDocument(z.SetDocumentInvoiceReferencedDocumentInput{IssuerAssignedId: arg(0), TypeCode: arg(1), IssueDate: arg(2)})
		case "addDocumentInvoiceReferencedDocument":
			b.AddDocumentInvoiceReferencedDocument(z.AddDocumentInvoiceReferencedDocumentInput{IssuerAssignedId: arg(0), TypeCode: arg(1), IssueDate: arg(2)})
		case "setDocumentProcuringProject":
			b.SetDocumentProcuringProject(z.SetDocumentProcuringProjectInput{Id: arg(0), Name: arg(1)})
		case "addDocumentUltimateCustomerOrderReferencedDocument":
			b.AddDocumentUltimateCustomerOrderReferencedDocument(z.AddDocumentUltimateCustomerOrderReferencedDocumentInput{IssuerAssignedId: arg(0), IssueDate: arg(1)})
		case "setDocumentSupplyChainEvent":
			b.SetDocumentSupplyChainEvent(arg(0))
		case "setDocumentDespatchAdviceReferencedDocument":
			b.SetDocumentDespatchAdviceReferencedDocument(z.SetDocumentDespatchAdviceReferencedDocumentInput{IssuerAssignedId: arg(0), IssueDate: arg(1)})
		case "setDocumentReceivingAdviceReferencedDocument":
			b.SetDocumentReceivingAdviceReferencedDocument(z.SetDocumentReceivingAdviceReferencedDocumentInput{IssuerAssignedId: arg(0), IssueDate: arg(1)})
		case "setDocumentDeliveryNoteReferencedDocument":
			b.SetDocumentDeliveryNoteReferencedDocument(z.SetDocumentDeliveryNoteReferencedDocumentInput{IssuerAssignedId: arg(0), IssueDate: arg(1)})
		case "addDocumentPaymentMean":
			b.AddDocumentPaymentMean(z.AddDocumentPaymentMeanInput{TypeCode: arg(0), Information: arg(1), CardType: arg(2), CardId: arg(3), CardHolderName: arg(4), BuyerIban: arg(5), PayeeIban: arg(6), PayeeAccountName: arg(7), PayeePropId: arg(8), PayeeBic: arg(9)})
		case "addDocumentPaymentMeanToCreditTransfer":
			b.AddDocumentPaymentMeanToCreditTransfer(z.AddDocumentPaymentMeanToCreditTransferInput{PayeeIban: arg(0), PayeeAccountName: arg(1), PayeePropId: arg(2), PayeeBic: arg(3), PaymentReference: arg(4)})
		case "addDocumentPaymentMeanToCreditTransferNonSepa":
			b.AddDocumentPaymentMeanToCreditTransferNonSepa(z.AddDocumentPaymentMeanToCreditTransferNonSepaInput{PayeeIban: arg(0), PayeeAccountName: arg(1), PayeePropId: arg(2), PayeeBic: arg(3), PaymentReference: arg(4)})
		case "addDocumentPaymentMeanToDirectDebit":
			b.AddDocumentPaymentMeanToDirectDebit(z.AddDocumentPaymentMeanToDirectDebitInput{BuyerIban: arg(0), CreditorReferenceID: arg(1)})
		case "addDocumentPaymentMeanToDirectDebitNonSepa":
			b.AddDocumentPaymentMeanToDirectDebitNonSepa(z.AddDocumentPaymentMeanToDirectDebitNonSepaInput{BuyerIban: arg(0), CreditorReferenceID: arg(1)})
		case "addDocumentPaymentMeanToPaymentCard":
			b.AddDocumentPaymentMeanToPaymentCard(z.AddDocumentPaymentMeanToPaymentCardInput{CardType: arg(0), CardId: arg(1), CardHolderName: arg(2)})
		case "addDocumentTax":
			b.AddDocumentTax(z.AddDocumentTaxInput{CategoryCode: arg(0), TypeCode: arg(1), BasisAmount: arg(2), CalculatedAmount: arg(3), RateApplicablePercent: arg(4), ExemptionReason: arg(5), ExemptionReasonCode: arg(6), LineTotalBasisAmount: arg(7), AllowanceChargeBasisAmount: arg(8), TaxPointDate: arg(9), DueDateTypeCode: arg(10)})
		case "addDocumentTaxSimple":
			b.AddDocumentTaxSimple(z.AddDocumentTaxSimpleInput{CategoryCode: arg(0), TypeCode: arg(1), BasisAmount: arg(2), CalculatedAmount: arg(3), RateApplicablePercent: arg(4)})
		case "setDocumentBillingPeriod":
			b.SetDocumentBillingPeriod(z.SetDocumentBillingPeriodInput{StartDate: arg(0), EndDate: arg(1), Description: arg(2)})
		case "addDocumentAllowanceCharge":
			b.AddDocumentAllowanceCharge(z.AddDocumentAllowanceChargeInput{ActualAmount: arg(0), IsCharge: arg(1) == "true", TaxCategoryCode: arg(2), TaxTypeCode: arg(3), RateApplicablePercent: arg(4), Sequence: arg(5), CalculationPercent: arg(6), BasisAmount: arg(7), BasisQuantity: arg(8), BasisQuantityUnitCode: arg(9), ReasonCode: arg(10), Reason: arg(11)})
		case "addDocumentPaymentTerm":
			b.AddDocumentPaymentTerm(z.AddDocumentPaymentTermInput{Description: arg(0), DueDate: arg(1), DirectDebitMandateID: arg(2), PartialPaymentAmount: arg(3)})
		case "addDiscountTermsToPaymentTerms":
			b.AddDiscountTermsToPaymentTerms(z.AddDiscountTermsToPaymentTermsInput{CalculationPercent: arg(0), BasisDateTime: arg(1), BasisPeriodMeasureValue: arg(2), BasisPeriodMeasureUnitCode: arg(3), BasisAmount: arg(4), ActualDiscountAmount: arg(5)})
		case "addPenaltyTermsToPaymentTerms":
			b.AddPenaltyTermsToPaymentTerms(z.AddPenaltyTermsToPaymentTermsInput{CalculationPercent: arg(0), BasisDateTime: arg(1), BasisPeriodMeasureValue: arg(2), BasisPeriodMeasureUnitCode: arg(3), BasisAmount: arg(4), ActualPenaltyAmount: arg(5)})
		case "addDocumentReceivableSpecifiedTradeAccountingAccount":
			b.AddDocumentReceivableSpecifiedTradeAccountingAccount(z.AddDocumentReceivableSpecifiedTradeAccountingAccountInput{Id: arg(0), TypeCode: arg(1)})
		case "initDocumentSummation":
			b.InitDocumentSummation()
		case "setDocumentSummation":
			b.SetDocumentSummation(z.SetDocumentSummationInput{GrandTotalAmount: arg(0), DuePayableAmount: arg(1), LineTotalAmount: arg(2), ChargeTotalAmount: arg(3), AllowanceTotalAmount: arg(4), TaxBasisTotalAmount: arg(5), TaxTotalAmount: arg(6), RoundingAmount: arg(7), TotalPrepaidAmount: arg(8)})
		case "addNewPosition":
			b.AddNewPosition(z.AddNewPositionInput{Lineid: arg(0), LineStatusCode: arg(1), LineStatusReasonCode: arg(2)})
		case "addNewTextPosition":
			b.AddNewTextPosition(z.AddNewTextPositionInput{Lineid: arg(0), LineStatusCode: arg(1), LineStatusReasonCode: arg(2)})
		case "setDocumentPositionNote":
			b.SetDocumentPositionNote(z.SetDocumentPositionNoteInput{Content: arg(0), ContentCode: arg(1), SubjectCode: arg(2)})
		case "setDocumentPositionProductDetails":
			b.SetDocumentPositionProductDetails(z.SetDocumentPositionProductDetailsInput{Name: arg(0), Description: arg(1), SellerAssignedID: arg(2), BuyerAssignedID: arg(3), GlobalIDType: arg(4), GlobalID: arg(5), IndustryAssignedID: arg(6), ModelID: arg(7), BatchID: arg(8), BrandName: arg(9), ModelName: arg(10)})
		case "addDocumentPositionProductCharacteristic":
			b.AddDocumentPositionProductCharacteristic(z.AddDocumentPositionProductCharacteristicInput{Description: arg(0), Value: arg(1), TypeCode: arg(2), ValueMeasure: arg(3), ValueMeasureUnitCode: arg(4)})
		case "addDocumentPositionProductClassification":
			b.AddDocumentPositionProductClassification(z.AddDocumentPositionProductClassificationInput{ClassCode: arg(0), ClassName: arg(1), ListId: arg(2), ListVersionId: arg(3)})
		case "addDocumentPositionReferencedProduct":
			b.AddDocumentPositionReferencedProduct(z.AddDocumentPositionReferencedProductInput{Name: arg(0), Description: arg(1), SellerAssignedID: arg(2), BuyerAssignedID: arg(3), GlobalID: arg(4), GlobalIDType: arg(5), UnitQuantity: arg(6), UnitCode: arg(7), IndustryAssignedID: arg(8)})
		case "setDocumentPositionProductOriginTradeCountry":
			b.SetDocumentPositionProductOriginTradeCountry(arg(0))
		case "setDocumentPositionSellerOrderReferencedDocument":
			b.SetDocumentPositionSellerOrderReferencedDocument(z.SetDocumentPositionSellerOrderReferencedDocumentInput{IssuerAssignedId: arg(0), LineId: arg(1), IssueDate: arg(2)})
		case "setDocumentPositionBuyerOrderReferencedDocument":
			b.SetDocumentPositionBuyerOrderReferencedDocument(z.SetDocumentPositionBuyerOrderReferencedDocumentInput{IssuerAssignedId: arg(0), LineId: arg(1), IssueDate: arg(2)})
		case "setDocumentPositionQuotationReferencedDocument":
			b.SetDocumentPositionQuotationReferencedDocument(z.SetDocumentPositionQuotationReferencedDocumentInput{IssuerAssignedId: arg(0), LineId: arg(1), IssueDate: arg(2)})
		case "setDocumentPositionContractReferencedDocument":
			b.SetDocumentPositionContractReferencedDocument(z.SetDocumentPositionContractReferencedDocumentInput{IssuerAssignedId: arg(0), LineId: arg(1), IssueDate: arg(2)})
		case "addDocumentPositionAdditionalReferencedDocument":
			b.AddDocumentPositionAdditionalReferencedDocument(z.AddDocumentPositionAdditionalReferencedDocumentInput{IssuerAssignedId: arg(0), TypeCode: arg(1), UriId: arg(2), LineId: arg(3), Name: arg(4), RefTypeCode: arg(5), IssueDate: arg(6), BinaryDataFilename: arg(7)})
		case "addDocumentPositionUltimateCustomerOrderReferencedDocument":
			b.AddDocumentPositionUltimateCustomerOrderReferencedDocument(z.AddDocumentPositionUltimateCustomerOrderReferencedDocumentInput{IssuerAssignedId: arg(0), LineId: arg(1), IssueDate: arg(2)})
		case "setDocumentPositionGrossPrice":
			b.SetDocumentPositionGrossPrice(z.SetDocumentPositionGrossPriceInput{Amount: arg(0), BasisQuantity: arg(1), BasisQuantityUnitCode: arg(2)})
		case "addDocumentPositionGrossPriceAllowanceCharge":
			b.AddDocumentPositionGrossPriceAllowanceCharge(z.AddDocumentPositionGrossPriceAllowanceChargeInput{ActualAmount: arg(0), IsCharge: arg(1) == "true", CalculationPercent: arg(2), BasisAmount: arg(3), Reason: arg(4), TaxTypeCode: arg(5), TaxCategoryCode: arg(6), RateApplicablePercent: arg(7), Sequence: arg(8), BasisQuantity: arg(9), BasisQuantityUnitCode: arg(10), ReasonCode: arg(11)})
		case "setDocumentPositionNetPrice":
			b.SetDocumentPositionNetPrice(z.SetDocumentPositionNetPriceInput{Amount: arg(0), BasisQuantity: arg(1), BasisQuantityUnitCode: arg(2)})
		case "setDocumentPositionNetPriceTax":
			b.SetDocumentPositionNetPriceTax(z.SetDocumentPositionNetPriceTaxInput{CategoryCode: arg(0), TypeCode: arg(1), RateApplicablePercent: arg(2), CalculatedAmount: arg(3), ExemptionReason: arg(4), ExemptionReasonCode: arg(5)})
		case "setDocumentPositionQuantity":
			b.SetDocumentPositionQuantity(z.SetDocumentPositionQuantityInput{BilledQuantity: arg(0), BilledQuantityUnitCode: arg(1), ChargeFreeQuantity: arg(2), ChargeFreeQuantityUnitCpde: arg(3), PackageQuantity: arg(4), PackageQuantityUnitCode: arg(5)})
		case "setDocumentPositionShipTo":
			b.SetDocumentPositionShipTo(z.SetDocumentPositionShipToInput{Name: arg(0), Id: arg(1), Description: arg(2)})
		case "addDocumentPositionShipToGlobalId":
			b.AddDocumentPositionShipToGlobalId(z.AddDocumentPositionShipToGlobalIdInput{GlobalID: arg(0), GlobalIDType: arg(1)})
		case "addDocumentPositionShipToTaxRegistration":
			b.AddDocumentPositionShipToTaxRegistration(z.AddDocumentPositionShipToTaxRegistrationInput{TaxRegType: arg(0), TaxRegId: arg(1)})
		case "setDocumentPositionShipToAddress":
			b.SetDocumentPositionShipToAddress(z.SetDocumentPositionShipToAddressInput{LineOne: arg(0), LineTwo: arg(1), LineThree: arg(2), PostCode: arg(3), City: arg(4), Country: arg(5), SubDivision: arg(6)})
		case "setDocumentPositionShipToLegalOrganisation":
			b.SetDocumentPositionShipToLegalOrganisation(z.SetDocumentPositionShipToLegalOrganisationInput{LegalOrgId: arg(0), LegalOrgType: arg(1), LegalOrgName: arg(2)})
		case "setDocumentPositionShipToContact":
			b.SetDocumentPositionShipToContact(z.SetDocumentPositionShipToContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "addDocumentPositionShipToContact":
			b.AddDocumentPositionShipToContact(z.AddDocumentPositionShipToContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "setDocumentPositionUltimateShipTo":
			b.SetDocumentPositionUltimateShipTo(z.SetDocumentPositionUltimateShipToInput{Name: arg(0), Id: arg(1), Description: arg(2)})
		case "addDocumentPositionUltimateShipToGlobalId":
			b.AddDocumentPositionUltimateShipToGlobalId(z.AddDocumentPositionUltimateShipToGlobalIdInput{GlobalID: arg(0), GlobalIDType: arg(1)})
		case "addDocumentPositionUltimateShipToTaxRegistration":
			b.AddDocumentPositionUltimateShipToTaxRegistration(z.AddDocumentPositionUltimateShipToTaxRegistrationInput{TaxRegType: arg(0), TaxRegId: arg(1)})
		case "setDocumentPositionUltimateShipToAddress":
			b.SetDocumentPositionUltimateShipToAddress(z.SetDocumentPositionUltimateShipToAddressInput{LineOne: arg(0), LineTwo: arg(1), LineThree: arg(2), PostCode: arg(3), City: arg(4), Country: arg(5), SubDivision: arg(6)})
		case "setDocumentPositionUltimateShipToLegalOrganisation":
			b.SetDocumentPositionUltimateShipToLegalOrganisation(z.SetDocumentPositionUltimateShipToLegalOrganisationInput{LegalOrgId: arg(0), LegalOrgType: arg(1), LegalOrgName: arg(2)})
		case "setDocumentPositionUltimateShipToContact":
			b.SetDocumentPositionUltimateShipToContact(z.SetDocumentPositionUltimateShipToContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "addDocumentPositionUltimateShipToContact":
			b.AddDocumentPositionUltimateShipToContact(z.AddDocumentPositionUltimateShipToContactInput{ContactPersonName: arg(0), ContactDepartmentName: arg(1), ContactPhoneNo: arg(2), ContactFaxNo: arg(3), ContactEmailAddress: arg(4)})
		case "setDocumentPositionSupplyChainEvent":
			b.SetDocumentPositionSupplyChainEvent(arg(0))
		case "setDocumentPositionDespatchAdviceReferencedDocument":
			b.SetDocumentPositionDespatchAdviceReferencedDocument(z.SetDocumentPositionDespatchAdviceReferencedDocumentInput{IssuerAssignedId: arg(0), LineId: arg(1), IssueDate: arg(2)})
		case "setDocumentPositionReceivingAdviceReferencedDocument":
			b.SetDocumentPositionReceivingAdviceReferencedDocument(z.SetDocumentPositionReceivingAdviceReferencedDocumentInput{IssuerAssignedId: arg(0), LineId: arg(1), IssueDate: arg(2)})
		case "setDocumentPositionDeliveryNoteReferencedDocument":
			b.SetDocumentPositionDeliveryNoteReferencedDocument(z.SetDocumentPositionDeliveryNoteReferencedDocumentInput{IssuerAssignedId: arg(0), LineId: arg(1), IssueDate: arg(2)})
		case "addDocumentPositionTax":
			b.AddDocumentPositionTax(z.AddDocumentPositionTaxInput{CategoryCode: arg(0), TypeCode: arg(1), RateApplicablePercent: arg(2), CalculatedAmount: arg(3), ExemptionReason: arg(4), ExemptionReasonCode: arg(5)})
		case "setDocumentPositionBillingPeriod":
			b.SetDocumentPositionBillingPeriod(z.SetDocumentPositionBillingPeriodInput{StartDate: arg(0), EndDate: arg(1)})
		case "addDocumentPositionAllowanceCharge":
			b.AddDocumentPositionAllowanceCharge(z.AddDocumentPositionAllowanceChargeInput{ActualAmount: arg(0), IsCharge: arg(1) == "true", CalculationPercent: arg(2), BasisAmount: arg(3), ReasonCode: arg(4), Reason: arg(5)})
		case "setDocumentPositionLineSummation":
			b.SetDocumentPositionLineSummation(arg(0))
		case "setDocumentPositionLineSummationExt":
			b.SetDocumentPositionLineSummationExt(z.SetDocumentPositionLineSummationExtInput{LineTotalAmount: arg(0), ChargeTotalAmount: arg(1), AllowanceTotalAmount: arg(2), TaxTotalAmount: arg(3), GrandTotalAmount: arg(4), TotalAllowanceChargeAmount: arg(5)})
		case "addDocumentPositionInvoiceReferencedDocument":
			b.AddDocumentPositionInvoiceReferencedDocument(z.AddDocumentPositionInvoiceReferencedDocumentInput{IssuerAssignedId: arg(0), Lineid: arg(1), TypeCode: arg(2), IssueDate: arg(3)})
		case "addDocumentPositionAdditionalReferencedDocumentObj":
			b.AddDocumentPositionAdditionalReferencedDocumentObj(z.AddDocumentPositionAdditionalReferencedDocumentObjInput{IssuerAssignedId: arg(0), TypeCode: arg(1), RefTypeCode: arg(2)})
		case "addDocumentPositionAdditionalReferencedObjDocument":
			b.AddDocumentPositionAdditionalReferencedObjDocument(z.AddDocumentPositionAdditionalReferencedObjDocumentInput{IssuerAssignedId: arg(0), TypeCode: arg(1), RefTypeCode: arg(2)})
		case "addDocumentPositionReceivableSpecifiedTradeAccountingAccount":
			b.AddDocumentPositionReceivableSpecifiedTradeAccountingAccount(z.AddDocumentPositionReceivableSpecifiedTradeAccountingAccountInput{Id: arg(0), TypeCode: arg(1)})

		case "addDocumentAdditionalReferencedDocument":
			b.AddDocumentAdditionalReferencedDocument(z.AddDocumentAdditionalReferencedDocumentInput{IssuerAssignedId: arg(0), TypeCode: arg(1), UriId: arg(2), Name: arg(3), RefTypeCode: arg(4), IssueDate: arg(5), BinaryDataFilename: arg(6), Base64EncodedData: arg(7)})
		case "addDocumentInvoiceSupportingDocumentWithBase64Data":
			b.AddDocumentInvoiceSupportingDocumentWithBase64Data(z.AddDocumentInvoiceSupportingDocumentWithBase64DataInput{IssuerAssignedId: arg(0), AttachmentFilename: arg(1), Base64EncodedData: arg(2), Name: arg(3)})
		case "addDocumentPaymentTermXRechnung":
			b.AddDocumentPaymentTermXRechnung(arg(0), arg(4), arg(5), nil)
		case "addDocumentLogisticsServiceCharge":
			b.AddDocumentLogisticsServiceCharge(arg(0), arg(1), nil)
		default:
			panic(op[0])
		}
	}
	xml, err := b.XML()
	if err != nil {
		panic(err)
	}
	return string(xml)
}
