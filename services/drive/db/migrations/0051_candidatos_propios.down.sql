-- SPDX-License-Identifier: Apache-2.0
-- Vuelve a la cola de la 0022 (solo claves compartidas, sin RLS) y al disparador de
-- la 0050, que solo encola las compartidas.
--
-- SE NIEGA si queda algo pendiente de la baja de una persona: una clave propia en la
-- cola o una fila de a quién pertenecía una clave. Quitar la columna borraría lo
-- único que dice en qué organización está cada objeto propio (se quedaría huérfano
-- para siempre), y quitar la tabla, a quién mirarle la retención legal antes de
-- borrar: el barrido de antes borraría lo retenido. Antes hay que dejar que el
-- barrido las vacíe; las de alguien en retención se quedan hasta que se levante.
--
-- La RLS se quita lo primero: con ella forzada, quien migra solo vería las
-- compartidas y la comprobación daría la cola por limpia sin mirarla.
ALTER TABLE blobs_candidatos NO FORCE ROW LEVEL SECURITY;
ALTER TABLE blobs_candidatos DISABLE ROW LEVEL SECURITY;
ALTER TABLE blobs_candidatos_personas NO FORCE ROW LEVEL SECURITY;
ALTER TABLE blobs_candidatos_personas DISABLE ROW LEVEL SECURITY;
DO $$
DECLARE propias bigint; personas bigint;
BEGIN
 SELECT count(*) INTO propias FROM blobs_candidatos WHERE organizacion IS NOT NULL;
 SELECT count(*) INTO personas FROM blobs_candidatos_personas;
 IF propias > 0 OR personas > 0 THEN
  RAISE EXCEPTION 'blobs_candidatos guarda % clave(s) propia(s) y blobs_candidatos_personas % fila(s) de bajas pendientes', propias, personas
   USING ERRCODE = '55000',
         HINT = 'Deshacer la 0051 perdería dónde está cada objeto propio y a quién mirarle la retención legal. Deja que el barrido de huérfanos las vacíe y repite.';
 END IF;
END $$;
DROP TABLE blobs_candidatos_personas;
DROP POLICY IF EXISTS blobs_candidatos_baja ON blobs_candidatos;
DROP POLICY IF EXISTS blobs_candidatos_maintenance ON blobs_candidatos;
DROP POLICY IF EXISTS blobs_candidatos_compartidas ON blobs_candidatos;

CREATE OR REPLACE FUNCTION drive_private_source_blob_purged() RETURNS trigger LANGUAGE plpgsql
 SET search_path=pg_catalog,public AS $$
BEGIN
 IF OLD.storage_key LIKE 'shared/%' THEN
  INSERT INTO public.blobs_candidatos(storage_key) VALUES(OLD.storage_key) ON CONFLICT DO NOTHING;
 END IF;
 RETURN NULL;
END;
$$;

ALTER TABLE blobs_candidatos
    DROP CONSTRAINT IF EXISTS blobs_candidatos_propia,
    DROP COLUMN IF EXISTS organizacion;
