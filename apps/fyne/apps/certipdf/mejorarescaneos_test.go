// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"io"
	"net/http"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// motorSinEscaneos dice que no había nada que mejorar, y apunta lo que se le pidió.
type motorSinEscaneos struct {
	motorDeCapas
	pedido string
}

func (m *motorSinEscaneos) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/api/v1/pdf/tools" {
		m.motorDeCapas.ServeHTTP(w, r)
		return
	}
	_ = r.ParseMultipartForm(1 << 20)
	m.pedido = fmt.Sprintf("%s %q %q %q %q", r.FormValue("op"), r.FormValue("enderezar"), r.FormValue("papel"), r.FormValue("motas"), r.FormValue("paginas"))
	w.WriteHeader(http.StatusUnprocessableEntity)
	_, _ = io.WriteString(w, `{"error":{"code":"pdf_scans_fine","message":"no"}}`)
}

func TestMejorarEscaneos(t *testing.T) {
	m := &motorSinEscaneos{}
	p, listo, objetos := dialogoConMotor(t, m, DialogoHerramientas)
	esperarRed(t, listo) // pregunta si se puede reconocer texto
	selector := func(clave string) *ui.Selector {
		for _, o := range objetos() {
			if s, ok := o.(*ui.Selector); ok && s.Rotulo == p.t(clave) {
				return s
			}
		}
		t.Fatalf("no está «%s»", clave)
		return nil
	}
	boton := func() *Accion { return accionesDe(objetos())["Mejorar escaneos"][0] }
	enderezar := func() {
		for _, c := range casillasDe(objetos()) {
			if c.rotulo == p.t("pdf.tools.scans.straighten") {
				c.Tapped(&fyne.PointEvent{})
				return
			}
		}
		t.Fatal("no se puede elegir enderezar")
	}
	mandar := func() string {
		boton().AlPulsar()
		esperarQue(t, listo, "la respuesta", func() bool { return p.dialogo == nil || p.dialogo.fallo != "" })
		return m.pedido
	}
	if got := mandar(); got != `escaneos "1" "2" "1" ""` {
		t.Errorf("de serie manda %s", got)
	}
	if p.dialogo == nil || p.dialogo.fallo != "Esas páginas ya están bien: no había nada que mejorar." {
		t.Errorf("no dice que ya estaban bien: %q", p.Error)
	}
	enderezar()
	selector("pdf.tools.scans.paper").AlElegir(3)
	p.dialogo.pintar(400) // con las páginas escritas se rehace
	for _, o := range objetos() {
		if e, ok := o.(*ui.Entrada); ok && e.Rotulo == p.t("pdf.dialog.organizar.pages") {
			e.PonerTexto("2-3")
		}
	}
	if got := mandar(); got != `escaneos "" "3" "1" "2-3"` {
		t.Errorf("elegido, manda %s", got)
	}
	selector("pdf.tools.scans.paper").AlElegir(0)
	if boton().Inerte {
		t.Error("quitar solo las motas no se puede")
	}
	selector("pdf.tools.scans.specks").AlElegir(0)
	if !boton().Inerte {
		t.Error("sin nada que hacer se puede pulsar")
	}
}

func TestDeUnoLargoSeMejoranLasPrimeras(t *testing.T) {
	if s := nuevaMejoraDeEscaneos(nuevoCampoDePaginas(300, func() {})).campos()["paginas"]; s != "" {
		t.Errorf("de 300 manda %q", s)
	}
	if s := nuevaMejoraDeEscaneos(nuevoCampoDePaginas(301, func() {})).campos()["paginas"]; s != "1-300" {
		t.Errorf("de 301 manda %q", s)
	}
	// Y el diálogo se abre con ellas puestas.
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(301, "x"))
	p.abrirDialogo(DialogoHerramientas)
	hasta(t, func() bool { return p.dialogo != nil })
	if accionDe(t, p.dialogo.cuerpo, "Mejorar escaneos").Inerte {
		t.Error("no se puede pulsar")
	}
}

func TestSeDiceQuePaginasSeHanMejorado(t *testing.T) {
	p := NuevaPantalla(traductorES(t))
	r := api.PDFAplicado{Cabecera: http.Header{"X-Sytue-Enderezadas": {"1,3"}, "X-Sytue-Limpias": {"2"}}}
	if s := p.avisoDe("escaneos", r, "Guardado"); s != "Páginas enderezadas: 1,3 · Páginas limpias: 2 · Guardado" {
		t.Errorf("dice %q", s)
	}
}
