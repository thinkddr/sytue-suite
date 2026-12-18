// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import "testing"

// `mfa_enabled` es lo que la cuenta tiene, no lo que dejó quien quitó el último
// factor: el TOTP o cualquier passkey lo encienden, y sin ninguno de los dos se
// apaga. Y una cuenta sin contraseña y sin passkey se queda sin forma de entrar por
// Sytue ID, tenga o no TOTP, que solo es un segundo paso.
//
// VISTO EN ROJO (2026-12-13): con SegundoPaso() devolviendo solo f.TOTP (lo que hacía
// disableTOTP al bajarlo siempre) y SinFormaDeEntrar() contando el TOTP como forma de
// entrar: «solo passkeys: SegundoPaso()=false, quiero true» y «solo TOTP, sin
// contraseña: SinFormaDeEntrar()=false, quiero true».
//
// Y quien entra por el SSO de su organización tiene con qué entrar aunque no tenga
// contraseña ni passkeys: la negativa le decía «no podrías entrar», que es falso.
// VISTO EN ROJO (2026-12-13): con SinFormaDeEntrar() sin mirar el SSO, «por el SSO,
// sin contraseña ni passkeys: SinFormaDeEntrar()=true, quiero false».
//
// Esta regla es también la que se guarda en `mfa_enabled`: RecalcularSegundoPaso
// escribe SegundoPaso(), no una copia en SQL.
func TestElSegundoPasoEsLoQueQueda(t *testing.T) {
	for _, c := range []struct {
		nombre         string
		f              FactoresDeEntrada
		segundo, fuera bool
	}{
		{"nada", FactoresDeEntrada{ConContrasena: true}, false, false},
		{"solo TOTP", FactoresDeEntrada{ConContrasena: true, TOTP: true}, true, false},
		{"solo passkeys", FactoresDeEntrada{ConContrasena: true, Passkeys: 2}, true, false},
		{"TOTP y passkeys sin contraseña", FactoresDeEntrada{TOTP: true, Passkeys: 1}, true, false},
		{"solo TOTP, sin contraseña", FactoresDeEntrada{TOTP: true}, true, true},
		{"sin nada y sin contraseña", FactoresDeEntrada{}, false, true},
		{"por el SSO, sin contraseña ni passkeys", FactoresDeEntrada{ConSSO: true}, false, false},
		{"por el SSO con TOTP", FactoresDeEntrada{ConSSO: true, TOTP: true}, true, false},
	} {
		if got := c.f.SegundoPaso(); got != c.segundo {
			t.Errorf("%s: SegundoPaso()=%v, quiero %v", c.nombre, got, c.segundo)
		}
		if got := c.f.SinFormaDeEntrar(); got != c.fuera {
			t.Errorf("%s: SinFormaDeEntrar()=%v, quiero %v", c.nombre, got, c.fuera)
		}
	}
}
