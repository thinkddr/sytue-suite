// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"git.sytue.eu/sytue/one/tools/internal/capacidades"
	"git.sytue.eu/sytue/one/tools/internal/catalogo"
	"git.sytue.eu/sytue/one/tools/internal/perfilcms"
	"git.sytue.eu/sytue/one/tools/internal/perfiles"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// grabacion es testdata/python.json: lo que hizo apple-perfiles.py (el guion de
// Python al que sustituye este programa) contra una App Store Connect falsa
// (servidorFalso, la traducción del servidor de la grabación), un `security`
// falso y el llavero del job, con los derechos que daba empaquetar.sh y el
// catálogo de rooms, drive y hub de entonces.
type grabacion struct {
	TOML       map[string]string          `json:"toml"`
	Derechos   map[string]string          `json:"derechos"`
	Seco       map[string]string          `json:"seco"`
	Escenarios map[string]json.RawMessage `json:"escenarios"`
}

type escenario struct {
	Args       []string          `json:"args"`
	Seguridad  map[string]string `json:"seguridad"`
	Salida     string            `json:"salida"`
	Errores    string            `json:"errores"`
	Codigo     int               `json:"codigo"`
	Peticiones []string          `json:"peticiones"`
	Llamadas   []string          `json:"llamadas"`
	Ficheros   []string          `json:"ficheros"`
	Job        []string          `json:"job"`
	estado     pyjson.Objeto
}

func leerGrabacion(t *testing.T) (grabacion, string) {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join("testdata", "python.json"))
	if err != nil {
		t.Fatal(err)
	}
	var g grabacion
	if err := json.Unmarshal(datos, &g); err != nil {
		t.Fatal(err)
	}
	tomls := map[string]string{}
	for clave, toml := range g.TOML {
		// Sin las apps que lleva dentro hub: el árbol falso solo tiene estas tres.
		tomls[clave] = regexp.MustCompile(`(?m)^\s*conjunto_apple\s*=.*$`).ReplaceAllString(toml, "")
	}
	return g, raizFalsa(t, tomls)
}

// derechosGrabados contesta las órdenes de empaquetar.sh con lo que dieron al
// grabar, y comprueba el interruptor de widgets con el que se piden.
func derechosGrabados(t *testing.T, g grabacion, argv, entorno []string) (string, bool) {
	if len(argv) < 4 || argv[0] != "bash" || filepath.Base(argv[1]) != "empaquetar.sh" {
		return "", false
	}
	clave := argv[2] + " " + filepath.Base(argv[3])
	if len(argv) > 5 {
		clave += " " + argv[5]
	}
	quiere := []string{"SYTUE_WIDGETS_APPLE=1"}
	if argv[2] == "derechos-archivos" {
		quiere = nil
	}
	if !slices.Equal(entorno, quiere) {
		t.Errorf("%s con el entorno %q; se esperaba %q", clave, entorno, quiere)
	}
	derechos, hay := g.Derechos[clave]
	if !hay {
		t.Fatalf("la grabación no tiene %q", clave)
	}
	return derechos, true
}

// TestApplePerfilesComoElGuionDePython repite cada escenario grabado y exige lo
// mismo que hizo Python: salida, errores, código, cada petición a la API (con su
// cuerpo), cada orden de `security`, los perfiles guardados y el directorio del
// job, que queda limpio.
func TestApplePerfilesComoElGuionDePython(t *testing.T) {
	g, raiz := leerGrabacion(t)
	// Desviaciones aceptadas: el texto de lo que no es JSON lo daba json.loads.
	desviaciones := map[string]string{"roto-json": "::error::perfiles Apple: GET /v1/certificates: respuesta JSON ilegible\n"}
	clave := clavePrueba(t)
	nombres := make([]string, 0, len(g.Escenarios))
	for n := range g.Escenarios {
		nombres = append(nombres, n)
	}
	slices.Sort(nombres)
	if len(nombres) < 30 {
		t.Fatalf("la grabación tiene %d escenarios", len(nombres))
	}
	for _, nombre := range nombres {
		t.Run(nombre, func(t *testing.T) {
			var e escenario
			if err := json.Unmarshal(g.Escenarios[nombre], &e); err != nil {
				t.Fatal(err)
			}
			crudo := j(t, string(g.Escenarios[nombre])).(pyjson.Objeto)
			estado, _ := crudo.Valor("estado")
			e.estado = estado.(pyjson.Objeto)
			dir := t.TempDir()
			job := filepath.Join(dir, "seg", "job")
			if err := os.MkdirAll(job, 0o755); err != nil {
				t.Fatal(err)
			}
			var peticiones []string
			srv := httptest.NewServer(servidorFalso(t, e.estado, &peticiones))
			defer srv.Close()
			var llamadas []string
			ejecutar := func(argv, entorno []string) (string, error) {
				if derechos, ok := derechosGrabados(t, g, argv, entorno); ok {
					return derechos, nil
				}
				switch {
				case len(argv) == 3 && argv[0] == "bash" && filepath.Base(argv[1]) == "apple-firma.sh" && argv[2] == "llavero-efimero":
					return filepath.Join(job, "firma.keychain-db") + "\n", nil
				case argv[0] != "security":
					t.Fatalf("orden no esperada: %q", argv)
				}
				llamadas = append(llamadas, strings.Join(argv, " "))
				switch argv[1] + " " + argv[2] {
				case "find-identity -v":
					return e.Seguridad["identidad-v"], nil
				case "find-identity -p":
					return e.Seguridad["identidad"], nil
				case "find-certificate -a":
					return e.Seguridad["certificados"], nil
				case "verify-cert -L":
					if rc, _ := strconv.Atoi(e.Seguridad["verify-rc"]); rc != 0 {
						return "", &perfiles.ErrorProceso{Argv: argv, Codigo: rc}
					}
					return "", nil
				}
				return "", &perfiles.ErrorProceso{Argv: argv, Codigo: 99}
			}
			p, salida, errores := programaDePrueba(raiz, ejecutar, nil)
			p.Entorno = entornoDe(map[string]string{
				"APPSTORE_API": srv.URL, "APP_STORE_CONNECT_ISSUER_ID": "emisor", "APP_STORE_CONNECT_KEY_IDENTIFIER": "CLAVE",
				"APP_STORE_CONNECT_PRIVATE_KEY": clave, "SYTUE_APPLE_JOB_DIR": job,
			})
			p.conectar = conectar
			p.Verificar = func(argumentos []string, errores io.Writer) int {
				return perfilcms.Principal(argumentos, io.Discard, errores, perfilcms.DesdeArchivo)
			}
			args := make([]string, len(e.Args))
			for i, a := range e.Args {
				args[i] = strings.ReplaceAll(a, "SALIDA", filepath.Join(dir, "salida"))
			}
			codigo := p.principal(args)
			norma := func(s string) string {
				return regexp.MustCompile(`identity\.[A-Za-z0-9_]+`).ReplaceAllString(strings.ReplaceAll(s, dir, "{DIR}"), "identity.X")
			}
			if codigo != e.Codigo {
				t.Errorf("código %d; Python %d", codigo, e.Codigo)
			}
			if s := norma(salida.String()); s != e.Salida {
				t.Errorf("salida:\n%s\nPython:\n%s", s, e.Salida)
			}
			quiere := e.Errores
			if d, hay := desviaciones[nombre]; hay {
				quiere = d
			}
			if s := norma(errores.String()); s != quiere {
				t.Errorf("errores:\n%s\nPython:\n%s", s, quiere)
			}
			if !slices.Equal(peticiones, e.Peticiones) {
				t.Errorf("peticiones:\n%s\nPython:\n%s", strings.Join(peticiones, "\n"), strings.Join(e.Peticiones, "\n"))
			}
			normadas := make([]string, 0, len(llamadas))
			for _, l := range llamadas {
				normadas = append(normadas, norma(l))
			}
			if !slices.Equal(normadas, e.Llamadas) && (len(normadas) > 0 || len(e.Llamadas) > 0) {
				t.Errorf("security:\n%s\nPython:\n%s", strings.Join(normadas, "\n"), strings.Join(e.Llamadas, "\n"))
			}
			var ficheros []string
			if entradas, err := os.ReadDir(filepath.Join(dir, "salida")); err == nil {
				ficheros = make([]string, 0, len(entradas))
				for _, f := range entradas {
					ficheros = append(ficheros, f.Name())
				}
			}
			if fmt.Sprint(ficheros) != fmt.Sprint(e.Ficheros) || (ficheros == nil) != (e.Ficheros == nil) {
				t.Errorf("perfiles guardados %q; Python %q", ficheros, e.Ficheros)
			}
			entradas, _ := os.ReadDir(job)
			if len(entradas) != len(e.Job) {
				t.Errorf("el directorio del job queda con %d entradas; Python, %d", len(entradas), len(e.Job))
			}
		})
	}
}

// servidorFalso es la App Store Connect de la grabación: lo que tiene estado y
// cada petición apuntada como la apuntaba (json.dumps([método, ruta, cuerpo]),
// con la fecha del nombre de un perfil nuevo tapada).
func servidorFalso(t *testing.T, estado pyjson.Objeto, peticiones *[]string) http.Handler {
	var mu sync.Mutex
	campo := func(o any, clave string) any {
		v, _ := o.(pyjson.Objeto).Valor(clave)
		return v
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		datos, _ := io.ReadAll(r.Body)
		var cuerpo any
		if len(datos) > 0 {
			cuerpo = j(t, string(datos))
			if attrs, ok := campo(campo(cuerpo, "data"), "attributes").(pyjson.Objeto); ok {
				if nombre, ok := campo(attrs, "name").(string); ok {
					for i := range attrs {
						if attrs[i].Clave == "name" {
							attrs[i].Valor = nombre[:len(nombre)-14] + "AAAAMMDDhhmmss"
						}
					}
				}
			}
		}
		*peticiones = append(*peticiones, pyjson.Debe([]any{r.Method, r.RequestURI, cuerpo}, false))
		responder := func(codigo int, v any) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(codigo)
			_, _ = io.WriteString(w, pyjson.Debe(v, false))
		}
		if fallos, ok := campo(estado, "fallos").(pyjson.Objeto); ok {
			for _, f := range fallos {
				if strings.HasPrefix(r.RequestURI, f.Clave) {
					codigo, _ := strconv.Atoi(string(f.Valor.(json.Number)))
					responder(codigo, j(t, `{"errors": [{"code": "FALLO", "detail": "fallo simulado"}]}`))
					return
				}
			}
		}
		if roto, ok := campo(estado, "roto").(string); ok && strings.HasPrefix(r.RequestURI, roto) {
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "{no es JSON")
			return
		}
		partes := strings.Split(strings.TrimPrefix(r.URL.Path, "/v1/"), "/")
		lista := func(mapa, clave string, defecto any) any {
			if v, hay := campo(estado, mapa).(pyjson.Objeto).Valor(clave); hay {
				return v
			}
			return defecto
		}
		almacen := campo(estado, "perfiles").(pyjson.Objeto)
		get := r.Method == http.MethodGet
		switch {
		case get && len(partes) == 1 && partes[0] == "bundleIds":
			responder(200, pyjson.O("data", lista("bundles", r.URL.Query().Get("filter[identifier]"), []any{})))
		case get && len(partes) == 3 && partes[0] == "bundleIds" && partes[2] == "bundleIdCapabilities":
			responder(200, pyjson.O("data", lista("capacidades", partes[1], campo(estado, "capacidades_defecto"))))
		case get && len(partes) == 3 && partes[0] == "bundleIds" && partes[2] == "profiles":
			responder(200, pyjson.O("data", lista("perfiles", partes[1], []any{})))
		case get && len(partes) == 1 && partes[0] == "certificates":
			responder(200, pyjson.O("data", campo(estado, "certs")))
		case get && len(partes) == 3 && partes[0] == "profiles" && partes[2] == "certificates":
			var certs []any
			ids, _ := lista("perfil_certs", partes[1], []any{}).([]any)
			for _, c := range ids {
				certs = append(certs, pyjson.O("type", "certificates", "id", c))
			}
			responder(200, pyjson.O("data", append([]any{}, certs...)))
		case get && len(partes) == 2 && partes[0] == "profiles":
			for _, par := range almacen {
				for _, perfil := range par.Valor.([]any) {
					if campo(perfil, "id") == partes[1] {
						responder(200, pyjson.O("data", perfil))
						return
					}
				}
			}
			responder(404, pyjson.O("errors", []any{}))
		case r.Method == http.MethodPost && len(partes) == 1 && partes[0] == "profiles":
			d := campo(cuerpo, "data")
			rels := campo(d, "relationships")
			bundle := campo(campo(campo(rels, "bundleId"), "data"), "id").(string)
			cert := campo(campo(campo(rels, "certificates"), "data").([]any)[0], "id")
			total := 0
			for _, par := range almacen {
				total += len(par.Valor.([]any))
			}
			pid := fmt.Sprintf("creado-%d", total)
			tipo := campo(campo(d, "attributes"), "profileType")
			if otro, ok := campo(estado, "tipo_creado").(string); ok {
				tipo = otro
			}
			contenido := "perfil creado"
			if otro, ok := campo(estado, "contenido_creado").(string); ok {
				contenido = otro
			}
			attrs := pyjson.O("name", campo(campo(d, "attributes"), "name"), "profileType", tipo, "profileState", "ACTIVE",
				"expirationDate", "2050-01-01T00:00:00Z", "profileContent", b64(contenido))
			perfil := pyjson.O("type", "profiles", "id", pid, "attributes", attrs)
			previos, _ := lista("perfiles", bundle, []any{}).([]any)
			estado[slices.IndexFunc(estado, func(p pyjson.Par) bool { return p.Clave == "perfiles" })].Valor = almacen.Con(bundle, append(previos, perfil))
			certsDe := campo(estado, "perfil_certs").(pyjson.Objeto)
			estado[slices.IndexFunc(estado, func(p pyjson.Par) bool { return p.Clave == "perfil_certs" })].Valor = certsDe.Con(pid, []any{cert})
			if campo(estado, "sin_contenido") == true {
				perfil = pyjson.O("type", "profiles", "id", pid, "attributes", attrs[:len(attrs)-1])
			}
			responder(201, pyjson.O("data", perfil))
		default:
			responder(404, j(t, `{"errors": [{"code": "NOT_FOUND", "detail": `+jtexto(t, r.Method+" "+r.URL.Path)+`}]}`))
		}
	})
}

// TestApplePerfilesElPlanSecoEsElDePython: --seco, sin API ni llavero, para
// cada plataforma y cada --destinos, con los derechos grabados.
func TestApplePerfilesElPlanSecoEsElDePython(t *testing.T) {
	g, raiz := leerGrabacion(t)
	if len(g.Seco) != 15 {
		t.Fatalf("la grabación tiene %d planes secos", len(g.Seco))
	}
	for caso, quiere := range g.Seco {
		plataforma, destinos, _ := strings.Cut(caso, " ")
		ejecutar := func(argv, entorno []string) (string, error) {
			if derechos, ok := derechosGrabados(t, g, argv, entorno); ok {
				return derechos, nil
			}
			t.Fatalf("orden no esperada en --seco: %q", argv)
			return "", nil
		}
		p, salida, errores := programaDePrueba(raiz, ejecutar, nil)
		if codigo := p.principal([]string{"--plataforma", plataforma, "--destinos", destinos, "--seco", "rooms", "drive", "hub"}); codigo != 0 {
			t.Errorf("%s: código %d: %s", caso, codigo, errores)
		}
		if salida.String() != quiere {
			t.Errorf("%s:\n%s\nPython:\n%s", caso, salida, quiere)
		}
	}
}

// Los errores de argparse (código 2), con el texto de Python tras «error: ».
func TestApplePerfilesLosArgumentosSonLosDeArgparse(t *testing.T) {
	raiz := raizFalsa(t, map[string]string{"rooms": tomlApp("rooms", "eu.sytue.rooms", true, false)})
	casos := []struct {
		args    string
		mensaje string
	}{
		{"", "the following arguments are required: --plataforma"},
		{"--plataforma x", "argument --plataforma: invalid choice: 'x' (choose from 'ios', 'macappstore', 'developerid')"},
		{"--plataforma", "argument --plataforma: expected one argument"},
		{"--plataforma ios --x", "unrecognized arguments: --x"},
		{"--plataforma ios --seco=1", "argument --seco: ignored explicit argument '1'"},
		{"--plataforma ios --s", "ambiguous option: --s could match --solo-existentes, --salida, --seco"},
		{"--plataforma ios --salida", "argument --salida: expected one argument"},
		{"--plataforma ios --salida -x", "argument --salida: expected one argument"},
		{"--plataforma ios -- --seco", "selecciona apps del catálogo sin repetirlas"},
		{"--plataforma ios --destinos foo", "argument --destinos: invalid choice: 'foo' (choose from 'hosts', 'widgets', 'archivos', 'nativos', 'todos')"},
		{"--plataforma ios rooms --seco b", "unrecognized arguments: b"},
		{"--plataforma=ios --seco -x", "unrecognized arguments: -x"},
		{"--plataforma ios --preparar", "--preparar requiere --salida; --seco no prepara; la huella sólo selecciona una identidad al preparar"},
		{"--plataforma ios --salida s", "--preparar requiere --salida; --seco no prepara; la huella sólo selecciona una identidad al preparar"},
		{"--plataforma ios --seco --preparar --salida s", "--preparar requiere --salida; --seco no prepara; la huella sólo selecciona una identidad al preparar"},
		{"--plataforma ios --certificado-sha1 aa", "--preparar requiere --salida; --seco no prepara; la huella sólo selecciona una identidad al preparar"},
		{"--plataforma ios --seco rooms rooms", "selecciona apps del catálogo sin repetirlas"},
		{"--plataforma ios --seco nada", "selecciona apps del catálogo sin repetirlas"},
	}
	for _, c := range casos {
		p, salida, errores := programaDePrueba(raiz, sinOrdenes(t), nil)
		args := strings.Fields(c.args)
		if codigo := p.principal(args); codigo != 2 {
			t.Errorf("%q: código %d", c.args, codigo)
		}
		if quiere := uso + "\napple-perfiles: error: " + c.mensaje + "\n"; errores.String() != quiere || salida.Len() > 0 {
			t.Errorf("%q:\n%s\nse esperaba:\n%s", c.args, errores, quiere)
		}
	}
	// Las abreviaturas inequívocas y --opción=valor valen, como en argparse.
	ejecutar := func(argv, _ []string) (string, error) {
		return "", &perfiles.ErrorProceso{Argv: argv, Codigo: 3}
	}
	p, _, errores := programaDePrueba(raiz, ejecutar, nil)
	if codigo := p.principal([]string{"--plat=ios", "--sec", "--dest", "widgets"}); codigo != 1 ||
		!strings.HasPrefix(errores.String(), "::error::perfiles Apple: Command '['bash', ") {
		t.Errorf("abreviaturas: código %d: %s", codigo, errores)
	}
}

// apple-perfiles.py: «elModoReciboRechazaEntradasMezcladasAntesDeImportar».
// Cualquier otra opción junto a --comprobar-recibo es un error de uso antes de
// leer el catálogo (que aquí ni existe).
func TestApplePerfilesElModoReciboRechazaEntradasMezcladasAntesDeImportar(t *testing.T) {
	for _, extra := range [][]string{
		{"--preparar", "--salida", "tmp"},
		{"--salida", "tmp"},
		{"--seco"},
		{"--certificado-sha1", strings.Repeat("a", 40)},
		{"--destinos", "todos"},
		{"rooms"},
	} {
		p, _, errores := programaDePrueba(filepath.Join(t.TempDir(), "no-existe"), sinOrdenes(t), nil)
		args := append([]string{"--plataforma", "ios", "--comprobar-recibo", "recibo"}, extra...)
		if codigo := p.principal(args); codigo != 2 || !strings.Contains(errores.String(), "--comprobar-recibo sólo admite --plataforma") {
			t.Errorf("%q: código %d: %s", extra, codigo, errores)
		}
	}
}

// Un catálogo ilegible corta con su motivo y el código 1, como el sys.exit de
// generar.py.
func TestApplePerfilesUnCatalogoIlegibleCorta(t *testing.T) {
	p, _, errores := programaDePrueba(filepath.Join(t.TempDir(), "no-existe"), sinOrdenes(t), nil)
	if codigo := p.principal([]string{"--plataforma", "ios", "--seco"}); codigo != 1 || errores.Len() == 0 {
		t.Errorf("código %d: %s", codigo, errores)
	}
}

// Sin las credenciales, el KeyError de os.environ en la clase Apple; con una
// clave ilegible, su ValueError; con una que no es EC P-256, el aviso fijo.
func TestApplePerfilesLasCredencialesFaltanOSonIlegibles(t *testing.T) {
	g, raiz := leerGrabacion(t)
	ejecutar := func(argv, entorno []string) (string, error) {
		derechos, _ := derechosGrabados(t, g, argv, entorno)
		return derechos, nil
	}
	casos := []struct {
		entorno map[string]string
		error   string
	}{
		{map[string]string{"APP_STORE_CONNECT_KEY_IDENTIFIER": "b", "APP_STORE_CONNECT_PRIVATE_KEY": "c"}, "KeyError: 'APP_STORE_CONNECT_ISSUER_ID'\n"},
		{map[string]string{"APP_STORE_CONNECT_ISSUER_ID": "a", "APP_STORE_CONNECT_PRIVATE_KEY": "c"}, "KeyError: 'APP_STORE_CONNECT_KEY_IDENTIFIER'\n"},
		{
			map[string]string{"APP_STORE_CONNECT_ISSUER_ID": "a", "APP_STORE_CONNECT_KEY_IDENTIFIER": "b", "APP_STORE_CONNECT_PRIVATE_KEY": "basura"},
			"::error::perfiles Apple: formato de clave no reconocido\n",
		},
	}
	for _, c := range casos {
		p, salida, errores := programaDePrueba(raiz, ejecutar, nil)
		p.Entorno, p.conectar = entornoDe(c.entorno), conectar
		if codigo := p.principal([]string{"--plataforma", "ios", "rooms"}); codigo != 1 || errores.String() != c.error || salida.Len() > 0 {
			t.Errorf("código %d, salida %q, errores %q; se esperaba %q", codigo, salida, errores, c.error)
		}
	}
}

// --solo-existentes: el cliente rechaza toda escritura antes de autenticarse,
// y deja pasar los GET sin cuerpo (apple-perfiles.py:
// «elClienteSoloExistentesRechazaTodaEscrituraAntesDeAutenticar»).
func TestApplePerfilesElClienteSoloExistentesRechazaTodaEscrituraAntesDeAutenticar(t *testing.T) {
	var peticiones []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		peticiones = append(peticiones, r.Method+" "+r.URL.Path)
		_, _ = io.WriteString(w, `{"data": []}`)
	}))
	defer srv.Close()
	api, err := conectar(entornoDe(map[string]string{
		"APPSTORE_API": srv.URL, "APP_STORE_CONNECT_ISSUER_ID": "a",
		"APP_STORE_CONNECT_KEY_IDENTIFIER": "b", "APP_STORE_CONNECT_PRIVATE_KEY": clavePrueba(t),
	}), true)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		metodo string
		cuerpo any
	}{{"POST", pyjson.O()}, {"PATCH", pyjson.O()}, {"DELETE", nil}, {"GET", pyjson.O()}} {
		_, err := api.Pedir(c.metodo, "/v1/profiles", c.cuerpo)
		exigirExcepcion(t, c.metodo, err, capacidades.ErrRuntime, "sólo admite consultas GET")
	}
	_, err = api.Escribir("profiles", pyjson.O("name", "x"), nil, "")
	exigirExcepcion(t, "Escribir", err, capacidades.ErrRuntime, "sólo admite consultas GET")
	if len(peticiones) != 0 {
		t.Errorf("llegó a la API: %q", peticiones)
	}
	r, err := api.Pedir("GET", "/v1/profiles", nil)
	if err != nil || jtexto(t, r) != `{"data": []}` || !slices.Equal(peticiones, []string{"GET /v1/profiles"}) {
		t.Errorf("el GET: %v %v %q", r, err, peticiones)
	}
}

// --help: el uso y la ayuda, código 0.
func TestApplePerfilesAyuda(t *testing.T) {
	p, salida, _ := programaDePrueba(t.TempDir(), sinOrdenes(t), nil)
	if codigo := p.principal([]string{"--plataforma", "ios", "-h"}); codigo != 0 || !strings.HasPrefix(salida.String(), uso+"\n") {
		t.Errorf("código %d: %s", codigo, salida)
	}
}

// --preparar con --certificado-sha1: lee la identidad una vez, elige el
// certificado de Apple por su DER y guarda el perfil existente que autoriza los
// derechos, sin escribir en la API (en Python, con identidad_importada y
// requisitos sustituidos). Parte del escenario grabado preparar-huella-dos-puntos
// con un perfil vigente del certificado importado.
func TestApplePerfilesPrepararUsaElDERImportadoParaElegirElCertificadoDeLaAPI(t *testing.T) {
	g, raiz := leerGrabacion(t)
	var e escenario
	if err := json.Unmarshal(g.Escenarios["preparar-huella-dos-puntos"], &e); err != nil {
		t.Fatal(err)
	}
	crudo := j(t, string(g.Escenarios["preparar-huella-dos-puntos"])).(pyjson.Objeto)
	estado, _ := crudo.Valor("estado")
	perfil := j(t, `{"type": "profiles", "id": "existente", "attributes": {"profileType": "IOS_APP_STORE",
		"profileState": "ACTIVE", "expirationDate": "2050-01-01T00:00:00Z", "profileContent": "`+b64("perfil publico")+`"}}`)
	e.estado = estado.(pyjson.Objeto).Con("perfiles", pyjson.O("b-eu.sytue.rooms", []any{perfil})).
		Con("perfil_certs", pyjson.O("existente", []any{"cert-1"}))
	var peticiones []string
	srv := httptest.NewServer(servidorFalso(t, e.estado, &peticiones))
	defer srv.Close()
	dir := t.TempDir()
	llaveros := 0
	ejecutar := func(argv, entorno []string) (string, error) {
		if derechos, ok := derechosGrabados(t, g, argv, entorno); ok {
			return derechos, nil
		}
		switch {
		case argv[0] == "bash" && argv[len(argv)-1] == "llavero-efimero":
			llaveros++
			return filepath.Join(dir, "firma.keychain-db") + "\n", nil
		case len(argv) > 2 && argv[1] == "find-identity" && argv[2] == "-v":
			return e.Seguridad["identidad-v"], nil
		case len(argv) > 1 && argv[1] == "find-certificate":
			return e.Seguridad["certificados"], nil
		}
		t.Fatalf("orden no esperada: %q", argv)
		return "", nil
	}
	p, salida, errores := programaDePrueba(raiz, ejecutar, nil)
	p.Entorno = entornoDe(map[string]string{
		"APPSTORE_API": srv.URL, "APP_STORE_CONNECT_ISSUER_ID": "emisor", "APP_STORE_CONNECT_KEY_IDENTIFIER": "CLAVE",
		"APP_STORE_CONNECT_PRIVATE_KEY": clavePrueba(t),
	})
	p.conectar = conectar
	var validados []string
	p.Verificar = func(argumentos []string, _ io.Writer) int {
		datos, err := os.ReadFile(argumentos[1])
		if err != nil {
			t.Fatal(err)
		}
		validados = append(validados, string(datos))
		return 0
	}
	salidaPerfiles := filepath.Join(dir, "perfiles")
	if codigo := p.principal([]string{
		"--plataforma", "ios", "--preparar", "--salida", salidaPerfiles,
		"--certificado-sha1", strings.Repeat("a", 40), "rooms",
	}); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, salida, errores)
	}
	if contenido, _ := os.ReadFile(filepath.Join(salidaPerfiles, "eu.sytue.rooms.mobileprovision")); string(contenido) != "perfil publico" {
		t.Errorf("perfil guardado %q", contenido)
	}
	var dato map[string]any
	if err := json.Unmarshal(salida.Bytes(), &dato); err != nil || dato["certificate_verified"] != true ||
		dato["profile_ready"] != true || dato["created"] != false {
		t.Errorf("salida %s (%v)", salida, err)
	}
	if llaveros != 1 || !slices.Equal(validados, []string{"perfil publico"}) {
		t.Errorf("llavero leído %d veces, validados %q", llaveros, validados)
	}
	for _, peticion := range peticiones {
		if !strings.HasPrefix(peticion, `["GET", `) {
			t.Errorf("escribió en la API: %s", peticion)
		}
	}
}

// --comprobar-recibo no lee derechos, ni el llavero, ni conecta con la API.
func TestApplePerfilesElModoReciboNoUsaDerechosLlaveroNiAPI(t *testing.T) {
	raiz := raizCatalogo(t)
	cat, err := catalogo.Cargar(raiz)
	if err != nil {
		t.Fatal(err)
	}
	var recibo strings.Builder
	for _, app := range cat.Apps {
		ids := []string{app.ID, app.ID + ".widgets"} // todas con widget
		if app.Archivos {
			ids = append(ids, app.ID+".archivos")
		}
		for _, id := range ids {
			recibo.WriteString(pyjson.Debe(pyjson.O("app", app.Clave, "app_id", id, "platform", "ios",
				"profile_type", "IOS_APP_STORE", "profile_ready", true, "certificate_verified", true, "created", false), false) + "\n")
		}
	}
	ruta := filepath.Join(t.TempDir(), "recibo.jsonl")
	if err := os.WriteFile(ruta, []byte(recibo.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	p, salida, errores := programaDePrueba(raiz, sinOrdenes(t), nil)
	if codigo := p.principal([]string{"--plataforma", "ios", "--solo-existentes", "--comprobar-recibo", ruta}); codigo != 0 {
		t.Fatalf("código %d\n%s", codigo, errores)
	}
	if !strings.HasSuffix(salida.String(), `{"platform": "ios", "profile_count": 31, "ready_count": 31, "created_count": 0}`+"\n") {
		t.Errorf("salida %s", salida)
	}
}
