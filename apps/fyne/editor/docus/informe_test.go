// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestInsertarUnInforme: el formulario ofrece las conexiones de Power BI de la organización y deja
// en el documento la tarjeta que escribe la web, que el folio entiende. Sin conexiones, lo dice.
func TestInsertarUnInforme(t *testing.T) {
	instancias := `{"instances":[{"id":"i0","template_key":"slack","name":"Slack"},{"id":"i1","template_key":"powerbi","name":"Ventas"},{"id":"i2","template_key":"powerbi","name":"Compras"}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/instances" {
			t.Errorf("pide %s", r.URL.Path)
		}
		_, _ = io.WriteString(w, instancias)
	}))
	defer srv.Close()
	a, _ := abrirParaEscribir(t, &servicioDocs{rol: "editor", html: "<p>Hola</p>"})
	hayBoton := func() bool {
		for _, p := range registroDocus("es").Visibles(editor.Documento) {
			for _, o := range piezasDe(p.Cuerpo(a.abierto.ctx)) {
				if b, ok := o.(*editor.BotonCinta); ok && b.Rotulo == "insert.powerBi" {
					return true
				}
			}
		}
		return false
	}
	if hayBoton() {
		t.Error("sin las integraciones no hay de dónde sacar conexiones y el botón sale")
	}
	a.Integraciones = api.NewIntegraciones(srv.URL, sesionDe("yo"), srv.Client())
	a.AbrirID("d1", "")
	f := a.abierto.folio
	if !hayBoton() {
		t.Error("la cinta no tiene el botón")
	}
	f.mover(punto{0, f.largo(0)}, false)
	cerrado := false
	o := cuerpoInforme(a.abierto.ctx, f, func() { cerrado = true })
	w := test.NewTempWindow(t, o)
	w.Resize(fyne.NewSize(400, 400))
	var campos []*ui.Entrada
	var insertar *ui.Boton
	var conexion *editor.SelectorCinta
	for _, x := range piezasDe(o) {
		switch x := x.(type) {
		case *ui.Entrada:
			campos = append(campos, x)
		case *ui.Boton:
			insertar = x
		case *editor.SelectorCinta:
			conexion = x
		}
	}
	if len(campos) != 2 || insertar == nil || conexion == nil || len(conexion.Opciones) != 2 || conexion.Valor != "i1" {
		t.Fatalf("el formulario: %d campos, %+v", len(campos), conexion)
	}
	if !insertar.Inerte {
		t.Error("sin el identificador del informe no se inserta nada")
	}
	conexion.AlElegir("i2")
	test.Type(campos[0], `  r"1 `)
	test.Type(campos[1], "área")
	if insertar.Inerte {
		t.Fatal("con el identificador, el botón sigue inerte")
	}
	test.Tap(insertar)
	quiero := `<p>Hola</p><div data-sytue-embed="" data-provider="powerbi" data-instance="i2" data-report="r&quot;1" data-group="área" contenteditable="false">` +
		`<div class="sytue-embed-fallback"><span class="sytue-embed-fallback-title">embed.powerbi.title</span><span class="sytue-embed-fallback-ref">r"1</span>` +
		`<span class="sytue-embed-fallback-note">embed.powerbi.note</span></div></div><p><br></p>`
	if got := f.Serializar(); got != quiero || !cerrado || !f.doc.Editable() {
		t.Errorf("cerrado %v, editable %v\n da     %s\n quiero %s", cerrado, f.doc.Editable(), got, quiero)
	}

	instancias = `{"instances":[]}`
	vacio := piezasDe(cuerpoInforme(a.abierto.ctx, f, func() {}))
	if p, ok := vacio[0].(*ui.Parrafo); !ok || len(vacio) != 1 || p.Texto != "insert.powerbi.none" {
		t.Errorf("sin conexiones enseña %+v", vacio)
	}
}

// TestElInformeEsElDeLaWeb: lo mismo que `buildEmbedHtml` con esos datos.
func TestElInformeEsElDeLaWeb(t *testing.T) {
	const web = `<div data-sytue-embed data-provider="powerbi" data-instance="i" data-report="a&quot;b&lt;c&gt;&amp;&#39;d" data-group="área" contenteditable="false">` +
		`<div class="sytue-embed-fallback"><span class="sytue-embed-fallback-title">Power BI report</span><span class="sytue-embed-fallback-ref">a&quot;b&lt;c&gt;&amp;&#39;d</span>` +
		`<span class="sytue-embed-fallback-note">The interactive content is shown in the editor.</span></div></div>`
	if got := rico.HTMLDeInforme("i", `a"b<c>&'d`, "área", "Power BI report", "The interactive content is shown in the editor."); got != web {
		t.Errorf("da     %s\nquiero %s", got, web)
	}
}
