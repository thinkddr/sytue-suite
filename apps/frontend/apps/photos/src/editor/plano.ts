/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los píxeles del editor y lo que mira alrededor de cada uno: desenfocar, arrastrar y
 * pixelar. La misma cuenta que `render/vecindad.go`.
 */

/** Como un `ImageData`, que también vale, para poder probarlo sin navegador. */
export interface Plano {
  readonly width: number;
  readonly height: number;
  readonly data: Uint8ClampedArray;
}

export const planoDe = (width: number, height: number): Plano => ({
  width,
  height,
  data: new Uint8ClampedArray(4 * width * height),
});

export const copiaDe = (p: Plano): Plano => ({
  width: p.width,
  height: p.height,
  data: p.data.slice(),
});

/** Lee la foto entre píxeles y deja los cuatro canales en `out`; fuera de ella, el borde. */
export function bilineal(
  { width: w, height: h, data }: Plano,
  px: number,
  py: number,
  out: { [i: number]: number },
  en = 0,
): void {
  const x = Math.min(Math.max(px, 0), w - 1);
  const y = Math.min(Math.max(py, 0), h - 1);
  const x0 = Math.floor(x);
  const y0 = Math.floor(y);
  const derecha = x0 + 1 < w ? 4 : 0;
  const a = 4 * (y0 * w + x0);
  const c = y0 + 1 < h ? a + 4 * w : a;
  const fx = x - x0;
  const fy = y - y0;
  for (let i = 0; i < 4; i += 1) {
    const arriba = data[a + i]! + (data[a + derecha + i]! - data[a + i]!) * fx;
    const abajo = data[c + i]! + (data[c + derecha + i]! - data[c + i]!) * fx;
    out[en + i] = Math.floor(arriba + (abajo - arriba) * fy + 0.5);
  }
}

/**
 * Desenfoque gaussiano de desviación `sigma` px, por filas y luego por columnas: con la
 * campana de verdad si es corto, y con tres medias móviles de ancho no entero si no. Las dos
 * cambian de forma continua con `sigma`: redondeando el radio a píxeles, la previa y el
 * original no saldrían iguales.
 */
export function desenfocar(src: Plano, sigma: number): Plano {
  if (sigma < 0.05) return src;
  const { width: w, height: h } = src;
  const filas = planoDe(w, h);
  const dst = planoDe(w, h);
  const linea = desenfoqueDeLinea(Math.max(w, h), sigma);
  const pasada = (
    de: Uint8ClampedArray,
    a: Uint8ClampedArray,
    n: number,
    m: number,
    salto: number,
    entre: number,
  ) => {
    for (let k = 0; k < m; k += 1) {
      const inicio = k * entre;
      for (let i = 0, o = inicio; i < n; i += 1, o += salto) {
        linea.lin[3 * i] = de[o]!;
        linea.lin[3 * i + 1] = de[o + 1]!;
        linea.lin[3 * i + 2] = de[o + 2]!;
      }
      const lin = linea.hacer(n);
      for (let i = 0, o = inicio; i < n; i += 1, o += salto) {
        a[o] = Math.floor(lin[3 * i]! + 0.5);
        a[o + 1] = Math.floor(lin[3 * i + 1]! + 0.5);
        a[o + 2] = Math.floor(lin[3 * i + 2]! + 0.5);
        a[o + 3] = de[o + 3]!;
      }
    }
  };
  pasada(src.data, filas.data, w, h, 4, 4 * w);
  pasada(filas.data, dst.data, h, w, 4 * w, 4);
  return dst;
}

function desenfoqueDeLinea(largo: number, sigma: number) {
  const lin = new Float64Array(3 * largo);
  const otra = new Float64Array(3 * largo);
  if (sigma < 4) {
    const r = Math.ceil(3 * sigma);
    const pesos = Float64Array.from({ length: r + 1 }, (_, i) =>
      Math.exp(-(i * i) / (2 * sigma * sigma)),
    );
    const suma = pesos.reduce((s, x, i) => s + (i > 0 ? 2 * x : x), 0);
    return {
      lin,
      hacer(n: number): Float64Array {
        for (let i = 0; i < n; i += 1) {
          for (let c = 0; c < 3; c += 1) {
            let t = lin[3 * i + c]! * pesos[0]!;
            for (let k = 1; k <= r; k += 1) {
              const a = i - k < 0 ? 0 : i - k;
              const b = i + k >= n ? n - 1 : i + k;
              t += (lin[3 * a + c]! + lin[3 * b + c]!) * pesos[k]!;
            }
            otra[3 * i + c] = t / suma;
          }
        }
        return otra;
      },
    };
  }
  const v = (sigma * sigma) / 3;
  const l = Math.floor((Math.sqrt(12 * v + 1) - 1) / 2);
  const borde = ((2 * l + 1) * (l * (l + 1) - 3 * v)) / (6 * (v - (l + 1) * (l + 1)));
  const ancho = 2 * borde + 2 * l + 1;
  return {
    lin,
    hacer(n: number): Float64Array {
      let de = lin;
      let a = otra;
      const en = (i: number) => 3 * (i < 0 ? 0 : i >= n ? n - 1 : i);
      for (let vuelta = 0; vuelta < 3; vuelta += 1) {
        for (let c = 0; c < 3; c += 1) {
          let suma = 0;
          for (let k = -l; k <= l; k += 1) suma += de[en(k) + c]!;
          for (let i = 0; i < n; i += 1) {
            const sale = de[en(i - l - 1) + c]!;
            const entra = de[en(i + l + 1) + c]!;
            a[3 * i + c] = (suma + borde * (sale + entra)) / ancho;
            suma += entra - de[en(i - l) + c]!;
          }
        }
        [de, a] = [a, de];
      }
      return de;
    },
  };
}

/** Desenfoque de movimiento: la media a lo largo de un segmento. */
export function arrastrar(foto: Plano, largo: number, angulo: number): Plano {
  const sen = Math.sin((angulo * Math.PI) / 180);
  const cos = Math.cos((angulo * Math.PI) / 180);
  return barrer(foto, largo, (d) => [1, 0, d * cos, 0, 1, d * sen]);
}

/**
 * La media de lo que cada píxel encuentra al recorrer `largo` píxeles de un camino: `donde` da
 * la transformación afín que lo lleva a `d` de él. En pasadas de cuatro muestras cada vez más
 * juntas, que hacen la de 64 con doce.
 */
export function barrer(
  foto: Plano,
  largo: number,
  donde: (d: number) => readonly [number, number, number, number, number, number],
): Plano {
  const { width: w, height: h } = foto;
  const m = [0, 0, 0, 0];
  let src = foto;
  for (let paso = largo / 4; paso > 0.125 && paso * 64 > largo / 4; paso /= 4) {
    const dst = planoDe(w, h);
    const sitios = [-1.5, -0.5, 0.5, 1.5].map((i) => donde(i * paso));
    for (let y = 0; y < h; y += 1) {
      for (let x = 0; x < w; x += 1) {
        let r = 0;
        let g = 0;
        let b = 0;
        for (const t of sitios) {
          bilineal(src, t[0] * x + t[1] * y + t[2], t[3] * x + t[4] * y + t[5], m);
          r += m[0]!;
          g += m[1]!;
          b += m[2]!;
        }
        const o = 4 * (y * w + x);
        dst.data[o] = Math.floor(r / 4 + 0.5);
        dst.data[o + 1] = Math.floor(g / 4 + 0.5);
        dst.data[o + 2] = Math.floor(b / 4 + 0.5);
        dst.data[o + 3] = src.data[o + 3]!;
      }
    }
    src = dst;
  }
  return src;
}

/** Deja cada cuadro de `lado` píxeles con su color medio. */
export function pixelar({ width: w, height: h, data }: Plano, lado: number): Plano {
  const n = Math.max(1, Math.floor(lado + 0.5));
  const dst = planoDe(w, h);
  for (let y0 = 0; y0 < h; y0 += n) {
    for (let x0 = 0; x0 < w; x0 += n) {
      const y1 = Math.min(h, y0 + n);
      const x1 = Math.min(w, x0 + n);
      const cuantos = (y1 - y0) * (x1 - x0);
      for (let c = 0; c < 3; c += 1) {
        let s = 0;
        for (let y = y0; y < y1; y += 1)
          for (let x = x0; x < x1; x += 1) s += data[4 * (y * w + x) + c]!;
        s = Math.floor(s / cuantos + 0.5);
        for (let y = y0; y < y1; y += 1)
          for (let x = x0; x < x1; x += 1) dst.data[4 * (y * w + x) + c] = s;
      }
      for (let y = y0; y < y1; y += 1)
        for (let x = x0; x < x1; x += 1) dst.data[4 * (y * w + x) + 3] = data[4 * (y * w + x) + 3]!;
    }
  }
  return dst;
}
