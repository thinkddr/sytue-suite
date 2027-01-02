/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El índice en edición. Cada marcador es una fila con su título y su página, que se mueve por su
 * asa; lo demás —moverlo por pasos, sangrarlo, el estilo, el color y la dirección— se abre en la
 * suya. Fyne: `indiceeditor.go` e `indicearrastre.go`.
 */
import { Icon, IconButton, SelectorDeColor, cx, usePointerDrag } from '@sytue/ui';
import { PALETA_DE_USUARIO, claveDeColorDeUsuario, tonoDeUsuario } from '@sytue/config';
import { createTranslate, documentLocale } from '@sytue/i18n';
import { useLayoutEffect, useRef, useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { queEs } from './accionesDelDocumento';
import type { Marcador, SitioDeDestino } from './api';
import {
  BOTON_DEL_INDICE,
  BotonDePlegar,
  HUECO_DE_PLEGAR,
  nombreDe,
  PlegarTodo,
  PuntoDeColor,
  sangria,
} from './Indice';
import {
  anadirMarcador,
  finDeRama,
  losQueSeVen,
  moverMarcador,
  quitarMarcador,
  sangrarMarcador,
  soltarMarcador,
  type ParteDeFila,
} from './arbolDelIndice';
import { enfocar } from './IndiceDesdeTitulos';
import type { Aplicar } from './Paneles';

/** Mientras lleva dirección, la página que tenía espera por si se borra. */
interface EnEdicion extends Marcador {
  clave: number;
}

/** Lo que hay que ir de lado, en píxeles, para que caiga un nivel más adentro o más afuera. */
const PASO_DE_NIVEL = 12;

interface Agarrado {
  clave: number;
  x0: number;
}
interface Caida {
  /** En la fila de este, y en qué parte de ella. */
  en: number;
  parte: ParteDeFila;
  nivel: number;
  marcadores: EnEdicion[];
}

const CAMPO_DE_FILA =
  'border-border bg-surface text-text sytue-focus-ring min-w-0 rounded border px-1.5 py-1 text-xs';
const BOTON_DE_FILA =
  'text-text-muted hover:bg-bg-subtle sytue-focus-ring shrink-0 rounded px-1.5 py-1 text-xs disabled:opacity-30';

/** Lo que se guarda es lo que se ve: los que se han quedado sin título no van. */
function loQueSeGuarda(ms: readonly EnEdicion[], tenian: readonly Marcador[]): Marcador[] {
  let quedan = [...ms];
  for (let i = ms.length - 1; i >= 0; i--) {
    const m = ms[i]!;
    if (m.titulo.trim() === '' && m.titulo !== tenian[(m.era ?? 0) - 1]?.titulo)
      quedan = quitarMarcador(
        quedan.map((x, j) => (j === i ? { ...x, abierto: true } : x)),
        i,
      );
  }
  return quedan.map(({ clave: _, ...m }) =>
    m.web ? { ...m, pagina: -1, altura: undefined, nombrado: undefined } : m,
  );
}

export function EditorDeIndice({
  t,
  inicial,
  notas,
  marcadores,
  total,
  paginaActual,
  sitio,
  trabajando,
  onAplicar,
  onCerrar,
}: {
  t: DocsT;
  /** Con lo que se empieza: el del documento o uno propuesto. */
  inicial: Marcador[];
  /** Lo que hay que saber de uno propuesto. */
  notas: string[];
  marcadores: Marcador[];
  total: number;
  paginaActual: number;
  sitio: () => SitioDeDestino;
  trabajando: boolean;
  onAplicar: Aplicar;
  onCerrar: () => void;
}) {
  const siguiente = useRef(inicial.length);
  const [ms, setMs] = useState<EnEdicion[]>(() =>
    // El propuesto se repasa entero antes de guardarlo.
    inicial.map((m, clave) => ({ ...m, abierto: m.abierto || notas.length > 0, clave })),
  );
  const [conMas, setConMas] = useState<number | null>(null);
  // Al mover una fila el navegador le quita el foco, y al quitarla se va con ella.
  const tras = useRef<{ clave: number; que: string } | null>(null);
  const lista = useRef<HTMLUListElement>(null);
  useLayoutEffect(() => {
    const a = tras.current;
    tras.current = null;
    if (!a) return;
    const fila = lista.current?.querySelector(`[data-clave="${a.clave}"]`);
    const botones = [...(fila?.querySelectorAll<HTMLButtonElement>(`[data-que]`) ?? [])];
    const suyo = botones.find((b) => b.dataset.que === a.que && !b.disabled);
    (suyo ?? fila?.querySelector<HTMLElement>('input'))?.focus();
  }, [ms]);

  const cambiar = (i: number, parche: Partial<Marcador>): void =>
    setMs((b) => b.map((m, j) => (j === i ? { ...m, ...parche } : m)));
  /** Lo que cambia de sitio, y el foco donde estaba. */
  const poner = (quedan: EnEdicion[] | null, clave: number, que: string) => {
    if (!quedan) return;
    tras.current = { clave, que };
    setMs(quedan);
  };
  const mover = (i: number, hacia: -1 | 1, que: string) =>
    poner(moverMarcador(ms, i, hacia)?.marcadores ?? null, ms[i]!.clave, que);
  const quitar = (i: number) => {
    const quedan = quitarMarcador(ms, i);
    poner(quedan, (quedan[i] ?? quedan.at(-1))?.clave ?? -1, 'quitar');
  };
  const anadir = () => {
    const clave = siguiente.current++;
    const nuevo = { titulo: '', pagina: paginaActual - 1, nivel: 0, clave };
    poner(anadirMarcador(ms, nuevo).marcadores, clave, '');
  };

  /** Con lo que se arrastra, dónde caería y cómo quedaría. */
  const [caida, setCaida] = useState<{ de: number; en?: Caida | null } | null>(null);
  const caidaEn = ({ clave, x0 }: Agarrado, x: number, y: number): Caida | null => {
    const caja = lista.current?.getBoundingClientRect();
    const filas = [...(lista.current?.querySelectorAll<HTMLElement>('[data-clave]') ?? [])];
    const fila = filas.findLast((f) => f.getBoundingClientRect().top <= y) ?? filas[0];
    if (!caja || !fila || x < caja.left || x > caja.right) return null;
    const { top, height } = fila.firstElementChild!.getBoundingClientRect();
    const alto = (y - top) / height;
    const parte = alto < 0.25 ? 'antes' : alto > 0.75 ? 'detras' : 'dentro';
    const i = ms.findIndex((m) => m.clave === clave);
    const en = Number(fila.dataset.clave);
    const nivel = ms[i]!.nivel + Math.round((x - x0) / PASO_DE_NIVEL);
    const queda = soltarMarcador(
      ms,
      i,
      ms.findIndex((m) => m.clave === en),
      parte,
      nivel,
    );
    return (
      queda && {
        en,
        parte,
        nivel: queda.marcadores[queda.i]!.nivel,
        marcadores: queda.marcadores,
      }
    );
  };
  const arrastre = usePointerDrag<Agarrado>({
    scrollContainer: () => lista.current?.closest<HTMLElement>('.overflow-auto') ?? null,
    onMove: ({ data, dxRaw, dyRaw, clientX, clientY }) => {
      if (caida || Math.hypot(dxRaw, dyRaw) >= 4)
        setCaida({ de: data.clave, en: caidaEn(data, clientX, clientY) });
    },
    onEnd: (data, e) => {
      setCaida(null);
      if (caida) poner(caidaEn(data, e.clientX, e.clientY)?.marcadores ?? null, data.clave, 'asa');
    },
    onCancel: () => setCaida(null),
  });
  /** Las flechas, en el asa, hacen lo que los botones de «Más». */
  const conLasFlechas = (e: KeyboardEvent, i: number) => {
    const hacia = e.key === 'ArrowUp' || e.key === 'ArrowLeft' ? -1 : 1;
    if (e.key === 'ArrowUp' || e.key === 'ArrowDown') mover(i, hacia, 'asa');
    else if (e.key === 'ArrowLeft' || e.key === 'ArrowRight')
      poner(sangrarMarcador(ms, i, hacia), ms[i]!.clave, 'asa');
    else return;
    e.preventDefault();
  };

  const conHijos = (i: number) => finDeRama(ms, i) > i + 1;
  const hayHijos = ms.some((_, i) => conHijos(i));

  return (
    <>
      {notas.length > 0 && (
        // El botón que lo ha pedido ya no está: el foco pasa a lo que se ha hallado.
        <div
          tabIndex={-1}
          ref={enfocar}
          class="text-text-muted sytue-focus-ring flex flex-col gap-1 rounded px-1 text-xs"
        >
          {notas.map((n) => (
            <p key={n} class="m-0">
              {n}
            </p>
          ))}
        </div>
      )}
      {hayHijos && (
        <PlegarTodo t={t} onTodo={(si) => setMs((b) => b.map((m) => ({ ...m, abierto: si })))} />
      )}
      <ul ref={lista} class="m-0 flex list-none flex-col gap-1 p-0">
        {losQueSeVen(ms, (i) => ms[i]!.abierto === true).map((i) => {
          const m = ms[i]!;
          const cae = caida?.en?.en === m.clave ? caida.en : null;
          return (
            <li
              key={m.clave}
              data-clave={m.clave}
              style={sangria(m.nivel)}
              class={cx('relative', caida?.de === m.clave && 'opacity-50')}
            >
              {/* Si al título no le quedan más que unas letras, lo demás pasa a la línea de abajo. */}
              <div
                class={cx(
                  'flex flex-wrap items-center gap-1 rounded',
                  cae?.parte === 'dentro' && 'shadow-[0_0_0_2px_var(--color-primary)]',
                )}
              >
                {hayHijos &&
                  (conHijos(i) ? (
                    <BotonDePlegar
                      t={t}
                      titulo={nombreDe(m, t)}
                      abierto={m.abierto === true}
                      onClick={() => cambiar(i, { abierto: !m.abierto })}
                    />
                  ) : (
                    <span class={HUECO_DE_PLEGAR} />
                  ))}
                <button
                  type="button"
                  data-que="asa"
                  title={t('pdf.outline.drag')}
                  aria-label={t('pdf.outline.drag')}
                  aria-keyshortcuts="ArrowUp ArrowDown ArrowLeft ArrowRight"
                  onKeyDown={(e) => conLasFlechas(e, i)}
                  onPointerDown={(e) =>
                    arrastre.iniciarArrastre(e, { clave: m.clave, x0: e.clientX })
                  }
                  onPointerMove={arrastre.onPointerMove}
                  onPointerUp={arrastre.onPointerUp}
                  onPointerCancel={arrastre.onPointerCancel}
                  onLostPointerCapture={arrastre.onLostPointerCapture}
                  class="text-text-muted hover:bg-bg-subtle sytue-focus-ring grid size-6 shrink-0 cursor-grab touch-none place-items-center rounded select-none active:cursor-grabbing"
                >
                  <Icon name="grip" size={14} />
                </button>
                <PuntoDeColor color={m.color} />
                <input
                  value={m.titulo}
                  title={m.titulo}
                  onInput={(e) => cambiar(i, { titulo: e.currentTarget.value })}
                  onKeyDown={(e) => {
                    if (!e.altKey || (e.key !== 'ArrowUp' && e.key !== 'ArrowDown')) return;
                    e.preventDefault();
                    mover(i, e.key === 'ArrowUp' ? -1 : 1, '');
                  }}
                  aria-keyshortcuts="Alt+ArrowUp Alt+ArrowDown"
                  placeholder={t('pdf.outline.titlePlaceholder')}
                  aria-label={t('pdf.outline.titlePlaceholder')}
                  class={cx(
                    CAMPO_DE_FILA,
                    'flex-1 basis-16',
                    m.negrita && 'font-semibold',
                    m.cursiva && 'italic',
                  )}
                />
                <div class="ml-auto flex shrink-0 items-center gap-1">
                  <CampoDePagina {...{ t, m, total }} onCambiar={(p) => cambiar(i, p)} />
                  <button
                    type="button"
                    data-que="quitar"
                    onClick={() => quitar(i)}
                    title={t('pdf.outline.remove')}
                    aria-label={t('pdf.outline.remove')}
                    class="text-danger-text hover:bg-bg-subtle sytue-focus-ring shrink-0 rounded px-1.5 py-1 text-xs"
                  >
                    ✕
                  </button>
                  <button
                    type="button"
                    aria-expanded={conMas === m.clave}
                    onClick={() => setConMas(conMas === m.clave ? null : m.clave)}
                    title={t('mobile.more')}
                    aria-label={t('mobile.more')}
                    class={BOTON_DE_FILA}
                  >
                    <Icon name="ellipsis" size={14} />
                  </button>
                </div>
              </div>
              {conMas === m.clave && (
                <MasDeUnMarcador
                  {...{ t, m, sitio }}
                  puede={{
                    subir: moverMarcador(ms, i, -1) !== null,
                    bajar: moverMarcador(ms, i, 1) !== null,
                    sacar: sangrarMarcador(ms, i, -1) !== null,
                    sangrar: sangrarMarcador(ms, i, 1) !== null,
                  }}
                  onCambiar={(p) => cambiar(i, p)}
                  onMover={(hacia, que) => mover(i, hacia, que)}
                  onSangrar={(cuanto, que) => poner(sangrarMarcador(ms, i, cuanto), m.clave, que)}
                />
              )}
              {cae && cae.parte !== 'dentro' && (
                <span
                  aria-hidden="true"
                  data-cae={cae.parte}
                  class={cx(
                    'bg-primary pointer-events-none absolute right-0 h-0.5',
                    cae.parte === 'antes' ? '-top-[3px]' : '-bottom-[3px]',
                  )}
                  style={{ insetInlineStart: sangria(cae.nivel).paddingInlineStart }}
                />
              )}
            </li>
          );
        })}
      </ul>

      <button type="button" onClick={anadir} class={BOTON_DEL_INDICE}>
        {t('pdf.outline.addHere', { n: String(paginaActual) })}
      </button>

      <div class="flex gap-1">
        <button
          type="button"
          aria-disabled={trabajando || undefined}
          onClick={() => {
            if (trabajando) return;
            void onAplicar(
              {
                op: 'indice',
                datos: loQueSeGuarda(ms, marcadores),
                sufijo: t('pdf.suffix.outline'),
              },
              t('pdf.saved.outline'),
            ).then((ok) => {
              if (ok) onCerrar();
            });
          }}
          class="bg-primary sytue-focus-ring rounded-control flex-1 px-2 py-1.5 text-xs font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] aria-disabled:opacity-40"
        >
          {t('pdf.outline.save')}
        </button>
        <button type="button" onClick={onCerrar} class={BOTON_DEL_INDICE}>
          {t('pdf.outline.cancel')}
        </button>
      </div>
      {/* Guardar deja copia: perder el índice que traía un documento ajeno no se
          recupera de otra forma. Decirlo antes, no después. */}
      <p class="text-text-subtle text-2xs px-1">{t('pdf.outline.savesCopy')}</p>
    </>
  );
}

/** La página es un número y se escribe: con cien entradas nadie quiere ir a cada una. */
function CampoDePagina({
  t,
  m,
  total,
  onCambiar,
}: {
  t: DocsT;
  m: Marcador;
  total: number;
  onCambiar: (parche: Partial<Marcador>) => void;
}) {
  const sin = m.web || m.pagina < 0;
  return (
    <input
      type="number"
      min={1}
      max={total}
      value={sin ? '' : m.pagina + 1}
      placeholder="–"
      title={m.web || (m.pagina < 0 && m.hace ? queEs({ tipo: m.hace }, t) : undefined)}
      onInput={(e) => {
        const n = Number(e.currentTarget.value);
        if (!e.currentTarget.value || !Number.isFinite(n)) return;
        const pagina = Math.min(Math.max(Math.trunc(n), 1), total) - 1;
        if (pagina === m.pagina && !m.web) return;
        // La altura era de la página de antes, y ya no va a donde iba.
        onCambiar({
          pagina,
          altura: undefined,
          web: undefined,
          hace: undefined,
        });
      }}
      aria-label={t('pdf.outline.pageLabel')}
      class={cx(CAMPO_DE_FILA, 'w-12 shrink-0 px-1 tabular-nums')}
    />
  );
}

function MasDeUnMarcador({
  t,
  m,
  puede,
  sitio,
  onCambiar,
  onMover,
  onSangrar,
}: {
  t: DocsT;
  m: Marcador;
  puede: Record<'subir' | 'bajar' | 'sacar' | 'sangrar', boolean>;
  sitio: () => SitioDeDestino;
  onCambiar: (parche: Partial<Marcador>) => void;
  onMover: (hacia: -1 | 1, que: string) => void;
  onSangrar: (cuanto: -1 | 1, que: string) => void;
}) {
  const tc = createTranslate(documentLocale());
  const mandos = [
    ['subir', '↑', `${t('common.moveUp')} (Alt+↑)`, () => onMover(-1, 'subir')],
    ['bajar', '↓', `${t('common.moveDown')} (Alt+↓)`, () => onMover(1, 'bajar')],
    ['sacar', '⇤', t('pdf.outline.outdent'), () => onSangrar(-1, 'sacar')],
    ['sangrar', '⇥', t('pdf.outline.indent'), () => onSangrar(1, 'sangrar')],
  ] as const;
  return (
    <div class="border-border my-1 flex flex-col gap-2 rounded border p-1.5">
      <div class="flex flex-wrap items-center gap-0.5">
        {mandos.map(([que, signo, rotulo, hacer]) => (
          <button
            key={que}
            type="button"
            data-que={que}
            disabled={!puede[que]}
            onClick={hacer}
            title={rotulo}
            aria-label={rotulo.replace(/ \(.*/, '')}
            class={BOTON_DE_FILA}
          >
            {signo}
          </button>
        ))}
        <IconButton
          size="sm"
          label={t('format.bold')}
          pressed={m.negrita === true}
          onClick={() => onCambiar({ negrita: !m.negrita })}
        >
          <Icon name="bold" size={14} />
        </IconButton>
        <IconButton
          size="sm"
          label={t('format.italic')}
          pressed={m.cursiva === true}
          onClick={() => onCambiar({ cursiva: !m.cursiva })}
        >
          <Icon name="italic" size={14} />
        </IconButton>
      </div>
      {/* Trae sus propios blancos: el suelo de 44 separaría los círculos. */}
      <div data-sin-tactil>
        <SelectorDeColor
          tamano="sm"
          aria-label={t('palette.colorLabel')}
          colores={[
            { valor: '', nombre: t('pdf.outline.noColor') },
            ...PALETA_DE_USUARIO.map((c) => ({
              valor: c.valor,
              nombre: tc(claveDeColorDeUsuario(c.id)),
            })),
          ]}
          valor={tonoDeUsuario(m.color)?.valor ?? ''}
          onChange={(v) => onCambiar({ color: v || undefined })}
        />
      </div>
      <input
        type="url"
        value={m.web ?? ''}
        onInput={(e) => onCambiar({ web: e.currentTarget.value || undefined })}
        placeholder={t('pdf.outline.web')}
        aria-label={t('pdf.outline.web')}
        class={CAMPO_DE_FILA}
      />
      <button
        type="button"
        onClick={() => onCambiar({ ...sitio(), web: undefined, hace: undefined })}
        class={BOTON_DEL_INDICE}
      >
        {t('pdf.dest.move')}
      </button>
    </div>
  );
}
