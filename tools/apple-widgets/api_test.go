// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
	"git.sytue.eu/sytue/one/tools/internal/catalogo"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// La consulta y --registrar de punta a punta: el cliente real de App Store
// Connect (JWT, JSON:API, paginación) contra una API sintética por HTTP con los
// App ID del catálogo y sus capacidades.

type apiFalsa struct {
	mu          sync.Mutex
	url         string
	hosts       map[string]pyjson.Objeto // por identificador
	extensiones map[string]pyjson.Objeto
	capacidades map[string][]any // por id del App ID
	peticiones  []string         // «MÉTODO ruta?consulta»
	fallos      map[string]int   // identificador → código de error al buscarlo
	roto        string           // identificador cuya búsqueda responde JSON ilegible
	paginar     bool             // el host llega en una segunda página
}

func nuevaAPI(t *testing.T, hosts ...string) *apiFalsa {
	t.Helper()
	a := &apiFalsa{
		hosts: map[string]pyjson.Objeto{}, extensiones: map[string]pyjson.Objeto{},
		capacidades: map[string][]any{}, fallos: map[string]int{},
	}
	for _, h := range hosts {
		a.hosts[h] = pyjson.O("type", "bundleIds", "id", "host-"+h, "attributes",
			pyjson.O("identifier", h, "platform", "UNIVERSAL", "seedId", "TEAM"))
	}
	srv := httptest.NewServer(http.HandlerFunc(a.servir))
	t.Cleanup(srv.Close)
	a.url = srv.URL
	return a
}

func (a *apiFalsa) escrituras() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	var r []string
	for _, p := range a.peticiones {
		if !strings.HasPrefix(p, "GET ") {
			r = append(r, p)
		}
	}
	return r
}

func responder(w http.ResponseWriter, codigo int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	_, _ = io.WriteString(w, pyjson.Debe(v, false))
}

func (a *apiFalsa) servir(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.peticiones = append(a.peticiones, r.Method+" "+r.URL.RequestURI())
	if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ey") {
		responder(w, 401, pyjson.O("errors", []any{pyjson.O("code", "NOT_AUTHORIZED", "detail", "sin JWT")}))
		return
	}
	var cuerpo pyjson.Objeto
	if r.Body != nil {
		datos, _ := io.ReadAll(r.Body)
		if len(datos) > 0 {
			v, err := pyjson.LeerOrdenado(datos)
			if err != nil {
				responder(w, 400, pyjson.O("errors", []any{}))
				return
			}
			cuerpo, _ = v.(pyjson.Objeto)
		}
	}
	data, _ := cuerpo.Valor("data")
	attrs, _ := appstore.Objeto(data).Valor("attributes")
	partes := strings.Split(strings.TrimPrefix(r.URL.Path, "/v1/"), "/")
	switch {
	case r.Method == http.MethodGet && len(partes) == 1 && partes[0] == "bundleIds":
		id := r.URL.Query().Get("filter[identifier]")
		if codigo := a.fallos[id]; codigo != 0 {
			responder(w, codigo, pyjson.O("errors", []any{pyjson.O("code", "NOT_FOUND", "detail", "no existe")}))
			return
		}
		if id == a.roto {
			_, _ = io.WriteString(w, "{no es JSON")
			return
		}
		datos := []any{}
		if h := a.hosts[id]; h != nil {
			if a.paginar && r.URL.Query().Get("cursor") == "" {
				responder(w, 200, pyjson.O("data", []any{}, "links",
					pyjson.O("self", a.url+r.URL.RequestURI(), "next", a.url+r.URL.RequestURI()+"&cursor=2")))
				return
			}
			datos = append(datos, h)
		}
		if e := a.extensiones[id]; e != nil {
			datos = append(datos, e)
		}
		responder(w, 200, pyjson.O("data", datos, "links", pyjson.O("self", a.url+r.URL.RequestURI())))
	case r.Method == http.MethodGet && len(partes) == 3 && partes[2] == "bundleIdCapabilities":
		responder(w, 200, pyjson.O("data", append([]any{}, a.capacidades[partes[1]]...)))
	case r.Method == http.MethodPost && r.URL.Path == "/v1/bundleIds":
		identificador, _ := appstore.Objeto(attrs).Valor("identifier")
		id, _ := identificador.(string)
		a.extensiones[id] = pyjson.O("type", "bundleIds", "id", "widget-"+id, "attributes", attrs)
		responder(w, 201, pyjson.O("data", a.extensiones[id]))
	case r.Method == http.MethodPost && r.URL.Path == "/v1/bundleIdCapabilities":
		rels, _ := appstore.Objeto(data).Valor("relationships")
		bundle, _ := appstore.Objeto(rels).Valor("bundleId")
		datos, _ := appstore.Objeto(bundle).Valor("data")
		dueño, _ := appstore.Objeto(datos).Valor("id")
		id, _ := dueño.(string)
		tipo, _ := appstore.Objeto(attrs).Valor("capabilityType")
		capacidad := pyjson.O("type", "bundleIdCapabilities", "id", id+"_"+tipo.(string), "attributes", attrs)
		a.capacidades[id] = append(a.capacidades[id], capacidad)
		responder(w, 201, pyjson.O("data", capacidad))
	default:
		responder(w, 404, pyjson.O("errors", []any{pyjson.O("code", "NOT_FOUND", "detail", r.Method+" "+r.URL.Path)}))
	}
}

func claveEC(t *testing.T, curva elliptic.Curve) string {
	t.Helper()
	clave, err := ecdsa.GenerateKey(curva, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(clave)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

// consultarAPI ejecuta apple-widgets con las credenciales de prueba contra la API.
func consultarAPI(t *testing.T, a *apiFalsa, entorno map[string]string, args ...string) (int, string, string) {
	t.Helper()
	raiz, err := catalogo.BuscarRaiz(".")
	if err != nil {
		t.Fatal(err)
	}
	if entorno == nil {
		entorno = map[string]string{
			appstore.VarEmisor: "emisor", appstore.VarClave: "CLAVE", appstore.VarPEM: claveEC(t, elliptic.P256()),
		}
	}
	entorno["APPSTORE_API"] = a.url
	var salida, errores bytes.Buffer
	codigo := ejecutar(raiz, args, func(v string) (string, bool) {
		x, hay := entorno[v]
		return x, hay
	}, conectar, &salida, &errores)
	return codigo, salida.String(), errores.String()
}

func lineas(t *testing.T, salida string) []pyjson.Objeto {
	t.Helper()
	var r []pyjson.Objeto
	for _, l := range strings.Split(strings.TrimSuffix(salida, "\n"), "\n") {
		if l == "" {
			continue
		}
		v, err := pyjson.LeerOrdenado([]byte(l))
		if err != nil {
			t.Fatalf("línea que no es JSON: %q", l)
		}
		r = append(r, v.(pyjson.Objeto))
	}
	return r
}

func valor(o pyjson.Objeto, clave string) string {
	v, _ := o.Valor(clave)
	return pyjson.Debe(v, false)
}

func entornoWidgets(t *testing.T, despertar string) {
	t.Helper()
	t.Setenv("SYTUE_WIDGETS_APPLE", "1")
	t.Setenv("SYTUE_DESPERTAR_APPLE", despertar)
}

// Por defecto sólo hace GET: sin la extensión o sin sus capacidades, salida 1
// para el operador y ninguna escritura.
func TestUnaConsultaIncompletaNoDaVerdeAlOperador(t *testing.T) {
	entornoWidgets(t, "0")
	for _, registrado := range []bool{false, true} {
		a := nuevaAPI(t, "eu.sytue.rooms")
		if registrado {
			a.extensiones["eu.sytue.rooms.widgets"] = pyjson.O("id", "widget", "attributes",
				pyjson.O("identifier", "eu.sytue.rooms.widgets", "platform", "UNIVERSAL"))
		}
		codigo, salida, errores := consultarAPI(t, a, nil, "rooms")
		l := lineas(t, salida)
		if codigo != 1 || errores != "" || len(l) != 1 {
			t.Fatalf("registrado=%v: %d %q %q", registrado, codigo, salida, errores)
		}
		if valor(l[0], "registrationReady") != "false" || valor(l[0], "groupAssociationVerified") != "false" ||
			valor(l[0], "registered") != pyjson.Debe(registrado, false) {
			t.Errorf("registrado=%v: %s", registrado, salida)
		}
		if e := a.escrituras(); len(e) != 0 {
			t.Errorf("registrado=%v: escrituras %q", registrado, e)
		}
	}
}

// --registrar crea la extensión y sus capacidades; la consulta siguiente da verde
// sin escribir nada, con la misma línea que daba apple-widgets.py.
func TestRegistrarYLuegoConsultar(t *testing.T) {
	entornoWidgets(t, "0")
	a := nuevaAPI(t, "eu.sytue.rooms")
	a.paginar = true
	codigo, salida, errores := consultarAPI(t, a, nil, "--registrar", "rooms")
	if codigo != 0 || errores != "" {
		t.Fatalf("--registrar: %d %q %q", codigo, salida, errores)
	}
	quiero := []string{
		"POST /v1/bundleIds",
		"POST /v1/bundleIdCapabilities",
		"POST /v1/bundleIdCapabilities",
	}
	if e := a.escrituras(); !slices.Equal(e, quiero) {
		t.Errorf("escrituras %q; quiero %q", e, quiero)
	}
	extension := a.extensiones["eu.sytue.rooms.widgets"]
	if s := pyjson.Debe(extension, false); s != `{"type": "bundleIds", "id": "widget-eu.sytue.rooms.widgets", "attributes": `+
		`{"identifier": "eu.sytue.rooms.widgets", "name": "Sytue Rooms Widgets", "platform": "UNIVERSAL", "seedId": "TEAM"}}` {
		t.Errorf("extensión registrada: %s", s)
	}
	a.peticiones = nil
	codigo, salida, errores = consultarAPI(t, a, nil, "rooms")
	if codigo != 0 || errores != "" {
		t.Fatalf("consulta: %d %q %q", codigo, salida, errores)
	}
	const linea = `{"app": "rooms", "widget": "eu.sytue.rooms.widgets", "platform": "UNIVERSAL", "registered": true, ` +
		`"capabilities": ["APP_GROUPS", "DATA_PROTECTION"], "requiredCapabilities": ["APP_GROUPS", "DATA_PROTECTION"], ` +
		`"group": "group.eu.sytue.suite", "host": "eu.sytue.rooms", "hostCapabilities": [], "hostRequiredCapabilities": [], ` +
		`"registrationReady": true, "dataProtectionDiagnostic": {"present": true, "observedCapabilityTypes": ` +
		`["APP_GROUPS", "DATA_PROTECTION"], "attributeKeys": ["capabilityType", "settings"], "settingsType": "list", ` +
		`"settings": [{"key": "DATA_PROTECTION_PERMISSION_LEVEL", "keys": ["key", "options"], "optionsType": "list", ` +
		`"options": [{"key": "COMPLETE_PROTECTION", "keys": ["key", "enabled"], "enabled": true, "enabledType": "bool"}]}]}, ` +
		`"groupAssociationVerified": false, "profileRequired": true}` + "\n"
	if salida != linea {
		t.Errorf("consulta\n%s\nquiero\n%s", salida, linea)
	}
	if e := a.escrituras(); len(e) != 0 {
		t.Errorf("la consulta escribe: %q", e)
	}
	// Las lecturas: el host en dos páginas, la extensión y sus capacidades.
	quieroLecturas := []string{
		"GET /v1/bundleIds?filter%5Bidentifier%5D=eu.sytue.rooms",
		"GET /v1/bundleIds?filter%5Bidentifier%5D=eu.sytue.rooms&cursor=2",
		"GET /v1/bundleIds?filter%5Bidentifier%5D=eu.sytue.rooms.widgets",
		"GET /v1/bundleIds/widget-eu.sytue.rooms.widgets/bundleIdCapabilities?fields%5BbundleIdCapabilities%5D=capabilityType%2Csettings",
	}
	if !slices.Equal(a.peticiones, quieroLecturas) {
		t.Errorf("lecturas\n%q\nquiero\n%q", a.peticiones, quieroLecturas)
	}
}

func TestPushMainPasaElInterruptorDelDespertar(t *testing.T) {
	for _, despertar := range []string{"0", "1"} {
		entornoWidgets(t, despertar)
		a := nuevaAPI(t, "eu.sytue.rooms")
		codigo, salida, errores := consultarAPI(t, a, nil, "--registrar", "rooms")
		l := lineas(t, salida)
		if codigo != 0 || errores != "" || len(l) != 1 {
			t.Fatalf("despertar=%s: %d %q %q", despertar, codigo, salida, errores)
		}
		hostCaps, escrito := `[]`, false
		if despertar == "1" {
			hostCaps, escrito = `["PUSH_NOTIFICATIONS"]`, true
		}
		if v := valor(l[0], "hostCapabilities"); v != hostCaps {
			t.Errorf("despertar=%s: hostCapabilities %s", despertar, v)
		}
		if (len(a.capacidades["host-eu.sytue.rooms"]) > 0) != escrito {
			t.Errorf("despertar=%s: Push en el host %s", despertar, pyjson.Debe(a.capacidades["host-eu.sytue.rooms"], false))
		}
		for _, c := range a.capacidades["widget-eu.sytue.rooms.widgets"] {
			if strings.Contains(pyjson.Debe(c, false), "PUSH_NOTIFICATIONS") {
				t.Errorf("despertar=%s: Push en la extensión", despertar)
			}
		}
	}
}

// Un RuntimeError o KeyError de una app (HTTP, un host que falta) no para las
// demás; al final, «sin terminar» y salida 1.
func TestUnaAppQueFallaNoParaLasDemas(t *testing.T) {
	entornoWidgets(t, "0")
	a := nuevaAPI(t, "eu.sytue.rooms")
	a.fallos["eu.sytue.mail"] = 404
	codigo, salida, errores := consultarAPI(t, a, nil, "--registrar", "mail", "notes", "rooms")
	quiero := "::error::HTTP 404 GET /v1/bundleIds: NOT_FOUND: no existe\n" +
		"::error::notes: falta el App ID del host; no se crea automáticamente\n" +
		"::error::Apple Widgets: sin terminar: mail notes\n"
	if l := lineas(t, salida); codigo != 1 || errores != quiero || len(l) != 1 || valor(l[0], "app") != `"rooms"` {
		t.Errorf("%d\n%s\n%s\nquiero\n%s", codigo, salida, errores, quiero)
	}
}

// Una respuesta que no es JSON corta todo (el ValueError de Python).
func TestUnaRespuestaIlegibleCortaTodo(t *testing.T) {
	entornoWidgets(t, "0")
	a := nuevaAPI(t, "eu.sytue.rooms", "eu.sytue.mail")
	a.roto = "eu.sytue.mail"
	codigo, salida, errores := consultarAPI(t, a, nil, "mail", "rooms")
	if codigo != 1 || salida != "" || errores != "::error::Apple Widgets: GET /v1/bundleIds: respuesta JSON ilegible\n" {
		t.Errorf("%d %q %q", codigo, salida, errores)
	}
}

func TestCredenciales(t *testing.T) {
	entornoWidgets(t, "0")
	completo := func() map[string]string {
		return map[string]string{appstore.VarEmisor: "e", appstore.VarClave: "k", appstore.VarPEM: claveEC(t, elliptic.P256())}
	}
	for _, v := range []string{appstore.VarEmisor, appstore.VarClave, appstore.VarPEM} {
		a := nuevaAPI(t, "eu.sytue.rooms")
		entorno := completo()
		delete(entorno, v)
		codigo, salida, errores := consultarAPI(t, a, entorno, "rooms")
		if codigo != 1 || salida != "" || errores != "::error::Apple Widgets: '"+v+"'\n" || len(a.peticiones) != 0 {
			t.Errorf("sin %s: %d %q %q %q", v, codigo, salida, errores, a.peticiones)
		}
	}
	for clave, mensaje := range map[string]string{
		"nope":           "formato de clave no reconocido",
		"":               "formato de clave no reconocido",
		"@env:NOEXISTE":  "referencia @env sin una variable válida",
		"@env:NO EXISTE": "referencia @env sin una variable válida",
	} {
		a := nuevaAPI(t, "eu.sytue.rooms")
		entorno := completo()
		entorno[appstore.VarPEM] = clave
		codigo, salida, errores := consultarAPI(t, a, entorno, "rooms")
		if codigo != 1 || salida != "" || errores != "::error::Apple Widgets: "+mensaje+"\n" || len(a.peticiones) != 0 {
			t.Errorf("clave %q: %d %q %q", clave, codigo, salida, errores)
		}
	}
	// Una clave EC que no es P-256 corta en la primera petición, sin el detalle.
	a := nuevaAPI(t, "eu.sytue.rooms", "eu.sytue.mail")
	entorno := completo()
	entorno[appstore.VarPEM] = claveEC(t, elliptic.P384())
	codigo, salida, errores := consultarAPI(t, a, entorno, "mail", "rooms")
	if codigo != 1 || salida != "" || errores != "::error::APP_STORE_CONNECT_PRIVATE_KEY no contiene una clave privada "+
		"EC P-256 legible: revisa el .p8 completo del secreto de GitHub Actions APP_STORE_CONNECT_PRIVATE_KEY\n" {
		t.Errorf("P-384: %d %q %q", codigo, salida, errores)
	}
}
