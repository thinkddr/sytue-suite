/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Imprimir páginas…»: cuáles, y si van con los comentarios. Fyne: `imprimirpaginas.go`.
 */
import { useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { CampoDePaginas, CampoDeQueSeImprime, DialogoDePaginas } from './camposDeDialogo';
import { paginasEscritas, type QueSeImprime } from './visor';

export function ImprimirPaginas({
  t,
  total,
  actual,
  onImprimir,
  onCerrar,
}: {
  t: DocsT;
  total: number;
  /** La que se mira, que es la que se propone. */
  actual: number;
  onImprimir: (paginas: number[] | undefined, ver: QueSeImprime) => void;
  onCerrar: () => void;
}) {
  const [paginas, setPaginas] = useState(String(actual));
  const [ver, setVer] = useState<QueSeImprime>('');
  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.print.some')}
      aplicar={t('pdf.menu.print')}
      apagado={false}
      onEnviar={() => {
        onCerrar();
        onImprimir(paginasEscritas(paginas, total) ?? undefined, ver);
      }}
      onCerrar={onCerrar}
    >
      <CampoDePaginas t={t} total={total} valor={paginas} onValor={setPaginas} />
      <CampoDeQueSeImprime t={t} valor={ver} onValor={setVer} />
    </DialogoDePaginas>
  );
}
