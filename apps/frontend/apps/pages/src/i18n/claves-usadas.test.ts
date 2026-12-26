/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * NINGUNA CLAVE DEL CATÁLOGO SIN USAR, como www y la consola (@sytue/i18n/claves-usadas):
 * Sytue Web se traduce a 26 idiomas, y una clave que nadie pide se traduciría 26 veces
 * para nada. Las dinámicas van en `DINAMICAS` con las claves EXACTAS que producen.
 */
import { join } from 'node:path';
import { expect, test } from 'bun:test';
import { clavesSinUsar, codigoDe, plantillasDinamicas } from '@sytue/i18n/claves-usadas';
import { CODIGOS_AVISO } from '../editor/componentes/ListaAvisos.js';
import { CATEGORIAS_SECCION } from '../editor/paneles/BibliotecaSecciones.js';
import { PALETAS } from '../editor/paneles/SelectorTema.js';
import { SECCIONES } from '../components/Nav.js';
import { CATEGORIAS } from '../lib/galeria.js';
import { ALERGENOS_UE } from '../tienda/tipos.js';
import { en } from './messages/en.js';

const codigo = codigoDe(join(import.meta.dir, '..'));

const TIPOS_CAMPO = Object.keys(en).filter((k) => k.startsWith('editor.fields.kind.'));

const DINAMICAS: Record<string, readonly string[]> = {
  'nav.${s.clave}': SECCIONES.map((s) => `nav.${s.clave}`),
  // `otras` es la de las plantillas sin categoría (`p.category || 'otras'`).
  'new.cat.${c}': [...CATEGORIAS, 'otras'].map((c) => `new.cat.${c}`),
  'store.allergen.${id}': ALERGENOS_UE.map((id) => `store.allergen.${id}`),
  'editor.fields.${k}': ['editor.fields.success', 'editor.fields.consent'],
  'editor.fields.kind.${c.kind}': TIPOS_CAMPO,
  'editor.fields.kind.${k}': TIPOS_CAMPO,
  'editor.link.legal.${l}': ['notice', 'privacy', 'cookies', 'terms', 'withdrawal'].map(
    (l) => `editor.link.legal.${l}`,
  ),
  'editor.rich.${marca}': ['bold', 'italic', 'underline'].map((m) => `editor.rich.${m}`),
  'editor.sections.kind.${clave}': CATEGORIAS_SECCION.map((c) => `editor.sections.kind.${c}`),
  'editor.text.align.${a}': ['start', 'center', 'end', 'justify'].map(
    (a) => `editor.text.align.${a}`,
  ),
  'editor.text.weight.${p}': [400, 500, 600, 700, 800].map((p) => `editor.text.weight.${p}`),
  'editor.theme.font.${k}': ['editor.theme.font.heading', 'editor.theme.font.body'],
  'editor.theme.palette.${p.id}': PALETAS.map((p) => `editor.theme.palette.${p}`),
  'editor.warn.code.${a.codigo}': CODIGOS_AVISO.map((c) => `editor.warn.code.${c}`),
};

test('toda plantilla dinámica del código está en DINAMICAS, y ninguna de más', () => {
  expect(plantillasDinamicas(codigo)).toEqual(
    Object.keys(DINAMICAS).sort((a, b) => a.localeCompare(b)),
  );
});

test('toda clave que produce una plantilla dinámica existe en el catálogo', () => {
  expect(
    Object.values(DINAMICAS)
      .flat()
      .filter((k) => !(k in en)),
  ).toEqual([]);
});

test('ninguna clave del catálogo se queda sin usar', () => {
  expect(clavesSinUsar(Object.keys(en), codigo, DINAMICAS)).toEqual([]);
});
