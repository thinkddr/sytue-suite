// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/local"
)

// TestLosTextosDeBasesEstanEnTodosLosIdiomas: los textos propios de Bases tienen las
// MISMAS claves en los 26 idiomas (PLAN §5.14, C-12), con los huecos del inglés en su
// orden.
// VISTO EN ROJO (2026-12-06): quitando «migrar.fallo» del sueco, «sv: falta
// "migrar.fallo"».
func TestLosTextosDeBasesEstanEnTodosLosIdiomas(t *testing.T) {
	for _, f := range (local.Propios{Base: textos, Traducciones: traducciones}).Faltan() {
		t.Error(f)
	}
}

// TestLosTextosDeBasesLaLlamanPorSuNombre: los avisos de la migración dicen el nombre de
// la app, el de su marca, en los 26 idiomas (ADR 0103).
// VISTO EN ROJO (2026-12-28): con «Sytue Bases» en el estonio, «et: migrar.fallo no la
// llama "Sytue Dashboards"».
func TestLosTextosDeBasesLaLlamanPorSuNombre(t *testing.T) {
	for _, clave := range []string{"migrar.texto", "migrar.fallo"} {
		textosDe := map[string]string{"es": textos[clave][0], "en": textos[clave][1]}
		for idioma, propios := range traducciones {
			textosDe[string(idioma)] = propios[clave]
		}
		for idioma, texto := range textosDe {
			if !strings.Contains(texto, iconos.Bases.Nombre()) {
				t.Errorf("%s: %s no la llama %q: %s", idioma, clave, iconos.Bases.Nombre(), texto)
			}
		}
	}
}
