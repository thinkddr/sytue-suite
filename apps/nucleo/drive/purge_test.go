// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// Un contenido con una revisión que no se entiende no se borra: no se sabe qué huella
// tiene, y por la huella se busca quién lo usa. El resto de unusedBodies se prueba con una
// bóveda entera en storage/vaultfiles.
func TestBodySumsNoDejaBorrarLoQueNoSeEntiende(t *testing.T) {
	bodies := map[string]bodySummary{"raro": {}, "normal": {}}
	revision := func(object, metadata string) storage.ObjectVersion {
		return storage.ObjectVersion{ObjectID: object, Commit: storage.ObjectCommit{Metadata: []byte(metadata)}}
	}
	sums := bodySums(storage.AtomicCatalogSnapshot{History: []storage.ObjectVersion{
		revision("normal", `{"size_bytes":3,"sha256":"aa"}`),
		revision("raro", `{"size_bytes":4,"sha256":"bb"}`),
		revision("raro", `{"size_bytes":"cuatro"}`),
		revision("ajeno", `{"size_bytes":5,"sha256":"cc"}`),
	}}, bodies)
	if _, stays := bodies["raro"]; stays || len(bodies) != 1 {
		t.Fatalf("se borraría %v", bodies)
	}
	if !sums[3]["aa"] || sums[5] != nil {
		t.Fatalf("las huellas que buscar son %v", sums)
	}
}
