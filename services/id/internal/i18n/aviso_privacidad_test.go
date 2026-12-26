// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package i18n

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// El aviso de privacidad del pie de Sytue ID es el mismo texto que el del pie de
// www (footer.privacyNotice en apps/frontend/apps/www/src/i18n/messages) y que el de
// la portada del portal (privacy.notice en apps/frontend/apps/portal/src/i18n/messages),
// que es el que se corrigió cuando los avisos con la app cerrada empezaron a enseñar el
// aparato y la hora al servicio de push (ADR 0039). Sytue ID y el portal se habían
// quedado con la versión de antes en los 26 idiomas: decían que los datos solo salen de
// la infraestructura europea para cobrar y en las integraciones, y un texto legal que no
// se cumple es peor que una excepción escrita.
//
// Se compara sin retocar nada, también en alemán: cada idioma trata a la persona de la
// misma forma en toda la suite (trato_test.go aquí y trato.test.ts en la web), así que
// el texto es el mismo carácter a carácter.
//
// VISTO EN ROJO (2026-12-14): con el catalogo.go de antes de que www tuviera la frase
// del push fallaron los 26 idiomas; por ejemplo, «es: el aviso de Sytue ID no es el de
// www: "No vendemos tus datos […] para cobrarte y en las integraciones que tú actives,
// […]"». Con la comparación ampliada al portal fallaron de nuevo los 26 por el portal
// («es: el aviso de Sytue ID no es el del portal») y el alemán también contra www, que
// trata de Sie: «de: el aviso de Sytue ID no es el de www: "Wir verkaufen deine Daten
// […]"».
func TestElAvisoDePrivacidadEsElDeWww(t *testing.T) {
	webs := []struct{ nombre, dir, clave string }{
		{"www", filepath.Join("..", "..", "..", "..", "apps", "frontend", "apps", "www", "src", "i18n", "messages"), "footer.privacyNotice"},
		{"portal", filepath.Join("..", "..", "..", "..", "apps", "frontend", "apps", "portal", "src", "i18n", "messages"), "privacy.notice"},
	}
	for _, w := range webs {
		for _, loc := range Locales {
			fuente, err := os.ReadFile(filepath.Join(w.dir, loc+".ts"))
			if err != nil {
				t.Fatalf("%s: no se encuentra el catálogo de %s (%v): ¿se movió de sitio? la comparación habría quedado desactivada", loc, w.nombre, err)
			}
			web, ok := cadenaTS(string(fuente), w.clave)
			if !ok {
				t.Fatalf("%s: el catálogo de %s no tiene %s", loc, w.nombre, w.clave)
			}
			if got := T(loc, "common.privacy_notice"); got != web {
				t.Errorf("%s: el aviso de Sytue ID no es el %s:\n  Sytue ID: %q\n  %s: %q", loc, delDe(w.nombre), got, w.nombre, web)
			}
		}
	}
}

// delDe es «del portal» o «de www», para que el mensaje se lea bien.
func delDe(nombre string) string {
	if nombre == "portal" {
		return "del portal"
	}
	return "de " + nombre
}

// cadenaTS saca el valor de una clave de un catálogo de la web ('clave': 'texto' o
// "texto", en la misma línea o en la siguiente, como lo deja Prettier).
func cadenaTS(fuente, clave string) (string, bool) {
	_, resto, ok := strings.Cut(fuente, "'"+clave+"':")
	if !ok {
		return "", false
	}
	resto = strings.TrimLeft(resto, " \t\r\n")
	if resto == "" || (resto[0] != '\'' && resto[0] != '"') {
		return "", false
	}
	comilla := resto[0]
	var b strings.Builder
	for i := 1; i < len(resto); i++ {
		switch c := resto[i]; {
		case c == '\\' && i+1 < len(resto):
			i++
			switch resto[i] {
			case 'n':
				b.WriteByte('\n')
			default:
				b.WriteByte(resto[i])
			}
		case c == comilla:
			return b.String(), true
		default:
			b.WriteByte(c)
		}
	}
	return "", false
}
