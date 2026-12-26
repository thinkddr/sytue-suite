/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que cada cual le hace a una lista: acotarla por UN campo, guardarla con un nombre y
 * elegir sus columnas. Lo guardado es de la persona, en su organización y en este
 * dispositivo (`lib/vistas.ts`). Fyne: `lista_vistas.go`.
 */
import type { JSX } from 'preact';
import { useId, useState } from 'preact/hooks';
import {
  Button,
  Checkbox,
  EmptyState,
  FieldGroup,
  Icon,
  IconButton,
  InlineHelp,
  Input,
  Modal,
  Select,
} from '@sytue/ui';
import type { T } from '../i18n/index.js';
import {
  camposFiltrables,
  columnasPosibles,
  conVista,
  SIN_FILTRO,
  type FiltroCampo,
  type Vista,
} from '../lib/vistas.js';
import { CampoDeFormulario, valorDeCampo } from './CampoDeFormulario.js';
import { celda } from './formato.js';
import type { Campo, Modelo } from './tipos.js';

/** El campo y el valor por los que se acota. La comparación es de igualdad, y se dice. */
export function DialogoFiltro({
  modelo,
  filtro,
  locale,
  t,
  onCerrar,
  onFiltro,
}: {
  modelo: Modelo;
  filtro: FiltroCampo;
  locale: string;
  t: T;
  onCerrar: () => void;
  onFiltro: (f: FiltroCampo) => void;
}): JSX.Element {
  const id = useId();
  const campos = camposFiltrables(modelo);
  const [clave, setClave] = useState(filtro.campo || (campos[0]?.clave ?? ''));
  const [valor, setValor] = useState('');
  const [rotulo, setRotulo] = useState('');
  const [error, setError] = useState('');
  const campo = campos.find((c) => c.clave === clave);
  // Un sí o no se elige entre los dos: con una casilla, sin marcar no se sabe si es «no».
  const control: Campo | undefined = campo && {
    ...campo,
    requerido: false,
    ...(campo.tipo === 'booleano'
      ? {
          tipo: 'seleccion',
          opciones: [
            { valor: 'true', etiqueta: t('common.yes') },
            { valor: 'false', etiqueta: t('common.no') },
          ],
        }
      : {}),
  };

  function aplicar(): void {
    if (!campo || !control) return;
    const v = valorDeCampo(campo, valor);
    if (v === null) {
      setError(t('list.filterInvalid'));
      return;
    }
    const texto =
      campo.tipo === 'relacion'
        ? rotulo
        : campo.tipo === 'booleano'
          ? t(v === true ? 'common.yes' : 'common.no')
          : celda(campo, v, locale);
    onFiltro({ campo: campo.clave, valor: String(v), texto });
  }

  return (
    <Modal
      open
      onClose={onCerrar}
      size="sm"
      title={t('list.filterByField')}
      footer={
        <>
          <Button variant="ghost" onClick={onCerrar}>
            {t('action.close')}
          </Button>
          <Button variant="primary" type="submit" form={`${id}-filtro`}>
            {t('list.filterApply')}
          </Button>
        </>
      }
    >
      <form
        id={`${id}-filtro`}
        class="flex flex-col gap-3"
        onSubmit={(e) => {
          e.preventDefault();
          aplicar();
        }}
      >
        <FieldGroup label={t('list.filterField')} htmlFor={`${id}-campo`}>
          <Select
            id={`${id}-campo`}
            value={clave}
            onChange={(e) => {
              setClave(e.currentTarget.value);
              setValor('');
              setRotulo('');
              setError('');
            }}
          >
            {campos.map((c) => (
              <option key={c.clave} value={c.clave}>
                {c.etiqueta}
              </option>
            ))}
          </Select>
        </FieldGroup>
        {control ? (
          <CampoDeFormulario
            key={control.clave}
            prefijo="filtro"
            campo={control}
            valor={valor}
            etiquetas={{ [valor]: rotulo }}
            error={error || undefined}
            onCambio={(v, nombre) => {
              setValor(v);
              setRotulo(nombre ?? '');
              setError('');
            }}
            t={t}
          />
        ) : null}
        <p class="text-text-muted text-xs">{t('list.filterExact')}</p>
      </form>
    </Modal>
  );
}

/** Las vistas guardadas de esta lista: aplicar una, borrarla o guardar la de ahora. */
export function DialogoVistas({
  vistas,
  actual,
  t,
  onCerrar,
  onAplicar,
  onVistas,
}: {
  vistas: readonly Vista[];
  /** La lista tal como está, para guardarla. */
  actual: Omit<Vista, 'nombre'>;
  t: T;
  onCerrar: () => void;
  onAplicar: (v: Vista) => void;
  /** Guarda la lista de vistas; false, no se pudo. */
  onVistas: (v: Vista[]) => boolean;
}): JSX.Element {
  const id = useId();
  const [nombre, setNombre] = useState('');
  const [fallo, setFallo] = useState(false);
  const limpio = nombre.trim();
  return (
    <Modal
      open
      onClose={onCerrar}
      size="sm"
      title={t('views.title')}
      footer={<Button onClick={onCerrar}>{t('action.close')}</Button>}
    >
      <div class="space-y-4">
        {vistas.length === 0 ? (
          <EmptyState compact title={t('views.empty')} />
        ) : (
          <ul class="divide-border divide-y">
            {vistas.map((v) => (
              <li key={v.nombre} class="flex items-center gap-2 py-1">
                <button
                  type="button"
                  class="sytue-focus-ring text-text hover:bg-bg-subtle rounded-control min-w-0 flex-1 px-2 py-1.5 text-left text-sm break-words pointer-coarse:min-h-[max(44px,2.75rem)]"
                  onClick={() => onAplicar(v)}
                >
                  {v.nombre}
                </button>
                <IconButton
                  size="sm"
                  label={t('views.delete', { name: v.nombre })}
                  showTitle
                  onClick={() => setFallo(!onVistas(vistas.filter((o) => o !== v)))}
                >
                  <Icon name="trash" size={14} />
                </IconButton>
              </li>
            ))}
          </ul>
        )}
        <form
          class="border-border flex flex-wrap items-end gap-2 border-t pt-4"
          onSubmit={(e) => {
            e.preventDefault();
            if (!limpio) return;
            const ok = onVistas(conVista(vistas, { nombre: limpio, ...actual }));
            setFallo(!ok);
            if (ok) setNombre('');
          }}
        >
          <div class="min-w-0 flex-1 basis-40">
            <FieldGroup label={t('views.name')} htmlFor={`${id}-nombre`}>
              <Input
                id={`${id}-nombre`}
                value={nombre}
                maxLength={60}
                onInput={(e) => setNombre(e.currentTarget.value)}
              />
            </FieldGroup>
          </div>
          <Button type="submit" variant="secondary" disabled={!limpio}>
            {t('action.save')}
          </Button>
        </form>
        <p class="text-text-muted text-xs">{t('views.hint')}</p>
        {fallo ? <InlineHelp tone="danger">{t('views.notSaved')}</InlineHelp> : null}
      </div>
    </Modal>
  );
}

/** Qué columnas se ven. El orden es el del catálogo: aquí solo se quitan y se ponen. */
export function DialogoColumnas({
  modelo,
  visibles,
  t,
  onCerrar,
  onColumnas,
}: {
  modelo: Modelo;
  visibles: readonly string[];
  t: T;
  onCerrar: () => void;
  /** Vacío: las de siempre. false, no se pudo guardar. */
  onColumnas: (c: string[]) => boolean;
}): JSX.Element {
  const [fallo, setFallo] = useState(false);
  const rotulo = (c: string): string =>
    c === 'ref'
      ? t('ledger.reference')
      : c === 'estado'
        ? t('list.status')
        : (modelo.campos.find((x) => x.clave === c)?.etiqueta ?? c);
  return (
    <Modal
      open
      onClose={onCerrar}
      size="sm"
      title={t('columns.title')}
      footer={
        <>
          <Button variant="ghost" onClick={() => setFallo(!onColumnas([]))}>
            {t('columns.reset')}
          </Button>
          <Button variant="primary" onClick={onCerrar}>
            {t('action.close')}
          </Button>
        </>
      }
    >
      <div class="space-y-3">
        <ul class="grid gap-1 sm:grid-cols-2">
          {columnasPosibles(modelo).map((c) => {
            const puesta = visibles.includes(c);
            return (
              <li key={c}>
                <label class="text-text flex cursor-pointer items-center gap-2 py-1 text-sm pointer-coarse:min-h-[max(44px,2.75rem)]">
                  <Checkbox
                    checked={puesta}
                    // La última no se quita: una tabla sin columnas no es una lista.
                    disabled={puesta && visibles.length === 1}
                    onChange={() =>
                      setFallo(
                        !onColumnas(puesta ? visibles.filter((x) => x !== c) : [...visibles, c]),
                      )
                    }
                  />
                  {rotulo(c)}
                </label>
              </li>
            );
          })}
        </ul>
        <p class="text-text-muted text-xs">{t('views.hint')}</p>
        {fallo ? <InlineHelp tone="danger">{t('views.notSaved')}</InlineHelp> : null}
      </div>
    </Modal>
  );
}

/** «Cliente: Ana ×»: por qué está acotada la lista, y cómo se quita. */
export function FiltroPuesto({
  modelo,
  filtro,
  t,
  onFiltro,
}: {
  modelo: Modelo;
  filtro: FiltroCampo;
  t: T;
  onFiltro: (f: FiltroCampo) => void;
}): JSX.Element | null {
  const campo = modelo.campos.find((c) => c.clave === filtro.campo);
  if (!campo) return null;
  const nombre = `${campo.etiqueta}: ${filtro.texto || filtro.valor}`;
  return (
    <button
      type="button"
      class="sytue-focus-ring bg-selected text-text rounded-control inline-flex min-h-[24px] max-w-full items-center gap-1 px-3 py-1 text-xs font-semibold pointer-coarse:min-h-[max(44px,2.75rem)]"
      aria-label={t('list.filterRemove', { name: nombre })}
      title={t('list.filterRemove', { name: nombre })}
      onClick={() => onFiltro(SIN_FILTRO)}
    >
      <span class="truncate">{nombre}</span>
      <Icon name="close" size={12} />
    </button>
  );
}
