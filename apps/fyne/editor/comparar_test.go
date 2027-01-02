// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// pruebaComparar es el cuadro abierto contra un servicio de prueba.
type pruebaComparar struct {
	x         *dialogoComparar
	pedido    []model.PeticionComparar
	busquedas []string
	puesto    []string
	avisos    []string
	ahora     string
	responde  string // el cuerpo de /compare; "" es un 500
}

func abrirPruebaComparar(t *testing.T) *pruebaComparar {
	t.Helper()
	p := &pruebaComparar{ahora: "<p>hoy</p>", responde: `{"html":"<p>marcado</p>","changes":2}`}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch ruta := strings.TrimPrefix(r.URL.Path, "/api/v1"); {
		case ruta == "/documents/d1/compare":
			var pet model.PeticionComparar
			_ = json.NewDecoder(r.Body).Decode(&pet)
			p.pedido = append(p.pedido, pet)
			if p.responde == "" {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_, _ = io.WriteString(w, p.responde)
		case ruta == "/documents":
			p.busquedas = append(p.busquedas, r.URL.Query().Get("kind")+":"+r.URL.Query().Get("q"))
			_, _ = io.WriteString(w, `{"documents":[{"id":"d1","kind":"document","title":"Este"},{"id":"d2","kind":"document","title":"Otro"}]}`)
		case strings.HasPrefix(ruta, "/documents/d2"):
			_, _ = io.WriteString(w, `{"state":{"registers":{"doc:html":{"value":"<p>el otro</p>"}}}}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	c := &Contexto{Tipo: Documento, Loc: "es", T: func(k string, _ i18n.Vars) string { return k }}
	c.Versiones = func(listo func([]api.DocVersion)) {
		listo([]api.DocVersion{{ID: "v2", Label: "Enviado", CreatedAt: time.Now()}, {ID: "v1", CreatedAt: time.Now()}})
	}
	c.Comparar = &Comparador{
		Servicio: Servicio{
			Svc: api.NewDocs(srv.URL, nil, srv.Client()), Lanzar: func(f func()) { f() }, T: c.T,
			Avisar: func(_ ui.TonoAviso, titulo string) { p.avisos = append(p.avisos, titulo) },
		},
		ID: "d1",
		Importar: func(_ context.Context, ap api.Apertura) (api.Importado, error) {
			if strings.HasSuffix(ap.Local, ".xlsx") {
				return api.Importado{Kind: "spreadsheet"}, nil
			}
			return api.Importado{Kind: "document", Content: "<p>del fichero</p>"}, nil
		},
		Elegir: func(listo func([]string)) { listo([]string{"/tmp/Contrato firmado.docx"}) },
		Ahora:  func() (string, string) { return p.ahora, "Ana" },
		Poner:  func(html string) bool { p.puesto = append(p.puesto, html); return true },
	}
	w := test.NewTempWindow(t, container.NewWithoutLayout())
	w.Resize(fyne.NewSize(900, 700))
	p.x = c.abrirComparar(w.Canvas())
	return p
}

// TestCompararConUnaVersion: lo que se manda al servicio, y que lo que vuelve se pone y se abre en
// el panel de revisión.
func TestCompararConUnaVersion(t *testing.T) {
	p := abrirPruebaComparar(t)
	if p.x.comparar.Inerte || len(p.x.version.Opciones) != 2 || !strings.HasPrefix(p.x.version.Opciones[1], "versions.untitled — ") {
		t.Fatalf("las versiones: %q", p.x.version.Opciones)
	}
	p.x.version.Elegida = 1
	p.x.hacer()
	quiero := model.PeticionComparar{HTML: "<p>hoy</p>", VersionID: "v1", Formato: true, Autor: "Ana"}
	if len(p.pedido) != 1 || p.pedido[0] != quiero {
		t.Fatalf("lo pedido: %+v", p.pedido)
	}
	if len(p.puesto) != 1 || p.puesto[0] != "<p>marcado</p>" || p.x.c.Panel != PanelRevision || p.x.d.Abierto() {
		t.Errorf("puesto %q, panel %v, abierto %v", p.puesto, p.x.c.Panel, p.x.d.Abierto())
	}
	if len(p.avisos) != 1 || p.avisos[0] != "compare.done" {
		t.Errorf("los avisos: %q", p.avisos)
	}
}

// TestCompararConOtroDocumentoOUnFichero: cada caso trae su contenido y su valor por defecto, que
// lo tocado a mano manda.
func TestCompararConOtroDocumentoOUnFichero(t *testing.T) {
	p := abrirPruebaComparar(t)
	p.x.con.AlElegir(conDocumento)
	if len(p.busquedas) != 1 || p.busquedas[0] != "document:" || len(p.x.otro.Opciones) != 1 || p.x.otro.Opciones[0] != "Otro" {
		t.Fatalf("los documentos, sin el abierto: %q %q", p.busquedas, p.x.otro.Opciones)
	}
	p.x.hacer()
	if quiero := (model.PeticionComparar{HTML: "<p>hoy</p>", Otro: "<p>el otro</p>", AbiertoEsOriginal: true, Formato: true, Autor: "Ana"}); len(p.pedido) != 1 || p.pedido[0] != quiero {
		t.Fatalf("lo pedido: %+v, avisos %q", p.pedido, p.avisos)
	}

	p = abrirPruebaComparar(t)
	p.x.con.AlElegir(conFichero)
	if !p.x.comparar.Inerte {
		t.Error("sin fichero no hay con qué comparar")
	}
	p.x.elegir.AlPulsar()
	p.x.hacer()
	if quiero := (model.PeticionComparar{HTML: "<p>hoy</p>", Otro: "<p>del fichero</p>", AbiertoEsOriginal: true, Autor: "Ana"}); len(p.pedido) != 1 || p.pedido[0] != quiero {
		t.Fatalf("lo pedido: %+v", p.pedido)
	}

	p = abrirPruebaComparar(t)
	p.x.formato.Tapped(&fyne.PointEvent{})
	p.x.con.AlElegir(conDocumento)
	if p.x.formato.Encendido {
		t.Error("lo tocado a mano se queda")
	}
}

// TestCompararCuandoNoSale: sin diferencias se dice; si falla, el documento cambió o no se entiende
// lo que vuelve, no se pone nada.
func TestCompararCuandoNoSale(t *testing.T) {
	for _, c := range []struct {
		nombre  string
		antes   func(*pruebaComparar)
		aviso   string
		abierto bool
	}{
		{"sin diferencias", func(p *pruebaComparar) { p.responde = `{"html":"","changes":0}` }, "compare.none", false},
		{"falla", func(p *pruebaComparar) { p.responde = "" }, "compare.error", true},
		{"alguien escribió mientras tanto", func(p *pruebaComparar) {
			vez := 0
			p.x.p.Ahora = func() (string, string) { vez++; return strings.Repeat("x", vez), "" }
		}, "compare.error", true},
		{"no es un texto", func(p *pruebaComparar) {
			p.x.con.AlElegir(conFichero)
			p.x.ruta = "/tmp/cuentas.xlsx"
			p.x.pintar()
		}, "compare.error", true},
		{"no se entiende", func(p *pruebaComparar) { p.x.p.Poner = func(string) bool { return false } }, "compare.error", false},
		{"no se puede importar", func(p *pruebaComparar) {
			p.x.con.AlElegir(conFichero)
			p.x.ruta = "/tmp/a.docx"
			p.x.pintar()
			p.x.p.Importar = func(context.Context, api.Apertura) (api.Importado, error) {
				return api.Importado{}, errors.New("roto")
			}
		}, "compare.error", true},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			p := abrirPruebaComparar(t)
			c.antes(p)
			p.x.hacer()
			if len(p.puesto) != 0 || len(p.avisos) != 1 || p.avisos[0] != c.aviso || p.x.d.Abierto() != c.abierto {
				t.Errorf("puesto %q, avisos %q, abierto %v", p.puesto, p.avisos, p.x.d.Abierto())
			}
			if p.x.comparar.Cargando {
				t.Error("el botón se queda esperando")
			}
		})
	}
}
