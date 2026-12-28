// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestSeDiceConQueSelloSeFirmaraAqui: con el Drive en la bóveda, «Firmar» con un fichero de
// certificado dice antes de firmar quién sella, o que nadie; y lo pregunta una sola vez.
func TestSeDiceConQueSelloSeFirmaraAqui(t *testing.T) {
	for respuesta, quiere := range map[string]string{
		`{"disponible":true,"autoridad":"tsa.sytue.test"}`: "Con sello de tiempo de tsa.sytue.test",
		`{"disponible":false}`:                             "Sin sello de tiempo: este servicio no tiene autoridad",
	} {
		var preguntas atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet && r.URL.Path == "/api/v1/pdf/timestamp" {
				preguntas.Add(1)
				_, _ = io.WriteString(w, respuesta)
				return
			}
			w.WriteHeader(http.StatusNotFound)
		}))
		t.Cleanup(srv.Close)
		pdf, err := api.NewPDF(srv.URL, srv.URL, nil, srv.Client()).WithPrivateDrive(&privateDocumentData{})
		if err != nil {
			t.Fatal(err)
		}
		pdf.ConLocal(api.PDFLocal{Servicio: api.NewPDFSelloDelServicio(srv.URL, nil, srv.Client())})

		p, _, _ := dialogoDePrueba(t, DialogoProteger)
		var d *dialogoFirmar
		fyne.DoAndWait(func() {
			p.dialogo.cerrar()
			p.doc = &Documento{pdf: pdf, ruta: "/PDF/a.pdf", fichero: api.File{ID: "f9", Name: "a.pdf"}, datos: []byte("%PDF-1.7")}
			p.abrirDialogo(DialogoFirmar)
			d = nuevoDialogoFirmar(p.dialogo)
			d.modo = "certificado"
			p.dialogo.pintar = d.vista
			p.dialogo.rehacer()
			p.dialogo.rehacer() // antes de la respuesta: no se pregunta otra vez
		})
		dice := func() (textos []string) {
			fyne.DoAndWait(func() {
				todos(p.dialogo.cuerpo, func(o fyne.CanvasObject) {
					if x, ok := o.(*ui.Parrafo); ok {
						textos = append(textos, x.Texto)
					}
				})
			})
			return textos
		}
		hasta(t, func() bool {
			return slices.ContainsFunc(dice(), func(s string) bool { return strings.HasPrefix(s, quiere) })
		})
		if n := preguntas.Load(); n != 1 {
			t.Errorf("se ha preguntado %d veces por la autoridad", n)
		}
		fyne.DoAndWait(p.dialogo.cerrar)
	}
}

// TestLaFirmaSinSelloNoSaleCallada: si la autoridad no contesta, la firma hecha con un
// fichero sale sin sello, y la franja de después lo dice.
func TestLaFirmaSinSelloNoSaleCallada(t *testing.T) {
	p := NuevaPantalla(traductorES(t))
	p.Idioma = "es"
	aviso := func(sello, fallido string) string {
		h := http.Header{}
		h.Set("X-Sytue-Sello", sello)
		if fallido != "" {
			h.Set("X-Sytue-Sello-Fallido", fallido)
		}
		return p.avisoDe("firmar", api.PDFAplicado{Copia: true, Fichero: api.File{Name: "a (firmado).pdf"}, Cabecera: h}, "Guardado")
	}
	if got := aviso("no", "true"); got != "Firmado y guardado cifrado como «a (firmado).pdf», pero sin sello de tiempo: la autoridad de sellado no respondió." {
		t.Errorf("con la autoridad caída dice %q", got)
	}
	if got := aviso("si", ""); got != "Firmado con sello de tiempo y guardado cifrado como «a (firmado).pdf»." {
		t.Errorf("con sello dice %q", got)
	}
	if got := aviso("no", ""); !strings.HasPrefix(got, "Guardado como «a (firmado).pdf»") {
		t.Errorf("sin autoridad, que ya se dijo antes de firmar, dice %q", got)
	}
	// La edición local guarda en el disco, sin cifrar: no puede decir la frase de la web.
	p.SelloDeTiempo = &AjusteSello{}
	if got := aviso("no", "true"); !strings.HasPrefix(got, "Sin sello de tiempo. La autoridad de sellado no ha respondido.") || strings.Contains(got, "cifrado") {
		t.Errorf("la edición local dice %q", got)
	}
}
