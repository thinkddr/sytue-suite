/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué sello se pone: uno de los de siempre, uno propio o el que se escriba, con la fecha y
 * el nombre si se quiere. El texto va dentro del PDF, así que sale en el idioma de quien
 * sella; los propios se quedan en este dispositivo. Fyne: `sellos.go`.
 */
import { useState } from 'preact/hooks';
import { Button, Checkbox, Icon, Modal } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import type { DocsKey, DocsT } from '../i18n';
import { guardar, leer } from '../editor/recuerdos';
import { guardarSello, LARGO_DE_SELLO, textoDeSello } from './visor';

/** Los de cualquier oficina. Con palabras del catálogo: los que trae el motor son para
 *  leer los ajenos, y están en inglés. */
export const SELLOS_LISTOS: readonly DocsKey[] = [
  'pdf.stamp.default',
  'pdf.stamp.draft',
  'pdf.stamp.confidential',
  'pdf.stamp.paid',
];

const leerSellos = (): string[] => {
  const v = leer('pdfSellos');
  return Array.isArray(v) ? v.filter((x): x is string => typeof x === 'string') : [];
};

export function DialogoDeSello({
  t,
  locale,
  autor,
  onSello,
}: {
  t: DocsT;
  locale: Locale;
  autor: string;
  /** El texto del sello, o `null` si no se pone ninguno. */
  onSello: (texto: string | null) => void;
}) {
  const [propios, setPropios] = useState(leerSellos);
  const [texto, setTexto] = useState(t('pdf.stamp.default'));
  const [conNombre, setConNombre] = useState(false);
  const [conFecha, setConFecha] = useState(false);
  const [recordar, setRecordar] = useState(false);
  const completo = textoDeSello(
    texto.trim(),
    conNombre ? autor : '',
    conFecha ? new Date().toLocaleDateString(locale) : '',
  );
  const cambiarPropios = (lista: string[]) => {
    setPropios(lista);
    guardar('pdfSellos', lista.length > 0 ? lista : null);
  };
  const listos = SELLOS_LISTOS.map((k) => t(k));

  return (
    <Modal
      open
      onClose={() => onSello(null)}
      title={t('pdf.tool.stamp')}
      size="sm"
      footer={
        <>
          <Button variant="ghost" onClick={() => onSello(null)}>
            {t('pdf.cancel')}
          </Button>
          <Button type="submit" form="pdf-sello" disabled={texto.trim() === ''}>
            {t('pdf.stamp.place')}
          </Button>
        </>
      }
    >
      <form
        id="pdf-sello"
        class="flex flex-col gap-3 text-sm"
        onSubmit={(e) => {
          e.preventDefault();
          if (texto.trim() === '') return;
          if (recordar) cambiarPropios(guardarSello(propios, texto));
          onSello(completo);
        }}
      >
        <div role="group" aria-label={t('pdf.tool.stamp')} class="flex flex-wrap gap-1.5">
          {[...listos, ...propios.filter((s) => !listos.includes(s))].map((s) => (
            <span key={s} class="border-border flex max-w-full items-center rounded-md border">
              <button
                type="button"
                aria-pressed={texto === s}
                onClick={() => setTexto(s)}
                class={`sytue-focus-ring text-text min-h-8 min-w-0 truncate rounded-md px-2 text-xs pointer-coarse:min-h-[max(44px,2.75rem)] ${
                  texto === s ? 'bg-selected' : 'hover:bg-bg-subtle'
                }`}
              >
                {s}
              </button>
              {!listos.includes(s) && (
                <button
                  type="button"
                  title={t('pdf.stamp.forget', { name: s })}
                  aria-label={t('pdf.stamp.forget', { name: s })}
                  onClick={() => cambiarPropios(propios.filter((x) => x !== s))}
                  class="sytue-focus-ring text-text-muted hover:text-text grid h-8 w-8 shrink-0 place-items-center rounded-md pointer-coarse:h-[max(44px,2.75rem)] pointer-coarse:w-[max(44px,2.75rem)]"
                >
                  <Icon name="close" size={14} />
                </button>
              )}
            </span>
          ))}
        </div>
        <label class="text-text-muted flex flex-col gap-1 text-xs">
          {t('pdf.dialog.capas.text')}
          <input
            required
            maxLength={LARGO_DE_SELLO}
            value={texto}
            onInput={(e) => setTexto(e.currentTarget.value)}
            class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 text-sm"
          />
        </label>
        {(
          [
            [conFecha, setConFecha, 'pdf.stamp.withDate'],
            [conNombre, setConNombre, 'pdf.stamp.withName'],
            [recordar, setRecordar, 'pdf.stamp.remember'],
          ] as const
        ).map(([valor, poner, clave]) => (
          <label key={clave} class="text-text-muted flex items-center gap-2 text-xs">
            <Checkbox checked={valor} onChange={(e) => poner(e.currentTarget.checked)} />
            {t(clave)}
          </label>
        ))}
        <p class="text-text border-danger-text/40 truncate rounded-md border-2 px-2 py-1.5 text-center font-semibold">
          {completo}
        </p>
      </form>
    </Modal>
  );
}
