/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Encima de Recibidos: los recordatorios cuya fecha llegó y «Sin respuesta», lo que se
 * envió, se pidió vigilar y nadie ha contestado en su plazo. Va aparte de la lista porque lo suyo está en Enviados: mezclado
 * con ella, archivar la fila movería lo enviado.
 */
import type { JSX } from 'preact';
import { Button, Icon } from '@sytue/ui';
import { formatTimeAgo, type Locale } from '@sytue/i18n';
import type { AvisoDeRecordatorio, AvisoDeRespuesta } from '../client/recordatorios.js';
import type { T } from '../i18n/index.js';
import { Glyph } from './glyphs.js';

interface Fila {
  hilo: string;
  asunto: string;
  fecha: string;
}

export function AvisosDeRespuesta({
  t,
  locale,
  avisos,
  recordatorios = [],
  onAbrir,
  onQuitar,
  onQuitarRecordatorio = () => undefined,
}: {
  t: T;
  locale: Locale;
  avisos: readonly AvisoDeRespuesta[];
  recordatorios?: readonly AvisoDeRecordatorio[];
  onAbrir: (hilo: string) => void;
  onQuitar: (hilo: string) => void;
  onQuitarRecordatorio?: (hilo: string) => void;
}): JSX.Element | null {
  return (
    <>
      <Grupo
        t={t}
        locale={locale}
        titulo={t('remind.groupTitle')}
        filas={recordatorios.map((r) => ({ ...r, fecha: r.cuando }))}
        rotuloQuitar={t('remind.remove')}
        nombreQuitar={(subject) => t('remind.removeNamed', { subject })}
        onAbrir={onAbrir}
        onQuitar={onQuitarRecordatorio}
      />
      <Grupo
        t={t}
        locale={locale}
        titulo={t('followUp.groupTitle')}
        filas={avisos.map((a) => ({ ...a, fecha: a.desde }))}
        rotuloQuitar={t('followUp.remove')}
        nombreQuitar={(subject) => t('followUp.removeNamed', { subject })}
        onAbrir={onAbrir}
        onQuitar={onQuitar}
      />
    </>
  );
}

function Grupo({
  t,
  locale,
  titulo,
  filas,
  rotuloQuitar,
  nombreQuitar,
  onAbrir,
  onQuitar,
}: {
  t: T;
  locale: Locale;
  titulo: string;
  filas: readonly Fila[];
  rotuloQuitar: string;
  nombreQuitar: (asunto: string) => string;
  onAbrir: (hilo: string) => void;
  onQuitar: (hilo: string) => void;
}): JSX.Element | null {
  if (filas.length === 0) return null;
  return (
    <section aria-label={titulo} class="border-border-subtle bg-bg-subtle/60 border-b px-4 py-2">
      <h2 class="text-text-subtle flex items-center gap-1.5 text-[11px] font-semibold tracking-[0.06em] uppercase">
        <Glyph name="clock" size={14} />
        {titulo}
      </h2>
      <ul>
        {filas.map((f) => {
          const asunto = f.asunto || t('common.noSubject');
          return (
            <li key={f.hilo} class="flex items-center gap-1">
              <button
                type="button"
                onClick={() => onAbrir(f.hilo)}
                class="sytue-focus-ring rounded-control flex min-w-0 flex-1 items-baseline gap-2 py-1.5 text-left text-sm pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:items-center"
              >
                <span class="text-text min-w-0 flex-1 truncate font-medium hover:underline">
                  {asunto}
                </span>
                <span class="sytue-meta shrink-0">{formatTimeAgo(locale, new Date(f.fecha))}</span>
              </button>
              <Button
                size="sm"
                variant="ghost"
                iconOnly
                aria-label={nombreQuitar(asunto)}
                title={rotuloQuitar}
                leadingIcon={<Icon name="close" size={14} />}
                onClick={() => onQuitar(f.hilo)}
              />
            </li>
          );
        })}
      </ul>
    </section>
  );
}
