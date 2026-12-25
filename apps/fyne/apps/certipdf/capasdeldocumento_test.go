// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// conCapas es una hoja con cuatro capas: «Fondo»; «Cotas» y «Muros», bajo el título «Plano»; y
// una sin nombre, que está bloqueada.
func conCapas() []byte {
	h := "/OC /A BDC 0 0 50 50 re f EMC /OC /B BDC 60 0 50 50 re f EMC /OC /C BDC 120 0 50 50 re f EMC /OC /D BDC 180 0 50 50 re f EMC"
	return pdfDeObjetos([]string{
		"<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [5 0 R 6 0 R 7 0 R 8 0 R] /D << /Order [5 0 R [(Plano) 6 0 R 7 0 R] 8 0 R] /OFF [6 0 R] /Locked [8 0 R] >> >> >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents 4 0 R /Resources << /Properties << /A 5 0 R /B 6 0 R /C 7 0 R /D 8 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(h), h),
		"<< /Type /OCG /Name (Fondo) >>", "<< /Type /OCG /Name (Cotas) >>", "<< /Type /OCG /Name (Muros) >>", "<< /Type /OCG /Name () >>",
	})
}

func conPanelDeCapas(t *testing.T, datos []byte) (*Pantalla, *panelEditar, *driveDePrueba, fyne.Window) {
	t.Helper()
	p, d, w := abrirDeVerdad(t, datos)
	fyne.DoAndWait(func() { p.abrirPanel(PanelEditar) })
	e := p.panel.editarP
	e.leido(t, nil)
	return p, e, d, w
}

// leido espera a que esté guardado y leído lo último, que no es `antes`.
func (e *panelEditar) leido(t *testing.T, antes *Contenido) {
	t.Helper()
	p := e.l.pant
	hasta(t, func() bool {
		return p.Contenido != antes && !p.Trabajando && e.de == p.Contenido && !e.cargando || p.Error != ""
	})
	if e.analisis == nil || p.Error != "" {
		t.Fatalf("no se lee: %q", p.Error)
	}
}

// lista es lo que dice el panel de cada capa: su sangría, si se ve y si no se deja tocar.
func (e *panelEditar) lista() (r []string) {
	todos(e.vista, func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *casillaNativa:
			s := strconv.Itoa(int(absoluta(x).X-absoluta(e.vista).X)) + " " + x.rotulo
			if x.marcada {
				s += " sí"
			}
			if x.Inerte {
				s += " fija"
			}
			r = append(r, s)
		case *ui.Parrafo:
			if x.Texto == "Plano" {
				r = append(r, "«Plano»")
			}
		}
	})
	return r
}

func (e *panelEditar) deMenu(t *testing.T, capa string) *ui.BotonIcono {
	t.Helper()
	var b *ui.BotonIcono
	todos(e.vista, func(o fyne.CanvasObject) {
		if x, es := o.(*ui.BotonIcono); es && x.Rotulo == "Opciones de la capa «"+capa+"»" {
			b = x
		}
	})
	if b == nil {
		t.Fatalf("no hay «%s»: %q", capa, e.lista())
	}
	return b
}

// abrirMenu abre el de esa capa con el teclado y dice qué ofrece; lo apagado, con un «-».
func (e *panelEditar) abrirMenu(t *testing.T, w fyne.Window, capa string) (map[string]*ui.ElementoMenu, []string) {
	t.Helper()
	b := e.deMenu(t, capa)
	suyos, dice := map[string]*ui.ElementoMenu{}, []string{}
	fyne.DoAndWait(func() {
		w.Canvas().Focus(b)
		b.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
		todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
			switch x := o.(type) {
			case *ui.ElementoMenu:
				suyos[x.Texto] = x
				if x.Inerte {
					dice = append(dice, "-"+x.Texto)
				} else {
					dice = append(dice, x.Texto)
				}
			case *ui.SeparadorMenu:
				dice = append(dice, "—")
			}
		})
	})
	return suyos, dice
}

func (e *panelEditar) elegir(t *testing.T, w fyne.Window, capa, que string) {
	t.Helper()
	m, dice := e.abrirMenu(t, w, capa)
	if m[que] == nil {
		t.Fatalf("no hay «%s»: %q", que, dice)
	}
	fyne.DoAndWait(func() { m[que].TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn}) })
}

func TestCapasDelDocumento(t *testing.T) {
	p, e, d, w := conPanelDeCapas(t, conCapas())
	var antes *Contenido
	mira := func(que string, quiero ...string) {
		t.Helper()
		e.leido(t, antes)
		antes = p.Contenido
		if hay := e.lista(); !slices.Equal(hay, quiero) {
			t.Fatalf("%s: %q; se espera %q", que, hay, quiero)
		}
	}
	enfocada := func(capa string) {
		t.Helper()
		if f := w.Canvas().Focused(); f != fyne.Focusable(e.deMenu(t, capa)) {
			t.Errorf("tiene el foco %T, no «%s»", f, capa)
		}
	}
	mira("al abrir", "9 Fondo sí", "«Plano»", "25 Cotas", "25 Muros sí", "9 Capa sin nombre sí fija")
	if _, dice := e.abrirMenu(t, w, "Fondo"); strings.Join(dice, " ") != "Renombrar -Subir Bajar Borrar con su contenido — Juntar con «Cotas» Juntar con «Muros» Juntar con «Capa sin nombre»" {
		t.Errorf("se ofrece %q", dice)
	}
	fyne.DoAndWait(func() { w.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape}) })

	e.elegir(t, w, "Fondo", "Bajar")
	mira("al bajar", "«Plano»", "25 Cotas", "25 Muros sí", "9 Fondo sí", "9 Capa sin nombre sí fija")
	enfocada("Fondo")
	fyne.DoAndWait(func() {
		w.Canvas().Unfocus()
		test.Tap(e.mandos.puestos["ver 6"].(*casillaNativa))
	})
	mira("al enseñar", "«Plano»", "25 Cotas sí", "25 Muros sí", "9 Fondo sí", "9 Capa sin nombre sí fija")
	if w.Canvas().Focused() != nil {
		t.Error("con el ratón no hay foco que devolver")
	}
	e.elegir(t, w, "Fondo", "Subir")
	mira("al subir", "9 Fondo sí", "«Plano»", "25 Cotas sí", "25 Muros sí", "9 Capa sin nombre sí fija")

	e.elegir(t, w, "Muros", "Juntar con «Fondo»")
	mira("al juntar", "9 Fondo sí", "«Plano»", "25 Cotas sí", "9 Capa sin nombre sí fija")
	enfocada("Capa sin nombre")
	e.elegir(t, w, "Fondo", "Borrar con su contenido")
	mira("al borrar", "«Plano»", "25 Cotas sí", "9 Capa sin nombre sí fija")
	enfocada("Cotas")
	e.elegir(t, w, "Cotas", "Juntar con «Capa sin nombre»")
	mira("con una sola", "9 Capa sin nombre sí fija")
	if _, dice := e.abrirMenu(t, w, "Capa sin nombre"); strings.Join(dice, " ") != "Renombrar -Subir -Bajar Borrar con su contenido" {
		t.Errorf("de una sola se ofrece %q", dice)
	}
	fyne.DoAndWait(func() { w.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape}) })
	fyne.DoAndWait(func() { accionDe(t, p.panel.raiz, "Aplanar las capas").AlPulsar() })
	mira("al aplanar")
	if w.Canvas().Focused() != nil {
		t.Error("el foco se queda en un botón que no está")
	}
	if d.versiones(d.ficheros[0].ID) < 2 {
		t.Error("no se guarda")
	}
}

func TestAlBorrarLaUltimaCapaElFocoPasaALaDeAntes(t *testing.T) {
	for _, repintar := range []bool{false, true} {
		p, e, _, w := conPanelDeCapas(t, conCapas())
		antes := p.Contenido
		m, _ := e.abrirMenu(t, w, "Capa sin nombre")
		fyne.DoAndWait(func() {
			m["Borrar con su contenido"].TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
			if repintar { // mientras se borra
				e.rehacer()
			}
		})
		e.leido(t, antes)
		if f := w.Canvas().Focused(); f != fyne.Focusable(e.deMenu(t, "Muros")) {
			t.Errorf("repintando %v, tiene el foco %T", repintar, f)
		}
	}
}

// Si al final no se borra, el cambio siguiente no se lleva el foco a otra.
func TestTrasNoPoderBorrarUnaCapaElFocoNoSeVa(t *testing.T) {
	p, e, _, w := conPanelDeCapas(t, conCapas())
	fyne.DoAndWait(func() { e.analisis.Capas[0].ID = 999 }) // el motor no la encuentra
	e.elegir(t, w, "Fondo", "Borrar con su contenido")
	hasta(t, func() bool { return p.Error != "" && !p.Trabajando })
	antes := p.Contenido
	e.elegir(t, w, "Muros", "Subir")
	e.leido(t, antes)
	if f := w.Canvas().Focused(); f != fyne.Focusable(e.deMenu(t, "Muros")) {
		t.Errorf("tiene el foco %T", f)
	}
}

func botonDeDialogo(t *testing.T, en fyne.CanvasObject, texto string) (b *ui.Boton) {
	t.Helper()
	todos(en, func(o fyne.CanvasObject) {
		if x, es := o.(*ui.Boton); es && x.Texto == texto {
			b = x
		}
	})
	if b == nil {
		t.Fatalf("no hay botón «%s»", texto)
	}
	return b
}

func TestCambiarElNombreDeUnaCapa(t *testing.T) {
	p, e, d, w := conPanelDeCapas(t, conCapas())
	responder := func(nombre, boton string) {
		t.Helper()
		e.elegir(t, w, "Cotas", "Renombrar")
		fyne.DoAndWait(func() {
			var campo *ui.Entrada
			dialogo := w.Canvas().Overlays().Top()
			todos(dialogo, func(o fyne.CanvasObject) {
				if x, es := o.(*ui.Entrada); es {
					campo = x
				}
			})
			if campo == nil || campo.Texto() != "Cotas" {
				t.Fatalf("se pregunta con %v", campo)
			}
			campo.PonerTexto(nombre)
			botonDeDialogo(t, dialogo, boton).AlPulsar()
		})
	}
	antes := d.versiones(d.ficheros[0].ID)
	leido := p.Contenido
	responder(" Cotas ", "Guardar")
	responder("Medidas", "Cancelar")
	if d.versiones(d.ficheros[0].ID) != antes || p.Trabajando {
		t.Error("se guarda sin haber cambiado nada")
	}
	responder(" Medidas ", "Guardar")
	e.leido(t, leido)
	if hay := e.lista(); !slices.Contains(hay, "25 Medidas") {
		t.Errorf("queda %q", hay)
	}
}

// Mientras se guarda y se vuelve a leer, los números de las capas no valen: se ven y no se tocan.
func TestLasCapasNoSeTocanMientrasSeLeen(t *testing.T) {
	p, e, _, _ := conPanelDeCapas(t, conCapas())
	fija := func(cuando string) {
		t.Helper()
		for _, x := range e.lista() {
			if x != "«Plano»" && !strings.HasSuffix(x, " fija") {
				t.Errorf("%s se deja tocar %q", cuando, x)
			}
		}
		if len(e.lista()) != 5 || !accionDe(t, e.vista, "Aplanar las capas").Inerte {
			t.Errorf("%s: %q", cuando, e.lista())
		}
		for _, x := range e.menuDeCapa(0, true).Elementos {
			if o, es := x.(*ui.ElementoMenu); es && !o.Inerte {
				t.Errorf("%s se ofrece «%s»", cuando, o.Texto)
			}
		}
	}
	fyne.DoAndWait(func() {
		p.Trabajando = true
		e.rehacer()
		fija("al guardar")
		p.Trabajando = false
		e.empezarALeer()
		e.rehacer()
		fija("al leer")
		// De otro documento no se enseñan las de antes.
		e.doc = nil
		e.empezarALeer()
		e.rehacer()
		if len(e.lista()) != 0 {
			t.Errorf("de otro documento: %q", e.lista())
		}
	})
}

// Las capas de antes no se siguen viendo en otra página, ni si al volver a leer no se puede.
func TestLasCapasDeAntesNoSeQuedan(t *testing.T) {
	_, e, _, _ := conPanelDeCapas(t, conCapas())
	antes := e.analisis
	fyne.DoAndWait(func() {
		e.l.PaginaActual = 2 // que no hay
		e.alCambiarPagina()
		if len(e.lista()) > 0 {
			t.Errorf("en otra página: %q", e.lista())
		}
	})
	hasta(t, func() bool { return !e.cargando })
	fyne.DoAndWait(func() {
		e.analisis = antes
		e.analizar()
	})
	hasta(t, func() bool { return !e.cargando })
	if hay := e.lista(); len(hay) > 0 || !strings.Contains(textoDe(e.vista), e.t("pdf.edit.failed")) {
		t.Errorf("sin poder leer: %q", hay)
	}
}
