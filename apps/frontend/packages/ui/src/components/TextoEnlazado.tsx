/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { JSX } from 'preact';
import { useMemo } from 'preact/hooks';
import { correoDeDestino, enlazarTexto } from '../lib/enlaces.js';

const ENLACE = 'text-primary-text sytue-focus-ring rounded-sm underline underline-offset-2';

/**
 * Un texto plano que ha escrito otra persona —un correo, el lugar o la descripción de un
 * evento— con sus direcciones convertidas en enlaces
 * (`enlazarTexto`): una web, un «www.» o una dirección de correo en un mensaje de
 * texto se pulsaban y no hacían nada.
 *
 * Es una superficie de phishing, así que: solo `http(s)` y `mailto` (lo decide
 * `enlazarTexto`); la web sale en otra pestaña sin `opener` ni `Referer`, que no le
 * dice al remitente desde qué correo se abrió; y la pista (`title`) es el destino REAL,
 * con el `https://` que se le pone a un «www.», no el texto que escribió el remitente.
 *
 * Un `mailto:` se escribe desde Sytue con `alEscribirA` —que es donde está la cuenta—;
 * con una tecla modificadora, o sin `alEscribirA`, lo abre el navegador como siempre.
 */
export function TextoEnlazado({
  texto,
  alEscribirA,
}: {
  texto: string;
  alEscribirA?: ((direccion: string) => void) | undefined;
}): JSX.Element {
  const tramos = useMemo(() => enlazarTexto(texto), [texto]);
  return (
    <>
      {tramos.map((tr, i) => {
        if (!tr.destino) return tr.texto;
        const correo = correoDeDestino(tr.destino);
        if (correo !== null)
          return (
            <a
              key={i}
              href={tr.destino}
              title={correo}
              class={ENLACE}
              onClick={(e) => {
                if (!alEscribirA || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
                e.preventDefault();
                alEscribirA(correo);
              }}
            >
              {tr.texto}
            </a>
          );
        return (
          <a
            key={i}
            href={tr.destino}
            title={tr.destino}
            target="_blank"
            rel="noopener noreferrer"
            class={ENLACE}
          >
            {tr.texto}
          </a>
        );
      })}
    </>
  );
}
