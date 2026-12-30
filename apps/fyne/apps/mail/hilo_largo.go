// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Un hilo largo
//
// Se abre por lo primero sin leer y no por arriba, que en un hilo de treinta mensajes era lo
// de hace un mes; y los leídos de en medio esperan tras un botón.

const (
	// hiloLargo es desde cuántos mensajes se pliegan los de en medio.
	hiloLargo = 6
	// minimoOculto: esconder uno o dos detrás de un botón no ahorra nada.
	minimoOculto = 3
)

// DondeAbrir es el mensaje por el que se abre un hilo, contando del más antiguo al más
// reciente: el primero sin leer o, leídos todos, el último.
//
// Casos con la web en testdata/mensajes-intermedios.json.
func DondeAbrir(leidos []bool) int {
	if i := slices.Index(leidos, false); i >= 0 {
		return i
	}
	return max(len(leidos)-1, 0)
}

// Intermedios es el primer tramo de tres o más mensajes leídos seguidos entre el primero y
// los dos últimos de un hilo largo, con sus dos extremos incluidos.
func Intermedios(leidos []bool) (desde, hasta int, hay bool) {
	if len(leidos) < hiloLargo {
		return 0, 0, false
	}
	inicio := 1
	for i := 1; i <= len(leidos)-2; i++ {
		if i < len(leidos)-2 && leidos[i] {
			continue
		}
		if i-inicio >= minimoOculto {
			return inicio, i - 1, true
		}
		inicio = i + 1
	}
	return 0, 0, false
}

// anclaHilo es un punto del hilo: un mensaje y cuánto se ha bajado desde su principio.
type anclaHilo struct {
	id    string
	resto float32
}

// montarHilo pone las tarjetas del hilo en orden de LECTURA (antiguo → reciente), con el
// último y los no leídos desplegados. Con el mismo hilo —ha llegado entero, o un mensaje
// nuevo— las que ya estaban se quedan como estaban, y el sitio por el que se iba también.
func (r *lectorRenderer) montarHilo(c Conversacion) {
	mismo := r.hiloID == c.HiloID
	antes := map[string]*TarjetaMensaje{}
	if mismo {
		for _, t := range r.todas {
			antes[t.Mensaje.ID] = t
		}
		if r.tocado {
			r.ancla = r.dondeVoy()
		}
	} else {
		r.tocado, r.medioVisto, r.ancla = false, false, anclaHilo{}
		r.x.verDestino("") // el enlace que lo decía era del que se va
	}
	r.hiloID, r.nHilo, r.todas = c.HiloID, len(c.Mensajes), nil
	leidos := make([]bool, 0, len(c.Mensajes))
	for i, m := range slices.Backward(c.Mensajes) {
		leido := m.Leido && !r.x.SinLeerAlAbrir[m.ID]
		leidos = append(leidos, leido)
		t := antes[m.ID]
		if t == nil {
			t = nuevaTarjetaMensaje(r.x, m, i == 0 || !leido)
		}
		t.Mensaje, t.EsUltimo = m, i == 0 && !r.x.SoloLectura
		t.Expandida = t.Expandida || i == 0
		r.todas = append(r.todas, t)
	}
	r.destino = ""
	if len(r.todas) > 1 {
		r.destino = r.todas[DondeAbrir(leidos)].Mensaje.ID
	}
	r.ocultos = map[string]bool{}
	if desde, hasta, hay := Intermedios(leidos); hay && !r.medioVisto {
		for _, t := range r.todas[desde : hasta+1] {
			// Una que la persona ha abierto no se le esconde.
			r.ocultos[t.Mensaje.ID] = !t.Expandida
		}
	}
	if len(c.Mensajes) > 0 {
		r.rapida.poner(c.HiloID, c.Mensajes[0])
	}
	r.ponerPila()
	if !r.tocado {
		r.desplaza.ScrollToTop()
	}
}

// ponerPila lleva a la pila lo que se ve: la fila de «Expandir todo», las tarjetas y, en el
// sitio de las de en medio, su botón.
func (r *lectorRenderer) ponerPila() {
	r.pila.Objects, r.medio = nil, nil
	if len(r.todas) > 1 {
		r.pila.Add(r.filaPlegar)
	}
	cuantos := 0
	for _, oculto := range r.ocultos {
		if oculto {
			cuantos++
		}
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	for i, t := range r.todas {
		if i > 0 && (!r.ocultos[t.Mensaje.ID] || r.medio == nil) {
			r.pila.Add(nuevoConector(v))
		}
		if !r.ocultos[t.Mensaje.ID] {
			r.pila.Add(t)
			continue
		}
		if r.medio == nil {
			r.medio = ui.NuevoBoton(r.x.T.T("reader.showHidden", i18n.Vars{"count": cuantos}), func() {
				r.tocado = true
				r.mostrarMedio()
				r.x.Refresh()
			}).Con(ui.Secundario, ui.TallaSM)
			r.medio.IconoDetras, r.medio.TamIcono = iconos.ChevronAbajo, TallaGlifoLector
			r.pila.Add(r.medio)
		}
	}
	if r.x.hayRapida() {
		r.pila.Add(r.rapida)
	}
}

// mostrarMedio enseña los mensajes de en medio; ya no se vuelven a esconder en este hilo.
func (r *lectorRenderer) mostrarMedio() {
	if r.medio == nil {
		return
	}
	r.ocultos, r.medioVisto = nil, true
	r.ponerPila()
}

// dondeVoy es el mensaje que hay arriba de lo visible.
func (r *lectorRenderer) dondeVoy() anclaHilo {
	y := r.desplaza.Offset.Y
	for _, o := range r.pila.Objects {
		if t, es := o.(*TarjetaMensaje); es && t.Position().Y+t.Size().Height > y {
			return anclaHilo{t.Mensaje.ID, y - t.Position().Y}
		}
	}
	return anclaHilo{}
}

// traer desplaza lo justo para que se vea lo que ha cogido el foco dentro de una tarjeta: su
// cabecera o un enlace, que empiezan en `desde` y ocupan `mide`.
func (r *lectorRenderer) traer(t *TarjetaMensaje, desde, mide float32) {
	arriba, alto := t.Position().Y+desde, r.desplaza.Size().Height
	y := r.desplaza.Offset.Y
	switch {
	case arriba < y || mide > alto-2*aireDestino:
		y = arriba - aireDestino
	case arriba+mide > y+alto:
		y = arriba + mide - alto + aireDestino
	default:
		return
	}
	r.tocado = true // desde aquí, el hilo ya no se coloca solo
	r.desplaza.ScrollToOffset(fyne.NewPos(0, max(y, 0)))
}

// aireDestino es el aire que `ponerArriba` deja encima del mensaje por el que se abre.
const aireDestino float32 = 8

// colocarDestino desplaza el hilo a donde toca: al ancla, una vez, o al mensaje por el que se
// abre mientras la persona no se haya movido, porque al llegar el cuerpo de los de encima
// este baja.
func (r *lectorRenderer) colocarDestino() {
	a := r.ancla
	r.ancla = anclaHilo{}
	if a.id == "" {
		if r.tocado || r.destino == "" {
			return
		}
		a = anclaHilo{r.destino, -aireDestino}
		if !r.hilo.plana {
			a.resto -= altoConector // `ponerArriba` mide desde el conector del mensaje
		}
		if r.destino == r.todas[0].Mensaje.ID {
			a.resto = -r.desplaza.Content.MinSize().Height // el primero: arriba del todo
		}
	}
	for _, t := range r.todas {
		if t.Mensaje.ID != a.id || r.ocultos[a.id] {
			continue
		}
		tope := max(r.desplaza.Content.MinSize().Height-r.desplaza.Size().Height, 0)
		if y := min(max(t.Position().Y+a.resto, 0), tope); y != r.desplaza.Offset.Y {
			r.desplaza.Refresh() // el contenido ya mide otra cosa: sin esto se recorta
			r.desplaza.ScrollToOffset(fyne.NewPos(0, y))
		}
		return
	}
}

// IrAlMensaje despliega un mensaje del hilo, esté donde esté, y lo trae arriba. Dice si estaba.
func (x *Lector) IrAlMensaje(id string) bool {
	r := x.r
	if r == nil {
		return false
	}
	i := slices.IndexFunc(r.todas, func(t *TarjetaMensaje) bool { return t.Mensaje.ID == id })
	if i < 0 {
		return false
	}
	if r.ocultos[id] {
		r.mostrarMedio()
	}
	if t := r.todas[i]; !t.Expandida {
		t.Expandida = true
		if x.AlDesplegar != nil {
			x.AlDesplegar(id)
		}
	}
	r.tocado, r.ancla = true, anclaHilo{id, -r.hilo.hueco}
	x.Refresh()
	return true
}

// ponerTamano cambia el tamaño del cuerpo de los mensajes sin perder por dónde se iba.
func (x *Lector) ponerTamano(n int) {
	x.Tamano = n
	if r := x.r; r != nil && x.abierto() {
		if a := r.dondeVoy(); a.id != "" && r.tocado {
			// La misma fracción del mensaje: al crecer, lo leído queda más abajo.
			i := slices.IndexFunc(r.todas, func(t *TarjetaMensaje) bool { return t.Mensaje.ID == a.id })
			t := r.todas[i]
			parte := a.resto / max(t.Size().Height, 1)
			t.Refresh()
			r.ancla = anclaHilo{a.id, parte * MedidaTarjeta(t, t.ancho)}
		}
	}
	x.Refresh()
}

func (x *Lector) esElUltimo(id string) bool {
	ms := x.Conversacion.Mensajes
	return len(ms) > 0 && ms[0].ID == id
}
