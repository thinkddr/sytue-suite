/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los ajustes de comprimir «a medida». Con un documento delante solo salen los de lo que tiene,
 * con lo que pesa; en una acción, que es para muchos, todos menos sacar una fuente por su
 * nombre.
 */
import { useEffect, useState } from 'preact/hooks';
import { formatBytes, Spinner } from '@sytue/ui';
import { documentLocale } from '@sytue/i18n';
import type { DocsKey, DocsT } from '../i18n';
import { CAMPO, Casilla, Etiquetado, usePaso } from './camposDeDialogo';
import { useFuentePdf } from './fuente';
import {
  CALIDADES,
  DESCARTES,
  desdeCuanto,
  RESOLUCIONES,
  type AjusteDeImagenes,
  type ClaseDeImagen,
  type Descarte,
  type LoOptimizable,
  type Optimizacion,
} from './optimizar';

const CLASES: readonly [ClaseDeImagen, DocsKey][] = [
  ['color', 'pdf.optimize.color'],
  ['gris', 'pdf.optimize.gray'],
  ['lineas', 'pdf.optimize.line'],
];
const CALIDAD: Record<number, DocsKey> = {
  95: 'pdf.optimize.quality.max',
  82: 'pdf.optimize.quality.high',
  70: 'pdf.optimize.quality.medium',
  50: 'pdf.optimize.quality.low',
};
const DESCARTE: Record<Descarte, DocsKey> = {
  miniaturas: 'pdf.optimize.thumbs',
  destinos: 'pdf.optimize.dests',
  comentarios: 'pdf.panel.comments',
  formulario: 'pdf.optimize.fields',
  acciones: 'pdf.actions.doc.title',
  enlaces: 'pdf.optimize.links',
  marcadores: 'pdf.panel.outline',
  adjuntos: 'pdf.panel.attachments',
  multimedia: 'pdf.media.title',
  capas: 'pdf.optimize.layers',
  etiquetas: 'pdf.optimize.tags',
};
const GRUPO = 'flex min-w-0 flex-col gap-1';
const LEYENDA = 'text-text pb-1 text-xs font-medium';

const con = <T,>(lista: readonly T[], x: T, si: boolean): T[] =>
  si ? [...lista, x] : lista.filter((y) => y !== x);

export function OptimizarAMedida({
  t,
  path,
  clave,
  valor,
  onValor,
}: {
  t: DocsT;
  path: string;
  clave: string;
  valor: Optimizacion;
  onValor: (v: Optimizacion) => void;
}) {
  const fuente = useFuentePdf(path);
  const paso = usePaso();
  // `null`: no se sabe, y salen todos.
  const [hay, setHay] = useState<LoOptimizable | null | undefined>(paso ? null : undefined);
  useEffect(() => {
    if (paso) return;
    let sigue = true;
    fuente.optimizable(clave || undefined).then(
      (x) => sigue && setHay(x),
      () => sigue && setHay(null),
    );
    return () => {
      sigue = false;
    };
  }, [fuente, clave, paso]);
  if (hay === undefined)
    return (
      <p role="status" class="text-text-muted flex items-center gap-2 text-xs">
        <Spinner size={14} />
        {t('pdf.working')}
      </p>
    );

  const locale = documentLocale();
  const bytes = (n: number) => formatBytes(locale, n);
  const ppp = (n: number) => t('pdf.press.dpi', { n });
  const clases = CLASES.filter(([id]) => !hay || hay[id].cuantas > 0);
  const sobran = hay?.fuentes.reduce((n, f) => n + (f.sobran ?? 0), 0) ?? 0;
  const sacables = hay?.fuentes.filter((f) => f.sacable) ?? [];
  const descartes = DESCARTES.map((que) => ({
    que,
    cuantos: hay?.descartes.find((d) => d.que === que)?.cuantos ?? 0,
  })).filter((d) => !hay || d.cuantos > 0);

  return (
    <div class="flex flex-col gap-3">
      {clases.map(([id, rotulo]) => {
        const ajuste = valor[id];
        const cambiar = (nuevo: AjusteDeImagenes) => onValor({ ...valor, [id]: nuevo });
        const x = hay?.[id];
        return (
          <fieldset key={id} class={GRUPO}>
            <legend class={LEYENDA}>
              {t(rotulo)}
              {x && (
                <span class="text-text-muted font-normal tabular-nums">
                  {[
                    '',
                    x.cuantas.toLocaleString(locale),
                    bytes(x.bytes),
                    ...(x.ppp ? [t('pdf.optimize.upTo', { dpi: ppp(x.ppp) })] : []),
                  ].join(' · ')}
                </span>
              )}
            </legend>
            <div class="grid grid-cols-2 items-start gap-2">
              <Etiquetado rotulo={t('pdf.optimize.resolution')} class="justify-start">
                <select
                  class={CAMPO}
                  value={String(ajuste.ppp ?? '')}
                  onChange={(e) => {
                    const { ppp: _p, desde: _d, ...resto } = ajuste;
                    const n = Number(e.currentTarget.value);
                    cambiar(n > 0 ? { ...resto, ppp: n } : resto);
                  }}
                >
                  <option value="">{t('pdf.optimize.keep')}</option>
                  {RESOLUCIONES[id].map((n) => (
                    <option key={n} value={String(n)}>
                      {ppp(n)}
                    </option>
                  ))}
                </select>
                {ajuste.ppp !== undefined && (
                  <span class="text-text-subtle text-2xs">
                    {t('pdf.optimize.above', { dpi: ppp(desdeCuanto(ajuste)) })}
                  </span>
                )}
              </Etiquetado>
              {id !== 'lineas' && (
                <Etiquetado rotulo={t('pdf.optimize.quality')} class="justify-start">
                  <select
                    class={CAMPO}
                    value={String(ajuste.calidad ?? '')}
                    onChange={(e) => {
                      const { calidad: _c, ...resto } = ajuste;
                      const n = Number(e.currentTarget.value);
                      cambiar(n > 0 ? { ...resto, calidad: n } : resto);
                    }}
                  >
                    <option value="">{t('pdf.optimize.keep')}</option>
                    {CALIDADES.map((n) => (
                      <option key={n} value={String(n)}>
                        {t(CALIDAD[n]!)}
                      </option>
                    ))}
                  </select>
                </Etiquetado>
              )}
            </div>
          </fieldset>
        );
      })}

      {(!hay || sobran > 0 || sacables.length > 0) && (
        <fieldset class={GRUPO}>
          <legend class={LEYENDA}>{t('pdf.space.fonts')}</legend>
          {(!hay || sobran > 0) && (
            <Casilla
              valor={valor.solo_letras_usadas}
              onValor={(v) => onValor({ ...valor, solo_letras_usadas: v })}
              rotulo={[t('pdf.optimize.subset'), ...(sobran > 0 ? [bytes(sobran)] : [])].join(
                ' · ',
              )}
            />
          )}
          {sacables.length > 0 && (
            <details class="text-xs">
              <summary class="sytue-focus-ring text-text min-h-[24px] cursor-pointer rounded pointer-coarse:min-h-[max(44px,2.75rem)]">
                {t('pdf.optimize.unembed')}
              </summary>
              <p class="text-text-subtle text-2xs">{t('pdf.optimize.unembed.help')}</p>
              {sacables.map((f) => (
                <Casilla
                  key={f.nombre}
                  valor={valor.sin_fuente.includes(f.nombre)}
                  onValor={(v) =>
                    onValor({ ...valor, sin_fuente: con(valor.sin_fuente, f.nombre, v) })
                  }
                  rotulo={`${f.nombre} · ${bytes(f.bytes)}`}
                />
              ))}
            </details>
          )}
        </fieldset>
      )}

      {descartes.length > 0 && (
        <fieldset class={GRUPO}>
          <legend class={LEYENDA}>{t('pdf.optimize.discard')}</legend>
          {descartes.map(({ que, cuantos }) => (
            <Casilla
              key={que}
              valor={valor.quitar.includes(que)}
              onValor={(v) => onValor({ ...valor, quitar: con(valor.quitar, que, v) })}
              rotulo={[
                t(DESCARTE[que]),
                ...(cuantos > 0 && que !== 'etiquetas' ? [cuantos.toLocaleString(locale)] : []),
              ].join(' · ')}
            />
          ))}
        </fieldset>
      )}
    </div>
  );
}
