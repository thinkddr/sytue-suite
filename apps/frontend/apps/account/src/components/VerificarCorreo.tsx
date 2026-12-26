/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Si el correo de acceso está verificado, y pedir otra vez el enlace si no lo está.
 *
 * La ficha decía «Verificado» siempre, lo estuviera o no. Ahora lo dice `/me`; sin ese dato
 * (un Sytue ID de antes, o una lectura fallida) no se afirma ninguna de las dos cosas.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Button, FieldHint, InlineHelp } from '@sytue/ui';
import { sesionCaida } from '@sytue/auth';
import type { T } from '../i18n/index.js';
import { VolverAEntrar } from '@sytue/shell';

type Estado = 'quieto' | 'enviando' | 'enviado' | 'fallo' | 'muchos' | 'duda' | 'sesion';

export function VerificarCorreo({
  t,
  verificado,
  releer,
}: {
  t: T;
  verificado: boolean | undefined;
  /** Vuelve a leer `/me`: el enlace se abre en otra pestaña. */
  releer: () => Promise<unknown>;
}): JSX.Element {
  const [estado, setEstado] = useState<Estado>('quieto');

  async function enviar(): Promise<void> {
    setEstado('enviando');
    const res = await fetch('/api/email/verify', { method: 'POST' }).catch(() => null);
    // Sin red, o cortado por el camino: puede haber salido. Pedir otro a ciegas gasta un
    // intento y deja dos enlaces en el buzón sin saber cuál vale.
    if (!res || res.status === 502 || res.status === 504) setEstado('duda');
    else if (res.ok) {
      const d = (await res.json().catch(() => ({}))) as { verified?: boolean };
      // Ya lo estaba: se verificó en otra pestaña mientras esta seguía abierta.
      if (d.verified) await releer();
      setEstado(d.verified ? 'quieto' : 'enviado');
    } else if (await sesionCaida(res)) setEstado('sesion');
    else setEstado(res.status === 429 ? 'muchos' : 'fallo');
  }

  if (verificado !== false)
    return (
      <FieldHint>{t(verificado ? 'profile.email.hint' : 'profile.email.hint_plain')}</FieldHint>
    );
  return (
    <div class="flex flex-col gap-2">
      <InlineHelp
        tone="warning"
        live="off"
        action={
          <Button
            variant="secondary"
            size="sm"
            disabled={estado === 'enviando'}
            onClick={() => void enviar()}
          >
            {t('verify.send')}
          </Button>
        }
      >
        {t('verify.pending')}
      </InlineHelp>
      <div role="status" class="text-sm empty:hidden">
        {estado === 'fallo' ? (
          <p class="text-danger-text">{t('verify.failed')}</p>
        ) : estado === 'enviado' ? (
          <p class="text-success-text">{t('verify.sent')}</p>
        ) : estado === 'duda' ? (
          <p class="text-warning-text">{t('verify.unknown')}</p>
        ) : estado === 'muchos' ? (
          <p class="text-danger-text">{t('security.too_many')}</p>
        ) : estado === 'sesion' ? (
          <VolverAEntrar motivo={t('security.session_expired')} reautenticar={false} />
        ) : null}
      </div>
    </div>
  );
}
