// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"reflect"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// # Filas que se reutilizan
//
// El historial se repinta con cada mensaje que llega, cada reacción y cada cambio de un
// hilo, y rehacía todas las filas aunque solo hubiera cambiado una. MEDIDO el
// 2026-12-05 (BenchmarkRoomsMensajeNuevo): 21 ms con 200 mensajes en escritorio, más de
// un fotograma, y casi todo era crear y maquetar filas que ya estaban.
//
// Ahora una fila de mensaje pasa tal cual al pintado siguiente si no ha cambiado nada
// de lo que decide cómo se ve (claveFila): el mensaje entero, si va agrupada o
// resaltada, si la conversación va cifrada, qué acciones tiene, el idioma, el tema y lo
// elegido en vigor, y lo que depende de la hora («Última respuesta hace 5 min», «Fuera
// de plazo»). Si cambia algo, se rehace como siempre. La que se edita se rehace siempre:
// lleva su borrador (montarEdicion).
//
// Lo que llega aparte y la fila pinta al construirse —la miniatura de un adjunto, la
// vista previa de un enlace— lo dice quien lo trae con RehacerFilas, antes de repintar.
// Los separadores, las llamadas y el inicio del canal se siguen rehaciendo: son pocos.
//
// Que da lo mismo que rehacerlas todas lo vigila TestLasFilasGuardadasPintanComoNuevas,
// que compara píxel a píxel con un historial recién hecho.

// rasgosFila es lo que decide una fila, menos el mensaje: se compara con ==.
type rasgosFila struct {
	agrupada, resaltada, cifrado bool
	// acciones dice qué acciones del historial había (AlReaccionar, AlAbrirHilo, Menu,
	// AlEmojis, AlAcusar, AlVotar, AdjuntosDe, EnlacesDe): la fila monta sus botones
	// según las que hay.
	acciones        [8]bool
	t               *i18n.Translator
	locale          i18n.Locale
	variante        tema.Variante
	huella          tokens.Huella
	ultimaRespuesta string
	fueraDePlazo    bool
	// canales, rapidas y eligiendo son de ExtrasFila; borrandose, de este mensaje. Que un
	// texto largo esté desplegado o el mensaje elegido NO va aquí: se cambia en la fila.
	canales, rapidas      string
	eligiendo, borrandose bool
}

// claveFila es todo lo que decide cómo se ve la fila de un mensaje.
type claveFila struct {
	rasgos  rasgosFila
	mensaje Mensaje
}

func (c claveFila) igual(o claveFila) bool {
	return c.rasgos == o.rasgos && reflect.DeepEqual(c.mensaje, o.mensaje)
}

// filaGuardada es una fila ya hecha con la clave con que se hizo.
type filaGuardada struct {
	clave claveFila
	fila  *FilaMensaje
}

// rasgosComunes son los rasgos que no dependen del mensaje, una vez por pintado.
func (h *Historial) rasgosComunes() rasgosFila {
	canales, rapidas, eligiendo := h.Extras.rasgos()
	return rasgosFila{
		canales: canales, rapidas: rapidas, eligiendo: eligiendo,
		cifrado: h.Cifrado != nil && h.Cifrado(),
		acciones: [8]bool{
			h.AlReaccionar != nil, h.AlAbrirHilo != nil, h.Menu != nil, h.AlEmojis != nil,
			h.AlAcusar != nil, h.AlVotar != nil, h.AdjuntosDe != nil, h.EnlacesDe != nil,
		},
		t: h.T, locale: h.Locale,
		variante: tema.De(fyne.CurrentApp().Settings().ThemeVariant()),
		huella:   tokens.HuellaEnVigor(),
	}
}

// filaDe da la fila del mensaje m: la del pintado anterior (antes) si nada de lo que la
// decide ha cambiado, o una nueva. La guarda para el siguiente salvo que se esté editando.
func (h *Historial) filaDe(m Mensaje, agrupada bool, comun rasgosFila, ahora time.Time, antes map[string]filaGuardada) *FilaMensaje {
	seBorra := h.Extras.borrandose(m.ID)
	if seBorra {
		m = enEspera(h.T, m)
	}
	clave := claveFila{rasgos: comun, mensaje: m}
	clave.rasgos.borrandose = seBorra
	clave.rasgos.agrupada = agrupada
	clave.rasgos.resaltada = m.ID != "" && m.ID == h.Resaltado
	clave.rasgos.ultimaRespuesta = rotuloUltimaRespuestaDe(h.T, h.Locale, m)
	clave.rasgos.fueraDePlazo = m.Tarjeta != nil && m.Tarjeta.FueraDePlazo(ahora)
	editando := m.ID != "" && m.ID == h.EditandoID
	// Sin ID o con el ID repetido en este pintado, la fila no se puede buscar por él: una
	// misma fila no puede ir dos veces en la lista.
	_, repetido := h.guardadas[m.ID]
	guardar := m.ID != "" && !editando && !repetido
	if g, ok := antes[m.ID]; ok && guardar && g.clave.igual(clave) {
		h.cablear(g.fila)
		g.fila.ponerElegida()
		g.fila.ponerDespliegue()
		h.guardadas[m.ID] = g
		return g.fila
	}
	f := NuevaFilaMensaje(h.T, h.Locale, m, agrupada, h.AlReaccionar)
	h.cablear(f)
	f.borrandose = seBorra
	f.Cifrado = comun.cifrado
	f.Resaltada = clave.rasgos.resaltada
	f.tocado = m.ID != "" && m.ID == h.tocadoID
	if editando {
		f.Editando, f.AlGuardarEdicion, f.AlCancelarEdicion = true, h.AlGuardarEdicion, h.AlCancelarEdicion
		f.borradorEdicion = h.borrador
	}
	if guardar {
		h.guardadas[m.ID] = filaGuardada{clave, f}
	}
	return f
}

// cablear le da a la fila las acciones del historial. Que haya o no cada una va en la
// clave; las funciones se vuelven a poner porque la fila las lee al usarlas.
func (h *Historial) cablear(f *FilaMensaje) {
	f.AlReaccionar, f.AlCambiarAlto = h.AlReaccionar, h.recolocar
	f.AlAbrirHilo, f.Menu, f.AlEmojis, f.AlAcusar = h.AlAbrirHilo, h.Menu, h.AlEmojis, h.AlAcusar
	f.AlVotar, f.AdjuntosDe, f.EnlacesDe = h.AlVotar, h.AdjuntosDe, h.EnlacesDe
	f.AlTocar = func() { h.alternarTocado(f.Mensaje.ID) }
	f.Extras, f.AlDesplegar = h.Extras, func() { h.trasDesplegar(f) }
}

// RehacerFilas hace que el siguiente pintado rehaga las filas de los mensajes que
// cumplen es: ha llegado algo que pintan al construirse y que no va en el mensaje (la
// miniatura de un adjunto, la vista previa de un enlace).
func (h *Historial) RehacerFilas(es func(Mensaje) bool) {
	for id, g := range h.guardadas {
		if es(g.clave.mensaje) {
			delete(h.guardadas, id)
		}
	}
}
