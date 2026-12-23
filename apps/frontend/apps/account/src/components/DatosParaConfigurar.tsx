/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Servidor, puerto y usuario para configurar el correo, el calendario y los contactos en
 * otro programa, junto a la contraseña que se acaba de crear.
 *
 * Los publica Sytue ID en `/.well-known/sytue-clients.json`, en este mismo origen: lo pide
 * el navegador directamente, sin sesión, como cualquier programa que se autoconfigura. Si
 * no llegan se dice; no se escribe aquí ningún servidor de respaldo. Y un dato que el
 * servicio no publica no sale: una fila con «—» invita a teclear algo inventado.
 *
 * Con el correo en la bóveda, el servidor rechaza IMAP y SMTP (`/api/mail-clients`): se dice,
 * y esas filas no salen. Si eso no se puede saber, salen como siempre.
 */
import type { JSX } from 'preact';
import { translate, type Locale } from '@sytue/i18n';
import { Button, CopyField, InlineHelp } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { useRecurso } from '../lib/recurso.js';

/** Lo que se usa aquí de ese documento. */
interface Publicados {
  imap?: { host: string; port: number };
  smtp?: { host: string; port: number };
  caldav_url?: string;
  carddav_url?: string;
}

export function DatosParaConfigurar({
  t,
  locale,
  email,
}: {
  t: T;
  locale: Locale;
  email: string;
}): JSX.Element {
  const { valor, error, releer } = useRecurso<Publicados>('/.well-known/sytue-clients.json');
  const clientes = useRecurso<{ cortados?: boolean }>('/api/mail-clients');
  const cortados = clientes.valor?.cortados === true;
  // Los servidores de correo, solo cuando ya se sabe: enseñarlos y quitarlos después
  // daba tiempo a copiarlos.
  const correo = cortados || (!clientes.valor && !clientes.error) ? null : valor;
  // El usuario, una vez: es el mismo en los tres sitios.
  const filas: [string, string][] = [
    [t('connect.user'), email],
    [t('connect.imap_host'), correo?.imap?.host ?? ''],
    [t('connect.imap_port'), correo?.imap?.host ? String(correo.imap.port) : ''],
    [t('connect.smtp_host'), correo?.smtp?.host ?? ''],
    [t('connect.smtp_port'), correo?.smtp?.host ? String(correo.smtp.port) : ''],
    [t('connect.caldav'), valor?.caldav_url ?? ''],
    [t('connect.carddav'), valor?.carddav_url ?? ''],
  ];
  return (
    <section
      aria-label={t('connect.title')}
      class="border-border flex flex-col gap-2 border-t pt-3"
    >
      <p class="text-sm font-medium">{t('connect.title')}</p>
      <p class="text-text-muted text-xs">{t('connect.hint')}</p>
      {cortados ? (
        <InlineHelp tone="warning">{translate(locale, 'vault.mailClientsUnavailable')}</InlineHelp>
      ) : null}
      {valor ? (
        <ul class="flex flex-col gap-1.5">
          {filas
            .filter(([, dato]) => dato)
            .map(([rotulo, dato]) => (
              <li key={rotulo}>
                <CopyField label={rotulo} value={dato} />
              </li>
            ))}
        </ul>
      ) : error ? (
        <div role="alert" class="flex items-center justify-between gap-3">
          <p class="text-danger-text text-sm">{t('connect.failed')}</p>
          <Button variant="ghost" onClick={() => void releer()}>
            {t('common.retry')}
          </Button>
        </div>
      ) : (
        <p class="text-text-muted text-sm">{t('common.loading')}</p>
      )}
    </section>
  );
}
