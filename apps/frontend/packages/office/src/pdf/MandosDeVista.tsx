/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que está en marcha sobre el documento —leer, bajar solo, dibujar el recorte, saltar de
 * un hallazgo a otro— y los diálogos de la vista. Vive aparte para que `PdfApp` solo tenga
 * que montarlo. Fyne: `vista.go`.
 */
import type { RefObject } from 'preact';
import { useEffect, useRef } from 'preact/hooks';
import { confirmarEnEditor, haySuperposicionAbierta } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import type { DocsT } from '../i18n';
import { guardar, leer } from '../editor/recuerdos';
import { Acciones } from './Acciones';
import { ErrorPDF, type Contenido } from './api';
import type { Herramienta } from './Barra';
import { BuscarEnVarios } from './BuscarEnVarios';
import { atenderBusquedas } from './busqueda';
import { DialogoDeSello } from './DialogoDeSello';
import { Dividir, Recomponer } from './DialogosDePaginas';
import { sitioDeLaDireccion } from './destinos';
import { mensajeDeError } from './errores';
import { ExportarA } from './ExportarA';
import { Franja } from './Franja';
import { useFuentePdf } from './fuente';
import { ImagenesDelDocumento } from './ImagenesDelDocumento';
import { ImprimirPaginas, type OpcionesDeImprimir } from './ImprimirPaginas';
import { FranjaDeLectura, type Lectura } from '../voz/lectura';
import { OrganizadorDePaginas } from './OrganizadorDePaginas';
import type { Aplicar } from './Paneles';
import { Presentacion } from './Presentacion';
import { RecuentoDePalabras } from './RecuentoDePalabras';
import { ResumenDeComentarios } from './ResumenDeComentarios';
import type { Columna } from './Refluido';
import { RotulosDePagina } from './RotulosDePagina';
import { Transiciones } from './Transiciones';
import { paginaAlAbrir, type VistaPdf } from './vista';
import {
  acotarZoom,
  leerSitios,
  recordarSitio,
  seguirRastro,
  VELOCIDADES_DE_BAJADA,
  type Ajuste,
  type QueSeImprime,
} from './visor';

/** Lo que se espera sin moverse para dar por bueno el sitio. */
const ESPERA_DEL_SITIO = 600;

export interface MandosDeVistaProps {
  t: DocsT;
  locale: Locale;
  vista: VistaPdf;
  path: string;
  /** El del documento, sin «.pdf». */
  nombre: string;
  clave: string;
  contenido: Contenido;
  svgs: Record<number, string>;
  paginaActual: number;
  zoom: number;
  ajuste: Ajuste;
  /** `callado`: sin apuntarlo como un salto ni animarlo. */
  onIrA: (n: number, callado?: boolean, altura?: number) => void;
  columna: Columna;
  scrollRef: RefObject<HTMLDivElement | null>;
  herramienta: Herramienta;
  onHerramienta: (h: Herramienta) => void;
  lectura: Lectura;
  autor: string;
  onPedir: (n: number) => void;
  onAplicar: Aplicar;
  trabajando: boolean;
  onAviso: (mensaje: string) => void;
  onError: (mensaje: string) => void;
  /** Volver a leer el documento, que ya es la versión `version`. */
  onRestaurada: (version: number) => Promise<void>;
  /** Hay respuestas escritas en el formulario y sin guardar. */
  sinGuardar: boolean;
  onImprimir: (
    paginas: number[] | undefined,
    ver: QueSeImprime,
    comoImagen: boolean,
    opciones?: OpcionesDeImprimir,
  ) => void;
  /** Abrir el buscador, con lo que haya en `vista.busqueda`. */
  onBuscador: () => void;
}

export function MandosDeVista(p: MandosDeVistaProps) {
  const { t, vista, contenido, scrollRef, herramienta, onHerramienta, onAviso } = p;
  const fuente = useFuentePdf(p.path);
  const { bajada, setBajada, cortando, setCortando, giro, girar, hallazgos } = vista;

  /* --- Seguir donde se dejó ------------------------------------------------ */

  const { documento, sitio } = vista;
  const { onIrA } = p;
  const irA = useRef(onIrA);
  irA.current = onIrA;
  useEffect(() => {
    /** Adonde lleve la dirección, que es como enlazan a un PDF los de fuera. */
    const aLaDireccion = async (pide: NonNullable<ReturnType<typeof sitioDeLaDireccion>>) => {
      if ('pagina' in pide) return irA.current(pide.pagina, true);
      try {
        const { destinos } = await fuente.destinos(p.clave || undefined);
        const d = destinos.find((x) => x.nombre === pide.nombre && x.pagina >= 0);
        if (d) irA.current(d.pagina + 1, true, d.altura);
        else onAviso(t('pdf.error.destMissing'));
      } catch (e) {
        p.onError(mensajeDeError(e, t, 'pdf.error.open'));
      }
    };
    const alCambiar = () => {
      const pide = sitioDeLaDireccion(window.location.hash);
      if (pide) void aLaDireccion(pide);
      return pide;
    };
    // Con las hojas ya medidas: antes, la suya estaría en otro sitio.
    const reloj = setTimeout(() => {
      const pagina = paginaAlAbrir(sitio, contenido);
      if (!alCambiar() && pagina !== 1) irA.current(pagina, true);
    }, 60);
    window.addEventListener('hashchange', alCambiar);
    return () => {
      clearTimeout(reloj);
      window.removeEventListener('hashchange', alCambiar);
    };
    // Una vez, al abrir.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);
  useEffect(() => {
    if (documento === '') return;
    const reloj = setTimeout(
      () =>
        guardar(
          'pdfSitios',
          recordarSitio(leerSitios(leer('pdfSitios')), {
            documento,
            pagina: p.paginaActual,
            ajuste: p.ajuste,
            zoom: acotarZoom(p.zoom),
            ...(vista.columna ? { columna: true, letra: vista.letra } : {}),
          }),
        ),
      ESPERA_DEL_SITIO,
    );
    return () => clearTimeout(reloj);
  }, [documento, p.paginaActual, p.ajuste, p.zoom, vista.columna, vista.letra]);

  // El título en la pestaña, si el documento lo pide. De uno de la bóveda no: se queda en el
  // historial del navegador.
  const titulo = !fuente.local && contenido.apertura?.titulo ? contenido.huella.Titulo : '';
  useEffect(() => {
    if (!titulo) return;
    const antes = document.title;
    document.title = `${titulo} — ${t('pdf.title')}`;
    return () => {
      document.title = antes;
    };
  }, [titulo, t]);

  // Abierto desde la lista de varios documentos: su búsqueda, por el hallazgo que se pulsó.
  const { setBusqueda } = vista;
  const { onBuscador } = p;
  useEffect(
    () =>
      atenderBusquedas((b) => {
        setBusqueda(b);
        onBuscador();
        if (b.pagina !== undefined && b.pagina >= 0) irA.current(b.pagina + 1, true);
      }),
    // Una vez, al abrir.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [],
  );

  /* --- Bajar solo ---------------------------------------------------------- */

  useEffect(() => {
    const cont = scrollRef.current;
    if (bajada === null || !cont) return;
    let y = cont.scrollTop;
    let antes = performance.now();
    let id = 0;
    const parar = () => setBajada(null);
    const paso = (ahora: number) => {
      if (haySuperposicionAbierta()) return parar();
      // Si algo más movió la hoja (las flechas), se sigue desde ahí.
      if (Math.abs(cont.scrollTop - y) > 2) y = cont.scrollTop;
      y += (VELOCIDADES_DE_BAJADA[bajada]! * Math.min(Math.max(ahora - antes, 0), 100)) / 1000;
      antes = ahora;
      cont.scrollTop = y;
      if (cont.scrollTop + cont.clientHeight >= cont.scrollHeight - 1) return parar();
      id = requestAnimationFrame(paso);
    };
    id = requestAnimationFrame(paso);
    // Quien toca la hoja toma el mando.
    cont.addEventListener('wheel', parar, { passive: true });
    cont.addEventListener('pointerdown', parar, true);
    return () => {
      cancelAnimationFrame(id);
      cont.removeEventListener('wheel', parar);
      cont.removeEventListener('pointerdown', parar, true);
    };
  }, [bajada, scrollRef, setBajada]);

  /* --- La vista y la herramienta --------------------------------------------- */

  // Anotar, seleccionar y censurar miden sobre la hoja derecha.
  useEffect(() => {
    if (herramienta === 'mano' || herramienta === 'ampliar') return;
    p.columna.aLaPagina();
    if (giro === 0) return;
    girar(0);
    onAviso(t('pdf.view.straight'));
    // Solo al coger una herramienta: girar la vista ya suelta la que hubiera.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [herramienta]);
  useEffect(() => {
    if (cortando) onHerramienta('recorte');
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [cortando]);
  useEffect(() => {
    if (herramienta !== 'recorte') setCortando(false);
  }, [herramienta, setCortando]);

  // El hallazgo que se mira, a la vista: ir a su página no basta si está al pie. En la columna
  // se encarga ella, que igual aún no lo ha leído.
  useEffect(() => {
    if (vista.columna || hallazgos.quieto) return;
    const cont = scrollRef.current;
    const marca = cont?.querySelector('[data-hallazgo="actual"]');
    if (!cont || !marca) return;
    const caja = marca.getBoundingClientRect();
    const marco = cont.getBoundingClientRect();
    const sobra = 24;
    const aLaVista =
      caja.top >= marco.top + sobra &&
      caja.bottom <= marco.bottom - sobra &&
      caja.left >= marco.left &&
      caja.right <= marco.right;
    // También si ya se ve: detiene el viaje al principio de su página, que lo escondería.
    cont.scrollTo(
      aLaVista
        ? { top: cont.scrollTop, left: cont.scrollLeft }
        : {
            top: cont.scrollTop + caja.top - marco.top - cont.clientHeight / 3,
            left: cont.scrollLeft + caja.left - marco.left - cont.clientWidth / 3,
          },
    );
    // eslint-disable-next-line react-hooks/exhaustive-deps -- al salir de la columna no se mueve
  }, [hallazgos, scrollRef]);

  /* --- Lo que hacen las teclas y la cinta -------------------------------------- */

  const seguir = (haciaAtras: boolean) => {
    const paso = seguirRastro(vista.rastro, p.paginaActual, haciaAtras);
    if (!paso) return;
    vista.setRastro(paso.rastro);
    onIrA(paso.pagina, true);
  };
  const deshacer = async () => {
    const { cambio } = vista;
    if (!cambio || p.trabajando) return;
    // Volver a leer el documento se las llevaría, y guardarlas ya es otro cambio.
    if (p.sinGuardar) return onAviso(t('pdf.fill.pending'));
    if (
      (contenido.firmas?.length ?? 0) > 0 &&
      !(await confirmarEnEditor({
        mensaje: t('pdf.versions.confirm.signed'),
        confirmLabel: t('action.undo'),
      }))
    )
      return;
    try {
      const { versions } = await fuente.versiones.listar();
      const vigente = versions.find((v) => v.isCurrent) ?? versions[0];
      vista.setCambio(null);
      // Otra persona, u otra pestaña, guardó después: deshacer se llevaría lo suyo.
      if (vigente?.version !== cambio.dejada) return onAviso(t('pdf.undo.changed'));
      await fuente.versiones.restaurar(cambio.previa);
      await p.onRestaurada(cambio.previa);
      onAviso(t('pdf.undo.done'));
    } catch (e) {
      p.onError(
        e instanceof ErrorPDF && e.estado === 403
          ? t('pdf.versions.denied')
          : mensajeDeError(e, t, 'pdf.versions.failed'),
      );
    }
  };
  Object.assign(vista.acciones.current, {
    atras: () => seguir(true),
    adelante: () => seguir(false),
    deshacer: () => void deshacer(),
    comentarios: () => {
      if (herramienta === 'goma') onHerramienta('mano');
      vista.setSinComentarios(!vista.sinComentarios);
    },
    buscarEnVarios: () => vista.setDialogo('buscarEnVarios'),
  });

  const cerrar = () => vista.setDialogo(null);
  const comunes = {
    t,
    contenido,
    onAplicar: p.onAplicar,
    onCerrar: cerrar,
    trabajando: p.trabajando,
  };
  return (
    <>
      {p.lectura.leyendo && <FranjaDeLectura t={t} locale={p.locale} lectura={p.lectura} />}
      {bajada !== null && (
        <Franja
          texto={t('pdf.autoscroll')}
          acciones={[
            {
              rotulo: t('pdf.autoscroll.slower'),
              icono: 'minus',
              onClick: () => setBajada(bajada - 1),
              apagado: bajada === 0,
            },
            {
              rotulo: t('pdf.autoscroll.faster'),
              icono: 'plus',
              onClick: () => setBajada(bajada + 1),
              apagado: bajada === VELOCIDADES_DE_BAJADA.length - 1,
            },
            { rotulo: t('pdf.autoscroll.stop'), icono: 'close', onClick: () => setBajada(null) },
          ]}
        />
      )}
      {cortando && (
        <Franja
          texto={t('pdf.crop.drawing')}
          acciones={[
            { rotulo: t('pdf.cancel'), icono: 'close', onClick: () => onHerramienta('mano') },
          ]}
        />
      )}
      {/* En el teléfono el buscador tapa el documento y se cierra al ir a un hallazgo: sin
          esto habría que volver a abrirlo para pasar al siguiente. */}
      {hallazgos.lista.length > 0 && (
        <Franja
          class="lg:hidden"
          texto={t('find.position', { index: hallazgos.cual + 1, total: hallazgos.lista.length })}
          acciones={[
            {
              rotulo: t('find.previous'),
              icono: 'chevronUp',
              onClick: () => vista.hacer('hallazgoAnterior'),
            },
            {
              rotulo: t('find.next'),
              icono: 'chevronDown',
              onClick: () => vista.hacer('hallazgoSiguiente'),
            },
          ]}
        />
      )}

      {vista.presentando && (
        <Presentacion
          t={t}
          paginas={contenido.paginas}
          svgs={p.svgs}
          inicial={p.paginaActual}
          onPedir={p.onPedir}
          onSalir={(n) => {
            vista.setPresentando(false);
            onIrA(n, true);
          }}
        />
      )}
      {vista.sello && (
        <DialogoDeSello t={t} locale={p.locale} autor={p.autor} onSello={vista.sello.responder} />
      )}
      {vista.dialogo === 'paginas' && (
        <OrganizadorDePaginas {...comunes} svgs={p.svgs} onPedir={p.onPedir} />
      )}
      {vista.dialogo === 'dividir' && (
        <Dividir {...comunes} fuente={fuente} clave={p.clave} onHecho={onAviso} />
      )}
      {vista.dialogo === 'recomponer' && <Recomponer {...comunes} nombre={p.nombre} />}
      {vista.dialogo === 'imprimir' && (
        <ImprimirPaginas
          t={t}
          hojas={contenido.paginas}
          actual={p.paginaActual}
          indice={contenido.indice}
          onImprimir={p.onImprimir}
          onCerrar={cerrar}
        />
      )}
      {vista.dialogo === 'resumen' && (
        <ResumenDeComentarios
          {...comunes}
          nombre={p.nombre}
          locale={p.locale}
          fuente={fuente}
          clave={p.clave}
        />
      )}
      {(vista.dialogo === 'exportar' || vista.dialogo === 'enImagenes') && (
        <ExportarA
          t={t}
          fuente={fuente}
          clave={p.clave}
          nombre={p.nombre}
          hojas={contenido.paginas}
          formato={vista.dialogo === 'enImagenes' ? 'png' : undefined}
          onAviso={onAviso}
          onCerrar={cerrar}
        />
      )}
      {vista.dialogo === 'recuento' && (
        <RecuentoDePalabras
          t={t}
          locale={p.locale}
          fuente={fuente}
          clave={p.clave}
          total={contenido.total}
          onCerrar={cerrar}
        />
      )}
      {vista.dialogo === 'rotulos' && (
        <RotulosDePagina {...comunes} paginaActual={p.paginaActual} />
      )}
      {vista.dialogo === 'acciones' && (
        <Acciones
          t={t}
          locale={p.locale}
          path={p.path}
          clave={p.clave}
          contenido={contenido}
          svgs={p.svgs}
          paginaActual={p.paginaActual}
          sinGuardar={p.sinGuardar}
          onCerrar={cerrar}
        />
      )}
      {vista.dialogo === 'transiciones' && (
        <Transiciones {...comunes} paginaActual={p.paginaActual} />
      )}
      {vista.dialogo === 'buscarEnVarios' && (
        <BuscarEnVarios t={t} path={p.path} clave={p.clave} vista={vista} onCerrar={cerrar} />
      )}
      {vista.dialogo === 'imagenes' && (
        <ImagenesDelDocumento
          t={t}
          fuente={fuente}
          clave={p.clave}
          svgs={p.svgs}
          paginaActual={p.paginaActual}
          total={contenido.total}
          onAviso={onAviso}
          onCerrar={cerrar}
        />
      )}
    </>
  );
}
