// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/notes/model"
)

const (
	tabla2     = `<table><thead><tr><th>A</th></tr></thead><tbody><tr><td>uno</td></tr></tbody></table>`
	columnasUD = `<div data-columnas="2"><div data-columna=""><p>uno</p></div><div data-columna=""><p>dos</p></div></div>`
)

// TestLoQueDejaElNavegadorSePuedeEditar: el editor de la web es un `contenteditable`, y lo que
// guarda es lo que el navegador haya dejado: marcas vacías, envoltorios de más, saltos dentro de
// una negrita. Una nota así se edita también aquí, y sale con su texto y su formato.
//
// Las formas son de Chromium con las órdenes del editor de la web, pasadas por el saneador del
// servicio.
//
// VISTO EN ROJO: se comparaba el HTML letra a letra, y todas ellas se abrían en solo lectura
// —de 25.752 notas hechas así, 15.963—.
func TestLoQueDejaElNavegadorSePuedeEditar(t *testing.T) {
	for _, c := range []struct{ nombre, web, sale string }{
		{"negrita en una línea vacía", `<p>a</p><p><b><br/></b></p>`, `<p>a</p><p><br/></p>`},
		{"salto dentro de una negrita", `<p><b>a<br/>b</b></p>`, `<p><b>a<br/>b</b></p>`},
		{"cursiva dentro de una negrita", `<div><b>uno <i>dos</i> tres</b></div>`, `<div><b>uno <i>dos</i> tres</b></div>`},
		{"color por fuera de la marca", `<p><span style="color:#b91c1c">uno<sup>2</sup></span></p>`, `<p><span style="color:#b91c1c">uno</span><sup><span style="color:#b91c1c">2</span></sup></p>`},
		{"línea dentro de un punto", `<ul><li><div>uno</div></li></ul>`, `<ul><li>uno</li></ul>`},
		{"envoltorio alrededor de una lista", `<div><ul><li>uno</li></ul></div>`, `<ul><li>uno</li></ul>`},
		{"envoltorio centrado", `<div style="text-align:center"><ul><li>uno</li></ul></div>`, `<ul><li style="text-align:center">uno</li></ul>`},
		{"texto suelto detrás de una regla", `uno<hr/>dos`, `uno<hr/>dos`},
		{"blanco detrás de una fecha", `<time datetime="2026-11-24">24 nov</time> <p>x</p>`, `<time datetime="2026-11-24">24 nov</time> <p>x</p>`},
		{"sublista fuera de su punto", `<ul><li>a</li><ul><li>b</li></ul></ul>`, `<ul><li>a<ul><li>b</li></ul></li></ul>`},
		{"casilla en medio de un párrafo", `<p>pan<input type="checkbox"/> leche</p>`, `<p>pan</p><div class="task-row"><input type="checkbox"/> <span> leche</span></div>`},
		{"casilla suelta en la raíz", `<input type="checkbox"/> leche<p>fin</p>`, `<div class="task-row"><input type="checkbox"/> <span> leche</span></div><p>fin</p>`},
		{"título del desplegable borrado", `<details data-expandir=""><p>uno</p></details>`, `<details data-expandir=""><summary></summary><p>uno</p></details>`},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			if san := model.SanitizeHTML(c.web); normalizar(san) != normalizar(c.web) {
				t.Fatalf("el servicio no guarda esto así: %s", san)
			}
			d := LeerNota(c.web)
			if !d.Fiel() {
				t.Fatalf("se abre en solo lectura: %s", c.web)
			}
			got := d.ParaEditar().ParaGuardar()
			if normalizar(got) != normalizar(c.sale) {
				t.Errorf("sale\n  %s\ny tenía que salir\n  %s", got, c.sale)
			}
			if otra := LeerNota(got).ParaEditar().ParaGuardar(); otra != got {
				t.Errorf("cada vez que se guarda cambia:\n  %s\n  %s", got, otra)
			}
		})
	}
}

// TestDosNotasQueNoDicenLoMismo: el comparador deja pasar lo que se ve igual y nada más. Lo que
// aquí se diera por igual se perdería al guardar.
func TestDosNotasQueNoDicenLoMismo(t *testing.T) {
	for _, c := range [][2]string{
		{`<p>uno</p>`, `<p>dos</p>`},
		{`<p><b>uno</b></p>`, `<p>uno</p>`},
		{`<p><b>uno</b> dos</p>`, `<p><b>uno dos</b></p>`},
		{`<p><span style="color:#b91c1c">uno</span></p>`, `<p><span>uno</span></p>`},
		{`<p style="text-align:center">uno</p>`, `<p>uno</p>`},
		{`<ul><li style="text-align:center">uno</li></ul>`, `<ul><li>uno</li></ul>`},
		{`<ul><li style="text-align:center">a<ul><li>b</li></ul></li></ul>`, `<ul><li style="text-align:center">a<ul><li style="text-align:left">b</li></ul></li></ul>`},
		{`<p>uno<br/>dos</p>`, `<p>uno dos</p>`},
		{`<p>uno</p><p>dos</p>`, `<p>uno<br/>dos</p><p></p><p>x</p>`},
		{`<p>uno</p><p><br/></p>`, `<p>uno</p>`},
		{`<ul><li>uno</li></ul>`, `<ol><li>uno</li></ol>`},
		{`<ul><li>a<ul><li>b</li></ul></li></ul>`, `<ul><li>a</li><li>b</li></ul>`},
		{`<ul data-tipo="decisiones"><li>uno</li></ul>`, `<ul><li>uno</li></ul>`},
		{`<ul><li>a<hr/></li></ul>`, `<ul><li>a</li></ul><hr/>`},
		{`<h2>uno</h2>`, `<h3>uno</h3>`},
		{`<blockquote>uno</blockquote>`, `<p>uno</p>`},
		{`<pre>uno</pre>`, `<p>uno</p>`},
		{`<p><a href="https://a.es">uno</a></p>`, `<p><a href="https://b.es">uno</a></p>`},
		{`<p><img src="adjunto:1-a" alt="x"/></p>`, `<p><img src="adjunto:1-b" alt="x"/></p>`},
		{`<p><img src="adjunto:1-a" alt="x"/></p>`, `<p></p>`},
		{`<div class="task-row"><input type="checkbox" checked=""/> <span>a</span></div>`, `<div class="task-row"><input type="checkbox"/> <span>a</span></div>`},
		{`<p><span data-estado="gris">A</span></p>`, `<p><span data-estado="azul">A</span></p>`},
		{`<p><span data-estado="gris">A</span><span data-estado="gris">B</span></p>`, `<p><span data-estado="gris">AB</span></p>`},
		{`<p><time datetime="2026-11-24">hoy</time></p>`, `<p><time datetime="2026-11-25">hoy</time></p>`},
		{`<div data-panel="info"><p>a</p></div>`, `<div data-panel="error"><p>a</p></div>`},
		{`<div data-panel="info"><p>a</p><p>b</p></div>`, `<div data-panel="info"><p>a</p></div><p>b</p>`},
		{`<details data-expandir=""><summary>a</summary><p>b</p></details>`, `<details data-expandir=""><summary>x</summary><p>b</p></details>`},
		{columnasUD, `<p>uno</p><p>dos</p>`},
		{tabla2, `<p>A</p><p>uno</p>`},
		{`<table><tbody><tr><td colspan="2">a</td></tr></tbody></table>`, `<table><tbody><tr><td>a</td></tr></tbody></table>`},
		{`<p>uno<!-- x --></p>`, `<p>uno</p>`},
		{`<p>uno<video src="x"></video></p>`, `<p>uno</p>`},
		{`<p class="x">uno</p>`, `<p>uno</p>`},
	} {
		if diceLoMismoHTML(c[0], c[1]) || diceLoMismoHTML(c[1], c[0]) {
			t.Errorf("se dan por iguales:\n  %s\n  %s", c[0], c[1])
		}
	}
}

// TestSoloLoQueNoSeEntiendeQuedaSinTocar: con algo que el modelo no lleva —una cita dentro de
// otra, una tabla en una viñeta—, el resto de la nota se edita, y eso se guarda como llegó.
//
// VISTO EN ROJO: la nota entera se abría en solo lectura.
func TestSoloLoQueNoSeEntiendeQuedaSinTocar(t *testing.T) {
	for _, raro := range []string{
		`<blockquote><blockquote>#idea dentro</blockquote></blockquote>`,
		`<ul data-tipo="decisiones"><li>#idea` + tabla2 + `</li></ul>`,
		`<blockquote>` + columnasUD + `#idea</blockquote>`,
	} {
		d := LeerNota(`<p>uno</p>` + raro + `<p>dos</p>`)
		if !d.Fiel() {
			t.Fatalf("en solo lectura por %s", raro)
		}
		d = d.ParaEditar()
		if len(d.Bloques) != 3 || d.Bloques[1].Tipo != BloqueOpaco {
			t.Fatalf("bloques %+v", d.Bloques)
		}
		d.Insertar(Pos{0, 3}, " más", Tramo{})
		d.Insertar(Pos{2, 0}, "y ", Tramo{})
		if got, want := d.ParaGuardar(), `<p>uno más</p>`+raro+`<p>y dos</p>`; got != want {
			t.Errorf("sale\n  %s\ny tenía que salir\n  %s", got, want)
		}
		// Y cuenta como lo demás.
		if tags := hashtagsDe([]Nota{{Doc: d}}); len(tags) != 1 || tags[0].Tag != "idea" {
			t.Errorf("hashtags %v", tags)
		}
	}
	// Lo que el servicio no guardaría no se da por bueno de ninguna forma.
	for _, h := range []string{`<p>uno</p><blockquote><video src="x"></video></blockquote>`, `<p class="x">uno</p><p>dos</p>`, `<p>uno<!-- x --></p>`} {
		if LeerNota(h).Fiel() {
			t.Errorf("se puede guardar %s", h)
		}
	}
}

// TestLosEnlacesDeUnBloqueIntactoSiguenApuntando: guardar la nota no quita de `links[]` un
// enlace que está dentro de un bloque que no se edita.
func TestLosEnlacesDeUnBloqueIntactoSiguenApuntando(t *testing.T) {
	appURL := func(string) string { return "https://notes.example.org" }
	p := &Pantalla{AppURL: appURL}
	url := p.urlDeNota("c1", "n2", "")
	d := LeerNota(`<p>uno</p><blockquote><blockquote><a href="` + strings.ReplaceAll(url, "&", "&amp;") + `" target="_blank" rel="noopener noreferrer">otra</a></blockquote></blockquote>`)
	if !d.Fiel() || d.Bloques[1].Tipo != BloqueOpaco {
		t.Fatalf("bloques %+v", d.Bloques)
	}
	ls := enlacesSincronizados(api.Note{ID: "n1"}, d, appURL)
	if !slices.ContainsFunc(ls, func(l api.NoteLink) bool { return l.TargetID == "n2" && l.Label == "otra" }) {
		t.Errorf("enlaces %+v", ls)
	}
}

// TestAlinearUnaListaUnCodigoOUnaTarea: su alineación se guarda y vuelve.
//
// VISTO EN ROJO: la de la lista y la del código dejaban la nota en solo lectura al abrirla otra
// vez, y la de la tarea no se guardaba.
func TestAlinearUnaListaUnCodigoOUnaTarea(t *testing.T) {
	for _, c := range [][2]string{
		{`<ul><li>uno</li></ul>`, `<ul><li style="text-align:center">uno</li></ul>`},
		{`<pre>uno</pre>`, `<pre style="text-align:center">uno</pre>`},
		{`<div class="task-row"><input type="checkbox"/> <span>uno</span></div>`, `<div class="task-row" style="text-align:center"><input type="checkbox"/> <span>uno</span></div>`},
		// Lo de dentro de un punto centrado lo hereda en el navegador: aquí no se ha centrado.
		{`<ul><li>a<ul><li>b</li></ul></li></ul>`, `<ul><li style="text-align:center">a<ul><li style="text-align:left">b</li></ul></li></ul>`},
		// La primera línea de una nota nueva no tiene elemento.
		{`uno`, `<div style="text-align:center">uno</div>`},
	} {
		d := editar(t, c[0])
		d.Alinear(Pos{0, 0}, Pos{0, 0}, "center")
		quiero(t, d, c[1])
		if san := model.SanitizeHTML(d.ParaGuardar()); normalizar(san) != normalizar(c[1]) {
			t.Errorf("el servicio lo deja en %s", san)
		}
		if a := Leer(c[1]).Bloques[0].Alineacion; a != "center" {
			t.Errorf("vuelve con alineación %q", a)
		}
	}
}

// TestDosLineasSueltasNoSeJuntan: dos líneas sin elemento seguidas se guardan en dos.
//
// VISTO EN ROJO: duplicar la primera línea de una nota nueva dejaba «unouno».
func TestDosLineasSueltasNoSeJuntan(t *testing.T) {
	d := editar(t, "uno")
	d.DuplicarBloque(Pos{0, 0})
	quiero(t, d, "uno<div>uno</div>")
	d = editar(t, "uno<hr/>dos")
	d.Bloques = slices.Delete(d.Bloques, 1, 2)
	quiero(t, d, "uno<div>dos</div>")
}

// TestLosBlancosDelPrincipioNoSePierden: el espacio que abre un punto de lista o una cita, y la
// línea vacía que abre un bloque de código, vuelven.
//
// VISTO EN ROJO: el código perdía una línea en cada guardado.
func TestLosBlancosDelPrincipioNoSePierden(t *testing.T) {
	d := editar(t, `<ul><li>a <b>n</b></li></ul>`)
	d.Partir(Pos{0, 1})
	quiero(t, d, "<ul><li>a</li><li>\u00a0<b>n</b></li></ul>")
	d = editar(t, `<pre>uno</pre>`)
	d.Insertar(Pos{0, 0}, "\n", Tramo{})
	h := d.ParaGuardar()
	if got := Leer(model.SanitizeHTML(h)).Bloques[0].Texto(); got != "\nuno" {
		t.Errorf("de %q vuelve %q", h, got)
	}
}
