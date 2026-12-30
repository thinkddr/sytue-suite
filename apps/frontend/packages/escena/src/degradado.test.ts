/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import {
  colorMedio,
  conExtremo,
  defsDegradado,
  leerDegradado,
  orientarDegradado,
  pinturaDe,
  sanearDegradado,
  sombreadoPdf,
  textoDegradado,
} from './degradado.js';
import { aPdf } from './pdf.js';
import { leer } from './serializar.js';
import { aSvg } from './svg.js';
import type { Escena } from './tipos.js';

const VECTORES = new URL(
  '../../../../nucleo/office/escena/testdata/degradados.json',
  import.meta.url,
);

const DE = [
  'linear:0:#2563EB@0,#7C3AED@100',
  'linear:45:#ffffff@0,#2563eb@100',
  'linear:90:#0A0A0A@20,#FFFFFF@80',
  'linear:200:#DC2626@0,#D97706@50,#D97706@50,#16A34A@100',
  'linear:315:#16A34A@100,#DC2626@0',
  'radial:#FFFFFF@0,#2563EB@100',
  'radial:#FFFFFF@0,#2563EB@33,#0A0A0A@100',
];
const MALOS = [
  '',
  '#2563EB',
  'transparent',
  'linear:45:#2563EB@0',
  'linear:360:#2563EB@0,#7C3AED@100',
  'linear:-5:#2563EB@0,#7C3AED@100',
  'linear:#2563EB@0,#7C3AED@100',
  'radial:#2563EB@0,#7C3AED@101',
  'radial:#2563EB@0,url(x)@100',
  'radial:#2563EB@0,#7C3AED@100,',
  `radial:${Array.from({ length: 11 }, (_, i) => `#00000${i % 10}@${i * 10}`).join(',')}`,
];

/** Un dibujo con dos formas y el mismo degradado: el ejemplo de los pintores. */
const ESCENA = {
  v: 1,
  ancho: 200,
  alto: 120,
  titulo: 'Degradado',
  capas: [
    {
      id: 'c',
      nombre: 'Capa',
      visible: true,
      bloqueada: false,
      nodos: ['rect', 'star', 'heart'].map((forma, i) => ({
        id: `n${i}`,
        tipo: 'forma',
        forma,
        x: 10 + i * 60,
        y: 10,
        w: 50,
        h: 40,
        estilo: { relleno: DE[i === 2 ? 5 : 1], ...(i === 1 ? { grosor: 0 } : {}) },
        texto: i === 0 ? 'Hola' : undefined,
      })),
    },
  ],
};

function escenaDe(): Escena {
  const leida = leer(JSON.stringify(ESCENA));
  if (!leida.ok) throw new Error(leida.motivo);
  return leida.escena;
}

test('se leen, se escriben y se pintan igual que en Go', async () => {
  const escena = escenaDe();
  const vectores = {
    buenos: DE.map((v) => ({
      v,
      texto: sanearDegradado(v),
      medio: colorMedio(v),
      pintura: pinturaDe(v),
      defs: defsDegradado(v),
      pdf: sombreadoPdf(leerDegradado(v)!),
    })),
    malos: MALOS,
    orientar: ['#2563EB', '#facc15', '#FFFFFF', 'transparent', DE[3]!].flatMap((relleno) =>
      [0, 45, -45, 'radial' as const].map((hacia) => ({
        relleno,
        hacia: String(hacia),
        sale: orientarDegradado(relleno, hacia),
      })),
    ),
    extremos: DE.map((v) => [conExtremo(v, 0, '#abcdef'), conExtremo(v, 1, '#abcdef')]),
    escena: ESCENA,
    svg: aSvg(escena),
    pagina: new TextDecoder('latin1').decode(aPdf(escena)),
  };
  if (process.env['SYTUE_ACTUALIZAR'])
    await Bun.write(VECTORES, `${JSON.stringify(vectores, null, 2)}\n`);
  expect(await Bun.file(VECTORES).json()).toEqual(JSON.parse(JSON.stringify(vectores)));
});

test('lo que no es un degradado no pasa, y un color sigue siendo un color', () => {
  for (const v of [...MALOS, undefined, 3, {}]) expect(leerDegradado(v)).toBeNull();
  expect(colorMedio('#2563EB')).toBe('#2563EB');
  expect(pinturaDe('transparent')).toBe('transparent');
  expect(defsDegradado('#2563EB')).toBe('');
});

test('a 45° va de esquina a esquina, y el medio de dos es el de en medio', () => {
  expect(defsDegradado(DE[1])).toContain('x1="0" y1="0" x2="1" y2="1"');
  expect(colorMedio('linear:0:#000000@0,#FFFFFF@100')).toBe('#808080');
  // El tramo liso de antes de la primera parada también cuenta.
  expect(colorMedio('linear:0:#000000@50,#FFFFFF@50')).toBe('#808080');
  expect(textoDegradado({ radial: true, giro: 0, paradas: leerDegradado(DE[0])!.paradas })).toBe(
    'radial:#2563EB@0,#7C3AED@100',
  );
});

test('la escena lo guarda, y dos dibujos con el mismo no se pisan', () => {
  const escena = escenaDe();
  const svg = aSvg(escena);
  const ids = [...svg.matchAll(/Gradient id="(\w+)"/g)].map((m) => m[1]);
  expect(ids).toHaveLength(3);
  expect(ids[0]).toBe(ids[1]!);
  expect(ids[0]).not.toBe(ids[2]);
  for (const id of ids) expect(svg).toContain(`fill="url(#${id})"`);
});
