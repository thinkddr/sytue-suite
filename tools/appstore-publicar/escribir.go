// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"crypto/md5" //nolint:gosec // G501: el checksum de las capturas lo pide la API de Apple en MD5.
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// errURL es el urllib.error.URLError de la subida directa de capturas.
const errURL = "URLError"

// paisesPolitica son los territorios de la App Store a los que se distribuye: todos menos los excluidos.
func (p *programa) paisesPolitica(a api) []string {
	territorios := lista(a, "/v1/territories?limit=200")
	todos := make([]string, 0, len(territorios))
	for _, t := range territorios {
		todos = append(todos, ks(t, "id"))
	}
	slices.Sort(todos)
	if len(todos) < 100 {
		lanzar("Apple solo devuelve %d territorios; no se calcula una política global con eso", len(todos))
	}
	var r []string
	for _, t := range todos {
		if !p.excluido(t) {
			r = append(r, t)
		}
	}
	return r
}

func versionEditable(a api, id, plataforma, version string) map[string]any {
	for _, v := range versiones(a, id, plataforma) {
		if slices.Contains(editable, estado(v)) {
			return v
		}
	}
	for _, v := range versiones(a, id, plataforma) {
		if e := estado(v); slices.Contains(enRevision, e) || e == "PENDING_DEVELOPER_RELEASE" {
			lanzar("%s: hay una versión en revisión o pendiente de publicar; no se toca", plataforma)
		}
	}
	if version == "" {
		lanzar("%s: no hay ninguna versión editable; pasa --version X.Y.Z para crearla", plataforma)
	}
	return km(escribir(a, "appStoreVersions", pyjson.O("platform", plataforma, "versionString", version), pyjson.O("app", rel("apps", id)), ""), "data")
}

// versionParaNotas: Apple permite editar la información de revisión más
// ampliamente. Esta reparación sólo actúa sobre la versión editable
// expresamente elegida.
func versionParaNotas(a api, id, plataforma, version string) map[string]any {
	var encontradas []map[string]any
	for _, v := range versiones(a, id, plataforma) {
		if esCadena(kk(v, "attributes", "versionString"), version) {
			encontradas = append(encontradas, v)
		}
	}
	if len(encontradas) != 1 {
		lanzar("notes_version_missing_or_ambiguous")
	}
	if !slices.Contains(editable, estado(encontradas[0])) {
		lanzar("notes_version_not_editable")
	}
	return encontradas[0]
}

var segurosNotas = []string{"notes_version_missing_or_ambiguous", "notes_version_not_editable", "notes_review_detail_missing", "notes_target_changed"}

// actualizarNotas: sólo PATCH, destinos exactos existentes, preflight completo y ningún campo privado.
func (p *programa) actualizarNotas(a api, apps []string, ficha map[string]any, plataformas []string, version string) int {
	type destino struct{ app, id, plataforma, vid, detalle, notas string }
	var plan []destino
	var malas []string
	codigoDe := func(e *excepcion, otro string) string {
		if slices.Contains(segurosNotas, e.Error()) {
			return e.Error()
		}
		return otro
	}
	for _, app := range apps {
		plataforma := ""
		e := atrapar(func() {
			id, _ := p.comprobarApp(a, app, ficha)
			for _, plataforma = range plataformas {
				v := versionParaNotas(a, id, plataforma, version)
				detalle := revisionDe(a, ks(v, "id"), true)
				if !verdad(detalle, "id") {
					lanzar("notes_review_detail_missing")
				}
				plan = append(plan, destino{app, id, plataforma, ks(v, "id"), ks(detalle, "id"), notasRevision(ficha, km(ficha, "apps", app), plataforma)})
			}
		}, errRuntime, errClave, errTipo, errURL)
		if e != nil {
			p.aviso("✗ %s %s: %s; ninguna nota modificada", app, plataforma, codigoDe(e, "notes_preflight_failed"))
			malas = append(malas, app)
		}
	}
	if len(malas) > 0 {
		return 1
	}
	for _, d := range plan {
		confirmado := false
		e := atrapar(func() {
			v := versionParaNotas(a, d.id, d.plataforma, version)
			detalle := revisionDe(a, ks(v, "id"), true)
			if ks(v, "id") != d.vid || !esCadena(g(detalle, "id"), d.detalle) {
				lanzar("notes_target_changed")
			}
			cambiado := !esCadena(g(detalle, "attributes", "notes"), d.notas)
			if cambiado {
				escribir(a, "appStoreReviewDetails", pyjson.O("notes", d.notas), nil, d.detalle)
			}
			confirmado = esCadena(g(revisionDe(a, d.vid, true), "attributes", "notes"), d.notas)
			suma := sha256.Sum256([]byte(d.notas))
			fmt.Fprintln(p.salida, ordenado(map[string]any{
				"app": d.app, "platform": d.plataforma, "version": version, "changed": cambiado,
				"notes_equal": confirmado, "notes_sha256": hex.EncodeToString(suma[:]),
			}))
		}, errRuntime, errClave, errTipo, errURL)
		if e != nil {
			p.aviso("✗ %s %s: %s; sin reintentar otros destinos ni alterar revisiones", d.app, d.plataforma, codigoDe(e, "notes_update_failed"))
			return 1
		}
		if !confirmado {
			return 1
		}
	}
	return 0
}

func leerBytes(ruta string) []byte {
	datos, err := os.ReadFile(ruta) //nolint:gosec // G304: capturas del repositorio.
	if err != nil {
		panic(salir{fmt.Sprintf("appstore-publicar: %v", err)})
	}
	return datos
}

func (p *programa) subirCapturas(a api, locID, app, plataforma string) {
	juegos := map[string]map[string]any{}
	for _, j := range lista(a, "/v1/appStoreVersionLocalizations/"+locID+"/appScreenshotSets?limit=50") {
		juegos[ks(j, "attributes", "screenshotDisplayType")] = j
	}
	for _, c := range capturas {
		if c.plataforma != plataforma {
			continue
		}
		ficheros := p.capturasDe(app, c.clase)
		sumas := make([]string, 0, len(ficheros))
		for _, f := range ficheros {
			s := md5.Sum(leerBytes(f)) //nolint:gosec // G401: lo pide la API.
			sumas = append(sumas, hex.EncodeToString(s[:]))
		}
		juego := juegos[c.tipo]
		if !appstore.Verdad(juego) {
			juego = km(escribir(a, "appScreenshotSets", pyjson.O("screenshotDisplayType", c.tipo),
				pyjson.O("appStoreVersionLocalization", rel("appStoreVersionLocalizations", locID)), ""), "data")
		}
		ya := lista(a, "/v1/appScreenshotSets/"+ks(juego, "id")+"/appScreenshots?limit=50")
		iguales := len(ya) == len(sumas)
		for i, x := range ya {
			iguales = iguales && esCadena(g(k(x, "attributes"), "sourceFileChecksum"), sumas[i])
		}
		if iguales {
			continue // las mismas, en el mismo orden: no se vuelven a subir
		}
		for _, x := range ya {
			pedir(a, http.MethodDelete, "/v1/appScreenshots/"+ks(x, "id"), nil)
		}
		for i, f := range ficheros {
			contenido := leerBytes(f)
			nueva := km(escribir(a, "appScreenshots", pyjson.O("fileName", filepath.Base(f), "fileSize", len(contenido)),
				pyjson.O("appScreenshotSet", rel("appScreenshotSets", ks(juego, "id"))), ""), "data")
			// Apple da las URL a las que mandar cada trozo; no llevan nuestro token.
			for _, op := range objetos(kk(nueva, "attributes", "uploadOperations")) {
				p.subirTrozo(op, contenido)
			}
			escribir(a, "appScreenshots", pyjson.O("uploaded", true, "sourceFileChecksum", sumas[i]), nil, ks(nueva, "id"))
		}
	}
}

// subirTrozo manda un trozo de la captura a la URL que da Apple, sin token.
func (p *programa) subirTrozo(op map[string]any, contenido []byte) {
	desde, _ := appstore.Int(k(op, "offset"))
	largo, _ := appstore.Int(k(op, "length"))
	ini, fin := min(max(desde, 0), int64(len(contenido))), min(max(desde+largo, 0), int64(len(contenido)))
	pet, err := http.NewRequest(ks(op, "method"), ks(op, "url"), bytes.NewReader(contenido[ini:max(ini, fin)])) //nolint:noctx // el plazo lo pone el cliente.
	if err != nil {
		panic(&excepcion{errValor, err.Error()})
	}
	for _, h := range objetos(g(op, "requestHeaders")) {
		pet.Header.Add(ks(h, "name"), ks(h, "value"))
	}
	resp, err := p.subida.Do(pet)
	if err != nil {
		panic(&excepcion{errURL, err.Error()})
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		panic(&excepcion{errURL, fmt.Sprintf("HTTP Error %d: %s", resp.StatusCode, http.StatusText(resp.StatusCode))})
	}
}

// textoDe es el texto de un campo de la ficha, o nil (null) si no hay fichero.
func (p *programa) textoDe(app, loc, campo string) any {
	ruta := filepath.Join(p.fichas, app, loc, campo+".txt")
	if !esFichero(ruta) {
		return nil
	}
	texto, err := leer(ruta)
	if err != nil {
		panic(salir{fmt.Sprintf("appstore-publicar: %v", err)})
	}
	return texto
}

// edades es {**ficha["edades"], **datos.get("edades", {})}, con el orden de claves de ficha.json.
func (p *programa) edades(app string) pyjson.Objeto {
	datos, err := os.ReadFile(filepath.Join(p.fichas, "ficha.json"))
	if err != nil {
		panic(salir{fmt.Sprintf("appstore-publicar: %v", err)})
	}
	v, err := pyjson.LeerOrdenado(datos)
	if err != nil {
		panic(salir{fmt.Sprintf("appstore-publicar: ficha.json: %v", err)})
	}
	ficha, _ := v.(pyjson.Objeto)
	comunes, hay := ficha.Valor("edades")
	if !hay {
		panic(&excepcion{errClave, reprCadena("edades")})
	}
	base, _ := comunes.(pyjson.Objeto)
	apps, _ := ficha.Valor("apps")
	todas, _ := apps.(pyjson.Objeto)
	datosApp, _ := todas.Valor(app)
	deLaApp, _ := datosApp.(pyjson.Objeto)
	propias, _ := deLaApp.Valor("edades")
	extra, _ := propias.(pyjson.Objeto)
	return base.Fusionar(extra)
}

//nolint:gocognit,gocyclo // la ficha entera de una app, paso a paso como en el guion.
func (p *programa) publicarFicha(a api, app string, ficha map[string]any, plataformas []string, version string) {
	datos := km(ficha, "apps", app)
	id, visto := p.comprobarApp(a, app, ficha)
	d := filepath.Join(p.fichas, app)
	var locs []string
	for _, l := range locales {
		if esDir(filepath.Join(d, l)) {
			locs = append(locs, l)
		}
	}

	if !esIgual(visto["contentRightsDeclaration"], k(ficha, "derechos_de_contenido")) {
		escribir(a, "apps", pyjson.O("contentRightsDeclaration", k(ficha, "derechos_de_contenido")), nil, id)
	}

	// --- Información de la app: nombre, subtítulo, privacidad, categorías y edades.
	infos := lista(a, "/v1/apps/"+id+"/appInfos")
	if len(infos) == 0 {
		panic(&excepcion{"IndexError", "list index out of range"})
	}
	info := primero(infos, func(i map[string]any) bool {
		e := estado(i)
		return e != "READY_FOR_DISTRIBUTION" && e != "READY_FOR_SALE"
	})
	if info == nil {
		info = infos[0]
	}
	infoID := ks(info, "id")
	escribir(a, "appInfos", nil, pyjson.O(
		"primaryCategory", rel("appCategories", ks(datos, "categoria")),
		"secondaryCategory", rel("appCategories", ks(datos, "secundaria")),
	), infoID)
	hechas := map[string]string{}
	for _, l := range lista(a, "/v1/appInfos/"+infoID+"/appInfoLocalizations?limit=200") {
		hechas[ks(l, "attributes", "locale")] = ks(l, "id")
	}
	for _, loc := range locs {
		attrs := pyjson.O("name", p.textoDe(app, loc, "name"), "subtitle", p.textoDe(app, loc, "subtitle"), "privacyPolicyUrl", k(ficha, "privacidad"))
		if hecha, hay := hechas[loc]; hay {
			escribir(a, "appInfoLocalizations", attrs, nil, hecha)
		} else {
			escribir(a, "appInfoLocalizations", attrs.Con("locale", loc), pyjson.O("appInfo", rel("appInfos", infoID)), "")
		}
	}
	edad := km(pedir(a, http.MethodGet, "/v1/appInfos/"+infoID+"/ageRatingDeclaration", nil), "data")
	escribir(a, "ageRatingDeclarations", p.edades(app), nil, ks(edad, "id"))

	// --- Cada plataforma: su versión editable, con textos y capturas.
	type pendiente struct{ plataforma, version string }
	var pendientes []pendiente
	var actualizadas, omitidas []string
	for _, pl := range plataformas {
		var v map[string]any
		if e := atrapar(func() { v = versionEditable(a, id, pl, version) }, errRuntime); e != nil {
			if strings.Contains(e.msg, "no se toca") {
				fmt.Fprintf(p.salida, "  %s %s: %s\n", app, pl, e.msg)
				omitidas = append(omitidas, pl)
				continue
			}
			panic(e)
		}
		publicacion, hay := ficha["publicacion"]
		if !hay {
			publicacion = "AFTER_APPROVAL"
		}
		attrs := pyjson.O("copyright", k(ficha, "copyright"), "releaseType", publicacion)
		if version != "" {
			attrs = attrs.Con("versionString", version)
		}
		escribir(a, "appStoreVersions", attrs, nil, ks(v, "id"))
		hechas := map[string]string{}
		for _, l := range lista(a, "/v1/appStoreVersions/"+ks(v, "id")+"/appStoreVersionLocalizations?limit=200") {
			hechas[ks(l, "attributes", "locale")] = ks(l, "id")
		}
		for _, loc := range locs {
			attrs := pyjson.O(
				"description", p.textoDe(app, loc, "description"),
				"keywords", p.textoDe(app, loc, "keywords"),
				"promotionalText", p.textoDe(app, loc, "promotional_text"),
				"supportUrl", k(ficha, "soporte"),
				"marketingUrl", k(ficha, "marketing"),
			)
			if hecha, hay := hechas[loc]; hay {
				escribir(a, "appStoreVersionLocalizations", attrs, nil, hecha)
			} else {
				hechas[loc] = ks(escribir(a, "appStoreVersionLocalizations", attrs.Con("locale", loc), pyjson.O("appStoreVersion", rel("appStoreVersions", ks(v, "id"))), ""), "data", "id")
			}
		}
		// Las capturas, solo al idioma principal: la App Store las enseña en los demás.
		principal := ks(ficha, "idioma_principal")
		locPrincipal, hay := hechas[principal]
		if !hay {
			panic(&excepcion{errClave, reprCadena(principal)})
		}
		p.subirCapturas(a, locPrincipal, app, pl)
		pendientes = append(pendientes, pendiente{pl, ks(v, "id")})
		actualizadas = append(actualizadas, pl)
	}

	if len(actualizadas) == 0 && len(omitidas) > 0 && len(plataformas) == 1 {
		lanzar("%s: hay una versión en revisión o pendiente de publicar; no se toca", omitidas[0])
	}

	// --- Precio (gratis) y países: SOLO si no están puestos. Lo que el dueño haya elegido
	// en la web no se pisa.
	var hechos []string
	if precios := pedir(a, http.MethodGet, "/v1/appPriceSchedules/"+id+"/manualPrices?limit=1", nil, http.StatusNotFound); !verdad(precios, "data") {
		puntos := lista(a, "/v1/apps/"+id+"/appPricePoints?filter[territory]=ESP&limit=200")
		gratis := siguiente(puntos, func(pp map[string]any) bool {
			f, err := strconv.ParseFloat(strings.TrimSpace(ks(pp, "attributes", "customerPrice")), 64)
			if err != nil {
				panic(&excepcion{errValor, "could not convert string to float"})
			}
			return f == 0
		})
		pedir(a, http.MethodPost, "/v1/appPriceSchedules", pyjson.O(
			"data", pyjson.O(
				"type", "appPriceSchedules",
				"relationships", pyjson.O(
					"app", pyjson.O("data", rel("apps", id)),
					"baseTerritory", pyjson.O("data", rel("territories", "ESP")),
					"manualPrices", pyjson.O("data", []any{rel("appPrices", "${gratis}")}),
				),
			),
			"included", []any{pyjson.O(
				"type", "appPrices",
				"id", "${gratis}",
				"attributes", pyjson.O("startDate", nil),
				"relationships", pyjson.O("appPricePoint", pyjson.O("data", rel("appPricePoints", ks(gratis, "id")))),
			)},
		))
		hechos = append(hechos, "precio gratis")
	}
	if !appstore.Verdad(pedir(a, http.MethodGet, "/v1/apps/"+id+"/appAvailabilityV2", nil, http.StatusNotFound)) {
		paises := p.paisesPolitica(a)
		refs := make([]any, 0, len(paises))
		incluidos := make([]any, 0, len(paises))
		for _, t := range paises {
			refs = append(refs, rel("territoryAvailabilities", "${"+t+"}"))
		}
		for _, t := range paises {
			incluidos = append(incluidos, pyjson.O(
				"type", "territoryAvailabilities",
				"id", "${"+t+"}",
				"attributes", pyjson.O("available", true),
				"relationships", pyjson.O("territory", pyjson.O("data", rel("territories", t))),
			))
		}
		pedir(a, http.MethodPost, "/v2/appAvailabilities", pyjson.O(
			"data", pyjson.O(
				"type", "appAvailabilities",
				"attributes", pyjson.O("availableInNewTerritories", false),
				"relationships", pyjson.O(
					"app", pyjson.O("data", rel("apps", id)),
					"territoryAvailabilities", pyjson.O("data", refs),
				),
			),
			"included", incluidos,
		))
		hechos = append(hechos, fmt.Sprintf("%d países", len(paises)))
	}
	// Un contacto incompleto no impide terminar las dos plataformas, el precio y
	// los países. Los errores siguen siendo rojos y se identifican por plataforma.
	attrs := pyjson.O("demoAccountRequired", appstore.Verdad(kk(ficha, "revision", "cuenta_de_prueba")))
	// Los valores reales solo proceden de las variables secretas del dueño; si
	// faltan, se conserva lo que exista en App Store Connect.
	for _, dr := range datosRevision {
		if v := p.env(dr.variable); v != "" {
			attrs = attrs.Con(dr.campo, v)
		}
	}
	var erroresRevision []string
	for _, pe := range pendientes {
		e := atrapar(func() {
			attrsPlataforma := attrs.Con("notes", notasRevision(ficha, datos, pe.plataforma))
			if detalle := revisionDe(a, pe.version, false); appstore.Verdad(detalle) {
				escribir(a, "appStoreReviewDetails", attrsPlataforma, nil, ks(detalle, "id"))
			} else {
				escribir(a, "appStoreReviewDetails", attrsPlataforma, pyjson.O("appStoreVersion", rel("appStoreVersions", pe.version)), "")
			}
		}, errRuntime)
		if e != nil {
			erroresRevision = append(erroresRevision, pe.plataforma+": "+e.msg)
		}
	}
	var resumen []string
	if len(actualizadas) > 0 {
		resumen = append(resumen, strings.Join(actualizadas, " y "))
	}
	if len(omitidas) > 0 {
		resumen = append(resumen, "no se toca: "+strings.Join(omitidas, " y "))
	}
	plat := strings.Join(resumen, ", ")
	if len(resumen) == 0 {
		plat = strings.Join(plataformas, " y ")
	}
	if len(erroresRevision) > 0 {
		lanzar("textos, capturas, precio y países completados; reviewDetails pendiente: %s", strings.Join(erroresRevision, "; "))
	}
	var extra strings.Builder
	for _, h := range hechos {
		extra.WriteString(", " + h)
	}
	fmt.Fprintf(p.salida, "✓ %s: ficha en %d idiomas, capturas, categoría y edades (%s)%s\n", app, len(locs), plat, extra.String())
}

func (p *programa) comprobarSinFrancia(a api, id string) {
	disponibilidad := km(pedir(a, http.MethodGet, "/v1/apps/"+id+"/appAvailabilityV2", nil), "data")
	if !appstore.EsFalse(g(k(disponibilidad, "attributes"), "availableInNewTerritories")) {
		lanzar("no está desactivada la disponibilidad automática en territorios nuevos")
	}
	territorios := lista(a, "/v2/appAvailabilities/"+ks(disponibilidad, "id")+"/territoryAvailabilities?include=territory&fields[territoryAvailabilities]=available,territory&limit=200")
	var francia []map[string]any
	for _, t := range territorios {
		if esCadena(territorio(t), "FRA") {
			francia = append(francia, t)
		}
	}
	if len(francia) != 1 || !appstore.EsFalse(g(francia[0], "attributes", "available")) {
		lanzar("Francia no consta inequívocamente excluida en App Store Connect")
	}
}

// territorio es el id del territorio de una fila de disponibilidad, o nil.
func territorio(fila map[string]any) any { return g(fila, "relationships", "territory", "data", "id") }

// esBool dice si v es exactamente el booleano b (el `is` de Python con True/False).
func esBool(v any, b bool) bool {
	x, ok := v.(bool)
	return ok && x == b
}

// ajustarPaises lleva la disponibilidad ya creada a la política global (todos
// menos los excluidos).
//
// Primero lee todo; después, solo PATCH de las filas que cambian; al final
// relee y comprueba. No activa los territorios nuevos automáticos ni toca
// precio o ficha. Sin disponibilidad todavía, la crea --ficha.
//
//nolint:gocognit,gocyclo // leer, cambiar y releer, en el orden del guion.
func (p *programa) ajustarPaises(a api, app string, ficha map[string]any, _ []string, _ string) {
	id, _ := p.comprobarApp(a, app, ficha)
	disponibilidad := pedir(a, http.MethodGet, "/v1/apps/"+id+"/appAvailabilityV2", nil, http.StatusNotFound)
	if !verdad(disponibilidad, "data") {
		lanzar("sin disponibilidad todavía: pasa antes --ficha, que la crea con la política global")
	}
	d := k(disponibilidad, "data")
	if !appstore.EsFalse(g(k(d, "attributes"), "availableInNewTerritories")) {
		lanzar("la disponibilidad automática en territorios nuevos está activada; la política la quiere desactivada")
	}
	objetivo := map[string]bool{}
	for _, t := range p.paisesPolitica(a) {
		objetivo[t] = true
	}
	enObjetivo := func(t any) bool {
		s, ok := t.(string)
		return ok && objetivo[s]
	}
	ruta := "/v2/appAvailabilities/" + ks(d, "id") + "/territoryAvailabilities?include=territory&fields[territoryAvailabilities]=available,territory&limit=200"
	filas := lista(a, ruta)
	vistos := map[string]bool{}
	for _, f := range filas {
		if s, ok := territorio(f).(string); ok {
			vistos[s] = true
		}
	}
	var faltan []string
	for t := range objetivo {
		if !vistos[t] {
			faltan = append(faltan, t)
		}
	}
	slices.Sort(faltan)
	if len(faltan) > 0 {
		lanzar("App Store Connect no tiene fila de disponibilidad para: %s", strings.Join(faltan, " "))
	}
	type cambio struct {
		fila       string
		territorio any
		disponible bool
	}
	var cambios []cambio
	for _, f := range filas {
		t := territorio(f)
		if !esBool(g(f, "attributes", "available"), enObjetivo(t)) {
			cambios = append(cambios, cambio{ks(f, "id"), t, enObjetivo(t)})
		}
	}
	var rechazados []string
	for _, c := range cambios {
		if e := atrapar(func() {
			escribir(a, "territoryAvailabilities", pyjson.O("available", c.disponible), nil, c.fila)
		}, errRuntime); e != nil {
			rechazados = append(rechazados, pyStr(c.territorio)+": "+e.msg)
		}
	}
	finales := map[string]any{}
	for _, f := range lista(a, ruta) {
		// Una fila sin territorio no cuenta, como el `t is not None` del guion.
		if s, ok := territorio(f).(string); ok {
			finales[s] = g(f, "attributes", "available")
		}
	}
	var mal []string
	for t, v := range finales {
		if !esBool(v, objetivo[t]) {
			mal = append(mal, t)
		}
	}
	slices.Sort(mal)
	if len(rechazados) > 0 || len(mal) > 0 {
		sufijo := ""
		if len(rechazados) > 0 {
			sufijo = "; " + strings.Join(rechazados, "; ")
		}
		lanzar("países sin ajustar (%s)%s", strings.Join(mal, " "), sufijo)
	}
	if p.excluido("FRA") {
		p.sinFrancia(a, id)
	}
	var excluidos []string
	for _, t := range p.excluidos {
		if _, hay := finales[t]; hay {
			excluidos = append(excluidos, t)
		}
	}
	fmt.Fprintf(p.salida, "✓ %s: %d territorios disponibles, %d cambiados; excluidos %s\n", app, len(objetivo), len(cambios), strings.Join(excluidos, " "))
}

func comprobarBuildExento(build any) bool {
	at := k(build, "attributes")
	if !esCadena(g(at, "processingState"), "VALID") || !appstore.EsFalse(g(at, "expired")) || !esCadena(g(at, "buildAudienceType"), "APP_STORE_ELIGIBLE") {
		lanzar("el build no es válido, vigente y apto para App Store")
	}
	valor, hay := appstore.Map(at)["usesNonExemptEncryption"]
	if !hay || (valor != nil && !appstore.EsFalse(valor)) {
		lanzar("el cifrado ya tiene otra respuesta o no se pudo leer; no se sobrescribe")
	}
	return appstore.EsFalse(valor)
}

// completarExencion: solo null→false; política revisada, territorio real,
// todas las lecturas antes del primer PATCH.
//
//nolint:gocognit // preflight completo y luego cada build, como en el guion.
func (p *programa) completarExencion(a api, apps []string, ficha map[string]any, plataformas []string, version string) int {
	type destino struct {
		app, id, plataforma, build string
		respondido                 bool
	}
	var plan []destino
	var malas []string
	for _, app := range apps {
		e := atrapar(func() {
			id, _ := p.comprobarApp(a, app, ficha)
			p.sinFrancia(a, id)
			for _, pl := range plataformas {
				comprobarRevision(a, id, pl)
				builds := buildsDe(a, id, pl, version, true)
				if len(builds) == 0 {
					lanzar("%s: no hay build válido de %s", pl, version)
				}
				b := builds[0]
				respondido := comprobarBuildExento(b)
				if !respondido {
					declaracion := pedir(a, http.MethodGet, "/v1/builds/"+ks(b, "id")+"/appEncryptionDeclaration", nil, http.StatusNotFound)
					if verdad(declaracion, "data") {
						lanzar("%s: el build ya tiene una declaración de cifrado; no se modifica", pl)
					}
				}
				plan = append(plan, destino{app, id, pl, ks(b, "id"), respondido})
			}
		}, errRuntime, errClave, errTipo, errURL)
		if e != nil {
			p.aviso("✗ %s: %s", app, e.msg)
			malas = append(malas, app)
		}
	}
	if len(malas) > 0 {
		p.aviso("::error::preflight sin terminar: %s; ningún build modificado", strings.Join(malas, " "))
		return 1
	}

	for _, d := range plan {
		e := atrapar(func() {
			if !d.respondido {
				// Detectar cambios desde el preflight sin pisar otra respuesta o una revisión.
				p.sinFrancia(a, d.id)
				comprobarRevision(a, d.id, d.plataforma)
				respondido := comprobarBuildExento(k(pedir(a, http.MethodGet, "/v1/builds/"+d.build, nil), "data"))
				if !respondido {
					declaracion := pedir(a, http.MethodGet, "/v1/builds/"+d.build+"/appEncryptionDeclaration", nil, http.StatusNotFound)
					if verdad(declaracion, "data") {
						lanzar("apareció una declaración de cifrado; no se modifica")
					}
					escribir(a, "builds", pyjson.O("usesNonExemptEncryption", false), nil, d.build)
				}
				if !comprobarBuildExento(k(pedir(a, http.MethodGet, "/v1/builds/"+d.build, nil), "data")) {
					lanzar("Apple no confirma usesNonExemptEncryption=false tras la operación")
				}
			}
			fmt.Fprintf(p.salida, "✓ %s %s: %s, cifrado estándar exento confirmado; sin envío a revisión\n", d.app, d.plataforma, version)
		}, errRuntime, errClave, errTipo, errURL)
		if e != nil {
			p.aviso("✗ %s %s: %s; no se reintenta con otra respuesta ni se revierten builds anteriores", d.app, d.plataforma, e.msg)
			return 1
		}
	}
	return 0
}

func (p *programa) enviarARevision(a api, app string, ficha map[string]any, plataformas []string, version string) {
	id, _ := p.comprobarApp(a, app, ficha)
	for _, pl := range plataformas {
		// Antes de tocar nada: si ya hay una revisión viva, se deja como está.
		vivas := comprobarRevision(a, id, pl)
		v := versionEditable(a, id, pl, "")
		if vs := ks(v, "attributes", "versionString"); vs != version {
			lanzar("%s: la versión editable es %s, no %s: pasa antes --ficha --version %s", pl, vs, version, version)
		}
		builds := buildsDe(a, id, pl, version, true)
		if len(builds) == 0 {
			lanzar("%s: no hay ningún build válido de la %s en App Store Connect", pl, version)
		}
		build := builds[0]
		// Este emisor de fichas solo lee el cifrado: Xcode Cloud lo declara en el
		// Info.plist y la documentación se gestiona en App Store Connect con autorización.
		if g(k(build, "attributes"), "usesNonExemptEncryption") == nil {
			lanzar("%s: el build %s no tiene contestado el cuestionario de cifrado: se responde en App Store Connect (apps/fyne/appstore/README.md, «Cifrado»), no aquí", pl, pyStr(g(build, "attributes", "version")))
		}
		da := gm(revisionDe(a, ks(v, "id"), false), "attributes")
		var faltan []string
		for _, dr := range datosRevision {
			if (appstore.Verdad(kk(ficha, "revision", "cuenta_de_prueba")) || !strings.HasPrefix(dr.campo, "demoAccount")) && !appstore.Verdad(da[dr.campo]) {
				faltan = append(faltan, dr.campo)
			}
		}
		if len(faltan) > 0 {
			lanzar("%s: faltan campos para el revisor: %s; se completan en App Store Connect o con los secretos de GitHub Actions APPSTORE_CONTACTO_*/APPSTORE_DEMO_*", pl, strings.Join(faltan, ", "))
		}
		pedir(a, http.MethodPatch, "/v1/appStoreVersions/"+ks(v, "id")+"/relationships/build", pyjson.O("data", rel("builds", ks(build, "id"))))
		envio := primero(vivas, func(s map[string]any) bool { return esCadena(kk(s, "attributes", "state"), "READY_FOR_REVIEW") })
		if !appstore.Verdad(envio) {
			envio = km(escribir(a, "reviewSubmissions", pyjson.O("platform", pl), pyjson.O("app", rel("apps", id)), ""), "data")
		}
		escribir(a, "reviewSubmissionItems", nil, pyjson.O(
			"reviewSubmission", rel("reviewSubmissions", ks(envio, "id")),
			"appStoreVersion", rel("appStoreVersions", ks(v, "id")),
		), "")
		escribir(a, "reviewSubmissions", pyjson.O("submitted", true), nil, ks(envio, "id"))
		fmt.Fprintf(p.salida, "✓ %s %s: versión %s (build %s) ENVIADA A REVISIÓN\n", app, pl, version, pyStr(g(build, "attributes", "version")))
	}
}
