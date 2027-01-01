// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"image/color"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// El historial de mensajes: la columna que ocupa el hueco entre la cabecera y la caja
// de escribir.
//
// Medido en `rooms/canal.ancho.json` (1280×800, rem 14):
//
//	desplazador   992 de ancho (`min-h-0 flex-1 px-4`: 1020 − 28)
//	fila          **49** de alto de media, entre 22,75 y 100 según el mensaje
//	canalón       `px-2` (7) y `gap-3` (10,5) entre el avatar y el texto
//	sin agrupar   `mt-2 py-1` → 7 de aire y 3,5 arriba y abajo
//	agrupada      `py-0.5` → 1,75, sin avatar ni nombre
//	avatar        columna de `w-9` (31,5) con `pt-0.5`; el avatar `sm` mide 32
//	nombre        `text-sm` semi-negrita (11,38 / 15,75) · hora `.sytue-meta` (10,5 / 14)
//	cuerpo        `text-base` (12,25 / 19,25), `whitespace-pre-wrap`
//	día           `my-4` con píldora `px-3 py-0.5 text-xs` semi-negrita sobre `surface`
//
// # Por qué NO hay virtualizador
//
// Porque la web tampoco lo necesita: `HISTORY_CAP` en `ChatApp.tsx` recorta el
// histórico a **200 mensajes** en memoria y pagina hacia atrás (aquí, recortarAbajo).
// Doscientas filas caben en un `container.Scroll` sin virtualizar, y virtualizar aquí
// costaría lo de siempre —el hueco de 7 px que `widget.List` mete entre filas, que en un
// historial son 1.400— para ahorrar lo que no hace falta. Lo que sí se hace es no
// rehacer en cada pintado las filas que no han cambiado (filasguardadas.go). Si algún día
// el tope sube, `ui.EnvolverLista` es el camino; está escrito en el informe.
var (
	// TopeHistorial es `HISTORY_CAP` de la web: cuántos mensajes se tienen a la vez.
	TopeHistorial = 200
	// CanalonHistorial es el `px-4` del desplazador. MEDIDO (992 con 1020 de columna).
	CanalonHistorial = tema.Espacio(4)
	// CanalonFila es el `px-2` de una fila, y HuecoFila su `gap-3`. MEDIDO.
	CanalonFila = tema.Espacio(2)
	HuecoFila   = tema.Espacio(3)
	// AireFila es el `mt-2` de una fila que abre grupo. MEDIDO: 7.
	AireFila = tema.Espacio(2)
	// RellenoFila y RellenoAgrupada son el `py-1` y el `py-0.5`. MEDIDO.
	RellenoFila     = tema.Espacio(1)
	RellenoAgrupada = tema.Espacio(0.5)
	// ColumnaAvatar es el `w-9` de la columna de la izquierda, y AireAvatar su
	// `pt-0.5`. MEDIDO: 31,5 y 1,75. El avatar `sm` mide 32 y se sale medio píxel por
	// cada lado, igual que en la web.
	ColumnaAvatar = tema.Espacio(9)
	AireAvatar    = tema.Espacio(0.5)
	// HuecoNombre es el `gap-2` entre el nombre y la hora. MEDIDO: 7.
	HuecoNombre = tema.Espacio(2)
	// AireCuerpo es el `mt-0.5` entre la línea del nombre y el texto. HOJA: 1,75.
	AireCuerpo = tema.Espacio(0.5)
	// AireDia es el `my-4` del separador de día, y AireNoLeidos el `my-3` del de
	// «Nuevos mensajes». MEDIDO: 14 y 10,5.
	AireDia      = tema.Espacio(4)
	AireNoLeidos = tema.Espacio(3)
	// HuecoSeparador es el `gap-3` entre la línea y la píldora. MEDIDO: 10,5.
	HuecoSeparador = tema.Espacio(3)
	// CanalonPildora es su `px-3` y RellenoPildora su `py-0.5`. MEDIDO.
	CanalonPildora = tema.Espacio(3)
	RellenoPildora = tema.Espacio(0.5)
	// AireReacciones es el `mt-1` de la tira de reacciones y HuecoReacciones su
	// `gap-1`. HOJA.
	AireReacciones  = tema.Espacio(1)
	HuecoReacciones = tema.Espacio(1)
)

// LadoIconoEstado es el `size={32}` del icono de peligro de un estado de error, y
// LadoIlustracion el `size = 160` por defecto de `<Illustration>`. HOJA.
var (
	LadoIconoEstado float32 = 32
	LadoIlustracion float32 = 160
)

// escalonMeta es `.sytue-meta`: `text-xs` en `text-subtle`. MEDIDO: 10,5 / 14 y
// rgb(90,110,121), que es `text-subtle` con otro nombre.
var escalonMeta = tema.TextoXS

// Historial es la lista de mensajes del canal abierto, en sus seis estados.
type Historial struct {
	widget.BaseWidget

	T      *i18n.Translator
	Locale i18n.Locale

	Estado   Estado
	Mensajes []Mensaje
	// NombreCanal es lo que dice el estado vacío («Escribe el primero en #equipo»).
	NombreCanal string
	// IndiceNoLeidos es ante qué fila va el separador; −1, no hay.
	IndiceNoLeidos int
	// UltimaLlamadaID destaca la ÚNICA tarjeta de llamada a la que se puede entrar.
	// Las demás son una línea sin caja: un canal con reuniones diarias era una pila de
	// cajas iguales en la que la que importa no destacaba.
	UltimaLlamadaID string
	// Ahora es el reloj con el que se escriben «Hoy» y «Ayer». El guardián lo congela.
	Ahora func() time.Time

	AlReintentar      func()
	AlEntrarEnLlamada func(Mensaje)
	AlReaccionar      func(Mensaje, string)
	AlAbrirHilo       func(Mensaje)
	// AlAcusar confirma el acuse de recibo de un mensaje que lo pide.
	AlAcusar func(Mensaje)
	// AlVotar marca o retira un valor de la tarjeta de un mensaje.
	AlVotar func(Mensaje, string, bool)
	// Cifrado dice si la conversación va cifrada: tarjetas y acuses en solo lectura,
	// con la nota de por qué (cifrado.go). Nil: sin cifrar.
	Cifrado func() bool
	// AdjuntosDe cablea la vista de los adjuntos de un mensaje: sus miniaturas y sus
	// acciones.
	AdjuntosDe func(Mensaje, *VistaAdjuntos)
	// EnlacesDe da las tarjetas de los enlaces de un mensaje (vistas previas y reuniones).
	EnlacesDe func(Mensaje) []fyne.CanvasObject
	// AlEmojis abre el selector de emoji de un mensaje colgando de su botón.
	AlEmojis func(Mensaje, fyne.CanvasObject)
	// Menu construye el «…» de un mensaje; nil, sin menú.
	Menu func(Mensaje) []fyne.CanvasObject
	// EditandoID es el mensaje que se está editando (`editingId`), o "".
	EditandoID string
	// Resaltado es el mensaje al que se ha saltado (`highlightId`): va teñido y con su
	// anillo, y la vista lo trae al centro.
	Resaltado         string
	AlGuardarEdicion  func(Mensaje, string)
	AlCancelarEdicion func()

	// HayAnteriores dice si quedan mensajes más viejos que pedir; CargandoAnteriores,
	// que ya van de camino (la píldora de arriba). Acercarse a menos de 300 px del
	// principio llama a AlCargarAnteriores, que es el `onLoadOlder` de la web.
	HayAnteriores, CargandoAnteriores bool
	AlCargarAnteriores                func()
	// Inicio es el bloque del principio del canal (`InicioDelCanal`): va encima del
	// primer mensaje cuando ya no quedan anteriores y, con el canal vacío, en el sitio
	// del estado vacío. Nil, el estado vacío de siempre.
	Inicio *InicioCanal
	// Extras es lo que comparte con el hilo y no va en el mensaje; nil, nada de eso.
	Extras *ExtrasFila

	// SaltoUsado dice que ya se ha pulsado «Saltar a no leído» con este separador: el
	// `jumpUsed` de la web. Lo apaga SaltarANoLeidos y lo vuelve a encender la sala
	// cuando el separador cambia (otro canal, otra ventana).
	SaltoUsado bool

	cuerpo  fyne.CanvasObject
	fondo   *canvas.Rectangle
	pildora *PildoraCargando
	// velo funde con el papel lo que se ha desplazado bajo la cabecera: sin él, con la
	// lista algo más larga que la ventana, quedaba un retal de la ilustración del inicio
	// del canal pegado a la cabecera, que es casi del color del papel
	// (auditoría del 2026-11-24). Solo se ve si hay algo desplazado arriba.
	velo *canvas.LinearGradient
	// salto es el botón flotante «Saltar a no leído», con su `shadow-sm`.
	salto       *ui.Boton
	sombraSalto *ui.Sombra
	// bajar es la píldora «↓ N mensajes nuevos» de abajo, y nuevosAbajo lo ajeno que
	// ha llegado al final mientras se leía más arriba. anteriores son los ID del
	// pintado anterior: lo que viene detrás del último que sigue es lo llegado.
	bajar       *ui.Boton
	sombraBajar *ui.Sombra
	nuevosAbajo map[string]bool
	anteriores  []string
	colocando   bool
	objetos     []fyne.CanvasObject
	// primero y altoAntes son el primer mensaje y el alto del contenido del último
	// pintado: si el primero cambia, se han añadido mensajes ARRIBA y la vista se
	// desplaza lo mismo que han crecido, para no moverse de lo que se leía.
	primero   string
	altoAntes float32
	// borrador y reenfocar guardan, mientras la lista se rehace, lo escrito en la caja de
	// editar y si tenía el foco: el historial se repinta con cada mensaje, reacción o
	// escritura ajena, y sin esto la edición a medias volvía al texto original (y perdía
	// el cursor). Es lo mismo que hace el panel del hilo.
	borrador  *string
	reenfocar bool
	// guardadas son las filas de mensaje del último pintado, por ID, para reutilizar las
	// que no cambian (filasguardadas.go).
	guardadas map[string]filaGuardada
	// tocadoID es el único mensaje con su barra táctil desplegada (`tocado` de MessageView.tsx).
	tocadoID string
}

var _ fyne.Widget = (*Historial)(nil)

// UmbralAnteriores es `LOAD_OLDER_PX`: a cuánto del principio se piden los anteriores.
const UmbralAnteriores float32 = 300

// NuevoHistorial crea la lista con su traductor.
func NuevoHistorial(t *i18n.Translator, l i18n.Locale) *Historial {
	h := &Historial{T: t, Locale: l, IndiceNoLeidos: -1, Ahora: time.Now}
	h.ExtendBaseWidget(h)
	return h
}

// AccessibilityLabel es el `aria-label` de la región de mensajes.
func (h *Historial) AccessibilityLabel() string { return h.T.T("message.listAria", nil) }

// AccessibilityRole implementa fyne.Accessible.
func (h *Historial) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

// HijosGestos expone al árbitro móvil la lista desplazable y sus botones flotantes encima.
func (h *Historial) HijosGestos() []fyne.CanvasObject {
	return []fyne.CanvasObject{h.cuerpo, h.salto, h.bajar}
}

// CreateRenderer construye el cuerpo que toque según el estado.
func (h *Historial) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	h.fondo = canvas.NewRectangle(tema.Color("surface", v))
	h.pildora = NuevaPildoraCargando(h.T.T("message.loadingOlder", nil))
	// `<Button size="sm" variant="primary" leadingIcon={<Glifo … size={14} />}>`: el
	// primario tiñe el glifo con la tinta de su rótulo, así que el token da igual.
	h.salto = ui.NuevoBoton(h.T.T("message.jumpToUnread", nil), h.SaltarANoLeidos).
		Con(ui.Primario, ui.TallaSM)
	h.salto.Glifo, h.salto.TamIcono = dibujo(glifoSaltarNoLeido, 14, "text", v), 14
	h.sombraSalto = ui.NuevaSombra(tema.SombraSM, tema.Forma("radius-control"))
	// `<Button size="sm" variant="secondary" leadingIcon={<Glifo … size={14} />}>`: el
	// secundario de la casa también va sobre `primary`, y el glifo, que el botón no
	// tiñe en esa variante, va en la tinta de su rótulo, `on-primary`.
	h.bajar = ui.NuevoBoton("", h.IrAlFinal).Con(ui.Secundario, ui.TallaSM)
	h.bajar.Glifo, h.bajar.TamIcono = dibujo(glifoAbajo, 14, "on-primary", v), 14
	h.sombraBajar = ui.NuevaSombra(tema.SombraSM, tema.Forma("radius-control"))
	h.velo = canvas.NewVerticalGradient(color.NRGBA{}, color.NRGBA{})
	h.velo.Hide()
	h.cuerpo = nil // lo construye Refresh, que así sabe que es la primera vez
	r := &historialRenderer{h: h}
	r.Refresh()
	return r
}

// construir devuelve el cuerpo de cada estado. Son seis pinturas distintas y no una
// lista vacía seis veces: el esqueleto no es el vacío y el vacío no es el error.
func (h *Historial) construir() fyne.CanvasObject {
	t := h.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if h.Estado != Listo {
		// Sin lista no queda fila que reutilizar: la próxima lista se hace entera.
		h.guardadas = nil
	}
	switch h.Estado {
	case Cargando:
		return NuevoEsqueletoMensajes(t.T("message.loading", nil))
	case Error:
		vac := ui.NuevoVacio(t.T("message.loadFailed", nil), t.T("error.checkConnection", nil))
		vac.Ilustracion = iconos.Trazo(iconos.Peligro, LadoIconoEstado, "danger-text", v).Objeto()
		vac.Accion = ui.NuevoBoton(t.T("action.retry", nil), h.AlReintentar).
			Con(ui.Secundario, ui.TallaSM)
		return vac
	case SinConexion:
		return ui.NuevoVacio(t.T("error.loadFailed", nil), t.T("error.checkConnection", nil))
	case SinPermiso:
		return ui.NuevoVacio(t.T("empty.pickChannel", nil), t.T("empty.pickChannelHelp", nil))
	case Vacio:
		if h.Inicio != nil {
			return container.NewVScroll(container.New(&columnaHistorial{},
				NuevoBloqueInicio(t, h.Locale, *h.Inicio, true)))
		}
		// El título es el principio del canal y no «aún no hay mensajes»: la web
		// cambió a esto porque un canal recién creado no está vacío, está empezando.
		titulo := t.T("message.noneYet", nil)
		if h.NombreCanal != "" {
			titulo = t.T("message.channelStart", i18n.Vars{"channel": h.NombreCanal})
		}
		vac := ui.NuevoVacio(titulo, t.T("message.writeFirst", nil))
		vac.Ilustracion = iconos.Pintar(iconos.VacioChat, v).A(LadoIlustracion).Objeto()
		return vac
	case Listo:
	}

	sc := container.NewVScroll(container.New(&columnaHistorial{}, h.filas()...))
	sc.OnScrolled = func(p fyne.Position) { h.alDesplazar(sc, p) }
	return sc
}

// filas son las del historial con mensajes: separadores, mensajes, tarjetas de llamada
// y, arriba del todo, el inicio del canal.
func (h *Historial) filas() []fyne.CanvasObject {
	t := h.T
	filas := make([]fyne.CanvasObject, 0, 2*len(h.Mensajes)+1)
	// Arriba del todo, solo con el historial agotado: mientras quede una página
	// anterior, lo de arriba no es el principio.
	if h.Inicio != nil && !h.HayAnteriores {
		filas = append(filas, NuevoBloqueInicio(t, h.Locale, *h.Inicio, false))
	}
	ahora := h.Ahora()
	// Las filas de mensaje del pintado anterior que no han cambiado pasan tal cual
	// (filasguardadas.go). reloj es el de las tarjetas, que no es el de los días.
	antes, comun, reloj := h.guardadas, h.rasgosComunes(), relojTarjetas()
	h.guardadas = make(map[string]filaGuardada, len(h.Mensajes))
	for i, m := range h.Mensajes {
		if CambiaElDia(h.Mensajes, i) {
			filas = append(filas, NuevoSeparador(
				RotuloDia(h.T, h.Locale, m.Creado, ahora), false,
			))
		}
		if i == h.IndiceNoLeidos {
			filas = append(filas, NuevoSeparador(t.T("message.newMessages", nil), true))
		}
		if m.Tipo == Llamada {
			filas = append(filas, NuevaTarjetaLlamada(h.T, h.Locale, m,
				m.ID == h.UltimaLlamadaID, h.AlEntrarEnLlamada))
			continue
		}
		// El separador de no leídos abre grupo, como el de día: el primer mensaje sin
		// leer lleva su autor aunque el anterior fuera suyo (`MessageView.tsx`).
		agrupada := i != h.IndiceNoLeidos && Agrupado(h.Mensajes, i)
		filas = append(filas, h.filaDe(m, agrupada, comun, reloj, antes))
	}
	return filas
}

// alternarTocado activa o recoge la barra táctil del mensaje `id` asegurando que solo un
// mensaje a la vez la muestre, igual que el estado `tocado` de MessageView.tsx.
func (h *Historial) alternarTocado(id string) {
	if h.tocadoID == id {
		h.tocadoID = ""
	} else {
		h.tocadoID = id
	}
	if s, ok := h.cuerpo.(*container.Scroll); ok {
		if col, ok := s.Content.(*fyne.Container); ok {
			for _, o := range col.Objects {
				if f, ok := o.(*FilaMensaje); ok {
					f.ponerTocado(f.Mensaje.ID != "" && f.Mensaje.ID == h.tocadoID)
				}
			}
		}
	}
	h.recolocar()
}

// recolocar vuelve a repartir las filas sin rehacerlas, dejando la vista donde estaba:
// una ha cambiado de alto (la barra de acciones desplegada con el dedo).
func (h *Historial) recolocar() {
	if s, ok := h.cuerpo.(*container.Scroll); ok {
		(&historialRenderer{h: h}).colocarMensajes(s, s.Size())
	}
}

// alDesplazar es el `onScroll` de la lista.
func (h *Historial) alDesplazar(sc *container.Scroll, p fyne.Position) {
	if p.Y < UmbralAnteriores && h.HayAnteriores && !h.CargandoAnteriores && h.AlCargarAnteriores != nil {
		h.AlCargarAnteriores()
	}
	// Bajar a mano hasta el final también da lo nuevo por visto. Mientras Refresh
	// coloca la lista nueva, que nace al fondo y luego vuelve a su sitio, no.
	if len(h.nuevosAbajo) > 0 && !h.colocando && alFondo(sc) {
		h.olvidarNuevos()
	}
	if !h.colocando {
		h.verNoLeidos(sc)
	}
	h.ponerVelo(sc)
}

// verNoLeidos da el salto por usado en cuanto «Nuevos mensajes» asoma en la vista:
// el botón llevaría a lo que ya está en pantalla, y tapa el principio de la lista.
// Pasa al abrir un canal con pocos sin leer y al subir a mano hasta el separador.
// No mientras Refresh coloca la lista, que nace al fondo y luego vuelve a su sitio.
func (h *Historial) verNoLeidos(sc *container.Scroll) {
	if h.SaltoUsado || h.IndiceNoLeidos < 0 || !separadorALaVista(sc) {
		return
	}
	h.SaltoUsado = true
	if h.salto != nil {
		h.salto.Hide()
		h.sombraSalto.Objeto().Hide()
	}
}

// separadorALaVista dice si el separador de «Nuevos mensajes» asoma en la vista.
func separadorALaVista(sc *container.Scroll) bool {
	if sc == nil || sc.Size().Height <= 0 {
		return false
	}
	c, ok := sc.Content.(*fyne.Container)
	if !ok {
		return false
	}
	for _, o := range c.Objects {
		if sep, es := o.(*Separador); es && sep.Acento {
			y := sep.Position().Y
			return y+sep.Size().Height > sc.Offset.Y && y < sc.Offset.Y+sc.Size().Height
		}
	}
	return false
}

// AltoVeloHistorial es lo que mide el fundido de arriba del historial.
var AltoVeloHistorial = tema.Espacio(6)

// ponerVelo enseña el fundido de arriba solo con algo desplazado bajo la cabecera.
func (h *Historial) ponerVelo(sc *container.Scroll) {
	if h.velo == nil {
		return
	}
	ver := sc != nil && sc.Offset.Y > 0.5
	if ver == h.velo.Visible() {
		return
	}
	if ver {
		h.velo.Show()
	} else {
		h.velo.Hide()
	}
	h.velo.Refresh()
}

type historialRenderer struct{ h *Historial }

// columnaHistorial usa la medida al ancho actual antes de colocar las filas. Un
// mínimo basado en su ancho anterior impedía encoger el Scroll vertical y dejaba
// los separadores y cuerpos de texto fuera del viewport al girar.
type columnaHistorial struct {
	ui.Columna
	ancho float32
}

func (c *columnaHistorial) MinSize(objetos []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, c.AltoCon(objetos, c.ancho))
}

func (c *columnaHistorial) Layout(objetos []fyne.CanvasObject, t fyne.Size) {
	c.ancho = t.Width
	c.Columna.Layout(objetos, t)
}

// MinSize es cero de ancho: el historial ocupa lo que le den, como el `flex-1` de la
// web. De alto pide una fila, que es lo que mide un canal con un solo mensaje.
func (r *historialRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, AltoFilaMensaje(false))
}

func (r *historialRenderer) Objects() []fyne.CanvasObject { return r.h.objetos }
func (r *historialRenderer) Destroy()                     {}

// Layout deja el cuerpo dentro del `px-4`.
func (r *historialRenderer) Layout(t fyne.Size) {
	r.h.fondo.Resize(t)
	cuerpo := r.h.cuerpo
	tam := fyne.NewSize(max(t.Width-2*CanalonHistorial, 0), t.Height)
	cuerpo.Move(fyne.NewPos(CanalonHistorial, 0))
	if s, ok := cuerpo.(*container.Scroll); ok {
		r.colocarMensajes(s, tam)
	} else {
		cuerpo.Resize(tam)
	}
	r.h.velo.Move(fyne.NewPos(0, 0))
	r.h.velo.Resize(fyne.NewSize(t.Width, AltoVeloHistorial))
	// La píldora de «cargando anteriores»: `absolute inset-x-0 top-2 justify-center`,
	// encima de la lista sin empujarla.
	m := r.h.pildora.MinSize()
	r.h.pildora.Move(fyne.NewPos((t.Width-m.Width)/2, tema.Espacio(2)))
	r.h.pildora.Resize(m)
	// «Saltar a no leído» ocupa el mismo hueco: `absolute inset-x-0 top-2 flex
	// justify-center`.
	b := r.h.salto.MinSize()
	pos := fyne.NewPos((t.Width-b.Width)/2, tema.Espacio(2))
	r.h.salto.Move(pos)
	r.h.salto.Resize(b)
	r.h.sombraSalto.Ajustar(pos, b, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	// «↓ N mensajes nuevos»: `absolute inset-x-0 bottom-2 flex justify-center`.
	b = r.h.bajar.MinSize()
	pos = fyne.NewPos((t.Width-b.Width)/2, t.Height-tema.Espacio(2)-b.Height)
	r.h.bajar.Move(pos)
	r.h.bajar.Resize(b)
	r.h.sombraBajar.Ajustar(pos, b, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
}

func (r *historialRenderer) colocarMensajes(s *container.Scroll, tam fyne.Size) {
	contenido, ok := s.Content.(*fyne.Container)
	if !ok {
		s.Resize(tam)
		return
	}
	col, ok := contenido.Layout.(*columnaHistorial)
	if !ok {
		s.Resize(tam)
		return
	}
	altoPrev := s.Content.MinSize().Height
	if r.h.altoAntes > 0 {
		altoPrev = r.h.altoAntes
	}
	pegado, antes := s.Size().Height == 0 || s.Offset.Y >= altoPrev-s.Size().Height-1, s.Offset
	var ancla fyne.CanvasObject
	var dentro float32
	if !pegado {
		for _, o := range contenido.Objects {
			if o.Position().Y+o.Size().Height > antes.Y {
				ancla, dentro = o, antes.Y-o.Position().Y
				break
			}
		}
	}
	col.ancho = tam.Width
	alto := contenido.MinSize().Height
	contenido.Resize(fyne.NewSize(tam.Width, max(tam.Height, alto)))
	s.Resize(tam)
	s.Refresh()
	if pegado {
		s.ScrollToBottom()
	} else {
		if ancla != nil {
			antes.Y = ancla.Position().Y + min(dentro, max(ancla.Size().Height-1, 0))
		}
		s.ScrollToOffset(fyne.NewPos(antes.X, max(0, min(antes.Y, alto-tam.Height))))
	}
	r.h.altoAntes = alto
	if !r.h.colocando {
		r.h.verNoLeidos(s)
	}
}

// Refresh REHACE el cuerpo: cambiar de canal o de estado no cambia el tamaño del
// widget, y Fyne solo llama a Layout cuando el tamaño cambia.
//
// Y deja el desplazamiento donde toca, que es lo que hace `MessageView`: un chat se
// abre por el FINAL, y un mensaje nuevo baja la vista solo si ya se estaba abajo. Quien
// se ha subido a leer lo de ayer no pierde el sitio porque alguien escriba.
func (r *historialRenderer) Refresh() {
	h := r.h
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	h.fondo.FillColor = tema.Color("surface", v)
	h.fondo.Refresh()
	papel := tema.Color("surface", v)
	h.velo.StartColor, h.velo.EndColor = papel, color.NRGBA{R: papel.R, G: papel.G, B: papel.B}
	pegado, antes := true, fyne.Position{}
	altoAntes := h.altoAntes
	if s, ok := h.cuerpo.(*container.Scroll); ok {
		antes = s.Offset
		altoPrev := s.Content.MinSize().Height
		if altoAntes > 0 {
			altoPrev = altoAntes
		}
		pegado = s.Size().Height == 0 || s.Offset.Y >= altoPrev-s.Size().Height-1
	}
	h.contarNuevos(pegado)
	h.colocando = true
	defer func() { h.colocando = false }()
	h.guardarEdicion()
	h.cuerpo = h.construir()
	h.objetos = []fyne.CanvasObject{h.fondo, h.cuerpo, h.velo}
	if h.CargandoAnteriores {
		h.objetos = append(h.objetos, h.pildora)
	} else if h.VeSaltoNoLeidos() {
		// Cede el hueco a la píldora: `showJump && !loadingOlder`.
		h.sombraSalto.Objeto().Show()
		h.salto.Show()
		h.objetos = append(h.objetos, h.sombraSalto.Objeto(), h.salto)
	}
	if n := h.NuevosAbajo(); n > 0 {
		h.bajar.Texto = h.T.T("message.newBelow", i18n.Vars{"count": n})
		h.bajar.Refresh()
		h.sombraBajar.Objeto().Show()
		h.bajar.Show()
		h.objetos = append(h.objetos, h.sombraBajar.Objeto(), h.bajar)
	}
	r.Layout(h.Size())
	primero := ""
	if len(h.Mensajes) > 0 {
		primero = h.Mensajes[0].ID
	}
	if s, ok := h.cuerpo.(*container.Scroll); ok {
		alto := s.Content.MinSize().Height
		switch {
		case h.Resaltado != "":
			h.centrar(s)
		case primero != h.primero && h.primero != "" && !pegado:
			// Han entrado mensajes arriba: se sigue viendo lo mismo.
			s.Offset.Y = antes.Y + alto - altoAntes
			s.Refresh()
		case pegado:
			s.ScrollToBottom()
		default:
			s.Offset = antes
			s.Refresh()
		}
		h.altoAntes = alto
		h.verNoLeidos(s)
		h.ponerVelo(s)
	} else {
		h.ponerVelo(nil)
	}
	h.velo.Refresh()
	h.primero = primero
	h.devolverFocoEdicion()
}

// LlegadosAbajo es `llegadosAbajo` de `lib/nuevosAbajo.ts`. `anteriores` son los ID
// del pintado anterior; el ancla es el último mensaje de `ms` que ya estaba en él, y lo
// que va detrás es lo llegado, salvo lo propio (lo que una escribe ya lo ha visto) y lo
// que aún va de camino. Anclar en el último que SIGUE y no en el último que había hace
// que borrar el del final no tire la cuenta. `ok` es falso si no queda ninguno de los
// anteriores: la lista es OTRA (otro canal, la ventana de un permalink) y la cuenta
// vuelve a empezar en vez de sumar como nuevo un canal entero. Un prepend de historial
// no mueve el ancla y no da nada; la lista capada pierde por arriba y cuenta bien.
func LlegadosAbajo(ms []Mensaje, anteriores []string) (ids []string, ok bool) {
	if len(anteriores) == 0 {
		return nil, true
	}
	previos := make(map[string]bool, len(anteriores))
	for _, id := range anteriores {
		previos[id] = true
	}
	i := len(ms) - 1
	for i >= 0 && !previos[ms[i].ID] {
		i--
	}
	if i < 0 {
		return nil, false
	}
	for _, m := range ms[i+1:] {
		if !m.Mio && !m.Enviando && m.ID != "" {
			ids = append(ids, m.ID)
		}
	}
	return ids, true
}

// contarNuevos apunta lo ajeno llegado al final si la vista NO estaba abajo: estando
// abajo, la vista ya lo sigue y no hay nada que avisar. Con un mensaje resaltado
// tampoco: el foco es el mensaje enlazado. Y con «Ir a mensajes recientes» (la sala
// viendo historial) no llega nada al final, así que manda aquella barra.
func (h *Historial) contarNuevos(pegado bool) {
	var ids []string
	if h.Estado == Listo {
		ids = make([]string, 0, len(h.Mensajes))
		for _, m := range h.Mensajes {
			ids = append(ids, m.ID)
		}
	}
	llegados, ok := LlegadosAbajo(h.Mensajes, h.anteriores)
	if h.Estado != Listo {
		ok = false // el esqueleto o un vacío: lo que se contaba era de la lista anterior
	}
	h.anteriores = ids
	if !ok || pegado {
		h.nuevosAbajo = nil
		return
	}
	if h.Resaltado != "" || len(llegados) == 0 {
		return
	}
	if h.nuevosAbajo == nil {
		h.nuevosAbajo = map[string]bool{}
	}
	for _, id := range llegados {
		h.nuevosAbajo[id] = true
	}
}

// NuevosAbajo es cuántos mensajes ajenos esperan abajo («↓ N mensajes nuevos»). Lo
// borrado mientras tanto ya no está esperando y no cuenta.
func (h *Historial) NuevosAbajo() int {
	if len(h.nuevosAbajo) == 0 || h.Estado != Listo {
		return 0
	}
	n := 0
	for _, m := range h.Mensajes {
		if h.nuevosAbajo[m.ID] {
			n++
		}
	}
	return n
}

// IrAlFinal es la pulsación de «↓ N mensajes nuevos»: baja al final y la retira.
func (h *Historial) IrAlFinal() {
	h.olvidarNuevos()
	if s, ok := h.cuerpo.(*container.Scroll); ok {
		s.ScrollToBottom()
	}
}

// olvidarNuevos retira la píldora sin rehacer la lista, que movería la vista.
func (h *Historial) olvidarNuevos() {
	h.nuevosAbajo = nil
	if h.bajar != nil {
		h.bajar.Hide()
		h.sombraBajar.Objeto().Hide()
	}
}

// VeSaltoNoLeidos dice si toca el botón «Saltar a no leído»: hay lista con separador
// de «Nuevos mensajes», no se ha usado aún (ni se ha visto el separador: verNoLeidos)
// y no está la píldora de «cargando anteriores», que va en el mismo sitio y manda.
func (h *Historial) VeSaltoNoLeidos() bool {
	return h.Estado == Listo && h.IndiceNoLeidos >= 0 && h.IndiceNoLeidos < len(h.Mensajes) &&
		!h.SaltoUsado && !h.CargandoAnteriores
}

// SaltarANoLeidos lleva la vista al separador de «Nuevos mensajes», con él arriba del
// todo (el `scrollToIndex(unreadIndex, { align: 'start' })` de la web), y retira el
// botón. Lo esconde en vez de rehacer la lista: rehacerla movería la vista que se
// acaba de colocar.
func (h *Historial) SaltarANoLeidos() {
	if h.IndiceNoLeidos < 0 {
		return
	}
	h.SaltoUsado = true
	if h.salto != nil {
		h.salto.Hide()
		h.sombraSalto.Objeto().Hide()
	}
	s, ok := h.cuerpo.(*container.Scroll)
	if !ok {
		return
	}
	c, ok := s.Content.(*fyne.Container)
	if !ok {
		return
	}
	for _, o := range c.Objects {
		if sep, es := o.(*Separador); es && sep.Acento {
			s.Offset.Y = max(0, min(sep.Position().Y, c.MinSize().Height-s.Size().Height))
			s.Refresh()
			return
		}
	}
}

// centrar trae la fila resaltada al medio de la vista.
func (h *Historial) centrar(s *container.Scroll) {
	h.centrarFila(s, func(f *FilaMensaje) bool { return f.Resaltada })
}

// centrarFila trae al medio de la vista la primera fila que cumple `es`, y la devuelve.
func (h *Historial) centrarFila(s *container.Scroll, es func(*FilaMensaje) bool) *FilaMensaje {
	c, ok := s.Content.(*fyne.Container)
	if !ok {
		return nil
	}
	for _, o := range c.Objects {
		if f, fila := o.(*FilaMensaje); fila && es(f) {
			y := f.Position().Y - (s.Size().Height-f.Size().Height)/2
			s.Offset.Y = max(0, min(y, c.MinSize().Height-s.Size().Height))
			s.Refresh()
			return f
		}
	}
	return nil
}

// filaEditando es la fila pintada del mensaje que se edita, con su caja ya montada, o nil.
func (h *Historial) filaEditando() *FilaMensaje {
	s, ok := h.cuerpo.(*container.Scroll)
	if !ok || h.EditandoID == "" {
		return nil
	}
	c, ok := s.Content.(*fyne.Container)
	if !ok {
		return nil
	}
	for _, o := range c.Objects {
		if f, fila := o.(*FilaMensaje); fila && f.Editando && f.Mensaje.ID == h.EditandoID && f.edicion != nil && f.edicion.area != nil {
			return f
		}
	}
	return nil
}

// guardarEdicion apunta lo escrito en la caja de editar antes de rehacer la lista.
func (h *Historial) guardarEdicion() {
	h.borrador, h.reenfocar = nil, false
	f := h.filaEditando()
	if f == nil {
		return
	}
	texto := f.edicion.Texto()
	h.borrador = &texto
	if c := fyne.CurrentApp().Driver().CanvasForObject(h); c != nil {
		h.reenfocar = c.Focused() == fyne.Focusable(f.edicion.area)
	}
}

// devolverFocoEdicion vuelve a poner el cursor en la caja de editar rehecha si lo tenía
// antes, sin mover la vista.
func (h *Historial) devolverFocoEdicion() {
	if !h.reenfocar {
		return
	}
	h.reenfocar = false
	s, ok := h.cuerpo.(*container.Scroll)
	if !ok {
		return
	}
	c, ok := s.Content.(*fyne.Container)
	if !ok {
		return
	}
	for _, o := range c.Objects {
		if f, fila := o.(*FilaMensaje); fila && f.Editando {
			if f.edicion == nil {
				f.Refresh() // la caja nace con el renderizador de la fila
			}
			if l := fyne.CurrentApp().Driver().CanvasForObject(h); l != nil && f.edicion != nil && f.edicion.area != nil {
				l.Focus(f.edicion.area)
			}
			return
		}
	}
}

// EnfocarEdicion trae a la vista la fila que se está editando y pone el cursor en su
// caja: es el `scrollToIndex` + `focus()` de la web al abrir la edición con ↑.
func (h *Historial) EnfocarEdicion(lienzo fyne.Canvas) {
	s, ok := h.cuerpo.(*container.Scroll)
	if !ok {
		return
	}
	f := h.centrarFila(s, func(f *FilaMensaje) bool { return f.Editando })
	if f == nil {
		return
	}
	if f.edicion == nil {
		f.Refresh() // la caja nace con el renderizador de la fila
	}
	if lienzo != nil && f.edicion != nil && f.edicion.area != nil {
		lienzo.Focus(f.edicion.area)
	}
}

// EditandoYa es `editandoYa` de lib/editarUltimo.ts: ↑ sobre el mensaje que ya está en
// edición solo devuelve el foco a su caja, sin reabrirla con el texto original.
func EditandoYa(editando, pedido string) bool { return editando != "" && editando == pedido }

// UltimoEditable es `ultimoEditable` de lib/editarUltimo.ts: el último mensaje PROPIO
// del canal que de verdad se puede editar. Fuera quedan los que aún no existen en el
// servidor (en vuelo o fallidos), las tarjetas de llamada y las encuestas y tareas.
func UltimoEditable(ms []Mensaje, yo string) (Mensaje, bool) {
	if yo == "" {
		return Mensaje{}, false
	}
	for _, m := range slices.Backward(ms) {
		if m.Autor.ID == yo && m.ID != "" && !m.Enviando && !m.Fallido && m.Tipo != Llamada && m.Tarjeta == nil {
			return m, true
		}
	}
	return Mensaje{}, false
}

// QuitarResalte apaga el resalte sin rehacer la lista ni mover la vista, que es lo que
// hace la web al pasar los 2,5 s.
func (h *Historial) QuitarResalte() {
	s, ok := h.cuerpo.(*container.Scroll)
	if !ok {
		return
	}
	c, ok := s.Content.(*fyne.Container)
	if !ok {
		return
	}
	for _, o := range c.Objects {
		if f, es := o.(*FilaMensaje); es && f.Resaltada {
			f.Resaltada = false
			f.pintarHover()
		}
	}
}

// Abajo dice si la vista está en el final de la lista (o no hay lista que desplazar).
func (h *Historial) Abajo() bool {
	s, ok := h.cuerpo.(*container.Scroll)
	return !ok || alFondo(s)
}

// alFondo dice si la vista está abajo del todo, con un píxel de holgura por el
// redondeo del desplazamiento.
// Sin tamaño todavía no se ha visto nada, y se cuenta como abajo.
func alFondo(s *container.Scroll) bool {
	return s.Size().Height == 0 || s.Offset.Y >= s.Content.MinSize().Height-s.Size().Height-1
}

// ---- La fila de mensaje ----

// AltoFilaMensaje es lo que ocupa una fila de UNA línea de texto. Es la única cuenta
// del mínimo; el alto real lo pone el cuerpo, que se reparte en líneas.
//
// Sin agrupar: `mt-2` (7) + `py-1` (3,5 ×2) + la línea del nombre (15,75) + `mt-0.5`
// (1,75) + una línea de cuerpo (19,25) = **51,25**. Agrupada: `py-0.5` (1,75 ×2) +
// 19,25 = **22,75**, que es el mínimo que dio la medida.
func AltoFilaMensaje(agrupada bool) float32 {
	if agrupada {
		return 2*RellenoAgrupada + tema.TextoBase.Linea
	}
	return AireFila + 2*RellenoFila + tema.TextoSM.Linea + AireCuerpo + tema.TextoBase.Linea
}

// MedidaFilaMensaje es lo que ocupa la fila a un ancho dado, con el cuerpo ya repartido
// en líneas y su tira de reacciones.
func MedidaFilaMensaje(f *FilaMensaje, ancho float32) fyne.Size {
	arriba, abajo, _ := f.aires()
	alto := float32(0)
	if !f.Agrupada {
		alto += tema.TextoSM.Linea
		if !f.EnHilo {
			alto += AireCuerpo
		}
	}
	if f.Editando {
		alto += MedidaEdicion(f.filasEdicion()).Height
	} else {
		alto += f.altoEnHilo() + f.altoPrioridad() + f.altoCuerpo(ancho)
		if f.editadoAparte(ancho) {
			alto += tema.TextoBase.Linea
		}
		alto += f.altoEnlaceCuerpo() + f.altoAdjuntos(ancho) + f.altoTarjeta(ancho) + f.altoEnlaces(ancho) + f.altoFallo(ancho)
	}
	if t := f.altoTira(ancho); t > 0 {
		alto += aireTira() + t
	}
	alto += f.altoAcuse(ancho) + f.altoVisto()
	if !f.Agrupada {
		// La columna del avatar también cuenta: un mensaje sin texto —un hilo cuya raíz ya
		// no se puede leer— es más bajo que su cara, y el filete de debajo la cortaba.
		alto = max(alto, AireAvatar+ui.MedidaAvatar(ui.AvatarSM).Height)
	}
	return fyne.NewSize(ancho, arriba+alto+abajo+f.altoBarraEnLinea(ancho))
}

// FilaMensaje es una fila del historial. No es `ui.FilaLista`, y la diferencia es de
// fondo: aquella es una fila de altura fija con título y subtítulo; esta AGRUPA por
// autor —la segunda de la misma persona pierde avatar y nombre y deja la hora en el
// canalón, visible al pasar—, reparte el cuerpo en las líneas que hagan falta y lleva
// su tira de reacciones debajo. Es propia de Rooms igual que en la web.
type FilaMensaje struct {
	widget.BaseWidget

	T        *i18n.Translator
	Locale   i18n.Locale
	Mensaje  Mensaje
	Agrupada bool
	// EnHilo es la fila del panel del hilo: otros aires, sin agrupar, sin «N
	// respuestas» y con la barra de acciones en su sitio del hilo (`-top-2 right-3`).
	// Las reacciones y el «…» son los mismos que en el canal (`AccionesDeMensaje.tsx`).
	EnHilo bool

	AlReaccionar func(Mensaje, string)
	AlAbrirHilo  func(Mensaje)
	AlEmojis     func(Mensaje, fyne.CanvasObject)
	// AlAcusar es «Confirmar» en un mensaje que pide acuse; nil, sin botón.
	AlAcusar func(Mensaje)
	// AlVotar vota en la tarjeta del mensaje; nil, de solo lectura.
	AlVotar func(Mensaje, string, bool)
	// Cifrado es la conversación cifrada: la tarjeta y el acuse, en solo lectura.
	Cifrado bool
	// AdjuntosDe cablea la vista de sus adjuntos; EnlacesDe da las tarjetas de sus
	// enlaces.
	AdjuntosDe func(Mensaje, *VistaAdjuntos)
	EnlacesDe  func(Mensaje) []fyne.CanvasObject
	// Menu construye las entradas del «…» de este mensaje; nil, sin menú.
	Menu func(Mensaje) []fyne.CanvasObject
	// Resaltada es `m.id === highlightId`: `bg-selected ring-2 ring-primary`.
	Resaltada bool
	// Editando cambia el texto por la caja de editarlo (`editingId === m.id`).
	Editando          bool
	AlGuardarEdicion  func(Mensaje, string)
	AlCancelarEdicion func()
	// AlCambiarAlto avisa a quien coloca las filas de que esta ha cambiado de alto sin
	// rehacerse: la barra de acciones desplegada con el dedo va en línea y la estira.
	AlCambiarAlto func()
	// AlTocar coordina el único mensaje con barra táctil abierta en el historial o hilo.
	AlTocar func()
	// Extras es lo que la fila sabe y no viaja en el mensaje (extrasfila.go), y AlDesplegar
	// avisa a quien la coloca de que se ha desplegado o recogido un texto largo.
	Extras      *ExtrasFila
	AlDesplegar func()

	// borrandose es que espera su plazo para borrarse: el Mensaje ya es el de enEspera.
	borrandose bool
	// corto es el principio de un mensaje largo, o "" si se enseña entero (texto()).
	corto      string
	textoHecho bool
	// enlaceCuerpo es «Ver más» o «Deshacer» bajo el texto, y casilla, la de elegirlo.
	enlaceCuerpo *enlaceDeFila
	casilla      *ui.Eleccion

	// encima, barraEncima e hijos dicen si el puntero está sobre la fila, sobre su
	// barra o sobre uno de sus controles; tocado es el toque del dedo (`tocado`).
	// Cualquiera de los cuatro enseña la barra de acciones.
	encima, barraEncima, tocado bool
	// focoBarra es el `focus-within` de la barra: con el foco dentro, se ve.
	focoBarra bool
	hijos     int
	barra     *BarraMensaje
	edicion   *Edicion
	// borradorEdicion, si no es nil, es el texto con que nace la caja de editar en vez
	// del cuerpo: lo que se llevaba escrito cuando un repintado rehízo la fila.
	borradorEdicion *string
	anillo          *ui.Aro

	editado    *canvas.Text
	enlaceHilo *EnlaceHilo
	// enHilo es «Respondió en un hilo · Ver el hilo» sobre una respuesta difundida.
	enHilo *LineaEnHilo
	// prioridad es la píldora de encima del texto y acuse, la fila de debajo; tarjeta,
	// la encuesta o la tarea bajo el texto.
	prioridad *Pildora
	acuse     []fyne.CanvasObject
	tarjeta   *VistaTarjeta
	// fallo es el aviso de un envío que no salió, con sus enlaces (porenviar.go).
	fallo    []fyne.CanvasObject
	adjuntos *VistaAdjuntos
	enlaces  []fyne.CanvasObject
	// visto es el «Visto» del último mensaje propio de un directo.
	visto *canvas.Text
	// siguiendo y glifoSiguiendo son el «Siguiendo» de la tira.
	siguiendo      *canvas.Text
	glifoSiguiendo fyne.CanvasObject
	fondo          *canvas.Rectangle
	avatar         *ui.Avatar
	hora           *canvas.Text
	nombre         *canvas.Text
	insignia       *ui.Insignia
	// sobreAvatar y sobreNombre son los botones que abren la ficha del autor; nil, no hay.
	sobreAvatar, sobreNombre *botonPersona
	cuerpo                   *CuerpoRico
	reacciones               []fyne.CanvasObject
	// masReaccion es el «+» del final de las reacciones.
	masReaccion *MasReaccion
	objetos     []fyne.CanvasObject
	ancho       float32
}

var (
	_ fyne.Widget       = (*FilaMensaje)(nil)
	_ desktop.Hoverable = (*FilaMensaje)(nil)
	_ fyne.Tappable     = (*FilaMensaje)(nil)
)

// AltoPara es la medida que ui.Columna necesita antes del Resize. Montar primero
// el renderer conserva en la cuenta adjuntos, tarjetas y enlaces del mensaje.
func (f *FilaMensaje) AltoPara(ancho float32) float32 {
	f.MinSize()
	return MedidaFilaMensaje(f, ancho).Height
}

// MouseIn es el `group-hover` de la fila.
func (f *FilaMensaje) MouseIn(*desktop.MouseEvent) { f.encima = true; f.pintarHover() }

// MouseMoved no hace nada: la fila entera es la diana.
func (f *FilaMensaje) MouseMoved(*desktop.MouseEvent) {}

// MouseOut apaga el `hover` de la fila.
func (f *FilaMensaje) MouseOut() { f.encima = false; f.pintarHover() }

// Tapped es el sustituto TÁCTIL del `hover`: con el dedo, tocar el mensaje despliega
// su barra y volver a tocarlo la recoge (`revelaPorToque`). Con ratón no hace nada.
//
// Desplegada así la barra va EN LÍNEA, bajo el mensaje (ver `BarraMensaje.EnLinea`): la
// fila crece y quien la coloca tiene que volver a repartir (`AlCambiarAlto`).
//
// Eligiendo mensajes, la fila entera es la diana de su casilla, también con el ratón.
func (f *FilaMensaje) Tapped(*fyne.PointEvent) {
	if f.eligiendo() {
		if f.casilla != nil {
			f.casilla.Tapped(nil)
		}
		return
	}
	if !ui.EsTactil() || f.Editando {
		return
	}
	if f.AlTocar != nil {
		f.AlTocar()
		return
	}
	f.ponerTocado(!f.tocado)
	if f.AlCambiarAlto != nil {
		f.AlCambiarAlto()
	}
}

func (f *FilaMensaje) ponerTocado(si bool) {
	if f.tocado == si {
		return
	}
	f.tocado = si
	if f.barra != nil {
		f.barra.EnLinea = f.tocado
		f.barra.Refresh()
	}
	f.pintarHover()
	f.Refresh()
}

// AireBarraEnLinea es el `pt-1` de la tira de acciones desplegada con el dedo.
var AireBarraEnLinea = tema.Espacio(1)

// barraEnLinea dice si la barra de acciones va en línea, bajo el mensaje.
func (f *FilaMensaje) barraEnLinea() bool {
	return f.tocado && f.barra != nil && f.barra.EnLinea && !f.Editando
}

// altoBarraEnLinea es lo que la tira añade a la fila a ese ancho, con su `pt-1`; cero
// si no está desplegada. Va de canalón a canalón (`basis-full`).
func (f *FilaMensaje) altoBarraEnLinea(ancho float32) float32 {
	if !f.barraEnLinea() {
		return 0
	}
	_, _, canalon := f.aires()
	return AireBarraEnLinea + MedidaBarraEnLinea(len(f.barra.botones), max(ancho-2*canalon, 0)).Height
}

// hijoEncima lo llaman los controles de la fila —reacciones, «N respuestas»— al entrar
// y salir el puntero: sobre ellos la fila sigue «encima», como en la web.
func (f *FilaMensaje) hijoEncima(si bool) {
	if si {
		f.hijos++
	} else {
		f.hijos = max(f.hijos-1, 0)
	}
	f.pintarHover()
}

// conHover dice si la fila se pinta como con el puntero encima: el fondo `bg-subtle`
// y la barra de acciones.
func (f *FilaMensaje) conHover() bool {
	return f.encima || f.barraEncima || f.hijos > 0 || f.tocado || f.focoBarra
}

func (f *FilaMensaje) pintarHover() {
	if f.fondo == nil {
		return
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	f.fondo.FillColor = color.NRGBA{}
	switch {
	case f.Resaltada, f.elegida():
		f.fondo.FillColor = tokens.SobreSRGB(tema.Color("selected", v), tema.Color("surface", v))
	case f.conHover() && !f.focoBarra, f.encima:
		// El fondo es `group-hover`: el foco en la barra la enciende, pero no tiñe.
		f.fondo.FillColor = tema.Color("bg-subtle", v)
	}
	f.fondo.Refresh()
	if f.anillo != nil {
		f.anillo.Ver(f.Resaltada)
		f.anillo.Pintar(v)
	}
	if f.barra != nil {
		// Siempre en el árbol —para que el tabulador llegue—, y apagada sin el puntero
		// ni el foco: `opacity-0`, no `display:none`.
		apagada := !f.conHover() || f.Editando
		if f.barra.Apagada != apagada {
			f.barra.Apagada = apagada
			f.barra.Refresh()
		}
	}
}

// Los aires de la fila del HILO (`ThreadPanel.tsx`): `flex gap-3 px-4 py-2`, sin el
// `mt-2` de la del canal, sin agrupar y sin el `mt-0.5` antes del texto. HOJA.
var (
	CanalonFilaHilo = tema.Espacio(4)
	RellenoFilaHilo = tema.Espacio(2)
)

// aires son el aire de arriba, el de abajo y el canalón de los lados de la fila: los
// del canal (`mt-2 py-1 px-2`, o `py-0.5` agrupada) o los del hilo.
func (f *FilaMensaje) aires() (arriba, abajo, canalon float32) {
	switch {
	case f.EnHilo:
		return RellenoFilaHilo, RellenoFilaHilo, CanalonFilaHilo
	case f.Agrupada:
		return RellenoAgrupada, RellenoAgrupada, CanalonFila
	}
	return AireFila + RellenoFila, RellenoFila, CanalonFila
}

// conEnlaceHilo dice si la fila lleva «N respuestas»: en el canal, con respuestas y
// alguien que abra el hilo. Dentro del hilo no, que ya se está en él.
func (f *FilaMensaje) conEnlaceHilo() bool {
	return !f.EnHilo && f.Mensaje.Respuestas > 0 && f.AlAbrirHilo != nil
}

// conSiguiendo dice si la fila lleva «Siguiendo»: en el canal, si se sigue su hilo.
func (f *FilaMensaje) conSiguiendo() bool { return !f.EnHilo && f.Mensaje.Siguiendo }

// LadoGlifoSiguiendo es el `size={12}` del icono de «Siguiendo».
const LadoGlifoSiguiendo float32 = 12

// medidasTira son las piezas de la tira de debajo del texto, en su orden: las reacciones,
// su «+», «N respuestas» y «Siguiendo». Salen de los datos y no de los objetos porque el
// alto de una fila se pide antes de montarla.
func (f *FilaMensaje) medidasTira(cabe float32) []fyne.Size {
	ms := make([]fyne.Size, 0, len(f.Mensaje.Reacciones)+3)
	for _, r := range f.Mensaje.Reacciones {
		ms = append(ms, MedidaReaccion(r))
	}
	if len(ms) > 0 && f.AlEmojis != nil {
		ms = append(ms, MedidaMasReaccion())
	}
	if f.conEnlaceHilo() {
		e := f.enlaceHilo
		if e == nil {
			e = &EnlaceHilo{
				Rotulo:   f.T.T("thread.replyCountInThread", i18n.Vars{"count": f.Mensaje.Respuestas}),
				Avatares: f.Mensaje.Participantes, Ultima: f.rotuloUltimaRespuesta(),
			}
		}
		m := e.Medida()
		ms = append(ms, fyne.NewSize(min(m.Width, cabe), m.Height))
	}
	if f.conSiguiendo() {
		ms = append(ms, fyne.NewSize(2*tema.Espacio(1.5)+LadoGlifoSiguiendo+tema.Espacio(1)+
			ui.Medir(f.T.T("thread.following", nil), escalonMeta, ui.Medio).Width, AltoEnlaceHilo))
	}
	return ms
}

// repartirTira es el `flex flex-wrap items-center gap-1` de la tira: dónde va cada pieza y
// cuánto ocupan todos sus renglones. Con el dedo cada renglón mide 44 y no lleva hueco
// entre ellos: el aire ya lo ponen las dianas (`pointer-coarse:gap-y-2`).
func repartirTira(ms []fyne.Size, cabe float32) (sitios []fyne.Position, alto float32) {
	for i := 0; i < len(ms); {
		if i > 0 && !ui.EsTactil() {
			alto += HuecoReacciones
		}
		fin, ancho, renglon := i, float32(0), ui.SueloTactil(0)
		for fin < len(ms) && (fin == i || ancho+ms[fin].Width <= cabe) {
			ancho += ms[fin].Width + HuecoReacciones
			renglon = max(renglon, ms[fin].Height)
			fin++
		}
		for x := float32(0); i < fin; i++ {
			sitios = append(sitios, fyne.NewPos(x, alto+(renglon-ms[i].Height)/2))
			x += ms[i].Width + HuecoReacciones
		}
		alto += renglon
	}
	return sitios, alto
}

// aireTira es el `mt-1` de la tira; con el dedo va dentro de su primer renglón.
func aireTira() float32 {
	if ui.EsTactil() {
		return 0
	}
	return AireReacciones
}

// altoTira es lo que ocupa la tira en una fila de ese ancho, o cero si no hay.
func (f *FilaMensaje) altoTira(ancho float32) float32 {
	cabe := f.cabe(ancho)
	_, alto := repartirTira(f.medidasTira(cabe), cabe)
	return alto
}

// editadoAparte dice si la coletilla no cabe detrás de la última línea y baja a la
// siguiente, que es lo que hace el navegador con un `<span>` en línea.
func (f *FilaMensaje) editadoAparte(ancho float32) bool {
	if f.coletilla() == "" || f.Editando {
		return false
	}
	return f.maquetado(ancho).finX+AireEditado+f.anchoEditado() > f.cabe(ancho)
}

// altoCuerpo es lo que ocupa el texto con su Markdown. Sin cuerpo no hay párrafo
// (`m.body ? <p>… : null`), salvo que lleve coletilla, que necesita su renglón.
func (f *FilaMensaje) altoCuerpo(ancho float32) float32 {
	if f.Mensaje.Cuerpo == "" {
		if f.coletilla() != "" {
			return tema.TextoBase.Linea
		}
		return 0
	}
	return f.maquetado(ancho).alto()
}

// filasEdicion son las filas de la caja de editar: las de lo que lleva escrito.
func (f *FilaMensaje) filasEdicion() int {
	if f.edicion != nil {
		return f.edicion.filas()
	}
	return max(1, min(FilasEdicionTope, len(partirEnLineas(f.Mensaje.Cuerpo))))
}

func (f *FilaMensaje) anchoEditado() float32 {
	return ui.Medir(f.coletilla(), escalonMeta, ui.Normal).Width
}

// altoAdjuntos es lo que ocupan los adjuntos, con su `mt-1.5`, o cero.
func (f *FilaMensaje) altoAdjuntos(ancho float32) float32 {
	if f.adjuntos == nil {
		return 0
	}
	return MedidaAdjuntos(f.adjuntos, f.cabe(ancho)).Height
}

// altoEnlaces es lo que ocupan las tarjetas de sus enlaces, cada una con su `mt-1.5`.
func (f *FilaMensaje) altoEnlaces(ancho float32) float32 {
	alto := float32(0)
	for _, e := range f.enlaces {
		alto += AireTarjetaEnlace + MedidaTarjetaEnlace(e.(*TarjetaEnlace), f.cabe(ancho)).Height //nolint:errcheck,forcetypeassert // Solo NuevaTarjetaEnlace rellena esta lista.
	}
	return alto
}

// altoTarjeta es lo que ocupa la encuesta o la tarea, con su `mt-1.5`, o cero.
func (f *FilaMensaje) altoTarjeta(ancho float32) float32 {
	if f.tarjeta == nil {
		return 0
	}
	return MedidaTarjeta(f.tarjeta, f.cabe(ancho)).Height
}

// AireEditado es el `ml-1` de «(editado)». HOJA.
var AireEditado = tema.Espacio(1)

// NuevaFilaMensaje crea la fila.
func NuevaFilaMensaje(t *i18n.Translator, l i18n.Locale, m Mensaje, agrupada bool,
	alReaccionar func(Mensaje, string),
) *FilaMensaje {
	f := &FilaMensaje{T: t, Locale: l, Mensaje: m, Agrupada: agrupada, AlReaccionar: alReaccionar}
	f.ExtendBaseWidget(f)
	return f
}

// AccessibilityLabel es quién, cuándo y qué: lo que un lector de pantalla necesita de
// una fila agrupada, que en pantalla ya no lleva ni nombre ni hora.
//
// Y cómo va, si va de camino, no salió o ya se ha visto: en pantalla es otro texto.
func (f *FilaMensaje) AccessibilityLabel() string {
	s := f.Mensaje.Autor.Nombre + ", " +
		RotuloFechaCompleta(f.Locale, f.Mensaje.Creado) + ": " + f.Mensaje.Cuerpo
	switch {
	case f.Mensaje.Enviando:
		s += ". " + f.T.T("message.sending", nil)
	case f.Mensaje.Fallido:
		s += ". " + f.T.T("message.sendFailed", nil)
	case f.Mensaje.Visto != "":
		s += ". " + f.Mensaje.Visto
	}
	return s
}

// AccessibilityRole implementa fyne.Accessible.
func (f *FilaMensaje) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

func (f *FilaMensaje) seleccionable() bool {
	return f.Extras != nil && f.Extras.AlElegir != nil && !f.EnHilo && !f.Editando &&
		f.Mensaje.ID != "" && !f.Mensaje.Enviando && !f.Mensaje.Fallido && !f.borrandose
}

// TappedSecondary entra en la selección múltiple del canal (o conmuta este mensaje) al
// mantener pulsado en el móvil o con el botón secundario.
func (f *FilaMensaje) TappedSecondary(*fyne.PointEvent) {
	if f.seleccionable() {
		f.Extras.AlElegir(f.Mensaje)
	}
}

// MantenerDisponible dice al filtro móvil si mantener pulsado el mensaje lo selecciona.
func (f *FilaMensaje) MantenerDisponible() bool { return f.seleccionable() }

// cabe es el ancho de la columna del texto: la fila menos sus canalones, la columna
// del avatar y el `gap-3`.
func (f *FilaMensaje) cabe(ancho float32) float32 {
	_, _, canalon := f.aires()
	return max(ancho-2*canalon-ColumnaAvatar-HuecoFila, 0)
}

// partirEnLineas corta por `\n`, que es lo que conserva `whitespace-pre-wrap`.
func partirEnLineas(s string) []string {
	var out []string
	ini := 0
	for i := range len(s) {
		if s[i] == '\n' {
			out = append(out, s[ini:i])
			ini = i + 1
		}
	}
	return append(out, s[ini:])
}

// CreateRenderer compone la fila. Solo primitivas y widgets de `ui`.
//
//nolint:gocyclo // Cada rama crea una pieza visual opcional de la fila de mensaje.
func (f *FilaMensaje) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	f.fondo = canvas.NewRectangle(color.NRGBA{})
	f.fondo.CornerRadius = tema.RadioMD
	if f.EnHilo {
		f.fondo.CornerRadius = 0 // la fila del hilo es `hover:bg-bg-subtle` sin `rounded-md`
	}
	// El anillo del mensaje enlazado es el `ring-2 ring-primary` de la hoja: un aro de
	// 2 px pegado a la caja, que es lo que dibuja `ui.Aro` sin hueco.
	f.anillo = ui.NuevoAroCon("primary", tema.RadioMD, ui.SinHueco, v)
	f.objetos = append(f.anillo.Objetos(), f.fondo)

	if f.Agrupada {
		// La hora, en el canalón del avatar y alineada a la derecha. En la web aparece
		// al pasar por encima (`opacity-0 group-hover:opacity-100`) y SIEMPRE con el
		// dedo (`pointer-coarse:opacity-100`): con el dedo el `hover` no llega nunca y
		// la hora de un mensaje agrupado es justo lo que se busca al releer. Aquí se
		// queda puesta, que es el caso táctil, y no se apaga: esconderla detrás del
		// ratón en un teléfono es perderla.
		f.hora = ui.Texto(RotuloHora(f.Locale, f.Mensaje.Creado), escalonMeta, ui.Normal,
			tema.Color("text-subtle", v))
		f.objetos = append(f.objetos, f.hora)
	} else {
		f.avatar = ui.NuevoAvatar(f.Mensaje.Autor.Nombre).Con(ui.AvatarSM)
		f.nombre = ui.Texto(f.Mensaje.Autor.Nombre, tema.TextoSM, ui.SemiNegrita,
			tema.Color("text", v))
		f.hora = ui.Texto(RotuloHora(f.Locale, f.Mensaje.Creado), escalonMeta, ui.Normal,
			tema.Color("text-subtle", v))
		f.objetos = append(f.objetos, f.avatar, f.nombre, f.hora)
		if f.Mensaje.Autor.Bot {
			// «BOT» es TEXTO y no solo un color: marca los mensajes de webhooks y hay
			// que poder leerlo (WCAG 1.4.1).
			f.insignia = ui.NuevaInsignia(f.T.T("message.bot", nil), ui.InsigniaNeutra)
			f.objetos = append(f.objetos, f.insignia)
		}
		f.montarPersona()
	}
	f.montarLineaEnHilo()
	if f.Mensaje.Prioridad != Normal && !f.EnHilo {
		f.prioridad = NuevaPildoraPrioridad(f.T, f.Mensaje.Prioridad)
		f.objetos = append(f.objetos, f.prioridad)
	}
	f.cuerpo = NuevoCuerpoRico(f.texto(), f.Mensaje.Menciones)
	f.cuerpo.Autor = f.Mensaje.Autor.Nombre
	if f.Extras != nil {
		f.cuerpo.Canales, f.cuerpo.AlCanal, f.cuerpo.alEncima = f.Extras.Canales, f.Extras.AlCanal, f.hijoEncima
	}
	f.cuerpo.T = f.T
	f.cuerpo.AlCopiar = func(s string) { fyne.CurrentApp().Clipboard().SetContent(s) }
	switch {
	case f.Mensaje.Enviando:
		f.cuerpo.Tinta = "text-muted"
	case f.Mensaje.Plegado:
		f.cuerpo.Tinta = "text-subtle"
	}
	f.objetos = append(f.objetos, f.cuerpo)
	if s := f.coletilla(); s != "" {
		f.editado = ui.Texto(s, escalonMeta, ui.Normal,
			tema.Color("text-subtle", v))
		f.objetos = append(f.objetos, f.editado)
	}
	f.montarEnlaceCuerpo()
	for _, r := range f.Mensaje.Reacciones {
		p := NuevaReaccion(f.T, r, func() {
			if f.AlReaccionar != nil {
				f.AlReaccionar(f.Mensaje, r.Emoji)
			}
		})
		p.alEncima = f.hijoEncima
		o := p.ConPista()
		f.reacciones = append(f.reacciones, o)
		f.objetos = append(f.objetos, o)
	}
	if len(f.reacciones) > 0 && f.AlEmojis != nil {
		var mas *MasReaccion
		mas = NuevoMasReaccion(f.T, func() { f.AlEmojis(f.Mensaje, mas) })
		mas.alEncima = f.hijoEncima
		f.masReaccion = mas
		f.objetos = append(f.objetos, mas)
	}
	if f.conEnlaceHilo() {
		f.enlaceHilo = NuevoEnlaceHilo(
			f.T.T("thread.replyCountInThread", i18n.Vars{"count": f.Mensaje.Respuestas}),
			func() { f.AlAbrirHilo(f.Mensaje) },
		).
			ConIndicador(f.Mensaje.Participantes, f.rotuloUltimaRespuesta())
		f.enlaceHilo.alEncima = f.hijoEncima
		f.objetos = append(f.objetos, f.enlaceHilo)
	}
	if f.conSiguiendo() {
		// Texto e icono, nunca solo color: `sytue-meta font-medium` con ThreadsGlyph.
		f.glifoSiguiendo = dibujo(glifoHilos, LadoGlifoSiguiendo, "text-subtle", v).Objeto()
		f.siguiendo = ui.Texto(f.T.T("thread.following", nil), escalonMeta, ui.Medio, tema.Color("text-subtle", v))
		f.objetos = append(f.objetos, f.glifoSiguiendo, f.siguiendo)
	}
	if len(f.Mensaje.Adjuntos) > 0 {
		f.adjuntos = NuevaVistaAdjuntos(f.T, f.Mensaje.Adjuntos)
		if f.AdjuntosDe != nil {
			f.AdjuntosDe(f.Mensaje, f.adjuntos)
		}
		f.objetos = append(f.objetos, f.adjuntos)
	}
	if f.Mensaje.Tarjeta.Visible() {
		var votar func(string, bool)
		if f.AlVotar != nil && !f.Mensaje.Enviando && !f.Mensaje.Fallido {
			votar = func(valor string, poner bool) { f.AlVotar(f.Mensaje, valor, poner) }
		}
		f.tarjeta = NuevaVistaTarjeta(f.T, f.Locale, f.Mensaje.Tarjeta, votar)
		f.tarjeta.Cifrado = f.Cifrado
		f.objetos = append(f.objetos, f.tarjeta)
	}
	if f.EnlacesDe != nil && !f.EnHilo {
		f.enlaces = f.EnlacesDe(f.Mensaje)
		f.objetos = append(f.objetos, f.enlaces...)
	}
	f.montarFallo()
	f.montarAcuse()
	f.montarVisto()
	f.montarEdicion()
	f.montarCasilla()
	f.montarBarra()
	r := &filaMensajeRenderer{f: f}
	r.Refresh()
	return r
}

type filaMensajeRenderer struct{ f *FilaMensaje }

func (r *filaMensajeRenderer) MinSize() fyne.Size {
	return MedidaFilaMensaje(r.f, r.f.ancho)
}

func (r *filaMensajeRenderer) Objects() []fyne.CanvasObject { return r.f.objetos }
func (r *filaMensajeRenderer) Destroy()                     {}

// colocarBarra pone las acciones: en línea, lo último de la fila, dentro de su relleno y de
// canalón a canalón; si no, flotando sobre la esquina.
func (r *filaMensajeRenderer) colocarBarra(t fyne.Size, margen float32) {
	f := r.f
	if f.barraEnLinea() {
		_, abajo, lados := f.aires()
		m := MedidaBarraEnLinea(len(f.barra.botones), max(t.Width-2*lados, 0))
		f.barra.Move(fyne.NewPos(lados, t.Height-abajo-m.Height))
		f.barra.Resize(m)
		return
	}
	m := f.barra.MinSize()
	arriba, derecha := ArribaBarraMensaje, DerechaBarraMensaje
	if f.EnHilo {
		arriba, derecha = ArribaBarraHilo, DerechaBarraHilo
	}
	f.barra.Move(fyne.NewPos(t.Width-derecha-m.Width, margen-arriba))
	f.barra.Resize(m)
}

// Layout coloca canalón, avatar, cabecera y cuerpo.
func (r *filaMensajeRenderer) Layout(t fyne.Size) {
	f := r.f
	f.ancho = t.Width
	// El fondo del `hover` y la barra son los del `div` de la fila, que en la web no
	// incluye su `mt-2`.
	margen := float32(0)
	if !f.Agrupada && !f.EnHilo {
		margen = AireFila
	}
	f.fondo.Move(fyne.NewPos(0, margen))
	f.fondo.Resize(fyne.NewSize(t.Width, max(t.Height-margen, 0)))
	f.anillo.ColocarEn(fyne.NewPos(0, margen), fyne.NewSize(t.Width, max(t.Height-margen, 0)))
	if f.barra != nil {
		r.colocarBarra(t, margen)
	}

	y, _, canalon := f.aires()
	x := canalon + ColumnaAvatar + HuecoFila

	switch {
	case f.Agrupada:
		// `pt-1 text-right leading-4` dentro de la columna de 31,5.
		ancho := ui.Medir(f.hora.Text, escalonMeta, ui.Normal).Width
		ui.ColocarTexto(f.hora, escalonMeta, canalon+ColumnaAvatar-ancho, y)
		f.hora.Hidden = f.casilla != nil
		r.colocarCasilla(canalon, y, tema.TextoBase.Linea)
	default:
		f.avatar.Move(fyne.NewPos(canalon, y+AireAvatar))
		f.avatar.Resize(ui.MedidaAvatar(ui.AvatarSM))
		f.avatar.Hidden = f.casilla != nil
		r.colocarCasilla(canalon, y, tema.TextoSM.Linea)
		// La línea del nombre: nombre, insignia y hora, alineados por la BASE, que es
		// lo que hace `items-baseline` con dos escalones distintos.
		nx := x
		anchoNombre := ui.Truncar(f.nombre, f.Mensaje.Autor.Nombre, tema.TextoSM, ui.SemiNegrita,
			max(t.Width-canalon-nx, 0))
		ui.ColocarTexto(f.nombre, tema.TextoSM, nx, y)
		f.colocarPersona(fyne.NewPos(nx, y), anchoNombre)
		nx += anchoNombre + HuecoNombre
		if f.insignia != nil {
			m := ui.MedidaInsignia(f.insignia.Texto)
			f.insignia.Move(fyne.NewPos(nx, y+(tema.TextoSM.Linea-m.Height)/2))
			f.insignia.Resize(m)
			nx += m.Width + HuecoNombre
		}
		ui.ColocarTexto(f.hora, escalonMeta, nx, y+(tema.TextoSM.Linea-escalonMeta.Linea))
		y += tema.TextoSM.Linea
		if !f.EnHilo {
			y += AireCuerpo
		}
	}

	if f.edicion != nil {
		f.cuerpo.Hide()
		if f.enlaceCuerpo != nil {
			f.enlaceCuerpo.Hide()
		}
		if f.prioridad != nil {
			f.prioridad.Hide()
		}
		if f.enHilo != nil {
			f.enHilo.Hide()
		}
		m := MedidaEdicion(f.edicion.filas())
		f.edicion.Move(fyne.NewPos(x, y))
		f.edicion.Resize(fyne.NewSize(f.cabe(t.Width), m.Height))
		y += m.Height
		r.colocarAcuse(x, r.colocarTira(x, y))
		return
	}
	if f.enHilo != nil {
		m := f.enHilo.MinSize()
		f.enHilo.Show()
		f.enHilo.Move(fyne.NewPos(x, y))
		f.enHilo.Resize(fyne.NewSize(min(m.Width, f.cabe(t.Width)), m.Height))
		y += m.Height + AireLineaEnHilo
	}
	if f.prioridad != nil {
		m := MedidaPildora(f.prioridad)
		f.prioridad.Show()
		f.prioridad.Move(fyne.NewPos(x, y))
		f.prioridad.Resize(m)
		y += m.Height + AirePrioridad
	}
	altoCuerpo := f.altoCuerpo(t.Width)
	f.cuerpo.Show()
	f.cuerpo.Move(fyne.NewPos(x, y))
	f.cuerpo.Resize(fyne.NewSize(f.cabe(t.Width), altoCuerpo))
	y += altoCuerpo
	if f.editado != nil {
		// «(editado)» sigue a la última línea, en su base, o baja a la siguiente.
		ultima := f.maquetado(t.Width).finX
		ex, ey := x+ultima+AireEditado, y-tema.TextoBase.Linea
		if f.editadoAparte(t.Width) {
			ex, ey = x, y
			y += tema.TextoBase.Linea
		}
		ui.ColocarTexto(f.editado, escalonMeta, ex, ey+(tema.TextoBase.Linea-escalonMeta.Linea)/2)
	}
	if f.enlaceCuerpo != nil {
		alto := f.altoEnlaceCuerpo()
		f.enlaceCuerpo.Move(fyne.NewPos(x, y))
		f.enlaceCuerpo.Resize(fyne.NewSize(min(ui.MedidaEnlace(&f.enlaceCuerpo.Enlace).Width, f.cabe(t.Width)), alto))
		y += alto
	}
	if f.adjuntos != nil {
		alto := f.altoAdjuntos(t.Width)
		f.adjuntos.Move(fyne.NewPos(x, y))
		f.adjuntos.Resize(fyne.NewSize(f.cabe(t.Width), alto))
		y += alto
	}
	if f.tarjeta != nil {
		alto := f.altoTarjeta(t.Width)
		f.tarjeta.Move(fyne.NewPos(x, y))
		f.tarjeta.Resize(fyne.NewSize(f.cabe(t.Width), alto))
		y += alto
	}
	for _, e := range f.enlaces {
		c := e.(*TarjetaEnlace) //nolint:errcheck,forcetypeassert // Solo NuevaTarjetaEnlace rellena esta lista.
		m := MedidaTarjetaEnlace(c, f.cabe(t.Width))
		y += AireTarjetaEnlace
		c.Move(fyne.NewPos(x, y))
		c.Resize(m)
		y += m.Height
	}
	y = f.colocarFallo(x, y)

	r.colocarAcuse(x, r.colocarTira(x, y))
}

// colocarCasilla la centra en la columna del avatar, a la altura del primer renglón.
func (r *filaMensajeRenderer) colocarCasilla(x, y, renglon float32) {
	if c := r.f.casilla; c != nil {
		m := c.MinSize()
		c.Move(fyne.NewPos(x+(ColumnaAvatar-m.Width)/2, y+(renglon-m.Height)/2))
		c.Resize(m)
	}
}

// colocarAcuse pone la fila del acuse (`mt-1.5 flex items-center gap-2`) a partir de y, y
// «Visto» debajo.
func (r *filaMensajeRenderer) colocarAcuse(x, y float32) {
	f := r.f
	f.colocarVisto(y + f.altoAcuse(f.ancho))
	if len(f.acuse) == 0 {
		return
	}
	y += AireAcuse
	colocarEnvuelto(f.acuse, x, y, f.cabe(f.ancho), HuecoAcuse, true)
}

// colocarTira pone las reacciones y «N respuestas» debajo del texto, y devuelve dónde
// acaba.
func (r *filaMensajeRenderer) colocarTira(x, y float32) float32 {
	f := r.f
	cabe := f.cabe(f.ancho)
	ms := f.medidasTira(cabe)
	if len(ms) == 0 {
		return y
	}
	sitios, alto := repartirTira(ms, cabe)
	y += aireTira()
	piezas := slices.Clone(f.reacciones)
	if f.masReaccion != nil {
		piezas = append(piezas, f.masReaccion)
	}
	if f.enlaceHilo != nil {
		piezas = append(piezas, f.enlaceHilo)
	}
	for i, p := range piezas[:min(len(piezas), len(ms))] {
		p.Move(sitios[i].AddXY(x, y))
		p.Resize(ms[i])
	}
	if f.siguiendo != nil {
		s, m := sitios[len(ms)-1].AddXY(x+tema.Espacio(1.5), y), ms[len(ms)-1] // `px-1.5`, y `gap-1` tras el icono
		f.glifoSiguiendo.Move(s.AddXY(0, (m.Height-LadoGlifoSiguiendo)/2))
		f.glifoSiguiendo.Resize(fyne.NewSize(LadoGlifoSiguiendo, LadoGlifoSiguiendo))
		ui.ColocarTexto(f.siguiendo, escalonMeta, s.X+LadoGlifoSiguiendo+tema.Espacio(1), s.Y+(m.Height-escalonMeta.Linea)/2)
	}
	return y + alto
}

// Refresh repinta con los colores del tema y rehace la disposición.
func (r *filaMensajeRenderer) Refresh() {
	f := r.f
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if f.nombre != nil {
		f.nombre.Color = tema.Color("text", v)
		f.nombre.Refresh()
	}
	if f.hora != nil {
		f.hora.Color = tema.Color("text-subtle", v)
		f.hora.Refresh()
	}
	f.cuerpo.Refresh()
	if f.editado != nil {
		f.editado.Color = tema.Color("text-subtle", v)
		f.editado.Refresh()
	}
	if f.visto != nil {
		f.visto.Color = tema.Color("text-subtle", v)
		f.visto.Refresh()
	}
	f.pintarHover() // el fondo y el anillo del resalte, y la barra si está encima
	r.Layout(f.Size())
}

// montarEdicion pone la caja de editar en la fila que se edita, con el texto del
// mensaje o el borrador que se llevaba escrito antes de rehacerla.
func (f *FilaMensaje) montarEdicion() {
	if !f.Editando {
		return
	}
	original := f.Mensaje.Cuerpo
	if f.borradorEdicion != nil {
		original = *f.borradorEdicion
	}
	f.edicion = NuevaEdicion(f.T, original,
		func(s string) {
			if f.AlGuardarEdicion != nil {
				f.AlGuardarEdicion(f.Mensaje, s)
			}
		}, f.AlCancelarEdicion)
	f.objetos = append(f.objetos, f.edicion)
}

// montarBarra pone la barra de acciones, escondida hasta el `hover`. Va la ÚLTIMA de
// los objetos para pintarse encima de la fila, y sale por arriba de ella como el
// `-top-3.5` de la web; en el hilo, `-top-2 right-3` y sin «Responder en un hilo»,
// que ya se está en él (`ThreadPanel.tsx`).
func (f *FilaMensaje) montarBarra() {
	if f.Mensaje.Enviando || f.Mensaje.Fallido || f.borrandose || f.eligiendo() ||
		(f.AlReaccionar == nil && f.AlAbrirHilo == nil && f.Menu == nil) {
		return
	}
	b := NuevaBarraMensaje(f.T)
	if f.Extras != nil {
		b.Recientes = f.Extras.Recientes
	}
	if f.AlReaccionar != nil {
		b.AlReaccionar = func(e string) { f.AlReaccionar(f.Mensaje, e) }
		if f.AlEmojis != nil {
			b.AlEmojis = func(d fyne.CanvasObject) { f.AlEmojis(f.Mensaje, d) }
		}
	}
	if f.AlAbrirHilo != nil {
		b.AlHilo = func() { f.AlAbrirHilo(f.Mensaje) }
	}
	if f.Menu != nil {
		b.Menu = func() []fyne.CanvasObject { return f.Menu(f.Mensaje) }
	}
	b.AlEncima = func(si bool) {
		f.barraEncima = si
		f.pintarHover()
	}
	b.AlFoco = func(si bool) {
		f.focoBarra = si
		f.pintarHover()
	}
	b.Apagada = true
	f.barra = b
	f.objetos = append(f.objetos, b)
}

// ---- El separador de día y el de «Nuevos mensajes» ----

// Medidas del separador. MEDIDO: la píldora sale 17,5 de alto (14 de caja de línea
// más `py-0.5` por lado) y el bloque 45,5 con su `my-4`.
var (
	// AltoPildora es `text-xs` con `py-0.5`.
	AltoPildora = tema.TextoXS.Linea + 2*RellenoPildora
)

// Separador es la línea con una píldora en medio. Sirve para los dos: el de día
// —filete `border`, píldora de `surface` con el texto en `text-muted`— y el de
// «Nuevos mensajes», que va entero en `primary` porque marca dónde te quedaste.
type Separador struct {
	widget.BaseWidget

	Rotulo string
	// Acento es el de «Nuevos mensajes».
	Acento bool

	izq, der *canvas.Rectangle
	caja     *ui.Caja
	texto    *canvas.Text
	objetos  []fyne.CanvasObject
}

var _ fyne.Widget = (*Separador)(nil)

// NuevoSeparador crea el separador con su rótulo ya traducido.
func NuevoSeparador(rotulo string, acento bool) *Separador {
	s := &Separador{Rotulo: rotulo, Acento: acento}
	s.ExtendBaseWidget(s)
	return s
}

// AccessibilityLabel es el rótulo; en la web es un `role="separator"` con su
// `aria-label`.
func (s *Separador) AccessibilityLabel() string { return s.Rotulo }

// AccessibilityRole implementa fyne.Accessible.
func (s *Separador) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

// MedidaSeparador es lo que ocupa de alto, con su margen.
func MedidaSeparador(acento bool) float32 {
	aire := AireDia
	if acento {
		aire = AireNoLeidos
	}
	return 2*aire + AltoPildora
}

func (s *Separador) tokens() (filete, fondo, tinta string) {
	if s.Acento {
		return "primary", "primary", "on-primary"
	}
	return "border-subtle", "surface-raised", "text-muted"
}

// CreateRenderer compone las dos líneas y la píldora.
func (s *Separador) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	filete, fondo, tinta := s.tokens()
	borde := tema.Color("border", v)
	if s.Acento {
		borde = color.NRGBA{}
	}
	s.izq = canvas.NewRectangle(tema.Color(filete, v))
	s.der = canvas.NewRectangle(tema.Color(filete, v))
	s.caja = ui.NuevaCaja(tema.Color(fondo, v), borde, tema.RadioSM) // etiqueta, no píldora (2026-12-20)
	s.texto = ui.Texto(s.Rotulo, tema.TextoXS, ui.SemiNegrita, tema.Color(tinta, v))
	s.objetos = []fyne.CanvasObject{s.izq, s.der}
	s.objetos = append(s.objetos, s.caja.Objetos()...)
	s.objetos = append(s.objetos, s.texto)
	r := &separadorRenderer{s: s}
	r.Refresh()
	return r
}

type separadorRenderer struct{ s *Separador }

func (r *separadorRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, MedidaSeparador(r.s.Acento))
}
func (r *separadorRenderer) Objects() []fyne.CanvasObject { return r.s.objetos }
func (r *separadorRenderer) Destroy()                     {}

// Layout centra la píldora y reparte las dos líneas a los lados (`flex-1`).
func (r *separadorRenderer) Layout(t fyne.Size) {
	s := r.s
	aire := AireDia
	if s.Acento {
		aire = AireNoLeidos
	}
	anchoTexto := ui.Medir(s.Rotulo, tema.TextoXS, ui.SemiNegrita).Width
	anchoPildora := anchoTexto + 2*CanalonPildora
	lado := max((t.Width-anchoPildora)/2-HuecoSeparador, 0)
	medio := aire + AltoPildora/2

	s.izq.Move(fyne.NewPos(0, medio-tema.Borde/2))
	s.izq.Resize(fyne.NewSize(lado, tema.Borde))
	s.der.Move(fyne.NewPos(t.Width-lado, medio-tema.Borde/2))
	s.der.Resize(fyne.NewSize(lado, tema.Borde))

	x := lado + HuecoSeparador
	ui.MoverCaja(s.caja, fyne.NewPos(x, aire), fyne.NewSize(anchoPildora, AltoPildora))
	ui.ColocarTexto(s.texto, tema.TextoXS, x+CanalonPildora, aire+RellenoPildora)
}

// Refresh repinta con los colores del tema actual.
func (r *separadorRenderer) Refresh() {
	s := r.s
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	filete, fondo, tinta := s.tokens()
	borde := tema.Color("border", v)
	if s.Acento {
		borde = color.NRGBA{}
	}
	s.izq.FillColor = tema.Color(filete, v)
	s.izq.Refresh()
	s.der.FillColor = tema.Color(filete, v)
	s.der.Refresh()
	s.caja.Pintar(tema.Color(fondo, v), borde)
	s.texto.Color = tema.Color(tinta, v)
	s.texto.Refresh()
	r.Layout(s.Size())
}
