-- SPDX-License-Identifier: Apache-2.0
-- LA RETIRADA DE LA CAPTURA SOLTADA (D7, fase 2; ADR 0091).
--
-- Una fila de drive_private_storage_source_blobs retiene en el almacén el objeto
-- de un fichero aunque el fichero ya no exista: la importación de la bóveda lo lee
-- de ahí (blobReferenced, markOrphanedBlobs y el barrido de huérfanos la cuentan
-- como referencia). Cuando la persona suelta la fuente (sytue_private_storage_release)
-- esa época muere: nadie vuelve a leerla —la lectura exige la época congelada
-- vigente— ni a usarla —una época soltada no se reutiliza—, pero sus filas son
-- inmutables y seguían reteniendo los objetos para siempre. Fuga de almacenamiento:
-- lo que se borró del Drive de una persona que probó la bóveda y la soltó no se
-- iba nunca.
--
-- Esta migración no borra las filas de la captura: su guardián solo deja borrar lo
-- muerto en la purga de una fusión o de una baja, y abrirlo aquí sería tocar SQL
-- compartido. Lo que hace es apuntar que una captura soltada ya no retiene nada:
--
--  * drive_capturas_retiradas, una fila por (organización, persona, época)
--    retirada. La escribe solo el mantenimiento de Drive
--    (store.RetirarCapturasSoltadas), pasada la retención de la papelera desde que
--    se soltó, sin una retención legal activa sobre la persona o su organización
--    y sin una fusión en curso. En la misma transacción encola en el barrido de
--    huérfanos las claves de la captura que no usa ningún fichero, versión ni
--    cifrado, con la persona (blobs_candidatos_personas): el barrido vuelve a
--    mirar el uso y la retención antes de borrar. Lo que alguien sigue usando no
--    se encola: cuando su última fila se purgue, la purga ya no verá la captura y
--    lo borrará o lo encolará ella.
--    No se llama `tenant` a propósito, como blobs_candidatos: con ese nombre la
--    tabla entraría en el inventario de la fusión y en la purga del tenant. Lo que
--    quede de una captura que ya no existe lo limpia la propia retirada.
--
--  * Sin cerrojo propio. La purga que borra la última fila de una clave mira si una
--    captura la retiene; la retirada mira si un fichero la usa. Las dos pueden no
--    ver lo que la otra aún no ha confirmado —la purga ve la captura sin retirar;
--    la retirada ve el fichero sin purgar— y, si ninguna hiciera nada, el objeto se
--    quedaría para siempre. No hace falta un cerrojo para cerrarlo: la purga que ve
--    una clave retenida SOLO por una captura (sin ficheros, versiones ni cifrados)
--    la encola en el barrido con las personas de esas capturas
--    (store.encolarRetenidasPorCaptura), igual que la retirada. Lo que se encola de
--    más lo saca el barrido sin tocar el objeto si una captura viva aún lo retiene,
--    y la retirada lo vuelve a encolar cuando le toque. Quien encola toma antes el
--    cerrojo de la cola en compartido (drive_blobs_candidatos_al_soltar, 0052), y
--    el barrido solo lo pide en exclusiva SIN ESPERAR
--    (drive_blobs_candidatos_al_sacar, pg_try_advisory_xact_lock): nadie forma cola
--    detrás de una petición exclusiva, y nadie espera en círculo.
--
--    Hubo un cerrojo global de las capturas (compartido al mirar, exclusivo al
--    retirar) y se quitó antes de fusionar: con una petición exclusiva esperando,
--    PostgreSQL pone detrás cualquier petición compartida nueva, así que todas las
--    purgas de todas las organizaciones se paraban detrás de una retirada que
--    esperaba a una purga larga o a un barrido que llamaba al almacén, y con
--    dbMaxConns 3 se agotaba el pool de todo Drive.
CREATE TABLE drive_capturas_retiradas (
    organizacion text NOT NULL CHECK (organizacion ~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$'),
    persona      text NOT NULL CHECK (persona <> '' AND octet_length(persona) <= 1024),
    epoch        uuid NOT NULL,
    retirada     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (organizacion, persona, epoch)
);
ALTER TABLE drive_capturas_retiradas ENABLE ROW LEVEL SECURITY;
ALTER TABLE drive_capturas_retiradas FORCE ROW LEVEL SECURITY;
-- Solo el mantenimiento: sin él no se ve ninguna retirada y toda captura retiene,
-- que es lo que hacía antes de esta migración (en la duda no se borra).
CREATE POLICY drive_capturas_retiradas_maintenance ON drive_capturas_retiradas
    USING (current_setting('app.maintenance', true) = 'on')
    WITH CHECK (current_setting('app.maintenance', true) = 'on');

