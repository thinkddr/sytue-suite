// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package perfiles

import (
	"encoding/json"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/capacidades"
	"git.sytue.eu/sytue/one/tools/internal/perfilcms"
	"git.sytue.eu/sytue/one/tools/internal/plist"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// Traducción de las pruebas de apple-perfiles.py (antes en
// tools/pruebasfyne/apple_perfiles_test.go). Contrato de provisión: sondeo de
// solo lectura y perfiles de la identidad real. La API (apiFalsa), el llavero
// (ejecutar) y el CMS (verificar) son dobles en proceso, como en el original.

const (
	grupoSuite   = "group.eu.sytue.suite"
	llaveroSuite = "VHC5QW7BZ3.eu.sytue.suite"
	caduca       = "2050-01-01T00:00:00Z"
)

// requisitoRooms es el host de rooms en iOS.
func requisitoRooms() Requisito {
	return Requisito{
		app: "rooms", id: "eu.sytue.rooms", grupo: grupoSuite, llavero: llaveroSuite, proteccion: "",
		derechos: map[string]any{
			"com.apple.security.application-groups": []any{grupoSuite},
			"keychain-access-groups":                []any{"VHC5QW7BZ3.eu.sytue.rooms", llaveroSuite},
		},
	}
}

// perfilFalso es un perfil de Apple emitido para certificado. El CMS de uno no
// autorizado lo rechaza verificarFalso.
func perfilFalso(t *testing.T, id, certificado string, autorizado bool) pyjson.Objeto {
	contenido := "perfil publico"
	if !autorizado {
		contenido = "no autorizado " + id
	}
	return j(t, `{"type": "profiles", "id": "`+id+`", "certificate": "`+certificado+`", "attributes": {
		"profileType": "IOS_APP_STORE", "profileState": "ACTIVE", "createdDate": "2026-10-20T10:00:00Z",
		"expirationDate": "`+caduca+`", "profileContent": "`+b64(contenido)+`"}}`).(pyjson.Objeto)
}

// apiFalsa es la clase API de las pruebas de Python: App Store Connect con un
// App ID, sus capacidades, sus perfiles y los certificados de la cuenta.
type apiFalsa struct {
	t             *testing.T
	identificador string
	plataforma    string
	capacidades   []any
	perfiles      []pyjson.Objeto
	certs         []any
	gets          []string
	escritos      []pyjson.Objeto // [tipo, attrs, rels]
	// crear sustituye a la creación de un perfil (el mock.patch de escribir).
	crear func(rels pyjson.Objeto) pyjson.Objeto
}

func nuevaAPI(t *testing.T) *apiFalsa {
	return &apiFalsa{t: t, identificador: "eu.sytue.rooms", plataforma: "UNIVERSAL", capacidades: []any{j(t, `{"attributes": {"capabilityType": "APP_GROUPS"}}`)}}
}

func (a *apiFalsa) Lista(ruta string) ([]any, error) {
	a.gets = append(a.gets, ruta)
	u, _ := url.Parse(ruta)
	switch {
	case strings.HasPrefix(ruta, "/v1/bundleIds?"):
		return []any{j(a.t, `{"id": "bundle", "attributes": {"identifier": "`+a.identificador+`", "platform": "`+a.plataforma+`"}}`)}, nil
	case strings.HasSuffix(u.Path, "/bundleIdCapabilities"):
		return a.capacidades, nil
	case strings.HasPrefix(ruta, "/v1/certificates?"):
		return a.certs, nil
	case ruta == "/v1/bundleIds/bundle/profiles?limit=200":
		lista := make([]any, len(a.perfiles))
		for i, p := range a.perfiles {
			lista[i] = p
		}
		return lista, nil
	case strings.HasPrefix(ruta, "/v1/profiles/") && strings.HasSuffix(ruta, "/certificates?limit=200"):
		id := strings.Split(ruta, "/")[3]
		for _, p := range a.perfiles {
			if v, _ := p.Valor("id"); v == id {
				c, _ := p.Valor("certificate")
				return []any{pyjson.O("id", c)}, nil
			}
		}
	}
	a.t.Fatalf("lectura no esperada: %s", ruta)
	return nil, nil
}

func (a *apiFalsa) Escribir(tipo string, attrs, rels pyjson.Objeto, _ string) (pyjson.Objeto, error) {
	a.escritos = append(a.escritos, pyjson.O("tipo", tipo, "attrs", attrs, "rels", rels))
	if tipo != "profiles" {
		a.t.Fatal("no se pueden crear certificados, grupos ni App IDs")
	}
	if a.crear != nil {
		return a.crear(rels), nil
	}
	return a.crearPerfil(rels, true), nil
}

// crearPerfil es la creación de la API falsa: un perfil nuevo para el
// certificado pedido.
func (a *apiFalsa) crearPerfil(rels pyjson.Objeto, autorizado bool) pyjson.Objeto {
	certs, _ := rels.Valor("certificates")
	cert, _ := certs.([]any)[0].(pyjson.Objeto).Valor("id")
	nuevo := perfilFalso(a.t, "creado", cert.(string), autorizado)
	a.perfiles = append(a.perfiles, nuevo)
	return pyjson.O("data", nuevo)
}

func (a *apiFalsa) Pedir(metodo, ruta string, _ any) (pyjson.Objeto, error) {
	a.gets = append(a.gets, metodo+" "+ruta)
	for _, p := range a.perfiles {
		if v, _ := p.Valor("id"); "/v1/profiles/"+v.(string) == ruta {
			return pyjson.O("data", p), nil
		}
	}
	a.t.Fatalf("petición no esperada: %s %s", metodo, ruta)
	return nil, nil
}

// conValidador es un programa cuyo validador de perfiles (apple-perfil
// verificar) acepta el CMS «perfil publico» y rechaza los demás con el motivo
// del original; validados apunta lo que validó, en orden.
func conValidador(t *testing.T) (*Programa, *[]string) {
	p := programaDePrueba(t.TempDir(), sinOrdenes(t))
	var validados []string
	p.Verificar = func(argumentos []string, errores io.Writer) int {
		datos, err := os.ReadFile(argumentos[1])
		if err != nil {
			t.Fatal(err)
		}
		validados = append(validados, string(datos))
		if string(datos) == "perfil publico" {
			return 0
		}
		_, _ = io.WriteString(errores, "::error::el perfil no autoriza el AppGroup\n")
		return 1
	}
	return p, &validados
}

func ficheros(t *testing.T, dir string) []string {
	t.Helper()
	entradas, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var nombres []string
	for _, e := range entradas {
		nombres = append(nombres, e.Name())
	}
	return nombres
}

func valor(r pyjson.Objeto, clave string) any {
	v, _ := r.Valor(clave)
	return v
}

func preparar(t *testing.T, p *Programa, api API, r Requisito, certificado string, salida *string, solo bool) (pyjson.Objeto, error) {
	t.Helper()
	return atrapar(func() pyjson.Objeto { return p.Preparar(api, r, "ios", certificado, salida, solo) })
}

// TestApplePerfilesPrepararComoElGuionDePython: preparar() con la API falsa y el
// validador falso de las pruebas de Python da el mismo JSON, las mismas
// lecturas y escrituras y los mismos ficheros (testdata/enproceso.json).
func TestApplePerfilesPrepararComoElGuionDePython(t *testing.T) {
	datos, err := os.ReadFile(filepath.Join("testdata", "enproceso.json"))
	if err != nil {
		t.Fatal(err)
	}
	var g struct {
		Preparar map[string]struct {
			Linea    string   `json:"linea"`
			Gets     []string `json:"gets"`
			Escritos string   `json:"escritos"`
			Ficheros []string `json:"ficheros"`
		} `json:"preparar"`
	}
	if err := json.Unmarshal(datos, &g); err != nil {
		t.Fatal(err)
	}
	casos := map[string]struct {
		perfiles    func(*apiFalsa) []pyjson.Objeto
		certificado string
		salida      bool
		solo        bool
		crear       func(*apiFalsa, pyjson.Objeto) pyjson.Objeto
	}{
		"sondeo-reutiliza": {perfiles: func(a *apiFalsa) []pyjson.Objeto {
			return []pyjson.Objeto{perfilFalso(t, "perfil", "cert-importado", true)}
		}},
		"guarda-existente": {
			perfiles: func(a *apiFalsa) []pyjson.Objeto {
				return []pyjson.Objeto{perfilFalso(t, "perfil", "cert-importado", true)}
			},
			certificado: "cert-importado", salida: true,
		},
		"solo-existentes-guarda": {perfiles: func(a *apiFalsa) []pyjson.Objeto {
			viejo := perfilFalso(t, "viejo", "cert-importado", true)
			attrs := valor(viejo, "attributes").(pyjson.Objeto)
			attrs[slices.IndexFunc(attrs, func(p pyjson.Par) bool { return p.Clave == "createdDate" })].Valor = "2026-01-01T00:00:00Z"
			return []pyjson.Objeto{viejo, perfilFalso(t, "ajeno", "otra", true), perfilFalso(t, "perfil", "cert-importado", true)}
		}, certificado: "cert-importado", salida: true, solo: true},
		"crea-y-guarda": {
			perfiles:    func(a *apiFalsa) []pyjson.Objeto { return []pyjson.Objeto{perfilFalso(t, "ajeno", "otra", true)} },
			certificado: "cert-importado", salida: true,
		},
		"crea-sin-contenido": {certificado: "cert-importado", salida: true, crear: func(a *apiFalsa, rels pyjson.Objeto) pyjson.Objeto {
			a.crearPerfil(rels, true)
			return j(t, `{"data": {"id": "creado", "attributes": {}}}`).(pyjson.Objeto)
		}},
		"crea-no-autorizado": {certificado: "cert-no", salida: true, crear: func(a *apiFalsa, rels pyjson.Objeto) pyjson.Objeto {
			return a.crearPerfil(rels, false)
		}},
	}
	if len(g.Preparar) != len(casos) {
		t.Fatalf("la grabación tiene %d casos; la prueba, %d", len(g.Preparar), len(casos))
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			quiere := g.Preparar[nombre]
			api := nuevaAPI(t)
			api.plataforma = "IOS" // la de la API falsa de la grabación
			if c.perfiles != nil {
				api.perfiles = c.perfiles(api)
			}
			if c.crear != nil {
				api.crear = func(rels pyjson.Objeto) pyjson.Objeto { return c.crear(api, rels) }
			}
			p, _ := conValidador(t)
			dir := t.TempDir()
			var salida *string
			if c.salida {
				s := filepath.Join(dir, "perfiles")
				salida = &s
			}
			r, err := preparar(t, p, api, requisitoRooms(), c.certificado, salida, c.solo)
			if err != nil {
				t.Fatal(err)
			}
			if linea := strings.ReplaceAll(jtexto(t, r), dir, "{DIR}"); linea != quiere.Linea {
				t.Errorf("resultado:\n%s\nPython:\n%s", linea, quiere.Linea)
			}
			if !slices.Equal(api.gets, quiere.Gets) {
				t.Errorf("lecturas %q; Python %q", api.gets, quiere.Gets)
			}
			escritos := make([]any, 0, len(api.escritos))
			for _, e := range api.escritos {
				attrs := valor(e, "attrs").(pyjson.Objeto).Con("name", "")
				nombre, _ := valor(valor(e, "attrs").(pyjson.Objeto), "name").(string)
				attrs = attrs.Con("name", nombre[:len(nombre)-14]+"AAAAMMDDhhmmss")
				escritos = append(escritos, []any{valor(e, "tipo"), attrs, valor(e, "rels")})
			}
			if s := jtexto(t, append([]any{}, escritos...)); s != quiere.Escritos {
				t.Errorf("escrituras:\n%s\nPython:\n%s", s, quiere.Escritos)
			}
			if f := ficheros(t, filepath.Join(dir, "perfiles")); !slices.Equal(f, quiere.Ficheros) || (f == nil) != (quiere.Ficheros == nil) {
				t.Errorf("ficheros %q; Python %q", f, quiere.Ficheros)
			}
		})
	}
}

func TestApplePerfilesSoloExistentesNoCreaSiFaltaCertificadoVigenciaTipoODerechos(t *testing.T) {
	cambiar := func(clave, v string) func(t *testing.T) []pyjson.Objeto {
		return func(t *testing.T) []pyjson.Objeto {
			p := perfilFalso(t, "perfil", "cert-importado", true)
			attrs := valor(p, "attributes").(pyjson.Objeto)
			attrs[slices.IndexFunc(attrs, func(x pyjson.Par) bool { return x.Clave == clave })].Valor = v
			return []pyjson.Objeto{p}
		}
	}
	casos := map[string]func(t *testing.T) []pyjson.Objeto{
		"sin perfiles": func(*testing.T) []pyjson.Objeto { return nil },
		"otro certificado": func(t *testing.T) []pyjson.Objeto {
			return []pyjson.Objeto{perfilFalso(t, "perfil", "otra-clave", true)}
		},
		"INVALID":             cambiar("profileState", "INVALID"),
		"caducado":            cambiar("expirationDate", "2020-01-01T00:00:00Z"),
		"IOS_APP_DEVELOPMENT": cambiar("profileType", "IOS_APP_DEVELOPMENT"),
		"no autorizado": func(t *testing.T) []pyjson.Objeto {
			return []pyjson.Objeto{perfilFalso(t, "perfil", "cert-importado", false)}
		},
	}
	for nombre, perfiles := range casos {
		t.Run(nombre, func(t *testing.T) {
			api := nuevaAPI(t)
			api.perfiles = perfiles(t)
			p, _ := conValidador(t)
			dir := t.TempDir()
			r, err := preparar(t, p, api, requisitoRooms(), "cert-importado", &dir, true)
			if err != nil {
				t.Fatal(err)
			}
			if valor(r, "profile_ready") != false || valor(r, "created") != false || valor(r, "reason") != "existing_profile_missing_or_invalid" {
				t.Errorf("resultado %s", jtexto(t, r))
			}
			if len(api.escritos) > 0 || len(ficheros(t, dir)) > 0 {
				t.Errorf("escribió: %v %v", api.escritos, ficheros(t, dir))
			}
		})
	}
}

func TestApplePerfilesSoloExistentesReutilizaYGuardaSoloDespuesDeValidarElPerfil(t *testing.T) {
	api := nuevaAPI(t)
	api.perfiles = []pyjson.Objeto{perfilFalso(t, "perfil", "cert-importado", true)}
	p, validados := conValidador(t)
	dir := t.TempDir()
	r, err := preparar(t, p, api, requisitoRooms(), "cert-importado", &dir, true)
	if err != nil {
		t.Fatal(err)
	}
	if valor(r, "profile_ready") != true || valor(r, "certificate_verified") != true || valor(r, "created") != false {
		t.Errorf("resultado %s", jtexto(t, r))
	}
	ruta, _ := valor(r, "path").(string)
	if contenido, _ := os.ReadFile(ruta); string(contenido) != "perfil publico" {
		t.Errorf("contenido %q", contenido)
	}
	if info, err := os.Stat(ruta); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("modo: %v %v", info, err)
	}
	if len(*validados) != 1 || len(api.escritos) != 0 {
		t.Errorf("validados %q, escritos %v", *validados, api.escritos)
	}
}

// 2026-11-05: el perfil creado antes de asociar el App Group tenía la misma
// huella y el mismo día que su sustituto, y Apple contestó 409 a los 31.
func TestApplePerfilesElSustitutoDeUnPerfilDeHoyNoRepiteSuNombre(t *testing.T) {
	api := nuevaAPI(t)
	p, _ := conValidador(t)
	p.Ahora = func() time.Time { return time.Date(2026, 11, 5, 10, 11, 12, 0, time.FixedZone("CET", 3600)) }
	dir := t.TempDir()
	if _, err := preparar(t, p, api, requisitoRooms(), "cert-importado", &dir, false); err != nil {
		t.Fatal(err)
	}
	// Fecha y hora hasta el segundo (UTC), no solo el día.
	nombre, _ := valor(valor(api.escritos[0], "attrs").(pyjson.Objeto), "name").(string)
	if !regexp.MustCompile(`^Sytue suite eu\.sytue\.rooms IOS_APP_STORE [0-9a-f]{12} 20261105091112$`).MatchString(nombre) {
		t.Errorf("nombre del perfil %q", nombre)
	}
}

func TestApplePerfilesUnPerfilDeOtroCertificadoNoSeReutilizaYLaSiguienteEjecucionNoDuplica(t *testing.T) {
	api := nuevaAPI(t)
	api.perfiles = []pyjson.Objeto{perfilFalso(t, "ajeno", "otra-clave", true)}
	p, _ := conValidador(t)
	dir := t.TempDir()
	primera, err := preparar(t, p, api, requisitoRooms(), "cert-importado", &dir, false)
	if err != nil {
		t.Fatal(err)
	}
	segunda, err := preparar(t, p, api, requisitoRooms(), "cert-importado", &dir, false)
	if err != nil {
		t.Fatal(err)
	}
	if valor(primera, "created") != true || valor(segunda, "created") != false || len(api.escritos) != 1 {
		t.Errorf("primera %s, segunda %s, %d creaciones", jtexto(t, primera), jtexto(t, segunda), len(api.escritos))
	}
	if s := jtexto(t, valor(valor(api.escritos[0], "rels").(pyjson.Objeto), "certificates")); s != `[{"type": "certificates", "id": "cert-importado"}]` {
		t.Errorf("certificado del perfil creado: %s", s)
	}
	if ruta := valor(primera, "path"); ruta != filepath.Join(dir, "eu.sytue.rooms.mobileprovision") {
		t.Errorf("ruta %v", ruta)
	}
	if contenido, _ := os.ReadFile(filepath.Join(dir, "eu.sytue.rooms.mobileprovision")); string(contenido) != "perfil publico" {
		t.Errorf("contenido %q", contenido)
	}
}

func TestApplePerfilesCreatedDateOpcionalNoImpideValidarYReutilizarPerfiles(t *testing.T) {
	for _, fechas := range [][3]any{
		{nil, nil, nil},
		{nil, caduca, caduca},
		{"ausente", caduca, caduca},
		{json.Number("42"), caduca, caduca},
		{pyjson.O("fecha", caduca), nil, nil},
		{false, caduca, caduca},
	} {
		t.Run(jtexto(t, fechas[:]), func(t *testing.T) {
			api := nuevaAPI(t)
			api.perfiles = []pyjson.Objeto{
				perfilFalso(t, "primero", "otro-certificado", true),
				perfilFalso(t, "cms-invalido", "cert-importado", false), perfilFalso(t, "vigente", "cert-importado", true),
			}
			for i, p := range api.perfiles {
				attrs := valor(p, "attributes").(pyjson.Objeto)
				k := slices.IndexFunc(attrs, func(x pyjson.Par) bool { return x.Clave == "createdDate" })
				if fechas[i] == "ausente" {
					attrs = slices.Delete(attrs, k, k+1)
				} else {
					attrs[k].Valor = fechas[i]
				}
				api.perfiles[i] = p.Con("attributes", attrs)
			}
			p, validados := conValidador(t)
			dir := t.TempDir()
			r, err := preparar(t, p, api, requisitoRooms(), "cert-importado", &dir, false)
			if err != nil {
				t.Fatal(err)
			}
			if valor(r, "profile_ready") != true || valor(r, "created") != false || len(api.escritos) > 0 {
				t.Errorf("resultado %s, escritos %v", jtexto(t, r), api.escritos)
			}
			if !slices.Equal(*validados, []string{"no autorizado cms-invalido", "perfil publico"}) {
				t.Errorf("validados %q", *validados)
			}
		})
	}
}

func TestApplePerfilesLosPerfilesPidenLosSettingsYRechazanCapacidadesDuplicadas(t *testing.T) {
	api := nuevaAPI(t)
	p, _ := conValidador(t)
	if _, err := preparar(t, p, api, requisitoRooms(), "", nil, false); err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(api.gets, func(r string) bool { return strings.Contains(r, "bundleIdCapabilities") })
	u, _ := url.Parse(api.gets[i])
	if q := u.Query(); len(q) != 1 || q.Get("fields[bundleIdCapabilities]") != "capabilityType,settings" {
		t.Errorf("consulta de capacidades %q", u.RawQuery)
	}
	api.capacidades = append(api.capacidades, api.capacidades...)
	_, err := preparar(t, p, api, requisitoRooms(), "", nil, false)
	exigirExcepcion(t, "capacidad duplicada", err, capacidades.ErrRuntime, "capacidad repetida")
	if len(api.escritos) > 0 {
		t.Error("escribió")
	}
}

func TestApplePerfilesUnaCapacidadQueFaltaNoCreaPerfiles(t *testing.T) {
	api := nuevaAPI(t)
	api.capacidades = nil
	p, _ := conValidador(t)
	dir := t.TempDir()
	r, err := preparar(t, p, api, requisitoRooms(), "cert-importado", &dir, false)
	if err != nil || valor(r, "profile_ready") != false || valor(r, "reason") != "app_group_capability_missing" || len(api.escritos) > 0 {
		t.Errorf("resultado %v %v, escritos %v", r, err, api.escritos)
	}
}

// SYTUE_DESPERTAR_APPLE: `aps-environment` en los derechos pide Push en el App
// ID. Visto en rojo sin la comprobación: se creaba un perfil sin los avisos.
func TestApplePerfilesElDespertarExigeLaCapacidadPushSinCrearPerfiles(t *testing.T) {
	api := nuevaAPI(t)
	r := requisitoRooms()
	r.derechos["aps-environment"] = "production"
	p, _ := conValidador(t)
	dir := t.TempDir()
	sinPush, err := preparar(t, p, api, r, "cert-importado", &dir, false)
	if err != nil || valor(sinPush, "reason") != "push_capability_missing" || len(api.escritos) > 0 {
		t.Errorf("sin Push: %v %v, escritos %v", sinPush, err, api.escritos)
	}
	api.capacidades = append(api.capacidades, j(t, `{"attributes": {"capabilityType": "PUSH_NOTIFICATIONS"}}`))
	conPush, err := preparar(t, p, api, r, "cert-importado", &dir, false)
	if err != nil || valor(conPush, "profile_ready") != true {
		t.Errorf("con Push: %v %v", conPush, err)
	}
}

func TestApplePerfilesUnCMSQueNoAutorizaElGrupoNoSeGuarda(t *testing.T) {
	api := nuevaAPI(t)
	api.crear = func(rels pyjson.Objeto) pyjson.Objeto { return api.crearPerfil(rels, false) }
	p, _ := conValidador(t)
	dir := t.TempDir()
	r, err := preparar(t, p, api, requisitoRooms(), "cert-importado", &dir, false)
	if err != nil || valor(r, "profile_ready") != false || len(ficheros(t, dir)) > 0 {
		t.Errorf("resultado %v %v, ficheros %v", r, err, ficheros(t, dir))
	}
	// El recibo dice QUÉ no autoriza: sin eso, 31 «no autoriza» no dicen qué
	// cambiar en el portal de Apple (2026-11-05).
	if valor(r, "detail") != "el perfil no autoriza el AppGroup" {
		t.Errorf("detail %v", valor(r, "detail"))
	}
}

func TestApplePerfilesUnPerfilNuevoExigeTipoActivoVigenteYCertificadoImportado(t *testing.T) {
	for _, c := range [][2]string{
		{"profileType", "IOS_APP_DEVELOPMENT"},
		{"profileState", "INVALID"},
		{"expirationDate", "2020-01-01T00:00:00Z"},
		{"certificate", "otra-clave"},
	} {
		t.Run(c[0], func(t *testing.T) {
			api := nuevaAPI(t)
			api.crear = func(rels pyjson.Objeto) pyjson.Objeto {
				respuesta := api.crearPerfil(rels, true)
				nuevo := api.perfiles[len(api.perfiles)-1]
				if c[0] == "certificate" {
					nuevo = nuevo.Con("certificate", c[1])
				} else {
					nuevo = nuevo.Con("attributes", valor(nuevo, "attributes").(pyjson.Objeto).Con(c[0], c[1]))
				}
				api.perfiles[len(api.perfiles)-1] = nuevo
				return respuesta.Con("data", nuevo)
			}
			p, validados := conValidador(t)
			dir := t.TempDir()
			r, err := preparar(t, p, api, requisitoRooms(), "cert-importado", &dir, false)
			if err != nil || valor(r, "created") != true || valor(r, "profile_ready") != false ||
				valor(r, "reason") != "created_profile_invalid_or_wrong_certificate" {
				t.Errorf("resultado %s %v", jtexto(t, r), err)
			}
			if len(ficheros(t, dir)) > 0 || len(*validados) > 0 {
				t.Errorf("ficheros %v, validados %q", ficheros(t, dir), *validados)
			}
		})
	}
}

// requisitoWidget es la extensión de widgets de rooms, con protección completa.
func requisitoWidget() Requisito {
	r := requisitoRooms()
	r.id, r.widget, r.llavero, r.proteccion = "eu.sytue.rooms.widgets", true, "", "NSFileProtectionComplete"
	return r
}

func TestApplePerfilesLosWidgetsExigenProteccionCompletaSinCrearPerfilesIncompletos(t *testing.T) {
	api := nuevaAPI(t)
	api.identificador = "eu.sytue.rooms.widgets"
	p, _ := conValidador(t)
	dir := t.TempDir()
	sin, err := preparar(t, p, api, requisitoWidget(), "cert-importado", &dir, false)
	if err != nil || valor(sin, "reason") != "data_protection_complete_missing" || len(api.escritos) > 0 {
		t.Errorf("sin protección: %v %v, escritos %v", sin, err, api.escritos)
	}
	api.capacidades = append(api.capacidades, pyjson.O("attributes", pyjson.O("capabilityType", "DATA_PROTECTION", "settings", capacidades.Proteccion())))
	con, err := preparar(t, p, api, requisitoWidget(), "cert-importado", &dir, false)
	if ruta, _ := valor(con, "path").(string); err != nil || valor(con, "profile_ready") != true ||
		!strings.HasSuffix(ruta, "eu.sytue.rooms.widgets.mobileprovision") {
		t.Errorf("con protección: %v %v", con, err)
	}
}

func TestApplePerfilesLaProyeccionSeleccionadaNoSupleElCMSDeProteccionCompleta(t *testing.T) {
	api := nuevaAPI(t)
	api.identificador = "eu.sytue.rooms.widgets"
	api.capacidades = append(api.capacidades, j(t, `{"attributes": {"capabilityType": "DATA_PROTECTION", "settings": [
		{"key": "DATA_PROTECTION_PERMISSION_LEVEL", "options": [{"key": "COMPLETE_PROTECTION"}]}]}}`))
	api.perfiles = []pyjson.Objeto{perfilFalso(t, "perfil", "cert-importado", false)}
	api.crear = func(rels pyjson.Objeto) pyjson.Objeto { return api.crearPerfil(rels, false) }
	p, validados := conValidador(t)
	dir := t.TempDir()
	rechazo, err := preparar(t, p, api, requisitoWidget(), "cert-importado", &dir, false)
	if err != nil || len(*validados) == 0 || valor(rechazo, "profile_ready") != false || len(ficheros(t, dir)) > 0 {
		t.Errorf("sin CMS válido: %v %v, validados %q", rechazo, err, *validados)
	}
	api.perfiles = []pyjson.Objeto{perfilFalso(t, "perfil", "cert-importado", true)}
	api.escritos = nil
	bien, err := preparar(t, p, api, requisitoWidget(), "cert-importado", &dir, false)
	if err != nil || valor(bien, "profile_ready") != true {
		t.Errorf("con CMS válido: %v %v", bien, err)
	}
	if len(api.escritos) > 0 {
		t.Error("no reutilizó el perfil que sí autoriza los derechos")
	}
}

// Sin salida ni certificado (el sondeo), solo consultas: nunca crea.
func TestApplePerfilesElSondeoPorDefectoSoloHaceGETYNoInspeccionaLlaveros(t *testing.T) {
	api := nuevaAPI(t)
	api.perfiles = []pyjson.Objeto{perfilFalso(t, "perfil", "cert-importado", true)}
	p, _ := conValidador(t)
	r, err := preparar(t, p, api, requisitoRooms(), "", nil, false)
	if err != nil || valor(r, "profile_ready") != true || valor(r, "registered_platform") != "UNIVERSAL" ||
		valor(r, "certificate_verified") != false || len(api.escritos) > 0 {
		t.Errorf("resultado %v %v, escritos %v", r, err, api.escritos)
	}
	// Y crear sin identidad verificada es un error, no un perfil.
	api.perfiles = nil
	dir := t.TempDir()
	_, err = preparar(t, p, api, requisitoRooms(), "", &dir, false)
	exigirExcepcion(t, "crear sin identidad", err, capacidades.ErrValor, "exige verificar antes la identidad importada")
}

// El validador compartido (apple-perfil verificar) comprueba todos los derechos
// reales; solo el límite CMS se cambia por una plist sin firmar, como hacía
// apple_perfil_test_fixtures.py.
func TestApplePerfilesElValidadorCompartidoCompruebaTodosLosDerechosReales(t *testing.T) {
	p := programaDePrueba(t.TempDir(), sinOrdenes(t))
	p.Verificar = func(argumentos []string, errores io.Writer) int {
		return perfilcms.Principal(argumentos, io.Discard, errores, func(ruta, _ string) (any, error) { return perfilcms.LeerPlist(ruta) })
	}
	derechos := map[string]any{
		"application-identifier":                "VHC5QW7BZ3.eu.sytue.rooms",
		"com.apple.security.application-groups": []any{grupoSuite},
		"keychain-access-groups":                []any{"VHC5QW7BZ3.*"},
	}
	perfil := func() pyjson.Objeto {
		contenido := map[string]any{
			"Platform": []any{"iOS"}, "TeamIdentifier": []any{"VHC5QW7BZ3"},
			"ExpirationDate": time.Date(2050, 1, 1, 0, 0, 0, 0, time.UTC), "Entitlements": derechos,
		}
		datos, err := plist.Escribir(contenido)
		if err != nil {
			t.Fatal(err)
		}
		return pyjson.O("id", "perfil", "attributes", pyjson.O("profileContent", b64(string(datos))))
	}
	validar := func(r Requisito) bool {
		datos, err := atrapar(func() []byte { return p.validarPerfil(perfil(), r, "ios", nil) })
		if err != nil {
			t.Fatal(err)
		}
		return datos != nil
	}
	if !validar(requisitoRooms()) {
		t.Error("el perfil con todos los derechos no vale")
	}
	grupoExtra := requisitoRooms()
	grupoExtra.derechos["com.apple.security.application-groups"] = []any{grupoSuite, "group.eu.sytue.drive"}
	if validar(grupoExtra) {
		t.Error("vale con un AppGroup pedido que no autoriza")
	}
	derechos["keychain-access-groups"] = []any{"VHC5QW7BZ3.eu.sytue.rooms", llaveroSuite}
	llaveroExtra := requisitoRooms()
	llaveroExtra.derechos["keychain-access-groups"] = []any{"VHC5QW7BZ3.eu.sytue.rooms", llaveroSuite, "VHC5QW7BZ3.eu.sytue.drive.shared"}
	if validar(llaveroExtra) {
		t.Error("vale con un grupo de llavero pedido que no autoriza")
	}
	derechos["application-identifier"] = "VHC5QW7BZ3.eu.sytue.rooms.widgets"
	derechos["com.apple.developer.default-data-protection"] = "NSFileProtectionComplete"
	derechos["keychain-access-groups"] = []any{"VHC5QW7BZ3.*"}
	if validar(requisitoWidget()) {
		t.Error("vale un widget sin llavero frente a un perfil de host")
	}
}

// El motivo de un perfil rechazado: la última línea ::error:: (200 caracteres)
// o, sin ella, el código y las tres últimas líneas (160 caracteres cada una).
func TestApplePerfilesElMotivoDeUnRechazo(t *testing.T) {
	casos := []struct{ salida, quiere string }{
		{"aviso\n::error::primero\nx ::error::segundo\n", "segundo"},
		{"::error::" + strings.Repeat("ñ", 250), strings.Repeat("ñ", 200)},
		{"  uno  \n\n dos\ntres\r\ncuatro\n" + strings.Repeat("x", 200), "código 3: tres | cuatro | " + strings.Repeat("x", 160)},
		{"a\nb\n", "código 3: a | b"},
		{"", "código 3 sin salida"},
		{" \n\t\n", "código 3 sin salida"},
	}
	for _, c := range casos {
		if m := motivo(3, []byte(c.salida)); m != c.quiere {
			t.Errorf("%q: %q; se esperaba %q", c.salida, m, c.quiere)
		}
	}
}
