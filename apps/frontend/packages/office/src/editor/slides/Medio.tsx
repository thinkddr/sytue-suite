/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El vídeo y el audio de una diapositiva al presentar: el reproductor del navegador, con sus
 * subtítulos y su recorte (recorteMedio.ts). En el editor y las miniaturas no se reproducen.
 */
import type { CSSProperties, JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { useT } from '../context';
import type { SlideBox } from '../types';
import { stripHtml } from '../sheets/format';
import { recorteDeMedio, useRecorteDeMedio } from './recorteMedio';
import { sanitizeTracks, trackLabel, trackSrc } from './subtitulos';

/** El envoltorio corta la propagación de click/mousedown para que USAR el reproductor no pase
 *  de diapositiva ni el overlay le robe el foco (esos son los eventos que el overlay escucha).
 *  El mazo se sigue recorriendo con teclado. */
export function ReproductorDeMedio(props: { box: SlideBox; style: CSSProperties }): JSX.Element {
  const { box } = props;
  const loop = box.loop === true;
  return (
    // eslint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-static-element-interactions -- técnico: aislar el reproductor del overlay
    <div
      class="h-full w-full"
      style={props.style}
      onMouseDown={(e) => e.stopPropagation()}
      onClick={(e) => e.stopPropagation()}
    >
      {box.mediaType !== 'audio' ? (
        <Video box={box} loop={loop} />
      ) : sanitizeTracks(box.tracks).length > 0 ? (
        <AudioConSubtitulos box={box} loop={loop} />
      ) : (
        <Audio box={box} loop={loop} />
      )}
    </div>
  );
}

function Audio({ box, loop }: { box: SlideBox; loop: boolean }): JSX.Element {
  const ref = useRef<HTMLAudioElement>(null);
  const recorte = recorteDeMedio(box);
  useRecorteDeMedio(ref, recorte, loop);
  return (
    <div class="grid h-full w-full place-items-center">
      {/* eslint-disable-next-line jsx-a11y/media-has-caption -- medio insertado por el usuario sin subtítulos */}
      <audio
        ref={ref}
        src={box.src ?? ''}
        class="w-full max-w-full"
        controls={box.controls !== false}
        autoPlay={box.autoplay === true}
        loop={loop && !recorte}
      />
    </div>
  );
}

function Video({ box, loop }: { box: SlideBox; loop: boolean }): JSX.Element {
  const ref = useRef<HTMLVideoElement>(null);
  const recorte = recorteDeMedio(box);
  useRecorteDeMedio(ref, recorte, loop);
  const solo = box.autoplay === true;
  return (
    // eslint-disable-next-line jsx-a11y/media-has-caption -- sin subtítulos, o con ellos en los <track>
    <video
      ref={ref}
      src={box.src ?? ''}
      poster={box.poster}
      class="h-full w-full object-contain"
      controls={box.controls !== false}
      autoPlay={solo}
      muted={solo}
      loop={loop && !recorte}
      playsInline
    >
      {sanitizeTracks(box.tracks).map((tr) => (
        <track
          key={tr.lang}
          kind="subtitles"
          srcLang={tr.lang}
          label={trackLabel(tr)}
          src={trackSrc(tr.vtt)}
          default={tr.default === true}
        />
      ))}
    </video>
  );
}

/** Audio con sus subtítulos: un `<audio>` no pinta pistas de texto, así que se leen las de
 *  su `<track>` y la línea activa se escribe debajo del reproductor (como texto, nunca
 *  como HTML). Con varias pistas, un selector (la de por defecto o la primera al empezar). */
function AudioConSubtitulos(props: { box: SlideBox; loop: boolean }): JSX.Element {
  const t = useT();
  const tracks = sanitizeTracks(props.box.tracks);
  const [lang, setLang] = useState((tracks.find((x) => x.default) ?? tracks[0])?.lang ?? '');
  const [cue, setCue] = useState('');
  const ref = useRef<HTMLAudioElement>(null);
  useRecorteDeMedio(ref, recorteDeMedio(props.box), props.loop);
  useEffect(() => {
    const list = Array.from(ref.current?.textTracks ?? []);
    for (const tt of list) tt.mode = tt.language === lang ? 'hidden' : 'disabled';
    const tt = list.find((x) => x.language === lang);
    if (!tt) {
      setCue('');
      return;
    }
    const on = (): void =>
      setCue(
        stripHtml(
          Array.from(tt.activeCues ?? [])
            .map((c) => ('text' in c ? String(c.text) : ''))
            .join('\n'),
        ),
      );
    tt.addEventListener('cuechange', on);
    on();
    return () => tt.removeEventListener('cuechange', on);
  }, [lang, tracks.length]);
  return (
    <div class="flex h-full w-full flex-col items-center justify-center gap-1">
      {/* eslint-disable-next-line jsx-a11y/media-has-caption -- las pistas van en los <track> de abajo */}
      <audio
        ref={ref}
        src={props.box.src ?? ''}
        class="w-full max-w-full"
        controls={props.box.controls !== false}
        autoPlay={props.box.autoplay === true}
        loop={props.loop && !recorteDeMedio(props.box)}
      >
        {tracks.map((tr) => (
          <track
            key={tr.lang}
            kind="subtitles"
            srcLang={tr.lang}
            label={trackLabel(tr)}
            src={trackSrc(tr.vtt)}
          />
        ))}
      </audio>
      <div class="flex min-h-5 items-center gap-2">
        {tracks.length > 1 && (
          <select
            class="border-border bg-surface text-text h-6 rounded-sm border px-1 text-xs"
            aria-label={t('slides.subs')}
            value={lang}
            onChange={(e) => setLang(e.currentTarget.value)}
          >
            <option value="">{t('slides.subs.off')}</option>
            {tracks.map((tr) => (
              <option key={tr.lang} value={tr.lang}>
                {trackLabel(tr)}
              </option>
            ))}
          </select>
        )}
        <span aria-live="off" class="text-center text-sm whitespace-pre-line">
          {cue}
        </span>
      </div>
    </div>
  );
}
