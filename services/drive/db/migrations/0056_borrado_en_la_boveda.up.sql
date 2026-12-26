-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- EL BORRADO DEFINITIVO EN LA BÓVEDA (POST /pq-vault/{product}/erase).
--
-- La bóveda solo crecía: «eliminar definitivamente» dejaba el contenido cifrado en
-- pq_vault_records y cipher_blobs. Ahora se borran de verdad los registros y los
-- trozos que diga el cliente (store.ErasePQVault). Quedaba una copia: la que el
-- servidor congeló al pasar el Drive a la bóveda (0036), que NO está cifrada con la
-- clave de la persona. Sus objetos seguían en el almacén, y al soltar la fuente el
-- fichero eliminado volvía a salir en el Drive del servidor.
--
--  * drive_fuente_borrada apunta qué elementos de la copia congelada se eliminaron en
--    la bóveda. Las filas de la captura son inmutables y se quedan (con su nombre, su
--    tamaño y sus fechas: borrarlas es SQL común de la plataforma, y su recuento es el
--    que la importación compara con el recibo), pero un elemento apuntado ya no retiene
--    su objeto (store.capturasQueRetienen) ni se puede leer. En la misma transacción
--    se borran su fila de files (con sus versiones) o de folders, y sus claves van a la
--    cola del barrido de huérfanos, que decide con su regla de siempre.
--    Sin época: los identificadores no se repiten, y lo eliminado lo está también en
--    las capturas soltadas que aún no se han retirado (0053). No se llama `tenant` a
--    propósito, como drive_capturas_retiradas: con ese nombre entraría en el inventario
--    de la fusión y en la purga del tenant. Lo que quede de una persona sin fila de
--    estado lo limpia la retirada de las capturas.
--
--  * La valla (0047, 0054) deja pasar un elemento apuntado: sin eso, borrar su fila con
--    el Drive en la bóveda da PST01. El apunte y el borrado van en la misma
--    transacción, así que no hay instante en que algo vivo esté exento. Y solo se puede
--    apuntar lo capturado en la época vigente de quien lo pide (la política de alta).
--
--  * El índice es para el barrido de los trozos marcados cuya baja física no terminó
--    (store.BarrerCifradosBorrados): sin él, cada ronda recorrería cipher_blobs entera.
CREATE TABLE drive_fuente_borrada (
    organizacion text NOT NULL CHECK (organizacion ~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$'),
    persona      text NOT NULL CHECK (persona <> '' AND octet_length(persona) <= 1024),
    kind         text COLLATE "C" NOT NULL CHECK (kind IN ('folder', 'file', 'version')),
    id           text COLLATE "C" NOT NULL,
    borrado      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (organizacion, persona, kind, id)
);
ALTER TABLE drive_fuente_borrada ENABLE ROW LEVEL SECURITY;
ALTER TABLE drive_fuente_borrada FORCE ROW LEVEL SECURITY;
CREATE POLICY drive_fuente_borrada_read ON drive_fuente_borrada FOR SELECT
    USING (organizacion = current_setting('app.tenant', true) AND persona = current_setting('app.owner_sub', true));
CREATE POLICY drive_fuente_borrada_apuntar ON drive_fuente_borrada FOR INSERT
    WITH CHECK (organizacion = current_setting('app.tenant', true) AND persona = current_setting('app.owner_sub', true)
      AND EXISTS (SELECT 1 FROM drive_private_storage_states s
                    JOIN drive_private_storage_snapshot sn
                      ON sn.tenant = s.tenant AND sn.owner_sub = s.owner_sub AND sn.epoch = s.epoch
                   WHERE s.tenant = drive_fuente_borrada.organizacion AND s.owner_sub = drive_fuente_borrada.persona
                     AND s.mode IN ('frozen', 'private')
                     AND sn.kind = drive_fuente_borrada.kind AND sn.id = drive_fuente_borrada.id));
-- La valla y los barridos.
CREATE POLICY drive_fuente_borrada_maintenance ON drive_fuente_borrada
    USING (current_setting('app.maintenance', true) = 'on')
    WITH CHECK (current_setting('app.maintenance', true) = 'on');

CREATE INDEX cipher_blobs_borrados ON cipher_blobs (deleted_at, tenant, owner_sub, product, id)
    WHERE deleted_at IS NOT NULL;

-- La guarda de UN elemento personal de `o` (0054), con lo eliminado en la bóveda: solo
-- lo que YA EXISTE (`r`), nunca un alta ni el destino de un movimiento.
CREATE OR REPLACE FUNCTION drive_private_storage_item_guard(t text, o text, r uuid, padre uuid) RETURNS void
LANGUAGE plpgsql SET search_path = pg_catalog, public SET app.maintenance = 'on' AS $$
DECLARE v_mode text; v_epoch uuid;
BEGIN
    IF o IS NULL OR o = '' THEN RETURN; END IF;
    -- Primero el cerrojo: espera a un comienzo en curso y luego lee su resultado.
    SELECT s.mode, s.epoch INTO v_mode, v_epoch FROM public.drive_private_storage_states s
     WHERE s.tenant = t AND s.owner_sub = o FOR SHARE;
    IF v_mode IN ('frozen', 'private') THEN
        IF r IS NOT NULL
           AND EXISTS (SELECT 1 FROM public.drive_fuente_borrada x
                        WHERE x.organizacion = t AND x.persona = o
                          AND x.kind IN ('file', 'folder') AND x.id = r::text) THEN
            RETURN;
        END IF;
        IF public.drive_private_compartido(t, coalesce(r, padre)) THEN
            RETURN;
        END IF;
        IF r IS NOT NULL
           AND EXISTS (SELECT 1 FROM public.drive_capturas_sin_compartido m
                        WHERE m.organizacion = t AND m.persona = o AND m.epoch = v_epoch)
           AND NOT EXISTS (SELECT 1 FROM public.drive_private_storage_snapshot sn
                            WHERE sn.tenant = t AND sn.owner_sub = o AND sn.epoch = v_epoch
                              AND sn.kind IN ('file', 'folder') AND sn.id = r::text) THEN
            RETURN;
        END IF;
    END IF;
    PERFORM public.drive_private_storage_legacy_guard(t, o);
END;
$$;
