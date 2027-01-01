/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las hojas de papel del documento. Van FUERA del folio, que es el modelo: detrás, el papel con su
 * color, su marca de agua y su borde; delante, lo que se repite en cada página (encabezado, pie,
 * títulos de tabla), la raya de las notas y, donde el marco de una tabla o un párrafo sombreado cruza
 * de una página a otra, otra vez el papel, para tapar el hueco.
 */
import { Fragment, type JSX } from 'preact';
import { saneaHtmlDeDocumento } from '@sytue/ui';
import { RAYA_DE_NOTAS } from './paginar';
import { HUECO_ENTRE_HOJAS, xDeHoja, type Vista } from './paginacion';

const px = (n: number): string => `${n}px`;

/** Una hoja. Con `recorte`, solo esa franja, desde arriba de la hoja; en sus extremos, con su sombra
 *  (la de los lados ya está detrás). */
function Papel(props: {
  vista: Vista;
  i: number;
  color: string;
  recorte?: [number, number];
}): JSX.Element {
  const { vista, i, color, recorte } = props;
  const p = vista.paginas[i]!;
  const h = vista.hojas[p.hoja]!;
  const [desde, hasta] = recorte ?? [0, 0];
  return (
    <div
      class="sytue-hoja"
      style={{
        left: px(xDeHoja(vista.hojas, p.hoja)),
        top: px(p.y),
        width: px(h.ancho),
        height: px(p.alto),
        backgroundColor: color,
        '--doc-page-margin': px(h.izquierda),
        ...(recorte && {
          clipPath: `inset(${desde || -12}px 0 ${p.alto - hasta || -12}px)`,
        }),
      }}
    >
      {vista.marca !== '' && (
        <div
          data-marca
          // El estilo que hornea pagedecor.ts, con una sola baldosa: la de esta hoja.
          style={`${vista.marca};z-index:0;background-size:100% 100%;background-repeat:no-repeat`}
        />
      )}
      {vista.borde !== '' && <div data-borde style={vista.borde} />}
      {!p.blanca && <span class="sytue-folio-numero">{p.numero}</span>}
    </div>
  );
}

export function HojasDetras({ vista, color }: { vista: Vista; color: string }): JSX.Element {
  return (
    <div class="sytue-hojas sytue-hojas-detras" aria-hidden="true">
      {vista.paginas.map((_, i) => (
        <Papel key={i} vista={vista} i={i} color={color} />
      ))}
    </div>
  );
}

export function HojasDelante(props: {
  vista: Vista;
  color: string;
  /** Un clic en la copia de un encabezado o un pie: el de verdad viene aquí y se escribe en él. */
  alPulsarRegion?: ((region: number, pagina: number, e: MouseEvent) => void) | undefined;
  /** Un clic en un enlace dentro de una copia (encabezado/pie repetido). */
  alPulsarEnlace?: ((e: MouseEvent) => boolean) | undefined;
}): JSX.Element {
  const { vista, color, alPulsarRegion, alPulsarEnlace } = props;
  const { paginas, hojas } = vista;
  return (
    <div class="sytue-hojas" aria-hidden="true">
      {vista.cruza.map(({ pagina: i, desde }) => {
        const antes = paginas[i - 1]!;
        const p = paginas[i]!;
        const pie = antes.alto - antes.abajo;
        const ancho = Math.max(hojas[antes.hoja]!.ancho, hojas[p.hoja]!.ancho);
        // El borde de abajo de la última fila se queda.
        const fin = desde - antes.y + 1;
        const conNotas = antes.notas.length > 0;
        return (
          <Fragment key={i}>
            <div
              class="sytue-hueco"
              style={{
                left: px((hojas[0]!.ancho - ancho) / 2),
                width: px(ancho),
                top: px(p.y - HUECO_ENTRE_HOJAS),
                height: px(HUECO_ENTRE_HOJAS),
              }}
            />
            {conNotas && (
              <Papel
                vista={vista}
                i={i - 1}
                color={color}
                recorte={[fin, antes.yNotas - antes.y]}
              />
            )}
            <Papel
              vista={vista}
              i={i - 1}
              color={color}
              recorte={[conNotas ? pie : fin, antes.alto]}
            />
            <Papel vista={vista} i={i} color={color} recorte={[0, p.arriba]} />
          </Fragment>
        );
      })}
      {paginas.map(
        (p, i) =>
          p.notas.length > 0 && (
            <div
              key={`n${i}`}
              class="sytue-raya-notas"
              style={{
                left: px(xDeHoja(hojas, p.hoja) + hojas[p.hoja]!.izquierda),
                top: px(p.yNotas - RAYA_DE_NOTAS / 2),
              }}
            />
          ),
      )}
      {vista.rayas.map((r, i) => (
        <div
          key={`r${i}`}
          style={{ left: px(r.x), top: px(r.y), width: px(r.ancho), borderTop: r.borde }}
        />
      ))}
      {vista.copias.map((c) => {
        const { region } = c;
        const pulsar = region !== undefined && alPulsarRegion;
        const alClic =
          pulsar || alPulsarEnlace
            ? (e: MouseEvent) => {
                if (alPulsarEnlace?.(e)) return;
                if (pulsar) pulsar(region, c.pagina, e);
              }
            : undefined;
        return (
          // Una copia, como el papel, no es de nadie: el de verdad está en el folio, con su teclado.
          // eslint-disable-next-line jsx-a11y/no-static-element-interactions, jsx-a11y/click-events-have-key-events
          <div
            key={`${c.pagina}-${region ?? 't'}-${c.y}`}
            class={`sytue-page sytue-copia ${pulsar ? 'cursor-text' : ''}`}
            style={{ left: px(c.x), top: px(c.y), width: px(c.ancho) }}
            onClick={alClic}
            dangerouslySetInnerHTML={{ __html: saneaHtmlDeDocumento(c.html) }}
          />
        );
      })}
    </div>
  );
}
