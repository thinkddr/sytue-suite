/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * BacklinksPanel — QUÉ NOTAS APUNTAN A ESTA.
 *
 * La referencia entre notas ya existía, pero solo se veía desde el lado que la
 * creó: al abrir la nota apuntada no había forma de saber quién la señalaba. Un
 * enlace que solo se ve desde un extremo es una nota suelta con una flecha, no
 * una red — y la red es justo lo que Sytue Notepads hereda de BasKet Note Pads.
 *
 * Se abre desde el menú de la nota y NO al pintar el lienzo: una pared de
 * cuarenta notas serían cuarenta peticiones para enseñar, casi siempre, nada.
 */
import type { JSX } from 'preact';
import { useEffect, useMemo, useState } from 'preact/hooks';
import { Modal, Spinner, Button, EmptyState } from '@sytue/ui';
import type { Note } from '@sytue/api-clients';
import type { T } from '../i18n/index.js';
import * as api from '../client/notesApi.js';
import { resumenNota } from '../client/diario.js';
import { estaProtegida } from '../client/marcas.js';
import { notasQueNombran } from '../client/menciones.js';
import { Glyph } from './glyphs.js';

export function BacklinksPanel({
  t,
  note,
  vecinas = [],
  onEnlazar,
  onAbrir,
  onClose,
}: {
  t: T;
  /** La nota, con su título en claro. */
  note: Note;
  /** Las notas del cuaderno abierto, en claro: entre ellas se buscan las menciones. */
  vecinas?: readonly Note[];
  /** Vuelve enlaces las menciones de `de`; sin él (solo lectura) no se ofrece. */
  onEnlazar?: ((de: Note) => void) | undefined;
  /** Va a la nota dentro de la app: seguir el enlace recarga y cierra lo descifrado. */
  onAbrir?: ((n: Note) => void) | undefined;
  onClose: () => void;
}): JSX.Element {
  const alPulsar = (n: Note) => (e: MouseEvent) => {
    // Con Ctrl, ⌘, Mayús o la rueda es un enlace como otro cualquiera: otra pestaña.
    if (!onAbrir || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    e.preventDefault();
    onAbrir(n);
  };
  const [estado, setEstado] = useState<'cargando' | 'listo' | 'error'>('cargando');
  const [notas, setNotas] = useState<Note[]>([]);
  // Sube con «Reintentar»: vuelve a pedir los retroenlaces sin cerrar el panel.
  const [intento, setIntento] = useState(0);

  useEffect(() => {
    // `vivo` corta el `setState` de una respuesta que llega después de cerrar:
    // sin él, abrir y cerrar rápido escribe en un componente desmontado.
    let vivo = true;
    setEstado('cargando');
    api
      .retroenlaces(note.id)
      .then((r) => {
        if (!vivo) return;
        setNotas(r.notes ?? []);
        setEstado('listo');
      })
      .catch(() => vivo && setEstado('error'));
    return () => {
      vivo = false;
    };
  }, [note.id, intento]);

  // En el navegador, sobre lo ya leído (client/menciones.ts): se rehace al enlazar una.
  const menciones = useMemo(() => notasQueNombran(vecinas, note), [vecinas, note]);

  return (
    <Modal open onClose={onClose} title={t('backlinks.title')} size="sm">
      {/* De QUÉ nota, escrito: el panel se abre desde el menú de una tarjeta y,
          una vez abierto, el modal tapa justo la tarjeta de la que salió. */}
      <p class="sytue-meta mb-2">{t('backlinks.of', { title: note.title || t('note.new') })}</p>
      {estado === 'cargando' ? (
        <div class="grid place-items-center py-8">
          <Spinner label={t('backlinks.title')} />
        </div>
      ) : estado === 'error' ? (
        <EmptyState
          compact
          tone="error"
          title={t('error.loadFailed')}
          action={
            <Button variant="secondary" size="sm" onClick={() => setIntento((n) => n + 1)}>
              {t('common.retry')}
            </Button>
          }
        />
      ) : notas.length === 0 ? (
        // El vacío se EXPLICA. «Ninguna» a secas se lee como un fallo; lo que
        // hace falta saber es que esto se llena solo, enlazando desde otra nota.
        <EmptyState
          compact
          icon="link"
          title={t('backlinks.empty')}
          description={t('backlinks.emptyHint')}
        />
      ) : (
        <ul class="grid gap-1.5">
          {notas.map((n) => (
            <li key={n.id}>
              {/* Un `<a>` de verdad y no un botón: es la MISMA navegación que
                  usan los resultados de búsqueda, así que se abre en otra pestaña
                  con el botón central y se copia con el derecho, gratis. */}
              <a
                href={`?notebook=${encodeURIComponent(n.notebook_id)}&note=${encodeURIComponent(n.id)}`}
                onClick={alPulsar(n)}
                class="border-border hover:bg-bg-subtle sytue-focus-ring flex items-start gap-2 rounded-md border px-3 py-2"
              >
                <Glyph name="link" size={18} class="text-text-subtle mt-0.5 shrink-0" />
                <span class="min-w-0">
                  <span class="text-text block text-base font-medium break-words">
                    {n.title || t('note.new')}
                  </span>
                  {/* Se enseña la nota que APUNTA, no el texto del enlace: quien
                      mira quiere saber desde dónde le están señalando. */}
                  <span class="sytue-meta block">
                    {n.content_cipher ? t('crypto.locked') : t('backlinks.from')}
                  </span>
                </span>
              </a>
            </li>
          ))}
        </ul>
      )}
      {menciones.length > 0 ? (
        <section class="mt-5" aria-labelledby="notes-menciones">
          <h3 id="notes-menciones" class="text-text text-sm font-semibold">
            {t('backlinks.unlinked')}
          </h3>
          <p class="sytue-meta mb-2">{t('backlinks.unlinkedHint')}</p>
          <ul class="grid gap-1.5">
            {menciones.map(({ nota: n, veces }) => {
              const nombre = resumenNota(n, 80) || t('note.untitled');
              return (
                <li
                  key={n.id}
                  class="border-border flex items-center gap-2 rounded-md border px-3 py-1.5"
                >
                  <a
                    href={`?notebook=${encodeURIComponent(n.notebook_id)}&note=${encodeURIComponent(n.id)}`}
                    onClick={alPulsar(n)}
                    class="text-text sytue-focus-ring min-w-0 flex-1 truncate rounded-sm text-base hover:underline"
                  >
                    {nombre}
                  </a>
                  <span class="sytue-meta shrink-0 tabular-nums">
                    {t('backlinks.times', { count: veces })}
                  </span>
                  {onEnlazar && !estaProtegida(n.data) ? (
                    <Button
                      size="xs"
                      variant="secondary"
                      aria-label={`${t('backlinks.link')}: ${nombre}`}
                      onClick={() => onEnlazar(n)}
                    >
                      {t('backlinks.link')}
                    </Button>
                  ) : null}
                </li>
              );
            })}
          </ul>
        </section>
      ) : null}
    </Modal>
  );
}
