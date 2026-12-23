/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Comentarios y texto marcado»: un PDF aparte con los comentarios —qué lleva y por qué se
 * agrupa— o la lista de lo resaltado, subrayado y tachado, para copiarla o guardarla. Con sus
 * palabras en el idioma de quien lo pide. Fyne: `resumencomentarios.go`.
 */
import { useEffect, useState } from 'preact/hooks';
import { Button } from '@sytue/ui';
import type { DocsKey, DocsT } from '../i18n';
import { puedeCopiar, type Contenido, type TextoMarcado } from './api';
import { CAMPO, DialogoDePaginas, Etiquetado, useAplicarYCerrar } from './camposDeDialogo';
import { COLORES } from './comentarios';
import { mensajeDeError } from './errores';
import type { FuentePdf } from './fuente';
import { descargarBlob } from './imagenes';
import type { Aplicar } from './Paneles';
import { claveDeTipo } from './tipos';

const GRUPOS: [string, DocsKey][] = [
  ['pagina', 'pdf.outline.pageLabel'],
  ['autor', 'pdf.meta.field.author'],
  ['fecha', 'pdf.report.date'],
  ['tipo', 'pdf.field.type'],
];

/** Las palabras del resumen: `rotulosDelResumen` del motor, que las tiene en inglés. */
export function rotulosDelInforme(
  t: DocsT,
  nombre: string,
  contenido: Contenido,
): Record<string, string> {
  const tipos = new Set((contenido.anotaciones ?? []).map((a) => a.tipo));
  const estados = ['Accepted', 'Rejected', 'Cancelled', 'Completed'] as const;
  return {
    titulo: t('pdf.report.title', { name: nombre }),
    pagina: t('pdf.page.n', { n: '{n}' }),
    anonimo: t('pdf.comments.anonymous'),
    sinfecha: t('pdf.report.noDate'),
    faltan: t('pdf.report.missing'),
    ...Object.fromEntries([...tipos].map((k) => [k, t(claveDeTipo(k))])),
    sintexto: t('pdf.page.noText'),
    'columna-pagina': t('pdf.outline.pageLabel'),
    'columna-texto': t('pdf.report.marked'),
    'columna-tipo': t('pdf.field.type'),
    'columna-color': t('palette.colorLabel'),
    'columna-autor': t('pdf.meta.field.author'),
    'columna-comentario': t('pdf.kind.Text'),
    ...Object.fromEntries(COLORES.map((c) => [c.valor, t(c.clave)])),
    ...Object.fromEntries(estados.map((e) => [e, t(`pdf.comments.state.${e}`)])),
  };
}

export function ResumenDeComentarios({
  t,
  nombre,
  locale,
  fuente,
  clave,
  contenido,
  onAplicar,
  onCerrar,
  trabajando,
}: {
  t: DocsT;
  /** El del documento, sin «.pdf»: va en el título. */
  nombre: string;
  locale: string;
  fuente: FuentePdf;
  clave: string;
  contenido: Contenido;
  onAplicar: Aplicar;
  onCerrar: () => void;
  trabajando: boolean;
}) {
  const [que, setQue] = useState('lista');
  const [agrupar, setAgrupar] = useState('pagina');
  const { fallo, aplicar } = useAplicarYCerrar(t, onAplicar, onCerrar);
  const ninguno = (contenido.anotaciones ?? []).length === 0;
  const [formato, setFormato] = useState('txt');
  const [marcado, setMarcado] = useState<TextoMarcado | null>(null);
  const [falloAlLeer, setFalloAlLeer] = useState('');
  const [copiado, setCopiado] = useState(false);
  const leer = que === 'marcado' && !ninguno;
  useEffect(() => {
    if (!leer) return;
    let vivo = true;
    setMarcado(null);
    setFalloAlLeer('');
    setCopiado(false);
    const rotulos = JSON.stringify(rotulosDelInforme(t, nombre, contenido));
    fuente.textoMarcado({ formato, idioma: locale, rotulos }, clave || undefined).then(
      (m) => vivo && setMarcado(m),
      (e: unknown) => vivo && setFalloAlLeer(mensajeDeError(e, t, 'pdf.error.open')),
    );
    return () => {
      vivo = false;
    };
  }, [leer, formato, fuente, clave, locale, nombre, contenido, t]);
  const copiar = () =>
    navigator.clipboard.writeText(marcado!.texto).then(
      () => setCopiado(true),
      () => setFalloAlLeer(t('sheet.msg.clipboardDenied')),
    );
  const descargar = () => {
    descargarBlob(
      new Blob([marcado!.texto], { type: 'text/plain;charset=utf-8' }),
      `${nombre} - ${t('pdf.report.marked')}.${formato}`,
    );
    onCerrar();
  };
  const enviar = () =>
    void aplicar({
      op: 'resumen-comentarios',
      campos: {
        agrupar,
        ...(que === 'paginas' ? { conpaginas: '1' } : {}),
        rotulos: JSON.stringify(rotulosDelInforme(t, nombre, contenido)),
      },
      sufijo: t('pdf.suffix.report'),
    });
  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.comments.report')}
      apagado={que === 'marcado' ? !marcado?.cuantos : trabajando || ninguno}
      fallo={que === 'marcado' ? falloAlLeer : fallo}
      {...(que === 'marcado' ? { aplicar: t('pdf.menu.download') } : {})}
      onEnviar={que === 'marcado' ? descargar : enviar}
      onCerrar={onCerrar}
    >
      <Etiquetado rotulo={t('pdf.report.what')}>
        <select value={que} onChange={(e) => setQue(e.currentTarget.value)} class={CAMPO}>
          <option value="lista">{t('pdf.report.list')}</option>
          <option value="paginas">{t('pdf.report.pages')}</option>
          {puedeCopiar(contenido.permisos) && (
            <option value="marcado">{t('pdf.report.marked')}</option>
          )}
        </select>
      </Etiquetado>
      {que === 'marcado' ? (
        <>
          <Etiquetado rotulo={t('pivot.format')}>
            <select
              value={formato}
              onChange={(e) => setFormato(e.currentTarget.value)}
              class={CAMPO}
            >
              <option value="txt">.txt</option>
              <option value="csv">.csv</option>
              <option value="md">Markdown (.md)</option>
            </select>
          </Etiquetado>
          {marcado?.cuantos ? (
            <pre
              // eslint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- se recorre con las flechas
              tabIndex={0}
              aria-label={t('pdf.report.marked')}
              dir="auto"
              class="border-border bg-bg-subtle text-text sytue-focus-ring max-h-60 overflow-auto rounded-md border p-2 font-sans text-xs whitespace-pre-wrap"
            >
              {marcado.texto}
            </pre>
          ) : (
            falloAlLeer === '' && (
              <p role="status" class="text-text-subtle text-2xs">
                {t(ninguno || marcado ? 'pdf.report.marked.none' : 'pdf.ai.working')}
              </p>
            )
          )}
          <div class="flex items-center gap-2">
            <Button variant="secondary" disabled={!marcado?.cuantos} onClick={() => void copiar()}>
              {t('pdf.ai.copy')}
            </Button>
            <span role="status" class="text-text-subtle text-xs">
              {copiado && t('ai.copied')}
            </span>
          </div>
        </>
      ) : (
        <>
          <Etiquetado rotulo={t('common.groupBy')}>
            <select
              value={agrupar}
              onChange={(e) => setAgrupar(e.currentTarget.value)}
              class={CAMPO}
            >
              {GRUPOS.map(([id, clave]) => (
                <option key={id} value={id}>
                  {t(clave)}
                </option>
              ))}
            </select>
          </Etiquetado>
          <p class="text-text-subtle text-2xs">
            {t(ninguno ? 'pdf.comments.empty' : 'pdf.dialog.copyNote')}
          </p>
        </>
      )}
    </DialogoDePaginas>
  );
}
