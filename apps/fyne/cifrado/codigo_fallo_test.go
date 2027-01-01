// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"maunium.net/go/mautrix"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

// El código del fallo es corto, fijo y sin nada de la persona: ni el texto del
// error, ni la URL, ni el cuerpo de la respuesta salvo el código del servicio.
func TestCodigoFalloSoloLlevaLoFijo(t *testing.T) {
	secreto := "https://drive.example/api/v1/private-storage/migration/7f1e2d3c?nombre=informe-secreto.pdf"
	casos := []struct {
		err  error
		want string
	}{
		{nil, ""},
		{privateDrive.ErrNotReady, "drive.not_ready"},
		{fmt.Errorf("envuelto: %w", privateDrive.ErrConflict), "drive.conflict"},
		// Dos raíces, con el código de la web. VISTO EN ROJO (2026-12-07): sin su entrada,
		// «CodigoFallo(árbol: drive: multiple private revisions require resolution: more
		// than one private root) = "drive.conflict", quiero "drive.conflict.roots"».
		{fmt.Errorf("árbol: %w", privateDrive.ErrRootsConflict), "drive.conflict.roots"},
		{&privateDrive.ImportError{Check: "row_heads", Err: privateDrive.ErrConflict}, "drive.import.row_heads"},
		{pqvault.ErrWrong, "vault.wrong"},
		// Vaciar el Drive no soltó la fuente porque ya estaba en otra época. VISTO EN ROJO
		// (2026-12-06): «CodigoFallo(antes de vaciar: api: la fuente del servidor ha
		// cambiado) = "other", quiero "source.changed"».
		{fmt.Errorf("antes de vaciar: %w", api.ErrFuenteCambiada), "source.changed"},
		// Vaciar el Drive no soltó la fuente porque una fusión tiene cerrada la
		// organización (503 private_storage_admission_closed). VISTO EN ROJO
		// (2026-12-13): «CodigoFallo(vaciar: api: se está fusionando la organización) =
		// "other", quiero "source.merging"».
		{fmt.Errorf("vaciar: %w", api.ErrFusionEnCurso), "source.merging"},
		// La clave de firma, con lo que contestó Sytue ID: el mismo código que la web.
		{&pqvault.SigningKeyError{Check: "signing_put_400_vault_key_proof"}, "vault.unavailable.signing_put_400_vault_key_proof"},
		{fmt.Errorf("envuelto: %w", &pqvault.SigningKeyError{Check: "signing_missing"}), "vault.unavailable.signing_missing"},
		{&pqvault.SigningKeyError{Check: secreto}, "vault.unavailable.signing"},
		{pqvault.ErrSigningKey, "vault.unavailable.signing"},
		{offline.ErrCacheKey, "offline.key"},
		{auth.ErrTrabajoSesion, "auth.work"},
		{auth.ErrSecretoLegadoCompartido, "auth.legacy_key"},
		{ajustes.ErrTrabajoCompartidoNoDisponible, "offline.shared"},
		{context.Canceled, "canceled"},
		{&api.Error{Status: 409, URL: secreto, Body: `{"error":{"code":"private_storage_snapshot_changed","message":"` + secreto + `"}}`}, "http.409.private_storage_snapshot_changed"},
		{&api.Error{Status: 400, URL: secreto, Body: `{"error":{"code":"` + secreto + `"}}`}, "http.400"},
		{api.ErrMatrixSSO, "matrix.sso"},
		{mx.ErrDeviceLost, "matrix.device_lost"},
		{mx.ErrSecureStore, "matrix.store"},
		{mautrix.MUnknownToken, "matrix.token"},
		{mautrix.HTTPError{Response: &http.Response{StatusCode: http.StatusBadGateway}, RespError: &mautrix.RespError{Err: secreto}}, "matrix.http.502"},
		{io.EOF, "network"},
		{errors.New(secreto), "other"},
	}
	for _, c := range casos {
		got := CodigoFallo(c.err)
		if got != c.want {
			t.Errorf("CodigoFallo(%v) = %q, quiero %q", c.err, got, c.want)
		}
		if strings.Contains(got, "informe") || strings.Contains(got, "drive.example") {
			t.Errorf("el código deja ver datos: %q", got)
		}
	}
}

// Una fusión que tiene cerrada la organización (api.ErrFusionEnCurso) no viene de lo
// que guarda la bóveda: se arregla esperando a que acabe, no vaciando. Hoy solo sale de
// soltar la fuente (a secas o al vaciar, que ya ofrece repetirlo por haberse
// confirmado), pero si un día sale al abrir, «Vaciar» no debe ofrecerse por ella.
//
// VISTO EN ROJO (2026-12-13) sin ella en ajenosALoGuardado: «vaciar: api: se está
// fusionando la organización cuenta como de lo guardado».
func TestFalloAjenoALoGuardadoCuentaLaFusion(t *testing.T) {
	err := fmt.Errorf("vaciar: %w", api.ErrFusionEnCurso)
	if !falloAjenoALoGuardado(err) {
		t.Fatalf("%v cuenta como de lo guardado", err)
	}
}
