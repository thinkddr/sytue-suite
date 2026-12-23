/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * ReenviarInvitacion — vuelve a mandar una invitación pendiente.
 *
 * Es invitar otra vez con el mismo rol y el mismo buzón: Sytue ID sustituye la que
 * había, así que el enlace anterior deja de valer y el plazo empieza de nuevo. Se
 * confirma porque sale un correo a alguien de fuera.
 */
import { useState } from 'preact/hooks';
import { Button, ConfirmDialog, useToast } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { useT } from '../i18n/index.js';
import { useTHerramientas } from '../i18n/herramientas/index.js';
import type { PendingInvitation } from '../lib/admin.js';
import { roleLabelKey } from '../lib/format.js';
import { volverAEntrarSinSesion } from '../lib/reautenticar.js';
import { motivoDeStatus } from './EstadoDeCarga.js';

export default function ReenviarInvitacion({
  invitacion: inv,
  locale,
  disabled,
  onHecho,
}: {
  invitacion: PendingInvitation;
  locale: Locale;
  disabled: boolean;
  /** Relee la lista: la invitación tiene otro plazo, o ya no está. */
  onHecho: () => Promise<void>;
}) {
  const t = useT(locale);
  const th = useTHerramientas(locale);
  const toast = useToast();
  const [abierto, setAbierto] = useState(false);
  const [enviando, setEnviando] = useState(false);

  async function reenviar() {
    if (enviando) return;
    setEnviando(true);
    let status = 0;
    try {
      const res = await fetch('/api/admin/invitations', {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({
          email: inv.email,
          role: inv.role,
          mailbox_local: inv.mailbox_local ?? '',
        }),
      });
      if (await volverAEntrarSinSesion(res)) return;
      status = res.status;
    } catch {
      // Sin respuesta: el aviso de abajo.
    } finally {
      setEnviando(false);
    }
    setAbierto(false);
    if (status >= 200 && status < 300) {
      toast.notify({
        tone: 'success',
        title: t('users.toast.invited'),
        description: th('herr.reenviar.hecha', { email: inv.email }),
      });
    } else if (status === 503) {
      // Sytue ID la guardó y el correo no salió: el enlace viejo ya no vale igualmente.
      toast.notify({
        tone: 'warning',
        title: t('users.toast.inviteNotSent'),
        description: t('users.toast.inviteNotSentHint'),
      });
    } else {
      toast.notify({
        tone: 'danger',
        title: th('herr.reenviar.fallo'),
        description:
          status === 409
            ? t('users.toast.alreadyMember')
            : status === 403
              ? t('users.toast.roleForbidden')
              : motivoDeStatus(status, th),
      });
    }
    await onHecho();
  }

  return (
    <>
      <Button
        size="sm"
        variant="ghost"
        disabled={disabled}
        aria-label={`${th('herr.reenviar.accion')}: ${inv.email}`}
        onClick={() => setAbierto(true)}
      >
        {th('herr.reenviar.accion')}
      </Button>
      <ConfirmDialog
        open={abierto}
        onClose={() => setAbierto(false)}
        onConfirm={() => void reenviar()}
        title={th('herr.reenviar.titulo')}
        confirmLabel={th('herr.reenviar.accion')}
        busy={enviando}
      >
        <p class="text-text-muted text-sm leading-relaxed">
          {th('herr.reenviar.cuerpo', {
            email: inv.email,
            role: t(roleLabelKey[inv.role] ?? 'users.role.member'),
          })}
        </p>
      </ConfirmDialog>
    </>
  );
}
