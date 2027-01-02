// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package traidos dice qué documentos de este equipo vinieron de Sytue y siguen como vinieron.
//
// Lo apunta `local/traer` al traerlos y lo lee `local/subir` para no volver a llevarlos. Va
// aparte porque `traer` enlaza la fototeca del sistema (`carrete`), y `subir` está en apps que
// no la piden: en Apple, enlazarla sin explicar para qué es motivo de rechazo.
package traidos

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
)

// Fichero es el nombre de la memoria de lo traído, en la raíz de Drive (traer/memoria.go).
const Fichero = ".traido-de-sytue.json"

// PrefijoOrigen es con lo que empieza el origen (`SourceRef`) de un documento traído.
const PrefijoOrigen = "sytue:"

// Documentos son los que se trajeron de Sytue, con la huella de cómo quedaron.
type Documentos map[string]string

// LeerDocumentos los lee de la memoria de la carpeta drive; sin ella, o ilegible, ninguno.
func LeerDocumentos(drive string) Documentos {
	out := Documentos{}
	datos, err := os.ReadFile(filepath.Join(drive, Fichero)) //nolint:gosec // G304: la nuestra
	if err != nil {
		return out
	}
	var m struct {
		V          int `json:"v"`
		Documentos map[string]*struct {
			Producto string `json:"producto"`
			ID       string `json:"id"`
			A        string `json:"a"`
		} `json:"documentos"`
	}
	if json.Unmarshal(datos, &m) != nil || m.V != 1 {
		return out
	}
	for _, d := range m.Documentos {
		if d != nil && d.Producto != "" && d.ID != "" {
			out[d.Producto+"/"+d.ID] = d.A
		}
	}
	return out
}

// SigueIgual dice si el documento id de producto vino de Sytue y su contenido es el que trajo.
func (t Documentos) SigueIgual(producto, id, contenido string) bool {
	a := t[producto+"/"+id]
	return a != "" && a == HuellaCorta([]byte(contenido))
}

// HuellaCorta es la de unos bytes en la memoria de lo traído: la mitad del SHA-256, en
// hexadecimal (sobra para saber si algo cambió, y la memoria de miles de eventos o correos se
// queda en poco).
func HuellaCorta(datos []byte) string {
	suma := sha256.Sum256(datos)
	return hex.EncodeToString(suma[:16])
}
