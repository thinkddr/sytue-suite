// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pqvault

// El espejo en el dispositivo (ADR 0098). Sin él, cada vez que se abría una app había que
// volver a bajar y a descifrar la bóveda entera, página a página; con él, abrir cuesta
// preguntar por la cabeza y descifrar solo lo nuevo. La web ya lo hacía.
//
// CON QUÉ CLAVE. La saca la bóveda de su clave de propietario (HKDF-SHA256), y no pasa por
// el llavero ni se escribe en ningún sitio: para leer lo guardado hay que abrir antes la
// bóveda, con la clave de desbloqueo de Sytue ID. Lo que quedara en el disco después de
// salir no lo abre nadie. Por eso mismo lo comparten las apps del dispositivo que abren la
// misma bóveda: lo que descifró Drive ya no lo descifra Photos.
//
// QUÉ SE GUARDA. Lo mismo que hay en memoria del tramo, y solo cuando llega hasta el
// primer registro: los índices y lo pequeño. Va en trozos por orden de `seq`; añadir
// reescribe el último, y eliminar, el suyo.
//
// QUÉ SE CREE. Nada que no cuadre: cada trozo va autenticado y su resumen está en la
// cabecera. Dos apps pueden escribir a la vez, sin cerrojo (en iOS, una app suspendida con
// uno cogido en el App Group muere): si una pisa a la otra, el trozo no cuadra y al cargar
// vale lo de debajo, que es lo más viejo y no cambia; lo de encima se pide otra vez. Y lo
// cargado tiene que enlazar con lo que el servidor dice ahora (refrescarCabeza).
//
// Un fallo del disco nunca impide abrir ni publicar: se sigue solo con la memoria.

import (
	"context"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strconv"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

const (
	versionGuardado = 1
	espacioGuardado = "pq-vault-mirror-v1"
	idCabecera      = "head"
	// entradasPorTrozo es lo que se reescribe al añadir: unas decenas de KiB.
	entradasPorTrozo = 128
	// esperaGuardar junta en una escritura lo que entra seguido: en una importación cada
	// publicación va detrás de un recorrido que trae uno o dos registros.
	esperaGuardar = 1500 * time.Millisecond
	infoGuardado  = "sytue-pq-vault-mirror-v1\x00"
)

// guardado es la copia del espejo en el dispositivo.
type guardado struct {
	// mu ordena las escrituras; se coge antes que el cerrojo del espejo.
	mu         sync.Mutex
	store      *offline.Store
	dir, dueno string
	// Lo que sigue va con el cerrojo del espejo.
	//
	// pendiente: hay un guardado apuntado o en marcha.
	pendiente bool
	// escrito: en el dispositivo ya hay algo de esta bóveda.
	escrito bool
	// roto: una escritura falló; esta sesión sigue solo con la memoria.
	roto bool
	// malos son los trozos que no cuadraron al cargar, o que no se llegaron a mirar: se
	// reescriben aunque la cabecera diga que son como tienen que ser.
	malos []trozoCabecera
}

type cabeceraGuardada struct {
	V       int             `json:"v"`
	VaultID string          `json:"vault"`
	KeyID   string          `json:"key"`
	Version int64           `json:"ver,omitempty"`
	Trozos  []trozoCabecera `json:"chunks"` // de más viejo a más nuevo
}

type trozoCabecera struct {
	// Desde es el `seq` de su primera entrada al crearlo; le pone nombre y límite.
	Desde int64 `json:"from"`
	// Firma resume qué entradas lleva: con la misma no hay que reescribirlo.
	Firma string `json:"sig"`
	// Resumen es el SHA-256 de lo escrito.
	Resumen string `json:"sum"`
}

func (t trozoCabecera) id() string { return "c/" + strconv.FormatInt(t.Desde, 10) }

type entradaGuardada struct {
	Seq int64  `json:"s"`
	ID  string `json:"i"`
	// Registro falta en lo que solo cuenta como visto.
	Registro *registroGuardado `json:"r,omitempty"`
	// Fragmentos son los de un registro que iba partido (Vault.fragmentos).
	Fragmentos []string `json:"f,omitempty"`
}

type registroGuardado struct {
	V        int      `json:"v"`
	Objeto   string   `json:"o"`
	Revision string   `json:"n"`
	Papel    string   `json:"k"`
	Previos  []string `json:"p,omitempty"`
	Carga    []byte   `json:"d"`
}

// abrirGuardado prepara la copia del dispositivo bajo `dir`; nil si no se puede.
func abrirGuardado(ctx context.Context, dir string, scope storage.Scope, vaultID string, owner []byte) *guardado {
	if dir == "" {
		return nil
	}
	store, err := offline.OpenDerivedContext(ctx, dir, func(name string) ([]byte, error) {
		return hkdf.Key(sha256.New, owner, nil, infoGuardado+vaultID+"\x00"+name, 32)
	})
	if err != nil {
		slog.Warn("pqvault: el espejo del dispositivo no abre; solo memoria", "error", err)
		return nil
	}
	return &guardado{store: store, dir: dir, dueno: scope.Tenant + "\x00" + scope.Subject + "\x00" + scope.Product}
}

func (g *guardado) tirar(ctx context.Context) {
	if err := offline.DiscardDirectoryOwnerContext(ctx, g.dir, g.dueno, espacioGuardado); err != nil {
		slog.Warn("pqvault: no se pudo tirar el espejo del dispositivo", "error", err)
	}
}

// leer es la cabecera guardada de esta bóveda. `tirar` dice que lo que hay no sirve: de
// otra bóveda (una vaciada), de otra versión o roto.
func (g *guardado) leer(v *Vault) (cabecera cabeceraGuardada, tirar bool, err error) {
	found, err := g.store.Read(g.dueno, espacioGuardado, idCabecera, &cabecera)
	if err != nil {
		return cabeceraGuardada{}, inservible(err), err
	}
	if !found {
		return cabeceraGuardada{}, false, nil
	}
	if cabecera.V != versionGuardado || cabecera.VaultID != v.vaultID || cabecera.KeyID != v.keyID {
		return cabeceraGuardada{}, true, nil
	}
	return cabecera, false, nil
}

// inservible distingue lo que no se va a poder leer nunca de un disco que no deja ahora
// (un teléfono bloqueado).
func inservible(err error) bool {
	var sintaxis *json.SyntaxError
	var tipo *json.UnmarshalTypeError
	return errors.Is(err, offline.ErrCacheCiphertext) || errors.Is(err, storage.ErrRecord) || errors.As(err, &sintaxis) || errors.As(err, &tipo)
}

type trozoLeido struct {
	entradas []entradaGuardada
	err      error
}

// cargarEspejo recupera lo guardado leyendo y verificando los trozos en paralelo.
// Con el cerrojo del espejo y el tramo vacío.
func (v *Vault) cargarEspejo(ctx context.Context) {
	e := &v.espejo
	g := e.guardado
	if g == nil || len(e.tramo) > 0 {
		return
	}
	cabecera, tirar, err := g.leer(v)
	if tirar {
		g.tirar(ctx)
	}
	if err != nil || tirar {
		return
	}
	if len(cabecera.Trozos) == 0 {
		if cabecera.Version > 0 {
			e.completo, g.escrito, e.version = true, true, cabecera.Version
		}
		return
	}
	resultados := g.leerTrozos(v, cabecera.Trozos)
	trozos, total := g.recogerTrozos(cabecera.Trozos, resultados)
	if total == 0 {
		return
	}
	e.tramo = make([]entradaEspejo, 0, total)
	for _, entradas := range slices.Backward(trozos) {
		for _, guardada := range slices.Backward(entradas) {
			e.tramo = append(e.tramo, v.recuperar(guardada))
		}
	}
	e.completo, g.escrito = true, true
	if len(g.malos) == 0 {
		e.version = cabecera.Version
	}
	e.indexar(e.tramo)
	e.cambios = 0
}

func (g *guardado) leerTrozos(v *Vault, lista []trozoCabecera) []trozoLeido {
	n := len(lista)
	resultados := make([]trozoLeido, n)
	if n == 1 || abridores <= 1 {
		for i, trozo := range lista {
			entradas, err := g.leerTrozo(v, trozo, 0)
			resultados[i] = trozoLeido{entradas: entradas, err: err}
		}
		return resultados
	}
	turnos := make(chan struct{}, min(abridores, n))
	var grupo sync.WaitGroup
	for i, trozo := range lista {
		turnos <- struct{}{}
		grupo.Go(func() {
			defer func() { <-turnos }()
			entradas, err := g.leerTrozo(v, trozo, 0)
			resultados[i] = trozoLeido{entradas: entradas, err: err}
		})
	}
	grupo.Wait()
	return resultados
}

func (g *guardado) recogerTrozos(lista []trozoCabecera, resultados []trozoLeido) ([][]entradaGuardada, int) {
	var trozos [][]entradaGuardada
	anterior, total := int64(0), 0
	for i, res := range resultados {
		if res.err != nil || (len(res.entradas) > 0 && res.entradas[0].Seq <= anterior) {
			// Lo de debajo sí cuadra, y llega hasta el primer registro. El resto se pide.
			if res.err != nil {
				slog.Info("pqvault: el espejo del dispositivo se queda corto", "error", res.err)
			}
			limpiarTrozosLeidos(resultados[i:])
			g.malos = lista[i:]
			break
		}
		if len(res.entradas) > 0 {
			anterior = res.entradas[len(res.entradas)-1].Seq
		}
		trozos = append(trozos, res.entradas)
		total += len(res.entradas)
	}
	return trozos, total
}

func limpiarTrozosLeidos(resultados []trozoLeido) {
	for _, res := range resultados {
		for _, ent := range res.entradas {
			if ent.Registro != nil {
				clear(ent.Registro.Carga)
			}
		}
	}
}

// recuperar devuelve una entrada ya comprobada (leerTrozo) al tramo. Con el cerrojo.
func (v *Vault) recuperar(guardada entradaGuardada) entradaEspejo {
	entrada := entradaEspejo{seq: guardada.Seq, id: guardada.ID}
	if len(guardada.Fragmentos) > 0 {
		v.fragmentos.Store(guardada.ID, guardada.Fragmentos)
	}
	if guardada.Registro == nil {
		return entrada
	}
	record := guardada.Registro.registro(v.scope)
	if record.Role == rolIndice {
		entrada.registro = &record
	} else {
		v.espejo.guardarContenido(guardada.ID, record)
	}
	return entrada
}

// leerTrozo lee un trozo y lo comprueba entero: es el de la cabecera, sus registros son
// válidos y va, en orden, detrás de `anterior`.
func (g *guardado) leerTrozo(v *Vault, trozo trozoCabecera, anterior int64) ([]entradaGuardada, error) {
	var raw json.RawMessage
	found, err := g.store.Read(g.dueno, espacioGuardado, trozo.id(), &raw)
	defer clear(raw)
	if err != nil {
		return nil, err
	}
	if sum := sha256.Sum256(raw); !found || hex.EncodeToString(sum[:]) != trozo.Resumen {
		return nil, storage.ErrRecord
	}
	var entradas []entradaGuardada
	if err := json.Unmarshal(raw, &entradas); err != nil {
		return nil, err
	}
	for _, entrada := range entradas {
		ref := storage.Reference{RoomID: v.vaultID, EventID: entrada.ID}
		if entrada.Seq <= anterior || !ref.Valid() {
			return nil, storage.ErrRecord
		}
		anterior = entrada.Seq
		if entrada.Registro != nil && entrada.Registro.registro(v.scope).Validate(v.scope) != nil {
			return nil, storage.ErrRecord
		}
	}
	return entradas, nil
}

func (r *registroGuardado) registro(scope storage.Scope) storage.Record {
	return storage.Record{Version: r.V, Scope: scope, ObjectID: r.Objeto, RevisionID: r.Revision, Role: r.Papel, Previous: r.Previos, Payload: r.Carga}
}

// apuntarGuardado deja para enseguida guardar lo que haya cambiado del tramo. Con el
// cerrojo del espejo.
func (v *Vault) apuntarGuardado() {
	e := &v.espejo
	g := e.guardado
	if g == nil || g.roto || g.pendiente || e.cerrado || !e.completo || e.cambios == 0 {
		return
	}
	g.pendiente = true
	espera := esperaGuardar
	if !g.escrito || e.cambios >= entradasPorTrozo {
		// Lo caro de repetir no se deja a que la app siga abierta un rato más.
		espera = 0
	}
	time.AfterFunc(espera, v.guardarEspejo)
}

// guardarEspejo escribe los trozos que no están ya como son ahora.
func (v *Vault) guardarEspejo() {
	e := &v.espejo
	g := e.guardado
	if g == nil {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	// Lo que hay escrito puede ser de otra app: se mira cada vez.
	antes, _, err := g.leer(v)
	if err != nil && inservible(err) {
		err = nil // Se escribe encima.
	}
	e.mu.Lock()
	g.pendiente = false
	if err != nil || g.roto || e.cerrado || !e.completo || (len(e.tramo) == 0 && e.version == 0) {
		e.mu.Unlock()
		return
	}
	trozos, nuevos := v.repartir(antes.Trozos)
	cambios, version := e.cambios, e.version
	e.mu.Unlock()
	err = g.escribir(v, antes, version, trozos, nuevos)
	e.mu.Lock()
	defer e.mu.Unlock()
	if err != nil {
		slog.Warn("pqvault: no se pudo guardar el espejo en el dispositivo; solo memoria", "error", err)
		g.roto = true
		return
	}
	g.escrito, g.malos = true, nil
	e.cambios -= cambios
}

// trozoNuevo es un trozo que hay que escribir.
type trozoNuevo struct {
	posicion int
	entradas []entradaGuardada
}

func (n trozoNuevo) borrar() {
	for _, entrada := range n.entradas {
		if entrada.Registro != nil {
			clear(entrada.Registro.Carga)
		}
	}
}

// escribir pone los trozos nuevos, después la cabecera que los nombra y al final quita los
// que ya no nombra nadie: un corte a medias deja un trozo que no cuadra, nunca uno falso.
func (g *guardado) escribir(v *Vault, antesCabecera cabeceraGuardada, version int64, trozos []trozoCabecera, nuevos []trozoNuevo) error {
	antes := antesCabecera.Trozos
	defer func() {
		for _, nuevo := range nuevos {
			nuevo.borrar()
		}
	}()
	for _, nuevo := range nuevos {
		raw, err := json.Marshal(nuevo.entradas)
		if err != nil {
			return err
		}
		trozo := &trozos[nuevo.posicion]
		sum := sha256.Sum256(raw)
		trozo.Resumen = hex.EncodeToString(sum[:])
		err = g.store.Write(g.dueno, espacioGuardado, trozo.id(), json.RawMessage(raw))
		clear(raw)
		if err != nil {
			return err
		}
	}
	if slices.Equal(antes, trozos) && antesCabecera.Version == version {
		return nil
	}
	if err := g.store.Write(g.dueno, espacioGuardado, idCabecera, cabeceraGuardada{V: versionGuardado, VaultID: v.vaultID, KeyID: v.keyID, Version: version, Trozos: trozos}); err != nil {
		return err
	}
	for _, viejo := range antes {
		if slices.ContainsFunc(trozos, func(t trozoCabecera) bool { return t.Desde == viejo.Desde }) {
			continue
		}
		if err := g.store.Delete(g.dueno, espacioGuardado, viejo.id()); err != nil {
			return err
		}
	}
	return nil
}

// repartir corta el tramo en trozos, por donde ya estaba cortado, y copia los que han
// cambiado. Con el cerrojo del espejo.
func (v *Vault) repartir(antes []trozoCabecera) ([]trozoCabecera, []trozoNuevo) {
	tramo := v.espejo.tramo // de más nuevo a más viejo
	var trozos []trozoCabecera
	var nuevos []trozoNuevo
	fin := len(tramo) // exclusivo; se avanza hacia lo nuevo
	for corte := 0; fin > 0; {
		desde := tramo[fin-1].seq
		// El corte de siempre al que pertenece esta entrada, y el siguiente.
		for corte < len(antes) && antes[corte].Desde <= desde {
			corte++
		}
		var previo *trozoCabecera
		if corte > 0 && (len(trozos) == 0 || trozos[len(trozos)-1].Desde < antes[corte-1].Desde) {
			previo = &antes[corte-1]
			desde = previo.Desde
		}
		inicio := max(0, fin-entradasPorTrozo)
		if corte < len(antes) {
			inicio = max(inicio, v.espejo.indiceBajo(antes[corte].Desde))
		}
		grupo := tramo[inicio:fin]
		firma := v.firmaDe(grupo)
		trozo := trozoCabecera{Desde: desde, Firma: firma}
		if previo != nil && previo.Firma == firma && !slices.Contains(v.espejo.guardado.malos, *previo) {
			trozo.Resumen = previo.Resumen
		} else {
			nuevos = append(nuevos, trozoNuevo{posicion: len(trozos), entradas: v.copiar(grupo)})
		}
		trozos = append(trozos, trozo)
		fin = inicio
	}
	return trozos, nuevos
}

// firmaDe resume qué se guardaría de esas entradas. Un registro no cambia nunca: basta
// con cuáles son y de cuáles se tiene el contenido. Con el cerrojo.
func (v *Vault) firmaDe(grupo []entradaEspejo) string {
	raw := make([]byte, 0, 9*len(grupo))
	for _, entrada := range grupo {
		tiene := byte(0)
		if entrada.registro != nil {
			tiene = 1
		} else if _, ok := v.espejo.contenidos[entrada.id]; ok {
			tiene = 2
		}
		raw = append(binary.BigEndian.AppendUint64(raw, uint64(entrada.seq)), tiene) //nolint:gosec // G115: un `seq` es siempre positivo.
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// copiar pasa unas entradas a la forma guardada, de más vieja a más nueva. Con el cerrojo.
func (v *Vault) copiar(grupo []entradaEspejo) []entradaGuardada {
	out := make([]entradaGuardada, 0, len(grupo))
	for _, entrada := range slices.Backward(grupo) {
		guardada := entradaGuardada{Seq: entrada.seq, ID: entrada.id, Fragmentos: v.fragmentsOf(entrada.id)}
		record, ok := v.espejo.contenidos[entrada.id]
		if entrada.registro != nil {
			record, ok = *entrada.registro, true
		}
		if ok {
			record = clonarRegistro(record)
			guardada.Registro = &registroGuardado{V: record.Version, Objeto: record.ObjectID, Revision: record.RevisionID, Papel: record.Role, Previos: record.Previous, Carga: record.Payload}
		}
		out = append(out, guardada)
	}
	return out
}
