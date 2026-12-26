/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las imágenes de una página, para moverlas, estirarlas, girarlas, sustituirlas o quitarlas,
 * como en Foxit. Se ven con la herramienta de imágenes: arrastrando fuera de ellas se añade
 * otra. Con Mayús se eligen varias, que cambian como si fueran una: un escaneo puede venir
 * en tiras.
 */
import type { TargetedPointerEvent } from 'preact';
import { useEffect, useRef } from 'preact/hooks';
import type { useCajaMovil } from './cajaMovil';
import type { Caja } from './comentarios';
import {
  BarraDeElegidos,
  MarcoDeElegidos,
  TECLAS_DE_OBJETO,
  TiradoresDeElegidos,
  useElegidosEnPagina,
  type PropsDeCapa,
} from './ElegidosEnPagina';
import type { ObjetoDePagina } from './objetosDePagina';

export function ImagenesEnPagina(p: PropsDeCapa) {
  const { pagina, zoom, t } = p;
  const de = useElegidosEnPagina(p);
  const { ids, elegidos, quieto, fijos, varios, agarre } = de;

  const pulsar = (im: ObjetoDePagina, e: TargetedPointerEvent<SVGElement>) => {
    e.stopPropagation();
    if (quieto || de.guardarYa()) return;
    const estaba = ids.includes(im.id);
    if (varios && !e.shiftKey && !estaba) return; // al soltar
    if (e.shiftKey || !estaba) de.elegirUno(im.id, e.shiftKey);
    // Con el dedo, el primer toque la elige: arrastrar desplaza el documento.
    if (e.shiftKey || (!estaba && e.pointerType === 'touch')) return;
    if (im.fija || (estaba && fijos)) return;
    agarre(-1).onPointerDown(e);
  };

  return (
    <>
      <svg
        class="pointer-events-none absolute inset-0 z-10 h-full w-full"
        viewBox={`0 0 ${pagina.ancho} ${pagina.alto}`}
        data-imagenes-en-pagina
      >
        <TiradoresDeElegidos de={de} zoom={zoom} alrededor />
        {de.suyos.map((im, i) => (
          <Imagen
            key={im.id}
            im={im}
            caja={de.cajas[i]!}
            zoom={zoom}
            nombre={`${t('slides.box.image')} ${i + 1}`}
            elegida={ids.includes(im.id)}
            // La que tiene el foco al volver a leer la página: la primera de las elegidas.
            enfocar={im.id === elegidos[0]?.id}
            agarre={agarre(-1)}
            onPulsar={(e) => pulsar(im, e)}
            onClic={(e) =>
              varios && !e.shiftKey && !quieto && !de.arrastre && de.elegirUno(im.id, true)
            }
            onTecla={(e) => de.alPulsarTecla(im, e)}
          />
        ))}
        <MarcoDeElegidos de={de} zoom={zoom} />
      </svg>
      <BarraDeElegidos
        {...p}
        de={de}
        barra={t('image.toolbar')}
        teclas={t('pdf.image.keys')}
        seSustituye
      />
    </>
  );
}

function Imagen(p: {
  im: ObjetoDePagina;
  caja: Caja;
  zoom: number;
  nombre: string;
  elegida: boolean;
  enfocar: boolean;
  agarre: ReturnType<ReturnType<typeof useCajaMovil>['agarre']>;
  onPulsar: (e: TargetedPointerEvent<SVGElement>) => void;
  onClic: (e: MouseEvent) => void;
  onTecla: (e: KeyboardEvent) => void;
}) {
  const { caja, zoom, elegida, enfocar } = p;
  const seMueve = elegida && !p.im.fija;
  const marco = useRef<SVGRectElement>(null);
  useEffect(() => {
    if (enfocar) marco.current?.focus({ preventScroll: true });
  }, [enfocar]);
  return (
    <rect
      ref={marco}
      x={caja.x}
      y={caja.y}
      width={caja.ancho}
      height={caja.alto}
      role="button"
      // En minúsculas: en un SVG el atributo se escribe tal cual, y `tabIndex` no existe.
      tabindex={0}
      aria-label={p.nombre}
      aria-pressed={elegida}
      aria-describedby={seMueve ? TECLAS_DE_OBJETO : undefined}
      class="sytue-focus-ring-inner outline-none"
      fill="var(--color-accent)"
      fill-opacity={elegida ? 0 : 0.08}
      stroke="var(--color-accent)"
      stroke-width={0.8 / zoom}
      pointer-events="all"
      {...p.agarre}
      onPointerDown={p.onPulsar}
      onClick={p.onClic}
      onKeyDown={p.onTecla}
      style={{
        cursor: seMueve ? 'move' : 'pointer',
        touchAction: elegida ? 'none' : undefined,
      }}
      data-imagen={p.im.id}
      data-se-elige
    />
  );
}
