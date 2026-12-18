// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// RoomsAccessGuard revokes independent Matrix sessions before ID confirms a
// suspension or an organization departure. ID never holds Matrix message keys
// or the Synapse administrator token.
func RoomsAccessGuard(baseURL, secret string) (store.ExternalAccessGuard, error) {
	if baseURL == "" && secret == "" {
		return store.ExternalAccessGuard{}, nil
	}
	u, err := url.Parse(baseURL)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
		(u.Scheme != "https" && u.Scheme != "http") || secret == "" {
		return store.ExternalAccessGuard{}, errors.New("rooms lifecycle URL and secret must be configured together")
	}
	client := &http.Client{
		Timeout:       10 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
	}
	call := func(ctx context.Context, path string, change store.MatrixAccessChange) error {
		b, err := json.Marshal(change)
		if err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(baseURL, "/")+path, bytes.NewReader(b))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+secret)
		req.Header.Set("Content-Type", "application/json")
		// Una revocación que espera la respuesta para decidir lo dice, para que
		// Rooms deshaga lo que marcó si Synapse falla: aquí no va a cambiar nada y
		// se compensa. Lo que entrega el outbox nunca la lleva (store.MatrixAccessChange).
		if change.Sincrona {
			httpx.MarcarOrdenSincrona(req)
		}
		// Los dos fallos llevan store.ErrRoomsNoContesta, para que quien responde
		// diga la causa, y lo que pasó, para el registro y el last_error del
		// outbox: no es lo mismo un Rooms caído que un 409 que no se va a arreglar
		// solo (un usuario de Synapse con rol de administrador).
		res, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("%w: sin respuesta: %w", store.ErrRoomsNoContesta, err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusNoContent {
			return fmt.Errorf("%w: respondió %d", store.ErrRoomsNoContesta, res.StatusCode)
		}
		return nil
	}
	return store.ExternalAccessGuard{
		Apply: func(ctx context.Context, change store.MatrixAccessChange) error {
			path := "/internal/matrix/account-access"
			if change.Tenant != "" {
				path = "/internal/matrix/tenant-access"
			}
			return call(ctx, path, change)
		},
	}, nil
}

// RepartidorMatrix es el repartidor del outbox de Sytue ID que entrega a Rooms
// los cambios de acceso a Matrix: las activaciones, las revocaciones que una
// baja pedida por la persona dejó sin confirmar (store.revocarCuentaSinEsperar)
// y las retiradas de los miembros de una organización que se eliminó sin esperar
// porque su retirada ya se había confirmado (store.encolarRetiradaDeOrganizacion),
// con el mismo guardián que las manda en el momento. Vive aquí y no en cmd/id
// para que las pruebas recorran el cableado de verdad, y no uno hecho a mano.
func RepartidorMatrix(pool *pg.Pool, guard store.ExternalAccessGuard) *events.Dispatcher {
	return events.NewDispatcher(pool, entregarAccesoMatrix(guard), configRepartidorMatrix())
}

// entregarAccesoMatrix es lo que el repartidor hace con cada fila: la deshace en
// el cambio que se encoló y se lo pasa al guardián, que elige la ruta de Rooms
// por el Tenant (account-access para la cuenta entera, tenant-access para una
// organización). Si no se puede leer, el error queda en last_error de la fila.
func entregarAccesoMatrix(guard store.ExternalAccessGuard) events.Handler {
	return func(ctx context.Context, ev events.Event) error {
		var change store.MatrixAccessChange
		if err := json.Unmarshal(ev.Payload, &change); err != nil {
			return err
		}
		return guard.Apply(ctx, change)
	}
}

// configRepartidorMatrix son los eventos que entrega y cómo. Rooms ordena por
// versión: una entrega repetida no hace nada. Sin límite de intentos: una
// revocación que no llega deja la purga de esa cuenta esperando, y una
// activación que no llega, a alguien sin Rooms.
func configRepartidorMatrix() events.DispatcherConfig {
	return events.DispatcherConfig{
		Channels:     []events.Channel{store.MatrixAccessChannel},
		Types:        store.TiposDeAccesoMatrix(),
		PollInterval: time.Second,
		MaxAttempts:  -1,
	}
}

// errRevocacionSinConfirmar es la respuesta de una operación de administración
// que sigue fallando cerrada —suspender, cerrar, quitar de la organización o
// bloquear desde la plataforma— cuando Rooms no confirma la revocación de Matrix.
// Antes era un 500 sin causa; un 503 con código dice que no ha cambiado nada y
// que se puede repetir cuando Rooms vuelva.
var errRevocacionSinConfirmar = httpx.ErrUnavailable.WithCode("matrix_revocation_unconfirmed").WithMessage(
	"Rooms did not confirm that this person's access to Rooms was withdrawn, so nothing was changed. Try again when Rooms is back.")

// errorDeRevocacion traduce el error de una operación que revoca acceso a Matrix
// y falla cerrada: 503 matrix_revocation_unconfirmed si fue Rooms, y si no el 500
// de siempre.
func errorDeRevocacion(err error) *httpx.Error {
	if errors.Is(err, store.ErrRoomsNoContesta) {
		return errRevocacionSinConfirmar.Wrap(err)
	}
	return httpx.ErrInternal.Wrap(err)
}
