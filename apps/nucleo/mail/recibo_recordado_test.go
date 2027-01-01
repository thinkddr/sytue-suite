// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// setupReciboEnFichero es una cuenta con `pendientes` envíos sin terminar (más "held",
// que trae setupImport) y bastantes ya enviados para que el recibo de la importación
// pase de storage.MaxRecordBytes/2 y vaya en un fichero, como en una cuenta de verdad.
// Un recibo en un registro ya lo recordaba documentos.
func setupReciboEnFichero(t *testing.T, pendientes int) *importFixture {
	t.Helper()
	zero, one := 0, 1
	f := setupImport(t)
	release := time.Now().UTC().Add(-time.Hour)
	raw := revisionMIME(t, "Retained original with exact Message-ID")
	f.cuentaDeEnvios()
	for i := range 60 {
		f.ponerEnvio("enviado"+strconv.Itoa(100+i), "sent", "", &one, release, raw)
	}
	for i := range pendientes {
		f.ponerEnvio("pendiente"+strconv.Itoa(i), "queued", "scheduled", &zero, release, raw)
	}
	f.importarFuente(t)
	return f
}

// cabezaDelRecibo es la versión del recibo de la época en s.
func cabezaDelRecibo(t *testing.T, s storage.AtomicCatalogSnapshot) storage.ObjectVersion {
	t.Helper()
	versions := heads(s, objectID("migration", testEpoch))
	if len(versions) != 1 || versions[0].Commit.Content == nil {
		t.Fatal("el recibo de la época no está", len(versions))
	}
	return versions[0]
}

// Una carga de «Del servidor, sin enviar» no vuelve a bajar el recibo de la importación
// (se bajó al abrir) y lee todos los asuntos con dos cargas del catálogo, no una más
// por asunto. Cada asunto lo abría OpenRetainedSource, que volvía a cargar el catálogo
// y a bajar, comprobar y descodificar el recibo entero: con 20 pendientes, 21 veces por
// carga (BenchmarkRetenidosDeUnaCuentaGrande). Y la carga con el índice ya hecho lo
// bajaba otra vez.
//
// VISTO EN ROJO (2026-12-13), sobre el código anterior: «la carga sin índice cargó el
// catálogo 6 veces; se esperaban 2» y «el recibo se bajó 7 veces (abrir y dos cargas, 4
// asuntos); se esperaba 1». Con el recibo recordado y un OpenRetainedSource por asunto,
// solo lo primero.
func TestElReciboSeBajaUnaVezPorCarga(t *testing.T) {
	t.Parallel()
	const pendientes = 3
	f := setupReciboEnFichero(t, pendientes)
	repo := f.reopen(t)
	recibo := objectID("migration", testEpoch)
	var bajadas atomic.Int32
	f.crypto.alLeer = func(l lecturaFixture) error {
		if l.Objeto == recibo && l.Fichero {
			bajadas.Add(1)
		}
		return nil
	}
	if err := repo.Initialize(t.Context()); err != nil {
		t.Fatal(err)
	}
	catalogos := f.crypto.historias.Load()
	values, err := repo.RetainedOutbounds(t.Context())
	if err != nil || len(values) != pendientes+1 {
		t.Fatal(values, err)
	}
	if n := f.crypto.historias.Load() - catalogos; n != 2 {
		t.Errorf("la carga sin índice cargó el catálogo %d veces; se esperaban 2", n)
	}
	for _, value := range values {
		if value.Source.ID != "held" && value.Subject != "Retained original with exact Message-ID" {
			t.Fatalf("asunto de %s: %q", value.Source.ID, value.Subject)
		}
	}
	// La segunda, con el índice ya guardado.
	if again, err := repo.RetainedOutbounds(t.Context()); err != nil || len(again) != len(values) {
		t.Fatal(again, err)
	}
	if n := bajadas.Load(); n != 1 {
		t.Fatalf("el recibo se bajó %d veces (abrir y dos cargas, %d asuntos); se esperaba 1", n, pendientes+1)
	}
	err = repo.run(t.Context(), true, func(_ context.Context, s storage.AtomicCatalogSnapshot) error {
		if kind := cabezaDelRecibo(t, s).Commit.Content.Kind; kind != "file" {
			t.Fatalf("el recibo va en un %q, no en un fichero: la prueba no mira lo que debe", kind)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// El recibo recordado solo vale para el contenido exacto que se leyó: si la cabeza del
// catálogo apunta a otra revisión u otra referencia, se lee y se comprueba otra vez
// contra el almacén, y se devuelve el nuevo. Aquí el almacén tiene, donde apunta la
// cabeza nueva, un recibo con un solo registro.
//
// VISTO EN ROJO (2026-12-13), quitando a mano la revisión de la clave (claveDeRecibo):
// «sirvió el recibo viejo (144 registros), se esperaba 1» en «otra revisión»; y
// quitando la referencia, lo mismo en «otra referencia».
func TestUnaRevisionNuevaNoReutilizaElReciboViejo(t *testing.T) {
	t.Parallel()
	f := setupReciboEnFichero(t, 1)
	repo := f.repo
	for _, caso := range []struct {
		nombre string
		mover  func(puntero *storage.ContentPointer)
	}{
		{"otra revisión", func(p *storage.ContentPointer) { p.RevisionID = "revision-nueva" }},
		{"otra referencia", func(p *storage.ContentPointer) { p.Reference.EventID = "$recibo-nuevo" }},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			err := repo.run(t.Context(), true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
				viejo, err := repo.loadImportReceipt(ctx, s)
				if err != nil || len(viejo.Records) < 2 {
					t.Fatal("recibo de partida", len(viejo.Records), err)
				}
				cabeza := cabezaDelRecibo(t, s)
				antes := *cabeza.Commit.Content
				puntero := antes
				caso.mover(&puntero)
				// El almacén tiene otro recibo de la época donde apunta la cabeza nueva.
				nuevo := viejo
				nuevo.Records = viejo.Records[:1]
				payload, err := json.Marshal(nuevo)
				if err != nil {
					t.Fatal(err)
				}
				guardado := f.crypto.files[antes.Reference]
				request := guardado.request
				request.RevisionID, request.SizeBytes = puntero.RevisionID, int64(len(payload))
				f.crypto.files[puntero.Reference] = fileFixture{request: request, data: payload}
				t.Cleanup(func() {
					delete(f.crypto.files, puntero.Reference)
					f.crypto.files[antes.Reference] = guardado
				})
				otra := cabeza
				otra.Commit.Content = &puntero
				movido := s
				movido.Heads = slices.Clone(s.Heads)
				for i := range movido.Heads {
					if movido.Heads[i].Reference == cabeza.Reference {
						movido.Heads[i] = otra
					}
				}
				leido, err := repo.loadImportReceipt(ctx, movido)
				if err != nil {
					t.Fatal(err)
				}
				if len(leido.Records) != 1 {
					t.Fatalf("sirvió el recibo viejo (%d registros), se esperaba 1", len(leido.Records))
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Los asuntos de lo retenido se leen, como los metadatos, sin el repositorio cogido:
// sus versiones se resuelven con el catálogo (fuentesDeAsuntos) y los viajes al almacén
// (el compromiso y la bajada de cada MIME) van fuera. Con un OpenRetainedSource por
// asunto se hacían con r.mu cogido, y la bandeja esperaba a que acabaran todos.
//
// VISTO EN ROJO (2026-12-13), sobre el código anterior: «se leyó el MIME con el
// repositorio cogido».
func TestLosAsuntosDeLoRetenidoSeLeenSinCogerElRepositorio(t *testing.T) {
	t.Parallel()
	zero := 0
	f, _, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
	repo := f.repo
	typ, id := sourceArchive(storage.StreamSourceRow{Kind: "mime_outbound", ID: "held"})
	mime := objectID(typ, id)
	var leidos, cogido atomic.Int32
	f.crypto.alLeer = func(l lecturaFixture) error {
		if l.Objeto == mime {
			leidos.Add(1)
			if !repo.mu.TryLock() {
				cogido.Add(1)
				return nil
			}
			repo.mu.Unlock()
		}
		return nil
	}
	values, err := repo.RetainedOutbounds(t.Context())
	if err != nil || len(values) != 1 || values[0].Subject != "Retained original with exact Message-ID" {
		t.Fatal(values, err)
	}
	if leidos.Load() == 0 {
		t.Fatal("no se leyó el MIME")
	}
	if cogido.Load() != 0 {
		t.Fatal("se leyó el MIME con el repositorio cogido")
	}
}
