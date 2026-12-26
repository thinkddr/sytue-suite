// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// rejillaDePega es una rejilla de dos campos y dos filas con todo lo de quien edita: la
// casilla y el botón de abrir de cada fila y el ▾ de cada cabecera.
func rejillaDePega(marcadas *[]int) (*rejilla, *rejillaRenderer) {
	g := nuevaRejilla(func(clave string, _ ...i18n.Vars) string { return clave })
	g.AlMarcar = func(fila int, _ bool) { *marcadas = append(*marcadas, fila) }
	g.AlMarcarTodas = func(bool) {}
	g.AlAbrir = func(api.BasesRecord) {}
	g.AlCampo = func(accionCampo, api.BasesField) {}
	g.Poner([]api.BasesField{
		{ID: "n", Name: "Nombre", Kind: api.BasesKindText},
		{ID: "e", Name: "Edad", Kind: api.BasesKindNumber},
	}, []api.BasesRecord{{ID: "r1", Data: map[string]any{"n": "Ana"}}, {ID: "r2", Data: map[string]any{"n": "Eva"}}})
	r := test.WidgetRenderer(g).(*rejillaRenderer)
	g.Resize(g.MinSize())
	r.Layout(g.Size())
	return g, r
}

// TestLaRejillaCabeEnUnTelefono: con el dedo, el ▾ de cada cabecera mide 44 sin hacerla más
// alta ni salirse de ella, y la casilla y el número comparten sitio: la primera columna no se
// lleva un tercio de la pantalla.
//
// ROJO DEDUCIDO con el ▾ de 24×24 y la primera columna de 126.
func TestLaRejillaCabeEnUnTelefono(t *testing.T) {
	_, raton := rejillaDePega(new([]int))
	t.Cleanup(ui.TactilDePrueba(true))
	var marcadas []int
	g, r := rejillaDePega(&marcadas)
	if g.altoCab() != 2*margenCabeza+ladoMenuCampo {
		t.Errorf("con el dedo la cabecera mide %v", g.altoCab())
	}
	for i, menu := range r.menus {
		p, s := menu.Position(), menu.Size()
		if s != fyne.NewSquareSize(ui.SueloTactilBarra) {
			t.Errorf("el ▾ de la columna %d mide %v", i, s)
		}
		x, ancho := r.columna(i)
		if p.X < x || p.X+s.Width > x+ancho || p.Y < 0 || p.Y+s.Height > g.altoCab() {
			t.Errorf("el ▾ de la columna %d (%v, %v) se sale de su cabecera", i, p, s)
		}
	}
	casilla, abrir := r.marcar[0], r.abrir[0]
	if casilla.Size().Width != ui.SueloTactilBarra || casilla.Size().Height < ui.SueloTactilBarra {
		t.Errorf("la casilla de una fila mide %v", casilla.Size())
	}
	finNumero := g.xNumero() + ui.Medir(r.numeros[0].Text, tema.TextoXS, ui.Normal).Width
	if finNumero > abrir.Position().X || casilla.Position().X+casilla.Size().Width > abrir.Position().X {
		t.Errorf("la casilla o el número (acaba en %v) pisan el botón de abrir, que empieza en %v", finNumero, abrir.Position().X)
	}
	// Lo que crece la columna es lo que crece el botón de abrir y lo que la casilla saca de
	// su relleno, nada más.
	if tope := raton.ancho0 + (r.ladoBoton - raton.ladoBoton) + tema.Espacio(2); r.ancho0 > tope {
		t.Errorf("la primera columna mide %v; como mucho, %v", r.ancho0, tope)
	}
}

// TestElNumeroDeLaFilaTambienLaMarca: en la web la casilla y el número son una sola
// etiqueta. ROJO DEDUCIDO: pulsar el número no hacía nada.
func TestElNumeroDeLaFilaTambienLaMarca(t *testing.T) {
	var marcadas []int
	g, r := rejillaDePega(&marcadas)
	g.Tapped(&fyne.PointEvent{Position: fyne.NewPos(g.xNumero()+2, g.altoCab()+r.alto*1.5)})
	if len(marcadas) != 1 || marcadas[0] != 1 {
		t.Errorf("pulsar el número de la segunda fila marca %v", marcadas)
	}
	x, _ := r.columna(1)
	g.Tapped(&fyne.PointEvent{Position: fyne.NewPos(x+2, g.altoCab()+2)})
	if len(marcadas) != 1 || g.foco != (celda{0, 1}) {
		t.Errorf("pulsar una celda marca su fila (%v) o no la enfoca (%v)", marcadas, g.foco)
	}
}

// TestElMarcoDeLaRejillaPegaConSuCabecera: el borde es `ui.Caja` (regla 4 de `ui.go`), en el
// mismo canto en que empiezan la cabecera y las filas.
//
// ROJO DEDUCIDO con un `StrokeWidth`: el filete salía a media fuerza y metido hacia dentro.
func TestElMarcoDeLaRejillaPegaConSuCabecera(t *testing.T) {
	g, r := rejillaDePega(new([]int))
	tam := fyne.NewSize(g.MinSize().Width, g.MinSize().Height)
	w := test.NewTempWindow(t, g)
	w.SetPadded(false)
	w.Resize(tam)
	img := w.Canvas().Capture()
	escala := float32(img.Bounds().Dx()) / tam.Width
	y := int((g.altoCab() + r.alto/2) * escala)
	got := color.NRGBAModel.Convert(img.At(0, y)).(color.NRGBA)
	if quiero := tema.Color("border", tema.De(fyne.CurrentApp().Settings().ThemeVariant())); got != quiero {
		t.Errorf("el canto de la rejilla pinta %v; quiero el borde, %v", got, quiero)
	}
}

// TestPlegarUnaColumnaNoHaceCrecerSuCabecera: el botón mide 44 con el dedo y la cabecera se
// queda como con el ratón (`pointer-coarse:-my-2.5` en Tablero.tsx).
//
// ROJO DEDUCIDO con el botón a pelo en la fila: 20 px más por columna.
func TestPlegarUnaColumnaNoHaceCrecerSuCabecera(t *testing.T) {
	f := nuevoFalso(1)
	f.vistas["t1"] = []m{{"id": "vk", "table_id": "t1", "name": "Por nivel", "kind": "kanban", "config": m{"group_by": "niv"}}}
	_, w := abrir(t, f)
	t.Cleanup(ui.TactilDePrueba(true))
	elegir(t, w, "Vistas", "Por nivel · Tablero")
	plegar := botonIcono(w, "Plegar Oro")
	if plegar == nil {
		t.Fatal("la columna «Oro» no se puede plegar")
	}
	if got := plegar.Size(); got != fyne.NewSquareSize(ui.SueloTactilBarra) {
		t.Errorf("plegar mide %v", got)
	}
	var fila *fyne.Container
	recorrer(w.Canvas().Content(), func(o fyne.CanvasObject) {
		c, ok := o.(*fyne.Container)
		if !ok {
			return
		}
		if _, es := c.Layout.(ui.FilaAuto); !es {
			return
		}
		for _, hijo := range c.Objects {
			if x, ok := hijo.(*fyne.Container); ok && len(x.Objects) == 1 && x.Objects[0] == plegar {
				fila = c
			}
		}
	})
	if fila == nil {
		t.Fatal("el botón de plegar no va en la cabecera de su columna")
	}
	if got := fila.MinSize().Height; got > ui.LadoIconoMD {
		t.Errorf("la cabecera de la columna mide %v de alto", got)
	}
}

// TestCompartirVaEnUnaColumnaEnElTelefono: `sm:grid-cols-2`. Con quién y con qué permiso van
// uno debajo de otro. ROJO DEDUCIDO en dos mitades: «Toda la organizaci…».
func TestCompartirVaEnUnaColumnaEnElTelefono(t *testing.T) {
	for _, c := range []struct {
		tam    fyne.Size
		apilan bool
	}{{fyne.NewSize(360, 800), true}, {fyne.NewSize(1280, 800), false}} {
		p, w := abrir(t, nuevoFalso(1))
		w.Resize(c.tam)
		p.tam = c.tam
		p.dialogoCompartir()
		abs := fyne.CurrentApp().Driver().AbsolutePositionForObject
		pos := map[string]fyne.Position{}
		enCapas(w, func(o fyne.CanvasObject) {
			if s, ok := o.(*ui.Selector); ok {
				pos[s.Rotulo] = abs(s)
			}
		})
		quien, permiso := pos["Compartir con"], pos["Permiso"]
		if apilados := permiso.Y > quien.Y && permiso.X == quien.X; apilados != c.apilan {
			t.Errorf("a %v, «Compartir con» va en %v y «Permiso» en %v", c.tam.Width, quien, permiso)
		}
	}
}

// TestUnaBaseQueNoLlegaNoDiceQueEsteVacia: si no se ha podido leer, se ve el fallo y nada
// más. ROJO DEDUCIDO: debajo del error salía «Esta base todavía no tiene tablas».
func TestUnaBaseQueNoLlegaNoDiceQueEsteVacia(t *testing.T) {
	p, _, w := montar(t, map[string]string{"GET /bases": "[" + baseClientes + "]"})
	p.Abrir("b1")
	got := textos(w)
	if !strings.Contains(got, "Ese elemento ya no existe.") {
		t.Errorf("no se ve el fallo al abrir la base:\n%s", got)
	}
	if strings.Contains(got, "todavía no tiene tablas") {
		t.Errorf("dice que no tiene tablas sin haberla leído:\n%s", got)
	}
}
