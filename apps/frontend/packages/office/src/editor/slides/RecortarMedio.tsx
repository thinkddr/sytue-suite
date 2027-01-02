/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Recortar un vídeo o un audio desde el panel del objeto: lo que se quita de cada punta, en
 * segundos, y el medio entero para buscar el sitio y cortar por donde va. El fichero no cambia.
 */
import type { JSX } from 'preact';
import { useRef, useState } from 'preact/hooks';
import { intlTag, type Locale } from '@sytue/i18n';
import { useT } from '../context';
import type { SlideBox } from '../types';
import { BTN, CAMPO, Campo, type CambioDeAspecto } from './ObjetoPanel';
import { conPunta, recorteDeMedio, tramoDe } from './recorteMedio';

/** «m:ss,d»: al recortar, las décimas cuentan. */
function reloj(s: number, idioma: Locale): string {
  const d = Math.round(s * 10);
  const seg = new Intl.NumberFormat(intlTag(idioma), {
    minimumIntegerDigits: 2,
    minimumFractionDigits: 1,
    maximumFractionDigits: 1,
  }).format((d % 600) / 10);
  return `${Math.floor(d / 600)}:${seg}`;
}

export function RecortarMedio(props: {
  box: SlideBox;
  locale: Locale;
  onChange: (c: CambioDeAspecto) => void;
}): JSX.Element {
  const t = useT();
  const { box } = props;
  const ref = useRef<HTMLMediaElement>(null);
  const [dura, setDura] = useState(0);
  const sabida = dura > 0 && Number.isFinite(dura);
  const recorte = recorteDeMedio(box);
  /** Guarda esa punta y devuelve lo que ha quedado puesto. */
  const cortar = (punta: 'ini' | 'fin', segundos: number): number => {
    const r = conPunta(recorte, punta, segundos, sabida ? dura : undefined);
    props.onChange({ trimStart: r.ini || undefined, trimEnd: r.fin || undefined });
    return r[punta];
  };
  const medir = (e: Event): void => setDura((e.currentTarget as HTMLMediaElement).duration);
  const src = box.src ?? '';
  const comun = {
    src,
    controls: true,
    // Uno enlazado no se descarga hasta que se le da a reproducir.
    preload: src.startsWith('data:') ? ('metadata' as const) : ('none' as const),
    'aria-label': t('slides.trim'),
    onLoadedMetadata: medir,
    onDurationChange: medir,
  };
  const campo = (punta: 'ini' | 'fin', rotulo: string): JSX.Element => (
    <Campo label={rotulo}>
      <input
        type="number"
        min="0"
        step="0.1"
        inputMode="decimal"
        class={`${CAMPO} w-16`}
        value={recorte?.[punta] || ''}
        onChange={(e) => {
          const puesto = cortar(punta, Number(e.currentTarget.value) || 0);
          e.currentTarget.value = puesto > 0 ? String(puesto) : '';
        }}
      />
    </Campo>
  );
  const [de, a] = tramoDe(recorte, dura);
  return (
    <div role="group" aria-label={t('slides.trim')} class="flex flex-wrap items-center gap-2">
      {box.mediaType === 'audio' ? (
        // eslint-disable-next-line jsx-a11y/media-has-caption -- es para buscar por dónde cortar
        <audio ref={ref} class="h-8 w-60" {...comun} />
      ) : (
        // eslint-disable-next-line jsx-a11y/media-has-caption -- es para buscar por dónde cortar
        <video
          ref={ref as { current: HTMLVideoElement | null }}
          class="h-24 max-w-44 bg-black"
          playsInline
          {...comun}
        />
      )}
      <button
        type="button"
        class={BTN}
        disabled={!sabida}
        onClick={() => cortar('ini', ref.current?.currentTime ?? 0)}
      >
        {t('slides.trim.startHere')}
      </button>
      <button
        type="button"
        class={BTN}
        disabled={!sabida}
        onClick={() => cortar('fin', dura - (ref.current?.currentTime ?? dura))}
      >
        {t('slides.trim.endHere')}
      </button>
      {campo('ini', t('slides.trim.start'))}
      {campo('fin', t('slides.trim.end'))}
      {sabida && (
        <span role="status" class="sytue-meta tabular-nums">
          {t('slides.trim.range', { from: reloj(de, props.locale), to: reloj(a, props.locale) })}
        </span>
      )}
    </div>
  );
}
