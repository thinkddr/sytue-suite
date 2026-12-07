// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package storage defines application data carried INSIDE maintained Matrix
// encryption. It implements no cipher, key exchange, or plaintext server fallback.
package storage

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
)

// Leave room for the SDK's Megolm/base64 envelope and homeserver event fields
// inside Matrix's 65,536-byte PDU limit. Large content uses bounded file pages.
const MaxRecordBytes = 40 << 10

// PendingUploadsNamespace identifies resumable file jobs; logout must count it.
const PendingUploadsNamespace = "storage-file-uploads-v1"

var ErrRecord = errors.New("storage: invalid encrypted application record")

//go:embed products.txt
var productCatalog string

var productIDs = strings.Fields(productCatalog)

func Product(product string) bool { return slices.Contains(productIDs, product) }

// Products is the routing registry also used by the Synapse configuration.
// Callers receive a copy and cannot change accepted application namespaces.
func Products() []string { return slices.Clone(productIDs) }

// NativeApp uses the existing native URL catalog: the Hub app is named One.
// Unknown products cannot become custom URL schemes supplied by a caller.
func NativeApp(product string) string {
	if !Product(product) {
		return ""
	}
	if product == "hub" {
		return "one"
	}
	return product
}

type Scope struct {
	Tenant  string `json:"tenant"`
	Subject string `json:"subject"`
	Product string `json:"product"`
}

// Valid excludes identities that cannot roundtrip through JSON or the scoped
// journal tuple. Content codecs must never silently normalize a different owner.
func (s Scope) Valid() bool {
	return s.Tenant != "" && len(s.Tenant) <= 63 && s.Subject != "" && len(s.Subject) <= 255 && Product(s.Product) && utf8.ValidString(s.Tenant) && utf8.ValidString(s.Subject) && !strings.ContainsAny(s.Tenant+s.Subject, "\x00\r\n\t")
}

// JournalOwner is the exact account/product tuple used by the shared private
// work inventory. A Subject alone must never name a private application's WAL.
func (s Scope) JournalOwner() (string, error) {
	if !s.Valid() {
		return "", ErrRecord
	}
	return s.Tenant + "\x00" + s.Subject + "\x00" + s.Product, nil
}

// Record is private application data, not Matrix state. Names, MIME types,
// indexes, task arguments and file-key descriptors belong in Payload, never in
// public routing metadata. Previous preserves concurrent revision branches;
// callers must resolve conflicts rather than use device clocks as last-write-wins.
type Record struct {
	Version    int      `json:"v"`
	Scope      Scope    `json:"scope"`
	ObjectID   string   `json:"object_id"`
	RevisionID string   `json:"revision_id"`
	Role       string   `json:"role"`
	Previous   []string `json:"previous,omitempty"`
	// JSON bytes are encoded as base64 inside the encrypted event so a generic
	// SDK/JavaScript parser cannot round domain numbers before the app sees them.
	Payload []byte `json:"payload"`
}

func Identifier(value string) bool {
	if len(value) < 1 || len(value) > 128 {
		return false
	}
	for _, c := range value {
		switch {
		case c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-':
		default:
			return false
		}
	}
	return true
}

func (r Record) Validate(scope Scope) error {
	if r.Version != 1 || r.Scope != scope || !scope.Valid() || !Identifier(r.ObjectID) || !Identifier(r.RevisionID) || !utf8.Valid(r.Payload) || !json.Valid(r.Payload) || len(r.Previous) > 16 {
		return ErrRecord
	}
	switch r.Role {
	case "content", "manifest", "preview", "thumbnail", "revision", "trash", "index", "task":
	default:
		return ErrRecord
	}
	seen := map[string]bool{}
	for _, prev := range r.Previous {
		if !matrixID(prev, '$') || seen[prev] {
			return ErrRecord
		}
		seen[prev] = true
	}
	// Lo que se comprueba es lo que ocupa serializado, pero serializar cada registro solo
	// para medirlo pesaba: con 20.000 registros, ~13 % de la CPU de abrir Bases (el
	// catálogo se valida entero al abrir, 2026-12-06). Si la cota ya dice que cabe, cabe;
	// si no, se mide como siempre, y el límite sigue siendo el exacto.
	if r.cotaJSON() <= MaxRecordBytes {
		return nil
	}
	raw, err := json.Marshal(r)
	if err != nil || len(raw) > MaxRecordBytes {
		return ErrRecord
	}
	return nil
}

// registroVacio es lo que ocupa serializado un registro sin nada: las claves, las
// comillas de cada cadena, el payload vacío ("") y la versión 1.
var registroVacio = sync.OnceValue(func() int {
	raw, _ := json.Marshal(Record{Version: 1, Payload: []byte{}})
	return len(raw)
})

// cotaJSON es una cota superior de len(json.Marshal(r)) sin serializarlo, para una r con
// Version 1: cada byte de una cadena ocupa como mucho seis al escaparse (\u00XX, o
// \ufffd por cada byte que no es UTF-8), el payload va en base64 con su longitud exacta
// y los anteriores, si los hay, añaden su clave, sus corchetes y una coma entre cada dos.
func (r Record) cotaJSON() int {
	cadenas := len(r.Scope.Tenant) + len(r.Scope.Subject) + len(r.Scope.Product) + len(r.ObjectID) + len(r.RevisionID) + len(r.Role)
	n := registroVacio() + 6*cadenas + base64.StdEncoding.EncodedLen(len(r.Payload))
	if len(r.Previous) > 0 {
		n += len(`,"previous":[]`)
		for _, p := range r.Previous {
			n += 6*len(p) + len(`"",`)
		}
	}
	return n
}

// MatchesExact compares two valid private application records without parsing
// or normalizing Payload. It is a logical readback check, not SDK provenance
// or authority to publish. The caller must obtain actual through its scoped SDK.
func (r Record) MatchesExact(actual Record) bool {
	return r.Validate(r.Scope) == nil && actual.Validate(r.Scope) == nil && actual.ObjectID == r.ObjectID && actual.RevisionID == r.RevisionID && actual.Role == r.Role && bytes.Equal(actual.Payload, r.Payload) && slices.Equal(actual.Previous, r.Previous)
}
