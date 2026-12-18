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
// www (footer.privacyNotice en apps/frontend/apps/www/src/i18n/messages), que es el
// que se corrigió cuando los avisos con la app cerrada empezaron a enseñar el
// aparato y la hora al servicio de push (ADR 0039). El de Sytue ID se había quedado
// con la versión de antes en los 26 idiomas: decía que los datos solo salen de la
// infraestructura europea para cobrar y en las integraciones, y un texto legal que
// no se cumple es peor que una excepción escrita.
//
// La única diferencia es el trato en alemán: Sytue ID tutea en todo su catálogo
// (trato_test.go) y www todavía no. Se compara después de pasar a du las cinco
// formas de Sie del texto de www, así que un cambio de contenido en alemán también
// se ve.
//
// VISTO EN ROJO (2026-12-14): con el catalogo.go de antes de este cambio fallaron
// los 26 idiomas; por ejemplo, «es: el aviso de Sytue ID no es el de www: "No
// vendemos tus datos […] para cobrarte y en las integraciones que tú actives, […]";
// en www, "[…] para cobrarte, para avisarte con la app cerrada (el servicio de push
// solo ve tu aparato y la hora, nunca el contenido) y en las integraciones […]"».
func TestElAvisoDePrivacidadEsElDeWww(t *testing.T) {
	aDu := strings.NewReplacer(
		"Wir verkaufen Ihre Daten", "Wir verkaufen deine Daten",
		"um Sie bei geschlossener App", "um dich bei geschlossener App",
		"nur Ihr Gerät", "nur dein Gerät",
		"die Sie aktivieren", "die du aktivierst",
		"bittet Sie der", "bittet dich der",
	)
	dir := filepath.Join("..", "..", "..", "..", "apps", "frontend", "apps", "www", "src", "i18n", "messages")
	for _, loc := range Locales {
		fuente, err := os.ReadFile(filepath.Join(dir, loc+".ts"))
		if err != nil {
			t.Fatalf("%s: no se encuentra el catálogo de www (%v): ¿se movió de sitio? la comparación habría quedado desactivada", loc, err)
		}
		web, ok := cadenaTS(string(fuente), "footer.privacyNotice")
		if !ok {
			t.Fatalf("%s: el catálogo de www no tiene footer.privacyNotice", loc)
		}
		if loc == "de" {
			web = aDu.Replace(web)
		}
		if got := T(loc, "common.privacy_notice"); got != web {
			t.Errorf("%s: el aviso de Sytue ID no es el de www:\n  Sytue ID: %q\n  www:      %q", loc, got, web)
		}
	}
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
