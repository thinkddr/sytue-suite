/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una lista vista por etapas: una columna por estado del modelo y una tarjeta por registro.
 * Solo para lo que se empuja de una etapa a la siguiente sin más consecuencia
 * (`MODELOS_TABLERO`): cambiar el estado de una factura asienta o anula, y eso no se hace
 * soltando una tarjeta donde no era.
 *
 * Se mueve arrastrando el asa o, sin arrastrar (WCAG 2.5.7), desde el menú «⋯» de la
 * tarjeta. La tarjeta se mueve ya; si el servicio no deja, vuelve a su sitio y se dice por
 * qué. Cada columna pide lo suyo y dice cuántas de cuántas enseña. Fyne: `tablero_etapas.go`.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import {
  Badge,
  Button,
  Dropdown,
  EmptyState,
  Icon,
  IconButton,
  InlineHelp,
  MenuItem,
  Skeleton,
  usePointerDrag,
} from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { api, consulta, mensajeDeError } from '../lib/api.js';
import { celda, nombreDe, tonoDeEstado } from './formato.js';
import type { Modelo, Pagina, Registro } from './tipos.js';

/** Los modelos que se llevan por etapas. */
export const MODELOS_TABLERO: readonly string[] = ['oportunidad', 'ticket', 'tarea', 'candidato'];

export function conTablero(modelo: Modelo): boolean {
  return (
    MODELOS_TABLERO.includes(modelo.clave) && !modelo.contable && (modelo.estados?.length ?? 0) > 1
  );
}

interface Columna {
  registros: Registro[];
  /** El cursor de lo que falta; vacío, están todos. */
  siguiente: string;
}

/** Lo que acota la lista, en los parámetros del servicio. El estado lo pone cada columna. */
export type Acotado = Record<string, string | undefined>;

export function TableroEtapas({
  modelo,
  acotado,
  porEstado,
  columnas: camposVisibles,
  soloLectura,
  revision,
  locale,
  t,
  onAbrir,
  onMovido,
}: {
  modelo: Modelo;
  acotado: Acotado;
  /** Cuántos hay de cada estado, contados por el servicio; sin ello, no se dice. */
  porEstado: Record<string, number> | undefined;
  /** Las columnas de la lista: las tarjetas enseñan las tres primeras. */
  columnas: readonly string[];
  soloLectura: boolean;
  revision: number;
  locale: string;
  t: T;
  onAbrir: (r: Registro) => void;
  /** Algo cambió de etapa: los recuentos ya no son los que eran. */
  onMovido: () => void;
}): JSX.Element {
  const [columnas, setColumnas] = useState<Record<string, Columna> | null>(null);
  const [etiquetas, setEtiquetas] = useState<Record<string, string>>({});
  const [error, setError] = useState('');
  const [dicho, setDicho] = useState('');
  const [ocupado, setOcupado] = useState('');
  const [destino, setDestino] = useState<string | null>(null);
  const [arrastrando, setArrastrando] = useState<{ nombre: string; x: number; y: number } | null>(
    null,
  );
  const panel = useRef<HTMLDivElement>(null);
  /**
   * La revisión que va a provocar un movimiento propio. La tarjeta ya está en su sitio:
   * releer las columnas por ella perdería las páginas que se habían pedido con «Ver más».
   */
  const propiaRef = useRef(-1);
  const leyendoRef = useRef(false);
  const estados = modelo.estados ?? [];
  const clave = JSON.stringify(acotado);

  useEffect(() => {
    const mia = propiaRef.current === revision && !leyendoRef.current;
    propiaRef.current = -1;
    if (mia) return;
    let vivo = true;
    leyendoRef.current = true;
    const abort = new AbortController();
    setError('');
    Promise.all(
      (modelo.estados ?? []).map((e) =>
        api<Pagina>(`${modelo.clave}${consulta({ ...acotado, estado: e.valor })}`, {
          signal: abort.signal,
        }),
      ),
    )
      .then((paginas) => {
        if (!vivo) return;
        leyendoRef.current = false;
        setColumnas(
          Object.fromEntries(
            paginas.map((p, i) => [
              modelo.estados![i]!.valor,
              { registros: p.registros ?? [], siguiente: p.siguiente ?? '' },
            ]),
          ),
        );
        setEtiquetas(
          Object.assign({}, ...paginas.map((p) => p.etiquetas)) as Record<string, string>,
        );
      })
      .catch((e: unknown) => {
        if (!vivo) return;
        leyendoRef.current = false;
        setError(mensajeDeError(e, t));
      });
    return () => {
      vivo = false;
      abort.abort();
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- `clave` es `acotado` por valor
  }, [modelo, clave, revision, t]);

  async function verMas(estado: string): Promise<void> {
    const col = columnas?.[estado];
    if (!col?.siguiente || ocupado) return;
    setOcupado(estado);
    try {
      const p = await api<Pagina>(
        `${modelo.clave}${consulta({ ...acotado, estado, cursor: col.siguiente })}`,
      );
      setColumnas((antes) => {
        const c = antes?.[estado];
        if (!antes || !c || c.siguiente !== col.siguiente) return antes;
        const ya = new Set(c.registros.map((r) => r.id));
        return {
          ...antes,
          [estado]: {
            registros: [...c.registros, ...(p.registros ?? []).filter((r) => !ya.has(r.id))],
            siguiente: p.siguiente ?? '',
          },
        };
      });
      setEtiquetas((e) => ({ ...e, ...p.etiquetas }));
    } catch (e) {
      setError(mensajeDeError(e, t));
    } finally {
      setOcupado('');
    }
  }

  const rotulo = (estado: string): string =>
    estados.find((e) => e.valor === estado)?.etiqueta ?? estado;

  /** Pasa la tarjeta de columna, sin preguntar a nadie. */
  function llevar(r: Registro, a: string): void {
    setColumnas((antes) => {
      if (!antes) return antes;
      const out: Record<string, Columna> = {};
      for (const [e, c] of Object.entries(antes))
        out[e] = {
          ...c,
          registros: [
            ...(e === a ? [{ ...r, estado: a }] : []),
            ...c.registros.filter((x) => x.id !== r.id),
          ],
        };
      return out;
    });
  }

  async function mover(r: Registro, a: string): Promise<void> {
    const de = r.estado ?? '';
    if (de === a || ocupado || soloLectura) return;
    setOcupado(r.id);
    setError('');
    llevar(r, a);
    try {
      await api(`${modelo.clave}/${r.id}/estado`, {
        method: 'POST',
        body: JSON.stringify({ estado: a }),
      });
      setDicho(t('board.moved', { name: nombreDe(r), state: rotulo(a) }));
      propiaRef.current = revision + 1;
      onMovido();
    } catch (e) {
      // Vuelve a su sitio, y se dice por qué: una tarjeta que salta sola parece un error.
      llevar(r, de);
      setError(
        t('board.returned', { name: nombreDe(r), state: rotulo(de), reason: mensajeDeError(e, t) }),
      );
    } finally {
      setOcupado('');
    }
  }

  function columnaEn(x: number, y: number): string | null {
    const el = document
      .elementsFromPoint(x, y)
      .map((e) => e.closest<HTMLElement>('[data-etapa]'))
      .find((e) => e && panel.current?.contains(e));
    return el?.dataset.etapa ?? null;
  }
  const soltar = (): void => {
    setDestino(null);
    setArrastrando(null);
  };
  const arrastre = usePointerDrag<{ registro: Registro; x0: number; y0: number }>({
    scrollContainer: () => panel.current,
    onMove: ({ data, clientX, clientY, dxRaw, dyRaw }) => {
      if (Math.hypot(dxRaw, dyRaw) < 4) return;
      setDestino(columnaEn(clientX, clientY));
      setArrastrando({ nombre: nombreDe(data.registro), x: clientX, y: clientY });
    },
    onCancel: soltar,
    onEnd: ({ registro, x0, y0 }, e) => {
      soltar();
      if (Math.hypot(e.clientX - x0, e.clientY - y0) < 4) return;
      const a = columnaEn(e.clientX, e.clientY);
      if (a !== null) void mover(registro, a);
    },
  });

  const campos = camposVisibles
    .map((c) => modelo.campos.find((x) => x.clave === c))
    .filter((c) => c !== undefined);

  if (!columnas)
    return error ? (
      <InlineHelp tone="danger">{error}</InlineHelp>
    ) : (
      <div class="flex gap-4 overflow-hidden" aria-busy="true" aria-hidden="true">
        {estados.map((e) => (
          <Skeleton key={e.valor} width="18rem" height="12rem" class="shrink-0" />
        ))}
      </div>
    );

  return (
    <div class="flex flex-col gap-3">
      {error ? <InlineHelp tone="danger">{error}</InlineHelp> : null}
      <p class="sr-only" role="status" aria-live="polite">
        {dicho}
      </p>
      <div
        ref={panel}
        data-scroll-x
        class="flex items-stretch gap-4 overflow-x-auto pb-2 max-sm:snap-x max-sm:snap-mandatory"
      >
        {estados.map((e) => {
          const col = columnas[e.valor] ?? { registros: [], siguiente: '' };
          const n = col.registros.length;
          // «50 de 120» y no «50»: lo que no se ha traído también está en esa etapa.
          const total = col.siguiente ? porEstado?.[e.valor] : n;
          const cuenta = total === undefined ? `${n}+` : total > n ? `${n} / ${total}` : String(n);
          return (
            <section
              key={e.valor}
              data-etapa={e.valor}
              aria-label={`${e.etiqueta} (${cuenta})`}
              class={`border-border bg-bg-subtle/50 flex min-h-48 w-72 shrink-0 flex-col gap-3 rounded-lg border p-3 max-sm:w-[min(82vw,18rem)] max-sm:snap-start ${destino === e.valor ? 'ring-primary bg-selected/35 ring-2 ring-inset' : ''}`}
            >
              <h2 class="flex items-center justify-between gap-2 text-sm font-semibold">
                <Badge tone={tonoDeEstado(e.valor)}>{e.etiqueta}</Badge>
                <span class="text-text-muted text-xs font-medium tabular-nums">{cuenta}</span>
              </h2>
              {n === 0 ? (
                <EmptyState
                  compact
                  headingLevel={3}
                  class="border-border rounded-md border border-dashed"
                  title={t('board.empty')}
                />
              ) : (
                <ul class="flex flex-col gap-2">
                  {col.registros.map((r) => {
                    const nombre = nombreDe(r);
                    return (
                      <li
                        key={r.id}
                        data-tarjeta={r.id}
                        aria-busy={ocupado === r.id}
                        class="border-border bg-surface flex min-w-0 flex-col gap-1 rounded-md border p-2 text-sm"
                      >
                        <div class="flex items-start gap-1">
                          {soloLectura ? null : (
                            // Fuera del tabulador: con teclado se mueve desde el menú de al lado.
                            <span
                              aria-hidden="true"
                              class="text-text-muted grid min-h-8 w-6 shrink-0 cursor-grab touch-none place-items-center select-none active:cursor-grabbing pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:w-9"
                              onPointerDown={(ev) =>
                                arrastre.iniciarArrastre(ev, {
                                  registro: r,
                                  x0: ev.clientX,
                                  y0: ev.clientY,
                                })
                              }
                              onPointerMove={arrastre.onPointerMove}
                              onPointerUp={arrastre.onPointerUp}
                              onPointerCancel={arrastre.onPointerCancel}
                              onLostPointerCapture={arrastre.onLostPointerCapture}
                            >
                              <Icon name="grip" size={16} />
                            </span>
                          )}
                          <button
                            type="button"
                            class="sytue-focus-ring text-text hover:text-primary-text min-h-8 min-w-0 flex-1 rounded-sm text-left font-semibold break-words pointer-coarse:min-h-[max(44px,2.75rem)]"
                            onClick={() => onAbrir(r)}
                          >
                            {nombre}
                          </button>
                          {soloLectura ? null : (
                            <Dropdown
                              class="shrink-0"
                              align="end"
                              label={t('board.moveCard', { name: nombre })}
                              trigger={(props) => (
                                <IconButton
                                  {...props}
                                  size="sm"
                                  label={t('board.moveCard', { name: nombre })}
                                  showTitle
                                >
                                  <Icon name="ellipsis" size={16} />
                                </IconButton>
                              )}
                            >
                              {(cerrar) =>
                                estados
                                  .filter((o) => o.valor !== e.valor)
                                  .map((o) => (
                                    <MenuItem
                                      key={o.valor}
                                      size="sm"
                                      icon={<Icon name="chevronRight" size={14} />}
                                      onClick={() => {
                                        cerrar();
                                        void mover(r, o.valor);
                                      }}
                                    >
                                      {t('form.moveTo', { state: o.etiqueta })}
                                    </MenuItem>
                                  ))
                              }
                            </Dropdown>
                          )}
                        </div>
                        <dl class="text-text-muted space-y-0.5 text-xs">
                          {campos
                            .map((c) => ({ c, v: celda(c, r.data[c.clave], locale, etiquetas) }))
                            .filter(({ v }) => v !== '—' && v !== nombre)
                            .slice(0, 3)
                            .map(({ c, v }) => (
                              <div key={c.clave} class="flex justify-between gap-2">
                                <dt class="shrink-0">{c.etiqueta}</dt>
                                <dd class="text-text min-w-0 truncate">{v}</dd>
                              </div>
                            ))}
                        </dl>
                      </li>
                    );
                  })}
                </ul>
              )}
              {col.siguiente ? (
                <Button
                  size="sm"
                  variant="ghost"
                  loading={ocupado === e.valor}
                  onClick={() => void verMas(e.valor)}
                >
                  {t('action.more')}
                </Button>
              ) : null}
            </section>
          );
        })}
      </div>
      {arrastrando ? (
        <div
          aria-hidden="true"
          class="border-border bg-surface text-text pointer-events-none fixed z-[var(--z-popover)] max-w-60 truncate rounded-md border px-3 py-1.5 text-sm shadow-md"
          style={{ left: `${arrastrando.x + 12}px`, top: `${arrastrando.y + 12}px` }}
        >
          {arrastrando.nombre}
        </div>
      ) : null}
    </div>
  );
}
