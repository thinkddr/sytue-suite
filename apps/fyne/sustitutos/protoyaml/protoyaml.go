// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package protoyaml es lo único que LiveKit usa de buf.build/go/protoyaml: leer y escribir en
// YAML la configuración de su servidor (`RoomConfiguration`, `RoomEgress` y `RoomAgent`). Una app
// solo entra en una sala y nunca lo hace.
//
// El original trae para eso un validador con su lenguaje de expresiones (protovalidate, cel-go y
// antlr): 5 MB en cada ejecutable de Rooms y de Cast. Aquí se pasa por el JSON de protobuf, que
// ya está enlazado. Lo pone el `replace` de apps/fyne/go.mod, y
// tools/pruebasfyne/poda_metodos_test.go vigila que el original no vuelva.
package protoyaml

import (
	"encoding/json"

	"go.yaml.in/yaml/v3"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// MarshalOptions es cómo se escribe un mensaje.
type MarshalOptions struct {
	// UseProtoNames escribe los nombres del .proto (`empty_timeout`) y no los de JSON.
	UseProtoNames bool
}

// Marshal escribe el mensaje en JSON, que es también YAML.
func (o MarshalOptions) Marshal(mensaje proto.Message) ([]byte, error) {
	return protojson.MarshalOptions{UseProtoNames: o.UseProtoNames}.Marshal(mensaje)
}

// Unmarshal lee en el mensaje un documento YAML.
func Unmarshal(datos []byte, mensaje proto.Message) error {
	var v any
	if err := yaml.Unmarshal(datos, &v); err != nil {
		return err
	}
	enJSON, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return protojson.Unmarshal(enJSON, mensaje)
}
