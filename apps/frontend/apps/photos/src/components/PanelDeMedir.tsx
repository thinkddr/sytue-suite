/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que mide lo que se ha medido, y decir cuánto mide de verdad: con eso, las reglas pueden ir en metros.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import type { Locale } from '@sytue/i18n';
import { Button, SegmentedControl } from '@sytue/ui';
import { RANGOS_DE_AYUDAS } from '../editor/ayudas.js';
import { MEDIDA_DE_OFICIO, MEDIDAS_REALES, metrosDelMarco, REAL } from '../editor/medidas.js';
import type { T } from '../i18n/index.js';
import { CampoDeNumero, Lista } from './Campos.js';
import { decirArea, decirGrados, decirLargo } from './medida.js';
import type { AyudasVivas } from './useAyudas.js';
import type { MedirVivo } from './useMedir.js';

export function PanelDeMedir({
  t,
  locale,
  a,
  medir,
}: {
  t: T;
  locale: Locale;
  a: AyudasVivas;
  medir: MedirVivo;
}): JSX.Element {
  const { linea, medidas } = medir;
  const [n, setN] = useState(1);
  const [medida, setMedida] = useState(a.q.medida ?? MEDIDA_DE_OFICIO);
  const dichos: readonly (readonly [string, string])[] =
    medir.modo === 'area'
      ? medidas.length > 0
        ? [
            [t('editor.measureArea'), decirArea(locale, a, medir.area)],
            [t('editor.measurePerimeter'), decirLargo(locale, a, medir.perimetro)],
          ]
        : []
      : linea
        ? [
            [t('editor.distance'), decirLargo(locale, a, linea.largo)],
            [t('editor.angle'), decirGrados(locale, linea.grados)],
            [t('editor.width'), decirLargo(locale, a, linea.ancho, 0)],
            [t('editor.height'), decirLargo(locale, a, linea.alto, 1)],
          ]
        : [];
  const [min, max] = RANGOS_DE_AYUDAS.metros!;
  const metros = linea && linea.largo > 0 ? metrosDelMarco(linea.largo, n, medida, a.hoja) : 0;
  const quitar = () => {
    a.conParams({ metros: undefined, medida: undefined });
    a.cambiarPrefs((p) => (p.unidad === REAL ? { ...p, unidad: 'px' } : p));
  };
  return (
    <>
      <SegmentedControl
        aria-label={t('editor.toolMeasure')}
        size="sm"
        rejilla={2}
        valor={medir.modo}
        opciones={[
          { valor: 'linea', rotulo: t('editor.distance') },
          { valor: 'area', rotulo: t('editor.measureArea') },
        ]}
        onChange={medir.setModo}
      />
      {dichos.length > 0 ? (
        <dl class="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm" aria-live="polite">
          {dichos.map(([que, cuanto]) => (
            <div key={que} class="contents">
              <dt class="text-text-muted">{que}</dt>
              <dd class="text-right tabular-nums">{cuanto}</dd>
            </div>
          ))}
        </dl>
      ) : null}
      {medir.modo === 'linea' && linea && !a.deFrente ? (
        <div class="flex flex-col gap-2">
          <CampoDeNumero rotulo={t('editor.measureReal')} valor={n} alCambiar={setN} />
          <Lista
            rotulo={t('editor.unit')}
            valor={String(medida)}
            opciones={MEDIDAS_REALES.map((x, i) => ({ valor: String(i), rotulo: x.id }))}
            alCambiar={(v) => setMedida(Number(v))}
          />
          <Button
            size="sm"
            variant="secondary"
            disabled={metros < min || metros > max}
            onClick={() => {
              a.conParams({ metros, medida });
              a.cambiarPrefs((p) => ({ ...p, unidad: REAL }));
            }}
          >
            {t('editor.measureApply')}
          </Button>
        </div>
      ) : null}
      {a.q.metros ? (
        <Button size="sm" variant="ghost" onClick={quitar}>
          {t('editor.measureClear')}
        </Button>
      ) : null}
    </>
  );
}
