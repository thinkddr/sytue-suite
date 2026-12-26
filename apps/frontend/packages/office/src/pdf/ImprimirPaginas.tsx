/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Imprimir páginas…»: cuáles, si van con los comentarios y si van como imagen. Fyne: `imprimirpaginas.go`.
 */
import { useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { CampoDePaginas, CampoDeQueSeImprime, Casilla, DialogoDePaginas } from './camposDeDialogo';
import type { Pagina } from './api';
import { paginasPedidas, type QueSeImprime } from './visor';

export function ImprimirPaginas({
  t,
  hojas,
  actual,
  onImprimir,
  onCerrar,
}: {
  t: DocsT;
  hojas: readonly Pagina[];
  /** La que se mira, que es la que se propone. */
  actual: number;
  onImprimir: (paginas: number[] | undefined, ver: QueSeImprime, comoImagen: boolean) => void;
  onCerrar: () => void;
}) {
  const [paginas, setPaginas] = useState(String(actual));
  const [ver, setVer] = useState<QueSeImprime>('');
  const [comoImagen, setComoImagen] = useState(false);
  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.print.some')}
      aplicar={t('pdf.menu.print')}
      apagado={false}
      onEnviar={() => {
        onCerrar();
        onImprimir(
          paginas.trim() === ''
            ? undefined
            : (paginasPedidas(paginas, hojas.length, hojas) ?? undefined),
          ver,
          comoImagen,
        );
      }}
      onCerrar={onCerrar}
    >
      <CampoDePaginas
        t={t}
        total={hojas.length}
        hojas={hojas}
        valor={paginas}
        onValor={setPaginas}
      />
      <CampoDeQueSeImprime t={t} valor={ver} onValor={setVer} />
      <div>
        <Casilla valor={comoImagen} onValor={setComoImagen} rotulo={t('pdf.print.asImage')} />
        <p class="text-text-subtle text-2xs mt-1">{t('pdf.print.asImage.note')}</p>
      </div>
    </DialogoDePaginas>
  );
}
