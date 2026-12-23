-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos

-- Una firma preparada dentro de un campo cuyo /SV pide sello de tiempo
-- (ISO 32000-2 §12.7.5.5) no se completa sin él: ni con «seguir sin sello» tras una
-- caída de la autoridad. Lo que se preparó vive en esta fila y no en el cliente,
-- así que el requisito también.
--
-- Solo añade, con valor por defecto: el binario anterior sigue insertando sin la
-- columna mientras convivan los dos.
ALTER TABLE pdf_firmas_preparadas ADD COLUMN exige_sello boolean NOT NULL DEFAULT false;
