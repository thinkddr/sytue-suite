/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * DownloadDialog — «Descargar» en Ver: el original tal como se subió y, debajo,
 * «Convertir a otro formato» con una fila por formato (MP4, WebM, MOV, MKV, GIF, MP3,
 * M4A, Opus) y lo que se puede hacer con cada uno según cómo va: convertir, esperar,
 * descargar (con su tamaño) o reintentar. La misma hoja que la nativa (ADR 0061).
 *
 * Es un diálogo y no un menú de acciones: cada fila lleva su nota, su estado y su
 * botón, que en un `role=menu` no caben. En el teléfono, el `Modal` ya es una hoja
 * inferior. Lo que cambia sin que nadie lo toque —el sondeo que pasa una conversión
 * a lista o a fallida— se dice también en voz alta (región viva).
 *
 * Lo que se baja lleva nombre: `?download=<título><extensión>`, y el servicio contesta
 * con `Content-Disposition`. Sin la lista (sin permiso para convertir, en la bóveda)
 * queda solo el original.
 */
import type { JSX } from 'preact';
import { useId, useRef } from 'preact/hooks';
import { Button, Icon, Modal, Skeleton, Spinner, cx, formatBytes } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import type { T } from '../i18n/index.js';
import {
  conNombre,
  etiquetaDelOriginal,
  filasDe,
  nombreDeDescarga,
  notaDe,
  type Fila,
} from '../lib/conversiones.js';
import { urlDeMedia } from '../lib/rutas.js';
import type { Video } from '../lib/tipos.js';
import { useConversiones } from './useConversiones.js';

const FILA = 'flex flex-wrap items-center gap-x-3 gap-y-2 py-3';

export function DownloadDialog({
  t,
  locale,
  video,
  original,
  abierto,
  cerrar,
}: {
  t: T;
  locale: Locale;
  video: Video;
  /** La URL del original (ya por el proxy de /media). */
  original: string;
  abierto: boolean;
  cerrar: () => void;
}): JSX.Element {
  const id = useId();
  const conv = useConversiones(t, locale, video.id, abierto);
  const filas = useRef(new Map<string, HTMLLIElement>());
  const { datos } = conv;

  // El botón pulsado desaparece («Convirtiendo…»): el foco pasa a su fila, que sigue
  // ahí, en vez de perderse en el documento.
  const pedir = (f: Fila): void => {
    void conv.convertir(f.formato);
    requestAnimationFrame(() => filas.current.get(f.formato.format)?.focus());
  };

  return (
    <Modal open={abierto} onClose={cerrar} title={t('watch.download')} size="md">
      <div class="flex flex-col gap-5">
        <div class={cx(FILA, 'pt-0')}>
          <span class="text-text-subtle shrink-0" aria-hidden="true">
            <Icon name="video" size={20} />
          </span>
          <div class="min-w-[10rem] flex-1">
            <p class="text-text text-sm font-semibold">
              {etiquetaDelOriginal(t, datos?.original ?? null)}
            </p>
            <p class="text-text-muted text-xs">{t('convert.originalHint')}</p>
          </div>
          <Button
            variant="primary"
            size="sm"
            href={conNombre(
              original,
              nombreDeDescarga(video.title, datos?.original.extension ?? ''),
            )}
            leadingIcon={<Icon name="download" size={16} />}
          >
            {t('watch.download')}
          </Button>
        </div>

        {conv.fallo === 'oculto' ? null : (
          <section aria-labelledby={`${id}-titulo`} class="border-border border-t pt-4">
            <h3 id={`${id}-titulo`} class="text-text text-sm font-semibold">
              {t('convert.title')}
            </h3>
            <p class="text-text-muted mt-1 text-xs">{t('convert.hint')}</p>
            {conv.fallo === 'error' ? (
              <div class="mt-3 flex flex-wrap items-center gap-3">
                <p class="text-text-muted text-sm" role="status">
                  {t('errors.description')}
                </p>
                <Button variant="secondary" size="sm" onClick={conv.cargar}>
                  {t('errors.retry')}
                </Button>
              </div>
            ) : !datos ? (
              <div
                class="mt-3 flex flex-col gap-3"
                role="status"
                aria-busy="true"
                aria-label={t('player.loading')}
              >
                <Skeleton height="2.25rem" />
                <Skeleton height="2.25rem" />
                <Skeleton height="2.25rem" />
              </div>
            ) : (
              <ul class="divide-border mt-1 divide-y">
                {filasDe(datos).map((f) => (
                  <li
                    key={f.formato.format}
                    ref={(el) => {
                      if (el) filas.current.set(f.formato.format, el);
                      else filas.current.delete(f.formato.format);
                    }}
                    tabIndex={-1}
                    class={cx(FILA, 'sytue-focus-ring -mx-2 rounded-md px-2')}
                  >
                    <FilaDeFormato
                      t={t}
                      locale={locale}
                      fila={f}
                      titulo={video.title}
                      ocupado={conv.ocupados.has(f.formato.format)}
                      pedir={() => pedir(f)}
                    />
                  </li>
                ))}
              </ul>
            )}
          </section>
        )}
        <p class="sr-only" role="status" aria-live="polite">
          {conv.anuncio}
        </p>
      </div>
    </Modal>
  );
}

function FilaDeFormato({
  t,
  locale,
  fila: { formato: f, estado },
  titulo,
  ocupado,
  pedir,
}: {
  t: T;
  locale: Locale;
  fila: Fila;
  titulo: string;
  ocupado: boolean;
  pedir: () => void;
}): JSX.Element {
  const apagada = estado.tipo === 'sinSonido';
  const nota = apagada ? t('convert.noAudio') : notaDe(t, f);
  let accion: JSX.Element | null = null;
  if (estado.tipo === 'convertir' || estado.tipo === 'fallo') {
    const reintentar = estado.tipo === 'fallo';
    accion = (
      <>
        {reintentar ? (
          <span class="text-danger-text flex items-center gap-1 text-xs">
            <Icon name="warning" size={14} />
            {t('convert.failed')}
          </span>
        ) : null}
        <Button
          variant="secondary"
          size="sm"
          disabled={ocupado}
          aria-label={`${reintentar ? t('errors.retry') : t('convert.start')} · ${f.name}`}
          onClick={pedir}
        >
          {reintentar ? t('errors.retry') : t('convert.start')}
        </Button>
      </>
    );
  } else if (estado.tipo === 'convirtiendo') {
    accion = (
      <span class="text-text-muted flex h-8 items-center gap-2 text-sm">
        <span aria-hidden="true" class="inline-flex">
          <Spinner size={16} />
        </span>
        {t('convert.converting')}
      </span>
    );
  } else if (estado.tipo === 'listo') {
    const tam = formatBytes(locale, estado.bytes);
    const url = urlDeMedia(estado.url);
    accion = (
      <>
        <span class="text-text-muted text-xs tabular-nums">{tam}</span>
        {url ? (
          <Button
            variant="secondary"
            size="sm"
            href={conNombre(url, nombreDeDescarga(titulo, f.extension))}
            aria-label={`${t('watch.download')} · ${f.name} · ${tam}`}
            leadingIcon={<Icon name="download" size={16} />}
          >
            {t('watch.download')}
          </Button>
        ) : (
          <span class="text-text-muted text-sm">{t('convert.ready')}</span>
        )}
      </>
    );
  }
  return (
    <>
      <div class="min-w-[10rem] flex-1">
        {/* Apagada con el color del texto secundario, no con opacidad: la nota que dice
            por qué tiene que seguir leyéndose (contraste AA). */}
        <p class={cx('text-sm font-semibold', apagada ? 'text-text-subtle' : 'text-text')}>
          {f.name}
        </p>
        {nota ? <p class="text-text-muted text-xs">{nota}</p> : null}
      </div>
      {accion ? <div class="ms-auto flex shrink-0 items-center gap-2">{accion}</div> : null}
    </>
  );
}
