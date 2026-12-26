/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los textos de una página, para escribir en ellos, moverlos, cambiarles la letra o el ancho
 * de la columna, o quitarlos. Se ven con la herramienta de editar texto: pulsando donde no hay
 * ninguno se añade otro. Con Mayús se eligen varios.
 */
import { cx, Icon } from '@sytue/ui';
import { Fragment, type TargetedPointerEvent } from 'preact';
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import { EditorIcon, type EditorIconName } from '../editor/icons';
import type { docsT, DocsKey } from '../i18n';
import { aPDF, rectEnSVG, type Pagina } from './api';
import {
  BOTON_EN_PAGINA,
  CAMPO_EN_PAGINA,
  ColorEnPagina,
  ElegirVarios,
  esquinasDe,
  JuntoALaCaja,
  NumeroEnPagina,
  Tiradores,
  useCajaMovil,
  type Arrastre,
} from './cajaMovil';
import { cajaComun, mover, type Caja } from './comentarios';
import { EditorDeTexto } from './EditorDeTexto';
import { EspaciadoDeTextos } from './EspaciadoDeTextos';
import { enLaHoja, sitioDe, type Sitio } from './letraDePagina';
import { ListaDeTextos } from './ListaDeTextos';
import { listaDe } from './listasDeTexto';
import { MasConTextos } from './MasConTextos';
import {
  esDeTodo,
  espaciadoDe,
  letraComun,
  letrasDe,
  tramosDe,
  type Alinear,
  type CambioDeTexto,
  type Letra,
  type TextoDePagina,
  type Textos,
} from './textosDePagina';
import { useVista } from './vista';

interface Props {
  pagina: Pagina;
  zoom: number;
  /** El dibujo de la página; sin él, todavía no se ha pintado. */
  svg: string | undefined;
  textos: Textos;
  trabajando: boolean;
  t: ReturnType<typeof docsT>;
}

const TECLAS = 'pdf-texto-teclas';

/** De qué se tira: los dos lados, o las flechas con Ctrl. */
const IZQUIERDO = 0;
const CON_TECLAS = 2;

/** La caja de un bloque de ese tamaño en la hoja, que girado ocupa más. */
function cajaDe(s: Sitio, ancho: number, alto: number): Caja {
  const esquinas = [enLaHoja(s, 0, 0), enLaHoja(s, ancho, 0), enLaHoja(s, ancho, alto)];
  esquinas.push(enLaHoja(s, 0, alto));
  return cajaComun(esquinas.map(([x, y]) => ({ x, y, ancho: 0, alto: 0 })));
}

export function TextosEnPagina(p: Props) {
  const { pagina, zoom, textos, t } = p;
  const n = pagina.numero - 1;
  const suyos = textos.de(n) ?? [];
  const ids = textos.elegidos?.pagina === n ? textos.elegidos.ids : [];
  const borrador = textos.borrador?.bloque.pagina === n ? textos.borrador : null;
  const elegidos = borrador ? [] : suyos.filter((x) => ids.includes(x.id));
  const uno = elegidos.length === 1 ? elegidos[0]! : null;
  const quieto = p.trabajando || textos.viejos || textos.borrador !== null;
  const conAncho = uno !== null && !uno.solo_mover;

  const caja =
    elegidos.length > 0 ? cajaComun(elegidos.map((x) => rectEnSVG(pagina, x.rect))) : null;
  /** Cómo queda lo elegido: lo que se corre en la hoja y, tirando de un lado, lo que mide. */
  const con = (x: Arrastre): { dx: number; dy: number; ancho?: number } => {
    if (!caja) return { dx: 0, dy: 0 };
    if (x.tirador < 0 || !uno) {
      const q = mover(pagina, caja, x.dx, x.dy);
      return { dx: q.x - caja.x, dy: q.y - caja.y };
    }
    const { cos, sen } = sitioDe(pagina, uno);
    // Con las flechas, a la derecha es más ancho, esté girado como esté.
    const da = x.tirador === CON_TECLAS ? x.dx : x.dx * cos + x.dy * sen;
    if (x.tirador !== IZQUIERDO)
      return { dx: 0, dy: 0, ancho: Math.max(uno.tamano, uno.ancho + da) };
    const ancho = Math.max(uno.tamano, uno.ancho - da);
    return { dx: (uno.ancho - ancho) * cos, dy: (uno.ancho - ancho) * sen, ancho };
  };
  const guardar = (x: Arrastre) => {
    const { dx, dy, ancho } = con(x);
    const [ox, oy] = aPDF(pagina, 0, 0);
    const [px, py] = aPDF(pagina, dx, dy);
    const corrido = dx !== 0 || dy !== 0;
    if (!corrido && ancho === undefined) return Promise.resolve(false); // está contra el borde
    return textos.cambiar({
      ...(corrido ? { mover: [px - ox, py - oy] as [number, number] } : {}),
      ...(ancho === undefined ? {} : { ancho }),
    });
  };
  // Lo movido con las flechas se guarda un momento después: si entretanto se suelta, se
  // guarda con el que se movió.
  const soltar = useRef<(x: Arrastre) => Promise<unknown>>(() => Promise.resolve());
  if (caja) soltar.current = guardar;
  const { arrastre, agarre, conFlechas, guardarYa } = useCajaMovil({
    zoom,
    elegido: true, // lo mira `pulsar`, que sabe de cuál se trata
    quieto,
    seEstira: conAncho,
    seAjusta: {
      pagina: pagina.numero,
      entero: caja ? esquinasDe(caja) : [],
      tiradores: uno ? [0, uno.ancho].map((a) => enLaHoja(sitioDe(pagina, uno), a, 0)) : [],
    },
    onElegir: () => undefined,
    onSoltar: (x) => soltar.current(x),
  });

  const elegir = (x: TextoDePagina, conOtros: boolean) => {
    const lista = !conOtros
      ? [x.id]
      : ids.includes(x.id)
        ? ids.filter((id) => id !== x.id)
        : [...ids, x.id];
    textos.elegir(lista.length > 0 ? { pagina: n, ids: lista } : null);
  };
  const varios = useVista()?.varios === true;
  // Con el dedo, tocar el que ya estaba elegido es escribir en él.
  const otroToque = useRef(false);
  const pulsar = (x: TextoDePagina, e: TargetedPointerEvent<SVGElement>) => {
    e.stopPropagation();
    otroToque.current = false;
    if (textos.borrador) {
      void textos.cerrar({ pagina: n, ids: [x.id] });
      return;
    }
    if (quieto || guardarYa()) return;
    const estaba = ids.includes(x.id);
    if (varios && !e.shiftKey && !estaba) return; // al soltar
    if (e.shiftKey || !estaba) elegir(x, e.shiftKey);
    otroToque.current = estaba && !e.shiftKey && !varios && e.pointerType === 'touch';
    // Con el dedo, el primer toque lo elige: arrastrar desplaza el documento.
    if (e.shiftKey || (!estaba && e.pointerType === 'touch')) return;
    agarre(-1).onPointerDown(e);
  };
  const alPulsarTecla = (x: TextoDePagina, e: KeyboardEvent) => {
    const elegido = ids.includes(x.id);
    const deTecla = !e.ctrlKey && !e.metaKey && !e.altKey;
    const deAncho = !deTecla && (e.key === 'ArrowUp' || e.key === 'ArrowDown');
    if (elegido && !deAncho && conFlechas(e)) {
      // Ya se ha movido.
    } else if (e.key === 'Enter' || e.key === ' ') {
      if (quieto || guardarYa()) {
        // Lo movido, antes.
      } else if (e.key === 'Enter' && !e.shiftKey && !varios && uno === x) textos.escribir(x);
      else elegir(x, e.shiftKey || varios);
    } else if ((e.key === 'Delete' || e.key === 'Backspace') && elegido && !quieto) {
      void textos.cambiar({ quitar: true });
    } else if (e.key === 'Escape' && ids.length > 0) {
      textos.elegir(null);
    } else if (uno === x && !quieto && e.key.length === 1 && (deTecla || conAltGr(e))) {
      // Empezar a escribir: la tecla no se consume, y su letra entra ya en el campo.
      textos.escribir(x);
      e.stopPropagation();
      return;
    } else return;
    e.preventDefault();
    e.stopPropagation(); // las flechas pasarían de página
  };

  /* --- Escribiendo ------------------------------------------------------------ */

  const [parte, setParte] = useState<[number, number]>([0, 0]);
  const [mide, setMide] = useState<[number, number]>([0, 0]);
  const onMedir = useCallback((a: number, b: number) => setMide([a, b]), []);
  const seleccion = parte[1] > parte[0] ? parte : undefined;
  const letras = borrador
    ? letrasDe(textos.escrito().tramos, ...parte)
    : elegidos.flatMap(tramosDe);
  const letra = letraComun(letras);
  const cambiar = (cambio: CambioDeTexto) =>
    void textos.cambiar(cambio, borrador && !esDeTodo(cambio) ? seleccion : undefined);

  // La lista del que se escribe es de lo que lleva escrito, y se guarda con ello.
  const enLista = useRef<(lista: string) => void>(null);
  const listas = borrador
    ? [listaDe(textos.escrito().texto, parte[0], Math.max(parte[1], parte[0] + 1))]
    : elegidos.map((x) => x.lista ?? '');

  const fijo = elegidos.find((x) => x.solo_mover)?.solo_mover;
  // La barra, junto a lo que se ve: lo que se escribe crece hacia abajo.
  const junto = borrador
    ? cajaDe(sitioDe(pagina, borrador.bloque), Math.max(mide[0], borrador.bloque.ancho), mide[1])
    : caja;
  const queda = arrastre && caja ? con(arrastre) : null;
  const linea = (v: number) => v / zoom;
  const lados = uno && conAncho ? tiradoresDe(sitioDe(pagina, uno), queda, zoom) : null;
  return (
    <>
      <svg
        class="pointer-events-none absolute inset-0 z-10 h-full w-full"
        viewBox={`0 0 ${pagina.ancho} ${pagina.alto}`}
        data-textos-en-pagina
      >
        {suyos.map((x) => (
          <Bloque
            key={x.id}
            pagina={pagina}
            zoom={zoom}
            bloque={x}
            nombre={nombreDe(x, suyos, t)}
            elegido={ids.includes(x.id)}
            // El que tiene el foco al volver a leer la página o al dejar de escribir.
            enfocar={!borrador && x.id === elegidos[0]?.id}
            onElegir={() => !quieto && elegir(x, false)}
            onTecla={(e) => alPulsarTecla(x, e)}
          />
        ))}
        <Cadenas pagina={pagina} zoom={zoom} textos={suyos} />
        {/* Con el dedo, los lados se cogen de más lejos; por dentro manda el texto. */}
        {lados && !quieto && (
          <Tiradores puntos={lados.puntos} zoom={zoom} esquinas={false} alrededor agarre={agarre} />
        )}
        {/* Lo que se pulsa va encima y aparte, el más pequeño arriba del todo: el orden de
            los de arriba es el de lectura, que es el del tabulador. */}
        {suyos
          .toSorted((x, y) => y.ancho * y.alto - x.ancho * x.alto)
          .map((x) => {
            const elegido = ids.includes(x.id);
            return (
              <rect
                key={x.id}
                {...comoRect(sitioDe(pagina, x))}
                aria-hidden="true"
                class={elegido ? '' : 'hover:[fill-opacity:0.1] hover:[stroke-opacity:1]'}
                fill="var(--color-accent)"
                fill-opacity={0}
                stroke="var(--color-accent)"
                stroke-width={linea(1)}
                stroke-opacity={elegido || borrador?.bloque.id === x.id ? 0 : 0.3}
                pointer-events="all"
                {...agarre(-1)}
                onPointerDown={(e) => pulsar(x, e)}
                onClick={(e) => {
                  if (arrastre) return;
                  if (varios && !e.shiftKey && !quieto) elegir(x, true);
                  else if (otroToque.current) textos.escribir(x);
                }}
                onDblClick={(e) => !varios && textos.escribir(x, { x: e.clientX, y: e.clientY })}
                style={{
                  cursor: elegido ? 'move' : 'pointer',
                  touchAction: elegido ? 'none' : undefined,
                }}
                data-texto={x.id}
                data-se-elige
              />
            );
          })}
        {elegidos.map((x) => (
          <rect
            key={x.id}
            {...comoRect(sitioDe(pagina, x), queda)}
            fill={arrastre ? 'var(--color-accent)' : 'none'}
            fill-opacity={0.12}
            stroke="var(--color-accent)"
            stroke-width={linea(1.6)}
            stroke-dasharray={`${linea(4)} ${linea(3)}`}
            data-texto-elegido
          />
        ))}
        {lados && !quieto && (
          <Tiradores
            puntos={lados.puntos}
            zoom={zoom}
            esquinas={false}
            cursor={lados.cursor}
            agarre={agarre}
          />
        )}
      </svg>
      {borrador && (
        <EditorDeTexto
          key={borrador.clave}
          pagina={pagina}
          zoom={zoom}
          svg={p.svg}
          borrador={borrador}
          textos={textos}
          onSeleccion={setParte}
          enLista={enLista}
          onAlternar={(cual) => cambiar({ [cual]: !letra[cual] })}
          onMedir={onMedir}
          t={t}
        />
      )}
      {junto && (
        <JuntoALaCaja
          pagina={pagina}
          zoom={zoom}
          caja={junto}
          barra={t('pdf.tool.block')}
          enFila={!fijo}
        >
          <p id={TECLAS} class="sr-only">
            {t('pdf.block.keys')}
          </p>
          <Opciones
            t={t}
            // Lo que se cambia escribiendo espera su turno.
            quieto={!borrador && quieto}
            letra={letra}
            // «La suya» no dice nada de uno que aún no existe.
            fuente={borrador?.bloque.id === '' ? (borrador.bloque.remate ? 'remate' : 'sans') : ''}
            alinear={alineadosComo(borrador ? [borrador.bloque] : elegidos)}
            espaciado={espaciadoDe(borrador ? [borrador.bloque] : elegidos, letras)}
            fijo={fijo}
            conIndices={borrador ? seleccion !== undefined : undefined}
            lista={listas.every((x) => x === listas[0]) ? listas[0] : undefined}
            onEscribir={uno && !uno.solo_mover ? () => textos.escribir(uno) : undefined}
            onCambiar={cambiar}
            onLista={(lista) => (borrador ? enLista.current?.(lista) : cambiar({ lista }))}
            onSalir={() => (borrador ? textos.cancelar() : textos.elegir(null))}
          />
          <MasConTextos
            t={t}
            elegidos={elegidos}
            escribiendo={borrador ? { texto: textos.escrito().texto, en: parte[0] } : undefined}
            quieto={!borrador && quieto}
            onHacer={(hacer) => void textos.cambiar({ hacer })}
            onPartirAqui={(en) => void textos.partir(en)}
          />
          {!borrador && <ElegirVarios t={t} />}
        </JuntoALaCaja>
      )}
    </>
  );
}

/** Cómo se llama un bloque; de uno enlazado, también cuál es de cuántos. */
function nombreDe(
  x: TextoDePagina,
  todos: readonly TextoDePagina[],
  t: ReturnType<typeof docsT>,
): string {
  const nombre = t('pdf.block.name', { text: x.texto });
  if (!x.cadena) return nombre;
  const total = todos.filter((q) => q.cadena === x.cadena).length;
  return `${nombre} (${t('pdf.block.linked', { n: x.lugar ?? 1, total })})`;
}

/** El número de cada uno de los enlazados, y por dónde sigue el texto de uno en otro. */
function Cadenas(p: { pagina: Pagina; zoom: number; textos: readonly TextoDePagina[] }) {
  const { pagina, zoom } = p;
  const enlazados = p.textos.filter((x) => x.cadena);
  const radio = 8 / zoom;
  /** Las esquinas por donde empieza y por donde acaba. */
  const extremos = (x: TextoDePagina) => {
    const s = sitioDe(pagina, x);
    return [enLaHoja(s, 0, 0), enLaHoja(s, s.ancho, s.alto)] as const;
  };
  return (
    <g aria-hidden="true" pointer-events="none" data-cadenas>
      {enlazados.map((x) => {
        const sigue = enlazados.find((q) => q.cadena === x.cadena && q.lugar === x.lugar! + 1);
        if (!sigue) return null;
        const [[x1, y1], [x2, y2]] = [extremos(x)[1], extremos(sigue)[0]];
        return (
          <line
            key={x.id}
            {...{ x1, y1, x2, y2 }}
            stroke="var(--color-accent)"
            stroke-width={1.2 / zoom}
            stroke-opacity={0.6}
          />
        );
      })}
      {enlazados.map((x) => {
        // Fuera de la esquina, para no tapar la primera letra.
        const [cx, cy] = enLaHoja(sitioDe(pagina, x), -0.7 * radio, -0.7 * radio);
        return (
          <Fragment key={x.id}>
            <circle
              {...{ cx, cy }}
              r={radio}
              fill="var(--color-surface)"
              stroke="var(--color-accent)"
              stroke-width={1.2 / zoom}
            />
            <text
              x={cx}
              y={cy}
              text-anchor="middle"
              dominant-baseline="central"
              font-size={10 / zoom}
              fill="var(--color-accent-text)"
              data-lugar
            >
              {x.lugar}
            </text>
          </Fragment>
        );
      })}
    </g>
  );
}

/** AltGr escribe letras, y en Windows llega como Ctrl y Alt. */
const conAltGr = (e: KeyboardEvent): boolean => e.getModifierState?.('AltGraph') ?? false;

const alineadosComo = (bs: readonly TextoDePagina[]): Alinear | undefined =>
  bs.every((b) => b.alinear === bs[0]!.alinear) ? bs[0]?.alinear : undefined;

/** El bloque como un rectángulo del SVG, corrido y con otro ancho si se está arrastrando. */
function comoRect(s: Sitio, queda?: { dx: number; dy: number; ancho?: number } | null) {
  const [x, y] = [s.x + (queda?.dx ?? 0), s.y + (queda?.dy ?? 0)];
  return {
    width: queda?.ancho ?? s.ancho,
    height: s.alto,
    transform: `matrix(${s.cos} ${s.sen} ${-s.sen} ${s.cos} ${x} ${y})`,
  };
}

/** De dónde se tira para cambiar el ancho: los lados, un poco por fuera para no tapar letras. */
function tiradoresDe(
  s: Sitio,
  queda: { dx: number; dy: number; ancho?: number } | null,
  zoom: number,
): { puntos: [number, number][]; cursor: string } {
  const fuera = 7 / zoom;
  const en = (a: number): [number, number] => {
    const [x, y] = enLaHoja(s, a, s.alto / 2);
    return [x + (queda?.dx ?? 0), y + (queda?.dy ?? 0)];
  };
  return {
    puntos: [en(-fuera), en((queda?.ancho ?? s.ancho) + fuera)],
    cursor: Math.abs(s.cos) > Math.abs(s.sen) ? 'ew-resize' : 'ns-resize',
  };
}

/** Lo que recorre el tabulador y dice un lector de pantalla. */
function Bloque(p: {
  pagina: Pagina;
  zoom: number;
  bloque: TextoDePagina;
  nombre: string;
  elegido: boolean;
  enfocar: boolean;
  onElegir: () => void;
  onTecla: (e: KeyboardEvent) => void;
}) {
  const marco = useRef<SVGRectElement>(null);
  const { enfocar } = p;
  useEffect(() => {
    // Quien está en la barra sigue en ella: al guardar, la página se vuelve a leer.
    if (!enfocar || document.activeElement?.closest('[data-opciones-en-pagina]')) return;
    marco.current?.focus({ preventScroll: true });
  }, [enfocar]);
  return (
    <rect
      ref={marco}
      {...comoRect(sitioDe(p.pagina, p.bloque))}
      role="button"
      // En minúsculas: en un SVG el atributo se escribe tal cual, y `tabIndex` no existe.
      tabindex={0}
      aria-label={p.nombre}
      aria-pressed={p.elegido}
      aria-describedby={p.elegido ? TECLAS : undefined}
      class="sytue-focus-ring-inner outline-none"
      fill="none"
      // El puntero va por encima; un lector de pantalla pulsa este.
      onClick={p.onElegir}
      onKeyDown={p.onTecla}
      data-bloque={p.bloque.id}
      data-se-elige
    />
  );
}

const ALINEAR: { valor: Alinear; clave: DocsKey; icono: EditorIconName }[] = [
  { valor: 'izquierda', clave: 'align.left', icono: 'alignLeft' },
  { valor: 'centro', clave: 'align.center', icono: 'alignCenter' },
  { valor: 'derecha', clave: 'align.right', icono: 'alignRight' },
  { valor: 'justificado', clave: 'align.justify', icono: 'alignJustify' },
];

const INDICES = [
  { valor: 'superindice', hacia: 1, clave: 'format.superscript', icono: 'superscript' },
  { valor: 'subindice', hacia: -1, clave: 'format.subscript', icono: 'subscript' },
] as const satisfies { clave: DocsKey; icono: EditorIconName; [k: string]: unknown }[];

function Opciones(p: {
  t: ReturnType<typeof docsT>;
  quieto: boolean;
  letra: Partial<Letra>;
  fuente: '' | 'sans' | 'remate';
  alinear: Alinear | undefined;
  espaciado: ReturnType<typeof espaciadoDe>;
  fijo: 'letras' | 'escritura' | undefined;
  /** Escribiendo, si hay algo seleccionado que subir o bajar de su renglón. */
  conIndices: boolean | undefined;
  /** Sin definir, no van todos igual. */
  lista: string | undefined;
  onEscribir: (() => void) | undefined;
  onCambiar: (cambio: CambioDeTexto) => void;
  onLista: (lista: string) => void;
  onSalir: () => void;
}) {
  const { t, quieto, letra, onCambiar } = p;
  const cuerpo = letra.tamano === undefined ? '' : String(Math.round(letra.tamano * 10) / 10);
  // Pulsar un botón no quita el foco de lo que se escribe, ni lo que tenga seleccionado.
  const sinFoco = { onMouseDown: (e: MouseEvent) => e.preventDefault() };
  const alternar = (
    puesto: boolean | undefined,
    clave: DocsKey,
    cambio: CambioDeTexto,
    puede = true,
  ) => ({
    type: 'button' as const,
    disabled: quieto || !puede,
    title: t(clave),
    'aria-label': t(clave),
    'aria-pressed': puesto === true,
    class: cx(
      BOTON_EN_PAGINA,
      'grid place-items-center',
      puesto && 'bg-bg-subtle text-accent-text',
    ),
    onClick: () => onCambiar(cambio),
    ...sinFoco,
  });
  return (
    <>
      {p.fijo && (
        <p class="text-text-muted max-w-xs px-2 py-1 text-xs">
          {t(p.fijo === 'letras' ? 'pdf.block.letters' : 'pdf.block.script')}
        </p>
      )}
      {p.onEscribir && (
        <button type="button" disabled={quieto} class={BOTON_EN_PAGINA} onClick={p.onEscribir}>
          {t('pdf.comment.edit')}
        </button>
      )}
      <NumeroEnPagina
        valor={cuerpo}
        rotulo={t('font.size')}
        min={1}
        max={2000}
        quieto={quieto}
        onNumero={(tamano) => onCambiar({ tamano })}
        onEscape={p.onSalir}
      />
      <ColorEnPagina
        color={letra.color}
        rotulo={t('brand.ink')}
        sinUno={t('pdf.objects.mixed')}
        quieto={quieto}
        onColor={(color) => onCambiar({ color })}
      />
      {!p.fijo && (
        <>
          <button {...alternar(letra.negrita, 'format.bold', { negrita: !letra.negrita })}>
            <Icon name="bold" size={16} />
          </button>
          <button {...alternar(letra.cursiva, 'format.italic', { cursiva: !letra.cursiva })}>
            <Icon name="italic" size={16} />
          </button>
          <button
            {...alternar(letra.subrayado, 'format.underline', { subrayado: !letra.subrayado })}
          >
            <EditorIcon name="underline" size="md" />
          </button>
          <button {...alternar(letra.tachado, 'format.strike', { tachado: !letra.tachado })}>
            <EditorIcon name="strike" size="md" />
          </button>
          {p.conIndices !== undefined &&
            INDICES.map((x) => {
              const puesto = Math.sign(letra.subida ?? 0) === x.hacia;
              const posicion = puesto ? 'normal' : x.valor;
              return (
                <button key={x.valor} {...alternar(puesto, x.clave, { posicion }, p.conIndices)}>
                  <EditorIcon name={x.icono} size="md" />
                </button>
              );
            })}
          <select
            disabled={quieto}
            value={p.fuente}
            title={t('font.family')}
            aria-label={t('font.family')}
            class={CAMPO_EN_PAGINA}
            onChange={(e) => {
              const v = e.currentTarget.value;
              if (v) onCambiar({ fuente: v as 'sans' | 'remate' });
            }}
          >
            {p.fuente === '' && <option value="">{t('pdf.block.font.own')}</option>}
            <option value="sans">{t('pdf.block.font.sans')}</option>
            <option value="remate">{t('pdf.block.font.serif')}</option>
          </select>
          {ALINEAR.map((a) => (
            <button
              key={a.valor}
              {...alternar(p.alinear === a.valor, a.clave, { alinear: a.valor })}
            >
              <EditorIcon name={a.icono} size="md" />
            </button>
          ))}
          <ListaDeTextos t={t} es={p.lista} quieto={quieto} onLista={p.onLista} />
          <EspaciadoDeTextos t={t} es={p.espaciado} quieto={quieto} onCambiar={onCambiar} />
        </>
      )}
      <button
        type="button"
        disabled={quieto}
        class={cx(BOTON_EN_PAGINA, 'text-danger-text')}
        onClick={() => onCambiar({ quitar: true })}
      >
        {t('pdf.edit.imageRemove')}
      </button>
    </>
  );
}
