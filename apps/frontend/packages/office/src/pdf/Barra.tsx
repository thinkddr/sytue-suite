/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cinta de Sytue CertiPDF.
 *
 * ERA UNA BARRA ÚNICA de 415 px con catorce herramientas, seis colores, el
 * grosor, la paginación, el zoom y seis diálogos, todo a la vez. Cabía en un
 * portátil y en un teléfono había que arrastrarla de lado para llegar al final.
 * Peor que eso: para encontrar «censurar» había que leerla entera, porque nada
 * decía qué era cada tramo.
 *
 * AHORA SON PESTAÑAS, como en el editor de documentos de esta misma app, y por
 * el mismo motivo: en un programa con sesenta acciones lo que ahorra tiempo no
 * es tenerlas a la vista, es saber dónde mirar. Cada pestaña enseña lo suyo con
 * el rótulo del grupo debajo, así que «Firmar» se busca en Firmar y no
 * recorriendo iconos.
 *
 * SE REUTILIZA `RibbonGroup` del editor —no una copia— para que las dos cintas
 * de la app sean la misma cinta: mismos altos, mismos rótulos y el mismo
 * comportamiento al envolver en pantallas estrechas.
 *
 * Y lo que el documento PROHÍBE no se enseña deshabilitado a secas: se enseña
 * con el motivo. Un botón gris sin explicación hace que la gente pruebe tres
 * veces.
 */
import type { JSX } from 'preact';
import { useContext, useEffect, useState } from 'preact/hooks';
import { appUrl, driveFolderUrl } from '@sytue/config';
import { abrirPaleta } from '@sytue/shell';
import { Glifo, Icon, Spinner, Toolbar, cx, useAtajo, useTablist, type IconName } from '@sytue/ui';
import { EditorIcon } from '../editor/icons';
import { RibbonGroup } from '../editor/ribbon/primitives';
import { FlechasTira, mascaraScrollX, revelarEnTira, useScrollRestante } from '@sytue/ui';
import type { DocsKey, DocsT, docsT } from '../i18n';
import { puedeAnotar, puedeCopiar, puedeImprimir, type Permisos } from './api';
import { COLORES } from './comentarios';
import { MARCAS, type Marca } from './marcasDeRellenar';
import type { Dialogo } from './Paneles';
import { RotulosContext } from './rotulos';
import {
  BotonDeColumna,
  BotonesDeLectura,
  BotonesDeLupa,
  BotonesDeReglas,
  BotonesDePaginas,
  BotonesDeRastro,
  BotonesDeSacar,
  TrazoLibre,
} from './CintaDeVista';
import { GROSOR } from './trazoDeHerramienta';
import { useVista } from './vista';
import { MenuDeMedidas } from './MenuDeMedidas';
import { MenuDeZoom } from './MenuDeZoom';
import { PASO_DE_ZOOM, type Ajuste } from './visor';

export type Herramienta =
  | 'mano'
  | 'resaltar'
  | 'zona'
  | 'subrayar'
  | 'ondular'
  | 'tachar'
  | 'reemplazar'
  | 'insertar'
  | 'nota'
  | 'lapiz'
  | 'goma'
  | 'rectangulo'
  | 'elipse'
  | 'linea'
  | 'flecha'
  | 'polilinea'
  | 'poligono'
  | 'nube'
  | 'medida'
  | 'perimetro'
  | 'area'
  | 'angulo'
  | 'diametro'
  | 'radio'
  | 'arco'
  | 'circulo'
  | 'volumen'
  | 'texto'
  | 'llamada'
  | 'sello'
  | 'adjunto'
  | 'enlace'
  | 'multimedia'
  | Marca
  | 'campo'
  | 'imagen'
  | 'objetos'
  | 'bloque'
  | 'recorte'
  | 'censura'
  // La de «Vista», que no toca nada: su botón está con los del zoom.
  | 'ampliar'
  // No va en la cinta: se coge desde la lista de artículos.
  | 'articulo'
  // Traza una línea de longitud conocida para deducir la escala del plano.
  | 'calibrar';

export interface PropsDeCinta {
  t: ReturnType<typeof docsT>;
  herramienta: Herramienta;
  onHerramienta: (h: Herramienta) => void;
  /** La del plano que se mide, 1:escala, como se escribe. */
  escala: string;
  onEscala: (e: string) => void;
  /** Si la página activa ya declara escala `/VP` (formateada para el idioma), se indica. */
  escalaDelPlano?: string | undefined;
  /** Si el cambio de escala aplica solo a la página activa o a todas. */
  alcanceEscala?: 'pagina' | 'todas' | undefined;
  onAlcanceEscala?: ((a: 'pagina' | 'todas') => void) | undefined;
  /** Entra o sale del modo de calibración por línea conocida. */
  onCalibrar?: (() => void) | undefined;
  /** Guarda la escala actual en el `/VP` de la página (o de todas). */
  onGuardarEscala?: (() => void) | undefined;
  color: string;
  onColor: (c: string) => void;
  grosor: number;
  onGrosor: (g: number) => void;
  zoom: number;
  ajuste: Ajuste;
  onZoom: (delta: number) => void;
  onPonerZoom: (zoom: number) => void;
  onAjuste: (a: Ajuste) => void;
  dosPaginas: boolean;
  onDosPaginas: (v: boolean) => void;
  leyendo: boolean;
  onLeer: () => void;
  /** El documento en Word, Excel, PowerPoint, HTML o texto. */
  onExportar: (enImagenes?: boolean) => void;
  /** El texto fuera del PDF: el del documento entero, el resumen de los comentarios y el
   *  de la página que se está mirando. */
  onDescargarTexto: () => void;
  onResumenComentarios: () => void;
  onCopiarPagina: () => void;
  /** Alguna página tiene puesta una caja: por dónde se corta, la sangre… */
  conCajas: boolean;
  pagina: number;
  total: number;
  onIrA: (n: number) => void;
  /** Lo que se escribe en la caja: una página por su nombre o por su número. */
  onIrAEscrita: (escrito: string) => void;
  /** `apartado`: por dónde se abre, si no es por el principio (`llevarA`). */
  onDialogo: (d: Dialogo, apartado?: DocsKey) => void;
  permisos: Permisos;
  trabajando: boolean;
  /** Lo que se está preparando, si es largo («Preparando 8 de 20 páginas…»). */
  progreso?: string | undefined;
  /** Dónde se baja el documento tal como está en Drive (`/api/pdf-descargar`). */
  urlDescarga: string;
  /** El nombre del fichero al bajarlo, cuando la URL no lo dice (un `blob:` local). */
  nombreDescarga?: string | undefined;
  /** Lo que hay que guardar antes de bajarlo; contesta si se pudo. */
  onDescargar?: (() => Promise<boolean>) | undefined;
  onImprimir: () => void;
  panelAbierto: boolean;
  onPanelAbierto: (abierto: boolean) => void;
  /** Carpeta de Drive desde la que se abrió el PDF, si vino de allí. */
  volverA?: string | undefined;
  /**
   * Lo que este estudio no puede hacer: el de un PDF de la bóveda (ADR 0086), donde el
   * motor corre en el dispositivo y lo que solo hace el servidor no está. Se enseña
   * apagado y con su motivo, como lo que el documento prohíbe.
   */
  noDisponible?: NoDisponible | undefined;
}

export interface NoDisponible {
  dialogos: readonly Dialogo[];
  herramientas: readonly Herramienta[];
  /** Leer en voz alta e imprimir. */
  leer: boolean;
  imprimir: boolean;
  motivo: string;
}

type Icono = IconName | (() => JSX.Element);

const Borrador = () => <EditorIcon name="eraser" size="md" />;
const Punto = () => <Glifo size={16} d="M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8Z" fill="currentColor" />;
const Aro = () => <Glifo size={16} d="M12 5a7 7 0 1 0 0 14 7 7 0 0 0 0-14Z" />;

/**
 * Herramienta → clave de traducción e icono.
 *
 * El icono es el NOMBRE de un glifo de `@sytue/ui`, no un carácter: aquí había
 * catorce emoji (✋ 🖍 💬 ✏️ 📐 🏷) y dos apaños con diacrítico (`U̲`, `S̶`), que
 * se pintaban a todo color sobre marfil y grafito y medían distinto en cada
 * sistema —cada emoji trae su propio avance tipográfico—, así que ni el ancho de
 * la fila era el mismo en un iPhone que en un Android.
 */
export const HERRAMIENTAS: { id: Herramienta; clave: DocsKey; icono: Icono; grupo: number }[] = [
  { id: 'mano', clave: 'pdf.tool.hand', icono: 'hand', grupo: 0 },
  { id: 'resaltar', clave: 'pdf.tool.highlight', icono: 'highlighter', grupo: 1 },
  // Lo que no es texto: un trozo de un plano, una foto, un escaneo.
  { id: 'zona', clave: 'pdf.tool.highlightArea', icono: 'highlightArea', grupo: 1 },
  { id: 'subrayar', clave: 'pdf.tool.underline', icono: 'underline', grupo: 1 },
  { id: 'ondular', clave: 'pdf.tool.squiggle', icono: 'squiggle', grupo: 1 },
  { id: 'tachar', clave: 'pdf.tool.strike', icono: 'strikethrough', grupo: 1 },
  { id: 'reemplazar', clave: 'pdf.tool.replaceText', icono: 'replaceText', grupo: 1 },
  { id: 'insertar', clave: 'pdf.tool.insertText', icono: 'insertText', grupo: 1 },
  { id: 'nota', clave: 'pdf.tool.note', icono: 'comment', grupo: 1 },
  { id: 'lapiz', clave: 'pdf.tool.pen', icono: 'pen', grupo: 2 },
  { id: 'goma', clave: 'drawing.tool.eraser', icono: Borrador, grupo: 2 },
  { id: 'rectangulo', clave: 'pdf.tool.rect', icono: 'square', grupo: 2 },
  { id: 'elipse', clave: 'pdf.tool.ellipse', icono: 'circle', grupo: 2 },
  { id: 'linea', clave: 'pdf.tool.line', icono: 'line', grupo: 2 },
  { id: 'flecha', clave: 'pdf.tool.arrow', icono: 'arrowUpRight', grupo: 2 },
  { id: 'polilinea', clave: 'pdf.tool.polyline', icono: 'polyline', grupo: 2 },
  { id: 'poligono', clave: 'pdf.tool.polygon', icono: 'polygon', grupo: 2 },
  { id: 'nube', clave: 'pdf.tool.cloud', icono: 'cloud', grupo: 2 },
  { id: 'medida', clave: 'pdf.tool.measure', icono: 'ruler', grupo: 2 },
  { id: 'perimetro', clave: 'pdf.tool.perimeter', icono: 'perimeter', grupo: 2 },
  { id: 'area', clave: 'pdf.tool.area', icono: 'area', grupo: 2 },
  { id: 'angulo', clave: 'pdf.tool.angle', icono: 'angle', grupo: 2 },
  { id: 'diametro', clave: 'pdf.tool.diameter', icono: 'diameter', grupo: 2 },
  { id: 'radio', clave: 'pdf.tool.radius', icono: 'radius', grupo: 2 },
  { id: 'arco', clave: 'pdf.tool.arcRadius', icono: 'arcRadius', grupo: 2 },
  { id: 'circulo', clave: 'pdf.tool.circleArea', icono: 'circleArea', grupo: 2 },
  { id: 'volumen', clave: 'pdf.tool.volume', icono: 'volume', grupo: 2 },
  { id: 'texto', clave: 'pdf.tool.text', icono: 'text', grupo: 2 },
  { id: 'llamada', clave: 'pdf.tool.callout', icono: 'callout', grupo: 2 },
  { id: 'sello', clave: 'pdf.tool.stamp', icono: 'stamp', grupo: 2 },
  // Un fichero en la página: el clip de Foxit y Acrobat. Es un comentario más.
  { id: 'adjunto', clave: 'pdf.tool.attach', icono: 'clip', grupo: 2 },
  { id: 'enlace', clave: 'pdf.tool.link', icono: 'link', grupo: 2 },
  { id: 'multimedia', clave: 'pdf.tool.media', icono: 'video', grupo: 2 },
  { id: 'visto', clave: 'pdf.mark.check', icono: 'check', grupo: 2 },
  { id: 'aspa', clave: 'pdf.mark.cross', icono: 'close', grupo: 2 },
  { id: 'punto', clave: 'pdf.mark.dot', icono: Punto, grupo: 2 },
  { id: 'aro', clave: 'pdf.mark.circle', icono: Aro, grupo: 2 },
  { id: 'raya', clave: 'pdf.mark.line', icono: 'minus', grupo: 2 },
  // Crear un campo NO es anotar: convierte el documento en un formulario que
  // otro va a rellenar. Va en su propio grupo por eso, no por el icono.
  { id: 'campo', clave: 'pdf.tool.field', icono: 'formField', grupo: 3 },
  // Recortar NO toca el documento: se lleva un trozo de la página como imagen.
  // Por eso va con el campo y no con las anotaciones.
  { id: 'recorte', clave: 'pdf.tool.snapshot', icono: 'recorte', grupo: 3 },
  // Las imágenes del propio documento, no un comentario encima.
  { id: 'imagen', clave: 'pdf.tool.image', icono: 'image', grupo: 3 },
  // Y sus formas: líneas, recuadros, dibujos.
  { id: 'objetos', clave: 'pdf.tool.objects', icono: 'formas', grupo: 3 },
  { id: 'bloque', clave: 'pdf.tool.block', icono: 'text', grupo: 3 },
  // Censurar va en su propio grupo y el último: es lo único de la barra que
  // DESTRUYE contenido, y ponerlo junto al resaltador es invitar a confundirlos.
  { id: 'censura', clave: 'pdf.tool.redact', icono: 'redact', grupo: 4 },
];

/** Pestañas de la cinta, en el orden en que se usan a lo largo de un documento. */
export type Pestana = 'inicio' | 'anotar' | 'formulario' | 'organizar' | 'firmar' | 'ver';

export const PESTANAS: { id: Pestana; clave: DocsKey }[] = [
  { id: 'inicio', clave: 'ribbon.tab.home' },
  { id: 'anotar', clave: 'pdf.ribbon.tab.annotate' },
  { id: 'formulario', clave: 'pdf.ribbon.tab.form' },
  { id: 'organizar', clave: 'pdf.menu.organize' },
  // «Firmar» y no «Proteger» (orden del dueño, 2026-10-16): firmar es a lo que se
  // viene a CertiPDF, y la pestaña se llamaba como su botón de contraseñas. El rótulo
  // es el del botón «Firmar», como «Organizar» es el del suyo: `pdf.menu.protect`
  // sigue nombrando ese botón, que sí protege.
  { id: 'firmar', clave: 'pdf.menu.sign' },
  { id: 'ver', clave: 'ribbon.tab.view' },
];

const IDS_PESTANAS = PESTANAS.map((x) => x.id);

/** Qué herramientas viven en cada pestaña. Las que no aparecen aquí no existen. */
export const EN_PESTANA: Record<Pestana, Herramienta[]> = {
  inicio: [
    'mano',
    'resaltar',
    'zona',
    'subrayar',
    'ondular',
    'tachar',
    'reemplazar',
    'insertar',
    'nota',
  ],
  anotar: [
    'lapiz',
    'goma',
    'rectangulo',
    'elipse',
    'linea',
    'flecha',
    'polilinea',
    'poligono',
    'nube',
    'texto',
    'llamada',
    'sello',
    'adjunto',
    'enlace',
    'multimedia',
  ],
  formulario: ['campo', 'recorte'],
  // Lo que cambia el contenido de las páginas, con las marcas de agua y los encabezados.
  organizar: ['bloque', 'imagen', 'objetos'],
  // Censurar es lo único de la cinta que DESTRUYE contenido: vive en Firmar, con
  // la contraseña, lejos del resaltador con el que se confundía.
  firmar: ['censura'],
  ver: [],
};

/** Las que no dibujan con el color y el grosor elegidos. */
const SIN_TRAZO: Herramienta[] = [
  'mano',
  'multimedia',
  'recorte',
  'imagen',
  'objetos',
  'bloque',
  'censura',
  'calibrar',
];

/** Las de medir, en su grupo de «Anotar» con la escala del plano, y las de su menú. */
export const MEDIR: Herramienta[] = ['medida', 'perimetro', 'area'];
export const MAS_MEDIDAS: Herramienta[] = [
  'angulo',
  'diametro',
  'radio',
  'arco',
  'circulo',
  'volumen',
];

export function BarraHerramientas(p: PropsDeCinta) {
  const { t } = p;
  const [pestana, setPestana] = useState<Pestana>('inicio');
  // Mismo aviso que la tira de pestañas del editor: sin él, una fila que se
  // desliza parece terminar en el borde de la pantalla. Por los dos lados, con las
  // flechas del puntero (`FlechasTira`), como `ui.ConFundidos` en Fyne.
  const { ref, queda, antes } = useScrollRestante<HTMLDivElement>();
  // Y la fila de pestañas, que no lo llevaba: en el teléfono acababa en «Organizar»,
  // justo en el hueco antes de «Firmar», y nada decía que seguían dos más.
  const tira = useScrollRestante<HTMLDivElement>();
  const refPestanas = tira.ref;
  // La pestaña que se abre se ve entera y su banda empieza por el principio: en el teléfono,
  // pulsar la mitad que asomaba de «Vista» la dejaba cortada, con los botones de la anterior
  // corridos. En Fyne, `Barra.trasComponer`.
  useEffect(() => {
    const suya = refPestanas.current?.querySelector<HTMLElement>('[aria-selected="true"]');
    if (refPestanas.current && suya) revelarEnTira(refPestanas.current, suya);
    if (ref.current) ref.current.scrollLeft = 0;
  }, [pestana, ref, refPestanas]);
  const atajoFunciones = useAtajo('Ctrl K');
  const anotable = puedeAnotar(p.permisos);
  const sinDialogo = (d: Dialogo) => p.noDisponible?.dialogos.includes(d) ?? false;
  const sinHerramienta = (h: Herramienta) => p.noDisponible?.herramientas.includes(h) ?? false;
  /** El botón de un diálogo: apagado mientras se trabaja o, con su motivo, si aquí no está. */
  const dialogo = (d: Exclude<Dialogo, null>) => ({
    onClick: () => p.onDialogo(d),
    disabled: p.trabajando || sinDialogo(d),
    motivo: sinDialogo(d) ? p.noDisponible?.motivo : undefined,
  });

  const filas = (ids: Herramienta[]) =>
    ids
      .map((id) => HERRAMIENTAS.find((h) => h.id === id))
      .filter((h): h is (typeof HERRAMIENTAS)[number] => h !== undefined);
  const enColumna = useVista()?.columna === true;
  const ampliando = p.herramienta === 'ampliar';
  const herramientas = filas(EN_PESTANA[pestana]);
  const boton = (h: (typeof HERRAMIENTAS)[number]) => (
    <BotonHerramienta
      key={h.id}
      activo={p.herramienta === h.id}
      titulo={t(h.clave)}
      icono={h.icono}
      deshabilitado={(h.id !== 'mano' && !anotable) || sinHerramienta(h.id)}
      motivo={sinHerramienta(h.id) ? (p.noDisponible?.motivo ?? '') : t('pdf.blocked.annotate')}
      onClick={() => p.onHerramienta(h.id)}
    />
  );
  // El color y el grosor solo pintan donde hay algo que dibujar. La censura no:
  // lo suyo está en su «Aspecto…», y seis colores que no cambian nada eran la mitad
  // de la pestaña de firmar.
  const conTrazo = herramientas.some((h) => !SIN_TRAZO.includes(h.id));

  // Roving tabindex, flechas y enlace pestaña-panel (@sytue/ui): ver `useTablist`.
  const tl = useTablist(IDS_PESTANAS, pestana, setPestana);

  return (
    <div class="sytue-sheet-corners border-border bg-surface flex flex-col border-b [--sytue-sheet-bl:0px] [--sytue-sheet-br:0px]">
      {/* Fila de pestañas. En el teléfono se desliza: seis rótulos no caben en
          320 px, y plegarlos en un menú esconde justo lo que hay que ver. */}
      <div class="flex items-center gap-1 px-1 pt-1">
        {/* LA SALIDA, lo primero y como en los otros tres editores. CertiPDF no
            tenía ninguna: se salía por el conmutador de nueve puntos, que es una
            puerta escondida al lado del «<» que Docus, Calcus y Diapos llevan en
            su cabecera. Va al Hub por el mismo motivo que ellos: `/docs/` es la
            lista genérica sin producto, la portada conjunta que se decidió no
            tener.

            Es un `<a>` y no un botón porque es navegación: así se abre en otra
            pestaña con el clic central o con Cmd, como cualquier enlace. */}
        {/* Con `volverA`, la salida devuelve A DONDE SE ENTRÓ: quien abrió el
            PDF desde su carpeta de Drive no venía del Hub, y dejarlo allí le
            obliga a rehacer el camino a mano. Sin él, al Hub como siempre. */}
        <a
          href={p.volverA ? driveFolderUrl(p.volverA) : appUrl('one')}
          aria-label={p.volverA ? t('pdf.backToDrive') : t('pdf.back')}
          title={p.volverA ? t('pdf.backToDrive') : t('pdf.back')}
          class="sytue-focus-ring text-text hover:bg-bg-subtle flex h-9 w-9 shrink-0 items-center justify-center rounded-md"
        >
          <Icon name="chevronLeft" size={18} />
        </a>
        <button
          type="button"
          class="sytue-focus-ring text-text hover:bg-bg-subtle rounded-control mr-1 flex h-9 w-9 shrink-0 items-center justify-center lg:hidden"
          aria-expanded={p.panelAbierto}
          aria-controls="pdf-panel"
          aria-label={t('pdf.panel.title')}
          title={t('pdf.panel.title')}
          onClick={() => p.onPanelAbierto(!p.panelAbierto)}
        >
          <Icon name="menu" size={18} />
        </button>
        <BotonDeColumna t={t} class="mr-1 h-9 w-9 lg:hidden" />
        {/* `data-scroll-x`: la tira de pestañas se desliza de lado A PROPÓSITO en
            pantallas estrechas, igual que la cinta de abajo. Sin declararlo, el
            barrido de desbordamiento lo contaba como defecto (+187px en iPhone
            SE, +117 en iPhone 12, señalando el botón «Ver»). */}
        <div class="relative flex min-w-0">
          {/* eslint-disable-next-line jsx-a11y/interactive-supports-focus -- el tablist no se enfoca: lo hace su pestaña activa (roving) */}
          <div
            ref={tira.ref}
            data-scroll-x
            class={cx(
              'flex min-w-0 gap-0.5 overflow-x-auto',
              mascaraScrollX(tira.antes, tira.queda),
            )}
            role="tablist"
            aria-label={t('pdf.tools')}
            onKeyDown={tl.onKeyDown}
          >
            {PESTANAS.map((x) => (
              <button
                key={x.id}
                type="button"
                {...tl.tab(x.id)}
                class={cx(
                  'sytue-focus-ring shrink-0 rounded-t-md px-3 py-1.5 text-xs font-medium whitespace-nowrap transition-colors',
                  pestana === x.id
                    ? 'bg-bg-subtle text-text'
                    : 'text-text-muted hover:bg-bg-subtle hover:text-text',
                )}
              >
                {t(x.clave)}
              </button>
            ))}
          </div>
          <FlechasTira tira={tira.ref} antes={tira.antes} queda={tira.queda} />
        </div>
        <div class="flex-1" />
        {/* «Dime qué quieres hacer» de Foxit: lo de todas las pestañas, por su nombre. */}
        <button
          type="button"
          class="sytue-focus-ring text-text hover:bg-bg-subtle rounded-control flex h-9 w-9 shrink-0 items-center justify-center"
          aria-label={t('pdf.functions.search')}
          title={[t('pdf.functions.search'), atajoFunciones].filter(Boolean).join(' · ')}
          onClick={abrirPaleta}
        >
          <Icon name="search" size={18} />
        </button>
        {p.trabajando && (
          <span class="text-text-muted mr-2 flex shrink-0 items-center gap-1.5 text-xs">
            <Spinner size={16} label={p.progreso ?? t('pdf.working')} />
            {/* Visible y no solo anunciada: pedir las hojas de un documento largo para
                imprimirlo tarda, y un círculo que gira sin más parece colgado. */}
            {p.progreso && <span class="hidden tabular-nums sm:inline">{p.progreso}</span>}
          </span>
        )}
      </div>

      {/* Grupos de la pestaña activa. Se desliza de lado en pantallas estrechas,
          igual que la cinta del editor: envolver de verdad son varias filas, y en
          un visor de documentos el alto ES el producto. */}
      <div {...tl.panel} class="relative">
        <Toolbar
          ref={ref}
          data-scroll-x
          class={cx(
            'bg-bg-subtle flex items-stretch gap-1 overflow-x-auto px-1 py-0.5',
            mascaraScrollX(antes, queda),
          )}
          aria-label={t(PESTANAS.find((x) => x.id === pestana)!.clave)}
        >
          {/* Lo primero de Firmar es firmar. Detrás, lo que protege el documento
              —quién lo abre y qué se le puede hacer— y, la última, la censura:
              son los pasos con que se cierra un documento antes de enviarlo, y
              Foxit, PDF-XChange y Nitro los reúnen también en una sola pestaña. */}
          {pestana === 'firmar' && (
            <>
              <RibbonGroup label={t('pdf.panel.signatures')}>
                <BotonTexto {...dialogo('firmar')}>{t('pdf.menu.sign')}</BotonTexto>
                <BotonTexto {...dialogo('pedirFirma')}>{t('pdf.menu.requestSignature')}</BotonTexto>
              </RibbonGroup>
              <RibbonGroup label={t('pdf.ribbon.group.security')}>
                <BotonTexto {...dialogo('proteger')}>{t('pdf.menu.protect')}</BotonTexto>
              </RibbonGroup>
            </>
          )}

          {herramientas.length > 0 && (
            <RibbonGroup label={t('pdf.tools')}>{herramientas.map(boton)}</RibbonGroup>
          )}

          {pestana === 'anotar' && (
            <RibbonGroup label={t('pdf.ribbon.group.measure')}>
              {filas(MEDIR).map(boton)}
              <MenuDeMedidas
                t={t}
                medidas={filas(MAS_MEDIDAS)}
                puesta={p.herramienta}
                deshabilitado={!anotable}
                onHerramienta={p.onHerramienta}
              />
              {/* A 1:100, un centímetro del papel es un metro del plano. */}
              <label class="text-text-muted flex items-center gap-1 text-xs">
                <span aria-hidden="true">1 :</span>
                <input
                  type="text"
                  inputMode="decimal"
                  value={p.escala}
                  onInput={(e) => p.onEscala((e.target as HTMLInputElement).value)}
                  aria-label={t('pdf.measure.scale')}
                  title={t('pdf.measure.scale')}
                  class="border-border bg-surface text-text sytue-focus-ring w-14 rounded border px-1.5 py-1 text-xs"
                />
              </label>
              {p.escalaDelPlano && (
                <span
                  data-escala-plano
                  class="border-border bg-surface text-text-muted shrink-0 rounded border px-1.5 py-0.5 text-[11px] whitespace-nowrap"
                >
                  {t('pdf.measure.fromPlan', { n: p.escalaDelPlano })}
                </span>
              )}
              {p.onAlcanceEscala && p.total > 1 && (
                <select
                  value={p.alcanceEscala ?? 'pagina'}
                  onChange={(e) => p.onAlcanceEscala?.(e.currentTarget.value as 'pagina' | 'todas')}
                  aria-label={`${t('pdf.measure.scale')} (${t('pdf.pages.which')})`}
                  data-alcance-escala
                  class="border-border bg-surface text-text sytue-focus-ring h-7 shrink-0 rounded border px-1.5 text-xs"
                >
                  <option value="pagina">{t('pdf.measure.perPage')}</option>
                  <option value="todas">{t('pdf.measure.allPages')}</option>
                </select>
              )}
              {p.onCalibrar && (
                <BotonTexto
                  activo={p.herramienta === 'calibrar'}
                  disabled={!anotable || p.trabajando}
                  motivo={anotable ? undefined : t('pdf.blocked.annotate')}
                  onClick={p.onCalibrar}
                >
                  {t('pdf.measure.calibrate')}
                </BotonTexto>
              )}
              {p.onGuardarEscala && (
                <BotonTexto
                  disabled={!anotable || p.trabajando}
                  motivo={anotable ? undefined : t('pdf.blocked.annotate')}
                  onClick={p.onGuardarEscala}
                >
                  {t('pdf.measure.saveToPage')}
                </BotonTexto>
              )}
            </RibbonGroup>
          )}

          {pestana === 'formulario' && (
            <RibbonGroup label={t('pdf.ribbon.group.marks')}>
              {filas([...MARCAS]).map(boton)}
            </RibbonGroup>
          )}

          {conTrazo && (
            <RibbonGroup label={t('pdf.ribbon.group.stroke')}>
              {/* La paleta es UNA pieza del grupo, con su propio aire: a los 2 px del grupo
                  las seis muestras se tocaban, y la elegida (un 10 % mayor) pisaba a la de al
                  lado. Con el dedo el aire lo pone la diana de cada una. */}
              <div class="flex items-center gap-1.5 px-0.5 pointer-coarse:gap-0 pointer-coarse:px-0">
                {COLORES.map((c) => (
                  <button
                    key={c.valor}
                    type="button"
                    title={t(c.clave)}
                    aria-label={t(c.clave)}
                    aria-pressed={p.color === c.valor}
                    onClick={() => p.onColor(c.valor)}
                    // 24 px de caja (WCAG 2.5.8: eran 17,5, 1,25 rem con 1 rem en 14 px) y 44
                    // con el dedo, por el suelo táctil de la zona (`data-suelo-tactil`). Lo que
                    // crece hasta 44 es la DIANA: la muestra se queda en sus 24, centrada, en
                    // vez de hincharse en un disco de 44 pegado al siguiente.
                    class="sytue-focus-ring grid h-[24px] w-[24px] place-items-center rounded-full"
                  >
                    <span
                      aria-hidden="true"
                      class={cx(
                        'block h-[24px] w-[24px] rounded-full border transition',
                        p.color === c.valor ? 'border-text scale-110' : 'border-border',
                      )}
                      style={{ backgroundColor: c.valor }}
                    />
                  </button>
                ))}
              </div>
              <label class="text-text-muted ml-2 flex items-center gap-1 text-xs">
                {t('pdf.thickness')}
                <input
                  type="range"
                  min={GROSOR.minimo}
                  max={GROSOR.maximo}
                  step="1"
                  value={p.grosor}
                  onInput={(e) => p.onGrosor(Number((e.target as HTMLInputElement).value))}
                  // `accent-primary`: sin él era el azul de Chromium, el único de la cinta.
                  class="sytue-focus-ring accent-primary w-16"
                  aria-label={t('pdf.thickness')}
                />
              </label>
              <TrazoLibre t={t} herramienta={p.herramienta} color={p.color} onColor={p.onColor} />
            </RibbonGroup>
          )}

          {pestana === 'organizar' && (
            <RibbonGroup label={t('pdf.ribbon.group.document')}>
              <BotonTexto {...dialogo('organizar')}>{t('pdf.menu.organize')}</BotonTexto>
              <BotonesDePaginas t={t} trabajando={p.trabajando} />
              {/* «Crear → Portfolio PDF» de Foxit: este documento y otros, tal cual. */}
              <BotonTexto {...dialogo('cartera')}>{t('pdf.menu.portfolio')}</BotonTexto>
              <BotonTexto {...dialogo('herramientas')}>{t('pdf.menu.tools')}</BotonTexto>
              <BotonTexto {...dialogo('capas')}>{t('pdf.menu.stamp')}</BotonTexto>
              <BotonTexto {...dialogo('comparar')}>{t('pdf.menu.compare')}</BotonTexto>
              {/* Volver a como estaba antes de un cambio: el visor no tiene «Deshacer»,
                  pero Drive guarda cada escritura como una versión. */}
              <BotonTexto {...dialogo('versiones')}>{t('pdf.menu.versions')}</BotonTexto>
              {/* Lo que saca el documento de la app, detrás de lo que lo cambia y en el
                  mismo orden que la app nativa. Antes solo se bajaba desde dentro de
                  Firmar → aplicación oficial, que no es donde nadie lo busca, y no se
                  imprimía de ninguna forma: Ctrl+P sacaba la página del navegador. Es un
                  `<a>` porque es una descarga: el navegador la trata como tal. */}
              <a
                href={p.urlDescarga}
                download={p.nombreDescarga ?? true}
                onClick={(e) => {
                  const { onDescargar } = p;
                  if (!onDescargar) return;
                  e.preventDefault();
                  const enlace = e.currentTarget;
                  // Guardado, la pulsación se repite: ya no hay nada que guardar y el enlace
                  // puede ser otro (el del fichero recién escrito).
                  void onDescargar().then((ok) => ok && setTimeout(() => enlace.click(), 0));
                }}
                class={cx(CLASE_BOTON_TEXTO, 'inline-flex items-center')}
              >
                {t('pdf.menu.download')}
              </a>
              <BotonTexto
                onClick={() => p.onExportar()}
                disabled={p.trabajando || !puedeCopiar(p.permisos)}
                motivo={puedeCopiar(p.permisos) ? undefined : t('pdf.blocked.copy')}
              >
                {t('pdf.export.menu')}
              </BotonTexto>
              {/* El texto, para pegarlo donde no cabe un PDF; y el resumen de los
                  comentarios, para mandarlo o archivarlo sin el documento. */}
              <BotonTexto onClick={p.onDescargarTexto}>{t('pdf.text.download')}</BotonTexto>
              <BotonTexto onClick={p.onResumenComentarios}>{t('pdf.comments.summary')}</BotonTexto>
              <BotonTexto
                onClick={p.onImprimir}
                disabled={
                  p.trabajando || !puedeImprimir(p.permisos) || p.noDisponible?.imprimir === true
                }
                motivo={
                  p.noDisponible?.imprimir
                    ? p.noDisponible.motivo
                    : puedeImprimir(p.permisos)
                      ? undefined
                      : t('pdf.blocked.print')
                }
              >
                {t('pdf.menu.print')}
              </BotonTexto>
              <BotonesDeSacar
                t={t}
                permisos={p.permisos}
                trabajando={p.trabajando}
                sinImprimir={p.noDisponible?.imprimir ? p.noDisponible.motivo : undefined}
              />
            </RibbonGroup>
          )}

          {pestana === 'ver' && (
            <>
              <RibbonGroup label={t('pdf.ribbon.group.page')}>
                <BotonSimple
                  titulo={t('pdf.page.prev')}
                  onClick={() => p.onIrA(p.pagina - 1)}
                  icono="chevronLeft"
                  deshabilitado={p.pagina <= 1}
                />
                <CajaDePagina
                  t={t}
                  pagina={p.pagina}
                  total={p.total}
                  onIrAEscrita={p.onIrAEscrita}
                />
                <BotonSimple
                  titulo={t('pdf.page.next')}
                  onClick={() => p.onIrA(p.pagina + 1)}
                  icono="chevronRight"
                  deshabilitado={p.pagina >= p.total}
                />
                <BotonesDeRastro t={t} />
              </RibbonGroup>
              <RibbonGroup label={t('pdf.ribbon.group.zoom')}>
                <BotonSimple
                  titulo={t('pdf.zoom.out')}
                  onClick={() => p.onZoom(-PASO_DE_ZOOM)}
                  icono="minus"
                />
                {enColumna ? (
                  <span class="text-text-muted w-12 shrink-0 text-center text-xs tabular-nums">
                    {Math.round(p.zoom * 100)}%
                  </span>
                ) : (
                  <MenuDeZoom {...p} onZoom={p.onPonerZoom} />
                )}
                <BotonSimple
                  titulo={t('pdf.zoom.in')}
                  onClick={() => p.onZoom(PASO_DE_ZOOM)}
                  icono="plus"
                />
                <BotonSimple
                  titulo={t('pdf.zoom.width')}
                  activo={p.ajuste === 'ancho' && !enColumna}
                  onClick={() => p.onAjuste('ancho')}
                  icono="fitWidth"
                  deshabilitado={enColumna}
                />
                <BotonSimple
                  titulo={t('pdf.zoom.page')}
                  activo={p.ajuste === 'pagina' && !enColumna}
                  onClick={() => p.onAjuste('pagina')}
                  icono="fitPage"
                  deshabilitado={enColumna}
                />
                <BotonSimple
                  titulo={t('pdf.zoom.marquee')}
                  activo={ampliando}
                  onClick={() => p.onHerramienta(ampliando ? 'mano' : 'ampliar')}
                  icono="ampliarRecuadro"
                  deshabilitado={enColumna}
                />
                <BotonesDeLupa t={t} />
              </RibbonGroup>
              <RibbonGroup label={t('pdf.ribbon.group.reading')}>
                <BotonSimple
                  titulo={t('pdf.view.twoUp')}
                  activo={p.dosPaginas && !enColumna}
                  onClick={() => p.onDosPaginas(!p.dosPaginas)}
                  icono="dosPaginas"
                  deshabilitado={enColumna}
                />
                <BotonSimple
                  titulo={t(p.leyendo ? 'pdf.speak.stop' : 'pdf.speak.start')}
                  activo={p.leyendo}
                  onClick={p.onLeer}
                  icono="voz"
                  deshabilitado={p.noDisponible?.leer === true}
                />
                <BotonesDeLectura
                  t={t}
                  herramienta={p.herramienta}
                  onHerramienta={p.onHerramienta}
                />
                <BotonTexto onClick={p.onCopiarPagina}>{t('pdf.text.copyPage')}</BotonTexto>
              </RibbonGroup>
              <RibbonGroup label={t('pdf.ribbon.group.rulers')}>
                <BotonesDeReglas t={t} conCajas={p.conCajas} />
              </RibbonGroup>
            </>
          )}
        </Toolbar>
        <FlechasTira tira={ref} antes={antes} queda={queda} fondo="bg-bg-subtle" />
      </div>
    </div>
  );
}

function BotonHerramienta({
  activo,
  titulo,
  icono: Dibujo,
  onClick,
  deshabilitado,
  motivo,
}: {
  activo: boolean;
  titulo: string;
  icono: Icono;
  onClick: () => void;
  deshabilitado?: boolean;
  motivo?: string;
}) {
  return (
    <button
      type="button"
      title={deshabilitado ? motivo : titulo}
      aria-label={titulo}
      aria-pressed={activo}
      disabled={deshabilitado}
      onClick={onClick}
      class={`sytue-focus-ring rounded-control flex h-8 w-8 shrink-0 items-center justify-center transition ${
        // `bg-selected`, no `bg-accent`: en tema claro accent y accent-text son el
        // MISMO gris 700, y la herramienta activa salía como un cuadrado negro sin icono.
        activo ? 'bg-selected text-text' : 'text-text hover:bg-bg-subtle'
      } disabled:cursor-not-allowed disabled:opacity-40`}
    >
      {typeof Dibujo === 'string' ? <Icon name={Dibujo} size={16} /> : <Dibujo />}
    </button>
  );
}

export function BotonSimple({
  titulo,
  onClick,
  activo,
  icono,
  deshabilitado,
  motivo,
}: {
  titulo: string;
  /** Por qué no se puede. */
  motivo?: string | undefined;
  onClick: () => void;
  activo?: boolean;
  icono: IconName;
  deshabilitado?: boolean;
}) {
  return (
    <button
      type="button"
      title={motivo ?? titulo}
      aria-label={titulo}
      // `aria-pressed` solo donde el botón ES un interruptor (ajustar al ancho,
      // dos páginas). En «página anterior» no lo es, y anunciarlo como «no
      // pulsado» confunde a quien usa un lector de pantalla.
      {...(activo === undefined ? {} : { 'aria-pressed': activo })}
      disabled={deshabilitado || motivo !== undefined}
      onClick={onClick}
      class={`sytue-focus-ring rounded-control flex h-7 w-7 shrink-0 items-center justify-center disabled:cursor-not-allowed disabled:opacity-40 ${
        activo ? 'bg-selected text-text' : 'text-text hover:bg-bg-subtle'
      }`}
    >
      <Icon name={icono} size={15} />
    </button>
  );
}

// shrink-0 + nowrap: dentro de una barra que se desliza, un rótulo que encoge se
// parte en dos líneas en vez de dejarse arrastrar.
const CLASE_BOTON_TEXTO =
  'text-text hover:bg-bg-subtle sytue-focus-ring rounded-control shrink-0 px-2 py-1.5 text-xs font-medium whitespace-nowrap disabled:cursor-not-allowed disabled:opacity-40';

export function BotonTexto({
  onClick,
  activo,
  disabled,
  motivo,
  children,
}: {
  onClick: () => void;
  activo?: boolean;
  disabled?: boolean;
  /** Por qué está apagado, cuando es el documento quien lo prohíbe. */
  motivo?: string | undefined;
  children: preact.ComponentChildren;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      disabled={disabled}
      title={motivo}
      {...(activo === undefined ? {} : { 'aria-pressed': activo })}
      class={cx(CLASE_BOTON_TEXTO, activo && 'bg-selected')}
    >
      {children}
    </button>
  );
}

/** En qué página se está, por su nombre si lo tiene, y a cuál se quiere ir. */
function CajaDePagina({
  t,
  pagina,
  total,
  onIrAEscrita,
}: {
  t: DocsT;
  pagina: number;
  total: number;
  onIrAEscrita: (escrito: string) => void;
}) {
  const rotulos = useContext(RotulosContext);
  const suya = rotulos?.[pagina - 1]?.trim() || String(pagina);
  return (
    <label class="text-text-muted flex items-center gap-1 text-xs">
      <input
        {...(rotulos ? { type: 'text' } : { type: 'number', min: 1, max: total })}
        value={suya}
        onChange={(e) => {
          const escrito = e.currentTarget.value;
          // Si no se va a ninguna parte no se vuelve a pintar, y se quedaría lo escrito.
          e.currentTarget.value = suya;
          onIrAEscrita(escrito);
        }}
        class={cx(
          'border-border bg-surface text-text sytue-focus-ring rounded-md border px-1.5 py-1 text-center text-xs tabular-nums',
          rotulos ? 'w-20' : 'w-14',
        )}
        aria-label={t('pdf.page.current')}
      />
      <span class="tabular-nums">{rotulos ? `(${pagina} / ${total})` : `/ ${total}`}</span>
    </label>
  );
}
