// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// ---------------------------------------------------------------- la API

// pedir, lista y escribir son los del cliente, con los errores convertidos en
// la excepción que veía el guion.
func pedir(a api, metodo, ruta string, cuerpo any, tolerar ...int) map[string]any {
	r, err := a.Pedir(metodo, ruta, cuerpo, tolerar...)
	if err != nil {
		lanzarError(err)
	}
	return r
}

func lista(a api, ruta string) []map[string]any {
	r, err := a.Lista(ruta)
	if err != nil {
		lanzarError(err)
	}
	return r
}

func escribir(a api, tipo string, attrs, rels pyjson.Objeto, id string) map[string]any {
	r, err := a.Escribir(tipo, attrs, rels, id, "")
	if err != nil {
		lanzarError(err)
	}
	return r
}

var rel = appstore.Rel

// oInterrogacion es m.get(clave, "?") de Python escrito con str().
func oInterrogacion(m any, clave string) string {
	v, hay := appstore.Map(m)[clave]
	if !hay {
		return "?"
	}
	return pyStr(v)
}

// esCadena dice si v es exactamente la cadena s (el == de Python con un str).
func esCadena(v any, s string) bool {
	x, ok := v.(string)
	return ok && x == s
}

func estado(v map[string]any) string {
	a := k(v, "attributes")
	for _, campo := range []string{"appVersionState", "appStoreState", "state"} {
		if x := g(a, campo); appstore.Verdad(x) {
			return pyStr(x)
		}
	}
	return "?"
}

// comprobarApp exige que la app de ese Apple ID sea la NUESTRA: mismo bundle id que FyneApp.toml.
func (p *programa) comprobarApp(a api, app string, ficha map[string]any) (string, map[string]any) {
	id := pyStr(kk(ficha, "apps", app, "id"))
	r := pedir(a, http.MethodGet, "/v1/apps/"+id+"?fields[apps]=bundleId,name,primaryLocale,contentRightsDeclaration", nil)
	visto := km(r, "data", "attributes")
	if !esCadena(k(visto, "bundleId"), p.bundleDe(app)) {
		lanzar("el Apple ID %s es de «%s», no de %s: ficha.json está mal", id, pyStr(visto["bundleId"]), p.bundleDe(app))
	}
	return id, visto
}

func versiones(a api, id, plataforma string) []map[string]any {
	return lista(a, "/v1/apps/"+id+"/appStoreVersions?filter[platform]="+plataforma+"&limit=50")
}

// buildsDe usa el marketing version de preReleaseVersion; build.version es el
// entero de CI_BUILD_NUMBER, distinto por producto en Xcode Cloud.
func buildsDe(a api, id, plataforma, version string, soloValidos bool) []map[string]any {
	ruta := "/v1/builds?filter[app]=" + id + "&filter[preReleaseVersion.version]=" + version + "&filter[preReleaseVersion.platform]=" + plataforma
	limite := "200"
	if soloValidos {
		ruta += "&filter[processingState]=VALID&filter[expired]=false"
		limite = "1"
	}
	return lista(a, ruta+"&sort=-uploadedDate&limit="+limite)
}

func revisionDe(a api, idVersion string, soloNotas bool) map[string]any {
	campos := ""
	if soloNotas {
		campos = "?fields[appStoreReviewDetails]=notes"
	}
	r := pedir(a, http.MethodGet, "/v1/appStoreVersions/"+idVersion+"/appStoreReviewDetail"+campos, nil, http.StatusNotFound)
	if d := g(r, "data"); appstore.Verdad(d) {
		return appstore.Map(d)
	}
	return map[string]any{}
}

func comprobarRevision(a api, id, plataforma string) []map[string]any {
	estados := slices.Clone(enRevision)
	slices.Sort(estados)
	vivas := lista(a, "/v1/reviewSubmissions?filter[app]="+id+"&filter[platform]="+plataforma+"&filter[state]=READY_FOR_REVIEW,"+strings.Join(estados, ","))
	for _, s := range vivas {
		if slices.Contains(enRevision, ks(s, "attributes", "state")) {
			lanzar("%s: ya hay una revisión en curso; no se cancela ni se envía otra", plataforma)
		}
	}
	return vivas
}

// claveJSON es la tupla (type, id) de un recurso.
func claveJSON(x any) string { return ks(x, "type") + "\x00" + ks(x, "id") }

// testflightDe lee solo metadatos de distribución: no se leen nombres, correos
// ni enlaces de probadores. VALID por sí solo no significa que alguien pueda
// instalarlo.
func testflightDe(a api, build string) map[string]any {
	r := pedir(a, http.MethodGet, "/v1/builds/"+build+"?include=betaGroups,buildBetaDetail&fields[builds]=betaGroups,buildBetaDetail&fields[betaGroups]=isInternalGroup,hasAccessToAllBuilds&fields[buildBetaDetails]=internalBuildState", nil)
	relaciones := gm(r, "data", "relationships")
	incluidos := map[string]map[string]any{}
	for _, x := range objetos(g(r, "included")) {
		incluidos[claveJSON(x)] = gm(x, "attributes")
	}
	type grupo struct {
		id    string
		attrs map[string]any
	}
	var internos []grupo
	hayGrupos := false
	if refs, hay := gm(relaciones, "betaGroups")["data"]; hay && refs != nil {
		hayGrupos = true
		for _, x := range objetos(refs) {
			if _, hay := incluidos[claveJSON(x)]; !hay {
				hayGrupos = false
			}
		}
		if hayGrupos {
			for _, x := range objetos(refs) {
				if attrs := incluidos[claveJSON(x)]; appstore.Bool(attrs["isInternalGroup"]) {
					internos = append(internos, grupo{ks(x, "id"), attrs})
				}
			}
		}
	}
	probadores := map[string]bool{}
	for _, gr := range internos {
		// Solo identificadores para contar personas únicas, nunca sus atributos.
		for _, pr := range lista(a, "/v1/betaGroups/"+gr.id+"/relationships/betaTesters?limit=200") {
			probadores[claveJSON(pr)] = true
		}
	}
	var atributos map[string]any
	if detalle := g(relaciones, "buildBetaDetail", "data"); appstore.Verdad(detalle) {
		atributos = incluidos[claveJSON(detalle)]
	}
	r2 := map[string]any{
		"internalBuildState":      g(atributos, "internalBuildState"),
		"internalGroups":          nil,
		"automaticInternalGroups": nil,
		"internalTesters":         nil,
	}
	if hayGrupos {
		automaticos := 0
		for _, gr := range internos {
			if appstore.Bool(gr.attrs["hasAccessToAllBuilds"]) {
				automaticos++
			}
		}
		r2["internalGroups"] = len(internos)
		r2["automaticInternalGroups"] = automaticos
		r2["internalTesters"] = len(probadores)
	}
	return r2
}

// erroresProcesamiento: Apple puede aceptar el transporte y rechazar después el
// binario, incluso antes de crear un recurso en /v1/builds. El motivo vive en
// buildUploads.state. Solo GET y campos de diagnóstico: nunca URLs de carga,
// tokens ni datos de los probadores. build vacío es «sin build».
func erroresProcesamiento(a api, id, plataforma, version, build string, conBuild bool) []any {
	filtroBuild, campos := "", "cfBundleVersion,state"
	if conBuild {
		filtroBuild, campos = "&filter[cfBundleVersion]="+build, "state"
	}
	ruta := "/v1/apps/" + id + "/buildUploads?filter[cfBundleShortVersionString]=" + version +
		filtroBuild + "&filter[platform]=" + plataforma +
		"&fields[buildUploads]=" + campos + "&sort=-uploadedDate&limit=1"
	subidas := lista(a, ruta)
	estados := make([]any, 0, len(subidas))
	for _, subida := range subidas {
		atributos := appstore.Map(g(subida, "attributes"))
		datos := appstore.Map(g(atributos, "state"))
		errores := []any{}
		for _, e := range objetos(g(datos, "errors")) {
			errores = append(errores, map[string]any{"code": g(e, "code"), "description": g(e, "description")})
		}
		entrada := map[string]any{"state": g(datos, "state"), "errors": errores}
		if v, hay := atributos["cfBundleVersion"]; !conBuild && hay {
			entrada["cfBundleVersion"] = v
		}
		estados = append(estados, entrada)
	}
	return estados
}

func ordenado(v any) string { return pyjson.Debe(v, true) }

//nolint:gocognit // una línea por app con todo lo que se sabe de cada plataforma.
func (p *programa) sondear(a api, app string, ficha map[string]any, plataformas []string, version string) {
	id, visto := p.comprobarApp(a, app, ficha)
	partes := make([]string, 0, len(plataformas))
	for _, pl := range plataformas {
		vs := versiones(a, id, pl)
		var vistas []string
		ningunaEditable := true
		for _, v := range vs {
			vistas = append(vistas, ks(v, "attributes", "versionString")+" "+estado(v))
		}
		for _, v := range vs {
			if slices.Contains(editable, estado(v)) {
				ningunaEditable = false
			}
		}
		parte := pl + ": " + strings.Join(vistas, ", ")
		if len(vistas) == 0 {
			parte = pl + ": SIN VERSIÓN"
		}
		if ningunaEditable {
			parte += " (ninguna editable)"
		}
		if version != "" {
			var estados []string
			for _, b := range buildsDe(a, id, pl, version, false) {
				at := km(b, "attributes")
				linea := fmt.Sprintf("build %s: %s (expired=%s, buildAudienceType=%s, usesNonExemptEncryption=%s, testFlight=%s)",
					oInterrogacion(at, "version"), oInterrogacion(at, "processingState"),
					pyjson.Debe(at["expired"], false), oInterrogacion(at, "buildAudienceType"),
					pyjson.Debe(at["usesNonExemptEncryption"], false), ordenado(testflightDe(a, ks(b, "id"))))
				if ps := at["processingState"]; esCadena(ps, "INVALID") || esCadena(ps, "FAILED") {
					linea += "; processingDetails=" + ordenado(erroresProcesamiento(a, id, pl, version, ks(at, "version"), true))
				}
				estados = append(estados, linea)
			}
			if len(estados) > 0 {
				parte += "; builds " + version + ": " + strings.Join(estados, ", ")
			} else {
				sufijo := ""
				if d := erroresProcesamiento(a, id, pl, version, "", false); len(d) > 0 {
					sufijo = "; processingDetails=" + ordenado(d)
				}
				parte += "; builds " + version + ": SIN BUILDS" + sufijo
			}
			objetivo := primero(vs, func(v map[string]any) bool { return esCadena(kk(v, "attributes", "versionString"), version) })
			if appstore.Verdad(objetivo) {
				da := gm(revisionDe(a, ks(objetivo, "id"), false), "attributes")
				presencia := map[string]any{}
				for _, d := range datosRevision {
					presencia[d.campo] = appstore.Verdad(da[d.campo])
				}
				parte += "; reviewDetails=" + ordenado(presencia)
				parte += "; releaseType=" + oInterrogacion(km(objetivo, "attributes"), "releaseType")
			} else {
				parte += "; reviewDetails: SIN VERSIÓN " + version
			}
		}
		partes = append(partes, parte)
	}
	fmt.Fprintf(p.salida, "✓ %s (%s, %s): existe, «%s», %s · %s\n", app, ks(visto, "bundleId"), id, ks(visto, "name"), ks(visto, "primaryLocale"), strings.Join(partes, " · "))
}

var reEntero = regexp.MustCompile(`^\d+$`)

// caducar caduca en TestFlight la build `build` de `version`, y SOLO esa.
//
// Para retirar una subida mala sin tocar las demás (v3.19.3: la build 95 salió
// con la CLI de Fyne compilada contra la 2.8.1, la 97 con el fork). Nunca deja a
// los probadores sin nada: si en esa plataforma no hay OTRA build más nueva de
// la misma versión, válida y sin caducar, no toca la mala y lo dice.
func (p *programa) caducar(a api, app string, ficha map[string]any, plataformas []string, version, build string) {
	id, _ := p.comprobarApp(a, app, ficha)
	numero, _ := strconv.Atoi(build)
	var hechas, fallidas []string
	for _, pl := range plataformas {
		builds := buildsDe(a, id, pl, version, false)
		mala := primero(builds, func(b map[string]any) bool { return esCadena(g(k(b, "attributes"), "version"), build) })
		if mala == nil {
			hechas = append(hechas, pl+": sin build "+build)
			continue
		}
		if verdad(k(mala, "attributes"), "expired") {
			hechas = append(hechas, pl+": "+build+" ya estaba caducada")
			continue
		}
		relevo, maximo := "", -1
		for _, b := range builds {
			at := k(b, "attributes")
			v, _ := g(at, "version").(string)
			if !reEntero.MatchString(v) {
				continue
			}
			n, _ := strconv.Atoi(v)
			if n > numero && esCadena(g(at, "processingState"), "VALID") && !verdad(at, "expired") && n > maximo {
				relevo, maximo = v, n
			}
		}
		if relevo == "" {
			fallidas = append(fallidas, fmt.Sprintf("%s: no hay una build de %s más nueva que %s, válida y sin caducar", pl, version, build))
			continue
		}
		escribir(a, "builds", pyjson.O("expired", true), nil, ks(mala, "id"))
		hechas = append(hechas, fmt.Sprintf("%s: %s caducada (queda %s)", pl, build, relevo))
	}
	if len(fallidas) > 0 {
		lanzar("%s", strings.Join(append(fallidas, hechas...), "; "))
	}
	fmt.Fprintf(p.salida, "✓ %s %s: %s\n", app, version, strings.Join(hechas, " · "))
}

// revisionesPendientes da sólo estados/refs de versión y build. Nunca actores,
// contacto ni feedback privado.
func revisionesPendientes(a api, appID, plataforma string, versionesApp []map[string]any) []any {
	todos := append(slices.Clone(enRevision), "READY_FOR_REVIEW", "COMPLETING")
	slices.Sort(todos)
	envios := lista(a, "/v1/reviewSubmissions?filter[app]="+appID+"&filter[platform]="+plataforma+"&filter[state]="+strings.Join(todos, ",")+"&fields[reviewSubmissions]=state&limit=200")
	porID := map[string]map[string]any{}
	for _, v := range versionesApp {
		porID[ks(v, "id")] = v
	}
	salida := make([]any, 0, len(envios))
	for _, envio := range envios {
		items := []any{}
		detalle := map[string]any{"state": estado(envio)}
		for _, item := range lista(a, "/v1/reviewSubmissions/"+ks(envio, "id")+"/items?fields[reviewSubmissionItems]=state,appStoreVersion&include=appStoreVersion&fields[appStoreVersions]=versionString,appStoreState,platform&limit=200") {
			resumen := map[string]any{"state": estado(item)}
			if ref := g(item, "relationships", "appStoreVersion", "data"); appstore.Verdad(ref) {
				ident := ks(ref, "id")
				versionApp, hay := porID[ident]
				if !hay {
					versionApp = gm(pedir(a, http.MethodGet, "/v1/appStoreVersions/"+ident+"?fields[appStoreVersions]=versionString,appStoreState,platform", nil), "data")
					if versionApp == nil {
						versionApp = map[string]any{}
					}
				}
				resumen["version"] = g(versionApp, "attributes", "versionString")
				resumen["versionState"] = estado(versionApp)
				// Este endpoint de relación sólo admite fields[builds]. El
				// include de /builds/{id} produce HTTP 400 en esta ruta.
				build := pedir(a, http.MethodGet, "/v1/appStoreVersions/"+ident+"/build?fields[builds]=version,processingState", nil, http.StatusNotFound)
				datosBuild := appstore.Map(g(build, "data"))
				resumen["build"] = g(datosBuild, "attributes", "version")
				resumen["buildState"] = g(datosBuild, "attributes", "processingState")
				resumen["buildVersion"] = nil
				if verdad(datosBuild, "id") {
					vb := pedir(a, http.MethodGet, "/v1/builds/"+ks(datosBuild, "id")+"/preReleaseVersion?fields[preReleaseVersions]=version,platform", nil, http.StatusNotFound)
					resumen["buildVersion"] = g(vb, "data", "attributes", "version")
				}
			}
			items = append(items, resumen)
		}
		detalle["items"] = items
		salida = append(salida, detalle)
	}
	return salida
}

var reDigitos = regexp.MustCompile(`\d+`)

// compararVersiones ordena por la tupla de enteros de la versión, como el max() del guion.
func compararVersiones(a, b string) int {
	x, y := reDigitos.FindAllString(a, -1), reDigitos.FindAllString(b, -1)
	for i := 0; i < len(x) && i < len(y); i++ {
		m, _ := strconv.Atoi(x[i])
		n, _ := strconv.Atoi(y[i])
		if m != n {
			return m - n
		}
	}
	return len(x) - len(y)
}

// preparacion es el inventario previo a crear una versión. Nunca imprime textos ni datos del revisor.
//
//nolint:gocognit,gocyclo // el inventario completo de una app, en el orden del guion.
func (p *programa) preparacion(a api, app string, ficha map[string]any, plataformas []string, version string) {
	id, visto := p.comprobarApp(a, app, ficha)
	infos := lista(a, "/v1/apps/"+id+"/appInfos?limit=200")
	info := primero(infos, func(i map[string]any) bool {
		e := estado(i)
		return e != "READY_FOR_DISTRIBUTION" && e != "READY_FOR_SALE"
	})
	if info == nil && len(infos) > 0 {
		info = infos[0]
	}
	comunes := map[string]any{"contentRights": verdad(visto, "contentRightsDeclaration"), "appInfo": appstore.Verdad(info)}
	if appstore.Verdad(info) {
		ident := ks(info, "id")
		locs := lista(a, "/v1/appInfos/"+ident+"/appInfoLocalizations?limit=200")
		comunes["localizations"] = len(locs)
		var primario map[string]any
		for _, l := range locs {
			if esIgual(g(l, "attributes", "locale"), k(visto, "primaryLocale")) {
				primario = gm(l, "attributes")
				break
			}
		}
		comunes["primaryName"] = verdad(primario, "name")
		comunes["privacyPolicyUrl"] = verdad(primario, "privacyPolicyUrl")
		categoria := pedir(a, http.MethodGet, "/v1/appInfos/"+ident+"/primaryCategory", nil, http.StatusNotFound)
		comunes["primaryCategory"] = verdad(categoria, "data")
		edad := pedir(a, http.MethodGet, "/v1/appInfos/"+ident+"/ageRatingDeclaration", nil, http.StatusNotFound)
		comunes["ageRating"] = verdad(edad, "data")
	}
	precio := pedir(a, http.MethodGet, "/v1/appPriceSchedules/"+id+"/manualPrices?limit=1", nil, http.StatusNotFound)
	comunes["manualPrice"] = verdad(precio, "data")
	disponibilidad := pedir(a, http.MethodGet, "/v1/apps/"+id+"/appAvailabilityV2", nil, http.StatusNotFound)
	comunes["availability"] = verdad(disponibilidad, "data")
	for _, plataforma := range plataformas {
		vs := versiones(a, id, plataforma)
		objetivo := primero(vs, func(v map[string]any) bool { return esCadena(kk(v, "attributes", "versionString"), version) })
		var candidatas []map[string]any
		for _, v := range vs {
			if slices.Contains(editable, estado(v)) {
				candidatas = append(candidatas, v)
			}
		}
		if len(candidatas) == 0 {
			candidatas = vs
		}
		origen := objetivo
		if !appstore.Verdad(origen) {
			origen = nil
			for _, v := range candidatas {
				if origen == nil || compararVersiones(ks(v, "attributes", "versionString"), ks(origen, "attributes", "versionString")) > 0 {
					origen = v
				}
			}
		}
		var pedida any
		if version != "" {
			pedida = version
		}
		datos := map[string]any{
			"app": app, "platform": plataforma, "requestedVersion": pedida,
			"targetVersionExists": appstore.Verdad(objetivo), "common": comunes,
			"privacyLabels": "CHECK_IN_APP_STORE_CONNECT", "sourceVersion": nil,
			"reviewFeedback":    "CHECK_IN_APP_STORE_CONNECT",
			"reviewSubmissions": revisionesPendientes(a, id, plataforma, vs),
		}
		if appstore.Verdad(origen) {
			ident := ks(origen, "id")
			at := km(origen, "attributes")
			datos["sourceVersion"] = k(at, "versionString")
			datos["sourceState"] = estado(origen)
			datos["copyright"] = verdad(at, "copyright")
			locs := lista(a, "/v1/appStoreVersions/"+ident+"/appStoreVersionLocalizations?limit=200")
			datos["versionLocalizations"] = len(locs)
			var primario map[string]any
			for _, l := range locs {
				if esIgual(g(l, "attributes", "locale"), k(visto, "primaryLocale")) {
					primario = l
					break
				}
			}
			var attrs map[string]any
			if appstore.Verdad(primario) {
				attrs = gm(primario, "attributes")
			}
			texto := map[string]any{}
			for _, c := range []string{"description", "keywords", "supportUrl"} {
				texto[c] = verdad(attrs, c)
			}
			datos["primaryText"] = texto
			var juegos []map[string]any
			if appstore.Verdad(primario) {
				juegos = lista(a, "/v1/appStoreVersionLocalizations/"+ks(primario, "id")+"/appScreenshotSets?limit=200")
			}
			hechas := map[string]any{}
			for _, juego := range juegos {
				tipo := ks(juego, "attributes", "screenshotDisplayType")
				imagenes := lista(a, "/v1/appScreenshotSets/"+ks(juego, "id")+"/appScreenshots?fields[appScreenshots]=assetDeliveryState&limit=200")
				completas := 0
				for _, i := range imagenes {
					if esCadena(g(i, "attributes", "assetDeliveryState", "state"), "COMPLETE") {
						completas++
					}
				}
				hechas[tipo] = map[string]any{"total": len(imagenes), "complete": completas}
			}
			datos["screenshots"] = hechas
			todas := true
			for _, c := range capturas {
				if c.plataforma != plataforma {
					continue
				}
				n, _ := appstore.Map(hechas[c.tipo])["complete"].(int)
				todas = todas && n > 0
			}
			datos["canonicalScreenshotsComplete"] = todas
			detalle := gm(revisionDe(a, ident, false), "attributes")
			presencia := map[string]any{}
			for _, d := range datosRevision {
				presencia[d.campo] = verdad(detalle, d.campo)
			}
			datos["reviewDetails"] = presencia
			datos["demoAccountRequired"] = g(detalle, "demoAccountRequired")
			datos["reviewNotes"] = verdad(detalle, "notes")
		}
		fmt.Fprintln(p.salida, ordenado(datos))
	}
}

// esIgual es el == de Python entre dos valores JSON escalares.
func esIgual(a, b any) bool {
	switch x := a.(type) {
	case string:
		y, ok := b.(string)
		return ok && x == y
	case nil:
		return b == nil
	}
	return pyjson.Debe(a, false) == pyjson.Debe(b, false)
}
