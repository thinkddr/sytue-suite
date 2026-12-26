/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Recortar sin contar puntos: quitar lo blanco de alrededor, o dibujar en la hoja la zona
 * que se queda, y en qué páginas. Con las otras cajas de la página —las de la imprenta— se
 * anota la medida y no se esconde nada. Fyne: `recorteayudado.go`.
 */
import { FieldHint } from '@sytue/ui';
import { useState } from 'preact/hooks';
import type { DocsKey, DocsT } from '../i18n';
import { CAJAS_DE_PAGINA, type CajaDePagina, type Pagina } from './api';
import { CAMPO, CampoDePaginas, Etiquetado, usePaso } from './camposDeDialogo';
import type { Aplicar } from './Paneles';
import { paginasPedidas, partesDePaginas, TOPE_DE_PAGINAS, TOPE_SIN_MARGENES } from './visor';
import { RECORTE, useVista, type Recorte } from './vista';

const BOTON =
  'border-border text-text sytue-focus-ring rounded-control border px-3 py-1.5 text-xs disabled:opacity-40 pointer-coarse:min-h-[max(44px,2.75rem)]';

export const ROTULO_DE_CAJA: Record<CajaDePagina, DocsKey> = {
  recorte: 'pdf.crop.box.recorte',
  corte: 'pdf.crop.box.corte',
  sangrado: 'pdf.crop.box.sangrado',
  arte: 'pdf.crop.box.arte',
};

/** Lo que no son márgenes: lo hace el motor solo. */
const SIN_MARGENES = ['auto', 'quitar'];

export function RecorteAyudado({
  t,
  hojas,
  onAplicar,
  onCerrar,
  trabajando,
}: {
  t: DocsT;
  hojas: readonly Pagina[];
  onAplicar: Aplicar;
  onCerrar: () => void;
  trabajando: boolean;
}) {
  const vista = useVista();
  const paso = usePaso();
  const suyo = paso?.campos;
  const [propio, setPropio] = useState<Recorte>({
    ...RECORTE,
    ...suyo,
    ...(SIN_MARGENES.includes(suyo?.margenes ?? '') ? { margenes: RECORTE.margenes } : {}),
  });
  const [recorte, poner] =
    vista && !paso
      ? [vista.recorte, vista.ponerRecorte]
      : [propio, (algo: Partial<Recorte>) => setPropio((antes) => ({ ...antes, ...algo }))];
  const { margenes, caja, paginas } = recorte;
  // En una acción no se sabe de qué documentos serán.
  const total = paso ? TOPE_DE_PAGINAS : hojas.length;
  const cuantas = paginasPedidas(paginas, total, hojas)?.length ?? 0;
  const todasLasSuyas = paso !== null && partesDePaginas(paginas)[0].trim() === '';
  const demasiadas = !todasLasSuyas && cuantas > TOPE_SIN_MARGENES;
  const hayQueQuitar =
    paso !== null || hojas.some((h) => h.cajas?.[(caja || 'recorte') as CajaDePagina]);
  const recortar = (como: string) =>
    void onAplicar(
      {
        op: 'recortar',
        campos: {
          margenes: como,
          ...(caja ? { caja } : {}),
          ...(paginas.trim() ? { paginas: paginas.trim() } : {}),
        },
        sufijo: t('pdf.suffix.cropped'),
      },
      '',
    );
  return (
    <>
      <Etiquetado rotulo={t('pdf.crop.box')}>
        <select
          value={caja}
          onChange={(e) => poner({ caja: e.currentTarget.value })}
          aria-describedby="pdf-recorte-caja"
          class={CAMPO}
        >
          {CAJAS_DE_PAGINA.map((x) => (
            <option key={x} value={x === 'recorte' ? '' : x}>
              {t(ROTULO_DE_CAJA[x])}
            </option>
          ))}
        </select>
      </Etiquetado>
      <label class="text-text-muted flex flex-col gap-1 text-xs">
        {t('pdf.tools.crop.margins')}
        <input
          value={margenes}
          onInput={(e) => poner({ margenes: e.currentTarget.value })}
          placeholder={RECORTE.margenes}
          class={CAMPO}
        />
        <span class="text-text-subtle text-2xs">{t('pdf.tools.crop.help')}</span>
      </label>
      <CampoDePaginas
        t={t}
        total={total}
        hojas={hojas}
        valor={paginas}
        onValor={(v) => poner({ paginas: v })}
      />
      {demasiadas && (
        <FieldHint tone="warning" id="pdf-recorte-tope">
          {t('pdf.crop.auto.limit', { max: TOPE_SIN_MARGENES })}
        </FieldHint>
      )}
      <div class="flex flex-wrap gap-2">
        <button
          type="button"
          disabled={trabajando || cuantas === 0}
          onClick={() => recortar(margenes)}
          class={BOTON}
        >
          {t('pdf.tools.crop.run')}
        </button>
        <button
          type="button"
          disabled={trabajando || cuantas === 0 || demasiadas}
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
        <button
          type="button"
          disabled={trabajando || cuantas === 0 || !hayQueQuitar}
          onClick={() => recortar('quitar')}
          class={BOTON}
        >
          {t('pdf.fields.reset')}
        </button>
      </div>
      <p id="pdf-recorte-caja" class="text-text-subtle text-2xs">
        {t(caja ? 'pdf.crop.box.help' : 'pdf.crop.notRedact')}
      </p>
    </>
  );
}
