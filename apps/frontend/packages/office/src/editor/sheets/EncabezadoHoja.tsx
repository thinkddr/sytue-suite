/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El cuadro del encabezado y el pie de una hoja impresa: tres zonas arriba y tres abajo, donde se
 * escribe y se insertan campos. Lo que se escribe en cada una, en encabezado.ts.
 */
import type { JSX } from 'preact';
import { useId, useLayoutEffect, useRef, useState } from 'preact/hooks';
import { Button, Checkbox, FieldGroup, IconButton, SegmentedControl, Textarea } from '@sytue/ui';
import { useT } from '../context';
import { EditorIcon } from '../icons';
import type { SheetHeaderFooter, SheetHeaderFooterPart } from '../types';
import { Cuadro } from './CuadroHoja';
import type { Salidas } from './DialogosHoja';
import {
  CAMPOS_ZONA,
  ENCABEZADO_DE_SERIE,
  MAX_ZONAS,
  textoDeZona,
  zonaDeTexto,
  type NombresCampo,
  type TextoZona,
} from './encabezado';

const SITIOS = ['header', 'footer'] as const;
type Sitio = (typeof SITIOS)[number];
const ZONAS = [
  ['image.align.left', 'text-left'],
  ['image.align.center', 'text-center'],
  ['image.align.right', 'text-right'],
] as const;
const ASPECTOS = [
  ['b', 'format.bold', 'bold'],
  ['i', 'format.italic', 'italic'],
  ['u', 'format.underline', 'underline'],
] as const;

/** De qué páginas es lo que se escribe. */
type Cuales = 'todas' | 'first' | 'even';
type Escrito = Record<Sitio, TextoZona[]>;

/** Los nombres de los campos, como se escriben entre corchetes. */
export function useNombresCampo(): NombresCampo {
  const t = useT();
  return {
    P: t('pdf.outline.pageLabel'),
    N: t('wordcount.pages'),
    D: t('valid.kind.date'),
    T: t('sheet.mask.time'),
    F: t('names.scope.book'),
    A: t('sheet.hf.sheet'),
  };
}

export function EncabezadoYPie({
  antes,
  onClose,
  onHacer,
}: Salidas & { antes: SheetHeaderFooter | undefined }): JSX.Element {
  const t = useT();
  const id = useId();
  const nombres = useNombresCampo();
  const escribir = (p: SheetHeaderFooterPart | undefined): Escrito => {
    const de = (s: Sitio): TextoZona[] =>
      ZONAS.map((_, i) => textoDeZona(p?.[s]?.[i] ?? '', nombres));
    return { header: de('header'), footer: de('footer') };
  };
  const [partes, setPartes] = useState<Record<Cuales, Escrito>>(() => ({
    todas: escribir(antes ?? ENCABEZADO_DE_SERIE),
    first: escribir(antes?.first),
    even: escribir(antes?.even ?? antes ?? ENCABEZADO_DE_SERIE),
  }));
  const [aparte, setAparte] = useState({
    first: antes?.first !== undefined,
    even: antes?.even !== undefined,
  });
  const [cuales, setCuales] = useState<Cuales>('todas');
  /** Dónde se escribió por última vez: ahí van los campos. */
  const [en, setEn] = useState<{ sitio: Sitio; zona: number }>({ sitio: 'header', zona: 1 });
  const cursorRef = useRef<number | null>(null);

  const idDe = (sitio: Sitio, zona: number): string => `${id}-${sitio}${zona}`;
  const caja = (): HTMLTextAreaElement | null =>
    document.getElementById(idDe(en.sitio, en.zona)) as HTMLTextAreaElement | null;
  useLayoutEffect(() => {
    if (cursorRef.current === null) return;
    const c = caja();
    c?.focus();
    c?.setSelectionRange(cursorRef.current, cursorRef.current);
    cursorRef.current = null;
  });

  const actual = partes[cuales];
  /** Los botones actúan sobre la zona en la que está el cursor, que no se mueve de ella. */
  const enSuZona = {
    'aria-controls': idDe(en.sitio, en.zona),
    onMouseDown: (e: MouseEvent): void => e.preventDefault(),
  };
  const poner = (sitio: Sitio, zona: number, cambio: Partial<TextoZona>): void =>
    setPartes((ps) => ({
      ...ps,
      [cuales]: {
        ...ps[cuales],
        [sitio]: ps[cuales][sitio].map((z, i) => (i === zona ? { ...z, ...cambio } : z)),
      },
    }));

  /** Pone algo donde está el cursor; con `despues`, alrededor de lo seleccionado. */
  const insertar = (delante: string, despues?: string): void => {
    const z = actual[en.sitio][en.zona]!;
    const c = caja();
    const [a, b] = [c?.selectionStart ?? z.texto.length, c?.selectionEnd ?? z.texto.length];
    const dentro = despues === undefined ? '' : z.texto.slice(a, b) + despues;
    cursorRef.current = a + delante.length + dentro.length;
    poner(en.sitio, en.zona, { texto: z.texto.slice(0, a) + delante + dentro + z.texto.slice(b) });
  };
  const alternar = (k: 'b' | 'i' | 'u'): void => {
    const z = actual[en.sitio][en.zona]!;
    const c = caja();
    const parte = c && c.selectionStart !== c.selectionEnd;
    if (parte && c.selectionEnd - c.selectionStart < z.texto.length) insertar(`[${k}]`, `[${k}]`);
    else poner(en.sitio, en.zona, { [k]: !z[k] });
  };

  const codigos = (p: Escrito): Required<SheetHeaderFooterPart> => {
    const de = (s: Sitio) =>
      p[s].map((z) => zonaDeTexto(z, nombres)) as Required<SheetHeaderFooterPart>[Sitio];
    return { header: de('header'), footer: de('footer') };
  };
  const orden: SheetHeaderFooter = {
    ...codigos(partes.todas),
    ...(aparte.first ? { first: codigos(partes.first) } : {}),
    ...(aparte.even ? { even: codigos(partes.even) } : {}),
  };
  const largo = (p: SheetHeaderFooterPart | undefined, s: Sitio): boolean =>
    (p?.[s]?.join('').length ?? 0) > MAX_ZONAS;
  const parteDe: Record<Cuales, SheetHeaderFooterPart | undefined> = {
    todas: orden,
    first: orden.first,
    even: orden.even,
  };

  const opciones: { valor: Cuales; rotulo: string }[] = [
    { valor: 'todas', rotulo: t(aparte.even ? 'pdf.pages.odd' : 'pdf.measure.allPages') },
    ...(aparte.even ? [{ valor: 'even' as const, rotulo: t('pdf.pages.even') }] : []),
    ...(aparte.first ? [{ valor: 'first' as const, rotulo: t('pdf.page.first') }] : []),
  ];

  return (
    <Cuadro
      titulo={t('sheet.hf.title')}
      size="md"
      aceptar={t('action.apply')}
      apagado={Object.values(parteDe).some((p) => SITIOS.some((s) => largo(p, s)))}
      onClose={onClose}
      onAceptar={() => onHacer('headerfooter', JSON.stringify(orden))}
    >
      <div class="flex flex-col gap-2">
        {(['first', 'even'] as const).map((k) => (
          <Checkbox
            key={k}
            label={t(k === 'first' ? 'insert.differentFirstPage' : 'sheet.hf.evenDiff')}
            checked={aparte[k]}
            onChange={(e) => {
              const si = e.currentTarget.checked;
              setAparte((x) => ({ ...x, [k]: si }));
              setCuales(si ? k : 'todas');
            }}
          />
        ))}
      </div>
      {opciones.length > 1 && (
        <SegmentedControl
          aria-label={t('wordcount.pages')}
          opciones={opciones}
          valor={cuales}
          onChange={setCuales}
        />
      )}
      <div class="flex flex-col gap-1.5">
        <div
          role="group"
          aria-label={t('form.field.insert')}
          class="flex flex-wrap items-center gap-1"
        >
          {CAMPOS_ZONA.map((c) => (
            <Button
              key={c}
              size="sm"
              variant="secondary"
              {...enSuZona}
              onClick={() => insertar(`[${nombres[c]}]`)}
            >
              {nombres[c]}
            </Button>
          ))}
          {ASPECTOS.map(([k, rotulo, icono]) => (
            <IconButton
              key={k}
              label={t(rotulo)}
              showTitle
              size="sm"
              pressed={actual[en.sitio][en.zona]![k]}
              {...enSuZona}
              onClick={() => alternar(k)}
            >
              <EditorIcon name={icono} />
            </IconButton>
          ))}
        </div>
        <p class="text-text-muted m-0 text-sm">{t('sheet.hf.help', { field: nombres.P })}</p>
      </div>
      {SITIOS.map((s) => {
        const mal = largo(parteDe[cuales], s);
        return (
          <fieldset key={s} class="m-0 min-w-0 border-0 p-0">
            <legend class="mb-1.5 p-0 text-sm font-semibold">
              {t(s === 'header' ? 'insert.header' : 'insert.footer')}
            </legend>
            <div class="grid gap-2 sm:grid-cols-3">
              {ZONAS.map(([rotulo, lado], i) => {
                const z = actual[s][i]!;
                return (
                  <FieldGroup key={rotulo} label={t(rotulo)} htmlFor={idDe(s, i)}>
                    <Textarea
                      id={idDe(s, i)}
                      rows={2}
                      value={z.texto}
                      invalid={mal}
                      class={`${lado} ${z.b ? 'font-bold' : ''} ${z.i ? 'italic' : ''} ${z.u ? 'underline' : ''}`}
                      onFocus={() => setEn({ sitio: s, zona: i })}
                      onInput={(e) => poner(s, i, { texto: e.currentTarget.value })}
                    />
                  </FieldGroup>
                );
              })}
            </div>
            {mal && (
              <p class="text-danger-text m-0 mt-1 text-sm" role="alert">
                {t('sheet.hf.tooLong', { max: MAX_ZONAS })}
              </p>
            )}
          </fieldset>
        );
      })}
      <div>
        <Button
          size="sm"
          variant="ghost"
          onClick={() => {
            setPartes((ps) => ({ ...ps, todas: escribir(ENCABEZADO_DE_SERIE) }));
            setAparte({ first: false, even: false });
            setCuales('todas');
          }}
        >
          {t('pdf.fields.reset')}
        </Button>
      </div>
    </Cuadro>
  );
}
