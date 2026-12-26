/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El modo lectura: solo el documento, sin la cinta ni el panel, y al pie lo justo para leerlo:
 * pasar página, el zoom y salir. Lo demás del visor sigue igual, y Escape también sale. Fyne:
 * `modolectura.go`.
 */
import type { DocsT } from '../i18n';
import type { PropsDeCinta } from './Barra';
import { Mando } from './Presentacion';
import { PASO_DE_ZOOM } from './visor';

export function BarritaDeLectura({
  t,
  cinta: c,
  onSalir,
}: {
  t: DocsT;
  cinta: PropsDeCinta;
  onSalir: () => void;
}) {
  return (
    <div
      role="group"
      aria-label={t('pdf.view.read')}
      class="sytue-no-print absolute inset-x-0 bottom-[max(0.75rem,var(--sytue-safe-bottom,0px))] z-20 mx-auto flex w-fit max-w-full items-center rounded-lg bg-black/85 px-1 text-white"
    >
      <Mando
        rotulo={t('pdf.page.prev')}
        icono="chevronLeft"
        apagado={c.pagina <= 1}
        onClick={() => c.onIrA(c.pagina - 1)}
      />
      {/* Quien no ve la hoja ya la oye del propio visor, que anuncia por cuál va. */}
      <span aria-hidden="true" class="min-w-14 text-center text-sm whitespace-nowrap tabular-nums">
        {c.pagina} / {c.total}
      </span>
      <Mando
        rotulo={t('pdf.page.next')}
        icono="chevronRight"
        apagado={c.pagina >= c.total}
        onClick={() => c.onIrA(c.pagina + 1)}
      />
      <Mando rotulo={t('pdf.zoom.out')} icono="minus" onClick={() => c.onZoom(-PASO_DE_ZOOM)} />
      <Mando rotulo={t('pdf.zoom.in')} icono="plus" onClick={() => c.onZoom(PASO_DE_ZOOM)} />
      <Mando rotulo={t('pdf.view.read.leave')} icono="close" onClick={onSalir} />
    </div>
  );
}
