/* SPDX-License-Identifier: Apache-2.0 */
/**
 * EL ESPEJO LOCAL DE LA BÓVEDA: lo ya visto no se vuelve a pedir ni a descifrar.
 *
 * Mail tardaba 15 minutos en abrir con la cuenta de auditoría y no abría con un buzón
 * de verdad (v4.0.11): cada operación del buzón recorre el historial entero de la
 * bóveda, y la bóveda lo pedía al servidor página a página y lo descifraba registro a
 * registro CADA VEZ, sin guardar nada. Los registros no cambian nunca y el historial
 * solo crece por arriba: con el espejo, un recorrido cuesta una petición (la cabeza) y
 * solo descifra lo nuevo; y al volver a entrar, lo guardado sale del dispositivo.
 */
import { expect, test } from 'bun:test';
import type { StorageRecord } from '../matrix/storage.js';
import { VaultRecordMirror, type MirrorRawRecord, type MirrorStore } from './record-mirror.js';

const scope = { tenant: 'acme', subject: 'ana', product: 'mail' as const };
const vaultId = '!boveda:sytue-vault';

/** Un registro de ÍNDICE: lo que el catálogo lee del historial. */
function registro(seq: number): StorageRecord {
  return {
    v: 1,
    scope,
    object_id: `obj-${seq}`,
    revision_id: `rev-${seq}`,
    role: 'index',
    payload: btoa(JSON.stringify({ n: seq })),
  };
}

/** Un registro que NO es de índice (un documento, una miniatura), del tamaño que se diga. */
function contenido(seq: number, bytes = 40): StorageRecord {
  return {
    v: 1,
    scope,
    object_id: `obj-${seq}`,
    revision_id: `rev-${seq}`,
    role: 'content',
    payload: btoa(JSON.stringify({ n: seq, relleno: 'c'.repeat(bytes) })),
  };
}

/** El servidor de la bóveda: registros con `seq` creciente, páginas de más nuevo a más viejo. */
function servidor(cuantos: number) {
  const filas: MirrorRawRecord[] = [];
  const publicar = (extra: Partial<Omit<MirrorRawRecord, 'seq'>> = {}): MirrorRawRecord => {
    // El `seq` de la bóveda crece, pero no de uno en uno: la secuencia es compartida.
    const seq = (filas.at(-1)?.seq ?? 0) + 1;
    const fila: MirrorRawRecord = {
      event_id: `$pqe_${seq}`,
      vault_id: vaultId,
      payload: { fragmento: false },
      ...extra,
      seq,
    };
    filas.push(fila);
    return fila;
  };
  for (let i = 0; i < cuantos; i++) publicar();
  const pedidas: Array<string | null> = [];
  const abiertas: number[] = [];
  return {
    filas,
    publicar,
    pedidas,
    abiertas,
    fetchPage: async (cursor: string | null, limit: number) => {
      pedidas.push(cursor);
      const antes = cursor === null ? Infinity : Number(cursor);
      const candidatas = filas.filter((f) => f.seq < antes).reverse();
      const entries = candidatas.slice(0, limit);
      return {
        entries,
        next: candidatas.length > limit ? String(entries.at(-1)!.seq) : null,
      };
    },
    open: async (raw: MirrorRawRecord) => {
      abiertas.push(raw.seq);
      const que = raw.payload as { fragmento?: boolean; contenido?: number };
      if (que.fragmento) return null;
      if (que.contenido !== undefined) return contenido(raw.seq, que.contenido);
      return registro(raw.seq);
    },
  };
}

/** El almacén cifrado del dispositivo, en memoria. */
function almacen(): MirrorStore & { datos: Map<string, Uint8Array> } {
  const datos = new Map<string, Uint8Array>();
  return {
    datos,
    read: async (id) => datos.get(id)?.slice() ?? null,
    write: async (id, value) => {
      datos.set(id, value.slice());
    },
    delete: async (id) => {
      datos.delete(id);
    },
    listIDs: async () => [...datos.keys()].sort(),
  };
}

/** Un recorrido entero, como el del catálogo: de la cabeza al final, de 100 en 100. */
async function recorrer(espejo: VaultRecordMirror, limite = 100): Promise<number[]> {
  const vistos: number[] = [];
  let cursor: string | null = null;
  for (;;) {
    const pagina = await espejo.history(cursor, limite);
    for (const e of pagina.entries) vistos.push(Number(e.record.object_id.slice(4)));
    expect(pagina.scanned).toBeGreaterThanOrEqual(pagina.entries.length);
    if (pagina.next === null) return vistos;
    cursor = pagina.next;
  }
}

test('el segundo recorrido pide solo la cabeza y no vuelve a descifrar nada', async () => {
  const s = servidor(250);
  const espejo = new VaultRecordMirror({ vaultId, scope, fetchPage: s.fetchPage, open: s.open });
  const primero = await recorrer(espejo);
  expect(primero).toHaveLength(250);
  expect(primero[0]).toBe(250);
  expect(primero.at(-1)).toBe(1);
  expect(s.pedidas).toHaveLength(3);
  expect(s.abiertas).toHaveLength(250);

  s.pedidas.length = 0;
  s.abiertas.length = 0;
  expect(await recorrer(espejo)).toEqual(primero);
  expect(s.pedidas).toEqual([null]);
  expect(s.abiertas).toEqual([]);
});

test('lo publicado después entra por arriba: una petición y solo se abre lo nuevo', async () => {
  const s = servidor(120);
  const espejo = new VaultRecordMirror({ vaultId, scope, fetchPage: s.fetchPage, open: s.open });
  await recorrer(espejo);
  s.publicar();
  s.publicar();
  s.pedidas.length = 0;
  s.abiertas.length = 0;
  const despues = await recorrer(espejo);
  expect(despues.slice(0, 3)).toEqual([122, 121, 120]);
  expect(despues).toHaveLength(122);
  expect(s.pedidas).toEqual([null]);
  expect(s.abiertas).toEqual([122, 121]);
});

test('más de una página nueva: se sigue pidiendo hasta enlazar con lo que ya se tenía', async () => {
  const s = servidor(50);
  const espejo = new VaultRecordMirror({ vaultId, scope, fetchPage: s.fetchPage, open: s.open });
  await recorrer(espejo);
  for (let i = 0; i < 230; i++) s.publicar();
  s.pedidas.length = 0;
  s.abiertas.length = 0;
  const despues = await recorrer(espejo);
  expect(despues).toHaveLength(280);
  expect(despues[0]).toBe(280);
  expect(despues.at(-1)).toBe(1);
  // 230 nuevas: tres páginas de 100 hasta ver una ya conocida.
  expect(s.pedidas).toHaveLength(3);
  expect(s.abiertas).toHaveLength(230);
});

test('las páginas que sirve son las del servidor: mismo corte, mismo cursor, mismos saltos', async () => {
  const s = servidor(0);
  for (let i = 0; i < 45; i++) s.publicar(i % 7 === 0 ? { payload: { fragmento: true } } : {});
  const espejo = new VaultRecordMirror({ vaultId, scope, fetchPage: s.fetchPage, open: s.open });
  // Con cada tamaño de página, lo mismo que contestaría el servidor sin espejo.
  for (const limite of [1, 7, 45, 46, 100]) {
    let cursor: string | null = null;
    for (;;) {
      const real = await s.fetchPage(cursor, limite);
      const servida = await espejo.history(cursor, limite);
      expect(servida.scanned).toBe(real.entries.length);
      expect(servida.next).toBe(real.next);
      expect(servida.entries.map((e) => e.reference.event_id)).toEqual(
        real.entries
          .filter((f) => !(f.payload as { fragmento?: boolean }).fragmento)
          .map((f) => f.event_id),
      );
      for (const e of servida.entries) expect(e.reference.room_id).toBe(vaultId);
      if (real.next === null) break;
      cursor = real.next;
    }
  }
});

test('un registro ya visto en el historial se lee sin ir al servidor', async () => {
  const s = servidor(30);
  const espejo = new VaultRecordMirror({ vaultId, scope, fetchPage: s.fetchPage, open: s.open });
  expect(espejo.get('$pqe_12')).toBeUndefined();
  await recorrer(espejo);
  expect(espejo.get('$pqe_12')).toEqual(registro(12));
  // Lo que se entrega es una copia: quien lo reciba no puede cambiar lo guardado.
  espejo.get('$pqe_12')!.object_id = 'otro';
  expect(espejo.get('$pqe_12')!.object_id).toBe('obj-12');
  // Y uno leído suelto del servidor se recuerda para la próxima.
  espejo.remember('$pqe_suelto', registro(999));
  expect(espejo.get('$pqe_suelto')).toEqual(registro(999));
});

test('al volver a entrar, lo guardado en el dispositivo evita pedir y descifrar', async () => {
  const s = servidor(250);
  const store = almacen();
  const uno = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store,
  });
  const primero = await recorrer(uno);
  await uno.flush();
  expect(store.datos.size).toBeGreaterThan(0);
  // Nada de lo guardado va en claro a ningún otro sitio: solo a ese almacén cifrado.

  s.publicar();
  s.pedidas.length = 0;
  s.abiertas.length = 0;
  const dos = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store,
  });
  const segundo = await recorrer(dos);
  expect(segundo).toEqual([251, ...primero]);
  expect(s.pedidas).toEqual([null]);
  expect(s.abiertas).toEqual([251]);
  expect(dos.get('$pqe_7')).toEqual(registro(7));
});

test('un recorrido a medias se retoma donde se quedó, también al volver a entrar', async () => {
  const s = servidor(250);
  const store = almacen();
  const uno = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store,
  });
  // Solo la primera página: el espejo tiene esa y la siguiente (para saber si hay más).
  const cabeza = await uno.history(null, 100);
  expect(cabeza.scanned).toBe(100);
  expect(s.pedidas).toHaveLength(2);
  await uno.flush();

  s.pedidas.length = 0;
  s.abiertas.length = 0;
  const dos = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store,
  });
  expect(await recorrer(dos)).toHaveLength(250);
  // La cabeza (enlaza con lo guardado) y lo que faltaba por abajo; lo ya visto, no.
  expect(s.pedidas).toEqual([null, '51']);
  expect(s.abiertas).toHaveLength(50);
  expect(s.abiertas.every((seq) => seq <= 50)).toBe(true);
});

test('lo guardado que no cuadra con el servidor se tira y se vuelve a leer entero', async () => {
  const s = servidor(120);
  const store = almacen();
  const uno = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store,
  });
  await recorrer(uno);
  await uno.flush();
  // Otro servidor (o la bóveda rehecha con el mismo id): sus registros son otros.
  const otro = servidor(0);
  for (let i = 0; i < 40; i++) otro.publicar({ event_id: `$pqe_otro_${i}` });
  const dos = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: otro.fetchPage,
    open: otro.open,
    store,
  });
  const vistos = await recorrer(dos);
  expect(vistos).toHaveLength(40);
  expect(otro.abiertas).toHaveLength(40);
  expect(dos.get('$pqe_100')).toBeUndefined();
});

test('lo guardado estropeado no rompe la bóveda: se descarta y se lee del servidor', async () => {
  const s = servidor(60);
  const store = almacen();
  const uno = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store,
  });
  await recorrer(uno);
  await uno.flush();
  for (const id of store.datos.keys()) store.datos.set(id, new TextEncoder().encode('{roto'));
  s.pedidas.length = 0;
  s.abiertas.length = 0;
  const dos = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store,
  });
  expect(await recorrer(dos)).toHaveLength(60);
  expect(s.abiertas).toHaveLength(60);
});

test('un almacén que falla al escribir o al leer no impide abrir ni recorrer', async () => {
  const s = servidor(130);
  const roto: MirrorStore = {
    read: async () => {
      throw new Error('sin IndexedDB');
    },
    write: async () => {
      throw new Error('sin espacio');
    },
    delete: async () => {
      throw new Error('sin IndexedDB');
    },
    listIDs: async () => {
      throw new Error('sin IndexedDB');
    },
  };
  const espejo = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store: roto,
  });
  expect(await recorrer(espejo)).toHaveLength(130);
  await espejo.flush();
  s.pedidas.length = 0;
  expect(await recorrer(espejo)).toHaveLength(130);
  expect(s.pedidas).toEqual([null]);
});

test('un registro que no se puede abrir corta el recorrido y no se guarda a medias', async () => {
  const s = servidor(150);
  let falla = true;
  const espejo = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: async (raw) => {
      if (falla && raw.seq === 120) throw new Error('unverified');
      return s.open(raw);
    },
  });
  await expect(recorrer(espejo)).rejects.toThrow('unverified');
  // Nada de esa página quedó dado por bueno: al arreglarse, se lee entera otra vez.
  expect(espejo.get('$pqe_150')).toBeUndefined();
  falla = false;
  expect(await recorrer(espejo)).toHaveLength(150);
});

test('una página se abre de varios en varios, sin pasarse, y se entrega en orden', async () => {
  const s = servidor(150);
  let enCurso = 0;
  let maximo = 0;
  const empezados: number[] = [];
  const espejo = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: async (raw) => {
      empezados.push(raw.seq);
      enCurso++;
      maximo = Math.max(maximo, enCurso);
      // Lo que tarda la vuelta del worker: unos antes que otros.
      await new Promise((r) => setTimeout(r, raw.seq % 3));
      enCurso--;
      return s.open(raw);
    },
  });
  const vistos = await recorrer(espejo);
  expect(vistos).toEqual(Array.from({ length: 150 }, (_, i) => 150 - i));
  // De uno en uno, una página de 100 costaba ~1,1 s en el navegador (v4.0.17).
  expect(maximo).toBeGreaterThan(1);
  expect(maximo).toBeLessThanOrEqual(8);
  // Se empiezan en el orden de la página.
  expect(empezados).toEqual(Array.from({ length: 150 }, (_, i) => 150 - i));
});

test('si un registro no abre, no se empieza ninguno más y se espera a los que iban', async () => {
  const s = servidor(100);
  let enCurso = 0;
  let empezadosTrasElFallo = 0;
  let fallado = false;
  const espejo = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: async (raw) => {
      if (fallado) empezadosTrasElFallo++;
      enCurso++;
      try {
        await new Promise((r) => setTimeout(r, 1));
        if (raw.seq === 90) {
          fallado = true;
          throw new Error('unverified');
        }
        return s.open(raw);
      } finally {
        enCurso--;
      }
    },
  });
  await expect(espejo.history(null, 100)).rejects.toThrow('unverified');
  // Al rechazar, no queda ninguno abriéndose por detrás.
  expect(enCurso).toBe(0);
  expect(empezadosTrasElFallo).toBe(0);
  expect(espejo.get('$pqe_100')).toBeUndefined();
});

test('una página del servidor que no va de más nuevo a más viejo se rechaza', async () => {
  const s = servidor(10);
  const espejo = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: async (cursor, limit) => {
      const pagina = await s.fetchPage(cursor, limit);
      return { ...pagina, entries: [...pagina.entries].reverse() };
    },
    open: s.open,
  });
  await expect(espejo.history(null, 100)).rejects.toThrow();
});

test('dos recorridos a la vez no piden la misma página dos veces', async () => {
  const s = servidor(250);
  const espejo = new VaultRecordMirror({ vaultId, scope, fetchPage: s.fetchPage, open: s.open });
  const [a, b] = await Promise.all([recorrer(espejo), recorrer(espejo)]);
  expect(a).toHaveLength(250);
  expect(b).toEqual(a);
  // Tres páginas la primera vez; el otro recorrido solo refresca la cabeza.
  expect(s.pedidas.filter((c) => c !== null)).toHaveLength(2);
  expect(s.abiertas).toHaveLength(250);
});

test('durante una importación, lo que entra de uno en uno se guarda junto', async () => {
  const s = servidor(10);
  const store = almacen();
  let escrituras = 0;
  const contado: MirrorStore = {
    ...store,
    write: async (id, value) => {
      escrituras++;
      await store.write(id, value);
    },
  };
  const uno = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store: contado,
  });
  await recorrer(uno);
  escrituras = 0;
  // Cada publicación va seguida de un recorrido que trae un registro nuevo.
  for (let i = 0; i < 300; i++) {
    s.publicar();
    await uno.history(null, 100);
  }
  await uno.flush();
  // Un trozo y el índice por cada 64, no por cada registro.
  expect(escrituras).toBeLessThanOrEqual(12);

  // Y nada se pierde: otro que entra lo tiene todo sin descifrar nada.
  s.pedidas.length = 0;
  s.abiertas.length = 0;
  const dos = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store,
  });
  expect(await recorrer(dos)).toHaveLength(310);
  expect(s.abiertas).toEqual([]);
});

test('lo pendiente que no llegó a guardarse se vuelve a pedir, sin huecos', async () => {
  const s = servidor(120);
  const store = almacen();
  const uno = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store,
  });
  await recorrer(uno);
  s.publicar();
  await uno.history(null, 100);
  // Se cierra la pestaña sin guardar lo último: no hay `flush`.
  s.abiertas.length = 0;
  const dos = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store,
  });
  const vistos = await recorrer(dos);
  expect(vistos).toHaveLength(121);
  expect(vistos[0]).toBe(121);
  expect(s.abiertas).toEqual([121]);
});

test('lo que este equipo acaba de publicar y releer no se descifra otra vez al recorrer', async () => {
  const s = servidor(20);
  const espejo = new VaultRecordMirror({ vaultId, scope, fetchPage: s.fetchPage, open: s.open });
  await recorrer(espejo);
  // Publicar es escribir y releer del servidor: el registro releído se apunta suelto.
  const nueva = s.publicar();
  espejo.remember(nueva.event_id, registro(nueva.seq));
  s.abiertas.length = 0;
  const vistos = await recorrer(espejo);
  expect(vistos[0]).toBe(21);
  expect(s.abiertas).toEqual([]);
});

// EL ESPEJO NO ES UNA COPIA DE LA BÓVEDA. La primera versión guardaba todos los
// registros —contenidos, manifiestos, miniaturas— en memoria y en el equipo, y el
// catálogo solo lee del historial los de índice: la memoria crecía con la bóveda
// entera (el gemelo nativo cerraba Drive en iOS, v4.0.12). Vistas en rojo guardándolo
// todo.

test('el recorrido entrega solo los índices; lo demás cuenta como recorrido', async () => {
  const s = servidor(0);
  for (let i = 0; i < 60; i++) s.publicar(i % 3 === 0 ? {} : { payload: { contenido: 40 } });
  const espejo = new VaultRecordMirror({ vaultId, scope, fetchPage: s.fetchPage, open: s.open });
  let entregados = 0;
  let recorridos = 0;
  let cursor: string | null = null;
  for (;;) {
    const pagina = await espejo.history(cursor, 25);
    recorridos += pagina.scanned;
    for (const e of pagina.entries) expect(e.record.role).toBe('index');
    entregados += pagina.entries.length;
    if (pagina.next === null) break;
    cursor = pagina.next;
  }
  expect(entregados).toBe(20);
  expect(recorridos).toBe(60);
});

test('lo grande que no es índice no se queda en memoria ni en el equipo, y no se abre otra vez', async () => {
  const s = servidor(0);
  // 30 índices y 30 «miniaturas» de 30 KiB.
  for (let i = 0; i < 60; i++) s.publicar(i % 2 === 0 ? {} : { payload: { contenido: 30_000 } });
  const disco = almacen();
  const espejo = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store: disco,
  });
  expect(await recorrer(espejo)).toHaveLength(30);
  await espejo.flush();
  // La miniatura no está: se pide al servidor cuando haga falta.
  expect(espejo.get('$pqe_2')).toBeUndefined();
  expect(espejo.get('$pqe_1')).toEqual(registro(1));
  const guardado = [...disco.datos.values()].reduce((n, v) => n + v.byteLength, 0);
  expect(guardado).toBeLessThan(30_000);
  // Y al recorrer otra vez no se abre de nuevo, aunque no se guardara.
  s.abiertas.length = 0;
  s.pedidas.length = 0;
  expect(await recorrer(espejo)).toHaveLength(30);
  expect(s.abiertas).toHaveLength(0);
  expect(s.pedidas).toEqual([null]);
});

test('lo pequeño que no es índice sí se lee sin red, también al volver a entrar', async () => {
  const s = servidor(0);
  for (let i = 0; i < 40; i++) s.publicar(i % 2 === 0 ? {} : { payload: { contenido: 200 } });
  const disco = almacen();
  const uno = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store: disco,
  });
  expect(await recorrer(uno)).toHaveLength(20);
  expect(uno.get('$pqe_2')).toEqual(contenido(2, 200));
  await uno.flush();
  s.abiertas.length = 0;
  const dos = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store: disco,
  });
  expect(await recorrer(dos)).toHaveLength(20);
  expect(s.abiertas).toHaveLength(0);
  expect(dos.get('$pqe_2')).toEqual(contenido(2, 200));
});

test('lo que guardó la primera versión se limpia al cargar: lo grande sale del equipo', async () => {
  const s = servidor(0);
  for (let i = 0; i < 20; i++) s.publicar(i % 2 === 0 ? {} : { payload: { contenido: 30_000 } });
  // Como lo dejaba la primera versión: un trozo con TODOS los registros dentro.
  const disco = almacen();
  const codifica = new TextEncoder();
  const entradas = [...s.filas]
    .reverse()
    .map((f) => [
      f.seq,
      f.event_id,
      (f.payload as { contenido?: number }).contenido !== undefined
        ? contenido(f.seq, 30_000)
        : registro(f.seq),
    ]);
  await disco.write('c/viejo', codifica.encode(JSON.stringify({ v: 1, e: entradas })));
  await disco.write(
    'meta',
    codifica.encode(JSON.stringify({ v: 1, complete: true, chunks: ['c/viejo'] })),
  );
  expect([...disco.datos.values()].reduce((n, v) => n + v.byteLength, 0)).toBeGreaterThan(300_000);
  const espejo = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store: disco,
  });
  expect(await recorrer(espejo)).toHaveLength(10);
  expect(s.abiertas).toHaveLength(0);
  expect(espejo.get('$pqe_2')).toBeUndefined();
  await espejo.flush();
  expect(disco.datos.has('c/viejo')).toBe(false);
  expect([...disco.datos.values()].reduce((n, v) => n + v.byteLength, 0)).toBeLessThan(30_000);
});

test('lo leído suelto se recuerda con tope de bytes: sale lo más antiguo', () => {
  const s = servidor(0);
  const espejo = new VaultRecordMirror({ vaultId, scope, fetchPage: s.fetchPage, open: s.open });
  // 400 «miniaturas» de 30 KiB son 16 MiB en base64: no caben en 8.
  for (let i = 1; i <= 400; i++) espejo.remember(`$suelto_${i}`, contenido(i, 30_000));
  expect(espejo.get('$suelto_400')).toEqual(contenido(400, 30_000));
  expect(espejo.get('$suelto_1')).toBeUndefined();
  let retenido = 0;
  for (let i = 1; i <= 400; i++) retenido += espejo.get(`$suelto_${i}`)?.payload.length ?? 0;
  // El número va escrito aquí: subir el tope tiene que fallar en esta prueba.
  expect(retenido).toBeLessThanOrEqual(8 << 20);
});

test('si otro equipo elimina lo último que se escribió, no se lee la bóveda entera otra vez', async () => {
  const s = servidor(250);
  const guardado = almacen();
  const espejo = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store: guardado,
  });
  s.publicar({ payload: { contenido: 10 } });
  const primero = await recorrer(espejo);
  expect(espejo.get('$pqe_251')).toBeDefined();
  // El último registro (contenido) ya no está, y encima hay uno de índice nuevo. El `seq`
  // no se repite nunca.
  s.filas.pop();
  s.filas.push({ event_id: '$pqe_252', vault_id: vaultId, seq: 252, payload: {} });
  s.pedidas.length = 0;
  s.abiertas.length = 0;
  expect(await recorrer(espejo)).toEqual([252, ...primero]);
  expect(s.pedidas).toEqual([null]);
  expect(s.abiertas).toEqual([252]);
  expect(espejo.get('$pqe_251')).toBeUndefined();
  espejo.close();

  // En el equipo tampoco queda, y lo guardado sigue valiendo.
  await espejo.flush();
  const otro = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store: guardado,
  });
  s.abiertas.length = 0;
  expect(await recorrer(otro)).toHaveLength(251);
  expect(s.abiertas).toEqual([]);
  expect(otro.get('$pqe_251')).toBeUndefined();
  otro.close();
});

test('eliminar no olvida nunca un registro de índice', async () => {
  const s = servidor(3);
  s.publicar({ payload: { contenido: 10 } });
  const espejo = new VaultRecordMirror({ vaultId, scope, fetchPage: s.fetchPage, open: s.open });
  await recorrer(espejo);
  expect(await espejo.onlyContent(['$pqe_4'])).toBe(true);
  expect(await espejo.onlyContent(['$pqe_4', '$pqe_2'])).toBe(false);
  expect(await espejo.onlyContent(['$pqe_4', '$pqe_99'])).toBe(false);
  await espejo.erase(['$pqe_2', '$pqe_4']);
  expect(espejo.get('$pqe_4')).toBeUndefined();
  expect(espejo.get('$pqe_2')).toBeDefined();
  // Sigue siendo un registro visto, y sigue sin ser de índice.
  expect(await espejo.onlyContent(['$pqe_4'])).toBe(true);
  espejo.close();
});

test('otra pestaña que no sabía lo eliminado no estropea lo guardado en el dispositivo', async () => {
  const s = servidor(150);
  const guardado = almacen();
  const abrir = () =>
    new VaultRecordMirror({
      vaultId,
      scope,
      fetchPage: s.fetchPage,
      open: s.open,
      store: guardado,
    });
  const una = abrir();
  await recorrer(una);
  await una.flush();
  const otra = abrir();
  await recorrer(otra);
  s.publicar({ payload: { contenido: 10 } });
  await recorrer(una);
  await recorrer(otra);
  s.filas.pop();
  await una.erase(['$pqe_151']);
  await Bun.sleep(20);
  // La otra sigue trabajando con lo suyo en memoria, y no vuelve a escribir en el equipo.
  s.filas.push({ event_id: '$pqe_152', vault_id: vaultId, seq: 152, payload: {} });
  expect(otra.get('$pqe_151')).toBeUndefined();
  expect(await recorrer(otra)).toHaveLength(151);
  await otra.flush();
  otra.close();
  una.close();

  const nueva = abrir();
  s.abiertas.length = 0;
  expect(await recorrer(nueva)).toHaveLength(151);
  expect(s.abiertas).toEqual([152]);
  nueva.close();
});

/* LA APERTURA ADELANTADA (`warm`, ADR 0105): lo del dispositivo y la cabeza, a la vez. */

function espejoGuardado(s: ReturnType<typeof servidor>, store: MirrorStore): VaultRecordMirror {
  return new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store,
  });
}

test('adelantar la apertura pide la cabeza una vez, y el primer recorrido no la repite', async () => {
  const s = servidor(150);
  const guardado = almacen();
  const antes = espejoGuardado(s, guardado);
  await recorrer(antes);
  await antes.flush();
  antes.close();

  const espejo = espejoGuardado(s, guardado);
  s.pedidas.length = 0;
  s.abiertas.length = 0;
  espejo.warm();
  // Sin esperar a nadie: la petición ya ha salido.
  expect(s.pedidas).toEqual([null]);
  expect(await recorrer(espejo)).toHaveLength(150);
  expect(s.pedidas).toEqual([null]);
  expect(s.abiertas).toEqual([]);
  // La cabeza adelantada vale una vez: el siguiente recorrido vuelve a preguntar.
  s.publicar();
  expect((await recorrer(espejo))[0]).toBe(151);
  expect(s.pedidas).toEqual([null, null]);
  espejo.close();
});

test('lo que se publica después de adelantar la cabeza no se pierde de vista', async () => {
  const s = servidor(20);
  const espejo = espejoGuardado(s, almacen());
  espejo.warm();
  await Bun.sleep(1);
  s.publicar();
  espejo.dropWarm(); // Lo hace la bóveda antes de cada publicación.
  expect((await recorrer(espejo))[0]).toBe(21);
  espejo.close();
});

test('si la cabeza adelantada falla, el recorrido pregunta otra vez', async () => {
  const s = servidor(20);
  let fallos = 1;
  const espejo = new VaultRecordMirror({
    vaultId,
    scope,
    open: s.open,
    fetchPage: (cursor, limit) =>
      fallos-- > 0 ? Promise.reject(new Error('red')) : s.fetchPage(cursor, limit),
  });
  espejo.warm();
  expect(await recorrer(espejo)).toHaveLength(20);
  espejo.close();
});

test('con serverHead coincidente en versión y cabeza el espejo restaurado no hace red y usa readMany', async () => {
  const s = servidor(150);
  const disco = almacen();
  let batchCalls = 0;
  const batchedStore: MirrorStore = {
    ...disco,
    readMany: async (ids) => {
      batchCalls++;
      return Promise.all(ids.map((id) => disco.read(id)));
    },
  };
  const uno = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store: batchedStore,
    serverHead: { version: 150, headSeq: 150, headEventId: '$pqe_150' },
  });
  expect(await recorrer(uno)).toHaveLength(150);
  await uno.flush();
  uno.close();

  s.pedidas.length = 0;
  s.abiertas.length = 0;
  batchCalls = 0;
  const dos = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: s.fetchPage,
    open: s.open,
    store: batchedStore,
    serverHead: { version: 150, headSeq: 150, headEventId: '$pqe_150' },
  });
  dos.warm();
  expect(await recorrer(dos)).toHaveLength(150);
  expect(batchCalls).toBe(1);
  expect(s.pedidas).toEqual([]);
  expect(s.abiertas).toEqual([]);
  dos.close();

  // Con delta nuevo, pide solo desde minSeq = 150 y si el ancla se borró cae al recorrido normal.
  s.publicar();
  const minSeqs: Array<number | undefined> = [];
  const tres = new VaultRecordMirror({
    vaultId,
    scope,
    fetchPage: async (cursor, limit, minSeq) => {
      minSeqs.push(minSeq);
      const antes = cursor === null ? Infinity : Number(cursor);
      const candidatas = s.filas
        .filter((f) => f.seq < antes && (minSeq === undefined || f.seq >= minSeq))
        .reverse();
      const entries = candidatas.slice(0, limit);
      return {
        entries,
        next: candidatas.length > limit ? String(entries.at(-1)!.seq) : null,
      };
    },
    open: s.open,
    store: batchedStore,
    serverHead: { version: 151, headSeq: 151, headEventId: '$pqe_151' },
  });
  expect((await recorrer(tres))[0]).toBe(151);
  expect(minSeqs).toEqual([150]);
  tres.close();
});
