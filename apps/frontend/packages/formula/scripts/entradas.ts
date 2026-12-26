/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Escribe los nombres de las funciones en cada idioma y lo que se guarda al teclear en una
 * celda, que es lo que tiene que dar el motor de Go (`TestLoTecleadoEsLoDeLaWeb`):
 *
 *   bun scripts/entradas.ts
 *
 * Lo que tiene que salir está comprobado a mano en src/entrada.test.ts.
 */
import {
  entradaDeCelda,
  formulaLocal,
  regionDe,
  textoParaEditar,
  type CeldaTecleada,
} from '../src/entrada.js';
import { verNumero, verValor } from '../src/formatos.js';
import { cargarNombres, IDIOMAS_CON_NOMBRES } from '../src/nombres.js';

const IDIOMAS =
  'bg cs da de el en es et fi fr ga hr hu is it lt lv mt nb nl pl pt ro sk sl sv'.split(' ');
const AÑO = 2026;

const TEXTOS = [
  ['1,5', '1.5', '-0,25', ',5', '.5', '-.5', '5.', '1.234', '1,234', '1.234,50', '1,234.50'],
  ['1 234,5', '1\u00a0234\u00a0567', '1.234.567', '12,34,56', '0.125', '0,125', '1.2.3', '+7'],
  ['1.234,5 €', '€ 12,30', '€1,234.50', '-5 €', '$5', '£1.50', '(1.234)', '(5)', '(-5)', '5 kg'],
  ['7 %', '12,5%', '0.5%', '-3%', '1,5e3', '1E-7', '3 1/2', '-0 1/4', '1 5/16', '1 1/0'],
  ['08001', '0', '00', '+34600111222', '+34 600 111 222', '4111111111111111'],
  ['12345678901234567890', '1234567890123456', "'12", "''12", "'hola", ' hola ', '12 ', ''],
  ['15/3/2024', '15-3-2024', '15.3.2024', '2024-03-15', '2024/3/5', '15/3/24', '24-03-15'],
  ['15. 3. 2024', '15. 03. 2024.', '2024. 03. 15.', '10.4.12', '31/2/2024', '29/2/1900'],
  ['15/3', '3-1', '32/1', '15 mar 2024', '15-Mar-24', '15 de marzo de 2024', '1 de mayo'],
  ['15. März 2024', '15 marca 2024', '15 août 2024', '3 май 2024', 'mar-24', 'Marzo 2024'],
  ['14:30', '9:05:07', '9:05:07,25', '2:30 pm', '12:00 a.m.', '13:00 pm', '30:15', '14:60'],
  ['15/3/2024 12:00', '2024-03-15T08:30', '15 mar 2024, 8:30', '15/3/2024 25:00', '8:30 15/3'],
  ['VERDADERO', 'wahr', 'TRUE', 'false', '=', '=1+1', '=A1*1,5', '=A1*1.5', '-B2*1,5', '+A1'],
  ['-hola', '-5+3', '=SUMA(A1:A3;1,5)', '=SUM(A1:A3,1.5)', '=SUM(A1:A3;1,5)', '=sum(A1,5)'],
  ['=WENN(A1>1,5;"ja; 1,5";SUMME(B1:B3))', '=SI(VERDADERO;1;0)', '=SUMA({1\\2;3\\4,5})'],
  ["='Ventas; 1,5'!A1*2", '=SUMA(Ventas[Coste; neto])', '=suma*2', '=A1&"1,5;2"', '=TRIM(A1)'],
  ['=IF(A1>5,"sí",0.5)', '=SUM((A1:A3,C1))', '{=SUM(A1:A3*B1:B3)}', '=1E5+2', '=A1%', 'A1'],
].flat();

const CELDAS: CeldaTecleada[] = [
  { raw: '1.5' },
  { raw: '1234.5', formato: { id: 'currency' } },
  { raw: '0.07', formato: { id: 'percent' } },
  { raw: '1.155', formato: { id: 'custom', mask: '0.0%' } },
  { raw: '45366', formato: { id: 'date' } },
  { raw: '60', formato: { id: 'date' } },
  { raw: '45366.5', formato: { id: 'custom', mask: 'd/m/yyyy h:mm' } },
  { raw: '0.6041666666666666', formato: { id: 'custom', mask: 'h:mm' } },
  { raw: '0.50000115', formato: { id: 'custom', mask: 'h:mm:ss' } },
  { raw: '1.5', formato: { id: 'custom', mask: '[h]:mm' } },
  { raw: '-3', formato: { id: 'date' } },
  { raw: 'TRUE' },
  { raw: "'007" },
  { raw: '007' },
  { raw: '1e+21' },
  { raw: 'hola, 1.5' },
  { raw: 'hola', formato: { id: 'custom', mask: '@' } },
  { raw: '=IF(A1>=0.5,"a,b;c",TRUE)' },
  { raw: "=SUM({1,2;3,4.5},Ventas[[Ene]:[Mar]],'Hoja 2'!A1)" },
];
const EN_CELDA = ['7', '0,07', '7 €', '=A1', '1,5', "'x", '15/3/2024'];

/** Números con cada formato con nombre: lo que se ve (`TestSeVeComoEnLaWeb`, numfmt). */
const VISTAS = ['general', 'number', 'thousands', 'currency', 'percent', 'date'].flatMap((id) =>
  [0, 1234.5, -1234567.891, 0.125, 45366.75, 2958466].flatMap((n) =>
    (id === 'general' || id === 'date' ? [0] : [0, 2]).map((d) => ({ id, n, d })),
  ),
);

const listas: Record<string, string> = {};
for (const id of IDIOMAS_CON_NOMBRES) {
  listas[id] = Object.entries(await cargarNombres(id))
    .flat()
    .join(' ');
}
const salida: Record<string, unknown> = {};
for (const id of IDIOMAS) {
  const r = regionDe(id, await cargarNombres(id));
  salida[id] = {
    entradas: TEXTOS.map((t) => [t, entradaDeCelda(t, { raw: '' }, r, AÑO)]),
    celdas: CELDAS.map((c) => ({
      ...c,
      visto: textoParaEditar(c.raw, c.formato, r),
      deja: EN_CELDA.map((t) => [t, entradaDeCelda(t, c, r, AÑO)]),
    })),
    vistas: VISTAS.map(({ id, n, d }) => [id, d, n, verNumero(n, { id }, d, r).text]),
    si: verValor(true, r),
  };
  // Se ve como se teclearía: al volver a leerlo sale lo mismo.
  for (const c of CELDAS.filter((x) => x.raw.startsWith('='))) {
    const v = entradaDeCelda(formulaLocal(c.raw, r), { raw: '' }, r, AÑO).raw;
    if (v !== c.raw) throw new Error(`${id}: ${c.raw} vuelve como ${v}`);
  }
}
const raiz = new URL('../../../../nucleo/formula/', import.meta.url);
await Bun.write(new URL('nombres_de_funcion.json', raiz), `${JSON.stringify(listas, null, 1)}\n`);
await Bun.write(new URL('testdata/entradas.json', raiz), `${JSON.stringify(salida)}\n`);
