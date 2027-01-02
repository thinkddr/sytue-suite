// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// La pareja en la web es TimeGrid.tsx con `telefono`, dentro de MesCompacto.tsx, y las
// cuentas de `timeLayout.ts`.
//
// EL DÍA DEL TELÉFONO: la hoja del mes plegada a la semana, con su tira de días y su asa, y
// debajo las HORAS del día elegido en vez de su lista. Antes era la rejilla de escritorio
// encogida: su cabecera de vista, su fila de un solo día y su «15 min», para un dedo que no
// arrastra eventos. La rejilla es la misma (vistahoraria.go) con `telefono`: sin esa
// cabecera, con lo que ocupa el día entero en la franja de arriba y el título en dos líneas
// si hay alto. El dedo desplaza en vertical, pasa de día en horizontal, abre un evento y,
// en un hueco, crea en esa media hora. Con ratón se sigue arrastrando.
//
// El botón del título cambia entre la lista del día (la semana) y sus horas.

const (
	// PasoToque es `PASO_TOQUE`: un toque en un hueco crea en la media hora TOCADA; con el
	// dedo no se afina a 15.
	PasoToque = 30
	// AltoDosLineas es `ALTO_DOS_LINEAS`: el alto de bloque desde el que, en el teléfono, el
	// título puede ocupar dos líneas sin echar fuera la hora y el lugar.
	AltoDosLineas float32 = 64
	// tallaConmutador es el glifo del botón del título (`size={18}`).
	tallaConmutador float32 = 18
)

// MinutoTocado es `minutoTocado`: la media hora que contiene el minuto (hacia abajo), sin
// salirse del día.
func MinutoTocado(minuto float64) int {
	m := int(math.Floor(minuto/PasoToque)) * PasoToque
	return max(0, min(MinutosDia-PasoToque, m))
}

// CubreElDia es `cubreElDia`: con hora, pero de medianoche a medianoche.
func CubreElDia(iv Intervalo) bool { return iv.Desde <= 0 && iv.Hasta >= MinutosDia }

// sinAhora es el `ahora` de EncuadreDia en un día que no es hoy (el `null` de la web).
const sinAhora = -1

// EncuadreDia es `encuadreDia`: qué minuto poner arriba al enseñar un día, o false para
// dejar el desplazamiento.
//
// Lo que importa de hoy es AHORA; de otro día, sus eventos. Si ya se ve (`visible`), no se
// mueve nada: pasar de día con el dedo no da saltos. Si no, va arriba con una hora de
// margen; sin eventos ni ahora, `reserva`. `visible` nil es la primera vez.
func EncuadreDia(bloques []Intervalo, ahora int, visible *Intervalo, reserva int) (int, bool) {
	if visible != nil && encuadrado(bloques, ahora, *visible) {
		return 0, false
	}
	foco := reserva
	if ahora >= 0 {
		foco = ahora
	} else if len(bloques) > 0 {
		// Lo que viene de la noche anterior empieza a las 00:00 y no dice cuándo arranca el
		// día, salvo que sea lo único que hay.
		foco = 0
		for _, b := range bloques {
			if b.Desde > 0 && (foco == 0 || b.Desde < foco) {
				foco = b.Desde
			}
		}
	}
	return max(0, foco-60), true
}

// encuadrado dice si lo que importa del día ya está a la vista.
func encuadrado(bloques []Intervalo, ahora int, visible Intervalo) bool {
	if ahora >= 0 {
		return ahora >= visible.Desde && ahora < visible.Hasta
	}
	for _, b := range bloques {
		if b.Desde < visible.Hasta && b.Hasta > visible.Desde {
			return true
		}
	}
	return len(bloques) == 0
}

// claveHoras es lo que decide las horas del día además de lo de `claveCompacta`: la
// jornada, la segunda zona y lo que se pinta por encima al mover o crear con ratón. Cero
// en las demás vistas, que no las llevan.
type claveHoras struct {
	hay                       bool
	inicioLaboral, finLaboral int
	zonaExtra                 string
	pendiente                 *Fantasma
	hueco                     *Hueco
}

func (p *Pantalla) claveHoras() claveHoras {
	if p.Vista != VistaDia {
		return claveHoras{}
	}
	aj := p.ajustes()
	return claveHoras{
		hay: true, inicioLaboral: aj.InicioLaboral, finLaboral: aj.FinLaboral, zonaExtra: aj.ZonaExtra,
		pendiente: p.pendiente, hueco: p.hueco,
	}
}

// horasDia es lo que va bajo la hoja en el día: el título, la franja y las horas, que
// desplazan por su cuenta. Cargando, la misma rejilla vacía: la geometría no depende de
// los datos.
func (p *Pantalla) horasDia(cargando bool) fyne.CanvasObject {
	eventos := p.Eventos
	if cargando {
		eventos = nil
	}
	d := p.disponer([]time.Time{inicioDelDia(p.Cursor, p.zona())}, eventos, true)
	cab := nuevaCabeceraHoraria(p, d)
	cuerpo := nuevoCuerpoHorario(p, d)
	p.animarHorario(VistaDia, true, cab, p.cuerpoHorario)
	canalon := CanalonBarra
	if ui.EsTactil() {
		canalon = 0
	}
	desplazar, vista := desplazable(ui.ConReservaFlotante(container.New(ui.Margen{Der: canalon}, cuerpo)))
	if c, es := cuerpo.(*cuerpoDeslizable); es {
		c.desplazar = desplazar
	}
	p.encuadrarDia(d, desplazar, cargando || p.Recargando)
	filete := canvas.NewRectangle(tema.Color("border", tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
	filete.SetMinSize(fyne.NewSize(0, tema.Borde))
	fijo := container.New(ui.Columna{}, p.tituloDia(), filete, container.New(ui.Margen{Der: canalon}, cab))
	return container.New(&arriba{Alto: fijo.MinSize().Height}, fijo, vista)
}

// encuadrarDia coloca el desplazamiento: el del pintado anterior y, UNA vez por día y con
// sus eventos ya delante, donde diga EncuadreDia. Mientras llegan los datos, solo la
// primera vez, para no arrancar a medianoche.
func (p *Pantalla) encuadrarDia(d disposicionHoraria, desplazar *container.Scroll, cargando bool) {
	antes, dia := p.horasDesplaz, d.dias[0]
	p.horasDesplaz = desplazar
	if antes != nil {
		desplazar.Offset = antes.Offset
	}
	if mismoDia(p.diaEncuadrado, dia) || (cargando && antes != nil) {
		return
	}
	var visible *Intervalo
	if antes != nil && !p.diaEncuadrado.IsZero() {
		desde := int(antes.Offset.Y / PxPorMinuto)
		visible = &Intervalo{desde, desde + int(antes.Size().Height/PxPorMinuto)}
	}
	ahora := sinAhora
	if p.esHoy(dia) {
		ahora = p.minutoActual()
	}
	bloques := make([]Intervalo, 0, len(d.bloques[0]))
	for _, b := range d.bloques[0] {
		bloques = append(bloques, b.Intervalo)
	}
	reserva := max(0, (p.ajustes().InicioLaboral-1)*60)
	if m, mover := EncuadreDia(bloques, ahora, visible, reserva); mover {
		desplazar.Offset = fyne.NewPos(0, max(0, float32(m)*PxPorMinuto-AireEncuadre))
	}
	if !cargando {
		p.diaEncuadrado = dia
	}
}

// olvidarDia hace que volver al día lo encuadre otra vez, como un montaje nuevo.
func (p *Pantalla) olvidarDia() { p.horasDesplaz, p.diaEncuadrado = nil, time.Time{} }

// ---- El título ----

// tituloDia es el renglón de debajo de la hoja (`px-4 pt-4 pb-2`): la fecha y, a su
// derecha, el botón que cambia entre la lista del día y sus horas. Es el mismo en las dos,
// así que al conmutar no se mueve.
func (p *Pantalla) tituloDia() fyne.CanvasObject {
	// En la zona de la pantalla, como la rejilla (el cursor puede venir en otra).
	dia := p.Cursor.In(p.zona())
	f := &filaTituloDia{entera: i18n.FormatFullDate(p.locale(), dia), sinAnio: i18n.FormatWeekdayDayMonth(p.locale(), dia)}
	r := ui.NuevoRotulo(f.entera, tema.TextoMD, ui.SemiNegrita, "text")
	r.Truncar = true
	p.conmutadorDia = nil
	if p.AlCambiarVista == nil {
		return container.New(f, r)
	}
	icono, rotulo, destino := iconos.Reloj, p.rotuloAbrirDia(dia), VistaDia
	if p.Vista == VistaDia {
		icono, rotulo, destino = iconos.Lista, p.t("view.week", nil), VistaSemana
	}
	b := ui.NuevoBotonIcono(icono, rotulo, func() { p.cambiarVista(destino) })
	b.TamIcono = tallaConmutador
	p.conmutadorDia = b
	return container.New(f, r, b)
}

// filaTituloDia coloca la fecha y el botón. El botón mide 44 con el dedo y no hace la fila
// más alta (`-my-3 -mr-2` en la web). La web parte la fecha en dos líneas si no cabe; aquí
// el alto no puede depender del ancho, así que pierde el año, que ya lo dice la barra.
type filaTituloDia struct{ entera, sinAnio string }

func (f *filaTituloDia) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(2*espacio4, espacio4+tema.TextoMD.Linea+espacio2)
}

func (f *filaTituloDia) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	der := t.Width - espacio4
	if len(objs) > 1 {
		m := objs[1].MinSize()
		x := der + espacio2 - m.Width
		objs[1].Move(fyne.NewPos(x, espacio4+(tema.TextoMD.Linea-m.Height)/2))
		objs[1].Resize(m)
		der = x - espacio2
	}
	cabe := max(der-espacio4, 0)
	if r, es := objs[0].(*ui.Rotulo); es {
		texto := f.entera
		if ui.Medir(texto, tema.TextoMD, ui.SemiNegrita).Width > cabe {
			texto = f.sinAnio
		}
		if r.Texto != texto {
			r.Texto = texto
			r.Refresh()
		}
	}
	objs[0].Move(fyne.NewPos(espacio4, espacio4))
	objs[0].Resize(fyne.NewSize(cabe, tema.TextoMD.Linea))
}

// ---- El dedo ----

// cuerpoDeslizable es el cuerpo del día del teléfono con el dedo: deslizar pasa de día y
// un toque en un hueco crea en su media hora. Lo que es vertical se le da al desplazable.
type cuerpoDeslizable struct {
	cuerpoHorario
	gesto     deslizador
	desplazar *container.Scroll
}

var (
	_ fyne.Tappable   = (*cuerpoDeslizable)(nil)
	_ fyne.Draggable  = (*cuerpoDeslizable)(nil)
	_ fyne.Accessible = (*cuerpoDeslizable)(nil)
)

// Tapped crea en la media hora tocada.
func (c *cuerpoDeslizable) Tapped(e *fyne.PointEvent) {
	if e.Position.X < c.d.eje() {
		return
	}
	dia, m := c.localizar(e.Position)
	c.crearDesde(dia, MinutoTocado(m), e.AbsolutePosition)
}

// Dragged sigue al dedo; el eje de las horas no desliza.
func (c *cuerpoDeslizable) Dragged(e *fyne.DragEvent) { c.gesto.seguir(e, c.d.eje(), c.desplazar) }

// DragEnd pasa de día si fue un deslizamiento.
func (c *cuerpoDeslizable) DragEnd() {
	if paso := c.gesto.soltar(c.Size().Width-c.d.eje(), c.desplazar); paso != 0 {
		c.p.navegar(paso)
	}
}

// AccessibilityLabel es la fecha, o lo que con los ojos se ve: que carga o que está vacío.
func (c *cuerpoDeslizable) AccessibilityLabel() string {
	switch {
	case c.p.Estado == ui.EstadoCargando:
		return c.p.t("grid.loading", nil)
	case len(c.d.bloques[0]) == 0 && len(c.d.franja) == 0:
		return c.p.t("day.noEvents", nil)
	}
	return i18n.FormatFullDate(c.p.locale(), c.d.dias[0])
}

// AccessibilityRole: es un grupo de eventos, no un control.
func (c *cuerpoDeslizable) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleContainer
}

// deslizador es el gesto de pasar página con el dedo sobre algo que además desplaza: el
// `touch-pan-y` de la web con `decidirDeslizamiento` al soltar. Lo llevan la hoja del mes
// (mesCompacto) y las horas del día.
type deslizador struct {
	dx, dy       float32
	desde        time.Time
	descartado   bool // empezó en el margen, o con el ratón
	haciaDesplaz bool // es vertical: va al desplazable
}

// seguir apunta un paso del arrastre. Lo que empieza en el `margen` de la izquierda, o con
// el ratón, no cuenta; lo que es más vertical que horizontal es desplazar.
func (g *deslizador) seguir(e *fyne.DragEvent, margen float32, desplazar *container.Scroll) {
	if g.desde.IsZero() {
		g.desde = time.Now()
		g.descartado = !conDedo() || e.Position.X-e.Dragged.DX < margen
		g.haciaDesplaz = g.descartado
	}
	g.dx += e.Dragged.DX
	g.dy += e.Dragged.DY
	if !g.haciaDesplaz && abs32(g.dy) > ui.DominioDeslizamiento*abs32(g.dx) {
		g.haciaDesplaz = true
	}
	if g.haciaDesplaz {
		if d, es := any(desplazar).(fyne.Draggable); es && desplazar != nil {
			d.Dragged(e)
		}
	}
}

// soltar termina el gesto y dice el paso: 1 lo siguiente, −1 lo anterior, 0 nada. `ancho`
// es el del área que se desliza.
func (g *deslizador) soltar(ancho float32, desplazar *container.Scroll) int {
	fin := *g
	*g = deslizador{}
	if fin.haciaDesplaz {
		if d, es := any(desplazar).(fyne.Draggable); es && desplazar != nil {
			d.DragEnd()
		}
	}
	if fin.descartado || fin.desde.IsZero() {
		return 0
	}
	return ui.DecidirDeslizamiento(fin.dx, fin.dy, max(ancho, 0), float64(time.Since(fin.desde).Milliseconds()))
}
