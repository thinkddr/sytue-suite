/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Repetir en otras páginas»: el mismo campo en el mismo sitio de más páginas. Lo que se
 * escriba en uno se ve en todos. Fyne: `duplicarcampos.go`.
 */
import { useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import type { CampoDuplicado } from './campos';
import { CampoDePaginas, DialogoDePaginas, useAplicarYCerrar } from './camposDeDialogo';
import type { Aplicar } from './Paneles';
import { paginasEscritas } from './visor';

export function RepetirCampos(p: {
  t: DocsT;
  campos: readonly CampoDuplicado[];
  total: number;
  onAplicar: Aplicar;
  onCerrar: () => void;
  trabajando: boolean;
}) {
  const { t, total } = p;
  const [escritas, setEscritas] = useState('');
  const { fallo, aplicar } = useAplicarYCerrar(t, p.onAplicar, p.onCerrar);
  const elegidas =
    escritas.trim() === ''
      ? Array.from({ length: total }, (_, i) => i + 1)
      : (paginasEscritas(escritas, total) ?? []);
  const datos = p.campos.map((c) => ({ ...c, paginas: elegidas.map((n) => n - 1) }));
  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.field.repeat')}
      size="sm"
      apagado={p.trabajando || elegidas.length === 0}
      fallo={fallo}
      onEnviar={() => void aplicar({ op: 'duplicar-campos', datos }, t('pdf.saved.fieldsCreated'))}
      onCerrar={p.onCerrar}
    >
      <CampoDePaginas t={t} total={total} valor={escritas} onValor={setEscritas} />
    </DialogoDePaginas>
  );
}
