// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
)

// ServerItem es una entrada de «Lo que sigue en el servidor» (ADR 0091, D7): lo
// personal de quien ya está en la bóveda que el servidor sigue sirviendo o que ha
// cambiado desde que lo capturó. Sin esta lista, al empezar la bóveda la persona
// perdía de vista lo que comparte —la web y la app pintan solo la bóveda—, y con
// ello la forma de dejar de compartirlo.
//
// Solo van las RAÍCES: lo que no tiene su carpeta en la lista, y además todo lo que
// tiene un share propio aunque su carpeta también esté, para que cada share vivo
// salga una vez con su botón de revocar.
type ServerItem struct {
	ID   uuid.UUID `json:"id"`
	Kind string    `json:"kind"` // "file" | "folder"
	Name string    `json:"name"`
	// Path es la ruta en el Drive del servidor, la que usan las rutas por ruta de la
	// BFF (/api/content, la lista). Vacía si su carpeta no se puede resolver: mejor
	// no ofrecer abrirlo que abrir otra cosa.
	Path string `json:"path"`
	// Shared: él o una carpeta por encima tiene un share vivo, así que el servidor
	// lo sigue sirviendo a otros. Salvo en la raíz, eso es también lo que abre la
	// valla (drive_private_compartido); la raíz compartida se lista para poder
	// retirar su share, pero no deja escribir (0047).
	Shared bool `json:"shared"`
	// Shares son los shares vivos de ESTE elemento (no los heredados), para poder
	// revocarlos. Nunca nil: el cliente recorre la lista.
	Shares []ServerShare `json:"shares"`
	// EnBoveda: se capturó en la época vigente, así que hay una copia en la bóveda
	// —de cuando empezó—. La de aquí es la que ven quienes colaboran.
	EnBoveda bool `json:"en_boveda"`
	// Cambiado: capturado, pero hoy distinto de la captura en nombre, carpeta o
	// contenido. Es lo que hace que algo que se dejó de compartir después de que
	// alguien lo tocara no desaparezca de la vista: vuelve a estar vallado, pero la
	// versión nueva solo está aquí.
	Cambiado bool `json:"cambiado"`
}

// ServerShare es un share vivo de una entrada de ServerItem: lo justo para pintarlo
// y revocarlo (DELETE /api/v1/shares/{id}). Ni token ni contraseña.
type ServerShare struct {
	ID         uuid.UUID         `json:"id"`
	Kind       domain.ShareKind  `json:"kind"`
	Permission domain.Permission `json:"permission"`
	Subject    string            `json:"subject,omitempty"`
}

// servidorPropioSQL calcula el conjunto por conjuntos, sin llamar a la guarda fila a
// fila: lo personal sin papelera ni raíz que está compartido (drive_private_compartidos,
// la misma definición que la valla, de 0047), que no se capturó en la época vigente,
// o que se capturó y ha cambiado. `cambiado` compara campos tipados del payload
// (convert_from(...)::jsonb), no bytes: el texto de un timestamptz depende del
// TimeZone de la sesión, y una columna nueva en files no puede marcarlo todo como
// cambiado. Corre con la RLS de la persona (sin app.maintenance): solo ve lo suyo.
//
// Cada payload se convierte a jsonb UNA vez, en un LATERAL con OFFSET 0: sin la
// valla, el planificador sube la subconsulta y vuelve a copiar la conversión en cada
// columna comparada (seis veces por fichero y tres por carpeta, y dos veces más
// porque `cambiado` se usa en el filtro y en la salida). Medido con
// TestServerItemsCoste (20.000 ficheros capturados, una carpeta compartida,
// PostgreSQL 16 local): 281-294 ms por petición escrita por columna, 88-105 ms así.
// Una CTE materializada con los payloads ya convertidos salía PEOR (494-527 ms): el
// planificador estimaba 101 filas, unía las carpetas con un bucle anidado sobre la
// CTE entera y la volcaba a disco.
//
// La raíz va aparte y solo si tiene un share vivo: no abre la valla (0047), pero
// deja leer todo el Drive del servidor a quien lo tiene, y en la bóveda esta lista
// es el único sitio desde el que la web puede retirarlo. No hace de carpeta de nadie
// en `conjunto`: si lo hiciera, lo de su primer nivel dejaría de salir como raíz.
// $1 organización, $2 persona, $3 época vigente.
const servidorPropioSQL = `
WITH compartidos AS MATERIALIZED (
    SELECT c.kind, c.id FROM drive_private_compartidos($1, $2) c
), mios AS (
    SELECT 'file'::text AS kind, f.id, f.name, f.folder_id AS padre,
           sn.id IS NOT NULL AS en_boveda,
           sn.id IS NOT NULL AND (
                f.name IS DISTINCT FROM j.p->>'name'
             OR f.folder_id IS DISTINCT FROM (j.p->>'folder_id')::uuid
             OR f.checksum IS DISTINCT FROM j.p->>'checksum'
             OR f.size_bytes IS DISTINCT FROM (j.p->>'size_bytes')::bigint
             OR f.version IS DISTINCT FROM (j.p->>'version')::integer
             OR f.deleted_at IS DISTINCT FROM (j.p->>'deleted_at')::timestamptz
           ) AS cambiado
      FROM files f
      LEFT JOIN drive_private_storage_snapshot sn
        ON sn.tenant = $1 AND sn.owner_sub = $2 AND sn.epoch = $3 AND sn.kind = 'file' AND sn.id = f.id::text
      CROSS JOIN LATERAL (SELECT convert_from(sn.payload, 'UTF8')::jsonb AS p OFFSET 0) j
     WHERE f.tenant = $1 AND f.owner_sub = $2 AND f.team_drive_id IS NULL AND f.channel_id IS NULL
       AND f.deleted_at IS NULL
    UNION ALL
    SELECT 'folder'::text, d.id, d.name, d.parent_id,
           sn.id IS NOT NULL,
           sn.id IS NOT NULL AND (
                d.name IS DISTINCT FROM j.p->>'name'
             OR d.parent_id IS DISTINCT FROM (j.p->>'parent_id')::uuid
             OR d.deleted_at IS DISTINCT FROM (j.p->>'deleted_at')::timestamptz
           )
      FROM folders d
      LEFT JOIN drive_private_storage_snapshot sn
        ON sn.tenant = $1 AND sn.owner_sub = $2 AND sn.epoch = $3 AND sn.kind = 'folder' AND sn.id = d.id::text
      CROSS JOIN LATERAL (SELECT convert_from(sn.payload, 'UTF8')::jsonb AS p OFFSET 0) j
     WHERE d.tenant = $1 AND d.owner_sub = $2 AND d.team_drive_id IS NULL AND d.channel_id IS NULL
       AND d.deleted_at IS NULL AND NOT d.is_root
), conjunto AS MATERIALIZED (
    SELECT m.kind, m.id, m.name, m.padre, m.en_boveda, m.cambiado, c.id IS NOT NULL AS shared,
           EXISTS (SELECT 1 FROM shares s
                    WHERE s.tenant = $1 AND s.revoked_at IS NULL AND (s.expires_at IS NULL OR s.expires_at > now())
                      AND ((m.kind = 'file' AND s.file_id = m.id) OR (m.kind = 'folder' AND s.folder_id = m.id))) AS directo
      FROM mios m
      LEFT JOIN compartidos c ON c.kind = m.kind AND c.id = m.id
     WHERE c.id IS NOT NULL OR NOT m.en_boveda OR m.cambiado
)
SELECT kind, id, name, padre, shared, en_boveda, cambiado FROM (
    SELECT 0 AS orden, 'folder'::text AS kind, d.id, d.name, NULL::uuid AS padre, true AS shared,
           EXISTS (SELECT 1 FROM drive_private_storage_snapshot sn
                    WHERE sn.tenant = $1 AND sn.owner_sub = $2 AND sn.epoch = $3
                      AND sn.kind = 'folder' AND sn.id = d.id::text) AS en_boveda,
           false AS cambiado
      FROM folders d
     WHERE d.tenant = $1 AND d.owner_sub = $2 AND d.team_drive_id IS NULL AND d.channel_id IS NULL
       AND d.is_root AND d.deleted_at IS NULL
       AND EXISTS (SELECT 1 FROM shares s
                    WHERE s.tenant = $1 AND s.folder_id = d.id AND s.revoked_at IS NULL
                      AND (s.expires_at IS NULL OR s.expires_at > now()))
    UNION ALL
    SELECT 1, c.kind, c.id, c.name, c.padre, c.shared, c.en_boveda, c.cambiado
      FROM conjunto c
     WHERE c.directo
        OR NOT EXISTS (SELECT 1 FROM conjunto p WHERE p.kind = 'folder' AND p.id = c.padre)
) l
 ORDER BY orden, kind DESC, name, id`

// ServerItems lista «Lo que sigue en el servidor» de quien llama. Solo tiene
// sentido con el Drive en frozen o private: en legacy, sin estado o mientras empieza
// (building) todo sigue en el servidor y la lista va vacía.
func (s *Store) ServerItems(ctx context.Context) ([]ServerItem, error) {
	owner, err := privateOwner(ctx)
	if err != nil {
		return nil, err
	}
	tenant := tenancy.MustFrom(ctx).Slug
	items := []ServerItem{}
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		state, err := privateStateTx(ctx, tx, tenant, owner)
		if err != nil {
			return err
		}
		if state.Mode != "frozen" && state.Mode != "private" {
			return nil
		}
		epoch, err := uuid.Parse(state.Epoch)
		if err != nil {
			return fmt.Errorf("store: época de la bóveda: %w", err)
		}
		padres := make(map[uuid.UUID]uuid.UUID)
		rows, err := tx.Query(ctx, servidorPropioSQL, tenant, owner, epoch)
		if err != nil {
			return fmt.Errorf("store: lo que sigue en el servidor: %w", err)
		}
		for rows.Next() {
			var it ServerItem
			var padre *uuid.UUID
			if err := rows.Scan(&it.Kind, &it.ID, &it.Name, &padre, &it.Shared, &it.EnBoveda, &it.Cambiado); err != nil {
				rows.Close()
				return err
			}
			it.Shares = []ServerShare{}
			if padre != nil {
				padres[it.ID] = *padre
			}
			items = append(items, it)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		if len(items) == 0 {
			return nil
		}
		return servidorPropioDetalle(ctx, tx, tenant, items, padres)
	})
	if err != nil {
		return nil, err
	}
	return items, nil
}

// servidorPropioDetalle completa rutas y shares de las raíces en dos consultas, no
// una por raíz: las rutas con el mismo resolvedor recursivo que «Recientes» y la
// búsqueda (folderPaths), y los shares vivos de todas a la vez.
func servidorPropioDetalle(ctx context.Context, tx pgx.Tx, tenant string, items []ServerItem, padres map[uuid.UUID]uuid.UUID) error {
	carpetas := make([]uuid.UUID, 0, len(items))
	var ficheros, dirs []uuid.UUID
	for _, it := range items {
		if it.Kind == "folder" {
			carpetas = append(carpetas, it.ID)
			dirs = append(dirs, it.ID)
			continue
		}
		ficheros = append(ficheros, it.ID)
		if padre, ok := padres[it.ID]; ok {
			carpetas = append(carpetas, padre)
		}
	}
	rutas, err := folderPaths(ctx, tx, tenant, carpetas)
	if err != nil {
		return err
	}
	indice := make(map[uuid.UUID]int, len(items))
	for i := range items {
		indice[items[i].ID] = i
		if items[i].Kind == "folder" {
			items[i].Path = rutas[items[i].ID]
		} else if ruta, ok := rutas[padres[items[i].ID]]; ok {
			items[i].Path = joinFilePath(ruta, items[i].Name)
		}
	}
	rows, err := tx.Query(ctx, `SELECT id, coalesce(file_id, folder_id), kind, permission, subject FROM shares
		WHERE tenant = $1 AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > now())
		  AND (file_id = ANY($2) OR folder_id = ANY($3))
		ORDER BY created_at, id`, tenant, ficheros, dirs)
	if err != nil {
		return fmt.Errorf("store: shares de lo que sigue en el servidor: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var sh ServerShare
		var recurso uuid.UUID
		var subject *string
		if err := rows.Scan(&sh.ID, &recurso, &sh.Kind, &sh.Permission, &subject); err != nil {
			return err
		}
		if subject != nil {
			sh.Subject = *subject
		}
		if i, ok := indice[recurso]; ok {
			items[i].Shares = append(items[i].Shares, sh)
		}
	}
	return rows.Err()
}
