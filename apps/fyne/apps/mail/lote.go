// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Lo que se hace con la selección, y su «Deshacer»

// tieneMarca dice si un mensaje lleva una marca de IMAP o una etiqueta.
func tieneMarca(m Mensaje, marca string) bool {
	switch marca {
	case api.MailFlagSeen:
		return m.Leido
	case api.MailFlagFlagged:
		return m.Destacado
	}
	return m.Etiquetas[marca]
}

// porCambiar son los mensajes a los que poner (o quitar) la marca les cambia algo: los que
// «Deshacer» tiene que devolver a como estaban, y no los demás.
func porCambiar(cs []Conversacion, marca string, poner bool) []string {
	var ids []string
	for _, c := range cs {
		for _, m := range c.Mensajes {
			if tieneMarca(m, marca) != poner {
				ids = append(ids, m.ID)
			}
		}
	}
	return ids
}

// marcarSeleccion pone o quita «leído» o la estrella a lo marcado y suelta la selección.
func (b *Buzon) marcarSeleccion(marca string, poner bool, fallo string) {
	cs := slices.DeleteFunc(b.seleccionadas(), func(c Conversacion) bool { return b.sinAcciones(c.Ultimo.ID) })
	cambian := porCambiar(cs, marca, poner)
	b.marcarConvsY(cs, marca, poner, fallo, func(err error) {
		if err != nil {
			b.recargarTrasFallo(len(cs), err)
			return
		}
		if len(cambian) > 0 {
			b.avisarConDeshacer(b.P.T.T("batch.done", nil), func() { b.deshacerMarca(cambian, marca, !poner, fallo) })
		}
	})
	b.quitarSeleccion()
}

// deshacerMarca devuelve la marca a los mensajes que la cambiaron.
func (b *Buzon) deshacerMarca(ids []string, marca string, poner bool, fallo string) {
	b.marcar(ids, marca, poner)
	dirs := b.direccionesDeCuentas()
	pedir(b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, b.marcarEnServidor(ctx, ids, marca, poner, dirs)
	}, func(_ struct{}, err error) {
		if err != nil {
			b.marcar(ids, marca, !poner)
			b.avisar(ui.AvisoPeligro, fallo, nil)
			return
		}
		if marca == api.MailFlagSeen {
			b.refrescarContadoresDe(ids)
		}
		b.avisar(ui.AvisoExito, "triage.reverted", nil)
	})
}

// recargarTrasFallo vuelve a pedir la lista cuando un lote falla: con el buzón privado los
// cambios van de uno en uno y lo hecho hasta ahí hecho queda. Sin red no: taparía la lista
// con un «sin conexión» que no dice nada nuevo.
func (b *Buzon) recargarTrasFallo(cuantas int, err error) {
	if cuantas < 2 || estadoDe(err) == SinConexion {
		return
	}
	if b.consulta != "" {
		b.listaCaducada = true
		b.buscarYa(b.consulta)
		return
	}
	b.cargarLista()
}

// elegirPorEstado es «Seleccionar…»: lo que cumpla, en vez de lo que hubiera marcado.
func (b *Buzon) elegirPorEstado(cumple func(Conversacion) bool) {
	b.P.Bandeja.Marcadas, b.ancla = map[string]bool{}, -1
	for _, c := range b.P.Bandeja.Conversaciones {
		if cumple(c) {
			b.P.Bandeja.Marcadas[c.HiloID] = true
		}
	}
	b.pintarSeleccion()
}

// ---- Etiquetas ----

// etiquetables son las conversaciones que pueden llevar etiqueta: las etiquetas son de Sytue
// y lo de una cuenta externa se queda como está.
func etiquetables(cs []Conversacion) []Conversacion {
	return slices.DeleteFunc(slices.Clone(cs), func(c Conversacion) bool { return esExterno(c.Ultimo.ID) })
}

func (b *Buzon) estadoDeEtiqueta(etiqueta string) (todas, algunas bool) {
	cs := etiquetables(b.seleccionadas())
	n := 0
	for _, c := range cs {
		if slices.ContainsFunc(c.Mensajes, func(m Mensaje) bool { return m.Etiquetas[etiqueta] }) {
			n++
		}
	}
	return n > 0 && n == len(cs), n > 0
}

// etiquetarSeleccion es `onBatchLabel`: la quita si la llevan todas y si no la pone.
func (b *Buzon) etiquetarSeleccion(etiqueta string) {
	cs := etiquetables(b.seleccionadas())
	todas, _ := b.estadoDeEtiqueta(etiqueta)
	b.etiquetarConvs(cs, etiqueta, !todas, b.P.T.T("batch.done", nil))
	b.quitarSeleccion()
}

// etiquetarConvs pone o quita la etiqueta a TODO el hilo de cada conversación. Al quitar la
// que se está mirando, salen de la lista, y «Deshacer» las devuelve a su sitio.
func (b *Buzon) etiquetarConvs(cs []Conversacion, etiqueta string, poner bool, titulo string) {
	ids := idsDe(cs)
	if len(ids) == 0 {
		return
	}
	cambian := porCambiar(cs, etiqueta, poner)
	vista := b.vista
	antes, antesR := slices.Clone(b.mensajes), slices.Clone(b.resultados)
	b.marcar(ids, etiqueta, poner)
	fuera := !poner && b.etiquetaID == etiqueta
	if fuera {
		b.quitarDeLaVista(cs)
		b.pintarLista()
	}
	pedir(b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, b.S.ApplyLabel(ctx, etiqueta, ids, poner)
	}, func(_ struct{}, err error) {
		if err != nil {
			if vista == b.vista {
				b.mensajes, b.resultados = antes, antesR
				b.pintarLista()
			}
			b.avisar(ui.AvisoPeligro, "error.label", nil)
			b.recargarTrasFallo(len(cs), err)
			return
		}
		b.cargarEtiquetas() // los contadores del lateral
		if len(cambian) == 0 {
			return
		}
		b.avisarConDeshacer(titulo, func() {
			if fuera && vista == b.vista {
				b.mensajes = devolverASuSitio(b.mensajes, antes, ids)
			}
			b.deshacerEtiqueta(cambian, etiqueta, !poner)
		})
	})
}

func (b *Buzon) deshacerEtiqueta(ids []string, etiqueta string, poner bool) {
	b.marcar(ids, etiqueta, poner)
	pedir(b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, b.S.ApplyLabel(ctx, etiqueta, ids, poner)
	}, func(_ struct{}, err error) {
		if err != nil {
			b.marcar(ids, etiqueta, !poner)
			b.avisar(ui.AvisoPeligro, "error.label", nil)
			return
		}
		b.cargarEtiquetas()
		b.avisar(ui.AvisoExito, "triage.reverted", nil)
	})
}

// devolverASuSitio mete otra vez en la lista los mensajes que se quitaron, entre los mismos
// vecinos: `antes` es la lista de entonces, y lo que haya llegado desde entonces se queda
// donde está.
func devolverASuSitio(ahora, antes []api.MailMessage, ids []string) []api.MailMessage {
	vuelve := map[string]bool{}
	for _, id := range ids {
		vuelve[id] = true
	}
	out := slices.Clone(ahora)
	sitio := 0 // detrás del último vecino encontrado
	for _, m := range antes {
		if i := slices.IndexFunc(out, func(x api.MailMessage) bool { return x.ID == m.ID }); i >= 0 {
			sitio = i + 1
		} else if vuelve[m.ID] {
			out = slices.Insert(out, sitio, m)
			sitio++
		}
	}
	return out
}

// ---- Mover ----

// destinosDeSeleccion son las carpetas a las que se puede mover lo marcado. En un buzón que
// mezcla cuentas, solo si todo es de la misma.
func (b *Buzon) destinosDeSeleccion() []Carpeta {
	if b.externa == nil || b.consulta != "" || !b.externa.Mezclada() {
		return b.P.Acciones.Destinos
	}
	cs := b.seleccionadas()
	if len(cs) == 0 {
		return nil
	}
	cuenta := cuentaDe(cs[0])
	if slices.ContainsFunc(cs, func(c Conversacion) bool { return cuentaDe(c) != cuenta || b.sinAcciones(c.Ultimo.ID) }) {
		return nil
	}
	rol := b.rolExterno()
	var out []Carpeta
	if cuenta == "" {
		for _, m := range b.carpetas {
			if m.Role != rol && m.Role != "drafts" && m.Role != "snoozed" {
				out = append(out, carpetaDe(m))
			}
		}
		return out
	}
	for _, c := range b.P.Menu.Cuentas {
		for _, f := range c.Carpetas {
			if c.ID == cuenta && f.Role != rol && f.Role != "drafts" {
				out = append(out, Carpeta{ID: f.ID, Nombre: f.Name, Rol: f.Role, SinLeer: int(f.Unread), Total: int(f.Total)})
			}
		}
	}
	return out
}

// cuentaDe es la cuenta externa de una conversación; vacía, la de Sytue.
func cuentaDe(c Conversacion) string {
	o, _ := origenExterno(c.Ultimo.ID)
	return o.Cuenta
}

// moverSeleccion es «Mover la selección a…».
func (b *Buzon) moverSeleccion(c Carpeta) {
	cs := b.seleccionadas()
	if len(cs) == 0 {
		return
	}
	cuenta := cuentaDe(cs[0])
	if cuenta == "" {
		b.moverConvs(cs, c)
		return
	}
	b.moverExternos(cs, func(string) (api.ExternalMailFolder, bool) {
		return b.carpetaExterna(cuenta, func(f api.ExternalMailFolder) bool { return f.ID == c.ID })
	}, RotuloCarpeta(b.P.T, c.Nombre, c.Rol), false)
}

// ---- Descargar los originales ----

// topeBajada son los mensajes que caben en una descarga: van en memoria hasta cerrar el ZIP.
const topeBajada = 200

// bajadaEnLote es la descarga en marcha.
type bajadaEnLote struct{ parar context.CancelFunc }

var errDemasiados = errors.New("mail: demasiados mensajes para una descarga")

// descargarSeleccion baja en un ZIP el original de cada mensaje de lo marcado, con sus hilos
// enteros. O van todos o no va ninguno.
func (b *Buzon) descargarSeleccion() {
	cs := b.seleccionadas()
	if len(cs) == 0 || b.bajada != nil {
		return
	}
	t := b.P.T
	total := 0
	for _, c := range cs {
		total += max(c.Total, len(c.Mensajes))
	}
	if total > topeBajada {
		b.avisar(ui.AvisoInfo, "batch.downloadTooMany", i18n.Vars{"count": topeBajada})
		return
	}
	ctx, parar := context.WithCancel(b.ctx)
	esta := &bajadaEnLote{parar: parar}
	b.bajada = esta
	vamos := func(hechos, de int) {
		if b.bajada == esta {
			b.P.Bandeja.Preparando = t.T("batch.downloading", i18n.Vars{"done": hechos, "total": de})
			b.P.Bandeja.Refresh()
		}
	}
	vamos(0, total)
	b.ponerLote() // el aspa cancela
	nombre := "mail-" + b.P.Bandeja.ahora().Format(time.DateOnly) + ".zip"
	pedir(b, func(context.Context) (struct{}, error) {
		datos, err := b.originales(ctx, cs, func(hechos, de int) { fyne.Do(func() { vamos(hechos, de) }) })
		if err == nil && ctx.Err() == nil {
			b.descargar(nombre, bytes.NewReader(datos))
		}
		clear(datos)
		return struct{}{}, errors.Join(err, ctx.Err())
	}, func(_ struct{}, err error) {
		parar()
		if b.bajada != esta {
			return // cancelada con el aspa
		}
		b.terminarBajada()
		switch {
		case errors.Is(err, errDemasiados):
			b.avisar(ui.AvisoInfo, "batch.downloadTooMany", i18n.Vars{"count": topeBajada})
		case err != nil:
			b.avisar(ui.AvisoPeligro, "reader.downloadFailed", nil)
		default:
			b.quitarSeleccion()
		}
	})
}

// originales lee los mensajes y arma el ZIP. Corre fuera del hilo de la interfaz.
func (b *Buzon) originales(ctx context.Context, cs []Conversacion, avance func(hechos, total int)) ([]byte, error) {
	var ms []Mensaje
	for _, c := range cs {
		// El hilo entero, no solo lo de esta carpeta.
		hilo := c.Mensajes
		if c.Total > len(c.Mensajes) {
			xs, err := b.S.Thread(ctx, c.HiloID)
			if err != nil {
				return nil, err
			}
			hilo = nil
			for _, x := range xs {
				hilo = append(hilo, MensajeDe(x))
			}
		}
		ms = append(ms, hilo...)
	}
	if len(ms) > topeBajada {
		return nil, errDemasiados
	}
	partes := make([]AdjuntoVisible, 0, len(ms))
	defer func() {
		for _, p := range partes {
			clear(p.Datos)
		}
	}()
	for i, m := range ms {
		avance(i+1, len(ms))
		datos, err := b.crudo(ctx, m.ID)
		if err != nil {
			return nil, err
		}
		partes = append(partes, AdjuntoVisible{Adjunto: eml.Adjunto{Nombre: NombreOriginal(m.Asunto, m.ID), Datos: datos}})
	}
	return zipDeAdjuntos(partes, time.Now())
}

func (b *Buzon) cancelarBajada() {
	if b.bajada != nil {
		b.bajada.parar()
		b.terminarBajada()
	}
}

// terminarBajada devuelve la barra a la selección, que se conserva.
func (b *Buzon) terminarBajada() {
	b.bajada = nil
	b.P.Bandeja.Preparando = ""
	b.ponerLote()
	b.P.Bandeja.Refresh()
}
