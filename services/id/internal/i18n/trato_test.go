// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package i18n

import (
	"maps"
	"regexp"
	"slices"
	"testing"
)

// Cada idioma trata a la persona de una sola forma en todo Sytue ID, y es la misma
// que en el resto de la suite (docs/CONVENTIONS.md y trato.test.ts en la web): el
// alemán de Sie y el rumano de dumneavoastră. Se mezclaban: la sección «Seguridad»
// de /account, la baja de la cuenta y el consentimiento hablaban de Sie entre
// pantallas que tuteaban, y las del desbloqueo del cifrado tuteaban en rumano entre
// pantallas de usted. Un cambio de trato a mitad de una página se nota más que
// cualquier otra cosa de una traducción, y también al pasar de Sytue ID al portal.
//
// El alemán se había unificado primero en du, siguiendo la mayoría de este
// catálogo; pero la web entera, que es casi todo lo que se lee después de entrar,
// trata de Sie (1.895 textos con Sie frente a 567 con du), y CONVENTIONS.md fija
// Sie para el alemán. Pasó a Sie.
//
// Las excepciones son las que tienen la marca sin ser trato, y se comparan por
// IGUALDAD: una que deje de tenerla tiene que salir de aquí.
//
// VISTO EN ROJO (2026-12-14): las marcas de du no conocían los imperativos cortos, y
// el alta de la cuenta seguía tuteando sin que esto lo viera; con ellos, sobre ese
// catálogo, 4 textos: signup.username_taken («Versuch es mit einem anderen»),
// signup.sms_failed, signup.code_wrong y signup.code_expired («Beginn die
// Kontoerstellung von vorn»). Antes, con las marcas de du sobre el catálogo que tuteaba,
// 142 textos en alemán; por ejemplo, «de account.mfa_required cambia de trato: "Diese
// Anwendung erfordert die Bestätigung in zwei Schritten. Aktiviere sie unten und melde
// dich erneut an."». Antes, con las marcas de Sie sobre los catálogos
// mezclados, 56 textos, 30 en alemán y 26 en rumano («ro e2e.title cambia de trato:
// "Se deblochează datele tale"»), y con una excepción de más, «de login.title ya no
// tiene la marca: sobra en las excepciones».
func TestCadaIdiomaTrataDeUnaSolaForma(t *testing.T) {
	marcas := map[string]*regexp.Regexp{
		// Las formas de du: pronombres, posesivos y verbos en segunda del singular,
		// también con mayúscula a principio de frase, y los imperativos de du que
		// abren una frase («Melde dich», «Versuche es erneut»), también los cortos
		// («Versuch es», «Prüf die Nummer», «und versuch es», «Beginn die
		// Kontoerstellung»). «Versuch» y «Beginn» solos son también sustantivos, y
		// por eso van con lo que los sigue.
		"de": palabras(`[Dd]u|[Dd]ein|[Dd]eine|[Dd]einen|[Dd]einem|[Dd]einer|[Dd]eines|dich|dir|kannst|musst|hast|bist|willst|möchtest|solltest|wirst|darfst|brauchst|siehst|findest|bekommst|weißt|[Vv]ersuche|[Pp]rüfe|Warte|Öffne|Melde|Wähle|Gib|Verwende|Nutze|Klicke|Bestätige|Lade|Kopiere|Füge|Wende|Lege|Bewahre|Scanne|Tippe|Richte|Aktiviere|Erstelle|Sieh|Lies|Geh|Gehe|[Vv]ersuch es|[Pp]rüf|Beginn (?:die|den|das|von)`),
		// Las formas de tú: posesivos, pronombres y verbos en segunda del singular,
		// también los reflexivos de botón («Autentifică-te»). El imperativo sin
		// pronombre de un botón («Adaugă», «Salvează») es la forma corriente de los
		// botones también en el catálogo de usted, y no cuenta.
		"ro": palabras(`tău|ta|tale|tăi|îți|poți|ești|vei|introdu|[\p{L}]+-ți|[\p{L}]+-te`),
	}
	excepciones := map[string]bool{}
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
