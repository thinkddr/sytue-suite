/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La MESA donde se edita una foto: el lienzo con su zoom, las herramientas al lado y el panel
 * de ajustes y capas. La comparten el editor de la galería (`Editor`) y el de una foto
 * cifrada (`EditorCifrado`); cada uno pone su cabecera y cómo se guarda.
 *
 * Cómo se reparte el trabajo:
 *   1. El retoque se aplica a la foto (`useRetocada`), y a esa la geometría, en un lienzo
 *      «fuente»: cada cosa se rehace solo cuando cambia uno de sus pasos.
 *   2. Los ajustes y las capas se pintan sobre ella en cada cambio (`Pintor`): en la GPU los
 *      de siempre, en CPU casi todo lo demás y en el núcleo de Go los grupos y los efectos,
 *      reducido mientras se arrastra si hace falta.
 */
import type { ComponentChildren, JSX } from 'preact';
import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import type { Locale } from '@sytue/i18n';
import {
  cx,
  Icon,
  IconButton,
  mascaraScrollX,
  Spinner,
  Toolbar,
  useScrollRestante,
  useTablist,
  useUltimo,
  type IconName,
} from '@sytue/ui';
import type { GaleriaDelEditor } from '../client/galeriaDelEditor.js';
import { cargarLetra } from '../editor/encima.js';
import { conGrados } from '../editor/ajustes.js';
import { crudaDe, pixelesDe } from '../editor/geometria.js';
import { medidasReales, PPP_DE_OFICIO } from '../editor/medidas.js';
import { deUnVistazo, Pintor, seleccionRecortada } from '../editor/motor.js';
import type { Rect } from '../editor/cuadriculas.js';
import { cerrarNucleo, usarFotosDe } from '../editor/nucleo.js';
import { LA_DE_PARTIDA } from '../editor/otras.js';
import { piezaDe } from '../editor/marcoDeImagen.js';
import type { Receta } from '../editor/receta.js';
import type { Plano } from '../editor/plano.js';
import { invertida, TODA } from '../editor/seleccion.js';
import { aislada } from '../editor/sueltas.js';
import { lasQueCaben } from '../lib/ayudas.js';
import { CAMPO_TACTIL } from '../lib/tactil.js';
import { acercadaA, ampliada, girada, GIRO_DE_CADA_VEZ } from '../lib/mirada.js';
import type { T } from '../i18n/index.js';
import { Cortina, useComparacion } from './Comparacion.js';
import { BarraDeFrente, MirarAOtroLado } from './DeFrente.js';
import { SobreElLienzo, useNivel, useRecorte } from './MarcoDelRecorte.js';
import { useOtrasFotos } from './OtrasFotos.js';
import {
  BotonDeRecorte,
  OpcionesDeRecorte,
  PanelDeAjustes,
  useAtajosDeEdicion,
} from './PanelDeAjustes.js';
import type { HistorialVivo } from './useHistorial.js';
import { ROTULO_HERRAMIENTA } from './OpcionesDeHerramienta.js';
import { PanelDeCapas } from './PanelDeCapas.js';
import { PanelDeSeleccion } from './PanelDeSeleccion.js';
import { SobreLaMesa } from './SobreLaMesa.js';
import { VISORES_DE_ENTRADA } from './Histograma.js';
import { Informacion, MuestrasALaVista } from './Informacion.js';
import { MedidasDeFigura } from './MedidasDeFigura.js';
import { AyudasALaVista, MedidasALaVista } from './AyudasALaVista.js';
import { MenuDeAyudas } from './MenuDeAyudas.js';
import { MenuDeZoom } from './MenuDeZoom.js';
import { encajadaEn, Navegador, SegundaVista } from './Navegador.js';
import { PanelDeAyudas } from './PanelDeAyudas.js';
import { PanelDeHistorial, type DeLaFoto } from './PanelDeHistorial.js';
import { PanelDeIman } from './PanelDeIman.js';
import { PixelesALaVista } from './PixelesALaVista.js';
import { Reglas, useSitio } from './Reglas.js';
import { useGuias } from './useGuias.js';
import { useMuestras } from './useMuestras.js';
import {
  conNudos,
  DIBUJAN,
  HERRAMIENTAS,
  pinta,
  selecciona,
  useHerramientas,
  type Herramienta,
} from './useHerramientas.js';
import { useAyudas } from './useAyudas.js';
import { useCenyidas } from './useCenyidas.js';
import { useDetalle } from './useDetalle.js';
import { useEncuadrada } from './useEncuadrada.js';
import { useMarco } from './useMarco.js';
import type { MesaViva } from './useMesa.js';
import { useRetocada } from './useRetocada.js';
import { DE_UNA_VEZ, useMirada, type MiradaViva } from './useMirada.js';

/** El lado de la foto mientras se licúa: en este tamaño rehacerla cabe en un fotograma o dos. */
const LADO_AL_LICUAR = 720;

/** El de la foto de una miniatura, que luego se puede recortar. */
const LADO_DE_MINIATURA = 256;

/** Lo que tarda en volver la foto entera después de soltar un mando, en ms. */
const REPOSO = 180;

/** La mesa de una sola foto; la del editor es `useMesa`. */
export function useUnaMesa({
  t,
  persona,
  h,
  bitmap,
  medidas,
  galeria,
  lado,
  deCerca,
  guardar,
}: {
  t: T;
  persona: string;
  h: HistorialVivo;
  bitmap: ImageBitmap | null;
  /** Lo que mide la foto de verdad, si lo que se edita es una copia más pequeña. */
  medidas?: readonly [number, number] | undefined;
  /** De dónde salen las otras fotos que se le pongan. */
  galeria: GaleriaDelEditor;
  /** Hasta dónde se reduce la foto para verla. */
  lado?: number;
  /** Trae la foto con más detalle, de ese lado, si `bitmap` es una copia más pequeña. */
  deCerca?: ((lado: number) => Promise<ImageBitmap>) | undefined;
  guardar: () => void;
}) {
  const { receta, cambiar } = h;
  const caja = useRef<HTMLDivElement>(null);
  const lienzo = useRef<HTMLCanvasElement>(null);
  const pintor = useRef<Pintor | null>(null);
  const [enderezando, setEnderezando] = useState(false);
  const [aviso, setAviso] = useState('');
  const [pestana, setPestana] = useState('ajustes');
  /** Lo que ocupa el sitio de las pestañas mientras está abierto. */
  const [panel, setPanel] = useState<'ayudas' | 'iman' | 'historial' | null>(null);
  const [visores, setVisores] = useState(VISORES_DE_ENTRADA);

  const sinMotor = useRef(() => undefined as void);
  useLayoutEffect(() => {
    sinMotor.current = () => setAviso(t('editor.engineFailed'));
  });
  // Licuando se rehace en cada movimiento: mientras, en pequeño.
  const [licuando, setLicuando] = useState(false);
  const real = useMemo(
    () => bitmap && medidasReales(medidas ?? [0, 0], [bitmap.width, bitmap.height]),
    // eslint-disable-next-line react-hooks/exhaustive-deps -- las medidas, por lo que valen
    [bitmap, medidas?.[0], medidas?.[1]],
  );
  const detalle = useDetalle(bitmap, lado, real, deCerca);
  const {
    cruda,
    foto,
    tarda: retocando,
  } = useRetocada(
    detalle.bitmap,
    licuando ? Math.min(detalle.lado ?? Infinity, LADO_AL_LICUAR) : detalle.lado,
    receta,
    sinMotor,
    real,
    bitmap,
  );
  const { fuente, tarda: midiendo } = useEncuadrada(
    foto,
    receta,
    cruda ? Math.max(cruda.width, cruda.height) : Infinity,
    licuando,
    sinMotor,
  );
  const marco = useMarco({ t, h, fuente, alAvisar: setAviso });
  // Lo que mide de verdad lo que se ve, y no la copia: ni la de mientras se licúa ni la de más detalle.
  const talla = useRef<readonly [number, number] | null>(null);
  if (!fuente) talla.current = null;
  else if (!licuando && real && cruda && foto?.width === cruda.width) {
    const k = real[0] / cruda.width;
    talla.current = [fuente.width * k, fuente.height * k];
  }
  useCenyidas(h, marco.mide, () => sinMotor.current());
  const ayudas = useAyudas({ persona, h, caja, hoja: marco.mide, ppp: marco.ppp });
  const recorte = useRecorte(caja, fuente, marco, ayudas);
  const nivel = useNivel(caja, receta, marco.mide, (grados) =>
    cambiar((r) => conGrados(r, grados)),
  );
  // Comparar no toca la receta: solo cambia lo que enseña el lienzo.
  const comparacion = useComparacion(receta, recorte.recortando);
  const original = comparacion.modo === 'original';
  const reducida = useRef<{ de: ImageBitmap; plano: Plano } | null>(null);
  const pequenya = useMemo(
    () => bitmap && real && crudaDe(bitmap, LADO_DE_MINIATURA, real),
    [bitmap, real],
  );
  /** Cómo quedaría la foto con otra receta, en pequeño. */
  const miniatura = useCallback(
    async (r: Receta) => pequenya && deUnVistazo(pequenya, r),
    [pequenya],
  );
  const herramientas = useHerramientas({
    t,
    persona,
    h,
    caja,
    fuente,
    entera: foto,
    foto: () => {
      if (!bitmap) return null;
      if (reducida.current?.de !== bitmap) {
        reducida.current = { de: bitmap, plano: pixelesDe(crudaDe(bitmap, 512)) };
      }
      return reducida.current.plano;
    },
    ayudas,
    alAvisar: setAviso,
    alLicuar: setLicuando,
  });
  // Con cada foto que llega se pinta otra vez: con la misma receta, pero ya con ella.
  const [llegadas, setLlegadas] = useState(0);
  const suGaleria = useUltimo(galeria);
  const partida = useUltimo(bitmap);
  useLayoutEffect(() => {
    usarFotosDe({
      abrir: (id, l) =>
        id === LA_DE_PARTIDA
          ? Promise.resolve(partida.current && pixelesDe(crudaDe(partida.current, l)))
          : suGaleria.current.abrir(id, l),
      alCambiar: () => setLlegadas((n) => n + 1),
    });
    return () => usarFotosDe(null);
  }, [suGaleria, partida]);
  const sola = herramientas.aislando ? herramientas.elegida : null;
  const vista = useMemo(
    () => ({ ...comparacion.vista(sola === null ? receta : aislada(receta, sola)) }),
    // eslint-disable-next-line react-hooks/exhaustive-deps -- `vista` solo mira el modo
    [receta.pasos, original, sola, llegadas],
  );

  const alPintar = useRef(new Set<() => void>());
  const pintado = useMemo(
    () => ({
      lienzo,
      alPintar: (hace: () => void) => {
        alPintar.current.add(hace);
        return () => void alPintar.current.delete(hace);
      },
    }),
    [],
  );
  useEffect(() => {
    const c = lienzo.current;
    if (!fuente || !c) return;
    pintor.current ??= new Pintor(
      c,
      () => sinMotor.current(),
      () => alPintar.current.forEach((hace) => hace()),
    );
    const p = pintor.current;
    p.cargar(fuente);
    let vivo = true;
    let espera: ReturnType<typeof setTimeout> | undefined;
    // Un pintado por fotograma como mucho: arrastrando llegan varios cambios en cada uno.
    const turno = requestAnimationFrame(() => {
      const aMedias = p.pintar(vista, true);
      const textos = vista.pasos.filter((x) => x.tipo === 'texto' && !x.oculto);
      if (!aMedias && textos.length === 0) return;
      espera = setTimeout(() => {
        void Promise.all(textos.map(cargarLetra)).then(() => {
          if (vivo) p.pintar(vista);
        });
      }, REPOSO);
    });
    return () => {
      vivo = false;
      cancelAnimationFrame(turno);
      clearTimeout(espera);
    };
  }, [fuente, vista]);

  useEffect(() => cerrarNucleo, []);

  /** Lo seleccionado, como se ve y al tamaño de la foto, para pegarlo en otro sitio. */
  const alPortapapeles = async () => {
    const k = h.seleccion;
    if (!bitmap || !k) return;
    setAviso('');
    try {
      // La promesa va dentro: esperarla fuera deja sin permiso, que dura lo que el gesto.
      const hoja = seleccionRecortada(bitmap, receta, k);
      await navigator.clipboard.write([new ClipboardItem({ 'image/png': hoja })]);
      setAviso(t('editor.selCopied'));
    } catch {
      setAviso(t('editor.selNotCopied'));
    }
  };

  const usar = (cual: Herramienta) => {
    if (!fuente) return;
    setPanel(null);
    recorte.cancelar();
    nivel.soltar();
    setAviso(cual === 'grises' ? t('editor.whiteHint') : '');
    herramientas.usar(cual);
    // El punto gris mueve dos deslizadores: se ven moverse.
    if (cual !== 'mover') {
      setPestana(cual === 'grises' ? 'ajustes' : selecciona(cual) ? 'seleccion' : 'capas');
    }
  };
  /** El recorte va solo: con una herramienta o con la línea de enderezar no cabe. */
  const elRecorte = {
    ...recorte,
    alternar: () => {
      // Una vista no tiene más marco que el suyo.
      if (h.deFrente) return;
      herramientas.usar('mover');
      nivel.soltar();
      recorte.alternar();
    },
  };
  /** Desde dónde se mira, que lo sabe la mesa. */
  const v = useRef<MiradaViva | null>(null);
  const alAmpliar = (k: number) => () => v.current?.cambiar((x, c) => ampliada(x, c, x.z * k));
  const alGirar = (signo: number) => () =>
    v.current?.cambiar((x, c) => girada(x, c, x.giro + signo * GIRO_DE_CADA_VEZ));
  /** Lo que mide lo que se pinta: el pincel o, dibujando, la línea. */
  const alEngordar = (k: number) => {
    if (DIBUJAN.includes(herramientas.herramienta)) herramientas.figuras.engordar(k);
    else herramientas.setRadio(Math.min(0.2, Math.max(0.002, herramientas.radio * k)));
  };
  /** Las teclas de los nudos y de la curva que se está dibujando; `false`, no es de ellos. */
  const alNudo = (e: KeyboardEvent): boolean => {
    const { herramienta, pluma, nudos } = herramientas;
    if (!conNudos(herramienta) || (e.target as Element).closest?.(CON_FLECHAS)) return false;
    return (herramienta === 'pluma' && pluma.tecla(e)) || nudos.tecla(e);
  };
  useAtajosDeEdicion(h, elRecorte, {
    guardar,
    antes: (e) => herramientas.figuras.tecla(e) || herramientas.pluma.espacio(e),
    ...(h.deFrente ? {} : { girar: marco.girar }),
    comparar: () => comparacion.alternar('original'),
    soltar: () => {
      if (nivel.trazando) {
        nivel.soltar();
        return true;
      }
      if (herramientas.pintura.anular() || herramientas.seleccion.soltarLazo()) return true;
      if (herramientas.figuras.anular()) return true;
      if (conNudos(herramientas.herramienta)) {
        const { pluma, nudos } = herramientas;
        if (pluma.anular() || pluma.terminar() || nudos.soltar()) return true;
      }
      if (herramientas.herramienta === 'medir' && herramientas.medir.soltar()) return true;
      if (herramientas.herramienta !== 'mover') usar('mover');
      else if (herramientas.aislando) herramientas.setAislando(false);
      else if (herramientas.elegida !== null) herramientas.elegir(null);
      else return false;
      return true;
    },
    teclas: {
      ...Object.fromEntries(HERRAMIENTAS.map((x) => [TECLA[x], () => usar(x)])),
      a: (e) => usar(e.shiftKey ? 'nodos' : 'brocha'),
      '[': () => alEngordar(1 / 1.25),
      ']': () => alEngordar(1.25),
      q: () =>
        herramientas.seleccion.setVista(
          herramientas.seleccion.vista === 'hormigas' ? 'rojo' : 'hormigas',
        ),
      x: herramientas.pintura.alReves,
      ';': ayudas.alternarIman,
      '+': alAmpliar(DE_UNA_VEZ),
      // El mismo, sin Mayús, en los teclados que lo tienen arriba.
      '=': alAmpliar(DE_UNA_VEZ),
      '-': alAmpliar(1 / DE_UNA_VEZ),
      ',': alGirar(-1),
      '.': alGirar(1),
      ...Object.fromEntries(
        Array.from({ length: 10 }, (_, c) => [
          String(c),
          (e: KeyboardEvent) => herramientas.cifra(c, e.shiftKey),
        ]),
      ),
      // La punta gira con las flechas, si no las quiere lo que tiene el foco.
      ...Object.fromEntries(
        [-1, 1].map((k) => [
          k < 0 ? 'arrowleft' : 'arrowright',
          (e: KeyboardEvent) => {
            const h = herramientas.herramienta;
            if (!pinta(h)) return alNudo(e);
            if ((e.target as Element).closest?.(CON_FLECHAS)) return false;
            herramientas.pintura.girar(h, k * (e.shiftKey ? 1 : 15));
            return true;
          },
        ]),
      ),
      arrowup: alNudo,
      arrowdown: alNudo,
      delete: alNudo,
      pageup: alNudo,
      pagedown: alNudo,
      enter: (e) => alNudo(e) || herramientas.seleccion.terminarLazo(),
      backspace: (e) => alNudo(e) || herramientas.seleccion.quitarGolpe(),
    },
    ordenes: {
      a: () => h.seleccionar(TODA),
      d: () => h.seleccionar(undefined),
      'mayus+d': herramientas.seleccion.volver,
      'mayus+i': () => herramientas.seleccion.dejar(invertida(h.seleccion)),
      j: herramientas.duplicar,
      g: herramientas.agrupar,
      'mayus+g': herramientas.desagrupar,
      0: () => v.current?.entera(),
      'alt+0': () => v.current?.aCiento(100),
      ';': () => ayudas.alternar('guias'),
      'mayus+;': ayudas.alternarIman,
      "'": () => ayudas.alternar('cuadricula'),
      'mayus+j': () => herramientas.copiarSeleccion(2),
      // Sin nada seleccionado, copiar es del navegador.
      ...(h.seleccion ? { c: () => void alPortapapeles() } : {}),
    },
  });
  return {
    h,
    galeria,
    caja,
    lienzo,
    fuente,
    miniatura,
    /** El núcleo está en ello, y lo que se ve es lo de antes. */
    tarda: retocando || midiendo || marco.ocupado,
    talla: talla.current,
    v,
    pintado,
    detalle,
    /** Lo que se edita es la foto entera, con sus píxeles. */
    esEntera: !!real && fuente?.width === talla.current?.[0],
    marco,
    recorte: elRecorte,
    /** Y enderezar por una línea, también. */
    nivel: {
      ...nivel,
      alternar: () => {
        recorte.cancelar();
        herramientas.usar('mover');
        nivel.alternar();
      },
    },
    comparacion,
    vista,
    enderezando,
    setEnderezando,
    herramientas,
    ayudas,
    usar,
    alPortapapeles,
    alFallar: () => sinMotor.current(),
    aviso,
    setAviso,
    pestana,
    setPestana,
    panel,
    setPanel,
    /** Abre el historial, o lo cierra. */
    alternarHistorial: () => setPanel((p) => (p === 'historial' ? null : 'historial')),
    visores,
    setVisores,
  };
}
/** Los que ya usan las flechas para lo suyo. */
const CON_FLECHAS = 'input, [role="toolbar"], [role="tablist"], [role="menu"], [role="tree"]';

const TECLA: Record<Herramienta, string> = {
  mover: 'v',
  marco: 'm',
  lazo: 'l',
  varita: 'w',
  brocha: 'a',
  objeto: 'k',
  pintar: 'b',
  borrar: 'e',
  bote: 'g',
  pincel: 'n',
  clonar: 's',
  corregir: 'j',
  dedo: 'd',
  licuar: 'y',
  ojosrojos: 'o',
  grises: 'i',
  texto: 't',
  pluma: 'p',
  nodos: 'Shift+A',
  forma: 'u',
  degradado: 'h',
  medir: 'f',
  ampliar: 'z',
};
const ICONO_DE: Record<Herramienta, IconName> = {
  mover: 'hand',
  marco: 'marquesina',
  lazo: 'lazo',
  varita: 'varita',
  brocha: 'pincelSeleccion',
  objeto: 'objeto',
  pintar: 'pincel',
  borrar: 'goma',
  bote: 'bote',
  pincel: 'pincelAjuste',
  clonar: 'stamp',
  corregir: 'tirita',
  dedo: 'dedo',
  licuar: 'licuar',
  ojosrojos: 'ojoRojo',
  grises: 'cuentagotas',
  texto: 'text',
  pluma: 'pluma',
  nodos: 'nodos',
  forma: 'formas',
  degradado: 'degradado',
  medir: 'ruler',
  ampliar: 'lupa',
};

interface Pestana {
  id: string;
  rotulo: string;
  icono?: IconName;
  contenido: ComponentChildren;
}

const ROTULO_DE_PANEL = {
  iman: 'editor.snapping',
  ayudas: 'editor.aids',
  historial: 'editor.history',
} as const;

export function MesaDeEdicion({
  t,
  locale,
  persona,
  nombre,
  mesa,
  espera,
  fondo,
  deLaFoto,
  mas = [],
  pie,
  class: clase,
}: {
  t: T;
  locale: Locale;
  /** De quién son los filtros propios. */
  persona: string;
  nombre: string;
  mesa: MesaViva;
  /** Lo que ocupa el sitio de la foto mientras no está. */
  espera: ComponentChildren;
  /** Lo que se ve por detrás de una foto con transparencia. */
  fondo?: Record<string, string> | undefined;
  /** Qué se puede hacer con el historial de esta foto. */
  deLaFoto: DeLaFoto;
  /** Pestañas de más en el panel. */
  mas?: readonly Pestana[];
  pie?: ComponentChildren;
  class?: string;
}): JSX.Element {
  const { fuente, recorte, nivel, comparacion, herramientas: m, h, vista, galeria } = mesa;
  const { deFrente, ayudas: a } = mesa;
  const otras = useOtrasFotos({
    t,
    locale,
    h,
    m,
    galeria,
    caja: mesa.caja,
    alAvisar: mesa.setAviso,
    alPoner: () => mesa.setPestana('capas'),
  });
  const cursor = useRef<SVGGElement>(null);
  const enLasReglas = [useRef<SVGPathElement>(null), useRef<SVGPathElement>(null)] as const;
  const barra = useScrollRestante<HTMLDivElement>();
  // No caben todas, y la que se pone con su tecla puede no estar a la vista.
  useEffect(() => {
    const puesta = barra.ref.current?.querySelector('[aria-pressed="true"]');
    puesta?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
  }, [barra.ref, m.herramienta]);
  const { talla } = mesa;
  const forma = talla ? talla[0] / talla[1] : null;
  // Lo que se traza de lado a lado de la mesa se traza con la foto derecha.
  const recta =
    recorte.recortando || nivel.trazando || mesa.enderezando || comparacion.modo === 'cortina';
  const v = useMirada({
    lado: a.hoja[0],
    forma: forma && `${forma} ${deFrente !== null}`,
    recta,
    lupa: m.herramienta === 'ampliar',
    espacio: true,
    alPellizcar: m.anular,
  });
  useLayoutEffect(() => {
    mesa.v.current = v;
  });
  const anchoDeLaMesa = v.hueco.sitio[0];
  const tarjetas = lasQueCaben(a.prefs, anchoDeLaMesa);
  const alNavegador = () => a.alternarTarjeta('navegador', anchoDeLaMesa);
  const alInformar = () => a.alternarTarjeta('informacion', anchoDeLaMesa);
  const { z, x, y, giro } = v.vista;
  const { mirar } = mesa.detalle;
  const [segunda, setSegunda] = useState(false);
  const [deLaSegunda, setDeLaSegunda] = useState(0);
  const alPixel = Math.max(v.alPixel, deLaSegunda);
  useEffect(() => {
    if (forma !== null && v.hueco.ancho > 1) mirar(alPixel);
  }, [forma, alPixel, v.hueco, mirar]);
  const conReglas = a.ver.reglas && giro === 0;
  const sitio = useSitio(v.escenario, mesa.caja, a.hoja[0], [
    v.vista,
    recorte.encaje,
    conReglas,
    forma,
    !fuente,
  ]);
  const guias = useGuias(a, m.enMarco);
  const muestras = useMuestras(a, m.enMarco);

  const laCapa = useMemo(
    () => (m.elegida === null ? null : aislada(h.receta, m.elegida)),
    [h.receta, m.elegida],
  );
  const pestanas: readonly Pestana[] = [
    {
      id: 'ajustes',
      rotulo: t('editor.tabAdjustments'),
      contenido: (
        <PanelDeAjustes
          t={t}
          locale={locale}
          persona={persona}
          h={h}
          marco={mesa.marco}
          nivel={nivel}
          fuente={fuente}
          vista={vista}
          visores={{
            estado: mesa.visores,
            alCambiar: mesa.setVisores,
            capa: laCapa,
            cobertura: m.seleccion.cobertura,
          }}
          alEnderezar={mesa.setEnderezando}
          alSeleccionar={() => mesa.setPestana('seleccion')}
        />
      ),
    },
    {
      id: 'capas',
      rotulo: t('editor.tabLayers'),
      contenido: (
        <PanelDeCapas
          {...{ t, locale, h, m, nombre, galeria, otras }}
          alAvisar={mesa.setAviso}
          alEditarDeFrente={fuente ? mesa.editarDeFrente : null}
        />
      ),
    },
    {
      id: 'seleccion',
      rotulo: t('editor.tabSelection'),
      contenido: (
        <PanelDeSeleccion
          {...{ t, locale, h, m, otras }}
          alAvisar={mesa.setAviso}
          alCopiar={() => void mesa.alPortapapeles()}
          alPonerCapa={() => mesa.setPestana('capas')}
        />
      ),
    },
    // Lo de más es de la foto entera.
    ...(deFrente ? [] : mas),
  ];
  const activa = pestanas.find((p) => p.id === mesa.pestana) ?? pestanas[0]!;
  const tira = useTablist(
    pestanas.map((p) => p.id),
    activa.id,
    mesa.setPestana,
  );

  const seguir = (e: PointerEvent) => {
    if (conReglas) {
      const r = v.escenario.current.getBoundingClientRect();
      const donde = [e.clientX - r.left, e.clientY - r.top] as const;
      for (const [i, marca] of enLasReglas.entries()) {
        marca.current?.toggleAttribute('data-dentro', true);
        marca.current?.setAttribute(
          'transform',
          i === 0 ? `translate(${donde[0]} 0)` : `translate(0 ${donde[1]})`,
        );
      }
    }
    if (fuente && !recorte.recortando) {
      m.medir.sobrevolar(e, m.herramienta === 'medir');
      if (conNudos(m.herramienta)) m.nudos.sobrevolar(e);
      if (m.herramienta === 'pluma') m.pluma.sobrevolar(e);
    }
    const g = cursor.current;
    if (!g || !fuente || !mesa.caja.current) return;
    const [x, y] = m.enMarco(e);
    g.toggleAttribute('data-dentro', x >= 0 && y >= 0 && x <= 1 && y <= 1);
    g.setAttribute('transform', `translate(${x * fuente.width} ${y * fuente.height})`);
  };
  const enLupa = m.herramienta === 'ampliar' && !recorte.recortando && !nivel.trazando;
  const gestos = recorte.recortando ? recorte.gestos : nivel.trazando ? nivel.gestos : m.gestos;
  // Con el marco del recorte suelto, la foto se encoge para que quepa lo de alrededor.
  const parte = 100 * recorte.encaje;
  /** A lo que se puede acercar, en partes del marco. */
  const elegido = m.capa && a.objeto(m.capa)?.caja;
  const cogido = m.seleccion.cobertura && piezaDe(m.seleccion.cobertura, 1, 1);
  const alAcercar = [
    ...(cogido
      ? [
          {
            rotulo: t('editor.zoomToSelection'),
            trozo: [
              cogido.cx - cogido.w / 2,
              cogido.cy - cogido.h / 2,
              cogido.cx + cogido.w / 2,
              cogido.cy + cogido.h / 2,
            ] as const,
          },
        ]
      : []),
    ...(elegido
      ? [
          {
            rotulo: t('editor.zoomToLayer'),
            trozo: elegido.map((en, i) => en / a.hoja[i % 2]!) as unknown as Rect,
          },
        ]
      : []),
  ].map(({ rotulo, trozo }) => ({
    rotulo,
    va: () => v.cambiar((ahora, h) => acercadaA(h, trozo, ahora.giro)),
  }));
  const alSegunda = useCallback(() => setSegunda((si) => !si), []);
  return (
    <div class={cx('flex min-h-0 flex-1 flex-col md:flex-row', clase)}>
      <Toolbar
        ref={barra.ref}
        aria-label={t('editor.tools')}
        aria-orientation="vertical"
        inert={!fuente}
        class={cx(
          'border-border flex shrink-0 overflow-x-auto border-b max-md:py-1 md:[scrollbar-width:none] md:flex-col md:gap-1 md:overflow-x-hidden md:overflow-y-auto md:border-r md:border-b-0 md:p-1.5 md:[&>*]:shrink-0',
          mascaraScrollX(barra.antes, barra.queda),
          !fuente && 'opacity-50',
        )}
        data-scroll-x
      >
        {HERRAMIENTAS.map((x) => (
          <IconButton
            key={x}
            label={t(ROTULO_HERRAMIENTA[x])}
            aria-keyshortcuts={TECLA[x].length > 1 ? TECLA[x] : TECLA[x].toUpperCase()}
            pressed={!recorte.recortando && m.herramienta === x}
            onClick={() => mesa.usar(x)}
          >
            <Icon name={ICONO_DE[x]} />
          </IconButton>
        )).toSpliced(
          1,
          0,
          deFrente ? <></> : <BotonDeRecorte key="recorte" t={t} recorte={recorte} />,
        )}
      </Toolbar>

      {/* oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- ampliar y recorrer la foto; los botones de al lado hacen lo mismo */}
      <div
        ref={v.escenario}
        class={cx(
          'bg-bg-subtle relative min-h-0 flex-1 overflow-hidden max-md:min-h-[45dvh]',
          fuente && 'touch-none',
          v.paseando
            ? 'cursor-grab select-none active:cursor-grabbing [&_*]:cursor-[inherit]!'
            : recorte.recortando || nivel.trazando || m.herramienta !== 'mover'
              ? cx('select-none', enLupa ? 'cursor-zoom-in' : 'cursor-crosshair')
              : z > 1 && 'cursor-grab active:cursor-grabbing',
        )}
        {...v.gestos}
        {...otras.zona}
        onPointerMove={(e) => {
          v.gestos.onPointerMove(e);
          seguir(e);
        }}
      >
        {fuente ? null : (
          <div class="absolute inset-0 flex items-center justify-center">{espera}</div>
        )}
        <div
          class={cx(
            '[container-type:size] absolute inset-3 grid place-items-center',
            conReglas && 'top-8 left-8',
            !fuente && 'hidden',
          )}
        >
          {/* La caja mide lo que la foto encajada, por CSS y sin esperar a medir nada: el
              recorte, los trazos y la cortina salen de sus fracciones. */}
          <div
            ref={v.refHueco}
            class="relative"
            style={talla ? encajadaEn(talla, parte) : undefined}
          >
            <div
              ref={mesa.caja}
              data-giro={giro === 0 ? undefined : giro}
              class="absolute shadow-sm"
              style={{
                width: `${z * 100}%`,
                height: `${z * 100}%`,
                left: `${(0.5 + x - z / 2) * 100}%`,
                top: `${(0.5 + y - z / 2) * 100}%`,
                ...(giro === 0 ? {} : { transform: `rotate(${giro}deg)`, '--giro': `${giro}deg` }),
                ...fondo,
              }}
              {...gestos}
              onDblClick={(e) => {
                const cual = recorte.recortando || nivel.trazando ? null : m.alDoblePulsar(e);
                if (cual) mesa.usar(cual);
              }}
            >
              <canvas
                ref={mesa.lienzo}
                role="img"
                aria-label={nombre}
                class={cx(
                  'block h-full w-full',
                  // Con sus píxeles de verdad, cada uno es un cuadro.
                  mesa.esEntera && v.alPixel >= 2 && '[image-rendering:pixelated]',
                )}
              />
              <Cortina t={t} c={comparacion} fuente={fuente} />
              {fuente ? (
                <AyudasALaVista
                  {...{ t, locale, a }}
                  g={guias}
                  escala={sitio.escala}
                  sueltas={!recorte.recortando && !nivel.trazando && m.herramienta === 'mover'}
                  alAbrir={() => mesa.setPanel('ayudas')}
                />
              ) : null}
              {fuente && !recorte.recortando && !nivel.trazando ? (
                <SobreLaMesa
                  {...{ t, m, fuente, cursor }}
                  receta={h.receta}
                  alFallar={mesa.alFallar}
                />
              ) : null}
              {fuente && tarjetas.informacion ? (
                <MuestrasALaVista
                  {...{ t, a }}
                  s={muestras}
                  sueltas={!recorte.recortando && !nivel.trazando && m.herramienta === 'mover'}
                />
              ) : null}
              {fuente && deFrente && m.herramienta === 'mover' ? (
                <MirarAOtroLado t={t} vista={deFrente} />
              ) : null}
              <SobreElLienzo {...{ t, recorte, nivel }} cuadricula={mesa.enderezando} />
              {fuente ? (
                <MedidasALaVista {...{ locale, a }} medir={m.medir} escala={sitio.escala} />
              ) : null}
            </div>
          </div>
        </div>
        {fuente && conReglas ? (
          <Reglas
            {...{ t, locale, a, sitio }}
            g={guias}
            elegida={m.capa ? a.objeto(m.capa)?.caja : undefined}
            marcas={enLasReglas}
          />
        ) : null}
        {fuente && a.ver.pixeles ? <PixelesALaVista v={v} hoja={a.hoja} /> : null}
        {v.marca ? <MarcaDeLupa v={v} /> : null}
        {deFrente ? <BarraDeFrente t={t} vista={deFrente} /> : null}
        {fuente && talla && segunda ? (
          <SegundaVista
            {...{ t, locale, talla, fondo }}
            de={mesa.pintado}
            lado={a.hoja[0]}
            ppp={mesa.marco.ppp || PPP_DE_OFICIO}
            alMirar={setDeLaSegunda}
            alCerrar={alSegunda}
          />
        ) : null}
        {fuente && forma && tarjetas.navegador ? (
          <Navegador
            {...{ t, locale, v, a, forma, fondo, recta }}
            de={mesa.pintado}
            alCerrar={alNavegador}
          />
        ) : null}
        {fuente && tarjetas.informacion ? (
          <Informacion
            {...{ t, locale, v, a }}
            s={muestras}
            de={mesa.pintado}
            caja={mesa.caja}
            ppp={mesa.marco.ppp || PPP_DE_OFICIO}
            receta={h.receta}
            alCerrar={alInformar}
          />
        ) : null}
        {mesa.tarda ? (
          <p
            role="status"
            // Lo que se hace en un momento no llega a decirse.
            class={cx(
              'bg-surface border-border-subtle text-text-muted pointer-events-none absolute left-1/2 flex -translate-x-1/2 [animation:sytue-fade-in_200ms_500ms_both] items-center gap-2 rounded-md border px-3 py-1.5 text-xs shadow-[var(--shadow-xs)]',
              deFrente ? 'top-16' : 'top-3',
            )}
          >
            <Spinner size={14} label={t('editor.working')} />
            {t('editor.working')}
          </p>
        ) : null}
        {fuente ? (
          <div
            data-tarjeta
            class={cx(
              'bg-surface border-border-subtle absolute right-3 bottom-3 flex items-center rounded-md border shadow-[var(--shadow-xs)]',
              // En un teléfono taparía el asa de la esquina.
              recorte.recortando && 'pointer-coarse:hidden',
            )}
          >
            <MenuDeAyudas {...{ t, a }} alAbrir={mesa.setPanel} />
            <MenuDeZoom
              {...{ t, locale, v, alAcercar, recta }}
              ppp={mesa.marco.ppp || PPP_DE_OFICIO}
              tarjetas={[
                {
                  rotulo: t('editor.navigator'),
                  puesta: tarjetas.navegador,
                  alCambiar: alNavegador,
                },
                { rotulo: t('editor.secondView'), puesta: segunda, alCambiar: alSegunda },
                {
                  rotulo: t('viewer.info'),
                  puesta: tarjetas.informacion,
                  alCambiar: alInformar,
                },
              ]}
            />
          </div>
        ) : null}
      </div>

      {/* Hasta que llega la foto, apagado: al llegar se abre su receta guardada, y lo que
          se hubiera tocado antes se perdía sin avisar. */}
      <aside
        inert={!fuente}
        class={cx(
          'border-border flex w-full flex-col border-t max-md:min-h-0 max-md:shrink md:w-80 md:shrink-0 md:border-t-0 md:border-l',
          !fuente && 'opacity-50',
        )}
      >
        {mesa.panel ? (
          <div class="border-border flex shrink-0 items-center justify-between gap-2 border-b py-1 pr-2 pl-4">
            <h2 class="text-sm font-semibold">{t(ROTULO_DE_PANEL[mesa.panel])}</h2>
            <IconButton size="sm" label={t('viewer.close')} onClick={() => mesa.setPanel(null)}>
              <Icon name="close" size={16} />
            </IconButton>
          </div>
        ) : (
          /* oxlint-disable-next-line jsx-a11y/interactive-supports-focus -- la parada de Tab es la pestaña activa, no la tira */
          <div
            role="tablist"
            onKeyDown={tira.onKeyDown}
            class="border-border flex shrink-0 border-b"
          >
            {pestanas.map((p) => (
              <button
                key={p.id}
                type="button"
                {...tira.tab(p.id)}
                class={cx(
                  CAMPO_TACTIL,
                  'sytue-focus-ring flex min-w-0 flex-auto items-center justify-center gap-1.5 border-b-2 px-2 py-2.5 text-center text-xs font-medium transition-colors',
                  p === activa
                    ? 'border-primary text-text font-semibold'
                    : 'text-text-muted hover:bg-bg-subtle hover:text-text border-transparent',
                )}
              >
                {p.icono ? <Icon name={p.icono} size={12} /> : null}
                <span class="truncate">{p.rotulo}</span>
              </button>
            ))}
          </div>
        )}
        <div class="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto p-4">
          <OpcionesDeRecorte
            t={t}
            locale={locale}
            recorte={recorte}
            cobertura={m.seleccion.cobertura}
          />
          {mesa.panel === 'iman' ? (
            <PanelDeIman {...{ t, locale, a }} />
          ) : mesa.panel === 'ayudas' ? (
            <PanelDeAyudas {...{ t, locale, a }} g={guias} />
          ) : mesa.panel === 'historial' ? (
            <PanelDeHistorial {...{ t, locale, mesa, deLaFoto }} />
          ) : (
            <div {...tira.panel} class="flex flex-col gap-4">
              {activa.contenido}
            </div>
          )}
          <p role="status" aria-live="polite" class="text-text-muted text-xs empty:hidden">
            {mesa.aviso}
          </p>
          {pie}
        </div>
      </aside>
      {otras.dialogo}
      {m.figuras.midiendo ? (
        <MedidasDeFigura
          {...{ t, a }}
          {...m.figuras.midiendo}
          alAplicar={m.figuras.medida}
          alCerrar={m.figuras.dejarDeMedir}
        />
      ) : null}
    </div>
  );
}

/** Lo que se marca con la lupa. */
function MarcaDeLupa({ v }: { v: MiradaViva }): JSX.Element {
  const [x0, y0, x1, y1] = v.marca!;
  const [r, s] = [v.refHueco, v.escenario].map((x) => x.current.getBoundingClientRect());
  return (
    <div
      aria-hidden="true"
      class="border-primary bg-primary/10 pointer-events-none absolute border"
      style={{
        left: `${r!.left + r!.width / 2 - s!.left + Math.min(x0, x1)}px`,
        top: `${r!.top + r!.height / 2 - s!.top + Math.min(y0, y1)}px`,
        width: `${Math.abs(x1 - x0)}px`,
        height: `${Math.abs(y1 - y0)}px`,
      }}
    />
  );
}
