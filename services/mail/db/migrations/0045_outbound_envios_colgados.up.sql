-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos

-- LAS FILAS DE SALIDA QUE SE QUEDAN A MEDIAS.
--
-- El worker reclama una fila poniéndola en 'sending' (updated_at = now()) y la
-- cierra después con MarkSent, MarkDeferred o MarkBounced. Si eso falla, o el
-- proceso muere en medio, la fila se quedaba en 'sending' para siempre: ni se
-- entregaba ni rebotaba, y además impide que su cuenta pase a la bóveda
-- (captureMetadata contesta ErrPrivateStorageBusy mientras haya una).
--
-- El barrido (Store.RecuperarEnviosColgados) las recupera cuando llevan en
-- 'sending' más que el plazo de la entrega, y el worker las cierra como un intento
-- fallido más (a la cola, o rebote si ya agotaron su plazo). No hace falta columna nueva: el
-- reclamo ya escribe updated_at y nada más toca una fila en 'sending' (todo lo
-- demás va guardado por state='queued'), así que updated_at ES el comienzo del
-- arriendo. Este índice es lo único que falta: las filas 'sent' no se borran
-- nunca, y sin él el barrido recorrería la tabla entera cada cinco minutos en
-- cada réplica. Es parcial y casi vacío: solo las filas en vuelo.
--
-- CONCURRENTLY, y por eso solo en su fichero, por lo mismo que la 0038: no
-- bloquear las escrituras de `outbound` mientras se construye. Si se corta a
-- medias, la receta es la de la 0038 (indisvalid → DROP INDEX CONCURRENTLY →
-- migrate force 44). Hasta que exista, el barrido funciona igual, más lento.
CREATE INDEX CONCURRENTLY IF NOT EXISTS outbound_sending_idx
    ON outbound (updated_at)
    WHERE state = 'sending';
