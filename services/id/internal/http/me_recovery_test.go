// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"context"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// TestRecuperableSinEntrar fija qué devuelve el acceso por «olvidé mi contraseña» a
// quien no puede entrar (ADR 0041). Los casos que importan: una cuenta creada por
// @usuario, con su buzón de Sytue como correo de acceso y sin correo de recuperación,
// no es recuperable aunque tenga móvil, porque el móvil no recupera; y un correo de
// recuperación que también recibe Sytue (un buzón de una organización de la propia
// persona) tampoco, porque sin entrar no se lee.
//
// VISTO EN ROJO (2026-12-07): contando el móvil (`|| u.Phone != ""`) sale «true» la
// cuenta de @usuario sin recuperación; y contando cualquier correo de recuperación
// (`|| u.RecoveryEmail != ""`, el criterio anterior) sale «true» la que lo tiene en
// Sytue, que es la que se queda fuera sin haber visto el aviso.
func TestRecuperableSinEntrar(t *testing.T) {
	const hash = "$argon2id$v=19$m=65536,t=3,p=4$x$y"
	casos := []struct {
		nombre               string
		u                    domain.User
		acceso, recuperacion bool // si Sytue Mail recibe cada dirección
		quiero               bool
	}{
		{"solo SSO: no hay contraseña que olvidar", domain.User{Email: "ana@sytue.eu"}, true, false, true},
		{"correo de recuperación fuera de Sytue", domain.User{PasswordHash: hash, Email: "ana@sytue.eu", RecoveryEmail: "ana@example.org"}, true, false, true},
		{"correo de acceso fuera de Sytue", domain.User{PasswordHash: hash, Email: "ana@example.org"}, false, false, true},
		{"buzón de Sytue con móvil y sin recuperación", domain.User{PasswordHash: hash, Email: "ana@sytue.eu", Phone: "+34600000000"}, true, false, false},
		{"correo de recuperación que también recibe Sytue", domain.User{PasswordHash: hash, Email: "ana@sytue.eu", RecoveryEmail: "ana@anastudio.es"}, true, true, false},
		{"un espacio en el correo de recuperación no cuenta", domain.User{PasswordHash: hash, Email: "ana@sytue.eu", RecoveryEmail: " "}, true, false, false},
		{"sin correo de acceso el enlace no llega a ninguna parte", domain.User{PasswordHash: hash}, false, false, false},
	}
	for _, c := range casos {
		if got := recuperableSinEntrar(c.u, c.acceso, c.recuperacion); got != c.quiero {
			t.Errorf("%s: recuperable = %v, quiero %v", c.nombre, got, c.quiero)
		}
	}
}

// TestEnDominioDeLaSuite: el dominio de la suite y los subdominios de organización
// son de Sytue; uno que solo se le parece, no. Sin dominio configurado, nada.
//
// VISTO EN ROJO (2026-12-07): sin la guarda del dominio vacío, «termina en "."» daba
// por de Sytue cualquier dirección acabada en punto; y comparando solo «@dominio»
// los subdominios de organización salían de fuera.
func TestEnDominioDeLaSuite(t *testing.T) {
	casos := []struct {
		addr, dominio string
		quiero        bool
	}{
		{"ana@sytue.eu", "sytue.eu", true},
		{"Ana@Acme.Sytue.EU", "sytue.eu", true},
		{"ana@notsytue.eu", "sytue.eu", false},
		{"ana@example.org", "sytue.eu", false},
		{"ana@sytue.eu.example.org", "sytue.eu", false},
		{"ana@raro.", "", false},
	}
	for _, c := range casos {
		if got := enDominioDeLaSuite(c.addr, c.dominio); got != c.quiero {
			t.Errorf("enDominioDeLaSuite(%q, %q) = %v, quiero %v", c.addr, c.dominio, got, c.quiero)
		}
	}
}

// TestRecuperableSinEntrarDeSinPreguntarALaBase: sin contraseña la respuesta ya es sí,
// y lo que está en el dominio de la suite o en el subdominio de una organización se
// resuelve sin consultar buzones: `GET /me` se pide en cada carga de Mi cuenta y del
// portal (aquí no hay store: si consultara, el test se caería).
//
// VISTO EN ROJO (2026-12-07): con el atajo de antes («con correo de recuperación ya
// es sí»), la cuenta con la recuperación en acme.sytue.eu salía recuperable.
func TestRecuperableSinEntrarDeSinPreguntarALaBase(t *testing.T) {
	s := &Server{cfg: Config{Issuer: "https://id.sytue.eu"}}
	for _, c := range []struct {
		u      domain.User
		quiero bool
	}{
		{domain.User{Email: "ana@acme.example"}, true},
		{domain.User{Email: "ana@sytue.eu", PasswordHash: "x"}, false},
		{domain.User{Email: "ana@sytue.eu", PasswordHash: "x", RecoveryEmail: "ana.perez@acme.sytue.eu"}, false},
	} {
		got, err := s.recuperableSinEntrarDe(context.Background(), c.u)
		if err != nil || got != c.quiero {
			t.Errorf("%+v: recuperable=%v err=%v, quiero %v sin error", c.u, got, err, c.quiero)
		}
	}
}

// TestElCorreoDeRecuperacionNoPuedeSerDeSytue: ni el propio correo de acceso ni nada
// del dominio de la suite, con sus subdominios de organización, sirve de recuperación.
// Los dominios propios alojados en Sytue Mail necesitan la base: los cubre
// TestMe_RecuperableSinEntrar (integración).
//
// VISTO EN ROJO (2026-12-07): con la comprobación de antes, que solo miraba
// «termina en @sytue.eu», ana.perez@acme.sytue.eu pasaba como correo de recuperación.
func TestElCorreoDeRecuperacionNoPuedeSerDeSytue(t *testing.T) {
	s := &Server{cfg: Config{Issuer: "https://id.sytue.eu"}}
	u := domain.User{Email: "ana@sytue.eu"}
	for _, email := range []string{"ana@sytue.eu", "Ana@Sytue.EU", "otra@sytue.eu", "ana.perez@acme.sytue.eu"} {
		fuera, err := s.recuperacionFueraDeSytue(context.Background(), u, email)
		if err != nil || fuera {
			t.Errorf("%q: fuera de Sytue=%v err=%v, quiero false sin error", email, fuera, err)
		}
	}
}
