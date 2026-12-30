/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que va encima de la foto mientras se edita: el trazo que se está pintando, el tamaño
 * del pincel, de dónde se clona, las asas de una máscara y el marco de una forma o un texto.
 * Todo lo que aquí se arrastra tiene su deslizador en el panel, que es lo que hay con el
 * teclado.
 */
import type { CSSProperties, JSX, RefObject } from 'preact';
import { useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks';
import { cx, usePointerDrag } from '@sytue/ui';
import { enFichas } from '../editor/catalogo.js';
import { medidaDelTexto } from '../editor/encima.js';
import type { Fuente } from '../editor/geometria.js';
import { pintarMascara } from '../editor/motor.js';
import {
  aPieza,
  ASAS,
  cajaDeImagen,
  conAsa,
  conGiro,
  dePieza,
  dondeAsa,
  movida,
  type Asa,
  type Caja,
  type Pieza,
} from '../editor/marcoDeImagen.js';
import { esDeCurvas } from '../editor/nudos.js';
import { deUnaEnUna } from '../editor/nucleo.js';
import { rodea, type Objeto } from '../editor/objetos.js';
import { enVuelta, type DePintar, type Opciones } from '../editor/pintando.js';
import { centroDe, preciso, redondeado, trazoMovido, type Punto } from '../editor/pincelada.js';
import type { Mascara, Paso, Receta, Trazo } from '../editor/receta.js';
import { pinceladasDe } from '../editor/retoques.js';
import { sinMover } from '../editor/seleccion.js';
import { conParams } from '../editor/sueltas.js';
import { esRecta } from '../editor/trazado.js';
import { estirada } from '../editor/trazando.js';
import { aFoto, aMarco, largoEnElMarco, type Transformacion } from '../editor/transformacion.js';
import type { T } from '../i18n/index.js';
import { cajaEnMesa } from '../lib/puntero.js';
import { AsasDeForma } from './AsasDeForma.js';
import { AsasDeDegradado, AsasDeFigura, CabosDeLinea } from './FiguraALaVista.js';
import { ASA, Linea, PUNTO_DE_ASA } from './Linea.js';
import { nombreDe } from './ListaDeCapas.js';
import { MallaALaVista } from './MallaALaVista.js';
import { NudosALaVista } from './NudosALaVista.js';
import { medidaDe } from './OtrasFotos.js';
import { SeleccionALaVista } from './SeleccionALaVista.js';
import type { ComoVa } from './useAyudas.js';
import { conNudos, pinta, type HerramientasVivas } from './useHerramientas.js';

export function SobreLaMesa({
  t,
  m,
  fuente,
  receta,
  cursor,
  alFallar,
}: {
  t: T;
  m: HerramientasVivas;
  fuente: Fuente;
  receta: Receta;
  /** El núcleo no llega. */
  alFallar: () => void;
  /** El círculo del pincel: lo mueve la mesa, sin repintar nada. */
  cursor: RefObject<SVGGElement | null>;
}): JSX.Element | null {
  // Un punto de la máscara compuesta que se está retocando es de su parte, no del conjunto.
  const { tx, activa: capa } = m;
  if (!tx) return null;
  const { w, h } = tx;
  const enPx = (p: Punto): Punto => {
    const [x, y] = aMarco(tx, ...p);
    return [x * w, y * h];
  };
  const s = m.seleccion;
  const rodeado = s.abierto
    ? [...s.abierto.camino, ...s.abierto.hasta]
    : (s.trazo ?? m.retoque.rodeando);
  const conBrocha = m.herramienta === 'brocha';
  const pintado = conBrocha ? s.trazo : m.trazo;
  const radio = (m.brocha ?? m.radio) * largoEnElMarco(tx)[0] * w;
  const deMascara = capa?.mascara ? guiaDeMascara(capa.mascara, tx) : null;
  const deCapa = capa && m.herramienta === 'mover' ? guiaDeCapa(capa, tx) : null;
  const imagen = capa?.tipo === 'imagen' && m.herramienta === 'mover' ? medidaDe(capa) : null;
  const { marca, pintura, herramienta } = m;
  const op = pinta(herramienta) && m.brocha !== null ? pintura.todas[herramienta] : null;
  const ejes = op?.simetria ? guiaDeSimetria(op, tx) : null;
  const deLaCuerda = pintura.cuerda ? [pintura.cuerda] : [];
  const { parche } = m.retoque;
  const { dx = 0, dy = 0 } = capa?.params ?? {};
  return (
    <>
      {m.verMascara && capa?.mascara ? (
        <MascaraALaVista fuente={fuente} receta={receta} paso={m.capa!} />
      ) : null}
      {s.seleccion && s.cobertura ? <SeleccionALaVista coge={s.cobertura} vista={s.vista} /> : null}
      {m.malla.seVe ? (
        <MallaALaVista foto={fuente} pasos={m.malla.pasos} {...{ tx, alFallar }} />
      ) : null}
      <svg
        aria-hidden="true"
        viewBox={`0 0 ${w} ${h}`}
        class="pointer-events-none absolute inset-0 h-full w-full overflow-visible"
      >
        {rodeado && !conBrocha ? (
          // Un lazo a medias no se cierra solo: se ve por dónde va.
          <Linea puntos={(s.abierto ? rodeado : [...rodeado, rodeado[0]!]).map(enPx)} />
        ) : null}
        {/* El parche, y a trazos el sitio del que copia. */}
        {parche ? (
          <>
            <Linea puntos={cerrada(parche).map(enPx)} />
            {dx || dy ? (
              <Linea puntos={cerrada(trazoMovido(parche, [dx, dy])).map(enPx)} aTrazos />
            ) : null}
          </>
        ) : null}
        {pintado ? (
          <polyline
            points={(pintado.length === 1 ? [pintado[0]!, pintado[0]!] : pintado)
              .map((p) => enPx(p).join(','))
              .join(' ')}
            fill="none"
            stroke="white"
            stroke-width={2 * radio}
            stroke-linecap="round"
            stroke-linejoin="round"
            opacity={0.4}
          />
        ) : null}
        {/* Blanco sobre negro: se ve sobre una foto clara y sobre una oscura. */}
        {m.brocha !== null ? (
          <g ref={cursor} class="hidden pointer-fine:[&[data-dentro]]:block">
            <Doble r={radio} />
            {m.herramienta === 'ojosrojos' || conBrocha ? null : (
              <Doble r={Math.max(1, radio * m.dureza)} tenue />
            )}
          </g>
        ) : null}
        {marca ? (
          <g transform={`translate(${enPx(marca).join(' ')})`}>
            <Doble r={radio} />
            <path
              d={`M${-radio} 0H${radio}M0 ${-radio}V${radio}`}
              stroke="white"
              stroke-width="1.5"
              vector-effect="non-scaling-stroke"
            />
          </g>
        ) : null}
        {[...[deMascara, deCapa, ejes].flatMap((g) => g?.lineas ?? []), ...deLaCuerda].map(
          (x, i) => (
            <Linea key={i} puntos={x.map(([u, v]) => [u * w, v * h])} />
          ),
        )}
      </svg>
      {capa && herramienta === 'mover' ? <AsasDeForma t={t} m={m} /> : null}
      {deCapa ? <Asas m={m} guia={deCapa} clave="asa" alCambiar={m.conCapa} /> : null}
      {ejes ? (
        <Asas
          m={m}
          guia={ejes}
          clave="eje"
          alCambiar={(como) =>
            pintura.con(
              herramienta as DePintar,
              como({ tipo: 'pintura', params: { ...op } })!.params!,
            )
          }
        />
      ) : null}
      {deMascara && m.herramienta === 'mover' ? (
        <Asas m={m} guia={deMascara} clave="mascara" alCambiar={m.conActiva} />
      ) : null}
      {(capa?.tipo === 'texto' || capa?.tipo === 'forma') && m.herramienta === 'mover' ? (
        <MarcoDeCapa t={t} m={m} capa={capa} tx={tx} />
      ) : null}
      {imagen ? <MarcoDeImagen {...{ t, m, tx, imagen }} capa={capa!} /> : null}
      {conNudos(herramienta) ? (
        <>
          {/* Una curva puede salirse de la foto, y ahí también se tocan sus nudos. */}
          <div aria-hidden="true" class="absolute -inset-[200vmax]" />
          <NudosALaVista m={m} marco={[w, h]} />
          {m.nudos.caja ? <CajaDeNudos {...{ t, m, tx }} q={m.nudos.caja} /> : null}
        </>
      ) : null}
      {capa?.tipo === 'trazado' && !m.capa!.bloqueo ? (
        <Figura {...{ t, m, tx, capa, alFallar }} />
      ) : null}
      {capa?.tipo === 'copia' && m.pieza && m.herramienta === 'mover' ? (
        <MarcoDeCopia {...{ t, m, tx, capa }} pieza={m.pieza} />
      ) : null}
      {s.seleccion && s.moviendo ? <MarcoDeSeleccion m={m} de={s.seleccion} tx={tx} /> : null}
    </>
  );
}

/** Los puntos de una zona, con el primero otra vez al final. */
const cerrada = ({ puntos }: Trazo): Punto[] => {
  const suyos = enFichas(puntos, 2) as unknown as Punto[];
  return [...suyos, suyos[0]!];
};

function Doble({ r, tenue = false }: { r: number; tenue?: boolean }): JSX.Element {
  return (
    <>
      <circle
        r={r}
        fill="none"
        stroke="black"
        stroke-opacity={tenue ? 0.25 : 0.6}
        stroke-width="3"
        vector-effect="non-scaling-stroke"
      />
      <circle
        r={r}
        fill="none"
        stroke="white"
        stroke-opacity={tenue ? 0.5 : 1}
        stroke-width="1.25"
        vector-effect="non-scaling-stroke"
      />
    </>
  );
}

function MascaraALaVista({
  fuente,
  receta,
  paso,
}: {
  fuente: Fuente;
  receta: Receta;
  paso: Paso;
}): JSX.Element {
  const lienzo = useRef<HTMLCanvasElement>(null);
  const [enCola] = useState(deUnaEnUna);
  const { mascara } = paso;
  useEffect(() => {
    const c = lienzo.current;
    if (!c || !mascara) return;
    let vivo = true;
    const turno = requestAnimationFrame(() =>
      enCola(async () => {
        const hecha = await pintarMascara(fuente, receta, mascara).catch(() => null);
        if (!vivo) return;
        [c.width, c.height] = hecha ? [hecha.width, hecha.height] : [1, 1];
        if (hecha) c.getContext('2d')?.drawImage(hecha, 0, 0);
      }),
    );
    return () => {
      vivo = false;
      cancelAnimationFrame(turno);
    };
  }, [fuente, receta, mascara, enCola]);
  return (
    <canvas
      ref={lienzo}
      aria-hidden="true"
      class="pointer-events-none absolute inset-0 h-full w-full"
    />
  );
}

/** Una elipse con sus radios en partes del lado largo; `k`, lo que mide él a lo ancho y a lo alto. */
interface Elipse {
  x: number;
  y: number;
  rx: number;
  ry: number;
  angulo: number;
}

function elipseEn({ x, y, rx, ry, angulo }: Elipse, k: Punto) {
  const a = (angulo * Math.PI) / 180;
  const en = (u: number, v: number): Punto => [
    x + (u * Math.cos(a) - v * Math.sin(a)) * k[0],
    y + (u * Math.sin(a) + v * Math.cos(a)) * k[1],
  ];
  return {
    en,
    /** El centro y dos extremos: el que además la gira y el otro. */
    asas: [en(0, 0), en(rx, 0), en(0, ry)],
    borde: Array.from({ length: 65 }, (_, i) => {
      const b = (i / 64) * 2 * Math.PI;
      return en(rx * Math.cos(b), ry * Math.sin(b));
    }),
  };
}

/** Lo que cambia en ella al llevar un asa a otro sitio. */
function elipseCon(e: Elipse, asa: number, [x, y]: Punto, k: Punto): Partial<Elipse> {
  if (asa === 0) return { x, y };
  const [u, v] = [(x - e.x) / k[0], (y - e.y) / k[1]];
  const lejos = redondeado(Math.min(2, Math.max(0.01, Math.hypot(u, v))));
  const grados = redondeado((Math.atan2(v, u) * 180) / Math.PI);
  return asa === 1 ? { rx: lejos, angulo: grados } : { ry: lejos };
}

/** Lo que se arrastra sobre la foto y las líneas que lo unen, en fracciones del marco. */
interface Guia {
  asas: readonly {
    en: Punto;
    /** Lo que cambia en la capa al llevarla a otro sitio del marco; `mayus`, con esa tecla. */
    lleva: (p: Paso, a: Punto, mayus: boolean) => Paso;
    /** Cómo se pega a lo demás; `null`, no se pega, y sin decirlo, por donde va. */
    pega?: null | ((a: Punto, mayus: boolean) => ComoVa & { p?: Punto });
    /** Las de lo que se lleva entero tirando de ella, en píxeles: es por donde se pega. */
    claves?: readonly Punto[];
    /** La ficha a la que pertenece. */
    ficha?: number;
  }[];
  lineas: readonly (readonly Punto[])[];
}

/** Las de la máscara: van con la foto, y no con el marco. */
function guiaDeMascara({ tipo, params: q = {} }: Mascara, tx: Transformacion): Guia | null {
  const con = (p: Paso, params: Record<string, number>): Paso =>
    p.mascara ? { ...p, mascara: { ...p.mascara, params: { ...q, ...params } } } : p;
  const alMarco = (p: Punto) => aMarco(tx, ...p);
  const enFoto = (p: Punto) => aFoto(tx, ...p).map(redondeado) as unknown as Punto;
  if (tipo === 'lineal') {
    const asas = [0, 1].map((i) => ({
      en: alMarco([q[`x${i}`]!, q[`y${i}`]!]),
      lleva: (p: Paso, a: Punto) => {
        const [x, y] = enFoto(a);
        return con(p, { [`x${i}`]: x, [`y${i}`]: y });
      },
    }));
    return { asas, lineas: [asas.map((a) => a.en)] };
  }
  if (tipo !== 'radial') return null;
  const elipse = q as unknown as Elipse;
  const k: Punto = [tx.largo / tx.ow, tx.largo / tx.oh];
  const { asas, borde } = elipseEn(elipse, k);
  return {
    asas: asas.map((p, i) => ({
      en: alMarco(p),
      lleva: (paso, a) => con(paso, elipseCon(elipse, i, enFoto(a), k)),
    })),
    lineas: [borde.map(alMarco)],
  };
}

/** Lo más lejos del marco a lo que se lleva algo. */
const cerca = ([x, y]: Punto): Punto =>
  [x, y].map((v) => redondeado(Math.min(2, Math.max(-1, v)))) as unknown as Punto;

/** Las que se hacen alrededor de un punto del marco. */
const CON_CENTRO: readonly Paso['tipo'][] = ['desenfoqueradial', 'deformar', 'espejos'];

/** Los números de una ficha que son sitios de la foto. */
const SITIOS_DE_FICHA: Partial<
  Record<Paso['tipo'], { sitios: readonly number[]; deCadaUna: number }>
> = {
  campo: { sitios: [0], deCadaUna: 3 },
  // Dónde está una luz y a dónde mira.
  iluminacion: { sitios: [1, 3], deCadaUna: 12 },
  // De dónde sale un ancla y dónde se ve.
  anclas: { sitios: [0, 2], deCadaUna: 4 },
};

function guiaDeCapa(capa: Paso, tx: Transformacion): Guia | null {
  const { tipo, params: q = {}, puntos = [] } = capa;
  if (tipo === 'clonar' || tipo === 'corregir') {
    // De dónde copia: va con la foto, y no con el marco.
    const de = centroDe(pinceladasDe(capa.mascara));
    const en = aMarco(tx, de[0] + q.dx!, de[1] + q.dy!);
    const lleva = (p: Paso, a: Punto) => {
      const [x, y] = aFoto(tx, ...a);
      const entre = (v: number) => redondeado(Math.min(1, Math.max(-1, v)));
      return conParams(p, { dx: entre(x - de[0]), dy: entre(y - de[1]) });
    };
    return { asas: [{ en, lleva }], lineas: [[aMarco(tx, ...de), en]] };
  }
  if (CON_CENTRO.includes(tipo)) {
    const lleva = (p: Paso, a: Punto) => conParams(p, { x: cerca(a)[0], y: cerca(a)[1] });
    return { asas: [{ en: [q.x!, q.y!], lleva }], lineas: [] };
  }
  if (tipo === 'profundidad') {
    const franja = q.modo === 1;
    const elipse = { x: q.x!, y: q.y!, rx: q.ancho!, ry: q.alto!, angulo: q.angulo! };
    const k = largoEnElMarco(tx);
    const { en, asas, borde } = elipseEn(franja ? { ...elipse, rx: 0.25 } : elipse, k);
    return {
      asas: asas.map((p, i) => ({
        en: p,
        lleva: (paso, a) => {
          const { rx, ry, ...e } = elipseCon(elipse, i, cerca(a), k);
          return conParams(paso, {
            ...e,
            // Una franja no tiene ancho: esa asa solo la gira.
            ...(rx === undefined || franja ? {} : { ancho: rx }),
            ...(ry === undefined ? {} : { alto: ry }),
          });
        },
      })),
      lineas: franja ? [q.alto!, -q.alto!].map((v) => [en(-0.5, v), en(0.5, v)] as const) : [borde],
    };
  }
  const suyos = SITIOS_DE_FICHA[tipo];
  if (!suyos) return null;
  const { sitios, deCadaUna } = suyos;
  const fichas = enFichas(puntos, deCadaUna);
  return {
    asas: fichas.flatMap((f, ficha) =>
      sitios.map((s) => ({
        ficha,
        en: [f[s]!, f[s + 1]!] as const,
        lleva: (p: Paso, a: Punto) => {
          const [x, y] = cerca(a);
          const i = ficha * deCadaUna + s;
          return { ...p, puntos: (p.puntos ?? []).with(i, x).with(i + 1, y) };
        },
      })),
    ),
    lineas:
      sitios.length < 2 ? [] : fichas.map((f) => sitios.map((s) => [f[s]!, f[s + 1]!] as const)),
  };
}

/** Los ejes en los que se repite lo que se pinta: van con la foto. */
function guiaDeSimetria({ simetria, sangulo, sx, sy, fija }: Opciones, tx: Transformacion): Guia {
  const { ow, oh, largo } = tx;
  const [cx, cy] = [sx! * ow, sy! * oh];
  /** Hacia dónde va un eje, y lo que hay hasta el borde de la foto por cada lado. */
  const eje = (grados: number) => {
    const a = (grados * Math.PI) / 180;
    const [dx, dy] = [-Math.sin(a), Math.cos(a)];
    const hasta = (x: number, y: number) =>
      Math.min(
        x === 0 ? Infinity : ((x > 0 ? ow : 0) - cx) / x,
        y === 0 ? Infinity : ((y > 0 ? oh : 0) - cy) / y,
      );
    const en = (d: number) => aMarco(tx, (cx + dx * d) / ow, (cy + dy * d) / oh);
    return { en, lejos: hasta(dx, dy), detras: hasta(-dx, -dy) };
  };
  const primero = eje(sangulo!);
  const cabe = primero.lejos > primero.detras ? primero.lejos : -primero.detras;
  const lejos = Math.sign(cabe) * Math.min(0.2 * largo, Math.abs(cabe) * 0.9);
  return {
    asas: fija
      ? []
      : [
          {
            en: aMarco(tx, sx!, sy!),
            lleva: (p, a) => {
              const [x, y] = aFoto(tx, ...a).map((v) => redondeado(Math.min(1, Math.max(0, v))));
              return conParams(p, { sx: x!, sy: y! });
            },
          },
          {
            en: primero.en(lejos),
            pega: null,
            lleva: (p, a, mayus) => {
              const [x, y] = aFoto(tx, ...a);
              const [dx, dy] = [(x * ow - cx) * Math.sign(lejos), (y * oh - cy) * Math.sign(lejos)];
              const grados = (Math.atan2(-dx, dy) * 180) / Math.PI;
              const paso = mayus ? 15 : 1;
              return conParams(p, { sangulo: enVuelta(paso * Math.round(grados / paso)) });
            },
          },
        ],
    lineas: Array.from({ length: simetria! }, (_, k) => {
      const e = eje(sangulo! + (180 * k) / simetria!);
      return [e.en(-e.detras), e.en(e.lejos)];
    }),
  };
}

/** La elegida, que es la que se mueve: a sí misma no se pega. */
const suya = (m: HerramientasVivas): ComoVa => ({
  movidas: m.elegida === null ? [] : [m.elegida],
});

/**
 * Un asa que solo puede ir por la recta que la une con la de enfrente: la de un lado, y la de una esquina
 * que guarda la proporción.
 */
const porSuRecta =
  (m: HerramientasVivas, suelta: Punto, enfrente: Punto) =>
  (a: Punto): ComoVa & { p: Punto } => {
    const [de, hasta, va] = [enfrente, suelta, a].map(m.ayudas.enPx) as [Punto, Punto, Punto];
    const [dx, dy] = [hasta[0] - de[0], hasta[1] - de[1]];
    const largo = dx * dx + dy * dy;
    if (largo === 0) return { p: a };
    const k = ((va[0] - de[0]) * dx + (va[1] - de[1]) * dy) / largo;
    return { p: m.ayudas.enPartes([de[0] + k * dx, de[1] + k * dy]), recta: enfrente };
  };

/** Lo que se separa de su marco el asa de girar, en píxeles de la pantalla. */
const LEJOS = 28;
/** Lo que se ve alrededor de la foto cuando llena la mesa, en píxeles. */
const ALREDEDOR = 12;

function Asas({
  m,
  guia,
  clave,
  alCambiar,
  fuera,
  mueve = suya(m),
}: {
  m: HerramientasVivas;
  guia: Guia;
  clave: string;
  alCambiar: HerramientasVivas['conCapa'];
  /** Separadas de su sitio hacia fuera, hacia arriba y girado eso. */
  fuera?: number;
  /** Lo que se mueve con ellas, que es a lo que no se pegan: la capa elegida. */
  mueve?: ComoVa | undefined;
}): JSX.Element {
  const arrastre = usePointerDrag<number>({
    onMove: ({ data: i }, e) => {
      const { en, lleva, pega, claves } = guia.asas[i]!;
      const suelto = m.enMarco(e);
      const pegado = (): Punto => {
        if (claves) {
          const va: Punto = [suelto[0] - en[0], suelto[1] - en[1]];
          const [x, y] = m.ayudas.entero(e, { caja: rodea(claves), claves }, va, mueve);
          return [en[0] + x, en[1] + y];
        }
        const { p: por = suelto, ...como } = pega?.(suelto, e.shiftKey) ?? {};
        return m.ayudas.punto(e, por, { ...mueve, ...como });
      };
      const a = pega === null ? suelto : pegado();
      alCambiar((p) => lleva(p, a, e.shiftKey), `${clave}${i}`);
    },
  });
  // Hacia dentro si fuera no hay sitio: con la foto entera la de girar no se vería nunca.
  const lejos = ([x, y]: Punto): number => {
    const { ancho = 0, alto = 0 } = m.caja.current ? cajaEnMesa(m.caja.current) : {};
    const giro = (fuera! * Math.PI) / 180;
    const cabe = (en: number, lado: number) => en >= -ALREDEDOR && en <= lado + ALREDEDOR;
    const [a, b] = [x * ancho + LEJOS * Math.sin(giro), y * alto - LEJOS * Math.cos(giro)];
    return cabe(a, ancho) && cabe(b, alto) ? -LEJOS : LEJOS;
  };
  return (
    <>
      {guia.asas.map(({ en: [x, y], ficha }, i) => (
        <span
          key={i}
          aria-hidden="true"
          class={ASA}
          style={{
            left: `${x * 100}%`,
            top: `${y * 100}%`,
            ...(fuera === undefined
              ? {}
              : {
                  transform: `rotate(${fuera}deg) translateY(${lejos([x, y])}px) rotate(${-fuera}deg)`,
                }),
          }}
          onPointerDown={(e) => {
            e.stopPropagation();
            if (ficha !== undefined) m.setFicha(ficha);
            arrastre.iniciarArrastre(e, i);
          }}
          onPointerMove={arrastre.onPointerMove}
          onPointerUp={arrastre.onPointerUp}
          onPointerCancel={arrastre.onPointerCancel}
          onLostPointerCapture={arrastre.onLostPointerCapture}
        >
          <span
            class={cx(
              PUNTO_DE_ASA,
              ficha !== undefined && ficha === m.ficha && 'ring-primary ring-2',
            )}
          />
        </span>
      ))}
    </>
  );
}

/** El sitio de una forma o un texto, en fracciones del marco, y sus grados. */
function cajaDe(p: Paso, tx: Transformacion) {
  const q = p.params!;
  if (p.tipo === 'texto') {
    const m = medidaDelTexto(p, tx.h);
    const [ancho, alto] = [m.ancho / tx.w, m.alto / tx.h];
    return { x: q.x! - ancho / 2, y: q.y! - alto / 2, ancho, alto, grados: q.angulo! };
  }
  return {
    x: Math.min(q.x!, q.x! + q.ancho!),
    y: Math.min(q.y!, q.y! + q.alto!),
    ancho: Math.abs(q.ancho!),
    alto: Math.abs(q.alto!),
    grados: 0,
  };
}

const CAJA_A_TRAZOS =
  'absolute border border-dashed border-white shadow-[0_0_0_1px_rgba(0,0,0,0.5)]';

/** Se mueve arrastrándolo o con las flechas, y se quita con Supr. */
function Movible({
  t,
  m,
  capa,
  forma = m.ayudas.objeto(capa),
  llevada,
  style,
}: {
  t: T;
  m: HerramientasVivas;
  capa: Paso;
  /** Lo que ocupa, que es por donde se pega. */
  forma?: Pick<Objeto, 'caja' | 'claves'> | undefined;
  /** La capa movida `d`, en fracciones del marco. */
  llevada: (p: Paso, d: Punto) => Paso;
  style: CSSProperties;
}): JSX.Element {
  const marco = useRef<HTMLDivElement>(null);
  const arrastre = usePointerDrag<{ de: Punto; capa: Paso; forma: typeof forma }>({
    onMove: ({ data }, e) => {
      const [x, y] = m.enMarco(e);
      const d: Punto = [x - data.de[0], y - data.de[1]];
      const { params } = llevada(
        data.capa,
        data.forma ? m.ayudas.entero(e, data.forma, d, suya(m)) : d,
      );
      m.conCapa((p) => ({ ...p, ...(params ? { params } : {}) }), 'sitio');
    },
  });
  // El foco no se va del campo de texto cuando se está escribiendo en él.
  useLayoutEffect(() => {
    if (capa.tipo !== 'texto') marco.current?.focus({ preventScroll: true });
    // eslint-disable-next-line react-hooks/exhaustive-deps -- solo al elegirla
  }, [m.elegida]);
  return (
    // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- es un mando propio: se mueve con las flechas, y su nombre lo dice
    <div
      ref={marco}
      role="group"
      // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- sin foco no habría forma de moverlo con el teclado
      tabIndex={0}
      aria-label={t('editor.layerFrame', {
        name: nombreDe(t, capa),
      })}
      onPointerDown={(e) => {
        e.stopPropagation();
        arrastre.iniciarArrastre(e, { de: m.enMarco(e), capa, forma });
      }}
      onPointerMove={arrastre.onPointerMove}
      onPointerUp={arrastre.onPointerUp}
      onPointerCancel={arrastre.onPointerCancel}
      onLostPointerCapture={arrastre.onLostPointerCapture}
      onKeyDown={(e) => {
        const paso = e.shiftKey ? 0.05 : 0.01;
        const dx = e.key === 'ArrowLeft' ? -paso : e.key === 'ArrowRight' ? paso : 0;
        const dy = e.key === 'ArrowUp' ? -paso : e.key === 'ArrowDown' ? paso : 0;
        if (dx || dy) m.conCapa((p) => llevada(p, [dx, dy]), 'sitio');
        else if (e.key === 'Delete' || e.key === 'Backspace') {
          m.conCapa(() => null);
          m.elegir(null);
        } else return;
        e.preventDefault();
      }}
      class={cx(CAJA_A_TRAZOS, 'sytue-focus-ring min-h-[24px] min-w-[24px] cursor-move touch-none')}
      style={style}
    />
  );
}

const entre = (v: number) => preciso(Math.min(2, Math.max(-1, v)));

function MarcoDeCapa({
  t,
  m,
  capa,
  tx,
}: {
  t: T;
  m: HerramientasVivas;
  capa: Paso;
  tx: Transformacion;
}): JSX.Element {
  const { x, y, ancho, alto, grados } = cajaDe(capa, tx);
  const q = capa.params!;
  const tamanyo: Guia = {
    asas: [
      {
        en: [q.x! + q.ancho!, q.y! + q.alto!],
        lleva: (p, [px, py]) =>
          conParams(p, { ancho: entre(px - p.params!.x!), alto: entre(py - p.params!.y!) }),
        pega: ([px, py]) => ({
          tallas: {
            fijo: [q.x!, q.y!],
            hacia: [Math.sign(px - q.x!), Math.sign(py - q.y!)],
          },
        }),
      },
    ],
    lineas: [],
  };
  return (
    <>
      <Movible
        t={t}
        m={m}
        capa={capa}
        llevada={(p, [dx, dy]) =>
          conParams(p, { x: entre(p.params!.x! + dx), y: entre(p.params!.y! + dy) })
        }
        style={{
          left: `${x * 100}%`,
          top: `${y * 100}%`,
          width: `${ancho * 100}%`,
          height: `${alto * 100}%`,
          transform: grados ? `rotate(${grados}deg)` : undefined,
        }}
      />
      {capa.tipo === 'forma' ? (
        <Asas m={m} guia={tamanyo} clave="tamanyo" alCambiar={m.conCapa} />
      ) : null}
    </>
  );
}

/**
 * El de otra foto: ocho asas para estirarla —las esquinas guardan la proporción, y con Mayús
 * no— y una, por arriba, para girarla, que con Mayús va de 15° en 15°.
 */
function MarcoDeImagen({
  t,
  m,
  capa,
  tx,
  imagen,
  fijo = false,
  asas: cuales = ASAS,
  libre = (mayus) => mayus,
  estirar = (q, foto, asa, a, suelta) => conAsa(q, foto, imagen, asa, a, suelta),
}: {
  t: T;
  m: HerramientasVivas;
  capa: Paso;
  tx: Transformacion;
  imagen: Punto;
  /** No se arrastra entero: debajo hay otra cosa que hacer. */
  fijo?: boolean;
  asas?: readonly Asa[];
  /** ¿Una esquina deja de guardar la proporción? */
  libre?: (mayus: boolean) => boolean;
  estirar?: (q: Params, foto: Punto, asa: Asa, a: Punto, libre: boolean) => Params;
}): JSX.Element {
  const q = capa.params!;
  const foto: Punto = [tx.w, tx.h];
  const c = cajaDeImagen(q, foto, imagen);
  const enPx = ([x, y]: Punto): Punto => [x * tx.w, y * tx.h];
  const enMarco = ([x, y]: Punto): Punto => [x / tx.w, y / tx.h];
  const asas: Guia = {
    asas: cuales.map((asa) => ({
      en: enMarco(dondeAsa(c, asa)),
      lleva: (p, a, mayus) => ({
        ...p,
        params: estirar(p.params!, foto, asa, enPx(a), libre(mayus)),
      }),
      pega: (a, mayus) => {
        const enfrente = enMarco(dondeAsa(c, [-asa[0], -asa[1]] as unknown as Asa));
        return libre(mayus) && asa[0] !== 0 && asa[1] !== 0
          ? { tallas: { fijo: enfrente, hacia: asa } }
          : porSuRecta(m, enMarco(dondeAsa(c, asa)), enfrente)(a);
      },
    })),
    lineas: [],
  };
  const giro: Guia = {
    asas: [
      {
        en: enMarco([c.cx + (c.sen * c.h) / 2, c.cy - (c.cos * c.h) / 2]),
        lleva: (p, a, mayus) => ({ ...p, params: conGiro(p.params!, foto, enPx(a), mayus) }),
        pega: null,
      },
    ],
    lineas: [],
  };
  const [grados, inclinar] = [q.angulo ?? 0, q.inclinar ?? 0];
  const style = {
    left: `${(c.cx / tx.w) * 100}%`,
    top: `${(c.cy / tx.h) * 100}%`,
    width: `${(c.w / tx.w) * 100}%`,
    height: `${(c.h / tx.h) * 100}%`,
    // Desde su centro: una muy fina se hace más gruesa para poder cogerla, y no se va de su sitio.
    transform: `translate(-50%, -50%) rotate(${grados}deg) skewX(${inclinar}deg)`,
  };
  return (
    <>
      {fijo ? (
        <div aria-hidden="true" class={cx(CAJA_A_TRAZOS, 'pointer-events-none')} style={style} />
      ) : (
        <Movible
          t={t}
          m={m}
          capa={capa}
          llevada={(p, d) => ({ ...p, params: movida(p.params!, d) })}
          style={style}
        />
      )}
      <Asas m={m} guia={asas} clave="asa" alCambiar={m.conCapa} />
      {cuales.length > 0 ? (
        <Asas m={m} guia={giro} clave="giro" alCambiar={m.conCapa} fuera={grados} />
      ) : null}
    </>
  );
}

type Params = Record<string, number>;

const CUADRADA: Punto = [1, 1];
/** De las ocho, las de las esquinas. */
const ESQUINAS = ASAS.filter(([x, y]) => x !== 0 && y !== 0);

/**
 * El de una forma. Al revés que una foto, sus esquinas van sueltas y con Mayús guardan la proporción; un
 * código no la suelta nunca, y una línea se coge por sus cabos. Dibujando se ve, pero no tapa: encima de una
 * se empieza otra.
 */
function Figura({
  t,
  m,
  capa,
  tx,
  alFallar,
}: {
  t: T;
  m: HerramientasVivas;
  capa: Paso;
  tx: Transformacion;
  alFallar: () => void;
}): JSX.Element | null {
  const { herramienta: h, figuras } = m;
  // A una curva se le tocan los nudos; a una figura, hasta que se convierte en curvas, lo suyo.
  if (h === 'nodos' ? esDeCurvas(capa) : h !== 'mover' && h !== 'forma' && h !== 'degradado') {
    return null;
  }
  const comunes = { t, m, capa, marco: [tx.w, tx.h] as const };
  const quieta = !figuras.dibujando;
  const recta = esRecta(capa);
  const fija = capa.figura === 'qr';
  return (
    <>
      {h === 'degradado' ? null : (
        <>
          {h === 'mover' || (quieta && !recta) ? (
            <MarcoDeImagen
              {...{ t, m, tx, capa }}
              imagen={CUADRADA}
              fijo={h !== 'mover'}
              asas={recta ? [] : fija ? ESQUINAS : ASAS}
              libre={(mayus) => !fija && !mayus}
              estirar={estirada}
            />
          ) : null}
          {recta && quieta ? <CabosDeLinea {...comunes} /> : null}
        </>
      )}
      <AsasDeFigura {...comunes} {...{ alFallar }} conAsas={quieta && h !== 'degradado'} />
      {h === 'degradado' ? <AsasDeDegradado {...comunes} l={figuras.linea} /> : null}
    </>
  );
}

/** La de los nudos elegidos cuando se manejan todos a la vez. */
function CajaDeNudos({
  t,
  m,
  tx,
  q,
}: {
  t: T;
  m: HerramientasVivas;
  tx: Transformacion;
  q: Params;
}): JSX.Element {
  const capa: Paso = { tipo: 'trazado', params: q };
  const con: HerramientasVivas = {
    ...m,
    conCapa: (como) => m.nudos.llevar((antes) => como({ ...capa, params: antes })?.params ?? null),
  };
  return (
    <div
      class="contents"
      onPointerUp={m.nudos.soltarCaja}
      onPointerCancel={m.nudos.soltarCaja}
      onLostPointerCapture={m.nudos.soltarCaja}
    >
      <MarcoDeImagen
        {...{ t, m: con, tx, capa }}
        imagen={CUADRADA}
        fijo
        libre={(mayus) => !mayus}
        estirar={estirada}
      />
    </div>
  );
}

const DE_LA_SELECCION: ComoVa = { sinCogido: true };

/** Las de llevar la selección a otro sitio. */
function MarcoDeSeleccion({
  m,
  de,
  tx,
}: {
  m: HerramientasVivas;
  de: Mascara;
  tx: Transformacion;
}): JSX.Element {
  const foto: Punto = [tx.ow, tx.oh];
  const q = de.sitio ?? sinMover(...foto);
  return (
    <MarcoEnLaFoto
      {...{ m, tx, q }}
      imagen={foto}
      mueve={DE_LA_SELECCION}
      alCambiar={(como, clave) =>
        m.seleccion.dejar({ ...de, sitio: como(q) }, `seleccion:${clave}`)
      }
    />
  );
}

/** Y las de una copia: se maneja lo que se ve de ella, y no la foto entera de la que sale. */
function MarcoDeCopia({
  t,
  m,
  capa,
  tx,
  pieza,
}: {
  t: T;
  m: HerramientasVivas;
  capa: Paso;
  tx: Transformacion;
  pieza: Pieza;
}): JSX.Element {
  const foto: Punto = [tx.ow, tx.oh];
  const con = (p: Paso, como: (q: Params) => Params): Paso => ({
    ...p,
    params: dePieza(como(aPieza(p.params!, foto, pieza)), foto, pieza),
  });
  const q = aPieza(capa.params!, foto, pieza);
  const centro = aMarco(tx, q.x!, q.y!);
  const c = cajaDeImagen(q, foto, [pieza.w, pieza.h]);
  const claves = clavesDe(m, c, tx);
  return (
    <>
      <MarcoEnLaFoto
        {...{ m, tx, q }}
        imagen={[pieza.w, pieza.h]}
        alCambiar={(como, clave) => m.conCapa((p) => con(p, como), clave)}
      />
      <Movible
        t={t}
        m={m}
        capa={capa}
        forma={{ caja: rodea(claves), claves }}
        llevada={(p, d) =>
          con(p, (x) => {
            const [u, v] = aMarco(tx, x.x!, x.y!);
            const [a, b] = aFoto(tx, u + d[0], v + d[1]);
            return { ...x, x: a, y: b };
          })
        }
        style={{
          left: `${centro[0] * 100}%`,
          top: `${centro[1] * 100}%`,
          transform: 'translate(-50%, -50%)',
        }}
      />
    </>
  );
}

/** Las esquinas de una caja de la foto de partida, sus lados y su centro, en píxeles del marco. */
const clavesDe = (m: HerramientasVivas, c: Caja, tx: Transformacion): Punto[] =>
  [...ASAS.map((asa) => dondeAsa(c, asa)), [c.cx, c.cy] as const].map(([x, y]) =>
    m.ayudas.enPx(aMarco(tx, x / tx.ow, y / tx.oh)),
  );

/** Una caja que va con la foto de partida, y no con el marco: ocho asas, el centro y la de girar. */
function MarcoEnLaFoto({
  m,
  q,
  imagen,
  tx,
  alCambiar,
  mueve,
}: {
  m: HerramientasVivas;
  /** Dónde está, como una capa de imagen. */
  q: Params;
  imagen: Punto;
  tx: Transformacion;
  mueve?: ComoVa | undefined;
  alCambiar: (como: (q: Params) => Params, clave: string) => void;
}): JSX.Element {
  const foto: Punto = [tx.ow, tx.oh];
  const c = cajaDeImagen(q, foto, imagen);
  const alMarco = ([x, y]: Punto): Punto => aMarco(tx, x / tx.ow, y / tx.oh);
  const enPx = (p: Punto): Punto => {
    const [x, y] = aFoto(tx, ...p);
    return [x * tx.ow, y * tx.oh];
  };
  const con =
    (como: (q: Params, a: Punto, mayus: boolean) => Params) =>
    (p: Paso, a: Punto, mayus: boolean): Paso => ({
      ...p,
      params: como(p.params!, enPx(a), mayus),
    });
  const cambiar: HerramientasVivas['conCapa'] = (como, clave) =>
    alCambiar((x) => como({ tipo: 'copia', params: x })?.params ?? x, clave ?? 'sitio');
  const [arriba, centro] = [alMarco(dondeAsa(c, [0, -1])), alMarco([c.cx, c.cy])];
  const grados =
    (Math.atan2((arriba[1] - centro[1]) * tx.h, (arriba[0] - centro[0]) * tx.w) * 180) / Math.PI +
    90;
  const asas: Guia = {
    asas: [
      ...ASAS.map((asa) => ({
        en: alMarco(dondeAsa(c, asa)),
        lleva: con((x, a, mayus) => conAsa(x, foto, imagen, asa, a, mayus)),
        pega: (a: Punto, mayus: boolean) =>
          mayus && asa[0] !== 0 && asa[1] !== 0
            ? {}
            : porSuRecta(
                m,
                alMarco(dondeAsa(c, asa)),
                alMarco(dondeAsa(c, [-asa[0], -asa[1]] as unknown as Asa)),
              )(a),
      })),
      {
        en: centro,
        lleva: con((x, [a, b]) => movida(x, [a / tx.ow - x.x!, b / tx.oh - x.y!])),
        claves: clavesDe(m, c, tx),
      },
    ],
    lineas: [],
  };
  const giro: Guia = {
    asas: [{ en: arriba, lleva: con((x, a, mayus) => conGiro(x, foto, a, mayus)), pega: null }],
    lineas: [],
  };
  return (
    <>
      <svg
        aria-hidden="true"
        viewBox={`0 0 ${tx.w} ${tx.h}`}
        class="pointer-events-none absolute inset-0 h-full w-full overflow-visible"
      >
        <Linea
          puntos={(
            [
              [-1, -1],
              [1, -1],
              [1, 1],
              [-1, 1],
              [-1, -1],
            ] as const
          ).map((asa) => {
            const [x, y] = alMarco(dondeAsa(c, asa));
            return [x * tx.w, y * tx.h];
          })}
        />
      </svg>
      <Asas m={m} guia={asas} clave="sitio" alCambiar={cambiar} mueve={mueve} />
      <Asas m={m} guia={giro} clave="giro" alCambiar={cambiar} fuera={grados} />
    </>
  );
}
