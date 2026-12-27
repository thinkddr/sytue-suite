/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Resaltar, subrayar o tachar de una vez lo que se ha buscado. Las apariciones se repasan en
 * una lista con casillas, la misma de «Buscar para censurar». Fyne: `marcarhallado.go`.
 */
import { useState } from 'preact/hooks';
import { Checkbox, InlineHelp } from '@sytue/ui';
import type { DocsKey, DocsT } from '../i18n';
import { colorARGB, type AnotacionLeida, type AnotacionNueva } from './api';
import type { Herramienta } from './Barra';
import type { ZonaEncontrada } from './censurarBusqueda';
import { useNombreDePagina } from './rotulos';
import { useVista } from './vista';

/** Las que se enseñan; las demás se marcan igual. */
const MAX_LISTA = 200;

/** Lo que se le puede hacer a lo encontrado: su anotación, la que queda en el PDF y su nombre. */
export const MARCAS: readonly [tipo: string, leida: string, clave: DocsKey][] = [
  ['resaltado', 'Highlight', 'pdf.tool.highlight'],
  ['subrayado', 'Underline', 'pdf.tool.underline'],
  ['ondulado', 'Squiggly', 'pdf.tool.squiggle'],
  ['tachado', 'StrikeOut', 'pdf.tool.strike'],
];

/** Con qué herramienta se pone cada una: va con su color y su opacidad. */
const HERRAMIENTA: Record<string, Herramienta> = {
  resaltado: 'resaltar',
  subrayado: 'subrayar',
  ondulado: 'ondular',
  tachado: 'tachar',
};

/** Con más de esto entre sus lados, dos cajas no son la misma. */
const HOLGURA = 2;

const cajaDe = (zonas: ZonaEncontrada['zonas']): [number, number, number, number] => [
  Math.min(...zonas.map((z) => z[0])),
  Math.min(...zonas.map((z) => z[1])),
  Math.max(...zonas.map((z) => z[2])),
  Math.max(...zonas.map((z) => z[3])),
];

/**
 * Las que se pueden marcar: las que están escritas en una página, y no en un comentario ni en
 * el índice, y no llevan ya esa marca. Marcar dos veces lo mismo lo oscurece.
 */
export function porMarcar(
  lista: readonly ZonaEncontrada[],
  leida: string,
  puestas: readonly AnotacionLeida[],
): ZonaEncontrada[] {
  const suyas = puestas.filter((a) => a.tipo === leida);
  return lista.filter((h) => {
    if (h.comentario !== undefined || h.marcador !== undefined || h.encima) return false;
    if (h.zonas.length === 0) return false;
    const caja = cajaDe(h.zonas);
    return !suyas.some(
      (a) => a.pagina === h.pagina && a.rect.every((v, i) => Math.abs(v - caja[i]!) <= HOLGURA),
    );
  });
}

/** Lo encontrado, con una casilla por aparición para dejar fuera las que no. */
export function ElegirHallazgos({
  t,
  encontradas,
  descartadas,
  onDescartadas,
  onIrA,
}: {
  t: DocsT;
  encontradas: readonly ZonaEncontrada[];
  descartadas: ReadonlySet<number>;
  onDescartadas: (d: ReadonlySet<number>) => void;
  onIrA: (n: number) => void;
}) {
  const nombre = useNombreDePagina();
  const cambiar = (i: number) => {
    const s = new Set(descartadas);
    if (!s.delete(i)) s.add(i);
    onDescartadas(s);
  };
  return (
    <ul class="m-0 max-h-40 list-none space-y-1 overflow-auto p-0">
      {encontradas.slice(0, MAX_LISTA).map((c, i) => (
        <li key={i} class="bg-bg-subtle flex items-center gap-1.5 rounded-sm px-2 py-1">
          <label class="flex min-h-[24px] min-w-[24px] items-center pointer-coarse:min-h-[max(44px,2.75rem)]">
            <Checkbox
              checked={!descartadas.has(i)}
              aria-label={`${t('pdf.page.n', { n: nombre(c.pagina + 1) })}: ${c.texto}`}
              onChange={() => cambiar(i)}
            />
          </label>
          <button
            type="button"
            onClick={() => onIrA(c.pagina + 1)}
            class="sytue-focus-ring text-primary-text text-2xs min-h-[24px] shrink-0 rounded underline"
          >
            {t('pdf.page.n', { n: nombre(c.pagina + 1) })}
          </button>
          <span class="text-text text-2xs min-w-0 truncate">{c.texto}</span>
        </li>
      ))}
      {encontradas.length > MAX_LISTA && (
        <li class="text-text-subtle text-2xs">+{encontradas.length - MAX_LISTA}</li>
      )}
    </ul>
  );
}

const NINGUNA: ReadonlySet<number> = new Set();

export function MarcarHallazgos({
  t,
  anotaciones,
  onIrA,
  onAnotar,
  trabajando,
}: {
  t: DocsT;
  anotaciones: readonly AnotacionLeida[];
  onIrA: (n: number) => void;
  onAnotar: (anots: AnotacionNueva[]) => void;
  trabajando: boolean;
}) {
  const vista = useVista();
  const [cual, setCual] = useState(0);
  const [fuera, setFuera] = useState({ de: '', cuales: NINGUNA });
  const lista = vista?.hallazgos.lista ?? [];
  if (!vista || lista.length === 0) return null;
  const [tipo, leida] = MARCAS[cual]!;
  const herramienta = HERRAMIENTA[tipo]!;
  const { color, opacidad } = vista.trazoDe(herramienta);
  const quedan = porMarcar(lista, leida, anotaciones);
  // Lo descartado vale para esas apariciones: con otra búsqueda u otra marca, son otras.
  const estas = `${tipo}:${quedan.map((h) => `${h.pagina}/${h.zonas[0]!.join()}`).join(';')}`;
  const descartadas = fuera.de === estas ? fuera.cuales : NINGUNA;
  const marcar = () =>
    onAnotar(
      quedan
        .filter((_, i) => !descartadas.has(i))
        .map((h) => ({
          pagina: h.pagina,
          tipo,
          cuadros: h.zonas,
          color: colorARGB(color),
          opacidad: opacidad / 100,
          grosor: 1,
        })),
    );
  return (
    <details class="border-border rounded-md border p-2" data-marcar-hallazgos>
      <summary class="text-text sytue-focus-ring cursor-pointer rounded text-xs leading-6 pointer-coarse:leading-[max(44px,2.75rem)]">
        {t('pdf.markSearch.title')}
      </summary>
      <div class="mt-2 flex flex-col gap-1.5">
        <div class="flex items-center gap-2">
          <select
            class="border-border bg-surface text-text sytue-focus-ring min-w-0 flex-1 rounded-md border px-2 py-1.5 text-xs pointer-coarse:min-h-[max(44px,2.75rem)]"
            aria-label={t('pdf.markSearch.how')}
            value={String(cual)}
            onChange={(e) => setCual(Number(e.currentTarget.value))}
          >
            {MARCAS.map(([, , clave], i) => (
              <option key={clave} value={String(i)}>
                {t(clave)}
              </option>
            ))}
          </select>
          <input
            type="color"
            value={color}
            title={t('pdf.color.other')}
            aria-label={t('pdf.color.other')}
            onInput={(e) => vista.ponerTrazo(herramienta, { color: e.currentTarget.value })}
            class="sytue-focus-ring border-border h-7 w-9 shrink-0 cursor-pointer rounded-md border bg-transparent p-0.5 pointer-coarse:h-[max(44px,2.75rem)] pointer-coarse:w-[max(44px,2.75rem)]"
          />
        </div>
        {quedan.length === 0 ? (
          <InlineHelp>{t('pdf.markSearch.none')}</InlineHelp>
        ) : (
          <>
            <ElegirHallazgos
              t={t}
              encontradas={quedan}
              descartadas={descartadas}
              onDescartadas={(cuales) => setFuera({ de: estas, cuales })}
              onIrA={onIrA}
            />
            <button
              type="button"
              disabled={descartadas.size === quedan.length}
              aria-disabled={trabajando || undefined}
              onClick={() => {
                if (!trabajando) marcar();
              }}
              class="bg-primary sytue-focus-ring rounded-control self-start px-3 py-1.5 text-xs font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40 aria-disabled:opacity-40"
            >
              {t('pdf.markSearch.apply', { n: quedan.length - descartadas.size })}
            </button>
          </>
        )}
      </div>
    </details>
  );
}
