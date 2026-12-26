// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// Auditoría y notas de App Store Connect contra una API simulada, sin red ni
// credenciales reales. apiPrueba responde la auditoría solo con GET y, con
// notas, deja escribir únicamente las notas de revisión tras el preflight
// global; apiEscribible simula la disponibilidad por territorios. privado es
// un dato que nunca debe salir por stdout ni stderr.

const privado = "dato-del-revisor-no-imprimir"

type apiPrueba struct {
	t     *testing.T
	rutas []string
	datos map[string]any // ruta base → data; nil es la respuesta None del 404 tolerado

	// Solo en el modo notas.
	notas        bool
	escrituras   []string
	confirmar    bool
	total        int
	ficha        map[string]any
	antesDeLista func(n int) error
	listas       int
}

func nuevaAPIPrueba(t *testing.T, p *programa) *apiPrueba {
	a := &apiPrueba{t: t, datos: map[string]any{}}
	set := func(ruta, valor string) { a.datos[ruta] = j(t, valor) }
	app := jm(t, `{"attributes": {"name": "Sytue Rooms", "primaryLocale": "es-ES", "contentRightsDeclaration": "DOES_NOT_USE_THIRD_PARTY_CONTENT"}}`)
	app["attributes"].(map[string]any)["bundleId"] = p.bundleDe("rooms")
	a.datos["/v1/apps/app"] = app
	set("/v1/reviewSubmissions", `[]`)
	set("/v1/apps/app/appInfos", `[{"id": "info", "attributes": {"appStoreState": "PREPARE_FOR_SUBMISSION"}}]`)
	set("/v1/appInfos/info/appInfoLocalizations", `[{"id": "loc", "attributes": {"locale": "es-ES", "name": "`+privado+`", "privacyPolicyUrl": "`+privado+`"}}]`)
	set("/v1/appInfos/info/primaryCategory", `{"id": "PRODUCTIVITY"}`)
	set("/v1/appInfos/info/ageRatingDeclaration", `{"id": "age"}`)
	set("/v1/appPriceSchedules/app/manualPrices", `[{"id": "price"}]`)
	set("/v1/apps/app/appAvailabilityV2", `{"id": "available"}`)
	set("/v1/apps/app/appStoreVersions", `[{"id": "old", "attributes": {"versionString": "3.12.10", "appStoreState": "REJECTED", "copyright": "`+privado+`"}}]`)
	set("/v1/appStoreVersions/old/appStoreVersionLocalizations", `[{"id": "version-loc", "attributes": {"locale": "es-ES", "description": "`+privado+`", "keywords": "`+privado+`", "supportUrl": "`+privado+`"}}]`)
	juegos := make([]any, 0, len(capturas))
	for _, c := range capturas {
		juegos = append(juegos, map[string]any{"id": c.tipo, "attributes": map[string]any{"screenshotDisplayType": c.tipo}})
		set("/v1/appScreenshotSets/"+c.tipo+"/appScreenshots", `[{"attributes": {"assetDeliveryState": {"state": "COMPLETE"}}}]`)
	}
	a.datos["/v1/appStoreVersionLocalizations/version-loc/appScreenshotSets"] = juegos
	a.datos["/v1/appStoreVersions/old/appStoreReviewDetail"] = detalleRevision("")
	return a
}

// detalleRevision es un detalle completo, con todos sus campos privados.
func detalleRevision(id string) map[string]any {
	attrs := map[string]any{"demoAccountRequired": true, "notes": privado}
	for _, d := range datosRevision {
		attrs[d.campo] = privado
	}
	r := map[string]any{"attributes": attrs}
	if id != "" {
		r["id"] = id
	}
	return r
}

func (a *apiPrueba) Pedir(metodo, ruta string, cuerpo any, _ ...int) (map[string]any, error) {
	if metodo != http.MethodGet || cuerpo != nil {
		a.t.Fatalf("la auditoría intentó escribir: %s %s", metodo, ruta)
	}
	a.rutas = append(a.rutas, ruta)
	b := base(ruta)
	if strings.HasPrefix(b, "/v1/appStoreVersions/") && strings.HasSuffix(b, "/build") && strings.Contains(ruta, "include=") {
		return nil, errAPI("HTTP 400: The parameter 'include' can not be used with this request")
	}
	datos, hay := a.datos[b]
	if !hay {
		a.t.Fatalf("ruta sin datos: %s", b)
	}
	datos = copia(a.t, datos)
	// Apple omite el enlace de versión si sólo se pide el campo; include es
	// necesario para identificar qué versión originó un rechazo pendiente.
	if strings.HasPrefix(b, "/v1/reviewSubmissions/") && strings.HasSuffix(b, "/items") && !strings.Contains(ruta, "include=appStoreVersion") {
		for _, item := range objetos(datos) {
			delete(item, "relationships")
		}
	}
	if datos == nil {
		return nil, nil //nolint:nilnil // el None de Python: así responde el cliente a un 404 tolerado.
	}
	return map[string]any{"data": datos}, nil
}

func (a *apiPrueba) Lista(ruta string) ([]map[string]any, error) {
	a.listas++
	if a.antesDeLista != nil {
		if err := a.antesDeLista(a.listas); err != nil {
			return nil, err
		}
	}
	r, err := a.Pedir(http.MethodGet, ruta, nil)
	if err != nil {
		return nil, err
	}
	datos := objetos(k(r, "data"))
	if a.notas && strings.HasSuffix(base(ruta), "/appStoreVersions") {
		plataforma := consulta(a.t, ruta).Get("filter[platform]")
		return slices.DeleteFunc(datos, func(v map[string]any) bool { return ks(v, "attributes", "platform") != plataforma }), nil
	}
	return datos, nil
}

func (a *apiPrueba) Escribir(tipo string, attrs, rels pyjson.Objeto, id, ruta string) (map[string]any, error) {
	if !a.notas || tipo != "appStoreReviewDetails" || len(attrs) != 1 || attrs[0].Clave != "notes" || id == "" || rels != nil || ruta != "" {
		a.t.Fatalf("escribió %s %s %s %s", tipo, id, texto(attrs), texto(rels))
	}
	revisadas := map[string]bool{}
	for _, r := range a.rutas {
		if strings.Contains(r, "/appStoreReviewDetail") {
			revisadas[base(r)] = true
		}
	}
	if len(revisadas) != a.total {
		a.t.Fatalf("se escribió antes del preflight global (%d de %d)", len(revisadas), a.total)
	}
	a.escrituras = append(a.escrituras, id)
	for _, d := range a.datos {
		if m, ok := d.(map[string]any); ok && m["id"] == id {
			notas := privado
			if a.confirmar {
				notas, _ = attrs[0].Valor.(string)
			}
			m["attributes"].(map[string]any)["notes"] = notas
			return map[string]any{"data": copia(a.t, m)}, nil
		}
	}
	a.t.Fatal("se escribe otro detalle")
	return nil, errAPI("inalcanzable")
}

// nuevaAPINotas es la API del modo notas: dos versiones por plataforma (la
// 3.14.0, la del destino, y una 3.14.1 nueva) con su detalle de revisión.
func nuevaAPINotas(t *testing.T, p *programa, apps, plataformas []string) *apiPrueba {
	a := nuevaAPIPrueba(t, p)
	a.notas, a.confirmar, a.total = true, true, len(apps)*len(plataformas)
	a.ficha = jm(t, `{"revision": {"notas": "común", "notas_por_plataforma": {"MAC_OS": "listener local"}}, "apps": {}}`)
	for _, app := range apps {
		ident := app + "-app"
		a.ficha["apps"].(map[string]any)[app] = map[string]any{"id": ident, "notas": "detalle de " + app}
		a.datos["/v1/apps/"+ident] = map[string]any{"attributes": map[string]any{"bundleId": p.bundleDe(app)}}
		vs := make([]any, 0, 2*len(plataformas))
		for _, pl := range plataformas {
			vid := app + "-" + pl
			vs = append(vs,
				map[string]any{"id": "nueva-" + vid, "attributes": map[string]any{"versionString": "3.14.1", "platform": pl, "appStoreState": "PREPARE_FOR_SUBMISSION"}},
				map[string]any{"id": vid, "attributes": map[string]any{"versionString": "3.14.0", "platform": pl, "appStoreState": "PREPARE_FOR_SUBMISSION"}})
			a.datos["/v1/appStoreVersions/"+vid+"/appStoreReviewDetail"] = detalleRevision("rd-" + vid)
		}
		a.datos["/v1/apps/"+ident+"/appStoreVersions"] = vs
	}
	return a
}

// resultadoNotas es lo observado en el modo notas.
type resultadoNotas struct {
	codigo   int
	out, err string
}

func (r resultadoNotas) sinPrivado(t *testing.T) {
	t.Helper()
	if strings.Contains(r.out+r.err, privado) {
		t.Fatalf("el modo notas imprimió un dato privado\n%s%s", r.out, r.err)
	}
}

// ejecutarNotas corre el modo notas; leer un dato privado del entorno es un fallo.
func ejecutarNotas(t *testing.T, p *programa, s *salidas, a *apiPrueba, apps, plataformas []string) resultadoNotas {
	t.Helper()
	codigo := p.actualizarNotas(a, apps, a.ficha, plataformas, "3.14.0")
	return resultadoNotas{codigo, s.out.String(), s.err.String()}
}

func pruebaNotas(t *testing.T) (*programa, *salidas) {
	t.Helper()
	return nuevaPrueba(t, nil, "APPSTORE_CONTACTO_", "APPSTORE_DEMO_")
}

// --- Notas de revisión -------------------------------------------------------

func notasDe(t *testing.T, ficha, datos, plataforma string) (string, *excepcion) {
	t.Helper()
	var r string
	e := atraparPrueba(func() { r = notasRevision(jm(t, ficha), jm(t, datos), plataforma) })
	return r, e
}

func TestNotasMacNoContaminaIOSYConservaLasDeLaApp(t *testing.T) {
	ficha := `{"revision": {"notas": "común", "notas_por_plataforma": {"MAC_OS": "listener local"}}}`
	ios, _ := notasDe(t, ficha, `{"notas": "detalle de la app"}`, "IOS")
	mac, _ := notasDe(t, ficha, `{"notas": "detalle de la app"}`, "MAC_OS")
	if ios != "común\n\ndetalle de la app" || mac != "común\n\ndetalle de la app\n\nlistener local" {
		t.Fatalf("notas IOS %q y MAC_OS %q", ios, mac)
	}
}

func TestNotas4000IncluyeElAnexoYLosSeparadores(t *testing.T) {
	ficha := `{"revision": {"notas": "` + strings.Repeat("x", 3995) + `", "notas_por_plataforma": {"MAC_OS": "mac"}}}`
	mac, _ := notasDe(t, ficha, `{}`, "MAC_OS")
	if len(mac) != 4000 {
		t.Fatalf("las notas de MAC_OS miden %d, no 4000", len(mac))
	}
	ficha = strings.Replace(ficha, `"MAC_OS": "mac"`, `"MAC_OS": "macx"`, 1)
	_, e := notasDe(t, ficha, `{}`, "MAC_OS")
	lanza(t, e, "MAC_OS.*4000")
	if ios, _ := notasDe(t, ficha, `{}`, "IOS"); len(ios) != 3995 {
		t.Fatalf("las notas de IOS miden %d, no 3995", len(ios))
	}
}

func TestNotasConservanElFormatoAnteriorSinAnexos(t *testing.T) {
	if r, _ := notasDe(t, `{"revision": {"notas": " común "}}`, `{"notas": " app "}`, "IOS"); r != "común\n\napp" {
		t.Fatalf("notas %q", r)
	}
}

func TestNotasRechazanPlataformaOTextoMalConfigurados(t *testing.T) {
	for nombre, porPlataforma := range map[string]string{
		"ANDROID": `{"ANDROID": "otro"}`, "None": `{"MAC_OS": null}`, "cadena": `"mac"`,
	} {
		t.Run(nombre, func(t *testing.T) {
			_, e := notasDe(t, `{"revision": {"notas": "común", "notas_por_plataforma": `+porPlataforma+`}}`, `{}`, "MAC_OS")
			lanza(t, e, "")
		})
	}
}

func TestNotasLimiteUTF8DelAnexoMacNoEsSoloNumeroDeCaracteres(t *testing.T) {
	ficha := `{"revision": {"notas": "` + strings.Repeat("ñ", 2000) + `"}}`
	if r, _ := notasDe(t, ficha, `{}`, "MAC_OS"); len(r) != 4000 {
		t.Fatalf("%d bytes, no 4000", len(r))
	}
	_, e := notasDe(t, `{"revision": {"notas": "`+strings.Repeat("ñ", 2001)+`"}}`, `{}`, "MAC_OS")
	lanza(t, e, "MAC_OS.*4000")
}

// --- Solo notas ----------------------------------------------------------------

func TestNotas10DestinosExactosSinTocarCredencialesBuildsORevisiones(t *testing.T) {
	p, s := pruebaNotas(t)
	apps := p.lasDeLaTienda()
	a := nuevaAPINotas(t, p, apps, []string{"IOS", "MAC_OS"})
	r := ejecutarNotas(t, p, s, a, apps, []string{"IOS", "MAC_OS"})
	r.sinPrivado(t)
	if r.codigo != 0 {
		t.Fatalf("código %d\n%s", r.codigo, r.err)
	}
	if len(a.escrituras) != 10 {
		t.Fatalf("%d escrituras, no 10", len(a.escrituras))
	}
	lineas := strings.Split(strings.TrimRight(r.out, "\n"), "\n")
	if len(lineas) != 10 {
		t.Fatalf("%d líneas de resumen, no 10", len(lineas))
	}
	for _, l := range lineas {
		var x struct {
			NotesEqual  bool   `json:"notes_equal"`  //nolint:tagliatelle // el resumen es el del guion.
			NotesSHA256 string `json:"notes_sha256"` //nolint:tagliatelle // el resumen es el del guion.
		}
		if err := json.Unmarshal([]byte(l), &x); err != nil {
			t.Fatal(err)
		}
		if !x.NotesEqual || len(x.NotesSHA256) != 64 {
			t.Fatalf("resumen sin confirmar: %s", l)
		}
	}
	for _, e := range a.escrituras {
		if strings.Contains(e, "nueva-") {
			t.Fatalf("escribió en la versión nueva: %v", e)
		}
	}
	for _, ruta := range a.rutas {
		if strings.Contains(ruta, "/build") || strings.Contains(ruta, "reviewSubmissions") {
			t.Fatalf("pidió %s", ruta)
		}
		if strings.Contains(ruta, "/appStoreReviewDetail") && !strings.Contains(ruta, "fields[appStoreReviewDetails]=notes") {
			t.Fatalf("leyó el detalle de revisión entero: %s", ruta)
		}
	}
	detalles := 0
	for _, d := range a.datos {
		m, ok := d.(map[string]any)
		if !ok || !strings.HasPrefix(fmt.Sprint(m["id"]), "rd-") {
			continue
		}
		detalles++
		attrs := m["attributes"].(map[string]any)
		if attrs["demoAccountRequired"] != true {
			t.Fatalf("cambió demoAccountRequired: %v", attrs)
		}
		for _, c := range datosRevision {
			if attrs[c.campo] != privado {
				t.Fatalf("cambió el campo %s: %v", c.campo, attrs)
			}
		}
	}
	if detalles == 0 {
		t.Fatal("no hay detalles de revisión que comprobar")
	}
}

func TestNotasPlataformaSeleccionadaYSinGuardaDeSubmission(t *testing.T) {
	p, s := pruebaNotas(t)
	a := nuevaAPINotas(t, p, []string{"rooms"}, []string{"IOS"})
	a.datos["/v1/reviewSubmissions"] = j(t, `[{"attributes": {"state": "UNRESOLVED_ISSUES"}}]`)
	r := ejecutarNotas(t, p, s, a, []string{"rooms"}, []string{"IOS"})
	r.sinPrivado(t)
	if r.codigo != 0 {
		t.Fatalf("código %d\n%s", r.codigo, r.err)
	}
	if !reflect.DeepEqual(a.escrituras, []string{"rd-rooms-IOS"}) {
		t.Fatalf("escrituras %v, no [rd-rooms-IOS]", a.escrituras)
	}
}

func TestNotasPreflightGlobalFallaSinVersionDetalleOEstadoEditable(t *testing.T) {
	for _, fallo := range []string{"version", "ambigua", "detalle", "estado"} {
		t.Run(fallo, func(t *testing.T) {
			p, s := pruebaNotas(t)
			apps := p.lasDeLaTienda()
			a := nuevaAPINotas(t, p, apps, []string{"IOS", "MAC_OS"})
			ultima := apps[len(apps)-1]
			ruta := "/v1/apps/" + ultima + "-app/appStoreVersions"
			vs := a.datos[ruta].([]any)
			mac := func() map[string]any {
				for _, v := range vs {
					if v.(map[string]any)["id"] == ultima+"-MAC_OS" {
						return v.(map[string]any)
					}
				}
				t.Fatal("sin versión de MAC_OS")
				return nil
			}
			switch fallo {
			case "version":
				a.datos[ruta] = slices.DeleteFunc(slices.Clone(vs), func(v any) bool { return ks(v, "attributes", "platform") == "MAC_OS" })
			case "ambigua":
				a.datos[ruta] = append(vs, copia(t, mac()))
			case "detalle":
				a.datos["/v1/appStoreVersions/"+ultima+"-MAC_OS/appStoreReviewDetail"] = nil
			default:
				mac()["attributes"].(map[string]any)["appStoreState"] = "IN_REVIEW"
			}
			r := ejecutarNotas(t, p, s, a, apps, []string{"IOS", "MAC_OS"})
			r.sinPrivado(t)
			if r.codigo != 1 || len(a.escrituras) != 0 {
				t.Fatalf("código %d y escrituras %v; se esperaba 1 y ninguna", r.codigo, a.escrituras)
			}
		})
	}
}

func TestNotasYaIgualesNoSeReescriben(t *testing.T) {
	p, s := pruebaNotas(t)
	a := nuevaAPINotas(t, p, []string{"rooms"}, []string{"MAC_OS"})
	esperado := notasRevision(a.ficha, km(a.ficha, "apps", "rooms"), "MAC_OS")
	a.datos["/v1/appStoreVersions/rooms-MAC_OS/appStoreReviewDetail"].(map[string]any)["attributes"].(map[string]any)["notes"] = esperado
	r := ejecutarNotas(t, p, s, a, []string{"rooms"}, []string{"MAC_OS"})
	r.sinPrivado(t)
	var x struct {
		Changed    *bool `json:"changed"`
		NotesEqual bool  `json:"notes_equal"` //nolint:tagliatelle // el resumen es el del guion.
	}
	if err := json.Unmarshal([]byte(r.out), &x); err != nil {
		t.Fatalf("resumen ilegible: %v\n%s", err, r.out)
	}
	if r.codigo != 0 || len(a.escrituras) != 0 || x.Changed == nil || *x.Changed || !x.NotesEqual {
		t.Fatalf("código %d, escrituras %v, resumen %s", r.codigo, a.escrituras, r.out)
	}
}

func TestNotasRecompruebaEstadoDestinoYSaneaErroresAntesDelPatch(t *testing.T) {
	for _, fallo := range []string{"estado", "version_id", "detalle_id", "error"} {
		t.Run(fallo, func(t *testing.T) {
			p, s := pruebaNotas(t)
			a := nuevaAPINotas(t, p, []string{"rooms"}, []string{"IOS"})
			a.antesDeLista = func(n int) error {
				if n != 2 {
					return nil
				}
				v := a.datos["/v1/apps/rooms-app/appStoreVersions"].([]any)[1].(map[string]any)
				switch fallo {
				case "estado":
					v["attributes"].(map[string]any)["appStoreState"] = "WAITING_FOR_REVIEW"
				case "version_id":
					v["id"] = "otro-id"
					a.datos["/v1/appStoreVersions/otro-id/appStoreReviewDetail"] = map[string]any{"id": "otro-detalle"}
				case "detalle_id":
					a.datos["/v1/appStoreVersions/rooms-IOS/appStoreReviewDetail"].(map[string]any)["id"] = "otro-detalle"
				default:
					return errAPI(privado)
				}
				return nil
			}
			r := ejecutarNotas(t, p, s, a, []string{"rooms"}, []string{"IOS"})
			r.sinPrivado(t)
			if r.codigo != 1 || len(a.escrituras) != 0 {
				t.Fatalf("código %d y escrituras %v; se esperaba 1 y ninguna", r.codigo, a.escrituras)
			}
		})
	}
}

func TestNotasReadbackNoConfirmadoEsRojoSinVolcarNotas(t *testing.T) {
	p, s := pruebaNotas(t)
	a := nuevaAPINotas(t, p, []string{"rooms"}, []string{"IOS"})
	a.confirmar = false
	r := ejecutarNotas(t, p, s, a, []string{"rooms"}, []string{"IOS"})
	r.sinPrivado(t)
	var x struct {
		NotesEqual *bool `json:"notes_equal"` //nolint:tagliatelle // el resumen es el del guion.
	}
	if err := json.Unmarshal([]byte(r.out), &x); err != nil {
		t.Fatalf("resumen ilegible: %v\n%s", err, r.out)
	}
	if r.codigo != 1 || x.NotesEqual == nil || *x.NotesEqual {
		t.Fatalf("código %d y resumen %s; se esperaba 1 y notes_equal=false", r.codigo, r.out)
	}
}

func TestNotasRequiereVersionAntesDeCredenciales(t *testing.T) {
	p, s := nuevaPrueba(t, nil)
	if codigo := p.correr([]string{"--notas", "rooms"}); codigo != 2 || !strings.Contains(s.err.String(), "notas requiere --version") {
		t.Fatalf("código %d, stderr %q", codigo, s.err.String())
	}
}

// --- Auditoría de preparación --------------------------------------------------

type sondeo struct {
	lineas []map[string]any
	rutas  []string
	error  *excepcion
}

// sondearPreparacion corre la auditoría con la API ajustada y comprueba que no
// se filtró nada privado.
func sondearPreparacion(t *testing.T, ajuste func(*apiPrueba), plataformas ...string) sondeo {
	t.Helper()
	p, s := nuevaPrueba(t, nil)
	a := nuevaAPIPrueba(t, p)
	if ajuste != nil {
		ajuste(a)
	}
	e := atraparPrueba(func() {
		p.preparacion(a, "rooms", map[string]any{"apps": map[string]any{"rooms": map[string]any{"id": "app"}}}, plataformas, "3.13.5")
	})
	if strings.Contains(s.out.String(), privado) {
		t.Fatal("la auditoría imprimió un dato privado")
	}
	r := sondeo{rutas: a.rutas, error: e}
	if e == nil {
		for _, l := range strings.Split(strings.TrimRight(s.out.String(), "\n"), "\n") {
			var m map[string]any
			if err := json.Unmarshal([]byte(l), &m); err != nil {
				t.Fatalf("línea ilegible %q: %v", l, err)
			}
			r.lineas = append(r.lineas, m)
		}
	}
	return r
}

func mapa(t *testing.T, v any, clave string) map[string]any {
	t.Helper()
	m, ok := v.(map[string]any)[clave].(map[string]any)
	if !ok {
		t.Fatalf("falta %s en %v", clave, v)
	}
	return m
}

func todos(m map[string]any, valor bool) bool {
	for _, v := range m {
		if (v != nil && v != false && v != "" && v != 0.0) != valor {
			return false
		}
	}
	return true
}

func TestPreparacionReutilizaSinCrearVersionYNoExponeDatos(t *testing.T) {
	r := sondearPreparacion(t, nil, "IOS", "MAC_OS")
	if r.error != nil || len(r.lineas) != 2 {
		t.Fatalf("auditoría: %v, %d líneas", r.error, len(r.lineas))
	}
	ios, mac := r.lineas[0], r.lineas[1]
	if ios["sourceVersion"] != "3.12.10" || ios["targetVersionExists"] != false ||
		ios["canonicalScreenshotsComplete"] != true || mac["canonicalScreenshotsComplete"] != true {
		t.Fatalf("auditoría inesperada: %v / %v", ios, mac)
	}
	if !todos(mapa(t, ios, "reviewDetails"), true) {
		t.Fatalf("faltan datos de revisión: %v", ios["reviewDetails"])
	}
	if ios["privacyLabels"] != "CHECK_IN_APP_STORE_CONNECT" || mapa(t, ios, "common")["ageRating"] != true {
		t.Fatalf("privacyLabels o ageRating inesperados: %v", ios)
	}
}

func TestPreparacionDistingueRechazoPendienteYBuildAntiguoSinDatosPrivados(t *testing.T) {
	r := sondearPreparacion(t, func(a *apiPrueba) {
		a.datos["/v1/reviewSubmissions"] = j(t, `[{"id": "submission", "attributes": {"state": "UNRESOLVED_ISSUES", "userEmail": "`+privado+`"}}]`)
		a.datos["/v1/reviewSubmissions/submission/items"] = j(t, `[{"id": "item", "attributes": {"state": "REJECTED", "privateFeedback": "`+privado+`"}, "relationships": {"appStoreVersion": {"data": {"id": "old"}}}}]`)
		a.datos["/v1/appStoreVersions/old/build"] = j(t, `{"id": "build", "attributes": {"version": "12", "processingState": "VALID"}}`)
		a.datos["/v1/builds/build/preReleaseVersion"] = j(t, `{"attributes": {"version": "3.12.10", "private": "`+privado+`"}}`)
	}, "IOS")
	if r.error != nil {
		t.Fatal(r.error.repr())
	}
	datos := r.lineas[0]
	revision := datos["reviewSubmissions"].([]any)[0].(map[string]any)
	if revision["state"] != "UNRESOLVED_ISSUES" {
		t.Fatalf("estado %v", revision["state"])
	}
	esperado := []any{map[string]any{"state": "REJECTED", "version": "3.12.10", "versionState": "REJECTED", "build": "12", "buildState": "VALID", "buildVersion": "3.12.10"}}
	if !reflect.DeepEqual(revision["items"], esperado) {
		t.Fatalf("items %v, no %v", revision["items"], esperado)
	}
	if datos["reviewFeedback"] != "CHECK_IN_APP_STORE_CONNECT" {
		t.Fatalf("reviewFeedback %v", datos["reviewFeedback"])
	}
	for _, ruta := range r.rutas {
		if strings.Contains(ruta, "submittedByActor") || strings.Contains(ruta, "lastUpdatedByActor") {
			t.Fatalf("pidió quién lo envió: %s", ruta)
		}
	}
	if !slices.Contains(r.rutas, "/v1/builds/build/preReleaseVersion?fields[preReleaseVersions]=version,platform") {
		t.Fatalf("no pidió la versión del build con sus campos: %v", r.rutas)
	}
}

func TestPreparacionReviewSinBuildOConItemNoVersionNoSeInventa(t *testing.T) {
	r := sondearPreparacion(t, func(a *apiPrueba) {
		a.datos["/v1/reviewSubmissions"] = j(t, `[{"id": "submission", "attributes": {"state": "WAITING_FOR_REVIEW"}}]`)
		a.datos["/v1/reviewSubmissions/submission/items"] = j(t, `[{"attributes": {"state": "ACCEPTED"}, "relationships": {"appStoreVersion": {"data": {"id": "old"}}}}, {"attributes": {"state": "READY_FOR_REVIEW"}}]`)
		a.datos["/v1/appStoreVersions/old/build"] = nil
	}, "IOS")
	if r.error != nil {
		t.Fatal(r.error.repr())
	}
	items := r.lineas[0]["reviewSubmissions"].([]any)[0].(map[string]any)["items"].([]any)
	primero := items[0].(map[string]any)
	if v, ok := primero["build"]; !ok || v != nil {
		t.Fatalf("build inventado: %v", primero)
	}
	if v, ok := primero["buildVersion"]; !ok || v != nil {
		t.Fatalf("buildVersion inventado: %v", primero)
	}
	if !reflect.DeepEqual(items[1], map[string]any{"state": "READY_FOR_REVIEW"}) {
		t.Fatalf("segundo item %v", items[1])
	}
}

func TestPreparacionCapturaEnProcesoNoEsLista(t *testing.T) {
	r := sondearPreparacion(t, func(a *apiPrueba) {
		a.datos["/v1/appScreenshotSets/APP_IPHONE_61/appScreenshots"] = j(t, `[{"attributes": {"assetDeliveryState": {"state": "UPLOAD_COMPLETE"}}}]`)
	}, "IOS", "MAC_OS")
	if r.error != nil {
		t.Fatal(r.error.repr())
	}
	if r.lineas[0]["canonicalScreenshotsComplete"] != false || r.lineas[1]["canonicalScreenshotsComplete"] != true {
		t.Fatalf("capturas: IOS %v, MAC_OS %v", r.lineas[0]["canonicalScreenshotsComplete"], r.lineas[1]["canonicalScreenshotsComplete"])
	}
}

func TestPreparacionSinInfoVersionPrecioODisponibilidad(t *testing.T) {
	r := sondearPreparacion(t, func(a *apiPrueba) {
		a.datos["/v1/apps/app/appInfos"] = []any{}
		a.datos["/v1/apps/app/appStoreVersions"] = []any{}
		a.datos["/v1/appPriceSchedules/app/manualPrices"] = nil
		a.datos["/v1/apps/app/appAvailabilityV2"] = nil
	}, "IOS")
	if r.error != nil {
		t.Fatal(r.error.repr())
	}
	ios := r.lineas[0]
	if v, ok := ios["sourceVersion"]; !ok || v != nil {
		t.Fatalf("sourceVersion %v", v)
	}
	comun := mapa(t, ios, "common")
	if comun["appInfo"] != false || comun["availability"] != false || comun["manualPrice"] != false {
		t.Fatalf("common %v", comun)
	}
}

func TestPreparacionNoInventaContactoNiCuenta(t *testing.T) {
	r := sondearPreparacion(t, func(a *apiPrueba) {
		a.datos["/v1/appStoreVersions/old/appStoreReviewDetail"] = nil
	}, "IOS")
	if r.error != nil {
		t.Fatal(r.error.repr())
	}
	datos := r.lineas[0]
	if !todos(mapa(t, datos, "reviewDetails"), false) {
		t.Fatalf("inventó datos de revisión: %v", datos["reviewDetails"])
	}
	if v, ok := datos["demoAccountRequired"]; !ok || v != nil {
		t.Fatalf("demoAccountRequired %v", v)
	}
}

func TestPreparacionIDDeOtraAppSeRechaza(t *testing.T) {
	r := sondearPreparacion(t, func(a *apiPrueba) {
		a.datos["/v1/apps/app"].(map[string]any)["attributes"].(map[string]any)["bundleId"] = "eu.otra.app"
	}, "IOS", "MAC_OS")
	lanza(t, r.error, "no de")
	if len(r.rutas) != 1 {
		t.Fatalf("siguió pidiendo tras ver otra app: %v", r.rutas)
	}
}

func TestPreparacionSinLocalizacionPrimariaOCategoria(t *testing.T) {
	r := sondearPreparacion(t, func(a *apiPrueba) {
		a.datos["/v1/appInfos/info/primaryCategory"] = nil
		a.datos["/v1/appStoreVersions/old/appStoreVersionLocalizations"] = []any{}
	}, "IOS")
	if r.error != nil {
		t.Fatal(r.error.repr())
	}
	datos := r.lineas[0]
	if mapa(t, datos, "common")["primaryCategory"] != false {
		t.Fatalf("primaryCategory %v", datos["common"])
	}
	if !todos(mapa(t, datos, "primaryText"), false) {
		t.Fatalf("primaryText %v", datos["primaryText"])
	}
	if datos["canonicalScreenshotsComplete"] != false {
		t.Fatalf("canonicalScreenshotsComplete %v", datos["canonicalScreenshotsComplete"])
	}
}

// --- Países: todos los territorios menos paises.json, sin activar los nuevos automáticos

var territoriosPrueba = func() []string {
	t := make([]string, 0, 109)
	t = append(t, "ESP", "DEU", "USA", "JPN", "BRA", "FRA", "CHN", "RUS", "BLR")
	for n := range 100 {
		t = append(t, fmt.Sprintf("T%02d", n))
	}
	return t
}()

type apiEscribible struct {
	t          *testing.T
	bundle     string
	filas      []map[string]any
	automatico bool
	rechaza    []string
	parches    []string
}

func (a *apiEscribible) Pedir(_, ruta string, _ any, _ ...int) (map[string]any, error) {
	switch base(ruta) {
	case "/v1/apps/app":
		return map[string]any{"data": map[string]any{"attributes": map[string]any{"bundleId": a.bundle}}}, nil
	case "/v1/apps/app/appAvailabilityV2":
		return map[string]any{"data": map[string]any{"id": "disp", "attributes": map[string]any{"availableInNewTerritories": a.automatico}}}, nil
	}
	a.t.Fatalf("pidió %s", ruta)
	return nil, errAPI("inalcanzable")
}

func (a *apiEscribible) Lista(ruta string) ([]map[string]any, error) {
	if strings.HasPrefix(ruta, "/v1/territories") {
		r := make([]map[string]any, 0, len(territoriosPrueba))
		for _, t := range territoriosPrueba {
			r = append(r, map[string]any{"id": t})
		}
		return r, nil
	}
	if !strings.HasPrefix(ruta, "/v2/appAvailabilities/disp/territoryAvailabilities") {
		a.t.Fatalf("listó %s", ruta)
	}
	return copiaMapas(a.t, a.filas), nil
}

func (a *apiEscribible) Escribir(tipo string, attrs, _ pyjson.Objeto, id, _ string) (map[string]any, error) {
	if tipo != "territoryAvailabilities" || id == "" || len(attrs) != 1 || attrs[0].Clave != "available" {
		a.t.Fatalf("escribió %s %s %s", tipo, id, texto(attrs))
	}
	i := slices.IndexFunc(a.filas, func(f map[string]any) bool { return f["id"] == id })
	territorio := ks(a.filas[i], "relationships", "territory", "data", "id")
	if slices.Contains(a.rechaza, territorio) {
		return nil, errAPI("HTTP 409 PATCH /v1/territoryAvailabilities: rechazado")
	}
	a.parches = append(a.parches, fmt.Sprintf("%s=%v", territorio, attrs[0].Valor))
	a.filas[i]["attributes"].(map[string]any)["available"] = attrs[0].Valor
	return map[string]any{}, nil
}

func filasUE() []map[string]any {
	filas := make([]map[string]any, 0, len(territoriosPrueba))
	for _, t := range territoriosPrueba {
		filas = append(filas, map[string]any{
			"id": "fila-" + t, "attributes": map[string]any{"available": t == "ESP" || t == "DEU"},
			"relationships": map[string]any{"territory": map[string]any{"data": map[string]any{"type": "territories", "id": t}}},
		})
	}
	return filas
}

// paises corre ajustarPaises con stdout aparte; devuelve la excepción si la hubo.
func paises(t *testing.T, p *programa, a *apiEscribible) *excepcion {
	t.Helper()
	return atraparPrueba(func() {
		p.ajustarPaises(a, "rooms", map[string]any{"apps": map[string]any{"rooms": map[string]any{"id": "app"}}}, []string{"IOS"}, "")
	})
}

func nuevaEscribible(t *testing.T, p *programa, filas []map[string]any) *apiEscribible {
	return &apiEscribible{t: t, bundle: p.bundleDe("rooms"), filas: filas}
}

func TestPaisesAmpliaATodosSalvoExcluidosYConservaFranciaFuera(t *testing.T) {
	p, _ := nuevaPrueba(t, nil)
	a := nuevaEscribible(t, p, filasUE())
	if e := paises(t, p, a); e != nil {
		t.Fatal(e.repr())
	}
	parches := slices.Clone(a.parches)
	a.parches = nil
	if e := paises(t, p, a); e != nil {
		t.Fatal(e.repr())
	}
	cambiados := map[string]string{}
	for _, x := range parches {
		k, v, _ := strings.Cut(x, "=")
		cambiados[k] = v
	}
	for _, t2 := range []string{"FRA", "CHN", "RUS", "BLR", "ESP", "DEU"} {
		if _, ok := cambiados[t2]; ok {
			t.Fatalf("tocó %s", t2)
		}
	}
	if cambiados["USA"] != "true" || cambiados["JPN"] != "true" || cambiados["BRA"] != "true" {
		t.Fatalf("no abrió USA, JPN y BRA: %v", cambiados)
	}
	for _, f := range a.filas {
		territorio := ks(f, "relationships", "territory", "data", "id")
		if g(f, "attributes", "available") != !slices.Contains(p.excluidos, territorio) {
			t.Fatalf("%s: available=%v con excluidos %v", territorio, f["attributes"], p.excluidos)
		}
	}
	if len(a.parches) != 0 {
		t.Fatalf("repetir no reescribe nada, y reescribió %v", a.parches)
	}
}

func TestPaisesRetiraUnExcluidoQueEstuvieraDisponible(t *testing.T) {
	p, _ := nuevaPrueba(t, nil)
	filas := filasUE()
	for _, f := range filas {
		if f["id"] == "fila-RUS" {
			f["attributes"].(map[string]any)["available"] = true
		}
	}
	a := nuevaEscribible(t, p, filas)
	if e := paises(t, p, a); e != nil {
		t.Fatal(e.repr())
	}
	if !slices.Contains(a.parches, "RUS=false") {
		t.Fatalf("no retiró RUS: %v", a.parches)
	}
}

func TestPaisesNoTocaNadaConTerritoriosNuevosAutomaticos(t *testing.T) {
	p, _ := nuevaPrueba(t, nil)
	a := nuevaEscribible(t, p, filasUE())
	a.automatico = true
	lanza(t, paises(t, p, a), "territorios nuevos")
	if len(a.parches) != 0 {
		t.Fatalf("escribió %v", a.parches)
	}
}

func TestPaisesUnRechazoDeAppleEsRojoYLoNombra(t *testing.T) {
	p, _ := nuevaPrueba(t, nil)
	a := nuevaEscribible(t, p, filasUE())
	a.rechaza = []string{"JPN"}
	lanza(t, paises(t, p, a), "JPN")
}

func TestPaisesPoliticaExcluyeFranciaChinaYSanciones(t *testing.T) {
	p, _ := nuevaPrueba(t, nil)
	for _, pais := range []string{"FRA", "CHN", "RUS", "BLR"} {
		if !slices.Contains(p.excluidos, pais) {
			t.Fatalf("los excluidos no contienen %s: %v", pais, p.excluidos)
		}
	}
}

func TestPaisesPideConfirmacionAntesDeCredenciales(t *testing.T) {
	p, s := nuevaPrueba(t, map[string]string{})
	if codigo := p.correr([]string{"--paises", "rooms"}); codigo != 2 || !regexp.MustCompile(`GLOBAL_SALVO_EXCLUIDOS`).MatchString(s.err.String()) {
		t.Fatalf("código %d, stderr %q", codigo, s.err.String())
	}
}
