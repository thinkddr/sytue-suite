/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * ShareDialog — el enlace del vídeo y, si es público o no listado, el código de
 * inserción (el mismo `<iframe>` que da el oEmbed). Para un vídeo de organización o
 * de personas se dice claro que el enlace solo abre a quien ya puede verlo: quien
 * comparte no debe creer que ha abierto el vídeo a quien lo recibe.
 */
import type { JSX } from 'preact';
import { useId } from 'preact/hooks';
import { useState } from 'preact/hooks';
import { Button, Checkbox, Icon, Input, Modal, Select, Textarea, useToast } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { duracion } from '../lib/formato.js';
import { ANCHOS, codigoDeInsercion, medidas, urlConOpciones } from '../lib/incrustar.js';
import { enlaceEn } from '../lib/marcas.js';
import { rutaPublica } from '../lib/rutas.js';
import type { Video } from '../lib/tipos.js';

export function ShareDialog({
  t,
  video,
  segundo = 0,
  abierto,
  cerrar,
}: {
  t: T;
  video: Video;
  /** Por dónde iba el vídeo al pulsar «Compartir»: ofrece «Empezar en…» si no es 0. */
  segundo?: number;
  abierto: boolean;
  cerrar: () => void;
}): JSX.Element {
  const id = useId();
  const toast = useToast();
  const [enMomento, setEnMomento] = useState(false);
  const origen = typeof location === 'undefined' ? '' : location.origin;
  const base = origen + rutaPublica(`/watch/${video.id}`);
  const momento = Math.floor(segundo);
  // «Empezar en 1:23»: el mismo enlace con «?t=83», que la página de ver respeta.
  const enlace = enMomento && momento > 0 ? enlaceEn(base, momento) : base;
  const abierta = video.visibility === 'public' || video.visibility === 'unlisted';
  const [autoplay, setAutoplay] = useState(false);
  const [bucle, setBucle] = useState(false);
  const [ancho, setAncho] = useState<number>(ANCHOS[0]);
  // «Empezar en…» es del enlace y del código: se comparte el mismo momento.
  const codigo = codigoDeInsercion(
    urlConOpciones(origen + rutaPublica(`/embed/${video.id}`), {
      inicio: enMomento ? momento : 0,
      autoplay,
      bucle,
    }),
    video.title,
    video.width,
    video.height,
    ancho,
  );
  const copiar = async (texto: string): Promise<void> => {
    try {
      await navigator.clipboard.writeText(texto);
      toast.notify({ tone: 'success', title: t('share.copied') });
    } catch {
      // Sin permiso de portapapeles el texto sigue ahí, seleccionable.
    }
  };
  return (
    <Modal open={abierto} onClose={cerrar} title={t('share.title')} size="md">
      <div class="flex flex-col gap-5">
        <div class="flex flex-col gap-1.5">
          <label for={`${id}-enlace`} class="text-text text-sm font-semibold">
            {t('share.link')}
          </label>
          {/* En el teléfono, el enlace a todo el ancho y el botón debajo: al lado, el
              campo se quedaba en 174 px para 262 de enlace. */}
          <div class="flex gap-2 max-md:flex-col">
            <Input
              id={`${id}-enlace`}
              value={enlace}
              readOnly
              onFocus={(e) => e.currentTarget.select()}
              class="min-w-0 flex-1"
            />
            <Button
              variant="primary"
              leadingIcon={<Icon name="link" size={16} />}
              onClick={() => void copiar(enlace)}
            >
              {t('share.copyLink')}
            </Button>
          </div>
          {momento > 0 ? (
            <Checkbox
              label={t('share.startAt', { time: duracion(momento * 1000) })}
              checked={enMomento}
              onChange={(e: Event) => setEnMomento((e.target as HTMLInputElement).checked)}
            />
          ) : null}
          {abierta ? null : <p class="text-text-muted text-xs">{t('share.restricted')}</p>}
        </div>
        <div class="flex flex-col gap-1.5">
          <label for={`${id}-codigo`} class="text-text text-sm font-semibold">
            {t('share.embed')}
          </label>
          {abierta ? (
            <>
              <div class="flex flex-wrap items-center gap-x-5 gap-y-2">
                <Checkbox
                  label={t('share.embedAutoplay')}
                  checked={autoplay}
                  onChange={(e: Event) => setAutoplay((e.target as HTMLInputElement).checked)}
                />
                <Checkbox
                  label={t('share.embedLoop')}
                  checked={bucle}
                  onChange={(e: Event) => setBucle((e.target as HTMLInputElement).checked)}
                />
                <Select
                  aria-label={t('share.embedSize')}
                  value={String(ancho)}
                  onChange={(e) => setAncho(Number(e.currentTarget.value))}
                >
                  {ANCHOS.map((w) => (
                    <option key={w} value={w}>
                      {`${w} × ${medidas(video.width, video.height, w).h}`}
                    </option>
                  ))}
                </Select>
              </div>
              <Textarea
                id={`${id}-codigo`}
                value={codigo}
                readOnly
                rows={3}
                class="font-mono text-xs"
                onFocus={(e) => e.currentTarget.select()}
              />
              <Button
                variant="secondary"
                class="self-start"
                leadingIcon={<Icon name="code" size={16} />}
                onClick={() => void copiar(codigo)}
              >
                {t('share.copyEmbed')}
              </Button>
            </>
          ) : (
            <p class="text-text-muted text-sm">{t('share.embedOnlyOpen')}</p>
          )}
        </div>
      </div>
    </Modal>
  );
}
