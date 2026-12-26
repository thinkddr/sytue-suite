/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Personalizar»: el orden de las apps del lanzador y cuáles no se quieren ver. Con
 * botones y no arrastrando: es lo mismo con el dedo, con el teclado y con un lector de
 * pantalla. Cada cambio se aplica y se guarda al momento.
 */
import { translate, type Locale } from '@sytue/i18n';
import { Button, Icon, IconButton, Modal, ProductIcon, cx } from '@sytue/ui';
import { useState } from 'preact/hooks';
import { useT } from '../i18n/index.js';
import type { AppDelLanzador } from '../lib/lanzador.js';
import { moverApp, ordenarApps, type OrdenDeApps } from '../lib/personal.js';

export function PersonalizarApps({
  locale,
  apps,
  orden,
  onChange,
  onClose,
}: {
  locale: Locale;
  apps: readonly AppDelLanzador[];
  orden: OrdenDeApps;
  onChange: (o: OrdenDeApps) => void;
  onClose: () => void;
}) {
  const t = useT(locale);
  const [dicho, setDicho] = useState('');
  const claves = ordenarApps(
    apps.map((a) => a.key),
    orden.orden,
  );
  const nombre = (k: string): string => apps.find((a) => a.key === k)?.name ?? k;

  const puesto = (clave: string, lista: readonly string[]): string =>
    t('customize.moved', {
      name: nombre(clave),
      position: lista.indexOf(clave) + 1,
      total: lista.length,
    });

  function mover(clave: string, paso: -1 | 1): void {
    const nuevo = moverApp(claves, clave, paso);
    onChange({ ...orden, orden: nuevo });
    setDicho(puesto(clave, nuevo));
  }

  function alternar(clave: string): void {
    const oculta = orden.ocultas.includes(clave);
    onChange({
      ...orden,
      ocultas: oculta ? orden.ocultas.filter((k) => k !== clave) : [...orden.ocultas, clave],
    });
    setDicho(oculta ? puesto(clave, claves) : `${nombre(clave)}: ${t('customize.hidden')}`);
  }

  return (
    <Modal
      open
      onClose={onClose}
      title={t('launcher.customize')}
      footer={
        <>
          {/* Siempre puesto: si desapareciera al pulsarlo, el foco se iría con él. */}
          <Button
            variant="ghost"
            onClick={() => {
              onChange({ orden: [], ocultas: [] });
              setDicho(translate(locale, 'action.done'));
            }}
          >
            {t('customize.reset')}
          </Button>
          <Button onClick={onClose}>{translate(locale, 'action.done')}</Button>
        </>
      }
    >
      <p class="text-text-muted mb-3 text-sm">{t('customize.intro')}</p>
      <p role="status" class="sr-only">
        {dicho}
      </p>
      <ul class="divide-border divide-y">
        {claves.map((k, i) => {
          const app = apps.find((a) => a.key === k)!;
          const oculta = orden.ocultas.includes(k);
          return (
            <li key={k} class="flex items-center gap-2 py-1.5">
              <span class={cx('shrink-0', oculta && 'opacity-50 grayscale')}>
                <ProductIcon appKey={app.key} size={24} />
              </span>
              <span class="min-w-0 flex-1">
                <span class="text-text block truncate text-sm font-medium">{app.name}</span>
                {oculta ? (
                  <span class="text-text-muted block text-xs">{t('customize.hidden')}</span>
                ) : null}
              </span>
              {/* En los extremos se quedan, apagados pero enfocables: con `disabled` el foco se
                  perdería al llegar arriba pulsando «Subir». */}
              <IconButton
                label={t('customize.up', { name: app.name })}
                aria-disabled={i === 0}
                class={cx(i === 0 && 'opacity-40')}
                onClick={() => i > 0 && mover(k, -1)}
              >
                <Icon name="chevronUp" />
              </IconButton>
              <IconButton
                label={t('customize.down', { name: app.name })}
                aria-disabled={i === claves.length - 1}
                class={cx(i === claves.length - 1 && 'opacity-40')}
                onClick={() => i < claves.length - 1 && mover(k, 1)}
              >
                <Icon name="chevronDown" />
              </IconButton>
              <IconButton
                label={t(oculta ? 'customize.show' : 'customize.hide', { name: app.name })}
                onClick={() => alternar(k)}
              >
                <Icon name={oculta ? 'ojoOff' : 'ojo'} />
              </IconButton>
            </li>
          );
        })}
      </ul>
    </Modal>
  );
}
