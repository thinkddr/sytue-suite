/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La papelera: restaurar o borrar del todo. Cada fila dice de qué cuaderno viene la
 * nota y cuándo se vaciará sola, como «N días» en Notas de Apple: sin eso, la purga
 * automática del servicio era una sorpresa. Es `Papelera` de `paneles.go` en Fyne.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { Button, EmptyState, Icon, Input, Modal } from '@sytue/ui';
import type { Note, TrashedNote } from '@sytue/api-clients';
import type { T } from '../i18n/index.js';
import { caducidad, coincideEnPapelera } from '../client/papelera.js';
import { resumenNota } from '../client/diario.js';
import { Glyph } from './glyphs.js';
import { CargaDePagina, FalloDePagina, PaginaConTitulo, VacioDePagina } from './EstadosPagina.js';
import { NotaLeida } from './PublicNotebook.js';

/** Hasta cuántas notas se ven de un vistazo: con más hay campo para filtrar. */
const SIN_FILTRO = 8;
const NADIE: ReadonlySet<string> = new Set();

/** La línea de debajo del título: «Cuaderno · Se borra en N días». */
export function metaPapelera(t: T, n: TrashedNote, ahora: Date): string {
  const c = caducidad(n, ahora);
  const cuando = c.clave === 'trash.purgeIn' ? t('trash.purgeIn', { count: c.dias }) : t(c.clave);
  return [n.notebook_title, cuando].filter(Boolean).join(' · ');
}

export function PanelPapelera({
  t,
  notes,
  fallo = false,
  onReintentar,
  ahora: ahoraFijo,
  onRestore,
  onPurge,
  onVaciar,
  onLeer,
}: {
  t: T;
  /** null mientras carga. */
  notes: TrashedNote[] | null;
  /** No ha llegado: se dice, no se enseña «la papelera está vacía». */
  fallo?: boolean;
  onReintentar?: () => void;
  /** El reloj, inyectable para las pruebas. */
  ahora?: Date;
  onRestore: (n: TrashedNote) => void;
  onPurge: (n: TrashedNote) => void;
  /** Vaciar la papelera entera: lo que la gente viene a hacer aquí. */
  onVaciar: () => void;
  /** La nota lista para leer: descifrada si se puede; si no, tal cual, y se dice. */
  onLeer?: (n: TrashedNote) => Promise<Note>;
}): JSX.Element {
  // El reloj se lee una vez al montar la vista: los días no cambian mientras se mira.
  const [montada] = useState(() => new Date());
  const ahora = ahoraFijo ?? montada;
  const [filtro, setFiltro] = useState('');
  const [abierta, setAbierta] = useState<Note | null>(null);
  const lista = useRef<HTMLUListElement>(null);
  const titulo = useRef<HTMLHeadingElement>(null);
  // La fila que se va se lleva el foco: pasa a la que ocupa su sitio, o al título.
  const salida = useRef<{ id: string; i: number } | null>(null);
  useEffect(() => {
    const s = salida.current;
    if (!s || !notes || notes.some((n) => n.id === s.id)) return;
    salida.current = null;
    const activo = document.activeElement;
    if (activo && activo !== document.body && activo.isConnected) return;
    const filas = lista.current?.querySelectorAll<HTMLElement>('[data-abrir]') ?? [];
    (filas[Math.min(s.i, filas.length - 1)] ?? titulo.current)?.focus();
  }, [notes]);
  // La que se está leyendo, mientras siga en la papelera: al irse, el diálogo se cierra.
  const leida = abierta && notes?.find((n) => n.id === abierta.id);
  const leer = (n: TrashedNote) => {
    setAbierta(n);
    void onLeer?.(n)
      .then((clara) => setAbierta((a) => (a?.id === n.id ? clara : a)))
      .catch(() => undefined);
  };
  if (notes === null || notes.length === 0 || fallo) {
    return (
      <PaginaConTitulo titulo={t('trash.title')} tituloRef={titulo}>
        {fallo && onReintentar ? (
          <FalloDePagina t={t} onReintentar={onReintentar} />
        ) : notes === null ? (
          <CargaDePagina />
        ) : (
          <VacioDePagina
            frase={t('trash.empty')}
            pista={t('trash.emptyHint')}
            glifo={<Glyph name="trash" size={32} />}
          />
        )}
      </PaginaConTitulo>
    );
  }
  const conFiltro = notes.length > SIN_FILTRO;
  const buscado = conFiltro ? filtro.trim() : '';
  const visibles = buscado ? notes.filter((n) => coincideEnPapelera(n, buscado)) : notes;
  const acciones = (n: TrashedNote, i: number, size: 'xs' | 'md') => {
    const irse = (hacer: (x: TrashedNote) => void) => () => {
      salida.current = { id: n.id, i };
      hacer(n);
    };
    const restaurar = (
      <Button size={size} variant={size === 'md' ? 'primary' : 'ghost'} onClick={irse(onRestore)}>
        {t('trash.restore')}
      </Button>
    );
    const eliminar = (
      <Button
        size={size}
        variant={size === 'md' ? 'danger-ghost' : 'ghost'}
        onClick={irse(onPurge)}
      >
        {t('trash.purge')}
      </Button>
    );
    // Al pie del diálogo lo principal va al final, como en los demás.
    return (
      <>
        {size === 'md' ? eliminar : restaurar}
        {size === 'md' ? restaurar : eliminar}
      </>
    );
  };
  return (
    <div class="notes-col notes-page">
      <div class="notes-page-head">
        <h2 ref={titulo} tabIndex={-1} class="notes-page-title outline-none">
          {t('trash.title')}
        </h2>
        {/* Vacía la papelera ENTERA: con un filtro puesto parecería que solo lo que se ve. */}
        {buscado ? null : (
          <Button size="sm" variant="ghost" onClick={onVaciar}>
            {t('trash.emptyAll')}
          </Button>
        )}
      </div>
      {conFiltro ? (
        <div class="notes-capture mb-4">
          <span class="notes-stream-glyph mt-0!">
            <Icon name="search" size={16} />
          </span>
          <Input
            type="search"
            value={filtro}
            aria-label={t('trash.filter')}
            placeholder={t('trash.filter')}
            class="notes-capture-input"
            onInput={(e) => setFiltro((e.target as HTMLInputElement).value)}
          />
        </div>
      ) : null}
      {visibles.length === 0 ? (
        <EmptyState
          compact
          title={t('filter.noMatches')}
          action={
            <Button variant="secondary" size="sm" onClick={() => setFiltro('')}>
              {t('filter.clear')}
            </Button>
          }
        />
      ) : null}
      <ul class="notes-rows" ref={lista}>
        {visibles.map((n, i) => (
          // En el teléfono los dos botones van debajo, con su rótulo donde empieza el texto:
          // al lado dejaban al nombre de la nota 120 px en español y 45 en alemán.
          <li key={n.id} class="notes-row items-center max-sm:flex-wrap max-sm:gap-y-0">
            <span class="notes-stream-glyph mt-0!">
              {n.kind === 'todo' ? (
                <Glyph name="todo" size={18} />
              ) : (
                <span class="notes-stream-bullet" aria-hidden="true" />
              )}
            </span>
            <button
              type="button"
              data-abrir=""
              class="sytue-focus-ring min-w-0 flex-1 rounded-sm text-left pointer-coarse:min-h-[max(44px,2.75rem)]"
              aria-label={`${t('note.open')}: ${rotulo(t, n)}, ${metaPapelera(t, n, ahora)}`}
              onClick={() => leer(n)}
            >
              <span class="text-text block truncate text-base">{rotulo(t, n)}</span>
              <span class="sytue-meta block truncate">{metaPapelera(t, n, ahora)}</span>
            </button>
            <span class="notes-row-actions max-sm:w-full max-sm:pl-[1.625rem]">
              {acciones(n, i, 'xs')}
            </span>
          </li>
        ))}
      </ul>
      {leida && abierta ? (
        <Modal
          open
          size="lg"
          title={abierta.title || rotulo(t, leida)}
          onClose={() => setAbierta(null)}
          footer={acciones(
            leida,
            visibles.findIndex((n) => n.id === leida.id),
            'md',
          )}
        >
          <NotaLeida t={t} n={abierta} enPagina={NADIE} />
        </Modal>
      ) : null}
    </div>
  );
}

const rotulo = (t: T, n: Note): string => n.title || resumenNota(n) || t('note.untitled');
