// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Seleccionar varios mensajes del canal: se entra desde el menú de uno, se marcan los demás
// y la barra copia, reenvía, guarda o borra. Es del canal abierto: al cambiar, se acaba.

// alternarElegido mete o saca un mensaje. Con el primero empieza y sin ninguno se acaba.
func (sa *Sala) alternarElegido(m Mensaje) {
	x := sa.extras
	if x.Elegidos == nil {
		x.Elegidos = map[string]bool{}
	}
	if x.Elegidos[m.ID] {
		delete(x.Elegidos, m.ID)
	} else {
		x.Elegidos[m.ID] = true
	}
	x.Eligiendo = len(x.Elegidos) > 0
	sa.repintarFilas()
}

// elegidos es lo marcado que SIGUE en el historial, en su orden: otra persona puede haber
// borrado algo, y lo que espera su «Deshacer» ya no se elige.
func (sa *Sala) elegidos() []api.RoomsMessage {
	var out []api.RoomsMessage
	for _, m := range sa.mensajes {
		if sa.extras.Elegidos[m.ID] && !sa.borrandose.Espera(m.ID) {
			out = append(out, m)
		}
	}
	return out
}

// soltarSeleccion la acaba.
func (sa *Sala) soltarSeleccion() {
	if !sa.extras.Eligiendo {
		return
	}
	sa.extras.Eligiendo, sa.extras.Elegidos = false, nil
	sa.repintarFilas()
}

// pintarLote pone la barra con lo elegido, o la quita.
func (sa *Sala) pintarLote() {
	c := sa.P.Canal
	if !sa.extras.Eligiendo && c.Lote == nil {
		return
	}
	elegidos := sa.elegidos()
	if len(elegidos) == 0 {
		sa.extras.Eligiendo, sa.extras.Elegidos = false, nil
		c.Lote = nil
		c.Refresh()
		return
	}
	t := sa.P.T
	boton := func(clave string, al func()) *ui.Boton {
		return ui.NuevoBoton(t.T(clave, nil), al).Con(ui.Fantasma, ui.TallaSM)
	}
	acciones := []*ui.Boton{
		boton("action.copy", func() {
			sa.Copiar(MensajesEnTexto(elegidos))
			sa.P.Avisar(ui.AvisoExito, t.T("message.copied", nil))
			sa.soltarSeleccion()
		}),
		boton("message.forward", func() {
			ms := make([]Mensaje, 0, len(elegidos))
			for _, m := range elegidos {
				ms = append(ms, sa.mensajeDe(m))
			}
			sa.AbrirReenviar(ms...)
		}),
		boton("action.save", func() {
			for _, m := range elegidos {
				if !sa.guardados[m.ID] {
					sa.Guardar(sa.mensajeDe(m), true)
				}
			}
			sa.soltarSeleccion()
		}),
		boton("action.delete", func() {
			for _, m := range elegidos {
				if m.AuthorSub != sa.Yo {
					// Un botón apagado no dice por qué: este sí.
					sa.P.Avisar(ui.AvisoInfo, t.T("select.onlyMine", nil))
					return
				}
			}
			sa.soltarSeleccion()
			for _, m := range elegidos {
				sa.PedirBorrar(Mensaje{ID: m.ID})
			}
		}),
	}
	n := len(elegidos)
	c.Lote = ui.NuevaBarraDeLote(t.T("select.count", i18n.Vars{"count": n}), t.T("ui.bulk.region", nil),
		t.T("ui.bulk.clear", nil), acciones, sa.soltarSeleccion).ConNumero(n)
	c.Refresh()
}

// ---- Citar ----

// Citar pone en la caja la cita de un mensaje, detrás de lo que hubiera: es texto, como si
// se escribiera, y se lee igual en cualquier versión de la app.
func (sa *Sala) Citar(m Mensaje) {
	cuerpo := m.Cuerpo
	for _, x := range sa.mensajes {
		if x.ID == m.ID {
			cuerpo = x.Body // sin el aviso de seguridad que la fila le pone delante
		}
	}
	if strings.TrimSpace(cuerpo) == "" {
		nombres := make([]string, 0, len(m.Adjuntos))
		for _, a := range m.Adjuntos {
			nombres = append(nombres, a.Nombre)
		}
		cuerpo = strings.Join(nombres, ", ")
	}
	c := sa.P.Canal.Compositor
	cita := CuerpoCitado(cuerpo, m.Autor.Nombre)
	if antes := strings.TrimRight(c.Texto(), " \t\r\n"); antes != "" {
		cita = antes + "\n\n" + cita
	}
	c.PonerTexto(cita)
	c.enfocar()
}

// ---- Lo que `#` puede nombrar ----

// ponerSuyas pone al día lo que las cajas completan y las filas enlazan: los canales de
// quien mira —sin los directos, que se llaman como una persona— y sus respuestas guardadas.
func (sa *Sala) ponerSuyas() {
	var canales []string
	for _, c := range sa.canales {
		if c.Kind != "direct" && !c.Archived {
			canales = append(canales, c.Title())
		}
	}
	sa.extras.Canales = canales
	suyas := Propias{Canales: canales, Respuestas: sa.respuestas}
	sa.P.Canal.Compositor.Suyas = suyas
	if sa.hilo != nil {
		sa.hilo.Compositor.Suyas = suyas
	}
}

// abrirCitado abre el canal de un `#nombre` pulsado: el que se llama justo así o, si no lo
// hay, el que solo cambia en las mayúsculas.
func (sa *Sala) abrirCitado(nombre string) {
	var otro *api.RoomsChannel
	for i, c := range sa.canales {
		if c.Kind == "direct" || !strings.EqualFold(c.Title(), nombre) {
			continue
		}
		if c.Title() == nombre {
			sa.Elegir(sa.canalDe(c))
			return
		}
		if otro == nil {
			otro = &sa.canales[i]
		}
	}
	if otro != nil {
		sa.Elegir(sa.canalDe(*otro))
	}
}

// nombresVisibles es id → cómo se enseña: «#ventas», o la persona de un directo.
func (sa *Sala) nombresVisibles() map[string]string {
	out := make(map[string]string, len(sa.canales))
	for _, c := range sa.canales {
		out[c.ID] = "#" + c.Title()
		if c.Kind == "direct" {
			out[c.ID] = c.Title()
		}
	}
	return out
}

// SoloSinLeer deja en el carril solo lo pendiente, o lo vuelve a enseñar todo.
func (sa *Sala) SoloSinLeer(si bool) {
	sa.P.Lateral.SoloSinLeer = si
	sa.ponerJSON(ClaveSoloSinLeer, si)
	sa.P.Refrescar()
}

// ---- «Menciones» ----

// cargarMenciones busca lo que nombra a quien mira en la última página de cada canal,
// descifrada aquí: el servicio no ve el texto y no lo puede buscar. No se guarda.
func (sa *Sala) cargarMenciones() {
	sa.vistaLista++
	vista, l := sa.vistaLista, sa.lista
	l.Estado = Cargando
	l.Refresh()
	canales := make([]string, 0, len(sa.canales))
	for _, c := range sa.canales {
		canales = append(canales, c.ID)
	}
	pedir(sa, func(ctx context.Context) ([]api.RoomsMessage, error) {
		var mu sync.Mutex
		var todos []api.RoomsMessage
		var fallo error
		_, mal := ui.EnTandas(canales, func(id string) error {
			ms, err := sa.S.Messages(ctx, id, time.Time{}, PorPagina)
			mu.Lock()
			defer mu.Unlock()
			todos = append(todos, ms...)
			fallo = cmp.Or(fallo, err)
			return err
		}, ui.EnParalelo)
		// Sin un solo canal leído, «no hay menciones» sería mentira.
		if len(canales) > 0 && len(mal) == len(canales) {
			return nil, fallo
		}
		return todos, nil
	}, func(ms []api.RoomsMessage, err error) {
		if vista != sa.vistaLista {
			return
		}
		ms = slices.DeleteFunc(ms, func(m api.RoomsMessage) bool {
			return m.AuthorSub == sa.Yo || sa.bloqueado(m.AuthorSub) ||
				(!slices.Contains(m.Mentions, sa.Yo) && !MencionaATodos(m.Body))
		})
		slices.SortStableFunc(ms, func(a, b api.RoomsMessage) int { return b.CreatedAt.Compare(a.CreatedAt) })
		sa.ponerEnLista(ms, err)
	})
}
