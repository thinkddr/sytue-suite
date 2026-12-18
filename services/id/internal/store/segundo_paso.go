// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
)

// El segundo paso del inicio de sesión, según lo que la cuenta tiene de verdad (D25).
//
// `mfa_enabled` decide si el login pide el segundo paso (handleLoginSubmit), y el
// paso acepta el código de la aplicación de autenticación o cualquier passkey: el
// formulario ofrece las dos (passkeyBlockHTML), y la passkey abre sesión tenga o no
// verificación de usuario, que Sytue ID no guarda por credencial sino que mira en
// cada entrada. Registrar una passkey lo enciende (webauthn.go) y confirmar el TOTP
// también (activateTOTP).
//
// Apagarlo era otra cosa: desactivar el TOTP lo bajaba siempre, aunque quedaran
// passkeys, y una cuenta con el segundo paso solo por passkey no lo podía apagar de
// ninguna forma (quitar la última se negaba y desactivar contestaba que no había
// TOTP). Ahora quien quita un factor no decide el valor: se recalcula de lo que
// queda, en la misma transacción.

// FactoresDeEntrada es lo que le queda a una cuenta tras un cambio en sus factores.
type FactoresDeEntrada struct {
	// ConContrasena: la cuenta tiene contraseña con la que entrar.
	ConContrasena bool
	// ConSSO: la cuenta está enlazada a un proveedor de identidad (OIDC o SAML) de su
	// organización que está habilitado, y entra por él sin contraseña de Sytue.
	ConSSO bool
	// TOTP: la aplicación de autenticación está confirmada.
	TOTP bool
	// Passkeys: cuántas passkeys le quedan.
	Passkeys int
}

// SegundoPaso dice si queda algo con lo que cumplir el segundo paso: el código de la
// aplicación o una passkey. Es el valor que toma `mfa_enabled`.
func (f FactoresDeEntrada) SegundoPaso() bool { return f.TOTP || f.Passkeys > 0 }

// SinFormaDeEntrar dice si la cuenta se queda sin nada con lo que entrar: sin
// contraseña, sin el SSO de su organización y sin passkey. El TOTP no cuenta, porque
// es un segundo paso y no abre sesión por sí solo.
//
// El SSO sí cuenta. Antes una cuenta federada con TOTP no podía quitar su única
// passkey (ni siquiera la de un autenticador perdido, que abre sesión por sí solo), y
// el texto de la negativa le decía que «no podría entrar», que es falso: entra por su
// proveedor. Lo que se lleva la última passkey con sobre es otra cosa —su sobre de la
// clave de desbloqueo, que deja la lápida (retirarSobresSinPasskey, ADR 0084)— y lo
// avisa «Mi cuenta» antes de quitarla, como en cualquier cuenta.
func (f FactoresDeEntrada) SinFormaDeEntrar() bool {
	return !f.ConContrasena && !f.ConSSO && f.Passkeys == 0
}

// BloquearFactores bloquea la fila de la cuenta hasta el final de la transacción y
// devuelve su `mfa_enabled` de ahora. Va ANTES de tocar ningún factor: dos cambios a
// la vez (quitar las dos últimas passkeys, o el TOTP y la última passkey) leerían
// cada uno el factor que el otro está quitando, y la cuenta acabaría sin forma de
// entrar o con `mfa_enabled` encendido sin nada detrás, que es un paso imposible.
// Con el cerrojo primero, el segundo espera y sus lecturas, que son sentencias
// nuevas, ya ven lo que hizo el primero. Solo dentro de una transacción.
//
// FOR NO KEY UPDATE y no FOR UPDATE: los dos se excluyen entre sí, así que las bajas
// siguen en fila, pero el segundo además choca con el FOR KEY SHARE que toma Postgres
// al comprobar una clave ajena a `users`. PutUnlockEnvelope toma primero el cerrojo
// de aviso de los sobres y luego inserta en `e2e_unlock_envelopes` (FK a users), y
// quitar una passkey toma esta fila y luego ese cerrojo (retirarSobresSinPasskey): con
// FOR UPDATE, un sobre nuevo en una pestaña y una baja en otra se esperaban la una a
// la otra y Postgres abortaba una con 40P01, un 500 para la persona.
func (s *Store) BloquearFactores(ctx context.Context, q pg.Querier, userID string) (bool, error) {
	var mfa bool
	err := q.QueryRow(ctx, `SELECT mfa_enabled FROM users WHERE id = $1 FOR NO KEY UPDATE`, userID).Scan(&mfa)
	return mfa, errf("BloquearFactores", err)
}

// FactoresDe lee lo que la cuenta tiene ahora para entrar. En la misma transacción
// que el cambio, tras BloquearFactores.
func (s *Store) FactoresDe(ctx context.Context, q pg.Querier, userID string) (FactoresDeEntrada, error) {
	const sql = `SELECT coalesce(u.password_hash, '') <> '',
			EXISTS (SELECT 1 FROM federated_identities fi
				JOIN identity_providers ip ON ip.id = fi.provider_id
				WHERE fi.user_id = u.id AND ip.enabled),
			EXISTS (SELECT 1 FROM totp_secrets WHERE user_id = u.id AND confirmed),
			(SELECT count(*) FROM webauthn_credentials WHERE user_id = u.id)
		FROM users u WHERE u.id = $1`
	var f FactoresDeEntrada
	err := q.QueryRow(ctx, sql, userID).Scan(&f.ConContrasena, &f.ConSSO, &f.TOTP, &f.Passkeys)
	return f, errf("FactoresDe", err)
}

// RecalcularSegundoPaso deja `mfa_enabled` en lo que la cuenta tiene y devuelve lo
// que le queda. En la misma transacción que quita el factor, tras BloquearFactores.
//
// El valor lo decide SegundoPaso, en Go, y no una expresión en el SQL: así la regla
// está en un solo sitio y su prueba unitaria (TestElSegundoPasoEsLoQueQueda) vigila
// lo que se guarda, no una copia que podría decir otra cosa.
func (s *Store) RecalcularSegundoPaso(ctx context.Context, q pg.Querier, userID string) (FactoresDeEntrada, error) {
	f, err := s.FactoresDe(ctx, q, userID)
	if err != nil {
		return f, err
	}
	return f, s.SetMFAEnabled(ctx, q, userID, f.SegundoPaso())
}
