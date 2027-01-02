// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestLaTiraDeslizableAlcanzaLoQueNoCabe: seis botones de 21 en 100 px se recortan y
// se alcanzan con el gesto horizontal (hasta el final y no más), con el foco —que la
// corre hasta el botón enfocado— y con el arrastre; la rueda vertical se la pasa a la
// lista si hay quien la quiera.
func TestLaTiraDeslizableAlcanzaLoQueNoCabe(t *testing.T) {
	bs := make([]fyne.CanvasObject, 0, 6)
	for range 6 {
		bs = append(bs, NuevoBoton("", nil).Con(Fantasma, TallaXS))
	}
	tira := NuevaTiraDeslizable(21, 1.75, bs...)
	test.WidgetRenderer(tira)
	tira.Resize(fyne.NewSize(100, 21))
	fin := tira.AnchoContenido() - 100
	if fin != 34.75 {
		t.Fatalf("contenido %g", tira.AnchoContenido()+0)
	}

	tira.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(-30, 0)})
	if tira.Desplazamiento() != 30 || bs[0].Position().X != -30 {
		t.Errorf("tras 30 px: desplazada %g, el primero en %g", tira.Desplazamiento(), bs[0].Position().X)
	}
	tira.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(-1000, 0)})
	if tira.Desplazamiento() != fin {
		t.Errorf("se pasa del final: %g, quiero %g", tira.Desplazamiento(), fin)
	}

	bs[0].(*Boton).FocusGained()
	if tira.Desplazamiento() != 0 {
		t.Errorf("el primero enfocado no se ve: desplazada %g", tira.Desplazamiento())
	}
	bs[5].(*Boton).FocusGained()
	if tira.Desplazamiento() != fin {
		t.Errorf("el último enfocado no se ve: desplazada %g", tira.Desplazamiento())
	}
	tira.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(20, 0)})
	if tira.Desplazamiento() != fin-20 {
		t.Errorf("el arrastre no la corre: %g", tira.Desplazamiento())
	}

	var vertical float32
	tira.AlDesplazarV = func(e *fyne.ScrollEvent) { vertical += e.Scrolled.DY }
	antes := tira.Desplazamiento()
	tira.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, -40)})
	if vertical != -40 || tira.Desplazamiento() != antes {
		t.Errorf("la rueda vertical no llega a la lista: %g, desplazada %g", vertical, tira.Desplazamiento())
	}
}

func TestLaTiraNoRecortaLosBotonesTactiles(t *testing.T) {
	antes := tactilDePrueba
	si := true
	tactilDePrueba = &si
	t.Cleanup(func() { tactilDePrueba = antes })
	for _, propio := range []bool{false, true} {
		acciones := []fyne.CanvasObject{
			NuevoBoton("Hoy", nil).Con(Fantasma, TallaTexto),
			NuevoBoton("Nuevo evento", nil).Con(Secundario, TallaSM),
		}
		tira := NuevaTiraDeslizable(32, 8, acciones...)
		tira.AnchoPropio = propio
		if alto := tira.MinSize().Height; alto < 44 {
			t.Errorf("ancho propio %v: declara %g para un botón táctil de 44", propio, alto)
		}
		r := test.WidgetRenderer(tira)
		tira.Resize(fyne.NewSize(160, tira.MinSize().Height))
		r.Layout(tira.Size())
		for _, a := range acciones {
			if a.Position().Y < 0 || a.Position().Y+a.Size().Height > tira.Size().Height {
				t.Errorf("ancho propio %v: hijo %v/%v fuera de la tira %v", propio, a.Position(), a.Size(), tira.Size())
			}
		}
	}
}

func TestLaTiraRevelaIconosYConservaSusAvisosDeFoco(t *testing.T) {
	uno := NuevoBotonIcono(iconos.Mas, "Añadir", nil)
	dos := NuevoBoton("", nil).Con(Fantasma, TallaSM)
	dos.SoloIcono = true
	tres := NuevoBotonIcono(iconos.Texto, "Formato", nil)
	uno.Lado, tres.Lado = 32, 32
	avisosBoton, avisosIcono := 0, 0
	dos.AlEnfocar = func() { avisosBoton++ }
	tres.AlEnfocar = func() { avisosIcono++ }
	tira := NuevaTiraDeslizable(32, 4, uno, dos, tres)
	tira.AnchoPropio = true
	tira.HuecoEntre = func(anterior, actual fyne.CanvasObject) float32 {
		if anterior == uno && actual == dos {
			return 2
		}
		return 4
	}
	tira.Resize(fyne.NewSize(50, 32))
	test.WidgetRenderer(tira).Layout(tira.Size())
	if ancho := tira.AnchoContenido(); ancho != 102 {
		t.Fatalf("el grupo de formato no conserva sus huecos: %v", ancho)
	}
	tres.FocusGained()
	if avisosIcono != 1 || tira.Desplazamiento() != 52 || tres.Position().X+tres.Size().Width != 50 {
		t.Fatalf("el foco del icono no revela el final o se perdió el aviso: avisos=%d, desplazamiento=%v, icono=%v/%v", avisosIcono, tira.Desplazamiento(), tres.Position(), tres.Size())
	}
	uno.FocusGained()
	if tira.Desplazamiento() != 0 {
		t.Fatal("el primer icono enfocado sigue fuera del borde izquierdo")
	}
	dos.FocusGained()
	if avisosBoton != 1 || dos.Position().X+dos.Size().Width > 50 {
		t.Fatal("conservar el aviso de Boton impide que la tira lo revele")
	}
	tira.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(-1000, 0)})
	if tira.Desplazamiento() != 52 {
		t.Fatal("el arrastre no alcanza el final con huecos de grupo")
	}
}

func TestLaTiraDeAnchoPropioConservaElSueloTactilSinEnsancharSeparadores(t *testing.T) {
	for _, tactil := range []bool{false, true} {
		t.Run(map[bool]string{false: "escritorio", true: "tactil"}[tactil], func(t *testing.T) {
			t.Cleanup(TactilDePrueba(tactil))
			uno := NuevoBotonIcono(iconos.Mas, "Añadir", nil)
			dos := NuevoBotonIcono(iconos.Texto, "Formato", nil)
			uno.Lado, dos.Lado = 32, 32
			separador := canvas.NewRectangle(color.NRGBA{})
			separador.SetMinSize(fyne.NewSize(1, 8))
			tira := NuevaTiraDeslizable(32, 4, uno, separador, dos)
			tira.AnchoPropio = true
			lado := float32(32)
			if tactil {
				lado = 44
			}
			if tira.MinSize().Height != lado {
				t.Fatalf("la tira debe declarar el alto de sus mandos: %v, quiero %g", tira.MinSize(), lado)
			}
			tira.Resize(fyne.NewSize(50, lado))
			test.WidgetRenderer(tira).Layout(tira.Size())
			for _, b := range []*BotonIcono{uno, dos} {
				if b.Size() != fyne.NewSize(lado, lado) {
					t.Fatalf("el icono perdió el suelo táctil: %v, quiero %gx%g", b.Size(), lado, lado)
				}
			}
			if separador.Size() != fyne.NewSize(1, 8) {
				t.Fatalf("el suelo táctil ha ensanchado la decoración: %v", separador.Size())
			}
			fin := tira.AnchoContenido() - tira.Size().Width
			dos.FocusGained()
			if tira.Desplazamiento() != fin || dos.Position().X+dos.Size().Width != tira.Size().Width {
				t.Fatal("el foco no deja accesible el último mando con su tamaño real")
			}
			tira.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(1e6, 0)})
			if tira.Desplazamiento() != 0 {
				t.Fatal("el gesto no permite volver al primer mando")
			}
		})
	}
}

// TestLaTiraTraeLoElegidoALaVista: las pantallas se rehacen con una tira NUEVA, que
// empieza en el principio, y lo elegido al final de la fila —la pestaña Papelera de
// Photos, el año 2019, el filtro «Vídeo y audio» de Drive— se quedaba detrás del
// difuminado justo después de elegirlo. Con Elegido, la primera vez que la tira tiene
// ancho lo centra si no se veía entero (como `Tabs` y `revelarEnTira` en la web), y no
// lo vuelve a hacer: lo que la persona corra después es suyo.
//
// Visto en ROJO a mano el 2026-12-22: sin el bloque de Elegido en Layout, la tira se
// queda en 0 y el décimo botón está entero fuera.
func TestLaTiraTraeLoElegidoALaVista(t *testing.T) {
	nueva := func(elegido int) (*TiraDeslizable, []fyne.CanvasObject) {
		bs := make([]fyne.CanvasObject, 0, 10)
		for range 10 {
			bs = append(bs, NuevoBoton("", nil).Con(Fantasma, TallaXS))
		}
		tira := NuevaTiraDeslizable(21, 1.75, bs...)
		tira.Elegido = bs[elegido]
		test.WidgetRenderer(tira)
		tira.Resize(fyne.NewSize(100, 21))
		return tira, bs
	}
	// El séptimo empieza en 136,5: centrado en 100 px, la tira se corre 97.
	if tira, _ := nueva(6); tira.Desplazamiento() != 97 {
		t.Errorf("el séptimo elegido: desplazada %g, quiero 97 (centrado)", tira.Desplazamiento())
	}
	// El último no se puede centrar: la tira llega a su final y no más.
	tira, bs := nueva(9)
	if fin := tira.AnchoContenido() - 100; tira.Desplazamiento() != fin {
		t.Errorf("el último elegido: desplazada %g, quiero el final (%g)", tira.Desplazamiento(), fin)
	}
	if x := bs[9].Position().X; x < 0 || x+21 > 100 {
		t.Errorf("el último elegido queda en %g, fuera de los 100 px de la tira", x)
	}
	// Lo que ya se ve no mueve nada.
	if tira, _ := nueva(1); tira.Desplazamiento() != 0 {
		t.Errorf("el segundo elegido, que ya se veía: desplazada %g", tira.Desplazamiento())
	}
	// Una sola vez: corrida a mano y vuelta a colocar, se queda donde la dejaron.
	tira.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(60, 0)})
	quieta := tira.Desplazamiento()
	tira.Resize(fyne.NewSize(101, 21))
	if tira.Desplazamiento() != quieta {
		t.Errorf("al volver a colocarla, Elegido la ha movido de %g a %g", quieta, tira.Desplazamiento())
	}
}

// TestArrastrarEnVerticalSobreLaTiraDesplazaLaPagina: el driver móvil le da el arrastre
// entero a la tira, que es lo más interior que se arrastra; el vertical es de la página
// que la contiene y el horizontal, suyo. Al soltar se olvida de esa página.
//
// ROJO DEDUCIDO sin `desplazadorBajo`: la página no se movía si el dedo empezaba en los
// filtros.
func TestArrastrarEnVerticalSobreLaTiraDesplazaLaPagina(t *testing.T) {
	bs := make([]fyne.CanvasObject, 0, 8)
	for range 8 {
		bs = append(bs, NuevoBoton("Filtro", nil).Con(Secundario, TallaSM))
	}
	tira := NuevaTiraDeslizable(28, 4, bs...)
	tira.AnchoPropio = true
	alto := canvas.NewRectangle(color.NRGBA{})
	alto.SetMinSize(fyne.NewSize(100, 2000))
	pagina := container.NewVScroll(container.NewVBox(tira, alto))
	w := test.NewTempWindow(t, pagina)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(200, 400))

	en := fyne.PointEvent{AbsolutePosition: fyne.NewPos(20, 10)}
	tira.Dragged(&fyne.DragEvent{PointEvent: en, Dragged: fyne.NewDelta(3, -60)})
	if pagina.Offset.Y != 60 || tira.Desplazamiento() != 0 {
		t.Errorf("en vertical la página va a %v y la tira a %v; quiero 60 y 0", pagina.Offset.Y, tira.Desplazamiento())
	}
	tira.Dragged(&fyne.DragEvent{PointEvent: en, Dragged: fyne.NewDelta(-30, 2)})
	if pagina.Offset.Y != 60 || tira.Desplazamiento() != 30 {
		t.Errorf("en horizontal la página va a %v y la tira a %v; quiero 60 y 30", pagina.Offset.Y, tira.Desplazamiento())
	}
	tira.DragEnd()
	if tira.pagina != nil || tira.buscada {
		t.Error("al soltar, la tira sigue apuntando a la página")
	}
}

// cuentaRepintados cuenta sus Refresh.
type cuentaRepintados struct {
	widget.BaseWidget
	veces int
}

func (c *cuentaRepintados) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.NRGBA{}))
}
func (c *cuentaRepintados) MinSize() fyne.Size { return fyne.NewSize(80, 32) }
func (c *cuentaRepintados) Refresh()           { c.veces++ }

// TestLaTiraRepintaASusBotones: refrescar la tira repinta a sus hijos, como en un
// `fyne.Container`; correrla con el dedo solo los recoloca.
//
// VISTO EN ROJO (2026-12-28): la tira solo los colocaba, y los filtros rápidos de Mail se
// quedaban apagados al ponerlos.
func TestLaTiraRepintaASusBotones(t *testing.T) {
	bs := make([]fyne.CanvasObject, 0, 8)
	for range 8 {
		c := &cuentaRepintados{}
		c.ExtendBaseWidget(c)
		bs = append(bs, c)
	}
	tira := NuevaTiraDeslizable(32, 4, bs...)
	tira.AnchoPropio = true
	w := test.NewTempWindow(t, tira)
	w.Resize(fyne.NewSize(200, 60))
	primero := bs[0].(*cuentaRepintados)
	antes := primero.veces
	tira.mover(20)
	if primero.veces != antes || tira.Desplazamiento() != 20 {
		t.Errorf("correr la tira a %v repinta los botones %d veces", tira.Desplazamiento(), primero.veces-antes)
	}
	tira.Refresh()
	if primero.veces != antes+1 {
		t.Errorf("al refrescar la tira sus botones se repintan %d veces", primero.veces-antes)
	}
}

// TestLosContenedoresRepintanLoDeDentro: refrescar uno es «cambió lo de dentro», como en un
// `fyne.Container`. Quien apaga un botón y refresca lo que lo contiene cuenta con que se vea.
//
// VISTO EN ROJO (2026-12-28): ninguno de estos lo hacía, y el «Enviar» de una factura del
// ERP seguía con pinta de apagado después de un fallo.
func TestLosContenedoresRepintanLoDeDentro(t *testing.T) {
	for nombre, montar := range map[string]func(fyne.CanvasObject) fyne.CanvasObject{
		"el pie del diálogo":      func(o fyne.CanvasObject) fyne.CanvasObject { return NuevoDialogo("x", nil).Con(DialogoMD, o) },
		"el cuerpo de la tarjeta": func(o fyne.CanvasObject) fyne.CanvasObject { return NuevaTarjeta("x", o) },
		"el cuerpo de la sección": func(o fyne.CanvasObject) fyne.CanvasObject { return NuevaSeccionAjustes("x", "", o) },
		"las acciones de la sección": func(o fyne.CanvasObject) fyne.CanvasObject {
			s := NuevaSeccionAjustes("x", "", nil)
			s.Acciones = []fyne.CanvasObject{o}
			return s
		},
		"las secciones de los ajustes": func(o fyne.CanvasObject) fyne.CanvasObject {
			return NuevoMarcoAjustes("x", "", NuevaSeccionAjustes("y", "", o))
		},
	} {
		c := &cuentaRepintados{}
		c.ExtendBaseWidget(c)
		fuera := montar(c)
		w := test.NewTempWindow(t, fuera)
		w.Resize(fyne.NewSize(600, 400))
		antes := c.veces
		fuera.Refresh()
		if c.veces == antes {
			t.Errorf("%s no se repinta con lo que lo contiene", nombre)
		}
	}
}

// TestLaMigaActualNaceConSuTinta: la carpeta en la que se está va en `text`, no atenuada
// como las que llevan a otra.
//
// VISTO EN ROJO (2026-12-28, con el recorrido): salía atenuada hasta pasar el ratón.
func TestLaMigaActualNaceConSuTinta(t *testing.T) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	m := NuevaMiga("Actas", nil)
	m.Actual = true
	r, _ := test.WidgetRenderer(m).(*migaRenderer)
	if r.rotulo.Color != color.Color(tema.Color("text", v)) {
		t.Errorf("la miga actual nace en %v", r.rotulo.Color)
	}
}
