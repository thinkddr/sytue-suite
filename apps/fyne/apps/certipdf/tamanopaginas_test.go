// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// motorQueYaMide dice a todo que las páginas ya medían eso, y apunta lo que se le pidió.
type motorQueYaMide struct {
	motorDeCapas
	pedido string
}

func (m *motorQueYaMide) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/api/v1/pdf/tools" {
		m.motorDeCapas.ServeHTTP(w, r)
		return
	}
	_ = r.ParseMultipartForm(1 << 20)
	var b strings.Builder
	campos := []string{"op", "papel", "orientacion", "contenido", "margen", "posicion", "paginas"}
	if r.FormValue("op") == "comprimir" {
		campos = []string{"op", "nivel", "web"}
	}
	for _, k := range campos {
		b.WriteString(r.FormValue(k) + "|")
	}
	m.pedido = b.String()
	w.WriteHeader(http.StatusUnprocessableEntity)
	_, _ = io.WriteString(w, `{"error":{"code":"pdf_size_same","message":"no"}}`)
}

func TestTamanoDeLasPaginas(t *testing.T) {
	m := &motorQueYaMide{}
	p, listo, objetos := dialogoConMotor(t, m, DialogoHerramientas)
	esperarRed(t, listo) // pregunta si se puede reconocer texto
	h := nuevoDialogoHerramientas(p.dialogo)
	p.dialogo.pintar = h.vista
	p.dialogo.rehacer()
	elegir := func(clave string, i int) {
		t.Helper()
		for _, o := range objetos() {
			if s, ok := o.(*ui.Selector); ok && s.Rotulo == p.t(clave) {
				s.AlElegir(i)
				p.dialogo.rehacer()
				return
			}
		}
		t.Fatalf("no está «%s»", clave)
	}
	escribir := func(clave, texto string) {
		t.Helper()
		var suya *ui.Entrada
		for _, o := range objetos() {
			if e, ok := o.(*ui.Entrada); ok && e.Rotulo == p.t(clave) {
				if clave != "pdf.dialog.organizar.pages" || e == h.tamano.paginas.entrada {
					suya = e // el de las páginas sale en otras dos secciones
				}
			}
		}
		if suya == nil {
			t.Fatalf("no se puede escribir «%s»", clave)
		}
		suya.PonerTexto(texto)
		p.dialogo.rehacer()
	}
	boton := func() *Accion { return accionesDe(objetos())["Cambiar el tamaño"][0] }
	mandar := func() string {
		t.Helper()
		if boton().Inerte {
			t.Fatal("no se puede pulsar")
		}
		boton().AlPulsar()
		esperarQue(t, listo, "la respuesta", func() bool { return p.dialogo == nil || p.dialogo.fallo != "" })
		return m.pedido
	}
	if got := mandar(); got != "tamano|595.28,841.89||ajustar||||" {
		t.Errorf("de serie manda %s", got)
	}
	if p.dialogo == nil || p.dialogo.fallo != "Esas páginas ya tienen ese tamaño." {
		t.Errorf("no dice que ya medían eso: %q", p.Error)
	}

	elegir("pdf.poster.paper", len(papelesDePagina)-1)
	escribir("pdf.tools.size.width", "254")
	escribir("pdf.tools.size.height", "50,8")
	elegir("layout.orientation", 1)
	elegir("pdf.tools.size.content", 2)
	elegir("pdf.dialog.firmar.posicion", 1)
	escribir("pdf.tools.size.margin", "12.7")
	escribir("pdf.dialog.organizar.pages", "1")
	if got := mandar(); got != "tamano|720,144|vertical|igual|36|superior-izquierda|1|" {
		t.Errorf("elegido, manda %s", got)
	}
	// Lo que no cabe en un PDF, o no deja sitio entre los márgenes, no se manda.
	for _, mal := range [][2]string{
		{"pdf.tools.size.margin", "26"},
		{"pdf.tools.size.margin", "a"},
		{"pdf.tools.size.width", "5081"},
		{"pdf.tools.size.height", "3"},
		{"pdf.tools.size.height", "-3"},
		{"pdf.dialog.organizar.pages", "0-99"},
	} {
		antes := map[string]string{"pdf.tools.size.margin": "12.7", "pdf.tools.size.width": "254", "pdf.tools.size.height": "50,8", "pdf.dialog.organizar.pages": "1"}[mal[0]]
		escribir(mal[0], mal[1])
		if !boton().Inerte {
			t.Errorf("%s = %s se puede mandar", mal[0], mal[1])
		}
		escribir(mal[0], antes)
	}
	elegir("pdf.poster.paper", len(papelesDePagina)-2)
	primera := p.Contenido.Paginas[0]
	if hoja := h.tamano.hoja(p.Contenido.Paginas); hoja != [2]float64{primera.Ancho, primera.Alto} || hoja[0] <= 0 {
		t.Errorf("la primera página mide %v", hoja)
	}
}

// Comprimir pide «para la web» solo con su casilla, y lo que ya se ve mientras baja se dice
// entre los datos del documento.
func TestComprimirParaLaWeb(t *testing.T) {
	m := &motorQueYaMide{}
	p, listo, objetos := dialogoConMotor(t, m, DialogoHerramientas)
	esperarRed(t, listo) // pregunta si se puede reconocer texto
	for _, quiero := range []string{"comprimir|equilibrada||", "comprimir|equilibrada|1|", "comprimir|equilibrada||"} {
		m.pedido = ""
		accionesDe(objetos())["Comprimir"][0].AlPulsar()
		esperarQue(t, listo, "la respuesta", func() bool { return p.dialogo == nil || p.dialogo.fallo != "" })
		if m.pedido != quiero {
			t.Errorf("manda %q; quería %q", m.pedido, quiero)
		}
		for _, o := range objetos() {
			if c, ok := o.(*casillaNativa); ok && c.rotulo == p.t("pdf.tools.compress.web") {
				c.AlPulsar()
			}
		}
	}
	for _, lleva := range []bool{false, true} {
		p.Contenido.Huella.ParaLaWeb = lleva
		hay := false
		for _, o := range objetosDe(nuevoDialogoProteger(p.dialogo).vista(600)) {
			r, ok := o.(*ui.Rotulo)
			hay = hay || ok && r.Texto == p.t("pdf.meta.web")
		}
		if hay != lleva {
			t.Errorf("para la web = %v, y se dice = %v", lleva, hay)
		}
	}
}
