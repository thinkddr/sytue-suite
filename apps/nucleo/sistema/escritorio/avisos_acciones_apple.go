// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin

package escritorio

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// categoriaDe son los botones de un aviso para avisos_apple.go: en Apple van en una
// «categoría» registrada aparte, que el aviso nombra. El nombre sale de los propios botones:
// los mismos son siempre la misma, así que se registran tantas como juegos de botones hay (y
// una más si la persona cambia de idioma), y no una por aviso. Sin botones, vacíos los dos.
func categoriaDe(a []Accion) (nombre, botones string) {
	type boton struct {
		ID         string `json:"id"`
		Titulo     string `json:"titulo"`
		Texto      bool   `json:"texto"`
		Sugerencia string `json:"sugerencia"`
		Abre       bool   `json:"abre"`
	}
	ofrecidas := accionesOfrecidas(a)
	if len(ofrecidas) == 0 {
		return "", ""
	}
	b := make([]boton, len(ofrecidas))
	for i, x := range ofrecidas {
		b[i] = boton(x)
	}
	datos, err := json.Marshal(b)
	if err != nil {
		return "", ""
	}
	suma := sha256.Sum256(datos)
	return "sytue." + hex.EncodeToString(suma[:8]), string(datos)
}
