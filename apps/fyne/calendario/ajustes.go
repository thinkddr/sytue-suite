// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"encoding/json"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Los ajustes de Calendar (`CalendarSettings.tsx`)
//
// Cómo nace un evento nuevo (duración y recordatorio) y qué enseña el calendario
// (jornada, fines de semana, número de semana). Son de quien mira: la web los deja en
// `localStorage` con su `id` en la clave y aquí van al almacén POR PERSONA de la sesión,
// con el MISMO JSON (apps/calendar/src/lib/preferencias.ts), para que lo guardado se
// lea igual en las dos plataformas.

// ClaveAjustes es la clave del almacén por persona.
const ClaveAjustes = "sytue.calendar.ajustes"

// Ajustes son los de la persona. El valor cero no es válido: `Normalizar` lo vuelve
// los de siempre.
type Ajustes struct {
	// Duracion son los minutos de un evento nuevo creado con un clic.
	Duracion int `json:"duracion"`
	// Recordatorio son los minutos antes del recordatorio por defecto; nil, ninguno.
	Recordatorio *int `json:"recordatorio"` //nolint:tagliatelle // el JSON es el de la web
	// InicioLaboral y FinLaboral son la jornada en horas [inicio, fin).
	InicioLaboral int `json:"inicioLaboral"` //nolint:tagliatelle // el JSON es el de la web
	FinLaboral    int `json:"finLaboral"`    //nolint:tagliatelle // el JSON es el de la web
	// FinesDeSemana: con false, la semana enseña de lunes a viernes.
	FinesDeSemana bool `json:"finesDeSemana"` //nolint:tagliatelle // el JSON es el de la web
	// NumeroSemana pone el número de semana ISO en la cabecera de la semana.
	NumeroSemana bool `json:"numeroSemana"` //nolint:tagliatelle // el JSON es el de la web
	// Rechazados: con false, los eventos a los que he dicho que no salen de la vista.
	Rechazados bool `json:"rechazados"`
	// FormatoHora es «auto» (el del idioma), «24» o «12».
	FormatoHora string `json:"formatoHora"` //nolint:tagliatelle // el JSON es el de la web
	// PrimerDia es el `time.Weekday` en que empieza la semana: 1, 0 o 6.
	PrimerDia int `json:"primerDia"` //nolint:tagliatelle // el JSON es el de la web
	// ZonaExtra es la segunda zona del eje de horas (IANA); vacía, ninguna.
	ZonaExtra string `json:"zonaExtra"` //nolint:tagliatelle // el JSON es el de la web
	// DiasVista son los de la vista de varios días.
	DiasVista int `json:"diasVista"` //nolint:tagliatelle // el JSON es el de la web
	// Calendario es el id del que reciben los eventos nuevos; vacío, el principal. Es de
	// este dispositivo porque el servicio fija `is_default` al crear la cuenta y no deja
	// cambiarlo.
	Calendario string `json:"calendario"`
}

// Duraciones y Recordatorios son lo que se ofrece, como `DURACIONES` y `RECORDATORIOS`.
var (
	Duraciones    = []int{15, 30, 45, 60, 90, 120}
	Recordatorios = []int{0, 5, 10, 15, 30, 60, 1440}
	// DuracionesRapidas son los botones del formulario: las mismas menos las dos horas.
	DuracionesRapidas = []int{15, 30, 45, 60, 90}
	// FormatosHora, PrimerosDias y DiasDeVista son las opciones de Ajustes, en su orden.
	FormatosHora = []string{"auto", "24", "12"}
	PrimerosDias = []int{1, 0, 6}
	DiasDeVista  = []int{2, 3, 4, 5, 6}
)

// maxIDCalendario acota el id guardado: es de un JSON que puede venir roto.
const maxIDCalendario = 200

// AjustesPorDefecto son los de siempre: una hora, sin recordatorio, de 9 a 18, la
// semana entera, sin número y con los rechazados a la vista.
func AjustesPorDefecto() Ajustes {
	return Ajustes{
		Duracion: 60, InicioLaboral: 9, FinLaboral: 18, FinesDeSemana: true, Rechazados: true,
		FormatoHora: "auto", PrimerDia: 1, DiasVista: 3,
	}
}

// ajustesLeidos es lo leído antes de normalizar: los campos que falten se distinguen
// de los puestos a cero o a false.
type ajustesLeidos struct {
	Duracion      *int  `json:"duracion"`
	Recordatorio  *int  `json:"recordatorio"`  //nolint:tagliatelle // el JSON es el de la web
	InicioLaboral *int  `json:"inicioLaboral"` //nolint:tagliatelle // el JSON es el de la web
	FinLaboral    *int  `json:"finLaboral"`    //nolint:tagliatelle // el JSON es el de la web
	FinesDeSemana *bool `json:"finesDeSemana"` //nolint:tagliatelle // el JSON es el de la web
	NumeroSemana  *bool `json:"numeroSemana"`  //nolint:tagliatelle // el JSON es el de la web
	Rechazados    *bool `json:"rechazados"`
	// `any`: un valor de otro tipo no tira el JSON entero, vuelve al de siempre.
	FormatoHora any `json:"formatoHora"` //nolint:tagliatelle // el JSON es el de la web
	PrimerDia   any `json:"primerDia"`   //nolint:tagliatelle // el JSON es el de la web
	ZonaExtra   any `json:"zonaExtra"`   //nolint:tagliatelle // el JSON es el de la web
	DiasVista   any `json:"diasVista"`   //nolint:tagliatelle // el JSON es el de la web
	Calendario  any `json:"calendario"`
}

// LeerAjustes es `normalizarAjustes(JSON.parse(...))`: un campo roto vuelve al valor de
// siempre sin arrastrar a los demás, y una jornada al revés se descarta entera.
func LeerAjustes(texto string) Ajustes {
	a := AjustesPorDefecto()
	var l ajustesLeidos
	if texto == "" || json.Unmarshal([]byte(texto), &l) != nil {
		return a
	}
	if l.Duracion != nil && slices.Contains(Duraciones, *l.Duracion) {
		a.Duracion = *l.Duracion
	}
	if l.Recordatorio != nil && slices.Contains(Recordatorios, *l.Recordatorio) {
		r := *l.Recordatorio
		a.Recordatorio = &r
	}
	ini, fin := a.InicioLaboral, a.FinLaboral
	if l.InicioLaboral != nil && *l.InicioLaboral >= 0 && *l.InicioLaboral <= 23 {
		ini = *l.InicioLaboral
	}
	if l.FinLaboral != nil && *l.FinLaboral >= 1 && *l.FinLaboral <= 24 {
		fin = *l.FinLaboral
	}
	if fin > ini {
		a.InicioLaboral, a.FinLaboral = ini, fin
	}
	if l.FinesDeSemana != nil {
		a.FinesDeSemana = *l.FinesDeSemana
	}
	if l.NumeroSemana != nil {
		a.NumeroSemana = *l.NumeroSemana
	}
	if l.Rechazados != nil {
		a.Rechazados = *l.Rechazados
	}
	l.leerFechas(&a)
	return a
}

// leerFechas son los que cambian cómo se ven la hora y la semana, y el calendario de los
// eventos nuevos.
func (l ajustesLeidos) leerFechas(a *Ajustes) {
	if f, _ := l.FormatoHora.(string); slices.Contains(FormatosHora, f) {
		a.FormatoHora = f
	}
	if n, ok := l.PrimerDia.(float64); ok && slices.Contains(PrimerosDias, int(n)) {
		a.PrimerDia = int(n)
	}
	// Una zona que este equipo no conoce no se puede pintar.
	if z, _ := l.ZonaExtra.(string); z != "" {
		if _, err := time.LoadLocation(z); err == nil {
			a.ZonaExtra = z
		}
	}
	if n, ok := l.DiasVista.(float64); ok && slices.Contains(DiasDeVista, int(n)) {
		a.DiasVista = int(n)
	}
	if c, _ := l.Calendario.(string); len(c) <= maxIDCalendario {
		a.Calendario = c
	}
}

// Texto es el JSON que se guarda, el mismo que escribe la web.
func (a Ajustes) Texto() string {
	datos, _ := json.Marshal(a)
	return string(datos)
}

// ajustes son los de la pantalla; sin poner (valor cero), los de siempre.
func (p *Pantalla) ajustes() Ajustes {
	if p.Ajustes.Duracion == 0 {
		return AjustesPorDefecto()
	}
	return p.Ajustes
}

// restaurarAjustes lee los de quien acaba de entrar.
func (a *App) restaurarAjustes() {
	a.P.Ajustes = AjustesPorDefecto()
	if a.Almacen != nil {
		a.P.Ajustes = LeerAjustes(a.Almacen.Leer(ClaveAjustes))
	}
	ajustarFechas(a.P.Ajustes)
}

// cambiarAjustes guarda los nuevos y repinta: la página sigue abierta con el valor
// puesto y el calendario lo aplica al volver a él.
func (a *App) cambiarAjustes(nuevos Ajustes) {
	a.P.Ajustes = nuevos
	ajustarFechas(nuevos)
	if a.Almacen != nil {
		a.Almacen.Poner(ClaveAjustes, nuevos.Texto())
	}
	a.pintar()
}

// etiquetaDuracion es la de la web: «30 min», «2 h».
func (p *Pantalla) etiquetaDuracion(minutos int) string {
	if minutos%60 == 0 {
		return p.t("settings.durationHours", i18n.Vars{"count": minutos / 60})
	}
	return p.t("settings.durationMinutes", i18n.Vars{"count": minutos})
}

// AnchoPaginaAjustes es el `max-w-5xl` de `SettingsShell`.
const AnchoPaginaAjustes float32 = 64 * tema.Rem

// controlesAjustes son los controles de la página, para las pruebas.
type controlesAjustes struct {
	duracion, recordatorio, inicio, fin *ui.Selector
	calendario, formato, primerDia      *ui.Selector
	zona, dias                          *ui.Selector
	finde, numero, rechazados           *ui.Conmutador
	volver                              *ui.Boton
}

// paginaAjustes es `CalendarSettings`: título, frase y tres secciones en tarjetas, cada
// valor guardado al elegirlo.
func (p *Pantalla) paginaAjustes() fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	aj := p.ajustes()
	poner := func(f func(*Ajustes)) {
		n := aj
		f(&n)
		if p.AlCambiarAjustes != nil {
			p.AlCambiarAjustes(n)
		}
	}
	c := &controlesAjustes{}
	p.controlesAjustes = c

	// Nuevos eventos: duración y recordatorio.
	dur := make([]string, len(Duraciones))
	for i, m := range Duraciones {
		dur[i] = p.etiquetaDuracion(m)
	}
	c.duracion = ui.NuevoSelector(dur, func(i int) { poner(func(n *Ajustes) { n.Duracion = Duraciones[i] }) })
	c.duracion.Elegida = slices.Index(Duraciones, aj.Duracion)
	c.duracion.Rotulo = p.t("settings.duration", nil)

	rec := make([]string, 0, 1+len(Recordatorios))
	rec = append(rec, p.t("settings.reminderNone", nil))
	for _, m := range Recordatorios {
		rec = append(rec, p.EtiquetaRecordatorio(m))
	}
	c.recordatorio = ui.NuevoSelector(rec, func(i int) {
		poner(func(n *Ajustes) {
			n.Recordatorio = nil
			if i > 0 {
				m := Recordatorios[i-1]
				n.Recordatorio = &m
			}
		})
	})
	c.recordatorio.Elegida = 0
	if aj.Recordatorio != nil {
		c.recordatorio.Elegida = slices.Index(Recordatorios, *aj.Recordatorio) + 1
	}
	c.recordatorio.Rotulo = p.t("settings.reminder", nil)

	// Jornada: solo las horas que dejan una jornada al derecho.
	hora := func(h int) string { return horaEje(p.locale(), h) }
	var inicios, fines []string
	for h := 0; h < aj.FinLaboral; h++ {
		inicios = append(inicios, hora(h))
	}
	for h := aj.InicioLaboral + 1; h <= 24; h++ {
		fines = append(fines, hora(h))
	}
	c.inicio = ui.NuevoSelector(inicios, func(i int) { poner(func(n *Ajustes) { n.InicioLaboral = i }) })
	c.inicio.Elegida = aj.InicioLaboral
	c.inicio.Rotulo = p.t("settings.workStart", nil)
	c.fin = ui.NuevoSelector(fines, func(i int) {
		poner(func(n *Ajustes) { n.FinLaboral = aj.InicioLaboral + 1 + i })
	})
	c.fin.Elegida = aj.FinLaboral - aj.InicioLaboral - 1
	c.fin.Rotulo = p.t("settings.workEnd", nil)

	// El calendario de los eventos nuevos. El elegido puede haberse borrado: entonces
	// manda el de la cuenta.
	var escribibles []api.Calendar
	for _, x := range slices.Concat(p.Calendarios, p.Compartidos) {
		if !x.ReadOnly && x.ID != "" {
			escribibles = append(escribibles, x)
		}
	}
	cals := append(make([]string, 0, 1+len(escribibles)), p.t("settings.defaultCalendarAuto", nil))
	for _, x := range escribibles {
		cals = append(cals, x.Title())
	}
	c.calendario = ui.NuevoSelector(cals, func(i int) {
		poner(func(n *Ajustes) {
			n.Calendario = ""
			if i > 0 {
				n.Calendario = escribibles[i-1].ID
			}
		})
	})
	c.calendario.Elegida = slices.IndexFunc(escribibles, func(x api.Calendar) bool { return x.ID == aj.Calendario }) + 1
	c.calendario.Rotulo = p.t("settings.defaultCalendar", nil)
	p.ajustesDeFechas(c, aj, poner)

	// Vista.
	c.finde = ui.NuevoConmutador(p.t("settings.weekends", nil), func(si bool) {
		poner(func(n *Ajustes) { n.FinesDeSemana = si })
	})
	c.finde.Encendido = aj.FinesDeSemana
	c.numero = ui.NuevoConmutador(p.t("settings.weekNumbers", nil), func(si bool) {
		poner(func(n *Ajustes) { n.NumeroSemana = si })
	})
	c.numero.Encendido = aj.NumeroSemana
	c.rechazados = ui.NuevoConmutador(p.t("settings.declined", nil), func(si bool) {
		poner(func(n *Ajustes) { n.Rechazados = si })
	})
	c.rechazados.Encendido = aj.Rechazados

	c.volver = ui.EsAtras(ui.NuevoBoton(p.t("settings.back", nil), func() {
		if p.AlCerrarAjustes != nil {
			p.AlCerrarAjustes()
		}
	}).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.ChevronIzquierda, iconos.TallaSM))

	campo := func(clave string, s *ui.Selector) fyne.CanvasObject {
		return ui.EnColumna(tema.Espacio(1.5),
			ui.NuevoRotulo(p.t(clave, nil), tema.TextoSM, ui.SemiNegrita, "text"), s)
	}
	snug := tema.Escalon{Tam: tema.TextoSM.Tam, Linea: 1.625 * tema.TextoSM.Tam}
	seccion := func(titulo, desc string, cuerpo fyne.CanvasObject) fyne.CanvasObject {
		return ui.NuevaTarjeta("", ui.EnColumna(tema.Espacio(4),
			ui.EnColumna(tema.Espacio(1),
				ui.NuevoParrafo(p.t(titulo, nil), ui.EscalonTitulo(4), ui.PesoTitulo(4), "text", v),
				ui.NuevoParrafo(p.t(desc, nil), snug, ui.Normal, "text-muted", v)),
			cuerpo))
	}
	relajado := tema.Escalon{Tam: tema.TextoBase.Tam, Linea: 1.625 * tema.TextoBase.Tam}
	ventana := func() float32 { return p.Ventana }
	cabecera := container.New(&cabeceraAjustesCal{ventana: ventana},
		ui.EnColumna(tema.Espacio(1.5),
			ui.NuevoParrafo(p.t("settings.title", nil), ui.EscalonTitulo(2), ui.PesoTitulo(2), "text", v),
			ui.NuevoParrafo(p.t("settings.description", nil), relajado, ui.Normal, "text-muted", v)),
		c.volver)
	columnas := &columnasAjustes{ventana: ventana}
	pagina := ui.EnColumna(tema.Espacio(6),
		cabecera,
		seccion("settings.eventsTitle", "settings.eventsDescription",
			container.New(columnas, campo("settings.duration", c.duracion), campo("settings.reminder", c.recordatorio),
				campo("settings.defaultCalendar", c.calendario))),
		seccion("settings.workTitle", "settings.workDescription",
			container.New(columnas, campo("settings.workStart", c.inicio), campo("settings.workEnd", c.fin))),
		seccion("settings.viewTitle", "settings.viewDescription",
			ui.EnColumna(tema.Espacio(4),
				container.New(columnas, campo("settings.timeFormat", c.formato), campo("settings.firstDay", c.primerDia),
					campo("settings.extraZone", c.zona), campo("settings.daysView", c.dias)),
				ui.EnColumna(tema.Espacio(3), c.finde, c.numero, c.rechazados))),
	)
	marco := container.New(&anchoAcotado{max: AnchoPaginaAjustes, canalon: tema.Espacio(6)}, pagina)
	// Con el hueco del «+» flotante al final, como las vistas: la última tarjeta se baja por
	// encima de él (`ajustesOpen && 'sytue-reserva-flotante'` en CalendarApp.tsx).
	return container.NewStack(canvas.NewRectangle(tema.Color(ui.FondoHoja(), v)), container.NewVScroll(ui.ConReservaFlotante(marco)))
}

// ajustesDeFechas son los selectores de cómo se ven la hora, la semana y la vista de varios
// días.
func (p *Pantalla) ajustesDeFechas(c *controlesAjustes, aj Ajustes, poner func(func(*Ajustes))) {
	c.formato = ui.NuevoSelector([]string{
		p.t("settings.timeFormatAuto", nil), p.t("settings.timeFormat24", nil), p.t("settings.timeFormat12", nil),
	}, func(i int) { poner(func(n *Ajustes) { n.FormatoHora = FormatosHora[i] }) })
	c.formato.Elegida = max(slices.Index(FormatosHora, aj.FormatoHora), 0)
	c.formato.Rotulo = p.t("settings.timeFormat", nil)

	nombres := i18n.WeekdaysLong(p.locale())
	primeros := make([]string, len(PrimerosDias))
	for i, d := range PrimerosDias {
		primeros[i] = nombres[(d+6)%7] // los nombres van de lunes a domingo
	}
	c.primerDia = ui.NuevoSelector(primeros, func(i int) { poner(func(n *Ajustes) { n.PrimerDia = PrimerosDias[i] }) })
	c.primerDia.Elegida = max(slices.Index(PrimerosDias, aj.PrimerDia), 0)
	c.primerDia.Rotulo = p.t("settings.firstDay", nil)

	// La de quien mira no se ofrece: sería el mismo eje dos veces.
	mia := p.nombreZona()
	zonas := slices.DeleteFunc(slices.Clone(i18n.ZonasHorarias()), func(z string) bool { return z == mia })
	rotulos := append(make([]string, 0, 1+len(zonas)), p.t("settings.extraZoneNone", nil))
	for _, z := range zonas {
		rotulos = append(rotulos, i18n.EtiquetaZona(z, p.ahora()))
	}
	c.zona = ui.NuevoSelector(rotulos, func(i int) {
		poner(func(n *Ajustes) {
			n.ZonaExtra = ""
			if i > 0 {
				n.ZonaExtra = zonas[i-1]
			}
		})
	})
	c.zona.Elegida = slices.Index(zonas, aj.ZonaExtra) + 1
	c.zona.Rotulo = p.t("settings.extraZone", nil)

	dias := make([]string, len(DiasDeVista))
	for i, n := range DiasDeVista {
		dias[i] = p.t("findTime.windowDays", i18n.Vars{"count": n})
	}
	c.dias = ui.NuevoSelector(dias, func(i int) { poner(func(n *Ajustes) { n.DiasVista = DiasDeVista[i] }) })
	c.dias.Elegida = max(slices.Index(DiasDeVista, aj.DiasVista), 0)
	c.dias.Rotulo = p.t("settings.daysView", nil)
}

// columnasAjustes es el `grid gap-4 sm:grid-cols-2` de la web: los campos de una
// sección en columnas desde `sm` y, por debajo, uno sobre otro con el mismo `gap-4`. El
// corte mide la VENTANA, como todos los de la hoja; sin medirla aún, se supone ancha. A
// 390 las dos columnas no cabían y la página entera se salía por la derecha.
type columnasAjustes struct{ ventana func() float32 }

var _ fyne.Layout = (*columnasAjustes)(nil)

// HuecoColumnasAjustes es el `gap-4` entre los campos, en las dos direcciones.
var HuecoColumnasAjustes = tema.Espacio(4)

func (l *columnasAjustes) apiladas() bool {
	v := l.ventana()
	return v > 0 && v < ui.CorteSM
}

// columnas son cuántas hay; todos los campos miden lo mismo de alto.
func (l *columnasAjustes) columnas() int {
	if l.apiladas() {
		return 1
	}
	return 2
}

// MinSize no pide ancho: un selector recorta su valor, y el nombre de una zona horaria es
// más largo que un teléfono.
func (l *columnasAjustes) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var h float32
	for _, o := range objs {
		h = max(h, o.MinSize().Height)
	}
	n := l.columnas()
	filas := (len(objs) + n - 1) / n
	return fyne.NewSize(0, float32(filas)*(h+HuecoColumnasAjustes)-HuecoColumnasAjustes)
}

func (l *columnasAjustes) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	n := l.columnas()
	ancho := max((t.Width-float32(n-1)*HuecoColumnasAjustes)/float32(n), 0)
	var alto float32
	for _, o := range objs {
		alto = max(alto, o.MinSize().Height)
	}
	for i, o := range objs {
		o.Move(fyne.NewPos(float32(i%n)*(ancho+HuecoColumnasAjustes), float32(i/n)*(alto+HuecoColumnasAjustes)))
		o.Resize(fyne.NewSize(ancho, alto))
	}
}

// cabeceraAjustesCal es la cabecera de la página: el título y su entrada con «Volver al
// calendario» a la derecha (`gap-4`, como `SettingsShell`) y, por debajo de `sm`, el
// botón debajo del texto. A su derecha, a 390 el título y la entrada se quedaban en
// media pantalla y el botón se salía. objs son el texto y el botón.
type cabeceraAjustesCal struct {
	ventana func() float32
	// ancho es el último que le dieron: el alto del texto depende de él.
	ancho float32
}

var _ fyne.Layout = (*cabeceraAjustesCal)(nil)

func (l *cabeceraAjustesCal) apilada() bool {
	v := l.ventana()
	return v > 0 && v < ui.CorteSM
}

// columnaTexto es el ancho del texto en una cabecera de `ancho`.
func (l *cabeceraAjustesCal) columnaTexto(objs []fyne.CanvasObject, ancho float32) float32 {
	if l.apilada() {
		return ancho
	}
	return max(ancho-objs[1].MinSize().Width-HuecoColumnasAjustes, 0)
}

// AltoCon es lo que mide a ese ancho: la columna de la página lo pregunta así
// (`ui.AltoA`), porque el texto se reparte en más o menos líneas.
func (l *cabeceraAjustesCal) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	texto, boton := ui.AltoA(objs[0], l.columnaTexto(objs, ancho)), objs[1].MinSize().Height
	if l.apilada() {
		return texto + HuecoColumnasAjustes + boton
	}
	return max(texto, boton)
}

func (l *cabeceraAjustesCal) MinSize(objs []fyne.CanvasObject) fyne.Size {
	texto, boton := objs[0].MinSize(), objs[1].MinSize()
	alto := max(texto.Height, boton.Height)
	if l.apilada() {
		alto = texto.Height + HuecoColumnasAjustes + boton.Height
	}
	if l.ancho > 0 {
		alto = l.AltoCon(objs, l.ancho)
	}
	if l.apilada() {
		return fyne.NewSize(max(texto.Width, boton.Width), alto)
	}
	return fyne.NewSize(texto.Width+HuecoColumnasAjustes+boton.Width, alto)
}

func (l *cabeceraAjustesCal) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	l.ancho = t.Width
	col := l.columnaTexto(objs, t.Width)
	alto := ui.AltoA(objs[0], col)
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(col, alto))
	boton := objs[1].MinSize()
	if l.apilada() {
		objs[1].Move(fyne.NewPos(0, alto+HuecoColumnasAjustes))
	} else {
		objs[1].Move(fyne.NewPos(t.Width-boton.Width, 0))
	}
	objs[1].Resize(boton)
}

// anchoAcotado centra su hijo con un ancho máximo y un canalón a los lados y arriba
// (`mx-auto max-w-5xl px-6 py-6`).
type anchoAcotado struct {
	max, canalon float32
}

func (l *anchoAcotado) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[0].MinSize()
	return fyne.NewSize(m.Width+2*l.canalon, m.Height+2*l.canalon)
}

func (l *anchoAcotado) Layout(objs []fyne.CanvasObject, tam fyne.Size) {
	ancho := min(tam.Width-2*l.canalon, l.max)
	x := (tam.Width - ancho) / 2
	objs[0].Move(fyne.NewPos(x, l.canalon))
	objs[0].Resize(fyne.NewSize(ancho, max(objs[0].MinSize().Height, tam.Height-2*l.canalon)))
}
