/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Buscar y reemplazar en todos los textos del sitio, viendo antes cómo queda cada uno. Lo que no se
 * quiera cambiar se desmarca; lo demás entra de una vez, como un solo paso para deshacer.
 */

import { useMemo, useState } from 'preact/hooks';
import type { JSX } from 'preact';
import type { Sitio } from '@sytue/pages-render';
import { Button, Checkbox, EmptyState, FieldGroup, InlineHelp, Input, Modal } from '@sytue/ui';
import { enIdioma, traductorDe, type ContextoEditor } from '../contexto';
import { reemplazarTextos } from '../modelo/reemplazar';

interface BuscarReemplazarProps {
  ctx: Pick<ContextoEditor, 'locale' | 'ir' | 'idioma'>;
  /** Devuelve `false` si el resultado no se podría guardar. */
  onReemplazar: (ir: Sitio, cuantos: number) => boolean;
  onCerrar: () => void;
}

/** Con más, la lista no se puede repasar de un vistazo; se reemplazan todos igualmente. */
const A_LA_VISTA = 200;

export function BuscarReemplazar({
  ctx,
  onReemplazar,
  onCerrar,
}: BuscarReemplazarProps): JSX.Element {
  const t = traductorDe(ctx.locale);
  const [buscar, setBuscar] = useState('');
  const [reemplazo, setReemplazo] = useState('');
  const [exacto, setExacto] = useState(false);
  const [fuera, setFuera] = useState<ReadonlySet<string>>(new Set());
  const [rechazado, setRechazado] = useState(false);

  const { ir, coincidencias } = useMemo(
    () => reemplazarTextos(ctx.ir, { buscar, reemplazo, exacto }, fuera),
    [ctx.ir, buscar, reemplazo, exacto, fuera],
  );
  const elegidas = coincidencias.filter((c) => !fuera.has(c.clave)).length;
  const alternar = (clave: string) => {
    const nuevo = new Set(fuera);
    if (!nuevo.delete(clave)) nuevo.add(clave);
    setFuera(nuevo);
  };
  const lugar = (pagina: string | null, idioma: string) => {
    const p = ctx.ir.pages.find((x) => x.id === pagina);
    return `${p ? t('seo.on_page', { page: enIdioma(p.title, ctx) }) : t('settings.title')} (${idioma})`;
  };

  return (
    <Modal
      open
      onClose={onCerrar}
      title={t('editor.replace.title')}
      size="lg"
      footer={
        <>
          <Button variant="secondary" onClick={onCerrar}>
            {t('store.cancel')}
          </Button>
          <Button
            disabled={elegidas === 0 || ir === ctx.ir}
            onClick={() => (onReemplazar(ir, elegidas) ? onCerrar() : setRechazado(true))}
          >
            {t('editor.replace.apply')}
          </Button>
        </>
      }
    >
      <div class="flex flex-col gap-3">
        <div class="grid gap-3 sm:grid-cols-2">
          <FieldGroup label={t('editor.replace.find')} htmlFor="pages-buscar">
            <Input
              id="pages-buscar"
              value={buscar}
              onInput={(e) => {
                setBuscar(e.currentTarget.value);
                setFuera(new Set());
              }}
            />
          </FieldGroup>
          <FieldGroup label={t('editor.replace.with')} htmlFor="pages-reemplazo">
            <Input
              id="pages-reemplazo"
              value={reemplazo}
              onInput={(e) => setReemplazo(e.currentTarget.value)}
            />
          </FieldGroup>
        </div>
        <Checkbox
          label={t('editor.replace.exact')}
          checked={exacto}
          onChange={(e) => setExacto(e.currentTarget.checked)}
        />
        {rechazado ? (
          <InlineHelp tone="danger" live="alert">
            {t('editor.rejected')}
          </InlineHelp>
        ) : null}
        {buscar === '' ? null : coincidencias.length === 0 ? (
          <EmptyState compact icon="search" title={t('editor.no_match', { q: buscar })} />
        ) : (
          <>
            <p role="status" class="text-text-muted text-sm">
              {t('editor.replace.count', { count: elegidas })}
            </p>
            <ul class="border-border divide-border divide-y rounded-lg border">
              {coincidencias.slice(0, A_LA_VISTA).map((c) => (
                <li key={c.clave} class="flex items-start gap-2 p-3">
                  <Checkbox
                    aria-label={c.antes.slice(0, 80)}
                    checked={!fuera.has(c.clave)}
                    onChange={() => alternar(c.clave)}
                  />
                  <span class="min-w-0 flex-1 text-sm break-words">
                    <span class="text-text-muted block text-xs">{lugar(c.pagina, c.idioma)}</span>
                    <del class="text-text-muted block">{c.antes}</del>
                    <ins class="text-text block no-underline">{c.despues}</ins>
                  </span>
                </li>
              ))}
            </ul>
          </>
        )}
      </div>
    </Modal>
  );
}
