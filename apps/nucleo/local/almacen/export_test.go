// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package almacen

import (
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// AntesDeBarrer pone, durante la prueba, lo que pasa entre renombrar el diario y barrer
// los objetos al compactar (nil: nada).
func AntesDeBarrer(t *testing.T, f func() error) {
	t.Helper()
	if f == nil {
		f = func() error { return nil }
	}
	antes := antesDeBarrer
	antesDeBarrer = f
	t.Cleanup(func() { antesDeBarrer = antes })
}

// Reescribir anota en el diario, como haría otra instancia, una línea que pone r bajo la
// referencia ref (StorageObjectTail).
func Reescribir(p *Puerto, ref storage.Reference, r storage.Record) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.anotar(linea{Tipo: "registro", Ref: ref, Registro: &r})
}
