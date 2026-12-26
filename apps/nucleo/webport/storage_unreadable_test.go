// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package webport

import (
	"errors"
	"io"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// Lo que el anfitrión dice que no se va a poder leer nunca es un registro que no vale, y el
// núcleo de Mail lo aparta (mail/apartado.go); que ahora no conteste no lo es.
//
// VISTO EN ROJO (2026-12-24), sin mirar la respuesta en call: «record: webport: request
// rejected», igual que sin red.
func TestLoIlegibleNoEsNoPoderLeerAhora(t *testing.T) {
	respuesta := ""
	port := storagePort{sourcePort: sourcePort{id: "port", identity: fixtureIdentity()}, handle: func(Method, []byte) ([]byte, error) {
		if respuesta == "" {
			return nil, ErrRejected
		}
		return []byte(respuesta), nil
	}}
	s, err := OpenStorage(t.Context(), port, NewSources())
	if err != nil {
		t.Fatal(err)
	}
	ref := storage.Reference{RoomID: "!room:test", EventID: "$x"}
	lecturas := map[string]func() error{
		"record": func() error { _, err := s.ReadStorageRecord(t.Context(), ref, "object", "content"); return err },
		"info":   func() error { _, err := s.Info(t.Context(), ref, "object", "revision"); return err },
		"file": func() error {
			_, err := s.Download(t.Context(), ref, "object", "revision", io.Discard)
			return err
		},
	}
	for texto, quiero := range map[string]bool{`{"error":"unreadable"}`: true, `{"error":"otra"}`: false, `{"error":"unreadable","x":1}`: false, "": false} {
		respuesta = texto
		for nombre, leer := range lecturas {
			if err := leer(); err == nil || errors.Is(err, storage.ErrRecord) != quiero {
				t.Errorf("%s con %q: %v", nombre, texto, err)
			}
		}
	}
}
