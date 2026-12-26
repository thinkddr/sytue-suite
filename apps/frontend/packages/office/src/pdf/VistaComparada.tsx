/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dos documentos uno al lado del otro, a toda la ventana: las páginas con lo que cambia marcado,
 * la lista de cambios y, en «Visual», lo que cambia a la vista. Los documentos no se tocan: lo único
 * que se guarda, si se pide, es una copia con los cambios comentados.
 */
import {
  cx,
  enCampoDeTexto,
  FOCUSABLE,
  Icon,
  IconButton,
  SegmentedControl,
  useMobileBack,
  useUltimo,
} from '@sytue/ui';
import { createPortal } from 'preact';
import { useEffect, useId, useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { accionDeTecla } from './atajos';
import { CambiosComparados } from './CambiosComparados';
import {
  cotejar,
  enUnaFrase,
  LADOS,
  type Clase,
  type ComparacionLado,
  type Lado,
} from './comparado';
import { CompararVisual } from './CompararVisual';
import { useFuentePdf, type Comparador, type HojasDe } from './fuente';
import { GuardarLosCambios } from './GuardarLosCambios';
import { PaginasComparadas, type Destino, type DocumentoComparado } from './PaginasComparadas';
import { rotuloConNumero, rotulosQueDicen } from './rotulos';

/** Lo que ha salido de comparar el documento abierto con otro, o con lo que se firmó. */
export interface Comparado {
  con: Comparador;
  /** El otro: su ruta o, si es del equipo, su nombre. */
  nombre: string;
  /** Es el abierto, como estaba al firmarlo: va el primero, y no se cambian de sitio. */
  firmado?: boolean;
  otro: HojasDe;
  resultado: ComparacionLado;
}

/** Lo que mide la página respecto a su columna, a cada pulsación. */
const AUMENTOS = [0.5, 0.75, 1, 1.25, 1.5, 2, 3, 4];
const [MENOR, MAYOR] = [AUMENTOS[0]!, AUMENTOS.at(-1)!];

const ultimoTramo = (ruta: string) => ruta.slice(ruta.lastIndexOf('/') + 1);

export function VistaComparada({
  comparado,
  ruta,
  contenido,
  dibujar,
  onSalir,
  locale,
  t,
}: {
  comparado: Comparado;
  /** La del documento abierto. */
  ruta: string;
  contenido: HojasDe;
  dibujar: DocumentoComparado['dibujar'];
  onSalir: () => void;
  locale: string;
  t: DocsT;
}) {
  const { con, otro, firmado = false, resultado } = comparado;
  const fuente = useFuentePdf(ruta);
  const titulo = t(firmado ? 'pdf.compare.sinceSigned' : 'pdf.dialog.comparar.title');
  const [alReves, setAlReves] = useState(false);
  const abierto: Lado = alReves || firmado ? 'b' : 'a';
  const [modo, setModo] = useState<'texto' | 'visual'>('texto');
  const [ocultas, setOcultas] = useState<ReadonlySet<Clase>>(new Set());
  const [aumento, setAumento] = useState(1);
  const [lado, setLado] = useState<Lado>('b');
  const [una, setUna] = useState(false);
  const [conLista, setConLista] = useState(false);
  const cotejo = useMemo(() => cotejar(resultado, alReves), [resultado, alReves]);
  const { cambios } = cotejo;
  const [actual, setActual] = useState(cambios.length > 0 ? 0 : -1);
  const [destino, setDestino] = useState<Destino | null>(cambios.length > 0 ? { cual: 0 } : null);
  // Comparar los píxeles tarda: se hace la primera vez que se mira, y se queda hecho.
  const [conVisual, setConVisual] = useState(false);
  const raiz = useRef<HTMLDivElement>(null);
  const idLista = useId();

  const visibles = useMemo(
    () => cambios.flatMap((c, i) => (ocultas.has(c.filtro) ? [] : [i])),
    [cambios, ocultas],
  );
  const puesto = visibles.indexOf(actual);
  const ir = (cual: number, a?: Lado) => {
    setActual(cual);
    setDestino({ cual, lado: a });
    setConLista(false);
  };
  const mover = (paso: 1 | -1) => {
    const n = visibles.length;
    if (n > 0) ir(visibles[(Math.max(puesto, 0) + paso + n) % n]!);
  };
  const filtrar = (o: ReadonlySet<Clase>) => {
    setOcultas(o);
    const quedan = cambios.flatMap((c, i) => (o.has(c.filtro) ? [] : [i]));
    // El que se estaba mirando o, si ya no se ve, el siguiente.
    setActual(quedan.find((i) => i >= actual) ?? quedan.at(-1) ?? -1);
  };
  const acercar = (nuevo: number) => setAumento(Math.min(MAYOR, Math.max(MENOR, nuevo)));
  const verVisual = () => {
    setModo('visual');
    setConVisual(true);
  };

  const documentos = useMemo((): Record<Lado, DocumentoComparado> => {
    const de = (c: HojasDe, dibujar: DocumentoComparado['dibujar'], l: Lado) => {
      const rotulos = rotulosQueDicen(c.rotulos);
      return {
        paginas: c.paginas,
        dibujar,
        nombre: (n: number) => rotuloConNumero(rotulos, n),
        sinTexto: (l === 'a' ? cotejo.sin_texto_a : cotejo.sin_texto_b) ?? [],
      };
    };
    return abierto === 'b'
      ? { a: de(otro, con.render, 'a'), b: de(contenido, dibujar, 'b') }
      : { a: de(contenido, dibujar, 'a'), b: de(otro, con.render, 'b') };
  }, [abierto, otro, con, contenido, dibujar, cotejo]);
  const nombres = useMemo(() => ({ a: documentos.a.nombre, b: documentos.b.nombre }), [documentos]);
  const [suyo, elOtro] = [ultimoTramo(ruta), ultimoTramo(comparado.nombre)];
  // Dos versiones suelen llamarse igual: lo que las distingue es dónde están.
  const [este, ese] = suyo === elOtro ? [ruta, comparado.nombre] : [suyo, elOtro];
  const seLlama = abierto === 'b' ? { a: ese, b: este } : { a: este, b: ese };

  /* --- Como un diálogo: el foco no sale, y al cerrar vuelve a donde estaba --- */

  const salir = useUltimo(onSalir);
  useMobileBack(true, onSalir);
  useMobileBack(conLista, () => setConLista(false), { anchoMaximo: '64rem' });
  useLayoutEffect(() => {
    const previo = document.activeElement as HTMLElement | null;
    raiz.current?.focus();
    return () => {
      con.soltar();
      if (previo?.isConnected) previo.focus();
    };
  }, [con]);

  const alPulsar = (e: KeyboardEvent) => {
    // Los atajos del visor son del documento de debajo, que no se ve.
    e.stopPropagation();
    if (e.key === 'Tab') {
      const mandos = [...raiz.current!.querySelectorAll<HTMLElement>(FOCUSABLE)].filter(
        (x) => x.offsetParent !== null || x.getClientRects().length > 0,
      );
      const [primero, ultimo] = [mandos[0], mandos.at(-1)];
      const activo = document.activeElement;
      if (e.shiftKey ? activo === primero || activo === raiz.current : activo === ultimo) {
        e.preventDefault();
        (e.shiftKey ? ultimo : primero)?.focus();
      }
      return;
    }
    const accion = accionDeTecla(e, enCampoDeTexto(e.target));
    if (accion === 'soltar') {
      if (conLista) setConLista(false);
      else salir.current();
    } else if (modo !== 'texto') return;
    else if (accion === 'hallazgoSiguiente') mover(1);
    else if (accion === 'hallazgoAnterior') mover(-1);
    else if (accion === 'acercar') acercar(AUMENTOS.find((x) => x > aumento) ?? MAYOR);
    else if (accion === 'alejar') acercar(AUMENTOS.findLast((x) => x < aumento) ?? MENOR);
    else if (accion === 'ancho') acercar(1);
    else return;
    e.preventDefault();
  };

  // Al apagarse el mando que lo tenía, el foco se queda en el documento; las teclas siguen siendo
  // de aquí.
  const pulsada = useUltimo(alPulsar);
  useEffect(() => {
    const sinFoco = (e: KeyboardEvent) => {
      if (e.target === document.body) pulsada.current(e);
    };
    document.addEventListener('keydown', sinFoco, true);
    return () => document.removeEventListener('keydown', sinFoco, true);
  }, [pulsada]);

  const porCiento = new Intl.NumberFormat(locale, { style: 'percent' }).format(aumento);
  const cuenta =
    puesto >= 0
      ? t('pdf.compare.nth', { n: puesto + 1, total: visibles.length })
      : t('pdf.compare.none');
  const frase = puesto >= 0 ? enUnaFrase(cambios[actual]!, t) : '';
  const escaneadas = (cotejo.sin_texto_a?.length ?? 0) + (cotejo.sin_texto_b?.length ?? 0);
  const nada = visibles.length === 0;
  const mandos = (sentido: 1 | -1) => (
    <IconButton
      label={t(sentido > 0 ? 'pdf.compare.next' : 'pdf.compare.previous')}
      showTitle
      disabled={nada}
      aria-keyshortcuts={sentido > 0 ? 'F3' : 'Shift+F3'}
      onClick={() => mover(sentido)}
    >
      <Icon name={sentido > 0 ? 'chevronRight' : 'chevronLeft'} size={16} />
    </IconButton>
  );
  const intercambiar = !firmado && (
    <IconButton
      label={t('pdf.compare.swap')}
      showTitle
      onClick={() => {
        setAlReves(!alReves);
        setLado(lado === 'a' ? 'b' : 'a');
      }}
    >
      <Icon name="swap" size={16} class="rotate-90" />
    </IconButton>
  );

  return createPortal(
    // eslint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- las teclas del diálogo entero
    <div
      ref={raiz}
      role="dialog"
      aria-modal="true"
      aria-label={titulo}
      tabIndex={-1}
      data-suelo-tactil
      class="sytue-safe-fullscreen bg-surface text-text fixed inset-0 flex flex-col outline-none"
      style={{ zIndex: 'var(--z-modal)' }}
      onKeyDown={alPulsar}
    >
      <p class="sr-only" role="status">
        {modo === 'texto' && `${cuenta}. ${frase}`}
      </p>
      <div class="border-border flex flex-wrap items-center gap-x-4 gap-y-1 border-b px-3 py-1.5">
        <SegmentedControl
          aria-label={t('pdf.dialog.comparar.modo.aria')}
          valor={modo}
          onChange={(m) => (m === 'visual' ? verVisual() : setModo(m))}
          opciones={[
            { valor: 'texto', rotulo: t('pdf.dialog.comparar.modo.texto') },
            { valor: 'visual', rotulo: t('pdf.dialog.comparar.modo.visual') },
          ]}
        />
        {modo === 'texto' && (
          <>
            <div class="flex items-center gap-1 max-lg:hidden">
              {mandos(-1)}
              <span class="min-w-32 text-center text-sm tabular-nums">{cuenta}</span>
              {mandos(1)}
            </div>
            <div class="ml-auto flex items-center gap-1 max-sm:hidden">
              <IconButton
                label={t('pdf.zoom.out')}
                showTitle
                disabled={aumento <= MENOR}
                onClick={() => acercar(AUMENTOS.findLast((x) => x < aumento) ?? MENOR)}
              >
                <Icon name="minus" size={16} />
              </IconButton>
              <button
                type="button"
                aria-label={`${porCiento} · ${t('pdf.zoom.width')}`}
                title={t('pdf.zoom.width')}
                onClick={() => acercar(1)}
                class="sytue-focus-ring rounded-control hover:bg-bg-subtle min-h-[24px] min-w-14 text-sm tabular-nums"
              >
                {porCiento}
              </button>
              <IconButton
                label={t('pdf.zoom.in')}
                showTitle
                disabled={aumento >= MAYOR}
                onClick={() => acercar(AUMENTOS.find((x) => x > aumento) ?? MAYOR)}
              >
                <Icon name="plus" size={16} />
              </IconButton>
            </div>
          </>
        )}
        <div
          class={cx('flex items-center gap-1', modo === 'visual' ? 'ml-auto' : 'max-sm:ml-auto')}
        >
          {modo === 'texto' && (
            <span class="lg:hidden">
              <IconButton
                label={t('pdf.compare.list')}
                aria-expanded={conLista}
                aria-controls={idLista}
                onClick={() => setConLista(!conLista)}
              >
                <Icon name="list" size={18} />
              </IconButton>
            </span>
          )}
          <IconButton label={t('pdf.close')} onClick={onSalir}>
            <Icon name="close" size={18} />
          </IconButton>
        </div>
      </div>

      <div class={cx('relative flex min-h-0 flex-1', modo !== 'texto' && 'hidden')}>
        <div class="flex min-w-0 flex-1 flex-col">
          <div class="border-border flex items-center gap-2 border-b px-3 py-1">
            {una ? (
              <>
                <div class="min-w-0 flex-1">
                  <SegmentedControl
                    aria-label={t('pdf.compare.which')}
                    rejilla={2}
                    valor={lado}
                    onChange={setLado}
                    opciones={LADOS.map((l) => ({ valor: l, rotulo: seLlama[l] }))}
                  />
                </div>
                {intercambiar}
              </>
            ) : (
              <>
                <NombreDelDocumento nombre={seLlama.a} />
                {intercambiar}
                <NombreDelDocumento nombre={seLlama.b} />
              </>
            )}
          </div>
          <div class="text-xs empty:hidden">
            {cambios.length === 0 && escaneadas === 0 && !cotejo.leidas && (
              <p class="bg-success-bg text-success-text px-3 py-1.5">
                {t(cotejo.iguales ? 'pdf.compare.same' : 'pdf.dialog.comparar.same')}
              </p>
            )}
            {!!cotejo.sin_dibujos && (
              <p class="bg-info-bg text-info-text px-3 py-1.5">
                {t('pdf.compare.layout', { count: cotejo.sin_dibujos })}
              </p>
            )}
            {escaneadas > 0 && (
              <p class="bg-warning-bg text-warning-text flex flex-wrap items-center gap-x-3 px-3 py-1.5">
                {t('pdf.compare.scans', { count: escaneadas })}
                <button
                  type="button"
                  onClick={verVisual}
                  class="sytue-focus-ring min-h-[24px] rounded-sm font-medium underline"
                >
                  {t('pdf.dialog.comparar.modo.visual')}
                </button>
              </p>
            )}
            {!!cotejo.leidas && (
              <p class="bg-warning-bg text-warning-text px-3 py-1.5">
                {t('pdf.dialog.comparar.visual.truncado', { n: cotejo.leidas })}
              </p>
            )}
            {cotejo.hay_mas && (
              <p class="bg-warning-bg text-warning-text px-3 py-1.5">
                {t('pdf.compare.more', { n: resultado.cambios.length })}
              </p>
            )}
          </div>
          <PaginasComparadas
            cotejo={cotejo}
            documentos={documentos}
            abierto={abierto}
            oculto={(c) => ocultas.has(c.filtro)}
            actual={actual}
            destino={destino}
            onElegir={setActual}
            aumento={aumento}
            onAumento={acercar}
            lado={lado}
            onLado={setLado}
            onUnaColumna={setUna}
            nombre={t('pdf.panel.pages')}
            t={t}
          />
          <div class="border-border flex items-center gap-1 border-t p-1 lg:hidden">
            {mandos(-1)}
            <button
              type="button"
              disabled={nada}
              onClick={() => setConLista(true)}
              class="sytue-focus-ring-inner min-w-0 flex-1 rounded-md px-1 text-left"
            >
              <span class="text-text-muted text-2xs block tabular-nums">{cuenta}</span>
              <span class="block truncate text-xs">{frase}</span>
            </button>
            {mandos(1)}
          </div>
        </div>
        <aside
          id={idLista}
          aria-label={t('pdf.compare.list')}
          class={cx(
            'border-border bg-surface flex w-80 shrink-0 flex-col border-l max-lg:absolute max-lg:inset-y-0 max-lg:right-0 max-lg:z-10 max-lg:w-[min(22rem,100%)] max-lg:shadow-xl',
            !conLista && 'max-lg:hidden',
          )}
        >
          <CambiosComparados
            cambios={cambios}
            visibles={visibles}
            ocultas={ocultas}
            onOcultas={filtrar}
            actual={actual}
            onIr={ir}
            nombres={nombres}
            t={t}
          />
          {resultado.cambios.length > 0 && (
            <GuardarLosCambios con={con} alReves={alReves} conEnlace={!fuente.local} t={t} />
          )}
        </aside>
      </div>
      {conVisual && (
        <div class={cx('min-h-0 flex-1 overflow-y-auto', modo !== 'visual' && 'hidden')}>
          <div class="mx-auto max-w-3xl p-4">
            <CompararVisual
              t={t}
              con={con}
              filas={cotejo.filas}
              alReves={alReves}
              nombres={nombres}
            />
          </div>
        </div>
      )}
    </div>,
    document.body,
  );
}

function NombreDelDocumento({ nombre }: { nombre: string }) {
  return (
    <span class="min-w-0 flex-1 truncate text-xs font-medium" title={nombre}>
      {nombre}
    </span>
  );
}
