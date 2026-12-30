package zugferd

import (
	"bytes"
	"crypto/md5"
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"html"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	pdf "github.com/bowerbird-si/laravel-go-pdf-merge"
)

//go:embed assets/srgb.icc
var rgb []byte

//go:embed assets/invoice.xmp
var packet string

// Attachment stores a named file in memory. Treat names from PDFs as untrusted.
type Attachment struct {
	Name, MIME, Relationship string
	Data                     []byte
}

// SafeName returns a conservative ASCII basename for a download. Use a header encoder.
func (a Attachment) SafeName() string {
	n := strings.Map(func(c rune) rune {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '.' || c == '_' {
			return c
		}
		return '_'
	}, a.Name)
	n = strings.Trim(n, ".")
	if n == "" {
		return "attachment"
	}
	return n[:min(len(n), 128)]
}

// PDFOptions configures the incremental update. Templates accept %s and %1$s through %4$s.
type PDFOptions struct {
	// AllowCatalogLoss permits dropping signatures, forms and optional content settings.
	AllowCatalogLoss                 bool
	Relationship, Conformance        string
	ShowAttachments                  bool
	Title, Author, Subject, Keywords string
	Metadata                         func(field string, invoice *Document, fallback string) string
	Extra                            []Attachment
}

// InvoicePDF includes the parsed XML and all other associated files.
type InvoicePDF struct {
	Document *Document
	Files    []Attachment
}

var errPDF = errors.New("zugferd: unsupported PDF structure or attachment limit exceeded")

const pdfLimit = 64 << 20

func invoiceName(s string) bool {
	switch strings.ToLower(s) {
	case "factur-x.xml", "zugferd-invoice.xml", "xrechnung.xml", "zugferd.xml":
		return true
	}
	return false
}
func profileInfo(p Profile) (string, string, string) {
	switch p {
	case Minimum:
		return "factur-x.xml", "MINIMUM", "1.0"
	case BasicWL:
		return "factur-x.xml", "BASIC WL", "1.0"
	case Basic:
		return "factur-x.xml", "BASIC", "1.0"
	case Extended:
		return "factur-x.xml", "EXTENDED", "1.0"
	case EN16931:
		return "factur-x.xml", "EN 16931", "1.0"
	}
	return "xrechnung.xml", "XRECHNUNG", map[Profile]string{4: "1.2", 5: "2.0", 6: "2.1", 7: "2.2", 9: "2.3", 10: "3.0"}[p]
}
func pdfText(s string) string {
	var buf bytes.Buffer
	buf.WriteString("<FEFF")
	for _, u := range utf16.Encode([]rune(s)) {
		fmt.Fprintf(&buf, "%04X", u)
	}
	return buf.String() + ">"
}
func fileName(v pdf.Value) string {
	var raw []byte
	switch x := v.(type) {
	case pdf.String:
		raw = []byte(x.Unescape())
	case pdf.HexString:
		raw, _ = x.Decode()
	}
	if bytes.HasPrefix(raw, []byte{254, 255}) {
		var units []uint16
		for i := 2; i+1 < len(raw); i += 2 {
			units = append(units, binary.BigEndian.Uint16(raw[i:]))
		}
		return string(utf16.Decode(units))
	}
	return string(raw)
}
func openPDF(src []byte) (*pdf.Parser, *pdf.Dictionary, error) {
	if len(src) > pdfLimit {
		return nil, nil, errPDF
	}
	p, e := pdf.ParseBytes(src)
	if e != nil {
		return nil, nil, e
	}
	c, e := p.Catalog()
	return p, c, e
}

// ReadPDF reads a PDF name tree or associated files array without extracting to disk.
func ReadPDF(src []byte) (*InvoicePDF, error) {
	p, c, e := openPDF(src)
	if e != nil {
		return nil, e
	}
	var out InvoicePDF
	left := 32 << 20
	budget := 256
	seen := map[int]bool{}
	streams := map[int]bool{}
	rawLeft := 2 * len(src)
	var visit func(pdf.Value, int, bool) error
	visit = func(v pdf.Value, depth int, spec bool) error {
		budget--
		if depth > 12 || budget < 0 {
			return errPDF
		}
		if ref, ok := v.(pdf.IndirectRef); ok {
			if seen[ref.ObjectNumber] {
				return nil
			}
			seen[ref.ObjectNumber] = true
		}
		obj, err := p.Resolve(v)
		if err != nil {
			return err
		}
		if arr, ok := obj.(*pdf.Array); ok {
			for _, item := range arr.Items {
				if err := visit(item, depth+1, spec); err != nil {
					return err
				}
			}
			return nil
		}
		d, ok := obj.(*pdf.Dictionary)
		if !ok {
			return errPDF
		}
		if !spec {
			if d.Has("Kids") {
				if err := visit(d.Get("Kids"), depth+1, false); err != nil {
					return err
				}
			}
			if d.Has("Names") {
				a, err := p.Resolve(d.Get("Names"))
				names, ok := a.(*pdf.Array)
				if err != nil || !ok || len(names.Items)%2 != 0 {
					return errPDF
				}
				for i := 1; i < len(names.Items); i += 2 {
					if err := visit(names.Items[i], depth+1, true); err != nil {
						return err
					}
				}
			}
			return nil
		}
		if len(out.Files) >= 64 {
			return errPDF
		}
		nameFor := func(key string) (string, error) {
			if !d.Has(key) {
				return "", nil
			}
			value, err := p.Resolve(d.Get(key))
			if err != nil {
				return "", err
			}
			return fileName(value), nil
		}
		f, err := nameFor("F")
		if err != nil {
			return err
		}
		uf, err := nameFor("UF")
		if err != nil {
			return err
		}
		if d.Has("F") && d.Has("UF") && invoiceName(f) != invoiceName(uf) {
			return errPDF
		}
		name := uf
		if name == "" {
			name = f
		}
		if name == "" || len(name) > 512 {
			return errPDF
		}
		value, err := p.Resolve(d.Get("EF"))
		ef, ok := value.(*pdf.Dictionary)
		if err != nil || !ok {
			return errPDF
		}
		if ef.Has("F") && ef.Has("UF") {
			a, ok := ef.Get("F").(pdf.IndirectRef)
			b, other := ef.Get("UF").(pdf.IndirectRef)
			if !ok || !other || a != b {
				return errPDF
			}
		}
		stream := ef.Get("F")
		if !ef.Has("F") {
			stream = ef.Get("UF")
		}
		ref, ok := stream.(pdf.IndirectRef)
		if !ok || streams[ref.ObjectNumber] {
			return errPDF
		}
		streams[ref.ObjectNumber] = true
		object, err := p.IndirectObject(ref.ObjectNumber)
		if err != nil {
			return err
		}
		s, ok := object.Value.(*pdf.Stream)
		if !ok {
			return errPDF
		}
		raw, err := s.RawBytes()
		if err != nil || len(raw) > rawLeft {
			return errPDF
		}
		rawLeft -= len(raw)
		data, err := s.UnfilteredBytes()
		if err != nil {
			return err
		}
		left -= len(data)
		if left < 0 {
			return errPDF
		}
		if invoiceName(name) {
			if out.Document != nil {
				return errPDF
			}
			out.Document, err = Read(data)
			return err
		}
		rel, _ := d.Get("AFRelationship").(pdf.Name)
		mime, _ := s.Dict.Get("Subtype").(pdf.Name)
		media, relationship := mime.Unescape(), rel.Unescape()
		if len(media) > 128 || len(relationship) > 128 {
			return errPDF
		}
		out.Files = append(out.Files, Attachment{name, media, relationship, data})
		return nil
	}
	if c.Has("Names") {
		v, err := p.Resolve(c.Get("Names"))
		d, ok := v.(*pdf.Dictionary)
		if err != nil || !ok {
			return nil, errPDF
		}
		if d.Has("EmbeddedFiles") {
			if err := visit(d.Get("EmbeddedFiles"), 0, false); err != nil {
				return nil, err
			}
		}
	}
	if c.Has("AF") {
		if err := visit(c.Get("AF"), 0, true); err != nil {
			return nil, err
		}
	}
	if out.Document == nil {
		return nil, errors.New("zugferd: no invoice XML in PDF")
	}
	return &out, nil
}
func metadata(t string, a [4]string) (string, error) {
	var b strings.Builder
	i := 0
	for len(t) > 0 {
		if b.Len() > 4096 {
			return "", errPDF
		}
		if t[0] != '%' {
			b.WriteByte(t[0])
			t = t[1:]
			continue
		}
		switch {
		case strings.HasPrefix(t, "%%"):
			b.WriteByte('%')
			t = t[2:]
		case strings.HasPrefix(t, "%s") && i < 4:
			b.WriteString(a[i])
			i++
			t = t[2:]
		case len(t) >= 4 && t[1] >= '1' && t[1] <= '4' && t[2:4] == "$s":
			b.WriteString(a[t[1]-'1'])
			t = t[4:]
		default:
			return "", errors.New("zugferd: unsupported metadata template")
		}
	}
	return b.String(), nil
}

func pageCount(p *pdf.Parser, c *pdf.Dictionary) (int, error) {
	v, err := p.Resolve(c.Get("Pages"))
	tree, ok := v.(*pdf.Dictionary)
	if err != nil || !ok {
		return 0, errPDF
	}
	typ, ok := tree.Get("Type").(pdf.Name)
	if !ok || typ.Value != "Pages" {
		return 0, errPDF
	}
	reader, err := pdf.NewReader(p)
	if err != nil {
		return 0, err
	}
	n, err := reader.PageCount()
	if err != nil || n < 1 {
		return 0, errPDF
	}
	if _, err = reader.Page(n); err != nil {
		return 0, err
	}
	return n, nil
}

// Encode each byte independently, including continuation bytes in UTF-8.
func mimeName(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		b.WriteString(pdf.EscapeName(s[i : i+1]))
	}
	return b.String()
}

// Include unresolved references, so an incremental update cannot give them a new meaning.
func highestReference(v pdf.Value, highest int) int {
	switch x := v.(type) {
	case pdf.IndirectRef:
		return max(highest, x.ObjectNumber)
	case *pdf.IndirectObject:
		return highestReference(x.Value, max(highest, x.ObjectNumber))
	case *pdf.Dictionary:
		for _, e := range x.Entries {
			highest = highestReference(e.Value, highest)
		}
	case *pdf.Array:
		for _, item := range x.Items {
			highest = highestReference(item, highest)
		}
	case *pdf.Stream:
		return highestReference(x.Dict, highest)
	}
	return highest
}

func fileID(v pdf.Value) []byte {
	var b []byte
	switch id := v.(type) {
	case pdf.HexString:
		var err error
		b, err = id.Decode()
		if err != nil {
			return nil
		}
	case pdf.String:
		b = []byte(id.Unescape())
	}
	if len(b) > 1024 {
		return nil
	}
	return b
}

// AttachPDF embeds this invoice into a PDF with an indirect Pages tree.
// Use a compliant PDF/A source and independently validate the result.
func (d *Document) AttachPDF(src []byte, o PDFOptions) ([]byte, error) {
	p, c, err := openPDF(src)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(src, []byte("%PDF-")) || !o.AllowCatalogLoss && (c.Has("AcroForm") || c.Has("Perms") || c.Has("OCProperties")) {
		return nil, errPDF
	}
	count, err := pageCount(p, c)
	if err != nil {
		return nil, err
	}
	pages, ok := c.Get("Pages").(pdf.IndirectRef)
	if !ok || c.Has("AF") || c.Has("Names") || len(o.Extra) > 63 {
		return nil, errPDF
	}
	size, err := p.XrefSize()
	if err != nil || size < 1 || size > 500000 {
		return nil, errPDF
	}
	trailer, err := p.Trailer()
	if err != nil {
		return nil, err
	}
	numbers, err := p.ObjectNumbers()
	if err != nil {
		return nil, err
	}
	highest := highestReference(trailer, size-1)
	for _, n := range numbers {
		if n >= size {
			return nil, errPDF
		}
		obj, err := p.IndirectObject(n)
		if err != nil {
			return nil, err
		}
		highest = highestReference(obj, highest)
	}
	if highest >= 500000 {
		return nil, errPDF
	}
	size = highest + 1
	pos := bytes.LastIndex(src, []byte("startxref"))
	if pos < 0 {
		return nil, errPDF
	}
	fields := bytes.Fields(src[pos+9:])
	if len(fields) < 2 {
		return nil, errPDF
	}
	prev, err := strconv.Atoi(string(fields[0]))
	if err != nil || prev < 0 || prev >= pos {
		return nil, errPDF
	}
	name, profile, version := profileInfo(d.profile)
	if o.Relationship == "" {
		o.Relationship = "Alternative"
		if d.profile == Minimum || d.profile == BasicWL {
			o.Relationship = "Data"
		}
	}
	if o.Conformance == "" {
		o.Conformance = "B"
	}
	if o.Conformance != "B" && o.Conformance != "A" && o.Conformance != "U" {
		return nil, errPDF
	}
	if o.Relationship != "Source" && o.Relationship != "Data" && o.Relationship != "Alternative" {
		return nil, errPDF
	}
	info := d.GetDocumentInformation()
	seller := d.GetDocumentSeller().Name
	kind := "Invoice"
	if info.DocumentTypeCode == "381" {
		kind = "Credit Note"
	}
	date, format := d.IssueDate()
	if _, err := time.Parse("20060102", date); err != nil || format != "102" {
		return nil, errPDF
	}
	iso := date[:4] + "-" + date[4:6] + "-" + date[6:]
	id := info.DocumentNo
	if len(id)+len(seller) > 4096 {
		return nil, errPDF
	}
	values := []string{seller, kind + ", FacturX/ZUGFeRD", seller + " : " + kind + " " + id, "FacturX/ZUGFeRD " + kind + " " + id + " dated " + iso + " issued by " + seller}
	params := []string{"{level}", o.Conformance, "{filename}", name, "{profile}", profile, "{version}", version}
	dict := "<<"
	for i, key := range []string{"Author", "Keywords", "Title", "Subject"} {
		val := ""
		if o.Metadata != nil {
			val = o.Metadata(strings.ToLower(key), d, values[i])
		}
		if val == "" {
			val, err = metadata([]string{o.Author, o.Keywords, o.Title, o.Subject}[i], [4]string{id, kind, seller, iso + "T00:00:00+00:00"})
			if err != nil {
				return nil, err
			}
		}
		if val == "" {
			val = values[i]
		}
		if len(val) > 4096 || !utf8.ValidString(val) || !isXMLCharacterData(val) {
			return nil, errPDF
		}
		params = append(params, "{"+strings.ToLower(key)+"}", html.EscapeString(val))
		dict += " /" + key + " " + pdfText(val)
	}
	var buf bytes.Buffer
	buf.Write(src)
	buf.WriteByte('\n')
	var offsets []int
	object := func(body string, data []byte) int {
		n := size + len(offsets)
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s", n, body)
		if data != nil {
			fmt.Fprintf(&buf, " /Length %d >>\nstream\n", len(data))
			buf.Write(data)
			buf.WriteString("\nendstream")
		}
		buf.WriteString("\nendobj\n")
		return n
	}
	inf := object(dict+" >>", nil)
	meta := object("<< /Type /Metadata /Subtype /XML", []byte(strings.NewReplacer(params...).Replace(packet)))
	icc := object("<< /N 3", rgb)
	files := append([]Attachment{{name, "text/xml", o.Relationship, d.xml}}, o.Extra...)
	total := 0
	for i, a := range files {
		if len(a.Name) > 255 || len(a.MIME) > 128 || len(a.Name) == 0 || strings.ContainsAny(a.Name, "/\\\x00") || !utf8.ValidString(a.Name) || len(a.Data) == 0 || i > 0 && invoiceName(a.Name) || len(a.Data) > 32<<20-total {
			return nil, errPDF
		}
		total += len(a.Data)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	names, af := "", ""
	for i, a := range files {
		if i > 0 && files[i-1].Name == a.Name {
			return nil, errPDF
		}
		if a.Relationship == "" {
			a.Relationship = "Supplement"
		}
		switch a.Relationship {
		case "Supplement", "Data", "Alternative", "Source", "Unspecified":
		default:
			return nil, errPDF
		}
		if a.MIME == "" {
			a.MIME = "application/octet-stream"
		}
		obj := object(fmt.Sprintf("<< /Type /EmbeddedFile /Subtype /%s /Params << /Size %d /CreationDate (D:%s000000Z) /ModDate (D:%s000000Z) /CheckSum <%x> >>", mimeName(a.MIME), len(a.Data), date, date, md5.Sum(a.Data)), a.Data)
		fn := "(" + pdf.EscapeString(a.Name) + ")"
		spec := object(fmt.Sprintf("<< /Type /Filespec /F %s /UF %s /Desc %s /AFRelationship /%s /EF << /F %d 0 R /UF %d 0 R >> >>", fn, pdfText(a.Name), fn, a.Relationship, obj, obj), nil)
		names += fmt.Sprintf("%s %d 0 R ", fn, spec)
		af += fmt.Sprintf("%d 0 R ", spec)
	}
	mode := "UseNone"
	if o.ShowAttachments {
		mode = "UseAttachments"
	}
	root := object(fmt.Sprintf("<< /Type /Catalog /Version /1.7 /Pages %d %d R /Metadata %d 0 R /PageMode /%s /OutputIntents [<< /Type /OutputIntent /S /GTS_PDFA1 /OutputConditionIdentifier (sRGB) /DestOutputProfile %d 0 R >>] /Names << /EmbeddedFiles << /Names [%s] >> >> /AF [%s] >>", pages.ObjectNumber, pages.Generation, meta, mode, icc, names, af), nil)
	start := buf.Len()
	fmt.Fprintf(&buf, "xref\n%d %d\n", size, len(offsets))
	for _, offset := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offset)
	}
	digest := md5.Sum(buf.Bytes())
	first := digest[:]
	if ids, ok := trailer.Get("ID").(*pdf.Array); ok && len(ids.Items) == 2 {
		if id := fileID(ids.Items[0]); len(id) > 0 && len(fileID(ids.Items[1])) > 0 {
			first = id
		}
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Prev %d /Root %d 0 R /Info %d 0 R /ID [<%x><%x>] >>\nstartxref\n%d\n%%%%EOF\n", root+1, prev, root, inf, first, digest, start)
	updated, catalog, err := openPDF(buf.Bytes())
	if err != nil {
		return nil, err
	}
	after, err := pageCount(updated, catalog)
	if err != nil || after != count {
		return nil, errPDF
	}
	check, err := ReadPDF(buf.Bytes())
	if err != nil || !bytes.Equal(check.Document.xml, d.xml) {
		return nil, errPDF
	}
	return buf.Bytes(), nil
}
