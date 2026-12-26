/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Recuento de palabras» del PDF: del documento o de unas páginas, y de lo que esté
 * seleccionado al abrirlo. Cuenta el motor (`pdfcontar.go`), que sabe qué palabras están
 * cortadas y qué se repite en cada página. Fyne: `recuento.go`.
 */
import { useEffect, useState } from 'preact/hooks';
import { InlineHelp, Modal, Table, type TableColumn } from '@sytue/ui';
import { intlTag, type Locale } from '@sytue/i18n';
import type { DocsKey, DocsT } from '../i18n';
import type { Recuento } from './api';
import { CampoDePaginas } from './camposDeDialogo';
import { mensajeDeError } from './errores';
import type { FuentePdf } from './fuente';
import { textoSeleccionado } from './seleccionTexto';
import { paginasEscritas } from './visor';

const FILAS: [keyof Recuento, DocsKey][] = [
  ['paginas', 'wordcount.pages'],
  ['palabras', 'wordcount.words'],
  ['caracteres', 'wordcount.characters'],
  ['sin_espacios', 'wordcount.charactersNoSpaces'],
  ['lineas', 'wordcount.lines'],
];

/** Lo que se espera a que se acabe de escribir qué páginas. */
const ESPERA = 400;

export function RecuentoDePalabras({
  t,
  locale,
  fuente,
  clave,
  total,
  onCerrar,
}: {
  t: DocsT;
  locale: Locale;
  fuente: FuentePdf;
  clave: string;
  total: number;
  onCerrar: () => void;
}) {
  const [texto] = useState(textoSeleccionado);
  const [paginas, setPaginas] = useState('');
  const [cuenta, setCuenta] = useState<{ paginas: Recuento; seleccion?: Recuento } | null>(null);
  const [fallo, setFallo] = useState('');
  const mal = paginas.trim() !== '' && paginasEscritas(paginas, total) === null;

  useEffect(() => {
    if (mal) return;
    let vivo = true;
    const reloj = setTimeout(
      () =>
        void fuente.contar(paginas.trim(), texto, clave || undefined).then(
          (c) => {
            if (!vivo) return;
            setCuenta(c);
            setFallo('');
          },
          (e: unknown) => vivo && setFallo(mensajeDeError(e, t, 'pdf.error.open')),
        ),
      paginas === '' ? 0 : ESPERA,
    );
    return () => {
      vivo = false;
      clearTimeout(reloj);
    };
  }, [paginas, mal, texto, fuente, clave, t]);

  const numero = new Intl.NumberFormat(intlTag(locale));
  type Fila = (typeof FILAS)[number];
  const columna = (de: Recuento | undefined, rotulo: string): TableColumn<Fila> => ({
    key: rotulo,
    header: rotulo,
    align: 'end',
    // Lo seleccionado no son páginas.
    cell: ([k]) => (
      <span class="tabular-nums">
        {de && (k !== 'paginas' || de.paginas > 0) ? numero.format(de[k] ?? 0) : ''}
      </span>
    ),
  });
  const contado = cuenta?.paginas;
  return (
    <Modal open onClose={onCerrar} title={t('wordcount.title')} size="md">
      <div class="flex flex-col gap-3 text-sm">
        <CampoDePaginas t={t} total={total} valor={paginas} onValor={setPaginas} />
        <div aria-live="polite" aria-busy={cuenta === null} class="flex flex-col gap-3">
          <Table
            columns={[
              {
                key: 'dato',
                header: <span class="sr-only">{t('wordcount.title')}</span>,
                cell: ([, clave]) => <span class="text-text">{t(clave)}</span>,
              },
              ...(cuenta?.seleccion ? [columna(cuenta.seleccion, t('wordcount.selection'))] : []),
              columna(
                contado,
                t(contado && contado.paginas < total ? 'wordcount.pages' : 'wordcount.document'),
              ),
            ]}
            rows={FILAS}
            rowKey={([k]) => k}
            caption={t('wordcount.title')}
          />
          {!cuenta && !fallo && <p class="text-text-muted m-0 text-xs">{t('pdf.ai.working')}</p>}
          {!!contado?.repetidas && (
            <p class="text-text-muted m-0 text-xs">
              {t('pdf.count.repeated', { n: numero.format(contado.repetidas) })}
            </p>
          )}
          {!!contado?.sin_leer && (
            <InlineHelp tone="warning">
              {t('pdf.outline.partial', {
                n: numero.format(contado.paginas - contado.sin_leer),
              })}
            </InlineHelp>
          )}
        </div>
        {fallo && <InlineHelp tone="danger">{fallo}</InlineHelp>}
      </div>
    </Modal>
  );
}
