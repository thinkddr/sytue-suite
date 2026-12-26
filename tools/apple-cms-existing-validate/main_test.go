// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
	"git.sytue.eu/sytue/one/tools/internal/capacidades"
	"git.sytue.eu/sytue/one/tools/internal/catalogo"
	"git.sytue.eu/sytue/one/tools/internal/perfiles"
	"git.sytue.eu/sytue/one/tools/internal/plist"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// Traducción de apps/fyne/scripts/apple-cms-existing-validate-test.py, más lo
// que hizo apple-cms-existing-validate.py con preparar y requisitos sustituidos
// (testdata/python.json): la salida, los errores y el código de cada caso, y qué
// peticiones dejaba pasar su cliente de solo lectura.

// apps del catálogo de las pruebas: hub y catorce más, todas con widget y solo
// drive con File Provider (31 destinos).
var appsPrueba = []string{
	"bases", "calcus", "calendar", "cast", "certipdf", "contacts", "docs", "drive", "erp",
	"hub", "mail", "notes", "photos", "rooms", "sheets",
}

// raizPrueba es un checkout con solo el catálogo y el App Group de la suite.
func raizPrueba(t *testing.T, sin string) string {
	t.Helper()
	raiz := t.TempDir()
	escribir := func(ruta, texto string) {
		if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, clave := range appsPrueba {
		if clave == sin {
			continue
		}
		id := "eu.sytue." + clave
		if clave == "hub" {
			id = "eu.sytue.one"
		}
		toml := "[Details]\nIcon = \"icono.png\"\nName = \"" + clave + "\"\nID = \"" + id + "\"\n\n[Migrations]\nesquema = \"sytue-" +
			clave + "\"\nwidget_acciones = \"open\"\n"
		if clave == "drive" {
			toml += "archivos = \"si\"\n"
		}
		escribir(filepath.Join(raiz, "apps", "fyne", "cmd", clave, "FyneApp.toml"), toml)
	}
	escribir(filepath.Join(raiz, "apps", "nucleo", "ajustes", "grupo_apple.go"),
		"package ajustes\n\nconst GrupoContenedorSuite = \"group.eu.sytue.suite\"\n")
	return raiz
}

// derechosFalsos contesta a empaquetar.sh con unos derechos de host mínimos.
func derechosFalsos(t *testing.T) func(argv, entorno []string) (string, error) {
	datos, err := plist.Escribir(map[string]any{
		"com.apple.security.application-groups": []any{"group.eu.sytue.suite"},
		"keychain-access-groups":                []any{"VHC5QW7BZ3.eu.sytue.x", "VHC5QW7BZ3.eu.sytue.suite"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return func(argv, _ []string) (string, error) {
		if len(argv) < 3 || argv[0] != "bash" || filepath.Base(argv[1]) != "empaquetar.sh" {
			t.Errorf("orden no esperada: %q", argv)
		}
		return string(datos), nil
	}
}

func entornoDe(m map[string]string) appstore.Entorno {
	return func(v string) (string, bool) {
		s, ok := m[v]
		return s, ok
	}
}

var credenciales = map[string]string{
	appstore.VarEmisor: "emisor", appstore.VarClave: "CLAVE", appstore.VarPEM: "clave",
}

func con(m map[string]string, clave, valor string) map[string]string {
	n := map[string]string{}
	for k, v := range m {
		if k != clave || valor != "-" {
			n[k] = v
		}
	}
	if valor != "-" {
		n[clave] = valor
	}
	return n
}

// apiPanico es un cliente que falla la prueba si se le pide algo.
type apiPanico struct{ t *testing.T }

func (a apiPanico) PedirOrdenado(metodo, ruta string, _ any) (pyjson.Objeto, error) {
	a.t.Errorf("petición no esperada: %s %s", metodo, ruta)
	return nil, errors.New("no esperada")
}

type llamada struct {
	id, plataforma, certificado string
	salida                      *string
	solo                        bool
}

func TestAppleCMSExistentesComoElGuionDePython(t *testing.T) {
	datos, err := os.ReadFile(filepath.Join("testdata", "python.json"))
	if err != nil {
		t.Fatal(err)
	}
	var g struct {
		Casos map[string]struct {
			Salida, Errores string
			Codigo          int
			Preparados      int
		} `json:"casos"`
	}
	if err := json.Unmarshal(datos, &g); err != nil {
		t.Fatal(err)
	}
	listo := func(string, string, int) pyjson.Objeto { return pyjson.O("profile_ready", true, "created", false) }
	casos := map[string]struct {
		entorno  map[string]string
		sin      string
		preparar func(id, plataforma string, n int) pyjson.Objeto
		repetido bool
	}{
		"todos": {preparar: listo},
		"uno-creado": {preparar: func(id, pl string, _ int) pyjson.Objeto {
			return pyjson.O("profile_ready", true, "created", id == "eu.sytue.rooms.widgets" && pl == "macappstore")
		}},
		"uno-sin-perfil": {preparar: func(id, pl string, _ int) pyjson.Objeto {
			return pyjson.O("profile_ready", id != "eu.sytue.drive.archivos" || pl != "developerid", "created", false)
		}},
		"listo-no-booleano": {preparar: func(id, _ string, _ int) pyjson.Objeto {
			if id == "eu.sytue.one" {
				return pyjson.O("profile_ready", 1, "created", false)
			}
			return pyjson.O("profile_ready", true, "created", false)
		}},
		"creado-ausente": {preparar: func(id, _ string, _ int) pyjson.Objeto {
			if id == "eu.sytue.mail" {
				return pyjson.O("profile_ready", true)
			}
			return pyjson.O("profile_ready", true, "created", false)
		}},
		"error-a-mitad": {preparar: func(_, _ string, n int) pyjson.Objeto {
			if n == 40 {
				capacidades.Lanzar(capacidades.ErrRuntime, "GET /v1/profiles: HTTP 500")
			}
			return pyjson.O("profile_ready", true, "created", false)
		}},
		"otro-origen":  {entorno: con(credenciales, "APPSTORE_API", "https://otra.invalid"), preparar: listo},
		"origen-vacio": {entorno: con(credenciales, "APPSTORE_API", ""), preparar: listo},
		"origen-igual": {entorno: con(credenciales, "APPSTORE_API", origen), preparar: listo},
		"sin-emisor":   {entorno: con(credenciales, appstore.VarEmisor, "-"), preparar: listo},
		"clave-vacia":  {entorno: con(credenciales, appstore.VarPEM, ""), preparar: listo},
		"catorce-apps": {sin: "rooms", preparar: listo},
		"id-repetido":  {repetido: true, preparar: listo},
	}
	if len(g.Casos) != len(casos) {
		t.Fatalf("la grabación tiene %d casos; la prueba, %d", len(g.Casos), len(casos))
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			quiere := g.Casos[nombre]
			entorno := c.entorno
			if entorno == nil {
				entorno = credenciales
			}
			var salida, errores bytes.Buffer
			var llamadas []llamada
			raiz := raizPrueba(t, c.sin)
			p := &programa{
				salida: &salida, errores: &errores, entorno: entornoDe(entorno),
				cargar: func() (*perfiles.Programa, error) {
					return &perfiles.Programa{Raiz: raiz, Entorno: entornoDe(nil), Ejecutar: derechosFalsos(t), Ahora: time.Now}, nil
				},
				// El guion de la grabación sustituía el cliente: aquí, uno que no se usa.
				conectar: func(appstore.Entorno) (appstore.Ordenado, error) { return apiPanico{t}, nil },
				requisitos: func(p *perfiles.Programa, app *catalogo.App, plataforma string, d perfiles.Destino) perfiles.Requisito {
					r := p.Requisitos(app, plataforma, d)
					if c.repetido && r.ID() == "eu.sytue.mail.widgets" && plataforma == "macappstore" {
						return p.Requisitos(app, plataforma, perfiles.Destinos(app)[0]) // el host otra vez
					}
					return r
				},
				preparar: func(_ *perfiles.Programa, _ perfiles.API, r perfiles.Requisito, plataforma, certificado string,
					salida *string, solo bool,
				) pyjson.Objeto {
					llamadas = append(llamadas, llamada{r.ID(), plataforma, certificado, salida, solo})
					return c.preparar(r.ID(), plataforma, len(llamadas))
				},
			}
			if codigo := p.principal(); codigo != quiere.Codigo {
				t.Errorf("código %d; Python %d", codigo, quiere.Codigo)
			}
			if salida.String() != quiere.Salida {
				t.Errorf("salida:\n%s\nPython:\n%s", salida.String(), quiere.Salida)
			}
			if errores.String() != quiere.Errores {
				t.Errorf("errores %q; Python %q", errores.String(), quiere.Errores)
			}
			if len(llamadas) != quiere.Preparados {
				t.Errorf("%d consultas de perfiles; Python %d", len(llamadas), quiere.Preparados)
			}
			// Cada línea es la consulta del mismo destino, y todas de solo lectura.
			for i, linea := range strings.SplitAfter(salida.String(), "\n") {
				if i >= len(llamadas) || !strings.HasPrefix(linea, `{"app_id": `) {
					break
				}
				l := llamadas[i]
				if !strings.HasPrefix(linea, `{"app_id": "`+l.id+`", "platform": "`+l.plataforma+`"`) {
					t.Errorf("la línea %d (%s) no es la consulta de %s en %s", i, linea, l.id, l.plataforma)
				}
			}
			for _, l := range llamadas {
				if l.certificado != "" || l.salida != nil || !l.solo {
					t.Errorf("consulta que no es de solo lectura: %+v", l)
				}
			}
		})
	}
}

// Qué peticiones deja pasar el cliente de solo lectura, como la clase SoloLectura
// de Python sobre urlsplit. Desviación: urlsplit quitaba tabuladores y saltos de
// línea antes de mirar (y la petición fallaba después); aquí no pasan.
func TestAppleCMSExistentesSoloPasanLosGETDePerfilesAlOrigenFijado(t *testing.T) {
	datos, err := os.ReadFile(filepath.Join("testdata", "python.json"))
	if err != nil {
		t.Fatal(err)
	}
	var g struct {
		Rutas [][4]any `json:"rutas"`
	}
	if err := json.Unmarshal(datos, &g); err != nil {
		t.Fatal(err)
	}
	if len(g.Rutas) < 40 {
		t.Fatalf("la grabación tiene %d rutas", len(g.Rutas))
	}
	desviaciones := map[string]bool{"/v1/bundleIds\n": false, "/v1/bundle\tIds": false}
	for _, c := range g.Rutas {
		metodo, ruta, quiere := c[0].(string), c[1].(string), c[3].(bool)
		var cuerpo any
		switch c[2].(type) {
		case map[string]any:
			cuerpo = pyjson.Objeto{}
		case []any:
			cuerpo = []any{}
		}
		if d, hay := desviaciones[ruta]; hay {
			quiere = d
		}
		if permitida(metodo, ruta, cuerpo) != quiere {
			t.Errorf("%s %q (cuerpo %v): permitida %v; Python %v", metodo, ruta, c[2], !quiere, quiere)
		}
	}
}

// apiContada es la API detrás de la guarda: cuenta lo que le llega.
type apiContada struct{ llegadas []string }

func (a *apiContada) PedirOrdenado(metodo, ruta string, cuerpo any) (pyjson.Objeto, error) {
	a.llegadas = append(a.llegadas, metodo+" "+ruta)
	if cuerpo != nil {
		return nil, errors.New("cuerpo en una consulta")
	}
	return pyjson.O("data", []any{}), nil
}

func TestAppleCMSExistentesNoEnviaEscriturasNiCredencialesAOtroOrigen(t *testing.T) {
	api := &apiContada{}
	guarda := soloLectura{api}
	for _, c := range []struct {
		metodo, ruta string
		cuerpo       any
	}{
		{"POST", "/v1/profiles", pyjson.Objeto{}},
		{"DELETE", "/v1/profiles/abc", nil},
		{"GET", "https://attacker.invalid/v1/bundleIds", nil},
		{"GET", "//attacker.invalid/v1/bundleIds", nil},
		{"GET", "/v1/certificates", nil},
		{"GET", "/v1/bundleIds", pyjson.Objeto{}},
	} {
		_, err := guarda.PedirOrdenado(c.metodo, c.ruta, c.cuerpo)
		if !capacidades.EsExcepcion(err, capacidades.ErrValor) {
			t.Errorf("%s %s: %v", c.metodo, c.ruta, err)
		}
	}
	if len(api.llegadas) != 0 {
		t.Errorf("peticiones rechazadas llegaron a la API: %q", api.llegadas)
	}
	r, err := guarda.PedirOrdenado("GET", "/v1/bundleIds?limit=200", nil)
	if err != nil || pyjson.Debe(r, false) != `{"data": []}` || !slices.Equal(api.llegadas, []string{"GET /v1/bundleIds?limit=200"}) {
		t.Errorf("el GET permitido: %v %v %q", r, err, api.llegadas)
	}
}

func clavePrueba(t *testing.T) string {
	t.Helper()
	clave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(clave)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

// El transporte no sigue una redirección: la credencial no llega a otro origen,
// la 3xx es un error y no se reintenta.
func TestAppleCMSExistentesElTransporteNoSigueRedireccionesConLaCredencial(t *testing.T) {
	var ajenas, propias atomic.Int32
	ajeno := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		ajenas.Add(1)
		_, _ = io.WriteString(w, `{"data": []}`)
	}))
	defer ajeno.Close()
	propio := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		propias.Add(1)
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			t.Error("la petición al origen va sin credencial")
		}
		http.Redirect(w, r, ajeno.URL+"/v1/bundleIds", http.StatusFound)
	}))
	defer propio.Close()
	o, err := conectar(entornoDe(con(credenciales, appstore.VarPEM, clavePrueba(t))))
	if err != nil {
		t.Fatal(err)
	}
	cliente := o.(*appstore.Cliente)
	if cliente.Base != origen {
		t.Errorf("origen %q", cliente.Base)
	}
	cliente.Base = propio.URL
	cliente.Esperar = func(time.Duration) { t.Error("reintenta una redirección") }
	_, err = cliente.PedirOrdenado("GET", "/v1/bundleIds", nil)
	var http3xx *appstore.ErrorHTTP
	if !errors.As(err, &http3xx) || http3xx.Codigo != http.StatusFound {
		t.Errorf("una redirección no es un error: %v", err)
	}
	if ajenas.Load() != 0 || propias.Load() != 1 {
		t.Errorf("peticiones: %d al otro origen, %d al propio", ajenas.Load(), propias.Load())
	}
}

// apiFalsa es App Store Connect con un App ID por destino (ids alfanuméricos,
// como los de Apple), App Groups y protección completa, y un perfil existente
// de cada tipo para cada uno.
type apiFalsa struct {
	t          *testing.T
	contenido  func(bundle, tipo string) string
	peticiones []string
}

func (a *apiFalsa) PedirOrdenado(metodo, ruta string, cuerpo any) (pyjson.Objeto, error) {
	a.peticiones = append(a.peticiones, metodo+" "+ruta)
	if metodo != "GET" || cuerpo != nil {
		a.t.Errorf("escritura: %s %s", metodo, ruta)
	}
	u, err := url.Parse(ruta)
	if err != nil {
		return nil, err
	}
	partes := strings.Split(strings.TrimPrefix(u.Path, "/v1/"), "/")
	switch {
	case len(partes) == 1 && partes[0] == "bundleIds":
		id := u.Query().Get("filter[identifier]")
		return pyjson.O("data", []any{pyjson.O("type", "bundleIds", "id", strings.ReplaceAll(id, ".", "-"),
			"attributes", pyjson.O("identifier", id, "platform", "UNIVERSAL"))}), nil
	case len(partes) == 3 && partes[2] == "bundleIdCapabilities":
		return pyjson.O("data", []any{
			pyjson.O("attributes", pyjson.O("capabilityType", "APP_GROUPS")),
			pyjson.O("attributes", pyjson.O("capabilityType", "DATA_PROTECTION", "settings", capacidades.Proteccion())),
		}), nil
	case len(partes) == 3 && partes[2] == "profiles":
		var lista []any
		for _, tipo := range []string{"IOS_APP_STORE", "MAC_APP_STORE", "MAC_APP_DIRECT"} {
			lista = append(lista, pyjson.O("type", "profiles", "id", partes[1]+"-"+tipo[:3], "attributes", pyjson.O(
				"profileType", tipo, "profileState", "ACTIVE", "createdDate", "2026-10-20T10:00:00Z",
				"expirationDate", "2050-01-01T00:00:00Z",
				"profileContent", base64.StdEncoding.EncodeToString([]byte(a.contenido(partes[1], tipo))))))
		}
		return pyjson.O("data", lista), nil
	}
	a.t.Errorf("ruta no esperada: %s", ruta)
	return nil, errors.New("ruta no esperada")
}

// Con los requisitos y la consulta reales (y la guarda de solo lectura): los 93
// perfiles existentes valen; uno cuyo CMS no autoriza los derechos, no.
func TestAppleCMSExistentesValidaLosNoventaYTresPerfilesExistentes(t *testing.T) {
	for _, malo := range []string{"", "eu-sytue-drive-archivos/MAC_APP_DIRECT"} {
		t.Run("malo="+malo, func(t *testing.T) {
			api := &apiFalsa{t: t, contenido: func(bundle, tipo string) string {
				if bundle+"/"+tipo == malo {
					return "no autoriza"
				}
				return "perfil publico"
			}}
			var salida, errores bytes.Buffer
			raiz := raizPrueba(t, "")
			validados := 0
			p := &programa{
				salida: &salida, errores: &errores, entorno: entornoDe(credenciales),
				cargar: func() (*perfiles.Programa, error) {
					return &perfiles.Programa{
						Raiz: raiz, Entorno: entornoDe(nil), Ejecutar: derechosFalsos(t), Ahora: time.Now,
						Verificar: func(argumentos []string, errores io.Writer) int {
							validados++
							if datos, _ := os.ReadFile(argumentos[1]); string(datos) != "perfil publico" {
								_, _ = io.WriteString(errores, "::error::el perfil no autoriza el AppGroup\n")
								return 1
							}
							return 0
						},
					}, nil
				},
				conectar:   func(appstore.Entorno) (appstore.Ordenado, error) { return api, nil },
				requisitos: (*perfiles.Programa).Requisitos, preparar: (*perfiles.Programa).Preparar,
			}
			codigo := p.principal()
			lineas := strings.Split(strings.TrimSuffix(salida.String(), "\n"), "\n")
			if len(lineas) != 94 || errores.Len() != 0 || validados != 93 {
				t.Fatalf("%d líneas, %d validados, errores %q", len(lineas), validados, errores.String())
			}
			resumen := `{"kind": "existing_cms_validation", "expected": 93, "validated": 93, "complete": true, ` +
				`"writesPerformed": 0, "keychainAccessed": false, "signingIdentityChecked": false, "signingReady": false}`
			if malo == "" {
				if codigo != 0 || lineas[93] != resumen {
					t.Errorf("código %d, resumen %s", codigo, lineas[93])
				}
				return
			}
			resumen = strings.Replace(strings.Replace(resumen, `"validated": 93`, `"validated": 92`, 1), `"complete": true`, `"complete": false`, 1)
			if codigo != 1 || lineas[93] != resumen ||
				!slices.Contains(lineas, `{"app_id": "eu.sytue.drive.archivos", "platform": "developerid", "CMSValidated": false}`) {
				t.Errorf("código %d, resumen %s", codigo, lineas[93])
			}
		})
	}
}
