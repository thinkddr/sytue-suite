// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/plist"
)

// perfilCandidato es el filtro de `apple-firma.sh perfil`: lee de la entrada el
// perfil ya verificado (`apple-perfil decodificar`) y, si es de distribución,
// vigente y de ese App ID y plataforma, imprime `<CreationDate>\t<Name>\t<ruta>`
// para que el guion se quede con el más nuevo. Una entrada que no es un plist
// (el perfil no se pudo verificar) no imprime nada y sale bien.
func perfilCandidato(e *entorno, args []string) error {
	id, ruta, mac := args[0], args[1], args[2]
	datos, err := io.ReadAll(e.entrada)
	if err != nil {
		return err
	}
	v, err := plist.Leer(datos)
	if err != nil {
		return nil //nolint:nilerr // `except Exception: sys.exit(0)`
	}
	p, err := comoDict(v, "el perfil")
	if err != nil {
		return err
	}
	d, err := comoDict(obtener(p, "Entitlements", map[string]any{}), "Entitlements")
	if err != nil {
		return err
	}
	appid := d["application-identifier"]
	if !verdadero(appid) {
		appid = d["com.apple.application-identifier"]
	}
	if !verdadero(appid) {
		appid = ""
	}
	depura := d["get-task-allow"]
	if !verdadero(depura) {
		depura = d["com.apple.security.get-task-allow"]
	}
	vale, err := esCandidato(e, p, appid, depura, id, mac)
	if err != nil || !vale {
		return err
	}
	creado, ok := p["CreationDate"].(time.Time)
	if !ok {
		return fmt.Errorf("CreationDate es %T, no una fecha", p["CreationDate"])
	}
	nombre, ok := p["Name"]
	if !ok {
		return fmt.Errorf("KeyError: 'Name'")
	}
	fmt.Fprintf(e.salida, "%s\t%s\t%s\n", isoformat(creado, "T"), texto(nombre), ruta)
	return nil
}

// esCandidato son las condiciones del original, en su orden (con `and`, la primera
// que falla corta, y lo que no llega a mirarse no puede fallar).
func esCandidato(e *entorno, p map[string]any, appid, depura any, id, mac string) (bool, error) {
	s, ok := appid.(string)
	if !ok {
		return false, fmt.Errorf("el App ID del perfil es %T", appid)
	}
	if _, sufijo, hay := strings.Cut(s, "."); hay {
		s = sufijo
	}
	if s != id {
		return false, nil
	}
	plataformas := obtener(p, "Platform", []any{})
	var bien bool
	var err error
	if mac != "" {
		bien, err = contiene(plataformas, "OSX")
	} else if bien, err = contiene(plataformas, "iOS"); err == nil && !bien {
		bien, err = contiene(plataformas, "IOS")
	}
	if err != nil || !bien {
		return false, err
	}
	if _, ok := p["ProvisionedDevices"]; ok {
		return false, nil
	}
	if verdadero(p["ProvisionsAllDevices"]) != (mac == "developerid") || verdadero(depura) {
		return false, nil
	}
	caduca, ok := p["ExpirationDate"].(time.Time)
	if !ok {
		return false, fmt.Errorf("ExpirationDate es %T, no una fecha", p["ExpirationDate"])
	}
	return caduca.After(ahoraIngenuo(e.ahora())), nil
}

// ahoraIngenuo es `datetime.datetime.now()`: la hora LOCAL sin zona, que el original
// comparaba con la ExpirationDate de plistlib, que es UTC sin zona. Se compara igual,
// a propósito (un perfil se da por caducado tantas horas antes como el Mac esté por
// delante de UTC), para que este filtro elija lo mismo que elegía.
func ahoraIngenuo(t time.Time) time.Time {
	l := t.Local()
	return time.Date(l.Year(), l.Month(), l.Day(), l.Hour(), l.Minute(), l.Second(), l.Nanosecond()/1000*1000, time.UTC)
}

// notariaEstado es la lectura de `notarytool info --output-format json` en
// sondear-notaria: imprime el estado si la respuesta es la de ESE envío y el estado
// es uno de los conocidos; si no, sale con 1 sin decir nada (no se imprime una
// respuesta arbitraria de Apple).
func notariaEstado(e *entorno, args []string) error {
	datos, err := io.ReadAll(e.entrada)
	if err != nil {
		return &fin{codigo: 1}
	}
	var r map[string]any
	if err := json.Unmarshal(datos, &r); err != nil || r == nil {
		return &fin{codigo: 1}
	}
	id, ok := obtener(r, "id", "").(string)
	estado, _ := r["status"].(string)
	// str.lower() de los dos, no EqualFold: el plegado de Unicode no es el mismo.
	mismo := strings.ToLower(id) == strings.ToLower(args[0]) //nolint:gocritic,staticcheck // equalFold, SA6005
	if !ok || !mismo || !slices.Contains([]string{"Accepted", "In Progress", "Invalid"}, estado) {
		return &fin{codigo: 1}
	}
	fmt.Fprintln(e.salida, estado)
	return nil
}
