// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"image/color"
	"net/url"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Las dos filas de la tarjeta «Hoy» y el enlace de acción de una cabecera de sección.

// ---- Fila de evento ----

// Medidas de la fila de evento (`grid grid-cols-subgrid items-baseline gap-x-3 px-4 py-2`):
//
//	hora     `min-w-12 whitespace-nowrap`, `text-xs tabular-nums`
//	resumen  `text-sm truncate`
//	alto     `py-2` + una línea de `text-sm`
//
// La hora es una COLUMNA de la lista (`grid-cols-[max-content_minmax(0,1fr)]` y
// `subgrid` en cada fila): mide lo que su rótulo más ancho, con el suelo de `min-w-12`,
// y la misma en todas las filas. Hasta el 2026-11-29 eran `w-12` fijos sin
// `whitespace-nowrap` y «Todo el día» bajaba a dos renglones («Todo el» y «día»).
// `AnchoColumnaHora` da esa medida y cada fila la recibe en `FilaEvento.AnchoHora`.
//
// Un evento ya terminado va al 60 % (`opacity-60`), aplanado contra la superficie por
// lo mismo que el `disabled:opacity-50` del botón.
const (
	// AnchoHora es el `min-w-12` de la columna de la hora: su suelo.
	AnchoHora float32 = 12 * 0.25 * tema.Rem
	// MargenEvento es el `px-4` y AltoEvento el `py-2`.
	MargenEvento float32 = 4 * 0.25 * tema.Rem
	AltoEvento   float32 = 2 * 0.25 * tema.Rem
	// HuecoEvento es el `gap-3`.
	HuecoEvento float32 = 3 * 0.25 * tema.Rem
)

// sangriaHora es lo que baja la hora respecto al resumen para compartir línea de base
// (ver `Layout`).
func sangriaHora() float32 { return (tema.TextoSM.Linea - tema.TextoXS.Linea) / 2 }

// MedidaEvento es el alto de una fila de evento: su `py-2` y la línea del resumen. Es
// el mismo en las dos formas: el `marco:py-1` de Marco compensaba el relleno del cuerpo
// de la tarjeta, que ya no está (`piezas.go`), y la tarjeta mide lo mismo. En pantalla
// táctil sube al suelo de 44 dp (WCAG 2.5.5) sin alterar el escritorio.
func MedidaEvento() float32 { return ui.SueloTactil(2*AltoEvento + tema.TextoSM.Linea) }

// medidaEventoCon es MedidaEvento con la línea de a dónde lleva «Unirse», si la hay.
func medidaEventoCon(donde string) float32 {
	if donde == "" {
		return MedidaEvento()
	}
	return ui.SueloTactil(2*AltoEvento + tema.TextoSM.Linea + tema.TextoXS.Linea)
}

// AnchoColumnaHora es lo que mide la columna de la hora de una lista con esos rótulos:
// el más ancho (`max-content`), sin bajar de `AnchoHora`.
func AnchoColumnaHora(horas []string) float32 {
	ancho := AnchoHora
	for _, h := range horas {
		ancho = max(ancho, ui.Medir(h, tema.TextoXS, ui.Normal).Width)
	}
	return ancho
}

// RutaDelEvento es el `rutaDelEvento` de `lib/hoy.ts`: la ruta, dentro de Calendar, que
// abre ESE evento —la vista de día en su fecha, `?date=<inicio>` y `all_day=1` si es de
// todo el día—, que es el enlace que Calendar atiende (`calendario.FechaDelEnlace`). Va
// con el inicio de la INSTANCIA y no con `/events/{id}`, que resuelve el maestro y
// llevaría una repetición al día de la primera de la serie.
func RutaDelEvento(e EventoDeHoy) string {
	q := url.Values{}
	if e.TodoElDia {
		q.Set("date", e.Inicio.Format(time.DateOnly))
		q.Set("all_day", "1")
	} else {
		q.Set("date", e.Inicio.Format(time.RFC3339))
	}
	return "/?" + q.Encode()
}

// FilaEvento es un evento del día. Pulsarla abre ese evento en Calendar: en la web es un
// `<a>` con `hover:bg-bg-subtle`, como el pie de correo.
type FilaEvento struct {
	ui.Pulsable

	Hora    string
	Resumen string
	// Lugar es el `location`, apagado en `text-xs` tras el resumen (`max-w-[40%]`).
	Lugar string
	// Donde es a dónde lleva su «Unirse», debajo del resumen; vacío, no lo tiene.
	Donde string
	// Pasado es `opacity-60`.
	Pasado bool
	// Marca es la insignia del final de la fila: «Ahora» (tono primario) o «Siguiente»
	// (neutro); api.EventoSinEstado, ninguna.
	Marca api.EstadoDeEvento
	// AnchoHora es la columna de la hora de la LISTA (`AnchoColumnaHora`); sin poner, la
	// de esta fila sola.
	AnchoHora float32

	insignia *ui.Insignia
}

var _ fyne.Widget = (*FilaEvento)(nil)

// anchoHora es la columna de la hora: la de la lista o, suelta, la de su rótulo.
func (f *FilaEvento) anchoHora() float32 {
	if f.AnchoHora > 0 {
		return f.AnchoHora
	}
	return AnchoColumnaHora([]string{f.Hora})
}

// nuevaFilaEvento construye la fila a partir del evento y de la hora actual.
func nuevaFilaEvento(v tema.Variante, t *i18n.Translator, e EventoDeHoy, ahora time.Time, marca api.EstadoDeEvento, alPulsar func()) *FilaEvento {
	hora := i18n.FormatTime(t.Locale(), e.Inicio)
	if e.TodoElDia {
		hora = t.T("today.allDay", nil)
	}
	resumen := e.Resumen
	if resumen == "" {
		resumen = t.T("today.untitled", nil)
	}
	lugar := e.Lugar
	if b := strings.ToLower(lugar); strings.HasPrefix(b, "http:") || strings.HasPrefix(b, "https:") {
		lugar = "" // un enlace como lugar no se lee: va en «Unirse» si es de fiar
	}
	f := &FilaEvento{Hora: hora, Resumen: resumen, Lugar: lugar, Pasado: e.HaTerminado(ahora), Marca: marca}
	f.Nombre = hora + " " + resumen
	if f.Lugar != "" {
		f.Nombre += ", " + f.Lugar
	}
	switch marca {
	case api.EventoAhora:
		f.insignia = ui.NuevaInsignia(t.T("today.now", nil), ui.InsigniaPrimaria)
	case api.EventoSiguiente:
		f.insignia = ui.NuevaInsignia(t.T("today.next", nil), ui.InsigniaNeutra)
		if n, unidad, ok := e.CuentaAtras(ahora); ok {
			// Se ve la cuenta («en 12 min») y se oye de qué es.
			f.Nombre += ", " + f.insignia.Texto
			clave := "today.inMinutes"
			if unidad == i18n.Hora {
				clave = "today.inHours"
			}
			f.insignia.Texto = t.T(clave, i18n.Vars{"count": n})
		}
	case api.EventoSinEstado, api.EventoPasado:
		// Sin insignia.
	}
	if f.insignia != nil {
		// La insignia comunica con palabras: el lector de pantalla la oye con la fila.
		f.Nombre += ", " + f.insignia.Texto
	}
	f.AlPulsar = alPulsar
	f.ExtendBaseWidget(f)
	_ = v
	return f
}

// AccessibilityRole: es un enlace a Calendar.
func (f *FilaEvento) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleLink }

// CreateRenderer compone el fondo del puntero, hora y resumen.
func (f *FilaEvento) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &eventoRenderer{
		f:       f,
		fondo:   canvas.NewRectangle(f.fondo(v)),
		aro:     ui.NuevoAro(0, ui.SinHueco, v).Abierto(),
		resumen: ui.Texto(f.Resumen, tema.TextoSM, ui.Normal, f.tinta(v, "text")),
	}
	r.objetos = append(r.aro.Objetos(), r.fondo, r.resumen)
	if f.Lugar != "" {
		r.lugar = ui.Texto(f.Lugar, tema.TextoXS, ui.Normal, f.tinta(v, "text-muted"))
		r.objetos = append(r.objetos, r.lugar)
	}
	if f.Donde != "" {
		r.donde = ui.Texto(f.Donde, tema.TextoXS, ui.Normal, f.tinta(v, "text-muted"))
		r.objetos = append(r.objetos, r.donde)
	}
	if f.insignia != nil {
		r.objetos = append(r.objetos, f.insignia)
	}
	r.hora = ui.Texto(f.Hora, tema.TextoXS, ui.Normal, f.tinta(v, "text-muted"))
	r.objetos = append(r.objetos, r.hora)
	return r
}

// fondo es el `hover:bg-bg-subtle focus-visible:bg-bg-subtle` del enlace. El
// `opacity-60` de un evento pasado va en el `<li>` y también lo apaga, así que se aplana
// igual que la tinta.
func (f *FilaEvento) fondo(v tema.Variante) color.NRGBA {
	if !f.Encima() && !f.Enfocado() {
		return color.NRGBA{}
	}
	return f.tinta(v, "bg-subtle")
}

func (f *FilaEvento) tinta(v tema.Variante, token string) color.NRGBA {
	c := tema.Color(token, v)
	if !f.Pasado {
		return c
	}
	return tokens.Aplanar(c, 0.6, tema.Color("surface", v))
}

type eventoRenderer struct {
	f       *FilaEvento
	fondo   *canvas.Rectangle
	aro     *ui.Aro
	hora    *canvas.Text // en una línea (`whitespace-nowrap`)
	resumen *canvas.Text
	lugar   *canvas.Text // nil sin lugar
	donde   *canvas.Text // nil sin «Unirse»
	objetos []fyne.CanvasObject
}

func (r *eventoRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, medidaEventoCon(r.f.Donde))
}
func (r *eventoRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *eventoRenderer) Destroy()                     {}

// Layout alinea las dos cajas por su LÍNEA DE BASE (`items-baseline`), que es lo que
// hace que la hora y el resumen se lean en la misma línea aunque midan distinto.
//
// ponytail: aquí se aproxima alineando los centros de las dos cajas de línea. La línea
// de base de verdad pide la métrica de la fuente, que Fyne no expone por fuera de
// `canvas.Text`; con 10,5 y 11,375 px de tamaño la diferencia es de medio píxel.
func (r *eventoRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.fondo.Resize(t)
	y := (t.Height - tema.TextoSM.Linea) / 2
	if r.donde != nil {
		y -= tema.TextoXS.Linea / 2
	}
	ui.ColocarTexto(r.hora, tema.TextoXS, MargenEvento, y+sangriaHora())
	x := MargenEvento + r.f.anchoHora() + HuecoEvento
	fin := t.Width - MargenEvento
	// La insignia va al final (`ml-auto shrink-0 self-center`) y no cede.
	if in := r.f.insignia; in != nil {
		m := ui.MedidaInsignia(in.Texto)
		in.Resize(m)
		in.Move(fyne.NewPos(fin-m.Width, (t.Height-m.Height)/2))
		fin -= m.Width + HuecoEvento
	}
	cabe := max(fin-x, 0)
	// El lugar (`max-w-[40%] shrink-0 truncate`) se queda con lo suyo hasta el 40 % de
	// la fila; el resumen (`min-w-0 truncate`) cede primero.
	anchoLugar := float32(0)
	if r.lugar != nil {
		natural := ui.Medir(r.f.Lugar, tema.TextoXS, ui.Normal).Width
		anchoLugar = min(natural, 0.4*(t.Width-2*MargenEvento))
		cabe = max(cabe-anchoLugar-HuecoEvento, 0)
	}
	ancho := ui.Truncar(r.resumen, r.f.Resumen, tema.TextoSM, ui.Normal, cabe)
	ui.ColocarTexto(r.resumen, tema.TextoSM, x, y)
	if r.donde != nil {
		ancho = max(ancho, ui.Truncar(r.donde, r.f.Donde, tema.TextoXS, ui.Normal, cabe))
		ui.ColocarTexto(r.donde, tema.TextoXS, x, y+tema.TextoSM.Linea)
	}
	if r.lugar != nil {
		xl := x + ancho + HuecoEvento
		ui.Truncar(r.lugar, r.f.Lugar, tema.TextoXS, ui.Normal, min(anchoLugar, max(fin-xl, 0)))
		ui.ColocarTexto(r.lugar, tema.TextoXS, xl, y+sangriaHora())
	}
}

// Refresh repinta con los tokens del tema actual y el estado del puntero y del foco.
func (r *eventoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = r.f.fondo(v)
	r.fondo.Refresh()
	r.aro.Pintar(v)
	r.aro.Ver(r.f.Enfocado())
	r.hora.Color = r.f.tinta(v, "text-muted")
	r.hora.Refresh()
	r.resumen.Color = r.f.tinta(v, "text")
	r.resumen.Refresh()
	if r.lugar != nil {
		r.lugar.Color = r.f.tinta(v, "text-muted")
		r.lugar.Refresh()
	}
	if r.donde != nil {
		r.donde.Color = r.f.tinta(v, "text-muted")
		r.donde.Refresh()
	}
	if r.f.insignia != nil {
		r.f.insignia.Refresh()
	}
}

// ---- Pie de correo ----

// El pie de la tarjeta «Hoy»: `flex items-center gap-3 border-t px-4 py-2.5 text-sm`
// con la marca de Mail de 20. Medido: 38,5 = 1 de filete + 17,5 de `py-2.5` + 20.
const (
	// AltoPieCorreo es el `py-2.5`.
	AltoPieCorreo float32 = 2.5 * 0.25 * tema.Rem
)

// altoPieCorreo es el `py-2.5` del pie y, en la forma Marco, su `marco:py-2`.
func altoPieCorreo() float32 {
	if tema.EsMarco() {
		return 2 * 0.25 * tema.Rem
	}
	return AltoPieCorreo
}

// MedidaCorreo es el alto del pie, su filete incluido; con el dedo, 44.
func MedidaCorreo() float32 {
	return ui.SueloTactil(tema.Borde + 2*altoPieCorreo() + max(iconos.MarcaXS, tema.TextoSM.Linea))
}

// FilaCorreo es una línea del pie de «Hoy»: la marca de un producto y un texto. Es la
// de Mail con los no leídos y, encima, la de Calendar con el «+N más en el calendario»
// (la misma clase en Launcher.tsx).
type FilaCorreo struct {
	ui.Pulsable

	Texto string
	// Producto es la marca de la izquierda: Mail si no se dice otra.
	Producto iconos.Producto
}

var _ fyne.Widget = (*FilaCorreo)(nil)

// NuevaFilaCorreo crea el pie de Mail.
func NuevaFilaCorreo(texto string, alPulsar func()) *FilaCorreo {
	return NuevaFilaPie(iconos.Mail, texto, alPulsar)
}

// NuevaFilaPie crea una línea del pie con la marca de ese producto.
func NuevaFilaPie(p iconos.Producto, texto string, alPulsar func()) *FilaCorreo {
	f := &FilaCorreo{Texto: texto, Producto: p}
	f.Nombre = texto
	f.AlPulsar = alPulsar
	f.ExtendBaseWidget(f)
	return f
}

// CreateRenderer compone filete, marca y texto.
func (f *FilaCorreo) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &correoRenderer{
		f:      f,
		fondo:  canvas.NewRectangle(f.fondo(v)),
		filete: canvas.NewRectangle(tema.Color("border", v)),
		aro:    ui.NuevoAro(0, ui.SinHueco, v).Abierto(),
		marca:  iconos.Marca(f.Producto, iconos.MarcaXS, v),
		texto:  ui.Texto(f.Texto, tema.TextoSM, ui.Normal, tema.Color("text", v)),
	}
	r.objetos = append(r.aro.Objetos(), r.fondo, r.filete, r.marca.Objeto(), r.texto)
	return r
}

func (f *FilaCorreo) fondo(v tema.Variante) color.NRGBA {
	if f.Encima() || f.Enfocado() {
		return tema.Color("bg-subtle", v)
	}
	return color.NRGBA{}
}

type correoRenderer struct {
	f             *FilaCorreo
	fondo, filete *canvas.Rectangle
	aro           *ui.Aro
	marca         *iconos.Dibujo
	texto         *canvas.Text
	objetos       []fyne.CanvasObject
}

func (r *correoRenderer) MinSize() fyne.Size           { return fyne.NewSize(0, MedidaCorreo()) }
func (r *correoRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *correoRenderer) Destroy()                     {}

// Layout pone el filete arriba —`border-t` va DENTRO del alto, como en `border-box`—
// y la marca y el texto centrados en lo que queda.
func (r *correoRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.fondo.Resize(t)
	r.filete.Move(fyne.NewPos(0, 0))
	r.filete.Resize(fyne.NewSize(t.Width, tema.Borde))
	medio := tema.Borde + (t.Height-tema.Borde)/2
	r.marca.Colocar(MargenEvento, medio-iconos.MarcaXS/2, iconos.MarcaXS)
	x := MargenEvento + iconos.MarcaXS + HuecoEvento
	ui.Truncar(r.texto, r.f.Texto, tema.TextoSM, ui.Normal, t.Width-x-MargenEvento)
	ui.ColocarTexto(r.texto, tema.TextoSM, x, medio-tema.TextoSM.Linea/2)
}

// Refresh repinta con el estado del puntero.
func (r *correoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = r.f.fondo(v)
	r.fondo.Refresh()
	r.filete.FillColor = tema.Color("border", v)
	r.filete.Refresh()
	r.aro.Pintar(v)
	r.aro.Ver(r.f.Enfocado())
	r.texto.Color = tema.Color("text", v)
	r.texto.Refresh()
}

// ---- El enlace de acción de una cabecera ----

// SangriaEnlace es el `py-1` que el enlace de acción añade a cada lado para llegar a
// los 26 px de diana de WCAG 2.5.8 sin mover la cabecera (`-my-1`).
const SangriaEnlace float32 = 1 * 0.25 * tema.Rem

// enlace es el `<a class="text-primary-text text-sm hover:underline">` que va a la
// derecha de una cabecera de sección. El peso NO es el mismo en los dos de
// Launcher.tsx: «Ver el calendario» va en `font-medium` y «Ver todo →» en
// `font-semibold`. Es `ui.Enlace` con esas clases.
func enlace(texto string, p ui.Peso, alPulsar func()) *ui.Enlace {
	e := ui.NuevoEnlace(texto, tema.TextoSM, p, "primary-text", alPulsar)
	e.Sangria = SangriaEnlace
	return e
}

// ---- Aviso de agenda incompleta ----

// MedidaAvisoHoy es el alto del párrafo `border-b px-4 py-2 text-xs` que avisa de que
// algún calendario no contestó, repartido en esas líneas, con su filete. Va ENTERO y
// no en una línea recortada (era `truncate`): un aviso que acaba en «…» no avisa.
func MedidaAvisoHoy(lineas int) float32 {
	return 2*AltoEvento + float32(max(lineas, 1))*tema.TextoXS.Linea + tema.Borde
}
