/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los artículos del documento: textos que siguen de una zona a otra, en otra columna o en otra
 * página. Aquí están su lista, la franja con la que se leen y se marcan, y sus zonas sobre la
 * página. Fyne: `articulos.go`.
 */
import { Button, useConfirm, usePrompt } from '@sytue/ui';
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { rectEnSVG, type Articulo, type Contenido, type Pagina, type ZonaDeArticulo } from './api';
import { useFuentePdf } from './fuente';
import { FilaConMenu, ListaPlegada, useListaPlegada } from './ListaPlegada';
import type { Aplicar } from './Paneles';

export interface EnArticulos {
  /** El que se lee, y por qué zona se va. */
  siguiendo: { articulo: Articulo; en: number } | null;
  /** Las zonas que se marcan; con `cual`, las de uno que ya está. */
  marcando: { cual?: number; zonas: ZonaDeArticulo[] } | null;
  seguir: (articulo: Articulo, en?: number) => void;
  dejar: () => void;
  marcar: (zonas?: ZonaDeArticulo[], cual?: number) => void;
  poner: (zona: ZonaDeArticulo) => void;
  quitar: (i: number) => void;
}

export function useArticulos({
  contenido,
  onVer,
  onDejar,
  onMarcar,
}: {
  contenido: Contenido | null;
  /** Lleva a una zona; `primera` es al empezar a leer. */
  onVer: (zona: ZonaDeArticulo, primera: boolean) => void;
  onDejar: () => void;
  /** Coge o suelta la herramienta con la que se marcan. */
  onMarcar: (si: boolean) => void;
}): EnArticulos {
  const [siguiendo, setSiguiendo] = useState<EnArticulos['siguiendo']>(null);
  const [marcando, setMarcando] = useState<EnArticulos['marcando']>(null);
  // Lo de uno no vale con otros, ni con otras páginas.
  useEffect(() => {
    if (marcando) onMarcar(false);
    setSiguiendo(null);
    setMarcando(null);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- solo al cambiar el documento
  }, [contenido?.total, contenido?.articulos]);
  return {
    siguiendo,
    marcando,
    seguir: (articulo, en = 0) => {
      setMarcando(null);
      setSiguiendo({ articulo, en });
      onVer(articulo.cajas[en]!, siguiendo === null);
    },
    dejar: () => {
      if (siguiendo) onDejar();
      if (marcando) onMarcar(false);
      setSiguiendo(null);
      setMarcando(null);
    },
    marcar: (zonas, cual) => {
      if (siguiendo) onDejar();
      setSiguiendo(null);
      setMarcando(zonas ? { zonas, ...(cual !== undefined && { cual }) } : marcando);
      onMarcar(true);
    },
    poner: (zona) => setMarcando((m) => m && { ...m, zonas: [...m.zonas, zona] }),
    quitar: (i) => setMarcando((m) => m && { ...m, zonas: m.zonas.filter((_, j) => j !== i) }),
  };
}

/* ---- La lista ------------------------------------------------------------------ */

export function ArticulosDelDocumento({
  t,
  path,
  clave,
  documento,
  total,
  articulos,
  onAplicar,
  trabajando,
}: {
  t: DocsT;
  path: string;
  clave: string;
  /** Al cambiar, la lista se vuelve a leer. */
  documento: unknown;
  total: number;
  articulos: EnArticulos;
  onAplicar: Aplicar;
  trabajando: boolean;
}) {
  const fuente = useFuentePdf(path);
  const { preguntar, dialogo } = usePrompt();
  const { confirmar, dialogo: dialogoQuitar } = useConfirm();
  const leer = useCallback(() => fuente.articulos(clave || undefined), [fuente, clave]);
  const { leido, enfocar, aplicar, seccion } = useListaPlegada(leer, documento);

  const cambiar = (datos: { titulo?: string; quitar?: true }, cual: number) =>
    aplicar(
      () =>
        onAplicar({ op: 'cambiar-articulo', datos: { cual, ...datos } }, t('pdf.saved.annotated')),
      datos.titulo,
      cual,
    );
  // Antes de preguntar, el foco vuelve a su menú: es donde lo deja la pregunta al cancelarla.
  const renombrar = async (a: Articulo, nombre: string, cual: number) => {
    enfocar(nombre, cual);
    const titulo = (await preguntar({ mensaje: t('pdf.article.name'), valor: a.titulo }))?.trim();
    if (titulo && titulo !== a.titulo) await cambiar({ titulo }, cual);
  };
  const quitar = async (nombre: string, cual: number) => {
    enfocar(nombre, cual);
    const mensaje = t('pdf.article.confirm', { v: nombre });
    if (await confirmar({ mensaje, confirmLabel: t('pdf.article.remove'), tone: 'danger' }))
      await cambiar({ quitar: true }, cual);
  };
  return (
    <>
      <ListaPlegada
        t={t}
        titulo={t('pdf.article.title')}
        total={total}
        ayuda={t('pdf.article.help')}
        seccion={seccion}
      >
        <ul class="m-0 flex list-none flex-col gap-0.5 p-0">
          {leido?.articulos.map((a, i) => {
            const nombre = a.titulo || t('pdf.article.untitled');
            return (
              <FilaConMenu
                key={i}
                nombre={nombre}
                pagina={a.cajas[0]?.pagina ?? -1}
                detalle={t('pdf.article.areas', { n: String(a.cajas.length) })}
                onIr={() => articulos.seguir({ ...a, titulo: nombre })}
                opciones={t('pdf.article.options', { v: nombre })}
                menu={[
                  { rotulo: t('file.rename'), hacer: () => renombrar(a, nombre, i) },
                  {
                    rotulo: t('pdf.article.change'),
                    hacer: () => {
                      enfocar(nombre, i);
                      articulos.marcar(a.cajas, i);
                    },
                  },
                  { rotulo: t('pdf.article.remove'), hacer: () => quitar(nombre, i) },
                ]}
                trabajando={trabajando}
              />
            );
          })}
        </ul>
        <Button
          size="xs"
          variant="secondary"
          class="self-start aria-disabled:opacity-50"
          data-poner
          disabled={!leido}
          aria-disabled={trabajando || undefined}
          onClick={() => {
            if (!trabajando) articulos.marcar([]);
          }}
        >
          {t('pdf.article.add')}
        </Button>
      </ListaPlegada>
      {dialogo}
      {dialogoQuitar}
    </>
  );
}

/* ---- La franja ------------------------------------------------------------------- */

export const LLANO =
  'sytue-focus-ring rounded px-2 py-1 text-xs underline aria-disabled:opacity-40 pointer-coarse:min-h-[max(44px,2.75rem)]';
const FUERTE =
  'bg-primary sytue-focus-ring rounded-control px-3 py-1 text-xs font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40 aria-disabled:opacity-40 pointer-coarse:min-h-[max(44px,2.75rem)]';

export function FranjaDeArticulos({
  t,
  articulos,
  pagina,
  conHerramienta,
  onAplicar,
  trabajando,
}: {
  t: DocsT;
  articulos: EnArticulos;
  /** La que se está viendo. */
  pagina: Pagina | undefined;
  /** Si al arrastrar se marca. */
  conHerramienta: boolean;
  onAplicar: Aplicar;
  trabajando: boolean;
}) {
  const { siguiendo, marcando } = articulos;
  const { preguntar, dialogo } = usePrompt();
  const primero = useRef<HTMLButtonElement>(null);
  const abierta = siguiendo ? 'leer' : marcando ? 'marcar' : '';
  // El foco entra al abrirse, y al cerrarse vuelve a donde estaba o, si el panel ya no se ve, a
  // la página.
  useEffect(() => {
    if (!abierta) return undefined;
    const antes = document.activeElement;
    primero.current?.focus({ preventScroll: true });
    return () => {
      for (const a of [antes, document.querySelector('[role="region"][data-herramienta]')])
        if ((document.activeElement ?? document.body) === document.body && a instanceof HTMLElement)
          a.focus({ preventScroll: true });
    };
  }, [abierta]);
  // Al quitar la última zona se va el botón que lo hacía.
  const cuantas = marcando?.zonas.length ?? 0;
  const habia = useRef(cuantas);
  useEffect(() => {
    if (cuantas < habia.current && document.activeElement === document.body)
      primero.current?.focus({ preventScroll: true });
    habia.current = cuantas;
  }, [cuantas]);

  const guardar = async () => {
    const { zonas, cual } = marcando!;
    const titulo =
      cual === undefined
        ? (await preguntar({ mensaje: t('pdf.article.name'), valor: '' }))?.trim()
        : '';
    if (cual === undefined && !titulo) return;
    const datos = { cajas: zonas, ...(cual === undefined ? { titulo } : { cual }) };
    if (await onAplicar({ op: 'cambiar-articulo', datos }, t('pdf.saved.annotated')))
      articulos.dejar();
  };

  if (!abierta) return null;
  const total = siguiendo?.articulo.cajas.length ?? 0;
  const paso = (rotulo: string, de: 1 | -1, ref?: typeof primero) => {
    const en = siguiendo!.en + de;
    const hay = en >= 0 && en < total;
    return (
      <button
        ref={ref ?? null}
        type="button"
        class={de > 0 ? FUERTE : LLANO}
        // Sin `disabled`, que en la última zona dejaba el foco en ninguna parte.
        aria-disabled={!hay}
        onClick={() => hay && articulos.seguir(siguiendo!.articulo, en)}
      >
        {rotulo}
      </button>
    );
  };
  return (
    <div
      role="group"
      aria-label={siguiendo?.articulo.titulo ?? t('pdf.article.title')}
      class="sytue-no-print bg-bg-subtle text-text flex flex-wrap items-center justify-between gap-x-3 gap-y-1 px-4 py-2 text-sm"
    >
      <span role="status" class="flex min-w-0 flex-wrap gap-x-3">
        {siguiendo ? (
          <>
            <span class="min-w-0 truncate font-medium">{siguiendo.articulo.titulo}</span>
            <span class="tabular-nums">
              {t('pdf.article.reading', { n: String(siguiendo.en + 1), total: String(total) })}
            </span>
          </>
        ) : (
          <>
            <span>{t('pdf.article.mark')}</span>
            <span class="tabular-nums">
              {t('pdf.article.areas', { n: String(marcando!.zonas.length) })}
            </span>
          </>
        )}
      </span>
      <span class="flex flex-wrap items-center gap-2">
        {siguiendo ? (
          <>
            {paso(t('nav.previous'), -1)}
            {paso(t('nav.nextItem'), 1, primero)}
            <button type="button" class={LLANO} onClick={articulos.dejar}>
              {t('pdf.close')}
            </button>
          </>
        ) : (
          <>
            {!conHerramienta && (
              <button type="button" class={LLANO} onClick={() => articulos.marcar()}>
                {t('pdf.article.resume')}
              </button>
            )}
            <button
              ref={primero}
              type="button"
              class={LLANO}
              onClick={() =>
                pagina && articulos.poner({ pagina: pagina.numero - 1, rect: pagina.caja })
              }
            >
              {t('pdf.article.page', { n: String(pagina?.numero ?? 1) })}
            </button>
            <button type="button" class={LLANO} onClick={articulos.dejar}>
              {t('pdf.cancel')}
            </button>
            <button
              type="button"
              class={FUERTE}
              disabled={marcando!.zonas.length === 0}
              aria-disabled={trabajando || undefined}
              onClick={() => {
                if (!trabajando) void guardar();
              }}
            >
              {t('action.save')}
            </button>
          </>
        )}
      </span>
      {dialogo}
    </div>
  );
}

/* ---- Sobre la página --------------------------------------------------------------- */

export function ZonasDeArticulo({
  t,
  articulos: { siguiendo, marcando, quitar },
  pagina,
}: {
  t: DocsT;
  articulos: EnArticulos;
  pagina: Pagina;
}) {
  const todas = siguiendo ? [siguiendo.articulo.cajas[siguiendo.en]!] : (marcando?.zonas ?? []);
  return todas.map((z, i) => {
    if (z.pagina !== pagina.numero - 1) return null;
    const c = rectEnSVG(pagina, z.rect);
    const rotulo = t('pdf.article.unmark', { n: String(i + 1) });
    return (
      <div
        key={i}
        data-zona-de-articulo
        class="border-accent bg-accent/10 pointer-events-none absolute z-10 border-2"
        style={{
          left: `${(c.x / pagina.ancho) * 100}%`,
          top: `${(c.y / pagina.alto) * 100}%`,
          width: `${(c.ancho / pagina.ancho) * 100}%`,
          height: `${(c.alto / pagina.alto) * 100}%`,
        }}
      >
        {marcando && (
          <button
            type="button"
            title={rotulo}
            aria-label={rotulo}
            onClick={() => quitar(i)}
            class="bg-primary sytue-focus-ring pointer-events-auto absolute top-0 left-0 min-h-[24px] min-w-[24px] text-xs font-medium text-[var(--sytue-on-primary)] tabular-nums pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
          >
            {i + 1}
          </button>
        )}
      </div>
    );
  });
}
