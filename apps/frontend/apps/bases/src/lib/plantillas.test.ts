/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las plantillas salen del catálogo, con varios textos por clave: que ningún idioma se deje
 * uno por el camino, que nada quede sin nombre y que lo que se citan exista.
 */
import type { BasesClient, BasesField, BasesNewField } from '@sytue/api-clients/bases';
import { LOCALES } from '@sytue/i18n';
import { expect, test } from 'bun:test';
import { useT } from '../i18n/index.js';
import { crearPlantilla, plantilla, PLANTILLAS } from './plantillas.js';

test('cada plantilla es una base completa en los veintiséis idiomas', () => {
  expect(LOCALES.length).toBe(26);
  for (const idioma of LOCALES) {
    const t = useT(idioma);
    for (const cual of PLANTILLAS) {
      const tablas = plantilla(cual, t);
      const vistas = new Set<string>();
      for (const { tabla } of tablas) {
        const donde = `${idioma} ${cual} ${tabla.name}`;
        expect(tabla.name, donde).toBeTruthy();
        const nombres = tabla.fields.map((c) => c.name);
        expect(
          nombres.every((n) => !!n?.trim() && n.length <= 120),
          donde,
        ).toBe(true);
        // Dos campos con el mismo nombre no se distinguirían en la rejilla.
        expect(new Set(nombres.map((n) => n.toLowerCase())).size, donde).toBe(nombres.length);
        for (const c of tabla.fields) {
          if (c.kind === 'select') expect(new Set(c.choices).size, donde).toBe(3);
          // Un enlace apunta a una tabla que ya está creada cuando le toca.
          if (c.kind === 'link') expect(vistas.has(c.link_table_id!), donde).toBe(true);
        }
        vistas.add(tabla.id);
      }
    }
  }
});

test('al crearla, los enlaces y las fórmulas llevan los ids de verdad', async () => {
  const creados: { tabla: string; campo: BasesNewField }[] = [];
  let n = 0;
  const cli = {
    createTable: async (_: string, name: string) => ({ id: `T-${name}`, name }),
    createField: async (tabla: string, campo: BasesNewField) => {
      creados.push({ tabla, campo });
      return { ...campo, id: `C${++n}` } as BasesField;
    },
    setFieldDefault: async () => undefined,
    createView: async () => undefined,
  } as unknown as BasesClient;
  await crearPlantilla(cli, 'b', 'inventario', useT('es'));
  const por = (nombre: string) => creados.findIndex((c) => c.campo.name === nombre);
  expect(creados[por('Proveedor')]).toMatchObject({
    tabla: 'T-Artículos',
    campo: { kind: 'link', link_table_id: 'T-Proveedores' },
  });
  expect(creados[por('Valor')]!.campo.formula).toBe(
    `{C${por('Existencias') + 1}} * {C${por('Precio unitario') + 1}}`,
  );
});
