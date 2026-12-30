// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido/montaje"
)

// TestRecorridoConSesion pulsa todo lo que se ve con los datos del servicio falso y
// cierra con Escape cada modal que se abre (ver `ui/recorrido`). El servicio es el de
// las secciones con una raíz que tiene de todo, y contesta vacío a lo demás: al pulsar
// se piden cosas que ningún otro test pide, y eso no es un fallo de la app.
func TestRecorridoConSesion(t *testing.T) {
	if dir := os.Getenv("SYTUE_CAPTURAS_PLAY"); dir != "" {
		capturarEscenasTiendaDrive(t, dir)
		return
	}
	secciones := servicioSecciones(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/recent" && r.URL.Query().Get("cursor") != "" {
			_, _ = io.WriteString(w, `{"items":[]}`) // el de las secciones da páginas sin fin
			return
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /api/v1/folders/raiz/children":
			_, _ = io.WriteString(w, `{"folders":[{"id":"c1","name":"Actas","is_directory":true,"path":"/Actas"}],`+
				`"files":[{"id":"f1","name":"acta.md","path":"/acta.md","size_bytes":10},{"id":"f2","name":"b.pdf","path":"/b.pdf","size_bytes":2048}]}`)
		case "GET /api/v1/folders/root", "GET /api/v1/favorites", "GET /api/v1/recent",
			"GET /api/v1/shared-with-me", "GET /api/v1/documents":
			secciones.Config.Handler.ServeHTTP(w, r)
		case "GET /api/v1/quota":
			_, _ = io.WriteString(w, `{"used_bytes":1048576,"quota_bytes":5368709120}`)
		case "GET /api/v1/trash", "GET /api/v1/team-drives", "GET /api/v1/storage/external":
			_, _ = io.WriteString(w, `{"items":[]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	p := pantallaDePrueba(t, srv)
	p.win.SetContent(p.Objeto())
	p.Arrancar(true)
	montaje.ComprobarRotacion(t, p.win, "drive", iconos.Drive, true)
	recorrido.Comprobar(t, p.win, 400)
}

func capturarEscenasTiendaDrive(t *testing.T, dir string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/recent" && r.URL.Query().Get("cursor") != "" {
			_, _ = io.WriteString(w, `{"items":[]}`)
			return
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /api/v1/folders/root":
			_, _ = io.WriteString(w, `{"id":"raiz","is_root":true}`)
		case "GET /api/v1/folders/raiz/children":
			_, _ = io.WriteString(w, `{"folders":[`+
				`{"id":"c1","name":"Proyectos 2026","is_directory":true,"path":"/Proyectos 2026","updated_at":"2026-09-24T10:15:00Z"},`+
				`{"id":"c2","name":"Diseño y marca","is_directory":true,"path":"/Diseño y marca","updated_at":"2026-09-23T16:40:00Z"},`+
				`{"id":"c3","name":"Contratos y legal","is_directory":true,"path":"/Contratos y legal","updated_at":"2026-09-22T09:10:00Z"},`+
				`{"id":"c4","name":"Presentaciones","is_directory":true,"path":"/Presentaciones","updated_at":"2026-09-20T14:25:00Z"}`+
				`],"files":[`+
				`{"id":"f1","name":"Memoria_anual_2026.pdf","path":"/Memoria_anual_2026.pdf","size_bytes":5033164,"updated_at":"2026-09-24T11:20:00Z"},`+
				`{"id":"f2","name":"Presupuesto_Q4_2026.ods","path":"/Presupuesto_Q4_2026.ods","size_bytes":1468006,"updated_at":"2026-09-24T09:45:00Z"},`+
				`{"id":"f3","name":"Presentación_producto.odp","path":"/Presentación_producto.odp","size_bytes":11744051,"updated_at":"2026-09-23T18:10:00Z"},`+
				`{"id":"f4","name":"Propuesta_clientes.odt","path":"/Propuesta_clientes.odt","size_bytes":2411724,"updated_at":"2026-09-23T13:05:00Z"},`+
				`{"id":"f5","name":"Guía_de_estilo.pdf","path":"/Guía_de_estilo.pdf","size_bytes":6815744,"updated_at":"2026-09-22T17:30:00Z"},`+
				`{"id":"f6","name":"Contrato_servicios_UE.pdf","path":"/Contrato_servicios_UE.pdf","size_bytes":860160,"updated_at":"2026-09-21T11:00:00Z"},`+
				`{"id":"f7","name":"Calendario_entregas.csv","path":"/Calendario_entregas.csv","size_bytes":131072,"updated_at":"2026-09-19T15:50:00Z"}`+
				`]}`)
		case "GET /api/v1/recent":
			_, _ = io.WriteString(w, `{"items":[`+
				`{"id":"f1","name":"Memoria_anual_2026.pdf","path":"/Memoria_anual_2026.pdf","size_bytes":5033164,"updated_at":"2026-09-24T11:20:00Z"},`+
				`{"id":"f2","name":"Presupuesto_Q4_2026.ods","path":"/Presupuesto_Q4_2026.ods","size_bytes":1468006,"updated_at":"2026-09-24T09:45:00Z"},`+
				`{"id":"f3","name":"Presentación_producto.odp","path":"/Presentación_producto.odp","size_bytes":11744051,"updated_at":"2026-09-23T18:10:00Z"},`+
				`{"id":"f4","name":"Propuesta_clientes.odt","path":"/Propuesta_clientes.odt","size_bytes":2411724,"updated_at":"2026-09-23T13:05:00Z"}`+
				`]}`)
		case "GET /api/v1/shared-with-me":
			_, _ = io.WriteString(w, `{"items":[`+
				`{"id":"s1","name":"Diseño producto v4","is_directory":true,"path":"/Diseño producto v4","permission":"edit","shared_by":"Elena Ruiz"},`+
				`{"id":"s2","name":"Auditoría_RGPD_2026.pdf","path":"/Auditoría_RGPD_2026.pdf","size_bytes":3250585,"permission":"view","shared_by":"Carlos Mendoza"},`+
				`{"id":"s3","name":"Hoja_de_ruta_Q4.odt","path":"/Hoja_de_ruta_Q4.odt","size_bytes":1992294,"permission":"edit","shared_by":"Marta Soler"}`+
				`]}`)
		case "GET /api/v1/favorites":
			_, _ = io.WriteString(w, `{"items":[`+
				`{"id":"c1","name":"Proyectos 2026","is_directory":true,"path":"/Proyectos 2026"},`+
				`{"id":"f1","name":"Memoria_anual_2026.pdf","path":"/Memoria_anual_2026.pdf","size_bytes":5033164},`+
				`{"id":"f5","name":"Guía_de_estilo.pdf","path":"/Guía_de_estilo.pdf","size_bytes":6815744},`+
				`{"id":"f2","name":"Presupuesto_Q4_2026.ods","path":"/Presupuesto_Q4_2026.ods","size_bytes":1468006}`+
				`]}`)
		case "GET /api/v1/documents":
			_, _ = io.WriteString(w, `{"documents":[`+
				`{"id":"d1","kind":"document","title":"Propuesta de clientes 2026","updated_at":"2026-09-24T10:00:00Z"},`+
				`{"id":"d2","kind":"spreadsheet","title":"Presupuesto Q4 2026","updated_at":"2026-09-24T09:15:00Z"},`+
				`{"id":"d3","kind":"presentation","title":"Presentación de producto","updated_at":"2026-09-23T17:30:00Z"}`+
				`]}`)
		case "GET /api/v1/quota":
			_, _ = io.WriteString(w, `{"used_bytes":19756849561,"quota_bytes":107374182400}`)
		case "GET /api/v1/trash", "GET /api/v1/team-drives", "GET /api/v1/storage/external":
			_, _ = io.WriteString(w, `{"items":[]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	p := pantallaDePrueba(t, srv)
	p.win.SetContent(p.Objeto())
	recorrido.AMedida(p.win)
	p.Arrancar(true)
	time.Sleep(250 * time.Millisecond)
	fyne.DoAndWait(func() { p.Repintar() })
	recorrido.GuardarEscena(t, p.win, dir, "901-unidad")

	p.IrASeccion(Recientes)
	time.Sleep(250 * time.Millisecond)
	fyne.DoAndWait(func() { p.Repintar() })
	recorrido.GuardarEscena(t, p.win, dir, "902-recientes")

	p.IrASeccion(CompartidoConmigo)
	time.Sleep(250 * time.Millisecond)
	fyne.DoAndWait(func() { p.Repintar() })
	recorrido.GuardarEscena(t, p.win, dir, "903-compartido")

	p.IrASeccion(Favoritos)
	time.Sleep(250 * time.Millisecond)
	fyne.DoAndWait(func() { p.Repintar() })
	recorrido.GuardarEscena(t, p.win, dir, "904-favoritos")
}
