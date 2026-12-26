/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Self-test de las ayudas PURAS de los campos de formulario rellenables:
 *  - buildFormFieldHtml: markup de cada tipo (FUENTE ÚNICA) con escape anti-XSS.
 *  - parseOptions: «a | b | c» → lista (recorta, sin vacíos ni duplicados).
 *  - coerceFieldValue: valida/normaliza un valor por tipo (casilla, desplegable, texto).
 *  - extractFormAnswers / answersToText: {nombre→valor} de un HTML con campos.
 * Los vectores de apps/fyne/editor/docus/rico/testdata/formularios.json los recorre
 * también la app nativa (rico/formularios_test.go): «Ver respuestas» lista lo mismo.
 * Sin DOM (bun corre sin navegador). Ejecutar:
 *   cd apps/frontend && bun test packages/office/test/formfields.test.ts
 */
import { expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import {
  answersToText,
  buildFormFieldHtml,
  coerceFieldValue,
  parseOptions,
} from '../src/editor/formfields';
import { extractFormAnswers } from '../src/editor/formfields-respuestas';
import type { FormAnswer, FormFieldType } from '../src/editor/formfields';

test('buildFormFieldHtml: markup por tipo', () => {
  expect(buildFormFieldHtml({ type: 'text', name: 'Nombre', placeholder: 'Tu nombre' })).toBe(
    '<span data-formfield="text" data-name="Nombre" data-placeholder="Tu nombre"></span>',
  );
  expect(buildFormFieldHtml({ type: 'checkbox', name: 'Acepto', checked: true })).toBe(
    '<span data-formfield="checkbox" contenteditable="false" data-name="Acepto" data-checked="1"></span>',
  );
  expect(buildFormFieldHtml({ type: 'select', name: 'Talla', options: ['S', 'M', 'L'] })).toBe(
    '<span data-formfield="select" contenteditable="false" data-name="Talla" ' +
      'data-options="S|M|L" data-value="" data-placeholder="Elegir…"></span>',
  );
});

test('buildFormFieldHtml: escapa nombre/placeholder/opciones (anti-XSS)', () => {
  const html = buildFormFieldHtml({
    type: 'select',
    name: 'R&D "x"',
    options: ['<b>a</b>', 'b" onmouseover="alert(1)'],
  });
  expect(html).toContain('data-name="R&amp;D &quot;x&quot;"');
  expect(html).toContain('data-options="&lt;b&gt;a&lt;/b&gt;|b&quot; onmouseover=&quot;alert(1)"');
  expect(html).not.toContain('<b>a</b>');
});

test('parseOptions: recorta, descarta vacíos y duplicados', () => {
  expect(parseOptions('a|b|c')).toEqual(['a', 'b', 'c']);
  expect(parseOptions(' rojo | verde |  | rojo | azul ')).toEqual(['rojo', 'verde', 'azul']);
  expect(parseOptions('')).toEqual([]);
});

test('coerceFieldValue: casilla afirmativa/negativa', () => {
  expect(coerceFieldValue('checkbox', 'sí')).toBe('1');
  expect(coerceFieldValue('checkbox', '1')).toBe('1');
  expect(coerceFieldValue('checkbox', 'X')).toBe('1');
  expect(coerceFieldValue('checkbox', 'no')).toBe('0');
  expect(coerceFieldValue('checkbox', '')).toBe('0');
});

test('coerceFieldValue: desplegable valida contra las opciones', () => {
  const opts = ['S', 'M', 'L'];
  expect(coerceFieldValue('select', 'M', opts)).toBe('M');
  expect(coerceFieldValue('select', '', opts)).toBe(''); // vaciar es válido
  expect(coerceFieldValue('select', 'XL', opts)).toBeNull(); // no está en la lista
});

test('coerceFieldValue: texto pasa tal cual', () => {
  expect(coerceFieldValue('text', 'hola mundo')).toBe('hola mundo');
});

test('extractFormAnswers: recolecta {nombre, tipo, valor} en orden', () => {
  const html =
    '<p>Nombre: <span data-formfield="text" data-name="Nombre" data-placeholder="Tu nombre">Ana</span></p>' +
    '<p>Acepto <span data-formfield="checkbox" contenteditable="false" data-name="Acepto" data-checked="1"></span></p>' +
    '<p>Sin marcar <span data-formfield="checkbox" contenteditable="false" data-name="Boletín" data-checked="0"></span></p>' +
    '<p>Talla <span data-value="M" data-formfield="select" contenteditable="false" data-name="Talla" data-options="S|M|L" data-placeholder="Elegir…"></span></p>';
  expect(extractFormAnswers(html)).toEqual([
    { name: 'Nombre', type: 'text', value: 'Ana' },
    { name: 'Acepto', type: 'checkbox', value: 'Sí' },
    { name: 'Boletín', type: 'checkbox', value: 'No' },
    { name: 'Talla', type: 'select', value: 'M' }, // atributos en otro orden: sigue funcionando
  ]);
});

test('extractFormAnswers: campo de texto vacío y desescape de nombre/valor', () => {
  const html =
    '<span data-formfield="text" data-name="R&amp;D" data-placeholder="x"><br></span>' +
    '<span data-formfield="text" data-name="Cita" data-placeholder="x">dijo &quot;hola&quot;</span>';
  expect(extractFormAnswers(html)).toEqual([
    { name: 'R&D', type: 'text', value: '' }, // <br> del contenteditable vacío no cuenta
    { name: 'Cita', type: 'text', value: 'dijo "hola"' },
  ]);
});

test('answersToText: «Nombre: valor» por línea', () => {
  const answers = extractFormAnswers(
    '<span data-formfield="text" data-name="Nombre" data-placeholder="x">Ana</span>' +
      '<span data-formfield="checkbox" data-name="Acepto" data-checked="1"></span>',
  );
  expect(answersToText(answers)).toBe('Nombre: Ana\nAcepto: Sí');
});

test('extractFormAnswers: parsea atributos con >, comillas simples y spans anidados', () => {
  expect(
    extractFormAnswers(
      "<span title='a > b' data-name='Nombre' data-formfield='text'>Ana <span><b>María</b></span> López</span>",
    ),
  ).toEqual([{ name: 'Nombre', type: 'text', value: 'Ana María López' }]);
});

test('extractFormAnswers: no reconstruye etiquetas a partir de marcado malformado', () => {
  expect(
    extractFormAnswers(
      '<span data-formfield="text" data-name="x"><<script>script>alert(1)</script>fin</span>',
    ),
  ).toEqual([{ name: 'x', type: 'text', value: '<fin' }]);
});

test('extractFormAnswers: ignora scripts, estilos, plantillas y campos en comentarios', () => {
  const fake = '<span data-formfield="text" data-name="falso">oculto</span>';
  expect(
    extractFormAnswers(
      `<!--${fake}--><script>${fake}</script><template>${fake}</template>` +
        '<span data-formfield="text" data-name="real">antes<script>alert(1)</script><style>body{}</style>después</span>',
    ),
  ).toEqual([{ name: 'real', type: 'text', value: 'antesdespués' }]);
});

test('extractFormAnswers: decodifica entidades de nombres y valores una sola vez', () => {
  expect(
    extractFormAnswers(
      '<span data-formfield="text" data-name="&#78;ombre">&amp;lt;script&amp;gt; &#x1f600; &lt;b&gt;</span>' +
        '<span data-formfield="select" data-name="Opción" data-value="&amp;lt; &quot;x&quot;"></span>',
    ),
  ).toEqual([
    { name: 'Nombre', type: 'text', value: '&lt;script&gt; 😀 <b>' },
    { name: 'Opción', type: 'select', value: '&lt; "x"' },
  ]);
});

test('extractFormAnswers: no confunde atributos prefijados con campos reales', () => {
  expect(extractFormAnswers('<span other-data-formfield="text" data-name="x">no</span>')).toEqual(
    [],
  );
});

// Los vectores COMPARTIDOS con Go (rico/formularios_test.go): las mismas opciones, los
// mismos valores validados y las mismas respuestas en la web y en Fyne.
const vectores = JSON.parse(
  readFileSync(
    new URL('../../../../fyne/editor/docus/rico/testdata/formularios.json', import.meta.url),
    'utf8',
  ),
) as {
  opciones: { crudo: string; opciones: string[] }[];
  valores: { tipo: FormFieldType; crudo: string; opciones?: string[]; valor: string | null }[];
  respuestas: { nombre: string; html: string; respuestas: FormAnswer[]; texto: string }[];
};

test('vectores compartidos con la app nativa', () => {
  expect(vectores.respuestas.length).toBeGreaterThanOrEqual(8);
  for (const { crudo, opciones } of vectores.opciones) {
    expect(parseOptions(crudo)).toEqual(opciones);
  }
  for (const { tipo, crudo, opciones, valor } of vectores.valores) {
    expect({ tipo, crudo, valor: coerceFieldValue(tipo, crudo, opciones) }).toEqual({
      tipo,
      crudo,
      valor,
    });
  }
  for (const { nombre, html, respuestas, texto } of vectores.respuestas) {
    const got = extractFormAnswers(html);
    expect({ nombre, got }).toEqual({ nombre, got: respuestas });
    expect({ nombre, texto: answersToText(got) }).toEqual({ nombre, texto });
  }
});

/** La declaración `prop` del bloque `selector { … }` de editor.css (la última que haya). */
function reglaCss(css: string, selector: string, prop: string): string | undefined {
  let valor: string | undefined;
  for (const m of css.matchAll(/([^{}]+)\{([^}]*)\}/g)) {
    const sels = m[1]!
      .replace(/\/\*[\s\S]*?\*\//g, '')
      .split(',')
      .map((s) => s.trim());
    if (!sels.includes(selector)) continue;
    const d = new RegExp(`(?:^|;|\\s)${prop}\\s*:\\s*([^;]+);`).exec(m[2]!);
    if (d) valor = d[1]!.trim();
  }
  return valor;
}

function contrasteSobreBlanco(hex: string): number {
  const v = parseInt(hex.slice(1), 16);
  const lin = (c: number): number => {
    const s = c / 255;
    return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
  };
  const l = 0.2126 * lin((v >> 16) & 255) + 0.7152 * lin((v >> 8) & 255) + 0.0722 * lin(v & 255);
  return 1.05 / (l + 0.05);
}

test('la ficha deja sitio a su aro y la casilla vacía se ve (como formularios.go)', () => {
  const css = readFileSync(new URL('../src/editor/editor.css', import.meta.url), 'utf8');
  // El aro del foco es un box-shadow de 2 px, que no ocupa sitio: el margen lo reserva,
  // con 0,15 em de aire, para que no tape el espacio entre la palabra y el campo.
  const aro = reglaCss(
    css,
    '.sytue-page[data-form-fill] [data-formfield]:focus-visible',
    'box-shadow',
  );
  expect(aro).toBe('0 0 0 2px var(--sytue-focus-ring)');
  expect(reglaCss(css, '.sytue-page [data-formfield]', 'margin')).toBe('0 calc(0.15em + 2px)');
  // La casilla no tiene texto que la anuncie: su borde pide 3:1 sobre el papel blanco.
  const borde = reglaCss(css, ".sytue-page [data-formfield='checkbox']", 'border-color') ?? '';
  expect(borde).toMatch(/^#[0-9a-f]{6}$/i);
  expect(contrasteSobreBlanco(borde)).toBeGreaterThanOrEqual(3);
  // Rellenando, el del `✓` (--sytue-primary-700), no el latón al 35 % (1,7:1).
  expect(
    reglaCss(css, ".sytue-page[data-form-fill] [data-formfield='checkbox']", 'border-color'),
  ).toBe('var(--sytue-primary-700)');
});
