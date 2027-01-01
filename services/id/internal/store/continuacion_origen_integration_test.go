// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

// El origen de la continuación del segundo factor (mig 0132) con las migraciones
// aplicadas de verdad: lo que se guarda al pedir el código es lo que se lee al
// consumirlo. Si el `auth_time` o el primer factor se perdieran por el camino, la
// sesión que abre el código volvería a salir «de ahora» y con solo `mfa`: la
// frescura fabricada que la 0132 quita, sin que ninguna prueba sin base lo viera.
package store_test

import (
	"slices"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

func TestLaContinuacionConservaSuOrigen(t *testing.T) {
	t.Parallel()
	st, ctx := newStore(t)
	u, err := st.CreateUser(ctx, nil, domain.User{Email: "origen@acme.test", EmailVerified: true, Name: "Origen"})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	ahora := time.Now()
	haceTresDias := ahora.Add(-72 * time.Hour).Truncate(time.Microsecond)

	for _, c := range []struct {
		nombre   string
		token    string
		amr      []string
		authTime time.Time
	}{
		// El paso sobre una sesión SSO que ya existe: su primer factor y su hora.
		{"SSO de hace tres días", "cont-sso", []string{"federated"}, haceTresDias},
		// El login con contraseña: sin sesión de origen, la hora es la del código.
		{"login con contraseña", "cont-pwd", []string{"pwd"}, time.Time{}},
		// Quien no dice nada (un llamante de antes de la 0132) no rompe el alta.
		{"sin origen", "cont-nada", nil, time.Time{}},
	} {
		cont := domain.MFAContinuation{
			TokenHash: domain.HashToken(c.token),
			UserID:    u.ID,
			ReturnTo:  "/account/delete?sytue_reauth=1",
			UserAgent: "prueba",
			ExpiresAt: ahora.Add(5 * time.Minute),
			AuthTime:  c.authTime,
			AMR:       c.amr,
		}
		if err := st.InsertMFAContinuation(ctx, nil, cont); err != nil {
			t.Fatalf("%s: InsertMFAContinuation: %v", c.nombre, err)
		}
		leida, err := st.ConsumeMFAContinuation(ctx, nil, cont.TokenHash, ahora)
		if err != nil {
			t.Fatalf("%s: ConsumeMFAContinuation: %v", c.nombre, err)
		}
		if !leida.AuthTime.Equal(c.authTime) {
			t.Errorf("%s: auth_time %v, quiero %v", c.nombre, leida.AuthTime, c.authTime)
		}
		// slices.Equal da por iguales nil y la lista vacía, que es lo que guarda la columna.
		if !slices.Equal(leida.AMR, c.amr) {
			t.Errorf("%s: amr %v, quiero %v", c.nombre, leida.AMR, c.amr)
		}
		// Un solo uso: la segunda lectura no la encuentra.
		if _, err := st.ConsumeMFAContinuation(ctx, nil, cont.TokenHash, ahora); err == nil {
			t.Errorf("%s: la continuación se consumió dos veces", c.nombre)
		}
	}
}
