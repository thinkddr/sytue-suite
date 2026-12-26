/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Qué ocupa más»: los mensajes con adjuntos que más espacio gastan. Ni el servicio ni la
 * bóveda saben ordenar por tamaño, así que se recorren aquí y se ordenan en el dispositivo;
 * las filas van saliendo mientras se mira, y cerrar lo para.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { Button, EmptyState, Modal, Spinner } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import type { Mailbox } from '../client/mailApi.js';
import type { SobreConTamano } from '../client/mailPresentation.js';
import type { T } from '../i18n/index.js';
import { usePrivateMailApi } from '../client/privateMailApi.js';
import { AvisoConReintento } from './AvisoConReintento.js';
import { displayName, formatBytes, mailboxLabel } from './utils.js';
import { Glyph } from './glyphs.js';

const PAGINA = 50;
const PAGINAS = 40;
const A_LA_VISTA = 50;

/** Los que más ocupan; a igual tamaño, el más reciente. Sin tamaño conocido no hay orden. */
export function losMayores(mensajes: Iterable<SobreConTamano>): SobreConTamano[] {
  return [...mensajes]
    .filter((m) => (m.tamano ?? 0) > 0)
    .sort((a, b) => b.tamano! - a.tamano! || Date.parse(b.receivedAt) - Date.parse(a.receivedAt))
    .slice(0, A_LA_VISTA);
}

export function LoQueOcupa({
  t,
  locale,
  open,
  carpetas,
  onAbrir,
  onTirar,
  onClose,
}: {
  t: T;
  locale: Locale;
  open: boolean;
  carpetas: readonly Mailbox[];
  onAbrir: (mensaje: SobreConTamano) => void;
  /** Mueve a la papelera; `volver` deja la fila donde estaba, si falla o se deshace. */
  onTirar: ((mensaje: SobreConTamano, volver: () => void) => void) | null;
  onClose: () => void;
}): JSX.Element {
  const { searchEmails } = usePrivateMailApi();
  const [mensajes, setMensajes] = useState<ReadonlyMap<string, SobreConTamano>>(() => new Map());
  const [mirados, setMirados] = useState(0);
  const [estado, setEstado] = useState<'mirando' | 'todo' | 'tope' | 'fallo'>('mirando');
  const [intento, setIntento] = useState(0);
  const [tirados, setTirados] = useState<ReadonlySet<string>>(() => new Set());

  useEffect(() => {
    if (!open) return;
    setTirados(new Set());
    setMensajes(new Map());
    setMirados(0);
  }, [open]);
  useEffect(() => {
    if (!open) return;
    let vigente = true;
    setEstado('mirando');
    void (async () => {
      let vistos = 0;
      for (let p = 0; p < PAGINAS; p++) {
        const { emails } = await searchEmails('has:attachment', {
          limit: PAGINA,
          position: p * PAGINA,
        });
        if (!vigente) return;
        vistos += emails.length;
        setMirados(vistos);
        setMensajes((antes) => {
          const juntos = new Map(antes);
          for (const e of emails) juntos.set(e.id, e);
          return juntos;
        });
        if (emails.length < PAGINA) {
          setEstado('todo');
          return;
        }
      }
      setEstado('tope');
    })().catch(() => vigente && setEstado('fallo'));
    return () => {
      vigente = false;
    };
  }, [open, intento, searchEmails]);

  const papelera = carpetas.find((c) => c.role === 'trash')?.id;
  const filas = losMayores([...mensajes.values()].filter((m) => !tirados.has(m.id)));
  const carpetaDe = (m: SobreConTamano): string => {
    const c = carpetas.find((x) => x.id === m.mailboxId);
    return c ? mailboxLabel(t, c.name, c.role) : '';
  };
  return (
    <Modal
      open={open}
      onClose={onClose}
      title={t('largest.title')}
      size="lg"
      footer={
        <Button variant="secondary" onClick={onClose}>
          {t('common.close')}
        </Button>
      }
    >
      <div class="flex flex-col gap-3">
        <p class="text-text-muted text-sm">{t('largest.body')}</p>
        {estado === 'fallo' ? (
          <AvisoConReintento
            t={t}
            texto={t('list.errorTitle')}
            alReintentar={() => setIntento((n) => n + 1)}
          />
        ) : null}
        {estado === 'mirando' ? (
          <p class="text-text-subtle flex items-center gap-2 text-sm">
            <Spinner size={16} label="" />
            {t('largest.loading', { count: mirados })}
          </p>
        ) : null}
        {filas.length > 0 ? (
          <ul class="divide-border border-border flex flex-col divide-y rounded-md border">
            {filas.map((m) => {
              const asunto = m.subject || t('common.noSubject');
              return (
                <li key={m.id} class="flex items-center gap-2 py-1 ps-1 pe-2">
                  <button
                    type="button"
                    onClick={() => onAbrir(m)}
                    class="sytue-focus-ring rounded-control hover:bg-bg-subtle flex min-w-0 flex-1 items-center gap-3 px-2 py-1.5 text-start"
                  >
                    <span class="min-w-0 flex-1">
                      <span class="text-text block truncate text-sm font-medium">{asunto}</span>
                      <span class="sytue-meta block truncate">
                        {[displayName(t, m.from), carpetaDe(m)].filter(Boolean).join(' · ')}
                      </span>
                    </span>
                    <span class="text-text shrink-0 text-sm tabular-nums">
                      {formatBytes(locale, m.tamano ?? 0)}
                    </span>
                  </button>
                  {onTirar && m.mailboxId !== papelera ? (
                    <Button
                      size="sm"
                      variant="ghost"
                      iconOnly
                      aria-label={`${t('action.trash')}: ${asunto}`}
                      title={t('action.trash')}
                      leadingIcon={<Glyph name="trash" size={16} />}
                      onClick={() => {
                        setTirados((s) => new Set(s).add(m.id));
                        onTirar(m, () =>
                          setTirados((s) => new Set([...s].filter((id) => id !== m.id))),
                        );
                      }}
                    />
                  ) : null}
                </li>
              );
            })}
          </ul>
        ) : estado === 'todo' || estado === 'tope' ? (
          <EmptyState compact icon="clip" title={t('largest.empty')} />
        ) : null}
        {estado === 'tope' ? (
          <p class="sytue-meta">{t('largest.partial', { count: mirados })}</p>
        ) : null}
        <p class="sytue-meta">{t('largest.trashNote')}</p>
      </div>
    </Modal>
  );
}
