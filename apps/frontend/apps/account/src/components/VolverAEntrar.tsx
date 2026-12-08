/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El aviso de «vuelve a entrar» de lo que pide haberse identificado hace poco
 * (`pideVolverAEntrar`): el motivo y el botón que lo arregla. Lo usan las passkeys
 * y el segundo factor de la tarjeta de seguridad y su asistente, para que los tres
 * digan y hagan lo mismo.
 */
import type { JSX } from 'preact';
import { login } from '@sytue/auth/client';
import { Button, InlineHelp } from '@sytue/ui';
import type { T } from '../i18n/index.js';

export function VolverAEntrar({
  t,
  motivo,
  class: clase,
}: {
  t: T;
  /** Qué no se puede hacer sin volver a entrar, ya traducido. */
  motivo: string;
  class?: string;
}): JSX.Element {
  return (
    <InlineHelp
      tone="warning"
      live="alert"
      {...(clase ? { class: clase } : {})}
      action={
        // `reauth: true`: Sytue ID pide identificarse aunque la sesión SSO siga
        // viva, que es justo lo que falta; sin él el login volvería al instante con
        // la misma identificación vieja. De vuelta a esta misma página.
        <Button
          size="sm"
          onClick={() => login(window.location.pathname + window.location.search, { reauth: true })}
        >
          {t('security.password.signin_again')}
        </Button>
      }
    >
      {motivo}
    </InlineHelp>
  );
}
