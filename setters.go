// Code generated from PHP builder signatures. DO NOT EDIT.
package zugferd

import "strconv"

// SetDocumentInformationInput supplies setDocumentInformation. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentInformationInput struct {
	// DocumentNo supplies documentNo.
	DocumentNo string
	// DocumentTypeCode supplies documentTypeCode.
	DocumentTypeCode string
	// DocumentDate supplies documentDate.
	DocumentDate string
	// InvoiceCurrency supplies invoiceCurrency.
	InvoiceCurrency string
	// DocumentName supplies documentName.
	DocumentName string
	// DocumentLanguage supplies documentLanguage.
	DocumentLanguage string
	// EffectiveSpecifiedPeriod supplies effectiveSpecifiedPeriod.
	EffectiveSpecifiedPeriod string
}

// SetDocumentInformation applies setDocumentInformation to this invoice.
func (b *Builder) SetDocumentInformation(input SetDocumentInformationInput) *Builder {
	return b.apply("setDocumentInformation", input.DocumentNo, input.DocumentTypeCode, input.DocumentDate, input.InvoiceCurrency, input.DocumentName, input.DocumentLanguage, input.EffectiveSpecifiedPeriod)
}

// SetDocumentGeneralPaymentInformationInput supplies setDocumentGeneralPaymentInformation. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentGeneralPaymentInformationInput struct {
	// CreditorReferenceID supplies creditorReferenceID.
	CreditorReferenceID string
	// PaymentReference supplies paymentReference.
	PaymentReference string
}

// SetDocumentGeneralPaymentInformation applies setDocumentGeneralPaymentInformation to this invoice.
func (b *Builder) SetDocumentGeneralPaymentInformation(input SetDocumentGeneralPaymentInformationInput) *Builder {
	return b.apply("setDocumentGeneralPaymentInformation", input.CreditorReferenceID, input.PaymentReference)
}

// SetDocumentBuyerReference applies setDocumentBuyerReference to this invoice.
func (b *Builder) SetDocumentBuyerReference(value string) *Builder {
	return b.apply("setDocumentBuyerReference", value)
}

// SetDocumentRoutingId applies setDocumentRoutingId to this invoice.
func (b *Builder) SetDocumentRoutingId(value string) *Builder {
	return b.apply("setDocumentRoutingId", value)
}

// SetDocumentBusinessProcess applies setDocumentBusinessProcess to this invoice.
func (b *Builder) SetDocumentBusinessProcess(value string) *Builder {
	return b.apply("setDocumentBusinessProcess", value)
}

// SetIsDocumentCopy applies setIsDocumentCopy to this invoice.
func (b *Builder) SetIsDocumentCopy() *Builder { return b.apply("setIsDocumentCopy") }

// SetIsTestDocument applies setIsTestDocument to this invoice.
func (b *Builder) SetIsTestDocument() *Builder { return b.apply("setIsTestDocument") }

// SetForeignCurrencyInput supplies setForeignCurrency. Use decimal strings and YYYY-MM-DD dates.
type SetForeignCurrencyInput struct {
	// ForeignCurrencyCode supplies foreignCurrencyCode.
	ForeignCurrencyCode string
	// ForeignTaxAmount supplies foreignTaxAmount.
	ForeignTaxAmount string
	// ExchangeRate supplies exchangeRate.
	ExchangeRate string
}

// SetForeignCurrency applies setForeignCurrency to this invoice.
func (b *Builder) SetForeignCurrency(input SetForeignCurrencyInput) *Builder {
	return b.apply("setForeignCurrency", input.ForeignCurrencyCode, input.ForeignTaxAmount, input.ExchangeRate)
}

// AddDocumentNoteInput supplies addDocumentNote. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentNoteInput struct {
	// Content supplies content.
	Content string
	// ContentCode supplies contentCode.
	ContentCode string
	// SubjectCode supplies subjectCode.
	SubjectCode string
}

// AddDocumentNote applies addDocumentNote to this invoice.
func (b *Builder) AddDocumentNote(input AddDocumentNoteInput) *Builder {
	return b.apply("addDocumentNote", input.Content, input.ContentCode, input.SubjectCode)
}

// SetDocumentSellerInput supplies setDocumentSeller. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentSellerInput struct {
	// Name supplies name.
	Name string
	// Id supplies id.
	Id string
	// Description supplies description.
	Description string
}

// SetDocumentSeller applies setDocumentSeller to this invoice.
func (b *Builder) SetDocumentSeller(input SetDocumentSellerInput) *Builder {
	return b.apply("setDocumentSeller", input.Name, input.Id, input.Description)
}

// AddDocumentSellerId applies addDocumentSellerId to this invoice.
func (b *Builder) AddDocumentSellerId(value string) *Builder {
	return b.apply("addDocumentSellerId", value)
}

// AddDocumentSellerGlobalIdInput supplies addDocumentSellerGlobalId. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentSellerGlobalIdInput struct {
	// GlobalID supplies globalID.
	GlobalID string
	// GlobalIDType supplies globalIDType.
	GlobalIDType string
}

// AddDocumentSellerGlobalId applies addDocumentSellerGlobalId to this invoice.
func (b *Builder) AddDocumentSellerGlobalId(input AddDocumentSellerGlobalIdInput) *Builder {
	return b.apply("addDocumentSellerGlobalId", input.GlobalID, input.GlobalIDType)
}

// AddDocumentSellerTaxRegistrationInput supplies addDocumentSellerTaxRegistration. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentSellerTaxRegistrationInput struct {
	// TaxRegType supplies taxRegType.
	TaxRegType string
	// TaxRegId supplies taxRegId.
	TaxRegId string
}

// AddDocumentSellerTaxRegistration applies addDocumentSellerTaxRegistration to this invoice.
func (b *Builder) AddDocumentSellerTaxRegistration(input AddDocumentSellerTaxRegistrationInput) *Builder {
	return b.apply("addDocumentSellerTaxRegistration", input.TaxRegType, input.TaxRegId)
}

// AddDocumentSellerVATRegistrationNumber applies addDocumentSellerVATRegistrationNumber to this invoice.
func (b *Builder) AddDocumentSellerVATRegistrationNumber(value string) *Builder {
	return b.apply("addDocumentSellerVATRegistrationNumber", value)
}

// AddDocumentSellerTaxNumber applies addDocumentSellerTaxNumber to this invoice.
func (b *Builder) AddDocumentSellerTaxNumber(value string) *Builder {
	return b.apply("addDocumentSellerTaxNumber", value)
}

// SetDocumentSellerAddressInput supplies setDocumentSellerAddress. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentSellerAddressInput struct {
	// LineOne supplies lineOne.
	LineOne string
	// LineTwo supplies lineTwo.
	LineTwo string
	// LineThree supplies lineThree.
	LineThree string
	// PostCode supplies postCode.
	PostCode string
	// City supplies city.
	City string
	// Country supplies country.
	Country string
	// SubDivision supplies subDivision.
	SubDivision string
}

// SetDocumentSellerAddress applies setDocumentSellerAddress to this invoice.
func (b *Builder) SetDocumentSellerAddress(input SetDocumentSellerAddressInput) *Builder {
	return b.apply("setDocumentSellerAddress", input.LineOne, input.LineTwo, input.LineThree, input.PostCode, input.City, input.Country, input.SubDivision)
}

// SetDocumentSellerLegalOrganisationInput supplies setDocumentSellerLegalOrganisation. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentSellerLegalOrganisationInput struct {
	// LegalOrgId supplies legalOrgId.
	LegalOrgId string
	// LegalOrgType supplies legalOrgType.
	LegalOrgType string
	// LegalOrgName supplies legalOrgName.
	LegalOrgName string
}

// SetDocumentSellerLegalOrganisation applies setDocumentSellerLegalOrganisation to this invoice.
func (b *Builder) SetDocumentSellerLegalOrganisation(input SetDocumentSellerLegalOrganisationInput) *Builder {
	return b.apply("setDocumentSellerLegalOrganisation", input.LegalOrgId, input.LegalOrgType, input.LegalOrgName)
}

// SetDocumentSellerContactInput supplies setDocumentSellerContact. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentSellerContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// SetDocumentSellerContact applies setDocumentSellerContact to this invoice.
func (b *Builder) SetDocumentSellerContact(input SetDocumentSellerContactInput) *Builder {
	return b.apply("setDocumentSellerContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// AddDocumentSellerContactInput supplies addDocumentSellerContact. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentSellerContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// AddDocumentSellerContact applies addDocumentSellerContact to this invoice.
func (b *Builder) AddDocumentSellerContact(input AddDocumentSellerContactInput) *Builder {
	return b.apply("addDocumentSellerContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// SetDocumentSellerCommunicationInput supplies setDocumentSellerCommunication. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentSellerCommunicationInput struct {
	// UriScheme supplies uriScheme.
	UriScheme string
	// Uri supplies uri.
	Uri string
}

// SetDocumentSellerCommunication applies setDocumentSellerCommunication to this invoice.
func (b *Builder) SetDocumentSellerCommunication(input SetDocumentSellerCommunicationInput) *Builder {
	return b.apply("setDocumentSellerCommunication", input.UriScheme, input.Uri)
}

// SetDocumentBuyerInput supplies setDocumentBuyer. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentBuyerInput struct {
	// Name supplies name.
	Name string
	// Id supplies id.
	Id string
	// Description supplies description.
	Description string
}

// SetDocumentBuyer applies setDocumentBuyer to this invoice.
func (b *Builder) SetDocumentBuyer(input SetDocumentBuyerInput) *Builder {
	return b.apply("setDocumentBuyer", input.Name, input.Id, input.Description)
}

// AddDocumentBuyerId applies addDocumentBuyerId to this invoice.
func (b *Builder) AddDocumentBuyerId(value string) *Builder {
	return b.apply("addDocumentBuyerId", value)
}

// AddDocumentBuyerGlobalIdInput supplies addDocumentBuyerGlobalId. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentBuyerGlobalIdInput struct {
	// GlobalID supplies globalID.
	GlobalID string
	// GlobalIDType supplies globalIDType.
	GlobalIDType string
}

// AddDocumentBuyerGlobalId applies addDocumentBuyerGlobalId to this invoice.
func (b *Builder) AddDocumentBuyerGlobalId(input AddDocumentBuyerGlobalIdInput) *Builder {
	return b.apply("addDocumentBuyerGlobalId", input.GlobalID, input.GlobalIDType)
}

// AddDocumentBuyerTaxRegistrationInput supplies addDocumentBuyerTaxRegistration. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentBuyerTaxRegistrationInput struct {
	// TaxRegType supplies taxRegType.
	TaxRegType string
	// TaxRegId supplies taxRegId.
	TaxRegId string
}

// AddDocumentBuyerTaxRegistration applies addDocumentBuyerTaxRegistration to this invoice.
func (b *Builder) AddDocumentBuyerTaxRegistration(input AddDocumentBuyerTaxRegistrationInput) *Builder {
	return b.apply("addDocumentBuyerTaxRegistration", input.TaxRegType, input.TaxRegId)
}

// AddDocumentBuyerVATRegistrationNumber applies addDocumentBuyerVATRegistrationNumber to this invoice.
func (b *Builder) AddDocumentBuyerVATRegistrationNumber(value string) *Builder {
	return b.apply("addDocumentBuyerVATRegistrationNumber", value)
}

// AddDocumentBuyerTaxNumber applies addDocumentBuyerTaxNumber to this invoice.
func (b *Builder) AddDocumentBuyerTaxNumber(value string) *Builder {
	return b.apply("addDocumentBuyerTaxNumber", value)
}

// SetDocumentBuyerAddressInput supplies setDocumentBuyerAddress. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentBuyerAddressInput struct {
	// LineOne supplies lineOne.
	LineOne string
	// LineTwo supplies lineTwo.
	LineTwo string
	// LineThree supplies lineThree.
	LineThree string
	// PostCode supplies postCode.
	PostCode string
	// City supplies city.
	City string
	// Country supplies country.
	Country string
	// SubDivision supplies subDivision.
	SubDivision string
}

// SetDocumentBuyerAddress applies setDocumentBuyerAddress to this invoice.
func (b *Builder) SetDocumentBuyerAddress(input SetDocumentBuyerAddressInput) *Builder {
	return b.apply("setDocumentBuyerAddress", input.LineOne, input.LineTwo, input.LineThree, input.PostCode, input.City, input.Country, input.SubDivision)
}

// SetDocumentBuyerLegalOrganisationInput supplies setDocumentBuyerLegalOrganisation. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentBuyerLegalOrganisationInput struct {
	// LegalOrgId supplies legalOrgId.
	LegalOrgId string
	// LegalOrgType supplies legalOrgType.
	LegalOrgType string
	// LegalOrgName supplies legalOrgName.
	LegalOrgName string
}

// SetDocumentBuyerLegalOrganisation applies setDocumentBuyerLegalOrganisation to this invoice.
func (b *Builder) SetDocumentBuyerLegalOrganisation(input SetDocumentBuyerLegalOrganisationInput) *Builder {
	return b.apply("setDocumentBuyerLegalOrganisation", input.LegalOrgId, input.LegalOrgType, input.LegalOrgName)
}

// SetDocumentBuyerContactInput supplies setDocumentBuyerContact. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentBuyerContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// SetDocumentBuyerContact applies setDocumentBuyerContact to this invoice.
func (b *Builder) SetDocumentBuyerContact(input SetDocumentBuyerContactInput) *Builder {
	return b.apply("setDocumentBuyerContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// AddDocumentBuyerContactInput supplies addDocumentBuyerContact. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentBuyerContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// AddDocumentBuyerContact applies addDocumentBuyerContact to this invoice.
func (b *Builder) AddDocumentBuyerContact(input AddDocumentBuyerContactInput) *Builder {
	return b.apply("addDocumentBuyerContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// SetDocumentBuyerCommunicationInput supplies setDocumentBuyerCommunication. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentBuyerCommunicationInput struct {
	// UriScheme supplies uriScheme.
	UriScheme string
	// Uri supplies uri.
	Uri string
}

// SetDocumentBuyerCommunication applies setDocumentBuyerCommunication to this invoice.
func (b *Builder) SetDocumentBuyerCommunication(input SetDocumentBuyerCommunicationInput) *Builder {
	return b.apply("setDocumentBuyerCommunication", input.UriScheme, input.Uri)
}

// SetDocumentSellerTaxRepresentativeTradePartyInput supplies setDocumentSellerTaxRepresentativeTradeParty. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentSellerTaxRepresentativeTradePartyInput struct {
	// Name supplies name.
	Name string
	// Id supplies id.
	Id string
	// Description supplies description.
	Description string
}

// SetDocumentSellerTaxRepresentativeTradeParty applies setDocumentSellerTaxRepresentativeTradeParty to this invoice.
func (b *Builder) SetDocumentSellerTaxRepresentativeTradeParty(input SetDocumentSellerTaxRepresentativeTradePartyInput) *Builder {
	return b.apply("setDocumentSellerTaxRepresentativeTradeParty", input.Name, input.Id, input.Description)
}

// AddDocumentSellerTaxRepresentativeGlobalIdInput supplies addDocumentSellerTaxRepresentativeGlobalId. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentSellerTaxRepresentativeGlobalIdInput struct {
	// GlobalID supplies globalID.
	GlobalID string
	// GlobalIDType supplies globalIDType.
	GlobalIDType string
}

// AddDocumentSellerTaxRepresentativeGlobalId applies addDocumentSellerTaxRepresentativeGlobalId to this invoice.
func (b *Builder) AddDocumentSellerTaxRepresentativeGlobalId(input AddDocumentSellerTaxRepresentativeGlobalIdInput) *Builder {
	return b.apply("addDocumentSellerTaxRepresentativeGlobalId", input.GlobalID, input.GlobalIDType)
}

// AddDocumentSellerTaxRepresentativeTaxRegistrationInput supplies addDocumentSellerTaxRepresentativeTaxRegistration. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentSellerTaxRepresentativeTaxRegistrationInput struct {
	// TaxRegType supplies taxRegType.
	TaxRegType string
	// TaxRegId supplies taxRegId.
	TaxRegId string
}

// AddDocumentSellerTaxRepresentativeTaxRegistration applies addDocumentSellerTaxRepresentativeTaxRegistration to this invoice.
func (b *Builder) AddDocumentSellerTaxRepresentativeTaxRegistration(input AddDocumentSellerTaxRepresentativeTaxRegistrationInput) *Builder {
	return b.apply("addDocumentSellerTaxRepresentativeTaxRegistration", input.TaxRegType, input.TaxRegId)
}

// SetDocumentSellerTaxRepresentativeAddressInput supplies setDocumentSellerTaxRepresentativeAddress. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentSellerTaxRepresentativeAddressInput struct {
	// LineOne supplies lineOne.
	LineOne string
	// LineTwo supplies lineTwo.
	LineTwo string
	// LineThree supplies lineThree.
	LineThree string
	// PostCode supplies postCode.
	PostCode string
	// City supplies city.
	City string
	// Country supplies country.
	Country string
	// SubDivision supplies subDivision.
	SubDivision string
}

// SetDocumentSellerTaxRepresentativeAddress applies setDocumentSellerTaxRepresentativeAddress to this invoice.
func (b *Builder) SetDocumentSellerTaxRepresentativeAddress(input SetDocumentSellerTaxRepresentativeAddressInput) *Builder {
	return b.apply("setDocumentSellerTaxRepresentativeAddress", input.LineOne, input.LineTwo, input.LineThree, input.PostCode, input.City, input.Country, input.SubDivision)
}

// SetDocumentSellerTaxRepresentativeLegalOrganisationInput supplies setDocumentSellerTaxRepresentativeLegalOrganisation. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentSellerTaxRepresentativeLegalOrganisationInput struct {
	// LegalOrgId supplies legalOrgId.
	LegalOrgId string
	// LegalOrgType supplies legalOrgType.
	LegalOrgType string
	// LegalOrgName supplies legalOrgName.
	LegalOrgName string
}

// SetDocumentSellerTaxRepresentativeLegalOrganisation applies setDocumentSellerTaxRepresentativeLegalOrganisation to this invoice.
func (b *Builder) SetDocumentSellerTaxRepresentativeLegalOrganisation(input SetDocumentSellerTaxRepresentativeLegalOrganisationInput) *Builder {
	return b.apply("setDocumentSellerTaxRepresentativeLegalOrganisation", input.LegalOrgId, input.LegalOrgType, input.LegalOrgName)
}

// SetDocumentSellerTaxRepresentativeContactInput supplies setDocumentSellerTaxRepresentativeContact. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentSellerTaxRepresentativeContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// SetDocumentSellerTaxRepresentativeContact applies setDocumentSellerTaxRepresentativeContact to this invoice.
func (b *Builder) SetDocumentSellerTaxRepresentativeContact(input SetDocumentSellerTaxRepresentativeContactInput) *Builder {
	return b.apply("setDocumentSellerTaxRepresentativeContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// AddDocumentSellerTaxRepresentativeContactInput supplies addDocumentSellerTaxRepresentativeContact. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentSellerTaxRepresentativeContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// AddDocumentSellerTaxRepresentativeContact applies addDocumentSellerTaxRepresentativeContact to this invoice.
func (b *Builder) AddDocumentSellerTaxRepresentativeContact(input AddDocumentSellerTaxRepresentativeContactInput) *Builder {
	return b.apply("addDocumentSellerTaxRepresentativeContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// SetDocumentBuyerTaxRepresentativeTradePartyInput supplies setDocumentBuyerTaxRepresentativeTradeParty. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentBuyerTaxRepresentativeTradePartyInput struct {
	// Name supplies name.
	Name string
	// Id supplies id.
	Id string
	// Description supplies description.
	Description string
}

// SetDocumentBuyerTaxRepresentativeTradeParty applies setDocumentBuyerTaxRepresentativeTradeParty to this invoice.
func (b *Builder) SetDocumentBuyerTaxRepresentativeTradeParty(input SetDocumentBuyerTaxRepresentativeTradePartyInput) *Builder {
	return b.apply("setDocumentBuyerTaxRepresentativeTradeParty", input.Name, input.Id, input.Description)
}

// AddDocumentBuyerTaxRepresentativeGlobalIdInput supplies addDocumentBuyerTaxRepresentativeGlobalId. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentBuyerTaxRepresentativeGlobalIdInput struct {
	// GlobalID supplies globalID.
	GlobalID string
	// GlobalIDType supplies globalIDType.
	GlobalIDType string
}

// AddDocumentBuyerTaxRepresentativeGlobalId applies addDocumentBuyerTaxRepresentativeGlobalId to this invoice.
func (b *Builder) AddDocumentBuyerTaxRepresentativeGlobalId(input AddDocumentBuyerTaxRepresentativeGlobalIdInput) *Builder {
	return b.apply("addDocumentBuyerTaxRepresentativeGlobalId", input.GlobalID, input.GlobalIDType)
}

// AddDocumentBuyerTaxRepresentativeTaxRegistrationInput supplies addDocumentBuyerTaxRepresentativeTaxRegistration. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentBuyerTaxRepresentativeTaxRegistrationInput struct {
	// TaxRegType supplies taxRegType.
	TaxRegType string
	// TaxRegId supplies taxRegId.
	TaxRegId string
}

// AddDocumentBuyerTaxRepresentativeTaxRegistration applies addDocumentBuyerTaxRepresentativeTaxRegistration to this invoice.
func (b *Builder) AddDocumentBuyerTaxRepresentativeTaxRegistration(input AddDocumentBuyerTaxRepresentativeTaxRegistrationInput) *Builder {
	return b.apply("addDocumentBuyerTaxRepresentativeTaxRegistration", input.TaxRegType, input.TaxRegId)
}

// SetDocumentBuyerTaxRepresentativeAddressInput supplies setDocumentBuyerTaxRepresentativeAddress. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentBuyerTaxRepresentativeAddressInput struct {
	// LineOne supplies lineOne.
	LineOne string
	// LineTwo supplies lineTwo.
	LineTwo string
	// LineThree supplies lineThree.
	LineThree string
	// PostCode supplies postCode.
	PostCode string
	// City supplies city.
	City string
	// Country supplies country.
	Country string
	// SubDivision supplies subDivision.
	SubDivision string
}

// SetDocumentBuyerTaxRepresentativeAddress applies setDocumentBuyerTaxRepresentativeAddress to this invoice.
func (b *Builder) SetDocumentBuyerTaxRepresentativeAddress(input SetDocumentBuyerTaxRepresentativeAddressInput) *Builder {
	return b.apply("setDocumentBuyerTaxRepresentativeAddress", input.LineOne, input.LineTwo, input.LineThree, input.PostCode, input.City, input.Country, input.SubDivision)
}

// SetDocumentBuyerTaxRepresentativeLegalOrganisationInput supplies setDocumentBuyerTaxRepresentativeLegalOrganisation. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentBuyerTaxRepresentativeLegalOrganisationInput struct {
	// LegalOrgId supplies legalOrgId.
	LegalOrgId string
	// LegalOrgType supplies legalOrgType.
	LegalOrgType string
	// LegalOrgName supplies legalOrgName.
	LegalOrgName string
}

// SetDocumentBuyerTaxRepresentativeLegalOrganisation applies setDocumentBuyerTaxRepresentativeLegalOrganisation to this invoice.
func (b *Builder) SetDocumentBuyerTaxRepresentativeLegalOrganisation(input SetDocumentBuyerTaxRepresentativeLegalOrganisationInput) *Builder {
	return b.apply("setDocumentBuyerTaxRepresentativeLegalOrganisation", input.LegalOrgId, input.LegalOrgType, input.LegalOrgName)
}

// SetDocumentBuyerTaxRepresentativeContactInput supplies setDocumentBuyerTaxRepresentativeContact. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentBuyerTaxRepresentativeContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// SetDocumentBuyerTaxRepresentativeContact applies setDocumentBuyerTaxRepresentativeContact to this invoice.
func (b *Builder) SetDocumentBuyerTaxRepresentativeContact(input SetDocumentBuyerTaxRepresentativeContactInput) *Builder {
	return b.apply("setDocumentBuyerTaxRepresentativeContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// AddDocumentBuyerTaxRepresentativeContactInput supplies addDocumentBuyerTaxRepresentativeContact. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentBuyerTaxRepresentativeContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// AddDocumentBuyerTaxRepresentativeContact applies addDocumentBuyerTaxRepresentativeContact to this invoice.
func (b *Builder) AddDocumentBuyerTaxRepresentativeContact(input AddDocumentBuyerTaxRepresentativeContactInput) *Builder {
	return b.apply("addDocumentBuyerTaxRepresentativeContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// SetDocumentProductEndUserInput supplies setDocumentProductEndUser. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentProductEndUserInput struct {
	// Name supplies name.
	Name string
	// Id supplies id.
	Id string
	// Description supplies description.
	Description string
}

// SetDocumentProductEndUser applies setDocumentProductEndUser to this invoice.
func (b *Builder) SetDocumentProductEndUser(input SetDocumentProductEndUserInput) *Builder {
	return b.apply("setDocumentProductEndUser", input.Name, input.Id, input.Description)
}

// AddDocumentProductEndUserGlobalIdInput supplies addDocumentProductEndUserGlobalId. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentProductEndUserGlobalIdInput struct {
	// GlobalID supplies globalID.
	GlobalID string
	// GlobalIDType supplies globalIDType.
	GlobalIDType string
}

// AddDocumentProductEndUserGlobalId applies addDocumentProductEndUserGlobalId to this invoice.
func (b *Builder) AddDocumentProductEndUserGlobalId(input AddDocumentProductEndUserGlobalIdInput) *Builder {
	return b.apply("addDocumentProductEndUserGlobalId", input.GlobalID, input.GlobalIDType)
}

// AddDocumentProductEndUserTaxRegistrationInput supplies addDocumentProductEndUserTaxRegistration. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentProductEndUserTaxRegistrationInput struct {
	// TaxRegType supplies taxRegType.
	TaxRegType string
	// TaxRegId supplies taxRegId.
	TaxRegId string
}

// AddDocumentProductEndUserTaxRegistration applies addDocumentProductEndUserTaxRegistration to this invoice.
func (b *Builder) AddDocumentProductEndUserTaxRegistration(input AddDocumentProductEndUserTaxRegistrationInput) *Builder {
	return b.apply("addDocumentProductEndUserTaxRegistration", input.TaxRegType, input.TaxRegId)
}

// SetDocumentProductEndUserAddressInput supplies setDocumentProductEndUserAddress. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentProductEndUserAddressInput struct {
	// LineOne supplies lineOne.
	LineOne string
	// LineTwo supplies lineTwo.
	LineTwo string
	// LineThree supplies lineThree.
	LineThree string
	// PostCode supplies postCode.
	PostCode string
	// City supplies city.
	City string
	// Country supplies country.
	Country string
	// SubDivision supplies subDivision.
	SubDivision string
}

// SetDocumentProductEndUserAddress applies setDocumentProductEndUserAddress to this invoice.
func (b *Builder) SetDocumentProductEndUserAddress(input SetDocumentProductEndUserAddressInput) *Builder {
	return b.apply("setDocumentProductEndUserAddress", input.LineOne, input.LineTwo, input.LineThree, input.PostCode, input.City, input.Country, input.SubDivision)
}

// SetDocumentProductEndUserLegalOrganisationInput supplies setDocumentProductEndUserLegalOrganisation. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentProductEndUserLegalOrganisationInput struct {
	// LegalOrgId supplies legalOrgId.
	LegalOrgId string
	// LegalOrgType supplies legalOrgType.
	LegalOrgType string
	// LegalOrgName supplies legalOrgName.
	LegalOrgName string
}

// SetDocumentProductEndUserLegalOrganisation applies setDocumentProductEndUserLegalOrganisation to this invoice.
func (b *Builder) SetDocumentProductEndUserLegalOrganisation(input SetDocumentProductEndUserLegalOrganisationInput) *Builder {
	return b.apply("setDocumentProductEndUserLegalOrganisation", input.LegalOrgId, input.LegalOrgType, input.LegalOrgName)
}

// SetDocumentProductEndUserContactInput supplies setDocumentProductEndUserContact. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentProductEndUserContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// SetDocumentProductEndUserContact applies setDocumentProductEndUserContact to this invoice.
func (b *Builder) SetDocumentProductEndUserContact(input SetDocumentProductEndUserContactInput) *Builder {
	return b.apply("setDocumentProductEndUserContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// AddDocumentProductEndUserContactInput supplies addDocumentProductEndUserContact. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentProductEndUserContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// AddDocumentProductEndUserContact applies addDocumentProductEndUserContact to this invoice.
func (b *Builder) AddDocumentProductEndUserContact(input AddDocumentProductEndUserContactInput) *Builder {
	return b.apply("addDocumentProductEndUserContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// SetDocumentShipToInput supplies setDocumentShipTo. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentShipToInput struct {
	// Name supplies name.
	Name string
	// Id supplies id.
	Id string
	// Description supplies description.
	Description string
}

// SetDocumentShipTo applies setDocumentShipTo to this invoice.
func (b *Builder) SetDocumentShipTo(input SetDocumentShipToInput) *Builder {
	return b.apply("setDocumentShipTo", input.Name, input.Id, input.Description)
}

// AddDocumentShipTolId applies addDocumentShipTolId to this invoice.
func (b *Builder) AddDocumentShipTolId(value string) *Builder {
	return b.apply("addDocumentShipTolId", value)
}

// AddDocumentShipToGlobalIdInput supplies addDocumentShipToGlobalId. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentShipToGlobalIdInput struct {
	// GlobalID supplies globalID.
	GlobalID string
	// GlobalIDType supplies globalIDType.
	GlobalIDType string
}

// AddDocumentShipToGlobalId applies addDocumentShipToGlobalId to this invoice.
func (b *Builder) AddDocumentShipToGlobalId(input AddDocumentShipToGlobalIdInput) *Builder {
	return b.apply("addDocumentShipToGlobalId", input.GlobalID, input.GlobalIDType)
}

// AddDocumentShipToTaxRegistrationInput supplies addDocumentShipToTaxRegistration. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentShipToTaxRegistrationInput struct {
	// TaxRegType supplies taxRegType.
	TaxRegType string
	// TaxRegId supplies taxRegId.
	TaxRegId string
}

// AddDocumentShipToTaxRegistration applies addDocumentShipToTaxRegistration to this invoice.
func (b *Builder) AddDocumentShipToTaxRegistration(input AddDocumentShipToTaxRegistrationInput) *Builder {
	return b.apply("addDocumentShipToTaxRegistration", input.TaxRegType, input.TaxRegId)
}

// SetDocumentShipToAddressInput supplies setDocumentShipToAddress. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentShipToAddressInput struct {
	// LineOne supplies lineOne.
	LineOne string
	// LineTwo supplies lineTwo.
	LineTwo string
	// LineThree supplies lineThree.
	LineThree string
	// PostCode supplies postCode.
	PostCode string
	// City supplies city.
	City string
	// Country supplies country.
	Country string
	// SubDivision supplies subDivision.
	SubDivision string
}

// SetDocumentShipToAddress applies setDocumentShipToAddress to this invoice.
func (b *Builder) SetDocumentShipToAddress(input SetDocumentShipToAddressInput) *Builder {
	return b.apply("setDocumentShipToAddress", input.LineOne, input.LineTwo, input.LineThree, input.PostCode, input.City, input.Country, input.SubDivision)
}

// SetDocumentShipToLegalOrganisationInput supplies setDocumentShipToLegalOrganisation. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentShipToLegalOrganisationInput struct {
	// LegalOrgId supplies legalOrgId.
	LegalOrgId string
	// LegalOrgType supplies legalOrgType.
	LegalOrgType string
	// LegalOrgName supplies legalOrgName.
	LegalOrgName string
}

// SetDocumentShipToLegalOrganisation applies setDocumentShipToLegalOrganisation to this invoice.
func (b *Builder) SetDocumentShipToLegalOrganisation(input SetDocumentShipToLegalOrganisationInput) *Builder {
	return b.apply("setDocumentShipToLegalOrganisation", input.LegalOrgId, input.LegalOrgType, input.LegalOrgName)
}

// SetDocumentShipToContactInput supplies setDocumentShipToContact. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentShipToContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// SetDocumentShipToContact applies setDocumentShipToContact to this invoice.
func (b *Builder) SetDocumentShipToContact(input SetDocumentShipToContactInput) *Builder {
	return b.apply("setDocumentShipToContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// AddDocumentShipToContactInput supplies addDocumentShipToContact. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentShipToContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// AddDocumentShipToContact applies addDocumentShipToContact to this invoice.
func (b *Builder) AddDocumentShipToContact(input AddDocumentShipToContactInput) *Builder {
	return b.apply("addDocumentShipToContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// SetDocumentUltimateShipToInput supplies setDocumentUltimateShipTo. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentUltimateShipToInput struct {
	// Name supplies name.
	Name string
	// Id supplies id.
	Id string
	// Description supplies description.
	Description string
}

// SetDocumentUltimateShipTo applies setDocumentUltimateShipTo to this invoice.
func (b *Builder) SetDocumentUltimateShipTo(input SetDocumentUltimateShipToInput) *Builder {
	return b.apply("setDocumentUltimateShipTo", input.Name, input.Id, input.Description)
}

// AddDocumentUltimateShipToId applies addDocumentUltimateShipToId to this invoice.
func (b *Builder) AddDocumentUltimateShipToId(value string) *Builder {
	return b.apply("addDocumentUltimateShipToId", value)
}

// AddDocumentUltimateShipToGlobalIdInput supplies addDocumentUltimateShipToGlobalId. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentUltimateShipToGlobalIdInput struct {
	// GlobalID supplies globalID.
	GlobalID string
	// GlobalIDType supplies globalIDType.
	GlobalIDType string
}

// AddDocumentUltimateShipToGlobalId applies addDocumentUltimateShipToGlobalId to this invoice.
func (b *Builder) AddDocumentUltimateShipToGlobalId(input AddDocumentUltimateShipToGlobalIdInput) *Builder {
	return b.apply("addDocumentUltimateShipToGlobalId", input.GlobalID, input.GlobalIDType)
}

// AddDocumentUltimateShipToTaxRegistrationInput supplies addDocumentUltimateShipToTaxRegistration. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentUltimateShipToTaxRegistrationInput struct {
	// TaxRegType supplies taxRegType.
	TaxRegType string
	// TaxRegId supplies taxRegId.
	TaxRegId string
}

// AddDocumentUltimateShipToTaxRegistration applies addDocumentUltimateShipToTaxRegistration to this invoice.
func (b *Builder) AddDocumentUltimateShipToTaxRegistration(input AddDocumentUltimateShipToTaxRegistrationInput) *Builder {
	return b.apply("addDocumentUltimateShipToTaxRegistration", input.TaxRegType, input.TaxRegId)
}

// SetDocumentUltimateShipToAddressInput supplies setDocumentUltimateShipToAddress. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentUltimateShipToAddressInput struct {
	// LineOne supplies lineOne.
	LineOne string
	// LineTwo supplies lineTwo.
	LineTwo string
	// LineThree supplies lineThree.
	LineThree string
	// PostCode supplies postCode.
	PostCode string
	// City supplies city.
	City string
	// Country supplies country.
	Country string
	// SubDivision supplies subDivision.
	SubDivision string
}

// SetDocumentUltimateShipToAddress applies setDocumentUltimateShipToAddress to this invoice.
func (b *Builder) SetDocumentUltimateShipToAddress(input SetDocumentUltimateShipToAddressInput) *Builder {
	return b.apply("setDocumentUltimateShipToAddress", input.LineOne, input.LineTwo, input.LineThree, input.PostCode, input.City, input.Country, input.SubDivision)
}

// SetDocumentUltimateShipToLegalOrganisationInput supplies setDocumentUltimateShipToLegalOrganisation. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentUltimateShipToLegalOrganisationInput struct {
	// LegalOrgId supplies legalOrgId.
	LegalOrgId string
	// LegalOrgType supplies legalOrgType.
	LegalOrgType string
	// LegalOrgName supplies legalOrgName.
	LegalOrgName string
}

// SetDocumentUltimateShipToLegalOrganisation applies setDocumentUltimateShipToLegalOrganisation to this invoice.
func (b *Builder) SetDocumentUltimateShipToLegalOrganisation(input SetDocumentUltimateShipToLegalOrganisationInput) *Builder {
	return b.apply("setDocumentUltimateShipToLegalOrganisation", input.LegalOrgId, input.LegalOrgType, input.LegalOrgName)
}

// SetDocumentUltimateShipToContactInput supplies setDocumentUltimateShipToContact. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentUltimateShipToContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// SetDocumentUltimateShipToContact applies setDocumentUltimateShipToContact to this invoice.
func (b *Builder) SetDocumentUltimateShipToContact(input SetDocumentUltimateShipToContactInput) *Builder {
	return b.apply("setDocumentUltimateShipToContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// AddDocumentUltimateShipToContactInput supplies addDocumentUltimateShipToContact. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentUltimateShipToContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// AddDocumentUltimateShipToContact applies addDocumentUltimateShipToContact to this invoice.
func (b *Builder) AddDocumentUltimateShipToContact(input AddDocumentUltimateShipToContactInput) *Builder {
	return b.apply("addDocumentUltimateShipToContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// SetDocumentShipFromInput supplies setDocumentShipFrom. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentShipFromInput struct {
	// Name supplies name.
	Name string
	// Id supplies id.
	Id string
	// Description supplies description.
	Description string
}

// SetDocumentShipFrom applies setDocumentShipFrom to this invoice.
func (b *Builder) SetDocumentShipFrom(input SetDocumentShipFromInput) *Builder {
	return b.apply("setDocumentShipFrom", input.Name, input.Id, input.Description)
}

// AddDocumentShipFromId applies addDocumentShipFromId to this invoice.
func (b *Builder) AddDocumentShipFromId(value string) *Builder {
	return b.apply("addDocumentShipFromId", value)
}

// AddDocumentShipFromGlobalIdInput supplies addDocumentShipFromGlobalId. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentShipFromGlobalIdInput struct {
	// GlobalID supplies globalID.
	GlobalID string
	// GlobalIDType supplies globalIDType.
	GlobalIDType string
}

// AddDocumentShipFromGlobalId applies addDocumentShipFromGlobalId to this invoice.
func (b *Builder) AddDocumentShipFromGlobalId(input AddDocumentShipFromGlobalIdInput) *Builder {
	return b.apply("addDocumentShipFromGlobalId", input.GlobalID, input.GlobalIDType)
}

// AddDocumentShipFromTaxRegistrationInput supplies addDocumentShipFromTaxRegistration. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentShipFromTaxRegistrationInput struct {
	// TaxRegType supplies taxRegType.
	TaxRegType string
	// TaxRegId supplies taxRegId.
	TaxRegId string
}

// AddDocumentShipFromTaxRegistration applies addDocumentShipFromTaxRegistration to this invoice.
func (b *Builder) AddDocumentShipFromTaxRegistration(input AddDocumentShipFromTaxRegistrationInput) *Builder {
	return b.apply("addDocumentShipFromTaxRegistration", input.TaxRegType, input.TaxRegId)
}

// SetDocumentShipFromAddressInput supplies setDocumentShipFromAddress. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentShipFromAddressInput struct {
	// LineOne supplies lineOne.
	LineOne string
	// LineTwo supplies lineTwo.
	LineTwo string
	// LineThree supplies lineThree.
	LineThree string
	// PostCode supplies postCode.
	PostCode string
	// City supplies city.
	City string
	// Country supplies country.
	Country string
	// SubDivision supplies subDivision.
	SubDivision string
}

// SetDocumentShipFromAddress applies setDocumentShipFromAddress to this invoice.
func (b *Builder) SetDocumentShipFromAddress(input SetDocumentShipFromAddressInput) *Builder {
	return b.apply("setDocumentShipFromAddress", input.LineOne, input.LineTwo, input.LineThree, input.PostCode, input.City, input.Country, input.SubDivision)
}

// SetDocumentShipFromLegalOrganisationInput supplies setDocumentShipFromLegalOrganisation. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentShipFromLegalOrganisationInput struct {
	// LegalOrgId supplies legalOrgId.
	LegalOrgId string
	// LegalOrgType supplies legalOrgType.
	LegalOrgType string
	// LegalOrgName supplies legalOrgName.
	LegalOrgName string
}

// SetDocumentShipFromLegalOrganisation applies setDocumentShipFromLegalOrganisation to this invoice.
func (b *Builder) SetDocumentShipFromLegalOrganisation(input SetDocumentShipFromLegalOrganisationInput) *Builder {
	return b.apply("setDocumentShipFromLegalOrganisation", input.LegalOrgId, input.LegalOrgType, input.LegalOrgName)
}

// SetDocumentShipFromContactInput supplies setDocumentShipFromContact. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentShipFromContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// SetDocumentShipFromContact applies setDocumentShipFromContact to this invoice.
func (b *Builder) SetDocumentShipFromContact(input SetDocumentShipFromContactInput) *Builder {
	return b.apply("setDocumentShipFromContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// AddDocumentShipFromContactInput supplies addDocumentShipFromContact. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentShipFromContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// AddDocumentShipFromContact applies addDocumentShipFromContact to this invoice.
func (b *Builder) AddDocumentShipFromContact(input AddDocumentShipFromContactInput) *Builder {
	return b.apply("addDocumentShipFromContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// SetDocumentInvoicerInput supplies setDocumentInvoicer. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentInvoicerInput struct {
	// Name supplies name.
	Name string
	// Id supplies id.
	Id string
	// Description supplies description.
	Description string
}

// SetDocumentInvoicer applies setDocumentInvoicer to this invoice.
func (b *Builder) SetDocumentInvoicer(input SetDocumentInvoicerInput) *Builder {
	return b.apply("setDocumentInvoicer", input.Name, input.Id, input.Description)
}

// AddDocumentInvoicerId applies addDocumentInvoicerId to this invoice.
func (b *Builder) AddDocumentInvoicerId(value string) *Builder {
	return b.apply("addDocumentInvoicerId", value)
}

// AddDocumentInvoicerGlobalIdInput supplies addDocumentInvoicerGlobalId. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentInvoicerGlobalIdInput struct {
	// GlobalID supplies globalID.
	GlobalID string
	// GlobalIDType supplies globalIDType.
	GlobalIDType string
}

// AddDocumentInvoicerGlobalId applies addDocumentInvoicerGlobalId to this invoice.
func (b *Builder) AddDocumentInvoicerGlobalId(input AddDocumentInvoicerGlobalIdInput) *Builder {
	return b.apply("addDocumentInvoicerGlobalId", input.GlobalID, input.GlobalIDType)
}

// AddDocumentInvoicerTaxRegistrationInput supplies addDocumentInvoicerTaxRegistration. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentInvoicerTaxRegistrationInput struct {
	// TaxRegType supplies taxRegType.
	TaxRegType string
	// TaxRegId supplies taxRegId.
	TaxRegId string
}

// AddDocumentInvoicerTaxRegistration applies addDocumentInvoicerTaxRegistration to this invoice.
func (b *Builder) AddDocumentInvoicerTaxRegistration(input AddDocumentInvoicerTaxRegistrationInput) *Builder {
	return b.apply("addDocumentInvoicerTaxRegistration", input.TaxRegType, input.TaxRegId)
}

// SetDocumentInvoicerAddressInput supplies setDocumentInvoicerAddress. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentInvoicerAddressInput struct {
	// LineOne supplies lineOne.
	LineOne string
	// LineTwo supplies lineTwo.
	LineTwo string
	// LineThree supplies lineThree.
	LineThree string
	// PostCode supplies postCode.
	PostCode string
	// City supplies city.
	City string
	// Country supplies country.
	Country string
	// SubDivision supplies subDivision.
	SubDivision string
}

// SetDocumentInvoicerAddress applies setDocumentInvoicerAddress to this invoice.
func (b *Builder) SetDocumentInvoicerAddress(input SetDocumentInvoicerAddressInput) *Builder {
	return b.apply("setDocumentInvoicerAddress", input.LineOne, input.LineTwo, input.LineThree, input.PostCode, input.City, input.Country, input.SubDivision)
}

// SetDocumentInvoicerLegalOrganisationInput supplies setDocumentInvoicerLegalOrganisation. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentInvoicerLegalOrganisationInput struct {
	// LegalOrgId supplies legalOrgId.
	LegalOrgId string
	// LegalOrgType supplies legalOrgType.
	LegalOrgType string
	// LegalOrgName supplies legalOrgName.
	LegalOrgName string
}

// SetDocumentInvoicerLegalOrganisation applies setDocumentInvoicerLegalOrganisation to this invoice.
func (b *Builder) SetDocumentInvoicerLegalOrganisation(input SetDocumentInvoicerLegalOrganisationInput) *Builder {
	return b.apply("setDocumentInvoicerLegalOrganisation", input.LegalOrgId, input.LegalOrgType, input.LegalOrgName)
}

// SetDocumentInvoicerContactInput supplies setDocumentInvoicerContact. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentInvoicerContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// SetDocumentInvoicerContact applies setDocumentInvoicerContact to this invoice.
func (b *Builder) SetDocumentInvoicerContact(input SetDocumentInvoicerContactInput) *Builder {
	return b.apply("setDocumentInvoicerContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// AddDocumentInvoicerContactInput supplies addDocumentInvoicerContact. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentInvoicerContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// AddDocumentInvoicerContact applies addDocumentInvoicerContact to this invoice.
func (b *Builder) AddDocumentInvoicerContact(input AddDocumentInvoicerContactInput) *Builder {
	return b.apply("addDocumentInvoicerContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// SetDocumentInvoiceeInput supplies setDocumentInvoicee. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentInvoiceeInput struct {
	// Name supplies name.
	Name string
	// Id supplies id.
	Id string
	// Description supplies description.
	Description string
}

// SetDocumentInvoicee applies setDocumentInvoicee to this invoice.
func (b *Builder) SetDocumentInvoicee(input SetDocumentInvoiceeInput) *Builder {
	return b.apply("setDocumentInvoicee", input.Name, input.Id, input.Description)
}

// AddDocumentInvoiceeId applies addDocumentInvoiceeId to this invoice.
func (b *Builder) AddDocumentInvoiceeId(value string) *Builder {
	return b.apply("addDocumentInvoiceeId", value)
}

// AddDocumentInvoiceeGlobalIdInput supplies addDocumentInvoiceeGlobalId. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentInvoiceeGlobalIdInput struct {
	// GlobalID supplies globalID.
	GlobalID string
	// GlobalIDType supplies globalIDType.
	GlobalIDType string
}

// AddDocumentInvoiceeGlobalId applies addDocumentInvoiceeGlobalId to this invoice.
func (b *Builder) AddDocumentInvoiceeGlobalId(input AddDocumentInvoiceeGlobalIdInput) *Builder {
	return b.apply("addDocumentInvoiceeGlobalId", input.GlobalID, input.GlobalIDType)
}

// AddDocumentInvoiceeTaxRegistrationInput supplies addDocumentInvoiceeTaxRegistration. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentInvoiceeTaxRegistrationInput struct {
	// TaxRegType supplies taxRegType.
	TaxRegType string
	// TaxRegId supplies taxRegId.
	TaxRegId string
}

// AddDocumentInvoiceeTaxRegistration applies addDocumentInvoiceeTaxRegistration to this invoice.
func (b *Builder) AddDocumentInvoiceeTaxRegistration(input AddDocumentInvoiceeTaxRegistrationInput) *Builder {
	return b.apply("addDocumentInvoiceeTaxRegistration", input.TaxRegType, input.TaxRegId)
}

// SetDocumentInvoiceeAddressInput supplies setDocumentInvoiceeAddress. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentInvoiceeAddressInput struct {
	// LineOne supplies lineOne.
	LineOne string
	// LineTwo supplies lineTwo.
	LineTwo string
	// LineThree supplies lineThree.
	LineThree string
	// PostCode supplies postCode.
	PostCode string
	// City supplies city.
	City string
	// Country supplies country.
	Country string
	// SubDivision supplies subDivision.
	SubDivision string
}

// SetDocumentInvoiceeAddress applies setDocumentInvoiceeAddress to this invoice.
func (b *Builder) SetDocumentInvoiceeAddress(input SetDocumentInvoiceeAddressInput) *Builder {
	return b.apply("setDocumentInvoiceeAddress", input.LineOne, input.LineTwo, input.LineThree, input.PostCode, input.City, input.Country, input.SubDivision)
}

// SetDocumentInvoiceeLegalOrganisationInput supplies setDocumentInvoiceeLegalOrganisation. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentInvoiceeLegalOrganisationInput struct {
	// LegalOrgId supplies legalOrgId.
	LegalOrgId string
	// LegalOrgType supplies legalOrgType.
	LegalOrgType string
	// LegalOrgName supplies legalOrgName.
	LegalOrgName string
}

// SetDocumentInvoiceeLegalOrganisation applies setDocumentInvoiceeLegalOrganisation to this invoice.
func (b *Builder) SetDocumentInvoiceeLegalOrganisation(input SetDocumentInvoiceeLegalOrganisationInput) *Builder {
	return b.apply("setDocumentInvoiceeLegalOrganisation", input.LegalOrgId, input.LegalOrgType, input.LegalOrgName)
}

// SetDocumentInvoiceeContactInput supplies setDocumentInvoiceeContact. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentInvoiceeContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// SetDocumentInvoiceeContact applies setDocumentInvoiceeContact to this invoice.
func (b *Builder) SetDocumentInvoiceeContact(input SetDocumentInvoiceeContactInput) *Builder {
	return b.apply("setDocumentInvoiceeContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// AddDocumentInvoiceeContactInput supplies addDocumentInvoiceeContact. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentInvoiceeContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// AddDocumentInvoiceeContact applies addDocumentInvoiceeContact to this invoice.
func (b *Builder) AddDocumentInvoiceeContact(input AddDocumentInvoiceeContactInput) *Builder {
	return b.apply("addDocumentInvoiceeContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// SetDocumentPayeeInput supplies setDocumentPayee. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPayeeInput struct {
	// Name supplies name.
	Name string
	// Id supplies id.
	Id string
	// Description supplies description.
	Description string
}

// SetDocumentPayee applies setDocumentPayee to this invoice.
func (b *Builder) SetDocumentPayee(input SetDocumentPayeeInput) *Builder {
	return b.apply("setDocumentPayee", input.Name, input.Id, input.Description)
}

// AddDocumentPayeeId applies addDocumentPayeeId to this invoice.
func (b *Builder) AddDocumentPayeeId(value string) *Builder {
	return b.apply("addDocumentPayeeId", value)
}

// AddDocumentPayeeGlobalIdInput supplies addDocumentPayeeGlobalId. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPayeeGlobalIdInput struct {
	// GlobalID supplies globalID.
	GlobalID string
	// GlobalIDType supplies globalIDType.
	GlobalIDType string
}

// AddDocumentPayeeGlobalId applies addDocumentPayeeGlobalId to this invoice.
func (b *Builder) AddDocumentPayeeGlobalId(input AddDocumentPayeeGlobalIdInput) *Builder {
	return b.apply("addDocumentPayeeGlobalId", input.GlobalID, input.GlobalIDType)
}

// AddDocumentPayeeTaxRegistrationInput supplies addDocumentPayeeTaxRegistration. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPayeeTaxRegistrationInput struct {
	// TaxRegType supplies taxRegType.
	TaxRegType string
	// TaxRegId supplies taxRegId.
	TaxRegId string
}

// AddDocumentPayeeTaxRegistration applies addDocumentPayeeTaxRegistration to this invoice.
func (b *Builder) AddDocumentPayeeTaxRegistration(input AddDocumentPayeeTaxRegistrationInput) *Builder {
	return b.apply("addDocumentPayeeTaxRegistration", input.TaxRegType, input.TaxRegId)
}

// SetDocumentPayeeAddressInput supplies setDocumentPayeeAddress. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPayeeAddressInput struct {
	// LineOne supplies lineOne.
	LineOne string
	// LineTwo supplies lineTwo.
	LineTwo string
	// LineThree supplies lineThree.
	LineThree string
	// PostCode supplies postCode.
	PostCode string
	// City supplies city.
	City string
	// Country supplies country.
	Country string
	// SubDivision supplies subDivision.
	SubDivision string
}

// SetDocumentPayeeAddress applies setDocumentPayeeAddress to this invoice.
func (b *Builder) SetDocumentPayeeAddress(input SetDocumentPayeeAddressInput) *Builder {
	return b.apply("setDocumentPayeeAddress", input.LineOne, input.LineTwo, input.LineThree, input.PostCode, input.City, input.Country, input.SubDivision)
}

// SetDocumentPayeeLegalOrganisationInput supplies setDocumentPayeeLegalOrganisation. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPayeeLegalOrganisationInput struct {
	// LegalOrgId supplies legalOrgId.
	LegalOrgId string
	// LegalOrgType supplies legalOrgType.
	LegalOrgType string
	// LegalOrgName supplies legalOrgName.
	LegalOrgName string
}

// SetDocumentPayeeLegalOrganisation applies setDocumentPayeeLegalOrganisation to this invoice.
func (b *Builder) SetDocumentPayeeLegalOrganisation(input SetDocumentPayeeLegalOrganisationInput) *Builder {
	return b.apply("setDocumentPayeeLegalOrganisation", input.LegalOrgId, input.LegalOrgType, input.LegalOrgName)
}

// SetDocumentPayeeContactInput supplies setDocumentPayeeContact. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPayeeContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// SetDocumentPayeeContact applies setDocumentPayeeContact to this invoice.
func (b *Builder) SetDocumentPayeeContact(input SetDocumentPayeeContactInput) *Builder {
	return b.apply("setDocumentPayeeContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// AddDocumentPayeeContactInput supplies addDocumentPayeeContact. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPayeeContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// AddDocumentPayeeContact applies addDocumentPayeeContact to this invoice.
func (b *Builder) AddDocumentPayeeContact(input AddDocumentPayeeContactInput) *Builder {
	return b.apply("addDocumentPayeeContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// SetDocumentDeliveryTerms applies setDocumentDeliveryTerms to this invoice.
func (b *Builder) SetDocumentDeliveryTerms(value string) *Builder {
	return b.apply("setDocumentDeliveryTerms", value)
}

// SetDocumentSellerOrderReferencedDocumentInput supplies setDocumentSellerOrderReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentSellerOrderReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// IssueDate supplies issueDate.
	IssueDate string
}

// SetDocumentSellerOrderReferencedDocument applies setDocumentSellerOrderReferencedDocument to this invoice.
func (b *Builder) SetDocumentSellerOrderReferencedDocument(input SetDocumentSellerOrderReferencedDocumentInput) *Builder {
	return b.apply("setDocumentSellerOrderReferencedDocument", input.IssuerAssignedId, input.IssueDate)
}

// SetDocumentBuyerOrderReferencedDocumentInput supplies setDocumentBuyerOrderReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentBuyerOrderReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// IssueDate supplies issueDate.
	IssueDate string
}

// SetDocumentBuyerOrderReferencedDocument applies setDocumentBuyerOrderReferencedDocument to this invoice.
func (b *Builder) SetDocumentBuyerOrderReferencedDocument(input SetDocumentBuyerOrderReferencedDocumentInput) *Builder {
	return b.apply("setDocumentBuyerOrderReferencedDocument", input.IssuerAssignedId, input.IssueDate)
}

// SetDocumentQuotationReferencedDocumentInput supplies setDocumentQuotationReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentQuotationReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// IssueDate supplies issueDate.
	IssueDate string
}

// SetDocumentQuotationReferencedDocument applies setDocumentQuotationReferencedDocument to this invoice.
func (b *Builder) SetDocumentQuotationReferencedDocument(input SetDocumentQuotationReferencedDocumentInput) *Builder {
	return b.apply("setDocumentQuotationReferencedDocument", input.IssuerAssignedId, input.IssueDate)
}

// SetDocumentContractReferencedDocumentInput supplies setDocumentContractReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentContractReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// IssueDate supplies issueDate.
	IssueDate string
}

// SetDocumentContractReferencedDocument applies setDocumentContractReferencedDocument to this invoice.
func (b *Builder) SetDocumentContractReferencedDocument(input SetDocumentContractReferencedDocumentInput) *Builder {
	return b.apply("setDocumentContractReferencedDocument", input.IssuerAssignedId, input.IssueDate)
}

// AddDocumentAdditionalReferencedDocumentInput supplies addDocumentAdditionalReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentAdditionalReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// TypeCode supplies typeCode.
	TypeCode string
	// UriId supplies uriId.
	UriId string
	// Name supplies name.
	Name string
	// RefTypeCode supplies refTypeCode.
	RefTypeCode string
	// IssueDate supplies issueDate.
	IssueDate string
	// BinaryDataFilename supplies binaryDataFilename.
	BinaryDataFilename string
	// Base64EncodedData supplies base64EncodedData.
	Base64EncodedData string
}

// AddDocumentAdditionalReferencedDocument applies addDocumentAdditionalReferencedDocument to this invoice.
func (b *Builder) AddDocumentAdditionalReferencedDocument(input AddDocumentAdditionalReferencedDocumentInput) *Builder {
	return b.apply("addDocumentAdditionalReferencedDocument", input.IssuerAssignedId, input.TypeCode, input.UriId, input.Name, input.RefTypeCode, input.IssueDate, input.BinaryDataFilename, input.Base64EncodedData)
}

// AddDocumentInvoiceSupportingDocumentWithUriInput supplies addDocumentInvoiceSupportingDocumentWithUri. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentInvoiceSupportingDocumentWithUriInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// UriId supplies uriId.
	UriId string
	// Name supplies name.
	Name string
}

// AddDocumentInvoiceSupportingDocumentWithUri applies addDocumentInvoiceSupportingDocumentWithUri to this invoice.
func (b *Builder) AddDocumentInvoiceSupportingDocumentWithUri(input AddDocumentInvoiceSupportingDocumentWithUriInput) *Builder {
	return b.apply("addDocumentInvoiceSupportingDocumentWithUri", input.IssuerAssignedId, input.UriId, input.Name)
}

// AddDocumentTenderOrLotReferenceDocument applies addDocumentTenderOrLotReferenceDocument to this invoice.
func (b *Builder) AddDocumentTenderOrLotReferenceDocument(value string) *Builder {
	return b.apply("addDocumentTenderOrLotReferenceDocument", value)
}

// AddDocumentInvoicedObjectReferenceDocumentInput supplies addDocumentInvoicedObjectReferenceDocument. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentInvoicedObjectReferenceDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// RefTypeCode supplies refTypeCode.
	RefTypeCode string
}

// AddDocumentInvoicedObjectReferenceDocument applies addDocumentInvoicedObjectReferenceDocument to this invoice.
func (b *Builder) AddDocumentInvoicedObjectReferenceDocument(input AddDocumentInvoicedObjectReferenceDocumentInput) *Builder {
	return b.apply("addDocumentInvoicedObjectReferenceDocument", input.IssuerAssignedId, input.RefTypeCode)
}

// AddDocumentInvoiceSupportingDocumentWithBase64DataInput supplies addDocumentInvoiceSupportingDocumentWithBase64Data. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentInvoiceSupportingDocumentWithBase64DataInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// AttachmentFilename supplies attachmentFilename.
	AttachmentFilename string
	// Base64EncodedData supplies base64EncodedData.
	Base64EncodedData string
	// Name supplies name.
	Name string
}

// AddDocumentInvoiceSupportingDocumentWithBase64Data applies addDocumentInvoiceSupportingDocumentWithBase64Data to this invoice.
func (b *Builder) AddDocumentInvoiceSupportingDocumentWithBase64Data(input AddDocumentInvoiceSupportingDocumentWithBase64DataInput) *Builder {
	return b.apply("addDocumentInvoiceSupportingDocumentWithBase64Data", input.IssuerAssignedId, input.AttachmentFilename, input.Base64EncodedData, input.Name)
}

// SetDocumentInvoiceReferencedDocumentInput supplies setDocumentInvoiceReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentInvoiceReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// TypeCode supplies typeCode.
	TypeCode string
	// IssueDate supplies issueDate.
	IssueDate string
}

// SetDocumentInvoiceReferencedDocument applies setDocumentInvoiceReferencedDocument to this invoice.
func (b *Builder) SetDocumentInvoiceReferencedDocument(input SetDocumentInvoiceReferencedDocumentInput) *Builder {
	return b.apply("setDocumentInvoiceReferencedDocument", input.IssuerAssignedId, input.TypeCode, input.IssueDate)
}

// AddDocumentInvoiceReferencedDocumentInput supplies addDocumentInvoiceReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentInvoiceReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// TypeCode supplies typeCode.
	TypeCode string
	// IssueDate supplies issueDate.
	IssueDate string
}

// AddDocumentInvoiceReferencedDocument applies addDocumentInvoiceReferencedDocument to this invoice.
func (b *Builder) AddDocumentInvoiceReferencedDocument(input AddDocumentInvoiceReferencedDocumentInput) *Builder {
	return b.apply("addDocumentInvoiceReferencedDocument", input.IssuerAssignedId, input.TypeCode, input.IssueDate)
}

// SetDocumentProcuringProjectInput supplies setDocumentProcuringProject. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentProcuringProjectInput struct {
	// Id supplies id.
	Id string
	// Name supplies name.
	Name string
}

// SetDocumentProcuringProject applies setDocumentProcuringProject to this invoice.
func (b *Builder) SetDocumentProcuringProject(input SetDocumentProcuringProjectInput) *Builder {
	return b.apply("setDocumentProcuringProject", input.Id, input.Name)
}

// AddDocumentUltimateCustomerOrderReferencedDocumentInput supplies addDocumentUltimateCustomerOrderReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentUltimateCustomerOrderReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// IssueDate supplies issueDate.
	IssueDate string
}

// AddDocumentUltimateCustomerOrderReferencedDocument applies addDocumentUltimateCustomerOrderReferencedDocument to this invoice.
func (b *Builder) AddDocumentUltimateCustomerOrderReferencedDocument(input AddDocumentUltimateCustomerOrderReferencedDocumentInput) *Builder {
	return b.apply("addDocumentUltimateCustomerOrderReferencedDocument", input.IssuerAssignedId, input.IssueDate)
}

// SetDocumentSupplyChainEvent applies setDocumentSupplyChainEvent to this invoice.
func (b *Builder) SetDocumentSupplyChainEvent(value string) *Builder {
	return b.apply("setDocumentSupplyChainEvent", value)
}

// SetDocumentDespatchAdviceReferencedDocumentInput supplies setDocumentDespatchAdviceReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentDespatchAdviceReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// IssueDate supplies issueDate.
	IssueDate string
}

// SetDocumentDespatchAdviceReferencedDocument applies setDocumentDespatchAdviceReferencedDocument to this invoice.
func (b *Builder) SetDocumentDespatchAdviceReferencedDocument(input SetDocumentDespatchAdviceReferencedDocumentInput) *Builder {
	return b.apply("setDocumentDespatchAdviceReferencedDocument", input.IssuerAssignedId, input.IssueDate)
}

// SetDocumentReceivingAdviceReferencedDocumentInput supplies setDocumentReceivingAdviceReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentReceivingAdviceReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// IssueDate supplies issueDate.
	IssueDate string
}

// SetDocumentReceivingAdviceReferencedDocument applies setDocumentReceivingAdviceReferencedDocument to this invoice.
func (b *Builder) SetDocumentReceivingAdviceReferencedDocument(input SetDocumentReceivingAdviceReferencedDocumentInput) *Builder {
	return b.apply("setDocumentReceivingAdviceReferencedDocument", input.IssuerAssignedId, input.IssueDate)
}

// SetDocumentDeliveryNoteReferencedDocumentInput supplies setDocumentDeliveryNoteReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentDeliveryNoteReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// IssueDate supplies issueDate.
	IssueDate string
}

// SetDocumentDeliveryNoteReferencedDocument applies setDocumentDeliveryNoteReferencedDocument to this invoice.
func (b *Builder) SetDocumentDeliveryNoteReferencedDocument(input SetDocumentDeliveryNoteReferencedDocumentInput) *Builder {
	return b.apply("setDocumentDeliveryNoteReferencedDocument", input.IssuerAssignedId, input.IssueDate)
}

// AddDocumentPaymentMeanInput supplies addDocumentPaymentMean. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPaymentMeanInput struct {
	// TypeCode supplies typeCode.
	TypeCode string
	// Information supplies information.
	Information string
	// CardType supplies cardType.
	CardType string
	// CardId supplies cardId.
	CardId string
	// CardHolderName supplies cardHolderName.
	CardHolderName string
	// BuyerIban supplies buyerIban.
	BuyerIban string
	// PayeeIban supplies payeeIban.
	PayeeIban string
	// PayeeAccountName supplies payeeAccountName.
	PayeeAccountName string
	// PayeePropId supplies payeePropId.
	PayeePropId string
	// PayeeBic supplies payeeBic.
	PayeeBic string
}

// AddDocumentPaymentMean applies addDocumentPaymentMean to this invoice.
func (b *Builder) AddDocumentPaymentMean(input AddDocumentPaymentMeanInput) *Builder {
	return b.apply("addDocumentPaymentMean", input.TypeCode, input.Information, input.CardType, input.CardId, input.CardHolderName, input.BuyerIban, input.PayeeIban, input.PayeeAccountName, input.PayeePropId, input.PayeeBic)
}

// AddDocumentPaymentMeanToCreditTransferInput supplies addDocumentPaymentMeanToCreditTransfer. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPaymentMeanToCreditTransferInput struct {
	// PayeeIban supplies payeeIban.
	PayeeIban string
	// PayeeAccountName supplies payeeAccountName.
	PayeeAccountName string
	// PayeePropId supplies payeePropId.
	PayeePropId string
	// PayeeBic supplies payeeBic.
	PayeeBic string
	// PaymentReference supplies paymentReference.
	PaymentReference string
}

// AddDocumentPaymentMeanToCreditTransfer applies addDocumentPaymentMeanToCreditTransfer to this invoice.
func (b *Builder) AddDocumentPaymentMeanToCreditTransfer(input AddDocumentPaymentMeanToCreditTransferInput) *Builder {
	return b.apply("addDocumentPaymentMeanToCreditTransfer", input.PayeeIban, input.PayeeAccountName, input.PayeePropId, input.PayeeBic, input.PaymentReference)
}

// AddDocumentPaymentMeanToCreditTransferNonSepaInput supplies addDocumentPaymentMeanToCreditTransferNonSepa. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPaymentMeanToCreditTransferNonSepaInput struct {
	// PayeeIban supplies payeeIban.
	PayeeIban string
	// PayeeAccountName supplies payeeAccountName.
	PayeeAccountName string
	// PayeePropId supplies payeePropId.
	PayeePropId string
	// PayeeBic supplies payeeBic.
	PayeeBic string
	// PaymentReference supplies paymentReference.
	PaymentReference string
}

// AddDocumentPaymentMeanToCreditTransferNonSepa applies addDocumentPaymentMeanToCreditTransferNonSepa to this invoice.
func (b *Builder) AddDocumentPaymentMeanToCreditTransferNonSepa(input AddDocumentPaymentMeanToCreditTransferNonSepaInput) *Builder {
	return b.apply("addDocumentPaymentMeanToCreditTransferNonSepa", input.PayeeIban, input.PayeeAccountName, input.PayeePropId, input.PayeeBic, input.PaymentReference)
}

// AddDocumentPaymentMeanToDirectDebitInput supplies addDocumentPaymentMeanToDirectDebit. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPaymentMeanToDirectDebitInput struct {
	// BuyerIban supplies buyerIban.
	BuyerIban string
	// CreditorReferenceID supplies creditorReferenceID.
	CreditorReferenceID string
}

// AddDocumentPaymentMeanToDirectDebit applies addDocumentPaymentMeanToDirectDebit to this invoice.
func (b *Builder) AddDocumentPaymentMeanToDirectDebit(input AddDocumentPaymentMeanToDirectDebitInput) *Builder {
	return b.apply("addDocumentPaymentMeanToDirectDebit", input.BuyerIban, input.CreditorReferenceID)
}

// AddDocumentPaymentMeanToDirectDebitNonSepaInput supplies addDocumentPaymentMeanToDirectDebitNonSepa. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPaymentMeanToDirectDebitNonSepaInput struct {
	// BuyerIban supplies buyerIban.
	BuyerIban string
	// CreditorReferenceID supplies creditorReferenceID.
	CreditorReferenceID string
}

// AddDocumentPaymentMeanToDirectDebitNonSepa applies addDocumentPaymentMeanToDirectDebitNonSepa to this invoice.
func (b *Builder) AddDocumentPaymentMeanToDirectDebitNonSepa(input AddDocumentPaymentMeanToDirectDebitNonSepaInput) *Builder {
	return b.apply("addDocumentPaymentMeanToDirectDebitNonSepa", input.BuyerIban, input.CreditorReferenceID)
}

// AddDocumentPaymentMeanToPaymentCardInput supplies addDocumentPaymentMeanToPaymentCard. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPaymentMeanToPaymentCardInput struct {
	// CardType supplies cardType.
	CardType string
	// CardId supplies cardId.
	CardId string
	// CardHolderName supplies cardHolderName.
	CardHolderName string
}

// AddDocumentPaymentMeanToPaymentCard applies addDocumentPaymentMeanToPaymentCard to this invoice.
func (b *Builder) AddDocumentPaymentMeanToPaymentCard(input AddDocumentPaymentMeanToPaymentCardInput) *Builder {
	return b.apply("addDocumentPaymentMeanToPaymentCard", input.CardType, input.CardId, input.CardHolderName)
}

// AddDocumentTaxInput supplies addDocumentTax. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentTaxInput struct {
	// CategoryCode supplies categoryCode.
	CategoryCode string
	// TypeCode supplies typeCode.
	TypeCode string
	// BasisAmount supplies basisAmount.
	BasisAmount string
	// CalculatedAmount supplies calculatedAmount.
	CalculatedAmount string
	// RateApplicablePercent supplies rateApplicablePercent.
	RateApplicablePercent string
	// ExemptionReason supplies exemptionReason.
	ExemptionReason string
	// ExemptionReasonCode supplies exemptionReasonCode.
	ExemptionReasonCode string
	// LineTotalBasisAmount supplies lineTotalBasisAmount.
	LineTotalBasisAmount string
	// AllowanceChargeBasisAmount supplies allowanceChargeBasisAmount.
	AllowanceChargeBasisAmount string
	// TaxPointDate supplies taxPointDate.
	TaxPointDate string
	// DueDateTypeCode supplies dueDateTypeCode.
	DueDateTypeCode string
}

// AddDocumentTax applies addDocumentTax to this invoice.
func (b *Builder) AddDocumentTax(input AddDocumentTaxInput) *Builder {
	return b.apply("addDocumentTax", input.CategoryCode, input.TypeCode, input.BasisAmount, input.CalculatedAmount, input.RateApplicablePercent, input.ExemptionReason, input.ExemptionReasonCode, input.LineTotalBasisAmount, input.AllowanceChargeBasisAmount, input.TaxPointDate, input.DueDateTypeCode)
}

// AddDocumentTaxSimpleInput supplies addDocumentTaxSimple. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentTaxSimpleInput struct {
	// CategoryCode supplies categoryCode.
	CategoryCode string
	// TypeCode supplies typeCode.
	TypeCode string
	// BasisAmount supplies basisAmount.
	BasisAmount string
	// CalculatedAmount supplies calculatedAmount.
	CalculatedAmount string
	// RateApplicablePercent supplies rateApplicablePercent.
	RateApplicablePercent string
}

// AddDocumentTaxSimple applies addDocumentTaxSimple to this invoice.
func (b *Builder) AddDocumentTaxSimple(input AddDocumentTaxSimpleInput) *Builder {
	return b.apply("addDocumentTaxSimple", input.CategoryCode, input.TypeCode, input.BasisAmount, input.CalculatedAmount, input.RateApplicablePercent)
}

// SetDocumentBillingPeriodInput supplies setDocumentBillingPeriod. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentBillingPeriodInput struct {
	// StartDate supplies startDate.
	StartDate string
	// EndDate supplies endDate.
	EndDate string
	// Description supplies description.
	Description string
}

// SetDocumentBillingPeriod applies setDocumentBillingPeriod to this invoice.
func (b *Builder) SetDocumentBillingPeriod(input SetDocumentBillingPeriodInput) *Builder {
	return b.apply("setDocumentBillingPeriod", input.StartDate, input.EndDate, input.Description)
}

// AddDocumentAllowanceChargeInput supplies addDocumentAllowanceCharge. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentAllowanceChargeInput struct {
	// ActualAmount supplies actualAmount.
	ActualAmount string
	// IsCharge supplies isCharge.
	IsCharge bool
	// TaxCategoryCode supplies taxCategoryCode.
	TaxCategoryCode string
	// TaxTypeCode supplies taxTypeCode.
	TaxTypeCode string
	// RateApplicablePercent supplies rateApplicablePercent.
	RateApplicablePercent string
	// Sequence supplies sequence.
	Sequence string
	// CalculationPercent supplies calculationPercent.
	CalculationPercent string
	// BasisAmount supplies basisAmount.
	BasisAmount string
	// BasisQuantity supplies basisQuantity.
	BasisQuantity string
	// BasisQuantityUnitCode supplies basisQuantityUnitCode.
	BasisQuantityUnitCode string
	// ReasonCode supplies reasonCode.
	ReasonCode string
	// Reason supplies reason.
	Reason string
}

// AddDocumentAllowanceCharge applies addDocumentAllowanceCharge to this invoice.
func (b *Builder) AddDocumentAllowanceCharge(input AddDocumentAllowanceChargeInput) *Builder {
	return b.apply("addDocumentAllowanceCharge", input.ActualAmount, strconv.FormatBool(input.IsCharge), input.TaxCategoryCode, input.TaxTypeCode, input.RateApplicablePercent, input.Sequence, input.CalculationPercent, input.BasisAmount, input.BasisQuantity, input.BasisQuantityUnitCode, input.ReasonCode, input.Reason)
}

// AddDocumentPaymentTermInput supplies addDocumentPaymentTerm. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPaymentTermInput struct {
	// Description supplies description.
	Description string
	// DueDate supplies dueDate.
	DueDate string
	// DirectDebitMandateID supplies directDebitMandateID.
	DirectDebitMandateID string
	// PartialPaymentAmount supplies partialPaymentAmount.
	PartialPaymentAmount string
}

// AddDocumentPaymentTerm applies addDocumentPaymentTerm to this invoice.
func (b *Builder) AddDocumentPaymentTerm(input AddDocumentPaymentTermInput) *Builder {
	return b.apply("addDocumentPaymentTerm", input.Description, input.DueDate, input.DirectDebitMandateID, input.PartialPaymentAmount)
}

// AddDiscountTermsToPaymentTermsInput supplies addDiscountTermsToPaymentTerms. Use decimal strings and YYYY-MM-DD dates.
type AddDiscountTermsToPaymentTermsInput struct {
	// CalculationPercent supplies calculationPercent.
	CalculationPercent string
	// BasisDateTime supplies basisDateTime.
	BasisDateTime string
	// BasisPeriodMeasureValue supplies basisPeriodMeasureValue.
	BasisPeriodMeasureValue string
	// BasisPeriodMeasureUnitCode supplies basisPeriodMeasureUnitCode.
	BasisPeriodMeasureUnitCode string
	// BasisAmount supplies basisAmount.
	BasisAmount string
	// ActualDiscountAmount supplies actualDiscountAmount.
	ActualDiscountAmount string
}

// AddDiscountTermsToPaymentTerms applies addDiscountTermsToPaymentTerms to this invoice.
func (b *Builder) AddDiscountTermsToPaymentTerms(input AddDiscountTermsToPaymentTermsInput) *Builder {
	return b.apply("addDiscountTermsToPaymentTerms", input.CalculationPercent, input.BasisDateTime, input.BasisPeriodMeasureValue, input.BasisPeriodMeasureUnitCode, input.BasisAmount, input.ActualDiscountAmount)
}

// AddPenaltyTermsToPaymentTermsInput supplies addPenaltyTermsToPaymentTerms. Use decimal strings and YYYY-MM-DD dates.
type AddPenaltyTermsToPaymentTermsInput struct {
	// CalculationPercent supplies calculationPercent.
	CalculationPercent string
	// BasisDateTime supplies basisDateTime.
	BasisDateTime string
	// BasisPeriodMeasureValue supplies basisPeriodMeasureValue.
	BasisPeriodMeasureValue string
	// BasisPeriodMeasureUnitCode supplies basisPeriodMeasureUnitCode.
	BasisPeriodMeasureUnitCode string
	// BasisAmount supplies basisAmount.
	BasisAmount string
	// ActualPenaltyAmount supplies actualPenaltyAmount.
	ActualPenaltyAmount string
}

// AddPenaltyTermsToPaymentTerms applies addPenaltyTermsToPaymentTerms to this invoice.
func (b *Builder) AddPenaltyTermsToPaymentTerms(input AddPenaltyTermsToPaymentTermsInput) *Builder {
	return b.apply("addPenaltyTermsToPaymentTerms", input.CalculationPercent, input.BasisDateTime, input.BasisPeriodMeasureValue, input.BasisPeriodMeasureUnitCode, input.BasisAmount, input.ActualPenaltyAmount)
}

// AddDocumentReceivableSpecifiedTradeAccountingAccountInput supplies addDocumentReceivableSpecifiedTradeAccountingAccount. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentReceivableSpecifiedTradeAccountingAccountInput struct {
	// Id supplies id.
	Id string
	// TypeCode supplies typeCode.
	TypeCode string
}

// AddDocumentReceivableSpecifiedTradeAccountingAccount applies addDocumentReceivableSpecifiedTradeAccountingAccount to this invoice.
func (b *Builder) AddDocumentReceivableSpecifiedTradeAccountingAccount(input AddDocumentReceivableSpecifiedTradeAccountingAccountInput) *Builder {
	return b.apply("addDocumentReceivableSpecifiedTradeAccountingAccount", input.Id, input.TypeCode)
}

// InitDocumentSummation applies initDocumentSummation to this invoice.
func (b *Builder) InitDocumentSummation() *Builder { return b.apply("initDocumentSummation") }

// SetDocumentSummationInput supplies setDocumentSummation. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentSummationInput struct {
	// GrandTotalAmount supplies grandTotalAmount.
	GrandTotalAmount string
	// DuePayableAmount supplies duePayableAmount.
	DuePayableAmount string
	// LineTotalAmount supplies lineTotalAmount.
	LineTotalAmount string
	// ChargeTotalAmount supplies chargeTotalAmount.
	ChargeTotalAmount string
	// AllowanceTotalAmount supplies allowanceTotalAmount.
	AllowanceTotalAmount string
	// TaxBasisTotalAmount supplies taxBasisTotalAmount.
	TaxBasisTotalAmount string
	// TaxTotalAmount supplies taxTotalAmount.
	TaxTotalAmount string
	// RoundingAmount supplies roundingAmount.
	RoundingAmount string
	// TotalPrepaidAmount supplies totalPrepaidAmount.
	TotalPrepaidAmount string
}

// SetDocumentSummation applies setDocumentSummation to this invoice.
func (b *Builder) SetDocumentSummation(input SetDocumentSummationInput) *Builder {
	return b.apply("setDocumentSummation", input.GrandTotalAmount, input.DuePayableAmount, input.LineTotalAmount, input.ChargeTotalAmount, input.AllowanceTotalAmount, input.TaxBasisTotalAmount, input.TaxTotalAmount, input.RoundingAmount, input.TotalPrepaidAmount)
}

// AddNewPositionInput supplies addNewPosition. Use decimal strings and YYYY-MM-DD dates.
type AddNewPositionInput struct {
	// Lineid supplies lineid.
	Lineid string
	// LineStatusCode supplies lineStatusCode.
	LineStatusCode string
	// LineStatusReasonCode supplies lineStatusReasonCode.
	LineStatusReasonCode string
}

// AddNewPosition applies addNewPosition to this invoice.
func (b *Builder) AddNewPosition(input AddNewPositionInput) *Builder {
	return b.apply("addNewPosition", input.Lineid, input.LineStatusCode, input.LineStatusReasonCode)
}

// AddNewTextPositionInput supplies addNewTextPosition. Use decimal strings and YYYY-MM-DD dates.
type AddNewTextPositionInput struct {
	// Lineid supplies lineid.
	Lineid string
	// LineStatusCode supplies lineStatusCode.
	LineStatusCode string
	// LineStatusReasonCode supplies lineStatusReasonCode.
	LineStatusReasonCode string
}

// AddNewTextPosition applies addNewTextPosition to this invoice.
func (b *Builder) AddNewTextPosition(input AddNewTextPositionInput) *Builder {
	return b.apply("addNewTextPosition", input.Lineid, input.LineStatusCode, input.LineStatusReasonCode)
}

// SetDocumentPositionNoteInput supplies setDocumentPositionNote. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionNoteInput struct {
	// Content supplies content.
	Content string
	// ContentCode supplies contentCode.
	ContentCode string
	// SubjectCode supplies subjectCode.
	SubjectCode string
}

// SetDocumentPositionNote applies setDocumentPositionNote to this invoice.
func (b *Builder) SetDocumentPositionNote(input SetDocumentPositionNoteInput) *Builder {
	return b.apply("setDocumentPositionNote", input.Content, input.ContentCode, input.SubjectCode)
}

// SetDocumentPositionProductDetailsInput supplies setDocumentPositionProductDetails. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionProductDetailsInput struct {
	// Name supplies name.
	Name string
	// Description supplies description.
	Description string
	// SellerAssignedID supplies sellerAssignedID.
	SellerAssignedID string
	// BuyerAssignedID supplies buyerAssignedID.
	BuyerAssignedID string
	// GlobalIDType supplies globalIDType.
	GlobalIDType string
	// GlobalID supplies globalID.
	GlobalID string
	// IndustryAssignedID supplies industryAssignedID.
	IndustryAssignedID string
	// ModelID supplies modelID.
	ModelID string
	// BatchID supplies batchID.
	BatchID string
	// BrandName supplies brandName.
	BrandName string
	// ModelName supplies modelName.
	ModelName string
}

// SetDocumentPositionProductDetails applies setDocumentPositionProductDetails to this invoice.
func (b *Builder) SetDocumentPositionProductDetails(input SetDocumentPositionProductDetailsInput) *Builder {
	return b.apply("setDocumentPositionProductDetails", input.Name, input.Description, input.SellerAssignedID, input.BuyerAssignedID, input.GlobalIDType, input.GlobalID, input.IndustryAssignedID, input.ModelID, input.BatchID, input.BrandName, input.ModelName)
}

// AddDocumentPositionProductCharacteristicInput supplies addDocumentPositionProductCharacteristic. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPositionProductCharacteristicInput struct {
	// Description supplies description.
	Description string
	// Value supplies value.
	Value string
	// TypeCode supplies typeCode.
	TypeCode string
	// ValueMeasure supplies valueMeasure.
	ValueMeasure string
	// ValueMeasureUnitCode supplies valueMeasureUnitCode.
	ValueMeasureUnitCode string
}

// AddDocumentPositionProductCharacteristic applies addDocumentPositionProductCharacteristic to this invoice.
func (b *Builder) AddDocumentPositionProductCharacteristic(input AddDocumentPositionProductCharacteristicInput) *Builder {
	return b.apply("addDocumentPositionProductCharacteristic", input.Description, input.Value, input.TypeCode, input.ValueMeasure, input.ValueMeasureUnitCode)
}

// AddDocumentPositionProductClassificationInput supplies addDocumentPositionProductClassification. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPositionProductClassificationInput struct {
	// ClassCode supplies classCode.
	ClassCode string
	// ClassName supplies className.
	ClassName string
	// ListId supplies listId.
	ListId string
	// ListVersionId supplies listVersionId.
	ListVersionId string
}

// AddDocumentPositionProductClassification applies addDocumentPositionProductClassification to this invoice.
func (b *Builder) AddDocumentPositionProductClassification(input AddDocumentPositionProductClassificationInput) *Builder {
	return b.apply("addDocumentPositionProductClassification", input.ClassCode, input.ClassName, input.ListId, input.ListVersionId)
}

// AddDocumentPositionReferencedProductInput supplies addDocumentPositionReferencedProduct. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPositionReferencedProductInput struct {
	// Name supplies name.
	Name string
	// Description supplies description.
	Description string
	// SellerAssignedID supplies sellerAssignedID.
	SellerAssignedID string
	// BuyerAssignedID supplies buyerAssignedID.
	BuyerAssignedID string
	// GlobalID supplies globalID.
	GlobalID string
	// GlobalIDType supplies globalIDType.
	GlobalIDType string
	// UnitQuantity supplies unitQuantity.
	UnitQuantity string
	// UnitCode supplies unitCode.
	UnitCode string
	// IndustryAssignedID supplies industryAssignedID.
	IndustryAssignedID string
}

// AddDocumentPositionReferencedProduct applies addDocumentPositionReferencedProduct to this invoice.
func (b *Builder) AddDocumentPositionReferencedProduct(input AddDocumentPositionReferencedProductInput) *Builder {
	return b.apply("addDocumentPositionReferencedProduct", input.Name, input.Description, input.SellerAssignedID, input.BuyerAssignedID, input.GlobalID, input.GlobalIDType, input.UnitQuantity, input.UnitCode, input.IndustryAssignedID)
}

// SetDocumentPositionProductOriginTradeCountry applies setDocumentPositionProductOriginTradeCountry to this invoice.
func (b *Builder) SetDocumentPositionProductOriginTradeCountry(value string) *Builder {
	return b.apply("setDocumentPositionProductOriginTradeCountry", value)
}

// SetDocumentPositionSellerOrderReferencedDocumentInput supplies setDocumentPositionSellerOrderReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionSellerOrderReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// LineId supplies lineId.
	LineId string
	// IssueDate supplies issueDate.
	IssueDate string
}

// SetDocumentPositionSellerOrderReferencedDocument applies setDocumentPositionSellerOrderReferencedDocument to this invoice.
func (b *Builder) SetDocumentPositionSellerOrderReferencedDocument(input SetDocumentPositionSellerOrderReferencedDocumentInput) *Builder {
	return b.apply("setDocumentPositionSellerOrderReferencedDocument", input.IssuerAssignedId, input.LineId, input.IssueDate)
}

// SetDocumentPositionBuyerOrderReferencedDocumentInput supplies setDocumentPositionBuyerOrderReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionBuyerOrderReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// LineId supplies lineId.
	LineId string
	// IssueDate supplies issueDate.
	IssueDate string
}

// SetDocumentPositionBuyerOrderReferencedDocument applies setDocumentPositionBuyerOrderReferencedDocument to this invoice.
func (b *Builder) SetDocumentPositionBuyerOrderReferencedDocument(input SetDocumentPositionBuyerOrderReferencedDocumentInput) *Builder {
	return b.apply("setDocumentPositionBuyerOrderReferencedDocument", input.IssuerAssignedId, input.LineId, input.IssueDate)
}

// SetDocumentPositionQuotationReferencedDocumentInput supplies setDocumentPositionQuotationReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionQuotationReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// LineId supplies lineId.
	LineId string
	// IssueDate supplies issueDate.
	IssueDate string
}

// SetDocumentPositionQuotationReferencedDocument applies setDocumentPositionQuotationReferencedDocument to this invoice.
func (b *Builder) SetDocumentPositionQuotationReferencedDocument(input SetDocumentPositionQuotationReferencedDocumentInput) *Builder {
	return b.apply("setDocumentPositionQuotationReferencedDocument", input.IssuerAssignedId, input.LineId, input.IssueDate)
}

// SetDocumentPositionContractReferencedDocumentInput supplies setDocumentPositionContractReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionContractReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// LineId supplies lineId.
	LineId string
	// IssueDate supplies issueDate.
	IssueDate string
}

// SetDocumentPositionContractReferencedDocument applies setDocumentPositionContractReferencedDocument to this invoice.
func (b *Builder) SetDocumentPositionContractReferencedDocument(input SetDocumentPositionContractReferencedDocumentInput) *Builder {
	return b.apply("setDocumentPositionContractReferencedDocument", input.IssuerAssignedId, input.LineId, input.IssueDate)
}

// AddDocumentPositionAdditionalReferencedDocumentInput supplies addDocumentPositionAdditionalReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPositionAdditionalReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// TypeCode supplies typeCode.
	TypeCode string
	// UriId supplies uriId.
	UriId string
	// LineId supplies lineId.
	LineId string
	// Name supplies name.
	Name string
	// RefTypeCode supplies refTypeCode.
	RefTypeCode string
	// IssueDate supplies issueDate.
	IssueDate string
	// BinaryDataFilename supplies binaryDataFilename.
	BinaryDataFilename string
}

// AddDocumentPositionAdditionalReferencedDocument applies addDocumentPositionAdditionalReferencedDocument to this invoice.
func (b *Builder) AddDocumentPositionAdditionalReferencedDocument(input AddDocumentPositionAdditionalReferencedDocumentInput) *Builder {
	return b.apply("addDocumentPositionAdditionalReferencedDocument", input.IssuerAssignedId, input.TypeCode, input.UriId, input.LineId, input.Name, input.RefTypeCode, input.IssueDate, input.BinaryDataFilename)
}

// AddDocumentPositionUltimateCustomerOrderReferencedDocumentInput supplies addDocumentPositionUltimateCustomerOrderReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPositionUltimateCustomerOrderReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// LineId supplies lineId.
	LineId string
	// IssueDate supplies issueDate.
	IssueDate string
}

// AddDocumentPositionUltimateCustomerOrderReferencedDocument applies addDocumentPositionUltimateCustomerOrderReferencedDocument to this invoice.
func (b *Builder) AddDocumentPositionUltimateCustomerOrderReferencedDocument(input AddDocumentPositionUltimateCustomerOrderReferencedDocumentInput) *Builder {
	return b.apply("addDocumentPositionUltimateCustomerOrderReferencedDocument", input.IssuerAssignedId, input.LineId, input.IssueDate)
}

// SetDocumentPositionGrossPriceInput supplies setDocumentPositionGrossPrice. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionGrossPriceInput struct {
	// Amount supplies amount.
	Amount string
	// BasisQuantity supplies basisQuantity.
	BasisQuantity string
	// BasisQuantityUnitCode supplies basisQuantityUnitCode.
	BasisQuantityUnitCode string
}

// SetDocumentPositionGrossPrice applies setDocumentPositionGrossPrice to this invoice.
func (b *Builder) SetDocumentPositionGrossPrice(input SetDocumentPositionGrossPriceInput) *Builder {
	return b.apply("setDocumentPositionGrossPrice", input.Amount, input.BasisQuantity, input.BasisQuantityUnitCode)
}

// AddDocumentPositionGrossPriceAllowanceChargeInput supplies addDocumentPositionGrossPriceAllowanceCharge. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPositionGrossPriceAllowanceChargeInput struct {
	// ActualAmount supplies actualAmount.
	ActualAmount string
	// IsCharge supplies isCharge.
	IsCharge bool
	// CalculationPercent supplies calculationPercent.
	CalculationPercent string
	// BasisAmount supplies basisAmount.
	BasisAmount string
	// Reason supplies reason.
	Reason string
	// TaxTypeCode supplies taxTypeCode.
	TaxTypeCode string
	// TaxCategoryCode supplies taxCategoryCode.
	TaxCategoryCode string
	// RateApplicablePercent supplies rateApplicablePercent.
	RateApplicablePercent string
	// Sequence supplies sequence.
	Sequence string
	// BasisQuantity supplies basisQuantity.
	BasisQuantity string
	// BasisQuantityUnitCode supplies basisQuantityUnitCode.
	BasisQuantityUnitCode string
	// ReasonCode supplies reasonCode.
	ReasonCode string
}

// AddDocumentPositionGrossPriceAllowanceCharge applies addDocumentPositionGrossPriceAllowanceCharge to this invoice.
func (b *Builder) AddDocumentPositionGrossPriceAllowanceCharge(input AddDocumentPositionGrossPriceAllowanceChargeInput) *Builder {
	return b.apply("addDocumentPositionGrossPriceAllowanceCharge", input.ActualAmount, strconv.FormatBool(input.IsCharge), input.CalculationPercent, input.BasisAmount, input.Reason, input.TaxTypeCode, input.TaxCategoryCode, input.RateApplicablePercent, input.Sequence, input.BasisQuantity, input.BasisQuantityUnitCode, input.ReasonCode)
}

// SetDocumentPositionNetPriceInput supplies setDocumentPositionNetPrice. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionNetPriceInput struct {
	// Amount supplies amount.
	Amount string
	// BasisQuantity supplies basisQuantity.
	BasisQuantity string
	// BasisQuantityUnitCode supplies basisQuantityUnitCode.
	BasisQuantityUnitCode string
}

// SetDocumentPositionNetPrice applies setDocumentPositionNetPrice to this invoice.
func (b *Builder) SetDocumentPositionNetPrice(input SetDocumentPositionNetPriceInput) *Builder {
	return b.apply("setDocumentPositionNetPrice", input.Amount, input.BasisQuantity, input.BasisQuantityUnitCode)
}

// SetDocumentPositionNetPriceTaxInput supplies setDocumentPositionNetPriceTax. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionNetPriceTaxInput struct {
	// CategoryCode supplies categoryCode.
	CategoryCode string
	// TypeCode supplies typeCode.
	TypeCode string
	// RateApplicablePercent supplies rateApplicablePercent.
	RateApplicablePercent string
	// CalculatedAmount supplies calculatedAmount.
	CalculatedAmount string
	// ExemptionReason supplies exemptionReason.
	ExemptionReason string
	// ExemptionReasonCode supplies exemptionReasonCode.
	ExemptionReasonCode string
}

// SetDocumentPositionNetPriceTax applies setDocumentPositionNetPriceTax to this invoice.
func (b *Builder) SetDocumentPositionNetPriceTax(input SetDocumentPositionNetPriceTaxInput) *Builder {
	return b.apply("setDocumentPositionNetPriceTax", input.CategoryCode, input.TypeCode, input.RateApplicablePercent, input.CalculatedAmount, input.ExemptionReason, input.ExemptionReasonCode)
}

// SetDocumentPositionQuantityInput supplies setDocumentPositionQuantity. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionQuantityInput struct {
	// BilledQuantity supplies billedQuantity.
	BilledQuantity string
	// BilledQuantityUnitCode supplies billedQuantityUnitCode.
	BilledQuantityUnitCode string
	// ChargeFreeQuantity supplies chargeFreeQuantity.
	ChargeFreeQuantity string
	// ChargeFreeQuantityUnitCpde supplies chargeFreeQuantityUnitCpde.
	ChargeFreeQuantityUnitCpde string
	// PackageQuantity supplies packageQuantity.
	PackageQuantity string
	// PackageQuantityUnitCode supplies packageQuantityUnitCode.
	PackageQuantityUnitCode string
}

// SetDocumentPositionQuantity applies setDocumentPositionQuantity to this invoice.
func (b *Builder) SetDocumentPositionQuantity(input SetDocumentPositionQuantityInput) *Builder {
	return b.apply("setDocumentPositionQuantity", input.BilledQuantity, input.BilledQuantityUnitCode, input.ChargeFreeQuantity, input.ChargeFreeQuantityUnitCpde, input.PackageQuantity, input.PackageQuantityUnitCode)
}

// SetDocumentPositionShipToInput supplies setDocumentPositionShipTo. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionShipToInput struct {
	// Name supplies name.
	Name string
	// Id supplies id.
	Id string
	// Description supplies description.
	Description string
}

// SetDocumentPositionShipTo applies setDocumentPositionShipTo to this invoice.
func (b *Builder) SetDocumentPositionShipTo(input SetDocumentPositionShipToInput) *Builder {
	return b.apply("setDocumentPositionShipTo", input.Name, input.Id, input.Description)
}

// AddDocumentPositionShipToGlobalIdInput supplies addDocumentPositionShipToGlobalId. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPositionShipToGlobalIdInput struct {
	// GlobalID supplies globalID.
	GlobalID string
	// GlobalIDType supplies globalIDType.
	GlobalIDType string
}

// AddDocumentPositionShipToGlobalId applies addDocumentPositionShipToGlobalId to this invoice.
func (b *Builder) AddDocumentPositionShipToGlobalId(input AddDocumentPositionShipToGlobalIdInput) *Builder {
	return b.apply("addDocumentPositionShipToGlobalId", input.GlobalID, input.GlobalIDType)
}

// AddDocumentPositionShipToTaxRegistrationInput supplies addDocumentPositionShipToTaxRegistration. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPositionShipToTaxRegistrationInput struct {
	// TaxRegType supplies taxRegType.
	TaxRegType string
	// TaxRegId supplies taxRegId.
	TaxRegId string
}

// AddDocumentPositionShipToTaxRegistration applies addDocumentPositionShipToTaxRegistration to this invoice.
func (b *Builder) AddDocumentPositionShipToTaxRegistration(input AddDocumentPositionShipToTaxRegistrationInput) *Builder {
	return b.apply("addDocumentPositionShipToTaxRegistration", input.TaxRegType, input.TaxRegId)
}

// SetDocumentPositionShipToAddressInput supplies setDocumentPositionShipToAddress. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionShipToAddressInput struct {
	// LineOne supplies lineOne.
	LineOne string
	// LineTwo supplies lineTwo.
	LineTwo string
	// LineThree supplies lineThree.
	LineThree string
	// PostCode supplies postCode.
	PostCode string
	// City supplies city.
	City string
	// Country supplies country.
	Country string
	// SubDivision supplies subDivision.
	SubDivision string
}

// SetDocumentPositionShipToAddress applies setDocumentPositionShipToAddress to this invoice.
func (b *Builder) SetDocumentPositionShipToAddress(input SetDocumentPositionShipToAddressInput) *Builder {
	return b.apply("setDocumentPositionShipToAddress", input.LineOne, input.LineTwo, input.LineThree, input.PostCode, input.City, input.Country, input.SubDivision)
}

// SetDocumentPositionShipToLegalOrganisationInput supplies setDocumentPositionShipToLegalOrganisation. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionShipToLegalOrganisationInput struct {
	// LegalOrgId supplies legalOrgId.
	LegalOrgId string
	// LegalOrgType supplies legalOrgType.
	LegalOrgType string
	// LegalOrgName supplies legalOrgName.
	LegalOrgName string
}

// SetDocumentPositionShipToLegalOrganisation applies setDocumentPositionShipToLegalOrganisation to this invoice.
func (b *Builder) SetDocumentPositionShipToLegalOrganisation(input SetDocumentPositionShipToLegalOrganisationInput) *Builder {
	return b.apply("setDocumentPositionShipToLegalOrganisation", input.LegalOrgId, input.LegalOrgType, input.LegalOrgName)
}

// SetDocumentPositionShipToContactInput supplies setDocumentPositionShipToContact. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionShipToContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// SetDocumentPositionShipToContact applies setDocumentPositionShipToContact to this invoice.
func (b *Builder) SetDocumentPositionShipToContact(input SetDocumentPositionShipToContactInput) *Builder {
	return b.apply("setDocumentPositionShipToContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// AddDocumentPositionShipToContactInput supplies addDocumentPositionShipToContact. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPositionShipToContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// AddDocumentPositionShipToContact applies addDocumentPositionShipToContact to this invoice.
func (b *Builder) AddDocumentPositionShipToContact(input AddDocumentPositionShipToContactInput) *Builder {
	return b.apply("addDocumentPositionShipToContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// SetDocumentPositionUltimateShipToInput supplies setDocumentPositionUltimateShipTo. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionUltimateShipToInput struct {
	// Name supplies name.
	Name string
	// Id supplies id.
	Id string
	// Description supplies description.
	Description string
}

// SetDocumentPositionUltimateShipTo applies setDocumentPositionUltimateShipTo to this invoice.
func (b *Builder) SetDocumentPositionUltimateShipTo(input SetDocumentPositionUltimateShipToInput) *Builder {
	return b.apply("setDocumentPositionUltimateShipTo", input.Name, input.Id, input.Description)
}

// AddDocumentPositionUltimateShipToGlobalIdInput supplies addDocumentPositionUltimateShipToGlobalId. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPositionUltimateShipToGlobalIdInput struct {
	// GlobalID supplies globalID.
	GlobalID string
	// GlobalIDType supplies globalIDType.
	GlobalIDType string
}

// AddDocumentPositionUltimateShipToGlobalId applies addDocumentPositionUltimateShipToGlobalId to this invoice.
func (b *Builder) AddDocumentPositionUltimateShipToGlobalId(input AddDocumentPositionUltimateShipToGlobalIdInput) *Builder {
	return b.apply("addDocumentPositionUltimateShipToGlobalId", input.GlobalID, input.GlobalIDType)
}

// AddDocumentPositionUltimateShipToTaxRegistrationInput supplies addDocumentPositionUltimateShipToTaxRegistration. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPositionUltimateShipToTaxRegistrationInput struct {
	// TaxRegType supplies taxRegType.
	TaxRegType string
	// TaxRegId supplies taxRegId.
	TaxRegId string
}

// AddDocumentPositionUltimateShipToTaxRegistration applies addDocumentPositionUltimateShipToTaxRegistration to this invoice.
func (b *Builder) AddDocumentPositionUltimateShipToTaxRegistration(input AddDocumentPositionUltimateShipToTaxRegistrationInput) *Builder {
	return b.apply("addDocumentPositionUltimateShipToTaxRegistration", input.TaxRegType, input.TaxRegId)
}

// SetDocumentPositionUltimateShipToAddressInput supplies setDocumentPositionUltimateShipToAddress. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionUltimateShipToAddressInput struct {
	// LineOne supplies lineOne.
	LineOne string
	// LineTwo supplies lineTwo.
	LineTwo string
	// LineThree supplies lineThree.
	LineThree string
	// PostCode supplies postCode.
	PostCode string
	// City supplies city.
	City string
	// Country supplies country.
	Country string
	// SubDivision supplies subDivision.
	SubDivision string
}

// SetDocumentPositionUltimateShipToAddress applies setDocumentPositionUltimateShipToAddress to this invoice.
func (b *Builder) SetDocumentPositionUltimateShipToAddress(input SetDocumentPositionUltimateShipToAddressInput) *Builder {
	return b.apply("setDocumentPositionUltimateShipToAddress", input.LineOne, input.LineTwo, input.LineThree, input.PostCode, input.City, input.Country, input.SubDivision)
}

// SetDocumentPositionUltimateShipToLegalOrganisationInput supplies setDocumentPositionUltimateShipToLegalOrganisation. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionUltimateShipToLegalOrganisationInput struct {
	// LegalOrgId supplies legalOrgId.
	LegalOrgId string
	// LegalOrgType supplies legalOrgType.
	LegalOrgType string
	// LegalOrgName supplies legalOrgName.
	LegalOrgName string
}

// SetDocumentPositionUltimateShipToLegalOrganisation applies setDocumentPositionUltimateShipToLegalOrganisation to this invoice.
func (b *Builder) SetDocumentPositionUltimateShipToLegalOrganisation(input SetDocumentPositionUltimateShipToLegalOrganisationInput) *Builder {
	return b.apply("setDocumentPositionUltimateShipToLegalOrganisation", input.LegalOrgId, input.LegalOrgType, input.LegalOrgName)
}

// SetDocumentPositionUltimateShipToContactInput supplies setDocumentPositionUltimateShipToContact. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionUltimateShipToContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// SetDocumentPositionUltimateShipToContact applies setDocumentPositionUltimateShipToContact to this invoice.
func (b *Builder) SetDocumentPositionUltimateShipToContact(input SetDocumentPositionUltimateShipToContactInput) *Builder {
	return b.apply("setDocumentPositionUltimateShipToContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// AddDocumentPositionUltimateShipToContactInput supplies addDocumentPositionUltimateShipToContact. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPositionUltimateShipToContactInput struct {
	// ContactPersonName supplies contactPersonName.
	ContactPersonName string
	// ContactDepartmentName supplies contactDepartmentName.
	ContactDepartmentName string
	// ContactPhoneNo supplies contactPhoneNo.
	ContactPhoneNo string
	// ContactFaxNo supplies contactFaxNo.
	ContactFaxNo string
	// ContactEmailAddress supplies contactEmailAddress.
	ContactEmailAddress string
}

// AddDocumentPositionUltimateShipToContact applies addDocumentPositionUltimateShipToContact to this invoice.
func (b *Builder) AddDocumentPositionUltimateShipToContact(input AddDocumentPositionUltimateShipToContactInput) *Builder {
	return b.apply("addDocumentPositionUltimateShipToContact", input.ContactPersonName, input.ContactDepartmentName, input.ContactPhoneNo, input.ContactFaxNo, input.ContactEmailAddress)
}

// SetDocumentPositionSupplyChainEvent applies setDocumentPositionSupplyChainEvent to this invoice.
func (b *Builder) SetDocumentPositionSupplyChainEvent(value string) *Builder {
	return b.apply("setDocumentPositionSupplyChainEvent", value)
}

// SetDocumentPositionDespatchAdviceReferencedDocumentInput supplies setDocumentPositionDespatchAdviceReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionDespatchAdviceReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// LineId supplies lineId.
	LineId string
	// IssueDate supplies issueDate.
	IssueDate string
}

// SetDocumentPositionDespatchAdviceReferencedDocument applies setDocumentPositionDespatchAdviceReferencedDocument to this invoice.
func (b *Builder) SetDocumentPositionDespatchAdviceReferencedDocument(input SetDocumentPositionDespatchAdviceReferencedDocumentInput) *Builder {
	return b.apply("setDocumentPositionDespatchAdviceReferencedDocument", input.IssuerAssignedId, input.LineId, input.IssueDate)
}

// SetDocumentPositionReceivingAdviceReferencedDocumentInput supplies setDocumentPositionReceivingAdviceReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionReceivingAdviceReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// LineId supplies lineId.
	LineId string
	// IssueDate supplies issueDate.
	IssueDate string
}

// SetDocumentPositionReceivingAdviceReferencedDocument applies setDocumentPositionReceivingAdviceReferencedDocument to this invoice.
func (b *Builder) SetDocumentPositionReceivingAdviceReferencedDocument(input SetDocumentPositionReceivingAdviceReferencedDocumentInput) *Builder {
	return b.apply("setDocumentPositionReceivingAdviceReferencedDocument", input.IssuerAssignedId, input.LineId, input.IssueDate)
}

// SetDocumentPositionDeliveryNoteReferencedDocumentInput supplies setDocumentPositionDeliveryNoteReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionDeliveryNoteReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// LineId supplies lineId.
	LineId string
	// IssueDate supplies issueDate.
	IssueDate string
}

// SetDocumentPositionDeliveryNoteReferencedDocument applies setDocumentPositionDeliveryNoteReferencedDocument to this invoice.
func (b *Builder) SetDocumentPositionDeliveryNoteReferencedDocument(input SetDocumentPositionDeliveryNoteReferencedDocumentInput) *Builder {
	return b.apply("setDocumentPositionDeliveryNoteReferencedDocument", input.IssuerAssignedId, input.LineId, input.IssueDate)
}

// AddDocumentPositionTaxInput supplies addDocumentPositionTax. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPositionTaxInput struct {
	// CategoryCode supplies categoryCode.
	CategoryCode string
	// TypeCode supplies typeCode.
	TypeCode string
	// RateApplicablePercent supplies rateApplicablePercent.
	RateApplicablePercent string
	// CalculatedAmount supplies calculatedAmount.
	CalculatedAmount string
	// ExemptionReason supplies exemptionReason.
	ExemptionReason string
	// ExemptionReasonCode supplies exemptionReasonCode.
	ExemptionReasonCode string
}

// AddDocumentPositionTax applies addDocumentPositionTax to this invoice.
func (b *Builder) AddDocumentPositionTax(input AddDocumentPositionTaxInput) *Builder {
	return b.apply("addDocumentPositionTax", input.CategoryCode, input.TypeCode, input.RateApplicablePercent, input.CalculatedAmount, input.ExemptionReason, input.ExemptionReasonCode)
}

// SetDocumentPositionBillingPeriodInput supplies setDocumentPositionBillingPeriod. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionBillingPeriodInput struct {
	// StartDate supplies startDate.
	StartDate string
	// EndDate supplies endDate.
	EndDate string
}

// SetDocumentPositionBillingPeriod applies setDocumentPositionBillingPeriod to this invoice.
func (b *Builder) SetDocumentPositionBillingPeriod(input SetDocumentPositionBillingPeriodInput) *Builder {
	return b.apply("setDocumentPositionBillingPeriod", input.StartDate, input.EndDate)
}

// AddDocumentPositionAllowanceChargeInput supplies addDocumentPositionAllowanceCharge. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPositionAllowanceChargeInput struct {
	// ActualAmount supplies actualAmount.
	ActualAmount string
	// IsCharge supplies isCharge.
	IsCharge bool
	// CalculationPercent supplies calculationPercent.
	CalculationPercent string
	// BasisAmount supplies basisAmount.
	BasisAmount string
	// ReasonCode supplies reasonCode.
	ReasonCode string
	// Reason supplies reason.
	Reason string
}

// AddDocumentPositionAllowanceCharge applies addDocumentPositionAllowanceCharge to this invoice.
func (b *Builder) AddDocumentPositionAllowanceCharge(input AddDocumentPositionAllowanceChargeInput) *Builder {
	return b.apply("addDocumentPositionAllowanceCharge", input.ActualAmount, strconv.FormatBool(input.IsCharge), input.CalculationPercent, input.BasisAmount, input.ReasonCode, input.Reason)
}

// SetDocumentPositionLineSummation applies setDocumentPositionLineSummation to this invoice.
func (b *Builder) SetDocumentPositionLineSummation(value string) *Builder {
	return b.apply("setDocumentPositionLineSummation", value)
}

// SetDocumentPositionLineSummationExtInput supplies setDocumentPositionLineSummationExt. Use decimal strings and YYYY-MM-DD dates.
type SetDocumentPositionLineSummationExtInput struct {
	// LineTotalAmount supplies lineTotalAmount.
	LineTotalAmount string
	// ChargeTotalAmount supplies chargeTotalAmount.
	ChargeTotalAmount string
	// AllowanceTotalAmount supplies allowanceTotalAmount.
	AllowanceTotalAmount string
	// TaxTotalAmount supplies taxTotalAmount.
	TaxTotalAmount string
	// GrandTotalAmount supplies grandTotalAmount.
	GrandTotalAmount string
	// TotalAllowanceChargeAmount supplies totalAllowanceChargeAmount.
	TotalAllowanceChargeAmount string
}

// SetDocumentPositionLineSummationExt applies setDocumentPositionLineSummationExt to this invoice.
func (b *Builder) SetDocumentPositionLineSummationExt(input SetDocumentPositionLineSummationExtInput) *Builder {
	return b.apply("setDocumentPositionLineSummationExt", input.LineTotalAmount, input.ChargeTotalAmount, input.AllowanceTotalAmount, input.TaxTotalAmount, input.GrandTotalAmount, input.TotalAllowanceChargeAmount)
}

// AddDocumentPositionInvoiceReferencedDocumentInput supplies addDocumentPositionInvoiceReferencedDocument. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPositionInvoiceReferencedDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// Lineid supplies lineid.
	Lineid string
	// TypeCode supplies typeCode.
	TypeCode string
	// IssueDate supplies issueDate.
	IssueDate string
}

// AddDocumentPositionInvoiceReferencedDocument applies addDocumentPositionInvoiceReferencedDocument to this invoice.
func (b *Builder) AddDocumentPositionInvoiceReferencedDocument(input AddDocumentPositionInvoiceReferencedDocumentInput) *Builder {
	return b.apply("addDocumentPositionInvoiceReferencedDocument", input.IssuerAssignedId, input.Lineid, input.TypeCode, input.IssueDate)
}

// AddDocumentPositionAdditionalReferencedDocumentObjInput supplies addDocumentPositionAdditionalReferencedDocumentObj. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPositionAdditionalReferencedDocumentObjInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// TypeCode supplies typeCode.
	TypeCode string
	// RefTypeCode supplies refTypeCode.
	RefTypeCode string
}

// AddDocumentPositionAdditionalReferencedDocumentObj applies addDocumentPositionAdditionalReferencedDocumentObj to this invoice.
func (b *Builder) AddDocumentPositionAdditionalReferencedDocumentObj(input AddDocumentPositionAdditionalReferencedDocumentObjInput) *Builder {
	return b.apply("addDocumentPositionAdditionalReferencedDocumentObj", input.IssuerAssignedId, input.TypeCode, input.RefTypeCode)
}

// AddDocumentPositionAdditionalReferencedObjDocumentInput supplies addDocumentPositionAdditionalReferencedObjDocument. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPositionAdditionalReferencedObjDocumentInput struct {
	// IssuerAssignedId supplies issuerAssignedId.
	IssuerAssignedId string
	// TypeCode supplies typeCode.
	TypeCode string
	// RefTypeCode supplies refTypeCode.
	RefTypeCode string
}

// AddDocumentPositionAdditionalReferencedObjDocument applies addDocumentPositionAdditionalReferencedObjDocument to this invoice.
func (b *Builder) AddDocumentPositionAdditionalReferencedObjDocument(input AddDocumentPositionAdditionalReferencedObjDocumentInput) *Builder {
	return b.apply("addDocumentPositionAdditionalReferencedObjDocument", input.IssuerAssignedId, input.TypeCode, input.RefTypeCode)
}

// AddDocumentPositionReceivableSpecifiedTradeAccountingAccountInput supplies addDocumentPositionReceivableSpecifiedTradeAccountingAccount. Use decimal strings and YYYY-MM-DD dates.
type AddDocumentPositionReceivableSpecifiedTradeAccountingAccountInput struct {
	// Id supplies id.
	Id string
	// TypeCode supplies typeCode.
	TypeCode string
}

// AddDocumentPositionReceivableSpecifiedTradeAccountingAccount applies addDocumentPositionReceivableSpecifiedTradeAccountingAccount to this invoice.
func (b *Builder) AddDocumentPositionReceivableSpecifiedTradeAccountingAccount(input AddDocumentPositionReceivableSpecifiedTradeAccountingAccountInput) *Builder {
	return b.apply("addDocumentPositionReceivableSpecifiedTradeAccountingAccount", input.Id, input.TypeCode)
}
