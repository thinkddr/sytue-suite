// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

type piezaMantener struct {
	widget.BaseWidget
	disponible   bool
	pulsada      int
	mantenida    atomic.Int32
	ultimaPos    fyne.Position
	alMantener   func(*fyne.PointEvent)
	rectInterno  *canvas.Rectangle
	botonInterno *Boton
}

var (
	_ fyne.Tappable          = (*piezaMantener)(nil)
	_ fyne.SecondaryTappable = (*piezaMantener)(nil)
	_ MantenerDisponible     = (*piezaMantener)(nil)
)

func nuevaPiezaMantener(disponible bool) *piezaMantener {
	p := &piezaMantener{disponible: disponible}
	p.ExtendBaseWidget(p)
	return p
}

func (p *piezaMantener) Tapped(*fyne.PointEvent) { p.pulsada++ }

func (p *piezaMantener) TappedSecondary(ev *fyne.PointEvent) {
	p.mantenida.Add(1)
	if ev != nil {
		p.ultimaPos = ev.Position
	}
	if p.alMantener != nil {
		p.alMantener(ev)
	}
}

func (p *piezaMantener) MantenerDisponible() bool { return p.disponible }

func (p *piezaMantener) MinSize() fyne.Size { return fyne.NewSize(160, 64) }

func (p *piezaMantener) CreateRenderer() fyne.WidgetRenderer {
	p.rectInterno = canvas.NewRectangle(color.NRGBA{R: 220, G: 220, B: 230, A: 255})
	if p.botonInterno != nil {
		return widget.NewSimpleRenderer(container.NewStack(p.rectInterno, p.botonInterno))
	}
	return widget.NewSimpleRenderer(p.rectInterno)
}

func conEsperaMantenerCorta(t *testing.T, d time.Duration) {
	t.Helper()
	antes := esperaMantener
	esperaMantener = d
	t.Cleanup(func() { esperaMantener = antes })
}

func esperarCondicion(t *testing.T, msg string, ok func() bool) {
	t.Helper()
	tope := time.Now().Add(2 * time.Second)
	for time.Now().Before(tope) {
		fyne.DoAndWait(func() {})
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal(msg)
}

// TestGestoMantenerDisparaEnCalienteYBloqueaTapAlSoltar: sin ningún evento de movimiento,
// el temporizador dispara TappedSecondary con el dedo aún apoyado incluso bajo capas
// hermanas (CapaFlotante + PilaAvisos) y con RefrescarAlTirar arriba; soltar reclama el
// gesto para que el driver descarte el tap normal y no se dispare dos veces.
func TestGestoMantenerDisparaEnCalienteYBloqueaTapAlSoltar(t *testing.T) {
	t.Cleanup(MovilDePrueba(true))
	t.Cleanup(TactilDePrueba(true))
	conEsperaMantenerCorta(t, 25*time.Millisecond)

	pieza := nuevaPiezaMantener(true)
	desplazar := container.NewVScroll(container.NewVBox(pieza, cuerpoDe(600)))
	refrescos := 0
	lista := RefrescarAlTirar(desplazar, &RefrescoLista{
		Arriba:     func() bool { return desplazar.Offset.Y <= 0.5 },
		Actualizar: func() { refrescos++ },
	})
	armazon := NuevoArmazon(lista)
	fab := NuevoBotonFlotante("Nuevo", func() {})
	avisos := NuevaPilaAvisos()

	b := barraPruebaA(t, 390)
	w := test.NewTempWindow(t, b.Montar(container.NewStack(armazon, container.New(CapaFlotante{}, fab), avisos)))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 844))

	raiz := w.Canvas().Content().(*raizGestos)
	raiz.gestos.canvas = w.Canvas()

	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(pieza)
	centro := fyne.NewPos(pos.X+pieza.Size().Width/2, pos.Y+pieza.Size().Height/2)
	rutaEclipsada := []fyne.CanvasObject{raiz, avisos}

	comprobarFiltro(t, &raiz.gestos, eventoGesto(mobile.FilterBegin, centro.X, centro.Y, rutaEclipsada...), mobile.FilterDefer)
	esperarCondicion(t, "el temporizador de mantener no disparó TappedSecondary con el dedo quieto", func() bool {
		return pieza.mantenida.Load() == 1
	})
	// Soltar después de disparar debe reclamar la secuencia (nunca FilterPass) y no repetir.
	comprobarFiltro(t, &raiz.gestos, eventoGesto(mobile.FilterEnd, centro.X, centro.Y, rutaEclipsada...), mobile.FilterClaim)
	if pieza.mantenida.Load() != 1 || refrescos != 0 || pieza.pulsada != 0 {
		t.Fatalf("mantenida=%d refrescos=%d pulsada=%d", pieza.mantenida.Load(), refrescos, pieza.pulsada)
	}
}

// TestGestoMantenerToleraTemblorYCedeAlArrastrar: un leve temblor del pulgar (< 12 dp)
// sigue activando la selección; arrastrar >= 12 dp cancela el temporizador y deja pasar
// el desplazamiento o tirar para refrescar; un toque breve tampoco dispara mantener.
func TestGestoMantenerToleraTemblorYCedeAlArrastrar(t *testing.T) {
	t.Cleanup(MovilDePrueba(true))
	t.Cleanup(TactilDePrueba(true))
	conEsperaMantenerCorta(t, 40*time.Millisecond)

	pieza := nuevaPiezaMantener(true)
	desplazar := container.NewVScroll(container.NewVBox(pieza, cuerpoDe(600)))
	refrescos := 0
	lista := RefrescarAlTirar(desplazar, &RefrescoLista{
		Arriba:     func() bool { return desplazar.Offset.Y <= 0.5 },
		Actualizar: func() { refrescos++ },
	})
	w := test.NewTempWindow(t, conGestosMoviles(NuevoArmazon(lista)))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 844))

	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(pieza)
	centro := fyne.NewPos(pos.X+pieza.Size().Width/2, pos.Y+pieza.Size().Height/2)

	// 1. Leve temblor de 6 dp durante 50 ms dispara la pulsación larga.
	if !MantenerDePrueba(w.Canvas(), centro, 50*time.Millisecond, fyne.NewDelta(6, -5)) {
		t.Fatal("un temblor menor de 12 dp canceló la pulsación larga")
	}
	if pieza.mantenida.Load() != 1 {
		t.Fatalf("mantenida=%d; quiero 1", pieza.mantenida.Load())
	}

	// 2. Toque breve (< 40 ms) pasa al control sin disparar mantener.
	if MantenerDePrueba(w.Canvas(), centro, 10*time.Millisecond, fyne.Delta{}) {
		t.Fatal("un toque breve disparó mantener")
	}
	if pieza.mantenida.Load() != 1 {
		t.Fatalf("un toque breve incrementó mantenida a %d", pieza.mantenida.Load())
	}

	// 3. Arrastre vertical grande (tirón para refrescar) cancela el temporizador y refresca.
	if !TirarDePrueba(w.Canvas(), centro, 100) {
		t.Fatal("tirar hacia abajo sobre una pieza seleccionable no activó el refresco")
	}
	time.Sleep(60 * time.Millisecond)
	if refrescos != 1 || pieza.mantenida.Load() != 1 {
		t.Fatalf("tras tirar: refrescos=%d mantenida=%d", refrescos, pieza.mantenida.Load())
	}
}

// TestGestoMantenerRespetaDisponibilidadCapasYSombra: comprueba MantenerDisponible,
// diálogos/overlays, sombras de hermanos interactivos u opacos, insignias no interactivas
// encima (como en ERP) y botones internos en e.Path.
func TestGestoMantenerRespetaDisponibilidadCapasYSombra(t *testing.T) {
	t.Cleanup(MovilDePrueba(true))
	t.Cleanup(TactilDePrueba(true))
	conEsperaMantenerCorta(t, 25*time.Millisecond)

	pieza := nuevaPiezaMantener(false)
	insignia := NuevaInsignia("Activo", InsigniaExito)
	tapa := canvas.NewRectangle(color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	tapa.Hide()
	botonEncima := NuevoBoton("Acción", func() {})
	botonEncima.Hide()

	capa := container.NewStack(pieza, container.NewCenter(insignia), tapa, botonEncima)
	w := test.NewTempWindow(t, conGestosMoviles(NuevoArmazon(capa)))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(300, 120))

	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(pieza)
	centro := fyne.NewPos(pos.X+pieza.Size().Width/2, pos.Y+pieza.Size().Height/2)

	// 1. MantenerDisponible() == false no reclama ni dispara.
	if MantenerDePrueba(w.Canvas(), centro, 50*time.Millisecond, fyne.Delta{}) {
		t.Fatal("disparó mantener cuando MantenerDisponible era false")
	}

	// 2. Disponible, con insignia no interactiva encima (patrón ERP), sí dispara.
	pieza.disponible = true
	if !MantenerDePrueba(w.Canvas(), centro, 50*time.Millisecond, fyne.Delta{}) || pieza.mantenida.Load() != 1 {
		t.Fatalf("una insignia decorativa encima bloqueó mantener: mantenida=%d", pieza.mantenida.Load())
	}

	// 3. Un rectángulo opaco encima (cabecera pegajosa o velo) tapa la pieza.
	tapa.Show()
	tapa.Resize(fyne.NewSize(300, 120))
	if MantenerDePrueba(w.Canvas(), centro, 50*time.Millisecond, fyne.Delta{}) {
		t.Fatal("un rectángulo opaco encima no tapó mantener")
	}
	tapa.Hide()

	// 4. Un botón hermano encima tapa la pieza.
	botonEncima.Show()
	botonEncima.Resize(fyne.NewSize(300, 120))
	if MantenerDePrueba(w.Canvas(), centro, 50*time.Millisecond, fyne.Delta{}) {
		t.Fatal("un botón encima no tapó mantener")
	}
	botonEncima.Hide()

	// 5. Un overlay abierto bloquea mantener.
	velo := canvas.NewRectangle(color.NRGBA{A: 120})
	w.Canvas().Overlays().Add(velo)
	if MantenerDePrueba(w.Canvas(), centro, 50*time.Millisecond, fyne.Delta{}) {
		t.Fatal("un overlay abierto no bloqueó mantener")
	}
	w.Canvas().Overlays().Remove(velo)

	// 6. En e.Path: un rectángulo interno del renderer NO anula pieza, un botón interno SÍ.
	piezaConBoton := nuevaPiezaMantener(true)
	piezaConBoton.botonInterno = NuevoBoton("⋯", func() {})
	w2 := test.NewTempWindow(t, conGestosMoviles(NuevoArmazon(piezaConBoton)))
	w2.SetPadded(false)
	w2.Resize(fyne.NewSize(300, 120))
	_ = test.WidgetRenderer(piezaConBoton)

	g := &gestosMoviles{canvas: w2.Canvas()}
	pos2 := fyne.CurrentApp().Driver().AbsolutePositionForObject(piezaConBoton)
	c2 := fyne.NewPos(pos2.X+20, pos2.Y+20)
	// e.Path termina en el fondo interno del propio widget -> sigue siendo piezaConBoton.
	comprobarFiltro(t, g, eventoGesto(mobile.FilterBegin, c2.X, c2.Y, piezaConBoton, piezaConBoton.rectInterno), mobile.FilterDefer)
	if g.mantener != piezaConBoton {
		t.Fatal("un canvas.Rectangle interno en e.Path anuló el objetivo de mantener")
	}
	g.cancelar()
	// e.Path termina en un botón interactivo hijo -> no debe disparar mantener sobre el padre.
	comprobarFiltro(t, g, eventoGesto(mobile.FilterBegin, c2.X, c2.Y, piezaConBoton, piezaConBoton.botonInterno), mobile.FilterPass)
	if g.mantener != nil {
		t.Fatal("un botón interactivo hijo en e.Path no bloqueó mantener del padre")
	}
}

// TestGestoMantenerEnListaVirtualYDesplazaLado comprueba que ConFilasGestos + ReservarEnLista
// alcanza filas recicladas de un widget.List bajo capas hermanas, y que DesplazaLado deja
// bajar hasta su contenido seleccionable (como la rejilla de Bases).
func TestGestoMantenerEnListaVirtualYDesplazaLado(t *testing.T) {
	t.Cleanup(MovilDePrueba(true))
	t.Cleanup(TactilDePrueba(true))
	conEsperaMantenerCorta(t, 30*time.Millisecond)

	var marcada int
	lista := widget.NewList(
		func() int { return 3 },
		func() fyne.CanvasObject { return nuevaPiezaMantener(true) },
		func(i widget.ListItemID, o fyne.CanvasObject) {
			p := o.(*piezaMantener)
			idx := i + 1
			p.alMantener = func(*fyne.PointEvent) { marcada = idx }
		},
	)
	reserva := ReservarEnLista(lista)
	cuerpo := ConFilasGestos(EnvolverLista(lista), reserva)
	w := test.NewTempWindow(t, conGestosMoviles(container.NewStack(
		NuevoArmazon(RefrescarAlTirar(cuerpo, &RefrescoLista{Arriba: func() bool { return true }, Actualizar: func() {}})),
		container.New(CapaFlotante{}, NuevoBotonFlotante("Nuevo", func() {})),
		NuevaPilaAvisos(),
	)))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 600))
	_ = w.Canvas().Capture()

	filas := reserva.Filas(w.Canvas())
	if len(filas) == 0 {
		t.Fatal("ReservaEnLista no registró ninguna fila visible")
	}
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(filas[0])
	centro := fyne.NewPos(pos.X+40, pos.Y+20)
	if !MantenerDePrueba(w.Canvas(), centro, 50*time.Millisecond, fyne.Delta{}) || marcada == 0 {
		t.Fatalf("mantener sobre fila reciclada de widget.List falló: marcada=%d", marcada)
	}

	// Contenido dentro de DesplazaLado (patrón Bases).
	piezaLado := nuevaPiezaMantener(true)
	lado := NuevoDesplazaLado(piezaLado, 400, nil)
	w2 := test.NewTempWindow(t, conGestosMoviles(NuevoArmazon(lado)))
	w2.SetPadded(false)
	w2.Resize(fyne.NewSize(300, 120))
	posLado := fyne.CurrentApp().Driver().AbsolutePositionForObject(piezaLado)
	if !MantenerDePrueba(w2.Canvas(), fyne.NewPos(posLado.X+30, posLado.Y+20), 50*time.Millisecond, fyne.Delta{}) || piezaLado.mantenida.Load() != 1 {
		t.Fatalf("mantener dentro de DesplazaLado falló: mantenida=%d", piezaLado.mantenida.Load())
	}
}

type lienzoConMargen struct {
	fyne.Canvas
	margen fyne.Position
	tam    fyne.Size
}

func (l lienzoConMargen) InteractiveArea() (fyne.Position, fyne.Size) { return l.margen, l.tam }

// TestGestoMantenerConAreaInteractivaDesplazada: en teléfonos con barra de estado o notch
// (`InteractiveArea().Pos.Y > 0`), las coordenadas del filtro van en lienzo completo mientras
// `AbsolutePositionForObject` descuenta el margen; mantener debe alinear ambos espacios.
func TestGestoMantenerConAreaInteractivaDesplazada(t *testing.T) {
	t.Cleanup(MovilDePrueba(true))
	t.Cleanup(TactilDePrueba(true))
	conEsperaMantenerCorta(t, 30*time.Millisecond)

	pieza := nuevaPiezaMantener(true)
	w := test.NewTempWindow(t, conGestosMoviles(NuevoArmazon(pieza)))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(300, 120))

	margen := fyne.NewPos(0, 44)
	lc := lienzoConMargen{Canvas: w.Canvas(), margen: margen, tam: fyne.NewSize(300, 120)}
	posObj := fyne.CurrentApp().Driver().AbsolutePositionForObject(pieza)
	// El toque llega en coordenadas brutas del lienzo (desplazadas +44 en Y).
	toqueBruto := fyne.NewPos(posObj.X+25, posObj.Y+15).Add(margen)
	if !MantenerDePrueba(lc, toqueBruto, 50*time.Millisecond, fyne.Delta{}) || pieza.mantenida.Load() != 1 {
		t.Fatalf("mantener con InteractiveArea desplazado falló: mantenida=%d", pieza.mantenida.Load())
	}
	if pieza.ultimaPos.X != 25 || pieza.ultimaPos.Y != 15 {
		t.Fatalf("posición local entregada=%v; quiero (25, 15)", pieza.ultimaPos)
	}
}
