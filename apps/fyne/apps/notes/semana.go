// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
package notes

// Contrapartida de apps/frontend/apps/notes/src/components/DiasVista.tsx y de lo que
// NotebookDashboard.tsx añade al diario: los puntos de la barra de semana, soltar una
// nota sobre un día, las vistas Semana y Días, «Este día» y la agenda de Calendar. Va
// dentro de la pantalla del cuaderno; no es una pantalla aparte del inventario.

import (
	"cmp"
	"context"
	"html"
	"image/color"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Las vistas del diario, como `VISTAS_DIARIO` de la web.
const (
	VistaDia   = "day"
	VistaSem   = "week"
	VistaMes   = "month"
	VistaDias  = "days"
	tramoDias  = 14 // `TRAMO_DIAS`: días por petición en la vista Días
	topeRango  = 31 // lo que da el servicio con notas de una vez: un mes
	maxResumen = 140
)

var vistasDiario = []string{VistaDia, VistaSem, VistaMes, VistaDias}

// estadoDiario es lo que el diario trae del servicio además de las notas del día. Cada
// carga lleva su clave: se pide cuando cambia, y la respuesta que llega tarde (de otra
// clave) se tira.
type estadoDiario struct {
	vista string
	// version sube con lo que las otras vistas no ven pasar (mover, crear un evento).
	version  int
	tramos   int
	marcas   map[string]api.DailyDay
	marcasDe string
	dias     map[string]api.DailyDay
	diasDe   string
	diasMal  bool
	// sitio es qué semana, qué mes o desde qué día hacia atrás son `dias`, y desde, el más
	// antiguo que ha llegado: «Días anteriores» pide solo lo que falta. antesMal es que esos
	// no han llegado.
	sitio    string
	desde    time.Time
	antesDe  string
	antesMal bool
	// fecha es el día del que son `este` y `agenda`.
	fecha    string
	este     []api.DailyDay
	esteDe   string
	agenda   []api.EventoAgenda
	agendaDe string
	// semana y semanaDia son la barra pintada y su día central: donde se busca el día
	// sobre el que se suelta una nota.
	semana        *fyne.Container
	semanaDia     time.Time
	marcasDestino []*canvas.Rectangle
}

func (p *Pantalla) vistaDiario() string {
	if p.dia.vista == "" {
		return VistaDia
	}
	return p.dia.vista
}

// semanaDe son los siete días de la semana de `d`, de lunes a domingo (`semanaDe`).
func semanaDe(d time.Time) []time.Time {
	lunes := d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7))
	out := make([]time.Time, 7)
	for i := range out {
		out[i] = lunes.AddDate(0, 0, i)
	}
	return out
}

var (
	cierreBloque = expresion.Perezosa(`(?i)<(br|/p|/li|/h\d|/div)\b[^>]*>`)
	etiqueta     = expresion.Perezosa(`<[^>]*>`)
	espacios     = expresion.Perezosa(`\s+`)
)

// resumenNota es `resumenNota` de la web: el título o el texto del cuerpo, sin HTML.
func resumenNota(titulo, contenido string, tope int) string {
	s := strings.TrimSpace(titulo)
	if s == "" {
		s = html.UnescapeString(etiqueta.ReplaceAllString(cierreBloque.ReplaceAllString(contenido, " "), ""))
		s = strings.TrimSpace(espacios.ReplaceAllString(strings.ReplaceAll(s, " ", " "), " "))
	}
	if r := []rune(s); len(r) > tope {
		return string(r[:tope-1]) + "…"
	}
	return s
}

// enSuOrden pone las notas de cada día como en su página, que es una lista: las fijadas y después
// por posición (compararPosiciones). El servicio las da antes por columna.
func enSuOrden(dias []api.DailyDay) []api.DailyDay {
	for _, d := range dias {
		slices.SortStableFunc(d.Notes, func(a, b api.Note) int {
			if a.Pinned != b.Pinned {
				if a.Pinned {
					return -1
				}
				return 1
			}
			return cmp.Or(cmp.Compare(a.Position, b.Position), a.CreatedAt.Compare(b.CreatedAt))
		})
	}
	return dias
}

func porFecha(dias []api.DailyDay) map[string]api.DailyDay {
	m := make(map[string]api.DailyDay, len(dias))
	for _, d := range dias {
		m[d.Date] = d
	}
	return m
}

// asegurarDiario pide lo que falte para pintar el día `dia` en la vista elegida.
func (p *Pantalla) asegurarDiario(dia time.Time) {
	fecha := dia.Format(time.DateOnly)
	if p.dia.fecha != fecha {
		// Lo de otro día no es de este, llegue o no lo suyo.
		p.dia.fecha, p.dia.este, p.dia.agenda = fecha, nil, nil
	}
	if p.svc == nil || !p.hayRed() {
		return
	}
	v := "|" + strconv.Itoa(p.dia.version+len(p.notas))
	p.pedirDiario(cargaMarcas, &p.dia.marcasDe, fecha+v, dia.AddDate(0, 0, -3), dia.AddDate(0, 0, 3))
	if p.vistaDiario() != VistaDia {
		fechas := p.fechasVista(dia)
		desde, hasta := fechas[0], fechas[len(fechas)-1]
		if hasta.Before(desde) {
			desde, hasta = hasta, desde // Días va hacia atrás
		}
		sitio := p.vistaDiario() + hasta.Format(time.DateOnly)
		if p.dia.sitio != sitio {
			// Otra semana u otro mes: lo que había no es de aquí, y se ve que está cargando.
			p.dia.sitio, p.dia.dias, p.dia.diasMal = sitio, nil, false
			p.dia.desde, p.dia.antesDe, p.dia.antesMal = time.Time{}, "", false
		}
		if p.dia.diasDe == sitio+v && p.dia.dias != nil && desde.Before(p.dia.desde) {
			p.pedirDiario(cargaAntes, &p.dia.antesDe, desde.Format(time.DateOnly)+v, desde, p.dia.desde.AddDate(0, 0, -1))
			return
		}
		p.pedirDiario(cargaDias, &p.dia.diasDe, sitio+v, desde, hasta)
		return
	}
	// En el día se marca y se escribe: al volver a la semana hay que pedirla otra vez.
	p.dia.diasDe, p.dia.antesDe = "", ""
	p.pedirDiario(cargaEsteDia, &p.dia.esteDe, fecha, dia, dia)
	if p.Suite != nil && p.Suite.Calendar != nil {
		p.pedirDiario(cargaAgenda, &p.dia.agendaDe, fecha+v, dia, dia)
	}
}

// diarioFuera es que lo que se ve no es el diario: lo cargado sigue ahí para no volver en
// blanco, pero al volver se pide otra vez, como la web, que lo monta de nuevo.
func (p *Pantalla) diarioFuera() {
	p.dia.marcasDe, p.dia.diasDe, p.dia.antesDe, p.dia.esteDe, p.dia.agendaDe = "", "", "", "", ""
}

// pedirDiario lanza la carga si su clave ha cambiado desde la última vez.
func (p *Pantalla) pedirDiario(c carga, clave *string, nueva string, desde, hasta time.Time) {
	if *clave != nueva {
		*clave = nueva
		{
			notaFuncion := p.cargarDiario
			notaArgumento0 := c
			notaArgumento1 := clave
			notaArgumento2 := nueva
			notaArgumento3 := desde
			notaArgumento4 := hasta
			p.iniciar(func() { notaFuncion(notaArgumento0, notaArgumento1, notaArgumento2, notaArgumento3, notaArgumento4) })
		}
	}
}

// carga es qué trae cargarDiario.
type carga int

const (
	cargaMarcas carga = iota
	cargaDias
	cargaAntes
	cargaEsteDia
	cargaAgenda
)

// cargarDiario trae una carga fuera del hilo de la interfaz, con su plazo, y la pone si
// su clave sigue siendo la que se pidió: la que llega tarde se tira. Corre en su propia
// goroutine y no hereda contexto de quien repinta: lleva el suyo, con el plazo de la
// pantalla, como cargarImagen.
//
//nolint:contextcheck // se lanza con `go` desde el repintado, que no tiene contexto
func (p *Pantalla) cargarDiario(c carga, clave *string, nueva string, desde, hasta time.Time) {
	ctx, cancelar := p.ctx()
	defer cancelar()
	var poner func()
	var err error
	switch c {
	case cargaMarcas:
		var r []api.DailyDay
		r, err = p.svc.DailyRange(ctx, desde.Format(time.DateOnly), hasta.Format(time.DateOnly), false)
		poner = func() { p.dia.marcas = porFecha(r) }
	case cargaDias, cargaAntes:
		var todos []api.DailyDay
		tramo := tramoDias
		if hasta.Before(desde.AddDate(0, 0, topeRango)) {
			tramo = topeRango
		}
		// Un tramo por petición: el servicio da 31 días con notas como mucho.
		for fin := hasta; err == nil && !fin.Before(desde); fin = fin.AddDate(0, 0, -tramo) {
			ini := fin.AddDate(0, 0, -(tramo - 1))
			if ini.Before(desde) {
				ini = desde
			}
			var r []api.DailyDay
			r, err = p.svc.DailyRange(ctx, ini.Format(time.DateOnly), fin.Format(time.DateOnly), true)
			todos = append(todos, r...)
		}
		poner = func() {
			llegados := porFecha(enSuOrden(todos))
			if c == cargaAntes {
				maps.Copy(llegados, p.dia.dias)
				p.dia.antesMal = false
			} else {
				p.dia.diasMal = false
			}
			p.dia.dias, p.dia.desde = llegados, desde
		}
	case cargaEsteDia:
		var r []api.DailyDay
		r, err = p.svc.ThisDay(ctx, desde.Format(time.DateOnly))
		poner = func() { p.dia.este = enSuOrden(r) }
	case cargaAgenda:
		var r []api.EventoAgenda
		r, err = p.Suite.Agenda(ctx, i18n.StartOfDay(desde.Year(), desde.Month(), desde.Day(), time.Local))
		poner = func() { p.dia.agenda = r }
	}
	p.enHilo(func() {
		if *clave != nueva {
			return
		}
		switch {
		case err == nil:
			poner()
		case c == cargaDias:
			p.dia.diasMal = true
		case c == cargaAntes:
			p.dia.antesMal = true
		}
		p.Repintar()
	})
}

// fechasVista son los días de la vista Semana (lunes a domingo), del Mes o de Días (de `dia`
// hacia atrás, un tramo por cada «Días anteriores»).
func (p *Pantalla) fechasVista(dia time.Time) []time.Time {
	switch p.vistaDiario() {
	case VistaSem:
		return semanaDe(dia)
	case VistaMes:
		return diasDelMes(dia)
	}
	n := tramoDias * max(p.dia.tramos, 1)
	out := make([]time.Time, n)
	for i := range out {
		out[i] = dia.AddDate(0, 0, -i)
	}
	return out
}

// marcaDia es el punto de un día en la barra: con lo cargado y, el abierto, con lo que
// ya está en pantalla.
func (p *Pantalla) marcaDia(dia, abierto time.Time) (int, string) {
	total, pendientes := 0, 0
	// El día abierto lo deciden sus notas cargadas: el recuento del servidor no se entera
	// de lo que acaba de pasar. Mientras carga aún son las del día anterior, y el diario
	// de otra persona no es el mío de ese día.
	cargado := p.lienzo.Fase == Exito || p.lienzo.Fase == Vacia
	if dia.Equal(abierto) && cargado && p.esMio(p.activo.Crudo.OwnerSub) {
		total = len(p.notas)
		for _, n := range p.notas {
			if n.Tipo == "todo" && !n.Marcada && !n.Cancelada {
				pendientes++
			}
		}
	} else if m, ok := p.dia.marcas[dia.Format(time.DateOnly)]; ok {
		total, pendientes = m.Total, m.Pending
	}
	if total == 0 {
		return 0, ""
	}
	marca := 1
	if pendientes > 0 {
		marca = 2
	}
	return marca, p.tr.T("daily.marks", i18n.Vars{"total": total, "pending": pendientes})
}

// selectorVista es el segmentado Día / Semana / Mes / Días (`.notes-seg`).
func (p *Pantalla) selectorVista(v tema.Variante) fyne.CanvasObject {
	bs := make([]fyne.CanvasObject, 0, len(vistasDiario))
	for _, vista := range vistasDiario {
		bs = append(bs, segmento(p.tr.T("daily.view."+vista, nil), "", p.vistaDiario() == vista, v, func() {
			p.cerrarEditor()
			if p.edicion != nil {
				return
			}
			p.dia.vista, p.dia.tramos = vista, 1
			p.Repintar()
		}))
	}
	return container.New(filaCentro{hueco: HuecoSegmento}, bs...)
}

// soltarEnDia es el final del asa de una nota del diario: si el puntero está sobre un
// día de la barra que no es el abierto, la nota se mueve allí. Si no, vuelve a su sitio.
func (p *Pantalla) soltarEnDia(n Nota, en fyne.Position) {
	defer p.Repintar()
	if p.dia.semana == nil || !p.puedeEscribir() || p.activo.Cifrado {
		return
	}
	drv := fyne.CurrentApp().Driver()
	for i, o := range p.dia.semana.Objects {
		a, t := drv.AbsolutePositionForObject(o), o.Size()
		if en.X < a.X || en.Y < a.Y || en.X > a.X+t.Width || en.Y > a.Y+t.Height {
			continue
		}
		if i != 3 {
			fecha := p.dia.semanaDia.AddDate(0, 0, i-3).Format(time.DateOnly)
			p.iniciar(func() { _ = p.moverADia(n.ID, fecha) })
		}
		return
	}
}

// moverADia abre (o crea) el diario de `fecha` sin ir a él y mueve la nota allí, con
// deshacer (`moverADia` de la web). Fuera del hilo de la interfaz.
func (p *Pantalla) moverADia(id, fecha string) error {
	d, err := diaDe(fecha)
	if err != nil {
		return err
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	nb, err := p.svc.DailyNotebook(ctx, fecha, i18n.FormatDateLong(p.loc, d), false)
	if err != nil {
		p.enHilo(func() { p.fallo("move.failed", err) })
		return err
	}
	destino := DeCuaderno(nb)
	p.enHiloEsperar(func() {
		if !slices.ContainsFunc(p.cuadernos, func(c Cuaderno) bool { return c.ID == destino.ID }) {
			p.cuadernos = append(p.cuadernos, destino)
		}
	})
	err = p.moverACuaderno(id, destino, true)
	p.enHilo(func() { p.dia.version++; p.Repintar() })
	return err
}

// crearEvento es «Añadir al calendario»: un evento de día completo el día del diario (u
// hoy) en el calendario por defecto, enlazado a la nota.
func (p *Pantalla) crearEvento(n Nota) {
	if p.Suite == nil || p.Suite.Calendar == nil || !p.permiteEnviarContenidoExterno(p.activo.ID, n) || !p.puedeEscribir() {
		return
	}
	fecha := p.activo.Crudo.DailyDate
	if fecha == "" {
		fecha = time.Now().Format(time.DateOnly)
	}
	resumen := resumenNota(n.Titulo, n.Contenido, 200)
	if resumen == "" {
		resumen = p.tr.T("note.untitled", nil)
	}
	trabajo, suite := p.capturarAutorizacionSuite(), p.Suite
	if trabajo == nil {
		return
	}
	p.iniciar(func() {
		ctx, cancelar := context.WithTimeout(trabajo, p.Plazo)
		defer cancelar()
		l, err := suite.CrearEventoDelDia(ctx, fecha, resumen)
		if err == nil {
			_, err = p.editarConEntrada(ctx, n.ID, Parche{Enlaces: append(slices.Clone(n.Enlaces), l)}, false, "")
		}
		//nolint:contextcheck // Rendering installs future actions that use the retained presenter lifetime.
		p.enHilo(func() {
			if !p.suiteVidaVigente(trabajo) {
				return
			}
			if err != nil {
				p.fallo("event.failed", err)
				return
			}
			p.dia.version++
			a := ui.NuevoAviso(ui.AvisoExito, p.tr.T("event.created", nil), "")
			a.RotuloAccion, a.AlPulsarAccion = p.tr.T("note.openIn", i18n.Vars{"app": "Sytue Calendar"}), func() { p.seguirEnlace(l.URL) }
			p.avisos.Notificar(a)
			p.Repintar()
		})
	})
}

// crearEventoFuera es «Añadir al calendario» sin Calendar de la suite: el título de la
// nota (o el principio de su texto) y su texto, a CrearEventoFuera.
func (p *Pantalla) crearEventoFuera(n Nota) {
	if p.CrearEventoFuera == nil {
		return
	}
	titulo := resumenNota(n.Titulo, n.Contenido, 200)
	if titulo == "" {
		titulo = p.tr.T("note.untitled", nil)
	}
	p.CrearEventoFuera(titulo, resumenNota("", n.Contenido, 4000))
}

// ---- Lo que se pinta ----

func (p *Pantalla) texto(s string, e tema.Escalon, peso ui.Peso, tinta string, v tema.Variante) *ui.Parrafo {
	return ui.NuevoParrafo(s, e, peso, tinta, v)
}

// cabeceraEnDia es la cabecera de un día que lo abre (`notes-days-head`): texto que se
// pulsa, no un botón. Hoy va en `primary-text`.
func (p *Pantalla) cabeceraEnDia(rotulo string, d time.Time, e tema.Escalon, v tema.Variante) fyne.CanvasObject {
	tinta := "text"
	if d.Format(time.DateOnly) == time.Now().Format(time.DateOnly) {
		tinta = "primary-text"
	}
	o := NuevaOpcion(rotulo, lineaTok(conMayuscula(rotulo), e, ui.SemiNegrita, tinta, v), func() { p.irAlDia(d) })
	o.PX, o.Radio = tema.Espacio(1), tema.RadioSM
	filaDePagina(o)
	return container.New(ui.FilaAuto{Derecha: 1}, o)
}

// lineaNota es una nota en una línea: la casilla de una tarea o la raya de una cosa, y su
// resumen (`.notes-day-box` y `.notes-day-dot`). Pulsarla abre su día con ella elegida.
func (p *Pantalla) lineaNota(n api.Note, v tema.Variante) fyne.CanvasObject {
	var marca fyne.CanvasObject
	tinta := "text"
	if n.Kind == "todo" {
		marca = casillaVacia(v)
		if n.Checked {
			// Hecha, en gris y con su tic: un cuadrado liso no dice que esté marcada.
			caja := canvas.NewRectangle(tema.Color("text-subtle", v))
			caja.CornerRadius = RadioCasillaMenor
			marca = container.NewStack(caja, container.NewCenter(Icono(iconos.Tic, 14, "surface", v)))
			tinta = "text-muted"
		}
	} else {
		marca = container.NewCenter(rayaMenor(v)) // centrada en el sitio de la casilla
	}
	resumen := resumenNota(n.Title, n.Content, maxResumen)
	cuerpo := p.texto(resumen, tema.TextoSM, ui.Normal, tinta, v)
	o := NuevaOpcion(resumen, container.New(filaMarca{lado: LadoCasillaMenor, hueco: tema.Espacio(2), ancho: LadoCasillaMenor, pad: tema.Espacio(1)}, marca, cuerpo),
		func() {
			p.dia.vista = VistaDia
			p.abrirResultado(api.NoteHit{ID: n.ID, NotebookID: n.NotebookID})
		})
	o.Radio, o.Fila = tema.RadioSM, true
	return filaDePagina(o)
}

// filaMarca es `flex items-start gap-2 px-1 py-1`: la marca, centrada en la primera
// línea, y el texto que se reparte en lo que queda. Da su alto al ancho real (AltoCon),
// que es lo que una fila de Fyne no sabe.
type filaMarca struct{ lado, hueco, ancho, pad float32 }

func (f filaMarca) resto(ancho float32) float32 { return max(ancho-2*f.pad-f.ancho-f.hueco, 1) }

func (f filaMarca) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	return 2*f.pad + max(tema.TextoSM.Linea, ui.AltoA(objs[1], f.resto(ancho)))
}

func (f filaMarca) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(2*f.pad+f.ancho+f.hueco, 2*f.pad+tema.TextoSM.Linea)
}

func (f filaMarca) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(f.pad+(f.ancho-f.lado)/2, f.pad+(tema.TextoSM.Linea-f.lado)/2))
	objs[0].Resize(fyne.NewSize(f.lado, f.lado))
	w := f.resto(t.Width)
	objs[1].Move(fyne.NewPos(f.pad+f.ancho+f.hueco, f.pad))
	objs[1].Resize(fyne.NewSize(w, ui.AltoA(objs[1], w)))
}

// listaDia son las notas de un día, una línea cada una. Una nota que es solo un separador
// no tiene línea que enseñar aquí. `vacio` dice «nada todavía» en un día sin notas; en la
// semana se deja en blanco.
func (p *Pantalla) listaDia(d api.DailyDay, vacio bool, v tema.Variante) []ui.Bloque {
	out := make([]ui.Bloque, 0, len(d.Notes))
	for _, n := range d.Notes {
		if resumenNota(n.Title, n.Content, maxResumen) == "" {
			continue
		}
		out = append(out, ui.Bloque{Obj: p.lineaNota(n, v)})
	}
	if len(out) == 0 && vacio {
		return []ui.Bloque{{Obj: container.New(ui.Margen{Izq: tema.Espacio(1), Arr: tema.Espacio(1), Abj: tema.Espacio(1)},
			p.texto(p.tr.T("daily.empty", nil), tema.TextoSM, ui.Normal, "text-subtle", v))}}
	}
	return out
}

// sinDias es lo que se pinta mientras no hay días: el esqueleto —en siete columnas para la
// semana y el mes—, el fallo con «Reintentar» o que no hay conexión.
func (p *Pantalla) sinDias(margenX float32, v tema.Variante) fyne.CanvasObject {
	margen := ui.Margen{Izq: margenX, Der: margenX, Arr: tema.Espacio(6), Abj: tema.Espacio(6)}
	switch {
	case p.dia.diasMal:
		return container.New(margen, falloDePagina(p.tr, func() {
			p.dia.diasMal, p.dia.diasDe = false, ""
			p.Repintar()
		}))
	case !p.hayRed():
		return container.New(margen, fraseVacia(p.tr.T("offline.status", nil), v))
	case p.vistaDiario() == VistaDias || p.anchoVentana() < ui.CorteMD:
		return container.New(margen, filasDeCarga(FilasEsqueletoPagina, 2))
	}
	cols := make([]fyne.CanvasObject, 7)
	for i := range cols {
		cols[i] = container.New(ui.Margen{Izq: tema.Espacio(2), Der: tema.Espacio(2)}, filasDeCarga(FilasEsqueletoPagina, 1))
	}
	return container.New(margen, container.New(ui.Rejilla{Fijas: 7}, cols...))
}

// vistaDias es Semana (siete columnas, una en el teléfono), Mes (mes.go) o Días (el diario
// seguido).
func (p *Pantalla) vistaDias(dia time.Time, v tema.Variante) fyne.CanvasObject {
	t := p.tr.T
	margenX := tema.Espacio(4)
	if p.anchoVentana() >= ui.CorteSM {
		margenX = tema.Espacio(6)
	}
	if p.dia.dias == nil {
		return p.sinDias(margenX, v)
	}
	if p.vistaDiario() == VistaMes {
		return p.vistaMes(dia, margenX, v)
	}
	margen := ui.Margen{Izq: margenX, Der: margenX, Abj: tema.Espacio(6)}
	fechas := p.fechasVista(dia)
	if p.vistaDiario() == VistaSem {
		cols := make([]fyne.CanvasObject, 0, 7)
		apiladas := make([]ui.Bloque, 0, 7)
		movil := p.anchoVentana() < ui.CorteMD
		// Siete columnas separadas por una raya fina, sin tarjetas (`.notes-week-col`): el
		// ancho del cuerpo de cada una, para que los párrafos sepan cuántas líneas ocupan.
		cuerpo := p.anchoContenido() - 2*margenX
		if !movil {
			cuerpo /= 7
		}
		cuerpo = max(cuerpo-2*tema.Espacio(2), 1)
		for i, d := range fechas {
			rotulo := i18n.WeekdaysShort(p.loc)[(int(d.Weekday())+6)%7] + " " + strconv.Itoa(d.Day())
			bloques := append([]ui.Bloque{{Obj: p.cabeceraEnDia(rotulo, d, tema.TextoSM, v), Margen: tema.Espacio(1.5)}}, p.listaDia(p.dia.dias[d.Format(time.DateOnly)], false, v)...)
			col := container.New(&columnaSemana{raya: i < 6 && !movil, abajo: movil && i < 6, v: v},
				canvas.NewRectangle(tema.Color("border-subtle", v)),
				container.New(ui.Margen{Izq: tema.Espacio(2), Der: tema.Espacio(2), Arr: tema.Espacio(3), Abj: tema.Espacio(3)},
					ui.AlAnchoFluido(cuerpo, ui.PilaBloques(bloques...))))
			cols = append(cols, col)
			apiladas = append(apiladas, ui.Bloque{Obj: col})
		}
		margenSem := ui.Margen{Izq: margenX, Der: margenX, Arr: tema.Espacio(2), Abj: tema.Espacio(8)}
		// `grid-cols-1 md:grid-cols-7`: por debajo de md, una columna con el alto de cada
		// día; la rejilla igualaría todas al más alto.
		if movil {
			return container.New(margenSem, ui.PilaBloques(apiladas...))
		}
		return container.New(margenSem, container.New(&rejillaVentana{cortes: ui.Cortes{1, 0, 7, 0, 0, 0}}, cols...))
	}
	var bloques []ui.Bloque
	for _, d := range fechas {
		dd, ok := p.dia.dias[d.Format(time.DateOnly)]
		if !ok && !d.Equal(dia) {
			continue
		}
		entrada := append([]ui.Bloque{{Obj: p.cabeceraEnDia(i18n.FormatWeekdayDayMonth(p.loc, d), d, tema.TextoLG, v), Margen: tema.Espacio(1)}}, p.listaDia(dd, true, v)...)
		bloques = append(bloques, ui.Bloque{Obj: ui.PilaBloques(entrada...), Margen: tema.Espacio(6)})
	}
	mas := botonDiario(t("daily.more", nil), ui.TallaSM, false, func() { p.dia.tramos = max(p.dia.tramos, 1) + 1; p.Repintar() })
	switch {
	case p.dia.antesMal:
		mas = botonDiario(t("common.retry", nil), ui.TallaSM, false, func() {
			p.dia.antesMal, p.dia.antesDe = false, ""
			p.Repintar()
		})
	case fechas[len(fechas)-1].Before(p.dia.desde) && p.hayRed():
		mas.Cargando = true // hasta que lleguen los que se han pedido
	}
	bloques = append(bloques, ui.Bloque{Obj: container.New(ui.FilaAuto{Derecha: 1}, mas)})
	// La misma columna de lectura que el día (`.notes-col`), con `mt-6`.
	margen.Arr = tema.Espacio(6)
	margen.Abj = tema.Espacio(10)
	return container.New(&acotado{ancho: AnchoLectura + 2*margenX}, container.New(margen, ui.PilaBloques(bloques...)))
}

// columnaSemana es una columna de la semana: su contenido y una raya fina a la derecha
// (o debajo, en el teléfono), que es el `border-r`/`border-b` de `.notes-week-col`.
type columnaSemana struct {
	raya, abajo bool
	v           tema.Variante
}

func (c *columnaSemana) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[1].MinSize()
	return fyne.NewSize(m.Width, max(m.Height, map[bool]float32{true: 0, false: 16 * tema.Rem}[c.abajo]))
}

func (c *columnaSemana) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[1].Move(fyne.NewPos(0, 0))
	objs[1].Resize(fyne.NewSize(t.Width, objs[1].MinSize().Height))
	switch {
	case c.raya:
		objs[0].Move(fyne.NewPos(t.Width-tema.Borde, 0))
		objs[0].Resize(fyne.NewSize(tema.Borde, t.Height))
	case c.abajo:
		objs[0].Move(fyne.NewPos(0, t.Height-tema.Borde))
		objs[0].Resize(fyne.NewSize(t.Width, tema.Borde))
	default:
		objs[0].Resize(fyne.NewSize(0, 0))
	}
}

// esteDia es «Este día»: el mismo día de años anteriores, solo si hay algo.
func (p *Pantalla) esteDia(v tema.Variante) fyne.CanvasObject {
	if len(p.dia.este) == 0 {
		return nil
	}
	bloques := []ui.Bloque{{Obj: p.texto(strings.ToUpper(p.tr.T("onThisDay.title", nil)), tema.TextoXS, ui.Medio, "text-subtle", v), Margen: tema.Espacio(2)}}
	for _, d := range p.dia.este {
		f, err := diaDe(d.Date)
		if err != nil {
			continue
		}
		entrada := append([]ui.Bloque{{Obj: p.cabeceraEnDia(i18n.FormatDateLong(p.loc, f), f, tema.TextoBase, v), Margen: tema.Espacio(1)}}, p.listaDia(d, true, v)...)
		bloques = append(bloques, ui.Bloque{Obj: ui.PilaBloques(entrada...), Margen: tema.Espacio(2)})
	}
	margenX := tema.Espacio(4)
	if p.anchoVentana() >= ui.CorteSM {
		margenX = tema.Espacio(6)
	}
	// `.notes-this-day`: una raya fina arriba, `mt-2 pt-5 pb-10`, en la columna de lectura.
	raya := canvas.NewRectangle(tema.Color("border-subtle", v))
	raya.SetMinSize(fyne.NewSize(1, tema.Borde))
	cuerpo := ui.PilaBloques(ui.Bloque{Obj: raya, Margen: tema.Espacio(5)}, ui.Bloque{Obj: ui.PilaBloques(bloques...)})
	return container.New(&acotado{ancho: AnchoLectura + 2*margenX},
		container.New(ui.Margen{Izq: margenX, Der: margenX, Arr: tema.Espacio(2), Abj: tema.Espacio(10)}, cuerpo))
}

// agendaDia es la agenda del día desde Sytue Calendar en una tarjeta serena vinculada
// (`.notes-agenda`), con acento vertical primario, hora tabular y botón en un toque para
// crear la nota de reunión preestructurada. Sin eventos, nada.
func (p *Pantalla) agendaDia(v tema.Variante, interior float32) fyne.CanvasObject {
	if len(p.dia.agenda) == 0 {
		return nil
	}
	bloques := make([]ui.Bloque, 0, len(p.dia.agenda))
	puedeCrear := p.puedeCapturar() && !p.bloqueado
	sup := tema.Color(ui.FondoHoja(), v)
	fondoTarjeta := tokens.SobreSRGB(tokens.ConAlfa(tema.Color("bg-subtle", v), 0.40), sup)
	acentoBar := tokens.SobreSRGB(tokens.ConAlfa(tema.Color("primary", v), 0.70), fondoTarjeta)
	for _, ev := range p.dia.agenda {
		e := ev
		hora := p.tr.T("agenda.allDay", nil)
		if !e.DiaCompleto {
			hora = i18n.FormatTime(p.loc, e.Inicio.Local())
		}
		ruta := e.Ruta
		bar := canvas.NewRectangle(acentoBar)
		bar.CornerRadius = 1.5
		bar.SetMinSize(fyne.NewSize(3, tema.Espacio(4)))
		horaObj := container.New(&anchoMinimo{ancho: tema.Espacio(11)},
			lineaTok(hora, tema.TextoXS, ui.Medio, "text-subtle", v))
		nombre := ui.NuevoEnlace(e.Nombre, tema.TextoSM, ui.Medio, "text", func() {
			if p.AbrirCalendar != nil {
				p.AbrirCalendar(ruta)
			}
		})
		hijos := []fyne.CanvasObject{container.NewCenter(bar), horaObj, nombre}
		derecha := 0
		if puedeCrear {
			crear := enVozBaja(ui.NuevoBotonIcono(iconos.Lapiz, p.tr.T("agenda.createNote", nil)+": "+e.Nombre, func() {
				p.crearNotaReunion(e)
			}))
			hijos = append(hijos, crear)
			derecha = 1
		}
		fila := container.New(ui.FilaAuto{
			Hueco:      tema.Espacio(2.5),
			Derecha:    derecha,
			Elastico:   3,
			AlturaFila: ui.SueloTactil(tema.Espacio(9)),
		}, hijos...)
		bloques = append(bloques, ui.Bloque{Obj: container.New(ui.Margen{Izq: tema.Espacio(2), Der: tema.Espacio(2)}, fila), Margen: tema.Espacio(0.5)})
	}
	bloques[len(bloques)-1].Margen = 0
	pad := tema.Espacio(1.5)
	cuerpo := container.New(ui.Margen{Izq: pad, Der: pad, Arr: pad, Abj: pad},
		ui.AlAnchoFluido(max(interior-2*pad-2*tema.Borde, 1), ui.PilaBloques(bloques...)))
	caja := ui.NuevaCaja(fondoTarjeta, tema.Color("border-subtle", v), tema.RadioXL)
	tarjeta := container.New(&marcoSimple{caja: caja}, append(caja.Objetos(), cuerpo)...)
	return container.New(ui.Margen{Arr: tema.Espacio(4), Abj: tema.Espacio(2)}, ui.AlAnchoFluido(interior, tarjeta))
}

// crearNotaReunion crea en un toque una nota de reunión preestructurada para `e` en el
// cuaderno diario abierto (`onCrearNotaReunion` en NotebookDashboard.tsx).
func (p *Pantalla) crearNotaReunion(e api.EventoAgenda) {
	if !p.puedeCapturar() || p.bloqueado || p.creando {
		return
	}
	escapado := html.EscapeString(e.Nombre)
	in := api.NoteInput{
		Kind:    "text",
		Title:   e.Nombre,
		Content: `<p><strong>` + escapado + `</strong></p><ul><li></li></ul><div class="task-row"><input type="checkbox"> <span></span></div>`,
	}
	id := p.activo.ID
	p.lanzar(func() error {
		return p.crearEn(in, id, func() {
			if p.activo.ID == id {
				p.enfoque = "all"
			}
		})
	})
}

// anchoMinimo garantiza un ancho mínimo en la columna de hora de la agenda (`min-w-[2.75rem]`).
type anchoMinimo struct{ ancho float32 }

func (a *anchoMinimo) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[0].MinSize()
	return fyne.NewSize(max(m.Width, a.ancho), m.Height)
}

func (a *anchoMinimo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	m := objs[0].MinSize()
	objs[0].Move(fyne.NewPos(0, (t.Height-m.Height)/2))
	objs[0].Resize(fyne.NewSize(t.Width, m.Height))
}

// marcoSimple coloca una `ui.Caja` de fondo y borde detrás del último hijo.
type marcoSimple struct{ caja *ui.Caja }

func (m *marcoSimple) MinSize(objs []fyne.CanvasObject) fyne.Size {
	s := objs[len(objs)-1].MinSize()
	return fyne.NewSize(s.Width+2*tema.Borde, s.Height+2*tema.Borde)
}

func (m *marcoSimple) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	m.caja.Redimensionar(t)
	h := objs[len(objs)-1]
	h.Move(fyne.NewPos(tema.Borde, tema.Borde))
	h.Resize(fyne.NewSize(max(t.Width-2*tema.Borde, 0), max(t.Height-2*tema.Borde, 0)))
}

// nuevaTiraSemana construye la cinta editorial de siete días del diario (`.notes-week`):
// marco suave `bg-bg-subtle/45 border-border-subtle rounded-xl p-1`, día activo sentado
// sobre `surface` con sombra `xs`, círculo en `primary` si el día activo es hoy (o en
// tinta `text` si es otro día), y punto de 6 px indicando notas o tareas pendientes.
func (p *Pantalla) nuevaTiraSemana(elegida time.Time, inerte bool, v tema.Variante) fyne.CanvasObject {
	hoy := time.Now()
	celdas := make([]fyne.CanvasObject, 0, 7)
	for i := -3; i <= 3; i++ {
		d := elegida.AddDate(0, 0, i)
		marcaNum, extra := p.marcaDia(d, elegida)
		celda := nuevaCeldaSemanaDiario(p.loc, d, elegida, hoy, inerte, marcaNum, extra, func() {
			llamar1(p.lateral.AlDia, d.Format(time.DateOnly))
		})
		marcaDrop := canvas.NewRectangle(color.Transparent)
		marcaDrop.StrokeWidth, marcaDrop.StrokeColor, marcaDrop.CornerRadius = tema.AnilloFoco, tema.Color("primary", v), tema.RadioLG
		marcaDrop.Hide()
		celdas = append(celdas, container.NewStack(celda, marcaDrop))
		p.dia.marcasDestino = append(p.dia.marcasDestino, marcaDrop)
	}
	fila := container.New(ui.Rejilla{Fijas: 7, Hueco: tema.Espacio(0.5)}, celdas...)
	p.dia.semana, p.dia.semanaDia = fila, elegida
	sup := tema.Color(ui.FondoHoja(), v)
	fondoTira := tokens.SobreSRGB(tokens.ConAlfa(tema.Color("bg-subtle", v), 0.45), sup)
	caja := ui.NuevaCaja(fondoTira, tema.Color("border-subtle", v), tema.RadioXL)
	pad := tema.Espacio(1)
	dentro := container.New(ui.Margen{Izq: pad, Der: pad, Arr: pad, Abj: pad}, fila)
	return container.New(&marcoSimple{caja: caja}, append(caja.Objetos(), dentro)...)
}

func mismoDiaLocal(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

// celdaSemanaDiario es un día dentro de la cinta editorial `.notes-week`.
type celdaSemanaDiario struct {
	ui.Pulsable
	inicial string
	numero  string
	activo  bool
	hoy     bool
	marca   int // 0: nada, 1: con notas, 2: con pendientes
}

func nuevaCeldaSemanaDiario(l i18n.Locale, d, elegida, hoy time.Time, inerte bool, marca int, extra string, alPulsar func()) *celdaSemanaDiario {
	c := &celdaSemanaDiario{
		inicial: strings.ToUpper(i18n.WeekdaysNarrow(l)[(int(d.Weekday())+6)%7]),
		numero:  strconv.Itoa(d.Day()),
		activo:  mismoDiaLocal(d, elegida),
		hoy:     mismoDiaLocal(d, hoy),
		marca:   marca,
	}
	c.Inerte = inerte
	c.Nombre = i18n.FormatFullDate(l, d)
	if extra != "" {
		c.Nombre += " · " + extra
	}
	c.AlPulsar = alPulsar
	c.ExtendBaseWidget(c)
	return c
}

var (
	escalonInicialSemana = tema.Escalon{Tam: 11, Linea: 13}
	puntoSemanaDiario    = tema.Espacio(1.5) // 6 px (`h-1.5 w-1.5`)
)

func (c *celdaSemanaDiario) pesoNumero() ui.Peso {
	if c.activo || c.hoy {
		return ui.SemiNegrita
	}
	return ui.Medio
}

func (c *celdaSemanaDiario) MinSize() fyne.Size {
	h := 2*tema.Espacio(1.5) + escalonInicialSemana.Linea + 2*tema.Espacio(1) + ui.CirculoSemana + puntoSemanaDiario
	return fyne.NewSize(ui.LadoDiaFecha, ui.SueloTactil(h))
}

func (c *celdaSemanaDiario) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &celdaSemanaDiarioRenderer{
		c:       c,
		sombra:  ui.NuevaSombra(tema.SombraXS, tema.RadioLG),
		fondo:   canvas.NewRectangle(color.NRGBA{}),
		circulo: canvas.NewRectangle(color.NRGBA{}),
		inicial: ui.Texto(c.inicial, escalonInicialSemana, ui.SemiNegrita, tema.Color("text-subtle", v)),
		numero:  ui.Texto(c.numero, ui.NumeroSemana, c.pesoNumero(), tema.Color("text-muted", v)),
		punto:   canvas.NewRectangle(color.NRGBA{}),
		aro:     ui.NuevoAro(tema.RadioLG, ui.SinHueco, v).Abierto(),
	}
	r.fondo.CornerRadius = tema.RadioLG
	r.circulo.CornerRadius = ui.CirculoSemana / 2
	r.punto.CornerRadius = puntoSemanaDiario / 2
	r.objetos = r.aro.Antes(r.sombra.Objeto(), r.fondo, r.circulo, r.inicial, r.numero, r.punto)
	r.Refresh()
	return r
}

type celdaSemanaDiarioRenderer struct {
	c               *celdaSemanaDiario
	sombra          *ui.Sombra
	fondo, circulo  *canvas.Rectangle
	inicial, numero *canvas.Text
	punto           *canvas.Rectangle
	aro             *ui.Aro
	objetos         []fyne.CanvasObject
}

func (r *celdaSemanaDiarioRenderer) MinSize() fyne.Size           { return r.c.MinSize() }
func (r *celdaSemanaDiarioRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *celdaSemanaDiarioRenderer) Destroy()                     {}

func (r *celdaSemanaDiarioRenderer) Layout(t fyne.Size) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if r.c.activo {
		r.sombra.Objeto().Show()
		r.sombra.Ajustar(fyne.NewPos(0, 0), t, v)
	} else {
		r.sombra.Objeto().Hide()
	}
	r.fondo.Move(fyne.NewPos(0, 0))
	r.fondo.Resize(t)
	y := tema.Espacio(1.5)
	wIni := ui.Medir(r.inicial.Text, escalonInicialSemana, ui.SemiNegrita).Width
	ui.ColocarTexto(r.inicial, escalonInicialSemana, (t.Width-wIni)/2, y)
	y += escalonInicialSemana.Linea + tema.Espacio(1)
	r.circulo.Move(fyne.NewPos((t.Width-ui.CirculoSemana)/2, y))
	r.circulo.Resize(fyne.NewSize(ui.CirculoSemana, ui.CirculoSemana))
	wNum := ui.Medir(r.numero.Text, ui.NumeroSemana, r.c.pesoNumero()).Width
	ui.ColocarTexto(r.numero, ui.NumeroSemana, (t.Width-wNum)/2, y+(ui.CirculoSemana-ui.NumeroSemana.Linea)/2)
	y += ui.CirculoSemana + tema.Espacio(1)
	r.punto.Move(fyne.NewPos((t.Width-puntoSemanaDiario)/2, y))
	r.punto.Resize(fyne.NewSize(puntoSemanaDiario, puntoSemanaDiario))
	r.aro.Colocar(t)
}

func (r *celdaSemanaDiarioRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	c := r.c
	sup := tema.Color("surface", v)
	r.fondo.FillColor = color.NRGBA{}
	switch {
	case c.activo:
		r.fondo.FillColor = sup
	case c.Encima() && !c.Inerte:
		r.fondo.FillColor = tokens.SobreSRGB(tokens.ConAlfa(tema.Color("text", v), 0.04), sup)
	}
	r.circulo.FillColor = color.NRGBA{}
	tinta := tema.Color("text-muted", v)
	switch {
	case c.activo && c.hoy:
		r.circulo.FillColor = tema.Color("primary", v)
		tinta = tema.Color("on-primary", v)
	case c.activo:
		r.circulo.FillColor = tema.Color("text", v)
		tinta = sup
	case c.hoy:
		tinta = tema.Color("primary-text", v)
	}
	if c.Inerte {
		tinta.A /= 2
	}
	r.numero.Color = tinta
	r.inicial.Color = tema.Color("text-subtle", v)
	r.punto.FillColor = color.NRGBA{}
	switch c.marca {
	case 1:
		r.punto.FillColor = tema.Color("border-strong", v)
	case 2:
		r.punto.FillColor = tema.Color("primary", v)
	}
	r.aro.Pintar(v)
	r.aro.Ver(c.Enfocado())
	for _, o := range []fyne.CanvasObject{r.fondo, r.circulo, r.inicial, r.numero, r.punto} {
		o.Refresh()
	}
}
