// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// pedirFirmaDePrueba abre «Pedir firma» sobre /PDF/a.pdf contra ese servicio.
func pedirFirmaDePrueba(t *testing.T, servicio http.Handler) (*dialogoPedirFirma, fyne.Window) {
	t.Helper()
	srv := httptest.NewServer(servicio)
	t.Cleanup(srv.Close)
	p, w, _ := dialogoDePrueba(t, DialogoProteger)
	p.Idioma = "es"
	var d *dialogoPedirFirma
	fyne.DoAndWait(func() {
		p.dialogo.cerrar()
		p.doc = &Documento{pdf: api.NewPDF(srv.URL, srv.URL, nil, nil), ruta: "/PDF/a.pdf", fichero: api.File{Name: "a.pdf"}}
		p.abrirDialogo(DialogoPedirFirma)
		d = nuevoDialogoPedirFirma(p.dialogo)
		p.dialogo.pintar = d.vista
		p.dialogo.rehacer()
	})
	hasta(t, func() bool { return d.cargadas })
	return d, w
}

// botonDe es el botón de icono con ese nombre, en el diálogo como está.
func botonDe(t *testing.T, d *dialogoPedirFirma, nombre string) *ui.BotonIcono {
	t.Helper()
	for _, b := range deTipo[*ui.BotonIcono](d.a.cuerpo) {
		if b.Rotulo == nombre {
			return b
		}
	}
	t.Fatalf("no hay botón %q", nombre)
	return nil
}

// TestPedirFirmaAVariasEnOrden: se añaden personas, se ordenan y se quitan, se elige hasta
// cuándo y cada cuánto se recuerda, y al servicio le llega la cadena en ese orden.
func TestPedirFirmaAVariasEnOrden(t *testing.T) {
	s := &servicioDeFirmas{}
	d, _ := pedirFirmaDePrueba(t, s)
	fyne.DoAndWait(func() {
		if n := len(deTipo[*ui.BotonIcono](d.a.cuerpo)); n != 0 {
			t.Errorf("con una sola persona hay %d botones para ordenar", n)
		}
		anadir := func() {
			for _, b := range deTipo[*ui.Boton](d.a.cuerpo) {
				if b.Texto == "Añadir otra persona" {
					test.Tap(b)
					return
				}
			}
			t.Fatal("no se puede añadir a nadie más")
		}
		anadir()
		anadir()
		if len(d.firmantes) != 3 {
			t.Fatalf("hay %d campos", len(d.firmantes))
		}
		for i, quien := range []string{"ana@acme.eu", "irati@acme.eu", "leire@acme.eu"} {
			d.firmantes[i].PonerTexto(quien)
			if quiero := "Persona " + string(rune('1'+i)); d.firmantes[i].Rotulo != quiero {
				t.Errorf("el campo %d se llama %q", i, d.firmantes[i].Rotulo)
			}
		}
		if !botonDe(t, d, "Subir a la persona 1").Inerte || !botonDe(t, d, "Bajar a la persona 3").Inerte {
			t.Error("la primera se puede subir, o la última bajar")
		}
		test.Tap(botonDe(t, d, "Subir a la persona 3"))
		test.Tap(botonDe(t, d, "Quitar a la persona 1"))
		sels := deTipo[*ui.Selector](d.a.cuerpo)
		if len(sels) != 2 || sels[0].Rotulo != "Caduca" || sels[1].Rotulo != "Recordatorios" {
			t.Fatalf("selectores = %v", sels)
		}
		sels[0].AlElegir(2)
		sels[1].AlElegir(2)
		d.enviar()
	})
	hasta(t, func() bool { return !d.enviando && d.hecho+d.error != "" })
	s.mu.Lock()
	cuerpo := s.cuerpo
	s.mu.Unlock()
	firman := []any{map[string]any{"email": "leire@acme.eu"}, map[string]any{"email": "irati@acme.eu"}}
	if !reflect.DeepEqual(cuerpo["signers"], firman) || cuerpo["email"] != nil || cuerpo["expires_in_days"] != 14.0 || cuerpo["remind_every_days"] != 3.0 {
		t.Errorf("se pide %v", cuerpo)
	}
	if quiero := "Petición enviada a leire@acme.eu. Las demás personas la recibirán por turnos."; d.hecho != quiero {
		t.Errorf("dice %q %q", d.hecho, d.error)
	}
	if len(d.firmantes) != 1 || d.firmantes[0].Texto() != "" {
		t.Errorf("tras enviar quedan %d campos", len(d.firmantes))
	}
}

// TestCabenDiezFirmantes: el tope del servicio; con diez no se ofrece otro.
func TestCabenDiezFirmantes(t *testing.T) {
	d, _ := pedirFirmaDePrueba(t, &servicioDeFirmas{})
	fyne.DoAndWait(func() {
		for len(d.firmantes) < api.PDFMaxFirmantes {
			d.ponerFirmantes(append(d.firmantes, d.nuevoFirmante()))
		}
		for _, b := range deTipo[*ui.Boton](d.a.cuerpo) {
			if b.Texto == "Añadir otra persona" {
				t.Error("con diez se ofrece una undécima, que el servicio rechaza")
			}
		}
	})
}

// TestLaCadenaPedidaSaleJunta: las de una cadena salen juntas, por su turno y con hasta
// cuándo, aunque la segunda ya esté sobre la copia firmada por la primera.
func TestLaCadenaPedidaSaleJunta(t *testing.T) {
	d, _ := pedirFirmaDePrueba(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/pdf/signature-requests" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		x, _ := json.Marshal([]map[string]any{
			{"id": "p2", "status": "pendiente", "path": "/PDF/a (firmado).pdf", "recipient_email": "leire@acme.eu", "chain": "c1", "step": 1, "expires_at": "2026-09-30T10:00:00Z"},
			{"id": "p1", "status": "firmada", "path": "/PDF/a.pdf", "recipient_email": "irati@acme.eu", "chain": "c1", "expires_at": "2026-09-30T10:00:00Z"},
		})
		_, _ = io.WriteString(w, `{"received":[],"sent":`+string(x)+`}`)
	}))
	fyne.DoAndWait(func() {
		var filas []string
		for _, r := range deTipo[*ui.Rotulo](d.a.cuerpo) {
			if strings.HasSuffix(r.Texto, "@acme.eu") {
				filas = append(filas, r.Texto)
			}
		}
		if quiero := []string{"1. irati@acme.eu", "2. leire@acme.eu"}; !reflect.DeepEqual(filas, quiero) {
			t.Errorf("salen %q", filas)
		}
		caduca := 0
		for _, p := range deTipo[*ui.Parrafo](d.a.cuerpo) {
			if strings.HasPrefix(p.Texto, "Caduca el 30") {
				caduca++
			}
		}
		if caduca != 1 {
			t.Errorf("hasta cuándo se dice %d veces", caduca)
		}
	})
}
