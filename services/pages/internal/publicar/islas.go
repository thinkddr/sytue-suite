// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package publicar

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"sync"
)

//go:embed islas/tienda.js
var islaTiendaJS []byte

var (
	islasMu        sync.RWMutex
	islasEmbebidas = map[string][]byte{}
	hashIslaTienda string
)

func init() {
	sum := sha256.Sum256(islaTiendaJS)
	hashIslaTienda = hex.EncodeToString(sum[:8])
	RegistrarIsla(hashIslaTienda, islaTiendaJS)
}

// HashIslaTienda devuelve el hash de 16 caracteres hex del bundle de la tienda.
func HashIslaTienda() string {
	return hashIslaTienda
}

// RutaIslaTienda devuelve la ruta pública (o de vista previa) del script de la tienda.
func RutaIslaTienda(base string) string {
	return base + "/_astro/islas-" + hashIslaTienda + ".js"
}

// RegistrarIsla registra un bundle de islas bajo su hash de 16 caracteres hex.
func RegistrarIsla(hash16 string, contenido []byte) {
	islasMu.Lock()
	defer islasMu.Unlock()
	islasEmbebidas[hash16] = contenido
}

// BuscarIsla busca el código JS compilado de las islas por su hash de 16 caracteres.
// Devuelve nil, false si el hash no es conocido.
func BuscarIsla(hash16 string) ([]byte, bool) {
	islasMu.RLock()
	defer islasMu.RUnlock()
	b, ok := islasEmbebidas[hash16]
	return b, ok
}
