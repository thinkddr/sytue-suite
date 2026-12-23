/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El panel «Imprenta»: para qué papel, lo que puede salir mal y dónde está, y la copia que se le
 * manda. Solo lee; la copia deja el documento como estaba.
 */
import { Button, cx, Icon, Spinner, useUltimo } from '@sytue/ui';
import { useCallback, useEffect, useId, useLayoutEffect, useRef, useState } from 'preact/hooks';
import type { DocsKey, DocsT } from '../i18n';
import { leerBase64 } from '../lib/base64';
import type { Contenido } from './api';
import {
  CAMPO,
  Casilla,
  DialogoDePaginas,
  Etiquetado,
  useAplicarYCerrar,
  usePaso,
} from './camposDeDialogo';
import { mensajeDeError } from './errores';
import type { FuentePdf } from './fuente';
import {
  claveDeProblema,
  CONDICIONES,
  DE_PROCESO,
  detalleDe,
  LIMITES,
  type InformeDeImprenta,
  type OpcionesDeImprenta,
  type ProblemaDeImprenta,
  type SitioDeImprenta,
} from './imprenta';
import type { Aplicar } from './Paneles';
import { useNombreDePagina } from './rotulos';
import { leerTintas } from './tintas';
import { MandosDeTintas } from './TintasEnPagina';
import { useVista } from './vista';
import { crearTintas, SIN_TINTAS, useTintas, type TintasALaVista } from './vistaEnTintas';

/** Lo que saldrá mal, primero. */
const NIVELES: readonly {
  id: ProblemaDeImprenta['nivel'];
  clave: DocsKey;
  icono: 'close' | 'warning' | 'info';
  color: string;
}[] = [
  { id: 'error', clave: 'pdf.press.bad', icono: 'close', color: 'text-danger-text' },
  { id: 'aviso', clave: 'pdf.press.risk', icono: 'warning', color: 'text-warning-text' },
  { id: 'nota', clave: 'pdf.press.know', icono: 'info', color: 'text-text-muted' },
];
const FILA = 'flex min-h-7 items-start gap-2 py-1 text-xs pointer-coarse:min-h-[max(44px,2.75rem)]';
/** El papel del propio documento, y el de un perfil que se trae. */
const SUYO = 'suyo';
const OTRO = 'otro';

interface Props {
  fuente: FuentePdf;
  clave: string;
  contenido: Contenido;
  /** Enseña ese sitio en su página; sin nada, deja de señalarlo. */
  onVer: (sitio: SitioDeImprenta | null) => void;
  /** La página que se mira, y que se va a ver como saldrá impresa: hace falta la hoja, sin
   * nada a medio hacer encima. */
  pagina: number;
  onVerEnTintas: () => void;
  onAplicar: Aplicar;
  trabajando: boolean;
  locale: string;
  t: DocsT;
}

function useInforme({ fuente, clave, contenido, t }: Props, opciones: OpcionesDeImprenta) {
  const [estado, setEstado] = useState<{
    informe: InformeDeImprenta | null;
    leyendo: boolean;
    fallo: string;
  }>({ informe: null, leyendo: true, fallo: '' });
  const [intento, setIntento] = useState(0);
  const conT = useUltimo(t);
  useEffect(() => {
    let vale = true;
    setEstado((e) => ({ ...e, leyendo: true, fallo: '' }));
    fuente.comprobarImprenta(opciones, clave || undefined).then(
      (informe) => {
        if (vale) setEstado({ informe, leyendo: false, fallo: '' });
      },
      (e: unknown) => {
        if (!vale) return;
        const fallo = mensajeDeError(e, conT.current, 'pdf.error.open');
        setEstado({ informe: null, leyendo: false, fallo });
      },
    );
    return () => {
      vale = false;
    };
  }, [fuente, clave, contenido, opciones, intento, conT]);
  return { ...estado, otraVez: () => setIntento((n) => n + 1) };
}

export function PanelDeImprenta(p: Props) {
  const { t, locale } = p;
  const [opciones, setOpciones] = useState<OpcionesDeImprenta>({});
  const [perfil, setPerfil] = useState<File | null>(null);
  const [copiando, setCopiando] = useState(false);
  const [elegido, setElegido] = useState<SitioDeImprenta | null>(null);
  const { informe, leyendo, fallo, otraVez } = useInforme(p, opciones);
  const [sueltas] = useState(crearTintas);
  const tintas = useVista()?.tintas ?? sueltas;
  const enTintas = useTintas(tintas, (e) => e.puesta);

  // Lo señalado es de este informe y de este panel. Se quita antes de pintar el siguiente: después,
  // borraría lo que ya se haya elegido en él.
  const ver = useUltimo(p.onVer);
  const dejarDeSenalar = useCallback(() => ver.current(null), [ver]);
  useLayoutEffect(() => dejarDeSenalar, [informe, dejarDeSenalar]);

  const numero = new Intl.NumberFormat(locale, { maximumFractionDigits: 1 });
  const suya = informe?.condicion;
  const papel = perfil ? OTRO : (opciones.condicion ?? (suya ? SUYO : CONDICIONES[0]![0]));
  const deSerie = CONDICIONES.find(([id]) => id === papel);
  const nombreDelPapel = deSerie
    ? t(deSerie[1])
    : (perfil?.name ?? t('pdf.press.paper.own', { name: suya ?? '' }));
  const niveles = NIVELES.map((nivel) => ({
    ...nivel,
    problemas: (informe?.problemas ?? []).filter((x) => x.nivel === nivel.id),
  })).filter((nivel) => nivel.problemas.length > 0);
  const malos = niveles.filter((nivel) => nivel.id !== 'nota');
  return (
    <div class="flex flex-col gap-3">
      <p class="text-text-muted text-xs">{t('pdf.press.help')}</p>
      <ElegirPapel
        t={t}
        papel={papel}
        suyo={suya && t('pdf.press.paper.own', { name: suya })}
        perfil={perfil?.name}
        onPapel={(condicion, otro) => {
          setPerfil(otro ?? null);
          setOpciones({ ...opciones, condicion });
        }}
      />
      <VerEnTintas
        {...p}
        tintas={tintas}
        opciones={opciones}
        onTope={(tinta) => setOpciones({ ...opciones, tinta })}
        perfil={perfil}
        papel={nombreDelPapel}
      />
      {informe && (
        <details class="text-xs">
          <summary class="sytue-focus-ring text-text min-h-[24px] cursor-pointer rounded pointer-coarse:min-h-[max(44px,2.75rem)]">
            {t('settings.aside')}
          </summary>
          <div class="flex flex-col gap-2 pt-1">
            {LIMITES.map(({ id, clave, min, max, paso }) => (
              <Etiquetado key={id} rotulo={t(clave)}>
                <input
                  type="number"
                  min={min}
                  max={max}
                  step={paso}
                  value={opciones[id] ?? informe.limites[id]}
                  onChange={(e) => {
                    const campo = e.currentTarget;
                    if (!campo.reportValidity()) return;
                    const n = campo.value === '' ? undefined : campo.valueAsNumber;
                    setOpciones({ ...opciones, [id]: n });
                  }}
                  class={CAMPO}
                />
              </Etiquetado>
            ))}
          </div>
        </details>
      )}

      <div role="status" class="text-text flex items-center gap-2 text-xs font-medium">
        {leyendo && (
          <>
            <Spinner size={14} />
            {t('pdf.working')}
          </>
        )}
        {!leyendo &&
          informe &&
          (malos.length === 0
            ? t('pdf.press.ok')
            : malos.map((x) => `${t(x.clave)}: ${x.problemas.length}`).join(' · '))}
      </div>
      {fallo !== '' && (
        <div role="alert" class="text-danger-text flex flex-col items-start gap-2 text-xs">
          {fallo}
          <Button size="xs" variant="secondary" onClick={otraVez}>
            {t('pdf.retry')}
          </Button>
        </div>
      )}

      {informe && (
        <div class="flex flex-col gap-3" aria-busy={leyendo}>
          {niveles.map((nivel) => (
            <section key={nivel.id}>
              <h3 class={cx('flex items-center gap-1.5 text-xs font-semibold', nivel.color)}>
                <Icon name={nivel.icono} size={14} class="shrink-0" />
                {t(nivel.clave)}
              </h3>
              <ul class="divide-border flex flex-col divide-y">
                {nivel.problemas.map((x) => (
                  <li key={x.codigo}>
                    <Problema
                      x={x}
                      elegido={elegido}
                      onElegir={(s) => {
                        setElegido(s);
                        p.onVer(s);
                      }}
                      locale={locale}
                      t={t}
                    />
                  </li>
                ))}
              </ul>
            </section>
          ))}
          {!enTintas && !!informe.tintas?.length && (
            <section class="flex flex-col gap-1">
              <h3 class="text-text text-xs font-semibold">{t('pdf.press.inks')}</h3>
              <ul class="text-text flex flex-col gap-1 text-xs">
                {informe.tintas.map((x) => (
                  <li key={x.nombre} class="flex items-center gap-2">
                    <span
                      class="border-border h-3 w-3 shrink-0 rounded-sm border"
                      style={{ background: x.color ?? DE_PROCESO[x.nombre]?.[1] }}
                      aria-hidden="true"
                    />
                    <span class="min-w-0 break-words">
                      {DE_PROCESO[x.nombre] ? t(DE_PROCESO[x.nombre]![0]) : x.nombre}
                    </span>
                  </li>
                ))}
              </ul>
            </section>
          )}
          <p class="text-text-muted text-xs">
            {t('common.size')}: {numero.format(informe.ancho)} × {numero.format(informe.alto)} mm
            {informe.declara && ` · ${informe.declara}`}
          </p>
        </div>
      )}
      <div class="border-border sticky -bottom-2 -mx-2 -mb-2 border-t bg-[var(--sytue-menu-surface)] p-2">
        <Button size="sm" class="w-full" onClick={() => setCopiando(true)}>
          {t('pdf.press.copy')}
        </Button>
      </div>
      {copiando && (
        <CopiaParaImprenta
          copia={{
            titulo: p.contenido.huella.Titulo ?? '',
            papel: nombreDelPapel,
            condicion: opciones.condicion,
            perfil,
          }}
          onAplicar={p.onAplicar}
          onCerrar={() => setCopiando(false)}
          trabajando={p.trabajando}
          t={t}
        />
      )}
    </div>
  );
}

/** Ver las páginas como saldrán impresas, en el papel elegido. */
function VerEnTintas({
  tintas,
  opciones: { condicion, tinta },
  onTope,
  perfil,
  papel,
  fuente,
  clave,
  contenido,
  pagina,
  onVerEnTintas,
  locale,
  t,
}: Props & {
  tintas: TintasALaVista;
  opciones: OpcionesDeImprenta;
  onTope: (n: number | undefined) => void;
  perfil: File | null;
  papel: string;
}) {
  const puesta = useTintas(tintas, (e) => e.puesta);
  const [sobreimpresion, setSobreimpresion] = useState(true);
  const [intento, setIntento] = useState(0);
  useEffect(() => {
    if (!puesta) return;
    const icc = perfil ? leerBase64(perfil) : undefined;
    // Si no se deja leer, lo dice cada página al pedirla.
    icc?.catch(() => undefined);
    tintas.poner({
      pedir: async (cual, escala) =>
        leerTintas(
          await fuente.tintas(
            {
              pagina: cual,
              escala,
              condicion,
              perfil: await icc,
              anotaciones: 'sin-comentarios',
              sobreimpresion: sobreimpresion ? undefined : '0',
            },
            clave || undefined,
          ),
        ),
    });
  }, [puesta, tintas, fuente, clave, contenido, condicion, perfil, sobreimpresion, intento]);
  useEffect(() => tintas.poner({ papel, tope: tinta }), [tintas, papel, tinta, puesta]);
  useEffect(() => () => tintas.poner(SIN_TINTAS), [tintas]);
  return (
    <section class="flex flex-col gap-2">
      <Casilla
        valor={puesta}
        onValor={(v) => {
          if (v) onVerEnTintas();
          tintas.poner(v ? { puesta: true } : SIN_TINTAS);
        }}
        rotulo={t('pdf.press.view')}
      />
      {puesta && (
        <MandosDeTintas
          tintas={tintas}
          pagina={pagina}
          onReintentar={() => setIntento((n) => n + 1)}
          sobreimpresion={sobreimpresion}
          onSobreimpresion={setSobreimpresion}
          onTope={onTope}
          locale={locale}
          t={t}
        />
      )}
    </section>
  );
}

function Problema({
  x,
  elegido,
  onElegir,
  locale,
  t,
}: {
  x: ProblemaDeImprenta;
  elegido: SitioDeImprenta | null;
  onElegir: (s: SitioDeImprenta) => void;
  locale: string;
  t: DocsT;
}) {
  const nombre = useNombreDePagina();
  const sitios = x.sitios ?? [];
  const enPagina = sitios.filter((s) => s.pagina >= 0);
  const deTodo = sitios.filter((s) => s.pagina < 0 && s.detalle);
  const dice = (
    <span class="text-text min-w-0 flex-1 break-words">
      {t(claveDeProblema(x.codigo))}
      {deTodo.length > 0 && ` (${deTodo.map((s) => s.detalle).join(', ')})`}
    </span>
  );
  if (enPagina.length === 0) return <div class={FILA}>{dice}</div>;
  return (
    <details>
      <summary class={cx(FILA, 'sytue-focus-ring-inner cursor-pointer list-none rounded')}>
        {dice}
        <span class="text-text-muted shrink-0 tabular-nums">{x.veces}</span>
        <Icon name="chevronDown" size={14} class="text-text-muted mt-0.5 shrink-0" />
      </summary>
      <ul class="flex flex-col pb-1 pl-5">
        {enPagina.map((s, i) => (
          <li key={i}>
            <button
              type="button"
              aria-pressed={s === elegido}
              onClick={() => onElegir(s)}
              class={cx(
                'sytue-focus-ring-inner text-text min-h-[24px] w-full rounded px-1.5 text-left text-xs pointer-coarse:min-h-[max(44px,2.75rem)]',
                s === elegido ? 'bg-selected' : 'hover:bg-bg-subtle',
              )}
            >
              {[t('pdf.page.n', { n: nombre(s.pagina + 1) }), detalleDe(x.codigo, s, t, locale)]
                .filter(Boolean)
                .join(' · ')}
            </button>
          </li>
        ))}
      </ul>
    </details>
  );
}

/** Para qué papel. */
function ElegirPapel(p: {
  /** El `id` de `CONDICIONES`, `SUYO` u `OTRO`. */
  papel: string;
  /** Cómo se llama el del documento, si lo dice. */
  suyo: string | undefined;
  /** El fichero del perfil que se ha traído. */
  perfil: string | undefined;
  onPapel: (condicion: string | undefined, perfil?: File) => void;
  t: DocsT;
}) {
  const { t, papel, suyo } = p;
  const fichero = useRef<HTMLInputElement>(null);
  return (
    <>
      <Etiquetado rotulo={t('pdf.poster.paper')}>
        <select
          value={papel}
          onChange={(e) => {
            const id = e.currentTarget.value;
            if (id === OTRO) {
              e.currentTarget.value = papel;
              fichero.current?.click();
              return;
            }
            p.onPapel(id === SUYO ? undefined : id);
          }}
          class={CAMPO}
        >
          {suyo && <option value={SUYO}>{suyo}</option>}
          {CONDICIONES.map(([id, clave]) => (
            <option key={id} value={id}>
              {t(clave)}
            </option>
          ))}
          <option value={OTRO}>{p.perfil ?? t('pdf.press.paper.profile')}</option>
        </select>
      </Etiquetado>
      <input
        ref={fichero}
        type="file"
        accept=".icc,.icm"
        hidden
        aria-label={t('pdf.press.paper.profile')}
        onChange={(e) => {
          const f = e.currentTarget.files?.[0];
          e.currentTarget.value = '';
          if (f) p.onPapel(undefined, f);
        }}
      />
    </>
  );
}

/** El diálogo de la copia. Sin `copia` es el de un paso de una acción, que también dice el papel. */
export function CopiaParaImprenta(p: {
  copia?: {
    titulo: string;
    /** Cómo se llama en el panel. */
    papel: string;
    condicion: string | undefined;
    perfil: File | null;
  };
  onAplicar: Aplicar;
  onCerrar: () => void;
  trabajando: boolean;
  t: DocsT;
}) {
  const { t, copia } = p;
  const id = useId();
  const paso = usePaso();
  const suyos = paso?.campos ?? {};
  const [papel, setPapel] = useState<{
    condicion?: string | undefined;
    /** Guardado, en base64. */
    perfil?: File | string | undefined | null;
  }>(copia ?? suyos);
  const [titulo, setTitulo] = useState(copia?.titulo ?? '');
  // Como está el documento: lo que hace falta de más lo dice la imprenta.
  const [sangre, setSangre] = useState(suyos.sangre ?? '0');
  const [marcas, setMarcas] = useState(suyos.marcas === '1');
  const [comentarios, setComentarios] = useState(suyos.sangre !== undefined && !suyos.anotaciones);
  const { fallo, aplicar } = useAplicarYCerrar(t, p.onAplicar, p.onCerrar);
  const enviar = async () => {
    const { condicion, perfil } = papel;
    const campos = {
      ...(perfil && { perfil: typeof perfil === 'string' ? perfil : await leerBase64(perfil) }),
      // Sin decirla, la que declare el documento.
      ...(condicion && { condicion }),
      // En una acción, cada documento lleva el suyo.
      ...(copia && { titulo: titulo.trim() }),
      sangre,
      ...(marcas ? { marcas: '1' } : {}),
      // Las notas de revisión no se imprimen si no se pide.
      ...(comentarios ? {} : { anotaciones: 'sin-comentarios' }),
    };
    await aplicar({ op: 'imprenta', campos, sufijo: t('pdf.suffix.press') });
  };
  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.press.copy.title')}
      size="sm"
      fallo={fallo}
      apagado={p.trabajando}
      {...(copia && { aplicar: t('pdf.press.copy.run') })}
      onEnviar={() => void enviar()}
      onCerrar={p.onCerrar}
    >
      <p class="text-text-muted text-xs">{t('pdf.press.copy.help')}</p>
      {paso?.guardar && <p class="text-text-muted text-xs">{t('pdf.actions.step.note')}</p>}
      {copia ? (
        <>
          <p class="text-text min-w-0 text-xs break-words">
            {t('pdf.poster.paper')}: {copia.papel}
          </p>
          <div class="flex flex-col gap-1">
            <Etiquetado rotulo={t('pdf.meta.field.title')}>
              <input
                value={titulo}
                maxLength={500}
                aria-describedby={`${id}-titulo`}
                onInput={(e) => setTitulo(e.currentTarget.value)}
                class={CAMPO}
              />
            </Etiquetado>
            <p id={`${id}-titulo`} class="text-text-muted text-2xs">
              {t('pdf.press.copy.titleHelp')}
            </p>
          </div>
        </>
      ) : (
        <ElegirPapel
          t={t}
          papel={papel.perfil ? OTRO : (papel.condicion ?? SUYO)}
          suyo={t('pdf.press.paper.each')}
          perfil={papel.perfil instanceof File ? papel.perfil.name : undefined}
          onPapel={(condicion, perfil) => setPapel({ condicion, perfil })}
        />
      )}
      <div class="flex flex-col gap-1">
        <Etiquetado rotulo={t('pdf.press.bleed')}>
          <input
            type="number"
            required
            min={0}
            max={50}
            step={0.5}
            value={sangre}
            aria-describedby={`${id}-sangre`}
            onInput={(e) => setSangre(e.currentTarget.value)}
            class={CAMPO}
          />
        </Etiquetado>
        <p id={`${id}-sangre`} class="text-text-muted text-2xs">
          {t('pdf.press.copy.bleedHelp')}
        </p>
      </div>
      <Casilla valor={marcas} onValor={setMarcas} rotulo={t('pdf.press.copy.marks')} />
      <Casilla valor={comentarios} onValor={setComentarios} rotulo={t('pdf.press.copy.comments')} />
    </DialogoDePaginas>
  );
}
