/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Un trazo de un pincel y una de sus formas, para enseñarlos. Los pinta el núcleo; sin él, basta con
 * el nombre.
 */
import type { JSX } from 'preact';
import { useEffect, useMemo, useState } from 'preact/hooks';
import { cx } from '@sytue/ui';
import type { Pincel } from '../editor/catalogo-pinceles.js';
import { enLienzo } from '../editor/geometria.js';
import { deUnaEnUna, dibujoEnNucleo, muestraEnNucleo } from '../editor/nucleo.js';
import { puntaCanonica, type Dibujo, type Punta } from '../editor/pintura.js';
import type { Plano } from '../editor/plano.js';

/** Un pincel gordo no enseña más que un borrón. */
const MAX_RADIO_DE_MUESTRA = 0.06;
/** Las que se guardan: una biblioteca grande entera. */
const MAX_HECHAS = 600;
const hechas = new Map<string, Promise<string>>();

/** Lo que se pide dos veces se pinta una; lo que falla, a la próxima se vuelve a pedir. */
function hecha(clave: string, pedir: () => Promise<Plano>): Promise<string> {
  const ya = hechas.get(clave);
  if (ya) return ya;
  const suya = pedir().then((p) => enLienzo(p).toDataURL());
  suya.catch(() => hechas.delete(clave));
  if (hechas.size >= MAX_HECHAS) hechas.delete(hechas.keys().next().value!);
  hechas.set(clave, suya);
  return suya;
}

const conColores = (p: Punta): boolean =>
  [p, ...(p.otras ?? [])].some((q) => q.dibujos?.some((d) => d.color));

/** Un trazo suyo, de `ancho` × `alto`. `viva`: cambia mientras se mira, y no se guarda ninguna. */
export function MuestraDePincel({
  pincel: { punta, radio, dureza },
  ancho = 128,
  alto = 36,
  viva = false,
}: {
  pincel: Pincel;
  ancho?: number;
  alto?: number;
  viva?: boolean;
}): JSX.Element {
  const clave = `${ancho}x${alto} ${puntaCanonica(punta)} ${radio} ${dureza}`;
  const [url, setUrl] = useState('');
  const enCola = useMemo(deUnaEnUna, []);
  useEffect(() => {
    let vivo = true;
    const pide = { punta, dureza, radio: Math.min(radio, MAX_RADIO_DE_MUESTRA) };
    const pedir = () => muestraEnNucleo(pide, 2 * ancho, 2 * alto);
    const poner = async (suya: Promise<string>): Promise<void> => {
      const x = await suya.catch(() => '');
      if (vivo) setUrl(x);
    };
    if (viva) enCola(() => poner(pedir().then((p) => enLienzo(p).toDataURL())));
    else void poner(hecha(clave, pedir));
    return () => {
      vivo = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- la clave dice el pincel entero
  }, [clave]);
  return <Pintada url={url} proporcion={ancho / alto} color={conColores(punta)} />;
}

/** Una forma, o un papel. */
export function FormaDePincel({ de }: { de: Dibujo }): JSX.Element {
  const [url, setUrl] = useState('');
  const clave = de.serie ?? `${de.ancho}x${de.alto} ${de.color} ${de.pix}`;
  useEffect(() => {
    let vivo = true;
    hecha(`forma ${clave}`, () => dibujoEnNucleo(de, 96)).then(
      (x) => vivo && setUrl(x),
      () => undefined,
    );
    return () => {
      vivo = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- la clave dice el dibujo entero
  }, [clave]);
  return <Pintada url={url} proporcion={1} color={!!de.color} />;
}

/** Sin colores suyos va de máscara: se pinta del color del texto en cualquier tema. */
function Pintada({
  url,
  proporcion,
  color,
}: {
  url: string;
  proporcion: number;
  color: boolean;
}): JSX.Element {
  const imagen = url ? `url("${url}") center / contain no-repeat` : undefined;
  return (
    <span
      aria-hidden="true"
      class={cx('block w-full', !color && 'bg-current', !url && 'opacity-0')}
      style={{ aspectRatio: String(proporcion), [color ? 'background' : 'mask']: imagen }}
    />
  );
}
