// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/platform/pkg/logsafe"
	"git.sytue.eu/sytue/one/platform/pkg/objectstore"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// Deduplicación de ficheros DENTRO de cada organización.
//
// Cada fichero se sube a su clave propia —como siempre— y, con el hash ya
// calculado, se MUEVE a la clave por contenido `shared/drive/<organización>/<sha256>`:
// si ya existía (otra persona de la misma organización subió el mismo fichero)
// no se copia nada y la subida propia se borra. Las filas de metadatos no saben
// nada de esto: apuntan a una storage_key, sea de quien sea.
//
// La organización va en la clave por decisión del dueño (2026-10-16): con la
// clave común a todas, si un fichero ya existía o no se notaba (no se copia y
// la subida acaba antes), y eso dejaba averiguar si OTRA organización tenía un
// fichero concreto. Lo guardado antes, en `shared/drive/<sha256>`, se queda
// donde está y puede seguir referenciado desde varias organizaciones.
//
// Lo que cambia es el BORRADO: un blob compartido no se puede quitar de S3 al
// purgar una fila, porque otra fila —y, en las claves de antes, otra
// organización— puede seguir usándolo, y bajo el aislamiento por tenant no hay
// forma de saberlo. Por eso las claves compartidas no se borran en el acto: se
// anotan como candidatas y el barrido de mantenimiento (que ve todas las
// organizaciones) las borra pasado un margen, si nadie las usa.
//
// La cuota que ve la organización sigue siendo la LÓGICA: un fichero de 10 MB
// ocupa 10 MB de su cuota aunque los bytes estén compartidos.

const prefijoDrive = objectstore.PrefijoCompartido + "drive/"

// gracia es lo que espera un candidato antes de que el barrido lo considere:
// más que lo que tarda cualquier subida en confirmar su metadato.
const gracia = 15 * time.Minute

func esCompartida(key string) bool { return strings.HasPrefix(key, objectstore.PrefijoCompartido) }

// compartirBlob lleva el objeto recién subido bajo `propia` a su clave por
// contenido y devuelve la clave que debe guardar la fila. Si algo falla por el
// camino se queda con la clave propia: sin deduplicar, pero sin perder nada.
//
// Los blobs del almacén de TERCEROS (store.EsExterno) NO se deduplican: viven
// en el bucket del cliente y moverlos a shared/drive/ los sacaría de allí y los
// borraría de su almacenamiento propio.
func (s *Service) compartirBlob(ctx context.Context, t tenancy.Tenant, propia, hash string) string {
	if hash == "" || t.Slug == "" || esCompartida(propia) || store.EsExterno(propia) {
		return propia
	}
	destino := prefijoDrive + t.Slug + "/" + hash
	// Si el barrido tenía la clave como candidata a borrar, retirarla ANTES de
	// mirar si existe: la llamada espera a que el barrido suelte la fila, así
	// que lo que se compruebe después es lo que hay de verdad.
	if s.team != nil {
		if err := s.team.OlvidarBlobCandidato(ctx, destino); err != nil {
			log.From(ctx).Warn("drive: retirar candidato", "key", destino, "error", err)
			return propia
		}
	}
	existe, err := s.blobs.Existe(ctx, t, destino)
	if err != nil {
		log.From(ctx).Warn("drive: comprobar blob compartido", "key", destino, "error", err)
		return propia
	}
	if !existe {
		if err := s.blobs.Copiar(ctx, t, propia, destino); err != nil {
			log.From(ctx).Warn("drive: compartir blob", "key", destino, "error", logsafe.Text(err))
			return propia
		}
	}
	if err := s.blobs.Delete(ctx, t, propia); err != nil {
		// El objeto propio sobra; si no se pudo borrar lo hará un barrido. No es
		// motivo para renunciar a la clave compartida.
		log.From(ctx).Warn("drive: borrar subida propia tras compartir", "key", logsafe.Text(propia), "error", logsafe.Text(err))
	}
	return destino
}

// hashDe calcula el SHA-256 de un objeto ya en S3: lo necesita la subida directa
// (prefirmada), cuyos bytes no pasaron por aquí. Si tope > 0, corta en tope+1
// con LimitReader y devuelve ErrUploadSizeMismatch si el flujo los supera
// (p. ej. ante un objeto con metadato de compresión o un backend cuyo flujo
// excede Stat).
func (s *Service) hashDe(ctx context.Context, t tenancy.Tenant, key string, tope int64) (string, error) {
	rc, err := s.blobs.Get(ctx, t, key)
	if err != nil {
		return "", err
	}
	defer func() { _ = rc.Close() }()
	h := sha256.New()
	var r io.Reader = rc
	if tope > 0 {
		r = io.LimitReader(rc, tope+1)
	}
	n, err := io.Copy(h, r)
	if err != nil {
		return "", err
	}
	if tope > 0 && n > tope {
		return "", ErrUploadSizeMismatch
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// anotadorDeCandidatos es lo que soltarBlob necesita del store (*store.Store lo
// cumple): anotar una clave compartida para el barrido.
type anotadorDeCandidatos interface {
	AnotarBlobCandidato(ctx context.Context, key string) error
}

// soltarBlob es lo que se hace con una clave que una fila dejó de referenciar:
// las propias se borran; las compartidas se anotan para el barrido.
func (s *Service) soltarBlob(ctx context.Context, t tenancy.Tenant, key string) {
	if !esCompartida(key) {
		if err := s.blobs.Delete(ctx, t, key); err != nil {
			log.From(ctx).Warn("drive: borrar blob", "key", logsafe.Text(key), "error", logsafe.Text(err))
		}
		return
	}
	if s.candidatos == nil {
		return
	}
	// La fila que usaba la clave ya se borró, en otra transacción: si esta
	// anotación no entra, nadie la vuelve a encolar y el objeto se queda para
	// siempre. Por eso no se corta con la petición que la soltó (quien purga la
	// papelera puede cerrar la pestaña), sino con un plazo propio.
	anotar, cancelar := context.WithTimeout(context.WithoutCancel(ctx), plazoDeAnotar)
	defer cancelar()
	if err := s.candidatos.AnotarBlobCandidato(anotar, key); err != nil {
		log.From(ctx).Warn("drive: anotar candidato", "key", logsafe.Text(key), "error", err)
	}
}

// plazoDeAnotar acota la anotación de una clave soltada. Espera, como mucho, a
// que el barrido termine con una clave (store.PurgarBlobsCandidatos); sobra.
const plazoDeAnotar = 30 * time.Second

// purgarBlobsCompartidos borra de S3 los candidatos que, pasado el margen, no
// usa ninguna organización. Lo llama el worker de papelera en cada ciclo. Desde la
// 0051 la cola trae también claves propias (las que deja la baja de una persona):
// ver borrarCandidato.
func (s *Service) purgarBlobsCompartidos(ctx context.Context) (store.ResultadoDelBarrido, error) {
	if s.team == nil {
		return store.ResultadoDelBarrido{}, nil
	}
	return s.team.PurgarBlobsCandidatos(ctx, time.Now().Add(-gracia), trashGCBatch, store.AlmacenDelBarrido{
		Borrar: s.borrarCandidato,
		Existe: s.existeCandidato,
	})
}

// existeCandidato dice si hay objeto con `clave` bajo tenants/<organizacion>/: el
// barrido lo pregunta para saber dónde está el objeto de una clave propia dudosa
// (migración 0052).
func (s *Service) existeCandidato(ctx context.Context, organizacion, clave string) (bool, error) {
	return s.blobs.Existe(ctx, tenancy.Tenant{Slug: organizacion}, clave)
}

// borrarCandidato borra el objeto de un candidato del barrido. Una compartida no
// tiene organización y su clave ya es absoluta; una propia está bajo
// tenants/<almacén>/, y esa organización decide también el almacén (las cuentas
// personales pueden tener otro). Con tenancy.Tenant{} se buscaría en
// «tenants//<clave>», no se encontraría nada y el candidato se daría por hecho
// con el objeto en su sitio.
//
// El almacén no es la organización de la fila que soltó la clave cuando esa fila
// llegó por una fusión: el objeto sigue bajo el nombre del origen (migración 0052,
// que el barrido resuelve en store.BlobCandidato.Almacen).
func (s *Service) borrarCandidato(ctx context.Context, c store.BlobCandidato) error {
	return s.blobs.Delete(ctx, tenancy.Tenant{Slug: c.Almacen}, c.Clave)
}
