// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package connectors

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/services/hub/internal/domain"
)

// deAna es el contexto de una petición al Hub de Ana, de la organización acme: los
// claims que el verificador del Hub deja en él.
func deAna() context.Context {
	return authn.Into(context.Background(), authn.Claims{Tenant: "acme", Subject: "ana"})
}

// conFuente es un Notes, Bases o ERP de mentira para el estado de la fuente: contesta
// en rutaEstadoFuente con `modo` para Ana (comprobando que el ámbito que le llega es el
// suyo en ese producto) y deja lo demás a `resto`. Con modo "", falla.
func conFuente(t *testing.T, producto, modo string, resto http.HandlerFunc) http.Handler {
	t.Helper()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != rutaEstadoFuente {
			resto(w, r)
			return
		}
		scope := storage.Scope{Tenant: "acme", Subject: "ana", Product: producto}
		if err := storage.ValidateRequestScope(r.Header, scope); err != nil {
			t.Errorf("%s: el ámbito no es el de Ana en %s: %v", producto, producto, err)
		}
		if r.Header.Get("Authorization") == "" {
			t.Errorf("%s: el estado se pide sin el token de quien pregunta", producto)
		}
		if modo == "" {
			http.Error(w, "caído", http.StatusServiceUnavailable)
			return
		}
		estado := storage.AppMigrationState{Version: 1}
		estado.Scope, estado.Mode = scope, modo
		if modo != fuenteLegacy {
			empezo := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
			estado.Epoch, estado.StartedAt, estado.Rows = "7b0b8a52-1f7e-4c55-9b7e-2d6f0f3c9a10", &empezo, 3
		}
		w.Header().Set("Content-Type", "application/json")
		if producto == "drive" {
			// Drive contesta el estado de antes, sin versión (storage.LegacyMigrationState).
			_ = json.NewEncoder(w).Encode(estado.LegacyMigrationState)
			return
		}
		_ = json.NewEncoder(w).Encode(estado)
	})
}

// deRegistros son los cuatro conectores cuya actividad sale de una fuente que puede
// congelarse, con lo que contesta su servicio por ruta: los recientes y la búsqueda (la
// misma ruta salvo en Drive), con un resultado cada uno.
var deRegistros = []struct {
	producto   string
	recientes  string
	respuestas map[string]string
	nuevo      func(url string) Searcher
}{
	{
		"notes", "/api/v1/notes/search",
		map[string]string{"/api/v1/notes/search": `{"notes":[{"id":"n1","notebook_id":"c1","title":"Lista de la compra","updated_at":"2026-11-30T10:00:00Z"}]}`},
		func(u string) Searcher { return NewNotesConnector(u, "https://notes.sytue.eu", time.Second) },
	},
	{
		"bases", "/api/v1/search",
		map[string]string{"/api/v1/search": `{"items":[{"id":"b1","name":"Clientes","updated_at":"2026-11-30T10:00:00Z"}]}`},
		func(u string) Searcher { return NewBasesConnector(u, "https://bases.sytue.eu", time.Second) },
	},
	{
		"erp", "/api/v1/search",
		map[string]string{"/api/v1/search": `{"items":[{"id":"r1","modelo":"factura_cliente","ref":"FAC-1","editado_en":"2026-11-30T10:00:00Z"}]}`},
		func(u string) Searcher { return NewERPConnector(u, "https://erp.sytue.eu", time.Second) },
	},
	{
		"drive", "/api/v1/recent",
		map[string]string{
			"/api/v1/recent": `{"items":[{"id":"f1","name":"Informe.txt","is_directory":false,"updated_at":"2026-11-30T10:00:00Z"}]}`,
			"/api/v1/search": `{"files":[{"id":"f1","name":"Informe.txt","updated_at":"2026-11-30T10:00:00Z"}]}`,
		},
		func(u string) Searcher { return NewDriveConnector(u, "https://drive.sytue.eu", time.Second) },
	},
}

// servir contesta lo de `respuestas` por ruta y apunta si se pidieron los recientes.
func servir(t *testing.T, producto, recientes string, respuestas map[string]string, pedidos *atomic.Bool) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		cuerpo, ok := respuestas[r.URL.Path]
		if !ok {
			t.Errorf("%s: ruta inesperada %s", producto, r.URL.Path)
		}
		if r.URL.Path == recientes && r.URL.Query().Get("q") == "" {
			pedidos.Store(true)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(cuerpo))
	}
}

// Con la fuente de la cuenta ya en el repositorio privado (congelada o privada), lo que
// el servicio tiene es lo de antes de pasar: la actividad reciente no lo enseña y ni se
// le pide. Con ella en `legacy`, sale como siempre. Y buscar con término sigue
// encontrando lo congelado, que es lo que la persona tenía.
//
// VISTO EN ROJO: sin preguntar el modo en Recent (devolviendo c.consultar directamente),
// «notes/frozen: Recent = 1 resultados (la búsqueda se pidió: true), quiero ninguno», y
// lo mismo con private y en bases, erp y drive; y preguntando con el ámbito cruzado
// (organización por sujeto), «notes: el ámbito no es el de Ana en notes: storage:
// request scope differs from authenticated scope»; y leyendo el estado solo en la forma
// de las apps (storage.AppMigrationState), el de Drive no se entiende: «drive/legacy:
// Recent: conector: decodificar respuesta de …: storage: invalid encrypted application
// record».
//
// Y no sale como vacío, sino como ErrFuentePrivada, que el fan-out da por
// SourceResult.Private: es lo que deja a One y a la web decir que falta.
// VISTO EN ROJO (2026-12-06): devolviendo `false, nil` como antes, «notes/frozen: Recent
// = (0, <nil>) (la búsqueda se pidió: false), quiero ninguno y ErrFuentePrivada», y lo
// mismo con private y en bases, erp y drive.
func TestLaActividadDeUnaFuenteQueNoEsLegacyNoSale(t *testing.T) {
	for _, p := range deRegistros {
		for _, modo := range []string{"frozen", "private", fuenteLegacy} {
			var buscado atomic.Bool
			srv := httptest.NewServer(conFuente(t, p.producto, modo, servir(t, p.producto, p.recientes, p.respuestas, &buscado)))
			c := p.nuevo(srv.URL)

			hits, err := c.Recent(deAna(), "tok", 5)
			if modo == fuenteLegacy {
				if err != nil || len(hits) != 1 || hits[0].Source != domain.Source(p.producto) {
					t.Errorf("%s/legacy: Recent = (%+v, %v), quiero su resultado", p.producto, hits, err)
				}
			} else if !errors.Is(err, ErrFuentePrivada) || len(hits) != 0 || buscado.Load() {
				t.Errorf("%s/%s: Recent = (%d, %v) (la búsqueda se pidió: %v), quiero ninguno y ErrFuentePrivada", p.producto, modo, len(hits), err, buscado.Load())
			}

			if modo == "frozen" {
				encontrados, err := c.Search(deAna(), "tok", "algo", 5)
				if err != nil || len(encontrados) != 1 {
					t.Errorf("%s/frozen: Search = (%d, %v), quiero lo congelado", p.producto, len(encontrados), err)
				}
			}
			srv.Close()
		}
	}
}

// Si no se puede saber el modo —el servicio no contesta, o la petición no dice de
// quién es—, la actividad de ese producto no sale y el origen falla: se dice que no
// respondió antes que enseñar lo que podría estar congelado.
//
// VISTO EN ROJO: tratando el fallo como «sigue en el servidor» (`return true, nil` tras
// el error de getJSONCon), «notes: con el estado caído, Recent = (1, <nil>), quiero
// (0, un error)»; y sin identidad como «sigue en el servidor», «notes: sin identidad,
// Recent = (1, <nil>), quiero (0, un error)». Lo mismo en bases, erp y drive.
func TestSinSaberElModoLaActividadNoSale(t *testing.T) {
	for _, p := range deRegistros {
		var buscado atomic.Bool
		srv := httptest.NewServer(conFuente(t, p.producto, "", servir(t, p.producto, p.recientes, p.respuestas, &buscado)))
		c := p.nuevo(srv.URL)
		if hits, err := c.Recent(deAna(), "tok", 5); err == nil || errors.Is(err, ErrFuentePrivada) || len(hits) != 0 || buscado.Load() {
			t.Errorf("%s: con el estado caído, Recent = (%d, %v), quiero (0, un error)", p.producto, len(hits), err)
		}
		buscado.Store(false)
		if hits, err := c.Recent(context.Background(), "tok", 5); err == nil || len(hits) != 0 || buscado.Load() {
			t.Errorf("%s: sin identidad, Recent = (%d, %v), quiero (0, un error)", p.producto, len(hits), err)
		}
		srv.Close()
	}
}
