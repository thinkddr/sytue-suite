// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"fmt"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// bandaAncha es una pestaña de doce grupos de cuatro botones: unos 1.700 px, más que una
// ventana de 1280, como Datos de Calcus (1.502 medidos el 2026-10-16).
func bandaAncha(c *Contexto) fyne.CanvasObject {
	var objs []fyne.CanvasObject
	for i := range 12 {
		if i > 0 {
			objs = append(objs, SeparadorGrupos())
		}
		ctl := make([]fyne.CanvasObject, 0, 4)
		for range 4 {
			ctl = append(ctl, NuevoBotonCinta(iconos.EdNegrita, "b", func() {}))
		}
		objs = append(objs, NuevoGrupo("Grupo con nombre largo", ctl...))
	}
	return Grupos(objs...)
}

func cintaAncha(t *testing.T, ancho float32) (*Cinta, fyne.Window) {
	t.Helper()
	ctx := &Contexto{Tipo: Documento, Zoom: 100, Estado: Listo, T: func(k string, _ i18n.Vars) string { return k }}
	r := Genericas()
	r.Sustituir("inicio", bandaAncha)
	m := NuevoMarco(ctx, r, nil)
	w := test.NewTempWindow(t, m)
	w.Resize(fyne.NewSize(ancho, 800))
	return m.cinta, w
}

// TestLaBandaQueNoCabeSeDesplazaYTieneMas: lo que no cabe NO se queda fuera de la ventana,
// que es lo que pasaba en Calcus a 1280 con «Ventana» y «Proteger». La banda acaba antes de
// «Más», «Más» va en la fila de controles, y el último grupo se alcanza desplazando.
// VISTO EN ROJO con la banda sin DesplazaLado (el último grupo empezaba en x=1.6xx).
func TestLaBandaQueNoCabeSeDesplazaYTieneMasDespuesDeGirar(t *testing.T) {
	defer ui.TactilDePrueba(false)()
	c, _ := cintaAncha(t, 1280)
	if c.Size().Height != AltoCinta() || c.banda.Size().Height != AltoBanda-tema.Borde {
		t.Fatal("el puntero fino perdió la banda de escritorio")
	}
	for _, o := range objetosDeBanda(c.cuerpo) {
		if g, ok := o.(*Grupo); ok && (g.AlPrincipio || !g.conRotulo()) {
			t.Fatal("el puntero fino perdió los rótulos de sus grupos")
		}
	}
	if !c.mas.Visible() {
		t.Fatal("la banda no cabe y no hay «Más»")
	}
	if fin := c.banda.Position().X + c.banda.Size().Width; fin > c.mas.Position().X+0.5 {
		t.Errorf("la banda acaba en %.1f y «Más» empieza en %.1f", fin, c.mas.Position().X)
	}
	fila := AltoDeTira() + ArribaGrupo + (AltoFilaGrupo-c.mas.Size().Height)/2
	if c.mas.Position().Y != fila {
		t.Errorf("«Más» está en y=%.1f y la fila de controles lo pone en %.1f", c.mas.Position().Y, fila)
	}
	objs := objetosDeBanda(c.cuerpo)
	ultimo := objs[len(objs)-1]
	d := fyne.CurrentApp().Driver()
	if d.AbsolutePositionForObject(ultimo).X < 1280 {
		t.Fatal("con la banda sin desplazar, el último grupo ya se ve: la prueba no mide nada")
	}
	c.banda.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(-10000, 0)})
	x := d.AbsolutePositionForObject(ultimo).X
	if fin := x + ultimo.Size().Width; x < 0 || fin > c.mas.Position().X+0.5 {
		t.Errorf("desplazada hasta el fondo, el último grupo va de %.1f a %.1f y «Más» empieza en %.1f", x, fin, c.mas.Position().X)
	}
}

func TestLaBandaMovilAlcanzaLosExtremosYAbreSusPaneles(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	for _, ancho := range []float32{320, 390, 1024} {
		t.Run(fmt.Sprint(ancho), func(t *testing.T) {
			ctx := &Contexto{Tipo: Documento, Zoom: 100, Estado: Listo, T: func(k string, _ i18n.Vars) string { return k }}
			r := Genericas()
			var muestra *MuestraCinta
			r.Sustituir("inicio", func(c *Contexto) fyne.CanvasObject {
				grupos := objetosDeBanda(bandaAncha(c))
				muestra = NuevaMuestraCinta(c, iconos.EdColorTexto, "Color", PaletaContenido[0], nil, nil)
				return Grupos(append(grupos, SeparadorGrupos(), NuevoGrupo("Color", muestra))...)
			})
			c := NuevaCinta(ctx, r)
			w := test.NewTempWindow(t, container.NewBorder(c, nil, nil, nil, ui.NuevoLiso("bg")))
			w.SetPadded(false)
			w.Resize(fyne.NewSize(ancho, 740))
			alto := c.Size().Height
			quiereAlto := AltoDeTira() + AltoBandaEstrecha
			if alto != quiereAlto || c.Alto(ancho) != quiereAlto || c.MinSize().Height != quiereAlto || c.banda.Size().Height != AltoBandaEstrecha-tema.Borde {
				t.Fatalf("a %g táctil: cinta %g/%g, mínimo %g, banda %g; se necesita una fila sin rótulos", ancho, alto, c.Alto(ancho), c.MinSize().Height, c.banda.Size().Height)
			}
			d := fyne.CurrentApp().Driver()
			arriba := d.AbsolutePositionForObject(c.banda).Y
			for _, o := range objetosDeBanda(c.cuerpo) {
				if g, ok := o.(*Grupo); ok {
					if !g.AlPrincipio || g.conRotulo() || g.Desplegado || test.WidgetRenderer(g).(*grupoRenderer).rotulo.Visible() {
						t.Fatal("la banda táctil conserva rótulos o un grupo expandido")
					}
					for _, control := range g.Controles {
						y := d.AbsolutePositionForObject(control).Y
						if control.Size().Width < 44 || control.Size().Height < 44 || y < arriba || y+control.Size().Height > arriba+AltoBandaEstrecha-tema.Borde {
							t.Fatalf("control táctil fuera de la única fila: %v/%v en y=%g", control.Position(), control.Size(), arriba)
						}
					}
				}
			}
			if !c.banda.Visible() || c.mas.Visible() || c.banda.Size().Width != ancho {
				t.Fatalf("móvil pierde la fila visible o reserva una expansión: %v", c.banda.Size())
			}
			capturar := func(nombre string) {
				t.Helper()
				if dir := os.Getenv("SYTUE_CINTA_CAPTURAS"); dir != "" {
					if err := os.MkdirAll(dir, 0o755); err != nil {
						t.Fatal(err)
					}
					f, err := os.Create(filepath.Join(dir, fmt.Sprintf("native-%g-%s.png", ancho, nombre)))
					if err != nil {
						t.Fatal(err)
					}
					defer f.Close()
					if err := png.Encode(f, w.Canvas().Capture()); err != nil {
						t.Fatal(err)
					}
				}
			}
			capturar("inicio")
			c.banda.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(-10000, 0)})
			pos := d.AbsolutePositionForObject(muestra)
			if pos.X < 0 || pos.X+muestra.Size().Width > ancho+0.5 || c.banda.X() == 0 {
				t.Fatalf("el gesto no alcanza el último control: %v", pos)
			}
			capturar("derecha")
			c.banda.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(10000, 0)})
			w.Canvas().Focus(muestra)
			if c.banda.X() == 0 {
				t.Fatal("el foco no lleva el último control a la vista")
			}
			test.Tap(muestra)
			if len(w.Canvas().Overlays().List()) == 0 {
				t.Fatal("la paleta queda encerrada en la banda")
			}
			p := d.AbsolutePositionForObject(muestra.paleta)
			if p.X < 0 || p.Y < 0 || p.X+muestra.paleta.Size().Width > ancho+0.5 || p.Y+muestra.paleta.Size().Height > 740 {
				t.Fatalf("la paleta sale del viewport: %v %v", p, muestra.paleta.Size())
			}
			capturar("paleta")
			test.Tap(muestra.paleta.celdas[1].(*celdaPaleta))
			if muestra.Color != PaletaContenido[1] || c.Size().Height != alto || c.desplegada != nil {
				t.Fatal("usar el panel cambió el alto o expandió la cinta")
			}
		})
	}
}

// TestMasDespliegaLaBandaYUnaAccionLaPliega: «Más» despliega TODA la pestaña en líneas,
// con los rótulos y sin separadores, y pulsar una acción —que reconstruye la cinta— la
// pliega, como `onPanelClick` de Ribbon.tsx. VISTO EN ROJO sin plegarMas en Reconstruir.
func TestMasDespliegaLaBandaYUnaAccionLaPliega(t *testing.T) {
	c, w := cintaAncha(t, 1280)
	c.mas.Tapped(nil)
	if c.desplegada == nil || !c.desplegada.Abierto() || !c.mas.Abierto {
		t.Fatal("«Más» no despliega la banda")
	}
	capas := w.Canvas().Overlays().List()
	if len(capas) == 0 {
		t.Fatal("la banda desplegada no está en la capa de encima")
	}
	grupos, separadores := 0, 0
	var contar func(o fyne.CanvasObject)
	contar = func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *Grupo:
			if x.Visible() {
				grupos++
				if !x.conRotulo() {
					t.Errorf("desplegado, el grupo %q no lleva rótulo", x.Rotulo)
				}
			}
			return
		case *separador:
			if x.Visible() {
				separadores++
			}
			return
		case *fyne.Container:
			for _, h := range x.Objects {
				contar(h)
			}
		case fyne.Widget:
			for _, h := range test.WidgetRenderer(x).Objects() {
				contar(h)
			}
		}
	}
	contar(capas[len(capas)-1])
	if grupos != 12 || separadores != 0 {
		t.Errorf("desplegada enseña %d grupos y %d separadores; tendrían que ser 12 y 0", grupos, separadores)
	}
	c.Reconstruir()
	if c.desplegada != nil || c.mas.Abierto {
		t.Error("pulsar una acción no pliega la banda desplegada")
	}
}

// TestGuardarNoPliegaLaCinta: el autoguardado cambia el chip él solo, un segundo después de cada
// edición. Al rehacer el marco entero plegaba la cinta desplegada y, con ella, cerraba la paleta
// o el menú que se acabara de abrir.
func TestGuardarNoPliegaLaCinta(t *testing.T) {
	c, w := cintaAncha(t, 1280)
	m := w.Content().(*Marco)
	c.mas.Tapped(nil)
	for _, g := range []Guardado{Sucio, Guardando, FalloAlGuardar, Limpio} {
		m.PonerGuardado(g)
		// Sin hora de guardado el chip dice «Guardado» y no pasa solo a «hace 5 s»: en una máquina
		// lenta el salto caía entre las dos capturas y parecía algo sin repintar (v4.5.0 en el CI).
		m.cabecera.guardadoEn = time.Time{}
		if c.desplegada == nil || !c.desplegada.Abierto() {
			t.Fatalf("al pasar a %v se pliega la cinta", g)
		}
		if got := recorrido.SinRepintar(w.Canvas()); len(got) > 0 {
			t.Errorf("al pasar a %v cambia sin repintarse: %v", g, got)
		}
	}
}

// TestLosControlesNacenConSuEstado: la cinta se rehace a cada cambio, así que un control que solo
// pinta su estado al repintarse no lo enseña nunca. «Actividad» salía sin marcar con su panel
// abierto.
func TestLosControlesNacenConSuEstado(t *testing.T) {
	chip := NuevoChipCinta("Actividad", "Actividad", nil)
	chip.Abierto = true
	apagado := NuevoChipCinta("Historial", "Historial", nil)
	apagado.Inerte = true
	w := test.NewTempWindow(t, container.NewVBox(chip, apagado))
	if got := recorrido.SinRepintar(w.Canvas()); len(got) > 0 {
		t.Errorf("nacen sin su estado: %v", got)
	}
}

// TestLosSeparadoresQueSobranNoSePintan: un grupo que no se monta deja juntos a sus dos
// separadores, y la banda enseñaba un «‖» (medido en la web entre «Formulario» y
// «Comentario»). Ni al principio, ni al final, ni detrás de otro.
func TestLosSeparadoresQueSobranNoSePintan(t *testing.T) {
	g := func() fyne.CanvasObject { return NuevoGrupo("g", NuevoBotonCinta(iconos.EdNegrita, "b", nil)) }
	s1, s2, s3, s4 := SeparadorGrupos(), SeparadorGrupos(), SeparadorGrupos(), SeparadorGrupos()
	fila := Grupos(s1, g(), s2, s3, g(), s4)
	fila.Refresh()
	_ = fila.MinSize()
	for i, c := range []struct {
		s     fyne.CanvasObject
		visto bool
	}{{s1, false}, {s2, true}, {s3, false}, {s4, false}} {
		if c.s.Visible() != c.visto {
			t.Errorf("separador %d: visible %v, y tendría que ser %v", i+1, c.s.Visible(), c.visto)
		}
	}
}

// TestLaCintaConElDedoMide44: con el dedo, todo lo que se pulsa en la cinta mide 44 como
// poco, y la tira de pestañas sube a 44 (`data-suelo-tactil` y `--editor-tabs-h` de la
// web). VISTO EN ROJO sin el suelo: los botones medían 28.
func TestLaCintaConElDedoMide44(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	if m := MedidaBotonCinta(); m.Width < 44 || m.Height < 44 {
		t.Errorf("el botón de la cinta mide %v con el dedo", m)
	}
	sel := NuevoSelectorCinta("Selector táctil", 20, []Opcion{{"a", "A"}}, "a", nil)
	sel.Alto = 24 // los paneles pueden pedir una densidad menor en escritorio
	if m := sel.MinSize(); m.Width < 44 || m.Height < 44 {
		t.Errorf("el selector de la cinta anula el suelo táctil: %v", m)
	}
	if h := MedidaPestanaCinta("Vista", false).Height; h < 43 {
		t.Errorf("la pestaña mide %.1f de alto con el dedo", h)
	}
	if h := MedidaChipCinta("Más").Height; h < 44 {
		t.Errorf("«Más» mide %.1f de alto con el dedo", h)
	}
	if h := MedidaBotonArchivo("Archivo").Height; h < 44 {
		t.Errorf("«Archivo» mide %.1f de alto con el dedo", h)
	}
	if AltoDeTira() != 44 {
		t.Errorf("la tira mide %.1f con el dedo", AltoDeTira())
	}
}

// TestElChipAbiertoSeVe: con su desplegable abierto («Historial», «Actividad»), el chip se
// pinta `selected`, como `aria-expanded:bg-selected` de CHIP_BTN; cerrado, vuelve. VISTO EN
// ROJO sin el `abierto()` del renderer: el chip no cambiaba con el menú abierto.
func TestElChipAbiertoSeVe(t *testing.T) {
	chip := NuevoChipCinta("Historial", "Historial", nil)
	w := test.NewTempWindow(t, chip)
	w.Resize(fyne.NewSize(200, 80))
	r := test.WidgetRenderer(chip).(*chipRenderer)
	fondo := func() color.Color {
		objs := r.caja.Objetos()
		return objs[len(objs)-1].(*canvas.Rectangle).FillColor
	}
	reposo := fondo()
	m := ui.NuevoMenu(ui.NuevoElementoMenu("v1", iconos.Ninguno, func() {}))
	chip.mostrarMenu(m)
	if !chip.abierto() || fondo() == reposo {
		t.Fatalf("con el menú abierto el chip no cambia (fondo %v)", fondo())
	}
	m.Cerrar()
	if chip.abierto() || fondo() != reposo {
		t.Errorf("cerrado el menú, el chip sigue abierto (fondo %v)", fondo())
	}
}

// arrastrableMovilCinta replica `findObjectAtPositionMatching` del driver móvil de Fyne:
// devuelve el descendiente visible más profundo en `pos` que implemente `fyne.Draggable`
// o `mobile.Touchable`, convertido a `fyne.Draggable`.
func arrastrableMovilCinta(raiz fyne.CanvasObject, pos fyne.Position) fyne.Draggable {
	var hallado fyne.CanvasObject
	var caminar func(o fyne.CanvasObject, origen, clipPos fyne.Position, clipTam fyne.Size)
	caminar = func(o fyne.CanvasObject, origen, clipPos fyne.Position, clipTam fyne.Size) {
		if o == nil || !o.Visible() {
			return
		}
		p := origen.Add(o.Position())
		tam := o.Size()
		if pos.X < clipPos.X || pos.Y < clipPos.Y || pos.X >= clipPos.X+clipTam.Width || pos.Y >= clipPos.Y+clipTam.Height {
			return
		}
		dentro := pos.X >= p.X && pos.Y >= p.Y && pos.X < p.X+tam.Width && pos.Y < p.Y+tam.Height
		recorta := false
		if _, ok := o.(fyne.Scrollable); ok {
			recorta = true
		}
		var hijos []fyne.CanvasObject
		switch x := o.(type) {
		case fyne.Widget:
			r := test.WidgetRenderer(x)
			if _, ok := r.(interface{ IsClip() }); ok {
				recorta = true
			}
			hijos = r.Objects()
		case *fyne.Container:
			hijos = x.Objects
		}
		if recorta && !dentro {
			return
		}
		if dentro {
			switch o.(type) {
			case fyne.Draggable, mobile.Touchable:
				hallado = o
			}
		}
		sigPos, sigTam := clipPos, clipTam
		if recorta {
			x0 := max(clipPos.X, p.X)
			y0 := max(clipPos.Y, p.Y)
			x1 := min(clipPos.X+clipTam.Width, p.X+tam.Width)
			y1 := min(clipPos.Y+clipTam.Height, p.Y+tam.Height)
			sigPos = fyne.NewPos(x0, y0)
			sigTam = fyne.NewSize(max(x1-x0, 0), max(y1-y0, 0))
		}
		for _, h := range hijos {
			caminar(h, p, sigPos, sigTam)
		}
	}
	caminar(raiz, fyne.NewPos(0, 0), fyne.NewPos(0, 0), raiz.Size())
	d, _ := hallado.(fyne.Draggable)
	return d
}

// TestLaCintaMovilSeDesplazaConElDedoSobrePestanasYBotones: en iOS y Android un dedo
// sobre una pestaña o un botón de la cinta tiene que alcanzar `c.tira` y `c.banda` como
// `fyne.Draggable` (el driver móvil nunca envía `Scrolled` con un dedo) y llevar hasta
// el extremo tanto la tira como la banda, también en apaisado compacto.
func TestLaCintaMovilSeDesplazaConElDedoSobrePestanasYBotones(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	ctx := &Contexto{Tipo: Documento, Zoom: 100, Estado: Listo, T: func(k string, _ i18n.Vars) string { return k }}
	r := Genericas()
	for i := range 6 {
		r.Insertar("", Pestana{
			ID:     fmt.Sprintf("extra-%d", i),
			Rotulo: fmt.Sprintf("Pestaña extra %d", i),
			Tipos:  []Tipo{Documento},
			Cuerpo: bandaAncha,
		})
	}
	r.Sustituir("inicio", bandaAncha)
	c := NuevaCinta(ctx, r)
	w := test.NewTempWindow(t, container.NewBorder(c, nil, nil, nil, ui.NuevoLiso("bg")))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 740))
	drv := fyne.CurrentApp().Driver()

	// 1. Tira de pestañas: tocar sobre la primera pestaña arrastra `c.tira` hasta la última.
	p0 := drv.AbsolutePositionForObject(c.tiras[0]).AddXY(10, 10)
	dragTira := arrastrableMovilCinta(w.Canvas().Content(), p0)
	if dragTira != c.tira {
		t.Fatalf("sobre una pestaña el driver móvil alcanza %T y no c.tira", dragTira)
	}
	dragTira.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(-2000, 0)})
	dragTira.DragEnd()
	ultimaPestana := c.tiras[len(c.tiras)-1]
	if fin := drv.AbsolutePositionForObject(ultimaPestana).X + ultimaPestana.Size().Width; c.tira.X() == 0 || fin > 390+0.5 {
		t.Fatalf("el dedo no alcanza la última pestaña: X=%g, fin=%g", c.tira.X(), fin)
	}

	// 2. Banda de comandos: tocar sobre el primer botón arrastra `c.banda` hasta el último grupo.
	grupos := objetosDeBanda(c.cuerpo)
	primerBoton := grupos[0].(*Grupo).Controles[0]
	b0 := drv.AbsolutePositionForObject(primerBoton).AddXY(10, 10)
	dragBanda := arrastrableMovilCinta(w.Canvas().Content(), b0)
	if dragBanda != c.banda {
		t.Fatalf("sobre un botón de la cinta el driver móvil alcanza %T y no c.banda", dragBanda)
	}
	dragBanda.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(-5000, 0)})
	dragBanda.DragEnd()
	ultimoGrupo := grupos[len(grupos)-1]
	if fin := drv.AbsolutePositionForObject(ultimoGrupo).X + ultimoGrupo.Size().Width; c.banda.X() == 0 || fin > 390+0.5 {
		t.Fatalf("el dedo no alcanza el último grupo de la banda: X=%g, fin=%g", c.banda.X(), fin)
	}

	// 3. Teléfono apaisado compacto: en el Marco la banda compacta también se desplaza con el dedo.
	m := NuevoMarco(ctx, r, nil)
	wm := test.NewTempWindow(t, m)
	wm.SetPadded(false)
	wm.Resize(fyne.NewSize(844, 360))
	cm := m.cinta
	if !cm.compacta {
		t.Fatal("a 844×360 táctil no entró el modo compacto")
	}
	cm.banda.Mostrar(0, 0)
	gruposCompactos := objetosDeBanda(cm.cuerpo)
	bc := drv.AbsolutePositionForObject(gruposCompactos[0].(*Grupo).Controles[0]).AddXY(10, 10)
	dragCompacta := arrastrableMovilCinta(wm.Canvas().Content(), bc)
	if dragCompacta != cm.banda {
		t.Fatalf("en modo compacto el driver móvil alcanza %T y no cm.banda", dragCompacta)
	}
	dragCompacta.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(-5000, 0)})
	dragCompacta.DragEnd()
	if cm.banda.X() == 0 {
		t.Fatal("en modo compacto el dedo no desplaza la banda")
	}
}

// TestElRotuloDelGrupoSeLeeEnLosDosTemas: el rótulo de un grupo de la cinta es
// `sytue-meta-dense`, que tiñe de `text-subtle` y cambia con el tema. Fyne usaba
// `neutral-500` en los dos: en claro casi coincide, pero en oscuro quedaba a 2,1:1 sobre
// la cinta y «Fuente», «Párrafo» o «Trazo» no se leían.
//
// Visto en ROJO el 2026-12-22: en oscuro pintaba {84 101 105} y `text-subtle` es
// {163 174 177}.
func TestElRotuloDelGrupoSeLeeEnLosDosTemas(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	for _, variante := range []string{"claro", "oscuro"} {
		tema.Elegir(variante)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		g := NuevoGrupo("Fuente", NuevoBotonCinta(iconos.EdNegrita, "b", nil))
		r := test.WidgetRenderer(g).(*grupoRenderer)
		r.Refresh()
		if got, want := r.rotulo.Color, tema.Color("text-subtle", v); got != want {
			t.Errorf("%s: el rótulo pinta %v y `text-subtle` es %v", variante, got, want)
		}
	}
}
