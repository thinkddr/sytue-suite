// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/objectstore"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// almacenDeTrozos apunta lo que se borra, desde varias rutinas a la vez, y falla con
// las claves de `fallan`.
type almacenDeTrozos struct {
	*fakeBlobs
	mu       sync.Mutex
	borradas []string
	fallan   map[string]error
	todo     error
	ctxErr   error
}

func (a *almacenDeTrozos) Delete(ctx context.Context, t tenancy.Tenant, clave string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if ctx.Err() != nil {
		a.ctxErr = ctx.Err()
	}
	a.borradas = append(a.borradas, t.Slug+"/"+clave)
	if a.todo != nil {
		return a.todo
	}
	return a.fallan[clave]
}

// trozosMarcados completa lo que se le pide y hace de barrido con los que queden.
type trozosMarcados struct {
	cipherBlobStore
	completados       [][]string
	antesDe           time.Time
	pendientes        []store.CifradoBorrado
	resultado         store.ResultadoDeCifrados
	sinCitarAntesDe   time.Time
	sinCitar          []store.CifradoBorrado
	sinCitarResultado store.ResultadoDeCifrados
}

func (c *trozosMarcados) CompleteCipherBlobsDelete(_ context.Context, _ string, blobs []domain.CipherBlob) (int, error) {
	claves := make([]string, 0, len(blobs))
	for _, b := range blobs {
		claves = append(claves, b.StorageKey)
	}
	c.completados = append(c.completados, claves)
	return len(blobs), nil
}

func (c *trozosMarcados) BarrerCifradosBorrados(ctx context.Context, antesDe time.Time, _ int, borrar func(context.Context, string, store.CifradoBorrado) error) (store.ResultadoDeCifrados, error) {
	c.antesDe = antesDe
	for _, p := range c.pendientes {
		switch err := borrar(ctx, p.Organizacion, p); {
		case errors.Is(err, domain.ErrLegalHold), errors.Is(err, domain.ErrRetencionDesconocida):
			c.resultado.Esperando++
		case err != nil:
			c.resultado.Fallidos++
		default:
			c.resultado.Borrados++
		}
	}
	return c.resultado, nil
}

func (c *trozosMarcados) BarrerCifradosSinCitar(
	ctx context.Context,
	antesDe time.Time,
	_ int,
	admitir func(context.Context, store.CifradoBorrado) error,
	borrar func(context.Context, string, store.CifradoBorrado) error,
) (store.ResultadoDeCifrados, error) {
	c.sinCitarAntesDe = antesDe
	for _, p := range c.sinCitar {
		if admitir != nil {
			if err := admitir(ctx, p); err != nil {
				if errors.Is(err, domain.ErrLegalHold) || errors.Is(err, domain.ErrRetencionDesconocida) {
					c.sinCitarResultado.Esperando++
				} else {
					c.sinCitarResultado.Fallidos++
				}
				continue
			}
		}
		switch err := borrar(ctx, p.Organizacion, p); {
		case errors.Is(err, domain.ErrLegalHold), errors.Is(err, domain.ErrRetencionDesconocida):
			c.sinCitarResultado.Esperando++
		case err != nil:
			c.sinCitarResultado.Fallidos++
		default:
			c.sinCitarResultado.Borrados++
		}
	}
	return c.sinCitarResultado, nil
}

func trozosDePrueba(n int) []domain.CipherBlob {
	out := make([]domain.CipherBlob, n)
	for i := range out {
		out[i] = domain.CipherBlob{ID: fmt.Sprint(i), Product: "drive", OwnerSub: "alice", StorageKey: fmt.Sprintf("k-%03d", i)}
	}
	return out
}

const bovedaDePrueba = "!pqv_AAAAAAAAAAAAAAAAAAAAAAAAAA"

var cifrado = json.RawMessage(`{"org.sytue.storage_pq":{"v":1}}`)

func eventoDePrueba(i int) string { return "$pqe_" + letras(i) }

// letras da un identificador de 26 letras distinto para cada i.
func letras(i int) string {
	b := []byte(strings.Repeat("A", 26))
	for p := len(b) - 1; i > 0; p, i = p-1, i/26 {
		b[p] = 'A' + byte(i%26)
	}
	return string(b)
}

// Lo que está mal escrito no llega a la base: es código que destruye datos.
// VISTO EN ROJO (2026-12-22): sin borradoValido, los catorce casos llegaban a la base.
func TestErasePQVaultRechazaLoMalEscrito(t *testing.T) {
	ctx := store.WithOwner(tenantCtx(t), "alice")
	muchos := func(n int, f func(int) string) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = f(i)
		}
		return out
	}
	id := "6f1c5a8e-2f8f-4b0e-9f52-0d9f1f7f4a11"
	for nombre, tc := range map[string]struct {
		producto string
		cambia   func(*PQVaultErase)
	}{
		"producto":                    {"otro", func(*PQVaultErase) {}},
		"bóveda":                      {"drive", func(r *PQVaultErase) { r.VaultID = "otra" }},
		"versión negativa":            {"drive", func(r *PQVaultErase) { r.Version = -1 }},
		"registro":                    {"drive", func(r *PQVaultErase) { r.Records = []string{"$otro"} }},
		"trozo":                       {"drive", func(r *PQVaultErase) { r.Blobs = []string{"corto"} }},
		"commit en claro":             {"drive", func(r *PQVaultErase) { r.Commits[0].Payload = json.RawMessage(`{"nombre":"x"}`) }},
		"commit sin transacción":      {"drive", func(r *PQVaultErase) { r.Commits[0].TransactionID = "" }},
		"transacción repetida":        {"drive", func(r *PQVaultErase) { r.Commits = append(r.Commits, r.Commits[0]) }},
		"demasiados commits":          {"drive", func(r *PQVaultErase) { r.Commits = make([]store.PQVaultEraseCommit, MaxPQVaultEraseCommits+1) }},
		"demasiados registros":        {"drive", func(r *PQVaultErase) { r.Records = muchos(MaxPQVaultEraseItems+1, eventoDePrueba) }},
		"demasiados trozos":           {"drive", func(r *PQVaultErase) { r.Blobs = muchos(MaxPQVaultEraseItems+1, letras) }},
		"fuente de otro producto":     {"mail", func(r *PQVaultErase) { r.Source = []store.PQVaultEraseSource{{Kind: "file", ID: id}} }},
		"fuente de un tipo que no es": {"drive", func(r *PQVaultErase) { r.Source = []store.PQVaultEraseSource{{Kind: "share", ID: id}} }},
		"fuente sin identificador":    {"drive", func(r *PQVaultErase) { r.Source = []store.PQVaultEraseSource{{Kind: "file", ID: strings.ToUpper(id)}} }},
	} {
		t.Run(nombre, func(t *testing.T) {
			st := &fakePQVaultStore{}
			req := PQVaultErase{VaultID: bovedaDePrueba, Commits: []store.PQVaultEraseCommit{{TransactionID: "t", Payload: cifrado}}}
			tc.cambia(&req)
			if _, err := (&Service{pqVault: st}).ErasePQVault(ctx, tc.producto, req); !errors.Is(err, domain.ErrInvalidName) || st.borrado != nil {
				t.Fatalf("err=%v, llegó=%v; quiero ErrInvalidName sin llegar a la base", err, st.borrado != nil)
			}
		})
	}
	st := &fakePQVaultStore{}
	req := PQVaultErase{
		VaultID: bovedaDePrueba, Records: muchos(MaxPQVaultEraseItems, eventoDePrueba), Blobs: muchos(MaxPQVaultEraseItems, letras),
		Commits: []store.PQVaultEraseCommit{{TransactionID: "t", Payload: cifrado}},
		Source:  []store.PQVaultEraseSource{{Kind: "file", ID: id}, {Kind: "version", ID: id}, {Kind: "folder", ID: id}},
	}
	if _, err := (&Service{pqVault: st}).ErasePQVault(ctx, "drive", req); err != nil || st.borrado == nil {
		t.Fatalf("en el tope: %v", err)
	}
	// El tope del cuerpo tiene que dar para el de los identificadores.
	req.Source = make([]store.PQVaultEraseSource, MaxPQVaultEraseItems)
	for i := range req.Source {
		req.Source[i] = store.PQVaultEraseSource{Kind: "version", ID: id}
	}
	if b, err := json.Marshal(req); err != nil || len(b) > MaxPQVaultEraseBytes/2 {
		t.Fatalf("una petición con todos los identificadores ocupa %d (%v): no deja sitio a los commits", len(b), err)
	}
	if _, err := (&Service{pqVault: st}).ErasePQVault(tenantCtx(t), "drive", req); !errors.Is(err, domain.ErrPermission) {
		t.Fatalf("sin persona: %v", err)
	}
}

// Los trozos se van del almacén después de confirmar, y solo se libera la cuota de los
// que se fueron. Que alguno falle no es un fallo del borrado: lo termina el barrido.
// VISTO EN ROJO (2026-12-22): completando el lote entero (`borrados = append(borrados,
// b)` sin mirar fallos[i]), k-007 se daba por borrado con el objeto en el almacén.
// Y con el contexto de la petición en vez de context.WithoutCancel, los borrados salían
// ya cancelados.
func TestErasePQVaultBorraLosTrozosDespues(t *testing.T) {
	base, cancelar := context.WithCancel(tenantCtx(t))
	ctx := store.WithOwner(base, "alice")
	st := &fakePQVaultStore{erased: store.PQVaultErased{
		Version: 9, Blobs: 250, Trozos: trozosDePrueba(250),
		Externos: []store.PurgedBlob{{Tenant: "acme", StorageKey: "ext/copia", Orphaned: true}},
	}}
	almacen := &almacenDeTrozos{fakeBlobs: &fakeBlobs{}, fallan: map[string]error{"k-007": errBoom, "k-008": objectstore.ErrNotFound}}
	cipher := &trozosMarcados{}
	s := &Service{pqVault: st, cipher: cipher, blobs: almacen}
	cancelar() // el cliente cuelga: lo confirmado se termina igual
	out, err := s.ErasePQVault(ctx, "drive", PQVaultErase{VaultID: bovedaDePrueba})
	if err != nil || out.Version != 9 || out.Blobs != 250 {
		t.Fatalf("%+v %v", out, err)
	}
	if almacen.ctxErr != nil || len(almacen.borradas) != 251 || !slices.Contains(almacen.borradas, "acme/ext/copia") {
		t.Fatalf("se pidieron %d borrados (ctx %v); quiero los 250 trozos y el objeto de terceros", len(almacen.borradas), almacen.ctxErr)
	}
	completados := slices.Concat(cipher.completados...)
	if len(cipher.completados) != 3 || len(completados) != 249 || slices.Contains(completados, "k-007") || !slices.Contains(completados, "k-008") {
		t.Fatalf("%d completados en %d lotes; quiero 249 en 3, sin k-007", len(completados), len(cipher.completados))
	}
}

// Con el almacén caído no se insiste con los veinte mil: un lote y al barrido.
// VISTO EN ROJO (2026-12-22): sin la salida del lote sin borrados, pedía los 250.
func TestErasePQVaultConElAlmacenCaidoLoDejaAlBarrido(t *testing.T) {
	st := &fakePQVaultStore{erased: store.PQVaultErased{Blobs: 250, Trozos: trozosDePrueba(250)}}
	almacen := &almacenDeTrozos{fakeBlobs: &fakeBlobs{}, todo: errBoom}
	cipher := &trozosMarcados{}
	s := &Service{pqVault: st, cipher: cipher, blobs: almacen}
	if out, err := s.ErasePQVault(store.WithOwner(tenantCtx(t), "alice"), "drive", PQVaultErase{VaultID: bovedaDePrueba}); err != nil || out.Blobs != 250 {
		t.Fatalf("un fallo del almacén no deshace el borrado: %+v %v", out, err)
	}
	if len(almacen.borradas) != trozosPorLote || len(cipher.completados) != 0 {
		t.Fatalf("%d intentos y %d lotes completados", len(almacen.borradas), len(cipher.completados))
	}
}

// Si la base dice que no, no se toca el almacén.
func TestErasePQVaultRechazadoNoTocaElAlmacen(t *testing.T) {
	for _, rechazo := range []error{domain.ErrPQVaultChanged, domain.ErrPQVaultCopyInProgress, domain.ErrLegalHold} {
		almacen := &almacenDeTrozos{fakeBlobs: &fakeBlobs{}}
		s := &Service{pqVault: &fakePQVaultStore{err: rechazo, erased: store.PQVaultErased{Trozos: trozosDePrueba(1)}}, cipher: &trozosMarcados{}, blobs: almacen}
		if _, err := s.ErasePQVault(store.WithOwner(tenantCtx(t), "alice"), "drive", PQVaultErase{VaultID: bovedaDePrueba}); !errors.Is(err, rechazo) || len(almacen.borradas) != 0 {
			t.Fatalf("%v: err=%v, borradas=%v", rechazo, err, almacen.borradas)
		}
	}
}

// El barrido de los trozos marcados va en la ronda de siempre, también con la papelera
// apagada, con el margen de las bajas en curso, y borra bajo la organización de cada uno.
// VISTO EN ROJO (2026-12-22): sin la llamada en PurgeExpiredTrash no se borraba nada, y
// puesta detrás de `TrashRetention <= 0`, tampoco.
func TestElBarridoTerminaLosTrozosBorrados(t *testing.T) {
	almacen := &almacenDeTrozos{fakeBlobs: &fakeBlobs{}, fallan: map[string]error{"b": objectstore.ErrNotFound, "c": errBoom}}
	cipher := &trozosMarcados{pendientes: []store.CifradoBorrado{
		{Organizacion: "acme", Blob: domain.CipherBlob{StorageKey: "a"}},
		{Organizacion: "globex", Blob: domain.CipherBlob{StorageKey: "b"}},
		{Organizacion: "globex", Blob: domain.CipherBlob{StorageKey: "c"}},
	}}
	s := svcWithRetention(&fakeStore{}, almacen, 0)
	s.cipher = cipher
	if _, err := s.PurgeExpiredTrash(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(almacen.borradas, []string{"acme/a", "globex/b", "globex/c"}) || cipher.resultado != (store.ResultadoDeCifrados{Borrados: 2, Fallidos: 1}) {
		t.Fatalf("borradas=%v resultado=%+v", almacen.borradas, cipher.resultado)
	}
	if margen := time.Since(cipher.antesDe); margen < gracia || margen > gracia+time.Minute {
		t.Fatalf("margen %v; quiero %v, para no pisar una baja en curso", margen, gracia)
	}
}

// Los trozos sin citar vencidos se barren en la ronda periódica, respetando su margen
// de gracia (24h por defecto o VaultChunkGrace) y la retención legal en Mail.
func TestElBarridoLimpiaLosTrozosSinCitar(t *testing.T) {
	almacen := &almacenDeTrozos{fakeBlobs: &fakeBlobs{}, fallan: map[string]error{"u-err": errBoom}}
	cipher := &trozosMarcados{sinCitar: []store.CifradoBorrado{
		{Organizacion: "acme", Blob: domain.CipherBlob{Product: "drive", OwnerSub: "alice", StorageKey: "u-ok"}},
		{Organizacion: "acme", Blob: domain.CipherBlob{Product: "mail", OwnerSub: "alice", StorageKey: "u-mail-hold"}},
		{Organizacion: "globex", Blob: domain.CipherBlob{Product: "drive", OwnerSub: "bob", StorageKey: "u-err"}},
	}}
	s := svcWithRetention(&fakeStore{}, almacen, 0)
	s.cipher = cipher
	s.mail, _ = mailDePrueba(t, 200, `{"held":true}`)
	if _, err := s.PurgeExpiredTrash(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(almacen.borradas, []string{"acme/u-ok", "globex/u-err"}) ||
		cipher.sinCitarResultado != (store.ResultadoDeCifrados{Borrados: 1, Esperando: 1, Fallidos: 1}) {
		t.Fatalf("borradas=%v resultado=%+v", almacen.borradas, cipher.sinCitarResultado)
	}
	if margen := time.Since(cipher.sinCitarAntesDe); margen < graciaSinCitarPorDefecto || margen > graciaSinCitarPorDefecto+time.Minute {
		t.Fatalf("margen sin citar %v; quiero %v", margen, graciaSinCitarPorDefecto)
	}

	// Con VaultChunkGrace configurado, el barrido usa exactamente ese plazo.
	s.cfg.VaultChunkGrace = 6 * time.Hour
	cipher.sinCitar = nil
	if _, err := s.PurgeExpiredTrash(context.Background()); err != nil {
		t.Fatal(err)
	}
	if margen := time.Since(cipher.sinCitarAntesDe); margen < 6*time.Hour || margen > 6*time.Hour+time.Minute {
		t.Fatalf("margen configurado %v; quiero 6h", margen)
	}
}

func TestAppendPQVaultRecordValidaTrozosCitados(t *testing.T) {
	ctx := store.WithOwner(tenantCtx(t), "alice")
	st := &fakePQVaultStore{}
	s := &Service{pqVault: st}

	badCtx := store.WithPQVaultCitedBlobs(ctx, []string{"corto"})
	if _, err := s.AppendPQVaultRecord(badCtx, "drive", bovedaDePrueba, "tx-1", cifrado); !errors.Is(err, domain.ErrInvalidName) || len(st.records) != 0 {
		t.Fatalf("invalid cited blob should fail validation: err=%v records=%d", err, len(st.records))
	}

	goodCtx := store.WithPQVaultCitedBlobs(ctx, []string{letras(1), letras(2)})
	if _, err := s.AppendPQVaultRecord(goodCtx, "drive", bovedaDePrueba, "tx-1", cifrado); err != nil || len(st.records) != 1 {
		t.Fatalf("valid cited blobs rejected: err=%v records=%d", err, len(st.records))
	}
}
