// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"os"
	"path/filepath"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

// TestUnAdjuntoQueMailNoDibujaSeVeConElSistema: lleva «Ver» solo donde hay Vista rápida, y su
// copia se borra al cerrarla. Una imagen sigue en la vista de Mail, que no la deja en el disco.
// VISTO EN ROJO sin pasar `borrar`.
func TestUnAdjuntoQueMailNoDibujaSeVeConElSistema(t *testing.T) {
	const docx = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	if adjuntoSeVe("acta.docx", docx) || !adjuntoSeVe("foto.png", "image/png") {
		t.Fatal("sin Vista rápida se ve lo de siempre, y nada más")
	}
	hay, ver := hayVistaRapida, vistaRapida
	t.Cleanup(func() { hayVistaRapida, vistaRapida = hay, ver })
	hayVistaRapida = func() bool { return true }
	var rutas []string
	var cerrar func()
	vistaRapida = func(r []string, _ int, alCerrar func()) error { rutas, cerrar = r, alCerrar; return nil }
	if !adjuntoSeVe("acta.docx", docx) {
		t.Error("con Vista rápida, el .docx no lleva «Ver»")
	}
	b := &Buzon{Lanzar: func(f func()) { f() }}
	b.verEnElSistema(AdjuntoVisible{Adjunto: eml.Adjunto{Nombre: "../acta.docx", Tipo: docx, Datos: []byte("PK")}})
	if len(rutas) != 1 || filepath.Base(rutas[0]) != "acta.docx" {
		t.Fatalf("se enseña %v", rutas)
	}
	if d, err := os.ReadFile(rutas[0]); err != nil || string(d) != "PK" {
		t.Errorf("con %q (%v)", d, err)
	}
	cerrar()
	if _, err := os.Stat(rutas[0]); !os.IsNotExist(err) {
		t.Errorf("al cerrar, la copia sigue en el disco (%v)", err)
	}
}
