/**
 * «Fotos de por aquí»: las hechas cerca de una, de la más próxima a la más
 * lejana.
 *
 * Cerca son DOS KILÓMETROS —el mismo sitio, no la misma ciudad—, y lo decide el
 * servicio: un radio elegible acabaría siendo un deslizador que nadie mueve
 * salvo para descubrir que a diez kilómetros sale media galería.
 *
 * No tiene nada que ver con «parecidas»: aquí no se mira ni un vector. Son las
 * coordenadas del EXIF, que están desde el día que se subió la foto y no
 * dependen de que ningún lote la haya mirado.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { EmptyState } from '@sytue/ui';
import type { SytueUser } from '@sytue/auth';
import type { Locale } from '@sytue/i18n';
import { cerca as pedirCerca, foto as pedirFoto, type Foto } from '../client/photosApi.js';
import { useT } from '../i18n/index.js';
import { RUTA } from '../lib/ruta.js';
import { conAvisos, FalloDeCarga } from './Fallo.js';
import { Cabecera, Marco, PAGINA } from './Marco.js';
import { RejillaConVisor } from './RejillaConVisor.js';
import { EsqueletoFilas } from './Esqueletos.js';

/** Con avisos: la papelera de su visor se deshace desde uno. */
export const Cerca = conAvisos(PorAqui);

function PorAqui({
  locale,
  id,
  user,
  hubBaseUrl,
}: {
  locale: Locale;
  id: string;
  user: SytueUser;
  hubBaseUrl: string;
}): JSX.Element {
  const t = useT(locale);
  const [referencia, setReferencia] = useState<Foto | null>(null);
  const [fotos, setFotos] = useState<Foto[] | null>(null);
  const [fallo, setFallo] = useState<unknown>(null);

  const cargar = () => {
    setFallo(null);
    Promise.all([pedirFoto(id), pedirCerca(id)])
      .then(([r, lista]) => {
        setReferencia(r);
        setFotos(lista);
      })
      .catch(setFallo);
  };
  // eslint-disable-next-line react-hooks/exhaustive-deps
  useEffect(cargar, [id]);

  return (
    <Marco
      user={user}
      hubBaseUrl={hubBaseUrl}
      locale={locale}
      title={t('nav.photos')}
      activa="photos"
      cabecera={
        <Cabecera
          volver={{ href: RUTA, rotulo: t('similar.back') }}
          titulo={t('nearby.title')}
          // Las coordenadas de la foto de partida, que son la pregunta.
          detalle={[
            referencia?.location
              ? `${referencia.location.lat.toFixed(4)}, ${referencia.location.lon.toFixed(4)}`
              : null,
            fotos ? t('gallery.photoCount', { count: fotos.length }) : null,
          ]
            .filter(Boolean)
            .join(' · ')}
        />
      }
    >
      <div class={PAGINA}>
        {fallo !== null ? (
          <FalloDeCarga locale={locale} fallo={fallo} alReintentar={cargar} />
        ) : fotos === null ? (
          <EsqueletoFilas />
        ) : fotos.length === 0 ? (
          // Vacío no es un fallo: o la foto no trae coordenadas —la mayoría de
          // las de una cámara sin GPS— o de verdad no hay otra por allí.
          <EmptyState
            class="flex-1"
            title={t('nearby.empty.title')}
            description={t('nearby.empty.description')}
            spot="emptyPhotos"
          />
        ) : (
          <RejillaConVisor
            t={t}
            locale={locale}
            persona={user.id}
            fotos={fotos}
            alCambiar={(cambio) => setFotos((l) => l && cambio(l))}
          />
        )}
      </div>
    </Marco>
  );
}
