// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"errors"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Con la organización fusionándose no ha fallado nada: se dice que hay que esperar, sin
// rojo. Lo demás sí es un fallo, con la frase de quien llama.
func TestAvisarFalloDistingueLaFusion(t *testing.T) {
	b, _ := buzonDePrueba(t, servicioDeEjemplo())
	for _, c := range []struct {
		err   error
		clave string
		tono  ui.TonoAviso
	}{
		{api.ErrFusionEnCurso, "vault.releaseMerging", ui.AvisoInfo},
		{errors.New("sin red"), "error.move", ui.AvisoPeligro},
	} {
		b.avisarFallo(c.err, "error.move", nil)
		avisos := b.P.Avisos.Avisos()
		if len(avisos) != 1 {
			t.Fatalf("%v: %d avisos y tocaba 1", c.err, len(avisos))
		}
		if a := avisos[0]; a.Titulo != b.P.T.T(c.clave, nil) || a.Tono != c.tono {
			t.Errorf("%v: aviso %q con tono %v", c.err, a.Titulo, a.Tono)
		}
		b.P.Avisos.Descartar(avisos[0])
	}
}
