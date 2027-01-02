/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El lienzo del editor: pinta una receta sobre la foto, con la GPU cuando son los cuatro
 * deslizadores de siempre, en CPU (`capas.ts`) lo demás y con el núcleo de Go (`nucleo.ts`) lo
 * que solo sabe él. Los tres caminos dan los mismos píxeles que el servicio al exportar.
 */
import { aproximada, mascaraDeGo, retoqueSoloGo, soloGo, transparente } from './alcance.js';
import { pintarCapas } from './capas.js';
import { clamp01, type RGB } from './color.js';
import { cargarLetra } from './encima.js';
import {
  comoSale,
  conGeometria,
  crudaDe,
  enLienzo,
  lienzo,
  origenPara,
  pixelesDe,
  retocadaAqui,
  type Fuente,
} from './geometria.js';
import { piezaDe } from './marcoDeImagen.js';
import { mascaraDe } from './mascaras.js';
import {
  coberturaEnNucleo,
  deUnaEnUna,
  encuadrarEnNucleo,
  pintarEnNucleo,
  pintarEnteraEnNucleo,
  retocarEnNucleo,
  type Cobertura,
} from './nucleo.js';
import type { Plano } from './plano.js';
import { esCapa, opacidadDe, recetaVacia, type Mascara, type Paso, type Receta } from './receta.js';
import { enTamanyo, transformacionDe } from './transformacion.js';

/** Las capas que se ven, en su orden. */
const capasDe = (r: Receta): Paso[] =>
  r.pasos.filter((p) => esCapa(p) && !p.oculto && opacidadDe(p) > 0);

export const tieneCapas = (r: Receta): boolean => capasDe(r).length > 0;

/** ¿La pinta el núcleo de Go? */
const conNucleo = (fuente: Fuente, r: Receta): boolean =>
  soloGo(r) || (transparente(fuente) && tieneCapas(r));

/** `fuente` reducida a `lado` como mucho. */
function reducida(fuente: Fuente, lado: number): Fuente {
  const k = Math.min(1, lado / Math.max(1, fuente.width, fuente.height));
  if (k === 1) return fuente;
  const c = lienzo(Math.round(fuente.width * k), Math.round(fuente.height * k));
  c.getContext('2d', { willReadFrequently: true })?.drawImage(fuente, 0, 0, c.width, c.height);
  return comoSale(c, fuente, fuente.origen);
}

/** Las capas de la receta sobre `fuente`, en CPU y en un lienzo nuevo. */
function pintar(fuente: Fuente, r: Receta, lado = Infinity): HTMLCanvasElement {
  return enLienzo(pintarCapas(pixelesDe(reducida(fuente, lado)), r, ...fuente.origen));
}

/** La foto con su retoque, lo dé quien lo dé; todavía sin geometría. */
export async function retocada(cruda: Fuente, r: Receta): Promise<Fuente> {
  if (!retoqueSoloGo(r)) return retocadaAqui(cruda, r);
  return comoSale(enLienzo(await retocarEnNucleo(cruda, r)), cruda, cruda.origen);
}

/** ¿La geometría sale distinta en el núcleo? Cambiar de tamaño, sí: aquí lo hace el navegador. */
export const geometriaDeGo = (r: Receta): boolean => r.pasos.some((p) => p.tipo === 'tamanyo');

/** La foto, ya retocada, con su geometría; `lado` como en `conGeometria`. */
export async function encuadrada(foto: Fuente, r: Receta, lado = Infinity): Promise<Fuente> {
  if (!geometriaDeGo(r)) return conGeometria(foto, r, lado);
  return comoSale(enLienzo(await encuadrarEnNucleo(foto, r, lado)), foto, origenPara(foto, r));
}

/** La foto entera, para guardarla: aquí no vale una aproximación, y sin núcleo falla. */
export async function pintarParaGuardar(bm: ImageBitmap, r: Receta): Promise<HTMLCanvasElement> {
  return pintarEntera(await enteraDe(bm, r), r);
}

const enteraDe = async (bm: ImageBitmap, r: Receta): Promise<Fuente> =>
  encuadrada(await retocada(crudaDe(bm), r), r);

async function pintarEntera(fuente: Fuente, r: Receta): Promise<HTMLCanvasElement> {
  return conNucleo(fuente, r) ? enLienzo(await pintarEnteraEnNucleo(fuente, r)) : pintar(fuente, r);
}

/** Hasta aquí, el borde de lo que se copia va a la misma escala que la foto. */
const LADO_AL_COPIAR = 4096;

/** Lo seleccionado de la foto entera, sin lo que sobre alrededor, en un PNG. */
export async function seleccionRecortada(bm: ImageBitmap, r: Receta, k: Mascara): Promise<Blob> {
  const fuente = await enteraDe(bm, r);
  const coge = await coberturaDe(fuente, r, k, LADO_AL_COPIAR);
  const pintada = await pintarEntera(fuente, r);
  const { width: w, height: h } = pintada;
  const g = pintada.getContext('2d')!;
  g.globalCompositeOperation = 'destination-in';
  g.imageSmoothingQuality = 'high';
  g.drawImage(enLienzo(tenyida(coge, [0, 0, 0, 255])), 0, 0, w, h);
  const c = piezaDe(coge, w, h);
  if (!c) throw new Error('la selección no coge nada');
  const hoja = lienzo(Math.max(1, Math.round(c.w)), Math.max(1, Math.round(c.h)));
  hoja
    .getContext('2d')!
    .drawImage(pintada, -Math.round(c.cx - c.w / 2), -Math.round(c.cy - c.h / 2));
  return new Promise((si, no) =>
    hoja.toBlob((b) => (b ? si(b) : no(new Error('sin PNG'))), 'image/png'),
  );
}

const LADO_MASCARA = 640;

/** Cuánto coge una máscara de cada píxel de la foto, sin capas. */
export async function coberturaDe(
  fuente: Fuente,
  r: Receta,
  k: Mascara,
  lado = LADO_MASCARA,
): Promise<Cobertura> {
  if (mascaraDeGo(k)) return coberturaEnNucleo(fuente, r, k, lado);
  const { width, height, data } = pixelesDe(reducida(fuente, lado));
  const [ow, oh] = fuente.origen;
  const alfa = mascaraDe(k, enTamanyo(transformacionDe(ow, oh, r), width));
  const coge = new Uint8Array(width * height);
  const c: RGB = [0, 0, 0];
  for (let i = 0; i < coge.length; i += 1) {
    for (let n = 0; n < 3; n += 1) c[n] = data[4 * i + n]! / 255;
    coge[i] = Math.floor(clamp01(alfa(c, i % width, Math.floor(i / width))) * 255 + 0.5);
  }
  return { width, height, data: coge };
}

/** Dónde se nota una capa, en rojo, para verlo sobre la foto. */
export async function pintarMascara(
  fuente: Fuente,
  r: Receta,
  k: Mascara,
): Promise<HTMLCanvasElement> {
  return enLienzo(tenyida(await coberturaDe(fuente, r, k), [225, 40, 40, 150]));
}

/** De un color, tanto como coja; con `fuera`, lo que no. */
export function tenyida(
  { width, height, data }: Cobertura,
  [r, g, b, a]: readonly [number, number, number, number],
  fuera = false,
): Plano {
  const pix = new Uint8ClampedArray(4 * data.length);
  for (const [i, v] of data.entries()) {
    pix.set([r, g, b, (a * (fuera ? 255 - v : v)) / 255], 4 * i);
  }
  return { width, height, data: pix };
}

/** El lado de la muestra: con más píxeles el histograma sale igual y tarda más. */
const LADO_MUESTRA = 256;

/**
 * Los píxeles de `fuente` reducida, con las capas de la receta (o sin ellas). Se pinta en CPU
 * y no se lee el lienzo de WebGL: leerlo de vuelta para la GPU en cada fotograma.
 */
export function muestraDe(fuente: HTMLCanvasElement, r?: Receta, lado = LADO_MUESTRA): Plano {
  const mide = [fuente.width, fuente.height] as const;
  const de =
    'origen' in fuente ? (fuente as Fuente) : comoSale(fuente, { origen: mide, real: mide }, mide);
  const pequenya = reducida(de, lado);
  const img = pixelesDe(pequenya);
  return r ? pintarCapas(img, aproximada(r), ...pequenya.origen) : img;
}

/** La muestra de lo que enseña el lienzo, la pinte quien la pinte. */
export const muestraPintada = async (
  fuente: Fuente,
  r: Receta,
  lado = LADO_MUESTRA,
): Promise<Plano> =>
  conNucleo(fuente, r)
    ? pintarEnNucleo(fuente, r, lado).catch(() => muestraDe(fuente, r, lado))
    : muestraDe(fuente, r, lado);

/** Una receta entera, sobre la foto de partida: para enseñarla en pequeño. */
export async function deUnVistazo(cruda: Fuente, r: Receta): Promise<Plano> {
  const letras = r.pasos.filter((p) => p.tipo === 'texto' && !p.oculto).map(cargarLetra);
  const foto = await encuadrada(await retocada(cruda, r), r);
  await Promise.all(letras);
  return muestraPintada(foto, r, Infinity);
}

// ── WebGL2: los cuatro deslizadores de siempre, en la GPU ───────────────────
//
// Una sola pasada con los pasos desplegados como uniformes: una lista de (tipo, valor) que el
// shader recorre en orden. Así un arrastre de un deslizador es un `uniform` y un `draw`, no
// una recompilación.

const VS = `#version 300 es
in vec2 a;out vec2 v;void main(){v=vec2(a.x,1.0-a.y);gl_Position=vec4(a*2.0-1.0,0.0,1.0);}`;

const FS = `#version 300 es
precision highp float;
in vec2 v;out vec4 o;uniform sampler2D img;
uniform int n;uniform int tipo[32];uniform float valor[32];
float lum(vec3 c){return dot(c,vec3(0.2126,0.7152,0.0722));}
void main(){
  vec4 tex=texture(img,v);
  vec3 c=tex.rgb;
  for(int i=0;i<32;i++){ if(i>=n) break; float x=valor[i];
    if(tipo[i]==0) c*=pow(2.0,x);
    else if(tipo[i]==1) c=(c-0.5)*(1.0+x)+0.5;
    else if(tipo[i]==2){ float l=lum(c); c=l+(c-l)*(1.0+x); }
    else if(tipo[i]==3){ c.r*=1.0+0.15*x; c.b*=1.0-0.15*x; }
  }
  o=vec4(clamp(c,0.0,1.0),tex.a);
}`;

const CODIGO: Partial<Record<Paso['tipo'], number>> = {
  exposicion: 0,
  contraste: 1,
  saturacion: 2,
  temperatura: 3,
};

/** ¿Puede pintarla el shader entera? */
function enLaGPU(r: Receta): boolean {
  const capas = capasDe(r);
  return (
    capas.length <= 32 &&
    capas.every(
      (p) => p.tipo in CODIGO && !p.mascara && !p.mezcla && p.params?.opacidad === undefined,
    )
  );
}

/** Motor de color en GPU. `null` si WebGL2 no está: entonces se usa la CPU. */
class MotorGL {
  private gl: WebGL2RenderingContext;
  private prog: WebGLProgram;
  private tex: WebGLTexture;
  private uN: WebGLUniformLocation;
  private uTipo: WebGLUniformLocation;
  private uValor: WebGLUniformLocation;

  static crear(canvas: HTMLCanvasElement): MotorGL | null {
    const gl = canvas.getContext('webgl2', {
      premultipliedAlpha: false,
      preserveDrawingBuffer: true,
      alpha: true,
    });
    if (!gl) return null;
    try {
      return new MotorGL(gl);
    } catch {
      return null;
    }
  }

  private constructor(gl: WebGL2RenderingContext) {
    this.gl = gl;
    const sh = (t: number, src: string): WebGLShader => {
      const s = gl.createShader(t)!;
      gl.shaderSource(s, src);
      gl.compileShader(s);
      if (!gl.getShaderParameter(s, gl.COMPILE_STATUS))
        throw new Error(gl.getShaderInfoLog(s) ?? 'shader');
      return s;
    };
    const prog = gl.createProgram();
    gl.attachShader(prog, sh(gl.VERTEX_SHADER, VS));
    gl.attachShader(prog, sh(gl.FRAGMENT_SHADER, FS));
    gl.linkProgram(prog);
    if (!gl.getProgramParameter(prog, gl.LINK_STATUS))
      throw new Error(gl.getProgramInfoLog(prog) ?? 'link');
    this.prog = prog;
    gl.useProgram(prog);
    const buf = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, buf);
    gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([0, 0, 1, 0, 0, 1, 1, 1]), gl.STATIC_DRAW);
    const a = gl.getAttribLocation(prog, 'a');
    gl.enableVertexAttribArray(a);
    gl.vertexAttribPointer(a, 2, gl.FLOAT, false, 0, 0);
    this.tex = gl.createTexture()!;
    gl.bindTexture(gl.TEXTURE_2D, this.tex);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
    this.uN = gl.getUniformLocation(prog, 'n')!;
    this.uTipo = gl.getUniformLocation(prog, 'tipo')!;
    this.uValor = gl.getUniformLocation(prog, 'valor')!;
  }

  /** Sube la imagen ya con la geometría aplicada. Se hace una vez por fuente. */
  cargar(fuente: TexImageSource): void {
    const gl = this.gl;
    gl.bindTexture(gl.TEXTURE_2D, this.tex);
    gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL, false);
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, fuente);
  }

  /** Pinta la receta de color sobre la fuente cargada. Es lo que se llama por arrastre. */
  pintar(r: Receta, ancho: number, alto: number): void {
    const gl = this.gl;
    const pasos = capasDe(r);
    gl.canvas.width = ancho;
    gl.canvas.height = alto;
    gl.viewport(0, 0, ancho, alto);
    gl.useProgram(this.prog);
    gl.uniform1i(this.uN, pasos.length);
    gl.uniform1iv(
      this.uTipo,
      new Int32Array(32).map((_, i) => (pasos[i] && CODIGO[pasos[i].tipo]) ?? 0),
    );
    gl.uniform1fv(
      this.uValor,
      new Float32Array(32).map((_, i) => pasos[i]?.params?.valor ?? 0),
    );
    gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
  }
}

/** Un lienzo y con qué se pinta en él. */
export class Pintor {
  private readonly gl: MotorGL | null;
  private fuente: Fuente | null = null;
  /** Lo que hay subido a la GPU: la fuente o lo que pintó la CPU. */
  private subida: HTMLCanvasElement | null = null;
  /** Lo que tardó la última pasada entera en CPU, en ms. */
  private tardo = 0;
  /** Y en el núcleo: la primera vez no se sabe, y arrastrando empieza en pequeño. */
  private tardoNucleo = Infinity;
  /** ¿Ha pintado ya algo el núcleo? Hasta entonces se ve lo que sepa esta página. */
  private hayNucleo = false;
  /** Cuenta lo pintado aquí: lo que el núcleo conteste a algo anterior ya no vale. */
  private epoca = 0;
  private readonly enCola = deUnaEnUna();

  constructor(
    private readonly donde: HTMLCanvasElement,
    /** El núcleo no llega: lo que se ve no lleva ni grupos ni efectos. */
    private readonly alFallar: () => void = () => undefined,
    /** Ha cambiado lo que se ve. */
    private readonly alPintar: () => void = () => undefined,
  ) {
    this.gl = MotorGL.crear(donde);
  }

  /** La foto con su geometría, sobre la que se pinta desde ahora. */
  cargar(fuente: Fuente): void {
    this.fuente = fuente;
  }

  /**
   * Pinta la receta. `deprisa`, mientras se arrastra: si la última pasada entera se notó, se
   * pinta una copia reducida. Devuelve si quedó a medias y falta la entera.
   */
  pintar(r: Receta, deprisa = false): boolean {
    const f = this.fuente;
    if (!f) return false;
    // Una foto muy grande para esta página se pinta en el núcleo, que no la deja parada.
    if (conNucleo(f, r) || (f.width * f.height > MUCHOS && !enLaGPU(r))) {
      return this.conNucleo(f, r, deprisa);
    }
    this.epoca += 1;
    return this.aqui(f, r, deprisa);
  }

  private conNucleo(f: Fuente, r: Receta, deprisa: boolean): boolean {
    const reducir = deprisa && this.tardoNucleo > 60;
    if (!this.hayNucleo) this.aqui(f, aproximada(r), deprisa);
    const { epoca } = this;
    this.enCola(async () => {
      if (epoca !== this.epoca) return;
      const t0 = performance.now();
      try {
        const hecha = await pintarEnNucleo(f, r, reducir ? LADO_DEPRISA : Infinity);
        if (!reducir) this.tardoNucleo = performance.now() - t0;
        this.hayNucleo = true;
        if (epoca === this.epoca && f === this.fuente) this.ensenyar(enLienzo(hecha), f);
      } catch {
        if (epoca !== this.epoca) return;
        this.hayNucleo = false;
        this.aqui(f, aproximada(r), deprisa);
        this.alFallar();
      }
    });
    return reducir;
  }

  private aqui(f: Fuente, r: Receta, deprisa: boolean): boolean {
    if (enLaGPU(r) && this.gl) {
      this.subir(f);
      this.gl.pintar(r, f.width, f.height);
      this.alPintar();
      return false;
    }
    // En el hilo de la página: con la foto entera (2048 px) y un paso que mire alrededor son
    // unos 300 ms al soltar.
    const reducir = deprisa && this.tardo > 40;
    const t0 = performance.now();
    const hecha = pintar(f, r, reducir ? LADO_DEPRISA : Infinity);
    if (!reducir) this.tardo = performance.now() - t0;
    this.ensenyar(hecha, f);
    return reducir;
  }

  private ensenyar(hecha: HTMLCanvasElement, f: Fuente): void {
    if (this.gl) {
      this.subir(hecha);
      this.gl.pintar(recetaVacia(), f.width, f.height);
    } else {
      this.donde.width = f.width;
      this.donde.height = f.height;
      this.donde.getContext('2d')?.drawImage(hecha, 0, 0, f.width, f.height);
    }
    this.alPintar();
  }

  private subir(c: HTMLCanvasElement): void {
    if (this.subida === c) return;
    this.gl?.cargar(c);
    this.subida = c;
  }
}

const LADO_DEPRISA = 720;
/** Los píxeles que esta página pinta de una vez sin que se note demasiado: más que los de una copia. */
const MUCHOS = 9_000_000;
