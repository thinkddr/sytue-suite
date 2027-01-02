/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Crear una vista guardada: rejilla o galería, tablero Kanban (por un campo de selección) o
 * formulario (con los campos que se piden). Menos el formulario, todas llevan los campos
 * que enseñan y en qué orden, hasta 10 condiciones que se cumplen a la vez, hasta 3
 * criterios de orden y, la rejilla, por qué campo se agrupan sus filas. Todo eso va en la
 * vista: lo ve igual quien la abra.
 * Con `vista`, el mismo diálogo la edita: sale relleno con lo guardado y el tipo queda
 * fijo (el servicio no lo cambia: de él cuelgan enlaces de formulario y conexiones).
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Button, Checkbox, FieldGroup, Icon, IconButton, Input, Modal, Select } from '@sytue/ui';
import type {
  BasesField,
  BasesView,
  BasesViewConfig,
  BasesViewKind,
} from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import {
  MAX_FILTROS,
  MAX_ORDEN,
  alternarVisible,
  operadoresDe,
  borradorDeVista,
  camposDeFormulario,
  camposVisibles,
  configDeBorrador,
  filtroDe,
  moverVisible,
  type BorradorVista,
  type FiltroBorrador,
  type OrdenBorrador,
} from '../lib/vistas.js';
import { efectivo } from '../lib/formulas.js';
import { BotonAnadir, FilaDeFiltro, conNumero } from './FilaDeFiltro.js';

const TIPOS: BasesViewKind[] = ['grid', 'kanban', 'gallery', 'form'];

export function DialogoVista(p: {
  t: T;
  campos: BasesField[];
  error: string;
  /** La vista que se edita; sin ella, el diálogo crea una nueva. */
  vista?: BasesView;
  onCrear: (nombre: string, tipo: BasesViewKind, cfg: BasesViewConfig) => void;
  onCerrar: () => void;
}): JSX.Element {
  // Una fórmula se filtra y se ordena como el tipo de su resultado.
  const campos = p.campos.map(efectivo);
  const selecciones = campos.filter((c) => c.kind === 'select');
  const editando = p.vista !== undefined;
  const [b, setB] = useState<BorradorVista>(() =>
    p.vista ? borradorDeVista(p.vista, p.campos) : NUEVO,
  );
  const set = (parcial: Partial<BorradorVista>): void => setB((x) => ({ ...x, ...parcial }));
  const cfg = configDeBorrador(b, p.campos);
  const valido = b.nombre.trim() !== '' && cfg !== null;
  const ordenables = campos.filter(
    (c) => c.kind !== 'link' && c.kind !== 'multiselect' && c.kind !== 'attachment',
  );
  const filtrables = campos.filter((c) => operadoresDe(c).length > 0);

  /** Lo que se elige con un tipo (los campos, la agrupación) no vale tal cual en otro. */
  const cambiarTipo = (tipo: BasesViewKind): void =>
    set({ tipo, campos: [], agrupar: tipo === 'kanban' ? (selecciones[0]?.id ?? '') : '' });
  const ponerFiltro = (i: number, f: FiltroBorrador): void =>
    set({ filtros: b.filtros.map((x, j) => (j === i ? f : x)) });
  const ponerOrden = (i: number, o: OrdenBorrador): void =>
    set({ orden: b.orden.map((x, j) => (j === i ? o : x)) });

  function enviar(e: Event): void {
    e.preventDefault();
    if (valido && cfg) p.onCrear(b.nombre.trim(), b.tipo, cfg);
  }

  return (
    <Modal
      open
      onClose={p.onCerrar}
      title={editando ? p.t('view.edit') : p.t('view.add')}
      footer={
        <>
          <Button variant="ghost" onClick={p.onCerrar}>
            {p.t('common.cancel')}
          </Button>
          <Button type="submit" form="form-vista" disabled={!valido}>
            {editando ? p.t('view.save') : p.t('view.create')}
          </Button>
        </>
      }
    >
      <form id="form-vista" class="flex flex-col gap-4" onSubmit={enviar}>
        <FieldGroup label={p.t('view.name')} htmlFor="vista-nombre" required>
          <Input
            id="vista-nombre"
            value={b.nombre}
            maxLength={120}
            onInput={(e) => set({ nombre: e.currentTarget.value })}
          />
        </FieldGroup>
        <FieldGroup
          label={p.t('view.kind')}
          htmlFor="vista-tipo"
          {...(editando
            ? { help: p.t('view.kindFixed') }
            : b.tipo === 'gallery'
              ? { help: p.t('view.galleryHelp') }
              : {})}
        >
          <Select
            id="vista-tipo"
            value={b.tipo}
            disabled={editando}
            onChange={(e) => cambiarTipo(e.currentTarget.value as BasesViewKind)}
          >
            {TIPOS.map((k) => (
              <option key={k} value={k} disabled={k === 'kanban' && selecciones.length === 0}>
                {p.t(`view.kind.${k}`)}
              </option>
            ))}
          </Select>
        </FieldGroup>

        {b.tipo === 'kanban' || (b.tipo === 'grid' && selecciones.length > 0) ? (
          <FieldGroup
            label={p.t('view.groupBy')}
            htmlFor="vista-agrupar"
            help={p.t(b.tipo === 'kanban' ? 'view.groupByHelp' : 'view.groupRowsHelp')}
          >
            <Select
              id="vista-agrupar"
              value={b.agrupar}
              onChange={(e) => set({ agrupar: e.currentTarget.value })}
            >
              {b.tipo === 'grid' ? <option value="">{p.t('view.none')}</option> : null}
              {selecciones.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </Select>
          </FieldGroup>
        ) : null}

        {b.tipo === 'form' ? (
          <fieldset class="flex flex-col gap-2">
            <legend class="text-text mb-1 text-sm font-semibold">{p.t('view.formFields')}</legend>
            <p class="text-text-muted text-xs">{p.t('view.formFieldsHelp')}</p>
            {camposDeFormulario(p.campos).map((c) => (
              // Cada campo, y a su lado si es obligatorio: solo se puede pedir lo que el
              // formulario enseña, así que la segunda casilla se apaga sin la primera.
              <div key={c.id} class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
                <Checkbox
                  label={c.name}
                  checked={b.campos.includes(c.id)}
                  onChange={(e) => {
                    const marcado = e.currentTarget.checked;
                    set({
                      campos: marcado ? [...b.campos, c.id] : b.campos.filter((x) => x !== c.id),
                    });
                  }}
                />
                <Checkbox
                  label={p.t('view.required')}
                  aria-label={`${p.t('view.required')} · ${c.name}`}
                  disabled={!b.campos.includes(c.id)}
                  checked={b.campos.includes(c.id) && (b.obligatorios ?? []).includes(c.id)}
                  onChange={(e) => {
                    const marcado = e.currentTarget.checked;
                    const antes = (b.obligatorios ?? []).filter((x) => x !== c.id);
                    set({ obligatorios: marcado ? [...antes, c.id] : antes });
                  }}
                />
              </div>
            ))}
          </fieldset>
        ) : (
          <>
            <CamposDeVista
              t={p.t}
              campos={p.campos}
              ids={b.campos}
              ayuda={p.t(b.tipo === 'grid' ? 'view.columnsHelp' : 'view.cardFieldsHelp')}
              onCambiar={(ids) => set({ campos: ids })}
            />
            <fieldset class="flex flex-col gap-2">
              <legend class="text-text mb-1 text-sm font-semibold">{p.t('view.filter')}</legend>
              {b.filtros.length > 1 ? (
                <p class="text-text-muted text-xs">{p.t('view.filterAll')}</p>
              ) : null}
              {b.filtros.map((f, i) => (
                // La clave es la posición: dos condiciones pueden ser iguales.
                <FilaDeFiltro
                  key={i}
                  t={p.t}
                  n={i + 1}
                  campos={filtrables}
                  filtro={f}
                  onCambiar={(x) => ponerFiltro(i, x)}
                  onQuitar={() => set({ filtros: b.filtros.filter((_, j) => j !== i) })}
                />
              ))}
              {b.filtros.length < MAX_FILTROS && filtrables.length > 0 ? (
                <BotonAnadir
                  texto={p.t('view.addFilter')}
                  onClick={() => set({ filtros: [...b.filtros, filtroDe(filtrables[0]!)] })}
                />
              ) : null}
            </fieldset>
            <fieldset class="flex flex-col gap-2">
              <legend class="text-text mb-1 text-sm font-semibold">{p.t('view.sort')}</legend>
              {b.orden.map((o, i) => (
                <div key={i} class="flex items-center gap-2">
                  <div class="grid min-w-0 flex-1 gap-2 sm:grid-cols-2">
                    <Select
                      aria-label={conNumero(p.t('view.sortField'), i)}
                      value={o.campo}
                      onChange={(e) => ponerOrden(i, { ...o, campo: e.currentTarget.value })}
                    >
                      {ordenables.map((c) => (
                        <option
                          key={c.id}
                          value={c.id}
                          disabled={b.orden.some((x, j) => j !== i && x.campo === c.id)}
                        >
                          {c.name}
                        </option>
                      ))}
                    </Select>
                    <Select
                      aria-label={conNumero(p.t('view.sortDir'), i)}
                      value={o.dir}
                      onChange={(e) =>
                        ponerOrden(i, { ...o, dir: e.currentTarget.value as 'asc' | 'desc' })
                      }
                    >
                      <option value="asc">{p.t('view.asc')}</option>
                      <option value="desc">{p.t('view.desc')}</option>
                    </Select>
                  </div>
                  <IconButton
                    size="sm"
                    label={conNumero(p.t('view.removeSort'), i)}
                    onClick={() => set({ orden: b.orden.filter((_, j) => j !== i) })}
                  >
                    <Icon name="close" size={14} />
                  </IconButton>
                </div>
              ))}
              {b.orden.length < Math.min(MAX_ORDEN, ordenables.length) ? (
                <BotonAnadir
                  texto={p.t('view.addSort')}
                  onClick={() => {
                    const libre = ordenables.find((c) => !b.orden.some((o) => o.campo === c.id));
                    if (libre) set({ orden: [...b.orden, { campo: libre.id, dir: 'asc' }] });
                  }}
                />
              ) : null}
            </fieldset>
          </>
        )}
        {p.error ? (
          <p role="alert" class="text-danger-text text-sm">
            {p.error}
          </p>
        ) : null}
      </form>
    </Modal>
  );
}

const NUEVO: BorradorVista = {
  nombre: '',
  tipo: 'grid',
  agrupar: '',
  campos: [],
  filtros: [],
  orden: [],
};

/**
 * Los campos que enseña la vista y en qué orden: los visibles primero, con sus flechas, y
 * detrás los ocultos. Ocultar no protege nada (la API devuelve el registro entero): es
 * para mirar lo que toca.
 */
function CamposDeVista(p: {
  t: T;
  campos: BasesField[];
  ids: string[];
  ayuda: string;
  onCambiar: (ids: string[]) => void;
}): JSX.Element {
  const { t, campos, ids } = p;
  const visibles = camposVisibles(campos, ids);
  const ocultos = campos.filter((c) => !visibles.includes(c));
  return (
    <fieldset class="flex flex-col gap-1">
      <legend class="text-text mb-1 text-sm font-semibold">{t('view.columns')}</legend>
      <p class="text-text-muted text-xs">{p.ayuda}</p>
      <ul class="flex max-h-56 flex-col overflow-y-auto">
        {[...visibles, ...ocultos].map((c, i) => {
          const visible = i < visibles.length;
          return (
            <li key={c.id} class="flex min-h-9 items-center justify-between gap-2">
              <Checkbox
                label={c.name}
                checked={visible}
                disabled={visible && visibles.length === 1}
                onChange={() => p.onCambiar(alternarVisible(campos, ids, c.id))}
              />
              {visible ? (
                <span class="flex shrink-0">
                  <IconButton
                    size="sm"
                    label={t('view.moveUp', { name: c.name })}
                    disabled={i === 0}
                    onClick={() => p.onCambiar(moverVisible(campos, ids, c.id, -1))}
                  >
                    <Icon name="chevronUp" size={14} />
                  </IconButton>
                  <IconButton
                    size="sm"
                    label={t('view.moveDown', { name: c.name })}
                    disabled={i === visibles.length - 1}
                    onClick={() => p.onCambiar(moverVisible(campos, ids, c.id, 1))}
                  >
                    <Icon name="chevronDown" size={14} />
                  </IconButton>
                </span>
              ) : null}
            </li>
          );
        })}
      </ul>
    </fieldset>
  );
}
