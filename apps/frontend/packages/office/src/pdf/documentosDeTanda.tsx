/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los documentos de una tanda —reunir datos, una acción por lotes, buscar en varios—: rutas o
 * carpetas de Drive, una por línea, y ficheros del equipo.
 */
import { useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { CAMPO, Etiquetado, FicherosDelEquipo } from './camposDeDialogo';
import type { FuentePdf } from './fuente';
import { MAX_DOCUMENTOS, type DocumentoOmitido } from './hojas';

export const carpetaDe = (ruta: string): string => ruta.slice(0, ruta.lastIndexOf('/') + 1);
export const nombreDe = (ruta: string): string => ruta.slice(ruta.lastIndexOf('/') + 1);

/** Uno de los de la tanda. El del equipo lleva la ruta que tendría junto al abierto. */
export interface Turno {
  ruta: string;
  fichero?: File;
}

/** Los campos para decirlos, y lo que se ha dicho. */
export function useDocumentos(t: DocsT, alEmpezar: string) {
  const [escritas, setEscritas] = useState(alEmpezar);
  const [ficheros, setFicheros] = useState<File[]>([]);
  const rutas = escritas
    .split('\n')
    .map((r) => r.trim())
    .filter((r) => r !== '');
  return {
    escritas,
    rutas,
    ficheros,
    hay: rutas.length + ficheros.length > 0,
    campos: (
      <>
        <Etiquetado rotulo={t('pdf.data.gather.paths')}>
          <textarea
            rows={3}
            value={escritas}
            onInput={(e) => setEscritas(e.currentTarget.value)}
            class={`${CAMPO} font-mono`}
          />
          <span class="text-text-subtle text-2xs">{t('pdf.data.gather.folder')}</span>
        </Etiquetado>
        <FicherosDelEquipo
          rotulo={t('pdf.data.gather.device')}
          elegido={ficheros.map((f) => f.name).join(', ')}
          tipos="application/pdf,.pdf"
          varios
          onElegir={setFicheros}
        />
      </>
    ),
  };
}

/** Uno a uno y en orden; `mal` dice por qué no se puede empezar. */
export async function turnosDe(p: {
  t: DocsT;
  fuente: FuentePdf;
  /** El del documento abierto. */
  path: string;
  rutas: string[];
  ficheros: File[];
  /** Los que, aunque estén en una carpeta, no entran. */
  sobra?: (ruta: string) => boolean;
}): Promise<{ turnos: Turno[]; omitidos: DocumentoOmitido[]; mal: string }> {
  const { rutas, omitidos } = await p.fuente.pdfsDe(p.rutas);
  const turnos: Turno[] = [
    ...rutas.filter((r) => p.rutas.includes(r) || !p.sobra?.(r)).map((ruta) => ({ ruta })),
    ...p.ficheros.map((fichero) => ({ ruta: carpetaDe(p.path) + fichero.name, fichero })),
  ];
  const mal =
    turnos.length > MAX_DOCUMENTOS
      ? p.t('pdf.actions.limit', { max: MAX_DOCUMENTOS })
      : turnos.length + omitidos.length === 0
        ? p.t('pdf.actions.none')
        : '';
  return { turnos, omitidos, mal };
}
