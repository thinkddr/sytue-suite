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
	"git.sytue.eu/sytue/one/apps/nucleo/rooms/search"
)

// En la web: apps/frontend/apps/rooms/src/lib/busquedaLocal.ts
//
// La búsqueda de respaldo, cuando el servicio cifrado rechaza la suya (basta un mensaje de
// antes del cifrado): se mira en lo último de cada canal, descifrado aquí, y se dice en
// cuántos mensajes se ha mirado. Lo leído vive en el panel y se va con él.

// MensajesArchivosCanal es lo que «Archivos del canal» recorre hacia atrás de SU canal, y
// MaxArchivosCanal, los que enseña: es una lista de archivos, no una búsqueda.
const (
	MensajesArchivosCanal = 1000
	MaxArchivosCanal      = 200
)

// ultimasPaginas es `cargarHistoriaLocal`: la última página de cada canal. Uno que falle no
// tumba a los demás; si fallan todos, el fallo, que «no hay nada» sería mentira.
func (sa *Sala) ultimasPaginas(ctx context.Context, canales []string) ([]api.RoomsMessage, error) {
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
	if len(canales) > 0 && len(mal) == len(canales) {
		return nil, fallo
	}
	return todos, nil
}

// historiaDelCanal es `cargarHistoriaDelCanal`: hacia atrás, página a página, hasta el
// principio o el tope. Si falla una intermedia vale lo ya reunido; si falla la primera, no.
func (sa *Sala) historiaDelCanal(ctx context.Context, canal string) ([]api.RoomsMessage, error) {
	var todos []api.RoomsMessage
	vistos := map[string]bool{}
	var antes time.Time
	for len(todos) < MensajesArchivosCanal {
		ms, err := sa.S.Messages(ctx, canal, antes, PorPagina)
		if err != nil && antes.IsZero() {
			return nil, err
		}
		nuevos := 0
		for _, m := range ms {
			if vistos[m.ID] {
				continue
			}
			vistos[m.ID] = true
			todos = append(todos, m)
			nuevos++
			if antes.IsZero() || m.CreatedAt.Before(antes) {
				antes = m.CreatedAt
			}
		}
		if err != nil || nuevos == 0 {
			break
		}
	}
	return todos, nil //nolint:nilerr // si falla una intermedia vale lo ya reunido
}

// BuscarEnLocal es `buscarEnLocal`: con los operadores del buscador de siempre, los más
// recientes primero. Lo que no se pudo descifrar no se busca: su texto no es el del mensaje.
func BuscarEnLocal(q string, ms []api.RoomsMessage, canales map[string]string, guardados, fijados map[string]bool, tope int) []api.RoomsMessage {
	consulta := search.Parse(q)
	var out []api.RoomsMessage
	for _, m := range ms {
		if m.EncryptionError {
			continue
		}
		texto := []string{m.Body}
		for _, a := range m.Attachments {
			texto = append(texto, a.Name)
		}
		if consulta.Matches(search.Document{
			Body: strings.Join(texto, " "), AuthorSub: m.AuthorSub, AuthorName: m.AuthorName, ChannelName: canales[m.ChannelID],
			CreatedAt: m.CreatedAt, HasFile: len(m.Attachments) > 0, Saved: guardados[m.ID], Pinned: fijados[m.ID],
		}) {
			out = append(out, m)
		}
	}
	slices.SortStableFunc(out, func(a, b api.RoomsMessage) int { return b.CreatedAt.Compare(a.CreatedAt) })
	return out[:min(len(out), tope)]
}

// buscarAqui busca en lo de este dispositivo, que se lee una vez por apertura del panel.
func (sa *Sala) buscarAqui(l *PanelLista, q string) {
	vista := sa.vistaLista
	ensenar := func() {
		tope := PorBusqueda
		if l.archivosDe != "" {
			tope = MaxArchivosCanal
		}
		l.EnDispositivo, l.Recorridos = true, len(l.historia)
		sa.ponerEnLista(BuscarEnLocal(q, l.historia, l.Canales, sa.guardados, sa.fijados, tope), nil)
	}
	if l.historia != nil {
		ensenar()
		return
	}
	canales := make([]string, 0, len(sa.canales))
	for _, c := range sa.canales {
		canales = append(canales, c.ID)
	}
	archivosDe := l.archivosDe
	pedir(sa, func(ctx context.Context) ([]api.RoomsMessage, error) {
		if archivosDe != "" {
			return sa.historiaDelCanal(ctx, archivosDe)
		}
		return sa.ultimasPaginas(ctx, canales)
	}, func(ms []api.RoomsMessage, err error) {
		if sa.lista != l {
			return
		}
		if err == nil {
			l.historia = slices.DeleteFunc(append([]api.RoomsMessage{}, ms...), func(m api.RoomsMessage) bool { return sa.bloqueado(m.AuthorSub) })
		}
		if vista != sa.vistaLista {
			return // se ha seguido escribiendo: la siguiente ya lo encuentra leído
		}
		if err != nil {
			sa.ponerEnLista(nil, err)
			return
		}
		ensenar()
	})
}
