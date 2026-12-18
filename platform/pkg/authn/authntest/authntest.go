// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package authntest es un Sytue ID de mentira para las pruebas: una clave RSA, su
// JWKS servido en memoria y una forma de firmar con ella tokens como los de la
// suite. Con él, un authn.Verifier de verdad acepta esos tokens, y una prueba puede
// pasar por el middleware real de un servicio (RequireAuth) en vez de poner los
// claims en el contexto a mano, que es justo lo que no comprueba que el middleware
// los ponga.
//
// No importa authn a propósito: así lo pueden usar también las pruebas internas de
// authn sin un ciclo. El verificador lo monta quien llama:
//
//	e := authntest.Nuevo(t)
//	v, err := authn.NewVerifier(ctx, authn.VerifierConfig{Issuer: e.Issuer, JWKSURL: e.JWKSURL, Audience: "sytue-mail"})
//	token := e.Token(t, "sub-ana", []string{"sytue-mail"}, map[string]any{"tenant": "acme", "locale": "de"})
//
// Las pruebas que no verifican por URL usan la clave sin servidor (NuevaClave): el
// verificador de Sytue ID, que recibe el JWKS en memoria (JWKS), el gestor de claves
// que firma con ella (ClavePrivada, ClavePublica) o un IdP de mentira que sirve el
// JWKS en su propia ruta. Firmar firma cualquier token que la prueba haya montado,
// también los que deben rechazarse (otro emisor, caducado, sin audiencia).
package authntest

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"
)

// Issuer es el emisor de los tokens: el de Sytue ID en producción.
const Issuer = "https://id.sytue.eu"

// KID es el identificador de la única clave del JWKS, el que lleva la cabecera de
// cada token firmado aquí. authn y el verificador de Sytue ID exigen que el token lo
// traiga. Dos emisores distintos comparten KID con claves distintas: es lo que
// prueba que no basta con que el kid coincida.
const KID = "authntest"

// Emisor firma tokens que acepta un authn.Verifier configurado con su Issuer y su
// JWKSURL.
type Emisor struct {
	// Issuer es el que lleva cada token (Issuer de este paquete).
	Issuer string
	// JWKSURL es donde se sirve la clave pública, mientras dure la prueba. Vacío
	// en un emisor de NuevaClave.
	JWKSURL string
	privada jwk.Key
	publica jwk.Key
	jwks    jwk.Set
}

// Nuevo genera la clave, sirve su JWKS y lo cierra al acabar la prueba.
func Nuevo(tb testing.TB) *Emisor {
	tb.Helper()
	e := NuevaClave(tb)
	cuerpo, err := json.Marshal(e.jwks)
	if err != nil {
		tb.Fatalf("authntest: serializar el JWKS: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(cuerpo)
	}))
	tb.Cleanup(srv.Close)
	e.JWKSURL = srv.URL
	return e
}

// NuevaClave genera la clave y su JWKS sin servirlo: para quien lo recibe en
// memoria o lo sirve en su propio IdP de mentira. JWKSURL queda vacío.
func NuevaClave(tb testing.TB) *Emisor {
	tb.Helper()
	raw, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		tb.Fatalf("authntest: generar la clave RSA: %v", err)
	}
	priv, err := jwk.FromRaw(raw)
	if err != nil {
		tb.Fatalf("authntest: clave privada: %v", err)
	}
	pub, err := jwk.FromRaw(raw.Public())
	if err != nil {
		tb.Fatalf("authntest: clave pública: %v", err)
	}
	for _, k := range []jwk.Key{priv, pub} {
		if err := k.Set(jwk.KeyIDKey, KID); err != nil {
			tb.Fatalf("authntest: kid: %v", err)
		}
		if err := k.Set(jwk.AlgorithmKey, jwa.RS256); err != nil {
			tb.Fatalf("authntest: alg: %v", err)
		}
	}
	if err := pub.Set(jwk.KeyUsageKey, "sig"); err != nil {
		tb.Fatalf("authntest: use: %v", err)
	}
	set := jwk.NewSet()
	if err := set.AddKey(pub); err != nil {
		tb.Fatalf("authntest: añadir la clave al JWKS: %v", err)
	}
	return &Emisor{Issuer: Issuer, privada: priv, publica: pub, jwks: set}
}

// JWKS es el conjunto público con la única clave (KID, RS256, uso de firma), el
// mismo que se sirve en JWKSURL. Lo comparten todas las llamadas: no se modifica.
func (e *Emisor) JWKS() jwk.Set { return e.jwks }

// ClavePrivada es la clave con la que firma el emisor, con su KID y su algoritmo.
func (e *Emisor) ClavePrivada() jwk.Key { return e.privada }

// ClavePublica es la clave del JWKS.
func (e *Emisor) ClavePublica() jwk.Key { return e.publica }

// Firmar firma con RS256 un token que ha montado la prueba, tal cual: no añade ni
// cambia ningún claim. La cabecera lleva el KID.
func (e *Emisor) Firmar(tb testing.TB, tok jwt.Token) string {
	tb.Helper()
	firmado, err := jwt.Sign(tok, jwt.WithKey(jwa.RS256, e.privada))
	if err != nil {
		tb.Fatalf("authntest: firmar el token: %v", err)
	}
	return string(firmado)
}

// Token firma un access token para `sujeto` con esa audiencia, emitido ahora y
// válido una hora. `claims` añade los demás (tenant, scope, email, mailbox,
// locale…) con los nombres de Sytue ID, y puede sobreescribir los de serie.
func (e *Emisor) Token(tb testing.TB, sujeto string, audiencia []string, claims map[string]any) string {
	tb.Helper()
	ahora := time.Now()
	b := jwt.NewBuilder().
		Issuer(e.Issuer).
		Subject(sujeto).
		Audience(audiencia).
		IssuedAt(ahora).
		Expiration(ahora.Add(time.Hour))
	for k, v := range claims {
		b = b.Claim(k, v)
	}
	tok, err := b.Build()
	if err != nil {
		tb.Fatalf("authntest: construir el token: %v", err)
	}
	return e.Firmar(tb, tok)
}
