/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Conjuntos de calendarios: una selección con nombre en el lateral («Trabajo»,
 * «Familia»). Pulsarla enciende esos calendarios y apaga los demás; el «+» del
 * encabezado guarda los que hay a la vista. Fyne: `apps/fyne/calendario/conjuntos.go`.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import {
  Button,
  DURACION_DESHACER,
  FieldGroup,
  Icon,
  Input,
  Modal,
  SidebarAction,
  SidebarItem,
  SidebarSection,
  useToast,
} from '@sytue/ui';
import {
  MAX_CONJUNTOS,
  MAX_NOMBRE,
  conNombre,
  guardarConjuntos,
  leerConjuntos,
  type Conjunto,
} from '../lib/preferencias.js';
import type { T } from '../i18n/index.js';

export function Conjuntos({
  t,
  userId,
  aLaVista,
  onPoner,
}: {
  t: T;
  userId: string;
  /** Los `id` de los calendarios que hay a la vista. */
  aLaVista: readonly string[];
  onPoner: (ids: readonly string[]) => void;
}): JSX.Element {
  const toast = useToast();
  const [lista, setLista] = useState(() => leerConjuntos(userId));
  const [nombre, setNombre] = useState<string | null>(null);

  function cambiar(nueva: Conjunto[]): void {
    setLista(nueva);
    guardarConjuntos(userId, nueva);
  }

  function quitar(c: Conjunto): void {
    const antes = lista;
    cambiar(lista.filter((x) => x !== c));
    toast.notify({
      title: t('sets.removed', { name: c.nombre }),
      duration: DURACION_DESHACER,
      action: { label: t('common.undo'), onClick: () => cambiar(antes) },
    });
  }

  function guardar(): void {
    const limpio = (nombre ?? '').trim();
    if (!limpio) return;
    const nuevo = { nombre: limpio, calendarios: [...aLaVista] };
    const con = conNombre(lista, nuevo, MAX_CONJUNTOS);
    if (!con.includes(nuevo)) {
      toast.notify({ tone: 'warning', title: t('sets.full') });
      return;
    }
    cambiar(con);
    setNombre(null);
  }

  // Es la selección de ahora: se marca, como la carpeta abierta de Mail.
  const puesto = (c: Conjunto): boolean =>
    c.calendarios.length === aLaVista.length && c.calendarios.every((id) => aLaVista.includes(id));

  return (
    <>
      <SidebarSection
        title={t('sets.title')}
        actions={
          <SidebarAction
            label={t('sets.save')}
            disabled={aLaVista.length === 0}
            icon={<Icon name="plus" size={16} />}
            onClick={() => setNombre('')}
          />
        }
      >
        {lista.length === 0 ? (
          <li class="text-sidebar-fg-muted list-none px-2.5 py-1 text-sm">{t('sets.hint')}</li>
        ) : (
          lista.map((c) => (
            <SidebarItem
              key={c.nombre}
              label={c.nombre}
              active={puesto(c)}
              icon={<Icon name="grid" size={18} />}
              onClick={() => onPoner(c.calendarios)}
              // Es una selección puesta, no la página en la que se está.
              ariaCurrent={false}
              action={
                <SidebarAction
                  label={t('sets.remove', { name: c.nombre })}
                  icon={<Icon name="trash" size={14} />}
                  onClick={() => quitar(c)}
                />
              }
            />
          ))
        )}
      </SidebarSection>
      <Modal
        open={nombre !== null}
        onClose={() => setNombre(null)}
        title={t('sets.save')}
        size="sm"
        footer={
          <>
            <Button variant="ghost" onClick={() => setNombre(null)}>
              {t('common.cancel')}
            </Button>
            <Button type="submit" form="form-conjunto" disabled={!nombre?.trim()}>
              {t('common.save')}
            </Button>
          </>
        }
      >
        <form
          id="form-conjunto"
          onSubmit={(e) => {
            e.preventDefault();
            guardar();
          }}
        >
          <FieldGroup label={t('sets.name')} htmlFor="conjunto-nombre">
            <Input
              id="conjunto-nombre"
              value={nombre ?? ''}
              maxLength={MAX_NOMBRE}
              onInput={(e) => setNombre(e.currentTarget.value)}
            />
          </FieldGroup>
        </form>
      </Modal>
    </>
  );
}
