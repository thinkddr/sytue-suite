/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Copiar una tabla —sus campos, valores por defecto, fórmulas, vistas y, si se pide, sus
 * registros— en otra nueva de la misma base. El servicio no tiene esa operación: se crea
 * pieza a pieza, así que NO es atómico y un fallo a medias deja una tabla incompleta. Por
 * eso el error (`CopiaAMedias`) lleva la tabla que ha quedado: quien llama lo dice.
 *
 * Una fórmula cita los campos por id (`{id}`, o `{enlace.campo}` a través de un enlace) y
 * una vista también: al copiarlos hay que ponerles los ids nuevos, o la copia calcularía
 * con los campos de la original. Las plantillas de base usan lo mismo con tablas escritas
 * a mano (`plantillas.ts`). Fyne: `apps/fyne/apps/bases/copiar.go`.
 */
import type {
  BasesClient,
  BasesField,
  BasesNewField,
  BasesRecord,
  BasesTable,
  BasesValue,
  BasesView,
  BasesViewConfig,
} from '@sytue/api-clients/bases';
import { esOpcionRetirada } from './esquema.js';
import { reintentar } from './lote.js';

/** De los ids viejos (tablas, campos, registros) a los nuevos. */
export type MapaDeIds = Map<string, string>;

/** La copia se quedó a medias: `tabla` existe y le falta algo. */
export class CopiaAMedias extends Error {
  readonly tabla: BasesTable;
  readonly causa: unknown;
  constructor(tabla: BasesTable, causa: unknown) {
    super('copia a medias');
    this.tabla = tabla;
    this.causa = causa;
  }
}

/** Los ids que cita una fórmula, sin mirar lo que va entre comillas. */
function citas(formula: string): string[] {
  return formula
    .split('"')
    .filter((_, i) => i % 2 === 0)
    .flatMap((trozo) => Array.from(trozo.matchAll(/\{([^}]*)\}/g), (m) => m[1]!.split('.')))
    .flat();
}

/** Una fórmula con los ids nuevos. Lo que no está en el mapa (el campo de otra tabla) se queda. */
export function reasignarFormula(formula: string, ids: MapaDeIds): string {
  return formula
    .split('"')
    .map((trozo, i) =>
      i % 2 === 0
        ? trozo.replace(
            /\{([^}]*)\}/g,
            (_, dentro: string) =>
              `{${dentro
                .split('.')
                .map((id) => ids.get(id) ?? id)
                .join('.')}}`,
          )
        : trozo,
    )
    .join('"');
}

/** La configuración de una vista con los ids nuevos. */
export function reasignarConfig(cfg: BasesViewConfig, ids: MapaDeIds): BasesViewConfig {
  const nuevo = (id: string): string => ids.get(id) ?? id;
  return {
    ...(cfg.filters ? { filters: cfg.filters.map((f) => ({ ...f, field: nuevo(f.field) })) } : {}),
    ...(cfg.sort ? { sort: cfg.sort.map((o) => ({ ...o, field: nuevo(o.field) })) } : {}),
    ...(cfg.group_by ? { group_by: nuevo(cfg.group_by) } : {}),
    ...(cfg.fields ? { fields: cfg.fields.map(nuevo) } : {}),
    ...(cfg.required ? { required: cfg.required.map(nuevo) } : {}),
  };
}

/**
 * En qué orden se crean los campos: primero los que se escriben y después cada fórmula tras
 * las que cita, porque el servicio no admite una que nombre un campo que aún no existe.
 */
export function ordenDeCreacion(campos: readonly BasesField[]): BasesField[] {
  const out = campos.filter((c) => c.kind !== 'formula');
  let quedan = campos.filter((c) => c.kind === 'formula');
  while (quedan.length > 0) {
    const ids = new Set(quedan.map((c) => c.id));
    const listas = quedan.filter((c) => !citas(c.formula ?? '').some((id) => ids.has(id)));
    // Un ciclo no lo admite el servicio; si llegara, se crean como están y él dirá.
    const tanda = listas.length > 0 ? listas : quedan;
    out.push(...tanda);
    quedan = quedan.filter((c) => !tanda.includes(c));
  }
  return out;
}

function campoNuevo(c: BasesField, ids: MapaDeIds): BasesNewField {
  return {
    name: c.name,
    kind: c.kind,
    ...(c.choices ? { choices: c.choices } : {}),
    ...(c.link_table_id ? { link_table_id: ids.get(c.link_table_id) ?? c.link_table_id } : {}),
    ...(c.formula ? { formula: reasignarFormula(c.formula, ids) } : {}),
    ...(c.result ? { result: c.result } : {}),
    ...(c.currency ? { currency: c.currency } : {}),
  };
}

/**
 * Crea en la base una tabla `nombre` con los campos y las vistas de `origen`, y apunta en
 * `ids` los ids nuevos. Lanza `CopiaAMedias` si falla con la tabla ya creada.
 */
export async function copiarEsquema(
  cli: BasesClient,
  baseId: string,
  nombre: string,
  origen: Pick<BasesTable, 'id' | 'fields'>,
  vistas: readonly Pick<BasesView, 'name' | 'kind' | 'config'>[],
  ids: MapaDeIds,
): Promise<BasesTable> {
  const tabla = await reintentar(() => cli.createTable(baseId, nombre));
  ids.set(origen.id, tabla.id);
  try {
    const orden = ordenDeCreacion(origen.fields);
    for (const c of orden) {
      const nuevo = await reintentar(() => cli.createField(tabla.id, campoNuevo(c, ids)));
      ids.set(c.id, nuevo.id);
      const defecto = c.default ?? null;
      if (defecto !== null) await reintentar(() => cli.setFieldDefault(nuevo.id, defecto));
    }
    if (orden.some((c, i) => c !== origen.fields[i]))
      await cli.reorderFields(
        tabla.id,
        origen.fields.map((c) => ids.get(c.id)!),
      );
    for (const v of vistas)
      await reintentar(() =>
        cli.createView(tabla.id, {
          name: v.name,
          kind: v.kind,
          config: reasignarConfig(v.config, ids),
        }),
      );
  } catch (e) {
    throw new CopiaAMedias(tabla, e);
  }
  return tabla;
}

/**
 * Lo que se escribe para copiar un registro. Las fórmulas se calculan solas y los adjuntos
 * no se copian. Un valor que ya no es opción de su campo no lo admite el servicio en un
 * alta: se deja fuera y se cuenta, en vez de perder el registro entero. Los enlaces a la
 * propia tabla van aparte (`propios`): su destino puede no estar copiado todavía.
 */
export function copiaDeRegistro(
  campos: readonly BasesField[],
  r: BasesRecord,
  ids: MapaDeIds,
): {
  datos: Record<string, BasesValue>;
  enlaces: Record<string, string[]>;
  propios: Record<string, string[]>;
  retirados: number;
} {
  const out = {
    datos: {} as Record<string, BasesValue>,
    enlaces: {} as Record<string, string[]>,
    propios: {} as Record<string, string[]>,
    retirados: 0,
  };
  for (const c of campos) {
    const id = ids.get(c.id);
    if (!id || c.kind === 'formula' || c.kind === 'attachment') continue;
    if (c.kind === 'link') {
      const destinos = r.links[c.id] ?? [];
      if (destinos.length > 0)
        (c.link_table_id === c.table_id ? out.propios : out.enlaces)[id] = destinos;
      continue;
    }
    let v = r.data[c.id] ?? null;
    if (Array.isArray(v)) {
      const validos = v.filter((x) => !esOpcionRetirada(c, x));
      out.retirados += v.length - validos.length;
      v = validos.length > 0 ? validos : null;
    } else if (typeof v === 'string' && c.kind === 'select' && esOpcionRetirada(c, v)) {
      out.retirados++;
      v = null;
    }
    // Vacío en un campo con valor por defecto viaja como `null`: sin él, el servicio
    // pondría el defecto y la copia tendría un valor que el original no tiene.
    if (v !== null || (c.default ?? null) !== null) out.datos[id] = v;
  }
  return out;
}
