// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package appstore es el cliente de la API de App Store Connect (v1) de las
// herramientas de Apple de tools/: autenticación con JWT ES256, peticiones
// JSON:API con reintentos, paginación y errores legibles.
//
// Sustituye al cliente que vivía en apps/fyne/scripts/appstore-publicar.py
// (clase Apple) y a apple_clave.py. Lo que se conserva a propósito:
//
//   - La clave admite las formas en que se pega en un secreto (NormalizarClave).
//     Lo que no se puede leer se rechaza ANTES de llamar a Apple y sin imprimir
//     el valor.
//   - El token no sale del proceso: ni argv, ni fichero, ni log. Se firma en
//     memoria con crypto/ecdsa (antes hacía falta `openssl` y un .p8 temporal).
//   - 429 y 5xx se reintentan tres veces con espera creciente (5, 10, 15 s); un
//     error de red, también. El resto es un ErrorHTTP con los `errors` de Apple.
//   - Los cuerpos van serializados como json.dumps de Python (tools/internal/pyjson):
//     mismo orden de claves y mismos separadores que veían las pruebas.
//
// Uso:
//
//	cred, err := appstore.CredencialesDelEntorno(nil)
//	c := appstore.Nuevo(cred)
//	app, err := c.Pedir("GET", "/v1/apps/123?fields[apps]=bundleId", nil)
//	todas, err := c.Lista("/v1/apps/123/appStoreVersions?limit=50")
//	_, err = c.Escribir("builds", pyjson.O("expired", true), nil, "b1", "")
//
// Las respuestas se devuelven decodificadas con json.Number (UseNumber), como
// map[string]any; los helpers de dato.go las recorren sin pánicos.
package appstore

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// APIPorDefecto es la de Apple; APPSTORE_API la cambia, solo en las pruebas.
const APIPorDefecto = "https://api.appstoreconnect.apple.com"

// Variables de entorno de la integración (secretos de GitHub Actions).
const (
	VarEmisor = "APP_STORE_CONNECT_ISSUER_ID"
	VarClave  = "APP_STORE_CONNECT_KEY_IDENTIFIER"
	VarPEM    = "APP_STORE_CONNECT_PRIVATE_KEY"
)

// Credenciales son las de la integración de la API.
type Credenciales struct {
	Emisor  string // APP_STORE_CONNECT_ISSUER_ID
	ClaveID string // APP_STORE_CONNECT_KEY_IDENTIFIER
	PEM     string // APP_STORE_CONNECT_PRIVATE_KEY ya normalizada
}

// CredencialesDelEntorno lee las tres variables y normaliza la clave. Un
// *ErrClave dice qué categoría de entrada no se pudo leer, sin su contenido.
func CredencialesDelEntorno(entorno Entorno) (Credenciales, error) {
	if entorno == nil {
		entorno = os.LookupEnv
	}
	emisor, _ := entorno(VarEmisor)
	id, _ := entorno(VarClave)
	crudo, _ := entorno(VarPEM)
	pemNormal, err := NormalizarClave(crudo, entorno)
	if err != nil {
		return Credenciales{}, err
	}
	return Credenciales{Emisor: emisor, ClaveID: id, PEM: pemNormal}, nil
}

// ErrClaveES256 es una clave que se lee como PEM pero no es EC P-256.
var ErrClaveES256 = errors.New("la clave no es EC P-256")

// ClaveES256 lee el PEM normalizado (PKCS#8 o SEC1) y exige P-256, que es lo
// único que admite ES256.
func ClaveES256(texto string) (*ecdsa.PrivateKey, error) {
	bloque, _ := pem.Decode([]byte(texto))
	if bloque == nil {
		return nil, ErrClaveES256
	}
	var clave any
	var err error
	switch bloque.Type {
	case "PRIVATE KEY":
		clave, err = x509.ParsePKCS8PrivateKey(bloque.Bytes)
	case "EC PRIVATE KEY":
		clave, err = x509.ParseECPrivateKey(bloque.Bytes)
	default:
		return nil, ErrClaveES256
	}
	ec, ok := clave.(*ecdsa.PrivateKey)
	if err != nil || !ok || ec.Curve != elliptic.P256() {
		return nil, ErrClaveES256
	}
	return ec, nil
}

// FirmarJWT devuelve el token de la API con validez de quince minutos (Apple
// admite veinte como mucho). La firma ES256 va como r‖s de 32 bytes cada uno.
func FirmarJWT(clave *ecdsa.PrivateKey, emisor, claveID string, ahora time.Time) (string, error) {
	b64 := base64.RawURLEncoding.EncodeToString
	cabecera := pyjson.O("alg", "ES256", "kid", claveID, "typ", "JWT")
	t := ahora.Unix()
	cuerpo := pyjson.O("iss", emisor, "iat", t, "exp", t+900, "aud", "appstoreconnect-v1")
	firmar := b64([]byte(pyjson.Debe(cabecera, false))) + "." + b64([]byte(pyjson.Debe(cuerpo, false)))
	suma := sha256.Sum256([]byte(firmar))
	r, s, err := ecdsa.Sign(rand.Reader, clave, suma[:])
	if err != nil {
		return "", err
	}
	firma := make([]byte, 64)
	r.FillBytes(firma[:32])
	s.FillBytes(firma[32:])
	return firmar + "." + b64(firma), nil
}

// ErrorHTTP es una respuesta de Apple que no es 2xx ni se tolera.
type ErrorHTTP struct {
	Codigo  int
	Metodo  string
	Ruta    string   // sin la consulta
	Errores []string // «code: detail» de cada error de Apple
}

func (e *ErrorHTTP) Error() string {
	detalle := strings.Join(e.Errores, "; ")
	if detalle == "" {
		detalle = "sin detalle"
	}
	return fmt.Sprintf("HTTP %d %s %s: %s", e.Codigo, e.Metodo, e.Ruta, detalle)
}

// ErrorRed es un fallo de transporte que persistió tras los reintentos.
type ErrorRed struct {
	Metodo, Ruta string
	Causa        error
}

func (e *ErrorRed) Error() string { return fmt.Sprintf("%s %s: %v", e.Metodo, e.Ruta, e.Causa) }
func (e *ErrorRed) Unwrap() error { return e.Causa }

// Cliente habla con la API. El valor cero no sirve: se crea con Nuevo.
type Cliente struct {
	// Base de la API; Nuevo la toma de APPSTORE_API o usa APIPorDefecto.
	Base string
	// HTTP con plazo de 120 s por petición.
	HTTP *http.Client
	// Esperar entre reintentos; las pruebas lo sustituyen para no dormir.
	Esperar func(time.Duration)
	// Ahora para el token; las pruebas fijan el reloj.
	Ahora func() time.Time

	cred   Credenciales
	mu     sync.Mutex
	clave  *ecdsa.PrivateKey
	token  string
	caduca time.Time
}

// Nuevo crea el cliente. La clave se comprueba al pedir el primer token.
func Nuevo(cred Credenciales) *Cliente {
	base := os.Getenv("APPSTORE_API")
	if base == "" {
		base = APIPorDefecto
	}
	return &Cliente{
		Base:    base,
		HTTP:    &http.Client{Timeout: 120 * time.Second},
		Esperar: time.Sleep,
		Ahora:   time.Now,
		cred:    cred,
	}
}

// Token es el JWT vigente; se renueva solo cuando le quedan menos de dos minutos.
// Si la clave no es EC P-256, devuelve ErrClaveES256.
func (c *Cliente) Token() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ahora := c.Ahora()
	if c.token != "" && ahora.Before(c.caduca.Add(-120*time.Second)) {
		return c.token, nil
	}
	if c.clave == nil {
		clave, err := ClaveES256(c.cred.PEM)
		if err != nil {
			return "", err
		}
		c.clave = clave
	}
	token, err := FirmarJWT(c.clave, c.cred.Emisor, c.cred.ClaveID, ahora)
	if err != nil {
		return "", err
	}
	c.token, c.caduca = token, time.Unix(ahora.Unix()+900, 0)
	return c.token, nil
}

func sinConsulta(ruta string) string {
	r, _, _ := strings.Cut(ruta, "?")
	return r
}

var reintentables = []int{429, 500, 502, 503, 504}

// errReintentar marca un intento fallido que merece otro.
type errReintentar struct{ causa error }

func (e errReintentar) Error() string { return e.causa.Error() }

// Pedir hace la petición y devuelve el JSON decodificado (un mapa vacío si la
// respuesta no trae cuerpo). Si el código está en tolerar (p. ej. 404),
// devuelve un mapa nil sin error, como el None de Python. cuerpo se serializa
// como json.dumps. Los fallos de red y los 429/5xx se reintentan cuatro veces
// en total, esperando 5, 10 y 15 s.
func (c *Cliente) Pedir(metodo, ruta string, cuerpo any, tolerar ...int) (map[string]any, error) {
	texto, tolerado, err := c.crudo(metodo, ruta, cuerpo, tolerar)
	if err != nil || tolerado {
		return nil, err
	}
	v := map[string]any{}
	if len(texto) > 0 && Decodificar(texto, &v) != nil {
		return nil, &ErrorJSON{metodo, sinConsulta(ruta)}
	}
	if v == nil {
		v = map[string]any{}
	}
	return v, nil
}

// PedirOrdenado es Pedir (sin códigos tolerados) con los objetos en el orden en
// que los escribe Apple, como el dict de json.loads: para quien imprime claves de
// una respuesta tal como llegan.
func (c *Cliente) PedirOrdenado(metodo, ruta string, cuerpo any) (pyjson.Objeto, error) {
	texto, _, err := c.crudo(metodo, ruta, cuerpo, nil)
	if err != nil {
		return nil, err
	}
	if len(texto) == 0 {
		return pyjson.Objeto{}, nil
	}
	v, err := pyjson.LeerOrdenado(texto)
	o, esObjeto := v.(pyjson.Objeto)
	switch {
	case err != nil || (v != nil && !esObjeto):
		return nil, &ErrorJSON{metodo, sinConsulta(ruta)}
	case v == nil:
		return pyjson.Objeto{}, nil
	}
	return o, nil
}

// ErrorJSON es una respuesta 2xx que no es un objeto JSON legible (el ValueError
// de json.loads en Python).
type ErrorJSON struct{ Metodo, Ruta string }

func (e *ErrorJSON) Error() string {
	return fmt.Sprintf("%s %s: respuesta JSON ilegible", e.Metodo, e.Ruta)
}

// crudo hace la petición con sus reintentos y devuelve el cuerpo de una respuesta
// 2xx, o tolerado si el código está en tolerar.
func (c *Cliente) crudo(metodo, ruta string, cuerpo any, tolerar []int) ([]byte, bool, error) {
	url := ruta
	if !strings.HasPrefix(ruta, "http") {
		url = c.Base + ruta
	}
	var datos []byte
	if cuerpo != nil {
		s, err := pyjson.Dumps(cuerpo)
		if err != nil {
			return nil, false, err
		}
		datos = []byte(s)
	}
	for intento := 0; ; intento++ {
		texto, tolerado, err := c.intento(metodo, url, ruta, datos, tolerar)
		var otra errReintentar
		if !errors.As(err, &otra) {
			return texto, tolerado, err
		}
		if intento >= 3 {
			return nil, false, otra.causa
		}
		c.Esperar(time.Duration(5*(intento+1)) * time.Second)
	}
}

func (c *Cliente) intento(metodo, url, ruta string, datos []byte, tolerar []int) ([]byte, bool, error) {
	token, err := c.Token()
	if err != nil {
		return nil, false, err
	}
	cuerpo := io.Reader(http.NoBody)
	if datos != nil {
		cuerpo = bytes.NewReader(datos)
	}
	pet, err := http.NewRequest(metodo, url, cuerpo) //nolint:noctx // el plazo lo pone el cliente HTTP.
	if err != nil {
		return nil, false, &ErrorRed{metodo, sinConsulta(ruta), err}
	}
	pet.Header.Set("Authorization", "Bearer "+token)
	if datos != nil {
		pet.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(pet)
	if err != nil {
		return nil, false, errReintentar{&ErrorRed{metodo, sinConsulta(ruta), err}}
	}
	texto, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		return nil, false, errReintentar{&ErrorRed{metodo, sinConsulta(ruta), err}}
	}
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return texto, false, nil
	case slices.Contains(tolerar, resp.StatusCode):
		return nil, true, nil
	}
	e := &ErrorHTTP{Codigo: resp.StatusCode, Metodo: metodo, Ruta: sinConsulta(ruta), Errores: erroresDe(texto)}
	if slices.Contains(reintentables, resp.StatusCode) {
		return nil, false, errReintentar{e}
	}
	return nil, false, e
}

func erroresDe(texto []byte) []string {
	var r struct {
		Errors []map[string]any `json:"errors"`
	}
	if Decodificar(texto, &r) != nil {
		return nil
	}
	errores := make([]string, 0, len(r.Errors))
	for _, x := range r.Errors {
		errores = append(errores, strNone(x["code"])+": "+strNone(x["detail"]))
	}
	return errores
}

// strNone es Str salvo que la ausencia se escribe «None», como un f-string.
func strNone(v any) string {
	if v == nil {
		return "None"
	}
	return Str(v)
}

// Decodificar es json.Unmarshal con json.Number, para no perder enteros grandes.
func Decodificar(datos []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(datos))
	dec.UseNumber()
	return dec.Decode(v)
}

// Lista devuelve todos los elementos de una colección, siguiendo links.next.
func (c *Cliente) Lista(ruta string) ([]map[string]any, error) {
	var todo []map[string]any
	r, err := c.Pedir(http.MethodGet, ruta, nil)
	for err == nil && len(r) > 0 {
		for _, x := range Arr(r["data"]) {
			todo = append(todo, Map(x))
		}
		sig := Str(Get(r, "links", "next"))
		if sig == "" {
			break
		}
		r, err = c.Pedir(http.MethodGet, sig, nil)
	}
	return todo, err
}

// Escribir hace POST (sin id) o PATCH (con id) de un recurso JSON:API. rels
// lleva cada relación como su `data` (Rel o una lista de Rel). ruta cambia la
// colección (`/v1/<tipo>` por defecto).
func (c *Cliente) Escribir(tipo string, attrs, rels pyjson.Objeto, id, ruta string) (map[string]any, error) {
	metodo, ruta, cuerpo := Escritura(tipo, attrs, rels, id, ruta)
	return c.Pedir(metodo, ruta, cuerpo)
}

// Escritura es el método, la ruta y el cuerpo de Escribir: el `escribir` de la
// clase Apple de Python.
func Escritura(tipo string, attrs, rels pyjson.Objeto, id, ruta string) (string, string, pyjson.Objeto) {
	data := pyjson.O("type", tipo)
	if id != "" {
		data = append(data, pyjson.Par{Clave: "id", Valor: id})
	}
	if len(attrs) > 0 {
		data = append(data, pyjson.Par{Clave: "attributes", Valor: attrs})
	}
	if len(rels) > 0 {
		relaciones := make(pyjson.Objeto, 0, len(rels))
		for _, p := range rels {
			relaciones = append(relaciones, pyjson.Par{Clave: p.Clave, Valor: pyjson.O("data", p.Valor)})
		}
		data = append(data, pyjson.Par{Clave: "relationships", Valor: relaciones})
	}
	if ruta == "" {
		ruta = "/v1/" + tipo
	}
	if id != "" {
		return http.MethodPatch, ruta + "/" + id, pyjson.O("data", data)
	}
	return http.MethodPost, ruta, pyjson.O("data", data)
}

// Ordenado hace una petición y devuelve el objeto JSON en el orden de Apple: el
// Cliente, o un envoltorio que lo restringe (solo lectura).
type Ordenado interface {
	PedirOrdenado(metodo, ruta string, cuerpo any) (pyjson.Objeto, error)
}

// Ordenada da a cualquier Ordenado la `lista` y el `escribir` de la clase Apple
// de Python, con los objetos en su orden: cada página y cada escritura pasan por
// su PedirOrdenado.
type Ordenada struct{ Ordenado }

// Lista devuelve todos los elementos de una colección, siguiendo links.next.
func (o Ordenada) Lista(ruta string) ([]any, error) {
	var todo []any
	r, err := o.PedirOrdenado(http.MethodGet, ruta, nil)
	for err == nil && len(r) > 0 {
		if datos, hay := r.Valor("data"); hay {
			lista, _ := datos.([]any)
			todo = append(todo, lista...)
		}
		enlaces, _ := r.Valor("links")
		siguiente, _ := Objeto(enlaces).Valor("next")
		sig, _ := siguiente.(string)
		if sig == "" {
			break
		}
		r, err = o.PedirOrdenado(http.MethodGet, sig, nil)
	}
	return todo, err
}

// Escribir es Cliente.Escribir con la respuesta en su orden.
func (o Ordenada) Escribir(tipo string, attrs, rels pyjson.Objeto, id string) (pyjson.Objeto, error) {
	metodo, ruta, cuerpo := Escritura(tipo, attrs, rels, id, "")
	return o.PedirOrdenado(metodo, ruta, cuerpo)
}

// Pedir es PedirOrdenado, con el nombre del `pedir` de Python.
func (o Ordenada) Pedir(metodo, ruta string, cuerpo any) (pyjson.Objeto, error) {
	return o.PedirOrdenado(metodo, ruta, cuerpo)
}

// Objeto es v como objeto ordenado, o uno vacío si no lo es.
func Objeto(v any) pyjson.Objeto {
	o, _ := v.(pyjson.Objeto)
	return o
}

// Rel es la referencia JSON:API {"type": tipo, "id": id}.
func Rel(tipo, id string) pyjson.Objeto { return pyjson.O("type", tipo, "id", id) }
