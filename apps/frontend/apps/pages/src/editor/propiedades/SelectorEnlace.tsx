/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Adónde lleva un enlace. Se elige entre lo que existe en el sitio; lo único que se escribe a mano es
 * una dirección de fuera, y no entra en el diseño hasta que la da por buena el mismo validador que
 * la mirará al publicar.
 */

import { useEffect, useId, useState } from 'preact/hooks';
import type { JSX } from 'preact';
import { urlValida, type Enlace } from '@sytue/pages-render';
import { Button, Checkbox, FieldGroup, Input, Select } from '@sytue/ui';
import { TACTIL, enIdioma, traductorDe, type ContextoEditor } from '../contexto';
import { GestorRecursos } from '../recursos/GestorRecursos';

type Clase = 'none' | 'page' | 'section' | 'file' | 'legal' | 'url' | 'store';

const LEGALES = ['notice', 'privacy', 'cookies', 'terms', 'withdrawal'] as const;

const claseDe = (v: Enlace | undefined): Clase => {
  if (!v) return 'none';
  if ('page' in v) return v.anchor ? 'section' : 'page';
  if ('anchor' in v) return 'section';
  if ('file' in v) return 'file';
  if ('legal' in v) return 'legal';
  return 'url' in v ? 'url' : 'store';
};

/** Completa lo que se suele escribir sin esquema: un dominio, un correo o un teléfono. */
export function normalizarUrl(texto: string): string {
  const v = texto.trim();
  if (/^[a-z][a-z0-9+.-]*:/i.test(v)) return v;
  if (/^[^\s@/]+@[^\s@/]+\.[a-z]{2,}$/i.test(v)) return `mailto:${v}`;
  if (/^\+?[\d\s().-]{6,20}$/.test(v)) return `tel:${v.replace(/[^\d+]/g, '')}`;
  return /^[\w-]+(\.[\w-]+)+([/?#]|$)/.test(v) ? `https://${v}` : v;
}

interface SelectorEnlaceProps {
  ctx: ContextoEditor;
  valor: Enlace | undefined;
  /** Con `opcional`, se puede dejar sin enlace (`undefined`). */
  opcional?: boolean;
  etiqueta?: string;
  onCambiar: (enlace: Enlace | undefined) => void;
}

export function SelectorEnlace({
  ctx,
  valor,
  opcional = false,
  etiqueta,
  onCambiar,
}: SelectorEnlaceProps): JSX.Element {
  const t = traductorDe(ctx.locale);
  const id = useId();
  const actual = claseDe(valor);
  // Al pasar a «web externa» todavía no hay dirección: la clase elegida va por delante del valor.
  const [clase, setClase] = useState<Clase>(actual);
  const urlActual = valor && 'url' in valor ? valor.url : '';
  const [texto, setTexto] = useState(urlActual);
  const [invalida, setInvalida] = useState(false);
  const [eligiendo, setEligiendo] = useState(false);
  // El valor llega como objeto nuevo en cada pintado: solo cuenta que cambie lo que dice.
  const firma = JSON.stringify(valor);
  useEffect(() => {
    setClase(actual);
    setTexto(urlActual);
    setInvalida(false);
  }, [actual, urlActual, firma]);

  const secciones = ctx.ir.pages.flatMap((p) =>
    p.sections
      .filter((s) => s.anchor)
      .map((s) => ({
        clave: `${p.id}#${s.anchor}`,
        nombre: `${enIdioma(p.title, ctx)} › ${s.anchor}`,
        enlace: { page: p.id, anchor: s.anchor! } as Enlace,
      })),
  );
  const documentos = Object.entries(ctx.datosRender.files);
  const portada: Enlace = { page: ctx.ir.pages[0]?.id ?? '' };
  // Las condiciones de venta solo se publican con la tienda abierta: ofrecerlas sin ella daría un
  // enlace a una página que no existe.
  const legales = LEGALES.filter(
    (l) =>
      (l !== 'terms' && l !== 'withdrawal') ||
      ctx.datosRender.store?.checkout ||
      (valor && 'legal' in valor && valor.legal === l),
  );

  const elegirClase = (nueva: Clase) => {
    setClase(nueva);
    setInvalida(false);
    if (nueva === 'none') onCambiar(undefined);
    else if (nueva === 'page') onCambiar(portada);
    else if (nueva === 'section' && secciones[0]) onCambiar(secciones[0].enlace);
    else if (nueva === 'legal') onCambiar({ legal: 'notice' });
    else if (nueva === 'file' && documentos[0]) onCambiar({ file: documentos[0][0].slice(2) });
  };

  const nuevaPestana = valor !== undefined && 'url' in valor && valor.new_tab === true;
  const aplicarUrl = (escrito: string, pestana = nuevaPestana) => {
    const url = normalizarUrl(escrito);
    if (!urlValida(url)) return setInvalida(true);
    setInvalida(false);
    if (url !== urlActual || pestana !== nuevaPestana) {
      onCambiar(pestana ? { url, new_tab: true } : { url });
    }
  };

  const seccionActual =
    valor && 'anchor' in valor && valor.anchor
      ? `${'page' in valor ? valor.page : ctx.paginaId}#${valor.anchor}`
      : '';
  const roto = <option value="">{t('editor.link.missing')}</option>;

  return (
    <div class="flex flex-col gap-2">
      <FieldGroup label={etiqueta ?? t('editor.link.label')} htmlFor={`${id}-clase`}>
        <Select
          id={`${id}-clase`}
          size="sm"
          class={`w-full ${TACTIL}`}
          value={clase}
          onChange={(e) => elegirClase(e.currentTarget.value as Clase)}
        >
          {opcional ? <option value="none">{t('editor.link.none')}</option> : null}
          <option value="page">{t('editor.link.page')}</option>
          <option value="section">{t('editor.link.section')}</option>
          <option value="file">{t('editor.link.file')}</option>
          <option value="legal">{t('editor.link.legal')}</option>
          <option value="url">{t('editor.link.url')}</option>
          {actual === 'store' ? <option value="store">{t('store.title')}</option> : null}
        </Select>
      </FieldGroup>

      {clase === 'page' && valor && 'page' in valor ? (
        <Select
          size="sm"
          class={`w-full ${TACTIL}`}
          aria-label={t('editor.link.page')}
          value={ctx.ir.pages.some((p) => p.id === valor.page) ? valor.page : ''}
          onChange={(e) => onCambiar({ page: e.currentTarget.value })}
        >
          {ctx.ir.pages.some((p) => p.id === valor.page) ? null : roto}
          {ctx.ir.pages.map((p) => (
            <option key={p.id} value={p.id}>
              {enIdioma(p.title, ctx) || p.id}
            </option>
          ))}
        </Select>
      ) : null}

      {clase === 'section' ? (
        secciones.length === 0 ? (
          <p class="text-text-muted text-xs">{t('editor.link.no_sections')}</p>
        ) : (
          <Select
            size="sm"
            class={`w-full ${TACTIL}`}
            aria-label={t('editor.link.section')}
            value={secciones.some((s) => s.clave === seccionActual) ? seccionActual : ''}
            onChange={(e) => {
              const elegida = secciones.find((s) => s.clave === e.currentTarget.value);
              if (elegida) onCambiar(elegida.enlace);
            }}
          >
            {secciones.some((s) => s.clave === seccionActual) ? null : roto}
            {secciones.map((s) => (
              <option key={s.clave} value={s.clave}>
                {s.nombre}
              </option>
            ))}
          </Select>
        )
      ) : null}

      {clase === 'file' ? (
        <>
          {documentos.length > 0 ? (
            <Select
              size="sm"
              class={`w-full ${TACTIL}`}
              aria-label={t('editor.link.file')}
              value={
                valor && 'file' in valor && `a:${valor.file}` in ctx.datosRender.files
                  ? valor.file
                  : ''
              }
              onChange={(e) => onCambiar({ file: e.currentTarget.value })}
            >
              {valor && 'file' in valor && `a:${valor.file}` in ctx.datosRender.files ? null : roto}
              {documentos.map(([clave, f]) => (
                <option key={clave} value={clave.slice(2)}>
                  {f.name}
                </option>
              ))}
            </Select>
          ) : null}
          <Button size="sm" variant="secondary" onClick={() => setEligiendo(true)}>
            {t('editor.files.choose_document')}
          </Button>
        </>
      ) : null}

      {clase === 'legal' && valor && 'legal' in valor ? (
        <Select
          size="sm"
          class={`w-full ${TACTIL}`}
          aria-label={t('editor.link.legal')}
          value={valor.legal}
          onChange={(e) => onCambiar({ legal: e.currentTarget.value as (typeof LEGALES)[number] })}
        >
          {legales.map((l) => (
            <option key={l} value={l}>
              {t(`editor.link.legal.${l}`)}
            </option>
          ))}
        </Select>
      ) : null}

      {clase === 'url' ? (
        <>
          <FieldGroup
            label={t('editor.link.address')}
            htmlFor={`${id}-url`}
            {...(invalida ? { error: t('editor.link.url_invalid') } : {})}
          >
            <Input
              id={`${id}-url`}
              size="sm"
              class={`w-full ${TACTIL}`}
              inputMode="url"
              placeholder="https://"
              value={texto}
              invalid={invalida}
              onInput={(e) => setTexto(e.currentTarget.value)}
              onChange={(e) => aplicarUrl(e.currentTarget.value)}
              onKeyDown={(e) => {
                if (e.key !== 'Enter') return;
                e.preventDefault();
                aplicarUrl(e.currentTarget.value);
              }}
            />
          </FieldGroup>
          <Checkbox
            label={t('editor.link.new_tab')}
            checked={nuevaPestana}
            disabled={!(valor && 'url' in valor)}
            onChange={(e) => aplicarUrl(texto, e.currentTarget.checked)}
          />
        </>
      ) : null}

      {eligiendo ? (
        <GestorRecursos
          siteId={ctx.siteId}
          locale={ctx.locale}
          tipo="documento"
          onCambio={ctx.recargarRecursos}
          onCerrar={() => setEligiendo(false)}
          onElegir={(r) => {
            setEligiendo(false);
            if ('asset' in r) onCambiar({ file: r.asset });
          }}
        />
      ) : null}
    </div>
  );
}
