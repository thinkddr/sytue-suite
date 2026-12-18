// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package jsonleer descodifica JSON en una pasada, para donde solo importa si se
// entendió o no.
package jsonleer

import (
	jsonv1 "encoding/json"
	"encoding/json/v2"
)

// opciones son las de encoding/json (nombres sin distinguir mayúsculas, nombres
// repetidos, UTF-8 inválido cambiado por U+FFFD…) menos una: la de comprobar la sintaxis
// del valor entero antes de descodificarlo.
var opciones = json.JoinOptions(jsonv1.DefaultOptionsV1(), jsonv1.ReportErrorsWithLegacySemantics(false))

// Leer es json.Unmarshal en una pasada. json.Unmarshal recorre el valor entero para
// comprobar su sintaxis y otra vez para descodificarlo: así un error de sintaxis no toca
// v. Al abrir Calendar con 20.000 eventos, cada iCal va dentro de tres JSON (la línea
// del diario, el registro y la fila), y esa primera pasada era el 8 % de la CPU (prueba
// de carga del almacén, §5.6).
//
// Acepta lo mismo que json.Unmarshal y deja lo mismo en v. Cambian dos cosas cuando
// falla: el tipo del error (jsontext.SyntacticError o json.SemanticError en vez de
// json.SyntaxError o json.UnmarshalTypeError), y que v puede quedar a medio rellenar.
// Por eso es para quien solo mira si el error es nil y, si no lo es, no usa v: con una
// variable nueva cada vez, o puesta a cero antes de volver a intentarlo (leerLinea, en
// el almacén).
func Leer(data []byte, v any) error { return json.Unmarshal(data, v, opciones) }
