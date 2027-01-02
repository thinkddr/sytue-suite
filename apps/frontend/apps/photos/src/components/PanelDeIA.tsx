/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La pestaña de Sytue AI del editor: pedir una edición con palabras o con un preajuste. Lo
 * que devuelve son ajustes y un recorte de la receta, así que después se retocan a mano.
 */
import type { JSX } from 'preact';
import { useMemo, useState } from 'preact/hooks';
import { intlTag, type Locale } from '@sytue/i18n';
import { Button, cx, Icon, InlineHelp, Spinner } from '@sytue/ui';
import { conValor, DESLIZADORES } from '../editor/ajustes.js';
import { ROTULO } from '../editor/catalogo.js';
import type { AjustesIA, RecorteIA } from '../lib/edicionIA.js';
import { CAMPO_TACTIL } from '../lib/tactil.js';
import type { T } from '../i18n/index.js';
import type { MarcoVivo } from './useMarco.js';

/** Preajustes rápidos de edición compleja atendidos por Sytue AI. */
const PREAJUSTES_IA = [
  { id: 'mejora-auto', labelKey: 'editor.aiPresetAuto' },
  { id: 'atardecer', labelKey: 'editor.aiPresetGolden' },
  { id: 'cinematografico', labelKey: 'editor.aiPresetCinematic' },
  { id: 'bn-dramatico', labelKey: 'editor.aiPresetBw' },
  { id: 'vivido', labelKey: 'editor.aiPresetVivid' },
  { id: 'vintage', labelKey: 'editor.aiPresetVintage' },
  { id: 'reencuadre', labelKey: 'editor.aiPresetCrop' },
  { id: 'noche', labelKey: 'editor.aiPresetNight' },
] as const;

interface Respuesta {
  explicacion: string;
  ajustes: AjustesIA;
  recorte?: RecorteIA;
}

/** Lo pedido y lo contestado; vive en el editor, y cambiar de pestaña no lo pierde. */
export function useEdicionIA(
  t: T,
  id: string,
  { mide, cambiar }: Pick<MarcoVivo, 'mide' | 'cambiar'>,
  alAvisar: (mensaje: string) => void,
) {
  const [texto, setTexto] = useState('');
  const [cargando, setCargando] = useState(false);
  const [error, setError] = useState('');
  const [resultado, setResultado] = useState<Respuesta | null>(null);
  const pedir = async (accion?: string) => {
    setCargando(true);
    setError('');
    try {
      const res = await fetch('./api/editar-ia', {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ id, accion, instruccion: texto.trim() || undefined }),
      });
      const data = (await res.json().catch(() => ({}))) as Partial<Respuesta> & { ok?: boolean };
      const { explicacion, ajustes, recorte } = data;
      if (!res.ok || !data.ok || !explicacion || !ajustes) {
        setError(t('editor.aiFailed'));
        return;
      }
      setResultado({ explicacion, ajustes, ...(recorte ? { recorte } : {}) });
      const [w, h] = mide;
      cambiar(
        recorte
          ? [
              {
                que: 'ventana',
                x: Math.round(recorte.x * w),
                y: Math.round(recorte.y * h),
                ancho: Math.max(1, Math.round(recorte.ancho * w)),
                alto: Math.max(1, Math.round(recorte.alto * h)),
              },
            ]
          : [],
        (antes) =>
          DESLIZADORES.reduce((r, tipo) => {
            const v = ajustes[tipo];
            return typeof v === 'number' ? conValor(r, tipo, v) : r;
          }, antes),
      );
      alAvisar(t('editor.aiResultTitle'));
    } catch {
      setError(t('editor.aiFailed'));
    } finally {
      setCargando(false);
    }
  };
  return { texto, setTexto, cargando, error, resultado, pedir };
}

export function PanelDeIA({
  t,
  locale,
  ia,
  alVerAjustes,
}: {
  t: T;
  locale: Locale;
  ia: ReturnType<typeof useEdicionIA>;
  alVerAjustes: () => void;
}): JSX.Element {
  const conSigno = useMemo(
    () => new Intl.NumberFormat(intlTag(locale), { signDisplay: 'exceptZero' }),
    [locale],
  );
  const { cargando, resultado } = ia;
  return (
    <>
      <div>
        <h3 class="text-text flex items-center gap-1.5 text-sm font-semibold">
          <Icon name="ai" size={14} />
          <span>{t('editor.aiTitle')}</span>
        </h3>
        <p class="text-text-muted mt-0.5 text-xs">{t('editor.aiDescription')}</p>
      </div>

      {/* Formulario de prompt libre */}
      <div class="flex flex-col gap-2">
        <textarea
          value={ia.texto}
          onInput={(e) => ia.setTexto(e.currentTarget.value)}
          placeholder={t('editor.aiPromptPlaceholder')}
          rows={3}
          disabled={cargando}
          class="sytue-focus-ring border-border bg-surface text-text placeholder:text-text-muted w-full resize-none rounded-sm border p-2 text-xs"
        />
        <Button
          variant="primary"
          size="sm"
          onClick={() => void ia.pedir()}
          loading={cargando}
          disabled={!ia.texto.trim() || cargando}
        >
          <Icon name="ai" size={12} />
          <span>{t('editor.aiApply')}</span>
        </Button>
      </div>

      {/* Acciones y transformaciones sugeridas */}
      <div class="flex flex-col gap-1.5">
        <span class="text-text-muted text-xs font-medium">{t('editor.aiPresets')}</span>
        <div class="grid grid-cols-2 gap-1.5">
          {PREAJUSTES_IA.map((p) => (
            <button
              key={p.id}
              type="button"
              disabled={cargando}
              onClick={() => void ia.pedir(p.id)}
              class={cx(
                CAMPO_TACTIL,
                'sytue-focus-ring border-border bg-surface text-text flex items-center justify-start rounded-sm border px-2.5 py-2 text-left text-xs transition-colors',
                'hover:bg-bg-subtle disabled:pointer-events-none disabled:opacity-40',
              )}
            >
              <span class="truncate">{t(p.labelKey)}</span>
            </button>
          ))}
        </div>
      </div>

      {cargando ? (
        <div class="bg-bg-subtle text-text-muted flex items-center justify-center gap-2 rounded-sm p-3 text-xs">
          <Spinner label={t('editor.aiProcessing')} />
          <span>{t('editor.aiProcessing')}</span>
        </div>
      ) : null}

      {ia.error ? <InlineHelp tone="danger">{ia.error}</InlineHelp> : null}

      {/* Qué ha hecho, y por qué */}
      {resultado ? (
        <div class="bg-bg-subtle border-border flex flex-col gap-2 rounded-sm border p-3 text-xs">
          <div class="text-text flex flex-wrap items-center gap-x-2 gap-y-1 font-medium">
            <span class="flex items-center gap-1">
              <Icon name="ai" size={12} />
              <span>{t('editor.aiResultTitle')}</span>
            </span>
            <button
              type="button"
              onClick={alVerAjustes}
              class={cx(
                CAMPO_TACTIL,
                'sytue-focus-ring text-primary ml-auto hover:underline pointer-coarse:px-2',
              )}
            >
              {t('editor.aiViewManual')} →
            </button>
          </div>
          <p class="text-text-muted leading-relaxed italic">«{resultado.explicacion}»</p>
          <div class="flex flex-wrap gap-1 pt-1">
            {DESLIZADORES.map((d) => {
              const v = resultado.ajustes[d];
              return v ? (
                <span
                  key={d}
                  class="bg-surface border-border rounded border px-1.5 py-0.5 text-[11px] tabular-nums"
                >
                  {t(ROTULO[d])} {conSigno.format(v)}
                </span>
              ) : null;
            })}
            {resultado.recorte ? (
              <span class="bg-surface border-border rounded border px-1.5 py-0.5 text-[11px]">
                {t('editor.crop')}
              </span>
            ) : null}
          </div>
        </div>
      ) : null}
    </>
  );
}
