// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"regexp"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// Las reglas y los resultados son los de `test/docs-autoformato.test.ts` de la web.

func TestLasReglasDelAutoformato(t *testing.T) {
	for antes, q := range map[string]reglaDeBloque{
		"#": {estilo: "h1"}, "###": {estilo: "h3"}, ">": {estilo: "blockquote"},
		"-": {clase: rico.Vinetas}, "*": {clase: rico.Vinetas}, "+": {clase: rico.Vinetas},
		"1.": {clase: rico.Numerada, inicio: 1}, "4)": {clase: rico.Numerada, inicio: 4},
		"[]": {clase: rico.Casillas}, "[ ]": {clase: rico.Casillas}, "[\u00a0]": {clase: rico.Casillas},
		"[x]": {clase: rico.Casillas, hecha: true}, "[X]": {clase: rico.Casillas, hecha: true},
	} {
		if got, ok := reglaDelEspacio(antes, false); !ok || got != q {
			t.Errorf("%q: %+v %v", antes, got, ok)
		}
	}
	for _, s := range []string{"", "####", "#a", " #", "a -", "1", "1.5", "1234.", "[y]", "--"} {
		if r, ok := reglaDelEspacio(s, false); ok {
			t.Errorf("%q no es marca y da %+v", s, r)
		}
	}
	for s, q := range map[string]bool{"#": false, "-": false, "[ ]": true} {
		if _, ok := reglaDelEspacio(s, true); ok != q {
			t.Errorf("en una viñeta, %q: %v", s, ok)
		}
	}
	for texto, q := range map[string]struct {
		m      rico.Marca
		dentro string
		signos int
	}{
		"di **hola**": {rico.Negrita, "hola", 2}, "__dos palabras__": {rico.Negrita, "dos palabras", 2},
		"un *poco*": {rico.Cursiva, "poco", 1}, "(_así_": {rico.Cursiva, "así", 1}, "~~no~~": {rico.Tachado, "no", 2},
	} {
		if m, dentro, n, ok := reglaDelCierre(texto); !ok || m != q.m || dentro != q.dentro || n != q.signos {
			t.Errorf("%q: %v %q %d %v", texto, m, dentro, n, ok)
		}
	}
	for _, s := range []string{"**hola*", "snake_case_var_", "mi_variable_", "2*3*", "* hola*", "*hola *", "**", "hola*"} {
		if _, d, _, ok := reglaDelCierre(s); ok {
			t.Errorf("%q no cierra nada y da %q", s, d)
		}
	}
}

// tecleado escribe `teclas` una a una detrás del texto del bloque b.
func tecleado(t *testing.T, html string, b int, teclas string) *Folio {
	t.Helper()
	f := folioCon(t, html)
	f.mover(punto{b, f.largo(b)}, false)
	for _, r := range teclas {
		f.pag.TypedRune(r)
	}
	return f
}

// TestElAutoformatoAlEscribir: cada marca hace lo suyo y se sigue escribiendo dentro; lo que no
// es marca, o cae donde no se atienden, se queda como se tecleó.
func TestElAutoformatoAlEscribir(t *testing.T) {
	const casillas = `<ul data-checklist=""><li data-checked="0">`
	for _, c := range []struct {
		html   string
		b      int
		teclas string
		quiero string
	}{
		{`<p><br></p>`, 0, "# Hola", `<h1>Hola</h1>`},
		{`<p><br></p>`, 0, "> Hola", `<blockquote>Hola</blockquote>`},
		{`<p><br></p>`, 0, "- Hola", `<ul><li>Hola</li></ul>`},
		{`<p><br></p>`, 0, "1. Hola", `<ol><li>Hola</li></ol>`},
		{`<p><br></p>`, 0, "3) Hola", `<ol start="3"><li>Hola</li></ol>`},
		{`<p><br></p>`, 0, "[ ] Hola", casillas + `Hola</li></ul>`},
		{`<p><br></p>`, 0, "[x] Hola", `<ul data-checklist=""><li data-checked="1">Hola</li></ul>`},
		{`<ul><li>uno</li></ul><p><br></p>`, 1, "[] dos", `<ul><li>uno</li></ul>` + casillas + `dos</li></ul>`},
		{`<ul data-checklist=""><li data-checked="1">hecho</li></ul><p><br></p>`, 1, "- dos", `<ul data-checklist=""><li data-checked="1">hecho</li></ul><ul><li>dos</li></ul>`},
		{`<ul><li>uno</li><li><br></li></ul>`, 1, "[ ] dos", casillas + `uno</li><li data-checked="0">dos</li></ul>`},
		{`<p><br></p>`, 0, "Di **hola** y", `<p>Di <b>hola</b> y</p>`},
		{`<p><br></p>`, 0, "Di _sí_ y ~~a<b~~", `<p>Di <i>sí</i> y <strike>a&lt;b</strike></p>`},

		{`<p><br></p>`, 0, "Hola # a", `<p>Hola # a</p>`},
		{`<h2><br></h2>`, 0, "# a", `<h2># a</h2>`},
		{`<table><tbody><tr><td><p><br></p></td></tr></tbody></table>`, 0, "# a", `<table><tbody><tr><td><p># a</p></td></tr></tbody></table>`},
		{`<ol><li><br></li></ol>`, 0, "[ ] a", `<ol><li>[ ] a</li></ol>`},
		{`<p>*<b>a</b></p>`, 0, "* b", `<p>*<b>a* b</b></p>`}, // la apertura es de otro formato
		{`<p>2*3</p>`, 0, "*4", `<p>2*3*4</p>`},
	} {
		if got := tecleado(t, c.html, c.b, c.teclas).Serializar(); got != c.quiero {
			t.Errorf("%s + %q\n da     %s\n quiero %s", c.html, c.teclas, got, c.quiero)
		}
	}
}

// TestDeshacerElAutoformatoDejaLaMarca: el primer Ctrl+Z devuelve lo tecleado tal cual, con el
// cursor detrás; y rehacer, el formato.
func TestDeshacerElAutoformatoDejaLaMarca(t *testing.T) {
	for _, c := range []struct{ html, teclas, marca, hecho string }{
		{`<p><br></p>`, "## ", `<p>##&nbsp;</p>`, `<h2><br></h2>`},
		{`<p><br></p>`, "Di **hola**", `<p>Di **hola**</p>`, `<p>Di <b>hola</b></p>`},
	} {
		f := tecleado(t, c.html, 0, c.teclas)
		if got := f.Serializar(); got != c.hecho {
			t.Fatalf("%q da %s", c.teclas, got)
		}
		f.pag.TypedShortcut(&fyne.ShortcutUndo{})
		if got := f.Serializar(); got != c.marca || f.cur.p != f.largo(0) {
			t.Errorf("deshacer deja %s con el cursor en %d; quiero %s", got, f.cur.p, c.marca)
		}
		f.pag.TypedShortcut(&fyne.ShortcutRedo{})
		if got := f.Serializar(); got != c.hecho {
			t.Errorf("rehacer da %s", got)
		}
	}
}

// TestElAutoformatoSeApaga: con el botón de Revisar, que se recuerda por persona; y no actúa con
// el control de cambios, que no sabe de formato.
func TestElAutoformatoSeApaga(t *testing.T) {
	personal := editor.Personal
	editor.Personal = almacenDePrueba{}
	t.Cleanup(func() { editor.Personal = personal })
	if !editor.AutoformatoActivo() {
		t.Fatal("de fábrica está encendido")
	}
	f := folioCon(t, `<p><br></p>`)
	f.ctx.T, f.ctx.Loc = traductorDeParidad(t), "es"
	var boton *editor.BotonCinta
	for _, p := range registroDocus("es").Visibles(editor.Documento) {
		for _, o := range piezasDe(p.Cuerpo(f.ctx)) {
			if b, ok := o.(*editor.BotonCinta); ok && b.Rotulo == "Autoformato Markdown al escribir" {
				boton = b
			}
		}
	}
	if boton == nil || !boton.Activo {
		t.Fatal("la cinta no tiene el botón, o sale apagado")
	}
	test.Tap(boton)
	if boton.Activo || editor.AutoformatoActivo() {
		t.Error("el botón no lo apaga")
	}
	if got := tecleado(t, `<p><br></p>`, 0, "# a").Serializar(); got != `<p># a</p>` {
		t.Errorf("apagado, da %s", got)
	}
	test.Tap(boton)
	f.doc.PonerRastreo(true)
	f.pag.TypedRune('#')
	f.pag.TypedRune(' ')
	if e := f.bloques[0].Editar(); e.Bloque() != "p" || e.Texto() != "#\u00a0" {
		t.Errorf("con el control de cambios da <%s> con %q", e.Bloque(), e.Texto())
	}
}

// TestElBotonDeLasCasillas: `exec('listCheck')`. De viñetas a casillas, la lista entera; de
// casillas a párrafos, y lo que queda en la lista vuelve a viñetas; varios párrafos, a una lista
// propia que no se junta con la de viñetas de encima. La cinta lo ve.
func TestElBotonDeLasCasillas(t *testing.T) {
	const a, b = `<ul data-checklist=""><li data-checked="0">a</li>`, `<li data-checked="0">b</li></ul>`
	for _, c := range []struct {
		html         string
		desde, hasta punto
		quiero       string
		casillas     bool
	}{
		{`<ul><li>a</li><li>b</li></ul>`, punto{1, 1}, punto{1, 1}, a + b, true},
		{`<ol><li>a</li><li>b</li></ol>`, punto{0, 0}, punto{1, 1}, a + b, true},
		{`<ul><li>x</li></ul><p>a</p><p>b</p><p>y</p>`, punto{1, 0}, punto{2, 1}, `<ul><li>x</li></ul>` + a + b + `<p>y</p>`, true},
		{a + b, punto{1, 0}, punto{1, 0}, `<ul><li>a</li></ul><p>b</p>`, false},
		{`<ul data-checklist=""><li data-checked="1">a</li><li data-checked="0">b</li></ul>`, punto{0, 0}, punto{1, 1}, `<p>a</p><p>b</p>`, false},
	} {
		f := folioCon(t, c.html)
		f.anc, f.cur, f.conCursor = c.desde, c.hasta, true
		f.Mandar(editor.ListaCasillas, "")
		if got := f.Serializar(); got != c.quiero {
			t.Errorf("%s\n da     %s\n quiero %s", c.html, got, c.quiero)
		}
		if fm := f.Formato(); fm.Casillas != c.casillas || fm.Puntos {
			t.Errorf("%s: la cinta ve casillas=%v y viñetas=%v", c.html, fm.Casillas, fm.Puntos)
		}
		f.pag.TypedShortcut(&fyne.ShortcutUndo{})
		if got := f.Serializar(); got != c.html {
			t.Errorf("deshacer da %s", got)
		}
	}
	// Hacerla numerada le quita las casillas: si no, al volver a viñetas reaparecerían.
	f := folioCon(t, a+b)
	f.Mandar(editor.ListaNumero, "")
	if got := f.Serializar(); got != `<ol><li>a</li><li>b</li></ol>` {
		t.Errorf("a numerada da %s", got)
	}
}

// TestLaCasillaSePulsa: el clic en su margen la marca sin mover el cursor, y Ctrl+Alt+Intro las
// de la selección, o las desmarca si estaban todas hechas. En solo lectura no responde.
func TestLaCasillaSePulsa(t *testing.T) {
	f := folioCon(t, `<ul data-checklist=""><li data-checked="0">a</li><li data-checked="1">b</li><li data-checked="0">c</li></ul><p>d</p>`)
	w := test.NewTempWindow(t, f)
	w.Resize(fyne.NewSize(1000, 900))
	estados := func() (out []bool) {
		for i := range 3 {
			_, hecha := f.bloques[i].Casilla()
			out = append(out, hecha)
		}
		return out
	}
	debe := func(q ...bool) {
		t.Helper()
		if got := estados(); !slices.Equal(got, q) {
			t.Errorf("marcadas %v; quiero %v", got, q)
		}
	}
	enCasilla := func(i int) fyne.Position {
		ox, oy := f.pag.origen()
		r := pintarCasilla(f.cajas[i], ox, oy, f.escala())[0]
		return r.Position().AddXY(r.Size().Width/2, r.Size().Height/2)
	}
	clic := func(p fyne.Position) {
		f.pag.MouseDown(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: p}, Button: desktop.MouseButtonPrimary})
		f.pag.MouseUp(nil)
		f.pag.Tapped(&fyne.PointEvent{Position: p})
	}
	f.mover(punto{3, 1}, false)
	clic(enCasilla(0))
	debe(true, true, false)
	if (f.cur != punto{3, 1}) {
		t.Errorf("el clic en la casilla movió el cursor a %v", f.cur)
	}
	f.pag.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: enCasilla(0)}})
	mano := f.pag.Cursor()
	clic(enCasilla(0).AddXY(40, 0)) // en el texto: pone el cursor
	f.pag.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: enCasilla(0).AddXY(40, 0)}})
	debe(true, true, false)
	if f.cur.b != 0 || mano != desktop.PointerCursor || f.pag.Cursor() != desktop.TextCursor {
		t.Errorf("cursor en %v; ratón %v y %v", f.cur, mano, f.pag.Cursor())
	}

	intro := &desktop.CustomShortcut{KeyName: fyne.KeyReturn, Modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierAlt}
	f.anc, f.cur = punto{0, 0}, punto{2, 1}
	f.pag.TypedShortcut(intro)
	debe(true, true, true)
	f.pag.TypedShortcut(intro)
	debe(false, false, false)
	f.pag.TypedShortcut(&fyne.ShortcutUndo{})
	debe(true, true, true)

	f.ctx.SoloLectura = true
	clic(enCasilla(1))
	debe(true, true, true)
	f.pag.TypedShortcut(intro)
	debe(true, true, true)
}

// TestLosTrazadosSonLosDeLaWeb: los dos iconos que el catálogo aún no trae, copiados de
// `icons.tsx`.
func TestLosTrazadosSonLosDeLaWeb(t *testing.T) {
	web := webref.Read(t, "apps/frontend/packages/office/src/editor/icons.tsx")
	for clave, d := range map[string]string{"listCheck": editor.TrazoListaCasillas, "markdown": editor.TrazoMarkdown} {
		if m := regexp.MustCompile(clave + `:\s*'([^']+)'`).FindStringSubmatch(web); len(m) != 2 || m[1] != d {
			t.Errorf("%s no es el de la web: %q", clave, m)
		}
	}
}
