// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package oidc

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"

	"git.sytue.eu/sytue/one/platform/pkg/authn/authntest"
)

const testIssuer = "https://id.test"

// Las claves son las de authntest (NuevaClave): el verificador recibe su JWKS en
// memoria y los tokens, montados aquí con el emisor, la audiencia o la caducidad de
// cada caso, se firman con Firmar.

// testKeys es, para las pruebas que montan su propio KeyManager, la clave privada
// (con su KID y RS256) y el JWKS público de una clave nueva de authntest.
func testKeys(t *testing.T) (jwk.Key, jwk.Set) {
	t.Helper()
	e := authntest.NuevaClave(t)
	return e.ClavePrivada(), e.JWKS()
}

func buildToken(t *testing.T, iss string, exp time.Time) jwt.Token {
	t.Helper()
	tok, err := jwt.NewBuilder().
		Issuer(iss).
		Subject("user-1").
		IssuedAt(time.Now()).
		Expiration(exp).
		Build()
	if err != nil {
		t.Fatalf("build token: %v", err)
	}
	return tok
}

func TestVerify_ValidRS256(t *testing.T) {
	e := authntest.NuevaClave(t)
	raw := e.Firmar(t, buildToken(t, testIssuer, time.Now().Add(time.Hour)))

	tok, err := Verify(raw, testIssuer, "", e.JWKS())
	if err != nil {
		t.Fatalf("Verify de token válido falló: %v", err)
	}
	if tok.Subject() != "user-1" {
		t.Fatalf("subject = %q, quería user-1", tok.Subject())
	}
}

// buildTokenAud construye un token con un conjunto de audiencias.
func buildTokenAud(t *testing.T, iss string, aud []string, exp time.Time) jwt.Token {
	t.Helper()
	tok, err := jwt.NewBuilder().
		Issuer(iss).
		Subject("user-1").
		Audience(aud).
		IssuedAt(time.Now()).
		Expiration(exp).
		Build()
	if err != nil {
		t.Fatalf("build token: %v", err)
	}
	return tok
}

func TestVerify_AcceptsExpectedAudience(t *testing.T) {
	e := authntest.NuevaClave(t)
	const resource = "https://id.test"
	// aud incluye el resource server y el client (como emitiría el IdP).
	raw := e.Firmar(t, buildTokenAud(t, testIssuer, []string{resource, "sytue-one"}, time.Now().Add(time.Hour)))
	if _, err := Verify(raw, testIssuer, resource, e.JWKS()); err != nil {
		t.Fatalf("Verify rechazó un token con la audiencia esperada: %v", err)
	}
}

func TestVerify_RejectsWrongAudience(t *testing.T) {
	e := authntest.NuevaClave(t)
	// El token va dirigido a otro recurso; exigir "https://id.test" debe fallar.
	raw := e.Firmar(t, buildTokenAud(t, testIssuer, []string{"https://otro.recurso"}, time.Now().Add(time.Hour)))
	if _, err := Verify(raw, testIssuer, "https://id.test", e.JWKS()); err == nil {
		t.Fatal("Verify aceptó un token con audiencia incorrecta")
	} else if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("error inesperado: %v", err)
	}
}

func TestVerify_RejectsMissingAudienceWhenRequired(t *testing.T) {
	e := authntest.NuevaClave(t)
	// Token sin `aud`; si el resource server exige audiencia, debe rechazarse.
	raw := e.Firmar(t, buildToken(t, testIssuer, time.Now().Add(time.Hour)))
	if _, err := Verify(raw, testIssuer, "https://id.test", e.JWKS()); err == nil {
		t.Fatal("Verify aceptó un token sin audiencia cuando se exige aud")
	}
}

func TestVerify_RejectsAlgNone(t *testing.T) {
	e := authntest.NuevaClave(t)
	// Token firmado con alg=none (jwa.NoSignature). Debe rechazarse por la
	// allowlist ANTES de intentar verificar la firma.
	tok := buildToken(t, testIssuer, time.Now().Add(time.Hour))
	unsigned, err := jwt.Sign(tok, jwt.WithInsecureNoSignature())
	if err != nil {
		t.Fatalf("firmar none: %v", err)
	}
	if _, err := Verify(string(unsigned), testIssuer, "", e.JWKS()); err == nil {
		t.Fatal("Verify aceptó un token alg=none")
	} else if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("error inesperado: %v", err)
	}
}

func TestVerify_RejectsWrongIssuer(t *testing.T) {
	e := authntest.NuevaClave(t)
	raw := e.Firmar(t, buildToken(t, "https://evil.example", time.Now().Add(time.Hour)))
	if _, err := Verify(raw, testIssuer, "", e.JWKS()); err == nil {
		t.Fatal("Verify aceptó un issuer incorrecto")
	}
}

func TestVerify_RejectsExpired(t *testing.T) {
	e := authntest.NuevaClave(t)
	raw := e.Firmar(t, buildToken(t, testIssuer, time.Now().Add(-time.Hour)))
	if _, err := Verify(raw, testIssuer, "", e.JWKS()); err == nil {
		t.Fatal("Verify aceptó un token expirado")
	}
}

func TestVerify_RejectsUnknownKey(t *testing.T) {
	e := authntest.NuevaClave(t)
	// JWKS que NO contiene la clave firmante: el mismo KID, otra clave.
	otherSet := authntest.NuevaClave(t).JWKS()
	raw := e.Firmar(t, buildToken(t, testIssuer, time.Now().Add(time.Hour)))
	if _, err := Verify(raw, testIssuer, "", otherSet); err == nil {
		t.Fatal("Verify aceptó un token firmado con clave desconocida")
	}
}

func TestVerify_RejectsGarbage(t *testing.T) {
	e := authntest.NuevaClave(t)
	if _, err := Verify("no-es-un-jwt", testIssuer, "", e.JWKS()); err == nil {
		t.Fatal("Verify aceptó basura")
	}
}

func TestBuildDiscovery_NoPlainPKCE(t *testing.T) {
	d := BuildDiscovery("https://id.sytue.eu")
	for _, m := range d.CodeChallengeMethodsSupported {
		if strings.EqualFold(m, "plain") {
			t.Fatal("discovery no debe anunciar el método PKCE plain")
		}
	}
	// Debe firmar solo con algoritmos de la allowlist.
	for _, a := range d.IDTokenSigningAlgValuesSupported {
		if a == "none" {
			t.Fatal("discovery no debe anunciar alg=none")
		}
	}
}
