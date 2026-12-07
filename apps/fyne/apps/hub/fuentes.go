// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"context"
	"errors"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// AgendaDeLaSuite es el `/api/hoy` del BFF de la web (`pages/api/hoy.ts`) hecho desde el
// cliente: aquí no hay BFF, y el token ya lo tiene la sesión transversal.
//
// El calendario no es fijo: es el que One abre de la cuenta (PonerCalendario), por la API
// o, con la cuenta de Calendar en Matrix, su repositorio privado, como Mail abre la
// libreta. Uno fijo del servidor enseñaba, con la cuenta en Matrix, la agenda congelada.
type AgendaDeLaSuite struct {
	Correo *api.Mail

	mu     sync.Mutex
	cal    *api.Calendars
	turno  uint64
	puesto chan struct{} // se cierra cuando hay calendario
}

var _ Agendable = (*AgendaDeLaSuite)(nil)

// ErrSinCalendario: One no tiene abierto el calendario de la cuenta (aún no lo ha abierto,
// o su repositorio pide configurar el dispositivo en Calendar).
var ErrSinCalendario = errors.New("hub: el calendario de la cuenta no está abierto")

// NuevaAgendaDeLaSuite es la agenda con el correo de la sesión y sin calendario.
func NuevaAgendaDeLaSuite(correo *api.Mail) *AgendaDeLaSuite {
	return &AgendaDeLaSuite{Correo: correo, puesto: make(chan struct{})}
}

// PonerCalendario es el calendario que One acaba de abrir, y cómo quitarlo al cerrarlo
// (otra cuenta, salir). Quitar uno que ya sustituyó otro más nuevo no quita el nuevo.
func (a *AgendaDeLaSuite) PonerCalendario(c *api.Calendars) (quitar func()) {
	if c == nil {
		return func() {}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.puesto == nil {
		a.puesto = make(chan struct{})
	}
	if a.cal == nil {
		close(a.puesto)
	}
	a.cal = c
	a.turno++
	turno := a.turno
	return func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.turno == turno && a.cal != nil {
			a.cal = nil
			a.puesto = make(chan struct{})
		}
	}
}

// calendario es el abierto o, si aún no lo hay, el que se abra antes de que acabe `ctx`:
// la primera carga de la portada sale antes de que la cuenta termine de abrirlo, y decir
// «no disponible» un segundo para luego enseñarla sería un parpadeo que miente.
func (a *AgendaDeLaSuite) calendario(ctx context.Context) (*api.Calendars, error) {
	for {
		a.mu.Lock()
		if a.puesto == nil {
			a.puesto = make(chan struct{})
		}
		cal, puesto := a.cal, a.puesto
		a.mu.Unlock()
		if cal != nil {
			return cal, nil
		}
		select {
		case <-puesto:
		case <-ctx.Done():
			return nil, ErrSinCalendario
		}
	}
}

// Hoy es api.Calendars.AgendaCompleta del calendario abierto: la misma agenda que publica
// el widget del Hub, con lo que la tarjeta añade (el total para el «+N» y si falta algún
// calendario).
func (a *AgendaDeLaSuite) Hoy(ctx context.Context, desde, hasta time.Time) (api.AgendaDeHoy, error) {
	cal, err := a.calendario(ctx)
	if err != nil {
		return api.AgendaDeHoy{}, err
	}
	return cal.AgendaCompleta(ctx, desde, hasta)
}

// SinLeer son los no leídos de la bandeja de entrada o, si no hay buzón con ese rol, los
// de todos: el `sinLeer` del BFF.
func (a *AgendaDeLaSuite) SinLeer(ctx context.Context) (int, error) {
	buzones, err := a.Correo.Mailboxes(ctx)
	if err != nil {
		return 0, err
	}
	return SinLeerDe(buzones), nil
}

// SinLeerDe es la cuenta de SinLeer sobre una lista ya pedida.
func SinLeerDe(buzones []api.Mailbox) int {
	return api.MailInboxUnread(buzones)
}
