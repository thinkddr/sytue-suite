// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/merge"
)

// El renombrado usa el mismo motor que la fusión, así que hereda su contrato: el
// DSN de cada base se deriva del de Sytue ID cambiando SOLO el nombre de la base.
// Si eso se rompiera, el renombrado escribiría en la base equivocada en vez de
// fallar, que es el peor modo posible.
func TestRenameOrgUsaElMismoContratoDeDSNQueLaFusion(t *testing.T) {
	// Se comprueba a través del paquete merge para que un cambio allí rompa aquí
	// también: son la misma operación sobre las mismas filas.
	if !strings.Contains(strings.Join(merge.Services, ","), "mail") {
		t.Fatal("el renombrado no recorrería la base de correo")
	}
	// Y el destino nunca se construye a mano: si el DSN no es una URL, falla en
	// vez de adivinar.
	if _, err := merge.DSNForDatabase("host=localhost dbname=id", "mail"); err == nil {
		t.Error("un DSN key=value debería rechazarse, no adivinarse")
	}
}

// D2: si el renombrado no se puede hacer, la CLI lo dice entero y deja claro que el
// nombre nuevo sigue libre, que es lo que el operador necesita saber para decidir.
//
// VISTO EN ROJO (2026-12-07): con el motivo fijo, un servicio sin comprobar salía
// como «hay datos que esta versión no sabe mover»; y sin el Texto del informe, la
// línea de Matrix no aparecía.
func TestRenameNoSoportadoDiceQueNoSeHaReservadoNada(t *testing.T) {
	bloqueado := (&renameNoSoportado{to: "nueva", informe: merge.Informe{
		Blockers: []merge.Bloqueo{{Org: "source", Service: "rooms", Product: "mail", Kind: merge.TipoMatrix, People: 1, Rows: 1, Tables: []string{"matrix_storage_rooms"}}},
	}}).Error()
	for _, want := range []string{"no soportado: hay datos que esta versión no sabe mover", `no se ha reservado "nueva"`, "Matrix de Rooms", "matrix_storage_rooms"} {
		if !strings.Contains(bloqueado, want) {
			t.Errorf("falta %q en %q", want, bloqueado)
		}
	}
	sinMirar := (&renameNoSoportado{to: "nueva", informe: merge.Informe{
		Problems: []merge.Problema{{Service: "hub", Kind: "sin_conexion", Detail: "connection refused"}},
	}}).Error()
	if !strings.HasPrefix(sinMirar, "no comprobado:") || !strings.Contains(sinMirar, "vuelve a intentarlo") || !strings.Contains(sinMirar, "hub: sin conexión") {
		t.Errorf("servicio sin comprobar: %q", sinMirar)
	}
}

// Segunda revisión de D2, hallazgo 9: lo que no se ha comprobado no es «no
// soportado», y solo se manda reintentar si se puede pasar solo. Una tabla sin
// política o un índice que no se sabe comprobar salen igual cada vez.
//
// VISTO EN ROJO (2026-12-07): el mensaje empezaba por «no soportado» sin ningún
// bloqueo, y no distinguía lo pasajero de lo que sale igual cada vez.
func TestRenameNoComprobadoNoEsNoSoportadoNiSiempreReintentar(t *testing.T) {
	for _, kind := range []string{"sin_politica", merge.ProblemaClaveNoComprobable, merge.ProblemaErrorPersistente} {
		msg := (&renameNoSoportado{to: "nueva", informe: merge.Informe{
			Problems: []merge.Problema{{Service: "hub", Kind: "sin_conexion"}, {Service: "drive", Kind: kind, Detail: "x"}},
		}}).Error()
		if strings.Contains(msg, "no soportado") || strings.Contains(msg, "vuelve a intentarlo") || !strings.Contains(msg, "reintentar no lo cambia") {
			t.Errorf("%s: %q", kind, msg)
		}
	}
}

// Con bloqueos y además algo muerto, el error dice primero lo que bloquea y lo
// muerto después, bajo su propia cabecera: no es un bloqueo más.
//
// VISTO EN ROJO (2026-12-13): la línea de copias que la fusión borra salía seguida
// de la de Matrix, bajo «no soportado».
func TestRenameNoSoportadoSeparaLoQueNoBloquea(t *testing.T) {
	informe := merge.Informe{
		Blockers: []merge.Bloqueo{{Org: "source", Service: "rooms", Product: "rooms", Kind: merge.TipoMatrix, People: 1, Rows: 1, Tables: []string{"matrix_storage_rooms"}}},
		Dead:     []merge.Muerta{{Org: "source", Service: "notes", Product: "notes", Kind: merge.TipoCopia, People: 1, Rows: 2, Purge: true, Tables: []string{"notes_private_storage_snapshot"}}},
	}
	msg := (&renameNoSoportado{to: "nueva", informe: informe}).Error()
	cabecera := strings.Index(msg, cabeceraDeLoMuerto)
	matrix, muerta := strings.Index(msg, "matrix_storage_rooms"), strings.Index(msg, "notes_private_storage_snapshot")
	if cabecera < 0 || matrix < 0 || muerta < 0 || matrix > cabecera || cabecera > muerta {
		t.Fatalf("lo muerto no va aparte, después de los bloqueos: %q", msg)
	}
	informe.Dead = nil
	if strings.Contains((&renameNoSoportado{to: "nueva", informe: informe}).Error(), cabeceraDeLoMuerto) {
		t.Fatal("sin nada muerto sale la cabecera de lo muerto")
	}
}
