// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"encoding/json"
	"strings"
)

// El remite con el que empieza un sobre de Docus (`recuerdos.ts`), si se ha pedido que se recuerde.
// Es de quien escribe y no sale de este equipo: vive en el almacén por persona.

const claveRemite = "sytue-docus-remite"

// Remite es el guardado; "" si no se ha pedido.
func Remite() string {
	var s string
	if Personal == nil || json.Unmarshal([]byte(Personal.Leer(claveRemite)), &s) != nil {
		return ""
	}
	return s
}

// FijarRemite lo guarda; "" lo olvida.
func FijarRemite(s string) {
	if Personal == nil {
		return
	}
	if strings.TrimSpace(s) == "" {
		Personal.Poner(claveRemite, "")
		return
	}
	if datos, err := json.Marshal(s); err == nil {
		Personal.Poner(claveRemite, string(datos))
	}
}
