// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLaCabeceraDelTelefonoEmpiezaEnUnSoloMargen: con el dedo el buscador mide 44, como
// lo demás de su fila, y «Mi unidad» empieza donde él: el relleno de la miga va por fuera.
//
// ROJO DEDUCIDO con el buscador en los 32 del cromo y el texto de la miga en 24.
func TestLaCabeceraDelTelefonoEmpiezaEnUnSoloMargen(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	e := NuevoExplorador(traductor(t))
	e.Ventana = 360
	cab := e.cabecera(tema.Claro).(*fyne.Container)
	cab.Resize(fyne.NewSize(360, cab.MinSize().Height))
	lay := cab.Layout.(*CabeceraVista)
	buscador := lay.Acciones[0]
	casi(t, "el alto del buscador", buscador.Size().Height, ui.SueloTactilBarra)
	casi(t, "dónde empieza el buscador", buscador.Position().X, 16)
	casi(t, "dónde empieza el texto de la ruta", lay.Ruta.Position().X+tema.Espacio(2), 16)
	if fin := buscador.Position().Y + buscador.Size().Height; fin > cab.Size().Height {
		t.Errorf("el buscador acaba en %v y la cabecera mide %v", fin, cab.Size().Height)
	}
}

// TestLaFilaTactilNoDejaHuecosAlrededorDelAsa: el asa va pegada a la tesela y al nombre
// —ya mide 44 con un glifo de 16—, y la casilla llega a 44 sin meterse en la tesela.
//
// ROJO DEDUCIDO con 12 a cada lado del asa y la casilla de 24.
func TestLaFilaTactilNoDejaHuecosAlrededorDelAsa(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	e := NuevoExplorador(traductor(t))
	e.Fase, e.Ventana = Exito, 360
	e.AlMover = func(Elemento) {}
	el := Elemento{ID: "a", Nombre: "Contrato de arrendamiento firmado.pdf"}
	fila := e.nuevaFilaTactil()
	fila.el, fila.fila.Ventana, fila.fila.ConCasilla = el, 360, true
	e.ponerFila(fila.fila, el)
	r := test.WidgetRenderer(fila).(*filaTactilRenderer)
	fila.Resize(fyne.NewSize(352, ui.AltoFilaDriveCon(1)))
	r.Layout(fila.Size())

	xTesela := ui.MargenFila + medidaCasillaTactil().Width + ui.HuecoFila
	casi(t, "el asa, pegada a la tesela", fila.asa.Position().X, xTesela+ui.TeselaDrive)
	casi(t, "el nombre, pegado al asa", r.nombre.Position().X, fila.asa.Position().X+fila.asa.Size().Width)
	c := r.casilla
	if c.Size() != fyne.NewSquareSize(ui.SueloTactilBarra) {
		t.Errorf("la casilla mide %v", c.Size())
	}
	if fin := c.Position().X + c.Size().Width; c.Position().X < 0 || fin > xTesela {
		t.Errorf("la casilla va de %v a %v, y la tesela empieza en %v", c.Position().X, fin, xTesela)
	}
}

// TestElAsaDeLaTarjetaVaBajoSuMenu: el asa del pie y el «⋯» de la esquina comparten
// columna.
//
// ROJO DEDUCIDO con el asa en el margen del texto: 7 px a la izquierda del «⋯».
func TestElAsaDeLaTarjetaVaBajoSuMenu(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	e := NuevoExplorador(traductor(t))
	e.Fase, e.Ventana = Exito, 360
	e.AlMover, e.AlMenu = func(Elemento) {}, func(Elemento, fyne.CanvasObject) {}
	tarjeta, _ := e.nuevaTarjeta(Elemento{ID: "c", Nombre: "Contratos firmados", Carpeta: true})
	if tarjeta.Asa == nil {
		t.Fatal("la tarjeta no lleva asa")
	}
	test.WidgetRenderer(tarjeta)
	tarjeta.Resize(MedidaTarjetaDrive(160))
	o, m := cajaMasTarjeta(tarjeta.Size())
	casi(t, "el centro del asa y el del «⋯»", tarjeta.Asa.Position().X+tarjeta.Asa.Size().Width/2, o.X+m.Width/2)
}

// TestLasListasDelTelefonoEmpiezanEnElMargenDeLaCabecera: el canalón de la lista y los 12
// de la fila suman lo que `px-4 sm:px-6`.
//
// ROJO DEDUCIDO con `px-3` en el teléfono: la lista empezaba en 24 y el buscador en 16.
func TestLasListasDelTelefonoEmpiezanEnElMargenDeLaCabecera(t *testing.T) {
	for _, ventana := range []float32{360, 393, 700, 1280} {
		if got, quiero := canalonLista(ventana)+ui.MargenFila, CanalonCabecera(ventana); got != quiero {
			t.Errorf("a %v la lista empieza en %v y la cabecera en %v", ventana, got, quiero)
		}
	}
}

// TestLaFilaPlanaSePulsaEnteraConElDedo: sus botones miden 44 y el resto de la fila abre.
//
// ROJO DEDUCIDO con la estrella de 32 y solo el nombre, de 24 de alto, por diana.
func TestLaFilaPlanaSePulsaEnteraConElDedo(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	abre, marca := 0, 0
	f := NuevaFilaPlana("acta.pdf")
	f.Extension, f.Meta, f.Grueso = "pdf", "12 KB", true
	f.AlAbrir = func() { abre++ }
	f.Botones = []BotonFila{{Cuerpo: glifoPapelera, Tinta: "text-muted", Rotulo: "Quitar", AlPulsar: func(fyne.CanvasObject) { marca++ }}}
	test.WidgetRenderer(f)
	f.Resize(fyne.NewSize(352, f.AltoFilaPlana()))
	z := f.r.zonas[0]
	if z.Size() != fyne.NewSquareSize(ui.SueloTactilBarra) {
		t.Errorf("el botón de la fila mide %v", z.Size())
	}
	f.Tapped(&fyne.PointEvent{Position: fyne.NewPos(z.Position().X+2, z.Position().Y+2)})
	f.Tapped(&fyne.PointEvent{Position: fyne.NewPos(z.Position().X-20, f.Size().Height-4)})
	if abre != 1 || marca != 1 {
		t.Errorf("la fila abre %d veces y su botón se pulsa %d: tocaba una cada uno", abre, marca)
	}
}

// TestLasAccionesDeUnaUnidadNoTapanSuRutaEnElTelefono: las seis de quien la gestiona bajan
// a su línea y ninguna se sale de la cabecera.
//
// ROJO DEDUCIDO con todo en una línea: a 360 empezaban en x negativa, sobre «volver».
func TestLasAccionesDeUnaUnidadNoTapanSuRutaEnElTelefono(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	q := NuevaVistaEquipos(traductor(t))
	archivada := time.Now()
	q.Ventana, q.Abierta = 360, &api.UnidadEquipo{ID: "u", Name: "Asesoría jurídica", Role: api.RolGestionar, ArchivedAt: &archivada}
	cab := q.cabeceraDetalle(tema.Claro).(*fyne.Container)
	lay := cab.Layout.(*cabeceraRuta)
	alto := ui.AltoA(cab, 360)
	cab.Resize(fyne.NewSize(360, alto))
	finRuta := lay.migas.Position().Y + lay.migas.Size().Height
	for i, o := range lay.grupo.Objects {
		x0 := lay.grupo.Position().X + o.Position().X
		y0 := lay.grupo.Position().Y + o.Position().Y
		if x0 < 16 || x0+o.Size().Width > 360-16+0.01 {
			t.Errorf("la acción %d va de %v a %v", i, x0, x0+o.Size().Width)
		}
		if y0 < finRuta || y0+o.Size().Height > alto {
			t.Errorf("la acción %d va en y = %v; la ruta acaba en %v y la cabecera en %v", i, y0, finRuta, alto)
		}
	}
}

// TestLosMiembrosCabenEnElTelefono: los dos campos y «Añadir» van uno debajo de otro, y el
// sujeto de cada fila, encima de su rol y a todo el ancho.
//
// ROJO DEDUCIDO en fila: el correo no bajaba de 224 y «Añadir» quedaba fuera de la caja.
func TestLosMiembrosCabenEnElTelefono(t *testing.T) {
	s := &servicioEquipos{}
	p := pantallaDePrueba(t, s.servidor(t))
	t.Cleanup(ui.TactilDePrueba(true))
	p.win.Resize(fyne.NewSize(360, 740))
	q := p.sec.equipos
	q.Ventana, q.Abierta = 360, &api.UnidadEquipo{ID: "u2", Name: "Legal", Role: api.RolGestionar}
	dm := p.pedirMiembros()
	if dm == nil || len(dm.miembros) != 1 {
		t.Fatalf("los miembros no llegan: %+v", dm)
	}
	if dm.anadir.Position().X != dm.sujeto.Position().X || dm.anadir.Size().Width > dm.anchoCaja+0.01 {
		t.Errorf("«Añadir» va en %v con %v de ancho y la caja mide %v", dm.anadir.Position(), dm.anadir.Size(), dm.anchoCaja)
	}
	fila := dm.fila(dm.miembros[0], false, tema.Claro).(*fyne.Container)
	fila.Resize(fyne.NewSize(300, fila.MinSize().Height))
	f := fila.Layout.(*filaMiembro)
	if f.sel.Position().Y < tema.Espacio(2)+tema.TextoSM.Linea {
		t.Errorf("el rol va en %v, a la altura del sujeto", f.sel.Position())
	}
	if fin := f.quitar.Position().Y + f.quitar.Size().Height; fin > fila.Size().Height {
		t.Errorf("quitar acaba en %v y la fila mide %v", fin, fila.Size().Height)
	}
}
