// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (typeof document === 'undefined') GlobalRegistrator.register();

import './html-estatico.js';
import { expect, test } from 'bun:test';
import type { Note, NoteInput, Notebook, NotebookInput } from '@sytue/api-clients';
import { abrir, desempaquetar, empaquetar, nuevosParametros } from './crypto.js';
import {
  descifrarVolcadoCifrado,
  importarVolcadoCifrado,
  leerVolcadoCifrado,
} from './importarCifrado.js';
import { EncryptedBackupUnavailable } from './onexGuard.js';

const bytes = (s: string) => new TextEncoder().encode(s);

test('reconoce volcados cifrados limpios (.onex y HTML nativo) y deja pasar los normales', async () => {
  const { params, key } = await nuevosParametros('contrasena-de-prueba-123');
  const cipher = await empaquetar(key, {
    title: 'Secreto',
    content: '<p>Privado</p><script>alert(1)</script>',
    data: { icon: '🔐' },
  });
  const onex = JSON.stringify({
    formato: 'sytue.notepads',
    version: 1,
    notebook: {
      title: 'Diario cifrado',
      emoji: '🔒',
      color: '#146a47',
      layout: 'tree',
      visibility: 'public',
      encrypted: true,
      crypto: params,
    },
    notas: [
      {
        kind: 'text',
        content_cipher: cipher,
        data: {},
        x: 10,
        y: 20,
        col: 1,
        position: 3,
        width: 320,
        pinned: true,
      },
    ],
  });

  const leido = leerVolcadoCifrado(bytes(onex), 'diario.onex');
  expect(leido).not.toBeNull();
  expect(leido!.notebook.title).toBe('Diario cifrado');
  expect(leido!.notas).toHaveLength(1);

  // El HTML nativo con el volcado embebido también se detecta.
  const html = `<!doctype html><html><body><script type="application/json" id="sytue-notepads-volcado">${onex}</script></body></html>`;
  expect(leerVolcadoCifrado(bytes(html), 'diario.html')?.notebook.title).toBe('Diario cifrado');

  // Un volcado en claro o Markdown devuelve null para seguir el camino habitual.
  expect(
    leerVolcadoCifrado(
      bytes(
        JSON.stringify({
          formato: 'sytue.notepads',
          version: 1,
          notebook: { title: 'Claro' },
          notas: [],
        }),
      ),
      'claro.onex',
    ),
  ).toBeNull();
  expect(leerVolcadoCifrado(bytes('# Nota\nTexto'), 'nota.md')).toBeNull();
});

test('rechaza en local volcados cifrados con restos en claro, campos desconocidos o claves duplicadas', async () => {
  const { params, key } = await nuevosParametros('contrasena-de-prueba-123');
  const cipher = await empaquetar(key, { title: 'x', content: '<p>y</p>' });
  const baseBook = { title: 'Privado', encrypted: true, crypto: params };
  const baseNote = { kind: 'text', content_cipher: cipher, data: {} };
  const casos = [
    JSON.stringify({
      formato: 'sytue.notepads',
      version: 1,
      notebook: baseBook,
      notas: [{ ...baseNote, title: 'fuga' }],
    }),
    JSON.stringify({
      formato: 'sytue.notepads',
      version: 1,
      notebook: baseBook,
      notas: [{ ...baseNote, links: [{ target_kind: 'note', target_id: 'a' }] }],
    }),
    JSON.stringify({
      formato: 'sytue.notepads',
      version: 1,
      notebook: baseBook,
      notas: [{ ...baseNote, data: { secreto: 1 } }],
    }),
    JSON.stringify({
      formato: 'sytue.notepads',
      version: 1,
      notebook: { ...baseBook, extra: 1 },
      notas: [baseNote],
    }),
    '{"formato":"sytue.notepads","version":1,"notebook":{"title":"x","encrypted":false,"Encrypted":true},"notas":[]}',
    JSON.stringify({
      formato: 'sytue.notepads',
      version: 1,
      notebook: { title: 'Claro' },
      notas: [baseNote],
    }),
  ];
  for (const c of casos) {
    expect(() => leerVolcadoCifrado(bytes(c), 'copia.onex')).toThrow(EncryptedBackupUnavailable);
  }
});

test('descifra para la vista previa saneada y resella con clave y sal nuevas al importar', async () => {
  const pass = 'mi-frase-secreta-larga';
  const origen = await nuevosParametros(pass);
  const cipherOk = await empaquetar(origen.key, {
    title: 'Plan confidencial',
    content: '<p>Texto</p><script>evil()</script>',
    data: { icon: '🗝️', big: 42 },
  });
  const otra = await nuevosParametros('otra-frase-distinta-99');
  const cipherRoto = await empaquetar(otra.key, { title: 'No abre', content: '<p>x</p>' });

  const raw = JSON.stringify({
    formato: 'sytue.notepads',
    version: 1,
    notebook: {
      title: 'Bóveda',
      emoji: '🔐',
      color: '#0e7490',
      layout: 'list',
      visibility: 'public',
      encrypted: true,
      crypto: origen.params,
    },
    notas: [
      {
        kind: 'text',
        content_cipher: cipherOk,
        data: {},
        col: 0,
        position: 2,
        width: 300,
        pinned: true,
      },
      { kind: 'text', content_cipher: cipherRoto, data: {} },
    ],
  });

  const archivo = leerVolcadoCifrado(bytes(raw), 'boveda.onex')!;
  const claveOrigen = await abrir(archivo.crypto, pass);
  expect(claveOrigen).not.toBeNull();

  const vista = await descifrarVolcadoCifrado(archivo, claveOrigen!);
  expect(vista.descartadas).toBe(1);
  expect(vista.notasPreview).toHaveLength(1);
  expect(vista.notasPreview[0]!.title).toBe('Plan confidencial');
  expect(vista.notasPreview[0]!.content).toContain('<p>Texto</p>');
  expect(vista.notasPreview[0]!.content).not.toContain('script');

  // Re-sellado con sal y clave nuevas.
  const destino = await nuevosParametros(pass);
  expect(destino.params.salt).not.toBe(origen.params.salt);

  let nbCreado: NotebookInput | null = null;
  const notasSubidas: NoteInput[] = [];
  const res = await importarVolcadoCifrado(
    {
      archivo,
      notas: vista.notasParaImportar,
      descartadasPrevias: vista.descartadas,
      claveDestino: destino.key,
      cryptoDestino: destino.params,
    },
    {
      createNotebook: async (inNb) => {
        nbCreado = inNb;
        return { id: 'nb-nuevo', ...inNb } as Notebook;
      },
      createNote: async (nbId, inNota) => {
        expect(nbId).toBe('nb-nuevo');
        notasSubidas.push(inNota);
        return { id: 'n-nueva', notebook_id: nbId, ...inNota } as Note;
      },
    },
  );

  expect(res.importadas).toBe(1);
  expect(res.descartadas).toBe(1);
  expect(nbCreado!.encrypted).toBe(true);
  expect(nbCreado!.indexable).toBe(false);
  expect(nbCreado!.visibility).toBe('personal'); // nunca se republica en público al importar
  expect(nbCreado!.crypto).toEqual(destino.params);

  expect(notasSubidas).toHaveLength(1);
  const subida = notasSubidas[0]!;
  expect(subida.cipher_version).toBe(2);
  expect(subida.title).toBe('');
  expect(subida.content).toBe('');
  expect(subida.links).toEqual([]);
  expect(subida.expected_crypto).toEqual(destino.params);
  expect(subida.content_cipher).not.toBe(cipherOk);
  expect(subida.pinned).toBe(true);
  expect(subida.position).toBe(2);
  expect(subida.width).toBe(300);

  // Lo subido se descifra con la clave destino y NO con la clave origen.
  expect(await desempaquetar(claveOrigen!, subida.content_cipher!, false)).toBeNull();
  const reabierta = await desempaquetar(destino.key, subida.content_cipher!, false);
  expect(reabierta?.title).toBe('Plan confidencial');
  expect(reabierta?.content).toContain('<p>Texto</p>');
  expect(reabierta?.data).toEqual({ icon: '🗝️', big: 42 });
});
