package zugferd

import (
	"errors"
	"math/big"
	"strconv"
	"strings"
)

// QuickDescriptor groups VAT by category, type and rate. Finish once with XML.
type QuickDescriptor struct {
	// Builder permits additional invoice fields.
	*Builder
	groups  map[[3]string]*vatGroup
	order   [][3]string
	prepaid big.Rat
	done    bool
}
type vatGroup struct {
	lines, charges, discounts big.Rat
	reason, code              string
}

// NewQuickDescriptor starts an invoice in the selected profile.
func NewQuickDescriptor(p Profile) *QuickDescriptor {
	return &QuickDescriptor{Builder: NewBuilder(p), groups: make(map[[3]string]*vatGroup)}
}
func (q *QuickDescriptor) group(c, t, r string) *vatGroup {
	k := [3]string{c, t, q.rate(r)}
	if q.groups[k] == nil {
		q.groups[k] = &vatGroup{}
		q.order = append(q.order, k)
	}
	return q.groups[k]
}
func (q *QuickDescriptor) rate(s string) string {
	return q.num(s).FloatString(6)
}
func (q *QuickDescriptor) num(s string) *big.Rat {
	s = strings.TrimSpace(s)
	whole, frac, _ := strings.Cut(s, ".")
	if len(s) <= 64 && len(frac) <= 6 && len(strings.TrimLeft(whole, "+-0")) <= 12 {
		if _, err := FormatDecimal(s); err == nil {
			if n, ok := new(big.Rat).SetString(s); ok {
				return n
			}
		}
	}
	q.err = ErrDecimal
	return new(big.Rat)
}
func (q *QuickDescriptor) line(price, quantity string, adj *big.Rat) *big.Rat {
	value := new(big.Rat).Mul(q.num(price), q.num(quantity))
	total := rounded(value.Add(value, adj))
	if !new(big.Rat).Mul(total, big.NewRat(100, 1)).Num().IsInt64() {
		q.err = ErrDecimal
	}
	return total
}
func rounded(v *big.Rat) *big.Rat {
	n, _ := new(big.Rat).SetString(money(v))
	return n
}
func money(v *big.Rat) string { return v.FloatString(2) }
func vat(basis, rate *big.Rat) *big.Rat {
	return rounded(new(big.Rat).Quo(new(big.Rat).Mul(basis, rate), big.NewRat(100, 1)))
}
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
	var lines, charges, discounts, tax big.Rat
	for _, k := range q.order {
		v := q.groups[k]
		adjustment := new(big.Rat).Sub(&v.charges, &v.discounts)
		basis := new(big.Rat).Add(&v.lines, adjustment)
		amount := vat(basis, q.num(k[2]))
		q.apply("addDocumentTax", k[0], k[1], money(basis), money(amount), percent(k[0], k[2]), v.reason, v.code, money(&v.lines), money(adjustment))
		lines.Add(&lines, &v.lines)
		charges.Add(&charges, &v.charges)
		discounts.Add(&discounts, &v.discounts)
		tax.Add(&tax, amount)
	}
	basis := new(big.Rat).Sub(new(big.Rat).Add(&lines, &charges), &discounts)
	grand := new(big.Rat).Add(basis, &tax)
	due := new(big.Rat).Sub(grand, &q.prepaid)
	q.apply("setDocumentSummation", money(grand), money(due), money(&lines), money(&charges), money(&discounts), money(basis), money(&tax), "0", money(&q.prepaid))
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

// AddTradeLineItem implements doAddTradeLineItem. An empty allowanceChargeAmount means no allowance or charge.
func (q *QuickDescriptor) AddTradeLineItem(lineId string, productName string, unitPrice string, quantity string, unitCode string, allowanceChargeAmount string, allowanceChargeReason string, taxCategoryCode string, taxTypeCode string, taxPercent string) *QuickDescriptor {
	adj := new(big.Rat)
	if strings.TrimSpace(allowanceChargeAmount) != "" {
		adj = q.num(allowanceChargeAmount)
	}
	total := q.line(unitPrice, quantity, adj)
	q.apply("addNewPosition", lineId)
	q.apply("setDocumentPositionProductDetails", productName)
	q.apply("setDocumentPositionNetPrice", unitPrice)
	q.apply("setDocumentPositionQuantity", quantity, unitCode)
	q.apply("addDocumentPositionTax", taxCategoryCode, taxTypeCode, percent(taxCategoryCode, taxPercent))
	q.apply("setDocumentPositionLineSummation", money(total))
	if adj.Sign() != 0 {
		q.apply("addDocumentPositionAllowanceCharge", money(new(big.Rat).Abs(adj)), strconv.FormatBool(adj.Sign() > 0), "", "", "", allowanceChargeReason)
	}
	group := q.group(taxCategoryCode, taxTypeCode, taxPercent)
	group.lines.Add(&group.lines, total)
	return q
}

// SetDocumentPositionNote implements doSetDocumentPositionNote.
func (q *QuickDescriptor) SetDocumentPositionNote(content string) *QuickDescriptor {
	q.apply("setDocumentPositionNote", content)
	return q
}

// AddTradeLineItemWithSurcharge implements doAddTradeLineItemWithSurcharge.
func (q *QuickDescriptor) AddTradeLineItemWithSurcharge(lineId string, productName string, unitPrice string, chargeAmount string, chargeReason string, quantity string, unitCode string, taxCategoryCode string, taxTypeCode string, taxPercent string) *QuickDescriptor {
	adj := new(big.Rat).Abs(q.num(chargeAmount))
	total := q.line(unitPrice, quantity, adj)
	q.apply("addNewPosition", lineId)
	q.apply("setDocumentPositionProductDetails", productName)
	q.apply("setDocumentPositionNetPrice", unitPrice)
	q.apply("setDocumentPositionQuantity", quantity, unitCode)
	q.apply("addDocumentPositionTax", taxCategoryCode, taxTypeCode, percent(taxCategoryCode, taxPercent))
	q.apply("setDocumentPositionLineSummation", money(total))
	if adj.Sign() != 0 {
		q.apply("addDocumentPositionAllowanceCharge", money(new(big.Rat).Abs(adj)), strconv.FormatBool(adj.Sign() > 0), "", "", "", chargeReason)
	}
	group := q.group(taxCategoryCode, taxTypeCode, taxPercent)
	group.lines.Add(&group.lines, total)
	return q
}

// AddTradeLineItemWithDiscount implements doAddTradeLineItemWithDiscount.
func (q *QuickDescriptor) AddTradeLineItemWithDiscount(lineId string, productName string, unitPrice string, discountAmount string, discountReason string, quantity string, unitCode string, taxCategoryCode string, taxTypeCode string, taxPercent string) *QuickDescriptor {
	adj := new(big.Rat).Neg(new(big.Rat).Abs(q.num(discountAmount)))
	total := q.line(unitPrice, quantity, adj)
	q.apply("addNewPosition", lineId)
	q.apply("setDocumentPositionProductDetails", productName)
	q.apply("setDocumentPositionNetPrice", unitPrice)
	q.apply("setDocumentPositionQuantity", quantity, unitCode)
	q.apply("addDocumentPositionTax", taxCategoryCode, taxTypeCode, percent(taxCategoryCode, taxPercent))
	q.apply("setDocumentPositionLineSummation", money(total))
	if adj.Sign() != 0 {
		q.apply("addDocumentPositionAllowanceCharge", money(new(big.Rat).Abs(adj)), strconv.FormatBool(adj.Sign() > 0), "", "", "", discountReason)
	}
	group := q.group(taxCategoryCode, taxTypeCode, taxPercent)
	group.lines.Add(&group.lines, total)
	return q
}

// AddLogisticsServiceCharge implements doAddLogisticsServiceCharge.
func (q *QuickDescriptor) AddLogisticsServiceCharge(amount string, description string, taxTypeCode string, taxCategoryCode string, taxPercent string) *QuickDescriptor {
	v := rounded(q.num(amount))
	q.AddDocumentLogisticsServiceCharge(description, amount, []LogisticsTax{{taxTypeCode, taxCategoryCode, taxPercent}})
	group := q.group(taxCategoryCode, taxTypeCode, taxPercent)
	group.charges.Add(&group.charges, v)
	return q
}

// AddTradeAllowanceCharge implements doAddTradeAllowanceCharge.
func (q *QuickDescriptor) AddTradeAllowanceCharge(actualAmount string, reason string, taxCategoryCode string, taxTypeCode string, taxPercent string) *QuickDescriptor {
	v := rounded(q.num(actualAmount))
	if v.Sign() != 0 {
		q.apply("addDocumentAllowanceCharge", money(new(big.Rat).Abs(v)), strconv.FormatBool(v.Sign() > 0), taxCategoryCode, taxTypeCode, taxPercent, "", "", "", "", "", "", reason)
		t := q.group(taxCategoryCode, taxTypeCode, taxPercent)
		if v.Sign() > 0 {
			t.charges.Add(&t.charges, v)
		} else {
			t.discounts.Sub(&t.discounts, v)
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
	amount := money(vat(b, v))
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
	if b.Sign() == 0 {
		q.err = ErrDecimal
		return q
	}
	rate := money(new(big.Rat).Quo(v.Mul(v, big.NewRat(100, 1)), b))
	q.apply("addDocumentTax", categoryCode, typeCode, basisAmount, amount, rate, exemptionReason, exemptionReasonCode, "", allowanceChargeBasisAmount)
	return q
}

// SetVatExemptionReason implements doSetVatExemptionReason.
func (q *QuickDescriptor) SetVatExemptionReason(taxCategoryCode string, taxTypeCode string, taxPercent string, taxExemptionReasonCode string, taxExemptionReason string) *QuickDescriptor {
	v := q.groups[[3]string{taxCategoryCode, taxTypeCode, q.rate(taxPercent)}]
	if v == nil {
		q.err = errors.New("zugferd: exemption requires an existing VAT group")
		return q
	}
	v.reason = taxExemptionReason
	v.code = taxExemptionReasonCode
	return q
}

// SetPrepaidAmount implements doSetPrepaidAmount.
func (q *QuickDescriptor) SetPrepaidAmount(totalPrepaidAmount string) *QuickDescriptor {
	q.prepaid.Set(rounded(q.num(totalPrepaidAmount)))
	return q
}
