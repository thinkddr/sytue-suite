/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué se verá encima de lo censurado: el recuadro, un texto —que suele ser el artículo que
 * obliga a taparlo— y su letra. Un expediente con recuadros negros y nada más no dice por qué
 * falta cada cosa. Fyne: `aspectocensura.go`.
 */
import { Button, Icon } from '@sytue/ui';
import { useMemo, useState } from 'preact/hooks';
import type { DocsKey, DocsT } from '../i18n';
import type { EncimaDeCensura } from './api';
import {
  AIRE,
  alternarCodigo,
  CODIGOS,
  componer,
  LINEA,
  llevaCodigo,
  normal,
  SIN_RECUADRO,
  SUBE,
  TAMANO_MAXIMO,
  TEXTO_MAXIMO,
  tintaDe,
} from './aspectoDeCensura';
import { ALTO_DE_TOQUE, CAMPO, Casilla, DialogoDePaginas, Etiquetado } from './camposDeDialogo';
import { familiaDe, medirEnLienzo } from './letraDePagina';

/** Una zona como quedará. */
export function ZonaCensurada({
  encima,
  ancho,
  alto,
  pendiente = false,
}: {
  encima: EncimaDeCensura | undefined;
  ancho: number;
  alto: number;
  /** Con el contorno de que todavía no está hecha. */
  pendiente?: boolean;
}) {
  const { e, letra, tamano, lineas } = useMemo(() => {
    const e = normal(encima);
    const letra = { tamano: 1, remate: !!e.remates, negrita: !!e.negrita };
    // Sin lienzo donde medir, media eme por letra.
    const medir = (s: string) => medirEnLienzo(s, letra) || s.length / 2;
    const vacia = { tamano: 0, lineas: [] as string[] };
    return { e, letra, ...(e.texto ? componer(e, ancho, alto, medir) : vacia) };
  }, [encima, ancho, alto]);
  const [x, ancla] =
    e.alineacion === 'izquierda'
      ? [AIRE, 'start']
      : e.alineacion === 'derecha'
        ? [ancho - AIRE, 'end']
        : [ancho / 2, 'middle'];
  const arriba = (alto - lineas.length * LINEA * tamano) / 2 + SUBE * tamano;
  return (
    <svg
      viewBox={`0 0 ${ancho} ${alto}`}
      preserveAspectRatio="none"
      aria-hidden="true"
      class="pointer-events-none block h-full w-full select-none"
    >
      {/* Sin recuadro queda el hueco: casi blanco, que debajo aún está lo que se va a borrar. */}
      <rect
        width={ancho}
        height={alto}
        fill={e.relleno === SIN_RECUADRO ? '#ffffff' : (e.relleno ?? '#000000')}
        fill-opacity={e.relleno === SIN_RECUADRO ? 0.85 : 1}
      />
      <g
        fill={tintaDe(e)}
        font-family={familiaDe(letra)}
        font-size={tamano}
        font-weight={e.negrita ? 700 : 400}
        text-anchor={ancla}
      >
        {lineas.map((l, i) => (
          <text key={i} x={x} y={arriba + i * LINEA * tamano}>
            {l}
          </text>
        ))}
      </g>
      {pendiente && (
        <rect
          width={ancho}
          height={alto}
          fill="none"
          stroke="#ff0000"
          stroke-width={3}
          vector-effect="non-scaling-stroke"
        />
      )}
    </svg>
  );
}

/** Lo que se marca de un documento de oficina: un nombre, en su renglón. */
const DE_MUESTRA = { ancho: 180, alto: 34 };
const RELLENOS: readonly (readonly [string, DocsKey])[] = [
  ['#000000', 'pdf.press.ink.black'],
  ['#ffffff', 'pdf.redact.box.white'],
  ['#808080', 'pdf.redact.box.gray'],
  [SIN_RECUADRO, 'pdf.redact.box.none'],
];
const JUEGOS: readonly (readonly [keyof typeof CODIGOS, DocsKey])[] = [
  ['foia', 'pdf.redact.codes.foia'],
  ['privacy', 'pdf.redact.codes.privacy'],
  ['reglamento', 'pdf.redact.codes.regulation'],
];
const PROPIOS = 'propios';

function ConOtroColor({
  t,
  rotulo,
  valor,
  opciones,
  deEntrada,
  onValor,
}: {
  t: DocsT;
  rotulo: string;
  valor: string;
  opciones: readonly (readonly [string, DocsKey])[];
  /** El primero que se ofrece al pedir otro. */
  deEntrada: string;
  onValor: (v: string) => void;
}) {
  const otro = !opciones.some(([v]) => v === valor);
  return (
    <div class="flex min-w-0 items-end gap-2">
      <Etiquetado rotulo={rotulo} class="min-w-0 flex-1">
        <select
          value={otro ? 'otro' : valor}
          onChange={(e) =>
            onValor(e.currentTarget.value === 'otro' ? deEntrada : e.currentTarget.value)
          }
          class={CAMPO}
        >
          {opciones.map(([v, clave]) => (
            <option key={v} value={v}>
              {t(clave)}
            </option>
          ))}
          <option value="otro">{t('pdf.color.other')}</option>
        </select>
      </Etiquetado>
      {otro && (
        <input
          type="color"
          value={valor}
          aria-label={`${rotulo}: ${t('pdf.color.other')}`}
          onInput={(e) => onValor(e.currentTarget.value)}
          class={`border-border sytue-focus-ring h-9 w-10 shrink-0 cursor-pointer rounded-md border bg-transparent p-0.5 ${ALTO_DE_TOQUE}`}
        />
      )}
    </div>
  );
}

function Codigos({
  t,
  texto,
  propios,
  onTexto,
  onPropios,
}: {
  t: DocsT;
  texto: string;
  propios: readonly string[];
  onTexto: (texto: string) => void;
  onPropios: (codigos: string[]) => void;
}) {
  // El juego del que ya lleva alguno; si no, los propios de quien los tenga.
  const [juego, setJuego] = useState<keyof typeof CODIGOS | typeof PROPIOS>(
    () =>
      JUEGOS.find(([j]) => CODIGOS[j].some((c) => llevaCodigo(texto, c)))?.[0] ??
      (propios.length > 0 ? PROPIOS : 'foia'),
  );
  const [nuevo, setNuevo] = useState('');
  const anadir = () => {
    const codigo = nuevo.trim();
    if (!codigo) return;
    if (!propios.includes(codigo)) onPropios([...propios, codigo]);
    if (!llevaCodigo(texto, codigo)) onTexto(alternarCodigo(texto, codigo));
    setNuevo('');
  };
  return (
    <fieldset class="border-border m-0 flex min-w-0 flex-col gap-2 rounded-md border p-2">
      <Etiquetado rotulo={t('pdf.redact.codes')}>
        <select
          value={juego}
          onChange={(e) => setJuego(e.currentTarget.value as typeof juego)}
          class={CAMPO}
        >
          {JUEGOS.map(([j, clave]) => (
            <option key={j} value={j}>
              {t(clave)}
            </option>
          ))}
          <option value={PROPIOS}>{t('pdf.redact.codes.own')}</option>
        </select>
      </Etiquetado>
      <div role="group" aria-label={t('pdf.redact.codes')} class="flex flex-wrap gap-1.5">
        {(juego === PROPIOS ? propios : CODIGOS[juego]).map((c) => (
          <span key={c} class="border-border flex max-w-full items-center rounded-md border">
            <button
              type="button"
              aria-pressed={llevaCodigo(texto, c)}
              onClick={() => onTexto(alternarCodigo(texto, c))}
              class={`sytue-focus-ring text-text min-h-8 min-w-0 truncate rounded-md px-2 text-xs ${ALTO_DE_TOQUE} ${
                llevaCodigo(texto, c) ? 'bg-selected font-semibold' : 'hover:bg-bg-subtle'
              }`}
            >
              {c}
            </button>
            {juego === PROPIOS && (
              <button
                type="button"
                title={t('pdf.stamp.forget', { name: c })}
                aria-label={t('pdf.stamp.forget', { name: c })}
                onClick={() => onPropios(propios.filter((x) => x !== c))}
                class="sytue-focus-ring text-text-muted hover:text-text grid h-8 w-8 shrink-0 place-items-center rounded-md pointer-coarse:h-[max(44px,2.75rem)] pointer-coarse:w-[max(44px,2.75rem)]"
              >
                <Icon name="close" size={14} />
              </button>
            )}
          </span>
        ))}
      </div>
      {juego === PROPIOS && (
        <div class="flex items-end gap-2">
          <Etiquetado rotulo={t('pdf.redact.codes.new')} class="min-w-0 flex-1">
            <input
              value={nuevo}
              maxLength={60}
              onInput={(e) => setNuevo(e.currentTarget.value)}
              onKeyDown={(e) => {
                if (e.key !== 'Enter' || !nuevo.trim()) return;
                e.preventDefault(); // y no el diálogo entero
                anadir();
              }}
              class={CAMPO}
            />
          </Etiquetado>
          <Button size="sm" variant="secondary" disabled={!nuevo.trim()} onClick={anadir}>
            {t('action.add')}
          </Button>
        </div>
      )}
    </fieldset>
  );
}

export function DialogoDeAspecto({
  t,
  titulo,
  zona,
  encima: deEntrada,
  codigos,
  marcadas = 0,
  onCodigos,
  onAplicar,
  onQuitar,
  onCerrar,
}: {
  t: DocsT;
  titulo?: string;
  /** Lo que mide la zona de la que es; sin ella, es el de las nuevas. */
  zona?: { ancho: number; alto: number };
  encima: EncimaDeCensura;
  codigos: string[];
  /** Cuántas hay a las que también se les puede poner. */
  marcadas?: number;
  onCodigos: (codigos: string[]) => void;
  onAplicar: (encima: EncimaDeCensura, todas: boolean) => void;
  onQuitar?: () => void;
  onCerrar: () => void;
}) {
  const [encima, setEncima] = useState<EncimaDeCensura>(deEntrada);
  const [todas, setTodas] = useState(false);
  const poner = (cambio: EncimaDeCensura) => setEncima((e) => ({ ...e, ...cambio }));
  const { ancho, alto } = zona ?? DE_MUESTRA;
  const aumento = Math.min(1.8, 420 / ancho, 160 / alto);
  const sinTexto = !encima.texto?.trim();
  return (
    <DialogoDePaginas
      t={t}
      titulo={titulo ?? t('pdf.redact.aspect.title')}
      apagado={false}
      onEnviar={() => onAplicar(normal(encima), todas)}
      onCerrar={onCerrar}
    >
      <div class="bg-bg-subtle border-border grid grid-cols-[minmax(0,1fr)] place-items-center rounded-md border p-3">
        <div
          role="img"
          aria-label={t('sheet.preview')}
          class="max-w-full"
          style={{ width: `${ancho * aumento}px`, aspectRatio: `${ancho} / ${alto}` }}
        >
          <ZonaCensurada encima={encima} ancho={ancho} alto={alto} />
        </div>
      </div>
      <ConOtroColor
        t={t}
        rotulo={t('pdf.redact.box')}
        valor={encima.relleno || '#000000'}
        opciones={RELLENOS}
        deEntrada="#1f4e79"
        onValor={(relleno) => poner({ relleno })}
      />
      <Etiquetado rotulo={t('pdf.redact.text')}>
        <textarea
          rows={2}
          maxLength={TEXTO_MAXIMO}
          value={encima.texto ?? ''}
          onInput={(e) => poner({ texto: e.currentTarget.value })}
          class={CAMPO}
        />
      </Etiquetado>
      <Codigos
        t={t}
        texto={encima.texto ?? ''}
        propios={codigos}
        onTexto={(texto) => poner({ texto })}
        onPropios={onCodigos}
      />
      <fieldset
        disabled={sinTexto}
        class="m-0 grid min-w-0 grid-cols-2 items-end gap-2 border-0 p-0 disabled:opacity-60"
      >
        <Etiquetado rotulo={t('font.family')}>
          <select
            value={encima.remates ? 'remate' : 'sans'}
            onChange={(e) => poner({ remates: e.currentTarget.value === 'remate' })}
            class={CAMPO}
          >
            <option value="sans">{t('pdf.block.font.sans')}</option>
            <option value="remate">{t('pdf.block.font.serif')}</option>
          </select>
        </Etiquetado>
        <Etiquetado rotulo={t('pdf.dialog.capas.size')}>
          <input
            type="number"
            min={1}
            max={TAMANO_MAXIMO}
            step="any"
            value={encima.tamano || ''}
            placeholder={t('chart.series.auto')}
            onInput={(e) => poner({ tamano: Number(e.currentTarget.value) || 0 })}
            class={CAMPO}
          />
        </Etiquetado>
        <ConOtroColor
          t={t}
          rotulo={t('brand.ink')}
          valor={encima.color ?? ''}
          opciones={[['', 'chart.series.auto']]}
          deEntrada={tintaDe(encima)}
          onValor={(color) => poner({ color })}
        />
        <Etiquetado rotulo={t('image.align')}>
          <select
            value={encima.alineacion || 'centro'}
            onChange={(e) =>
              poner({ alineacion: e.currentTarget.value as 'izquierda' | 'centro' | 'derecha' })
            }
            class={CAMPO}
          >
            <option value="izquierda">{t('image.align.left')}</option>
            <option value="centro">{t('image.align.center')}</option>
            <option value="derecha">{t('image.align.right')}</option>
          </select>
        </Etiquetado>
        <Casilla
          valor={encima.negrita === true}
          onValor={(negrita) => poner({ negrita })}
          rotulo={t('format.bold')}
        />
        <Casilla
          valor={encima.repetir === true}
          onValor={(repetir) => poner({ repetir })}
          rotulo={t('pdf.redact.repeat')}
        />
      </fieldset>
      {marcadas > 0 && (
        <Etiquetado rotulo={t('pdf.redact.for')}>
          <select
            value={todas ? 'todas' : ''}
            onChange={(e) => setTodas(e.currentTarget.value === 'todas')}
            class={CAMPO}
          >
            <option value="">{t('pdf.redact.for.new')}</option>
            <option value="todas">{t('pdf.redact.for.all')}</option>
          </select>
        </Etiquetado>
      )}
      {onQuitar && (
        <Button variant="secondary" size="sm" class="self-start" onClick={onQuitar}>
          {t('pdf.redact.unmark')}
        </Button>
      )}
    </DialogoDePaginas>
  );
}
