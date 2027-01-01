// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"image"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// El lector (`MessageReader.tsx`): la columna de la derecha.
//
// # Qué está medido y qué no
//
// El ESTADO VACÍO sí: es lo que producción enseñaba en el barrido del 2026-09-21, con
// el título en `sytue-h4` en y = 441,5, la descripción en dos líneas en y = 474,75 y
// el botón de 94 × 28 en y = 530,75, todo centrado en x = 910. Lo pinta `ui.Vacio`,
// que ya clava esa composición (`gap-3` más el `mt-2` de la acción).
//
// Aquel barrido se hizo SIN la ilustración, que entonces no se pintaba. Con el
// `emptyMail` de 160 × 128 (`<Illustration>` a su `size` por defecto) el bloque crece
// 128 + `mb-2` + `gap-3` = 145,5 y, centrado, todo baja la mitad: el spot arriba en
// y = 368,75, el título en 514,25, la descripción en 547,5 y el botón en 603,5. Esas
// cuatro son de origen «hoja» (las clases de EmptyState.tsx), no medidas: quien vuelva
// a pasar la sonda, que las ate.
//
// El hilo abierto NO está medido, y aquí se dice: abrir una conversación marca el
// correo como leído, o sea que escribe en producción, y la sonda de medidas no
// escribe. Todos los números del hilo salen de las CLASES de `MessageReader.tsx`
// —origen «hoja»— y llevan su clase escrita al lado. Quien pueda medirlo contra un
// buzón de pruebas, que lo ate.
const (
	// MargenLector es el `sm:px-6` de la cabecera, RellenoLector su `sm:py-4` y
	// AireAcciones el `mt-3` sobre la fila de botones. Hoja.
	MargenLector  float32 = 6 * 0.25 * tema.Rem
	RellenoLector float32 = 4 * 0.25 * tema.Rem
	AireAcciones  float32 = 3 * 0.25 * tema.Rem
	// HuecoAcciones es el `gap-2` entre los botones de la cabecera y entre el asunto
	// y la cuenta de mensajes. Hoja.
	HuecoAcciones float32 = 2 * 0.25 * tema.Rem
	// MargenTarjeta es el `px-5` de una tarjeta de mensaje y RellenoTarjeta su `py-4`.
	// Hoja.
	MargenTarjeta  float32 = 5 * 0.25 * tema.Rem
	RellenoTarjeta float32 = 4 * 0.25 * tema.Rem
	// HuecoTarjetas es el `gap-3` entre el avatar, el texto y el galón de la cabecera de
	// una tarjeta. Hoja.
	HuecoTarjetas float32 = 3 * 0.25 * tema.Rem
	// HuecoHilo es el `sm:gap-2` del hilo y los otros tres, el `h-3 w-0.5 ms-8` del conector
	// que lleva cada mensaje por encima menos el primero (`hidden sm:block`). Hoja.
	HuecoHilo     float32 = 2 * 0.25 * tema.Rem
	altoConector  float32 = 3 * 0.25 * tema.Rem
	anchoConector float32 = 0.5 * 0.25 * tema.Rem
	xConector     float32 = 8 * 0.25 * tema.Rem
	// CuerpoLector es el `py-6` del hilo. Hoja.
	CuerpoLector float32 = 6 * 0.25 * tema.Rem
	// TallaGlifoLector es el `size = 16` por defecto de `<Glyph>`, y TallaGalon el
	// `size={18}` del galón que pliega una tarjeta.
	TallaGlifoLector float32 = 16
	TallaGalon       float32 = 18
)

// Lector es la columna de la derecha en sus seis estados.
type Lector struct {
	widget.BaseWidget

	T      *i18n.Translator
	Locale i18n.Locale
	Ahora  func() time.Time
	// Logo es el del remitente de una tarjeta, como en la bandeja (Buzon.LogoDe).
	Logo func(correo string) image.Image

	// Conversacion es el hilo abierto. Vacía (sin mensajes) es el estado «elige una».
	Conversacion Conversacion
	Estado       Estado
	// SoloLectura es un buzón compartido o la falta de red: se quedan Responder,
	// Responder a todos y Reenviar, que solo abren un borrador.
	SoloLectura bool
	// Cuerpo dice lo que ya se ha leído de un mensaje; `false` es que todavía no ha
	// llegado. Lo pone el Buzón: el lector no habla con el servicio.
	Cuerpo func(id string) (Cuerpo, bool)

	// Acciones son las del triaje, compartidas con la lista.
	Acciones *Acciones
	// Baja dice que el último mensaje es de una lista y ofrece darse de baja
	// (List-Unsubscribe); DandoDeBaja, que la petición está en camino.
	Baja, DandoDeBaja bool
	AlDarseDeBaja     func(Mensaje)
	// AlCrearEvento es «Crear evento»: el intent del Hub que abre Sytue Calendar con
	// el evento ya relleno. Nil, no hay botón. CreandoEvento es la petición en camino.
	AlCrearEvento func(Mensaje)
	CreandoEvento bool
	// AlCompartirEnRooms es «Compartir en Rooms», en «Más acciones». Nil, no se ofrece.
	AlCompartirEnRooms func(Mensaje)
	// AlCopiarDireccion es «Copiar la dirección» del remitente. Nil, no se ofrece.
	AlCopiarDireccion func(direccion string)
	// AlCopiarEnlace copia la dirección de un enlace del cuerpo. Nil, no se ofrece.
	AlCopiarEnlace func(destino string)
	// Silenciada y PospuestaHasta son el estado del hilo abierto (posponer.go): «Más
	// acciones» ofrece deshacerlo y «Posponer» pasa a «Cambiar la fecha». Cero: ni
	// silenciado ni pospuesto.
	Silenciada     bool
	PospuestaHasta time.Time
	// botonEtiquetar y botonMover son los disparadores de los menús del triaje, que
	// los atajos «l» y «v» pulsan. Nil cuando la cabecera no los lleva.
	botonEtiquetar, botonMover *ui.Boton
	// botonMas es el «⋯»: de él salen las hojas del teléfono, y a él vuelve el foco al cerrar
	// «Buscar en la conversación».
	botonMas *ui.Boton
	// AlNavegar es «Más reciente» (`false`) y «Más antigua» (`true`) en la fila del
	// asunto: lo que hacen j/k (`Buzon.moverCursor`), para quien lee con el dedo y no
	// quiere volver a la lista. Nil, no hay botones. HayAnterior y HaySiguiente los
	// encienden (apagados en los extremos) y CargandoSiguiente es la página siguiente
	// en camino tras pulsar «Más antigua» en la última cargada.
	AlNavegar                                    func(siguiente bool)
	HayAnterior, HaySiguiente, CargandoSiguiente bool
	// Los adjuntos y el pie de cada mensaje: descargar, guardar en Drive (nil: no se
	// ofrece) y el original. Guardando son los adjuntos en camino a Drive, por
	// `claveAdjunto`: su botón se apaga mientras tanto.
	AlDescargarAdjunto func(Mensaje, AdjuntoVisible)
	AlGuardarEnDrive   func(Mensaje, AdjuntoVisible)
	AlOriginal         func(Mensaje)
	Guardando          map[string]bool
	// Lo demás de un mensaje (lector_acciones.go, vista_previa.go): enseñar un adjunto,
	// bajarlos todos, copiar el código que trae y su menú «⋯». Nil, no se ofrece.
	// DescargandoTodo son los mensajes cuyo ZIP de «Descargar todo» se está armando.
	AlVerAdjunto                                      func(Mensaje, AdjuntoVisible)
	AlDescargarTodo                                   func(Mensaje, []AdjuntoVisible)
	DescargandoTodo                                   map[string]bool
	AlCopiarCodigo                                    func(codigo string)
	AlReenviarAdjunto, AlUsarComoNuevo, AlVerOriginal func(Mensaje)
	// Fijar y «Avisar si no responden» (recordatorios.go), en «Más acciones». Los pone el
	// Buzón para el hilo abierto: nil, no se ofrecen. Fijada, que ya lo está.
	AlFijar, AlSeguir func()
	Fijada            bool
	// AvisaEl es cuándo se avisará si nadie contesta; cero, no se sigue. AlNoSeguir lo quita.
	AvisaEl    time.Time
	AlNoSeguir func()
	// AlAbrirEnlace abre un enlace del cuerpo (`https://…` o `mailto:…`) al pulsarlo.
	// Nil, los enlaces se pintan pero no se abren.
	AlAbrirEnlace func(destino string)
	destinoVisto  string // el del enlace que hay bajo el puntero (verDestino)
	// El cuerpo con formato (formato_lector.go). Imagen da la imagen de un `src` del
	// mensaje (remotas: si las suyas se ven); ImagenesVisibles dice si se ven y
	// AlVerImagenes las enseña (siempre: también las de su remitente). VersionImagenes
	// cambia al llegar una imagen. Nil: el cuerpo es de texto, como siempre. Confiable dice si
	// se puede ofrecer «siempre»: nil o falso, solo las de este mensaje.
	Imagen           func(m Mensaje, src string, remotas bool) image.Image
	ImagenesVisibles func(m Mensaje) bool
	AlVerImagenes    func(m Mensaje, siempre bool)
	Confiable        func(m Mensaje) bool
	VersionImagenes  int
	// Invitacion es la invitación de calendario de un mensaje y AlContestar su
	// Sí/Quizá/No (formato_lector.go). Nil: no hay tarjeta de invitación.
	Invitacion  func(m Mensaje) (inv *ResumenInvitacion, elegida string, sinAviso bool, enCamino string)
	AlContestar func(m Mensaje, respuesta string)

	AlResponder func(Mensaje, Respuesta)
	// AlCitar responde a un mensaje citando solo lo elegido de él (elegir_texto.go).
	AlCitar func(Mensaje, string)
	elector *ui.Elector // el que tiene la selección del hilo
	// La respuesta rápida al pie del hilo (respuesta_rapida.go). AlEnviarRapida la manda:
	// avisa de que está en ello y, si sale, de que ha salido. AlResponderCon abre el redactor
	// con lo ya escrito y AlDescartarRapida ofrece deshacer. Nil las dos primeras: no se ofrece.
	AlEnviarRapida    func(m Mensaje, modo Respuesta, texto string, enviando func(bool), salio func())
	AlResponderCon    func(m Mensaje, modo Respuesta, escrito string)
	AlDescartarRapida func(deshacer func())
	// EsPropia dice si una dirección es de quien lee: en «A todos» no se nombra a sí mismo.
	EsPropia     func(correo string) bool
	rapidas      map[string]*rapidaAMedias
	AlRedactar   func()
	AlReintentar func()
	// ATodos es «Respuesta por defecto: responder a todos» de Ajustes, y VaAMas dice si a
	// un mensaje lo recibe alguien más que uno mismo: solo entonces cambia algo (principal).
	ATodos bool
	VaAMas func(Mensaje) bool
	// Tamano es el del cuerpo de los mensajes, en tanto por ciento; cero, 100. AlTamano lo
	// cambia desde «Más acciones». Nil, no se ofrece.
	Tamano   int
	AlTamano func(int)
	// FalloHilo dice que no se ha podido leer el hilo entero: se ven solo los mensajes de la
	// carpeta, y se dice.
	FalloHilo bool
	// AlReleer vuelve a leer un mensaje cuyo cuerpo no se pudo cargar.
	AlReleer func(id string)
	// PrimeraVez dice que quien manda ese mensaje no había escrito nunca (primera_vez.go).
	PrimeraVez func(Mensaje) bool
	// SinLeerAlAbrir son los mensajes que estaban sin leer al abrir el hilo: por ellos se
	// empieza a leer, aunque un momento después ya consten como leídos (hilo_largo.go).
	SinLeerAlAbrir map[string]bool
	// Lo demás de «Más acciones». Nil, no se ofrece. RecordarEl es el recordatorio puesto en
	// este hilo (recuerdame.go); cero, ninguno.
	AlAdjuntosDelHilo, AlCopiarConversacion func()
	AlImprimir                              func()
	AlEnlaces                               func(Mensaje)
	AlRecordar                              func(time.Time)
	AlNoRecordar                            func()
	RecordarEl                              time.Time
	Importante                              func(direccion string) bool
	AlImportante                            func(direccion string, si bool)
	AlLimpiar                               func(Direccion)
	AlCrearEtiqueta                         func()
	// busca es «Buscar en la conversación» (buscar_en_hilo_franja.go).
	busca busquedaEnHilo
	// r es el dibujo del lector, para traer un mensaje a la vista; nil hasta que se pinta.
	r *lectorRenderer
	// AlDesplegar pide el cuerpo de un mensaje al desplegar su tarjeta: la web lo baja
	// bajo demanda (`getMessageBody` al expandir), y aquí igual.
	AlDesplegar func(id string)

	// telefono es la VENTANA por debajo de `sm:` (640): lo pone el renderer antes de
	// montar la barra. Ahí el triaje va sin hueco y «Etiquetar» y «Mover a» sin galón.
	telefono bool
	// desplaza es el desplazador del hilo, que pone el renderer (ver pagina).
	desplaza *container.Scroll
}

// pagina es el desplazador del hilo, o nil si aún no se ha pintado: se lleva la rueda
// vertical que cae en un `<pre>` de un correo, que se desplaza de lado (notes.Prosa).
func (l *Lector) pagina() fyne.Scrollable {
	if l.desplaza == nil {
		return nil
	}
	return l.desplaza
}

// Respuesta es el modo con el que se abre el redactor.
type Respuesta uint8

// Los tres modos de `ReplyMode`.
const (
	Responder Respuesta = iota
	ResponderATodos
	Reenviar
)

var _ fyne.Widget = (*Lector)(nil)

// NuevoLector crea la columna.
func NuevoLector(t *i18n.Translator, l i18n.Locale) *Lector {
	x := &Lector{T: t, Locale: l, Ahora: time.Now}
	x.ExtendBaseWidget(x)
	return x
}

// AccessibilityLabel es el asunto del hilo, que es el encabezado de la vista.
func (x *Lector) AccessibilityLabel() string {
	if len(x.Conversacion.Mensajes) == 0 {
		return x.T.T("reader.emptyTitle", nil)
	}
	return x.asunto()
}

// AccessibilityRole implementa fyne.Accessible.
func (x *Lector) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

func (x *Lector) asunto() string {
	if s := x.Conversacion.Ultimo.Asunto; s != "" {
		return s
	}
	return x.T.T("common.noSubject", nil)
}

// abierto dice si hay hilo que pintar.
func (x *Lector) abierto() bool {
	return x.Estado == Listo && len(x.Conversacion.Mensajes) > 0
}

func (x *Lector) cuerpoDe(id string) (Cuerpo, bool) {
	if x.Cuerpo == nil {
		return Cuerpo{}, false
	}
	return x.Cuerpo(id)
}

// tintaBoton es el token del rótulo de cada variante, que es el color del glifo
// (`currentColor` en la web): `text-primary-text` en el fantasma, `text-text` en el
// secundario y `on-primary` sobre el relleno de marca. El de peligro es blanco
// (`text-white` en Button.tsx), como su rótulo en `ui.Boton`.
//
// El secundario llevó `on-primary` mientras fue el relleno primario con borde; desde
// que es de CONTORNO (`bg-surface text-text`, 2026-11-24) esa tinta era blanco sobre
// blanco: «Responder a todos» y «Reenviar» salían sin glifo, y en el teléfono —donde
// solo llevan el glifo— eran dos cajas vacías.
func tintaBoton(v ui.Variante) string {
	switch v {
	case ui.Fantasma:
		return "primary-text"
	case ui.Peligro:
		return "neutral-0"
	case ui.Secundario:
		return "text"
	case ui.Primario:
	}
	return "on-primary"
}

// CreateRenderer compone cabecera, hilo y estado vacío.
func (x *Lector) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &lectorRenderer{
		x:          x,
		fondo:      canvas.NewRectangle(tema.Color(ui.FondoHoja, v)),
		banda:      canvas.NewRectangle(tema.Color("surface", v)),
		filete:     canvas.NewRectangle(tema.Color("border", v)),
		dockSombra: canvas.NewVerticalGradient(color.NRGBA{}, sombraDock(v)),
		dockFondo:  canvas.NewRectangle(tema.Color("surface", v)),
		dockLinea:  canvas.NewRectangle(tema.Color("border", v)),
		cuenta:     ui.NuevoRotulo("", tema.TextoXS, ui.Medio, "text-subtle"),
		barra:      container.NewWithoutLayout(),

		destinoEnlace: nuevoDestinoEnlace(v),
	}

	r.hilo = &hiloLayout{}
	r.pila = container.New(r.hilo)
	// «Expandir todo / Plegar todo»: `flex justify-end` encima de las tarjetas.
	r.plegar = ui.NuevoBoton("", r.alternarTodas).Con(ui.Fantasma, ui.TallaSM)
	r.filaPlegar = container.New(extremos{}, canvas.NewRectangle(color.NRGBA{}), r.plegar)
	r.hilo.filaPlegar = r.filaPlegar
	// Con el hueco del «+» de Redactar al final: en escritorio flota sobre el lector, y sin
	// él el final del último mensaje se quedaba debajo (`sytue-reserva-flotante` en
	// MessageReader.tsx).
	r.desplaza = container.NewVScroll(ui.ConReservaFlotante(r.pila))
	x.desplaza = r.desplaza
	r.desplaza.OnScrolled = func(fyne.Position) { r.tocado = true }
	r.vacio = ui.NuevoVacio("", "")
	r.atajos = nuevosAtajosVacio(x.T)
	r.rapida = nuevaRespuestaRapida(x)
	x.r = r
	r.Refresh()
	return r
}

// botonReintentar vuelve a pedir el hilo; nil si no hay quien lo haga (un `fyne.CanvasObject`
// vacío, y no un botón nulo dentro de la interfaz).
func (x *Lector) botonReintentar() fyne.CanvasObject {
	if x.AlReintentar == nil {
		return nil
	}
	return ui.NuevoBoton(x.T.T("common.retry", nil), x.AlReintentar).Con(ui.Secundario, ui.TallaSM)
}

// principal es a quién contestan el botón principal y la tecla «r»: a todos, si así se ha
// elegido en Ajustes y el último mensaje lo recibe alguien más.
func (x *Lector) principal() Respuesta {
	if x.ATodos && x.VaAMas != nil && len(x.Conversacion.Mensajes) > 0 && x.VaAMas(x.Conversacion.Mensajes[0]) {
		return ResponderATodos
	}
	return Responder
}

func (x *Lector) responder(m Respuesta) {
	if x.AlResponder == nil || len(x.Conversacion.Mensajes) == 0 {
		return
	}
	x.AlResponder(x.Conversacion.Mensajes[0], m)
}

// AltoDockMovil es la altura base del muelle inferior de pulgar del lector (`< 768 px`,
// `sytue-mail-mobile-dock`): 1 px borde + 8 px pt-2 + 44 px min-h-11 + 8 px pb-2 = 61 px.
const (
	AltoDockMovil   float32 = 61
	altoSombraDock  float32 = 10
	rellenoDockArr  float32 = 2 * 0.25 * tema.Rem  // pt-2 (8)
	altoBotonesDock float32 = 11 * 0.25 * tema.Rem // min-h-11 (44)
)

func sombraDock(v tema.Variante) color.NRGBA {
	c := tema.Color("text", v)
	c.A = 20 // ~8 % de opacidad (`color-mix(in srgb, var(--sytue-text) 8%, transparent)`)
	return c
}

// areaSeguraInferior devuelve el margen inferior de área segura del lienzo (barra de
// inicio de iOS/Android), o 0 cuando el lienzo llega al borde.
func areaSeguraInferior(o fyne.CanvasObject) float32 {
	c := fyne.CurrentApp().Driver().CanvasForObject(o)
	if c == nil {
		return 0
	}
	pos, tam := c.InteractiveArea()
	if tam.Height <= 0 {
		return 0
	}
	return max(c.Size().Height-(pos.Y+tam.Height), 0)
}

// altoDockMovil calcula la altura del muelle respetando `max(8px, safe-area-inset-bottom)`.
func altoDockMovil(o fyne.CanvasObject) float32 {
	abajo := max(rellenoDockArr, areaSeguraInferior(o))
	return tema.Borde + rellenoDockArr + altoBotonesDock + abajo
}

type lectorRenderer struct {
	x                    *Lector
	fondo, banda, filete *canvas.Rectangle
	destinoEnlace        destinoEnlace
	dockSombra           *canvas.LinearGradient
	dockFondo, dockLinea *canvas.Rectangle
	dock                 *fyne.Container
	titulo               []*canvas.Text
	cuenta               *ui.Rotulo
	// barra son los botones de la cabecera y chips las etiquetas del hilo (nil sin
	// ninguna); se rehacen solo cuando cambia su clave (ver `claveBarra`).
	barra, chips *fyne.Container
	// angosta es si la barra montada es la de abajo; Layout la cambia al cambiar de ancho.
	angosta bool
	// franjas son «Pospuesto hasta…» y «Silenciada» (posponer.go), entre la barra y
	// los chips; se rehacen con la barra (el estado del hilo va en `claveBarra`).
	franjas []*fyne.Container
	// nav son los botones «Más reciente»/«Más antigua» de la fila del asunto; nil
	// sin `AlNavegar`. Se rehacen con la barra (su estado va en `claveBarra`).
	nav   *fyne.Container
	clave string
	hilo  *hiloLayout
	pila  *fyne.Container
	// plegar es «Expandir todo / Plegar todo», en su fila (filaPlegar) encima de las
	// tarjetas de un hilo de más de un mensaje.
	plegar     *ui.Boton
	filaPlegar *fyne.Container
	desplaza   *container.Scroll
	vacio      *ui.Vacio
	marcaVacio marcaVacio // con qué se pintó `vacio`
	// atajos va debajo de «Selecciona una conversación»; conAtajos, si es eso lo que se dice.
	atajos    *atajosVacio
	conAtajos bool
	objetos   []fyne.CanvasObject
	// hiloID y nHilo dicen qué tarjetas hay montadas: rehacerlas cuesta, y solo
	// cambian cuando cambia el hilo.
	hiloID string
	nHilo  int
	ancho  float32
	// todas son las tarjetas del hilo en orden de lectura, también las que esperan tras el
	// botón de «los mensajes de en medio» (medio; nil, no hay).
	todas []*TarjetaMensaje
	medio *ui.Boton
	// destino es el mensaje por el que se abre el hilo, y tocado, que la persona ya se ha
	// movido por él: entonces nada lo vuelve a colocar (hilo_largo.go).
	destino string
	tocado  bool
	// ancla es a dónde volver en la próxima colocación: el sitio por el que se iba, o el
	// mensaje al que se ha pedido ir.
	ancla anclaHilo
	// ocultos son los mensajes de en medio, y medioVisto, que ya se han enseñado.
	ocultos    map[string]bool
	medioVisto bool
	// busca es la franja de «Buscar en la conversación»; nil, cerrada.
	busca *franjaBuscar
	// rapida es la respuesta rápida, lo último del hilo.
	rapida *respuestaRapida
}

// MargenDelLector y RellenoDelLector son el `px-4 py-3 sm:px-6 sm:py-4` de la cabecera
// (y el `px-4 sm:px-6` del hilo): en el teléfono —la ventana por debajo de `sm:`, 640—
// el canalón es el de la lista, 16, y no 24. Con 24 por lado a la barra no le cabían
// sus botones y se partía en más filas antes de ver el mensaje.
func MargenDelLector(ventana float32) float32 {
	if ventana < ui.CorteSM {
		return tema.Espacio(4)
	}
	return MargenLector
}

// RellenoDelLector es el `py-3 sm:py-4`; ver MargenDelLector.
func RellenoDelLector(ventana float32) float32 {
	if ventana < ui.CorteSM {
		return tema.Espacio(3)
	}
	return RellenoLector
}

// letraAsunto es la del `h2` del asunto: `text-[1.25rem] sm:text-[1.375rem] leading-[1.25]`.
func letraAsunto(ventana float32) tema.Escalon {
	var tam float32 = 1.375 * tema.Rem
	if ventana < ui.CorteSM {
		tam = 1.25 * tema.Rem
	}
	return tema.Escalon{Tam: tam, Linea: 1.25 * tam}
}

// BajoAsuntoLector es el `gap-y-0.5` entre el asunto y la cuenta de mensajes cuando
// esta va DEBAJO (en el teléfono).
const BajoAsuntoLector float32 = 0.5 * 0.25 * tema.Rem

// cuentaDebajo dice si la cuenta de mensajes va bajo el asunto y no a su lado: en el
// teléfono (`row-start-2` por debajo de `sm:`). En línea le quitaba al asunto un tercio
// del ancho y lo partía en tres renglones de dos palabras.
func (r *lectorRenderer) cuentaDebajo() bool {
	return r.cuenta.Visible() && r.ventana() < ui.CorteSM
}

// ventana es el ancho de la ventana, o el del lector si aún no tiene lienzo.
func (r *lectorRenderer) ventana() float32 { return ventana(r.x, r.ancho) }

// lineasAsunto reparte el asunto. El `h2` de la web PARTE en líneas
// (`[overflow-wrap:anywhere]`, `min-w-0`) y no trunca: un asunto largo se lee
// entero en la cabecera del hilo, que es justo donde se va a buscar.
func (r *lectorRenderer) lineasAsunto(ancho float32) []string {
	cabe := ancho - 2*MargenDelLector(r.ventana())
	if r.cuenta.Visible() && !r.cuentaDebajo() {
		cabe -= ui.MedidaRotulo(r.cuenta).Width + HuecoAcciones
	}
	if r.nav != nil {
		cabe -= r.nav.MinSize().Width + HuecoAcciones
	}
	return repartirPre(r.x.asunto(), letraAsunto(r.ventana()), ui.PesoTitulo(3), cabe)
}

// AltoCabeceraLector es el alto de la banda del asunto en escritorio: `py-4`, la fila
// del asunto, el `mt-3`, las filas de la barra, y con etiquetas el `mt-3` y sus filas de
// chips; el `border-b` va dentro. Hoja.
func AltoCabeceraLector(lineas int, nav, barra, chips float32) float32 {
	return altoCabecera(RellenoLector, AltoAsuntoLector(lineas, letraAsunto(ui.CorteMD), nav), barra, chips)
}

// altoCabecera es AltoCabeceraLector con el relleno y el bloque del asunto ya medidos.
// Sin barra superior (`< 768 px`, `max-md:hidden`), no suma `AireAcciones`.
func altoCabecera(relleno, asunto, barra, chips float32) float32 {
	alto := 2*relleno + asunto + tema.Borde
	if barra > 0 {
		alto += AireAcciones + barra
	}
	if chips > 0 {
		alto += AireChipsLector + chips
	}
	return alto
}

// AltoAsuntoLector es la fila del asunto: sus líneas o, si es más alto, el botón `sm` de
// «Más reciente»/«Más antigua» (`self-start`, así que manda su alto y no el de la línea).
func AltoAsuntoLector(lineas int, letra tema.Escalon, nav float32) float32 {
	return max(float32(max(lineas, 1))*letra.Linea, nav)
}

// altoAsunto es el bloque del asunto tal como se pinta: su fila y, en el teléfono, la
// cuenta de mensajes debajo.
func (r *lectorRenderer) altoAsunto(lineas int) float32 {
	alto := AltoAsuntoLector(lineas, letraAsunto(r.ventana()), r.altoNav())
	if r.cuentaDebajo() {
		alto += BajoAsuntoLector + tema.TextoXS.Linea
	}
	return alto
}

func (r *lectorRenderer) MinSize() fyne.Size {
	return fyne.NewSize(2*MargenLector, AltoCabeceraLector(1, 0, ui.MedidaBoton("", ui.TallaSM, 1).Height, 0))
}

// altoNav es el de los botones de la fila del asunto; 0 si no los hay.
func (r *lectorRenderer) altoNav() float32 {
	if r.nav == nil {
		return 0
	}
	return r.nav.MinSize().Height
}

// sinBarraSuperior es `max-md:hidden` (< 768 px): la barra de acciones superior se
// oculta y el triaje y responder viven en el muelle inferior de pulgar.
func (r *lectorRenderer) sinBarraSuperior() bool { return estrecha(r.x, r.ancho) }

// altos son los de la barra y los chips repartidos a lo que les deja el canalón.
func (r *lectorRenderer) altos(ancho float32) (barra, chips float32) {
	util := max(ancho-2*MargenDelLector(r.ventana()), 0)
	if !r.sinBarraSuperior() {
		barra = ui.AltoFlujo(r.barra, util)
	}
	if r.chips != nil {
		chips = ui.AltoFlujo(r.chips, util)
	}
	return barra, chips
}

func (r *lectorRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *lectorRenderer) Destroy()                     {}

func (r *lectorRenderer) Layout(t fyne.Size) {
	r.ancho = t.Width
	ui.FondoHastaElPie(r.x, r.fondo, t)
	if !r.x.abierto() {
		r.colocarVacio(t)
		return
	}
	// Al girar el teléfono o ensanchar la ventana, la barra es otra (la de arriba o el dock). La
	// pantalla lo repinta con la lista, pero no si la lista ha fallado: se quedaba sin ninguna.
	if r.objetos != nil && r.sinBarraSuperior() != r.angosta {
		r.Refresh() // que acaba aquí otra vez, ya con la suya
		return
	}
	margen, relleno := MargenDelLector(r.ventana()), RellenoDelLector(r.ventana())
	lineas := r.lineasAsunto(t.Width)
	r.ponerTitulo(lineas)
	altoBarra, altoChips := r.altos(t.Width)
	util := max(t.Width-2*margen, 0)
	alto := altoCabecera(relleno, r.altoAsunto(len(lineas)), altoBarra, altoChips) + AltoFranjas(r.franjas, util)
	if r.busca != nil {
		alto += AireChipsLector + r.busca.alto(util)
	}
	r.banda.Move(fyne.NewPos(0, 0))
	r.banda.Resize(fyne.NewSize(t.Width, alto))
	r.filete.Move(fyne.NewPos(0, alto-tema.Borde))
	r.filete.Resize(fyne.NewSize(t.Width, tema.Borde))

	asunto := letraAsunto(r.ventana())
	for i, l := range r.titulo {
		l.TextSize = asunto.Tam
		ui.ColocarTexto(l, asunto, margen, relleno+float32(i)*asunto.Linea)
	}
	derecha := t.Width - margen
	if r.nav != nil {
		// `self-start`: arriba del todo, a la derecha de la cuenta.
		m := r.nav.MinSize()
		r.nav.Resize(m)
		r.nav.Move(fyne.NewPos(derecha-m.Width, relleno))
		derecha -= m.Width + HuecoAcciones
	}
	if r.cuenta.Visible() {
		m := ui.MedidaRotulo(r.cuenta)
		r.cuenta.Resize(m)
		if r.cuentaDebajo() {
			// En el teléfono, bajo el asunto y en su misma columna.
			r.cuenta.Move(fyne.NewPos(margen, relleno+AltoAsuntoLector(len(lineas), asunto, r.altoNav())+BajoAsuntoLector))
		} else {
			// `items-baseline`: la cuenta se apoya en la línea base de la PRIMERA línea
			// del asunto, no en el fondo de su caja.
			r.cuenta.Move(fyne.NewPos(derecha-m.Width,
				relleno+lineaBase(asunto, ui.PesoTitulo(3))-lineaBase(tema.TextoXS, ui.Medio)))
		}
	}

	y := relleno + r.altoAsunto(len(lineas))
	if altoBarra > 0 {
		y += AireAcciones
		r.barra.Move(fyne.NewPos(margen, y))
		r.barra.Resize(fyne.NewSize(util, altoBarra))
		y += altoBarra
	}
	if r.busca != nil {
		h := r.busca.alto(util)
		y += AireChipsLector
		r.busca.caja.Move(fyne.NewPos(margen, y))
		r.busca.caja.Resize(fyne.NewSize(util, h))
		y += h
	}
	for _, f := range r.franjas {
		h := franjaLayout{}.alto(f.Objects, util)
		y += AireChipsLector
		f.Move(fyne.NewPos(margen, y))
		f.Resize(fyne.NewSize(util, h))
		y += h
	}
	if r.chips != nil {
		r.chips.Move(fyne.NewPos(margen, y+AireChipsLector))
		r.chips.Resize(fyne.NewSize(util, altoChips))
	}

	// El `py-3 px-0 sm:px-6 sm:py-6` va DENTRO del desplazamiento (`overflow-y-auto` con
	// su relleno): el hilo se desliza hasta el borde de la cabecera.
	vent := r.ventana()
	r.hilo.margen, r.hilo.vertical, r.hilo.ancho = margenHilo(vent), cuerpoHilo(vent), t.Width
	r.hilo.hueco, r.hilo.plana = huecoTarjetasEn(vent), vent < ui.CorteSM
	altoDock := float32(0)
	if r.dock != nil && r.dock.Visible() {
		altoDock = altoDockMovil(r.x)
		yDock := max(t.Height-altoDock, alto)
		if r.dockSombra != nil {
			r.dockSombra.Move(fyne.NewPos(0, yDock-altoSombraDock))
			r.dockSombra.Resize(fyne.NewSize(t.Width, altoSombraDock))
		}
		r.dockFondo.Move(fyne.NewPos(0, yDock))
		r.dockFondo.Resize(fyne.NewSize(t.Width, altoDock))
		r.dockLinea.Move(fyne.NewPos(0, yDock))
		r.dockLinea.Resize(fyne.NewSize(t.Width, tema.Borde))
		r.dock.Move(fyne.NewPos(tema.Espacio(3), yDock+tema.Borde+rellenoDockArr))
		r.dock.Resize(fyne.NewSize(max(t.Width-2*tema.Espacio(3), 0), altoBotonesDock))
	}
	r.desplaza.Move(fyne.NewPos(0, alto))
	r.desplaza.Resize(fyne.NewSize(t.Width, max(t.Height-alto-altoDock, 0)))
	r.pila.Refresh()
	r.colocarDestino()
	r.destinoEnlace.poner(r.x.destinoVisto, t, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
}

// ponerTitulo deja un `canvas.Text` por línea del asunto.
func (r *lectorRenderer) ponerTitulo(lineas []string) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if len(lineas) != len(r.titulo) {
		r.titulo = r.titulo[:0]
		for range lineas {
			r.titulo = append(r.titulo, ui.Texto("", letraAsunto(r.ventana()), ui.PesoTitulo(3), tema.Color("text", v)))
		}
		r.montar()
	}
	for i, l := range lineas {
		r.titulo[i].Text = l
		r.titulo[i].Color = tema.Color("text", v)
		r.titulo[i].Refresh()
	}
}

func (r *lectorRenderer) montar() {
	r.objetos = []fyne.CanvasObject{r.fondo, r.banda, r.filete}
	for _, l := range r.titulo {
		r.objetos = append(r.objetos, l)
	}
	r.objetos = append(r.objetos, r.cuenta, r.barra)
	if r.busca != nil {
		r.objetos = append(r.objetos, r.busca.caja)
	}
	for _, f := range r.franjas {
		r.objetos = append(r.objetos, f)
	}
	if r.nav != nil {
		r.objetos = append(r.objetos, r.nav)
	}
	if r.chips != nil {
		r.objetos = append(r.objetos, r.chips)
	}
	r.objetos = append(r.objetos, r.desplaza, r.vacio, r.atajos)
	if r.dockSombra != nil {
		r.objetos = append(r.objetos, r.dockSombra)
	}
	if r.dockFondo != nil {
		r.objetos = append(r.objetos, r.dockFondo, r.dockLinea)
	}
	if r.dock != nil {
		r.objetos = append(r.objetos, r.dock)
	}
	r.objetos = append(r.objetos, r.destinoEnlace.objetos()...)
	ui.DejarSubirTeclas(r.objetos...) // con un botón enfocado siguen valiendo los atajos de una letra
}

// ponerBarra rehace la barra y los chips si ha cambiado lo que los define.
func (r *lectorRenderer) ponerBarra() {
	x := r.x
	angosta := estrecha(x, r.ancho)
	r.angosta = angosta
	x.telefono = r.ventana() < ui.CorteSM
	if k := x.claveBarra(angosta); k != r.clave || r.objetos == nil {
		r.clave = k
		r.barra = x.barra(angosta)
		r.chips = x.chips()
		r.franjas = x.franjas()
		r.nav = x.navegacion()
		r.dock = x.barraMovilInferior(angosta)
		r.montar()
	}
}

func (r *lectorRenderer) refrescarDock(v tema.Variante, conDock bool) {
	if r.dockSombra != nil {
		r.dockSombra.EndColor = sombraDock(v)
		verlo(r.dockSombra, conDock)
	}
	if r.dockFondo != nil {
		r.dockFondo.FillColor = tema.Color("surface", v)
		r.dockLinea.FillColor = tema.Color("border", v)
		verlo(r.dockFondo, conDock)
		verlo(r.dockLinea, conDock)
	}
	if r.dock != nil {
		verlo(r.dock, conDock)
	}
}

func (r *lectorRenderer) Refresh() {
	x := r.x
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = tema.Color(ui.FondoHoja, v)
	r.banda.FillColor = tema.Color("surface", v)
	r.filete.FillColor = tema.Color("border-subtle", v)

	abierto := x.abierto()
	if abierto {
		r.ponerBarra()
	}
	r.ponerBusca(abierto)
	angosta := r.sinBarraSuperior()
	for _, o := range []fyne.CanvasObject{r.banda, r.filete, r.desplaza} {
		verlo(o, abierto)
	}
	verlo(r.barra, abierto && !angosta)
	r.refrescarDock(v, abierto && angosta && !x.SoloLectura && r.dock != nil)
	if r.chips != nil {
		verlo(r.chips, abierto)
	}
	if r.nav != nil {
		verlo(r.nav, abierto)
	}
	for _, f := range r.franjas {
		verlo(f, abierto)
	}
	for _, l := range r.titulo {
		verlo(l, abierto)
	}
	verlo(r.cuenta, abierto && len(x.Conversacion.Mensajes) > 1)
	verlo(r.vacio, !abierto)
	verlo(r.atajos, false) // la enseña colocarVacio

	if abierto {
		r.cuenta.Texto = "· " + x.T.T("reader.messageCount", i18n.Vars{"count": len(x.Conversacion.Mensajes)})
		r.rehacerHilo()
		r.aplicarBusqueda()
		r.contarBusca()
	} else {
		r.ponerVacio()
	}
	if r.objetos == nil {
		r.montar()
	}
	for _, o := range r.objetos {
		o.Refresh()
	}
	for _, o := range r.pila.Objects {
		if c, es := o.(*canvas.Rectangle); es {
			c.FillColor = tema.Color("border-subtle", v)
		}
		o.Refresh()
	}
	r.Layout(x.Size())
}

// rehacerHilo monta las tarjetas del hilo en orden de LECTURA (antiguo → reciente),
// que es el revés de la lista, y expande solo el último. Con el mismo hilo y los
// mismos mensajes se conservan: plegar una tarjeta no se deshace porque llegue el
// cuerpo de otra.
func (r *lectorRenderer) rehacerHilo() {
	c := r.x.Conversacion
	if r.hiloID == c.HiloID && r.nHilo == len(c.Mensajes) {
		for i, t := range r.todas {
			idx := len(c.Mensajes) - 1 - i
			t.Mensaje = c.Mensajes[idx] // el triaje optimista cambia el sobre
			t.EsUltimo = idx == 0 && !r.x.SoloLectura
		}
		r.rotularPlegar()
		if len(c.Mensajes) > 0 {
			r.rapida.poner(c.HiloID, c.Mensajes[0])
		}
		return
	}
	r.montarHilo(c)
	r.rotularPlegar()
}

// tarjetas son las del hilo montado, en orden de lectura.
func (r *lectorRenderer) tarjetas() []*TarjetaMensaje { return r.todas }

func (r *lectorRenderer) todasAbiertas() bool {
	for _, t := range r.tarjetas() {
		if !t.Expandida {
			return false
		}
	}
	return true
}

// rotularPlegar pone el rótulo de lo que hará el botón: con todas abiertas, plegarlas;
// si no, abrirlas. Plegar una a mano lo devuelve a «Expandir todo».
func (r *lectorRenderer) rotularPlegar() {
	clave := "reader.expandAll"
	if r.todasAbiertas() {
		clave = "reader.collapseAll"
	}
	r.plegar.Texto = r.x.T.T(clave, nil)
}

// alternarTodas es «Expandir todo / Plegar todo» (MessageReader.tsx). En un hilo largo
// solo se abre el último mensaje, y leerlo entero era desplegar los demás uno a uno.
// Las que se abren piden su cuerpo, como al desplegarlas a mano.
func (r *lectorRenderer) alternarTodas() {
	abrir := !r.todasAbiertas()
	r.tocado = true
	if abrir {
		r.mostrarMedio()
	}
	for _, t := range r.tarjetas() {
		if t.Expandida == abrir {
			continue
		}
		t.Expandida = abrir
		if abrir && r.x.AlDesplegar != nil {
			r.x.AlDesplegar(t.Mensaje.ID)
		}
		t.Refresh()
	}
	r.x.Refresh() // el alto del hilo cambia: se recoloca
}

func (r *lectorRenderer) ponerVacio() {
	x, t := r.x, r.x.T
	var titulo, desc string
	var accion fyne.CanvasObject
	marca := ilustracionDeEstado(x.Estado)
	r.conAtajos = false
	switch x.Estado {
	case Error:
		titulo = t.T("list.errorTitle", nil)
		desc = t.T("list.errorDescription", nil)
		accion = x.botonReintentar()
	case SinConexion:
		titulo = t.T("offline.status", nil)
		desc = t.T("offline.description", nil)
		accion = x.botonReintentar()
	case SinPermiso:
		titulo = t.T("forbidden.title", nil)
		desc = t.T("forbidden.description", nil)
	case Cargando:
		// Cargando SOLO es «cargando» si hay un hilo elegido. Sin hilo, lo que toca
		// es «elige una conversación»: el cero del tipo es Cargando, y sin esto la
		// pantalla recién abierta decía «cargando el mensaje…» para siempre.
		if len(x.Conversacion.Mensajes) > 0 {
			// Cargando un hilo no es «no hay correo»: va sin dibujo, como el
			// esqueleto de la web, que tampoco lo lleva.
			titulo, marca = t.T("reader.loadingBody", nil), marcaVacio{}
			break
		}
		fallthrough
	case Vacio, Listo:
		titulo = t.T("reader.emptyTitle", nil)
		desc = t.T("reader.emptyDescription", nil)
		if r.conAtajos = !x.SoloLectura; r.conAtajos {
			b := ui.NuevoBoton(t.T("nav.compose", nil), x.AlRedactar).Con(ui.Primario, ui.TallaSM)
			b.Icono = iconos.Mas
			accion = b
		}
	}
	if nuevo := ponerEstado(r.vacio, &r.marcaVacio, titulo, desc, accion, marca); nuevo != r.vacio {
		cambiar(r.objetos, r.vacio, nuevo)
		r.vacio = nuevo
	}
}

// ventana es el ancho de la VENTANA, que es lo que miden `xl:` y `2xl:` (con el rem de
// 16 del navegador, no el de la suite). Sin lienzo todavía, el del propio lector.
func ventana(o fyne.CanvasObject, respaldo float32) float32 {
	if c := fyne.CurrentApp().Driver().CanvasForObject(o); c != nil && c.Size().Width > 0 {
		return c.Size().Width
	}
	return respaldo
}

// margenHilo es `px-0 sm:px-6 xl:px-8`: en móvil (<640) las tarjetas van de
// borde a borde sin márgenes laterales perdidos.
func margenHilo(ventana float32) (horizontal float32) {
	switch {
	case ventana >= 1280:
		return tema.Espacio(8)
	case ventana < ui.CorteSM:
		return 0
	}
	return tema.Espacio(6)
}

// cuerpoHilo es el `py-3 sm:py-6` del hilo.
func cuerpoHilo(ventana float32) float32 {
	if ventana < ui.CorteSM {
		return tema.Espacio(3)
	}
	return CuerpoLector
}

// huecoTarjetasEn es `gap-0 sm:gap-2` entre lo que lleva el hilo.
func huecoTarjetasEn(ventana float32) float32 {
	if ventana < ui.CorteSM {
		return 0
	}
	return HuecoHilo
}

// AnchoHilo es `max-w-4xl` (`56rem`, 896 px) centrado con `mx-auto`: medida editorial
// serena en escritorio y 100 % del ancho en móvil y paneles estrechos.
func AnchoHilo(util float32) float32 {
	return min(util, 56*tema.Rem)
}

// hiloLayout apila las tarjetas con su hueco, dentro del relleno del desplazamiento
// y al ancho de AnchoHilo, centrado.
//
// `ancho` es el del desplazamiento y lo fija el lector ANTES de que nadie pregunte el
// mínimo: el alto de una tarjeta depende del ancho al que se reparte su cuerpo, y el
// `Scroll` pregunta el mínimo del contenido antes de colocarlo.
type hiloLayout struct {
	margen, ancho float32
	// vertical es el `py-*` del hilo; 0, el de escritorio (`py-6`).
	vertical   float32
	hueco      float32
	plana      bool
	filaPlegar *fyne.Container
}

func (h *hiloLayout) relleno() float32 {
	if h.vertical > 0 {
		return h.vertical
	}
	return CuerpoLector
}

func (h *hiloLayout) sepEntre(prev, o fyne.CanvasObject) float32 {
	if prev == nil {
		return 0
	}
	if h.plana && prev == h.filaPlegar {
		return tema.Espacio(1) // `pb-1` bajo «Expandir/Plegar todo» en móvil
	}
	if _, rapida := o.(*respuestaRapida); rapida {
		return h.hueco + tema.Espacio(3) // su `mt-3`, también donde las tarjetas van pegadas
	}
	if esConector(prev) {
		return 0
	}
	return h.hueco
}

// nuevoConector es la rayita que une dos mensajes del hilo.
func nuevoConector(v tema.Variante) *canvas.Rectangle {
	return canvas.NewRectangle(tema.Color("border-subtle", v))
}

// esConector: en la pila del hilo no hay más rectángulos.
func esConector(o fyne.CanvasObject) bool {
	_, es := o.(*canvas.Rectangle)
	return es
}

// altoEn es lo que mide uno de los del hilo; el conector, cero en el teléfono, donde las
// tarjetas van pegadas.
func (h *hiloLayout) altoEn(o fyne.CanvasObject) float32 {
	switch {
	case !esConector(o):
		return o.MinSize().Height
	case h.plana:
		return 0
	}
	return altoConector
}

func (h *hiloLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	ancho := AnchoHilo(max(h.ancho-2*h.margen, 0))
	alto := 2 * h.relleno()
	var prev fyne.CanvasObject
	for _, o := range objs {
		if tj, ok := o.(*TarjetaMensaje); ok && ancho > 0 {
			tj.ancho = ancho
		}
		if rr, ok := o.(*respuestaRapida); ok {
			rr.ancho = ancho
		}
		alto += h.sepEntre(prev, o) + h.altoEn(o)
		prev = o
	}
	return fyne.NewSize(2*h.margen, alto)
}

func (h *hiloLayout) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	util := max(t.Width-2*h.margen, 0)
	ancho := AnchoHilo(util)
	x := h.margen + (util-ancho)/2
	y := h.relleno()
	var prev fyne.CanvasObject
	for _, o := range objs {
		y += h.sepEntre(prev, o)
		if tj, ok := o.(*TarjetaMensaje); ok {
			tj.ancho = ancho // el alto depende del ancho: el cuerpo se reparte en líneas
		}
		alto := h.altoEn(o)
		ox, ow := x, ancho
		if esConector(o) {
			ox, ow = x+xConector, anchoConector
		}
		if _, boton := o.(*ui.Boton); h.plana && (boton || o == h.filaPlegar) {
			// `px-4 sm:px-0` para que «Expandir todo» no pegue al borde en tarjetas planas.
			pad := tema.Espacio(4)
			ox, ow = x+pad, max(ancho-2*pad, 0)
		}
		if _, rapida := o.(*respuestaRapida); rapida && h.plana {
			pad := tema.Espacio(3) // `px-3 sm:px-0`
			ox, ow = x+pad, max(ancho-2*pad, 0)
		}
		o.Move(fyne.NewPos(ox, y))
		o.Resize(fyne.NewSize(ow, alto))
		y += alto
		prev = o
	}
}

// lineaBase es dónde cae la línea base DENTRO de la caja de línea de CSS de un
// escalón, la misma que pinta `ui.ColocarTexto` (la de Chromium). Sirve para
// `items-baseline`.
func lineaBase(e tema.Escalon, p ui.Peso) float32 {
	return ui.LineaBase(e, p)
}
