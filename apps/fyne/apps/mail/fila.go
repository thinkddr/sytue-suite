// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"image"
	"image/color"
	"math"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// # Por qué esta fila no es `ui.FilaLista`
//
// `ui.FilaLista` ES el `ListItem` de la suite y está clavado: 33,25 sin subtítulo, 49
// con él y 54 con avatar md. El «subtítulo» de Sytue Mail son DOS líneas —el asunto y el
// extracto— más el `gap-0.5` entre ellas, y encima lleva el triaje, los chips y el gesto
// de deslizar. Lo compartido —avatar, casilla, truncado, colocación del texto— se importa.
//
// Es la misma distinción que el paquete `ui` ya hace entre `FilaLista` y `FilaDrive`.
//
// # Las medidas, de las clases de MessageList.tsx (medidas en Chromium con raíz 16)
//
//	li            76,875 de alto: `py-2` (16) + texto (59,875) + `border-b` de 1
//	delantero     punto 6 · gap-1.5 · avatar 32 con la casilla encima, y `gap-3`
//	texto         22 (remitente) + 18 (asunto) + 2 (gap-0.5) + 17,875 (extracto,
//	              `text-[13px] leading-snug`)
//	marcas        tras el remitente, a `gap-1.5`: importante 14 y la pastilla del nº; a
//	              la derecha (`ms-auto pl-2`): chincheta, respondida, estrella y fecha
//	triaje        flota centrado en la línea del remitente (`absolute top-1/2 right-0
//	              -translate-y-1/2`) y la tapa por la derecha: no reserva sitio, y el
//	              asunto y el extracto no se mueven ni se esconden nunca
const (
	// MargenFila es `px-3` y RellenoFila es `py-2`.
	MargenFila  float32 = 3 * 0.25 * tema.Rem
	RellenoFila float32 = 2 * 0.25 * tema.Rem
	// HuecoBloque es el `gap-3` entre delantero, texto y meta.
	HuecoBloque float32 = 3 * 0.25 * tema.Rem
	// HuecoDelantero es el `gap-1.5` de dentro del delantero (punto · avatar).
	HuecoDelantero float32 = 1.5 * 0.25 * tema.Rem
	// PuntoSinLeer es el `h-1.5 w-1.5` (6 px) del punto de no leído.
	PuntoSinLeer float32 = 1.5 * 0.25 * tema.Rem
	// HuecoLineas es el `gap-0.5` entre el asunto y el extracto.
	HuecoLineas float32 = 0.5 * 0.25 * tema.Rem
	// HuecoMarcas es el `gap-1.5` de la línea del remitente y HuecoGrupo el `pl-2` con el
	// que el grupo de la derecha se separa además de lo de la izquierda.
	HuecoMarcas float32 = 1.5 * 0.25 * tema.Rem
	HuecoGrupo  float32 = 2 * 0.25 * tema.Rem
	// HuecoReloj es el `gap-1` entre el reloj de «Pospuesto» y su fecha, y HuecoClip el
	// `gap-2` entre el asunto y el clip.
	HuecoReloj float32 = 1 * 0.25 * tema.Rem
	HuecoClip  float32 = 2 * 0.25 * tema.Rem
	// TallaMarca es el `size={14}` de las marcas de la fila —importante, chincheta,
	// respondida, reloj y clip—, y TallaEstrella el `size={15}` de la estrella.
	TallaMarca    float32 = 14
	TallaEstrella float32 = 15
)

// escalonExtracto es el del extracto: `text-[13px] leading-snug`.
var escalonExtracto = tema.Escalon{Tam: tema.TextoSM.Tam, Linea: 1.375 * tema.TextoSM.Tam}

// AltoTextoFila es el bloque de tres líneas: es lo que decide el alto de la fila, y no
// el avatar (32) ni la casilla.
var AltoTextoFila = tema.TextoBase.Linea + tema.TextoSM.Linea + HuecoLineas + escalonExtracto.Linea

// AltoFilaConversacion es 76,875. Es la única cuenta: el `MinSize()` del renderer la llama
// y el guardián compara contra ella Y contra los píxeles.
func AltoFilaConversacion() float32 {
	return 2*ui.AltoFila + max(AltoTextoFila, ui.MedidaAvatar(ui.AvatarSM).Height) + tema.Borde
}

// AltoFilaCompacta y altoFilaMovilCompacta son las de la densidad compacta: sin el
// extracto y con menos aire (`py-1!`), para ver más de un vistazo. La de escritorio son 49.
var AltoFilaCompacta = 2*tema.Espacio(1) + tema.TextoBase.Linea + tema.TextoSM.Linea + tema.Borde

// La del teléfono, sin sus `py-3` y con `py-1.5`.
var altoFilaMovilCompacta = AltoFilaMovil - 2*tema.Espacio(1.5)

// ahorroCompacta es lo que mide de menos una fila en la densidad compacta.
func ahorroCompacta(movil bool) float32 {
	if movil {
		return AltoFilaMovil - altoFilaMovilCompacta
	}
	return AltoFilaConversacion() - AltoFilaCompacta
}

// Las acciones de triaje de la fila (`RowAction` de MessageList.tsx): botones
// fantasma de SOLO ICONO en talla `xs` —24, el suelo de WCAG 2.5.8—, glifo de 15 y
// `gap-0.5` entre ellos, dentro de la caja que flota sobre la línea del remitente, con su
// `px-0.5`.
const (
	HuecoTriaje      float32 = 0.5 * 0.25 * tema.Rem
	RellenoTriaje    float32 = 0.5 * 0.25 * tema.Rem
	TallaGlifoTriaje float32 = 15
	// altoTiraConChips es el `gap-0.5` de la columna más el `mt-0.5` de los chips.
	altoTiraConChips float32 = 2 * HuecoLineas
	// rellenoChipArriba es `py-px`: un píxel literal, no un paso de la escala.
	rellenoChipArriba float32 = 1
)

var (
	LadoBotonTriaje = ui.MedidaBotonCon("", ui.TallaXS, 0, 1, true, TallaGlifoTriaje).Width
	lineaChip       = 1.25 * tema.Texto2XS.Tam // `leading-tight`
	escalonChip     = tema.Escalon{Tam: tema.Texto2XS.Tam, Linea: lineaChip}
)

// Los chips de etiqueta de la fila: `mt-0.5 flex flex-wrap items-center gap-1`, y cada
// uno `rounded-pill border px-1.5 py-px text-2xs leading-tight gap-1 max-w-[10rem]`
// con su punto de `h-1.5 w-1.5`. Hoja: producción no tenía etiquetas puestas el día de
// la medida.
var AltoChip = lineaChip + 2*rellenoChipArriba + 2*tema.Borde

const (
	MargenChip float32 = 1.5 * 0.25 * tema.Rem
	PuntoChip  float32 = 1.5 * 0.25 * tema.Rem
	HuecoChip  float32 = 1 * 0.25 * tema.Rem
	MaxChip    float32 = 10 * tema.Rem
	// MaxChipsFila es el tope de etiquetas visibles por fila (`convLabels.slice(0, 2)`
	// de MessageList.tsx): las restantes se resumen en una píldora `+N`.
	MaxChipsFila = 2
	// umbralInicioDeslizar es `UMBRAL_INICIO` de useDeslizarFila.ts (10 px).
	umbralInicioDeslizar float32 = 10
	// tallaIconoDeslizar es `size={18}` de los glifos de `accionDeslizar` en MessageList.tsx.
	tallaIconoDeslizar float32 = 18
)

// chipsVisibles corta las etiquetas de la fila al tope visible y devuelve cuántas sobran.
func chipsVisibles(chips []Etiqueta) (vis []Etiqueta, extra int) {
	if len(chips) <= MaxChipsFila {
		return chips, 0
	}
	return chips[:MaxChipsFila], len(chips) - MaxChipsFila
}

// anchoChip es lo que ocupa un chip con su nombre entero, antes del tope.
func anchoChip(nombre string) float32 {
	return 2*tema.Borde + 2*MargenChip + PuntoChip + HuecoChip + ui.Medir(nombre, escalonChip, ui.Medio).Width
}

// anchoChipExtra es lo que ocupa la píldora `+N` de etiquetas sobrantes.
func anchoChipExtra(extra int) float32 {
	return 2*tema.Borde + 2*MargenChip + ui.Medir("+"+numero(extra), escalonChip, ui.Medio).Width
}

// ColocarChips reparte los chips visibles (tope MaxChipsFila + píldora `+N`) con
// `flex-wrap`: de izquierda a derecha y a la línea siguiente cuando no caben. Devuelve
// la esquina y el ancho de cada pieza y el alto total. Es la ÚNICA cuenta: la usan la
// medida de la fila y su layout.
func ColocarChips(chips []Etiqueta, ancho float32) (pos []fyne.Position, anchos []float32, alto float32) {
	if len(chips) == 0 {
		return nil, nil, 0
	}
	vis, extra := chipsVisibles(chips)
	x, y := float32(0), float32(0)
	colocar := func(i int, w float32) {
		if i > 0 && x+w > ancho {
			x, y = 0, y+AltoChip+HuecoChip
		}
		pos = append(pos, fyne.NewPos(x, y))
		anchos = append(anchos, w)
		x += w + HuecoChip
	}
	for i, e := range vis {
		colocar(i, min(anchoChip(e.Nombre), MaxChip, max(ancho, 0)))
	}
	if extra > 0 {
		colocar(len(vis), min(anchoChipExtra(extra), max(ancho, 0)))
	}
	return pos, anchos, y + AltoChip
}

// AltoFilaCon es el alto de una fila con sus chips a ese ancho de columna de texto: la
// fila de siempre y, si hay etiquetas, el `gap-0.5`, el `mt-0.5` y las líneas de chips.
// Sin etiquetas es exactamente AltoFilaConversacion.
func AltoFilaCon(chips []Etiqueta, anchoTexto float32) float32 {
	if len(chips) == 0 {
		return AltoFilaConversacion()
	}
	_, _, alto := ColocarChips(chips, anchoTexto)
	return AltoFilaConversacion() + altoTiraConChips + alto
}

// Medidas de la fila móvil de dos líneas (estilo modernized, <768).
const (
	margenFilaMovil    float32 = 16
	huecoAvatarMovil   float32 = 14
	tallaEstrellaMovil float32 = 18
	ladoBotonEstrella  float32 = 34
)

var (
	tallaRemitenteMovil = tema.Escalon{Tam: 15.5, Linea: 15.5 * 1.3} // `leading-[1.3]`
	tallaAsuntoMovil    = tema.Escalon{Tam: 14.5, Linea: 20}         // la línea la da la estrella: 44 con `-my-3`
	tallaFechaMovil     = tema.Escalon{Tam: 13, Linea: 17}
)

// AltoFilaMovil son 64,15: `py-3` y las dos líneas, sin hueco entre ellas.
var AltoFilaMovil = 2*tema.Espacio(3) + tallaRemitenteMovil.Linea + tallaAsuntoMovil.Linea

// La pastilla del número de mensajes: `h-[18px] min-w-[18px] border px-1 text-[11px]
// font-semibold`, con la esquina de `rounded-control` y, en el teléfono, de 5.
const (
	ladoCuantos       float32 = 18
	radioCuantosMovil float32 = 5
)

var (
	rellenoCuantos = tema.Espacio(1) + tema.Borde
	escalonCuantos = tema.Escalon{Tam: 11, Linea: 14}
)

func ladoAvatarMovil() float32 { return ui.MedidaAvatar(ui.AvatarMD).Width }

func anchoTextoMovil(anchoFila float32) float32 {
	return max(anchoFila-2*margenFilaMovil-ladoAvatarMovil()-huecoAvatarMovil, 0)
}

// AltoFilaMovilCon es el alto de una fila móvil (64,15 sin chips).
func AltoFilaMovilCon(chips []Etiqueta, anchoFila float32) float32 {
	if len(chips) == 0 {
		return AltoFilaMovil
	}
	_, _, alto := ColocarChips(chips, anchoTextoMovil(anchoFila))
	return AltoFilaMovil + tema.Espacio(1) + alto
}

// AnchoTextoFila es la columna `flex-1 min-w-0` de una fila de ese ancho: lo que deja
// el delantero y su `gap-3`. La fecha y el clip van DENTRO de la columna, en sus
// líneas, así que no le quitan nada.
func AnchoTextoFila(anchoFila float32) float32 {
	return max(anchoFila-MargenFila-inicioTextoFila(), 0)
}

// inicioTextoFila es dónde empieza la columna de texto: el delantero (punto de 6 px,
// `gap-1.5` y avatar `sm` de 32 px con la casilla superpuesta) y su `gap-3`.
func inicioTextoFila() float32 {
	return ui.InicioFila() + PuntoSinLeer + HuecoDelantero + ui.MedidaAvatar(ui.AvatarSM).Width + HuecoBloque
}

// xAvatarFila es dónde empieza el avatar de 32 px dentro de la fila.
func xAvatarFila() float32 {
	return ui.InicioFila() + PuntoSinLeer + HuecoDelantero
}

// GestoFila es la acción al deslizar una fila hacia un lado (`GestoDeFila` de
// MessageList.tsx): "archive", "trash" o "read".
type GestoFila struct {
	Accion string
	Hacer  func(Conversacion)
}

// ColorEtiqueta es `labelDot`: el token de color de una etiqueta (un id de la paleta de
// colores de usuario, `tokens.PaletaDeUsuario`) a su tono. NO sale de `tema.Color`, que es
// la paleta del cromo: es un color que se guarda y tiene que casar con
// `domain.LabelColors` del backend. Uno desconocido cae a `border-strong`, que es el
// respaldo que la web escribe en el propio `var()`.
func ColorEtiqueta(token string, v tema.Variante) color.NRGBA {
	if c, hay := tokens.TonoDeUsuario(token); hay {
		return c.NRGBA()
	}
	return tema.Color("border-strong", v)
}

// FilaConversacion es una fila de la bandeja.
//
// Va envuelta en un `fyne.Widget` y no en un contenedor porque se PULSA, se anuncia y
// tiene hover: sin la cáscara, `walkObjectTree` no le entrega el clic y el lector de
// pantalla dice «Container» en vez del asunto del correo.
type FilaConversacion struct {
	widget.BaseWidget

	// Conv es lo que pinta. Se cambia con Poner, que es lo que llama el reciclado.
	Conv Conversacion
	// Remitente y Fecha llegan YA escritos: el nombre y el formato de fecha dependen
	// del idioma, y el idioma es de la app, no de un widget.
	Remitente, Asunto, Fecha string
	// Pospuesta dice que Fecha es cuándo VUELVE (en «Pospuestos»): va con el reloj de
	// «Posponer» y en `text-primary-text`, para que no se lea como la de llegada.
	Pospuesta bool
	// Vuelta dice que Fecha es cuándo VOLVIÓ de «Pospuestos» (y por eso está arriba):
	// lleva el mismo reloj, pero en el color de cualquier fecha, porque ya no espera.
	Vuelta bool
	// VueltaTexto lo dice con palabras al lector de pantalla («Pospuesto · volvió
	// el…», o «Pospuesto hasta el…» si aún espera): el reloj solo se ve.
	VueltaTexto string
	// Abierta es la conversación que el lector está enseñando (`aria-selected`).
	Abierta bool
	// Marcada es la casilla de multiselección.
	Marcada bool
	// ConCasilla la esconde en una vista de solo lectura, donde no hay lote.
	ConCasilla bool
	// SeleccionActiva es que hay ALGUNA fila marcada: entonces las casillas de todas se
	// ven sin pasar por encima (`selectionActive` de la web).
	SeleccionActiva bool
	// SinLeerTexto es el prefijo que solo oye un lector de pantalla («No leído.»).
	SinLeerTexto string
	// RespondidaTexto es el nombre de la flecha de «respondido» (`list.answered`):
	// en pantalla solo hay un glifo, y el lector de pantalla lo tiene que decir.
	RespondidaTexto string
	// T traduce los nombres accesibles del triaje. Sin él no hay triaje.
	T *i18n.Translator
	// Acciones son las del triaje; nil en solo lectura, que no tiene tira.
	Acciones *Acciones
	// GestoDerecha y GestoIzquierda son las acciones de deslizar la fila con el dedo
	// (`gestoDerecha`/`gestoIzquierda` de MessageList.tsx). Nil: ese sentido no hace nada.
	GestoDerecha, GestoIzquierda *GestoFila
	// Chips son las etiquetas del registro que lleva el hilo (`conversationLabels`).
	Chips []Etiqueta
	// Logo es el de la web del remitente (Buzon.LogoDe); nil, las iniciales.
	Logo image.Image
	// Avatar es el nombre de las iniciales; vacío, el de Remitente. En lo que sale
	// Remitente dice «Para: …», y las iniciales son las del primer destinatario.
	Avatar string
	// Resalte es lo buscado, en los resultados de una búsqueda: sus términos se marcan
	// en el remitente, el asunto y el extracto con el fondo del `<mark>` de la web
	// (`Resaltado` en MessageList.tsx) y la regla de búsqueda de la suite
	// (`buscar.RangosDeConsulta`). Vacío fuera de una búsqueda.
	Resalte string
	// Movil activa la fila limpia de dos líneas estilo modernized (avatar squircle
	// sin casilla permanente, clip en la línea 1 y estrella interactiva en la línea 2).
	Movil bool
	// Compacta es la densidad compacta: sin extracto, y el triaje se releva con el asunto.
	Compacta bool
	// Fijada lleva la chincheta, y FijadaTexto lo dice al lector de pantalla.
	Fijada      bool
	FijadaTexto string
	// pista es el `title` del botón del triaje señalado (ver botonTriaje.ayudar).
	pista *ui.Pista
	// ImportanteTexto dice al lector de pantalla lo que enseña el icono de persona.
	ImportanteTexto string

	AlAbrir  func()
	AlMarcar func()
	// AlDesplazarV es la rueda vertical que cae sobre la tira de triaje: es de la
	// lista, como en el navegador. AlArrastrarV y AlFinDesplazarV ceden el arrastre
	// táctil vertical a la lista por su ruta rápida (sin re-medir en cada fotograma).
	AlDesplazarV    func(*fyne.ScrollEvent)
	AlArrastrarV    func(*fyne.DragEvent)
	AlFinDesplazarV func()

	// dentro cuenta los objetos de la fila que tienen el puntero encima: la fila y
	// sus botones de triaje. Ver `botonTriaje`.
	dentro int
	// sobreAvatar y dentroAvatar mantienen visible la casilla superpuesta sobre el avatar
	// al pasar el ratón por encima (`group-hover/avatar` de MessageList.tsx).
	sobreAvatar  bool
	dentroAvatar int

	// EsCursor es la fila del cursor del teclado, la única en el recorrido del tabulador, y
	// AlMover recibe ↑ ↓ Inicio Fin (teclado_lista.go).
	EsCursor bool
	AlMover  func(fyne.KeyName)
	// alTocar avisa de que el ratón se la ha quedado, antes de enfocarla.
	alTocar          func()
	enfocada, sinAro bool
	focoDentro       int // la casilla o un botón del triaje

	// Estado del gesto horizontal táctil (`useDeslizarFila`).
	arrastrando bool
	arrastreX   float32
	arrastreY   float32
	arrastreIni time.Time
	arrastreDir int // 0 pendiente, 1 horizontal, -1 vertical (cedido a la lista)
	desplazaX   float32
}

var (
	_ fyne.Widget            = (*FilaConversacion)(nil)
	_ fyne.Tappable          = (*FilaConversacion)(nil)
	_ fyne.SecondaryTappable = (*FilaConversacion)(nil)
	_ fyne.Draggable         = (*FilaConversacion)(nil)
	_ desktop.Hoverable      = (*FilaConversacion)(nil)
	_ fyne.Accessible        = (*FilaConversacion)(nil)
)

// NuevaFilaConversacion crea una fila vacía, que es lo que pide el reciclado de
// `widget.List`: se construye una vez y se rellena con Poner.
func NuevaFilaConversacion() *FilaConversacion {
	f := &FilaConversacion{ConCasilla: true}
	f.ExtendBaseWidget(f)
	return f
}

// Poner recicla la fila con otra conversación. Es el `UpdateItem` de la lista.
//
// El hover se suelta SOLO si la fila pasa a ser de otra conversación: la lista la
// vuelve a rellenar también tras un triaje, con el puntero todavía encima, y en la web
// la tira no desaparece por destacar un correo.
//
// Un desplazamiento VERTICAL en curso (`arrastreDir < 0`) sobrevive al reciclado:
// mientras el dedo o la inercia desplazan la lista, la fila que inició el gesto sale por
// arriba y se recicla para otra conversación; reiniciarlo ahí bloqueaba 10 dp en medio
// del impulso y cortaba la fluidez.
func (f *FilaConversacion) Poner(c Conversacion, remitente, asunto, fecha string) {
	if c.HiloID != f.Conv.HiloID {
		f.dentro = 0
		f.dentroAvatar = 0
		f.sobreAvatar = false
		if f.arrastreDir >= 0 {
			f.arrastrando = false
			f.arrastreX, f.arrastreY, f.arrastreDir, f.desplazaX = 0, 0, 0, 0
		}
	}
	f.Conv, f.Remitente, f.Asunto, f.Fecha = c, remitente, asunto, fecha
	f.Refresh()
}

// zonaAvatar es la diana del avatar/casilla superpuesta: 32×32 con ratón y 44×44
// (`pointer-coarse:-m-1.5 pointer-coarse:h-11 pointer-coarse:w-11`) con el dedo.
func (f *FilaConversacion) zonaAvatar(tam fyne.Size) (pos fyne.Position, med fyne.Size) {
	alto := AltoFilaConversacion()
	if f.Compacta {
		alto = AltoFilaCompacta
	}
	contenido := max(tam.Height, alto) - tema.Borde
	lado := ui.MedidaAvatar(ui.AvatarSM).Width
	x := xAvatarFila()
	y := (contenido - lado) / 2
	if esTactil() {
		diana := tema.Espacio(11) // 44 px
		crece := (diana - lado) / 2
		return fyne.NewPos(max(x-crece, 0), max(y-crece, 0)), fyne.NewSize(diana, diana)
	}
	return fyne.NewPos(x, y), fyne.NewSize(lado, lado)
}

func (f *FilaConversacion) enZonaAvatar(p fyne.Position) bool {
	if f.Movil {
		return p.X <= margenFilaMovil+ladoAvatarMovil()+huecoAvatarMovil/2
	}
	pos, med := f.zonaAvatar(f.Size())
	return p.X >= pos.X && p.X <= pos.X+med.Width && p.Y >= pos.Y && p.Y <= pos.Y+med.Height
}

// Tapped abre la conversación, salvo si se toca el avatar/casilla superpuesta (que
// marca o desmarca sin abrir, igual que el `stopPropagation` de MessageList.tsx).
func (f *FilaConversacion) Tapped(e *fyne.PointEvent) {
	if f.ConCasilla && e != nil && f.enZonaAvatar(e.Position) {
		if f.AlMarcar != nil {
			f.AlMarcar()
		}
		return
	}
	f.enfocarConClic()
	if f.AlAbrir != nil {
		f.AlAbrir()
	}
}

// TappedSecondary es la pulsación larga táctil (`onLongPress`): conmuta la selección
// de la fila sin abrir la conversación. El botón derecho del ratón llega por aquí mismo y
// no marca nada, como en la web.
func (f *FilaConversacion) TappedSecondary(*fyne.PointEvent) {
	if esTactil() && f.ConCasilla && f.AlMarcar != nil {
		f.AlMarcar()
	}
}

// MantenerDisponible dice al filtro móvil si mantener pulsada la fila marca la conversación.
func (f *FilaConversacion) MantenerDisponible() bool {
	return esTactil() && f.ConCasilla && f.AlMarcar != nil
}

func (f *FilaConversacion) gesto(derecha bool) *GestoFila {
	if f.SeleccionActiva {
		return nil
	}
	var g *GestoFila
	if derecha {
		g = f.GestoDerecha
	} else {
		g = f.GestoIzquierda
	}
	if g == nil || g.Hacer == nil || g.Accion == "" || g.Accion == "none" {
		return nil
	}
	return g
}

// umbralScrollVertical es cuánto basta mover en vertical para ceder el arrastre a la
// lista en cuanto el movimiento es claramente vertical, sin retener 10 dp extra sobre
// el `tapMoveThreshold` del driver móvil.
const umbralScrollVertical float32 = 4

func (f *FilaConversacion) desplazarVertical(e *fyne.DragEvent, dy float32) {
	if dy == 0 {
		return
	}
	if f.AlArrastrarV != nil {
		ev := *e
		ev.Dragged = fyne.Delta{DY: dy}
		f.AlArrastrarV(&ev)
		return
	}
	if f.AlDesplazarV != nil {
		f.AlDesplazarV(&fyne.ScrollEvent{PointEvent: e.PointEvent, Scrolled: fyne.Delta{DY: dy}})
	}
}

// Dragged es el gesto táctil de deslizar una fila (`useDeslizarFila`): horizontal
// descubre la acción (archivar / papelera / leído); vertical cede a la lista.
func (f *FilaConversacion) Dragged(e *fyne.DragEvent) {
	if !f.arrastrando {
		f.arrastrando = true
		f.arrastreX, f.arrastreY, f.arrastreDir = 0, 0, 0
		f.arrastreIni = time.Now()
	}
	f.arrastreX += e.Dragged.DX
	f.arrastreY += e.Dragged.DY
	if f.arrastreDir == 0 {
		if !esTactil() || (f.gesto(true) == nil && f.gesto(false) == nil) {
			f.arrastreDir = -1
			f.desplazarVertical(e, f.arrastreY)
			return
		}
		ax := float32(math.Abs(float64(f.arrastreX)))
		ay := float32(math.Abs(float64(f.arrastreY)))
		if ay >= umbralScrollVertical && ax < ui.DominioDeslizamiento*ay {
			f.arrastreDir = -1
			f.desplazarVertical(e, f.arrastreY)
			return
		}
		if ax < umbralInicioDeslizar && ay < umbralInicioDeslizar {
			return
		}
		if ax < ui.DominioDeslizamiento*ay || f.gesto(f.arrastreX > 0) == nil {
			f.arrastreDir = -1
			f.desplazarVertical(e, f.arrastreY)
			return
		}
		f.arrastreDir = 1
	}
	if f.arrastreDir < 0 {
		f.desplazarVertical(e, e.Dragged.DY)
		return
	}
	dx := f.arrastreX
	if (dx > 0 && f.gesto(true) == nil) || (dx < 0 && f.gesto(false) == nil) {
		dx = 0
	}
	if w := f.Size().Width; w > 0 {
		dx = max(-w, min(w, dx))
	}
	if dx != f.desplazaX {
		f.desplazaX = dx
		f.Refresh()
	}
}

// DragEnd dispara la acción si el deslizamiento supera `ui.DecidirDeslizamiento` y
// devuelve la fila a su posición de reposo.
func (f *FilaConversacion) DragEnd() {
	if !f.arrastrando {
		return
	}
	dir, dx, dy, ini, habia := f.arrastreDir, f.arrastreX, f.arrastreY, f.arrastreIni, f.desplazaX != 0
	f.arrastrando = false
	f.arrastreX, f.arrastreY, f.arrastreDir, f.desplazaX = 0, 0, 0, 0
	if dir < 0 {
		if f.AlFinDesplazarV != nil {
			f.AlFinDesplazarV()
		}
		return
	}
	if habia {
		f.Refresh()
	}
	if dir != 1 {
		return
	}
	ms := float64(time.Since(ini).Milliseconds())
	paso := ui.DecidirDeslizamiento(dx, dy, f.Size().Width, ms)
	switch paso {
	case -1:
		if g := f.gesto(true); g != nil {
			g.Hacer(f.Conv)
		}
	case 1:
		if g := f.gesto(false); g != nil {
			g.Hacer(f.Conv)
		}
	}
}

// CancelarArrastre descarta un deslizamiento interrumpido por el sistema antes del DragEnd
// (contrato `arrastreCancelable` de `ui/gestosmoviles.go`).
func (f *FilaConversacion) CancelarArrastre() {
	if !f.arrastrando && f.desplazaX == 0 {
		return
	}
	eraVertical, habia := f.arrastreDir < 0, f.desplazaX != 0
	f.arrastrando = false
	f.arrastreX, f.arrastreY, f.arrastreDir, f.desplazaX = 0, 0, 0, 0
	if eraVertical && f.AlFinDesplazarV != nil {
		f.AlFinDesplazarV()
	}
	if habia {
		f.Refresh()
	}
}

// MouseIn es `:hover`, que en la web solo se pinta si la fila NO está elegida.
func (f *FilaConversacion) MouseIn(e *desktop.MouseEvent) {
	f.sobreAvatar = e != nil && f.enZonaAvatar(e.Position)
	f.pasar(1)
}

// MouseMoved sigue el puntero sobre el avatar para mostrar la casilla superpuesta.
func (f *FilaConversacion) MouseMoved(e *desktop.MouseEvent) {
	enAv := e != nil && f.enZonaAvatar(e.Position)
	if enAv != f.sobreAvatar {
		f.sobreAvatar = enAv
		f.Refresh()
	}
}

// MouseOut devuelve la fila a su color de reposo.
func (f *FilaConversacion) MouseOut() {
	f.sobreAvatar = false
	f.pasar(-1)
}

// pasar lleva la cuenta del puntero. Fyne entrega el hover a UN solo objeto —el más
// profundo que lo acepte—, así que al pasar de la fila a un botón de su tira la fila
// recibe `MouseOut` y el botón `MouseIn`, en ese orden y antes de pintar. Con un
// booleano la tira se escondía justo cuando el puntero llegaba a ella; con la cuenta,
// la fila sigue «encima» mientras el puntero esté en ella o en cualquiera de sus
// botones, que es el `group-hover` de la web.
func (f *FilaConversacion) pasar(d int) {
	f.dentro = max(f.dentro+d, 0)
	f.Refresh()
}

func (f *FilaConversacion) pasarAvatar(d int) {
	f.dentroAvatar = max(f.dentroAvatar+d, 0)
	f.pasar(d)
}

func (f *FilaConversacion) encima() bool       { return f.dentro > 0 }
func (f *FilaConversacion) encimaAvatar() bool { return f.sobreAvatar || f.dentroAvatar > 0 }

// casillaFila extiende `ui.Eleccion` para mantener vivo el hover del avatar al entrar
// el puntero en la casilla superpuesta.
type casillaFila struct {
	ui.Eleccion
	fila     *FilaConversacion
	enfocada bool
}

var _ desktop.Hoverable = (*casillaFila)(nil)

func nuevaCasillaFila(f *FilaConversacion) *casillaFila {
	c := &casillaFila{fila: f}
	c.SinEtiqueta, c.LadoDedo = true, tema.Espacio(5) // `pointer-coarse:h-5 pointer-coarse:w-5`
	c.AlCambiar = func(bool) {
		if f.AlMarcar != nil {
			f.AlMarcar()
		}
	}
	c.ExtendBaseWidget(c)
	return c
}

func (c *casillaFila) MouseIn(e *desktop.MouseEvent) { c.Eleccion.MouseIn(e); c.fila.pasarAvatar(1) }

func (c *casillaFila) MouseOut() { c.Eleccion.MouseOut(); c.fila.pasarAvatar(-1) }

// AccessibilityLabel es lo que la web anuncia: el prefijo de no leído, el remitente, el
// asunto y, detrás, lo que en pantalla solo dicen un número, un glifo o la fecha. Sin el prefijo, un lector de pantalla no distingue leído de no leído,
// porque en pantalla eso lo dice el PESO de la letra y un punto de color.
func (f *FilaConversacion) AccessibilityLabel() string {
	s := ""
	if f.Conv.SinLeer && f.SinLeerTexto != "" {
		s = f.SinLeerTexto + " "
	}
	if f.Fijada && f.FijadaTexto != "" {
		s += f.FijadaTexto + ". "
	}
	s += f.Remitente
	if f.Conv.Importante && f.ImportanteTexto != "" {
		s += ", " + f.ImportanteTexto
	}
	s += " — " + f.Asunto
	if f.Conv.Respondida && f.RespondidaTexto != "" {
		s += ". " + f.RespondidaTexto
	}
	if t := f.T; t != nil {
		if f.Conv.Total > 1 {
			s += ". " + t.T("list.messagesInThread", i18n.Vars{"count": f.Conv.Total})
		}
		if f.Conv.Destacada {
			s += ". " + t.T("action.starred", nil)
		}
		if f.Conv.ConAdjunto {
			s += ". " + t.T("list.attachment", nil)
		}
	}
	switch {
	case (f.Vuelta || f.Pospuesta) && f.VueltaTexto != "":
		s += ". " + f.VueltaTexto
	case f.Fecha != "":
		s += ". " + f.Fecha
	}
	return s
}

// AccessibilityRole es `option` dentro de un listbox, que es lo que emite la web.
// Fyne 2.8.1 solo conoce cuatro roles y `option` no está: se anuncia como botón.
func (f *FilaConversacion) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}

// botonTriaje es un `RowAction`: el `ui.Boton` de siempre que además le cuenta a su
// fila cuándo entra y sale el puntero (ver `pasar`). Es extender el widget —la forma
// de Fyne de añadir comportamiento a uno ya hecho—, no copiarlo: se pinta, se mide y se
// enfoca con el código de `ui`.
type botonTriaje struct {
	ui.Boton
	fila *FilaConversacion
	// d es la ruta del glifo y relleno si va lleno (la estrella de un destacado).
	d       string
	relleno bool
	token   string
	conFoco bool
}

var _ desktop.Hoverable = (*botonTriaje)(nil)

func nuevoBotonTriaje(f *FilaConversacion, d string, relleno bool, token string, alPulsar func()) *botonTriaje {
	b := &botonTriaje{fila: f, d: d, relleno: relleno, token: token}
	b.Variante, b.Talla, b.SoloIcono, b.TamIcono = ui.Fantasma, ui.TallaXS, true, TallaGlifoTriaje
	b.AlPulsar = alPulsar
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if relleno {
		b.Glifo = GlifoRelleno(d, TallaGlifoTriaje, token, v)
	} else {
		b.Glifo = Glifo(d, TallaGlifoTriaje, token, v)
	}
	b.ExtendBaseWidget(b)
	return b
}

// MouseIn le avisa a la fila antes de encender su propio velo.
func (b *botonTriaje) MouseIn(e *desktop.MouseEvent) {
	b.Boton.MouseIn(e)
	b.fila.pasar(1)
	b.ayudar(true)
}

// MouseOut, igual al salir.
func (b *botonTriaje) MouseOut() {
	b.Boton.MouseOut()
	b.ayudar(false)
	b.fila.pasar(-1)
}

// Tapped cierra la pista: ya se ha elegido, y la fila puede irse con ella abierta.
func (b *botonTriaje) Tapped(e *fyne.PointEvent) {
	b.ayudar(false)
	b.Boton.Tapped(e)
}

// ayudar enseña o quita el `title` del botón. La pista es una por fila y se coloca bajo el
// botón señalado, no alrededor: la tira solo sabe de botones. Sin portal no sale, que la
// recortaría la lista.
func (b *botonTriaje) ayudar(si bool) {
	p := b.fila.pista
	if p == nil {
		return
	}
	p.Cerrar()
	p.Hide()
	if p.Portal = ui.PortalDePistas(b); !si || p.Portal == nil || b.Rotulo == "" {
		return
	}
	d := fyne.CurrentApp().Driver()
	p.Rotulo = b.Rotulo
	p.Move(d.AbsolutePositionForObject(b).Subtract(d.AbsolutePositionForObject(b.fila)))
	p.Resize(b.Size())
	p.Show()
	p.MouseIn(nil) // con su retardo
}

// botonEstrellaFila es el botón interactivo de estrella a la derecha de la línea 2 en la
// fila móvil estilo modernized (alterna destacado sin abrir la conversación).
type botonEstrellaFila struct {
	widget.BaseWidget

	Destacada bool
	Rotulo    string
	AlPulsar  func()
}

var (
	_ fyne.Widget     = (*botonEstrellaFila)(nil)
	_ fyne.Tappable   = (*botonEstrellaFila)(nil)
	_ fyne.Accessible = (*botonEstrellaFila)(nil)
)

func nuevoBotonEstrellaFila(alPulsar func()) *botonEstrellaFila {
	b := &botonEstrellaFila{AlPulsar: alPulsar}
	b.ExtendBaseWidget(b)
	return b
}

func (b *botonEstrellaFila) AccessibilityLabel() string { return b.Rotulo }

func (b *botonEstrellaFila) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}

func (b *botonEstrellaFila) Tapped(*fyne.PointEvent) {
	if b.AlPulsar != nil {
		b.AlPulsar()
	}
}

func (b *botonEstrellaFila) MinSize() fyne.Size {
	b.ExtendBaseWidget(b)
	return fyne.NewSquareSize(ui.SueloTactil(ladoBotonEstrella))
}

func (b *botonEstrellaFila) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &botonEstrellaFilaRenderer{
		b:     b,
		vacia: Glifo(EstrellaD, tallaEstrellaMovil, "text-subtle", v),
		llena: GlifoRelleno(EstrellaD, tallaEstrellaMovil, "warning-text", v),
	}
	r.objetos = []fyne.CanvasObject{r.vacia.Objeto(), r.llena.Objeto()}
	r.Refresh()
	return r
}

type botonEstrellaFilaRenderer struct {
	b            *botonEstrellaFila
	vacia, llena *iconos.Dibujo
	objetos      []fyne.CanvasObject
}

func (r *botonEstrellaFilaRenderer) MinSize() fyne.Size           { return r.b.MinSize() }
func (r *botonEstrellaFilaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *botonEstrellaFilaRenderer) Destroy()                     {}

func (r *botonEstrellaFilaRenderer) Layout(t fyne.Size) {
	x := (t.Width - tallaEstrellaMovil) / 2
	y := (t.Height - tallaEstrellaMovil) / 2
	r.vacia.Colocar(x, y, tallaEstrellaMovil)
	r.llena.Colocar(x, y, tallaEstrellaMovil)
}

func (r *botonEstrellaFilaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.vacia.Tenir("text-subtle", v)
	r.llena.Tenir("warning-text", v)
	r.vacia.Ver(!r.b.Destacada)
	r.llena.Ver(r.b.Destacada)
	r.Layout(r.b.Size())
}

// CreateRenderer compone la fila con primitivas y widgets de la suite.
func (f *FilaConversacion) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	selAvatar := canvas.NewRectangle(tema.Color("primary", v))
	selAvatar.CornerRadius = ladoAvatarMovil() * 0.26
	selAvatar.Hidden = true
	checkSel := iconos.Trazo(iconos.Tic, 20, "on-primary", v)
	checkSel.Ver(false)
	r := &filaRenderer{
		aro: ui.NuevoAro(esquinaFila, ui.SinHueco, v).Abierto(),
		f:   f,
		// Franja de gesto horizontal (`List.tsx`): detrás del cuerpo de la fila.
		fondoDeslizar: canvas.NewRectangle(color.NRGBA{}),
		textoDeslizar: ui.Texto("", tema.TextoSM, ui.SemiNegrita, tema.Color("text", v)),
		glifoDeslizar: [4]*iconos.Dibujo{
			Glifo(ArchivarD, tallaIconoDeslizar, "success-text", v),
			Glifo(PapeleraD, tallaIconoDeslizar, "danger-text", v),
			Glifo(LeidoD, tallaIconoDeslizar, "info-text", v),
			Glifo(SinLeerD, tallaIconoDeslizar, "info-text", v),
		},
		// El opaco de debajo no es decoración: dentro de un `widget.List` cada fila va
		// sobre un `listItem` de Fyne que pinta su propio fondo con el tema de serie.
		base:         canvas.NewRectangle(tema.Color("surface", v)),
		velo:         canvas.NewRectangle(color.NRGBA{}),
		galon:        canvas.NewRectangle(color.NRGBA{}),
		barraSinLeer: canvas.NewRectangle(color.NRGBA{}),
		aroAvatar:    canvas.NewCircle(color.NRGBA{}),
		filete:       canvas.NewRectangle(tema.Color("border-subtle", v)),
		cajaCuantos:  ui.NuevaCaja(tema.Color("surface-sunken", v), tema.Color("border-subtle", v), tema.Forma("radius-control")).ConTrazo(),
		selAvatar:    selAvatar,
		checkSel:     checkSel,
		punto:        canvas.NewCircle(color.NRGBA{}),
		avatar:       ui.NuevoAvatar(""),
		nombre:       ui.Texto("", tema.TextoBase, ui.Normal, tema.Color("text", v)),
		asunto:       ui.Texto("", tema.TextoSM, ui.Normal, tema.Color("text-muted", v)),
		extracto:     ui.Texto("", escalonExtracto, ui.Normal, tema.Color("text-subtle", v)),
		fecha:        ui.Texto("", tema.TextoXS, ui.Normal, tema.Color("text-subtle", v)),
		cuantos:      ui.Texto("", escalonCuantos, ui.SemiNegrita, tema.Color("text-muted", v)),
		estrella:     GlifoRelleno(EstrellaD, TallaEstrella, "warning-text", v),
		respondida:   Glifo(ResponderD, TallaMarca, "text-subtle", v),
		clip:         Glifo(ClipD, TallaMarca, "text-subtle", v),
		reloj:        Glifo(RelojD, TallaMarca, "primary-text", v),
		chincheta:    Glifo(ChinchetaD, TallaMarca, "text-subtle", v),
		importante:   iconos.Trazo(iconos.UsuarioVisto, TallaMarca, "primary-text", v),
		cajaTriaje:   ui.NuevaCaja(tema.Color("surface-raised", v), tema.Color("border-subtle", v), tema.Forma("radius-control")),
		// `shadow-[var(--shadow-sm)]`: la del token, no la de la utilidad.
		sombraTriaje: ui.NuevaSombra(tema.SombraSM, tema.Forma("radius-control")),
	}
	r.avatar.Talla = ui.AvatarSM
	r.casilla = nuevaCasillaFila(f)
	con := func(h func(*Acciones) func(Conversacion)) func() {
		return func() {
			if f.Acciones != nil {
				if accion := h(f.Acciones); accion != nil {
					accion(f.Conv)
				}
			}
		}
	}
	destacar := con(func(a *Acciones) func(Conversacion) { return a.Destacar })
	leido := con(func(a *Acciones) func(Conversacion) { return a.Leido })
	r.btnEstrella = nuevoBotonEstrellaFila(destacar)
	r.btnEstrella.Hide()
	// El orden de la web: estrella, leído, archivar, papelera, spam y «no es spam».
	// Los conmutadores son DOS botones cada uno y se enseña el que toca: el glifo
	// cambia de dibujo (lleno o no, sobre abierto o cerrado) y no solo de color.
	r.triaje = []*botonTriaje{
		nuevoBotonTriaje(f, EstrellaD, false, "primary-text", destacar),
		nuevoBotonTriaje(f, EstrellaD, true, "warning-text", destacar),
		nuevoBotonTriaje(f, LeidoD, false, "primary-text", leido),
		nuevoBotonTriaje(f, SinLeerD, false, "primary-text", leido),
		nuevoBotonTriaje(f, ArchivarD, false, "primary-text", con(func(a *Acciones) func(Conversacion) { return a.Archivar })),
		nuevoBotonTriaje(f, PapeleraD, false, "primary-text", con(func(a *Acciones) func(Conversacion) { return a.Papelera })),
		nuevoBotonTriaje(f, SpamD, false, "primary-text", con(func(a *Acciones) func(Conversacion) { return a.Spam })),
		nuevoBotonTriaje(f, SpamD, false, "primary-text", con(func(a *Acciones) func(Conversacion) { return a.NoSpam })),
	}
	botones := make([]fyne.CanvasObject, 0, len(r.triaje))
	for _, b := range r.triaje {
		botones = append(botones, b)
	}
	r.tira = ui.NuevaTiraDeslizable(LadoBotonTriaje, HuecoTriaje, botones...)
	r.tira.Relleno = fyne.NewSize(RellenoTriaje, 0)
	r.tira.AlDesplazarV = func(e *fyne.ScrollEvent) {
		if f.AlDesplazarV != nil {
			f.AlDesplazarV(e)
		}
	}
	f.pista = ui.NuevaPista("", canvas.NewRectangle(color.Transparent))
	f.pista.Hide()
	r.montar()
	r.Refresh()
	return r
}

// chipFila es un chip de etiqueta (o la píldora `+N` de sobrantes): la píldora, su
// punto (escondido en `+N`) y el texto.
type chipFila struct {
	caja    *ui.Caja
	punto   *canvas.Circle
	nombre  *canvas.Text
	esExtra bool
	texto   string
}

type filaRenderer struct {
	f                                       *FilaConversacion
	aro                                     *ui.Aro
	fondoDeslizar                           *canvas.Rectangle
	textoDeslizar                           *canvas.Text
	glifoDeslizar                           [4]*iconos.Dibujo // 0 archive, 1 trash, 2 read, 3 unread
	glifoActivo                             int
	base, velo, galon, barraSinLeer, filete *canvas.Rectangle
	cajaCuantos, cajaTriaje                 *ui.Caja
	sombraTriaje                            *ui.Sombra
	selAvatar                               *canvas.Rectangle
	checkSel                                *iconos.Dibujo
	punto                                   *canvas.Circle
	casilla                                 *casillaFila
	avatar                                  *ui.Avatar
	aroAvatar                               *canvas.Circle // `ring-1 ring-border-subtle`, en escritorio
	nombre, asunto, extracto                *canvas.Text
	fecha, cuantos                          *canvas.Text
	estrella, respondida                    *iconos.Dibujo
	clip, reloj, chincheta, importante      *iconos.Dibujo
	btnEstrella                             *botonEstrellaFila
	triaje                                  []*botonTriaje
	tira                                    *ui.TiraDeslizable
	chips                                   []chipFila
	marcas                                  []marcaFila
	objetos                                 []fyne.CanvasObject
}

// marcaFila es el fondo de un término buscado en una línea de la fila: bajo qué texto y
// entre qué runas del texto ENTERO, antes de truncarlo.
type marcaFila struct {
	r     *canvas.Rectangle
	texto *canvas.Text
	a, b  int
}

// montar arma la lista de objetos en el orden en que se pintan. Se rehace cuando
// cambia el número de chips o de marcas de lo buscado, que es lo variable de la fila.
func (r *filaRenderer) montar() {
	f := r.f
	r.objetos = []fyne.CanvasObject{
		r.fondoDeslizar,
		r.glifoDeslizar[0].Objeto(), r.glifoDeslizar[1].Objeto(), r.glifoDeslizar[2].Objeto(), r.glifoDeslizar[3].Objeto(),
		r.textoDeslizar,
		r.base, r.velo, r.galon, r.barraSinLeer, r.punto,
		// La casilla, DEBAJO del avatar: en la fila del cursor está siempre, para que el
		// tabulador llegue a ella, y solo se ve cuando el avatar se quita.
		r.casilla, r.aroAvatar, r.avatar, r.selAvatar, r.checkSel.Objeto(),
	}
	// Los fondos de lo buscado, detrás del texto.
	for _, m := range r.marcas {
		r.objetos = append(r.objetos, m.r)
	}
	r.objetos = append(r.objetos,
		r.nombre, r.asunto, r.extracto, r.fecha, r.respondida.Objeto(), r.estrella.Objeto(),
		r.reloj.Objeto(), r.clip.Objeto(), r.chincheta.Objeto(), r.importante.Objeto(), r.btnEstrella,
		r.filete,
	)
	r.objetos = append(append(r.objetos, r.cajaCuantos.Objetos()...), r.cuantos)
	for _, c := range r.chips {
		r.objetos = append(r.objetos, c.caja.Objetos()...)
		r.objetos = append(r.objetos, c.punto, c.nombre)
	}
	r.objetos = append(r.objetos, r.aro.Objetos()...)
	// El triaje, encima de todo (`z-10`): tapa la fecha y las marcas.
	r.objetos = append(append(append(r.objetos, r.sombraTriaje.Objeto()), r.cajaTriaje.Objetos()...), f.pista, r.tira)
}

// MinSize es la que decide el alto de TODAS las filas del `widget.List`: la lista toma
// el MinSize del objeto que devuelve su `CreateItem` y lo aplica a todas. Una fila con
// etiquetas crece, y ese alto se lo pone la bandeja con `SetItemHeight`.
func (r *filaRenderer) MinSize() fyne.Size {
	return fyne.NewSize(inicioTextoFila()+MargenFila, AltoFilaConversacion())
}

func (r *filaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *filaRenderer) Destroy()                     {}

// colocarRemitente reparte la línea del remitente: el nombre truncado, la marca de
// importante y la pastilla del número a `gap-1.5`, y a la derecha (`ms-auto pl-2`) la
// chincheta, la flecha, la estrella y la fecha, con su reloj si es la de vuelta.
func (r *filaRenderer) colocarRemitente(x, y, disponible float32) {
	f, linea := r.f, tema.TextoBase.Linea
	enLinea := func(alto float32) float32 { return y + (linea-alto)/2 }
	fin := x + disponible - ui.Medir(f.Fecha, tema.TextoXS, r.pesoSegundo()).Width
	ui.ColocarTexto(r.fecha, tema.TextoXS, fin, enLinea(tema.TextoXS.Linea))
	if f.conReloj() {
		fin -= HuecoReloj + TallaMarca
		r.reloj.Colocar(fin, enLinea(TallaMarca), TallaMarca)
	}
	for _, m := range []struct {
		hay   bool
		d     *iconos.Dibujo
		talla float32
	}{
		{f.Conv.Destacada, r.estrella, TallaEstrella},
		{f.Conv.Respondida, r.respondida, TallaMarca},
		{f.Fijada, r.chincheta, TallaMarca},
	} {
		if m.hay {
			fin -= HuecoMarcas + m.talla
			m.d.Colocar(fin, enLinea(m.talla), m.talla)
		}
	}
	libre := fin - HuecoGrupo - HuecoMarcas - x
	if f.Conv.Importante {
		libre -= HuecoMarcas + TallaMarca
	}
	if f.Conv.Total > 1 {
		libre -= HuecoMarcas + r.anchoCuantos()
	}
	x0 := x
	x += ui.Truncar(r.nombre, f.Remitente, tema.TextoBase, r.peso(), max(libre, 0)) + HuecoMarcas
	ui.ColocarTexto(r.nombre, tema.TextoBase, x0, y)
	r.colocarMarcas(r.nombre, tema.TextoBase, r.peso(), x0, y)
	if f.Conv.Importante {
		r.importante.Colocar(x, enLinea(TallaMarca), TallaMarca)
		x += TallaMarca + HuecoMarcas
	}
	if f.Conv.Total > 1 {
		r.colocarCuantos(x, enLinea(ladoCuantos))
	}
}

// anchoCuantos y colocarCuantos son la pastilla del número de mensajes.
func (r *filaRenderer) anchoCuantos() float32 {
	return max(ui.Medir(r.cuantos.Text, escalonCuantos, ui.SemiNegrita).Width+2*rellenoCuantos, ladoCuantos)
}

func (r *filaRenderer) colocarCuantos(x, y float32) {
	ancho := r.anchoCuantos()
	ui.MoverCaja(r.cajaCuantos, fyne.NewPos(x, y), fyne.NewSize(ancho, ladoCuantos))
	texto := ui.Medir(r.cuantos.Text, escalonCuantos, ui.SemiNegrita).Width
	ui.ColocarTexto(r.cuantos, escalonCuantos, x+(ancho-texto)/2, y+(ladoCuantos-escalonCuantos.Linea)/2)
}

func (r *filaRenderer) Layout(t fyne.Size) {
	if r.f.Movil {
		r.layoutMovil(t)
		return
	}
	f := r.f
	dx := f.desplazaX
	contenido := t.Height - tema.Borde
	centro := func(alto float32) float32 { return (contenido - alto) / 2 }

	// Franja de gesto al deslizar (`List.tsx`): rellena el hueco descubierto.
	r.colocarDeslizar(t, dx, contenido)

	r.base.Resize(t)
	r.base.Move(fyne.NewPos(dx, 0))
	// El `border-b` va DENTRO de la caja (`box-sizing: border-box`), y el `border-l`
	// ocupa su ancho a la izquierda. El velo y la barra, con la sangría y el radio de
	// la forma. El filete (`after:inset-x-0`) y la barra cuentan desde dentro del `border-l`.
	r.filete.Resize(fyne.NewSize(max(t.Width-ui.BarraFila(), 0), tema.Borde))
	r.filete.Move(fyne.NewPos(dx+ui.BarraFila(), t.Height-tema.Borde))
	r.colocarAro(fyne.NewPos(dx, 0), fyne.NewSize(t.Width, contenido))
	ui.ColocarVeloFila(r.velo, r.galon, t.Width, contenido)
	if dx != 0 {
		r.velo.Move(r.velo.Position().Add(fyne.NewPos(dx, 0)))
		r.galon.Move(r.galon.Position().Add(fyne.NewPos(dx, 0)))
	}
	// Barra izquierda de 2,5 dp para no leídos (paridad con `.sytue-mail-row-unread::before`).
	r.barraSinLeer.CornerRadius = 1.25
	r.barraSinLeer.Move(fyne.NewPos(dx+ui.BarraFila()+3, 10))
	r.barraSinLeer.Resize(fyne.NewSize(2.5, max(contenido-20, 0)))

	// Delantero (`MessageList.tsx`): punto de 6 px · gap-1.5 · avatar `sm` (32 px) con la
	// casilla superpuesta encima (diana 44×44 en táctil, sin columna permanente aparte).
	x := dx + ui.InicioFila()
	r.punto.Resize(fyne.NewSize(PuntoSinLeer, PuntoSinLeer))
	r.punto.Move(fyne.NewPos(x, centro(PuntoSinLeer)))
	x += PuntoSinLeer + HuecoDelantero
	lado := ui.MedidaAvatar(ui.AvatarSM)
	r.avatar.Talla = ui.AvatarSM
	r.avatar.Resize(lado)
	r.avatar.Move(fyne.NewPos(x, centro(lado.Height)))
	r.aroAvatar.Resize(lado.AddWidthHeight(2*tema.Borde, 2*tema.Borde))
	r.aroAvatar.Move(fyne.NewPos(x-tema.Borde, centro(lado.Height)-tema.Borde))
	posCas, medCas := f.zonaAvatar(t)
	r.casilla.Resize(medCas)
	r.casilla.Move(fyne.NewPos(dx+posCas.X, posCas.Y))
	x += lado.Width + HuecoBloque

	// La columna de texto es `flex-1 min-w-0`: lo que queda hasta el margen, y con
	// truncado. Va centrada como bloque (`items-center` del `li`), que solo se nota
	// con chips. La fecha y el clip van dentro, cada uno en su línea.
	derecha := dx + t.Width - MargenFila
	disponible := max(derecha-x, 0)
	_, _, altoChips := ColocarChips(f.Chips, disponible)
	bloque := AltoTextoFila
	if f.Compacta {
		bloque = tema.TextoBase.Linea + tema.TextoSM.Linea
	}
	if len(f.Chips) > 0 {
		bloque += altoTiraConChips + altoChips
	}
	y := centro(bloque)
	r.colocarRemitente(x, y, disponible)
	if r.tira.Visible() {
		r.colocarTriaje(derecha, y+(tema.TextoBase.Linea-AltoTriaje)/2, disponible)
	}
	y += tema.TextoBase.Linea

	// El asunto es `flex-1 truncate` y el clip, `shrink-0` a su derecha.
	anchoAsunto := disponible
	if f.Conv.ConAdjunto {
		anchoAsunto -= TallaMarca + HuecoClip
		r.clip.Colocar(derecha-TallaMarca, y+(tema.TextoSM.Linea-TallaMarca)/2, TallaMarca)
	}
	ui.Truncar(r.asunto, f.Asunto, tema.TextoSM, r.pesoSegundo(), max(anchoAsunto, 0))
	ui.ColocarTexto(r.asunto, tema.TextoSM, x, y)
	r.colocarMarcas(r.asunto, tema.TextoSM, r.pesoSegundo(), x, y)
	y += tema.TextoSM.Linea

	if !f.Compacta {
		y += HuecoLineas
		ui.Truncar(r.extracto, f.extracto(), escalonExtracto, ui.Normal, disponible)
		ui.ColocarTexto(r.extracto, escalonExtracto, x, y)
		r.colocarMarcas(r.extracto, escalonExtracto, ui.Normal, x, y)
		y += escalonExtracto.Linea
	}
	if len(f.Chips) > 0 {
		r.colocarChips(x, y+altoTiraConChips, disponible)
	}
}

// layoutMovil coloca la fila de dos líneas estilo modernized: avatar squircle de 40×40
// a la izquierda, remitente + [N] + clip + fecha en la línea 1 y asunto + estrella
// interactiva en la línea 2, sin extracto ni filete inferior.
func (r *filaRenderer) layoutMovil(t fyne.Size) {
	f := r.f
	dx := f.desplazaX
	r.colocarDeslizar(t, dx, t.Height)
	r.colocarAro(fyne.NewPos(dx, 0), t)
	r.base.Move(fyne.NewPos(dx, 0))
	r.base.Resize(t)
	ui.ColocarVeloFila(r.velo, r.galon, t.Width, t.Height)
	if dx != 0 {
		r.velo.Move(r.velo.Position().Add(fyne.NewPos(dx, 0)))
		r.galon.Move(r.galon.Position().Add(fyne.NewPos(dx, 0)))
	}

	lado := ladoAvatarMovil()
	ay := (t.Height - lado) / 2 // `items-center`, también con chips
	if f.Marcada {
		r.selAvatar.Move(fyne.NewPos(dx+margenFilaMovil, ay))
		r.selAvatar.Resize(fyne.NewSize(lado, lado))
		r.selAvatar.CornerRadius = lado * 0.26
		r.checkSel.Colocar(dx+margenFilaMovil+(lado-20)/2, ay+(lado-20)/2, 20)
	} else {
		r.avatar.Move(fyne.NewPos(dx+margenFilaMovil, ay))
		r.avatar.Resize(fyne.NewSize(lado, lado))
	}

	x := dx + margenFilaMovil + lado + huecoAvatarMovil
	derecha := dx + t.Width - margenFilaMovil
	disponible := max(derecha-x, 0)
	_, _, altoChips := ColocarChips(f.Chips, disponible)
	bloque := tallaRemitenteMovil.Linea + tallaAsuntoMovil.Linea
	if len(f.Chips) > 0 {
		bloque += tema.Espacio(1) + altoChips
	}
	y := max((t.Height-bloque)/2, 6)

	// Línea 1: meta derecha (fecha ← reloj ← clip ← respondida) y remitente + [N] a la izquierda.
	anchoFecha := ui.Medir(f.Fecha, tallaFechaMovil, r.pesoSegundo()).Width
	metaX := derecha - anchoFecha
	ui.ColocarTexto(r.fecha, tallaFechaMovil, metaX, y+(tallaRemitenteMovil.Linea-tallaFechaMovil.Linea)/2)
	if f.conReloj() {
		metaX -= 4 + TallaMarca
		r.reloj.Colocar(metaX, y+(tallaRemitenteMovil.Linea-TallaMarca)/2, TallaMarca)
	}
	if f.Conv.ConAdjunto {
		metaX -= 6 + TallaMarca
		r.clip.Colocar(metaX, y+(tallaRemitenteMovil.Linea-TallaMarca)/2, TallaMarca)
	}
	if f.Conv.Respondida {
		metaX -= 6 + TallaMarca
		r.respondida.Colocar(metaX, y+(tallaRemitenteMovil.Linea-TallaMarca)/2, TallaMarca)
	}
	if f.Fijada {
		metaX -= 6 + TallaMarca
		r.chincheta.Colocar(metaX, y+(tallaRemitenteMovil.Linea-TallaMarca)/2, TallaMarca)
	}

	libreNombre := max(metaX-8-x, 0)
	if f.Conv.Total > 1 {
		libreNombre = max(libreNombre-r.anchoCuantos()-HuecoMarcas, 0)
	}
	if f.Conv.Importante {
		libreNombre = max(libreNombre-TallaMarca-6, 0)
	}
	anchoNombre := ui.Truncar(r.nombre, f.Remitente, tallaRemitenteMovil, r.peso(), libreNombre)
	ui.ColocarTexto(r.nombre, tallaRemitenteMovil, x, y)
	r.colocarMarcas(r.nombre, tallaRemitenteMovil, r.peso(), x, y)
	if f.Conv.Importante {
		r.importante.Colocar(x+anchoNombre+6, y+(tallaRemitenteMovil.Linea-TallaMarca)/2, TallaMarca)
		anchoNombre += 6 + TallaMarca
	}
	if f.Conv.Total > 1 {
		r.colocarCuantos(x+anchoNombre+HuecoMarcas, y+(tallaRemitenteMovil.Linea-ladoCuantos)/2)
	}
	y += tallaRemitenteMovil.Linea

	// Línea 2: asunto truncado + botón interactivo de estrella alineado a la derecha.
	anchoAsunto := disponible
	if r.btnEstrella.Visible() {
		anchoAsunto = max(disponible-tallaEstrellaMovil-10, 0)
		ex := derecha - ladoBotonEstrella + (ladoBotonEstrella-tallaEstrellaMovil)/2
		ey := y + (tallaAsuntoMovil.Linea-ladoBotonEstrella)/2
		ui.ColocarDiana(r.btnEstrella, fyne.NewPos(ex, ey), fyne.NewSquareSize(ladoBotonEstrella))
	}
	ui.Truncar(r.asunto, f.Asunto, tallaAsuntoMovil, ui.Normal, anchoAsunto)
	ui.ColocarTexto(r.asunto, tallaAsuntoMovil, x, y)
	r.colocarMarcas(r.asunto, tallaAsuntoMovil, ui.Normal, x, y)
	y += tallaAsuntoMovil.Linea

	if len(f.Chips) > 0 {
		r.colocarChips(x, y+tema.Espacio(1), disponible)
	}
}

// colocarMarcas pone los fondos de lo buscado bajo `t`, ya truncado y colocado en (x, y)
// con su escalón y su peso: cada uno bajo su trozo de la línea. Lo que se queda detrás de
// los puntos suspensivos no se ve, y su fondo tampoco; uno partido por el corte se marca
// hasta él.
func (r *filaRenderer) colocarMarcas(t *canvas.Text, e tema.Escalon, p ui.Peso, x, y float32) {
	if len(r.marcas) == 0 {
		return
	}
	visible := []rune(strings.TrimSuffix(t.Text, "…"))
	for _, m := range r.marcas {
		if m.texto != t {
			continue
		}
		b := min(m.b, len(visible))
		if m.a >= b || !t.Visible() {
			m.r.Hide()
			continue
		}
		m.r.Show()
		m.r.Move(fyne.NewPos(x+ui.Medir(string(visible[:m.a]), e, p).Width, y))
		m.r.Resize(fyne.NewSize(ui.Medir(string(visible[m.a:b]), e, p).Width, e.Linea))
	}
}

// marcar rehace los fondos de lo buscado con los textos ENTEROS de la fila y dice si ha
// cambiado cuántos hay, que es cuando hay que volver a montar la lista de objetos.
func (r *filaRenderer) marcar(v tema.Variante) bool {
	antes, n := len(r.marcas), 0
	if q := r.f.Resalte; strings.TrimSpace(q) != "" {
		for _, l := range []struct {
			t        *canvas.Text
			completo string
		}{{r.nombre, r.f.Remitente}, {r.asunto, r.f.Asunto}, {r.extracto, r.f.extracto()}} {
			for _, rg := range buscar.RangosDeConsulta([]rune(l.completo), q) {
				if n == len(r.marcas) {
					fondo := canvas.NewRectangle(color.NRGBA{})
					fondo.CornerRadius = tema.RadioSM // `border-radius: 0.125rem`
					r.marcas = append(r.marcas, marcaFila{r: fondo})
				}
				m := &r.marcas[n]
				m.texto, m.a, m.b = l.t, rg[0], rg[1]
				m.r.FillColor = colorResalte(v)
				n++
			}
		}
	}
	r.marcas = r.marcas[:n]
	return n != antes
}

// colorResalte es el fondo de lo buscado: el de `.sytue-resalte` en la web (#fff3a3, y
// #6b5d00 en oscuro), el mismo de los resultados de Notes.
func colorResalte(v tema.Variante) color.NRGBA {
	if v == tema.Oscuro {
		return color.NRGBA{R: 0x6b, G: 0x5d, A: 0xff}
	}
	return color.NRGBA{R: 0xff, G: 0xf3, B: 0xa3, A: 0xff}
}

// AltoTriaje es la caja del triaje: los botones de 24 y su filete.
var AltoTriaje = LadoBotonTriaje + 2*tema.Borde

// colocarTriaje pone la caja del triaje contra el margen derecho (`right-0`), del ancho de
// sus botones y sin pasar de la columna (`max-w-full overflow-x-auto` sin barra): lo que no
// cabe se recorta y se alcanza con el gesto o el tabulador, como en la web.
func (r *filaRenderer) colocarTriaje(derecha, y, disponible float32) {
	ancho := min(r.tira.AnchoContenido()+2*tema.Borde, disponible)
	pos, tam := fyne.NewPos(derecha-ancho, y), fyne.NewSize(ancho, AltoTriaje)
	r.sombraTriaje.Ajustar(pos, tam, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	ui.MoverCaja(r.cajaTriaje, pos, tam)
	r.tira.Move(pos.AddXY(tema.Borde, tema.Borde))
	r.tira.Resize(fyne.NewSize(max(ancho-2*tema.Borde, 0), LadoBotonTriaje))
	r.tira.Refresh()
}

// colocarDeslizar coloca la franja revelada detrás de la fila durante un gesto táctil.
func (r *filaRenderer) colocarDeslizar(t fyne.Size, dx, contenido float32) {
	if dx == 0 || r.glifoActivo < 0 {
		return
	}
	r.fondoDeslizar.Move(fyne.NewPos(0, 0))
	r.fondoDeslizar.Resize(fyne.NewSize(t.Width, contenido))
	margen := tema.Espacio(4) // px-4
	hueco := tema.Espacio(2)  // gap-2
	wTexto := ui.Medir(r.textoDeslizar.Text, tema.TextoSM, ui.SemiNegrita).Width
	g := r.glifoDeslizar[r.glifoActivo]
	if dx > 0 {
		g.Colocar(margen, (contenido-tallaIconoDeslizar)/2, tallaIconoDeslizar)
		ui.ColocarTexto(r.textoDeslizar, tema.TextoSM, margen+tallaIconoDeslizar+hueco, (contenido-tema.TextoSM.Linea)/2)
	} else {
		tx := t.Width - margen - wTexto
		ui.ColocarTexto(r.textoDeslizar, tema.TextoSM, tx, (contenido-tema.TextoSM.Linea)/2)
		g.Colocar(tx-hueco-tallaIconoDeslizar, (contenido-tallaIconoDeslizar)/2, tallaIconoDeslizar)
	}
}

// colocarChips pone los chips (y la píldora `+N` si hay más de MaxChipsFila) con el
// reparto de ColocarChips.
func (r *filaRenderer) colocarChips(x, y, disponible float32) {
	pos, anchos, _ := ColocarChips(r.f.Chips, disponible)
	for i, c := range r.chips {
		if i >= len(pos) {
			break
		}
		cx, cy, w := x+pos[i].X, y+pos[i].Y, anchos[i]
		ui.MoverCaja(c.caja, fyne.NewPos(cx, cy), fyne.NewSize(w, AltoChip))
		px := cx + tema.Borde + MargenChip
		if !c.esExtra {
			c.punto.Move(fyne.NewPos(px, cy+(AltoChip-PuntoChip)/2))
			c.punto.Resize(fyne.NewSize(PuntoChip, PuntoChip))
			px += PuntoChip + HuecoChip
		}
		ui.Truncar(c.nombre, c.texto, escalonChip, ui.Medio, cx+w-tema.Borde-MargenChip-px)
		ui.ColocarTexto(c.nombre, escalonChip, px, cy+tema.Borde+rellenoChipArriba)
	}
}

// extracto es el texto ENTERO de la tercera línea, antes de truncar: el del mensaje o
// «Sin vista previa».
// conReloj: la fecha va con el reloj de «Posponer» si dice cuándo vuelve o cuándo
// volvió.
func (f *FilaConversacion) conReloj() bool { return f.Pospuesta || f.Vuelta }

func (f *FilaConversacion) extracto() string {
	if e := f.Conv.Ultimo.Extracto; e != "" || f.T == nil {
		return e
	}
	return f.T.T("list.noPreview", nil)
}

// peso es el 400 → 700 del REMITENTE en la bandeja. NO es el 500 → 600 del `ListItem`
// genérico: Mail lo pisa a propósito con `font-normal`/`font-bold` porque un escalón de
// 100 a 12,25 px no se percibe y la bandeja se leía como un bloque uniforme.
func (r *filaRenderer) peso() ui.Peso {
	if r.f.Conv.SinLeer {
		return ui.Negrita
	}
	return ui.Normal
}

// pesoSegundo es el del asunto y la fecha: 400 → 600. Un no leído se distingue por
// peso y tinta plena, no por el color de la marca (ADR 0092), y el asunto va un escalón
// por debajo del remitente para que la fila no sea un bloque de negrita.
func (r *filaRenderer) pesoSegundo() ui.Peso {
	if r.f.Conv.SinLeer {
		return ui.SemiNegrita
	}
	return ui.Normal
}

func (r *filaRenderer) pintarFondo(v tema.Variante) {
	f := r.f
	// El orden de la web: elegida gana, y el hover solo existe en la otra rama. Una
	// fila MARCADA con la casilla se pinta como elegida —sin galón—: con la selección
	// repartida por la lista, la casilla de 14 px no basta para ver qué va a recibir
	// la acción en lote.
	switch {
	case f.Abierta && !f.Movil:
		r.velo.FillColor = tema.Color("selected", v)
		r.galon.FillColor = tema.Color("primary", v)
	case f.Marcada:
		r.velo.FillColor = tema.Color("selected", v)
		r.galon.FillColor = color.NRGBA{}
	case (f.encima() || f.aroVisible()) && !f.Movil:
		r.velo.FillColor = tema.Color("bg-subtle", v)
		r.galon.FillColor = color.NRGBA{}
	default:
		r.velo.FillColor = color.NRGBA{}
		r.galon.FillColor = color.NRGBA{}
	}
}

func (r *filaRenderer) pintarMovil(v tema.Variante) {
	f := r.f
	r.nombre.TextSize = tallaRemitenteMovil.Tam
	r.asunto.TextSize = tallaAsuntoMovil.Tam
	r.asunto.FontSource = ui.Normal.Cara()
	r.fecha.TextSize = tallaFechaMovil.Tam
	r.filete.Hide()
	r.barraSinLeer.Hide()
	r.punto.Hide()
	r.casilla.Hide()
	r.extracto.Hide()
	r.verTriaje(false)
	r.estrella.Ver(false)
	r.cajaCuantos.CambiarRadio(radioCuantosMovil)
	r.cajaCuantos.Pintar(color.NRGBA{}, tema.Color("border-strong", v))
	r.selAvatar.FillColor = tema.Color("primary", v)
	r.checkSel.Tenir("on-primary", v)
	verlo(r.avatar, !f.Marcada)
	r.aroAvatar.Hide()
	verlo(r.selAvatar, f.Marcada)
	r.checkSel.Ver(f.Marcada)
	r.btnEstrella.Destacada = f.Conv.Destacada
	if f.T != nil {
		if f.Conv.Destacada {
			r.btnEstrella.Rotulo = f.T.T("action.unstar", nil)
		} else {
			r.btnEstrella.Rotulo = f.T.T("action.star", nil)
		}
	}
	verlo(r.btnEstrella, f.Acciones != nil && f.Acciones.Destacar != nil)
}

func (r *filaRenderer) pintarEscritorio(v tema.Variante) {
	f := r.f
	r.nombre.TextSize = tema.TextoBase.Tam
	r.asunto.TextSize = tema.TextoSM.Tam
	r.fecha.TextSize = tema.TextoXS.Tam
	r.filete.Show()
	r.barraSinLeer.Show()
	r.punto.Show()
	r.extracto.Hidden = f.Compacta
	r.cajaCuantos.CambiarRadio(tema.Forma("radius-control"))
	r.cajaCuantos.Pintar(tema.Color("surface-sunken", v), tema.Color("border-subtle", v))
	r.selAvatar.Hide()
	r.checkSel.Ver(false)
	r.btnEstrella.Hide()
	// Casilla superpuesta sobre el avatar (`MessageList.tsx`): visible al estar marcada,
	// con selección activa o al pasar el ratón sobre el avatar (en táctil, avatar en reposo
	// y tocar el avatar o pulsación larga inician la selección).
	mostrarCasilla := f.ConCasilla && (f.Marcada || f.SeleccionActiva || r.casilla.enfocada || (!esTactil() && f.encimaAvatar()))
	verlo(r.avatar, !mostrarCasilla)
	r.aroAvatar.FillColor = tokens.Crudo("border-subtle", v)
	verlo(r.aroAvatar, !mostrarCasilla)
	verlo(r.casilla, mostrarCasilla || f.ConCasilla && f.EsCursor && !esTactil())
	r.casilla.EnElRecorrido(f.EsCursor)
	r.estrella.Ver(f.Conv.Destacada)
	r.pintarTriaje(v)
}

func (r *filaRenderer) Refresh() {
	f := r.f
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.base.FillColor = tema.Color("surface", v)
	r.filete.FillColor = tema.Color("border-subtle", v) // `after:bg-border-subtle`
	r.pintarFondo(v)

	tinta, tintaSub := tema.Color("text", v), tema.Color("text-muted", v)
	tintaFecha := tema.Color("text-subtle", v)
	if f.Conv.SinLeer {
		tintaSub, tintaFecha = tinta, tinta
	}
	if f.Pospuesta {
		tintaFecha = tema.Color("primary-text", v)
	}
	tintaNombre := tinta
	if f.Movil && !f.Conv.SinLeer {
		tintaNombre = tema.Color("text-muted", v)
	}
	cara, segunda := r.peso().Cara(), r.pesoSegundo().Cara()
	r.nombre.Text, r.nombre.Color, r.nombre.FontSource = f.Remitente, tintaNombre, cara
	r.asunto.Text, r.asunto.Color, r.asunto.FontSource = f.Asunto, tintaSub, segunda
	// El extracto va SIEMPRE en `text-subtle` y en 400 (`font-normal`), también en un
	// no leído: lo que destaca es el asunto, no el resumen.
	r.extracto.Text = f.extracto()
	r.extracto.Color, r.extracto.FontSource = tema.Color("text-subtle", v), ui.Normal.Cara()
	r.fecha.Text, r.fecha.Color, r.fecha.FontSource = f.Fecha, tintaFecha, segunda
	r.cuantos.Text = ""
	if f.Conv.Total > 1 {
		r.cuantos.Text = numero(f.Conv.Total)
	}
	r.cuantos.Color = tema.Color("text-muted", v)
	r.cajaCuantos.Ver(f.Conv.Total > 1)

	r.punto.FillColor = color.NRGBA{}
	r.barraSinLeer.FillColor = color.NRGBA{}
	if f.Conv.SinLeer {
		r.punto.FillColor = tema.Color("primary-600", v)
		if !f.Abierta && !f.Marcada {
			r.barraSinLeer.FillColor = tema.Color("primary", v)
		}
	}
	r.avatar.Talla = ui.AvatarSM
	r.avatar.Nombre = f.Remitente
	if f.Avatar != "" {
		r.avatar.Nombre = f.Avatar
	}
	r.avatar.Foto, r.avatar.Logo, r.avatar.Cuadrado = f.Logo, true, f.Movil
	r.casilla.Marcada = f.Marcada
	if !f.Movil && f.T != nil {
		r.casilla.Etiqueta = f.T.T("list.selectConversation", i18n.Vars{"subject": f.Asunto})
	}
	r.pintarDeslizar(v)
	r.respondida.Tenir("text-subtle", v)
	r.clip.Tenir("text-subtle", v)
	tintaReloj := "text-subtle"
	switch {
	case f.Pospuesta:
		tintaReloj = "primary-text"
	case f.Conv.SinLeer:
		tintaReloj = "text"
	}
	r.reloj.Tenir(tintaReloj, v)
	r.respondida.Ver(f.Conv.Respondida)
	r.clip.Ver(f.Conv.ConAdjunto)
	r.reloj.Ver(f.conReloj())
	r.chincheta.Tenir("text-subtle", v)
	r.chincheta.Ver(f.Fijada)
	r.importante.Tenir("primary-text", v)
	r.importante.Ver(f.Conv.Importante)

	if f.Movil {
		r.pintarMovil(v)
	} else {
		r.pintarEscritorio(v)
	}
	otrosChips := r.pintarChips(v)
	if otrasMarcas := r.marcar(v); otrosChips || otrasMarcas {
		r.montar()
	}

	r.aro.Pintar(v)
	r.aro.Ver(f.aroVisible())
	// El truncado y la talla del avatar dependen del ancho y la fila se recicla con textos
	// distintos, así que se coloca antes de refrescar únicamente los hijos visibles.
	if tam := r.f.Size(); tam.Width > 0 {
		r.Layout(tam)
	}
	for _, o := range r.objetos {
		if o.Visible() {
			o.Refresh()
		}
	}
	canvas.Refresh(r.f)
}

// verTriaje enseña o esconde la caja del triaje entera.
func (r *filaRenderer) verTriaje(si bool) {
	verlo(r.sombraTriaje.Objeto(), si)
	r.cajaTriaje.Ver(si)
	verlo(r.tira, si)
}

// pintarTriaje decide si la caja del triaje se ve, qué botones lleva y con qué nombre. Con
// el dedo no sale (`pointer-coarse:hidden`): ahí están el gesto y la barra del lector.
func (r *filaRenderer) pintarTriaje(v tema.Variante) {
	f, a := r.f, r.f.Acciones
	hay := func(h func(Conversacion)) bool {
		return a != nil && h != nil && f.T != nil && (f.encima() || f.conFoco()) && !esTactil()
	}
	var ver [8]bool
	var rotulos [8]string
	if a != nil && f.T != nil {
		ver = [8]bool{
			hay(a.Destacar) && !f.Conv.Destacada, hay(a.Destacar) && f.Conv.Destacada,
			hay(a.Leido) && f.Conv.SinLeer, hay(a.Leido) && !f.Conv.SinLeer,
			hay(a.Archivar), hay(a.Papelera), hay(a.Spam), hay(a.NoSpam),
		}
		t := f.T
		rotulos = [8]string{
			t.T("action.star", nil), t.T("action.unstar", nil),
			t.T("action.markRead", nil), t.T("action.markUnread", nil),
			t.T("action.archive", nil), t.T("action.trash", nil),
			t.T("action.spam", nil), t.T("action.notSpam", nil),
		}
	}
	alguno := false
	for i, b := range r.triaje {
		b.Rotulo, b.Texto = rotulos[i], rotulos[i]
		b.Glifo.Tenir(b.token, v)
		verlo(b, ver[i])
		alguno = alguno || ver[i]
	}
	r.cajaTriaje.Pintar(tema.Color("surface-raised", v), tema.Color("border-subtle", v))
	r.verTriaje(alguno)
}

// pintarDeslizar pinta el color, el glifo y el rótulo de la franja que se descubre al
// deslizar la fila con el dedo (`accionDeslizar` + `TONO_DESLIZAR`).
func (r *filaRenderer) pintarDeslizar(v tema.Variante) {
	f := r.f
	r.glifoActivo = -1
	for _, g := range r.glifoDeslizar {
		g.Ver(false)
	}
	if f.desplazaX == 0 {
		r.fondoDeslizar.Hide()
		r.textoDeslizar.Hide()
		return
	}
	g := f.gesto(f.desplazaX > 0)
	if g == nil {
		r.fondoDeslizar.Hide()
		r.textoDeslizar.Hide()
		return
	}
	var fondoTok, tintaTok, clave string
	switch g.Accion {
	case "archive":
		fondoTok, tintaTok, clave, r.glifoActivo = "success-bg", "success-text", "action.archive", 0
	case "trash":
		fondoTok, tintaTok, clave, r.glifoActivo = "danger-bg", "danger-text", "action.trash", 1
	case "read":
		fondoTok, tintaTok = "info-bg", "info-text"
		if f.Conv.SinLeer {
			clave, r.glifoActivo = "action.markRead", 2
		} else {
			clave, r.glifoActivo = "action.markUnread", 3
		}
	default:
		r.fondoDeslizar.Hide()
		r.textoDeslizar.Hide()
		return
	}
	r.fondoDeslizar.FillColor = tema.Color(fondoTok, v)
	r.fondoDeslizar.Show()
	r.glifoDeslizar[r.glifoActivo].Tenir(tintaTok, v)
	r.glifoDeslizar[r.glifoActivo].Ver(true)
	r.textoDeslizar.Color = tema.Color(tintaTok, v)
	if f.T != nil {
		r.textoDeslizar.Text = f.T.T(clave, nil)
	} else {
		r.textoDeslizar.Text = ""
	}
	verlo(r.textoDeslizar, r.textoDeslizar.Text != "")
}

// pintarChips ajusta los chips (tope MaxChipsFila + píldora `+N`) a las etiquetas de la
// fila y dice si ha cambiado su número (entonces hay que volver a montar los objetos).
func (r *filaRenderer) pintarChips(v tema.Variante) bool {
	vis, extra := chipsVisibles(r.f.Chips)
	total := len(vis)
	if extra > 0 {
		total++
	}
	cambio := len(r.chips) != total
	radio := tema.Forma("radius-control")
	for len(r.chips) < total {
		r.chips = append(r.chips, chipFila{
			caja:   ui.NuevaCaja(tema.Color("bg-subtle", v), tema.Color("border", v), radio),
			punto:  canvas.NewCircle(color.NRGBA{}),
			nombre: ui.Texto("", escalonChip, ui.Medio, tema.Color("text-muted", v)),
		})
	}
	r.chips = r.chips[:total]
	sup, bor := tema.Color("surface", v), tema.Color("border", v)
	alfaFondo, alfaBorde := 0.11, 0.28
	if v == tema.Oscuro {
		alfaFondo, alfaBorde = 0.18, 0.34
	}
	for i := range vis {
		c := &r.chips[i]
		c.esExtra = false
		c.texto = vis[i].Nombre
		dot := ColorEtiqueta(vis[i].Color, v)
		c.caja.Pintar(tokens.Aplanar(dot, alfaFondo, sup), tokens.Aplanar(dot, alfaBorde, bor))
		c.punto.FillColor = dot
		c.punto.Show()
		c.nombre.Color = tema.Color("text", v)
	}
	if extra > 0 {
		c := &r.chips[len(vis)]
		c.esExtra = true
		c.texto = "+" + numero(extra)
		c.caja.Pintar(tema.Color("surface-sunken", v), tema.Color("border-subtle", v))
		c.punto.Hide()
		c.nombre.Color = tema.Color("text-subtle", v)
	}
	return cambio
}

// esTactil es `pointer-coarse:`: un dispositivo sin puntero fino, donde no hay hover.
func esTactil() bool {
	return ui.EsTactil()
}

// marcaVacio es la ilustración de un estado vacío y la variante con la que se pintó.
// La variante va dentro porque `iconos.Pintar` resuelve los tokens al construir: un
// spot hecho en claro se queda en claro aunque el tema cambie, así que cambiar de
// variante es cambiar de marca y obliga a rehacer el estado.
type marcaVacio struct {
	ilus iconos.Ilustracion
	hay  bool
	v    tema.Variante
}

// conIlustracion es la marca de un estado que lleva el spot `i`
// (`<Illustration name="…" />` en la web).
func conIlustracion(i iconos.Ilustracion) marcaVacio { return marcaVacio{ilus: i, hay: true} }

// ilustracionDeEstado es el spot de cada estado de fin: la web pinta `errorRetry` en el
// error y `emptyMail` en los vacíos (MessageList.tsx y MessageReader.tsx). «Sin
// conexión» es el mismo «no he podido preguntar» que el error y lleva su dibujo. «Sin
// permiso» no tiene equivalente en la web —allí es una página del shell— y no lleva
// ninguno: un sobre vacío diría «no hay correo», y lo que pasa es que no se puede ver.
func ilustracionDeEstado(e Estado) marcaVacio {
	switch e {
	case Error, SinConexion:
		return conIlustracion(iconos.ErrorReintentar)
	case Vacio, Listo, Cargando:
		return conIlustracion(iconos.VacioMail)
	case SinPermiso:
	}
	return marcaVacio{}
}

// ponerEstado deja el estado vacío pedido, devolviendo un `ui.Vacio` NUEVO cuando el
// contenido cambia y el mismo cuando no. `marca` es la ilustración con la que se pintó
// `viejo` (la guarda quien llama) y se actualiza con la de `quiere`.
//
// Se rehace y no se muta porque `ui.Vacio` arma sus `Objects()` en CreateRenderer:
// ponerle una acción a uno ya montado deja el botón fuera de su layout y Fyne lo
// pinta en la esquina superior izquierda del panel. Se vio en la captura del lector.
func ponerEstado(viejo *ui.Vacio, marca *marcaVacio, titulo, desc string, accion fyne.CanvasObject, quiere marcaVacio, segunda ...fyne.CanvasObject) *ui.Vacio {
	var otra fyne.CanvasObject
	if len(segunda) > 0 {
		otra = segunda[0]
	}
	if quiere.hay {
		quiere.v = tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	}
	if viejo != nil && viejo.Titulo == titulo && viejo.Descripcion == desc && *marca == quiere &&
		(viejo.Accion == nil) == (accion == nil) && textoDeAccion(viejo.Accion) == textoDeAccion(accion) &&
		textoDeAccion(viejo.AccionSecundaria) == textoDeAccion(otra) {
		return viejo
	}
	v := ui.NuevoVacio(titulo, desc)
	v.Accion, v.AccionSecundaria = accion, otra
	if quiere.hay {
		v.Ilustracion = iconos.Pintar(quiere.ilus, quiere.v).A(ui.LadoSpotVacio).Objeto()
	}
	*marca = quiere
	return v
}

// textoDeAccion es el rótulo del botón de un estado vacío: el mismo título puede
// cambiar de acción (el vacío de un filtro pasa de «Ver todas» a «Cargar más»).
func textoDeAccion(o fyne.CanvasObject) string {
	if b, ok := o.(*ui.Boton); ok {
		return b.Texto
	}
	return ""
}

// centrarVacio coloca el estado vacío CENTRADO en la caja, que es el `h-full` con
// `justify-center` de la web. `ui.Vacio` se dispone desde arriba —es su mínimo—, así
// que el centrado lo pone quien lo coloca, igual que en la web lo pone el contenedor.
//
// Si con la ilustración no cabe, va sin ella: en un móvil apaisado (390 de alto) el
// spot empujaba «Redactar» fuera de la pantalla, y el botón es lo que hace
// falta; el dibujo solo acompaña. La web aquí recorta, que es peor.
func centrarVacio(v *ui.Vacio, pos fyne.Position, tam fyne.Size) {
	if il := v.Ilustracion; il != nil {
		il.Show()
		if v.MedidaVacio(tam.Width) > tam.Height {
			il.Hide()
		}
	}
	alto := min(v.MedidaVacio(tam.Width), tam.Height)
	v.Move(fyne.NewPos(pos.X, pos.Y+(tam.Height-alto)/2))
	v.Resize(fyne.NewSize(tam.Width, alto))
}

// cambiar sustituye un objeto por otro dentro de la lista del renderer.
func cambiar(objetos []fyne.CanvasObject, viejo, nuevo fyne.CanvasObject) {
	for i, o := range objetos {
		if o == viejo {
			objetos[i] = nuevo
			return
		}
	}
}

func verlo(o fyne.CanvasObject, si bool) {
	if si {
		o.Show()
		return
	}
	o.Hide()
}

// numero escribe un entero pequeño sin pasar por el formateador de idioma: es el
// contador de mensajes de un hilo, que nunca llega al separador de millares.
func numero(n int) string {
	if n <= 0 {
		return ""
	}
	var d [8]byte
	i := len(d)
	for n > 0 && i > 0 {
		i--
		d[i] = byte('0' + n%10)
		n /= 10
	}
	return string(d[i:])
}
