/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El índice del documento: lo que hace utilizable un informe de doscientas páginas. Se pliega
 * por capítulos, señala el de lo que se está viendo y lleva a cada sitio. Editarlo, en
 * `EditorDeIndice.tsx`; las cuentas del árbol, en `arbolDelIndice.ts`. Fyne: `indice.go`.
 */
import { Icon, cx } from '@sytue/ui';
import { claveDeColorDeUsuario, tonoDeUsuario } from '@sytue/config';
import { createTranslate, documentLocale } from '@sytue/i18n';
import { useEffect, useMemo, useRef, useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { queEs } from './accionesDelDocumento';
import type { Contenido, Marcador, SitioDeDestino } from './api';
import { ArticulosDelDocumento, type EnArticulos } from './Articulos';
import { DestinosConNombre } from './DestinosConNombre';
import { EditorDeIndice } from './EditorDeIndice';
import { finDeRama, losQueSeVen, marcadorDeLaPagina } from './arbolDelIndice';
import { CrearDesdeTitulos, PonerPaginaDeIndice } from './IndiceDesdeTitulos';
import type { Aplicar } from './Paneles';

export const BOTON_DEL_INDICE =
  'border-border text-text hover:bg-bg-subtle sytue-focus-ring rounded-control border px-2 py-1.5 text-xs font-medium disabled:opacity-40';

/** La sangría es un dato del documento: a partir de seis niveles no queda sitio para el título. */
export const sangria = (nivel: number) => ({
  paddingInlineStart: `${Math.min(nivel, 6) * 0.75}rem`,
});

/** El que viene sin título se dice, que si no es una fila en blanco. */
export const nombreDe = (m: Marcador, t: DocsT): string =>
  m.titulo.trim() || t('pdf.article.untitled');

/** El del que no tiene nada que plegar: así los títulos de un nivel van a la misma altura. */
export const HUECO_DE_PLEGAR = 'w-6 shrink-0 pointer-coarse:w-11';

export function BotonDePlegar({
  t,
  titulo,
  abierto,
  onClick,
}: {
  t: DocsT;
  titulo: string;
  abierto: boolean;
  onClick: () => void;
}) {
  const rotulo = t('pdf.outline.children', { titulo });
  return (
    <button
      type="button"
      aria-expanded={abierto}
      aria-label={rotulo}
      title={rotulo}
      onClick={onClick}
      class="text-text-muted hover:bg-bg-subtle sytue-focus-ring grid h-6 w-6 shrink-0 place-items-center rounded"
    >
      <Icon name="chevronRight" size={12} class={cx(abierto && 'rotate-90')} />
    </button>
  );
}

/** «Desplegar todo» y «Plegar todo», si hay algo que plegar. */
export function PlegarTodo({ t, onTodo }: { t: DocsT; onTodo: (abierto: boolean) => void }) {
  return (
    <div class="flex flex-wrap gap-1">
      {([true, false] as const).map((si) => (
        <button
          key={String(si)}
          type="button"
          onClick={() => onTodo(si)}
          class="text-text-muted hover:text-text hover:bg-bg-subtle sytue-focus-ring text-2xs rounded px-1.5 py-1"
        >
          {t(si ? 'pdf.outline.expandAll' : 'pdf.outline.collapseAll')}
        </button>
      ))}
    </div>
  );
}

export function Indice({
  marcadores,
  paginaActual,
  total,
  onIrA,
  onAplicar,
  trabajando,
  path,
  clave,
  destinos,
  articulos,
  t,
}: {
  marcadores: Marcador[];
  paginaActual: number;
  total: number;
  onIrA: (n: number, callado?: boolean, altura?: number) => void;
  onAplicar: Aplicar;
  trabajando: boolean;
  path: string;
  clave: string;
  destinos: { documento: Contenido; total: number; sitio: () => SitioDeDestino };
  articulos: EnArticulos;
  t: DocsT;
}) {
  // Lo que se edita es una copia: cancelar deja el índice como estaba.
  const [borrador, setBorrador] = useState<{ de: Marcador[]; notas: string[] } | null>(null);

  // Una vez puestas se quedan: al quitar el último se puede poner otro.
  const seVen = useRef({ destinos: false, articulos: false });
  const { documento } = destinos;
  seVen.current.destinos ||= destinos.total > 0 || borrador !== null;
  seVen.current.articulos ||= (documento.articulos ?? 0) > 0 || borrador !== null;

  return (
    <div class="flex flex-col gap-1 p-1">
      {borrador ? (
        <EditorDeIndice
          // Con otra propuesta se empieza de nuevo.
          key="editor"
          {...{ t, marcadores, total, paginaActual, trabajando, onAplicar }}
          inicial={borrador.de}
          notas={borrador.notas}
          sitio={destinos.sitio}
          onCerrar={() => setBorrador(null)}
        />
      ) : (
        <>
          {marcadores.length === 0 ? (
            <p class="text-text-subtle p-2 text-xs">{t('pdf.outline.empty')}</p>
          ) : (
            <Arbol {...{ t, marcadores, paginaActual, onIrA }} />
          )}
          <button
            type="button"
            onClick={() => setBorrador({ de: marcadores, notas: [] })}
            class={cx(BOTON_DEL_INDICE, 'mt-1')}
          >
            {t(marcadores.length === 0 ? 'pdf.outline.create' : 'pdf.outline.edit')}
          </button>
          <CrearDesdeTitulos
            {...{ t, path, clave, marcadores, total, trabajando }}
            onPropuesta={(p) => setBorrador({ de: p.marcadores, notas: p.notas })}
          />
          {marcadores.length > 0 && (
            <PonerPaginaDeIndice {...{ t, total, trabajando, onAplicar }} />
          )}
        </>
      )}
      {/* Con `key` son los mismos con el índice en edición o sin ella, y no se pliegan al cambiar. */}
      {seVen.current.destinos && (
        <DestinosConNombre
          key="destinos"
          {...destinos}
          {...{ t, path, clave, paginaActual, onIrA, onAplicar, trabajando }}
        />
      )}
      {seVen.current.articulos && (
        <ArticulosDelDocumento
          key="articulos"
          total={documento.articulos ?? 0}
          {...{ t, path, clave, documento, articulos, onAplicar, trabajando }}
        />
      )}
    </div>
  );
}

/** Se abre como pide el documento, y así sigue mientras sean los mismos marcadores. */
function usePlegados(ms: Marcador[]) {
  const cuales = useMemo(() => ms.map((m) => `${m.nivel} ${m.titulo}`).join('\n'), [ms]);
  const [puesto, setPuesto] = useState<{ de: string; abiertos: Set<number> } | null>(null);
  const suyos = useMemo(
    () => new Set(ms.flatMap((m, i) => (m.abierto ? [i] : []))),
    // eslint-disable-next-line react-hooks/exhaustive-deps -- mientras sean los mismos
    [cuales],
  );
  const abiertos = puesto?.de === cuales ? puesto.abiertos : suyos;
  return {
    abiertos,
    plegar: (i: number) => {
      const quedan = new Set(abiertos);
      if (!quedan.delete(i)) quedan.add(i);
      setPuesto({ de: cuales, abiertos: quedan });
    },
    todos: (si: boolean) => setPuesto({ de: cuales, abiertos: new Set(si ? ms.keys() : []) }),
  };
}

function Arbol({
  t,
  marcadores: ms,
  paginaActual,
  onIrA,
}: {
  t: DocsT;
  marcadores: Marcador[];
  paginaActual: number;
  onIrA: (n: number, callado?: boolean, altura?: number) => void;
}) {
  const { abiertos, plegar, todos } = usePlegados(ms);
  const conHijos = (i: number) => (ms[i + 1]?.nivel ?? 0) > ms[i]!.nivel;
  const hayHijos = ms.some((_, i) => conHijos(i));
  const suyo = marcadorDeLaPagina(ms, paginaActual - 1);
  // El de lo que se ve puede estar plegado: se señala el capítulo que lo lleva dentro.
  const actual = losQueSeVen(ms, (i) => abiertos.has(i)).findLast((i) => i <= suyo) ?? -1;

  const lista = useRef<HTMLDivElement>(null);
  useEffect(() => {
    lista.current
      ?.querySelector('[aria-current]')
      ?.scrollIntoView?.({ block: 'nearest', inline: 'nearest' });
  }, [actual]);

  /** Los de un nivel, y dentro de cada uno los suyos: así los cuenta un lector de pantalla. */
  const rama = (desde: number, hasta: number) => {
    const filas = [];
    for (let i = desde; i < hasta; i = finDeRama(ms, i)) {
      const fin = finDeRama(ms, i);
      const m = ms[i]!;
      filas.push(
        <li key={i}>
          <div class="flex items-center" style={sangria(m.nivel)}>
            {hayHijos &&
              (fin > i + 1 ? (
                <BotonDePlegar
                  t={t}
                  titulo={nombreDe(m, t)}
                  abierto={abiertos.has(i)}
                  onClick={() => plegar(i)}
                />
              ) : (
                <span class={HUECO_DE_PLEGAR} />
              ))}
            <Entrada {...{ t, m, onIrA }} actual={i === actual} />
          </div>
          {fin > i + 1 && abiertos.has(i) && rama(i + 1, fin)}
        </li>,
      );
    }
    return <ul class="m-0 flex list-none flex-col gap-0.5 p-0">{filas}</ul>;
  };

  return (
    <>
      {hayHijos && <PlegarTodo t={t} onTodo={todos} />}
      <div ref={lista}>{rama(0, ms.length)}</div>
    </>
  );
}

const ENTRADA =
  'sytue-focus-ring flex min-w-0 flex-1 items-center justify-between gap-2 rounded px-1.5 py-1 text-left text-xs';

/** Un marcador que no se sabe adónde va se enseña igual: el documento sí dice que está. */
function Entrada({
  t,
  m,
  actual,
  onIrA,
}: {
  t: DocsT;
  m: Marcador;
  actual: boolean;
  onIrA: (n: number, callado?: boolean, altura?: number) => void;
}) {
  const titulo = (
    <span class={cx('min-w-0 truncate', m.negrita && 'font-semibold', m.cursiva && 'italic')}>
      <PuntoDeColor color={m.color} class="mr-1.5" />
      {nombreDe(m, t)}
    </span>
  );
  const ahora = actual ? { 'aria-current': 'location' as const } : {};
  const clase = cx(ENTRADA, 'text-text', actual ? 'bg-selected' : 'hover:bg-bg-subtle');
  if (m.pagina >= 0)
    return (
      <button
        type="button"
        {...ahora}
        title={nombreDe(m, t)}
        onClick={() => onIrA(m.pagina + 1, false, m.altura)}
        class={clase}
      >
        {titulo}
        <span class="text-text-muted text-2xs shrink-0 tabular-nums">{m.pagina + 1}</span>
      </button>
    );
  if (m.web)
    return (
      <a
        href={m.web}
        target="_blank"
        rel="noopener noreferrer nofollow"
        {...ahora}
        title={t('pdf.link.external', { url: m.web.replace(/^mailto:/i, '') })}
        class={clase}
      >
        {titulo}
        <Icon name="arrowUpRight" size={12} class="text-text-muted shrink-0" />
      </a>
    );
  return (
    <span {...ahora} class={cx(ENTRADA, 'text-text-muted')} title={t('pdf.outline.noTarget')}>
      {titulo}
      {m.hace && <span class="text-2xs shrink-0">{queEs({ tipo: m.hace }, t)}</span>}
    </span>
  );
}

/** El color va en un punto y no en la letra, que en el tema oscuro no se leería. */
export function PuntoDeColor({ color, class: cls }: { color: string | undefined; class?: string }) {
  const tono = tonoDeUsuario(color);
  if (!tono) return null;
  return (
    <span
      role="img"
      aria-label={createTranslate(documentLocale())(claveDeColorDeUsuario(tono.id))}
      class={cx('inline-block h-2 w-2 shrink-0 rounded-full', cls)}
      style={{ backgroundColor: tono.valor }}
    />
  );
}
