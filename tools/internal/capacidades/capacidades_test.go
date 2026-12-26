// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package capacidades

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// Lo que era apps/fyne/scripts/apple-widgets-test.py (y su traducción en
// tools/pruebasfyne): el registro de la extensión WidgetKit contra una API de
// Apple sintética en proceso, la misma clase `Apple` del original.

var (
	app   = App{Clave: "rooms", ID: "eu.sytue.rooms", Nombre: "Sytue Rooms"}
	grupo = "group.eu.sytue.suite"
)

// falsa es la clase Apple de las pruebas de Python: un host UNIVERSAL con
// seedId, la extensión si está registrada y las capacidades de cada uno.
type falsa struct {
	host, extension              pyjson.Objeto
	extra                        []any // más resultados al buscar la extensión
	capacidades, capacidadesHost []any
	escrituras                   []any // [tipo, attrs, rels, id] como las tuplas de Python
	lecturas                     []string
	// listar y escribir sustituyen a Lista y Escribir (el mock.patch.object de
	// Python); para llamar a los originales, lista y escribe.
	listar   func(ruta string) ([]any, error)
	escribir func(tipo string, attrs, rels pyjson.Objeto, id string) (pyjson.Objeto, error)
}

func nuevaFalsa(registrado bool) *falsa {
	f := &falsa{host: pyjson.O("id", "host", "attributes",
		pyjson.O("identifier", app.ID, "platform", "UNIVERSAL", "seedId", "TEAM"))}
	if registrado {
		f.extension = pyjson.O("id", "widget", "attributes",
			pyjson.O("identifier", app.ID+".widgets", "platform", "UNIVERSAL"))
	}
	return f
}

func (f *falsa) Lista(ruta string) ([]any, error) {
	if f.listar != nil {
		return f.listar(ruta)
	}
	return f.lista(ruta), nil
}

func (f *falsa) Escribir(tipo string, attrs, rels pyjson.Objeto, id string) (pyjson.Objeto, error) {
	if f.escribir != nil {
		return f.escribir(tipo, attrs, rels, id)
	}
	return f.escribe(tipo, attrs, rels, id), nil
}

func (f *falsa) lista(ruta string) []any {
	f.lecturas = append(f.lecturas, ruta)
	switch {
	case strings.Contains(ruta, "bundleIdCapabilities"):
		if strings.HasPrefix(ruta, "/v1/bundleIds/host/") {
			return copiar(f.capacidadesHost).([]any)
		}
		return copiar(f.capacidades).([]any)
	case strings.Contains(ruta, "eu.sytue.rooms.widgets"):
		var r []any
		if f.extension != nil {
			r = append(r, f.extension)
		}
		return append(r, f.extra...)
	case f.host != nil:
		return []any{f.host}
	}
	return []any{}
}

func (f *falsa) escribe(tipo string, attrs, rels pyjson.Objeto, id string) pyjson.Objeto {
	var r, i any
	if rels != nil {
		r = rels
	}
	if id != "" {
		i = id
	}
	f.escrituras = append(f.escrituras, []any{tipo, copiar(attrs), r, i})
	if tipo == "bundleIds" {
		f.extension = pyjson.O("id", "widget", "attributes", attrs)
		return pyjson.O("data", f.extension)
	}
	if tipo != "bundleIdCapabilities" {
		panic("unexpected mutation " + tipo)
	}
	if id == "" {
		if rels == nil || !slices.Contains([]any{"widget", "host"}, campo(rels, "bundleId", "id")) {
			panic("escritura de capacidad sin bundleId ni id")
		}
		id, _ = campo(attrs, "capabilityType").(string)
	}
	capacidad := pyjson.O("id", id, "attributes", copiar(attrs))
	if rels != nil && campo(rels, "bundleId", "id") == "host" {
		f.capacidadesHost = append(f.capacidadesHost, capacidad)
		return pyjson.O("data", capacidad)
	}
	f.capacidades = slices.DeleteFunc(f.capacidades, func(c any) bool { return campo(c, "id") == id })
	f.capacidades = append(f.capacidades, capacidad)
	return pyjson.O("data", capacidad)
}

// copiar es copy.deepcopy de un valor de JSON.
func copiar(v any) any {
	switch x := v.(type) {
	case pyjson.Objeto:
		if x == nil {
			return pyjson.Objeto(nil)
		}
		o := make(pyjson.Objeto, 0, len(x))
		for _, p := range x {
			o = append(o, pyjson.Par{Clave: p.Clave, Valor: copiar(p.Valor)})
		}
		return o
	case []any:
		l := make([]any, 0, len(x))
		for _, e := range x {
			l = append(l, copiar(e))
		}
		return l
	}
	return v
}

// campo baja por claves (string) e índices (int; negativos desde el final).
func campo(v any, ruta ...any) any {
	for _, paso := range ruta {
		switch p := paso.(type) {
		case string:
			o, _ := v.(pyjson.Objeto)
			v, _ = o.Valor(p)
		case int:
			l, _ := v.([]any)
			if p < 0 {
				p += len(l)
			}
			if p < 0 || p >= len(l) {
				return nil
			}
			v = l[p]
		}
	}
	return v
}

// quitar es la marca de poner para borrar la clave (dict.pop).
type quitarClave struct{}

var quitar quitarClave

// poner cambia en sitio el valor de ruta dentro de v y devuelve v.
func poner(v, valor any, ruta ...any) any {
	if len(ruta) == 0 {
		return valor
	}
	switch x := v.(type) {
	case pyjson.Objeto:
		clave, _ := ruta[0].(string)
		if _, borrar := valor.(quitarClave); borrar && len(ruta) == 1 {
			return slices.DeleteFunc(x, func(p pyjson.Par) bool { return p.Clave == clave })
		}
		hijo, _ := x.Valor(clave)
		return x.Con(clave, poner(hijo, valor, ruta[1:]...))
	case []any:
		i, _ := ruta[0].(int)
		if i < 0 {
			i += len(x)
		}
		x[i] = poner(x[i], valor, ruta[1:]...)
		return x
	}
	panic("poner: ruta imposible")
}

func (f *falsa) ponerCapacidad(valor any, ruta ...any) {
	f.capacidades = poner(f.capacidades, valor, ruta...).([]any)
}

func registrar(t *testing.T, f *falsa, escribir, push bool) pyjson.Objeto {
	t.Helper()
	var r pyjson.Objeto
	if err := Atrapar(func() { r = Registrar(f, app, escribir, grupo, push) }); err != nil {
		t.Fatalf("registrar: %v", err)
	}
	return r
}

func registrarError(f *falsa, escribir bool) error {
	return Atrapar(func() { Registrar(f, app, escribir, grupo, false) })
}

func texto(v any) string { return pyjson.Debe(v, false) }

func igual(t *testing.T, nombre string, v any, quiero string) {
	t.Helper()
	if s := texto(v); s != quiero {
		t.Errorf("%s: %s; quiero %s", nombre, s, quiero)
	}
}

func cierto(t *testing.T, nombre string, v any) {
	t.Helper()
	if v != true {
		t.Errorf("%s: %s; quiero true", nombre, texto(v))
	}
}

func falso(t *testing.T, nombre string, v any) {
	t.Helper()
	if v != false {
		t.Errorf("%s: %s; quiero false", nombre, texto(v))
	}
}

func excepcion(t *testing.T, nombre string, err error, tipo, contiene string) {
	t.Helper()
	var e *Excepcion
	if !errors.As(err, &e) || e.Tipo != tipo || !strings.Contains(e.Mensaje, contiene) {
		t.Errorf("%s: %v; quiero %s con %q", nombre, err, tipo, contiene)
	}
}

// Los mismos casos que se grabaron de apple-widgets.py con su clase Apple
// sintética (testdata/python.json): el resultado byte a byte, las escrituras y
// las lecturas en su orden.
func TestCasosGrabadosDePython(t *testing.T) {
	datos, err := os.ReadFile("testdata/python.json")
	if err != nil {
		t.Fatal(err)
	}
	var grabados map[string]struct {
		R          string   `json:"r"`
		Escrituras string   `json:"escrituras"`
		Lecturas   []string `json:"lecturas"`
	}
	if err := json.Unmarshal(datos, &grabados); err != nil {
		t.Fatal(err)
	}
	registrada := func() *falsa {
		f := nuevaFalsa(false)
		registrar(t, f, true, false)
		f.escrituras, f.lecturas = nil, nil
		return f
	}
	casos := map[string]func() (*falsa, bool, bool){
		"consulta":            func() (*falsa, bool, bool) { return nuevaFalsa(false), false, false },
		"consulta registrado": func() (*falsa, bool, bool) { return nuevaFalsa(true), false, false },
		"registrar":           func() (*falsa, bool, bool) { return nuevaFalsa(false), true, false },
		"registrar y consultar": func() (*falsa, bool, bool) {
			return registrada(), false, false
		},
		"push":          func() (*falsa, bool, bool) { return nuevaFalsa(false), true, true },
		"push consulta": func() (*falsa, bool, bool) { return registrada(), false, true },
		"mac": func() (*falsa, bool, bool) {
			f := nuevaFalsa(false)
			f.host = poner(f.host, "MAC_OS", "attributes", "platform").(pyjson.Objeto)
			return f, true, true
		},
		"ios sin seedId": func() (*falsa, bool, bool) {
			f := nuevaFalsa(false)
			f.host = poner(f.host, "IOS", "attributes", "platform").(pyjson.Objeto)
			f.host = poner(f.host, quitar, "attributes", "seedId").(pyjson.Objeto)
			return f, true, true
		},
		"opcion sin enabled": func() (*falsa, bool, bool) {
			f := registrada()
			f.ponerCapacidad(quitar, -1, "attributes", "settings", 0, "options", 0, "enabled")
			return f, true, false
		},
		"patch": func() (*falsa, bool, bool) {
			f := registrada()
			f.ponerCapacidad(nil, -1, "attributes", "settings")
			return f, true, false
		},
		"diagnostico": func() (*falsa, bool, bool) {
			f := registrada()
			f.ponerCapacidad("ID_PRIVADO", -1, "id")
			f.ponerCapacidad("NOMBRE", -1, "attributes", "name")
			f.ponerCapacidad("DESC", -1, "attributes", "settings", 0, "description")
			f.ponerCapacidad("PERSONA", -1, "attributes", "settings", 0, "options", 0, "name")
			opciones := campo(f.capacidades, -1, "attributes", "settings", 0, "options").([]any)
			opciones = append(opciones,
				pyjson.O("key", strings.Repeat("x", 81), "enabled", json.Number("1"), "otra clave", nil),
				pyjson.O("key", nil, "enabled", json.Number("0")),
				pyjson.O("key", json.Number("3"), "enabled", json.Number("2")),
				pyjson.O("key", "A_", "enabled", json.Number("1.0")),
				pyjson.O("key", "B", "enabled", "1"),
				pyjson.O("key", "C", "enabled", "yes"),
				[]any{json.Number("1")},
				pyjson.O("key", "D", "enabled", nil))
			f.ponerCapacidad(opciones, -1, "attributes", "settings", 0, "options")
			f.capacidades = append(f.capacidades,
				pyjson.O("id", "x", "attributes", pyjson.O("capabilityType", "9MAL")),
				pyjson.O("id", "y", "attributes", pyjson.Objeto{}))
			return f, false, false
		},
		"settings texto": func() (*falsa, bool, bool) {
			f := nuevaFalsa(true)
			f.capacidades = []any{pyjson.O("id", "dp", "attributes",
				pyjson.O("capabilityType", "DATA_PROTECTION", "settings", "texto"))}
			return f, false, false
		},
		"settings raros": func() (*falsa, bool, bool) {
			f := nuevaFalsa(true)
			f.capacidades = []any{pyjson.O("id", "dp", "attributes", pyjson.O("capabilityType", "DATA_PROTECTION",
				"settings", []any{
					json.Number("1"), pyjson.O("key", "K", "options", pyjson.O("a", json.Number("1"))),
					pyjson.O("options", nil, "k2", json.Number("1")),
				}))}
			return f, false, false
		},
		"sin attributes": func() (*falsa, bool, bool) {
			f := nuevaFalsa(true)
			f.capacidades = []any{pyjson.O("id", "dp", "capabilityType", "DATA_PROTECTION")}
			return f, false, false
		},
		"repetida": func() (*falsa, bool, bool) {
			f := nuevaFalsa(true)
			f.capacidades = []any{
				pyjson.O("id", "dp", "attributes", pyjson.O("capabilityType", "DATA_PROTECTION")),
				pyjson.O("id", "dp2", "attributes", pyjson.O("capabilityType", "DATA_PROTECTION")),
			}
			return f, false, false
		},
		"sin host": func() (*falsa, bool, bool) {
			f := nuevaFalsa(false)
			f.host = nil
			return f, true, false
		},
		"plataforma distinta": func() (*falsa, bool, bool) {
			f := nuevaFalsa(true)
			f.extension = poner(f.extension, "MAC_OS", "attributes", "platform").(pyjson.Objeto)
			return f, true, false
		},
		"plataforma desconocida": func() (*falsa, bool, bool) {
			f := nuevaFalsa(false)
			f.host = poner(f.host, "TV_OS", "attributes", "platform").(pyjson.Objeto)
			return f, true, false
		},
		"dos App ID": func() (*falsa, bool, bool) {
			f := nuevaFalsa(true)
			f.extra = []any{pyjson.O("id", "w2", "attributes", pyjson.O("identifier", app.ID+".widgets", "platform", "UNIVERSAL"))}
			return f, true, false
		},
		"App ID parecidos": func() (*falsa, bool, bool) {
			f := nuevaFalsa(true)
			f.extra = []any{
				pyjson.O("id", "w2", "attributes", pyjson.O("identifier", app.ID+".widgets.otro", "platform", "UNIVERSAL")),
				pyjson.O("id", "w3"),
			}
			return f, true, false
		},
		"host sin platform": func() (*falsa, bool, bool) {
			f := nuevaFalsa(false)
			f.host = poner(f.host, quitar, "attributes", "platform").(pyjson.Objeto)
			return f, true, false
		},
	}
	if len(casos) != len(grabados) {
		t.Errorf("%d casos para %d grabados", len(casos), len(grabados))
	}
	for nombre, preparar := range casos {
		t.Run(nombre, func(t *testing.T) {
			g, hay := grabados[nombre]
			if !hay {
				t.Fatal("sin caso grabado")
			}
			f, escribir, push := preparar()
			var r pyjson.Objeto
			var obtenido string
			if err := Atrapar(func() { r = Registrar(f, app, escribir, grupo, push) }); err != nil {
				var e *Excepcion
				if !errors.As(err, &e) {
					t.Fatalf("error que no es una excepción: %v", err)
				}
				obtenido = e.Tipo + ": " + e.Mensaje
			} else {
				obtenido = texto(r)
			}
			if obtenido != g.R {
				t.Errorf("resultado\n%s\nquiero\n%s", obtenido, g.R)
			}
			escrituras := f.escrituras
			if escrituras == nil {
				escrituras = []any{}
			}
			if s := texto(escrituras); s != g.Escrituras {
				t.Errorf("escrituras\n%s\nquiero\n%s", s, g.Escrituras)
			}
			if !slices.Equal(f.lecturas, g.Lecturas) && (len(f.lecturas) > 0 || len(g.Lecturas) > 0) {
				t.Errorf("lecturas\n%q\nquiero\n%q", f.lecturas, g.Lecturas)
			}
		})
	}
}

func TestLaConsultaNoCreaIdentificadoresNiCapacidades(t *testing.T) {
	f := nuevaFalsa(false)
	r := registrar(t, f, false, false)
	falso(t, "registered", campo(r, "registered"))
	if len(f.escrituras) != 0 {
		t.Errorf("escrituras: %s", texto(f.escrituras))
	}
	falso(t, "groupAssociationVerified", campo(r, "groupAssociationVerified"))
}

func TestRegistraSoloElWidgetConPrefijoYPlataformaDelHost(t *testing.T) {
	f := nuevaFalsa(false)
	registrar(t, f, true, false)
	igual(t, "primera escritura", f.escrituras[0],
		`["bundleIds", {"identifier": "eu.sytue.rooms.widgets", "name": "Sytue Rooms Widgets", "platform": "UNIVERSAL", "seedId": "TEAM"}, null, null]`)
	tipos := make([]any, 0, len(f.escrituras)-1)
	for _, e := range f.escrituras[1:] {
		tipos = append(tipos, campo(e, 1, "capabilityType"))
	}
	igual(t, "capacidades", tipos, `["APP_GROUPS", "DATA_PROTECTION"]`)
	igual(t, "settings de la protección", campo(f.escrituras, -1, 1, "settings"), texto(Proteccion()))
}

func TestUnGETConUnicaOpcionSeleccionadaNoSeReescribeNiExigeEnabledOmitido(t *testing.T) {
	f := nuevaFalsa(false)
	registrar(t, f, true, false)
	ruta := []any{-1, "attributes", "settings", 0, "options", 0, "enabled"}
	igual(t, "la opción seleccionada llevaba enabled=True", campo(f.capacidades, ruta...), `true`)
	f.ponerCapacidad(quitar, ruta...)
	f.escrituras = nil
	for _, escribir := range []bool{false, true, true} {
		r := registrar(t, f, escribir, false)
		cierto(t, "registrationReady", campo(r, "registrationReady"))
		igual(t, "capabilities", campo(r, "capabilities"), `["APP_GROUPS", "DATA_PROTECTION"]`)
		falso(t, "groupAssociationVerified", campo(r, "groupAssociationVerified"))
		if len(f.escrituras) != 0 {
			t.Errorf("escribir=%v: escrituras %s", escribir, texto(f.escrituras))
		}
	}
	igual(t, "no cambiar el contrato POST/PATCH", campo(Proteccion(), 0, "options", 0, "enabled"), `true`)
}

func TestLaProteccionRechazaProyeccionesAmbiguasYBooleanosNoVerdaderos(t *testing.T) {
	completa := pyjson.O("key", "COMPLETE_PROTECTION")
	otra := pyjson.O("key", "PROTECTED_UNTIL_FIRST_USER_AUTH")
	opciones := make([]any, 0, 20)
	opciones = append(opciones,
		nil,
		[]any{},
		pyjson.Objeto{},
		"COMPLETE_PROTECTION",
		[]any{nil},
		[]any{otra},
		[]any{completa, otra},
		[]any{completa, completa},
		[]any{completa.Con("enabledByDefault", true)},
		[]any{completa.Con("name", "Complete Protection")},
		[]any{completa.Con("enabled", true), otra},
		[]any{completa.Con("enabled", true), completa.Con("enabled", false)},
	)
	for _, valor := range []any{false, nil, json.Number("0"), json.Number("1"), "true", "false", []any{}, pyjson.Objeto{}} {
		opciones = append(opciones, []any{completa.Con("enabled", valor)})
	}
	if len(opciones) != 20 {
		t.Errorf("se esperaban 20 proyecciones de opciones, hay %d", len(opciones))
	}
	for _, o := range opciones {
		capacidad := pyjson.O("attributes", pyjson.O("settings",
			[]any{pyjson.O("key", "DATA_PROTECTION_PERMISSION_LEVEL", "options", o)}))
		falso(t, "completa("+texto(o)+")", Completa(capacidad))
	}
	nivel := pyjson.O("key", "DATA_PROTECTION_PERMISSION_LEVEL", "options", []any{completa})
	for _, s := range []any{nil, false, pyjson.Objeto{}, "DATA_PROTECTION_PERMISSION_LEVEL", []any{nil}, []any{nivel, nivel}} {
		falso(t, "completa(settings "+texto(s)+")", Completa(pyjson.O("attributes", pyjson.O("settings", s))))
	}
}

func TestLaProteccionBooleanaExplicitaConservaAlternativasDesactivadas(t *testing.T) {
	cierto(t, "completa()", Completa(pyjson.O("attributes", pyjson.O("settings", []any{pyjson.O(
		"key", "DATA_PROTECTION_PERMISSION_LEVEL", "options", []any{
			pyjson.O("key", "COMPLETE_PROTECTION", "enabled", true),
			pyjson.O("key", "PROTECTED_UNTIL_FIRST_USER_AUTH", "enabled", false),
		})}))))
}

func TestElRegistroRileeCapacidadesSiElPOSTOmiteLosSettings(t *testing.T) {
	f := nuevaFalsa(false)
	f.escribir = func(tipo string, attrs, rels pyjson.Objeto, id string) (pyjson.Objeto, error) {
		respuesta := f.escribe(tipo, attrs, rels, id)
		if tipo == "bundleIdCapabilities" {
			return pyjson.O("data", pyjson.O("id", campo(respuesta, "data", "id"),
				"attributes", pyjson.O("capabilityType", campo(attrs, "capabilityType")))), nil
		}
		return respuesta, nil
	}
	r := registrar(t, f, true, false)
	cierto(t, "registrationReady", campo(r, "registrationReady"))
	igual(t, "capabilities", campo(r, "capabilities"), `["APP_GROUPS", "DATA_PROTECTION"]`)
	falso(t, "groupAssociationVerified", campo(r, "groupAssociationVerified"))
}

func TestUnGETSinProteccionNoSeDaPorBuenoAunqueElPOSTLaDevuelva(t *testing.T) {
	f := nuevaFalsa(false)
	f.listar = func(ruta string) ([]any, error) {
		if camino, _, _ := strings.Cut(ruta, "?"); strings.HasSuffix(camino, "/bundleIdCapabilities") {
			return []any{}, nil
		}
		return f.lista(ruta), nil
	}
	r := registrar(t, f, true, false)
	falso(t, "registrationReady", campo(r, "registrationReady"))
	igual(t, "capabilities", campo(r, "capabilities"), `[]`)
}

func TestElDiagnosticoDPNoExponeIdsNombresDescripcionesNiValoresExtra(t *testing.T) {
	f := nuevaFalsa(false)
	registrar(t, f, true, false)
	f.ponerCapacidad("ID_PRIVADO_NO_PUBLICAR", -1, "id")
	f.ponerCapacidad("NOMBRE_PRIVADO_NO_PUBLICAR", -1, "attributes", "name")
	f.ponerCapacidad("DESCRIPCION_PRIVADA_NO_PUBLICAR", -1, "attributes", "settings", 0, "description")
	f.ponerCapacidad("PERSONA_PRIVADA_NO_PUBLICAR", -1, "attributes", "settings", 0, "options", 0, "name")
	f.ponerCapacidad("OTRO_ID_PRIVADO_NO_PUBLICAR", -1, "attributes", "settings", 0, "options", 0, "id")
	r := registrar(t, f, false, false)
	d := campo(r, "dataProtectionDiagnostic")
	cierto(t, "present", campo(d, "present"))
	igual(t, "observedCapabilityTypes", campo(d, "observedCapabilityTypes"), `["APP_GROUPS", "DATA_PROTECTION"]`)
	opcion := campo(d, "settings", 0, "options", 0)
	igual(t, "opción", []any{campo(opcion, "key"), campo(opcion, "enabled"), campo(opcion, "enabledType")},
		`["COMPLETE_PROTECTION", true, "bool"]`)
	if v := texto(r); strings.Contains(v, "NO_PUBLICAR") {
		t.Errorf("el resultado publica datos privados: %s", v)
	}
}

func TestElDiagnosticoDPAcotaListasCadenasYMuestraTiposSinCoercion(t *testing.T) {
	opciones := make([]any, 0, 40)
	settings := make([]any, 0, 20)
	for range 20 {
		opciones = append(opciones, pyjson.O("key", "opcion@example.test", "enabled", "true"),
			pyjson.O("key", "COMPLETE_PROTECTION", "enabled", pyjson.O("NO_PUBLICAR", "SECRETO")))
	}
	for range 20 {
		settings = append(settings, pyjson.O("key", strings.Repeat("x", 200), "options", opciones))
	}
	capacidades := Capacidades{{"DATA_PROTECTION", pyjson.O("attributes", pyjson.O("settings", settings))}}
	d := DiagnosticoProteccion(capacidades)
	if s, _ := campo(d, "settings").([]any); len(s) != 8 {
		t.Errorf("settings sin acotar a 8: %d", len(s))
	}
	if o, _ := campo(d, "settings", 0, "options").([]any); len(o) != 8 {
		t.Errorf("options sin acotar a 8: %d", len(o))
	}
	igual(t, "clave del setting", campo(d, "settings", 0, "key"), `"<str>"`)
	igual(t, "clave de la opción", campo(d, "settings", 0, "options", 0, "key"), `"<str>"`)
	igual(t, "opción 0", []any{campo(d, "settings", 0, "options", 0, "enabled"), campo(d, "settings", 0, "options", 0, "enabledType")}, `["true", "str"]`)
	igual(t, "opción 1", []any{campo(d, "settings", 0, "options", 1, "enabled"), campo(d, "settings", 0, "options", 1, "enabledType")}, `["<dict>", "dict"]`)
	if v := texto(d); strings.Contains(v, "NO_PUBLICAR") {
		t.Errorf("el diagnóstico publica datos privados: %s", v)
	}
	falso(t, "diagnosticar no relaja Complete Protection", Completa(capacidades.Get("DATA_PROTECTION")))
}

func TestNoMutaHostPerfilesCertificadosNiAppGroups(t *testing.T) {
	f := nuevaFalsa(false)
	registrar(t, f, true, false)
	for _, e := range f.escrituras {
		if tipo := campo(e, 0); tipo != "bundleIds" && tipo != "bundleIdCapabilities" {
			t.Errorf("escritura de otro tipo: %s", texto(e))
		}
		if rels := campo(e, 2); rels != nil && campo(rels, "bundleId", "id") != "widget" {
			t.Errorf("escritura fuera del widget: %s", texto(e))
		}
	}
}

func TestUnaRespuestaParcialUsaElGETPersistidoYNoReescribeAlRepetir(t *testing.T) {
	f := nuevaFalsa(false)
	f.escribir = func(tipo string, attrs, rels pyjson.Objeto, id string) (pyjson.Objeto, error) {
		respuesta := copiar(f.escribe(tipo, attrs, rels, id)).(pyjson.Objeto)
		if tipo == "bundleIdCapabilities" {
			respuesta = poner(respuesta, quitar, "data", "attributes", "settings").(pyjson.Objeto)
		}
		return respuesta, nil
	}
	r := registrar(t, f, true, false)
	cierto(t, "registrationReady", campo(r, "registrationReady"))
	p := campo(r, "dataProtectionDiagnostic", "settings", 0)
	igual(t, "clave de la protección", campo(p, "key"), `"DATA_PROTECTION_PERMISSION_LEVEL"`)
	cierto(t, "opción activada", campo(p, "options", 0, "enabled"))
	var lecturas []string
	for _, l := range f.lecturas {
		if strings.Contains(l, "bundleIdCapabilities") {
			lecturas = append(lecturas, l)
		}
	}
	if len(lecturas) != 2 {
		t.Errorf("se esperaban 2 lecturas de capacidades: %q", lecturas)
	}
	for _, l := range lecturas {
		if _, consulta, _ := strings.Cut(l, "?"); consulta != "fields%5BbundleIdCapabilities%5D=capabilityType%2Csettings" {
			t.Errorf("fields[bundleIdCapabilities]: %s", l)
		}
	}
	f.escrituras = nil
	cierto(t, "repetido registrationReady", campo(registrar(t, f, true, false), "registrationReady"))
	if len(f.escrituras) != 0 {
		t.Errorf("escrituras al repetir: %s", texto(f.escrituras))
	}
}

func TestUnaRespuesta2xxNoSupleProteccionAusenteODesactivadaEnElGET(t *testing.T) {
	desactivada := []any{pyjson.O("key", "DATA_PROTECTION_PERMISSION_LEVEL", "options",
		[]any{pyjson.O("key", "COMPLETE_PROTECTION", "enabled", false)})}
	for i, settings := range []any{nil, desactivada} {
		f := nuevaFalsa(true)
		f.escribir = func(tipo string, attrs, rels pyjson.Objeto, id string) (pyjson.Objeto, error) {
			respuesta := copiar(f.escribe(tipo, attrs, rels, id)).(pyjson.Objeto)
			if tipo == "bundleIdCapabilities" {
				respuesta = poner(respuesta, quitar, "data", "attributes", "settings").(pyjson.Objeto)
				if campo(attrs, "capabilityType") == "DATA_PROTECTION" {
					f.ponerCapacidad(copiar(settings), -1, "attributes", "settings")
				}
			}
			return respuesta, nil
		}
		r := registrar(t, f, true, false)
		falso(t, "registrationReady", campo(r, "registrationReady"))
		igual(t, "capabilities", campo(r, "capabilities"), `["APP_GROUPS"]`)
		d := campo(r, "dataProtectionDiagnostic")
		if i == 0 {
			igual(t, "settingsType", campo(d, "settingsType"), `"NoneType"`)
		} else {
			igual(t, "settingsType", campo(d, "settingsType"), `"list"`)
			falso(t, "enabled", campo(d, "settings", 0, "options", 0, "enabled"))
		}
	}
}

func TestUnPATCHParcialRileeLaProteccionPersistida(t *testing.T) {
	f := nuevaFalsa(false)
	registrar(t, f, true, false)
	f.ponerCapacidad(nil, -1, "attributes", "settings")
	f.escrituras = nil
	f.escribir = func(tipo string, attrs, rels pyjson.Objeto, id string) (pyjson.Objeto, error) {
		respuesta := copiar(f.escribe(tipo, attrs, rels, id)).(pyjson.Objeto)
		return poner(respuesta, quitar, "data", "attributes", "settings").(pyjson.Objeto), nil
	}
	cierto(t, "registrationReady", campo(registrar(t, f, true, false), "registrationReady"))
	if len(f.escrituras) != 1 {
		t.Fatalf("se esperaba un único PATCH: %s", texto(f.escrituras))
	}
	igual(t, "id del PATCH", campo(f.escrituras, 0, 3), `"DATA_PROTECTION"`)
}

func TestUnGETPosteriorFallidoNoAcreditaLaEscritura(t *testing.T) {
	f := nuevaFalsa(false)
	f.listar = func(ruta string) ([]any, error) {
		if strings.Contains(ruta, "bundleIdCapabilities") && len(f.escrituras) > 0 {
			return nil, &appstore.ErrorHTTP{Codigo: 503, Metodo: "GET", Ruta: "/v1/bundleIds/widget/bundleIdCapabilities"}
		}
		return f.lista(ruta), nil
	}
	var e *appstore.ErrorHTTP
	if err := registrarError(f, true); !errors.As(err, &e) || !strings.Contains(err.Error(), "HTTP 503") {
		t.Errorf("GET posterior con 503: %v", err)
	}
}

func TestRepetirNoInvalidaCapacidadesYaCorrectas(t *testing.T) {
	f := nuevaFalsa(false)
	registrar(t, f, true, false)
	f.escrituras = nil
	// Apple añade metadatos descriptivos y opciones desactivadas a las respuestas GET.
	f.ponerCapacidad("Data Protection", -1, "attributes", "settings", 0, "name")
	opciones := campo(f.capacidades, -1, "attributes", "settings", 0, "options").([]any)
	f.ponerCapacidad(append(opciones, pyjson.O("key", "PROTECTED_UNTIL_FIRST_USER_AUTH", "enabled", false)),
		-1, "attributes", "settings", 0, "options")
	registrar(t, f, true, false)
	if len(f.escrituras) != 0 {
		t.Errorf("escrituras: %s", texto(f.escrituras))
	}
}

func TestSiFaltaElHostNoSeCreaNiSeTocaSuCuenta(t *testing.T) {
	f := nuevaFalsa(false)
	f.host = nil
	excepcion(t, "sin host", registrarError(f, true), ErrRuntime, "falta el App ID del host")
	if len(f.escrituras) != 0 {
		t.Errorf("escrituras: %s", texto(f.escrituras))
	}
}

func TestUnaPlataformaIncompatibleNoSeModifica(t *testing.T) {
	f := nuevaFalsa(true)
	f.extension = poner(f.extension, "MAC_OS", "attributes", "platform").(pyjson.Objeto)
	excepcion(t, "plataforma distinta", registrarError(f, true), ErrRuntime, "plataforma distinta")
	if len(f.escrituras) != 0 {
		t.Errorf("escrituras: %s", texto(f.escrituras))
	}
}

func TestMacSoloHabilitaAppGroups(t *testing.T) {
	f := nuevaFalsa(false)
	f.host = poner(f.host, "MAC_OS", "attributes", "platform").(pyjson.Objeto)
	r := registrar(t, f, true, false)
	igual(t, "capabilities", campo(r, "capabilities"), `["APP_GROUPS"]`)
	cierto(t, "profileRequired", campo(r, "profileRequired"))
}

// SYTUE_DESPERTAR_APPLE: Push Notifications en el App ID del host, no en la extensión.

func TestPushRegistrarActivaPushSoloEnElHostYSinSettings(t *testing.T) {
	f := nuevaFalsa(false)
	r := registrar(t, f, true, true)
	push := []any{}
	for _, e := range f.escrituras {
		if campo(e, 0) == "bundleIdCapabilities" && campo(e, 1, "capabilityType") == "PUSH_NOTIFICATIONS" {
			push = append(push, e)
		}
	}
	igual(t, "escritura de Push", push,
		`[["bundleIdCapabilities", {"capabilityType": "PUSH_NOTIFICATIONS"}, {"bundleId": {"type": "bundleIds", "id": "host"}}, null]]`)
	for _, c := range f.capacidades {
		if campo(c, "attributes", "capabilityType") == "PUSH_NOTIFICATIONS" {
			t.Errorf("Push activado en la extensión: %s", texto(f.capacidades))
		}
	}
	igual(t, "hostCapabilities", campo(r, "hostCapabilities"), `["PUSH_NOTIFICATIONS"]`)
	igual(t, "hostRequiredCapabilities", campo(r, "hostRequiredCapabilities"), `["PUSH_NOTIFICATIONS"]`)
	cierto(t, "registrationReady", campo(r, "registrationReady"))
}

func TestPushYaActivoNoSeToca(t *testing.T) {
	f := nuevaFalsa(false)
	registrar(t, f, true, true)
	f.escrituras = nil
	for _, escribir := range []bool{false, true} {
		cierto(t, "registrationReady", campo(registrar(t, f, escribir, true), "registrationReady"))
		if len(f.escrituras) != 0 {
			t.Errorf("escribir=%v: escrituras %s", escribir, texto(f.escrituras))
		}
	}
}

func TestPushLaConsultaDiceQueFaltaPushSinEscribir(t *testing.T) {
	f := nuevaFalsa(false)
	registrar(t, f, true, false)
	f.escrituras = nil
	r := registrar(t, f, false, true)
	if len(f.escrituras) != 0 {
		t.Errorf("escrituras: %s", texto(f.escrituras))
	}
	igual(t, "capabilities", campo(r, "capabilities"), `["APP_GROUPS", "DATA_PROTECTION"]`)
	igual(t, "hostCapabilities", campo(r, "hostCapabilities"), `[]`)
	igual(t, "hostRequiredCapabilities", campo(r, "hostRequiredCapabilities"), `["PUSH_NOTIFICATIONS"]`)
	falso(t, "sin Push en el host el despertar no firma", campo(r, "registrationReady"))
}

func TestPushQueElGETNoAcreditaNoDaVerde(t *testing.T) {
	f := nuevaFalsa(false)
	f.escribir = func(tipo string, attrs, rels pyjson.Objeto, id string) (pyjson.Objeto, error) {
		respuesta := f.escribe(tipo, attrs, rels, id)
		if rels != nil && campo(rels, "bundleId", "id") == "host" {
			f.capacidadesHost = nil
		}
		return respuesta, nil
	}
	r := registrar(t, f, true, true)
	igual(t, "hostCapabilities", campo(r, "hostCapabilities"), `[]`)
	falso(t, "registrationReady", campo(r, "registrationReady"))
}

func TestPushUnHostSoloMacNoPidePush(t *testing.T) {
	f := nuevaFalsa(false)
	f.host = poner(f.host, "MAC_OS", "attributes", "platform").(pyjson.Objeto)
	r := registrar(t, f, true, true)
	igual(t, "hostRequiredCapabilities", campo(r, "hostRequiredCapabilities"), `[]`)
	for _, e := range f.escrituras {
		if rels := campo(e, 2); rels != nil && campo(rels, "bundleId", "id") != "widget" {
			t.Errorf("escritura fuera del widget: %s", texto(e))
		}
	}
}

// Un dato de Apple con otra forma corta con la excepción que cortaba el guion:
// la extensión que vuelve del POST sin `data` es el KeyError que el operador
// ve por app.
func TestUnPOSTSinDataEsUnKeyError(t *testing.T) {
	f := nuevaFalsa(false)
	f.escribir = func(string, pyjson.Objeto, pyjson.Objeto, string) (pyjson.Objeto, error) {
		return pyjson.O("errors", []any{}), nil
	}
	excepcion(t, "sin data", registrarError(f, true), ErrClave, "'data'")
}
