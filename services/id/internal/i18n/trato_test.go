// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package i18n

import (
	"maps"
	"regexp"
	"slices"
	"testing"
)

// Cada idioma trata a la persona de una sola forma en todo Sytue ID: el alemán de
// du, como la mayor parte de su catálogo, y el rumano de dumneavoastră, como la
// mayor parte del suyo. Se mezclaban: la sección «Seguridad» de /account, la baja
// de la cuenta y el consentimiento hablaban de Sie entre pantallas que tuteaban, y
// las del desbloqueo del cifrado tuteaban en rumano entre pantallas de usted. Un
// cambio de trato a mitad de una página se nota más que cualquier otra cosa de una
// traducción.
//
// Las excepciones son las que tienen la marca sin ser trato, y se comparan por
// IGUALDAD: una que deje de tenerla tiene que salir de aquí.
//
// VISTO EN ROJO (2026-12-14): sobre los catálogos de antes, 56 textos, 30 en alemán y
// 26 en rumano; por ejemplo, «de security.note_pw_ok cambia de trato: "Ihr Passwort
// wurde geändert und Ihre anderen Sitzungen wurden beendet."» y «ro e2e.title cambia
// de trato: "Se deblochează datele tale"». Con una excepción de más, «de login.title
// ya no tiene la marca: sobra en las excepciones».
func TestCadaIdiomaTrataDeUnaSolaForma(t *testing.T) {
	marcas := map[string]*regexp.Regexp{
		// Sie y sus posesivos con mayúscula; «Sie» a principio de frase también es
		// «ellos», y por eso están las excepciones.
		"de": palabras(`Sie|Ihr|Ihre|Ihren|Ihrem|Ihrer|Ihres|Ihnen`),
		// Las formas de tú: posesivos, pronombres y verbos en segunda del singular,
		// también los reflexivos de botón («Autentifică-te»). El imperativo sin
		// pronombre de un botón («Adaugă», «Salvează») es la forma corriente de los
		// botones también en el catálogo de usted, y no cuenta.
		"ro": palabras(`tău|ta|tale|tăi|îți|poți|ești|vei|introdu|[\p{L}]+-ți|[\p{L}]+-te`),
	}
	excepciones := map[string]bool{
		"de common.privacy_notice":   true, // «Sie sind […] verschlüsselt»: ellos, los datos
		"de delete.personal":         true, // «„Ihre Daten“» es el nombre de la sección en el portal
		"de security.codes_replaced": true, // «Sie ersetzen»: ellos, los códigos nuevos
	}
	hay := map[string]bool{}
	for clave, trads := range catalogo {
		for idioma, marca := range marcas {
			if marca.MatchString(trads[idioma]) {
				hay[idioma+" "+clave] = true
			}
		}
	}
	if !maps.Equal(hay, excepciones) {
		for _, k := range slices.Sorted(maps.Keys(hay)) {
			if !excepciones[k] {
				t.Errorf("%s cambia de trato: %q", k, catalogo[k[3:]][k[:2]])
			}
		}
		for _, k := range slices.Sorted(maps.Keys(excepciones)) {
			if !hay[k] {
				t.Errorf("%s ya no tiene la marca: sobra en las excepciones", k)
			}
		}
	}
}

// palabras casa cualquiera de las formas como palabra entera. El \b de regexp solo
// sabe de letras ASCII: con él, «ta» casaba dentro de «poșta».
func palabras(formas string) *regexp.Regexp {
	return regexp.MustCompile(`(?:^|[^\p{L}-])(?:` + formas + `)(?:$|[^\p{L}-])`)
}
