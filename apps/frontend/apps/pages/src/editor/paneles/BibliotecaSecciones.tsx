/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La biblioteca de secciones del servicio, con cada una pintada con los colores y las letras de este
 * sitio. Una cabecera o un pie sustituyen a los que haya, y se dice antes de insertarlos.
 */

import { useCallback, useEffect, useMemo, useState } from 'preact/hooks';
import type { JSX } from 'preact';
import type { Seccion } from '@sytue/pages-render';
import { Badge, Button, EmptyState, InlineHelp, Input, Modal, Select, Skeleton } from '@sytue/ui';
import { contiene } from '@sytue/i18n';
import { ruta } from '../../lib/rutas.js';
import { documentoPlantilla } from '../../lib/vista-plantilla.js';
import type { ClaveMensaje } from '../../i18n/index.js';
import { traductorDe, type ContextoEditor } from '../contexto';
import { insertarSeccion, resumenDe } from '../modelo/insertar';

/** En el orden en que suelen ir en una página. */
export const CATEGORIAS_SECCION = [
  'hero',
  'features',
  'text',
  'gallery',
  'products',
  'pricing',
  'testimonials',
  'team',
  'logos',
  'faq',
  'cta',
  'contact',
  'map',
  'custom',
  'header',
  'footer',
] as const satisfies readonly Seccion['kind'][];

interface BibliotecaProps {
  ctx: ContextoEditor;
  /** Devuelve `false` si la sección no se ha podido insertar. */
  onInsertar: (seccion: Seccion) => boolean;
  onCerrar: () => void;
}

export function BibliotecaSecciones({ ctx, onInsertar, onCerrar }: BibliotecaProps): JSX.Element {
  const t = traductorDe(ctx.locale);
  const [secciones, setSecciones] = useState<Seccion[] | null>(null);
  const [error, setError] = useState(false);
  const [intento, setIntento] = useState(0);
  const [categoria, setCategoria] = useState<Seccion['kind']>('hero');
  const [busqueda, setBusqueda] = useState('');
  const [rechazada, setRechazada] = useState(false);

  useEffect(() => {
    const control = new AbortController();
    setError(false);
    fetch(ruta('/api/templates/sections'), { signal: control.signal })
      .then((r) =>
        r.ok ? (r.json() as Promise<Record<string, Seccion[]>>) : Promise.reject(new Error('http')),
      )
      .then((d) => setSecciones(Object.values(d).flat()))
      .catch(() => !control.signal.aborted && setError(true));
    return () => control.abort();
  }, [intento]);

  const { locale, idioma } = ctx;
  const nombreDe = useCallback(
    (kind: string): string => {
      const clave = CATEGORIAS_SECCION.find((c) => c === kind) ?? 'custom';
      const t = traductorDe(locale);
      return t(`editor.sections.kind.${clave}` as ClaveMensaje);
    },
    [locale],
  );
  // Al buscar se mira en todas las categorías; sin búsqueda, en la elegida.
  const visibles = useMemo(
    () =>
      (secciones ?? []).filter((s) =>
        busqueda.trim()
          ? contiene(`${nombreDe(s.kind)} ${resumenDe(s, idioma)}`, busqueda)
          : s.kind === categoria,
      ),
    [secciones, busqueda, categoria, idioma, nombreDe],
  );
  const documentos = useMemo(() => {
    const vacio = {
      ...ctx.ir,
      header: null,
      footer: null,
      pages: ctx.ir.pages.slice(0, 1).map((p) => ({ ...p, sections: [] })),
    };
    const pagina = vacio.pages[0];
    return visibles.map((s) => {
      if (!pagina) return '';
      const { ir } = insertarSeccion(vacio, pagina.id, s);
      return documentoPlantilla(ir, pagina.id, idioma);
    });
  }, [visibles, ctx.ir, idioma]);

  return (
    <Modal open onClose={onCerrar} title={t('editor.sections.title')} size="xl">
      <div class="flex flex-col gap-3">
        <p class="text-text-muted text-sm">{t('editor.sections.help')}</p>
        <div class="flex flex-wrap gap-2">
          <Input
            type="search"
            class="min-w-48 flex-1"
            aria-label={t('editor.sections.search')}
            placeholder={t('editor.sections.search')}
            value={busqueda}
            onInput={(e) => setBusqueda(e.currentTarget.value)}
          />
          <Select
            class="min-w-48"
            aria-label={t('store.col_category')}
            value={categoria}
            disabled={busqueda.trim() !== ''}
            onChange={(e) => setCategoria(e.currentTarget.value as Seccion['kind'])}
          >
            {CATEGORIAS_SECCION.map((c) => (
              <option key={c} value={c}>
                {nombreDe(c)}
              </option>
            ))}
          </Select>
        </div>
        {rechazada ? (
          <InlineHelp tone="danger" live="alert">
            {t('editor.rejected')}
          </InlineHelp>
        ) : null}
        {error ? (
          <EmptyState
            compact
            tone="error"
            title={t('editor.sections.load_error')}
            action={
              <Button variant="secondary" onClick={() => setIntento(intento + 1)}>
                {t('store.retry')}
              </Button>
            }
          />
        ) : !secciones ? (
          <Skeleton class="h-60 w-full" />
        ) : visibles.length === 0 ? (
          <EmptyState compact icon="search" title={t('editor.no_match', { q: busqueda })} />
        ) : (
          <ul class="grid gap-3 sm:grid-cols-2">
            {visibles.map((s, i) => {
              const nombre = resumenDe(s, idioma) || nombreDe(s.kind);
              return (
                <li key={`${s.kind}-${i}`} class="border-border overflow-hidden rounded-lg border">
                  {/* Sin scripts ni origen, y sin foco dentro: es un dibujo de la sección. */}
                  <iframe
                    sandbox=""
                    srcdoc={documentos[i]}
                    title={nombre}
                    loading="lazy"
                    tabIndex={-1}
                    class="bg-surface h-52 w-full border-0"
                  />
                  <div class="border-border flex items-center justify-between gap-2 border-t p-2">
                    <span class="min-w-0">
                      <span class="text-text block truncate text-sm">{nombre}</span>
                      {s.kind === 'header' || s.kind === 'footer' ? (
                        <Badge tone="warning">{t('editor.sections.replaces')}</Badge>
                      ) : (
                        <span class="text-text-muted text-xs">{nombreDe(s.kind)}</span>
                      )}
                    </span>
                    <Button
                      size="sm"
                      aria-label={t('editor.sections.insert_named', { nombre })}
                      onClick={() => setRechazada(!onInsertar(s))}
                    >
                      {t('editor.sections.insert')}
                    </Button>
                  </div>
                </li>
              );
            })}
          </ul>
        )}
      </div>
    </Modal>
  );
}
