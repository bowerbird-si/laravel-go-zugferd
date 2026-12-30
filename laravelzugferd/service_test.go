package laravelzugferd

import (
	"bytes"
	"errors"
	"github.com/bowerbird-si/laravel-go-zugferd"
	"testing"
)

func TestService(t *testing.T) {
	s, err := NewService(DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	xml, err := s.Builder().XML()
	if err != nil {
		t.Fatal(err)
	}
	d, err := s.ReadXML(bytes.NewReader(xml))
	if err != nil || d.Profile() != zugferd.EN16931 {
		t.Fatal(err)
	}
	if s.config.MaxPDFBytes != 32<<20 {
		t.Fatal("PDF default")
	}
	custom, err := NewService(Config{MaxBytes: 1, MaxPDFBytes: 48 << 20})
	if err != nil || custom.config.MaxPDFBytes != 48<<20 {
		t.Fatal("PDF limit")
	}
	small, err := NewService(Config{MaxBytes: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = small.ReadXML(bytes.NewReader(xml)); !errors.Is(err, zugferd.ErrDocumentTooLarge) {
		t.Fatal(err)
	}
}
