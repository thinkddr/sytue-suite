// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// ExtrasFila es lo que las filas del canal y las del hilo comparten y no viaja en el
// mensaje: los canales de quien mira, sus emoji de costumbre, qué mensajes largos ha
// desplegado, cuáles esperan a borrarse y cuáles está eligiendo. Es UNO para las dos
// listas; nil, ninguna de esas cosas.
type ExtrasFila struct {
	// Canales son los nombres que un `#canal` puede enlazar, y AlCanal abre el suyo.
	Canales []string
	AlCanal func(nombre string)
	// AlPersona abre la ficha del autor bajo el avatar o el nombre pulsado
	// (tarjetapersona.go); nil, ni uno ni otro se pulsan.
	AlPersona func(a Autor, disparador fyne.CanvasObject)
	// Recientes son sus emoji, el último usado primero.
	Recientes []string
	// Borrandose dice si un mensaje espera su plazo para borrarse, y AlDeshacer lo salva.
	Borrandose func(id string) bool
	AlDeshacer func(id string)
	// AlReintentar vuelve a mandar un mensaje que no salió y AlDescartar lo quita.
	AlReintentar, AlDescartar func(Mensaje)
	// AlMostrar enseña el mensaje plegado de una persona bloqueada.
	AlMostrar func(Mensaje)
	// Eligiendo es que se están seleccionando mensajes del canal; Elegidos, los que van, y
	// AlElegir mete o saca uno.
	Eligiendo bool
	Elegidos  map[string]bool
	AlElegir  func(Mensaje)

	desplegados map[string]bool
}

func (x *ExtrasFila) borrandose(id string) bool {
	return x != nil && id != "" && x.Borrandose != nil && x.Borrandose(id)
}

func (x *ExtrasFila) desplegado(id string) bool { return x != nil && x.desplegados[id] }

func (x *ExtrasFila) alternarDesplegado(id string) {
	if x.desplegados == nil {
		x.desplegados = map[string]bool{}
	}
	x.desplegados[id] = !x.desplegados[id]
}

// rasgos es lo que de aquí decide cómo se construye CUALQUIER fila: la lista de canales y
// las cuatro reacciones de la barra. Lo de cada mensaje va aparte.
func (x *ExtrasFila) rasgos() (canales, rapidas string, eligiendo bool) {
	if x == nil {
		return "", "", false
	}
	return strings.Join(x.Canales, "\x00"), strings.Join(Rapidas(x.Recientes), ""), x.Eligiendo
}

// enEspera es lo que se ve de un mensaje mientras corre su plazo: que se VA a borrar —no
// que se ha borrado—, sin nada de lo que decía ni con qué pulsarlo.
func enEspera(t *i18n.Translator, m Mensaje) Mensaje {
	return Mensaje{
		ID: m.ID, CanalID: m.CanalID, Autor: m.Autor, Creado: m.Creado, Mio: m.Mio,
		Cuerpo: "_" + t.T("message.deleting", nil) + "_",
	}
}

// ---- En la fila ----

// texto es lo que se enseña del cuerpo: entero, o su principio si es largo y no se ha
// desplegado. Se calcula una vez: la fila lo mide varias veces por reparto.
func (f *FilaMensaje) texto() string {
	if !f.textoHecho {
		f.textoHecho = true
		f.corto = CuerpoPlegado(f.Mensaje.Cuerpo)
	}
	if f.corto == "" || f.Extras == nil || f.Extras.desplegado(f.Mensaje.ID) {
		return f.Mensaje.Cuerpo
	}
	return f.corto
}

// maquetado es su texto repartido al ancho de la fila.
func (f *FilaMensaje) maquetado(ancho float32) *maquetador {
	return maquetadorDe(f.texto(), f.Mensaje.Autor.Nombre, f.Mensaje.Menciones, f.canales(), f.cabe(ancho))
}

func (f *FilaMensaje) canales() []string {
	if f.Extras == nil {
		return nil
	}
	return f.Extras.Canales
}

// montarEnlaceCuerpo pone lo que se puede pulsar justo debajo del texto: «Ver más» en uno
// largo, «Deshacer» en el que espera a borrarse o «Mostrar» en el de alguien bloqueado.
func (f *FilaMensaje) montarEnlaceCuerpo() {
	if f.Extras == nil || f.Editando {
		return
	}
	var rotulo string
	al := f.alternarDespliegue
	switch {
	case f.borrandose:
		rotulo, al = f.T.T("message.undo", nil), func() { f.Extras.AlDeshacer(f.Mensaje.ID) }
	case f.Mensaje.Plegado && f.Extras.AlMostrar != nil:
		rotulo, al = f.T.T("block.show", nil), func() { f.Extras.AlMostrar(f.Mensaje) }
	case f.texto() != "" && f.corto != "":
		rotulo = f.rotuloDespliegue()
	default:
		return
	}
	f.enlaceCuerpo = &enlaceDeFila{alEncima: f.hijoEncima}
	f.enlaceCuerpo.preparar(rotulo, tema.TextoSM, ui.Medio, al)
	f.enlaceCuerpo.Sangria = tema.Espacio(1)
	f.objetos = append(f.objetos, f.enlaceCuerpo)
}

func (f *FilaMensaje) rotuloDespliegue() string {
	if f.Extras.desplegado(f.Mensaje.ID) {
		return f.T.T("message.showLess", nil)
	}
	return f.T.T("message.showMore", nil)
}

// alternarDespliegue cambia el texto en su sitio, sin rehacer la fila: así el foco se queda
// en el enlace que se acaba de pulsar.
func (f *FilaMensaje) alternarDespliegue() {
	f.Extras.alternarDesplegado(f.Mensaje.ID)
	f.ponerDespliegue()
	if f.AlDesplegar != nil {
		f.AlDesplegar()
	}
}

// ponerDespliegue pone el texto y el rótulo de como esté ahora.
func (f *FilaMensaje) ponerDespliegue() {
	if f.enlaceCuerpo == nil || f.borrandose || f.Mensaje.Plegado || f.enlaceCuerpo.Texto == f.rotuloDespliegue() {
		return
	}
	f.enlaceCuerpo.Texto, f.enlaceCuerpo.Nombre = f.rotuloDespliegue(), f.rotuloDespliegue()
	f.enlaceCuerpo.Refresh()
	f.cuerpo.Cuerpo = f.texto()
	f.cuerpo.Refresh()
}

// altoEnlaceCuerpo es lo que ocupa ese renglón, con el suelo del dedo; cero, no hay.
func (f *FilaMensaje) altoEnlaceCuerpo() float32 {
	if f.enlaceCuerpo == nil {
		return 0
	}
	return ui.SueloTactil(ui.MedidaEnlace(&f.enlaceCuerpo.Enlace).Height)
}

// eligible dice si el mensaje se puede elegir: lo que aún no ha salido, o va a borrarse, no.
func (f *FilaMensaje) eligible() bool {
	return f.eligiendo() && f.Mensaje.ID != "" && !f.Mensaje.Enviando && !f.Mensaje.Fallido && !f.borrandose
}

func (f *FilaMensaje) eligiendo() bool { return f.Extras != nil && f.Extras.Eligiendo && !f.EnHilo }

// montarCasilla pone la de elegir en el sitio del avatar.
func (f *FilaMensaje) montarCasilla() {
	if !f.eligible() {
		return
	}
	f.casilla = ui.NuevaCasilla(f.T.T("select.toggle", i18n.Vars{"name": f.Mensaje.Autor.Nombre}),
		func(bool) { f.Extras.AlElegir(f.Mensaje) })
	f.casilla.SinEtiqueta, f.casilla.SubeTeclas = true, true
	f.casilla.Marcada = f.Extras.Elegidos[f.Mensaje.ID]
	f.objetos = append(f.objetos, f.casilla)
}

// ponerElegida la marca o la desmarca sin rehacer la fila, que perdería el foco.
func (f *FilaMensaje) ponerElegida() {
	if f.casilla == nil {
		return
	}
	if si := f.Extras.Elegidos[f.Mensaje.ID]; f.casilla.Marcada != si {
		f.casilla.Marcada = si
		f.casilla.Refresh()
	}
	f.pintarHover()
}

func (f *FilaMensaje) elegida() bool { return f.casilla != nil && f.casilla.Marcada }

// ---- En el historial ----

// trasDesplegar recoloca la lista con la fila donde estaba. Desplegar crece hacia abajo;
// al recoger, si su principio quedaba por encima de la vista, se vuelve a él: si no, se
// acabaría leyendo otra cosa.
func (h *Historial) trasDesplegar(f *FilaMensaje) {
	s, ok := h.cuerpo.(*container.Scroll)
	if !ok {
		return
	}
	y := s.Offset.Y
	h.recolocar()
	if !f.Extras.desplegado(f.Mensaje.ID) {
		y = min(y, f.Position().Y)
	}
	s.ScrollToOffset(fyne.NewPos(0, max(0, min(y, s.Content.Size().Height-s.Size().Height))))
}

// ---- El enlace dentro de una fila ----

// enlaceDeFila es un `ui.Enlace` que avisa a su fila de que el puntero sigue sobre ella:
// Fyne solo da el `hover` al objeto de más arriba, y sin esto la barra de acciones se
// escondería al pasar por el enlace.
type enlaceDeFila struct {
	ui.Enlace

	alEncima func(bool)
}

func (e *enlaceDeFila) preparar(texto string, esc tema.Escalon, p ui.Peso, al func()) {
	e.Texto, e.Nombre, e.Escalon, e.Peso, e.Token = texto, texto, esc, p, "primary-text"
	e.Boton, e.AlPulsar = true, al
	e.ExtendBaseWidget(e)
}

func (e *enlaceDeFila) MouseIn(ev *desktop.MouseEvent) {
	e.Enlace.MouseIn(ev)
	if e.alEncima != nil {
		e.alEncima(true)
	}
}

func (e *enlaceDeFila) MouseOut() {
	e.Enlace.MouseOut()
	if e.alEncima != nil {
		e.alEncima(false)
	}
}
