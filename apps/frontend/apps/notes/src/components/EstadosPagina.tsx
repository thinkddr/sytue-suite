// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
/**
 * Lo que pinta una página de las que cruzan cuadernos (Fijadas, Archivo, Papelera,
 * Tareas, «Compartido conmigo») mientras no tiene filas: su título siempre arriba y,
 * debajo, las filas en gris mientras llegan, el vacío con el glifo de su destino del
 * menú y qué hacer para que aparezca algo, o el fallo con «Reintentar». Es
 * `estadoDeFase` de `archivo.go` en Fyne.
 */
import type { ComponentChildren, JSX, Ref } from 'preact';
import { Button, EmptyState, SkeletonRows, type IconName } from '@sytue/ui';
import type { T } from '../i18n/index.js';

/** Filas de carga de estas páginas: las mismas que `FilasEsqueletoPagina` en Fyne. */
export const FILAS_CARGA_PAGINA = 5;

/** La página con su título y, a la derecha, lo que lleve (los filtros de Tareas). */
export function PaginaConTitulo({
  titulo,
  tituloRef,
  derecha,
  children,
}: {
  titulo: string;
  /** Para llevar el foco al título cuando lo que lo tenía ya no está. */
  tituloRef?: Ref<HTMLHeadingElement>;
  derecha?: ComponentChildren;
  children: ComponentChildren;
}): JSX.Element {
  return (
    <div class="notes-col notes-page">
      <div class="notes-page-head">
        <h2
          class="notes-page-title outline-none"
          {...(tituloRef ? { ref: tituloRef, tabIndex: -1 } : {})}
        >
          {titulo}
        </h2>
        {derecha}
      </div>
      {children}
    </div>
  );
}

/** Las filas en gris mientras llega la lista: título y una línea debajo, como cada fila. */
export function CargaDePagina(): JSX.Element {
  return <SkeletonRows class="-mx-2" rows={FILAS_CARGA_PAGINA} lines={2} />;
}

/**
 * El vacío de una página: el glifo de su destino (un glifo propio de Notepads en
 * `glifo`, o uno del catálogo en `icono`), la frase y la pista de qué hacer.
 */
export function VacioDePagina({
  frase,
  pista,
  glifo,
  icono,
}: {
  frase: string;
  pista?: string;
  glifo?: ComponentChildren;
  icono?: IconName;
}): JSX.Element {
  return (
    <EmptyState
      title={frase}
      {...(pista ? { description: pista } : {})}
      {...(icono ? { icon: icono } : {})}
      {...(glifo ? { illustration: glifo } : {})}
    />
  );
}

/**
 * El fallo de una página: dice que no ha podido cargar —no que no haya nada— y ofrece
 * volver a pedirla sin salir y entrar.
 */
export function FalloDePagina({ t, onReintentar }: { t: T; onReintentar: () => void }) {
  return (
    <EmptyState
      compact
      tone="error"
      title={t('error.loadFailed')}
      action={
        <Button size="sm" variant="secondary" onClick={onReintentar}>
          {t('common.retry')}
        </Button>
      }
    />
  );
}
