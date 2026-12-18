// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"errors"
	"html"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/i18n"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// El botón «Quitar» de la lista de /account mandaba el formulario de baja directamente:
// un clic y la passkey se iba, con sus sobres de la clave de desbloqueo. Ahora lleva a
// la confirmación (GET), que es la que manda la baja.
//
// VISTO EN ROJO (2026-12-14): con la fila de antes (method="post"), «el botón de
// quitar no lleva a la confirmación».
func TestQuitarUnaPasskeyDesdeLaListaLlevaALaConfirmacion(t *testing.T) {
	c := domain.WebAuthnCredential{ID: "6f0e5c1a-1d2b-4f61-8a3e-0b7f2c9d4e15", Name: "portátil"}
	fila := filaPasskeyHTML("es", c)
	if !strings.Contains(fila, `<form method="get" action="/account/passkeys/delete">`) {
		t.Fatalf("el botón de quitar no lleva a la confirmación: %s", fila)
	}
	if strings.Contains(fila, `method="post"`) {
		t.Fatalf("la lista todavía quita sin confirmar: %s", fila)
	}
	if !strings.Contains(fila, `name="credential_id" value="`+c.ID+`"`) {
		t.Fatalf("la confirmación no sabría qué passkey quitar: %s", fila)
	}
}

// La confirmación dice lo mismo que «Mi cuenta» (SeguridadCard.tsx, quitarLlave):
// con qué ya no se podrá entrar, que apaga el segundo paso si es el caso y, si esa
// passkey es lo último que abre la clave de desbloqueo, que los datos cifrados solo
// seguirán abiertos donde ya lo estén. Y la baja va con confirm=1, que es lo que el
// POST exige para quitar.
//
// VISTO EN ROJO (2026-12-14): con cuerpoQuitarPasskey devolviendo "", en es, en y de
// faltaban el aviso, el nombre, el formulario con confirm=1 y el «Cancelar»; y con el
// cuerpo entero pero sin el alertHTML del aviso, «quitar la passkey que abre los datos
// no lo avisa» en los tres.
func TestLaConfirmacionDeQuitarUnaPasskeyAvisaDeLosDatosCifrados(t *testing.T) {
	c := domain.WebAuthnCredential{ID: "6f0e5c1a-1d2b-4f61-8a3e-0b7f2c9d4e15", Name: `<b>llave</b>`}
	nombre := html.EscapeString(c.Name)
	for _, loc := range []string{"es", "en", "de"} {
		aviso := html.EscapeString(i18n.T(loc, "passkeys.last_unlocks"))
		sinMas := html.EscapeString(strings.ReplaceAll(i18n.T(loc, "passkeys.remove_confirm"), "{name}", c.Name))
		apaga := html.EscapeString(strings.ReplaceAll(i18n.T(loc, "passkeys.remove_last_confirm"), "{name}", c.Name))

		cuerpo := cuerpoQuitarPasskey(loc, c, false, true)
		if !strings.Contains(cuerpo, aviso) {
			t.Errorf("%s: quitar la passkey que abre los datos no lo avisa: %s", loc, cuerpo)
		}
		if !strings.Contains(cuerpo, sinMas) || strings.Contains(cuerpo, `<b>llave`) || !strings.Contains(cuerpo, nombre) {
			t.Errorf("%s: no dice con qué passkey ya no se podrá entrar, o no escapa su nombre: %s", loc, cuerpo)
		}
		for _, trozo := range []string{
			`<form method="post" action="/account/passkeys/delete">`,
			`<input type="hidden" name="credential_id" value="` + c.ID + `">`,
			`<input type="hidden" name="confirm" value="1">`,
			`href="/account#claves"`,
		} {
			if !strings.Contains(cuerpo, trozo) {
				t.Errorf("%s: a la confirmación le falta %s: %s", loc, trozo, cuerpo)
			}
		}

		if otra := cuerpoQuitarPasskey(loc, c, false, false); otra == "" || strings.Contains(otra, aviso) {
			t.Errorf("%s: avisa de los datos cifrados al quitar una passkey que no los abre: %s", loc, otra)
		}
		if ultima := cuerpoQuitarPasskey(loc, c, true, false); !strings.Contains(ultima, apaga) {
			t.Errorf("%s: no dice que quitar la última passkey apaga el segundo paso: %s", loc, ultima)
		}
	}
}

// Cuándo avisa: la regla de «Mi cuenta» (`ultima || last_unlock_way`). La última
// passkey, siempre, porque no todo sobre viejo está marcado (la 0135 marca desde la
// auditoría solo los que no dejan duda); y la que Sytue ID sabe que es lo último que
// abre la clave (ultimaQueAbre), aunque queden otras. Si los sobres no se pueden
// leer, solo la última, como antes.
//
// VISTO EN ROJO (2026-12-14): con abreLosDatosAlQuitar devolviendo siempre false,
// fallaban los dos casos de «la única passkey» y «tras restablecer la contraseña, la
// passkey con sobre»; mirando solo si es la última, este último.
func TestQuitarLaPasskeyQueAbreLosDatosAvisaAunqueQuedenOtras(t *testing.T) {
	key, err := recoverywrap.NewUnlockKey()
	if err != nil {
		t.Fatal(err)
	}
	conSobre := domain.WebAuthnCredential{ID: "a", CredID: []byte("passkey-con-sobre")}
	sinSobre := domain.WebAuthnCredential{ID: "b", CredID: []byte("passkey-sin-sobre")}
	sobre := filaDeSobre(t, recoverywrap.KindPasskey, b64u.EncodeToString(conSobre.CredID), key, false)
	contrasena := filaDeSobre(t, recoverywrap.KindPassword, "", key, false)
	caducada := filaDeSobre(t, recoverywrap.KindPassword, "", key, true)
	dos := []domain.WebAuthnCredential{conSobre, sinSobre}
	fallo := errors.New("la base de datos no contesta")

	for _, c := range []struct {
		nombre    string
		quitar    domain.WebAuthnCredential
		creds     []domain.WebAuthnCredential
		sobres    []store.UnlockEnvelopeRow
		errSobres error
		quiero    bool
	}{
		{"la única passkey, aunque no tenga sobre", sinSobre, []domain.WebAuthnCredential{sinSobre}, nil, nil, true},
		{"la única passkey, con los sobres sin leer", conSobre, []domain.WebAuthnCredential{conSobre}, nil, fallo, true},
		{"tras restablecer la contraseña, la passkey con sobre", conSobre, dos, []store.UnlockEnvelopeRow{caducada, sobre}, nil, true},
		{"tras restablecer la contraseña, la passkey sin sobre", sinSobre, dos, []store.UnlockEnvelopeRow{caducada, sobre}, nil, false},
		{"la contraseña también abre", conSobre, dos, []store.UnlockEnvelopeRow{contrasena, sobre}, nil, false},
		{"con otras passkeys y los sobres sin leer", conSobre, dos, nil, fallo, false},
	} {
		if got := abreLosDatosAlQuitar(c.quitar, c.creds, c.sobres, c.errSobres); got != c.quiero {
			t.Errorf("%s: avisa %v, quiero %v", c.nombre, got, c.quiero)
		}
	}
}

// La confirmación dice lo que el POST va a hacer, con su misma regla (quitarPasskey:
// SinFormaDeEntrar y apagarSeNiega). Decía «se desactivará el segundo paso y volverá a
// bastar tu contraseña» a quien su organización se lo exige, y al confirmar el POST se
// negaba con ?pk=exigido; ahora va derecha a esa negativa sin preguntar, como «Mi
// cuenta» (SeguridadCard.tsx). Y lo mismo con la última passkey de una cuenta sin
// contraseña ni SSO (?pk=ultima).
//
// VISTO EN ROJO (2026-12-14): con la regla de antes (`mfa && contraseña && sin
// segundo paso que quede`), «exigido por su organización» y «sin contraseña ni SSO»
// preguntaban en vez de negarse, «exigido, sin poder leer la política» no fallaba,
// «la última, con SSO» no decía que se apaga y ninguna consultaba la política.
func TestLaConfirmacionDeQuitarDiceLoQueHaraElServidor(t *testing.T) {
	falla := errors.New("la base de datos no contesta")
	for _, c := range []struct {
		nombre   string
		mfa      bool
		queda    store.FactoresDeEntrada
		exigido  bool
		errExig  error
		negativa string
		apaga    bool
		consulta bool
		conError bool
	}{
		{nombre: "exigido por su organización", mfa: true, queda: store.FactoresDeEntrada{ConContrasena: true}, exigido: true, negativa: "exigido", consulta: true},
		{nombre: "exigido, sin poder leer la política", mfa: true, queda: store.FactoresDeEntrada{ConContrasena: true}, errExig: falla, consulta: true, conError: true},
		{nombre: "sin contraseña ni SSO", mfa: true, queda: store.FactoresDeEntrada{}, negativa: "ultima"},
		{nombre: "la última, con contraseña y sin exigir", mfa: true, queda: store.FactoresDeEntrada{ConContrasena: true}, apaga: true, consulta: true},
		{nombre: "la última, con SSO y sin exigir", mfa: true, queda: store.FactoresDeEntrada{ConSSO: true}, apaga: true, consulta: true},
		{nombre: "le queda la aplicación de autenticación", mfa: true, queda: store.FactoresDeEntrada{ConContrasena: true, TOTP: true}},
		{nombre: "le queda otra passkey", mfa: true, queda: store.FactoresDeEntrada{ConContrasena: true, Passkeys: 1}},
		{nombre: "sin segundo paso encendido", mfa: false, queda: store.FactoresDeEntrada{ConContrasena: true}},
	} {
		consultado := false
		negativa, apaga, err := queDiceQuitar(c.mfa, c.queda, func() (bool, error) {
			consultado = true
			return c.exigido, c.errExig
		})
		if negativa != c.negativa || apaga != c.apaga || (err != nil) != c.conError {
			t.Errorf("%s: negativa %q, apaga %v, error %v; quiero %q, %v, error %v",
				c.nombre, negativa, apaga, err, c.negativa, c.apaga, c.conError)
		}
		// La política son tres lecturas por organización: solo si quitarla lo apaga.
		if consultado != c.consulta {
			t.Errorf("%s: consulta la política %v, quiero %v", c.nombre, consultado, c.consulta)
		}
	}
}
