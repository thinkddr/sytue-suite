// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pqvault

import (
	"bytes"
	"context"
	"maps"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"sync"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqc"
)

// espejo guarda, mientras la bóveda está abierta, lo que el catálogo necesita de los
// registros que ya se leyeron del servidor.
//
// Cada operación de un repositorio privado recorre el historial ENTERO de su bóveda
// (storage.LoadAtomicCatalog). La bóveda lo pedía al servidor página a página y abría
// cada registro en cada recorrido. En `services/drive` los registros de una bóveda no
// cambian nunca y se añaden en serie y con `seq` creciente, y el historial se pagina de
// más nuevo a más viejo con ese `seq` como cursor: basta pedir la cabeza para saber qué
// hay de nuevo. Lo único que se quita es el contenido de lo eliminado del todo
// (borrar.go), nunca un índice, así que el catálogo ya visto vale para siempre (enlaza).
//
// SE GUARDAN LOS ÍNDICES Y, CON TOPE, LO PEQUEÑO. El catálogo es lo único que recorre
// el historial, y de cada página se queda con los registros de índice y tira el resto
// (contenidos, manifiestos, miniaturas). La primera versión de este espejo lo guardaba
// TODO, y además entregaba una copia de todo en cada recorrido: la memoria de la app
// crecía con el tamaño de la bóveda entera, y en un teléfono el sistema la cerraba
// (Drive en iOS, v4.0.12). Ahora:
//
//   - el recorrido entrega solo los índices, que es lo que se le pide;
//   - de lo demás se recuerda lo pequeño (el documento de un mensaje, la ficha de un
//     fichero), que es lo que la app lee justo después de recorrer, hasta un tope de
//     bytes; lo grande, o lo que ya no cabe, queda apuntado solo como visto (su `seq` y
//     su id), para no abrirlo otra vez al recorrer, y se pide al servidor si hace falta.
//
// Es el mismo espejo que el de la web (`record-mirror.ts`, ADR 0086). Close borra lo de
// memoria; lo que se guarda en el dispositivo para la próxima apertura está en
// espejo_guardado.go. Sirve las mismas páginas que el servidor (mismo corte y mismo
// cursor) y entrega siempre copias, porque quien lee un registro lo borra al acabar.
type semillaCabeza struct {
	version     int64
	headSeq     int64
	headEventID string
}

type espejo struct {
	mu sync.Mutex
	// guardado es la copia del dispositivo; nil, solo memoria.
	guardado *guardado
	// cerrado: la bóveda se cerró; ya no se guarda nada.
	cerrado bool
	// tramo es lo conocido, de más nuevo a más viejo y sin huecos.
	tramo []entradaEspejo
	// completo: el tramo llega hasta el primer registro de la bóveda.
	completo bool
	// fresco: el servidor ya dijo cuál es la cabeza desde que se abrió la bóveda. Lo
	// recuperado del dispositivo no lo es: por encima puede faltar algo.
	fresco bool
	// semilla es la versión y cabeza devueltas por PQVaultKeys al abrir (un solo uso).
	semilla *semillaCabeza
	// version es la última versión confirmada en el servidor para el tramo actual.
	version int64
	// generacion y reescrituras identifican el estado del tramo para CatalogTailReader.
	generacion   uint64
	reescrituras uint64
	// cambios cuenta las entradas que entraron o salieron del tramo sin guardarse.
	cambios int
	// porID son los índices del tramo.
	porID map[string]storage.Record
	// contenidos son registros del tramo que no son índice y son pequeños, con tope.
	contenidos      map[string]storage.Record
	bytesContenidos int
	// sueltos son los leídos uno a uno (fuera del historial) y los recién publicados,
	// de cualquier papel, con tope de registros y de bytes.
	sueltos      map[string]storage.Record
	bytesSueltos int
}

type entradaEspejo struct {
	seq int64
	id  string
	// registro es nil en lo que el catálogo no usa —un fragmento de otro registro o un
	// registro que no es de índice—: cuenta como recorrido y no se entrega.
	registro *storage.Record
}

const (
	// paginaServidor es lo que el servidor admite por página.
	paginaServidor = 100
	// topeSueltos y topeBytesSueltos: lo leído suelto que se recuerda. Es una ayuda
	// para no pedir dos veces seguidas lo mismo, no una copia de la bóveda.
	topeSueltos      = 4096
	topeBytesSueltos = 8 << 20
	// topeContenido y topeBytesContenidos: lo que se recuerda del tramo sin ser índice.
	// El documento de un mensaje o la ficha de un fichero rondan 1 KiB; una miniatura
	// o un manifiesto grande no entran.
	topeContenido       = 4 << 10
	topeBytesContenidos = 16 << 20
	// rolIndice es el único papel que el catálogo lee del historial.
	rolIndice = "index"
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
	if r, ok := e.contenidos[id]; ok {
		return clonarRegistro(r), true
	}
	if r, ok := e.sueltos[id]; ok {
		return clonarRegistro(r), true
	}
	return storage.Record{}, false
}

// guardarContenido se queda con un registro del tramo que no es índice si es pequeño
// y cabe; si no, lo borra. En los dos casos el registro deja de ser de quien llama.
// Con el cerrojo.
func (e *espejo) guardarContenido(id string, r storage.Record) {
	largo := len(r.Payload)
	if _, ya := e.contenidos[id]; ya || largo > topeContenido || e.bytesContenidos+largo > topeBytesContenidos {
		clear(r.Payload)
		return
	}
	if e.contenidos == nil {
		e.contenidos = map[string]storage.Record{}
	}
	e.contenidos[id] = r
	e.bytesContenidos += largo
	if suelto, ok := e.sueltos[id]; ok {
		e.bytesSueltos -= len(suelto.Payload)
		clear(suelto.Payload)
		delete(e.sueltos, id)
	}
}

// recordar apunta un registro leído suelto del servidor, ya abierto y comprobado.
func (e *espejo) recordar(id string, r storage.Record) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, ok := e.porID[id]; ok {
		return
	}
	if _, ok := e.contenidos[id]; ok {
		return
	}
	largo := len(r.Payload)
	if largo > topeBytesSueltos {
		return
	}
	if previo, ok := e.sueltos[id]; ok {
		e.bytesSueltos -= len(previo.Payload)
		clear(previo.Payload)
		delete(e.sueltos, id)
	}
	if len(e.sueltos) >= topeSueltos || e.bytesSueltos+largo > topeBytesSueltos {
		// Pasado el tope se empieza de nuevo: es una ayuda, no un registro de nada.
		e.vaciarSueltos()
	}
	if e.sueltos == nil {
		e.sueltos = map[string]storage.Record{}
	}
	e.sueltos[id] = clonarRegistro(r)
	e.bytesSueltos += largo
}

func (e *espejo) vaciarSueltos() {
	for id, r := range e.sueltos {
		clear(r.Payload)
		delete(e.sueltos, id)
	}
	e.bytesSueltos = 0
}

// marcaEliminado es lo que lleva el commit de un objeto eliminado del todo. Una cadena de
// los metadatos no puede contenerlo: sus comillas irían escapadas.
var marcaEliminado = []byte(`"state":"deleted"`)

// indexar apunta por id los registros de unas entradas nuevas del tramo. De un objeto que
// consta como eliminado (quizá desde otro equipo) se olvida lo que se recordara de su
// contenido: si hiciera falta, se vuelve a pedir. Con el cerrojo.
func (e *espejo) indexar(entradas []entradaEspejo) {
	if e.porID == nil {
		e.porID = map[string]storage.Record{}
	}
	e.cambios += len(entradas)
	eliminados := map[string]bool{}
	defer func() { e.olvidarContenidos(eliminados) }()
	for _, entrada := range entradas {
		if entrada.registro == nil {
			continue
		}
		if bytes.Contains(entrada.registro.Payload, marcaEliminado) {
			eliminados[entrada.registro.ObjectID] = true
		}
		e.porID[entrada.id] = *entrada.registro
		if suelto, ok := e.sueltos[entrada.id]; ok {
			e.bytesSueltos -= len(suelto.Payload)
			clear(suelto.Payload)
			delete(e.sueltos, entrada.id)
		}
	}
}

// olvidarContenidos borra lo que se recuerda del contenido de esos objetos. Con el cerrojo.
func (e *espejo) olvidarContenidos(objetos map[string]bool) {
	if len(objetos) == 0 {
		return
	}
	for id, r := range e.contenidos {
		if objetos[r.ObjectID] {
			e.bytesContenidos -= len(r.Payload)
			clear(r.Payload)
			delete(e.contenidos, id)
		}
	}
}

// descartarSemilla invalida la cabeza inicial tras una escritura local.
func (e *espejo) descartarSemilla() {
	e.mu.Lock()
	e.semilla = nil
	e.version = 0
	e.mu.Unlock()
}

// olvidar tira el tramo: lo guardado no es de este historial. Con el cerrojo.
func (e *espejo) olvidar() {
	for _, entrada := range e.tramo {
		if entrada.registro != nil {
			clear(entrada.registro.Payload)
		}
	}
	e.tramo, e.completo, e.version = nil, false, 0
	e.reescrituras++
	clear(e.porID)
	for id, r := range e.contenidos {
		clear(r.Payload)
		delete(e.contenidos, id)
	}
	e.bytesContenidos = 0
}

// vaciar borra todo, bytes incluidos. Lo llama Close.
func (e *espejo) vaciar() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.cerrado = true
	e.olvidar()
	e.vaciarSueltos()
}

// quitar olvida unos registros que ya no están en el servidor: el tramo no los recorre y
// no se vuelven a servir de memoria.
func (e *espejo) quitar(ids map[string]bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.quitarDelTramo(ids)
}

// quitarDelTramo es quitar con el cerrojo.
func (e *espejo) quitarDelTramo(ids map[string]bool) {
	antes := len(e.tramo)
	e.tramo = slices.DeleteFunc(e.tramo, func(entrada entradaEspejo) bool { return ids[entrada.id] })
	if quitados := antes - len(e.tramo); quitados > 0 {
		e.cambios += quitados
		e.reescrituras++
		e.version = 0
	}
	for id := range ids {
		if r, ok := e.contenidos[id]; ok {
			e.bytesContenidos -= len(r.Payload)
			clear(r.Payload)
			delete(e.contenidos, id)
		}
		if r, ok := e.sueltos[id]; ok {
			e.bytesSueltos -= len(r.Payload)
			clear(r.Payload)
			delete(e.sueltos, id)
		}
	}
}

// ausentes son, de ids, los registros que se sabe que ya no están en la bóveda: el
// historial se recorrió entero y no los tiene. Sin haberlo recorrido entero no se sabe de
// ninguno. Al revés no vale: uno que sí está en el tramo pudo borrarlo otro dispositivo.
func (e *espejo) ausentes(ids map[string]bool) map[string]bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.completo || !e.fresco || len(ids) == 0 {
		return nil
	}
	faltan := maps.Clone(ids)
	for _, entrada := range e.tramo {
		delete(faltan, entrada.id)
	}
	return faltan
}

// paginaDelServidor pide una página y la comprueba: de esta bóveda y de más nuevo a más
// viejo, con el `seq` del último como cursor si queda más.
func (v *Vault) paginaDelServidor(ctx context.Context, cursor string) ([]paginaCruda, string, int64, error) {
	return v.paginaDelServidorConMin(ctx, cursor, 0)
}

func (v *Vault) paginaDelServidorConMin(ctx context.Context, cursor string, minSeq int64) ([]paginaCruda, string, int64, error) {
	var (
		page api.PQVaultRecordPage
		err  error
	)
	if minSeq > 0 {
		if ranged, ok := v.server.(interface {
			PQVaultRecordsRange(context.Context, storage.Scope, string, string, int64, int) (api.PQVaultRecordPage, error)
		}); ok {
			page, err = ranged.PQVaultRecordsRange(ctx, v.scope, v.vaultID, cursor, minSeq, paginaServidor)
		} else {
			page, err = v.server.PQVaultRecords(ctx, v.scope, v.vaultID, cursor, paginaServidor)
		}
	} else {
		page, err = v.server.PQVaultRecords(ctx, v.scope, v.vaultID, cursor, paginaServidor)
	}
	if err != nil {
		return nil, "", 0, err
	}
	if len(page.Entries) > paginaServidor {
		return nil, "", 0, storage.ErrRecord
	}
	anterior, _ := cursorEspejo(cursor)
	out := make([]paginaCruda, 0, len(page.Entries))
	vistos := map[string]bool{}
	for _, item := range page.Entries {
		ref := storage.Reference{RoomID: item.VaultID, EventID: item.EventID}
		if item.VaultID != v.vaultID || !ref.Valid() {
			return nil, "", 0, ErrIdentity
		}
		if item.Seq < 1 || item.Seq >= anterior || vistos[item.EventID] {
			return nil, "", 0, storage.ErrRecord
		}
		vistos[item.EventID] = true
		anterior = item.Seq
		wire, found, err := pqc.DecodeStorageMessage(item.Payload)
		if err != nil || !found {
			return nil, "", 0, storage.ErrRecord
		}
		out = append(out, paginaCruda{seq: item.Seq, ref: ref, wire: wire})
	}
	if page.NextCursor != "" && (len(out) == 0 || page.NextCursor != strconv.FormatInt(out[len(out)-1].seq, 10)) {
		return nil, "", 0, storage.ErrRecord
	}
	return out, page.NextCursor, page.Version, nil
}

type paginaCruda struct {
	seq  int64
	ref  storage.Reference
	wire pqc.StorageWire
}

// abridores es cuántos registros se abren a la vez. Abrir es CPU (y red, si el registro
// va partido): uno detrás de otro, la primera lectura de una bóveda usaba un solo núcleo.
var abridores = min(runtime.GOMAXPROCS(0), 8)

// abrirPagina abre y comprueba las entradas de una página, varias a la vez. Nada de ella
// se da por bueno hasta que abre toda: un registro que no abre corta la lectura. Con el
// cerrojo del espejo.
//
// El papel de un registro va dentro del sobre cifrado, así que hay que abrirlo una vez
// para saberlo. De lo que no es de índice, que el catálogo no usa, la entrada queda sin
// registro y se recuerda aparte lo pequeño (guardarContenido). Lo que esta misma bóveda
// acaba de publicar o de leer ya está abierto y comprobado (sueltos).
func (v *Vault) abrirPagina(ctx context.Context, crudas []paginaCruda) ([]entradaEspejo, error) {
	e := &v.espejo
	abiertos := make([]*storage.Record, len(crudas))
	// El primer fallo para a los demás y es el que se cuenta, no los que él provoca.
	vida, parar := context.WithCancelCause(ctx)
	defer parar(nil)
	turnos := make(chan struct{}, abridores)
	var grupo sync.WaitGroup
	for i, cruda := range crudas {
		if cruda.wire.Kind == "fragment" {
			continue
		}
		if suelto, ok := e.sueltos[cruda.ref.EventID]; ok {
			record := clonarRegistro(suelto)
			abiertos[i] = &record
			continue
		}
		turnos <- struct{}{}
		grupo.Go(func() {
			defer func() { <-turnos }()
			if vida.Err() != nil {
				return
			}
			record, err := v.open(vida, cruda.ref, cruda.wire)
			if err != nil {
				parar(err)
				return
			}
			abiertos[i] = &record
		})
	}
	grupo.Wait()
	if err := context.Cause(vida); err != nil {
		for _, record := range abiertos {
			if record != nil {
				clear(record.Payload)
			}
		}
		return nil, err
	}
	out := make([]entradaEspejo, len(crudas))
	for i, cruda := range crudas {
		out[i] = entradaEspejo{seq: cruda.seq, id: cruda.ref.EventID}
		switch record := abiertos[i]; {
		case record == nil:
		case record.Role == rolIndice:
			out[i].registro = record
		default:
			e.guardarContenido(cruda.ref.EventID, *record)
		}
	}
	return out, nil
}

// enlaza dice si `cruda`, lo más nuevo del servidor que no es más nuevo que el tramo, está
// en él. Lo de encima ya no lo da el servidor: vale solo si no era de índice, que es lo
// que se elimina del todo desde otro equipo, y entonces se olvida también aquí. Un índice
// no se borra nunca: si falta uno, el historial es otro. Con el cerrojo.
func (e *espejo) enlaza(cruda paginaCruda) bool {
	en := e.indiceBajo(cruda.seq + 1)
	if en == len(e.tramo) || e.tramo[en].seq != cruda.seq || e.tramo[en].id != cruda.ref.EventID {
		return false
	}
	faltan := map[string]bool{}
	for _, entrada := range e.tramo[:en] {
		if entrada.registro != nil {
			return false
		}
		faltan[entrada.id] = true
	}
	if len(faltan) > 0 {
		e.quitarDelTramo(faltan)
	}
	return true
}

func (e *espejo) coincideSemilla(s *semillaCabeza) bool {
	if s == nil || s.version <= 0 || !e.completo || e.version != s.version {
		return false
	}
	if s.headSeq == 0 {
		return len(e.tramo) == 0 && s.headEventID == ""
	}
	return len(e.tramo) > 0 && e.tramo[0].seq == s.headSeq && e.tramo[0].id == s.headEventID
}

// refrescarCabeza pregunta al servidor por la cabeza y enlaza lo nuevo con lo que ya
// se tenía. Con el cerrojo del espejo.
func (v *Vault) refrescarCabeza(ctx context.Context) error {
	e := &v.espejo
	semilla := e.semilla
	e.semilla = nil
	if e.coincideSemilla(semilla) {
		e.fresco = true
		return nil
	}
	var minSeq int64
	if semilla != nil && len(e.tramo) > 0 && semilla.headSeq > e.tramo[0].seq {
		minSeq = e.tramo[0].seq
	}
	var (
		frescas       []entradaEspejo
		versionCabeza int64
	)
	cursor := ""
	var enlazado, fin bool
	for {
		crudas, siguiente, ver, err := v.pedirPaginaCabeza(ctx, cursor, minSeq)
		if err != nil {
			return err
		}
		if cursor == "" && ver > 0 {
			versionCabeza = ver
		}
		var nuevas []paginaCruda
		nuevas, enlazado = e.enlazarPagina(crudas)
		abiertas, err := v.abrirPagina(ctx, nuevas)
		if err != nil {
			return err
		}
		frescas = append(frescas, abiertas...)
		if enlazado || siguiente == "" || len(e.tramo) == 0 {
			fin = !enlazado && siguiente == ""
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
	e.actualizarVersionCabeza(semilla, versionCabeza)
	e.fresco = true
	return nil
}

func (v *Vault) pedirPaginaCabeza(ctx context.Context, cursor string, minSeq int64) ([]paginaCruda, string, int64, error) {
	if cursor != "" || minSeq <= 0 {
		return v.paginaDelServidor(ctx, cursor)
	}
	crudas, siguiente, ver, err := v.paginaDelServidorConMin(ctx, "", minSeq)
	if err != nil {
		return nil, "", 0, err
	}
	// Si el ancla no apareció en la respuesta acotada (p. ej. borrada), caemos al
	// recorrido normal sin `min_seq`.
	e := &v.espejo
	if siguiente == "" && len(e.tramo) > 0 && !slices.ContainsFunc(crudas, func(c paginaCruda) bool { return c.seq <= e.tramo[0].seq }) {
		return v.paginaDelServidor(ctx, "")
	}
	return crudas, siguiente, ver, nil
}

func (e *espejo) enlazarPagina(crudas []paginaCruda) ([]paginaCruda, bool) {
	if len(e.tramo) == 0 {
		return crudas, false
	}
	cima := e.tramo[0].seq
	en := slices.IndexFunc(crudas, func(c paginaCruda) bool { return c.seq <= cima })
	if en < 0 {
		return crudas, false
	}
	if e.enlaza(crudas[en]) {
		return crudas[:en], true
	}
	// Lo guardado no es de este historial: no vale nada de ello.
	e.olvidar()
	return crudas, false
}

func (e *espejo) actualizarVersionCabeza(semilla *semillaCabeza, versionCabeza int64) {
	versionConfirmada := versionCabeza
	if versionConfirmada == 0 && semilla != nil && semilla.version > 0 {
		var cima *entradaEspejo
		if len(e.tramo) > 0 {
			cima = &e.tramo[0]
		}
		if (semilla.headSeq == 0 && cima == nil) || (cima != nil && cima.seq == semilla.headSeq && cima.id == semilla.headEventID) {
			versionConfirmada = semilla.version
		}
	}
	if versionConfirmada <= 0 {
		e.version = 0
		return
	}
	if e.version != versionConfirmada {
		e.version = versionConfirmada
		if e.completo && e.cambios == 0 {
			e.cambios = 1
		}
	}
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
	crudas, siguiente, _, err := v.paginaDelServidor(ctx, strconv.FormatInt(e.tramo[len(e.tramo)-1].seq, 10))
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
