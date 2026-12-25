/**
 * Los álbumes de la persona: tarjetas con portada y recuento, y un formulario
 * de UNA línea para crear uno. Cada tarjeta enlaza a `album?id=` bajo el prefijo de la app.
 */
import type { JSX } from 'preact';
import { useEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  Badge,
  Button,
  Checkbox,
  EmptyState,
  Icon,
  Input,
  marcarAppLista,
  Select,
  useConfirm,
  usePrompt,
  useToast,
  cx,
} from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import {
  albumes,
  anyadirAlAlbum,
  borrarAlbum,
  crearAlbum,
  guardarAjustesOrganizacion,
  obtenerAjustesOrganizacion,
  renombrarAlbum,
  temas as pedirTemas,
  textoAlternativo,
  urlDeVariante,
  type AjustesOrganizacion,
  type Album,
  type Foto,
} from '../client/photosApi.js';
import { tituloSugerido } from '../lib/tituloAlbum.js';
import {
  guardarOrdenAlbumes,
  leerOrdenAlbumes,
  ORDENES_ALBUM,
  ordenarAlbumes,
  type OrdenAlbum,
} from '../lib/ordenAlbumes.js';
import { albumRecienBorrado } from '../lib/albumBorrado.js';
import { accionDelTeclado } from '../lib/atajos.js';
import { coincide, conFijados, leerTextos, useApunte } from '../lib/personal.js';
import { RUTA, rutaDelAlbum } from '../lib/ruta.js';
import { useT, type T } from '../i18n/index.js';
import { conAvisos, FalloDeCarga, useAvisoDeFallo } from './Fallo.js';
import { Marco, PAGINA } from './Marco.js';
import type { SytueUser } from '@sytue/auth';
import { Nav } from './Nav.js';
import { CAMPO_TACTIL } from '../lib/tactil.js';
import { REJILLA_ALBUMES } from '../lib/rejilla.js';
import { EsqueletoAlbumes } from './Esqueletos.js';
import { AlbumesCifrados } from './AlbumesCifrados.js';
import { MandosDeTarjeta, SinAciertos } from './HerramientasDeAlbum.js';
import { avisoDeAnyadidas } from './Lote.js';
import { OrganizarConIA, servicioDeFotos } from './OrganizarConIA.js';

export const Albums = conAvisos(Albumes);

const CAMPO_TITULO = 'album-nuevo';
const CAMPO_BUSCAR = 'buscar-album';

function Albumes({
  locale,
  user,
  hubBaseUrl,
}: {
  locale: Locale;
  user: SytueUser;
  hubBaseUrl: string;
}): JSX.Element {
  const t = useT(locale);
  const [lista, setLista] = useState<Album[] | null>(null);
  const [titulo, setTitulo] = useState('');
  const [fallo, setFallo] = useState<unknown>(null);
  const avisarFallo = useAvisoDeFallo(locale);
  // `null` es «todavía no se han pedido» y `[]` es «se pidieron y no hay».
  // Distinguirlos es lo que deja decir «no encontramos ninguno» en vez de
  // dejar la sección en blanco como si estuviera cargando para siempre.
  const [montones, setMontones] = useState<Foto[][] | null>(null);
  const [buscando, setBuscando] = useState(false);
  const [ajustes, setAjustes] = useState<AjustesOrganizacion | null>(null);
  const [guardandoAjustes, setGuardandoAjustes] = useState(false);
  const { preguntar, dialogo: dialogoPreguntar } = usePrompt();
  // «Recientes» en el primer pintado: es el orden del servidor, así que la página no
  // salta entre el HTML del servidor y la hidratación; el guardado se lee al montar.
  const [orden, setOrden] = useState<OrdenAlbum>('recent');
  useEffect(() => setOrden(leerOrdenAlbumes()), []);
  // Los de la bóveda, que los tiene `AlbumesCifrados`: cuentan y se buscan con estos.
  const [cifrados, setCifrados] = useState<readonly { id: string; title: string }[] | null>(null);
  const [fijados, cambiarFijados] = useApunte('albumes-fijados', user.id, leerTextos);
  const [busca, setBusca] = useState('');
  const visibles = useMemo(
    () =>
      conFijados(ordenarAlbumes(lista ?? [], orden, locale), fijados).filter((a) =>
        coincide(busca, [a.title]),
      ),
    [lista, orden, locale, fijados, busca],
  );
  /** Al escribir se limpian los que ya no existen; los cifrados, solo si se han podido leer. */
  const fijar = (id: string) =>
    cambiarFijados((antes) => {
      const hay = new Set([...(lista ?? []), ...(cifrados ?? [])].map((a) => a.id));
      const vivos = cifrados === null ? antes : antes.filter((x) => hay.has(x));
      return vivos.includes(id) ? vivos.filter((x) => x !== id) : [...vivos, id];
    });
  const ordenar = (o: OrdenAlbum) => {
    setOrden(o);
    guardarOrdenAlbumes(o);
  };

  const toast = useToast();
  const { confirmar, dialogo: dialogoConfirmar } = useConfirm();
  const renombrar = async (al: Album) => {
    const nuevo = await preguntar({
      titulo: t('album.rename'),
      mensaje: t('album.renamePrompt'),
      valor: al.title,
    });
    if (!nuevo?.trim() || nuevo.trim() === al.title) return;
    try {
      const hecho = await renombrarAlbum(al.id, nuevo.trim());
      setLista((l) => l && l.map((a) => (a.id === al.id ? { ...a, title: hecho.title } : a)));
      toast.notify({ tone: 'success', title: t('album.renamed') });
    } catch (e) {
      avisarFallo(e);
    }
  };
  const avisarBorrado = (titulo: string) =>
    toast.notify({
      tone: 'success',
      title: t('gallery.encrypted.albumDeleted', { title: titulo }),
    });
  const borrar = async (al: Album) => {
    const si = await confirmar({
      mensaje: t('albums.deleteConfirm'),
      confirmLabel: t('albums.delete'),
      tone: 'danger',
    });
    if (!si) return;
    try {
      await borrarAlbum(al.id);
      setLista((l) => l && l.filter((a) => a.id !== al.id));
      avisarBorrado(al.title);
    } catch (e) {
      avisarFallo(e);
    }
  };
  // El que se acaba de borrar desde su página, que ya no existe para decirlo.
  useEffect(() => {
    const titulo = albumRecienBorrado();
    if (titulo !== null) avisarBorrado(titulo);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const cambiarExclusionLote = async (excluir: boolean) => {
    setGuardandoAjustes(true);
    try {
      const nuevos = await guardarAjustesOrganizacion(excluir);
      setAjustes(nuevos);
    } catch (e) {
      avisarFallo(e);
    } finally {
      setGuardandoAjustes(false);
    }
  };

  const buscarTemas = async () => {
    if (buscando) return;
    setBuscando(true);
    try {
      setMontones(await pedirTemas());
    } catch (e) {
      avisarFallo(e);
    } finally {
      setBuscando(false);
    }
  };

  /** Un montón se convierte en álbum con el nombre que proponen sus etiquetas. */
  const albumDelMonton = async (fotos: Foto[]) => {
    const tit = await preguntar({
      titulo: t('albums.suggestionSave'),
      mensaje: t('gallery.newAlbumPrompt', { count: fotos.length }),
      confirmLabel: t('gallery.newAlbumCreate'),
      valor: tituloSugerido(fotos),
    });
    if (tit === null || tit.trim() === '') return;
    try {
      const nuevo = await crearAlbum(tit.trim());
      await anyadirAlAlbum(
        nuevo.id,
        fotos.map((f) => f.id),
      );
      setLista((l) => [{ ...nuevo, count: fotos.length }, ...(l ?? [])]);
      // El montón guardado desaparece de las sugerencias: seguir ofreciendo
      // crear un álbum que se acaba de crear es la forma de acabar con tres
      // álbumes iguales.
      setMontones((m) => (m ?? []).filter((g) => g !== fotos));
      toast.notify(avisoDeAnyadidas(t, fotos.length, nuevo));
    } catch (e) {
      avisarFallo(e);
    }
  };

  const cargar = () => {
    setFallo(null);
    albumes().then(setLista).catch(setFallo);
  };
  const servicioOrganizar = useMemo(() => servicioDeFotos(user), [user]);
  useEffect(() => {
    cargar();
    obtenerAjustesOrganizacion()
      .then(setAjustes)
      .catch(() => {});
  }, []);
  // `sytue:app-ready`: la lista de álbumes (o su fallo) ya está pintada. Sin la marca,
  // la bóveda esperaba los 5 s de `cuandoAppLista` para empezar a abrirse.
  useEffect(() => {
    if (lista !== null || fallo !== null) marcarAppLista();
  }, [lista, fallo]);

  // Ocupado hasta que se cambia de página: dos pulsaciones eran dos álbumes iguales.
  const [creando, setCreando] = useState(false);
  const crear = async (e: Event) => {
    e.preventDefault();
    const tit = titulo.trim();
    if (!tit || creando) return;
    setCreando(true);
    try {
      const nuevo = await crearAlbum(tit);
      // Se abre: vacío ofrece añadir y subir, que es lo que toca ahora.
      window.location.href = rutaDelAlbum(nuevo.id);
    } catch (err) {
      setCreando(false);
      avisarFallo(err);
    }
  };

  const total = (lista?.length ?? 0) + (cifrados?.length ?? 0);
  // Buscar u ordenar uno solo sería ruido; con texto escrito, el campo no se va.
  const conHerramientas = lista !== null && (total > 1 || busca !== '');
  const sinAciertos =
    lista !== null &&
    busca.trim() !== '' &&
    visibles.length === 0 &&
    !(cifrados ?? []).some((a) => coincide(busca, [a.title]));
  const alPulsar = useRef<(e: KeyboardEvent) => void>(() => undefined);
  alPulsar.current = (e) => {
    if (!conHerramientas || accionDelTeclado(e) !== 'buscar') return;
    e.preventDefault();
    document.getElementById(CAMPO_BUSCAR)?.focus();
  };
  useEffect(() => {
    const oir = (e: KeyboardEvent) => alPulsar.current(e);
    window.addEventListener('keydown', oir);
    return () => window.removeEventListener('keydown', oir);
  }, []);

  return (
    <Marco user={user} hubBaseUrl={hubBaseUrl} locale={locale} title={t('nav.albums')}>
      <div class={cx(PAGINA, 'flex min-h-full flex-col')}>
        <Nav t={t} locale={locale} activa="albums" />
        <form onSubmit={(e) => void crear(e)} class="mb-6 flex flex-wrap gap-2 sm:flex-nowrap">
          {/* El campo de la casa, del alto de su botón: el de antes medía 28 px
              junto a uno de 32. El ancho va en el envoltorio porque `Input` trae
              el suyo (`w-full`). */}
          <div class="w-full sm:w-64">
            <Input
              id={CAMPO_TITULO}
              type="text"
              value={titulo}
              onInput={(e) => setTitulo((e.target as HTMLInputElement).value)}
              placeholder={t('albums.title')}
              aria-label={t('albums.title')}
              maxLength={200}
              required
              class={CAMPO_TACTIL}
            />
          </div>
          <Button
            type="submit"
            variant="primary"
            leadingIcon={<Icon name="plus" />}
            loading={creando}
          >
            {t('albums.create')}
          </Button>
        </form>
        {/* Las sugerencias van ARRIBA y solo si se piden. Recorrer los vectores
            de la biblioteca para proponer montones no es gratis, y nadie abre
            «álbumes» para que le adivinen: quien lo quiere, lo pulsa. */}
        <section class="mb-6">
          <div class="mb-2 flex flex-wrap items-center gap-2">
            <h2 class="text-sm font-semibold">{t('albums.suggestions')}</h2>
            {/* De fantasma: la acción principal de esta pantalla es crear un
                álbum, y dos botones rellenos pesaban lo mismo. */}
            <Button
              variant="ghost"
              size="sm"
              leadingIcon={<Icon name="search" />}
              disabled={buscando}
              onClick={() => void buscarTemas()}
            >
              {buscando ? t('albums.suggestionsLoading') : t('albums.suggestionsFind')}
            </Button>
            {ajustes?.canManageAiBatch ? (
              <Checkbox
                class="ml-auto text-xs"
                label={t('aiBatch.excludeOrg')}
                checked={ajustes.excludeAiBatch}
                disabled={guardandoAjustes}
                onChange={(e) => void cambiarExclusionLote(e.currentTarget.checked)}
              />
            ) : null}
          </div>
          {ajustes?.excludeAiBatch ? (
            <p class="text-text-muted mb-2 text-xs">{t('aiBatch.excludedHint')}</p>
          ) : null}
          {montones !== null && montones.length === 0 ? (
            <p class="text-text-muted text-sm">{t('albums.suggestionsNone')}</p>
          ) : null}
          <ul class="flex flex-col gap-3">
            {(montones ?? []).map((grupo) => (
              <li
                key={grupo[0]?.id}
                class="border-border flex flex-wrap items-center gap-2 rounded-md border p-2"
              >
                {grupo.slice(0, 8).map((f) => (
                  <img
                    key={f.id}
                    src={urlDeVariante(f.id, 'miniatura')}
                    alt={textoAlternativo(f)}
                    width={f.width}
                    height={f.height}
                    loading="lazy"
                    decoding="async"
                    class="h-14 w-14 rounded-sm object-cover"
                  />
                ))}
                <span class="text-text-muted text-sm">
                  {t('gallery.photoCount', { count: grupo.length })}
                </span>
                <span class="ml-auto flex flex-wrap gap-1">
                  <Button
                    href={`${RUTA}similar?ids=${encodeURIComponent(
                      grupo
                        .slice(0, 12)
                        .map((f) => f.id)
                        .join(','),
                    )}`}
                    variant="ghost"
                    size="sm"
                    leadingIcon={<Icon name="image" />}
                  >
                    {t('albums.suggestionSee')}
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    leadingIcon={<Icon name="album" />}
                    onClick={() => void albumDelMonton(grupo)}
                  >
                    {t('albums.suggestionSave')}
                  </Button>
                </span>
              </li>
            ))}
          </ul>
        </section>
        {/* «Organizar con IA» va aparte de las sugerencias: aquellas salen de los
            vectores y se guardan de una en una; esto describe lo que falta, propone
            títulos y crea de una vez lo que se acepte. */}
        <OrganizarConIA locale={locale} servicio={servicioOrganizar} alCambiar={cargar} />
        {conHerramientas ? (
          <div class="mb-3 flex flex-wrap items-center gap-2">
            <div class="w-full sm:w-64">
              <Input
                id={CAMPO_BUSCAR}
                type="search"
                value={busca}
                onInput={(e) => setBusca((e.target as HTMLInputElement).value)}
                onKeyDown={(e) => {
                  if (e.key === 'Escape') setBusca('');
                }}
                placeholder={t('albums.search')}
                aria-label={t('albums.search')}
                leadingIcon={<Icon name="search" size={16} />}
                class={CAMPO_TACTIL}
              />
            </div>
            <span class="ml-auto">
              <SelectorOrdenAlbumes t={t} orden={orden} alCambiar={ordenar} />
            </span>
          </div>
        ) : null}
        {fallo !== null ? (
          <FalloDeCarga locale={locale} fallo={fallo} alReintentar={cargar} />
        ) : lista === null ? (
          <EsqueletoAlbumes />
        ) : sinAciertos ? (
          <SinAciertos
            t={t}
            titulo={t('albums.noResults', { query: busca.trim() })}
            alBorrar={() => setBusca('')}
          />
        ) : lista.length === 0 && busca.trim() === '' ? (
          <EmptyState
            class="flex-1"
            title={t('albums.empty.title')}
            description={t('albums.empty.description')}
            spot="emptyPhotos"
            action={
              <Button
                variant="primary"
                leadingIcon={<Icon name="plus" />}
                onClick={() => document.getElementById(CAMPO_TITULO)?.focus()}
              >
                {t('albums.new')}
              </Button>
            }
          />
        ) : (
          <ul class={REJILLA_ALBUMES}>
            {visibles.map((al) => (
              <li key={al.id} class="relative">
                <TarjetaAlbum t={t} album={al} />
                <MandosDeTarjeta
                  t={t}
                  titulo={al.title}
                  caja="aspect-[4/3]"
                  fijado={fijados.includes(al.id)}
                  alFijar={() => fijar(al.id)}
                  alRenombrar={() => void renombrar(al)}
                  alBorrar={() => void borrar(al)}
                />
              </li>
            ))}
          </ul>
        )}
        {/* Los álbumes de la galería cifrada: solo en la bóveda, nunca en el servidor. */}
        <AlbumesCifrados
          locale={locale}
          user={user}
          orden={orden}
          busca={busca}
          fijados={fijados}
          alFijar={fijar}
          alTener={setCifrados}
        />
        {dialogoPreguntar}
        {dialogoConfirmar}
      </div>
    </Marco>
  );
}

/** «Ordenar por», con su rótulo visible: un `<select>` sin nombre no dice qué ordena. */
export function SelectorOrdenAlbumes({
  t,
  orden,
  alCambiar,
}: {
  t: T;
  orden: OrdenAlbum;
  alCambiar: (o: OrdenAlbum) => void;
}): JSX.Element {
  return (
    <label class="text-text-muted flex items-center gap-2 text-xs">
      {t('albums.sort.label')}
      <Select
        size="sm"
        value={orden}
        class={CAMPO_TACTIL}
        onChange={(e) => alCambiar(e.currentTarget.value as OrdenAlbum)}
      >
        {ORDENES_ALBUM.map((o) => (
          <option key={o} value={o}>
            {t(`albums.sort.${o}`)}
          </option>
        ))}
      </Select>
    </label>
  );
}

/**
 * Una tarjeta de «Álbumes»: portada 4:3, título y recuento. Si el álbum tiene enlace
 * público lo dice con la insignia «Compartido» sobre la portada: que un enlace siga
 * vivo es lo primero que hay que poder ver al repasar los álbumes, y antes solo se
 * sabía abriéndolos uno a uno. Va encima de la portada y no en el pie para no cambiar
 * la altura de la tarjeta, que es la de la rejilla y la del esqueleto.
 */
export function TarjetaAlbum({ t, album: al }: { t: T; album: Album }): JSX.Element {
  return (
    <a href={rutaDelAlbum(al.id)} class="group sytue-focus-ring block rounded-lg">
      <div class="bg-bg-subtle border-border-subtle group-hover:border-border-strong relative flex aspect-[4/3] items-center justify-center overflow-hidden rounded-lg border transition duration-150 group-hover:shadow-[var(--shadow-sm)]">
        {al.coverAssetId ? (
          <img
            src={urlDeVariante(al.coverAssetId, 'miniatura')}
            alt=""
            loading="lazy"
            decoding="async"
            class="h-full w-full object-cover transition-transform duration-200 group-hover:scale-[1.03]"
          />
        ) : (
          <Icon
            name="album"
            size={32}
            class="text-text-subtle transition-transform duration-150 group-hover:scale-105"
          />
        )}
        {/* Tono `info` y no `primary`: el relleno de `primary` (`selected`) es
            translúcido y sobre una portada la insignia desaparecía. */}
        {al.shared ? (
          <Badge tone="info" class="absolute start-2 top-2 shadow-[var(--shadow-xs)]">
            {t('album.shared')}
          </Badge>
        ) : null}
      </div>
      <div class="text-text group-hover:text-primary-text mt-2 truncate text-sm font-semibold transition-colors duration-150">
        {al.title}
      </div>
      <div class="text-text-muted text-xs tabular-nums">
        {t('gallery.photoCount', { count: al.count })}
      </div>
    </a>
  );
}
