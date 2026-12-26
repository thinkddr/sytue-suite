// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// El orden y los filtros de los comentarios contra los VECTORES COMPARTIDOS con la web
// (`listaDeComentarios.test.ts`).
const rutaListaDeComentarios = "../../../frontend/packages/office/test/vectores/certipdf-comentarios.json"

func TestLaListaDeComentariosConLosVectoresDeLaWeb(t *testing.T) {
	zonaDeFechas = time.UTC
	defer func() { zonaDeFechas = nil }()
	var v struct {
		Anotaciones []AnotacionLeida
		Ordenes     map[string][][3]any
		Opciones    map[string][][2]string
		Filtros     []struct {
			Filtro map[string]any
			Sale   []int
		}
	}
	datos, err := os.ReadFile(rutaListaDeComentarios)
	if err == nil {
		err = json.Unmarshal(datos, &v)
	}
	if err != nil || len(v.Ordenes) != len(ordenesDeComentarios) || len(v.Filtros) < 10 {
		t.Fatalf("los vectores: %v, %d órdenes y %d filtros", err, len(v.Ordenes), len(v.Filtros))
	}
	p, w := pantallaConPanel(t, PanelComentarios)
	defer w.Close()
	for _, o := range ordenesDeComentarios {
		var sale [][3]any
		for _, g := range agruparComentarios(v.Anotaciones, abrenHilo(v.Anotaciones), o.id, "es", p.t) {
			de := make([]any, len(g.de))
			for i, x := range g.de {
				de[i] = float64(x)
			}
			sale = append(sale, [3]any{g.clave, g.titulo, de})
		}
		if !reflect.DeepEqual(sale, v.Ordenes[o.id]) {
			t.Errorf("por %s salen %v; la web, %v", o.id, sale, v.Ordenes[o.id])
		}
	}
	for _, c := range v.Filtros {
		f := filtroDeComentarios{de: map[string]string{}}
		for k, x := range c.Filtro {
			switch s, _ := x.(string); k {
			case "texto":
				f.texto = s
			case "soloAbiertos":
				f.soloAbiertos = x == true
			default:
				f.de[k] = s
			}
		}
		if got := hilosVisibles(v.Anotaciones, f, "Ana"); !slices.Equal(got, c.Sale) {
			t.Errorf("con %v quedan %v; en la web, %v", c.Filtro, got, c.Sale)
		}
	}
	opciones := opcionesDeFiltro(v.Anotaciones, "es", p.t, "Ana")
	for campo, son := range v.Opciones {
		var got [][2]string
		for _, o := range opciones[campo] {
			got = append(got, [2]string{o.clave, o.titulo})
		}
		if !slices.Equal(got, son) {
			t.Errorf("en %s se ofrece %v; en la web, %v", campo, got, son)
		}
	}
	// Sin saber quién mira no hay marca suya.
	if n := len(opcionesDeFiltro(v.Anotaciones, "es", p.t, "")["estado"]); n != len(v.Opciones["estado"])-2 {
		t.Errorf("sin nombre se ofrecen %d estados", n)
	}
	// Lo que ya no está no filtra; y el que no tiene nombre, sí.
	vale := filtroDeComentarios{texto: "x", de: map[string]string{"autor": "Eva", "tipo": "pdf.kind.Square"}}.queVale(opciones)
	if vale.texto != "x" || !maps.Equal(vale.de, map[string]string{"tipo": "pdf.kind.Square"}) {
		t.Errorf("vale %+v", vale)
	}
	if vale = (filtroDeComentarios{de: map[string]string{"autor": ""}}).queVale(opciones); len(vale.de) != 1 {
		t.Error("el que no tiene nombre no se puede elegir")
	}
}

// conComentarios es un documento de dos páginas con cuatro, de Ana, de Luis y sin firmar.
func conComentarios(t *testing.T) []byte {
	t.Helper()
	doc, err := motor.LeerPDF(paginasDeTexto(2, "texto"))
	if err != nil {
		t.Fatal(err)
	}
	ambar := [3]float64{0.976, 0.725, 0.137}
	datos, err := motor.AnadirAnotacionesPDF(doc, []motor.Anotacion{
		{Tipo: motor.AnotNota, Rect: [4]float64{10, 170, 30, 190}, Texto: "uno", Autor: "Luis", Color: ambar},
		{Tipo: motor.AnotRectangulo, Rect: [4]float64{40, 170, 90, 190}, Texto: "dos", Autor: "Ana", Color: [3]float64{1, 0, 0}},
		{Tipo: motor.AnotNota, Rect: [4]float64{10, 100, 30, 120}, Texto: "tres", Color: ambar, Pagina: 1},
		{Tipo: motor.AnotNota, Rect: [4]float64{40, 100, 60, 120}, Texto: "cuatro", Autor: "Luis", Color: ambar, Pagina: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if doc, err = motor.LeerPDF(datos); err != nil {
		t.Fatal(err)
	}
	if datos, err = motor.MarcarComentarioPDF(doc, 1, "Marked", "Eva"); err != nil {
		t.Fatal(err)
	}
	return datos
}

// En el panel se ordenan, se filtran y cada uno marca los que ya ha visto.
func TestElPanelOrdenaYFiltraLosComentarios(t *testing.T) {
	p, _, w := abrirDeVerdad(t, conComentarios(t))
	p.Autor = "owner" // con quien firma el motor en estas pruebas
	p.panel.Abrir(PanelComentarios)
	c := p.panel.comentariosP
	// Lo que se lee, en orden, de los títulos y de los textos de los comentarios.
	lee := func() string {
		var out []string
		todos(c.vista, func(o fyne.CanvasObject) {
			if x, es := o.(*ui.Parrafo); es && slices.Contains([]string{"uno", "dos", "tres", "cuatro", "Ana", "Luis", "Sin firmar", "Ámbar", "#ff0000"}, x.Texto) {
				out = append(out, x.Texto)
			}
		})
		return strings.Join(out, " ")
	}
	elegir := func(rotulo, opcion string) {
		t.Helper()
		var s *ui.Selector
		todos(c.vista, func(o fyne.CanvasObject) {
			if x, es := o.(*ui.Selector); es && s == nil && x.Rotulo == rotulo {
				s = x
			}
		})
		if s == nil || !slices.Contains(s.Opciones, opcion) {
			t.Fatalf("en %q no se puede elegir %q", rotulo, opcion)
		}
		fyne.DoAndWait(func() { s.Elegida = slices.Index(s.Opciones, opcion); s.AlElegir(s.Elegida) })
	}
	casilla := func(rotulo string) (out []*casillaNativa) {
		todos(c.vista, func(o fyne.CanvasObject) {
			if x, es := o.(*casillaNativa); es && x.rotulo == rotulo {
				out = append(out, x)
			}
		})
		return out
	}
	es := func(quiero string) {
		t.Helper()
		if got := lee(); got != quiero {
			t.Errorf("se lee %q; tenía que ser %q", got, quiero)
		}
	}
	es("uno dos tres cuatro")
	elegir("Ordenar por", "Autor")
	es("Ana dos Luis uno cuatro Sin firmar tres")
	elegir("Ordenar por", "Color")
	es("Ámbar uno tres cuatro #ff0000 dos")
	elegir("Ordenar por", "Página")

	filtros := func() (x *detalles) {
		todos(c.vista, func(o fyne.CanvasObject) {
			if d, es := o.(*detalles); es {
				x = d
			}
		})
		return x
	}
	// pintado es lo que se ve escrito en él.
	pintado := func(o fyne.Widget) (s string) {
		for _, x := range test.WidgetRenderer(o).Objects() {
			if r, es := x.(*canvas.Text); es {
				s += r.Text
			}
		}
		return s
	}
	if s := pintado(filtros()); s != "Filtros" || filtros().Nombre != s {
		t.Errorf("los filtros se llaman %q", s)
	}
	fyne.DoAndWait(filtros().AlPulsar)
	elegir("Autor", "Luis")
	es("uno cuatro")
	if s := pintado(filtros()); s != "Filtros (1)" || filtros().Nombre != s || !strings.Contains(textoDe(c.vista), "Se ven 2 de 4") {
		t.Errorf("no dice lo que filtra: %q", textoDe(c.vista))
	}
	// Al volver de otro panel siguen puestos.
	elegir("Ordenar por", "Color")
	fyne.DoAndWait(func() { p.panel.Abrir(PanelIndice); p.panel.Abrir(PanelComentarios) })
	c = p.panel.comentariosP
	es("Ámbar uno cuatro")
	elegir("Ordenar por", "Página")
	elegir("Estado de revisión", "Visto")
	es("")
	elegir("Estado de revisión", "Todos")
	elegir("Autor", "Sin firmar")
	es("tres")
	c.filtro.PonerTexto("nada")
	es("")
	fyne.DoAndWait(casilla("Solo sin resolver")[0].AlPulsar)
	fyne.DoAndWait(func() { accionesDe(objetosDe(c.vista))["Restablecer"][0].AlPulsar() })
	es("uno dos tres cuatro")
	if c.filtro.Texto() != "" || filtros().Nombre != "Filtros" || casilla("Solo sin resolver")[0].marcada {
		t.Error("al restablecer queda algo")
	}

	// La marca de visto: la de Eva se dice; la propia se pone y se quita.
	if s := textoDe(c.vista); strings.Count(s, "Visto por") != 1 || !strings.Contains(s, "Visto por Eva") {
		t.Errorf("no dice quién lo ha visto: %q", s)
	}
	suya := func() bool { return casilla("Visto")[0].marcada }
	if len(casilla("Visto")) != 4 || suya() {
		t.Fatal("las marcas de visto no son las que son")
	}
	w.Canvas().Focus(casilla("Visto")[0])
	fyne.DoAndWait(casilla("Visto")[0].AlPulsar)
	hasta(t, func() bool { return !p.Trabajando && len(p.Contenido.Anotaciones[0].VistoPor) == 1 })
	if !suya() || strings.Contains(textoDe(c.vista), "Visto por owner") {
		t.Error("no queda marcado")
	}
	if w.Canvas().Focused() != casilla("Visto")[0] {
		t.Error("al marcarlo se pierde el foco")
	}
	fyne.DoAndWait(casilla("Visto")[0].AlPulsar)
	hasta(t, func() bool { return !p.Trabajando && len(p.Contenido.Anotaciones[0].VistoPor) == 0 })
	if suya() {
		t.Error("no se quita")
	}
	p.Autor = ""
	defer ui.TactilDePrueba(true)()
	c.mandos = mandos{}
	fyne.DoAndWait(c.rehacer)
	if alto := filtros().MinSize().Height; alto < ui.SueloTactilBarra {
		t.Errorf("con el dedo, los filtros miden %.0f", alto)
	}
	if alto := c.filtro.MinSize().Height; alto < ui.SueloTactilBarra {
		t.Errorf("con el dedo, el campo mide %.0f", alto)
	}
	todos(c.vista, func(o fyne.CanvasObject) {
		if s, es := o.(*ui.Selector); es && (s.Rotulo == "" || s.MinSize().Height < ui.SueloTactilBarra) {
			t.Errorf("con el dedo, %q mide %.0f", s.Rotulo, s.MinSize().Height)
		}
		if a, es := o.(*Accion); es && a.Subrayado && min(a.MinSize().Height, a.MinSize().Width) < ui.SueloTactilBarra {
			t.Errorf("con el dedo, %q mide %v", a.Texto, a.MinSize())
		}
	})
	if len(casilla("Visto")) != 0 {
		t.Error("sin saber quién mira se ofrece marcarlo")
	}
}
