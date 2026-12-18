-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Vuelta atrás de las conversiones: los trabajos `convert` se retiran (el
-- binario anterior no los conoce) y las filas se van con su tabla. Los ficheros
-- de `<video_id>/conversions/` se quedan en el almacén hasta que el vídeo se
-- borre, y su peso sigue en bytes_total hasta que otro trabajo lo recalcule.

DROP TRIGGER IF EXISTS cast_private_conversions ON video_conversions;
DROP TABLE IF EXISTS video_conversions;

DELETE FROM transcode_jobs WHERE kind = 'convert';
ALTER TABLE transcode_jobs DROP CONSTRAINT IF EXISTS transcode_jobs_kind_check;
ALTER TABLE transcode_jobs ADD CONSTRAINT transcode_jobs_kind_check
    CHECK (kind IN ('upload', 'live_vod', 'poster', 'qualities'));

ALTER TABLE videos
    DROP COLUMN IF EXISTS original_type,
    DROP COLUMN IF EXISTS has_audio;
