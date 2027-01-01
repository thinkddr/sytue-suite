// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// Cada listado del buzón (una página de mensajes, un hilo, una búsqueda) lee el
// documento de TODOS los mensajes. Un documento no cambia nunca en su referencia; sin
// recordarlo, cada operación volvía a pedir al almacén un registro por mensaje, y con
// un buzón de verdad Mail no llegaba a pintarse (v4.0.11).
func TestListarOtraVezNoVuelveAPedirLosDocumentos(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	f.open(t)
	contenido := func() (total int) {
		for ref, n := range f.crypto.lecturas {
			if f.crypto.records[ref].Role == "content" {
				total += n
			}
		}
		return total
	}
	primero, _, err := f.repo.Messages(t.Context(), "inbox", "", 50)
	if err != nil || len(primero) != 1 {
		t.Fatalf("mensajes: %v %v", primero, err)
	}
	tras := contenido()
	if tras == 0 {
		t.Fatal("la primera lectura no pasó por el almacén")
	}
	for range 3 {
		otra, _, err := f.repo.Messages(t.Context(), "inbox", "", 50)
		if err != nil || len(otra) != 1 || otra[0].ID != primero[0].ID || otra[0].Subject != primero[0].Subject {
			t.Fatalf("mensajes: %v %v", otra, err)
		}
	}
	if _, err := f.repo.Thread(t.Context(), primero[0].ThreadID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.Mailboxes(t.Context()); err != nil {
		t.Fatal(err)
	}
	if ahora := contenido(); ahora > tras+1 {
		// +1: el documento del buzón, que Mailboxes lee por primera vez.
		t.Fatalf("los listados siguientes volvieron al almacén: %d lecturas tras %d", ahora, tras)
	}
}

// Lo que se entrega es una copia: quien la borre al acabar (clearDocuments) no borra
// lo recordado, y lo recordado no sobrevive al cierre.
func TestLosDocumentosRecordadosSonCopiasYSeBorranAlCerrar(t *testing.T) {
	t.Parallel()
	var c documentos
	clave := claveDocumento{referencia: storage.Reference{RoomID: "!r:t", EventID: "$e"}, objeto: "o", revision: "r"}
	original := []byte("secreto")
	c.guardar(clave, original)
	clear(original)
	uno, ok := c.leer(clave)
	if !ok || string(uno) != "secreto" {
		t.Fatalf("leer = %q %v", uno, ok)
	}
	clear(uno)
	dos, _ := c.leer(clave)
	if string(dos) != "secreto" {
		t.Fatalf("la copia entregada compartía memoria: %q", dos)
	}
	if _, ok := c.leer(claveDocumento{referencia: clave.referencia, objeto: "otro", revision: "r"}); ok {
		t.Fatal("otro objeto en la misma referencia no es el mismo documento")
	}
	dentro := c.datos[clave]
	c.vaciar()
	if _, ok := c.leer(clave); ok {
		t.Fatal("vaciar no olvidó el documento")
	}
	for _, b := range dentro {
		if b != 0 {
			t.Fatal("vaciar no borró los bytes del documento")
		}
	}
}

// Con tope: pasado, se vacía entero y se sigue (nada de crecer sin límite).
func TestLosDocumentosRecordadosTienenTope(t *testing.T) {
	t.Parallel()
	c := documentos{tope: 10}
	a := claveDocumento{referencia: storage.Reference{RoomID: "!r:t", EventID: "$a"}, objeto: "o", revision: "r"}
	b := claveDocumento{referencia: storage.Reference{RoomID: "!r:t", EventID: "$b"}, objeto: "o", revision: "r"}
	c.guardar(a, []byte("123456"))
	c.guardar(b, []byte("123456"))
	if _, ok := c.leer(a); ok {
		t.Fatal("pasado el tope seguía el primero")
	}
	if v, ok := c.leer(b); !ok || string(v) != "123456" {
		t.Fatal("el que entra tras vaciar no se recordó")
	}
	// Uno solo mayor que el tope no se recuerda.
	c.guardar(a, []byte("12345678901"))
	if _, ok := c.leer(a); ok {
		t.Fatal("se recordó un documento mayor que el tope")
	}
}

// El catálogo de la última operación se guarda para que la siguiente no valide otra
// vez las entradas que no han cambiado (LoadAtomicCatalogFrom), y no sobrevive al
// cierre.
func TestElCatalogoDeLaUltimaOperacionSeGuardaYSeBorraAlCerrar(t *testing.T) {
	t.Parallel()
	f := setup(t, true)
	f.open(t)
	if _, _, err := f.repo.Messages(t.Context(), "inbox", "", 50); err != nil {
		t.Fatal(err)
	}
	f.repo.mu.Lock()
	entradas := len(f.repo.catalogo.Entries)
	f.repo.mu.Unlock()
	if entradas == 0 {
		t.Fatal("la operación no dejó su catálogo para la siguiente")
	}
	// Con el catálogo guardado, lo que cambia en el almacén se sigue viendo: un buzón
	// nuevo aparece en la siguiente operación.
	f.crypto.seed(t, "mailbox", "archivo", map[string]any{"id": "archivo", "name": "Archivo", "role": "archive"})
	buzones, err := f.repo.Mailboxes(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(buzones) != 2 {
		t.Fatalf("buzones tras añadir uno: %d", len(buzones))
	}
	f.repo.Close()
	f.repo.mu.Lock()
	defer f.repo.mu.Unlock()
	if len(f.repo.catalogo.Entries) != 0 {
		t.Fatal("el catálogo guardado sobrevivió al cierre")
	}
}
