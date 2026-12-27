/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se hace con el índice sin escribirlo a mano: sacarlo de los títulos del documento
 * —se propone, y se guarda desde el editor— y ponerlo en una página. Fyne: `indicetitulos.go`.
 */
import { useRef, useState } from 'preact/hooks';
import { InlineHelp } from '@sytue/ui';
import type { DocsT } from '../i18n';
import type { Marcador, MarcadoresPropuestos } from './api';
import { CAMPO, Etiquetado } from './camposDeDialogo';
import { mensajeDeError } from './errores';
import { useFuentePdf } from './fuente';
import type { Aplicar } from './Paneles';

const BOTON =
  'border-border text-text hover:bg-bg-subtle sytue-focus-ring rounded-control border px-2 py-1.5 text-xs font-medium disabled:opacity-40';

/** Fuera del componente: con otra función en cada repintado, el foco volvería cada vez. */
export const enfocar = (nodo: HTMLElement | null) => nodo?.focus();

/** El índice que se propone y lo que hay que saber de él. */
export interface Propuesta {
  marcadores: Marcador[];
  notas: string[];
}

export function CrearDesdeTitulos({
  t,
  path,
  clave,
  marcadores,
  total,
  trabajando,
  onPropuesta,
}: {
  t: DocsT;
  path: string;
  clave: string;
  marcadores: Marcador[];
  total: number;
  trabajando: boolean;
  onPropuesta: (p: Propuesta) => void;
}) {
  const fuente = useFuentePdf(path);
  const [pregunta, setPregunta] = useState(false);
  const [leyendo, setLeyendo] = useState(false);
  const [dicho, setDicho] = useState('');
  const boton = useRef<HTMLButtonElement>(null);

  // El botón pulsado se va con la pregunta: el foco vuelve al que la abrió.
  const cerrarPregunta = () => {
    setPregunta(false);
    boton.current?.focus();
  };

  const leer = async (delante: Marcador[]) => {
    cerrarPregunta();
    setDicho('');
    setLeyendo(true);
    let r: MarcadoresPropuestos;
    try {
      r = await fuente.proponerIndice(clave || undefined);
    } catch (e) {
      setDicho(mensajeDeError(e, t, 'pdf.error.open'));
      return;
    } finally {
      setLeyendo(false);
    }
    const parcial = r.leidas < total ? [t('pdf.outline.partial', { n: String(r.leidas) })] : [];
    if (r.marcadores.length === 0) {
      setDicho([t('pdf.outline.noTitles'), ...parcial].join(' '));
      return;
    }
    onPropuesta({
      marcadores: [...delante, ...r.marcadores],
      notas: [
        t('pdf.outline.proposed'),
        ...parcial,
        ...(r.recortado ? [t('pdf.outline.trimmed')] : []),
      ],
    });
  };

  return (
    <div class="flex flex-col gap-1">
      <button
        ref={boton}
        type="button"
        aria-disabled={leyendo || trabajando}
        aria-expanded={marcadores.length > 0 ? pregunta : undefined}
        onClick={() => {
          if (leyendo || trabajando) return;
          if (marcadores.length > 0) setPregunta(true);
          else void leer([]);
        }}
        class={`${BOTON} aria-disabled:opacity-40`}
      >
        {t('pdf.outline.fromTitles')}
      </button>
      {pregunta && (
        <div role="group" aria-label={t('pdf.outline.fromTitles')} class="flex flex-col gap-1">
          <p class="text-text px-1 text-xs">{t('pdf.outline.already')}</p>
          <div class="flex flex-wrap gap-1">
            <button type="button" ref={enfocar} onClick={() => void leer([])} class={BOTON}>
              {t('pdf.outline.replace')}
            </button>
            <button type="button" onClick={() => void leer(marcadores)} class={BOTON}>
              {t('pdf.outline.append')}
            </button>
            <button type="button" onClick={cerrarPregunta} class={BOTON}>
              {t('pdf.outline.cancel')}
            </button>
          </div>
        </div>
      )}
      <div role="status" class="text-text-muted px-1 text-xs empty:hidden">
        {leyendo ? t('pdf.outline.reading') : dicho}
      </div>
    </div>
  );
}

export function PonerPaginaDeIndice({
  t,
  total,
  trabajando,
  onAplicar,
}: {
  t: DocsT;
  total: number;
  trabajando: boolean;
  onAplicar: Aplicar;
}) {
  const [tras, setTras] = useState('0');
  return (
    <details class="border-border mt-1 rounded-md border">
      <summary class="text-text sytue-focus-ring cursor-pointer rounded-md px-2 py-1.5 text-xs font-medium pointer-coarse:py-0 pointer-coarse:leading-[max(44px,2.75rem)]">
        {t('pdf.outline.page')}
      </summary>
      <form
        class="flex flex-col gap-2 px-2 pb-2"
        onSubmit={(e) => {
          e.preventDefault();
          if (trabajando) return;
          void onAplicar(
            {
              op: 'paginas',
              campos: { op: 'indice', tras, titulo: t('pdf.panel.outline') },
              sufijo: t('pdf.suffix.outline'),
            },
            '',
          );
        }}
      >
        <InlineHelp>{t('pdf.outline.pageNote')}</InlineHelp>
        <Etiquetado rotulo={t('pdf.insert.after')}>
          <input
            type="number"
            required
            min={0}
            max={total}
            step={1}
            value={tras}
            onInput={(e) => setTras(e.currentTarget.value)}
            class={CAMPO}
          />
          <span class="text-text-subtle text-2xs">{t('pdf.insert.afterHint')}</span>
        </Etiquetado>
        <button
          type="submit"
          aria-disabled={trabajando || undefined}
          class={`${BOTON} self-start aria-disabled:opacity-40`}
        >
          {t('pdf.apply')}
        </button>
      </form>
    </details>
  );
}
