// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
)

// navegadorConRelevo hace de navegador Y de relevo de Sytue ID (ADR 0084): lee la
// clave pública de /authorize, cifra para ella la clave de desbloqueo de `sub` y la
// añade a la vuelta, como hace el JavaScript del relevo.
func (idp *idpFalso) navegadorConRelevo(t *testing.T, sub string, clave []byte, vistas *url.Values) func(string) error {
	return func(autorizar string) error {
		u, err := url.Parse(autorizar)
		if err != nil {
			return err
		}
		q := u.Query()
		*vistas = q
		idp.reto = q.Get("code_challenge")
		idp.dispositivo = q.Get("sytue_device")
		vuelta := url.Values{"code": {"c0d1g0"}, "state": {q.Get("state")}}
		if pub := q.Get("sytue_unlock_key"); pub != "" {
			blob, err := recoverywrap.SealDelivery(pub, recoverywrap.Delivery{V: 1, Sub: sub, Key: clave}, nil, nil)
			if err != nil {
				t.Errorf("SealDelivery: %v", err)
			}
			vuelta.Set("sytue_unlock", blob)
		}
		go func() {
			resp, err := http.Get(redirectURI + "?" + vuelta.Encode())
			if err == nil {
				_ = resp.Body.Close()
			}
		}()
		return nil
	}
}

// El inicio de sesión nativo pide el relevo con una clave efímera y se queda con la
// clave de desbloqueo SOLO si es de la persona de los tokens. Nunca la pide a nadie:
// llega cifrada en la vuelta del navegador.
func TestElLoginNativoTraeLaClaveDeDesbloqueoDeSuPersona(t *testing.T) {
	clave := bytes.Repeat([]byte{7}, 32)
	idp := nuevoIDP(t)
	var vistas url.Values
	o := &OIDC{Issuer: idp.URL, Open: idp.navegadorConRelevo(t, "ada", clave, &vistas)}
	tok, err := o.Login(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if vistas.Get("sytue_unlock_key") == "" || vistas.Has("prompt") || vistas.Has("sytue_legacy") {
		t.Fatalf("/authorize: %v", vistas)
	}
	if tok.Desbloqueo == nil || !bytes.Equal(tok.Desbloqueo.Clave, clave) {
		t.Fatalf("sin clave de desbloqueo: %+v", tok.Desbloqueo)
	}
	// La de otra persona no se acepta (el IdP falso dice que el sub es «ada»).
	idp = nuevoIDP(t)
	o = &OIDC{Issuer: idp.URL, Open: idp.navegadorConRelevo(t, "beto", clave, &vistas)}
	if tok, err = o.Login(context.Background()); err != nil || tok.Desbloqueo != nil {
		t.Fatalf("aceptó la clave de otra persona: %+v, %v", tok.Desbloqueo, err)
	}
	// Volver a entrar para desbloquear: prompt=login y los parámetros de la 0082.
	idp = nuevoIDP(t)
	o = &OIDC{Issuer: idp.URL, Open: idp.navegadorConRelevo(t, "ada", clave, &vistas)}
	if _, err = o.LoginCon(context.Background(), PeticionLogin{Prompt: "login", Legado: "p.EBESExQVFhcYGRobHB0eHw"}); err != nil {
		t.Fatal(err)
	}
	if vistas.Get("prompt") != "login" || vistas.Get("sytue_legacy") != "p.EBESExQVFhcYGRobHB0eHw" {
		t.Fatalf("/authorize para desbloquear: %v", vistas)
	}
	// Un legado con algo que no es base64url no viaja.
	if legadoValido("p.<script>") || !legadoValido("p.a-b_c~k.x.y") {
		t.Fatal("legadoValido")
	}
}

// La clave viaja con la sesión al almacén seguro (y así a las demás apps nativas),
// sobrevive a las renovaciones de la misma persona y se va con la sesión. Fuera del
// almacén no se serializa.
func TestLaClaveDeDesbloqueoVaConLaSesion(t *testing.T) {
	d := &Desbloqueo{Clave: bytes.Repeat([]byte{9}, 32), Legado: []recoverywrap.LegacyIKM{{Kind: "password", Salt: []byte{1}, IKM: bytes.Repeat([]byte{2}, 32)}}}
	t0 := Tokens{Refresh: "r", Subject: "ada", Desbloqueo: d}
	crudo, err := serializar(t0)
	if err != nil {
		t.Fatal(err)
	}
	vuelta, err := recuperar(crudo)
	if err != nil || vuelta.Desbloqueo == nil || !bytes.Equal(vuelta.Desbloqueo.Clave, d.Clave) || len(vuelta.Desbloqueo.Legado) != 1 {
		t.Fatalf("recuperar: %+v, %v", vuelta.Desbloqueo, err)
	}
	if crudoTokens, _ := json.Marshal(t0); strings.Contains(string(crudoTokens), "CQkJ") {
		t.Fatalf("Tokens serializa la clave: %s", crudoTokens)
	}
	// Sin sesión no se guarda.
	if crudo, _ := serializar(Tokens{Subject: "ada", Desbloqueo: d}); strings.Contains(string(crudo), "desbloqueo") {
		t.Fatal("se guarda la clave sin sesión")
	}
	// Una renovación de la misma persona la conserva; la de otra, no.
	if got := conservar(Tokens{Access: "a2", Subject: "ada"}, t0); got.Desbloqueo != d {
		t.Fatal("la renovación pierde la clave")
	}
	if got := conservar(Tokens{Access: "a2", Subject: "beto"}, t0); got.Desbloqueo != nil {
		t.Fatal("la clave pasa a otra persona")
	}
	var guardados []Tokens
	s := NewSession(t0, nil, func(t Tokens) error { guardados = append(guardados, t); return nil })
	if clave, legado := s.Desbloqueo(); !bytes.Equal(clave, d.Clave) || len(legado) != 1 {
		t.Fatal("la sesión no da su clave")
	}
	if err := s.OlvidarLegado(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, legado := s.Desbloqueo(); len(legado) != 0 || len(guardados) != 1 || len(guardados[0].Desbloqueo.Legado) != 0 {
		t.Fatal("el legado sigue")
	}
	enMemoria := s.tokens.Desbloqueo
	if err := s.Logout(); err != nil {
		t.Fatal(err)
	}
	if clave, _ := s.Desbloqueo(); clave != nil {
		t.Fatal("la clave sobrevive al cierre de sesión")
	}
	// Y los bytes que tenía este proceso, a cero (ADR 0085).
	if !bytes.Equal(enMemoria.Clave, make([]byte, 32)) {
		t.Fatal("cerrar sesión deja la clave de desbloqueo en memoria")
	}
}

// Un nuevo inicio de sesión de la misma persona que vuelve SIN clave (el navegador no
// la tenía) no borra la que el dispositivo ya guarda con la sesión; uno de otra
// persona nunca la hereda. La clave sigue viva lo que vive la sesión de Sytue ID.
func TestUnLoginSinClaveNoBorraLaDeLaSesion(t *testing.T) {
	d := &Desbloqueo{Clave: bytes.Repeat([]byte{7}, 32)}
	var guardados []Tokens
	s := NewSession(Tokens{Refresh: "r1", Subject: "ada", Issuer: "https://id.test", Desbloqueo: d}, nil,
		func(t Tokens) error { guardados = append(guardados, t); return nil })
	if err := s.AdoptarCon(t.Context(), Tokens{Access: "a2", Refresh: "r2", Subject: "ada", Issuer: "https://id.test", Expiry: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if clave, _ := s.Desbloqueo(); !bytes.Equal(clave, d.Clave) {
		t.Fatal("un login de la misma persona sin clave borró la de la sesión")
	}
	if n := len(guardados); n == 0 || guardados[n-1].Desbloqueo == nil || !bytes.Equal(guardados[n-1].Desbloqueo.Clave, d.Clave) {
		t.Fatal("la clave no queda guardada con la sesión nueva")
	}
	// Con clave nueva, manda la nueva.
	nueva := &Desbloqueo{Clave: bytes.Repeat([]byte{8}, 32)}
	if err := s.AdoptarCon(t.Context(), Tokens{Access: "a3", Refresh: "r3", Subject: "ada", Issuer: "https://id.test", Expiry: time.Now().Add(time.Hour), Desbloqueo: nueva}); err != nil {
		t.Fatal(err)
	}
	if clave, _ := s.Desbloqueo(); !bytes.Equal(clave, nueva.Clave) {
		t.Fatal("la clave que trae el login no sustituye a la anterior")
	}
	// Otra persona: nunca hereda la clave.
	if err := s.AdoptarCon(t.Context(), Tokens{Access: "b", Refresh: "rb", Subject: "beto", Issuer: "https://id.test", Expiry: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if clave, _ := s.Desbloqueo(); clave != nil {
		t.Fatal("la clave pasó a otra persona")
	}
}

// Sincronizar y Compartida conservan la clave de desbloqueo de la misma persona cuando
// otra escritura o renovación llega sin ella, la sustituyen si llega una clave nueva
// válida y la borran al cambiar de cuenta, de organización o al salir.
func TestSincronizarYCompartidaConservanDesbloqueoDeLaMismaCuenta(t *testing.T) {
	aparte(t)
	claveA := bytes.Repeat([]byte{5}, recoverywrap.UnlockKeyLen)
	claveB := bytes.Repeat([]byte{6}, recoverywrap.UnlockKeyLen)
	dA := &Desbloqueo{Clave: claveA}
	dB := &Desbloqueo{Clave: claveB}

	s := NewSession(Tokens{
		Access: "a1", Refresh: "r1", Subject: "ada", Issuer: "https://id.test",
		Cliente: ClientID, Organizacion: "acme", Desbloqueo: dA,
	}, nil, nil)

	// Sincronizar de la misma cuenta sin Desbloqueo conserva la clave en memoria.
	s.Sincronizar(Tokens{
		Refresh: "r2", Subject: "ada", Issuer: "https://id.test",
		Cliente: ClientID, Organizacion: "acme",
	})
	if clave, _ := s.Desbloqueo(); !bytes.Equal(clave, claveA) {
		t.Fatal("Sincronizar de la misma cuenta sin clave borró el desbloqueo")
	}

	// Sincronizar con una clave nueva válida la adopta.
	s.Sincronizar(Tokens{
		Refresh: "r3", Subject: "ada", Issuer: "https://id.test",
		Cliente: ClientID, Organizacion: "acme", Desbloqueo: dB,
	})
	if clave, _ := s.Desbloqueo(); !bytes.Equal(clave, claveB) {
		t.Fatal("Sincronizar no adoptó la nueva clave de desbloqueo")
	}

	// Otra cuenta o cierre sí limpian la clave inmediatamente.
	s.Sincronizar(Tokens{
		Refresh: "r4", Subject: "beto", Issuer: "https://id.test",
		Cliente: ClientID, Organizacion: "acme",
	})
	if clave, _ := s.Desbloqueo(); clave != nil {
		t.Fatal("Sincronizar de otra cuenta conservó el desbloqueo anterior")
	}

	// Compartida conserva actuales.Desbloqueo si el almacén la perdió para la misma cuenta
	// y la vuelve a persistir al renovar.
	var persistido Tokens
	renovar := Compartida(
		func(_ context.Context, actuales Tokens) (Tokens, error) {
			return Tokens{Access: "a-new", Refresh: "r-new", Expiry: time.Now().Add(time.Hour)}, nil
		},
		func() (Tokens, error) {
			return Tokens{Refresh: "r2", Subject: "ada", Issuer: "https://id.test", Cliente: ClientID, Organizacion: "acme"}, nil
		},
		func(tok Tokens) error {
			persistido = tok
			return nil
		},
	)
	nuevos, err := renovar(t.Context(), Tokens{
		Refresh: "r1", Subject: "ada", Issuer: "https://id.test", Cliente: ClientID, Organizacion: "acme", Desbloqueo: dA,
	})
	if err != nil {
		t.Fatal(err)
	}
	if nuevos.Desbloqueo == nil || !bytes.Equal(nuevos.Desbloqueo.Clave, claveA) || persistido.Desbloqueo == nil || !bytes.Equal(persistido.Desbloqueo.Clave, claveA) {
		t.Fatal("Compartida no conservó ni repersistió el desbloqueo de la misma cuenta")
	}

	// Compartida nunca arrastra actuales.Desbloqueo a otra cuenta ni a otro emisor.
	renovarOtra := Compartida(
		func(_ context.Context, _ Tokens) (Tokens, error) {
			return Tokens{Access: "a-beto", Refresh: "r-beto", Expiry: time.Now().Add(time.Hour)}, nil
		},
		func() (Tokens, error) {
			return Tokens{Refresh: "r-beto-0", Subject: "beto", Issuer: "https://id.test", Cliente: ClientID}, nil
		},
		nil,
	)
	deBeto, err := renovarOtra(t.Context(), Tokens{Refresh: "r1", Subject: "ada", Issuer: "https://id.test", Desbloqueo: dA})
	if err != nil || deBeto.Desbloqueo != nil {
		t.Fatalf("Compartida filtró el desbloqueo a otra cuenta: %+v %v", deBeto.Desbloqueo, err)
	}
}

// Con el llavero temporalmente bloqueado (p. ej. dispositivo bloqueado en Apple,
// OSStatus -25308), Compartida no rota el refresh en Sytue ID ni borra la sesión ni su
// clave de desbloqueo en memoria.
func TestCompartidaConLlaveroBloqueadoNoRotaNiBorraSesion(t *testing.T) {
	aparte(t)
	clave := bytes.Repeat([]byte{4}, recoverywrap.UnlockKeyLen)
	llamadasIDP, guardados := 0, 0
	s := NewSession(
		Tokens{
			Access: "a-viejo", Refresh: "r1", Subject: "ada", Issuer: "https://id.test",
			Expiry: time.Now().Add(-time.Minute), Desbloqueo: &Desbloqueo{Clave: clave},
		},
		Compartida(
			func(context.Context, Tokens) (Tokens, error) {
				llamadasIDP++
				return Tokens{Access: "a-nuevo", Refresh: "r2", Expiry: time.Now().Add(time.Hour)}, nil
			},
			func() (Tokens, error) {
				return Tokens{}, errors.Join(ErrLlaveroBloqueado, errors.New("OSStatus -25308"))
			},
			func(Tokens) error {
				guardados++
				return nil
			},
		),
		func(Tokens) error {
			guardados++
			return nil
		},
	)
	if tok, err := s.AccessToken(t.Context()); tok != "" || !errors.Is(err, ErrLlaveroBloqueado) {
		t.Fatalf("AccessToken con llavero bloqueado = %q, %v; quiero ErrLlaveroBloqueado", tok, err)
	}
	if llamadasIDP != 0 || guardados != 0 {
		t.Fatalf("rotó o guardó con el llavero bloqueado: idp=%d guardados=%d", llamadasIDP, guardados)
	}
	if s.Subject() != "ada" {
		t.Fatalf("borró la sesión en memoria al bloquearse el llavero: subject=%q", s.Subject())
	}
	if got, _ := s.Desbloqueo(); !bytes.Equal(got, clave) {
		t.Fatal("borró la clave de desbloqueo en memoria al bloquearse el llavero")
	}
}

func TestSincronizarCierreRemotoPoneACeroDesbloqueoEnMemoria(t *testing.T) {
	aparte(t)
	clave := bytes.Repeat([]byte{9}, recoverywrap.UnlockKeyLen)
	s := NewSession(Tokens{
		Access: "a1", Refresh: "r1", Subject: "ada", Issuer: "https://id.test",
		Cliente: ClientID, Organizacion: "acme", Desbloqueo: &Desbloqueo{Clave: clave},
	}, nil, nil)
	enMemoria := s.tokens.Desbloqueo
	s.Sincronizar(Tokens{})
	if !bytes.Equal(enMemoria.Clave, make([]byte, recoverywrap.UnlockKeyLen)) {
		t.Fatal("Sincronizar un cierre remoto dejó la clave de desbloqueo en RAM")
	}
	if !bytes.Equal(clave, bytes.Repeat([]byte{9}, recoverywrap.UnlockKeyLen)) {
		t.Fatal("NewSession no aisló la copia del llamante")
	}
}
