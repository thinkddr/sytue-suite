/**
 * La papelera: lo que se quitó de la galería, con «restaurar» y con salida.
 *
 * El fichero sigue en Sytue Drive; aquí solo se decide si la foto se ve en
 * Sytue Fotos. Borrar para siempre se lleva el índice —y con él las recetas y
 * el sitio en los álbumes—, no el original: reindexar esa carpeta la traería
 * de vuelta.
 *
 * Y dice CUÁNDO se va cada foto: la organización purga lo que lleva más de N días
 * en la papelera, y una papelera que borra sin avisar es una trampa. La fecha la
 * pone el servicio (`purgeAt`); sin ella —papelera que no caduca— no se promete nada.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import {
  Button,
  ConfirmDialog,
  Dropdown,
  DURACION_DESHACER,
  EmptyState,
  enTandas,
  Icon,
  IconButton,
  marcarConTramo,
  MenuItem,
  cx,
  useLongPress,
  useToast,
} from '@sytue/ui';
import type { SytueUser } from '@sytue/auth';
import type { Locale } from '@sytue/i18n';
import {
  alaPapelera,
  papelera,
  purgar,
  restaurar,
  restaurarTodo,
  textoAlternativo,
  urlDeVariante,
  vaciarPapelera,
  type Foto,
} from '../client/photosApi.js';
import { useT } from '../i18n/index.js';
import { accionDelTeclado } from '../lib/atajos.js';
import { estiloDeTesela } from '../lib/filas.js';
import { diasParaPurga } from '../lib/plazoPapelera.js';
import { conAvisos, FalloDeCarga, useAvisoDeFallo } from './Fallo.js';
import { BarraDeLote, MandoDeLote } from './Lote.js';
import { MarcaDeSeleccion } from './MarcaDeSeleccion.js';
import { Marco, PAGINA } from './Marco.js';
import { Nav } from './Nav.js';
import { EsqueletoFilas } from './Esqueletos.js';

export const Trash = conAvisos(Papelera);

function Papelera({
  locale,
  user,
  hubBaseUrl,
}: {
  locale: Locale;
  user: SytueUser;
  hubBaseUrl: string;
}): JSX.Element {
  const t = useT(locale);
  const [fotos, setFotos] = useState<Foto[] | null>(null);
  /** Días que pasa una foto aquí antes de borrarse; 0 = la papelera no caduca. */
  const [retencion, setRetencion] = useState(0);
  /**
   * Desde cuándo se cuentan los días: el instante de la carga, y no `Date.now()` al
   * pintar (no sería puro). Todas las teselas cuentan desde el mismo instante.
   */
  const [ahora, setAhora] = useState(0);
  const [fallo, setFallo] = useState<unknown>(null);
  const avisarFallo = useAvisoDeFallo(locale);
  const [aviso, setAviso] = useState('');
  /** `null` = nada que confirmar; unas fotos = esas; `'todas'` = vaciar entera. */
  const [confirmando, setConfirmando] = useState<readonly Foto[] | 'todas' | null>(null);
  const toast = useToast();
  const [seleccion, setSeleccion] = useState<ReadonlySet<string> | null>(null);
  const [ocupada, setOcupada] = useState(false);
  const ancla = useRef(-1);
  const marcadas = seleccion ? (fotos ?? []).filter((f) => seleccion.has(f.id)) : [];

  const cargar = () => {
    setFallo(null);
    papelera()
      .then((p) => {
        setAhora(Date.now());
        setRetencion(p.retentionDays);
        setFotos(p.items);
      })
      .catch(setFallo);
  };
  useEffect(cargar, []);

  /**
   * Hace algo con unas cuantas y las quita de aquí. Lo que falla se queda, y marcado si se
   * estaba seleccionando, para repetirlo.
   */
  const conVarias = async (cuales: readonly Foto[], hacer: (f: Foto) => Promise<unknown>) => {
    setOcupada(true);
    const { hechos, fallidos, errores } = await enTandas(cuales, hacer);
    setOcupada(false);
    const fuera = new Set(hechos.map((f) => f.id));
    setFotos((l) => (l ?? []).filter((x) => !fuera.has(x.id)));
    setSeleccion((s) => s && (fallidos.length > 0 ? new Set(fallidos.map((f) => f.id)) : null));
    if (fallidos.length === 1 && cuales.length === 1) avisarFallo(errores[0]);
    else if (fallidos.length > 0)
      toast.notify({
        tone: 'danger',
        title: t('gallery.batchFailed', { count: fallidos.length }),
      });
    return hechos;
  };

  /** Restaurar no pregunta: se deshace, y lo restaurado se puede volver a tirar. */
  const volver = async (cuales: readonly Foto[]) => {
    const hechos = await conVarias(cuales, (f) => restaurar(f.id));
    if (hechos.length === 0) return;
    toast.notify({
      tone: 'success',
      title: t('gallery.restored', { count: hechos.length }),
      duration: DURACION_DESHACER,
      action: {
        label: t('gallery.undo'),
        onClick: () =>
          void enTandas(hechos, (f) => alaPapelera(f.id)).then(({ fallidos }) => {
            if (fallidos.length > 0)
              toast.notify({
                tone: 'danger',
                title: t('gallery.batchFailed', { count: fallidos.length }),
              });
            // Se vuelve a pedir: su plazo cuenta desde ahora, no desde la primera vez.
            cargar();
          }),
      },
    });
  };

  const borrarParaSiempre = async (cuales: readonly Foto[]) => {
    setConfirmando(null);
    const hechos = await conVarias(cuales, (f) => purgar(f.id));
    if (hechos.length > 0) setAviso(t('trash.purgedCount', { count: hechos.length }));
  };

  const empezar = (i?: number) => {
    const id = i === undefined ? undefined : fotos?.[i]?.id;
    ancla.current = id ? (i ?? -1) : -1;
    setSeleccion(new Set(id ? [id] : []));
  };
  const alternar = (i: number, mayus: boolean) => {
    const r = marcarConTramo(seleccion ?? new Set<string>(), fotos ?? [], i, ancla.current, mayus);
    ancla.current = r.ancla;
    setSeleccion(r.marcadas);
  };
  const marcarTodas = () => {
    ancla.current = -1;
    setSeleccion(new Set((fotos ?? []).map((f) => f.id)));
  };
  // Supr no borra para siempre: aquí la tecla sería la única sin vuelta de toda la app.
  const alPulsar = useRef<(e: KeyboardEvent) => void>(() => undefined);
  alPulsar.current = (e) => {
    const accion = accionDelTeclado(e);
    if (accion === 'salirDeSeleccion') setSeleccion(null);
    if (accion === 'marcarTodo' && fotos && fotos.length > 0) {
      e.preventDefault();
      marcarTodas();
    }
  };
  useEffect(() => {
    const oir = (e: KeyboardEvent) => alPulsar.current(e);
    window.addEventListener('keydown', oir);
    return () => window.removeEventListener('keydown', oir);
  }, []);

  const vaciar = async () => {
    setConfirmando(null);
    try {
      const { deleted } = await vaciarPapelera();
      setFotos([]);
      setSeleccion(null);
      setAviso(t('trash.purgedCount', { count: deleted }));
    } catch (e) {
      avisarFallo(e);
    }
  };

  // «Restaurar todo»: sin pregunta, porque no destruye nada —lo restaurado se puede
  // volver a tirar—, y en UNA petición: tras borrar una carpeta entera por error eran
  // cientos de clics en «Restaurar».
  const [restaurando, setRestaurando] = useState(false);
  const volverTodas = async () => {
    setRestaurando(true);
    try {
      const { restored } = await restaurarTodo();
      setFotos([]);
      setSeleccion(null);
      setAviso(t('trash.restoredAll', { count: restored }));
    } catch (e) {
      avisarFallo(e);
    } finally {
      setRestaurando(false);
    }
  };

  const vaciandoTodo = confirmando === 'todas';

  return (
    <Marco user={user} hubBaseUrl={hubBaseUrl} locale={locale} title={t('nav.trash')}>
      <div class={cx(PAGINA, 'flex h-full flex-col')}>
        <div class="flex flex-wrap items-center gap-2">
          <Nav t={t} locale={locale} activa="trash" />
          {fotos && fotos.length > 0 ? (
            <span class="mb-4 ml-auto flex flex-wrap gap-2">
              {seleccion === null ? (
                <Button
                  variant="ghost"
                  size="sm"
                  leadingIcon={<Icon name="check" />}
                  onClick={() => empezar()}
                >
                  {t('gallery.select')}
                </Button>
              ) : null}
              <Button
                variant="secondary"
                size="sm"
                leadingIcon={<Icon name="undo" />}
                disabled={restaurando}
                onClick={() => void volverTodas()}
              >
                {t('trash.restoreAll')}
              </Button>
              <Button
                variant="danger"
                size="sm"
                leadingIcon={<Icon name="trash" />}
                onClick={() => setConfirmando('todas')}
              >
                {t('trash.empty')}
              </Button>
            </span>
          ) : null}
        </div>
        {seleccion !== null && fotos ? (
          <BarraDeLote
            t={t}
            locale={locale}
            cuantas={seleccion.size}
            bytes={marcadas.reduce((n, f) => n + f.sizeBytes, 0)}
            todas={fotos.length > 0 && fotos.every((f) => seleccion.has(f.id))}
            alSalir={() => setSeleccion(null)}
            alElegirTodas={marcarTodas}
            alInvertir={() =>
              setSeleccion(new Set(fotos.flatMap((f) => (seleccion.has(f.id) ? [] : [f.id]))))
            }
            quitar={{
              icono: 'trash',
              rotulo: t('trash.purge'),
              ocupado: ocupada,
              alPulsar: () => setConfirmando(marcadas),
            }}
          >
            <MandoDeLote
              icono={<Icon name="undo" />}
              rotulo={t('trash.restore')}
              disabled={marcadas.length === 0 || ocupada}
              onClick={() => void volver(marcadas)}
            />
          </BarraDeLote>
        ) : null}
        {/* El plazo, dicho una vez para toda la papelera. Vacía lo dice su estado vacío. */}
        {retencion > 0 && fotos && fotos.length > 0 ? (
          <p class="text-text-muted text-sm">{t('trash.retention', { count: retencion })}</p>
        ) : null}
        <p role="status" aria-live="polite" class="text-text-muted min-h-5 text-sm">
          {aviso}
        </p>
        {fallo !== null ? (
          <FalloDeCarga locale={locale} fallo={fallo} alReintentar={cargar} />
        ) : fotos === null ? (
          <EsqueletoFilas />
        ) : fotos.length === 0 ? (
          <EmptyState
            class="flex-1"
            title={t('trash.empty.title')}
            description={
              retencion > 0
                ? t('trash.retention', { count: retencion })
                : t('trash.empty.description')
            }
            spot="emptyPhotos"
          />
        ) : (
          <ul class="filas">
            {fotos.map((f, i) => (
              <li
                key={f.id}
                style={estiloDeTesela(f)}
                class={cx(
                  'bg-bg-subtle relative rounded-sm',
                  seleccion?.has(f.id) && 'ring-primary ring-2',
                )}
              >
                <FotoTirada
                  t={t}
                  foto={f}
                  marcada={seleccion?.has(f.id)}
                  alMarcar={(mayus) => alternar(i, mayus)}
                  alMantener={() => empezar(i)}
                />
                {/* Seleccionando, su esquina es la de la marca. */}
                {seleccion === null ? (
                  <PlazoDePurga t={t} dias={diasParaPurga(f.purgeAt, ahora)} />
                ) : null}
                {/* UN MANDO POR FOTO, con las dos salidas dentro. Eran dos botones
                    de icono en cada tesela —dieciocho en nueve fotos—, y con el dedo
                    no caben: a 44 px cada uno piden 92 y una foto vertical mide 74
                    de ancho en un teléfono. El menú cabe en cualquiera, y «borrar
                    para siempre» deja de estar a un dedo de «restaurar».
                    Su nombre es el de la foto: es el menú DE esa foto. */}
                <span class="absolute right-1 bottom-1" hidden={seleccion !== null}>
                  <Dropdown
                    label={f.name}
                    align="end"
                    trigger={(props) => (
                      <IconButton {...props} label={f.name} tone="media" size="sm">
                        <Icon name="ellipsis" size={16} />
                      </IconButton>
                    )}
                  >
                    {(cerrar) => (
                      <>
                        <MenuItem
                          icon={<Icon name="undo" size={16} />}
                          onClick={() => {
                            cerrar();
                            void volver([f]);
                          }}
                        >
                          {t('trash.restore')}
                        </MenuItem>
                        <MenuItem
                          danger
                          icon={<Icon name="trash" size={16} />}
                          onClick={() => {
                            cerrar();
                            setConfirmando([f]);
                          }}
                        >
                          {t('trash.purge')}
                        </MenuItem>
                      </>
                    )}
                  </Dropdown>
                </span>
              </li>
            ))}
          </ul>
        )}

        {/* El diálogo de la casa y no el `confirm()` del navegador, que habla el
            idioma del sistema en vez del de la sesión. */}
        <ConfirmDialog
          open={confirmando !== null}
          onClose={() => setConfirmando(null)}
          onConfirm={() => {
            if (vaciandoTodo) void vaciar();
            else if (confirmando) void borrarParaSiempre(confirmando);
          }}
          title={vaciandoTodo ? t('trash.empty') : t('trash.purge')}
          confirmLabel={vaciandoTodo ? t('trash.empty') : t('trash.purge')}
          tone="danger"
        >
          <p class="text-text text-sm leading-relaxed">
            {vaciandoTodo
              ? t('trash.emptyConfirm', { count: fotos?.length ?? 0 })
              : confirmando && confirmando.length > 1
                ? t('trash.purgeSelectedConfirm', { count: confirmando.length })
                : t('trash.purgeConfirm')}
          </p>
        </ConfirmDialog>
      </div>
    </Marco>
  );
}

/** La miniatura de una foto tirada: con la selección en marcha, un botón que la marca. */
function FotoTirada({
  t,
  foto,
  marcada,
  alMarcar,
  alMantener,
}: {
  t: ReturnType<typeof useT>;
  foto: Foto;
  /** Sin selección en marcha, nada. */
  marcada: boolean | undefined;
  alMarcar: (mayus: boolean) => void;
  alMantener: () => void;
}): JSX.Element {
  const seleccionando = marcada !== undefined;
  const mantener = useLongPress<undefined>(seleccionando ? undefined : alMantener);
  const imagen = (
    <img
      src={urlDeVariante(foto.id, 'miniatura')}
      alt={textoAlternativo(foto)}
      width={foto.width}
      height={foto.height}
      loading="lazy"
      decoding="async"
      class="h-full w-full rounded-sm object-cover opacity-70"
    />
  );
  return seleccionando ? (
    <>
      <button
        type="button"
        aria-pressed={marcada}
        aria-label={t('gallery.selectTile', { name: foto.name })}
        class="sytue-focus-ring-inset block h-full w-full scroll-mt-24 rounded-sm"
        onMouseDown={(e) => {
          // Mayús + clic marca el tramo, no selecciona el texto de la página.
          if (e.shiftKey) e.preventDefault();
        }}
        onClick={(e) => alMarcar(e.shiftKey)}
      >
        {imagen}
      </button>
      <MarcaDeSeleccion puesta={marcada} />
    </>
  ) : (
    <div
      class="h-full w-full"
      onPointerDown={(e) => mantener.iniciar(e, undefined)}
      onClickCapture={mantener.onClickCapture}
      onContextMenuCapture={mantener.onContextMenuCapture}
    >
      {imagen}
    </div>
  );
}

/**
 * «Se borrará en N días» sobre la foto, arriba a la izquierda: abajo a la derecha va
 * su menú. El par de todo lo que va sobre una foto (`SOBRE_FOTO` en PhotosApp.tsx,
 * `negro60` en Fyne): negro al 60 % con tinta blanca da 5,7:1 sobre una foto blanca.
 * En una tesela estrecha se recorta con «…», y el texto entero sigue en el DOM para
 * el lector de pantalla.
 */
export function PlazoDePurga({
  t,
  dias,
}: {
  t: ReturnType<typeof useT>;
  dias: number | null;
}): JSX.Element | null {
  if (dias === null) return null;
  return (
    <span class="pointer-events-none absolute inset-x-1 top-1 flex">
      <span class="min-w-0 truncate rounded-sm bg-black/60 px-1.5 py-0.5 text-xs font-medium text-white">
        {dias === 0 ? t('trash.purgesToday') : t('trash.purgesIn', { count: dias })}
      </span>
    </span>
  );
}
