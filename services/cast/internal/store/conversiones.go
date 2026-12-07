// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/services/cast/internal/domain"
)

// Las conversiones a otro formato (`video_conversions`, migración 0016): una fila
// por (vídeo, formato) y, como mucho, UN trabajo `convert` activo por vídeo. El
// índice único de trabajos activos es por (video_id, kind) y no se toca (lo usa
// el binario anterior en su ON CONFLICT), así que las conversiones pedidas de un
// mismo vídeo se cuecen de una en una, por orden de llegada: cada vez que una
// cambia —se pide, termina, falla o se borra— asegurarConversion encola la
// siguiente pendiente, en la misma transacción.
//
// El orden de los cerrojos es siempre el vídeo y después su trabajo: lo siguen
// PedirConversion, BorrarConversion, terminarConversion y el fallo de un
// `convert`, así que dos de ellas no se esperan en círculo.

// columnasConversion es la proyección que escanea leerConversion, con alias `c`.
// `running` no se guarda: es una pendiente cuyo trabajo ya ha reclamado una
// réplica.
const columnasConversion = `c.video_id, c.format,
       CASE WHEN c.status = 'pending' AND EXISTS (
                SELECT 1 FROM transcode_jobs j
                 WHERE j.tenant = c.tenant AND j.video_id = c.video_id AND j.kind = 'convert'
                   AND j.status = 'running' AND j.payload->>'format' = c.format)
            THEN 'running' ELSE c.status END,
       c.storage_key, c.bytes, c.failure, c.updated_at`

func leerConversion(row pgx.Row) (domain.Conversion, error) {
	var c domain.Conversion
	err := row.Scan(&c.VideoID, &c.Format, &c.Status, &c.Key, &c.Bytes, &c.Failure, &c.UpdatedAt)
	if esNoRows(err) {
		return domain.Conversion{}, domain.ErrNoExiste
	}
	if err != nil {
		return domain.Conversion{}, fmt.Errorf("cast: leer conversión: %w", err)
	}
	return c, nil
}

// Conversiones es lo que se enseña de las conversiones de un vídeo.
type Conversiones struct {
	// HasAudio: si el original tiene pista de audio; nil = no se sabe (un vídeo de
	// antes de 0016 que aún no ha pasado por un trabajo que lo mire).
	HasAudio *bool
	// OriginalType es el Content-Type del original, si se sabe.
	OriginalType string
	// Items, en el orden de la tabla de formatos.
	Items []domain.Conversion
}

// Conversiones lee las del vídeo en su organización.
func (s *Store) Conversiones(ctx context.Context, tenant string, videoID uuid.UUID) (Conversiones, error) {
	var out Conversiones
	err := s.enTenant(ctx, tenant, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			SELECT has_audio, COALESCE(original_type, '') FROM videos
			 WHERE id = $1 AND tenant = $2 AND deleted_at IS NULL`, videoID, tenant).Scan(&out.HasAudio, &out.OriginalType)
		if esNoRows(err) {
			return domain.ErrNoExiste
		}
		if err != nil {
			return fmt.Errorf("cast: leer el original: %w", err)
		}
		rows, err := tx.Query(ctx, `SELECT `+columnasConversion+` FROM video_conversions c WHERE c.video_id = $1 AND c.tenant = $2`, videoID, tenant)
		if err != nil {
			return fmt.Errorf("cast: listar conversiones: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			c, err := leerConversion(rows)
			if err != nil {
				return err
			}
			out.Items = append(out.Items, c)
		}
		return rows.Err()
	})
	slices.SortFunc(out.Items, func(a, b domain.Conversion) int {
		return cmp.Compare(domain.PosicionDeFormato(a.Format), domain.PosicionDeFormato(b.Format))
	})
	return out, err
}

// PedirConversion pide el vídeo en ese formato. Si no había fila, o la que había
// falló, queda `pending` y en cola (encolada = true); si ya estaba pendiente, en
// marcha o lista, se devuelve como está. ErrVideoNoListo si el vídeo no está
// `ready`.
func (s *Store) PedirConversion(ctx context.Context, tenant string, videoID uuid.UUID, format string) (c domain.Conversion, encolada bool, err error) {
	err = s.enTenant(ctx, tenant, func(tx pgx.Tx) error {
		var estado domain.Status
		err := tx.QueryRow(ctx, `SELECT status FROM videos WHERE id = $1 AND tenant = $2 AND deleted_at IS NULL FOR UPDATE`, videoID, tenant).Scan(&estado)
		if esNoRows(err) {
			return domain.ErrNoExiste
		}
		if err != nil {
			return fmt.Errorf("cast: leer el vídeo: %w", err)
		}
		if estado != domain.StatusReady {
			return domain.ErrVideoNoListo
		}
		c, err = leerConversion(tx.QueryRow(ctx, `
			INSERT INTO video_conversions AS c (tenant, owner_sub, video_id, format)
			SELECT v.tenant, v.owner_sub, v.id, $3 FROM videos v WHERE v.id = $1 AND v.tenant = $2
			ON CONFLICT (video_id, format) DO UPDATE
			   SET status = 'pending', storage_key = '', bytes = 0, failure = '', updated_at = now()
			 WHERE c.status = 'failed'
			RETURNING `+columnasConversion, videoID, tenant, format))
		if errors.Is(err, domain.ErrNoExiste) {
			// Ya estaba y no había fallado: se devuelve tal cual.
			c, err = leerConversion(tx.QueryRow(ctx, `
				SELECT `+columnasConversion+` FROM video_conversions c
				 WHERE c.video_id = $1 AND c.tenant = $2 AND c.format = $3`, videoID, tenant, format))
			return err
		}
		if err != nil {
			return err
		}
		encolada = true
		_, err = asegurarConversion(ctx, tx, tenant, videoID)
		return err
	})
	// Como en videos.go y calidades.go, el CHECK es entrada inválida; además es
	// un formato desconocido, que es lo que traduce internal/http (invalid_format).
	if esCheck(err) {
		return domain.Conversion{}, false, fmt.Errorf("%w: %w: %w", domain.ErrFormatoDesconocido, domain.ErrEntradaInvalida, err)
	}
	return c, encolada, err
}

// BorrarConversion quita la conversión de la base y devuelve lo borrado (con su
// clave, para que quien llama borre el objeto). Lo que ocupaba deja de contar
// en bytes_total. Si su trabajo está en marcha, ErrConversionEnCurso; si solo
// esperaba, se retira con ella y pasa la siguiente.
func (s *Store) BorrarConversion(ctx context.Context, tenant string, videoID uuid.UUID, format string) (domain.Conversion, error) {
	var c domain.Conversion
	err := s.enTenant(ctx, tenant, func(tx pgx.Tx) error {
		var uno int
		err := tx.QueryRow(ctx, `SELECT 1 FROM videos WHERE id = $1 AND tenant = $2 AND deleted_at IS NULL FOR UPDATE`, videoID, tenant).Scan(&uno)
		if esNoRows(err) {
			return domain.ErrNoExiste
		}
		if err != nil {
			return fmt.Errorf("cast: leer el vídeo: %w", err)
		}
		var jobID uuid.UUID
		var estado domain.JobStatus
		err = tx.QueryRow(ctx, `
			SELECT id, status FROM transcode_jobs
			 WHERE video_id = $1 AND tenant = $2 AND kind = 'convert' AND status IN ('pending', 'running')
			   AND payload->>'format' = $3
			 FOR UPDATE`, videoID, tenant, format).Scan(&jobID, &estado)
		switch {
		case esNoRows(err):
		case err != nil:
			return fmt.Errorf("cast: leer el trabajo de la conversión: %w", err)
		case estado == domain.JobRunning:
			return domain.ErrConversionEnCurso
		default:
			if _, err := tx.Exec(ctx, `DELETE FROM transcode_jobs WHERE id = $1 AND tenant = $2`, jobID, tenant); err != nil {
				return fmt.Errorf("cast: retirar el trabajo de la conversión: %w", err)
			}
		}
		c, err = leerConversion(tx.QueryRow(ctx, `
			DELETE FROM video_conversions c
			 WHERE c.video_id = $1 AND c.tenant = $2 AND c.format = $3
			 RETURNING `+columnasConversion, videoID, tenant, format))
		if err != nil {
			return err
		}
		if c.Status == domain.ConversionLista && c.Bytes > 0 {
			if _, err := tx.Exec(ctx, `
				UPDATE videos SET bytes_total = GREATEST(bytes_total - $3, bytes_original)
				 WHERE id = $1 AND tenant = $2`, videoID, tenant, c.Bytes); err != nil {
				return fmt.Errorf("cast: descontar la conversión: %w", err)
			}
		}
		_, err = asegurarConversion(ctx, tx, tenant, videoID)
		return err
	})
	return c, err
}

// asegurarConversion encola el trabajo de la pendiente más antigua del vídeo,
// salvo que ya haya un `convert` activo (entonces no hace nada: al terminar, ese
// encolará la siguiente). Va dentro de la transacción de quien cambió algo, con
// el vídeo ya bloqueado. Devuelve si encoló.
func asegurarConversion(ctx context.Context, tx pgx.Tx, tenant string, videoID uuid.UUID) (bool, error) {
	n, err := filasAfectadas(tx.Exec(ctx, `
		INSERT INTO transcode_jobs (tenant, video_id, kind, payload)
		SELECT c.tenant, c.video_id, 'convert', jsonb_build_object('format', c.format)
		  FROM video_conversions c
		 WHERE c.video_id = $1 AND c.tenant = $2 AND c.status = 'pending'
		 ORDER BY c.updated_at, c.format
		 LIMIT 1
		ON CONFLICT (video_id, kind) WHERE status IN ('pending', 'running') DO NOTHING`, videoID, tenant))
	if err != nil {
		return false, fmt.Errorf("cast: encolar la conversión: %w", err)
	}
	return n > 0, nil
}

// ResultadoConversion es lo que deja un trabajo `convert` en su fila.
type ResultadoConversion struct {
	Format string
	// Key y Bytes: el fichero subido.
	Key   string
	Bytes int64
	// Fallo: la conversión no se puede hacer (solo audio de un vídeo sin sonido).
	// La fila queda `failed` con este motivo y el trabajo, hecho: no se reintenta
	// lo que no va a salir.
	Fallo string
}

// cargaConversion es el payload de un trabajo `convert`.
type cargaConversion struct {
	Format string `json:"format"`
}

// terminarConversion es Terminar para un `convert`: bloquea el vídeo y después
// el trabajo, lo cierra, marca la fila y suma lo que ocupa. cambio = el vídeo ya
// no está o la fila ya no esperaba este fichero (quien llama lo borra).
func terminarConversion(ctx context.Context, tx pgx.Tx, jobID uuid.UUID, r Estado) (v domain.Video, cambio bool, err error) {
	var tenant string
	var videoID uuid.UUID
	err = tx.QueryRow(ctx, `SELECT tenant, video_id FROM transcode_jobs WHERE id = $1 AND kind = 'convert' AND status = 'running'`, jobID).Scan(&tenant, &videoID)
	if esNoRows(err) {
		return domain.Video{}, false, domain.ErrNoExiste
	}
	if err != nil {
		return domain.Video{}, false, fmt.Errorf("cast: leer el trabajo: %w", err)
	}
	var uno int
	err = tx.QueryRow(ctx, `SELECT 1 FROM videos WHERE id = $1 AND tenant = $2 AND deleted_at IS NULL FOR UPDATE`, videoID, tenant).Scan(&uno)
	if esNoRows(err) {
		cambio = true
	} else if err != nil {
		return domain.Video{}, false, fmt.Errorf("cast: leer el vídeo: %w", err)
	}
	if _, err := leerJob(tx.QueryRow(ctx, `SELECT `+columnasJob+` FROM transcode_jobs WHERE id = $1 AND tenant = $2 AND status = 'running' FOR UPDATE`, jobID, tenant)); err != nil {
		return domain.Video{}, false, err
	}
	if _, err := tx.Exec(ctx, `UPDATE transcode_jobs SET status = 'done', error = '', updated_at = now() WHERE id = $1 AND tenant = $2`, jobID, tenant); err != nil {
		return domain.Video{}, false, fmt.Errorf("cast: terminar trabajo: %w", err)
	}
	if cambio {
		return domain.Video{}, true, nil
	}
	res := r.Conversion
	var suma int64
	if res.Fallo != "" {
		_, err = tx.Exec(ctx, `
			UPDATE video_conversions c
			   SET status = 'failed', failure = $4, storage_key = '', bytes = 0, updated_at = now()
			 WHERE c.video_id = $1 AND c.tenant = $2 AND c.format = $3 AND c.status = 'pending'`,
			videoID, tenant, res.Format, acotarFallo(res.Fallo))
	} else {
		var n int64
		n, err = filasAfectadas(tx.Exec(ctx, `
			UPDATE video_conversions c
			   SET status = 'ready', storage_key = $4, bytes = $5, failure = '', updated_at = now()
			 WHERE c.video_id = $1 AND c.tenant = $2 AND c.format = $3 AND c.status = 'pending'`,
			videoID, tenant, res.Format, res.Key, res.Bytes))
		if n == 1 {
			suma = res.Bytes
		} else {
			// La fila ya no espera este fichero: lo que se subió sobra.
			cambio = true
		}
	}
	if err != nil {
		return domain.Video{}, false, fmt.Errorf("cast: anotar la conversión: %w", err)
	}
	v, err = leerVideo(tx.QueryRow(ctx, `
		UPDATE videos
		   SET bytes_total   = bytes_total + $3,
		       has_audio     = COALESCE($4, has_audio),
		       original_type = COALESCE(original_type, $5)
		 WHERE id = $1 AND tenant = $2
		 RETURNING `+columnas, videoID, tenant, suma, r.HasAudio, r.OriginalType))
	if err != nil {
		return domain.Video{}, false, err
	}
	_, err = asegurarConversion(ctx, tx, tenant, videoID)
	return v, cambio, err
}

// fallarConversion deja `failed` la fila de un `convert` que agotó sus intentos
// y pasa a la siguiente. Va con el vídeo ya bloqueado.
func fallarConversion(ctx context.Context, tx pgx.Tx, j domain.Job, motivo string) error {
	var carga cargaConversion
	if err := jsonDe(j.Payload, &carga); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE video_conversions c
		   SET status = 'failed', failure = $4, updated_at = now()
		 WHERE c.video_id = $1 AND c.tenant = $2 AND c.format = $3 AND c.status = 'pending'`,
		j.VideoID, j.Tenant, carga.Format, acotarFallo(motivo)); err != nil {
		return fmt.Errorf("cast: anotar el fallo de la conversión: %w", err)
	}
	_, err := asegurarConversion(ctx, tx, j.Tenant, j.VideoID)
	return err
}

// bloquearVideoDelTrabajo bloquea, antes que el trabajo, el vídeo de un
// `convert` en marcha (el orden de los cerrojos de arriba). Para las demás
// clases no hace nada.
func bloquearVideoDelTrabajo(ctx context.Context, tx pgx.Tx, jobID uuid.UUID) error {
	var tenant string
	var videoID uuid.UUID
	var kind domain.JobKind
	err := tx.QueryRow(ctx, `SELECT tenant, video_id, kind FROM transcode_jobs WHERE id = $1 AND status = 'running'`, jobID).Scan(&tenant, &videoID, &kind)
	if esNoRows(err) || (err == nil && kind != domain.JobConvert) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("cast: leer el trabajo: %w", err)
	}
	var uno int
	err = tx.QueryRow(ctx, `SELECT 1 FROM videos WHERE id = $1 AND tenant = $2 FOR UPDATE`, videoID, tenant).Scan(&uno)
	if esNoRows(err) {
		return nil
	}
	return err
}

// SinTrabajo es un vídeo con conversiones pendientes y ningún `convert` activo.
type SinTrabajo struct {
	Tenant  string
	VideoID uuid.UUID
}

// ConversionesSinTrabajo son vídeos listos con conversiones pendientes y sin
// ningún `convert` activo, de todas las organizaciones: lo que se queda atrás si
// el binario anterior reclamó un `convert` durante un despliegue y lo dio por
// fallido sin tocar la fila. Los recoge el barrido con ReanudarConversiones.
func (s *Store) ConversionesSinTrabajo(ctx context.Context, limite int) ([]SinTrabajo, error) {
	var out []SinTrabajo
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT DISTINCT c.tenant, c.video_id FROM video_conversions c
			  JOIN videos v ON v.tenant = c.tenant AND v.id = c.video_id
			 WHERE c.status = 'pending' AND v.deleted_at IS NULL AND v.status = 'ready'
			   AND NOT public.sytue_private_storage_frozen('public.cast_private_storage_states'::regclass, v.tenant, v.owner_sub)
			   AND NOT EXISTS (SELECT 1 FROM transcode_jobs j
			                    WHERE j.tenant = c.tenant AND j.video_id = c.video_id AND j.kind = 'convert'
			                      AND j.status IN ('pending', 'running'))
			 LIMIT $1`, limite)
		if err != nil {
			return fmt.Errorf("cast: buscar conversiones sin trabajo: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var x SinTrabajo
			if err := rows.Scan(&x.Tenant, &x.VideoID); err != nil {
				return fmt.Errorf("cast: leer conversión sin trabajo: %w", err)
			}
			out = append(out, x)
		}
		return rows.Err()
	})
	return out, err
}

// ReanudarConversiones encola, con el vídeo bloqueado, el trabajo de su
// siguiente conversión pendiente (asegurarConversion). Devuelve si encoló algo.
func (s *Store) ReanudarConversiones(ctx context.Context, x SinTrabajo) (bool, error) {
	var encolada bool
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		var estado domain.Status
		err := tx.QueryRow(ctx, `SELECT status FROM videos WHERE id = $1 AND tenant = $2 AND deleted_at IS NULL FOR UPDATE`, x.VideoID, x.Tenant).Scan(&estado)
		if esNoRows(err) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("cast: leer el vídeo: %w", err)
		}
		if estado != domain.StatusReady {
			return nil
		}
		encolada, err = asegurarConversion(ctx, tx, x.Tenant, x.VideoID)
		return err
	})
	return encolada, err
}

// maxFallo es cuánto motivo se guarda en una conversión fallida: el CHECK de la
// columna admite 1000; el transcodificador ya lo deja en 300.
const maxFallo = 1000

func acotarFallo(s string) string {
	r := []rune(s)
	if len(r) <= maxFallo {
		return s
	}
	return string(r[:maxFallo-1]) + "…"
}

// filasAfectadas es Exec devolviendo cuántas filas tocó.
func filasAfectadas(tag pgconn.CommandTag, err error) (int64, error) {
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// jsonDe lee el payload de un trabajo; vacío es {}.
func jsonDe(payload []byte, v any) error {
	if len(payload) == 0 {
		return nil
	}
	if err := json.Unmarshal(payload, v); err != nil {
		return fmt.Errorf("cast: payload ilegible: %w", err)
	}
	return nil
}
