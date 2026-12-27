/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los destinos con nombre del documento, bajo el índice: ir a uno, ponerlo en lo que se ve,
 * cambiarle el nombre y quitarlo. Fyne: `destinos.go`.
 */
import { Button, EmptyState, useConfirm, usePrompt } from '@sytue/ui';
import { documentLocale } from '@sytue/i18n';
import { useCallback, useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import type { DestinoConNombre, SitioDeDestino } from './api';
import { CAMPO, Etiquetado } from './camposDeDialogo';
import { SE_ENSENAN, destinosEnOrden, detalleDeDestino, type OrdenDeDestinos } from './destinos';
import { useFuentePdf } from './fuente';
import { FilaConMenu, ListaPlegada, useListaPlegada } from './ListaPlegada';
import type { Aplicar } from './Paneles';

/** Con menos caben de un vistazo. */
const MUCHOS = 12;

export function DestinosConNombre({
  t,
  path,
  clave,
  documento,
  total,
  paginaActual,
  sitio,
  onIrA,
  onAplicar,
  trabajando,
}: {
  t: DocsT;
  path: string;
  clave: string;
  /** Al cambiar, la lista se vuelve a leer. */
  documento: unknown;
  total: number;
  paginaActual: number;
  /** El que se está viendo. */
  sitio: () => SitioDeDestino;
  onIrA: (n: number, callado?: boolean, altura?: number) => void;
  onAplicar: Aplicar;
  trabajando: boolean;
}) {
  const fuente = useFuentePdf(path);
  const { preguntar, dialogo } = usePrompt();
  const { confirmar, dialogo: dialogoQuitar } = useConfirm();
  const [busca, setBusca] = useState('');
  const [orden, setOrden] = useState<OrdenDeDestinos>('nombre');
  const leer = useCallback(() => fuente.destinos(clave || undefined), [fuente, clave]);
  const { leido, enfocar, aplicar, seccion } = useListaPlegada(leer, documento);

  const cambiar = (
    datos: { id?: string; nombre?: string; sitio?: SitioDeDestino; quitar?: true },
    lugar = 0,
  ) =>
    aplicar(
      () => onAplicar({ op: 'cambiar-destino', datos }, t('pdf.saved.annotated')),
      datos.nombre,
      lugar,
    );
  const pedirNombre = async (de?: DestinoConNombre) =>
    (
      await preguntar({
        mensaje: t('pdf.dest.name'),
        valor: de?.nombre ?? '',
        validar: (n) =>
          leido?.destinos.some((d) => d.id !== de?.id && d.nombre === n)
            ? t('pdf.error.destName')
            : null,
      })
    )?.trim();
  const poner = async () => {
    const aqui = sitio();
    const nombre = await pedirNombre();
    if (nombre) await cambiar({ nombre, sitio: aqui });
  };
  // Antes de preguntar, el foco vuelve a su menú: es donde lo deja la pregunta al cancelarla.
  const renombrar = async (d: DestinoConNombre, lugar: number) => {
    enfocar(d.nombre, lugar);
    const nombre = await pedirNombre(d);
    if (nombre && nombre !== d.nombre) await cambiar({ id: d.id, nombre }, lugar);
  };
  const quitar = async (d: DestinoConNombre, lugar: number) => {
    enfocar(d.nombre, lugar);
    const lo = [d.enlaces ?? 0, d.marcadores ?? 0].map(String) as [string, string];
    if (d.enlaces || d.marcadores || d.apertura) {
      const usos = t('pdf.dest.used', { e: lo[0], m: lo[1] });
      const mensaje = [
        t('pdf.dest.confirm', { v: d.nombre }),
        `${usos}.`,
        ...(d.apertura ? [`${t('pdf.dest.opens')}.`] : []),
      ].join(' ');
      if (!(await confirmar({ mensaje, confirmLabel: t('pdf.dest.remove'), tone: 'danger' })))
        return;
    }
    await cambiar({ id: d.id, quitar: true }, lugar);
  };

  const todos = destinosEnOrden(leido?.destinos ?? [], busca, orden, documentLocale());
  const seVen = todos.slice(0, SE_ENSENAN);
  const faltan = todos.length > seVen.length || (leido?.total ?? 0) > (leido?.destinos.length ?? 0);
  return (
    <>
      <ListaPlegada
        t={t}
        titulo={t('pdf.dest.title')}
        total={total}
        ayuda={t('pdf.dest.help')}
        seccion={seccion}
      >
        {(leido?.destinos.length ?? 0) > 1 && (
          <div class="flex flex-wrap items-end gap-2">
            {leido!.destinos.length > MUCHOS && (
              <Etiquetado rotulo={t('pdf.dest.search')} class="min-w-28 flex-1">
                <input
                  type="search"
                  value={busca}
                  onInput={(e) => setBusca(e.currentTarget.value)}
                  class={CAMPO}
                />
              </Etiquetado>
            )}
            <Etiquetado rotulo={t('list.sort.label')} class="min-w-24 flex-1">
              <select
                value={orden}
                onChange={(e) => setOrden(e.currentTarget.value as OrdenDeDestinos)}
                class={CAMPO}
              >
                <option value="nombre">{t('common.name')}</option>
                <option value="pagina">{t('pdf.outline.pageLabel')}</option>
              </select>
            </Etiquetado>
          </div>
        )}
        <ul class="m-0 flex list-none flex-col gap-0.5 p-0">
          {seVen.map((d, i) => (
            <FilaConMenu
              key={d.id}
              nombre={d.nombre}
              pagina={d.pagina}
              detalle={detalleDeDestino(d, t)}
              onIr={() => onIrA(d.pagina + 1, false, d.altura)}
              opciones={t('pdf.dest.options', { v: d.nombre })}
              menu={[
                { rotulo: t('file.rename'), hacer: () => renombrar(d, i) },
                {
                  rotulo: t('pdf.dest.move'),
                  hacer: () => cambiar({ id: d.id, sitio: sitio() }, i),
                },
                { rotulo: t('pdf.dest.remove'), hacer: () => quitar(d, i) },
              ]}
              trabajando={trabajando}
            />
          ))}
        </ul>
        <div role="status" class="text-text-muted text-2xs empty:hidden">
          {busca.trim() !== '' && todos.length === 0 ? (
            <EmptyState compact headingLevel={4} title={t('pdf.dest.none')} />
          ) : (
            faltan &&
            t('pdf.dest.limit', { n: String(seVen.length), total: String(leido?.total ?? 0) })
          )}
        </div>
        <Button
          size="xs"
          variant="secondary"
          class="self-start aria-disabled:opacity-50"
          data-poner
          disabled={!leido}
          aria-disabled={trabajando || undefined}
          onClick={() => {
            if (!trabajando) void poner();
          }}
        >
          {t('pdf.dest.add', { n: String(paginaActual) })}
        </Button>
      </ListaPlegada>
      {dialogo}
      {dialogoQuitar}
    </>
  );
}
