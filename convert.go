package zugferd

import (
	"encoding/json"
	"strings"
)

// Definition describes the invoice guideline and its PDF attachment.
type Definition struct{ Guideline, Filename, Level, Version string }

// Definition resolves the XML and PDF identifiers.
func (p Profile) Definition() Definition {
	if p.Guideline() == "" {
		return Definition{}
	}
	n, l, v := profileInfo(p)
	return Definition{p.Guideline(), n, l, v}
}

// Root returns the document element for tree traversal.
func (d *Document) Root() Element { return Element{d.root} }

// MarshalJSON represents the XML tree in order without losing duplicate values.
func (d *Document) MarshalJSON() ([]byte, error) {
	type node struct {
		Name       string
		Text       string
		Attributes []xmlAttr
		Children   []node
	}
	var walk func(*xmlNode) node
	walk = func(x *xmlNode) node {
		n := node{x.local, x.text, x.attrs, nil}
		for _, child := range x.children {
			n.Children = append(n.Children, walk(child))
		}
		return n
	}
	return json.Marshal(walk(d.root))
}

// Convert filters the document to fields supported by target. Verify required values afterwards.
func (d *Document) Convert(target Profile) ([]byte, error) {
	if target == d.profile {
		return d.XML(), nil
	}
	b := NewBuilder(target)
	if b.err != nil {
		return nil, b.err
	}
	var out strings.Builder
	out.WriteString(opening)
	delete(b.root.children, "01rsm:ExchangedDocument")
	delete(b.root.children, "02rsm:SupplyChainTradeTransaction")
	if err := b.root.write(&out, "  "); err != nil {
		return nil, err
	}
	var walk func(*xmlNode, string, string) error
	walk = func(n *xmlNode, path, indent string) error {
		if out.Len() > maxBytes {
			return ErrDocumentTooLarge
		}
		if path != "" {
			path += "/"
		}
		path += n.local
		if fieldProfiles[path]&b.mask == 0 {
			return nil
		}
		prefix := map[string]string{ram: "ram:", rsm: "rsm:", qdt: "qdt:", udt: "udt:"}[n.space]
		if prefix == "" {
			return nil
		}
		tag := prefix + n.local
		out.WriteString(indent + "<" + tag)
		for _, a := range n.attrs {
			out.WriteString(" " + a.Name + "=\"" + attrEscape.Replace(a.Value) + "\"")
		}
		if len(n.children) == 0 && n.text == "" {
			out.WriteString("/>\n")
			return nil
		}
		out.WriteByte('>')
		if len(n.children) > 0 {
			out.WriteByte('\n')
			for _, c := range n.children {
				if e := walk(c, path, indent+"  "); e != nil {
					return e
				}
			}
			out.WriteString(indent)
		} else {
			out.WriteString(textEscape.Replace(n.text))
		}
		out.WriteString("</" + tag + ">\n")
		return nil
	}
	for _, n := range d.root.children {
		if err := walk(n, "", "  "); err != nil {
			return nil, err
		}
	}
	out.WriteString("</rsm:CrossIndustryInvoice>\n")
	if out.Len() > maxBytes {
		return nil, ErrDocumentTooLarge
	}
	return []byte(out.String()), nil
}
