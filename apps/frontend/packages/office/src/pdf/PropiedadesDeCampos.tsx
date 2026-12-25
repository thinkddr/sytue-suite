/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las propiedades de los campos elegidos: las de uno, o lo que varios tienen en común. Solo
 * se manda lo que se toca.
 */
import { Checkbox, cx, InlineHelp } from '@sytue/ui';
import type { ComponentChildren } from 'preact';
import { useId, useLayoutEffect, useRef, useState } from 'preact/hooks';
import type { DocsKey, docsT } from '../i18n';
import type { AccionDeBoton, Campo, CodigoDeCampo, CuentaDeCampo, FormatoPuesto } from './api';
import {
  conDato,
  enComun,
  FECHAS,
  formatoNuevo,
  HORAS,
  loCambiado,
  MASCARAS,
  NIVEL_DE_CODIGO,
  opcionesEscritas,
  propiedadesDe,
  SEPARADORES,
  type CambioDeCampo,
  type PropiedadesDeCampo,
} from './campos';
import { sitioDe, type CampoEnSitio } from './CamposEnPagina';
import { quedaMarcado } from './relleno';

type T = ReturnType<typeof docsT>;

const CONTROL =
  'border-border bg-surface text-text sytue-focus-ring w-full rounded border px-1.5 py-1 text-xs disabled:opacity-40 pointer-coarse:min-h-[max(44px,2.75rem)]';

type Clave<V> = {
  [K in keyof PropiedadesDeCampo]: PropiedadesDeCampo[K] extends V ? K : never;
}[keyof PropiedadesDeCampo];

export function PropiedadesDeCampos(p: {
  /** Uno o varios, elegidos en la página. */
  elegidos: readonly CampoEnSitio[];
  /** Todos los del documento, para calcular con ellos. */
  todos: readonly Campo[];
  /** Cuántas páginas hay, para llevar a una. */
  total: number;
  onCambiar: (cambios: CambioDeCampo[]) => Promise<boolean>;
  onCerrar: () => void;
  trabajando: boolean;
  t: T;
  locale: string;
}) {
  const { t, elegidos } = p;
  const id = useId();
  const uno = elegidos.length === 1 ? elegidos[0] : undefined;
  const [antes] = useState(() => enComun(elegidos.map((c) => propiedadesDe(c.campo, c.sitio))));
  const [ahora, setAhora] = useState(antes);
  const [opciones, setOpciones] = useState(antes.opciones?.join('\n') ?? '');
  const form = useRef<HTMLFormElement>(null);
  useLayoutEffect(
    () => form.current?.querySelector<HTMLElement>('input, select')?.focus({ preventScroll: true }),
    [],
  );
  const poner = (x: Partial<PropiedadesDeCampo>) => setAhora((v) => ({ ...v, ...x }));
  const cambios = loCambiado(
    antes,
    uno ? { ...ahora, opciones: opcionesEscritas(opciones, '\n') } : ahora,
  );
  const enviar = () =>
    p.onCambiar(elegidos.map((c) => ({ nombre: c.campo.nombre, sitio: sitioDe(c), ...cambios })));

  const sinCampos =
    (ahora.cuenta && conCampos(ahora.cuenta) && !ahora.cuenta.campos?.length) ||
    ahora.codigo?.campos?.length === 0 ||
    (ahora.accion?.hace === 'ocultar' &&
      !ahora.accion.muestra?.length &&
      !ahora.accion.oculta?.length);
  const son = (...tipos: Campo['tipo'][]) => elegidos.every((c) => tipos.includes(c.campo.tipo));
  const texto = (clave: Clave<string>, rotulo: string, mas: { required?: boolean } = {}) => (
    <Fila id={`${id}${clave}`} rotulo={rotulo}>
      <input
        id={`${id}${clave}`}
        type="text"
        autoComplete="off"
        value={ahora[clave] ?? ''}
        onInput={(e) => poner({ [clave]: e.currentTarget.value })}
        class={CONTROL}
        {...mas}
      />
    </Fila>
  );
  const numero = (clave: 'max_longitud' | 'tamano', rotulo: string, tope: number) => (
    <Fila id={`${id}${clave}`} rotulo={rotulo}>
      <input
        id={`${id}${clave}`}
        type="number"
        min={0}
        max={tope}
        step={clave === 'tamano' ? 'any' : 1}
        // Sin número, sin tope o el tamaño que quepa.
        value={ahora[clave] || ''}
        placeholder={
          ahora[clave] === undefined
            ? '—'
            : t(clave === 'tamano' ? 'chart.series.auto' : 'sheet.border.none')
        }
        onInput={(e) => {
          const n = Number(e.currentTarget.value) || 0;
          poner(
            clave === 'max_longitud' && n === 0
              ? { max_longitud: 0, peine: false } // sin tope no hay casillas que contar
              : { [clave]: n },
          );
        }}
        class={CONTROL}
      />
    </Fila>
  );
  const casilla = (
    clave: Clave<boolean>,
    rotulo: string,
    quita: Partial<PropiedadesDeCampo> = {},
    disabled = false,
  ) => (
    <Marca
      valor={ahora[clave]}
      rotulo={rotulo}
      disabled={disabled}
      onMarcar={(si) => poner({ [clave]: si, ...(si ? quita : {}) })}
    />
  );
  const color = (clave: 'color' | 'fondo' | 'borde', rotulo: string) => (
    <Fila id={`${id}${clave}`} rotulo={rotulo}>
      <span class="flex items-center gap-2">
        <input
          id={`${id}${clave}`}
          type="color"
          value={ahora[clave] || '#ffffff'}
          onInput={(e) => poner({ [clave]: e.currentTarget.value })}
          class={cx(
            'border-border sytue-focus-ring h-6 w-10 rounded border bg-transparent p-0.5',
            !ahora[clave] && 'opacity-40',
          )}
        />
        {clave !== 'color' && (
          <Marca
            valor={ahora[clave] === undefined ? undefined : ahora[clave] === ''}
            rotulo={t('sheet.border.none')}
            onMarcar={(sin) => poner({ [clave]: sin ? '' : antes[clave] || '#ffffff' })}
          />
        )}
      </span>
    </Fila>
  );

  const conLista = son('lista', 'desplegable');
  // Un código es un campo de texto en el que no se escribe: se dibuja.
  const conCodigo = elegidos.some((c) => c.campo.codigo);
  const escrito = son('texto') && !conCodigo;
  return (
    // Escape lo cierra desde cualquiera de sus casillas: no es un control más.
    // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions
    <form
      ref={form}
      class="flex w-72 max-w-full flex-col gap-2 p-1"
      onSubmit={(e) => {
        e.preventDefault();
        void enviar().then((ok) => ok && p.onCerrar());
      }}
      onKeyDown={(e) => {
        if (e.key !== 'Escape') return;
        e.preventDefault();
        e.stopPropagation(); // Escape cierra esto, no la herramienta ni el panel
        p.onCerrar();
      }}
    >
      {uno && (
        <>
          {texto('nuevo_nombre', t('common.name'), { required: true })}
          {texto('etiqueta', t('pdf.field.help'))}
          {son('casilla', 'opcion') && texto('opcion', t('pdf.field.value'), { required: true })}
          {conLista && (
            <Fila id={`${id}opciones`} rotulo={t('pdf.field.choices')}>
              <textarea
                id={`${id}opciones`}
                rows={4}
                value={opciones}
                onInput={(e) => setOpciones(e.currentTarget.value)}
                class={CONTROL}
              />
            </Fila>
          )}
        </>
      )}
      {uno && ahora.codigo && (
        <Codigo
          id={id}
          valor={ahora.codigo}
          antes={antes.codigo}
          campos={conLosQueSeCalcula(p.todos, uno.campo.nombre, antes.codigo?.campos)}
          onValor={(codigo) => poner({ codigo })}
          t={t}
        />
      )}
      {!conCodigo && (
        <>
          {casilla('obligatorio', t('pdf.field.required'))}
          {casilla('solo_lectura', t('public.readOnly'))}
        </>
      )}
      {son('desplegable') && casilla('editable', t('pdf.field.editable'))}
      {son('lista') && casilla('multiple', t('pdf.field.multiple'))}
      {escrito && (
        <>
          {casilla('varias_lineas', t('pdf.field.multiline'), { contrasena: false, peine: false })}
          {casilla('contrasena', t('pdf.field.password'), { varias_lineas: false, peine: false })}
          {numero('max_longitud', t('pdf.field.maxLength'), 32768)}
          {casilla(
            'peine',
            t('pdf.field.comb'),
            { varias_lineas: false, contrasena: false },
            !ahora.max_longitud,
          )}
          <Formato
            id={id}
            valor={ahora.formato}
            antes={antes.formato}
            onValor={(formato) => poner({ formato })}
            t={t}
            locale={p.locale}
          />
          {uno && ahora.cuenta && (
            <Cuenta
              id={id}
              valor={ahora.cuenta}
              antes={antes.cuenta}
              campos={conLosQueSeCalcula(p.todos, uno.campo.nombre, antes.cuenta?.campos)}
              onValor={(cuenta) => poner({ cuenta })}
              t={t}
            />
          )}
        </>
      )}
      {uno && !conCodigo && (
        <PorDefecto
          id={id}
          c={uno}
          multiple={ahora.multiple ?? false}
          opciones={ahora.editable ? undefined : opcionesEscritas(opciones, '\n')}
          valor={ahora.por_defecto ?? ''}
          onValor={(por_defecto) => poner({ por_defecto })}
          t={t}
        />
      )}
      {uno && son('boton') && (
        <>
          {/* El de un botón con una imagen no se vería. */}
          {uno.sitio.rotulo !== undefined && texto('rotulo', t('pdf.field.caption'))}
          <Accion
            id={id}
            valor={ahora.accion}
            antes={antes.accion}
            total={p.total}
            campos={[...new Set(p.todos.map((c) => c.nombre))].filter((n) => n !== '')}
            onValor={(accion) => poner({ accion })}
            t={t}
          />
        </>
      )}
      {(escrito || conLista) && (
        <Fila id={`${id}alineacion`} rotulo={t('group.alignment')}>
          <select
            id={`${id}alineacion`}
            value={String(ahora.alineacion ?? '')}
            onChange={(e) => poner({ alineacion: Number(e.currentTarget.value) })}
            class={CONTROL}
          >
            {ahora.alineacion === undefined && <option value="">—</option>}
            <option value="0">{t('align.left')}</option>
            <option value="1">{t('align.center')}</option>
            <option value="2">{t('align.right')}</option>
          </select>
        </Fila>
      )}
      {!elegidos.some((c) => c.campo.tipo === 'firma') && (
        <>
          {son('texto', 'lista', 'desplegable', 'boton') &&
            !conCodigo &&
            numero('tamano', t('font.size'), 300)}
          {!conCodigo && color('color', t('format.textColor'))}
          {color('fondo', t('format.fillColor'))}
          {color('borde', t('border.color.label'))}
        </>
      )}
      <div class="flex gap-1">
        <button
          type="submit"
          disabled={p.trabajando || sinCampos || Object.keys(cambios).length === 0}
          class="bg-primary sytue-focus-ring text-2xs rounded px-2 py-1 font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40 pointer-coarse:min-h-[max(44px,2.75rem)]"
        >
          {t('pdf.apply')}
        </button>
        <button
          type="button"
          onClick={p.onCerrar}
          class="text-text-muted sytue-focus-ring text-2xs rounded px-2 py-1 pointer-coarse:min-h-[max(44px,2.75rem)]"
        >
          {t('pdf.cancel')}
        </button>
      </div>
    </form>
  );
}

const CLASES: { valor: FormatoPuesto['clase']; clave: DocsKey }[] = [
  { valor: '', clave: 'sheet.border.none' },
  { valor: 'numero', clave: 'valid.kind.number' },
  { valor: 'porcentaje', clave: 'filtro.percent' },
  { valor: 'fecha', clave: 'valid.kind.date' },
  { valor: 'hora', clave: 'sheet.mask.time' },
  { valor: 'especial', clave: 'sheet.formatMask' },
  { valor: 'propio', clave: 'pdf.field.custom' },
];

/** Cómo se escribe lo que va en un campo de texto. */
function Formato(p: {
  id: string;
  valor: FormatoPuesto | undefined;
  antes: FormatoPuesto | undefined;
  onValor: (f: FormatoPuesto) => void;
  t: T;
  locale: string;
}) {
  const { t, valor: f } = p;
  const id = (que: string) => `${p.id}formato-${que}`;
  const poner = (x: Partial<FormatoPuesto>) => f && p.onValor({ ...f, ...x });
  const conPatron = (ejemplos: readonly string[], ayuda?: string) => (
    <>
      <Fila id={id('patron')} rotulo={t('pdf.field.pattern')}>
        <input
          id={id('patron')}
          type="text"
          required
          autoComplete="off"
          spellcheck={false}
          maxLength={64}
          list={id('ejemplos')}
          aria-describedby={ayuda ? id('ayuda') : undefined}
          value={f?.patron ?? ''}
          onInput={(e) => poner({ patron: e.currentTarget.value })}
          class={CONTROL}
        />
      </Fila>
      <datalist id={id('ejemplos')}>
        {ejemplos.map((x) => (
          <option key={x} value={x} />
        ))}
      </datalist>
      {ayuda && <Nota id={id('ayuda')}>{ayuda}</Nota>}
    </>
  );
  return (
    <>
      <Fila id={id('clase')} rotulo={t('pivot.format')}>
        <select
          id={id('clase')}
          value={f?.clase ?? '-'}
          onChange={(e) => {
            const clase = e.currentTarget.value as FormatoPuesto['clase'];
            p.onValor(p.antes?.clase === clase ? p.antes : formatoNuevo(clase, p.locale));
          }}
          class={CONTROL}
        >
          {!f && <option value="-">—</option>}
          {CLASES.filter((c) => c.valor !== 'propio' || p.antes?.clase === 'propio').map((c) => (
            <option key={c.valor} value={c.valor}>
              {t(c.clave)}
            </option>
          ))}
        </select>
      </Fila>
      {f?.clase === 'propio' && <Nota>{t('pdf.field.custom.note')}</Nota>}
      {(f?.clase === 'numero' || f?.clase === 'porcentaje') && (
        <>
          <Fila id={id('decimales')} rotulo={t('pdf.field.decimals')}>
            <input
              id={id('decimales')}
              type="number"
              min={0}
              max={10}
              value={f.decimales ?? 0}
              onInput={(e) => poner({ decimales: Number(e.currentTarget.value) || 0 })}
              class={CONTROL}
            />
          </Fila>
          <Fila id={id('separadores')} rotulo={t('pdf.field.separators')}>
            <select
              id={id('separadores')}
              value={String(f.separadores ?? 0)}
              onChange={(e) => poner({ separadores: Number(e.currentTarget.value) })}
              class={CONTROL}
            >
              {SEPARADORES.map((x, i) => (
                <option key={x} value={String(i)}>
                  {x}
                </option>
              ))}
            </select>
          </Fila>
        </>
      )}
      {f?.clase === 'numero' && (
        <>
          <Fila id={id('moneda')} rotulo={t('chars.group.moneda')}>
            <input
              id={id('moneda')}
              type="text"
              autoComplete="off"
              maxLength={64}
              placeholder="€"
              value={f.moneda ?? ''}
              onInput={(e) => poner({ moneda: e.currentTarget.value })}
              class={CONTROL}
            />
          </Fila>
          <Marca
            valor={f.moneda_delante ?? false}
            rotulo={t('pdf.field.currencyFirst')}
            disabled={!f.moneda}
            onMarcar={(moneda_delante) => poner({ moneda_delante })}
          />
          <Marca
            valor={((f.negativos ?? 0) & 2) !== 0}
            rotulo={t('pdf.field.negative')}
            // El 1 es «en rojo»: se queda como estaba.
            onMarcar={(si) => poner({ negativos: ((f.negativos ?? 0) & 1) | (si ? 2 : 0) })}
          />
        </>
      )}
      {f?.clase === 'fecha' &&
        conPatron([...new Set([formatoNuevo('fecha', p.locale).patron!, ...FECHAS])])}
      {f?.clase === 'especial' && conPatron(MASCARAS, t('pdf.field.pattern.mask'))}
      {f?.clase === 'hora' && (
        <Fila id={id('hora')} rotulo={t('pdf.field.pattern')}>
          <select
            id={id('hora')}
            value={f.patron}
            onChange={(e) => poner({ patron: e.currentTarget.value })}
            class={CONTROL}
          >
            {[...new Set([...HORAS, f.patron!])].map((x) => (
              <option key={x} value={x}>
                {x}
              </option>
            ))}
          </select>
        </Fila>
      )}
    </>
  );
}

const OPERACIONES: { valor: CuentaDeCampo['operacion']; clave: DocsKey }[] = [
  { valor: '', clave: 'sheet.border.none' },
  { valor: 'suma', clave: 'query.agg.sum' },
  { valor: 'producto', clave: 'pivot.agg.product' },
  { valor: 'media', clave: 'query.agg.avg' },
  { valor: 'minimo', clave: 'query.agg.min' },
  { valor: 'maximo', clave: 'query.agg.max' },
  { valor: 'propio', clave: 'pdf.field.custom' },
];

const conCampos = (c: CuentaDeCampo) => c.operacion !== '' && c.operacion !== 'propio';

/** Los que valen para la cuenta de un campo; los grupos, solo si ya los usaba. */
function conLosQueSeCalcula(
  todos: readonly Campo[],
  nombre: string,
  usa: readonly string[] = [],
): string[] {
  const nombres = todos.filter((c) => conDato(c) && c.nombre !== nombre).map((c) => c.nombre);
  return [...new Set([...usa, ...nombres])];
}

/** Cuáles de esos campos. */
function ConCuales(p: {
  rotulo?: string;
  campos: readonly string[];
  usa: readonly string[];
  onUsa: (campos: string[]) => void;
  t: T;
}) {
  return (
    <fieldset class="border-border flex max-h-32 flex-col gap-1.5 overflow-auto rounded border p-1.5">
      <legend class="text-text-muted px-1 text-xs">{p.rotulo ?? p.t('pdf.field.calc.with')}</legend>
      {p.campos.map((nombre) => (
        <Marca
          key={nombre}
          valor={p.usa.includes(nombre)}
          rotulo={nombre}
          onMarcar={(si) =>
            p.onUsa(p.campos.filter((n) => (n === nombre ? si : p.usa.includes(n))))
          }
        />
      ))}
    </fieldset>
  );
}

const CODIGOS: { valor: CodigoDeCampo['clase']; nombre: string; niveles: string[] }[] = [
  { valor: 'qr', nombre: 'QR', niveles: ['7 %', '15 %', '25 %', '30 %'] },
  { valor: 'pdf417', nombre: 'PDF417', niveles: ['0', '1', '2', '3', '4', '5', '6', '7', '8'] },
  { valor: 'datamatrix', nombre: 'Data Matrix', niveles: [] },
];

/** Qué código es y qué lleva. */
function Codigo(p: {
  id: string;
  valor: CodigoDeCampo;
  antes: CodigoDeCampo | undefined;
  campos: readonly string[];
  onValor: (c: CodigoDeCampo) => void;
  t: T;
}) {
  const { t, valor } = p;
  const id = (que: string) => `${p.id}codigo-${que}`;
  const lleva = valor.ajeno ? 'ajeno' : valor.campos ? 'campos' : 'texto';
  const { clase, nivel = 0 } = valor;
  const niveles = CODIGOS.find((c) => c.valor === clase)?.niveles ?? [];
  const quedarse = (x: Partial<CodigoDeCampo>) => p.onValor({ clase, nivel, ...x });
  return (
    <>
      <Fila id={id('clase')} rotulo={t('pdf.field.type')}>
        <select
          id={id('clase')}
          value={clase}
          onChange={(e) => {
            const otra = e.currentTarget.value as CodigoDeCampo['clase'];
            p.onValor({ ...valor, clase: otra, nivel: NIVEL_DE_CODIGO[otra] ?? 0 });
          }}
          class={CONTROL}
        >
          {CODIGOS.map((c) => (
            <option key={c.valor} value={c.valor}>
              {c.nombre}
            </option>
          ))}
        </select>
      </Fila>
      {niveles.length > 0 && (
        <Fila id={id('nivel')} rotulo={t('pdf.code.level')}>
          <select
            id={id('nivel')}
            value={String(nivel)}
            onChange={(e) => p.onValor({ ...valor, nivel: Number(e.currentTarget.value) })}
            class={CONTROL}
          >
            {niveles.map((n, i) => (
              <option key={n} value={String(i)}>
                {n}
              </option>
            ))}
          </select>
        </Fila>
      )}
      <Fila id={id('lleva')} rotulo={t('pdf.dialog.capas.source')}>
        <select
          id={id('lleva')}
          value={lleva}
          onChange={(e) => {
            const v = e.currentTarget.value;
            if (v === 'campos') quedarse({ campos: p.antes?.campos ?? [...p.campos] });
            else if (v === 'texto')
              quedarse({ texto: p.antes?.campos ? '' : (p.antes?.texto ?? '') });
            else quedarse({ ajeno: true });
          }}
          class={CONTROL}
        >
          {p.campos.length > 0 && <option value="campos">{t('pdf.code.fields')}</option>}
          <option value="texto">{t('pdf.code.text')}</option>
          {p.antes?.ajeno && <option value="ajeno">{t('pdf.field.custom')}</option>}
        </select>
      </Fila>
      {lleva === 'ajeno' && <Nota>{t('pdf.field.custom.note')}</Nota>}
      {lleva === 'campos' && (
        <>
          <ConCuales
            campos={p.campos}
            usa={valor.campos ?? []}
            onUsa={(campos) => p.onValor({ ...valor, campos })}
            t={t}
          />
          <Marca
            valor={!valor.sin_nombres}
            rotulo={t('pdf.code.names')}
            onMarcar={(si) => p.onValor({ ...valor, sin_nombres: !si })}
          />
        </>
      )}
      {lleva === 'texto' && (
        <Fila id={id('texto')} rotulo={t('pdf.field.kind.text')}>
          <textarea
            id={id('texto')}
            rows={2}
            value={valor.texto ?? ''}
            onInput={(e) => p.onValor({ ...valor, texto: e.currentTarget.value })}
            class={CONTROL}
          />
        </Fila>
      )}
      {p.antes?.aviso && (
        <InlineHelp tone="warning" live="off">
          {t(p.antes.aviso === 'no-cabe' ? 'pdf.code.tooBig' : 'pdf.code.small')}
        </InlineHelp>
      )}
    </>
  );
}

/** Lo que calcula un campo de texto con otros. */
function Cuenta(p: {
  id: string;
  valor: CuentaDeCampo;
  antes: CuentaDeCampo | undefined;
  campos: readonly string[];
  onValor: (c: CuentaDeCampo) => void;
  t: T;
}) {
  const { t, valor } = p;
  const usa = valor.campos ?? [];
  return (
    <>
      <Fila id={`${p.id}cuenta`} rotulo={t('pdf.field.calc')}>
        <select
          id={`${p.id}cuenta`}
          value={valor.operacion}
          onChange={(e) => {
            const operacion = e.currentTarget.value as CuentaDeCampo['operacion'];
            p.onValor(
              p.antes?.operacion === operacion
                ? p.antes
                : { operacion, ...(operacion ? { campos: usa } : {}) },
            );
          }}
          class={CONTROL}
        >
          {OPERACIONES.filter(
            (o) =>
              (o.valor !== 'propio' || p.antes?.operacion === 'propio') &&
              (p.campos.length > 0 || o.valor === '' || o.valor === 'propio'),
          ).map((o) => (
            <option key={o.valor} value={o.valor}>
              {t(o.clave)}
            </option>
          ))}
        </select>
      </Fila>
      {valor.operacion === 'propio' && <Nota>{t('pdf.field.custom.note')}</Nota>}
      {conCampos(valor) && (
        <ConCuales
          campos={p.campos}
          usa={usa}
          onUsa={(campos) => p.onValor({ ...valor, campos })}
          t={t}
        />
      )}
    </>
  );
}

/** Con qué vuelve a quedar el campo al restablecer el formulario. */
function PorDefecto(p: {
  id: string;
  c: CampoEnSitio;
  multiple: boolean;
  /** Las de una lista en la que no se escribe. */
  opciones: string[] | undefined;
  valor: string;
  onValor: (v: string) => void;
  t: T;
}) {
  const { t, valor, onValor } = p;
  const { campo, sitio } = p.c;
  const id = `${p.id}defecto`;
  switch (campo.tipo) {
    case 'boton':
    case 'firma':
      return null;
    case 'casilla':
    case 'opcion':
      return (
        <Marca
          valor={quedaMarcado(campo, sitio, valor)}
          rotulo={t('pdf.field.default.on')}
          onMarcar={(si) => onValor(si ? (sitio.valor ?? 'Yes') : '')}
        />
      );
    case 'texto':
    case 'lista':
    case 'desplegable':
  }
  return (
    <Fila id={id} rotulo={t('pdf.field.default')}>
      {campo.tipo !== 'texto' && p.opciones ? (
        <select
          id={id}
          multiple={p.multiple}
          value={p.multiple ? undefined : valor}
          onChange={(e) =>
            onValor([...e.currentTarget.selectedOptions].map((o) => o.value).join('\n'))
          }
          class={CONTROL}
        >
          {!p.multiple && <option value="">—</option>}
          {p.opciones.map((o) => (
            <option key={o} value={o} selected={valor.split('\n').includes(o)}>
              {o}
            </option>
          ))}
        </select>
      ) : (
        <textarea
          id={id}
          rows={campo.varias_lineas ? 3 : 1}
          value={valor}
          onInput={(e) => onValor(e.currentTarget.value)}
          class={cx(CONTROL, 'resize-none')}
        />
      )}
    </Fila>
  );
}

const ACCIONES: { valor: AccionDeBoton['hace']; clave: DocsKey }[] = [
  { valor: '', clave: 'chart.trend.none' },
  { valor: 'restablecer', clave: 'pdf.fields.reset' },
  { valor: 'pagina', clave: 'pdf.field.action.page' },
  { valor: 'web', clave: 'pdf.field.action.web' },
  { valor: 'ocultar', clave: 'pdf.field.action.hide' },
  { valor: 'imagen', clave: 'pdf.fields.pickImage' },
  { valor: 'siguiente', clave: 'pdf.page.next' },
  { valor: 'anterior', clave: 'pdf.page.prev' },
  { valor: 'primera', clave: 'pdf.page.first' },
  { valor: 'ultima', clave: 'pdf.page.last' },
  { valor: 'imprimir', clave: 'pdf.menu.print' },
  { valor: 'otra', clave: 'pdf.field.action.other' },
];

/** Lo que hace un botón al pulsarlo. */
function Accion(p: {
  id: string;
  valor: AccionDeBoton | undefined;
  antes: AccionDeBoton | undefined;
  total: number;
  campos: readonly string[];
  onValor: (a: AccionDeBoton) => void;
  t: T;
}) {
  const { t } = p;
  const a = p.valor ?? { hace: '', destino: 0 };
  const id = (que: string) => `${p.id}accion-${que}`;
  /** Los de una lista; el que se marca en una se quita de la otra. */
  const cuales = (esta: 'muestra' | 'oculta', laOtra: 'muestra' | 'oculta', clave: DocsKey) => (
    <ConCuales
      rotulo={t(clave)}
      campos={p.campos}
      usa={a[esta] ?? []}
      onUsa={(suyos) =>
        p.onValor({
          ...a,
          [esta]: suyos,
          [laOtra]: (a[laOtra] ?? []).filter((n) => !suyos.includes(n)),
        })
      }
      t={t}
    />
  );
  return (
    <>
      <Fila id={id('hace')} rotulo={t('pdf.field.action')}>
        <select
          id={id('hace')}
          value={a.hace}
          onChange={(e) => {
            const hace = e.currentTarget.value as AccionDeBoton['hace'];
            p.onValor(p.antes?.hace === hace ? p.antes : { hace, destino: 0 });
          }}
          class={CONTROL}
        >
          {ACCIONES.filter((x) => x.valor !== 'otra' || p.antes?.hace === 'otra').map((x) => (
            <option key={x.valor} value={x.valor}>
              {t(x.clave)}
            </option>
          ))}
        </select>
      </Fila>
      {a.hace === 'otra' && <Nota>{t('pdf.field.action.other.note')}</Nota>}
      {a.hace === 'ocultar' && (
        <>
          {cuales('muestra', 'oculta', 'pdf.field.action.hide.shown')}
          {cuales('oculta', 'muestra', 'pdf.field.action.hide.hidden')}
        </>
      )}
      {a.hace === 'pagina' && (
        <Fila id={id('pagina')} rotulo={t('pdf.outline.pageLabel')}>
          <input
            id={id('pagina')}
            type="number"
            required
            min={1}
            max={p.total}
            value={a.destino + 1 || ''}
            onInput={(e) =>
              p.onValor({ hace: 'pagina', destino: Number(e.currentTarget.value) - 1 })
            }
            class={CONTROL}
          />
        </Fila>
      )}
      {a.hace === 'web' && (
        <Fila id={id('web')} rotulo={t('insert.media.url')}>
          <input
            id={id('web')}
            type="text"
            inputMode="url"
            required
            autoComplete="off"
            spellcheck={false}
            placeholder={t('insert.link.urlExample')}
            value={a.url ?? ''}
            onInput={(e) => p.onValor({ hace: 'web', url: e.currentTarget.value, destino: 0 })}
            class={CONTROL}
          />
        </Fila>
      )}
    </>
  );
}

/** Una casilla con su rótulo; sin valor, los elegidos no coinciden. */
function Marca(p: {
  valor: boolean | undefined;
  rotulo: string;
  onMarcar: (si: boolean) => void;
  disabled?: boolean;
}) {
  return (
    <label
      class={cx(
        'flex items-center gap-2 text-xs [overflow-wrap:anywhere] pointer-coarse:min-h-[max(44px,2.75rem)]',
        p.disabled && 'opacity-40',
      )}
    >
      <Checkbox
        class="accent-primary h-4 w-4 shrink-0"
        checked={p.valor ?? false}
        indeterminate={p.valor === undefined}
        disabled={p.disabled ?? false}
        onChange={(e) => p.onMarcar((e.target as HTMLInputElement).checked)}
      />
      {p.rotulo}
    </label>
  );
}

const Nota = (p: { id?: string; children: ComponentChildren }) => (
  <p id={p.id} class="text-text-muted text-2xs">
    {p.children}
  </p>
);

function Fila(p: { id: string; rotulo: string; children: ComponentChildren }) {
  return (
    <div class="grid grid-cols-[1fr_1.4fr] items-center gap-2">
      <label for={p.id} class="text-text-muted text-xs">
        {p.rotulo}
      </label>
      {p.children}
    </div>
  );
}
