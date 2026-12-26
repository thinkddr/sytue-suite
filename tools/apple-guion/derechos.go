// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"fmt"
	"maps"
	"unicode/utf8"
)

// derechosBase son los derechos con que firmar_ipa vuelve a firmar un .app que no
// trae los suyos: los del perfil embebido (App ID y equipo) sin depuración, y
// beta-reports-active si el perfil lo da. Sale con error si el perfil es de otra app.
func derechosBase(_ *entorno, args []string) error {
	perfilRuta, destino, appid := args[0], args[1], args[2]
	perfil, err := leerDict(perfilRuta)
	if err != nil {
		return err
	}
	ent, err := comoDict(obtener(perfil, "Entitlements", map[string]any{}), "Entitlements")
	if err != nil {
		return err
	}
	equipo, err := equipoDelPerfil(perfil, ent)
	if err != nil {
		return err
	}
	esperado := texto(equipo) + "." + appid
	id := ent["application-identifier"]
	if !verdadero(id) {
		id = ""
		if verdadero(equipo) {
			id = esperado
		}
	}
	if s, ok := id.(string); !verdadero(equipo) || !ok || s != esperado {
		return salir("::error::el perfil embebido no corresponde al App ID " + appid)
	}
	base := map[string]any{"application-identifier": id, "com.apple.developer.team-identifier": equipo, "get-task-allow": false}
	if esTrue(ent["beta-reports-active"]) {
		base["beta-reports-active"] = true
	}
	return escribirPlist(destino, base)
}

// equipoDelPerfil es `equipos[0] if equipos else ent.get(team-identifier, "")` con
// `equipos = perfil.get("TeamIdentifier") or []`.
func equipoDelPerfil(perfil, ent map[string]any) (any, error) {
	equipos := perfil["TeamIdentifier"]
	if !verdadero(equipos) {
		return obtener(ent, "com.apple.developer.team-identifier", ""), nil
	}
	switch x := equipos.(type) {
	case []any:
		return x[0], nil
	case string:
		r, _ := utf8.DecodeRuneInString(x)
		return string(r), nil
	case []byte:
		return int64(x[0]), nil
	}
	return nil, fmt.Errorf("TeamIdentifier es %T y no se puede indexar", equipos)
}

// fusionarDerechos es `derechos.update(adicionales)`: los de la sesión o del App
// Group de Sytue Office sobre los que ya trae el .app.
func fusionarDerechos(_ *entorno, args []string) error {
	destino, adicionales := args[0], args[1]
	derechos, err := leerDict(destino)
	if err != nil {
		return err
	}
	otros, err := leerDict(adicionales)
	if err != nil {
		return err
	}
	maps.Copy(derechos, otros)
	return escribirPlist(destino, derechos)
}

// dominiosAsociados pone `applinks:<host>` en los derechos, si el perfil tiene la
// capacidad Associated Domains: sin ella iOS rechaza instalar la app.
func dominiosAsociados(_ *entorno, args []string) error {
	perfilRuta, destino, appid, host := args[0], args[1], args[2], args[3]
	perfil, err := leerDict(perfilRuta)
	if err != nil {
		return err
	}
	tiene, err := contiene(obtener(perfil, "Entitlements", map[string]any{}), "com.apple.developer.associated-domains")
	if err != nil {
		return err
	}
	if !tiene {
		return salir("::error::el perfil de " + appid + " no tiene la capacidad Associated Domains: actívala en Apple Developer y regenera el perfil.")
	}
	derechos, err := leerDict(destino)
	if err != nil {
		return err
	}
	derechos["com.apple.developer.associated-domains"] = []any{"applinks:" + host}
	return escribirPlist(destino, derechos)
}
