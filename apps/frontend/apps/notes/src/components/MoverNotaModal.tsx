/*
 * MoverNotaModal — elegir el cuaderno al que se lleva una nota. Lista los demás
 * cuadernos con su sangría de árbol; los cifrados salen apagados y dicen por qué:
 * la clave vive solo en el navegador y el servidor no puede recifrar.
 *
 * Es también el de «Mover cuaderno a…»: con `raiz` ofrece primero el nivel superior
 * (`onPick(null)`), y con `cifradosApagados={false}` un cifrado es un padre más —el
 * cuaderno que se cuelga de él no se recifra—.
 *
 * Con más de ocho cuadernos lleva buscador, que se maneja como el de «Ir a».
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { EmptyState, Input, Modal, cx } from '@sytue/ui';
import { contiene } from '@sytue/i18n';
import type { Note, Notebook } from '@sytue/api-clients';
import type { T } from '../i18n/index.js';

/** Hasta aquí la lista se abarca de un vistazo; con más, se busca. */
const SIN_BUSCADOR = 8;

function profundidad(nb: Notebook, todos: Notebook[]): number {
  let n = 0;
  let actual: Notebook | undefined = nb;
  while (actual?.parent_id && n < 16) {
    actual = todos.find((x) => x.id === actual?.parent_id);
    n++;
  }
  return n;
}

const FILA =
  'sytue-focus-ring-inner flex w-full items-center gap-2 px-3 py-2 text-left text-sm pointer-coarse:min-h-[max(44px,2.75rem)]';

export function MoverNotaModal({
  nota,
  abierto = nota !== undefined && nota !== null,
  titulo,
  vacio,
  raiz,
  cifradosApagados = true,
  cuadernos,
  onClose,
  onPick,
  t,
}: {
  /** La nota a mover; `null` cierra el diálogo. */
  nota?: Note | null;
  /** Sin nota (mover un cuaderno), si está abierto. */
  abierto?: boolean;
  titulo?: string;
  vacio?: string;
  /** El rótulo del nivel superior; sin él no se ofrece. */
  raiz?: string;
  cifradosApagados?: boolean;
  /** Los cuadernos candidatos (todos menos el actual), en el orden de la barra lateral. */
  cuadernos: Notebook[];
  onClose: () => void;
  onPick: (destino: Notebook | null) => void;
  t: T;
}): JSX.Element {
  const [q, setQ] = useState('');
  const [idx, setIdx] = useState(0);
  useEffect(() => {
    if (abierto) setQ('');
  }, [abierto]);
  useEffect(() => setIdx(0), [q, abierto]);
  const busca = cuadernos.length > SIN_BUSCADOR;
  const consulta = busca ? q.trim() : '';
  const conRaiz = raiz && (!consulta || contiene(raiz, consulta)) ? raiz : null;
  const filas = consulta ? cuadernos.filter((nb) => contiene(nb.title, consulta)) : cuadernos;
  // Por donde pasan las flechas: los cifrados inertes se ven, pero no se eligen.
  const elegibles: (Notebook | null)[] = [
    ...(conRaiz ? [null] : []),
    ...filas.filter((nb) => !(cifradosApagados && nb.encrypted)),
  ];
  const actual = busca ? elegibles[idx] : undefined;
  const idDe = (nb: Notebook | null) => `notes-mover-${nb?.id ?? 'raiz'}`;
  const activa = actual === undefined ? undefined : idDe(actual);
  useEffect(() => {
    if (activa) document.getElementById(activa)?.scrollIntoView?.({ block: 'nearest' });
  }, [activa]);
  const opcion = (nb: Notebook | null, apagado = false) =>
    busca
      ? {
          id: idDe(nb),
          role: 'option' as const,
          'aria-selected': actual === nb,
          ...(apagado ? { 'aria-disabled': true } : {}),
        }
      : {};
  return (
    <Modal open={abierto} onClose={onClose} title={titulo ?? t('move.title')} size="sm">
      {busca ? (
        <Input
          type="search"
          class="mb-2"
          value={q}
          placeholder={t('move.search')}
          aria-label={t('move.search')}
          role="combobox"
          aria-expanded={conRaiz !== null || filas.length > 0}
          aria-controls="notes-mover-lista"
          aria-activedescendant={activa}
          autocomplete="off"
          onInput={(e) => setQ(e.currentTarget.value)}
          onKeyDown={(e) => {
            if (e.key === 'ArrowDown') {
              e.preventDefault();
              setIdx((i) => Math.min(i + 1, Math.max(0, elegibles.length - 1)));
            } else if (e.key === 'ArrowUp') {
              e.preventDefault();
              setIdx((i) => Math.max(i - 1, 0));
            } else if (e.key === 'Enter' && actual !== undefined) {
              e.preventDefault();
              onPick(actual);
            }
          }}
        />
      ) : null}
      {cuadernos.length === 0 && !raiz ? (
        <p class="text-text-muted text-sm">{vacio ?? t('move.noOther')}</p>
      ) : !conRaiz && filas.length === 0 ? (
        <div role="status">
          <EmptyState compact icon="search" title={t('quickOpen.empty')} />
        </div>
      ) : (
        <ul
          class="border-border divide-border/60 max-h-[50dvh] divide-y overflow-y-auto rounded-md border"
          {...(busca
            ? {
                id: 'notes-mover-lista',
                role: 'listbox' as const,
                'aria-label': titulo ?? t('move.title'),
              }
            : {})}
        >
          {conRaiz ? (
            <li {...opcion(null)}>
              <button
                type="button"
                {...(busca ? { tabIndex: -1 } : {})}
                onClick={() => onPick(null)}
                class={cx(FILA, 'text-text hover:bg-bg-subtle', actual === null && 'bg-bg-subtle')}
              >
                <span class="w-5 shrink-0 text-center" aria-hidden="true">
                  ·
                </span>
                <span class="min-w-0 flex-1 truncate">{conRaiz}</span>
              </button>
            </li>
          ) : null}
          {filas.map((nb) => {
            const apagado = cifradosApagados && nb.encrypted;
            return (
              <li key={nb.id} {...opcion(nb, apagado)}>
                <button
                  type="button"
                  {...(busca ? { tabIndex: -1 } : {})}
                  disabled={apagado}
                  onClick={() => onPick(nb)}
                  title={apagado ? t('move.encryptedHint') : undefined}
                  class={cx(
                    FILA,
                    apagado
                      ? 'text-text-subtle cursor-not-allowed'
                      : 'text-text hover:bg-bg-subtle',
                    actual === nb && 'bg-bg-subtle',
                  )}
                  // Buscando, sin sangría: el padre del que cuelga puede no estar en la lista.
                  style={{
                    paddingLeft: `${0.75 + (consulta ? 0 : profundidad(nb, cuadernos))}rem`,
                  }}
                >
                  <span class="w-5 shrink-0 text-center" aria-hidden="true">
                    {nb.emoji || '·'}
                  </span>
                  <span class="min-w-0 flex-1 truncate">{nb.title}</span>
                  {apagado ? (
                    <span class="text-text-subtle shrink-0 text-xs">{t('move.encrypted')}</span>
                  ) : null}
                </button>
              </li>
            );
          })}
        </ul>
      )}
    </Modal>
  );
}
