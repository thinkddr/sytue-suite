/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las formas prediseñadas que no son las once de siempre: flechas de bloque, ecuación, diagrama
 * de flujo, estrellas, llamadas… Cada una se llama como en los ficheros de Office (`prstGeom`),
 * así va y vuelve de `.pptx` y `.xlsx` sin tabla de por medio, y lleva aquí su geometría.
 *
 * El trazado va en proporciones de la caja: `.25` es un cuarto del ancho (o del alto) y
 * `1-.25`, el borde menos un cuarto del lado MENOR, que es como crecen las esquinas y las
 * puntas para no deformarse. Órdenes: M, L, C y Z son las de SVG; X e Y son un cuarto de
 * elipse que sale en horizontal o en vertical. `d` se rellena y se perfila; `l`, solo se
 * perfila. Un hueco se recorre al revés que su contorno. `p` es lo que mide de ancho por cada
 * alto al ponerla de un clic; la que no lo dice toma la caja del editor.
 *
 * Las que se retocan con los tiradores amarillos llevan en su sitio la letra del ajuste, que son los
 * `adj` de Office en su orden: `a` es una proporción de la caja y `A`, del lado menor; `.5a`, la
 * mitad, y `aB`, el producto. `aj` dice cuánto valen de fábrica, en cienmilésimas, y hasta dónde
 * llegan (`X` e `Y` son el ancho y el alto en lados menores); `t`, dónde está el tirador del ajuste
 * `n`. La retocada se llama `roundRect:30000`. `da` es la geometría de una de las once ya retocada.
 *
 * `apps/nucleo/office/escena/formas.json` es la copia que lee Go: la escribe
 * `SYTUE_ACTUALIZAR=1 bun test src/catalogo.test.ts` y la misma prueba vigila que no se separen.
 */
export const GRUPOS_FORMA = [
  'lines',
  'rects',
  'basic',
  'arrows',
  'math',
  'flow',
  'stars',
  'callouts',
] as const;
export type GrupoForma = (typeof GRUPOS_FORMA)[number];

export interface Ajustable {
  aj?: readonly { v: number; max: string }[];
  t?: readonly { n: number; x: string; y: string }[];
}

/** Las once de siempre: su geometría está en `formas.ts` y en cada editor. */
export const FORMAS_BASE = [
  { id: 'line', grupo: 'lines' },
  { id: 'arrow', grupo: 'lines' },
  { id: 'rect', grupo: 'rects' },
  { id: 'ellipse', grupo: 'basic' },
  {
    id: 'triangle',
    grupo: 'basic',
    da: 'M a 0 L 1 1 L 0 1 Z',
    aj: [{ v: 50000, max: '1' }],
    t: [{ n: 0, x: 'a', y: '0' }],
  },
  { id: 'diamond', grupo: 'basic' },
  { id: 'pentagon', grupo: 'basic' },
  { id: 'hexagon', grupo: 'basic' },
  { id: 'cylinder', grupo: 'basic' },
  { id: 'star', grupo: 'stars' },
  { id: 'callout', grupo: 'callouts' },
] as const satisfies readonly ({ id: string; grupo: GrupoForma; da?: string } & Ajustable)[];

export const FORMAS_CATALOGO = [
  {
    id: 'roundRect',
    grupo: 'rects',
    d: 'M 0+A 0 L 1-A 0 X 1 0+A L 1 1-A Y 1-A 1 L 0+A 1 X 0 1-A L 0 0+A Y 0+A 0 Z',
    l: '',
    aj: [{ v: 16667, max: '.5' }],
    t: [{ n: 0, x: '0+A', y: '0' }],
  },
  {
    id: 'snip1Rect',
    grupo: 'rects',
    d: 'M 0 0 L 1-A 0 L 1 0+A L 1 1 L 0 1 Z',
    l: '',
    aj: [{ v: 16667, max: '.5' }],
    t: [{ n: 0, x: '1-A', y: '0' }],
  },
  { id: 'rtTriangle', grupo: 'basic', d: 'M 0 0 L 1 1 L 0 1 Z', l: '' },
  {
    id: 'parallelogram',
    grupo: 'basic',
    d: 'M 0+A 0 L 1 0 L 1-A 1 L 0 1 Z',
    l: '',
    aj: [{ v: 25000, max: 'X' }],
    t: [{ n: 0, x: '0+A', y: '0' }],
  },
  {
    id: 'trapezoid',
    grupo: 'basic',
    d: 'M 0+A 0 L 1-A 0 L 1 1 L 0 1 Z',
    l: '',
    aj: [{ v: 25000, max: '.5X' }],
    t: [{ n: 0, x: '0+A', y: '0' }],
  },
  {
    id: 'octagon',
    grupo: 'basic',
    p: 1,
    d: 'M 0+A 0 L 1-A 0 L 1 0+A L 1 1-A L 1-A 1 L 0+A 1 L 0 1-A L 0 0+A Z',
    l: '',
    aj: [{ v: 29289, max: '.5' }],
    t: [{ n: 0, x: '0+A', y: '0' }],
  },
  {
    id: 'plus',
    grupo: 'basic',
    p: 1,
    d: 'M 0+A 0 L 1-A 0 L 1-A 0+A L 1 0+A L 1 1-A L 1-A 1-A L 1-A 1 L 0+A 1 L 0+A 1-A L 0 1-A L 0 0+A L 0+A 0+A Z',
    l: '',
    aj: [{ v: 25000, max: '.5' }],
    t: [{ n: 0, x: '0+A', y: '0' }],
  },
  {
    id: 'frame',
    grupo: 'basic',
    d: 'M 0 0 L 1 0 L 1 1 L 0 1 Z M 0+A 0+A L 0+A 1-A L 1-A 1-A L 1-A 0+A Z',
    l: '',
    aj: [{ v: 12500, max: '.5' }],
    t: [{ n: 0, x: '0+A', y: '0' }],
  },
  {
    id: 'donut',
    grupo: 'basic',
    p: 1,
    d: 'M 0 .5 Y .5 0 X 1 .5 Y .5 1 X 0 .5 Z M 0+A .5 Y .5 1-A X 1-A .5 Y .5 0+A X 0+A .5 Z',
    l: '',
    aj: [{ v: 25000, max: '.5' }],
    t: [{ n: 0, x: '0+A', y: '.5' }],
  },
  {
    id: 'cube',
    grupo: 'basic',
    p: 1,
    d: 'M 0 0+A L 0+A 0 L 1 0 L 1 1-A L 1-A 1 L 0 1 Z',
    l: 'M 0 0+A L 1-A 0+A L 1 0 M 1-A 0+A L 1-A 1',
    aj: [{ v: 25000, max: '1' }],
    t: [{ n: 0, x: '0', y: '0+A' }],
  },
  {
    id: 'foldedCorner',
    grupo: 'basic',
    p: 1,
    d: 'M 0 0 L 1 0 L 1 1-A L 1-A 1 L 0 1 Z',
    l: 'M 1-A 1 L 1-.8A 1-.8A L 1 1-A',
    aj: [{ v: 16667, max: '.5' }],
    t: [{ n: 0, x: '1-A', y: '1' }],
  },
  {
    id: 'heart',
    grupo: 'basic',
    p: 1,
    d: 'M .5 .25 C .4 0 0 0 0 .3 C 0 .6 .3 .8 .5 1 C .7 .8 1 .6 1 .3 C 1 0 .6 0 .5 .25 Z',
    l: '',
  },
  {
    id: 'lightningBolt',
    grupo: 'basic',
    p: 1,
    d: 'M .4 0 L .62 .28 L .52 .33 L .78 .56 L .68 .6 L 1 1 L .46 .69 L .57 .64 L .23 .45 L .36 .39 L 0 .18 Z',
    l: '',
  },
  {
    id: 'sun',
    grupo: 'basic',
    p: 1,
    d: 'M .21 .5 Y .5 .21 X .79 .5 Y .5 .79 X .21 .5 Z M 1 .5 L .8461 .5992 L .8461 .4008 Z M .8536 .8536 L .6745 .8149 L .8149 .6745 Z M .5 1 L .4008 .8461 L .5992 .8461 Z M .1464 .8536 L .1851 .6745 L .3255 .8149 Z M 0 .5 L .1539 .4008 L .1539 .5992 Z M .1464 .1464 L .3255 .1851 L .1851 .3255 Z M .5 0 L .5992 .1539 L .4008 .1539 Z M .8536 .1464 L .8149 .3255 L .6745 .1851 Z',
    l: '',
  },
  {
    id: 'moon',
    grupo: 'basic',
    p: 0.5,
    d: 'M 1 0 X 0 .5 Y 1 1 C .72 .87 .5 .72 .5 .5 C .5 .28 .72 .13 1 0 Z',
    l: '',
  },
  {
    id: 'cloud',
    grupo: 'basic',
    d: 'M .1104 .3691 C -.0404 .2812 .156 -.0113 .2889 .1033 C .2631 -.0102 .5358 -.044 .5368 .0726 C .5512 -.0455 .8239 .022 .7847 .1339 C .9117 .0486 1.0644 .3522 .9236 .41 C 1.0505 .4141 1.0069 .729 .8839 .6963 C .9831 .7893 .7649 .9918 .6856 .8803 C .7173 1.0071 .4118 1.0521 .4079 .9212 C .3608 1.0552 .088 .9202 .1599 .7985 C .0662 .865 -.0538 .64 .0509 .594 C -.0503 .5777 .0152 .3302 .1104 .3691 Z',
    l: '',
  },
  {
    id: 'smileyFace',
    grupo: 'basic',
    p: 1,
    d: 'M 0 .5 Y .5 0 X 1 .5 Y .5 1 X 0 .5 Z',
    l: 'M .305 .37 Y .35 .315 X .395 .37 Y .35 .425 X .305 .37 Z M .605 .37 Y .65 .315 X .695 .37 Y .65 .425 X .605 .37 Z M .23 .68 C .35 .85 .65 .85 .77 .68',
  },
  {
    id: 'noSmoking',
    grupo: 'basic',
    p: 1,
    d: 'M 0 .5 Y .5 0 X 1 .5 Y .5 1 X 0 .5 Z M .7771 .6445 C .8402 .5235 .8175 .3755 .721 .279 C .6245 .1825 .4765 .1598 .3555 .2229 Z M .2229 .3555 C .1598 .4765 .1825 .6245 .279 .721 C .3755 .8175 .5235 .8402 .6445 .7771 Z',
    l: '',
  },
  {
    id: 'bracketPair',
    grupo: 'basic',
    d: '',
    l: 'M 0+A 0 X 0 0+A L 0 1-A Y 0+A 1 M 1-A 0 X 1 0+A L 1 1-A Y 1-A 1',
    aj: [{ v: 16667, max: '.5' }],
    t: [{ n: 0, x: '0', y: '0+A' }],
  },
  {
    id: 'bracePair',
    grupo: 'basic',
    d: '',
    l: 'M 0+2A 0 X 0+A 0+A L 0+A .5-A Y 0 .5 X 0+A .5+A L 0+A 1-A Y 0+2A 1 M 1-2A 0 X 1-A 0+A L 1-A .5-A Y 1 .5 X 1-A .5+A L 1-A 1-A Y 1-2A 1',
    aj: [{ v: 8333, max: '.25' }],
    t: [{ n: 0, x: '0', y: '0+A' }],
  },
  {
    id: 'rightArrow',
    grupo: 'arrows',
    p: 2,
    d: 'M 0 .5-.5a L 1-B .5-.5a L 1-B 0 L 1 .5 L 1-B 1 L 1-B .5+.5a L 0 .5+.5a Z',
    l: '',
    aj: [
      { v: 50000, max: '1' },
      { v: 50000, max: 'X' },
    ],
    t: [
      { n: 0, x: '0', y: '.5-.5a' },
      { n: 1, x: '1-B', y: '0' },
    ],
  },
  {
    id: 'leftArrow',
    grupo: 'arrows',
    p: 2,
    d: 'M 1 .5-.5a L 0+B .5-.5a L 0+B 0 L 0 .5 L 0+B 1 L 0+B .5+.5a L 1 .5+.5a Z',
    l: '',
    aj: [
      { v: 50000, max: '1' },
      { v: 50000, max: 'X' },
    ],
    t: [
      { n: 0, x: '1', y: '.5-.5a' },
      { n: 1, x: '0+B', y: '0' },
    ],
  },
  {
    id: 'upArrow',
    grupo: 'arrows',
    p: 0.5,
    d: 'M .5-.5a 1 L .5-.5a 0+B L 0 0+B L .5 0 L 1 0+B L .5+.5a 0+B L .5+.5a 1 Z',
    l: '',
    aj: [
      { v: 50000, max: '1' },
      { v: 50000, max: 'Y' },
    ],
    t: [
      { n: 0, x: '.5-.5a', y: '1' },
      { n: 1, x: '0', y: '0+B' },
    ],
  },
  {
    id: 'downArrow',
    grupo: 'arrows',
    p: 0.5,
    d: 'M .5-.5a 0 L .5-.5a 1-B L 0 1-B L .5 1 L 1 1-B L .5+.5a 1-B L .5+.5a 0 Z',
    l: '',
    aj: [
      { v: 50000, max: '1' },
      { v: 50000, max: 'Y' },
    ],
    t: [
      { n: 0, x: '.5-.5a', y: '0' },
      { n: 1, x: '0', y: '1-B' },
    ],
  },
  {
    id: 'leftRightArrow',
    grupo: 'arrows',
    p: 2.5,
    d: 'M 0 .5 L 0+B 0 L 0+B .5-.5a L 1-B .5-.5a L 1-B 0 L 1 .5 L 1-B 1 L 1-B .5+.5a L 0+B .5+.5a L 0+B 1 Z',
    l: '',
    aj: [
      { v: 50000, max: '1' },
      { v: 50000, max: '.5X' },
    ],
    t: [
      { n: 0, x: '1-B', y: '.5-.5a' },
      { n: 1, x: '0+B', y: '0' },
    ],
  },
  {
    id: 'upDownArrow',
    grupo: 'arrows',
    p: 0.4,
    d: 'M .5 0 L 1 0+B L .5+.5a 0+B L .5+.5a 1-B L 1 1-B L .5 1 L 0 1-B L .5-.5a 1-B L .5-.5a 0+B L 0 0+B Z',
    l: '',
    aj: [
      { v: 50000, max: '1' },
      { v: 50000, max: '.5Y' },
    ],
    t: [
      { n: 0, x: '.5-.5a', y: '1-B' },
      { n: 1, x: '0', y: '0+B' },
    ],
  },
  {
    id: 'quadArrow',
    grupo: 'arrows',
    p: 1,
    d: 'M .5 0 L .5+B 0+C L .5+.5A 0+C L .5+.5A .5-.5A L 1-C .5-.5A L 1-C .5-B L 1 .5 L 1-C .5+B L 1-C .5+.5A L .5+.5A .5+.5A L .5+.5A 1-C L .5+B 1-C L .5 1 L .5-B 1-C L .5-.5A 1-C L .5-.5A .5+.5A L 0+C .5+.5A L 0+C .5+B L 0 .5 L 0+C .5-B L 0+C .5-.5A L .5-.5A .5-.5A L .5-.5A 0+C L .5-B 0+C Z',
    l: '',
    aj: [
      { v: 22500, max: '2b' },
      { v: 22500, max: '.5' },
      { v: 22500, max: '.5-b' },
    ],
    t: [
      { n: 0, x: '.5-.5A', y: '0+C' },
      { n: 1, x: '.5-B', y: '0' },
      { n: 2, x: '1', y: '0+C' },
    ],
  },
  {
    id: 'notchedRightArrow',
    grupo: 'arrows',
    p: 2,
    d: 'M 0 .5-.5a L 1-B .5-.5a L 1-B 0 L 1 .5 L 1-B 1 L 1-B .5+.5a L 0 .5+.5a L 0+aB .5 Z',
    l: '',
    aj: [
      { v: 50000, max: '1' },
      { v: 50000, max: 'X' },
    ],
    t: [
      { n: 0, x: '0', y: '.5-.5a' },
      { n: 1, x: '1-B', y: '0' },
    ],
  },
  {
    id: 'homePlate',
    grupo: 'arrows',
    p: 2,
    d: 'M 0 0 L 1-A 0 L 1 .5 L 1-A 1 L 0 1 Z',
    l: '',
    aj: [{ v: 50000, max: 'X' }],
    t: [{ n: 0, x: '1-A', y: '0' }],
  },
  {
    id: 'chevron',
    grupo: 'arrows',
    d: 'M 0 0 L 1-A 0 L 1 .5 L 1-A 1 L 0 1 L 0+A .5 Z',
    l: '',
    aj: [{ v: 50000, max: 'X' }],
    t: [{ n: 0, x: '1-A', y: '0' }],
  },
  {
    id: 'mathPlus',
    grupo: 'math',
    p: 1,
    d: 'M .5-.5A .1326 L .5+.5A .1326 L .5+.5A .5-.5A L .8674 .5-.5A L .8674 .5+.5A L .5+.5A .5+.5A L .5+.5A .8674 L .5-.5A .8674 L .5-.5A .5+.5A L .1326 .5+.5A L .1326 .5-.5A L .5-.5A .5-.5A Z',
    l: '',
    aj: [{ v: 23520, max: '.7349' }],
    t: [{ n: 0, x: '.1326', y: '.5-.5A' }],
  },
  {
    id: 'mathMinus',
    grupo: 'math',
    p: 1,
    d: 'M .1326 .5-.5a L .8674 .5-.5a L .8674 .5+.5a L .1326 .5+.5a Z',
    l: '',
    aj: [{ v: 23520, max: '1' }],
    t: [{ n: 0, x: '.1326', y: '.5-.5a' }],
  },
  {
    id: 'mathMultiply',
    grupo: 'math',
    p: 1,
    d: 'M .1057 .2721 L .2721 .1057 L .5 .3337 L .7279 .1057 L .8943 .2721 L .6663 .5 L .8943 .7279 L .7279 .8943 L .5 .6663 L .2721 .8943 L .1057 .7279 L .3337 .5 Z',
    l: '',
  },
  {
    id: 'mathDivide',
    grupo: 'math',
    p: 1,
    d: 'M .1326 .3824 L .8674 .3824 L .8674 .6176 L .1326 .6176 Z M .5-.1176 .206 Y .5 .0884 X .5+.1176 .206 Y .5 .3236 X .5-.1176 .206 Z M .5-.1176 .794 Y .5 .6764 X .5+.1176 .794 Y .5 .9116 X .5-.1176 .794 Z',
    l: '',
  },
  {
    id: 'mathEqual',
    grupo: 'math',
    p: 1,
    d: 'M .1326 .5-.5b-a L .8674 .5-.5b-a L .8674 .5-.5b L .1326 .5-.5b Z M .1326 .5+.5b L .8674 .5+.5b L .8674 .5+.5b+a L .1326 .5+.5b+a Z',
    l: '',
    aj: [
      { v: 23520, max: '.36745' },
      { v: 11760, max: '1-2a' },
    ],
    t: [
      { n: 0, x: '.1326', y: '.5-.5b-a' },
      { n: 1, x: '.8674', y: '.5-.5b' },
    ],
  },
  {
    id: 'mathNotEqual',
    grupo: 'math',
    p: 1,
    d: 'M .1326 .206 L .4819 .206 L .5569 0 L .8071 0 L .7321 .206 L .8674 .206 L .8674 .4412 L .6465 .4412 L .6037 .5588 L .8674 .5588 L .8674 .794 L .5181 .794 L .4431 1 L .1929 1 L .2679 .794 L .1326 .794 L .1326 .5588 L .3535 .5588 L .3963 .4412 L .1326 .4412 Z',
    l: '',
  },
  {
    id: 'flowChartTerminator',
    grupo: 'flow',
    p: 3,
    d: 'M .1609 0 L .8391 0 X 1 .5 Y .8391 1 L .1609 1 X 0 .5 Y .1609 0 Z',
    l: '',
  },
  { id: 'flowChartInputOutput', grupo: 'flow', d: 'M .2 0 L 1 0 L .8 1 L 0 1 Z', l: '' },
  {
    id: 'flowChartPredefinedProcess',
    grupo: 'flow',
    d: 'M 0 0 L 1 0 L 1 1 L 0 1 Z',
    l: 'M .125 0 L .125 1 M .875 0 L .875 1',
  },
  {
    id: 'flowChartDocument',
    grupo: 'flow',
    d: 'M 0 0 L 1 0 L 1 .83 C .7 .68 .35 1.12 0 .93 Z',
    l: '',
  },
  { id: 'flowChartManualInput', grupo: 'flow', d: 'M 0 .2 L 1 0 L 1 1 L 0 1 Z', l: '' },
  { id: 'flowChartManualOperation', grupo: 'flow', d: 'M 0 0 L 1 0 L .8 1 L .2 1 Z', l: '' },
  {
    id: 'flowChartOffpageConnector',
    grupo: 'flow',
    p: 1,
    d: 'M 0 0 L 1 0 L 1 .8 L .5 1 L 0 .8 Z',
    l: '',
  },
  { id: 'flowChartDelay', grupo: 'flow', p: 1, d: 'M 0 0 L .5 0 X 1 .5 Y .5 1 L 0 1 Z', l: '' },
  {
    id: 'star4',
    grupo: 'stars',
    p: 1,
    d: 'M .5 0 L .5+.70711a .5-.70711a L 1 .5 L .5+.70711a .5+.70711a L .5 1 L .5-.70711a .5+.70711a L 0 .5 L .5-.70711a .5-.70711a Z',
    l: '',
    aj: [{ v: 12500, max: '.5' }],
    t: [{ n: 0, x: '.5', y: '.5-a' }],
  },
  {
    id: 'star8',
    grupo: 'stars',
    p: 1,
    d: 'M .5 0 L .5+.38268a .5-.92388a L .8536 .1464 L .5+.92388a .5-.38268a L 1 .5 L .5+.92388a .5+.38268a L .8536 .8536 L .5+.38268a .5+.92388a L .5 1 L .5-.38268a .5+.92388a L .1464 .8536 L .5-.92388a .5+.38268a L 0 .5 L .5-.92388a .5-.38268a L .1464 .1464 L .5-.38268a .5-.92388a Z',
    l: '',
    aj: [{ v: 37500, max: '.5' }],
    t: [{ n: 0, x: '.5', y: '.5-a' }],
  },
  {
    id: 'irregularSeal1',
    grupo: 'stars',
    p: 1,
    d: 'M .5 .26 L .67 0 L .66 .24 L .85 .18 L .78 .35 L 1 .37 L .83 .5 L .98 .64 L .77 .63 L .82 .86 L .63 .69 L .6 .92 L .48 .73 L .36 1 L .35 .72 L .16 .81 L .24 .62 L 0 .58 L .2 .47 L .02 .2 L .3 .31 L .33 .1 Z',
    l: '',
  },
  {
    id: 'ribbon2',
    grupo: 'stars',
    p: 3,
    d: 'M .25 .1667 L .25 0 L .75 0 L .75 .1667 L 1 .1667 L .875 .5833 L 1 1 L .625 1 L .625 .8333 L .375 .8333 L .375 1 L 0 1 L .125 .5833 L 0 .1667 Z',
    l: 'M .25 .1667 L .25 .8333 L .375 1 M .25 .8333 L .375 .8333 M .75 .1667 L .75 .8333 L .625 1 M .75 .8333 L .625 .8333',
  },
  {
    id: 'wedgeRoundRectCallout',
    grupo: 'callouts',
    d: 'M 0+.13 0 L 1-.13 0 X 1 0+.13 L 1 .78-.13 Y 1-.13 .78 L .42 .78 L .12 1 L .2 .78 L 0+.13 .78 X 0 .78-.13 L 0 0+.13 Y 0+.13 0 Z',
    l: '',
  },
  {
    id: 'wedgeEllipseCallout',
    grupo: 'callouts',
    d: 'M .117 .6735 C -.0454 .5149 -.0379 .2819 .1343 .1304 C .3066 -.0211 .5896 -.0434 .7939 .0783 C .9982 .2 1.0598 .4276 .9373 .6088 C .8149 .7899 .5469 .8677 .3127 .7901 L .1 1 Z',
    l: '',
  },
  {
    id: 'cloudCallout',
    grupo: 'callouts',
    d: 'M .1104 .2879 C -.0404 .2193 .156 -.0088 .2889 .0805 C .2631 -.008 .5358 -.0343 .5368 .0566 C .5512 -.0355 .8239 .0171 .7847 .1045 C .9117 .0379 1.0644 .2747 .9236 .3198 C 1.0505 .323 1.0069 .5686 .8839 .5431 C .9831 .6157 .7649 .7736 .6856 .6866 C .7173 .7855 .4118 .8206 .4079 .7185 C .3608 .823 .088 .7177 .1599 .6228 C .0662 .6747 -.0538 .4992 .0509 .4633 C -.0503 .4506 .0152 .2576 .1104 .2879 Z M .13 .84 Y .2 .79 X .27 .84 Y .2 .89 X .13 .84 Z M .035 .95 Y .08 .915 X .125 .95 Y .08 .985 X .035 .95 Z',
    l: '',
  },
] as const satisfies readonly ({
  id: string;
  grupo: GrupoForma;
  p?: number;
  d: string;
  l: string;
} & Ajustable)[];

/** Una forma del catálogo, con el nombre que tiene en los ficheros de Office. */
export type FormaCatalogo = (typeof FORMAS_CATALOGO)[number]['id'];

/** Cualquier forma: las once de siempre y las del catálogo. */
export type FormaDeGaleria = (typeof FORMAS_BASE)[number]['id'] | FormaCatalogo;

/** Una con sus ajustes: `rightArrow:50000,25000`. */
export type FormaAjustada = `${FormaDeGaleria}:${number}` | `${FormaDeGaleria}:${number},${string}`;

/** Todas por grupos, como las enseña una galería; en cada uno, primero las de siempre. */
export const FORMAS_POR_GRUPO: readonly { grupo: GrupoForma; formas: readonly FormaDeGaleria[] }[] =
  GRUPOS_FORMA.map((grupo) => ({
    grupo,
    formas: [...FORMAS_BASE, ...FORMAS_CATALOGO].filter((f) => f.grupo === grupo).map((f) => f.id),
  }));

/** Lo que mide al ponerla de un clic donde el editor da una caja de w×h px: la suya, o la parte
 *  de ella que guarda la proporción de la forma. */
export function cajaDeForma(forma: string, w: number, h: number): { w: number; h: number } {
  const p = (FORMAS_CATALOGO as readonly { id: string; p?: number }[]).find(
    (f) => f.id === forma,
  )?.p;
  if (p === undefined) return { w, h };
  return w > h * p ? { w: h * p, h } : { w, h: w / p };
}
