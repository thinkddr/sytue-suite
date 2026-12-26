// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # La carga con la forma de la vista (`GridSkeleton` de CalendarApp.tsx)
//
// Hasta el 2026-12-05 la semana, el día y la agenda cargaban con la rejilla del MES: seis
// semanas de círculos que, al llegar los eventos, se volvían columnas de horas o una
// lista, y todo saltaba de sitio. Ahora cada vista carga con su forma, la misma que la
// web: la semana y el día, el eje de horas y sus columnas (cinco sin fines de semana) con
// dos bloques escalonados; la agenda, el buscador y la lista por días. Todos los bloques
// de una carga son de UN `ui.BloquesEsqueleto`: laten a una y se anuncian una vez.

// esqueletoVista es la carga de la vista activa.
func (p *Pantalla) esqueletoVista() fyne.CanvasObject {
	switch p.Vista {
	case VistaSemana, VistaDias, VistaDia:
		return p.esqueletoHorario()
	case VistaAgenda:
		return p.esqueletoAgenda()
	case VistaMes:
	}
	return p.esqueleto()
}

// Las medidas de los bloques de `GridSkeleton`.
const (
	// AnchoDiaCargaHoraria × AltoDiaCargaHoraria es el nombre de cada columna:
	// `<Skeleton width="3rem" height="0.875rem" />` dentro de `px-3 py-2.5`.
	AnchoDiaCargaHoraria float32 = 3 * tema.Rem
	AltoDiaCargaHoraria  float32 = 0.875 * tema.Rem
	// AnchoHoraCarga × AltoHoraCarga es cada hora del eje: `<Skeleton width="2rem"
	// height="0.625rem" />`, centrada en su raya y a `right-1.5`.
	AnchoHoraCarga float32 = 2 * tema.Rem
	AltoHoraCarga  float32 = 0.625 * tema.Rem
	// HorasCarga son las del eje que se pintan.
	HorasCarga = 12
	// AltoBloqueCarga es cada evento de carga: `<Skeleton height="1.75rem" />`, el
	// segundo al 80 %.
	AltoBloqueCarga float32 = 1.75 * tema.Rem
)

// DesfaseCargaHoraria son las horas desde arriba del primer bloque de cada columna
// (`DESFASE_CARGA` de la web): escalonados, como una semana de verdad.
var DesfaseCargaHoraria = []int{1, 3, 2, 4, 1, 3, 2}

// esqueletoHorario es la carga de la semana y del día.
func (p *Pantalla) esqueletoHorario() fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	b := conLatido(p, ui.NuevosBloquesEsqueleto().ConRotulo(p.t("loading.calendar", nil)))
	c := &cargaHoraria{eje: disposicionHoraria{zona: p.zonaExtra()}.eje(), fondo: canvas.NewRectangle(tema.Color("surface", v))}
	objs := []fyne.CanvasObject{c.fondo}
	cols := len(p.diasHorarios())
	for range cols {
		c.dias = append(c.dias, b.Bloque(AnchoDiaCargaHoraria, AltoDiaCargaHoraria))
		c.bloques = append(c.bloques, [2]*canvas.Rectangle{b.Bloque(0, AltoBloqueCarga), b.Bloque(0, AltoBloqueCarga)})
	}
	for range HorasCarga {
		c.horas = append(c.horas, b.Bloque(AnchoHoraCarga, AltoHoraCarga))
	}
	for _, d := range c.dias {
		objs = append(objs, d)
	}
	for _, par := range c.bloques {
		objs = append(objs, par[0], par[1])
	}
	for _, h := range c.horas {
		objs = append(objs, h)
	}
	linea := func() *canvas.Rectangle {
		r := canvas.NewRectangle(tema.Color("border", v))
		objs = append(objs, r)
		return r
	}
	c.filete = linea()
	for range max(cols-1, 0) {
		c.verticales = append(c.verticales, linea())
	}
	return b.Con(container.New(c, objs...))
}

// AltoCabeceraCarga es la fila de días de la carga: `py-2.5` sobre el bloque del nombre,
// más el `border-b`.
var AltoCabeceraCarga = 2*espacio2p5 + AltoDiaCargaHoraria + tema.Borde

// cargaHoraria coloca la carga de la semana y del día como la web: el hueco del eje
// (`w-14`), las columnas repartidas como las de la rejilla, la fila de días y, debajo, las
// horas del eje y los dos bloques de cada columna.
type cargaHoraria struct {
	eje           float32 // el de las horas, o los dos con la segunda zona
	fondo, filete *canvas.Rectangle
	dias, horas   []*canvas.Rectangle
	bloques       [][2]*canvas.Rectangle
	verticales    []*canvas.Rectangle
}

var _ fyne.Layout = (*cargaHoraria)(nil)

func (c *cargaHoraria) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, AltoCabeceraCarga+HoraPx)
}

func (c *cargaHoraria) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	ui.FondoHastaElPie(c.fondo, c.fondo, t)
	util := max(t.Width-c.eje, 0)
	rejilla := ui.Rejilla{Fijas: max(len(c.dias), 1)}
	ancho := rejilla.AnchoColumna(util)
	for i, d := range c.dias {
		d.Move(fyne.NewPos(c.eje+rejilla.X(util, i)+tema.Espacio(3), espacio2p5))
		d.Resize(fyne.NewSize(min(AnchoDiaCargaHoraria, max(ancho-2*tema.Espacio(3), 0)), AltoDiaCargaHoraria))
	}
	c.filete.Move(fyne.NewPos(0, AltoCabeceraCarga-tema.Borde))
	c.filete.Resize(fyne.NewSize(t.Width, tema.Borde))
	arriba := AltoCabeceraCarga
	for i, r := range c.verticales {
		r.Move(fyne.NewPos(c.eje+rejilla.X(util, i+1), 0))
		r.Resize(fyne.NewSize(tema.Borde, t.Height))
	}
	for h, r := range c.horas {
		y := arriba + float32(h+1)*HoraPx - AltoHoraCarga/2
		r.Move(fyne.NewPos(c.eje-espacio1p5-AnchoHoraCarga, y))
		r.Resize(fyne.NewSize(AnchoHoraCarga, AltoHoraCarga))
		r.Hidden = y+AltoHoraCarga > t.Height
	}
	for i, par := range c.bloques {
		// `px-2` y el `border-l` de las que no son la primera; `gap-1.5` entre los dos.
		x := c.eje + rejilla.X(util, i) + espacio2
		if i > 0 {
			x += tema.Borde
		}
		w := max(ancho-2*espacio2-tema.Borde, 0)
		y := arriba + float32(DesfaseCargaHoraria[i%len(DesfaseCargaHoraria)])*HoraPx + espacio2
		par[0].Move(fyne.NewPos(x, y))
		par[0].Resize(fyne.NewSize(w, AltoBloqueCarga))
		par[1].Move(fyne.NewPos(x, y+AltoBloqueCarga+espacio1p5))
		par[1].Resize(fyne.NewSize(float32(int(w*0.8+0.5)), AltoBloqueCarga))
	}
}

// Las medidas de la carga de la agenda.
const (
	// AltoBuscadorCarga es el bloque del buscador: `<Skeleton height="2.25rem" />` (el
	// `h-9` del campo) dentro de `p-2`.
	AltoBuscadorCarga float32 = 2.25 * tema.Rem
	// La columna del día: el nombre (`1.75rem × 0.625rem`) y, debajo con `gap-1`, el
	// número (`1.5rem × 1.25rem`).
	AnchoSemanaCarga  float32 = 1.75 * tema.Rem
	AltoSemanaCarga   float32 = 0.625 * tema.Rem
	AnchoNumeroCarga  float32 = 1.5 * tema.Rem
	AltoNumeroCarga   float32 = 1.25 * tema.Rem
	AnchoHoraAgCarga  float32 = 2.75 * tema.Rem
	AltoHoraAgCarga   float32 = 0.75 * tema.Rem
	AltoTituloAgCarga float32 = 0.875 * tema.Rem
)

// FilasAgendaCarga son los eventos de cada día de la carga y AnchosAgendaCarga, el ancho
// de cada título (`FILAS_AGENDA_CARGA` y `ANCHOS_AGENDA_CARGA` de la web).
var (
	FilasAgendaCarga  = []int{3, 2, 2, 1}
	AnchosAgendaCarga = []float32{0.45, 0.6, 0.35, 0.5}
)

// filaAgendaCarga es una fila de la carga de la agenda: el punto, la hora y el título.
type filaAgendaCarga struct {
	punto, hora, titulo *canvas.Rectangle
	ancho               float32
}

// diaAgendaCarga es un día de la carga de la agenda.
type diaAgendaCarga struct {
	semana, numero *canvas.Rectangle
	filas          []filaAgendaCarga
}

// esqueletoAgenda es la carga de la agenda.
func (p *Pantalla) esqueletoAgenda() fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	b := conLatido(p, ui.NuevosBloquesEsqueleto().ConRotulo(p.t("loading.calendar", nil)))
	c := &cargaAgenda{fondo: canvas.NewRectangle(tema.Color("surface", v))}
	objs := []fyne.CanvasObject{c.fondo}
	c.buscador = b.Bloque(0, AltoBuscadorCarga)
	objs = append(objs, c.buscador)
	linea := func() *canvas.Rectangle {
		r := canvas.NewRectangle(tema.Color("border", v))
		objs = append(objs, r)
		return r
	}
	c.filete = linea()
	for g, n := range FilasAgendaCarga {
		d := diaAgendaCarga{semana: b.Bloque(AnchoSemanaCarga, AltoSemanaCarga), numero: b.Bloque(AnchoNumeroCarga, AltoNumeroCarga)}
		objs = append(objs, d.semana, d.numero)
		for i := range n {
			f := filaAgendaCarga{
				punto: b.Bloque(LadoPunto, LadoPunto), hora: b.Bloque(AnchoHoraAgCarga, AltoHoraAgCarga),
				titulo: b.Bloque(0, AltoTituloAgCarga), ancho: AnchosAgendaCarga[(g+i)%len(AnchosAgendaCarga)],
			}
			f.punto.CornerRadius = LadoPunto / 2 // `circle`
			objs = append(objs, f.punto, f.hora, f.titulo)
			d.filas = append(d.filas, f)
		}
		c.dias = append(c.dias, d)
		if g < len(FilasAgendaCarga)-1 {
			c.separadores = append(c.separadores, linea())
		}
	}
	return b.Con(container.New(c, objs...))
}

// AltoFilaAgendaCarga es una fila de la carga: `py-2` sobre el título, el más alto.
var AltoFilaAgendaCarga = 2*espacio2 + AltoTituloAgCarga

// cargaAgenda coloca la carga de la agenda como la web: el buscador con su `border-b` y
// los días con `px-3 py-2.5 gap-3`, separados por `divide-y`.
type cargaAgenda struct {
	fondo, buscador, filete *canvas.Rectangle
	dias                    []diaAgendaCarga
	separadores             []*canvas.Rectangle
}

var _ fyne.Layout = (*cargaAgenda)(nil)

func (c *cargaAgenda) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, AltoBuscadorCarga+2*espacio2+tema.Borde)
}

// altoDia es lo que mide un día de la carga con `n` filas: lo más alto entre su columna y
// sus filas, con su `py-2.5`.
func altoDia(n int) float32 {
	columna := espacio0p5 + AltoSemanaCarga + tema.Espacio(1) + AltoNumeroCarga
	filas := float32(n)*AltoFilaAgendaCarga + float32(max(n-1, 0))*tema.Espacio(1)
	return 2*espacio2p5 + max(columna, filas)
}

func (c *cargaAgenda) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	ui.FondoHastaElPie(c.fondo, c.fondo, t)
	c.buscador.Move(fyne.NewPos(espacio2, espacio2))
	c.buscador.Resize(fyne.NewSize(max(t.Width-2*espacio2, 0), AltoBuscadorCarga))
	y := AltoBuscadorCarga + 2*espacio2
	c.filete.Move(fyne.NewPos(0, y))
	c.filete.Resize(fyne.NewSize(t.Width, tema.Borde))
	y += tema.Borde
	espacio3 := tema.Espacio(3)
	for g, d := range c.dias {
		centro := espacio3 + AnchoEje/2 // la columna del día es `w-14`, centrada
		d.semana.Move(fyne.NewPos(centro-AnchoSemanaCarga/2, y+espacio2p5+espacio0p5))
		d.semana.Resize(fyne.NewSize(AnchoSemanaCarga, AltoSemanaCarga))
		d.numero.Move(fyne.NewPos(centro-AnchoNumeroCarga/2, y+espacio2p5+espacio0p5+AltoSemanaCarga+tema.Espacio(1)))
		d.numero.Resize(fyne.NewSize(AnchoNumeroCarga, AltoNumeroCarga))
		x0 := espacio3 + AnchoEje + espacio3
		resto := max(t.Width-x0-espacio3, 0)
		fy := y + espacio2p5
		for _, f := range d.filas {
			x := x0 + espacio2
			medio := fy + AltoFilaAgendaCarga/2
			f.punto.Move(fyne.NewPos(x, medio-LadoPunto/2))
			f.punto.Resize(fyne.NewSize(LadoPunto, LadoPunto))
			x += LadoPunto + espacio2p5
			f.hora.Move(fyne.NewPos(x, medio-AltoHoraAgCarga/2))
			f.hora.Resize(fyne.NewSize(AnchoHoraAgCarga, AltoHoraAgCarga))
			x += AnchoHoraAgCarga + espacio2p5
			// El ancho del título es del renglón entero (`width="45%"` de un hijo flex
			// del renglón con `px-2`).
			f.titulo.Move(fyne.NewPos(x, medio-AltoTituloAgCarga/2))
			f.titulo.Resize(fyne.NewSize(min(float32(int((resto-2*espacio2)*f.ancho+0.5)), max(x0+resto-espacio2-x, 0)), AltoTituloAgCarga))
			fy += AltoFilaAgendaCarga + tema.Espacio(1)
		}
		y += altoDia(len(d.filas))
		if g < len(c.separadores) {
			c.separadores[g].Move(fyne.NewPos(0, y))
			c.separadores[g].Resize(fyne.NewSize(t.Width, tema.Borde))
			y += tema.Borde
		}
	}
}
