package zugferd

import "strings"

// Settings controls decimal precision per builder. Use DefaultSettings as a starting point.
type Settings struct {
	Amount, Quantity, Percent, Measure int
	Decimal, Thousands                 string
	// Places overrides individual CII paths, including the root and canonical prefixes.
	Places map[string]int
}

// DefaultSettings matches PHP's two decimal places.
func DefaultSettings() Settings { return Settings{2, 2, 2, 2, ".", "", map[string]int{}} }

// SetUnitAmountDecimals overrides both net and gross unit prices.
func (s *Settings) SetUnitAmountDecimals(n int) {
	if s.Places == nil {
		s.Places = map[string]int{}
	}
	for _, k := range []string{"Gross", "Net"} {
		s.Places["/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeAgreement/ram:"+k+"PriceProductTradePrice/ram:ChargeAmount"] = n
	}
}

// WithSettings applies settings to subsequent fields.
func (b *Builder) WithSettings(s Settings) *Builder { b.settings = &s; return b }
func (s *Settings) number(path, v string) (string, error) {
	if s == nil {
		return FormatDecimal(v)
	}
	n := s.Amount
	switch {
	case strings.HasSuffix(path, "Quantity"):
		n = s.Quantity
	case strings.HasSuffix(path, "Measure"):
		n = s.Measure
	case strings.HasSuffix(path, "Percent"):
		n = s.Percent
	}
	key := "/rsm:CrossIndustryInvoice"
	for p := range strings.SplitSeq(path, "/") {
		key += "/" + strings.TrimPrefix(p, "+")[2:]
	}
	if places, ok := s.Places[key]; ok {
		n = places
	}
	if n < 0 || n > 12 || len(s.Decimal) > 4 || len(s.Thousands) > 4 || !isXMLCharacterData(s.Decimal+s.Thousands) {
		return "", ErrDecimal
	}
	x, e := decimalPlaces(v, n)
	if e != nil {
		return "", e
	}
	sign := ""
	if strings.HasPrefix(x, "-") {
		sign = "-"
		x = x[1:]
	}
	a, f, _ := strings.Cut(x, ".")
	var out strings.Builder
	out.WriteString(sign)
	for i := range len(a) {
		if i > 0 && (len(a)-i)%3 == 0 {
			out.WriteString(s.Thousands)
		}
		out.WriteByte(a[i])
	}
	if n > 0 {
		out.WriteString(s.Decimal + f)
	}
	return out.String(), nil
}
