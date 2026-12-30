// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package protoyaml

import (
	"encoding/json"
	"testing"

	"google.golang.org/protobuf/types/descriptorpb"
)

// TestSustitutoProtoyaml comprueba la lectura y escritura YAML del sustituto local:
// conserva los nombres del .proto (`UseProtoNames`) y rechaza campos desconocidos.
func TestSustitutoProtoyaml(t *testing.T) {
	var campo descriptorpb.FieldDescriptorProto
	if err := Unmarshal([]byte("name: reunion\njson_name: reunion_json\nnumber: 3\n"), &campo); err != nil {
		t.Fatal(err)
	}
	if campo.GetName() != "reunion" || campo.GetJsonName() != "reunion_json" || campo.GetNumber() != 3 {
		t.Fatalf("leído: %v", &campo)
	}
	escrita, err := MarshalOptions{UseProtoNames: true}.Marshal(&campo)
	if err != nil {
		t.Fatal(err)
	}
	var vuelta map[string]any
	if err := json.Unmarshal(escrita, &vuelta); err != nil {
		t.Fatal(err)
	}
	if vuelta["name"] != "reunion" || vuelta["json_name"] != "reunion_json" || vuelta["number"] != float64(3) {
		t.Fatalf("escrita:\n%s", escrita)
	}
	if err := Unmarshal([]byte("no_existe: 1\n"), &campo); err == nil {
		t.Fatal("un campo que no existe se da por bueno")
	}
}
