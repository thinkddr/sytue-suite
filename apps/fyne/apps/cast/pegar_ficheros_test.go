// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"context"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/portapapeles"
)

// Pegar vídeos copiados en el gestor de ficheros los pone a subir, como soltarlos; con otra
// cosa copiada, o sin sesión, Cast se queda donde estaba.
//
// VISTO EN ROJO (24-12-2026) sin apartar lo que no es un vídeo —pegar un PDF llevaba a «Subir»— y
// sin mirar si hay sesión.
func TestPegarVideosLosSube(t *testing.T) {
	t.Cleanup(func() { ficherosCopiados = portapapeles.Ficheros })
	for _, c := range []struct {
		sesion bool
		hay    []string
		suben  int
	}{
		{true, []string{fixtureWebM, "/x/acta.pdf"}, 1},
		{true, []string{"/x/acta.pdf"}, 0},
		{false, []string{fixtureWebM}, 0},
	} {
		ficherosCopiados = func(context.Context) []string { return c.hay }
		a, _ := appDePrueba(t, servicioCompleto(), c.sesion)
		a.Arrancar()
		antes := a.Ruta()
		a.pegarFicheros()
		if len(a.sub.preparados)+len(a.sub.cola) != c.suben || (a.Ruta() != antes) != (c.suben > 0) {
			t.Errorf("con sesión %v y %q: %d a subir, en %v", c.sesion, c.hay, len(a.sub.preparados), a.Ruta())
		}
	}
}
