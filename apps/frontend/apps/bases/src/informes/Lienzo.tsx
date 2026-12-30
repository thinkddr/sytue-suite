/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El lienzo de una página de informe, de 16:9. Editando, cada objeto se arrastra entero y se
 * estira por los bordes; con el teclado, las flechas lo mueven y con Mayús lo estiran. En el
 * teléfono los objetos van uno debajo de otro, en su orden de lectura.
 */
import type { JSX } from 'preact';
import { useRef, useState } from 'preact/hooks';
import {
  Dropdown,
  Icon,
  IconButton,
  MenuItem,
  MenuSeparator,
  calcularPasoTeclado,
  cx,
  usePointerDrag,
  type Rectangulo,
  type TiradorRedimension,
} from '@sytue/ui';
import type { BasesReportPage, BasesTable, BasesVisual } from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import { ObjetoVisual, TIENE_TABLA, tituloDe } from './ObjetoVisual.js';
import { COLUMNAS, FILAS, camposDe, enOrdenDeLectura, estirar, mover } from './modelo.js';
import type { Selecciones } from './preguntas.js';
import type { DatosDePagina } from './useDatos.js';

const TIRADORES: { t: TiradorRedimension; clase: string }[] = [
  { t: 'nw', clase: '-top-1.5 -left-1.5 cursor-nwse-resize' },
  { t: 'n', clase: '-top-1.5 left-1/2 -translate-x-1/2 cursor-ns-resize' },
  { t: 'ne', clase: '-top-1.5 -right-1.5 cursor-nesw-resize' },
  { t: 'e', clase: 'top-1/2 -right-1.5 -translate-y-1/2 cursor-ew-resize' },
  { t: 'se', clase: '-right-1.5 -bottom-1.5 cursor-nwse-resize' },
  { t: 's', clase: '-bottom-1.5 left-1/2 -translate-x-1/2 cursor-ns-resize' },
  { t: 'sw', clase: '-bottom-1.5 -left-1.5 cursor-nesw-resize' },
  { t: 'w', clase: 'top-1/2 -left-1.5 -translate-y-1/2 cursor-ew-resize' },
];

/** El tipo con el que viaja un campo arrastrado desde la lista. */
export const TIPO_CAMPO = 'application/x-sytue-campo';

export interface LienzoProps {
  pagina: BasesReportPage;
  tablas: readonly BasesTable[];
  datos: DatosDePagina;
  selecciones: Selecciones;
  onElegirValor: (v: BasesVisual, clave: string | null, sumar: boolean) => void;
  t: T;
  idioma: string;
  /** Pantalla estrecha: apilado y sin edición. */
  apilado: boolean;
  /** Con esto se edita; sin ello, se mira. */
  edicion?:
    | {
        elegido: string | null;
        onElegir: (id: string | null) => void;
        onColocar: (id: string, r: Rectangulo) => void;
        onQuitar: (id: string) => void;
        onDuplicar: (id: string) => void;
        onOrden: (id: string, delante: boolean) => void;
        /** Se ha soltado un campo sobre un objeto o, sin objeto, en el lienzo. */
        onSoltarCampo: (campo: string, id: string | null, en: { x: number; y: number }) => void;
      }
    | undefined;
}

interface Gesto {
  id: string;
  de: Rectangulo;
  /** `null`: se mueve. */
  tirador: TiradorRedimension | null;
}

export function Lienzo(p: LienzoProps): JSX.Element {
  const { pagina, t, edicion } = p;
  const lienzo = useRef<HTMLDivElement>(null);
  // Mientras se arrastra, dónde va; al soltar se guarda de una vez, y es un solo deshacer.
  const [enMano, setEnMano] = useState<{ id: string; r: Rectangulo } | null>(null);
  // Lo último calculado, sin esperar a pintarlo: al soltar deprisa el estado va por detrás.
  const ultimo = useRef<Rectangulo | null>(null);
  const [comoTabla, setComoTabla] = useState<ReadonlySet<string>>(new Set());

  const calcular = (g: Gesto, dx: number, dy: number): Rectangulo => {
    const caja = lienzo.current?.getBoundingClientRect();
    if (!caja || caja.width === 0) return g.de;
    const [c, f] = [(dx / caja.width) * COLUMNAS, (dy / caja.height) * FILAS];
    return g.tirador ? estirar(g.de, c, f, g.tirador) : mover(g.de, c, f);
  };
  const { iniciarArrastre, onPointerMove, onPointerUp, onPointerCancel, onLostPointerCapture } =
    usePointerDrag<Gesto>({
      onMove: (m) => {
        const r = calcular(m.data, m.dxRaw, m.dyRaw);
        ultimo.current = r;
        setEnMano({ id: m.data.id, r });
      },
      onEnd: (g) => {
        const r = ultimo.current;
        ultimo.current = null;
        setEnMano(null);
        if (r && !mismo(r, g.de)) edicion?.onColocar(g.id, r);
      },
      onCancel: () => {
        ultimo.current = null;
        setEnMano(null);
      },
    });
  const arrastre = { onPointerMove, onPointerUp, onPointerCancel, onLostPointerCapture };

  const orden = p.apilado ? enOrdenDeLectura(pagina.visuals) : pagina.visuals;

  const soltar = (e: DragEvent, id: string | null): void => {
    const campo = e.dataTransfer?.getData(TIPO_CAMPO);
    const caja = lienzo.current?.getBoundingClientRect();
    if (!campo || !caja || !edicion) return;
    e.preventDefault();
    e.stopPropagation();
    edicion.onSoltarCampo(campo, id, {
      x: ((e.clientX - caja.left) / caja.width) * COLUMNAS,
      y: ((e.clientY - caja.top) / caja.height) * FILAS,
    });
  };
  const admitir = (e: DragEvent): void => {
    if (edicion && e.dataTransfer?.types.includes(TIPO_CAMPO)) e.preventDefault();
  };

  return (
    <div
      ref={lienzo}
      class={cx(
        'informe relative w-full',
        p.apilado
          ? 'flex flex-col gap-3'
          : 'bg-surface border-border aspect-video rounded-md border shadow-sm',
        edicion && 'inf-rejilla',
      )}
      onPointerDown={(e) => {
        if (edicion && e.target === e.currentTarget) edicion.onElegir(null);
      }}
      onDragOver={admitir}
      onDrop={(e) => soltar(e, null)}
    >
      {orden.map((v) => {
        const r = enMano?.id === v.id ? enMano.r : v;
        const elegido = edicion?.elegido === v.id;
        const campos = camposDe(p.tablas, v.table);
        const titulo = tituloDe(v, campos, t);
        const nombre = titulo || t(`report.type.${v.type}`);
        return (
          // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- recibe un campo arrastrado; con el teclado se marca en el panel
          <section
            key={v.id}
            aria-label={nombre}
            data-visual={v.id}
            class={cx(
              'inf-objeto bg-surface flex min-h-0 min-w-0 flex-col',
              p.apilado
                ? 'border-border relative rounded-md border p-3'
                : 'absolute rounded-sm p-[0.6cqw]',
              edicion && 'outline-border hover:outline-border-strong outline-1 outline-dashed',
              elegido && 'outline-primary! z-10 outline-2 outline-solid!',
            )}
            style={
              p.apilado
                ? { height: v.type === 'text' ? 'auto' : `${Math.max(180, v.h * 16)}px` }
                : {
                    left: `${(r.x / COLUMNAS) * 100}%`,
                    top: `${(r.y / FILAS) * 100}%`,
                    width: `${(r.w / COLUMNAS) * 100}%`,
                    height: `${(r.h / FILAS) * 100}%`,
                  }
            }
            onDragOver={admitir}
            onDrop={(e) => soltar(e, v.id)}
          >
            {titulo || (!edicion && TIENE_TABLA.includes(v.type)) ? (
              <div class="flex h-6 shrink-0 items-center gap-1">
                <h3 class="text-text min-w-0 flex-1 truncate text-sm font-medium" title={titulo}>
                  {titulo}
                </h3>
                {!edicion && TIENE_TABLA.includes(v.type) ? (
                  <IconButton
                    size="sm"
                    label={t('report.asTable')}
                    pressed={comoTabla.has(v.id)}
                    onClick={() => setComoTabla((s) => alternar(s, v.id))}
                  >
                    <Icon name="table" size={14} />
                  </IconButton>
                ) : null}
              </div>
            ) : null}
            <div class="min-h-0 flex-1">
              <ObjetoVisual
                visual={v}
                campos={campos}
                respuesta={p.datos.respuestas[v.id]}
                cargando={p.datos.cargando.has(v.id)}
                fallo={p.datos.fallo}
                t={t}
                idioma={p.idioma}
                seleccion={p.selecciones[v.id]}
                comoTabla={comoTabla.has(v.id)}
                onElegir={edicion ? undefined : (c, sumar) => p.onElegirValor(v, c, sumar)}
              />
            </div>
            {edicion ? (
              <>
                {/* Tapa el objeto entero: editando se coge por cualquier parte. */}
                <button
                  type="button"
                  class="absolute inset-0 cursor-move touch-none focus-visible:outline-none"
                  aria-label={t('report.select', { name: nombre })}
                  aria-pressed={elegido}
                  aria-describedby="inf-ayuda-lienzo"
                  onFocus={() => edicion.onElegir(v.id)}
                  onPointerDown={(e) => {
                    edicion.onElegir(v.id);
                    iniciarArrastre(e, { id: v.id, de: caja(v), tirador: null });
                    // `iniciarArrastre` corta el gesto del navegador, que incluye dar el foco.
                    e.currentTarget.focus({ preventScroll: true });
                  }}
                  {...arrastre}
                  onKeyDown={(e) => {
                    const paso = calcularPasoTeclado(e.key);
                    if (paso) {
                      const nuevo = e.shiftKey
                        ? estirar(caja(v), paso.dx, paso.dy, 'se')
                        : mover(caja(v), paso.dx, paso.dy);
                      if (!mismo(nuevo, v)) edicion.onColocar(v.id, nuevo);
                    } else if (e.key === 'Delete' || e.key === 'Backspace') edicion.onQuitar(v.id);
                    else if (e.key.toLowerCase() === 'd' && (e.ctrlKey || e.metaKey))
                      edicion.onDuplicar(v.id);
                    else if (e.key === 'Escape') edicion.onElegir(null);
                    else return;
                    e.preventDefault();
                    e.stopPropagation();
                  }}
                />
                {elegido ? (
                  <>
                    {TIRADORES.map((a) => (
                      <span
                        key={a.t}
                        aria-hidden="true"
                        class={cx(
                          'bg-surface border-primary absolute size-3 touch-none rounded-full border-2',
                          a.clase,
                        )}
                        onPointerDown={(e) =>
                          iniciarArrastre(e, { id: v.id, de: caja(v), tirador: a.t })
                        }
                        {...arrastre}
                      />
                    ))}
                    <div class="absolute end-1 top-1">
                      <Dropdown
                        align="end"
                        cierraAlElegir
                        label={t('board.actions', { name: nombre })}
                        trigger={(b) => (
                          <IconButton {...b} size="sm" label={t('board.actions', { name: nombre })}>
                            <Icon name="ellipsis" size={14} />
                          </IconButton>
                        )}
                      >
                        <MenuItem onClick={() => edicion.onDuplicar(v.id)}>
                          {t('report.duplicate')}
                        </MenuItem>
                        <MenuItem onClick={() => edicion.onOrden(v.id, true)}>
                          {t('report.toFront')}
                        </MenuItem>
                        <MenuItem onClick={() => edicion.onOrden(v.id, false)}>
                          {t('report.toBack')}
                        </MenuItem>
                        <MenuSeparator />
                        <MenuItem danger onClick={() => edicion.onQuitar(v.id)}>
                          {t('report.remove')}
                        </MenuItem>
                      </Dropdown>
                    </div>
                  </>
                ) : null}
              </>
            ) : null}
          </section>
        );
      })}
      {edicion ? (
        <p id="inf-ayuda-lienzo" class="sr-only">
          {t('report.canvasKeys')}
        </p>
      ) : null}
    </div>
  );
}

const caja = (v: Rectangulo): Rectangulo => ({ x: v.x, y: v.y, w: v.w, h: v.h });
const mismo = (a: Rectangulo, b: Rectangulo): boolean =>
  a.x === b.x && a.y === b.y && a.w === b.w && a.h === b.h;

function alternar(s: ReadonlySet<string>, id: string): ReadonlySet<string> {
  const out = new Set(s);
  if (!out.delete(id)) out.add(id);
  return out;
}
