/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import casos from '../../../../../nucleo/photos/puntas/testdata/editar.json';
import { puntaCanonica, type Punta, type Variacion } from './pintura.js';
import {
  conMezcla,
  conMojado,
  conOtraPunta,
  conParams,
  conSerie,
  conVariacion,
  sinDibujo,
  sinOtraPunta,
  sobrePapel,
} from './punta.js';
import type { Mezcla } from './receta.js';

interface Caso {
  que: string;
  punta: Punta;
  orden: string;
  cual: number;
  params?: Record<string, number>;
  varia?: Omit<Variacion, 'con'> & { con: Variacion['con'] | '' };
  curva?: number[];
  texto?: string;
  i?: number;
  queda: Punta;
}

function hecha({ punta: p, orden, cual, params, varia, curva, texto, i = 0 }: Caso): Punta {
  switch (orden) {
    case 'params':
      return conParams(p, cual, params!);
    case 'varia': {
      const { que, con, ...v } = varia!;
      return conVariacion(p, cual, que, con === '' ? null : { con, ...v });
    }
    case 'mojado':
      return conMojado(p, cual, curva!);
    case 'mezcla':
      return conMezcla(p, cual, (texto as Mezcla) || undefined);
    case 'otra':
      return conOtraPunta(p);
    case 'sinOtra':
      return sinOtraPunta(p, cual);
    case 'serie':
      return conSerie(p, cual, texto!);
    case 'sinDibujo':
      return sinDibujo(p, cual, i);
    case 'papel':
      return sobrePapel(p, cual, texto ?? '');
    default:
      throw new Error(orden);
  }
}

/** Los mismos que pasa `apps/nucleo/photos/puntas/editar_test.go`. */
test('un pincel se cambia igual que en la app', () => {
  for (const c of casos as unknown as Caso[]) {
    const antes = JSON.stringify(c.punta);
    const p = hecha(c);
    expect({ que: c.que, queda: p }).toEqual({ que: c.que, queda: c.queda });
    // Ni listas vacías ni nada que se escriba de otra manera.
    expect(puntaCanonica(p)).toBe(puntaCanonica(c.queda));
    expect(JSON.stringify(c.punta)).toBe(antes);
  }
});
