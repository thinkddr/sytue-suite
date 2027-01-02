// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package storage

import (
	"encoding/json"
	"math/rand/v2"
	"strings"
	"testing"
)

func TestPrivateRecordRejectsAmbiguousOrOversizedContent(t *testing.T) {
	t.Parallel()
	scope := Scope{Tenant: "org", Subject: "person", Product: "drive"}
	record := Record{Version: 1, Scope: scope, ObjectID: "object_1", RevisionID: "revision-1", Role: "manifest", Payload: json.RawMessage(`{"name":"private filename"}`)}
	if err := record.Validate(scope); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*Record){
		func(r *Record) { r.Version = 2 },
		func(r *Record) { r.Scope.Tenant = "other" },
		func(r *Record) { r.Scope.Subject = "other" },
		func(r *Record) { r.Scope.Product = "mail" },
		func(r *Record) { r.ObjectID = "../secret" },
		func(r *Record) { r.RevisionID = "" },
		func(r *Record) { r.Role = "server-ai" },
		func(r *Record) { r.Payload = json.RawMessage(`{`) },
		func(r *Record) { r.Payload = []byte{'"', 0xff, '"'} },
		func(r *Record) { r.Payload = json.RawMessage(`"` + strings.Repeat("x", MaxRecordBytes) + `"`) },
		func(r *Record) { r.Previous = []string{"$one", "$one"} },
		func(r *Record) { r.Previous = []string{"$bad reference"} },
	} {
		bad := record
		change(&bad)
		if bad.Validate(scope) == nil {
			t.Fatal("invalid encrypted record accepted")
		}
	}
}

func TestPrivateScopeRejectsNormalizationAndTupleAmbiguity(t *testing.T) {
	t.Parallel()
	for _, scope := range []Scope{
		{Tenant: "org\x00other", Subject: "person", Product: "drive"},
		{Tenant: "org", Subject: "person\x00other", Product: "drive"},
		{Tenant: "org", Subject: string([]byte{0xff}), Product: "drive"},
		{Tenant: strings.Repeat("a", 64), Subject: "person", Product: "drive"},
	} {
		if scope.Valid() {
			t.Fatal("ambiguous private scope accepted")
		}
	}
}

func TestPublicationTargetRejectsAmbiguousEndpoints(t *testing.T) {
	t.Parallel()
	if !(PublicationTarget{RoomID: "!private:matrix.test", DeviceID: "DEVICE"}).Valid() {
		t.Fatal("valid target rejected")
	}
	for _, target := range []PublicationTarget{{RoomID: "!", DeviceID: "DEVICE"}, {RoomID: "!a b", DeviceID: "DEVICE"}, {RoomID: "!room", DeviceID: ""}, {RoomID: "!room", DeviceID: "other\x00device"}, {RoomID: "!room", DeviceID: string([]byte{0xff})}, {RoomID: "!room", DeviceID: strings.Repeat("a", 256)}} {
		if target.Valid() {
			t.Fatal("ambiguous target accepted")
		}
	}
}

func TestPrivateRecordExactReadbackKeepsEveryFieldAndOriginalNumericBytes(t *testing.T) {
	t.Parallel()
	for _, product := range Products() {
		t.Run(product, func(t *testing.T) {
			original := Record{Version: 1, Scope: Scope{Tenant: "owner-org", Subject: "person", Product: product}, ObjectID: "object", RevisionID: "revision", Role: "content", Previous: []string{"$first", "$second"}, Payload: []byte(`{"integer":900719925474099312345,"name":"private"}`)}
			if !original.MatchesExact(original) {
				t.Fatal("exact readback rejected")
			}
			for _, fault := range []string{"version", "tenant", "subject", "product", "object", "revision", "role", "bytes", "rounded-number", "previous", "previous-order", "missing-payload"} {
				t.Run(fault, func(t *testing.T) {
					actual := original
					switch fault {
					case "version":
						actual.Version = 2
					case "tenant":
						actual.Scope.Tenant = "foreign"
					case "subject":
						actual.Scope.Subject = "foreign"
					case "product":
						if product == "drive" {
							actual.Scope.Product = "mail"
						} else {
							actual.Scope.Product = "drive"
						}
					case "object":
						actual.ObjectID = "other"
					case "revision":
						actual.RevisionID = "other"
					case "role":
						actual.Role = "index"
					case "bytes":
						actual.Payload = []byte(`{ "integer":900719925474099312345,"name":"private"}`)
					case "rounded-number":
						actual.Payload = []byte(`{"integer":900719925474099300000,"name":"private"}`)
					case "previous":
						actual.Previous = []string{"$first"}
					case "previous-order":
						actual.Previous = []string{"$second", "$first"}
					case "missing-payload":
						actual.Payload = nil
					}
					if original.MatchesExact(actual) || actual.MatchesExact(original) {
						t.Fatal("substituted logical record accepted", fault)
					}
				})
			}
		})
	}
	if (Record{}).MatchesExact(Record{}) {
		t.Fatal("two invalid empty records matched")
	}
}

// VISTO EN ROJO contando cada byte de cadena como uno, sin el escape: «caso 1: la cota
// (495) se queda por debajo de lo serializado (1033)»; y sin los anteriores: «caso 247: la
// cota (1162) se queda por debajo de lo serializado (1321)».
//
// La cota de lo que ocupa un registro serializado (cotaJSON) nunca se queda por debajo de
// lo que ocupa de verdad: si se quedara, Validate daría por bueno un registro que no cabe.
// Se prueba con lo que más crece al escaparse —<, >, &, controles, U+2028, bytes que no
// son UTF-8—, con payloads de cada longitud módulo 3 (el relleno del base64) y con
// anteriores.
func TestLaCotaDeUnRegistroNoSeQuedaCorta(t *testing.T) {
	t.Parallel()
	malos := []string{"", "a", "<>&", "\x01\x1f", "  ", "\xff\xfe", "ñ€😀", `"\`}
	rng := rand.New(rand.NewPCG(1, 2))
	cadena := func() string {
		var b strings.Builder
		for range rng.IntN(40) {
			b.WriteString(malos[rng.IntN(len(malos))])
		}
		return b.String()
	}
	for i := range 2000 {
		payload := make([]byte, rng.IntN(300))
		for j := range payload {
			payload[j] = byte(rng.IntN(256))
		}
		r := Record{
			Version:    1,
			Scope:      Scope{Tenant: cadena(), Subject: cadena(), Product: cadena()},
			ObjectID:   cadena(),
			RevisionID: cadena(),
			Role:       cadena(),
			Payload:    payload,
		}
		for range rng.IntN(4) {
			r.Previous = append(r.Previous, cadena())
		}
		raw, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		if cota := r.cotaJSON(); len(raw) > cota {
			t.Fatalf("caso %d: la cota (%d) se queda por debajo de lo serializado (%d): %q", i, cota, len(raw), raw)
		}
	}
}

// VISTO EN ROJO contando el payload por sus bytes y no por su base64: «payload de 30607
// bytes (40962 serializado): Validate no dice si cabe (cabe=false)». Con Validate sin
// medir nunca, ya fallaba TestPrivateRecordRejectsAmbiguousOrOversizedContent.
//
// Y en el límite, Validate acepta un registro si y solo si lo serializado cabe en
// MaxRecordBytes: la cota no deja pasar el primero que no cabe, con un payload cuyo base64
// es lo que lo lleva por encima.
func TestValidateAceptaHastaElLimiteExacto(t *testing.T) {
	t.Parallel()
	scope := Scope{Tenant: "org", Subject: "person", Product: "drive"}
	r := Record{Version: 1, Scope: scope, ObjectID: "object_1", RevisionID: "revision-1", Role: "manifest"}
	aceptados, rechazados := 0, 0
	for k := MaxRecordBytes*3/4 - 400; k < MaxRecordBytes*3/4+100; k++ {
		r.Payload = []byte(`"` + strings.Repeat("x", k) + `"`)
		raw, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		cabe := len(raw) <= MaxRecordBytes
		if (r.Validate(scope) == nil) != cabe {
			t.Fatalf("payload de %d bytes (%d serializado): Validate no dice si cabe (cabe=%v)", len(r.Payload), len(raw), cabe)
		}
		if cabe {
			aceptados++
		} else {
			rechazados++
		}
	}
	if aceptados == 0 || rechazados == 0 {
		t.Fatalf("la prueba no cruzó el límite: %d aceptados, %d rechazados", aceptados, rechazados)
	}
}
