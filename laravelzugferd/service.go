package laravelzugferd

import (
	"context"
	"errors"
	"io"

	"github.com/bowerbird-si/laravel-go-zugferd"
	laravel "go.laravel.com"
)

// Package installs the service with application-wide defaults.
type Package struct{ configure func(*Config) }

var _ laravel.Package = Package{}

// New creates a Laravel package. Pass nil for DefaultConfig.
func New(configure func(*Config)) Package { return Package{configure} }

// Register installs a shared service in Laravel's container.
func (p Package) Register(app *laravel.Registrar) error {
	if app == nil {
		return errors.New("laravelzugferd: missing registrar")
	}
	cfg := DefaultConfig()
	if p.configure != nil {
		p.configure(&cfg)
	}
	svc, err := NewService(cfg)
	if err != nil {
		return err
	}
	app.Services(svc)
	return nil
}

// Service corresponds to the XML methods of the PHP ZugferdLaravel facade.
type Service struct{ config Config }

// From returns the [Service] registered with the application of ctx.
func From(ctx context.Context) *Service {
	return laravel.ServicesOf[*Service](ctx)
}

// NewService creates a service with the given defaults.
func NewService(cfg Config) (*Service, error) {
	if cfg.Profile.Guideline() == "" {
		return nil, zugferd.ErrUnknownProfile
	}
	if cfg.MaxBytes <= 0 || cfg.MaxBytes > 10<<20 {
		cfg.MaxBytes = 10 << 20
	}
	if cfg.MaxPDFBytes <= 0 {
		cfg.MaxPDFBytes = 32 << 20
	}
	cfg.MaxPDFBytes = min(cfg.MaxPDFBytes, 64<<20)
	return &Service{cfg}, nil
}

// Builder starts a fresh document in the configured profile.
func (s *Service) Builder() *zugferd.Builder { return zugferd.NewBuilder(s.config.Profile) }

// ReadXML reads a bounded stream from a file or HTTP upload, as in readXmlFromFile.
func (s *Service) ReadXML(input io.Reader) (*zugferd.Document, error) {
	if input == nil {
		return nil, errors.New("laravelzugferd: missing XML reader")
	}
	limit := s.config.MaxBytes
	if limit <= 0 {
		limit = 10 << 20
	}
	data, err := io.ReadAll(io.LimitReader(input, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, zugferd.ErrDocumentTooLarge
	}
	return zugferd.Read(data)
}

// AttachPDF combines the supplied PDF with an XML invoice under the service upload limit.
func (s *Service) AttachPDF(src []byte, xml io.Reader, opts zugferd.PDFOptions) ([]byte, error) {
	if len(src) > s.config.MaxPDFBytes {
		return nil, zugferd.ErrDocumentTooLarge
	}
	d, err := s.ReadXML(xml)
	if err != nil {
		return nil, err
	}
	return d.AttachPDF(src, opts)
}

// ReadPDF reads a hybrid invoice and its associated files.
func (s *Service) ReadPDF(src []byte) (*zugferd.InvoicePDF, error) {
	if len(src) > s.config.MaxPDFBytes {
		return nil, zugferd.ErrDocumentTooLarge
	}
	r, err := zugferd.ReadPDF(src)
	if err != nil {
		return nil, err
	}
	if s.config.MaxBytes > 0 && len(r.Document.XML()) > s.config.MaxBytes {
		return nil, zugferd.ErrDocumentTooLarge
	}
	return r, nil
}
