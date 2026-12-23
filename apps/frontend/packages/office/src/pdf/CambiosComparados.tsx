/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La lista de lo que cambia entre dos documentos, y qué clases de cambio se ven.
 */
import { cx, EmptyState, VirtualList, type VirtualListHandle } from '@sytue/ui';
import { useEffect, useMemo, useRef } from 'preact/hooks';
import type { DocsT } from '../i18n';
import {
  claveDeCambio,
  CLASES,
  enUnaFrase,
  estaEnDosFilas,
  MARCAS,
  paginasDelCambio,
  principal,
  type Cambio,
  type Clase,
  type Lado,
} from './comparado';

const BOTON = 'sytue-focus-ring min-h-[24px] rounded-control border px-2 text-xs';

/** Lo que dice el motor llega recortado y sin espacios en los bordes. */
export function LoQueCambia({ c, t }: { c: Cambio; t: DocsT }) {
  if (c.tipo === 'pagina') return <>{enUnaFrase(c, t)}</>;
  const { a, b, hace } = c;
  const seQuita = hace !== 'anadido' && hace !== 'movido' && a.texto;
  const sePone = hace !== 'quitado' && b.texto;
  return (
    <>
      {c.campo && <span class="font-medium">{`${c.campo}: `}</span>}
      {c.antes && `…${c.antes} `}
      {seQuita && <del class="text-danger-text">{a.texto}</del>}
      {seQuita && sePone && ' '}
      {sePone && (
        <ins class={hace === 'movido' ? 'text-info-text' : 'text-success-text'}>{b.texto}</ins>
      )}
      {c.despues && ` ${c.despues}…`}
    </>
  );
}

export function CambiosComparados({
  cambios,
  visibles,
  ocultas,
  onOcultas,
  actual,
  onIr,
  nombres,
  t,
}: {
  cambios: readonly Cambio[];
  /** Los que dejan ver los filtros, por su número de orden. */
  visibles: readonly number[];
  ocultas: ReadonlySet<Clase>;
  onOcultas: (o: ReadonlySet<Clase>) => void;
  /** Cuál de `cambios`; -1, ninguno. */
  actual: number;
  /** Lleva a él; con `lado`, a donde está en ese documento. */
  onIr: (cual: number, lado?: Lado) => void;
  /** Cómo se llama cada página en cada documento. */
  nombres: Record<Lado, (n: number) => string>;
  t: DocsT;
}) {
  const lista = useRef<HTMLDivElement>(null);
  const mando = useRef<VirtualListHandle>(null);
  const puesto = visibles.indexOf(actual);
  const cuantos = useMemo(() => {
    const out = new Map<Clase, number>();
    for (const c of cambios) out.set(c.filtro, (out.get(c.filtro) ?? 0) + 1);
    return out;
  }, [cambios]);
  const clave = useMemo(() => (k: number) => visibles[k] ?? k, [visibles]);

  useEffect(() => {
    if (puesto < 0) return;
    mando.current?.scrollToIndex(puesto, { align: 'auto' });
    // Con las flechas, el foco va con lo elegido.
    const activo = document.activeElement;
    if (activo && lista.current?.contains(activo) && activo.hasAttribute('data-cual')) {
      lista.current.querySelector<HTMLElement>(`[data-cual="${actual}"]`)?.focus();
    }
  }, [puesto, actual]);

  const paginaDe = (c: Cambio): string => {
    const l = principal(c);
    const suyas = paginasDelCambio(c, l);
    if (suyas.length > 1) return `${t('pdf.panel.pages')}: ${suyas.length}`;
    return suyas[0] ? t('pdf.page.n', { n: nombres[l](suyas[0]) }) : '';
  };
  const alTeclear = (e: KeyboardEvent) => {
    if (e.ctrlKey || e.metaKey || e.altKey || e.shiftKey) return;
    if (!(e.target as Element).hasAttribute('data-cual')) return;
    const a = { ArrowDown: puesto + 1, ArrowUp: puesto - 1, Home: 0, End: visibles.length - 1 }[
      e.key
    ];
    if (a === undefined) return;
    e.preventDefault();
    const cual = visibles[a];
    if (cual !== undefined) onIr(cual);
  };

  return (
    <>
      {cuantos.size > 1 && (
        <div
          role="group"
          aria-label={t('pdf.compare.filter')}
          class="border-border flex flex-wrap gap-1.5 border-b p-2"
        >
          {CLASES.filter(({ id }) => cuantos.has(id)).map(({ id, clave }) => {
            const seVe = !ocultas.has(id);
            return (
              <button
                key={id}
                type="button"
                aria-pressed={seVe}
                onClick={() =>
                  onOcultas(new Set(seVe ? [...ocultas, id] : [...ocultas].filter((x) => x !== id)))
                }
                class={cx(
                  BOTON,
                  seVe
                    ? 'border-primary bg-selected text-text'
                    : 'border-border text-text-muted line-through',
                )}
              >
                {t(clave)} <span class="tabular-nums">{cuantos.get(id)}</span>
              </button>
            );
          })}
        </div>
      )}
      {visibles.length === 0 ? (
        <EmptyState compact title={t('pdf.compare.none')} />
      ) : (
        <VirtualList
          ref={lista}
          items={visibles}
          estimateSize={64}
          getItemKey={clave}
          handleRef={mando}
          keepMounted={puesto}
          aria-label={t('pdf.compare.list')}
          onKeyDown={alTeclear}
          class="min-h-0 flex-1 overflow-y-auto p-1"
          renderItem={(cual) => {
            const c = cambios[cual]!;
            const elegido = cual === actual;
            const marca = MARCAS[c.hace];
            const tipo = claveDeCambio(c);
            return (
              <div class={cx('rounded-md', elegido ? 'bg-selected' : 'hover:bg-bg-subtle')}>
                <button
                  type="button"
                  data-cual={cual}
                  aria-current={elegido}
                  tabIndex={elegido || (puesto < 0 && cual === visibles[0]) ? 0 : -1}
                  onClick={() => onIr(cual)}
                  class="sytue-focus-ring-inner w-full rounded-md px-2 py-1.5 text-left"
                >
                  <span class="text-2xs flex items-baseline gap-2">
                    <span class={cx('font-semibold', marca.clase)}>{t(marca.clave)}</span>
                    {tipo && <span class="text-text-muted">{t(tipo)}</span>}
                    <span class="text-text-muted ml-auto shrink-0 tabular-nums">{paginaDe(c)}</span>
                  </span>
                  <span
                    class={cx('text-text block text-xs break-words', !elegido && 'line-clamp-3')}
                  >
                    <LoQueCambia c={c} t={t} />
                  </span>
                </button>
                {elegido && estaEnDosFilas(c) && (
                  <div class="flex flex-wrap gap-1.5 px-2 pb-2">
                    {(
                      [
                        ['a', 'pdf.compare.before'],
                        ['b', 'pdf.compare.after'],
                      ] as const
                    ).map(([l, clave]) => (
                      <button
                        key={l}
                        type="button"
                        onClick={() => onIr(cual, l)}
                        class={cx(BOTON, 'border-border text-text hover:bg-surface')}
                      >
                        {t(clave, { n: nombres[l](paginasDelCambio(c, l)[0]!) })}
                      </button>
                    ))}
                  </div>
                )}
              </div>
            );
          }}
        />
      )}
    </>
  );
}
