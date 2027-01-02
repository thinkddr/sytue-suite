// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

var estilosDePrueba = model.EstilosPropios{
	{ID: "Clausula", Nombre: "Cláusula", Tipo: "p", Base: "p", Siguiente: "Cuerpo", CSS: "font-size: 15pt; font-weight: 700; color: #1A5276; margin-bottom: 4pt;"},
	{ID: "Cuerpo", Nombre: "Cuerpo legal", Tipo: "p", Base: "p", CSS: "text-align: justify; margin-bottom: 9pt;"},
	{ID: "Leyes", Nombre: "Leyes", Tipo: "c", CSS: "font-style: italic; color: #C0392B;"},
}

func contratoConEstilos() string {
	c, b, l := estilosDePrueba.CSS("Clausula"), estilosDePrueba.CSS("Cuerpo"), estilosDePrueba.CSS("Leyes")
	cuerpo := func(s string) string { return `<p data-sytue-style="Cuerpo" style="` + b + `">` + s + `</p>` }
	clausula := func(s string) string { return `<p data-sytue-style="Clausula" style="` + c + `">` + s + `</p>` }
	return model.CapaEstilos(estilosDePrueba) + `<h1>Contrato de arrendamiento</h1>` + clausula("Primera. Objeto") +
		cuerpo(`La parte arrendadora cede el uso de la vivienda conforme a la <span data-sytue-style="Leyes" style="`+l+
			`">Ley 29/1994, de Arrendamientos Urbanos</span>, por el plazo que se fija en la cláusula segunda.`) +
		clausula("Segunda. Plazo") + cuerpo("El plazo es de un año, prorrogable por periodos iguales si ninguna de las partes dice lo contrario.")
}

// sinCapa es el documento sin la definición de los estilos.
func sinCapa(f *Folio) string {
	return strings.TrimPrefix(f.doc.HTML(), model.CapaEstilos(f.doc.Estilos()))
}

// TestPonerEstilosPropios por la orden de la galería: de párrafo y de carácter, y cada uno en un paso.
func TestPonerEstilosPropios(t *testing.T) {
	f := folioCon(t, model.CapaEstilos(estilosDePrueba)+`<p>la Ley dice</p><p>dos</p>`)
	antes := f.doc.HTML()
	f.mover(punto{0, 0}, false)
	f.mover(punto{1, 1}, true)
	f.Mandar(editor.EstiloParrafo, "Cuerpo")
	if got := f.Formato(); got.Titulo != "Cuerpo" || got.Alineacion != editor.Justificado || len(rotulosDeEstilos(got)) != 3 {
		t.Errorf("la cinta dice %q con %v", got.Titulo, rotulosDeEstilos(got))
	}
	if n := strings.Count(sinCapa(f), `data-sytue-style="Cuerpo"`); n != 2 {
		t.Errorf("%d párrafos con el estilo", n)
	}
	f.deshacer()
	if f.doc.HTML() != antes {
		t.Error("no se deshace de una vez")
	}
	f.mover(punto{0, 4}, false) // dentro de «Ley», sin nada elegido: la palabra
	f.Mandar(editor.EstiloParrafo, "Leyes")
	if got := sinCapa(f); !strings.HasPrefix(got, `<p>la <span data-sytue-style="Leyes" style="font-style: italic; color: #C0392B;">Ley</span> dice</p>`) {
		t.Error(got)
	}
	if f.Formato().EstiloTexto != "Leyes" {
		t.Error("la cinta no dice el estilo del texto")
	}
	f.Mandar(editor.EstiloParrafo, "Leyes") // otra vez lo quita
	if f.doc.HTML() != antes {
		t.Error(sinCapa(f))
	}
}

func rotulosDeEstilos(f editor.Formato) []string {
	es := model.LeerEstilos(f.Estilos)
	out := make([]string, len(es))
	for i, e := range es {
		out[i] = e.Nombre
	}
	return out
}

// cuadroDeEstilos abre el cuadro sobre un folio con ventana.
func cuadroDeEstilos(t *testing.T, html string, tam fyne.Size) (*App, *dialogoEstilos, fyne.Window) {
	t.Helper()
	a := appDePrueba(t, &servicioDocs{rol: "owner", html: html})
	a.T = traductorDeParidad(t)
	a.loc = "es"
	a.AbrirID("d1", "Contrato")
	w := test.NewTempWindow(t, a.Objeto())
	w.SetPadded(false)
	w.Resize(tam)
	f := a.abierto.folio
	f.mover(punto{1, 0}, false)
	x := abrirEstilos(a.abierto.ctx, f, f)
	if x == nil {
		t.Fatal("no se abre")
	}
	return a, x, w
}

// TestCrearCambiarYBorrarUnEstilo por el cuadro: nace con el formato del párrafo, lo estrena, cambiarlo
// cambia lo que lo usa y borrarlo lo devuelve al de siempre.
func TestCrearCambiarYBorrarUnEstilo(t *testing.T) {
	const inicial = `<h1>Título</h1><p style="text-align: center;"><b>uno</b></p><p>dos</p>`
	_, x, w := cuadroDeEstilos(t, inicial, fyne.NewSize(1280, 800))
	f := x.f
	if !x.nuevo || !x.guardar.Inerte || !x.negrita.Activo || !x.alinear["center"].Activo {
		t.Fatalf("de entrada: nuevo %v, guardar inerte %v, negrita %v", x.nuevo, x.guardar.Inerte, x.negrita.Activo)
	}
	x.nombre.PonerTexto("Destacado")
	x.poner("font-size", "18pt")
	x.hacer()
	if got, want := sinCapa(f), `<h1>Título</h1><p style="text-align: center; font-weight: 700; font-size: 18pt;" data-sytue-style="Destacado">uno</p><p>dos</p>`; got != want {
		t.Fatalf("crear:\n%s\n%s", got, want)
	}

	f.mover(punto{2, 0}, false)
	f.Mandar(editor.EstiloParrafo, "Destacado")
	x = abrirEstilos(f.ctx, f, f)
	if x.nuevo || x.id != "Destacado" || x.nombre.Texto() != "Destacado" || slices.Contains(x.bases, "Destacado") {
		t.Fatalf("se abre por %q", x.id)
	}
	x.nombre.PonerTexto("Aviso")
	test.Tap(x.negrita)
	x.color.AlElegir("#c0392b")
	x.despues.PonerTexto("3")
	x.hacer()
	const estilo = `text-align: center; font-size: 18pt; color: #C0392B; margin-bottom: 3pt;`
	if got := sinCapa(f); strings.Count(got, `style="`+estilo+`"`) != 2 {
		t.Errorf("cambiar: %s", got)
	}
	if s := f.doc.Estilos().De("Destacado"); s == nil || s.Nombre != "Aviso" || s.CSS != estilo {
		t.Errorf("definición: %+v", s)
	}

	x = abrirEstilos(f.ctx, f, f)
	x.elegir("") // otro, basado en el del cursor
	x.nombre.PonerTexto("aviso")
	if !x.guardar.Inerte || !x.nombre.Invalida || x.actual().Base != "Destacado" {
		t.Error("un nombre en uso no se puede guardar")
	}
	x.elegir("Destacado")
	if x.borrar.Inerte {
		t.Fatal("no se puede borrar")
	}
	test.Tap(x.borrar)
	if got, want := sinCapa(f), `<h1>Título</h1><p>uno</p><p>dos</p>`; got != want || len(f.doc.Estilos()) != 0 {
		t.Errorf("borrar:\n%s\n%s", got, want)
	}
	for range 4 {
		f.deshacer()
	}
	if f.doc.HTML() != inicial {
		t.Errorf("cada orden es un paso de deshacer: %s", f.doc.HTML())
	}
	_ = w
}

// TestCambiarUnoDeSiempre desde el cuadro: cambia lo que hay y lo que nace después, y se deja como venía.
func TestCambiarUnoDeSiempre(t *testing.T) {
	const inicial = `<h1>uno</h1><p>dos</p><h1 style="color: #FF0000;">tres</h1><ul><li>cuatro</li></ul>`
	_, x, _ := cuadroDeEstilos(t, inicial, fyne.NewSize(1280, 800))
	f := x.f
	x.elegir("h1")
	if x.nuevo || x.nombre.Texto() != "Título 1" || !x.borrar.Inerte || x.borrar.Texto != "Restablecer" || x.guardar.Inerte || x.cual.Opciones[x.cual.Elegida] != "Título 1" {
		t.Fatalf("de fábrica: %q, borrar %q (inerte %v), guardar inerte %v", x.nombre.Texto(), x.borrar.Texto, x.borrar.Inerte, x.guardar.Inerte)
	}
	x.poner("color", "#1a5276")
	x.hacer()
	const suyo = `data-sytue-style="h1" style="color: #1A5276;"`
	if got, want := sinCapa(f), `<h1 `+suyo+`>uno</h1><p>dos</p><h1 style="color: #FF0000;" data-sytue-style="h1">tres</h1><ul><li>cuatro</li></ul>`; got != want {
		t.Fatalf("cambiar:\n%s\n%s", got, want)
	}
	f.mover(punto{0, 0}, false)
	if got := f.Formato(); got.Titulo != "h1" {
		t.Errorf("la cinta dice %q", got.Titulo)
	}

	f.mover(punto{1, 0}, false) // otro que pasa a serlo
	f.Mandar(editor.Titulo, "h1")
	if got := sinCapa(f); strings.Count(got, suyo) != 2 {
		t.Errorf("el que pasa a serlo: %s", got)
	}
	f.deshacer()

	x = abrirEstilos(f.ctx, f, f)
	x.elegir("p")
	x.fuente.AlElegir("'Georgia'")
	x.hacer()
	f.mover(punto{0, 3}, false) // detrás de un título, un párrafo como el Normal del documento
	f.intro()
	f.mover(punto{4, 6}, false)
	f.intro()
	f.intro() // y al salir de la lista
	if got := sinCapa(f); strings.Count(got, `data-sytue-style="p"`) != 4 || strings.Contains(got, "<p>") {
		t.Errorf("lo nuevo no lleva el Normal del documento: %s", got)
	}

	x = abrirEstilos(f.ctx, f, f)
	x.elegir("h1")
	if x.borrar.Inerte {
		t.Fatal("no se puede dejar como venía")
	}
	test.Tap(x.borrar)
	if got := sinCapa(f); !strings.Contains(got, `<h1>uno</h1>`) || !strings.Contains(got, `<h1 style="color: #FF0000;">tres</h1>`) || len(f.doc.Estilos()) != 1 {
		t.Errorf("como venía: %s", got)
	}
}

// TestCrearUnoDeCaracter lo pone en la palabra del cursor.
func TestCrearUnoDeCaracter(t *testing.T) {
	_, x, _ := cuadroDeEstilos(t, `<p>cero</p><p>la <b>Ley</b> dice</p>`, fyne.NewSize(1280, 800))
	x.d.Cerrar()
	f := x.f
	f.anc, f.cur = punto{1, 3}, punto{1, 6}
	x = abrirEstilos(f.ctx, f, f)
	x.tipo.Elegir(1)
	if len(x.columna.Objects) == 0 || slices.Contains(x.columna.Objects, fyne.CanvasObject(x.parrafo)) || !x.negrita.Activo {
		t.Fatal("uno de carácter no lleva lo del párrafo, y nace en negrita")
	}
	x.nombre.PonerTexto("Leyes")
	x.hacer()
	if got, want := sinCapa(f), `<p>cero</p><p>la <span data-sytue-style="Leyes" style="font-weight: 700;">Ley</span> dice</p>`; got != want {
		t.Errorf("\n%s\n%s", got, want)
	}
}

// TestLoAjenoNoCambiaDeEstilo: quien no puede tocar una sección protegida cambia el estilo en lo demás.
func TestLoAjenoNoCambiaDeEstilo(t *testing.T) {
	const cuerpo = `<p data-sytue-style="Cuerpo" style="text-align: justify; margin-bottom: 9pt;">`
	f := folioCon(t, model.CapaEstilos(estilosDePrueba)+cuerpo+`uno</p><section data-sytue-seccion="s1">`+cuerpo+`dos</p></section>`)
	f.Ajeno = true
	f.retratarAjenas()
	s := *f.doc.Estilos().De("Cuerpo")
	s.CSS = "text-align: center;"
	f.guardarEstilo(s, false, false)
	if got := sinCapa(f); !strings.Contains(got, `<p data-sytue-style="Cuerpo" style="text-align: center;">uno</p>`) || !strings.Contains(got, cuerpo+`dos</p></section>`) {
		t.Error(got)
	}
}

// TestLosEstilosPropiosSeVen pinta el documento con la galería (SYTUE_CAPTURA_ESTILOS), el cuadro
// (SYTUE_CAPTURA_ESTILOS_CUADRO) y el del teléfono (SYTUE_CAPTURA_ESTILOS_MOVIL).
func TestLosEstilosPropiosSeVen(t *testing.T) {
	a, x, w := cuadroDeEstilos(t, contratoConEstilos(), fyne.NewSize(1280, 900))
	guardarCaptura(t, w.Canvas(), "SYTUE_CAPTURA_ESTILOS_CUADRO")
	x.d.Cerrar()
	w.Resize(fyne.NewSize(1720, 900)) // con sitio para la galería
	fichas := map[string]bool{}
	a.abierto.ctx.Refrescar()
	recorrido.Buscar(w.Canvas().Content(), func(o fyne.CanvasObject) bool {
		if f, ok := o.(*fichaEstilo); ok {
			fichas[f.nombre] = f.activa
		}
		return false
	})
	if activa, hay := fichas["Cláusula"]; !hay || !activa || len(fichas) != len(estilosGaleria)+3 {
		t.Errorf("la galería enseña %v", fichas)
	}
	guardarCaptura(t, w.Canvas(), "SYTUE_CAPTURA_ESTILOS")
	_, _, w = cuadroDeEstilos(t, contratoConEstilos(), fyne.NewSize(390, 844))
	guardarCaptura(t, w.Canvas(), "SYTUE_CAPTURA_ESTILOS_MOVIL")
}
