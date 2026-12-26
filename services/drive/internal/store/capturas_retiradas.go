// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// La retirada de las capturas soltadas (D7, fase 2; migración 0053).
//
// Una captura de la bóveda (drive_private_storage_source_blobs) retiene el objeto
// de cada fichero que capturó aunque el fichero se borre: la importación lo lee de
// ahí. Cuando la persona suelta la fuente, esa época muere —nadie la vuelve a leer
// ni a usar—, pero sus filas son inmutables y seguían reteniendo los objetos para
// siempre. La retirada apunta que una captura soltada ya no retiene nada
// (drive_capturas_retiradas) y encola sus claves en el barrido de huérfanos, que
// decide con su regla de siempre: lo que alguien usa no se borra, y lo de quien
// está en retención espera.

// capturasQueRetienen son las filas de la fuente retenida que aún retienen su
// objeto: las de las capturas que no se han retirado, salvo lo que la persona eliminó
// del todo en la bóveda (drive_fuente_borrada, 0056), con su organización, su
// persona y su clave. Una sola definición para todo lo que decide si un objeto
// sigue en uso (usoDeClaves, mirarCandidato) y para lo que encola lo que solo
// retiene una captura (encolarRetenidasPorCaptura): si cada uno escribiera la suya,
// bastaría que una cambiara para que una purga borrara lo que otra cree retenido.
// drive_capturas_retiradas solo se ve en mantenimiento: fuera de él, toda captura
// retiene (en la duda no se borra).
const capturasQueRetienen = `(SELECT b.tenant, b.owner_sub, b.storage_key FROM drive_private_storage_source_blobs b
	WHERE NOT EXISTS (SELECT 1 FROM drive_capturas_retiradas x
	                   WHERE x.organizacion = b.tenant AND x.persona = b.owner_sub AND x.epoch = b.epoch)
	  AND NOT EXISTS (SELECT 1 FROM drive_fuente_borrada e
	                   WHERE e.organizacion = b.tenant AND e.persona = b.owner_sub AND e.kind = b.kind AND e.id = b.id))`

// encolarRetenidasPorCaptura encola en el barrido de huérfanos, con las personas
// de las capturas, las claves de `tenant` que la purga que llama ve retenidas SOLO
// por una captura sin retirar: ningún fichero, versión ni cifrado las usa ya.
//
// Es lo que cierra, sin cerrojo, la carrera con la retirada (migración 0053). La
// purga que borra la última fila de una clave y la retirada de la captura que la
// retiene pueden no verse: la purga ve la captura sin retirar y no borra; la
// retirada ve el fichero sin purgar y no encola. Si la purga no hiciera nada, el
// objeto se quedaría para siempre. Encolada, el barrido decide con su regla de
// siempre: si una captura viva aún la retiene, la saca de la cola sin tocar el
// objeto (y la retirada la volverá a encolar); si no, mira la retención de esas
// personas y la borra.
//
// Va con el cerrojo de la cola en compartido, como todo el que suelta claves
// (0052): el barrido no la saca a medias. Ese cerrojo solo lo pide en exclusiva el
// barrido, y sin esperar, así que tomarlo aquí no deja a nadie en cola. Corre con
// la puerta de mantenimiento abierta (conTodaLaOrganizacion): la cola de las
// claves propias y la de las personas solo se escriben en mantenimiento.
func encolarRetenidasPorCaptura(ctx context.Context, tx pgx.Tx, tenant string, claves []string) error {
	if len(claves) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `SELECT drive_blobs_candidatos_al_soltar()`); err != nil {
		return fmt.Errorf("store: cerrojo de la cola: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		WITH retenidas AS MATERIALIZED (
		     SELECT DISTINCT r.storage_key, r.owner_sub FROM `+capturasQueRetienen+` r
		      WHERE r.tenant = $1 AND r.storage_key = ANY($2)
		        AND r.storage_key <> '' AND r.storage_key NOT LIKE 'ext/%'
		), personas AS (
		     INSERT INTO blobs_candidatos_personas (storage_key, organizacion, persona)
		     SELECT storage_key, $1, owner_sub FROM retenidas
		     ON CONFLICT DO NOTHING
		)
		INSERT INTO blobs_candidatos (storage_key, organizacion)
		SELECT DISTINCT storage_key, CASE WHEN storage_key LIKE 'shared/%' THEN NULL ELSE $1 END FROM retenidas
		ON CONFLICT DO NOTHING`, tenant, claves); err != nil {
		return fmt.Errorf("store: encolar lo que solo retiene una captura: %w", err)
	}
	return nil
}

// CapturaSoltada es una captura de una época que su persona soltó: la
// organización, la persona, la época y cuándo la soltó.
type CapturaSoltada struct {
	Organizacion string
	Persona      string
	Epoch        uuid.UUID
	Soltada      time.Time
}

// ResultadoDeLaRetirada es lo que hizo una pasada de la retirada.
type ResultadoDeLaRetirada struct {
	// Retiradas: capturas que dejaron de retener.
	Retiradas int
	// Claves: claves que esas capturas encolaron en el barrido de huérfanos.
	Claves int
	// Esperando: capturas que se quedan porque su persona o su organización
	// está en retención legal, o porque su organización está a mitad de una
	// fusión. Se vuelven a mirar en la ronda siguiente.
	Esperando int
	// Limpias: apuntes de retiradas cuya captura ya no existe (la borró la baja
	// de la persona, una fusión o la purga de la organización).
	Limpias int
	// SinCompartido: apuntes de capturas sin lo compartido (0054) de épocas que ya
	// no son la vigente de nadie (soltadas, o cuya fila de estado ya no existe).
	SinCompartido int
}

// accionRetirada es lo que la retirada hace con una captura soltada.
type accionRetirada int

const (
	// dejarCaptura: no es una captura soltada que haya cumplido su plazo (o no se
	// sabe que lo sea). Ni se retira ni se cuenta.
	dejarCaptura accionRetirada = iota
	// esperarCaptura: cumplió su plazo, pero hay una retención legal sobre su
	// persona o su organización, o una fusión en curso.
	esperarCaptura
	// retirarCaptura: deja de retener; sus claves pasan al barrido.
	retirarCaptura
)

// vistaDeRetirada es lo que la retirada sabe de una captura antes de decidir.
type vistaDeRetirada struct {
	// muerta: lo dice la plataforma (sytue_merge_row_dead, la misma regla con la
	// que la fusión y las purgas de lo muerto deciden qué borrar): su época no es la
	// vigente y ninguna regla `alive_if` de Drive la da por viva. Sin fila de estado
	// o sin regla, no está muerta.
	muerta bool
	// soltada: cuándo la soltó, según la lista de sueltas de su fila de estado.
	// Cero si la lista no la tiene.
	soltada time.Time
	// enFusion: su organización está a mitad de una fusión.
	enFusion bool
	// retenida: hay una retención legal activa sobre la persona o sobre toda su
	// organización, con cualquiera de los nombres que ha tenido.
	retenida bool
}

// decidirRetirada decide qué hacer con una captura soltada. En la duda no se
// retira: una que la plataforma no da por muerta (la vigente, o una que una regla
// `alive_if` mantiene viva), o una que no consta como soltada, se deja; una
// soltada hace menos de la retención de la papelera, también (lo soltado se trata
// como lo tirado: se va cuando se vaciaría la papelera); y una retenida o en
// fusión, espera.
func decidirRetirada(v vistaDeRetirada, soltadasAntesDe time.Time) accionRetirada {
	switch {
	case !v.muerta, v.soltada.IsZero(), !v.soltada.Before(soltadasAntesDe):
		return dejarCaptura
	case v.enFusion, v.retenida:
		return esperarCaptura
	default:
		return retirarCaptura
	}
}

// RetirarCapturasSoltadas retira las capturas soltadas antes de `soltadasAntesDe`:
// apunta que ya no retienen y encola en el barrido de huérfanos las claves suyas
// que no usa ningún fichero, versión ni cifrado, con la persona, para que el
// barrido le mire la retención antes de borrar. Lo que alguien sigue usando no se
// encola: cuando su última fila se purgue, la purga ya no verá la captura y lo
// borrará ella (o lo encolará, si es compartido). No borra nada del almacén ni
// ninguna fila de la captura.
//
// Recorre todas las soltadas de una vez, de `limite` en `limite`: las que esperan
// por una retención no tapan a las demás. Cada captura va en su propia
// transacción de mantenimiento.
func (s *Store) RetirarCapturasSoltadas(ctx context.Context, soltadasAntesDe time.Time, limite int) (ResultadoDeLaRetirada, error) {
	var r ResultadoDeLaRetirada
	if limite < 1 {
		return r, errors.New("store: la retirada necesita un límite positivo")
	}
	var desde *CapturaSoltada
	for {
		var pagina []CapturaSoltada
		err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
			var e error
			pagina, e = listarCapturasSoltadas(ctx, tx, soltadasAntesDe, desde, limite)
			return e
		})
		if err != nil {
			return r, err
		}
		for i := range pagina {
			if err := ctx.Err(); err != nil {
				return r, nil //nolint:nilerr // apagado ordenado: lo que falta, en la ronda siguiente
			}
			accion, claves, err := s.retirarCaptura(ctx, pagina[i], soltadasAntesDe)
			if err != nil {
				return r, err
			}
			switch accion {
			case retirarCaptura:
				r.Retiradas++
				r.Claves += claves
			case esperarCaptura:
				r.Esperando++
			case dejarCaptura:
			}
		}
		if len(pagina) < limite {
			break
		}
		desde = &pagina[len(pagina)-1]
	}
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		tag, e := tx.Exec(ctx, `DELETE FROM drive_capturas_retiradas x
			 WHERE NOT EXISTS (SELECT 1 FROM drive_private_storage_source_blobs b
			                    WHERE b.tenant = x.organizacion AND b.owner_sub = x.persona AND b.epoch = x.epoch)`)
		r.Limpias = int(tag.RowsAffected())
		if e != nil {
			return e
		}
		// El apunte de una captura sin lo compartido solo sirve mientras su época es
		// la vigente: la valla y la puerta no miran otra. Lo que lo deja sin uso es
		// lo mismo que deja una captura soltada (soltar, o la baja o la fusión que se
		// lleva la fila de estado; en legacy la época es NULL), así que se limpia
		// aquí. La captura escribe el apunte y la época en la misma transacción: no
		// hay instante en que se vea uno sin la otra.
		tag, e = tx.Exec(ctx, `DELETE FROM drive_capturas_sin_compartido m
			 WHERE NOT EXISTS (SELECT 1 FROM drive_private_storage_states s
			                    WHERE s.tenant = m.organizacion AND s.owner_sub = m.persona AND s.epoch = m.epoch)`)
		r.SinCompartido = int(tag.RowsAffected())
		if e != nil {
			return e
		}
		// Los apuntes de lo eliminado en la bóveda (0056) sirven mientras la persona
		// tenga capturas aquí, y las capturas cuelgan de su fila de estado: sin ella (la
		// baja, o una fusión que la cambió de organización) ya no dicen nada.
		_, e = tx.Exec(ctx, `DELETE FROM drive_fuente_borrada x
			 WHERE NOT EXISTS (SELECT 1 FROM drive_private_storage_states s
			                    WHERE s.tenant = x.organizacion AND s.owner_sub = x.persona)`)
		return e
	})
	if err != nil {
		return r, fmt.Errorf("store: limpiar las retiradas sin captura: %w", err)
	}
	return r, nil
}

// listarCapturasSoltadas lee, sin bloquearlas, las capturas de épocas soltadas
// antes de `soltadasAntesDe` que aún retienen algún objeto y no se han retirado,
// las más antiguas primero, a partir de `desde`. Cada una se decide después en su
// propia transacción (retirarCaptura).
//
// Las épocas soltadas salen de la lista de sueltas de la fila de estado
// (`releases`, que solo crece por sytue_private_storage_release): una época que no
// esté ahí no se retira nunca. Una entrada sin fecha no se lista. Y solo las que la
// plataforma da por muertas (sytue_merge_row_dead): la vigente no, ni una que una
// regla `alive_if` de Drive mantuviera viva el día que la haya.
func listarCapturasSoltadas(ctx context.Context, tx pgx.Tx, soltadasAntesDe time.Time, desde *CapturaSoltada, limite int) ([]CapturaSoltada, error) {
	var (
		dSoltada       *time.Time
		dOrg, dPersona string
		dEpoch         uuid.UUID
	)
	if desde != nil {
		dSoltada, dOrg, dPersona, dEpoch = &desde.Soltada, desde.Organizacion, desde.Persona, desde.Epoch
	}
	rows, err := tx.Query(ctx, `
		SELECT s.tenant, s.owner_sub, r.epoch, r.soltada
		  FROM drive_private_storage_states s
		 CROSS JOIN LATERAL (
		       SELECT (e->>'epoch')::uuid AS epoch, max((e->>'released_at')::timestamptz) AS soltada
		         FROM jsonb_array_elements(s.releases) e
		        WHERE e->>'epoch' ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$'
		        GROUP BY 1) r
		 WHERE s.releases <> '[]'::jsonb
		   AND r.soltada < $1
		   AND sytue_merge_row_dead('public.drive_private_storage_source_blobs'::regclass, s.tenant, s.owner_sub, r.epoch)
		   AND EXISTS (SELECT 1 FROM drive_private_storage_source_blobs b
		                WHERE b.tenant = s.tenant AND b.owner_sub = s.owner_sub AND b.epoch = r.epoch)
		   AND NOT EXISTS (SELECT 1 FROM drive_capturas_retiradas x
		                    WHERE x.organizacion = s.tenant AND x.persona = s.owner_sub AND x.epoch = r.epoch)
		   AND ($2::timestamptz IS NULL OR (r.soltada, s.tenant, s.owner_sub, r.epoch) > ($2, $3, $4, $5::uuid))
		 ORDER BY r.soltada, s.tenant, s.owner_sub, r.epoch
		 LIMIT $6`, soltadasAntesDe, dSoltada, dOrg, dPersona, dEpoch, limite)
	if err != nil {
		return nil, fmt.Errorf("store: capturas soltadas: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (CapturaSoltada, error) {
		var c CapturaSoltada
		err := row.Scan(&c.Organizacion, &c.Persona, &c.Epoch, &c.Soltada)
		return c, err
	})
}

// retirarCaptura decide una captura soltada y, si toca, la retira: apunta la
// retirada y encola sus claves, en la misma transacción. Dice qué hizo y cuántas
// claves encoló.
//
// Solo toma el cerrojo de la cola, en compartido, como quien suelta claves
// (migración 0052): el barrido no saca de la cola, a medias, una clave que esta
// retirada está encolando. No hay cerrojo de las capturas: una purga simultánea
// que no vea esta retirada encola ella lo que solo retenía la captura
// (encolarRetenidasPorCaptura), así que las purgas nunca esperan a una retirada.
func (s *Store) retirarCaptura(ctx context.Context, c CapturaSoltada, soltadasAntesDe time.Time) (accionRetirada, int, error) {
	accion, claves := dejarCaptura, 0
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT drive_blobs_candidatos_al_soltar()`); err != nil {
			return err
		}
		v, err := mirarRetirada(ctx, tx, consultaEn(ctx, tx), c)
		if err != nil {
			return err
		}
		accion = decidirRetirada(v, soltadasAntesDe)
		if accion != retirarCaptura {
			return nil
		}
		claves, err = apuntarRetirada(ctx, tx, c)
		return err
	})
	if err != nil {
		return dejarCaptura, 0, fmt.Errorf("store: retirar la captura %s de %s: %w", c.Epoch, c.Organizacion, err)
	}
	return accion, claves, nil
}

// mirarRetirada junta lo que la retirada sabe de una captura: si la plataforma la
// da por muerta, cuándo se soltó y, con los nombres que su organización tiene hoy
// (consultaDeCandidato, la misma pregunta que el barrido), si hay una fusión en
// curso o una retención activa sobre la persona o sobre toda la organización.
func mirarRetirada(ctx context.Context, tx pgx.Tx, q consultaDeCandidato, c CapturaSoltada) (vistaDeRetirada, error) {
	var (
		v       vistaDeRetirada
		soltada *time.Time
	)
	err := tx.QueryRow(ctx, `
		SELECT coalesce(sytue_merge_row_dead('public.drive_private_storage_source_blobs'::regclass, s.tenant, s.owner_sub, $3), false),
		       (SELECT max((e->>'released_at')::timestamptz) FROM jsonb_array_elements(s.releases) e
		         WHERE e->>'epoch' = $3::uuid::text)
		  FROM drive_private_storage_states s
		 WHERE s.tenant = $1 AND s.owner_sub = $2`, c.Organizacion, c.Persona, c.Epoch).Scan(&v.muerta, &soltada)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return vistaDeRetirada{}, nil
	case err != nil:
		return vistaDeRetirada{}, fmt.Errorf("store: estado de la captura: %w", err)
	}
	if soltada != nil {
		v.soltada = *soltada
	}
	nombres, enFusion, err := q.sucesores(c.Organizacion)
	if err != nil {
		return vistaDeRetirada{}, err
	}
	if enFusion {
		v.enFusion = true
		return v, nil
	}
	if v.retenida, err = q.retenidaEn(nombres, c.Persona); err != nil {
		return vistaDeRetirada{}, err
	}
	return v, nil
}

// apuntarRetirada apunta la retirada y encola, con la persona, las claves de la
// captura que nadie usa: una compartida (shared/…) si ningún fichero ni versión de
// ninguna organización la usa; una propia si no la usa nada de su organización. Las
// del almacén externo (ext/) no: el barrido no sabe llegar a ellas. El barrido
// vuelve a mirarlo todo antes de borrar —el uso en cualquier organización, la
// retención de la persona y dónde está el objeto—, así que encolar de más solo
// cuesta una vuelta. Dice cuántas claves nuevas entraron en la cola.
func apuntarRetirada(ctx context.Context, tx pgx.Tx, c CapturaSoltada) (int, error) {
	if _, err := tx.Exec(ctx, `INSERT INTO drive_capturas_retiradas (organizacion, persona, epoch)
		 VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, c.Organizacion, c.Persona, c.Epoch); err != nil {
		return 0, fmt.Errorf("store: apuntar la retirada: %w", err)
	}
	tag, err := tx.Exec(ctx, `
		WITH claves AS MATERIALIZED (
		     SELECT DISTINCT b.storage_key FROM drive_private_storage_source_blobs b
		      WHERE b.tenant = $1 AND b.owner_sub = $2 AND b.epoch = $3
		        AND b.storage_key <> '' AND b.storage_key NOT LIKE 'ext/%'
		        AND NOT EXISTS (SELECT 1 FROM files f WHERE f.storage_key = b.storage_key
		                          AND (b.storage_key LIKE 'shared/%' OR f.tenant = b.tenant))
		        AND NOT EXISTS (SELECT 1 FROM file_versions v WHERE v.storage_key = b.storage_key
		                          AND (b.storage_key LIKE 'shared/%' OR v.tenant = b.tenant))
		        AND NOT EXISTS (SELECT 1 FROM cipher_blobs k WHERE k.tenant = b.tenant AND k.storage_key = b.storage_key)
		), personas AS (
		     INSERT INTO blobs_candidatos_personas (storage_key, organizacion, persona)
		     SELECT storage_key, $1, $2 FROM claves
		     ON CONFLICT DO NOTHING
		)
		INSERT INTO blobs_candidatos (storage_key, organizacion)
		SELECT storage_key, CASE WHEN storage_key LIKE 'shared/%' THEN NULL ELSE $1 END FROM claves
		ON CONFLICT DO NOTHING`, c.Organizacion, c.Persona, c.Epoch)
	if err != nil {
		return 0, fmt.Errorf("store: encolar las claves de la captura: %w", err)
	}
	return int(tag.RowsAffected()), nil
}
