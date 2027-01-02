// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/platform/pkg/logsafe"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// Topes de una petición de borrado definitivo en la bóveda (los mismos que conoce el
// cliente, apps/nucleo/api). El del cuerpo da para todos los identificadores a la vez y
// unos diez KiB por commit; un commit de eliminado ocupa bastante menos.
const (
	MaxPQVaultEraseCommits = 500
	MaxPQVaultEraseItems   = 20000
	MaxPQVaultEraseBytes   = 8 << 20
)

// Los trozos se borran del almacén en la misma petición, sin pasar de plazoDeTrozos:
// lo que no quepa lo termina el barrido. De trozosALaVez en trozosALaVez, y la cuota se
// libera una vez por lote para no pedir una conexión a la base por trozo.
const (
	trozosALaVez  = 8
	trozosPorLote = 100
	plazoDeTrozos = 20 * time.Second
)

// ErasePQVault borra de verdad en la bóveda (store.ErasePQVault) y, ya confirmado,
// quita los trozos del almacén. Un fallo ahí no es un fallo del borrado: los registros
// ya no están, los trozos quedan marcados —nadie los lee— y el barrido los termina.
func (s *Service) ErasePQVault(ctx context.Context, product string, req PQVaultErase) (PQVaultErased, error) {
	if s.pqVault == nil || store.OwnerFrom(ctx) == "" {
		return PQVaultErased{}, domain.ErrPermission
	}
	if !borradoValido(product, req) {
		return PQVaultErased{}, domain.ErrInvalidName
	}
	if err := s.sinRetencionEnMail(ctx, product); err != nil {
		return PQVaultErased{}, err
	}
	out, err := s.pqVault.ErasePQVault(ctx, product, req)
	if err != nil {
		return PQVaultErased{}, err
	}
	// Lo borrado, borrado está: que el cliente cuelgue no deja los objetos para luego.
	fuera, cancelar := context.WithTimeout(context.WithoutCancel(ctx), plazoDeTrozos)
	defer cancelar()
	s.deleteOrphanedBlobs(fuera, out.Externos)
	s.borrarTrozos(fuera, product, out.Trozos)
	return out, nil
}

func borradoValido(product string, req PQVaultErase) bool {
	if !storage.Product(product) || !pqVaultIDPattern.MatchString(req.VaultID) || req.Version < 0 ||
		len(req.Commits) > MaxPQVaultEraseCommits || len(req.Records) > MaxPQVaultEraseItems ||
		len(req.Blobs) > MaxPQVaultEraseItems || len(req.Source) > MaxPQVaultEraseItems ||
		(len(req.Source) > 0 && product != "drive") {
		return false
	}
	vistas := make(map[string]bool, len(req.Commits))
	for _, c := range req.Commits {
		if vistas[c.TransactionID] || !registroPQ(c.TransactionID, c.Payload) {
			return false
		}
		vistas[c.TransactionID] = true
	}
	return !slices.ContainsFunc(req.Records, func(id string) bool { return !pqEventIDPattern.MatchString(id) }) &&
		!slices.ContainsFunc(req.Blobs, func(id string) bool { return !storage.BlobID(id) }) &&
		!slices.ContainsFunc(req.Source, func(e store.PQVaultEraseSource) bool {
			id, err := uuid.Parse(e.ID)
			return err != nil || id.String() != e.ID || (e.Kind != "file" && e.Kind != "version" && e.Kind != "folder")
		})
}

// borrarTrozos quita del almacén los trozos ya marcados y libera su cuota. Al primer
// lote del que no se borra nada lo deja: el almacén no contesta o se acabó el plazo.
func (s *Service) borrarTrozos(ctx context.Context, product string, trozos []domain.CipherBlob) {
	t, err := tenancy.From(ctx)
	if err != nil || s.cipher == nil {
		return
	}
	for lote := range slices.Chunk(trozos, trozosPorLote) {
		fallos := make([]error, len(lote))
		var g errgroup.Group
		g.SetLimit(trozosALaVez)
		for i, b := range lote {
			g.Go(func() error {
				fallos[i] = s.borrarObjeto(ctx, t, b.StorageKey)
				return nil
			})
		}
		_ = g.Wait()
		borrados := make([]domain.CipherBlob, 0, len(lote))
		for i, b := range lote {
			if fallos[i] == nil {
				borrados = append(borrados, b)
			} else {
				err = fallos[i]
			}
		}
		if len(borrados) > 0 {
			if _, e := s.cipher.CompleteCipherBlobsDelete(ctx, product, borrados); e != nil {
				log.From(ctx).Warn("drive: liberar la cuota de los trozos borrados", "error", e)
				return
			}
		}
		if len(borrados) < len(lote) {
			log.From(ctx).Warn("drive: trozos borrados en la bóveda que quedan para el barrido", "n", len(lote)-len(borrados), "error", logsafe.Text(err))
		}
		if len(borrados) == 0 {
			return
		}
	}
}

// graciaSinCitarPorDefecto es el plazo de cortesía que se da a una subida cifrada
// antes de barrer trozos que nunca llegaron a citarse en la bóveda (migración 0057).
const graciaSinCitarPorDefecto = 24 * time.Hour

func (s *Service) graciaSinCitar() time.Duration {
	if s.cfg.VaultChunkGrace > 0 {
		return s.cfg.VaultChunkGrace
	}
	return graciaSinCitarPorDefecto
}

// barrerCifradosSinCitar barre los trozos cifrados marcados como pendientes de cita
// que vencieron su plazo de gracia sin llegar a citarse en ningún registro de la
// bóveda (store.BarrerCifradosSinCitar). Respeta copias activas, retenciones legales
// (incluida la de Mail) y fusiones en curso.
func (s *Service) barrerCifradosSinCitar(ctx context.Context) {
	if s.cipher == nil {
		return
	}
	correo := map[[2]string]error{}
	retencionMail := func(ctx context.Context, c store.CifradoBorrado) error {
		if c.Blob.Product != productoCorreo {
			return nil
		}
		persona := [2]string{c.Organizacion, c.Blob.OwnerSub}
		libre, preguntado := correo[persona]
		if !preguntado {
			libre = s.retencionEnMail(ctx, c.Organizacion, c.Blob.OwnerSub)
			correo[persona] = libre
		}
		return libre
	}
	r, err := s.cipher.BarrerCifradosSinCitar(ctx, time.Now().Add(-s.graciaSinCitar()), trashGCBatch, retencionMail, func(ctx context.Context, organizacion string, c store.CifradoBorrado) error {
		if err := retencionMail(ctx, c); err != nil {
			return err
		}
		return s.borrarObjeto(ctx, tenancy.Tenant{Slug: organizacion}, c.Blob.StorageKey)
	})
	if err != nil {
		log.From(ctx).Warn("drive: barrido de los trozos sin citar", "error", err)
	}
	if r != (store.ResultadoDeCifrados{}) {
		log.From(ctx).Info("drive: trozos sin citar barridos del almacén", "borrados", r.Borrados, "esperando", r.Esperando, "fallidos", r.Fallidos)
	}
}

// barrerCifradosBorrados termina la baja de los trozos marcados hace más que el margen
// (store.BarrerCifradosBorrados). Hasta ahora lo que fallaba al borrar un trozo se
// quedaba marcado, sin nadie que lo reintentara y contando en la cuota.
func (s *Service) barrerCifradosBorrados(ctx context.Context) {
	if s.cipher == nil {
		return
	}
	// La retención puesta en Mail pudo llegar después de marcarlos. Se pregunta una vez por
	// persona y ronda, también si no contesta.
	correo := map[[2]string]error{}
	r, err := s.cipher.BarrerCifradosBorrados(ctx, time.Now().Add(-gracia), trashGCBatch, func(ctx context.Context, organizacion string, c store.CifradoBorrado) error {
		persona := [2]string{c.Organizacion, c.Blob.OwnerSub}
		libre, preguntado := correo[persona]
		if c.Blob.Product == productoCorreo && !preguntado {
			libre = s.retencionEnMail(ctx, c.Organizacion, c.Blob.OwnerSub)
			correo[persona] = libre
		}
		if c.Blob.Product == productoCorreo && libre != nil {
			return libre
		}
		return s.borrarObjeto(ctx, tenancy.Tenant{Slug: organizacion}, c.Blob.StorageKey)
	})
	if err != nil {
		log.From(ctx).Warn("drive: barrido de los trozos borrados", "error", err)
	}
	if r != (store.ResultadoDeCifrados{}) {
		log.From(ctx).Info("drive: trozos borrados que quedaban en el almacén", "borrados", r.Borrados, "esperando", r.Esperando, "fallidos", r.Fallidos)
	}
}
