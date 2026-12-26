/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los botones de cámara, micrófono y pantalla, y qué aparato se usa: lo comparten emitir
 * desde aquí y la grabadora.
 */
import type { ComponentChildren, JSX } from 'preact';
import { useEffect, useId, useRef } from 'preact/hooks';
import { FieldGroup, Icon, IconButton, Select, cx } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import type { Fuentes } from '../client/useFuentes.js';

/** Lo que se va a ver, con la cámara en espejo como en cualquier previa propia. */
export function Previa({
  t,
  fuentes,
  children,
}: {
  t: T;
  fuentes: Fuentes;
  children?: ComponentChildren;
}): JSX.Element {
  const vista = useRef<HTMLVideoElement>(null);
  const { pantalla, camara } = fuentes;
  const enVista = pantalla ?? camara;
  useEffect(() => {
    if (vista.current) vista.current.srcObject = enVista ? new MediaStream([enVista]) : null;
  }, [enVista]);
  return (
    <>
      <div class="relative aspect-video overflow-hidden rounded-md bg-black">
        {/* oxlint-disable-next-line jsx-a11y/media-has-caption -- es la propia imagen de quien emite */}
        <video
          ref={vista}
          class={cx('h-full w-full object-contain', !pantalla && 'scale-x-[-1]')}
          autoplay
          muted
          playsInline
          aria-label={t('studio.browser.preview')}
        />
        {enVista ? null : (
          <div class="absolute inset-0 flex flex-col items-center justify-center gap-2 px-6 text-center text-white">
            <Icon name="camera" size={28} />
            <p class="text-sm">{t('studio.browser.noSource')}</p>
          </div>
        )}
        {children}
      </div>
      {/* También emitiendo: ahí se puede encender otra, y el navegador negarla. */}
      {fuentes.denegado ? (
        <p class="text-danger-text flex items-center gap-1 text-xs" role="alert">
          <Icon name="danger" size={12} />
          {t('studio.browser.denied')}
        </p>
      ) : null}
    </>
  );
}

export function BotonesDeFuentes({ t, fuentes: f }: { t: T; fuentes: Fuentes }): JSX.Element {
  const clase = (activo: boolean): string => cx('h-10 w-10', activo ? '' : 'text-text-muted');
  return (
    <div class="flex gap-1" role="group" aria-label={t('studio.browser.preview')}>
      <IconButton
        label={t('studio.browser.camera')}
        pressed={Boolean(f.camara)}
        class={clase(Boolean(f.camara))}
        onClick={() => void f.alternarCamara()}
      >
        <Icon name="camera" size={18} />
      </IconButton>
      <IconButton
        label={t('studio.browser.mic')}
        pressed={Boolean(f.micro)}
        class={clase(Boolean(f.micro))}
        onClick={() => void f.alternarMicro()}
      >
        <Icon name={f.micro ? 'microfono' : 'microfonoOff'} size={18} />
      </IconButton>
      <IconButton
        label={t('studio.browser.screen')}
        pressed={Boolean(f.pantalla)}
        class={clase(Boolean(f.pantalla))}
        onClick={() => void f.alternarPantalla()}
      >
        <Icon name="pantalla" size={18} />
      </IconButton>
    </div>
  );
}

/** Qué cámara y qué micrófono, y si el micrófono oye. Solo en la antesala. */
export function Aparatos({ t, fuentes: f }: { t: T; fuentes: Fuentes }): JSX.Element {
  return (
    <div class="flex flex-col gap-3">
      <div class="grid gap-3 sm:grid-cols-2">
        <Aparato
          t={t}
          rotulo={t('studio.browser.camera')}
          lista={f.camaras}
          valor={f.idCamara}
          alElegir={(id) => void f.elegirCamara(id)}
        />
        <Aparato
          t={t}
          rotulo={t('studio.browser.mic')}
          lista={f.micros}
          valor={f.idMicro}
          alElegir={(id) => void f.elegirMicro(id)}
        />
      </div>
      {f.micro ? (
        <div
          role="meter"
          aria-label={t('studio.level')}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={Math.round(f.nivel * 100)}
          class="bg-surface-sunken h-2 overflow-hidden rounded-full"
        >
          <div
            class="bg-success h-full rounded-full transition-[width] duration-75 motion-reduce:transition-none"
            style={{ width: `${Math.round(f.nivel * 100)}%` }}
          />
        </div>
      ) : null}
    </div>
  );
}

function Aparato({
  t,
  rotulo,
  lista,
  valor,
  alElegir,
}: {
  t: T;
  rotulo: string;
  lista: readonly MediaDeviceInfo[];
  valor: string;
  alElegir: (id: string) => void;
}): JSX.Element {
  // Sin permiso, el navegador da los aparatos sin id ni nombre: no hay qué elegir.
  const id = useId();
  const conocidos = lista.filter((d) => d.deviceId && d.deviceId !== 'default');
  return (
    <FieldGroup label={rotulo} htmlFor={id}>
      <Select
        id={id}
        value={valor}
        disabled={conocidos.length === 0}
        onChange={(e) => alElegir(e.currentTarget.value)}
        class="w-full"
      >
        <option value="">{t('studio.device.default')}</option>
        {conocidos.map((d, i) => (
          <option key={d.deviceId} value={d.deviceId}>
            {d.label || `${rotulo} ${i + 1}`}
          </option>
        ))}
      </Select>
    </FieldGroup>
  );
}
