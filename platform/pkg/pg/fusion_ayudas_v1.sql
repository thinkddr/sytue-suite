-- SPDX-License-Identifier: Apache-2.0
-- Ayudas compartidas de los ganchos platform_merge_prepare (pg.WithFusionAyudasDDL).
-- Las escribe una sola vez la plataforma para que el recorte, el sufijo y cómo se
-- elige el «-n» sean los mismos en todos los servicios: copiadas, un arreglo en una
-- no llegaba a las otras.

-- El nombre de algo del origen que ya existe en el destino, con el origen detrás:
-- «general-acme», y «general-acme-2», «-3»… desde el segundo intento (n). `ancho`
-- recorta la base, nunca el sufijo, para no pasar del límite del campo (0, sin
-- límite); los guiones que el recorte deja al final se quitan. Un sufijo que no cabe
-- ni solo se devuelve entero: el UPDATE lo rechazará con su CHECK y la fusión se
-- parará diciendo por qué.
CREATE OR REPLACE FUNCTION sytue_fusion_nombre_con_origen(base text, origen text, n integer, ancho integer)
RETURNS text LANGUAGE sql IMMUTABLE AS $$
 SELECT rtrim(CASE WHEN ancho > 0 THEN left(base, greatest(1, ancho - length(s))) ELSE base END, '-') || s
 FROM (SELECT '-' || origen || CASE WHEN n > 1 THEN '-' || n ELSE '' END AS s) sufijo
$$;

-- El primer sytue_fusion_nombre_con_origen que nadie usa. `ocupado` es una consulta
-- que devuelve un booleano: $1 es el nombre candidato y $2 el `ambito` (origen,
-- destino y lo que haga falta para saber dónde tiene que ser único).
CREATE OR REPLACE FUNCTION sytue_fusion_nombre_libre(base text, origen text, ancho integer, ocupado text, ambito text[])
RETURNS text LANGUAGE plpgsql AS $$
DECLARE n integer := 1; nombre text; tomado boolean;
BEGIN
 LOOP
  nombre := sytue_fusion_nombre_con_origen(base, origen, n, ancho);
  EXECUTE ocupado INTO tomado USING nombre, ambito;
  EXIT WHEN NOT coalesce(tomado, false);
  n := n + 1;
 END LOOP;
 RETURN nombre;
END $$;

-- Descarta las filas del origen cuya clave ya tiene el destino, y dice cuántas. Es
-- para lo efímero o lo que vuelve a crearse solo (una presencia, una suscripción de
-- push, una marca de aviso ya enviado): vale la del destino. `columnas` es la clave
-- única sin `tenant`; vacía, la tabla tiene una fila por organización. Se compara con
-- `=`, como el índice único: dos NULL no son la misma clave.
CREATE OR REPLACE FUNCTION sytue_fusion_descartar_repetidas(tabla regclass, columnas text[], origen text, destino text)
RETURNS bigint LANGUAGE plpgsql AS $$
DECLARE igual text; n bigint;
BEGIN
 SELECT string_agg(format('d.%1$I = o.%1$I', c), ' AND ') INTO igual FROM unnest(columnas) c;
 EXECUTE format('DELETE FROM %1$s o USING %1$s d WHERE o.tenant = $1 AND d.tenant = $2 AND %2$s',
                tabla, coalesce(igual, 'true'))
 USING origen, destino;
 GET DIAGNOSTICS n = ROW_COUNT;
 RETURN n;
END $$;

-- Lo que cada persona tiene «por defecto» y el servicio crea solo (el calendario de
-- Calendar, la libreta de Contacts): cada colección viva del origen cuyo nombre ya
-- usa la misma persona en el destino se renombra con sytue_fusion_nombre_libre, su
-- nombre visible lo dice entre paréntesis, y deja de ser la de por defecto si el
-- destino ya tiene una. No se borra ni se junta nada. Cambia el segmento de la ruta
-- DAV, como con todo lo de una organización que desaparece. La tabla tiene que tener
-- id, owner_sub, name (único por persona sin mayúsculas), display_name, is_default,
-- ctag, updated_at y deleted_at. Devuelve {renombradas, sin_defecto}.
CREATE OR REPLACE FUNCTION sytue_fusion_apartar_colecciones(tabla regclass, origen text, destino text)
RETURNS integer[] LANGUAGE plpgsql AS $$
DECLARE r record; nombre text; renombradas integer := 0; sin_defecto integer;
BEGIN
 FOR r IN EXECUTE format(
   'SELECT o.id, o.owner_sub, o.name FROM %1$s o
     WHERE o.tenant = $1 AND o.deleted_at IS NULL
       AND EXISTS (SELECT 1 FROM %1$s d WHERE d.tenant = $2 AND d.owner_sub = o.owner_sub
                     AND d.deleted_at IS NULL AND lower(d.name) = lower(o.name))
     ORDER BY o.owner_sub, o.name', tabla) USING origen, destino
 LOOP
  nombre := sytue_fusion_nombre_libre(r.name, origen, 0, format(
    'SELECT EXISTS (SELECT 1 FROM %s c WHERE c.tenant = ANY ($2[1:2]) AND c.owner_sub = $2[3]
       AND c.deleted_at IS NULL AND lower(c.name) = lower($1))', tabla),
    ARRAY[origen, destino, r.owner_sub]);
  EXECUTE format(
   'UPDATE %s SET name = $1,
       display_name = CASE WHEN display_name = '''' THEN '''' ELSE display_name || '' ('' || $2 || '')'' END,
       ctag = gen_random_uuid(), updated_at = now()
     WHERE id = $3', tabla) USING nombre, origen, r.id;
  renombradas := renombradas + 1;
 END LOOP;
 EXECUTE format(
  'UPDATE %1$s o SET is_default = false, ctag = gen_random_uuid(), updated_at = now()
    WHERE o.tenant = $1 AND o.is_default AND o.deleted_at IS NULL
      AND EXISTS (SELECT 1 FROM %1$s d WHERE d.tenant = $2 AND d.owner_sub = o.owner_sub
                    AND d.is_default AND d.deleted_at IS NULL)', tabla) USING origen, destino;
 GET DIAGNOSTICS sin_defecto = ROW_COUNT;
 RETURN ARRAY[renombradas, sin_defecto];
END $$;
