// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Los mensajes que han salido de la caja y el servicio aún no ha confirmado: los optimistas
// de `handleSend` y `handleSendReply`. Se ven ya en su sitio con «Enviando…»; si fallan, se
// quedan ahí con «Reintentar», sin perder ni el texto ni los adjuntos ni la prioridad.
//
// La web los guarda en la lista de mensajes y los pierde al cambiar de canal. Aquí van
// aparte, así que un fallo sigue en su canal al volver; por eso se puede también borrar.

// envio es uno de ellos.
type envio struct {
	// mensaje es como se pinta; su ID es de aquí y no del servicio.
	mensaje api.RoomsMessage
	// raiz es la del hilo en que se contesta, o "" si va al canal.
	raiz     string
	opciones api.RoomsSend
	// tras es la hora del último mensaje que había al mandarlo: uno propio posterior con el
	// mismo texto es este mismo, que ha llegado por el tiempo real antes que la respuesta.
	tras    time.Time
	fallido bool
}

// mandar enseña el mensaje y lo publica en el canal o, con `raiz`, en su hilo.
func (sa *Sala) mandar(canal, raiz, texto string, adjuntos []api.RoomsAttachment, o api.RoomsSend) {
	sa.enviados++
	e := &envio{raiz: raiz, opciones: o, mensaje: api.RoomsMessage{
		ID: "pendiente-" + strconv.Itoa(sa.enviados), ChannelID: canal, AuthorSub: sa.Yo, AuthorName: sa.miNombre(),
		Body: texto, CreatedAt: sa.ahora(), Mentions: o.Mentions, Priority: o.Priority, RequiresAck: o.RequiresAck,
		Attachments: adjuntos, Card: o.Card,
	}}
	for _, m := range slices.Backward(sa.conversacion(e)) {
		if !m.Enviando && !m.Fallido {
			e.tras = m.Creado
			break
		}
	}
	sa.envios = append(sa.envios, e)
	sa.repintarEnvio(e)
	pedir(sa, func(ctx context.Context) (api.RoomsMessage, error) {
		if raiz != "" {
			return sa.S.ReplyWith(ctx, raiz, texto, o)
		}
		return sa.S.PostWith(ctx, canal, texto, o)
	}, func(m api.RoomsMessage, err error) {
		if !slices.Contains(sa.envios, e) {
			return // se ha cambiado de cuenta mientras tanto
		}
		if err != nil {
			e.fallido = true
			sa.repintarEnvio(e)
			// Un 403 en un directo es un bloqueo entre las dos personas: reintentar no lo
			// arregla, así que se dice por qué.
			var ae *api.Error
			if errors.As(err, &ae) && ae.Status == http.StatusForbidden && raiz == "" && sa.esDirecto(canal) {
				sa.P.Avisar(ui.AvisoPeligro, sa.P.T.T("block.cannotSend", nil))
			}
			return
		}
		sa.olvidarEnvio(e)
		if raiz != "" {
			sa.anadirRespuesta(raiz, m)
			return
		}
		if canal == sa.abierto {
			sa.anadirEnviado(m)
		}
	})
}

// ReintentarEnvio es `handleResend`: el fallido se quita y vuelve a salir con todo lo suyo.
func (sa *Sala) ReintentarEnvio(m Mensaje) {
	if e := sa.envioFallido(m.ID); e != nil {
		sa.olvidarEnvio(e)
		sa.mandar(e.mensaje.ChannelID, e.raiz, e.mensaje.Body, e.mensaje.Attachments, e.opciones)
	}
}

// DescartarEnvio borra uno que no salió: no hay nada que borrar en el servicio.
func (sa *Sala) DescartarEnvio(m Mensaje) {
	if e := sa.envioFallido(m.ID); e != nil {
		sa.olvidarEnvio(e)
		sa.repintarEnvio(e)
	}
}

func (sa *Sala) envioFallido(id string) *envio {
	i := slices.IndexFunc(sa.envios, func(e *envio) bool { return e.fallido && e.mensaje.ID == id })
	if i < 0 {
		return nil
	}
	return sa.envios[i]
}

func (sa *Sala) olvidarEnvio(e *envio) {
	sa.envios = slices.DeleteFunc(sa.envios, func(x *envio) bool { return x == e })
}

func (sa *Sala) esDirecto(canal string) bool {
	return slices.ContainsFunc(sa.canales, func(c api.RoomsChannel) bool { return c.ID == canal && c.Kind == "direct" })
}

// miNombre es el de quien mira: el del roster o, mientras llega, el de un mensaje suyo.
func (sa *Sala) miNombre() string {
	for _, m := range sa.mensajes {
		if m.AuthorSub == sa.Yo && m.AuthorName != "" {
			return cmp.Or(sa.nombresRoster()[sa.Yo], m.AuthorName)
		}
	}
	return sa.nombresRoster()[sa.Yo]
}

// conversacion es lo que hay a la vista donde va el envío, o nada si no está abierto o carga.
func (sa *Sala) conversacion(e *envio) []Mensaje {
	switch h := sa.P.Canal.Historial; {
	case e.raiz != "" && e.raiz == sa.raizHilo && sa.hilo != nil && sa.hilo.Estado == Listo:
		return sa.hilo.Respuestas
	case e.raiz == "" && e.mensaje.ChannelID == sa.abierto && h.Estado == Listo:
		return h.Mensajes
	}
	return nil
}

// sinConfirmar son los envíos de ese canal, o de ese hilo, detrás de lo que ya hay en `ms`.
func (sa *Sala) sinConfirmar(ms []Mensaje, canal, raiz string) []Mensaje {
	hay := len(ms)
	for _, e := range sa.envios {
		if e.raiz != raiz || (raiz == "" && e.mensaje.ChannelID != canal) {
			continue
		}
		if !e.fallido && slices.ContainsFunc(ms[:hay], func(m Mensaje) bool {
			return m.Mio && m.Creado.After(e.tras) && strings.HasSuffix(m.Cuerpo, e.mensaje.Body)
		}) {
			continue
		}
		m := sa.mensajeDe(e.mensaje)
		m.Cuerpo = e.mensaje.Body // sin la nota del cifrado: todavía no es de nadie más
		m.Enviando, m.Fallido = !e.fallido, e.fallido
		ms = append(ms, m)
	}
	return ms
}

// repintarEnvio pone al día donde se ve, si se ve. Cargando no: lo pone quien acaba de cargar.
func (sa *Sala) repintarEnvio(e *envio) {
	if e.raiz != "" {
		if h := sa.hilo; h != nil && e.raiz == sa.raizHilo && h.Estado == Listo {
			sa.enviosDelHilo()
			h.Refresh()
		}
		return
	}
	if h := sa.P.Canal.Historial; e.mensaje.ChannelID == sa.abierto && (h.Estado == Listo || h.Estado == Vacio) {
		sa.pintarMensajes()
		h.Refresh()
	}
}

// enviosDelHilo cambia los envíos que había en el hilo abierto por los de ahora.
func (sa *Sala) enviosDelHilo() {
	h := sa.hilo
	h.Respuestas = sa.sinConfirmar(
		slices.DeleteFunc(h.Respuestas, func(m Mensaje) bool { return m.Enviando || m.Fallido }), "", sa.raizHilo)
}

// anadirRespuesta enseña en su hilo la que el servicio acaba de confirmar, si sigue abierto y
// no llegó ya, y pone al día el «N respuestas» del canal.
func (sa *Sala) anadirRespuesta(raiz string, m api.RoomsMessage) {
	h := sa.hilo
	if raiz != sa.raizHilo || h == nil {
		return
	}
	if h.Estado == Listo {
		if !slices.ContainsFunc(h.Respuestas, func(x Mensaje) bool { return x.ID == m.ID }) {
			h.Respuestas = append(h.Respuestas, sa.mensajeDe(m))
		}
		sa.enviosDelHilo()
		h.Raiz.Respuestas = max(h.Raiz.Respuestas, len(h.Respuestas))
		h.Refresh()
	}
	sa.recargarMensajes()
}

// ---- En la fila ----

// AireFallo es el `mt-0.5` del aviso de un envío fallido, y HuecoFallo, su `gap-1.5`.
var (
	AireFallo  = tema.Espacio(0.5)
	HuecoFallo = tema.Espacio(1.5)
)

// montarFallo es `AvisoDeEnvioFallido`: icono y texto —nunca solo el color— con lo que se
// puede hacer con él.
func (f *FilaMensaje) montarFallo() {
	if !f.Mensaje.Fallido {
		return
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	f.fallo = []fyne.CanvasObject{
		container.New(ui.Fila{Hueco: HuecoFallo},
			iconos.Trazo(iconos.Aviso, iconos.TallaXXS, "danger-text", v).Objeto(),
			ui.NuevoRotulo(f.T.T("message.sendFailed", nil), tema.TextoXS, ui.Normal, "danger-text")),
	}
	enlace := func(clave string, al func(Mensaje)) {
		if al == nil {
			return
		}
		e := &enlaceDeFila{alEncima: f.hijoEncima}
		e.preparar(f.T.T(clave, nil), tema.TextoXS, ui.SemiNegrita, func() { al(f.Mensaje) })
		e.Token, e.Subrayado = "danger-text", true
		e.ConDiana()
		f.fallo = append(f.fallo, e)
	}
	if f.Extras != nil {
		enlace("action.retry", f.Extras.AlReintentar)
		enlace("action.delete", f.Extras.AlDescartar)
	}
	f.objetos = append(f.objetos, f.fallo...)
}

// altoFallo es lo que ocupa ese aviso con su aire, o cero.
func (f *FilaMensaje) altoFallo(ancho float32) float32 {
	if len(f.fallo) == 0 {
		return 0
	}
	return AireFallo + colocarEnvuelto(f.fallo, 0, 0, f.cabe(ancho), HuecoFallo, false)
}

// colocarFallo lo pone a partir de y, y devuelve dónde acaba.
func (f *FilaMensaje) colocarFallo(x, y float32) float32 {
	if len(f.fallo) > 0 {
		colocarEnvuelto(f.fallo, x, y+AireFallo, f.cabe(f.ancho), HuecoFallo, true)
	}
	return y + f.altoFallo(f.ancho)
}

// coletilla es lo que sigue al texto: «Enviando…» mientras sale, o «(editado)».
func (f *FilaMensaje) coletilla() string {
	switch {
	case f.Mensaje.Enviando:
		return f.T.T("message.sending", nil)
	case f.Mensaje.Editado:
		return f.T.T("message.edited", nil)
	}
	return ""
}
