/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo se está mirando el documento: el papel de noche o sepia, el giro de la vista, lo
 * hallado al buscar, con qué dibuja cada herramienta, por dónde se ha pasado y qué se puede
 * deshacer. Nada de esto está en el PDF ni sale en lo que se descarga o se imprime.
 *
 * Va por contexto para que la cinta, los paneles y las hojas lo lean sin llenar `PdfApp`
 * de props. Fyne: `vista.go`.
 */
import { createContext } from 'preact';
import { useCallback, useContext, useRef, useState } from 'preact/hooks';
import { brand, themeColors } from '@sytue/config';
import { haySuperposicionAbierta, preguntarEnEditor } from '@sytue/ui';
import type { DocsKey, DocsT } from '../i18n';
import { fijarPersona, guardar, leer } from '../editor/recuerdos';
import { rectEnSVG, type Contenido, type Pagina } from './api';
import { SIN_BUSQUEDA, type Busqueda, type TandaBuscada } from './busqueda';
import type { ZonaEncontrada } from './censurarBusqueda';
import type { FuentePdf } from './fuente';
import { acotarLetra } from './columna';
import type { SitioDeImprenta } from './imprenta';
import type { Medidas } from './marcasDeRellenar';
import { CUADRICULA, iman, vistaDeReglas, type Eje, type Guia, type VistaDeReglas } from './reglas';
import { useVentanas } from './ventanas';
import {
  alCoger,
  conTrazo,
  guardarSeguir,
  guardarTrazos,
  leerSeguir,
  leerTrazos,
  trazoDe,
  type Trazo,
  type Trazos,
} from './trazoDeHerramienta';
import { crearTintas } from './vistaEnTintas';
import {
  leerSitios,
  saltar,
  SIN_RASTRO,
  type ModoDeLectura,
  type Rastro,
  type SelloPuesto,
} from './visor';

export const MODOS_DE_LECTURA: readonly ModoDeLectura[] = ['normal', 'sepia', 'noche'];

export type DialogoDeVista =
  | 'paginas'
  | 'dividir'
  | 'recomponer'
  | 'rotulos'
  | 'imagenes'
  | 'exportar'
  | 'enImagenes'
  | 'resumen'
  | 'imprimir'
  | 'recuento'
  | 'transiciones'
  | 'acciones'
  | 'buscarEnVarios';

/** Lo que hace una tecla y vive en los mandos de la vista (`MandosDeVista`). */
export type AccionDeVista =
  | 'atras'
  | 'adelante'
  | 'deshacer'
  | 'hallazgoSiguiente'
  | 'hallazgoAnterior'
  | 'buscarEnVarios'
  | 'columna'
  | 'comentarios'
  | 'soloLaHoja';

/** Lo hallado al buscar y por cuál se va. */
export interface Hallazgos {
  lista: ZonaEncontrada[];
  cual: number;
  /** Se ha vuelto a buscar porque cambió el documento: no se va a él. */
  quieto?: boolean;
}

type Estilo = Record<string, string>;

/** Las letras de «Leer en una columna»: las del tema que va con su papel, y no con la interfaz. */
const letras = (tema: 'light' | 'dark', background: string): Estilo => ({
  background,
  colorScheme: tema,
  color: themeColors[tema].text,
  '--columna-suave': themeColors[tema]['text-muted'],
  '--columna-raya': themeColors[tema].border,
  '--columna-raya-fuerte': themeColors[tema]['border-strong'],
  '--columna-enlace': brand.accent[tema === 'dark' ? 200 : 700],
  '--sytue-focus-ring': themeColors[tema]['focus-ring'],
});

/** El papel como se ve: el de la hoja, el dibujo del motor y la columna. En Fyne, `pintarPapel`. */
const PAPEL: Record<ModoDeLectura, { hoja: Estilo; dibujo: Estilo; columna: Estilo }> = {
  normal: { hoja: {}, dibujo: {}, columna: letras('light', '#ffffff') },
  sepia: {
    hoja: { background: '#f4ecd8' },
    dibujo: { mixBlendMode: 'multiply' },
    columna: letras('light', '#f4ecd8'),
  },
  // El giro de tono devuelve los colores a su sitio: sin él, un enlace azul sale naranja.
  noche: {
    hoja: { background: '#1a1a1a' },
    dibujo: { background: '#fff', filter: 'invert(0.9) hue-rotate(180deg)' },
    columna: letras('dark', '#1a1a1a'),
  },
};

/** Cuánto amplía la lupa, sobre el zoom que haya. */
export const AUMENTOS = [2, 3, 4, 6, 8];

/** A cuántos píxeles de una guía o de la cuadrícula cae en ella lo que se arrastra. */
const CERCA = 6;

/** `documento`: del que se recuerda el sitio; vacío, no se apunta. */
/** Lo del diálogo de recortar, que se cierra para dibujar la zona en la hoja. */
export interface Recorte {
  /** «izquierda,abajo,derecha,arriba», en puntos. */
  margenes: string;
  /** Cuál de las cajas de la página; vacío, la de lo que se ve. */
  caja: string;
  paginas: string;
}
export const RECORTE: Recorte = { margenes: '20,20,20,20', caja: '', paginas: '' };

export function useVistaPdf(persona: string, documento: string) {
  // Lo recordado es de quien mira, y se lee al montar: la persona, antes que nada.
  useState(() => fijarPersona(persona));
  const [modo, setModo] = useState<ModoDeLectura>(() => {
    const m = leer('pdfModo') as ModoDeLectura;
    return MODOS_DE_LECTURA.includes(m) ? m : 'normal';
  });
  /** Donde se dejó. El zoom sale de aquí al montar: puesto después, lo pisa el que cabe. */
  const [sitio] = useState(() =>
    leerSitios(leer('pdfSitios')).find((s) => s.documento === documento),
  );
  const ventanas = useVentanas(sitio);
  const [giro, setGiro] = useState(0);
  /** «Leer en una columna», y el tamaño de su letra: 1 es la de la interfaz. */
  const [columna, setColumna] = useState(sitio?.columna === true);
  const [letra, setLetra] = useState(sitio?.letra ?? 1);
  const [dialogo, setDialogo] = useState<DialogoDeVista | null>(null);
  /** Lo que se ha pedido por su nombre dentro del diálogo o el panel que se abre (`llevarA`). */
  const [apartado, setApartado] = useState<DocsKey | null>(null);
  /** Los comentarios, fuera de la vista: en el documento siguen. */
  const [sinComentarios, setSinComentarios] = useState(false);
  /** Lo que se señala en una página, desde los paneles de imprenta y de acciones. */
  const [senalado, setSenalado] = useState<SitioDeImprenta | null>(null);
  /** Lo de ver las páginas como saldrán impresas. */
  const [tintas] = useState(crearTintas);
  const [busqueda, setBusqueda] = useState<Busqueda>(SIN_BUSQUEDA);
  /** Lo último encontrado en varios documentos, por si se cierra su diálogo. Solo en memoria. */
  const enVarios = useRef<TandaBuscada | null>(null);
  const [hallazgos, setHallazgos] = useState<Hallazgos>({
    lista: [],
    cual: 0,
  });
  /** Con qué dibuja cada herramienta, y si sigue puesta tras comentar. */
  const [trazos, setTrazos] = useState(leerTrazos);
  const [seguir, setSeguir] = useState(leerSeguir);
  const [rastro, setRastro] = useState<Rastro>(SIN_RASTRO);
  const [presentando, setPresentando] = useState(false);
  /** Cuál de `VELOCIDADES_DE_BAJADA`, si el documento está bajando solo. */
  const [bajada, setBajada] = useState<number | null>(null);
  /** Se está dibujando en la hoja la zona que se queda al recortar. */
  const [cortando, setCortando] = useState(false);
  const [recorte, setRecorte] = useState(RECORTE);
  const [reglas, setReglas] = useState<VistaDeReglas>(() => vistaDeReglas(leer('pdfReglas')));
  const [guias, setGuias] = useState<Guia[]>([]);
  const ultimaGuia = useRef(0);
  const [lupa, setLupa] = useState(false);
  const [varios, setVarios] = useState(false);
  const [aumento, setAumento] = useState(
    () => AUMENTOS.find((n) => n === leer('pdfLupa')) ?? AUMENTOS[0]!,
  );
  /** La versión que dejó el último cambio y la de antes, si aún se puede volver a ella. */
  const [cambio, setCambio] = useState<{
    dejada: number;
    previa: number;
    /** Lo que se dijo al hacerlo: junto a eso se ofrece deshacerlo. */
    aviso: string;
  } | null>(null);
  const [sello, setSello] = useState<{ responder: (v: SelloPuesto | null) => void } | null>(null);
  const [soloLaHoja, setSoloLaHoja] = useState(false);
  const acciones = useRef<Partial<Record<AccionDeVista, () => void>>>({});

  const anotarCambio = useCallback(async (fuente: FuentePdf, aviso: string) => {
    setCambio(null);
    try {
      const [dejada, previa] = (await fuente.versiones.listar()).versions;
      if (dejada && previa) setCambio({ dejada: dejada.version, previa: previa.version, aviso });
    } catch {
      // Sin la lista no se ofrece deshacer; sigue estando «Versiones».
    }
  }, []);

  /** A qué tamaño se han dejado las marcas de rellenar. */
  const medidasDeMarca = useRef<Medidas>({});
  const elDe = useCallback((h: string) => trazoDe(trazos, h), [trazos]);
  const cambiarTrazos = (nuevos: Trazos) => {
    setTrazos(nuevos);
    guardarTrazos(nuevos);
  };

  const girar = (nuevo: number) => {
    if (nuevo === giro) return;
    ventanas.anclar();
    setGiro(nuevo);
  };
  const deLado = giro % 180 !== 0;
  const paso = reglas.cuadricula ? CUADRICULA[reglas.unidad].paso : 0;
  return {
    modo,
    ponerModo: (m: ModoDeLectura) => {
      setModo(m);
      guardar('pdfModo', m === 'normal' ? null : m);
    },
    papel: PAPEL[modo],
    /** El modo lectura: ni la cinta ni el panel. */
    soloLaHoja,
    setSoloLaHoja,
    documento,
    sitio,
    ventanas,
    giro,
    girar,
    /** La página como se ve, para calcular el zoom que cabe. */
    girada: <T extends { ancho: number; alto: number }>(p: T): T =>
      deLado ? { ...p, ancho: p.alto, alto: p.ancho } : p,
    /** Gira la hoja en su sitio; los márgenes negativos le devuelven el hueco que ocupa. */
    enSuSitio: (ancho: number, alto: number): Estilo =>
      giro === 0
        ? {}
        : {
            transform: `rotate(${giro}deg)`,
            ...(deLado
              ? { marginBlock: `${(ancho - alto) / 2}px`, marginInline: `${(alto - ancho) / 2}px` }
              : {}),
          },
    columna,
    setColumna,
    letra,
    cambiarLetra: (delta: number) => setLetra((n) => acotarLetra(n + delta)),
    dialogo,
    setDialogo,
    apartado,
    setApartado,
    senalado,
    setSenalado,
    tintas,
    busqueda,
    setBusqueda,
    enVarios,
    hallazgos,
    setHallazgos,
    sinComentarios,
    setSinComentarios,
    trazoDe: elDe,
    ponerTrazo: (h: string, cambio: Partial<Trazo>) => cambiarTrazos(conTrazo(trazos, h, cambio)),
    cogida: (h: string) => {
      const suyos = alCoger(trazos, h);
      if (suyos !== trazos) cambiarTrazos(suyos);
    },
    seguir,
    ponerSeguir: (si: boolean) => {
      setSeguir(si);
      guardarSeguir(si);
    },
    medidasDeMarca,
    rastro,
    setRastro,
    /** Un salto a otra página: se apunta para poder volver, y deja de bajar solo. */
    salto: (desde: number, hacia: number) => {
      setBajada(null);
      setRastro((r) => saltar(r, desde, hacia));
    },
    presentando,
    setPresentando,
    bajada,
    setBajada,
    cortando,
    setCortando,
    recorte,
    ponerRecorte: (algo: Partial<Recorte>) => setRecorte((antes) => ({ ...antes, ...algo })),
    lupa,
    setLupa,
    /** «Elegir varios»: cada toque suma o quita, como con Mayús (`ElegirVarios`). */
    varios,
    setVarios,
    aumento,
    ponerAumento: (n: number) => {
      setAumento(n);
      guardar('pdfLupa', n);
    },
    reglas,
    ponerReglas: (cambia: Partial<VistaDeReglas>) => {
      // Se mide sobre la hoja derecha.
      if (cambia.finas === undefined) girar(0);
      const v = { ...reglas, ...cambia };
      setReglas(v);
      guardar('pdfReglas', v);
    },
    guias,
    ponerGuia: (g: Omit<Guia, 'id'>) =>
      setGuias((prev) => [...prev, { ...g, id: ++ultimaGuia.current }]),
    /** La lleva a otro sitio; `null` la quita. */
    moverGuia: (id: number, en: number | null) =>
      setGuias((prev) =>
        en === null
          ? prev.filter((g) => g.id !== id)
          : prev.map((g) => (g.id === id ? { ...g, en } : g)),
      ),
    quitarGuias: () => setGuias([]),
    /** Cuánto se corre lo que pasa por esos puntos de la página para caer en una guía o en
     * la cuadrícula; nada si está lejos o no se ajusta. */
    iman: (pagina: number, zoom: number, puntos: readonly [number, number][]): [number, number] => {
      if (!reglas.ajustar || giro !== 0) return [0, 0];
      const eje = (cual: Eje, k: 0 | 1): number =>
        iman(
          puntos.map((q) => q[k]),
          guias.filter((g) => g.pagina === pagina && g.eje === cual).map((g) => g.en),
          paso,
          CERCA / zoom,
        );
      return [eje('x', 0), eje('y', 1)];
    },
    /** Dónde queda una guía que se suelta ahí: a ella solo la llama la cuadrícula. */
    guiaEn: (en: number, zoom: number): number =>
      en + (reglas.ajustar ? iman([en], [], paso, CERCA / zoom) : 0),
    cambio,
    setCambio,
    anotarCambio,
    sello,
    /** Qué sello se pone: lo pregunta su diálogo, que recuerda los propios. */
    pedirSello: () =>
      new Promise<SelloPuesto | null>((responder) => {
        setSello({
          responder: (v) => {
            setSello(null);
            responder(v);
          },
        });
      }),
    acciones,
    /** Con una capa delante, las teclas son suyas. */
    hacer: (que: AccionDeVista) => {
      if (!haySuperposicionAbierta()) acciones.current[que]?.();
    },
  };
}

/** Por dónde se abre: donde se dejó y, si no se había leído, donde diga el documento. */
export const paginaAlAbrir = (sitio: { pagina: number } | undefined, c: Contenido): number =>
  sitio?.pagina ?? (c.apertura?.pagina ?? 0) + 1;

export type VistaPdf = ReturnType<typeof useVistaPdf>;

/** Sin estudio alrededor (una pieza suelta en una prueba) no hay vista que valga. */
export const VistaContext = createContext<VistaPdf | null>(null);
export const useVista = (): VistaPdf | null => useContext(VistaContext);

/** El sello que se pide desde la hoja; sin el diálogo montado, el campo de siempre. */
export const pedirSello = (vista: VistaPdf | null, t: DocsT): Promise<SelloPuesto | null> =>
  vista
    ? vista.pedirSello()
    : preguntarEnEditor({
        mensaje: t('pdf.prompt.stamp'),
        valor: t('pdf.stamp.default'),
      }).then((texto) => (texto?.trim() ? { texto } : null));

/** Lo que señalan los paneles de imprenta y de acciones, enmarcado. */
export function Senalado({ pagina }: { pagina: Pagina }) {
  const s = useVista()?.senalado;
  if (!s?.rect || s.pagina !== pagina.numero - 1) return null;
  const c = rectEnSVG(pagina, s.rect);
  return (
    <svg
      class="pointer-events-none absolute inset-0 h-full w-full"
      viewBox={`0 0 ${pagina.ancho} ${pagina.alto}`}
      aria-hidden="true"
    >
      <rect
        data-senalado
        x={c.x - 2}
        y={c.y - 2}
        width={c.ancho + 4}
        height={c.alto + 4}
        fill="none"
        stroke="var(--color-danger)"
        stroke-width={2}
        vector-effect="non-scaling-stroke"
      />
    </svg>
  );
}

/** Lo hallado al buscar, sobre su página. El que se está mirando, más fuerte. */
export function Resaltes({ pagina }: { pagina: Pagina }) {
  const vista = useVista();
  if (!vista) return null;
  const { lista, cual } = vista.hallazgos;
  const zonas = lista.flatMap((h, i) =>
    h.pagina === pagina.numero - 1 && !(vista.sinComentarios && h.encima)
      ? h.zonas.map((z) => ({ z, i }))
      : [],
  );
  if (zonas.length === 0) return null;
  return (
    <svg
      class="pointer-events-none absolute inset-0 h-full w-full"
      viewBox={`0 0 ${pagina.ancho} ${pagina.alto}`}
      aria-hidden="true"
    >
      {zonas.map(({ z, i }, k) => {
        const c = rectEnSVG(pagina, z);
        return (
          <rect
            key={k}
            data-hallazgo={i === cual ? 'actual' : ''}
            x={c.x}
            y={c.y}
            width={c.ancho}
            height={c.alto}
            fill="var(--color-warning)"
            fill-opacity={i === cual ? 0.4 : 0.2}
            stroke={i === cual ? 'var(--color-warning-text)' : 'none'}
            stroke-width={1.5}
          />
        );
      })}
    </svg>
  );
}
