// SPDX-License-Identifier: Apache-2.0
//go:build js && wasm

// Command mail-wasm loads the original Mail application only when Mail opens.
// SDK storage encryption remains owned by the suite's canonical crypto kernel;
// this module uses the same scoped host-port protocol and Go domain sources.
package main

import (
	"context"
	"syscall/js"

	"git.sytue.eu/sytue/one/apps/nucleo/autorizacion"
	"git.sytue.eu/sytue/one/apps/nucleo/fallo"
	privateMail "git.sytue.eu/sytue/one/apps/nucleo/mail"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	contract "git.sytue.eu/sytue/one/apps/nucleo/storage/ingress"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/keyring"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
	"git.sytue.eu/sytue/one/apps/nucleo/webport"
)

var (
	coreSources           = webport.NewSources()
	corePolicies          = webport.NewPolicies()
	corePortRevocations   = webport.PortRevocations{corePolicies.RevokePort}
	asyncDomainOperations = map[string]func(context.Context, js.Value) (any, error){
		"core.source.read":           coreSources.ReadJS,
		"core.source.finalize":       coreSources.FinalizeJS,
		"core.publication.authorize": corePolicies.AuthorizeJS,
	}
)

// `mail.capabilities` también aquí, y no solo en el núcleo completo: el correo de la
// bóveda tiene este módulo abierto y no necesita arrancar un `core` para preguntarla.
func init() {
	asyncDomainOperations["mail.capabilities"] = func(ctx context.Context, req js.Value) (any, error) {
		return webport.MailCapabilitiesJS(ctx, req, coreSources, corePolicies)
	}
}

// Los errores centinela del correo con su nombre fijo: salen en «Más información»
// (`prepare/mail.motor.error.Error.crypto_rejected.core.abrir.preparar.entrada_no_lista.no_listo`).
func init() {
	fallo.Conocido(privateMail.ErrNotReady, "no_listo")
	fallo.Conocido(privateMail.ErrRecord, "registro_correo")
	fallo.Conocido(privateMail.ErrConflict, "conflicto")
	fallo.Conocido(privateMail.ErrClosed, "cerrado")
	fallo.Conocido(privateMail.ErrNotFound, "no_encontrado")
	fallo.Conocido(storage.ErrRecord, "registro")
	fallo.Conocido(pqvault.ErrChanged, "boveda_cambiada")
	fallo.Conocido(offline.ErrWorkPaused, "trabajo_pausado")
	fallo.Conocido(offline.ErrWorkClosed, "trabajo_cerrado")
	fallo.Conocido(offline.ErrWorkLease, "sin_arrendamiento")
	// La sesión que hay que renovar y la identidad que cambió: con nombre, la web los ve
	// ajenos a lo guardado (`centinelasAjenos` en @sytue/offline/vault) y no ofrece
	// vaciar el correo por un inicio de sesión caducado, como el nativo
	// (`ajenosALoGuardado` en apps/fyne/cifrado). Sin él, el motivo se quedaba en el paso
	// y contaba como de lo guardado.
	fallo.Conocido(autorizacion.ErrLoginRequired, "sin_sesion")
	fallo.Conocido(autorizacion.ErrAuthorizationChanged, "identidad_cambiada")
	// Los del alta de la clave de entrada (`inscripcion`): sin nombre, el motivo se
	// quedaba en el paso y no decía si el servidor lo revocó o faltaba la clave.
	fallo.Conocido(contract.ErrContract, "contrato")
	fallo.Conocido(contract.ErrRevoked, "revocado")
	fallo.Conocido(contract.ErrClaim, "reclamacion")
	fallo.Conocido(contract.ErrReceipt, "recibo_requerido")
	fallo.Conocido(contract.ErrEnrollmentEpoch, "epoca_del_alta")
	fallo.Conocido(keyring.ErrRecoveryRequired, "sin_clave")
	fallo.Conocido(keyring.ErrUnverified, "clave_no_verificada")
}

func main() {
	webport.Serve(webport.Module{ID: "mail", Version: 1, Execute: func(string, js.Value) (any, error) { return nil, webport.ErrRejected }, Async: asyncDomainOperations, RevokePort: corePortRevocations.Revoke})
}
