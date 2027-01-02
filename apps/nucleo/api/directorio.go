// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"cmp"
	"context"
	"net/http"
	"net/url"
	"strconv"
	"sync"
)

// Directorio es la puerta de Sytue ID para pasar de un correo a una persona de la PROPIA
// organización y de vuelta (`POST /api/v1/directory:resolve`). Es lo que hace falta para
// compartir con alguien: los permisos se guardan contra el `sub`, no contra una dirección,
// y para pintar con quién está compartido algo hace falta el camino de vuelta.
//
// El servicio contesta 404 igual a «no existe» que a «es de otra organización», y es POST
// para que el correo no acabe en ninguna URL.
type Directorio struct{ c *Client }

// NewDirectorio crea el cliente sobre la raíz de Sytue ID (ServiceURL(apex, "id")).
func NewDirectorio(servicio string, s Session, h *http.Client) *Directorio {
	return &Directorio{c: New(servicio+"/api/v1", s, h)}
}

// Persona es alguien de la organización: su `sub`, su correo y, si lo hay, su nombre.
type Persona struct {
	ID     string `json:"user_id"`
	Email  string `json:"email"`
	Nombre string `json:"name,omitempty"`
}

// PorCorreo resuelve una dirección. Un 404 es que nadie de la organización la usa.
func (d *Directorio) PorCorreo(ctx context.Context, email string) (Persona, error) {
	return PostJSON[Persona](ctx, d.c, "/directory:resolve", map[string]string{"email": email})
}

// PorID es el camino de vuelta: de un `sub` ya guardado a su correo y su nombre.
func (d *Directorio) PorID(ctx context.Context, id string) (Persona, error) {
	return PostJSON[Persona](ctx, d.c, "/directory:resolve", map[string]string{"user_id": id})
}

// maxNombres es cuántas personas distintas resuelve [Directorio.Nombres] de una vez: el
// directorio va una a una (`MAX_PERSONAS` de `api/audit.ts`).
const maxNombres = 50

// Nombres son los de esas personas por su `sub` —o su correo, si no tienen nombre—. Las
// que el directorio no conoce no salen: quien pinta ya sabe qué poner sin nombre.
func (d *Directorio) Nombres(ctx context.Context, ids []string) map[string]string {
	ids = ids[:min(len(ids), maxNombres)]
	nombres := make([]string, len(ids))
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Go(func() {
			if p, err := d.PorID(ctx, id); err == nil {
				nombres[i] = cmp.Or(p.Nombre, p.Email)
			}
		})
	}
	wg.Wait()
	out := map[string]string{}
	for i, n := range nombres {
		if n != "" {
			out[ids[i]] = n
		}
	}
	return out
}

// Miembro es una persona de la agenda de la organización (`GET /directory`), con TODAS
// las direcciones en las que recibe dentro de Sytue —su buzón y sus alias— y no solo la
// principal: a quien se invita desde fuera, `email` es el de la invitación.
type Miembro struct {
	ID           string   `json:"user_id"`
	Email        string   `json:"email"`
	Emails       []string `json:"emails,omitempty"`
	Nombre       string   `json:"name,omitempty"`
	Departamento string   `json:"department,omitempty"`
	Puesto       string   `json:"title,omitempty"`
}

// Agenda es la primera página de la agenda de la organización, de hasta `limite`
// personas (el servicio admite 500).
func (d *Directorio) Agenda(ctx context.Context, limite int) ([]Miembro, error) {
	ms, _, err := d.pagina(ctx, limite, "")
	return ms, err
}

// Las páginas que sigue AgendaEntera: 10 de 500, las mismas que `/api/directorio` de Rooms.
const (
	paginaAgenda  = 500
	paginasAgenda = 10
)

// AgendaEntera sigue las páginas de la agenda hasta el tope, para que en una organización
// mediana nadie se quede sin su ficha.
func (d *Directorio) AgendaEntera(ctx context.Context) ([]Miembro, error) {
	var todos []Miembro
	cursor := ""
	for range paginasAgenda {
		ms, siguiente, err := d.pagina(ctx, paginaAgenda, cursor)
		if err != nil {
			return nil, err
		}
		todos = append(todos, ms...)
		if siguiente == "" {
			break
		}
		cursor = siguiente
	}
	return todos, nil
}

func (d *Directorio) pagina(ctx context.Context, limite int, cursor string) (ms []Miembro, siguiente string, err error) {
	q := url.Values{"limit": {strconv.Itoa(limite)}}
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	r, err := JSON[struct {
		Items     []Miembro `json:"items"`
		Siguiente string    `json:"nextCursor"` //nolint:tagliatelle // lo emite Sytue ID así
	}](ctx, d.c, Request{Path: "/directory", Query: q})
	return r.Items, r.Siguiente, err
}
