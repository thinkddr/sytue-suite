/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los casos que recorre también Fyne: saltar a un sitio, buscar dentro de una
 * conversación, copiarla, repartir direcciones, reducir fotos y limpiar a un remitente
 * tienen que dar lo mismo en las dos. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (!GlobalRegistrator.isRegistered) GlobalRegistrator.register();

import { describe, expect, test } from 'bun:test';
import {
  TOPE_IMPORTANTES,
  TOPE_RECORDATORIOS,
  alternarImportante,
  nombrarBusqueda,
  normalizarCopiaParaMi,
  normalizarImportantes,
  normalizarMarcarLeido,
  normalizarNombresDeBusqueda,
  normalizarRecordatorios,
  normalizarRespuesta,
  normalizarTamanoTexto,
  ponerRecordatorio,
} from '../client/enElDispositivo.js';
import { recordatoriosPorVer } from '../client/recordatorios.js';
import { buscarEnTexto, ordenarDestinos } from './buscarTexto.js';
import {
  conversacionComoTexto,
  dondeAbrir,
  esPrimeraVez,
  idsDelRemitente,
  intermedios,
} from './conversacion.js';
import { conCopiaParaMi, partirPegado, pasarACco, repetidas } from './direcciones.js';
import { enlacesDelCorreo } from './enlacesDelCorreo.js';
import { medidasReducidas, sePuedeReducir } from './reducirFoto.js';
import { nombreDelZipDeCorreos, zipDeCorreos } from './zipDeCorreos.js';

// Cada fichero trae sus campos; un caso mal escrito falla al compararlo.
// eslint-disable-next-line @typescript-eslint/no-explicit-any
type Caso = Record<string, any>;

/** Pasa cada caso del fichero por `hacer`, con su nombre delante para saber cuál falla. */
async function iguales(
  fichero: string,
  hacer: (c: Caso) => unknown,
  quiero: (c: Caso) => unknown,
): Promise<void> {
  const lista = (await Bun.file(
    new URL(`../../../../../fyne/apps/mail/testdata/${fichero}.json`, import.meta.url),
  ).json()) as Caso[];
  expect(lista.length).toBeGreaterThan(2);
  for (const c of lista) expect([c.nombre, hacer(c)]).toEqual([c.nombre, quiero(c)]);
}

describe('casos compartidos con Fyne', () => {
  test('«Ir a…»: primero lo que empieza así', () =>
    iguales(
      'ir-a',
      (c) => ordenarDestinos(c.nombres, c.consulta),
      (c) => c.orden,
    ));

  test('buscar en la conversación', () =>
    iguales(
      'buscar-en-conversacion',
      (c) => buscarEnTexto(c.texto, c.consulta),
      (c) => ({ total: c.total, fragmentos: c.fragmentos }),
    ));

  test('la conversación como texto', () =>
    iguales(
      'conversacion-como-texto',
      (c) => conversacionComoTexto(c.asunto, c.mensajes),
      (c) => c.sale,
    ));

  test('por dónde se abre un hilo y qué se pliega', () =>
    iguales(
      'mensajes-intermedios',
      (c) => [dondeAbrir(c.leidos), intermedios(c.leidos)],
      (c) => [c.abre, c.ocultos],
    ));

  test('la primera vez que alguien escribe', () =>
    iguales(
      'primera-vez',
      (c) => esPrimeraVez(c.encontrados, c.hilo, c.direccion),
      (c) => c.sale,
    ));

  test('qué se limpia de un remitente', () =>
    iguales(
      'limpiar-remitente',
      (c) => idsDelRemitente(c.mensajes, c.direccion, c.entrada, c.conservar),
      (c) => c.ids,
    ));

  test('los enlaces de un correo', () =>
    iguales(
      'enlaces-del-correo',
      (c) => enlacesDelCorreo(c.html, c.texto),
      (c) => c.enlaces,
    ));

  test('la copia para uno mismo', () =>
    iguales(
      'copia-para-mi',
      (c) => conCopiaParaMi(c.para, c.cc, c.cco, c.propia, c.modo),
      (c) => c.sale,
    ));

  test('pasar a CCO', () =>
    iguales(
      'pasar-a-cco',
      (c) => pasarACco(c.para, c.cc, c.cco, c.propia),
      (c) => c.sale,
    ));

  test('pegar direcciones', () =>
    iguales(
      'pegar-direcciones',
      (c) => {
        const fichas = partirPegado(c.texto);
        return [fichas, repetidas(fichas)];
      },
      (c) => [c.fichas, c.repetidas],
    ));

  test('las medidas de una foto reducida', () =>
    iguales(
      'medidas-foto',
      (c) => medidasReducidas(c.ancho, c.alto),
      (c) => c.sale,
    ));

  test('lo que se guarda en el dispositivo', async () => {
    const c = (await Bun.file(
      new URL('../../../../../fyne/apps/mail/testdata/en-el-dispositivo.json', import.meta.url),
    ).json()) as Record<string, { nombre: string; entra: unknown; sale: unknown }[]>;
    for (const [clave, normalizar] of Object.entries({
      marcarLeido: normalizarMarcarLeido,
      tamanoTexto: normalizarTamanoTexto,
      respuesta: normalizarRespuesta,
      copiaParaMi: normalizarCopiaParaMi,
      importantes: normalizarImportantes,
      recordatorios: normalizarRecordatorios,
      nombresDeBusqueda: normalizarNombresDeBusqueda,
    })) {
      expect([clave, c[clave]!.length > 1]).toEqual([clave, true]);
      for (const x of c[clave]!)
        expect([clave, x.nombre, normalizar(x.entra)]).toEqual([clave, x.nombre, x.sale as never]);
    }
  });
});

test('marcar importante quita, pone y se niega cuando ya no caben', () => {
  expect(alternarImportante([], ' Ana@ACME.eu ')).toEqual(['ana@acme.eu']);
  expect(alternarImportante(['ana@acme.eu'], 'ANA@acme.eu')).toEqual([]);
  const llenos = Array.from({ length: TOPE_IMPORTANTES }, (_, i) => `p${i}@acme.eu`);
  expect(alternarImportante(llenos, 'otra@acme.eu')).toBeNull();
  expect(alternarImportante(llenos, 'p0@acme.eu')).toHaveLength(TOPE_IMPORTANTES - 1);
});

test('un recordatorio por hilo: el nuevo quita al viejo aunque no quepan más', () => {
  const lleno = Array.from({ length: TOPE_RECORDATORIOS }, (_, i) => ({
    hilo: `T${i}`,
    cuando: '2026-12-26T08:00:00.000Z',
  }));
  const nuevo = { hilo: 'T3', cuando: '2026-12-30T08:00:00.000Z' };
  expect(ponerRecordatorio(lleno, nuevo)?.filter((r) => r.hilo === 'T3')).toEqual([nuevo]);
  expect(ponerRecordatorio(lleno, { ...nuevo, hilo: 'otro' })).toBeNull();
});

test('los recordatorios que tocan: se olvida el del hilo que ya no existe, no el que no se pudo leer', async () => {
  const r = (hilo: string, cuando: string) => ({ hilo, cuando });
  const { avisos, sobran } = await recordatoriosPorVer(
    [
      r('sigue', '2026-12-24T08:00:00.000Z'),
      r('borrado', '2026-12-23T08:00:00.000Z'),
      r('falla', '2026-12-22T08:00:00.000Z'),
      r('manana', '2026-12-26T08:00:00.000Z'),
    ],
    Date.parse('2026-12-25T00:00:00Z'),
    async (hilo) => {
      if (hilo === 'falla') throw new Error('sin red');
      return {
        emails: hilo === 'sigue' ? [{ id: 'm', threadId: hilo, subject: 'Contrato' }] : [],
      } as never;
    },
  );
  expect(avisos.map((a) => [a.hilo, a.asunto])).toEqual([['sigue', 'Contrato']]);
  expect(sobran).toEqual(['borrado']);
});

test('el nombre de una búsqueda se va con ella', () => {
  const nombres = nombrarBusqueda({ vieja: 'Vieja' }, ['is:unread'], 'is:unread', ' Pendiente ');
  expect(nombres).toEqual({ 'is:unread': 'Pendiente' });
  expect(nombrarBusqueda(nombres, ['is:unread'], 'is:unread', '  ')).toEqual({});
});

test('qué fotos se ofrecen reducir', () => {
  const foto = (type: string, mb: number): File =>
    new File([new Uint8Array(mb * 1024 * 1024)], 'f', { type });
  expect(sePuedeReducir(foto('image/jpeg', 3))).toBe(true);
  expect(sePuedeReducir(foto('image/jpeg', 0.2))).toBe(false);
  expect(sePuedeReducir(foto('image/gif', 3))).toBe(false);
  expect(sePuedeReducir(foto('application/pdf', 3))).toBe(false);
});

describe('descargar varios correos', () => {
  const leer = async (m: { id: string }): Promise<Blob> => new Blob([`correo ${m.id}`]);
  const dos = [
    { id: 'a', subject: 'Factura' },
    { id: 'b', subject: 'Factura' },
    { id: 'c', subject: ' ' },
  ];

  test('un ZIP con un .eml por correo, sin pisarse los nombres', async () => {
    const zip = await zipDeCorreos(dos, 'Sin asunto', leer, () => true);
    const dentro = await zip!.text();
    expect(dentro).toContain('Factura.eml');
    expect(dentro).toContain('Sin asunto.eml');
    for (const m of dos) expect(dentro).toContain(`correo ${m.id}`);
    // Tres nombres distintos en el directorio.
    const nombres = dentro.match(/[A-Z][\w ()-]*\.eml/g) ?? [];
    expect(new Set(nombres).size).toBe(3);
    expect(nombreDelZipDeCorreos(new Date(2026, 11, 4))).toBe('mail-2026-12-04.zip');
  });

  test('si se cancela no hay ZIP, y si uno no se lee tampoco', async () => {
    const leidos: string[] = [];
    const sale = await zipDeCorreos(
      dos,
      '',
      async (m) => {
        leidos.push(m.id);
        return leer(m);
      },
      (n) => n < 2,
    );
    expect([sale, leidos]).toEqual([null, ['a']]);
    const roto = zipDeCorreos(
      dos,
      '',
      () => Promise.reject(new Error('no')),
      () => true,
    );
    await expect(roto).rejects.toThrow('no');
  });
});
