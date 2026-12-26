/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los enlaces de un mensaje, leídos y no pulsados: qué dicen, a qué dominio van y la
 * dirección entera. En el teléfono no hay «pasar por encima» que lo enseñe. Aquí no hay
 * ningún enlace vivo: solo se copian.
 */
import type { JSX } from 'preact';
import { useMemo } from 'preact/hooks';
import { EmptyState, Button, Modal } from '@sytue/ui';
import { useI18n } from '@sytue/i18n/preact';
import type { T } from '../i18n/index.js';
import { enlacesDelCorreo } from '../lib/enlacesDelCorreo.js';
import { useCopiar } from './useCopiar.js';

export function EnlacesDelMensaje({
  t,
  mensaje,
  onClose,
}: {
  t: T;
  /** El HTML original y el texto; null = cerrado. */
  mensaje: { html: string; texto: string } | null;
  onClose: () => void;
}): JSX.Element {
  const copiar = useCopiar();
  const tc = useI18n().t;
  const enlaces = useMemo(
    () => (mensaje ? enlacesDelCorreo(mensaje.html, mensaje.texto) : []),
    [mensaje],
  );
  return (
    <Modal
      open={mensaje !== null}
      onClose={onClose}
      title={t('links.action')}
      size="lg"
      footer={
        <Button variant="secondary" onClick={onClose}>
          {t('common.close')}
        </Button>
      }
    >
      {enlaces.length === 0 ? (
        <EmptyState compact icon="link" title={t('links.empty')} />
      ) : (
        <ul class="divide-border border-border flex flex-col divide-y rounded-md border">
          {enlaces.map((e) => (
            <li key={e.url} class="flex flex-col gap-1 px-3 py-3">
              {e.texto ? (
                <p class="text-text-muted text-sm [overflow-wrap:anywhere]">{e.texto}</p>
              ) : null}
              <p class="text-text text-sm font-semibold [overflow-wrap:anywhere]">{e.dominio}</p>
              <p class="text-text-subtle font-mono text-xs break-all select-all">{e.url}</p>
              <span class="-ms-2 flex flex-wrap gap-1">
                <Button
                  size="sm"
                  variant="ghost"
                  aria-label={t('links.copyNamed', { domain: e.dominio })}
                  onClick={() => void copiar(e.url)}
                >
                  {tc('action.copy')}
                </Button>
                {e.limpia !== e.url ? (
                  <Button size="sm" variant="ghost" onClick={() => void copiar(e.limpia)}>
                    {t('links.copyClean')}
                  </Button>
                ) : null}
              </span>
            </li>
          ))}
        </ul>
      )}
    </Modal>
  );
}
