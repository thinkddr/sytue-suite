// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

var estilosDePrueba = model.EstilosPropios{
	{ID: "Clausula", Nombre: "Cláusula", Tipo: "p", Base: "p", Siguiente: "Cuerpo", CSS: "font-size: 14pt; color: #1A5276;"},
	{ID: "Cuerpo", Nombre: "Cuerpo", Tipo: "p", Base: "p", CSS: "text-align: justify;"},
	{ID: "Capitulo", Nombre: "Capítulo", Tipo: "p", Base: "h1", Siguiente: "p", CSS: "color: #7D3C98;"},
	{ID: "Leyes", Nombre: "Leyes", Tipo: "c", CSS: "font-weight: 700; color: #C0392B;"},
}

func conEstilos(t *testing.T, cuerpo string) *Documento {
	t.Helper()
	d := Parse(model.CapaEstilos(estilosDePrueba) + cuerpo)
	if !d.Editable() {
		t.Fatalf("no se entiende: %v", d.NoEntendido())
	}
	return d
}

// cuerpoDe es el documento sin la capa de los estilos.
func cuerpoDe(d *Documento) string {
	return strings.TrimPrefix(d.HTML(), model.CapaEstilos(d.Estilos()))
}

// TestLosEstilosPropiosSeEntienden: lo que dejan los vectores que comparten la web y los ficheros se
// puede editar aquí y vuelve igual.
func TestLosEstilosPropiosSeEntienden(t *testing.T) {
	datos, err := os.ReadFile("../../../../frontend/packages/office/test/vectores/docus-estilos.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Casos []struct{ Nombre, Sale, Quedan string }
	}
	if err := json.Unmarshal(datos, &v); err != nil || len(v.Casos) == 0 {
		t.Fatalf("sin vectores: %v", err)
	}
	for _, c := range v.Casos {
		fuente := model.CapaEstilos(model.LeerEstilos(c.Quedan)) + c.Sale
		d := Parse(fuente)
		if !d.Editable() || d.HTML() != fuente {
			t.Errorf("%s: %v\n%s\n%s", c.Nombre, d.NoEntendido(), d.HTML(), fuente)
		}
		if n := len(d.Bloques()); n == 0 {
			t.Errorf("%s: sin bloques", c.Nombre)
		}
	}
}

func TestPonerUnEstiloPropio(t *testing.T) {
	for _, c := range []struct{ nombre, estilo, entra, sale, queda string }{
		{"a un párrafo", "Clausula", `<p>uno</p>`, `<p data-sytue-style="Clausula" style="font-size: 14pt; color: #1A5276;">uno</p>`, "Clausula"},
		{
			"a un título, que pierde el ancla del índice", "Clausula", `<h2 id="toc-1">uno</h2>`,
			`<p data-sytue-style="Clausula" style="font-size: 14pt; color: #1A5276;">uno</p>`, "Clausula",
		},
		{"uno basado en un título", "Capitulo", `<p>uno</p>`, `<h1 data-sytue-style="Capitulo" style="color: #7D3C98;">uno</h1>`, "Capitulo"},
		{
			"a un elemento de lista", "Clausula", `<ul><li>uno</li></ul>`,
			`<ul><li data-sytue-style="Clausula" style="font-size: 14pt; color: #1A5276;">uno</li></ul>`, "Clausula",
		},
		{
			"volver a Normal quita solo lo suyo", "p",
			`<p data-sytue-style="Clausula" style="font-size: 14pt; color: #1A5276; text-align: center;">uno</p>`, `<p style="text-align: center;">uno</p>`, "p",
		},
		{"y a un título", "h2", `<p data-sytue-style="Clausula" style="font-size: 14pt; color: #1A5276;">uno</p>`, `<h2>uno</h2>`, "h2"},
		{"en un elemento de lista, solo a Normal", "h2", `<ul><li data-sytue-style="Cuerpo" style="text-align: justify;">uno</li></ul>`, "", "Cuerpo"},
		{"uno que no existe", "Otro", `<p>uno</p>`, "", "p"},
		{"uno de carácter no es de párrafo", "Leyes", `<p>uno</p>`, "", "p"},
	} {
		d := conEstilos(t, c.entra)
		b := d.Bloques()[0]
		hecho := b.Editar().CambiarTipo(c.estilo)
		if hecho != (c.sale != "") {
			t.Errorf("%s: %v", c.nombre, hecho)
		}
		if c.sale == "" {
			c.sale = c.entra
		}
		if got := cuerpoDe(d); got != c.sale {
			t.Errorf("%s:\n%s\n%s", c.nombre, got, c.sale)
		}
		if got := d.Bloques()[0].Editar().EstiloDeParrafo(); got != c.queda {
			t.Errorf("%s: el cursor dice %q", c.nombre, got)
		}
	}
}

// TestIntroSigueElEstilo: al final de un párrafo con estilo propio nace otro con el que manda; en
// medio, con el mismo.
func TestIntroSigueElEstilo(t *testing.T) {
	const clausula = `<p data-sytue-style="Clausula" style="font-size: 14pt; color: #1A5276;">`
	const cuerpo = `<p style="text-align: justify;" data-sytue-style="Cuerpo">`
	for _, c := range []struct {
		entra string
		en    int
		sale  string
	}{
		{clausula + `uno</p>`, 3, clausula + `uno</p>` + cuerpo + `<br></p>`},
		{clausula + `uno</p>`, 1, clausula + `u</p>` + clausula + `no</p>`},
		{cuerpo + `uno</p>`, 3, cuerpo + `uno</p>` + cuerpo + `<br></p>`},
		{`<h1 data-sytue-style="Capitulo" style="color: #7D3C98;">uno</h1>`, 3, `<h1 data-sytue-style="Capitulo" style="color: #7D3C98;">uno</h1><p><br></p>`},
		{`<h1>uno</h1>`, 3, `<h1>uno</h1><p><br></p>`},
	} {
		d := conEstilos(t, c.entra)
		if _, ok := d.Bloques()[0].Editar().Partir(c.en); !ok || cuerpoDe(d) != c.sale {
			t.Errorf("%s en %d:\n%s\n%s", c.entra, c.en, cuerpoDe(d), c.sale)
		}
	}
}

func TestEstiloDeCaracter(t *testing.T) {
	const leyes = `<span data-sytue-style="Leyes" style="font-weight: 700; color: #C0392B;">`
	d := conEstilos(t, `<p>la <b><i>Ley</i> 1</b> dice</p>`)
	e := d.Bloques()[0].Editar()
	e.PonerEstiloDeTexto(3, 8, "Leyes")
	if got, want := cuerpoDe(d), `<p>la <i>`+leyes+`Ley</span></i>`+leyes+` 1</span> dice</p>`; got != want {
		t.Errorf("la negrita, que ya la da el estilo, sobra:\n%s\n%s", got, want)
	}
	e = d.Bloques()[0].Editar()
	if e.EstiloDeTexto(3, 8) != "Leyes" || e.EstiloDeTexto(4, 4) != "Leyes" || e.EstiloDeTexto(2, 8) != "" || e.EstiloDeTexto(1, 1) != "" {
		t.Error("el estilo del texto")
	}
	if got := e.FormatoParaEstilo(model.DeCaracter, 3, 6); got != "font-style: italic; font-weight: 700; color: #C0392B;" {
		t.Errorf("para crear otro: %q", got)
	}
	e.PonerEstiloDeTexto(3, 8, "Clausula") // no es de carácter: nada
	e.PonerEstiloDeTexto(3, 8, "")
	if got, want := cuerpoDe(d), `<p>la <i>Ley</i> 1 dice</p>`; got != want {
		t.Errorf("quitarlo:\n%s\n%s", got, want)
	}
}

// TestCambiarUnEstilo cambia todo lo que lo usa, menos lo de una sección que no se puede tocar.
func TestCambiarUnEstilo(t *testing.T) {
	const sec = `<section data-sytue-seccion="s1"><p data-sytue-style="Cuerpo" style="text-align: justify;">dos</p></section>`
	d := conEstilos(t, `<p data-sytue-style="Cuerpo" style="text-align: justify;">uno</p>`+sec)
	es := slices.Clone(d.Estilos())
	es[1].CSS = "text-align: center; margin-bottom: 6pt;"
	d.PonerEstilos(es, func(p *Protegida) bool { return p.ID == "s1" })
	if got, want := cuerpoDe(d), `<p data-sytue-style="Cuerpo" style="text-align: center; margin-bottom: 6pt;">uno</p>`+sec; got != want {
		t.Errorf("\n%s\n%s", got, want)
	}
	if b := d.Bloques()[0]; b.Abajo != 8 || !Parse(d.HTML()).Editable() {
		t.Errorf("6 pt de margen son 8 px: %v", b.Abajo)
	}
	if d.Estilos().De("Cuerpo").CSS != "text-align: center; margin-bottom: 6pt;" || !d.Guardable() {
		t.Error("la definición no ha cambiado")
	}
	d.PonerEstilos(d.Estilos().Sin("Cuerpo"), nil)
	if got := cuerpoDe(d); strings.Contains(got, "Cuerpo") {
		t.Error(got)
	}
	d.PonerEstilos(nil, nil)
	if strings.Contains(d.HTML(), model.AtributoEstilos) {
		t.Error("sin estilos no hay capa")
	}
}

func TestAbsorberParaCrear(t *testing.T) {
	d := conEstilos(t, `<p style="text-align: right;"><b><span style="color: rgb(1, 2, 3);">uno <i>dos</i></span></b></p>`)
	e := d.Bloques()[0].Editar()
	if got := e.FormatoParaEstilo(model.DeParrafo, 0, 0); got != "text-align: right; font-weight: 700; color: #010203;" {
		t.Error(got)
	}
	if !e.Absorber() || cuerpoDe(d) != `<p style="text-align: right;">uno <i>dos</i></p>` {
		t.Error(cuerpoDe(d))
	}
}
