/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Elegir varios de «Mis vídeos» y cambiar quién puede verlos o borrarlos. Borrar pregunta
 * siempre, con cuántos y que no hay vuelta atrás; y abrirlos a cualquiera (público o con
 * enlace) también, porque los enseña a otros (ADR 0061: hacer público es un paso
 * explícito). Los que fallan se dicen por su título y siguen elegidos.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Button, Icon, Modal, useConfirm, useToast } from '@sytue/ui';
import { translate, type Locale } from '@sytue/i18n';
import type { T } from '../i18n/index.js';
import { actualizar, borrar } from '../client/castApi.js';
import { porCadaUno } from '../client/lote.js';
import type { Video, Visibilidad } from '../lib/tipos.js';
import { VisibilityPicker } from './VisibilityPicker.js';

export function BarraDeSeleccion({
  t,
  locale,
  videos,
  elegidos,
  elegir,
  terminar,
  alCambiar,
}: {
  t: T;
  locale: Locale;
  /** Los que se ven: «Seleccionar todos» son estos, no los que el filtro esconde. */
  videos: readonly Video[];
  elegidos: ReadonlySet<string>;
  elegir: (ids: ReadonlySet<string>) => void;
  terminar: () => void;
  alCambiar: () => void;
}): JSX.Element {
  const toast = useToast();
  const { confirmar, dialogo } = useConfirm();
  const [abierto, setAbierto] = useState(false);
  const [visibilidad, setVisibilidad] = useState<Visibilidad>('org');
  const [van, setVan] = useState<{ hechos: number; de: number } | null>(null);
  // Solo lo que se ve: un filtro puesto después no puede dejar elegido algo escondido.
  const marcados = videos.filter((v) => elegidos.has(v.id));
  const n = marcados.length;

  const hacer = async (
    lista: readonly Video[],
    accion: (v: Video) => Promise<unknown>,
    hecho: 'select.changed' | 'select.deleted',
  ): Promise<void> => {
    setVan({ hechos: 0, de: lista.length });
    const { hechos, faltan } = await porCadaUno(lista, accion, (x) =>
      setVan({ hechos: x, de: lista.length }),
    );
    setVan(null);
    if (hechos.length) {
      toast.notify({ tone: 'success', title: t(hecho, { count: hechos.length }) });
      alCambiar();
    }
    if (faltan.length) {
      toast.notify({
        tone: 'danger',
        title: t('select.failed', { count: faltan.length }),
        description: faltan.map((v) => v.title).join(', '),
      });
      elegir(new Set(faltan.map((v) => v.id)));
    } else terminar();
  };

  const borrarlos = async (): Promise<void> => {
    const lista = marcados.filter((v) => v.can.delete);
    const si = await confirmar({
      titulo: t('select.deleteTitle', { count: lista.length }),
      mensaje: t('select.deleteDescription'),
      confirmLabel: t('comments.delete'),
      tone: 'danger',
    });
    if (si) await hacer(lista, (v) => borrar(v.id), 'select.deleted');
  };

  const cambiarlos = async (): Promise<void> => {
    setAbierto(false);
    const lista = marcados.filter((v) => v.can.edit && v.visibility !== visibilidad);
    if (!lista.length) {
      terminar();
      return;
    }
    if (visibilidad === 'public' || visibilidad === 'unlisted') {
      const si = await confirmar({
        titulo: t('visibility.label'),
        mensaje: `${t('select.count', { count: lista.length })}. ${t(`visibility.${visibilidad}`)}: ${t(`visibility.${visibilidad}.description`)}`,
        confirmLabel: translate(locale, 'ui.save'),
      });
      if (!si) return;
    }
    await hacer(lista, (v) => actualizar(v.id, { visibility: visibilidad }), 'select.changed');
  };

  return (
    <div
      role="group"
      aria-label={t('select.start')}
      class="bg-bg-subtle border-border-subtle rounded-card flex flex-wrap items-center gap-2 border px-3 py-2"
    >
      <p class="text-text min-w-0 text-sm font-semibold max-sm:w-full" role="status">
        {van ? `${van.hechos} / ${van.de}` : t('select.count', { count: n })}
      </p>
      <Button
        size="sm"
        variant="ghost"
        disabled={van !== null || n === videos.length}
        onClick={() => elegir(new Set(videos.map((v) => v.id)))}
      >
        {t('select.all')}
      </Button>
      <span class="flex-1 max-sm:hidden" />
      <Button
        size="sm"
        variant="secondary"
        disabled={van !== null || !marcados.some((v) => v.can.edit)}
        leadingIcon={<Icon name="ojo" size={16} />}
        onClick={() => setAbierto(true)}
      >
        {t('visibility.label')}
      </Button>
      <Button
        size="sm"
        variant="danger"
        disabled={van !== null || !marcados.some((v) => v.can.delete)}
        leadingIcon={<Icon name="trash" size={16} />}
        onClick={() => void borrarlos()}
      >
        {t('comments.delete')}
      </Button>
      <Button size="sm" variant="ghost" disabled={van !== null} onClick={terminar}>
        {translate(locale, 'ui.cancel')}
      </Button>
      <Modal
        open={abierto}
        onClose={() => setAbierto(false)}
        title={t('select.count', { count: n })}
        size="md"
        footer={
          <>
            <Button variant="secondary" onClick={() => setAbierto(false)}>
              {translate(locale, 'ui.cancel')}
            </Button>
            <Button variant="primary" onClick={() => void cambiarlos()}>
              {translate(locale, 'ui.save')}
            </Button>
          </>
        }
      >
        <VisibilityPicker t={t} valor={visibilidad} alCambiar={setVisibilidad} />
      </Modal>
      {dialogo}
    </div>
  );
}
