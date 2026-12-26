// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// Exención explícita del cuestionario de cifrado: ningún PATCH sin territorio,
// build y política comprobados. Se prueba completarExencion y el main contra un
// doble de Apple en el mismo proceso; cada escenario decide sus opciones y aquí
// se comprueba lo que hizo.

// opcionesCifrado son los escenarios del doble.
type opcionesCifrado struct {
	atributos            map[string]any
	campoAusente         bool
	francia              bool
	franciaAusente       bool
	franciaConcurrente   bool
	ultimaApp            bool
	territoriosNuevos    bool
	sinBuild             bool
	revision             bool
	declaracion          bool
	respuestaConcurrente bool
	sinPersistir         bool
}

type appleDoble struct {
	t                *testing.T
	p                *programa
	op               opcionesCifrado
	metodos          map[string]bool
	escrituras       int
	respondidos      map[string]bool
	ids              map[string]string // Apple ID → app
	disponibilidades int
}

func nuevoAppleDoble(t *testing.T, p *programa, ficha map[string]any, op opcionesCifrado) *appleDoble {
	d := &appleDoble{t: t, p: p, op: op, metodos: map[string]bool{}, respondidos: map[string]bool{}, ids: map[string]string{}}
	for app, v := range km(ficha, "apps") {
		d.ids[ks(v, "id")] = app
	}
	return d
}

func (d *appleDoble) build(id string) map[string]any {
	attrs := map[string]any{"version": "42", "processingState": "VALID", "expired": false, "buildAudienceType": "APP_STORE_ELIGIBLE", "usesNonExemptEncryption": nil}
	for k, v := range d.op.atributos {
		attrs[k] = v
	}
	if d.op.campoAusente {
		delete(attrs, "usesNonExemptEncryption")
	}
	if d.respondidos[id] {
		attrs["usesNonExemptEncryption"] = false
	}
	return map[string]any{"id": id, "attributes": attrs}
}

func (d *appleDoble) Pedir(metodo, ruta string, _ any, _ ...int) (map[string]any, error) {
	d.metodos[metodo] = true
	if metodo != http.MethodGet {
		d.t.Fatalf("pidió %s %s", metodo, ruta)
	}
	partes := strings.Split(ruta, "/")
	switch {
	case strings.HasSuffix(ruta, "/appAvailabilityV2"):
		d.disponibilidades++
		return map[string]any{"data": map[string]any{"id": partes[3], "attributes": map[string]any{"availableInNewTerritories": d.op.territoriosNuevos}}}, nil
	case strings.HasSuffix(ruta, "/appEncryptionDeclaration"):
		if d.op.declaracion {
			return map[string]any{"data": map[string]any{"id": "declaracion"}}, nil
		}
		return map[string]any{"data": nil}, nil
	case strings.HasPrefix(ruta, "/v1/builds/"):
		b := d.build(partes[len(partes)-1])
		if d.op.respuestaConcurrente {
			b["attributes"].(map[string]any)["usesNonExemptEncryption"] = true
		}
		return map[string]any{"data": b}, nil
	}
	id := base(partes[3])
	return map[string]any{"data": map[string]any{"id": id, "attributes": map[string]any{"bundleId": d.p.bundleDe(d.ids[id])}}}, nil
}

func (d *appleDoble) Lista(ruta string) ([]map[string]any, error) {
	d.metodos[http.MethodGet] = true
	switch {
	case strings.Contains(ruta, "/territoryAvailabilities?"):
		if !strings.Contains(ruta, "include=territory") || !strings.Contains(ruta, "limit=200") {
			d.t.Fatalf("territorios sin include o sin límite: %s", ruta)
		}
		if d.op.franciaAusente {
			return nil, nil
		}
		id := strings.Split(ruta, "/")[3]
		disponible := d.op.francia || (d.op.ultimaApp && d.ids[id] == "hub")
		if d.op.franciaConcurrente && d.disponibilidades > 1 {
			disponible = true
		}
		return []map[string]any{{"attributes": map[string]any{"available": disponible}, "relationships": map[string]any{"territory": map[string]any{"data": map[string]any{"id": "FRA"}}}}}, nil
	case strings.HasPrefix(ruta, "/v1/reviewSubmissions?"):
		if d.op.revision {
			return []map[string]any{{"attributes": map[string]any{"state": "IN_REVIEW"}}}, nil
		}
		return nil, nil
	case strings.HasPrefix(ruta, "/v1/builds?"):
		for _, f := range []string{"filter[preReleaseVersion.version]=3.12.4", "filter[processingState]=VALID", "filter[expired]=false"} {
			if !strings.Contains(ruta, f) {
				d.t.Fatalf("builds sin %s: %s", f, ruta)
			}
		}
		if d.op.sinBuild {
			return nil, nil
		}
		// Un ID por app/plataforma: se comprueba cada build, nunca un entero de CI.
		app, _, _ := strings.Cut(strings.SplitN(ruta, "filter[app]=", 2)[1], "&")
		sufijo := "-MAC"
		if strings.Contains(ruta, "platform]=IOS") {
			sufijo = "-IOS"
		}
		return []map[string]any{d.build(app + sufijo)}, nil
	}
	d.t.Fatalf("listó %s", ruta)
	return nil, nil
}

func (d *appleDoble) Escribir(tipo string, attrs, _ pyjson.Objeto, id, _ string) (map[string]any, error) {
	if tipo != "builds" || texto(attrs) != `{"usesNonExemptEncryption": false}` {
		d.t.Fatalf("escribió %s %s", tipo, texto(attrs))
	}
	d.escrituras++
	if !d.op.sinPersistir {
		d.respondidos[id] = true
	}
	return map[string]any{}, nil
}

func fichaReal(t *testing.T, p *programa) map[string]any {
	t.Helper()
	f, err := p.leerFicha()
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// exencion corre completarExencion con el doble; mutante cambia comprobarSinFrancia.
func exencion(t *testing.T, op opcionesCifrado, mutante string, apps ...string) (int, *appleDoble) {
	t.Helper()
	if len(apps) == 0 {
		apps = []string{"calcus", "hub"}
	}
	p, _ := nuevaPrueba(t, nil)
	ficha := fichaReal(t, p)
	d := nuevoAppleDoble(t, p, ficha, op)
	switch mutante {
	case "sin_relectura":
		// Mantiene el preflight, pero elimina solo las relecturas.
		llamadas := 0
		p.sinFrancia = func(a api, id string) {
			if llamadas == 0 {
				p.comprobarSinFrancia(a, id)
			}
			llamadas++
		}
	case "sin_francia":
		p.sinFrancia = func(api, string) {}
	}
	return p.completarExencion(d, apps, ficha, []string{"IOS", "MAC_OS"}, "3.12.4"), d
}

func TestCifradoNullSeCompletaYSeLeeDeNuevoSinRevisionNiOtrosCambios(t *testing.T) {
	rc, d := exencion(t, opcionesCifrado{}, "")
	if rc != 0 || d.escrituras != 4 || len(d.respondidos) != 4 {
		t.Errorf("devolvió %d con %d escrituras y %d respondidos; se esperaban 0, 4 y 4", rc, d.escrituras, len(d.respondidos))
	}
	if len(d.metodos) != 1 || !d.metodos[http.MethodGet] {
		t.Errorf("métodos pedidos: %v; solo GET", d.metodos)
	}
}

func TestCifradoFalseEsIdempotente(t *testing.T) {
	rc, d := exencion(t, opcionesCifrado{atributos: map[string]any{"usesNonExemptEncryption": false}}, "")
	if rc != 0 || d.escrituras != 0 {
		t.Errorf("devolvió %d con %d escrituras", rc, d.escrituras)
	}
}

func TestCifradoTodasLasPrecondicionesDejanCeroPatch(t *testing.T) {
	for nombre, op := range map[string]opcionesCifrado{
		"francia":               {francia: true},
		"francia_ausente":       {franciaAusente: true},
		"ultima_app":            {ultimaApp: true},
		"territorios_nuevos":    {territoriosNuevos: true},
		"sin_build":             {sinBuild: true},
		"revision":              {revision: true},
		"declaracion":           {declaracion: true},
		"campo_ausente":         {campoAusente: true},
		"cifrado true":          {atributos: map[string]any{"usesNonExemptEncryption": true}},
		"cifrado cadena":        {atributos: map[string]any{"usesNonExemptEncryption": "false"}},
		"cifrado cero":          {atributos: map[string]any{"usesNonExemptEncryption": mustNumero("0")}},
		"caducado":              {atributos: map[string]any{"expired": true}},
		"procesando":            {atributos: map[string]any{"processingState": "PROCESSING"}},
		"interno":               {atributos: map[string]any{"buildAudienceType": "INTERNAL_ONLY"}},
		"respuesta_concurrente": {respuestaConcurrente: true},
	} {
		t.Run(nombre, func(t *testing.T) {
			if rc, d := exencion(t, op, ""); rc != 1 || d.escrituras != 0 {
				t.Errorf("devolvió %d con %d escrituras; se esperaba 1 sin ninguna", rc, d.escrituras)
			}
		})
	}
}

// mustNumero es un número JSON tal como lo decodifica el cliente.
func mustNumero(s string) any {
	var v any
	if err := appstore.Decodificar([]byte(s), &v); err != nil {
		panic(err)
	}
	return v
}

func TestCifradoFranciaActivadaDespuesDelPreflightDetieneElPrimerPatch(t *testing.T) {
	if rc, d := exencion(t, opcionesCifrado{franciaConcurrente: true}, "", "calcus"); rc != 1 || d.escrituras != 0 {
		t.Errorf("con Francia activada a mitad devolvió %d con %d escrituras", rc, d.escrituras)
	}
	// Mutante dirigido: mantiene el preflight, pero elimina solo las relecturas.
	if rc, d := exencion(t, opcionesCifrado{franciaConcurrente: true}, "sin_relectura", "calcus"); rc != 0 || d.escrituras != 2 {
		t.Errorf("el control negativo sin relecturas devolvió %d con %d escrituras; se esperaban 0 y 2", rc, d.escrituras)
	}
}

func TestCifradoElPatchAceptadoSinReadbackNoDaVerde(t *testing.T) {
	if rc, d := exencion(t, opcionesCifrado{sinPersistir: true}, ""); rc != 1 || d.escrituras != 1 {
		t.Errorf("devolvió %d con %d escrituras; se esperaban 1 y 1", rc, d.escrituras)
	}
}

var entornoCifrado = map[string]string{
	"APPSTORE_CONFIRMAR_CIFRADO": "ESTANDAR_EXENTO_SIN_FRANCIA",
	appstore.VarEmisor:           "prueba",
	appstore.VarClave:            "prueba",
	appstore.VarPEM:              "prueba",
}

// mainCifrado corre el main con el doble como cliente.
func mainCifrado(t *testing.T, entorno map[string]string, sinFRA bool, args ...string) (int, bool, *appleDoble) {
	t.Helper()
	p, _ := nuevaPrueba(t, entorno)
	if sinFRA {
		p.excluidos = slices.DeleteFunc(slices.Clone(p.excluidos), func(x string) bool { return x == "FRA" })
	}
	d := nuevoAppleDoble(t, p, fichaReal(t, p), opcionesCifrado{})
	construido := false
	p.conectar = func() (api, error) {
		construido = true
		return d, nil
	}
	return p.correr(args), construido, d
}

// Con Francia fuera de los excluidos (política que la abriría) no se declara exención.
func TestCifradoNoSeLeenCredencialesSinVersionFraseYPolitica(t *testing.T) {
	for _, c := range []struct {
		nombre  string
		entorno map[string]string
		args    []string
		sinFRA  bool
	}{
		{"sin entorno", map[string]string{}, []string{"--version", "3.12.4"}, false},
		{"sin versión", entornoCifrado, nil, false},
		{"política sin FRA", entornoCifrado, []string{"--version", "3.12.4"}, true},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			args := append(append([]string{"--cifrado-exento"}, c.args...), "calcus")
			if rc, construido, _ := mainCifrado(t, c.entorno, c.sinFRA, args...); rc != 2 || construido {
				t.Errorf("main devolvió %d y construyó el cliente=%v; se esperaba 2 sin construirlo", rc, construido)
			}
		})
	}
}

func TestCifradoElModoCLISoloCompletaExencion(t *testing.T) {
	rc, _, d := mainCifrado(t, entornoCifrado, false, "--cifrado-exento", "--version", "3.12.4", "calcus")
	if rc != 0 || d.escrituras != 2 {
		t.Errorf("main devolvió %d con %d escrituras; se esperaban 0 y 2", rc, d.escrituras)
	}
}

// La política de Xcode es parte de la precondición: sin exención declarada en
// el Info.plist no se responde nada.
func TestCifradoSinExencionEnXcodeNoEntra(t *testing.T) {
	p, s := nuevaPrueba(t, entornoCifrado)
	dir := t.TempDir()
	for _, so := range []string{"ios", "macos"} {
		datos, err := os.ReadFile(filepath.Join(p.xcode, "Info-"+so+".plist"))
		if err != nil {
			t.Fatal(err)
		}
		texto := strings.Replace(string(datos), "<key>ITSAppUsesNonExemptEncryption</key><false/>", "<key>ITSAppUsesNonExemptEncryption</key><true/>", 1)
		if err := os.WriteFile(filepath.Join(dir, "Info-"+so+".plist"), []byte(texto), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	p.xcode = dir
	if rc := p.correr([]string{"--cifrado-exento", "--version", "3.12.4", "calcus"}); rc != 2 || !strings.Contains(s.err.String(), "no declara exención estándar") {
		t.Errorf("devolvió %d: %s", rc, s.todo())
	}
}

// El mutante debe ser detectado: sin el guardián de Francia, se escribe con
// Francia activada. Si esto dejara de escribir, el doble ya no ejercitaría el guardián.
func TestCifradoControlNegativoQuitarFranciaInvalidaElGuardian(t *testing.T) {
	if rc, d := exencion(t, opcionesCifrado{francia: true}, "sin_francia"); rc != 0 || d.escrituras == 0 {
		t.Errorf("el mutante sin comprobarSinFrancia devolvió %d con %d escrituras", rc, d.escrituras)
	}
}

// Solo el modo explícito escribe la respuesta del cifrado, y nunca documentos
// (appEncryptionDeclarations): se mira el código fuente de la orden.
func TestCifradoSoloElModoExplicitoEscribeLaRespuestaYNuncaDocumentos(t *testing.T) {
	fuentes, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var respuestas []string
	declaraciones := 0
	conjunto := token.NewFileSet()
	for _, f := range fuentes {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		arbol, err := parser.ParseFile(conjunto, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range arbol.Decls {
			funcion, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			ast.Inspect(funcion, func(n ast.Node) bool {
				llamada, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				nombre := ""
				switch fn := llamada.Fun.(type) {
				case *ast.SelectorExpr:
					nombre = fn.Sel.Name
				case *ast.Ident:
					nombre = fn.Name
				}
				for i, arg := range llamada.Args {
					lit, ok := arg.(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						continue
					}
					valor, _ := strconv.Unquote(lit.Value)
					// Una clave (posición par) de pyjson.O o la de .Con es una escritura del campo.
					if valor == "usesNonExemptEncryption" && ((nombre == "O" && i%2 == 0) || (nombre == "Con" && i == 0)) {
						respuestas = append(respuestas, funcion.Name.Name)
					}
					if valor == "appEncryptionDeclarations" && slices.Contains([]string{"escribir", "pedir", "Escribir", "Pedir"}, nombre) {
						declaraciones++
					}
				}
				return true
			})
		}
	}
	if declaraciones != 0 {
		t.Errorf("%d llamadas a escribir/pedir con appEncryptionDeclarations", declaraciones)
	}
	if fmt.Sprint(respuestas) != "[completarExencion]" {
		t.Errorf("funciones que escriben usesNonExemptEncryption: %v; solo completarExencion", respuestas)
	}
}
