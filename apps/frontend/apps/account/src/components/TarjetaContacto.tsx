/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Descargar tu tarjeta de contacto (`.vcf`) para dársela a alguien. Lleva lo GUARDADO, no
 * lo que se esté escribiendo, y el móvil solo si se marca: un fichero que se reenvía no se
 * recoge. Se hace aquí mismo y no sale a ningún sitio.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Button, Checkbox, Icon } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { descargarTexto, paraNombreDeFichero } from '../lib/codigosRecuperacion.js';
import { vcardDe, type Tarjeta } from '../lib/tarjeta.js';

export function TarjetaContacto({
  t,
  tarjeta,
  movil,
}: {
  t: T;
  tarjeta: Tarjeta;
  /** El móvil verificado de la cuenta; vacío si no hay o no se sabe. */
  movil: string;
}): JSX.Element {
  const [conMovil, setConMovil] = useState(false);
  return (
    <section
      id="perfil-tarjeta"
      aria-labelledby="perfil-tarjeta-titulo"
      class="flex flex-col items-start gap-2"
    >
      <h3 id="perfil-tarjeta-titulo" class="text-sm font-semibold">
        {t('card.title')}
      </h3>
      <p id="perfil-tarjeta-ayuda" class="text-text-muted text-xs">
        {t('card.hint')}
      </p>
      {movil ? (
        <Checkbox
          label={t('card.phone', { phone: movil })}
          checked={conMovil}
          onChange={(e) => setConMovil(e.currentTarget.checked)}
        />
      ) : null}
      <Button
        variant="secondary"
        size="sm"
        leadingIcon={<Icon name="download" size={16} />}
        aria-describedby="perfil-tarjeta-ayuda"
        disabled={!tarjeta.nombre.trim()}
        onClick={() =>
          descargarTexto(
            `${paraNombreDeFichero(tarjeta.nombre)}.vcf`,
            vcardDe({ ...tarjeta, ...(conMovil && movil ? { movil } : {}) }),
            'text/vcard',
          )
        }
      >
        {t('card.download')}
      </Button>
    </section>
  );
}
