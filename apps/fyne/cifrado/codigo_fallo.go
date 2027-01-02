// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

// El código corto de por qué el Drive (o la bóveda) no abrió, el mismo que la web
// enseña en «Más información» (`vaultFailureCode`): va debajo del aviso genérico y
// al registro, para saber en producción qué comprobación lo rechazó.
//
// Solo lleva lo que es fijo en el código: el error centinela, la comprobación de la
// importación (drive.ImportCheck), el estado HTTP y el código de error del
// servicio. Nunca mensajes, URLs, nombres ni identificadores de la persona.

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"strconv"

	"maunium.net/go/mautrix"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

var codigoServicio = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)

var centinelas = []struct {
	err    error
	codigo string
}{
	{privateDrive.ErrNotReady, "drive.not_ready"},
	// Antes que ErrConflict, que también es: el código de la web
	// (`PrivateDriveError('conflict', 'roots')`).
	{privateDrive.ErrRootsConflict, "drive.conflict.roots"},
	{privateDrive.ErrConflict, "drive.conflict"},
	{privateDrive.ErrSource, "drive.source"},
	{privateDrive.ErrClosed, "drive.closed"},
	{privateDrive.ErrVaultCopyInProgress, "drive.copy_in_progress"},
	{privateDrive.ErrVaultNotEmpty, "drive.vault_not_empty"},
	{pqvault.ErrSignin, "vault.signin"},
	{pqvault.ErrWrong, "vault.wrong"},
	{pqvault.ErrIdentity, "vault.identity"},
	{pqvault.ErrClosed, "vault.closed"},
	{pqvault.ErrChanged, "vault.changed"},
	{pqvault.ErrCopyInProgress, "vault.copy"},
	// Soltar la fuente al vaciar: ya no estaba en la época que se vio y no se soltó nada.
	{api.ErrFuenteCambiada, "source.changed"},
	// Soltar la fuente (a secas o al vaciar) con la organización en plena fusión: no se
	// soltó nada y la misma petición sirve cuando acabe. Quien lo enseña dice
	// `vault.releaseMerging`; el código es para el registro y «Más información».
	{api.ErrFusionEnCurso, "source.merging"},
	{api.ErrMatrixSSO, "matrix.sso"},
	{api.ErrOAuthDenied, "matrix.denied"},
	{auth.ErrAuthorizationChanged, "auth.changed"},
	{auth.ErrLoginRequired, "auth.login"},
	{auth.ErrTrabajoSesion, "auth.work"},
	{auth.ErrSecretoLegadoCompartido, "auth.legacy_key"},
	{ajustes.ErrTrabajoCompartidoNoDisponible, "offline.shared"},
	{offline.ErrWorkPaused, "offline.paused"},
	{offline.ErrEncryptedStore, "offline.store"},
	{offline.ErrCacheKey, "offline.key"},
	{mx.ErrRecoveryRequired, "matrix.recovery"},
	{mx.ErrRecoveryExists, "matrix.recovery_exists"},
	{mx.ErrIdentity, "matrix.identity"},
	{mx.ErrSecureStore, "matrix.store"},
	{mx.ErrDeviceInUse, "matrix.in_use"},
	{mx.ErrDeviceLost, "matrix.device_lost"},
	{mx.ErrClosed, "matrix.closed"},
	{mx.ErrNotReady, "matrix.not_ready"},
	{mx.ErrUnverified, "matrix.unverified"},
	{mautrix.MUnknownToken, "matrix.token"},
	{ErrPrivateResources, "resources"},
	{storage.ErrRecord, "record"},
	{context.Canceled, "canceled"},
	{context.DeadlineExceeded, "timeout"},
}

// CodigoFallo es el código corto de `err` (vacío sin error).
func CodigoFallo(err error) string {
	if err == nil {
		return ""
	}
	if check := privateDrive.ImportCheck(err); check != "" {
		return "drive.import." + check
	}
	// La clave de firma de la bóveda no es la activa en Sytue ID: el mismo código
	// que la web (`vault.unavailable.signing_put_400_vault_key_proof`…), con qué
	// contestó Sytue ID. Antes salía `other` y no decía nada.
	var firma *pqvault.SigningKeyError
	if errors.As(err, &firma) && codigoServicio.MatchString(firma.Check) {
		return "vault.unavailable." + firma.Check
	}
	if errors.Is(err, pqvault.ErrSigningKey) {
		return "vault.unavailable.signing"
	}
	for _, c := range centinelas {
		if errors.Is(err, c.err) {
			return c.codigo
		}
	}
	if respuesta, ok := errors.AsType[*api.Error](err); ok {
		codigo := "http." + strconv.Itoa(respuesta.Status)
		if code := respuesta.Code(); codigoServicio.MatchString(code) {
			codigo += "." + code
		}
		return codigo
	}
	var matrixHTTP mautrix.HTTPError
	if errors.As(err, &matrixHTTP) && matrixHTTP.Response != nil && matrixHTTP.Response.StatusCode > 0 {
		return "matrix.http." + strconv.Itoa(matrixHTTP.Response.StatusCode)
	}
	var red net.Error
	if errors.As(err, &red) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return "network"
	}
	return "other"
}

// ajenosALoGuardado son los centinelas de los fallos que no vienen de lo que guarda
// la bóveda: la sesión que hay que renovar, el trabajo en pausa, un plazo vencido, la
// bóveda que otro dispositivo copia o que cambió mientras se abría, y la organización
// en plena fusión (api.ErrFusionEnCurso: un centinela, no el *api.Error de un 503,
// así que la regla de los 5xx de abajo no la cuenta).
var ajenosALoGuardado = []error{
	context.Canceled, context.DeadlineExceeded, offline.ErrWorkPaused,
	offline.ErrCacheKey, ajustes.ErrTrabajoCompartidoNoDisponible,
	auth.ErrLoginRequired, auth.ErrAuthorizationChanged,
	auth.ErrTrabajoSesion, auth.ErrSecretoLegadoCompartido,
	pqvault.ErrSignin, pqvault.ErrClosed, pqvault.ErrChanged, pqvault.ErrCopyInProgress,
	api.ErrFusionEnCurso,
}

// falloAjenoALoGuardado dice si `err` no viene de lo que guarda la bóveda sino de la
// red, del servidor, de la sesión o del acceso de la cuenta: «Reintentar» (o volver a
// entrar, o que alguien devuelva el acceso) lo arregla y vaciar no. Ante uno así no
// se ofrece vaciar una bóveda que sí abrió: borraría lo que solo está en ella (en
// Mail, el correo recibido desde que la cuenta pasó a la bóveda) por un corte de red.
//
// Lo que no se reconoce cuenta como de lo guardado, a propósito: para un fallo que
// no se va, vaciar sigue siendo la salida, y nadie se queda sin ninguna.
func falloAjenoALoGuardado(err error) bool {
	if err == nil {
		return false
	}
	for _, ajeno := range ajenosALoGuardado {
		if errors.Is(err, ajeno) {
			return true
		}
	}
	if respuesta, ok := errors.AsType[*api.Error](err); ok {
		// 401 y 403: la sesión o el acceso. 408, 425 y 429: el servidor pide esperar.
		// 5xx: el servidor no pudo. Un 4xx de otro tipo puede ser lo guardado (una
		// fuente que ya no está, un estado que no cuadra).
		switch respuesta.Status {
		case http.StatusUnauthorized, http.StatusForbidden, http.StatusRequestTimeout, http.StatusTooEarly, http.StatusTooManyRequests:
			return true
		}
		return respuesta.Status >= http.StatusInternalServerError
	}
	// Sin respuesta del servidor: la red (incluido *url.Error de net/http).
	var red net.Error
	return errors.As(err, &red) || errors.Is(err, io.ErrUnexpectedEOF)
}

// avisarFallo deja en el registro el código de un fallo que la pantalla enseña.
func avisarFallo(donde string, err error) string {
	codigo := CodigoFallo(err)
	if codigo != "" {
		slog.Warn("cifrado: "+donde+" no abrió", "codigo", codigo)
	}
	return codigo
}
