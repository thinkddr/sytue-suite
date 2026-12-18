// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package jsonleer

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

type interior struct {
	Valor string `json:"valor"`
}

type muestra struct {
	Nombre   string            `json:"nombre"`
	Numero   int8              `json:"numero"`
	Datos    []byte            `json:"datos"`
	Cruda    json.RawMessage   `json:"cruda"`
	Fecha    time.Time         `json:"fecha"`
	Dentro   *interior         `json:"dentro,omitempty"`
	Lista    []string          `json:"lista"`
	Mapa     map[string]int    `json:"mapa"`
	Opcional *string           `json:"opcional"`
	Interfaz any               `json:"interfaz"`
	Varios   map[string]string `json:"-"`
}

// Leer acepta lo mismo que json.Unmarshal y deja lo mismo: se comparan los dos con
// entradas válidas, inválidas y las que encoding/json admite y la semántica de v2 no
// (nombres en otras mayúsculas, repetidos, UTF-8 inválido).
//
// VISTO EN ROJO (2026-12-06): con las opciones de v2 (json.Unmarshal de
// encoding/json/v2 sin opciones) fallan «nombre en mayúsculas», «nombre repetido» y
// «UTF-8 inválido»: json.Unmarshal los acepta y Leer no.
func TestLeerAceptaYDejaLoMismoQueUnmarshal(t *testing.T) {
	casos := map[string]string{
		"válido":                   `{"nombre":"a","numero":3,"datos":"aGVsbG8=","cruda":{"x":[1,2]},"fecha":"2026-12-06T10:00:00Z","dentro":{"valor":"v"},"lista":["a","b"],"mapa":{"k":1},"opcional":"o","interfaz":{"n":1.5}}`,
		"vacío":                    `{}`,
		"null":                     `null`,
		"campo desconocido":        `{"nombre":"a","otro":{"y":[true,null]}}`,
		"nombre en mayúsculas":     `{"NOMBRE":"a","Numero":2}`,
		"nombre repetido":          `{"nombre":"a","nombre":"b"}`,
		"UTF-8 inválido":           "{\"nombre\":\"a\xffb\"}",
		"escapes":                  `{"nombre":"é\n\"","cruda":"x"}`,
		"cortado al final":         `{"nombre":"a",`,
		"cortado en una cadena":    `{"nombre":"a`,
		"datos tras el valor":      `{"nombre":"a"} x`,
		"dos valores":              `{} {}`,
		"tipo que no es":           `{"numero":"3"}`,
		"número que no cabe":       `{"numero":300}`,
		"base64 inválido":          `{"datos":"%%%"}`,
		"fecha inválida":           `{"fecha":"ayer"}`,
		"escape inválido":          `{"nombre":"\x"}`,
		"coma de más":              `{"nombre":"a",}`,
		"nada":                     ``,
		"tipo mal y sintaxis mal":  `{"numero":"3","nombre":`,
		"error en lo desconocido":  `{"otro":[1,}`,
		"cruda inválida":           `{"cruda":{"x":}`,
		"tipo mal tras uno bueno":  `{"nombre":"a","lista":"no"}`,
		"valor suelto":             `"hola"`,
		"espacios alrededor":       " \n\t{\"nombre\":\"a\"} \n",
		"mapa con valor que no es": `{"mapa":{"k":"uno"}}`,
	}
	for nombre, entrada := range casos {
		t.Run(nombre, func(t *testing.T) {
			var antes, ahora muestra
			errAntes := json.Unmarshal([]byte(entrada), &antes)
			errAhora := Leer([]byte(entrada), &ahora)
			if (errAntes == nil) != (errAhora == nil) {
				t.Fatalf("json.Unmarshal: %v; Leer: %v", errAntes, errAhora)
			}
			if errAntes == nil && !reflect.DeepEqual(antes, ahora) {
				t.Fatalf("json.Unmarshal deja %+v; Leer, %+v", antes, ahora)
			}
		})
	}
}
