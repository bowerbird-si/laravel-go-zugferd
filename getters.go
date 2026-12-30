// Code generated from the MIT-licensed ZugferdDocumentReader field paths. DO NOT EDIT.
package zugferd

// DocumentInformation holds the fields of getDocumentInformation. Numeric and date values keep their XML text.
type DocumentInformation struct {
	// DocumentNo corresponds to documentNo.
	DocumentNo string
	// DocumentTypeCode corresponds to documentTypeCode.
	DocumentTypeCode string
	// DocumentDate keeps the XML text. IssueDate also returns its format (102 for YYYYMMDD).
	DocumentDate string
	// InvoiceCurrency corresponds to invoiceCurrency.
	InvoiceCurrency string
	// TaxCurrency corresponds to taxCurrency.
	TaxCurrency string
	// DocumentName corresponds to documentName.
	DocumentName string
	// DocumentLanguage corresponds to documentLanguage.
	DocumentLanguage string
	// EffectiveSpecifiedPeriod corresponds to effectiveSpecifiedPeriod.
	EffectiveSpecifiedPeriod string
}

// GetDocumentInformation reads getDocumentInformation in document order.
func (e *Document) GetDocumentInformation() DocumentInformation {
	x := Element{e.root}
	return DocumentInformation{
		DocumentNo:               x.scalar("ExchangedDocument/ID"),
		DocumentTypeCode:         x.scalar("ExchangedDocument/TypeCode"),
		DocumentDate:             x.scalar("ExchangedDocument/IssueDateTime/DateTimeString"),
		InvoiceCurrency:          x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceCurrencyCode"),
		TaxCurrency:              x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/TaxCurrencyCode"),
		DocumentName:             x.scalar("ExchangedDocument/Name"),
		DocumentLanguage:         x.scalar("ExchangedDocument/LanguageID"),
		EffectiveSpecifiedPeriod: x.scalar("ExchangedDocument/EffectiveSpecifiedPeriod/CompleteDateTime/DateTimeString"),
	}
}

// DocumentBusinessProcess holds the fields of getDocumentBusinessProcess. Numeric and date values keep their XML text.
type DocumentBusinessProcess struct {
	// BusinessProcess corresponds to businessProcess.
	BusinessProcess string
}

// GetDocumentBusinessProcess reads getDocumentBusinessProcess in document order.
func (e *Document) GetDocumentBusinessProcess() DocumentBusinessProcess {
	x := Element{e.root}
	return DocumentBusinessProcess{
		BusinessProcess: x.scalar("ExchangedDocumentContext/BusinessProcessSpecifiedDocumentContextParameter/ID"),
	}
}

// DocumentForeignCurrency holds the fields of getDocumentForeignCurrency. Numeric and date values keep their XML text.
type DocumentForeignCurrency struct {
	// ForeignCurrencyCode corresponds to foreignCurrencyCode.
	ForeignCurrencyCode string
	// ForeignTaxAmount corresponds to foreignTaxAmount.
	ForeignTaxAmount string
	// ExchangeRate corresponds to exchangeRate.
	ExchangeRate string
}

// GetDocumentForeignCurrency reads getDocumentForeignCurrency in document order.
func (e *Document) GetDocumentForeignCurrency() DocumentForeignCurrency {
	x := Element{e.root}
	return DocumentForeignCurrency{
		ForeignCurrencyCode: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/TaxCurrencyCode"),
		ForeignTaxAmount:    x.scalar("foreignTax"),
		ExchangeRate:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/TaxApplicableTradeCurrencyExchange/ConversionRate"),
	}
}

// DocumentGeneralPaymentInformation holds the fields of getDocumentGeneralPaymentInformation. Numeric and date values keep their XML text.
type DocumentGeneralPaymentInformation struct {
	// CreditorReferenceID corresponds to creditorReferenceID.
	CreditorReferenceID string
	// PaymentReference corresponds to paymentReference.
	PaymentReference string
}

// GetDocumentGeneralPaymentInformation reads getDocumentGeneralPaymentInformation in document order.
func (e *Document) GetDocumentGeneralPaymentInformation() DocumentGeneralPaymentInformation {
	x := Element{e.root}
	return DocumentGeneralPaymentInformation{
		CreditorReferenceID: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/CreditorReferenceID"),
		PaymentReference:    x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/PaymentReference"),
	}
}

// DocumentBuyerReference holds the fields of getDocumentBuyerReference. Numeric and date values keep their XML text.
type DocumentBuyerReference struct {
	// BuyerReference corresponds to buyerReference.
	BuyerReference string
}

// GetDocumentBuyerReference reads getDocumentBuyerReference in document order.
func (e *Document) GetDocumentBuyerReference() DocumentBuyerReference {
	x := Element{e.root}
	return DocumentBuyerReference{
		BuyerReference: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerReference"),
	}
}

// DocumentRoutingId holds the fields of getDocumentRoutingId. Numeric and date values keep their XML text.
type DocumentRoutingId struct {
	// RoutingId corresponds to routingId.
	RoutingId string
}

// GetDocumentRoutingId reads getDocumentRoutingId in document order.
func (e *Document) GetDocumentRoutingId() DocumentRoutingId {
	x := Element{e.root}
	return DocumentRoutingId{
		RoutingId: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerReference"),
	}
}

// IsDocumentCopy holds the fields of getIsDocumentCopy. Numeric and date values keep their XML text.
type IsDocumentCopy struct {
	// CopyIndicator corresponds to copyIndicator.
	CopyIndicator string
}

// GetIsDocumentCopy reads getIsDocumentCopy in document order.
func (e *Document) GetIsDocumentCopy() IsDocumentCopy {
	x := Element{e.root}
	return IsDocumentCopy{
		CopyIndicator: x.scalar("ExchangedDocument/CopyIndicator/Indicator"),
	}
}

// IsTestDocument holds the fields of getIsTestDocument. Numeric and date values keep their XML text.
type IsTestDocument struct {
	// TestDocumentIndicator corresponds to testDocumentIndicator.
	TestDocumentIndicator string
}

// GetIsTestDocument reads getIsTestDocument in document order.
func (e *Document) GetIsTestDocument() IsTestDocument {
	x := Element{e.root}
	return IsTestDocument{
		TestDocumentIndicator: x.scalar("ExchangedDocumentContext/TestIndicator/Indicator"),
	}
}

// DocumentNotes holds the fields of getDocumentNotes. Numeric and date values keep their XML text.
type DocumentNotes struct {
	// Contentcode corresponds to contentcode.
	Contentcode string
	// Subjectcode corresponds to subjectcode.
	Subjectcode string
	// Content corresponds to content.
	Content string
}

// GetDocumentNotes reads getDocumentNotes in document order.
func (e *Document) GetDocumentNotes() []DocumentNotes {
	var out []DocumentNotes
	for _, x := range (Element{e.root}).all("ExchangedDocument/IncludedNote") {
		out = append(out, DocumentNotes{
			Contentcode: x.scalar("ContentCode"),
			Subjectcode: x.scalar("SubjectCode"),
			Content:     x.scalar("Content"),
		})
	}
	return out
}

// DocumentSeller holds the fields of getDocumentSeller. Numeric and date values keep their XML text.
type DocumentSeller struct {
	// Name corresponds to name.
	Name string
	// Id corresponds to id.
	Id []string
	// Description corresponds to description.
	Description string
}

// GetDocumentSeller reads getDocumentSeller in document order.
func (e *Document) GetDocumentSeller() DocumentSeller {
	x := Element{e.root}
	return DocumentSeller{
		Name:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTradeParty/Name"),
		Id:          x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTradeParty/ID"),
		Description: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTradeParty/Description"),
	}
}

// DocumentSellerGlobalId holds the fields of getDocumentSellerGlobalId. Numeric and date values keep their XML text.
type DocumentSellerGlobalId struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentSellerGlobalId reads getDocumentSellerGlobalId in document order.
func (e *Document) GetDocumentSellerGlobalId() []DocumentSellerGlobalId {
	var out []DocumentSellerGlobalId
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTradeParty/GlobalID") {
		out = append(out, DocumentSellerGlobalId{
			SchemeID:   x.scalar("@schemeID"),
			Identifier: x.scalar(""),
		})
	}
	return out
}

// DocumentSellerTaxRegistration holds the fields of getDocumentSellerTaxRegistration. Numeric and date values keep their XML text.
type DocumentSellerTaxRegistration struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentSellerTaxRegistration reads getDocumentSellerTaxRegistration in document order.
func (e *Document) GetDocumentSellerTaxRegistration() []DocumentSellerTaxRegistration {
	var out []DocumentSellerTaxRegistration
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTradeParty/SpecifiedTaxRegistration") {
		out = append(out, DocumentSellerTaxRegistration{
			SchemeID:   x.scalar("ID/@schemeID"),
			Identifier: x.scalar("ID"),
		})
	}
	return out
}

// DocumentSellerAddress holds the fields of getDocumentSellerAddress. Numeric and date values keep their XML text.
type DocumentSellerAddress struct {
	// LineOne corresponds to lineOne.
	LineOne string
	// LineTwo corresponds to lineTwo.
	LineTwo string
	// LineThree corresponds to lineThree.
	LineThree string
	// PostCode corresponds to postCode.
	PostCode string
	// City corresponds to city.
	City string
	// Country corresponds to country.
	Country string
	// SubDivision corresponds to subDivision.
	SubDivision []string
}

// GetDocumentSellerAddress reads getDocumentSellerAddress in document order.
func (e *Document) GetDocumentSellerAddress() DocumentSellerAddress {
	x := Element{e.root}
	return DocumentSellerAddress{
		LineOne:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTradeParty/PostalTradeAddress/LineOne"),
		LineTwo:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTradeParty/PostalTradeAddress/LineTwo"),
		LineThree:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTradeParty/PostalTradeAddress/LineThree"),
		PostCode:    x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTradeParty/PostalTradeAddress/PostcodeCode"),
		City:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTradeParty/PostalTradeAddress/CityName"),
		Country:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTradeParty/PostalTradeAddress/CountryID"),
		SubDivision: x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTradeParty/PostalTradeAddress/CountrySubDivisionName"),
	}
}

// DocumentSellerLegalOrganisation holds the fields of getDocumentSellerLegalOrganisation. Numeric and date values keep their XML text.
type DocumentSellerLegalOrganisation struct {
	// LegalOrgId corresponds to legalOrgId.
	LegalOrgId string
	// LegalOrgType corresponds to legalOrgType.
	LegalOrgType string
	// LegalOrgName corresponds to legalOrgName.
	LegalOrgName string
}

// GetDocumentSellerLegalOrganisation reads getDocumentSellerLegalOrganisation in document order.
func (e *Document) GetDocumentSellerLegalOrganisation() DocumentSellerLegalOrganisation {
	x := Element{e.root}
	return DocumentSellerLegalOrganisation{
		LegalOrgId:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTradeParty/SpecifiedLegalOrganization/ID"),
		LegalOrgType: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTradeParty/SpecifiedLegalOrganization/ID/@schemeID"),
		LegalOrgName: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTradeParty/SpecifiedLegalOrganization/TradingBusinessName"),
	}
}

// DocumentSellerContact holds the fields of getDocumentSellerContact. Numeric and date values keep their XML text.
type DocumentSellerContact struct {
	// ContactPersonname corresponds to contactPersonname.
	ContactPersonname string
	// ContactDepartmentname corresponds to contactDepartmentname.
	ContactDepartmentname string
	// ContactPhoneNo corresponds to contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo corresponds to contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress corresponds to contactEmailAddress.
	ContactEmailAddress string
}

// GetDocumentSellerContact reads getDocumentSellerContact in document order.
func (e *Document) GetDocumentSellerContact() []DocumentSellerContact {
	var out []DocumentSellerContact
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTradeParty/DefinedTradeContact") {
		out = append(out, DocumentSellerContact{
			ContactPersonname:     x.scalar("PersonName"),
			ContactDepartmentname: x.scalar("DepartmentName"),
			ContactPhoneNo:        x.scalar("TelephoneUniversalCommunication/CompleteNumber"),
			ContactFaxNo:          x.scalar("FaxUniversalCommunication/CompleteNumber"),
			ContactEmailAddress:   x.scalar("EmailURIUniversalCommunication/URIID"),
		})
	}
	return out
}

// DocumentSellerCommunication holds the fields of getDocumentSellerCommunication. Numeric and date values keep their XML text.
type DocumentSellerCommunication struct {
	// UriScheme corresponds to uriScheme.
	UriScheme string
	// Uri corresponds to uri.
	Uri string
}

// GetDocumentSellerCommunication reads getDocumentSellerCommunication in document order.
func (e *Document) GetDocumentSellerCommunication() DocumentSellerCommunication {
	x := Element{e.root}
	return DocumentSellerCommunication{
		UriScheme: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTradeParty/URIUniversalCommunication/URIID/@schemeID"),
		Uri:       x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTradeParty/URIUniversalCommunication/URIID"),
	}
}

// DocumentBuyer holds the fields of getDocumentBuyer. Numeric and date values keep their XML text.
type DocumentBuyer struct {
	// Name corresponds to name.
	Name string
	// Id corresponds to id.
	Id []string
	// Description corresponds to description.
	Description string
}

// GetDocumentBuyer reads getDocumentBuyer in document order.
func (e *Document) GetDocumentBuyer() DocumentBuyer {
	x := Element{e.root}
	return DocumentBuyer{
		Name:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTradeParty/Name"),
		Id:          x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTradeParty/ID"),
		Description: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTradeParty/Description"),
	}
}

// DocumentBuyerGlobalId holds the fields of getDocumentBuyerGlobalId. Numeric and date values keep their XML text.
type DocumentBuyerGlobalId struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentBuyerGlobalId reads getDocumentBuyerGlobalId in document order.
func (e *Document) GetDocumentBuyerGlobalId() []DocumentBuyerGlobalId {
	var out []DocumentBuyerGlobalId
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTradeParty/GlobalID") {
		out = append(out, DocumentBuyerGlobalId{
			SchemeID:   x.scalar("@schemeID"),
			Identifier: x.scalar(""),
		})
	}
	return out
}

// DocumentBuyerTaxRegistration holds the fields of getDocumentBuyerTaxRegistration. Numeric and date values keep their XML text.
type DocumentBuyerTaxRegistration struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentBuyerTaxRegistration reads getDocumentBuyerTaxRegistration in document order.
func (e *Document) GetDocumentBuyerTaxRegistration() []DocumentBuyerTaxRegistration {
	var out []DocumentBuyerTaxRegistration
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTradeParty/SpecifiedTaxRegistration") {
		out = append(out, DocumentBuyerTaxRegistration{
			SchemeID:   x.scalar("ID/@schemeID"),
			Identifier: x.scalar("ID"),
		})
	}
	return out
}

// DocumentBuyerAddress holds the fields of getDocumentBuyerAddress. Numeric and date values keep their XML text.
type DocumentBuyerAddress struct {
	// LineOne corresponds to lineOne.
	LineOne string
	// LineTwo corresponds to lineTwo.
	LineTwo string
	// LineThree corresponds to lineThree.
	LineThree string
	// PostCode corresponds to postCode.
	PostCode string
	// City corresponds to city.
	City string
	// Country corresponds to country.
	Country string
	// SubDivision corresponds to subDivision.
	SubDivision []string
}

// GetDocumentBuyerAddress reads getDocumentBuyerAddress in document order.
func (e *Document) GetDocumentBuyerAddress() DocumentBuyerAddress {
	x := Element{e.root}
	return DocumentBuyerAddress{
		LineOne:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTradeParty/PostalTradeAddress/LineOne"),
		LineTwo:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTradeParty/PostalTradeAddress/LineTwo"),
		LineThree:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTradeParty/PostalTradeAddress/LineThree"),
		PostCode:    x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTradeParty/PostalTradeAddress/PostcodeCode"),
		City:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTradeParty/PostalTradeAddress/CityName"),
		Country:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTradeParty/PostalTradeAddress/CountryID"),
		SubDivision: x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTradeParty/PostalTradeAddress/CountrySubDivisionName"),
	}
}

// DocumentBuyerLegalOrganisation holds the fields of getDocumentBuyerLegalOrganisation. Numeric and date values keep their XML text.
type DocumentBuyerLegalOrganisation struct {
	// LegalOrgId corresponds to legalOrgId.
	LegalOrgId string
	// LegalOrgType corresponds to legalOrgType.
	LegalOrgType string
	// LegalOrgName corresponds to legalOrgName.
	LegalOrgName string
}

// GetDocumentBuyerLegalOrganisation reads getDocumentBuyerLegalOrganisation in document order.
func (e *Document) GetDocumentBuyerLegalOrganisation() DocumentBuyerLegalOrganisation {
	x := Element{e.root}
	return DocumentBuyerLegalOrganisation{
		LegalOrgId:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTradeParty/SpecifiedLegalOrganization/ID"),
		LegalOrgType: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTradeParty/SpecifiedLegalOrganization/ID/@schemeID"),
		LegalOrgName: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTradeParty/SpecifiedLegalOrganization/TradingBusinessName"),
	}
}

// DocumentBuyerContact holds the fields of getDocumentBuyerContact. Numeric and date values keep their XML text.
type DocumentBuyerContact struct {
	// ContactPersonName corresponds to contactPersonName.
	ContactPersonName string
	// ContactDepartmentName corresponds to contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo corresponds to contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo corresponds to contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress corresponds to contactEmailAddress.
	ContactEmailAddress string
}

// GetDocumentBuyerContact reads getDocumentBuyerContact in document order.
func (e *Document) GetDocumentBuyerContact() []DocumentBuyerContact {
	var out []DocumentBuyerContact
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTradeParty/DefinedTradeContact") {
		out = append(out, DocumentBuyerContact{
			ContactPersonName:     x.scalar("PersonName"),
			ContactDepartmentName: x.scalar("DepartmentName"),
			ContactPhoneNo:        x.scalar("TelephoneUniversalCommunication/CompleteNumber"),
			ContactFaxNo:          x.scalar("FaxUniversalCommunication/CompleteNumber"),
			ContactEmailAddress:   x.scalar("EmailURIUniversalCommunication/URIID"),
		})
	}
	return out
}

// DocumentBuyerCommunication holds the fields of getDocumentBuyerCommunication. Numeric and date values keep their XML text.
type DocumentBuyerCommunication struct {
	// UriScheme corresponds to uriScheme.
	UriScheme string
	// Uri corresponds to uri.
	Uri string
}

// GetDocumentBuyerCommunication reads getDocumentBuyerCommunication in document order.
func (e *Document) GetDocumentBuyerCommunication() DocumentBuyerCommunication {
	x := Element{e.root}
	return DocumentBuyerCommunication{
		UriScheme: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTradeParty/URIUniversalCommunication/URIID/@schemeID"),
		Uri:       x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTradeParty/URIUniversalCommunication/URIID"),
	}
}

// DocumentSellerTaxRepresentative holds the fields of getDocumentSellerTaxRepresentative. Numeric and date values keep their XML text.
type DocumentSellerTaxRepresentative struct {
	// Name corresponds to name.
	Name string
	// Id corresponds to id.
	Id []string
	// Description corresponds to description.
	Description string
}

// GetDocumentSellerTaxRepresentative reads getDocumentSellerTaxRepresentative in document order.
func (e *Document) GetDocumentSellerTaxRepresentative() DocumentSellerTaxRepresentative {
	x := Element{e.root}
	return DocumentSellerTaxRepresentative{
		Name:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTaxRepresentativeTradeParty/Name"),
		Id:          x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTaxRepresentativeTradeParty/ID"),
		Description: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTaxRepresentativeTradeParty/Description"),
	}
}

// DocumentSellerTaxRepresentativeGlobalId holds the fields of getDocumentSellerTaxRepresentativeGlobalId. Numeric and date values keep their XML text.
type DocumentSellerTaxRepresentativeGlobalId struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentSellerTaxRepresentativeGlobalId reads getDocumentSellerTaxRepresentativeGlobalId in document order.
func (e *Document) GetDocumentSellerTaxRepresentativeGlobalId() []DocumentSellerTaxRepresentativeGlobalId {
	var out []DocumentSellerTaxRepresentativeGlobalId
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTaxRepresentativeTradeParty/GlobalID") {
		out = append(out, DocumentSellerTaxRepresentativeGlobalId{
			SchemeID:   x.scalar("@schemeID"),
			Identifier: x.scalar(""),
		})
	}
	return out
}

// DocumentSellerTaxRepresentativeTaxRegistration holds the fields of getDocumentSellerTaxRepresentativeTaxRegistration. Numeric and date values keep their XML text.
type DocumentSellerTaxRepresentativeTaxRegistration struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentSellerTaxRepresentativeTaxRegistration reads getDocumentSellerTaxRepresentativeTaxRegistration in document order.
func (e *Document) GetDocumentSellerTaxRepresentativeTaxRegistration() []DocumentSellerTaxRepresentativeTaxRegistration {
	var out []DocumentSellerTaxRepresentativeTaxRegistration
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTaxRepresentativeTradeParty/SpecifiedTaxRegistration") {
		out = append(out, DocumentSellerTaxRepresentativeTaxRegistration{
			SchemeID:   x.scalar("ID/@schemeID"),
			Identifier: x.scalar("ID"),
		})
	}
	return out
}

// DocumentSellerTaxRepresentativeAddress holds the fields of getDocumentSellerTaxRepresentativeAddress. Numeric and date values keep their XML text.
type DocumentSellerTaxRepresentativeAddress struct {
	// LineOne corresponds to lineOne.
	LineOne string
	// LineTwo corresponds to lineTwo.
	LineTwo string
	// LineThree corresponds to lineThree.
	LineThree string
	// PostCode corresponds to postCode.
	PostCode string
	// City corresponds to city.
	City string
	// Country corresponds to country.
	Country string
	// SubDivision corresponds to subDivision.
	SubDivision []string
}

// GetDocumentSellerTaxRepresentativeAddress reads getDocumentSellerTaxRepresentativeAddress in document order.
func (e *Document) GetDocumentSellerTaxRepresentativeAddress() DocumentSellerTaxRepresentativeAddress {
	x := Element{e.root}
	return DocumentSellerTaxRepresentativeAddress{
		LineOne:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTaxRepresentativeTradeParty/PostalTradeAddress/LineOne"),
		LineTwo:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTaxRepresentativeTradeParty/PostalTradeAddress/LineTwo"),
		LineThree:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTaxRepresentativeTradeParty/PostalTradeAddress/LineThree"),
		PostCode:    x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTaxRepresentativeTradeParty/PostalTradeAddress/PostcodeCode"),
		City:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTaxRepresentativeTradeParty/PostalTradeAddress/CityName"),
		Country:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTaxRepresentativeTradeParty/PostalTradeAddress/CountryID"),
		SubDivision: x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTaxRepresentativeTradeParty/PostalTradeAddress/CountrySubDivisionName"),
	}
}

// DocumentSellerTaxRepresentativeLegalOrganisation holds the fields of getDocumentSellerTaxRepresentativeLegalOrganisation. Numeric and date values keep their XML text.
type DocumentSellerTaxRepresentativeLegalOrganisation struct {
	// LegalOrgId corresponds to legalOrgId.
	LegalOrgId string
	// LegalOrgType corresponds to legalOrgType.
	LegalOrgType string
	// LegalOrgName corresponds to legalOrgName.
	LegalOrgName string
}

// GetDocumentSellerTaxRepresentativeLegalOrganisation reads getDocumentSellerTaxRepresentativeLegalOrganisation in document order.
func (e *Document) GetDocumentSellerTaxRepresentativeLegalOrganisation() DocumentSellerTaxRepresentativeLegalOrganisation {
	x := Element{e.root}
	return DocumentSellerTaxRepresentativeLegalOrganisation{
		LegalOrgId:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTaxRepresentativeTradeParty/SpecifiedLegalOrganization/ID"),
		LegalOrgType: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTaxRepresentativeTradeParty/SpecifiedLegalOrganization/ID/@schemeID"),
		LegalOrgName: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTaxRepresentativeTradeParty/SpecifiedLegalOrganization/TradingBusinessName"),
	}
}

// DocumentSellerTaxRepresentativeContact holds the fields of getDocumentSellerTaxRepresentativeContact. Numeric and date values keep their XML text.
type DocumentSellerTaxRepresentativeContact struct {
	// ContactPersonName corresponds to contactPersonName.
	ContactPersonName string
	// ContactDepartmentName corresponds to contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo corresponds to contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo corresponds to contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress corresponds to contactEmailAddress.
	ContactEmailAddress string
}

// GetDocumentSellerTaxRepresentativeContact reads getDocumentSellerTaxRepresentativeContact in document order.
func (e *Document) GetDocumentSellerTaxRepresentativeContact() []DocumentSellerTaxRepresentativeContact {
	var out []DocumentSellerTaxRepresentativeContact
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerTaxRepresentativeTradeParty/DefinedTradeContact") {
		out = append(out, DocumentSellerTaxRepresentativeContact{
			ContactPersonName:     x.scalar("PersonName"),
			ContactDepartmentName: x.scalar("DepartmentName"),
			ContactPhoneNo:        x.scalar("TelephoneUniversalCommunication/CompleteNumber"),
			ContactFaxNo:          x.scalar("FaxUniversalCommunication/CompleteNumber"),
			ContactEmailAddress:   x.scalar("EmailURIUniversalCommunication/URIID"),
		})
	}
	return out
}

// DocumentBuyerTaxRepresentative holds the fields of getDocumentBuyerTaxRepresentative. Numeric and date values keep their XML text.
type DocumentBuyerTaxRepresentative struct {
	// Name corresponds to name.
	Name string
	// Id corresponds to id.
	Id []string
	// Description corresponds to description.
	Description string
}

// GetDocumentBuyerTaxRepresentative reads getDocumentBuyerTaxRepresentative in document order.
func (e *Document) GetDocumentBuyerTaxRepresentative() DocumentBuyerTaxRepresentative {
	x := Element{e.root}
	return DocumentBuyerTaxRepresentative{
		Name:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTaxRepresentativeTradeParty/Name"),
		Id:          x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTaxRepresentativeTradeParty/ID"),
		Description: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTaxRepresentativeTradeParty/Description"),
	}
}

// DocumentBuyerTaxRepresentativeGlobalId holds the fields of getDocumentBuyerTaxRepresentativeGlobalId. Numeric and date values keep their XML text.
type DocumentBuyerTaxRepresentativeGlobalId struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentBuyerTaxRepresentativeGlobalId reads getDocumentBuyerTaxRepresentativeGlobalId in document order.
func (e *Document) GetDocumentBuyerTaxRepresentativeGlobalId() []DocumentBuyerTaxRepresentativeGlobalId {
	var out []DocumentBuyerTaxRepresentativeGlobalId
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTaxRepresentativeTradeParty/GlobalID") {
		out = append(out, DocumentBuyerTaxRepresentativeGlobalId{
			SchemeID:   x.scalar("@schemeID"),
			Identifier: x.scalar(""),
		})
	}
	return out
}

// DocumentBuyerTaxRepresentativeTaxRegistration holds the fields of getDocumentBuyerTaxRepresentativeTaxRegistration. Numeric and date values keep their XML text.
type DocumentBuyerTaxRepresentativeTaxRegistration struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentBuyerTaxRepresentativeTaxRegistration reads getDocumentBuyerTaxRepresentativeTaxRegistration in document order.
func (e *Document) GetDocumentBuyerTaxRepresentativeTaxRegistration() []DocumentBuyerTaxRepresentativeTaxRegistration {
	var out []DocumentBuyerTaxRepresentativeTaxRegistration
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTaxRepresentativeTradeParty/SpecifiedTaxRegistration") {
		out = append(out, DocumentBuyerTaxRepresentativeTaxRegistration{
			SchemeID:   x.scalar("ID/@schemeID"),
			Identifier: x.scalar("ID"),
		})
	}
	return out
}

// DocumentBuyerTaxRepresentativeAddress holds the fields of getDocumentBuyerTaxRepresentativeAddress. Numeric and date values keep their XML text.
type DocumentBuyerTaxRepresentativeAddress struct {
	// LineOne corresponds to lineOne.
	LineOne string
	// LineTwo corresponds to lineTwo.
	LineTwo string
	// LineThree corresponds to lineThree.
	LineThree string
	// PostCode corresponds to postCode.
	PostCode string
	// City corresponds to city.
	City string
	// Country corresponds to country.
	Country string
	// SubDivision corresponds to subDivision.
	SubDivision []string
}

// GetDocumentBuyerTaxRepresentativeAddress reads getDocumentBuyerTaxRepresentativeAddress in document order.
func (e *Document) GetDocumentBuyerTaxRepresentativeAddress() DocumentBuyerTaxRepresentativeAddress {
	x := Element{e.root}
	return DocumentBuyerTaxRepresentativeAddress{
		LineOne:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTaxRepresentativeTradeParty/PostalTradeAddress/LineOne"),
		LineTwo:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTaxRepresentativeTradeParty/PostalTradeAddress/LineTwo"),
		LineThree:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTaxRepresentativeTradeParty/PostalTradeAddress/LineThree"),
		PostCode:    x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTaxRepresentativeTradeParty/PostalTradeAddress/PostcodeCode"),
		City:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTaxRepresentativeTradeParty/PostalTradeAddress/CityName"),
		Country:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTaxRepresentativeTradeParty/PostalTradeAddress/CountryID"),
		SubDivision: x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTaxRepresentativeTradeParty/PostalTradeAddress/CountrySubDivisionName"),
	}
}

// DocumentBuyerTaxRepresentativeLegalOrganisation holds the fields of getDocumentBuyerTaxRepresentativeLegalOrganisation. Numeric and date values keep their XML text.
type DocumentBuyerTaxRepresentativeLegalOrganisation struct {
	// LegalOrgId corresponds to legalOrgId.
	LegalOrgId string
	// LegalOrgType corresponds to legalOrgType.
	LegalOrgType string
	// LegalOrgName corresponds to legalOrgName.
	LegalOrgName string
}

// GetDocumentBuyerTaxRepresentativeLegalOrganisation reads getDocumentBuyerTaxRepresentativeLegalOrganisation in document order.
func (e *Document) GetDocumentBuyerTaxRepresentativeLegalOrganisation() DocumentBuyerTaxRepresentativeLegalOrganisation {
	x := Element{e.root}
	return DocumentBuyerTaxRepresentativeLegalOrganisation{
		LegalOrgId:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTaxRepresentativeTradeParty/SpecifiedLegalOrganization/ID"),
		LegalOrgType: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTaxRepresentativeTradeParty/SpecifiedLegalOrganization/ID/@schemeID"),
		LegalOrgName: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTaxRepresentativeTradeParty/SpecifiedLegalOrganization/TradingBusinessName"),
	}
}

// DocumentBuyerTaxRepresentativeContact holds the fields of getDocumentBuyerTaxRepresentativeContact. Numeric and date values keep their XML text.
type DocumentBuyerTaxRepresentativeContact struct {
	// ContactPersonName corresponds to contactPersonName.
	ContactPersonName string
	// ContactDepartmentName corresponds to contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo corresponds to contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo corresponds to contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress corresponds to contactEmailAddress.
	ContactEmailAddress string
}

// GetDocumentBuyerTaxRepresentativeContact reads getDocumentBuyerTaxRepresentativeContact in document order.
func (e *Document) GetDocumentBuyerTaxRepresentativeContact() []DocumentBuyerTaxRepresentativeContact {
	var out []DocumentBuyerTaxRepresentativeContact
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerTaxRepresentativeTradeParty/DefinedTradeContact") {
		out = append(out, DocumentBuyerTaxRepresentativeContact{
			ContactPersonName:     x.scalar("PersonName"),
			ContactDepartmentName: x.scalar("DepartmentName"),
			ContactPhoneNo:        x.scalar("TelephoneUniversalCommunication/CompleteNumber"),
			ContactFaxNo:          x.scalar("FaxUniversalCommunication/CompleteNumber"),
			ContactEmailAddress:   x.scalar("EmailURIUniversalCommunication/URIID"),
		})
	}
	return out
}

// DocumentProductEndUser holds the fields of getDocumentProductEndUser. Numeric and date values keep their XML text.
type DocumentProductEndUser struct {
	// Name corresponds to name.
	Name string
	// Id corresponds to id.
	Id []string
	// Description corresponds to description.
	Description string
}

// GetDocumentProductEndUser reads getDocumentProductEndUser in document order.
func (e *Document) GetDocumentProductEndUser() DocumentProductEndUser {
	x := Element{e.root}
	return DocumentProductEndUser{
		Name:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ProductEndUserTradeParty/Name"),
		Id:          x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ProductEndUserTradeParty/ID"),
		Description: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ProductEndUserTradeParty/Description"),
	}
}

// DocumentProductEndUserGlobalId holds the fields of getDocumentProductEndUserGlobalId. Numeric and date values keep their XML text.
type DocumentProductEndUserGlobalId struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentProductEndUserGlobalId reads getDocumentProductEndUserGlobalId in document order.
func (e *Document) GetDocumentProductEndUserGlobalId() []DocumentProductEndUserGlobalId {
	var out []DocumentProductEndUserGlobalId
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ProductEndUserTradeParty/GlobalID") {
		out = append(out, DocumentProductEndUserGlobalId{
			SchemeID:   x.scalar("@schemeID"),
			Identifier: x.scalar(""),
		})
	}
	return out
}

// DocumentProductEndUserTaxRegistration holds the fields of getDocumentProductEndUserTaxRegistration. Numeric and date values keep their XML text.
type DocumentProductEndUserTaxRegistration struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentProductEndUserTaxRegistration reads getDocumentProductEndUserTaxRegistration in document order.
func (e *Document) GetDocumentProductEndUserTaxRegistration() []DocumentProductEndUserTaxRegistration {
	var out []DocumentProductEndUserTaxRegistration
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ProductEndUserTradeParty/SpecifiedTaxRegistration") {
		out = append(out, DocumentProductEndUserTaxRegistration{
			SchemeID:   x.scalar("ID/@schemeID"),
			Identifier: x.scalar("ID"),
		})
	}
	return out
}

// DocumentProductEndUserAddress holds the fields of getDocumentProductEndUserAddress. Numeric and date values keep their XML text.
type DocumentProductEndUserAddress struct {
	// LineOne corresponds to lineOne.
	LineOne string
	// LineTwo corresponds to lineTwo.
	LineTwo string
	// LineThree corresponds to lineThree.
	LineThree string
	// PostCode corresponds to postCode.
	PostCode string
	// City corresponds to city.
	City string
	// Country corresponds to country.
	Country string
	// SubDivision corresponds to subDivision.
	SubDivision []string
}

// GetDocumentProductEndUserAddress reads getDocumentProductEndUserAddress in document order.
func (e *Document) GetDocumentProductEndUserAddress() DocumentProductEndUserAddress {
	x := Element{e.root}
	return DocumentProductEndUserAddress{
		LineOne:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ProductEndUserTradeParty/PostalTradeAddress/LineOne"),
		LineTwo:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ProductEndUserTradeParty/PostalTradeAddress/LineTwo"),
		LineThree:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ProductEndUserTradeParty/PostalTradeAddress/LineThree"),
		PostCode:    x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ProductEndUserTradeParty/PostalTradeAddress/PostcodeCode"),
		City:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ProductEndUserTradeParty/PostalTradeAddress/CityName"),
		Country:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ProductEndUserTradeParty/PostalTradeAddress/CountryID"),
		SubDivision: x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ProductEndUserTradeParty/PostalTradeAddress/CountrySubDivisionName"),
	}
}

// DocumentProductEndUserLegalOrganisation holds the fields of getDocumentProductEndUserLegalOrganisation. Numeric and date values keep their XML text.
type DocumentProductEndUserLegalOrganisation struct {
	// LegalOrgId corresponds to legalOrgId.
	LegalOrgId string
	// LegalOrgType corresponds to legalOrgType.
	LegalOrgType string
	// LegalOrgName corresponds to legalOrgName.
	LegalOrgName string
}

// GetDocumentProductEndUserLegalOrganisation reads getDocumentProductEndUserLegalOrganisation in document order.
func (e *Document) GetDocumentProductEndUserLegalOrganisation() DocumentProductEndUserLegalOrganisation {
	x := Element{e.root}
	return DocumentProductEndUserLegalOrganisation{
		LegalOrgId:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ProductEndUserTradeParty/SpecifiedLegalOrganization/ID"),
		LegalOrgType: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ProductEndUserTradeParty/SpecifiedLegalOrganization/ID/@schemeID"),
		LegalOrgName: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ProductEndUserTradeParty/SpecifiedLegalOrganization/TradingBusinessName"),
	}
}

// DocumentProductEndUserContact holds the fields of getDocumentProductEndUserContact. Numeric and date values keep their XML text.
type DocumentProductEndUserContact struct {
	// ContactPersonName corresponds to contactPersonName.
	ContactPersonName string
	// ContactDepartmentName corresponds to contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo corresponds to contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo corresponds to contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress corresponds to contactEmailAddress.
	ContactEmailAddress string
}

// GetDocumentProductEndUserContact reads getDocumentProductEndUserContact in document order.
func (e *Document) GetDocumentProductEndUserContact() []DocumentProductEndUserContact {
	var out []DocumentProductEndUserContact
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ProductEndUserTradeParty/DefinedTradeContact") {
		out = append(out, DocumentProductEndUserContact{
			ContactPersonName:     x.scalar("PersonName"),
			ContactDepartmentName: x.scalar("DepartmentName"),
			ContactPhoneNo:        x.scalar("TelephoneUniversalCommunication/CompleteNumber"),
			ContactFaxNo:          x.scalar("FaxUniversalCommunication/CompleteNumber"),
			ContactEmailAddress:   x.scalar("EmailURIUniversalCommunication/URIID"),
		})
	}
	return out
}

// DocumentShipTo holds the fields of getDocumentShipTo. Numeric and date values keep their XML text.
type DocumentShipTo struct {
	// Name corresponds to name.
	Name string
	// Id corresponds to id.
	Id []string
	// Description corresponds to description.
	Description string
}

// GetDocumentShipTo reads getDocumentShipTo in document order.
func (e *Document) GetDocumentShipTo() DocumentShipTo {
	x := Element{e.root}
	return DocumentShipTo{
		Name:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipToTradeParty/Name"),
		Id:          x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipToTradeParty/ID"),
		Description: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipToTradeParty/Description"),
	}
}

// DocumentShipToGlobalId holds the fields of getDocumentShipToGlobalId. Numeric and date values keep their XML text.
type DocumentShipToGlobalId struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentShipToGlobalId reads getDocumentShipToGlobalId in document order.
func (e *Document) GetDocumentShipToGlobalId() []DocumentShipToGlobalId {
	var out []DocumentShipToGlobalId
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipToTradeParty/GlobalID") {
		out = append(out, DocumentShipToGlobalId{
			SchemeID:   x.scalar("@schemeID"),
			Identifier: x.scalar(""),
		})
	}
	return out
}

// DocumentShipToTaxRegistration holds the fields of getDocumentShipToTaxRegistration. Numeric and date values keep their XML text.
type DocumentShipToTaxRegistration struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentShipToTaxRegistration reads getDocumentShipToTaxRegistration in document order.
func (e *Document) GetDocumentShipToTaxRegistration() []DocumentShipToTaxRegistration {
	var out []DocumentShipToTaxRegistration
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipToTradeParty/SpecifiedTaxRegistration") {
		out = append(out, DocumentShipToTaxRegistration{
			SchemeID:   x.scalar("ID/@schemeID"),
			Identifier: x.scalar("ID"),
		})
	}
	return out
}

// DocumentShipToAddress holds the fields of getDocumentShipToAddress. Numeric and date values keep their XML text.
type DocumentShipToAddress struct {
	// LineOne corresponds to lineOne.
	LineOne string
	// LineTwo corresponds to lineTwo.
	LineTwo string
	// LineThree corresponds to lineThree.
	LineThree string
	// PostCode corresponds to postCode.
	PostCode string
	// City corresponds to city.
	City string
	// Country corresponds to country.
	Country string
	// SubDivision corresponds to subDivision.
	SubDivision []string
}

// GetDocumentShipToAddress reads getDocumentShipToAddress in document order.
func (e *Document) GetDocumentShipToAddress() DocumentShipToAddress {
	x := Element{e.root}
	return DocumentShipToAddress{
		LineOne:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipToTradeParty/PostalTradeAddress/LineOne"),
		LineTwo:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipToTradeParty/PostalTradeAddress/LineTwo"),
		LineThree:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipToTradeParty/PostalTradeAddress/LineThree"),
		PostCode:    x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipToTradeParty/PostalTradeAddress/PostcodeCode"),
		City:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipToTradeParty/PostalTradeAddress/CityName"),
		Country:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipToTradeParty/PostalTradeAddress/CountryID"),
		SubDivision: x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipToTradeParty/PostalTradeAddress/CountrySubDivisionName"),
	}
}

// DocumentShipToLegalOrganisation holds the fields of getDocumentShipToLegalOrganisation. Numeric and date values keep their XML text.
type DocumentShipToLegalOrganisation struct {
	// LegalOrgid corresponds to legalOrgid.
	LegalOrgid string
	// LegalOrgType corresponds to legalOrgType.
	LegalOrgType string
	// LegalOrgName corresponds to legalOrgName.
	LegalOrgName string
}

// GetDocumentShipToLegalOrganisation reads getDocumentShipToLegalOrganisation in document order.
func (e *Document) GetDocumentShipToLegalOrganisation() DocumentShipToLegalOrganisation {
	x := Element{e.root}
	return DocumentShipToLegalOrganisation{
		LegalOrgid:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipToTradeParty/SpecifiedLegalOrganization/ID"),
		LegalOrgType: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipToTradeParty/SpecifiedLegalOrganization/ID/@schemeID"),
		LegalOrgName: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipToTradeParty/SpecifiedLegalOrganization/TradingBusinessName"),
	}
}

// DocumentShipToContact holds the fields of getDocumentShipToContact. Numeric and date values keep their XML text.
type DocumentShipToContact struct {
	// ContactPersonName corresponds to contactPersonName.
	ContactPersonName string
	// ContactDepartmentName corresponds to contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo corresponds to contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo corresponds to contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress corresponds to contactEmailAddress.
	ContactEmailAddress string
}

// GetDocumentShipToContact reads getDocumentShipToContact in document order.
func (e *Document) GetDocumentShipToContact() []DocumentShipToContact {
	var out []DocumentShipToContact
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipToTradeParty/DefinedTradeContact") {
		out = append(out, DocumentShipToContact{
			ContactPersonName:     x.scalar("PersonName"),
			ContactDepartmentName: x.scalar("DepartmentName"),
			ContactPhoneNo:        x.scalar("TelephoneUniversalCommunication/CompleteNumber"),
			ContactFaxNo:          x.scalar("FaxUniversalCommunication/CompleteNumber"),
			ContactEmailAddress:   x.scalar("EmailURIUniversalCommunication/URIID"),
		})
	}
	return out
}

// DocumentUltimateShipTo holds the fields of getDocumentUltimateShipTo. Numeric and date values keep their XML text.
type DocumentUltimateShipTo struct {
	// Name corresponds to name.
	Name string
	// Id corresponds to id.
	Id []string
	// Description corresponds to description.
	Description string
}

// GetDocumentUltimateShipTo reads getDocumentUltimateShipTo in document order.
func (e *Document) GetDocumentUltimateShipTo() DocumentUltimateShipTo {
	x := Element{e.root}
	return DocumentUltimateShipTo{
		Name:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/UltimateShipToTradeParty/Name"),
		Id:          x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/UltimateShipToTradeParty/ID"),
		Description: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/UltimateShipToTradeParty/Description"),
	}
}

// DocumentUltimateShipToGlobalId holds the fields of getDocumentUltimateShipToGlobalId. Numeric and date values keep their XML text.
type DocumentUltimateShipToGlobalId struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentUltimateShipToGlobalId reads getDocumentUltimateShipToGlobalId in document order.
func (e *Document) GetDocumentUltimateShipToGlobalId() []DocumentUltimateShipToGlobalId {
	var out []DocumentUltimateShipToGlobalId
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/UltimateShipToTradeParty/GlobalID") {
		out = append(out, DocumentUltimateShipToGlobalId{
			SchemeID:   x.scalar("@schemeID"),
			Identifier: x.scalar(""),
		})
	}
	return out
}

// DocumentUltimateShipToTaxRegistration holds the fields of getDocumentUltimateShipToTaxRegistration. Numeric and date values keep their XML text.
type DocumentUltimateShipToTaxRegistration struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentUltimateShipToTaxRegistration reads getDocumentUltimateShipToTaxRegistration in document order.
func (e *Document) GetDocumentUltimateShipToTaxRegistration() []DocumentUltimateShipToTaxRegistration {
	var out []DocumentUltimateShipToTaxRegistration
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/UltimateShipToTradeParty/SpecifiedTaxRegistration") {
		out = append(out, DocumentUltimateShipToTaxRegistration{
			SchemeID:   x.scalar("ID/@schemeID"),
			Identifier: x.scalar("ID"),
		})
	}
	return out
}

// DocumentUltimateShipToAddress holds the fields of getDocumentUltimateShipToAddress. Numeric and date values keep their XML text.
type DocumentUltimateShipToAddress struct {
	// LineOne corresponds to lineOne.
	LineOne string
	// LineTwo corresponds to lineTwo.
	LineTwo string
	// LineThree corresponds to lineThree.
	LineThree string
	// PostCode corresponds to postCode.
	PostCode string
	// City corresponds to city.
	City string
	// Country corresponds to country.
	Country string
	// SubDivision corresponds to subDivision.
	SubDivision []string
}

// GetDocumentUltimateShipToAddress reads getDocumentUltimateShipToAddress in document order.
func (e *Document) GetDocumentUltimateShipToAddress() DocumentUltimateShipToAddress {
	x := Element{e.root}
	return DocumentUltimateShipToAddress{
		LineOne:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/UltimateShipToTradeParty/PostalTradeAddress/LineOne"),
		LineTwo:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/UltimateShipToTradeParty/PostalTradeAddress/LineTwo"),
		LineThree:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/UltimateShipToTradeParty/PostalTradeAddress/LineThree"),
		PostCode:    x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/UltimateShipToTradeParty/PostalTradeAddress/PostcodeCode"),
		City:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/UltimateShipToTradeParty/PostalTradeAddress/CityName"),
		Country:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/UltimateShipToTradeParty/PostalTradeAddress/CountryID"),
		SubDivision: x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/UltimateShipToTradeParty/PostalTradeAddress/CountrySubDivisionName"),
	}
}

// DocumentUltimateShipToLegalOrganisation holds the fields of getDocumentUltimateShipToLegalOrganisation. Numeric and date values keep their XML text.
type DocumentUltimateShipToLegalOrganisation struct {
	// LegalOrgId corresponds to legalOrgId.
	LegalOrgId string
	// LegalOrgType corresponds to legalOrgType.
	LegalOrgType string
	// LegalOrgName corresponds to legalOrgName.
	LegalOrgName string
}

// GetDocumentUltimateShipToLegalOrganisation reads getDocumentUltimateShipToLegalOrganisation in document order.
func (e *Document) GetDocumentUltimateShipToLegalOrganisation() DocumentUltimateShipToLegalOrganisation {
	x := Element{e.root}
	return DocumentUltimateShipToLegalOrganisation{
		LegalOrgId:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/UltimateShipToTradeParty/SpecifiedLegalOrganization/ID"),
		LegalOrgType: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/UltimateShipToTradeParty/SpecifiedLegalOrganization/ID/@schemeID"),
		LegalOrgName: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/UltimateShipToTradeParty/SpecifiedLegalOrganization/TradingBusinessName"),
	}
}

// DocumentUltimateShipToContact holds the fields of getDocumentUltimateShipToContact. Numeric and date values keep their XML text.
type DocumentUltimateShipToContact struct {
	// ContactPersonName corresponds to contactPersonName.
	ContactPersonName string
	// ContactDepartmentName corresponds to contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo corresponds to contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo corresponds to contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress corresponds to contactEmailAddress.
	ContactEmailAddress string
}

// GetDocumentUltimateShipToContact reads getDocumentUltimateShipToContact in document order.
func (e *Document) GetDocumentUltimateShipToContact() []DocumentUltimateShipToContact {
	var out []DocumentUltimateShipToContact
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/UltimateShipToTradeParty/DefinedTradeContact") {
		out = append(out, DocumentUltimateShipToContact{
			ContactPersonName:     x.scalar("PersonName"),
			ContactDepartmentName: x.scalar("DepartmentName"),
			ContactPhoneNo:        x.scalar("TelephoneUniversalCommunication/CompleteNumber"),
			ContactFaxNo:          x.scalar("FaxUniversalCommunication/CompleteNumber"),
			ContactEmailAddress:   x.scalar("EmailURIUniversalCommunication/URIID"),
		})
	}
	return out
}

// DocumentShipFrom holds the fields of getDocumentShipFrom. Numeric and date values keep their XML text.
type DocumentShipFrom struct {
	// Name corresponds to name.
	Name string
	// Id corresponds to id.
	Id []string
	// Description corresponds to description.
	Description string
}

// GetDocumentShipFrom reads getDocumentShipFrom in document order.
func (e *Document) GetDocumentShipFrom() DocumentShipFrom {
	x := Element{e.root}
	return DocumentShipFrom{
		Name:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipFromTradeParty/Name"),
		Id:          x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipFromTradeParty/ID"),
		Description: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipFromTradeParty/Description"),
	}
}

// DocumentShipFromGlobalId holds the fields of getDocumentShipFromGlobalId. Numeric and date values keep their XML text.
type DocumentShipFromGlobalId struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentShipFromGlobalId reads getDocumentShipFromGlobalId in document order.
func (e *Document) GetDocumentShipFromGlobalId() []DocumentShipFromGlobalId {
	var out []DocumentShipFromGlobalId
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipFromTradeParty/GlobalID") {
		out = append(out, DocumentShipFromGlobalId{
			SchemeID:   x.scalar("@schemeID"),
			Identifier: x.scalar(""),
		})
	}
	return out
}

// DocumentShipFromTaxRegistration holds the fields of getDocumentShipFromTaxRegistration. Numeric and date values keep their XML text.
type DocumentShipFromTaxRegistration struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentShipFromTaxRegistration reads getDocumentShipFromTaxRegistration in document order.
func (e *Document) GetDocumentShipFromTaxRegistration() []DocumentShipFromTaxRegistration {
	var out []DocumentShipFromTaxRegistration
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipFromTradeParty/SpecifiedTaxRegistration") {
		out = append(out, DocumentShipFromTaxRegistration{
			SchemeID:   x.scalar("ID/@schemeID"),
			Identifier: x.scalar("ID"),
		})
	}
	return out
}

// DocumentShipFromAddress holds the fields of getDocumentShipFromAddress. Numeric and date values keep their XML text.
type DocumentShipFromAddress struct {
	// LineOne corresponds to lineOne.
	LineOne string
	// LineTwo corresponds to lineTwo.
	LineTwo string
	// LineThree corresponds to lineThree.
	LineThree string
	// PostCode corresponds to postCode.
	PostCode string
	// City corresponds to city.
	City string
	// Country corresponds to country.
	Country string
	// SubDivision corresponds to subDivision.
	SubDivision []string
}

// GetDocumentShipFromAddress reads getDocumentShipFromAddress in document order.
func (e *Document) GetDocumentShipFromAddress() DocumentShipFromAddress {
	x := Element{e.root}
	return DocumentShipFromAddress{
		LineOne:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipFromTradeParty/PostalTradeAddress/LineOne"),
		LineTwo:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipFromTradeParty/PostalTradeAddress/LineTwo"),
		LineThree:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipFromTradeParty/PostalTradeAddress/LineThree"),
		PostCode:    x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipFromTradeParty/PostalTradeAddress/PostcodeCode"),
		City:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipFromTradeParty/PostalTradeAddress/CityName"),
		Country:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipFromTradeParty/PostalTradeAddress/CountryID"),
		SubDivision: x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipFromTradeParty/PostalTradeAddress/CountrySubDivisionName"),
	}
}

// DocumentShipFromLegalOrganisation holds the fields of getDocumentShipFromLegalOrganisation. Numeric and date values keep their XML text.
type DocumentShipFromLegalOrganisation struct {
	// LegalOrgId corresponds to legalOrgId.
	LegalOrgId string
	// LegalOrgType corresponds to legalOrgType.
	LegalOrgType string
	// LegalOrgName corresponds to legalOrgName.
	LegalOrgName string
}

// GetDocumentShipFromLegalOrganisation reads getDocumentShipFromLegalOrganisation in document order.
func (e *Document) GetDocumentShipFromLegalOrganisation() DocumentShipFromLegalOrganisation {
	x := Element{e.root}
	return DocumentShipFromLegalOrganisation{
		LegalOrgId:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipFromTradeParty/SpecifiedLegalOrganization/ID"),
		LegalOrgType: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipFromTradeParty/SpecifiedLegalOrganization/ID/@schemeID"),
		LegalOrgName: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipFromTradeParty/SpecifiedLegalOrganization/TradingBusinessName"),
	}
}

// DocumentShipFromContact holds the fields of getDocumentShipFromContact. Numeric and date values keep their XML text.
type DocumentShipFromContact struct {
	// ContactPersonName corresponds to contactPersonName.
	ContactPersonName string
	// ContactDepartmentName corresponds to contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo corresponds to contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo corresponds to contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress corresponds to contactEmailAddress.
	ContactEmailAddress string
}

// GetDocumentShipFromContact reads getDocumentShipFromContact in document order.
func (e *Document) GetDocumentShipFromContact() []DocumentShipFromContact {
	var out []DocumentShipFromContact
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ShipFromTradeParty/DefinedTradeContact") {
		out = append(out, DocumentShipFromContact{
			ContactPersonName:     x.scalar("PersonName"),
			ContactDepartmentName: x.scalar("DepartmentName"),
			ContactPhoneNo:        x.scalar("TelephoneUniversalCommunication/CompleteNumber"),
			ContactFaxNo:          x.scalar("FaxUniversalCommunication/CompleteNumber"),
			ContactEmailAddress:   x.scalar("EmailURIUniversalCommunication/URIID"),
		})
	}
	return out
}

// DocumentInvoicer holds the fields of getDocumentInvoicer. Numeric and date values keep their XML text.
type DocumentInvoicer struct {
	// Name corresponds to name.
	Name string
	// Id corresponds to id.
	Id []string
	// Description corresponds to description.
	Description string
}

// GetDocumentInvoicer reads getDocumentInvoicer in document order.
func (e *Document) GetDocumentInvoicer() DocumentInvoicer {
	x := Element{e.root}
	return DocumentInvoicer{
		Name:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoicerTradeParty/Name"),
		Id:          x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoicerTradeParty/ID"),
		Description: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoicerTradeParty/Description"),
	}
}

// DocumentInvoicerGlobalId holds the fields of getDocumentInvoicerGlobalId. Numeric and date values keep their XML text.
type DocumentInvoicerGlobalId struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentInvoicerGlobalId reads getDocumentInvoicerGlobalId in document order.
func (e *Document) GetDocumentInvoicerGlobalId() []DocumentInvoicerGlobalId {
	var out []DocumentInvoicerGlobalId
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoicerTradeParty/GlobalID") {
		out = append(out, DocumentInvoicerGlobalId{
			SchemeID:   x.scalar("@schemeID"),
			Identifier: x.scalar(""),
		})
	}
	return out
}

// DocumentInvoicerTaxRegistration holds the fields of getDocumentInvoicerTaxRegistration. Numeric and date values keep their XML text.
type DocumentInvoicerTaxRegistration struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentInvoicerTaxRegistration reads getDocumentInvoicerTaxRegistration in document order.
func (e *Document) GetDocumentInvoicerTaxRegistration() []DocumentInvoicerTaxRegistration {
	var out []DocumentInvoicerTaxRegistration
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoicerTradeParty/SpecifiedTaxRegistration") {
		out = append(out, DocumentInvoicerTaxRegistration{
			SchemeID:   x.scalar("ID/@schemeID"),
			Identifier: x.scalar("ID"),
		})
	}
	return out
}

// DocumentInvoicerAddress holds the fields of getDocumentInvoicerAddress. Numeric and date values keep their XML text.
type DocumentInvoicerAddress struct {
	// LineOne corresponds to lineOne.
	LineOne string
	// LineTwo corresponds to lineTwo.
	LineTwo string
	// LineThree corresponds to lineThree.
	LineThree string
	// PostCode corresponds to postCode.
	PostCode string
	// City corresponds to city.
	City string
	// Country corresponds to country.
	Country string
	// SubDivision corresponds to subDivision.
	SubDivision []string
}

// GetDocumentInvoicerAddress reads getDocumentInvoicerAddress in document order.
func (e *Document) GetDocumentInvoicerAddress() DocumentInvoicerAddress {
	x := Element{e.root}
	return DocumentInvoicerAddress{
		LineOne:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoicerTradeParty/PostalTradeAddress/LineOne"),
		LineTwo:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoicerTradeParty/PostalTradeAddress/LineTwo"),
		LineThree:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoicerTradeParty/PostalTradeAddress/LineThree"),
		PostCode:    x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoicerTradeParty/PostalTradeAddress/PostcodeCode"),
		City:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoicerTradeParty/PostalTradeAddress/CityName"),
		Country:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoicerTradeParty/PostalTradeAddress/CountryID"),
		SubDivision: x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoicerTradeParty/PostalTradeAddress/CountrySubDivisionName"),
	}
}

// DocumentInvoicerLegalOrganisation holds the fields of getDocumentInvoicerLegalOrganisation. Numeric and date values keep their XML text.
type DocumentInvoicerLegalOrganisation struct {
	// LegalOrgId corresponds to legalOrgId.
	LegalOrgId string
	// LegalOrgType corresponds to legalOrgType.
	LegalOrgType string
	// LegalOrgName corresponds to legalOrgName.
	LegalOrgName string
}

// GetDocumentInvoicerLegalOrganisation reads getDocumentInvoicerLegalOrganisation in document order.
func (e *Document) GetDocumentInvoicerLegalOrganisation() DocumentInvoicerLegalOrganisation {
	x := Element{e.root}
	return DocumentInvoicerLegalOrganisation{
		LegalOrgId:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoicerTradeParty/SpecifiedLegalOrganization/ID"),
		LegalOrgType: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoicerTradeParty/SpecifiedLegalOrganization/ID/@schemeID"),
		LegalOrgName: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoicerTradeParty/SpecifiedLegalOrganization/TradingBusinessName"),
	}
}

// DocumentInvoicerContact holds the fields of getDocumentInvoicerContact. Numeric and date values keep their XML text.
type DocumentInvoicerContact struct {
	// ContactPersonName corresponds to contactPersonName.
	ContactPersonName string
	// ContactDepartmentName corresponds to contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo corresponds to contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo corresponds to contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress corresponds to contactEmailAddress.
	ContactEmailAddress string
}

// GetDocumentInvoicerContact reads getDocumentInvoicerContact in document order.
func (e *Document) GetDocumentInvoicerContact() []DocumentInvoicerContact {
	var out []DocumentInvoicerContact
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoicerTradeParty/DefinedTradeContact") {
		out = append(out, DocumentInvoicerContact{
			ContactPersonName:     x.scalar("PersonName"),
			ContactDepartmentName: x.scalar("DepartmentName"),
			ContactPhoneNo:        x.scalar("TelephoneUniversalCommunication/CompleteNumber"),
			ContactFaxNo:          x.scalar("FaxUniversalCommunication/CompleteNumber"),
			ContactEmailAddress:   x.scalar("EmailURIUniversalCommunication/URIID"),
		})
	}
	return out
}

// DocumentInvoicee holds the fields of getDocumentInvoicee. Numeric and date values keep their XML text.
type DocumentInvoicee struct {
	// Name corresponds to name.
	Name string
	// Id corresponds to id.
	Id []string
	// Description corresponds to description.
	Description string
}

// GetDocumentInvoicee reads getDocumentInvoicee in document order.
func (e *Document) GetDocumentInvoicee() DocumentInvoicee {
	x := Element{e.root}
	return DocumentInvoicee{
		Name:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceeTradeParty/Name"),
		Id:          x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceeTradeParty/ID"),
		Description: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceeTradeParty/Description"),
	}
}

// DocumentInvoiceeGlobalId holds the fields of getDocumentInvoiceeGlobalId. Numeric and date values keep their XML text.
type DocumentInvoiceeGlobalId struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentInvoiceeGlobalId reads getDocumentInvoiceeGlobalId in document order.
func (e *Document) GetDocumentInvoiceeGlobalId() []DocumentInvoiceeGlobalId {
	var out []DocumentInvoiceeGlobalId
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceeTradeParty/GlobalID") {
		out = append(out, DocumentInvoiceeGlobalId{
			SchemeID:   x.scalar("@schemeID"),
			Identifier: x.scalar(""),
		})
	}
	return out
}

// DocumentInvoiceeTaxRegistration holds the fields of getDocumentInvoiceeTaxRegistration. Numeric and date values keep their XML text.
type DocumentInvoiceeTaxRegistration struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentInvoiceeTaxRegistration reads getDocumentInvoiceeTaxRegistration in document order.
func (e *Document) GetDocumentInvoiceeTaxRegistration() []DocumentInvoiceeTaxRegistration {
	var out []DocumentInvoiceeTaxRegistration
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceeTradeParty/SpecifiedTaxRegistration") {
		out = append(out, DocumentInvoiceeTaxRegistration{
			SchemeID:   x.scalar("ID/@schemeID"),
			Identifier: x.scalar("ID"),
		})
	}
	return out
}

// DocumentInvoiceeAddress holds the fields of getDocumentInvoiceeAddress. Numeric and date values keep their XML text.
type DocumentInvoiceeAddress struct {
	// LineOne corresponds to lineOne.
	LineOne string
	// LineTwo corresponds to lineTwo.
	LineTwo string
	// LineThree corresponds to lineThree.
	LineThree string
	// PostCode corresponds to postCode.
	PostCode string
	// City corresponds to city.
	City string
	// Country corresponds to country.
	Country string
	// SubDivision corresponds to subDivision.
	SubDivision []string
}

// GetDocumentInvoiceeAddress reads getDocumentInvoiceeAddress in document order.
func (e *Document) GetDocumentInvoiceeAddress() DocumentInvoiceeAddress {
	x := Element{e.root}
	return DocumentInvoiceeAddress{
		LineOne:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceeTradeParty/PostalTradeAddress/LineOne"),
		LineTwo:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceeTradeParty/PostalTradeAddress/LineTwo"),
		LineThree:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceeTradeParty/PostalTradeAddress/LineThree"),
		PostCode:    x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceeTradeParty/PostalTradeAddress/PostcodeCode"),
		City:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceeTradeParty/PostalTradeAddress/CityName"),
		Country:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceeTradeParty/PostalTradeAddress/CountryID"),
		SubDivision: x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceeTradeParty/PostalTradeAddress/CountrySubDivisionName"),
	}
}

// DocumentInvoiceeLegalOrganisation holds the fields of getDocumentInvoiceeLegalOrganisation. Numeric and date values keep their XML text.
type DocumentInvoiceeLegalOrganisation struct {
	// LegalOrgId corresponds to legalOrgId.
	LegalOrgId string
	// LegalOrgType corresponds to legalOrgType.
	LegalOrgType string
	// LegalOrgName corresponds to legalOrgName.
	LegalOrgName string
}

// GetDocumentInvoiceeLegalOrganisation reads getDocumentInvoiceeLegalOrganisation in document order.
func (e *Document) GetDocumentInvoiceeLegalOrganisation() DocumentInvoiceeLegalOrganisation {
	x := Element{e.root}
	return DocumentInvoiceeLegalOrganisation{
		LegalOrgId:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceeTradeParty/SpecifiedLegalOrganization/ID"),
		LegalOrgType: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceeTradeParty/SpecifiedLegalOrganization/ID/@schemeID"),
		LegalOrgName: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceeTradeParty/SpecifiedLegalOrganization/TradingBusinessName"),
	}
}

// DocumentInvoiceeContact holds the fields of getDocumentInvoiceeContact. Numeric and date values keep their XML text.
type DocumentInvoiceeContact struct {
	// ContactPersonName corresponds to contactPersonName.
	ContactPersonName string
	// ContactDepartmentName corresponds to contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo corresponds to contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo corresponds to contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress corresponds to contactEmailAddress.
	ContactEmailAddress string
}

// GetDocumentInvoiceeContact reads getDocumentInvoiceeContact in document order.
func (e *Document) GetDocumentInvoiceeContact() []DocumentInvoiceeContact {
	var out []DocumentInvoiceeContact
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceeTradeParty/DefinedTradeContact") {
		out = append(out, DocumentInvoiceeContact{
			ContactPersonName:     x.scalar("PersonName"),
			ContactDepartmentName: x.scalar("DepartmentName"),
			ContactPhoneNo:        x.scalar("TelephoneUniversalCommunication/CompleteNumber"),
			ContactFaxNo:          x.scalar("FaxUniversalCommunication/CompleteNumber"),
			ContactEmailAddress:   x.scalar("EmailURIUniversalCommunication/URIID"),
		})
	}
	return out
}

// DocumentPayee holds the fields of getDocumentPayee. Numeric and date values keep their XML text.
type DocumentPayee struct {
	// Name corresponds to name.
	Name string
	// Id corresponds to id.
	Id []string
	// Description corresponds to description.
	Description string
}

// GetDocumentPayee reads getDocumentPayee in document order.
func (e *Document) GetDocumentPayee() DocumentPayee {
	x := Element{e.root}
	return DocumentPayee{
		Name:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/PayeeTradeParty/Name"),
		Id:          x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/PayeeTradeParty/ID"),
		Description: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/PayeeTradeParty/Description"),
	}
}

// DocumentPayeeGlobalId holds the fields of getDocumentPayeeGlobalId. Numeric and date values keep their XML text.
type DocumentPayeeGlobalId struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentPayeeGlobalId reads getDocumentPayeeGlobalId in document order.
func (e *Document) GetDocumentPayeeGlobalId() []DocumentPayeeGlobalId {
	var out []DocumentPayeeGlobalId
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/PayeeTradeParty/GlobalID") {
		out = append(out, DocumentPayeeGlobalId{
			SchemeID:   x.scalar("@schemeID"),
			Identifier: x.scalar(""),
		})
	}
	return out
}

// DocumentPayeeTaxRegistration holds the fields of getDocumentPayeeTaxRegistration. Numeric and date values keep their XML text.
type DocumentPayeeTaxRegistration struct {
	// SchemeID corresponds to schemeID.
	SchemeID string
	// Identifier corresponds to identifier.
	Identifier string
}

// GetDocumentPayeeTaxRegistration reads getDocumentPayeeTaxRegistration in document order.
func (e *Document) GetDocumentPayeeTaxRegistration() []DocumentPayeeTaxRegistration {
	var out []DocumentPayeeTaxRegistration
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/PayeeTradeParty/SpecifiedTaxRegistration") {
		out = append(out, DocumentPayeeTaxRegistration{
			SchemeID:   x.scalar("ID/@schemeID"),
			Identifier: x.scalar("ID"),
		})
	}
	return out
}

// DocumentPayeeAddress holds the fields of getDocumentPayeeAddress. Numeric and date values keep their XML text.
type DocumentPayeeAddress struct {
	// LineOne corresponds to lineOne.
	LineOne string
	// LineTwo corresponds to lineTwo.
	LineTwo string
	// LineThree corresponds to lineThree.
	LineThree string
	// PostCode corresponds to postCode.
	PostCode string
	// City corresponds to city.
	City string
	// Country corresponds to country.
	Country string
	// SubDivision corresponds to subDivision.
	SubDivision []string
}

// GetDocumentPayeeAddress reads getDocumentPayeeAddress in document order.
func (e *Document) GetDocumentPayeeAddress() DocumentPayeeAddress {
	x := Element{e.root}
	return DocumentPayeeAddress{
		LineOne:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/PayeeTradeParty/PostalTradeAddress/LineOne"),
		LineTwo:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/PayeeTradeParty/PostalTradeAddress/LineTwo"),
		LineThree:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/PayeeTradeParty/PostalTradeAddress/LineThree"),
		PostCode:    x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/PayeeTradeParty/PostalTradeAddress/PostcodeCode"),
		City:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/PayeeTradeParty/PostalTradeAddress/CityName"),
		Country:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/PayeeTradeParty/PostalTradeAddress/CountryID"),
		SubDivision: x.texts("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/PayeeTradeParty/PostalTradeAddress/CountrySubDivisionName"),
	}
}

// DocumentPayeeLegalOrganisation holds the fields of getDocumentPayeeLegalOrganisation. Numeric and date values keep their XML text.
type DocumentPayeeLegalOrganisation struct {
	// LegalOrgId corresponds to legalOrgId.
	LegalOrgId string
	// LegalOrgType corresponds to legalOrgType.
	LegalOrgType string
	// LegalOrgName corresponds to legalOrgName.
	LegalOrgName string
}

// GetDocumentPayeeLegalOrganisation reads getDocumentPayeeLegalOrganisation in document order.
func (e *Document) GetDocumentPayeeLegalOrganisation() DocumentPayeeLegalOrganisation {
	x := Element{e.root}
	return DocumentPayeeLegalOrganisation{
		LegalOrgId:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/PayeeTradeParty/SpecifiedLegalOrganization/ID"),
		LegalOrgType: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/PayeeTradeParty/SpecifiedLegalOrganization/ID/@schemeID"),
		LegalOrgName: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/PayeeTradeParty/SpecifiedLegalOrganization/TradingBusinessName"),
	}
}

// DocumentPayeeContact holds the fields of getDocumentPayeeContact. Numeric and date values keep their XML text.
type DocumentPayeeContact struct {
	// ContactPersonName corresponds to contactPersonName.
	ContactPersonName string
	// ContactDepartmentName corresponds to contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo corresponds to contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo corresponds to contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress corresponds to contactEmailAddress.
	ContactEmailAddress string
}

// GetDocumentPayeeContact reads getDocumentPayeeContact in document order.
func (e *Document) GetDocumentPayeeContact() []DocumentPayeeContact {
	var out []DocumentPayeeContact
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/PayeeTradeParty/DefinedTradeContact") {
		out = append(out, DocumentPayeeContact{
			ContactPersonName:     x.scalar("PersonName"),
			ContactDepartmentName: x.scalar("DepartmentName"),
			ContactPhoneNo:        x.scalar("TelephoneUniversalCommunication/CompleteNumber"),
			ContactFaxNo:          x.scalar("FaxUniversalCommunication/CompleteNumber"),
			ContactEmailAddress:   x.scalar("EmailURIUniversalCommunication/URIID"),
		})
	}
	return out
}

// DocumentDeliveryTerms holds the fields of getDocumentDeliveryTerms. Numeric and date values keep their XML text.
type DocumentDeliveryTerms struct {
	// Code corresponds to code.
	Code string
}

// GetDocumentDeliveryTerms reads getDocumentDeliveryTerms in document order.
func (e *Document) GetDocumentDeliveryTerms() DocumentDeliveryTerms {
	x := Element{e.root}
	return DocumentDeliveryTerms{
		Code: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ApplicableTradeDeliveryTerms/DeliveryTypeCode"),
	}
}

// DocumentSellerOrderReferencedDocument holds the fields of getDocumentSellerOrderReferencedDocument. Numeric and date values keep their XML text.
type DocumentSellerOrderReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentSellerOrderReferencedDocument reads getDocumentSellerOrderReferencedDocument in document order.
func (e *Document) GetDocumentSellerOrderReferencedDocument() DocumentSellerOrderReferencedDocument {
	x := Element{e.root}
	return DocumentSellerOrderReferencedDocument{
		IssuerAssignedId: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerOrderReferencedDocument/IssuerAssignedID"),
		IssueDate:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SellerOrderReferencedDocument/FormattedIssueDateTime/DateTimeString"),
	}
}

// DocumentBuyerOrderReferencedDocument holds the fields of getDocumentBuyerOrderReferencedDocument. Numeric and date values keep their XML text.
type DocumentBuyerOrderReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentBuyerOrderReferencedDocument reads getDocumentBuyerOrderReferencedDocument in document order.
func (e *Document) GetDocumentBuyerOrderReferencedDocument() DocumentBuyerOrderReferencedDocument {
	x := Element{e.root}
	return DocumentBuyerOrderReferencedDocument{
		IssuerAssignedId: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerOrderReferencedDocument/IssuerAssignedID"),
		IssueDate:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/BuyerOrderReferencedDocument/FormattedIssueDateTime/DateTimeString"),
	}
}

// DocumentQuotationReferencedDocument holds the fields of getDocumentQuotationReferencedDocument. Numeric and date values keep their XML text.
type DocumentQuotationReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentQuotationReferencedDocument reads getDocumentQuotationReferencedDocument in document order.
func (e *Document) GetDocumentQuotationReferencedDocument() DocumentQuotationReferencedDocument {
	x := Element{e.root}
	return DocumentQuotationReferencedDocument{
		IssuerAssignedId: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/QuotationReferencedDocument/IssuerAssignedID"),
		IssueDate:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/QuotationReferencedDocument/FormattedIssueDateTime/DateTimeString"),
	}
}

// DocumentContractReferencedDocument holds the fields of getDocumentContractReferencedDocument. Numeric and date values keep their XML text.
type DocumentContractReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentContractReferencedDocument reads getDocumentContractReferencedDocument in document order.
func (e *Document) GetDocumentContractReferencedDocument() DocumentContractReferencedDocument {
	x := Element{e.root}
	return DocumentContractReferencedDocument{
		IssuerAssignedId: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ContractReferencedDocument/IssuerAssignedID"),
		IssueDate:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/ContractReferencedDocument/FormattedIssueDateTime/DateTimeString"),
	}
}

// DocumentAdditionalReferencedDocument holds the fields of getDocumentAdditionalReferencedDocument. Numeric and date values keep their XML text.
type DocumentAdditionalReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// TypeCode corresponds to typeCode.
	TypeCode string
	// UriId corresponds to uriId.
	UriId string
	// Name corresponds to name.
	Name []string
	// RefTypeCode corresponds to refTypeCode.
	RefTypeCode string
	// IssueDate corresponds to issueDate.
	IssueDate string
	// BinaryMimeCode corresponds to binaryMimeCode.
	BinaryMimeCode string
	// BinaryFilename corresponds to binaryFilename.
	BinaryFilename string
	// Base64Data corresponds to base64Data.
	Base64Data string
}

// GetDocumentAdditionalReferencedDocument reads getDocumentAdditionalReferencedDocument in document order.
func (e *Document) GetDocumentAdditionalReferencedDocument() []DocumentAdditionalReferencedDocument {
	var out []DocumentAdditionalReferencedDocument
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/AdditionalReferencedDocument") {
		out = append(out, DocumentAdditionalReferencedDocument{
			IssuerAssignedId: x.scalar("IssuerAssignedID"),
			TypeCode:         x.scalar("TypeCode"),
			UriId:            x.scalar("URIID"),
			Name:             x.texts("Name"),
			RefTypeCode:      x.scalar("ReferenceTypeCode"),
			IssueDate:        x.scalar("FormattedIssueDateTime/DateTimeString"),
			BinaryMimeCode:   x.scalar("AttachmentBinaryObject/@mimeCode"),
			BinaryFilename:   x.scalar("AttachmentBinaryObject/@filename"),
			Base64Data:       x.scalar("AttachmentBinaryObject"),
		})
	}
	return out
}

// DocumentAdditionalReferencedDocuments holds the fields of getDocumentAdditionalReferencedDocuments. Numeric and date values keep their XML text.
type DocumentAdditionalReferencedDocuments struct {
	// IssuerAssignedID corresponds to IssuerAssignedID.
	IssuerAssignedID string
	// URIID corresponds to URIID.
	URIID string
	// LineID corresponds to LineID.
	LineID string
	// TypeCode corresponds to TypeCode.
	TypeCode string
	// ReferenceTypeCode corresponds to ReferenceTypeCode.
	ReferenceTypeCode string
	// FormattedIssueDateTime corresponds to FormattedIssueDateTime.
	FormattedIssueDateTime string
}

// GetDocumentAdditionalReferencedDocuments reads getDocumentAdditionalReferencedDocuments in document order.
func (e *Document) GetDocumentAdditionalReferencedDocuments() []DocumentAdditionalReferencedDocuments {
	var out []DocumentAdditionalReferencedDocuments
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/AdditionalReferencedDocument") {
		out = append(out, DocumentAdditionalReferencedDocuments{
			IssuerAssignedID:       x.scalar("IssuerAssignedID"),
			URIID:                  x.scalar("URIID"),
			LineID:                 x.scalar("LineID"),
			TypeCode:               x.scalar("TypeCode"),
			ReferenceTypeCode:      x.scalar("ReferenceTypeCode"),
			FormattedIssueDateTime: x.scalar("FormattedIssueDateTime/DateTimeString"),
		})
	}
	return out
}

// DocumentInvoiceReferencedDocument holds the fields of getDocumentInvoiceReferencedDocument. Numeric and date values keep their XML text.
type DocumentInvoiceReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// TypeCode corresponds to typeCode.
	TypeCode string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentInvoiceReferencedDocument reads getDocumentInvoiceReferencedDocument in document order.
func (e *Document) GetDocumentInvoiceReferencedDocument() []DocumentInvoiceReferencedDocument {
	var out []DocumentInvoiceReferencedDocument
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceReferencedDocument") {
		out = append(out, DocumentInvoiceReferencedDocument{
			IssuerAssignedId: x.scalar("IssuerAssignedID"),
			TypeCode:         x.scalar("TypeCode"),
			IssueDate:        x.scalar("FormattedIssueDateTime/DateTimeString"),
		})
	}
	return out
}

// DocumentInvoiceReferencedDocuments holds the fields of getDocumentInvoiceReferencedDocuments. Numeric and date values keep their XML text.
type DocumentInvoiceReferencedDocuments struct {
	// IssuerAssignedID corresponds to IssuerAssignedID.
	IssuerAssignedID string
	// TypeCode corresponds to TypeCode.
	TypeCode string
	// FormattedIssueDateTime corresponds to FormattedIssueDateTime.
	FormattedIssueDateTime string
}

// GetDocumentInvoiceReferencedDocuments reads getDocumentInvoiceReferencedDocuments in document order.
func (e *Document) GetDocumentInvoiceReferencedDocuments() []DocumentInvoiceReferencedDocuments {
	var out []DocumentInvoiceReferencedDocuments
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/InvoiceReferencedDocument") {
		out = append(out, DocumentInvoiceReferencedDocuments{
			IssuerAssignedID:       x.scalar("IssuerAssignedID"),
			TypeCode:               x.scalar("TypeCode"),
			FormattedIssueDateTime: x.scalar("FormattedIssueDateTime/DateTimeString"),
		})
	}
	return out
}

// DocumentProcuringProject holds the fields of getDocumentProcuringProject. Numeric and date values keep their XML text.
type DocumentProcuringProject struct {
	// Id corresponds to id.
	Id string
	// Name corresponds to name.
	Name string
}

// GetDocumentProcuringProject reads getDocumentProcuringProject in document order.
func (e *Document) GetDocumentProcuringProject() DocumentProcuringProject {
	x := Element{e.root}
	return DocumentProcuringProject{
		Id:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SpecifiedProcuringProject/ID"),
		Name: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/SpecifiedProcuringProject/Name"),
	}
}

// DocumentUltimateCustomerOrderReferencedDocument holds the fields of getDocumentUltimateCustomerOrderReferencedDocument. Numeric and date values keep their XML text.
type DocumentUltimateCustomerOrderReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentUltimateCustomerOrderReferencedDocument reads getDocumentUltimateCustomerOrderReferencedDocument in document order.
func (e *Document) GetDocumentUltimateCustomerOrderReferencedDocument() []DocumentUltimateCustomerOrderReferencedDocument {
	var out []DocumentUltimateCustomerOrderReferencedDocument
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/UltimateCustomerOrderReferencedDocument") {
		out = append(out, DocumentUltimateCustomerOrderReferencedDocument{
			IssuerAssignedId: x.scalar("IssuerAssignedID"),
			IssueDate:        x.scalar("FormattedIssueDateTime/DateTimeString"),
		})
	}
	return out
}

// DocumentUltimateCustomerOrderReferencedDocuments holds the fields of getDocumentUltimateCustomerOrderReferencedDocuments. Numeric and date values keep their XML text.
type DocumentUltimateCustomerOrderReferencedDocuments struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentUltimateCustomerOrderReferencedDocuments reads getDocumentUltimateCustomerOrderReferencedDocuments in document order.
func (e *Document) GetDocumentUltimateCustomerOrderReferencedDocuments() []DocumentUltimateCustomerOrderReferencedDocuments {
	var out []DocumentUltimateCustomerOrderReferencedDocuments
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeAgreement/UltimateCustomerOrderReferencedDocument") {
		out = append(out, DocumentUltimateCustomerOrderReferencedDocuments{
			IssuerAssignedId: x.scalar("IssuerAssignedID"),
			IssueDate:        x.scalar("FormattedIssueDateTime/DateTimeString"),
		})
	}
	return out
}

// DocumentSupplyChainEvent holds the fields of getDocumentSupplyChainEvent. Numeric and date values keep their XML text.
type DocumentSupplyChainEvent struct {
	// Date corresponds to date.
	Date string
}

// GetDocumentSupplyChainEvent reads getDocumentSupplyChainEvent in document order.
func (e *Document) GetDocumentSupplyChainEvent() DocumentSupplyChainEvent {
	x := Element{e.root}
	return DocumentSupplyChainEvent{
		Date: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ActualDeliverySupplyChainEvent/OccurrenceDateTime/DateTimeString"),
	}
}

// DocumentDespatchAdviceReferencedDocument holds the fields of getDocumentDespatchAdviceReferencedDocument. Numeric and date values keep their XML text.
type DocumentDespatchAdviceReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentDespatchAdviceReferencedDocument reads getDocumentDespatchAdviceReferencedDocument in document order.
func (e *Document) GetDocumentDespatchAdviceReferencedDocument() DocumentDespatchAdviceReferencedDocument {
	x := Element{e.root}
	return DocumentDespatchAdviceReferencedDocument{
		IssuerAssignedId: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/DespatchAdviceReferencedDocument/IssuerAssignedID"),
		IssueDate:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/DespatchAdviceReferencedDocument/FormattedIssueDateTime/DateTimeString"),
	}
}

// DocumentReceivingAdviceReferencedDocument holds the fields of getDocumentReceivingAdviceReferencedDocument. Numeric and date values keep their XML text.
type DocumentReceivingAdviceReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentReceivingAdviceReferencedDocument reads getDocumentReceivingAdviceReferencedDocument in document order.
func (e *Document) GetDocumentReceivingAdviceReferencedDocument() DocumentReceivingAdviceReferencedDocument {
	x := Element{e.root}
	return DocumentReceivingAdviceReferencedDocument{
		IssuerAssignedId: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ReceivingAdviceReferencedDocument/IssuerAssignedID"),
		IssueDate:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/ReceivingAdviceReferencedDocument/FormattedIssueDateTime/DateTimeString"),
	}
}

// DocumentDeliveryNoteReferencedDocument holds the fields of getDocumentDeliveryNoteReferencedDocument. Numeric and date values keep their XML text.
type DocumentDeliveryNoteReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentDeliveryNoteReferencedDocument reads getDocumentDeliveryNoteReferencedDocument in document order.
func (e *Document) GetDocumentDeliveryNoteReferencedDocument() DocumentDeliveryNoteReferencedDocument {
	x := Element{e.root}
	return DocumentDeliveryNoteReferencedDocument{
		IssuerAssignedId: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/DeliveryNoteReferencedDocument/IssuerAssignedID"),
		IssueDate:        x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeDelivery/DeliveryNoteReferencedDocument/FormattedIssueDateTime/DateTimeString"),
	}
}

// DocumentPaymentMeans holds the fields of getDocumentPaymentMeans. Numeric and date values keep their XML text.
type DocumentPaymentMeans struct {
	// TypeCode corresponds to typeCode.
	TypeCode string
	// Information corresponds to information.
	Information string
	// CardType corresponds to cardType.
	CardType string
	// CardId corresponds to cardId.
	CardId string
	// CardHolderName corresponds to cardHolderName.
	CardHolderName string
	// BuyerIban corresponds to buyerIban.
	BuyerIban string
	// PayeeIban corresponds to payeeIban.
	PayeeIban string
	// PayeeAccountName corresponds to payeeAccountName.
	PayeeAccountName string
	// PayeePropId corresponds to payeePropId.
	PayeePropId string
	// PayeeBic corresponds to payeeBic.
	PayeeBic string
}

// GetDocumentPaymentMeans reads getDocumentPaymentMeans in document order.
func (e *Document) GetDocumentPaymentMeans() []DocumentPaymentMeans {
	var out []DocumentPaymentMeans
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/SpecifiedTradeSettlementPaymentMeans") {
		out = append(out, DocumentPaymentMeans{
			TypeCode:         x.scalar("TypeCode"),
			Information:      x.scalar("Information"),
			CardType:         x.scalar("ApplicableTradeSettlementFinancialCard/ID/@schemeID"),
			CardId:           x.scalar("ApplicableTradeSettlementFinancialCard/ID"),
			CardHolderName:   x.scalar("ApplicableTradeSettlementFinancialCard/CardholderName"),
			BuyerIban:        x.scalar("PayerPartyDebtorFinancialAccount/IBANID"),
			PayeeIban:        x.scalar("PayeePartyCreditorFinancialAccount/IBANID"),
			PayeeAccountName: x.scalar("PayeePartyCreditorFinancialAccount/AccountName"),
			PayeePropId:      x.scalar("PayeePartyCreditorFinancialAccount/ProprietaryID"),
			PayeeBic:         x.scalar("PayeeSpecifiedCreditorFinancialInstitution/BICID"),
		})
	}
	return out
}

// DocumentTax holds the fields of getDocumentTax. Numeric and date values keep their XML text.
type DocumentTax struct {
	// CategoryCode corresponds to categoryCode.
	CategoryCode string
	// TypeCode corresponds to typeCode.
	TypeCode string
	// BasisAmount corresponds to basisAmount.
	BasisAmount string
	// CalculatedAmount corresponds to calculatedAmount.
	CalculatedAmount string
	// RateApplicablePercent corresponds to rateApplicablePercent.
	RateApplicablePercent string
	// ExemptionReason corresponds to exemptionReason.
	ExemptionReason string
	// ExemptionReasonCode corresponds to exemptionReasonCode.
	ExemptionReasonCode string
	// LineTotalBasisAmount corresponds to lineTotalBasisAmount.
	LineTotalBasisAmount string
	// AllowanceChargeBasisAmount corresponds to allowanceChargeBasisAmount.
	AllowanceChargeBasisAmount string
	// TaxPointDate corresponds to taxPointDate.
	TaxPointDate string
	// DueDateTypeCode corresponds to dueDateTypeCode.
	DueDateTypeCode string
}

// GetDocumentTax reads getDocumentTax in document order.
func (e *Document) GetDocumentTax() []DocumentTax {
	var out []DocumentTax
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/ApplicableTradeTax") {
		out = append(out, DocumentTax{
			CategoryCode:               x.scalar("CategoryCode"),
			TypeCode:                   x.scalar("TypeCode"),
			BasisAmount:                x.scalar("BasisAmount"),
			CalculatedAmount:           x.scalar("CalculatedAmount"),
			RateApplicablePercent:      x.scalar("RateApplicablePercent"),
			ExemptionReason:            x.scalar("ExemptionReason"),
			ExemptionReasonCode:        x.scalar("ExemptionReasonCode"),
			LineTotalBasisAmount:       x.scalar("LineTotalBasisAmount"),
			AllowanceChargeBasisAmount: x.scalar("AllowanceChargeBasisAmount"),
			TaxPointDate:               x.scalar("TaxPointDate/DateString"),
			DueDateTypeCode:            x.scalar("DueDateTypeCode"),
		})
	}
	return out
}

// DocumentBillingPeriod holds the fields of getDocumentBillingPeriod. Numeric and date values keep their XML text.
type DocumentBillingPeriod struct {
	// StartDate corresponds to startDate.
	StartDate string
	// EndDate corresponds to endDate.
	EndDate string
}

// GetDocumentBillingPeriod reads getDocumentBillingPeriod in document order.
func (e *Document) GetDocumentBillingPeriod() DocumentBillingPeriod {
	x := Element{e.root}
	return DocumentBillingPeriod{
		StartDate: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/BillingSpecifiedPeriod/StartDateTime/DateTimeString"),
		EndDate:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/BillingSpecifiedPeriod/EndDateTime/DateTimeString"),
	}
}

// DocumentAllowanceCharges holds the fields of getDocumentAllowanceCharges. Numeric and date values keep their XML text.
type DocumentAllowanceCharges struct {
	// Chargeindicator corresponds to chargeindicator.
	Chargeindicator string
	// Sequencenumeric corresponds to sequencenumeric.
	Sequencenumeric string
	// Calculationpercent corresponds to calculationpercent.
	Calculationpercent string
	// Basisamount corresponds to basisamount.
	Basisamount string
	// Basisquantity corresponds to basisquantity.
	Basisquantity string
	// ActualAmount corresponds to actualAmount.
	ActualAmount string
	// Reasoncode corresponds to reasoncode.
	Reasoncode string
	// Reason corresponds to reason.
	Reason string
	// Taxcalculatedamount corresponds to taxcalculatedamount.
	Taxcalculatedamount string
	// Taxtypecode corresponds to taxtypecode.
	Taxtypecode string
	// Taxexemptionreason corresponds to taxexemptionreason.
	Taxexemptionreason string
	// Taxbasisamount corresponds to taxbasisamount.
	Taxbasisamount string
	// Taxlinetotalbasisamount corresponds to taxlinetotalbasisamount.
	Taxlinetotalbasisamount string
	// Taxallowancechargebasisamount corresponds to taxallowancechargebasisamount.
	Taxallowancechargebasisamount string
	// Taxcategorycode corresponds to taxcategorycode.
	Taxcategorycode string
	// Taxexemptionreasoncode corresponds to taxexemptionreasoncode.
	Taxexemptionreasoncode string
	// Taxduedatetypecode corresponds to taxduedatetypecode.
	Taxduedatetypecode string
	// Taxrateapplicablepercent corresponds to taxrateapplicablepercent.
	Taxrateapplicablepercent string
	// TaxPointDate corresponds to taxPointDate.
	TaxPointDate string
}

// GetDocumentAllowanceCharges reads getDocumentAllowanceCharges in document order.
func (e *Document) GetDocumentAllowanceCharges() []DocumentAllowanceCharges {
	var out []DocumentAllowanceCharges
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/SpecifiedTradeAllowanceCharge") {
		out = append(out, DocumentAllowanceCharges{
			Chargeindicator:               x.scalar("ChargeIndicator/Indicator"),
			Sequencenumeric:               x.scalar("SequenceNumeric"),
			Calculationpercent:            x.scalar("CalculationPercent"),
			Basisamount:                   x.scalar("BasisAmount"),
			Basisquantity:                 x.scalar("BasisQuantity"),
			ActualAmount:                  x.scalar("ActualAmount"),
			Reasoncode:                    x.scalar("ReasonCode"),
			Reason:                        x.scalar("Reason"),
			Taxcalculatedamount:           x.scalar("CategoryTradeTax/CalculatedAmount"),
			Taxtypecode:                   x.scalar("CategoryTradeTax/TypeCode"),
			Taxexemptionreason:            x.scalar("CategoryTradeTax/ExemptionReason"),
			Taxbasisamount:                x.scalar("CategoryTradeTax/BasisAmount"),
			Taxlinetotalbasisamount:       x.scalar("CategoryTradeTax/LineTotalBasisAmount"),
			Taxallowancechargebasisamount: x.scalar("CategoryTradeTax/AllowanceChargeBasisAmount"),
			Taxcategorycode:               x.scalar("CategoryTradeTax/CategoryCode"),
			Taxexemptionreasoncode:        x.scalar("CategoryTradeTax/ExemptionReasonCode"),
			Taxduedatetypecode:            x.scalar("CategoryTradeTax/DueDateTypeCode"),
			Taxrateapplicablepercent:      x.scalar("CategoryTradeTax/RateApplicablePercent"),
			TaxPointDate:                  x.scalar("CategoryTradeTax/TaxPointDate/DateString"),
		})
	}
	return out
}

// DocumentAllowanceCharge holds the fields of getDocumentAllowanceCharge. Numeric and date values keep their XML text.
type DocumentAllowanceCharge struct {
	// ActualAmount corresponds to actualAmount.
	ActualAmount string
	// IsCharge corresponds to isCharge.
	IsCharge string
	// TaxCategoryCode corresponds to taxCategoryCode.
	TaxCategoryCode string
	// TaxTypeCode corresponds to taxTypeCode.
	TaxTypeCode string
	// RateApplicablePercent corresponds to rateApplicablePercent.
	RateApplicablePercent string
	// Sequence corresponds to sequence.
	Sequence string
	// CalculationPercent corresponds to calculationPercent.
	CalculationPercent string
	// BasisAmount corresponds to basisAmount.
	BasisAmount string
	// BasisQuantity corresponds to basisQuantity.
	BasisQuantity string
	// BasisQuantityUnitCode corresponds to basisQuantityUnitCode.
	BasisQuantityUnitCode string
	// ReasonCode corresponds to reasonCode.
	ReasonCode string
	// Reason corresponds to reason.
	Reason string
}

// GetDocumentAllowanceCharge reads getDocumentAllowanceCharge in document order.
func (e *Document) GetDocumentAllowanceCharge() []DocumentAllowanceCharge {
	var out []DocumentAllowanceCharge
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/SpecifiedTradeAllowanceCharge") {
		out = append(out, DocumentAllowanceCharge{
			ActualAmount:          x.scalar("ActualAmount"),
			IsCharge:              x.scalar("ChargeIndicator/Indicator"),
			TaxCategoryCode:       x.scalar("CategoryTradeTax/CategoryCode"),
			TaxTypeCode:           x.scalar("CategoryTradeTax/TypeCode"),
			RateApplicablePercent: x.scalar("CategoryTradeTax/RateApplicablePercent"),
			Sequence:              x.scalar("SequenceNumeric"),
			CalculationPercent:    x.scalar("CalculationPercent"),
			BasisAmount:           x.scalar("BasisAmount"),
			BasisQuantity:         x.scalar("BasisQuantity"),
			BasisQuantityUnitCode: x.scalar("BasisQuantity/@unitCode"),
			ReasonCode:            x.scalar("ReasonCode"),
			Reason:                x.scalar("Reason"),
		})
	}
	return out
}

// DocumentLogisticsServiceCharge holds the fields of getDocumentLogisticsServiceCharge. Numeric and date values keep their XML text.
type DocumentLogisticsServiceCharge struct {
	// Description corresponds to description.
	Description string
	// AppliedAmount corresponds to appliedAmount.
	AppliedAmount string
	// TaxTypeCodes corresponds to taxTypeCodes.
	TaxTypeCodes []string
	// TaxCategoryCodes corresponds to taxCategoryCodes.
	TaxCategoryCodes []string
	// RateApplicablePercents corresponds to rateApplicablePercents.
	RateApplicablePercents []string
}

// GetDocumentLogisticsServiceCharge reads getDocumentLogisticsServiceCharge in document order.
func (e *Document) GetDocumentLogisticsServiceCharge() []DocumentLogisticsServiceCharge {
	var out []DocumentLogisticsServiceCharge
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/SpecifiedLogisticsServiceCharge") {
		out = append(out, DocumentLogisticsServiceCharge{
			Description:            x.scalar("Description"),
			AppliedAmount:          x.scalar("AppliedAmount"),
			TaxTypeCodes:           x.texts("AppliedTradeTax/TypeCode"),
			TaxCategoryCodes:       x.texts("AppliedTradeTax/CategoryCode"),
			RateApplicablePercents: x.texts("AppliedTradeTax/RateApplicablePercent"),
		})
	}
	return out
}

// DocumentPaymentTerms holds the fields of getDocumentPaymentTerms. Numeric and date values keep their XML text.
type DocumentPaymentTerms struct {
	// Description corresponds to description.
	Description string
	// Directdebitmandateid corresponds to directdebitmandateid.
	Directdebitmandateid string
	// Partialpaymentamount corresponds to partialpaymentamount.
	Partialpaymentamount string
	// DueDate corresponds to dueDate.
	DueDate string
}

// GetDocumentPaymentTerms reads getDocumentPaymentTerms in document order.
func (e *Document) GetDocumentPaymentTerms() []DocumentPaymentTerms {
	var out []DocumentPaymentTerms
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/SpecifiedTradePaymentTerms") {
		out = append(out, DocumentPaymentTerms{
			Description:          x.scalar("Description"),
			Directdebitmandateid: x.scalar("DirectDebitMandateID"),
			Partialpaymentamount: x.scalar("PartialPaymentAmount"),
			DueDate:              x.scalar("DueDateDateTime/DateTimeString"),
		})
	}
	return out
}

// DocumentPaymentTerm holds the fields of getDocumentPaymentTerm. Numeric and date values keep their XML text.
type DocumentPaymentTerm struct {
	// Description corresponds to description.
	Description string
	// DueDate corresponds to dueDate.
	DueDate string
	// DirectDebitMandateID corresponds to directDebitMandateID.
	DirectDebitMandateID string
}

// GetDocumentPaymentTerm reads getDocumentPaymentTerm in document order.
func (e *Document) GetDocumentPaymentTerm() []DocumentPaymentTerm {
	var out []DocumentPaymentTerm
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/SpecifiedTradePaymentTerms") {
		out = append(out, DocumentPaymentTerm{
			Description:          x.scalar("Description"),
			DueDate:              x.scalar("DueDateDateTime/DateTimeString"),
			DirectDebitMandateID: x.scalar("DirectDebitMandateID"),
		})
	}
	return out
}

// DiscountTermsFromPaymentTerm holds the fields of getDiscountTermsFromPaymentTerm. Numeric and date values keep their XML text.
type DiscountTermsFromPaymentTerm struct {
	// CalculationPercent corresponds to calculationPercent.
	CalculationPercent string
	// BasisDateTime corresponds to basisDateTime.
	BasisDateTime string
	// BasisPeriodMeasureValue corresponds to basisPeriodMeasureValue.
	BasisPeriodMeasureValue string
	// BasisPeriodMeasureUnitCode corresponds to basisPeriodMeasureUnitCode.
	BasisPeriodMeasureUnitCode string
	// BasisAmount corresponds to basisAmount.
	BasisAmount string
	// ActualDiscountAmount corresponds to actualDiscountAmount.
	ActualDiscountAmount string
}

// GetDiscountTermsFromPaymentTerm reads getDiscountTermsFromPaymentTerm in document order.
func (e *Document) GetDiscountTermsFromPaymentTerm() []DiscountTermsFromPaymentTerm {
	var out []DiscountTermsFromPaymentTerm
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/SpecifiedTradePaymentTerms") {
		out = append(out, DiscountTermsFromPaymentTerm{
			CalculationPercent:         x.scalar("ApplicableTradePaymentDiscountTerms/CalculationPercent"),
			BasisDateTime:              x.scalar("ApplicableTradePaymentDiscountTerms/BasisDateTime/DateTimeString"),
			BasisPeriodMeasureValue:    x.scalar("ApplicableTradePaymentDiscountTerms/BasisPeriodMeasure"),
			BasisPeriodMeasureUnitCode: x.scalar("ApplicableTradePaymentDiscountTerms/BasisPeriodMeasure/@unitCode"),
			BasisAmount:                x.scalar("ApplicableTradePaymentDiscountTerms/BasisAmount"),
			ActualDiscountAmount:       x.scalar("ApplicableTradePaymentDiscountTerms/ActualDiscountAmount"),
		})
	}
	return out
}

// PenaltyTermsFromPaymentTerm holds the fields of getPenaltyTermsFromPaymentTerm. Numeric and date values keep their XML text.
type PenaltyTermsFromPaymentTerm struct {
	// CalculationPercent corresponds to calculationPercent.
	CalculationPercent string
	// BasisDateTime corresponds to basisDateTime.
	BasisDateTime string
	// BasisPeriodMeasureValue corresponds to basisPeriodMeasureValue.
	BasisPeriodMeasureValue string
	// BasisPeriodMeasureUnitCode corresponds to basisPeriodMeasureUnitCode.
	BasisPeriodMeasureUnitCode string
	// BasisAmount corresponds to basisAmount.
	BasisAmount string
	// ActualPenaltyAmount corresponds to actualPenaltyAmount.
	ActualPenaltyAmount string
}

// GetPenaltyTermsFromPaymentTerm reads getPenaltyTermsFromPaymentTerm in document order.
func (e *Document) GetPenaltyTermsFromPaymentTerm() []PenaltyTermsFromPaymentTerm {
	var out []PenaltyTermsFromPaymentTerm
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/SpecifiedTradePaymentTerms") {
		out = append(out, PenaltyTermsFromPaymentTerm{
			CalculationPercent:         x.scalar("ApplicableTradePaymentPenaltyTerms/CalculationPercent"),
			BasisDateTime:              x.scalar("ApplicableTradePaymentPenaltyTerms/BasisDateTime/DateTimeString"),
			BasisPeriodMeasureValue:    x.scalar("ApplicableTradePaymentPenaltyTerms/BasisPeriodMeasure"),
			BasisPeriodMeasureUnitCode: x.scalar("ApplicableTradePaymentPenaltyTerms/BasisPeriodMeasure/@unitCode"),
			BasisAmount:                x.scalar("ApplicableTradePaymentPenaltyTerms/BasisAmount"),
			ActualPenaltyAmount:        x.scalar("ApplicableTradePaymentPenaltyTerms/ActualPenaltyAmount"),
		})
	}
	return out
}

// DocumentReceivableSpecifiedTradeAccountingAccount holds the fields of getDocumentReceivableSpecifiedTradeAccountingAccount. Numeric and date values keep their XML text.
type DocumentReceivableSpecifiedTradeAccountingAccount struct {
	// Id corresponds to id.
	Id string
	// TypeCode corresponds to typeCode.
	TypeCode string
}

// GetDocumentReceivableSpecifiedTradeAccountingAccount reads getDocumentReceivableSpecifiedTradeAccountingAccount in document order.
func (e *Document) GetDocumentReceivableSpecifiedTradeAccountingAccount() []DocumentReceivableSpecifiedTradeAccountingAccount {
	var out []DocumentReceivableSpecifiedTradeAccountingAccount
	for _, x := range (Element{e.root}).all("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/ReceivableSpecifiedTradeAccountingAccount") {
		out = append(out, DocumentReceivableSpecifiedTradeAccountingAccount{
			Id:       x.scalar("ID"),
			TypeCode: x.scalar("TypeCode"),
		})
	}
	return out
}

// DocumentSummation holds the fields of getDocumentSummation. Numeric and date values keep their XML text.
type DocumentSummation struct {
	// GrandTotalAmount corresponds to grandTotalAmount.
	GrandTotalAmount string
	// DuePayableAmount corresponds to duePayableAmount.
	DuePayableAmount string
	// LineTotalAmount corresponds to lineTotalAmount.
	LineTotalAmount string
	// ChargeTotalAmount corresponds to chargeTotalAmount.
	ChargeTotalAmount string
	// AllowanceTotalAmount corresponds to allowanceTotalAmount.
	AllowanceTotalAmount string
	// TaxBasisTotalAmount corresponds to taxBasisTotalAmount.
	TaxBasisTotalAmount string
	// TaxTotalAmount corresponds to taxTotalAmount.
	TaxTotalAmount string
	// RoundingAmount corresponds to roundingAmount.
	RoundingAmount string
	// TotalPrepaidAmount corresponds to totalPrepaidAmount.
	TotalPrepaidAmount string
}

// GetDocumentSummation reads getDocumentSummation in document order.
func (e *Document) GetDocumentSummation() DocumentSummation {
	x := Element{e.root}
	return DocumentSummation{
		GrandTotalAmount:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/SpecifiedTradeSettlementHeaderMonetarySummation/GrandTotalAmount"),
		DuePayableAmount:     x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/SpecifiedTradeSettlementHeaderMonetarySummation/DuePayableAmount"),
		LineTotalAmount:      x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/SpecifiedTradeSettlementHeaderMonetarySummation/LineTotalAmount"),
		ChargeTotalAmount:    x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/SpecifiedTradeSettlementHeaderMonetarySummation/ChargeTotalAmount"),
		AllowanceTotalAmount: x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/SpecifiedTradeSettlementHeaderMonetarySummation/AllowanceTotalAmount"),
		TaxBasisTotalAmount:  x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/SpecifiedTradeSettlementHeaderMonetarySummation/TaxBasisTotalAmount"),
		TaxTotalAmount:       x.scalar("taxTotal"),
		RoundingAmount:       x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/SpecifiedTradeSettlementHeaderMonetarySummation/RoundingAmount"),
		TotalPrepaidAmount:   x.scalar("SupplyChainTradeTransaction/ApplicableHeaderTradeSettlement/SpecifiedTradeSettlementHeaderMonetarySummation/TotalPrepaidAmount"),
	}
}

// DocumentPositionGenerals holds the fields of getDocumentPositionGenerals. Numeric and date values keep their XML text.
type DocumentPositionGenerals struct {
	// LineId corresponds to lineId.
	LineId string
	// LineStatusCode corresponds to lineStatusCode.
	LineStatusCode string
	// LineStatusReasonCode corresponds to lineStatusReasonCode.
	LineStatusReasonCode string
}

// GetDocumentPositionGenerals reads getDocumentPositionGenerals in document order.
func (e Element) GetDocumentPositionGenerals() DocumentPositionGenerals {
	x := e
	return DocumentPositionGenerals{
		LineId:               x.scalar("AssociatedDocumentLineDocument/LineID"),
		LineStatusCode:       x.scalar("AssociatedDocumentLineDocument/LineStatusCode"),
		LineStatusReasonCode: x.scalar("AssociatedDocumentLineDocument/LineStatusReasonCode"),
	}
}

// DocumentPositionNote holds the fields of getDocumentPositionNote. Numeric and date values keep their XML text.
type DocumentPositionNote struct {
	// Content corresponds to content.
	Content string
	// ContentCode corresponds to contentCode.
	ContentCode string
	// SubjectCode corresponds to subjectCode.
	SubjectCode string
}

// GetDocumentPositionNote reads getDocumentPositionNote in document order.
func (e Element) GetDocumentPositionNote() []DocumentPositionNote {
	var out []DocumentPositionNote
	for _, x := range (e).all("AssociatedDocumentLineDocument/IncludedNote") {
		out = append(out, DocumentPositionNote{
			Content:     x.scalar("Content"),
			ContentCode: x.scalar("ContentCode"),
			SubjectCode: x.scalar("SubjectCode"),
		})
	}
	return out
}

// DocumentPositionProductDetails holds the fields of getDocumentPositionProductDetails. Numeric and date values keep their XML text.
type DocumentPositionProductDetails struct {
	// Name corresponds to name.
	Name string
	// Description corresponds to description.
	Description string
	// SellerAssignedID corresponds to sellerAssignedID.
	SellerAssignedID string
	// BuyerAssignedID corresponds to buyerAssignedID.
	BuyerAssignedID string
	// GlobalIDType corresponds to globalIDType.
	GlobalIDType string
	// GlobalID corresponds to globalID.
	GlobalID string
}

// GetDocumentPositionProductDetails reads getDocumentPositionProductDetails in document order.
func (e Element) GetDocumentPositionProductDetails() DocumentPositionProductDetails {
	x := e
	return DocumentPositionProductDetails{
		Name:             x.scalar("SpecifiedTradeProduct/Name"),
		Description:      x.scalar("SpecifiedTradeProduct/Description"),
		SellerAssignedID: x.scalar("SpecifiedTradeProduct/SellerAssignedID"),
		BuyerAssignedID:  x.scalar("SpecifiedTradeProduct/BuyerAssignedID"),
		GlobalIDType:     x.scalar("SpecifiedTradeProduct/GlobalID/@schemeID"),
		GlobalID:         x.scalar("SpecifiedTradeProduct/GlobalID"),
	}
}

// DocumentPositionProductDetailsExt holds the fields of getDocumentPositionProductDetailsExt. Numeric and date values keep their XML text.
type DocumentPositionProductDetailsExt struct {
	// Name corresponds to name.
	Name string
	// Description corresponds to description.
	Description string
	// SellerAssignedID corresponds to sellerAssignedID.
	SellerAssignedID string
	// BuyerAssignedID corresponds to buyerAssignedID.
	BuyerAssignedID string
	// GlobalIDType corresponds to globalIDType.
	GlobalIDType string
	// GlobalID corresponds to globalID.
	GlobalID string
	// IndustryAssignedID corresponds to industryAssignedID.
	IndustryAssignedID string
	// ModelID corresponds to modelID.
	ModelID string
	// BatchID corresponds to batchID.
	BatchID string
	// BrandName corresponds to brandName.
	BrandName string
	// ModelName corresponds to modelName.
	ModelName string
}

// GetDocumentPositionProductDetailsExt reads getDocumentPositionProductDetailsExt in document order.
func (e Element) GetDocumentPositionProductDetailsExt() DocumentPositionProductDetailsExt {
	x := e
	return DocumentPositionProductDetailsExt{
		Name:               x.scalar("SpecifiedTradeProduct/Name"),
		Description:        x.scalar("SpecifiedTradeProduct/Description"),
		SellerAssignedID:   x.scalar("SpecifiedTradeProduct/SellerAssignedID"),
		BuyerAssignedID:    x.scalar("SpecifiedTradeProduct/BuyerAssignedID"),
		GlobalIDType:       x.scalar("SpecifiedTradeProduct/GlobalID/@schemeID"),
		GlobalID:           x.scalar("SpecifiedTradeProduct/GlobalID"),
		IndustryAssignedID: x.scalar("SpecifiedTradeProduct/IndustryAssignedID"),
		ModelID:            x.scalar("SpecifiedTradeProduct/ModelID"),
		BatchID:            x.scalar("SpecifiedTradeProduct/BatchID"),
		BrandName:          x.scalar("SpecifiedTradeProduct/BrandName"),
		ModelName:          x.scalar("SpecifiedTradeProduct/ModelName"),
	}
}

// DocumentPositionProductCharacteristic holds the fields of getDocumentPositionProductCharacteristic. Numeric and date values keep their XML text.
type DocumentPositionProductCharacteristic struct {
	// Description corresponds to description.
	Description string
	// Value corresponds to value.
	Value string
	// TypeCode corresponds to typeCode.
	TypeCode string
	// ValueMeasure corresponds to valueMeasure.
	ValueMeasure string
	// ValueMeasureUnitCode corresponds to valueMeasureUnitCode.
	ValueMeasureUnitCode string
}

// GetDocumentPositionProductCharacteristic reads getDocumentPositionProductCharacteristic in document order.
func (e Element) GetDocumentPositionProductCharacteristic() []DocumentPositionProductCharacteristic {
	var out []DocumentPositionProductCharacteristic
	for _, x := range (e).all("SpecifiedTradeProduct/ApplicableProductCharacteristic") {
		out = append(out, DocumentPositionProductCharacteristic{
			Description:          x.scalar("Description"),
			Value:                x.scalar("Value"),
			TypeCode:             x.scalar("TypeCode"),
			ValueMeasure:         x.scalar("ValueMeasure"),
			ValueMeasureUnitCode: x.scalar("ValueMeasure/@unitCode"),
		})
	}
	return out
}

// DocumentPositionProductClassification holds the fields of getDocumentPositionProductClassification. Numeric and date values keep their XML text.
type DocumentPositionProductClassification struct {
	// ClassCode corresponds to classCode.
	ClassCode string
	// ClassName corresponds to className.
	ClassName string
	// ListID corresponds to listID.
	ListID string
	// ListVersionID corresponds to listVersionID.
	ListVersionID string
}

// GetDocumentPositionProductClassification reads getDocumentPositionProductClassification in document order.
func (e Element) GetDocumentPositionProductClassification() []DocumentPositionProductClassification {
	var out []DocumentPositionProductClassification
	for _, x := range (e).all("SpecifiedTradeProduct/DesignatedProductClassification") {
		out = append(out, DocumentPositionProductClassification{
			ClassCode:     x.scalar("ClassCode"),
			ClassName:     x.scalar("ClassName"),
			ListID:        x.scalar("ClassCode/@listID"),
			ListVersionID: x.scalar("ClassCode/@listVersionID"),
		})
	}
	return out
}

// DocumentPositionReferencedProduct holds the fields of getDocumentPositionReferencedProduct. Numeric and date values keep their XML text.
type DocumentPositionReferencedProduct struct {
	// Name corresponds to name.
	Name string
	// Description corresponds to description.
	Description string
	// SellerAssignedID corresponds to sellerAssignedID.
	SellerAssignedID string
	// BuyerAssignedID corresponds to buyerAssignedID.
	BuyerAssignedID string
	// GlobalID corresponds to globalID.
	GlobalID []string
	// UnitQuantity corresponds to unitQuantity.
	UnitQuantity string
	// UnitCode corresponds to unitCode.
	UnitCode string
	// IndustryAssignedID corresponds to industryAssignedID.
	IndustryAssignedID string
	// GlobalIDType corresponds to globalIDType.
	GlobalIDType []string
}

// GetDocumentPositionReferencedProduct reads getDocumentPositionReferencedProduct in document order.
func (e Element) GetDocumentPositionReferencedProduct() []DocumentPositionReferencedProduct {
	var out []DocumentPositionReferencedProduct
	for _, x := range (e).all("SpecifiedTradeProduct/IncludedReferencedProduct") {
		out = append(out, DocumentPositionReferencedProduct{
			Name:               x.scalar("Name"),
			Description:        x.scalar("Description"),
			SellerAssignedID:   x.scalar("SellerAssignedID"),
			BuyerAssignedID:    x.scalar("BuyerAssignedID"),
			GlobalID:           x.texts("GlobalID"),
			UnitQuantity:       x.scalar("UnitQuantity"),
			UnitCode:           x.scalar("UnitQuantity/@unitCode"),
			IndustryAssignedID: x.scalar("IndustryAssignedID"),
			GlobalIDType:       x.texts("GlobalID/@schemeID"),
		})
	}
	return out
}

// DocumentPositionProductOriginTradeCountry holds the fields of getDocumentPositionProductOriginTradeCountry. Numeric and date values keep their XML text.
type DocumentPositionProductOriginTradeCountry struct {
	// Country corresponds to country.
	Country string
}

// GetDocumentPositionProductOriginTradeCountry reads getDocumentPositionProductOriginTradeCountry in document order.
func (e Element) GetDocumentPositionProductOriginTradeCountry() DocumentPositionProductOriginTradeCountry {
	x := e
	return DocumentPositionProductOriginTradeCountry{
		Country: x.scalar("SpecifiedTradeProduct/OriginTradeCountry/ID"),
	}
}

// DocumentPositionSellerOrderReferencedDocument holds the fields of getDocumentPositionSellerOrderReferencedDocument. Numeric and date values keep their XML text.
type DocumentPositionSellerOrderReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// LineId corresponds to lineId.
	LineId string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentPositionSellerOrderReferencedDocument reads getDocumentPositionSellerOrderReferencedDocument in document order.
func (e Element) GetDocumentPositionSellerOrderReferencedDocument() DocumentPositionSellerOrderReferencedDocument {
	x := e
	return DocumentPositionSellerOrderReferencedDocument{
		IssuerAssignedId: x.scalar("SpecifiedLineTradeAgreement/SellerOrderReferencedDocument/IssuerAssignedID"),
		LineId:           x.scalar("SpecifiedLineTradeAgreement/SellerOrderReferencedDocument/LineID"),
		IssueDate:        x.scalar("SpecifiedLineTradeAgreement/SellerOrderReferencedDocument/FormattedIssueDateTime/DateTimeString"),
	}
}

// DocumentPositionBuyerOrderReferencedDocument holds the fields of getDocumentPositionBuyerOrderReferencedDocument. Numeric and date values keep their XML text.
type DocumentPositionBuyerOrderReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// LineId corresponds to lineId.
	LineId string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentPositionBuyerOrderReferencedDocument reads getDocumentPositionBuyerOrderReferencedDocument in document order.
func (e Element) GetDocumentPositionBuyerOrderReferencedDocument() DocumentPositionBuyerOrderReferencedDocument {
	x := e
	return DocumentPositionBuyerOrderReferencedDocument{
		IssuerAssignedId: x.scalar("SpecifiedLineTradeAgreement/BuyerOrderReferencedDocument/IssuerAssignedID"),
		LineId:           x.scalar("SpecifiedLineTradeAgreement/BuyerOrderReferencedDocument/LineID"),
		IssueDate:        x.scalar("SpecifiedLineTradeAgreement/BuyerOrderReferencedDocument/FormattedIssueDateTime/DateTimeString"),
	}
}

// DocumentPositionQuotationReferencedDocument holds the fields of getDocumentPositionQuotationReferencedDocument. Numeric and date values keep their XML text.
type DocumentPositionQuotationReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// LineId corresponds to lineId.
	LineId string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentPositionQuotationReferencedDocument reads getDocumentPositionQuotationReferencedDocument in document order.
func (e Element) GetDocumentPositionQuotationReferencedDocument() DocumentPositionQuotationReferencedDocument {
	x := e
	return DocumentPositionQuotationReferencedDocument{
		IssuerAssignedId: x.scalar("SpecifiedLineTradeAgreement/QuotationReferencedDocument/IssuerAssignedID"),
		LineId:           x.scalar("SpecifiedLineTradeAgreement/QuotationReferencedDocument/LineID"),
		IssueDate:        x.scalar("SpecifiedLineTradeAgreement/QuotationReferencedDocument/FormattedIssueDateTime/DateTimeString"),
	}
}

// DocumentPositionContractReferencedDocument holds the fields of getDocumentPositionContractReferencedDocument. Numeric and date values keep their XML text.
type DocumentPositionContractReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// LineId corresponds to lineId.
	LineId string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentPositionContractReferencedDocument reads getDocumentPositionContractReferencedDocument in document order.
func (e Element) GetDocumentPositionContractReferencedDocument() DocumentPositionContractReferencedDocument {
	x := e
	return DocumentPositionContractReferencedDocument{
		IssuerAssignedId: x.scalar("SpecifiedLineTradeAgreement/ContractReferencedDocument/IssuerAssignedID"),
		LineId:           x.scalar("SpecifiedLineTradeAgreement/ContractReferencedDocument/LineID"),
		IssueDate:        x.scalar("SpecifiedLineTradeAgreement/ContractReferencedDocument/FormattedIssueDateTime/DateTimeString"),
	}
}

// DocumentPositionAdditionalReferencedDocument holds the fields of getDocumentPositionAdditionalReferencedDocument. Numeric and date values keep their XML text.
type DocumentPositionAdditionalReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// TypeCode corresponds to typeCode.
	TypeCode string
	// UriId corresponds to uriId.
	UriId string
	// LineId corresponds to lineId.
	LineId string
	// Name corresponds to name.
	Name []string
	// RefTypeCode corresponds to refTypeCode.
	RefTypeCode string
	// IssueDate corresponds to issueDate.
	IssueDate string
	// BinaryDataFilename corresponds to binaryDataFilename.
	BinaryDataFilename string
}

// GetDocumentPositionAdditionalReferencedDocument reads getDocumentPositionAdditionalReferencedDocument in document order.
func (e Element) GetDocumentPositionAdditionalReferencedDocument() []DocumentPositionAdditionalReferencedDocument {
	var out []DocumentPositionAdditionalReferencedDocument
	for _, x := range (e).all("SpecifiedLineTradeAgreement/AdditionalReferencedDocument") {
		out = append(out, DocumentPositionAdditionalReferencedDocument{
			IssuerAssignedId:   x.scalar("IssuerAssignedID"),
			TypeCode:           x.scalar("TypeCode"),
			UriId:              x.scalar("URIID"),
			LineId:             x.scalar("LineID"),
			Name:               x.texts("Name"),
			RefTypeCode:        x.scalar("ReferenceTypeCode"),
			IssueDate:          x.scalar("FormattedIssueDateTime/DateTimeString"),
			BinaryDataFilename: x.scalar("AttachmentBinaryObject/@filename"),
		})
	}
	return out
}

// DocumentPositionUltimateCustomerOrderReferencedDocument holds the fields of getDocumentPositionUltimateCustomerOrderReferencedDocument. Numeric and date values keep their XML text.
type DocumentPositionUltimateCustomerOrderReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// LineId corresponds to lineId.
	LineId string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentPositionUltimateCustomerOrderReferencedDocument reads getDocumentPositionUltimateCustomerOrderReferencedDocument in document order.
func (e Element) GetDocumentPositionUltimateCustomerOrderReferencedDocument() []DocumentPositionUltimateCustomerOrderReferencedDocument {
	var out []DocumentPositionUltimateCustomerOrderReferencedDocument
	for _, x := range (e).all("SpecifiedLineTradeAgreement/UltimateCustomerOrderReferencedDocument") {
		out = append(out, DocumentPositionUltimateCustomerOrderReferencedDocument{
			IssuerAssignedId: x.scalar("IssuerAssignedID"),
			LineId:           x.scalar("LineID"),
			IssueDate:        x.scalar("FormattedIssueDateTime/DateTimeString"),
		})
	}
	return out
}

// DocumentPositionGrossPrice holds the fields of getDocumentPositionGrossPrice. Numeric and date values keep their XML text.
type DocumentPositionGrossPrice struct {
	// Amount corresponds to amount.
	Amount string
	// BasisQuantity corresponds to basisQuantity.
	BasisQuantity string
	// BasisQuantityUnitCode corresponds to basisQuantityUnitCode.
	BasisQuantityUnitCode string
}

// GetDocumentPositionGrossPrice reads getDocumentPositionGrossPrice in document order.
func (e Element) GetDocumentPositionGrossPrice() DocumentPositionGrossPrice {
	x := e
	return DocumentPositionGrossPrice{
		Amount:                x.scalar("SpecifiedLineTradeAgreement/GrossPriceProductTradePrice/ChargeAmount"),
		BasisQuantity:         x.scalar("SpecifiedLineTradeAgreement/GrossPriceProductTradePrice/BasisQuantity"),
		BasisQuantityUnitCode: x.scalar("SpecifiedLineTradeAgreement/GrossPriceProductTradePrice/BasisQuantity/@unitCode"),
	}
}

// DocumentPositionGrossPriceAllowanceCharge holds the fields of getDocumentPositionGrossPriceAllowanceCharge. Numeric and date values keep their XML text.
type DocumentPositionGrossPriceAllowanceCharge struct {
	// ActualAmount corresponds to actualAmount.
	ActualAmount string
	// IsCharge corresponds to isCharge.
	IsCharge string
	// CalculationPercent corresponds to calculationPercent.
	CalculationPercent string
	// BasisAmount corresponds to basisAmount.
	BasisAmount string
	// Reason corresponds to reason.
	Reason string
	// TaxTypeCode corresponds to taxTypeCode.
	TaxTypeCode string
	// TaxCategoryCode corresponds to taxCategoryCode.
	TaxCategoryCode string
	// RateApplicablePercent corresponds to rateApplicablePercent.
	RateApplicablePercent string
	// Sequence corresponds to sequence.
	Sequence string
	// BasisQuantity corresponds to basisQuantity.
	BasisQuantity string
	// BasisQuantityUnitCode corresponds to basisQuantityUnitCode.
	BasisQuantityUnitCode string
	// ReasonCode corresponds to reasonCode.
	ReasonCode string
}

// GetDocumentPositionGrossPriceAllowanceCharge reads getDocumentPositionGrossPriceAllowanceCharge in document order.
func (e Element) GetDocumentPositionGrossPriceAllowanceCharge() []DocumentPositionGrossPriceAllowanceCharge {
	var out []DocumentPositionGrossPriceAllowanceCharge
	for _, x := range (e).all("SpecifiedLineTradeAgreement/GrossPriceProductTradePrice/AppliedTradeAllowanceCharge") {
		out = append(out, DocumentPositionGrossPriceAllowanceCharge{
			ActualAmount:          x.scalar("ActualAmount"),
			IsCharge:              x.scalar("ChargeIndicator/Indicator"),
			CalculationPercent:    x.scalar("CalculationPercent"),
			BasisAmount:           x.scalar("BasisAmount"),
			Reason:                x.scalar("Reason"),
			TaxTypeCode:           x.scalar("CategoryTradeTax/TypeCode"),
			TaxCategoryCode:       x.scalar("CategoryTradeTax/CategoryCode"),
			RateApplicablePercent: x.scalar("CategoryTradeTax/RateApplicablePercent"),
			Sequence:              x.scalar("SequenceNumeric"),
			BasisQuantity:         x.scalar("BasisQuantity"),
			BasisQuantityUnitCode: x.scalar("BasisQuantity/@unitCode"),
			ReasonCode:            x.scalar("ReasonCode"),
		})
	}
	return out
}

// DocumentPositionNetPrice holds the fields of getDocumentPositionNetPrice. Numeric and date values keep their XML text.
type DocumentPositionNetPrice struct {
	// Amount corresponds to amount.
	Amount string
	// BasisQuantity corresponds to basisQuantity.
	BasisQuantity string
	// BasisQuantityUnitCode corresponds to basisQuantityUnitCode.
	BasisQuantityUnitCode string
}

// GetDocumentPositionNetPrice reads getDocumentPositionNetPrice in document order.
func (e Element) GetDocumentPositionNetPrice() DocumentPositionNetPrice {
	x := e
	return DocumentPositionNetPrice{
		Amount:                x.scalar("SpecifiedLineTradeAgreement/NetPriceProductTradePrice/ChargeAmount"),
		BasisQuantity:         x.scalar("SpecifiedLineTradeAgreement/NetPriceProductTradePrice/BasisQuantity"),
		BasisQuantityUnitCode: x.scalar("SpecifiedLineTradeAgreement/NetPriceProductTradePrice/BasisQuantity/@unitCode"),
	}
}

// DocumentPositionNetPriceTax holds the fields of getDocumentPositionNetPriceTax. Numeric and date values keep their XML text.
type DocumentPositionNetPriceTax struct {
	// CategoryCode corresponds to categoryCode.
	CategoryCode string
	// TypeCode corresponds to typeCode.
	TypeCode string
	// RateApplicablePercent corresponds to rateApplicablePercent.
	RateApplicablePercent string
	// CalculatedAmount corresponds to calculatedAmount.
	CalculatedAmount string
	// ExemptionReason corresponds to exemptionReason.
	ExemptionReason string
	// ExemptionReasonCode corresponds to exemptionReasonCode.
	ExemptionReasonCode string
}

// GetDocumentPositionNetPriceTax reads getDocumentPositionNetPriceTax in document order.
func (e Element) GetDocumentPositionNetPriceTax() DocumentPositionNetPriceTax {
	x := e
	return DocumentPositionNetPriceTax{
		CategoryCode:          x.scalar("SpecifiedLineTradeAgreement/NetPriceProductTradePrice/IncludedTradeTax/CategoryCode"),
		TypeCode:              x.scalar("SpecifiedLineTradeAgreement/NetPriceProductTradePrice/IncludedTradeTax/TypeCode"),
		RateApplicablePercent: x.scalar("SpecifiedLineTradeAgreement/NetPriceProductTradePrice/IncludedTradeTax/RateApplicablePercent"),
		CalculatedAmount:      x.scalar("SpecifiedLineTradeAgreement/NetPriceProductTradePrice/IncludedTradeTax/CalculatedAmount"),
		ExemptionReason:       x.scalar("SpecifiedLineTradeAgreement/NetPriceProductTradePrice/IncludedTradeTax/ExemptionReason"),
		ExemptionReasonCode:   x.scalar("SpecifiedLineTradeAgreement/NetPriceProductTradePrice/IncludedTradeTax/ExemptionReasonCode"),
	}
}

// DocumentPositionQuantity holds the fields of getDocumentPositionQuantity. Numeric and date values keep their XML text.
type DocumentPositionQuantity struct {
	// BilledQuantity corresponds to billedQuantity.
	BilledQuantity string
	// BilledQuantityUnitCode corresponds to billedQuantityUnitCode.
	BilledQuantityUnitCode string
	// ChargeFreeQuantity corresponds to chargeFreeQuantity.
	ChargeFreeQuantity string
	// ChargeFreeQuantityUnitCpde corresponds to chargeFreeQuantityUnitCpde.
	ChargeFreeQuantityUnitCpde string
	// PackageQuantity corresponds to packageQuantity.
	PackageQuantity string
	// PackageQuantityUnitCode corresponds to packageQuantityUnitCode.
	PackageQuantityUnitCode string
}

// GetDocumentPositionQuantity reads getDocumentPositionQuantity in document order.
func (e Element) GetDocumentPositionQuantity() DocumentPositionQuantity {
	x := e
	return DocumentPositionQuantity{
		BilledQuantity:             x.scalar("SpecifiedLineTradeDelivery/BilledQuantity"),
		BilledQuantityUnitCode:     x.scalar("SpecifiedLineTradeDelivery/BilledQuantity/@unitCode"),
		ChargeFreeQuantity:         x.scalar("SpecifiedLineTradeDelivery/ChargeFreeQuantity"),
		ChargeFreeQuantityUnitCpde: x.scalar("SpecifiedLineTradeDelivery/ChargeFreeQuantity/@unitCode"),
		PackageQuantity:            x.scalar("SpecifiedLineTradeDelivery/PackageQuantity"),
		PackageQuantityUnitCode:    x.scalar("SpecifiedLineTradeDelivery/PackageQuantity/@unitCode"),
	}
}

// DocumentPositionSupplyChainEvent holds the fields of getDocumentPositionSupplyChainEvent. Numeric and date values keep their XML text.
type DocumentPositionSupplyChainEvent struct {
	// Date corresponds to date.
	Date string
}

// GetDocumentPositionSupplyChainEvent reads getDocumentPositionSupplyChainEvent in document order.
func (e Element) GetDocumentPositionSupplyChainEvent() DocumentPositionSupplyChainEvent {
	x := e
	return DocumentPositionSupplyChainEvent{
		Date: x.scalar("SpecifiedLineTradeDelivery/ActualDeliverySupplyChainEvent/OccurrenceDateTime/DateTimeString"),
	}
}

// DocumentPositionDespatchAdviceReferencedDocument holds the fields of getDocumentPositionDespatchAdviceReferencedDocument. Numeric and date values keep their XML text.
type DocumentPositionDespatchAdviceReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// LineId corresponds to lineId.
	LineId string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentPositionDespatchAdviceReferencedDocument reads getDocumentPositionDespatchAdviceReferencedDocument in document order.
func (e Element) GetDocumentPositionDespatchAdviceReferencedDocument() DocumentPositionDespatchAdviceReferencedDocument {
	x := e
	return DocumentPositionDespatchAdviceReferencedDocument{
		IssuerAssignedId: x.scalar("SpecifiedLineTradeDelivery/DespatchAdviceReferencedDocument/IssuerAssignedID"),
		LineId:           x.scalar("SpecifiedLineTradeDelivery/DespatchAdviceReferencedDocument/LineID"),
		IssueDate:        x.scalar("SpecifiedLineTradeDelivery/DespatchAdviceReferencedDocument/FormattedIssueDateTime/DateTimeString"),
	}
}

// DocumentPositionReceivingAdviceReferencedDocument holds the fields of getDocumentPositionReceivingAdviceReferencedDocument. Numeric and date values keep their XML text.
type DocumentPositionReceivingAdviceReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// LineId corresponds to lineId.
	LineId string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentPositionReceivingAdviceReferencedDocument reads getDocumentPositionReceivingAdviceReferencedDocument in document order.
func (e Element) GetDocumentPositionReceivingAdviceReferencedDocument() DocumentPositionReceivingAdviceReferencedDocument {
	x := e
	return DocumentPositionReceivingAdviceReferencedDocument{
		IssuerAssignedId: x.scalar("SpecifiedLineTradeDelivery/ReceivingAdviceReferencedDocument/IssuerAssignedID"),
		LineId:           x.scalar("SpecifiedLineTradeDelivery/ReceivingAdviceReferencedDocument/LineID"),
		IssueDate:        x.scalar("SpecifiedLineTradeDelivery/ReceivingAdviceReferencedDocument/FormattedIssueDateTime/DateTimeString"),
	}
}

// DocumentPositionDeliveryNoteReferencedDocument holds the fields of getDocumentPositionDeliveryNoteReferencedDocument. Numeric and date values keep their XML text.
type DocumentPositionDeliveryNoteReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// LineId corresponds to lineId.
	LineId string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentPositionDeliveryNoteReferencedDocument reads getDocumentPositionDeliveryNoteReferencedDocument in document order.
func (e Element) GetDocumentPositionDeliveryNoteReferencedDocument() DocumentPositionDeliveryNoteReferencedDocument {
	x := e
	return DocumentPositionDeliveryNoteReferencedDocument{
		IssuerAssignedId: x.scalar("SpecifiedLineTradeDelivery/DeliveryNoteReferencedDocument/IssuerAssignedID"),
		LineId:           x.scalar("SpecifiedLineTradeDelivery/DeliveryNoteReferencedDocument/LineID"),
		IssueDate:        x.scalar("SpecifiedLineTradeDelivery/DeliveryNoteReferencedDocument/FormattedIssueDateTime/DateTimeString"),
	}
}

// DocumentPositionTax holds the fields of getDocumentPositionTax. Numeric and date values keep their XML text.
type DocumentPositionTax struct {
	// CategoryCode corresponds to categoryCode.
	CategoryCode string
	// TypeCode corresponds to typeCode.
	TypeCode string
	// RateApplicablePercent corresponds to rateApplicablePercent.
	RateApplicablePercent string
	// CalculatedAmount corresponds to calculatedAmount.
	CalculatedAmount string
	// ExemptionReason corresponds to exemptionReason.
	ExemptionReason string
	// ExemptionReasonCode corresponds to exemptionReasonCode.
	ExemptionReasonCode string
}

// GetDocumentPositionTax reads getDocumentPositionTax in document order.
func (e Element) GetDocumentPositionTax() []DocumentPositionTax {
	var out []DocumentPositionTax
	for _, x := range (e).all("SpecifiedLineTradeSettlement/ApplicableTradeTax") {
		out = append(out, DocumentPositionTax{
			CategoryCode:          x.scalar("CategoryCode"),
			TypeCode:              x.scalar("TypeCode"),
			RateApplicablePercent: x.scalar("RateApplicablePercent"),
			CalculatedAmount:      x.scalar("CalculatedAmount"),
			ExemptionReason:       x.scalar("ExemptionReason"),
			ExemptionReasonCode:   x.scalar("ExemptionReasonCode"),
		})
	}
	return out
}

// DocumentPositionBillingPeriod holds the fields of getDocumentPositionBillingPeriod. Numeric and date values keep their XML text.
type DocumentPositionBillingPeriod struct {
	// StartDate corresponds to startDate.
	StartDate string
	// EndDate corresponds to endDate.
	EndDate string
}

// GetDocumentPositionBillingPeriod reads getDocumentPositionBillingPeriod in document order.
func (e Element) GetDocumentPositionBillingPeriod() DocumentPositionBillingPeriod {
	x := e
	return DocumentPositionBillingPeriod{
		StartDate: x.scalar("SpecifiedLineTradeSettlement/BillingSpecifiedPeriod/StartDateTime/DateTimeString"),
		EndDate:   x.scalar("SpecifiedLineTradeSettlement/BillingSpecifiedPeriod/EndDateTime/DateTimeString"),
	}
}

// DocumentPositionAllowanceCharge holds the fields of getDocumentPositionAllowanceCharge. Numeric and date values keep their XML text.
type DocumentPositionAllowanceCharge struct {
	// ActualAmount corresponds to actualAmount.
	ActualAmount string
	// IsCharge corresponds to isCharge.
	IsCharge string
	// CalculationPercent corresponds to calculationPercent.
	CalculationPercent string
	// BasisAmount corresponds to basisAmount.
	BasisAmount string
	// Reason corresponds to reason.
	Reason string
	// TaxTypeCode corresponds to taxTypeCode.
	TaxTypeCode string
	// TaxCategoryCode corresponds to taxCategoryCode.
	TaxCategoryCode string
	// RateApplicablePercent corresponds to rateApplicablePercent.
	RateApplicablePercent string
	// Sequence corresponds to sequence.
	Sequence string
	// BasisQuantity corresponds to basisQuantity.
	BasisQuantity string
	// BasisQuantityUnitCode corresponds to basisQuantityUnitCode.
	BasisQuantityUnitCode string
	// ReasonCode corresponds to reasonCode.
	ReasonCode string
}

// GetDocumentPositionAllowanceCharge reads getDocumentPositionAllowanceCharge in document order.
func (e Element) GetDocumentPositionAllowanceCharge() []DocumentPositionAllowanceCharge {
	var out []DocumentPositionAllowanceCharge
	for _, x := range (e).all("SpecifiedLineTradeSettlement/SpecifiedTradeAllowanceCharge") {
		out = append(out, DocumentPositionAllowanceCharge{
			ActualAmount:          x.scalar("ActualAmount"),
			IsCharge:              x.scalar("ChargeIndicator/Indicator"),
			CalculationPercent:    x.scalar("CalculationPercent"),
			BasisAmount:           x.scalar("BasisAmount"),
			Reason:                x.scalar("Reason"),
			TaxTypeCode:           x.scalar("CategoryTradeTax/TypeCode"),
			TaxCategoryCode:       x.scalar("CategoryTradeTax/CategoryCode"),
			RateApplicablePercent: x.scalar("CategoryTradeTax/RateApplicablePercent"),
			Sequence:              x.scalar("SequenceNumeric"),
			BasisQuantity:         x.scalar("BasisQuantity"),
			BasisQuantityUnitCode: x.scalar("BasisQuantity/@unitCode"),
			ReasonCode:            x.scalar("ReasonCode"),
		})
	}
	return out
}

// DocumentPositionAllowanceCharge2 holds the fields of getDocumentPositionAllowanceCharge2. Numeric and date values keep their XML text.
type DocumentPositionAllowanceCharge2 struct {
	// ActualAmount corresponds to actualAmount.
	ActualAmount string
	// IsCharge corresponds to isCharge.
	IsCharge string
	// CalculationPercent corresponds to calculationPercent.
	CalculationPercent string
	// BasisAmount corresponds to basisAmount.
	BasisAmount string
	// ReasonCode corresponds to reasonCode.
	ReasonCode string
	// Reason corresponds to reason.
	Reason string
}

// GetDocumentPositionAllowanceCharge2 reads getDocumentPositionAllowanceCharge2 in document order.
func (e Element) GetDocumentPositionAllowanceCharge2() []DocumentPositionAllowanceCharge2 {
	var out []DocumentPositionAllowanceCharge2
	for _, x := range (e).all("SpecifiedLineTradeSettlement/SpecifiedTradeAllowanceCharge") {
		out = append(out, DocumentPositionAllowanceCharge2{
			ActualAmount:       x.scalar("ActualAmount"),
			IsCharge:           x.scalar("ChargeIndicator/Indicator"),
			CalculationPercent: x.scalar("CalculationPercent"),
			BasisAmount:        x.scalar("BasisAmount"),
			ReasonCode:         x.scalar("ReasonCode"),
			Reason:             x.scalar("Reason"),
		})
	}
	return out
}

// DocumentPositionLineSummation holds the fields of getDocumentPositionLineSummation. Numeric and date values keep their XML text.
type DocumentPositionLineSummation struct {
	// LineTotalAmount corresponds to lineTotalAmount.
	LineTotalAmount string
	// TotalAllowanceChargeAmount corresponds to totalAllowanceChargeAmount.
	TotalAllowanceChargeAmount string
}

// GetDocumentPositionLineSummation reads getDocumentPositionLineSummation in document order.
func (e Element) GetDocumentPositionLineSummation() DocumentPositionLineSummation {
	x := e
	return DocumentPositionLineSummation{
		LineTotalAmount:            x.scalar("SpecifiedLineTradeSettlement/SpecifiedTradeSettlementLineMonetarySummation/LineTotalAmount"),
		TotalAllowanceChargeAmount: "0",
	}
}

// DocumentPositionLineSummationSimple holds the fields of getDocumentPositionLineSummationSimple. Numeric and date values keep their XML text.
type DocumentPositionLineSummationSimple struct {
	// LineTotalAmount corresponds to lineTotalAmount.
	LineTotalAmount string
}

// GetDocumentPositionLineSummationSimple reads getDocumentPositionLineSummationSimple in document order.
func (e Element) GetDocumentPositionLineSummationSimple() DocumentPositionLineSummationSimple {
	x := e
	return DocumentPositionLineSummationSimple{
		LineTotalAmount: x.scalar("SpecifiedLineTradeSettlement/SpecifiedTradeSettlementLineMonetarySummation/LineTotalAmount"),
	}
}

// DocumentPositionLineSummationExt holds the fields of getDocumentPositionLineSummationExt. Numeric and date values keep their XML text.
type DocumentPositionLineSummationExt struct {
	// LineTotalAmount corresponds to lineTotalAmount.
	LineTotalAmount string
	// ChargeTotalAmount corresponds to chargeTotalAmount.
	ChargeTotalAmount string
	// AllowanceTotalAmount corresponds to allowanceTotalAmount.
	AllowanceTotalAmount string
	// TaxTotalAmount corresponds to taxTotalAmount.
	TaxTotalAmount string
	// GrandTotalAmount corresponds to grandTotalAmount.
	GrandTotalAmount string
	// TotalAllowanceChargeAmount corresponds to totalAllowanceChargeAmount.
	TotalAllowanceChargeAmount string
}

// GetDocumentPositionLineSummationExt reads getDocumentPositionLineSummationExt in document order.
func (e Element) GetDocumentPositionLineSummationExt() DocumentPositionLineSummationExt {
	x := e
	return DocumentPositionLineSummationExt{
		LineTotalAmount:            x.scalar("SpecifiedLineTradeSettlement/SpecifiedTradeSettlementLineMonetarySummation/LineTotalAmount"),
		ChargeTotalAmount:          x.scalar("SpecifiedLineTradeSettlement/SpecifiedTradeSettlementLineMonetarySummation/ChargeTotalAmount"),
		AllowanceTotalAmount:       x.scalar("SpecifiedLineTradeSettlement/SpecifiedTradeSettlementLineMonetarySummation/AllowanceTotalAmount"),
		TaxTotalAmount:             x.scalar("SpecifiedLineTradeSettlement/SpecifiedTradeSettlementLineMonetarySummation/TaxTotalAmount"),
		GrandTotalAmount:           x.scalar("SpecifiedLineTradeSettlement/SpecifiedTradeSettlementLineMonetarySummation/GrandTotalAmount"),
		TotalAllowanceChargeAmount: x.scalar("SpecifiedLineTradeSettlement/SpecifiedTradeSettlementLineMonetarySummation/TotalAllowanceChargeAmount"),
	}
}

// DocumentPositionInvoiceReferencedDocument holds the fields of getDocumentPositionInvoiceReferencedDocument. Numeric and date values keep their XML text.
type DocumentPositionInvoiceReferencedDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// Lineid corresponds to lineid.
	Lineid string
	// TypeCode corresponds to typeCode.
	TypeCode string
	// IssueDate corresponds to issueDate.
	IssueDate string
}

// GetDocumentPositionInvoiceReferencedDocument reads getDocumentPositionInvoiceReferencedDocument in document order.
func (e Element) GetDocumentPositionInvoiceReferencedDocument() DocumentPositionInvoiceReferencedDocument {
	x := e
	return DocumentPositionInvoiceReferencedDocument{
		IssuerAssignedId: x.scalar("SpecifiedLineTradeSettlement/InvoiceReferencedDocument/IssuerAssignedID"),
		Lineid:           x.scalar("SpecifiedLineTradeSettlement/InvoiceReferencedDocument/LineID"),
		TypeCode:         x.scalar("SpecifiedLineTradeSettlement/InvoiceReferencedDocument/TypeCode"),
		IssueDate:        x.scalar("SpecifiedLineTradeSettlement/InvoiceReferencedDocument/FormattedIssueDateTime/DateTimeString"),
	}
}

// DocumentPositionAdditionalReferencedObjDocument holds the fields of getDocumentPositionAdditionalReferencedObjDocument. Numeric and date values keep their XML text.
type DocumentPositionAdditionalReferencedObjDocument struct {
	// IssuerAssignedId corresponds to issuerAssignedId.
	IssuerAssignedId string
	// TypeCode corresponds to typeCode.
	TypeCode string
	// RefTypeCode corresponds to refTypeCode.
	RefTypeCode string
}

// GetDocumentPositionAdditionalReferencedObjDocument reads getDocumentPositionAdditionalReferencedObjDocument in document order.
func (e Element) GetDocumentPositionAdditionalReferencedObjDocument() []DocumentPositionAdditionalReferencedObjDocument {
	var out []DocumentPositionAdditionalReferencedObjDocument
	for _, x := range (e).all("SpecifiedLineTradeSettlement/AdditionalReferencedDocument") {
		out = append(out, DocumentPositionAdditionalReferencedObjDocument{
			IssuerAssignedId: x.scalar("IssuerAssignedID"),
			TypeCode:         x.scalar("TypeCode"),
			RefTypeCode:      x.scalar("ReferenceTypeCode"),
		})
	}
	return out
}

// DocumentPositionReceivableSpecifiedTradeAccountingAccount holds the fields of getDocumentPositionReceivableSpecifiedTradeAccountingAccount. Numeric and date values keep their XML text.
type DocumentPositionReceivableSpecifiedTradeAccountingAccount struct {
	// Id corresponds to id.
	Id string
	// TypeCode corresponds to typeCode.
	TypeCode string
}

// GetDocumentPositionReceivableSpecifiedTradeAccountingAccount reads getDocumentPositionReceivableSpecifiedTradeAccountingAccount in document order.
func (e Element) GetDocumentPositionReceivableSpecifiedTradeAccountingAccount() DocumentPositionReceivableSpecifiedTradeAccountingAccount {
	x := e
	return DocumentPositionReceivableSpecifiedTradeAccountingAccount{
		Id:       x.scalar("SpecifiedLineTradeSettlement/ReceivableSpecifiedTradeAccountingAccount/ID"),
		TypeCode: x.scalar("SpecifiedLineTradeSettlement/ReceivableSpecifiedTradeAccountingAccount/TypeCode"),
	}
}
