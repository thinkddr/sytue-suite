// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"context"
	"errors"
	"slices"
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

// Dias es api.Calendars.AgendaDe del calendario abierto: la misma agenda que publica el
// widget del Hub, con lo que la tarjeta añade (el total para el «+N», si falta algún
// calendario y los días que se elijan).
func (a *AgendaDeLaSuite) Dias(ctx context.Context, desde, hasta time.Time, tope int) (api.AgendaDeHoy, error) {
	cal, err := a.calendario(ctx)
	if err != nil {
		return api.AgendaDeHoy{}, err
	}
	return cal.AgendaDe(ctx, desde, hasta, tope)
}

// SinLeer son los no leídos de la bandeja de entrada o, si no hay buzón con ese rol, los
// de todos: el `sinLeer` del BFF.
//
// Con ellos van los últimos, quién y qué. Con el correo en el almacenamiento privado de la
// persona el servicio no puede leerlos y contesta con un error: queda el número. Aquí no se
// descifra nada.
func (a *AgendaDeLaSuite) SinLeer(ctx context.Context) (int, []CorreoDeHoy, error) {
	buzones, err := a.Correo.Mailboxes(ctx)
	if err != nil {
		return 0, nil, err
	}
	n := SinLeerDe(buzones)
	if n == 0 {
		return 0, nil, nil
	}
	correos, err := a.Correo.Search(ctx, "is:unread", 0, buscarSinLeer)
	if err != nil {
		correos = nil
	}
	return n, UltimosCorreos(buzones, correos), nil
}

// buscarSinLeer son los que se piden para sacar los tres de la bandeja de entrada: el
// buscador nativo no acota por buzón y puede traer también los de Spam.
const buscarSinLeer = 20

// UltimosCorreos son los primeros de la bandeja de entrada; sin buzón con ese rol, de todos.
func UltimosCorreos(buzones []api.Mailbox, correos []api.MailMessage) []CorreoDeHoy {
	entrada := ""
	if i := slices.IndexFunc(buzones, func(b api.Mailbox) bool { return b.Role == "inbox" }); i >= 0 {
		entrada = buzones[i].ID
	}
	var out []CorreoDeHoy
	for _, c := range correos {
		if len(out) == MaxCorreosDeHoy {
			break
		}
		if entrada == "" || c.MailboxID == entrada {
			out = append(out, CorreoDeHoy{Hilo: c.ThreadID, Remitente: c.Sender(), Asunto: c.Subject})
		}
	}
	return out
}

// SinLeerDe es la cuenta de SinLeer sobre una lista ya pedida.
func SinLeerDe(buzones []api.Mailbox) int {
	return api.MailInboxUnread(buzones)
}
