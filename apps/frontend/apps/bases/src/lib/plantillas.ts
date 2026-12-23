/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las plantillas de «Crear base»: unas tablas ya enlazadas, con sus campos y sus vistas,
 * para no empezar de cero. Los nombres salen del catálogo en el idioma de quien la crea y
 * después son suyos: nada ata la base a la plantilla. Van escritas como tablas normales
 * con ids inventados, y `copiarEsquema` las crea y les pone los de verdad. Fyne crea las
 * mismas (`apps/fyne/apps/bases/plantillas.go`): `testdata/mejoras.json` las compara.
 */
import type {
  BasesClient,
  BasesField,
  BasesTable,
  BasesViewConfig,
  BasesViewKind,
} from '@sytue/api-clients/bases';
import type { BasesMessageKey, T } from '../i18n/index.js';
import { copiarEsquema, type MapaDeIds } from './copiar.js';

export const PLANTILLAS = ['clientes', 'inventario', 'proyectos'] as const;
export type Plantilla = (typeof PLANTILLAS)[number];

export interface TablaDePlantilla {
  tabla: Pick<BasesTable, 'id' | 'name' | 'fields'>;
  vistas: { name: string; kind: BasesViewKind; config: BasesViewConfig }[];
}

/** El rótulo de cada plantilla en el desplegable. */
export const ROTULO_DE_PLANTILLA: Record<Plantilla, BasesMessageKey> = {
  clientes: 'template.customers',
  inventario: 'template.stock',
  proyectos: 'template.projects',
};

/**
 * Los textos de una clave que son varios, separados por «|» (los campos de una tabla, las
 * opciones de un campo): una clave por palabra serían cuarenta más en 26 idiomas. Que cada
 * idioma traiga los mismos lo comprueba `plantillas.test.ts`.
 */
const lista = (t: T, k: BasesMessageKey): string[] => t(k).split('|');

type Resto = Partial<Omit<BasesField, 'id' | 'table_id' | 'name' | 'position'>>;

function tabla(
  id: string,
  nombres: string[],
  campos: Resto[],
  vistas: TablaDePlantilla['vistas'] = [],
): TablaDePlantilla {
  const [name, ...rotulos] = nombres;
  return {
    tabla: {
      id,
      name: name!,
      fields: campos.map((c, i) => ({
        kind: 'text',
        ...c,
        id: `${id}${i}`,
        table_id: id,
        name: rotulos[i]!,
        position: i,
      })),
    },
    vistas,
  };
}

export function plantilla(cual: Plantilla, t: T): TablaDePlantilla[] {
  const tablero = (campo: string): TablaDePlantilla['vistas'][number] => ({
    name: t('view.kind.kanban'),
    kind: 'kanban',
    config: { group_by: campo },
  });
  switch (cual) {
    case 'clientes':
      return [
        tabla('c', lista(t, 'template.customers.table'), [
          {},
          { kind: 'email' },
          { kind: 'phone' },
          { kind: 'select', choices: lista(t, 'template.customers.status') },
          {},
        ]),
        tabla(
          'p',
          lista(t, 'template.orders.table'),
          [
            {},
            { kind: 'link', link_table_id: 'c' },
            { kind: 'date', default: 'today' },
            { kind: 'currency', currency: 'EUR' },
            { kind: 'select', choices: lista(t, 'template.orders.status') },
          ],
          [tablero('p4')],
        ),
      ];
    case 'inventario':
      return [
        tabla('s', lista(t, 'template.suppliers.table'), [
          {},
          { kind: 'email' },
          { kind: 'phone' },
        ]),
        tabla('a', lista(t, 'template.items.table'), [
          {},
          { kind: 'link', link_table_id: 's' },
          { kind: 'number' },
          { kind: 'number' },
          { kind: 'currency', currency: 'EUR' },
          { kind: 'formula', formula: '{a2} * {a4}', result: 'number' },
        ]),
      ];
    case 'proyectos':
      return [
        tabla('r', lista(t, 'template.projects.table'), [
          {},
          { kind: 'select', choices: lista(t, 'template.projects.status') },
          { kind: 'date' },
        ]),
        tabla(
          'k',
          lista(t, 'template.tasks.table'),
          [
            {},
            { kind: 'link', link_table_id: 'r' },
            { kind: 'select', choices: lista(t, 'template.tasks.status') },
            { kind: 'date' },
            {},
          ],
          [tablero('k2')],
        ),
      ];
  }
}

/** Crea en la base recién creada las tablas de una plantilla, en orden: las enlazadas primero. */
export async function crearPlantilla(
  cli: BasesClient,
  baseId: string,
  cual: Plantilla,
  t: T,
): Promise<void> {
  const ids: MapaDeIds = new Map();
  for (const x of plantilla(cual, t))
    await copiarEsquema(cli, baseId, x.tabla.name, x.tabla, x.vistas, ids);
}
