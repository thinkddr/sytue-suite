/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Título, autor, asunto, palabras clave y las que alguien le puso con su nombre. Corregir NO es
 * lo mismo que borrar: un PDF que sale de Word lleva «Documento1» y el nombre de quien lo
 * escribió, y lo que hace falta la mayoría de las veces es arreglarlo, no vaciarlo. En una
 * acción, lo vacío no se toca: es para documentos que no se están viendo.
 *
 * Fyne: `propiedades.go`.
 */
import { useLayoutEffect, useRef, useState } from 'preact/hooks';
import { Icon, IconButton, cx } from '@sytue/ui';
import type { DocsKey, DocsT } from '../i18n';
import type { Contenido, Propiedad } from './api';
import { ALTO_DE_TOQUE, usePaso } from './camposDeDialogo';
import type { Aplicar } from './Paneles';
import { cambiosDePropias, enUnaLinea } from './propiedades';

const CAMPO = cx(
  'border-border bg-surface text-text sytue-focus-ring w-full min-w-0 rounded-md border px-2 py-1 text-xs',
  ALTO_DE_TOQUE,
);

/** Los de siempre: su nombre en el contrato, su rótulo y dónde lo dice el documento. */
const DE_LA_NORMA = [
  ['titulo', 'pdf.meta.field.title', 'Titulo'],
  ['autor', 'pdf.meta.field.author', 'Autor'],
  ['asunto', 'pdf.meta.field.subject', 'Asunto'],
  ['palabras', 'pdf.meta.field.keywords', 'Palabras'],
] as const satisfies readonly (readonly [string, DocsKey, keyof Contenido['huella']])[];

type Guardadas = Partial<Record<(typeof DE_LA_NORMA)[number][0], string>> & {
  propias?: Propiedad[];
};

type Fila = Propiedad & { id: number };

const VACIAS: readonly Propiedad[] = [];

export function PropiedadesDelDocumento({
  t,
  contenido,
  onAplicar,
  onCerrar,
  trabajando,
}: {
  t: DocsT;
  contenido: Contenido;
  onAplicar: Aplicar;
  onCerrar: () => void;
  trabajando: boolean;
}) {
  const paso = usePaso();
  const suyas = (paso?.datos ?? {}) as Guardadas;
  const antes = (paso ? suyas.propias : contenido.huella.Propias) ?? VACIAS;
  const [filas, setFilas] = useState(() => antes.map((p, id): Fila => ({ ...p, id })));
  return (
    <form
      class={cx('flex flex-col gap-1.5', !paso && 'mt-3')}
      onSubmit={(e) => {
        e.preventDefault();
        const f = e.currentTarget;
        const datos: Guardadas = {};
        for (const [nombre, , suya] of DE_LA_NORMA) {
          const escrito = (f.elements.namedItem(nombre) as HTMLInputElement | null)?.value ?? '';
          const decia = paso ? '' : enUnaLinea(contenido.huella[suya]);
          if (escrito !== decia) datos[nombre] = escrito;
        }
        const propias = cambiosDePropias(paso ? VACIAS : antes, filas);
        if (propias.length > 0) datos.propias = propias;
        // Sin nada que cambiar no se toca el documento.
        if (!paso && Object.keys(datos).length === 0) onCerrar();
        else void onAplicar({ op: 'metadatos', datos }, t('pdf.meta.saved'));
      }}
    >
      <h3 class="text-text-muted text-xs">{t('pdf.meta.editTitle')}</h3>
      {DE_LA_NORMA.map(([nombre, clave, suya]) => (
        <label key={nombre} class="text-text-muted text-2xs flex flex-col gap-0.5">
          {t(clave)}
          <input
            name={nombre}
            type="text"
            defaultValue={enUnaLinea(paso ? suyas[nombre] : contenido.huella[suya])}
            class={CAMPO}
          />
        </label>
      ))}
      <Personalizadas t={t} filas={filas} onFilas={setFilas} />
      <p class="text-text-subtle text-2xs">
        {t(paso ? 'pdf.actions.emptyKeeps' : 'pdf.meta.emptyClears')}
      </p>
      <button
        type="submit"
        disabled={trabajando}
        class="border-border text-text sytue-focus-ring rounded-control self-start border px-2 py-1.5 text-xs disabled:opacity-40"
      >
        {t('pdf.meta.save')}
      </button>
    </form>
  );
}

/** Cada una con su nombre y su valor, y «Añadir una propiedad» detrás. */
function Personalizadas({
  t,
  filas,
  onFilas,
}: {
  t: DocsT;
  filas: readonly Fila[];
  onFilas: (cambia: (antes: Fila[]) => Fila[]) => void;
}) {
  const grupo = useRef<HTMLFieldSetElement>(null);
  // Dónde se sigue: en el nombre de la recién puesta o, al quitar una, en el botón de añadir.
  const sigue = useRef<'nombre' | 'anadir' | ''>('');
  useLayoutEffect(() => {
    const en = sigue.current;
    sigue.current = '';
    if (en === 'anadir') grupo.current?.querySelector<HTMLElement>('[data-anadir]')?.focus();
    if (en === 'nombre')
      [...grupo.current!.querySelectorAll<HTMLElement>('[data-nombre]')].at(-1)?.focus();
  }, [filas]);
  const escribir = (id: number, cambio: Partial<Propiedad>) =>
    onFilas((antes) => antes.map((f) => (f.id === id ? { ...f, ...cambio } : f)));
  return (
    <fieldset ref={grupo} class="flex min-w-0 flex-col gap-1">
      <legend class="text-text-muted text-2xs mb-0.5">{t('pdf.meta.custom')}</legend>
      {filas.map(({ id, nombre, valor }) => (
        <div key={id} class="flex items-center gap-1">
          <div class="grid min-w-0 flex-1 grid-cols-[minmax(0,2fr)_minmax(0,3fr)] gap-1">
            <input
              data-nombre
              type="text"
              value={nombre}
              onInput={(e) => escribir(id, { nombre: e.currentTarget.value })}
              aria-label={t('pdf.meta.custom.name')}
              placeholder={t('pdf.meta.custom.name')}
              class={CAMPO}
            />
            <input
              type="text"
              value={enUnaLinea(valor)}
              onInput={(e) => escribir(id, { valor: e.currentTarget.value })}
              aria-label={nombre.trim() || t('pdf.meta.custom.value')}
              placeholder={t('pdf.meta.custom.value')}
              class={CAMPO}
            />
          </div>
          <IconButton
            size="sm"
            label={t('pdf.meta.custom.remove', { v: nombre.trim() })}
            onClick={() => {
              sigue.current = 'anadir';
              onFilas((antes) => antes.filter((f) => f.id !== id));
            }}
          >
            <Icon name="close" size={14} />
          </IconButton>
        </div>
      ))}
      <button
        type="button"
        data-anadir
        onClick={() => {
          sigue.current = 'nombre';
          onFilas((antes) => [
            ...antes,
            { id: Math.max(-1, ...antes.map((f) => f.id)) + 1, nombre: '', valor: '' },
          ]);
        }}
        class={cx(
          'text-text-muted hover:text-text sytue-focus-ring inline-flex min-h-[24px] items-center gap-1 self-start rounded text-xs',
          ALTO_DE_TOQUE,
        )}
      >
        <Icon name="plus" size={12} />
        {t('pdf.meta.custom.add')}
      </button>
    </fieldset>
  );
}
