/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { JSX } from 'preact';
import { useMemo, useState } from 'preact/hooks';
import { Button, Icon, TextoEnlazado } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { separarCita } from './utils.js';

const PARRAFO =
  'max-w-[68ch] text-base leading-relaxed [overflow-wrap:anywhere] whitespace-pre-wrap';

/** Separa la firma RFC 3676 (`-- \n`) para pintarla con menor protagonismo. */
function separarFirma(texto: string): { principal: string; firma: string | null } {
  const m = /\r?\n-- \r?\n/.exec(texto);
  if (!m) return { principal: texto, firma: null };
  return {
    principal: texto.slice(0, m.index),
    firma: texto.slice(m.index + 1),
  };
}

function CuerpoConFirma({
  texto,
  alEscribirA,
}: {
  texto: string;
  alEscribirA?: ((direccion: string) => void) | undefined;
}): JSX.Element {
  const { principal, firma } = useMemo(() => separarFirma(texto), [texto]);
  if (!firma) {
    return (
      <p class={`text-text ${PARRAFO}`}>
        <TextoEnlazado texto={texto} alEscribirA={alEscribirA} />
      </p>
    );
  }
  return (
    <div class="max-w-[68ch]">
      <p class={`text-text ${PARRAFO}`}>
        <TextoEnlazado texto={principal} alEscribirA={alEscribirA} />
      </p>
      <p class="text-text-subtle mt-3 text-[13px] leading-relaxed [overflow-wrap:anywhere] whitespace-pre-wrap">
        <TextoEnlazado texto={firma} alEscribirA={alEscribirA} />
      </p>
    </div>
  );
}

/**
 * El cuerpo de texto de un mensaje del hilo, con el historial que arrastra plegado.
 *
 * En una conversación cada respuesta repite todas las anteriores, y leer el hilo era
 * leerlo entero tantas veces como mensajes tuviera. Como el «•••» de Gmail, lo nuevo
 * se ve y la cita espera tras un botón; desplegarla la pone DEBAJO del botón, que no
 * se mueve, para que plegarla otra vez no obligue a buscarlo. Un mensaje que es solo
 * cita no se pliega (lo decide `separarCita`).
 *
 * Solo para la rama de texto de `MessageBodyView`: en el HTML la cita va dentro del
 * iframe aislado, y plegarla allí es otra cosa.
 */
export function TextoConCita({
  t,
  texto,
  alEscribirA,
}: {
  t: T;
  texto: string;
  /** Escribe a la dirección de un `mailto:` desde Sytue (ver `TextoEnlazado`). */
  alEscribirA?: ((direccion: string) => void) | undefined;
}): JSX.Element {
  const { cuerpo, cita } = useMemo(() => separarCita(texto), [texto]);
  const [abierta, setAbierta] = useState(false);
  if (!cita) return <CuerpoConFirma texto={texto} alEscribirA={alEscribirA} />;
  return (
    <div>
      <CuerpoConFirma texto={cuerpo} alEscribirA={alEscribirA} />
      <div class="mt-2">
        <Button
          size="sm"
          variant="ghost"
          aria-expanded={abierta}
          onClick={() => setAbierta(!abierta)}
          trailingIcon={<Icon name={abierta ? 'chevronUp' : 'chevronDown'} />}
        >
          {t(abierta ? 'reader.hideQuoted' : 'reader.showQuoted')}
        </Button>
      </div>
      {abierta ? (
        <blockquote class={`border-border text-text-muted mt-2.5 border-l-2 pl-3.5 ${PARRAFO}`}>
          <TextoEnlazado texto={cita} alEscribirA={alEscribirA} />
        </blockquote>
      ) : null}
    </div>
  );
}
