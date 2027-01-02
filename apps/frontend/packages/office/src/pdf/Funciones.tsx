/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Buscar una función por su nombre y usarla, sin saber en qué pestaña está: CertiPDF pone en
 * la paleta de la suite (⌘K, Alt+Q) lo de la cinta y lo que hay dentro de los diálogos y de
 * los paneles. Fyne: `funciones.go`.
 */
import { useLayoutEffect, useMemo } from 'preact/hooks';
import { useUltimo, type IconName } from '@sytue/ui';
import { useCapaDePaleta, type ComandoDeApp } from '@sytue/shell';
import type { DocsKey, DocsT } from '../i18n';
import { puedeAnotar, puedeCopiar, puedeImprimir } from './api';
import { GRUPOS_VISOR, type AccionVisor } from './atajos';
import {
  EN_PESTANA,
  HERRAMIENTAS,
  MAS_MEDIDAS,
  MEDIR,
  PESTANAS,
  type Herramienta,
  type Pestana,
  type PropsDeCinta,
} from './Barra';
import { DIVISION, girarLaVista, PAPEL, UNIDAD } from './CintaDeVista';
import { MARCAS } from './marcasDeRellenar';
import type { Dialogo, PanelActivo } from './Paneles';
import { UNIDADES } from './reglas';
import { DIVISIONES } from './ventanas';
import { MODOS_DE_LECTURA, type DialogoDeVista, type VistaPdf } from './vista';
import { PASO_DE_ZOOM, zoomDe } from './visor';

type Abierto = Exclude<Dialogo, null>;

/** Lo que tiene nombre dentro de un diálogo o de un panel y no en la cinta. */
export const APARTADOS: readonly {
  dialogo?: Abierto;
  deVista?: DialogoDeVista;
  panel?: PanelActivo;
  claves: readonly DocsKey[];
}[] = [
  {
    dialogo: 'organizar',
    claves: [
      'pdf.op.extraer',
      'pdf.op.borrar',
      'pdf.op.rotar',
      'pdf.op.invertir',
      'pdf.op.combinar',
      'pdf.op.insertar',
      'pdf.op.reemplazar',
    ],
  },
  {
    deVista: 'dividir',
    claves: ['pdf.split.every', 'pdf.split.size', 'pdf.split.blank', 'pdf.split.ranges'],
  },
  {
    deVista: 'recomponer',
    claves: [
      'pdf.recompose.interleave',
      'pdf.recompose.split',
      'pdf.recompose.grid',
      'pdf.recompose.sheets',
      'pdf.recompose.booklet',
      'pdf.recompose.poster',
    ],
  },
  {
    dialogo: 'capas',
    claves: [
      'pdf.op.background',
      'pdf.op.number',
      'pdf.op.bates',
      'pdf.op.header',
      'pdf.op.footer',
    ],
  },
  {
    dialogo: 'herramientas',
    claves: [
      'pdf.tools.compress',
      'pdf.tools.crop',
      'pdf.tools.gray',
      'pdf.tools.scans',
      'pdf.tools.size',
      'pdf.tools.ocr',
      'pdf.tools.archive',
      'pdf.links.fromText',
    ],
  },
  {
    dialogo: 'proteger',
    claves: [
      'pdf.dialog.proteger.clean',
      'pdf.meta.editTitle',
      'pdf.space.fonts',
      'pdf.initial.title',
    ],
  },
  {
    panel: 'indice',
    claves: ['pdf.outline.fromTitles', 'pdf.outline.page', 'pdf.dest.title', 'pdf.article.title'],
  },
  { panel: 'adjuntos', claves: ['pdf.attachments.add'] },
  {
    panel: 'comentarios',
    claves: ['pdf.comments.import', 'pdf.comments.export', 'pdf.comments.flatten'],
  },
  {
    panel: 'campos',
    claves: [
      'pdf.fields.export',
      'pdf.fields.import',
      'pdf.fields.flatten',
      'pdf.fields.reset',
      'pdf.data.gather',
      'pdf.data.fill',
    ],
  },
  { panel: 'firmas', claves: ['pdf.ltv.title'] },
  {
    panel: 'buscar',
    claves: ['pdf.replace.title', 'pdf.markSearch.title', 'pdf.redactSearch.title'],
  },
];

/** Lo que solo hace el servicio: con el PDF en la bóveda no está. */
const DEL_SERVICIO: readonly DocsKey[] = ['pdf.tools.ocr'];

/** Las pestañas que el panel tiene siempre, con el nombre que llevan allí. */
export const PANELES: readonly (readonly [PanelActivo, DocsKey])[] = [
  ['miniaturas', 'pdf.panel.pages'],
  ['indice', 'pdf.panel.outline'],
  ['adjuntos', 'pdf.panel.attachments'],
  ['comentarios', 'pdf.panel.comments'],
  ['campos', 'pdf.panel.fields'],
  ['firmas', 'pdf.panel.signatures'],
  ['editar', 'pdf.panel.edit'],
  ['accesibilidad', 'accessibility.title'],
  ['buscar', 'pdf.panel.search'],
  ['asistente', 'pdf.ai.tab'],
];

const DE_VISTA: Partial<Record<DialogoDeVista, DocsKey>> = {
  dividir: 'pdf.menu.split',
  recomponer: 'pdf.menu.recompose',
};

/** Las teclas de lo que las tiene, por el nombre con que están en la hoja de «?». */
const teclasDe = (clave: DocsKey, t: DocsT): string | undefined =>
  GRUPOS_VISOR.flatMap((g) => g.atajos)
    .find((a) => a.descripcion === clave)
    ?.teclas(t)
    .join(' ');

export interface LoQueManda {
  cinta: PropsDeCinta;
  vista: VistaPdf;
  /** Un panel, o un sitio suyo por su nombre. */
  onPanel: (p: PanelActivo, apartado?: DocsKey) => void;
  onImprenta: () => void;
  onAcciones: () => void;
  onAccion: (a: AccionVisor) => void;
  onAviso: (texto: string) => void;
}

interface Extra {
  icono?: IconName | undefined;
  /** El nombre, si no es el de la clave. */
  rotulo?: string;
  pista?: string | undefined;
  /** Por qué no se puede aquí: se ofrece igual, y al elegirlo se dice. */
  motivo?: string | undefined;
  /** Ahora no hace nada: no se ofrece. */
  apagada?: boolean;
}

type Poner = (clave: DocsKey, hacer: () => void, extra?: Extra) => void;

/** Lo mismo que pulsar «Descargar»: con algo escrito, antes se guarda. */
function descargar(cinta: () => PropsDeCinta): void {
  const bajar = () => {
    const { urlDescarga, nombreDescarga } = cinta();
    const a = document.createElement('a');
    a.href = urlDescarga;
    a.download = nombreDescarga ?? '';
    document.body.append(a);
    a.click();
    a.remove();
  };
  const { onDescargar } = cinta();
  if (!onDescargar) return bajar();
  void onDescargar().then((ok) => ok && setTimeout(bajar));
}

export function funcionesDePdf(actual: () => LoQueManda, t: DocsT): ComandoDeApp[] {
  const m = actual();
  const { cinta: c, vista } = m;
  const salida: ComandoDeApp[] = [];
  const poner =
    (grupo: string): Poner =>
    (clave, hacer, extra = {}) => {
      const { icono, motivo, rotulo = t(clave), apagada } = extra;
      if (apagada && !motivo) return;
      const pista = motivo ?? extra.pista ?? teclasDe(clave, t);
      salida.push({
        id: `pdf:${grupo}:${rotulo}`,
        rotulo,
        grupo,
        ...(icono ? { icono } : {}),
        ...(pista ? { pista } : {}),
        // La paleta es una capa, y con una capa delante lo de la vista no se mueve.
        ejecutar: () => void setTimeout(motivo ? () => m.onAviso(motivo) : hacer),
      });
    };
  const enCinta = (p: Pestana) => poner(t(PESTANAS.find((x) => x.id === p)!.clave));

  const sin = c.noDisponible;
  const anotable = puedeAnotar(c.permisos) ? undefined : t('pdf.blocked.annotate');
  const copiable = puedeCopiar(c.permisos) ? undefined : t('pdf.blocked.copy');
  const imprimible = sin?.imprimir
    ? sin.motivo
    : puedeImprimir(c.permisos)
      ? undefined
      : t('pdf.blocked.print');
  const apagada = c.trabajando;

  const herramientas = (p: Pestana, ids: readonly Herramienta[]) => {
    for (const { id, clave, icono } of HERRAMIENTAS)
      if (ids.includes(id))
        enCinta(p)(clave, () => c.onHerramienta(id), {
          icono: typeof icono === 'string' ? icono : undefined,
          motivo: sin?.herramientas.includes(id)
            ? sin.motivo
            : id === 'mano'
              ? undefined
              : anotable,
        });
  };
  const deDialogo = (d: Abierto): Extra => ({
    apagada,
    motivo: sin?.dialogos.includes(d) ? sin.motivo : undefined,
  });
  const dialogo = (p: Pestana, clave: DocsKey, d: Abierto) =>
    enCinta(p)(clave, () => c.onDialogo(d), deDialogo(d));

  herramientas('inicio', EN_PESTANA.inicio);
  herramientas('anotar', [...EN_PESTANA.anotar, ...MEDIR, ...MAS_MEDIDAS]);
  const anotar = enCinta('anotar');
  if (c.onCalibrar) {
    anotar('pdf.measure.calibrate', () => c.onCalibrar?.(), { apagada, motivo: anotable });
  }
  if (c.onGuardarEscala) {
    anotar('pdf.measure.saveToPage', () => c.onGuardarEscala?.(), { apagada, motivo: anotable });
  }
  if (c.onAlcanceEscala && c.total > 1) {
    anotar('pdf.measure.perPage', () => c.onAlcanceEscala?.('pagina'));
    anotar('pdf.measure.allPages', () => c.onAlcanceEscala?.('todas'));
  }
  herramientas('formulario', [...EN_PESTANA.formulario, ...MARCAS]);

  herramientas('organizar', EN_PESTANA.organizar);
  dialogo('organizar', 'pdf.menu.organize', 'organizar');
  const organizar = enCinta('organizar');
  const deVista = (clave: DocsKey, d: DialogoDeVista, extra: Extra = { apagada }) =>
    organizar(clave, () => vista.setDialogo(d), extra);
  deVista('pdf.menu.pages', 'paginas');
  deVista('pdf.menu.split', 'dividir');
  deVista('pdf.menu.recompose', 'recomponer');
  deVista('pdf.menu.labels', 'rotulos');
  deVista('pdf.trans.title', 'transiciones');
  deVista('pdf.menu.actions', 'acciones');
  dialogo('organizar', 'pdf.menu.portfolio', 'cartera');
  dialogo('organizar', 'pdf.menu.tools', 'herramientas');
  dialogo('organizar', 'pdf.menu.stamp', 'capas');
  dialogo('organizar', 'pdf.menu.compare', 'comparar');
  dialogo('organizar', 'pdf.menu.versions', 'versiones');
  organizar('pdf.menu.download', () => descargar(() => actual().cinta), { icono: 'download' });
  organizar('pdf.export.menu', () => c.onExportar(), { apagada, motivo: copiable });
  organizar('pdf.tools.images', () => c.onExportar(true), { apagada, motivo: copiable });
  organizar('pdf.text.download', c.onDescargarTexto);
  organizar('pdf.comments.summary', c.onResumenComentarios);
  organizar('pdf.menu.print', c.onImprimir, { apagada, motivo: imprimible });
  deVista('pdf.comments.report', 'resumen');
  deVista('wordcount.title', 'recuento', {});
  deVista('pdf.print.some', 'imprimir', { apagada, motivo: imprimible });
  deVista('pdf.menu.images', 'imagenes', { motivo: copiable });
  deVista('pdf.many.title', 'buscarEnVarios', {});

  dialogo('firmar', 'pdf.menu.sign', 'firmar');
  dialogo('firmar', 'pdf.menu.requestSignature', 'pedirFirma');
  dialogo('firmar', 'pdf.menu.protect', 'proteger');
  herramientas('firmar', EN_PESTANA.firmar);

  deVer(enCinta('ver'), m, t);

  const panel = poner(t('pdf.panel.title'));
  for (const [id, clave] of PANELES) panel(clave, () => m.onPanel(id));
  panel('pdf.press', m.onImprenta, { apagada });
  panel('pdf.actions.doc.title', m.onAcciones, { apagada });

  for (const a of APARTADOS)
    for (const clave of a.claves) {
      if (sin && DEL_SERVICIO.includes(clave)) continue;
      if (a.dialogo) {
        const d = a.dialogo;
        poner(t(d === 'firmar' ? 'pdf.menu.sign' : `pdf.dialog.${d}.title`))(
          clave,
          () => c.onDialogo(d, clave),
          deDialogo(d),
        );
      } else if (a.deVista) {
        const d = a.deVista;
        poner(t(DE_VISTA[d]!))(
          clave,
          () => {
            vista.setDialogo(d);
            vista.setApartado(clave);
          },
          { apagada },
        );
      } else {
        const p = a.panel!;
        poner(t(PANELES.find(([id]) => id === p)![1]))(clave, () => m.onPanel(p, clave));
      }
    }

  const accion = poner(t('pdf.shortcuts.group.actions'));
  accion('pdf.shortcuts.goTo', () => m.onAccion('irA'));
  accion('pdf.shortcuts.save', () => m.onAccion('guardar'));
  accion('pdf.shortcuts.undo', () => m.onAccion('deshacer'));
  accion('pdf.shortcuts.title', () => m.onAccion('ayuda'));
  return salida;
}

function deVer(ver: Poner, { cinta: c, vista }: LoQueManda, t: DocsT): void {
  const enColumna = { apagada: vista.columna };
  ver('pdf.page.prev', () => c.onIrA(c.pagina - 1), { apagada: c.pagina <= 1 });
  ver('pdf.page.next', () => c.onIrA(c.pagina + 1), { apagada: c.pagina >= c.total });
  ver('pdf.page.back', () => vista.hacer('atras'), { apagada: vista.rastro.atras.length === 0 });
  ver('pdf.page.forward', () => vista.hacer('adelante'), {
    apagada: vista.rastro.adelante.length === 0,
  });
  ver('pdf.zoom.out', () => c.onZoom(-PASO_DE_ZOOM));
  ver('pdf.zoom.in', () => c.onZoom(PASO_DE_ZOOM));
  ver('pdf.zoom.width', () => c.onAjuste('ancho'), enColumna);
  ver('pdf.zoom.page', () => c.onAjuste('pagina'), enColumna);
  ver('pdf.zoom.visible', () => c.onAjuste('contenido'), enColumna);
  ver('pdf.initial.actual', () => c.onPonerZoom(zoomDe(100)), enColumna);
  ver('pdf.zoom.marquee', () => c.onHerramienta('ampliar'), {
    ...enColumna,
    icono: 'ampliarRecuadro',
  });
  ver('pdf.loupe', () => vista.setLupa(!vista.lupa), enColumna);
  ver('pdf.view.twoUp', () => c.onDosPaginas(!c.dosPaginas), enColumna);
  ver(c.leyendo ? 'pdf.speak.stop' : 'pdf.speak.start', c.onLeer, {
    apagada: c.noDisponible?.leer === true,
  });
  ver('pdf.view.reflow', () => vista.hacer('columna'));
  ver('pdf.view.rotate', () => girarLaVista(vista, c), enColumna);
  ver('pdf.autoscroll', () => vista.setBajada(vista.bajada === null ? 1 : null));
  ver('pdf.view.read', () => vista.hacer('soloLaHoja'));
  ver('slides.present', () => vista.setPresentando(true));
  ver(
    vista.sinComentarios ? 'comments.show' : 'comments.hide',
    () => vista.hacer('comentarios'),
    enColumna,
  );
  for (const modo of MODOS_DE_LECTURA)
    ver(PAPEL[modo], () => vista.ponerModo(modo), { pista: t('pdf.view.paper') });
  for (const d of DIVISIONES)
    ver(DIVISION[d], () => vista.ventanas.dividir(d), { pista: t('pdf.view.split') });
  ver('pdf.text.copyPage', c.onCopiarPagina);
  ver('view.ruler', () => vista.ponerReglas({ reglas: !vista.reglas.reglas }), enColumna);
  ver(
    'sheet.gridlines',
    () => vista.ponerReglas({ cuadricula: !vista.reglas.cuadricula }),
    enColumna,
  );
  ver('pdf.view.boxes', () => vista.ponerReglas({ cajas: !vista.reglas.cajas }), {
    ...enColumna,
    motivo: c.conCajas ? undefined : t('pdf.view.boxes.none'),
  });
  ver('pdf.view.thinLines', () => vista.ponerReglas({ finas: !vista.reglas.finas }), enColumna);
  ver('pdf.snap', () => vista.ponerReglas({ ajustar: !vista.reglas.ajustar }));
  for (const unidad of UNIDADES)
    ver(UNIDAD[unidad], () => vista.ponerReglas({ unidad }), { pista: t('pdf.rulers.unit') });
  ver('pdf.guides.clear', vista.quitarGuias, { apagada: vista.guias.length === 0 });
}

/** Pone las funciones de CertiPDF en la paleta mientras haya un documento abierto. */
export function Funciones({ t, ...m }: LoQueManda & { t: DocsT }): null {
  const actual = useUltimo(m);
  const capa = useMemo(
    () => ({ comandos: () => funcionesDePdf(() => actual.current, t), limite: 12 }),
    [actual, t],
  );
  useCapaDePaleta('certipdf', capa);
  return null;
}

/** El nombre de un sitio, sin la cuenta que algunos llevan detrás («Fuentes 12»). */
const nombreDe = (e: Element): string => (e.firstChild?.textContent ?? '').trim();

/**
 * Deja delante el sitio que se llama así: elige la opción o la pestaña, abre lo plegado y lleva
 * allí el foco. Un botón se enfoca y no se pulsa: buscar una función no es mandar hacerla.
 */
export function llevarA(donde: ParentNode, nombre: string): boolean {
  const sitios = donde.querySelectorAll<HTMLElement>(
    'summary, [role="tab"], label, h2, h3, option, button',
  );
  const sitio = [...sitios].find((e) => nombreDe(e) === nombre || e.textContent?.trim() === nombre);
  if (!sitio) return false;
  let foco: HTMLElement = sitio;
  const es = (que: string): boolean => sitio.matches(que);
  if (es('option')) {
    const lista = sitio.closest('select')!;
    lista.value = (sitio as HTMLOptionElement).value;
    lista.dispatchEvent(new Event('change', { bubbles: true }));
    foco = lista;
  } else if (es('summary')) sitio.closest('details')!.open = true;
  else if (es('[role="tab"]')) sitio.click();
  else if (es('h2, h3')) sitio.tabIndex = -1;
  else if (es('label')) {
    const mando = (sitio as HTMLLabelElement).control ?? sitio.querySelector('input');
    if (mando?.matches('[type="radio"]')) mando.click();
    foco = mando ?? sitio;
  }
  foco.focus();
  // Un título o lo desplegado, arriba: lo suyo viene detrás.
  sitio.scrollIntoView({ block: es('summary, h2, h3') ? 'start' : 'nearest' });
  return true;
}

/** Cuánto se espera a que esté lo que se pide: el panel lee antes el documento. */
const ESPERA_MS = 5000;

/**
 * Lleva a lo que se ha pedido por su nombre en cuanto está en el diálogo o en el panel. Si no
 * llega a estar (un índice sin destinos no los lista), quedan abiertos por donde siempre.
 */
export function useLlevarAlApartado(vista: VistaPdf, t: DocsT): void {
  const { apartado, setApartado } = vista;
  // Síncrono al commit (igual que `Modal` y `Buscar`): si se difiere a `useEffect`, quien
  // teclea en cuanto el panel toma foco puede pulsar antes de que esté puesto `basta`.
  useLayoutEffect(() => {
    if (!apartado) return;
    const probar = (): boolean => {
      const dialogos = document.querySelectorAll('[role="dialog"]');
      const donde = dialogos[dialogos.length - 1] ?? document.getElementById('pdf-panel');
      return donde !== null && llevarA(donde, t(apartado));
    };
    if (probar()) return setApartado(null);
    const mira = new MutationObserver(() => {
      if (probar()) setApartado(null);
    });
    mira.observe(document.body, { childList: true, subtree: true });
    // Quien ya se ha puesto a otra cosa no quiere que se le vaya el foco.
    const basta = () => {
      mira.disconnect();
      setApartado(null);
    };
    const plazo = setTimeout(basta, ESPERA_MS);
    const gestos = ['keydown', 'pointerdown'] as const;
    for (const g of gestos) document.addEventListener(g, basta, true);
    return () => {
      mira.disconnect();
      clearTimeout(plazo);
      for (const g of gestos) document.removeEventListener(g, basta, true);
    };
  }, [apartado, setApartado, t]);
}
