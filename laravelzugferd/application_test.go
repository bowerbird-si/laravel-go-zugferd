package laravelzugferd_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	zugferd "github.com/bowerbird-si/laravel-go-zugferd"
	"github.com/bowerbird-si/laravel-go-zugferd/laravelzugferd"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func TestApplicationServesHybridInvoice(t *testing.T) {
	source, err := os.ReadFile("../testdata/page.pdf")
	if err != nil {
		t.Fatal(err)
	}
	xml, err := zugferd.NewQuickDescriptor(zugferd.EN16931).
		CreateInvoice("2026-001", "2026-01-15", "EUR", "").
		SetSeller("Example Studio", "9000", "Gent", "", "BE", "", "", "").
		SetBuyer("Sample Shop", "1000", "Brussels", "", "BE", "PO-17", "", "", "").
		AddTradeLineItem("1", "Website design", "75.00", "8", "HUR", "", "", "S", "VAT", "21").
		XML()
	if err != nil {
		t.Fatal(err)
	}
	app, err := laravel.New(laravel.Options{
		Config:   laraveltest.Config(),
		Packages: []laravel.Package{laravelzugferd.New(nil)},
		Routes: laravel.Routes{
			Bare: func(router *routing.Router, _ *config.Config) {
				router.Get("/invoice", func(r *web.Request) *web.Response {
					service := laravelzugferd.From(r.Context())
					pdf, err := service.AttachPDF(source, bytes.NewReader(xml), zugferd.PDFOptions{})
					if err != nil {
						return web.Abort(http.StatusUnprocessableEntity)
					}
					return web.Attachment("invoice-2026-001.pdf", bytes.NewReader(pdf))
				})
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	app.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/invoice", nil))
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("got %d %q", response.Code, response.Header().Get("Content-Type"))
	}
	result, err := zugferd.ReadPDF(response.Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(result.Document.XML(), xml) || len(result.Files) != 0 {
		t.Fatal("the PDF holds another invoice")
	}
}
