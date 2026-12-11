// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pqvault

import (
	"bytes"
	"context"
	"slices"
	"sort"
	"strconv"
	"sync"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqc"
)

// espejo guarda, mientras la bóveda está abierta, los registros que ya se leyeron del
// servidor.
//
// Cada operación de un repositorio privado recorre el historial ENTERO de su bóveda
// (storage.LoadAtomicCatalog). La bóveda lo pedía al servidor página a página y abría
// cada registro en cada recorrido, y después leía cada documento con una petición
// propia. En `services/drive` los registros de una bóveda no cambian nunca y solo se
// añaden, en serie y con `seq` creciente, y el historial se pagina de más nuevo a más
// viejo con ese `seq` como cursor: lo ya visto vale para siempre, y basta pedir la
// cabeza para saber qué hay de nuevo.
//
// Es el mismo espejo que el de la web (`record-mirror.ts`, ADR 0086), aquí solo en
// memoria: Close lo borra. Sirve las mismas páginas que el servidor (mismo corte, mismo
// cursor, mismos fragmentos saltados) y entrega siempre copias, porque quien lee un
// registro lo borra al acabar.
type espejo struct {
	mu sync.Mutex
	// tramo es lo conocido, de más nuevo a más viejo y sin huecos.
	tramo []entradaEspejo
	// completo: el tramo llega hasta el primer registro de la bóveda.
	completo bool
	porID    map[string]storage.Record
	// sueltos son los leídos uno a uno (fuera del historial), con tope.
	sueltos map[string]storage.Record
}

type entradaEspejo struct {
	seq int64
	id  string
	// registro es nil en un fragmento de otro registro: cuenta como recorrido y no se
	// entrega.
	registro *storage.Record
}

const (
	// paginaServidor es lo que el servidor admite por página.
	paginaServidor = 100
	// topeSueltos: registros leídos sueltos que se recuerdan.
	topeSueltos = 20_000
)

func clonarRegistro(r storage.Record) storage.Record {
	r.Payload = bytes.Clone(r.Payload)
	r.Previous = slices.Clone(r.Previous)
	return r
}

// cursorEspejo entiende el cursor del servidor: vacío (la cabeza) o un `seq`.
func cursorEspejo(cursor string) (int64, bool) {
	if cursor == "" {
		return 1 << 62, true
	}
	seq, err := strconv.ParseInt(cursor, 10, 64)
	if err != nil || seq <= 0 || strconv.FormatInt(seq, 10) != cursor {
		return 0, false
	}
	return seq, true
}

// indiceBajo es el primer índice del tramo con seq menor que antes. Con el cerrojo.
func (e *espejo) indiceBajo(antes int64) int {
	return sort.Search(len(e.tramo), func(i int) bool { return e.tramo[i].seq < antes })
}

// conocido devuelve una copia del registro si ya se vio.
func (e *espejo) conocido(id string) (storage.Record, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if r, ok := e.porID[id]; ok {
		return clonarRegistro(r), true
	}
	if r, ok := e.sueltos[id]; ok {
		return clonarRegistro(r), true
	}
	return storage.Record{}, false
}

// recordar apunta un registro leído suelto del servidor, ya abierto y comprobado.
func (e *espejo) recordar(id string, r storage.Record) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, ok := e.porID[id]; ok {
		return
	}
	if e.sueltos == nil {
		e.sueltos = map[string]storage.Record{}
	}
	if _, ok := e.sueltos[id]; !ok && len(e.sueltos) >= topeSueltos {
		// Pasado el tope se empieza de nuevo: es una ayuda, no un registro de nada.
		e.vaciarSueltos()
	}
	if previo, ok := e.sueltos[id]; ok {
		clear(previo.Payload)
	}
	e.sueltos[id] = clonarRegistro(r)
}

func (e *espejo) vaciarSueltos() {
	for id, r := range e.sueltos {
		clear(r.Payload)
		delete(e.sueltos, id)
	}
}

// indexar apunta por id los registros de unas entradas nuevas del tramo. Con el cerrojo.
func (e *espejo) indexar(entradas []entradaEspejo) {
	if e.porID == nil {
		e.porID = map[string]storage.Record{}
	}
	for _, entrada := range entradas {
		if entrada.registro == nil {
			continue
		}
		e.porID[entrada.id] = *entrada.registro
		if suelto, ok := e.sueltos[entrada.id]; ok {
			clear(suelto.Payload)
			delete(e.sueltos, entrada.id)
		}
	}
}

// olvidar tira el tramo: lo guardado no es de este historial. Con el cerrojo.
func (e *espejo) olvidar() {
	for _, entrada := range e.tramo {
		if entrada.registro != nil {
			clear(entrada.registro.Payload)
		}
	}
	e.tramo, e.completo = nil, false
	clear(e.porID)
}

// vaciar borra todo, bytes incluidos. Lo llama Close.
func (e *espejo) vaciar() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.olvidar()
	e.vaciarSueltos()
}

// paginaDelServidor pide una página y la comprueba: de esta bóveda y de más nuevo a más
// viejo, con el `seq` del último como cursor si queda más.
func (v *Vault) paginaDelServidor(ctx context.Context, cursor string) ([]paginaCruda, string, error) {
	page, err := v.server.PQVaultRecords(ctx, v.scope, v.vaultID, cursor, paginaServidor)
	if err != nil {
		return nil, "", err
	}
	if len(page.Entries) > paginaServidor {
		return nil, "", storage.ErrRecord
	}
	anterior, _ := cursorEspejo(cursor)
	out := make([]paginaCruda, 0, len(page.Entries))
	vistos := map[string]bool{}
	for _, item := range page.Entries {
		ref := storage.Reference{RoomID: item.VaultID, EventID: item.EventID}
		if item.VaultID != v.vaultID || !ref.Valid() {
			return nil, "", ErrIdentity
		}
		if item.Seq < 1 || item.Seq >= anterior || vistos[item.EventID] {
			return nil, "", storage.ErrRecord
		}
		vistos[item.EventID] = true
		anterior = item.Seq
		wire, found, err := pqc.DecodeStorageMessage(item.Payload)
		if err != nil || !found {
			return nil, "", storage.ErrRecord
		}
		out = append(out, paginaCruda{seq: item.Seq, ref: ref, wire: wire})
	}
	if page.NextCursor != "" && (len(out) == 0 || page.NextCursor != strconv.FormatInt(out[len(out)-1].seq, 10)) {
		return nil, "", storage.ErrRecord
	}
	return out, page.NextCursor, nil
}

type paginaCruda struct {
	seq  int64
	ref  storage.Reference
	wire pqc.StorageWire
}

// abrirPagina abre y comprueba las entradas de una página. Nada de ella se da por
// bueno hasta que abre toda: un registro que no abre corta la lectura.
func (v *Vault) abrirPagina(ctx context.Context, crudas []paginaCruda) ([]entradaEspejo, error) {
	out := make([]entradaEspejo, 0, len(crudas))
	fallo := func(err error) ([]entradaEspejo, error) {
		for _, entrada := range out {
			if entrada.registro != nil {
				clear(entrada.registro.Payload)
			}
		}
		return nil, err
	}
	for _, cruda := range crudas {
		entrada := entradaEspejo{seq: cruda.seq, id: cruda.ref.EventID}
		if cruda.wire.Kind != "fragment" {
			// Lo que esta misma bóveda acaba de publicar ya se releyó del servidor: es
			// el mismo registro, abierto y comprobado.
			record, ok := v.espejo.sueltos[cruda.ref.EventID]
			if ok {
				record = clonarRegistro(record)
			} else {
				var err error
				if record, err = v.open(ctx, cruda.ref, cruda.wire); err != nil {
					return fallo(err)
				}
			}
			entrada.registro = &record
		}
		out = append(out, entrada)
	}
	return out, nil
}

// refrescarCabeza pregunta al servidor por la cabeza y enlaza lo nuevo con lo que ya
// se tenía. Con el cerrojo del espejo.
func (v *Vault) refrescarCabeza(ctx context.Context) error {
	e := &v.espejo
	var frescas []entradaEspejo
	cursor := ""
	enlazado, fin := false, false
	for {
		crudas, siguiente, err := v.paginaDelServidor(ctx, cursor)
		if err != nil {
			return err
		}
		nuevas := crudas
		if len(e.tramo) > 0 {
			cima := e.tramo[0]
			if en := slices.IndexFunc(crudas, func(c paginaCruda) bool { return c.seq <= cima.seq }); en >= 0 {
				if crudas[en].seq == cima.seq && crudas[en].ref.EventID == cima.id {
					nuevas, enlazado = crudas[:en], true
				} else {
					// Lo guardado no es de este historial: no vale nada de ello.
					e.olvidar()
				}
			}
		}
		abiertas, err := v.abrirPagina(ctx, nuevas)
		if err != nil {
			return err
		}
		frescas = append(frescas, abiertas...)
		if enlazado {
			break
		}
		if siguiente == "" {
			fin = true
			break
		}
		// Sin nada con lo que enlazar basta esta página: el resto se pide por abajo.
		if len(e.tramo) == 0 {
			break
		}
		cursor = siguiente
	}
	if !enlazado && len(e.tramo) > 0 {
		// El servidor se acabó sin llegar a lo guardado: tampoco vale.
		e.olvidar()
	}
	if enlazado {
		e.tramo = append(frescas, e.tramo...)
	} else {
		e.tramo, e.completo = frescas, fin
	}
	e.indexar(frescas)
	return nil
}

// extenderAbajo pide la página siguiente por debajo del tramo. Con el cerrojo.
func (v *Vault) extenderAbajo(ctx context.Context) error {
	e := &v.espejo
	if len(e.tramo) == 0 {
		if err := v.refrescarCabeza(ctx); err != nil {
			return err
		}
		if len(e.tramo) == 0 {
			e.completo = true
		}
		return nil
	}
	crudas, siguiente, err := v.paginaDelServidor(ctx, strconv.FormatInt(e.tramo[len(e.tramo)-1].seq, 10))
	if err != nil {
		return err
	}
	abiertas, err := v.abrirPagina(ctx, crudas)
	if err != nil {
		return err
	}
	e.tramo = append(e.tramo, abiertas...)
	e.completo = siguiente == ""
	e.indexar(abiertas)
	return nil
}
