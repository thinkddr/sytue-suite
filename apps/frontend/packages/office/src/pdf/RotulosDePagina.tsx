/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Etiquetas de página»: por tramos, cómo se llama cada una (`rotulos.ts`). El primero es
 * siempre el de la página 1. Fyne: `rotulos.go`.
 */
import { useRef, useState } from 'preact/hooks';
import { Button, Icon, IconButton, InlineHelp } from '@sytue/ui';
import type { DocsT } from '../i18n';
import type { Contenido } from './api';
import { CAMPO, DialogoDePaginas, Etiquetado, useAplicarYCerrar } from './camposDeDialogo';
import type { Aplicar } from './Paneles';
import type { EstiloDeRotulo, TramoDeRotulos } from './rotulos';

const ESTILOS: readonly [EstiloDeRotulo, string][] = [
  ['D', '1, 2, 3'],
  ['r', 'i, ii, iii'],
  ['R', 'I, II, III'],
  ['a', 'a, b, c'],
  ['A', 'A, B, C'],
];

/** Lo que admite el motor (`pdfrotulos.go`). */
const TOPE_DE_PRIMERO = 999_999;
const TOPE_DE_PREFIJO = 200;

/** Los números, como se escriben: un campo a medias no es un cero. */
interface Fila extends Omit<TramoDeRotulos, 'desde' | 'primero'> {
  desde: string;
  primero: string;
}

const aFila = (x: TramoDeRotulos): Fila => ({
  ...x,
  desde: String(x.desde),
  primero: String(x.primero),
});
/** Como se ve un documento sin etiquetas. */
const SIN_ETIQUETAS: Fila = aFila({ desde: 1, estilo: 'D', prefijo: '', primero: 1 });

function filasDe(contenido: Contenido): Fila[] {
  const filas = (contenido.rotulos?.tramos ?? []).map(aFila);
  return filas[0]?.desde === '1' ? filas : [SIN_ETIQUETAS, ...filas];
}

export function RotulosDePagina({
  t,
  contenido,
  paginaActual,
  onAplicar,
  onCerrar,
  trabajando,
}: {
  t: DocsT;
  contenido: Contenido;
  paginaActual: number;
  onAplicar: Aplicar;
  onCerrar: () => void;
  trabajando: boolean;
}) {
  const { total } = contenido;
  const [filas, setFilas] = useState(() => filasDe(contenido));
  const anadir = useRef<HTMLDivElement>(null);
  const { fallo, aplicar } = useAplicarYCerrar(t, onAplicar, onCerrar);
  const paginas = filas.map((f) => Number(f.desde));
  const repetida = new Set(paginas).size < paginas.length;
  const igual = JSON.stringify(filas) === JSON.stringify(filasDe(contenido));

  const cambiar = (cual: number, con: Partial<Fila>) =>
    setFilas((ya) => ya.map((f, i) => (i === cual ? { ...f, ...con } : f)));
  /** Desde la página que se mira; si ya empieza ahí uno, detrás del último. */
  const otra = paginas.includes(paginaActual) ? Math.max(...paginas) + 1 : paginaActual;

  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.menu.labels')}
      size="lg"
      apagado={trabajando || repetida || igual}
      fallo={fallo}
      onEnviar={() =>
        void aplicar(
          {
            op: 'rotulos',
            datos: filas.map((f) => ({
              ...f,
              desde: Number(f.desde),
              primero: Number(f.primero),
            })),
          },
          t('pdf.labels.saved'),
        )
      }
      onCerrar={onCerrar}
    >
      <p class="text-text-muted text-xs">{t('pdf.labels.note')}</p>
      <ul class="m-0 flex list-none flex-col gap-2 p-0">
        {filas.map((f, i) => (
          <li
            key={i}
            // Los campos se llaman igual en cada fila: el grupo dice de qué tramo son.
            role="group"
            aria-label={`${t('pdf.labels.from')} ${f.desde}`}
            class="flex flex-wrap items-end gap-2"
          >
            <Etiquetado rotulo={t('pdf.labels.from')} class="w-28">
              <input
                type="number"
                required
                min={1}
                max={total}
                step={1}
                value={f.desde}
                disabled={i === 0}
                onInput={(e) => cambiar(i, { desde: e.currentTarget.value })}
                class={CAMPO}
              />
            </Etiquetado>
            <Etiquetado rotulo={t('pdf.labels.style')} class="w-36">
              <select
                value={f.estilo}
                onChange={(e) => cambiar(i, { estilo: e.currentTarget.value as EstiloDeRotulo })}
                class={CAMPO}
              >
                {ESTILOS.map(([id, muestra]) => (
                  <option key={id} value={id}>
                    {muestra}
                  </option>
                ))}
                <option value="">{t('pdf.labels.none')}</option>
              </select>
            </Etiquetado>
            <Etiquetado rotulo={t('pdf.dialog.capas.prefix')} class="min-w-32 flex-1">
              <input
                value={f.prefijo}
                maxLength={TOPE_DE_PREFIJO}
                onInput={(e) => cambiar(i, { prefijo: e.currentTarget.value })}
                class={CAMPO}
              />
            </Etiquetado>
            <Etiquetado rotulo={t('pdf.dialog.capas.first')} class="w-28">
              <input
                type="number"
                required
                min={0}
                max={TOPE_DE_PRIMERO}
                step={1}
                value={f.primero}
                disabled={f.estilo === ''}
                onInput={(e) => cambiar(i, { primero: e.currentTarget.value })}
                class={CAMPO}
              />
            </Etiquetado>
            <IconButton
              type="button"
              tone="danger"
              label={t('pdf.labels.remove', { n: f.desde })}
              disabled={i === 0}
              onClick={() => {
                setFilas(filas.filter((_, j) => j !== i));
                // El botón se va con su fila, y el foco con él.
                anadir.current?.querySelector('button')?.focus();
              }}
            >
              <Icon name="trash" size={16} />
            </IconButton>
          </li>
        ))}
      </ul>
      {repetida && <InlineHelp tone="danger">{t('pdf.labels.repeated')}</InlineHelp>}
      <div ref={anadir} class="flex flex-wrap gap-2">
        <Button
          variant="secondary"
          size="sm"
          disabled={otra > total}
          onClick={() => setFilas([...filas, { ...SIN_ETIQUETAS, desde: String(otra) }])}
        >
          {t('pdf.labels.add')}
        </Button>
        {contenido.rotulos && (
          <Button variant="ghost" size="sm" onClick={() => setFilas([SIN_ETIQUETAS])}>
            {t('pdf.labels.clear')}
          </Button>
        )}
      </div>
    </DialogoDePaginas>
  );
}
