/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Orden de tabulación»: los campos de una página en el orden en que se recorren, para
 * cambiarlo a mano, o el de varias por filas o por columnas. Fyne: `ordendecampos.go`.
 */
import { useState } from 'preact/hooks';
import { Icon, IconButton } from '@sytue/ui';
import type { DocsT } from '../i18n';
import {
  CAMPO,
  CampoDePaginas,
  DialogoDePaginas,
  Etiquetado,
  useAplicarYCerrar,
  useFocoConLaFila,
} from './camposDeDialogo';
import type { CampoEnSitio } from './CamposEnPagina';
import type { Aplicar } from './Paneles';
import { paginasEscritas } from './visor';

export function OrdenDeCampos({
  t,
  enPaginas,
  total,
  paginaActual,
  onAplicar,
  onCerrar,
  trabajando,
}: {
  t: DocsT;
  /** Los de cada página, desde 0 (`camposPorPagina`). */
  enPaginas: ReadonlyMap<number, readonly CampoEnSitio[]>;
  total: number;
  paginaActual: number;
  onAplicar: Aplicar;
  onCerrar: () => void;
  trabajando: boolean;
}) {
  const conCampos = [...enPaginas.keys()].sort((a, b) => a - b);
  const [modo, setModo] = useState('mano');
  const [paginas, setPaginas] = useState('');
  const [pagina, setPagina] = useState(
    enPaginas.has(paginaActual - 1) ? paginaActual - 1 : (conCampos[0] ?? 0),
  );
  const suyos = enPaginas.get(pagina) ?? [];
  const [lista, setLista] = useState(suyos);
  const { fallo, aplicar } = useAplicarYCerrar(t, onAplicar, onCerrar);

  const seMueve = useFocoConLaFila(lista);
  const mover = (i: number, a: number, b: HTMLButtonElement) => {
    seMueve(b);
    const nueva = [...lista];
    nueva.splice(a, 0, ...nueva.splice(i, 1));
    setLista(nueva);
  };

  const elegidas =
    paginas.trim() === ''
      ? conCampos
      : (paginasEscritas(paginas, total) ?? []).map((n) => n - 1).filter((n) => enPaginas.has(n));
  const datos =
    modo === 'mano'
      ? [{ pagina, modo, orden: lista.map((c) => c.sitio.orden) }]
      : elegidas.map((n) => ({ pagina: n, modo }));
  const igual = modo === 'mano' && lista.every((c, i) => c === suyos[i]);

  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.field.order')}
      apagado={trabajando || igual || datos.length === 0}
      fallo={fallo}
      onEnviar={() => void aplicar({ op: 'ordenar-campos', datos }, t('pdf.saved.fieldsOrdered'))}
      onCerrar={onCerrar}
    >
      <div class="grid grid-cols-2 gap-3">
        <Etiquetado rotulo={t('slides.arrange.order')}>
          <select value={modo} onChange={(e) => setModo(e.currentTarget.value)} class={CAMPO}>
            <option value="mano">{t('pdf.field.order.hand')}</option>
            <option value="filas">{t('pdf.field.order.rows')}</option>
            <option value="columnas">{t('pdf.field.order.columns')}</option>
          </select>
        </Etiquetado>
        {modo === 'mano' ? (
          <Etiquetado rotulo={t('pdf.outline.pageLabel')}>
            <select
              value={pagina}
              onChange={(e) => {
                const n = Number(e.currentTarget.value);
                setPagina(n);
                setLista(enPaginas.get(n) ?? []);
              }}
              class={CAMPO}
            >
              {conCampos.map((n) => (
                <option key={n} value={n}>
                  {n + 1}
                </option>
              ))}
            </select>
          </Etiquetado>
        ) : (
          <CampoDePaginas t={t} total={total} valor={paginas} onValor={setPaginas} />
        )}
      </div>
      {modo === 'mano' && (
        <ol class="border-border m-0 list-none divide-y rounded-md border p-0">
          {lista.map((c, i) => {
            const nombre = [c.campo.nombre || c.campo.etiqueta, c.sitio.opcion ?? c.sitio.valor]
              .filter(Boolean)
              .join(' · ');
            return (
              <li key={c.sitio.orden} class="border-border flex items-center gap-2 px-2 py-0.5">
                <span class="text-text-muted w-6 shrink-0 text-end text-xs tabular-nums">
                  {i + 1}
                </span>
                <span class="min-w-0 flex-1 [overflow-wrap:anywhere]">{nombre}</span>
                <IconButton
                  type="button"
                  size="sm"
                  label={`${t('common.moveUp')}: ${nombre}`}
                  disabled={i === 0}
                  onClick={(e) => mover(i, i - 1, e.currentTarget)}
                >
                  <Icon name="chevronUp" size={14} />
                </IconButton>
                <IconButton
                  type="button"
                  size="sm"
                  label={`${t('common.moveDown')}: ${nombre}`}
                  disabled={i === lista.length - 1}
                  onClick={(e) => mover(i, i + 1, e.currentTarget)}
                >
                  <Icon name="chevronDown" size={14} />
                </IconButton>
              </li>
            );
          })}
        </ol>
      )}
    </DialogoDePaginas>
  );
}
