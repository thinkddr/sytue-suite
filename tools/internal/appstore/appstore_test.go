// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package appstore

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

func claveDePrueba(t *testing.T) (*ecdsa.PrivateKey, string) {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		t.Fatal(err)
	}
	return k, string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

func entornoDe(m map[string]string) Entorno {
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
}

// Todas las formas en que se pega el .p8 en un secreto dan el mismo PEM.
func TestNormalizarClaveAdmiteLasFormasDelSecreto(t *testing.T) {
	_, p := claveDePrueba(t)
	dir := t.TempDir()
	archivo := filepath.Join(dir, "clave.p8")
	if err := os.WriteFile(archivo, []byte(strings.ReplaceAll(p, "\n", "\r\n")), 0o600); err != nil {
		t.Fatal(err)
	}
	lineas := strings.Split(strings.TrimSuffix(p, "\n"), "\n")
	entorno := entornoDe(map[string]string{"OTRA": p, "HOME": dir})
	for nombre, valor := range map[string]string{
		"pem":        p,
		"escapada":   strings.ReplaceAll(p, "\n", `\n`),
		"base64-pem": base64.StdEncoding.EncodeToString([]byte(p)),
		"base64-der": strings.Join(lineas[1:len(lineas)-1], ""),
		"crlf-bom":   "\ufeff" + strings.ReplaceAll(p, "\n", "\r\n"),
		"archivo":    "@file:" + archivo,
		"casa":       "@file:~/clave.p8",
		"variable":   "@env:OTRA",
	} {
		got, err := NormalizarClave(valor, entorno)
		if err != nil || got != p {
			t.Errorf("%s: %v\n%q\n%q", nombre, err, got, p)
		}
	}
}

func TestNormalizarClaveRechazaSinMostrarNada(t *testing.T) {
	entorno := entornoDe(map[string]string{"CICLO": "@env:CICLO", "VACIA": ""})
	// Partido: entero, gitleaks toma estos PEM sin clave por una de verdad.
	marca := "PRIVATE " + "KEY-----"
	for valor, motivo := range map[string]string{
		"@file:/no/existe":     "referencia @file sin un archivo de clave legible",
		"@env:NO_EXISTE":       "referencia @env sin una variable válida",
		"@env:VACIA":           "referencia @env sin una variable válida",
		"@env:1MAL":            "referencia @env sin una variable válida",
		"@env:CICLO":           "referencia circular de clave",
		"credencial-invalida":  "formato de clave no reconocido",
		`{"private_key": "x"}`: "formato de clave no reconocido",
		"-----BEGIN " + marca + "\n\n-----END " + marca:    "cuerpo PEM vacío",
		"-----BEGIN " + marca + "\nQQ=\n-----END " + marca: "cuerpo PEM no reconocido",
	} {
		_, err := NormalizarClave(valor, entorno)
		var e *ErrClave
		if !errors.As(err, &e) || e.Motivo != motivo {
			t.Errorf("%q: %v, no %q", valor, err, motivo)
		}
	}
	// Ocho saltos como mucho.
	m := map[string]string{}
	for i := range 9 {
		m["V"+string(rune('A'+i))] = "@env:V" + string(rune('A'+i+1))
	}
	if _, err := NormalizarClave("@env:VA", entornoDe(m)); err == nil || err.Error() != "demasiadas referencias de clave" {
		t.Errorf("cadena larga: %v", err)
	}
}

func TestNormalizarClaveFirmaNoResuelveReferencias(t *testing.T) {
	for _, valor := range []string{"@file:/fixture/no-leer", "@env:NO_LEER", base64.StdEncoding.EncodeToString([]byte("@file:/fixture/no-leer"))} {
		if _, err := NormalizarClaveFirma(valor); err == nil {
			t.Errorf("%q: una referencia en la clave de firma se aceptó", valor)
		}
	}
}

// Traducido de apple_llavero-test.py: PEM RSA con espacios, \r\n escapados y en base64.
func TestNormalizarClaveFirmaRSAPEMYBase64(t *testing.T) {
	tipo := "RSA " + "PRIVATE KEY"
	cuerpo := base64.StdEncoding.EncodeToString([]byte("material-sintetico-de-prueba-para-normalizar-columnas-64-exactas-rsa"))
	cruda := "  -----BEGIN " + tipo + `-----\r\n ` + cuerpo[:40] + "  " + cuerpo[40:] + ` \n-----END ` + tipo + "-----  "
	esperada := "-----BEGIN " + tipo + "-----\n" + cuerpo[:64] + "\n" + cuerpo[64:] + "\n-----END " + tipo + "-----\n"
	if got, err := NormalizarClaveFirma(cruda); err != nil || got != esperada {
		t.Errorf("cruda: %v\n%q", err, got)
	}
	if got, err := NormalizarClaveFirma(base64.StdEncoding.EncodeToString([]byte(esperada))); err != nil || got != esperada {
		t.Errorf("base64: %v\n%q", err, got)
	}
}

func TestNormalizarClaveFirmaDERBase64PKCS1YPKCS8(t *testing.T) {
	clave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	p1 := base64.StdEncoding.EncodeToString(x509.MarshalPKCS1PrivateKey(clave))
	der8, _ := x509.MarshalPKCS8PrivateKey(clave)
	p8 := base64.StdEncoding.EncodeToString(der8)
	pem1, err := NormalizarClaveFirma(p1)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := pem.Decode([]byte(pem1)); b == nil || b.Type != "RSA PRIVATE KEY" {
		t.Fatalf("PKCS#1 sin cabecera RSA: %q", pem1)
	} else if _, err := x509.ParsePKCS1PrivateKey(b.Bytes); err != nil {
		t.Fatal(err)
	}
	pem8, err := NormalizarClaveFirma(p8)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := pem.Decode([]byte(pem8)); b == nil || b.Type != "PRIVATE KEY" {
		t.Fatalf("PKCS#8 sin cabecera PRIVATE KEY: %q", pem8)
	} else if _, err := x509.ParsePKCS8PrivateKey(b.Bytes); err != nil {
		t.Fatal(err)
	}
	tipo := "RSA " + "PRIVATE KEY"
	for nombre, v := range map[string]string{
		"sin espacios": "-----BEGIN " + tipo + "-----" + p1 + "-----END " + tipo + "-----",
		"cr suelto":    "-----BEGIN " + tipo + "-----\r" + p1 + "\r-----END " + tipo + "-----\r",
	} {
		if got, err := NormalizarClaveFirma(v); err != nil || got != pem1 {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	if _, err := NormalizarClaveFirma("-----BEGIN " + tipo + "-----\n\n-----END " + tipo + "-----"); err == nil {
		t.Error("un PEM vacío se aceptó")
	}
}

// Ningún delimitador PEM literal en las fuentes: los escáneres de secretos los
// toman por una clave filtrada.
func TestSinDelimitadoresPEMLiterales(t *testing.T) {
	fuentes, _ := filepath.Glob("*.go")
	for _, f := range fuentes {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		datos, err := os.ReadFile(f) //nolint:gosec // G304: fuentes del paquete.
		if err != nil {
			t.Fatal(err)
		}
		for _, tipo := range []string{"RSA PRIVATE KEY", "EC PRIVATE KEY"} {
			for _, borde := range []string{"BEGIN", "END"} {
				if d := "-----" + borde + " " + tipo + "-----"; strings.Contains(string(datos), d) {
					t.Errorf("%s contiene el delimitador literal %q", f, d)
				}
			}
		}
	}
}

func TestClaveES256ExigeP256(t *testing.T) {
	_, p := claveDePrueba(t)
	if _, err := ClaveES256(p); err != nil {
		t.Fatal(err)
	}
	otra, _ := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	der, _ := x509.MarshalECPrivateKey(otra)
	if _, err := ClaveES256(string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}))); !errors.Is(err, ErrClaveES256) {
		t.Fatalf("P-384 aceptada: %v", err)
	}
}

type apiPrueba struct {
	mu         sync.Mutex
	pub        *ecdsa.PublicKey
	peticiones []string
	responder  func(w http.ResponseWriter, r *http.Request, cuerpo string)
}

func (a *apiPrueba) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	b, _ := io.ReadAll(r.Body)
	a.peticiones = append(a.peticiones, r.Method+" "+r.RequestURI+" "+string(b))
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	partes := strings.Split(token, ".")
	firma, _ := base64.RawURLEncoding.DecodeString(partes[len(partes)-1])
	suma := sha256.Sum256([]byte(partes[0] + "." + partes[1]))
	if len(partes) != 3 || len(firma) != 64 || !ecdsa.Verify(a.pub, suma[:], new(big.Int).SetBytes(firma[:32]), new(big.Int).SetBytes(firma[32:])) {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	a.responder(w, r, string(b))
}

func clientePrueba(t *testing.T, responder func(w http.ResponseWriter, r *http.Request, cuerpo string)) (*Cliente, *apiPrueba, *[]time.Duration) {
	t.Helper()
	k, p := claveDePrueba(t)
	api := &apiPrueba{pub: &k.PublicKey, responder: responder}
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	c := Nuevo(Credenciales{Emisor: "emisor", ClaveID: "ABC123", PEM: p})
	c.Base = srv.URL
	var esperas []time.Duration
	c.Esperar = func(d time.Duration) { esperas = append(esperas, d) }
	return c, api, &esperas
}

func TestJWTComoLoPideApple(t *testing.T) {
	c, _, _ := clientePrueba(t, nil)
	c.Ahora = func() time.Time { return time.Unix(1_700_000_000, 0) }
	token, err := c.Token()
	if err != nil {
		t.Fatal(err)
	}
	partes := strings.Split(token, ".")
	cab, _ := base64.RawURLEncoding.DecodeString(partes[0])
	cuerpo, _ := base64.RawURLEncoding.DecodeString(partes[1])
	if string(cab) != `{"alg": "ES256", "kid": "ABC123", "typ": "JWT"}` {
		t.Errorf("cabecera %s", cab)
	}
	if string(cuerpo) != `{"iss": "emisor", "iat": 1700000000, "exp": 1700000900, "aud": "appstoreconnect-v1"}` {
		t.Errorf("cuerpo %s", cuerpo)
	}
	// Mismo token mientras le queden más de dos minutos; uno nuevo después.
	c.Ahora = func() time.Time { return time.Unix(1_700_000_000+779, 0) }
	if otro, _ := c.Token(); otro != token {
		t.Error("el token se renovó antes de tiempo")
	}
	c.Ahora = func() time.Time { return time.Unix(1_700_000_000+780, 0) }
	if otro, _ := c.Token(); otro == token {
		t.Error("el token no se renovó a dos minutos de caducar")
	}
}

func TestPedirReintentaToleraYExplicaErrores(t *testing.T) {
	var n int
	c, api, esperas := clientePrueba(t, func(w http.ResponseWriter, r *http.Request, _ string) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/v1/inestable"):
			n++
			if n < 3 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			_, _ = w.Write([]byte(`{"data": {"id": "1"}}`))
		case r.URL.Path == "/v1/no-esta":
			w.WriteHeader(http.StatusNotFound)
		case r.URL.Path == "/v1/vacio":
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"errors": [{"code": "ENTITY_ERROR", "detail": "falta algo"}, {"code": "OTRO", "detail": "y otro"}]}`))
		}
	})
	r, err := c.Pedir("GET", "/v1/inestable?limit=1", nil)
	if err != nil || Str(Get(r, "data", "id")) != "1" {
		t.Fatalf("%v %v", r, err)
	}
	if len(*esperas) != 2 || (*esperas)[0] != 5*time.Second || (*esperas)[1] != 10*time.Second {
		t.Errorf("esperas %v", *esperas)
	}
	if r, err := c.Pedir("GET", "/v1/no-esta", nil, 404); r != nil || err != nil {
		t.Errorf("404 tolerado: %v %v", r, err)
	}
	if r, err := c.Pedir("DELETE", "/v1/vacio", nil); err != nil || r == nil || len(r) != 0 {
		t.Errorf("sin cuerpo: %v %v", r, err)
	}
	_, err = c.Pedir("PATCH", "/v1/conflicto/1?x=y", pyjson.O("data", 1))
	var e *ErrorHTTP
	if !errors.As(err, &e) || err.Error() != "HTTP 409 PATCH /v1/conflicto/1: ENTITY_ERROR: falta algo; OTRO: y otro" {
		t.Errorf("error %v", err)
	}
	if !strings.HasSuffix(api.peticiones[len(api.peticiones)-1], ` {"data": 1}`) {
		t.Errorf("cuerpo %q", api.peticiones[len(api.peticiones)-1])
	}
}

func TestListaSigueLasPaginasYEscribirComoJSONAPI(t *testing.T) {
	var base string
	c, api, _ := clientePrueba(t, func(w http.ResponseWriter, r *http.Request, _ string) {
		var resp any
		switch r.URL.Query().Get("p") {
		case "":
			resp = map[string]any{"data": []any{map[string]any{"id": "a"}}, "links": map[string]any{"next": base + "/v1/cosas?p=2"}}
		case "2":
			resp = map[string]any{"data": []any{map[string]any{"id": "b"}}, "links": map[string]any{}}
		}
		if r.Method != http.MethodGet {
			resp = map[string]any{"data": map[string]any{"id": "nuevo"}}
		}
		b, _ := json.Marshal(resp)
		_, _ = w.Write(b)
	})
	base = c.Base
	todo, err := c.Lista("/v1/cosas?limit=1")
	if err != nil || len(todo) != 2 || Str(todo[1]["id"]) != "b" {
		t.Fatalf("%v %v", todo, err)
	}
	if _, err := c.Escribir("appInfos", nil, pyjson.O("primaryCategory", Rel("appCategories", "BUSINESS")), "info1", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Escribir("appScreenshotSets", pyjson.O("screenshotDisplayType", "APP_DESKTOP"), nil, "", ""); err != nil {
		t.Fatal(err)
	}
	for i, esperado := range []string{
		`PATCH /v1/appInfos/info1 {"data": {"type": "appInfos", "id": "info1", "relationships": {"primaryCategory": {"data": {"type": "appCategories", "id": "BUSINESS"}}}}}`,
		`POST /v1/appScreenshotSets {"data": {"type": "appScreenshotSets", "attributes": {"screenshotDisplayType": "APP_DESKTOP"}}}`,
	} {
		if got := api.peticiones[len(api.peticiones)-2+i]; got != esperado {
			t.Errorf("\n%s\n%s", got, esperado)
		}
	}
}
