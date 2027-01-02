/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una base abierta: sus tablas en pestañas, la rejilla editable, y —según el rol— crear
 * campos y tablas, importar un CSV, exportar y compartir. El rol que llega del servidor
 * solo decide qué se PINTA; cada operación la vuelve a autorizar el servicio.
 */
import type { JSX } from 'preact';
import { useCallback, useEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  anotar,
  Avatar,
  BulkActionBar,
  Button,
  CardIcon,
  cx,
  deshacer,
  Dropdown,
  enCampoDeTexto,
  esAtajoDeApp,
  haySuperposicionAbierta,
  Icon,
  IconButton,
  marcarAppLista,
  MenuItem,
  MenuSeparator,
  nuevoHistorial,
  rehacer,
  sePuedeDeshacer,
  sePuedeRehacer,
  ShortcutsModal,
  Skeleton,
  Tabs,
  useConfirm,
  usePrompt,
  useUltimo,
  type Historial,
} from '@sytue/ui';
import { formatDateTime, type Locale } from '@sytue/i18n';
import type { SytueUser } from '@sytue/auth';
import { HttpError } from '@sytue/api-clients';
import type {
  BasesAttachment,
  BasesBase,
  BasesCellResult,
  BasesField,
  BasesNewField,
  BasesPresence,
  BasesRecord,
  BasesSummary,
  BasesTable,
  BasesValue,
  BasesView,
  BasesViewConfig,
  BasesViewKind,
} from '@sytue/api-clients/bases';
import {
  DialogoBorrarCampo,
  DialogoCampo,
  DialogoDefectoCampo,
  DialogoFormulaCampo,
  DialogoImportar,
  DialogoOpcionesCampo,
  DialogoRenombrarCampo,
  DialogoVarios,
} from '../components/Dialogos.js';
import { useChoques, type Choque } from '../components/Choques.js';
import { DialogoCompartir } from '../components/DialogoCompartir.js';
import { DialogoAdjuntos } from '../components/DialogoAdjuntos.js';
import { DialogoConexiones } from '../components/DialogoConexiones.js';
import { DialogoDatos } from '../components/DialogoDatos.js';
import { DialogoAnadirCsv } from '../components/DialogoAnadirCsv.js';
import { DialogoDuplicarTabla } from '../components/DialogoDuplicarTabla.js';
import { DialogoGrafico } from '../components/DialogoGrafico.js';
import { DialogoVista } from '../components/DialogoVista.js';
import { FichaRegistro } from '../components/FichaRegistro.js';
import type { CrearEnlazado } from '../components/ListaDeVarios.js';
import { AvanceDeLote, DialogoValorEnLote } from '../components/Lotes.js';
import { BarraDatos } from '../components/BarraDatos.js';
import { BarraLectura } from '../components/BarraLectura.js';
import { Marco } from '../components/Marco.js';
import { PanelActividad, DialogoDescripcion } from '../components/PanelActividad.js';
import { PanelComentarios } from '../components/PanelComentarios.js';
import { PanelFormulario } from '../components/PanelFormulario.js';
import { PanelScripts } from '../components/PanelScripts.js';
import { Rejilla, type AccionCampo } from '../components/Rejilla.js';
import { VacioGuiado } from '../components/VacioGuiado.js';
import { esRecorte, vacioDe } from '../lib/vacios.js';
import { Tablero } from '../components/Tablero.js';
import { Galeria } from '../components/Galeria.js';
import { camposVisibles, datosDeColumna } from '../lib/vistas.js';
import { useT } from '../i18n/index.js';
import { cliente, mensajeDeError } from '../lib/api.js';
import { tonoDeBase } from '../lib/aspecto.js';
import { alReves, mismoValor, valorDeCelda, type CambioDeCelda } from '../lib/celdas.js';
import { consultaDeRegistro, registroDelEnlace } from '../lib/comentarios.js';
import { CopiaAMedias, copiaDeRegistro, copiarEsquema, type MapaDeIds } from '../lib/copiar.js';
import { admiteDefecto } from '../lib/defectos.js';
import { moverCampo as moverCampoEn } from '../lib/esquema.js';
import { hayCambios } from '../lib/ficha.js';
import {
  SIN_LECTURA,
  consultaDeExportacion,
  crearTurnos,
  hayLectura,
  hoyLocal,
  opcionesDeLectura,
  type Lectura,
} from '../lib/lectura.js';
import { camposRepartibles, todosLosRegistros } from '../lib/grafico.js';
import { esDeLaFila, reintentar } from '../lib/lote.js';
import type { CambioDeFila } from '../lib/rango.js';
import {
  alternarEn,
  conEntrada,
  generalesDe,
  guardarBase,
  guardarGenerales,
  guardarTabla,
  leerBase,
  leerGenerales,
  leerTabla,
  tablaDe,
  type RecuerdosTabla,
} from '../lib/recuerdos.js';
import { useLote } from '../lib/useLote.js';
import { gruposDeAtajos } from '../lib/atajos.js';
import { MAX_OPCIONES_ENLACE, PAGINA } from '../lib/limites.js';
import { errorDeAdjunto, MAX_BYTES_ADJUNTO } from '../lib/adjuntos.js';
import { campoDeAdjuntos, esCSV, llevaFicheros } from '../lib/pegar.js';
import { ruta } from '../lib/rutas.js';
import {
  idAleatorio,
  personasPresentes,
  planDe,
  presentesPorCelda,
  seguir,
} from '../lib/tiemporeal.js';
import {
  SIN_VENTANAS,
  anadir,
  avanzar,
  cursorAnterior,
  editar,
  empezar,
  retroceder,
  type Ventanas,
} from '../lib/ventanas.js';
import {
  datosDeNombre,
  etiquetaDeRegistro,
  enlacesDe,
  puedeComentar,
  puedeEscribir,
  puedeEsquema,
} from '../lib/valores.js';

interface Props {
  baseId: string;
  locale: Locale;
  user: SytueUser;
  hubBaseUrl: string;
}

type Dialogo =
  | { tipo: 'campo' }
  | { tipo: 'editarCampo'; accion: AccionCampo; campo: BasesField }
  | { tipo: 'compartir' }
  | { tipo: 'importar'; fichero?: File }
  | { tipo: 'vista' }
  | { tipo: 'editarVista'; vista: BasesView }
  | { tipo: 'conexiones' }
  /** «Obtener datos»: con `tabla`, de dónde y cuándo se llena esa. */
  | { tipo: 'datos'; tabla?: BasesTable }
  | { tipo: 'scripts' }
  | { tipo: 'actividad' }
  | { tipo: 'descripcion' }
  | { tipo: 'duplicarTabla' }
  | { tipo: 'anadirCsv' }
  | { tipo: 'grafico'; analisis?: boolean }
  | { tipo: 'valorEnLote' }
  | { tipo: 'varios'; registro: BasesRecord; campo: BasesField }
  | { tipo: 'adjuntos'; registro: string; campo: BasesField };

/**
 * La ficha abierta: el registro TAL COMO SE ABRIÓ (lo que se guarda se compara con él, no
 * con el de ahora) y si se acaba de añadir. Con `tabla`, es de otra tabla: un registro
 * enlazado, que al cerrarse devuelve a la ficha desde la que se abrió (`volver`).
 */
interface Ficha {
  registro: BasesRecord;
  nuevo: boolean;
  tabla?: BasesTable;
  volver?: Ficha;
}

export function BaseApp({ baseId, locale, user, hubBaseUrl }: Props): JSX.Element {
  const t = useT(locale);
  const { confirmar, dialogo: dialogoConfirmar } = useConfirm();
  const { preguntar, dialogo: dialogoPreguntar } = usePrompt();

  const [base, setBase] = useState<BasesBase | null>(null);
  const [tablas, setTablas] = useState<BasesTable[]>([]);
  const [activa, setActiva] = useState('');
  const [campos, setCampos] = useState<BasesField[]>([]);
  // La rejilla carga por ventanas (`lib/ventanas.ts`): nunca la tabla entera.
  const [ventanas, setVentanas] = useState<Ventanas>(SIN_VENTANAS);
  const ventanasRef = useRef(ventanas);
  useEffect(() => {
    ventanasRef.current = ventanas;
  }, [ventanas]);
  const registros = useMemo(() => ventanas.paginas.flat(), [ventanas]);
  const hayMas = ventanas.siguiente !== '';
  const hayAntes = ventanas.primera > 0;
  const setRegistros = (fn: (rs: BasesRecord[]) => BasesRecord[]): void =>
    setVentanas((v) => editar(v, fn));
  const [rolTabla, setRolTabla] = useState<BasesTable['role']>(undefined);
  const [etiquetas, setEtiquetas] = useState<Record<string, Map<string, string>>>({});
  const [opciones, setOpciones] = useState<Record<string, { id: string; etiqueta: string }[]>>({});
  const [cargando, setCargando] = useState(true);
  const [error, setError] = useState('');
  const [errorDialogo, setErrorDialogo] = useState('');
  const [ocupado, setOcupado] = useState(false);
  const [dialogo, setDialogo] = useState<Dialogo | null>(null);
  const [estado, setEstado] = useState('');
  /** Hay fórmulas pendientes de recalcular en la tabla que se mira. */
  const [recalculando, setRecalculando] = useState(false);
  /** Se está trayendo de su origen lo de la tabla abierta. */
  const [actualizando, setActualizando] = useState(false);
  const [vistas, setVistas] = useState<BasesView[]>([]);
  /**
   * El pie con los totales de la vista: si está encendido (por persona y navegador) y lo
   * último que contó el servicio. Apagado por defecto, porque cada cuenta es una pasada
   * por la tabla entera.
   */
  const [generales, setGenerales] = useState(() => generalesDe(null));
  const conPie = generales.pie;
  const [resumen, setResumen] = useState<BasesSummary | null>(null);
  /** La hoja de atajos de teclado («?»). */
  const [verAtajos, setVerAtajos] = useState(false);
  /** La vista guardada que se está mirando; '' = todos los registros, en rejilla. */
  const [vistaId, setVistaId] = useState('');
  // Búsqueda y orden de un momento, encima de la vista; se leen por ref para que todas
  // las recargas (tiempo real, «cargar más») pidan lo mismo que se está viendo.
  const [lectura, setLectura] = useState<Lectura>(SIN_LECTURA);
  const lecturaRef = useUltimo(lectura);
  const turnos = useMemo(crearTurnos, []);
  /** El registro cuyos comentarios están abiertos en el panel lateral. */
  const [comentando, setComentando] = useState<{
    id: string;
    nombre: string;
    rol?: BasesTable['role'];
  } | null>(null);
  const [ficha, setFicha] = useState<Ficha | null>(null);
  /** Por qué no se pudo hacer algo desde la ficha: la página de detrás no se ve. */
  const [errorFicha, setErrorFicha] = useState('');
  /** Lo que este dispositivo recuerda de la tabla: anchos, color, cálculos y lo plegado. */
  const [ajustes, setAjustes] = useState<RecuerdosTabla>(() => tablaDe(null));
  /** Las filas marcadas para hacer algo con todas a la vez. */
  const [marcadas, setMarcadas] = useState<ReadonlySet<string>>(new Set());
  /** Los cambios de celda que se pueden deshacer: cada paso, las celdas que tocó. */
  const [historial, setHistorial] = useState<Historial<CambioDeCelda[]>>(nuevoHistorial);
  const { lote, conLote, parar, balance } = useLote(t);
  /** Cómo acabó un trabajo de muchas filas. Va aparte de `error`, que una recarga limpia. */
  const [aviso, setAviso] = useState('');
  /** El enlace a un registro con el que se entró se atiende una vez, no en cada recarga. */
  const enlaceAtendidoRef = useRef(false);
  /** Tiempo real: quién más está, si el flujo está caído y si se ha perdido el acceso. */
  const [presentes, setPresentes] = useState<BasesPresence[]>([]);
  const [sinConexion, setSinConexion] = useState(false);
  const [sinAcceso, setSinAcceso] = useState(false);
  /** Sube cuando el flujo dice que han cambiado los comentarios del registro abierto. */
  const [versionComentarios, setVersionComentarios] = useState(0);
  /** Esta pestaña, y las operaciones de celda que ha lanzado (su eco no se vuelve a pedir). */
  const [conn] = useState(idAleatorio);
  const propiasRef = useRef(new Set<string>());
  /** Lo último que ha escrito esta pestaña en cada celda (`registro:campo`). */
  const escritoRef = useRef(new Map<string, BasesValue>());
  const celdaConFocoRef = useRef<{ registro: string; campo: string } | null>(null);

  const tabla = tablas.find((x) => x.id === activa);
  const rolBase = base?.role || undefined;
  const esPropietario = puedeEsquema(rolBase);
  const puedeEditar = puedeEscribir(rolTabla ?? rolBase);
  // Las filas de una tabla que se llena de fuera no se escriben a mano: desaparecerían al
  // actualizarla. Sus vistas, sus fórmulas y sus comentarios sí son de aquí.
  const escribeFilas = puedeEditar && !tabla?.feed;
  /** Si se pueden escribir registros en otra tabla de la base (la de un enlace). */
  const escribeEn = (x: BasesTable): boolean => puedeEscribir(x.role ?? rolBase) && !x.feed;
  // Los scripts son de quien tiene un rol en la base y es de la organización: una persona
  // invitada de fuera (`host_org`) o con acceso solo a alguna tabla no los usa.
  const puedeScripts = Boolean(rolBase) && !base?.host_org;

  /** Las opciones y los nombres de los campos de enlace: los registros de cada destino. */
  const cargarOpciones = useCallback(async (deCampos: BasesField[]): Promise<void> => {
    const destinos = deCampos.flatMap((c) => (c.kind === 'link' ? (c.link_table_id ?? []) : []));
    for (const dest of new Set(destinos)) {
      const otra = await cliente().listRecords(dest, { limit: MAX_OPCIONES_ENLACE });
      const lista = otra.records.map((r) => ({
        id: r.id,
        etiqueta: etiquetaDeRegistro(otra.fields, r),
      }));
      setOpciones((o) => ({ ...o, [dest]: lista }));
      setEtiquetas((m) => ({ ...m, [dest]: new Map(lista.map((x) => [x.id, x.etiqueta])) }));
    }
  }, []);

  const cargarEstructura = useCallback(async () => {
    // La tabla abierta, si sigue ahí; al entrar, la última que se miró en esta base.
    const alElegir =
      (ts: BasesTable[]) =>
      (a: string): string =>
        [a, leerBase(user.id, baseId).tabla].find((id) => ts.some((x) => x.id === id)) ??
        ts[0]?.id ??
        '';
    try {
      const [b, ts] = await Promise.all([cliente().getBase(baseId), cliente().listTables(baseId)]);
      setBase(b);
      setTablas(ts);
      // Un enlace a un registro manda sobre lo recordado: el de un aviso de comentario
      // abre su hilo; el que se copia de una ficha, la ficha.
      const enlace = enlaceAtendidoRef.current ? null : registroDelEnlace(window.location.search);
      enlaceAtendidoRef.current = true;
      const pedida = enlace && ts.some((x) => x.id === enlace.tabla) ? enlace : null;
      setActiva(pedida ? pedida.tabla : alElegir(ts));
      if (pedida?.ficha) {
        cliente()
          .getRecord(pedida.registro)
          .then((registro) => setFicha({ registro, nuevo: false }))
          .catch(() => setAviso(t('record.linkGone')));
      } else if (pedida) setComentando((c) => c ?? { id: pedida.registro, nombre: '' });
      setError('');
    } catch (e) {
      // Quien solo accede a alguna tabla no puede leer la base (404): se queda con las tablas.
      if (e instanceof HttpError && e.status === 404) {
        try {
          const ts = await cliente().listTables(baseId);
          setTablas(ts);
          setActiva(alElegir(ts));
          setBase({
            id: baseId,
            name: '',
            description: '',
            owner_sub: '',
            role: '',
            created_at: '',
            updated_at: '',
          });
          return;
        } catch {
          /* cae al mensaje de abajo */
        }
      }
      setError(mensajeDeError(e, t));
    }
  }, [baseId, user.id, t]);

  useEffect(() => {
    void cargarEstructura().finally(() => setCargando(false));
  }, [cargarEstructura]);

  // `sytue:app-ready`: la base con sus tablas y campos (o su fallo) ya está pintada, como
  // la lista de bases (BasesApp). Sin la marca, la bóveda esperaba 5 s para abrirse.
  useEffect(() => {
    if (!cargando) marcarAppLista();
  }, [cargando]);

  /** Carga la primera ventana ('inicio'), la que sigue ('mas') o la anterior ('antes'). */
  const cargarRegistros = useCallback(
    async function cargar(
      tablaId: string,
      vista = '',
      hacia: 'inicio' | 'mas' | 'antes' = 'inicio',
    ): Promise<void> {
      const v = hacia === 'inicio' ? SIN_VENTANAS : ventanasRef.current;
      const cursor = hacia === 'mas' ? v.siguiente : hacia === 'antes' ? cursorAnterior(v) : '';
      if (cursor === null) return;
      const turno = hacia === 'inicio' ? turnos.nuevo() : turnos.actual();
      try {
        const pag = await cliente().listRecords(tablaId, {
          limit: PAGINA,
          ...(cursor ? { cursor } : {}),
          ...(vista ? { view: vista } : {}),
          ...opcionesDeLectura(lecturaRef.current),
        });
        if (!turnos.vigente(turno)) return;
        setCampos(pag.fields);
        setRolTabla(pag.role);
        setRecalculando(pag.recalculating === true);
        const nuevas =
          hacia === 'mas' ? avanzar(v, pag) : hacia === 'antes' ? retroceder(v, pag) : empezar(pag);
        setVentanas(nuevas);
        setError('');
        if (hacia !== 'inicio') {
          const desde = nuevas.primera * PAGINA;
          setEstado(
            t('grid.window', { from: desde + 1, to: desde + nuevas.paginas.flat().length }),
          );
          return;
        }
        await cargarOpciones(pag.fields);
      } catch (e) {
        if (!turnos.vigente(turno)) return; // el fallo de una lectura ya dejada atrás
        // El cursor es del orden de la vista: si la vista cambió, se vuelve a empezar.
        if (hacia !== 'inicio' && e instanceof HttpError && e.status === 422)
          return cargar(tablaId, vista);
        setError(mensajeDeError(e, t));
      }
    },
    [t, turnos, lecturaRef, cargarOpciones],
  );

  // Lo recordado se lee al montar, no al pintar en el servidor, para que la primera
  // pintura del servidor y la del navegador coincidan.
  useEffect(() => setGenerales(leerGenerales(user.id)), [user.id]);

  // El pie se pide al servicio con lo mismo que la rejilla (vista, búsqueda, día), y otra
  // vez cuando cambian los registros cargados: una celda editada mueve la suma. Con un
  // respiro, para que pegar cien filas no sean cien cuentas.
  useEffect(() => {
    if (!conPie || !activa) {
      setResumen(null);
      return;
    }
    let vigente = true;
    const reloj = setTimeout(() => {
      cliente()
        .summary(activa, {
          ...(vistaId ? { view: vistaId } : {}),
          ...opcionesDeLectura(lectura),
        })
        .then((r) => {
          if (vigente) setResumen(r);
        })
        .catch(() => {
          // Sin pie si falla: la rejilla sigue sirviendo y no se enseñan cifras viejas.
          if (vigente) setResumen(null);
        });
    }, 400);
    return () => {
      vigente = false;
      clearTimeout(reloj);
    };
  }, [conPie, activa, vistaId, lectura, ventanas]);

  // «?» abre la hoja de atajos, si no se está escribiendo ni hay otra capa delante. En una
  // celda de texto «?» empieza a escribirla: la rejilla ya la ha atendido
  // (`defaultPrevented`) y aquí no se abre nada encima.
  useEffect(() => {
    const alPulsar = (ev: KeyboardEvent): void => {
      if (ev.key !== '?' || ev.defaultPrevented || !esAtajoDeApp(ev)) return;
      ev.preventDefault();
      setVerAtajos(true);
    };
    window.addEventListener('keydown', alPulsar);
    return () => window.removeEventListener('keydown', alPulsar);
  }, []);

  // Al cambiar de tabla: sus vistas guardadas, y se vuelve a la última que se miró en
  // ella. Si esa vista ya no está, a «todos los registros».
  useEffect(() => {
    // La que abre un enlace es de la tabla a la que se va: esa se queda.
    setFicha((f) => (f?.registro.table_id === activa ? f : null));
    setVistaId(activa ? (leerBase(user.id, baseId).vistas[activa] ?? '') : '');
    setLectura(SIN_LECTURA);
    setVistas([]);
    setHistorial(nuevoHistorial());
    setAjustes(leerTabla(user.id, activa));
    if (!activa) return;
    let vigente = true;
    const poner = (vs: BasesView[]): void => {
      if (!vigente) return;
      setVistas(vs);
      setVistaId((v) => (vs.some((x) => x.id === v) ? v : ''));
    };
    cliente()
      .listViews(activa)
      .then(poner)
      .catch(() => poner([]));
    return () => {
      vigente = false;
    };
  }, [activa, baseId, user.id]);

  // Lo marcado es de lo que se está viendo: con otra vista o búsqueda se empieza de cero.
  useEffect(() => setMarcadas(new Set()), [activa, vistaId, lectura]);

  /** Cambia de tabla o de vista por decisión de la persona, y lo recuerda para la próxima. */
  function verTabla(id: string): void {
    setActiva(id);
    guardarBase(user.id, baseId, { ...leerBase(user.id, baseId), tabla: id });
  }
  function verVista(id: string): void {
    setVistaId(id);
    const b = leerBase(user.id, baseId);
    guardarBase(user.id, baseId, {
      tabla: activa,
      vistas: conEntrada(b.vistas, activa, id || undefined),
    });
  }
  function ajustar(parcial: Partial<RecuerdosTabla>): void {
    const nuevos = { ...ajustes, ...parcial };
    setAjustes(nuevos);
    guardarTabla(user.id, activa, nuevos);
  }
  const plegadas = ajustes.plegadas[vistaId] ?? [];
  const plegar = (valor: string): void => {
    const lista = alternarEn(plegadas, valor);
    ajustar({
      plegadas: conEntrada(ajustes.plegadas, vistaId, lista.length > 0 ? lista : undefined),
    });
  };

  useEffect(() => {
    if (!activa) {
      setCampos([]);
      setVentanas(SIN_VENTANAS);
      return;
    }
    setVentanas(SIN_VENTANAS);
    void cargarRegistros(activa, vistaId);
  }, [activa, vistaId, lectura, cargarRegistros]);

  /** Lo que se mira ahora, para lo que contesta más tarde: un lote largo, el tiempo real. */
  const enVivoRef = useRef({
    activa,
    vistaId,
    hayMas,
    comentando,
    cargarEstructura,
    cargarRegistros,
  });
  useEffect(() => {
    enVivoRef.current = { activa, vistaId, hayMas, comentando, cargarEstructura, cargarRegistros };
  });

  /**
   * Los campos de la tabla de un registro, no los de la rejilla: el enlace a uno abre su
   * ficha antes de que la rejilla haya cargado los suyos, y una ficha que nace sin campos
   * guardaría vacío lo que no llegó a enseñar.
   */
  const camposDe = (r: BasesRecord): BasesField[] =>
    tablas.find((x) => x.id === r.table_id)?.fields ?? campos;
  const { elegir, dialogo: dialogoChoque } = useChoques(t, camposDe, etiquetas);

  /**
   * Escribe celdas de un registro, una a una, como operaciones con identificador: no
   * piden la versión del registro, así que dos personas en celdas distintas no se
   * estorban. En la misma, el servicio no pisa lo que `r` no tenía: esa vuelve en `chocan`.
   * Devuelve además cómo queda el registro, lo que se puede deshacer y el fallo que lo
   * paró, si lo hubo. `pisado` es de un servicio anterior, que escribe igual: no se puede
   * deshacer, porque no traería lo de la otra persona.
   */
  async function escribir(
    r: BasesRecord,
    data: Record<string, BasesValue>,
    links: Record<string, string[]> = {},
  ): Promise<{
    registro: BasesRecord;
    paso: CambioDeCelda[];
    chocan: Choque[];
    pisado: boolean;
    error: unknown;
  }> {
    const out = {
      registro: r,
      paso: [] as CambioDeCelda[],
      chocan: [] as Choque[],
      pisado: false,
      error: null as unknown,
    };
    const celdas = [
      ...Object.entries(data).map(([campo, despues]) => ({ campo, enlace: false, despues })),
      ...Object.entries(links).map(([campo, despues]) => ({ campo, enlace: true, despues })),
    ];
    try {
      for (const { campo, enlace, despues } of celdas) {
        const clave = `${r.id}:${campo}`;
        const enviar = (expected: BasesValue): Promise<BasesCellResult> => {
          const op = idAleatorio();
          propiasRef.current.add(op);
          const celda = enlace ? { links: despues as string[] } : { value: despues };
          return reintentar(() => cliente().writeCell(r.id, campo, { ...celda, expected }, op));
        };
        let antes = valorDeCelda(r, campo, enlace);
        let res = await enviar(antes);
        let hay = valorDeCelda(res.record, campo, enlace);
        // Si lo que hay lo ha escrito esta pestaña, no choca con nadie: `r` es de antes de
        // que volviera la respuesta (la misma celda dos veces seguidas, con una red lenta).
        const mio = escritoRef.current.get(clave);
        if (res.rejected && mio !== undefined && mismoValor(mio, hay, enlace)) {
          antes = hay;
          res = await enviar(antes);
          hay = valorDeCelda(res.record, campo, enlace);
        }
        out.registro = res.record;
        setRegistros((rs) => rs.map((x) => (x.id === r.id ? res.record : x)));
        if (res.rejected) {
          out.chocan.push({ registro: res.record, campo, enlace, mio: despues });
          continue;
        }
        escritoRef.current.set(clave, hay);
        if (res.conflict) out.pisado = true;
        else out.paso.push({ registro: r.id, campo, enlace, antes, despues: hay });
      }
    } catch (e) {
      out.error = e ?? new Error();
    }
    return out;
  }

  /** Apunta un paso que se puede deshacer. */
  const apuntar = (paso: CambioDeCelda[]): void => {
    if (paso.length > 0) setHistorial((h) => anotar(h, paso));
  };

  /**
   * Pregunta con cuál quedarse en las celdas que otra persona ha cambiado. Lo mío se escribe
   * sobre lo que se acaba de enseñar: si ha vuelto a cambiar, se vuelve a preguntar. Las dos
   * respuestas se apuntan, así que deshacer trae la otra. Devuelve el fallo, si lo hubo.
   */
  async function resolver(chocan: Choque[]): Promise<unknown> {
    while (chocan.length > 0) {
      if (!(await elegir(chocan))) {
        apuntar(
          chocan.map(({ registro: r, campo, enlace, mio }) => ({
            registro: r.id,
            campo,
            enlace,
            antes: mio,
            despues: valorDeCelda(r, campo, enlace),
          })),
        );
        return null;
      }
      const otraVez: Choque[] = [];
      const paso: CambioDeCelda[] = [];
      let error: unknown = null;
      for (const { registro: r, campo, enlace, mio } of chocan) {
        const x = enlace
          ? await escribir(r, {}, { [campo]: mio as string[] })
          : await escribir(r, { [campo]: mio });
        paso.push(...x.paso);
        otraVez.push(...x.chocan);
        error ??= x.error;
        if (x.error && !esDeLaFila(x.error)) break; // sin red o sin sesión fallarían todas
      }
      apuntar(paso);
      if (error) return error;
      chocan = otraVez;
    }
    return null;
  }

  /** Escribe celdas de un registro, preguntando en las que chocan con otra persona. */
  async function guardar(
    r: BasesRecord,
    data: Record<string, BasesValue>,
    links?: Record<string, string[]>,
  ): Promise<unknown> {
    const x = await escribir(r, data, links);
    apuntar(x.paso);
    if (x.pisado) setEstado(t('rt.overwrote'));
    return (await resolver(x.chocan)) ?? x.error;
  }

  async function cambiar(
    r: BasesRecord,
    data: Record<string, BasesValue>,
    links?: Record<string, string[]>,
  ): Promise<string | null> {
    const error = await guardar(r, data, links);
    return error ? mensajeDeError(error, t) : null;
  }

  /** Cambia celdas de muchas filas (pegar, rellenar, un valor para todas): un solo paso. */
  async function cambiarVarios(cambios: CambioDeFila[]): Promise<string | null> {
    const enTabla = activa;
    const paso: CambioDeCelda[] = [];
    const chocan: Choque[] = [];
    let pisado = false;
    const r = await conLote(t('batch.saving'), cambios, async ({ registro, datos }) => {
      const x = await escribir(registro, datos);
      paso.push(...x.paso);
      chocan.push(...x.chocan);
      pisado = pisado || x.pisado;
      if (x.error) throw x.error as Error;
    });
    // La historia es de la tabla que se mira: si se ha cambiado a otra, ya empezó de cero.
    if (enVivoRef.current.activa === enTabla) apuntar(paso);
    if (pisado) setEstado(t('rt.overwrote'));
    const error = await resolver(chocan);
    return balance(r) ?? (error ? mensajeDeError(error, t) : null);
  }

  /**
   * Deshace o rehace el último paso, celda a celda. Una celda que alguien ha cambiado
   * después se deja como está, y se dice: lo mío ya no es lo que hay en ella.
   */
  async function moverHistoria(sentido: 'deshacer' | 'rehacer'): Promise<void> {
    const atras = sentido === 'deshacer';
    const paso = (atras ? historial.pasado : historial.futuro).at(-1);
    if (!paso || lote || !escribeFilas || sinAcceso) return;
    setAviso('');
    let saltadas = 0;
    let deOtra = false;
    let pisado = false;
    // Cada registro se pide al servicio: lo de la pantalla puede ir por detrás de lo que
    // otra persona acaba de escribir.
    const ahora = new Map<string, BasesRecord>();
    const r = await conLote(
      t(atras ? 'history.undo' : 'history.redo'),
      atras ? alReves(paso) : paso,
      async (c) => {
        const actual =
          ahora.get(c.registro) ?? (await reintentar(() => cliente().getRecord(c.registro)));
        ahora.set(c.registro, actual);
        deOtra ||= actual.table_id !== activa;
        if (!mismoValor(valorDeCelda(actual, c.campo, c.enlace), c.antes, c.enlace)) {
          saltadas++;
          setRegistros((rs) => rs.map((y) => (y.id === actual.id ? actual : y)));
          return;
        }
        const x = c.enlace
          ? await escribir(actual, {}, { [c.campo]: c.despues as string[] })
          : await escribir(actual, { [c.campo]: c.despues });
        ahora.set(c.registro, x.registro);
        // Cambiada entre leerla y escribirla: se deja como está, igual que las de arriba.
        saltadas += x.chocan.length;
        pisado ||= x.pisado;
        if (x.error) throw x.error as Error;
      },
    );
    const mal = balance(r);
    // Lo escrito en la ficha de un registro enlazado: su nombre se lee en esta tabla.
    if (deOtra) await cargarRegistros(activa, vistaId);
    // Sin red o sin sesión no se ha movido nada: el paso se queda para volver a intentarlo.
    if (r.hechas > 0 || esDeLaFila(r.error))
      setHistorial((h) => (atras ? deshacer(h, paso) : rehacer(h, paso))?.historial ?? h);
    if (mal || saltadas > 0)
      setAviso(
        [mal, saltadas > 0 ? t('history.skipped', { n: saltadas }) : ''].filter(Boolean).join(' '),
      );
    else setEstado(t(pisado ? 'rt.overwrote' : 'grid.saved'));
  }
  const moverHistoriaRef = useUltimo(moverHistoria);

  // Ctrl/⌘+Z y sus dos «rehacer». Escribiendo en un campo son del campo, y con un diálogo
  // delante, de nadie.
  useEffect(() => {
    const alPulsar = (e: KeyboardEvent): void => {
      if (!(e.ctrlKey || e.metaKey) || e.altKey || e.defaultPrevented) return;
      if (enCampoDeTexto(e.target) || haySuperposicionAbierta()) return;
      const tecla = e.key.toLowerCase();
      const atras = tecla === 'z' && !e.shiftKey;
      if (!atras && !(tecla === 'z' && e.shiftKey) && !(tecla === 'y' && !e.shiftKey)) return;
      e.preventDefault();
      void moverHistoriaRef.current(atras ? 'deshacer' : 'rehacer');
    };
    window.addEventListener('keydown', alPulsar);
    return () => window.removeEventListener('keydown', alPulsar);
  }, [moverHistoriaRef]);

  /** Pone un registro nuevo en la rejilla, si sigue abierta su tabla. */
  const alAlta = (r: BasesRecord): void => {
    if (enVivoRef.current.activa === r.table_id) setVentanas((v) => anadir(v, r));
  };

  /** Añade un registro con `datos` de partida (los de la columna del tablero, si viene de ahí). */
  async function nuevoRegistro(datos: Record<string, BasesValue> = {}): Promise<void> {
    try {
      const r = await cliente().createRecord(activa, datos, undefined, hoyLocal());
      alAlta(r);
      setEstado(t('grid.added'));
      // Añadir es rellenar: la ficha del registro nuevo se abre sola.
      setFicha({ registro: r, nuevo: true });
    } catch (e) {
      setError(mensajeDeError(e, t));
    }
  }

  /**
   * Crea, en orden, los registros de las filas pegadas que no cabían en las que hay. No
   * abre la ficha: quien pega un bloque ya ha rellenado los valores.
   */
  async function crearVarios(filas: Record<string, BasesValue>[]): Promise<string | null> {
    const enTabla = activa;
    const r = await conLote(t('batch.adding'), filas, async (datos) => {
      alAlta(await reintentar(() => cliente().createRecord(enTabla, datos, undefined, hoyLocal())));
    });
    if (r.hechas > 0) setEstado(t('grid.added'));
    return balance(r);
  }

  /** Añade a la tabla las filas de un CSV ya emparejado y dice cuántas han entrado. */
  async function anadirCsv(filas: Record<string, BasesValue>[]): Promise<void> {
    setDialogo(null);
    setAviso('');
    setAviso((await crearVarios(filas)) ?? t('append.done', { n: filas.length }));
  }

  /** Las filas marcadas que siguen cargadas: es sobre lo que se actúa y lo que se cuenta. */
  const elegidas = registros.filter((r) => marcadas.has(r.id));

  async function borrarMarcadas(): Promise<void> {
    if (
      !(await confirmar({
        mensaje: t('batch.deleteConfirm', { n: elegidas.length }),
        confirmLabel: t('common.delete'),
        tone: 'danger',
      }))
    )
      return;
    setAviso('');
    // Uno que otro registro enlaza no se borra (el servicio lo niega): cuenta como que no
    // salió y se queda marcado, para mirarlo de uno en uno.
    const r = await conLote(t('batch.deleting'), elegidas, async (x) => {
      await reintentar(() => cliente().deleteRecord(x.id));
      setRegistros((rs) => rs.filter((y) => y.id !== x.id));
    });
    setAviso(balance(r) ?? '');
  }

  async function duplicarMarcadas(): Promise<void> {
    setAviso('');
    const r = await conLote(t('batch.copying'), elegidas, async (x) => {
      alAlta(await reintentar(() => cliente().duplicateRecord(x.id)));
    });
    setAviso(balance(r) ?? '');
    if (r.hechas === r.total) setMarcadas(new Set());
  }

  async function ponerEnMarcadas(campo: BasesField, valor: BasesValue): Promise<void> {
    setDialogo(null);
    setAviso('');
    const cambios = elegidas.map((registro) => ({ registro, datos: { [campo.id]: valor } }));
    setAviso((await cambiarVarios(cambios)) ?? '');
  }

  /**
   * Ficheros soltados sobre la base: un CSV abre «Importar» con él ya elegido (si se
   * puede cambiar el esquema); lo demás, soltado sobre una fila, son adjuntos de esa fila
   * en la columna de adjuntos sobre la que cae o en la primera de la tabla.
   */
  function soltarFicheros(ficheros: File[], r?: BasesRecord, col = -1): void {
    const csv = ficheros.find((f) => esCSV(f.name));
    if (csv && esPropietario) {
      setErrorDialogo('');
      setDialogo({ tipo: 'importar', fichero: csv });
      return;
    }
    // La columna es de las que se ven; si en ella no hay ficheros, vale cualquiera.
    const campo =
      r && escribeFilas ? (campoDeAdjuntos(visibles, col) ?? campoDeAdjuntos(campos, -1)) : null;
    if (r && campo) void subirAdjuntos(r, campo, ficheros);
  }

  /** Sube los ficheros, uno tras otro, al campo de adjuntos de un registro. */
  async function subirAdjuntos(r: BasesRecord, campo: BasesField, ficheros: File[]): Promise<void> {
    setError('');
    // Se avisa ANTES de mandar nada: uno que pasa del tope no se sube ni deja a medias
    // los demás.
    if (ficheros.some((f) => f.size > MAX_BYTES_ADJUNTO)) {
      setError(t('attach.tooLarge'));
      return;
    }
    setEstado(t('attach.uploading'));
    for (const f of ficheros) {
      try {
        const nuevo = await cliente().uploadAttachment(r.id, campo.id, f);
        setRegistros((rs) =>
          rs.map((x) =>
            x.id === r.id
              ? {
                  ...x,
                  attachments: {
                    ...x.attachments,
                    [campo.id]: [...(x.attachments?.[campo.id] ?? []), nuevo],
                  },
                }
              : x,
          ),
        );
      } catch (e) {
        setError(errorDeAdjunto(e, t));
        setEstado('');
        return;
      }
    }
    setEstado(t('grid.saved'));
  }

  async function borrarRegistro(r: BasesRecord): Promise<void> {
    if (
      !(await confirmar({
        mensaje: t('grid.deleteConfirm'),
        confirmLabel: t('common.delete'),
        tone: 'danger',
      }))
    )
      return;
    try {
      await cliente().deleteRecord(r.id);
      setRegistros((rs) => rs.filter((x) => x.id !== r.id));
    } catch (e) {
      if (e instanceof HttpError && e.code === 'referenced' && esPropietario) {
        if (
          await confirmar({
            mensaje: t('grid.forceConfirm'),
            confirmLabel: t('common.delete'),
            tone: 'danger',
          })
        ) {
          try {
            await cliente().deleteRecord(r.id, true);
            setRegistros((rs) => rs.filter((x) => x.id !== r.id));
            return;
          } catch (e2) {
            setError(mensajeDeError(e2, t));
            return;
          }
        }
        return;
      }
      setError(mensajeDeError(e, t));
    }
  }

  /**
   * Lo que guarda la ficha. Se cierra ANTES de escribir, como en Fyne: el foco vuelve a
   * la fila y lo escrito viaja celda a celda con `cambiar`. Con `otro`, se añade después
   * un registro y se abre su ficha, para rellenar una tabla seguida.
   */
  async function guardarFicha(
    datos: Record<string, BasesValue>,
    enlaces: Record<string, string[]>,
    otro: boolean,
  ): Promise<void> {
    if (!ficha) return;
    const { registro, tabla: deOtra, volver } = ficha;
    // Con otra ficha detrás se cierra al acabar: su fallo, dicho en la página, no se vería.
    if (!volver) cerrarFicha();
    if (hayCambios({ datos, enlaces, invalidos: [] })) {
      const err = await cambiar(registro, datos, enlaces);
      // El nombre de uno enlazado, y las fórmulas que lo leen, se ven en esta tabla.
      if (deOtra) await cargarRegistros(activa, vistaId);
      if (err) {
        (volver ? setErrorFicha : setError)(err);
        return;
      }
    }
    if (volver) setFicha((f) => (f?.registro.id === registro.id ? volver : f));
    if (otro) await nuevoRegistro();
  }

  /** Cierra la ficha; la de un registro enlazado devuelve a la que lo abrió. */
  function cerrarFicha(): void {
    setErrorFicha('');
    setFicha(ficha?.volver ?? null);
  }

  /**
   * Abre un registro enlazado desde su celda o desde la ficha de otro, guardando antes lo
   * cambiado en ella. Su tabla puede no ser la abierta (ni verse entera): se pide él solo.
   */
  async function abrirEnlazado(
    campo: BasesField,
    id: string,
    datos: Record<string, BasesValue> = {},
    enlaces: Record<string, string[]> = {},
  ): Promise<void> {
    setErrorFicha('');
    const fallo = (e: unknown): void => (ficha ? setErrorFicha : setError)(mensajeDeError(e, t));
    let volver = ficha && fichaActual ? { ...ficha, registro: fichaActual } : undefined;
    const destino = tablas.find((x) => x.id === campo.link_table_id);
    try {
      if (ficha && volver && hayCambios({ datos, enlaces, invalidos: [] })) {
        // Contra el registro tal como se abrió, que es lo que se veía al cambiarlo.
        const error = await guardar(ficha.registro, datos, enlaces);
        if (error) throw error as Error;
        volver = { ...ficha, registro: await cliente().getRecord(ficha.registro.id) };
      }
      const registro = await cliente().getRecord(id);
      setFicha({
        registro,
        nuevo: false,
        ...(destino && destino.id !== activa ? { tabla: destino } : {}),
        ...(volver ? { volver } : {}),
      });
      if (destino && destino.id !== activa) void cargarOpciones(destino.fields).catch(() => null);
    } catch (e) {
      fallo(e);
    }
  }

  /** Con qué se crea un registro en la tabla que enlaza `campo`; nada si no se puede. */
  function crearEnlazado(campo: BasesField): CrearEnlazado | undefined {
    const destino = tablas.find((x) => x.id === campo.link_table_id);
    if (campo.kind !== 'link' || !destino || sinAcceso) return undefined;
    if (!escribeEn(destino)) return undefined;
    return async (nombre) => {
      const datos = datosDeNombre(destino.fields, nombre);
      if (!datos) return t('pick.cannotCreate');
      try {
        const r = await cliente().createRecord(destino.id, datos, undefined, hoyLocal());
        const nueva = { id: r.id, etiqueta: etiquetaDeRegistro(destino.fields, r) };
        setOpciones((o) => ({ ...o, [destino.id]: [...(o[destino.id] ?? []), nueva] }));
        setEtiquetas((m) => ({
          ...m,
          [destino.id]: new Map(m[destino.id]).set(nueva.id, nueva.etiqueta),
        }));
        alAlta(r);
        return nueva;
      } catch (e) {
        return mensajeDeError(e, t);
      }
    };
  }

  /** Copia el enlace que abre la ficha de un registro. */
  async function copiarEnlace(r: BasesRecord): Promise<boolean> {
    const url = new URL(ruta(`/base/${baseId}`), window.location.origin);
    url.search = consultaDeRegistro(r.table_id, r.id);
    try {
      await navigator.clipboard.writeText(url.href);
      return true;
    } catch {
      return false;
    }
  }

  /**
   * Pasa la ficha al registro de al lado en la rejilla (el de arriba o el de abajo de lo
   * cargado), guardando antes lo cambiado en el que se deja, como «Guardar».
   */
  async function irEnFicha(
    paso: -1 | 1,
    datos: Record<string, BasesValue>,
    enlaces: Record<string, string[]>,
  ): Promise<void> {
    if (!ficha) return;
    const { registro } = ficha;
    const destino = registros[registros.findIndex((r) => r.id === registro.id) + paso];
    if (!destino) return;
    setFicha({ registro: destino, nuevo: false });
    if (hayCambios({ datos, enlaces, invalidos: [] })) {
      const err = await cambiar(registro, datos, enlaces);
      if (err) setError(err);
    }
  }

  /**
   * Copia un registro en uno nuevo de la misma tabla (valores y enlaces; los adjuntos no,
   * lo dice el botón) y abre su ficha: casi siempre se duplica para cambiar algo.
   */
  async function duplicarRegistro(r: BasesRecord): Promise<void> {
    try {
      const copia = await cliente().duplicateRecord(r.id);
      alAlta(copia);
      setEstado(t('record.duplicated'));
      setFicha({ registro: copia, nuevo: false });
    } catch (e) {
      setError(mensajeDeError(e, t));
    }
  }

  async function guardarVarios(ids: string[]): Promise<void> {
    if (dialogo?.tipo !== 'varios') return;
    const { registro, campo } = dialogo;
    setDialogo(null);
    const err =
      campo.kind === 'link'
        ? await cambiar(registro, {}, { [campo.id]: ids })
        : await cambiar(registro, { [campo.id]: ids.length > 0 ? ids : null });
    if (err) setError(err);
  }

  async function crearCampo(c: BasesNewField): Promise<void> {
    setErrorDialogo('');
    try {
      await cliente().createField(activa, c);
      setDialogo(null);
      await cargarEstructura();
      await cargarRegistros(activa, vistaId);
    } catch (e) {
      setErrorDialogo(mensajeDeError(e, t));
    }
  }

  function abrirAccionCampo(accion: AccionCampo, campo: BasesField): void {
    setErrorDialogo('');
    setDialogo({ tipo: 'editarCampo', accion, campo });
  }

  /**
   * Renombrar, cambiar la fórmula o borrar un campo. El error del servicio se queda en
   * el diálogo, que sigue abierto; si sale bien se recargan la estructura (los nombres y
   * las fórmulas) y los registros (los valores recalculados o ya sin ese campo).
   */
  async function cambiarCampo(op: () => Promise<void>): Promise<void> {
    setOcupado(true);
    setErrorDialogo('');
    try {
      await op();
      setDialogo(null);
      await cargarEstructura();
      await cargarRegistros(activa, vistaId);
    } catch (e) {
      setErrorDialogo(mensajeDeError(e, t));
    } finally {
      setOcupado(false);
    }
  }

  /**
   * Mueve un campo al sitio de otro. Se pinta ya (la columna no espera a la red) y se
   * manda el orden de TODOS los campos de la tabla, no solo de los que se ven; si el
   * servicio lo rechaza (otra persona cambió los campos entretanto), se recarga.
   */
  async function moverCampo(campo: BasesField, destino: BasesField): Promise<void> {
    const todos = tablas.find((x) => x.id === activa)?.fields ?? campos;
    const orden = moverCampoEn(
      todos.map((c) => c.id),
      campo.id,
      destino.id,
    );
    const pos = new Map(orden.map((id, i) => [id, i]));
    const ordenar = (l: BasesField[]): BasesField[] =>
      [...l].sort((a, b) => (pos.get(a.id) ?? 0) - (pos.get(b.id) ?? 0));
    setCampos(ordenar);
    setTablas((ts) => ts.map((x) => (x.id === activa ? { ...x, fields: ordenar(x.fields) } : x)));
    try {
      await cliente().reorderFields(activa, orden);
    } catch (e) {
      setEstado(mensajeDeError(e, t));
      await cargarEstructura();
      await cargarRegistros(activa, vistaId);
    }
  }

  async function crearVista(
    nombre: string,
    tipo: BasesViewKind,
    cfg: BasesViewConfig,
  ): Promise<void> {
    setErrorDialogo('');
    try {
      const v = await cliente().createView(activa, { name: nombre, kind: tipo, config: cfg });
      setDialogo(null);
      setVistas(await cliente().listViews(activa));
      verVista(v.id);
    } catch (e) {
      setErrorDialogo(mensajeDeError(e, t));
    }
  }

  async function editarVista(v: BasesView, nombre: string, cfg: BasesViewConfig): Promise<void> {
    setErrorDialogo('');
    try {
      const nueva = await cliente().updateView(v.id, { name: nombre, config: cfg });
      setDialogo(null);
      setVistas((vs) => vs.map((x) => (x.id === nueva.id ? nueva : x)));
      // El id no cambia, así que el efecto de la vista no salta: los registros se piden
      // otra vez a mano, con los filtros y el orden nuevos.
      if (vistaId === nueva.id) void cargarRegistros(activa, nueva.id);
    } catch (e) {
      setErrorDialogo(mensajeDeError(e, t));
    }
  }

  /**
   * Una vista nueva con la configuración de la que se mira y «(copia)» en el nombre: la
   * forma rápida de tener «Pendientes de Ana» a partir de «Pendientes» sin volver a
   * montar filtro, orden y agrupación. Los enlaces públicos de un formulario no se
   * copian: son de la vista, y abrir otro es decisión de quien la comparte.
   */
  async function duplicarVista(v: BasesView): Promise<void> {
    try {
      const nombre = t('view.copyName', { name: v.name }).slice(0, 120);
      const nueva = await cliente().createView(activa, {
        name: nombre,
        kind: v.kind,
        config: v.config,
      });
      setVistas(await cliente().listViews(activa));
      verVista(nueva.id);
    } catch (e) {
      setError(mensajeDeError(e, t));
    }
  }

  async function borrarVista(v: BasesView): Promise<void> {
    if (
      !(await confirmar({
        mensaje: t('view.deleteConfirm', { name: v.name }),
        confirmLabel: t('common.delete'),
        tone: 'danger',
      }))
    )
      return;
    try {
      await cliente().deleteView(v.id);
      verVista('');
      setVistas((vs) => vs.filter((x) => x.id !== v.id));
    } catch (e) {
      setError(mensajeDeError(e, t));
    }
  }

  /** Una actualización ha salido bien: se dice en la región que lee el lector de pantalla. */
  const contarDatos = (): void =>
    setEstado(t('bases.updated', { date: formatDateTime(locale, new Date()) }));

  async function actualizarDatos(x: BasesTable): Promise<void> {
    setActualizando(true);
    let mal = '';
    try {
      await cliente().refreshTable(x.id);
      contarDatos();
    } catch (e) {
      mal = mensajeDeError(e, t);
    }
    await cargarEstructura();
    await cargarRegistros(x.id, vistaId);
    // Al final: volver a leer con éxito borra el error que hubiera.
    setError(mal);
    setActualizando(false);
  }

  /** Deja de llenar la tabla desde fuera: se queda con lo que tiene y ya se puede escribir. */
  async function desligarDatos(x: BasesTable): Promise<void> {
    if (
      !(await confirmar({
        mensaje: t('data.detachConfirm', { name: x.name }),
        confirmLabel: t('data.detach'),
      }))
    )
      return;
    try {
      await cliente().detachFeed(x.id);
      await cargarEstructura();
    } catch (e) {
      setError(mensajeDeError(e, t));
    }
  }

  async function nuevaTabla(): Promise<void> {
    const nombre = (
      await preguntar({ mensaje: t('table.namePrompt'), confirmLabel: t('table.create') })
    )?.trim();
    if (!nombre) return;
    try {
      const x = await cliente().createTable(baseId, nombre);
      await cargarEstructura();
      verTabla(x.id);
    } catch (e) {
      setError(mensajeDeError(e, t));
    }
  }

  /**
   * Copia la tabla abierta en otra nueva (campos, fórmulas, vistas y, si se pide, sus
   * registros) y la abre. Son muchas operaciones: si una falla con la tabla ya creada, se
   * dice que está a medias en vez de darla por buena o borrarla sin preguntar.
   */
  async function duplicarTabla(nombre: string, conRegistros: boolean): Promise<void> {
    const origen = tabla;
    if (!origen) return;
    setOcupado(true);
    setAviso('');
    const ids: MapaDeIds = new Map();
    let nueva: BasesTable | undefined;
    let mal = '';
    try {
      nueva = await copiarEsquema(cliente(), baseId, nombre, origen, vistas, ids);
      setDialogo(null);
      if (conRegistros) mal = await copiarRegistros(origen, nueva, ids);
    } catch (e) {
      if (e instanceof CopiaAMedias) nueva = e.tabla;
      const causa = mensajeDeError(e instanceof CopiaAMedias ? e.causa : e, t);
      mal = nueva ? `${t('table.copyPartial', { name: nombre })} ${causa}` : causa;
    }
    setOcupado(false);
    setDialogo(null);
    if (nueva) {
      await cargarEstructura();
      verTabla(nueva.id);
    }
    setAviso(mal);
  }

  /** Copia los registros de `origen` en `destino`; devuelve lo que no ha podido copiar. */
  async function copiarRegistros(
    origen: BasesTable,
    destino: BasesTable,
    ids: MapaDeIds,
  ): Promise<string> {
    const { registros: todos } = await todosLosRegistros(cliente(), origen.id, {});
    const propios: { registro: string; campo: string; enlaces: string[] }[] = [];
    let retirados = 0;
    const r = await conLote(t('batch.copying'), todos, async (x) => {
      const copia = copiaDeRegistro(origen.fields, x, ids);
      const nuevo = await reintentar(() =>
        cliente().createRecord(destino.id, copia.datos, copia.enlaces),
      );
      ids.set(x.id, nuevo.id);
      retirados += copia.retirados;
      for (const [campo, enlaces] of Object.entries(copia.propios))
        propios.push({ registro: nuevo.id, campo, enlaces });
    });
    // Los enlaces entre registros de la propia tabla, cuando ya están todos.
    const p = await conLote(t('batch.saving'), propios, async (x) => {
      const links = x.enlaces.flatMap((id) => ids.get(id) ?? []);
      if (links.length > 0)
        await reintentar(() => cliente().writeCell(x.registro, x.campo, { links }, idAleatorio()));
    });
    const mal = [balance(r), balance(p)].filter(Boolean);
    return [
      mal.length > 0 ? t('table.copyPartial', { name: destino.name }) : '',
      ...mal,
      retirados > 0 ? t('table.copyRetired', { n: retirados }) : '',
    ]
      .filter(Boolean)
      .join(' ');
  }

  async function renombrarTabla(): Promise<void> {
    if (!tabla) return;
    const nombre = (await preguntar({ mensaje: t('table.namePrompt'), valor: tabla.name }))?.trim();
    if (!nombre || nombre === tabla.name) return;
    try {
      await cliente().renameTable(tabla.id, nombre);
      await cargarEstructura();
    } catch (e) {
      setError(mensajeDeError(e, t));
    }
  }

  async function borrarTabla(): Promise<void> {
    if (!tabla) return;
    if (
      !(await confirmar({
        mensaje: t('table.deleteConfirm', { name: tabla.name }),
        confirmLabel: t('common.delete'),
        tone: 'danger',
      }))
    )
      return;
    try {
      await cliente().deleteTable(tabla.id);
      await cargarEstructura();
    } catch (e) {
      setError(mensajeDeError(e, t));
    }
  }

  async function renombrarBase(): Promise<void> {
    if (!base) return;
    const nombre = (await preguntar({ mensaje: t('base.namePrompt'), valor: base.name }))?.trim();
    if (!nombre || nombre === base.name) return;
    try {
      await cliente().updateBase(baseId, nombre, base.description);
      await cargarEstructura();
    } catch (e) {
      setError(mensajeDeError(e, t));
    }
  }

  /** La descripción se guarda con el nombre de ahora: el servicio cambia los dos. */
  async function guardarDescripcion(descripcion: string): Promise<void> {
    if (!base) return;
    setOcupado(true);
    setErrorDialogo('');
    try {
      await cliente().updateBase(baseId, base.name, descripcion);
      setDialogo(null);
      await cargarEstructura();
    } catch (e) {
      setErrorDialogo(mensajeDeError(e, t));
    } finally {
      setOcupado(false);
    }
  }

  async function borrarBase(): Promise<void> {
    if (!base) return;
    if (
      !(await confirmar({
        mensaje: t('base.deleteConfirm', { name: base.name }),
        confirmLabel: t('common.delete'),
        tone: 'danger',
      }))
    )
      return;
    try {
      await cliente().deleteBase(baseId);
      window.location.assign(ruta('/'));
    } catch (e) {
      setError(mensajeDeError(e, t));
    }
  }

  async function importar(nombre: string, csv: string): Promise<void> {
    setOcupado(true);
    setErrorDialogo('');
    try {
      const x = await cliente().importCsv(baseId, nombre, csv);
      setDialogo(null);
      await cargarEstructura();
      verTabla(x.id);
    } catch (e) {
      setErrorDialogo(mensajeDeError(e, t));
    } finally {
      setOcupado(false);
    }
  }

  const opcionesVarias = useMemo(() => {
    if (dialogo?.tipo !== 'varios') return [];
    const { campo } = dialogo;
    return campo.kind === 'link'
      ? (opciones[campo.link_table_id ?? ''] ?? [])
      : (campo.choices ?? []).map((o) => ({ id: o, etiqueta: o }));
  }, [dialogo, opciones]);

  const vista = vistas.find((v) => v.id === vistaId);
  const campoTablero =
    vista?.kind === 'kanban'
      ? campos.find((c) => c.id === vista.config.group_by && c.kind === 'select')
      : undefined;
  /** El campo por el que una vista de rejilla agrupa sus filas. */
  const campoGrupos =
    vista?.kind === 'grid'
      ? campos.find((c) => c.id === vista.config.group_by && c.kind === 'select')
      : undefined;
  /** Los campos que enseña la vista, en su orden; sin elegir, todos. */
  const elegidos = vista?.config.fields ?? [];
  const visibles = camposVisibles(campos, elegidos);
  /** Se sabe qué vista se quiere (la recordada) pero aún no cómo es. */
  const esperandoVista = vistaId !== '' && !vista;

  // --- Tiempo real: el flujo de cambios y la presencia de esta base ---
  useEffect(() => {
    let recarga: ReturnType<typeof setTimeout> | null = null;
    // Varias cosas seguidas (una importación, un borrado en cascada) recargan UNA vez.
    const recargar = (estructura: boolean): void => {
      if (recarga) clearTimeout(recarga);
      recarga = setTimeout(() => {
        const v = enVivoRef.current;
        if (estructura) void v.cargarEstructura();
        if (v.activa) void v.cargarRegistros(v.activa, v.vistaId);
      }, 400);
    };
    let primera = true;
    const cerrar = seguir(ruta(`/api/bases/${baseId}/events`), conn, {
      alAbrir: () => {
        setSinConexion(false);
        // Lo que cambiara entre la primera carga y la apertura del flujo no lo cuenta
        // nadie: se vuelve a pedir una vez. Al reconectar ya lo cubre el replay.
        if (primera) recargar(false);
        primera = false;
      },
      alCaer: () => setSinConexion(true),
      alPresencia: setPresentes,
      alResincronizar: () => recargar(true),
      alPerderAcceso: () => {
        setSinAcceso(true);
        setPresentes([]);
      },
      alCambiar: (c) => {
        const v = enVivoRef.current;
        const plan = planDe(c, { tabla: v.activa, propias: propiasRef.current });
        switch (plan.tipo) {
          case 'estructura':
            recargar(true);
            break;
          case 'quitar':
            setVentanas((w) => editar(w, (rs) => rs.filter((x) => x.id !== plan.id)));
            break;
          case 'comentarios':
            if (v.comentando?.id === plan.registro) setVersionComentarios((n) => n + 1);
            break;
          case 'registro':
            // Con una vista (filtro u orden) un alta puede no tocar aquí o ir a otro sitio: se recarga.
            if (plan.nuevo && (v.vistaId || v.hayMas || hayLectura(lecturaRef.current))) {
              if (v.vistaId || hayLectura(lecturaRef.current)) recargar(false);
              break;
            }
            cliente()
              .getRecord(plan.id)
              .then((r) =>
                setVentanas((w) =>
                  w.paginas.some((pg) => pg.some((x) => x.id === r.id))
                    ? editar(w, (rs) => rs.map((x) => (x.id === r.id ? r : x)))
                    : plan.nuevo
                      ? anadir(w, r)
                      : w,
                ),
              )
              .catch(() => undefined);
            break;
          default:
        }
      },
    });
    // Latido: que los demás sepan que esta pestaña sigue aquí, y en qué celda.
    const latir = (): void => {
      const f = celdaConFocoRef.current;
      const v = enVivoRef.current;
      void cliente()
        .heartbeat(baseId, {
          conn,
          ...(v.activa ? { table_id: v.activa } : {}),
          ...(f && v.activa ? { record_id: f.registro, field_id: f.campo } : {}),
        })
        .catch(() => undefined);
    };
    const reloj = setInterval(latir, 10_000);
    const alEnfocar = (): void => latir();
    window.addEventListener('bases:foco', alEnfocar);
    return () => {
      cerrar();
      clearInterval(reloj);
      if (recarga) clearTimeout(recarga);
      window.removeEventListener('bases:foco', alEnfocar);
    };
  }, [baseId, conn, lecturaRef]);

  // La celda con el foco se dice a los demás sin esperar al latido (con un respiro, para
  // no mandar una petición por cada flecha).
  const avisoDeFocoRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const alEnfocarCelda = (r: BasesRecord, campo: BasesField): void => {
    celdaConFocoRef.current = { registro: r.id, campo: campo.id };
    if (avisoDeFocoRef.current) clearTimeout(avisoDeFocoRef.current);
    avisoDeFocoRef.current = setTimeout(() => window.dispatchEvent(new Event('bases:foco')), 300);
  };

  const enCeldas = useMemo(
    () => presentesPorCelda(presentes, activa, conn),
    [presentes, activa, conn],
  );
  const personas = useMemo(() => personasPresentes(presentes, conn), [presentes, conn]);

  const comentar = (r: BasesRecord, de?: BasesTable) =>
    setComentando({
      id: r.id,
      nombre: etiquetaDeRegistro(de?.fields ?? campos, r),
      ...(de?.role ? { rol: de.role } : {}),
    });
  const abrirFicha = (r: BasesRecord) => setFicha({ registro: r, nuevo: false });
  /** El registro de la ficha como está ahora (adjuntos recién subidos, cambios de otros). */
  const fichaActual = ficha
    ? (registros.find((r) => r.id === ficha.registro.id) ?? ficha.registro)
    : null;
  const camposFicha = ficha ? camposDe(ficha.registro) : campos;
  const filaFicha = ficha
    ? ventanas.primera * PAGINA +
      (registros.findIndex((r) => r.id === ficha.registro.id) + 1 || registros.length + 1)
    : 0;
  /** Dónde está el registro de la ficha entre los cargados (-1 si no está). */
  const posFicha = ficha ? registros.findIndex((r) => r.id === ficha.registro.id) : -1;
  /** El pie de totales es de la rejilla: el tablero, la galería y el formulario no lo llevan. */
  const enRejilla = !campoTablero && vista?.kind !== 'gallery' && vista?.kind !== 'form';
  const alternarPie = (): void => {
    // Se relee: las favoritas y el orden de la lista pueden haber cambiado en otra pestaña.
    const nuevos = { ...leerGenerales(user.id), pie: !conPie };
    setGenerales(nuevos);
    guardarGenerales(user.id, nuevos);
  };
  /** Los ficheros de un registro, en la rejilla y en la ficha, que puede ser de otra tabla. */
  const ponerAdjuntos = (id: string, campo: string, lista: BasesAttachment[]): void => {
    const con = (x: BasesRecord): BasesRecord =>
      x.id === id ? { ...x, attachments: { ...x.attachments, [campo]: lista } } : x;
    setRegistros((rs) => rs.map(con));
    setFicha((f) => f && { ...f, registro: con(f.registro) });
  };
  const conAdjuntos =
    dialogo?.tipo === 'adjuntos'
      ? (registros.find((r) => r.id === dialogo.registro) ??
        (fichaActual?.id === dialogo.registro ? fichaActual : undefined))
      : undefined;
  const tituloFicha = !fichaActual
    ? undefined
    : ficha?.tabla
      ? `${ficha.tabla.name} · ${etiquetaDeRegistro(ficha.tabla.fields, fichaActual)}`
      : posFicha < 0 && !ficha?.nuevo
        ? etiquetaDeRegistro(campos, fichaActual)
        : undefined;

  // Se exporta lo que se ve: la vista, la búsqueda y el orden del momento.
  const exportar = (formato: 'csv' | 'json') =>
    ruta(`/api/tables/${activa}/export?${consultaDeExportacion(formato, vistaId, lectura)}`);
  const nombreBase = base?.name || t('nav.title');
  const accionesBase = `${t('actions.more')} · ${nombreBase}`;
  const accionesTabla = `${t('actions.more')} · ${tabla?.name ?? t('base.tables')}`;
  const nombreVista = vista
    ? `${vista.name} · ${t(`view.kind.${vista.kind}`)}`
    : `${t('view.kind.grid')} · ${t('view.all')}`;
  // «Ver todos los registros» desde un recorte vacío: fuera la búsqueda y, si la vista
  // filtra, a «todos». El orden elegido se queda: no esconde nada.
  const verTodos = (): void => {
    setLectura((l) => ({ ...l, q: '' }));
    if ((vista?.config.filters ?? []).length > 0) verVista('');
  };
  return (
    <Marco user={user} hubBaseUrl={hubBaseUrl} locale={locale} activa="bases">
      {/* Un CSV soltado en cualquier sitio de la base abre «Importar»; lo soltado sobre
          una fila de la rejilla lo recoge ella antes (adjuntos). Sin esto, el navegador
          abriría el fichero y se perdería la página. */}
      <div
        class="flex min-w-0 flex-col gap-2 p-4 sm:gap-3 md:p-6"
        onDragOver={(e: DragEvent) => {
          // Se para SIEMPRE que lleve ficheros, también para quien no puede importar:
          // soltarlos donde no se aceptan no debe sacarle de la página.
          if (!llevaFicheros(e.dataTransfer)) return;
          e.preventDefault();
          if (e.dataTransfer) e.dataTransfer.dropEffect = esPropietario ? 'copy' : 'none';
        }}
        onDrop={(e: DragEvent) => {
          if (!llevaFicheros(e.dataTransfer)) return;
          e.preventDefault();
          if (esPropietario) soltarFicheros(Array.from(e.dataTransfer?.files ?? []));
        }}
      >
        <div class="border-border-subtle flex min-w-0 items-center justify-between gap-2 border-b pb-3">
          <div class="flex min-w-0 flex-1 items-center gap-2">
            <IconButton href={ruta('/')} label={t('base.back')}>
              <Icon name="chevronLeft" size={18} />
            </IconButton>
            <CardIcon tone={tonoDeBase(baseId)} class="hidden h-9 w-9 shrink-0 rounded-lg sm:flex">
              <Icon name="database" size={20} />
            </CardIcon>
            <h1
              class="text-text line-clamp-2 min-w-0 text-lg font-semibold sm:truncate sm:text-2xl"
              title={nombreBase}
            >
              {nombreBase}
            </h1>
          </div>
          {rolBase ? (
            <div class="ml-auto flex shrink-0 items-center gap-2">
              <Button
                variant="secondary"
                size="sm"
                href={ruta(`/base/${baseId}/informes`)}
                aria-label={t('report.list')}
                title={t('report.list')}
                leadingIcon={<Icon name="chart" size={15} />}
              >
                <span class="hidden sm:inline">{t('report.list')}</span>
              </Button>
              {esPropietario ? (
                <Button
                  variant="secondary"
                  size="sm"
                  aria-label={t('share.open')}
                  title={t('share.open')}
                  leadingIcon={<Icon name="users" size={15} />}
                  onClick={() => setDialogo({ tipo: 'compartir' })}
                >
                  <span class="hidden sm:inline">{t('share.open')}</span>
                </Button>
              ) : null}
              {puedeScripts || esPropietario ? (
                <Dropdown
                  cierraAlElegir
                  label={accionesBase}
                  trigger={(props) => (
                    <IconButton {...props} label={accionesBase}>
                      <Icon name="ellipsis" size={18} />
                    </IconButton>
                  )}
                >
                  {puedeScripts ? (
                    <MenuItem
                      icon={<Icon name="code" size={16} />}
                      onClick={() => setDialogo({ tipo: 'scripts' })}
                    >
                      {t('scripts.open')}
                    </MenuItem>
                  ) : null}
                  {esPropietario ? (
                    <>
                      {tabla ? (
                        <MenuItem
                          icon={<Icon name="link" size={16} />}
                          onClick={() => setDialogo({ tipo: 'conexiones' })}
                        >
                          {t('conn.open')}
                        </MenuItem>
                      ) : null}
                      <MenuSeparator />
                      <MenuItem
                        icon={<Icon name="pen" size={16} />}
                        onClick={() => void renombrarBase()}
                      >
                        {t('base.rename')}
                      </MenuItem>
                      <MenuItem
                        icon={<Icon name="text" size={16} />}
                        onClick={() => {
                          setErrorDialogo('');
                          setDialogo({ tipo: 'descripcion' });
                        }}
                      >
                        {t('base.editDescription')}
                      </MenuItem>
                      <MenuItem
                        icon={<Icon name="clock" size={16} />}
                        onClick={() => setDialogo({ tipo: 'actividad' })}
                      >
                        {t('activity.open')}
                      </MenuItem>
                      <MenuItem
                        danger
                        icon={<Icon name="trash" size={16} />}
                        onClick={() => void borrarBase()}
                      >
                        {t('base.delete')}
                      </MenuItem>
                    </>
                  ) : null}
                </Dropdown>
              ) : null}
            </div>
          ) : null}
        </div>
        {base?.description ? (
          <p class="text-text-muted line-clamp-3 max-w-3xl text-sm whitespace-pre-line">
            {base.description}
          </p>
        ) : null}

        {error ? (
          <p role="alert" class="text-danger-text text-sm">
            {error}
          </p>
        ) : null}
        {aviso ? (
          <div class="border-border bg-bg-subtle flex items-start gap-2 rounded-md border px-3 py-2">
            <p role="alert" class="text-text min-w-0 flex-1 text-sm break-words">
              {aviso}
            </p>
            <IconButton size="sm" label={t('common.close')} onClick={() => setAviso('')}>
              <Icon name="close" size={14} />
            </IconButton>
          </div>
        ) : null}
        {sinAcceso ? (
          <p role="alert" class="text-danger-text text-sm">
            {t('rt.lostAccess')}
          </p>
        ) : sinConexion ? (
          <p role="status" class="text-text-muted text-sm">
            {t('rt.offline')}
          </p>
        ) : null}
        {personas.length > 0 ? (
          <ul aria-label={t('rt.present')} class="flex flex-wrap items-center gap-1">
            {personas.map((nombre) => (
              <li key={nombre}>
                <Avatar name={nombre} size="xs" />
                <span class="sr-only">{nombre}</span>
              </li>
            ))}
          </ul>
        ) : null}

        {/* Sin `base` no ha llegado nada: lo dice el error de arriba, y no se sabe si hay tablas. */}
        {cargando ? (
          <Skeleton height="12rem" />
        ) : !base ? null : tablas.length === 0 ? (
          <VacioGuiado
            t={t}
            vacio={vacioDe('sinTablas', { esquema: esPropietario, escribir: puedeEditar })}
            acciones={{
              crearTabla: () => void nuevaTabla(),
              importarCsv: () => setDialogo({ tipo: 'importar' }),
              obtenerDatos: () => setDialogo({ tipo: 'datos' }),
            }}
          />
        ) : (
          <Tabs
            class="min-w-0"
            label={t('base.tables')}
            value={activa}
            onChange={verTabla}
            items={tablas.map((x) => ({
              id: x.id,
              label: x.name,
              icon: <Icon name="table" size={16} />,
              content:
                x.id === activa ? (
                  <div class="flex min-w-0 flex-col gap-3">
                    {/* El selector de vista llena su hueco (hasta 288 en escritorio) y las
                        acciones van al margen derecho, como en la app nativa. El `w-full`
                        del botón no llegaba: `Dropdown` envuelve su disparador en una caja
                        a la medida del contenido, así que el selector se quedaba en el
                        ancho de su rótulo y «Añadir registro» flotaba en mitad de la fila. */}
                    <div class="flex min-w-0 items-center gap-2">
                      <Dropdown
                        cierraAlElegir
                        class="min-w-0 flex-1 sm:max-w-72 [&>div:first-child]:w-full"
                        align="start"
                        label={t('view.list')}
                        trigger={(props) => (
                          <Button
                            {...props}
                            variant="secondary"
                            size="sm"
                            class="w-full min-w-0 justify-between"
                            aria-label={`${t('view.list')}: ${nombreVista}`}
                            title={nombreVista}
                            trailingIcon={<Icon name="chevronDown" size={14} />}
                          >
                            {/* `flex-1 text-left`: el rótulo a la izquierda y el galón al
                                final, como un desplegable. El `justify-between` de arriba
                                no llega: en la hoja generada gana el `justify-center` de
                                `Button`, y rótulo y galón salían juntos en el centro. */}
                            <span class="min-w-0 flex-1 truncate text-left">
                              {vista?.name || t('view.kind.grid')}
                            </span>
                          </Button>
                        )}
                      >
                        <MenuItem
                          aria-current={vistaId === '' ? 'true' : undefined}
                          onClick={() => verVista('')}
                        >
                          {t('view.all')}
                        </MenuItem>
                        {vistas.map((v) => (
                          <MenuItem
                            key={v.id}
                            aria-current={vistaId === v.id ? 'true' : undefined}
                            onClick={() => verVista(v.id)}
                          >
                            {v.name} · {t(`view.kind.${v.kind}`)}
                          </MenuItem>
                        ))}
                        {puedeEditar ? (
                          <>
                            <MenuSeparator />
                            <MenuItem
                              icon={<Icon name="plus" size={16} />}
                              onClick={() => setDialogo({ tipo: 'vista' })}
                            >
                              {t('view.add')}
                            </MenuItem>
                            {vista ? (
                              <MenuItem
                                icon={<Icon name="settings" size={16} />}
                                onClick={() => {
                                  setErrorDialogo('');
                                  setDialogo({ tipo: 'editarVista', vista });
                                }}
                              >
                                {t('view.edit')}
                              </MenuItem>
                            ) : null}
                            {vista ? (
                              <MenuItem
                                icon={<Icon name="copies" size={16} />}
                                onClick={() => void duplicarVista(vista)}
                              >
                                {t('view.duplicate')}
                              </MenuItem>
                            ) : null}
                            {vista ? (
                              <MenuItem
                                danger
                                icon={<Icon name="trash" size={16} />}
                                onClick={() => void borrarVista(vista)}
                              >
                                {t('view.delete')}
                              </MenuItem>
                            ) : null}
                          </>
                        ) : null}
                      </Dropdown>
                      {escribeFilas && vista?.kind !== 'form' ? (
                        <Button
                          variant="primary"
                          size="sm"
                          class="max-w-[50%] min-w-0 shrink-0 sm:ml-auto sm:max-w-none"
                          disabled={ocupado || sinAcceso}
                          aria-label={t('grid.addRecord')}
                          title={t('grid.addRecord')}
                          leadingIcon={<Icon name="plus" size={14} />}
                          onClick={() => void nuevoRegistro()}
                        >
                          <span class="min-w-0 truncate">{t('grid.addRecord')}</span>
                        </Button>
                      ) : null}
                      {escribeFilas && vista?.kind !== 'form' ? (
                        // En el teléfono van en el menú «⋯»: aquí no caben.
                        <div class="hidden shrink-0 sm:flex">
                          <IconButton
                            size="sm"
                            label={t('history.undo')}
                            showTitle
                            disabled={!sePuedeDeshacer(historial) || lote !== null}
                            onClick={() => void moverHistoria('deshacer')}
                          >
                            <Icon name="undo" size={16} />
                          </IconButton>
                          <IconButton
                            size="sm"
                            label={t('history.redo')}
                            showTitle
                            disabled={!sePuedeRehacer(historial) || lote !== null}
                            onClick={() => void moverHistoria('rehacer')}
                          >
                            <Icon name="redo" size={16} />
                          </IconButton>
                        </div>
                      ) : null}
                      <Dropdown
                        cierraAlElegir
                        class={cx(
                          'shrink-0',
                          !(escribeFilas && vista?.kind !== 'form') && 'sm:ml-auto',
                        )}
                        label={accionesTabla}
                        trigger={(props) => (
                          <IconButton {...props} label={accionesTabla}>
                            <Icon name="ellipsis" size={18} />
                          </IconButton>
                        )}
                      >
                        {esPropietario ? (
                          <>
                            <MenuItem
                              icon={<Icon name="plus" size={16} />}
                              onClick={() => setDialogo({ tipo: 'campo' })}
                            >
                              {t('field.add')}
                            </MenuItem>
                            <MenuItem
                              icon={<Icon name="pen" size={16} />}
                              onClick={() => void renombrarTabla()}
                            >
                              {t('table.rename')}
                            </MenuItem>
                            <MenuItem
                              icon={<Icon name="copies" size={16} />}
                              onClick={() => setDialogo({ tipo: 'duplicarTabla' })}
                            >
                              {t('table.duplicate')}
                            </MenuItem>
                            {x.feed ? (
                              <>
                                <MenuItem
                                  icon={<Icon name="database" size={16} />}
                                  onClick={() => setDialogo({ tipo: 'datos', tabla: x })}
                                >
                                  {t('data.source')}
                                </MenuItem>
                                <MenuItem
                                  icon={<Icon name="link" size={16} />}
                                  onClick={() => void desligarDatos(x)}
                                >
                                  {t('data.detach')}
                                </MenuItem>
                              </>
                            ) : null}
                            <MenuItem
                              danger
                              icon={<Icon name="trash" size={16} />}
                              onClick={() => void borrarTabla()}
                            >
                              {t('table.delete')}
                            </MenuItem>
                            <MenuSeparator />
                          </>
                        ) : null}
                        {escribeFilas && vista?.kind !== 'form' ? (
                          <>
                            <MenuItem
                              class="sm:hidden"
                              icon={<Icon name="undo" size={16} />}
                              disabled={!sePuedeDeshacer(historial) || lote !== null}
                              onClick={() => void moverHistoria('deshacer')}
                            >
                              {t('history.undo')}
                            </MenuItem>
                            <MenuItem
                              class="sm:hidden"
                              icon={<Icon name="redo" size={16} />}
                              disabled={!sePuedeRehacer(historial) || lote !== null}
                              onClick={() => void moverHistoria('rehacer')}
                            >
                              {t('history.redo')}
                            </MenuItem>
                            <MenuItem
                              icon={<Icon name="upload" size={16} />}
                              disabled={campos.length === 0 || lote !== null}
                              onClick={() => setDialogo({ tipo: 'anadirCsv' })}
                            >
                              {t('append.open')}
                            </MenuItem>
                          </>
                        ) : null}
                        {campos.length ? (
                          <MenuItem
                            icon={<Icon name="chart" size={16} />}
                            onClick={() => setDialogo({ tipo: 'grafico', analisis: true })}
                          >
                            {t('chart.analysis')}
                          </MenuItem>
                        ) : null}
                        {camposRepartibles(campos).length > 0 ? (
                          <MenuItem
                            icon={<Icon name="chart" size={16} />}
                            onClick={() => setDialogo({ tipo: 'grafico' })}
                          >
                            {t('chart.title')}
                          </MenuItem>
                        ) : null}
                        <MenuItem
                          href={exportar('csv')}
                          download
                          icon={<Icon name="download" size={16} />}
                        >
                          {t('export.csv')}
                        </MenuItem>
                        <MenuItem
                          href={exportar('json')}
                          download
                          icon={<Icon name="download" size={16} />}
                        >
                          {t('export.json')}
                        </MenuItem>
                        {enRejilla ? (
                          <MenuItem icon={<Icon name="receipt" size={16} />} onClick={alternarPie}>
                            {conPie ? t('summary.hide') : t('summary.show')}
                          </MenuItem>
                        ) : null}
                        <MenuItem
                          icon={<Icon name="teclado" size={16} />}
                          onClick={() => setVerAtajos(true)}
                        >
                          {t('shortcuts.title')}
                        </MenuItem>
                        {esPropietario ? (
                          <>
                            <MenuSeparator />
                            <MenuItem
                              icon={<Icon name="plus" size={16} />}
                              onClick={() => void nuevaTabla()}
                            >
                              {t('table.add')}
                            </MenuItem>
                            <MenuItem
                              icon={<Icon name="upload" size={16} />}
                              onClick={() => setDialogo({ tipo: 'importar' })}
                            >
                              {t('import.open')}
                            </MenuItem>
                            <MenuItem
                              icon={<Icon name="database" size={16} />}
                              onClick={() => setDialogo({ tipo: 'datos' })}
                            >
                              {t('data.get')}
                            </MenuItem>
                          </>
                        ) : null}
                      </Dropdown>
                    </div>
                    {x.feed ? (
                      <BarraDatos
                        t={t}
                        locale={locale}
                        feed={x.feed}
                        actualizando={actualizando}
                        onActualizar={
                          puedeEditar && !sinAcceso ? () => void actualizarDatos(x) : undefined
                        }
                      />
                    ) : null}
                    {esperandoVista ? (
                      <Skeleton height="12rem" />
                    ) : vista?.kind === 'form' ? (
                      <div class="flex flex-col gap-3">
                        <p class="text-text-muted text-sm">{t('form.preview')}</p>
                        <ul class="text-text list-disc pl-5 text-sm">
                          {campos
                            .filter((c) =>
                              (vista.config.fields ?? []).length > 0
                                ? vista.config.fields!.includes(c.id)
                                : c.kind !== 'link' &&
                                  c.kind !== 'formula' &&
                                  c.kind !== 'attachment',
                            )
                            .map((c) => (
                              <li key={c.id}>
                                {c.name} ({t(`field.kind.${c.kind}`)})
                              </li>
                            ))}
                        </ul>
                        {esPropietario ? (
                          <PanelFormulario t={t} locale={locale} vista={vista.id} />
                        ) : null}
                      </div>
                    ) : campoTablero || vista?.kind === 'gallery' ? (
                      <>
                        {/* La búsqueda y el orden siguen al cambiar de vista: el tablero
                            y la galería también llevan la barra, o filtrarían sin enseñarlo. */}
                        <BarraLectura
                          t={t}
                          campos={campos}
                          lectura={lectura}
                          onCambiar={setLectura}
                        />
                        {campoTablero ? (
                          <Tablero
                            t={t}
                            campos={campos}
                            agrupar={campoTablero}
                            registros={registros}
                            puedeEditar={escribeFilas}
                            onMover={(r, valor) => cambiar(r, { [campoTablero.id]: valor })}
                            onAbrir={abrirFicha}
                            onAnadir={(valor) =>
                              void nuevoRegistro(datosDeColumna(campoTablero, valor))
                            }
                            onComentar={(r) => comentar(r)}
                            presentes={enCeldas}
                            elegidos={elegidos.length > 0 ? visibles : undefined}
                            etiquetas={etiquetas}
                            suma={{
                              campo: ajustes.suma[vistaId] ?? '',
                              onElegir: (campo) =>
                                ajustar({
                                  suma: conEntrada(ajustes.suma, vistaId, campo || undefined),
                                }),
                            }}
                            plegado={{ valores: plegadas, onPlegar: plegar }}
                            parcial={hayMas || hayAntes}
                          />
                        ) : (
                          <Galeria
                            t={t}
                            campos={campos}
                            registros={registros}
                            puedeEditar={escribeFilas}
                            onAbrir={abrirFicha}
                            onComentar={(r) => comentar(r)}
                            presentes={enCeldas}
                            elegidos={elegidos.length > 0 ? visibles : undefined}
                            etiquetas={etiquetas}
                          />
                        )}
                        <div class="flex flex-wrap gap-2">
                          {hayAntes ? (
                            <Button
                              variant="ghost"
                              size="sm"
                              onClick={() => void cargarRegistros(activa, vistaId, 'antes')}
                            >
                              {t('grid.loadPrevious')}
                            </Button>
                          ) : null}
                          {hayMas ? (
                            <Button
                              variant="ghost"
                              size="sm"
                              onClick={() => void cargarRegistros(activa, vistaId, 'mas')}
                            >
                              {t('grid.loadMore')}
                            </Button>
                          ) : null}
                        </div>
                      </>
                    ) : (
                      <>
                        <BarraLectura
                          t={t}
                          campos={campos}
                          lectura={lectura}
                          onCambiar={setLectura}
                        />
                        <BulkActionBar
                          class="sticky top-0 z-30 rounded-md border"
                          count={elegidas.length}
                          countLabel={t('batch.selected', { n: elegidas.length })}
                          onClear={() => setMarcadas(new Set())}
                        >
                          {campos.some(admiteDefecto) ? (
                            <Button
                              variant="ghost"
                              size="sm"
                              disabled={lote !== null}
                              leadingIcon={<Icon name="pen" size={14} />}
                              onClick={() => setDialogo({ tipo: 'valorEnLote' })}
                            >
                              {t('batch.setValue')}
                            </Button>
                          ) : null}
                          <Button
                            variant="ghost"
                            size="sm"
                            disabled={lote !== null}
                            leadingIcon={<Icon name="copies" size={14} />}
                            onClick={() => void duplicarMarcadas()}
                          >
                            {t('record.duplicate')}
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            disabled={lote !== null}
                            leadingIcon={<Icon name="trash" size={14} />}
                            onClick={() => void borrarMarcadas()}
                          >
                            {t('common.delete')}
                          </Button>
                        </BulkActionBar>
                        {campoGrupos && (hayMas || hayAntes) ? (
                          <p class="text-text-muted text-xs">{t('grid.partialLoaded')}</p>
                        ) : null}
                        <Rejilla
                          t={t}
                          nombreTabla={x.name}
                          campos={visibles}
                          registros={registros}
                          puedeEditar={escribeFilas}
                          {...(lectura.q.trim()
                            ? { recorte: 'busqueda' as const }
                            : esRecorte(lectura, vista)
                              ? { recorte: 'vista' as const }
                              : {})}
                          onVerTodos={verTodos}
                          etiquetas={etiquetas}
                          onCambiar={cambiar}
                          onCambiarVarios={cambiarVarios}
                          onAbrirEnlazado={(campo, id) => void abrirEnlazado(campo, id)}
                          {...(campoGrupos
                            ? { grupos: { campo: campoGrupos, plegadas, onPlegar: plegar } }
                            : {})}
                          {...(escribeFilas && !sinAcceso
                            ? { seleccion: { marcadas, onMarcar: setMarcadas } }
                            : {})}
                          ajustes={{
                            anchos: ajustes.anchos,
                            onAncho: (c, px) =>
                              ajustar({ anchos: conEntrada(ajustes.anchos, c.id, px) }),
                            calculos: ajustes.pie,
                            onCalculo: (c, x) => ajustar({ pie: conEntrada(ajustes.pie, c.id, x) }),
                            color: ajustes.color,
                            onColor: (color) => ajustar({ color }),
                          }}
                          onElegirVarios={(registro, campo) =>
                            setDialogo({ tipo: 'varios', registro, campo })
                          }
                          onAdjuntos={(registro, campo) =>
                            setDialogo({ tipo: 'adjuntos', registro: registro.id, campo })
                          }
                          onAbrir={abrirFicha}
                          onComentar={(r) => comentar(r)}
                          presentes={enCeldas}
                          onFoco={alEnfocarCelda}
                          onNuevo={() => void nuevoRegistro()}
                          onCrearVarios={crearVarios}
                          onSoltarFicheros={soltarFicheros}
                          {...(esPropietario
                            ? {
                                onCampo: abrirAccionCampo,
                                ...(elegidos.length === 0
                                  ? {
                                      onMoverCampo: (c: BasesField, d: BasesField) =>
                                        void moverCampo(c, d),
                                    }
                                  : {}),
                                onNuevoCampo: () => {
                                  setErrorDialogo('');
                                  setDialogo({ tipo: 'campo' });
                                },
                              }
                            : {})}
                          {...(conPie ? { resumen } : {})}
                          desde={ventanas.primera * PAGINA}
                          hayAntes={hayAntes}
                          onAntes={() => void cargarRegistros(activa, vistaId, 'antes')}
                          hayMas={hayMas}
                          onMas={() => void cargarRegistros(activa, vistaId, 'mas')}
                        />
                      </>
                    )}
                  </div>
                ) : null,
            }))}
          />
        )}
        {recalculando ? (
          <p class="text-text-muted text-sm" role="status">
            {t('grid.recalculating')}
          </p>
        ) : null}
        <p class="sr-only" role="status" aria-live="polite">
          {estado}
        </p>
      </div>

      {dialogo?.tipo === 'campo' ? (
        <DialogoCampo
          t={t}
          otras={tablas.filter((x) => x.id !== activa)}
          campos={campos}
          tablas={tablas}
          error={errorDialogo}
          onCrear={(c) => void crearCampo(c)}
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {dialogo?.tipo === 'editarCampo' && dialogo.accion === 'renombrar' ? (
        <DialogoRenombrarCampo
          t={t}
          campo={dialogo.campo}
          error={errorDialogo}
          ocupado={ocupado}
          onGuardar={(nombre) =>
            void cambiarCampo(() => cliente().renameField(dialogo.campo.id, nombre))
          }
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {dialogo?.tipo === 'editarCampo' && dialogo.accion === 'formula' ? (
        <DialogoFormulaCampo
          t={t}
          campo={dialogo.campo}
          campos={campos}
          tablas={tablas}
          error={errorDialogo}
          ocupado={ocupado}
          onGuardar={(formula) =>
            void cambiarCampo(() => cliente().setFieldFormula(dialogo.campo.id, formula))
          }
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {dialogo?.tipo === 'editarCampo' && dialogo.accion === 'opciones' ? (
        <DialogoOpcionesCampo
          t={t}
          campo={dialogo.campo}
          error={errorDialogo}
          ocupado={ocupado}
          onGuardar={(opciones) =>
            void cambiarCampo(() => cliente().setFieldChoices(dialogo.campo.id, opciones))
          }
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {dialogo?.tipo === 'editarCampo' && dialogo.accion === 'defecto' ? (
        <DialogoDefectoCampo
          t={t}
          campo={dialogo.campo}
          error={errorDialogo}
          ocupado={ocupado}
          onGuardar={(valor) =>
            void cambiarCampo(() => cliente().setFieldDefault(dialogo.campo.id, valor))
          }
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {dialogo?.tipo === 'editarCampo' && dialogo.accion === 'borrar' ? (
        <DialogoBorrarCampo
          t={t}
          campo={dialogo.campo}
          tablas={tablas}
          error={errorDialogo}
          ocupado={ocupado}
          onBorrar={() => void cambiarCampo(() => cliente().deleteField(dialogo.campo.id))}
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {dialogo?.tipo === 'compartir' ? (
        <DialogoCompartir
          t={t}
          baseId={baseId}
          nombreBase={base?.name ?? ''}
          tenant={user.tenant ?? ''}
          onCerrar={() => setDialogo(null)}
          onTransferida={() => window.location.reload()}
        />
      ) : null}
      {dialogo?.tipo === 'vista' ? (
        <DialogoVista
          t={t}
          campos={campos}
          error={errorDialogo}
          onCrear={(n, k, c) => void crearVista(n, k, c)}
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {dialogo?.tipo === 'editarVista' ? (
        <DialogoVista
          t={t}
          campos={campos}
          error={errorDialogo}
          vista={dialogo.vista}
          onCrear={(n, _k, c) => void editarVista(dialogo.vista, n, c)}
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {dialogo?.tipo === 'conexiones' && tabla ? (
        <DialogoConexiones
          t={t}
          locale={locale}
          baseId={baseId}
          tabla={tabla}
          vistas={vistas.filter((v) => v.kind !== 'form')}
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {dialogo?.tipo === 'datos' ? (
        <DialogoDatos
          t={t}
          baseId={baseId}
          tabla={dialogo.tabla}
          onHecho={(id) => {
            setDialogo(null);
            void cargarEstructura().then(() => {
              if (id === activa) return cargarRegistros(id, vistaId);
              verTabla(id);
            });
            contarDatos();
          }}
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {dialogo?.tipo === 'scripts' ? (
        <PanelScripts
          t={t}
          locale={locale}
          baseId={baseId}
          sub={user.id}
          tablas={tablas}
          onCambio={() => {
            if (activa) void cargarRegistros(activa, vistaId);
          }}
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {dialogo?.tipo === 'actividad' ? (
        <PanelActividad
          t={t}
          locale={locale}
          baseId={baseId}
          nombre={nombreBase}
          yo={user.id}
          tablas={tablas}
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {dialogo?.tipo === 'descripcion' && base ? (
        <DialogoDescripcion
          t={t}
          valor={base.description}
          ocupado={ocupado}
          error={errorDialogo}
          onGuardar={(d) => void guardarDescripcion(d)}
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {dialogo?.tipo === 'importar' ? (
        <DialogoImportar
          t={t}
          {...(dialogo.fichero ? { fichero: dialogo.fichero } : {})}
          error={errorDialogo}
          ocupado={ocupado}
          onImportar={(n, c) => void importar(n, c)}
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {dialogo?.tipo === 'duplicarTabla' && tabla ? (
        <DialogoDuplicarTabla
          t={t}
          tabla={tabla.name}
          ocupado={ocupado}
          onDuplicar={(n, con) => void duplicarTabla(n, con)}
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {dialogo?.tipo === 'anadirCsv' && tabla ? (
        <DialogoAnadirCsv
          t={t}
          tabla={tabla.name}
          campos={campos}
          onAnadir={(filas) => void anadirCsv(filas)}
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {dialogo?.tipo === 'grafico' ? (
        <DialogoGrafico
          analisis={!!dialogo.analisis}
          locale={locale}
          t={t}
          tabla={activa}
          campos={campos}
          lectura={{ ...(vistaId ? { view: vistaId } : {}), ...opcionesDeLectura(lectura) }}
          reparto={vista?.config.group_by}
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {dialogo?.tipo === 'valorEnLote' ? (
        <DialogoValorEnLote
          t={t}
          campos={campos}
          n={elegidas.length}
          onPoner={(campo, valor) => void ponerEnMarcadas(campo, valor)}
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {lote ? (
        <AvanceDeLote t={t} rotulo={lote.rotulo} avance={lote.avance} onParar={parar} />
      ) : null}
      {ficha && fichaActual ? (
        <FichaRegistro
          key={ficha.registro.id}
          t={t}
          campos={camposFicha}
          titulo={tituloFicha}
          error={errorFicha}
          registro={ficha.registro}
          actual={fichaActual}
          n={filaFicha}
          nuevo={ficha.nuevo}
          puedeEditar={!sinAcceso && (ficha.tabla ? escribeEn(ficha.tabla) : escribeFilas)}
          opciones={opciones}
          etiquetas={etiquetas}
          onGuardar={(datos, enlaces, otro) => void guardarFicha(datos, enlaces, otro)}
          onBorrar={() => {
            const { registro: r, tabla: deOtra } = ficha;
            cerrarFicha();
            void borrarRegistro(r).then(() => {
              if (deOtra) void cargarRegistros(activa, vistaId);
            });
          }}
          onCopiarEnlace={() => copiarEnlace(fichaActual)}
          onAbrirEnlazado={(campo, id, datos, enlaces) =>
            void abrirEnlazado(campo, id, datos, enlaces)
          }
          crearEnlazado={crearEnlazado}
          // Duplicar y pasar de fila son de la rejilla abierta: uno enlazado no está en ella.
          {...(ficha.tabla
            ? {}
            : {
                onDuplicar: () => void duplicarRegistro(fichaActual),
                ...(posFicha >= 0
                  ? {
                      onIr: (
                        paso: -1 | 1,
                        datos: Record<string, BasesValue>,
                        enlaces: Record<string, string[]>,
                      ) => void irEnFicha(paso, datos, enlaces),
                      hayAnterior: posFicha > 0,
                      haySiguiente: posFicha < registros.length - 1,
                    }
                  : {}),
              })}
          onAdjuntos={(campo) =>
            setDialogo({ tipo: 'adjuntos', registro: ficha.registro.id, campo })
          }
          onComentar={() => comentar(fichaActual, ficha.tabla)}
          onCerrar={cerrarFicha}
        />
      ) : null}
      {dialogo?.tipo === 'adjuntos' && conAdjuntos ? (
        <DialogoAdjuntos
          t={t}
          locale={locale}
          registro={conAdjuntos}
          campo={dialogo.campo}
          puedeEditar={ficha?.tabla ? escribeEn(ficha.tabla) : escribeFilas}
          onCambio={(adjuntos) => ponerAdjuntos(dialogo.registro, dialogo.campo.id, adjuntos)}
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {dialogo?.tipo === 'varios' ? (
        <DialogoVarios
          t={t}
          titulo={dialogo.campo.name}
          opciones={opcionesVarias}
          elegidos={
            dialogo.campo.kind === 'link'
              ? enlacesDe(dialogo.registro, dialogo.campo)
              : ((dialogo.registro.data[dialogo.campo.id] as string[] | undefined) ?? [])
          }
          etiquetaDe={(id) =>
            dialogo.campo.kind === 'link'
              ? (etiquetas[dialogo.campo.link_table_id ?? '']?.get(id) ?? id.slice(0, 8))
              : id
          }
          onCrear={crearEnlazado(dialogo.campo)}
          onGuardar={(ids) => void guardarVarios(ids)}
          onCerrar={() => setDialogo(null)}
        />
      ) : null}
      {comentando ? (
        <PanelComentarios
          key={`${comentando.id}:${versionComentarios}`}
          t={t}
          locale={locale}
          registro={comentando.id}
          nombre={
            comentando.nombre ||
            (registros.find((r) => r.id === comentando.id)
              ? etiquetaDeRegistro(
                  campos,
                  registros.find((r) => r.id === comentando.id)!,
                )
              : t('nav.title'))
          }
          puedeComentar={puedeComentar(comentando.rol ?? rolTabla ?? rolBase)}
          onCerrar={() => setComentando(null)}
        />
      ) : null}
      <ShortcutsModal
        open={verAtajos}
        title={t('shortcuts.title')}
        groups={gruposDeAtajos(t)}
        onClose={() => setVerAtajos(false)}
      />
      {dialogoConfirmar}
      {dialogoChoque}
      {dialogoPreguntar}
    </Marco>
  );
}
