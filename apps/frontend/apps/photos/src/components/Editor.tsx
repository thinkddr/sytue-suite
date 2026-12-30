/**
 * El EDITOR de Sytue Photos: la foto a pantalla completa, con sus herramientas, sus ajustes
 * y sus capas, sin pedirle nada al servidor mientras se edita.
 *
 * La `previa` (2048 px) se baja UNA vez y se decodifica a `ImageBitmap`; lo demás lo hace la
 * mesa (`MesaDeEdicion`), que es también la de una foto cifrada. Guardar manda la receta
 * ENTERA; el servidor devuelve la huella y con ella se nombran las derivadas nuevas. La
 * galería la verá al recargar.
 */
import type { JSX } from 'preact';
import { driveFolderUrl, orgActual } from '@sytue/config';
import { useCallback, useEffect, useMemo, useState } from 'preact/hooks';
import {
  atajoDelSistema,
  Button,
  cx,
  Icon,
  FlechasTira,
  mascaraScrollX,
  MenuItem,
  Spinner,
  useAvisoAlSalir,
  useConfirm,
  useScrollRestante,
} from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import {
  ErrorDeFotos,
  foto as pedirFoto,
  guardarReceta,
  obtenerReceta,
  urlDelOriginal,
  urlDeVarianteCon,
  type Foto,
} from '../client/photosApi.js';
import { galeriaDelServicio, SubidaFallida } from '../client/galeriaDelEditor.js';
import { DriveEnBoveda, otraFotoCon } from '../client/subida.js';
import { huella, recetaVacia, type Receta } from '../editor/receta.js';
import {
  obtenerFondoLienzo,
  guardarFondoLienzo,
  estilosFondoLienzo,
  FONDOS_DISPONIBLES,
  type FondoLienzo,
} from '../lib/fondoLienzo.js';
import { rutaDeVueltaAlAlbum, rutaDeVueltaALaGaleria } from '../lib/ruta.js';
import { useT } from '../i18n/index.js';
import { MandosDeComparar } from './Comparacion.js';
import { conAvisos, FalloDeCarga } from './Fallo.js';
import { GrupoDeMenu, Marcable, MenuDeOpciones } from './MenuDeOpciones.js';
import { MesaDeEdicion } from './MesaDeEdicion.js';
import { MuestraFondo } from './MuestraFondo.js';
import { MandosDeHistorial } from './PanelDeAjustes.js';
import { useHistorial } from './useHistorial.js';
import { PanelDeIA, useEdicionIA } from './PanelDeIA.js';
import { LADO_GRANDE } from './useDetalle.js';
import { useMesa } from './useMesa.js';

interface Props {
  locale: Locale;
  id: string;
  /** De quién son los filtros propios. */
  persona: string;
  /** Carpeta de Drive desde la que se abrió la foto, si vino de allí. */
  volverA?: string | undefined;
  /** Álbum del que se vino; si además se vino de Drive, manda Drive. */
  album?: string | undefined;
}

/** Con avisos: quitar un filtro propio se deshace desde uno. */
export const Editor = conAvisos(EditorDeFoto);

function EditorDeFoto({ locale, id, persona, volverA, album }: Props): JSX.Element {
  const t = useT(locale);
  const [foto, setFoto] = useState<Foto | null>(null);
  const h = useHistorial();
  const { receta, abrir, sucia } = h;
  const [guardando, setGuardando] = useState(false);
  // La foto que no llegó a cargarse: ocupa el lienzo con su salida.
  const [fallo, setFallo] = useState<unknown>(null);
  const [vuelta, setVuelta] = useState(0);
  const [bitmap, setBitmap] = useState<ImageBitmap | null>(null);
  const { confirmar, dialogo: dialogoConfirmar } = useConfirm();
  // La cabecera es una fila que NO envuelve; en un teléfono estrecho se desplaza
  // de lado antes que quedarse sin el botón de guardar (ver scrollX.ts).
  const cabecera = useScrollRestante<HTMLElement>();
  const [fondo, setFondo] = useState<FondoLienzo>(obtenerFondoLienzo);

  // Foto, receta guardada y previa, en paralelo.
  useEffect(() => {
    let viva = true;
    let bm: ImageBitmap | null = null;
    setFallo(null);
    (async () => {
      // LA PREVIA DEL ORIGINAL, y no la de la receta vigente.
      //
      // La derivada lleva la receta HORNEADA: el servidor se la aplicó al
      // generarla. Cargar esa y volver a aplicarle la receta aquí enseñaba
      // cada ajuste dos veces —una foto girada aparecía del revés, una subida
      // de exposición quemada— en cuanto se abría algo ya editado.
      //
      // El original se pide por el nombre que le corresponde: la huella de la
      // receta VACÍA, que se calcula aquí con el mismo algoritmo que Go.
      const original = await huella(recetaVacia());
      const [f, r, blob] = await Promise.all([
        pedirFoto(id),
        obtenerReceta(id),
        fetch(urlDeVarianteCon(id, 'previa', original), { credentials: 'include' }).then((res) => {
          if (!res.ok) throw new ErrorDeFotos(res.status);
          return res.blob();
        }),
      ]);
      bm = await createImageBitmap(blob);
      if (!viva) {
        bm.close();
        return;
      }
      setBitmap(bm);
      setFoto(f);
      abrir(r.recipe);
    })().catch((e: unknown) => {
      // Decía «no se pudo guardar la edición» cuando lo que no había llegado era
      // la foto, y se quedaba girando para siempre.
      if (viva) setFallo(e);
    });
    return () => {
      viva = false;
      setBitmap(null);
      bm?.close();
    };
  }, [id, vuelta, abrir]);

  const guardar = async () => {
    if (!sucia || guardando || !bitmap) return;
    setGuardando(true);
    try {
      await guardarReceta(id, h.paraGuardar());
      h.darPorGuardada();
      mesa.setAviso(t('editor.saved'));
    } catch (e) {
      // Un servicio sin actualizar rechaza la receta entera (400) por un paso que no
      // conoce: se dice, y la edición sigue aquí para guardarla más tarde.
      const noConoce = e instanceof ErrorDeFotos && e.status === 400;
      mesa.setAviso(t(noConoce ? 'editor.unsupported' : 'editor.saveFailed'));
    } finally {
      setGuardando(false);
    }
  };
  // eslint-disable-next-line react-hooks/exhaustive-deps -- `t` es otra en cada pintado y dice lo mismo
  const galeria = useMemo(() => galeriaDelServicio(t), [locale]);
  const deDrive = foto?.driveFileId;
  /** La misma foto sin editar, con más detalle: la copia grande o, si no basta, el fichero. */
  const deCerca = useCallback(
    async (lado: number) => {
      const traer = async (url: string) => {
        const res = await fetch(url, { credentials: 'include' });
        if (!res.ok) throw new ErrorDeFotos(res.status);
        return createImageBitmap(await res.blob());
      };
      const grande = async () => traer(urlDeVarianteCon(id, 'grande', await huella(recetaVacia())));
      // Hay ficheros que el navegador no sabe abrir (HEIC, RAW).
      return deDrive && lado > LADO_GRANDE
        ? traer(urlDelOriginal(deDrive)).catch(grande)
        : grande();
    },
    [id, deDrive],
  );
  const deLaFoto = {
    guarda: true,
    crear: async (receta: Receta) => {
      try {
        await otraFotoCon(deDrive!, receta);
      } catch (e) {
        throw e instanceof DriveEnBoveda ? new SubidaFallida(t('editor.photoVault')) : e;
      }
    },
  };
  const mesa = useMesa({
    t,
    persona,
    h,
    bitmap,
    medidas: foto ? [foto.width, foto.height] : undefined,
    galeria,
    deCerca,
    guardar: () => void guardar(),
  });
  const ia = useEdicionIA(t, id, mesa.marco, mesa.setAviso);
  const cambiarFondo = useCallback((f: FondoLienzo) => {
    setFondo(f);
    guardarFondoLienzo(f);
  }, []);

  // La salida devuelve A DONDE SE ENTRÓ. Quien abre una foto desde su carpeta de Drive o
  // desde un álbum no venía de la galería, y mandarlo allí le obliga a rehacer a mano el
  // camino. Se calcula ya en el navegador: la org va en la URL (ADR 0056) y en SSR no la
  // hay; el enlace de antes de eso lo completa el middleware con un salto.
  const [rutaDeVuelta, setRutaDeVuelta] = useState(
    volverA || !album ? './' : rutaDeVueltaAlAlbum(album, id),
  );
  useEffect(() => {
    setRutaDeVuelta(
      volverA
        ? driveFolderUrl(volverA, orgActual(import.meta.env.BASE_URL))
        : album
          ? rutaDeVueltaAlAlbum(album, id)
          : rutaDeVueltaALaGaleria(document.referrer),
    );
  }, [volverA, album, id]);
  // Cambios sin guardar: se pregunta al salir, y el navegador al cerrar o recargar.
  const [saliendo, setSaliendo] = useState(false);
  // Lo que se esté haciendo en una vista también se perdería.
  const conCambios = sucia || mesa.deFrente?.sucia === true;
  useAvisoAlSalir(conCambios && !saliendo);
  useEffect(() => {
    if (saliendo) window.location.assign(rutaDeVuelta);
  }, [saliendo, rutaDeVuelta]);
  const alVolver = (e: MouseEvent) => {
    // En otra pestaña no se pierde nada de esta.
    if (!conCambios || e.ctrlKey || e.metaKey || e.shiftKey) return;
    e.preventDefault();
    void confirmar({
      mensaje: t('editor.leaveConfirm'),
      confirmLabel: t('editor.leave'),
      tone: 'danger',
    }).then((si) => {
      if (si) setSaliendo(true);
    });
  };

  return (
    <div class="sytue-safe-fullscreen bg-bg text-text flex h-dvh min-h-0 flex-col">
      {/* La fila nunca envuelve y lo fijo no se encoge: si no cabe —nombre largo
            y cinco mandos en un teléfono— se desplaza de lado, con la máscara
            avisando de que queda contenido. Sin scroll, «Guardar» se salía de la
            pantalla y no había forma de alcanzarlo. */}
      <div class="relative">
        <header
          data-scroll-x
          ref={cabecera.ref}
          class={cx(
            'border-border relative flex items-center gap-2 overflow-x-auto border-b px-3 py-2 max-md:gap-0 max-md:px-1 [&>*]:shrink-0',
            mascaraScrollX(cabecera.antes, cabecera.queda),
          )}
        >
          {/* El `Button` de la casa y no un enlace de texto: medía 18 px de alto, por
            debajo de los 24 de WCAG 2.5.8 y de los 44 del dedo. */}
          <Button
            href={rutaDeVuelta}
            onClick={alVolver}
            variant="ghost"
            size="sm"
            leadingIcon={<Icon name="chevronLeft" />}
          >
            {/* En un teléfono, solo el galón, y el nombre es lo que encoge: entre los dos
              echaban «Guardar» fuera de la pantalla. */}
            <span class="max-md:sr-only">
              {volverA
                ? t('editor.backToDrive')
                : album
                  ? t('editor.backToAlbum')
                  : t('editor.back')}
            </span>
          </Button>
          <span class="min-w-0 shrink! truncate text-sm font-medium max-md:flex-1">
            {foto?.name ?? ''}
          </span>
          {/* En un teléfono no se pintan: con los botones de comparar, «Guardar» no cabía. */}
          <span class="text-text-muted ml-auto text-xs tabular-nums max-md:sr-only">
            {t('editor.steps', { count: receta.pasos.length })}
          </span>
          <MandosDeComparar t={t} c={mesa.comparacion} />
          <MandosDeHistorial
            t={t}
            h={mesa.h}
            abierto={mesa.panel === 'historial'}
            alAbrir={mesa.alternarHistorial}
            enElMenu
          />
          <MenuDeOpciones rotulo={t('gallery.options')}>
            <GrupoDeMenu rotulo={t('editor.canvasBackground')}>
              {FONDOS_DISPONIBLES.map((f) => (
                <Marcable key={f} puesta={f === fondo} onClick={() => cambiarFondo(f)}>
                  <span class="flex items-center gap-2">
                    <MuestraFondo fondo={f} tamanyo="md" />
                    {t(`editor.bg_${f}`)}
                  </span>
                </Marcable>
              ))}
            </GrupoDeMenu>
            <MenuItem icon={<Icon name="clock" />} onClick={mesa.alternarHistorial}>
              {t('editor.history')}
            </MenuItem>
            <MenuItem
              icon={<Icon name="undo" />}
              disabled={receta.pasos.length === 0 || mesa.deFrente !== null}
              onClick={h.restablecer}
            >
              {t('editor.reset')}
            </MenuItem>
          </MenuDeOpciones>
          <Button
            variant="primary"
            size="sm"
            onClick={() => void guardar()}
            loading={guardando}
            disabled={!sucia || mesa.deFrente !== null}
          >
            {t('editor.save')}
          </Button>
        </header>
        <FlechasTira
          tira={cabecera.ref}
          antes={cabecera.antes}
          queda={cabecera.queda}
          fondo="bg-bg"
        />
      </div>

      <MesaDeEdicion
        t={t}
        locale={locale}
        persona={persona}
        nombre={foto?.name ?? ''}
        mesa={mesa}
        fondo={estilosFondoLienzo(fondo).style}
        deLaFoto={deLaFoto}
        espera={
          fallo !== null ? (
            <FalloDeCarga
              locale={locale}
              fallo={fallo}
              alReintentar={() => setVuelta((v) => v + 1)}
              class="flex-1 self-stretch"
            />
          ) : (
            <Spinner label={t('editor.loading')} />
          )
        }
        mas={[
          {
            id: 'ia',
            rotulo: t('editor.tabAi'),
            icono: 'ai',
            contenido: (
              <PanelDeIA
                t={t}
                locale={locale}
                ia={ia}
                alVerAjustes={() => mesa.setPestana('ajustes')}
              />
            ),
          },
        ]}
        pie={
          <p class="text-text-muted mt-auto text-xs pointer-coarse:hidden">
            {atajoDelSistema(t('editor.shortcuts'))} · {atajoDelSistema('Ctrl+Y')}{' '}
            {t('editor.redo').toLocaleLowerCase(locale)}
          </p>
        }
      />
      {dialogoConfirmar}
    </div>
  );
}
