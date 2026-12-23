// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Los mismos casos que `rotulos.test.ts`.
var libroConRotulos = &Contenido{Rotulos: &motor.RotulosDelDocumento{
	Paginas: []string{"Portada", "i", "ii", "1", "2", "A-1", "", "1"},
}}

func TestComoSeLlamaUnaPagina(t *testing.T) {
	for n, quiere := range map[int]string{1: "Portada (1)", 2: "i (2)", 5: "2 (5)", 6: "A-1 (6)", 7: "7", 9: "9"} {
		if got := libroConRotulos.NombreDePagina(n); got != quiere {
			t.Errorf("la %d se llama %q; quería %q", n, got, quiere)
		}
	}
	if got := rotuloDe([]string{" iv ", "  "}, 1) + rotuloDe([]string{" iv ", "  "}, 2) + rotuloDe([]string{"i"}, 0); got != "iv20" {
		t.Errorf("con espacios, sin nada y fuera de sitio queda %q", got)
	}
	iguales := &Contenido{Rotulos: &motor.RotulosDelDocumento{Paginas: []string{"1", "2"}}}
	for _, c := range []*Contenido{nil, {}, iguales} {
		if c.rotulosQueDicen() != nil || c.NombreDePagina(2) != "2" {
			t.Errorf("%+v tiene nombres que no son su número", c)
		}
	}
	if libroConRotulos.rotulosQueDicen() == nil {
		t.Error("los del libro no dicen nada")
	}
}

func TestLaPaginaQueSeEscribe(t *testing.T) {
	rotulos := libroConRotulos.Rotulos.Paginas
	for escrito, quiere := range map[string]int{
		"ii": 3, " II ": 3, "a-1": 6, "1": 4, "3": 3, "(1)": 1, "1 (8)": 8, "99": 99, "portada": 1,
		"iii": 0, "": 0, "  ": 0, "2.7": 0,
	} {
		if n, ok := paginaEscrita(escrito, rotulos); n != quiere || ok != (quiere > 0) {
			t.Errorf("%q lleva a %d, %v; quería %d", escrito, n, ok, quiere)
		}
	}
	if n, ok := paginaEscrita("4", nil); n != 4 || !ok {
		t.Error("sin etiquetas, el 4 no es la cuarta")
	}
	if n, _ := paginaEscrita("a", []string{"A", "a"}); n != 2 {
		t.Error("con dos que se distinguen por la mayúscula, no es la escrita")
	}
}

// cajaDePagina es el campo de la cinta y lo que dice al lado.
func cajaDePagina(t *testing.T, b *Barra) (*ui.Entrada, string) {
	t.Helper()
	var campo *ui.Entrada
	var al string
	for _, o := range test.LaidOutObjects(b.gruposDeVer()[0]) {
		switch x := o.(type) {
		case *ui.Entrada:
			campo = x
		case *ui.Rotulo:
			if strings.Contains(x.Texto, "/") {
				al = x.Texto
			}
		}
	}
	if campo == nil {
		t.Fatal("no hay campo de página")
	}
	return campo, al
}

func TestLaCajaDeLaPaginaDiceSuNombre(t *testing.T) {
	b := NuevaBarra(identidad)
	b.Pagina, b.Total, b.Rotulos = 8, 8, libroConRotulos.Rotulos.Paginas
	var fue []int
	var noHay []string
	b.AlIrA = func(n int) { fue = append(fue, n) }
	b.AlNoEncontrar = func(s string) { noHay = append(noHay, s) }
	campo, al := cajaDePagina(t, b)
	if campo.Texto() != "1" || al != "(8 / 8)" {
		t.Errorf("dice %q %q", campo.Texto(), al)
	}
	// La cuarta también se llama «1»: salir del campo sin tocarlo no lleva a ella.
	campo.AlEnfocar(false)
	for _, v := range []string{"A-1", "xii", "8", " "} {
		campo.PonerTexto(v)
		campo.AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn})
		if campo.Texto() != "1" {
			t.Errorf("tras escribir %q el campo se queda con %q", v, campo.Texto())
		}
	}
	if !slices.Equal(fue, []int{6}) || !slices.Equal(noHay, []string{"xii"}) {
		t.Errorf("va a %v y no encuentra %v", fue, noHay)
	}
	b.Rotulos = nil
	if campo, al = cajaDePagina(t, b); campo.Texto() != "8" || al != "/ 8" {
		t.Errorf("sin etiquetas dice %q %q", campo.Texto(), al)
	}
}

// ponerTramo escribe los números y el prefijo de una fila.
func ponerTramo(f *filaDeRotulos, desde, prefijo, primero string) {
	f.desde.PonerTexto(desde)
	f.prefijo.PonerTexto(prefijo)
	f.primero.PonerTexto(primero)
}

// TestCambiarLasEtiquetasDePagina, con el motor de verdad: se guardan en el mismo fichero, se
// ven en el visor y se quitan.
func TestCambiarLasEtiquetasDePagina(t *testing.T) {
	p, d, w := abrirDeVerdad(t, paginasDeTexto(6, "texto"))
	abrir := func() (*dialogoAbierto, *dialogoRotulos) {
		a := abrirElDeVista(t, p, DialogoRotulos)
		r := nuevoDialogoRotulos(a)
		a.pintar = r.vista
		a.rehacer()
		return a, r
	}
	boton := func(a *dialogoAbierto, clave string) *ui.Boton {
		o := buscarEn(a.cuerpo, func(o fyne.CanvasObject) bool { b, ok := o.(*ui.Boton); return ok && b.Texto == p.t(clave) })
		if o == nil {
			return nil
		}
		return o.(*ui.Boton)
	}
	p.IrA(3)
	a, r := abrir()
	if !a.botonAplicar.Inerte || boton(a, "pdf.labels.clear") != nil || !r.filas[0].desde.Disabled() {
		t.Error("en uno sin etiquetas y sin tocar nada se puede aplicar, quitarlas o mover la primera")
	}
	estilo := func(k int) *ui.Selector {
		var hay []*ui.Selector
		todos(a.cuerpo, func(o fyne.CanvasObject) {
			if s, ok := o.(*ui.Selector); ok {
				hay = append(hay, s)
			}
		})
		return hay[k]
	}
	estilo(0).AlElegir(1)
	test.Tap(boton(a, "pdf.labels.add")) // desde la página que se mira
	p.PaginaActual = 1
	test.Tap(boton(a, "pdf.labels.add")) // y detrás del último
	if got := r.tramos(); len(got) != 3 || got[1].Desde != 3 || got[2].Desde != 4 || estilo(0).Valor() != "i, ii, iii" {
		t.Fatalf("los tramos añadidos son %+v", got)
	}
	papelera := func(pagina int) *ui.BotonIcono {
		return buscarEn(a.cuerpo, func(o fyne.CanvasObject) bool {
			b, ok := o.(*ui.BotonIcono)
			return ok && b.Rotulo == p.tv("pdf.labels.remove", i18n.Vars{"n": pagina})
		}).(*ui.BotonIcono)
	}
	if !papelera(1).Inerte || papelera(3).Inerte {
		t.Error("el de la primera página se deja quitar, o los demás no")
	}
	r.filas[2].desde.PonerTexto("6")
	r.poner(r.filas)
	if !boton(a, "pdf.labels.add").Inerte {
		t.Error("detrás de la última página se deja añadir otro")
	}
	r.filas[2].desde.PonerTexto("3")
	if !a.botonAplicar.Inerte || !strings.Contains(textoDe(a.cuerpo), p.t("pdf.labels.repeated")) {
		t.Error("dos tramos en la misma página se dejan aplicar, o no se dice por qué no")
	}
	// Fuera de sus topes se corrige a la vista, y no se manda.
	ponerTramo(r.filas[2], "60", "A-", "-4")
	pulsarDelPie(t, a)
	if d.versiones("opaco-1") != 1 || !r.filas[2].desde.Invalida || !r.filas[2].primero.Invalida ||
		r.filas[2].desde.Texto() != "6" || r.filas[2].primero.Texto() != "0" {
		t.Fatalf("queda %+v", r.tramos())
	}
	// Tocarlo le quita la marca, y sin estilo el primer número no cuenta: ni aunque no se entienda.
	r.filas[2].primero.PonerTexto("x")
	r.filas[2].desde.PonerTexto("5")
	if r.filas[2].desde.Invalida {
		t.Error("sigue marcado después de cambiarlo")
	}
	r.filas[2].primero.PonerTexto("")
	r.guardar()
	if !r.filas[2].primero.Invalida || r.filas[2].primero.Texto() != "0" {
		t.Error("un número en blanco se da por bueno")
	}
	estilo(2).AlElegir(5)
	if !r.filas[2].primero.Disabled() || r.filas[1].primero.Disabled() {
		t.Error("sin estilo no hay número que poner, y con él sí")
	}
	r.filas[2].primero.PonerTexto("x")
	pulsarDelPie(t, a)
	hasta(t, func() bool { return p.Contenido != nil && p.Contenido.Rotulos != nil && !p.Trabajando })
	if got := strings.Join(p.Contenido.Rotulos.Paginas, "|"); got != "i|ii|1|2|A-|A-" {
		t.Errorf("las páginas se llaman %s", got)
	}
	if p.dialogo != nil || d.versiones("opaco-1") != 2 || p.Aviso != p.t("pdf.labels.saved") {
		t.Errorf("diálogo %v, versiones %d, aviso %q", p.dialogo, d.versiones("opaco-1"), p.Aviso)
	}

	// Ctrl+G propone el nombre, y va por él.
	p.IrA(2)
	pedir := func(v string) string {
		p.pedirPagina()
		capa := w.Canvas().Overlays().Top()
		e := buscarEn(capa, func(o fyne.CanvasObject) bool { _, ok := o.(*ui.Entrada); return ok }).(*ui.Entrada)
		antes := e.Texto()
		e.PonerTexto(v)
		pulsarElDe(t, w, p.t("ui.save"))
		return antes
	}
	pedir("a-")
	if p.PaginaActual != 5 {
		t.Errorf("«a-» lleva a la %d", p.PaginaActual)
	}
	if antes := pedir("xii"); antes != "A-" || p.PaginaActual != 5 || !strings.Contains(p.Aviso, "«xii»") {
		t.Errorf("propone %q; «xii» lleva a la %d y dice %q", antes, p.PaginaActual, p.Aviso)
	}
	// Desde la caja, lo mismo; y encontrada una, el aviso ya no viene a cuento.
	p.barra.AlNoEncontrar("zz")
	if !strings.Contains(p.Aviso, "«zz»") {
		t.Errorf("desde la caja dice %q", p.Aviso)
	}
	p.barra.AlIrA(2)
	if p.Aviso != "" || p.PaginaActual != 2 {
		t.Errorf("va a la %d y sigue diciendo %q", p.PaginaActual, p.Aviso)
	}
	p.Aviso = "Guardado"
	p.barra.AlIrA(3)
	if p.Aviso != "Guardado" {
		t.Error("ir a otra página borra un aviso que no es ese")
	}
	hasta(t, func() bool { return p.hojas[1].estado == HojaDibujada })
	if p.barra.Rotulos == nil || p.hojas[1].AccessibilityLabel() != "ii (2)" || p.hojas[1].r.numero.s != "ii (2)" {
		t.Errorf("la cinta no se ha enterado, o la segunda hoja dice %q", p.hojas[1].AccessibilityLabel())
	}

	a, r = abrir()
	if len(r.filas) != 3 || !a.botonAplicar.Inerte {
		t.Fatalf("al volver hay %+v", r.tramos())
	}
	// Escribir en un campo enciende «Aplicar», y dejarlo como estaba lo apaga.
	for _, x := range []struct {
		prefijo string
		apagado bool
	}{{"B-", false}, {"A-", true}} {
		r.filas[2].prefijo.PonerTexto(x.prefijo)
		if a.botonAplicar.Inerte != x.apagado {
			t.Errorf("con el prefijo %q, apagado = %v", x.prefijo, a.botonAplicar.Inerte)
		}
	}
	test.Tap(papelera(3))
	if got := r.tramos(); len(got) != 2 || got[1].Desde != 5 {
		t.Errorf("quitado el segundo quedan %+v", got)
	}
	test.Tap(boton(a, "pdf.labels.clear"))
	pulsarDelPie(t, a)
	hasta(t, func() bool { return p.Contenido != nil && p.Contenido.Rotulos == nil && !p.Trabajando })
}

// Un documento cuyo primer tramo no es el de la primera página la enseña igual.
func TestLaPrimeraPaginaSiempreTieneTramo(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(3, "texto"))
	p.Contenido.Rotulos = &motor.RotulosDelDocumento{Tramos: []motor.TramoDeRotulos{{Desde: 2, Estilo: "R", Primero: 1}}}
	r := nuevoDialogoRotulos(abrirElDeVista(t, p, DialogoRotulos))
	if got := r.tramos(); len(got) != 2 || got[0] != sinRotulos || !r.igual || len(p.Contenido.Rotulos.Tramos) != 1 {
		t.Errorf("hay %+v, igual %v", got, r.igual)
	}
	// En el teléfono caben, en dos renglones; en ancho, en uno.
	estrecha, ancha := r.vistaDeFila(0, r.filas[0], 280).MinSize(), r.vistaDeFila(0, r.filas[0], 672).MinSize()
	if estrecha.Width > 280 || ancha.Width > 672 || estrecha.Height < 1.8*ancha.Height {
		t.Errorf("en 280 ocupa %v y en 672, %v", estrecha, ancha)
	}
	// Un campo a medio escribir no es un cero.
	r.filas[0].primero.PonerTexto("0")
	r.deAntes = fmt.Sprint(r.tramos())
	r.filas[0].primero.PonerTexto("")
	if r.igual {
		t.Error("borrar el número es no haber cambiado nada")
	}
}

// En los paneles la página se llama como en la cinta.
func TestLosPanelesLlamanALaPaginaPorSuNombre(t *testing.T) {
	c := documentoDePrueba()
	c.Adjuntos[0].Pagina = 0
	for i := range c.Total {
		if c.Rotulos == nil {
			c.Rotulos = &motor.RotulosDelDocumento{}
		}
		c.Rotulos.Paginas = append(c.Rotulos.Paginas, fmt.Sprintf("A-%d", i+1))
	}
	for _, panel := range []PanelActivo{PanelPaginas, PanelComentarios, PanelCampos, PanelAdjuntos} {
		p, _ := pantallaConDocumento(t, c, panel)
		dicho := textoDe(p.panel.Objeto())
		todos(p.panel.Objeto(), func(o fyne.CanvasObject) {
			if a, ok := o.(*Accion); ok {
				dicho += a.Texto + "\n"
			}
			if f, ok := o.(*filaMiniatura); ok {
				dicho += f.Nombre + "\n"
			}
		})
		if !strings.Contains(dicho, "A-1 (1)") {
			t.Errorf("el panel %v no dice «A-1 (1)»: %q", panel, dicho)
		}
	}
}
