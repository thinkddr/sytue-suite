// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Las vistas de SEMANA y DÍA: `TimeGrid.tsx`. En el teléfono la semana es el mes compacto y
// el día lleva esta rejilla bajo su hoja (vistadiacompacta.go). El eje de 0 a 24 a la izquierda; cada
// evento colocado por su hora y dimensionado por su duración, los que se solapan lado a
// lado; la franja de «todo el día» arriba, la línea de la hora actual y el arrastre para
// CREAR (pintando el rango), MOVER (también de día, en la semana) y REDIMENSIONAR (desde
// el borde de abajo), imantado a 15 minutos o a 30.
//
// Los números salen de sus clases con el rem de 16:
//
//	hora                 48 px (`HOUR_PX`), 0,8 px por minuto · 1152 el día entero
//	eje                  `w-14` = 56, rótulo `sytue-meta-dense` a `right-1.5`
//	cabecera de día      `px-3 py-2`, versalita y número alineados por la BASE
//	franja todo el día   fila de 22, barra de 18, `4` de relleno arriba y abajo
//	bloque               `rounded-sm border`, franja de color de 3, `py-0.5 pr-1 pl-2`
//
// La cabecera de la web es `sticky` dentro del mismo desplazamiento que el cuerpo; aquí
// es una franja fija encima de un `container.Scroll` que solo mueve el cuerpo, que es
// lo mismo a la vista.
//
// En la web la barra de desplazamiento cubre también la cabecera y le quita ancho a las
// columnas: Blink la pinta clásica, de 15 px, en un ordenador (en el teléfono va
// superpuesta y no ocupa). La de Fyne va superpuesta y fina, así que se le reserva ese
// canalón a la derecha de la cabecera y del cuerpo: las columnas miden lo mismo que en
// la web y la barra de Fyne cae dentro del canalón.
//
// ponytail: el canalón va en `surface` y no con el carril gris claro de Blink, que no
// tiene token; la barra es la de Fyne.
const (
	// CanalonBarra es el ancho de la barra clásica de Blink en escritorio.
	CanalonBarra float32 = 15

	// HoraPx es `HOUR_PX`: el alto de una hora, que fija la escala de toda la rejilla.
	HoraPx float32 = 48
	// PxPorMinuto es `PX_PER_MIN`.
	PxPorMinuto = HoraPx / 60
	// AireEncuadre es `AIRE_ENCUADRE`: lo que el encuadre de al abrir sube sobre la raya
	// de la primera hora, para que su etiqueta —centrada en la raya y, si va en dos líneas,
	// de 22 de alto— no salga cortada por la mitad bajo la cabecera.
	AireEncuadre float32 = 12
	// AltoDiaHorario es `TOTAL_PX`: el día entero.
	AltoDiaHorario = MinutosDia * PxPorMinuto
	// RellenoFranja es `STRIP_PAD`.
	RellenoFranja float32 = 4
	// AnchoFranjaColor es el `w-[3.5px]` del color del evento en un bloque.
	AnchoFranjaColor float32 = 3.5
	// HuecoBloque es lo que se le resta al ancho de cada bloque: `calc(… − 3px)`.
	HuecoBloque float32 = 3
	// AltoAsa es el `h-2` del asa de redimensionar.
	AltoAsa = 2 * 0.25 * tema.Rem
	// AltoConRango es a partir de cuánto alto un bloque enseña su franja horaria.
	AltoConRango float32 = 34
	// AltoConLugar es a partir de cuánto alto (una hora) un bloque enseña, en una tercera
	// línea, el lugar del evento: el título, la franja y el lugar caben en 48 px.
	AltoConLugar float32 = 48
	// AltoConAsa es a partir de cuánto alto un bloque se deja redimensionar.
	AltoConAsa float32 = 24
	// PasoIman30 es el otro paso del conmutador de imantado.
	PasoIman30 = 30
)

// AnchoEje es el `w-14` de la columna de las horas.
var AnchoEje = tema.Espacio(14)

// escalonTight es un escalón con `leading-tight` (1,25): el de los rótulos de un bloque.
func escalonTight(e tema.Escalon) tema.Escalon { return tema.Escalon{Tam: e.Tam, Linea: e.Tam * 1.25} }

// cifrasDeHora son las de «03:07 p. m.», sin la mitad del día.
var cifrasDeHora = expresion.Perezosa(`\d+\D\d+`)

// lineaBase es dónde cae la línea base DENTRO de la caja de línea de un escalón, la
// misma que pinta `ui.ColocarTexto`. Sirve para `items-baseline`. Siempre en
// semi-negrita, que es la única cara que se alinea así en la cabecera.
func lineaBase(e tema.Escalon) float32 {
	return ui.LineaBase(e, ui.SemiNegrita)
}

// alMinuto es `dateAtMinute`: el día a las 00:00 más `min` minutos. `time.Date` desborda
// igual que `setMinutes` de JS.
func alMinuto(dia time.Time, minuto int, loc *time.Location) time.Time {
	d := dia.In(loc)
	return time.Date(d.Year(), d.Month(), d.Day(), 0, minuto, 0, 0, loc)
}

// minutoActual es `currentMinutes`, con el reloj de la pantalla.
func (p *Pantalla) minutoActual() int {
	n := p.ahora()
	return n.Hour()*60 + n.Minute()
}

// esHoy es `isToday`, con el reloj de la pantalla.
func (p *Pantalla) esHoy(dia time.Time) bool { return mismoDia(dia, p.ahora()) }

// diasHorarios son los días de la vista: los de la semana, los de Ajustes desde el del
// cursor o el del cursor.
func (p *Pantalla) diasHorarios() []time.Time {
	loc := p.zona()
	if p.Vista == VistaDia {
		return []time.Time{inicioDelDia(p.Cursor, loc)}
	}
	if p.Vista == VistaDias {
		// Los que se piden se enseñan, también en fin de semana: son días contados.
		d := make([]time.Time, diasDeVista())
		for i := range d {
			d[i] = inicioDelDia(p.Cursor, loc).AddDate(0, 0, i)
		}
		return d
	}
	desde, _ := Rango(VistaSemana, p.Cursor, loc)
	d := make([]time.Time, 0, 7)
	for i := range 7 {
		dia := desde.AddDate(0, 0, i)
		// Sin fines de semana, de lunes a viernes (`diasDeSemana` de la web).
		if !p.ajustes().FinesDeSemana && (dia.Weekday() == time.Saturday || dia.Weekday() == time.Sunday) {
			continue
		}
		d = append(d, dia)
	}
	return d
}

// paso es el imantado en curso: 15 por defecto.
func (p *Pantalla) paso() int {
	if p.pasoIman == 0 {
		return PasoIman
	}
	return p.pasoIman
}

// disposicionHoraria es el `layout` y el `allDayBars` de TimeGrid: por día, los bloques
// con hora repartidos en columnas; y las barras de día completo de la franja.
type disposicionHoraria struct {
	dias    []time.Time
	bloques [][]Bloque[Ocurrencia]
	franja  []Tramo[Ocurrencia]
	// todoElDia es el rótulo «Todo el día» ya partido en las líneas que caben en el
	// `w-14` del eje. Vacío si no hay franja.
	todoElDia []string
	// zona es la segunda del eje de horas (Ajustes); nil, ninguna. ciudad es su nombre, en
	// una o dos líneas.
	zona   *time.Location
	ciudad []string
	// telefono es el día del teléfono (vistadiacompacta.go): sin fila de días ni imantado,
	// que ya los da la hoja, y con lo que ocupa el día entero en la franja.
	telefono bool
}

// eje es el ancho de los ejes de horas: el de siempre y, delante, el de la otra zona.
func (d disposicionHoraria) eje() float32 {
	if d.zona != nil {
		return 2 * AnchoEje
	}
	return AnchoEje
}

// zonaExtra es la segunda zona de Ajustes, o nil.
func (p *Pantalla) zonaExtra() *time.Location {
	if z := p.ajustes().ZonaExtra; z != "" {
		if loc, err := time.LoadLocation(z); err == nil {
			return loc
		}
	}
	return nil
}

// ciudadDeZona es el nombre corto de una zona IANA: «America/New_York» es «New York».
func ciudadDeZona(z string) string {
	return strings.ReplaceAll(z[strings.LastIndex(z, "/")+1:], "_", " ")
}

// lineasEje parte un rótulo del eje que no cabe en su columna por el primer espacio:
// «12:30 p. m.» son dos líneas.
func lineasEje(s string) []string {
	if hora, periodo, ok := strings.Cut(s, " "); ok && ui.Medir(s, tema.Texto2XS, ui.Normal).Width > AnchoEje-2*espacio1p5 {
		return []string{hora, periodo}
	}
	return []string{s}
}

// horaDelEje es el rótulo de una hora en su eje, en una o dos líneas.
type horaDelEje []*canvas.Text

func nuevaHoraDelEje(s string, v tema.Variante) horaDelEje {
	lineas := lineasEje(s)
	h := make(horaDelEje, 0, len(lineas))
	for _, l := range lineas {
		h = append(h, ui.Texto(l, tema.Texto2XS, ui.Normal, tema.Color("text-subtle", v)))
	}
	return h
}

// colocar la pega a la derecha en `x`, centrada en `y` (`right-1.5 -translate-y-1/2`).
func (h horaDelEje) colocar(x, y float32) {
	e := tema.Texto2XS
	if len(h) > 1 {
		e.Linea = e.Tam // `leading-none`
	}
	y -= float32(len(h)) * e.Linea / 2
	for i, t := range h {
		ui.ColocarTexto(t, e, x-ui.Medir(t.Text, e, ui.Normal).Width, y+float32(i)*e.Linea)
	}
}

func (p *Pantalla) disponerHorario(dias []time.Time) disposicionHoraria {
	return p.disponer(dias, p.Eventos, false)
}

func (p *Pantalla) disponer(dias []time.Time, eventos []Ocurrencia, telefono bool) disposicionHoraria {
	loc := p.zona()
	d := disposicionHoraria{
		dias: dias, bloques: make([][]Bloque[Ocurrencia], len(dias)), zona: p.zonaExtra(), telefono: telefono,
	}
	var barras []Barra[Ocurrencia]
	for _, o := range eventos {
		ini, fin := ocurrenciaInstantes(o, loc)
		if o.Event.AllDay {
			if desde, hasta, ok := Tramar(dias, ini, fin, loc); ok {
				barras = append(barras, Barra[Ocurrencia]{Item: o, Desde: desde, Hasta: hasta})
			}
			continue
		}
		for i, dia := range dias {
			iv, ok := MinutosDelDia(ini, fin, dia, loc)
			switch {
			case !ok:
			case telefono && CubreElDia(iv):
				// Lo que ocupa el día entero va a la franja: aquí sería una columna de 24
				// horas que estrecha a todas las demás.
				barras = append(barras, Barra[Ocurrencia]{Item: o, Desde: i, Hasta: i})
			default:
				d.bloques[i] = append(d.bloques[i], Bloque[Ocurrencia]{Item: o, Intervalo: iv})
			}
		}
	}
	for i := range d.bloques {
		d.bloques[i] = Columnas(d.bloques[i])
	}
	if s := Semanas(Apilar(barras), 1, len(dias)); len(s) > 0 {
		d.franja = s[0]
	}
	if len(d.franja) > 0 {
		d.todoElDia = ui.LineasDe(ui.NuevoParrafoConTinta(p.t("event.allDay", nil), tema.Texto2XS, ui.Normal, color.NRGBA{}),
			AnchoEje-2*espacio1p5)
	}
	if d.zona != nil {
		lineas := ui.LineasDe(ui.NuevoParrafoConTinta(ciudadDeZona(d.zona.String()), tema.Texto2XS, ui.Normal, color.NRGBA{}),
			AnchoEje-2*espacio1p5)
		d.ciudad = lineas[:min(len(lineas), 2)]
	}
	return d
}

// animarHorario arranca (o mantiene en vuelo) la transición horizontal de las rejillas
// horarias al cambiar de periodo dentro de la misma vista: por semana en VistaSemana, por
// día en VistaDias y VistaDia (tanto escritorio como el día del teléfono).
func (p *Pantalla) animarHorario(vista Vista, movil bool, cab *cabeceraHoraria, cuerpo *cuerpoHorario) {
	p.horarioUsado = true
	p.cabHorarioAct, p.cuerpoHorarioAc = cab, cuerpo
	dir := 0
	if p.horarioEnUso && p.horarioVista == vista && p.horarioMovil == movil {
		if vista == VistaSemana {
			dir = direccionSemana(p.horarioCursor, p.Cursor, p.zona())
		} else {
			dir = direccionDia(p.horarioCursor, p.Cursor, p.zona())
		}
	} else if p.horarioEnUso {
		p.transHorario.parar()
	}
	p.horarioVista, p.horarioMovil, p.horarioCursor, p.horarioEnUso = vista, movil, p.Cursor, true
	if dir != 0 {
		p.transHorario.iniciar(dir, DesplazamientoMes, func() {
			if c := p.cabHorarioAct; c != nil {
				c.recolocar()
			}
			if b := p.cuerpoHorarioAc; b != nil {
				b.recolocar()
			}
		})
	}
}

// vistaHoraria monta la cabecera de días, la franja y el cuerpo desplazable.
func (p *Pantalla) vistaHoraria() fyne.CanvasObject {
	d := p.disponerHorario(p.diasHorarios())
	cab := nuevaCabeceraHoraria(p, d)
	cuerpo := nuevoCuerpoHorario(p, d)
	p.animarHorario(p.Vista, false, cab, p.cuerpoHorario)
	canalon := CanalonBarra
	if ui.EsTactil() {
		canalon = 0
	}
	// Con el hueco del «+» flotante al final: las últimas horas se bajan por encima de él
	// (`sytue-reserva-flotante` en TimeGrid.tsx).
	desplazar, conScroll := desplazable(ui.ConReservaFlotante(container.New(ui.Margen{Der: canalon}, cuerpo)))
	// Al abrir, encuadra la jornada: con hoy a la vista, la hora actual; si no, las
	// 08:00, una hora por encima. Solo al MONTAR la vista: navegar de semana conserva
	// el desplazamiento, que por eso vive en la pantalla y no aquí.
	if !p.scrollPuesto {
		foco := (p.ajustes().InicioLaboral - 1) * 60
		if slices.ContainsFunc(d.dias, p.esHoy) {
			foco = p.minutoActual()
		}
		p.scrollHorario, p.scrollPuesto = max(0, float32(foco-60)*PxPorMinuto-AireEncuadre), true
	}
	desplazar.Offset = fyne.NewPos(0, p.scrollHorario)
	desplazar.OnScrolled = func(pos fyne.Position) { p.scrollHorario = pos.Y }
	return container.NewStack(ui.NuevoFondoAlPie("surface"),
		container.New(&bajoCabeceraHoraria{cab: cab, canalon: canalon},
			container.New(ui.Margen{Der: canalon}, cab), conScroll))
}

// ---- La cabecera: días y franja de «todo el día» ----

// AltoFilaDias es la fila de los días cuando caben en una línea: `py-2` y, dentro,
// versalita y número alineados por la base, más el `border-b`.
func AltoFilaDias() float32 {
	bajoXS := tema.TextoXS.Linea - lineaBase(tema.TextoXS)
	bajoSM := tema.TextoSM.Linea - lineaBase(tema.TextoSM)
	contenido := max(lineaBase(tema.TextoXS), lineaBase(tema.TextoSM)) +
		max(bajoXS, bajoSM)
	return 2*espacio2 + contenido + tema.Borde
}

// AltoFranja es la fila de «todo el día»: lo más alto entre el rótulo (que parte en
// líneas dentro de su `w-14`, con `leading-tight`) y las filas de barras con su
// relleno, más el `border-b`. Cero si no hay. En el teléfono, sin fila de días, la ciudad
// de la segunda zona va también aquí: sin ella serían dos ejes de horas sin nombre.
func AltoFranja(d disposicionHoraria) float32 {
	var barras, texto, ciudad float32
	if len(d.franja) > 0 {
		barras = float32(Filas(d.franja))*PasoBarra + 2*RellenoFranja
		texto = float32(len(d.todoElDia))*escalonTight(tema.Texto2XS).Linea + 2*espacio1p5
	}
	if d.telefono && len(d.ciudad) > 0 {
		ciudad = float32(len(d.ciudad))*escalonTight(tema.Texto2XS).Linea + 2*espacio1
	}
	if alto := max(barras, texto, ciudad); alto > 0 {
		return alto + tema.Borde
	}
	return 0
}

// MedidaCabeceraHoraria es el mínimo de la cabecera entera con los días en una línea.
// AltoPara calcula el alto que corresponde a su ancho actual.
func MedidaCabeceraHoraria(d disposicionHoraria) float32 {
	if d.telefono {
		return AltoFranja(d)
	}
	return AltoFilaDias() + AltoFranja(d)
}

type cabeceraHoraria struct {
	widget.BaseWidget
	p        *Pantalla
	d        disposicionHoraria
	renderer *cabeceraHorariaRenderer
}

// recolocar actualiza el desplazamiento de transición sin reconstruir la cabecera.
func (c *cabeceraHoraria) recolocar() {
	if r := c.renderer; r != nil {
		r.Layout(c.Size())
		canvas.Refresh(c)
	}
}

// La consulta de contenedor de TimeGrid apila el nombre y el número bajo 110 px
// por día. Se comprueba también el texto: el idioma no debe invadir la columna
// siguiente aunque su abreviatura ocupe más que la prevista en la web.
func (c *cabeceraHoraria) apilar(ancho float32) bool {
	columna := max(ancho-c.d.eje(), 0) / float32(len(c.d.dias))
	if columna < 110 {
		return true
	}
	nombres := i18n.WeekdaysShort(c.p.locale())
	for _, dia := range c.d.dias {
		nombre := nombres[(int(dia.Weekday())+6)%7]
		texto := ui.MedirVersal(nombre, tema.TextoXS, ui.SemiNegrita) + espacio1p5 +
			ui.Medir(strconv.Itoa(dia.Day()), tema.TextoSM, ui.SemiNegrita).Width
		if texto+2*espacio3+tema.Borde > columna {
			return true
		}
	}
	return false
}

func (c *cabeceraHoraria) altoFila(ancho float32) float32 {
	if c.d.telefono {
		return 0
	}
	contenido := AltoFilaDias() - tema.Borde
	if c.apilar(ancho) {
		contenido = 2*espacio2 + tema.TextoXS.Linea + max(tema.TextoSM.Linea, LadoNumeroDia) + espacio0p5
	}
	return ui.SueloTactil(contenido) + tema.Borde
}

// AltoPara incluye la fila apilada cuando la columna no admite nombre y número juntos.
func (c *cabeceraHoraria) AltoPara(ancho float32) float32 {
	return c.altoFila(ancho) + AltoFranja(c.d)
}

// Reutiliza el reparto de cabecera y cuerpo, declarando el alto para el ancho
// actual: al girar, las columnas y el inicio del cuerpo cambian juntos.
type bajoCabeceraHoraria struct {
	cab     *cabeceraHoraria
	canalon float32
}

func (b *bajoCabeceraHoraria) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return (&arriba{Alto: MedidaCabeceraHoraria(b.cab.d)}).MinSize(objs)
}

func (b *bajoCabeceraHoraria) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	(&arriba{Alto: b.cab.AltoPara(max(t.Width-b.canalon, 0))}).Layout(objs, t)
}

func nuevaCabeceraHoraria(p *Pantalla, d disposicionHoraria) *cabeceraHoraria {
	c := &cabeceraHoraria{p: p, d: d}
	c.ExtendBaseWidget(c)
	return c
}

func (c *cabeceraHoraria) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	velo := canvas.NewRectangle(color.NRGBA{})
	velo.Hide()
	fondoEje := canvas.NewRectangle(color.NRGBA{})
	fondoEje.Hide()
	r := &cabeceraHorariaRenderer{
		c:        c,
		fondo:    canvas.NewRectangle(tema.Color("surface", v)),
		velo:     velo,
		fondoEje: fondoEje,
	}
	c.renderer = r
	r.objetos = []fyne.CanvasObject{r.fondo}
	if !c.d.telefono {
		r.ponerDias(v)
	}
	r.ponerFranja(v)
	// El velo atenúa columnas y barras al cambiar de periodo; fondoEje oculta lo que entra
	// bajo el eje de la izquierda para que el imantado, la ciudad y «Todo el día» queden fijos.
	r.objetos = append(r.objetos, r.velo, r.fondoEje)
	if r.iman != nil {
		r.objetos = append(r.objetos, r.iman)
	}
	if r.semanaIso != nil {
		r.objetos = append(r.objetos, r.semanaIso)
	}
	for _, linea := range c.d.ciudad {
		tx := ui.Texto("", tema.Texto2XS, ui.Normal, tema.Color("text-subtle", v))
		ui.Truncar(tx, linea, tema.Texto2XS, ui.Normal, AnchoEje-2*espacio1p5)
		r.ciudad = append(r.ciudad, tx)
		r.objetos = append(r.objetos, tx)
	}
	for _, tx := range r.rotulo {
		r.objetos = append(r.objetos, tx)
	}
	if r.filete != nil {
		r.objetos = append(r.objetos, r.filete)
	}
	if r.fileteFranja != nil {
		r.objetos = append(r.objetos, r.fileteFranja)
	}
	return r
}

type colDia struct {
	hoy     bool
	finde   bool
	fondo   *canvas.Rectangle
	circulo *canvas.Rectangle
	semana  *ui.Versal
	inicial *ui.Versal
	numero  *canvas.Text
	raya    *canvas.Rectangle // el `border-l`, salvo en la primera
	abre    *abreDia          // la columna como botón que abre su día; nil en el día
}

type cabeceraHorariaRenderer struct {
	c                    *cabeceraHoraria
	fondo                *canvas.Rectangle
	velo, fondoEje       *canvas.Rectangle
	cols                 []*colDia
	iman                 *botonIman
	semanaIso            *canvas.Text   // el número de semana bajo el imantado, si se pide
	ciudad               []*canvas.Text // la de la segunda zona, encima de su eje
	filete, fileteFranja *canvas.Rectangle
	rotulo               []*canvas.Text
	barras               []*barraEvento
	objetos              []fyne.CanvasObject
}

// ponerDias crea la fila de los días, con el imantado en su esquina.
func (r *cabeceraHorariaRenderer) ponerDias(v tema.Variante) {
	c, p, l := r.c, r.c.p, r.c.p.locale()
	nombres, iniciales := i18n.WeekdaysShort(l), i18n.WeekdaysNarrow(l)
	for _, dia := range c.d.dias {
		hoy := p.esHoy(dia)
		finde := esFinDeSemana(dia)
		tintaDia := "text-subtle"
		tintaNum := "text"
		if hoy {
			tintaDia = "primary-text"
			tintaNum = "on-primary"
		}
		col := &colDia{
			hoy:     hoy,
			finde:   finde,
			fondo:   canvas.NewRectangle(color.NRGBA{}),
			circulo: canvas.NewRectangle(color.NRGBA{}),
			semana:  ui.NuevoVersal(nombres[(int(dia.Weekday())+6)%7], tema.TextoXS, ui.SemiNegrita, tema.Color(tintaDia, v)),
			inicial: ui.NuevoVersal(iniciales[(int(dia.Weekday())+6)%7], tema.TextoXS, ui.SemiNegrita, tema.Color(tintaDia, v)),
			numero:  ui.Texto(strconv.Itoa(dia.Day()), tema.TextoSM, ui.SemiNegrita, tema.Color(tintaNum, v)),
			raya:    canvas.NewRectangle(tema.Color("border", v)),
		}
		col.circulo.CornerRadius = LadoNumeroDia / 2
		if hoy {
			col.fondo.FillColor = mezclar(tema.Color("surface", v), tema.Color("selected", v), 0.7)
			col.circulo.FillColor = tema.Color("primary", v)
		} else if finde {
			col.fondo.FillColor = colorFinDeSemana(v)
		}
		r.cols = append(r.cols, col)
		r.objetos = append(r.objetos, col.fondo, col.raya)
		// En la semana, la cabecera de la columna abre ESE día; el día suelto no se abre
		// a sí mismo. Va debajo del nombre y el número: su fondo es el `hover:`.
		if p.AlAbrirDia != nil && len(c.d.dias) > 1 {
			col.abre = nuevoAbreDia(p.rotuloAbrirDia(dia), 0, dia, p.AlAbrirDia)
			r.objetos = append(r.objetos, col.abre)
		}
		r.objetos = append(r.objetos, col.circulo)
		r.objetos = append(r.objetos, col.semana.Objetos()...)
		r.objetos = append(r.objetos, col.inicial.Objetos()...)
		r.objetos = append(r.objetos, col.numero)
	}
	r.iman = nuevoBotonIman(p)
	r.filete = canvas.NewRectangle(tema.Color("border", v))
	// Número de semana ISO bajo el imantado (`numeroSemana` de la web), solo en la semana.
	if p.ajustes().NumeroSemana && p.Vista == VistaSemana && len(c.d.dias) > 0 {
		n := numeroSemana(c.d.dias[0])
		r.semanaIso = ui.Texto(strconv.Itoa(n), tema.Texto2XS, ui.Normal, tema.Color("text-subtle", v))
	}
}

// ponerFranja crea la franja de «todo el día», si la hay.
func (r *cabeceraHorariaRenderer) ponerFranja(v tema.Variante) {
	d, p := r.c.d, r.c.p
	if AltoFranja(d) == 0 {
		return
	}
	for _, linea := range d.todoElDia {
		tx := ui.Texto(linea, tema.Texto2XS, ui.Normal, tema.Color("text-subtle", v))
		r.rotulo = append(r.rotulo, tx)
	}
	for _, t := range d.franja {
		titulo := resumenDe(t.Item, p.t("event.untitled", nil))
		b := nuevaBarraEvento(t, titulo, conRechazo(titulo, t.Item, p.t("guests.status.declined", nil)), p.AlAbrirEvento)
		r.barras = append(r.barras, b)
		r.objetos = append(r.objetos, b)
	}
	r.fileteFranja = canvas.NewRectangle(tema.Color("border", v))
}

// IsClip recorta el desplazamiento horizontal del cambio de periodo (`overflow-x-clip`).
func (r *cabeceraHorariaRenderer) IsClip() {}

func (r *cabeceraHorariaRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, MedidaCabeceraHoraria(r.c.d))
}
func (r *cabeceraHorariaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *cabeceraHorariaRenderer) Destroy() {
	if r.c.renderer == r {
		r.c.renderer = nil
	}
}
func (r *cabeceraHorariaRenderer) Refresh() { canvas.Refresh(r.c) }

func (r *cabeceraHorariaRenderer) Layout(t fyne.Size) {
	r.fondo.Resize(t)
	fila, alto := r.c.altoFila(t.Width), AltoFranja(r.c.d)
	eje := r.c.d.eje()
	dx := r.c.p.transHorario.dx()
	// La ciudad de la otra zona, abajo de su columna, donde empiezan sus horas.
	pie := fila
	if r.c.d.telefono {
		pie = alto
	}
	e := escalonTight(tema.Texto2XS)
	for i, tx := range r.ciudad {
		w := ui.Medir(tx.Text, tema.Texto2XS, ui.Normal).Width
		ui.ColocarTexto(tx, e, AnchoEje-espacio1p5-w, pie-tema.Borde-espacio1-float32(len(r.ciudad)-i)*e.Linea)
	}
	if !r.c.d.telefono {
		r.colocarFilaDias(t, fila, dx)
	}
	if r.fileteFranja != nil {
		for i, tx := range r.rotulo {
			w := ui.Medir(tx.Text, tema.Texto2XS, ui.Normal).Width
			ui.ColocarTexto(tx, e, eje-espacio1p5-w, fila+espacio1p5+float32(i)*e.Linea)
		}
		for _, b := range r.barras {
			colocarBarra(b, b.t, eje+dx, fila+RellenoFranja+float32(b.t.Fila)*PasoBarra, max(t.Width-eje, 0), len(r.c.d.dias))
		}
		r.fileteFranja.Move(fyne.NewPos(0, fila+alto-tema.Borde))
		r.fileteFranja.Resize(fyne.NewSize(t.Width, tema.Borde))
	}
	if alfa := r.c.p.transHorario.alfaVelo(); alfa > 0 {
		sup := tema.Color("surface", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
		r.fondoEje.FillColor = sup
		r.fondoEje.Move(fyne.NewPos(0, 0))
		r.fondoEje.Resize(fyne.NewSize(eje, t.Height))
		r.fondoEje.Show()
		r.velo.FillColor = colorConAlfa(sup, alfa)
		r.velo.Move(fyne.NewPos(eje, 0))
		r.velo.Resize(fyne.NewSize(max(t.Width-eje, 0), t.Height))
		r.velo.Show()
	} else {
		r.fondoEje.Hide()
		r.velo.Hide()
	}
}

// colocarFilaDias coloca los días, el imantado de la esquina y el filete de debajo.
func (r *cabeceraHorariaRenderer) colocarFilaDias(t fyne.Size, fila, dx float32) {
	apilar := r.c.apilar(t.Width)
	rejilla := ui.Rejilla{Fijas: len(r.cols)}
	eje := r.c.d.eje()
	util := max(t.Width-eje, 0)
	ancho := rejilla.AnchoColumna(util)
	for i, col := range r.cols {
		x := eje + rejilla.X(util, i) + dx
		col.fondo.Move(fyne.NewPos(x, 0))
		col.fondo.Resize(fyne.NewSize(ancho, fila-tema.Borde))
		col.raya.Hidden = i == 0
		col.raya.Move(fyne.NewPos(x, 0))
		col.raya.Resize(fyne.NewSize(tema.Borde, fila-tema.Borde))
		if col.abre != nil {
			col.abre.Move(fyne.NewPos(x, 0))
			col.abre.Resize(fyne.NewSize(ancho, fila-tema.Borde))
		}
		r.colocarDia(col, x, ancho, fila-tema.Borde, apilar)
	}
	m := r.iman.MinSize()
	altoEsquina := m.Height
	if r.semanaIso != nil {
		altoEsquina += r.semanaIso.MinSize().Height
	}
	y := (fila - tema.Borde - altoEsquina) / 2
	r.iman.Move(fyne.NewPos(eje-AnchoEje+(AnchoEje-m.Width)/2, y))
	r.iman.Resize(m)
	if r.semanaIso != nil {
		n := r.semanaIso.MinSize()
		r.semanaIso.Move(fyne.NewPos(eje-AnchoEje+(AnchoEje-n.Width)/2, y+m.Height))
		r.semanaIso.Resize(n)
	}
	r.filete.Move(fyne.NewPos(0, fila-tema.Borde))
	r.filete.Resize(fyne.NewSize(t.Width, tema.Borde))
}

func (r *cabeceraHorariaRenderer) colocarDia(col *colDia, x, ancho, altoFila float32, apilar bool) {
	inicial := apilar && (ancho < 84 || col.semana.Ancho()+2*espacio0p5+tema.Borde > ancho)
	col.semana.Ver(!inicial)
	col.inicial.Ver(inicial)
	semana := col.semana
	if inicial {
		semana = col.inicial
	}
	numW := ui.Medir(col.numero.Text, tema.TextoSM, ui.SemiNegrita).Width
	if apilar {
		semana.Colocar(x+(ancho-semana.Ancho())/2, espacio2)
		yCirc := espacio2 + tema.TextoXS.Linea + espacio0p5
		col.circulo.Hidden = !col.hoy
		col.circulo.Move(fyne.NewPos(x+(ancho-LadoNumeroDia)/2, yCirc))
		col.circulo.Resize(fyne.NewSize(LadoNumeroDia, LadoNumeroDia))
		ui.ColocarTexto(col.numero, tema.TextoSM, x+(ancho-numW)/2, yCirc+(LadoNumeroDia-tema.TextoSM.Linea)/2)
		return
	}
	tx := x + espacio3
	if !col.raya.Hidden {
		tx += tema.Borde
	}
	col.circulo.Hidden = !col.hoy
	if col.hoy {
		yCirc := (altoFila - LadoNumeroDia) / 2
		semana.Colocar(tx, (altoFila-tema.TextoXS.Linea)/2)
		tx += semana.Ancho() + espacio1p5
		col.circulo.Move(fyne.NewPos(tx, yCirc))
		col.circulo.Resize(fyne.NewSize(LadoNumeroDia, LadoNumeroDia))
		ui.ColocarTexto(col.numero, tema.TextoSM, tx+(LadoNumeroDia-numW)/2, yCirc+(LadoNumeroDia-tema.TextoSM.Linea)/2)
		return
	}
	bXS, bSM := lineaBase(tema.TextoXS), lineaBase(tema.TextoSM)
	base := max(bXS, bSM)
	semana.Colocar(tx, espacio2+base-bXS)
	tx += semana.Ancho() + espacio1p5
	ui.ColocarTexto(col.numero, tema.TextoSM, tx, espacio2+base-bSM)
}

// botonIman es el conmutador de imantado de la esquina: «15 min» ↔ «30 min».
//
//	sytue-meta-dense rounded px-1.5 py-0.5 font-medium tabular-nums
//	hover:text-text hover:bg-bg-subtle
type botonIman struct {
	widget.BaseWidget
	p *Pantalla
	// titulo es `grid.snapTitle`: «15 min» a secas no dice de qué son.
	titulo alPasar

	encima, enfocado bool
}

var (
	_ fyne.Tappable     = (*botonIman)(nil)
	_ fyne.Focusable    = (*botonIman)(nil)
	_ desktop.Hoverable = (*botonIman)(nil)
)

func nuevoBotonIman(p *Pantalla) *botonIman {
	b := &botonIman{p: p, titulo: alPasar{Abajo: true}}
	b.ExtendBaseWidget(b)
	return b
}

func (b *botonIman) rotulo() string {
	return b.p.t("grid.snapValue", i18n.Vars{"count": b.p.paso()})
}

// Tapped alterna 15 ↔ 30. Solo cambia cómo se imanta el arrastre siguiente.
func (b *botonIman) Tapped(*fyne.PointEvent) {
	b.titulo.cerrar()
	if b.p.paso() == PasoIman {
		b.p.pasoIman = PasoIman30
	} else {
		b.p.pasoIman = PasoIman
	}
	b.Refresh()
}

func (b *botonIman) FocusGained()                   { b.enfocado = true; b.Refresh() }
func (b *botonIman) FocusLost()                     { b.enfocado = false; b.Refresh() }
func (b *botonIman) TypedRune(rune)                 {}
func (b *botonIman) TypedKey(e *fyne.KeyEvent)      { pulsarConTecla(b, e, func() { b.Tapped(nil) }) }
func (b *botonIman) MouseIn(*desktop.MouseEvent)    { b.encima = true; b.Refresh() }
func (b *botonIman) MouseMoved(*desktop.MouseEvent) {}
func (b *botonIman) MouseOut()                      { b.encima = false; b.Refresh() }

// AccessibilityLabel es `grid.snapAria`: dice el paso y que se cambia pulsando.
func (b *botonIman) AccessibilityLabel() string {
	return b.p.t("grid.snapAria", i18n.Vars{"count": b.p.paso()})
}
func (b *botonIman) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

// MinSize: el rótulo con su `px-1.5 py-0.5` y el suelo compartido para el dedo.
func (b *botonIman) MinSize() fyne.Size {
	return fyne.NewSize(ui.SueloTactil(ui.Medir(b.rotulo(), tema.Texto2XS, ui.Medio).Width+2*espacio1p5),
		ui.SueloTactil(tema.Texto2XS.Linea+2*espacio0p5))
}

func (b *botonIman) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &botonImanRenderer{
		b:     b,
		fondo: canvas.NewRectangle(color.NRGBA{}),
		texto: ui.Texto(b.rotulo(), tema.Texto2XS, ui.Medio, tema.Color("text-subtle", v)),
		aro:   ui.NuevoAro(tema.Espacio(1), 0, v),
	}
	r.fondo.CornerRadius = tema.Espacio(1) // `rounded`: 0,25rem
	r.objetos = r.aro.Antes(r.fondo, r.texto)
	r.Refresh()
	return r
}

type botonImanRenderer struct {
	b       *botonIman
	fondo   *canvas.Rectangle
	texto   *canvas.Text
	aro     *ui.Aro
	objetos []fyne.CanvasObject
}

func (r *botonImanRenderer) MinSize() fyne.Size           { return r.b.MinSize() }
func (r *botonImanRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *botonImanRenderer) Destroy()                     {}

func (r *botonImanRenderer) Layout(t fyne.Size) {
	r.fondo.Resize(t)
	ancho := ui.Medir(r.texto.Text, tema.Texto2XS, ui.Medio).Width
	ui.ColocarTexto(r.texto, tema.Texto2XS, (t.Width-ancho)/2, (t.Height-tema.Texto2XS.Linea)/2)
	r.aro.Colocar(t)
}

func (r *botonImanRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.texto.Text = r.b.rotulo()
	r.fondo.FillColor = color.NRGBA{}
	r.texto.Color = tema.Color("text-subtle", v)
	if r.b.encima {
		r.fondo.FillColor = tema.Color("bg-subtle", v)
		r.texto.Color = tema.Color("text", v)
	}
	r.fondo.Refresh()
	r.texto.Refresh()
	r.aro.Ver(r.b.enfocado)
	r.objetos = r.b.titulo.poner(r.objetos, r.b.encima, r.b.p.t("grid.snapTitle", i18n.Vars{"count": r.b.p.paso()}), r.b.Size())
}

// ---- El cuerpo: eje, columnas, bloques y arrastre ----

// Los tres gestos de la rejilla.
const (
	gestoCrear = iota + 1
	gestoMover
	gestoEstirar
)

// arrastre es el `Drag` de TimeGrid: lo que se está pintando mientras se arrastra.
type arrastre struct {
	gesto int
	dia   int
	// Crear: el minuto donde se empezó y el de ahora.
	ancla, actual int
	// Mover y estirar: el evento, su columna de solape y su intervalo en curso.
	o         Ocurrencia
	desde     int
	duracion  int // mover
	hasta     int // estirar
	agarre    float64
	col, cols int
	movido    bool
	// bloque es el que se agarró: ancla la vista rápida si fue un clic sin mover.
	bloque *bloqueHorario
}

// Fantasma es el bloque que se queda donde se soltó mientras se guarda (`pending`): sin
// él, el bloque volvería a su sitio viejo hasta que llega la recarga.
type Fantasma struct {
	Ocurrencia
	Dia                     time.Time
	Desde, Hasta, Col, Cols int
}

type cuerpoHorario struct {
	widget.BaseWidget
	p *Pantalla
	d disposicionHoraria

	arr       *arrastre
	cancelado bool
	// ahora es el minuto de la línea roja; lo mueve el reloj de la App.
	ahora int
	// renderer es donde viven los bloques ya colocados, para saber cuál se pulsó.
	renderer *cuerpoRenderer
	// arrastrable es el envoltorio de escritorio, si lo hay.
	arrastrable *cuerpoArrastrable
	// propio es el widget externo colgado en el árbol (cuerpoHorario, cuerpoArrastrable o
	// cuerpoDeslizable), para que recolocar refresque el objeto real sin reconstruirlo.
	propio fyne.CanvasObject
}

// recolocar actualiza el desplazamiento de transición sin reconstruir el cuerpo.
func (c *cuerpoHorario) recolocar() {
	if r := c.renderer; r != nil {
		r.Layout(c.Size())
		if c.propio != nil {
			canvas.Refresh(c.propio)
		} else {
			canvas.Refresh(c)
		}
	}
}

// cuerpoArrastrable es el cuerpo en ESCRITORIO: además de pulsarse, se arrastra. En un
// teléfono deslizar tiene que DESPLAZAR la rejilla —es lo que hace el navegador, que se
// queda el gesto y manda `pointercancel`—, así que allí el cuerpo no es arrastrable. El día
// del teléfono sí recibe el dedo, pero para pasar de día (`cuerpoDeslizable`).
type cuerpoArrastrable struct{ cuerpoHorario }

var (
	_ fyne.Tappable  = (*cuerpoHorario)(nil)
	_ fyne.Draggable = (*cuerpoArrastrable)(nil)
)

func nuevoCuerpoHorario(p *Pantalla, d disposicionHoraria) fyne.CanvasObject {
	ahora := p.minutoActual()
	if ui.EsTactil() && d.telefono {
		c := &cuerpoDeslizable{cuerpoHorario: cuerpoHorario{p: p, d: d, ahora: ahora}}
		c.propio = c
		c.ExtendBaseWidget(c)
		p.cuerpoHorario, p.gestoHoras = &c.cuerpoHorario, &c.gesto
		return c
	}
	if ui.EsTactil() {
		c := &cuerpoHorario{p: p, d: d, ahora: ahora}
		c.propio = c
		c.ExtendBaseWidget(c)
		p.cuerpoHorario = c
		return c
	}
	c := &cuerpoArrastrable{cuerpoHorario{p: p, d: d, ahora: ahora}}
	c.arrastrable = c
	c.propio = c
	c.ExtendBaseWidget(c)
	p.cuerpoHorario = &c.cuerpoHorario
	return c
}

// MinSize: el día entero de alto.
func (c *cuerpoHorario) MinSize() fyne.Size { return fyne.NewSize(0, AltoDiaHorario) }

// geometria son el ancho de la región de columnas y el de cada columna.
func (c *cuerpoHorario) geometria() (rejilla ui.Rejilla, util, ancho float32) {
	rejilla = ui.Rejilla{Fijas: len(c.d.dias)}
	util = max(c.Size().Width-c.d.eje(), 0)
	return rejilla, util, rejilla.AnchoColumna(util)
}

// localizar es `locate`: la columna de día y el minuto crudo de un punto del cuerpo.
func (c *cuerpoHorario) localizar(p fyne.Position) (dia int, minuto float64) {
	_, util, _ := c.geometria()
	n := len(c.d.dias)
	dia = int(math.Floor(float64((p.X - c.d.eje()) / (util / float32(n)))))
	return max(0, min(n-1, dia)), float64(p.Y / PxPorMinuto)
}

// Tapped es el clic sin arrastre en una columna vacía: un evento de una hora que
// empieza en el cuarto (o la media) más cercano.
func (c *cuerpoHorario) Tapped(e *fyne.PointEvent) {
	if e.Position.X < c.d.eje() {
		return
	}
	dia, m := c.localizar(e.Position)
	c.crearDesde(dia, Imantar(m, c.p.paso()), e.AbsolutePosition)
}

// crearDesde pide crear en ese hueco, con la duración de los ajustes.
func (c *cuerpoHorario) crearDesde(dia, lo int, pos fyne.Position) {
	if c.p.AlCrearRango == nil {
		return
	}
	loc := c.p.zona()
	c.p.ancla = &anclaHueco{pos: pos}
	c.p.AlCrearRango(alMinuto(c.d.dias[dia], lo, loc), alMinuto(c.d.dias[dia], min(MinutosDia, lo+c.p.ajustes().Duracion), loc))
}

// bloqueEn es el bloque visible bajo un punto del cuerpo, si lo hay.
func (c *cuerpoHorario) bloqueEn(p fyne.Position) (*bloqueHorario, bool) {
	r := c.renderer
	if r == nil {
		return nil, false
	}
	for _, b := range slices.Backward(r.bloques) {
		if b.Hidden {
			continue
		}
		bp, bs := b.Position(), b.Size()
		if p.X >= bp.X && p.X < bp.X+bs.Width && p.Y >= bp.Y && p.Y < bp.Y+bs.Height {
			return b, true
		}
	}
	return nil, false
}

// Dragged empieza o sigue un gesto. El primero decide cuál por dónde se PULSÓ —el punto
// de ahora menos lo arrastrado—: un bloque editable se mueve, su asa lo estira, y todo
// lo demás (también un bloque de solo lectura, como en la web) crea.
func (c *cuerpoArrastrable) Dragged(e *fyne.DragEvent) {
	if c.cancelado {
		return
	}
	p := c.p
	if c.arr == nil {
		ini := e.Position.Subtract(e.Dragged)
		if ini.X < c.d.eje() {
			return
		}
		dia, m := c.localizar(ini)
		c.arr = &arrastre{gesto: gestoCrear, dia: dia}
		if b, ok := c.bloqueEn(ini); ok && !b.bl.Item.SoloLectura {
			b.alPasar.cerrar()
			a := &arrastre{dia: b.dia, o: b.bl.Item, desde: b.bl.Desde, col: b.bl.Col, cols: b.bl.Cols, bloque: b}
			if b.Size().Height >= AltoConAsa && ini.Y >= b.Position().Y+b.Size().Height-AltoAsa {
				a.gesto, a.hasta = gestoEstirar, b.bl.Hasta
			} else {
				a.gesto, a.duracion, a.agarre = gestoMover, b.bl.Hasta-b.bl.Desde, m-float64(b.bl.Desde)
			}
			c.arr = a
		} else {
			c.arr.ancla = Imantar(m, p.paso())
			c.arr.actual = c.arr.ancla
		}
	}
	dia, m := c.localizar(e.Position)
	a := c.arr
	switch a.gesto {
	case gestoCrear:
		a.actual = Imantar(m, p.paso())
	case gestoMover:
		a.dia, a.movido = dia, true
		a.desde = max(0, min(MinutosDia-MinutosMinimos, Imantar(m-a.agarre, p.paso())))
	case gestoEstirar:
		a.hasta = min(MinutosDia, max(a.desde+MinutosMinimos, Imantar(m, p.paso())))
	}
	c.Refresh()
}

// DragEnd es `onRegionUp`: crea con el rango pintado, o guarda lo movido.
func (c *cuerpoArrastrable) DragEnd() {
	if c.cancelado {
		c.cancelado = false
		return
	}
	a := c.arr
	c.arr = nil
	if a == nil {
		return
	}
	p, loc := c.p, c.p.zona()
	dia := c.d.dias[a.dia]
	switch a.gesto {
	case gestoCrear:
		lo, hi := min(a.ancla, a.actual), max(a.ancla, a.actual)
		if hi-lo < p.paso() {
			hi = min(MinutosDia, lo+p.ajustes().Duracion) // clic sin arrastre: la duración de los ajustes
		}
		c.Refresh()
		if p.AlCrearRango != nil {
			if c.renderer != nil {
				p.anclarEn(c.renderer.borrador)
			}
			p.AlCrearRango(alMinuto(dia, lo, loc), alMinuto(dia, hi, loc))
		}
		return
	case gestoMover:
		if !a.movido {
			c.Refresh()
			if p.AlAbrirEvento != nil {
				p.AlAbrirEvento(a.o, a.bloque)
			}
			return
		}
		a.hasta = a.desde + a.duracion
	}
	p.pendiente = &Fantasma{Ocurrencia: a.o, Dia: dia, Desde: a.desde, Hasta: a.hasta, Col: a.col, Cols: a.cols}
	c.Refresh()
	if p.AlMoverEvento != nil {
		p.AlMoverEvento(a.o, alMinuto(dia, a.desde, loc), alMinuto(dia, a.hasta, loc))
	}
}

// CancelarArrastre retira el rango o evento provisional sin crear ni guardar nada.
func (c *cuerpoArrastrable) CancelarArrastre() {
	if c.arr == nil {
		return
	}
	c.arr, c.cancelado = nil, true
	c.Refresh()
}

func (c *cuerpoHorario) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	velo := canvas.NewRectangle(color.NRGBA{})
	velo.Hide()
	fondoEje := canvas.NewRectangle(color.NRGBA{})
	fondoEje.Hide()
	r := &cuerpoRenderer{c: c, velo: velo, fondoEje: fondoEje}
	// El segundo eje se calcula sobre hoy si está a la vista: el cambio de hora de las dos
	// zonas no cae el mismo día, y lo que importa es qué hora es allí ahora.
	diaDeZona := c.d.dias[max(0, slices.IndexFunc(c.d.dias, c.p.esHoy))]
	for h := 1; h < 24; h++ {
		r.horas = append(r.horas, nuevaHoraDelEje(horaEje(c.p.locale(), h), v))
		if c.d.zona != nil {
			alli := alMinuto(diaDeZona, h*60, c.p.zona()).In(c.d.zona)
			r.horasZona = append(r.horasZona, nuevaHoraDelEje(horaEjeZona(c.p.locale(), alli), v))
		}
	}
	for _, dia := range c.d.dias {
		var fc color.NRGBA
		switch {
		case c.p.esHoy(dia):
			fc = colorColumnaHoy(v)
		case esFinDeSemana(dia):
			fc = colorFinDeSemana(v)
		}
		r.fondosCol = append(r.fondosCol, canvas.NewRectangle(fc))
	}
	for range 24 {
		r.lineas = append(r.lineas, canvas.NewRectangle(tema.Color("border", v)))
		r.medias = append(r.medias, canvas.NewRectangle(colorMediaHora(v)))
	}
	// Fuera de la jornada de los ajustes, las horas se atenúan (`data-fuera-de-jornada`
	// de la web): solo se lee qué horas son de trabajo, el clic es el mismo.
	if aj := c.p.ajustes(); aj.InicioLaboral > 0 {
		r.antes = canvas.NewRectangle(colorFueraDeJornada(v))
	}
	if aj := c.p.ajustes(); aj.FinLaboral < 24 {
		r.despues = canvas.NewRectangle(colorFueraDeJornada(v))
	}
	for range len(c.d.dias) - 1 {
		r.rayas = append(r.rayas, canvas.NewRectangle(tema.Color("border", v)))
	}
	sinTitulo := c.p.t("event.untitled", nil)
	for i, bl := range c.d.bloques {
		for _, b := range bl {
			bh := nuevoBloqueHorario(c.p, b, i, sinTitulo)
			bh.enTelefono = c.d.telefono
			r.bloques = append(r.bloques, bh)
		}
	}
	r.fantasma = nuevoBloqueFantasma()
	r.borrador = nuevoBorrador()
	r.puntoAro = canvas.NewRectangle(tema.Color("surface", v))
	r.puntoAro.CornerRadius = 6
	r.punto = canvas.NewRectangle(tema.Color("danger", v))
	r.punto.CornerRadius = 4
	r.linea = canvas.NewRectangle(tema.Color("danger", v))
	r.horaAhoraFondo = canvas.NewRectangle(tema.Color("danger", v))
	r.horaAhoraTexto = ui.Texto("", tema.Texto2XS, ui.SemiNegrita, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	r.rehacer()
	return r
}

func esFinDeSemana(d time.Time) bool {
	return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday
}

// colorColumnaHoy es `.sytue-cal-today-col`: un tinte mínimo del primario sobre la superficie.
func colorColumnaHoy(v tema.Variante) color.NRGBA {
	p := float32(0.032)
	if v == tema.Oscuro {
		p = 0.06
	}
	return mezclar(tema.Color("surface", v), tema.Color("primary", v), p)
}

// colorFinDeSemana es `.sytue-cal-weekend-col`: `bg-subtle` al 55 % sobre la superficie.
func colorFinDeSemana(v tema.Variante) color.NRGBA {
	return mezclar(tema.Color("surface", v), tema.Color("bg-subtle", v), 0.55)
}

// colorMediaHora es la guía tenue de media hora (`border` al 42 % sobre `surface`).
func colorMediaHora(v tema.Variante) color.NRGBA {
	return mezclar(tema.Color("surface", v), tema.Color("border", v), 0.42)
}

// colorFueraDeJornada es `bg-bg-subtle/50`.
func colorFueraDeJornada(v tema.Variante) color.NRGBA {
	c := tema.Color("bg-subtle", v)
	c.A = uint8(float32(c.A)*0.5 + 0.5)
	return c
}

type cuerpoRenderer struct {
	c              *cuerpoHorario
	fondosCol      []*canvas.Rectangle // tintes de hoy y fin de semana
	horas          []horaDelEje
	horasZona      []horaDelEje        // las de la segunda zona; vacío sin ella
	lineas         []*canvas.Rectangle // una por hora, a lo ancho de la región
	medias         []*canvas.Rectangle // guías tenues de media hora
	rayas          []*canvas.Rectangle // el `border-l` de cada columna menos la primera
	bloques        []*bloqueHorario
	fantasma       *bloqueFantasma
	borrador       *borrador
	puntoAro       *canvas.Rectangle
	punto          *canvas.Rectangle
	linea          *canvas.Rectangle
	velo, fondoEje *canvas.Rectangle
	horaAhoraFondo *canvas.Rectangle
	horaAhoraTexto *canvas.Text
	objetos        []fyne.CanvasObject
	// antes y despues atenúan las horas fuera de la jornada; nil si no hay.
	antes, despues *canvas.Rectangle
}

func (r *cuerpoRenderer) rehacer() {
	r.c.renderer = r
	r.objetos = r.objetos[:0]
	// Debajo de todo: columnas de hoy/finde y horas fuera de jornada.
	for _, f := range r.fondosCol {
		r.objetos = append(r.objetos, f)
	}
	for _, f := range []*canvas.Rectangle{r.antes, r.despues} {
		if f != nil {
			r.objetos = append(r.objetos, f)
		}
	}
	for _, l := range r.medias {
		r.objetos = append(r.objetos, l)
	}
	for _, l := range r.lineas {
		r.objetos = append(r.objetos, l)
	}
	for _, l := range r.rayas {
		r.objetos = append(r.objetos, l)
	}
	for _, b := range r.bloques {
		r.objetos = append(r.objetos, b)
	}
	// Velo sobre la región horaria y máscara sobre el eje izquierdo; encima quedan las
	// horas fijas y la pastilla de la hora actual.
	r.objetos = append(r.objetos, r.fantasma, r.borrador, r.linea, r.puntoAro, r.punto, r.velo, r.fondoEje)
	for _, h := range slices.Concat(r.horas, r.horasZona) {
		for _, t := range h {
			r.objetos = append(r.objetos, t)
		}
	}
	r.objetos = append(r.objetos, r.horaAhoraFondo, r.horaAhoraTexto)
}

func (r *cuerpoRenderer) MinSize() fyne.Size           { return r.c.MinSize() }
func (r *cuerpoRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *cuerpoRenderer) Destroy() {
	if r.c.renderer == r {
		r.c.renderer = nil
	}
}

// colocarFueraDeJornada coloca las franjas atenuadas de antes y después de la jornada.
// Va aparte para que Layout no pase del límite de complejidad del lint.
func (r *cuerpoRenderer) colocarFueraDeJornada(util, alto float32) {
	aj, eje := r.c.p.ajustes(), r.c.d.eje()
	if r.antes != nil {
		r.antes.Move(fyne.NewPos(eje, 0))
		r.antes.Resize(fyne.NewSize(util, float32(aj.InicioLaboral)*HoraPx))
	}
	if r.despues != nil {
		y := float32(aj.FinLaboral) * HoraPx
		r.despues.Move(fyne.NewPos(eje, y))
		r.despues.Resize(fyne.NewSize(util, max(alto-y, 0)))
	}
}

// colocarVelo sitúa el velo de entrada y la máscara del eje izquierdo durante la transición.
func (r *cuerpoRenderer) colocarVelo(eje, util, alto float32) {
	if alfa := r.c.p.transHorario.alfaVelo(); alfa > 0 {
		sup := tema.Color("surface", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
		r.fondoEje.FillColor = sup
		r.fondoEje.Move(fyne.NewPos(0, 0))
		r.fondoEje.Resize(fyne.NewSize(eje, alto))
		r.fondoEje.Show()
		r.velo.FillColor = colorConAlfa(sup, alfa)
		r.velo.Move(fyne.NewPos(eje, 0))
		r.velo.Resize(fyne.NewSize(util, alto))
		r.velo.Show()
		return
	}
	r.fondoEje.Hide()
	r.velo.Hide()
}

// Layout coloca eje, líneas, bloques y lo que se esté arrastrando.
func (r *cuerpoRenderer) Layout(t fyne.Size) {
	c := r.c
	rejilla, util, ancho := c.geometria()
	eje := c.d.eje()
	dx := c.p.transHorario.dx()
	x0 := func(dia int) float32 { return eje + rejilla.X(util, dia) + dx }
	for i, h := range r.horas {
		h.colocar(eje-espacio1p5, float32(i+1)*HoraPx)
	}
	for i, h := range r.horasZona {
		h.colocar(AnchoEje-espacio1p5, float32(i+1)*HoraPx)
	}
	for i, f := range r.fondosCol {
		f.Move(fyne.NewPos(x0(i), 0))
		f.Resize(fyne.NewSize(ancho, t.Height))
	}
	r.colocarFueraDeJornada(util, t.Height)
	for i, l := range r.lineas {
		l.Move(fyne.NewPos(eje, float32(i)*HoraPx))
		l.Resize(fyne.NewSize(util, tema.Borde))
	}
	for i, l := range r.medias {
		l.Move(fyne.NewPos(eje, float32(i)*HoraPx+HoraPx/2))
		l.Resize(fyne.NewSize(util, tema.Borde))
	}
	for i, l := range r.rayas {
		l.Move(fyne.NewPos(x0(i+1), 0))
		l.Resize(fyne.NewSize(tema.Borde, t.Height))
	}

	// El evento que se arrastra o se guarda se esconde en su sitio viejo: se pinta el
	// fantasma en el nuevo. Como en la web, se compara por evento, no por ocurrencia.
	activo := ""
	if c.arr != nil && c.arr.gesto != gestoCrear {
		activo = c.arr.o.Event.ID
	} else if c.p.pendiente != nil {
		activo = c.p.pendiente.Event.ID
	}
	for _, b := range r.bloques {
		b.Hidden = activo != "" && b.bl.Item.Event.ID == activo
		colocarBloque(b, x0(b.dia), ancho, b.bl.Desde, b.bl.Hasta, b.bl.Col, b.bl.Cols)
	}

	loc := c.p.zona()
	r.colocarArrastre(x0, ancho, loc)
	r.colocarHoraActual(t, x0, ancho, loc)
	r.colocarVelo(eje, util, t.Height)
}

func (r *cuerpoRenderer) colocarArrastre(x0 func(int) float32, ancho float32, loc *time.Location) {
	c := r.c
	r.fantasma.Hide()
	r.borrador.Hide()
	switch a := c.arr; {
	case a != nil && a.gesto == gestoCrear:
		lo, hi := min(a.ancla, a.actual), max(a.ancla, a.actual)
		fin := hi
		if hi == lo {
			fin = lo + c.p.ajustes().Duracion
		}
		r.borrador.rotulo = rangoHoras(c.p, c.d.dias[a.dia], lo, fin, loc)
		r.borrador.Show()
		r.borrador.Move(fyne.NewPos(x0(a.dia)+espacio0p5, float32(lo)*PxPorMinuto))
		r.borrador.Resize(fyne.NewSize(max(ancho-2*espacio0p5, 0), float32(max(MinutosMinimos, hi-lo))*PxPorMinuto))
		r.borrador.Refresh()
	case a != nil:
		hasta := a.hasta
		if a.gesto == gestoMover {
			hasta = a.desde + a.duracion
		}
		r.fantasma.poner(resumenDe(a.o, c.p.t("event.untitled", nil)), rangoHoras(c.p, c.d.dias[a.dia], a.desde, hasta, loc), false)
		r.fantasma.Show()
		colocarBloque(r.fantasma, x0(a.dia), ancho, a.desde, hasta, a.col, a.cols)
	case c.p.hueco != nil:
		// El hueco de la creación rápida, pintado mientras se escribe el título.
		for i, dia := range c.d.dias {
			ini := c.p.hueco.inicio.In(loc)
			if !mismoDia(dia, ini) {
				continue
			}
			lo := ini.Hour()*60 + ini.Minute()
			hi := lo + int(c.p.hueco.fin.Sub(ini)/time.Minute)
			r.borrador.rotulo = rangoHoras(c.p, dia, lo, hi, loc)
			r.borrador.Show()
			r.borrador.Move(fyne.NewPos(x0(i)+espacio0p5, float32(lo)*PxPorMinuto))
			r.borrador.Resize(fyne.NewSize(max(ancho-2*espacio0p5, 0), float32(max(MinutosMinimos, hi-lo))*PxPorMinuto))
			r.borrador.Refresh()
		}
	case c.p.pendiente != nil:
		f := c.p.pendiente
		for i, dia := range c.d.dias {
			if mismoDia(dia, f.Dia) {
				r.fantasma.poner(resumenDe(f.Ocurrencia, c.p.t("event.untitled", nil)), rangoHoras(c.p, dia, f.Desde, f.Hasta, loc), true)
				r.fantasma.Show()
				colocarBloque(r.fantasma, x0(i), ancho, f.Desde, f.Hasta, f.Col, f.Cols)
			}
		}
	}
}

func (r *cuerpoRenderer) colocarHoraActual(t fyne.Size, x0 func(int) float32, ancho float32, loc *time.Location) {
	c := r.c
	// La línea de la hora actual y su pastilla viva en el eje, solo con hoy a la vista.
	r.linea.Hide()
	r.punto.Hide()
	r.puntoAro.Hide()
	r.horaAhoraFondo.Hide()
	r.horaAhoraTexto.Hide()
	hayHoy := false
	yAhora := float32(c.ahora) * PxPorMinuto
	for i, dia := range c.d.dias {
		if !c.p.esHoy(dia) {
			continue
		}
		hayHoy = true
		r.linea.Move(fyne.NewPos(x0(i), yAhora))
		r.linea.Resize(fyne.NewSize(ancho, 2))
		r.puntoAro.Move(fyne.NewPos(x0(i)-5, yAhora-5))
		r.puntoAro.Resize(fyne.NewSize(12, 12))
		r.punto.Move(fyne.NewPos(x0(i)-3, yAhora-3))
		r.punto.Resize(fyne.NewSize(8, 8))
		r.linea.Show()
		r.puntoAro.Show()
		r.punto.Show()

		// Con 12 h van solo las cifras: la mitad del día la dice el eje, y entera no cabe.
		etq := cifrasDeHora.FindString(textoHora(c.p.locale(), alMinuto(dia, c.ahora, loc)))
		const padX, padY float32 = 5, 1
		pillH := tema.Texto2XS.Linea + 2*padY
		maxW := AnchoEje - 4
		wTxt := ui.Truncar(r.horaAhoraTexto, etq, tema.Texto2XS, ui.SemiNegrita, max(maxW-2*padX, 0))
		pillW := min(maxW, wTxt+2*padX)
		py := min(max(yAhora-pillH/2, 0), max(t.Height-pillH, 0))
		px := c.d.eje() - 4 - pillW
		r.horaAhoraFondo.CornerRadius = tema.RadioSM // una etiqueta: `rounded-sm` (2026-12-20)
		r.horaAhoraFondo.Move(fyne.NewPos(px, py))
		r.horaAhoraFondo.Resize(fyne.NewSize(pillW, pillH))
		ui.ColocarTexto(r.horaAhoraTexto, tema.Texto2XS, px+(pillW-wTxt)/2, py+padY)
		r.horaAhoraFondo.Show()
		r.horaAhoraTexto.Show()
	}
	for i, h := range r.horas {
		yHora := float32(i+1) * HoraPx
		// Esconder la hora estática si la pastilla de la hora actual la pisaría.
		for _, t := range h {
			t.Hidden = hayHoy && abs32(yHora-yAhora) < 13
		}
	}
}

// colocarBloque es `blockStyle`: arriba por su inicio, alto por su duración (con el
// mínimo de 20 minutos), y a lo ancho su parte de la columna menos 3 px.
func colocarBloque(o fyne.CanvasObject, x, anchoCol float32, desde, hasta, col, cols int) {
	if cols == 0 {
		cols = 1
	}
	o.Move(fyne.NewPos(x+float32(col)/float32(cols)*anchoCol, float32(desde)*PxPorMinuto))
	o.Resize(fyne.NewSize(max(anchoCol/float32(cols)-HuecoBloque, 0), float32(max(MinutosMinimos, hasta-desde))*PxPorMinuto))
}

// rangoHoras es `rangeLabel`: «10:00 – 11:30» con la plantilla del catálogo.
func rangoHoras(p *Pantalla, dia time.Time, desde, hasta int, loc *time.Location) string {
	l := p.locale()
	return p.t("when.timeRange", i18n.Vars{
		"start": textoHora(l, alMinuto(dia, desde, loc)),
		"end":   textoHora(l, alMinuto(dia, hasta, loc)),
	})
}

func (r *cuerpoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	for i, f := range r.fondosCol {
		var fc color.NRGBA
		switch {
		case r.c.p.esHoy(r.c.d.dias[i]):
			fc = colorColumnaHoy(v)
		case esFinDeSemana(r.c.d.dias[i]):
			fc = colorFinDeSemana(v)
		}
		f.FillColor = fc
	}
	for _, l := range append(r.lineas, r.rayas...) {
		l.FillColor = tema.Color("border", v)
	}
	for _, l := range r.medias {
		l.FillColor = colorMediaHora(v)
	}
	for _, h := range slices.Concat(r.horas, r.horasZona) {
		for _, t := range h {
			t.Color = tema.Color("text-subtle", v)
		}
	}
	for _, f := range []*canvas.Rectangle{r.antes, r.despues} {
		if f != nil {
			f.FillColor = colorFueraDeJornada(v)
		}
	}
	r.puntoAro.FillColor = tema.Color("surface", v)
	r.punto.FillColor = tema.Color("danger", v)
	r.linea.FillColor = tema.Color("danger", v)
	r.horaAhoraFondo.FillColor = tema.Color("danger", v)
	r.Layout(r.c.Size())
	canvas.Refresh(r.c)
}

// Ahora mueve la línea roja al minuto actual: la llama el reloj de la App cada minuto.
func (c *cuerpoHorario) Ahora() {
	c.ahora = c.p.minutoActual()
	c.Refresh()
}
