// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"image/color"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Lo que «Hoy» enseña además del día: la elección de hoy, mañana o la semana, la semana
// cortada por días, «Unirse» a la videollamada y los últimos correos sin leer. Es
// `components/Hoy.tsx` del portal.

// ---- Los días ----

// diaDeAgenda es un día de «Esta semana» con lo suyo.
type diaDeAgenda struct {
	Dia     string // `AAAA-MM-DD`
	Eventos []EventoDeHoy
}

// agendaPorDias es la de la web: la agenda cortada por día, en la zona de `ahora`. Lo que
// empezó antes va en el primero.
func agendaPorDias(eventos []EventoDeHoy, ahora time.Time) []diaDeAgenda {
	hoy := ahora.Format(time.DateOnly)
	var out []diaDeAgenda
	for _, e := range eventos {
		dia := e.Inicio.Format(time.DateOnly) // el escrito, si es de todo el día
		if !e.TodoElDia {
			dia = e.Inicio.In(ahora.Location()).Format(time.DateOnly)
		}
		dia = max(dia, hoy)
		i := slices.IndexFunc(out, func(d diaDeAgenda) bool { return d.Dia == dia })
		if i < 0 {
			i, out = len(out), append(out, diaDeAgenda{Dia: dia})
		}
		out[i].Eventos = append(out[i].Eventos, e)
	}
	slices.SortFunc(out, func(a, b diaDeAgenda) int { return strings.Compare(a.Dia, b.Dia) })
	for i := range out {
		out[i].Eventos = OrdenarEventos(out[i].Eventos)
	}
	return out
}

// rotuloDelDia es «Hoy», «Mañana» o «miércoles, 24 de diciembre».
func (l *Lanzador) rotuloDelDia(dia string) string {
	switch dia {
	case l.Ahora.Format(time.DateOnly):
		return l.T.T("widgets.today", nil)
	case l.Ahora.AddDate(0, 0, 1).Format(time.DateOnly):
		return l.T.T("widgets.tomorrow", nil)
	}
	d, err := time.Parse(time.DateOnly, dia)
	if err != nil {
		return dia
	}
	return inicial(i18n.FormatWeekdayDayMonth(l.T.Locale(), d))
}

// inicial pone en mayúscula la primera letra (`first-letter:uppercase`).
func inicial(s string) string {
	_, n := utf8.DecodeRuneInString(s)
	return strings.ToUpper(s[:n]) + s[n:]
}

// vacioDe es el texto de un alcance sin eventos.
func vacioDe(a api.AlcanceDeAgenda) string {
	switch a {
	case api.AgendaDeManana:
		return "today.empty.manana"
	case api.AgendaDeSemana:
		return "today.empty.semana"
	case api.AgendaDeHoyMismo:
	}
	return "today.noEvents"
}

// ---- La elección del alcance ----

// Medidas de la franja (`border-b px-3 py-2`).
const (
	margenAlcanceX float32 = 3 * 0.25 * tema.Rem
	margenAlcanceY float32 = 2 * 0.25 * tema.Rem
)

// nuevoAlcance es el control de tres segmentos. Se crea UNA vez y no en cada `rehacer`: al
// elegir con las flechas la tarjeta se rehace, y uno nuevo perdería el foco.
func nuevoAlcance(l *Lanzador) *ui.Segmentado {
	t := l.T
	s := ui.NuevoSegmentado(t.T("today.scope", nil), []string{
		t.T("widgets.today", nil), t.T("widgets.tomorrow", nil), t.T("today.scope.semana", nil),
	}, func(i int) {
		if l.AlCambiarAlcance != nil {
			l.AlCambiarAlcance(api.AlcancesDeAgenda[i])
		}
	})
	s.Rejilla = len(api.AlcancesDeAgenda)
	return s
}

// altoAlcance es lo que ocupa la franja con su filete.
func (r *lanzadorRenderer) altoAlcance() float32 {
	return 2*margenAlcanceY + r.alcance.MinSize().Height + tema.Borde
}

func (r *lanzadorRenderer) colocarAlcance(x, y, ancho float32) {
	r.alcance.Move(fyne.NewPos(x+margenAlcanceX, y+margenAlcanceY))
	r.alcance.Resize(fyne.NewSize(max(ancho-2*margenAlcanceX, 0), r.alcance.MinSize().Height))
	ColocarDivisor(r.fileteAlcance, x, y+r.altoAlcance()-tema.Borde, ancho)
}

// ---- La cabecera de un día ----

// filaDia es el nombre del día en la semana (`bg-bg-subtle text-text-muted px-4 py-1.5
// text-xs font-semibold`).
type filaDia struct {
	widget.BaseWidget
	texto string
}

func nuevaFilaDia(texto string) *filaDia {
	f := &filaDia{texto: texto}
	f.ExtendBaseWidget(f)
	return f
}

const altoFilaDia float32 = 1.5 * 0.25 * tema.Rem // `py-1.5`

// AccessibilityLabel y AccessibilityRole: el nombre del día.
func (f *filaDia) AccessibilityLabel() string { return f.texto }

func (f *filaDia) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

func (f *filaDia) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	return &filaDiaRenderer{
		f:     f,
		fondo: canvas.NewRectangle(tema.Color("bg-subtle", v)),
		texto: ui.Texto(f.texto, tema.TextoXS, ui.SemiNegrita, tema.Color("text-muted", v)),
	}
}

type filaDiaRenderer struct {
	f     *filaDia
	fondo *canvas.Rectangle
	texto *canvas.Text
}

func (r *filaDiaRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, 2*altoFilaDia+tema.TextoXS.Linea)
}

func (r *filaDiaRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.fondo, r.texto}
}
func (r *filaDiaRenderer) Destroy() {}
func (r *filaDiaRenderer) Layout(t fyne.Size) {
	r.fondo.Resize(t)
	ui.Truncar(r.texto, r.f.texto, tema.TextoXS, ui.SemiNegrita, max(t.Width-2*MargenEvento, 0))
	ui.ColocarTexto(r.texto, tema.TextoXS, MargenEvento, altoFilaDia)
}

func (r *filaDiaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor, r.texto.Color = tema.Color("bg-subtle", v), tema.Color("text-muted", v)
	r.fondo.Refresh()
	r.texto.Refresh()
}

// ---- «Unirse» ----

// conAlLado pone una acción a la derecha de una fila, FUERA de ella: el botón de
// «Unirse» de un evento y el menú de una fila de «Reciente». La fila se queda el resto.
type conAlLado struct {
	// margen es lo que deja la acción a su derecha; arriba, a cuánto del borde de arriba
	// (negativo, centrada).
	margen, arriba float32
}

// margenMenu es lo que deja a su derecha un botón de icono: con el dedo, nada, que a los 44
// ya les sobra aire alrededor del glifo y con él queda donde con el ratón
// (`mr-2 pointer-coarse:mr-0`).
func margenMenu(raton float32) float32 {
	if ui.EsTactil() {
		return 0
	}
	return raton
}

func (c conAlLado) MinSize(o []fyne.CanvasObject) fyne.Size {
	f, a := o[0].MinSize(), o[1].MinSize()
	return fyne.NewSize(f.Width+a.Width+c.margen, max(f.Height, a.Height))
}

func (c conAlLado) Layout(o []fyne.CanvasObject, t fyne.Size) {
	a := o[1].MinSize()
	y := c.arriba
	if y < 0 || y+a.Height > t.Height {
		y = (t.Height - a.Height) / 2
	}
	o[1].Move(fyne.NewPos(t.Width-c.margen-a.Width, y))
	o[1].Resize(a)
	o[0].Move(fyne.NewPos(0, 0))
	o[0].Resize(fyne.NewSize(max(t.Width-c.margen-a.Width, 0), t.Height))
}

// filaDeEvento es la fila de un evento con «Unirse» a su lado si tiene videollamada y no
// ha terminado.
func (r *lanzadorRenderer) filaDeEvento(v tema.Variante, e EventoDeHoy, marca api.EstadoDeEvento) (*FilaEvento, fyne.CanvasObject) {
	l, t := r.l, r.l.T
	// Cada evento abre ESE evento en Calendar (su día); con Calendar sustituido, la
	// aplicación elegida, como «Ver el calendario».
	ruta := RutaDelEvento(e)
	f := nuevaFilaEvento(v, t, e, l.Ahora, marca, func() { l.abrirProducto("calendar", ruta) })
	href, host := api.EnlaceDeReunion(e.Reunion)
	if href == "" || f.Pasado {
		return f, f
	}
	// A dónde lleva, a la vista: el enlace lo ha podido poner otra persona. Con él, el lugar
	// va detrás, y no quitándole sitio al título.
	donde := rotuloDeHost(host)
	if host == l.hostRooms() {
		host, donde = "Sytue Rooms", "Sytue Rooms"
	}
	f.Nombre += ", " + host
	if f.Donde = donde; f.Lugar != "" {
		f.Donde, f.Lugar = donde+" · "+f.Lugar, ""
	}
	b := ui.NuevoBoton(t.T("today.join", nil), func() {
		if l.AlUnirse != nil {
			l.AlUnirse(href)
		}
	}).Con(ui.Secundario, ui.TallaSM)
	b.Icono, b.TamIcono = iconos.Video, 14
	b.Rotulo = t.T("today.joinAria", i18n.Vars{"title": f.Resumen, "host": host})
	if l.Ancho() < ui.CorteSM {
		return f, container.New(unirseDebajo{f}, f, b)
	}
	return f, container.New(conAlLado{margen: 3 * 0.25 * tema.Rem, arriba: -1}, f, b)
}

// unirseDebajo deja el botón en su línea, bajo el título, que es como va en el teléfono: a
// su lado, el título se quedaba en tres palabras.
type unirseDebajo struct{ f *FilaEvento }

func (unirseDebajo) MinSize(o []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, o[0].MinSize().Height+o[1].MinSize().Height+2*0.25*tema.Rem)
}

func (u unirseDebajo) Layout(o []fyne.CanvasObject, t fyne.Size) {
	alto := o[0].MinSize().Height
	o[0].Move(fyne.NewPos(0, 0))
	o[0].Resize(fyne.NewSize(t.Width, alto))
	o[1].Move(fyne.NewPos(MargenEvento+u.f.anchoHora()+HuecoEvento, alto))
	o[1].Resize(o[1].MinSize())
}

// rotuloDeHost es el host como se enseña. Uno larguísimo se recorta por DELANTE: lo que dice
// de quién es va al final, y recortado por detrás «meet.google.com.malo.example» engañaría.
func rotuloDeHost(host string) string { // es ASCII (EnlaceDeReunion)
	if len(host) > 28 {
		return "…" + host[len(host)-27:]
	}
	return host
}

// hostRooms es el de las salas de esta suite.
func (l *Lanzador) hostRooms() string {
	u, err := url.Parse(api.AppURL(l.Apex, "rooms", "", "/"))
	if err != nil {
		return ""
	}
	return u.Host
}

// AbrirReunion lleva a la videollamada de un evento: una sala de Rooms, a su app; lo
// demás, al navegador.
func (v *Vista) AbrirReunion(enlace string) {
	href, _ := api.EnlaceDeReunion(enlace)
	if v.abrir == nil || href == "" {
		return
	}
	if u, err := url.Parse(href); err == nil {
		if id, ok := api.LeerReunion(v.apex, u); ok {
			// Con su clave, si la lleva: sin ella Rooms se la volvería a pedir a quien ya la tiene.
			_ = api.AbrirEn(v.abrir, v.apex, "rooms", v.org(), api.EnlaceReunion("", id, api.ClaveDeReunion(u)))
			return
		}
	}
	_ = api.AbrirFuera(v.abrir, href)
}

// ---- Los últimos correos ----

// CorreoDeHoy es uno de los últimos sin leer: quién y qué. Es texto de fuera.
type CorreoDeHoy struct{ Hilo, Remitente, Asunto string }

// MaxCorreosDeHoy son los que se enseñan.
const MaxCorreosDeHoy = 3

// filaUltimo es uno de ellos (`flex flex-col py-1.5 pr-4 pl-12 text-sm`).
type filaUltimo struct {
	ui.Pulsable
	remitente, asunto string
	// ultima lleva debajo el `pb-1.5` de la lista.
	ultima bool
}

func nuevaFilaUltimo(t *i18n.Translator, c CorreoDeHoy, alPulsar func()) *filaUltimo {
	f := &filaUltimo{remitente: unaLinea(c.Remitente), asunto: unaLinea(c.Asunto)}
	if f.remitente == "" {
		f.remitente = t.T("today.noSender", nil)
	}
	if f.asunto == "" {
		f.asunto = t.T("today.noSubject", nil)
	}
	f.Nombre, f.AlPulsar = f.remitente+", "+f.asunto, alPulsar
	f.ExtendBaseWidget(f)
	return f
}

// unaLinea deja un texto de fuera en una línea.
func unaLinea(s string) string { return strings.Join(strings.Fields(s), " ") }

// AccessibilityRole: es un enlace a Mail.
func (f *filaUltimo) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleLink }

const altoFilaUltimo float32 = 1.5 * 0.25 * tema.Rem // `py-1.5`

func (f *filaUltimo) fondo(v tema.Variante) color.NRGBA {
	if f.Encima() || f.Enfocado() {
		return tema.Color("bg-subtle", v)
	}
	return color.NRGBA{}
}

func (f *filaUltimo) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &filaUltimoRenderer{
		f:         f,
		fondo:     canvas.NewRectangle(f.fondo(v)),
		aro:       ui.NuevoAro(0, ui.SinHueco, v).Abierto(),
		remitente: ui.Texto(f.remitente, tema.TextoSM, ui.Medio, tema.Color("text", v)),
		asunto:    ui.Texto(f.asunto, tema.TextoSM, ui.Normal, tema.Color("text-muted", v)),
	}
	r.objetos = append(r.aro.Objetos(), r.fondo, r.remitente, r.asunto)
	return r
}

type filaUltimoRenderer struct {
	f                 *filaUltimo
	fondo             *canvas.Rectangle
	aro               *ui.Aro
	remitente, asunto *canvas.Text
	objetos           []fyne.CanvasObject
}

// pie es el `pb-1.5` de la lista, debajo de la última.
func (r *filaUltimoRenderer) pie() float32 {
	if r.f.ultima {
		return altoFilaUltimo
	}
	return 0
}

func (r *filaUltimoRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, 2*altoFilaUltimo+2*tema.TextoSM.Linea+r.pie())
}
func (r *filaUltimoRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *filaUltimoRenderer) Destroy()                     {}

// Layout deja el texto a la altura del de la línea de arriba, tras la marca de Mail.
func (r *filaUltimoRenderer) Layout(t fyne.Size) {
	t.Height -= r.pie()
	r.aro.Colocar(t)
	r.fondo.Resize(t)
	x := MargenEvento + iconos.MarcaXS + HuecoEvento
	cabe := max(t.Width-x-MargenEvento, 0)
	ui.Truncar(r.remitente, r.f.remitente, tema.TextoSM, ui.Medio, cabe)
	ui.ColocarTexto(r.remitente, tema.TextoSM, x, altoFilaUltimo)
	ui.Truncar(r.asunto, r.f.asunto, tema.TextoSM, ui.Normal, cabe)
	ui.ColocarTexto(r.asunto, tema.TextoSM, x, altoFilaUltimo+tema.TextoSM.Linea)
}

func (r *filaUltimoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = r.f.fondo(v)
	r.fondo.Refresh()
	r.aro.Pintar(v)
	r.aro.Ver(r.f.Enfocado())
	r.remitente.Color, r.asunto.Color = tema.Color("text", v), tema.Color("text-muted", v)
	r.remitente.Refresh()
	r.asunto.Refresh()
}
