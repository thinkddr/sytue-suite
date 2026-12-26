// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package controller

import (
	"context"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/services/cloud/internal/store"
)

// Medición del almacenamiento. Va en su propio bucle y no en reconcile: recorrer un bucket
// grande lleva minutos, y un despliegue no puede esperar a eso.
const (
	// storageMeterTick es cada cuánto se mira si toca medir algo, y por tanto lo que tarda
	// en reintentarse un bucket que no contestó.
	storageMeterTick = time.Hour
	// storageMeterInterval es la ventana de cada medición: cuatro al día por bucket. Con
	// el tick, la última del mes entra siempre dentro de la gracia de la factura (24 h).
	storageMeterInterval = 6 * time.Hour
	// storageMeterMaxWindow es lo más atrás que se cobra. Tras una parada nuestra más
	// larga, lo que hubiera guardado entonces no se sabe, y no se cobra.
	storageMeterMaxWindow = 24 * time.Hour
	// storageMeterTimeout acota un bucket: mil objetos por petición, así que son millones.
	storageMeterTimeout = 30 * time.Minute

	// bytesPerGB es el mismo GB de la memoria de las instancias: 1024³.
	bytesPerGB = 1 << 30
)

// BucketMeter dice cuánto ocupa un bucket, con todo lo que hay dentro de sus carpetas.
type BucketMeter interface {
	BucketSize(ctx context.Context, name string) (int64, error)
}

// RunStorageMeter mide los buckets de los clientes hasta que se cancele el contexto. Es lo
// ÚNICO que registra storage_gb: mirar la página de almacenamiento no cobra nada.
func (c *Controller) RunStorageMeter(ctx context.Context, m BucketMeter) error {
	l := log.From(ctx).With("component", "storage-meter")
	for {
		if err := guard(func() error { return c.meterStorage(ctx, m, time.Now().UTC()) }); err != nil && ctx.Err() == nil {
			l.Warn("medir el almacenamiento", "error", err)
		}
		if !sleepCtx(ctx, storageMeterTick) {
			return nil
		}
	}
}

// meterStorage mide los buckets que lleven más de storageMeterInterval sin medir. Uno que
// falla no para a los demás ni se anota como vacío: su ventana sigue abierta y se
// reintenta en el siguiente tick.
func (c *Controller) meterStorage(ctx context.Context, m BucketMeter, now time.Time) error {
	buckets, err := c.store.ListBucketsToMeter(ctx, now.Add(-storageMeterInterval))
	if err != nil {
		return err
	}
	for _, b := range buckets {
		if ctx.Err() != nil {
			return nil //nolint:nilerr // apagado ordenado, no un fallo.
		}
		l := log.From(ctx).With("service_id", b.ServiceID)
		bctx, cancel := context.WithTimeout(ctx, storageMeterTimeout)
		bytes, err := m.BucketSize(bctx, b.Bucket)
		cancel()
		if err != nil {
			l.Warn("bucket sin medir; se reintentará", "error", err)
			continue
		}
		desde := b.MeteredAt
		if suelo := now.Add(-storageMeterMaxWindow); desde.Before(suelo) {
			desde = suelo
		}
		if _, err := c.store.RecordStorageUsage(ctx, b, now, storageWindows(bytes, desde, now)); err != nil {
			l.Warn("anotar el almacenamiento; se reintentará", "error", err)
		}
	}
	return nil
}

// storageWindows reparte `bytes` guardados durante [from, to) en GB·mes: GB por la parte
// que ese tramo es de su mes. Corta en el cambio de mes (UTC, como la factura), así que
// 10 GB un mes entero suman 10 GB·mes en ese mes, tenga 28 días o 31.
func storageWindows(bytes int64, from, to time.Time) []store.StorageWindow {
	var out []store.StorageWindow
	if bytes <= 0 {
		return out
	}
	gb := float64(bytes) / bytesPerGB
	for from = from.UTC(); from.Before(to); {
		mes := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, time.UTC)
		siguiente := mes.AddDate(0, 1, 0)
		hasta := siguiente
		if to.Before(hasta) {
			hasta = to
		}
		out = append(out, store.StorageWindow{
			From: from, To: hasta,
			GBMonth: gb * hasta.Sub(from).Hours() / siguiente.Sub(mes).Hours(),
		})
		from = hasta
	}
	return out
}
