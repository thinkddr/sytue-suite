// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// La contraseña incorrecta y la prueba del segundo factor que no vale contestan 401
// con un código propio, no con `unauthorized`, que es también lo que da el middleware
// a un token caducado, a una cuenta no activa o a una petición sin Bearer. Con el
// mismo código «Mi cuenta» no podía distinguirlos y le decía a quien se le había
// caducado la sesión que su contraseña no era correcta. El estado y el mensaje no
// cambian: quien solo mira el estado sigue igual.
//
// VISTO EN ROJO (2026-12-13): con mapPasswordErr de antes, «contraseña incorrecta: 401
// "unauthorized"; quiero 401 "wrong_password"».
func TestLoTecleadoQueNoValeTieneSuPropioCodigo(t *testing.T) {
	for _, c := range []struct {
		nombre, code, message string
		err                   error
	}{
		{"contraseña incorrecta", "wrong_password", "The current password is not correct.", mapPasswordErr(errWrongCurrentPassword)},
		{"prueba del segundo factor", "mfa_not_verified", "Your identity could not be verified.", errPruebaDelSegundoFactor},
		// El del middleware sigue siendo el genérico.
		{"sin sesión", "unauthorized", "", httpx.ErrUnauthorized},
	} {
		rec := httptest.NewRecorder()
		httpx.Fail(rec, httptest.NewRequest(http.MethodPost, "/api/v1/me/password", http.NoBody), c.err)
		var cuerpo struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &cuerpo); err != nil {
			t.Fatalf("%s: %v (%s)", c.nombre, err, rec.Body.String())
		}
		if rec.Code != http.StatusUnauthorized || cuerpo.Error.Code != c.code {
			t.Errorf("%s: %d %q; quiero 401 %q", c.nombre, rec.Code, cuerpo.Error.Code, c.code)
		}
		if c.message != "" && cuerpo.Error.Message != c.message {
			t.Errorf("%s: el mensaje cambió: %q", c.nombre, cuerpo.Error.Message)
		}
	}
}

// Cada negativa de la seguridad de la cuenta tiene su propio código (D25), con el
// estado y el mensaje de siempre. Con los genéricos de httpx, el mismo `conflict`
// significaba tres cosas según la ruta y «Mi cuenta» copiaba a mano qué en cada una;
// el código propio es lo que une estos handlers con lo que la web traduce
// (apps/frontend/apps/account/src/lib/codigosDeSytueId.test.ts).
//
// VISTO EN ROJO (2026-12-13): con mapPasswordErr y errTOTPNoActivo como antes
// (httpx.ErrBadRequest.WithMessage y httpx.ErrConflict.WithMessage), «la contraseña
// sin números: 400 "bad_request"; quiero 400 "password_complexity"» y «el TOTP no
// está activo: 409 "conflict"; quiero 409 "totp_not_on"».
func TestCadaNegativaDeLaSeguridadTieneSuCodigo(t *testing.T) {
	for _, c := range []struct {
		nombre, code, message string
		status                int
		err                   error
	}{
		{"la contraseña sin números", "password_complexity", "The password must include letters and at least one number.", http.StatusBadRequest, mapPasswordErr(domain.ErrPasswordComplexity)},
		{"la contraseña corta o la misma", "password_weak", "The password is shorter than the required minimum and must differ from the current one.", http.StatusBadRequest, mapPasswordErr(domain.ErrWeakPassword)},
		{"el TOTP ya está activo", "totp_already_on", "App verification is already on; turn it off before setting it up again.", http.StatusConflict, errTOTPYaActivo},
		{"no hay alta del TOTP en curso", "totp_no_setup", "There is no verification setup in progress. Start again.", http.StatusConflict, errTOTPSinAlta},
		{"el código del TOTP no vale", "totp_code_wrong", "That code is not correct. Check your device clock and try again.", http.StatusBadRequest, errTOTPCodigoMal},
		{"el TOTP no está activo", "totp_not_on", "App verification is not on.", http.StatusConflict, errTOTPNoActivo},
		{"la passkey es la única forma de entrar", "passkey_only_way_in", "", http.StatusConflict, errUnicaFormaDeEntrar},
		{"el nombre de la passkey", "passkey_name_invalid", "The name must have between 1 and 60 characters.", http.StatusBadRequest, errNombrePasskey},
	} {
		rec := httptest.NewRecorder()
		httpx.Fail(rec, httptest.NewRequest(http.MethodPost, "/api/v1/me/mfa/totp", http.NoBody), c.err)
		var cuerpo struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &cuerpo); err != nil {
			t.Fatalf("%s: %v (%s)", c.nombre, err, rec.Body.String())
		}
		if rec.Code != c.status || cuerpo.Error.Code != c.code {
			t.Errorf("%s: %d %q; quiero %d %q", c.nombre, rec.Code, cuerpo.Error.Code, c.status, c.code)
		}
		if c.message != "" && cuerpo.Error.Message != c.message {
			t.Errorf("%s: el mensaje cambió: %q", c.nombre, cuerpo.Error.Message)
		}
	}
}
