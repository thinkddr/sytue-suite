/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Un árbol de etiquetas de mentira para las pruebas: se lee y se cambia como lo hace el motor
 * (`pdfaccesible.go`), con los `id` de cada lectura.
 */
import type {
  CambiosDeEtiquetas,
  ElementoAccesible,
  InformeDeAccesibilidad,
} from './accesibilidad';

export interface Nodo {
  tipo: string;
  texto?: string;
  alt?: string;
  pagina?: number;
  /** Su altura en la página; sin ella, debajo del anterior. */
  y?: number;
  hijos?: Nodo[];
}

export const nodo = (tipo: string, que: string | Nodo[] = '', mas: Partial<Nodo> = {}): Nodo => ({
  tipo,
  ...(typeof que === 'string' ? (que ? { texto: que } : {}) : { hijos: que }),
  ...mas,
});

export class Arbol {
  titulo = 'Acta';
  idioma = 'es';
  /** Lo que ocupa cada uno, que no cambia al moverlo en el árbol. */
  private readonly alturas = new Map<Nodo, number>();
  constructor(readonly raices: Nodo[]) {}

  informe(): InformeDeAccesibilidad {
    const elementos: ElementoAccesible[] = [];
    const baja = (n: Nodo, id: string, prof: number) => {
      const { pagina = 0, tipo, texto, alt } = n;
      const y = this.alturas.get(n) ?? n.y ?? 700 - this.alturas.size * 20;
      this.alturas.set(n, y);
      elementos.push({
        id,
        tipo,
        prof,
        pagina,
        caja: [50, y, 150, y + 10],
        ...(texto ? { texto } : {}),
        ...(alt ? { alt } : {}),
        ...(['Table', 'TR'].includes(tipo) ? { fijo: true } : {}),
      });
      n.hijos?.forEach((x, i) => baja(x, `${id}.${i}`, prof + 1));
    };
    this.raices.forEach((n, i) => baja(n, String(i), 0));
    const problemas = elementos
      .filter((e) => e.tipo === 'Figure' && !e.alt)
      .map((e) => ({ codigo: 'imagenSinAlternativo', pagina: e.pagina, elemento: e.id }));
    const { titulo, idioma } = this;
    return { etiquetado: elementos.length > 0, idioma, titulo, problemas, elementos };
  }

  private sitio(id: string): { lista: Nodo[]; n: number; nodo: Nodo } {
    const camino = id.split('.').map(Number);
    let lista = this.raices;
    for (const n of camino.slice(0, -1)) lista = lista[n]!.hijos!;
    const n = camino.at(-1)!;
    return { lista, n, nodo: lista[n]! };
  }

  aplicar({ titulo, idioma, elementos = [] }: CambiosDeEtiquetas): void {
    this.titulo = titulo ?? this.titulo;
    this.idioma = idioma ?? this.idioma;
    for (const c of elementos) {
      const { lista, n, nodo: suyo } = this.sitio(c.id);
      if (!suyo) throw new Error(`no está ${c.id}`);
      if (c.alt !== undefined) suyo.alt = c.alt;
      if (c.tipo) suyo.tipo = c.tipo;
      if (c.junto) {
        const junto = this.sitio(c.junto);
        lista.splice(n, 1);
        const ahora = junto.lista.indexOf(junto.nodo);
        junto.lista.splice(c.donde === 'detras' ? ahora + 1 : ahora, 0, suyo);
      }
      if (c.adorno) {
        lista.splice(n, 1);
        // El que se queda sin nada se va con él.
        for (let id = c.id; id.includes('.');) {
          id = id.slice(0, id.lastIndexOf('.'));
          const padre = this.sitio(id);
          if (padre.nodo.texto || padre.nodo.hijos?.length) break;
          padre.lista.splice(padre.n, 1);
        }
      }
    }
  }
}
