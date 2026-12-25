/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Mejorar escaneos»: enderezar las hojas torcidas, blanquear el papel y quitar las motas. Va a
 * una copia: el escaneo de antes es la prueba.
 */
import { Button } from '@sytue/ui';
import { useState } from 'preact/hooks';
import type { DocsKey, DocsT } from '../i18n';
import type { Pagina } from './api';
import { CAMPO, CampoDePaginas, Casilla, Etiquetado, usePaso } from './camposDeDialogo';
import type { Aplicar } from './Paneles';
import { TOPE_DE_PAGINAS } from './visor';

/** Las que mira el motor de una vez. */
const DE_UNA_VEZ = 300;

/** De 0 a 3, como los pide el motor. */
const CUANTO: readonly DocsKey[] = [
  'pdf.tools.scans.off',
  'pdf.tools.scans.light',
  'pdf.tools.scans.medium',
  'pdf.tools.scans.strong',
];

export function MejorarEscaneos({
  t,
  hojas,
  onAplicar,
  trabajando,
}: {
  t: DocsT;
  hojas: readonly Pagina[];
  onAplicar: Aplicar;
  trabajando: boolean;
}) {
  const suyos = usePaso()?.campos;
  const nuevo = suyos?.papel === undefined;
  const [enderezar, setEnderezar] = useState(nuevo || suyos.enderezar === '1');
  const [papel, setPapel] = useState(Number(suyos?.papel ?? 2));
  const [motas, setMotas] = useState(Number(suyos?.motas ?? 1));
  const [paginas, setPaginas] = useState(
    suyos ? (suyos.paginas ?? '') : hojas.length > DE_UNA_VEZ ? `1-${DE_UNA_VEZ}` : '',
  );
  const cuanto = (clave: DocsKey, valor: number, poner: (n: number) => void) => (
    <Etiquetado rotulo={t(clave)} class="min-w-32 flex-1">
      <select value={valor} onChange={(e) => poner(Number(e.currentTarget.value))} class={CAMPO}>
        {CUANTO.map((x, n) => (
          <option key={x} value={n}>
            {t(x)}
          </option>
        ))}
      </select>
    </Etiquetado>
  );
  return (
    <form
      class="border-border flex flex-col gap-2 border-t pt-4"
      onSubmit={(e) => {
        e.preventDefault();
        void onAplicar(
          {
            op: 'escaneos',
            campos: {
              ...(enderezar ? { enderezar: '1' } : {}),
              papel: String(papel),
              motas: String(motas),
              ...(paginas.trim() ? { paginas: paginas.trim() } : {}),
            },
            sufijo: t('pdf.suffix.scans'),
          },
          '',
        );
      }}
    >
      <h3 class="text-text text-sm font-medium">{t('pdf.tools.scans')}</h3>
      <p class="text-text-muted text-2xs">{t('pdf.tools.scans.help')}</p>
      <Casilla valor={enderezar} onValor={setEnderezar} rotulo={t('pdf.tools.scans.straighten')} />
      <div class="flex flex-wrap gap-3">
        {cuanto('pdf.tools.scans.paper', papel, setPapel)}
        {cuanto('pdf.tools.scans.specks', motas, setMotas)}
      </div>
      <CampoDePaginas
        t={t}
        total={suyos ? TOPE_DE_PAGINAS : hojas.length}
        hojas={hojas}
        valor={paginas}
        onValor={setPaginas}
      />
      <Button
        size="sm"
        type="submit"
        variant="secondary"
        class="self-start"
        disabled={trabajando || !(enderezar || papel > 0 || motas > 0)}
      >
        {t('pdf.tools.scans')}
      </Button>
    </form>
  );
}
