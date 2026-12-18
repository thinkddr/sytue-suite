// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
)

// --- Purga del contenido de una organización (mig 0129, ADR 0054) ------------
//
// La cola la llena la purga de una cuenta personal (PurgarCuentaPropia) y la
// vacía el barrido de Sytue ID (http.BarrerPurgasDeTenant), servicio a servicio.
// Aquí solo vive el estado: qué falta y cuándo se reintenta.

// Motivos de una purga de organización.
const (
	PurgaCuentaBorrada = "account_deleted"
	PurgaSupresionRGPD = "dsr_erasure"
)

// ProgresoServicio es cómo va la purga en UN servicio. Se guarda en `progress`.
type ProgresoServicio struct {
	// BaseVacia: la base ya no guarda filas del tenant.
	BaseVacia bool `json:"db_done,omitempty"`
	// Hecho: base vacía y objetos borrados (o el servicio no tiene).
	Hecho bool `json:"done,omitempty"`
	// SinBase: la base no existe en este despliegue (servicio apagado).
	SinBase bool `json:"no_database,omitempty"`
	Filas   int  `json:"rows,omitempty"`
	// Retenido: lo que impide terminar (retención legal, un guardián de
	// integridad), en prosa.
	Retenido string `json:"retained,omitempty"`
	// Error del último intento.
	Error string `json:"error,omitempty"`
	// EsperaObjetos: la base está vacía y el servicio aún no ha borrado sus objetos.
	EsperaObjetos bool `json:"waiting_objects,omitempty"`
	// FuentesSoltadas: fuentes de quien se va soltadas al purgar (D6), sumadas
	// de los intentos que confirmaron.
	FuentesSoltadas int `json:"released_sources,omitempty"`
	// FuentesSinSoltar: las que el último intento confirmado no pudo soltar y por qué (una
	// base sin la función, la valla de admisión). No retienen la purga por sí
	// solas; lo que la retiene sale en Retenido.
	FuentesSinSoltar string `json:"unreleased_sources,omitempty"`
	// CapturasMuertas: filas de capturas de épocas ya soltadas (y preflights de
	// Photos abandonados) borradas al purgar, sumadas de los intentos que
	// confirmaron (D2, tanda 2).
	CapturasMuertas int `json:"dead_captures_purged,omitempty"`
	// CapturasSinBorrar: dónde el último intento confirmado no pudo borrarlas y por
	// qué. Como FuentesSinSoltar, no retienen la purga por sí solas.
	CapturasSinBorrar string `json:"dead_captures_left,omitempty"`
	// CorreoPrivado: filas de lo privado de Mail (fila de estado, captura, envíos
	// privados y entrada privada) borradas al purgar, sumadas de los intentos que
	// confirmaron (H1). Sin esto la purga de Mail se quedaba retenida con PTP01.
	CorreoPrivado int `json:"private_mail_purged,omitempty"`
	// EnviosCancelados: filas de la cola de salida de cuentas congeladas que se
	// cancelaron antes de borrar su fila de estado, para que no salieran (D27).
	EnviosCancelados int `json:"frozen_sends_cancelled,omitempty"`
	// EnviosPrivadosSinTerminar: envíos privados con destinatarios aún por mandar
	// que se borraron con lo demás.
	EnviosPrivadosSinTerminar int `json:"unfinished_private_sends_purged,omitempty"`
	// CorreoPrivadoSinBorrar: por qué el último intento no pudo borrar lo privado de
	// Mail. A diferencia de CapturasSinBorrar, sí impide dar la base por vacía: la
	// entrada privada solo la ve su dueña, así que la purga del tenant la dejaría
	// atrás sin enterarse.
	CorreoPrivadoSinBorrar string `json:"private_mail_left,omitempty"`
	// Absorbidos: los nombres que la organización absorbió por fusiones terminadas
	// y cuyo prefijo `tenants/<nombre>/` se mandó barrer con el suyo (pg.PurgarTenant,
	// D2 tanda 10). En una base con admisión de ámbito, las fusiones anteriores al
	// 2026-11-26 no salen: no dejaron rastro en ella. En una sin admisión (Cloud,
	// Pages) salen de Sytue ID (NombresAbsorbidos, tanda 11).
	Absorbidos  []string   `json:"absorbed,omitempty"`
	Actualizado *time.Time `json:"updated_at,omitempty"`
}

// PurgaDeTenant es una fila de la cola.
type PurgaDeTenant struct {
	OrgID       string
	Slug        string
	Motivo      string
	Solicitada  time.Time
	Completada  *time.Time
	Intentos    int
	UltimoError string
	Progreso    map[string]ProgresoServicio
	// Absorbidos no se guarda en la cola: lo llena el barrido en cada intento
	// (NombresAbsorbidos), para las bases sin admisión de ámbito.
	Absorbidos []string
}

// EncolarPurgaDeTenant deja la organización en la cola. Idempotente: una que ya
// estaba no cambia (ni su motivo ni su progreso).
func (s *Store) EncolarPurgaDeTenant(ctx context.Context, q pg.Querier, orgID, motivo string) error {
	if q == nil {
		q = s.DB()
	}
	_, err := q.Exec(ctx, `
		INSERT INTO tenant_purges (org_id, slug, reason)
		SELECT id, slug, $2 FROM organizations WHERE id = $1
		ON CONFLICT (org_id) DO NOTHING`, orgID, motivo)
	return errf("EncolarPurgaDeTenant", err)
}

// ReclamarPurgasDeTenant toma hasta `limite` purgas pendientes cuyo turno ha
// llegado y adelanta su próximo intento `arriendo`: otra réplica no las verá
// hasta entonces. Si esta se cae a mitad, la fila vuelve sola.
//
// En orden aleatorio, como las bajas propias: una purga que falla siempre no
// debe tapar a las demás.
func (s *Store) ReclamarPurgasDeTenant(ctx context.Context, limite int, arriendo time.Duration) ([]PurgaDeTenant, error) {
	rows, err := s.DB().Query(ctx, `
		UPDATE tenant_purges SET attempts = attempts + 1, next_attempt_at = now() + $2::interval
		WHERE org_id IN (
		    SELECT org_id FROM tenant_purges
		    WHERE completed_at IS NULL AND next_attempt_at <= now()
		    ORDER BY random() LIMIT $1 FOR UPDATE SKIP LOCKED)
		RETURNING org_id::text, slug, reason, requested_at, completed_at, attempts, last_error, progress`,
		limite, intervaloPG(arriendo))
	if err != nil {
		return nil, errf("ReclamarPurgasDeTenant", err)
	}
	defer rows.Close()
	var out []PurgaDeTenant
	for rows.Next() {
		p, err := escanearPurga(rows)
		if err != nil {
			return nil, errf("ReclamarPurgasDeTenant.scan", err)
		}
		out = append(out, p)
	}
	return out, errf("ReclamarPurgasDeTenant.rows", rows.Err())
}

// PurgaTerminada es una purga de organización ya cerrada, para el relleno de la
// entrada privada.
type PurgaTerminada struct {
	OrgID string
	Slug  string
	// SlugVigente: la organización purgada sigue teniendo el slug que se purgó, y
	// por tanto nadie más lo tiene (organizations.slug es único). Si se renombró
	// después (rename-org), ese slug podría ser hoy de otra organización.
	SlugVigente bool
}

// PurgasDeTenantTerminadas lista, de `lote` en `lote` y con el org_id de la última
// como cursor, las purgas de organización ya cerradas.
func (s *Store) PurgasDeTenantTerminadas(ctx context.Context, despues string, lote int) ([]PurgaTerminada, error) {
	if despues == "" {
		despues = "00000000-0000-0000-0000-000000000000"
	}
	rows, err := s.DB().Query(ctx, `
		SELECT tp.org_id::text, tp.slug, coalesce(o.slug = tp.slug, false)
		FROM tenant_purges tp LEFT JOIN organizations o ON o.id = tp.org_id
		WHERE tp.completed_at IS NOT NULL AND tp.org_id > $1::uuid
		ORDER BY tp.org_id LIMIT $2`, despues, lote)
	if err != nil {
		return nil, errf("PurgasDeTenantTerminadas", err)
	}
	defer rows.Close()
	var out []PurgaTerminada
	for rows.Next() {
		var p PurgaTerminada
		if err := rows.Scan(&p.OrgID, &p.Slug, &p.SlugVigente); err != nil {
			return nil, errf("PurgasDeTenantTerminadas.scan", err)
		}
		out = append(out, p)
	}
	return out, errf("PurgasDeTenantTerminadas.rows", rows.Err())
}

// GuardarPurgaDeTenant escribe el progreso de un intento. Con `completa`, la
// cierra; si no, la deja para dentro de `espera`.
func (s *Store) GuardarPurgaDeTenant(ctx context.Context, orgID string, progreso map[string]ProgresoServicio, completa bool, espera time.Duration, ultimoError string) error {
	raw, err := json.Marshal(progreso)
	if err != nil {
		return errf("GuardarPurgaDeTenant", err)
	}
	_, err = s.DB().Exec(ctx, `
		UPDATE tenant_purges SET progress = $2, last_error = $3,
		       completed_at = CASE WHEN $4 THEN now() ELSE NULL END,
		       next_attempt_at = now() + $5::interval
		WHERE org_id = $1 AND completed_at IS NULL`,
		orgID, raw, ultimoError, completa, intervaloPG(espera))
	return errf("GuardarPurgaDeTenant", err)
}

// PurgaDeTenantDe devuelve la purga de una organización, o nil si no hay.
func (s *Store) PurgaDeTenantDe(ctx context.Context, orgID string) (*PurgaDeTenant, error) {
	rows, err := s.DB().Query(ctx, `SELECT org_id::text, slug, reason, requested_at, completed_at, attempts, last_error, progress
		FROM tenant_purges WHERE org_id = $1`, orgID)
	if err != nil {
		return nil, errf("PurgaDeTenantDe", err)
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, errf("PurgaDeTenantDe.rows", rows.Err())
	}
	p, err := escanearPurga(rows)
	if err != nil {
		return nil, errf("PurgaDeTenantDe.scan", err)
	}
	return &p, nil
}

type escaneable interface{ Scan(dest ...any) error }

func escanearPurga(r escaneable) (PurgaDeTenant, error) {
	var p PurgaDeTenant
	var raw []byte
	if err := r.Scan(&p.OrgID, &p.Slug, &p.Motivo, &p.Solicitada, &p.Completada, &p.Intentos, &p.UltimoError, &raw); err != nil {
		return p, err
	}
	p.Progreso = map[string]ProgresoServicio{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &p.Progreso); err != nil {
			return p, err
		}
	}
	return p, nil
}

// intervaloPG escribe una duración como intervalo de PostgreSQL, en segundos.
func intervaloPG(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	return fmt.Sprintf("%d seconds", int64(d/time.Second))
}
