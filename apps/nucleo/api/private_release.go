// SPDX-License-Identifier: Apache-2.0
package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

var (
	// ErrReautenticacion: el servicio pide identificarse otra vez (RFC 9470,
	// `insufficient_user_authentication`). Se vuelve a entrar en Sytue ID y se repite.
	ErrReautenticacion = errors.New("api: hace falta volver a identificarse")
	// ErrFuenteCambiada: la fuente ya no está en la época que se vio. No se soltó nada.
	ErrFuenteCambiada = errors.New("api: la fuente del servidor ha cambiado")
)

// FuentePrivada lee la fuente de `scope` en el servicio `servicio` (su raíz,
// ServiceURL): su modo y, fuera de `legacy`, su época. Es la lectura con la que quien
// va a soltar fija la época que suelta (SoltarFuentePrivada).
func FuentePrivada(ctx context.Context, servicio string, s Session, scope storage.Scope) (storage.LegacyMigrationState, error) {
	if !scope.Valid() {
		return storage.LegacyMigrationState{}, storage.ErrRecord
	}
	return privateMigrationState(ctx, New(servicio+"/api/v1", s, nil), scope, scope.Product)
}

// SoltarFuentePrivada es «soltar la fuente» (ADR 0086): devuelve a `legacy` la
// fuente congelada o privada de `scope` en el servicio `servicio` (su raíz,
// ServiceURL), pero solo si sigue en la época `vista`, la que la persona vio al
// confirmar. Lo que se escribió en los dispositivos después de congelarse se pierde,
// y quien llama ya lo ha confirmado con la persona para ESA época.
//
// La época va en el cuerpo, con la confirmación explícita, y el servidor la compara
// en la misma transacción que suelta (`sytue_private_storage_release`, 409
// `private_storage_release_stale`): si otro dispositivo soltó esa época y empezó otra
// entre medias, no se suelta la nueva, que nadie ha visto, y devuelve
// ErrFuenteCambiada. Hasta el 2026-12-06 se mandaba la época que hubiera al leer, y
// quien repetía tras identificarse otra vez, o tras ErrFuenteCambiada, soltaba la de
// ese momento.
//
// Antes de pedirlo lee la fuente: ya en `legacy`, no hace nada (lo que se pedía ya
// está); en otra época, ErrFuenteCambiada sin pedir nada, para no mandar a
// identificarse otra vez por una época que ya no está. `vista` vacía es haberla visto
// en `legacy`. Sin una identificación reciente devuelve ErrReautenticacion: quien
// llama reidentifica y repite con la MISMA `vista`.
func SoltarFuentePrivada(ctx context.Context, servicio string, s Session, scope storage.Scope, vista string) error {
	if !scope.Valid() || vista != "" && !storage.MigrationEpoch(vista) {
		return storage.ErrRecord
	}
	c := New(servicio+"/api/v1", s, nil)
	state, err := privateMigrationState(ctx, c, scope, scope.Product)
	if err != nil {
		return err
	}
	switch {
	case state.Mode == "legacy":
		return nil
	case (state.Mode != "frozen" && state.Mode != "private") || !storage.MigrationEpoch(state.Epoch):
		return storage.ErrRecord
	case state.Epoch != vista:
		return ErrFuenteCambiada
	}
	request, err := privateAppRequest(scope, scope.Product, "/private-storage/migration/release")
	if err != nil {
		return err
	}
	request.Method = http.MethodPost
	request.Header.Set("Content-Type", "application/json")
	request.Body, _ = json.Marshal(struct {
		Epoch   string `json:"epoch"`
		Discard bool   `json:"discard_private_writes"`
	}{vista, true})
	answer, err := JSON[struct {
		Mode string `json:"mode"`
	}](ctx, c, request)
	var failure *Error
	switch {
	case errors.As(err, &failure) && failure.Status == http.StatusUnauthorized && failure.Code() == "insufficient_user_authentication":
		return ErrReautenticacion
	case errors.As(err, &failure) && failure.Status == http.StatusConflict && failure.Code() == "private_storage_release_stale":
		return ErrFuenteCambiada
	case err != nil:
		return err
	case answer.Mode != "legacy":
		return storage.ErrRecord
	}
	return nil
}
