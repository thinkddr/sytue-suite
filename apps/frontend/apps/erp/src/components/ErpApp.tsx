/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * SyERP — la interfaz entera.
 *
 * NO HAY UNA PANTALLA POR MÓDULO. Hay una lista y una ficha, y las dos se
 * generan del catálogo que publica el servicio: qué modelos existen, qué campos
 * tienen y cómo se llaman en el idioma de quien mira. Por eso encender
 * Fabricación o Flota no añade ni un fichero aquí, y por eso las veinticuatro
 * áreas se manejan igual — que es la mitad de lo que hace a un ERP aprendible.
 *
 * Las tres decisiones de interfaz, que son deliberadas:
 *
 *  1. La barra lateral enseña SOLO lo que la organización ha encendido. Un ERP
 *     que abre con ochenta entradas es el motivo por el que la gente acaba
 *     pidiendo formación para dar de alta un cliente.
 *  2. Una sola acción principal por pantalla. El resto vive en la ficha, donde
 *     tiene contexto.
 *  3. ⌘K va a cualquier sitio. Sustituye a los menús anidados: no hay que saber
 *     en qué submenú vive «albaranes», basta con escribirlo.
 */
import { useCallback, useContext, useEffect, useId, useMemo, useRef, useState } from 'preact/hooks';
import type { HTMLAttributes, JSX, TargetedSubmitEvent } from 'preact';
import {
  abrirPaleta,
  FranjaPeticion,
  SytueShell,
  useCapaDePaleta,
  usePaletaDeLaSuite,
  type ComandoDeApp,
} from '@sytue/shell';
import { MatrixStorageGate } from '@sytue/shell/vault';
import { getAccessToken } from '@sytue/auth/client';
import {
  Badge,
  BarraMovil,
  Button,
  Card,
  Checkbox,
  cx,
  DURACION_DESHACER,
  EmptyState,
  esAtajoDeApp,
  FILA_UNICA_EN_MOVIL,
  haySuperposicionAbierta,
  Icon,
  IconButton,
  InlineHelp,
  Kbd,
  MASCARA_SCROLL_X,
  Modal,
  ShortcutsModal,
  SinBarraUnica,
  SkeletonRows,
  Spinner,
  ToastProvider,
  useAtajo,
  useConfirm,
  useLongPress,
  useMobileBack,
  useNavDrawer,
  usePrompt,
  useScrollRestante,
  useAvisoAlSalir,
  useToast,
  withBase,
  marcarAppLista,
} from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { formatDate, translate } from '@sytue/i18n';
import type { SytueUser } from '@sytue/auth';
import { useT } from '../i18n/index.js';
import type {
  Actividad,
  Aprobacion,
  Asiento,
  Campo,
  Catalogo,
  EstadisticasModelo,
  MisPermisos,
  Modelo,
  Modulo,
  Obligacion,
  Organizacion,
  Pagina,
  Registro,
  RequisitosFactura,
  RespuestaActivarModulo,
  RespuestaObligaciones,
  ResumenOperativo,
  Tablero,
} from './tipos.js';
import {
  alineadoDerecha,
  enUnaLinea,
  celda,
  deCentimos,
  formatearDinero,
  formatearFecha,
  nombreDe,
  tonoDeEstado,
} from './formato.js';
import { api, baseDeLaApp, consulta, ErrorApi, mensajeDeError, esSinPermiso } from '../lib/api.js';
import { claveDeFicha } from '../lib/ficha';
import { hayCambios, useGuardaDeFicha } from '../lib/cambios.js';
import {
  importarLeidos,
  leerFicheros,
  merecePreguntar,
  ofrecerDeshacer,
  revertirImportaciones,
  SimulacionFallida,
  simularLeidos,
} from '../lib/importacion.js';
import {
  accionesDeLote,
  aplicarLote,
  avisarPapelera,
  marcadasVisibles,
  type AccionDeLote,
} from '../lib/papelera.js';
import {
  claveDeLista,
  invalidarModelo,
  parametrosDeLista,
  type ListaAbierta,
} from '../lib/invalidar.js';
import { conCalendario } from '../lib/calendario.js';
import {
  claveRecuerdo,
  columnasGuardadas,
  columnasVisibles,
  guardarRecuerdo,
  leerRecuerdo,
  SIN_FILTRO,
  vistaAplicable,
  vistasDe,
  type FiltroCampo,
} from '../lib/vistas.js';
import { accionDeTecla, gruposDeAtajos } from '../lib/atajos.js';
import { vacioDeLista } from './vacio.js';
import { AvisoDuplicado } from './AvisoDuplicado.js';
import { aFechaHoraLocal, CampoDeFormulario, valorDeCampo } from './CampoDeFormulario.js';
import { CalendarioRegistros } from './CalendarioRegistros.js';
import { DialogoColumnas, DialogoFiltro, DialogoVistas, FiltroPuesto } from './FiltrosLista.js';
import { reclamables, RecordatoriosLote } from './RecordatoriosLote.js';
import { Relacionados } from './Relacionados.js';
import { Resultados } from './Resultados.js';
import { conTablero, TableroEtapas } from './TableroEtapas.js';
import { AsientoCompacto, Balance, LibroDiario } from './Libro.js';
import { Onboarding } from './Onboarding.js';
import { Obligaciones, diasHasta, faltas, rotuloDePeriodo } from './Obligaciones.js';
import { Banco } from './Banco.js';
import { AltasContext } from './AltasContext.js';
import { PuntoVenta } from './PuntoVenta.js';
import { AsistenteFacturas } from './AsistenteFacturas.js';
import { Tareas } from './Tareas.js';
import { Aprobaciones, puedeResolver } from './Aprobaciones.js';
import {
  DocumentosRegistro,
  HistorialRegistro,
  RequisitosDeFactura,
  TareasRegistro,
  hoyISO,
} from './Seguimiento.js';
import { CifraCargando, EsqueletoFicha, EsqueletoKPIs, EsqueletoLista } from './Esqueletos.js';
import { PanelIA, RellenarIA, VistaTablero } from './SytueIA.js';
import { EstadoVerifactuFactura, TarjetaVerifactu } from './Verifactu.js';
import { AsistenteImportarDesde } from './ImportarDesde.js';
import { EnviarFactura } from './EnviarFactura.js';
import { FacturacionMes } from './FacturacionMes.js';
import { AntiguedadCartera, BajoMinimo, EstadoCuentaContacto, PrevisionCobros } from './Cartera.js';
import { diasVencida } from './vencimiento.js';

export interface ErpAppProps {
  user: SytueUser;
  hubBaseUrl: string;
  locale: Locale;
  modeloInicial?: string | undefined;
  registroInicial?: string | undefined;
}

/**
 * Los últimos modelos abiertos aceleran el regreso a una tarea sin guardar
 * información de negocio ni cruzar sesiones. El valor neutro se pinta primero
 * para que el árbol SSR e hidratado coincidan; se recupera solo tras montar.
 */
const CLAVE_RECIENTES = 'sytue-erp-recent-models';

/**
 * Las columnas de la tabla que se esboza antes de tener el catálogo: aún no se sabe
 * cuántas tiene el modelo, y cuatro es lo que tienen casi todos (ref, nombre, una cifra
 * y el estado).
 */
const COLUMNAS_ESQUELETO_CATALOGO = 4;

/**
 * Envuelve la app en el proveedor de avisos.
 *
 * `useToast()` devuelve un no-op cuando no hay proveedor, así que sin esto los
 * avisos no fallarían: simplemente no saldrían, y nadie se enteraría de que
 * faltan. Va fuera del componente principal para que TODO lo de dentro —incluida
 * la ficha, que es quien más avisa— comparta la misma pila.
 */
export function ErpApp(props: ErpAppProps): JSX.Element {
  return (
    <MatrixStorageGate
      actor={props.user.id}
      tenant={props.user.tenant}
      locale={props.locale}
      product="erp"
    >
      <ErpAppBody {...props} />
    </MatrixStorageGate>
  );
}

/** La app ya dentro de la puerta del almacenamiento cifrado; exportada para los tests. */
export function ErpAppBody(props: ErpAppProps): JSX.Element {
  return (
    <ToastProvider>
      <ErpAppInterna {...props} />
    </ToastProvider>
  );
}

function ErpAppInterna({
  user,
  hubBaseUrl,
  locale,
  modeloInicial,
  registroInicial,
}: ErpAppProps): JSX.Element {
  const t = useT(locale);
  const aviso = useToast();
  const [catalogo, setCatalogo] = useState<Catalogo | null>(null);
  const [altasRapidas, setAltasRapidas] = useState<
    { modelo: Modelo; creado: (r: Registro) => void; semilla?: Registro['data'] }[]
  >([]);
  const [asistenciaFacturas, setAsistenciaFacturas] = useState(false);
  const [importandoDesde, setImportandoDesde] = useState(false);
  const [modelo, setModelo] = useState<Modelo | null>(null);
  const [pagina, setPagina] = useState<Pagina | null>(null);
  const [cargandoLista, setCargandoLista] = useState(false);
  // Lo ya visto, por (modelo, búsqueda). Volver a una lista la pinta AL INSTANTE
  // con lo que había y la refresca por detrás: es la diferencia entre una
  // aplicación que se siente instantánea y una que parpadea en cada clic.
  //
  // En memoria y sin caducidad: vive lo que la pestaña, se invalida en cuanto se
  // escribe algo de ese modelo, y no pretende ser una caché de verdad. Un
  // `Map` basta —son unas pocas listas de cincuenta filas—.
  const cache = useRef(new Map<string, Pagina>());
  const [busqueda, setBusqueda] = useState('');
  // Filtro por estado. Es LA vista que pide cualquiera que use un ERP —«las
  // facturas pendientes», «los pedidos sin entregar»— y el servicio la servía
  // desde el principio sin que la interfaz la ofreciera.
  const [estado, setEstado] = useState('');
  // Orden pedido a mano. Vacío = el de por defecto (fecha de creación), que es el
  // único que va por índice: medido, ordenar por un campo del jsonb cuesta 20 ms
  // frente a 0,6 ms con 20.000 filas. Aceptable al pulsar una cabecera,
  // inaceptable como vista por defecto — por eso arranca vacío.
  const [orden, setOrden] = useState<{ campo: string; asc: boolean } | null>(null);
  const [papelera, setPapelera] = useState(false);
  // Un campo y su valor: «las facturas de Ana», «los productos de este almacén».
  const [filtro, setFiltro] = useState<FiltroCampo>(SIN_FILTRO);
  // Cuenta las escrituras (alta, edición, borrado, importación): la lista
  // vuelve a pedir sus estadísticas cuando cambia, y no en cada búsqueda.
  const [revision, setRevision] = useState(0);
  const [ficha, setFicha] = useState<Registro | 'nueva' | null>(null);
  // Todo lo que saca de la ficha abierta —cerrarla, abrir otra, cambiar de modelo o
  // de vista— pasa por `dejarFicha`: si hay algo escrito sin guardar, pregunta antes.
  const {
    marcar: marcarFicha,
    dejar: dejarFicha,
    dialogo: dialogoDescarte,
    descartes,
  } = useGuardaDeFicha({
    titulo: t('form.discardTitle'),
    mensaje: t('form.discardMessage'),
    descartar: t('form.discard'),
    seguir: t('form.keepEditing'),
  });
  // De dónde copiar al crear. Duplicar un documento es LA acción que ahorra más
  // tiempo en un ERP —la factura de este mes es la del anterior con otra fecha—
  // y hasta ahora había que teclearlo todo otra vez.
  const [semilla, setSemilla] = useState<Registro | null>(null);
  // La hoja de atajos de teclado («?»).
  const [atajos, setAtajos] = useState(false);
  // Sytue AI: el panel, los tableros guardados y el que se está viendo.
  const [panelIA, setPanelIA] = useState(false);
  const [tableros, setTableros] = useState<Tablero[]>([]);
  const [tablero, setTablero] = useState<Tablero | null>(null);
  const [recientes, setRecientes] = useState<string[]>([]);
  const [error, setError] = useState('');
  // La lista del módulo abierto contestó 403 `sin_permiso`: se dice en su sitio, en
  // lugar de la lista, y no con la franja de error encima de «Aquí todavía no hay
  // nada. Crea el primero con Nuevo», que es lo que se veía (y era falso).
  const [sinPermiso, setSinPermiso] = useState(false);
  // Qué ocupa el panel principal. El libro y el balance NO son modelos del
  // catálogo —un asiento no es un registro con campos declarados—, así que no
  // pueden ser «otro modelo abierto» y necesitan su propio estado.
  const [vista, setVista] = useState<Vista>('modelo');
  // El perfil de la organización: `undefined` mientras no se sabe, `null` si
  // aún no se ha hecho el asistente. Distinguirlos evita abrir el asistente a
  // quien ya lo hizo solo porque el servicio tardó en contestar.
  const [organizacion, setOrganizacion] = useState<Organizacion | null | undefined>(undefined);
  // Qué puede hacer esta persona en cada módulo. Nulo mientras no se sabe: se
  // enseña todo y manda el servicio, que es quien responde 403.
  const [permisos, setPermisos] = useState<MisPermisos | null>(null);
  const [requisitos, setRequisitos] = useState<RequisitosFactura | null>(null);
  // Tareas propias que vencen hoy o ya vencieron: el número de la barra lateral.
  const [tareasHoy, setTareasHoy] = useState(0);
  const [masCargando, setMasCargando] = useState(false);
  // EN MÓVIL NO HABÍA NAVEGACIÓN. La barra lateral era `hidden md:block`, así que
  // por debajo de 768 px no había forma de cambiar de módulo: se veía la lista
  // con la que se entró y nada más. La mecánica —trampa de foco, Esc, cierre al
  // pasar a escritorio, devolver el foco al botón— la pone `useNavDrawer` del
  // design system, que ya la comparten AdminShell, AppShell y Rooms.
  const [cajon, setCajon] = useState(false);
  const cajonBoton = useRef('erp-cajon-boton');
  useNavDrawer(cajon, 'erp-cajon', cajonBoton.current, () => setCajon(false), {
    desktopDrawer: true,
  });

  const modelos = useMemo(() => (catalogo?.modulos ?? []).flatMap((m) => m.modelos), [catalogo]);

  const puedeLeer = useCallback(
    (modulo: string) => !permisos || (permisos.modulos[modulo] ?? 'ninguno') !== 'ninguno',
    [permisos],
  );
  const puedeEscribir = useCallback(
    (modulo: string) =>
      !permisos || ['usuario', 'administrador'].includes(permisos.modulos[modulo] ?? 'ninguno'),
    [permisos],
  );

  const puedeAccion = useCallback(
    (modulo: string, verbo: string) =>
      Boolean(permisos && puedeEscribir(modulo) && permisos.verbos?.[modulo]?.includes(verbo)),
    [permisos, puedeEscribir],
  );

  const recargarPermisos = useCallback(() => {
    api<MisPermisos>('mis-permisos')
      .then(setPermisos)
      .catch(() => undefined);
  }, []);

  // El aviso de una petición de edición (`hubnotify.EnlacePeticionesERP`): la
  // administración ve en la franja quién la pide y la concede con un clic.
  const [moduloDelAviso] = useState(() =>
    typeof window === 'undefined'
      ? ''
      : (new URLSearchParams(window.location.search).get('peticion') ?? ''),
  );

  const contarTareas = useCallback(() => {
    api<{ actividades: Actividad[] }>(
      `actividades${consulta({ estado: 'pendiente', mias: '1', hasta: hoyISO() })}`,
    )
      .then((r) => setTareasHoy((r.actividades ?? []).length))
      .catch(() => undefined);
  }, []);
  useEffect(contarTareas, [contarTareas]);

  // Las aprobaciones las resuelve quien tiene `aprobar` en contabilidad (lo que
  // exige la ruta) y los umbrales, quien tiene `administrar`: a nadie más se le
  // ofrece la cola, que para él sería una lista sin botones.
  const puedeAprobar = puedeAccion('contabilidad', 'aprobar');
  const puedeUmbrales = puedeAccion('contabilidad', 'administrar');
  // Cerrar y reabrir el ejercicio piden lo mismo que la ruta: NIVEL administrador en
  // contabilidad y además el verbo `administrar`. Con solo el verbo, el servicio
  // contestaría 403 al confirmar, que es el peor momento para enterarse.
  const puedeCerrarPeriodo =
    permisos?.modulos.contabilidad === 'administrador' &&
    puedeAccion('contabilidad', 'administrar');
  const [aprobacionesPendientes, setAprobacionesPendientes] = useState(0);
  const contarAprobaciones = useCallback(() => {
    if (!puedeAprobar) return;
    api<{ aprobaciones: Aprobacion[] | null }>(`aprobaciones${consulta({ estado: 'pendiente' })}`)
      // Solo las que esta persona puede resolver: las suyas esperan a otra.
      .then((r) =>
        setAprobacionesPendientes(
          (r.aprobaciones ?? []).filter((a) => puedeResolver(a, user.id)).length,
        ),
      )
      .catch(() => undefined);
  }, [puedeAprobar, user.id]);
  useEffect(contarAprobaciones, [contarAprobaciones]);

  // --- Catálogo: una vez, al entrar ---------------------------------------
  useEffect(() => {
    let vivo = true;
    api<Catalogo>('catalogo')
      .then((c) => {
        if (!vivo) return;
        setCatalogo(c);
        const inicial = c.modulos.flatMap((m) => m.modelos).find((m) => m.clave === modeloInicial);
        if (inicial) setModelo(inicial);
      })
      .catch(() => vivo && setError(t('error.offline')));
    api<{ tableros: Tablero[] | null }>('tableros')
      .then((r) => vivo && setTableros(r.tableros ?? []))
      // Sin tableros la app sigue igual: la barra simplemente no los lista.
      .catch(() => undefined);
    api<MisPermisos>('mis-permisos')
      .then((p) => vivo && setPermisos(p))
      .catch(() => undefined);
    api<RequisitosFactura>('organizacion/requisitos')
      .then((r) => vivo && setRequisitos(r))
      .catch(() => undefined);
    // Un enlace de un correo o de una notificación puede traer la vista
    // («?vista=obligaciones», «?vista=tareas»).
    const pedida = new URLSearchParams(window.location.search).get('vista');
    if (
      pedida === 'tareas' ||
      pedida === 'aprobaciones' ||
      pedida === 'obligaciones' ||
      pedida === 'banco'
    )
      setVista(pedida);
    api<Organizacion>('organizacion')
      .then((o) => vivo && setOrganizacion(o))
      .catch((err) => {
        // 404 con código propio = todavía no hay perfil. Cualquier otro fallo
        // deja el estado en «no se sabe»: no se abre el asistente por un corte.
        if (vivo && err instanceof ErrorApi && err.estado === 404) setOrganizacion(null);
      });
    return () => {
      vivo = false;
    };
    // Solo al montar: el catálogo no cambia durante la sesión.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // `sytue:app-ready`: el catálogo ya está pintado y, si se entró por un modelo, su
  // lista (o el motivo de que no llegue). Lo que se presupuesta en vez del LCP y lo
  // que espera la bóveda para abrirse detrás.
  useEffect(() => {
    if (error || sinPermiso || (catalogo && (!modelo || pagina))) marcarAppLista();
  }, [error, sinPermiso, catalogo, modelo, pagina]);

  // Primera vez: sin perfil y sin ningún área encendida, lo que toca es el
  // asistente, no una cuadrícula de treinta y tres tarjetas apagadas. Solo si
  // no se entró por un enlace directo a un modelo: quien viene a una factura
  // viene a la factura.
  useEffect(() => {
    if (
      catalogo &&
      organizacion === null &&
      (catalogo.activos ?? []).length === 0 &&
      !modeloInicial
    ) {
      setVista('onboarding');
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [catalogo, organizacion]);

  // --- Lista del modelo abierto -------------------------------------------
  // La lista abierta AHORA, para los «Deshacer» que se pulsan segundos después de
  // crear su aviso (lib/invalidar.ts): leerla del render del borrado recargaba otro
  // modelo con los filtros de entonces.
  const abierta: ListaAbierta<Modelo> = { modelo, busqueda, estado, orden, papelera, filtro };
  const abiertaRef = useRef(abierta);
  abiertaRef.current = abierta;
  const cargarLista = useCallback(
    async (l: ListaAbierta<Modelo> & { modelo: Modelo }) => {
      const clave = claveDeLista(l);
      // Una respuesta que llega tarde es de OTRA lista: se guarda, pero no se pinta.
      const vigente = (): boolean => claveDeLista(abiertaRef.current) === clave;
      const guardada = cache.current.get(clave);
      // Si ya se vio, se pinta sin esperar y sin rueda: la petición sigue, pero
      // por detrás. Quien vuelve a una lista no debería ver un hueco.
      if (guardada) setPagina(guardada);
      else setCargandoLista(true);
      try {
        const fresca = await api<Pagina>(`${l.modelo.clave}${consulta(parametrosDeLista(l))}`);
        cache.current.set(clave, fresca);
        if (!vigente()) return;
        setPagina(fresca);
        setError('');
        setSinPermiso(false);
      } catch (err) {
        if (!vigente()) return;
        // Con algo ya pintado, un fallo de red no borra la pantalla: se avisa y
        // se deja lo que había, que sigue siendo cierto hasta hace un momento.
        if (!guardada) setPagina(null);
        setSinPermiso(esSinPermiso(err));
        setError(esSinPermiso(err) ? '' : mensajeDeError(err, t));
      } finally {
        if (vigente()) setCargandoLista(false);
      }
    },
    [t],
  );
  const invalidar = useCallback(
    (clave: string) => {
      setRevision((r) => r + 1);
      invalidarModelo(clave, cache.current, abiertaRef.current, (l) => {
        void cargarLista(l);
      });
    },
    [cargarLista],
  );

  /**
   * La página siguiente, por cursor keyset. Se AÑADE a lo que ya hay en vez de
   * sustituirlo: quien pide «ver más» quiere más, no otra pantalla.
   *
   * Hasta ahora el cursor que devuelve el servicio no lo usaba nadie, así que una
   * lista se acababa en cincuenta filas y no había forma de llegar a la 51 — en
   * un ERP eso son las facturas del mes pasado.
   */
  const cargarMas = useCallback(async (): Promise<Pagina | null> => {
    const l = abiertaRef.current;
    if (!l.modelo || !pagina?.siguiente || masCargando) return null;
    const clave = claveDeLista(l);
    setMasCargando(true);
    try {
      const siguiente = await api<Pagina>(
        `${l.modelo.clave}${consulta({ ...parametrosDeLista(l), cursor: pagina.siguiente })}`,
      );
      const unida: Pagina = {
        registros: [...(pagina.registros ?? []), ...(siguiente.registros ?? [])],
        // Las etiquetas de las relaciones se acumulan: las de la página anterior
        // siguen haciendo falta para pintar sus filas.
        etiquetas: { ...pagina.etiquetas, ...siguiente.etiquetas },
        ...(siguiente.siguiente === undefined ? {} : { siguiente: siguiente.siguiente }),
      };
      cache.current.set(clave, unida);
      if (claveDeLista(abiertaRef.current) !== clave) return null;
      setPagina(unida);
      return unida;
    } catch (err) {
      setError(mensajeDeError(err, t));
      return null;
    } finally {
      setMasCargando(false);
    }
  }, [pagina, masCargando, t]);

  useEffect(() => {
    if (!modelo) return;
    // Espera a que se deje de teclear: una lista por pulsación es una consulta
    // por pulsación contra la base de datos de la organización.
    const id = setTimeout(
      () => void cargarLista({ modelo, busqueda, estado, orden, papelera, filtro }),
      busqueda ? 220 : 0,
    );
    return () => clearTimeout(id);
  }, [modelo, busqueda, estado, orden, papelera, filtro, cargarLista]);

  // Deep-link `?r=`: abre la ficha en cuanto la lista la trae. Hasta entonces se
  // esboza su panel; si la primera página no lo trae, se deja de esperar.
  const [esperandoFicha, setEsperandoFicha] = useState(Boolean(registroInicial));
  useEffect(() => {
    if (!registroInicial || !pagina?.registros) return;
    const r = pagina.registros.find((x) => x.id === registroInicial);
    if (r) setFicha(r);
    setEsperandoFicha(false);
  }, [registroInicial, pagina]);
  // Un 403 `sin_permiso` deja `error` vacío y la página a null: sin mirarlo, el panel
  // se quedaría latiendo para siempre junto al estado vacío del candado.
  useEffect(() => {
    if (error || sinPermiso) setEsperandoFicha(false);
  }, [error, sinPermiso]);

  // --- «/», «n» y «?» ----------------------------------------------------------
  // Las teclas salen de la tabla de `lib/atajos.ts`, que es también la de la hoja
  // de «?». ⌘K y Escape están en la tabla pero no se atienden aquí: abren y cierran
  // la paleta de la suite (@sytue/shell), donde el ERP registra sus capas
  // (`ComandosDelErp`).
  useEffect(() => {
    const alPulsar = (ev: KeyboardEvent): void => {
      const accion = accionDeTecla(ev);
      // ⌘K y Escape son de la paleta; Ctrl+S, de la ficha abierta.
      if (accion === 'paleta' || accion === 'cerrar' || accion === 'guardar') return;
      // Las teclas sueltas solo mandan si no se está escribiendo y no hay nada
      // flotando delante. `esAtajoDeApp` lo comprueba en un sitio para toda la
      // suite: sin ella, teclear «n» en el nombre de un cliente abriría una ficha
      // nueva encima, y «?» en un concepto abriría la hoja de atajos.
      if (!esAtajoDeApp(ev)) return;
      if (accion === 'nueva' && modelo && vista === 'modelo') {
        ev.preventDefault();
        dejarFicha(() => {
          setSemilla(null);
          setFicha('nueva');
        });
      } else if (accion === 'buscar') {
        ev.preventDefault();
        document.querySelector<HTMLInputElement>('input[type="search"]')?.focus();
      } else if (accion === 'ayuda') {
        ev.preventDefault();
        setAtajos(true);
      }
    };
    window.addEventListener('keydown', alPulsar);
    return () => window.removeEventListener('keydown', alPulsar);
  }, [modelo, vista, dejarFicha]);

  useEffect(() => {
    try {
      const guardados = JSON.parse(sessionStorage.getItem(CLAVE_RECIENTES) ?? '[]') as unknown;
      if (Array.isArray(guardados) && guardados.every((clave) => typeof clave === 'string')) {
        setRecientes(guardados.slice(0, 6));
      }
    } catch {
      // La comodidad nunca es requisito para abrir el ERP: un almacenamiento
      // bloqueado o corrupto simplemente deja la sección de recientes vacía.
    }
  }, []);

  const recordarModelo = useCallback((m: Modelo) => {
    setRecientes((anteriores) => {
      const siguientes = [m.clave, ...anteriores.filter((clave) => clave !== m.clave)].slice(0, 6);
      try {
        sessionStorage.setItem(CLAVE_RECIENTES, JSON.stringify(siguientes));
      } catch {
        // El estado de esta pestaña sigue siendo suficiente aunque el navegador
        // no permita guardar la preferencia de sesión.
      }
      return siguientes;
    });
  }, []);

  // Sin preguntar: para cuando ya se ha pasado por `dejarFicha`.
  const abrirModeloDirecto = useCallback(
    (m: Modelo, acotada: FiltroCampo = SIN_FILTRO) => {
      recordarModelo(m);
      setCajon(false);
      setVista('modelo');
      setModelo(m);
      setBusqueda('');
      // Los estados los declara CADA modelo: arrastrar «pagado» a una lista de
      // vehículos pediría un estado que ese modelo no tiene, y el servicio lo
      // rechazaría con un error que nadie sabría de dónde sale.
      setEstado('');
      setOrden(null);
      setPapelera(false);
      setFiltro(acotada);
      setFicha(null);
      // Lo de ESTE modelo, o nada. Sin esta línea se quedaban en pantalla las filas
      // del modelo anterior mientras llegaba la nueva lista, pintadas con las
      // columnas del nuevo: una tabla de guiones que parecía un error de datos.
      const limpia = { busqueda: '', estado: '', orden: null, papelera: false };
      setPagina(cache.current.get(claveDeLista({ modelo: m, ...limpia, filtro: acotada })) ?? null);
    },
    [recordarModelo],
  );
  const abrirModelo = useCallback(
    (m: Modelo) => dejarFicha(() => abrirModeloDirecto(m)),
    [dejarFicha, abrirModeloDirecto],
  );
  // Cambiar de vista desde la navegación: la ficha solo se pinta en la vista de
  // modelo, así que irse a otra también la cierra.
  const irAVista = useCallback(
    (v: Vista, antes?: () => void) =>
      dejarFicha(() => {
        antes?.();
        setVista(v);
      }),
    [dejarFicha],
  );
  const irAInicio = useCallback(
    () =>
      dejarFicha(() => {
        setVista('modelo');
        setModelo(null);
      }),
    [dejarFicha],
  );

  // Abrir el registro del que cuelga una tarea: su lista y su ficha.
  const abrirRegistro = useCallback(
    (clave: string, id: string) => {
      const m = modelos.find((x) => x.clave === clave);
      if (!m) return;
      dejarFicha(() => {
        abrirModeloDirecto(m);
        api<Registro>(`${clave}/${id}`)
          .then(setFicha)
          .catch(() => aviso.notify({ tone: 'danger', title: t('error.generic') }));
      });
    },
    [modelos, dejarFicha, abrirModeloDirecto, aviso, t],
  );

  // La fila de al lado en la lista de detrás, y con la misma pregunta que cerrar la ficha.
  // Al final de lo cargado se trae la página siguiente: la lista sigue aunque no se vea.
  const posicion =
    ficha && ficha !== 'nueva' ? (pagina?.registros ?? []).findIndex((r) => r.id === ficha.id) : -1;
  const vecina = (paso: 1 | -1): (() => void) | null => {
    if (posicion < 0) return null;
    const otra = pagina?.registros?.[posicion + paso];
    if (otra) return () => dejarFicha(() => setFicha(otra));
    if (paso < 0 || !pagina?.siguiente || masCargando) return null;
    return () =>
      dejarFicha(() => {
        void cargarMas().then((p) => {
          const r = p?.registros?.[posicion + 1];
          if (r) setFicha(r);
        });
      });
  };

  const activos = catalogo?.activos ?? null;
  const puedeCrear = useCallback(
    (clave: string) => {
      const m = modelos.find((x) => x.clave === clave);
      return Boolean(m && activos?.includes(m.modulo) && puedeAccion(m.modulo, 'crear'));
    },
    [modelos, activos, puedeAccion],
  );
  const modulosVisibles = useMemo(
    () => (catalogo?.modulos ?? []).filter((m) => activos?.includes(m.clave) && puedeLeer(m.clave)),
    [catalogo, activos, puedeLeer],
  );
  const modelosVisibles = useMemo(
    () => modulosVisibles.flatMap((m) => m.modelos),
    [modulosVisibles],
  );
  // Las pantallas a las que lleva ⌘K: las mismas que enseña la barra lateral y con
  // las mismas condiciones, para que la paleta no ofrezca lo que el menú esconde.
  const vistasPaleta = useMemo((): DestinoVista[] => {
    const vistas: DestinoVista[] = [
      { vista: 'modelo', rotulo: t('nav.home') },
      { vista: 'tareas', rotulo: t('nav.tasks') },
    ];
    if (puedeAprobar || puedeUmbrales)
      vistas.push({ vista: 'aprobaciones', rotulo: t('nav.approvals') });
    if (
      modulosVisibles.some((m) => m.clave === 'tpv') &&
      puedeLeer('facturacion') &&
      puedeLeer('productos')
    ) {
      vistas.push({ vista: 'tpv', rotulo: t('pos.title') });
    }
    if (puedeLeer('contabilidad')) vistas.push({ vista: 'banco', rotulo: t('nav.bank') });
    if (puedeLeer('obligaciones'))
      vistas.push({ vista: 'obligaciones', rotulo: t('nav.obligations') });
    if (puedeLeer('contabilidad')) {
      vistas.push(
        { vista: 'libro', rotulo: t('nav.ledger') },
        { vista: 'balance', rotulo: t('nav.balance') },
        { vista: 'resultados', rotulo: t('nav.results') },
      );
    }
    return vistas;
  }, [modulosVisibles, puedeLeer, puedeAprobar, puedeUmbrales, t]);

  /**
   * Encender o APAGAR un módulo. La interfaz solo sabía encender, así que activar
   * uno por error lo dejaba en la barra lateral para siempre — y esconder lo que
   * no se usa es la mitad de por qué esto se maneja mejor que la competencia.
   *
   * Apagar no borra nada: los registros siguen ahí y vuelven en cuanto se
   * reactive. Es una decisión de qué se enseña, no de qué se guarda.
   */
  async function cambiarModulo(modulo: Modulo, activo: boolean): Promise<void> {
    try {
      const res = await api<RespuestaActivarModulo>(`modulos/${modulo.clave}`, {
        method: 'POST',
        body: JSON.stringify({ activo }),
      });
      setCatalogo((c) => {
        if (!c) return c;
        return { ...c, activos: res.activos };
      });

      if (activo && res.activados && res.activados.length > 0 && catalogo) {
        const nombresActivados = res.activados
          .map((k) => catalogo.modulos.find((m) => m.clave === k)?.etiqueta ?? k)
          .join(', ');
        aviso.notify({
          tone: 'info',
          title: t('modules.dependencyActivated', {
            module: modulo.etiqueta,
            deps: nombresActivados,
          }),
        });
      }

      if (!activo && res.desactivados && res.desactivados.length > 0 && catalogo) {
        const nombresDesactivados = res.desactivados
          .map((k) => catalogo.modulos.find((m) => m.clave === k)?.etiqueta ?? k)
          .join(', ');
        aviso.notify({
          tone: 'info',
          title: t('modules.dependencyDeactivated', {
            module: modulo.etiqueta,
            deps: nombresDesactivados,
          }),
        });
      }

      // Si se apaga el módulo del modelo abierto (o alguno de los desactivados en cascada),
      // la lista de detrás dejaría de ser alcanzable desde la barra lateral: se vuelve al inicio.
      if (
        !activo &&
        (modelo?.modulo === modulo.clave || (res.desactivados ?? []).includes(modelo?.modulo ?? ''))
      ) {
        setModelo(null);
        setPagina(null);
      }
    } catch (err) {
      setError(mensajeDeError(err, t));
    }
  }

  return (
    <AltasContext.Provider
      value={{
        puedeCrear,
        crear: (clave, creado, semilla) => {
          const m = modelos.find((x) => x.clave === clave);
          if (m && activos?.includes(m.modulo) && puedeAccion(m.modulo, 'crear'))
            setAltasRapidas((prev) => [
              ...prev,
              { modelo: m, creado, ...(semilla ? { semilla } : {}) },
            ]);
        },
      }}
    >
      <SytueShell
        currentApp="erp"
        user={user}
        hubBaseUrl={hubBaseUrl}
        accessToken={getAccessToken}
        locale={locale}
      >
        {/* `sytue-frame` y, envolviendo al `main`, `sytue-sheet`: el marco de color y la
            hoja de la forma «Marco», como en AppShell (tokens/appearance.css). El `main`
            desplaza por dentro de la hoja, que recorta las esquinas. En «Carril» las dos
            clases no hacen nada.

            El alto es el de la ventana MENOS la barra superior, como en AppShell. Era
            `h-full`, el alto entero del documento: la carcasa medía 56 px de más, el
            documento desplazaba esos 56 px y el borde inferior de la hoja quedaba fuera
            de la vista. */}
        <div class="erp-workspace sytue-frame sytue-safe-workspace flex h-[calc(100dvh-var(--spacing-topbar))] min-h-0">
          {cajon ? (
            // EMPIEZA BAJO LA TOPBAR, no en el borde de la pantalla: con `inset-0`
            // el velo taparía el buscador, el selector de apps y la cuenta de la
            // Sytue Shell, porque la capa de velo va por encima de la de topbar.
            <div
              class="fixed inset-x-0 bottom-0"
              style={{
                top: 'var(--spacing-topbar)',
                zIndex: 'var(--z-overlay)',
                background: 'var(--sytue-overlay)',
              }}
              onClick={() => setCajon(false)}
              aria-hidden="true"
            />
          ) : null}
          {/* `bg-rail`: es un carril, y esa clase le da los tokens del carril. */}
          <nav class="erp-rail bg-rail" aria-label={t('nav.menu')}>
            <button
              id="erp-cajon-boton-escritorio"
              type="button"
              class="erp-rail-action sytue-focus-ring"
              title={t('nav.menu')}
              aria-label={t('nav.menu')}
              aria-expanded={cajon}
              aria-controls="erp-cajon"
              onClick={() => {
                cajonBoton.current = 'erp-cajon-boton-escritorio';
                setCajon(true);
              }}
            >
              <Icon name="menu" size={20} />
            </button>
            <button
              type="button"
              class="erp-rail-action sytue-focus-ring"
              title={t('nav.home')}
              aria-label={t('nav.home')}
              aria-current={vista === 'modelo' && !modelo ? 'page' : undefined}
              onClick={irAInicio}
            >
              <Icon name="grid" size={20} />
            </button>
            <button
              type="button"
              class="erp-rail-action sytue-focus-ring"
              title={t('nav.tasks')}
              aria-label={t('nav.tasks')}
              aria-current={vista === 'tareas' ? 'page' : undefined}
              onClick={() => irAVista('tareas')}
            >
              <Icon name="check" size={20} />
              {tareasHoy > 0 ? (
                <span class="erp-rail-count" aria-label={t('nav.tasksDue', { count: tareasHoy })}>
                  {tareasHoy}
                </span>
              ) : null}
            </button>
            {modulosVisibles.some((m) => m.clave === 'tpv') &&
            puedeLeer('facturacion') &&
            puedeLeer('productos') ? (
              <button
                type="button"
                class="erp-rail-action sytue-focus-ring"
                title={t('pos.title')}
                aria-label={t('pos.title')}
                aria-current={vista === 'tpv' ? 'page' : undefined}
                onClick={() => irAVista('tpv')}
              >
                <Icon name="receipt" size={20} />
              </button>
            ) : null}
            {puedeLeer('contabilidad') ? (
              <button
                type="button"
                class="erp-rail-action sytue-focus-ring"
                title={t('nav.bank')}
                aria-label={t('nav.bank')}
                aria-current={vista === 'banco' ? 'page' : undefined}
                onClick={() => irAVista('banco')}
              >
                <Icon name="building" size={20} />
              </button>
            ) : null}
            {puedeLeer('obligaciones') ? (
              <button
                type="button"
                class="erp-rail-action sytue-focus-ring"
                title={t('nav.obligations')}
                aria-label={t('nav.obligations')}
                aria-current={
                  vista === 'obligaciones' || vista === 'onboarding' ? 'page' : undefined
                }
                onClick={() => irAVista('obligaciones')}
              >
                <Icon name="audit" size={20} />
              </button>
            ) : null}
            <div class="erp-rail-bottom">
              <button
                type="button"
                class="erp-rail-action sytue-focus-ring"
                title={t('palette.placeholder')}
                aria-label={t('palette.placeholder')}
                onClick={abrirPaleta}
              >
                <Icon name="search" size={20} />
              </button>
              <button
                type="button"
                class="erp-rail-action sytue-focus-ring"
                title="Sytue AI"
                aria-label="Sytue AI"
                onClick={() => setPanelIA(true)}
              >
                <Icon name="ai" size={20} />
              </button>
            </div>
          </nav>
          <BarraLateral
            abierto={cajon}
            modulos={modulosVisibles}
            modeloActivo={vista === 'modelo' ? modelo : null}
            vista={vista}
            onElegir={(m) => {
              setCajon(false);
              abrirModelo(m);
            }}
            onCerrar={() => setCajon(false)}
            onInicio={() => {
              setCajon(false);
              irAInicio();
            }}
            onVista={(v) => {
              setCajon(false);
              irAVista(v);
            }}
            onPaleta={() => {
              setCajon(false);
              abrirPaleta();
            }}
            tableros={tableros}
            tableroActivo={vista === 'tablero' ? tablero : null}
            onIA={() => {
              setCajon(false);
              setPanelIA(true);
            }}
            tareas={tareasHoy}
            aprobaciones={puedeAprobar || puedeUmbrales ? aprobacionesPendientes : null}
            puedeLeer={puedeLeer}
            onTablero={(tb) => {
              setCajon(false);
              irAVista('tablero', () => setTablero(tb));
            }}
            t={t}
          />

          {/* La hoja lleva el `main` y, a su lado, la FICHA del registro abierto: es
              contenido, no cromo, y fuera de la hoja quedaba a sangre sobre el marco. */}
          <div class="sytue-sheet flex min-h-0 min-w-0 flex-1">
            {/* `relative`: bloque contenedor de lo que desplaza dentro, como el `main` de
                AdminShell y AppShell. */}
            {/* Las esquinas de la hoja las redondea lo de dentro (ver AppShell): el `main`,
                todas; con la ficha abierta a su lado (≥768px), solo las de la izquierda. */}
            <main
              class={cx(
                'erp-main sytue-sheet-corners relative min-h-0 min-w-0 flex-1 overflow-auto',
                ficha &&
                  modelo &&
                  vista === 'modelo' &&
                  'md:[--sytue-sheet-br:0px] md:[--sytue-sheet-tr:0px]',
              )}
            >
              {moduloDelAviso && permisos?.administrador ? (
                <FranjaPeticion
                  endpoint={`/api/edit-requests?modulo=${encodeURIComponent(moduloDelAviso)}`}
                  soloLectura={false}
                  puedeConceder
                  mensaje=""
                  locale={locale}
                />
              ) : null}
              {/* El único mando de navegación que hay por debajo de 768 px. Con la Sytue
              Shell va en la topbar (BarraMovil), como el ☰ de todas las apps; sin ella
              (app nativa), aquí, para que exista también en el libro, en el balance y
              en la bienvenida. */}
              <BarraMovil
                soloEnLaTopbar
                menu={{
                  id: 'erp-cajon-boton',
                  controla: 'erp-cajon',
                  abierto: cajon,
                  alPulsar: () => {
                    cajonBoton.current = 'erp-cajon-boton';
                    setCajon(true);
                  },
                  rotulo: t('nav.menu'),
                }}
              />
              <SinBarraUnica>
                <button
                  id="erp-cajon-boton"
                  type="button"
                  onClick={() => {
                    cajonBoton.current = 'erp-cajon-boton';
                    setCajon(true);
                  }}
                  aria-label={t('nav.menu')}
                  aria-expanded={cajon}
                  aria-controls="erp-cajon"
                  class="sytue-focus-ring border-border text-text-muted hover:text-text rounded-control mt-4 ml-6 inline-grid min-h-[44px] min-w-[44px] place-items-center border text-lg md:hidden"
                >
                  <span aria-hidden="true">☰</span>
                </button>
              </SinBarraUnica>
              {error ? (
                <InlineHelp tone="danger" class="mx-6 mt-4">
                  {error}
                </InlineHelp>
              ) : null}

              {!catalogo ? (
                // La forma de lo que viene: la tabla si se entra a un modelo, los
                // indicadores si se entra a la portada. Si el catálogo falla, la banda
                // de arriba lo dice y no se queda nada latiendo para siempre.
                error ? null : (
                  <div class="mx-auto max-w-5xl px-6 py-6" aria-busy="true">
                    {modeloInicial ? (
                      <EsqueletoLista columnas={COLUMNAS_ESQUELETO_CATALOGO} />
                    ) : (
                      <EsqueletoKPIs />
                    )}
                  </div>
                )
              ) : vista === 'onboarding' || (vista === 'obligaciones' && !organizacion) ? (
                <Onboarding
                  locale={locale}
                  organizacion={organizacion ?? null}
                  modulos={catalogo.modulos}
                  activos={activos ?? []}
                  t={t}
                  onGuardado={setOrganizacion}
                  onVerCalendario={() => setVista('obligaciones')}
                  onActivarModulos={async (claves) => {
                    for (const clave of claves) {
                      const mod = catalogo.modulos.find((m) => m.clave === clave);
                      if (mod) await cambiarModulo(mod, true);
                    }
                  }}
                  onCancelar={() => {
                    setVista('modelo');
                    setModelo(null);
                  }}
                />
              ) : vista === 'obligaciones' && organizacion ? (
                <Obligaciones
                  locale={locale}
                  organizacion={organizacion}
                  t={t}
                  onEditarPerfil={() => setVista('onboarding')}
                  onBanco={() => setVista('banco')}
                  soloLectura={!puedeEscribir('obligaciones')}
                  puedeLeer={puedeLeer}
                  puedeAccion={puedeAccion}
                  onTareas={contarTareas}
                />
              ) : vista === 'tareas' ? (
                <Tareas locale={locale} t={t} onAbrir={abrirRegistro} onCambio={contarTareas} />
              ) : vista === 'aprobaciones' ? (
                <Aprobaciones
                  locale={locale}
                  t={t}
                  yo={user.id}
                  puedeAprobar={puedeAprobar}
                  puedeAdministrar={puedeUmbrales}
                  rotuloModelo={(c) => modelos.find((m) => m.clave === c)?.etiqueta ?? c}
                  onAbrir={abrirRegistro}
                  onCambio={contarAprobaciones}
                />
              ) : vista === 'tpv' ? (
                <PuntoVenta
                  key={`${user.tenant}:${user.id}`}
                  cuenta={`${user.tenant}:${user.id}`}
                  revision={revision}
                  puedeEditarProductos={puedeAccion('productos', 'escribir')}
                  verExistencias={puedeLeer('inventario') && (activos ?? []).includes('inventario')}
                  locale={locale}
                  t={t}
                  vendedor={user.name || user.email}
                  soloLectura={
                    !puedeAccion('tpv', 'crear') ||
                    !['crear', 'asentar', 'pagar'].every((v) => puedeAccion('facturacion', v))
                  }
                  onFactura={(id) => abrirRegistro('factura_venta', id)}
                  onPresupuesto={(r) => {
                    const m = modelos.find((x) => x.clave === r.modelo);
                    if (m) {
                      setModelo(m);
                      setFicha(r);
                    }
                  }}
                  onProductos={() => {
                    const m = modelos.find((x) => x.clave === 'producto');
                    if (m) abrirModelo(m);
                  }}
                />
              ) : vista === 'banco' ? (
                <Banco
                  locale={locale}
                  t={t}
                  organizacion={organizacion ?? null}
                  requisitos={requisitos}
                  soloLectura={!puedeEscribir('contabilidad')}
                  onTareas={contarTareas}
                />
              ) : vista === 'libro' ? (
                <LibroDiario locale={locale} t={t} puedeCerrar={puedeCerrarPeriodo} />
              ) : vista === 'balance' ? (
                <Balance locale={locale} t={t} />
              ) : vista === 'resultados' ? (
                <Resultados locale={locale} t={t} />
              ) : vista === 'tablero' && tablero ? (
                <VistaTablero
                  tablero={tablero}
                  locale={locale}
                  t={t}
                  onBorrado={(id) => {
                    setTableros((ts) => ts.filter((x) => x.id !== id));
                    setTablero(null);
                    setVista('modelo');
                    setModelo(null);
                  }}
                />
              ) : modelo ? (
                <>
                  {/* En lectura: la franja con «Pedir acceso de edición» a la administración,
                  que se quita sola por el aviso del Hub al concederlo. */}
                  {permisos && permisos.modulos[modelo.modulo] === 'lectura' ? (
                    <FranjaPeticion
                      endpoint={`/api/edit-requests?modulo=${encodeURIComponent(modelo.modulo)}`}
                      soloLectura
                      puedeConceder={false}
                      pedida={(permisos.pedidos ?? []).includes(modelo.modulo)}
                      mensaje={translate(locale, 'readOnly.module', {
                        name:
                          catalogo?.modulos.find((m) => m.clave === modelo.modulo)?.etiqueta ??
                          modelo.modulo,
                      })}
                      locale={locale}
                      concedido="erp.access.granted"
                      recurso={modelo.modulo}
                      alConceder={recargarPermisos}
                    />
                  ) : null}
                  {modelo.clave === 'factura_venta' && organizacion?.pais === 'ES' && !papelera ? (
                    <TarjetaVerifactu
                      administrador={permisos?.administrador ?? false}
                      locale={locale}
                      revision={revision}
                      t={t}
                    />
                  ) : null}
                  {modelo.modulo === 'facturacion' &&
                  !papelera &&
                  (puedeCrear('factura_venta') || puedeCrear('factura_compra')) ? (
                    <div class="px-6 pt-4">
                      <Button variant="secondary" onClick={() => setAsistenciaFacturas(true)}>
                        {t('invoiceAssist.title')}
                      </Button>
                    </div>
                  ) : null}
                  <Lista
                    modelo={modelo}
                    pagina={pagina}
                    cargando={cargandoLista}
                    masCargando={masCargando}
                    busqueda={busqueda}
                    estado={estado}
                    orden={orden}
                    papelera={papelera}
                    sinPermiso={sinPermiso}
                    locale={locale}
                    onBuscar={setBusqueda}
                    onEstado={setEstado}
                    onOrden={setOrden}
                    onPapelera={setPapelera}
                    filtro={filtro}
                    onFiltro={setFiltro}
                    persona={user}
                    onAbrir={(r) => dejarFicha(() => setFicha(r))}
                    onDuplicar={(r) =>
                      dejarFicha(() => {
                        api<Registro>(`${modelo.clave}/${r.id}/duplicar`, { method: 'POST' })
                          .then((nuevaCopia) => {
                            aviso.notify({ tone: 'success', title: t('toast.created') });
                            setFicha(nuevaCopia);
                          })
                          .catch(() => {
                            setSemilla(r);
                            setFicha('nueva');
                          });
                      })
                    }
                    onNueva={() =>
                      dejarFicha(() => {
                        setSemilla(null);
                        setFicha('nueva');
                      })
                    }
                    onMas={() => void cargarMas()}
                    soloLectura={!puedeEscribir(modelo.modulo)}
                    revision={revision}
                    onInvalidar={invalidar}
                    puedeAccion={puedeAccion}
                    t={t}
                  />
                </>
              ) : (
                <Bienvenida
                  modulos={catalogo.modulos}
                  activos={activos ?? []}
                  recientes={recientes}
                  locale={locale}
                  onCambiar={cambiarModulo}
                  onAbrirModelo={abrirModelo}
                  onNuevaFicha={(m) =>
                    dejarFicha(() => {
                      abrirModeloDirecto(m);
                      setSemilla(null);
                      setFicha('nueva');
                    })
                  }
                  onVista={setVista}
                  onPaleta={abrirPaleta}
                  userName={user?.name || user?.email || ''}
                  organizacion={organizacion ?? null}
                  onConfigurar={() => setVista('onboarding')}
                  {...(permisos?.administrador
                    ? { onImportar: () => setImportandoDesde(true) }
                    : {})}
                  tareas={tareasHoy}
                  verObligaciones={puedeLeer('obligaciones')}
                  // Solo con los permisos ya leídos: mientras no se saben, `puedeLeer`
                  // dice que sí y la tarjeta pediría lo que el servicio va a negar.
                  verCartera={permisos !== null && puedeLeer('facturacion')}
                  onAbrirRegistro={abrirRegistro}
                  t={t}
                />
              )}
            </main>

            {ficha && modelo && vista === 'modelo' ? (
              <Ficha
                // Cada registro, cada alta y cada duplicado es una ficha DISTINTA: su
                // formulario nace de su registro al montarse, y sin esta clave lo de una
                // ficha se quedaba en la siguiente (lib/ficha.ts). Descartar los
                // cambios también la vuelve a montar, aunque siga siendo la misma
                // (lib/cambios.ts).
                key={claveDeFicha(modelo.clave, ficha, semilla, descartes)}
                modelo={modelo}
                registro={ficha === 'nueva' ? null : ficha}
                semilla={ficha === 'nueva' ? semilla : null}
                etiquetas={pagina?.etiquetas ?? {}}
                locale={locale}
                enPapelera={papelera}
                facturae={organizacion?.pais === 'ES'}
                requisitos={requisitos}
                soloLectura={!puedeEscribir(modelo.modulo)}
                pais={organizacion?.pais ?? ''}
                modelos={modelosVisibles}
                onAnterior={vecina(-1)}
                onSiguiente={vecina(1)}
                onVerTodos={(m, f) => dejarFicha(() => abrirModeloDirecto(m, f))}
                onTareas={contarTareas}
                onCambios={marcarFicha}
                onCerrar={() => dejarFicha(() => setFicha(null))}
                onConvertido={(r) => abrirRegistro(r.modelo, r.id)}
                onAbrirRegistro={abrirRegistro}
                etiquetaEstado={(clave, est) =>
                  modelos.find((x) => x.clave === clave)?.estados?.find((e) => e.valor === est)
                    ?.etiqueta ?? est
                }
                onDuplicar={(r) =>
                  dejarFicha(() => {
                    setSemilla(r);
                    setFicha('nueva');
                  })
                }
                onGuardado={() => {
                  // Lo escrito ya está guardado: cerrar ahora no pierde nada.
                  marcarFicha(false);
                  setFicha(null);
                  // Lo escrito invalida lo cacheado de ESE modelo —todas sus
                  // búsquedas—: servir una lista vieja justo después de crear algo es
                  // la forma más rápida de que alguien crea que no se ha guardado.
                  invalidar(modelo.clave);
                }}
                onInvalidar={invalidar}
                t={t}
              />
            ) : esperandoFicha && modelo && vista === 'modelo' ? (
              <FichaCargando etiqueta={modelo.etiqueta} />
            ) : null}
            {dialogoDescarte}
          </div>

          {panelIA ? (
            <PanelIA
              modelo={vista === 'modelo' ? modelo : null}
              modelos={modelos}
              locale={locale}
              t={t}
              onCerrar={() => setPanelIA(false)}
              onCreado={(tareasCreadas) => {
                // Lo creado cambia listas de varios modelos: se olvida lo cacheado.
                cache.current.clear();
                setRevision((r) => r + 1);
                contarTareas();
                if (tareasCreadas.length > 0) {
                  setPanelIA(false);
                  setVista('tareas');
                } else if (modelo) {
                  void cargarLista({ ...abiertaRef.current, modelo });
                }
              }}
              onGuardado={(tb) => {
                setTableros((ts) => [tb, ...ts]);
                setTablero(tb);
                setVista('tablero');
                setPanelIA(false);
              }}
            />
          ) : null}

          <ComandosDelErp
            vistas={vistasPaleta}
            modelos={modelos}
            modulos={catalogo?.modulos ?? []}
            onElegir={abrirModelo}
            onVista={(v) => {
              if (v === 'modelo') irAInicio();
              else irAVista(v);
            }}
            onRegistro={(r) => abrirRegistro(r.modelo, r.id)}
            t={t}
          />
          <ShortcutsModal
            open={atajos}
            title={t('shortcuts.title')}
            groups={gruposDeAtajos(t)}
            onClose={() => setAtajos(false)}
          />
        </div>
        {importandoDesde ? (
          <AsistenteImportarDesde
            t={t}
            onCerrar={() => setImportandoDesde(false)}
            onImportado={() => setRevision((r) => r + 1)}
          />
        ) : null}
        {asistenciaFacturas ? (
          <AsistenteFacturas
            t={t}
            locale={locale}
            modelos={modelos}
            puedeCrear={puedeCrear}
            puedeAccion={puedeAccion}
            onCerrar={() => setAsistenciaFacturas(false)}
            onAbrir={(m, r) => {
              setAsistenciaFacturas(false);
              abrirRegistro(m.clave, r.id);
            }}
            renderFormulario={({
              modelo: m,
              semilla: datos,
              etiquetas: rotulos,
              onCreado,
              onCancelar,
            }) => (
              <AltaRapida
                abierto={altasRapidas.length === 0}
                pais={organizacion?.pais ?? ''}
                modelo={m}
                semilla={datos}
                etiquetas={rotulos}
                t={t}
                onCerrar={onCancelar}
                onCreado={(r) => {
                  onCreado(r);
                  cache.current.clear();
                  setRevision((n) => n + 1);
                  contarTareas();
                }}
              />
            )}
          />
        ) : null}
        {altasRapidas.map((alta, i) => (
          <AltaRapida
            key={`${i}-${alta.modelo.clave}`}
            abierto={i === altasRapidas.length - 1}
            pais={organizacion?.pais ?? ''}
            modelo={alta.modelo}
            semilla={alta.semilla}
            t={t}
            onCerrar={() => setAltasRapidas((prev) => prev.slice(0, -1))}
            onCreado={(r) => {
              alta.creado(r);
              setAltasRapidas((prev) => prev.slice(0, -1));
              cache.current.clear();
              setRevision((n) => n + 1);
            }}
          />
        ))}
      </SytueShell>
    </AltasContext.Provider>
  );
}

// ---------------------------------------------------------------------------

type Traducir = ReturnType<typeof useT>;

/** Qué ocupa el panel principal. */
export type Vista =
  | 'modelo'
  | 'libro'
  | 'balance'
  | 'resultados'
  | 'obligaciones'
  | 'onboarding'
  | 'tablero'
  | 'banco'
  | 'tareas'
  | 'aprobaciones'
  | 'tpv';

/** Columna por la que se ordena y en qué sentido. */
interface Orden {
  campo: string;
  asc: boolean;
}

/** Una entrada de la barra lateral. Todas se pintan igual: activa o no. */
function Entrada({
  activa,
  onClick,
  children,
}: {
  activa: boolean;
  onClick: () => void;
  children: JSX.Element | string;
}): JSX.Element {
  return (
    <button
      type="button"
      onClick={onClick}
      aria-current={activa ? 'page' : undefined}
      // Tokens de navegación: superficie blanca, selección y marcador azules.
      class={cx(
        'pointer-coarse:min-h-[max(44px,2.75rem)]',
        activa
          ? 'sytue-nav-current bg-sidebar-active text-sidebar-active-fg before:bg-indicator sytue-focus-ring-chrome rounded-nav relative w-full px-3 py-1.5 text-left text-base [font-weight:var(--sytue-nav-active-weight)] before:absolute before:top-1.5 before:bottom-1.5 before:left-0 before:w-[min(2px,var(--sytue-nav-indicator))] before:rounded-full before:content-[""] focus-visible:outline-none'
          : 'text-sidebar-fg hover:bg-sidebar-hover sytue-focus-ring-chrome rounded-nav w-full px-3 py-1.5 text-left text-base transition-colors focus-visible:outline-none',
      )}
    >
      {children}
    </button>
  );
}

function BarraLateral({
  abierto,
  onCerrar,
  modulos,
  modeloActivo,
  vista,
  onElegir,
  onInicio,
  onVista,
  onPaleta,
  tableros,
  tableroActivo,
  onIA,
  tareas,
  aprobaciones,
  puedeLeer,
  onTablero,
  t,
}: {
  abierto: boolean;
  onCerrar: () => void;
  modulos: Modulo[];
  modeloActivo: Modelo | null;
  vista: Vista;
  onElegir: (m: Modelo) => void;
  onInicio: () => void;
  onVista: (v: Vista) => void;
  onPaleta: () => void;
  tableros: Tablero[];
  tableroActivo: Tablero | null;
  onIA: () => void;
  /** Tareas propias para hoy o vencidas. */
  tareas: number;
  /** Aprobaciones que esta persona puede resolver; null = no ve la cola. */
  aprobaciones: number | null;
  puedeLeer: (modulo: string) => boolean;
  onTablero: (t: Tablero) => void;
  t: Traducir;
}): JSX.Element {
  const atajoPaleta = useAtajo('Ctrl K');
  return (
    <nav
      id="erp-cajon"
      tabIndex={-1}
      class={cx(
        // El ancho del menú de la suite (`--spacing-sidebar`, 260 px), como `Sidebar`. Era
        // `w-60`, que con 1 rem en 14 px eran 210: el ERP era la única app con el menú
        // 50 px más estrecho (medido en producción, 2026-09-21).
        'sytue-nav-drawer border-border-subtle bg-sidebar text-sidebar-fg w-[var(--spacing-sidebar)] shrink-0 overflow-auto border-r px-3 py-4 focus-visible:outline-none',
        // En <768px es un panel flotante bajo la topbar; en ≥768px vuelve al
        // flujo, como siempre.
        'fixed top-[var(--spacing-topbar)] bottom-0 left-0',
        'z-[var(--z-modal)]',
        abierto ? 'sytue-drawer-in' : 'hidden',
      )}
    >
      <Button
        variant="ghost"
        iconOnly
        class="mb-3 ml-auto flex"
        aria-label={t('action.close')}
        onClick={onCerrar}
      >
        <Icon name="close" size={20} />
      </Button>
      <button
        type="button"
        onClick={onPaleta}
        aria-label={`${t('palette.placeholder')} — ${t('palette.hint', { keys: atajoPaleta || 'Ctrl+K' })}`}
        class="border-chrome-border bg-chrome-hover text-sidebar-fg-muted hover:bg-chrome-active hover:text-sidebar-fg sytue-focus-ring-chrome rounded-control mb-4 flex w-full items-center justify-between border px-3 py-2 text-sm transition-colors focus-visible:outline-none"
      >
        <span aria-hidden="true">{t('palette.placeholder')}</span>
        {/* La tecla es decoración: se lee en el `aria-label` de arriba, donde
            además se nombra sin depender de que se entienda el símbolo. */}
        <Kbd tone="chrome" class="pointer-coarse:hidden">
          {atajoPaleta}
        </Kbd>
      </button>

      {/* Sytue AI arriba y en TODAS las pantallas: se entiende sobre lo que haya
          abierto, así que el mismo botón sirve en cada módulo. */}
      {/* Perfilado sobre la barra de tinta y no el botón secundario blanco: un bloque
          blanco macizo en mitad del menú pesaría más que la acción principal de la
          página. */}
      <button
        type="button"
        onClick={onIA}
        class="border-chrome-border bg-chrome-hover text-sidebar-fg hover:bg-chrome-active sytue-focus-ring-chrome rounded-control mb-4 inline-flex h-8 w-full items-center justify-center gap-1.5 border px-3 text-sm font-semibold transition-colors focus-visible:outline-none pointer-coarse:min-h-[max(44px,2.75rem)]"
      >
        <Icon name="ai" size={16} />
        Sytue AI
      </button>

      <ul class="mb-5">
        <li>
          <Entrada activa={vista === 'modelo' && modeloActivo === null} onClick={onInicio}>
            {t('nav.home')}
          </Entrada>
        </li>
        {/* El banco y las obligaciones, lo PRIMERO: son las dos tareas de cada
            semana de quien lleva un negocio sin saber de contabilidad. El libro y
            el balance van también arriba y fuera de los módulos: no pertenecen a
            ninguno —son la contabilidad de todo lo demás— y meterlos dentro de
            «Contabilidad» los escondería justo para quien tiene ese módulo
            apagado y aun así factura. */}
        <li>
          <Entrada activa={vista === 'tareas'} onClick={() => onVista('tareas')}>
            <span class="flex items-center justify-between gap-2">
              {t('nav.tasks')}
              {tareas > 0 ? (
                <Badge tone="warning" aria-label={t('nav.tasksDue', { count: tareas })}>
                  {tareas}
                </Badge>
              ) : null}
            </span>
          </Entrada>
        </li>
        {aprobaciones !== null ? (
          <li>
            <Entrada activa={vista === 'aprobaciones'} onClick={() => onVista('aprobaciones')}>
              <span class="flex items-center justify-between gap-2">
                {t('nav.approvals')}
                {aprobaciones > 0 ? (
                  <Badge
                    tone="warning"
                    aria-label={t('nav.approvalsWaiting', { count: aprobaciones })}
                  >
                    {aprobaciones}
                  </Badge>
                ) : null}
              </span>
            </Entrada>
          </li>
        ) : null}
        {modulos.some((m) => m.clave === 'tpv') &&
        puedeLeer('facturacion') &&
        puedeLeer('productos') ? (
          <li>
            <Entrada activa={vista === 'tpv'} onClick={() => onVista('tpv')}>
              {t('pos.title')}
            </Entrada>
          </li>
        ) : null}
        {puedeLeer('contabilidad') ? (
          <li>
            <Entrada activa={vista === 'banco'} onClick={() => onVista('banco')}>
              {t('nav.bank')}
            </Entrada>
          </li>
        ) : null}
        {puedeLeer('obligaciones') ? (
          <li>
            <Entrada
              activa={vista === 'obligaciones' || vista === 'onboarding'}
              onClick={() => onVista('obligaciones')}
            >
              {t('nav.obligations')}
            </Entrada>
          </li>
        ) : null}
        {puedeLeer('contabilidad') ? (
          <>
            <li>
              <Entrada activa={vista === 'libro'} onClick={() => onVista('libro')}>
                {t('nav.ledger')}
              </Entrada>
            </li>
            <li>
              <Entrada activa={vista === 'balance'} onClick={() => onVista('balance')}>
                {t('nav.balance')}
              </Entrada>
            </li>
            <li>
              <Entrada activa={vista === 'resultados'} onClick={() => onVista('resultados')}>
                {t('nav.results')}
              </Entrada>
            </li>
          </>
        ) : null}
      </ul>

      {tableros.length > 0 ? (
        <>
          <p class="sytue-overline text-sidebar-fg-muted px-3 py-1.5">{t('nav.dashboards')}</p>
          <ul class="mb-5">
            {tableros.map((tb) => (
              <li key={tb.id}>
                <Entrada activa={tableroActivo?.id === tb.id} onClick={() => onTablero(tb)}>
                  {tb.titulo}
                </Entrada>
              </li>
            ))}
          </ul>
        </>
      ) : null}

      {/* Cada módulo se PLIEGA: con quince áreas encendidas la barra eran
          cuarenta filas y lo que se usaba quedaba bajo el pliegue. `<details>`
          nativo —teclado, lector de pantalla y estado sin código—, abierto de
          inicio solo el módulo de lo que se está viendo. */}
      {modulos.map((modulo) => (
        <details
          key={modulo.clave}
          class="group/modulo mb-1"
          open={modulo.modelos.some((m) => m.clave === modeloActivo?.clave)}
        >
          <summary class="sytue-overline text-sidebar-fg-muted hover:text-sidebar-fg sytue-focus-ring-chrome flex cursor-pointer list-none items-center justify-between rounded-sm px-3 py-1.5 select-none focus-visible:outline-none pointer-coarse:min-h-[max(44px,2.75rem)] [&::-webkit-details-marker]:hidden">
            {modulo.etiqueta}
            <span
              aria-hidden="true"
              class="text-sidebar-fg-muted transition-transform duration-150 group-open/modulo:rotate-90"
            >
              ›
            </span>
          </summary>
          <ul class="mb-2">
            {modulo.modelos.map((m) => (
              <li key={m.clave}>
                <Entrada activa={modeloActivo?.clave === m.clave} onClick={() => onElegir(m)}>
                  {m.etiqueta}
                </Entrada>
              </li>
            ))}
          </ul>
        </details>
      ))}
    </nav>
  );
}

/** Un botón del filtro por estado; el activo lleva relleno. */
function FiltroEstado({
  activo,
  onClick,
  children,
}: {
  activo: boolean;
  onClick: () => void;
  children: JSX.Element | string;
}): JSX.Element {
  return (
    <button
      type="button"
      onClick={onClick}
      aria-pressed={activo}
      // `min-h-[24px]`: con `py-1` y texto de 10,5 las pastillas medían 21 de alto en
      // producción (2026-09-21), y van en fila con `gap-1`. En el teléfono siguen a 24 con
      // el dedo: a 44 no caben todos los estados a la vista.
      class={
        activo
          ? 'sytue-focus-ring bg-selected text-text rounded-control min-h-[24px] px-3 py-1 text-xs font-semibold pointer-coarse:md:min-h-[max(44px,2.75rem)]'
          : 'sytue-focus-ring text-text-muted hover:bg-bg-subtle hover:text-text rounded-control min-h-[24px] px-3 py-1 text-xs font-medium transition-colors pointer-coarse:md:min-h-[max(44px,2.75rem)]'
      }
    >
      {children}
    </button>
  );
}

type ModoLista = 'tabla' | 'tarjetas' | 'tablero' | 'calendario';

const MODOS_LISTA = {
  tabla: { rotulo: 'list.viewTable', icono: 'table' },
  tarjetas: { rotulo: 'list.viewCards', icono: 'grid' },
  tablero: { rotulo: 'board.title', icono: 'chart' },
  calendario: { rotulo: 'calendar.title', icono: 'calendar' },
} as const;

/** Las formas de ver la lista de ese modelo. La papelera, solo como lista. */
function modosDe(modelo: Modelo, papelera: boolean): ModoLista[] {
  return [
    'tabla',
    'tarjetas',
    ...(conTablero(modelo) && !papelera ? (['tablero'] as const) : []),
    ...(conCalendario(modelo) && !papelera ? (['calendario'] as const) : []),
  ];
}

export function Lista({
  modelo,
  pagina,
  cargando,
  masCargando,
  busqueda,
  estado,
  orden,
  papelera,
  filtro = SIN_FILTRO,
  onFiltro,
  persona,
  sinPermiso = false,
  locale,
  onBuscar,
  onEstado,
  onOrden,
  onPapelera,
  onAbrir,
  onDuplicar,
  onNueva,
  onMas,
  onInvalidar,
  puedeAccion,
  soloLectura,
  revision,
  t,
}: {
  modelo: Modelo;
  pagina: Pagina | null;
  cargando: boolean;
  masCargando: boolean;
  busqueda: string;
  estado: string;
  orden: Orden | null;
  papelera: boolean;
  /** El campo por el que se acota, y cómo cambiarlo. */
  filtro?: FiltroCampo;
  onFiltro?: (f: FiltroCampo) => void;
  /** De quién son las vistas y las columnas guardadas; sin ella no se guardan. */
  persona?: { id: string; tenant?: string | undefined };
  /** La lista contestó 403 `sin_permiso`: ni está vacía ni se puede crear nada. */
  sinPermiso?: boolean;
  locale: string;
  onBuscar: (q: string) => void;
  onEstado: (e: string) => void;
  onOrden: (o: Orden | null) => void;
  onPapelera: (p: boolean) => void;
  onAbrir: (r: Registro) => void;
  onDuplicar?: (r: Registro) => void;
  onNueva: () => void;
  /** Sin permiso de escritura en su módulo: ni «Nuevo» ni importar. */
  soloLectura: boolean;
  onMas: () => void;
  /**
   * Tras una importación o un deshacer: lo cacheado de ese modelo ya no vale. Recarga
   * la lista solo si sigue abierta (lib/invalidar.ts).
   */
  onInvalidar: (clave: string) => void;
  /** Los verbos concedidos: «Deshacer» una importación pide uno de contabilidad. */
  puedeAccion: (modulo: string, verbo: string) => boolean;
  /** Sube con cada escritura: es lo que hace que el recuento no se quede viejo. */
  revision: number;
  t: Traducir;
}): JSX.Element {
  const porClave = useMemo(() => new Map(modelo.campos.map((c) => [c.clave, c])), [modelo]);
  const registros = useMemo(() => pagina?.registros ?? [], [pagina]);
  const { confirmar: confirmarLote, dialogo: dialogoLote } = useConfirm();
  const [vistaElegida, setVistaModo] = useState<ModoLista>('tabla');
  // La forma elegida se arrastra de una lista a otra, pero el tablero y el calendario solo
  // los tienen algunos modelos, y en la papelera no hay etapas que mover.
  const modos = modosDe(modelo, papelera);
  const vistaModo = modos.includes(vistaElegida) ? vistaElegida : 'tabla';
  const enTabla = vistaModo === 'tabla' || vistaModo === 'tarjetas';
  const [stats, setStats] = useState<EstadisticasModelo | null>(null);
  // Lo guardado de esta lista, en este dispositivo (lib/vistas.ts). `recuerdo` cuenta las
  // veces que se ha guardado: es lo que hace releerlo.
  const [recuerdo, setRecuerdo] = useState(0);
  const guardadas = useMemo(() => {
    const leer = (que: 'vistas' | 'columnas'): string | null =>
      persona && recuerdo >= 0 ? leerRecuerdo(claveRecuerdo(que, persona, modelo.clave)) : null;
    return { vistas: vistasDe(leer('vistas')), columnas: columnasGuardadas(leer('columnas')) };
  }, [persona, modelo.clave, recuerdo]);
  const columnas = useMemo(() => columnasVisibles(modelo, guardadas.columnas), [modelo, guardadas]);
  const recordar = (que: 'vistas' | 'columnas', valor: readonly unknown[]): boolean => {
    if (!persona) return false;
    const ok = guardarRecuerdo(claveRecuerdo(que, persona, modelo.clave), valor);
    if (ok) setRecuerdo((n) => n + 1);
    return ok;
  };
  const [dialogoLista, setDialogoLista] = useState<'filtro' | 'vistas' | 'columnas' | null>(null);
  const [recordando, setRecordando] = useState(false);
  const acotada = estado !== '' || busqueda !== '' || papelera || filtro.campo !== '';
  function restablecer(): void {
    onEstado('');
    onBuscar('');
    onPapelera(false);
    onFiltro?.(SIN_FILTRO);
  }

  // Con la búsqueda y el estado de la lista: el recuento y la suma de la barra cuentan
  // lo que se ve. Antes sumaban el modelo entero, así que «Importe acumulado» bajo una
  // lista filtrada por «Pagado» sumaba también lo pendiente.
  useEffect(() => {
    let montado = true;
    api<EstadisticasModelo>(
      `${modelo.clave}/estadisticas${consulta({
        q: busqueda || undefined,
        estado: estado || undefined,
        campo: filtro.campo || undefined,
        valor: filtro.campo ? filtro.valor : undefined,
      })}`,
    )
      .then((data) => {
        if (montado) setStats(data);
      })
      .catch(() => {
        // Fallback silencioso si no hay conexión
      });
    return () => {
      montado = false;
    };
  }, [modelo.clave, revision, busqueda, estado, filtro]);

  const colDinero = useMemo(
    () => modelo.campos.find((c) => c.tipo === 'dinero' && modelo.lista.includes(c.clave)),
    [modelo],
  );
  const totalDinero = useMemo(() => {
    if (!colDinero || registros.length === 0) return null;
    return registros.reduce((acc, r) => {
      const val = r.data[colDinero.clave];
      return acc + (typeof val === 'number' ? val : 0);
    }, 0);
  }, [colDinero, registros]);

  const [seleccionados, setSeleccionados] = useState<Set<string>>(new Set());
  // El lote actúa sobre lo marcado QUE SE VE (lib/papelera.ts): la selección sobrevive
  // a cambiar de filtro, y contarla entera ofrecía tirar o devolver filas que no están.
  const marcadas = useMemo(
    () => marcadasVisibles(seleccionados, registros),
    [seleccionados, registros],
  );
  const filasMarcadas = registros.filter((r) => marcadas.includes(r.id));
  const loteOfrece = accionesDeLote(papelera, (modelo.estados?.length ?? 0) > 0);
  // La barra de lote solo existe con selección marcada: su hook depende de ello.
  const { ref: barraLoteRef, queda: barraLoteQueda } = useScrollRestante<HTMLDivElement>(
    marcadas.length > 0,
  );
  const [ejecutandoLote, setEjecutandoLote] = useState(false);
  const aviso = useToast();

  // Importar un CSV: el mismo fichero que sale por «Exportar» vuelve a entrar,
  // y con él el de cualquier otro ERP. En las facturas recibidas entran también
  // sus facturas electrónicas, varias de una vez. El resultado se cuenta en un
  // aviso y los fallos, fila a fila, en otro: quien importa mil filas quiere
  // saber cuáles no entraron, no que «algo falló».
  //
  // ANTES DE ESCRIBIR, LA VISTA PREVIA: los CSV se mandan primero con
  // `simular=1` —el servicio hace la importación entera contra la base y la
  // deshace— y se pregunta con lo que pasaría. Y DESPUÉS, «Deshacer» en el aviso:
  // revierte los lotes que acaban de entrar (lib/importacion.ts).
  const selectorCSV = useRef<HTMLInputElement>(null);
  const [importando, setImportando] = useState(false);
  const { confirmar: confirmarImportacion, dialogo: dialogoImportacion } = useConfirm();
  async function importarFicheros(ficheros: File[]): Promise<void> {
    setImportando(true);
    try {
      const fila = (n: number, error: string): string =>
        t('list.importFailedRow', { row: n, error });
      // Cada fichero se lee por su lado: uno ilegible es un fallo más, no un
      // rechazo que tumba la importación entera sin decir nada.
      const leidos = await leerFicheros(ficheros);
      let previa;
      try {
        previa = await simularLeidos(modelo.clave, leidos, fila);
      } catch (err) {
        // Sin vista previa por un corte o un 5xx no se importa a ciegas: se dice
        // y se deja todo como estaba.
        aviso.notify({
          tone: 'danger',
          title: t('list.importPreviewFailed'),
          description: mensajeDeError(err instanceof SimulacionFallida ? err.causa : err, t),
        });
        return;
      }
      if (merecePreguntar(previa)) {
        const mensaje = [
          t('list.importPreview', {
            created: previa.creados,
            updated: previa.actualizados,
            failed: previa.fallos.length,
          }),
          ...previa.fallos.slice(0, 3),
        ].join(' · ');
        const si = await confirmarImportacion({
          titulo: t('list.importPreviewTitle'),
          mensaje,
          confirmLabel: t('list.importConfirm'),
        });
        if (!si) return;
      }

      const total = await importarLeidos(modelo.clave, leidos, fila, (err) =>
        mensajeDeError(err, t),
      );
      const lotes = total.lotes;
      aviso.notify({
        tone: total.fallos.length > 0 ? 'info' : 'success',
        title: t('list.importResult', {
          created: total.creados,
          updated: total.actualizados,
          failed: total.fallos.length,
        }),
        ...(total.ignoradas.length > 0
          ? { description: t('list.importIgnored', { columns: total.ignoradas.join(', ') }) }
          : {}),
        ...(ofrecerDeshacer(lotes, puedeAccion)
          ? {
              duration: DURACION_DESHACER,
              action: { label: t('action.undo'), onClick: () => void deshacerImportacion(lotes) },
            }
          : {}),
      });
      for (const f of total.fallos.slice(0, 5)) aviso.notify({ tone: 'danger', title: f });
      if (total.creados + total.actualizados > 0) onInvalidar(modelo.clave);
    } finally {
      setImportando(false);
    }
  }

  async function deshacerImportacion(lotes: string[]): Promise<void> {
    try {
      const r = await revertirImportaciones(lotes);
      aviso.notify({
        tone: 'success',
        title: t('list.importUndone', { deleted: r.borrados, restored: r.restaurados }),
        ...(r.intactos > 0 ? { description: t('list.importUndoKept', { n: r.intactos }) } : {}),
      });
    } catch (err) {
      aviso.notify({
        tone: 'danger',
        title: t('list.importUndoFailed'),
        description: mensajeDeError(err, t),
      });
    } finally {
      onInvalidar(modelo.clave);
    }
  }

  const todosSeleccionados = registros.length > 0 && marcadas.length === registros.length;
  // La papelera vacía tiene su propio estado (vacio.ts).
  const vacio = vacioDeLista({ papelera, estado, busqueda, campo: filtro.campo });

  function toggleTodos(): void {
    if (marcadas.length === registros.length) {
      setSeleccionados(new Set());
    } else {
      setSeleccionados(new Set(registros.map((r) => r.id)));
    }
  }

  function toggleFila(id: string, e?: MouseEvent): void {
    e?.stopPropagation();
    setSeleccionados((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  const mantenerRegistro = useLongPress<string>((id) => {
    if (!ejecutandoLote) toggleFila(id);
  });
  const { cancelar: cancelarSeleccionRegistro } = mantenerRegistro;
  useEffect(() => cancelarSeleccionRegistro(), [registros, cancelarSeleccionRegistro]);

  async function ejecutarLote(accion: AccionDeLote, nuevoEstado?: string): Promise<void> {
    if (marcadas.length === 0) return;
    setEjecutandoLote(true);
    try {
      await aplicarLote(
        aviso,
        t,
        modelo.clave,
        accion,
        marcadas,
        // Olvida la caché del modelo y vuelve a pedir la lista abierta: lo devuelto o
        // tirado deja de verse (en Fyne, `recargarModelo`).
        () => onInvalidar(modelo.clave),
        nuevoEstado,
      );
      setSeleccionados(new Set());
    } catch (err) {
      aviso.notify({
        tone: 'danger',
        title: mensajeDeError(err, t),
      });
    } finally {
      setEjecutandoLote(false);
    }
  }

  return (
    <div class="mx-auto max-w-5xl space-y-4 px-6 py-6" aria-busy={cargando}>
      {/* UNA FILA QUE SALTA, y no `flex-col` + `sm:flex-row`. El punto de corte mira la
          VENTANA, pero con la ficha abierta a la lista le queda una fracción: a 880 px
          eran 278, la cabecera seguía en fila, el título se partía palabra a palabra
          encima del buscador y la barra acababa debajo del panel. Así cabe con
          cualquier ancho: si título y barra no caben juntos, la barra baja. Medido en
          producción a 1440, 1280, 1024 y 880, con y sin ficha: nada tapado ni partido. */}
      <header class="border-border flex flex-wrap items-center justify-between gap-3 border-b pb-3">
        <div class="mr-auto min-w-0">
          <div class="flex flex-wrap items-center gap-2">
            <h1 class="text-text sytue-h4">{modelo.etiqueta}</h1>
            <Badge tone="neutral">
              {/* El servicio cuenta lo que no está en la papelera: ahí se dice lo que se ve. */}
              {stats && !papelera
                ? t('list.recordsLoaded', { count: stats.filtrados ?? stats.total })
                : t('list.recordsLoaded', { count: registros.length })}
            </Badge>
            {!papelera && stats?.suma_dinero !== undefined && stats.suma_dinero > 0 ? (
              <Badge tone="info">
                {t('list.summaryTotal', {
                  amount: formatearDinero(stats.suma_dinero, locale),
                })}
              </Badge>
            ) : totalDinero !== null && colDinero ? (
              <Badge tone="info">
                {t('list.summaryTotal', { amount: formatearDinero(totalDinero, locale) })}
              </Badge>
            ) : null}
          </div>
        </div>

        {/* `flex-wrap`: lo que no cabe salta de fila; los botones ya no parten su rótulo.
            En el teléfono la barra ocupa la fila entera y el buscador encoge hasta lo que
            dejan los botones: con sus 176 px fijos, «Nuevo» —la acción principal— bajaba
            solo a una segunda línea. */}
        <div class="flex flex-wrap items-center gap-2 max-sm:w-full">
          {/* Con la lupa, como el buscador de la app nativa y los del resto de la suite. */}
          <span class="relative min-w-0 max-sm:flex-1">
            <Icon
              name="search"
              size={14}
              class="text-text-subtle pointer-events-none absolute top-1/2 left-2.5 -translate-y-1/2"
            />
            <input
              type="search"
              value={busqueda}
              onInput={(e) => onBuscar((e.target as HTMLInputElement).value)}
              placeholder={t('list.searchPlaceholder')}
              aria-label={t('list.searchPlaceholder')}
              // `pointer-coarse:min-h-…`: con el dedo, 44 como «Descargar» y «Nuevo» a su
              // lado (el suelo de los campos de Form.tsx); se quedaba en 32.
              class="sytue-focus-ring border-border bg-surface text-text placeholder-text-subtle marco:border-border-subtle marco:bg-surface-raised w-44 rounded-md border py-1.5 pr-3 pl-8 text-sm max-sm:w-full pointer-coarse:min-h-[max(44px,2.75rem)]"
            />
          </span>

          <div
            role="group"
            aria-label={t('list.viewOptions')}
            // En el teléfono la tabla y las tarjetas son lo mismo: solo se elige si hay más.
            class={cx(
              'border-border bg-surface-raised rounded-md border p-0.5 sm:inline-flex',
              modos.length > 2 ? 'inline-flex' : 'hidden',
            )}
          >
            {modos.map((modo) => (
              <button
                key={modo}
                type="button"
                onClick={() => {
                  setVistaModo(modo);
                  // El lote es de las filas marcadas, y en estas dos formas no se marcan. El
                  // tablero, además, ya enseña todas las etapas: acotarlo a una no dice nada.
                  if (modo === 'tablero' || modo === 'calendario') setSeleccionados(new Set());
                  if (modo === 'tablero') onEstado('');
                }}
                aria-pressed={vistaModo === modo}
                title={t(MODOS_LISTA[modo].rotulo)}
                class={cx(
                  'sytue-focus-ring min-h-[24px] items-center gap-1 rounded px-2.5 py-1 text-xs font-medium whitespace-nowrap transition-colors pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[44px]',
                  modo === 'tarjetas' ? 'hidden sm:inline-flex' : 'inline-flex justify-center',
                  vistaModo === modo
                    ? 'bg-selected text-text font-semibold shadow-xs'
                    : 'text-text-muted hover:text-text',
                )}
              >
                <Icon name={MODOS_LISTA[modo].icono} size={13} />
                <span class={modos.length > 2 ? 'max-lg:sr-only' : ''}>
                  {t(MODOS_LISTA[modo].rotulo)}
                </span>
              </button>
            ))}
          </div>

          {/* En móvil solo el icono: «Exportar CSV» partía en dos líneas y
              empujaba «Nuevo» fuera de la fila. El rótulo sigue en `title`. */}
          <Button
            variant="secondary"
            size="sm"
            title={t('list.exportCsv')}
            href={withBase(
              baseDeLaApp(),
              // En el orden de la lista: quien ordena por importe y exporta espera el
              // fichero en ese orden, no en el de alta.
              `/api/${modelo.clave}/export${consulta({
                ...parametrosDeLista({ busqueda, estado, orden, papelera: false, filtro }),
              })}`,
            )}
          >
            <Icon name="download" size={14} class="sm:mr-1" />
            <span class="hidden sm:inline">{t('list.exportCsv')}</span>
          </Button>
          {soloLectura ? null : (
            <>
              <input
                ref={selectorCSV}
                type="file"
                accept={
                  modelo.recibe ? '.csv,text/csv,.xml,application/xml,text/xml' : '.csv,text/csv'
                }
                multiple={modelo.recibe}
                class="hidden"
                onChange={(e) => {
                  const ficheros = [...(e.currentTarget.files ?? [])];
                  e.currentTarget.value = '';
                  if (ficheros.length > 0) void importarFicheros(ficheros);
                }}
              />
              {dialogoImportacion}
              <Button
                variant="secondary"
                size="sm"
                title={modelo.recibe ? t('list.importInvoicesHint') : t('list.importHint')}
                loading={importando}
                onClick={() => selectorCSV.current?.click()}
              >
                <Icon name="upload" size={14} class="sm:mr-1" />
                <span class="hidden sm:inline">
                  {modelo.recibe ? t('list.importInvoices') : t('list.import')}
                </span>
              </Button>
              <Button variant="primary" size="sm" onClick={onNueva}>
                <Icon name="plus" size={14} class="mr-1" />
                {t('action.new')}
              </Button>
            </>
          )}
        </div>
      </header>

      {/* Barra de Acciones en Lote (Estilo Odoo). En móvil, UNA fila que se
          desplaza de lado (ver scrollX.ts): envolver robaba dos filas al listado. */}
      {marcadas.length > 0 ? (
        <div
          data-scroll-x
          ref={barraLoteRef}
          class={cx(
            'bg-surface-raised border-border rounded-card flex flex-wrap items-center justify-between gap-3 border px-4 py-2.5 shadow-sm',
            FILA_UNICA_EN_MOVIL,
            barraLoteQueda && MASCARA_SCROLL_X,
          )}
        >
          <div class="flex items-center gap-2">
            <Badge tone="info">{t('list.selectedCount', { n: String(marcadas.length) })}</Badge>
            <Button variant="ghost" size="xs" onClick={() => setSeleccionados(new Set())}>
              {t('list.deselect')}
            </Button>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            {/* En la papelera no se cambia el estado (el lote no toca lo borrado): se devuelve. */}
            {loteOfrece.cambiarEstado && modelo.estados ? (
              <div class="flex items-center gap-1">
                <span class="text-text-subtle text-xs">{t('list.batchState')}:</span>
                <select
                  class="sytue-focus-ring border-border bg-surface text-text rounded px-2 py-1 text-xs pointer-coarse:min-h-[max(44px,2.75rem)]"
                  onChange={(e) => {
                    const target = (e.target as HTMLSelectElement).value;
                    if (target) {
                      void ejecutarLote('estado', target);
                      (e.target as HTMLSelectElement).value = '';
                    }
                  }}
                  disabled={ejecutandoLote}
                >
                  <option value="">{t('relation.choose')}</option>
                  {modelo.estados.map((st) => (
                    <option key={st.valor} value={st.valor}>
                      {st.etiqueta}
                    </option>
                  ))}
                </select>
              </div>
            ) : null}

            <Button
              variant="secondary"
              size="xs"
              href={withBase(
                baseDeLaApp(),
                `/api/${modelo.clave}/export?ids=${marcadas.join(',')}`,
              )}
            >
              <Icon name="download" size={12} class="mr-1" />
              {t('list.exportCsv')}
            </Button>

            {modelo.clave === 'factura_venta' &&
            !papelera &&
            !soloLectura &&
            reclamables(filasMarcadas).length > 0 ? (
              <Button
                variant="secondary"
                size="xs"
                aria-haspopup="dialog"
                onClick={() => setRecordando(true)}
              >
                <Icon name="bell" size={12} class="mr-1" />
                {t('remind.batch')}
              </Button>
            ) : null}

            {loteOfrece.accion === 'restaurar' ? (
              // Dentro de la papelera, la acción es DEVOLVER (lib/papelera.ts): tirar lo ya
              // tirado no hacía nada y su «Deshacer» sacaba de aquí lo que ya estaba.
              <Button
                variant="secondary"
                size="xs"
                onClick={() => void ejecutarLote('restaurar')}
                disabled={ejecutandoLote}
              >
                {t('action.restore')}
              </Button>
            ) : (
              <Button
                variant="danger-ghost"
                size="xs"
                // El diálogo de la suite, de peligro, y no `window.confirm`: el nativo salía
                // con el título del navegador, sin tono y sin foco atrapado (Fyne ya lo hacía).
                onClick={() => {
                  void confirmarLote({
                    titulo: t('list.batchDelete'),
                    mensaje: t('list.batchDeleteConfirm', { n: String(marcadas.length) }),
                    confirmLabel: t('list.batchDelete'),
                    tone: 'danger',
                  }).then((si) => {
                    if (si) void ejecutarLote('borrar');
                  });
                }}
                disabled={ejecutandoLote}
              >
                {t('list.batchDelete')}
              </Button>
            )}
            {dialogoLote}
          </div>
        </div>
      ) : null}

      <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
        <div
          role="group"
          aria-label={t('list.filterByStatus')}
          class="flex flex-wrap items-center gap-1 text-xs"
        >
          {modelo.estados && modelo.estados.length > 0 && vistaModo !== 'tablero' ? (
            <>
              <span class="text-text-subtle mr-1">{t('list.filterByStatus')}:</span>
              <FiltroEstado activo={estado === ''} onClick={() => onEstado('')}>
                {stats ? `${t('list.all')} (${stats.total})` : t('list.all')}
              </FiltroEstado>
              {modelo.estados.map((e) => {
                const cuenta = stats?.por_estado[e.valor];
                const texto = cuenta !== undefined ? `${e.etiqueta} (${cuenta})` : e.etiqueta;
                return (
                  <FiltroEstado
                    key={e.valor}
                    activo={estado === e.valor}
                    onClick={() => onEstado(e.valor)}
                  >
                    {texto}
                  </FiltroEstado>
                );
              })}
            </>
          ) : null}
          <span class={modelo.estados?.length ? 'ml-2' : ''}>
            <FiltroEstado activo={papelera} onClick={() => onPapelera(!papelera)}>
              {t('list.trash')}
            </FiltroEstado>
          </span>
        </div>

        <div class="flex flex-wrap items-center gap-1">
          <FiltroPuesto modelo={modelo} filtro={filtro} t={t} onFiltro={(f) => onFiltro?.(f)} />
          {onFiltro ? (
            <Button
              size="xs"
              variant="ghost"
              aria-haspopup="dialog"
              onClick={() => setDialogoLista('filtro')}
            >
              {t('list.filterByField')}
            </Button>
          ) : null}
          {persona ? (
            <>
              <Button
                size="xs"
                variant="ghost"
                aria-haspopup="dialog"
                onClick={() => setDialogoLista('vistas')}
              >
                {t('views.title')}
              </Button>
              {vistaModo === 'calendario' ? null : (
                <Button
                  size="xs"
                  variant="ghost"
                  aria-haspopup="dialog"
                  onClick={() => setDialogoLista('columnas')}
                >
                  {t('columns.title')}
                </Button>
              )}
            </>
          ) : null}
          {acotada ? (
            <Button size="xs" variant="ghost" onClick={restablecer}>
              {t('action.resetView')}
            </Button>
          ) : null}
        </div>
      </div>
      {dialogoLista === 'filtro' && onFiltro ? (
        <DialogoFiltro
          modelo={modelo}
          filtro={filtro}
          locale={locale}
          t={t}
          onCerrar={() => setDialogoLista(null)}
          onFiltro={(f) => {
            onFiltro(f);
            setDialogoLista(null);
          }}
        />
      ) : null}
      {dialogoLista === 'vistas' ? (
        <DialogoVistas
          vistas={guardadas.vistas}
          actual={{
            q: busqueda,
            estado,
            orden: orden?.campo ?? '',
            asc: orden?.asc ?? false,
            filtro,
          }}
          t={t}
          onCerrar={() => setDialogoLista(null)}
          onAplicar={(guardada) => {
            const v = vistaAplicable(guardada, modelo);
            onPapelera(false);
            onBuscar(v.q);
            onEstado(v.estado);
            onOrden(v.orden ? { campo: v.orden, asc: v.asc } : null);
            onFiltro?.(v.filtro);
            if (v.estado && vistaModo === 'tablero') setVistaModo('tabla');
            setDialogoLista(null);
          }}
          onVistas={(vs) => recordar('vistas', vs)}
        />
      ) : null}
      {dialogoLista === 'columnas' ? (
        <DialogoColumnas
          modelo={modelo}
          visibles={columnas}
          t={t}
          onCerrar={() => setDialogoLista(null)}
          onColumnas={(cs) => recordar('columnas', cs)}
        />
      ) : null}
      {recordando ? (
        <RecordatoriosLote
          marcadas={filasMarcadas}
          etiquetas={pagina?.etiquetas ?? {}}
          locale={locale}
          t={t}
          onCerrar={(todas) => {
            setRecordando(false);
            if (todas) setSeleccionados(new Set());
          }}
        />
      ) : null}

      {cargando && registros.length === 0 ? (
        <EsqueletoLista columnas={columnas.length} />
      ) : sinPermiso ? (
        <EmptyState
          title={t('error.sinPermiso.titulo')}
          description={t('error.sinPermiso')}
          icon="lock"
        />
      ) : registros.length === 0 ? (
        <EmptyState
          title={t(vacio.titulo)}
          {...(vacio.pista ? { description: t(vacio.pista, { action: t('action.new') }) } : {})}
          icon={vacio.icono}
          action={
            vacio.accion === 'limpiar' ? (
              <Button variant="secondary" size="sm" onClick={restablecer}>
                {t('action.resetView')}
              </Button>
            ) : soloLectura ? undefined : (
              <Button variant="primary" size="sm" onClick={onNueva}>
                {t('action.new')}
              </Button>
            )
          }
        />
      ) : vistaModo === 'tablero' ? (
        <TableroEtapas
          modelo={modelo}
          acotado={{
            ...parametrosDeLista({ busqueda, estado: '', orden, papelera: false, filtro }),
          }}
          porEstado={stats?.por_estado}
          columnas={columnas}
          soloLectura={soloLectura}
          revision={revision}
          locale={locale}
          t={t}
          onAbrir={onAbrir}
          onMovido={() => onInvalidar(modelo.clave)}
        />
      ) : vistaModo === 'calendario' ? (
        <CalendarioRegistros
          modelo={modelo}
          acotado={parametrosDeLista({ busqueda, estado, orden: null, papelera: false, filtro })}
          revision={revision}
          locale={locale}
          t={t}
          onAbrir={onAbrir}
        />
      ) : vistaModo === 'tarjetas' ? (
        <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {registros.map((r) => (
            <Card
              key={r.id}
              class={cx(
                'hover:border-border-strong flex cursor-pointer flex-col justify-between p-4 transition-colors',
                seleccionados.has(r.id) && 'border-primary bg-selected',
              )}
              onPointerDown={(e) => mantenerRegistro.iniciar(e, r.id)}
              onClickCapture={mantenerRegistro.onClickCapture}
              onContextMenuCapture={mantenerRegistro.onContextMenuCapture}
              onClick={() => onAbrir(r)}
            >
              <div>
                <div class="mb-2 flex items-start justify-between gap-2">
                  <div class="flex items-center gap-2">
                    <Checkbox
                      checked={seleccionados.has(r.id)}
                      onClick={(e) => e.stopPropagation()}
                      onChange={(e) => toggleFila(r.id, e as unknown as MouseEvent)}
                      aria-label={nombreDe(r)}
                      class="border-border text-primary cursor-pointer rounded"
                    />
                    <span class="text-text-muted font-mono text-xs">{r.ref || '—'}</span>
                  </div>
                  {r.estado ? (
                    <span class="flex flex-wrap gap-1">
                      <Badge tone={tonoDeEstado(r.estado)}>
                        {modelo.estados?.find((e) => e.valor === r.estado)?.etiqueta ?? r.estado}
                      </Badge>
                      <InsigniaVencida r={r} t={t} />
                    </span>
                  ) : null}
                </div>
                <h3 class="text-text mb-2 text-sm font-semibold">{nombreDe(r)}</h3>
                <div class="text-text-muted mb-4 space-y-1 text-xs">
                  {columnas
                    .filter((col) => col !== 'ref' && col !== 'estado')
                    .slice(0, 3)
                    .map((col) => {
                      const campo = porClave.get(col);
                      if (!campo) return null;
                      const v = celda(campo, r.data[col], locale, pagina?.etiquetas ?? {});
                      if (v === '—') return null;
                      return (
                        <div key={col} class="flex items-center justify-between gap-2">
                          <span class="text-text-subtle">{campo.etiqueta}:</span>
                          <span
                            class={
                              campo.tipo === 'dinero'
                                ? 'text-text font-medium tabular-nums'
                                : 'text-text'
                            }
                          >
                            {v}
                          </span>
                        </div>
                      );
                    })}
                </div>
              </div>
              <div class="border-border mt-auto flex items-center justify-between gap-2 border-t pt-3">
                {onDuplicar ? (
                  <Button
                    size="xs"
                    variant="ghost"
                    type="button"
                    onClick={(e) => {
                      e.stopPropagation();
                      onDuplicar(r);
                    }}
                    title={t('action.duplicateDraft')}
                  >
                    {t('action.duplicate')}
                  </Button>
                ) : (
                  <span />
                )}
                <Button
                  size="xs"
                  variant="secondary"
                  type="button"
                  onClick={(e) => {
                    e.stopPropagation();
                    onAbrir(r);
                  }}
                >
                  {t('action.open')}
                </Button>
              </div>
            </Card>
          ))}
        </div>
      ) : (
        <>
          {/* `@container`: las celdas que no se parten (referencia, cifras, fechas) solo
              dejan de hacerlo cuando la TABLA mide 768 o más, no la ventana. Con la ficha
              abierta al lado le quedan unos 700 y ahí todo en una línea no cabe: sacaba
              «Duplicar» fuera de la caja. */}
          <div class="border-border bg-surface rounded-card @container overflow-x-auto border shadow-xs max-md:hidden">
            <table class="w-full border-collapse text-sm">
              <thead>
                {/* La cabecera del Table de @sytue/ui: blanca, con los rótulos en tinta
                    y negrita. */}
                <tr class="border-border bg-surface border-b">
                  <th scope="col" class="w-10 px-3 py-2.5 text-center">
                    <Checkbox
                      checked={todosSeleccionados}
                      onChange={toggleTodos}
                      aria-label={t('list.all')}
                      class="border-border text-primary cursor-pointer rounded"
                    />
                  </th>
                  {columnas.map((col) => {
                    const campo = porClave.get(col);
                    const rotulo =
                      col === 'ref'
                        ? '#'
                        : col === 'estado'
                          ? t('list.status')
                          : (campo?.etiqueta ?? col);
                    const activa = orden?.campo === col;
                    return (
                      <th
                        key={col}
                        scope="col"
                        aria-sort={activa ? (orden.asc ? 'ascending' : 'descending') : 'none'}
                        class={cx(
                          'sytue-overline text-text-muted px-3 py-2.5',
                          campo && alineadoDerecha(campo.tipo) ? 'text-right' : 'text-left',
                        )}
                      >
                        <button
                          type="button"
                          onClick={() =>
                            onOrden(
                              !activa
                                ? { campo: col, asc: false }
                                : orden.asc
                                  ? null
                                  : { campo: col, asc: true },
                            )
                          }
                          class="sytue-focus-ring hover:text-text -mx-1 inline-flex items-center rounded px-1"
                        >
                          {rotulo || t('list.sortBy')}
                          <span
                            aria-hidden="true"
                            class="text-indicator ml-1 inline-block w-2 font-mono"
                          >
                            {activa ? (orden.asc ? '↑' : '↓') : ''}
                          </span>
                        </button>
                      </th>
                    );
                  })}
                  {onDuplicar ? <th scope="col" class="w-16 px-2 py-2.5" /> : null}
                </tr>
              </thead>
              <tbody class="divide-border-subtle divide-y">
                {registros.map((r) => {
                  const seleccionado = seleccionados.has(r.id);
                  return (
                    <tr
                      key={r.id}
                      onPointerDown={(e) => mantenerRegistro.iniciar(e, r.id)}
                      onClickCapture={mantenerRegistro.onClickCapture}
                      onContextMenuCapture={mantenerRegistro.onContextMenuCapture}
                      tabIndex={0}
                      onClick={() => onAbrir(r)}
                      onKeyDown={(e) => {
                        if (e.target !== e.currentTarget) return;
                        if (e.key === 'Enter' || e.key === ' ') {
                          e.preventDefault();
                          onAbrir(r);
                        }
                      }}
                      class={cx(
                        'sytue-focus-ring-inset hover:bg-bg-subtle cursor-pointer transition-colors',
                        seleccionado && 'bg-surface-raised',
                      )}
                    >
                      <td class="w-10 px-3 py-2.5 text-center">
                        <Checkbox
                          checked={seleccionado}
                          onClick={(e) => e.stopPropagation()}
                          onChange={(e) => toggleFila(r.id, e as unknown as MouseEvent)}
                          aria-label={nombreDe(r)}
                          class="border-border text-primary cursor-pointer rounded"
                        />
                      </td>
                      {columnas.map((col) => {
                        if (col === 'ref') {
                          return (
                            <td
                              key={col}
                              class="text-text-muted px-3 py-2.5 font-mono text-xs @3xl:whitespace-nowrap"
                            >
                              {r.ref || '—'}
                            </td>
                          );
                        }
                        if (col === 'estado') {
                          const etiqueta =
                            modelo.estados?.find((e) => e.valor === r.estado)?.etiqueta ?? r.estado;
                          return (
                            <td key={col} class="px-3 py-2.5">
                              {etiqueta ? (
                                <span class="inline-flex flex-wrap gap-1">
                                  <Badge tone={tonoDeEstado(r.estado)}>{etiqueta}</Badge>
                                  <InsigniaVencida r={r} t={t} />
                                </span>
                              ) : null}
                            </td>
                          );
                        }
                        const campo = porClave.get(col);
                        return (
                          <td
                            key={col}
                            class={cx(
                              campo && alineadoDerecha(campo.tipo)
                                ? 'text-text px-3 py-2.5 text-right font-mono tabular-nums'
                                : 'text-text px-3 py-2.5',
                              campo && enUnaLinea(campo.tipo) && '@3xl:whitespace-nowrap',
                            )}
                          >
                            {campo
                              ? celda(campo, r.data[col], locale, pagina?.etiquetas ?? {})
                              : '—'}
                          </td>
                        );
                      })}
                      {onDuplicar ? (
                        <td class="px-2 py-2.5 text-right">
                          <Button
                            size="xs"
                            variant="ghost"
                            type="button"
                            onClick={(e) => {
                              e.stopPropagation();
                              onDuplicar(r);
                            }}
                            title={t('action.duplicateDraft')}
                          >
                            {t('action.duplicate')}
                          </Button>
                        </td>
                      ) : null}
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>

          {/* EN MÓVIL, TARJETAS RESUMEN. Sin casillas a la vista: en el teléfono no
              caben y el gesto del lote es mantener pulsada la fila (como en la tabla, las
              tarjetas y la lista de Fyne). Con algo ya marcado sí aparece la casilla de
              cada fila, para sumar o quitar con un toque sin perder la pulsación normal,
              que sigue abriendo la ficha. */}
          <ul class="divide-border-subtle divide-y md:hidden">
            {registros.map((r) => {
              const seleccionado = seleccionados.has(r.id);
              return (
                <li
                  key={r.id}
                  class={cx('flex items-stretch', seleccionado && 'bg-surface-raised')}
                >
                  {marcadas.length > 0 ? (
                    <label class="grid min-h-[44px] min-w-[44px] shrink-0 cursor-pointer place-items-center">
                      <Checkbox
                        checked={seleccionado}
                        disabled={ejecutandoLote}
                        onChange={() => toggleFila(r.id)}
                        aria-label={nombreDe(r)}
                        class="border-border text-primary cursor-pointer rounded"
                      />
                    </label>
                  ) : null}
                  <button
                    type="button"
                    onPointerDown={(e) => mantenerRegistro.iniciar(e, r.id)}
                    onClickCapture={mantenerRegistro.onClickCapture}
                    onContextMenuCapture={mantenerRegistro.onContextMenuCapture}
                    onClick={() => onAbrir(r)}
                    class="sytue-focus-ring hover:bg-bg-subtle min-w-0 flex-1 px-2 py-3 text-left transition-colors"
                  >
                    <span class="flex items-baseline gap-2">
                      <span class="text-text mr-auto truncate text-sm font-semibold">
                        {nombreDe(r)}
                      </span>
                      {r.estado ? (
                        <Badge tone={tonoDeEstado(r.estado)}>
                          {modelo.estados?.find((e) => e.valor === r.estado)?.etiqueta ?? r.estado}
                        </Badge>
                      ) : null}
                      <InsigniaVencida r={r} t={t} />
                    </span>
                    <span class="text-text-muted mt-1 flex flex-wrap gap-x-3 text-xs">
                      {columnas
                        .filter((col) => col !== 'estado' && col !== 'ref')
                        .map((col) => porClave.get(col))
                        .filter((campo): campo is Campo => campo !== undefined)
                        .map((campo) => {
                          const v = celda(
                            campo,
                            r.data[campo.clave],
                            locale,
                            pagina?.etiquetas ?? {},
                          );
                          return v === '—' ? null : (
                            <span key={campo.clave}>
                              <span class="text-text-subtle">{campo.etiqueta}: </span>
                              <span class="text-text font-medium">{v}</span>
                            </span>
                          );
                        })}
                    </span>
                  </button>
                </li>
              );
            })}
          </ul>
        </>
      )}

      {registros.length > 0 && enTabla ? (
        <footer class="mt-4 flex items-center gap-3">
          <span class="text-text-subtle text-xs">
            {t('list.showing', { n: String(registros.length) })}
          </span>
          {pagina?.siguiente ? (
            <Button variant="secondary" size="sm" onClick={onMas} loading={masCargando}>
              {t('action.more')}
            </Button>
          ) : null}
        </footer>
      ) : null}
    </div>
  );
}

/**
 * «Vencida · 12 d» junto al estado de una factura abierta cuyo vencimiento ya pasó
 * (`vencimiento.ts`). Nada en la que no lo está: «Confirmado» decía lo mismo de la que
 * vence mañana que de la que lleva tres meses sin cobrarse.
 */
export function InsigniaVencida({ r, t }: { r: Registro; t: Traducir }): JSX.Element | null {
  const dias = diasVencida(r);
  return dias > 0 ? (
    <Badge tone="danger" data-vencida={dias}>
      {t('due.overdue', { n: dias })}
    </Badge>
  ) : null;
}

// ---------------------------------------------------------------------------

/**
 * La ficha: un formulario generado de los campos que declara el modelo.
 *
 * Va en un panel lateral y no en un diálogo modal a pantalla completa: la lista
 * sigue visible detrás, así que se ve en qué se está trabajando y cerrar no
 * desorienta. Un solo botón principal.
 */
export function Ficha({
  modelo,
  registro,
  semilla,
  etiquetas,
  locale,
  onCambios,
  onCerrar,
  onDuplicar,
  onConvertido,
  onGuardado,
  onInvalidar,
  onAbrirRegistro,
  etiquetaEstado,
  enPapelera,
  facturae,
  requisitos,
  soloLectura,
  pais = '',
  modelos = [],
  onAnterior,
  onSiguiente,
  onVerTodos,
  onTareas,
  t,
}: {
  modelo: Modelo;
  registro: Registro | null;
  /** De dónde copiar los valores al CREAR. Nulo al crear en blanco. */
  semilla: Registro | null;
  etiquetas: Record<string, string>;
  locale: Locale;
  /** Si lo escrito difiere de con lo que nació la ficha; al desmontarse, `false`. */
  onCambios?: (sucia: boolean) => void;
  onCerrar: () => void;
  onDuplicar: (r: Registro) => void;
  onConvertido: (r: Registro) => void;
  /** La ficha está abierta desde la papelera: lo que procede es restaurar. */
  enPapelera: boolean;
  /** La organización es española: la factura emitida sale también como Facturae. */
  facturae: boolean;
  /** Lo que tiene que llevar una factura válida, para los documentos con factura. */
  requisitos: RequisitosFactura | null;
  soloLectura: boolean;
  /** El país de la organización: con qué prefijo puede estar guardado un NIF. */
  pais?: string;
  /** Los modelos que esta persona puede abrir, para lo que apunta a este registro. */
  modelos?: readonly Modelo[];
  /** La fila de al lado en la lista de detrás. Nulo: no hay. Sin dar: no viene de una lista. */
  onAnterior?: (() => void) | null;
  onSiguiente?: (() => void) | null;
  /** La lista de otro modelo acotada a lo de este registro. */
  onVerTodos?: (modelo: Modelo, filtro: FiltroCampo) => void;
  /** Algo cambió en las tareas (el contador de la barra lateral). */
  onTareas: () => void;
  onGuardado: () => void;
  /** El «Deshacer» del borrado: refresca el modelo sin cerrar la ficha que haya. */
  onInvalidar: (clave: string) => void;
  /** Abre otro registro (una factura del estado de cuenta de un contacto). */
  onAbrirRegistro?: (modelo: string, id: string) => void;
  /** El nombre de un estado de otro modelo, en el idioma de quien mira. */
  etiquetaEstado?: (modelo: string, estado: string) => string;
  t: Traducir;
}): JSX.Element {
  const altas = useContext(AltasContext);
  useMobileBack(true, onCerrar, { nivel: 2 });
  // `registro ?? semilla`: al duplicar se copian los VALORES pero no la
  // identidad. El documento nuevo no hereda ni el id ni la referencia —esa la
  // asigna la secuencia al guardar—, así que sale como lo que es: otro
  // documento, no una copia del mismo.
  const [iniciales] = useState<Record<string, string>>(() =>
    valoresIniciales(modelo, registro ?? semilla),
  );
  const [valores, setValores] = useState<Record<string, string>>(iniciales);
  // Lo que se perdería al cerrar: quien la cierra pregunta antes (lib/cambios.ts).
  const sucia = useMemo(() => hayCambios(iniciales, valores), [iniciales, valores]);
  useAvisoAlSalir(sucia);
  useEffect(() => {
    onCambios?.(sucia);
  }, [onCambios, sucia]);
  useEffect(() => () => onCambios?.(false), [onCambios]);
  // El nombre legible de cada relación. Arranca con lo que resolvió la lista y
  // se completa al elegir en el selector: sin esto, acabar de elegir un cliente
  // dejaba el control enseñando un identificador hasta recargar.
  const [rotulos, setRotulos] = useState<Record<string, string>>(etiquetas);
  const [guardando, setGuardando] = useState(false);
  // La barra de estado/flujo, para el aviso de que queda contenido a la derecha.
  const { ref: barraEstadoRef, queda: barraEstadoQueda } = useScrollRestante<HTMLDivElement>();
  const [rellenando, setRellenando] = useState(false);
  const [aviso, setAviso] = useState('');
  const [fallo, setFallo] = useState('');
  // El asiento contestó 409 `requiere_aprobacion`: en vez de dejar el error a
  // secas, se ofrece pedirla desde aquí mismo.
  const [faltaAprobacion, setFaltaAprobacion] = useState(false);
  // Los asientos que generó ESTE documento. Solo para los modelos que llevan
  // libro, y solo si el documento ya existe: una factura sin guardar no ha
  // generado nada todavía.
  const [asientos, setAsientos] = useState<Asiento[]>([]);
  // Sube con cada documento subido: sus tareas se vuelven a pedir (una subida puede
  // haber cerrado la de «sube la factura»).
  const [docs, setDocs] = useState(0);
  // El diálogo de enviar la factura por correo, y cuántas han salido (refresca el
  // historial, donde queda apuntado el envío).
  const [enviarAbierto, setEnviarAbierto] = useState(false);
  /** El diálogo de envío abierto como recordatorio de pago de una factura vencida. */
  const [recordarAbierto, setRecordarAbierto] = useState(false);
  const [enviadas, setEnviadas] = useState(0);
  // Qué campo falló, para pintarlo DEBAJO de él. El 422 del servicio los trae
  // uno a uno; antes se aplastaban en una frase única arriba del formulario y
  // quien rellenaba diez campos tenía que releerlos todos para dar con los dos
  // malos.
  const [errores, setErrores] = useState<Record<string, string>>({});
  const [estadoActual, setEstadoActual] = useState<string>(
    registro?.estado || modelo.estados?.[0]?.valor || '',
  );

  async function convertir(): Promise<void> {
    if (!registro || guardando) return;
    setGuardando(true);
    setFallo('');
    try {
      const r = await api<Registro>(`${modelo.clave}/${registro.id}/convertir`, { method: 'POST' });
      onConvertido(r);
    } catch (err) {
      setFallo(mensajeDeError(err, t));
    } finally {
      setGuardando(false);
    }
  }

  /**
   * La rectificativa de una factura emitida: el servicio deja un BORRADOR con las cifras en
   * negativo, y se enseña para revisarlo. Ni se confirma, ni se asienta, ni se registra.
   */
  async function rectificar(): Promise<void> {
    if (!registro || guardando) return;
    setGuardando(true);
    setFallo('');
    try {
      const ref = registro.ref || nombreDe(registro);
      const ya = await api<Pagina>(
        `factura_venta${consulta({ campo: 'rectifica', valor: registro.id, limite: 5 })}`,
      );
      const otras = (ya.registros ?? []).map((r) => r.ref || nombreDe(r));
      const si = await confirmar({
        titulo: t('rectify.action'),
        mensaje: [
          ...(otras.length > 0 ? [t('rectify.already', { list: otras.join(', ') })] : []),
          t('rectify.confirm', { ref }),
        ].join(' '),
        confirmLabel: t('rectify.create'),
        ...(otras.length > 0 ? { tone: 'danger' as const } : {}),
      });
      if (!si) return;
      const r = await api<Registro>(`factura_venta/${registro.id}/rectificar`, {
        method: 'POST',
        body: JSON.stringify({ fecha: hoyISO() }),
      });
      aviso2.notify({ tone: 'success', title: t('rectify.created') });
      onInvalidar(modelo.clave);
      onConvertido(r);
    } catch (err) {
      setFallo(mensajeDeError(err, t));
    } finally {
      setGuardando(false);
    }
  }

  async function cambiarEstadoFicha(nuevoEstado: string): Promise<void> {
    if (!registro) return;
    setGuardando(true);
    setFallo('');
    try {
      const actualizado = await api<Registro>(`${modelo.clave}/${registro.id}/estado`, {
        method: 'POST',
        body: JSON.stringify({ estado: nuevoEstado }),
      });
      // Sin escribir sobre `registro`, que es del padre: `onGuardado` cierra la ficha
      // y vuelve a pedir la lista, que ya trae el estado nuevo.
      setEstadoActual(actualizado.estado || nuevoEstado);
      const nombreEstado =
        modelo.estados?.find((e) => e.valor === nuevoEstado)?.etiqueta ?? nuevoEstado;
      aviso2.notify({ tone: 'success', title: t('form.stateUpdated', { status: nombreEstado }) });
      onGuardado();
    } catch (err) {
      setFallo(mensajeDeError(err, t));
    } finally {
      setGuardando(false);
    }
  }
  // El diálogo de la suite y no `window.prompt`: pide el motivo con el mismo
  // aspecto, el mismo foco y la misma accesibilidad que el resto.
  const { preguntar, dialogo } = usePrompt();
  const { confirmar, dialogo: dialogoConfirmar } = useConfirm();
  // Guardar cerraba el panel sin decir nada: quedabas mirando la lista sin saber
  // si había entrado. El aviso es la única confirmación de que pasó algo.
  const aviso2 = useToast();

  const cargarAsientos = useCallback(() => {
    if (!modelo.contable || !registro) return;
    api<{ asientos: Asiento[] | null }>(`${modelo.clave}/${registro.id}/asientos`)
      .then((r) => setAsientos(r.asientos ?? []))
      // Un fallo aquí no puede romper la ficha: el documento se sigue pudiendo
      // leer y editar aunque su contabilidad no se haya podido consultar.
      .catch(() => setAsientos([]));
  }, [modelo, registro]);

  useEffect(() => {
    cargarAsientos();
  }, [cargarAsientos]);
  const panel = useRef<HTMLFormElement | null>(null);
  // Ctrl+S (⌘S) guarda la ficha, también con el cursor en un campo: es justo donde se
  // pulsa. Sin esto el navegador ofrecía «Guardar página como…» y lo escrito seguía sin
  // guardar. Con otra capa delante (un diálogo) la tecla es suya.
  useEffect(() => {
    const alPulsar = (ev: KeyboardEvent): void => {
      const accion = accionDeTecla(ev);
      if (haySuperposicionAbierta()) return;
      if (accion === 'guardar') {
        ev.preventDefault();
        if (!soloLectura && !enPapelera) panel.current?.requestSubmit();
      } else if (accion === 'anterior' || accion === 'siguiente') {
        // Alt+↓ es, en un desplegable, abrirlo: ahí la tecla sigue siendo suya.
        if (ev.target instanceof HTMLSelectElement) return;
        ev.preventDefault();
        (accion === 'anterior' ? onAnterior : onSiguiente)?.();
      }
    };
    window.addEventListener('keydown', alPulsar);
    return () => window.removeEventListener('keydown', alPulsar);
  }, [soloLectura, enPapelera, onAnterior, onSiguiente]);

  // El foco entra en el panel al abrirlo: sin esto, el teclado se queda en la
  // lista de detrás y Tab recorre lo que no se está mirando. Se busca el primer
  // control en vez de enhebrar un ref por props hasta el campo: es el mismo
  // efecto con un tercio del cableado.
  useEffect(() => {
    panel.current?.querySelector<HTMLElement>('input, select, textarea')?.focus();
  }, []);

  function fijar(clave: string, valor: string): void {
    setValores((v) => ({ ...v, [clave]: valor }));
  }

  async function guardar(ev: Event): Promise<void> {
    ev.preventDefault();

    // LAS RELACIONES OBLIGATORIAS LAS COMPRUEBA ESTE CÓDIGO, no el navegador.
    // El control de una relación es un botón con un `input[type=hidden]` detrás,
    // y los campos ocultos están EXENTOS de la validación de formularios por
    // especificación: el `required` no hace nada ahí. Sin esto, dejar el cliente
    // sin elegir enviaba la petición y el 422 volvía del servidor —correcto,
    // pero después de un viaje y sin señalar el control—.
    const faltan: Record<string, string> = {};
    for (const campo of modelo.campos) {
      if (campo.tipo === 'relacion' && campo.requerido && !(valores[campo.clave] ?? '').trim()) {
        faltan[campo.clave] = t('form.required');
      }
    }
    if (Object.keys(faltan).length > 0) {
      setErrores(faltan);
      setFallo('');
      // Al primero que falta: en una ficha larga el mensaje puede quedar fuera
      // de la pantalla y parecería que el botón no hace nada.
      const primero = Object.keys(faltan)[0];
      if (primero) {
        document.getElementById(`campo-${primero}`)?.scrollIntoView({ block: 'center' });
      }
      return;
    }

    setGuardando(true);
    setFallo('');
    setErrores({});
    try {
      const data = aCuerpo(modelo, valores);
      const ruta = registro ? `${modelo.clave}/${registro.id}` : modelo.clave;
      await api(ruta, {
        method: registro ? 'PUT' : 'POST',
        body: JSON.stringify({ data }),
      });
      aviso2.notify({ tone: 'success', title: registro ? t('toast.saved') : t('toast.created') });
      onGuardado();
    } catch (err) {
      if (err instanceof ErrorApi && Object.keys(err.porCampo).length > 0) {
        // Con los campos señalados, el mensaje de arriba sobra: repetirlo sería
        // decir dos veces lo mismo y esconder los que sí importan.
        setErrores(err.porCampo);
      } else {
        setFallo(mensajeDeError(err, t));
      }
    } finally {
      setGuardando(false);
    }
  }

  async function asentar(): Promise<void> {
    if (!registro) return;
    setGuardando(true);
    setFallo('');
    try {
      const a = await api<{ ref: string }>(`${modelo.clave}/${registro.id}/asentar`, {
        method: 'POST',
        body: JSON.stringify({}),
      });
      setAviso(t('form.posted', { ref: a.ref }));
      // Y se enseña, no solo se anuncia: el asiento aparece debajo en el acto.
      cargarAsientos();
    } catch (err) {
      if (err instanceof ErrorApi && err.codigo === 'requiere_aprobacion') {
        setFaltaAprobacion(true);
      } else {
        setFallo(mensajeDeError(err, t));
      }
    } finally {
      setGuardando(false);
    }
  }

  /** Abre la solicitud: el importe lo calcula el servicio del propio documento. */
  async function pedirAprobacion(): Promise<void> {
    if (!registro) return;
    setGuardando(true);
    setFallo('');
    try {
      await api(`${modelo.clave}/${registro.id}/aprobacion`, { method: 'POST', body: '{}' });
      setFaltaAprobacion(false);
      setAviso(t('form.approvalRequested'));
    } catch (err) {
      setFallo(mensajeDeError(err, t));
    } finally {
      setGuardando(false);
    }
  }

  /**
   * Anular un asiento. Es la ÚNICA forma de corregir contabilidad, y hasta ahora
   * no existía en la interfaz: se podía asentar una factura mal y no había manera
   * de deshacerlo sin entrar en la base de datos.
   *
   * No borra nada —la base lo impide— y exige un motivo, que es lo que convierte
   * «alguien tocó esto» en «alguien lo corrigió por esto». Solo lo puede hacer
   * quien administra la organización; si no, el servicio contesta 403 y se
   * enseña tal cual en vez de fingir que salió bien.
   */
  async function anular(asiento: Asiento): Promise<void> {
    // El título dice QUÉ asiento: «Anular» a secas no lo decía.
    const motivo = await preguntar({
      titulo: t('ledger.voidTitle', { ref: asiento.ref }),
      mensaje: t('ledger.voidReason'),
      confirmLabel: t('ledger.void'),
    });
    if (!motivo) return;
    setGuardando(true);
    setFallo('');
    try {
      await api(`libro/${asiento.id}/anular`, {
        method: 'POST',
        body: JSON.stringify({ motivo }),
      });
      cargarAsientos();
      setAviso(t('ledger.voided', { ref: asiento.ref }));
    } catch (err) {
      setFallo(mensajeDeError(err, t));
    } finally {
      setGuardando(false);
    }
  }

  async function restaurar(): Promise<void> {
    if (!registro) return;
    setGuardando(true);
    try {
      await api(`${modelo.clave}/${registro.id}/restaurar`, { method: 'POST', body: '{}' });
      aviso2.notify({ tone: 'success', title: t('toast.restored') });
      onGuardado();
    } catch (err) {
      setFallo(mensajeDeError(err, t));
      setGuardando(false);
    }
  }

  async function borrar(): Promise<void> {
    if (!registro) return;
    // PREGUNTAR ANTES. Borrar estaba a un clic y sin vuelta atrás visible: el
    // botón vive al lado de «Duplicar», y confundirlos se paga con un documento
    // que desaparece de todas las listas. Va a la papelera y no se destruye, y el
    // aviso lleva «Deshacer» (lib/papelera.ts); aun así se pregunta antes.
    const seguro = await confirmar({
      titulo: t('action.delete'),
      mensaje: t('confirm.delete', { nombre: nombreDe(registro) }),
      confirmLabel: t('action.delete'),
      tone: 'danger',
    });
    if (!seguro) return;
    setGuardando(true);
    try {
      await api(`${modelo.clave}/${registro.id}`, { method: 'DELETE' });
      // «Deshacer» no cierra nada: para entonces la ficha puede ser otra (o un alta a
      // medio escribir); solo refresca la lista si sigue siendo la de este modelo.
      avisarPapelera(aviso2, t, modelo.clave, [registro.id], () => onInvalidar(modelo.clave));
      onGuardado();
    } catch (err) {
      setFallo(mensajeDeError(err, t));
      setGuardando(false);
    }
  }

  return (
    <aside class={CLASE_PANEL_FICHA} aria-label={modelo.etiqueta}>
      <form
        ref={panel}
        onSubmit={(e) => {
          void guardar(e);
        }}
        class="flex min-h-full flex-col px-6 py-5"
      >
        <header class="mb-4 flex flex-wrap items-center gap-2">
          <div class="min-w-0 basis-full">
            <h2 class="text-text sytue-h4 truncate">
              {registro ? nombreDe(registro) : `${t('action.new')} · ${modelo.etiqueta}`}
            </h2>
            {registro?.ref ? (
              <p class="text-text-subtle flex flex-wrap items-center gap-2 font-mono text-xs">
                {registro.ref}
                <InsigniaVencida r={registro} t={t} />
              </p>
            ) : null}
          </div>
          {registro && modelo.cobro ? (
            <Button
              variant="ghost"
              size="sm"
              title={t('form.downloadUbl')}
              aria-label={t('form.downloadUbl')}
              href={withBase(baseDeLaApp(), `/api/${modelo.clave}/${registro.id}/ubl`)}
            >
              <Icon name="download" size={14} class="mr-1" />
              UBL
            </Button>
          ) : null}
          {/* Tinta y velo del fantasma de al lado: con `text-text` era el único glifo
              negro de la fila. */}
          {registro && modelo.clave === 'factura_venta' ? (
            <a
              class="sytue-focus-ring text-primary-text hover:bg-selected rounded-control inline-flex items-center justify-center px-2 py-1.5 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
              title={t('form.print')}
              aria-label={t('form.print')}
              href={withBase(baseDeLaApp(), `/api/${modelo.clave}/${registro.id}/imprimir`)}
              target="_blank"
              rel="noopener"
            >
              <Icon name="receipt" size={14} />
            </a>
          ) : null}
          {/* Enviar es escribir (POST): quien solo lee ventas recibiría un 403. */}
          {registro && modelo.clave === 'factura_venta' && !enPapelera && !soloLectura ? (
            <Button
              variant="ghost"
              size="sm"
              type="button"
              title={t('send.action')}
              aria-label={t('send.action')}
              aria-haspopup="dialog"
              onClick={() => setEnviarAbierto(true)}
            >
              <Icon name="mail" size={14} />
            </Button>
          ) : null}
          {/* El recordatorio de pago, solo en una factura vencida: es el gesto de cobro
              que faltaba, y apuntado en el historial como recordatorio. */}
          {registro &&
          modelo.clave === 'factura_venta' &&
          !enPapelera &&
          !soloLectura &&
          diasVencida(registro) > 0 ? (
            <Button
              variant="secondary"
              size="sm"
              type="button"
              aria-haspopup="dialog"
              onClick={() => setRecordarAbierto(true)}
            >
              <Icon name="bell" size={14} class="mr-1" />
              {t('remind.action')}
            </Button>
          ) : null}
          {enviarAbierto && registro ? (
            <EnviarFactura
              facturaId={registro.id}
              referencia={registro.ref || nombreDe(registro)}
              t={t}
              onCerrar={() => setEnviarAbierto(false)}
              onEnviada={() => setEnviadas((n) => n + 1)}
            />
          ) : null}
          {recordarAbierto && registro ? (
            <EnviarFactura
              facturaId={registro.id}
              referencia={registro.ref || nombreDe(registro)}
              t={t}
              recordatorio={{
                importe: formatearDinero(Number(registro.data['total'] ?? 0), locale),
                vencimiento: formatearFecha(String(registro.data['vencimiento'] ?? ''), locale),
              }}
              onCerrar={() => setRecordarAbierto(false)}
              onEnviada={() => setEnviadas((n) => n + 1)}
            />
          ) : null}
          {registro && modelo.cobro && facturae ? (
            <Button
              variant="ghost"
              size="sm"
              title={t('form.downloadFacturae')}
              aria-label={t('form.downloadFacturae')}
              href={withBase(baseDeLaApp(), `/api/${modelo.clave}/${registro.id}/facturae`)}
            >
              <Icon name="download" size={14} class="mr-1" />
              Facturae
            </Button>
          ) : null}
          {registro &&
          !soloLectura &&
          !enPapelera &&
          altas?.puedeCrear(modelo.clave === 'presupuesto' ? 'pedido_venta' : 'factura_venta') &&
          ((modelo.clave === 'presupuesto' && estadoActual === 'aceptado') ||
            (modelo.clave === 'pedido_venta' &&
              ['confirmado', 'entregado'].includes(estadoActual))) ? (
            <Button
              variant="secondary"
              size="sm"
              disabled={guardando}
              onClick={() => void convertir()}
            >
              {t(modelo.clave === 'presupuesto' ? 'sales.createOrder' : 'sales.createInvoice')}
            </Button>
          ) : null}
          {registro &&
          modelo.clave === 'factura_venta' &&
          !soloLectura &&
          !enPapelera &&
          altas?.puedeCrear('factura_venta') &&
          ['confirmado', 'pagado'].includes(estadoActual) ? (
            <Button
              variant="secondary"
              size="sm"
              type="button"
              disabled={guardando}
              onClick={() => void rectificar()}
            >
              {t('rectify.action')}
            </Button>
          ) : null}
          {registro && modelo.cobro && facturae ? (
            <p class="text-text-muted order-last basis-full text-xs">
              {t('sales.facturaeHint')}{' '}
              <a
                class="underline"
                href="https://proveedores.face.gob.es/inicio"
                target="_blank"
                rel="noopener"
              >
                FACe
              </a>
            </p>
          ) : null}
          {enPapelera ? null : (
            <Button
              variant="ghost"
              size="sm"
              type="button"
              title={t('ai.fill')}
              aria-label={t('ai.fill')}
              onClick={() => setRellenando(true)}
            >
              <Icon name="ai" size={14} />
            </Button>
          )}
          {onAnterior !== undefined && onSiguiente !== undefined && registro ? (
            <span class="flex">
              <IconButton
                size="sm"
                label={t('form.previous')}
                showTitle
                aria-keyshortcuts="Alt+ArrowUp"
                disabled={!onAnterior}
                onClick={() => onAnterior?.()}
              >
                <Icon name="chevronUp" size={16} />
              </IconButton>
              <IconButton
                size="sm"
                label={t('form.next')}
                showTitle
                aria-keyshortcuts="Alt+ArrowDown"
                disabled={!onSiguiente}
                onClick={() => onSiguiente?.()}
              >
                <Icon name="chevronDown" size={16} />
              </IconButton>
            </span>
          ) : null}
          <Button variant="ghost" size="sm" onClick={onCerrar} type="button">
            {t('action.close')}
          </Button>
        </header>

        {/* Barra de Estado y Flujo (Estilo Odoo). En móvil, UNA fila que se
            desplaza de lado (ver scrollX.ts): las transiciones y el pipeline
            envueltos se comían la ficha. */}
        {registro && modelo.estados && modelo.estados.length > 0 ? (
          <div
            data-scroll-x
            ref={barraEstadoRef}
            class={cx(
              'border-border bg-surface-sunken -mx-6 mb-4 flex flex-wrap items-center justify-between gap-3 border-y px-6 py-2.5',
              FILA_UNICA_EN_MOVIL,
              barraEstadoQueda && MASCARA_SCROLL_X,
            )}
          >
            {/* Acciones de transición rápida */}
            <div class="flex flex-wrap items-center gap-1.5">
              {(() => {
                const idxActual = modelo.estados.findIndex((e) => e.valor === estadoActual);
                const siguiente =
                  idxActual >= 0 && idxActual + 1 < modelo.estados.length
                    ? modelo.estados[idxActual + 1]
                    : null;
                const esCancelado = estadoActual === 'cancelado' || estadoActual === 'rechazado';
                const canceladoOp = modelo.estados.find((e) => e.valor === 'cancelado');

                return (
                  <>
                    {siguiente && siguiente.valor !== 'cancelado' ? (
                      <Button
                        variant="primary"
                        size="xs"
                        type="button"
                        loading={guardando}
                        onClick={() => void cambiarEstadoFicha(siguiente.valor)}
                      >
                        {/* Un verbo: «Confirmado» a secas, en primario junto a «Etapa:
                            Borrador», se leía como el estado actual. */}
                        {t('form.moveTo', { state: siguiente.etiqueta })}
                      </Button>
                    ) : null}

                    {canceladoOp && !esCancelado ? (
                      <Button
                        variant="ghost"
                        size="xs"
                        type="button"
                        loading={guardando}
                        onClick={() => void cambiarEstadoFicha('cancelado')}
                        class="text-text-muted hover:text-danger"
                      >
                        {t('form.moveTo', { state: canceladoOp.etiqueta })}
                      </Button>
                    ) : null}
                  </>
                );
              })()}
            </div>

            {/* Stepper de etapas (Pipeline) */}
            <div class="flex flex-wrap items-center gap-1 text-xs">
              <span class="text-text-subtle mr-1 text-xs">{t('form.pipeline')}:</span>
              {modelo.estados.map((st) => {
                const activo = estadoActual === st.valor;
                return (
                  <button
                    key={st.valor}
                    type="button"
                    disabled={guardando}
                    onClick={() => void cambiarEstadoFicha(st.valor)}
                    class={cx(
                      'rounded-control cursor-pointer px-2.5 py-1 text-xs font-medium transition-colors pointer-coarse:min-h-[max(44px,2.75rem)]',
                      // El texto de un relleno `bg-primary` es `--sytue-on-primary`, como en
                      // `Button`: `text-primary-text` es el azul para PAPEL, y sobre la tinta
                      // medía 1,87:1 (2,46 en oscuro). El estado activo no se leía.
                      activo
                        ? 'bg-primary font-semibold text-[var(--sytue-on-primary)] shadow-xs'
                        : 'text-text-muted bg-surface hover:text-text border-border border',
                    )}
                  >
                    {st.etiqueta}
                  </button>
                );
              })}
            </div>
          </div>
        ) : null}

        {fallo ? (
          <InlineHelp tone="danger" class="mb-3">
            {fallo}
          </InlineHelp>
        ) : null}
        {faltaAprobacion ? (
          <InlineHelp
            tone="warning"
            class="mb-3"
            action={
              <Button
                size="xs"
                variant="secondary"
                type="button"
                loading={guardando}
                onClick={() => void pedirAprobacion()}
              >
                {t('form.requestApproval')}
              </Button>
            }
          >
            {t('form.approvalNeeded')}
          </InlineHelp>
        ) : null}
        {aviso ? (
          <InlineHelp tone="success" class="mb-3">
            {aviso}
          </InlineHelp>
        ) : null}

        <div class="flex-1 space-y-3">
          {!registro && modelo.clave === 'contacto' && onAbrirRegistro ? (
            <AvisoDuplicado
              nif={valores['nif'] ?? ''}
              correo={valores['correo'] ?? ''}
              pais={pais}
              t={t}
              accion="action.open"
              onElegir={(r) => onAbrirRegistro(r.modelo, r.id)}
            />
          ) : null}
          {modelo.campos
            .filter((c) => !['tpv_huella', 'tpv_operacion'].includes(c.clave))
            .map((campo) => (
              <CampoDeFormulario
                key={campo.clave}
                campo={campo}
                valor={valores[campo.clave] ?? ''}
                etiquetas={rotulos}
                error={errores[campo.clave]}
                onCambio={(v, rotulo) => {
                  fijar(campo.clave, v);
                  if (rotulo !== undefined) setRotulos((r) => ({ ...r, [v]: rotulo }));
                }}
                t={t}
              />
            ))}
        </div>

        {asientos.length > 0 ? (
          <section class="mt-6">
            <h3 class="text-text-subtle mb-2 text-xs font-semibold">{t('nav.ledger')}</h3>
            <div class="space-y-2">
              {asientos.map((a) => (
                <div key={a.id}>
                  <AsientoCompacto asiento={a} locale={locale} t={t} />
                  {a.estado === 'asentado' ? (
                    <div class="mt-1 flex justify-end">
                      <Button
                        variant="ghost"
                        size="xs"
                        type="button"
                        onClick={() => void anular(a)}
                        disabled={guardando}
                      >
                        {t('ledger.void')}
                      </Button>
                    </div>
                  ) : null}
                </div>
              ))}
            </div>
          </section>
        ) : null}

        {/* Lo que cuelga del registro: qué falta por hacer y dónde está el papel.
            La factura de un gasto se sube aquí y cierra su tarea. */}
        {registro ? (
          <div class="border-border mt-6 space-y-5 border-t pt-4">
            <TareasRegistro
              modelo={modelo.clave}
              registro={registro.id}
              soloLectura={soloLectura || enPapelera}
              locale={locale}
              revision={docs}
              t={t}
            />
            <DocumentosRegistro
              modelo={modelo.clave}
              registro={registro.id}
              soloLectura={soloLectura || enPapelera}
              locale={locale}
              t={t}
              onCambio={() => {
                setDocs((n) => n + 1);
                onTareas();
              }}
            />
            {modelo.contable && !modelo.cobro ? (
              <RequisitosDeFactura requisitos={requisitos} t={t} />
            ) : null}
            {modelo.clave === 'factura_venta' && facturae ? (
              <EstadoVerifactuFactura
                factura={registro.id}
                estadoFactura={estadoActual}
                soloLectura={soloLectura || enPapelera}
                t={t}
              />
            ) : null}
            <HistorialRegistro
              modelo={modelo}
              registro={registro.id}
              soloLectura={soloLectura || enPapelera}
              locale={locale}
              etiquetas={rotulos}
              revision={`${estadoActual}:${docs}:${enviadas}`}
              t={t}
            />
          </div>
        ) : null}

        {registro && modelo.clave === 'contacto' && !enPapelera ? (
          <EstadoCuentaContacto
            contactoId={registro.id}
            locale={locale}
            t={t}
            etiquetaEstado={etiquetaEstado ?? ((_m, e) => e)}
            {...(onAbrirRegistro ? { onAbrir: onAbrirRegistro } : {})}
          />
        ) : null}

        {registro && !enPapelera && onAbrirRegistro && onVerTodos ? (
          <Relacionados
            registro={registro}
            modelos={modelos}
            t={t}
            onAbrir={onAbrirRegistro}
            onVerTodos={onVerTodos}
          />
        ) : null}

        {/* Panel de Trazabilidad y Auditoría (Estilo Odoo) */}
        {registro ? (
          <section class="border-border mt-6 border-t pt-4 text-xs">
            <div class="mb-2 flex items-center justify-between">
              <h3 class="text-text-muted text-xs font-medium">{t('form.auditTitle')}</h3>
              <button
                type="button"
                class="text-primary cursor-pointer text-xs hover:underline"
                onClick={() => {
                  void navigator.clipboard.writeText(registro.id);
                  aviso2.notify({ tone: 'info', title: t('form.copiedId') });
                }}
              >
                {t('form.copyId')}
              </button>
            </div>
            <div class="text-text-muted grid grid-cols-2 gap-3 text-xs">
              <div>
                <span class="text-text-subtle block">{t('form.createdAt')}:</span>
                <span class="text-text font-mono">
                  {formatearFecha(registro.creado_en, locale, true)}
                </span>
              </div>
              <div>
                <span class="text-text-subtle block">{t('form.editedAt')}:</span>
                <span class="text-text font-mono">
                  {formatearFecha(registro.editado_en, locale, true)}
                </span>
              </div>
            </div>
          </section>
        ) : null}

        <footer class="mt-6 flex items-center gap-2">
          <Button variant="primary" type="submit" loading={guardando}>
            {t('action.save')}
          </Button>
          {modelo.contable && registro ? (
            <Button
              variant="secondary"
              type="button"
              onClick={() => void asentar()}
              disabled={guardando}
            >
              {t('action.post')}
            </Button>
          ) : null}
          {registro ? (
            <>
              <Button
                variant="ghost"
                type="button"
                class="ml-auto"
                onClick={() => onDuplicar(registro)}
                disabled={guardando}
              >
                {t('action.duplicateDraft')}
              </Button>
              <Button
                variant="ghost"
                type="button"
                onClick={() => void (enPapelera ? restaurar() : borrar())}
                disabled={guardando}
              >
                {enPapelera ? t('action.restore') : t('action.delete')}
              </Button>
            </>
          ) : null}
        </footer>
      </form>
      {dialogo}
      {dialogoConfirmar}
      {rellenando ? (
        <RellenarIA
          modelo={modelo}
          t={t}
          onCerrar={() => setRellenando(false)}
          onRellenado={(data, nuevas) => {
            // Solo los campos que Sytue AI ha leído: lo que ya estaba escrito y
            // el texto no dice se queda como estaba.
            const leidos = valoresIniciales(modelo, {
              id: '',
              modelo: modelo.clave,
              etiqueta: '',
              data,
              creado_en: '',
              editado_en: '',
            });
            setValores((v) => {
              const out = { ...v };
              for (const clave of Object.keys(data)) out[clave] = leidos[clave] ?? '';
              return out;
            });
            setRotulos((r) => ({ ...r, ...nuevas }));
            setRellenando(false);
            aviso2.notify({ tone: 'success', title: t('ai.filled') });
          }}
        />
      ) : null}
    </aside>
  );
}

/** Del registro a los textos que edita el formulario. */
function valoresIniciales(modelo: Modelo, registro: Registro | null): Record<string, string> {
  const out: Record<string, string> = {};
  for (const campo of modelo.campos) {
    const v = registro?.data[campo.clave];
    if (v === undefined || v === null) {
      out[campo.clave] = '';
      continue;
    }
    if (campo.tipo === 'dinero' && typeof v === 'number') {
      out[campo.clave] = deCentimos(v);
    } else if (campo.tipo === 'fechahora' && typeof v === 'string') {
      out[campo.clave] = aFechaHoraLocal(v);
    } else {
      out[campo.clave] = String(v);
    }
  }
  return out;
}

/** De los textos del formulario al cuerpo que espera el servicio (`valorDeCampo`). */
function aCuerpo(modelo: Modelo, valores: Record<string, string>): Record<string, unknown> {
  const data: Record<string, unknown> = {};
  for (const campo of modelo.campos) {
    if (['tpv_operacion', 'tpv_huella'].includes(campo.clave)) continue;
    const valor = valorDeCampo(campo, valores[campo.clave] ?? '');
    if (valor !== null) data[campo.clave] = valor;
  }
  return data;
}

// ---------------------------------------------------------------------------

const CLASE_PANEL_FICHA = cx(
  // Las esquinas de la DERECHA de la hoja (en <768px va fija encima y no toca ninguna).
  'sytue-side-panel sytue-sheet-corners [--sytue-sheet-bl:0px] [--sytue-sheet-tl:0px] max-md:[--sytue-sheet-tr:0px]',
  'border-border bg-surface w-full max-w-md shrink-0 overflow-auto border-l',
  // EN MÓVIL, ENCIMA Y A PANTALLA COMPLETA. Al lado de la lista, en 375 px
  // los dos quedaban aplastados: una tabla ilegible junto a un formulario
  // de campos de dos centímetros. Arranca bajo la topbar, igual que el
  // cajón de navegación, para no tapar el cromo de la Sytue Shell.
  'max-md:fixed max-md:inset-x-0 max-md:top-[var(--spacing-topbar)] max-md:bottom-0 max-md:w-auto',
  'max-md:z-[var(--z-modal)] max-md:max-w-none max-md:bg-[var(--sytue-menu-surface)]',
);

/**
 * El panel de la ficha mientras llega su registro (un enlace `?r=` abre la ficha en
 * cuanto la lista lo trae): el mismo hueco a la derecha, con bloques de campos, para que
 * la lista no se ensanche y luego se encoja de golpe.
 */
export function FichaCargando({ etiqueta }: { etiqueta: string }): JSX.Element {
  return (
    <aside class={CLASE_PANEL_FICHA} aria-label={etiqueta} aria-busy="true">
      <div class="px-6 py-5">
        <EsqueletoFicha />
      </div>
    </aside>
  );
}

/** Una pantalla a la que la paleta sabe ir: la vista y su nombre ya traducido. */
export interface DestinoVista {
  vista: Vista;
  rotulo: string;
}

/** Lo que pide la paleta al servicio: como mucho estos registros por consulta. */
export const MAX_REGISTROS_PALETA = 8;
/** Ni una petición por tecla: se espera a que se deje de escribir. */
export const ESPERA_BUSQUEDA_PALETA = 200;

/**
 * Lo que el ERP pone en la paleta de la suite (⌘K). Sustituye a los menús anidados: no
 * hay que saber en qué submenú vive «albaranes», basta con escribirlo.
 *
 * Llega a los tres sitios a los que se va en un ERP, en este orden y agrupados, cada
 * uno en su capa: las PANTALLAS que no son modelos (Libro diario, Banco, Tareas…,
 * solo las que esta persona puede ver, que son las de la barra lateral), las ÁREAS
 * del catálogo y los REGISTROS («FV-2026-0012», «Acme S.L.»). Las dos primeras las
 * filtra la paleta sobre los rótulos YA TRADUCIDOS, así que funcionan igual en todos
 * los idiomas sin diccionario propio; los registros los busca el servicio, que es
 * quien sabe qué puede abrir cada uno (`GET /search` filtra por permiso de lectura).
 * La capa visual, el teclado y el foco son los de la paleta de la suite.
 */
export function ComandosDelErp({
  vistas,
  modelos,
  modulos,
  onElegir,
  onVista,
  onRegistro,
  t,
}: {
  vistas: DestinoVista[];
  modelos: Modelo[];
  /** Para la pista: el nombre del área, no su clave interna («consolidacion»). */
  modulos: Modulo[];
  onElegir: (m: Modelo) => void;
  onVista: (v: Vista) => void;
  onRegistro: (r: Registro) => void;
  t: Traducir;
}): null {
  const { abierta, consulta: escrito } = usePaletaDeLaSuite();
  const q = escrito.trim();
  // Los registros van con la consulta que los trajo: al cambiar la búsqueda, los de la
  // anterior no se enseñan mientras llega la respuesta nueva (la paleta dice «buscando»).
  const [resultado, setResultado] = useState<{ q: string; registros: Registro[] }>({
    q: '',
    registros: [],
  });
  const [buscando, setBuscando] = useState(false);
  const registros = useMemo(() => (resultado.q === q ? resultado.registros : []), [resultado, q]);

  // Los registros, al servicio. Con una letra casaría media base de datos y no le
  // diría nada a nadie: desde dos. El antirrebote ahorra una consulta por tecla, y
  // abortar la anterior evita que una respuesta lenta de «ac» pise a la de «acme».
  useEffect(() => {
    if (!abierta || q.length < 2) {
      setResultado({ q: '', registros: [] });
      setBuscando(false);
      return;
    }
    setBuscando(true);
    const abortar = new AbortController();
    const espera = setTimeout(() => {
      api<{ items: Registro[] | null }>(`search${consulta({ q, limit: MAX_REGISTROS_PALETA })}`, {
        signal: abortar.signal,
      })
        .then((r) => {
          setResultado({ q, registros: r.items ?? [] });
          setBuscando(false);
        })
        .catch(() => {
          // Una búsqueda que no llega no es un error que haya que contar: quedan las
          // pantallas y las áreas, y la paleta sigue sirviendo para ir a ellas.
          if (abortar.signal.aborted) return;
          setResultado({ q, registros: [] });
          setBuscando(false);
        });
    }, ESPERA_BUSQUEDA_PALETA);
    return () => {
      clearTimeout(espera);
      abortar.abort();
    };
  }, [abierta, q]);

  const capaVistas = useMemo(() => {
    const grupo = t('palette.groupViews');
    return {
      comandos: vistas.map((v): ComandoDeApp => ({
        id: `vista:${v.vista}`,
        rotulo: v.rotulo,
        grupo,
        ejecutar: () => onVista(v.vista),
      })),
    };
  }, [vistas, onVista, t]);

  const capaAreas = useMemo(() => {
    const grupo = t('palette.groupAreas');
    return {
      comandos: modelos.map((m): ComandoDeApp => ({
        id: `modelo:${m.clave}`,
        rotulo: m.etiqueta,
        grupo,
        pista: modulos.find((x) => x.clave === m.modulo)?.etiqueta ?? m.modulo,
        ejecutar: () => onElegir(m),
      })),
      // Doce como mucho: el catálogo tiene cientos de modelos y la lista no es un índice.
      limite: 12,
    };
  }, [modelos, modulos, onElegir, t]);

  const capaRegistros = useMemo(() => {
    const grupo = t('palette.groupRecords');
    const porClave = new Map(modelos.map((m) => [m.clave, m]));
    // Solo lo que se puede abrir aquí: un registro de un modelo que el catálogo no
    // trae no tendría ficha que enseñar.
    const comandos = (q.length < 2 ? [] : registros).flatMap((r): ComandoDeApp[] => {
      const m = porClave.get(r.modelo);
      if (!m) return [];
      const rotulo = r.etiqueta || r.ref || r.id;
      return [
        {
          id: `registro:${r.modelo}:${r.id}`,
          rotulo,
          grupo,
          pista: r.ref && r.ref !== rotulo ? `${r.ref} · ${m.etiqueta}` : m.etiqueta,
          // Ya los ha buscado el servicio con esta consulta.
          yaFiltrado: true,
          ejecutar: () => onRegistro(r),
        },
      ];
    });
    // Mientras el servicio contesta, la paleta no afirma que no haya nada.
    return { comandos, buscando };
  }, [registros, buscando, modelos, onRegistro, q, t]);

  useCapaDePaleta('erp:vistas', capaVistas);
  useCapaDePaleta('erp', capaAreas);
  useCapaDePaleta('erp:registros', capaRegistros);
  return null;
}

/**
 * La primera pantalla: elegir qué áreas se encienden.
 *
 * ESTA ES LA DECISIÓN DE PRODUCTO que más separa a SyERP de la competencia. El
 * catálogo trae veinticuatro módulos, y enseñarlos todos el primer día es
 * exactamente por lo que un ERP se percibe como inmanejable: nadie usa los
 * veinticuatro, pero todos los ve todos los días. Aquí se encienden tres, y la
 * barra lateral tiene tres entradas.
 */
/**
 * Las áreas agrupadas por lo que son para el negocio. Treinta y tres tarjetas
 * en orden alfabético no le dicen a nadie por dónde empezar; cuatro grupos sí.
 * Lo que no esté en ninguna lista cae en operaciones, que es el cajón grande.
 */
const CATEGORIAS: { clave: 'sales' | 'operations' | 'people' | 'finance'; modulos: string[] }[] = [
  {
    clave: 'sales',
    modulos: [
      'crm',
      'ventas',
      'marketing',
      'suscripciones',
      'tpv',
      'eventos',
      'encuestas',
      'ayuda',
      'referidos',
    ],
  },
  { clave: 'finance', modulos: ['contabilidad', 'facturacion', 'gastos', 'consolidacion'] },
  {
    clave: 'people',
    modulos: [
      'contactos',
      'rrhh',
      'nominas',
      'ausencias',
      'reclutamiento',
      'evaluaciones',
      'elearning',
    ],
  },
  { clave: 'operations', modulos: [] },
];

const ROTULO_CATEGORIA = {
  sales: 'dashboard.categorySales',
  operations: 'dashboard.categoryOperations',
  people: 'dashboard.categoryPeople',
  finance: 'dashboard.categoryFinance',
} as const;

/**
 * Lo que hace de una tarjeta entera un botón: foco con Tab, Intro y Espacio la abren, y
 * el lector la anuncia como tal (WCAG 2.1.1). No se envuelve en `<button>` porque dentro
 * van bloques (`div`, `p`) que un botón no admite, y así el aspecto no cambia. Sin acción
 * —el modelo de facturas no está activo— no es pulsable ni entra en el orden de Tab.
 * Las clases van aparte (`TARJETA_PULSABLE`): el `Card` reparte el resto DESPUÉS de su
 * `class`, y una `class` aquí pisaría la suya.
 */
const TARJETA_PULSABLE = 'sytue-focus-ring-inset hover:border-border-strong cursor-pointer';

function tarjetaPulsable(accion: (() => void) | null): HTMLAttributes<HTMLDivElement> {
  if (!accion) return {};
  return {
    role: 'button',
    tabIndex: 0,
    onClick: accion,
    onKeyDown: (e) => {
      if (e.target !== e.currentTarget) return;
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        accion();
      }
    },
  };
}

export function Bienvenida({
  modulos,
  activos,
  recientes,
  locale = 'es',
  onCambiar,
  onAbrirModelo,
  onNuevaFicha,
  onVista,
  onPaleta,
  userName,
  organizacion,
  onConfigurar,
  onImportar,
  tareas,
  verObligaciones,
  verCartera,
  onAbrirRegistro,
  t,
}: {
  modulos: Modulo[];
  activos: string[];
  recientes: string[];
  locale?: Locale;
  onCambiar: (m: Modulo, activo: boolean) => Promise<void>;
  onAbrirModelo: (m: Modelo) => void;
  onNuevaFicha: (m: Modelo) => void;
  onVista: (v: Vista) => void;
  onPaleta: () => void;
  userName: string;
  /** Nulo = aún no se ha hecho el asistente: se ofrece arriba del todo. */
  organizacion: Organizacion | null;
  onConfigurar: () => void;
  /** Solo para quien administra: traer los datos de Holded, Odoo… */
  onImportar?: () => void;
  /** Tareas propias para hoy o vencidas. */
  tareas: number;
  /** Sin lectura en Obligaciones no se enseñan sus fechas (el servicio daría 403). */
  verObligaciones: boolean;
  /**
   * Lectura CONFIRMADA en Facturación: la antigüedad de cobros la exige y, sin ella, la
   * tarjeta solo servía para un 403 en la portada (el barrido móvil lo marcaba en prod).
   */
  verCartera: boolean;
  /** Abre una factura desde su tramo de antigüedad. */
  onAbrirRegistro?: (modelo: string, id: string) => void;
  t: Traducir;
}): JSX.Element {
  const atajoPaleta = useAtajo('Ctrl K');
  const [resumen, setResumen] = useState<ResumenOperativo | null>(null);
  // Mientras el resumen viene, las cifras son barras y no un «0 €» que miente. Si no
  // llega, se queda lo neutro de siempre: una barra latiendo sin fin también miente.
  const [cargandoResumen, setCargandoResumen] = useState(true);
  const [proximas, setProximas] = useState<Obligacion[] | null>(null);
  const [sinJustificar, setSinJustificar] = useState(0);

  // Los movimientos del banco que esperan su factura: la tarea de la semana.
  useEffect(() => {
    let montado = true;
    api<{ por_estado?: Record<string, number> }>('linea_extracto/estadisticas')
      .then((e) => montado && setSinJustificar(e.por_estado?.pendiente ?? 0))
      .catch(() => {
        // Sin el recuento, la portada no pinta el aviso: no hay nada que corregir.
      });
    return () => {
      montado = false;
    };
  }, []);

  useEffect(() => {
    let montado = true;
    api<ResumenOperativo>('resumen')
      .then((data) => {
        if (montado) setResumen(data);
      })
      .catch(() => {
        // Sin resumen la portada sigue sirviendo: se pinta lo que hay.
      })
      .finally(() => {
        if (montado) setCargandoResumen(false);
      });
    return () => {
      montado = false;
    };
  }, []);

  // Las próximas obligaciones, solo con perfil: las cuatro que vencen antes,
  // contando desde hoy. El año que viene se pide cuando el actual ya no da
  // más, que es lo que pasa a partir de noviembre.
  useEffect(() => {
    if (!organizacion || !verObligaciones) return;
    let montado = true;
    const anio = new Date().getFullYear();
    (async () => {
      const deEsteAnio = await api<RespuestaObligaciones>(`obligaciones${consulta({ anio })}`);
      let lista = (deEsteAnio.obligaciones ?? []).filter((o) => diasHasta(o.limite) >= 0);
      lista.sort((a, b) => a.recomendada.localeCompare(b.recomendada));
      if (lista.length < 4) {
        const siguiente = await api<RespuestaObligaciones>(
          `obligaciones${consulta({ anio: anio + 1 })}`,
        );
        lista = [...lista, ...(siguiente.obligaciones ?? [])];
      }
      if (montado) setProximas(lista.slice(0, 4));
    })().catch(() => montado && setProximas([]));
    return () => {
      montado = false;
    };
  }, [organizacion, verObligaciones]);

  // Pulsar un modelo de un área apagada la enciende, y encender es para toda la
  // organización: la barra lateral de todos cambia. Un clic que parece «abrir» no
  // puede hacer eso sin preguntar; el botón «Encender» de la tarjeta, en cambio, ya
  // dice lo que hace y no pide confirmación.
  const { confirmar: confirmarEncender, dialogo: dialogoEncender } = useConfirm();
  async function abrirModeloDeArea(area: Modulo, encendida: boolean, x: Modelo): Promise<void> {
    if (!encendida) {
      // Las dependencias apagadas se encienden con ella: el servicio arrastra las
      // transitivas (las de sus dependencias también), así que se recorren igual.
      // Se nombran ya, no en un aviso cuando ya no hay vuelta atrás.
      const vistas = new Set<string>([area.clave]);
      const pendientes = [...(area.dependencias ?? [])];
      const arrastradas: string[] = [];
      for (let dep = pendientes.shift(); dep !== undefined; dep = pendientes.shift()) {
        if (vistas.has(dep)) continue;
        vistas.add(dep);
        const mod = modulos.find((x) => x.clave === dep);
        pendientes.push(...(mod?.dependencias ?? []));
        if (!activos.includes(dep)) arrastradas.push(mod?.etiqueta ?? dep);
      }
      const mensaje = [
        t('welcome.enableConfirmBody', { module: area.etiqueta }),
        ...(arrastradas.length > 0
          ? [t('welcome.enableConfirmDeps', { deps: arrastradas.join(', ') })]
          : []),
      ].join(' ');
      const si = await confirmarEncender({
        titulo: t('welcome.enableConfirmTitle', { module: area.etiqueta }),
        mensaje,
        confirmLabel: t('welcome.enable'),
      });
      if (!si) return;
      await onCambiar(area, true);
    }
    onAbrirModelo(x);
  }

  const todosLosModelos = useMemo(() => modulos.flatMap((m) => m.modelos), [modulos]);
  const modeloPorClave = useMemo(
    () => new Map(todosLosModelos.map((m) => [m.clave, m])),
    [todosLosModelos],
  );
  const modeloFactura = useMemo(
    () => todosLosModelos.find((m) => m.clave === 'factura_venta' || m.clave.includes('factura')),
    [todosLosModelos],
  );
  const conFacturasVenta = useMemo(
    () => todosLosModelos.some((m) => m.clave === 'factura_venta' && activos.includes(m.modulo)),
    [todosLosModelos, activos],
  );
  const modeloActivo = (clave: string): boolean =>
    todosLosModelos.some((m) => m.clave === clave && activos.includes(m.modulo));
  const conInventario = modeloActivo('producto') && modeloActivo('existencia');
  const conCartera = conFacturasVenta && verCartera;
  const modeloProducto = todosLosModelos.find((m) => m.clave === 'producto');
  const ventas = todosLosModelos.find((m) => m.clave === 'factura_venta');
  const compras = todosLosModelos.find((m) => m.clave === 'factura_compra');
  const modelosRecientes = useMemo(
    () =>
      recientes
        .map((clave) => modeloPorClave.get(clave))
        .filter((m): m is Modelo => m !== undefined),
    [recientes, modeloPorClave],
  );
  const modulosActivos = useMemo(
    () => modulos.filter((m) => activos.includes(m.clave)),
    [modulos, activos],
  );
  const porCategoria = useMemo(() => {
    const asignados = new Set<string>();
    const grupos = CATEGORIAS.map((c) => {
      const lista = modulos.filter((m) => c.modulos.includes(m.clave));
      for (const m of lista) asignados.add(m.clave);
      return { clave: c.clave, modulos: lista };
    });
    const resto = modulos.filter((m) => !asignados.has(m.clave));
    const operaciones = grupos.find((g) => g.clave === 'operations');
    if (operaciones) operaciones.modulos = [...operaciones.modulos, ...resto];
    return grupos.filter((g) => g.modulos.length > 0);
  }, [modulos]);

  const dinero = (c: number) => formatearDinero(c, locale);
  const fecha = (iso: string) =>
    formatDate(locale, new Date(iso), { day: 'numeric', month: 'short', timeZone: 'UTC' });

  return (
    <div class="erp-dashboard-section mx-auto max-w-5xl space-y-6 px-6 py-6">
      {/* 1. Cabecera */}
      <div class="border-border flex flex-col gap-3 border-b pb-4 sm:flex-row sm:items-baseline sm:justify-between">
        <div>
          <div class="flex items-center gap-2">
            <h1 class="text-text sytue-h4 tracking-tight">
              {userName ? t('dashboard.greeting', { name: userName }) : t('nav.home')}
            </h1>
            <span class="border-border bg-bg-subtle text-text-muted inline-flex items-center rounded-sm border px-2.5 py-0.5 text-xs font-semibold">
              {t('dashboard.modulesCount', {
                active: String(activos.length),
                total: String(modulos.length),
              })}
            </span>
          </div>
          <p class="text-text-muted mt-1 text-xs">{t('dashboard.subtitle')}</p>
        </div>

        <div class="flex shrink-0 items-center gap-2">
          {modeloFactura ? (
            <Button variant="primary" size="sm" onClick={() => onNuevaFicha(modeloFactura)}>
              <Icon name="plus" size={14} class="mr-1" />
              {t('dashboard.quickNewInvoice')}
            </Button>
          ) : null}
          <Button variant="secondary" size="sm" onClick={() => onVista('libro')}>
            {t('dashboard.quickLedger')}
          </Button>
          <Button
            variant="ghost"
            size="sm"
            onClick={onPaleta}
            class="text-text-muted hover:text-text hidden items-center gap-1 sm:inline-flex"
            title={t('palette.placeholder')}
          >
            <Icon name="search" size={14} />
            <Kbd class="ml-1">{atajoPaleta}</Kbd>
          </Button>
        </div>
      </div>

      {/* 2. Esta semana: tus tareas y lo que el banco espera de ti */}
      {tareas > 0 ? (
        <Card class="border-warning flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
          <div class="min-w-0">
            <h2 class="text-text text-sm font-semibold">{t('dashboard.tasksTitle')}</h2>
            <p class="text-text-muted mt-1 text-sm">{t('dashboard.tasksDue', { count: tareas })}</p>
          </div>
          <Button variant="primary" size="sm" class="shrink-0" onClick={() => onVista('tareas')}>
            {t('dashboard.tasksAction')}
          </Button>
        </Card>
      ) : null}
      {sinJustificar > 0 ? (
        <Card class="border-warning flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
          <div class="min-w-0">
            <h2 class="text-text text-sm font-semibold">{t('dashboard.weekTitle')}</h2>
            <p class="text-text-muted mt-1 text-sm">
              {t('dashboard.bankPending', { count: sinJustificar })}
            </p>
          </div>
          <Button variant="primary" size="sm" class="shrink-0" onClick={() => onVista('banco')}>
            {t('dashboard.bankAction')}
          </Button>
        </Card>
      ) : null}

      {onImportar ? (
        <Card class="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
          <div class="min-w-0">
            <h2 class="text-text text-sm font-semibold">{t('migrate.cta')}</h2>
            <p class="text-text-muted mt-1 text-sm">{t('migrate.ctaBody')}</p>
          </div>
          <Button variant="secondary" size="sm" class="shrink-0" onClick={onImportar}>
            {t('migrate.title')}
          </Button>
        </Card>
      ) : null}

      {/* 3. Perfil: o el asistente, o las próximas obligaciones */}
      {organizacion === null ? (
        <Card class="border-primary/40 flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
          <div class="min-w-0">
            <h2 class="text-text text-sm font-semibold">{t('dashboard.setupTitle')}</h2>
            <p class="text-text-muted mt-1 text-sm">{t('dashboard.setupBody')}</p>
          </div>
          <Button variant="primary" size="sm" class="shrink-0" onClick={onConfigurar}>
            {t('dashboard.setupAction')}
          </Button>
        </Card>
      ) : organizacion && verObligaciones ? (
        <section aria-labelledby="heading-proximas" class="space-y-2">
          <div class="flex items-center justify-between">
            <h2 id="heading-proximas" class="sytue-overline text-text-subtle">
              {t('dashboard.upcomingTitle')}
            </h2>
            <Button variant="ghost" size="xs" onClick={() => onVista('obligaciones')}>
              {t('dashboard.seeAll')}
            </Button>
          </div>
          {proximas === null ? (
            <SkeletonRows
              class="border-border rounded-card border"
              rowClass="border-border border-b last:border-b-0"
              rows={3}
              lines={2}
              meta={[{ width: '6rem' }]}
            />
          ) : proximas.length === 0 ? (
            <p class="text-text-muted text-sm">{t('dashboard.upcomingEmpty')}</p>
          ) : (
            <ul class="border-border divide-border rounded-card divide-y border">
              {proximas.map((o) => {
                const dias = diasHasta(o.recomendada);
                const falta = faltas(o, t);
                return (
                  // En el teléfono la fecha y su insignia bajan bajo el nombre: en una fila
                  // no encogen (`shrink-0`) y, con «pasada tu fecha: hoy es el último día»,
                  // dejaban el nombre de la obligación en cero píxeles.
                  <li
                    key={`${o.clave}|${o.periodo}`}
                    class="flex items-center justify-between gap-3 px-4 py-2.5 max-sm:flex-col max-sm:items-stretch max-sm:gap-1.5"
                  >
                    <div class="min-w-0">
                      <span class="text-text block truncate text-sm font-medium">
                        {o.nombre} · {rotuloDePeriodo(o.periodo, locale, t)}
                      </span>
                      <span
                        class={cx(
                          'block truncate text-xs',
                          falta.length > 0 ? 'text-warning-text' : 'text-text-subtle',
                        )}
                      >
                        {falta.length > 0
                          ? falta.map((f) => f.texto).join(' · ')
                          : o.concepto_rotulo}
                      </span>
                    </div>
                    <div class="flex shrink-0 flex-wrap items-center gap-2 text-xs">
                      <span class="text-text-muted tabular-nums">
                        {t('obligations.yourDate')} {fecha(o.recomendada)}
                      </span>
                      <Badge tone={dias < 0 ? 'danger' : dias <= 7 ? 'warning' : 'neutral'}>
                        {dias === 0
                          ? t('obligations.today')
                          : dias < 0
                            ? diasHasta(o.limite) === 0
                              ? t('obligations.lastDay')
                              : t('obligations.lastDays', { count: diasHasta(o.limite) })
                            : t('obligations.daysLeft', { count: dias })}
                      </Badge>
                    </div>
                  </li>
                );
              })}
            </ul>
          )}
        </section>
      ) : null}

      {/* 4. Resumen operativo */}
      <section aria-labelledby="heading-resumen" aria-busy={cargandoResumen} class="space-y-2">
        <h2 id="heading-resumen" class="sytue-overline text-text-subtle">
          {t('dashboard.summaryTitle')}
        </h2>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <Card
            class={cx(
              'flex flex-col justify-between p-4 transition-colors',
              modeloFactura && TARJETA_PULSABLE,
            )}
            {...tarjetaPulsable(modeloFactura ? () => onAbrirModelo(modeloFactura) : null)}
          >
            <div>
              <div class="mb-1 flex items-baseline justify-between">
                <span class="text-text-muted text-xs font-medium">{t('dashboard.kpiSales')}</span>
                {resumen ? (
                  <Badge tone="success">
                    {t('dashboard.invoiceCount', { count: resumen.facturacion.total_registros })}
                  </Badge>
                ) : null}
              </div>
              {cargandoResumen ? (
                <CifraCargando />
              ) : (
                <div class="text-text text-xl font-semibold tabular-nums">
                  {dinero(resumen?.facturacion.total_centimos ?? 0)}
                </div>
              )}
              <p class="text-text-subtle mt-1 text-xs">{t('dashboard.kpiSalesHint')}</p>
            </div>
          </Card>

          <Card
            class={cx('flex flex-col justify-between p-4 transition-colors', TARJETA_PULSABLE)}
            {...tarjetaPulsable(() => onVista('libro'))}
          >
            <div>
              <div class="mb-1 flex items-baseline justify-between">
                <span class="text-text-muted text-xs font-medium">{t('nav.ledger')}</span>
                {resumen ? (
                  <Badge tone={resumen.contabilidad.cuadra ? 'success' : 'danger'}>
                    {resumen.contabilidad.cuadra
                      ? t('dashboard.ledgerBalanced')
                      : t('balance.doesNotSquare')}
                  </Badge>
                ) : null}
              </div>
              {cargandoResumen ? (
                <CifraCargando />
              ) : (
                <div class="text-text text-xl font-semibold tabular-nums">
                  {resumen
                    ? t('dashboard.entries', { count: resumen.contabilidad.total_asientos })
                    : t('dashboard.doubleEntry')}
                </div>
              )}
              <p class="text-text-subtle mt-1 text-xs">
                {resumen
                  ? t('dashboard.debitCredit', { amount: dinero(resumen.contabilidad.total_debe) })
                  : t('dashboard.kpiFinanceHint')}
              </p>
            </div>
          </Card>

          <Card
            class={cx(
              'flex flex-col justify-between p-4 transition-colors',
              modeloFactura && TARJETA_PULSABLE,
            )}
            {...tarjetaPulsable(modeloFactura ? () => onAbrirModelo(modeloFactura) : null)}
          >
            <div>
              <div class="mb-1 flex items-baseline justify-between">
                <span class="text-text-muted text-xs font-medium">
                  {t('dashboard.kpiReceivable')}
                </span>
                {resumen ? (
                  <Badge tone="info">
                    {t('dashboard.pendingInvoices', {
                      count: resumen.facturacion.facturas_pendientes,
                    })}
                  </Badge>
                ) : null}
              </div>
              {cargandoResumen ? (
                <CifraCargando />
              ) : (
                <div class="text-text text-xl font-semibold tabular-nums">
                  {dinero(resumen?.facturacion.pendiente_cobro_centimos ?? 0)}
                </div>
              )}
              <p class="text-text-subtle mt-1 text-xs">
                {resumen?.facturacion.proximo_vencimiento
                  ? t('dashboard.nextDue', { date: fecha(resumen.facturacion.proximo_vencimiento) })
                  : t('dashboard.kpiPeopleHint')}
              </p>
            </div>
          </Card>

          {/* Cuándo se facturó, no solo cuánto: a lo ancho de la rejilla, así queda a
              `gap-3` de las cifras. Solo con las facturas de venta encendidas: sin
              ellas el servicio contestaría «fuente desconocida». */}
          {conFacturasVenta ? (
            <FacturacionMes locale={locale} t={t} class="min-w-0 sm:col-span-3" />
          ) : null}
          {/* Lo pendiente por antigüedad y lo que falta en el almacén (Cartera.tsx). Cada
              una solo con sus modelos encendidos: sin ellos el servicio no tiene de dónde
              contar. */}
          {conCartera ? (
            <AntiguedadCartera
              locale={locale}
              t={t}
              conPagos={modeloActivo('factura_compra')}
              class={cx('min-w-0', conInventario ? 'sm:col-span-2' : 'sm:col-span-3')}
              {...(onAbrirRegistro ? { modelos: todosLosModelos, onAbrir: onAbrirRegistro } : {})}
            />
          ) : null}
          {conInventario ? (
            <BajoMinimo
              t={t}
              class={cx('min-w-0', conCartera ? '' : 'sm:col-span-3')}
              {...(modeloProducto ? { onVerProductos: () => onAbrirModelo(modeloProducto) } : {})}
            />
          ) : null}
          {conCartera && ventas ? (
            <PrevisionCobros
              locale={locale}
              t={t}
              ventas={ventas}
              compras={modeloActivo('factura_compra') ? compras : undefined}
              class="min-w-0 sm:col-span-3"
            />
          ) : null}
        </div>
      </section>

      {/* 5. Recientes */}
      {modelosRecientes.length > 0 ? (
        <section aria-labelledby="recientes-heading" class="space-y-2">
          <h2 id="recientes-heading" class="sytue-overline text-text-subtle">
            {t('welcome.quickAccess')}
          </h2>
          <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {modelosRecientes.map((m) => {
              const modulo = modulos.find((mod) => mod.clave === m.modulo);
              return (
                <Card
                  key={m.clave}
                  class="hover:border-border-strong flex cursor-pointer items-center justify-between gap-3 p-3.5 transition-colors"
                  onClick={() => onAbrirModelo(m)}
                >
                  <div class="min-w-0 flex-1">
                    <span class="text-text block truncate text-sm font-semibold">{m.etiqueta}</span>
                    <span class="text-text-subtle block truncate text-xs">
                      {modulo?.etiqueta ?? m.modulo}
                    </span>
                  </div>
                  <Button size="xs" variant="secondary" onClick={() => onAbrirModelo(m)}>
                    {t('dashboard.openModel')}
                  </Button>
                </Card>
              );
            })}
          </div>
        </section>
      ) : null}

      {/* 6. Áreas, por lo que son para el negocio */}
      <section aria-labelledby="areas-heading" class="space-y-4">
        <div class="flex items-center justify-between">
          <h2 id="areas-heading" class="sytue-overline text-text-subtle">
            {t('dashboard.allModules')}
          </h2>
          <Badge tone={modulosActivos.length > 0 ? 'success' : 'neutral'}>
            {t('welcome.activeCount', { count: modulosActivos.length })}
          </Badge>
        </div>

        {/* Obligaciones no se enciende ni se apaga: tras el asistente está siempre,
            porque son plazos con Hacienda y la Seguridad Social, no una preferencia. */}
        {organizacion && verObligaciones ? (
          <Card class="flex flex-col gap-3 p-4 shadow-xs sm:flex-row sm:items-center sm:justify-between">
            <div class="min-w-0">
              <div class="flex items-center gap-2">
                <h3 class="text-text text-sm font-semibold">{t('nav.obligations')}</h3>
                <Badge tone="success">{t('dashboard.alwaysOn')}</Badge>
              </div>
              <p class="text-text-muted mt-1 text-sm">{t('dashboard.alwaysOnBody')}</p>
            </div>
            <Button
              size="sm"
              variant="secondary"
              class="shrink-0"
              onClick={() => onVista('obligaciones')}
            >
              {t('action.open')}
            </Button>
          </Card>
        ) : null}

        {porCategoria.map((grupo) => (
          <div key={grupo.clave} class="space-y-2">
            <h3 class="text-text-muted text-xs font-semibold">
              {t(ROTULO_CATEGORIA[grupo.clave])}
            </h3>
            <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
              {grupo.modulos.map((m) => {
                const encendido = activos.includes(m.clave);
                return (
                  <Card
                    key={m.clave}
                    class={cx(
                      'flex flex-col justify-between p-4 transition-colors',
                      // Encendida o apagada, la tarjeta es la de la casa (papel y filete
                      // suave): lo apagado se dice con la opacidad y la insignia. Fyne,
                      // `tarjeta()` de bienvenida.go.
                      encendido ? 'shadow-xs' : 'opacity-80',
                    )}
                  >
                    <div>
                      <div class="mb-1 flex items-center justify-between gap-2">
                        <h4 class="text-text truncate text-sm font-semibold">{m.etiqueta}</h4>
                        <Badge tone={encendido ? 'success' : 'neutral'}>
                          {encendido ? t('welcome.enabled') : t('welcome.disabled')}
                        </Badge>
                      </div>
                      {m.dependencias && m.dependencias.length > 0 ? (
                        <p class="text-text-subtle mt-0.5 text-sm">
                          {t('dashboard.requires', {
                            deps: m.dependencias
                              .map(
                                (depClave) =>
                                  modulos.find((mod) => mod.clave === depClave)?.etiqueta ??
                                  depClave,
                              )
                              .join(', '),
                          })}
                        </p>
                      ) : null}
                      <div class="mt-3 flex flex-wrap gap-1.5">
                        {m.modelos.map((x) => (
                          <button
                            key={x.clave}
                            type="button"
                            onClick={() => void abrirModeloDeArea(m, encendido, x)}
                            class={cx(
                              'sytue-focus-ring rounded-control min-h-7 border px-2.5 py-1 text-sm transition-colors pointer-coarse:min-h-[max(44px,2.75rem)]',
                              encendido
                                ? 'border-border bg-bg hover:bg-bg-subtle text-text hover:border-border-strong font-medium'
                                : 'border-border-subtle bg-bg/50 text-text-muted hover:text-text',
                            )}
                          >
                            {x.etiqueta}
                          </button>
                        ))}
                      </div>
                    </div>
                    <div class="border-border-subtle mt-4 flex items-center justify-between border-t pt-3">
                      <span class="text-text-subtle text-sm">
                        {t('welcome.models', { count: m.modelos.length })}
                      </span>
                      <Button
                        size="sm"
                        variant={encendido ? 'ghost' : 'secondary'}
                        onClick={() => void onCambiar(m, !encendido)}
                      >
                        {encendido ? t('welcome.disable') : t('welcome.enable')}
                      </Button>
                    </div>
                  </Card>
                );
              })}
            </div>
          </div>
        ))}
      </section>
      {dialogoEncender}
    </div>
  );
}

/** La misma ficha y validación para crear lo que falta, sin abandonar el trabajo. */
function AltaRapida({
  abierto,
  modelo,
  semilla,
  etiquetas,
  pais,
  t,
  onCerrar,
  onCreado,
}: {
  abierto: boolean;
  /** El de la organización, para reconocer un NIF con o sin prefijo. */
  pais: string;
  modelo: Modelo;
  semilla?: Registro['data'] | undefined;
  etiquetas?: Record<string, string> | undefined;
  t: Traducir;
  onCerrar: () => void;
  onCreado: (r: Registro) => void;
}): JSX.Element {
  const [valores, setValores] = useState<Record<string, string>>(() =>
    valoresIniciales(
      modelo,
      semilla
        ? {
            id: '',
            modelo: modelo.clave,
            etiqueta: '',
            creado_en: '',
            editado_en: '',
            data: semilla,
          }
        : null,
    ),
  );
  const [rotulos, setRotulos] = useState<Record<string, string>>(etiquetas ?? {});
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [errores, setErrores] = useState<Record<string, string>>({});
  const enviandoRef = useRef(false);
  async function guardar(e: TargetedSubmitEvent<HTMLFormElement>): Promise<void> {
    e.preventDefault();
    if (enviandoRef.current) return;
    const faltan: Record<string, string> = {};
    for (const campo of modelo.campos)
      if (campo.requerido && campo.tipo === 'relacion' && !valores[campo.clave])
        faltan[campo.clave] = t('form.required');
    setErrores(faltan);
    if (Object.keys(faltan).length) return;
    enviandoRef.current = true;
    setBusy(true);
    setError('');
    try {
      const r = await api<Registro>(modelo.clave, {
        method: 'POST',
        body: JSON.stringify({
          data: {
            ...aCuerpo(modelo, valores),
            ...(modelo.clave === 'factura_compra' && typeof semilla?.externo_id === 'string'
              ? { externo_id: semilla.externo_id }
              : {}),
          },
        }),
      });
      onCreado(r);
    } catch (e) {
      setError(mensajeDeError(e, t));
      if (e instanceof ErrorApi) setErrores(e.porCampo);
    } finally {
      enviandoRef.current = false;
      setBusy(false);
    }
  }
  const formId = useId();
  return (
    <Modal
      open={abierto}
      title={`${t('action.new')} · ${modelo.etiqueta}`}
      size="md"
      placement="right"
      onClose={() => {
        if (!busy) onCerrar();
      }}
      dismissable={!busy}
      footer={
        <>
          <Button type="button" variant="ghost" disabled={busy} onClick={onCerrar}>
            {t('action.close')}
          </Button>
          <Button type="submit" form={formId} disabled={busy}>
            {busy ? <Spinner size={16} /> : null}
            {t('action.save')}
          </Button>
        </>
      }
    >
      <form id={formId} method="post" onSubmit={(e) => void guardar(e)} class="space-y-4">
        {error ? (
          <p role="alert" class="text-danger-text">
            {error}
          </p>
        ) : null}
        <fieldset disabled={busy} class="space-y-3">
          {modelo.clave === 'contacto' ? (
            <AvisoDuplicado
              nif={valores['nif'] ?? ''}
              correo={valores['correo'] ?? ''}
              pais={pais}
              t={t}
              accion="dup.use"
              onElegir={onCreado}
            />
          ) : null}
          {modelo.campos
            .filter((c) => !['externo_id', 'tpv_huella', 'tpv_operacion'].includes(c.clave))
            .map((campo) => (
              <CampoDeFormulario
                key={campo.clave}
                prefijo="alta"
                campo={campo}
                valor={valores[campo.clave] ?? ''}
                etiquetas={rotulos}
                error={errores[campo.clave]}
                onCambio={(v, rotulo) => {
                  setValores((prev) => ({ ...prev, [campo.clave]: v }));
                  if (rotulo !== undefined) setRotulos((prev) => ({ ...prev, [v]: rotulo }));
                }}
                t={t}
              />
            ))}
        </fieldset>
      </form>
    </Modal>
  );
}
