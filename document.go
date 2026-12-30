package zugferd

import "errors"

const (
	rsm      = "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100"
	ram      = "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100"
	udt      = "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100"
	maxBytes = 10 << 20
)

type limits struct{ MaxAttributes, MaxDepth, MaxElements, MaxTokenBytes int }
type xmlAttr struct{ Name, Value string }

var (
	// ErrMalformedXML indicates malformed XML.
	ErrMalformedXML = errors.New("zugferd: malformed XML")
	// ErrUnsafeXML indicates a forbidden document type declaration.
	ErrUnsafeXML = errors.New("zugferd: DTDs are forbidden")
	// ErrUnsupportedXMLDeclaration indicates an unsupported encoding or XML version.
	ErrUnsupportedXMLDeclaration = errors.New("zugferd: unsupported declaration")
	// ErrNamespaceLimitExceeded indicates too many namespace bindings.
	ErrNamespaceLimitExceeded = errors.New("zugferd: namespace limit exceeded")
	// ErrAttributeLimitExceeded indicates too many attributes.
	ErrAttributeLimitExceeded = errors.New("zugferd: attribute limit exceeded")
	// ErrElementLimitExceeded indicates too many elements.
	ErrElementLimitExceeded = errors.New("zugferd: element limit exceeded")
	// ErrDepthLimitExceeded indicates excessive nesting.
	ErrDepthLimitExceeded = errors.New("zugferd: depth limit exceeded")
	// ErrTokenTooLarge indicates excessive text.
	ErrTokenTooLarge = errors.New("zugferd: text limit exceeded")
	// ErrDocumentTooLarge indicates an input larger than 10 MiB.
	ErrDocumentTooLarge = errors.New("zugferd: XML exceeds 10 MiB")
	// ErrUnknownProfile indicates an absent or unsupported CII guideline.
	ErrUnknownProfile = errors.New("zugferd: missing or unknown guideline")
)

// Document is a read-only Cross Industry Invoice, like ZugferdDocumentReader.
type Document struct {
	root    *xmlNode
	profile Profile
	xml     []byte
}

// Read detects the profile and parses UTF-8 CII XML, like readAndGuessFromContent.
func Read(data []byte) (*Document, error) {
	if len(data) > maxBytes {
		return nil, ErrDocumentTooLarge
	}
	if _, invalid := surrogateReferenceAt(data); invalid {
		return nil, ErrMalformedXML
	}
	root, err := newTreeReader(data, limits{64, 64, 100000, maxBytes}).read()
	if err != nil {
		return nil, err
	}
	if root == nil || root.space != rsm || root.local != "CrossIndustryInvoice" {
		return nil, ErrUnknownProfile
	}
	id := root.child(rsm, "ExchangedDocumentContext").path("GuidelineSpecifiedDocumentContextParameter", "ID")
	if id == nil {
		return nil, ErrUnknownProfile
	}
	p, ok := ParseProfile(id.text)
	if !ok {
		return nil, ErrUnknownProfile
	}
	return &Document{root, p, append([]byte(nil), data...)}, nil
}

func (n *xmlNode) path(names ...string) *xmlNode {
	for _, name := range names {
		if n == nil {
			return nil
		}
		n = n.child(ram, name)
	}
	return n
}

// Profile returns the detected guideline, as in getProfileId.
func (d *Document) Profile() Profile { return d.profile }

// Element is one CII element. A missing element has empty text and no children.
type Element struct{ node *xmlNode }

// Text gives the direct text content, with XML references decoded.
func (e Element) Text() string {
	if e.node == nil {
		return ""
	}
	return e.node.text
}

// Attribute looks up an unqualified attribute such as unitCode.
func (e Element) Attribute(name string) (string, bool) {
	if e.node == nil {
		return "", false
	}
	return e.node.attrValue(name)
}

// Field follows a path of RAM elements relative to this element.
func (e Element) Field(path ...string) Element { return Element{e.node.path(path...)} }

// Children returns repeated RAM fields in invoice order.
func (e Element) Children(name string) []Element {
	if e.node == nil {
		return nil
	}
	var result []Element
	for _, n := range e.node.childrenNamed(ram, name) {
		result = append(result, Element{n})
	}
	return result
}

// Header returns the exchanged document, including its ID and TypeCode.
func (d *Document) Header() Element { return Element{d.root.child(rsm, "ExchangedDocument")} }

// IssueDate gives the issue date text and format from getDocumentInformation.
func (d *Document) IssueDate() (string, string) {
	n := d.Header().Field("IssueDateTime").node
	if n == nil {
		return "", ""
	}
	date := Element{n.child(udt, "DateTimeString")}
	format, _ := date.Attribute("format")
	return date.Text(), format
}

// Transaction returns the supply chain transaction.
func (d *Document) Transaction() Element {
	return Element{d.root.child(rsm, "SupplyChainTradeTransaction")}
}

// Lines returns the items iterated by firstDocumentPosition and nextDocumentPosition.
func (d *Document) Lines() []Element {
	return d.Transaction().Children("IncludedSupplyChainTradeLineItem")
}

// Settlement returns the header trade settlement.
func (d *Document) Settlement() Element {
	return d.Transaction().Field("ApplicableHeaderTradeSettlement")
}

// Taxes returns the entries read by getDocumentTax.
func (d *Document) Taxes() []Element { return d.Settlement().Children("ApplicableTradeTax") }

// AllowancesAndCharges returns the entries read by getDocumentAllowanceCharge.
func (d *Document) AllowancesAndCharges() []Element {
	return d.Settlement().Children("SpecifiedTradeAllowanceCharge")
}

// PaymentTerms returns the entries read by getDocumentPaymentTerm.
func (d *Document) PaymentTerms() []Element {
	return d.Settlement().Children("SpecifiedTradePaymentTerms")
}

// ValidateWith passes a copy of the input to a caller-supplied XSD or Schematron validator.
func (d *Document) ValidateWith(check func(Profile, []byte) error) error {
	if check == nil {
		return errors.New("zugferd: provide a validation function")
	}
	return check(d.profile, append([]byte(nil), d.xml...))
}

// XML returns a copy of the exact source XML.
func (d *Document) XML() []byte { return append([]byte(nil), d.xml...) }
