-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Convertir un vídeo a otro formato para descargarlo (ADR 0061, enmienda del
-- 2026-12-06): MP4, WebM, MOV, MKV, GIF, MP3, M4A u Opus, siempre a partir del
-- original, que se conserva. Una fila por (vídeo, formato); el fichero va a
-- `<video_id>/conversions/<formato><extensión>`, dentro del prefijo del vídeo,
-- así que el borrado del vídeo, el barrido y la purga del tenant se lo llevan
-- con el resto.
--
--   status   pending (esperando o cociéndose: «running» no se guarda, se deduce
--            del trabajo `convert` en curso), ready o failed. El CHECK admite
--            también running por si algún día se guarda.
--   bytes    lo que ocupa; se suma a videos.bytes_total, que es lo que se
--            declara a Drive como uso de la organización.
--   failure  la última línea de ffmpeg, solo con failed.
CREATE TABLE IF NOT EXISTS video_conversions (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant      text        NOT NULL,
    owner_sub   text        NOT NULL,
    video_id    uuid        NOT NULL REFERENCES videos (id) ON DELETE CASCADE,
    format      text        NOT NULL CHECK (format IN ('mp4', 'webm', 'mov', 'mkv', 'gif', 'mp3', 'm4a', 'opus')),
    status      text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'ready', 'failed')),
    storage_key text        NOT NULL DEFAULT '',
    bytes       bigint      NOT NULL DEFAULT 0 CHECK (bytes >= 0),
    failure     text        NOT NULL DEFAULT '' CHECK (char_length(failure) <= 1000),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (video_id, format)
);

-- Las pendientes de cada vídeo, por orden de llegada: de ahí sale el siguiente
-- trabajo `convert`.
CREATE INDEX IF NOT EXISTS video_conversions_pendientes ON video_conversions (video_id, updated_at)
    WHERE status = 'pending';

ALTER TABLE video_conversions ENABLE ROW LEVEL SECURITY;
ALTER TABLE video_conversions FORCE ROW LEVEL SECURITY;

CREATE POLICY video_conversions_tenant_isolation ON video_conversions
    USING (tenant = current_setting('app.tenant', true))
    WITH CHECK (tenant = current_setting('app.tenant', true));

CREATE POLICY video_conversions_platform_merge ON video_conversions
    USING (current_setting('app.merge', true) = 'on')
    WITH CHECK (current_setting('app.merge', true) = 'on');

-- El transcodificador marca el resultado y el barrido busca conversiones sin
-- trabajo, de cualquier organización (como transcode_jobs en 0001). Altas y
-- bajas, solo desde la organización del vídeo.
CREATE POLICY video_conversions_mantenimiento_lectura ON video_conversions
    FOR SELECT
    USING (current_setting('app.maintenance', true) = 'on');

CREATE POLICY video_conversions_mantenimiento ON video_conversions
    FOR UPDATE
    USING (current_setting('app.maintenance', true) = 'on')
    WITH CHECK (current_setting('app.maintenance', true) = 'on');

-- La bóveda (ADR 0086, 0013): con la fuente congelada no se convierte nada ni se
-- borra una conversión en el servidor (PST01 → 409 private_storage_frozen).
CREATE TRIGGER cast_private_conversions BEFORE INSERT OR UPDATE OR DELETE ON video_conversions
    FOR EACH ROW EXECUTE FUNCTION cast_private_row_guard();

-- Lo que sabe el trabajo de subida del original, para la lista de formatos:
--   has_audio      si tiene pista de audio; NULL = un vídeo de antes, no se sabe
--                  (se trata como que sí).
--   original_type  el Content-Type con el que se subió el original (o el de su
--                  contenedor, si ffprobe lo reconoce); NULL = no se sabe.
ALTER TABLE videos
    ADD COLUMN IF NOT EXISTS has_audio     boolean,
    ADD COLUMN IF NOT EXISTS original_type text CHECK (original_type IS NULL OR char_length(original_type) <= 255);

-- El trabajo `convert` (payload {"format": …}). Las conversiones de un mismo
-- vídeo se cuecen de una en una: el índice único de trabajos activos por
-- (video_id, kind) no cambia, porque el binario anterior lo nombra en su
-- ON CONFLICT y sigue vivo durante el despliegue y tras una vuelta atrás.
ALTER TABLE transcode_jobs DROP CONSTRAINT IF EXISTS transcode_jobs_kind_check;
ALTER TABLE transcode_jobs ADD CONSTRAINT transcode_jobs_kind_check
    CHECK (kind IN ('upload', 'live_vod', 'poster', 'qualities', 'convert'));
