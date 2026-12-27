// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"errors"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/platform/pkg/objectstore"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// trashGCBatch acota cuántos elementos de NIVEL SUPERIOR de la papelera purga cada
// transacción del worker (una carpeta arrastra su subárbol por cascada, así que el
// nº de blobs/filas afectadas puede ser mayor). Cota por ciclo: no purga millones
// de golpe; el resto se drena en transacciones sucesivas del mismo barrido.
// ponytail: lote fijo; subirlo o repartir entre más réplicas si el volumen de
// papelera caducada lo exige (el claim con SKIP LOCKED ya reparte entre réplicas).
const trashGCBatch = 200

// PurgeExpiredTrash borra DEFINITIVAMENTE los elementos de la papelera cuya
// retención (cfg.TrashRetention) venció, CROSS-TENANT y cross-réplica seguro (claim
// con SKIP LOCKED + borrado terminal en la misma tx; ver store.ClaimAndPurgeExpiredTrash).
// Reusa la purga del store (cuota + guarda de blob compartido) y borra de S3 SOLO
// los blobs que quedaron HUÉRFANOS, cada uno bajo su tenant. Drena en lotes hasta
// vaciar lo caducado (o hasta que el contexto se cancele). Devuelve cuántos
// elementos de nivel superior purgó. Un TrashRetention <= 0 la desactiva (defensa:
// nunca purga la papelera entera por una config a cero).
func (s *Service) PurgeExpiredTrash(ctx context.Context) (int, error) {
	// Va en la misma ronda que la papelera aunque no sea papelera: es el único
	// barrido periódico de Drive, y lo de las subidas no espera a una retención.
	s.barrerSubidasCaducadas(ctx)
	// Trozos cifrados de subidas que nunca llegaron a citarse, pasado su margen.
	s.barrerCifradosSinCitar(ctx)
	// Lo mismo con los trozos cifrados que la persona borró y no llegaron a irse.
	s.barrerCifradosBorrados(ctx)
	if s.cfg.TrashRetention <= 0 {
		return 0, nil
	}
	total := 0
	for {
		select {
		case <-ctx.Done():
			return total, nil // apagado ordenado: lo restante se drena al reanudar
		default:
		}
		cutoff := time.Now().Add(-s.cfg.TrashRetention)
		claimed, blobs, err := s.store.ClaimAndPurgeExpiredTrash(ctx, cutoff, trashGCBatch)
		if err != nil {
			return total, err
		}
		s.deleteOrphanedBlobs(ctx, blobs)
		total += claimed
		if claimed < trashGCBatch {
			break // papelera caducada drenada
		}
	}
	// Las capturas de la bóveda soltadas hace más que la retención de la papelera
	// dejan de retener sus objetos (D7, fase 2): sus claves van a la cola del
	// barrido de abajo, que las borrará pasado su margen si nadie las usa ni las
	// retiene.
	s.retirarCapturasSoltadas(ctx)
	// Los blobs compartidos que las purgas dejaron como candidatos: pasado el
	// margen y sin ninguna organización que los use, fuera.
	if r, err := s.purgarBlobsCompartidos(ctx); err != nil {
		log.From(ctx).Warn("drive: barrido de blobs compartidos", "error", err)
	} else {
		if r.Borrados > 0 {
			log.From(ctx).Info("drive: blobs compartidos borrados", "n", r.Borrados)
		}
		// Claves en uso que no salieron de la cola porque alguien soltaba claves
		// en ese momento: lo normal es que sean pocas y pasen a la ronda siguiente.
		// Si no bajan, alguien tiene el cerrojo de la cola sin soltarlo.
		if r.EnEspera > 0 {
			log.From(ctx).Info("drive: claves en uso que esperan a quien está soltando otras", "n", r.EnEspera)
		}
	}
	// Lo que el barrido aparta porque no se sabe bajo qué organización está su
	// objeto (migración 0052): no se borra, y se cuenta en cada ronda para que no
	// se olvide (docs/operations.md dice cómo decidirlo).
	if s.team != nil {
		if n, err := s.team.CandidatosSinAlmacen(ctx); err != nil {
			log.From(ctx).Warn("drive: contar claves sin almacén seguro", "error", err)
		} else if n > 0 {
			log.From(ctx).Warn("drive: claves propias sin almacén seguro (no se borran)", "n", n)
		}
	}
	return total, nil
}

// retirarCapturasSoltadas retira las capturas de la bóveda que su persona soltó
// hace más que la retención de la papelera (store.RetirarCapturasSoltadas,
// migración 0053). Lo soltado se trata como lo tirado: se va cuando se vaciaría la
// papelera, y con la misma defensa (PurgeExpiredTrash no llega aquí con una
// retención a cero). Las de alguien en retención legal, o de una organización a
// mitad de una fusión, esperan y se cuentan en cada ronda.
func (s *Service) retirarCapturasSoltadas(ctx context.Context) {
	if s.team == nil {
		return
	}
	r, err := s.team.RetirarCapturasSoltadas(ctx, time.Now().Add(-s.cfg.TrashRetention), trashGCBatch)
	if err != nil {
		log.From(ctx).Warn("drive: retirar las capturas soltadas", "error", err)
	}
	if r.Retiradas > 0 || r.Limpias > 0 || r.SinCompartido > 0 {
		log.From(ctx).Info("drive: capturas soltadas retiradas", "n", r.Retiradas, "claves", r.Claves, "sin_captura", r.Limpias, "apuntes_sin_compartido", r.SinCompartido)
	}
	if r.Esperando > 0 {
		log.From(ctx).Info("drive: capturas soltadas que esperan a una retención legal o a una fusión", "n", r.Esperando)
	}
}

// deleteOrphanedBlobs borra de S3 (best-effort) los blobs que quedaron huérfanos,
// cada uno bajo SU tenant. Conserva los que una copia/versión viva aún referencia
// (Orphaned=false): borrarlos perdería datos de la copia superviviente. Dedup por
// (tenant, clave): un blob referenciado por varias filas del subárbol se borra una
// sola vez. Un fallo de borrado no aborta el barrido: el metadato ya no existe y el
// objeto queda como huérfano recuperable por un GC de blobs posterior.
func (s *Service) deleteOrphanedBlobs(ctx context.Context, blobs []store.PurgedBlob) {
	seen := make(map[string]struct{}, len(blobs))
	for _, b := range blobs {
		if !b.Orphaned {
			continue
		}
		k := b.Tenant + "\x00" + b.StorageKey
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}
		s.soltarBlob(ctx, tenancy.Tenant{Slug: b.Tenant}, b.StorageKey)
	}
}

// barrerSubidasCaducadas borra el objeto de cada URL de subida directa que ya no
// vale (FILE-08): si se finalizó, el fichero vive en otra clave y lo que haya en
// esta es lo que se escribió después; si no, es una subida abandonada que no
// gastaba cuota. Nada que un fichero use se borra.
func (s *Service) barrerSubidasCaducadas(ctx context.Context) {
	for {
		caducadas, err := s.store.ReclamarSubidasCaducadas(ctx, time.Now(), trashGCBatch)
		if err != nil {
			log.From(ctx).Warn("drive: barrido de subidas directas caducadas", "error", err)
			return
		}
		for _, c := range caducadas {
			t := tenancy.Tenant{Slug: c.Tenant}
			for _, clave := range []string{c.StorageKey, c.StorageKey + sufijoFirme} {
				if s.team != nil {
					if ref, err := s.team.BlobReferenciado(ctx, c.Tenant, clave); err != nil || ref {
						continue
					}
				} else if _, err := s.store.GetFileByStorageKey(tenancy.Into(ctx, t), clave); err == nil {
					continue
				}
				if err := s.blobs.Delete(ctx, t, clave); err != nil && !errors.Is(err, objectstore.ErrNotFound) {
					log.From(ctx).Warn("drive: borrar una subida directa caducada", "key", clave, "error", err)
				}
			}
		}
		if len(caducadas) < trashGCBatch {
			return
		}
	}
}
