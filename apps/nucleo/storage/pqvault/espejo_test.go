// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pqvault

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// servidorContado cuenta lo que la bóveda pide al servidor: las páginas del historial
// (con su cursor) y los registros sueltos.
type servidorContado struct {
	Server

	mu      sync.Mutex // una página se abre con varias lecturas a la vez
	paginas []string
	minSeqs []int64
	sueltos int
}

func (s *servidorContado) PQVaultRecords(ctx context.Context, scope storage.Scope, vault, cursor string, limit int) (api.PQVaultRecordPage, error) {
	s.mu.Lock()
	s.paginas = append(s.paginas, cursor)
	s.minSeqs = append(s.minSeqs, 0)
	s.mu.Unlock()
	return s.Server.PQVaultRecords(ctx, scope, vault, cursor, limit)
}

func (s *servidorContado) PQVaultRecordsRange(ctx context.Context, scope storage.Scope, vault, cursor string, minSeq int64, limit int) (api.PQVaultRecordPage, error) {
	s.mu.Lock()
	s.paginas = append(s.paginas, cursor)
	s.minSeqs = append(s.minSeqs, minSeq)
	s.mu.Unlock()
	if ranged, ok := s.Server.(interface {
		PQVaultRecordsRange(context.Context, storage.Scope, string, string, int64, int) (api.PQVaultRecordPage, error)
	}); ok {
		return ranged.PQVaultRecordsRange(ctx, scope, vault, cursor, minSeq, limit)
	}
	return s.Server.PQVaultRecords(ctx, scope, vault, cursor, limit)
}

func (s *servidorContado) PQVaultRecord(ctx context.Context, scope storage.Scope, vault, event string) (api.PQVaultRecord, error) {
	s.mu.Lock()
	s.sueltos++
	s.mu.Unlock()
	return s.Server.PQVaultRecord(ctx, scope, vault, event)
}

func abrirContada(t *testing.T) (*Vault, *servidorContado, Config) {
	t.Helper()
	_, cfg := newFake(t, testScope)
	contado := &servidorContado{Server: cfg.Server}
	cfg.Server = contado
	vault, err := Open(t.Context(), withKey(cfg, unlockKey(1)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(vault.Close)
	return vault, contado, cfg
}

func publicar(t *testing.T, vault *Vault, desde, cuantos int) []storage.Reference {
	t.Helper()
	refs := make([]storage.Reference, 0, cuantos)
	for i := desde; i < desde+cuantos; i++ {
		// De índice: es lo que el catálogo lee del historial y lo único que el espejo guarda.
		indice := record(testScope, fmt.Sprintf("contact_%d", i), "rev_1", fmt.Appendf(nil, `{"n":%d}`, i))
		indice.Role = "index"
		ref, err := vault.Put(t.Context(), fmt.Sprintf("txn_%d", i), indice)
		if err != nil {
			t.Fatal(err)
		}
		refs = append(refs, ref)
	}
	return refs
}

// recorrer es un recorrido entero del historial, como el del catálogo en cada operación.
func recorrer(t *testing.T, vault *Vault, limite int) []string {
	t.Helper()
	var vistos []string
	cursor := ""
	for {
		page, err := vault.indices(t.Context(), cursor, limite)
		if err != nil {
			t.Fatal(err)
		}
		if page.Scanned < len(page.Entries) {
			t.Fatalf("recorridos %d, entregados %d", page.Scanned, len(page.Entries))
		}
		for _, entry := range page.Entries {
			vistos = append(vistos, entry.Record.ObjectID)
		}
		if page.Next == "" {
			return vistos
		}
		if page.Next == cursor {
			t.Fatal("el cursor no avanza")
		}
		cursor = page.Next
	}
}

// Las apps nativas también recorren el historial entero de su bóveda en cada
// operación, y la bóveda lo pedía al servidor y lo descifraba cada vez. Lo ya visto no
// cambia nunca: el segundo recorrido cuesta una petición (la cabeza).
func TestElSegundoRecorridoSoloPideLaCabeza(t *testing.T) {
	t.Parallel()
	vault, servidor, _ := abrirContada(t)
	publicar(t, vault, 0, 250)
	servidor.paginas, servidor.sueltos = nil, 0
	primero := recorrer(t, vault, 100)
	if len(primero) != 250 || primero[0] != "contact_249" || primero[249] != "contact_0" {
		t.Fatalf("primer recorrido: %d registros, %q … %q", len(primero), primero[0], primero[len(primero)-1])
	}
	if len(servidor.paginas) != 3 {
		t.Fatalf("el primer recorrido pidió %d páginas", len(servidor.paginas))
	}
	servidor.paginas, servidor.sueltos = nil, 0
	if segundo := recorrer(t, vault, 100); !slices.Equal(segundo, primero) {
		t.Fatal("el segundo recorrido no devuelve lo mismo")
	}
	if !slices.Equal(servidor.paginas, []string{""}) || servidor.sueltos != 0 {
		t.Fatalf("el segundo recorrido pidió %q y %d sueltos", servidor.paginas, servidor.sueltos)
	}
}

func TestLoPublicadoDespuesEntraPorArribaConUnaPeticion(t *testing.T) {
	t.Parallel()
	vault, servidor, _ := abrirContada(t)
	publicar(t, vault, 0, 120)
	recorrer(t, vault, 100)
	publicar(t, vault, 120, 3)
	servidor.paginas, servidor.sueltos = nil, 0
	despues := recorrer(t, vault, 100)
	if len(despues) != 123 || despues[0] != "contact_122" || despues[3] != "contact_119" {
		t.Fatalf("tras publicar: %d registros, empieza por %q", len(despues), despues[0])
	}
	if !slices.Equal(servidor.paginas, []string{""}) {
		t.Fatalf("pidió %q", servidor.paginas)
	}
}

// Las páginas que sirve el espejo son las del servidor: mismo corte y mismo cursor.
func TestElEspejoSirveLasMismasPaginasQueElServidor(t *testing.T) {
	t.Parallel()
	vault, _, cfg := abrirContada(t)
	publicar(t, vault, 0, 45)
	// Otra bóveda abierta sobre el mismo servidor, sin espejo que valga: la referencia.
	for _, limite := range []int{1, 7, 45, 46, 100} {
		cursor := ""
		for {
			delServidor, err := cfg.Server.PQVaultRecords(t.Context(), testScope, vault.vaultID, cursor, limite)
			if err != nil {
				t.Fatal(err)
			}
			servida, err := vault.indices(t.Context(), cursor, limite)
			if err != nil {
				t.Fatal(err)
			}
			if servida.Scanned != len(delServidor.Entries) || servida.Next != delServidor.NextCursor {
				t.Fatalf("límite %d, cursor %q: recorridos %d y siguiente %q; el servidor da %d y %q", limite, cursor, servida.Scanned, servida.Next, len(delServidor.Entries), delServidor.NextCursor)
			}
			for i, entry := range servida.Entries {
				if entry.Reference.EventID != delServidor.Entries[i].EventID || entry.Reference.RoomID != vault.vaultID {
					t.Fatalf("límite %d: la entrada %d no es la del servidor", limite, i)
				}
			}
			if delServidor.NextCursor == "" {
				break
			}
			cursor = delServidor.NextCursor
		}
	}
}

func TestUnRegistroYaVistoSeLeeSinIrAlServidor(t *testing.T) {
	t.Parallel()
	vault, servidor, _ := abrirContada(t)
	refs := publicar(t, vault, 0, 30)
	recorrer(t, vault, 100)
	servidor.paginas, servidor.sueltos = nil, 0
	for i, ref := range refs {
		got, err := vault.Read(t.Context(), ref)
		if err != nil || got.ObjectID != fmt.Sprintf("contact_%d", i) || string(got.Payload) != fmt.Sprintf(`{"n":%d}`, i) {
			t.Fatalf("registro %d: %+v %v", i, got, err)
		}
		// Quien lo recibe lo borra al acabar: no puede borrar lo guardado.
		clear(got.Payload)
	}
	again, err := vault.Read(t.Context(), refs[7])
	if err != nil || string(again.Payload) != `{"n":7}` {
		t.Fatalf("la copia entregada compartía memoria con el espejo: %q %v", again.Payload, err)
	}
	if servidor.sueltos != 0 || len(servidor.paginas) != 0 {
		t.Fatalf("leer lo ya visto pidió %d sueltos y %d páginas", servidor.sueltos, len(servidor.paginas))
	}
}

// Publicar sigue releyendo del servidor lo aceptado (es su comprobación), y lo releído
// no se descifra otra vez al recorrer.
func TestPublicarSigueComprobandoContraElServidor(t *testing.T) {
	t.Parallel()
	vault, servidor, _ := abrirContada(t)
	recorrer(t, vault, 100)
	servidor.paginas, servidor.sueltos = nil, 0
	publicar(t, vault, 0, 5)
	if servidor.sueltos != 5 {
		t.Fatalf("publicar 5 registros releyó %d del servidor", servidor.sueltos)
	}
	servidor.sueltos = 0
	if vistos := recorrer(t, vault, 100); len(vistos) != 5 {
		t.Fatalf("tras publicar se ven %d", len(vistos))
	}
	if servidor.sueltos != 0 {
		t.Fatalf("recorrer pidió %d sueltos", servidor.sueltos)
	}
}

func TestCerradaNoSirveNadaDelEspejo(t *testing.T) {
	t.Parallel()
	vault, _, _ := abrirContada(t)
	refs := publicar(t, vault, 0, 3)
	recorrer(t, vault, 100)
	vault.Close()
	if _, err := vault.Read(t.Context(), refs[0]); !errors.Is(err, ErrClosed) {
		t.Fatalf("leer con la bóveda cerrada: %v", err)
	}
	if _, err := vault.indices(t.Context(), "", 100); !errors.Is(err, ErrClosed) {
		t.Fatalf("recorrer con la bóveda cerrada: %v", err)
	}
	vault.espejo.mu.Lock()
	defer vault.espejo.mu.Unlock()
	if len(vault.espejo.tramo) != 0 || len(vault.espejo.porID) != 0 || len(vault.espejo.sueltos) != 0 {
		t.Fatal("cerrar no vació el espejo")
	}
}

// Un límite o un cursor que el espejo no entiende van tal cual al servidor.
func TestUnLimiteFueraDeRangoLoDecideElServidor(t *testing.T) {
	t.Parallel()
	vault, servidor, _ := abrirContada(t)
	publicar(t, vault, 0, 3)
	servidor.paginas = nil
	if _, err := vault.indices(t.Context(), "no-es-un-cursor", 100); err == nil {
		// El servidor de pruebas lo tolera; lo que importa es que se le preguntó.
		_ = err
	}
	if !slices.Equal(servidor.paginas, []string{"no-es-un-cursor"}) {
		t.Fatalf("el cursor raro no fue al servidor: %q", servidor.paginas)
	}
}

// retenido son los bytes de registros que el espejo tiene en memoria: los de índice
// y todo lo demás (contenidos pequeños y sueltos).
func retenido(vault *Vault) (indices, sueltos int) {
	e := &vault.espejo
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, entrada := range e.tramo {
		if entrada.registro != nil {
			indices += len(entrada.registro.Payload)
		}
	}
	for _, r := range e.sueltos {
		sueltos += len(r.Payload)
	}
	for _, r := range e.contenidos {
		sueltos += len(r.Payload)
	}
	return indices, sueltos
}

// El espejo guarda SOLO los índices, que es lo único que el catálogo lee del
// historial. La primera versión guardaba todos los registros de la bóveda —contenidos,
// manifiestos, miniaturas— y entregaba una copia de todos en cada recorrido: la
// memoria crecía con la bóveda entera y en un teléfono el sistema cerraba la app
// (Drive en iOS, v4.0.12). Vista en rojo guardándolo todo: 1,2 MB retenidos donde
// caben 2 KB de índices.
func TestElEspejoSoloGuardaLosIndices(t *testing.T) {
	t.Parallel()
	_, cfg := newFake(t, testScope)
	// Otra bóveda publica: la que recorre no tiene nada de esto recién leído.
	escritora, err := Open(t.Context(), withKey(cfg, unlockKey(1)))
	if err != nil {
		t.Fatal(err)
	}
	grande := []byte(`{"miniatura":"` + strings.Repeat("x", 28<<10) + `"}`)
	const pares = 40
	for i := range pares {
		contenido := record(testScope, fmt.Sprintf("fichero_%d", i), "rev_1", grande)
		if _, err := escritora.Put(t.Context(), fmt.Sprintf("contenido_%d", i), contenido); err != nil {
			t.Fatal(err)
		}
		indice := record(testScope, fmt.Sprintf("fichero_%d", i), "rev_1_index", fmt.Appendf(nil, `{"n":%d}`, i))
		indice.Role = "index"
		if _, err := escritora.Put(t.Context(), fmt.Sprintf("indice_%d", i), indice); err != nil {
			t.Fatal(err)
		}
	}
	escritora.Close()

	contado := &servidorContado{Server: cfg.Server}
	cfg.Server = contado
	vault, err := Open(t.Context(), withKey(cfg, unlockKey(1)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(vault.Close)

	entregados, recorridos := 0, 0
	cursor := ""
	for {
		page, err := vault.indices(t.Context(), cursor, 100)
		if err != nil {
			t.Fatal(err)
		}
		recorridos += page.Scanned
		for _, entry := range page.Entries {
			if entry.Record.Role != "index" {
				t.Fatalf("el recorrido del catálogo entregó un registro de %q", entry.Record.Role)
			}
			entregados++
		}
		if page.Next == "" {
			break
		}
		cursor = page.Next
	}
	if entregados != pares {
		t.Fatalf("entregó %d índices de %d", entregados, pares)
	}
	// Lo que no es índice (y sus fragmentos) cuenta como recorrido: el corte de las
	// páginas es el del servidor.
	if recorridos <= 2*pares {
		t.Fatalf("recorridos %d: los contenidos grandes debían ir en fragmentos", recorridos)
	}
	indices, sueltos := retenido(vault)
	if sueltos != 0 || indices > pares*64 {
		t.Fatalf("el espejo retiene %d bytes de índices y %d de sueltos: guarda lo que no es índice", indices, sueltos)
	}
	// Y lo ya recorrido no se vuelve a pedir ni a abrir, sea del papel que sea.
	contado.paginas, contado.sueltos = nil, 0
	if page, err := vault.indices(t.Context(), "", 100); err != nil || len(page.Entries) == 0 {
		t.Fatal("el segundo recorrido no devuelve nada", err)
	}
	if !slices.Equal(contado.paginas, []string{""}) || contado.sueltos != 0 {
		t.Fatalf("el segundo recorrido pidió %q y %d sueltos", contado.paginas, contado.sueltos)
	}
}

// Lo leído suelto se recuerda con tope de BYTES: leer las miniaturas de una carpeta
// grande no puede acabar con todas en memoria. Vista en rojo sin el tope de bytes.
func TestLoLeidoSueltoTieneTopeDeBytes(t *testing.T) {
	t.Parallel()
	vault, _, _ := abrirContada(t)
	grande := []byte(`{"miniatura":"` + strings.Repeat("x", 28<<10) + `"}`)
	// Más de lo que cabe: 400 × 28 KiB son 11 MiB.
	for i := range 400 {
		contenido := record(testScope, fmt.Sprintf("foto_%d", i), "rev_1", grande)
		ref, err := vault.Put(t.Context(), fmt.Sprintf("foto_%d", i), contenido)
		if err != nil {
			t.Fatal(err)
		}
		got, err := vault.Read(t.Context(), ref)
		if err != nil || len(got.Payload) != len(grande) {
			t.Fatalf("la foto %d no se lee: %v", i, err)
		}
		clear(got.Payload)
	}
	// El número va escrito aquí y no sale de la constante: subir el tope tiene que
	// fallar en esta prueba, no pasar con ella.
	if _, sueltos := retenido(vault); sueltos > 8<<20 {
		t.Fatalf("lo leído suelto ocupa %d bytes, más de 8 MiB", sueltos)
	}
}

// Lo pequeño que no es índice —el documento de un mensaje, la ficha de un fichero— sí
// se recuerda: es lo que la app lee justo después de recorrer, y sin esto cada uno era
// una petición. Con tope: pasado, lo siguiente se pide al servidor como siempre.
func TestLoPequenoSeLeeSinRedYConTope(t *testing.T) {
	t.Parallel()
	_, cfg := newFake(t, testScope)
	escritora, err := Open(t.Context(), withKey(cfg, unlockKey(1)))
	if err != nil {
		t.Fatal(err)
	}
	refs := make([]storage.Reference, 0, 30)
	for i := range 30 {
		documento := record(testScope, fmt.Sprintf("mensaje_%d", i), "rev_1", fmt.Appendf(nil, `{"asunto":"Hola %d"}`, i))
		ref, err := escritora.Put(t.Context(), fmt.Sprintf("documento_%d", i), documento)
		if err != nil {
			t.Fatal(err)
		}
		refs = append(refs, ref)
	}
	escritora.Close()

	contado := &servidorContado{Server: cfg.Server}
	cfg.Server = contado
	vault, err := Open(t.Context(), withKey(cfg, unlockKey(1)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(vault.Close)
	page, err := vault.indices(t.Context(), "", 100)
	if err != nil || len(page.Entries) != 0 || page.Scanned != 30 {
		t.Fatalf("el recorrido entregó %d de %d recorridos: %v", len(page.Entries), page.Scanned, err)
	}
	contado.paginas, contado.sueltos = nil, 0
	for i, ref := range refs {
		got, err := vault.Read(t.Context(), ref)
		if err != nil || string(got.Payload) != fmt.Sprintf(`{"asunto":"Hola %d"}`, i) {
			t.Fatalf("documento %d: %q %v", i, got.Payload, err)
		}
		clear(got.Payload)
	}
	if contado.sueltos != 0 {
		t.Fatalf("leer los documentos ya recorridos pidió %d al servidor", contado.sueltos)
	}
	// El tope: nunca más de lo que cabe, entre lo que entre.
	e := &vault.espejo
	e.mu.Lock()
	defer e.mu.Unlock()
	relleno := make([]byte, topeContenido)
	for i := range 2 * topeBytesContenidos / topeContenido {
		e.guardarContenido(fmt.Sprintf("$relleno_%d", i), storage.Record{Payload: slices.Clone(relleno)})
	}
	// El número va escrito aquí: subir el tope tiene que fallar en esta prueba.
	if e.bytesContenidos > 16<<20 {
		t.Fatalf("lo recordado sin ser índice ocupa %d bytes, más de 16 MiB", e.bytesContenidos)
	}
	e.guardarContenido("$grande", storage.Record{Payload: make([]byte, topeContenido+1)})
	if _, ok := e.contenidos["$grande"]; ok {
		t.Fatal("se recordó un registro grande que no es índice")
	}
}
