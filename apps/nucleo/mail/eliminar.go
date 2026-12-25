// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/paralelo"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

// ELIMINAR DEL TODO.
//
// Eliminar un mensaje publica su commit `deleted`, el que ya leen todas las apps
// publicadas, y en la MISMA operación borra del servidor el contenido de todas sus
// revisiones, el de su MIME y el de lo que se importó de él. Hasta la v4.0.44 solo se
// publicaba el commit: el mensaje dejaba de verse y su contenido cifrado se quedaba en el
// servidor para siempre.
//
// Es código que destruye datos: ante la duda no se borra nada y se devuelve un error. Lo
// que usa algo que se queda, se queda. Qué contenido es de cada objeto sale del catálogo
// autenticado y lo comprueba la bóveda (pqvault.Vault.EraseObjects); aquí se decide qué
// objetos son de un mensaje.
//
// Mover a la papelera no es eliminar: es MoveMany.

// borradoReal es la bóveda que sabe borrar del todo: pqvault.Vault en la app nativa y
// webport.Storage en la web. Sobre Matrix no hay, y se queda la marca de antes.
type borradoReal interface {
	Version(context.Context) (int64, error)
	EraseObjects(context.Context, int64, storage.AtomicCatalogSnapshot, []pqvault.EraseObject) error
}

const (
	// intentosEliminar: cuántas veces se vuelve a decidir si la bóveda cambió entre medias.
	intentosEliminar = 3
	// tandaEliminar son los mensajes de una operación: con lo suyo caben en una petición
	// (api.MaxPQVaultEraseCommits), y entre tanda y tanda se suelta el repositorio.
	tandaEliminar = 100
	// tandasFallidas: cuántas tandas pueden fallar antes de dejarlo. Un mensaje dañado no
	// impide vaciar lo demás; una retención legal las hace fallar todas.
	tandasFallidas = 3
)

// Delete elimina del todo un mensaje. Uno que no está es ErrNotFound.
func (r *Repository) Delete(parent context.Context, id string) error {
	if err := r.eliminarMensajes(parent, []string{id}, true); err != nil {
		return err
	}
	r.limpiarEliminados(parent)
	return nil
}

// DeleteMany elimina del todo varios mensajes, por tandas, y dice cuántos ya no están. Los
// que ya se habían eliminado cuentan. Con un error, los que falten siguen donde estaban.
func (r *Repository) DeleteMany(parent context.Context, ids []string) (int, error) {
	hechos, fallidas := 0, 0
	var fallo error
	for tanda := range slices.Chunk(slices.Compact(slices.Sorted(slices.Values(ids))), tandaEliminar) {
		if err := r.eliminarMensajes(parent, tanda, false); err != nil {
			if fallo == nil {
				fallo = err
			}
			fallidas++
			if fallidas == tandasFallidas || parent.Err() != nil {
				break
			}
			continue
		}
		hechos += len(tanda)
	}
	if hechos > 0 {
		r.limpiarEliminados(parent)
	}
	return hechos, fallo
}

func (r *Repository) eliminarMensajes(parent context.Context, ids []string, tieneQueEstar bool) error {
	return r.run(parent, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		objetos, err := mensajesPorEliminar(s, ids)
		if err != nil {
			return err
		}
		if len(objetos) == 0 {
			if tieneQueEstar {
				return ErrNotFound
			}
			return nil
		}
		err = r.borrarDelTodo(ctx, func(_ context.Context, s storage.AtomicCatalogSnapshot) ([]pqvault.EraseObject, error) {
			return mensajesPorEliminar(s, ids)
		})
		if !errors.Is(err, api.ErrPQVaultEraseUnavailable) {
			return err
		}
		// Sobre Matrix, o con un servidor que aún no sabe borrar: la marca de siempre.
		for _, id := range ids {
			if object := objectID("message", id); len(heads(s, object)) == 0 || eliminado(s, object) {
				continue
			}
			if err := r.writeDocument(ctx, s, "message", id, []byte(`null`), "deleted"); err != nil {
				return err
			}
		}
		return nil
	})
}

// borrarDelTodo elimina lo que diga decidir. La versión de la bóveda se lee ANTES que el
// catálogo con el que se decide: si alguien publicó después, el servidor lo dice, no se ha
// borrado nada y se vuelve a decidir con lo que haya. decidir no da nada cuando ya no queda
// nada que hacer.
func (r *Repository) borrarDelTodo(ctx context.Context, decidir func(context.Context, storage.AtomicCatalogSnapshot) ([]pqvault.EraseObject, error)) error {
	boveda, ok := r.cfg.Crypto.(borradoReal)
	if !ok {
		return api.ErrPQVaultEraseUnavailable
	}
	var pedido []pqvault.EraseObject
	fallo := pqvault.ErrChanged
	for range intentosEliminar {
		version, err := boveda.Version(ctx)
		if err != nil {
			return err
		}
		s, err := r.cargar(ctx)
		if err != nil {
			return err
		}
		objetos, err := decidir(ctx, s)
		if err != nil {
			return err
		}
		if len(objetos) == 0 {
			// También cuando la respuesta de antes se perdió y el servidor sí lo hizo.
			r.olvidar(ctx, s, pedido)
			return nil
		}
		pedido = objetos
		err = boveda.EraseObjects(ctx, version, s, objetos)
		if err == nil {
			r.olvidar(ctx, s, objetos)
			return nil
		}
		if errors.Is(err, api.ErrPQVaultEraseUnavailable) {
			return err
		}
		if !errors.Is(err, pqvault.ErrChanged) {
			// ¿Lo rechazó o se perdió su respuesta? Lo dice el catálogo; no se repite a ciegas.
			if s, otro := r.cargar(ctx); otro == nil {
				if quedan, otro := decidir(ctx, s); otro == nil && len(quedan) == 0 {
					r.olvidar(ctx, s, objetos)
					return nil
				}
			}
			return err
		}
		fallo = err
	}
	return fallo
}

// olvidar quita de este dispositivo lo que recordaba de lo que se acaba de eliminar: lo
// leído, y lo que hubiera a medias en el diario, que ya no tiene a dónde ir. Es memoria y
// diario locales: si algo falla, lo eliminado sigue eliminado.
func (r *Repository) olvidar(ctx context.Context, s storage.AtomicCatalogSnapshot, objetos []pqvault.EraseObject) {
	if len(objetos) == 0 {
		return
	}
	idos, cabeceras := map[string]bool{}, map[header]bool{}
	for _, objeto := range objetos {
		idos[objeto.ObjectID] = true
		var h header
		if !objeto.Superseded && json.Unmarshal(objeto.Metadata, &h) == nil {
			cabeceras[h] = true
		}
	}
	r.documentos.quitar(idos)
	var sobres []string
	for _, version := range s.History {
		if idos[version.ObjectID] {
			sobres = append(sobres, claveSobre(version.Reference))
		}
	}
	r.olvidarSobres(sobres)
	r.olvidarEscrituras(ctx, cabeceras)
}

// olvidarEscrituras quita del diario las escrituras, sus recibos y las entregas a medias de
// lo que se acaba de eliminar.
func (r *Repository) olvidarEscrituras(ctx context.Context, cabeceras map[header]bool) {
	owner := r.receiptOwner()
	if filas, err := r.cfg.Journal.List(owner, writesNamespace); err == nil {
		for _, fila := range filas {
			var work writeIntent
			if json.Unmarshal(fila.Value, &work) == nil && cabeceras[work.Header] {
				_ = r.cfg.Journal.Exclusive(ctx, owner, writesNamespace, fila.ID, func() error {
					if work.useFile() {
						_ = r.soltarSubida(ctx, "mail_document_"+fila.ID+"_"+work.Revision, work.Index)
					}
					return r.cfg.Journal.Delete(owner, writesNamespace, fila.ID)
				})
			}
			clear(work.Payload)
		}
	}
	if filas, err := r.cfg.Journal.List(owner, storage.MailWriteHistoryNamespace); err == nil {
		for _, fila := range filas {
			var recibo acceptedDocumentIntent
			if json.Unmarshal(fila.Value, &recibo) == nil && cabeceras[recibo.Work.Header] {
				_ = r.cfg.Journal.Delete(owner, storage.MailWriteHistoryNamespace, fila.ID)
			}
			clear(recibo.Work.Payload)
		}
	}
	if filas, err := r.cfg.Journal.List(owner, ingestNamespace); err == nil {
		for _, fila := range filas {
			var work ingestIntent
			if json.Unmarshal(fila.Value, &work) == nil && cabeceras[header{Kind: kind, Type: "message", ID: work.ID}] {
				_ = r.olvidarRecogida(ctx, fila.ID)
			}
			clear(work.Envelope)
		}
	}
}

// borrable es un documento que se elimina, con la cabecera que ya leen las apps publicadas.
func borrable(typ, id string) pqvault.EraseObject {
	raw, _ := json.Marshal(header{Kind: kind, Type: typ, ID: id})
	return pqvault.EraseObject{ObjectID: objectID(typ, id), Metadata: raw}
}

// deFuente es el archivo de una fila que se importó.
func deFuente(tipo, id string) pqvault.EraseObject {
	return borrable(sourceArchive(storage.StreamSourceRow{Kind: tipo, ID: id}))
}

// catalogoPorObjeto son las cabezas por objeto (indexarCabezas).
type catalogoPorObjeto map[string][]storage.ObjectVersion

// vivo: el objeto está y nadie lo ha eliminado.
func (c catalogoPorObjeto) vivo(object string) bool {
	versiones := c[object]
	return len(versiones) > 0 && !slices.ContainsFunc(versiones, func(v storage.ObjectVersion) bool { return v.Commit.State == "deleted" })
}

// mensajesPorEliminar son los objetos de los mensajes que aún están. De los demás no hay
// nada que hacer.
func mensajesPorEliminar(s storage.AtomicCatalogSnapshot, ids []string) ([]pqvault.EraseObject, error) {
	cabezas := catalogoPorObjeto(indexarCabezas(s))
	var out []pqvault.EraseObject
	for _, id := range ids {
		mensaje := borrable("message", id)
		if !cabezas.vivo(mensaje.ObjectID) {
			continue
		}
		if len(cabezas[mensaje.ObjectID]) != 1 {
			return nil, ErrConflict // dos ediciones sin resolver: no se decide por la persona
		}
		if h, err := decodeHeader(cabezas[mensaje.ObjectID][0]); err != nil || h.Type != "message" || h.ID != id {
			return nil, ErrRecord
		}
		// El mensaje va el primero: si no cupiera todo en una petición, no queda a la vista
		// sin su contenido.
		out = append(append(out, mensaje), suyos(cabezas, id)...)
	}
	return out, nil
}

// suyos es lo que solo usa un mensaje y sigue en la bóveda: el trabajo de su envío, ya
// terminado, su MIME y la fila de la que se importó. El MIME solo se abre por su mensaje
// (readMIMEVersion exige el mismo id): un reenvío o una respuesta llevan el suyo.
func suyos(cabezas catalogoPorObjeto, id string) []pqvault.EraseObject {
	var out []pqvault.EraseObject
	if op, ok := strings.CutPrefix(id, api.MailOutboundMessageID("")); ok {
		envio := borrable("outbound", op)
		if cabezas.vivo(envio.ObjectID) {
			return nil // sin terminar: el envío lee ese MIME. Se va cuando acabe (limpiarEliminados).
		}
		if versiones := cabezas[envio.ObjectID]; len(versiones) > 0 && soloMarcado(versiones) {
			envio.Republish = true
			out = append(out, envio)
		}
	}
	for _, objeto := range []pqvault.EraseObject{borrable("mime", id), deFuente("message", id)} {
		if cabezas.vivo(objeto.ObjectID) {
			out = append(out, objeto)
		}
	}
	return out
}

// soloMarcado: consta como eliminado pero su contenido puede seguir en el servidor. Lo
// marcó una versión anterior (o este núcleo sobre un servidor que no sabía borrar), que
// numera sus revisiones con `_index` al final, o quedó otra cabeza suelta a la vez. Las que
// publica el borrado real son un UUID en la app nativa y `erase_…` en la web.
func soloMarcado(versiones []storage.ObjectVersion) bool {
	return len(versiones) > 1 || strings.HasSuffix(versiones[0].RevisionID, "_index") && !strings.HasPrefix(versiones[0].RevisionID, "erase_")
}

// eliminarDocumento elimina del todo un documento que no es un mensaje, con otros que solo
// sean suyos. comprobar dice si se puede, y se vuelve a preguntar cada vez que se decide.
func (r *Repository) eliminarDocumento(parent context.Context, typ, id string, otros []pqvault.EraseObject, comprobar func(context.Context, storage.AtomicCatalogSnapshot) (bool, error)) error {
	return r.run(parent, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		if ok, err := comprobar(ctx, s); err != nil || !ok {
			return err
		}
		objeto := borrable(typ, id)
		err := r.borrarDelTodo(ctx, func(ctx context.Context, s storage.AtomicCatalogSnapshot) ([]pqvault.EraseObject, error) {
			cabezas := catalogoPorObjeto(indexarCabezas(s))
			if !cabezas.vivo(objeto.ObjectID) {
				return nil, nil
			}
			if ok, err := comprobar(ctx, s); err != nil || !ok {
				return nil, err
			}
			out := []pqvault.EraseObject{objeto}
			for _, otro := range otros {
				if cabezas.vivo(otro.ObjectID) {
					out = append(out, otro)
				}
			}
			return out, nil
		})
		if errors.Is(err, api.ErrPQVaultEraseUnavailable) {
			return r.writeDocument(ctx, s, typ, id, []byte(`null`), "deleted")
		}
		return err
	})
}

// borrarVersionesDePlantillas quita del servidor las versiones anteriores del documento de
// plantillas, que es uno solo con la lista entera: sin esto, la plantilla eliminada seguía
// en ellas. Es limpieza: la lista ya está escrita sin ella.
func (r *Repository) borrarVersionesDePlantillas(parent context.Context) {
	object := objectID("templates", "templates")
	_ = r.run(parent, true, func(ctx context.Context, _ storage.AtomicCatalogSnapshot) error {
		return r.borrarDelTodo(ctx, func(_ context.Context, s storage.AtomicCatalogSnapshot) ([]pqvault.EraseObject, error) {
			versiones := heads(s, object)
			if len(versiones) != 1 || versiones[0].Commit.Content == nil || len(versiones[0].Commit.Parents) == 0 {
				return nil, nil
			}
			return []pqvault.EraseObject{{ObjectID: object, Superseded: true}}, nil
		})
	})
}

// LA LIMPIEZA DE LO ELIMINADO ANTES.
//
// Lo que se eliminó con una versión anterior dejó su contenido en el servidor, y hay cosas
// de un mensaje que no se saben hasta mirarlas (su hilo, si se queda vacío; las filas de lo
// que envió el servidor). Se van después de cada borrado, en otra operación: si falla, lo
// que la persona pidió ya está hecho y se intenta en el siguiente.

const (
	// tandaLimpieza son los objetos de cada limpieza.
	tandaLimpieza = 200
	// tiempoLimpieza acota lo que un borrado espera por ella.
	tiempoLimpieza = 30 * time.Second
	// tandaFilas son las filas de envío que lee cada limpieza (enviosDe).
	tandaFilas = 256
)

func (r *Repository) limpiarEliminados(parent context.Context) {
	ctx, cancel := context.WithTimeout(parent, tiempoLimpieza)
	defer cancel()
	_ = r.run(ctx, true, func(ctx context.Context, _ storage.AtomicCatalogSnapshot) error {
		return r.borrarDelTodo(ctx, func(ctx context.Context, s storage.AtomicCatalogSnapshot) ([]pqvault.EraseObject, error) {
			restos := r.restosDeEliminados(ctx, s)
			if len(restos) > tandaLimpieza {
				// Al azar: uno que no se deje borrar no para siempre a los demás.
				rand.Shuffle(len(restos), func(i, j int) { restos[i], restos[j] = restos[j], restos[i] }) //nolint:gosec // G404: solo es el orden de la limpieza.
				restos = restos[:tandaLimpieza]
			}
			return restos, nil
		})
	})
}

// restosDeEliminados son los objetos ya eliminados cuyo contenido puede seguir en el
// servidor, y los que siguen vivos y solo eran de un mensaje eliminado.
func (r *Repository) restosDeEliminados(ctx context.Context, s storage.AtomicCatalogSnapshot) []pqvault.EraseObject {
	// Las cabezas tal como están (r.catalogo): las que quedaron sueltas junto a una
	// eliminación también tienen contenido, y con ellas el lector de la v4.0.44 no abre el
	// buzón. El commit nuevo las cita todas.
	cabezas := catalogoPorObjeto(indexarCabezas(r.catalogo))
	var out []pqvault.EraseObject
	mensajes := map[string]bool{}
	for _, version := range s.Heads {
		if version.Commit.State != "deleted" {
			continue
		}
		h, err := decodeHeader(version)
		if err != nil || !slices.Contains([]string{"message", "mime", "source", "label", "mailbox", "filter"}, h.Type) {
			continue // el trabajo de un envío se va con su mensaje, no antes
		}
		if h.Type == "message" {
			mensajes[h.ID] = true
		}
		if soloMarcado(cabezas[version.ObjectID]) {
			objeto := borrable(h.Type, h.ID)
			objeto.Republish = true
			out = append(out, objeto)
		}
		if h.Type == "label" || h.Type == "mailbox" {
			if fuente := deFuente(h.Type, h.ID); cabezas.vivo(fuente.ObjectID) {
				out = append(out, fuente)
			}
		}
	}
	if len(mensajes) == 0 {
		return out
	}
	// Un MIME que vuelve a estar vivo después de eliminarse es de un borrador que alguien
	// está guardando otra vez a propósito, y su mensaje aún no ha llegado: no se toca.
	devueltos := map[string]bool{}
	for _, version := range s.History {
		if version.Commit.State == "deleted" {
			devueltos[version.ObjectID] = true
		}
	}
	for id := range mensajes {
		for _, objeto := range suyos(cabezas, id) {
			if !devueltos[objeto.ObjectID] || objeto.Republish {
				out = append(out, objeto)
			}
		}
	}
	return append(out, r.fuentesDeEliminados(ctx, s, cabezas, mensajes)...)
}

// fuentesDeEliminados son las filas importadas que ya no son de nadie: los hilos sin
// ningún mensaje y los envíos terminados de los mensajes eliminados.
func (r *Repository) fuentesDeEliminados(ctx context.Context, s storage.AtomicCatalogSnapshot, cabezas catalogoPorObjeto, mensajes map[string]bool) []pqvault.EraseObject {
	receipt, ok, err := r.retainedReceiptV2(ctx, s)
	if err != nil || !ok {
		return nil
	}
	var out []pqvault.EraseObject
	// Un mensaje que no se puede leer puede ser de cualquier hilo: entonces no se va ninguno.
	apartados, err := r.ilegibles(ctx, s)
	if quedan, mal := r.messages(ctx, s); err == nil && mal == nil && apartados == 0 {
		hilos := map[string]bool{}
		for _, mensaje := range quedan {
			hilos[mensaje.ThreadID] = true
		}
		for _, item := range receipt.Sources {
			if item.Source.Kind != "thread" || hilos[item.Source.ID] {
				continue
			}
			if objeto := deFuente("thread", item.Source.ID); cabezas.vivo(objeto.ObjectID) {
				out = append(out, objeto)
			}
		}
	}
	for _, id := range r.enviosDe(ctx, s, receipt, cabezas, mensajes) {
		for _, objeto := range []pqvault.EraseObject{deFuente("outbound", id), deFuente("mime_outbound", id)} {
			if cabezas.vivo(objeto.ObjectID) {
				out = append(out, objeto)
			}
		}
	}
	return out
}

// filasDeEnvioNamespace es una caché del dispositivo: de qué mensaje era cada envío que
// hizo el servidor. Solo lo dice la fila por dentro, no cambia nunca y hay una por destino
// de cada correo enviado, así que se leen por tandas y una sola vez.
const (
	filasDeEnvioNamespace = "mail-private-outbound-rows-v1"
	filasDeEnvioID        = "filas"
)

type filasDeEnvio struct {
	Version int                    `json:"v"`
	Clave   string                 `json:"clave"`
	Filas   map[string]filaDeEnvio `json:"filas"`
}

type filaDeEnvio struct {
	Mensaje   string `json:"mensaje"`
	Terminado bool   `json:"terminado"`
}

// enviosDe son las filas de envío de los mensajes eliminados con las que el servidor había
// terminado. Las demás se quedan: son «Del servidor, sin enviar».
func (r *Repository) enviosDe(ctx context.Context, s storage.AtomicCatalogSnapshot, receipt ImportReceipt, cabezas catalogoPorObjeto, mensajes map[string]bool) []string {
	importado := func(item ImportedSource) bool { return item.Source.Kind == "message" && mensajes[item.Source.ID] }
	if !slices.ContainsFunc(receipt.Sources, importado) {
		return nil // los que se escribieron ya en la bóveda no tienen filas
	}
	clave := r.claveRetenidos(receipt)
	var caja filasDeEnvio
	if found, err := r.cfg.Journal.Read(r.receiptOwner(), filasDeEnvioNamespace, filasDeEnvioID, &caja); err != nil || !found || caja.Version != 1 || caja.Clave != clave || caja.Filas == nil {
		caja = filasDeEnvio{Version: 1, Clave: clave, Filas: map[string]filaDeEnvio{}}
	}
	var leer []archivoRetenido
	for _, item := range receipt.Sources {
		if _, leida := caja.Filas[item.Source.ID]; leida || len(leer) == tandaFilas || !metadatosRetenidosLegibles(item.Source) || !cabezas.vivo(deFuente("outbound", item.Source.ID).ObjectID) {
			continue
		}
		if version, err := r.archiveVersion(s, item.Source, item.Archive); err == nil {
			leer = append(leer, archivoRetenido{row: item.Source, version: version})
		}
	}
	nuevas := false
	for i, fila := range r.leerFilasDeEnvio(ctx, leer) {
		if fila != nil {
			caja.Filas[leer[i].row.ID], nuevas = *fila, true
		}
	}
	if nuevas {
		_ = r.cfg.Journal.Write(r.receiptOwner(), filasDeEnvioNamespace, filasDeEnvioID, caja)
	}
	var out []string
	for id, fila := range caja.Filas {
		if fila.Terminado && mensajes[fila.Mensaje] {
			out = append(out, id)
		}
	}
	return out
}

// leerFilasDeEnvio lee las filas de la bóveda. La que no se pueda leer se queda sin valor.
func (r *Repository) leerFilasDeEnvio(ctx context.Context, leer []archivoRetenido) []*filaDeEnvio {
	filas := make([]*filaDeEnvio, len(leer))
	paralelo.RepartirEnVuelo(len(leer), retenidosEnVuelo, func(i int) {
		raw, err := r.verifyArchiveVersion(ctx, leer[i].version, leer[i].row)
		defer clear(raw)
		var fila struct {
			ID      string `json:"id"`
			Mensaje string `json:"message_id"`
			State   string `json:"state"`
		}
		if err == nil && json.Unmarshal(raw, &fila) == nil && fila.ID == leer[i].row.ID {
			filas[i] = &filaDeEnvio{Mensaje: fila.Mensaje, Terminado: retainedFinal(fila.State)}
		}
	})
	return filas
}
