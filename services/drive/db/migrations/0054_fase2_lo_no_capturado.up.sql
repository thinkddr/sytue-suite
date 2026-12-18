-- SPDX-License-Identifier: Apache-2.0
-- LO QUE LA FASE 2 NO CAPTURA NO SE QUEDA DE SOLO LECTURA (D7, fase 2; ADR 0091).
--
-- Con la captura sin lo compartido (PRIVATE_STORAGE_SKIP_SHARED,
-- store.CapturarSinCompartido), lo que la persona comparte al empezar la bóveda no
-- entra en ella: solo está en el servidor. Pero la valla de la 0047 deja pasar un
-- elemento solo si él o una carpeta por encima tiene un share vivo, y no mira la
-- captura. Así que, en la fase 2, lo compartido se le quedaba a su dueña de solo
-- lectura (la puerta HTTP no la deja tocarlo, y no tiene copia en la bóveda), y al
-- dejar de compartirlo desde «Lo que sigue en el servidor» la valla lo volvía a
-- cerrar: ni en la bóveda ni modificable en el servidor, hasta soltar la fuente.
--
-- Ahora, solo en una captura hecha SIN LO COMPARTIDO:
--
--  * drive_capturas_sin_compartido apunta qué épocas se capturaron así: una fila
--    por (organización, persona, época), escrita en la misma transacción que la
--    captura (con la fila de estado en `building`, como sus filas). Sin fila, la
--    época es de la fase 1 y todo sigue como en la 0047; también si esta tabla se
--    pierde (en la duda se valla). No se llama `tenant` a propósito, como
--    drive_capturas_retiradas: una época viva no cruza una fusión (la captura viva
--    la bloquea), y las de épocas que ya no son la vigente las limpia la retirada.
--
--  * La guarda de un elemento que YA EXISTE deja pasar lo que no está en la captura
--    de la época vigente: lo que no se capturó no está en la bóveda, la valla no
--    protege nada ahí, y es lo que dice la decisión («lo no capturado pasa, como en
--    Bases»). Lo que se crea, o el destino de un movimiento, sigue como en la 0047:
--    pasa solo dentro de algo compartido. Así la dueña puede renombrar, tirar,
--    restaurar y purgar lo que solo vive en el servidor —traerlo a la bóveda es
--    descargarlo, importarlo y quitarlo de aquí—, y no puede crear datos nuevos en
--    el servidor ni sacar nada de lo capturado. La captura de la fase 2 está cerrada
--    hacia arriba (lo que cuelga de algo compartido tampoco se captura), así que
--    tirar o purgar una carpeta no capturada no arrastra nada capturado.
--
-- En la fase 1 no cambia nada: lo que subió quien colabora vuelve a vallarse al
-- dejar de compartir, como fija TestVallaPorElementoDejarDeCompartirVuelveAVallar.
-- La puerta HTTP deja llegar esas escrituras de la dueña solo cuando el elemento es
-- suyo y está fuera de una captura así (store.FueraDeLaCaptura).
CREATE TABLE drive_capturas_sin_compartido (
    organizacion text NOT NULL CHECK (organizacion ~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$'),
    persona      text NOT NULL CHECK (persona <> '' AND octet_length(persona) <= 1024),
    epoch        uuid NOT NULL,
    desde        timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (organizacion, persona, epoch)
);
ALTER TABLE drive_capturas_sin_compartido ENABLE ROW LEVEL SECURITY;
ALTER TABLE drive_capturas_sin_compartido FORCE ROW LEVEL SECURITY;
-- La persona ve las suyas (la puerta HTTP pregunta con su transacción).
CREATE POLICY drive_capturas_sin_compartido_read ON drive_capturas_sin_compartido FOR SELECT
    USING (organizacion = current_setting('app.tenant', true) AND persona = current_setting('app.owner_sub', true));
-- La escribe la captura, en su transacción y con su época en `building`, como las
-- filas de la captura (0036).
CREATE POLICY drive_capturas_sin_compartido_build ON drive_capturas_sin_compartido FOR INSERT
    WITH CHECK (organizacion = current_setting('app.tenant', true) AND persona = current_setting('app.owner_sub', true)
      AND EXISTS (SELECT 1 FROM drive_private_storage_states s
                   WHERE s.tenant = drive_capturas_sin_compartido.organizacion
                     AND s.owner_sub = drive_capturas_sin_compartido.persona
                     AND s.epoch = drive_capturas_sin_compartido.epoch AND s.mode = 'building'));
-- La guarda (con app.maintenance dentro de la función) y la limpieza de la retirada.
CREATE POLICY drive_capturas_sin_compartido_maintenance ON drive_capturas_sin_compartido
    USING (current_setting('app.maintenance', true) = 'on')
    WITH CHECK (current_setting('app.maintenance', true) = 'on');

-- La guarda de UN elemento personal de `o` (0047), con lo no capturado de una
-- captura sin lo compartido. `r` es el elemento tal como está (UPDATE/DELETE, o el
-- recurso de una versión, un share, una petición o una procedencia); para un alta,
-- o para el destino de un movimiento, `r` es NULL y se mira `padre`, como antes.
CREATE OR REPLACE FUNCTION drive_private_storage_item_guard(t text, o text, r uuid, padre uuid) RETURNS void
LANGUAGE plpgsql SET search_path = pg_catalog, public SET app.maintenance = 'on' AS $$
DECLARE v_mode text; v_epoch uuid;
BEGIN
    IF o IS NULL OR o = '' THEN RETURN; END IF;
    -- Primero el cerrojo: espera a un comienzo en curso y luego lee su resultado.
    SELECT s.mode, s.epoch INTO v_mode, v_epoch FROM public.drive_private_storage_states s
     WHERE s.tenant = t AND s.owner_sub = o FOR SHARE;
    IF v_mode IN ('frozen', 'private') THEN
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
