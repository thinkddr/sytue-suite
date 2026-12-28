// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// absoluta es dónde se ve algo en la ventana.
func absoluta(o fyne.CanvasObject) fyne.Position {
	return fyne.CurrentApp().Driver().AbsolutePositionForObject(o)
}

// desplazar mueve la página y la rejilla como lo hace la rueda.
func desplazar(p *Pantalla, dx, dy float32) {
	p.scroll.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, -dy)})
	p.abierta.lado.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(-dx, 0)})
}

// TestLaCabeceraYLaPrimeraColumnaSeQuedan: bajando por la tabla se sigue viendo la cabecera, y
// yendo de lado, la primera columna; se pulsan donde se ven, y lo que tapan no se pulsa.
//
// VISTO EN ROJO sin avisar al bajar la página, sin esconder lo tapado y con el fondo translúcido.
func TestLaCabeceraYLaPrimeraColumnaSeQuedan(t *testing.T) {
	p, w := abrir(t, nuevoFalso(60))
	w.Resize(fyne.NewSize(700, 500))
	g, r := p.abierta.rejilla, p.abierta.rejilla.r
	menu, numero := r.menus[0], r.numeros[30]
	reposo, xNumero := menu.Position(), numero.Position().X
	if r.fijas.esquina.Visible() || r.fijas.filoCab.Visible() || r.fijas.fondos[0].Visible() {
		t.Error("sin desplazar nada ya se pintan los fondos de lo fijo")
	}

	desplazar(p, 0, 900)
	arriba := absoluta(p.scroll).Y
	if y := absoluta(r.cabeza).Y; y != arriba {
		t.Errorf("la cabecera se ve en y=%v; la página empieza en %v", y, arriba)
	}
	if got := menu.Position().Y - r.cabeza.Position().Y; got != reposo.Y {
		t.Errorf("el ▾ no va con la cabecera: a %v de ella y no a %v", got, reposo.Y)
	}
	if r.abrir[0].Visible() || !r.abrir[30].Visible() {
		t.Error("los botones de una fila tapada se siguen pulsando, o los de una a la vista no")
	}
	capturar(t, w, "rejilla-cabecera-fija")
	antes := g.foco
	g.Tapped(&fyne.PointEvent{Position: fyne.NewPos(r.ancho0+5, g.fijas.Y+5)})
	if got, _ := opcionesAbiertas(w); len(got) == 0 || g.foco != antes {
		t.Error("pulsar la cabecera fija no abre su menú, o elige la celda que tapa")
	}
	cerrarMenus(w)

	desplazar(p, 260, 0)
	izquierda := absoluta(p.abierta.lado).X
	if x := absoluta(numero).X - izquierda; x != xNumero {
		t.Errorf("el número de la fila se ve en x=%v y no en %v", x, xNumero)
	}
	if _, _, _, a := r.fijas.fondos[31].FillColor.RGBA(); a != 0xffff || !r.fijas.fondos[31].Visible() {
		t.Error("la primera columna no tapa lo que pasa por debajo")
	}
	if menu.Visible() {
		t.Error("el ▾ de una columna tapada se sigue pulsando")
	}
	capturar(t, w, "rejilla-columna-fija")
	g.Tapped(&fyne.PointEvent{Position: fyne.NewPos(g.fijas.X+g.xNumero()+2, g.yDe(30)+r.alto/2)})
	if id := g.Registros[30].ID; !p.abierta.marcadas[id] {
		t.Error("pulsar el número de la fila, desplazada, no la marca")
	}

	desplazar(p, -2000, -5000)
	if g.fijas != (fyne.Position{}) || g.r.menus[0].Position() != reposo || g.r.fijas.esquina.Visible() {
		t.Errorf("al volver al principio no queda como estaba: fijas %v, ▾ en %v", g.fijas, g.r.menus[0].Position())
	}
	desplazar(p, 0, 99999)
	if fin := g.fijas.Y + g.altoCab(); fin > g.yDe(59) {
		t.Errorf("la cabecera (acaba en %v) tapa la última fila, que empieza en %v", fin, g.yDe(59))
	}
}

// TestLaCeldaConElFocoNoQuedaTapada: al subir o ir a la izquierda con las flechas, la celda se
// ve entera, y no debajo de la cabecera o de la primera columna.
//
// VISTO EN ROJO enseñando solo la celda, sin su hueco: la fila 32 acababa bajo la cabecera.
func TestLaCeldaConElFocoNoQuedaTapada(t *testing.T) {
	p, w := abrir(t, nuevoFalso(60))
	w.Resize(fyne.NewSize(700, 500))
	g := p.abierta.rejilla
	w.Canvas().Focus(g)
	g.mover(celda{fila: 40, col: 7}, false)
	if g.fijas.X == 0 || g.fijas.Y == 0 {
		t.Fatalf("ir a la fila 41 no desplaza: %v", g.fijas)
	}
	for range 25 {
		tecla(g, fyne.KeyUp)
		if pos, _ := g.r.cajaDe(g.foco); pos.Y < g.fijas.Y+g.altoCab() {
			t.Fatalf("la celda de la fila %d queda bajo la cabecera: %v < %v", g.foco.fila+1, pos.Y, g.fijas.Y+g.altoCab())
		}
	}
	for g.foco.col > 0 {
		tecla(g, fyne.KeyLeft)
		if pos, _ := g.r.cajaDe(g.foco); pos.X < g.fijas.X+g.r.ancho0 {
			t.Fatalf("la celda de la columna %d queda bajo la primera: %v < %v", g.foco.col+1, pos.X, g.fijas.X+g.r.ancho0)
		}
	}
}

// arrastrarCabeceraA lleva la cabecera de la columna `de` hasta el centro de la de `a`.
func arrastrarCabeceraA(g *rejilla, de, a int) {
	asa := g.r.fijas.asas[de]
	x, ancho := g.r.columna(a)
	ev := &fyne.DragEvent{}
	ev.Position = fyne.NewPos(x+ancho/2-asa.Position().X, 5)
	asa.Dragged(ev)
}

// TestLasCabecerasSeArrastran: con el ratón, arrastrar una cabecera hasta otra le da su sitio.
// Con el dedo no hay asas (arrastrar es desplazar), ni para quien no cambia el esquema.
//
// VISTO EN ROJO sin mover el campo al soltar.
func TestLasCabecerasSeArrastran(t *testing.T) {
	f := nuevoFalso(2)
	p, w := abrir(t, f)
	g := p.abierta.rejilla
	arrastrarCabeceraA(g, 0, 2)
	x, _ := g.r.columna(2)
	if s := g.r.fijas.sobre; !s.Visible() || s.Position().X != x {
		t.Error("no se marca la columna sobre la que caería")
	}
	capturar(t, w, "rejilla-arrastrar-cabecera")
	g.r.fijas.asas[0].DragEnd()
	if got := nombresDeCampos(p); !slices.Equal(got[:3], []string{"Edad", "Alta", "Nombre"}) {
		t.Errorf("tras soltar «Nombre» sobre «Alta» el orden es %v", got)
	}
	if g.Aviso != "Nombre pasa a la columna 3." || g.r.fijas.sobre.Visible() {
		t.Errorf("no se dice adónde ha ido (%q) o la marca sigue puesta", g.Aviso)
	}
	// Soltarla en su sitio no manda nada.
	antes := len(f.peticiones("PUT /tables"))
	arrastrarCabeceraA(g, 1, 1)
	g.r.fijas.asas[1].DragEnd()
	if len(f.peticiones("PUT /tables")) != antes {
		t.Error("soltar una cabecera donde estaba la mueve")
	}
	f.rol = "editor"
	p.Abrir("b1")
	if n := len(p.abierta.rejilla.r.fijas.asas); n != 0 {
		t.Errorf("quien no cambia el esquema tiene %d asas", n)
	}
	f.rol = "owner"
	t.Cleanup(ui.TactilDePrueba(true))
	p.Abrir("b1")
	if n := len(p.abierta.rejilla.r.fijas.asas); n != 0 {
		t.Errorf("con el dedo hay %d asas", n)
	}
}

// TestElDobleClicEnElBordeDevuelveSuAncho: lo mismo que «Ancho automático» en el menú.
//
// VISTO EN ROJO sin el doble clic: se quedaba en 234.
func TestElDobleClicEnElBordeDevuelveSuAncho(t *testing.T) {
	p, _ := abrir(t, nuevoFalso(2))
	g := p.abierta.rejilla
	suyo := g.r.anchos[0]
	g.r.tiradores[0].Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(90, 0)})
	g.r.tiradores[0].DragEnd()
	if g.r.anchos[0] <= suyo {
		t.Fatalf("arrastrar el borde no ensancha: %v", g.r.anchos[0])
	}
	test.DoubleTap(g.r.tiradores[0])
	if g.r.anchos[0] != suyo || g.Anchos["nom"] != 0 {
		t.Errorf("tras el doble clic mide %v y no %v", g.r.anchos[0], suyo)
	}
}

// TestElMasDeLaCabeceraAnadeUnCampo: al final de las columnas, solo para el propietario.
//
// VISTO EN ROJO sin `AlNuevoCampo` en ponerRejilla.
func TestElMasDeLaCabeceraAnadeUnCampo(t *testing.T) {
	f := nuevoFalso(2)
	p, w := abrir(t, f)
	g := p.abierta.rejilla
	mas := g.r.fijas.nuevo
	x, ancho := g.r.columna(len(g.Campos) - 1)
	if mas == nil || mas.Position().X < x+ancho || mas.Position().X+mas.Size().Width > g.MinSize().Width+g.r.estirado*float32(len(g.Campos)) {
		t.Fatal("no hay «+» tras la última columna, o se sale de la tabla")
	}
	test.Tap(mas)
	campoDeDialogo(t, w, "Nombre del campo")
	f.rol = "editor"
	p.Abrir("b1")
	if p.abierta.rejilla.r.fijas.nuevo != nil {
		t.Error("quien no cambia el esquema puede añadir un campo")
	}
}

// TestLaBarraDeLoMarcadoNoSeVa: marcar la fila 31 no la mueve de donde está, y la barra con lo
// que se hace con ella sale arriba, a la vista y encima de la cabecera.
//
// VISTO EN ROJO sin bajar la barra, y sin compensar en la página lo que ocupa.
func TestLaBarraDeLoMarcadoNoSeVa(t *testing.T) {
	p, w := abrir(t, nuevoFalso(60))
	w.Resize(fyne.NewSize(700, 500))
	desplazar(p, 0, 1300)
	g := p.abierta.rejilla
	numero := func() fyne.Position { return absoluta(g.r.numeros[30]) }
	donde, arriba := numero(), absoluta(p.scroll).Y
	pulsarFila := func() {
		g.Tapped(&fyne.PointEvent{Position: fyne.NewPos(g.xNumero()+2, g.yDe(30)+g.r.alto/2)})
	}
	pulsarFila()
	if numero() != donde {
		t.Errorf("al marcar la fila pasa de %v a %v", donde, numero())
	}
	b := p.abierta.pegada
	if b == nil {
		t.Fatal("no sale la barra de lo marcado")
	}
	if y := absoluta(b.barra).Y; y != arriba {
		t.Errorf("la barra se ve en y=%v; la página empieza en %v", y, arriba)
	}
	if y, fin := absoluta(g.r.cabeza).Y, arriba+b.barra.Size().Height; y != fin {
		t.Errorf("la cabecera se ve en y=%v; la barra acaba en %v", y, fin)
	}
	if b.caja.Objects[1] != b.barra {
		t.Error("la barra se pinta debajo de la rejilla")
	}
	capturar(t, w, "rejilla-barra-pegada")
	// Subiendo con las flechas, la celda tampoco queda debajo de la barra.
	g.mover(celda{fila: 30}, false)
	for range 25 {
		tecla(g, fyne.KeyUp)
		if y, _ := g.r.cajaDe(g.foco); absoluta(g).Y+y.Y < arriba+b.barra.Size().Height+g.altoCab() {
			t.Fatalf("la celda de la fila %d queda tapada", g.foco.fila+1)
		}
		b = p.abierta.pegada
	}
	desplazar(p, 0, -5000)
	if b.y != 0 || b.caja.Objects[0] != b.barra || g.fijas.Y != 0 {
		t.Errorf("al volver arriba la barra no vuelve a su sitio: %v", b.y)
	}
	desplazar(p, 0, 1300)
	donde = numero()
	pulsarFila()
	if numero() != donde || p.abierta.pegada != nil {
		t.Errorf("al desmarcar la fila pasa de %v a %v, o la barra se queda", donde, numero())
	}
}
