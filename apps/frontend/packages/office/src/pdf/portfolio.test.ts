import { describe, expect, it } from 'bun:test';
import type { Adjunto, ColumnaPortfolio, Portfolio } from './api';
import {
  esInicial,
  esPdf,
  ficherosDeCartera,
  idDeAdjunto,
  lineasDeColumnas,
  porCarpetas,
  valorDeColumna,
} from './portfolio.js';

const adjunto = (nombre: string, carpeta?: string, valores?: Record<string, string>): Adjunto => ({
  nombre,
  tamano_bytes: 10,
  pagina: -1,
  ...(carpeta === undefined ? {} : { carpeta }),
  ...(valores ? { valores } : {}),
});

describe('porCarpetas', () => {
  const portfolio: Portfolio = {
    vista: 'detalles',
    carpetas: ['', 'Facturas', 'Facturas/2025', 'Vacía'],
  };

  it('agrupa en el orden del árbol, con las vacías y sin la raíz si no tiene nada', () => {
    const grupos = porCarpetas(
      [
        adjunto('b.pdf', 'Facturas/2025'),
        adjunto('a.pdf', 'Facturas'),
        adjunto('c.pdf', 'Facturas'),
      ],
      portfolio,
    );
    expect(grupos.map((g) => [g.carpeta, g.adjuntos.map((a) => a.nombre)])).toEqual([
      ['Facturas', ['a.pdf', 'c.pdf']],
      ['Facturas/2025', ['b.pdf']],
      ['Vacía', []],
    ]);
  });

  it('lo de una carpeta que no está en la lista va a la raíz, la primera', () => {
    const grupos = porCarpetas([adjunto('a.pdf', 'Facturas'), adjunto('x.pdf', 'Otra')], portfolio);
    expect(grupos[0]).toEqual({ carpeta: '', adjuntos: [adjunto('x.pdf', 'Otra')] });
  });

  it('sin Portfolio, un solo grupo con todo', () => {
    const lista = [adjunto('factura.xml'), adjunto('b.pdf')];
    expect(porCarpetas(lista, null)).toEqual([{ carpeta: '', adjuntos: lista }]);
  });
});

describe('valorDeColumna', () => {
  const col = (tipo: string): ColumnaPortfolio => ({ clave: 'k', nombre: 'K', tipo });

  it('la fecha es la del documento, sin moverla de día por la zona', () => {
    expect(valorDeColumna(col('fecha'), '2025-03-01T00:00:00', 'es')).toBe('1 mar 2025');
    expect(valorDeColumna(col('modificado'), '2025-03-01T23:59:59', 'en')).toBe('1 Mar 2025');
  });

  it('números y tamaños en el idioma', () => {
    expect(valorDeColumna(col('numero'), '1234.5', 'es')).toBe('1234,5');
    expect(valorDeColumna(col('numero'), '-2', 'de')).toBe('-2');
    expect(valorDeColumna(col('tamano'), '2048', 'es')).toBe('2,0 KB');
  });

  it('lo que no es del tipo de su columna se enseña como lo escribió el autor', () => {
    expect(valorDeColumna(col('numero'), 'no es un número', 'es')).toBe('no es un número');
    expect(valorDeColumna(col('numero'), '0x10', 'es')).toBe('0x10');
    expect(valorDeColumna(col('fecha'), 'mañana', 'es')).toBe('mañana');
    expect(valorDeColumna(col('texto'), '2025-03-01T00:00:00', 'es')).toBe('2025-03-01T00:00:00');
  });
});

describe('lineasDeColumnas', () => {
  it('sin lo que la ficha ya dice, en el orden de las columnas', () => {
    const columnas: ColumnaPortfolio[] = [
      { clave: 'Nombre', nombre: 'Nombre', tipo: 'nombre' },
      { clave: 'Importe', nombre: 'Importe', tipo: 'numero' },
      { clave: 'Tam', nombre: 'Tamaño', tipo: 'tamano' },
      { clave: 'Ref', nombre: 'Referencia', tipo: 'texto' },
      { clave: 'Falta', nombre: 'Falta', tipo: 'texto' },
    ];
    const a = adjunto('a.pdf', '', { Nombre: 'a.pdf', Importe: '2.5', Tam: '10', Ref: 'Num. 7' });
    expect(lineasDeColumnas(a, columnas, 'es')).toEqual(['Importe: 2,5', 'Referencia: Num. 7']);
    expect(lineasDeColumnas(a, null, 'es')).toEqual([]);
  });
});

describe('esPdf', () => {
  it('por el tipo que declara o por el nombre', () => {
    expect(esPdf({ ...adjunto('informe'), tipo: 'application/pdf' })).toBe(true);
    expect(esPdf(adjunto('Informe.PDF'))).toBe(true);
    expect(esPdf({ ...adjunto('factura.xml'), tipo: 'text/xml' })).toBe(false);
  });
});

describe('dos adjuntos con el mismo nombre', () => {
  const primero = adjunto('informe.pdf', '2024');
  const segundo = { ...adjunto('informe.pdf', '2025'), cual: 1 };

  it('tienen cada uno su identidad en la lista', () => {
    expect(idDeAdjunto(primero)).not.toBe(idDeAdjunto(segundo));
    expect(idDeAdjunto({ ...primero, cual: 0 })).toBe(idDeAdjunto(primero));
  });

  it('solo uno es el documento inicial', () => {
    const portfolio: Portfolio = {
      vista: 'detalles',
      carpetas: [''],
      inicial: 'informe.pdf',
      inicial_cual: 1,
    };
    expect(esInicial(segundo, portfolio)).toBe(true);
    expect(esInicial(primero, portfolio)).toBe(false);
    expect(esInicial(primero, { vista: 'detalles', carpetas: [''], inicial: 'informe.pdf' })).toBe(
      true,
    );
    expect(esInicial(primero, { vista: 'detalles', carpetas: [''] })).toBe(false);
    expect(esInicial(primero, null)).toBe(false);
  });
});

describe('ficherosDeCartera', () => {
  it('una línea sin «/» delante es la carpeta de las rutas que la siguen', () => {
    expect(
      ficherosDeCartera(
        '/Documentos/anexo.pdf\n\n  Facturas/2025 \n/Drive/marzo.pdf\n/Drive/abril.pdf\nVacía\nFotos\n /Fotos/recibo.jpg',
      ),
    ).toEqual({
      rutas: ['/Documentos/anexo.pdf', '/Drive/marzo.pdf', '/Drive/abril.pdf', '/Fotos/recibo.jpg'],
      carpetas: ['', 'Facturas/2025', 'Facturas/2025', 'Fotos'],
    });
    expect(ficherosDeCartera('')).toEqual({ rutas: [], carpetas: [] });
  });
});
