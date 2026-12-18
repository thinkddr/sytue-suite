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

// Los productos que siguen abriendo su almacenamiento en Matrix (ADR 0091): Mail,
// hasta pasar su prueba en producción, y Rooms. El resto lo dejó en las apps de este
// repositorio y su salida es soltar la fuente; el servidor todavía se los abre a las
// apps nativas ya publicadas (matrix-apps-publicadas.txt).
//
// Es una lista aparte, y products.txt no se recorta, porque products.txt es el
// catálogo completo y lo siguen necesitando los que limpian lo que quedó en Matrix:
// la revocación de Rooms (bloquea a los @sytue_storage_<producto>_* de los quince),
// los CHECK de sus tablas (sin ellos no se leen ni se purgan las filas), soltar la
// fuente y los generadores del despliegue. Con el catálogo recortado, una cuenta
// suspendida dejaría sin bloquear las identidades de los productos retirados, y una
// fuente congelada se quedaría sin salida.
//
//go:embed matrix-products.txt
var matrixProductCatalog string

var matrixProductIDs = strings.Fields(matrixProductCatalog)

// ProductoConMatrix dice si el producto sigue en Matrix. Exige además que sea del
// catálogo: una entrada que no lo fuera no abre nada.
func ProductoConMatrix(product string) bool {
	return Product(product) && slices.Contains(matrixProductIDs, product)
}

// ProductosConMatrix devuelve una copia de la lista: nadie la cambia por debajo.
func ProductosConMatrix() []string { return slices.Clone(matrixProductIDs) }

// Los productos que las apps de este repositorio ya no abren en Matrix, pero que la
// última versión nativa publicada (v4.0.26) todavía abre en un estado del que no
// sale sin él, y que nada del servidor deshace:
//
//   - drive: Drive, Photos y CertiPDF eligen Matrix si el diario del dispositivo
//     tiene trabajo de Matrix de Drive o una copia a la bóveda a medias
//     (ElegirAlmacenDrive, reglas 1 y 2). Soltar desde la web cambia el modo del
//     servidor, pero no vacía ese diario.
//   - docs, sheets y slides: Docus, Calcus y Diapos abren Matrix con la fuente
//     congelada, y su única salida es «Soltar» en el panel de Matrix, que solo
//     aparece si Matrix arranca. La web de la ofimática no la ofrece.
//   - calendar, contacts, notes, erp, bases, cast, hub y photos: con la fuente
//     fuera de legacy abren Matrix, y si Rooms no lo abre caen en «matrix.failed»,
//     que solo ofrece «Reintentar». La salida existe (soltar desde la web y volver
//     a abrir la app), pero la app no la dice, y eso es dejar a la persona sin
//     salida a la vista. Abrírselos ya no mueve avisos a Matrix: la entrada privada
//     del Hub contesta 410 a todo aparato.
//
// pdf no está: ninguna app publicada lo abre en Matrix.
//
// Rooms se los sigue abriendo (ServidorAbreMatrix) mientras esas apps no se puedan
// actualizar a una versión con la fase A. La lista se vacía en una versión POSTERIOR
// a la primera que publique la fase A en todas las tiendas, nunca en la misma: el
// servidor se despliega en cuanto se publica, y las tiendas tardan días. Las apps
// de este repositorio no la miran: para ellas solo siguen Mail y Rooms.
//
//go:embed matrix-apps-publicadas.txt
var matrixAppsPublicadasCatalog string

var matrixAppsPublicadasIDs = strings.Fields(matrixAppsPublicadasCatalog)

// ProductoConMatrixEnAppsPublicadas dice si el producto es de los que el servidor
// solo abre en Matrix por las apps nativas ya publicadas. Exige que sea del catálogo.
func ProductoConMatrixEnAppsPublicadas(product string) bool {
	return Product(product) && slices.Contains(matrixAppsPublicadasIDs, product)
}

// ProductosConMatrixEnAppsPublicadas devuelve una copia de esa lista.
func ProductosConMatrixEnAppsPublicadas() []string { return slices.Clone(matrixAppsPublicadasIDs) }

// ServidorAbreMatrix dice si el servidor sigue abriendo el almacenamiento de Matrix
// del producto: los que siguen en Matrix y, mientras haga falta, los de las apps ya
// publicadas. Es lo que tienen que seguir Rooms y las identidades de Synapse del
// despliegue: quitarle a Synapse uno de estos dejaría a esas apps igual de atrapadas.
func ServidorAbreMatrix(product string) bool {
	return ProductoConMatrix(product) || ProductoConMatrixEnAppsPublicadas(product)
}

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
