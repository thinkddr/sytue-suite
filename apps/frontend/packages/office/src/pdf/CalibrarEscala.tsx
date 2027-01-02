/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Diálogo «Calibrar escala»: tras trazar una línea sobre la página, pide su longitud real y
 * unidad, calcula `1:N` y deja aplicarla a esta página o a todas, guardándola opcionalmente en
 * el diccionario `/VP` del PDF (`op: 'escala-pagina'`).
 */
import { useState } from 'preact/hooks';
import type { Locale } from '@sytue/i18n';
import type { DocsT } from '../i18n';
import { CAMPO, Casilla, DialogoDePaginas, Etiquetado } from './camposDeDialogo';
import {
  calibrarEscala,
  enLongitud,
  formatearEscala,
  MM_POR_PUNTO,
  parsearNumeroMedida,
  UNIDADES_CALIBRACION,
  type UnidadCalibracion,
} from './medidas';

export function CalibrarEscala({
  t,
  locale,
  distPt,
  totalPaginas,
  trabajando,
  onAplicar,
  onCerrar,
}: {
  t: DocsT;
  locale: Locale;
  /** Longitud del segmento trazado en puntos PDF. */
  distPt: number;
  totalPaginas: number;
  trabajando: boolean;
  onAplicar: (
    escala: number,
    unidad: UnidadCalibracion,
    todas: boolean,
    guardarEnPdf: boolean,
  ) => Promise<boolean> | boolean;
  onCerrar: () => void;
}) {
  const [longitud, setLongitud] = useState('');
  const [unidad, setUnidad] = useState<UnidadCalibracion>('m');
  const [todas, setTodas] = useState(false);
  const [guardarEnPdf, setGuardarEnPdf] = useState(true);

  const valor = parsearNumeroMedida(longitud);
  const calculada = calibrarEscala(distPt, valor, unidad);
  const enPapel = enLongitud(distPt * MM_POR_PUNTO, locale);

  const enviar = async () => {
    if (!(calculada > 0)) return;
    const ok = await onAplicar(calculada, unidad, todas, guardarEnPdf);
    if (ok) onCerrar();
  };

  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.measure.calibrate')}
      aplicar={t('pdf.measure.applyScale')}
      apagado={trabajando || !(calculada > 0)}
      onEnviar={() => void enviar()}
      onCerrar={onCerrar}
    >
      <p class="text-text-muted text-xs tabular-nums">
        {enPapel}
        {calculada > 0 && (
          <strong class="text-text ml-2 font-medium">
            → 1 : {formatearEscala(calculada, locale)}
          </strong>
        )}
      </p>
      <div class="flex gap-2">
        <Etiquetado rotulo={t('pdf.measure.knownLength')} class="min-w-0 flex-1">
          <input
            type="text"
            inputMode="decimal"
            value={longitud}
            onInput={(e) => setLongitud(e.currentTarget.value)}
            required
            class={CAMPO}
          />
        </Etiquetado>
        <Etiquetado rotulo={t('pdf.measure.unit')} class="w-24 shrink-0">
          <select
            value={unidad}
            onChange={(e) => setUnidad(e.currentTarget.value as UnidadCalibracion)}
            class={CAMPO}
          >
            {UNIDADES_CALIBRACION.map((u) => (
              <option key={u.id} value={u.id}>
                {u.rotulo}
              </option>
            ))}
          </select>
        </Etiquetado>
      </div>
      {totalPaginas > 1 && (
        <Etiquetado rotulo={t('pdf.pages.which')}>
          <select
            value={todas ? 'todas' : 'pagina'}
            onChange={(e) => setTodas(e.currentTarget.value === 'todas')}
            class={CAMPO}
          >
            <option value="pagina">{t('pdf.measure.perPage')}</option>
            <option value="todas">{t('pdf.measure.allPages')}</option>
          </select>
        </Etiquetado>
      )}
      <Casilla
        valor={guardarEnPdf}
        onValor={setGuardarEnPdf}
        rotulo={t('pdf.measure.saveToPage')}
      />
    </DialogoDePaginas>
  );
}
