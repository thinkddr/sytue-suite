/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las capas de un PDF en el panel «Editar»: cuáles se ven, su nombre y su sitio en la lista, y
 * qué se hace con lo que llevan —borrarlo, pasarlo a otra o dejarlo puesto sin capas—. La lista
 * viene ordenada del motor, con lo que cuelga de cada una.
 */
import {
  Button,
  Checkbox,
  cx,
  Dropdown,
  Icon,
  IconButton,
  MenuItem,
  MenuSeparator,
  usePrompt,
} from '@sytue/ui';
import { useLayoutEffect, useRef } from 'preact/hooks';
import type { docsT } from '../i18n';
import type { CapaDocumento } from './api';
import type { Aplicar } from './Paneles';

/** De cuántas en cuántas se hunde la lista; más hondo no cabe en el panel. */
const NIVELES = ['', 'ps-4', 'ps-8', 'ps-12'] as const;

export function CapasDelDocumento({
  t,
  capas,
  onAplicar,
  trabajando,
}: {
  t: ReturnType<typeof docsT>;
  capas: CapaDocumento[];
  onAplicar: Aplicar;
  trabajando: boolean;
}) {
  const { preguntar, dialogo } = usePrompt();
  const lista = useRef<HTMLFieldSetElement>(null);
  // Tras un cambio la lista es otra: el foco vuelve a la misma capa o, si ya no está, a la que
  // queda en su sitio.
  const tras = useRef<{ que: 'ver' | 'menu'; id: number; lugar: number } | null>(null);
  const enfocar = () => {
    if (!tras.current) return;
    const { que, id, lugar } = tras.current;
    const suyos = [...(lista.current?.querySelectorAll<HTMLElement>(`[data-${que}]`) ?? [])];
    const suyo = suyos.find((x) => x.dataset[que] === String(id));
    (suyo ?? suyos[Math.min(lugar, suyos.length - 1)])?.focus({ preventScroll: true });
  };
  useLayoutEffect(() => {
    const f = document.activeElement;
    if (f === document.body || (tras.current?.id === 0 && lista.current?.contains(f))) enfocar();
    tras.current = null;
  }, [capas]);

  const deNombre = (c: CapaDocumento) => c.nombre || t('pdf.edit.layerUnnamed');
  const aplicar = async (
    c: CapaDocumento,
    que: 'ver' | 'menu',
    campos: Record<string, string>,
    seVa = false,
  ) => {
    tras.current = { que, id: seVa ? 0 : c.id, lugar: capas.indexOf(c) };
    enfocar();
    if (!(await onAplicar({ op: 'capas', campos }, t('pdf.saved.annotated')))) tras.current = null;
  };
  const cambiar = (c: CapaDocumento, cambio: { hacer: string } & Record<string, unknown>) => {
    // Al borrarla o juntarla se reescribe el documento, y otra puede llevar su número.
    const seVa = cambio.hacer === 'borrar' || cambio.hacer === 'juntar';
    void aplicar(c, 'menu', { cambio: JSON.stringify({ capas: [c.id], ...cambio }) }, seVa);
  };
  const renombrar = async (c: CapaDocumento) => {
    const nombre = (await preguntar({ mensaje: t('pdf.layer.name'), valor: c.nombre }))?.trim();
    if (nombre && nombre !== c.nombre) cambiar(c, { hacer: 'renombrar', nombre });
  };

  return (
    <fieldset ref={lista} class="border-border min-w-0 rounded-md border p-2">
      <legend class="text-text-muted text-2xs px-1">{t('pdf.edit.layers')}</legend>
      {capas.map((c, i) => {
        // Las de un grupo con título, un paso más adentro que él.
        const nivel = c.nivel ?? 0;
        const sangria = NIVELES[Math.min(nivel + (c.grupo ? 1 : 0), NIVELES.length - 1)];
        const nombre = deNombre(c);
        return (
          <div key={c.id}>
            {c.grupo && c.grupo !== capas[i - 1]?.grupo && (
              <p class={cx('text-text-muted text-2xs truncate pt-1', NIVELES[Math.min(nivel, 2)])}>
                {c.grupo}
              </p>
            )}
            <div class={cx('flex items-center gap-1', sangria)}>
              <label class="text-text flex min-w-0 flex-1 items-center gap-2 py-0.5 text-xs">
                <Checkbox
                  data-ver={c.id}
                  checked={c.visible}
                  disabled={trabajando || !!c.bloqueada}
                  onChange={(e) => {
                    const marcado = (e.target as HTMLInputElement).checked;
                    const visibles = capas
                      .filter((x) => (x.id === c.id ? marcado : x.visible))
                      .map((x) => x.id);
                    void aplicar(c, 'ver', { visibles: visibles.join(',') });
                  }}
                />
                <span class="truncate" title={nombre}>
                  {nombre}
                </span>
              </label>
              <Dropdown
                label={t('pdf.layer.options', { v: nombre })}
                panelClass="max-h-80"
                trigger={(tp) => (
                  <IconButton
                    {...tp}
                    size="sm"
                    data-menu={c.id}
                    label={t('pdf.layer.options', { v: nombre })}
                  >
                    <Icon name="ellipsis" size={14} />
                  </IconButton>
                )}
              >
                {(cerrar) => {
                  const accion = (cambio: Parameters<typeof cambiar>[1]) => () => {
                    cerrar();
                    cambiar(c, cambio);
                  };
                  return (
                    <>
                      <MenuItem
                        size="sm"
                        disabled={trabajando}
                        onClick={() => {
                          cerrar();
                          void renombrar(c);
                        }}
                      >
                        {t('file.rename')}
                      </MenuItem>
                      <MenuItem
                        size="sm"
                        disabled={trabajando || !c.sube}
                        onClick={accion({ hacer: 'mover', pasos: -1 })}
                      >
                        {t('common.moveUp')}
                      </MenuItem>
                      <MenuItem
                        size="sm"
                        disabled={trabajando || !c.baja}
                        onClick={accion({ hacer: 'mover', pasos: 1 })}
                      >
                        {t('common.moveDown')}
                      </MenuItem>
                      <MenuItem
                        size="sm"
                        danger
                        disabled={trabajando}
                        onClick={accion({ hacer: 'borrar' })}
                      >
                        {t('pdf.layer.deleteAll')}
                      </MenuItem>
                      {capas.length > 1 && <MenuSeparator />}
                      {capas
                        .filter((x) => x.id !== c.id)
                        .map((x) => (
                          <MenuItem
                            key={x.id}
                            size="sm"
                            disabled={trabajando}
                            onClick={accion({ hacer: 'juntar', con: x.id })}
                          >
                            {t('pdf.layer.mergeWith', { v: deNombre(x) })}
                          </MenuItem>
                        ))}
                    </>
                  );
                }}
              </Dropdown>
            </div>
          </div>
        );
      })}
      <p class="text-text-muted text-2xs mt-2">{t('pdf.layer.flattenHint')}</p>
      <Button
        size="xs"
        variant="secondary"
        class="mt-1"
        disabled={trabajando}
        onClick={() =>
          void onAplicar(
            { op: 'capas', campos: { cambio: JSON.stringify({ hacer: 'aplanar' }) } },
            t('pdf.saved.annotated'),
          )
        }
      >
        {t('pdf.layer.flatten')}
      </Button>
      {dialogo}
    </fieldset>
  );
}
