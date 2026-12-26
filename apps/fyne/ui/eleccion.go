// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// LadoEleccion es el `h-4 w-4` de la casilla y del radio: 1rem, 16 px.
var LadoEleccion = tema.Espacio(4)

// LadoEleccionDedo es el `pointer-coarse:h-6 pointer-coarse:w-6` de las casillas de las
// listas de Drive: 24 px con el dedo (ver Eleccion.LadoDedo).
var LadoEleccionDedo = tema.Espacio(6)

// HuecoEleccion es el `gap-2` entre el control y su etiqueta.
var HuecoEleccion = tema.Espacio(2)

// MedidaEleccion es lo que ocupa una casilla o un radio con su etiqueta: el cuadradito,
// el hueco y el rótulo, por la caja de línea de `text-base`.
//
// El alto NO es el del cuadradito: el `<label>` es un `inline-flex items-center
// text-base`, así que la fila mide lo que la caja de línea de su texto —19,25— y el
// cuadradito de 14 va centrado dentro. Medir 14 aquí deja las filas de un grupo de
// casillas más juntas que en la web.
func MedidaEleccion(etiqueta string) fyne.Size { return MedidaEleccionEn(etiqueta, tema.TextoBase) }

// MedidaEleccionEn es MedidaEleccion con la etiqueta en otro escalón.
func MedidaEleccionEn(etiqueta string, esc tema.Escalon) fyne.Size {
	ancho := LadoEleccion
	if etiqueta != "" {
		ancho += HuecoEleccion + Medir(etiqueta, esc, Normal).Width
	}
	return fyne.NewSize(ancho, max(LadoEleccion, esc.Linea))
}

// Eleccion es `Checkbox` y `Radio` de Form.tsx: el cuadradito de `h-4 w-4` con su
// etiqueta al lado, y se pulsa en cualquiera de los dos.
//
// El estado es de quien lo pinta, como en la web: al recibir AlCambiar, quien lo usa
// mueve su propio booleano —o elige esa fila, si es un radio—.
type Eleccion struct {
	widget.BaseWidget
	Etiqueta string
	Marcada  bool
	// Redondo es el radio de «una de varias». Sin él es una casilla.
	Redondo bool
	// Parcial es el tercer estado de una casilla: el `indeterminate` del DOM, que la
	// web pone por `ref` porque no es un atributo. Lo usa todo «seleccionar todo» con
	// una selección a medias —el explorador de Sytue Drive, la bandeja de Mail, la
	// lista de Contactos— y se pinta como el navegador: la caja sólida del acento con
	// una RAYA en vez del tic.
	//
	// Gana a Marcada, igual que en el DOM: un `<input>` con `indeterminate = true`
	// enseña la raya esté marcado o no. Al pulsar NO se consulta: quien lo use decide
	// si el clic marca todo o desmarca todo, que es una regla de la lista y no del
	// control.
	Parcial bool
	// SinEtiqueta pinta el control SOLO: la etiqueta se anuncia pero no se escribe. Es
	// el de marcar una fila de una lista, donde el texto ya está en la fila.
	SinEtiqueta bool
	// LadoDedo es lo que mide el cuadradito con el dedo cuando va solo (el
	// `pointer-coarse:h-6` de las listas de Drive, el `pointer-coarse:h-5` de Mail). Cero:
	// 16 siempre, que es lo que hace Form.tsx.
	LadoDedo float32
	// AnchoEtiqueta limita la etiqueta y permite repartirla en líneas. Cero conserva
	// la medida natural de las casillas existentes. Lo usa un formulario estrecho.
	AnchoEtiqueta float32
	// Escalon es el de la etiqueta. Cero es text-base; los radios de Rooms usan text-sm.
	Escalon tema.Escalon
	// Lado es el del cuadradito. Cero es LadoEleccion; la marca de una tarea de Notepads es 20.
	// Se pone al crearla: no cambia con ella ya pintada.
	Lado float32
	// Acento es el token del `accent-color` de la casilla marcada (vacío: `primary`).
	Acento string
	// Sobre es el token de lo que hay detrás de la casilla y su etiqueta, contra lo que se
	// componen al apagarse. Vacío es `surface` (ver `Boton.Sobre`).
	Sobre     string
	AlCambiar func(bool)

	inerte, enfocado, encima bool
	// fueraDelRecorrido es el `tabIndex={-1}` de la casilla de una fila que no es la del
	// cursor en una lista itinerante: se sigue pulsando, pero el tabulador se la salta.
	fueraDelRecorrido bool
	// SubeTeclas deja que las teclas y letras que la casilla no usa lleguen a la ventana
	// ([SubirTecla], [SubirRuna]), como un `keydown` del `<input>` sube al documento. Lo
	// pide quien cuelga atajos del lienzo y marca con esta casilla: en Drive se marca
	// con un clic en ella, el clic le da el foco, y sin esto Supr, F2 o Esc justo después
	// no llegaban a nadie. Opcional: subir las teclas de todas las casillas de la suite
	// cambiaría lo que hace cada pantalla que ya escucha el lienzo.
	SubeTeclas bool
}

var (
	_ fyne.Widget       = (*Eleccion)(nil)
	_ fyne.Tappable     = (*Eleccion)(nil)
	_ fyne.Focusable    = (*Eleccion)(nil)
	_ fyne.Accessible   = (*Eleccion)(nil)
	_ fyne.Disableable  = (*Eleccion)(nil)
	_ desktop.Hoverable = (*Eleccion)(nil)
)

// NuevaCasilla crea una casilla de verificación.
func NuevaCasilla(etiqueta string, alCambiar func(bool)) *Eleccion {
	e := &Eleccion{Etiqueta: etiqueta, AlCambiar: alCambiar}
	e.ExtendBaseWidget(e)
	return e
}

// NuevoRadio crea un radio: mismo control, redondo y para «una de varias».
func NuevoRadio(etiqueta string, alCambiar func(bool)) *Eleccion {
	e := NuevaCasilla(etiqueta, alCambiar)
	e.Redondo = true
	return e
}

// MinSize es la medida declarada.
func (e *Eleccion) MinSize() fyne.Size {
	e.ExtendBaseWidget(e)
	if e.SinEtiqueta {
		return e.medida("", tema.TextoBase)
	}
	if e.AnchoEtiqueta > 0 {
		w := min(Medir(e.Etiqueta, e.escalon(), Normal).Width, e.AnchoEtiqueta)
		ancho := e.lado() + HuecoEleccion + w
		return fyne.NewSize(ancho, e.AltoPara(ancho))
	}
	m := e.medida(e.Etiqueta, e.escalon())
	// Con el dedo, la etiqueta es el blanco: 44 de alto, como en Form.tsx.
	m.Height = sueloTactil(m.Height)
	return m
}

// lado es el del cuadradito: LadoDedo si va solo y se pulsa con el dedo, o el pedido, o el de
// serie.
func (e *Eleccion) lado() float32 {
	switch {
	case e.SinEtiqueta && e.LadoDedo > 0 && EsTactil():
		return e.LadoDedo
	case e.Lado > 0:
		return e.Lado
	}
	return LadoEleccion
}

// medida es MedidaEleccionEn con el lado de esta casilla.
func (e *Eleccion) medida(etiqueta string, esc tema.Escalon) fyne.Size {
	m := MedidaEleccionEn(etiqueta, esc)
	return fyne.NewSize(m.Width-LadoEleccion+e.lado(), max(m.Height, e.lado()))
}

// AltoPara conserva el reparto optativo de AnchoEtiqueta al ancho asignado,
// también cuando un formulario abierto cambia de tamaño.
func (e *Eleccion) AltoPara(ancho float32) float32 {
	if e.SinEtiqueta {
		return e.medida("", tema.TextoBase).Height
	}
	return sueloTactil(e.altoEtiqueta(ancho))
}

// envuelveEn indica si la etiqueta debe repartirse en varias líneas para `ancho`.
func (e *Eleccion) envuelveEn(ancho float32) bool {
	if e.SinEtiqueta || e.Etiqueta == "" {
		return false
	}
	if e.AnchoEtiqueta > 0 {
		return true
	}
	return ancho > 0 && ancho+0.5 < e.medida(e.Etiqueta, e.escalon()).Width
}

// altoEtiqueta es el alto de la etiqueta repartida a ese ancho.
func (e *Eleccion) altoEtiqueta(ancho float32) float32 {
	if e.SinEtiqueta {
		return e.medida("", tema.TextoBase).Height
	}
	if !e.envuelveEn(ancho) {
		return e.medida(e.Etiqueta, e.escalon()).Height
	}
	disp := ancho - e.lado() - HuecoEleccion
	if e.AnchoEtiqueta > 0 {
		disp = min(e.AnchoEtiqueta, disp)
	}
	w := max(disp, 1)
	return max(e.lado(), float32(len(Repartir(e.Etiqueta, e.escalon(), Normal, w)))*e.escalon().Linea)
}

// escalon es el de la etiqueta: el pedido, o `text-base`.
func (e *Eleccion) escalon() tema.Escalon {
	if e.Escalon.Tam == 0 {
		return tema.TextoBase
	}
	return e.Escalon
}

// Tapped marca o desmarca. Un radio ya marcado NO se desmarca al pulsarlo, igual que
// `<input type="radio">`: para eso está el grupo.
func (e *Eleccion) Tapped(*fyne.PointEvent) {
	if e.inerte {
		return
	}
	if c := fyne.CurrentApp().Driver().CanvasForObject(e); c != nil {
		enfocar(c, e)
	}
	if e.Redondo && e.Marcada {
		return
	}
	e.Marcada = !e.Marcada
	e.Refresh()
	if e.AlCambiar != nil {
		e.AlCambiar(e.Marcada)
	}
}

// Disable y Enable son `disabled`: al 50 % de opacidad y sin responder.
func (e *Eleccion) Disable() { e.inerte = true; e.Refresh() }

// Enable lo devuelve a la vida.
func (e *Eleccion) Enable() { e.inerte = false; e.Refresh() }

// Disabled dice si está fuera del recorrido del tabulador, por inerte o por apartada.
func (e *Eleccion) Disabled() bool { return e.inerte || e.fueraDelRecorrido }

// EnElRecorrido pone o quita la casilla del recorrido del tabulador SIN atenuarla ni
// dejarla sin respuesta, como `Boton.EnElRecorrido`. Disable no sirve para eso: la pinta
// al 50 % y no se deja marcar.
func (e *Eleccion) EnElRecorrido(si bool) { e.fueraDelRecorrido = !si }

// FocusGained enciende el aro.
func (e *Eleccion) FocusGained() { e.enfocado = true; e.Refresh() }

// FocusLost lo apaga.
func (e *Eleccion) FocusLost() { e.enfocado = false; e.Refresh() }

// TypedRune marca con la barra espaciadora, como el control nativo.
func (e *Eleccion) TypedRune(r rune) {
	if r == ' ' {
		e.Tapped(nil)
		return
	}
	if e.SubeTeclas {
		SubirRuna(lienzoDe(e), r)
	}
}

// TypedKey no atiende ninguna otra tecla: el recorrido de un grupo de radios con las
// flechas lo lleva quien monta el grupo, que es el único que sabe cuáles son hermanos.
// Con SubeTeclas, lo que no es Escape de una capa sigue hacia la ventana.
func (e *Eleccion) TypedKey(k *fyne.KeyEvent) {
	if !SubirEscape(e, k) && e.SubeTeclas {
		SubirTecla(lienzoDe(e), k)
	}
}

// AccessibilityLabel es el rótulo que anuncia el lector de pantalla. Con SinEtiqueta el
// texto no se escribe pero SÍ se anuncia: por eso el campo sigue estando.
func (e *Eleccion) AccessibilityLabel() string { return e.Etiqueta }

// AccessibilityRole es «button».
//
// Fyne 2.8 solo conoce cuatro roles —button, container, link y text—, así que no hay
// forma de distinguir una casilla de un radio para el lector de pantalla, ni de
// anunciar si está marcada. Es un techo del toolkit: se cierra el día que Fyne amplíe
// `AccessibleRole`, y hasta entonces el rótulo es lo único que llega.
func (e *Eleccion) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

// CreateRenderer compone el cuadradito, su marca y la etiqueta.
func (e *Eleccion) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &eleccionRenderer{
		e: e,
		// El aro sigue la FORMA de la pieza: una esquina de 2 + 2 en la casilla y un círculo
		// de 18 en el radio, como el `<span class="sytue-focus-ring-choice">` que lo lleva en
		// la web (Form.tsx). Va relleno y detrás: la pieza es opaca y le tapa el centro, así
		// que por dentro no asoma nada, sea cual sea el fondo de debajo.
		aro:   NuevoAro(radioPieza(e.lado(), e.Redondo), SinHueco, v),
		pieza: NuevaPiezaCasilla(e.lado(), e.Redondo, false, v),
	}
	r.objetos = r.aro.Antes(r.pieza.Objetos()...)
	if !e.SinEtiqueta {
		t := TintasDe(e, v)
		r.texto = Texto(e.Etiqueta, e.escalon(), Normal, atenuar(t.Color("text"), e.inerte, t.Fondo(e.Sobre)))
		r.parrafo = NuevoParrafo(e.Etiqueta, e.escalon(), Normal, "text", v)
		r.objetos = append(r.objetos, r.texto, r.parrafo)
	}
	r.Refresh()
	return r
}

// MouseIn y MouseOut son el `:hover` del `<input>`, que en la web también se enciende al pasar
// por la ETIQUETA: un `<label>` con `:hover` se lo pasa a su control.
func (e *Eleccion) MouseIn(*desktop.MouseEvent) { e.encima = true; e.Refresh() }

// MouseMoved no cambia nada.
func (e *Eleccion) MouseMoved(*desktop.MouseEvent) {}

// MouseOut apaga el `:hover`.
func (e *Eleccion) MouseOut() { e.encima = false; e.Refresh() }

// MoverCaja pone una Caja ya dimensionada en otra posición.
//
// `Caja.Redimensionar` la deja siempre en el origen, que es lo que necesita un control
// cuya caja ocupa el widget entero. Una casilla no: su cuadradito va CENTRADO en la
// caja de línea de la etiqueta, así que hay que moverla. Se recolocan los dos
// rectángulos desde cero en cada llamada —y no con un desplazamiento relativo—, porque
// Layout se ejecuta en cada redimensión y un incremento se acumularía.
//
// La caja recuerda la posición: con trazo, el filete va a medio píxel hacia dentro de
// `p` como lo pone Redimensionar en el origen, y un Pintar posterior no lo devuelve allí.
func MoverCaja(c *Caja, p fyne.Position, tam fyne.Size) {
	c.origen = p
	c.colocar(tam)
}

// eleccionRenderer lleva la pieza de Chromium (PiezaCasilla), que tiene SIEMPRE sus tres
// marcas —el tic, la raya y el punto— y enseña la que toca: meterlas y sacarlas de
// `Objects()` según el estado deja un objeto sin colocar el primer fotograma.
type eleccionRenderer struct {
	e       *Eleccion
	aro     *Aro
	pieza   *PiezaCasilla
	texto   *canvas.Text
	parrafo *Parrafo
	objetos []fyne.CanvasObject
}

func (r *eleccionRenderer) MinSize() fyne.Size           { return r.e.MinSize() }
func (r *eleccionRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *eleccionRenderer) Destroy()                     {}

func (r *eleccionRenderer) Layout(t fyne.Size) {
	// El cuadradito va con la PRIMERA línea de la etiqueta (filaDeControl): con una sola
	// es lo mismo que centrarlo en ella.
	linea, lado := r.e.escalon().Linea, r.e.lado()
	envuelve := r.e.envuelveEn(t.Width)
	w, alto := float32(0), linea
	if r.parrafo != nil && envuelve {
		disp := t.Width - lado - HuecoEleccion
		if r.e.AnchoEtiqueta > 0 {
			disp = min(disp, r.e.AnchoEtiqueta)
		}
		w = max(disp, 1)
		r.parrafo.Ancho = w
		alto = AltoParrafo(r.parrafo, w)
	}
	yControl, yTexto := filaDeControl(t.Height, lado, linea, alto)
	xControl := float32(0)
	if r.texto == nil { // sin etiqueta no hay renglón: centrado también si la caja táctil es mayor
		xControl = max((t.Width-lado)/2, 0)
		yControl = (t.Height - lado) / 2
	}
	pos := fyne.NewPos(xControl, yControl)
	r.pieza.Colocar(pos)
	r.aro.ColocarEn(pos, fyne.NewSize(lado, lado))
	if r.parrafo != nil {
		ver(r.parrafo, envuelve)
		if envuelve {
			r.parrafo.Move(fyne.NewPos(lado+HuecoEleccion, yTexto))
			r.parrafo.Resize(fyne.NewSize(w, alto))
		}
	}
	if r.texto != nil {
		ver(r.texto, !envuelve)
		if !envuelve {
			ColocarTexto(r.texto, r.e.escalon(), lado+HuecoEleccion, yTexto)
		}
	}
}

// filaDeControl es dónde caen un control y su etiqueta dentro de un hueco de `alto`: el
// control con la PRIMERA línea de la etiqueta, y el conjunto centrado en el hueco. Es la
// rejilla de `CON_ETIQUETA` con los márgenes de `PRIMERA_LINEA` en Form.tsx
// (`content-center`, `items-start` y `mt-[max(0px, …)]`).
//
// `lado` es el alto del control (16 la casilla y el radio, 20 el carril del conmutador),
// `linea` la caja de línea de la etiqueta y `texto` el alto de la etiqueta entera: una
// línea, o las que se repartan.
//
// Hasta el 2026-11-29 el control iba centrado en el bloque entero: con una etiqueta de
// tres líneas —cualquier «Acepto las condiciones…» en un teléfono— flotaba frente a la
// segunda, y en una lista de casillas largas no se sabía a qué renglón acompañaba cada
// una. Con una línea no cambia nada: medio renglón menos medio control es justo el
// centrado de antes. Y si el control es más alto que el renglón (el carril con
// `text-xs`), quien baja es el texto.
func filaDeControl(alto, lado, linea, texto float32) (yControl, yTexto float32) {
	margenControl := max((linea-lado)/2, 0)
	margenTexto := max((lado-linea)/2, 0)
	fila := max(texto+margenTexto, lado+margenControl)
	arriba := (alto - fila) / 2
	return arriba + margenControl, arriba + margenTexto
}

func (r *eleccionRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	// Dentro de una caja con roles (ConRoles) la etiqueta y lo de detrás son los de la caja;
	// la casilla sigue siendo la nativa del tema, como en Chromium.
	t := TintasDe(r.e, v)
	r.pieza.PintarCon(EstadoCasilla{Marcada: r.e.Marcada, Parcial: r.e.Parcial, Encima: r.e.encima && !r.e.inerte, Inerte: r.e.inerte, Acento: r.e.Acento, Sobre: r.e.Sobre}, t)
	r.aro.Pintar(v)
	r.aro.Ver(r.e.enfocado)
	envuelve := r.e.envuelveEn(r.e.Size().Width)
	if r.texto != nil {
		r.texto.Text = r.e.Etiqueta
		r.texto.Color = atenuar(t.Color("text"), r.e.inerte, t.Fondo(r.e.Sobre))
		r.texto.Refresh()
		ver(r.texto, !envuelve)
	}
	if r.parrafo != nil {
		r.parrafo.Texto, r.parrafo.Escalon = r.e.Etiqueta, r.e.escalon()
		r.parrafo.Tinta = atenuar(t.Color("text"), r.e.inerte, t.Fondo(r.e.Sobre))
		r.parrafo.Ancho = r.e.AnchoEtiqueta
		r.parrafo.Refresh()
		ver(r.parrafo, envuelve)
	}
	r.Layout(r.e.Size())
}

// ver enseña o esconde un objeto. Fyne no trae un `SetVisible`.
func ver(o fyne.CanvasObject, visible bool) {
	if visible {
		o.Show()
		return
	}
	o.Hide()
}
