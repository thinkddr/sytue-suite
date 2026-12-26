/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dos fotos lado a lado, para elegir cuál se queda. El zoom y el desplazamiento son los
 * mismos en las dos: lo que se compara es la misma cara o la misma esquina, y moverlas por
 * separado obligaba a buscarla dos veces.
 *
 * Con más de dos (un grupo de repetidas) es una eliminatoria: la que se queda se mide con
 * la siguiente, y solo al final se tira algo.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Button, cx, formatBytes, Icon, IconButton, Modal, usePointerDrag } from '@sytue/ui';
import { formatDateTime, type Locale } from '@sytue/i18n';
import { textoAlternativo, urlDeFoto, type Foto } from '../client/photosApi.js';
import { ampliarEn, ENCAJADA, mover, type Encuadre } from '../lib/encuadre.js';
import type { useT } from '../i18n/index.js';

/** Cuántas se comparan de una vez: con más, son demasiadas vueltas para decidir algo. */
export const MAX_COMPARAR = 10;

const PASO_ZOOM = 1.5;
const PASO_FLECHA = 0.1;

export function Comparar({
  t,
  locale,
  fotos,
  alCerrar,
  alQuedarse,
}: {
  t: ReturnType<typeof useT>;
  locale: Locale;
  /** De dos a `MAX_COMPARAR` (un grupo de repetidas puede traer más). */
  fotos: readonly Foto[];
  alCerrar: () => void;
  /** La elegida y las que sobran, que van a la papelera. */
  alQuedarse: (elegida: Foto, sobran: Foto[]) => void;
}): JSX.Element {
  // Quién está en cada lado, y la siguiente que falta por comparar.
  const [duelo, setDuelo] = useState<readonly Foto[]>(() => fotos.slice(0, 2));
  const [siguiente, setSiguiente] = useState(2);
  const [encuadre, setEncuadre] = useState<Encuadre>(ENCAJADA);
  const arrastre = usePointerDrag<{ desde: Encuadre; x: number; y: number; w: number; h: number }>({
    onMove: ({ data: d }, e) =>
      setEncuadre(mover(d.desde, (e.clientX - d.x) / d.w, (e.clientY - d.y) / d.h)),
  });

  const quedarse = (elegida: Foto) => {
    const nueva = fotos[siguiente];
    if (!nueva) {
      alQuedarse(
        elegida,
        fotos.filter((f) => f.id !== elegida.id),
      );
      return;
    }
    // La elegida no cambia de lado: solo entra la nueva donde estaba la otra.
    setDuelo(duelo.map((f) => (f.id === elegida.id ? f : nueva)));
    setSiguiente(siguiente + 1);
    setEncuadre(ENCAJADA);
  };

  const teclas: Record<string, () => void> = {
    '+': () => setEncuadre((e) => ampliarEn(e, PASO_ZOOM)),
    '-': () => setEncuadre((e) => ampliarEn(e, 1 / PASO_ZOOM)),
    '0': () => setEncuadre(ENCAJADA),
    ArrowLeft: () => setEncuadre((e) => mover(e, PASO_FLECHA, 0)),
    ArrowRight: () => setEncuadre((e) => mover(e, -PASO_FLECHA, 0)),
    ArrowUp: () => setEncuadre((e) => mover(e, 0, PASO_FLECHA)),
    ArrowDown: () => setEncuadre((e) => mover(e, 0, -PASO_FLECHA)),
  };

  return (
    <Modal
      open
      onClose={alCerrar}
      title={t('compare.title')}
      size="xl"
      headerActions={
        <span class="flex items-center gap-1">
          <IconButton label={t('compare.zoomOut')} size="sm" onClick={teclas['-']}>
            <Icon name="minus" size={16} />
          </IconButton>
          <IconButton label={t('compare.zoomIn')} size="sm" onClick={teclas['+']}>
            <Icon name="plus" size={16} />
          </IconButton>
          <IconButton label={t('viewer.zoomOut')} size="sm" onClick={teclas['0']}>
            <Icon name="fitPage" size={16} />
          </IconButton>
        </span>
      }
      footer={
        <>
          {/* Por cuál va: con seis fotos son cinco preguntas, y sin decirlo parece que no
              acaba nunca. Se anuncia al cambiar. */}
          {fotos.length > 2 ? (
            <span role="status" class="text-text-muted mr-auto text-sm tabular-nums">
              {t('compare.progress', { index: siguiente - 1, total: fotos.length - 1 })}
            </span>
          ) : null}
          <Button variant="ghost" onClick={alCerrar}>
            {t(fotos.length === 2 ? 'compare.keepBoth' : 'common.cancel')}
          </Button>
        </>
      }
    >
      {/* oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- los botones son las paradas de Tab; aquí solo se recogen sus atajos */}
      <div
        class="flex flex-col gap-3"
        onKeyDown={(e) => {
          const hacer = teclas[e.key];
          if (!hacer || e.ctrlKey || e.metaKey || e.altKey) return;
          e.preventDefault();
          hacer();
        }}
      >
        <ul class="grid gap-3 md:grid-cols-2">
          {duelo.map((f) => (
            <li key={f.id} class="flex min-w-0 flex-col gap-2">
              <div
                class={cx(
                  'bg-bg-subtle relative h-[24dvh] overflow-hidden rounded-md md:h-[max(12rem,calc(90dvh-22rem))]',
                  // Encajada, el dedo desplaza el diálogo: solo ampliada mueve la foto.
                  encuadre.z > 1 && 'cursor-grab touch-none active:cursor-grabbing',
                )}
                onWheel={(e) => {
                  e.preventDefault();
                  const r = e.currentTarget.getBoundingClientRect();
                  const x = (e.clientX - r.left) / r.width - 0.5;
                  const y = (e.clientY - r.top) / r.height - 0.5;
                  setEncuadre((v) => ampliarEn(v, Math.exp(-e.deltaY / 400), x, y));
                }}
                onPointerDown={(e) => {
                  const r = e.currentTarget.getBoundingClientRect();
                  arrastre.iniciarArrastre(e, {
                    desde: encuadre,
                    x: e.clientX,
                    y: e.clientY,
                    w: r.width,
                    h: r.height,
                  });
                }}
                onPointerMove={arrastre.onPointerMove}
                onPointerUp={arrastre.onPointerUp}
                onPointerCancel={arrastre.onPointerCancel}
                onLostPointerCapture={arrastre.onLostPointerCapture}
              >
                <img
                  src={urlDeFoto(f, 'grande')}
                  alt={textoAlternativo(f)}
                  draggable={false}
                  decoding="async"
                  class="h-full w-full object-contain select-none"
                  style={{
                    transform: `translate(${encuadre.x * 100}%, ${encuadre.y * 100}%) scale(${encuadre.z})`,
                  }}
                />
              </div>
              <p class="text-text-muted min-w-0 text-xs">
                <span class="text-text block truncate font-medium">{f.name}</span>
                <span class="tabular-nums">
                  {f.width} × {f.height} · {formatBytes(locale, f.sizeBytes)} ·{' '}
                  {formatDateTime(locale, f.takenAt)}
                </span>
              </p>
              <Button
                variant="secondary"
                size="sm"
                leadingIcon={<Icon name="check" />}
                onClick={() => quedarse(f)}
              >
                {t('dup.keep')}
              </Button>
            </li>
          ))}
        </ul>
        <p class="text-text-muted text-xs">{t('compare.keepHint')}</p>
      </div>
    </Modal>
  );
}
