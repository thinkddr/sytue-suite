// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/nucleo/office"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// pendientesDeParidad son los comandos del registro común con los que la presentación de
// la web cuenta (o el registro da por suyos) y la cinta nativa de Diapos aún no, cada uno con
// su porqué. «web:» abre el motivo de los que la web tampoco pinta en su cinta (la medida
// está en `test/e2e/paridad-cinta-web.json`): no son una diferencia entre las dos. La prueba
// compara por IGUALDAD: cerrar una brecha obliga a quitarla de aquí y abrir una nueva obliga
// a anotarla.
var pendientesDeParidad = map[string]string{
	"aiPanel":       "web: el registro lo da para la presentación, pero el panel Asistente se abre desde el carril y no desde la cinta",
	"iafill":        "web: id heredado de «escribir con IA»; el panel Asistente del carril lo cubre",
	"scriptsManage": "los scripts de documento (administrar y ejecutar scripts) no tienen todavía control en la cinta nativa; llegaron a la web con el registro de comandos de scripts",

	"underlineStyle": "web: en el desplegable de los efectos de texto",
	"doubleStrike":   "web: ídem underlineStyle",

	"tableCellBg":     "web: las herramientas de tabla salen solo con el cursor en una tabla",
	"tableCellValign": "web: ídem tableCellBg",
	"tableColLeft":    "web: ídem tableCellBg",
	"tableColRight":   "web: ídem tableCellBg",
	"tableDelCol":     "web: ídem tableCellBg",
	"tableDelRow":     "web: ídem tableCellBg",
	"tableDelete":     "web: ídem tableCellBg",
	"tableHeader":     "web: ídem tableCellBg",
	"tableMergeCells": "web: ídem tableCellBg",
	"tableRowAbove":   "web: ídem tableCellBg",
	"tableRowBelow":   "web: ídem tableCellBg",
	"tableSort":       "web: ídem tableCellBg",
	"tableSplitCell":  "web: ídem tableCellBg",
	"tableStyle":      "web: ídem tableCellBg",
	"tableToText":     "web: ídem tableCellBg",
}

// enTabla monta una caja con una tabla de 2 × 2 escribiéndose, con el cursor en su primera
// celda.
func enTabla(t *testing.T) (*Editor, *editor.Contexto) {
	t.Helper()
	e, ctx, _ := montar(t, `{"slides":[{"id":"a","boxes":[{"id":"t","x":10,"y":10,"w":60,"h":40,`+
		`"html":"<table><tbody><tr><td>uno</td><td>dos</td></tr><tr><td>tres</td><td>cuatro</td></tr></tbody></table>"}]}]}`)
	e.EmpezarEscritura("t")
	f := e.Folio()
	if f == nil {
		t.Fatal("la caja de la tabla no se puede escribir")
	}
	if !f.Formato().EnTabla {
		t.Fatal("el cursor no está en la tabla")
	}
	return e, ctx
}

// TestConElCursorEnUnaTablaSalenSusHerramientas: las quince, en «Insertar», y hacen lo suyo
// sobre la tabla de la caja, en un paso que se guarda.
func TestConElCursorEnUnaTablaSalenSusHerramientas(t *testing.T) {
	e, ctx := enTabla(t)
	ctx.IA = true
	for _, id := range editor.ComandosSinControl(Registro(e), ctx) {
		if strings.HasPrefix(id, "table") {
			t.Errorf("%s no tiene control con el cursor en una tabla", id)
		}
	}
	e.Mandar(editor.TablaEstilo, "media-green")
	e.Mandar(editor.TablaFilaDebajo, "")
	e.TerminarEscritura()
	h := e.m.caja(0, "t").HTML
	if n := strings.Count(h, "<tr"); n != 3 {
		t.Errorf("«Insertar fila debajo» deja %d filas y son 3: %s", n, h)
	}
	if !strings.Contains(h, `data-estilo-tabla="media-green encabezado filas"`) || strings.Count(h, "border-top: 1px solid rgb(") != 6 {
		t.Errorf("el estilo no llega a las seis celdas: %s", h)
	}
}

// TestUnaTablaImportadaSeEditaSinPerderSuAspecto: la de un .pptx (la que saca el importador,
// `office/model/pptx_tabla.go`) dice su CSS en cada celda. Se abre para escribir, y tras
// cambiarla siguen los colores, los bordes y las combinadas que traía.
func TestUnaTablaImportadaSeEditaSinPerderSuAspecto(t *testing.T) {
	const celda = `border-bottom:1px solid #FF0000;padding:5px 10px`
	e, _, _ := montar(t, comoJSON(Modelo{Diapos: []Diapo{{ID: "a", Cajas: []Caja{{
		ID: "t", X: 10, Y: 10, W: 60, H: 40,
		HTML: `<table style="border-collapse:collapse;width:100%;font:inherit"><tbody>` +
			`<tr><td style="background:#4472C4;` + celda + `"><b><span style="color:#FFFFFF">Mes</span></b></td><td style="background:#4472C4;` + celda + `">Ventas</td></tr>` +
			`<tr><td colspan="2" style="background:#FFFF00;` + celda + `;vertical-align:middle">Total</td></tr></tbody></table>`,
	}}}}}))
	antes := e.Serializar()
	e.EmpezarEscritura("t")
	if e.Folio() == nil {
		t.Fatal("la tabla importada no se puede escribir")
	}
	e.TerminarEscritura()
	if e.Serializar() != antes {
		t.Errorf("abrirla y cerrarla la reescribe:\n%s", e.Serializar())
	}
	e.EmpezarEscritura("t")
	e.Mandar(editor.TablaFilaDebajo, "")
	e.Mandar(editor.TablaFondo, "#DCFCE7")
	e.TerminarEscritura()
	h := e.m.caja(0, "t").HTML
	for quiero, veces := range map[string]int{"<tr": 3, "#FFFF00": 1, `colspan="2"`: 1, "border-collapse": 1, "rgb(220, 252, 231)": 1} {
		if n := strings.Count(strings.ToUpper(h), strings.ToUpper(quiero)); n != veces {
			t.Errorf("%q sale %d veces y tocaban %d: %s", quiero, n, veces, h)
		}
	}
	if strings.Count(strings.ToUpper(h), "#FF0000") < 3 {
		t.Errorf("se han perdido bordes: %s", h)
	}
}

// TestLaCintaDeDiaposTieneTodosLosComandosDeLaPresentacion: cada comando del registro
// común que existe en una presentación tiene su control en la cinta nativa, salvo los
// anotados arriba.
func TestLaCintaDeDiaposTieneTodosLosComandosDeLaPresentacion(t *testing.T) {
	e, ctx, _ := montar(t, `{"slides":[{"id":"a","boxes":[]}]}`)
	ctx.IA = true
	ctx.Bloques = &editor.BloquesDoc{} // sin servicio: el desplegable sale, inerte
	faltan := editor.ComandosSinControl(Registro(e), ctx)
	web := webref.SinControlEnLaWeb(t, office.Presentacion)
	if p := editor.CotejarParidad(faltan, pendientesDeParidad, web); len(p) > 0 {
		t.Errorf("la paridad de la cinta de Diapos con la web no cuadra:\n  %s", strings.Join(p, "\n  "))
	}
}

// TestLasPestanasDeDiaposSonLasDeLaWeb: las pestañas de la cinta de Diapos son, por IGUALDAD, las que la web pinta para ese tipo
// de documento (su copia de build de `pestanas.json`): mismas, mismo orden, mismo rótulo.
func TestLasPestanasDeDiaposSonLasDeLaWeb(t *testing.T) {
	web := []byte(webref.Read(t, editor.PestanasWeb))
	if p := editor.CotejarPestanas(Registro(nil), editor.Presentacion, web); len(p) > 0 {
		t.Error(strings.Join(p, "\n"))
	}
}
