// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// webDePrueba es una web https de mentira: el certificado de httptest vale para
// «example.com», y el cliente lleva a ella cualquier nombre (menos los que «no existen»).
func webDePrueba(t *testing.T, h http.HandlerFunc) WebCorreo {
	t.Helper()
	srv := httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)
	cliente := srv.Client()
	tr := cliente.Transport.(*http.Transport).Clone()
	tr.DialContext = func(ctx context.Context, red, direccion string) (net.Conn, error) {
		host, _, _ := net.SplitHostPort(direccion)
		if strings.HasPrefix(host, "noexiste.") {
			return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
		}
		var d net.Dialer
		return d.DialContext(ctx, red, srv.Listener.Addr().String())
	}
	cliente.Transport = tr
	return WebCorreo{HTTP: cliente}
}

// TestNormalizarWeb: lo que escribe la IA o la persona pasa a una dirección https que se
// puede pedir, y lo que no es una web no se pide.
// VISTO EN ROJO sin pasar el dominio a punycode (ni a minúsculas).
func TestNormalizarWeb(t *testing.T) {
	for _, c := range []struct{ entrada, quiero string }{
		{"ejemplo.es", "https://ejemplo.es"},
		{" www.ejemplo.es/contacto ", "https://www.ejemplo.es/contacto"},
		{"http://ejemplo.es/a?b=1", "https://ejemplo.es/a?b=1"},
		{"HTTPS://Ejemplo.es", "https://ejemplo.es"},
		{"pequeños.es", "https://xn--pequeos-8za.es"},
		{"ejemplo.es:8443/", "https://ejemplo.es:8443/"},
	} {
		if got, err := NormalizarWeb(c.entrada); err != nil || got != c.quiero {
			t.Errorf("%q: %q, %v; quiero %q", c.entrada, got, err, c.quiero)
		}
	}
	for _, mal := range []string{"", "ejemplo", "ftp://ejemplo.es", "https://ana:clave@ejemplo.es", "https://192.0.2.1", "ejemplo .es", "mailto:ana@ejemplo.es"} {
		if got, err := NormalizarWeb(mal); !errors.Is(err, ErrNoEsWeb) {
			t.Errorf("%q: %q, %v; quiero ErrNoEsWeb", mal, got, err)
		}
	}
}

// TestComprobarLaWeb: la web que contesta da su código, adónde llevó y su título (en su
// juego de caracteres); la que no existe y la del certificado que no vale se distinguen.
// VISTO EN ROJO sin seguir hasta la dirección final, leyendo el título como UTF-8 (salía
// «Peque�os») y sin distinguir el certificado de otro nombre.
func TestComprobarLaWeb(t *testing.T) {
	w := webDePrueba(t, func(rw http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			http.Redirect(rw, r, "/inicio", http.StatusMovedPermanently)
		case "/inicio":
			rw.Header().Set("Content-Type", "text/html; charset=iso-8859-1")
			_, _ = rw.Write([]byte("<!doctype html><html><head><meta charset=iso-8859-1><title>\n  Peque\xf1os  Talleres\n</title></head><body>hola</body></html>"))
		case "/fichero":
			rw.Header().Set("Content-Type", "application/pdf")
			_, _ = rw.Write([]byte("<title>no</title>"))
		default:
			http.NotFound(rw, r)
		}
	})
	ctx := t.Context()
	c, err := w.ComprobarWeb(ctx, "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if c.Pedida != "https://example.com" || c.Final != "https://example.com/inicio" || c.Estado != http.StatusOK || c.Titulo != "Pequeños Talleres" {
		t.Fatalf("contesta %+v", c)
	}
	if c, err := w.ComprobarWeb(ctx, "example.com/fichero"); err != nil || c.Titulo != "" || c.Estado != http.StatusOK {
		t.Errorf("lo que no es HTML: %+v, %v", c, err)
	}
	if c, err := w.ComprobarWeb(ctx, "example.com/otra"); err != nil || c.Estado != http.StatusNotFound {
		t.Errorf("una página que no está: %+v, %v", c, err)
	}
	if _, err := w.ComprobarWeb(ctx, "noexiste.example.com"); !errors.Is(err, ErrNoExiste) {
		t.Errorf("el dominio que no existe: %v", err)
	}
	if _, err := w.ComprobarWeb(ctx, "otra-web.es"); !errors.Is(err, ErrCertificado) {
		t.Errorf("un certificado de otro nombre: %v", err)
	}
	if _, err := (WebCorreo{}).ComprobarWeb(ctx, "example.com"); err == nil {
		t.Error("sin cliente salió algo")
	}
}

// dnsCorreo contesta como un DNS: MX por dominio y, sin ellos, si el dominio tiene
// dirección.
type dnsCorreo struct {
	mx        map[string][]*net.MX
	host      map[string]bool
	falla     error
	preguntas []string
}

func (d *dnsCorreo) LookupMX(_ context.Context, nombre string) ([]*net.MX, error) {
	d.preguntas = append(d.preguntas, "MX "+nombre)
	if d.falla != nil {
		return nil, d.falla
	}
	if mx, ok := d.mx[nombre]; ok {
		return mx, nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: nombre, IsNotFound: true}
}

func (d *dnsCorreo) LookupHost(_ context.Context, host string) ([]string, error) {
	d.preguntas = append(d.preguntas, "A "+host)
	if d.host[host] {
		return []string{"192.0.2.10"}, nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
}

// TestComprobarElCorreo: el dominio con MX recibe en sus servidores; sin MX, en su propia
// dirección; con un MX nulo, no recibe; sin nada, no existe. Y solo se pregunta por el
// dominio, nunca por el buzón.
// VISTO EN ROJO sin el MX nulo (lo daba por bueno), sin mirar la
// dirección del dominio sin MX (lo daba por inexistente) y con un fallo del DNS tomado por
// un dominio que no existe.
func TestComprobarElCorreo(t *testing.T) {
	d := &dnsCorreo{
		mx: map[string][]*net.MX{
			"ejemplo.es":    {{Host: "mx1.ejemplo.es.", Pref: 10}, {Host: "mx2.ejemplo.es.", Pref: 20}},
			"nulo.es":       {{Host: ".", Pref: 0}},
			"xn--ao-zja.es": {{Host: "mx.xn--ao-zja.es.", Pref: 5}},
		},
		host: map[string]bool{"sinmx.es": true},
	}
	w := WebCorreo{DNS: d}
	ctx := t.Context()
	c, err := w.ComprobarCorreo(ctx, "Ana Ruiz <ana@ejemplo.es>")
	if err != nil || c.Correo != "ana@ejemplo.es" || c.Dominio != "ejemplo.es" || !slices.Equal(c.Servidores, []string{"mx1.ejemplo.es", "mx2.ejemplo.es"}) {
		t.Fatalf("con MX: %+v, %v", c, err)
	}
	if c, err := w.ComprobarCorreo(ctx, "pepe@año.es"); err != nil || c.Dominio != "xn--ao-zja.es" {
		t.Errorf("un dominio internacional: %+v, %v", c, err)
	}
	if c, err := w.ComprobarCorreo(ctx, "info@sinmx.es"); err != nil || len(c.Servidores) != 0 {
		t.Errorf("sin MX y con dirección: %+v, %v", c, err)
	}
	if _, err := w.ComprobarCorreo(ctx, "info@nulo.es"); !errors.Is(err, ErrNoRecibe) {
		t.Errorf("MX nulo: %v", err)
	}
	if _, err := w.ComprobarCorreo(ctx, "info@nada.es"); !errors.Is(err, ErrNoExiste) {
		t.Errorf("sin nada: %v", err)
	}
	for _, mal := range []string{"", "ana", "ana@", "ana@localhost", "ana@[192.0.2.1]", "a b@ejemplo.es"} {
		if _, err := w.ComprobarCorreo(ctx, mal); !errors.Is(err, ErrNoEsCorreo) {
			t.Errorf("%q: %v; quiero ErrNoEsCorreo", mal, err)
		}
	}
	for _, p := range d.preguntas {
		if strings.Contains(p, "@") || strings.Contains(p, "ana") {
			t.Errorf("se preguntó por el buzón: %q", p)
		}
	}
	d.falla = &net.DNSError{Err: "server misbehaving", Name: "ejemplo.es", IsTemporary: true}
	if _, err := w.ComprobarCorreo(ctx, "ana@ejemplo.es"); err == nil || errors.Is(err, ErrNoExiste) || errors.Is(err, ErrNoRecibe) {
		t.Errorf("con el DNS fallando: %v", err)
	}
}
