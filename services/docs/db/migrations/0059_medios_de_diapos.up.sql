-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- La narración de una presentación es un MEDIO del documento: el audio va a Object Storage
-- (docs/<id>/media/<huella>) y su fila aquí, con las exportaciones, para que se borre con el
-- documento y siga sus mismas reglas. Solo se ENSANCHA la lista de formatos.
ALTER TYPE blob_format ADD VALUE IF NOT EXISTS 'media';
