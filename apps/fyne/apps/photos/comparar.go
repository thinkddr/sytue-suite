// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"math"
	"sync/atomic"
	"time"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/math/f64"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Comparar dos fotos
//
// La pareja en la web es Comparar.tsx. El zoom y el desplazamiento son los mismos en las
// dos: lo que se compara es la misma cara o la misma esquina, y moverlas por separado
// obligaba a buscarla dos veces.
//
// Con más de dos (un grupo de repetidas) es una eliminatoria: la que se queda se mide con
// la siguiente, y solo al final se tira algo.

// Lo que amplía cada pulsación y lo que mueve cada flecha, en fracciones del hueco.
const (
	pasoZoom   = 1.5
	pasoFlecha = 0.1
)

// topeComparar es cuántas se pueden comparar de una vez: con más, la eliminatoria se hace
// eterna.
const topeComparar = 10

type comparacion struct {
	a *App
	d *ui.Dialogo
	// fotos son todas; duelo, quién está en cada lado; y siguiente, la que falta.
	fotos     []api.Photo
	duelo     [2]api.Photo
	siguiente int
	encuadre  Encuadre
	lados     [2]*ladoComparado
	// imagenes son las del duelo, ya decodificadas.
	imagenes map[string]image.Image
	cuerpo   *fyne.Container
	// progreso es por cuál va, con más de dos.
	progreso   *ui.Rotulo
	alQuedarse func(elegida api.Photo, sobran []api.Photo)
}

// comparar abre las dos primeras lado a lado. `alQuedarse` recibe la elegida y las que
// sobran, que van a la papelera.
func (a *App) comparar(fotos []api.Photo, alQuedarse func(elegida api.Photo, sobran []api.Photo)) *comparacion {
	if len(fotos) < 2 {
		return nil
	}
	c := &comparacion{
		a: a, fotos: fotos, duelo: [2]api.Photo{fotos[0], fotos[1]}, siguiente: 2, encuadre: encajada,
		imagenes: map[string]image.Image{}, cuerpo: container.New(ui.Margen{}), alQuedarse: alQuedarse,
	}
	clave := "common.cancel"
	if len(fotos) == 2 {
		clave = "compare.keepBoth"
	}
	c.d = ui.NuevoDialogo(a.v.Traduce("compare.title"), c.cuerpo)
	salir := ui.NuevoBoton(a.v.Traduce(clave), func() { c.d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD)
	pie := container.New(ui.PieAcciones{}, salir)
	if len(fotos) > 2 {
		c.progreso = ui.NuevoRotulo("", tema.TextoSM, ui.Normal, "text-muted")
		pie = container.New(ui.PieAcciones{Izquierda: 1}, c.progreso, salir)
	}
	c.d.Con(ui.DialogoXL, pie)
	c.d.RotuloCerrar = a.v.Traduce("ui.close")
	c.pintar()
	c.d.Foco = c.lados[0]
	if a.w != nil {
		c.d.Mostrar(a.w.Canvas())
	}
	c.traer()
	return c
}

// compararSeleccion compara las marcadas del servidor, de dos a diez. Las que no se eligen
// van a la papelera de Fotos, de donde se recuperan desde el aviso.
func (a *App) compararSeleccion() {
	fotos := a.seleccionadas()
	if len(fotos) < 2 || len(fotos) > topeComparar {
		return
	}
	a.comparar(fotos, func(_ api.Photo, sobran []api.Photo) { a.tirarDelServidor(idsDe(sobran), nil) })
}

// quedarse elige una. Si queda otra por comparar, la elegida no cambia de lado: solo entra
// la nueva donde estaba la que se va.
func (c *comparacion) quedarse(elegida api.Photo) {
	if c.siguiente >= len(c.fotos) {
		c.d.Cerrar()
		c.alQuedarse(elegida, quitarFoto(c.fotos, elegida.ID))
		return
	}
	for i, f := range &c.duelo {
		if f.ID != elegida.ID {
			delete(c.imagenes, f.ID)
			c.duelo[i] = c.fotos[c.siguiente]
		}
	}
	c.siguiente++
	c.encuadre = encajada
	c.pintar()
	c.traer()
}

// encuadrar cambia lo que se ve, en las dos a la vez.
func (c *comparacion) encuadrar(e Encuadre) {
	c.encuadre = e
	for _, l := range c.lados {
		l.Refresh()
	}
}

// traer pide la variante grande de las del duelo que falten.
func (c *comparacion) traer() {
	for _, f := range &c.duelo {
		if c.imagenes[f.ID] != nil || c.a.cli == nil {
			continue
		}
		fuente, huella := c.a.fuenteDe(f), c.a.Huella(f.ID)
		c.a.enSesion(func(vida context.Context) {
			x, fin := context.WithTimeout(vida, 2*time.Minute)
			defer fin()
			var img image.Image
			datos, err := fuente.reducida(x, f, huella, reducidas[len(reducidas)-1])
			if err == nil {
				img, _, err = image.Decode(bytes.NewReader(datos))
			}
			fyne.Do(func() {
				if vida.Err() != nil {
					return
				}
				for i, d := range &c.duelo {
					if d.ID == f.ID {
						c.imagenes[f.ID] = img
						c.lados[i].fallo = err != nil
						c.lados[i].Refresh()
					}
				}
			})
		})
	}
}

func (c *comparacion) pintar() {
	v := c.a.v
	if c.progreso != nil {
		c.progreso.Texto = v.T.T("compare.progress", i18n.Vars{"index": c.siguiente - 1, "total": len(c.fotos) - 1})
		c.progreso.Refresh()
	}
	alto := altoComparado(c.a)
	columnas := make([]fyne.CanvasObject, 2)
	for i, f := range &c.duelo {
		l := nuevoLadoComparado(c, i)
		l.alto = alto
		c.lados[i] = l
		quedarse := ui.NuevoBoton(v.Traduce("dup.keep"), func() { c.quedarse(f) }).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Tic, 0)
		nombre := ui.NuevoParrafo(f.Name, tema.TextoXS, ui.Medio, "text", v.Variante).Recortado(1)
		columnas[i] = ui.PilaBloques(
			ui.Bloque{Obj: l, Margen: tema.Espacio(2)},
			ui.Bloque{Obj: nombre},
			ui.Bloque{Obj: ui.NuevoParrafo(datosDeFoto(v, f), tema.TextoXS, ui.Normal, "text-muted", v.Variante), Margen: tema.Espacio(2)},
			ui.Bloque{Obj: quedarse},
		)
	}
	mando := func(ic iconos.Icono, clave string, al func()) *ui.BotonIcono {
		b := ui.NuevoBotonIcono(ic, v.Traduce(clave), al)
		b.Lado, b.TamIcono = ui.LadoIconoLG, IconoMando
		return b
	}
	porFila := 2 // `grid gap-3 md:grid-cols-2`
	if movil(v.Ventana) {
		porFila = 1
	}
	mandos := container.New(ui.FilaAuto{Hueco: tema.Espacio(1)},
		mando(iconos.Menos, "compare.zoomOut", func() { c.encuadrar(c.encuadre.ampliar(1/pasoZoom, 0, 0)) }),
		mando(iconos.Mas, "compare.zoomIn", func() { c.encuadrar(c.encuadre.ampliar(pasoZoom, 0, 0)) }),
		mando(iconos.AjustarPagina, "viewer.zoomOut", func() { c.encuadrar(encajada) }))
	c.cuerpo.Objects = []fyne.CanvasObject{ui.PilaBloques(
		ui.Bloque{Obj: mandos, Margen: tema.Espacio(2)},
		ui.Bloque{Obj: container.New(ui.Rejilla{Fijas: porFila, Hueco: tema.Espacio(3)}, columnas...), Margen: tema.Espacio(3)},
		ui.Bloque{Obj: ui.NuevoParrafo(v.Traduce("compare.keepHint"), tema.TextoXS, ui.Normal, "text-muted", v.Variante)},
	)}
	c.cuerpo.Refresh()
	c.d.Desplazador().Refresh()
	c.d.Recolocar()
}

func datosDeFoto(v Vista, f api.Photo) string {
	l := v.T.Locale()
	return fmt.Sprintf("%d × %d · %s · %s", f.Width, f.Height,
		i18n.FormatBytes(l, float64(f.SizeBytes)), i18n.FormatDateTime(l, f.TakenAt.Local()))
}

// altoComparado es el `h-[24dvh] md:h-[max(12rem,calc(90dvh-22rem))]` de cada foto: lo que
// deja a la vista, sin desplazarse, los dos «Quedarme con esta».
func altoComparado(a *App) float32 {
	alto := float32(720)
	if a.w != nil {
		alto = a.w.Canvas().Size().Height
	}
	if movil(a.v.Ventana) {
		return alto * 0.24
	}
	return max(12*tema.Rem, alto*ui.FraccionAltoDialogo-22*tema.Rem)
}

// ladoComparado es una de las dos fotos. La rueda amplía en el puntero, arrastrar la mueve
// y, con el foco, `+`, `-`, `0` y las flechas hacen lo mismo.
type ladoComparado struct {
	widget.BaseWidget
	c        *comparacion
	foto     api.Photo
	alto     float32
	fallo    bool
	enfocado bool
}

var (
	_ fyne.Widget        = (*ladoComparado)(nil)
	_ fyne.Accessible    = (*ladoComparado)(nil)
	_ fyne.Focusable     = (*ladoComparado)(nil)
	_ fyne.Draggable     = (*ladoComparado)(nil)
	_ fyne.Scrollable    = (*ladoComparado)(nil)
	_ desktop.Cursorable = (*ladoComparado)(nil)
)

func nuevoLadoComparado(c *comparacion, i int) *ladoComparado {
	l := &ladoComparado{c: c, foto: c.duelo[i]}
	l.ExtendBaseWidget(l)
	return l
}

func (l *ladoComparado) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }
func (l *ladoComparado) AccessibilityLabel() string             { return textoAlternativo(l.foto) }

func (l *ladoComparado) FocusGained()     { l.enfocado = true; l.Refresh() }
func (l *ladoComparado) FocusLost()       { l.enfocado = false; l.Refresh() }
func (l *ladoComparado) TypedRune(r rune) { l.c.tecla(string(r)) }
func (l *ladoComparado) TypedKey(k *fyne.KeyEvent) {
	if !ui.SubirEscape(l, k) {
		l.c.tecla(string(k.Name))
	}
}

// tecla son los atajos de la comparación.
func (c *comparacion) tecla(t string) {
	e := c.encuadre
	switch t {
	case "+":
		e = e.ampliar(pasoZoom, 0, 0)
	case "-":
		e = e.ampliar(1/pasoZoom, 0, 0)
	case "0":
		e = encajada
	case string(fyne.KeyLeft):
		e = e.mover(pasoFlecha, 0)
	case string(fyne.KeyRight):
		e = e.mover(-pasoFlecha, 0)
	case string(fyne.KeyUp):
		e = e.mover(0, pasoFlecha)
	case string(fyne.KeyDown):
		e = e.mover(0, -pasoFlecha)
	default:
		return
	}
	c.encuadrar(e)
}

// Cursor es `cursor-grab` cuando hay algo que mover.
func (l *ladoComparado) Cursor() desktop.Cursor {
	if l.c.encuadre.Z > 1 {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}

// Scrolled es la rueda: amplía dejando quieto lo que hay bajo el puntero.
func (l *ladoComparado) Scrolled(e *fyne.ScrollEvent) {
	t := l.Size()
	if t.Width <= 0 || t.Height <= 0 {
		return
	}
	// ponytail: Fyne da unos 10 por muesca y el navegador 100, con el signo contrario.
	k := math.Exp(float64(e.Scrolled.DY) / 40)
	l.c.encuadrar(l.c.encuadre.ampliar(k, float64(e.Position.X/t.Width)-0.5, float64(e.Position.Y/t.Height)-0.5))
}

// Dragged mueve las dos. Encajadas no hay nada que mover: el gesto es del diálogo, que se
// desplaza.
func (l *ladoComparado) Dragged(e *fyne.DragEvent) {
	t := l.Size()
	if l.c.encuadre.Z <= 1 || t.Width <= 0 || t.Height <= 0 {
		l.c.d.Desplazador().Scrolled(&fyne.ScrollEvent{PointEvent: e.PointEvent, Scrolled: e.Dragged})
		return
	}
	l.c.encuadrar(l.c.encuadre.mover(float64(e.Dragged.DX/t.Width), float64(e.Dragged.DY/t.Height)))
}

// DragEnd no tiene nada que cerrar.
func (l *ladoComparado) DragEnd() {}

func (l *ladoComparado) MinSize() fyne.Size {
	l.ExtendBaseWidget(l)
	return fyne.NewSize(0, l.alto)
}

func (l *ladoComparado) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &ladoRenderer{l: l, aro: ui.NuevoAro(tema.RadioMD, ui.ConHueco, v).Abierto()}
	r.fondo = ui.NuevaCaja(tema.Color("bg-subtle", v), color.NRGBA{}, tema.RadioMD)
	r.foto = canvas.NewRaster(r.generar)
	r.foto.ScaleMode = canvas.ImageScalePixels
	r.rueda = ui.NuevaRueda(ui.LadoRueda, "text-muted", v)
	r.rueda.Rotulo = l.c.a.v.Traduce("ui.loading")
	r.roto = iconos.Trazo(iconos.Imagen, iconos.TallaLG, "text-muted", v)
	// El aro va por dentro y encima (`sytue-focus-ring-inset`): por fuera lo recortaba el
	// desplazamiento del diálogo.
	r.objetos = append(append(r.fondo.Objetos(), r.foto, r.rueda, r.roto.Objeto()), r.aro.Objetos()...)
	r.Refresh()
	return r
}

type ladoRenderer struct {
	l        *ladoComparado
	fondo    *ui.Caja
	aro      *ui.Aro
	foto     *canvas.Raster
	rueda    *ui.Rueda
	roto     *iconos.Dibujo
	anchoCSS atomic.Uint32
	objetos  []fyne.CanvasObject
}

// generar pinta el trozo que se ve, en píxeles de dispositivo.
func (r *ladoRenderer) generar(w, h int) image.Image {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	src := r.l.c.imagenes[r.l.foto.ID]
	if src == nil || w <= 0 || h <= 0 {
		return dst
	}
	b, e := src.Bounds(), r.l.c.encuadre
	k := math.Min(float64(w)/float64(b.Dx()), float64(h)/float64(b.Dy())) * e.Z
	tx := (float64(w)-float64(b.Dx())*k)/2 + e.X*float64(w) - float64(b.Min.X)*k
	ty := (float64(h)-float64(b.Dy())*k)/2 + e.Y*float64(h) - float64(b.Min.Y)*k
	// Reduciendo mucho, el rápido salta filas y un pelo o una letra parpadean.
	remuestreo := xdraw.ApproxBiLinear
	if k < 0.6 {
		remuestreo = xdraw.BiLinear
	}
	remuestreo.Transform(dst, f64.Aff3{k, 0, tx, 0, k, ty}, src, b, xdraw.Src, nil)
	if css := math.Float32frombits(r.anchoCSS.Load()); css > 0 {
		redondear(dst, tema.RadioMD*float32(w)/css)
	}
	return dst
}

func (r *ladoRenderer) MinSize() fyne.Size           { return fyne.NewSize(0, r.l.alto) }
func (r *ladoRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *ladoRenderer) Destroy()                     { r.rueda.Hide() }

func (r *ladoRenderer) Layout(t fyne.Size) {
	m := r.aro.Margen()
	r.aro.ColocarEn(fyne.NewPos(m, m), t.SubtractWidthHeight(2*m, 2*m))
	ui.MoverCaja(r.fondo, fyne.NewPos(0, 0), t)
	r.anchoCSS.Store(math.Float32bits(t.Width))
	r.foto.Resize(t)
	rueda := r.rueda.MinSize()
	r.rueda.Resize(rueda)
	r.rueda.Move(fyne.NewPos((t.Width-rueda.Width)/2, (t.Height-rueda.Height)/2))
	r.roto.Colocar((t.Width-iconos.TallaLG)/2, (t.Height-iconos.TallaLG)/2, iconos.TallaLG)
}

func (r *ladoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.Pintar(tema.Color("bg-subtle", v), color.NRGBA{})
	r.aro.Pintar(v)
	r.aro.Ver(r.l.enfocado)
	r.roto.Ver(r.l.fallo)
	if r.l.fallo || r.l.c.imagenes[r.l.foto.ID] != nil {
		r.rueda.Hide()
	} else {
		r.rueda.Show()
	}
	r.foto.Refresh()
}
