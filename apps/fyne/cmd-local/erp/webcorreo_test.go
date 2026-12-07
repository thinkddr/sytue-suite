// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/apps/erp"
	localerp "git.sytue.eu/sytue/one/apps/nucleo/local/erp"
	"git.sytue.eu/sytue/one/apps/nucleo/local/red"
)

// dnsDePrueba contesta los MX de un dominio y nada más.
type dnsDePrueba map[string][]*net.MX

func (d dnsDePrueba) LookupMX(_ context.Context, nombre string) ([]*net.MX, error) {
	if mx, ok := d[nombre]; ok {
		return mx, nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: nombre, IsNotFound: true}
}

func (d dnsDePrueba) LookupHost(_ context.Context, host string) ([]string, error) {
	return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
}

// «Comprobar la web y el correo» de Sytue Office contra una web y un DNS de mentira: lo
// contestado llega a la pantalla, cada correo en su sitio, y cada fallo con el que ella
// sabe decir. Por el portero, con «Sin conexión», no sale nada y la pantalla dice que no
// se llegó.
// VISTO EN ROJO sin traducir los fallos del núcleo (llegaban todos como «no responde») y
// con el portero diciendo que la web no responde en vez de que no hay red.
func TestComprobarLaWebYElCorreoDesdeLaEdicion(t *testing.T) {
	ctx := context.Background()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<title>Ejemplo</title>"))
	}))
	t.Cleanup(srv.Close)
	cliente := srv.Client()
	tr := cliente.Transport.(*http.Transport).Clone()
	tr.DialContext = func(ctx context.Context, red, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, red, srv.Listener.Addr().String())
	}
	cliente.Transport = tr
	dns := dnsDePrueba{"example.com": {{Host: "mx.example.com.", Pref: 10}}, "nulo.es": {{Host: "."}}}
	falso := comprobarWebCorreoCon(func() localerp.WebCorreo { return localerp.WebCorreo{HTTP: cliente, DNS: dns} })

	r := falso(ctx, "example.com", []string{"ana@example.com", "info@nulo.es", "pepe@nada.es", "sin arroba"})
	if r.Web == nil || *r.Web != (erp.ComprobacionWeb{Pedida: "https://example.com", Final: "https://example.com", Estado: 200, Titulo: "Ejemplo"}) {
		t.Fatalf("la web: %+v", r.Web)
	}
	quiero := []erp.ComprobacionCorreo{
		{Correo: "ana@example.com", Servidores: []string{"mx.example.com"}},
		{Correo: "info@nulo.es", Fallo: erp.WebCorreoNoRecibe},
		{Correo: "pepe@nada.es", Fallo: erp.WebCorreoNoExiste},
		{Correo: "sin arroba", Fallo: erp.WebCorreoNoEsCorreo},
	}
	if !slices.EqualFunc(r.Correos, quiero, func(a, b erp.ComprobacionCorreo) bool {
		return a.Correo == b.Correo && a.Fallo == b.Fallo && slices.Equal(a.Servidores, b.Servidores)
	}) {
		t.Fatalf("los correos: %+v", r.Correos)
	}
	if r := falso(ctx, "otra-web.es", nil); r.Web == nil || r.Web.Fallo != erp.WebCorreoCertificado || r.Web.Pedida != "https://otra-web.es" {
		t.Errorf("un certificado de otro nombre: %+v", r.Web)
	}
	if r := falso(ctx, "ftp://x.es", nil); r.Web == nil || r.Web.Fallo != erp.WebCorreoNoEsWeb {
		t.Errorf("lo que no es una web: %+v", r.Web)
	}
	if r := falso(ctx, "", []string{"ana@example.com"}); r.Web != nil || len(r.Correos) != 1 {
		t.Errorf("sin web: %+v", r)
	}

	// Por el portero, como en la app.
	p := red.Abrir("")
	portero := comprobarWebCorreoCon(func() localerp.WebCorreo {
		return localerp.WebCorreo{HTTP: p.Puntual(red.WebYCorreo, ""), DNS: p.Resolvedor(red.WebYCorreo, "")}
	})
	if err := p.PonerSinConexion(true); err != nil {
		t.Fatal(err)
	}
	r = portero(ctx, "example.com", []string{"ana@example.com"})
	if r.Web == nil || r.Web.Fallo != erp.WebCorreoSinRed || len(r.Correos) != 1 || r.Correos[0].Fallo != erp.WebCorreoSinRed {
		t.Errorf("con «Sin conexión»: %+v %+v", r.Web, r.Correos)
	}
	if ds := p.Destinos(); len(ds) != 0 {
		t.Errorf("acabada la comprobación, el portero sigue abierto: %+v", ds)
	}

	for err, quiero := range map[error]erp.FalloWebCorreo{
		&net.OpError{Op: "dial", Err: errors.New("connection refused")}:           erp.WebCorreoNoResponde,
		&net.DNSError{Err: "server misbehaving", Name: "x.es", IsTemporary: true}: erp.WebCorreoSinRed,
		&net.DNSError{Err: "i/o timeout", Name: "x.es", IsTimeout: true}:          erp.WebCorreoNoResponde,
		context.DeadlineExceeded: erp.WebCorreoNoResponde,
	} {
		if got := falloWeb(err); got != quiero {
			t.Errorf("web, %v: %v; quiero %v", err, got, quiero)
		}
	}
}
