// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/consulta"
)

// origenFalso hace de servicio de documentos: contesta a cada conexión lo suyo y apunta lo
// que se le pide. Lo que no está en la lista contesta 502, que es un origen caído.
type origenFalso struct {
	tablas map[string]string
	visto  []string
	// alPedir corre en cada consulta, antes de contestar.
	alPedir func()
}

func (o *origenFalso) servicio(t *testing.T) *api.Docs {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			ID string `json:"connection_id"`
		}
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &p)
		o.visto = append(o.visto, r.Method+" "+r.URL.Path+" "+p.ID)
		if o.alPedir != nil {
			o.alPedir()
		}
		w.Header().Set("Content-Type", "application/json")
		if out, ok := o.tablas[p.ID]; ok {
			_, _ = io.WriteString(w, out)
			return
		}
		w.WriteHeader(http.StatusBadGateway)
		_, _ = io.WriteString(w, `{"code":"upstream_error","message":"x"}`)
	}))
	t.Cleanup(srv.Close)
	return api.NewDocs(srv.URL, nil, nil)
}

// deFueraConServicio es el libro de siempre con su servicio, sus avisos en una lista y las
// consultas en el mismo hilo.
func deFueraConServicio(t *testing.T, o *origenFalso) (*Lienzo, *editor.Contexto, *[]string) {
	t.Helper()
	c := abrirDeFuera(t)
	c.Externos = o.servicio(t)
	c.lanzar = func(f func()) { f() }
	var avisos []string
	tonos := map[ui.TonoAviso]string{ui.AvisoPeligro: "peligro", ui.AvisoAdvertencia: "ojo", ui.AvisoExito: "bien", ui.AvisoInfo: "info"}
	c.AlAviso = func(tono ui.TonoAviso, titulo, detalle string) {
		avisos = append(avisos, strings.TrimSpace(tonos[tono]+" "+titulo+" "+detalle))
	}
	ctx := &editor.Contexto{Tipo: editor.Hoja, Lienzo: c, Zoom: 100}
	c.Rejilla.Contexto = ctx
	return c, ctx, &avisos
}

const (
	deLaAPI   = `{"columns":[{"name":"n","type":"text"},{"name":"v","type":"number"}],"rows":[["a",1],["b",3],["c",2]]}`
	deLaBase  = `{"columns":[{"name":"z","type":"number"}],"rows":[[5]],"provenance":{"source":"sytue-bases","base_name":"CRM","table_name":"Clientes","granted_by":"Eva","granted_at":"2026-12-01T00:00:00Z","version":3}}`
	unSoloYes = `{"ok":true}`
)

func TestActualizarTodoTraeLasDosTablas(t *testing.T) {
	o := &origenFalso{tablas: map[string]string{"c1": deLaAPI, "c2": deLaBase}}
	c, ctx, avisos := deFueraConServicio(t, o)
	apagados := false
	o.alPedir = func() { apagados = c.botonesActualizar(ctx)[1].Inerte }
	c.botonesActualizar(ctx)[1].Tapped(nil)
	// Los pasos guardados se vuelven a aplicar: van ordenados de mayor a menor.
	if got := htmlDe(c.Libro, 0, "B3", "C3", "B4", "B5", "E3", "H1"); got != "b|3|c|a|5|x" {
		t.Errorf("queda %s", got)
	}
	if p := c.Libro.Externas()[1].Procedencia; p == nil || p.Quien != "Eva" || p.Version != 3 {
		t.Errorf("la procedencia es %+v", p)
	}
	if strings.Join(o.visto, ",") != "POST /api/v1/connectors/execute c1,POST /api/v1/connectors/execute c2" {
		t.Errorf("pide %v", o.visto)
	}
	if !apagados || c.botonesActualizar(ctx)[1].Inerte {
		t.Error("los botones no se apagan mientras se espera, o no se vuelven a encender")
	}
	if n := len(*avisos); n != 3 || (*avisos)[2] != "bien data.refresh.done" {
		t.Errorf("avisa %q", *avisos)
	}
}

func TestActualizarCuentaLoQueFalla(t *testing.T) {
	t.Run("una de dos", func(t *testing.T) {
		c, ctx, avisos := deFueraConServicio(t, &origenFalso{tablas: map[string]string{"c2": deLaBase}})
		c.botonesActualizar(ctx)[1].Tapped(nil)
		if got := (*avisos)[len(*avisos)-1]; got != "ojo data.refresh.partial extdata.adv.apiError.title extdata.adv.apiError.action" {
			t.Errorf("avisa %q", got)
		}
		if got := htmlDe(c.Libro, 0, "B3", "C3", "E3"); got != "a|1|5" {
			t.Errorf("la que falla no se queda como estaba: %s", got)
		}
	})
	t.Run("ninguna", func(t *testing.T) {
		c, ctx, avisos := deFueraConServicio(t, &origenFalso{tablas: map[string]string{"c1": unSoloYes, "c2": unSoloYes}})
		antes := c.Serializar()
		c.botonesActualizar(ctx)[1].Tapped(nil)
		if len(*avisos) != 1 || (*avisos)[0] != "peligro data.refresh.failed data.refresh.notATable" {
			t.Errorf("avisa %q", *avisos)
		}
		if c.Serializar() != antes || c.Libro.PuedeDeshacer() {
			t.Error("un origen que no contesta una tabla cambia la hoja")
		}
	})
}

func TestActualizarLaDeLaCelda(t *testing.T) {
	o := &origenFalso{tablas: map[string]string{"c1": deLaAPI, "c2": deLaBase}}
	c, ctx, avisos := deFueraConServicio(t, o)
	c.Rejilla.Seleccionar(4, 2, false) // E3, en la de Sytue Bases
	c.botonesActualizar(ctx)[0].Tapped(nil)
	if len(o.visto) != 1 || !strings.HasSuffix(o.visto[0], " c2") {
		t.Errorf("pide %v", o.visto)
	}
	c.Rejilla.Seleccionar(7, 0, false) // H1, en una tabla hecha a mano
	*avisos = nil
	c.botonesActualizar(ctx)[0].Tapped(nil)
	if len(o.visto) != 1 || len(*avisos) != 1 || (*avisos)[0] != "info data.refresh.noTable" {
		t.Errorf("fuera de una tabla externa pide %v y dice %q", o.visto, *avisos)
	}
}

// Mientras el origen contesta se puede cambiar de hoja: los datos van a la suya.
func TestActualizarNoEscribeEnOtraHoja(t *testing.T) {
	o := &origenFalso{tablas: map[string]string{"c1": deLaAPI, "c2": deLaBase}}
	c, ctx, avisos := deFueraConServicio(t, o)
	o.alPedir = func() {
		o.alPedir = nil
		c.Libro.Anadir("Otra")
	}
	c.botonesActualizar(ctx)[1].Tapped(nil)
	if len(c.Libro.f.hojas[1].celdas) != 0 || htmlDe(c.Libro, 0, "B3", "E3") != "b|5" {
		t.Error("los datos no van a su hoja")
	}
	if (*avisos)[len(*avisos)-1] != "bien data.refresh.done" || c.Rejilla.ext != nil {
		t.Errorf("avisa %q y elige %v", *avisos, c.Rejilla.ext)
	}
}

func TestActualizarSoloDondeSePuede(t *testing.T) {
	o := &origenFalso{tablas: map[string]string{"c1": deLaAPI, "c2": deLaBase}}
	c, ctx, avisos := deFueraConServicio(t, o)
	c.Libro.h().proteccion = &Proteccion{}
	c.botonesActualizar(ctx)[1].Tapped(nil)
	if len(o.visto) != 0 || len(*avisos) != 1 || !strings.HasPrefix((*avisos)[0], "info sheet.msg.protectedSheet") {
		t.Errorf("con la hoja protegida pide %v y dice %q", o.visto, *avisos)
	}
	c.Libro.h().proteccion = nil
	if c.Externos = nil; !c.botonesActualizar(ctx)[0].Inerte {
		t.Error("sin servicio se ofrece actualizar")
	}
	c.Externos = o.servicio(t)
	ctx.SoloLectura = true
	if !c.botonesActualizar(ctx)[1].Inerte {
		t.Error("en solo lectura se ofrece actualizar")
	}
}

// parrafosDe son los párrafos de un árbol, uno por línea.
func parrafosDe(o fyne.CanvasObject) string {
	var out []string
	for _, x := range todos(o) {
		if p, ok := x.(*ui.Parrafo); ok {
			out = append(out, p.Texto)
		}
	}
	return strings.Join(out, "\n")
}

// El panel de la tabla dice que lo que hay en ella viene de fuera.
func TestElPanelDeTablaDiceDeDondeVienen(t *testing.T) {
	c, ctx, _ := deFueraConServicio(t, &origenFalso{})
	c.T = func(k string, v i18n.Vars) string {
		if k == "extdata.bases.provenanceValue" {
			return v["base"].(string) + "/" + v["table"].(string) + "/" + v["who"].(string) + "/" + v["version"].(string)
		}
		return k
	}
	panel := func(i int) string {
		piezas := c.gestorTabla(ctx, c.Libro.Tablas()[i], func() {})
		out := make([]string, 0, len(piezas))
		for _, o := range piezas {
			out = append(out, parrafosDe(o))
		}
		return strings.Join(out, "\n")
	}
	if s := panel(1); !strings.Contains(s, "group.externalData: extdata.bases\nextdata.bases.provenance: CRM/Clientes/Ana/2") {
		t.Errorf("el panel de Tabla2 dice\n%s", s)
	}
	if s := panel(2); strings.Contains(s, "externalData") {
		t.Errorf("una tabla hecha a mano dice\n%s", s)
	}
}

func TestLosFallosDeUnOrigenSeCuentan(t *testing.T) {
	c := lienzoDePrueba()
	const (
		falloRed      = "extdata.advice.offline.title extdata.advice.offline.action"
		falloPeticion = "Falta la tabla. extdata.adv.badRequest.action"
	)
	casos := map[string]error{
		falloRed:                 io.ErrUnexpectedEOF,
		"data.refresh.notATable": api.ErrNoEsTabla,
		"data.refresh.error":     nil,
		falloPeticion:            &api.Error{Status: 400, Body: `{"code":"bad_request","message":"Falta la tabla."}`},
	}
	for quiero, err := range casos {
		if got := c.falloExterno(err, consulta.OrigenREST); got != quiero {
			t.Errorf("%v dice %q", err, got)
		}
	}
}
