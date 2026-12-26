/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La vista de un visor de mentira con unas guías verticales, y nada más: lo que se arrastra sobre
 * la página cae en ellas.
 */
import { iman } from '../src/pdf/reglas';
import type { VistaPdf } from '../src/pdf/vista';

export const vistaConGuias = (guias: () => number[], mas: Partial<VistaPdf> = {}) =>
  ({
    ...mas,
    iman: (_pagina, _zoom, puntos) => [
      iman(
        puntos.map(([x]) => x),
        guias(),
        0,
        6,
      ),
      0,
    ],
  }) as VistaPdf;
