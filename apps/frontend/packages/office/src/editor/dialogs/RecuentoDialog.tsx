/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Recuento de palabras» de Docus (Ctrl/⌘ Mayús C, o la cifra de la barra de estado):
 * páginas, palabras, caracteres con y sin espacios y párrafos del documento y, si hay
 * selección, también los de ella en una columna aparte, como Word y Docs de Google.
 * Debajo, el objetivo de palabras de quien escribe (de este dispositivo, no del documento) y
 * lo fácil que se lee el texto.
 *
 * Las cifras llegan ya contadas (recuento.ts): el diálogo es una foto del momento en
 * que se abrió, no se recalcula mientras se lee.
 */
import type { JSX } from 'preact';
import { useMemo, useState } from 'preact/hooks';
import { FieldGroup, Input, Modal, ProgressBar, Table, cx, type TableColumn } from '@sytue/ui';
import { intlTag, type Locale } from '@sytue/i18n';
import type { DocsKey, DocsT } from '../../i18n';
import { legibilidad, type Banda } from '../legibilidad';
import { OBJETIVO_MAXIMO } from '../recuerdos';
import { minutosDeLectura, type CifrasTexto } from '../recuento';

export interface RecuentoDocumento extends CifrasTexto {
  paginas: number;
}

export interface RecuentoDialogProps {
  open: boolean;
  onClose: () => void;
  t: DocsT;
  locale: Locale;
  documento: RecuentoDocumento;
  /** null: no hay selección y la columna no sale. */
  seleccion: CifrasTexto | null;
  /** El texto entero y su idioma, para la legibilidad; en Calcus y Diapos no hay. */
  texto: string;
  idioma: string;
  /** Palabras que se quiere escribir en este documento (0, sin objetivo). */
  objetivo: number;
  alCambiarObjetivo: (palabras: number) => void;
}

const BANDA: Record<Banda, DocsKey> = {
  muyFacil: 'readability.veryEasy',
  facil: 'readability.easy',
  normal: 'readability.normal',
  dificil: 'readability.hard',
  muyDificil: 'readability.veryHard',
};

/** El objetivo de palabras: cuánto se quiere escribir y cuánto se lleva. */
function Objetivo(p: {
  t: DocsT;
  numero: Intl.NumberFormat;
  palabras: number;
  objetivo: number;
  alCambiar: (n: number) => void;
}): JSX.Element {
  const { t, numero, palabras, objetivo } = p;
  const [valor, setValor] = useState(objetivo ? String(objetivo) : '');
  const parte = objetivo ? Math.min(1, palabras / objetivo) : 0;
  return (
    <section class="mt-4 flex flex-col gap-2" aria-label={t('goal.title')}>
      <FieldGroup htmlFor="sytue-objetivo" label={t('goal.title')} help={t('goal.hint')}>
        <Input
          id="sytue-objetivo"
          aria-describedby="sytue-objetivo-help"
          type="number"
          inputMode="numeric"
          min={0}
          max={OBJETIVO_MAXIMO}
          value={valor}
          onInput={(e) => {
            const v = e.currentTarget.value;
            setValor(v);
            const n = Math.floor(Number(v));
            p.alCambiar(n > 0 && n <= OBJETIVO_MAXIMO ? n : 0);
          }}
        />
      </FieldGroup>
      {objetivo > 0 && (
        <>
          <ProgressBar value={parte} label={t('goal.title')} />
          <p class="text-text-muted m-0 text-sm tabular-nums" role="status">
            {palabras >= objetivo
              ? t('goal.reached')
              : t('goal.left', { n: numero.format(objetivo - palabras) })}
          </p>
        </>
      )}
    </section>
  );
}

/** Lo fácil que se lee, con las frases largas a la vista. */
function LegibilidadDelTexto(p: {
  t: DocsT;
  numero: Intl.NumberFormat;
  texto: string;
  idioma: string;
}): JSX.Element {
  const { t, numero } = p;
  const l = useMemo(() => legibilidad(p.texto, p.idioma), [p.texto, p.idioma]);
  return (
    <section class="mt-4 flex flex-col gap-1" aria-label={t('readability.title')}>
      <h3 class="text-text m-0 text-sm font-semibold">{t('readability.title')}</h3>
      <p class={cx('m-0 text-sm', l ? 'text-text' : 'text-text-muted')}>
        {l ? (
          <>
            {t(BANDA[l.banda])}{' '}
            <span class="text-text-muted tabular-nums">
              ({numero.format(l.indice)}/100 ·{' '}
              {t('readability.sentence', { n: numero.format(l.palabrasPorFrase) })})
            </span>
          </>
        ) : (
          t('readability.none')
        )}
      </p>
    </section>
  );
}

type Fila = { clave: DocsKey; doc: number; sel: number | null };

export function RecuentoDialog({
  open,
  onClose,
  t,
  locale,
  documento,
  seleccion,
  texto,
  idioma,
  objetivo,
  alCambiarObjetivo,
}: RecuentoDialogProps): JSX.Element {
  const numero = new Intl.NumberFormat(intlTag(locale));
  const filas: Fila[] = [
    // Las páginas de una selección no se pueden contar sin maquetarla aparte: se deja
    // la celda vacía antes que dar un número inventado.
    { clave: 'wordcount.pages', doc: documento.paginas, sel: null },
    { clave: 'wordcount.words', doc: documento.palabras, sel: seleccion?.palabras ?? null },
    {
      clave: 'wordcount.characters',
      doc: documento.caracteres,
      sel: seleccion?.caracteres ?? null,
    },
    {
      clave: 'wordcount.charactersNoSpaces',
      doc: documento.caracteresSinEspacios,
      sel: seleccion?.caracteresSinEspacios ?? null,
    },
    { clave: 'wordcount.paragraphs', doc: documento.parrafos, sel: seleccion?.parrafos ?? null },
    // Lo que se tarda en leer: lo que se pregunta antes de mandar un texto o de leerlo en voz
    // alta, y que con las palabras a la vista había que calcular a mano.
    {
      clave: 'wordcount.readingTime',
      doc: minutosDeLectura(documento.palabras),
      sel: seleccion ? minutosDeLectura(seleccion.palabras) : null,
    },
  ];
  const cifra = (n: number | null): string => (n === null ? '' : numero.format(n));
  const columnas: TableColumn<Fila>[] = [
    {
      key: 'dato',
      header: <span class="sr-only">{t('wordcount.title')}</span>,
      cell: (f) => <span class="text-text">{t(f.clave)}</span>,
    },
    ...(seleccion
      ? [
          {
            key: 'seleccion',
            header: t('wordcount.selection'),
            align: 'end' as const,
            cell: (f: Fila) => <span class="tabular-nums">{cifra(f.sel)}</span>,
          },
        ]
      : []),
    {
      key: 'documento',
      header: t('wordcount.document'),
      align: 'end',
      cell: (f) => <span class="tabular-nums">{cifra(f.doc)}</span>,
    },
  ];

  return (
    <Modal open={open} onClose={onClose} title={t('wordcount.title')} size="md">
      <Table
        columns={columnas}
        rows={filas}
        rowKey={(f) => f.clave}
        caption={t('wordcount.title')}
      />
      <Objetivo
        t={t}
        numero={numero}
        palabras={documento.palabras}
        objetivo={objetivo}
        alCambiar={alCambiarObjetivo}
      />
      <LegibilidadDelTexto t={t} numero={numero} texto={texto} idioma={idioma} />
    </Modal>
  );
}
