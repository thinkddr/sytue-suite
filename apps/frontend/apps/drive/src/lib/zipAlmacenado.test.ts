/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { crc32, nombreDelZip, RutasZip, zipAlmacenado } from '@sytue/ui/browser/zip';
import { leerZip } from './zip-lector-fixture.js';

/**
 * El CRC del ZIP: el valor de comprobación del estándar para «123456789» es CBF43926.
 * VISTO EN ROJO (2026-12-06): con el polinomio sin reflejar (0x04C11DB7) en la tabla, la
 * suma salía 0xFC4F2BE9.
 */
test('el CRC-32 es el de ZIP', () => {
  expect(crc32(new TextEncoder().encode('123456789'))).toBe(0xcbf43926);
  expect(crc32(new Uint8Array())).toBe(0);
});

/**
 * La descarga en lote del Drive de la bóveda: lo que se arma aquí lo tiene que abrir un
 * descompresor, con las carpetas, los nombres con tilde y un fichero vacío.
 * VISTO EN ROJO (2026-12-06): apuntando en el directorio central la posición de la
 * entrada SIGUIENTE, el lector daba «la cabecera local de Año 2026/ no dice lo mismo que
 * la central»; y sin la bandera UTF-8 (bit 11), `utf8` salía falso en las cuatro.
 */
test('un ZIP almacenado con carpetas, tildes y un fichero vacío se lee entero', async () => {
  const zip = await zipAlmacenado([
    { ruta: 'Año 2026/' },
    { ruta: 'Año 2026/acta ñ.txt', datos: new Blob(['acta de la reunión']) },
    { ruta: 'Año 2026/vacío.txt', datos: new Blob([]) },
    { ruta: 'foto.bin', datos: new Blob([new Uint8Array([0, 255, 1, 254])]) },
  ]);
  expect(zip.type).toBe('application/zip');
  const leido = leerZip(new Uint8Array(await zip.arrayBuffer()));
  expect(leido.map((e) => [e.nombre, e.carpeta, e.utf8])).toEqual([
    ['Año 2026/', true, true],
    ['Año 2026/acta ñ.txt', false, true],
    ['Año 2026/vacío.txt', false, true],
    ['foto.bin', false, true],
  ]);
  expect(new TextDecoder().decode(leido[1]!.datos)).toBe('acta de la reunión');
  expect(leido[2]!.datos.length).toBe(0);
  expect([...leido[3]!.datos]).toEqual([0, 255, 1, 254]);
});

/**
 * `comprobar` corta a medias: la vista se cerró o se canceló.
 * VISTO EN ROJO (2026-12-06): sin llamar a `comprobar` entre entradas, la promesa se
 * resolvía con el ZIP entero.
 */
test('armar el ZIP se corta cuando lo pide quien llama', async () => {
  let llamadas = 0;
  const cortar = () => {
    if (++llamadas === 2) throw new Error('cancelado');
  };
  await expect(
    zipAlmacenado(
      [
        { ruta: 'a.txt', datos: new Blob(['a']) },
        { ruta: 'b.txt', datos: new Blob(['b']) },
      ],
      cortar,
    ),
  ).rejects.toThrow('cancelado');
});

/**
 * En la bóveda el nombre lo pone quien sube el fichero: ninguno puede salir de la
 * carpeta donde se descomprime (zip slip), y dos iguales en el mismo sitio no se pisan.
 * Las reglas son las del ZIP de Fyne (`apps/nucleo/storage/drive_zip.go`).
 * VISTO EN ROJO (2026-12-06): sin cambiar «/» y «\» en `segmento`, «../../.bashrc» salía
 * tal cual en la ruta; y comparando con mayúsculas, «acta.PDF» se quedaba «Docs/acta.PDF»,
 * que al descomprimir en Windows o macOS pisa a «Docs/Acta.pdf»; sin «:» en la clase,
 * «C:\Windows\win.ini» salía «C:_Windows_win.ini»; y sin pasar a NFC, «Café» con la tilde
 * suelta se quedaba sin su «(2)».
 */
test('los nombres no escapan de la carpeta y los repetidos no se pisan', () => {
  const rutas = new RutasZip();
  expect(rutas.unica('', '../../.bashrc')).toBe('.._.._.bashrc');
  expect(rutas.unica('', '..')).toBe('_');
  expect(rutas.unica('', 'C:\\Windows\\win.ini')).toBe('C__Windows_win.ini');
  expect(rutas.unica('', 'línea\nnueva')).toBe('línea_nueva');
  expect(rutas.unica('Docs/', 'Acta.pdf')).toBe('Docs/Acta.pdf');
  expect(rutas.unica('Docs/', 'acta.PDF')).toBe('Docs/acta (2).PDF');
  expect(rutas.unica('Docs/', 'Acta.pdf')).toBe('Docs/Acta (3).pdf');
  expect(rutas.unica('Otra/', 'Acta.pdf')).toBe('Otra/Acta.pdf');
  expect(rutas.unica('', 'Docs')).toBe('Docs');
  expect(rutas.unica('', 'Docs')).toBe('Docs (2)');
  // «Café» escrito de las dos formas de Unicode (é junta, y e + tilde suelta).
  expect(rutas.unica('', 'Caf\u00e9.txt')).toBe('Caf\u00e9.txt');
  expect(rutas.unica('', 'Cafe\u0301.txt')).toBe('Cafe\u0301 (2).txt');
  // Lo que Windows no admite: su explorador se salta la entrada y el fichero falta sin más.
  // VISTO EN ROJO (2026-12-24): salían tal cual.
  for (const [nombre, sale] of [
    ['¿Qué? <1>|"*.txt', '¿Qué_ _1____.txt'],
    ['fin.', 'fin_'],
    ['CON.txt', 'CON_.txt'],
    ['nul', 'nul_'],
    ['com1.tar.gz', 'com1_.tar.gz'],
    ['console.txt', 'console.txt'],
    ['com10', 'com10'],
  ] as const)
    expect(rutas.unica('', nombre)).toBe(sale);
  expect(nombreDelZip('Fotos de 2026')).toBe('Fotos de 2026.zip');
  expect(nombreDelZip('copia.zip')).toBe('copia.zip');
  expect(nombreDelZip()).toBe('sytue-drive.zip');
});
