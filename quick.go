package zugferd

import (
	"errors"
	"math"
	"strconv"
)

// QuickDescriptor groups VAT by category, type and rate. Finish once with XML.
type QuickDescriptor struct {
	// Builder permits additional invoice fields.
	*Builder
	groups  map[[3]string]*vatGroup
	order   [][3]string
	prepaid float64
	done    bool
}
type vatGroup struct {
	lines, charges, discounts float64
	reason, code              string
}

// NewQuickDescriptor starts an invoice in the selected profile.
func NewQuickDescriptor(p Profile) *QuickDescriptor {
	return &QuickDescriptor{Builder: NewBuilder(p), groups: make(map[[3]string]*vatGroup)}
}
func (q *QuickDescriptor) group(c, t, r string) *vatGroup {
	k := [3]string{c, t, r}
	if q.groups[k] == nil {
		q.groups[k] = &vatGroup{}
		q.order = append(q.order, k)
	}
	return q.groups[k]
}
func (q *QuickDescriptor) num(s string) float64 {
	v, e := strconv.ParseFloat(s, 64)
	if e != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		q.err = ErrDecimal
		return 0
	}
	return v
}
func money(v float64) string { return strconv.FormatFloat(math.Round(v*100)/100, 'f', 2, 64) }
func percent(c, r string) string {
	if c == "O" {
		return ""
	}
	return r
}

// XML writes the tax breakdown and totals.
func (q *QuickDescriptor) XML() ([]byte, error) {
	if q.done {
		return nil, errors.New("zugferd: descriptor already finished")
	}
	q.done = true
	var lines, charges, discounts, tax float64
	for _, k := range q.order {
		v := q.groups[k]
		basis := v.lines + v.charges - v.discounts
		amount := math.Round(basis*q.num(k[2])) / 100
		q.apply("addDocumentTax", k[0], k[1], money(basis), money(amount), percent(k[0], k[2]), v.reason, v.code, money(v.lines), money(v.charges-v.discounts))
		lines += v.lines
		charges += v.charges
		discounts += v.discounts
		tax += amount
	}
	basis := lines + charges - discounts
	q.apply("setDocumentSummation", money(basis+tax), money(basis+tax-q.prepaid), money(lines), money(charges), money(discounts), money(basis), money(tax), "0", money(q.prepaid))
	return q.Builder.XML()
}

// CreateInvoice implements doCreateInvoice.
func (q *QuickDescriptor) CreateInvoice(invoiceNo string, invoiceDate string, currency string, invoiceNoReference string) *QuickDescriptor {
	if invoiceNoReference == "" {
		invoiceNoReference = invoiceNo
	}
	q.apply("setDocumentInformation", invoiceNo, "380", invoiceDate, currency)
	q.apply("setDocumentGeneralPaymentInformation", "", invoiceNoReference)
	return q
}

// CreateCreditMemo implements doCreateCreditMemo.
func (q *QuickDescriptor) CreateCreditMemo(creditMemoNo string, invoiceDate string, currency string, creditMemoNoReference string) *QuickDescriptor {
	if creditMemoNoReference == "" {
		creditMemoNoReference = creditMemoNo
	}
	q.apply("setDocumentInformation", creditMemoNo, "381", invoiceDate, currency)
	q.apply("setDocumentGeneralPaymentInformation", "", creditMemoNoReference)
	return q
}

// SetPaymentTerms implements doSetPaymentTerms.
func (q *QuickDescriptor) SetPaymentTerms(description string, dueDate string) *QuickDescriptor {
	q.apply("addDocumentPaymentTerm", description, dueDate)
	return q
}

// SetPaymentMeansForDebitTransfer implements doSetPaymentMeansForDebitTransfer.
func (q *QuickDescriptor) SetPaymentMeansForDebitTransfer(isSEPA bool, buyerIban string) *QuickDescriptor {
	code := "31"
	if isSEPA {
		code = "59"
	}
	q.apply("addDocumentPaymentMean", code, "", "", "", "", buyerIban)
	return q
}

// SetPaymentMeansForCreditTransfer implements doSetPaymentMeansForCreditTransfer.
func (q *QuickDescriptor) SetPaymentMeansForCreditTransfer(isSEPA bool, payeeIban string, payeeAccountName string, payeePropId string, payeeBic string) *QuickDescriptor {
	code := "30"
	if isSEPA {
		code = "58"
	}
	q.apply("addDocumentPaymentMean", code, "", "", "", "", "", payeeIban, payeeAccountName, payeePropId, payeeBic)
	return q
}

// SetPaymentMeansForBankCard implements doSetPaymentMeansForBankCard.
func (q *QuickDescriptor) SetPaymentMeansForBankCard(cardType string, cardId string, cardHolderName string) *QuickDescriptor {
	q.apply("addDocumentPaymentMean", "48", "", cardType, cardId, cardHolderName)
	return q
}

// SetPaymentMeansForCreditCard implements doSetPaymentMeansForCreditCard.
func (q *QuickDescriptor) SetPaymentMeansForCreditCard(cardType string, cardId string, cardHolderName string) *QuickDescriptor {
	q.apply("addDocumentPaymentMean", "54", "", cardType, cardId, cardHolderName)
	return q
}

// SetPaymentMeansForDebitCard implements doSetPaymentMeansForDebitCard.
func (q *QuickDescriptor) SetPaymentMeansForDebitCard(cardType string, cardId string, cardHolderName string) *QuickDescriptor {
	q.apply("addDocumentPaymentMean", "55", "", cardType, cardId, cardHolderName)
	return q
}

// AddNote implements doAddNote.
func (q *QuickDescriptor) AddNote(note string, subjectCode string, contentCode string) *QuickDescriptor {
	q.apply("addDocumentNote", note, contentCode, subjectCode)
	return q
}

// SetBuyerOrderReferenceDocument implements doSetBuyerOrderReferenceDocument.
func (q *QuickDescriptor) SetBuyerOrderReferenceDocument(orderNo string, orderDate string) *QuickDescriptor {
	q.apply("setDocumentBuyerOrderReferencedDocument", orderNo, orderDate)
	return q
}

// AddAdditionalReferencedDocument implements doAddAdditionalReferencedDocument.
func (q *QuickDescriptor) AddAdditionalReferencedDocument(issuerAssignedID string, issueDateTime string, typeCode string, name string, referenceTypeCode string, filename string, base64 string) *QuickDescriptor {
	q.apply("addDocumentAdditionalReferencedDocument", issuerAssignedID, typeCode, "", name, referenceTypeCode, issueDateTime, filename, base64)
	return q
}

// SetDeliveryNoteReferenceDocument implements doSetDeliveryNoteReferenceDocument.
func (q *QuickDescriptor) SetDeliveryNoteReferenceDocument(deliveryNoteNo string, deliveryNoteDate string) *QuickDescriptor {
	q.apply("setDocumentDeliveryNoteReferencedDocument", deliveryNoteNo, deliveryNoteDate)
	return q
}

// SetInvoiceReferencedDocument implements doSetInvoiceReferencedDocument.
func (q *QuickDescriptor) SetInvoiceReferencedDocument(id string, issueDateTime string) *QuickDescriptor {
	q.apply("setDocumentInvoiceReferencedDocument", id, "", issueDateTime)
	return q
}

// SetSpecifiedProcuringProject implements doSetSpecifiedProcuringProject.
func (q *QuickDescriptor) SetSpecifiedProcuringProject(id string, name string) *QuickDescriptor {
	q.apply("setDocumentProcuringProject", id, name)
	return q
}

// SetSupplyChainEvent implements doSetSupplyChainEvent.
func (q *QuickDescriptor) SetSupplyChainEvent(date string) *QuickDescriptor {
	q.apply("setDocumentSupplyChainEvent", date)
	return q
}

// SetBuyer implements doSetBuyer.
func (q *QuickDescriptor) SetBuyer(name string, postcode string, city string, street string, country string, buyerReference string, id string, globalID string, globalIDscheme string) *QuickDescriptor {
	q.apply("setDocumentBuyer", name, id)
	q.apply("setDocumentBuyerAddress", street, "", "", postcode, city, country)
	q.apply("addDocumentBuyerGlobalId", globalID, globalIDscheme)
	q.apply("setDocumentBuyerReference", buyerReference)
	return q
}

// SetBuyerContact implements doSetBuyerContact.
func (q *QuickDescriptor) SetBuyerContact(name string, orgunit string, emailAddress string, phoneno string, faxno string) *QuickDescriptor {
	q.apply("setDocumentBuyerContact", name, orgunit, phoneno, faxno, emailAddress)
	return q
}

// AddBuyerTaxRegistration implements doAddBuyerTaxRegistration.
func (q *QuickDescriptor) AddBuyerTaxRegistration(no string, schemeID string) *QuickDescriptor {
	q.apply("addDocumentBuyerTaxRegistration", no, schemeID)
	return q
}

// SetBuyerElectronicCommunication implements doSetBuyerElectronicCommunication.
func (q *QuickDescriptor) SetBuyerElectronicCommunication(uri string, uriScheme string) *QuickDescriptor {
	if uriScheme == "" {
		uriScheme = "EM"
	}
	q.apply("setDocumentBuyerCommunication", uriScheme, uri)
	return q
}

// SetSeller implements doSetSeller.
func (q *QuickDescriptor) SetSeller(name string, postcode string, city string, street string, country string, id string, globalID string, globalIDscheme string) *QuickDescriptor {
	q.apply("setDocumentSeller", name, id)
	q.apply("setDocumentSellerAddress", street, "", "", postcode, city, country)
	q.apply("addDocumentSellerGlobalId", globalID, globalIDscheme)
	return q
}

// SetSellerContact implements doSetSellerContact.
func (q *QuickDescriptor) SetSellerContact(name string, orgunit string, emailAddress string, phoneno string, faxno string) *QuickDescriptor {
	q.apply("setDocumentSellerContact", name, orgunit, phoneno, faxno, emailAddress)
	return q
}

// AddSellerTaxRegistration implements doAddSellerTaxRegistration.
func (q *QuickDescriptor) AddSellerTaxRegistration(no string, schemeID string) *QuickDescriptor {
	q.apply("addDocumentSellerTaxRegistration", no, schemeID)
	return q
}

// SetSellerElectronicCommunication implements doSetSellerElectronicCommunication.
func (q *QuickDescriptor) SetSellerElectronicCommunication(uri string, uriScheme string) *QuickDescriptor {
	if uriScheme == "" {
		uriScheme = "EM"
	}
	q.apply("setDocumentSellerCommunication", uriScheme, uri)
	return q
}

// AddTradeLineCommentItem implements doAddTradeLineCommentItem.
func (q *QuickDescriptor) AddTradeLineCommentItem(lineId string, comment string) *QuickDescriptor {
	q.apply("addNewTextPosition", lineId)
	q.apply("setDocumentPositionNote", comment)
	return q
}

// AddTradeLineItem implements doAddTradeLineItem.
func (q *QuickDescriptor) AddTradeLineItem(lineId string, productName string, unitPrice string, quantity string, unitCode string, allowanceChargeAmount string, allowanceChargeReason string, taxCategoryCode string, taxTypeCode string, taxPercent string) *QuickDescriptor {
	adj := q.num(allowanceChargeAmount)
	total := math.Round((q.num(unitPrice)*q.num(quantity)+adj)*100) / 100
	q.apply("addNewPosition", lineId)
	q.apply("setDocumentPositionProductDetails", productName)
	q.apply("setDocumentPositionNetPrice", unitPrice)
	q.apply("setDocumentPositionQuantity", quantity, unitCode)
	q.apply("addDocumentPositionTax", taxCategoryCode, taxTypeCode, percent(taxCategoryCode, taxPercent))
	q.apply("setDocumentPositionLineSummation", money(total))
	if adj != 0 {
		q.apply("addDocumentPositionAllowanceCharge", money(math.Abs(adj)), strconv.FormatBool(adj > 0), "", "", "", allowanceChargeReason)
	}
	q.group(taxCategoryCode, taxTypeCode, taxPercent).lines += total
	return q
}

// SetDocumentPositionNote implements doSetDocumentPositionNote.
func (q *QuickDescriptor) SetDocumentPositionNote(content string) *QuickDescriptor {
	q.apply("setDocumentPositionNote", content)
	return q
}

// AddTradeLineItemWithSurcharge implements doAddTradeLineItemWithSurcharge.
func (q *QuickDescriptor) AddTradeLineItemWithSurcharge(lineId string, productName string, unitPrice string, chargeAmount string, chargeReason string, quantity string, unitCode string, taxCategoryCode string, taxTypeCode string, taxPercent string) *QuickDescriptor {
	adj := math.Abs(q.num(chargeAmount))
	total := math.Round((q.num(unitPrice)*q.num(quantity)+adj)*100) / 100
	q.apply("addNewPosition", lineId)
	q.apply("setDocumentPositionProductDetails", productName)
	q.apply("setDocumentPositionNetPrice", unitPrice)
	q.apply("setDocumentPositionQuantity", quantity, unitCode)
	q.apply("addDocumentPositionTax", taxCategoryCode, taxTypeCode, percent(taxCategoryCode, taxPercent))
	q.apply("setDocumentPositionLineSummation", money(total))
	if adj != 0 {
		q.apply("addDocumentPositionAllowanceCharge", money(math.Abs(adj)), strconv.FormatBool(adj > 0), "", "", "", chargeReason)
	}
	q.group(taxCategoryCode, taxTypeCode, taxPercent).lines += total
	return q
}

// AddTradeLineItemWithDiscount implements doAddTradeLineItemWithDiscount.
func (q *QuickDescriptor) AddTradeLineItemWithDiscount(lineId string, productName string, unitPrice string, discountAmount string, discountReason string, quantity string, unitCode string, taxCategoryCode string, taxTypeCode string, taxPercent string) *QuickDescriptor {
	adj := -math.Abs(q.num(discountAmount))
	total := math.Round((q.num(unitPrice)*q.num(quantity)+adj)*100) / 100
	q.apply("addNewPosition", lineId)
	q.apply("setDocumentPositionProductDetails", productName)
	q.apply("setDocumentPositionNetPrice", unitPrice)
	q.apply("setDocumentPositionQuantity", quantity, unitCode)
	q.apply("addDocumentPositionTax", taxCategoryCode, taxTypeCode, percent(taxCategoryCode, taxPercent))
	q.apply("setDocumentPositionLineSummation", money(total))
	if adj != 0 {
		q.apply("addDocumentPositionAllowanceCharge", money(math.Abs(adj)), strconv.FormatBool(adj > 0), "", "", "", discountReason)
	}
	q.group(taxCategoryCode, taxTypeCode, taxPercent).lines += total
	return q
}

// AddLogisticsServiceCharge implements doAddLogisticsServiceCharge.
func (q *QuickDescriptor) AddLogisticsServiceCharge(amount string, description string, taxTypeCode string, taxCategoryCode string, taxPercent string) *QuickDescriptor {
	v := q.num(amount)
	q.AddDocumentLogisticsServiceCharge(description, amount, []LogisticsTax{{taxTypeCode, taxCategoryCode, taxPercent}})
	q.group(taxCategoryCode, taxTypeCode, taxPercent).charges += v
	return q
}

// AddTradeAllowanceCharge implements doAddTradeAllowanceCharge.
func (q *QuickDescriptor) AddTradeAllowanceCharge(actualAmount string, reason string, taxCategoryCode string, taxTypeCode string, taxPercent string) *QuickDescriptor {
	v := q.num(actualAmount)
	if v != 0 {
		q.apply("addDocumentAllowanceCharge", money(math.Abs(v)), strconv.FormatBool(v > 0), taxCategoryCode, taxTypeCode, taxPercent, "", "", "", "", "", "", reason)
		t := q.group(taxCategoryCode, taxTypeCode, taxPercent)
		if v > 0 {
			t.charges += v
		} else {
			t.discounts -= v
		}
	}
	return q
}

// AddApplicableTradeTax implements doAddApplicableTradeTax.
func (q *QuickDescriptor) AddApplicableTradeTax(basisAmount string, percent string, categoryCode string, typeCode string, allowanceChargeBasisAmount string, exemptionReasonCode string, exemptionReason string) *QuickDescriptor {
	b := q.num(basisAmount)
	v := q.num(percent)
	if typeCode == "" {
		typeCode = "VAT"
	}
	amount := money(b * v / 100)
	rate := percent
	q.apply("addDocumentTax", categoryCode, typeCode, basisAmount, amount, rate, exemptionReason, exemptionReasonCode, "", allowanceChargeBasisAmount)
	return q
}

// AddApplicableTradeTax2 implements doAddApplicableTradeTax2.
func (q *QuickDescriptor) AddApplicableTradeTax2(basisAmount string, calculatedAmount string, categoryCode string, typeCode string, allowanceChargeBasisAmount string, exemptionReasonCode string, exemptionReason string) *QuickDescriptor {
	b := q.num(basisAmount)
	v := q.num(calculatedAmount)
	if typeCode == "" {
		typeCode = "VAT"
	}
	amount := calculatedAmount
	rate := money(v * 100 / b)
	q.apply("addDocumentTax", categoryCode, typeCode, basisAmount, amount, rate, exemptionReason, exemptionReasonCode, "", allowanceChargeBasisAmount)
	return q
}

// SetVatExemptionReason implements doSetVatExemptionReason.
func (q *QuickDescriptor) SetVatExemptionReason(taxCategoryCode string, taxTypeCode string, taxPercent string, taxExemptionReasonCode string, taxExemptionReason string) *QuickDescriptor {
	v := q.group(taxCategoryCode, taxTypeCode, taxPercent)
	v.reason = taxExemptionReason
	v.code = taxExemptionReasonCode
	return q
}

// SetPrepaidAmount implements doSetPrepaidAmount.
func (q *QuickDescriptor) SetPrepaidAmount(totalPrepaidAmount string) *QuickDescriptor {
	q.prepaid = q.num(totalPrepaidAmount)
	return q
}
