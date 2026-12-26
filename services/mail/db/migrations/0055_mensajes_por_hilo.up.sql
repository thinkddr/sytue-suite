-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Borrar un hilo obliga a la base a buscar los mensajes que lo nombran (messages.thread_id,
-- ON DELETE SET NULL), y sin índice recorría la tabla de mensajes entera por cada hilo.
-- Hasta ahora nadie borraba hilos; la retirada de la copia antigua (0054) borra los de
-- toda una cuenta. messages_thread_idx no sirve: solo tiene los mensajes sin borrar y
-- empieza por la organización.
--
-- CONCURRENTLY, y por eso solo en su fichero, como la 0038. Si se corta a medias, la
-- receta es la de la 0038.
CREATE INDEX CONCURRENTLY IF NOT EXISTS messages_thread_fk_idx
    ON messages (thread_id)
    WHERE thread_id IS NOT NULL;
