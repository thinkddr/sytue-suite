/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las zonas del encabezado y el pie de una hoja se leen y se escriben como en el núcleo, que es
 * quien las imprime: los casos son los de su testdata.
 */
import { expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { LOCALES } from '@sytue/i18n';
import { docsT } from '../src/i18n';
import {
  CAMPOS_ZONA,
  sanearEncabezado,
  textoDeZona,
  zonaDeTexto,
  type NombresCampo,
} from '../src/editor/sheets/encabezado';

interface Escrito {
  nota: string;
  texto: string;
  b?: boolean;
  i?: boolean;
  u?: boolean;
}
const v = JSON.parse(
  readFileSync(
    new URL('../../../../nucleo/formula/analisis/testdata/encabezado.json', import.meta.url),
    'utf8',
  ),
) as {
  nombres: string[];
  zonas: (Escrito & { crudo: string; sana: string })[];
  textos: (Escrito & { zona: string })[];
  sanear: { nota: string; v: unknown; sano: unknown }[];
  largo: { trozo: string; veces: number; largos: number[] };
};
const nombres = Object.fromEntries(
  CAMPOS_ZONA.map((c, i) => [c, v.nombres[i]!]),
) as unknown as NombresCampo;
const sana = (cruda: string): string => sanearEncabezado({ header: [cruda] })?.header?.[0] ?? '';
const texto = ({ texto, b = false, i = false, u = false }: Escrito) => ({ texto, b, i, u });

for (const c of v.zonas) {
  test(`zona: ${c.nota}`, () => {
    expect(sana(c.crudo)).toBe(c.sana);
    expect(sana(c.sana)).toBe(c.sana);
    const escrita = textoDeZona(c.sana, nombres);
    expect(escrita).toEqual(texto(c));
    expect(zonaDeTexto(escrita, nombres)).toBe(c.sana);
  });
}

for (const c of v.textos) {
  test(`texto: ${c.nota}`, () => {
    expect(zonaDeTexto(texto(c), nombres)).toBe(c.zona);
  });
}

for (const c of v.sanear) {
  test(`sanear: ${c.nota}`, () => {
    expect(sanearEncabezado(c.v)).toEqual(c.sano as never);
  });
}

test('las tres zonas juntas no pasan de lo que admite Excel', () => {
  const largo = v.largo.trozo.repeat(v.largo.veces);
  expect(sanearEncabezado({ header: [largo, largo, largo] })?.header?.map((z) => z.length)).toEqual(
    v.largo.largos,
  );
});

test('en cada idioma, los campos tienen nombres distintos y van y vuelven', () => {
  for (const l of LOCALES) {
    const t = docsT(l);
    const suyos: NombresCampo = {
      P: t('pdf.outline.pageLabel'),
      N: t('wordcount.pages'),
      D: t('valid.kind.date'),
      T: t('sheet.mask.time'),
      F: t('names.scope.book'),
      A: t('sheet.hf.sheet'),
    };
    const todos = CAMPOS_ZONA.map((c) => `&${c}`).join(' ');
    expect([l, zonaDeTexto(textoDeZona(todos, suyos), suyos)]).toEqual([l, todos]);
  }
});
