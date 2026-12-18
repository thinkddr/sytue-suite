-- SPDX-License-Identifier: Apache-2.0
-- Sin la vía de Sytue ID: la fuente solo la vuelve a soltar su dueña.
DROP FUNCTION IF EXISTS sytue_private_storage_release_departed(regclass,text,text,uuid,text,text,timestamptz,text[]);
