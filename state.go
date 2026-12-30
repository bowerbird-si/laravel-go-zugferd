// Parent objects and replacement semantics observed in PHP builder sequences.
package zugferd

import "strings"

func (n *outputNode) latest(path string) *outputNode {
	for key := range strings.SplitSeq(path, "/") {
		items := n.children[key]
		if len(items) == 0 {
			return nil
		}
		n = items[len(items)-1]
	}
	return n
}
func (b *Builder) prepare(name string) bool {
	var parent string
	switch name {
	case "addDocumentSellerId", "addDocumentSellerGlobalId", "addDocumentSellerTaxRegistration", "addDocumentSellerVATRegistrationNumber", "addDocumentSellerTaxNumber", "setDocumentSellerAddress", "setDocumentSellerLegalOrganisation", "setDocumentSellerContact", "addDocumentSellerContact", "setDocumentSellerCommunication":
		parent = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/01ram:SellerTradeParty"
	case "addDocumentBuyerId", "addDocumentBuyerGlobalId", "addDocumentBuyerTaxRegistration", "addDocumentBuyerVATRegistrationNumber", "addDocumentBuyerTaxNumber", "setDocumentBuyerAddress", "setDocumentBuyerLegalOrganisation", "setDocumentBuyerContact", "addDocumentBuyerContact", "setDocumentBuyerCommunication":
		parent = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/02ram:BuyerTradeParty"
	case "addDocumentSellerTaxRepresentativeGlobalId", "addDocumentSellerTaxRepresentativeTaxRegistration", "setDocumentSellerTaxRepresentativeAddress", "setDocumentSellerTaxRepresentativeLegalOrganisation", "setDocumentSellerTaxRepresentativeContact", "addDocumentSellerTaxRepresentativeContact":
		parent = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/05ram:SellerTaxRepresentativeTradeParty"
	case "addDocumentBuyerTaxRepresentativeGlobalId", "addDocumentBuyerTaxRepresentativeTaxRegistration", "setDocumentBuyerTaxRepresentativeAddress", "setDocumentBuyerTaxRepresentativeLegalOrganisation", "setDocumentBuyerTaxRepresentativeContact", "addDocumentBuyerTaxRepresentativeContact":
		parent = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/04ram:BuyerTaxRepresentativeTradeParty"
	case "addDocumentProductEndUserGlobalId", "addDocumentProductEndUserTaxRegistration", "setDocumentProductEndUserAddress", "setDocumentProductEndUserLegalOrganisation", "setDocumentProductEndUserContact", "addDocumentProductEndUserContact":
		parent = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/06ram:ProductEndUserTradeParty"
	case "addDocumentShipTolId", "addDocumentShipToGlobalId", "addDocumentShipToTaxRegistration", "setDocumentShipToAddress", "setDocumentShipToLegalOrganisation", "setDocumentShipToContact", "addDocumentShipToContact":
		parent = "02rsm:SupplyChainTradeTransaction/02ram:ApplicableHeaderTradeDelivery/01ram:ShipToTradeParty"
	case "addDocumentUltimateShipToId", "addDocumentUltimateShipToGlobalId", "addDocumentUltimateShipToTaxRegistration", "setDocumentUltimateShipToAddress", "setDocumentUltimateShipToLegalOrganisation", "setDocumentUltimateShipToContact", "addDocumentUltimateShipToContact":
		parent = "02rsm:SupplyChainTradeTransaction/02ram:ApplicableHeaderTradeDelivery/02ram:UltimateShipToTradeParty"
	case "addDocumentShipFromId", "addDocumentShipFromGlobalId", "addDocumentShipFromTaxRegistration", "setDocumentShipFromAddress", "setDocumentShipFromLegalOrganisation", "setDocumentShipFromContact", "addDocumentShipFromContact":
		parent = "02rsm:SupplyChainTradeTransaction/02ram:ApplicableHeaderTradeDelivery/03ram:ShipFromTradeParty"
	case "addDocumentInvoicerId", "addDocumentInvoicerGlobalId", "addDocumentInvoicerTaxRegistration", "setDocumentInvoicerAddress", "setDocumentInvoicerLegalOrganisation", "setDocumentInvoicerContact", "addDocumentInvoicerContact":
		parent = "02rsm:SupplyChainTradeTransaction/03ram:ApplicableHeaderTradeSettlement/05ram:InvoicerTradeParty"
	case "addDocumentInvoiceeId", "addDocumentInvoiceeGlobalId", "addDocumentInvoiceeTaxRegistration", "setDocumentInvoiceeAddress", "setDocumentInvoiceeLegalOrganisation", "setDocumentInvoiceeContact", "addDocumentInvoiceeContact":
		parent = "02rsm:SupplyChainTradeTransaction/03ram:ApplicableHeaderTradeSettlement/06ram:InvoiceeTradeParty"
	case "addDocumentPayeeId", "addDocumentPayeeGlobalId", "addDocumentPayeeTaxRegistration", "setDocumentPayeeAddress", "setDocumentPayeeLegalOrganisation", "setDocumentPayeeContact", "addDocumentPayeeContact":
		parent = "02rsm:SupplyChainTradeTransaction/03ram:ApplicableHeaderTradeSettlement/07ram:PayeeTradeParty"
	case "addDiscountTermsToPaymentTerms", "addPenaltyTermsToPaymentTerms":
		parent = "02rsm:SupplyChainTradeTransaction/03ram:ApplicableHeaderTradeSettlement/15ram:SpecifiedTradePaymentTerms"
	case "setDocumentPositionNote", "setDocumentPositionSellerOrderReferencedDocument", "setDocumentPositionBuyerOrderReferencedDocument", "setDocumentPositionQuotationReferencedDocument", "setDocumentPositionContractReferencedDocument", "addDocumentPositionAdditionalReferencedDocument", "addDocumentPositionUltimateCustomerOrderReferencedDocument", "setDocumentPositionQuantity", "setDocumentPositionSupplyChainEvent", "setDocumentPositionDespatchAdviceReferencedDocument", "setDocumentPositionReceivingAdviceReferencedDocument", "setDocumentPositionDeliveryNoteReferencedDocument", "addDocumentPositionTax", "setDocumentPositionBillingPeriod", "addDocumentPositionAllowanceCharge", "setDocumentPositionLineSummation", "setDocumentPositionLineSummationExt", "addDocumentPositionInvoiceReferencedDocument", "addDocumentPositionAdditionalReferencedDocumentObj", "addDocumentPositionAdditionalReferencedObjDocument", "addDocumentPositionReceivableSpecifiedTradeAccountingAccount", "setDocumentPositionProductDetails", "setDocumentPositionGrossPrice", "setDocumentPositionNetPrice", "setDocumentPositionShipTo", "setDocumentPositionUltimateShipTo":
		parent = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem"
	case "addDocumentPositionProductCharacteristic", "addDocumentPositionProductClassification", "addDocumentPositionReferencedProduct", "setDocumentPositionProductOriginTradeCountry":
		parent = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/01ram:SpecifiedTradeProduct"
	case "addDocumentPositionGrossPriceAllowanceCharge":
		parent = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/02ram:SpecifiedLineTradeAgreement/06ram:GrossPriceProductTradePrice"
	case "setDocumentPositionNetPriceTax":
		parent = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/02ram:SpecifiedLineTradeAgreement/07ram:NetPriceProductTradePrice"
	case "addDocumentPositionShipToGlobalId", "addDocumentPositionShipToTaxRegistration", "setDocumentPositionShipToAddress", "setDocumentPositionShipToLegalOrganisation", "setDocumentPositionShipToContact", "addDocumentPositionShipToContact":
		parent = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/03ram:SpecifiedLineTradeDelivery/04ram:ShipToTradeParty"
	case "addDocumentPositionUltimateShipToGlobalId", "addDocumentPositionUltimateShipToTaxRegistration", "setDocumentPositionUltimateShipToAddress", "setDocumentPositionUltimateShipToLegalOrganisation", "setDocumentPositionUltimateShipToContact", "addDocumentPositionUltimateShipToContact":
		parent = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/03ram:SpecifiedLineTradeDelivery/05ram:UltimateShipToTradeParty"
	}
	if parent != "" && b.root.latest(parent) == nil {
		return false
	}
	var path string
	empty := false
	switch name {
	case "addDocumentPaymentTerm":
		if b.mask == 16 {
			return true
		}
		path = "02rsm:SupplyChainTradeTransaction/03ram:ApplicableHeaderTradeSettlement/15ram:SpecifiedTradePaymentTerms"
	case "addDocumentPositionAdditionalReferencedDocumentObj", "addDocumentPositionAdditionalReferencedObjDocument":
		if b.mask == 16 {
			return true
		}
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/04ram:SpecifiedLineTradeSettlement/05ram:AdditionalReferencedDocument"
	case "addDocumentPositionGrossPriceAllowanceCharge":
		if b.mask == 16 {
			return true
		}
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/02ram:SpecifiedLineTradeAgreement/06ram:GrossPriceProductTradePrice/02ram:AppliedTradeAllowanceCharge"
	case "addDocumentPositionInvoiceReferencedDocument":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/04ram:SpecifiedLineTradeSettlement/04ram:InvoiceReferencedDocument"
	case "addDocumentPositionReceivableSpecifiedTradeAccountingAccount":
		if b.mask == 16 {
			return true
		}
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/04ram:SpecifiedLineTradeSettlement/06ram:ReceivableSpecifiedTradeAccountingAccount"
	case "addDocumentPositionTax":
		if b.mask == 16 {
			return true
		}
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/04ram:SpecifiedLineTradeSettlement/00ram:ApplicableTradeTax"
	case "addDocumentReceivableSpecifiedTradeAccountingAccount":
		if b.mask == 16 {
			return true
		}
		path = "02rsm:SupplyChainTradeTransaction/03ram:ApplicableHeaderTradeSettlement/19ram:ReceivableSpecifiedTradeAccountingAccount"
	case "setDocumentBuyer":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/02ram:BuyerTradeParty"
	case "setDocumentBuyerOrderReferencedDocument":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/09ram:BuyerOrderReferencedDocument"
	case "setDocumentBuyerTaxRepresentativeTradeParty":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/04ram:BuyerTaxRepresentativeTradeParty"
	case "setDocumentContractReferencedDocument":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/11ram:ContractReferencedDocument"
	case "setDocumentDeliveryNoteReferencedDocument":
		path = "02rsm:SupplyChainTradeTransaction/02ram:ApplicableHeaderTradeDelivery/07ram:DeliveryNoteReferencedDocument"
	case "setDocumentDespatchAdviceReferencedDocument":
		path = "02rsm:SupplyChainTradeTransaction/02ram:ApplicableHeaderTradeDelivery/05ram:DespatchAdviceReferencedDocument"
	case "setDocumentInvoiceReferencedDocument":
		path = "02rsm:SupplyChainTradeTransaction/03ram:ApplicableHeaderTradeSettlement/18ram:InvoiceReferencedDocument"
	case "setDocumentInvoicee":
		path = "02rsm:SupplyChainTradeTransaction/03ram:ApplicableHeaderTradeSettlement/06ram:InvoiceeTradeParty"
	case "setDocumentInvoicer":
		path = "02rsm:SupplyChainTradeTransaction/03ram:ApplicableHeaderTradeSettlement/05ram:InvoicerTradeParty"
	case "setDocumentPayee":
		path = "02rsm:SupplyChainTradeTransaction/03ram:ApplicableHeaderTradeSettlement/07ram:PayeeTradeParty"
	case "setDocumentPositionBuyerOrderReferencedDocument":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/02ram:SpecifiedLineTradeAgreement/02ram:BuyerOrderReferencedDocument"
	case "setDocumentPositionContractReferencedDocument":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/02ram:SpecifiedLineTradeAgreement/04ram:ContractReferencedDocument"
	case "setDocumentPositionDeliveryNoteReferencedDocument":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/03ram:SpecifiedLineTradeDelivery/09ram:DeliveryNoteReferencedDocument"
	case "setDocumentPositionDespatchAdviceReferencedDocument":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/03ram:SpecifiedLineTradeDelivery/07ram:DespatchAdviceReferencedDocument"
	case "setDocumentPositionGrossPrice":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/02ram:SpecifiedLineTradeAgreement/06ram:GrossPriceProductTradePrice"
	case "setDocumentPositionLineSummationExt", "setDocumentPositionLineSummation":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/04ram:SpecifiedLineTradeSettlement/03ram:SpecifiedTradeSettlementLineMonetarySummation"
	case "setDocumentPositionNetPrice":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/02ram:SpecifiedLineTradeAgreement/07ram:NetPriceProductTradePrice"
	case "setDocumentPositionNetPriceTax":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/02ram:SpecifiedLineTradeAgreement/07ram:NetPriceProductTradePrice/03ram:IncludedTradeTax"
	case "setDocumentPositionNote":
		if b.mask == 16 {
			return true
		}
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/00ram:AssociatedDocumentLineDocument/04ram:IncludedNote"
	case "setDocumentPositionProductDetails":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/01ram:SpecifiedTradeProduct"
	case "setDocumentPositionQuotationReferencedDocument":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/02ram:SpecifiedLineTradeAgreement/03ram:QuotationReferencedDocument"
	case "setDocumentPositionReceivingAdviceReferencedDocument":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/03ram:SpecifiedLineTradeDelivery/08ram:ReceivingAdviceReferencedDocument"
	case "setDocumentPositionSellerOrderReferencedDocument":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/02ram:SpecifiedLineTradeAgreement/01ram:SellerOrderReferencedDocument"
	case "setDocumentPositionShipTo":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/03ram:SpecifiedLineTradeDelivery/04ram:ShipToTradeParty"
		empty = true
	case "setDocumentPositionUltimateShipTo":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/03ram:SpecifiedLineTradeDelivery/05ram:UltimateShipToTradeParty"
		empty = true
	case "setDocumentProcuringProject":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/14ram:SpecifiedProcuringProject"
	case "setDocumentProductEndUser":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/06ram:ProductEndUserTradeParty"
	case "setDocumentQuotationReferencedDocument":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/10ram:QuotationReferencedDocument"
	case "setDocumentReceivingAdviceReferencedDocument":
		path = "02rsm:SupplyChainTradeTransaction/02ram:ApplicableHeaderTradeDelivery/06ram:ReceivingAdviceReferencedDocument"
	case "setDocumentSeller":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/01ram:SellerTradeParty"
	case "setDocumentSellerOrderReferencedDocument":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/08ram:SellerOrderReferencedDocument"
	case "setDocumentSellerTaxRepresentativeTradeParty":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/05ram:SellerTaxRepresentativeTradeParty"
	case "setDocumentShipFrom":
		path = "02rsm:SupplyChainTradeTransaction/02ram:ApplicableHeaderTradeDelivery/03ram:ShipFromTradeParty"
		empty = true
	case "setDocumentShipTo":
		path = "02rsm:SupplyChainTradeTransaction/02ram:ApplicableHeaderTradeDelivery/01ram:ShipToTradeParty"
		empty = true
	case "setDocumentUltimateShipTo":
		path = "02rsm:SupplyChainTradeTransaction/02ram:ApplicableHeaderTradeDelivery/02ram:UltimateShipToTradeParty"
		empty = true
	case "setDocumentSellerAddress":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/01ram:SellerTradeParty/07ram:PostalTradeAddress"
	case "setDocumentSellerLegalOrganisation":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/01ram:SellerTradeParty/05ram:SpecifiedLegalOrganization"
	case "setDocumentSellerCommunication":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/01ram:SellerTradeParty/08ram:URIUniversalCommunication"
	case "setDocumentBuyerAddress":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/02ram:BuyerTradeParty/07ram:PostalTradeAddress"
	case "setDocumentBuyerLegalOrganisation":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/02ram:BuyerTradeParty/05ram:SpecifiedLegalOrganization"
	case "setDocumentBuyerCommunication":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/02ram:BuyerTradeParty/08ram:URIUniversalCommunication"
	case "setDocumentSellerTaxRepresentativeAddress":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/05ram:SellerTaxRepresentativeTradeParty/07ram:PostalTradeAddress"
	case "setDocumentSellerTaxRepresentativeLegalOrganisation":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/05ram:SellerTaxRepresentativeTradeParty/05ram:SpecifiedLegalOrganization"
	case "setDocumentBuyerTaxRepresentativeAddress":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/04ram:BuyerTaxRepresentativeTradeParty/07ram:PostalTradeAddress"
	case "setDocumentBuyerTaxRepresentativeLegalOrganisation":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/04ram:BuyerTaxRepresentativeTradeParty/05ram:SpecifiedLegalOrganization"
	case "setDocumentProductEndUserAddress":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/06ram:ProductEndUserTradeParty/07ram:PostalTradeAddress"
	case "setDocumentProductEndUserLegalOrganisation":
		path = "02rsm:SupplyChainTradeTransaction/01ram:ApplicableHeaderTradeAgreement/06ram:ProductEndUserTradeParty/05ram:SpecifiedLegalOrganization"
	case "setDocumentShipToAddress":
		path = "02rsm:SupplyChainTradeTransaction/02ram:ApplicableHeaderTradeDelivery/01ram:ShipToTradeParty/07ram:PostalTradeAddress"
	case "setDocumentShipToLegalOrganisation":
		path = "02rsm:SupplyChainTradeTransaction/02ram:ApplicableHeaderTradeDelivery/01ram:ShipToTradeParty/05ram:SpecifiedLegalOrganization"
	case "setDocumentUltimateShipToAddress":
		path = "02rsm:SupplyChainTradeTransaction/02ram:ApplicableHeaderTradeDelivery/02ram:UltimateShipToTradeParty/07ram:PostalTradeAddress"
	case "setDocumentUltimateShipToLegalOrganisation":
		path = "02rsm:SupplyChainTradeTransaction/02ram:ApplicableHeaderTradeDelivery/02ram:UltimateShipToTradeParty/05ram:SpecifiedLegalOrganization"
	case "setDocumentShipFromAddress":
		path = "02rsm:SupplyChainTradeTransaction/02ram:ApplicableHeaderTradeDelivery/03ram:ShipFromTradeParty/07ram:PostalTradeAddress"
	case "setDocumentShipFromLegalOrganisation":
		path = "02rsm:SupplyChainTradeTransaction/02ram:ApplicableHeaderTradeDelivery/03ram:ShipFromTradeParty/05ram:SpecifiedLegalOrganization"
	case "setDocumentInvoicerAddress":
		path = "02rsm:SupplyChainTradeTransaction/03ram:ApplicableHeaderTradeSettlement/05ram:InvoicerTradeParty/07ram:PostalTradeAddress"
	case "setDocumentInvoicerLegalOrganisation":
		path = "02rsm:SupplyChainTradeTransaction/03ram:ApplicableHeaderTradeSettlement/05ram:InvoicerTradeParty/05ram:SpecifiedLegalOrganization"
	case "setDocumentInvoiceeAddress":
		path = "02rsm:SupplyChainTradeTransaction/03ram:ApplicableHeaderTradeSettlement/06ram:InvoiceeTradeParty/07ram:PostalTradeAddress"
	case "setDocumentInvoiceeLegalOrganisation":
		path = "02rsm:SupplyChainTradeTransaction/03ram:ApplicableHeaderTradeSettlement/06ram:InvoiceeTradeParty/05ram:SpecifiedLegalOrganization"
	case "setDocumentPayeeAddress":
		path = "02rsm:SupplyChainTradeTransaction/03ram:ApplicableHeaderTradeSettlement/07ram:PayeeTradeParty/07ram:PostalTradeAddress"
	case "setDocumentPayeeLegalOrganisation":
		path = "02rsm:SupplyChainTradeTransaction/03ram:ApplicableHeaderTradeSettlement/07ram:PayeeTradeParty/05ram:SpecifiedLegalOrganization"
	case "setDocumentPositionShipToAddress":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/03ram:SpecifiedLineTradeDelivery/04ram:ShipToTradeParty/07ram:PostalTradeAddress"
	case "setDocumentPositionShipToLegalOrganisation":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/03ram:SpecifiedLineTradeDelivery/04ram:ShipToTradeParty/05ram:SpecifiedLegalOrganization"
	case "setDocumentPositionUltimateShipToAddress":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/03ram:SpecifiedLineTradeDelivery/05ram:UltimateShipToTradeParty/07ram:PostalTradeAddress"
	case "setDocumentPositionUltimateShipToLegalOrganisation":
		path = "02rsm:SupplyChainTradeTransaction/00ram:IncludedSupplyChainTradeLineItem/03ram:SpecifiedLineTradeDelivery/05ram:UltimateShipToTradeParty/05ram:SpecifiedLegalOrganization"
	default:
		return true
	}
	i := strings.LastIndexByte(path, '/')
	if i >= 0 {
		if n := b.root.latest(path[:i]); n != nil {
			delete(n.children, path[i+1:])
		}
	}
	if empty {
		b.root.put(path, "", b.calls)
	}
	return true
}
