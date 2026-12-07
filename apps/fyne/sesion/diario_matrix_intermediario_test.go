// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"os"
	"regexp"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// El intermediario de Android (SesionTrabajo.PRODUCTOS_CON_DIARIO) solo deja que
// retengan la salida los registros de los productos que siguen con diario de Matrix.
// Es Java y no puede importar ProductoConMatrix, así que se comparan aquí: cuando Mail
// deje Matrix (ADR 0091, fase D), una lista sin la otra haría que el intermediario
// siguiera pidiendo «Descartar» por un diario que ya no se envía, o que dejara de
// contar uno que sí.
//
// VISTO EN ROJO (2026-12-06), con «rooms» quitado de la lista de Java:
// «SesionTrabajo.java cuenta [mail] y ProductoConMatrix [mail rooms]».
func TestElIntermediarioCuentaLosMismosDiariosQueGo(t *testing.T) {
	java, err := os.ReadFile("../android/java/eu/sytue/nativo/SesionTrabajo.java")
	if err != nil {
		t.Fatal(err)
	}
	lista := regexp.MustCompile(`PRODUCTOS_CON_DIARIO = \{([^}]*)\}`).FindSubmatch(java)
	if lista == nil {
		t.Fatal("SesionTrabajo.java ya no declara PRODUCTOS_CON_DIARIO")
	}
	citados := regexp.MustCompile(`"([^"]*)"`).FindAllSubmatch(lista[1], -1)
	enJava := make([]string, 0, len(citados))
	for _, producto := range citados {
		enJava = append(enJava, string(producto[1]))
	}
	var enGo []string
	for _, producto := range storage.Products() {
		if ProductoConMatrix(producto) {
			enGo = append(enGo, producto)
		}
	}
	slices.Sort(enJava)
	slices.Sort(enGo)
	if !slices.Equal(enJava, enGo) {
		t.Fatalf("SesionTrabajo.java cuenta %v y ProductoConMatrix %v", enJava, enGo)
	}
}
