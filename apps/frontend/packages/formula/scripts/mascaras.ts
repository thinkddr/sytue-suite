/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Escribe lo que da cada máscara de formato, que es lo que tiene que dar el motor de Go
 * (`TestLasMascarasSonLasDeLaWeb`):
 *
 *   bun scripts/mascaras.ts
 *
 * Lo que dicen las máscaras de uso corriente está comprobado a mano en src/mascara.test.ts.
 */
import { conMascara, IDIOMAS, REGION_CANONICA, textoConMascara } from '../src/mascara.js';

const NUMEROS = [
  0,
  1,
  -1,
  0.5,
  -0.4,
  1.005,
  2.675,
  12,
  1234.5,
  -1234.567,
  0.999,
  9.995,
  0.285,
  1e21,
  1.5e-7,
  1 / 3,
  123456789,
  1234567.891,
  45306,
  45306.7545,
  45306.999999,
  60,
  0.75,
  1.5,
  -2.25,
  100,
  999999.5,
  3.14159,
];
const MASCARAS = [
  '0',
  '0.00',
  '#,##0',
  '#,##0.00',
  '#.##',
  '0.0##',
  '0.??',
  '???0',
  '.00',
  '00000',
  '0%',
  '0.0%',
  '0,',
  '0.0,,"M"',
  '#,##0_);(#,##0)',
  '#,##0.00 €',
  '[$€-C0A] #,##0.00',
  '¥#,##0',
  '000-00-0000',
  '(000) 000-0000',
  '0.00E+00',
  '##0.0E+0',
  '0E-0',
  '#.#E+#',
  '# ?/?',
  '# ??/??',
  '?/?',
  '# ?/8',
  '# ??/16',
  '0 #/#',
  '[Red]-0.0;[Blue]0.0',
  '[>=1000]0.0,"k";0',
  '[<0]"menos "0;[=0]"nada";0.0',
  '0;-0;"cero"',
  '0;;',
  '0;;;',
  ';;;',
  '0;-0;0;"<"@">"',
  '@',
  'General',
  'General "u."',
  '"n "General;[Color10]"-"General',
  '0 m',
  '0\\x',
  '"a""b"0',
  '00,000',
  '_-* #,##0.00\\ "€"_-;-* #,##0.00\\ "€"_-;_-* "-"??\\ "€"_-;_-@_-',
  'yyyy-mm-dd',
  'dd/mm/yyyy',
  'd/m/yy',
  'dd/mm/yyyy hh:mm',
  'h:mm',
  'hh:mm:ss',
  'h:mm AM/PM',
  'h:mm:ss a/p',
  'mm:ss',
  'mm:ss.0',
  'hh:mm:ss.000',
  '[h]:mm:ss',
  '[mm]:ss',
  '[ss]',
  '[hh]:mm',
  'mmm-yy',
  'mmmm yyyy',
  'mmmmm',
  'dddd',
  'ddd d',
  'dddd, d "de" mmmm "de" yyyy',
  '[$-409]mmmm d, yyyy',
  '[$-40C]dddd d mmmm',
  '[$-415]d mmmm',
  'yyyy-mm-dd\\Thh:mm:ss',
  'd.m.yyyy',
  '0 h',
  '',
  `0${'%'.repeat(160)}`,
  `0${','.repeat(200)}`,
];
const TEXTOS = ['hola', '', '12'];

const es = { decimal: ',', miles: '.', idioma: 'es' };
const casos: unknown[] = [];
const par = (x: { text: string; color?: string }): unknown[] =>
  x.color ? [x.text, x.color] : [x.text];
for (const m of MASCARAS) {
  casos.push({
    m,
    en: NUMEROS.map((n) => par(conMascara(m, n, REGION_CANONICA))),
    es: NUMEROS.map((n) => par(conMascara(m, n, es))),
    t: TEXTOS.map((t) => par(textoConMascara(m, t))),
  });
}
const idiomas: Record<string, string[]> = {};
for (const idioma of [...new Set(Object.values(IDIOMAS))].sort()) {
  idiomas[idioma] = Array.from(
    { length: 24 },
    (_x, i) => conMascara('ddd dddd d mmmm|[$]mmm|mmmmm', 45292 + i * 16, { ...es, idioma }).text,
  );
}
await Bun.write(
  new URL('../../../../nucleo/formula/testdata/mascaras.json', import.meta.url),
  `${JSON.stringify({ numeros: NUMEROS, textos: TEXTOS, casos, idiomas })}\n`,
);
