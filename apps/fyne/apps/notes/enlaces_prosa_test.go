// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// correoConEnlaces monta un correo en una ventana con sus enlaces en el tabulador, y apunta lo
// que se abre.
func correoConEnlaces(t *testing.T, html string, ancho float32) (*Prosa, fyne.Window, *[]string) {
	t.Helper()
	test.NewTempApp(t)
	var abiertos []string
	p := NuevaProsa(LeerCorreo(html, OpcionesCorreo{ColoresPropios: true}))
	p.AlEnlace = func(h string) { abiertos = append(abiertos, h) }
	p.Elegible()
	p.Enlaces = ui.NuevosEnlacesDeTexto()
	p.Enlaces.AlAbrir = p.AlEnlace
	w := test.NewWindow(p)
	w.SetPadded(false)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(ancho, 600))
	return p, w, &abiertos
}

// Los enlaces de un correo son paradas del tabulador, en el orden en que se leen: cada uno una
// vez aunque parta de línea, con su nombre entero, y un botón, con su caja entera.
//
// VISTO EN ROJO: no había ninguna; con el teclado no se abría nada de un correo.
func TestLosEnlacesDeUnCorreoVanEnOrden(t *testing.T) {
	p, _, _ := correoConEnlaces(t, `<p>Mira <a href="https://a.example/">el primer enlace que es bastante largo</a>, `+
		`<a href="https://b.example/" style="display:inline-block;padding:10px 20px;background:#0f766e">Comprar</a> y `+
		`<a href="https://a.example/">otra vez</a>.</p>`+
		`<table><tr><td><a href="https://c.example/"><img src="cid:x" alt="El logo" width="40" height="40"></a></td>`+
		`<td><a href="mailto:ana@example.org">Escribe</a></td></tr></table>`, 220)
	es := p.enlacesColocados()
	dicen := make([]string, 0, len(es))
	for _, e := range es {
		dicen = append(dicen, e.Texto+" → "+e.Destino)
	}
	if deben := []string{
		"el primer enlace que es bastante largo → https://a.example/", "Comprar → https://b.example/",
		"otra vez → https://a.example/", "El logo → https://c.example/", "Escribe → mailto:ana@example.org",
	}; !slices.Equal(dicen, deben) {
		t.Fatalf("salen\n%q\ny son\n%q", dicen, deben)
	}
	if n := len(es[0].Cajas); n < 2 {
		t.Errorf("el que parte de línea lleva %d cajas", n)
	}
	_, letra := lineaCon(t, p.maq, "Comprar")
	if b := es[1]; len(b.Cajas) != 1 || b.Cajas[0].Tam.Width < letra.Ancho+39 || b.Cajas[0].Tam.Height < 38 {
		t.Errorf("el botón se rodea en %+v, y su letra mide %.1f", b.Cajas, letra.Ancho)
	}
	for _, e := range es {
		c := e.Cajas[0]
		if h := p.enlaceEn(c.Pos.AddXY(c.Tam.Width/2, c.Tam.Height/2)); h != e.Destino {
			t.Errorf("en el centro de %q se pulsa %q", e.Texto, h)
		}
	}
}

// Un enlace dentro de un `<pre>` que se desplaza de lado asoma al enfocarlo.
func TestUnEnlaceFueraDeLoQueSeVeAsoma(t *testing.T) {
	p, w, abiertos := correoConEnlaces(t, `<pre style="overflow-x:auto;white-space:pre">`+
		`una línea de registro muy muy muy larga que no cabe de ninguna manera <a href="https://z.example/">aquí</a></pre>`, 200)
	if len(p.lados.ds) != 1 {
		t.Fatalf("el correo no deja desplazar el <pre> de lado: %d", len(p.lados.ds))
	}
	w.Canvas().FocusNext()
	if x := p.lados.ds[0].X(); x == 0 {
		t.Error("no se ha desplazado")
	}
	es := p.enlacesColocados()
	if len(es) != 1 || es[0].Cajas[0].Tam.Width < 10 {
		t.Fatalf("enlaces: %+v", es)
	}
	w.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if !slices.Equal(*abiertos, []string{"https://z.example/"}) {
		t.Errorf("abre %q", *abiertos)
	}
}
