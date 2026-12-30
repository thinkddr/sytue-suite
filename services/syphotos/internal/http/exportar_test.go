package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestExportarTieneSuPlazo: solo la foto entera, y no la exportación de los datos.
func TestExportarTieneSuPlazo(t *testing.T) {
	for _, c := range []struct {
		metodo, ruta string
		quiero       time.Duration
	}{
		{http.MethodGet, "/api/v1/assets/7/export", plazoDeExportar},
		{http.MethodGet, "/api/v1/assets/7/variants/grande", 0},
		{http.MethodPost, "/api/v1/assets/7/export", 0},
		{http.MethodGet, "/api/v1/export", 0},
	} {
		if hay := plazoDe(httptest.NewRequestWithContext(t.Context(), c.metodo, c.ruta, nil)); hay != c.quiero {
			t.Errorf("%s %s: %v y tenía que ser %v", c.metodo, c.ruta, hay, c.quiero)
		}
	}
}

func TestFormatoDeExportacion(t *testing.T) {
	casos := []struct{ pedido, formato, ext, tipo string }{
		{"", "jpeg", ".jpg", "image/jpeg"},
		{"jpeg", "jpeg", ".jpg", "image/jpeg"},
		{"png", "png", ".png", "image/png"},
		{" PNG ", "png", ".png", "image/png"},
		{"webp", "jpeg", ".jpg", "image/jpeg"},
	}
	for _, c := range casos {
		f, e, tp := formatoDeExportacion(c.pedido)
		if f != c.formato || e != c.ext || tp != c.tipo {
			t.Errorf("formatoDeExportacion(%q) = %q %q %q; quería %q %q %q", c.pedido, f, e, tp, c.formato, c.ext, c.tipo)
		}
	}
}
