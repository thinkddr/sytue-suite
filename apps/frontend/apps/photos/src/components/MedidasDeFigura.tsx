/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dónde va una forma y lo que mide, escrito en la unidad de las reglas.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import type { Asa } from '../editor/marcoDeImagen.js';
import { conMedidas, medidasDe, type Medidas } from '../editor/trazando.js';
import type { T } from '../i18n/index.js';
import { CampoDeNumero } from './Campos.js';
import { rotuloDeUnidad } from './medida.js';
import { Dialogo, RejillaDeAnclas } from './Tamanyos.js';
import type { AyudasVivas } from './useAyudas.js';

type Params = Record<string, number>;

const aLaVista = (v: number): number => Math.round(v * 1e3) / 1e3;

export function MedidasDeFigura({
  t,
  a,
  params,
  cuadrada = false,
  sinAlto = false,
  alAplicar,
  alCerrar,
}: {
  t: T;
  a: AyudasVivas;
  params: Params;
  /** Un código: lo que se escribe es su lado. */
  cuadrada?: boolean;
  /** Una línea: solo tiene largo. */
  sinAlto?: boolean;
  alAplicar: (q: Params) => void;
  alCerrar: () => void;
}): JSX.Element {
  const [q, setQ] = useState(params);
  const [ancla, setAncla] = useState<Asa>([-1, -1]);
  const m = medidasDe(q, a.hoja, ancla);
  const campo = (
    que: keyof Medidas,
    rotulo: Parameters<T>[0],
    eje: 0 | 1,
    min: number,
  ): JSX.Element => (
    <CampoDeNumero
      rotulo={`${t(rotulo)} (${rotuloDeUnidad(a)})`}
      valor={aLaVista(m[que] / a.unidadEn(eje))}
      min={min}
      alCambiar={(v) => {
        const px = v * a.unidadEn(eje);
        const nuevas = { ...m, [que]: px, ...(cuadrada && que === 'w' ? { h: px } : {}) };
        setQ(conMedidas(q, a.hoja, ancla, nuevas));
      }}
    />
  );
  return (
    <Dialogo
      t={t}
      titulo={t('editor.positionAndSize')}
      vale
      alAplicar={() => alAplicar(q)}
      alCerrar={alCerrar}
    >
      <div class="grid grid-cols-2 gap-2">
        {campo('x', 'editor.posX', 0, -Infinity)}
        {campo('y', 'editor.posY', 1, -Infinity)}
        {campo('w', 'editor.width', 0, Number.MIN_VALUE)}
        {cuadrada || sinAlto ? null : campo('h', 'editor.height', 1, Number.MIN_VALUE)}
      </div>
      <RejillaDeAnclas
        t={t}
        ancla={[ancla[0] + 1, ancla[1] + 1]}
        alElegir={([x, y]) => setAncla([x - 1, y - 1] as Asa)}
      />
    </Dialogo>
  );
}
