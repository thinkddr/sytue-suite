// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Una lista vista por meses (`CalendarioRegistros.tsx`)
//
// Para mirar, no para mover: se abre el registro y se cambia en su ficha. Se leen todas las
// páginas de lo que acota la lista —un mes al que le faltan ausencias engaña— y, si no caben,
// se dice.

// PorDia es cuántos caben en la casilla de un día antes de «N más».
const PorDia = 3

// CalendarioLista es el estado del calendario del modelo abierto.
type CalendarioLista struct {
	clave string
	// Mes es «2026-11».
	Mes string
	// datos es lo leído; nil, todavía no ha llegado.
	datos *Todas
	Fallo string

	AlMes func(mes string)
	AlDia func(dia string)
	Hoy   string
}

// rotuloEnDia es el nombre y, si es una hora de ese mismo día, a cuál.
func (l *Lista) rotuloEnDia(r Registro, dia string) string {
	inicio, _ := r.Data["fecha_inicio"].(string)
	if !strings.Contains(inicio, "T") || diaDe(inicio, time.Local) != dia {
		return NombreDe(r)
	}
	t, err := time.Parse(time.RFC3339, inicio)
	if err != nil {
		return NombreDe(r)
	}
	return i18n.FormatTime(l.loc, t.In(time.Local)) + " " + NombreDe(r)
}

// ficha es un registro en su día: se pulsa y abre su ficha.
func (l *Lista) fichaDeDia(v tema.Variante, r Registro, dia string, ancho float32, antes func()) fyne.CanvasObject {
	rotulo := l.rotuloEnDia(r, dia)
	px := 1.5 * tema.Espacio(1)
	fondo := canvas.NewRectangle(tema.Color("selected", v))
	fondo.CornerRadius = RadioOpcionVista
	texto := ui.NuevoParrafo(rotulo, tema.TextoXS, ui.Normal, "text", v).A(max(ancho-2*px, 0)).Recortado(1)
	// Con el dedo, los 44 px son de la ficha entera y no un hueco debajo.
	alto := ui.SueloTactil(tema.TextoXS.Linea + tema.Espacio(1))
	py := (alto - tema.TextoXS.Linea) / 2
	f := ui.NuevaFilaPulsable(rotulo, container.New(encimaDe{}, fondo,
		container.New(ui.Margen{Izq: px, Der: px, Arr: py, Abj: py}, texto)), func() {
		if antes != nil {
			antes()
		}
		if l.AlAbrir != nil {
			l.AlAbrir(r)
		}
	})
	f.SinRelleno = true
	f.AltoMinimo = alto
	return f
}

// Objeto pinta el mes de `l` a `ancho`, con el alto que ocupa.
func (c *CalendarioLista) Objeto(l *Lista, v tema.Variante, ancho float32) (fyne.CanvasObject, float32) {
	primero, _ := diaUTC(c.Mes + "-01")
	mover := func(n int) func() { return func() { c.AlMes(SumarMeses(c.Mes, n)) } }
	anterior := ui.NuevoBotonIcono(iconos.ChevronIzquierda, l.t("calendar.previous"), mover(-1))
	siguiente := ui.NuevoBotonIcono(iconos.ChevronDerecha, l.t("calendar.next"), mover(1))
	titulo := ui.Texto(i18n.FormatMonthYear(l.loc, primero), tema.TextoSM, ui.SemiNegrita, tema.Color("text", v))
	hoy := ui.NuevoBoton(l.t("tasks.today"), func() { c.AlMes(c.Hoy[:7]) }).Con(ui.Fantasma, ui.TallaSM)
	hijos := []fyne.CanvasObject{flujo(ancho, anterior,
		ui.AlAncho(min(10*tema.Rem, ancho/2), container.NewCenter(titulo)), siguiente, hoy)}
	if c.Fallo != "" {
		hijos = append(hijos, avisoEn(c.Fallo, ui.AyudaPeligro, ancho))
	}
	if c.datos == nil {
		if c.Fallo == "" {
			b := ui.NuevosBloquesEsqueleto()
			hijos = append(hijos, b.Con(b.BloqueFraccion(1, 24*tema.Rem)))
		}
		o := columna(HuecoCabeceraFila, hijos...)
		return o, ui.AltoA(o, ancho)
	}
	dias := DiasDelMes(c.Mes)
	porDia, sinFecha := RepartirEnDias(c.datos.Registros, dias, time.Local)
	if !c.datos.Completo {
		hijos = append(hijos, avisoEn(l.t("data.partial", i18n.Vars{"n": len(c.datos.Registros)}), ui.AyudaAviso, ancho))
	}
	if sinFecha > 0 {
		hijos = append(hijos, notaEn(l.t("calendar.undated", i18n.Vars{"count": sinFecha}), v, ancho))
	}
	if l.esMovil() {
		hijos = append(hijos, c.agenda(l, v, ancho, dias, porDia))
	} else {
		hijos = append(hijos, c.rejilla(l, v, ancho, dias, porDia))
	}
	o := columna(HuecoCabeceraFila, hijos...)
	return o, ui.AltoA(o, ancho)
}

// agenda es la del teléfono: los días del mes que tienen algo, uno debajo de otro.
func (c *CalendarioLista) agenda(l *Lista, v tema.Variante, ancho float32, dias []string, porDia map[string][]Registro) fyne.CanvasObject {
	var secciones []fyne.CanvasObject
	for _, d := range dias {
		if !strings.HasPrefix(d, c.Mes) || len(porDia[d]) == 0 {
			continue
		}
		t, _ := diaUTC(d)
		filas := []fyne.CanvasObject{parrafoEn(i18n.FormatWeekdayDayMonth(l.loc, t), tema.TextoXS, ui.SemiNegrita, "text-muted", v, ancho)}
		for _, r := range porDia[d] {
			filas = append(filas, l.fichaDeDia(v, r, d, ancho, nil))
		}
		secciones = append(secciones, columna(tema.Espacio(1), filas...))
	}
	if len(secciones) == 0 {
		x := ui.NuevoVacio(l.t("calendar.empty"), "")
		x.Compacto = true
		return x
	}
	return columna(tema.Espacio(3), secciones...)
}

// rejilla es el mes en semanas de lunes a domingo, con PorDia en cada casilla.
func (c *CalendarioLista) rejilla(l *Lista, v tema.Variante, ancho float32, dias []string, porDia map[string][]Registro) fyne.CanvasObject {
	g := &rejillaMes{alto: tema.TextoXS.Linea + 3*tema.Espacio(1)}
	w := (ancho - 2*tema.Borde) / 7
	caja := ui.NuevaCaja(tema.Color("surface", v), tema.Color("border", v), radioTarjeta())
	objs := caja.Objetos()
	g.caja, g.previos = caja, len(objs)
	for _, d := range i18n.WeekdaysShort(l.loc) {
		t := ui.NuevoVersal(d, tema.TextoXS, ui.Medio, tema.Color("text-muted", v))
		objs = append(objs, container.New(ui.Margen{Izq: tema.Espacio(2), Arr: 1.5 * tema.Espacio(1)}, t.Objeto()))
	}
	apagado := tema.Color("bg-subtle", v)
	apagado.A /= 2
	for i, d := range dias {
		dentro := w - 2*tema.Espacio(1) - tema.Borde
		tinta, peso := "text", ui.Normal
		switch {
		case d == c.Hoy:
			tinta, peso = "primary-text", ui.Negrita
		case !strings.HasPrefix(d, c.Mes):
			tinta = "text-subtle"
		}
		numero, _ := strconv.Atoi(d[8:])
		partes := []fyne.CanvasObject{container.New(ui.Fila{}, ui.NuevoRotulo(strconv.Itoa(numero), tema.TextoXS, peso, tinta))}
		suyos := porDia[d]
		for _, r := range suyos[:min(len(suyos), PorDia)] {
			partes = append(partes, l.fichaDeDia(v, r, d, dentro, nil))
		}
		if len(suyos) > PorDia {
			mas := ui.NuevoEnlace(l.t("calendar.more", i18n.Vars{"n": len(suyos) - PorDia}), tema.TextoXS, ui.Normal, "text-muted", func() { c.AlDia(d) })
			mas.Subrayado = true
			partes = append(partes, container.New(ui.Fila{}, mas))
		}
		pila := columna(tema.Espacio(1), partes...)
		fondo := canvas.NewRectangle(sinColor)
		if !strings.HasPrefix(d, c.Mes) {
			fondo.FillColor = apagado
		}
		objs = append(objs, container.New(encimaDe{}, fondo,
			container.New(ui.Margen{Izq: tema.Espacio(1), Arr: tema.Espacio(1), Der: tema.Espacio(1), Abj: tema.Espacio(1)}, pila)))
		semana := i / 7
		if semana == len(g.altos) {
			g.altos = append(g.altos, 6*tema.Rem) // `min-h-24`
		}
		g.altos[semana] = max(g.altos[semana], ui.AltoA(pila, dentro)+2*tema.Espacio(1)+tema.Borde)
	}
	// Los filetes, encima de los fondos.
	for range len(g.altos) + 6 {
		objs = append(objs, canvas.NewRectangle(tema.Color("border-subtle", v)))
	}
	return container.New(g, objs...)
}

// rejillaMes coloca la caja, los siete rótulos, las casillas y los filetes.
type rejillaMes struct {
	caja    *ui.Caja
	previos int
	// alto es la cabecera; altos, cada semana.
	alto  float32
	altos []float32
}

func (g *rejillaMes) MinSize([]fyne.CanvasObject) fyne.Size {
	alto := g.alto + 2*tema.Borde
	for _, a := range g.altos {
		alto += a
	}
	return fyne.NewSize(0, alto)
}

func (g *rejillaMes) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	g.caja.Redimensionar(t)
	celdas := objs[g.previos:]
	w := (t.Width - 2*tema.Borde) / 7
	for i := range 7 {
		celdas[i].Move(fyne.NewPos(tema.Borde+float32(i)*w, tema.Borde))
		celdas[i].Resize(fyne.NewSize(w, g.alto))
	}
	filetes := celdas[7+7*len(g.altos):]
	y := tema.Borde + g.alto
	for s, a := range g.altos {
		for d := range 7 {
			o := celdas[7+7*s+d]
			o.Move(fyne.NewPos(tema.Borde+float32(d)*w, y))
			o.Resize(fyne.NewSize(w, a))
		}
		filetes[s].Move(fyne.NewPos(tema.Borde, y))
		filetes[s].Resize(fyne.NewSize(t.Width-2*tema.Borde, tema.Borde))
		y += a
	}
	for d := range 6 {
		f := filetes[len(g.altos)+d]
		f.Move(fyne.NewPos(tema.Borde+float32(d+1)*w-tema.Borde, tema.Borde+g.alto))
		f.Resize(fyne.NewSize(tema.Borde, max(t.Height-2*tema.Borde-g.alto, 0)))
	}
}

// --- Lo que habla con el servicio -------------------------------------------------

// pedirCalendario lee todas las páginas de lo que acota la lista. Cambiar de mes no vuelve a
// pedir nada: ya está todo.
func (p *Pantalla) pedirCalendario() {
	l := p.lista
	clave := l.clave()
	c := l.Calendario
	if c == nil || c.clave != clave {
		hoy := HoyISO(ahora())
		mes := hoy[:7]
		if c != nil && claveDeModelo(c.clave) == l.Modelo.Clave {
			mes = c.Mes // acotar la lista no cambia el mes que se está mirando
		}
		c = &CalendarioLista{clave: clave, Mes: mes, Hoy: hoy}
		c.AlMes = func(m string) { c.Mes = m; p.Repintar() }
		c.AlDia = func(d string) { p.verDia(c, d) }
		l.Calendario = c
	}
	if p.svc == nil {
		return
	}
	modelo, f := l.Modelo.Clave, l.filtro("")
	f.Orden, f.Asc = "fecha_inicio", false
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		datos, err := TraerTodas(ctx, p.svc, modelo, f)
		enHilo(func() {
			if l.Calendario != c || l.clave() != clave {
				return
			}
			if err != nil {
				c.Fallo = MensajeDeError(err, p.tr)
			} else {
				c.datos, c.Fallo = &datos, ""
			}
			p.Repintar()
		})
	})
}

// verDia enseña entero un día que no cabe en su casilla.
func (p *Pantalla) verDia(c *CalendarioLista, dia string) {
	if p.lienzo == nil || c.datos == nil {
		return
	}
	t, _ := diaUTC(dia)
	porDia, _ := RepartirEnDias(c.datos.Registros, []string{dia}, time.Local)
	d := p.nuevoDialogoVivo(i18n.FormatWeekdayDayMonth(p.lista.loc, t), ui.DialogoSM)
	d.Cuerpo = func(v tema.Variante, ancho float32) fyne.CanvasObject {
		filas := make([]fyne.CanvasObject, 0, len(porDia[dia]))
		for _, r := range porDia[dia] {
			filas = append(filas, p.lista.fichaDeDia(v, r, dia, ancho, d.Cerrar))
		}
		return columna(tema.Espacio(1), filas...)
	}
	d.abrir()
}
