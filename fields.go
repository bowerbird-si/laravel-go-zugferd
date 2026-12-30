package zugferd

import "strings"

const qdt = "urn:un:unece:uncefact:data:standard:QualifiedDataType:100"

func (e Element) step(name string) Element {
	if e.node == nil {
		return Element{}
	}
	switch name {
	case "ExchangedDocument", "ExchangedDocumentContext", "SupplyChainTradeTransaction":
		return Element{e.node.child(rsm, name)}
	case "DateTimeString", "DateString", "Indicator":
		if n := e.node.child(udt, name); n != nil {
			return Element{n}
		}
		return Element{e.node.child(qdt, name)}
	}
	return e.Field(name)
}
func (e Element) scalar(path string) string {
	if path == "" {
		return e.Text()
	}
	if path == "taxTotal" || path == "foreignTax" {
		settlement := e.step("SupplyChainTradeTransaction").Field("ApplicableHeaderTradeSettlement")
		currency := settlement.Field("InvoiceCurrencyCode").Text()
		if path == "foreignTax" {
			currency = settlement.Field("TaxCurrencyCode").Text()
			if currency == "" {
				return ""
			}
		}
		for _, tax := range settlement.Field("SpecifiedTradeSettlementHeaderMonetarySummation").Children("TaxTotalAmount") {
			code, _ := tax.Attribute("currencyID")
			if code == currency || code == "" && path == "taxTotal" {
				return tax.Text()
			}
		}
		return ""
	}
	for name := range strings.SplitSeq(path, "/") {
		if field, ok := strings.CutPrefix(name, "@"); ok {
			value, _ := e.Attribute(field)
			return value
		}
		e = e.step(name)
	}
	return e.Text()
}
func (e Element) all(path string) []Element {
	for {
		head, tail, ok := strings.Cut(path, "/")
		if !ok {
			return e.Children(head)
		}
		e = e.step(head)
		path = tail
	}
}
func (e Element) texts(path string) []string {
	var result []string
	if key, field, ok := strings.Cut(path, "/"); ok && (key == "AppliedTradeTax" || key == "GlobalID") {
		for _, item := range e.Children(key) {
			result = append(result, item.scalar(field))
		}
		return result
	}
	for _, item := range e.all(path) {
		result = append(result, item.Text())
	}
	return result
}
