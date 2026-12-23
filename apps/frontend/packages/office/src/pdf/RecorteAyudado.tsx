/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Recortar sin contar puntos: quitar lo blanco de alrededor, o dibujar en la hoja la zona
 * que se queda, y en qué páginas. Fyne: `recorteayudado.go`.
 */
import { FieldHint } from '@sytue/ui';
import { useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { CampoDePaginas, usePaso } from './camposDeDialogo';
import type { Aplicar } from './Paneles';
import { paginasEscritas, TOPE_DE_PAGINAS, TOPE_SIN_MARGENES } from './visor';
import { useVista } from './vista';

const BOTON =
  'border-border text-text sytue-focus-ring rounded-control border px-3 py-1.5 text-xs disabled:opacity-40 pointer-coarse:min-h-[max(44px,2.75rem)]';

export function RecorteAyudado({
  t,
  total,
  margenes,
  onAplicar,
  onCerrar,
  trabajando,
}: {
  t: DocsT;
  total: number;
  /** Los escritos: «izquierda,abajo,derecha,arriba». */
  margenes: string;
  onAplicar: Aplicar;
  onCerrar: () => void;
  trabajando: boolean;
}) {
  const vista = useVista();
  const paso = usePaso();
  if (paso) total = TOPE_DE_PAGINAS; // de qué documentos serán no se sabe
  const [paginas, setPaginas] = useState(paso?.campos.paginas ?? '');
  const todas = paginas.trim() === '';
  const cuantas = todas ? total : paginasEscritas(paginas, total)?.length;
  const demasiadas = !(paso && todas) && (cuantas ?? 0) > TOPE_SIN_MARGENES;
  const recortar = (como: string) =>
    void onAplicar(
      {
        op: 'recortar',
        campos: { margenes: como, ...(todas ? {} : { paginas }) },
        sufijo: t('pdf.suffix.cropped'),
      },
      '',
    );
  return (
    <>
      <CampoDePaginas t={t} total={total} valor={paginas} onValor={setPaginas} />
      {demasiadas && (
        <FieldHint tone="warning" id="pdf-recorte-tope">
          {t('pdf.crop.auto.limit', { max: TOPE_SIN_MARGENES })}
        </FieldHint>
      )}
      <div class="flex flex-wrap gap-2">
        <button
          type="button"
          disabled={trabajando || cuantas === undefined}
          onClick={() => recortar(margenes)}
          class={BOTON}
        >
          {t('pdf.tools.crop.run')}
        </button>
        <button
          type="button"
          disabled={trabajando || cuantas === undefined || demasiadas}
          aria-describedby={demasiadas ? 'pdf-recorte-tope' : undefined}
          onClick={() => recortar('auto')}
          class={BOTON}
        >
          {t('pdf.crop.auto')}
        </button>
        {vista && !paso && (
          <button
            type="button"
            disabled={trabajando}
            onClick={() => {
              onCerrar();
              vista.setCortando(true);
            }}
            class={BOTON}
          >
            {t('pdf.crop.draw')}
          </button>
        )}
      </div>
      <p class="text-text-subtle text-2xs">{t('pdf.crop.notRedact')}</p>
    </>
  );
}
