// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Con una sesión vieja robada se conseguía un segundo factor sin tenerlo: activar
// un TOTP propio (si la cuenta no tenía) o sacar códigos de recuperación nuevos (si
// lo tenía). Con él, el paso del segundo factor de /login/mfa abría una sesión
// fresca con `mfa`, y desde ahí se registraba una passkey o se empezaba de cero:
// la frescura se fabricaba sin volver a identificarse. Activar el TOTP (enroll y
// confirm) y regenerar los códigos piden ahora identificación reciente, con un
// código propio (mfa_reauth) para que la interfaz mande a volver a entrar.
//
// confirm tiene más margen que enroll (identificadoParaAcabarElAlta): por eso su
// identificación vieja es de hace veinte minutos y no de diez.
// VISTO EN ROJO (2026-12-07): con el código anterior las tres pasaban de la verja con la identificación vieja o sin auth_time y llegaban al almacén.
func TestConseguirUnSegundoFactorPideIdentificacionReciente(t *testing.T) {
	s := &Server{}
	casos := []struct {
		nombre string
		h      http.HandlerFunc
		ruta   string
		cuerpo string
		vieja  time.Duration
	}{
		{"activar TOTP (enroll)", s.handleMFATOTPEnroll, "/api/v1/me/mfa/totp/enroll", "{}", 10 * time.Minute},
		{"activar TOTP (confirm)", s.handleMFATOTPConfirm, "/api/v1/me/mfa/totp/confirm", `{"code":"123456"}`, 20 * time.Minute},
		{"códigos nuevos", s.handleMFARecoveryRegenerate, "/api/v1/me/mfa/totp/recovery-codes", "{}", 10 * time.Minute},
	}
	for _, c := range casos {
		for _, vieja := range []struct {
			nombre   string
			authTime time.Time
		}{
			{"vieja", time.Now().Add(-c.vieja)},
			{"sin auth_time", time.Time{}},
		} {
			r := conToken(httptest.NewRequest(http.MethodPost, c.ruta, strings.NewReader(c.cuerpo)), vieja.authTime)
			rec, llego := atender(c.h, r)
			if llego {
				t.Errorf("%s, identificación %s: pasó de la verja y llegó al almacén", c.nombre, vieja.nombre)
				continue
			}
			if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), `"mfa_reauth"`) {
				t.Errorf("%s, identificación %s: %d %s, quiero 403 mfa_reauth", c.nombre, vieja.nombre, rec.Code, rec.Body)
			}
		}
	}
}

// La otra mitad, que es la que evita dejar a nadie sin salida: quien acaba de
// entrar activa su segundo factor o saca códigos nuevos sin más. Y confirmar el
// TOTP siete minutos después de entrar también pasa: el QR se pidió dentro de los
// cinco minutos, y escanearlo, o instalar la app para hacerlo, lleva su tiempo.
// VISTO EN ROJO (2026-12-07): invirtiendo a mano identificadoHacePoco e identificadoParaAcabarElAlta (siempre falso), los cuatro daban 403 mfa_reauth sin llegar al almacén; y con la regla de enroll en confirm, el de siete minutos también.
func TestConseguirUnSegundoFactorDejaPasarAQuienAcabaDeEntrar(t *testing.T) {
	s := &Server{}
	casos := []struct {
		nombre string
		h      http.HandlerFunc
		ruta   string
		cuerpo string
		hace   time.Duration
	}{
		{"activar TOTP (enroll)", s.handleMFATOTPEnroll, "/api/v1/me/mfa/totp/enroll", "{}", time.Minute},
		{"activar TOTP (confirm)", s.handleMFATOTPConfirm, "/api/v1/me/mfa/totp/confirm", `{"code":"123456"}`, time.Minute},
		{"activar TOTP (confirm, a los siete minutos)", s.handleMFATOTPConfirm, "/api/v1/me/mfa/totp/confirm", `{"code":"123456"}`, 7 * time.Minute},
		{"códigos nuevos", s.handleMFARecoveryRegenerate, "/api/v1/me/mfa/totp/recovery-codes", "{}", time.Minute},
	}
	for _, c := range casos {
		r := conToken(httptest.NewRequest(http.MethodPost, c.ruta, strings.NewReader(c.cuerpo)), time.Now().Add(-c.hace))
		r.Header.Set("Content-Type", "application/json")
		if rec, llego := atender(c.h, r); !llego {
			t.Errorf("%s, identificación de hace %s: %d %s, quiero que pase de la verja", c.nombre, c.hace, rec.Code, rec.Body)
		}
	}
}
