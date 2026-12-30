/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Añadir fotos desde el propio álbum: la galería en un diálogo, para marcar las que entran.
 * Las que ya están dentro se ven y se dice, pero no se pueden marcar.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { Button, marcarConTramo, Modal } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { anyadirAlAlbum, lineaDeTiempo, type Foto } from '../client/photosApi.js';
import type { useT } from '../i18n/index.js';
import { Miniatura } from './PhotosApp.js';
import { RejillaParaElegir, useFotosParaElegir } from './RejillaParaElegir.js';

/** Cuántas van en cada llamada: el tope de un álbum compartido para editar. */
const POR_LLAMADA = 100;

export function AnyadirAlAlbum({
  t,
  locale,
  album,
  dentro,
  alCerrar,
  alAnyadir,
}: {
  t: ReturnType<typeof useT>;
  locale: Locale;
  album: { id: string; title: string };
  /** Las que ya están en el álbum. */
  dentro: ReadonlySet<string>;
  alCerrar: () => void;
  /** Con las que han entrado, aunque sea solo una parte. */
  alAnyadir: (cuantas: number) => void;
}): JSX.Element {
  const de = useFotosParaElegir<Foto>(locale, (texto, cursor) => lineaDeTiempo(cursor, 100, texto));
  const [marcadas, setMarcadas] = useState<ReadonlySet<string>>(new Set());
  const [anyadiendo, setAnyadiendo] = useState(false);
  const ancla = useRef(-1);
  useEffect(() => {
    ancla.current = -1;
  }, [de.texto]);

  const alternar = (i: number, mayus: boolean) => {
    const r = marcarConTramo(marcadas, de.fotos, i, ancla.current, mayus);
    ancla.current = r.ancla;
    setMarcadas(new Set([...r.marcadas].filter((id) => !dentro.has(id))));
  };

  const anyadir = async (cuales: readonly string[]) => {
    setAnyadiendo(true);
    de.setError(null);
    const quedan = [...cuales];
    let hechas = 0;
    try {
      while (quedan.length > 0) {
        const tanda = quedan.slice(0, POR_LLAMADA);
        await anyadirAlAlbum(album.id, tanda);
        quedan.splice(0, tanda.length);
        hechas += tanda.length;
      }
    } catch (e) {
      // Las que faltan se quedan marcadas: «Añadir» otra vez sigue por ellas.
      de.fallar(e, () => void anyadir([...quedan]));
      setMarcadas(new Set(quedan));
    }
    setAnyadiendo(false);
    if (hechas > 0) alAnyadir(hechas);
    if (quedan.length === 0) alCerrar();
  };

  return (
    <Modal
      open
      onClose={alCerrar}
      title={t('album.addPhotosTitle', { title: album.title })}
      size="xl"
      footer={
        <>
          <Button variant="ghost" onClick={alCerrar}>
            {t('common.cancel')}
          </Button>
          <Button
            variant="primary"
            disabled={marcadas.size === 0}
            loading={anyadiendo}
            onClick={() => void anyadir([...marcadas])}
          >
            {t('album.addPhotosConfirm', { count: marcadas.size })}
          </Button>
        </>
      }
    >
      <RejillaParaElegir t={t} locale={locale} de={de} ocupada={anyadiendo}>
        {(f, i) => (
          <Miniatura
            key={f.id}
            foto={f}
            t={t}
            onOpen={() => undefined}
            seleccionada={marcadas.has(f.id)}
            onToggle={(mayus) => alternar(i, mayus)}
            {...(dentro.has(f.id) ? { fija: t('album.alreadyIn') } : {})}
          />
        )}
      </RejillaParaElegir>
    </Modal>
  );
}
