-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- TROZOS DE UNA SUBIDA QUE NUNCA LLEGÓ A CITARSE.
--
-- Un trozo subido con PUT /cipher/blobs/{product}/{id} entra en cipher_blobs y
-- descuenta cuota antes de que ningún manifiesto ni commit de la bóveda lo cite. Si
-- la subida se corta, se cancela o se abandona antes de publicarse, el objeto y su
-- cuota se quedaban para siempre.
--
--  * sin_citar_desde anota cuándo se subió un trozo pendiente de cita. NULL indica
--    que ya está citado (o que lo subió un cliente anterior que no separa la cita):
--    el barrido no lo toca nunca, así ninguna app ya publicada pierde nada.
--  * Al publicar el registro que lo cita (POST /pq-vault/{product}/records con
--    `blobs`), en la misma transacción se limpia la marca (`sin_citar_desde = NULL`),
--    y si algún trozo ya se barrió la publicación se rechaza entera.
--  * El índice parcial acota el barrido (store.BarrerCifradosSinCitar): sin trozos
--    pendientes no recorre cipher_blobs.
ALTER TABLE cipher_blobs
    ADD COLUMN sin_citar_desde timestamptz;

CREATE INDEX cipher_blobs_sin_citar ON cipher_blobs (sin_citar_desde, tenant, owner_sub, product, id)
    WHERE sin_citar_desde IS NOT NULL AND deleted_at IS NULL;
