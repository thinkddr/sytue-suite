// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
)

// Las pruebas no leen el portapapeles de quien las corre.
func init() { ficherosCopiados = func(context.Context) []string { return nil } }

// Pegar en el cuerpo unos ficheros copiados en el gestor de ficheros los adjunta, y no escribe
// sus nombres, que es el texto que ponen al lado.
//
// VISTO EN ROJO (24-12-2026) sin preguntar por los ficheros: entraba «acta.txt» en el cuerpo.
func TestPegarFicherosLosAdjunta(t *testing.T) {
	acta := filepath.Join(t.TempDir(), "acta.txt")
	_ = os.WriteFile(acta, []byte("hola"), 0o600)
	deVerdad := ficherosCopiados
	t.Cleanup(func() { ficherosCopiados = deVerdad })
	ficherosCopiados = func(context.Context) []string { return []string{acta} }
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.LeerHTML = func() (string, error) { return "<b>acta.txt</b>", nil }
	b.abrirRedactor(Borrador{Para: "grace@example.org"})
	r := b.redaccion.r
	pegarEnElCuerpo(r, "acta.txt")
	if len(r.B.Adjuntos) != 1 || r.B.Adjuntos[0].Nombre != "acta.txt" || r.B.Cuerpo != "" {
		t.Errorf("adjuntos %d, cuerpo %q", len(r.B.Adjuntos), r.B.Cuerpo)
	}
}
