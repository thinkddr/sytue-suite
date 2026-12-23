/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que repiten los diálogos de páginas: un campo con su rótulo, el de las páginas —que
 * dice en el momento si hay alguna que no existe— y el marco con sus dos botones, que solo
 * se cierra si el cambio se llegó a hacer. El fallo va en el pie: el cuerpo puede estar
 * desplazado.
 */
import { createContext, type ComponentChildren } from 'preact';
import { useContext, useEffect, useId, useRef, useState } from 'preact/hooks';
import { Button, Checkbox, InlineHelp, Modal, cx, type ModalProps } from '@sytue/ui';
import type { DocsT } from '../i18n';
import { mensajeDeError } from './errores';
import type { Aplicar } from './Paneles';
import { paginasEscritas, type QueSeImprime } from './visor';

export const CAMPO =
  'border-border bg-surface text-text sytue-focus-ring w-full min-w-0 rounded-md border px-2 py-1.5 text-sm disabled:opacity-40 pointer-coarse:min-h-[max(44px,2.75rem)]';

export function Etiquetado({
  rotulo,
  class: cls,
  children,
}: {
  rotulo: string;
  class?: string | undefined;
  children: ComponentChildren;
}) {
  return (
    <label class={cx('text-text-muted flex flex-col justify-end gap-1 text-xs', cls)}>
      {rotulo}
      {children}
    </label>
  );
}

/** «1,3,5-8», o vacío para todas. */
export function CampoDePaginas({
  t,
  total,
  valor,
  onValor,
  vacio,
  class: cls,
}: {
  t: DocsT;
  total: number;
  valor: string;
  onValor: (v: string) => void;
  /** Qué pasa si se deja vacío; sin esto, van todas. */
  vacio?: string | undefined;
  class?: string | undefined;
}) {
  const malo = (v: string) => v.trim() !== '' && paginasEscritas(v, total) === null;
  const mal = malo(valor);
  return (
    <Etiquetado rotulo={t('pdf.dialog.organizar.pages')} class={cls}>
      <input
        value={valor}
        onInput={(e) => {
          const campo = e.currentTarget;
          // El formulario que lo lleve no se envía mientras no se entienda.
          campo.setCustomValidity(malo(campo.value) ? t('pdf.pages.invalid', { total }) : '');
          onValor(campo.value);
        }}
        aria-invalid={mal}
        placeholder="1,3,5-8"
        class={CAMPO}
      />
      <span class={cx('text-2xs', mal ? 'text-danger-text' : 'text-text-subtle')}>
        {mal ? t('pdf.pages.invalid', { total }) : (vacio ?? t('pdf.insert.fromHint'))}
      </span>
    </Etiquetado>
  );
}

export function CampoDeQueSeImprime({
  t,
  valor,
  onValor,
}: {
  t: DocsT;
  valor: QueSeImprime;
  onValor: (v: QueSeImprime) => void;
}) {
  return (
    <Etiquetado rotulo={t('pdf.print.what')}>
      <select
        value={valor}
        onChange={(e) => onValor(e.currentTarget.value as QueSeImprime)}
        class={CAMPO}
      >
        <option value="">{t('pdf.print.what.all')}</option>
        <option value="sin-comentarios">{t('pdf.print.what.document')}</option>
        <option value="solo-pagina">{t('pdf.print.what.page')}</option>
      </select>
    </Etiquetado>
  );
}

export function Casilla({
  valor,
  onValor,
  rotulo,
}: {
  valor: boolean;
  onValor: (v: boolean) => void;
  rotulo: string;
}) {
  return (
    <label class="text-text-muted flex min-h-[24px] items-center gap-2 text-xs pointer-coarse:min-h-[max(44px,2.75rem)]">
      <Checkbox checked={valor} onChange={(e) => onValor(e.currentTarget.checked)} />
      {rotulo}
    </label>
  );
}

/**
 * Al subir o bajar una fila de `lista`, el foco va con ella; si ya no puede seguir, a su otro
 * botón. Se le dice cuál se ha pulsado.
 */
export function useFocoConLaFila(lista: unknown): (b: HTMLButtonElement) => void {
  const pulsado = useRef<HTMLButtonElement | null>(null);
  useEffect(() => {
    const b = pulsado.current;
    pulsado.current = null;
    if (!b) return;
    const otros = b.closest('li')?.querySelectorAll('button') ?? [];
    [b, ...otros].find((x) => !x.disabled)?.focus();
  }, [lista]);
  return (b) => {
    pulsado.current = b;
  };
}

/** Elegir ficheros del equipo; dice cuáles. */
export function FicherosDelEquipo(p: {
  rotulo: string;
  elegido: string;
  tipos: string;
  varios?: boolean;
  onElegir: (f: File[]) => void;
}) {
  return (
    <label class="border-border text-text-muted hover:bg-bg-subtle sytue-focus-ring-within flex min-h-11 cursor-pointer flex-col items-center justify-center gap-0.5 rounded-md border border-dashed px-3 py-2 text-xs">
      {p.elegido && (
        <span class="text-text max-w-full truncate" title={p.elegido}>
          {p.elegido}
        </span>
      )}
      {p.rotulo}
      <input
        type="file"
        accept={p.tipos}
        multiple={p.varios ?? false}
        class="sr-only"
        onChange={(e) => {
          const elegidos = [...(e.currentTarget.files ?? [])];
          e.currentTarget.value = ''; // volver a elegir el MISMO fichero
          if (elegidos.length > 0) p.onElegir(elegidos);
        }}
      />
    </label>
  );
}

/** El paso de una acción (`Acciones.tsx`) para el que se ha abierto un diálogo. */
export interface PasoEnCurso {
  op: string;
  titulo: string;
  /** Se está guardando en la acción: una contraseña no se pregunta, que no se guarda. */
  guardar: boolean;
  /** Lo que ya tenía. */
  campos: Record<string, string>;
  datos?: unknown;
  fichero?: string | undefined;
}

export const PasoContext = createContext<PasoEnCurso | null>(null);

/** Con uno, el diálogo enseña solo lo suyo y nada del documento abierto. */
export const usePaso = (): PasoEnCurso | null => useContext(PasoContext);

/** Aplicar desde un diálogo: se cierra si sale bien y, si no, dice por qué sin perder nada. */
export function useAplicarYCerrar(t: DocsT, onAplicar: Aplicar, onCerrar: () => void) {
  const [fallo, setFallo] = useState('');
  return {
    fallo,
    aplicar: async (cuerpo: Record<string, unknown>, mensaje = ''): Promise<boolean> => {
      setFallo('');
      const hecho = await onAplicar(cuerpo, mensaje, (e) =>
        setFallo(mensajeDeError(e, t, 'pdf.error.apply')),
      );
      if (hecho) onCerrar();
      return hecho;
    },
  };
}

export function DialogoDePaginas({
  t,
  titulo,
  size = 'md',
  fallo,
  apagado,
  aplicar,
  onEnviar,
  onCerrar,
  children,
}: {
  t: DocsT;
  titulo: string;
  size?: NonNullable<ModalProps['size']>;
  fallo?: string;
  apagado: boolean;
  /** El rótulo del botón; sin él, «Aplicar». */
  aplicar?: string;
  onEnviar: () => void;
  onCerrar: () => void;
  children: ComponentChildren;
}) {
  const id = useId();
  return (
    <Modal
      open
      onClose={onCerrar}
      title={titulo}
      size={size}
      footer={
        <>
          {fallo && (
            <InlineHelp tone="danger" class="w-full">
              {fallo}
            </InlineHelp>
          )}
          <Button variant="ghost" onClick={onCerrar}>
            {t('pdf.cancel')}
          </Button>
          <Button type="submit" form={id} disabled={apagado}>
            {aplicar ?? t('pdf.apply')}
          </Button>
        </>
      }
    >
      <form
        id={id}
        class="flex flex-col gap-3 text-sm"
        onSubmit={(e) => {
          e.preventDefault();
          if (!apagado) onEnviar();
        }}
      >
        {children}
      </form>
    </Modal>
  );
}
