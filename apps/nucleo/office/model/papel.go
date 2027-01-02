// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	_ "embed"
	"encoding/json"
	"strings"
	"sync"
)

// Lo que el papel dice y no está en el libro —«Total», «% acumulado», «Gráfico: …»— va en el
// idioma de quien lo pide. Son claves de la web, con su mismo texto (`papel_test.go` lo compara
// con el catálogo que se saca de ella).

//go:embed papel.json
var papelJSON []byte

var textosPapel = sync.OnceValue(func() (m map[string]map[string]string) {
	if err := json.Unmarshal(papelJSON, &m); err != nil {
		panic("model: papel.json: " + err.Error()) // lo atrapa el test, nunca llega a producción
	}
	return m
})

// textoPapel es el texto de esa clave en `idioma`, con sus variables («{title}») puestas: pares
// de nombre y valor.
func textoPapel(idioma, clave string, vars ...string) string {
	s := enIdioma(textosPapel(), idioma, clave)
	for i := 0; i+1 < len(vars); i += 2 {
		s = strings.ReplaceAll(s, "{"+vars[i]+"}", vars[i+1])
	}
	return s
}
