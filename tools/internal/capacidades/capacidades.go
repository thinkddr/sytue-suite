// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package capacidades consulta o registra en App Store Connect los App ID y las
// capacidades de las extensiones WidgetKit (App Groups y Data Protection) y, con
// el despertar del widget en iOS (SYTUE_DESPERTAR_APPLE), Push Notifications en
// el App ID del host, nunca en la extensión, que no recibe avisos.
//
// Es lo que era apps/fyne/scripts/apple-widgets.py (su CLI es tools/apple-widgets)
// y lo que apple-perfiles reutiliza de él: Buscar, LeerCapacidades y Completa.
// No crea certificados, perfiles, grupos ni miembros: Apple exige asociar el App
// Group en Developer Portal, y la firma comprueba después el perfil resultante.
//
// Las respuestas se recorren en el orden en que las escribe Apple
// (pyjson.Objeto), porque el diagnóstico de Data Protection lista las claves
// tal como llegan. Un dato que falta o no tiene el tipo esperado corta con la
// misma excepción que cortaba el guion (Excepcion), y cada llamador la atrapa
// donde la atrapaba el original.
package capacidades

import (
	"encoding/json"
	"net/url"
	"regexp"
	"slices"
	"strconv"

	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// API es lo que se usa de App Store Connect: la `lista` y el `escribir` de la
// clase Apple de Python (appstore.Ordenada en producción).
type API interface {
	Lista(ruta string) ([]any, error)
	Escribir(tipo string, attrs, rels pyjson.Objeto, id string) (pyjson.Objeto, error)
}

// Buscar es el App ID con ese identificador exacto, o nil.
func Buscar(api API, identificador string) pyjson.Objeto {
	resultados := Debe(api.Lista("/v1/bundleIds?" + url.Values{"filter[identifier]": {identificador}}.Encode()))
	var encontrados []any
	for _, r := range resultados {
		if Igual(Get(Get(r, "attributes", pyjson.Objeto{}), "identifier", nil), identificador) {
			encontrados = append(encontrados, r)
		}
	}
	if len(encontrados) > 1 {
		Lanzar(ErrRuntime, "%s: Apple devuelve más de un App ID exacto", identificador)
	}
	if len(encontrados) == 0 {
		return nil
	}
	return Dict(encontrados[0])
}

// Proteccion son los settings de Data Protection Complete que se envían.
func Proteccion() []any {
	return []any{pyjson.O("key", "DATA_PROTECTION_PERMISSION_LEVEL",
		"options", []any{pyjson.O("key", "COMPLETE_PROTECTION", "enabled", true)})}
}

// todosDict dice si v es una lista de diccionarios.
func todosDict(v any) ([]any, bool) {
	l, ok := v.([]any)
	if !ok {
		return nil, false
	}
	for _, x := range l {
		if _, ok := x.(pyjson.Objeto); !ok {
			return nil, false
		}
	}
	return l, true
}

// Completa dice si la capacidad leída autoriza Data Protection Complete y nada más.
func Completa(capacidad any) bool {
	attrs := Get(capacidad, "attributes", nil)
	var settings any
	if a, ok := attrs.(pyjson.Objeto); ok {
		settings = Get(a, "settings", nil)
	}
	lista, ok := todosDict(settings)
	if !ok {
		return false
	}
	var niveles []any
	for _, s := range lista {
		if Igual(Get(s, "key", nil), "DATA_PROTECTION_PERMISSION_LEVEL") {
			niveles = append(niveles, s)
		}
	}
	if len(niveles) != 1 {
		return false
	}
	opciones, ok := todosDict(Get(niveles[0], "options", nil))
	if !ok || len(opciones) == 0 {
		return false
	}
	// GET puede proyectar sólo la opción seleccionada, sin el booleano opcional
	// del esquema de Apple. Se acepta únicamente esta forma observada exacta;
	// POST/PATCH siguen enviando enabled:true y el CMS debe autorizar Complete.
	if unica := Dict(opciones[0]); len(opciones) == 1 && len(unica) == 1 && unica[0].Clave == "key" {
		return Igual(unica[0].Valor, "COMPLETE_PROTECTION")
	}
	var claves []string
	var habilitadas []any
	for _, o := range opciones {
		enabled, esBool := Get(o, "enabled", nil).(bool)
		if !esBool {
			return false
		}
		clave, esTexto := Get(o, "key", nil).(string)
		if !esTexto || slices.Contains(claves, clave) {
			return false
		}
		claves = append(claves, clave)
		if enabled {
			habilitadas = append(habilitadas, clave)
		}
	}
	return Igual(habilitadas, []any{"COMPLETE_PROTECTION"})
}

// Capacidades son las de un App ID por capabilityType, en el orden de Apple.
type Capacidades []Capacidad

// Capacidad es una capacidad leída y su capabilityType.
type Capacidad struct {
	Tipo  any
	Valor any
}

// Get es capacidades.get(tipo).
func (c Capacidades) Get(tipo string) any {
	for _, x := range c {
		if Igual(x.Tipo, tipo) {
			return x.Valor
		}
	}
	return nil
}

// Tiene es `tipo in capacidades`.
func (c Capacidades) Tiene(tipo string) bool {
	return slices.ContainsFunc(c, func(x Capacidad) bool { return Igual(x.Tipo, tipo) })
}

// LeerCapacidades son las capacidades del App ID; una repetida es un error.
func LeerCapacidades(api API, bundle pyjson.Objeto, identificador string) Capacidades {
	id, ok := Item(bundle, "id").(string)
	if !ok {
		Lanzar(ErrTipo, "can only concatenate str (not \"%s\") to str", NombreTipo(Item(bundle, "id")))
	}
	campos := url.Values{"fields[bundleIdCapabilities]": {"capabilityType,settings"}}.Encode()
	existentes := Debe(api.Lista("/v1/bundleIds/" + id + "/bundleIdCapabilities?" + campos))
	capacidades := make(Capacidades, 0, len(existentes))
	for _, capacidad := range existentes {
		clave := Get(Get(capacidad, "attributes", pyjson.Objeto{}), "capabilityType", nil)
		switch clave.(type) {
		case pyjson.Objeto, []any:
			Lanzar(ErrTipo, "unhashable type: '%s'", NombreTipo(clave))
		}
		if slices.ContainsFunc(capacidades, func(x Capacidad) bool { return Igual(x.Tipo, clave) }) {
			Lanzar(ErrRuntime, "%s: capacidad repetida %s", identificador, Texto(clave))
		}
		capacidades = append(capacidades, Capacidad{clave, capacidad})
	}
	return capacidades
}

var claveLegible = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,79}$`)

// clave es la clave si es un identificador corto; si no, solo su tipo.
func clave(v any) any {
	if s, ok := v.(string); ok && claveLegible.MatchString(s) {
		return s
	}
	return "<" + NombreTipo(v) + ">"
}

func claves(v any) []any {
	o, ok := v.(pyjson.Objeto)
	if !ok {
		return []any{}
	}
	r := []any{}
	for _, p := range o[:min(len(o), 16)] {
		r = append(r, clave(p.Clave))
	}
	return r
}

// habilitada es el valor de `enabled` si es de los esperados; si no, su tipo.
func habilitada(v any) any {
	switch x := v.(type) {
	case nil, bool:
		return x
	case json.Number:
		if EsEntero(x) {
			if n, err := x.Int64(); err == nil && (n == 0 || n == 1) {
				return json.Number(strconv.FormatInt(n, 10))
			}
		}
	case string:
		if slices.Contains([]string{"true", "false", "0", "1"}, x) {
			return x
		}
	}
	return "<" + NombreTipo(v) + ">"
}

// primeros son los n primeros de una lista; nada si no es una lista.
func primeros(v any, n int) []any {
	l, _ := v.([]any)
	return l[:min(len(l), n)]
}

// DiagnosticoProteccion es solo la estructura y las opciones de Data
// Protection; nunca IDs, nombres ni descripciones.
func DiagnosticoProteccion(capacidades Capacidades) pyjson.Objeto {
	observadas := make([]any, 0, min(len(capacidades), 32))
	for _, c := range capacidades[:min(len(capacidades), 32)] {
		observadas = append(observadas, clave(c.Tipo))
	}
	capacidad := capacidades.Get("DATA_PROTECTION")
	resultado := pyjson.O("present", capacidad != nil, "observedCapabilityTypes", observadas)
	if _, ok := capacidad.(pyjson.Objeto); !ok {
		return resultado
	}
	attrs := Get(capacidad, "attributes", nil)
	if _, ok := attrs.(pyjson.Objeto); !ok {
		return resultado.Con("attributesType", NombreTipo(attrs))
	}
	settings := Get(attrs, "settings", nil)
	lista := []any{}
	for _, setting := range primeros(settings, 8) {
		if _, ok := setting.(pyjson.Objeto); !ok {
			lista = append(lista, pyjson.O("type", NombreTipo(setting)))
			continue
		}
		opciones := Get(setting, "options", nil)
		datos := []any{}
		for _, opcion := range primeros(opciones, 8) {
			if _, ok := opcion.(pyjson.Objeto); !ok {
				datos = append(datos, pyjson.O("type", NombreTipo(opcion)))
				continue
			}
			enabled := Get(opcion, "enabled", nil)
			datos = append(datos, pyjson.O("key", clave(Get(opcion, "key", nil)), "keys", claves(opcion),
				"enabled", habilitada(enabled), "enabledType", NombreTipo(enabled)))
		}
		lista = append(lista, pyjson.O("key", clave(Get(setting, "key", nil)), "keys", claves(setting),
			"optionsType", NombreTipo(opciones), "options", datos))
	}
	return resultado.Con("attributeKeys", claves(attrs)).Con("settingsType", NombreTipo(settings)).Con("settings", lista)
}

// Requerida es una capacidad que hace falta y, si los lleva, sus settings.
type Requerida struct {
	Tipo     string
	Settings []any // nil: basta con que exista
}

// Asegurar lee y, con escribir, completa las capacidades de un App ID. Es
// idempotente. Devuelve las capacidades persistidas (GET) y las requeridas que
// ya están bien.
func Asegurar(api API, bundle pyjson.Objeto, identificador string, requeridas []Requerida, escribir bool) (Capacidades, []string) {
	capacidades := LeerCapacidades(api, bundle, identificador)
	mutado := false
	for _, r := range requeridas {
		actual := capacidades.Get(r.Tipo)
		if Verdadero(actual) && (r.Settings == nil || Completa(actual)) {
			continue
		}
		if escribir {
			attrs := pyjson.O("capabilityType", r.Tipo)
			if r.Settings != nil {
				attrs = attrs.Con("settings", r.Settings)
			}
			if Verdadero(actual) {
				// escribir() de Python: con un id falso es un POST sin relación.
				id := ""
				if v := Item(actual, "id"); Verdadero(v) {
					id = Texto(v)
				}
				Debe(api.Escribir("bundleIdCapabilities", attrs, nil, id))
			} else {
				Debe(api.Escribir("bundleIdCapabilities", attrs,
					pyjson.O("bundleId", pyjson.O("type", "bundleIds", "id", Item(bundle, "id"))), ""))
			}
			mutado = true
		}
	}
	if mutado {
		// Apple puede omitir settings en el POST/PATCH. Sólo el GET acredita
		// la configuración persistida, nunca el payload que hemos enviado.
		capacidades = LeerCapacidades(api, bundle, identificador)
	}
	disponibles := []string{}
	for _, r := range requeridas {
		if actual := capacidades.Get(r.Tipo); Verdadero(actual) && (r.Settings == nil || Completa(actual)) {
			disponibles = append(disponibles, r.Tipo)
		}
	}
	return capacidades, disponibles
}

// App es lo que Registrar necesita de una app del catálogo.
type App struct {
	Clave  string // el directorio de apps/fyne/cmd
	ID     string // el App ID del host
	Nombre string // [Details] Name
}

func tipos(requeridas []Requerida) []string {
	r := make([]string, 0, len(requeridas))
	for _, x := range requeridas {
		r = append(r, x.Tipo)
	}
	return r
}

// Registrar consulta (o, con escribir, registra) el App ID de la extensión
// WidgetKit de app y sus capacidades. push: el despertar del widget en iOS pide
// Push Notifications en el App ID del HOST, que es quien recibe el aviso.
func Registrar(api API, app App, escribir bool, grupo string, push bool) pyjson.Objeto {
	host := Buscar(api, app.ID)
	if host == nil {
		Lanzar(ErrRuntime, "%s: falta el App ID del host; no se crea automáticamente", app.Clave)
	}
	plataforma := Item(Item(host, "attributes"), "platform")
	if !slices.ContainsFunc([]any{"IOS", "MAC_OS", "UNIVERSAL"}, func(p any) bool { return Igual(p, plataforma) }) {
		Lanzar(ErrRuntime, "%s: plataforma del host desconocida", app.Clave)
	}
	movil := Igual(plataforma, "IOS") || Igual(plataforma, "UNIVERSAL")
	identificador := app.ID + ".widgets"
	var extension any
	if e := Buscar(api, identificador); e != nil {
		extension = e
	}
	if Verdadero(extension) && !Igual(Item(Item(extension, "attributes"), "platform"), plataforma) {
		Lanzar(ErrRuntime, "%s: plataforma distinta del host", identificador)
	}
	// El host primero: sin su Push el perfil de iOS no autoriza `aps-environment`.
	// POST sólo con capabilityType (settings es opcional y Push no tiene ninguno).
	var requeridasHost []Requerida
	if push && movil {
		requeridasHost = []Requerida{{Tipo: "PUSH_NOTIFICATIONS"}}
	}
	disponiblesHost := []string{}
	if len(requeridasHost) > 0 {
		_, disponiblesHost = Asegurar(api, host, app.ID, requeridasHost, escribir)
	}
	if !Verdadero(extension) && escribir {
		attrs := pyjson.O("identifier", identificador, "name", app.Nombre+" Widgets", "platform", plataforma)
		if semilla := Get(Item(host, "attributes"), "seedId", nil); Verdadero(semilla) {
			attrs = attrs.Con("seedId", semilla)
		}
		extension = Item(Debe(api.Escribir("bundleIds", attrs, nil, "")), "data")
	}
	requeridas := []Requerida{{Tipo: "APP_GROUPS"}}
	if movil {
		requeridas = append(requeridas, Requerida{Tipo: "DATA_PROTECTION", Settings: Proteccion()})
	}
	var capacidades Capacidades
	disponibles := []string{}
	if Verdadero(extension) {
		capacidades, disponibles = Asegurar(api, Dict(extension), identificador, requeridas, escribir)
	}
	return pyjson.O("app", app.Clave, "widget", identificador, "platform", plataforma,
		"registered", extension != nil, "capabilities", disponibles,
		"requiredCapabilities", tipos(requeridas), "group", grupo,
		"host", app.ID, "hostCapabilities", disponiblesHost,
		"hostRequiredCapabilities", tipos(requeridasHost),
		"registrationReady", extension != nil && len(disponibles) == len(requeridas) && len(disponiblesHost) == len(requeridasHost),
		"dataProtectionDiagnostic", DiagnosticoProteccion(capacidades),
		"groupAssociationVerified", false, "profileRequired", true)
}
