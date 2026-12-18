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

	"git.sytue.eu/sytue/one/apps/fyne/ui"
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
	{auth.ErrAuthorizationChanged, "auth.changed"},
	{auth.ErrLoginRequired, "auth.login"},
	{auth.ErrTrabajoSesion, "auth.work"},
	{auth.ErrSecretoLegadoCompartido, "auth.legacy_key"},
	{ajustes.ErrTrabajoCompartidoNoDisponible, "offline.shared"},
	{offline.ErrWorkPaused, "offline.paused"},
	{offline.ErrEncryptedStore, "offline.store"},
	{offline.ErrCacheKey, "offline.key"},
	{mx.ErrRecoveryRequired, "matrix.recovery"},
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
	var respuesta *api.Error
	if errors.As(err, &respuesta) {
		codigo := "http." + strconv.Itoa(respuesta.Status)
		if code := respuesta.Code(); codigoServicio.MatchString(code) {
			codigo += "." + code
		}
		return codigo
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
	var respuesta *api.Error
	if errors.As(err, &respuesta) {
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

// vacioDeFallo es lo que enseña una app de la bóveda que no pudo abrir o cargar
// (`fallar` del Drive y del correo): «no se ha podido» en rojo, con el código corto
// debajo. Salvo si una fusión tiene cerrada la organización (api.ErrFusionEnCurso):
// eso no es un fallo de nadie y basta con esperar, así que dice lo mismo que la
// puerta (vault.releaseMerging), sin tono de error ni código. Quien lo enseña pone
// «Reintentar» a mano; nada se repite solo, porque la fusión puede durar.
//
// Antes solo la puerta lo distinguía: si la fusión llegaba con la bóveda ya abierta
// (congelar la fuente en `legacy`, los secretos de la entrada del correo), la app
// pintaba un fallo con `source.merging` debajo.
func vacioDeFallo(translate func(string) string, donde string, err error) *ui.Vacio {
	if errors.Is(err, api.ErrFusionEnCurso) {
		return ui.NuevoVacio(translate("vault.releaseMerging"), "")
	}
	return ui.NuevoVacioError(translate("matrix.failed"), avisarFallo(donde, err)) // DS-06: es un fallo, no una lista vacía
}

// avisarFallo deja en el registro el código de un fallo que la pantalla enseña.
func avisarFallo(donde string, err error) string {
	codigo := CodigoFallo(err)
	if codigo != "" {
		slog.Warn("cifrado: "+donde+" no abrió", "codigo", codigo)
	}
	return codigo
}
