// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"fmt"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// Lo eliminado del todo (eliminar.go) deja en el catálogo sus commits, sin contenido en
// el servidor. Aquí está lo que lo distingue, que sale siempre del catálogo y nunca de un
// fallo al leer: un registro que falta no se ve igual en la web que en la app nativa.

// errEliminado: el documento existió y se eliminó del todo. Envuelve ErrNotFound: para
// casi todos es lo mismo que si no estuviera.
var errEliminado = fmt.Errorf("%w: eliminado del todo", ErrNotFound)

// eliminado dice si el objeto consta como eliminado. Con que lo diga una cabeza basta,
// aunque otra lo cambiara a la vez (storage.DeletedWins).
func eliminado(s storage.AtomicCatalogSnapshot, object string) bool {
	return slices.ContainsFunc(s.Heads, func(head storage.ObjectVersion) bool {
		return head.ObjectID == object && head.Commit.State == "deleted"
	})
}

// sinContenido son las revisiones cuyo contenido puede no estar ya en el servidor: las
// anteriores a la eliminación de su objeto, aunque después se guardara otra vez, y las
// anteriores a la actual del documento de plantillas (borrarVersionesDePlantillas). object
// limita la respuesta a un objeto; vacío, todos.
func sinContenido(s storage.AtomicCatalogSnapshot, object string) map[storage.Reference]bool {
	faltan := map[storage.Reference]bool{}
	plantillas := objectID("templates", "templates")
	// La historia va de padres a hijos: hacia atrás, cada versión llega cuando ya se sabe
	// si algo posterior la dejó sin contenido.
	for _, version := range slices.Backward(s.History) {
		if object != "" && version.ObjectID != object {
			continue
		}
		if version.Commit.State == "deleted" || version.ObjectID == plantillas || faltan[version.Reference] {
			for _, parent := range version.Commit.Parents {
				faltan[parent] = true
			}
		}
	}
	return faltan
}
