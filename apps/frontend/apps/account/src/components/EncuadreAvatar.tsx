/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * EncuadreAvatar — elegir qué parte de una foto queda en el avatar antes de subirla.
 *
 * El recorte automático va al centro, y en una foto vertical de cuerpo entero el centro
 * es la camisa. Se arrastra la foto dentro del círculo, y los tres deslizadores hacen lo
 * mismo sin arrastrar (WCAG 2.5.7): con el teclado son las flechas de siempre, y un lector
 * de pantalla los anuncia con su valor. El acercamiento no mueve lo que está en el centro.
 *
 * Aquí no se recorta nada: se pinta la foto con CSS en porcentajes del círculo y se
 * devuelve un `Encuadre`, que aplica `fileToAvatarDataUri` sobre la original.
 */
import type { JSX } from 'preact';
import { useEffect, useId, useState } from 'preact/hooks';
import {
  ConfirmDialog,
  ENCUADRE_CENTRADO,
  ZOOM_MAXIMO,
  encuadreEn,
  recorteDe,
  usePointerDrag,
  type Encuadre,
  type FotoPorEncuadrar,
} from '@sytue/ui';
import type { T } from '../i18n/index.js';

export function EncuadreAvatar({
  t,
  file,
  busy,
  onUsar,
  onCancelar,
  onFallo,
}: FotoPorEncuadrar & { t: T }): JSX.Element {
  const id = useId();
  const [url, setUrl] = useState('');
  const [foto, setFoto] = useState<{ w: number; h: number } | null>(null);
  const [encuadre, setEncuadre] = useState<Encuadre>(ENCUADRE_CENTRADO);

  useEffect(() => {
    const u = URL.createObjectURL(file);
    setUrl(u);
    setFoto(null);
    setEncuadre(ENCUADRE_CENTRADO);
    return () => URL.revokeObjectURL(u);
  }, [file]);

  // El arrastre parte del encuadre que había al apretar: sumar deltas sobre el del último
  // movimiento acumularía el error de cada tope.
  const { iniciarArrastre, onPointerMove, onPointerUp, onPointerCancel, onLostPointerCapture } =
    usePointerDrag<{ desde: Encuadre; ancho: number }>({
      onMove: ({ data, dxRaw, dyRaw }) => {
        if (!foto) return;
        const r = recorteDe(foto.w, foto.h, data.desde);
        const k = r.lado / data.ancho;
        setEncuadre(
          encuadreEn(foto.w, foto.h, data.desde.zoom, r.sx - dxRaw * k, r.sy - dyRaw * k),
        );
      },
      onCancel: ({ desde }) => setEncuadre(desde),
    });

  function acercar(zoom: number): void {
    if (!foto) return;
    const r = recorteDe(foto.w, foto.h, encuadre);
    const nuevo = recorteDe(foto.w, foto.h, { ...encuadre, zoom });
    const d = (r.lado - nuevo.lado) / 2;
    setEncuadre(encuadreEn(foto.w, foto.h, zoom, r.sx + d, r.sy + d));
  }

  const r = foto ? recorteDe(foto.w, foto.h, encuadre) : null;
  const pct = (n: number): string => `${Math.round(n * 100)} %`;

  const deslizador = (
    clave: 'zoom' | 'x' | 'y',
    rotulo: string,
    min: number,
    max: number,
    recorrido: number,
  ): JSX.Element => (
    <div class="flex flex-col gap-1">
      <label for={`${id}-${clave}`} class="text-text text-sm font-semibold">
        {rotulo}
      </label>
      <input
        id={`${id}-${clave}`}
        type="range"
        min={min}
        max={max}
        step={0.01}
        value={encuadre[clave]}
        disabled={!foto || busy || recorrido <= 0}
        aria-valuetext={pct(encuadre[clave])}
        onInput={(e) => {
          const n = Number(e.currentTarget.value);
          if (clave === 'zoom') acercar(n);
          else setEncuadre((v) => ({ ...v, [clave]: n }));
        }}
        class="accent-primary sytue-focus-ring w-full rounded-full disabled:opacity-40 pointer-coarse:min-h-[max(44px,2.75rem)]"
      />
    </div>
  );

  return (
    <ConfirmDialog
      open
      title={t('crop.title')}
      confirmLabel={t('crop.use')}
      confirmDisabled={!foto}
      busy={busy}
      onConfirm={() => onUsar(encuadre)}
      onClose={onCancelar}
    >
      <p class="text-text-muted text-sm">{t('crop.hint')}</p>
      {/* `touch-none`: con el dedo, arrastrar la foto no desplaza el diálogo. */}
      <div
        data-encuadre
        class="bg-bg-subtle ring-border relative mx-auto aspect-square w-56 max-w-full cursor-grab touch-none overflow-hidden rounded-full ring-1 select-none active:cursor-grabbing"
        onPointerDown={(e) => {
          if (!foto || busy) return;
          iniciarArrastre(e, {
            desde: encuadre,
            ancho: e.currentTarget.getBoundingClientRect().width || 224,
          });
        }}
        onPointerMove={onPointerMove}
        onPointerUp={onPointerUp}
        onPointerCancel={onPointerCancel}
        onLostPointerCapture={onLostPointerCapture}
      >
        {url ? (
          <img
            src={url}
            // Decorativa: lo que se elige lo dicen los deslizadores, y la foto es la
            // que la persona acaba de escoger.
            alt=""
            draggable={false}
            onLoad={(e) => {
              const { naturalWidth: w, naturalHeight: h } = e.currentTarget;
              if (w > 0 && h > 0) setFoto({ w, h });
              else onFallo();
            }}
            onError={onFallo}
            class="pointer-events-none absolute max-w-none"
            style={
              r && foto
                ? {
                    width: `${(foto.w / r.lado) * 100}%`,
                    left: `${(-r.sx / r.lado) * 100}%`,
                    top: `${(-r.sy / r.lado) * 100}%`,
                  }
                : { visibility: 'hidden' }
            }
          />
        ) : null}
      </div>
      {deslizador('zoom', t('crop.zoom'), 1, ZOOM_MAXIMO, 1)}
      {deslizador('x', t('crop.x'), 0, 1, foto && r ? foto.w - r.lado : 0)}
      {deslizador('y', t('crop.y'), 0, 1, foto && r ? foto.h - r.lado : 0)}
    </ConfirmDialog>
  );
}
