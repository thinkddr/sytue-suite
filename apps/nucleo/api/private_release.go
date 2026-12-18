// SPDX-License-Identifier: Apache-2.0
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

var (
	// ErrReautenticacion: el servicio pide identificarse otra vez (RFC 9470,
	// `insufficient_user_authentication`). Se vuelve a entrar en Sytue ID y se repite.
	ErrReautenticacion = errors.New("api: hace falta volver a identificarse")
	// ErrFuenteCambiada: la fuente ya no está en la época que se vio. No se soltó nada.
	ErrFuenteCambiada = errors.New("api: la fuente del servidor ha cambiado")
	// ErrFusionEnCurso: una fusión tiene cerrada la organización (503
	// `private_storage_admission_closed`) y el servicio no admite cambios de
	// almacenamiento privado hasta que acabe. No se soltó nada, y la misma petición
	// sirve cuando termine. No es un fallo de nadie: quien lo muestre dice que se
	// está fusionando la organización (`vault.releaseMerging`), no «no se ha podido».
	ErrFusionEnCurso = errors.New("api: se está fusionando la organización")
)

// falloDeSoltar traduce los rechazos de soltar la fuente que quien llama distingue
// (ErrReautenticacion, ErrFuenteCambiada, ErrFusionEnCurso); nil si es cualquier
// otro. Lo usan soltar por su ruta (soltarFuente) y vaciar el Drive soltando en el
// mismo paso (vaciadoQueSoltabaFallo), que contestan con los mismos códigos
// (platform/pkg/soltarfuente.ErrorDeSoltar): si cada uno los traducía por su
// cuenta, un código nuevo llegaba a uno y no al otro.
func falloDeSoltar(err error) error {
	var failure *Error
	if !errors.As(err, &failure) {
		return nil
	}
	switch {
	case failure.Status == http.StatusUnauthorized && failure.Code() == "insufficient_user_authentication":
		return ErrReautenticacion
	case failure.Status == http.StatusConflict && failure.Code() == "private_storage_release_stale":
		return ErrFuenteCambiada
	case esFusionEnCurso(failure):
		return ErrFusionEnCurso
	}
	return nil
}

// esFusionEnCurso dice si el servicio contestó que una fusión tiene cerrada la
// organización (503 `private_storage_admission_closed`, la valla de admisión).
func esFusionEnCurso(failure *Error) bool {
	return failure.Status == http.StatusServiceUnavailable && failure.Code() == "private_storage_admission_closed"
}

// enFusion traduce a ErrFusionEnCurso el 503 de la valla de admisión en una
// escritura que no suelta nada: registrar en la bóveda, darle o vaciarle las
// claves (también la de firma que se añade al abrir) o poner y retirar su marca
// de copia. Antes solo se traducía al soltar (falloDeSoltar), y en lo demás la
// pantalla enseñaba un fallo genérico donde basta con esperar.
//
// Envuelve la respuesta, a diferencia de falloDeSoltar: quien ya miraba el *Error
// (un 5xx que se vuelve a intentar más tarde, el código del registro) lo sigue
// viendo igual, y quien lo enseña lo reconoce con errors.Is.
func enFusion(err error) error {
	var failure *Error
	if errors.As(err, &failure) && esFusionEnCurso(failure) {
		return fmt.Errorf("%w: %w", ErrFusionEnCurso, err)
	}
	return err
}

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
	return soltarFuente(ctx, New(servicio+"/api/v1", s, nil), scope, vista)
}

// soltarFuente es SoltarFuentePrivada sobre un cliente ya hecho (la raíz /api/v1 del
// servicio): la usa también el vaciado del Drive contra un servicio anterior a D17
// (PutPQVaultKey), que no sabe soltar en el mismo paso.
func soltarFuente(ctx context.Context, c *Client, scope storage.Scope, vista string) error {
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
	if fallo := falloDeSoltar(err); fallo != nil {
		return fallo
	}
	switch {
	case err != nil:
		return err
	case answer.Mode != "legacy":
		return storage.ErrRecord
	}
	return nil
}
