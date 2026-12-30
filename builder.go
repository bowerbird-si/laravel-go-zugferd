package zugferd

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Each path segment starts with a two-digit sibling order. A plus creates
// one new occurrence per call, shared by every field of that occurrence.
type binding struct {
	profiles     uint8
	path, source string
}
type outputNode struct {
	value    string
	attrs    []xmlAttr
	children map[string][]*outputNode
	call     int
}

func (n *outputNode) put(path, value string, call int) {
	for part := range strings.SplitSeq(path, "/") {
		if name, ok := strings.CutPrefix(part, "@"); ok {
			for i, a := range n.attrs {
				if a.Name == name {
					n.attrs[i].Value = value
					return
				}
			}
			n.attrs = append(n.attrs, xmlAttr{name, value})
			return
		}
		name, add := strings.CutPrefix(part, "+")
		nodes := n.children[name]
		if len(nodes) == 0 || add && nodes[len(nodes)-1].call != call {
			if n.children == nil {
				n.children = make(map[string][]*outputNode)
			}
			nodes = append(nodes, &outputNode{call: call})
			n.children[name] = nodes
		}
		n = nodes[len(nodes)-1]
	}
	n.call = call
	n.value = value
}

const transaction = "02rsm:SupplyChainTradeTransaction/"
const contextPath = "00rsm:ExchangedDocumentContext/"
const linePath = transaction + "00ram:IncludedSupplyChainTradeLineItem/"
const businessProcess = "urn:fdc:peppol.eu:2017:poacc:billing:01:1.0"
const opening = `<?xml version="1.0" encoding="UTF-8"?>
<rsm:CrossIndustryInvoice xmlns:rsm="` + rsm + `" xmlns:qdt="` + qdt + `" xmlns:ram="` + ram + `" xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:udt="` + udt + `" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
`

// Builder assembles a document in profile order, like ZugferdDocumentBuilder.
type Builder struct {
	settings    *Settings
	root        outputNode
	mask        uint8
	currency    string
	taxAmount   string
	taxIndex    map[string]int
	calls, size int
	err         error
}

// NewBuilder initializes the document context as in createNew.
func NewBuilder(p Profile) *Builder {
	b := &Builder{mask: profileMask(p)}
	if p.Guideline() == "" {
		b.err = ErrUnknownProfile
		return b
	}
	b.root.put(contextPath+"02ram:GuidelineSpecifiedDocumentContextParameter/00ram:ID", p.Guideline(), 0)
	if p == Extended || p == XRechnung30 {
		b.root.put(contextPath+"01ram:BusinessProcessSpecifiedDocumentContextParameter/00ram:ID", businessProcess, 0)
	}
	for _, path := range []string{"01rsm:ExchangedDocument", transaction + "01ram:ApplicableHeaderTradeAgreement", transaction + "02ram:ApplicableHeaderTradeDelivery", transaction + "03ram:ApplicableHeaderTradeSettlement"} {
		b.root.put(path, "", 0)
	}
	return b
}
func profileMask(p Profile) uint8 {
	switch p {
	case Minimum:
		return 1
	case BasicWL:
		return 2
	case Basic:
		return 4
	case Extended:
		return 16
	default:
		return 8
	}
}

func (b *Builder) settlement() *outputNode {
	return b.root.children["02rsm:SupplyChainTradeTransaction"][0].children["03ram:ApplicableHeaderTradeSettlement"][0]
}

const summaryKey = "16ram:SpecifiedTradeSettlementHeaderMonetarySummation"

func (b *Builder) apply(name string, args ...string) *Builder {
	if b.err != nil {
		return b
	}
	if b.mask == 0 {
		b.err = ErrUnknownProfile
		return b
	}
	b.calls++
	if b.calls > 100000 {
		b.err = ErrElementLimitExceeded
		return b
	}
	for _, v := range args {
		if len(v) > maxBytes-b.size {
			b.err = ErrDocumentTooLarge
			return b
		}
		b.size += len(v)
		if !utf8.ValidString(v) || !isXMLCharacterData(v) {
			b.err = ErrMalformedXML
			return b
		}
	}
	if strings.HasSuffix(name, "Address") || name == "addDocumentPaymentTerm" {
		populated := false
		for _, v := range args {
			if v != "" {
				populated = true
				break
			}
		}
		if !populated {
			return b
		}
	}
	if name == "setDocumentProcuringProject" && args[1] == "" {
		args[1] = "Project Reference"
	}
	if fields := layout[name]; len(fields) > 0 {
		supported := false
		for _, field := range fields {
			if field.profiles&b.mask != 0 {
				supported = true
				break
			}
		}
		if !supported || !b.prepare(name) {
			return b
		}
	}
	if name == "setDocumentInformation" && len(args) > 3 {
		b.currency = args[3]
	}
	if name == "initDocumentSummation" || name == "setDocumentSummation" {
		delete(b.settlement().children, summaryKey)
		b.taxIndex = map[string]int{b.currency: 0}
	}
	replaceTax := false
	switch name {
	case "initDocumentSummation":
		b.taxAmount = ""
	case "setDocumentSummation":
		b.taxAmount = args[6]
	case "setForeignCurrency":
		if b.currency == "" || b.taxAmount == "" {
			return b
		}
		tax, err := strconv.ParseFloat(b.taxAmount, 64)
		if err != nil {
			b.err = ErrDecimal
			return b
		}
		if tax == 0 {
			return b
		}
		if i, exists := b.taxIndex[args[0]]; exists {
			amount, err := FormatDecimal(args[1])
			if err != nil {
				b.err = err
				return b
			}
			b.settlement().children[summaryKey][0].children["04ram:TaxTotalAmount"][i].value = amount
			replaceTax = true
			if args[0] == b.currency {
				b.taxAmount = args[1]
			}
		} else {
			b.taxIndex[args[0]] = len(b.taxIndex)
		}
		if args[2] == "" {
			foreign, err := strconv.ParseFloat(args[1], 64)
			if err != nil {
				b.err = ErrDecimal
				return b
			}
			args[2] = strconv.FormatFloat(math.Round(foreign/tax*100000)/100000, 'f', 5, 64)
		}
	}
	mime, err := attachmentType(name, args)
	if err != nil {
		b.err = err
		return b
	}
	for _, field := range layout[name] {
		if field.profiles&b.mask == 0 || replaceTax && strings.Contains(field.path, "+04ram:TaxTotalAmount") {
			continue
		}
		src := field.source
		value := ""
		if src == "mime" {
			value = mime
		} else if src == "currency" {
			value = b.currency
		} else if src[0] == '=' {
			value = src[1:]
		} else {
			i, _ := strconv.Atoi(src[1:])
			if i >= len(args) || args[i] == "" {
				continue
			}
			value = args[i]
			switch src[0] {
			case 'n':
				if name == "setForeignCurrency" && i == 2 {
					var n float64
					n, b.err = strconv.ParseFloat(value, 64)
					if math.IsInf(n, 0) || math.IsNaN(n) {
						b.err = ErrDecimal
					}
					value = strconv.FormatFloat(n, 'f', -1, 64)
				} else {
					value, b.err = b.settings.number(field.path, value)
				}
			case 'd':
				if len(value) == 10 {
					value = strings.ReplaceAll(value, "-", "")
				}
				if _, err := time.Parse("20060102", value); err != nil {
					b.err = errors.New("use a calendar date in YYYY-MM-DD or YYYYMMDD form")
				}
			case 'c':
				if len(value) > 4 {
					value = value[:min(6, len(value))] + value[len(value)-4:]
					if !utf8.ValidString(value) {
						b.err = ErrMalformedXML
					}
				}
			}
			if b.err != nil {
				b.err = fmt.Errorf("%s argument %d: %w", name, i+1, b.err)
				return b
			}
		}
		if value == "" {
			continue
		}
		if path, _, attr := strings.Cut(field.path, "/@"); attr && !b.root.hasValue(path, b.calls) {
			continue
		}
		b.root.put(field.path, value, b.calls)
	}
	if b.mask >= 4 && (name == "addNewPosition" || name == "addNewTextPosition") {
		if name == "addNewPosition" {
			b.root.put(linePath+"02ram:SpecifiedLineTradeAgreement", "", b.calls)
			b.root.put(linePath+"03ram:SpecifiedLineTradeDelivery", "", b.calls)
		}
		b.root.put(linePath+"04ram:SpecifiedLineTradeSettlement", "", b.calls)
	}
	return b
}
func (n *outputNode) hasValue(path string, call int) bool {
	for part := range strings.SplitSeq(path, "/") {
		nodes := n.children[strings.TrimPrefix(part, "+")]
		if len(nodes) == 0 {
			return false
		}
		n = nodes[len(nodes)-1]
	}
	return n.value != "" && n.call == call
}

var textEscape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\r", "&#13;")
var attrEscape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\r", "&#13;", "\n", "&#10;", "\t", "&#9;", "\"", "&quot;")

func (n *outputNode) write(out *strings.Builder, indent string) error {
	keys := make([]string, 0, len(n.children))
	for k := range n.children {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		tag := key[2:]
		for _, child := range n.children[key] {
			if out.Len() > maxBytes {
				return ErrDocumentTooLarge
			}
			out.WriteString(indent + "<" + tag)
			for _, a := range child.attrs {
				out.WriteString(" " + a.Name + "=\"" + attrEscape.Replace(a.Value) + "\"")
			}
			if child.value == "" && len(child.children) == 0 {
				out.WriteString("/>\n")
				continue
			}
			out.WriteString(">")
			if len(child.children) > 0 {
				out.WriteString("\n")
				if err := child.write(out, indent+"  "); err != nil {
					return err
				}
				out.WriteString(indent)
			} else {
				out.WriteString(textEscape.Replace(child.value))
			}
			out.WriteString("</" + tag + ">\n")
		}
	}
	return nil
}

// XML serializes the invoice as getContent does, returning the first builder error.
func (b *Builder) XML() ([]byte, error) {
	if b.err != nil {
		return nil, b.err
	}
	if b.mask == 0 {
		return nil, ErrUnknownProfile
	}
	var out strings.Builder
	out.WriteString(opening)
	if err := b.root.write(&out, "  "); err != nil {
		return nil, err
	}
	out.WriteString("</rsm:CrossIndustryInvoice>\n")
	if out.Len() > maxBytes {
		return nil, ErrDocumentTooLarge
	}
	return []byte(out.String()), nil
}
