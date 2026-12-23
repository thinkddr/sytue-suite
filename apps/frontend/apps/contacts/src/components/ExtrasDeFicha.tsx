/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dos piezas de la ficha: quién más hay en la libreta de la misma organización, y la nota
 * rápida («llamó el martes, quiere presupuesto»), que se añade sin abrir el editor.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Avatar, Button, Card, CardHeader, CardTitle, Textarea, useToast } from '@sytue/ui';
import { formatDate, type Locale } from '@sytue/i18n';
import type { Contact } from '../client/contactsApi.js';
import { TOPE_COMPANEROS } from '../client/entorno.js';
import type { T } from '../i18n/index.js';

export function MismaOrganizacion({
  t,
  organizacion,
  personas,
  onAbrir,
  onVerTodos,
}: {
  t: T;
  organizacion: string;
  personas: Contact[];
  onAbrir: (c: Contact) => void;
  /** Con más de los que caben: la lista, filtrada por la organización. */
  onVerTodos: () => void;
}): JSX.Element | null {
  if (personas.length === 0) return null;
  return (
    <Card class="mt-6">
      <CardHeader>
        <CardTitle>{t('detail.colleagues', { organization: organizacion })}</CardTitle>
      </CardHeader>
      <ul class="flex flex-col p-2">
        {personas.slice(0, TOPE_COMPANEROS).map((c) => (
          <li key={c.href}>
            <button
              type="button"
              onClick={() => onAbrir(c)}
              class="hover:bg-bg-subtle sytue-focus-ring-inner flex w-full items-center gap-3 rounded-md px-3 py-2 text-left pointer-coarse:min-h-[max(44px,2.75rem)]"
            >
              <Avatar name={c.fullName} size="sm" />
              <span class="text-text min-w-0 truncate text-sm font-medium">{c.fullName}</span>
            </button>
          </li>
        ))}
      </ul>
      {personas.length > TOPE_COMPANEROS ? (
        <div class="px-4 pb-3">
          <Button variant="ghost" size="sm" onClick={onVerTodos}>
            {t('detail.colleaguesAll', { count: personas.length })}
          </Button>
        </div>
      ) : null}
    </Card>
  );
}

/** La nota con la línea nueva ARRIBA y su fecha delante: lo último es lo que se busca. */
export function conNotaNueva(nota: string, texto: string, fecha: string): string {
  return [`${fecha} — ${texto.trim()}`, nota.trim()].filter(Boolean).join('\n');
}

export function NotaRapida({
  t,
  locale,
  nota,
  onGuardar,
}: {
  t: T;
  locale: Locale;
  nota: string;
  onGuardar: (nota: string) => Promise<void>;
}): JSX.Element {
  const toast = useToast();
  const [abierta, setAbierta] = useState(false);
  const [texto, setTexto] = useState('');
  const [ocupado, setOcupado] = useState(false);

  async function guardar(): Promise<void> {
    if (!texto.trim()) return;
    setOcupado(true);
    try {
      const fecha = formatDate(locale, new Date(), {
        day: 'numeric',
        month: 'short',
        year: 'numeric',
      });
      await onGuardar(conNotaNueva(nota, texto, fecha));
      toast.notify({ tone: 'success', title: t('detail.noteAdded') });
      setTexto('');
      setAbierta(false);
    } catch {
      // Lo escrito se queda en el cuadro: perderlo sería peor que el fallo.
      toast.notify({
        tone: 'danger',
        title: t('form.saveFailed'),
        description: t('common.tryAgainSoon'),
      });
    } finally {
      setOcupado(false);
    }
  }

  if (!abierta)
    return (
      <Button variant="ghost" size="sm" class="-ml-2" onClick={() => setAbierta(true)}>
        {t('detail.addNote')}
      </Button>
    );
  return (
    <div class="flex flex-col gap-2">
      <Textarea
        value={texto}
        rows={2}
        aria-label={t('detail.addNote')}
        placeholder={t('detail.addNotePlaceholder')}
        autofocus
        onInput={(e) => setTexto(e.currentTarget.value)}
      />
      <div class="flex gap-2">
        <Button
          variant="primary"
          size="sm"
          loading={ocupado}
          disabled={ocupado || !texto.trim()}
          onClick={() => void guardar()}
        >
          {t('common.add')}
        </Button>
        <Button
          variant="secondary"
          size="sm"
          disabled={ocupado}
          onClick={() => {
            setTexto('');
            setAbierta(false);
          }}
        >
          {t('common.cancel')}
        </Button>
      </div>
    </div>
  );
}
