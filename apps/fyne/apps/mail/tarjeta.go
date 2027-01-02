// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"fmt"
	"image/color"
	"regexp"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Una tarjeta de mensaje del hilo: `ThreadMessage` de `MessageReader.tsx`.
//
// # Las medidas, de la hoja
//
//	tarjeta    `Card raised={false}`: neutra en claro, borde de 1 y `rounded-lg`
//	cabecera   un botón `flex items-start gap-3 px-4 sm:px-5` con `hover:bg-bg-subtle`,
//	           `pt-4` desplegada y `py-3` plegada: avatar de 40 · la columna de texto · el
//	           galón de 18 con su `mt-1`
//	línea 1    el remitente en `text-[15px] font-medium` (`font-bold` sin leer), el clip de
//	           14 si va plegada y trae adjunto, y la fecha en `text-xs sm:text-sm`,
//	           alineados por la línea base (`items-baseline gap-2.5`)
//	línea 2+   desplegada, la dirección (`mt-0.5 text-xs`) y, fuera del botón, «Para: …» y
//	           las demás (`text-xs leading-5`); plegada, el extracto (`text-sm`). Todas en
//	           `text-text-subtle truncate`
//	cuerpo     `px-4 pt-3.5 pb-5 sm:px-5`, en `text-base leading-relaxed` (12,25 / 19,90625) y
//	           `whitespace-pre-wrap`: los saltos del correo se respetan
//
// # El cuerpo va en TEXTO, y se dice
//
// La web pinta el HTML del correo en un iframe aislado. Aquí no hay motor de HTML —es
// un límite del toolkit, no una decisión de diseño— y se enseña la parte de texto del
// mensaje, o el HTML pasado a texto si no la trae (`apps/nucleo/htmltext`). Pintar a
// medias el marcado de un remitente desconocido sería enseñar algo que no es el
// mensaje. Cuando el correo traía formato, la tarjeta lo AVISA con
// `reader.plainTextOnly`, en la misma caja con la que la web avisa del contenido
// remoto bloqueado: quien lee tiene que saber que no está viendo la maqueta original.
//
// Debajo del cuerpo van los adjuntos y el pie de acciones: ver `adjuntos.go`.
const (
	// LineaCuerpo es `leading-relaxed` (1,625) sobre `text-base`.
	LineaCuerpo = 1.625 * 0.875 * tema.Rem
	// RellenoCuerpoArriba y RellenoCuerpoAbajo son el `pt-3.5` y el `pb-5` del cuerpo.
	RellenoCuerpoArriba float32 = 3.5 * 0.25 * tema.Rem
	RellenoCuerpoAbajo  float32 = 5 * 0.25 * tema.Rem
	// maxCuerpo es lo que se reparte en líneas de un cuerpo.
	//
	// ponytail: 64 KiB. Repartir mide palabra a palabra, y un boletín pasado a texto
	// puede traer los 2 MiB que admite `eml`; cortar aquí deja el correo legible sin
	// congelar la ventana. Si alguien necesita leer más, un reparto perezoso por
	// pantallas en vez de todo de golpe.
	maxCuerpo = 64 << 10
)

// El aviso de «sin formato»: la caja de `reader.remoteContentBlocked` de la web
// (`mb-3 flex items-center gap-3 rounded-md border px-3 py-2`, icono de 16).
var (
	margenAvisoX = tema.Espacio(3)
	margenAvisoY = tema.Espacio(2)
	huecoAviso   = tema.Espacio(3)
	bajoAviso    = tema.Espacio(3)
)

// Las letras y los huecos de la cabecera de la tarjeta.
var (
	// letraNombre es `text-[15px]` con la interlínea del cuerpo, 1,5.
	letraNombre = tema.Escalon{Tam: 15, Linea: 22.5}
	// letraDestinatarios es `text-xs leading-5`.
	letraDestinatarios = tema.Escalon{Tam: tema.TextoXS.Tam, Linea: tema.Espacio(5)}
	// bajoNombre es el `mt-0.5` de la dirección, huecoNombre el `gap-2.5` de la línea del
	// nombre y rellenoPlegada el `py-3` de la que está plegada.
	bajoNombre     = tema.Espacio(0.5)
	huecoNombre    = tema.Espacio(2.5)
	rellenoPlegada = tema.Espacio(3)
)

// tallaClip es el `size={14}` del clip de una plegada con adjuntos.
const tallaClip float32 = 14

// TarjetaMensaje es un mensaje dentro del hilo.
type TarjetaMensaje struct {
	widget.BaseWidget

	L         *Lector
	Mensaje   Mensaje
	Expandida bool
	// EsUltimo es `isLatest` de `ThreadMessage` (`msg.id === latest.id && !readOnly`):
	// oculta los botones de Responder y Reenviar del pie porque ya viven en la respuesta
	// rápida / muelle inferior de pulgar.
	EsUltimo bool

	ancho    float32 // lo pone el hilo al colocarla: el alto depende de él
	enfocada bool    // el foco del teclado está en su cabecera
	encima   bool
	// citaAbierta es el `aria-expanded` del botón de la cita: plegada al montar la
	// tarjeta, como en la web.
	citaAbierta bool
	// plano es el `aria-pressed` de «Ver como texto sin formato»: el cuerpo HTML se
	// cambia por la parte de texto del propio correo. Es de la tarjeta, como en la web
	// (`useState` con `key={emailId}`): otro hilo empieza otra vez con formato.
	plano bool
	// zonas son las dianas de los enlaces del cuerpo, que pone Layout; sobreEnlace, que
	// el puntero está en una (la mano del cursor). Ver `enlaces.go`.
	zonas       []zonaEnlace
	sobreEnlace bool
	// fmtc es el cuerpo con formato montado (formato_lector.go); nil, en texto.
	fmtc *formatoTarjeta
	// anchoMedido es el último ancho al que se midió el cuerpo: contesta a las `@media`.
	anchoMedido float32
	// avisos son los bloques de encima del cuerpo (lector_acciones.go); nil, ninguno.
	avisos *avisosTarjeta
	// todas es el `aria-expanded` de «Ver todas las direcciones» (destinatarios.go).
	todas bool
	// verificacion es el `aria-expanded` del detalle de «Verificado» (autenticacion.go).
	verificacion bool
	// fallo es la franja de «No se ha podido cargar el mensaje entero» (cuerpo_fallido.go).
	fallo      *fyne.Container
	falloClave string
	// elector deja elegir el cuerpo en texto y capaElector es lo que se coloca; elegidos son
	// sus líneas (elegir_texto.go). Con formato, el elector es el de la prosa.
	elector     *ui.Elector
	capaElector fyne.CanvasObject
	elegidos    textoDeTarjeta
}

var (
	_ fyne.Widget        = (*TarjetaMensaje)(nil)
	_ fyne.Tappable      = (*TarjetaMensaje)(nil)
	_ desktop.Hoverable  = (*TarjetaMensaje)(nil)
	_ desktop.Cursorable = (*TarjetaMensaje)(nil)
)

func nuevaTarjetaMensaje(l *Lector, m Mensaje, expandida bool) *TarjetaMensaje {
	t := &TarjetaMensaje{L: l, Mensaje: m, Expandida: expandida}
	t.ExtendBaseWidget(t)
	return t
}

// Tapped pliega y despliega, que es lo que hace el `<button aria-expanded>` de la
// web. Solo la CABECERA es el botón: en el cuerpo, pulsar abre el enlace que haya
// debajo y nada más.
func (t *TarjetaMensaje) Tapped(e *fyne.PointEvent) {
	if e != nil && !t.enBoton(e.Position) {
		if d := t.enlaceEn(e.Position); d != "" && t.L.AlAbrirEnlace != nil {
			t.L.AlAbrirEnlace(d)
		}
		return
	}
	t.Expandida = !t.Expandida
	if t.L.r != nil {
		t.L.r.tocado = true // desde aquí, el hilo ya no se coloca solo
	}
	if t.Expandida && t.L.AlDesplegar != nil {
		t.L.AlDesplegar(t.Mensaje.ID)
	}
	t.Refresh()
	if p := t.L; p != nil {
		p.Refresh() // el alto cambia: el hilo se recoloca
	}
}

// enBoton dice si un punto cae en el `<button>` de la cabecera: los destinatarios, que se
// despliegan aparte, ya no son suyos.
func (t *TarjetaMensaje) enBoton(p fyne.Position) bool {
	return p.Y <= tema.Borde+t.altoBotonTarjeta()
}

// MouseIn es `hover:bg-bg-subtle`, solo sobre la cabecera.
func (t *TarjetaMensaje) MouseIn(e *desktop.MouseEvent) { t.MouseMoved(e) }

// MouseMoved enciende el velo mientras el puntero está en la cabecera, y pone la mano
// sobre un enlace del cuerpo.
func (t *TarjetaMensaje) MouseMoved(e *desktop.MouseEvent) {
	destino := t.enlaceEn(e.Position)
	t.sobreEnlace = destino != ""
	t.L.verDestino(destino)
	dentro := t.enBoton(e.Position)
	if dentro != t.encima {
		t.encima = dentro
		t.Refresh()
	}
}

// MouseOut apaga el velo.
func (t *TarjetaMensaje) MouseOut() {
	t.sobreEnlace = false
	t.L.verDestino("")
	if t.encima {
		t.encima = false
		t.Refresh()
	}
}

// FocusGained enciende el aro de la cabecera y la trae a la vista.
func (t *TarjetaMensaje) FocusGained() {
	t.enfocada = true
	t.Refresh()
	if t.L.r != nil {
		t.L.r.traer(t, 0, t.altoBotonTarjeta())
	}
}

// FocusLost lo apaga.
func (t *TarjetaMensaje) FocusLost() {
	t.enfocada = false
	t.Refresh()
}

// TypedRune despliega o pliega con Espacio; las demás son atajos del lector, que en la web
// siguen valiendo con el foco en un botón.
func (t *TarjetaMensaje) TypedRune(r rune) {
	if r == ' ' {
		t.Tapped(nil)
		return
	}
	ui.SubirRuna(fyne.CurrentApp().Driver().CanvasForObject(t), r)
}

// TypedKey es Intro; lo demás sube a la ventana.
func (t *TarjetaMensaje) TypedKey(e *fyne.KeyEvent) {
	if ui.SubirEscape(t, e) {
		return
	}
	if e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter {
		t.Tapped(nil)
		return
	}
	ui.SubirTecla(fyne.CurrentApp().Driver().CanvasForObject(t), e)
}

// AccessibilityLabel es el remitente y la fecha, que es lo que lee la cabecera.
func (t *TarjetaMensaje) AccessibilityLabel() string {
	nombre := NombreVisible(t.L.T, t.Mensaje.De) + " — " + FechaLarga(t.L.Locale, t.Mensaje.Recibido)
	if t.conInsignia() {
		nombre += " — " + t.L.T.T("reader.senderVerified", nil)
	}
	return nombre
}

// AccessibilityRole: la cabecera de la tarjeta es un botón que despliega.
func (t *TarjetaMensaje) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}

// talla es `Avatar size="md"` (40 px) tanto plegada como desplegada (`MessageReader.tsx`).
func (t *TarjetaMensaje) talla() ui.TallaAvatar { return ui.AvatarMD }

// plana es `max-sm:rounded-none max-sm:border-x-0`: en móvil (< 640 px) la tarjeta va
// de borde a borde, sin radio ni bordes laterales y con `px-4`.
func (t *TarjetaMensaje) plana() bool {
	return ventana(t, t.ancho) < ui.CorteSM
}

func (t *TarjetaMensaje) margenX() float32 {
	if t.plana() {
		return tema.Espacio(4) // px-4 en móvil (<640)
	}
	return MargenTarjeta // px-5 en sm+
}

func (t *TarjetaMensaje) bordeX() float32 {
	if t.plana() {
		return 0 // border-x-0 en móvil (<640)
	}
	return tema.Borde
}

// escala es el tamaño elegido para el cuerpo, como factor.
func (t *TarjetaMensaje) escala() float32 {
	if t.L == nil || t.L.Tamano <= 0 {
		return 1
	}
	return float32(t.L.Tamano) / tamanoTextoNormal
}

// letra es la del cuerpo en texto: la de siempre al tamaño elegido.
func (t *TarjetaMensaje) letra() tema.Escalon {
	k := t.escala()
	return tema.Escalon{Tam: tema.TextoBase.Tam * k, Linea: LineaCuerpo * k}
}

// lineasCabecera son las líneas de `text-sm` bajo el remitente: el extracto plegada, y
// desplegada la dirección y una línea por cada lista de destinatarios que no esté
// vacía —«Para», «CC» y, en lo propio que la traiga, «CCO»—. Sin el CC no se sabía a
// quién iba a llegar «Responder a todos»; una lista vacía no deja hueco.
func (t *TarjetaMensaje) lineasCabecera() []string {
	m, tr := t.Mensaje, t.L.T
	if !t.Expandida {
		if m.Extracto != "" {
			return []string{m.Extracto}
		}
		return []string{tr.T("list.noPreview", nil)}
	}
	var correo string
	if len(m.De) > 0 {
		correo = m.De[0].Correo
	}
	out := []string{correo}
	for _, d := range []struct {
		clave string
		lista []Direccion
	}{{"reader.to", m.Para}, {"reader.cc", m.CC}, {"reader.bcc", m.CCO}} {
		if len(d.lista) > 0 {
			out = append(out, tr.T(d.clave, i18n.Vars{"addresses": UnirDirecciones(d.lista)}))
		}
	}
	return out
}

// rellenoCabecera es el `pt-4` de la desplegada o el `py-3` de la plegada.
func (t *TarjetaMensaje) rellenoCabecera() float32 {
	if t.Expandida {
		return RellenoTarjeta
	}
	return rellenoPlegada
}

// altoBotonTarjeta es el `<button aria-expanded>` que pliega y despliega.
func (t *TarjetaMensaje) altoBotonTarjeta() float32 {
	avatar := ui.MedidaAvatar(t.talla()).Height
	if t.Expandida {
		return RellenoTarjeta + max(letraNombre.Linea+bajoNombre+tema.TextoXS.Linea, avatar)
	}
	return 2*rellenoPlegada + max(letraNombre.Linea+tema.TextoSM.Linea, avatar)
}

// altoCabecera es el botón y, desplegada, los destinatarios de debajo.
func (t *TarjetaMensaje) altoCabecera() float32 {
	alto := t.altoBotonTarjeta()
	if t.Expandida {
		alto += float32(len(t.lineasCabecera())-1) * letraDestinatarios.Linea
	}
	return alto
}

// anchoUtilCuerpo es lo que le queda al texto del cuerpo dentro del `px-4 sm:px-5` y los bordes.
func (t *TarjetaMensaje) anchoUtilCuerpo(ancho float32) float32 {
	return max(ancho-2*t.bordeX()-2*t.margenX(), tema.Rem)
}

// cuerpo decide qué enseña el cuerpo desplegado, en el orden de `MessageBodyView`:
// el cuerpo leído, el extracto mientras llega (o si falló), y si no hay nada, el aviso.
//
// Del cuerpo leído se aparta la cita (`separarCita`), que espera tras su botón: en un
// hilo cada respuesta repetía todas las anteriores, y aquí, donde hasta el HTML se lee
// como texto, era leer el hilo entero una vez por mensaje. El extracto no se pliega:
// son unos cientos de caracteres y la cita casi nunca cabe en ellos.
func (t *TarjetaMensaje) cuerpo() (texto, cita string, cargando, conFormato, vacio bool) {
	c, ya := t.L.cuerpoDe(t.Mensaje.ID)
	switch {
	case ya && c.Texto != "":
		nuevo, cita := separarCita(c.Texto)
		if cita != "" {
			cita = recortar(cita)
		}
		return recortar(nuevo), cita, false, c.ConFormato, false
	case t.Mensaje.Extracto != "":
		return t.Mensaje.Extracto, "", !ya, false, false
	case !ya:
		return t.L.T.T("reader.loadingBody", nil), "", true, false, true
	}
	return t.L.T.T("reader.noTextContent", nil), "", false, false, true
}

func recortar(s string) string {
	if len(s) <= maxCuerpo {
		return s
	}
	return strings.ToValidUTF8(s[:maxCuerpo], "") + "…"
}

func (t *TarjetaMensaje) anchoProsa(util float32) float32 { return min(util, 540*t.escala()) }

// separadorFirma es el `-- ` que abre la firma (RFC 3676), con la misma expresión que la web.
var separadorFirma = regexp.MustCompile(`\r?\n-- \r?\n`)

// partirFirma separa la firma del cuerpo en texto, como TextoConCita.tsx: va en su párrafo.
func (t *TarjetaMensaje) partirFirma(texto string) (cuerpo, firma string) {
	m := separadorFirma.FindStringIndex(texto)
	if m == nil || t.conFormato() != nil {
		return texto, ""
	}
	return texto[:m[0]], texto[m[0]+1:]
}

// letraFirma es su `text-[13px] leading-relaxed`, y aireFirma el `mt-3`.
func (t *TarjetaMensaje) letraFirma() tema.Escalon {
	k := t.escala()
	return tema.Escalon{Tam: 13 * k, Linea: 13 * 1.625 * k}
}

var aireFirma = tema.Espacio(3)

// repartirFirma son las líneas de la firma.
func (t *TarjetaMensaje) repartirFirma(firma string, ancho float32) []string {
	if firma == "" {
		return nil
	}
	return repartirPre(firma, t.letraFirma(), ui.Normal, t.anchoProsa(t.anchoUtilCuerpo(ancho)))
}

// medidaCuerpo es lo que ocupan el conmutador de «sin formato», el aviso de formato,
// las líneas del cuerpo y, si hay cita, su botón (`mt-2`) y —desplegada— sus líneas
// (otro `mt-2`).
func (t *TarjetaMensaje) medidaCuerpo(ancho float32) (aviso, lineas, citadas []string, conCita bool, alto float32) {
	t.anchoMedido = ancho
	util := t.anchoUtilCuerpo(ancho)
	conmuta := t.conmutaPlano()
	if conmuta {
		alto += altoBotonCita() + bajoConmutador
	}
	alto += t.losAvisos().alto(util)
	if f := t.conFormato(); f != nil {
		var a float32
		aviso, a = t.medidaFormato(f, util)
		alto += a
		if f.prosa == nil {
			texto, _, _, _, _ := t.cuerpo()
			lineas = repartirPre(texto, t.letra(), ui.Normal, util)
		}
		return aviso, lineas, nil, false, alto + t.altoFallo(util)
	}
	texto, cita, cargando, conFormato, _ := t.cuerpo()
	// Sin formato porque se ha pedido, no hay nada que avisar: el conmutador ya dice
	// «Ver con formato».
	if conFormato && !conmuta {
		aviso = ui.Repartir(t.L.T.T("reader.plainTextOnly", nil), tema.TextoSM, ui.Normal,
			util-2*tema.Borde-2*margenAvisoX-TallaGlifoLector-huecoAviso)
		alto += altoAviso(len(aviso)) + bajoAviso
	}
	// Medida editorial (~68 ch): en escritorio el texto plano no se desparrama a 1400 px.
	letra := t.letra()
	anchoProsa := t.anchoProsa(util)
	texto, firma := t.partirFirma(texto)
	lineas = repartirPre(texto, letra, ui.Normal, anchoProsa)
	alto += float32(len(lineas)) * letra.Linea
	if n := len(t.repartirFirma(firma, ancho)); n > 0 {
		alto += aireFirma + float32(n)*t.letraFirma().Linea
	}
	if cita != "" {
		conCita = true
		alto += aireCita + altoBotonCita()
		if t.citaAbierta {
			citadas = repartirPre(cita, letra, ui.Normal, max(anchoProsa-sangriaCita, tema.Rem))
			alto += aireCita + float32(len(citadas))*letra.Linea
		}
	}
	alto += t.altoFallo(util) + altoFotos(t.fotos(), util)
	if cargando && t.Mensaje.Extracto != "" {
		alto += tema.Espacio(3) + esqueletoCuerpo // el `mt-3` y la barra de 0,9rem
	}
	return aviso, lineas, citadas, conCita, alto
}

// aireCita es el `mt-2` del botón de la cita y el de la cita desplegada.
var aireCita = tema.Espacio(2)

// bajoConmutador es el `mb-2` de la fila de «Ver como texto sin formato».
var bajoConmutador = tema.Espacio(2)

// conmutaPlano dice si la tarjeta ofrece «Ver como texto sin formato»: con el lector
// con formato, un cuerpo HTML y la parte de texto que trae el propio correo. Sin esa
// parte no se ofrece —el HTML pasado a texto no es lo que el correo dice en texto—,
// que es la regla de `CuerpoConFormato` en la web.
func (t *TarjetaMensaje) conmutaPlano() bool {
	l := t.L
	if !t.Expandida || l == nil || l.Imagen == nil {
		return false
	}
	c, ya := l.cuerpoDe(t.Mensaje.ID)
	return ya && c.HTML != "" && c.TextoPropio && strings.TrimSpace(c.Texto) != ""
}

// alternarPlano es el conmutador: cambia la maqueta por el texto o al revés, y el hilo
// se recoloca porque la tarjeta cambia de alto.
func (t *TarjetaMensaje) alternarPlano() {
	t.plano = !t.plano
	t.Refresh()
	if p := t.L; p != nil {
		p.Refresh()
	}
}

// altoBotonCita es el `Button size="sm"` de «Mostrar texto citado».
func altoBotonCita() float32 { return ui.MedidaBoton("", ui.TallaSM, 1).Height }

// alternarCita es el botón de la cita: la despliega o la pliega, y el hilo se recoloca
// porque la tarjeta cambia de alto.
func (t *TarjetaMensaje) alternarCita() {
	t.citaAbierta = !t.citaAbierta
	t.Refresh()
	if p := t.L; p != nil {
		p.Refresh()
	}
}

// esqueletoCuerpo es el `height="0.9rem"` de la barra que dice «aún carga».
const esqueletoCuerpo = 0.9 * tema.Rem

func altoAviso(lineas int) float32 {
	return 2*tema.Borde + 2*margenAvisoY + max(TallaGlifoLector, float32(max(lineas, 1))*tema.TextoSM.Linea)
}

// MedidaTarjeta es el alto de la tarjeta a un ancho dado. Es la única cuenta: el
// `MinSize()` la llama y el guardián compara contra ella. Hoja.
func MedidaTarjeta(t *TarjetaMensaje, ancho float32) float32 {
	alto := 2*tema.Borde + t.altoCabecera()
	if t.Expandida {
		_, _, _, _, c := t.medidaCuerpo(ancho)
		alto += RellenoCuerpoArriba + c + t.altoAdjuntos(ancho) + t.altoPie(ancho) + RellenoCuerpoAbajo
	}
	return alto
}

// adjuntos son los que se enseñan y si hay bloque: no lo hay sin adjuntos, ni cuando
// todo lo adjunto son firmas de sobre —«este mensaje trae adjuntos» sería mentira—.
// Mientras el .eml no ha llegado, el bloque dice que los hay, sin lista.
func (t *TarjetaMensaje) adjuntos() (vis []AdjuntoVisible, bloque bool) {
	if !t.Mensaje.ConAdjunto {
		return nil, false
	}
	c, _ := t.L.cuerpoDe(t.Mensaje.ID)
	if t.L != nil && t.L.Imagen != nil && c.HTML != "" && (!t.plano || !t.conmutaPlano()) {
		vis = VisiblesEnHTML(c.Adjuntos, c.tal())
	} else {
		vis = Visibles(c.Adjuntos)
	}
	return vis, len(c.Adjuntos) == 0 || len(vis) > 0
}

// altoAdjuntos es el bloque entero: `mt-6 border-t pt-4`, el rótulo con su `mb-2.5` y la
// cuadrícula, o la caja de «trae adjuntos».
func (t *TarjetaMensaje) altoAdjuntos(ancho float32) float32 {
	vis, bloque := t.adjuntos()
	if !bloque {
		return 0
	}
	alto := aireAdjuntos + tema.Borde + rellenoAdjuntos + t.altoRotuloAdjuntos(vis) + bajoRotuloAdj
	if len(vis) == 0 {
		return alto + ui.SueloTactil(altoInfoAdjuntos)
	}
	_, _, altos := t.cuadriculaAdjuntos(vis, t.anchoUtilCuerpo(ancho))
	for _, a := range altos {
		alto += a + huecoAdjuntos
	}
	return alto - huecoAdjuntos
}

// cuadriculaAdjuntos son las columnas (`sm:grid-cols-2`), lo que mide cada una y el alto de cada
// fila, que es el del más alto de los suyos: uno cuyas acciones no caben junto al nombre las
// baja de renglón.
func (t *TarjetaMensaje) cuadriculaAdjuntos(vis []AdjuntoVisible, util float32) (columnas int, celda float32, altos []float32) {
	columnas = 2
	if t.plana() {
		columnas = 1
	}
	celda = (util - float32(columnas-1)*huecoAdjuntos) / float32(columnas)
	altos = make([]float32, (len(vis)+columnas-1)/columnas)
	for i, a := range vis {
		acciones := t.medidaAccionesAdjunto(a)
		alto := max(altoEnlaceAdjunto(), acciones.Height)
		if _, baja := repartoAdjunto(acciones.Width, dentroDeAdjunto(celda)); baja {
			alto = altoEnlaceAdjunto() + huecoAdjuntos + acciones.Height
		}
		altos[i/columnas] = max(altos[i/columnas], alto+2*(tema.Borde+rellenoAdjunto))
	}
	return columnas, celda, altos
}

// dentroDeAdjunto es lo que queda dentro de una celda.
func dentroDeAdjunto(celda float32) float32 {
	return max(celda-2*(tema.Borde+rellenoAdjunto), 0)
}

// bajaTodo dice si se ofrece «Descargar todo»: con uno solo, su enlace ya lo hace.
func (t *TarjetaMensaje) bajaTodo(vis []AdjuntoVisible) bool {
	return len(vis) > 1 && t.L.AlDescargarTodo != nil
}

// altoRotuloAdjuntos es la línea del rótulo, que con «Descargar todo» a su derecha mide lo
// que el botón.
func (t *TarjetaMensaje) altoRotuloAdjuntos(vis []AdjuntoVisible) float32 {
	if t.bajaTodo(vis) {
		return max(tema.TextoXS.Linea, ui.MedidaBoton("", ui.TallaSM, 1).Height)
	}
	return tema.TextoXS.Linea
}

// seVe dice si ese adjunto lleva «Ver».
func (t *TarjetaMensaje) seVe(a AdjuntoVisible) bool {
	return t.L.AlVerAdjunto != nil && adjuntoSeVe(nombreAdjunto(a.Adjunto), a.Tipo)
}

// medidaAccionesAdjunto es lo que ocupan juntos «Ver» y «Guardar en Drive»; cero, ninguno.
func (t *TarjetaMensaje) medidaAccionesAdjunto(a AdjuntoVisible) fyne.Size {
	var m fyne.Size
	poner := func(b fyne.Size) {
		if m.Width > 0 {
			m.Width += entreAcciones
		}
		m = fyne.NewSize(m.Width+b.Width, max(m.Height, b.Height))
	}
	if t.seVe(a) {
		poner(ui.MedidaBoton(t.L.T.T("reader.preview", nil), ui.TallaXS, 0))
	}
	if t.L.AlGuardarEnDrive != nil {
		poner(ui.MedidaBoton(t.L.T.T("reader.saveToDrive", nil), ui.TallaXS, 0))
	}
	return m
}

// anchosPie son las acciones del pie: Responder y Reenviar (salvo en `EsUltimo`), el
// enlace del original cuando existe y el «⋯» de lo demás.
func (t *TarjetaMensaje) anchosPie() []float32 {
	tr := t.L.T
	boton := func(clave string) float32 {
		return ui.MedidaBotonCon(tr.T(clave, nil), ui.TallaSM, 0, 1, false, TallaGlifoLector).Width
	}
	var out []float32
	if !t.EsUltimo {
		out = append(out, boton("reader.reply"), boton("reader.forward"))
	}
	if t.L.AlOriginal != nil {
		out = append(out, MedidaEnlaceOriginal(tr.T("reader.downloadOriginal", nil)).Width)
	}
	if t.conMenu() {
		out = append(out, ui.MedidaBotonCon("", ui.TallaSM, 0, 1, true, TallaGlifoLector).Width)
	}
	return out
}

// altoPie es el `mt-4 border-t pt-3` y las líneas en que parte el pie (`flex-wrap gap-2`): en un
// teléfono no caben todas las acciones en una línea; sin acciones ocupa 0.
func (t *TarjetaMensaje) altoPie(ancho float32) float32 {
	anchos := t.anchosPie()
	if len(anchos) == 0 {
		return 0
	}
	n := float32(lineasFlujo(anchos, huecoAcciones, t.anchoUtilCuerpo(ancho)))
	lado := ui.MedidaBoton("", ui.TallaSM, 1).Height
	return aireAcciones + tema.Borde + rellenoAcciones + n*lado + (n-1)*huecoAcciones
}

// sangriaCita y barraCitaAncho son el `border-l-2 pl-3.5` de la cita desplegada.
const (
	barraCitaAncho float32 = 2
	sangriaCita    float32 = 14
)

// CreateRenderer compone la tarjeta. Termina en Refresh (regla 7 de `ui.go`).
func (t *TarjetaMensaje) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	relleno, borde := coloresTarjetaMensaje(v, t.Expandida)
	r := &tarjetaRenderer{
		t:           t,
		caja:        ui.NuevaCaja(relleno, borde, tema.RadioLG),
		fondoPlano:  canvas.NewRectangle(relleno),
		bordeArriba: canvas.NewRectangle(borde),
		bordeAbajo:  canvas.NewRectangle(borde),
		velo:        canvas.NewRectangle(color.NRGBA{}),
		barraCita:   canvas.NewRectangle(tema.Color("border", v)),
		avatar:      ui.NuevoAvatar(""),
		aro:         ui.NuevoAroCon("focus-ring", tema.RadioMD, ui.SinHueco, v).Abierto(),
		nombre:      ui.Texto("", letraNombre, ui.Medio, tema.Color("text", v)),
		clip:        Glifo(ClipD, tallaClip, "text-subtle", v),
		fecha:       ui.Texto("", tema.TextoSM, ui.Normal, tema.Color("text-subtle", v)),
		galon:       iconos.Trazo(iconos.ChevronAbajo, TallaGalon, "text-subtle", v),
		avisoCaja:   ui.NuevaCaja(tema.Color("surface-sunken", v), tema.Color("border", v), tema.RadioMD),
		avisoIcon:   iconos.Trazo(iconos.Informacion, TallaGlifoLector, "text-subtle", v),
		carga:       ui.NuevoEsqueleto(0, 0),
		fileteAdj:   canvas.NewRectangle(tema.Color("border-subtle", v)),
		filetePie:   canvas.NewRectangle(tema.Color("border-subtle", v)),
		escudo:      iconos.Trazo(iconos.Escudo, tallaInsignia, "success-text", v),
		verificado:  ui.Texto("", tema.TextoXS, ui.Medio, tema.Color("success-text", v)),
	}
	arriba := func() float32 { return 0 }
	r.enlaces, r.enlacesCita = t.enlacesConTeclado(arriba), t.enlacesConTeclado(arriba)
	r.botonCita = ui.NuevoBoton("", t.alternarCita).Con(ui.Fantasma, ui.TallaSM)
	r.botonPlano = ui.NuevoBoton("", t.alternarPlano).Con(ui.Fantasma, ui.TallaSM)
	r.flecha = ui.NuevoBotonIcono(iconos.ChevronAbajo, "", t.alternarDirecciones)
	r.flecha.Lado, r.flecha.Trazo, r.flecha.TrazoEncima = ladoFlecha(), "text-subtle", "text"
	r.flecha.TamIcono = 14
	r.flecha.Hide()
	r.pieUltimo, r.pieOriginal, r.pieMenu = t.EsUltimo, t.L.AlOriginal != nil, t.conMenu()
	r.pie = t.pie()
	r.Refresh()
	return r
}

// pie es la fila de acciones de UN mensaje: responder y reenviar a ESE (salvo en el
// último mensaje editable, `EsUltimo`, que ya tiene respuesta rápida y muelle de pulgar)
// y bajar el original tal como llegó.
func (t *TarjetaMensaje) pie() *fyne.Container {
	tr := t.L.T
	accion := func(clave, d string, modo Respuesta) *ui.Boton {
		return botonCabecera(tr.T(clave, nil), d, ui.Fantasma, "", false, false, iconos.Ninguno, func() {
			if t.L.AlResponder != nil {
				t.L.AlResponder(t.Mensaje, modo)
			}
		})
	}
	var objs []fyne.CanvasObject
	if !t.EsUltimo {
		objs = append(objs, accion("reader.reply", ResponderD, Responder), accion("reader.forward", ReenviarD, Reenviar))
	}
	// El original es el .eml de Sytue: uno de una cuenta externa no lo tiene aquí.
	if t.L.AlOriginal != nil {
		objs = append(objs, nuevoEnlaceOriginal(tr.T("reader.downloadOriginal", nil), tr.T("reader.downloadOriginalHint", nil), func() {
			t.L.AlOriginal(t.Mensaje)
		}))
	}
	if t.conMenu() {
		objs = append(objs, t.botonMenu())
	}
	return container.New(ui.Flujo{Hueco: huecoAcciones}, objs...)
}

type tarjetaRenderer struct {
	t                       *TarjetaMensaje
	caja                    *ui.Caja
	fondoPlano              *canvas.Rectangle
	bordeArriba, bordeAbajo *canvas.Rectangle
	velo                    *canvas.Rectangle
	barraCita               *canvas.Rectangle
	enlaces, enlacesCita    *ui.EnlacesDeTexto // los del cuerpo en texto y los de su cita
	avatar                  *ui.Avatar
	nombre, fecha           *canvas.Text
	clip                    *iconos.Dibujo // el de una plegada con adjuntos
	sub                     []*canvas.Text // las líneas de `text-sm` bajo el remitente
	galon                   *iconos.Dibujo
	avisoCaja               *ui.Caja
	avisoIcon               *iconos.Dibujo
	aviso                   []*canvas.Text
	// parrafo y citadas son los tramos de las líneas del cuerpo y de la cita desplegada
	// (`text-muted`): una línea es un texto, o varios si lleva enlaces. Dónde cae cada
	// uno lo dicen trozos y trozosCita, y cuántas líneas son, lineas y lineasCita.
	parrafo            []*canvas.Text
	botonCita          *ui.Boton // «Mostrar / Ocultar texto citado»
	botonPlano         *ui.Boton // «Ver como texto sin formato / Ver con formato»
	citadas            []*canvas.Text
	trozos, trozosCita []trozoPintado
	lineas, lineasCita int
	carga              *ui.Esqueleto
	// texto y cita, con sus líneas repartidas: lo que se puede elegir.
	texto, cita        string
	enLineas, enCitada []string
	// La firma del cuerpo en texto, que va en su párrafo.
	firma       []*canvas.Text
	trozosFirma []trozoPintado
	textoFirma  string
	enFirma     []string
	// Los adjuntos: el filete, el rótulo en versalitas, una fila por adjunto (o la
	// caja de «trae adjuntos») y la clave con la que se sabe si hay que rehacerlos.
	fileteAdj *canvas.Rectangle
	filetePie *canvas.Rectangle // el `border-t` del pie
	aro       *ui.Aro           // el foco de la cabecera
	fotos     []fotoPintada
	rotuloAdj *ui.Versal
	filasAdj  []filaAdjunto
	todoAdj   *ui.Boton // «Descargar todo», a la derecha del rótulo; nil, con uno solo
	// info es la caja de «Este mensaje contiene adjuntos» mientras no hay lista:
	// `inline-flex gap-2 rounded-md border bg-bg-subtle px-3 py-2 text-sm text-muted`
	// con el icono de información de 16.
	info      bool
	infoCaja  *ui.Caja
	infoIcono *iconos.Dibujo
	infoTexto *canvas.Text
	claveAdj  string
	// fmto es el cuerpo con formato puesto en los objetos (formato_lector.go).
	fmto        *formatoTarjeta
	pie         *fyne.Container
	pieUltimo   bool
	pieOriginal bool
	pieMenu     bool
	// avisos son los bloques de encima del cuerpo puestos en los objetos.
	avisos *avisosTarjeta
	fallo  *fyne.Container
	// flecha es «Ver todas las direcciones», al final de la línea de «Para».
	flecha *ui.BotonIcono
	// escudo y verificado son la insignia de detrás de la dirección (autenticacion.go).
	escudo     *iconos.Dibujo
	verificado *canvas.Text
	objetos    []fyne.CanvasObject
}

// filaAdjunto es un adjunto: su caja, el enlace y sus acciones: «Ver», si se puede enseñar aquí,
// y «Guardar en Drive», si hay Drive.
type filaAdjunto struct {
	caja     *ui.Caja
	enlace   *enlaceAdjunto
	acciones []*ui.Boton
}

func (r *tarjetaRenderer) MinSize() fyne.Size {
	ancho := r.t.ancho
	if ancho <= 0 {
		ancho = 44 * tema.Rem // el suelo del `clamp(44rem, …)` hasta que el hilo lo coloque
	}
	return fyne.NewSize(2*MargenTarjeta, MedidaTarjeta(r.t, ancho))
}

func (r *tarjetaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *tarjetaRenderer) Destroy()                     {}

func (r *tarjetaRenderer) Layout(tam fyne.Size) {
	t := r.t
	plana := t.plana()
	// Sin lienzo todavía no se sabe la ventana, y Refresh la da por un teléfono: al
	// colocarla ya se sabe.
	r.verFondo(plana)
	margenX, bordeX := t.margenX(), t.bordeX()
	cab, boton := t.altoCabecera(), t.altoBotonTarjeta()
	if plana {
		r.fondoPlano.Move(fyne.NewPos(0, 0))
		r.fondoPlano.Resize(tam)
		r.bordeArriba.Move(fyne.NewPos(0, 0))
		r.bordeArriba.Resize(fyne.NewSize(tam.Width, tema.Borde))
		r.bordeAbajo.Move(fyne.NewPos(0, tam.Height-tema.Borde))
		r.bordeAbajo.Resize(fyne.NewSize(tam.Width, tema.Borde))
		r.velo.Move(fyne.NewPos(0, tema.Borde))
		r.velo.Resize(fyne.NewSize(tam.Width, boton))
		r.velo.TopLeftCornerRadius, r.velo.TopRightCornerRadius = 0, 0
		r.velo.BottomLeftCornerRadius, r.velo.BottomRightCornerRadius = 0, 0
	} else {
		r.caja.Redimensionar(tam)
		// El velo del `hover` va dentro del borde y sigue la esquina de la tarjeta: arriba
		// siempre, abajo solo si está plegada (desplegada, debajo viene el cuerpo).
		r.velo.Move(fyne.NewPos(tema.Borde, tema.Borde))
		r.velo.Resize(fyne.NewSize(tam.Width-2*tema.Borde, boton))
		radio := tema.RadioLG - tema.Borde
		r.velo.TopLeftCornerRadius, r.velo.TopRightCornerRadius = radio, radio
		r.velo.BottomLeftCornerRadius, r.velo.BottomRightCornerRadius = 0, 0
		if !t.Expandida {
			r.velo.BottomLeftCornerRadius, r.velo.BottomRightCornerRadius = radio, radio
		}
	}

	lado := ui.MedidaAvatar(t.talla())
	x := bordeX + margenX
	// El aro va por dentro: por fuera lo recortaría la tarjeta (`overflow-hidden`). Desplegada,
	// abajo no hay canto que lo recorte, y por dentro cruzaría la dirección del remitente.
	const aro = tema.AnilloFoco
	altoAro := boton - 2*aro
	if t.Expandida {
		altoAro = boton - aro
	}
	r.aro.ColocarEn(fyne.NewPos(aro, tema.Borde+aro), fyne.NewSize(tam.Width-2*aro, altoAro))
	y := tema.Borde + t.rellenoCabecera()
	r.avatar.Talla = t.talla()
	r.avatar.Move(fyne.NewPos(x, y))
	r.avatar.Resize(lado)
	x += lado.Width + HuecoTarjetas

	derecha := tam.Width - bordeX - margenX
	r.galon.Colocar(derecha-TallaGalon, y+tema.Espacio(1), TallaGalon) // el `mt-1`
	derecha -= TallaGalon + HuecoTarjetas

	// Línea 1: `items-baseline gap-2.5`. La fecha es `shrink-0`; el nombre se trunca.
	letraFecha := r.letraFecha()
	base := y + lineaBase(letraNombre, r.peso())
	derecha -= ui.Medir(r.fecha.Text, letraFecha, r.pesoFecha()).Width
	r.fecha.TextSize = letraFecha.Tam
	ui.ColocarTexto(r.fecha, letraFecha, derecha, base-lineaBase(letraFecha, r.pesoFecha()))
	derecha -= huecoNombre
	if t.conClip() {
		// Un glifo no tiene línea base: se apoya en ella por su borde de abajo.
		derecha -= tallaClip
		r.clip.Colocar(derecha, base-tallaClip, tallaClip)
		derecha -= huecoNombre
	}
	ui.Truncar(r.nombre, NombreVisible(t.L.T, t.Mensaje.De), letraNombre, r.peso(), max(derecha-x, 0))
	ui.ColocarTexto(r.nombre, letraNombre, x, y)
	r.colocarSub(x, y+letraNombre.Linea, tam.Width-bordeX-margenX)

	if !t.Expandida {
		t.zonas = nil
		r.enlaces.Colocar(nil, tam)
		r.enlacesCita.Colocar(nil, tam)
		return
	}
	x = bordeX + margenX
	y = tema.Borde + cab + RellenoCuerpoArriba
	util := t.anchoUtilCuerpo(tam.Width)
	y = r.avisos.colocar(x, y, util)
	if r.botonPlano.Visible() {
		// `mb-2 flex justify-end`: a la derecha, encima del cuerpo.
		ancho := min(r.botonPlano.MinSize().Width, util)
		r.botonPlano.Move(fyne.NewPos(x+util-ancho, y))
		r.botonPlano.Resize(fyne.NewSize(ancho, altoBotonCita()))
		y += altoBotonCita() + bajoConmutador
	}
	if len(r.aviso) > 0 {
		alto := altoAviso(len(r.aviso))
		ui.MoverCaja(r.avisoCaja, fyne.NewPos(x, y), fyne.NewSize(util, alto))
		ix := x + tema.Borde + margenAvisoX
		r.avisoIcon.Colocar(ix, y+(alto-TallaGlifoLector)/2, TallaGlifoLector)
		ty := y + (alto-float32(len(r.aviso))*tema.TextoSM.Linea)/2
		for _, l := range r.aviso {
			ui.ColocarTexto(l, tema.TextoSM, ix+TallaGlifoLector+huecoAviso, ty)
			ty += tema.TextoSM.Linea
		}
		y += alto + bajoAviso
	}
	if f := r.fmto; f != nil {
		y = f.colocar(x, y, util)
	}
	var zonas []zonaEnlace
	letra := t.letra()
	yTexto, yCita := y, float32(-1)
	y, zonas = colocarTramos(r.parrafo, r.trozos, letra, r.lineas, x, y, zonas)
	yFirma := y + aireFirma
	if len(r.enFirma) > 0 {
		y, zonas = colocarTramos(r.firma, r.trozosFirma, t.letraFirma(), len(r.enFirma), x, yFirma, zonas)
	}
	delCuerpo := len(zonas)
	if r.fallo != nil {
		h := franjaLayout{}.alto(r.fallo.Objects, util)
		r.fallo.Move(fyne.NewPos(x, y+tema.Espacio(3)))
		r.fallo.Resize(fyne.NewSize(util, h))
	}
	if r.botonCita.Visible() {
		y += aireCita
		mb := r.botonCita.MinSize()
		r.botonCita.Move(fyne.NewPos(x, y))
		r.botonCita.Resize(fyne.NewSize(min(mb.Width, util), altoBotonCita()))
		y += altoBotonCita()
		if len(r.citadas) > 0 {
			y += aireCita
			r.barraCita.Show()
			r.barraCita.Move(fyne.NewPos(x, y))
			r.barraCita.Resize(fyne.NewSize(barraCitaAncho, float32(r.lineasCita)*letra.Linea))
			yCita = y
			y, zonas = colocarTramos(r.citadas, r.trozosCita, letra, r.lineasCita, x+sangriaCita, y, zonas)
		} else {
			r.barraCita.Hide()
		}
	} else {
		r.barraCita.Hide()
	}
	t.zonas = zonas
	r.enlaces.Colocar(enlacesDeZonas(zonas[:delCuerpo]), tam)
	r.enlacesCita.Colocar(enlacesDeZonas(zonas[delCuerpo:]), tam)
	r.colocarElector(fyne.NewPos(x, yTexto), yFirma, yCita, fyne.NewSize(util, y-yTexto))
	y = r.colocarFotos(x, y, util)
	if r.carga.Visible() {
		r.carga.Move(fyne.NewPos(x, y+tema.Espacio(3)))
		r.carga.Resize(fyne.NewSize(util*0.6, esqueletoCuerpo))
	}
	_, _, _, _, altoCuerpo := t.medidaCuerpo(tam.Width)
	y = tema.Borde + cab + RellenoCuerpoArriba + altoCuerpo
	y = r.colocarAdjuntos(x, y, util)
	if r.pie.Visible() {
		altoPie := t.altoPie(tam.Width)
		r.filetePie.Move(fyne.NewPos(x, y+aireAcciones))
		r.filetePie.Resize(fyne.NewSize(util, tema.Borde))
		aire := aireAcciones + tema.Borde + rellenoAcciones
		r.pie.Move(fyne.NewPos(x, y+aire))
		r.pie.Resize(fyne.NewSize(util, max(altoPie-aire, 0)))
	}
}

// letraFecha es `text-xs sm:text-sm`.
func (r *tarjetaRenderer) letraFecha() tema.Escalon {
	if r.t.plana() {
		return tema.TextoXS
	}
	return tema.TextoSM
}

// pesoFecha es el `font-semibold` de un mensaje sin leer.
func (r *tarjetaRenderer) pesoFecha() ui.Peso {
	if !r.t.Mensaje.Leido {
		return ui.SemiNegrita
	}
	return ui.Normal
}

// conClip dice si la tarjeta plegada avisa de que trae adjuntos.
func (t *TarjetaMensaje) conClip() bool { return !t.Expandida && t.Mensaje.ConAdjunto }

// colocarSub pone las líneas de debajo del nombre: el extracto de una plegada o, desplegada,
// la dirección con su insignia y los destinatarios, que van fuera del botón y llegan hasta
// `fin`, por debajo del galón.
func (r *tarjetaRenderer) colocarSub(x, y, fin float32) {
	t := r.t
	conGalon := fin - TallaGalon - HuecoTarjetas
	lineas := t.lineasCabecera()
	if len(r.sub) < len(lineas) {
		return
	}
	poner := func(i int, letra tema.Escalon, y, cabe float32) {
		r.sub[i].TextSize = letra.Tam
		ui.Truncar(r.sub[i], lineas[i], letra, ui.Normal, max(cabe, 0))
		ui.ColocarTexto(r.sub[i], letra, x, y)
	}
	if !t.Expandida {
		poner(0, tema.TextoSM, y, conGalon-x)
		return
	}
	y += bajoNombre
	poner(0, tema.TextoXS, y, conGalon-x-r.anchoInsignia())
	r.colocarInsignia(x+ui.Medir(r.sub[0].Text, tema.TextoXS, ui.Normal).Width, y)
	fin = r.colocarFlecha(fin)
	y = tema.Borde + t.altoBotonTarjeta()
	for i := 1; i < len(lineas); i++ {
		poner(i, letraDestinatarios, y, fin-x)
		y += letraDestinatarios.Linea
	}
}

// colocarAdjuntos pone el bloque de adjuntos a partir de `y` y devuelve dónde acaba.
func (r *tarjetaRenderer) colocarAdjuntos(x, y, util float32) float32 {
	if !r.fileteAdj.Visible() {
		return y
	}
	y += aireAdjuntos
	r.fileteAdj.Move(fyne.NewPos(x, y))
	r.fileteAdj.Resize(fyne.NewSize(util, tema.Borde))
	y += tema.Borde + rellenoAdjuntos
	altoRotulo := tema.TextoXS.Linea
	if r.todoAdj != nil {
		m := r.todoAdj.MinSize()
		altoRotulo = max(altoRotulo, m.Height)
		r.todoAdj.Resize(m)
		r.todoAdj.Move(fyne.NewPos(x+util-m.Width, y+(altoRotulo-m.Height)/2))
	}
	if r.rotuloAdj != nil {
		r.rotuloAdj.Colocar(x, y+(altoRotulo-tema.TextoXS.Linea)/2)
	}
	y += altoRotulo + bajoRotuloAdj
	if r.info {
		altoAdj := ui.SueloTactil(altoInfoAdjuntos)
		ancho := 2*tema.Borde + 2*margenXEnlace + TallaGlifoLector + huecoAdjuntos +
			ui.Medir(r.infoTexto.Text, tema.TextoSM, ui.Normal).Width
		ui.MoverCaja(r.infoCaja, fyne.NewPos(x, y), fyne.NewSize(min(ancho, util), altoAdj))
		ix := x + tema.Borde + margenXEnlace
		r.infoIcono.Colocar(ix, y+(altoAdj-TallaGlifoLector)/2, TallaGlifoLector)
		ui.ColocarTexto(r.infoTexto, tema.TextoSM, ix+TallaGlifoLector+huecoAdjuntos, y+(altoAdj-tema.TextoSM.Linea)/2)
		return y + altoAdj
	}
	vis, _ := r.t.adjuntos()
	if len(vis) != len(r.filasAdj) {
		return y // aún no se han rehecho
	}
	columnas, celda, altos := r.t.cuadriculaAdjuntos(vis, util)
	for i, f := range r.filasAdj {
		alto := altos[i/columnas]
		f.colocar(fyne.NewPos(x+float32(i%columnas)*(celda+huecoAdjuntos), y), fyne.NewSize(celda, alto), r.t.medidaAccionesAdjunto(vis[i]))
		if i%columnas == columnas-1 || i == len(r.filasAdj)-1 {
			y += alto + huecoAdjuntos
		}
	}
	return y - huecoAdjuntos
}

// colocar pone el adjunto en su celda: las acciones, juntas y a la derecha, van al lado del
// enlace o debajo, y todo centrado si otro de su fila es más alto.
func (f filaAdjunto) colocar(p fyne.Position, celda, acciones fyne.Size) {
	ui.MoverCaja(f.caja, p, celda)
	dentro := dentroDeAdjunto(celda.Width)
	ancho, baja := repartoAdjunto(acciones.Width, dentro)
	alto := altoEnlaceAdjunto()
	x, y := p.X+tema.Borde+rellenoAdjunto, p.Y+(celda.Height-max(alto, acciones.Height))/2
	ay := y + (max(alto, acciones.Height)-acciones.Height)/2
	if baja {
		y = p.Y + (celda.Height-alto-huecoAdjuntos-acciones.Height)/2
		ay = y + alto + huecoAdjuntos
	} else {
		y = p.Y + (celda.Height-alto)/2
	}
	f.enlace.Move(fyne.NewPos(x, y))
	f.enlace.Resize(fyne.NewSize(ancho, alto))
	ax := x + dentro - acciones.Width
	for _, b := range f.acciones {
		m := b.MinSize()
		b.Resize(m)
		b.Move(fyne.NewPos(ax, ay+(acciones.Height-m.Height)/2))
		ax += m.Width + entreAcciones
	}
}

// pintar es la caja, con `hover:border-border-strong`.
func (f filaAdjunto) pintar(v tema.Variante) {
	borde := "border"
	if f.enlace.Encima() {
		borde = "border-strong"
	}
	f.caja.Pintar(ui.BordeConOpacidad("surface-sunken", 0.5, tema.Color("surface", v), v), tema.Color(borde, v))
}

// peso es el 500 → 700 del remitente: el mismo salto que en la lista, porque dentro
// de un hilo largo saber qué mensaje sigue sin abrir es justo lo que se busca.
func (r *tarjetaRenderer) peso() ui.Peso {
	if !r.t.Mensaje.Leido {
		return ui.Negrita
	}
	return ui.Medio
}

// textos ajusta una lista de `canvas.Text` al número de líneas pedido y dice si ha
// cambiado su número (entonces hay que volver a montar los objetos).
func textos(l []*canvas.Text, n int, e tema.Escalon, c color.NRGBA) ([]*canvas.Text, bool) {
	if len(l) == n {
		return l, false
	}
	l = l[:0]
	for range n {
		l = append(l, ui.Texto("", e, ui.Normal, c))
	}
	return l, true
}

// coloresTarjetaMensaje son el relleno y el borde de la tarjeta del mensaje, que es
// `<Card raised={false}>` (MessageReader.tsx): lo de `.sytue-card`, el `surface` y el
// `border-subtle` compuesto sobre él, en los dos temas. La clase que la web le añade en
// claro (`sytue-correo-tarjeta-clara`, styles/app.css) vuelve a poner `surface`, así que
// no cambia nada. Plegada baja un escalón silencioso (`.sytue-mail-thread-collapsed`):
// `surface` al 60 % con `bg-subtle`, y el mismo borde sobre eso.
func coloresTarjetaMensaje(v tema.Variante, expandida bool) (relleno, borde color.NRGBA) {
	relleno = tema.Color("surface", v)
	if !expandida {
		relleno = tokens.Aplanar(tema.Color("bg-subtle", v), 0.4, relleno)
	}
	return relleno, ui.BordeConOpacidad("border-subtle", 1, relleno, v)
}

// verFondo enseña el fondo que toca: la caja con su borde o, de canto a canto, el liso con
// los filetes de arriba y abajo.
func (r *tarjetaRenderer) verFondo(plana bool) {
	for _, o := range r.caja.Objetos() {
		verlo(o, !plana)
	}
	verlo(r.fondoPlano, plana)
	verlo(r.bordeArriba, plana)
	verlo(r.bordeAbajo, plana)
}

func (r *tarjetaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo, borde := coloresTarjetaMensaje(v, r.t.Expandida)
	r.caja.Pintar(fondo, borde)
	r.fondoPlano.FillColor = fondo
	r.bordeArriba.FillColor, r.bordeAbajo.FillColor = borde, borde
	r.verFondo(r.t.plana())
	r.barraCita.FillColor = tema.Color("border", v)
	r.velo.FillColor = color.NRGBA{}
	if r.t.encima {
		r.velo.FillColor = tema.Color("bg-subtle", v)
	}
	r.aro.Pintar(v)
	r.aro.Ver(r.t.enfocada)
	cambio := false
	if r.pieUltimo != r.t.EsUltimo || r.pieOriginal != (r.t.L.AlOriginal != nil) || r.pieMenu != r.t.conMenu() {
		r.pieUltimo, r.pieOriginal, r.pieMenu = r.t.EsUltimo, r.t.L.AlOriginal != nil, r.t.conMenu()
		r.pie = r.t.pie()
		cambio = true
	}
	cambio = r.pintarCabecera(v) || cambio
	cambio = r.pintarCuerpo(v) || cambio
	cambio = r.pintarAdjuntos(v) || cambio
	if cambio || r.objetos == nil {
		r.montar()
	}
	r.Layout(r.t.Size())
	for _, o := range r.objetos {
		o.Refresh()
	}
}

// pintarCabecera pone remitente, fecha, galón y las líneas de debajo. Dice si ha
// cambiado el número de líneas.
func (r *tarjetaRenderer) pintarCabecera(v tema.Variante) bool {
	t, m := r.t, r.t.Mensaje
	r.avatar.Nombre = NombreVisible(t.L.T, m.De)
	r.avatar.Logo, r.avatar.Foto, r.avatar.Cuadrado = true, nil, estrecha(t, t.ancho)
	if t.L.Logo != nil && len(m.De) > 0 {
		r.avatar.Foto = t.L.Logo(m.De[0].Correo)
	}
	// ADR 0092 y MessageReader.tsx: no leído es tinta plena + negrita, no color primario.
	tinta, tintaFecha := tema.Color("text", v), tema.Color("text-subtle", v)
	if !m.Leido {
		tintaFecha = tinta
	}
	r.nombre.Color, r.nombre.FontSource = tinta, r.peso().Cara()
	r.fecha.Color, r.fecha.FontSource = tintaFecha, r.pesoFecha().Cara()
	r.clip.Tenir("text-subtle", v)
	r.clip.Ver(t.conClip())
	// La fecha larga solo cabe en escritorio: en el móvil aplastaba el nombre del
	// remitente hasta dejarlo en «D…» (`max-md:hidden` / `md:hidden`).
	r.fecha.Text = FechaCorta(t.L.Locale, m.Recibido, t.L.Ahora())
	if t.Expandida && ventana(t, t.ancho) >= ui.Estrecho {
		r.fecha.Text = FechaLargaConHace(t.L.Locale, m.Recibido, t.L.Ahora())
	}
	icono := iconos.ChevronAbajo
	if t.Expandida {
		icono = iconos.ChevronArriba
	}
	r.galon.Cambiar(icono, tema.Color("text-subtle", v))

	var cambio bool
	r.sub, cambio = textos(r.sub, len(t.lineasCabecera()), tema.TextoSM, color.NRGBA{})
	for i := range r.sub {
		r.sub[i].Color = tema.Color("text-subtle", v)
	}
	r.pintarInsignia(v)
	r.pintarFlecha()
	return cambio
}

// pintarCuerpo pone el aviso de formato, las líneas del cuerpo y la barra de carga.
// Dice si ha cambiado el número de objetos.
func (r *tarjetaRenderer) pintarCuerpo(v tema.Variante) bool {
	t := r.t
	var aviso, lineas, citadas []string
	var texto, cita string
	var cargando, vacio, conCita bool
	if t.Expandida {
		aviso, lineas, citadas, conCita, _ = t.medidaCuerpo(t.ancho)
		texto, cita, cargando, _, vacio = t.cuerpo()
	}
	var c1, c2, c3 bool
	r.aviso, c1 = textos(r.aviso, len(aviso), tema.TextoSM, tema.Color("text-subtle", v))
	for i, l := range aviso {
		r.aviso[i].Text, r.aviso[i].Color = l, tema.Color("text-subtle", v)
	}
	r.avisoCaja.Pintar(tema.Color("surface-sunken", v), tema.Color("border", v))
	r.avisoIcon.Tenir("text-subtle", v)
	r.avisoIcon.Ver(len(aviso) > 0)
	for _, o := range r.avisoCaja.Objetos() {
		verlo(o, len(aviso) > 0)
	}

	tintaCuerpo := tema.Color("text", v)
	if vacio {
		tintaCuerpo = tema.Color("text-subtle", v)
	}
	enlazar := t.Expandida && t.leido()
	texto, firma := t.partirFirma(texto)
	enFirma := t.repartirFirma(firma, t.ancho)
	r.lineas = len(lineas)
	r.parrafo, r.trozos, c2 = pintarTramos(r.parrafo, htmltext.TramosDeLineas(texto, lineas, enlazar), t.letra(), tintaCuerpo, v)
	// La firma, atenuada; sus enlaces siguen con su tinta.
	var c9 bool
	r.firma, r.trozosFirma, c9 = pintarTramos(r.firma, htmltext.TramosDeLineas(firma, enFirma, enlazar), t.letraFirma(), tema.Color("text-subtle", v), v)
	c3 = r.pintarCita(v, conCita, cita, citadas, enlazar)
	r.texto, r.textoFirma, r.cita = texto, firma, cita
	r.enLineas, r.enFirma, r.enCitada = lineas, enFirma, citadas
	verlo(r.carga, t.Expandida && cargando && t.Mensaje.Extracto != "")
	clavePlano := "reader.viewPlain"
	if t.plano {
		clavePlano = "reader.viewFormatted"
	}
	r.botonPlano.Texto = t.L.T.T(clavePlano, nil)
	verlo(r.botonPlano, t.conmutaPlano())
	f := t.conFormato()
	c4 := f != r.fmto
	r.fmto = f
	avisos := t.losAvisos()
	c5 := avisos != r.avisos
	r.avisos = avisos
	fallo := t.franjaDeFallo()
	c6 := fallo != r.fallo
	r.fallo = fallo
	c7 := r.verElector(enlazar && len(lineas) > 0)
	c8 := r.pintarFotos(v)
	return c1 || c2 || c3 || c4 || c5 || c6 || c7 || c8 || c9
}

// pintarCita pone el botón de la cita con el rótulo de su estado y el galón que dice
// hacia dónde va, y las líneas de la cita desplegada en `text-muted`. Dice si ha
// cambiado el número de líneas.
func (r *tarjetaRenderer) pintarCita(v tema.Variante, conCita bool, cita string, citadas []string, enlazar bool) bool {
	t := r.t
	clave, galon := "reader.showQuoted", iconos.ChevronAbajo
	if t.citaAbierta {
		clave, galon = "reader.hideQuoted", iconos.ChevronArriba
	}
	r.botonCita.Texto, r.botonCita.IconoDetras = t.L.T.T(clave, nil), galon
	verlo(r.botonCita, conCita)
	tinta := tema.Color("text-muted", v)
	var cambio bool
	r.lineasCita = len(citadas)
	r.citadas, r.trozosCita, cambio = pintarTramos(r.citadas, htmltext.TramosDeLineas(cita, citadas, enlazar), t.letra(), tinta, v)
	return cambio
}

// pintarAdjuntos rehace el bloque de adjuntos si ha cambiado lo que enseña. Dice si
// ha cambiado el número de objetos.
func (r *tarjetaRenderer) pintarAdjuntos(v tema.Variante) bool {
	t := r.t
	vis, bloque := t.adjuntos()
	bloque = bloque && t.Expandida
	verlo(r.fileteAdj, bloque)
	verlo(r.pie, t.Expandida && len(r.pie.Objects) > 0)
	verlo(r.filetePie, r.pie.Visible())
	r.filetePie.FillColor = ui.BordeConOpacidad("border-subtle", 0.7, tema.Color("surface", v), v)
	r.fileteAdj.FillColor = tema.Color("border-subtle", v)
	clave := ""
	if bloque {
		clave = fmt.Sprint(len(vis), t.L.AlGuardarEnDrive != nil, t.L.AlVerAdjunto != nil, t.bajaTodo(vis), t.L.DescargandoTodo[t.Mensaje.ID])
		for _, a := range vis {
			clave += "|" + a.Nombre + fmt.Sprint(t.L.Guardando[claveAdjunto(t.Mensaje.ID, a.Indice)])
		}
	}
	if clave == r.claveAdj {
		if r.todoAdj != nil && r.todoAdj.Glifo != nil {
			r.todoAdj.Glifo.Tenir("primary-text", v)
		}
		for _, f := range r.filasAdj {
			f.pintar(v)
		}
		return false
	}
	r.claveAdj = clave
	r.rotuloAdj, r.info, r.filasAdj, r.todoAdj = nil, false, nil, nil
	if !bloque {
		return true
	}
	tr := t.L.T
	rotulo := tr.T("reader.attachments", nil)
	if len(vis) > 0 {
		rotulo = tr.T("reader.attachmentCount", i18n.Vars{"count": len(vis)})
	}
	r.rotuloAdj = ui.NuevoVersal(rotulo, tema.TextoXS, ui.SemiNegrita, tema.Color("text-subtle", v))
	if len(vis) == 0 {
		r.info = true
		r.infoCaja = ui.NuevaCaja(tema.Color("bg-subtle", v), tema.Color("border", v), tema.RadioMD)
		r.infoIcono = iconos.Trazo(iconos.Informacion, TallaGlifoLector, "text-muted", v)
		r.infoTexto = ui.Texto(tr.T("reader.hasAttachments", nil), tema.TextoSM, ui.Normal, tema.Color("text-muted", v))
		return true
	}
	if t.bajaTodo(vis) {
		r.todoAdj = ui.NuevoBoton(tr.T("reader.downloadAll", nil), func() { t.L.AlDescargarTodo(t.Mensaje, vis) }).
			Con(ui.Fantasma, ui.TallaSM)
		r.todoAdj.Glifo, r.todoAdj.TamIcono = Glifo(DescargaD, 14, "primary-text", v), 14
		if t.L.DescargandoTodo[t.Mensaje.ID] {
			r.todoAdj.Cargando, r.todoAdj.Inerte = true, true
		}
	}
	for _, a := range vis {
		f := filaAdjunto{enlace: nuevoEnlaceAdjunto(nombreAdjunto(a.Adjunto), i18n.FormatBytes(t.L.Locale, float64(len(a.Datos))),
			tr.T("reader.download", i18n.Vars{"name": nombreAdjunto(a.Adjunto)}), func() {
				if t.L.AlDescargarAdjunto != nil {
					t.L.AlDescargarAdjunto(t.Mensaje, a)
				}
			})}
		f.caja = ui.NuevaCaja(tema.Color("surface-sunken", v), tema.Color("border", v), tema.RadioLG)
		f.enlace.AlCambiarEstado(func() { f.pintar(tema.De(fyne.CurrentApp().Settings().ThemeVariant())) })
		f.pintar(v)
		if t.seVe(a) {
			ver := ui.NuevoBoton(tr.T("reader.preview", nil), func() { t.L.AlVerAdjunto(t.Mensaje, a) }).Con(ui.Fantasma, ui.TallaXS)
			ver.Rotulo = tr.T("reader.previewNamed", i18n.Vars{"name": nombreAdjunto(a.Adjunto)})
			f.acciones = append(f.acciones, ver)
		}
		if t.L.AlGuardarEnDrive != nil {
			drive := ui.NuevoBoton(tr.T("reader.saveToDrive", nil), func() { t.L.AlGuardarEnDrive(t.Mensaje, a) }).
				Con(ui.Fantasma, ui.TallaXS)
			drive.Inerte = t.L.Guardando[claveAdjunto(t.Mensaje.ID, a.Indice)]
			f.acciones = append(f.acciones, drive)
		}
		r.filasAdj = append(r.filasAdj, f)
	}
	return true
}

// montar arma la lista de objetos en el orden en que se pintan.
func (r *tarjetaRenderer) montar() {
	r.objetos = append(r.caja.Objetos(), r.fondoPlano, r.bordeArriba, r.bordeAbajo, r.velo, r.avatar, r.nombre, r.clip.Objeto(), r.fecha, r.galon.Objeto())
	for _, l := range r.sub {
		r.objetos = append(r.objetos, l)
	}
	r.objetos = append(r.objetos, r.objetosInsignia()...)
	r.objetos = append(r.objetos, r.flecha, r.botonPlano)
	r.objetos = append(r.objetos, r.avisos.objetos()...)
	if r.fallo != nil {
		r.objetos = append(r.objetos, r.fallo)
	}
	r.objetos = append(r.objetos, r.avisoCaja.Objetos()...)
	r.objetos = append(r.objetos, r.avisoIcon.Objeto())
	for _, l := range r.aviso {
		r.objetos = append(r.objetos, l)
	}
	if t := r.t; t.capaElector != nil {
		r.objetos = append(r.objetos, t.capaElector) // debajo de las letras
	}
	for _, l := range r.parrafo {
		r.objetos = append(r.objetos, l)
	}
	for _, l := range r.firma {
		r.objetos = append(r.objetos, l)
	}
	r.objetos = append(r.objetos, r.enlaces)
	if r.fmto != nil {
		r.objetos = append(r.objetos, r.fmto.objetos()...)
	}
	r.objetos = append(r.objetos, r.botonCita, r.barraCita)
	for _, l := range r.citadas {
		r.objetos = append(r.objetos, l)
	}
	r.objetos = append(r.objetos, r.enlacesCita)
	for _, f := range r.fotos {
		r.objetos = append(r.objetos, f.im, f.marco)
	}
	r.objetos = append(r.objetos, r.carga, r.fileteAdj)
	if r.rotuloAdj != nil {
		r.objetos = append(r.objetos, r.rotuloAdj.Objetos()...)
	}
	if r.todoAdj != nil {
		r.objetos = append(r.objetos, r.todoAdj)
	}
	if r.info {
		r.objetos = append(r.objetos, r.infoCaja.Objetos()...)
		r.objetos = append(r.objetos, r.infoIcono.Objeto(), r.infoTexto)
	}
	for _, f := range r.filasAdj {
		r.objetos = append(append(r.objetos, f.caja.Objetos()...), f.enlace)
		for _, b := range f.acciones {
			r.objetos = append(r.objetos, b)
		}
	}
	r.objetos = append(r.objetos, r.filetePie, r.pie)
	r.objetos = append(r.objetos, r.aro.Objetos()...)
	ui.DejarSubirTeclas(r.objetos...)
}

// repartirPre es el reparto de `whitespace-pre-wrap` con `[overflow-wrap:anywhere]`:
// los saltos de línea del correo se RESPETAN —`ui.Repartir` los aplana, que está bien
// para un párrafo de interfaz y mal para un correo, donde un saludo, una firma y una
// lista son líneas—, y una palabra que no cabe entera (una URL) se parte por donde
// haga falta en vez de salirse por el borde.
func repartirPre(texto string, e tema.Escalon, p ui.Peso, cabe float32) []string {
	var out []string
	for parrafo := range strings.SplitSeq(texto, "\n") {
		if strings.TrimSpace(parrafo) == "" {
			out = append(out, "")
			continue
		}
		for _, l := range ui.Repartir(parrafo, e, p, cabe) {
			out = append(out, partirLarga(l, e, p, cabe)...)
		}
	}
	return out
}

// partirLarga corta por caracteres una línea más ancha que `cabe`: el tramo más largo
// que quepa, y otra vez con lo que sobre.
func partirLarga(l string, e tema.Escalon, p ui.Peso, cabe float32) []string {
	if cabe <= 0 || ui.Medir(l, e, p).Width <= cabe {
		return []string{l}
	}
	var out []string
	rs := []rune(l)
	for len(rs) > 0 {
		lo, hi := 1, len(rs)
		for lo < hi {
			mid := (lo + hi + 1) / 2
			if ui.Medir(string(rs[:mid]), e, p).Width <= cabe {
				lo = mid
			} else {
				hi = mid - 1
			}
		}
		out = append(out, string(rs[:lo]))
		rs = rs[lo:]
	}
	return out
}

// UnirDirecciones es `joinAddresses`: nombre si lo hay, y si no la dirección.
func UnirDirecciones(ds []Direccion) string {
	partes := make([]string, 0, len(ds))
	for _, d := range ds {
		if n := espaciosFuera(d.Nombre); n != "" {
			partes = append(partes, n)
			continue
		}
		partes = append(partes, d.Correo)
	}
	return strings.Join(partes, ", ")
}
