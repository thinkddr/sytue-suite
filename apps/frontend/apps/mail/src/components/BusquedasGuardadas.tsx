/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las búsquedas guardadas en el lateral, con el nombre que se les dé. Sin nombre, la fila
 * enseña lo que busca.
 */
import type { JSX } from 'preact';
import { useLayoutEffect, useState } from 'preact/hooks';
import {
  Button,
  Dropdown,
  FieldGroup,
  Icon,
  Input,
  MenuItem,
  Modal,
  SIDEBAR_ACTION_CLASS,
  SidebarItem,
  SidebarSection,
} from '@sytue/ui';
import type { T } from '../i18n/index.js';

export function BusquedasGuardadas({
  t,
  guardadas,
  nombres,
  activa,
  onBuscar,
  onNombrar,
  onQuitar,
}: {
  t: T;
  guardadas: readonly string[];
  nombres: Readonly<Record<string, string>>;
  /** La consulta que se está viendo, si es una de estas. */
  activa: string | null;
  onBuscar: (consulta: string) => void;
  /** Vacío vuelve a enseñar la consulta. */
  onNombrar: (consulta: string, nombre: string) => void;
  onQuitar: (consulta: string) => void;
}): JSX.Element | null {
  const [renombrando, setRenombrando] = useState<string | null>(null);
  if (guardadas.length === 0) return null;
  return (
    <>
      <SidebarSection title={t('list.savedSearches')}>
        {guardadas.map((q) => {
          const nombre = nombres[q] ?? q;
          const opciones = t('savedSearch.actions', { name: nombre });
          return (
            <SidebarItem
              key={q}
              label={nombre}
              active={activa === q}
              icon={<Icon name="search" size={18} />}
              onClick={() => onBuscar(q)}
              action={
                <Dropdown
                  label={opciones}
                  align="end"
                  trigger={(p) => (
                    <button
                      type="button"
                      {...p}
                      data-mantiene-nav
                      class={SIDEBAR_ACTION_CLASS}
                      aria-label={opciones}
                      title={opciones}
                    >
                      <Icon name="ellipsis" size={14} />
                    </button>
                  )}
                >
                  {(cerrar) => (
                    <>
                      <MenuItem
                        icon={<Icon name="pen" size={16} />}
                        onClick={() => {
                          cerrar();
                          setRenombrando(q);
                        }}
                      >
                        {t('savedSearch.rename')}
                      </MenuItem>
                      <MenuItem
                        icon={<Icon name="trash" size={16} />}
                        onClick={() => {
                          cerrar();
                          onQuitar(q);
                        }}
                      >
                        {t('list.removeSearch', { query: nombre })}
                      </MenuItem>
                    </>
                  )}
                </Dropdown>
              }
            />
          );
        })}
      </SidebarSection>
      <NombreDeBusqueda
        t={t}
        consulta={renombrando}
        nombre={renombrando === null ? '' : (nombres[renombrando] ?? '')}
        onGuardar={(nombre) => {
          if (renombrando !== null) onNombrar(renombrando, nombre);
          setRenombrando(null);
        }}
        onClose={() => setRenombrando(null)}
      />
    </>
  );
}

function NombreDeBusqueda({
  t,
  consulta,
  nombre,
  onGuardar,
  onClose,
}: {
  t: T;
  /** null, cerrado. */
  consulta: string | null;
  nombre: string;
  onGuardar: (nombre: string) => void;
  onClose: () => void;
}): JSX.Element {
  const [valor, setValor] = useState(nombre);
  useLayoutEffect(() => {
    if (consulta !== null) setValor(nombre);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- solo al abrirlo
  }, [consulta]);
  return (
    <Modal
      open={consulta !== null}
      onClose={onClose}
      title={t('savedSearch.rename')}
      size="sm"
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button type="submit" form="nombre-de-busqueda" variant="primary">
            {t('common.save')}
          </Button>
        </>
      }
    >
      <form
        id="nombre-de-busqueda"
        onSubmit={(e: Event) => {
          e.preventDefault();
          onGuardar(valor.trim());
        }}
      >
        <FieldGroup label={t('common.name')} htmlFor="nombre-de-busqueda-campo">
          <Input
            id="nombre-de-busqueda-campo"
            type="text"
            autocomplete="off"
            maxLength={60}
            value={valor}
            placeholder={consulta ?? ''}
            onInput={(e) => setValor(e.currentTarget.value)}
          />
        </FieldGroup>
      </form>
    </Modal>
  );
}
