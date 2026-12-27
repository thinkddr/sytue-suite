/**
 * Una página, o un trozo, como imagen en el NAVEGADOR: la instantánea y lo que se da a leer al
 * asistente. Ya está dibujada en SVG, con sus fuentes y sus imágenes dentro, y basta pintarla en un
 * `canvas`. Exportar páginas a imágenes no va por aquí: las hace el motor (`enImagenes.ts`).
 *
 * El único requisito real es que el SVG sea AUTOSUFICIENTE: nada de referencias
 * externas. Lo es por construcción —las fuentes van como `@font-face` con un
 * `data:` y las imágenes también—, y por eso esto funciona sin pedirle nada al
 * servidor.
 */

import { bytesABase64 } from '../lib/base64';
import type { Caja } from './comentarios';
import { conFuentesDeReserva } from './fuentesSvg';

/**
 * Escala por defecto. 2 equivale a 144 ppp, que es lo que hace falta para que
 * una captura de una página no se vea borrosa en una pantalla moderna ni al
 * imprimirla en un documento. Subirla a 4 cuadruplica la memoria del `canvas`
 * y un A4 se planta en 100 megapíxeles.
 */
const ESCALA_IMAGEN_POR_DEFECTO = 2;

/** Tope de píxeles por página. Por encima, los navegadores devuelven un canvas
 *  en blanco SIN error, que es peor que negarse. */
const MAX_PIXELES = 40e6;

/**
 * Convierte el SVG de una página en una imagen.
 *
 * `fondo` importa: un PDF no declara color de papel y un PNG con transparencia
 * se ve negro en cualquier visor con tema oscuro. En JPEG no hay alfa siquiera,
 * así que sin fondo el papel saldría negro.
 */
export async function paginaComoImagen(
  svg: string,
  anchoPt: number,
  altoPt: number,
  opciones: {
    formato?: 'png' | 'jpeg';
    escala?: number;
    fondo?: string;
    /** Zona a quedarse, en coordenadas del SVG: `[x, y, ancho, alto]`. */
    recorte?: [number, number, number, number];
  } = {},
): Promise<Blob> {
  const formato = opciones.formato ?? 'png';
  const fondo = opciones.fondo ?? '#ffffff';
  let escala = opciones.escala ?? ESCALA_IMAGEN_POR_DEFECTO;

  if (anchoPt <= 0 || altoPt <= 0) throw new Error('pagina_sin_tamano');
  // Se BAJA la escala en vez de fallar: quien exporta un plano A0 quiere su
  // imagen, no un error sobre píxeles.
  const maxEscala = Math.sqrt(MAX_PIXELES / (anchoPt * altoPt));
  if (escala > maxEscala) escala = Math.max(1, maxEscala);

  const ancho = Math.max(1, Math.round(anchoPt * escala));
  const alto = Math.max(1, Math.round(altoPt * escala));
  // El recorte se aplica DESPLAZANDO la página dentro de un lienzo más pequeño,
  // no recortando el resultado: la página se dibuja una sola vez y a la escala
  // que toca, así que un trozo de un plano sale con el mismo detalle que si se
  // hubiera exportado entero.
  const [rx, ry, rw, rh] = opciones.recorte ?? [0, 0, anchoPt, altoPt];
  const anchoSalida = Math.max(1, Math.round(rw * escala));
  const altoSalida = Math.max(1, Math.round(rh * escala));

  const imagen = await cargarSVG(svg);
  const canvas = document.createElement('canvas');
  canvas.width = anchoSalida;
  canvas.height = altoSalida;
  const ctx = canvas.getContext('2d');
  if (!ctx) throw new Error('sin_canvas');
  ctx.fillStyle = fondo;
  ctx.fillRect(0, 0, anchoSalida, altoSalida);
  ctx.drawImage(imagen, -rx * escala, -ry * escala, ancho, alto);

  return await new Promise<Blob>((resolver, rechazar) => {
    canvas.toBlob(
      (b) => (b ? resolver(b) : rechazar(new Error('canvas_vacio'))),
      formato === 'jpeg' ? 'image/jpeg' : 'image/png',
      formato === 'jpeg' ? 0.92 : undefined,
    );
  });
}

/** A cuántos píxeles se dibuja el lado largo para buscar lo que tiene. */
const LADO_PARA_BUSCAR = 800;

/**
 * La parte de la página que no es papel en blanco, en sus puntos; nada si lo es toda. En el dibujo y
 * no en el SVG: los márgenes de un escaneado solo se ven pintándolo. En el motor, `cajaDeLoDibujado`.
 */
export async function loDibujado(
  svg: string,
  { ancho, alto }: { ancho: number; alto: number },
): Promise<Caja | null> {
  const escala = LADO_PARA_BUSCAR / Math.max(ancho, alto, 1);
  const w = Math.max(1, Math.round(ancho * escala));
  const h = Math.max(1, Math.round(alto * escala));
  const imagen = await cargarSVG(svg);
  const canvas = document.createElement('canvas');
  [canvas.width, canvas.height] = [w, h];
  const ctx = canvas.getContext('2d', { willReadFrequently: true });
  if (!ctx) return null;
  ctx.fillStyle = '#ffffff';
  ctx.fillRect(0, 0, w, h);
  ctx.drawImage(imagen, 0, 0, w, h);
  const c = cajaDeTinta(ctx.getImageData(0, 0, w, h).data, w);
  const [ex, ey] = [ancho / w, alto / h];
  return c && { x: c.x * ex, y: c.y * ey, ancho: c.ancho * ex, alto: c.alto * ey };
}

/** Lo que ocupan los píxeles que no son papel. */
export function cajaDeTinta(rgba: Uint8ClampedArray, w: number): Caja | null {
  let [x0, y0, x1, y1] = [w, Infinity, 0, 0];
  for (let i = 0; i < rgba.length; i += 4) {
    if (Math.min(rgba[i]!, rgba[i + 1]!, rgba[i + 2]!) >= 0xf0) continue;
    const x = (i / 4) % w;
    const y = (i / 4 - x) / w;
    [x0, x1] = [Math.min(x0, x), Math.max(x1, x + 1)];
    [y0, y1] = [Math.min(y0, y), y + 1];
  }
  return x1 > x0 ? { x: x0, y: y0, ancho: x1 - x0, alto: y1 - y0 } : null;
}

/**
 * Carga el SVG como imagen decodificada.
 *
 * Va por `data:` con base64 y NO por `URL.createObjectURL`: un blob URL de tipo
 * `image/svg+xml` lo tratan algunos navegadores como documento externo y
 * bloquean el `data:` de las fuentes incrustadas, con lo que el texto sale con
 * la tipografía equivocada. El `data:` no tiene ese problema porque el SVG
 * entero es el propio recurso.
 */
function cargarSVG(svg: string): Promise<HTMLImageElement> {
  return new Promise((resolver, rechazar) => {
    const img = new Image();
    img.onload = () => resolver(img);
    img.onerror = () => rechazar(new Error('svg_ilegible'));
    img.src = svgComoURL(svg);
  });
}

/** El SVG de una página como la dirección de una imagen. */
export const svgComoURL = (svg: string): string =>
  'data:image/svg+xml;base64,' + aBase64(conFuentesDeReserva(asegurarNamespace(svg)));

/**
 * `btoa` solo acepta bytes latin-1, así que una página con un solo acento lo
 * hace lanzar. Se codifica a UTF-8 primero, que es lo que el SVG declara.
 */
function aBase64(texto: string): string {
  return bytesABase64(new TextEncoder().encode(texto));
}

/**
 * Un SVG suelto necesita su `xmlns` para que el navegador lo cargue como
 * imagen. El del motor ya lo trae; esto cubre el caso de que alguien pase un
 * fragmento, que fallaría con un «svg_ilegible» sin pista de por qué.
 */
function asegurarNamespace(svg: string): string {
  if (svg.includes('xmlns=')) return svg;
  return svg.replace('<svg', '<svg xmlns="http://www.w3.org/2000/svg"');
}

/** Nombre de fichero de una página, con el número rellenado a la izquierda para
 *  que el explorador las ordene bien más allá de la novena. */
export function nombreDePagina(base: string, numero: number, total: number, ext: string): string {
  const ancho = String(total).length;
  return `${base}-${String(numero).padStart(ancho, '0')}.${ext}`;
}

/** Lanza la descarga de un blob con el nombre dado. */
export function descargarBlob(blob: Blob, nombre: string): void {
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = nombre;
  document.body.appendChild(a);
  a.click();
  a.remove();
  // El objeto se libera en el siguiente turno: revocarlo en el mismo cancela la
  // descarga en Safari.
  setTimeout(() => URL.revokeObjectURL(url), 0);
}
