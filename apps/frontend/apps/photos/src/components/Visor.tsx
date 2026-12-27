/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El visor a pantalla completa. Lo comparten la galería, los álbumes, las parecidas y las
 * fotos cifradas (`VisorCifrado`), y vive aparte de `PhotosApp.tsx` para que la página de
 * álbumes, que abre las cifradas, no arrastre la galería entera.
 */
import { Fragment, type ComponentChildren, type JSX } from 'preact';
import {
  useCallback,
  useEffect,
  useId,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from 'preact/hooks';
import {
  Button,
  Dropdown,
  Glifo,
  Icon,
  IconButton,
  Input,
  MenuItem,
  MenuSeparator,
  ShortcutsModal,
  cx,
  formatBytes,
  FlechasTira,
  mascaraScrollX,
  useDialogToasts,
  useMobileBack,
  usePrompt,
  useScrollRestante,
  useUltimo,
} from '@sytue/ui';
import { formatDateTime, translate, type Locale } from '@sytue/i18n';
import { driveFileUrl } from '@sytue/config';
import { AvisoIACifrada } from '@sytue/shell/vault';
import {
  anyadirAlAlbum,
  crearAlbum,
  describirFoto,
  foto as pedirFoto,
  guardarDescripcion,
  guardarReceta,
  obtenerReceta,
  preguntarFoto,
  textoAlternativo,
  urlDeExportacion,
  urlDeFoto,
  urlDelOriginal,
  type FormatoExportacion,
  type Foto,
} from '../client/photosApi.js';
import { girada } from '../editor/ajustes.js';
import { saltoVisor, type PosicionVisor } from '../lib/posicionVisor.js';
import { accionDelVisor, gruposDeAtajos } from '../lib/atajos.js';
import {
  conEtiqueta,
  conPropuestas,
  MAX_ETIQUETAS,
  mismasEtiquetas,
  type CambioDeEtiqueta,
} from '../lib/etiquetas.js';
import {
  copiarImagen,
  imagenParaIA,
  nombreReducido,
  REDUCIDAS,
  reducir,
  sabeCopiarImagen,
} from '../lib/imagenLocal.js';
import { megapixeles, tipoDeFoto, useToma } from '../lib/fichaDeFoto.js';
import { textoDeToma } from '../lib/toma.js';
import { ordenDelPase, siguienteDelPase } from '../lib/pase.js';
import { RecetasEnLote, type RecetaCambiada } from '../lib/recetasEnLote.js';
import { SEGUNDOS_PASE, useVista, type Pase } from '../lib/vista.js';
import { CAMPO_TACTIL } from '../lib/tactil.js';
import { RUTA, rutaDelEditor } from '../lib/ruta.js';
import { textoDeFallo } from '../lib/fallo.js';
import type { useT } from '../i18n/index.js';
import {
  obtenerFondoLienzo,
  guardarFondoLienzo,
  estilosFondoLienzo,
  FONDOS_DISPONIBLES,
  type FondoLienzo,
} from '../lib/fondoLienzo.js';
import { MuestraFondo } from './MuestraFondo.js';
import { ContadorVisor, EscenarioVisor } from './EscenarioVisor.js';
import { EstadoDeAlbumes, useAlbumesDeMenu } from './Lote.js';

/**
 * El visor: un `<dialog>` NATIVO a pantalla completa con la variante `grande`.
 * `showModal()` trae de serie el foco atrapado, Esc para cerrar y el fondo
 * inerte; las flechas pasan de foto. Se monta solo mientras está abierto, así
 * que la imagen grande no se pide hasta que alguien la quiere ver.
 */
/**
 * Pide la variante grande de las fotos de al lado mientras se mira una. Medido en el arnés
 * a 1440 con la red local: sin esto, cada flecha esperaba a que llegara y se decodificara
 * la foto siguiente; con una red de verdad, eso es el hueco en blanco entre dos fotos.
 * La caché del navegador hace el resto: la URL es la misma que pide el `<img>`.
 *
 * ponytail: solo la anterior y la siguiente; con el pase automático o a golpe de flecha
 * no hace falta más, y cada una son cientos de KB.
 */
function precargar(fotos: (Foto | undefined)[]): void {
  for (const f of fotos) {
    if (!f) continue;
    const i = new Image();
    i.decoding = 'async';
    i.src = urlDeFoto(f, 'grande');
    void i.decode().catch(() => undefined);
  }
}

/**
 * Dónde se pulsó al pedir el tamaño real, por escenario: el punto en fracciones de la foto
 * encajada y dónde quedaba dentro del escenario. Fuera del componente porque se escribe en
 * el clic y se lee en el efecto siguiente, y el compilador de React no deja mutar refs ni
 * el DOM desde el cuerpo de un componente.
 */
const ANCLAS = new WeakMap<HTMLElement, { fx: number; fy: number; vx: number; vy: number }>();

function anclar(img: HTMLElement | null, c: HTMLElement | null, e?: MouseEvent): void {
  if (!img || !c) return;
  const r = img.getBoundingClientRect();
  const rc = c.getBoundingClientRect();
  const px = e ? e.clientX : r.left + r.width / 2;
  const py = e ? e.clientY : r.top + r.height / 2;
  ANCLAS.set(c, {
    fx: (px - r.left) / Math.max(r.width, 1),
    fy: (py - r.top) / Math.max(r.height, 1),
    vx: px - rc.left,
    vy: py - rc.top,
  });
}

/** Ya a tamaño real: el punto pulsado, de vuelta bajo el puntero. */
function irAlAncla(img: HTMLElement | null, c: HTMLElement | null): void {
  const a = c ? ANCLAS.get(c) : undefined;
  if (!a || !img || !c) return;
  c.scrollLeft = a.fx * img.offsetWidth - a.vx;
  c.scrollTop = a.fy * img.offsetHeight - a.vy;
  ANCLAS.delete(c);
}

/**
 * Descarga por un enlace efímero. La exportación trae su nombre en `Content-Disposition`;
 * una variante o una foto descifrada en memoria no, y hay que dárselo.
 */
export function descargar(url: string, nombre = ''): void {
  const a = document.createElement('a');
  a.href = url;
  a.download = nombre;
  document.body.appendChild(a);
  a.click();
  a.remove();
}

/**
 * LA FICHA SE PUEDE ESTIRAR, Y SE RECUERDA.
 *
 * Nacía con 18rem —252 px— y dentro hay una descripción escrita por el asistente
 * y una lista de etiquetas: con la columna de la izquierda ocupando lo que pide
 * «Fecha de subida (sin fecha EXIF)», al valor le quedaban unos cincuenta
 * píxeles y las palabras se partían letra a letra («11 de septi embr e de»).
 *
 * Se guarda en `localStorage` y no en el servidor porque es una preferencia de
 * ESTA pantalla en ESTE navegador, como el ancho de una barra lateral en
 * cualquier escritorio: no merece un viaje ni un campo en el perfil.
 *
 * Dos medidas y no una: en escritorio la ficha va a la derecha y lo que se
 * ajusta es el ANCHO; en móvil va debajo y es el ALTO. Compartir número entre
 * las dos daría una ficha de 600 px de alta en un teléfono.
 */
export const FICHA_ANCHO = { clave: 'sytue.fotos.ficha.ancho', min: 240, max: 720, defecto: 340 };
export const FICHA_ALTO = { clave: 'sytue.fotos.ficha.alto', min: 160, max: 560, defecto: 260 };

export function leerMedida({ clave, min, max, defecto }: typeof FICHA_ANCHO): number {
  if (typeof localStorage === 'undefined') return defecto;
  const n = Number(localStorage.getItem(clave));
  return Number.isFinite(n) && n > 0 ? Math.min(Math.max(n, min), max) : defecto;
}

/** Descarga algo que ya está en memoria y suelta su URL cuando el navegador la ha leído. */
export function descargarBlob(blob: Blob, nombre: string): void {
  const url = URL.createObjectURL(blob);
  descargar(url, nombre);
  setTimeout(() => URL.revokeObjectURL(url), 60_000);
}

/**
 * De dónde sale una foto que el servidor no puede ver (la galería cifrada). Con ella, el
 * visor no pide nada fuera del dispositivo por su cuenta y esconde lo que necesita al
 * servidor: girar, describir y las parecidas. Preguntar está: lo manda la persona, con la
 * foto reducida y el aviso de que sale del cifrado (ADR 0098).
 */
export interface FuentePrivada {
  /** La foto descifrada en memoria; sin ella, aún se está descifrando. */
  url: string | undefined;
  /** El original, para descargarlo, reducirlo o copiarlo. */
  original: Blob | undefined;
  /** Por qué se ve la miniatura y no la foto entera, si es que no va a llegar. */
  sinOriginal?: { texto: string; alReintentar?: () => void } | undefined;
  onEditar: () => void;
  albumes: readonly { id: string; titulo: string; dentro: boolean }[];
  onAlbum: (id: string, dentro: boolean) => void;
  /** Recibe el visor: el diálogo que pregunte el nombre tiene que colgar de él. */
  onNuevoAlbum: (visor: Element | null) => void;
}

/** Cuánto se queda un aviso del visor («Foto girada»). */
const DURACION_AVISO = 6000;

const PUERTO_DE_RECETAS = { obtener: obtenerReceta, guardar: guardarReceta };

export function Visor({
  foto,
  persona,
  privada,
  paseInicial = false,
  onBuscar,
  onReceta,
  t,
  locale,
  onClose,
  onPrev,
  onNext,
  accion,
  onDelete,
  onFavorite,
  onDescribe,
  vecinas = [],
  posicion = null,
  onIr,
  onVerEnGaleria,
  album,
}: {
  foto: Foto;
  /** De quién es la configuración del pase, que se recuerda por persona. */
  persona: string;
  privada?: FuentePrivada | undefined;
  /** Abrir ya pasando las fotos solas (el «Pase» de un álbum). */
  paseInicial?: boolean;
  /** Buscar una etiqueta en la galería; sin él, la etiqueta es un enlace que va a ella. */
  onBuscar?: ((etiqueta: string) => void) | undefined;
  /** La receta cambió desde el visor (se ha girado): la lista pide su imagen nueva. */
  onReceta?: ((cambiada: RecetaCambiada) => void) | undefined;
  t: ReturnType<typeof useT>;
  locale: Locale;
  onClose: () => void;
  onPrev?: (() => void) | undefined;
  onNext?: (() => void) | undefined;
  /** El «12 / 240» de la cabecera (`posicionVisor`); `null`, no se enseña. */
  posicion?: PosicionVisor | null;
  /** Ir a la foto `i` de la lista (desde 0): Inicio y Fin. Sin él, no saltan. */
  onIr?: ((i: number) => void) | undefined;
  /**
   * La anterior y la siguiente, para pedirlas mientras se mira esta: pasar de foto es
   * entonces enseñar algo que ya está, no esperar a la red. Ver `precargar`.
   */
  vecinas?: (Foto | undefined)[];
  /**
   * Un mando extra en la cabecera (p. ej. «quitar del álbum»). Como función recibe
   * `avisar`, que escribe en el `role=status` del visor: lo de fuera queda detrás del
   * modal, inerte, y ni se ve ni se anuncia mientras está abierto.
   */
  accion?: JSX.Element | ((avisar: (texto: string) => void) => JSX.Element) | undefined;
  /**
   * Mover a la papelera; si no se pasa, el visor no ofrece borrar. Recibe el visor, para
   * colgar de él la confirmación si hace falta una.
   */
  onDelete?: ((foto: Foto, visor: Element | null) => void) | undefined;
  /** Marcar o desmarcar favorita; sin él, el visor no ofrece el corazón. */
  onFavorite?: ((foto: Foto, valor: boolean) => void) | undefined;
  /** Guardar lo que Sytue AI vio en la foto; sin él, no se ofrece describir. */
  onDescribe?: ((foto: Foto, descripcion: string, etiquetas: string[]) => void) | undefined;
  /** Ir a la foto en la galería; sin él (se abrió desde ella), ni enlace ni tecla G. */
  onVerEnGaleria?: ((foto: Foto) => void) | undefined;
  /** El álbum desde el que se mira, para que el editor vuelva a él. */
  album?: string | undefined;
}): JSX.Element {
  const ref = useRef<HTMLDialogElement>(null);
  useMobileBack(true, onClose);
  const imagen = useRef<HTMLImageElement>(null);
  useEffect(() => {
    const d = ref.current;
    if (d && !d.open) d.showModal();
  }, []);
  const claveVecinas = vecinas.map((f) => f?.id ?? '').join(',');
  useEffect(() => {
    if (!privada) precargar(vecinas);
  }, [claveVecinas]); // eslint-disable-line react-hooks/exhaustive-deps
  // «Añadir a un álbum»: la lista se pide al abrir el selector, no al abrir
  // el visor, para no pagar una petición por cada foto que se mira.
  const deMenu = useAlbumesDeMenu();
  const { preguntar, dialogo: pregunta } = usePrompt();
  // Los avisos de la app («Deshacer» tras tirar una foto) se pintan DENTRO del diálogo: en
  // `body` quedan detrás de la capa superior e inertes, y el visor ya no se cierra al tirar.
  const huecoDeAvisos = useDialogToasts();
  const [aviso, setAviso] = useState('');
  // La foto de ahora, para lo que vuelve de la red cuando ya se está mirando otra.
  const mirando = useUltimo(foto.id);
  // La ficha (fecha, cámara, dimensiones, peso) se queda abierta al pasar de
  // foto: quien la abre para una quiere compararla con la siguiente.
  const [conFicha, setConFicha] = useState(false);
  const [descripcion, setDescripcion] = useState(foto.description ?? '');
  const [etiquetas, setEtiquetas] = useState<string[]>(foto.tags ?? []);
  const [editandoDesc, setEditandoDesc] = useState(false);
  const [textoEditado, setTextoEditado] = useState('');
  const [guardandoDesc, setGuardandoDesc] = useState(false);
  // Lo escrito y sin guardar, por foto: pasar de foto no lo tira. Dura lo que el visor.
  const borradores = useRef(new Map<string, string>());
  const seccionDesc = useRef<HTMLElement>(null);

  useEffect(() => {
    setDescripcion(foto.description ?? '');
    setEtiquetas(foto.tags ?? []);
  }, [foto.id, foto.description, foto.tags]);
  useEffect(() => {
    const suyo = borradores.current.get(foto.id);
    setEditandoDesc(suyo !== undefined);
    setTextoEditado(suyo ?? '');
    // «Foto girada» era de la otra.
    setAviso('');
  }, [foto.id]);
  const escribir = (texto: string) => {
    setTextoEditado(texto);
    if (texto === descripcion) borradores.current.delete(foto.id);
    else borradores.current.set(foto.id, texto);
  };
  const abrirEdicionDesc = () => {
    setTextoEditado(borradores.current.get(foto.id) ?? descripcion);
    setEditandoDesc(true);
    requestAnimationFrame(() => seccionDesc.current?.querySelector('textarea')?.focus());
  };
  /** El foco vuelve a lo que abrió la edición: se queda dentro de la ficha, no en el aire. */
  const cerrarEdicionDesc = () => {
    setEditandoDesc(false);
    requestAnimationFrame(() =>
      seccionDesc.current?.querySelector<HTMLElement>('[data-editar-descripcion]')?.focus(),
    );
  };
  // Su medida, recordada entre visitas. Se lee de forma perezosa: en el primer
  // render del servidor no hay `localStorage`, y leerlo fuera dejaría el valor
  // del servidor pegado hasta la siguiente interacción.
  const [anchoFicha, setAnchoFicha] = useState(() => leerMedida(FICHA_ANCHO));
  const [altoFicha, setAltoFicha] = useState(() => leerMedida(FICHA_ALTO));
  const [enAncho, setEnAncho] = useState(true);
  // La fila de mandos se desliza por debajo de `lg`; el difuminado de la casa dice por qué
  // lado quedan mandos fuera (lib/scrollX), y por encima, donde cabe, no hay ninguno.
  const mandos = useScrollRestante<HTMLDivElement>();
  useEffect(() => {
    const mq = matchMedia('(min-width: 48rem)');
    const aplicar = () => setEnAncho(mq.matches);
    aplicar();
    mq.addEventListener('change', aplicar);
    return () => mq.removeEventListener('change', aplicar);
  }, []);
  const arrastreFichaRef = useRef<{ desde: number; medida: number } | null>(null);

  /** Fija la medida dentro de sus topes y la recuerda. */
  const fijarMedida = useCallback(
    (valor: number, guardar: boolean) => {
      const cfg = enAncho ? FICHA_ANCHO : FICHA_ALTO;
      const v = Math.min(Math.max(Math.round(valor), cfg.min), cfg.max);
      (enAncho ? setAnchoFicha : setAltoFicha)(v);
      if (guardar && typeof localStorage !== 'undefined') {
        localStorage.setItem(cfg.clave, String(v));
      }
    },
    [enAncho],
  );
  // El tamaño real se olvida al cambiar de foto: lo que se amplía es UNA foto, no el visor.
  const { vista, cambiar: cambiarVista } = useVista(persona);
  const [pase, setPase] = useState(paseInicial);
  // Girar desde el visor: un paso «giro» más en la receta, que el servidor
  // guarda y con cuya huella se vuelve a pedir la imagen. Los lados se
  // intercambian aquí para que la caja del <img> no deje bandas.
  const [huella, setHuella] = useState<string | null>(null);
  const [lados, setLados] = useState<[number, number]>([foto.width, foto.height]);
  const [girando, setGirando] = useState(false);
  // Pulsar otra vez tras un fallo es repetir ESE giro, no dar otro (`recetaPendiente`).
  const [recetas] = useState(() => new RecetasEnLote(PUERTO_DE_RECETAS));
  useEffect(() => {
    setHuella(foto.huella ?? null);
    setLados([foto.width, foto.height]);
  }, [foto.id, foto.huella, foto.width, foto.height]);
  useEffect(() => recetas.olvidar(), [recetas, foto.id]);
  const girar = async () => {
    if (girando) return;
    setGirando(true);
    const { cambiadas } = await recetas.aplicar('girar', [foto.id], girada);
    setGirando(false);
    const [hecha] = cambiadas;
    if (!hecha) {
      setAviso(t('viewer.rotateFailed'));
      return;
    }
    // Con la lista al tanto, la huella y los lados vuelven por `foto`.
    if (onReceta) onReceta(hecha);
    else {
      setHuella(hecha.huella);
      setLados(([w, h]) => [h, w]);
    }
    setAviso(t('viewer.rotated'));
  };
  const toma = useToma(foto, conFicha, privada !== undefined, privada?.original);
  const [tamanyoReal, setTamanyoReal] = useState(false);
  useEffect(() => setTamanyoReal(false), [foto.id]);
  /**
   * EL TAMAÑO REAL SE ABRE DONDE SE PULSA. Abría siempre por la esquina de arriba a la
   * izquierda: quien pulsaba en una cara para verla de cerca acababa mirando el cielo y
   * tenía que buscarla desplazando. Ahora el punto pulsado se queda bajo el puntero; con
   * «Z» o con el botón, el centro de la foto se queda en el centro.
   */
  const escenario = useRef<HTMLDivElement>(null);
  const alternarReal = (e?: MouseEvent) => {
    if (!tamanyoReal) anclar(imagen.current, escenario.current, e);
    setTamanyoReal((v) => !v);
  };
  useLayoutEffect(() => {
    if (tamanyoReal) irAlAncla(imagen.current, escenario.current);
  }, [tamanyoReal]);
  const [fondo, setFondo] = useState<FondoLienzo>(obtenerFondoLienzo);
  const cambiarFondo = (f: FondoLienzo) => {
    setFondo(f);
    guardarFondoLienzo(f);
  };
  const estiloFondo = useMemo(() => estilosFondoLienzo(fondo), [fondo]);

  /** Lo que se enseña, y lo que se copia y se reduce: descifrada o la variante del servidor. */
  const src = privada
    ? privada.url
    : urlDeFoto({ ...foto, ...(huella ? { huella } : {}) }, 'grande');
  const listo = src !== undefined;

  // ---- Pase automático ----
  const total = posicion?.total ?? 1;
  const indice = posicion ? posicion.indice - 1 : 0;
  const { segundos, aleatorio, bucle, completa } = vista.pase;
  const orden = useRef<number[]>([]);
  useEffect(() => {
    if (pase) orden.current = ordenDelPase(total, indice, aleatorio);
    // Se baraja al empezar y al cambiar de modo, no con cada foto que pasa.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [pase, aleatorio]);
  // Las funciones de fuera se rehacen en cada pintado de la galería: por ref, para que
  // eso no vuelva a poner a cero los segundos de la foto que se mira.
  const avanzar = useRef<() => boolean>(() => false);
  avanzar.current = () => {
    // Seguido, la siguiente es la de la flecha, que además pide la página que falte.
    if (!aleatorio && onNext) {
      onNext();
      return true;
    }
    const lista = aleatorio ? orden.current : ordenDelPase(total, indice, false);
    const otra = siguienteDelPase(lista, indice, { aleatorio, bucle });
    if (otra === null || !onIr) return false;
    onIr(otra);
    return true;
  };
  useEffect(() => {
    // Una foto cifrada cuenta desde que se ve: descifrarla puede tardar más que su turno.
    if (!pase || !listo) return;
    const id = setTimeout(() => {
      if (!avanzar.current()) setPase(false);
    }, segundos * 1000);
    return () => clearTimeout(id);
  }, [pase, listo, foto.id, segundos]);
  // A pantalla completa va lo de DENTRO del `<dialog>`: el navegador no deja pedirla para
  // un diálogo modal. Ahí sobra la barra; al salir (Escape), el pase se para.
  const cuerpo = useRef<HTMLDivElement>(null);
  const [soloFoto, setSoloFoto] = useState(false);
  useEffect(() => {
    if (!pase || !completa) return;
    const el = cuerpo.current;
    let vivo = true;
    const alCambiar = () => {
      const dentro = el !== null && document.fullscreenElement === el;
      setSoloFoto(dentro);
      if (!dentro) setPase(false);
    };
    // En un teléfono que no la tiene (Safari en iPhone), el pase va igual, con la barra.
    el?.requestFullscreen?.().then(
      () => {
        if (!vivo) return;
        setSoloFoto(true);
        document.addEventListener('fullscreenchange', alCambiar);
      },
      () => undefined,
    );
    return () => {
      vivo = false;
      document.removeEventListener('fullscreenchange', alCambiar);
      setSoloFoto(false);
      if (el && document.fullscreenElement === el) void document.exitFullscreen();
    };
  }, [pase, completa]);
  const puedePasar = Boolean(onNext) || (total > 1 && Boolean(onIr) && (bucle || aleatorio));

  // ---- Copiar y descargar ----
  const [copiando, setCopiando] = useState(false);
  const pedirImagen = async (): Promise<Blob> => {
    if (privada) {
      if (!privada.original) throw new Error('sin_descifrar');
      return privada.original;
    }
    const r = await fetch(src ?? '', { credentials: 'include' });
    if (!r.ok) throw new Error(`HTTP ${r.status}`);
    return r.blob();
  };
  const copiar = async () => {
    if (copiando) return;
    setCopiando(true);
    try {
      await copiarImagen(pedirImagen);
      setAviso(t('viewer.imageCopied'));
    } catch {
      setAviso(t('viewer.copyImageFailed'));
    } finally {
      setCopiando(false);
    }
  };
  const descargarReducida = async ({ lado, variante }: (typeof REDUCIDAS)[number]) => {
    if (!privada) {
      const conHuella = { ...foto, ...(huella ? { huella } : {}) };
      descargar(urlDeFoto(conHuella, variante), nombreReducido(foto.name, lado, foto.contentType));
      return;
    }
    if (!privada.original) return;
    try {
      descargarBlob(await reducir(privada.original, lado), nombreReducido(foto.name, lado));
    } catch {
      setAviso(t('viewer.downloadReducedFailed'));
    }
  };
  const atajosId = useId();
  // La hoja de «?» se monta DENTRO del `<dialog>`: es un `showModal()` en la capa
  // superior, y una hoja colgada de `body` se abriría detrás, inerte.
  const [hojaAbierta, setHojaAbierta] = useState(false);
  // El `<dialog>` como estado, no leyendo `ref.current` al pintar: la hoja necesita el
  // nodo ya montado, y el primer pintado aún no lo tiene.
  const [dialogo, setDialogo] = useState<HTMLDialogElement | null>(null);
  useLayoutEffect(() => setDialogo(ref.current), []);
  const opcionesHoja = {
    saltos: Boolean(posicion && onIr),
    papelera: Boolean(onDelete),
    favorita: Boolean(onFavorite),
    galeria: Boolean(onVerEnGaleria),
  };
  const anyadir = async (al: { id: string; title: string }) => {
    try {
      await anyadirAlAlbum(al.id, [foto.id]);
      setAviso(t('albums.added', { title: al.title }));
    } catch (e) {
      setAviso(textoDeFallo(locale, e));
    }
  };
  /** El mismo diálogo que en la selección, colgado del visor: en `body` queda detrás. */
  const anyadirAUnoNuevo = async () => {
    const titulo = await preguntar({
      titulo: t('gallery.newAlbum'),
      mensaje: t('gallery.newAlbumPrompt', { count: 1 }),
      confirmLabel: t('albums.create'),
      container: ref.current,
    });
    if (!titulo) return;
    try {
      const nuevo = await crearAlbum(titulo);
      deMenu.olvidar();
      await anyadir(nuevo);
    } catch (e) {
      setAviso(textoDeFallo(locale, e));
    }
  };
  type Fila = [string, ComponentChildren];
  const [describiendo, setDescribiendo] = useState(false);
  useEffect(() => {
    // «Describiendo…» dura lo que tarde; los demás ya se han leído.
    if (!aviso || describiendo) return;
    const id = setTimeout(() => setAviso(''), DURACION_AVISO);
    return () => clearTimeout(id);
  }, [aviso, describiendo]);
  /**
   * Describir con Sytue AI. Se guarda EN CUANTO vuelve, sin pedir confirmación:
   * lo que devuelve es el texto alternativo de la foto, y una descripción que
   * hay que aceptar en un diálogo se queda sin aceptar. Se puede volver a pedir
   * cuantas veces haga falta; lo que no se puede es leer la foto con un lector
   * de pantalla mientras la descripción espera aprobación.
   */
  const describir = async () => {
    if (!onDescribe || describiendo) return;
    setDescribiendo(true);
    setAviso(t('viewer.describing'));
    try {
      const { description, tags } = await describirFoto(foto.id);
      const todas = conPropuestas((await pedirFoto(foto.id)).tags ?? [], tags);
      await guardarDescripcion(foto.id, description, todas);
      onDescribe(foto, description, todas);
      if (mirando.current !== foto.id) return;
      setDescripcion(description);
      setEtiquetas(todas);
      setConFicha(true);
      setAviso(t('viewer.describedInInfo'));
    } catch (e) {
      if (mirando.current !== foto.id) return;
      setAviso(
        String(e).includes('ai_not_configured')
          ? t('viewer.describeUnavailable')
          : t('viewer.describeFailed'),
      );
    } finally {
      setDescribiendo(false);
    }
  };

  const guardarEdicionDesc = async () => {
    const nueva = textoEditado.trim();
    setGuardandoDesc(true);
    try {
      const ahora = await pedirFoto(foto.id);
      if (mirando.current !== foto.id) return;
      if ((ahora.description ?? '') !== descripcion) {
        // Alguien la ha cambiado desde que se abrió: se dice, lo escrito se queda en el
        // campo, y guardar otra vez ya es a sabiendas.
        setDescripcion(ahora.description ?? '');
        setAviso(t('viewer.descriptionChanged'));
        return;
      }
      const suyas = ahora.tags ?? [];
      await guardarDescripcion(foto.id, nueva, suyas);
      borradores.current.delete(foto.id);
      onDescribe?.(foto, nueva, suyas);
      if (mirando.current !== foto.id) return;
      setDescripcion(nueva);
      setEtiquetas(suyas);
      cerrarEdicionDesc();
      setAviso(t('viewer.describedInInfo'));
    } catch {
      // Lo escrito sigue en su campo, o en su borrador si ya se mira otra.
      if (mirando.current === foto.id) setAviso(t('viewer.descriptionSaveFailed'));
    } finally {
      setGuardandoDesc(false);
    }
  };

  const [guardandoEtiqueta, setGuardandoEtiqueta] = useState(false);
  /** Pone o quita una etiqueta sobre las que tiene la foto AHORA (ver lib/etiquetas.ts). */
  const cambiarEtiqueta = async (cambio: CambioDeEtiqueta): Promise<boolean> => {
    setGuardandoEtiqueta(true);
    try {
      const ahora = await pedirFoto(foto.id);
      const suyas = ahora.tags ?? [];
      const suTexto = ahora.description ?? '';
      const tags = conEtiqueta(suyas, cambio);
      if (tags === null) {
        setAviso(t('viewer.tagLimit', { count: MAX_ETIQUETAS }));
        return false;
      }
      if (!mismasEtiquetas(tags, suyas)) await guardarDescripcion(foto.id, suTexto, tags);
      const otros = suTexto !== descripcion || !mismasEtiquetas(suyas, etiquetas);
      onDescribe?.(foto, suTexto, tags);
      if (mirando.current !== foto.id) return true;
      setDescripcion(suTexto);
      setEtiquetas(tags);
      setAviso(t(otros ? 'viewer.tagsMerged' : 'viewer.tagsSaved'));
      return true;
    } catch {
      setAviso(t('viewer.tagsFailed'));
      return false;
    } finally {
      setGuardandoEtiqueta(false);
    }
  };

  const editar = () => {
    if (privada) privada.onEditar();
    else window.location.href = rutaDelEditor(foto.id, album);
  };

  const mp = megapixeles(lados[0], lados[1], locale);
  const cuando = formatDateTime(locale, foto.takenAt, { dateStyle: 'long', timeStyle: 'short' });
  const ficha: Fila[] = [
    // El nombre entero, en las líneas que haga falta: el de la cabecera se corta.
    [
      t('viewer.infoFile'),
      [foto.name, tipoDeFoto(foto.contentType ?? '')].filter(Boolean).join(' · '),
    ],
    [
      foto.takenAtFromExif ? t('viewer.infoTaken') : t('viewer.infoUploaded'),
      onVerEnGaleria ? (
        <>
          {cuando}{' '}
          <button
            type="button"
            class="sytue-focus-ring cursor-pointer rounded-sm underline pointer-coarse:min-h-[max(44px,2.75rem)]"
            onClick={() => onVerEnGaleria(foto)}
          >
            {t('viewer.showInGallery')}
          </button>
        </>
      ) : (
        cuando
      ),
    ],
    ...(foto.camera ? [[t('viewer.infoCamera'), foto.camera] as Fila] : []),
    ...(foto.lens ? [[t('viewer.infoLens'), foto.lens] as Fila] : []),
    ...(toma ? [[t('viewer.infoShot'), textoDeToma(toma, locale)] as Fila] : []),
    ...(foto.location
      ? [
          [
            t('viewer.infoPlace'),
            <Lugar key="lugar" id={foto.id} lugar={foto.location} t={t} />,
          ] as Fila,
        ]
      : []),
    [
      t('viewer.infoDimensions'),
      `${lados[0]} × ${lados[1]}${mp ? ` · ${t('viewer.infoMegapixels', { count: mp })}` : ''}`,
    ],
    [t('viewer.infoSize'), formatBytes(locale, foto.sizeBytes)],
  ];
  return (
    <dialog
      ref={ref}
      onClose={onClose}
      aria-describedby={atajosId}
      onKeyDown={(e) => {
        // Un campo, un menú abierto y la hoja de atajos son de quien los tiene: en un
        // menú las flechas recorren sus opciones, no las fotos.
        if (
          hojaAbierta ||
          e.ctrlKey ||
          e.metaKey ||
          e.altKey ||
          (e.target instanceof HTMLElement &&
            e.target.closest('select, input, textarea, [role="menu"], [role="dialog"]'))
        )
          return;
        // La tabla de lib/atajos.ts: la misma que cuenta la hoja de «?».
        switch (accionDelVisor(e.key)) {
          case 'primera':
          case 'ultima': {
            const salto =
              posicion && onIr ? saltoVisor(e.key, posicion.indice - 1, posicion.total) : null;
            if (salto === null) return;
            // Sin esto, Inicio y Fin desplazan la ficha o el diálogo además de saltar.
            e.preventDefault();
            onIr?.(salto);
            return;
          }
          case 'anterior':
            onPrev?.();
            return;
          case 'siguiente':
            onNext?.();
            return;
          case 'pase':
            e.preventDefault();
            if (pase || puedePasar) setPase(!pase);
            return;
          case 'ficha':
            setConFicha((v) => !v);
            return;
          case 'tamanyoReal':
            alternarReal();
            return;
          // Sin pregunta, como el corazón de la barra: se deshace pulsando otra vez.
          case 'favorita':
            if (onFavorite && !e.repeat) onFavorite(foto, !foto.favorite);
            return;
          // El mismo destino que el botón «Editar» de la barra.
          case 'editar':
            if (!e.repeat && (!privada || privada.original)) editar();
            return;
          // Sin pregunta: la papelera se deshace desde el aviso (design §5.4).
          case 'papelera':
            if (onDelete && !e.repeat) onDelete(foto, ref.current);
            return;
          case 'verEnGaleria':
            if (!e.repeat) onVerEnGaleria?.(foto);
            return;
          case 'ayuda':
            e.preventDefault();
            if (soloFoto) return;
            setHojaAbierta(true);
            return;
          // Escape lo atiende el propio `<dialog>` (su `cancel`).
          default:
        }
      }}
      class="sytue-safe-fullscreen bg-bg text-text h-dvh max-h-none w-screen max-w-none p-0 backdrop:bg-black/80"
    >
      <div ref={cuerpo} class="bg-bg relative flex h-full flex-col">
        {/* La barra se separa de la foto con un hairline: sin él, los mandos
            flotaban sobre el lienzo negro y la cabecera no se leía como barra. */}
        {/* En <1024px la barra NO cabe en una línea (medido el 2026-09-15: sacaba
            «Cerrar» de la pantalla). Ahí se parte en dos: nombre y cerrar arriba, y
            los mandos en su propia fila, que se desplaza de lado si aún no caben.
            Los menús de esta fila van en un portal con posición fija, así que el
            desplazamiento no los recorta. En ≥1024px, la línea de siempre. */}
        {/* UNA SOLA TALLA Y CUATRO GRUPOS. Había tres rótulos de texto, nueve iconos
            de 24, una papelera de 28 y un «Cerrar» escrito: cuatro formas de botón
            en una fila. Ahora todo es el mismo `IconButton` de 32 —44 con el dedo—,
            separado por filetes en lo que es de ESTA FOTO (favorita, álbum,
            descargar, parecidas), lo que la CAMBIA (describir, girar), cómo se MIRA
            (pase, tamaño real, ficha, fondo) y, aparte, lo que la tira. El único con
            rótulo es «Editar», que es a lo que se viene a un visor de un editor de
            fotos; cerrar es el aspa de cualquier diálogo de la casa. */}
        <header
          class="bg-surface border-border flex items-center gap-2 border-b px-3 py-2 max-lg:flex-wrap"
          hidden={soloFoto}
        >
          <span class="truncate text-sm font-medium max-lg:min-w-0 max-lg:flex-1">{foto.name}</span>
          <ContadorVisor posicion={posicion} t={t} />
          <span role="status" aria-live="polite" class="text-text-muted ml-auto truncate text-xs">
            {aviso}
          </span>
          <div class="relative max-lg:order-last max-lg:w-full">
            <div
              ref={mandos.ref}
              data-scroll-x
              // La máscara es SOLO discoverability: la fila ya se desplazaba (arriba se
              // explica por qué), pero nada avisaba de que había más mandos fuera de
              // vista —en iOS no hay barra de scroll que lo insinúe— y "no se ven las
              // opciones" es justo lo que se reportó. Es la de la casa: por el lado que
              // esconde algo, y no fija a la derecha aunque ya se hubiera llegado al final.
              //
              // `relative`: la fila DESPLAZA de lado, y el rótulo de «Editar» es un
              // `sr-only` (`absolute`) por debajo de `md`. Sin bloque contenedor aquí se
              // anclaba al diálogo en el sitio que ocuparía sin desplazar —al final de la
              // fila— y lo ensanchaba: 225 px de desplazamiento lateral a 390 y 295 a 320,
              // sin culpable visible (v3.11.1).
              class={cx(
                'relative flex items-center gap-1 max-lg:w-full max-lg:overflow-x-auto max-lg:[&>*]:shrink-0',
                mascaraScrollX(mandos.antes, mandos.queda),
              )}
            >
              {typeof accion === 'function' ? accion(setAviso) : accion}
              {accion ? <Filete /> : null}
              {onFavorite ? (
                <IconButton
                  label={t(foto.favorite ? 'gallery.unfavorite' : 'gallery.favorite')}
                  size="lg"
                  pressed={foto.favorite}
                  onClick={() => onFavorite(foto, !foto.favorite)}
                >
                  <Icon name="corazon" {...(foto.favorite ? { fill: 'currentColor' } : {})} />
                </IconButton>
              ) : null}
              {/* UN DESPLEGABLE DEL SISTEMA Y NO UN <select>. El nativo se pinta con
              el control del sistema operativo —en macOS, su flecha y su marco
              azulado— y en una barra de mandos propios cantaba: ni el mismo
              borde, ni el mismo radio, ni el mismo foco. */}
              <Dropdown
                label={t('albums.addTo')}
                align="end"
                trigger={(props) => (
                  <IconButton
                    {...props}
                    label={t('albums.addTo')}
                    size="lg"
                    onMouseDown={privada ? undefined : deMenu.cargar}
                    onFocus={privada ? undefined : deMenu.cargar}
                  >
                    <Icon name="album" />
                  </IconButton>
                )}
              >
                {(cerrar) =>
                  privada ? (
                    <>
                      <MenuItem
                        icon={<Icon name="plus" size={16} />}
                        onClick={() => {
                          cerrar();
                          privada.onNuevoAlbum(ref.current);
                        }}
                      >
                        {t('gallery.encrypted.newAlbum')}
                      </MenuItem>
                      {privada.albumes.length > 0 ? <MenuSeparator /> : null}
                      {privada.albumes.map((a) => (
                        <Marcable
                          key={a.id}
                          puesta={a.dentro}
                          onClick={() => privada.onAlbum(a.id, !a.dentro)}
                        >
                          {a.titulo}
                        </Marcable>
                      ))}
                    </>
                  ) : (
                    <>
                      <MenuItem
                        icon={<Icon name="plus" size={16} />}
                        onClick={() => {
                          cerrar();
                          void anyadirAUnoNuevo();
                        }}
                      >
                        {t('gallery.newAlbum')}
                      </MenuItem>
                      {deMenu.estado || deMenu.albumes?.length ? <MenuSeparator /> : null}
                      {deMenu.estado ? (
                        <EstadoDeAlbumes
                          t={t}
                          locale={locale}
                          estado={deMenu.estado}
                          alReintentar={deMenu.cargar}
                        />
                      ) : null}
                      {(deMenu.albumes ?? []).map((a) => (
                        <MenuItem
                          key={a.id}
                          onClick={() => {
                            cerrar();
                            void anyadir(a);
                          }}
                        >
                          {a.compartidoPor ? `${a.title} · ${a.compartidoPor}` : a.title}
                        </MenuItem>
                      ))}
                    </>
                  )
                }
              </Dropdown>
              {/* Descargar en el formato que haga falta: JPEG para compartir, PNG sin
              pérdida para seguir editando fuera. La receta se aplica en el servidor
              con las mismas fórmulas que la vista previa. */}
              <Dropdown
                cierraAlElegir
                label={t('viewer.download')}
                align="end"
                trigger={(props) => (
                  <IconButton {...props} label={t('viewer.download')} size="lg">
                    <Icon name="download" />
                  </IconButton>
                )}
              >
                {privada ? (
                  <MenuItem
                    disabled={!privada.original}
                    onClick={() => privada.original && descargarBlob(privada.original, foto.name)}
                  >
                    {t('viewer.downloadOriginal')}
                  </MenuItem>
                ) : (
                  <>
                    {/* Tal como se subió, sin la edición. */}
                    {foto.driveFileId ? (
                      <MenuItem
                        onClick={() => descargar(urlDelOriginal(foto.driveFileId), foto.name)}
                      >
                        {t('viewer.downloadOriginal')}
                      </MenuItem>
                    ) : null}
                    {(['jpeg', 'png'] as const).map((formato: FormatoExportacion) => (
                      <MenuItem
                        key={formato}
                        onClick={() => descargar(urlDeExportacion(foto.id, formato))}
                      >
                        {t(formato === 'png' ? 'viewer.downloadPng' : 'viewer.downloadJpeg')}
                      </MenuItem>
                    ))}
                  </>
                )}
                {/* Reducida: para mandarla por correo o subirla a una web. Solo los tamaños
                  que son de verdad más pequeños que la foto. */}
                {REDUCIDAS.filter((r) => Math.max(...lados) > r.lado).map((r) => (
                  <MenuItem
                    key={r.lado}
                    disabled={privada !== undefined && !privada.original}
                    onClick={() => void descargarReducida(r)}
                  >
                    {t('viewer.downloadReduced', { px: r.lado })}
                  </MenuItem>
                ))}
                {sabeCopiarImagen() ? (
                  <>
                    <MenuSeparator />
                    <MenuItem
                      disabled={copiando || (privada !== undefined && !privada.original)}
                      onClick={() => void copiar()}
                    >
                      {t('viewer.copyImage')}
                    </MenuItem>
                  </>
                ) : null}
                {/* La foto ES un fichero de Drive, y desde aquí no había forma de llegar
                  a él: su carpeta, compartirlo, sus versiones. El original, no la
                  exportación con la receta. */}
                {foto.driveFileId ? (
                  <>
                    <MenuSeparator />
                    <MenuItem href={driveFileUrl(foto.driveFileId)}>
                      {t('viewer.openInDrive')}
                    </MenuItem>
                  </>
                ) : null}
              </Dropdown>
              {/* Un enlace de verdad (`href` renderiza un <a>): se abre en otra pestaña
              y el lector de pantalla lo anuncia como enlace. */}
              {privada ? null : (
                <IconButton
                  href={`${RUTA}similar?id=${encodeURIComponent(foto.id)}`}
                  label={t('viewer.similar')}
                  size="lg"
                >
                  <Icon name="image" />
                </IconButton>
              )}
              {privada ? null : <Filete />}
              {onDescribe ? (
                <IconButton
                  label={t('viewer.describe')}
                  size="lg"
                  disabled={describiendo}
                  onClick={() => void describir()}
                >
                  <Icon name="text" />
                </IconButton>
              ) : null}
              {privada ? null : (
                <IconButton
                  label={t('viewer.rotate')}
                  size="lg"
                  disabled={girando}
                  onClick={() => void girar()}
                >
                  <Icon name="rotate" />
                </IconButton>
              )}
              <Filete />
              <IconButton
                label={pase ? t('viewer.slideshowStop') : t('viewer.slideshow')}
                size="lg"
                pressed={pase}
                disabled={!puedePasar && !pase}
                onClick={() => setPase(!pase)}
              >
                {pase ? <GlifoPausa /> : <GlifoPlay />}
              </IconButton>
              <OpcionesDelPase
                t={t}
                pase={vista.pase}
                onCambiar={(parte) => cambiarVista({ pase: { ...vista.pase, ...parte } })}
              />
              <IconButton
                label={tamanyoReal ? t('viewer.zoomOut') : t('viewer.zoomIn')}
                size="lg"
                pressed={tamanyoReal}
                onClick={() => alternarReal()}
              >
                <Icon name="search" />
              </IconButton>
              <IconButton
                label={t('viewer.info')}
                size="lg"
                pressed={conFicha}
                onClick={() => setConFicha((v) => !v)}
              >
                <Icon name="info" />
              </IconButton>
              <Dropdown
                cierraAlElegir
                label={t('viewer.canvasBackground')}
                align="end"
                trigger={(props) => (
                  <IconButton
                    {...props}
                    label={t('viewer.canvasBackground')}
                    size="lg"
                    pressed={fondo !== 'crema'}
                  >
                    <Icon name="grid" />
                  </IconButton>
                )}
              >
                {FONDOS_DISPONIBLES.map((opcion) => (
                  <MenuItem key={opcion} onClick={() => cambiarFondo(opcion)}>
                    <span class="flex items-center gap-2">
                      <MuestraFondo fondo={opcion} />
                      <span>{t(`editor.bg_${opcion}`)}</span>
                      {fondo === opcion ? (
                        <Icon name="check" size={14} class="text-primary ml-auto" />
                      ) : null}
                    </span>
                  </MenuItem>
                ))}
              </Dropdown>
              {/* La hoja de atajos, para quien no sabe que existe «?»: con ratón no
              hay otra forma de enterarse de que el visor se maneja con el teclado. */}
              <IconButton
                label={t('shortcuts.help')}
                size="lg"
                aria-keyshortcuts="?"
                onClick={() => setHojaAbierta(true)}
              >
                <Icon name="teclado" />
              </IconButton>
              {onDelete ? (
                <>
                  <Filete />
                  <IconButton
                    label={t('viewer.delete')}
                    tone="danger"
                    size="lg"
                    onClick={() => onDelete(foto, ref.current)}
                  >
                    <Icon name="trash" />
                  </IconButton>
                </>
              ) : null}
              <Filete />
              <Button
                {...(privada
                  ? { onClick: privada.onEditar, disabled: !privada.original }
                  : { href: rutaDelEditor(foto.id, album) })}
                variant="ghost"
                size="sm"
                leadingIcon={<Icon name="pen" />}
                title={t('viewer.edit')}
              >
                <span class="max-md:sr-only">{t('viewer.edit')}</span>
              </Button>
            </div>
            <FlechasTira
              tira={mandos.ref}
              antes={mandos.antes}
              queda={mandos.queda}
              fondo="bg-surface"
            />
          </div>
          <IconButton label={t('viewer.close')} size="lg" onClick={onClose}>
            <Icon name="close" />
          </IconButton>
        </header>
        <div class="flex min-h-0 flex-1 max-md:flex-col">
          <EscenarioVisor
            prev={t('viewer.prev')}
            next={t('viewer.next')}
            onPrev={onPrev}
            onNext={onNext}
            real={tamanyoReal}
            foto={imagen}
            clave={foto.id}
            contenedor={escenario}
            class={tamanyoReal ? 'overflow-auto' : 'items-center justify-center overflow-hidden'}
          >
            {src === undefined ? (
              <p class="text-text-muted flex items-center gap-2 text-sm" role="status">
                <Icon name="lock" size={16} />
                {t('gallery.encrypted.opening')}
              </p>
            ) : (
              // oxlint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-noninteractive-element-interactions -- «Z» hace lo mismo desde el teclado
              <img
                ref={imagen}
                src={src}
                alt={descripcion || textoAlternativo(foto)}
                width={lados[0]}
                height={lados[1]}
                decoding="async"
                // En el pase a pantalla completa no hay barra: un clic lo para, como Escape.
                onClick={(e) => (soloFoto ? setPase(false) : alternarReal(e))}
                style={estiloFondo.style}
                class={cx(
                  // `h-auto w-auto`: la caja del <img> es la de la FOTO. Con los `width` y
                  // `height` del original puestos y solo los topes, la caja se estiraba al
                  // hueco entero y `object-contain` dejaba la foto dentro con bandas a los
                  // lados pintadas del fondo del lienzo: crema junto a la foto también en
                  // oscuro (medido a 1440: 134 878 px² de banda en una foto 3:2).
                  tamanyoReal
                    ? 'max-h-none max-w-none cursor-zoom-out'
                    : 'h-auto max-h-full w-auto max-w-full cursor-zoom-in object-contain',
                  estiloFondo.className,
                )}
              />
            )}
            {privada?.sinOriginal && !soloFoto ? (
              <p
                role="status"
                class="absolute inset-x-4 bottom-4 z-10 mx-auto flex w-fit max-w-xl items-center gap-3 rounded-lg bg-black/85 px-4 py-2.5 text-sm text-white"
              >
                {privada.sinOriginal.texto}
                {privada.sinOriginal.alReintentar ? (
                  <button
                    type="button"
                    onClick={privada.sinOriginal.alReintentar}
                    class="sytue-focus-ring shrink-0 cursor-pointer rounded-sm font-medium underline-offset-2 hover:underline pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:px-2"
                  >
                    {translate(locale, 'action.retry')}
                  </button>
                ) : null}
              </p>
            ) : null}
            {descripcion && !soloFoto ? (
              <div
                role="region"
                aria-label={t('viewer.infoDescriptionTitle')}
                // Sobre la foto, como las flechas: negro y blanco, sin desenfoque. Al
                // 85 % un `backdrop-blur` no se ve y se paga en cada fotograma.
                //
                // Centrado con `inset-x-4 mx-auto w-fit` y no con `left-1/2
                // -translate-x-1/2`: un absoluto con `left: 50%` no pasa de la MITAD
                // del hueco, y en un teléfono el título se partía en dos y «Ver en la
                // ficha» se salía de la caja.
                class="pointer-events-auto absolute inset-x-4 bottom-4 z-10 mx-auto flex w-fit max-w-xl items-start gap-2.5 rounded-lg bg-black/85 px-4 py-2.5 text-white"
              >
                <span class="mt-0.5 shrink-0 text-white/70" aria-hidden="true">
                  <Icon name="text" size={16} />
                </span>
                <div class="min-w-0 flex-1">
                  <div class="mb-0.5 flex items-center justify-between gap-2">
                    <span class="text-xs font-semibold text-white/70">
                      {t('viewer.infoDescriptionTitle')}
                    </span>
                    {/* Blanco y no `text-primary-text`: ese token es la tinta del tema
                        para SUS superficies —azul oscuro en el claro— y sobre este
                        negro se quedaba en 2,2:1. */}
                    <button
                      type="button"
                      onClick={() => setConFicha(true)}
                      class="sytue-focus-ring flex shrink-0 cursor-pointer items-center gap-1 rounded-sm text-xs font-medium text-white underline-offset-2 hover:underline pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:px-2"
                    >
                      <Icon name="info" size={12} />
                      {t('viewer.viewInInfo')}
                    </button>
                  </div>
                  <p class="line-clamp-2 text-xs leading-snug text-white/95 transition-all select-text hover:line-clamp-none sm:text-sm">
                    {descripcion}
                  </p>
                </div>
              </div>
            ) : null}
          </EscenarioVisor>
          {conFicha && !soloFoto ? (
            // A la derecha en escritorio y debajo en móvil, sin tapar la foto en
            // ninguno de los dos: la ficha se consulta MIRANDO la imagen.
            <>
              {/* EL ASA. `pointer` y no `mouse` + `touch`: es el mismo código
                  para ratón, dedo y lápiz, y con `setPointerCapture` el arrastre
                  sigue funcionando aunque el puntero se salga del asa —que es lo
                  que pasa siempre al estirar deprisa—.
                  Con teclado también: es un `separator` y responde a las flechas,
                  porque un panel que solo se ajusta arrastrando no lo ajusta
                  quien no puede arrastrar. */}
              <div
                role="separator"
                aria-orientation={enAncho ? 'vertical' : 'horizontal'}
                aria-label={t('viewer.infoResize')}
                aria-valuenow={enAncho ? anchoFicha : altoFicha}
                aria-valuemin={enAncho ? FICHA_ANCHO.min : FICHA_ALTO.min}
                aria-valuemax={enAncho ? FICHA_ANCHO.max : FICHA_ALTO.max}
                // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- WAI-ARIA Window Splitter: role="separator" con aria-valuenow es foco interactivo
                tabIndex={0}
                class={cx(
                  'sytue-focus-ring bg-border/40 hover:bg-primary/40 active:bg-primary/60 relative flex shrink-0 touch-none items-center justify-center transition-colors',
                  // 6 px de agarre visible, pero el área táctil en móvil alcanza 44 px con
                  // un tirador centrado que comunica claramente que la ficha se arrastra.
                  enAncho
                    ? 'w-1.5 cursor-col-resize max-md:hidden'
                    : 'h-3 w-full cursor-row-resize md:hidden pointer-coarse:min-h-[max(44px,2.75rem)]',
                )}
                onPointerDown={(e: PointerEvent) => {
                  const el = e.currentTarget as HTMLElement;
                  el.setPointerCapture(e.pointerId);
                  arrastreFichaRef.current = {
                    desde: enAncho ? e.clientX : e.clientY,
                    medida: enAncho ? anchoFicha : altoFicha,
                  };
                }}
                onPointerMove={(e: PointerEvent) => {
                  const a = arrastreFichaRef.current;
                  if (!a) return;
                  // La ficha está a la derecha (o abajo): al arrastrar hacia la
                  // izquierda (o hacia arriba) CRECE, de ahí el signo.
                  const delta = a.desde - (enAncho ? e.clientX : e.clientY);
                  fijarMedida(a.medida + delta, false);
                }}
                onPointerUp={() => {
                  if (!arrastreFichaRef.current) return;
                  arrastreFichaRef.current = null;
                  fijarMedida(enAncho ? anchoFicha : altoFicha, true);
                }}
                onKeyDown={(e: KeyboardEvent) => {
                  const paso = e.shiftKey ? 48 : 16;
                  const crece = enAncho ? 'ArrowLeft' : 'ArrowUp';
                  const mengua = enAncho ? 'ArrowRight' : 'ArrowDown';
                  if (e.key !== crece && e.key !== mengua) return;
                  e.preventDefault();
                  const actual = enAncho ? anchoFicha : altoFicha;
                  fijarMedida(actual + (e.key === crece ? paso : -paso), true);
                }}
              >
                <span
                  aria-hidden="true"
                  class={cx(
                    'bg-border-strong pointer-events-none rounded-full',
                    enAncho ? 'h-8 w-1' : 'h-1 w-9',
                  )}
                />
              </div>
              <aside
                aria-label={t('viewer.info')}
                class="bg-surface border-border shrink-0 space-y-4 overflow-y-auto border-l p-4 pb-[max(1rem,var(--sytue-safe-bottom))] max-md:border-t max-md:border-l-0"
                style={enAncho ? { width: `${anchoFicha}px` } : { height: `${altoFicha}px` }}
              >
                {privada ? (
                  <p class="text-text-muted flex items-start gap-2 text-xs">
                    <Icon name="lock" size={14} class="mt-0.5 shrink-0" />
                    {t('viewer.encryptedNote')}
                  </p>
                ) : null}
                {/* Sección destacada: Descripción y etiquetas (Sytue AI) */}
                <section
                  ref={seccionDesc}
                  hidden={privada !== undefined}
                  class="bg-bg-subtle border-border rounded-lg border p-3"
                >
                  <div class="mb-1.5 flex items-center justify-between gap-2">
                    <h3 class="text-text flex items-center gap-1.5 text-xs font-semibold">
                      <Icon name="text" size={14} class="text-primary shrink-0" />
                      {t('viewer.infoDescriptionTitle')}
                    </h3>
                    {onDescribe && !editandoDesc ? (
                      <div class="flex items-center gap-1">
                        {descripcion ? (
                          <IconButton
                            label={t('viewer.editDescription')}
                            size="sm"
                            data-editar-descripcion
                            onClick={abrirEdicionDesc}
                          >
                            <Icon name="pen" size={14} />
                          </IconButton>
                        ) : null}
                        <Button
                          variant="ghost"
                          size="xs"
                          loading={describiendo}
                          title={t('viewer.describe')}
                          onClick={() => void describir()}
                        >
                          {describiendo
                            ? t('viewer.describing')
                            : descripcion
                              ? t('viewer.describeAgain')
                              : t('viewer.describe')}
                        </Button>
                      </div>
                    ) : null}
                  </div>

                  <p class="text-text-muted mb-2.5 text-[11px]">
                    {t('viewer.infoDescriptionHint')}
                  </p>

                  {editandoDesc ? (
                    <div class="space-y-2">
                      <textarea
                        value={textoEditado}
                        aria-label={t('viewer.infoDescriptionTitle')}
                        onInput={(e) => escribir((e.target as HTMLTextAreaElement).value)}
                        onKeyDown={(e) => {
                          if (e.key === 'Escape') {
                            // Sin esto se cierra el visor entero. Lo escrito queda en su borrador.
                            e.preventDefault();
                            e.stopPropagation();
                            cerrarEdicionDesc();
                          } else if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) {
                            e.preventDefault();
                            if (!guardandoDesc) void guardarEdicionDesc();
                          }
                        }}
                        rows={3}
                        class="border-border bg-bg text-text w-full resize-none rounded-md border px-2.5 py-1.5 text-xs sm:text-sm"
                        placeholder={t('viewer.infoDescriptionEmpty')}
                      />
                      <div class="flex justify-end gap-2">
                        <Button
                          size="sm"
                          variant="ghost"
                          onClick={() => {
                            borradores.current.delete(foto.id);
                            cerrarEdicionDesc();
                          }}
                          disabled={guardandoDesc}
                        >
                          {t('common.cancel')}
                        </Button>
                        <Button
                          size="sm"
                          variant="primary"
                          onClick={() => void guardarEdicionDesc()}
                          disabled={guardandoDesc}
                        >
                          {guardandoDesc
                            ? t('viewer.savingDescription')
                            : t('viewer.saveDescription')}
                        </Button>
                      </div>
                    </div>
                  ) : descripcion ? (
                    <p class="text-text bg-bg border-border rounded border p-2.5 text-xs leading-relaxed select-text sm:text-sm">
                      {descripcion}
                    </p>
                  ) : (
                    <div class="py-2 text-center">
                      <p class="text-text-muted mb-2 text-xs">{t('viewer.infoDescriptionEmpty')}</p>
                      {onDescribe ? (
                        <div class="flex flex-wrap justify-center gap-2">
                          <Button
                            size="sm"
                            variant="secondary"
                            disabled={describiendo}
                            onClick={() => void describir()}
                            leadingIcon={<Icon name="text" />}
                          >
                            {describiendo ? t('viewer.describing') : t('viewer.describe')}
                          </Button>
                          {/* La primera también a mano: sin Sytue AI no había forma. */}
                          <Button
                            size="sm"
                            variant="ghost"
                            leadingIcon={<Icon name="pen" />}
                            data-editar-descripcion
                            onClick={abrirEdicionDesc}
                          >
                            {t('viewer.writeDescription')}
                          </Button>
                        </div>
                      ) : null}
                    </div>
                  )}
                  <EtiquetasDeLaFoto
                    key={foto.id}
                    t={t}
                    etiquetas={etiquetas}
                    ocupada={guardandoEtiqueta}
                    onCambiar={onDescribe ? cambiarEtiqueta : undefined}
                    onBuscar={onBuscar}
                  />
                </section>

                {/* Metadatos técnicos */}
                <h4 class="text-text-muted pt-1 text-xs font-medium">
                  {t('viewer.infoTechnical')}
                </h4>

                <dl class="grid grid-cols-[minmax(0,auto)_minmax(9rem,1fr)] gap-x-4 gap-y-2 text-sm">
                  {ficha.map(([clave, valor]) => (
                    <Fragment key={clave}>
                      <dt class="text-text-muted">{clave}</dt>
                      <dd class="min-w-0 break-words tabular-nums">{valor}</dd>
                    </Fragment>
                  ))}
                </dl>

                {privada && !privada.original ? null : (
                  <PreguntarPorLaFoto
                    key={foto.id}
                    id={foto.id}
                    original={privada?.original}
                    locale={locale}
                    t={t}
                  />
                )}
              </aside>
            </>
          ) : null}
        </div>
        <div
          ref={huecoDeAvisos}
          class="pointer-events-none absolute right-0 bottom-0 z-20 w-full max-w-md"
        />
      </div>
      {pregunta}
      <ShortcutsModal
        open={hojaAbierta}
        title={t('shortcuts.title')}
        groups={gruposDeAtajos(t, 'visor', opcionesHoja)}
        onClose={() => setHojaAbierta(false)}
        container={dialogo}
      />
      <p id={atajosId} class="sr-only">
        {t('viewer.shortcuts')}
        {posicion && onIr ? ` ${t('viewer.shortcutsJump')}` : null}
      </p>
    </dialog>
  );
}

/** Una opción de un menú que está puesta o no. */
export function Marcable({
  puesta,
  onClick,
  children,
}: {
  puesta: boolean;
  onClick: () => void;
  children: ComponentChildren;
}): JSX.Element {
  return (
    <MenuItem role="menuitemcheckbox" aria-checked={puesta} onClick={onClick}>
      <span class="min-w-0 flex-1 truncate">{children}</span>
      <Icon name="check" size={14} class={cx('text-primary shrink-0', !puesta && 'invisible')} />
    </MenuItem>
  );
}

/** Cómo va el pase: segundos por foto, orden, bucle y pantalla completa. */
function OpcionesDelPase({
  t,
  pase,
  onCambiar,
}: {
  t: ReturnType<typeof useT>;
  pase: Pase;
  onCambiar: (parte: Partial<Pase>) => void;
}): JSX.Element {
  return (
    <Dropdown
      label={t('viewer.slideshowSettings')}
      align="end"
      trigger={(props) => (
        <IconButton {...props} label={t('viewer.slideshowSettings')} size="lg">
          <Icon name="settings" />
        </IconButton>
      )}
    >
      {SEGUNDOS_PASE.map((n) => (
        <Marcable key={n} puesta={pase.segundos === n} onClick={() => onCambiar({ segundos: n })}>
          {t('viewer.slideshowSeconds', { count: n })}
        </Marcable>
      ))}
      <MenuSeparator />
      <Marcable puesta={pase.aleatorio} onClick={() => onCambiar({ aleatorio: !pase.aleatorio })}>
        {t('viewer.slideshowShuffle')}
      </Marcable>
      <Marcable puesta={pase.bucle} onClick={() => onCambiar({ bucle: !pase.bucle })}>
        {t('viewer.slideshowLoop')}
      </Marcable>
      {typeof document !== 'undefined' && document.fullscreenEnabled ? (
        <Marcable puesta={pase.completa} onClick={() => onCambiar({ completa: !pase.completa })}>
          {t('viewer.slideshowFullscreen')}
        </Marcable>
      ) : null}
    </Dropdown>
  );
}

/**
 * Las etiquetas de la foto. Pulsar una la busca en la galería; con `onCambiar`, además, se
 * quitan con su aspa y se añaden escribiéndolas.
 */
function EtiquetasDeLaFoto({
  t,
  etiquetas,
  ocupada,
  onCambiar,
  onBuscar,
}: {
  t: ReturnType<typeof useT>;
  etiquetas: readonly string[];
  ocupada: boolean;
  /** Dice si se guardó: lo escrito solo se borra del campo entonces. */
  onCambiar?: ((c: CambioDeEtiqueta) => Promise<boolean>) | undefined;
  onBuscar?: ((etiqueta: string) => void) | undefined;
}): JSX.Element | null {
  const campo = useId();
  const [nueva, setNueva] = useState('');
  if (etiquetas.length === 0 && !onCambiar) return null;
  return (
    <div class="mt-3 space-y-2">
      <h4 class="text-text text-xs font-semibold">{t('viewer.infoTags')}</h4>
      {etiquetas.length > 0 ? (
        <ul class="flex flex-wrap gap-1">
          {etiquetas.map((e) => (
            <li
              key={e}
              class="bg-surface border-border flex max-w-full items-center rounded-sm border text-xs"
            >
              <a
                href={`${RUTA}?q=${encodeURIComponent(e)}`}
                title={t('viewer.searchTag', { tag: e })}
                class="sytue-focus-ring text-text-muted hover:text-text flex min-w-0 items-center rounded-sm px-2 py-0.5 pointer-coarse:min-h-[max(44px,2.75rem)]"
                onClick={(ev) => {
                  if (!onBuscar || ev.ctrlKey || ev.metaKey || ev.shiftKey) return;
                  ev.preventDefault();
                  onBuscar(e);
                }}
              >
                <span class="truncate">#{e}</span>
              </a>
              {onCambiar ? (
                <IconButton
                  label={t('viewer.removeTag', { tag: e })}
                  size="sm"
                  disabled={ocupada}
                  onClick={() => void onCambiar({ quitar: e })}
                >
                  <Icon name="close" size={12} />
                </IconButton>
              ) : null}
            </li>
          ))}
        </ul>
      ) : null}
      {onCambiar ? (
        <form
          class="flex gap-2"
          onSubmit={(ev) => {
            ev.preventDefault();
            if (ocupada || nueva.trim() === '') return;
            void onCambiar({ anyadir: nueva }).then((ok) => {
              if (ok) setNueva('');
            });
          }}
        >
          <Input
            id={campo}
            type="text"
            value={nueva}
            maxLength={60}
            aria-label={t('viewer.addTag')}
            placeholder={t('viewer.addTag')}
            onInput={(ev) => setNueva((ev.target as HTMLInputElement).value)}
            class={cx('min-w-0 flex-1', CAMPO_TACTIL)}
          />
          <IconButton
            type="submit"
            label={t('viewer.addTag')}
            size="lg"
            disabled={ocupada || nueva.trim() === ''}
          >
            <Icon name="plus" />
          </IconButton>
        </form>
      ) : null}
    </div>
  );
}

/**
 * Preguntarle a Sytue AI algo sobre esta foto.
 *
 * LA RESPUESTA NO SE GUARDA, y se dice debajo. Describir sí escribe en la foto
 * —es su texto alternativo, un dato suyo—, pero «¿qué pone en ese cartel?» es
 * una conversación sobre la foto: guardarla la convertiría en una ficha de
 * datos que nadie revisó y que además saldría en las búsquedas.
 *
 * Es un `<form>` de verdad y no un botón suelto porque escribir y pulsar Intro
 * es como se hace una pregunta; con un `onClick` habría que reimplementar esa
 * tecla, y peor.
 */
function PreguntarPorLaFoto({
  id,
  original,
  locale,
  t,
}: {
  id: string;
  /** La foto descifrada, si es de la bóveda: el servidor no puede abrirla por su id. */
  original?: Blob | undefined;
  locale: Locale;
  t: ReturnType<typeof useT>;
}): JSX.Element {
  const campo = useId();
  const [pregunta, setPregunta] = useState('');
  const [respuesta, setRespuesta] = useState('');
  const [pensando, setPensando] = useState(false);

  const enviar = async (e: Event) => {
    e.preventDefault();
    const texto = pregunta.trim();
    if (!texto || pensando) return;
    setPensando(true);
    setRespuesta('');
    try {
      const foto = original ? { imagen: await imagenParaIA(original) } : { id };
      setRespuesta(await preguntarFoto(foto, texto));
    } catch (err) {
      setRespuesta(
        String(err).includes('ai_not_configured')
          ? t('viewer.describeUnavailable')
          : t('viewer.askFailed'),
      );
    } finally {
      setPensando(false);
    }
  };

  return (
    <form onSubmit={(e) => void enviar(e)} class="border-border mt-4 border-t pt-4">
      <label for={campo} class="text-text-muted mb-1 block text-sm">
        {t('viewer.ask')}
      </label>
      <div class="flex gap-2">
        <Input
          id={campo}
          type="text"
          value={pregunta}
          maxLength={300}
          placeholder={t('viewer.askPlaceholder')}
          onInput={(e) => setPregunta((e.target as HTMLInputElement).value)}
          class={cx('min-w-0 flex-1', CAMPO_TACTIL)}
        />
        <Button type="submit" variant="secondary" disabled={pensando || pregunta.trim() === ''}>
          {t('viewer.askSend')}
        </Button>
      </div>
      <p class="text-text-muted mt-2 text-sm" role="status" aria-live="polite">
        {pensando ? t('viewer.describing') : respuesta}
      </p>
      <p class="text-text-muted mt-2 text-xs">{t('viewer.askNotSaved')}</p>
      {original ? <AvisoIACifrada locale={locale} class="mt-2" /> : null}
    </form>
  );
}

/**
 * Dónde se hizo la foto: las coordenadas, y un enlace a un mapa.
 *
 * Cuatro decimales y no los que vengan: son unos once metros, que es lo que de
 * verdad sabe un GPS de móvil, y más cifras darían una precisión que el dato no
 * tiene.
 *
 * El mapa es un ENLACE, no un mapa incrustado: incrustarlo llamaría a un
 * servicio de fuera nada más abrir la ficha, con la posición de la foto dentro,
 * sin que nadie lo haya pedido. Así solo sale de aquí si se pulsa, y va sin
 * referente.
 */
function Lugar({
  id,
  lugar,
  t,
}: {
  id: string;
  lugar: { lat: number; lon: number };
  t: ReturnType<typeof useT>;
}): JSX.Element {
  const { lat, lon } = lugar;
  return (
    <>
      <span class="tabular-nums">
        {lat.toFixed(4)}, {lon.toFixed(4)}
      </span>{' '}
      <a
        href={`https://www.openstreetmap.org/?mlat=${lat}&mlon=${lon}#map=15/${lat}/${lon}`}
        target="_blank"
        rel="noreferrer noopener"
        class="sytue-focus-ring rounded-sm underline"
      >
        {t('viewer.infoPlaceMap')}
      </a>{' '}
      {/* «Por aquí» se pregunta desde la foto, no desde un mapa: quien mira una
          foto de una playa quiere las OTRAS de esa playa, y eso no se pide con
          unas coordenadas en la mano. */}
      <a
        href={`${RUTA}nearby?id=${encodeURIComponent(id)}`}
        class="sytue-focus-ring rounded-sm underline"
      >
        {t('viewer.infoPlaceNearby')}
      </a>
    </>
  );
}

function GlifoPlay(): JSX.Element {
  return <Glifo d="M7 5v14l12-7z" size={16} fill="currentColor" stroke="none" />;
}

function GlifoPausa(): JSX.Element {
  return <Glifo d="M7 5h4v14H7zm6 0h4v14h-4z" size={16} fill="currentColor" stroke="none" />;
}

/** El filete que separa dos grupos de mandos en una barra. */
export function Filete(): JSX.Element {
  return <span class="bg-border mx-1 h-5 w-px shrink-0" aria-hidden="true" />;
}
