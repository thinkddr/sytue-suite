/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El aviso de «vuelve a entrar» de lo que pide haberse identificado hace poco
 * (`pideVolverAEntrar`): el motivo y el botón que lo arregla. Lo usan las passkeys
 * y el segundo factor de la tarjeta de seguridad y su asistente, y el alta de
 * contraseñas de aplicación, para que todos digan y hagan lo mismo.
 *
 * También el de la sesión caída (`sesionCaida`, D25), con `reautenticar={false}`: ahí
 * no falta identificarse otra vez, falta una sesión, y si la de Sytue ID sigue viva
 * basta con volver sin escribir nada.
 */
import type { JSX } from 'preact';
import { login } from '@sytue/auth/client';
import { Button, InlineHelp } from '@sytue/ui';
import type { T } from '../i18n/index.js';

export function VolverAEntrar({
  t,
  motivo,
  reautenticar = true,
  class: clase,
}: {
  t: T;
  /** Qué no se puede hacer sin volver a entrar, ya traducido. */
  motivo: string;
  /** Si Sytue ID debe pedir identificarse aunque su sesión siga viva. */
  reautenticar?: boolean;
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
          onClick={() =>
            login(window.location.pathname + window.location.search, { reauth: reautenticar })
          }
        >
          {t('security.password.signin_again')}
        </Button>
      }
    >
      {motivo}
    </InlineHelp>
  );
}
