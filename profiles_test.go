package zugferd_test

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	z "github.com/bowerbird-si/laravel-go-zugferd"
)

func snapshot(d *z.Document) map[string]any {
	a := map[string]any{}
	a["getDocumentInformation"] = d.GetDocumentInformation()
	a["getDocumentBusinessProcess"] = d.GetDocumentBusinessProcess()
	a["getDocumentForeignCurrency"] = d.GetDocumentForeignCurrency()
	a["getDocumentGeneralPaymentInformation"] = d.GetDocumentGeneralPaymentInformation()
	a["getDocumentBuyerReference"] = d.GetDocumentBuyerReference()
	a["getDocumentRoutingId"] = d.GetDocumentRoutingId()
	a["getIsDocumentCopy"] = d.GetIsDocumentCopy()
	a["getIsTestDocument"] = d.GetIsTestDocument()
	a["getDocumentNotes"] = d.GetDocumentNotes()
	a["getDocumentSeller"] = d.GetDocumentSeller()
	a["getDocumentSellerGlobalId"] = d.GetDocumentSellerGlobalId()
	a["getDocumentSellerTaxRegistration"] = d.GetDocumentSellerTaxRegistration()
	a["getDocumentSellerAddress"] = d.GetDocumentSellerAddress()
	a["getDocumentSellerLegalOrganisation"] = d.GetDocumentSellerLegalOrganisation()
	a["getDocumentSellerContact"] = d.GetDocumentSellerContact()
	a["getDocumentSellerCommunication"] = d.GetDocumentSellerCommunication()
	a["getDocumentBuyer"] = d.GetDocumentBuyer()
	a["getDocumentBuyerGlobalId"] = d.GetDocumentBuyerGlobalId()
	a["getDocumentBuyerTaxRegistration"] = d.GetDocumentBuyerTaxRegistration()
	a["getDocumentBuyerAddress"] = d.GetDocumentBuyerAddress()
	a["getDocumentBuyerLegalOrganisation"] = d.GetDocumentBuyerLegalOrganisation()
	a["getDocumentBuyerContact"] = d.GetDocumentBuyerContact()
	a["getDocumentBuyerCommunication"] = d.GetDocumentBuyerCommunication()
	a["getDocumentSellerTaxRepresentative"] = d.GetDocumentSellerTaxRepresentative()
	a["getDocumentSellerTaxRepresentativeGlobalId"] = d.GetDocumentSellerTaxRepresentativeGlobalId()
	a["getDocumentSellerTaxRepresentativeTaxRegistration"] = d.GetDocumentSellerTaxRepresentativeTaxRegistration()
	a["getDocumentSellerTaxRepresentativeAddress"] = d.GetDocumentSellerTaxRepresentativeAddress()
	a["getDocumentSellerTaxRepresentativeLegalOrganisation"] = d.GetDocumentSellerTaxRepresentativeLegalOrganisation()
	a["getDocumentSellerTaxRepresentativeContact"] = d.GetDocumentSellerTaxRepresentativeContact()
	a["getDocumentBuyerTaxRepresentative"] = d.GetDocumentBuyerTaxRepresentative()
	a["getDocumentBuyerTaxRepresentativeGlobalId"] = d.GetDocumentBuyerTaxRepresentativeGlobalId()
	a["getDocumentBuyerTaxRepresentativeTaxRegistration"] = d.GetDocumentBuyerTaxRepresentativeTaxRegistration()
	a["getDocumentBuyerTaxRepresentativeAddress"] = d.GetDocumentBuyerTaxRepresentativeAddress()
	a["getDocumentBuyerTaxRepresentativeLegalOrganisation"] = d.GetDocumentBuyerTaxRepresentativeLegalOrganisation()
	a["getDocumentBuyerTaxRepresentativeContact"] = d.GetDocumentBuyerTaxRepresentativeContact()
	a["getDocumentProductEndUser"] = d.GetDocumentProductEndUser()
	a["getDocumentProductEndUserGlobalId"] = d.GetDocumentProductEndUserGlobalId()
	a["getDocumentProductEndUserTaxRegistration"] = d.GetDocumentProductEndUserTaxRegistration()
	a["getDocumentProductEndUserAddress"] = d.GetDocumentProductEndUserAddress()
	a["getDocumentProductEndUserLegalOrganisation"] = d.GetDocumentProductEndUserLegalOrganisation()
	a["getDocumentProductEndUserContact"] = d.GetDocumentProductEndUserContact()
	a["getDocumentShipTo"] = d.GetDocumentShipTo()
	a["getDocumentShipToGlobalId"] = d.GetDocumentShipToGlobalId()
	a["getDocumentShipToTaxRegistration"] = d.GetDocumentShipToTaxRegistration()
	a["getDocumentShipToAddress"] = d.GetDocumentShipToAddress()
	a["getDocumentShipToLegalOrganisation"] = d.GetDocumentShipToLegalOrganisation()
	a["getDocumentShipToContact"] = d.GetDocumentShipToContact()
	a["getDocumentUltimateShipTo"] = d.GetDocumentUltimateShipTo()
	a["getDocumentUltimateShipToGlobalId"] = d.GetDocumentUltimateShipToGlobalId()
	a["getDocumentUltimateShipToTaxRegistration"] = d.GetDocumentUltimateShipToTaxRegistration()
	a["getDocumentUltimateShipToAddress"] = d.GetDocumentUltimateShipToAddress()
	a["getDocumentUltimateShipToLegalOrganisation"] = d.GetDocumentUltimateShipToLegalOrganisation()
	a["getDocumentUltimateShipToContact"] = d.GetDocumentUltimateShipToContact()
	a["getDocumentShipFrom"] = d.GetDocumentShipFrom()
	a["getDocumentShipFromGlobalId"] = d.GetDocumentShipFromGlobalId()
	a["getDocumentShipFromTaxRegistration"] = d.GetDocumentShipFromTaxRegistration()
	a["getDocumentShipFromAddress"] = d.GetDocumentShipFromAddress()
	a["getDocumentShipFromLegalOrganisation"] = d.GetDocumentShipFromLegalOrganisation()
	a["getDocumentShipFromContact"] = d.GetDocumentShipFromContact()
	a["getDocumentInvoicer"] = d.GetDocumentInvoicer()
	a["getDocumentInvoicerGlobalId"] = d.GetDocumentInvoicerGlobalId()
	a["getDocumentInvoicerTaxRegistration"] = d.GetDocumentInvoicerTaxRegistration()
	a["getDocumentInvoicerAddress"] = d.GetDocumentInvoicerAddress()
	a["getDocumentInvoicerLegalOrganisation"] = d.GetDocumentInvoicerLegalOrganisation()
	a["getDocumentInvoicerContact"] = d.GetDocumentInvoicerContact()
	a["getDocumentInvoicee"] = d.GetDocumentInvoicee()
	a["getDocumentInvoiceeGlobalId"] = d.GetDocumentInvoiceeGlobalId()
	a["getDocumentInvoiceeTaxRegistration"] = d.GetDocumentInvoiceeTaxRegistration()
	a["getDocumentInvoiceeAddress"] = d.GetDocumentInvoiceeAddress()
	a["getDocumentInvoiceeLegalOrganisation"] = d.GetDocumentInvoiceeLegalOrganisation()
	a["getDocumentInvoiceeContact"] = d.GetDocumentInvoiceeContact()
	a["getDocumentPayee"] = d.GetDocumentPayee()
	a["getDocumentPayeeGlobalId"] = d.GetDocumentPayeeGlobalId()
	a["getDocumentPayeeTaxRegistration"] = d.GetDocumentPayeeTaxRegistration()
	a["getDocumentPayeeAddress"] = d.GetDocumentPayeeAddress()
	a["getDocumentPayeeLegalOrganisation"] = d.GetDocumentPayeeLegalOrganisation()
	a["getDocumentPayeeContact"] = d.GetDocumentPayeeContact()
	a["getDocumentDeliveryTerms"] = d.GetDocumentDeliveryTerms()
	a["getDocumentSellerOrderReferencedDocument"] = d.GetDocumentSellerOrderReferencedDocument()
	a["getDocumentBuyerOrderReferencedDocument"] = d.GetDocumentBuyerOrderReferencedDocument()
	a["getDocumentQuotationReferencedDocument"] = d.GetDocumentQuotationReferencedDocument()
	a["getDocumentContractReferencedDocument"] = d.GetDocumentContractReferencedDocument()
	a["getDocumentAdditionalReferencedDocument"] = d.GetDocumentAdditionalReferencedDocument()
	a["getDocumentAdditionalReferencedDocuments"] = d.GetDocumentAdditionalReferencedDocuments()
	a["getDocumentInvoiceReferencedDocument"] = d.GetDocumentInvoiceReferencedDocument()
	a["getDocumentInvoiceReferencedDocuments"] = d.GetDocumentInvoiceReferencedDocuments()
	a["getDocumentProcuringProject"] = d.GetDocumentProcuringProject()
	a["getDocumentUltimateCustomerOrderReferencedDocument"] = d.GetDocumentUltimateCustomerOrderReferencedDocument()
	a["getDocumentUltimateCustomerOrderReferencedDocuments"] = d.GetDocumentUltimateCustomerOrderReferencedDocuments()
	a["getDocumentSupplyChainEvent"] = d.GetDocumentSupplyChainEvent()
	a["getDocumentDespatchAdviceReferencedDocument"] = d.GetDocumentDespatchAdviceReferencedDocument()
	a["getDocumentReceivingAdviceReferencedDocument"] = d.GetDocumentReceivingAdviceReferencedDocument()
	a["getDocumentDeliveryNoteReferencedDocument"] = d.GetDocumentDeliveryNoteReferencedDocument()
	a["getDocumentPaymentMeans"] = d.GetDocumentPaymentMeans()
	a["getDocumentTax"] = d.GetDocumentTax()
	a["getDocumentBillingPeriod"] = d.GetDocumentBillingPeriod()
	a["getDocumentAllowanceCharges"] = d.GetDocumentAllowanceCharges()
	a["getDocumentAllowanceCharge"] = d.GetDocumentAllowanceCharge()
	a["getDocumentLogisticsServiceCharge"] = d.GetDocumentLogisticsServiceCharge()
	a["getDocumentPaymentTerms"] = d.GetDocumentPaymentTerms()
	a["getDocumentPaymentTerm"] = d.GetDocumentPaymentTerm()
	a["getDiscountTermsFromPaymentTerm"] = d.GetDiscountTermsFromPaymentTerm()
	a["getPenaltyTermsFromPaymentTerm"] = d.GetPenaltyTermsFromPaymentTerm()
	a["getDocumentReceivableSpecifiedTradeAccountingAccount"] = d.GetDocumentReceivableSpecifiedTradeAccountingAccount()
	a["getDocumentSummation"] = d.GetDocumentSummation()
	lines := []any{}
	for _, line := range d.Lines() {
		b := map[string]any{}
		b["getDocumentPositionGenerals"] = line.GetDocumentPositionGenerals()
		b["getDocumentPositionNote"] = line.GetDocumentPositionNote()
		b["getDocumentPositionProductDetails"] = line.GetDocumentPositionProductDetails()
		b["getDocumentPositionProductDetailsExt"] = line.GetDocumentPositionProductDetailsExt()
		b["getDocumentPositionProductCharacteristic"] = line.GetDocumentPositionProductCharacteristic()
		b["getDocumentPositionProductClassification"] = line.GetDocumentPositionProductClassification()
		b["getDocumentPositionReferencedProduct"] = line.GetDocumentPositionReferencedProduct()
		b["getDocumentPositionProductOriginTradeCountry"] = line.GetDocumentPositionProductOriginTradeCountry()
		b["getDocumentPositionSellerOrderReferencedDocument"] = line.GetDocumentPositionSellerOrderReferencedDocument()
		b["getDocumentPositionBuyerOrderReferencedDocument"] = line.GetDocumentPositionBuyerOrderReferencedDocument()
		b["getDocumentPositionQuotationReferencedDocument"] = line.GetDocumentPositionQuotationReferencedDocument()
		b["getDocumentPositionContractReferencedDocument"] = line.GetDocumentPositionContractReferencedDocument()
		b["getDocumentPositionAdditionalReferencedDocument"] = line.GetDocumentPositionAdditionalReferencedDocument()
		b["getDocumentPositionUltimateCustomerOrderReferencedDocument"] = line.GetDocumentPositionUltimateCustomerOrderReferencedDocument()
		b["getDocumentPositionGrossPrice"] = line.GetDocumentPositionGrossPrice()
		b["getDocumentPositionGrossPriceAllowanceCharge"] = line.GetDocumentPositionGrossPriceAllowanceCharge()
		b["getDocumentPositionNetPrice"] = line.GetDocumentPositionNetPrice()
		b["getDocumentPositionNetPriceTax"] = line.GetDocumentPositionNetPriceTax()
		b["getDocumentPositionQuantity"] = line.GetDocumentPositionQuantity()
		b["getDocumentPositionSupplyChainEvent"] = line.GetDocumentPositionSupplyChainEvent()
		b["getDocumentPositionDespatchAdviceReferencedDocument"] = line.GetDocumentPositionDespatchAdviceReferencedDocument()
		b["getDocumentPositionReceivingAdviceReferencedDocument"] = line.GetDocumentPositionReceivingAdviceReferencedDocument()
		b["getDocumentPositionDeliveryNoteReferencedDocument"] = line.GetDocumentPositionDeliveryNoteReferencedDocument()
		b["getDocumentPositionTax"] = line.GetDocumentPositionTax()
		b["getDocumentPositionBillingPeriod"] = line.GetDocumentPositionBillingPeriod()
		b["getDocumentPositionAllowanceCharge"] = line.GetDocumentPositionAllowanceCharge()
		b["getDocumentPositionAllowanceCharge2"] = line.GetDocumentPositionAllowanceCharge2()
		b["getDocumentPositionLineSummation"] = line.GetDocumentPositionLineSummation()
		b["getDocumentPositionLineSummationSimple"] = line.GetDocumentPositionLineSummationSimple()
		b["getDocumentPositionLineSummationExt"] = line.GetDocumentPositionLineSummationExt()
		b["getDocumentPositionInvoiceReferencedDocument"] = line.GetDocumentPositionInvoiceReferencedDocument()
		b["getDocumentPositionAdditionalReferencedObjDocument"] = line.GetDocumentPositionAdditionalReferencedObjDocument()
		b["getDocumentPositionReceivableSpecifiedTradeAccountingAccount"] = line.GetDocumentPositionReceivableSpecifiedTradeAccountingAccount()
		lines = append(lines, b)
	}
	a["lines"] = lines

	return a
}

func normalize(value any) any {
	switch v := value.(type) {
	case map[string]any:
		if date, ok := v["date"].(string); ok && v["timezone_type"] != nil && len(date) >= 10 {
			return strings.ReplaceAll(date[:10], "-", "")
		}
		out := map[string]any{}
		for k, x := range v {
			out[strings.ToLower(k)] = normalize(x)
		}
		return out
	case []any:
		if len(v) == 0 {
			return ""
		}
		for i, item := range v {
			v[i] = normalize(item)
		}
	case string:
		if len(v) == 10 && v[4] == '-' && v[7] == '-' {
			return strings.ReplaceAll(v, "-", "")
		}
	case nil:
		return ""
	}
	return value
}
func equivalent(a, b any) bool {
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for key, v := range x {
			other, present := y[key]
			if !present || !equivalent(v, other) {
				return false
			}
		}
		return true
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for i, v := range x {
			if !equivalent(v, y[i]) {
				return false
			}
		}
		return true
	case float64:
		s, ok := b.(string)
		if !ok {
			return false
		}
		if s == "" {
			return x == 0
		}
		n, err := strconv.ParseFloat(s, 64)
		return err == nil && n == x
	case bool:
		return b == strconv.FormatBool(x) || !x && b == ""
	}
	return a == b
}
func TestPHPProfiles(t *testing.T) {
	data, err := os.ReadFile("testdata/conformance/profiles.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			ID  string
			Out struct {
				XML  string
				Read struct {
					Profile z.Profile
					Getters map[string]any
					Errors  []any
				}
			}
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Cases) != 33 {
		t.Fatal("missing scenarios")
	}
	for _, c := range fixture.Cases {
		t.Run(c.ID, func(t *testing.T) {
			d, err := z.Read([]byte(c.Out.XML))
			if err != nil {
				t.Fatal(err)
			}
			if d.Profile() != c.Out.Read.Profile || len(d.Validate()) != len(c.Out.Read.Errors) {
				t.Fatal("profile or validation")
			}
			encoded, err := json.Marshal(snapshot(d))
			if err != nil {
				t.Fatal(err)
			}
			var actual map[string]any
			if err := json.Unmarshal(encoded, &actual); err != nil {
				t.Fatal(err)
			}
			for name, expected := range c.Out.Read.Getters {
				want, got := normalize(expected), normalize(actual[name])
				switch {
				case strings.HasSuffix(name, "GlobalId") || strings.HasSuffix(name, "TaxRegistration"):
					for _, v := range want.(map[string]any) {
						want = v
					}
					if rows, ok := got.([]any); ok {
						ids := map[string]any{}
						for _, row := range rows {
							id := row.(map[string]any)
							ids[strings.ToLower(fmt.Sprint(id["schemeid"]))] = id["identifier"]
						}
						got = ids
					}
				case strings.HasSuffix(name, "ReferencedDocuments") || name == "getDocumentNotes" || name == "getDocumentAllowanceCharges" || name == "getDocumentPaymentTerms":
					for _, v := range want.(map[string]any) {
						want = v
					}
				}
				if !equivalent(want, got) {
					t.Errorf("different result from %s", name)
				}
			}
		})
	}
}
