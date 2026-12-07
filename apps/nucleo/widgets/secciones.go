// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package widgets

import (
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// # El snapshot de cada sección de un conjunto
//
// Hasta ahora cada binario era UN producto y su snapshot se llamaba como su paquete:
// `widgets/eu.sytue.notes.json`. En las tiendas de Apple, Sytue One (`eu.sytue.one`)
// lleva dentro a Docus, Notes, Drive… como secciones (`apps/fyne/conjunto`), y cada una
// sigue teniendo su widget. La regla:
//
//   - el producto PRINCIPAL del binario, el de su `FyneApp.toml`, sigue en
//     `<bundle>.json`: lo que hay hoy no cambia de nombre, ni en las apps sueltas ni en
//     el Hub;
//   - cada sección de un conjunto, en `<bundle>.<producto>.json`:
//     `eu.sytue.one.notes.json`, con la clave del esquema de su producto (la de
//     `sytue-<producto>`).
//
// El nombre lo lee también la extensión de WidgetKit, que lo arma igual a partir de
// `SytueWidgetSecciones` de su Info.plist: si cambia aquí, cambia allí.
//
// Quien publica la sección es su Publicador, con la vista de NewViewSeccion (la suite de
// la sección, apps/fyne/sesion); se lee con ReadSeccion y se borra sola con
// ClearSeccionIf. Clear y ClearIf (salir, el bloqueo, otra identidad) borran todo lo que
// SnapshotDeFichero reconoce: el principal de cada binario y los de sus secciones.

// FicheroSnapshot es el nombre del fichero (sin carpeta) del snapshot que publica el
// binario `bundle` para su sección `seccion`. `seccion` vacía es el producto principal
// del binario: `<bundle>.json`. Si no, `<bundle>.<seccion>.json`, y `seccion` tiene que
// ser una clave de producto de la suite (api.EsProducto). Lo que no cumpla la regla es
// ErrInvalid: un nombre de fichero no se compone con lo que llegue.
func FicheroSnapshot(bundle, seccion string) (string, error) {
	if !bundlePattern.MatchString(bundle) {
		return "", ErrInvalid
	}
	if seccion == "" {
		return bundle + ".json", nil
	}
	if !esClaveDeSeccion(seccion) {
		return "", ErrInvalid
	}
	return bundle + "." + seccion + ".json", nil
}

// SnapshotDeFichero es la inversa de FicheroSnapshot: de quién es el fichero `nombre`
// de la carpeta de widgets. `seccion` sale vacía para el del producto principal. `ok` es
// false para lo que no siga la regla, que no es de ningún widget de la suite.
func SnapshotDeFichero(nombre string) (bundle, seccion string, ok bool) {
	base, esJSON := strings.CutSuffix(nombre, ".json")
	if !esJSON {
		return "", "", false
	}
	if bundlePattern.MatchString(base) {
		return base, "", true
	}
	i := strings.LastIndexByte(base, '.')
	if i < 0 || !bundlePattern.MatchString(base[:i]) || !esClaveDeSeccion(base[i+1:]) {
		return "", "", false
	}
	return base[:i], base[i+1:], true
}

// esClaveDeSeccion: una clave de producto de la suite en minúsculas ASCII, sin puntos,
// que es lo único que deja el nombre sin ambigüedad (`bundlePattern` ya fija que el
// paquete tiene exactamente tres partes).
func esClaveDeSeccion(producto string) bool {
	if producto == "" || !api.EsProducto(producto) {
		return false
	}
	for _, r := range producto {
		if r < 'a' || r > 'z' {
			return false
		}
	}
	return true
}
