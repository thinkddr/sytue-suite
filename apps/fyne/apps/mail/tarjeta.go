// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"fmt"
	"image/color"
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
//	cabecera   un botón `flex items-start gap-3 px-5 py-4` con `hover:bg-bg-subtle`
//	           avatar 40 plegada y 48 desplegada · la columna de texto · el galón de 18
//	           con su `mt-1`
//	línea 1    el remitente SIN clase de tamaño —hereda los 14/19,25 del texto raíz, NO
//	           el `text-base` de 12,25— y la fecha en `text-sm`, alineados por la línea
//	           base (`items-baseline gap-3`)
//	línea 2+   desplegada, la dirección (`text-text-muted`) y «Para: …»; plegada, el
//	           extracto (`text-text-subtle`); las tres en `text-sm truncate`
//	cuerpo     `px-5 pt-1 pb-5`, en `text-base leading-relaxed` (12,25 / 19,90625) y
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
	// RellenoCuerpoArriba y RellenoCuerpoAbajo son el `pt-1` y el `pb-5` del cuerpo.
	RellenoCuerpoArriba float32 = 1 * 0.25 * tema.Rem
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

	ancho  float32 // lo pone el hilo al colocarla: el alto depende de él
	encima bool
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
	if e != nil && e.Position.Y > tema.Borde+t.altoCabecera() {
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

// MouseIn es `hover:bg-bg-subtle`, solo sobre la cabecera.
func (t *TarjetaMensaje) MouseIn(e *desktop.MouseEvent) { t.MouseMoved(e) }

// MouseMoved enciende el velo mientras el puntero está en la cabecera, y pone la mano
// sobre un enlace del cuerpo.
func (t *TarjetaMensaje) MouseMoved(e *desktop.MouseEvent) {
	t.sobreEnlace = t.enlaceEn(e.Position) != ""
	dentro := e.Position.Y <= tema.Borde+t.altoCabecera()
	if dentro != t.encima {
		t.encima = dentro
		t.Refresh()
	}
}

// MouseOut apaga el velo.
func (t *TarjetaMensaje) MouseOut() {
	t.sobreEnlace = false
	if t.encima {
		t.encima = false
		t.Refresh()
	}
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

// altoCabecera es el botón: `py-4` más lo que mande entre el avatar y el texto.
func (t *TarjetaMensaje) altoCabecera() float32 {
	texto := tema.TextoRaiz.Linea + float32(len(t.lineasCabecera()))*tema.TextoSM.Linea
	return 2*RellenoTarjeta + max(texto, ui.MedidaAvatar(t.talla()).Height)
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

// medidaCuerpo es lo que ocupan el conmutador de «sin formato», el aviso de formato,
// las líneas del cuerpo y, si hay cita, su botón (`mt-2`) y —desplegada— sus líneas
// (otro `mt-2`).
func (t *TarjetaMensaje) medidaCuerpo(ancho float32) (aviso, lineas, citadas []string, conCita bool, alto float32) {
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
	anchoProsa := min(util, 540*t.escala())
	lineas = repartirPre(texto, letra, ui.Normal, anchoProsa)
	alto += float32(len(lineas)) * letra.Linea
	if cita != "" {
		conCita = true
		alto += aireCita + altoBotonCita()
		if t.citaAbierta {
			citadas = repartirPre(cita, letra, ui.Normal, max(anchoProsa-sangriaCita, tema.Rem))
			alto += aireCita + float32(len(citadas))*letra.Linea
		}
	}
	alto += t.altoFallo(util)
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
		vis = VisiblesEnHTML(c.Adjuntos, c.HTML)
	} else {
		vis = Visibles(c.Adjuntos)
	}
	return vis, len(c.Adjuntos) == 0 || len(vis) > 0
}

// altoAdjuntos es el bloque entero: `mt-6 border-t pt-4`, el rótulo con su `mb-2` y
// las filas —o la caja de «trae adjuntos»— con su `gap-2`. Depende del ancho: una fila
// cuyas acciones no caben junto al nombre las baja de renglón (`flex-wrap`).
func (t *TarjetaMensaje) altoAdjuntos(ancho float32) float32 {
	vis, bloque := t.adjuntos()
	if !bloque {
		return 0
	}
	filas := max(len(vis), 1)
	altoAdj := altoEnlaceAdjunto()
	alto := aireAdjuntos + tema.Borde + rellenoAdjuntos + t.altoRotuloAdjuntos(vis) + bajoRotuloAdj +
		float32(filas)*altoAdj + float32(filas-1)*huecoAdjuntos
	// Las filas cuyas acciones no caben junto al nombre y bajan de renglón.
	util := t.anchoUtilCuerpo(ancho)
	for _, a := range vis {
		acciones := t.medidaAccionesAdjunto(a)
		if _, baja := repartoAdjunto(t.naturalAdjunto(a), acciones.Width, util); baja && acciones.Width > 0 {
			alto += bajoEnlaceAdjunto + acciones.Height
		}
	}
	return alto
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
			m.Width += huecoAdjuntos
		}
		m = fyne.NewSize(m.Width+b.Width, max(m.Height, b.Height))
	}
	if t.seVe(a) {
		poner(ui.MedidaBoton(t.L.T.T("reader.preview", nil), ui.TallaSM, 0))
	}
	if t.L.AlGuardarEnDrive != nil {
		poner(ui.MedidaBoton(t.L.T.T("reader.saveToDrive", nil), ui.TallaSM, 0))
	}
	return m
}

// naturalAdjunto es lo que mide el enlace de ese adjunto sin truncar.
func (t *TarjetaMensaje) naturalAdjunto(a AdjuntoVisible) float32 {
	return anchoNaturalAdjunto(nombreAdjunto(a.Adjunto), i18n.FormatBytes(t.L.Locale, float64(len(a.Datos))))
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

// altoPie es el `mt-4` y las líneas en que parte el pie (`flex-wrap gap-2`): en un
// teléfono no caben todas las acciones en una línea; sin acciones ocupa 0.
func (t *TarjetaMensaje) altoPie(ancho float32) float32 {
	anchos := t.anchosPie()
	if len(anchos) == 0 {
		return 0
	}
	n := float32(lineasFlujo(anchos, HuecoBarraLector, t.anchoUtilCuerpo(ancho)))
	lado := ui.MedidaBoton("", ui.TallaSM, 1).Height
	return aireAcciones + n*lado + (n-1)*HuecoBarraLector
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
		nombre:      ui.Texto("", tema.TextoRaiz, ui.Normal, tema.Color("text", v)),
		fecha:       ui.Texto("", tema.TextoSM, ui.Normal, tema.Color("text-subtle", v)),
		galon:       iconos.Trazo(iconos.ChevronAbajo, TallaGalon, "text-subtle", v),
		avisoCaja:   ui.NuevaCaja(tema.Color("surface-sunken", v), tema.Color("border", v), tema.RadioMD),
		avisoIcon:   iconos.Trazo(iconos.Informacion, TallaGlifoLector, "text-subtle", v),
		carga:       ui.NuevoEsqueleto(0, 0),
		fileteAdj:   canvas.NewRectangle(tema.Color("border", v)),
		escudo:      iconos.Trazo(iconos.Escudo, tallaInsignia, "success-text", v),
		verificado:  ui.Texto("", tema.TextoXS, ui.Medio, tema.Color("success-text", v)),
	}
	r.botonCita = ui.NuevoBoton("", t.alternarCita).Con(ui.Fantasma, ui.TallaSM)
	r.botonPlano = ui.NuevoBoton("", t.alternarPlano).Con(ui.Fantasma, ui.TallaSM)
	r.flecha = ui.NuevoBotonIcono(iconos.ChevronAbajo, "", t.alternarDirecciones)
	r.flecha.Lado, r.flecha.Trazo, r.flecha.TrazoEncima = ladoFlecha(), "text-muted", "text"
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
	return container.New(ui.Flujo{Hueco: HuecoBarraLector}, objs...)
}

type tarjetaRenderer struct {
	t                       *TarjetaMensaje
	caja                    *ui.Caja
	fondoPlano              *canvas.Rectangle
	bordeArriba, bordeAbajo *canvas.Rectangle
	velo                    *canvas.Rectangle
	barraCita               *canvas.Rectangle
	avatar                  *ui.Avatar
	nombre, fecha           *canvas.Text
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
	// Los adjuntos: el filete, el rótulo en versalitas, una fila por adjunto (o la
	// caja de «trae adjuntos») y la clave con la que se sabe si hay que rehacerlos.
	fileteAdj *canvas.Rectangle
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

// filaAdjunto es el enlace de un adjunto y sus acciones: «Ver», si se puede enseñar aquí, y
// «Guardar en Drive», si hay Drive.
type filaAdjunto struct {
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
	cab := t.altoCabecera()
	if plana {
		r.fondoPlano.Move(fyne.NewPos(0, 0))
		r.fondoPlano.Resize(tam)
		r.bordeArriba.Move(fyne.NewPos(0, 0))
		r.bordeArriba.Resize(fyne.NewSize(tam.Width, tema.Borde))
		r.bordeAbajo.Move(fyne.NewPos(0, tam.Height-tema.Borde))
		r.bordeAbajo.Resize(fyne.NewSize(tam.Width, tema.Borde))
		r.velo.Move(fyne.NewPos(0, tema.Borde))
		r.velo.Resize(fyne.NewSize(tam.Width, cab))
		r.velo.TopLeftCornerRadius, r.velo.TopRightCornerRadius = 0, 0
		r.velo.BottomLeftCornerRadius, r.velo.BottomRightCornerRadius = 0, 0
	} else {
		r.caja.Redimensionar(tam)
		// El velo del `hover` va dentro del borde y sigue la esquina de la tarjeta: arriba
		// siempre, abajo solo si está plegada (desplegada, debajo viene el cuerpo).
		r.velo.Move(fyne.NewPos(tema.Borde, tema.Borde))
		r.velo.Resize(fyne.NewSize(tam.Width-2*tema.Borde, cab))
		radio := tema.RadioLG - tema.Borde
		r.velo.TopLeftCornerRadius, r.velo.TopRightCornerRadius = radio, radio
		r.velo.BottomLeftCornerRadius, r.velo.BottomRightCornerRadius = 0, 0
		if !t.Expandida {
			r.velo.BottomLeftCornerRadius, r.velo.BottomRightCornerRadius = radio, radio
		}
	}

	lado := ui.MedidaAvatar(t.talla())
	x := bordeX + margenX
	y := tema.Borde + RellenoTarjeta
	r.avatar.Talla = t.talla()
	r.avatar.Move(fyne.NewPos(x, y))
	r.avatar.Resize(lado)
	x += lado.Width + HuecoTarjetas

	derecha := tam.Width - bordeX - margenX
	r.galon.Colocar(derecha-TallaGalon, y+tema.Espacio(1), TallaGalon) // el `mt-1`
	derecha -= TallaGalon + HuecoTarjetas

	// Línea 1: `items-baseline gap-3`. La fecha es `shrink-0`; el nombre se trunca.
	peso := r.peso()
	anchoFecha := ui.Medir(r.fecha.Text, tema.TextoSM, peso).Width
	ui.ColocarTexto(r.fecha, tema.TextoSM, derecha-anchoFecha,
		y+lineaBase(tema.TextoRaiz, peso)-lineaBase(tema.TextoSM, peso))
	ui.Truncar(r.nombre, NombreVisible(t.L.T, t.Mensaje.De), tema.TextoRaiz, peso,
		max(derecha-anchoFecha-HuecoTarjetas-x, 0))
	ui.ColocarTexto(r.nombre, tema.TextoRaiz, x, y)
	y += tema.TextoRaiz.Linea
	for i, l := range t.lineasCabecera() {
		if i < len(r.sub) {
			cabe := derecha - x
			if i == 0 {
				cabe -= r.anchoInsignia()
			}
			ui.Truncar(r.sub[i], l, tema.TextoSM, ui.Normal, max(cabe, 0))
			ui.ColocarTexto(r.sub[i], tema.TextoSM, x, y)
			if i == 0 {
				r.colocarInsignia(x+ui.Medir(r.sub[i].Text, tema.TextoSM, ui.Normal).Width, y)
			}
		}
		y += tema.TextoSM.Linea
	}
	r.colocarFlecha(derecha + HuecoTarjetas + TallaGalon)

	if !t.Expandida {
		t.zonas = nil
		return
	}
	x = bordeX + margenX
	y = tema.Borde + cab + RellenoCuerpoArriba
	util := t.anchoUtilCuerpo(tam.Width)
	if r.botonPlano.Visible() {
		// `mb-2 flex justify-end`: a la derecha, encima de todo el cuerpo.
		ancho := min(r.botonPlano.MinSize().Width, util)
		r.botonPlano.Move(fyne.NewPos(x+util-ancho, y))
		r.botonPlano.Resize(fyne.NewSize(ancho, altoBotonCita()))
		y += altoBotonCita() + bajoConmutador
	}
	y = r.avisos.colocar(x, y, util)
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
	r.colocarElector(fyne.NewPos(x, yTexto), yCita, fyne.NewSize(util, y-yTexto))
	if r.carga.Visible() {
		r.carga.Move(fyne.NewPos(x, y+tema.Espacio(3)))
		r.carga.Resize(fyne.NewSize(util*0.6, esqueletoCuerpo))
	}
	_, _, _, _, altoCuerpo := t.medidaCuerpo(tam.Width)
	y = tema.Borde + cab + RellenoCuerpoArriba + altoCuerpo
	y = r.colocarAdjuntos(x, y, util)
	if r.pie.Visible() {
		altoPie := max(t.altoPie(tam.Width)-aireAcciones, 0)
		r.pie.Move(fyne.NewPos(x, y+aireAcciones))
		r.pie.Resize(fyne.NewSize(util, altoPie))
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
	altoAdj := altoEnlaceAdjunto()
	if r.info {
		ancho := 2*tema.Borde + 2*margenXEnlace + TallaGlifoLector + huecoAdjuntos +
			ui.Medir(r.infoTexto.Text, tema.TextoSM, ui.Normal).Width
		ui.MoverCaja(r.infoCaja, fyne.NewPos(x, y), fyne.NewSize(min(ancho, util), altoAdj))
		ix := x + tema.Borde + margenXEnlace
		r.infoIcono.Colocar(ix, y+(altoAdj-TallaGlifoLector)/2, TallaGlifoLector)
		ui.ColocarTexto(r.infoTexto, tema.TextoSM, ix+TallaGlifoLector+huecoAdjuntos, y+(altoAdj-tema.TextoSM.Linea)/2)
		return y + altoAdj
	}
	for i, f := range r.filasAdj {
		if i > 0 {
			y += huecoAdjuntos
		}
		// `flex flex-wrap items-center gap-x-2 gap-y-1`: las acciones van al lado si caben
		// con el nombre entero; si no, bajan de renglón y el nombre se queda con el ancho.
		var md fyne.Size
		for j, b := range f.acciones {
			m := b.MinSize()
			b.Resize(m)
			if j > 0 {
				md.Width += huecoAdjuntos
			}
			md = fyne.NewSize(md.Width+m.Width, max(md.Height, m.Height))
		}
		f.enlace.ancho = util
		baja := false
		if len(f.acciones) > 0 {
			f.enlace.ancho, baja = repartoAdjunto(f.enlace.anchoNatural(), md.Width, util)
		}
		me := f.enlace.MinSize()
		f.enlace.Move(fyne.NewPos(x, y))
		f.enlace.Resize(me)
		ax, ay := x+me.Width+huecoAdjuntos, y+(altoAdj-md.Height)/2
		y += altoAdj
		if baja {
			ax, ay = x, y+bajoEnlaceAdjunto
			y += bajoEnlaceAdjunto + md.Height
		}
		for _, b := range f.acciones {
			b.Move(fyne.NewPos(ax, ay))
			ax += b.Size().Width + huecoAdjuntos
		}
	}
	return y
}

// peso es el 400 → 700 del remitente: el mismo salto que en la lista, porque dentro
// de un hilo largo saber qué mensaje sigue sin abrir es justo lo que se busca.
func (r *tarjetaRenderer) peso() ui.Peso {
	if !r.t.Mensaje.Leido {
		return ui.Negrita
	}
	return ui.Normal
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
	r.avatar.Logo, r.avatar.Foto = true, nil
	if t.L.Logo != nil && len(m.De) > 0 {
		r.avatar.Foto = t.L.Logo(m.De[0].Correo)
	}
	peso := r.peso()
	// ADR 0092 y MessageReader.tsx: no leído es tinta plena + negrita, no color primario.
	tinta, tintaFecha := tema.Color("text", v), tema.Color("text-subtle", v)
	if !m.Leido {
		tintaFecha = tinta
	}
	r.nombre.Color, r.nombre.FontSource = tinta, peso.Cara()
	r.fecha.Color, r.fecha.FontSource = tintaFecha, peso.Cara()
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
		// Desplegada, la primera es la dirección en `text-muted`; lo demás, `subtle`.
		r.sub[i].Color = tema.Color("text-subtle", v)
		if t.Expandida && i == 0 {
			r.sub[i].Color = tema.Color("text-muted", v)
		}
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
	r.lineas = len(lineas)
	r.parrafo, r.trozos, c2 = pintarTramos(r.parrafo, htmltext.TramosDeLineas(texto, lineas, enlazar), t.letra(), tintaCuerpo, v)
	c3 = r.pintarCita(v, conCita, cita, citadas, enlazar)
	r.texto, r.cita, r.enLineas, r.enCitada = texto, cita, lineas, citadas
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
	return c1 || c2 || c3 || c4 || c5 || c6 || c7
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
	r.fileteAdj.FillColor = tema.Color("border", v)
	clave := ""
	if bloque {
		clave = fmt.Sprint(len(vis), t.L.AlGuardarEnDrive != nil, t.L.AlVerAdjunto != nil, t.bajaTodo(vis))
		for _, a := range vis {
			clave += "|" + a.Nombre + fmt.Sprint(t.L.Guardando[claveAdjunto(t.Mensaje.ID, a.Indice)])
		}
	}
	if clave == r.claveAdj {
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
	}
	for _, a := range vis {
		f := filaAdjunto{enlace: nuevoEnlaceAdjunto(nombreAdjunto(a.Adjunto), i18n.FormatBytes(t.L.Locale, float64(len(a.Datos))),
			tr.T("reader.download", i18n.Vars{"name": nombreAdjunto(a.Adjunto)}), func() {
				if t.L.AlDescargarAdjunto != nil {
					t.L.AlDescargarAdjunto(t.Mensaje, a)
				}
			})}
		if t.seVe(a) {
			ver := ui.NuevoBoton(tr.T("reader.preview", nil), func() { t.L.AlVerAdjunto(t.Mensaje, a) }).Con(ui.Fantasma, ui.TallaSM)
			ver.Rotulo = tr.T("reader.previewNamed", i18n.Vars{"name": nombreAdjunto(a.Adjunto)})
			f.acciones = append(f.acciones, ver)
		}
		if t.L.AlGuardarEnDrive != nil {
			drive := ui.NuevoBoton(tr.T("reader.saveToDrive", nil), func() { t.L.AlGuardarEnDrive(t.Mensaje, a) }).
				Con(ui.Fantasma, ui.TallaSM)
			drive.Inerte = t.L.Guardando[claveAdjunto(t.Mensaje.ID, a.Indice)]
			f.acciones = append(f.acciones, drive)
		}
		r.filasAdj = append(r.filasAdj, f)
	}
	return true
}

// montar arma la lista de objetos en el orden en que se pintan.
func (r *tarjetaRenderer) montar() {
	r.objetos = append(r.caja.Objetos(), r.fondoPlano, r.bordeArriba, r.bordeAbajo, r.velo, r.avatar, r.nombre, r.fecha, r.galon.Objeto())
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
	if r.fmto != nil {
		r.objetos = append(r.objetos, r.fmto.objetos()...)
	}
	r.objetos = append(r.objetos, r.botonCita, r.barraCita)
	for _, l := range r.citadas {
		r.objetos = append(r.objetos, l)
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
		r.objetos = append(r.objetos, f.enlace)
		for _, b := range f.acciones {
			r.objetos = append(r.objetos, b)
		}
	}
	r.objetos = append(r.objetos, r.pie)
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
