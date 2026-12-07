// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package matrix

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/purgatenant"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
)

// LAS SALAS DE UN TENANT PURGADO (ADR 0054, enmienda del 2026-12-04). La purga de
// Sytue ID borra las filas de Rooms, y con ellas lo único que dice qué salas de
// Synapse eran de la organización: las de sus canales, los borradores, las llamadas
// y el almacenamiento privado de cada persona y producto. Lo que hay dentro es texto
// cifrado, pero sigue siendo suyo y seguía en Synapse para siempre. El gancho de la
// base (mig 0086) anota cada sala en la orden de purga como `matrix-room:<id>`, y el
// trabajador de purga de Rooms la borra aquí.
//
// Las cuentas de Matrix NO se desactivan: son de la persona, no de la organización
// (la misma cuenta está en todas las suyas), y desactivarlas borraría su recuperación
// y su firma cruzada (access.go).

// PrefijoSala es la forma de la clave que el gancho anota por cada sala.
const PrefijoSala = "matrix-room:"

// Lo que BorrarSala espera a que Synapse termine: el borrado de la v2 corre en
// segundo plano, y una sala pequeña se va en menos de un segundo. Si tarda más no
// se le espera: la orden se queda abierta y la pasada siguiente lo comprueba. Esperar
// más multiplicaría por cada sala de la organización lo que dura una pasada.
const (
	esperaBorradoSala = 5 * time.Second
	cadaBorradoSala   = 250 * time.Millisecond
)

// salaValida es la forma de un id de sala de esta instalación: el de la versión 12
// (sin servidor) o el de antes, con el nuestro. La misma comprobación que el alta,
// más la barra: el id va en la ruta de la API de administración.
func (c *Client) salaValida(room string) bool {
	return modernRoomID.MatchString(room) ||
		(strings.HasPrefix(room, "!") && strings.HasSuffix(room, ":"+c.cfg.ServerName) && !strings.ContainsAny(room, "\r\n\x00/"))
}

// BorrarSala borra de Synapse una sala de un tenant purgado: sus eventos, su estado
// y sus alias. Los alias son deterministas (`#drafts_<tenant>_<sujeto>`): si
// quedaran, una organización nueva con el mismo slug abriría la sala vieja en vez
// de crear la suya. Solo da la sala por borrada cuando Synapse ya no la conoce; si
// sigue ahí, o Synapse no contesta, devuelve un error y la orden se queda abierta.
// Una sala que ya no existe es un éxito: repetir es seguro.
func (c *Client) BorrarSala(ctx context.Context, room string) error {
	if !c.salaValida(room) {
		return fmt.Errorf("matrix: id de sala no válido para borrar: %q", room)
	}
	existe := func() (bool, error) {
		err := c.call(ctx, http.MethodGet, "/_synapse/admin/v1/rooms/"+url.PathEscape(room), nil, nil)
		if errors.Is(err, domain.ErrNotFound) {
			return false, nil
		}
		if err != nil {
			return false, fmt.Errorf("matrix: comprobar la sala %s: %w", room, err)
		}
		return true, nil
	}
	if ok, err := existe(); err != nil || !ok {
		return err
	}
	c.borrarAlias(ctx, room)
	// purge: que no quede rastro en la base de Synapse. block: no; nadie va a volver
	// a crear ese id, y bloquearlo dejaría justo la fila que se quiere quitar. Un
	// borrado que ya estaba en curso contesta 400: lo que vale es comprobarlo abajo.
	_ = c.call(ctx, http.MethodDelete, "/_synapse/admin/v2/rooms/"+url.PathEscape(room),
		map[string]bool{"purge": true, "block": false}, nil)
	espera, cada := c.esperaBorrado, c.cadaBorrado
	if espera <= 0 || cada <= 0 {
		espera, cada = esperaBorradoSala, cadaBorradoSala
	}
	limite := time.Now().Add(espera)
	for {
		if ok, err := existe(); err != nil || !ok {
			return err
		}
		if time.Now().After(limite) {
			return fmt.Errorf("matrix: la sala %s se sigue borrando en Synapse", room)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(cada):
		}
	}
}

// borrarAlias quita los alias locales de la sala antes de borrarla. La purga de
// Synapse también los borra, pero el alias es justo lo que llevaría a otra
// organización a esta sala, y no se deja a lo que haga cada versión. Si no se pueden
// listar se sigue: el borrado se los lleva igual.
func (c *Client) borrarAlias(ctx context.Context, room string) {
	var lista struct {
		Aliases []string `json:"aliases"`
	}
	if c.call(ctx, http.MethodGet, "/_matrix/client/v3/rooms/"+url.PathEscape(room)+"/aliases", nil, &lista) != nil {
		return
	}
	for _, a := range lista.Aliases {
		if !strings.HasPrefix(a, "#") || !strings.HasSuffix(a, ":"+c.cfg.ServerName) {
			continue
		}
		_ = c.call(ctx, http.MethodDelete, "/_matrix/client/v3/directory/room/"+url.PathEscape(a), nil, nil)
	}
}

// borradorDeSalas es lo que el almacén de la purga necesita del cliente.
type borradorDeSalas interface {
	BorrarSala(ctx context.Context, room string) error
}

// AlmacenDePurga es el almacén del trabajador de purga de Rooms: los objetos (las
// grabaciones) van al de siempre y las claves `matrix-room:` a Synapse.
type AlmacenDePurga struct {
	Objetos purgatenant.Almacen
	Salas   borradorDeSalas
}

var _ purgatenant.Almacen = AlmacenDePurga{}

// NuevoAlmacenDePurga junta el almacén de objetos de Rooms con su cliente de Matrix.
func NuevoAlmacenDePurga(objetos purgatenant.Almacen, c *Client) AlmacenDePurga {
	a := AlmacenDePurga{Objetos: objetos}
	if c != nil {
		a.Salas = c
	}
	return a
}

// BorrarTenant borra los objetos del tenant.
func (a AlmacenDePurga) BorrarTenant(ctx context.Context, t tenancy.Tenant) (int, error) {
	return a.Objetos.BorrarTenant(ctx, t)
}

// BorrarPrefijo borra los objetos de un prefijo.
func (a AlmacenDePurga) BorrarPrefijo(ctx context.Context, prefijo string) (int, error) {
	return a.Objetos.BorrarPrefijo(ctx, prefijo)
}

// BorrarClave borra una sala de Synapse si la clave es `matrix-room:<id>`, y si no,
// el objeto. Sin cliente de Matrix una sala anotada no se da por borrada: estaba en
// Synapse cuando se anotó, y la orden se queda abierta hasta que alguien lo mire.
func (a AlmacenDePurga) BorrarClave(ctx context.Context, clave string) error {
	sala, esSala := strings.CutPrefix(clave, PrefijoSala)
	if !esSala {
		return a.Objetos.BorrarClave(ctx, clave)
	}
	if a.Salas == nil {
		return fmt.Errorf("matrix: la sala %s es del tenant purgado y no hay Synapse configurado para borrarla", sala)
	}
	return a.Salas.BorrarSala(ctx, sala)
}
