// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"maps"
	"regexp"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// TestLosErroresSonLosDeLaWeb compara `erroresPDF` con `ERRORES` de `pdf/errores.ts`, por
// IGUALDAD y en los dos sentidos. Un código que solo traduce uno de los dos sale crudo en
// el otro —o, desde que la frase del motor no se enseña, como el genérico—, y es justo lo
// que no se ve hasta que alguien se encuentra ese fallo.
func TestLosErroresSonLosDeLaWeb(t *testing.T) {
	t.Parallel()
	fuente := webref.Read(t, "apps/frontend/packages/office/src/pdf/errores.ts")
	mismoMapa(t, mapaDeLaWeb(t, fuente, "ERRORES", 20), erroresPDF)
	// Y lo que un campo de firma exige y no se cumplió, que va por su `requirement`.
	mismoMapa(t, mapaDeLaWeb(t, fuente, "REQUISITOS_DEL_CAMPO", 5), requisitosDelCampo)
}

// mapaDeLaWeb lee el `Record<string, DocsKey>` que se llama `nombre`.
func mapaDeLaWeb(t *testing.T, fuente, nombre string, minimo int) map[string]string {
	t.Helper()
	bloque := regexp.MustCompile(`(?s)\b` + nombre + `: Record<string, DocsKey> = \{(.*?)\n\};`).FindStringSubmatch(fuente)
	if bloque == nil {
		t.Fatalf("errores.ts ya no tiene %s: ¿ha cambiado su forma?", nombre)
	}
	web := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^\s+([a-z_]+): '(pdf\.[a-zA-Z.]+)',`).FindAllStringSubmatch(bloque[1], -1) {
		web[m[1]] = m[2]
	}
	if len(web) < minimo {
		t.Fatalf("solo %d códigos leídos de %s: ¿ha cambiado su forma?", len(web), nombre)
	}
	return web
}

func mismoMapa(t *testing.T, web, aqui map[string]string) {
	t.Helper()
	if maps.Equal(web, aqui) {
		return
	}
	var faltan, sobran []string
	for k, v := range web {
		if aqui[k] != v {
			faltan = append(faltan, k+"→"+v)
		}
	}
	for k, v := range aqui {
		if web[k] != v {
			sobran = append(sobran, k+"→"+v)
		}
	}
	slices.Sort(faltan)
	slices.Sort(sobran)
	t.Errorf("los mapas de errores no son el mismo.\nla web y aquí no: %v\naquí y la web no: %v", faltan, sobran)
}
