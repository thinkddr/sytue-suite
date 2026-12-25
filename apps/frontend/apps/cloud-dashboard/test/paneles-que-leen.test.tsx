/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los paneles que leen: carpetas, registros, SQL, despliegues, variables y analítica. Lo que
 * importa es qué dicen cuando el servicio contesta que no, y qué no dejan salir.
 */
import { afterEach, describe, expect, test } from 'bun:test';
import {
  bffFalso,
  boton,
  campo,
  desmontar,
  enviar,
  hasta,
  montar,
  no,
  poner,
  texto,
} from './montaje.js';
import { appT } from '../src/i18n/index.js';
import type { DbTable, Deployment, EnvVar } from '../src/lib/types.js';

const { default: StoragePanel } = await import('../src/components/StoragePanel.js');
const { default: LogsPanel } = await import('../src/components/LogsPanel.js');
const { default: SqlEditor } = await import('../src/components/db/SqlEditor.js');
const { default: DbStudio } = await import('../src/components/db/DbStudio.js');
const { default: ApiPanel } = await import('../src/components/db/ApiPanel.js');
const { default: DeploymentsPanel } = await import('../src/components/DeploymentsPanel.js');
const { default: EnvPanel } = await import('../src/components/EnvPanel.js');
const { default: AnalyticsPanel } = await import('../src/components/AnalyticsPanel.js');
const { default: MembersPanel } = await import('../src/components/MembersPanel.js');
const { default: AuditPanel } = await import('../src/components/AuditPanel.js');
const { default: InvoiceLinesTable } = await import('../src/components/InvoiceLinesTable.js');
const { ToastProvider } = await import('@sytue/ui');

const urlReal = URL.createObjectURL;
afterEach(async () => {
  await desmontar();
  localStorage.clear();
  URL.createObjectURL = urlReal;
});
const t = appT('en');
const base = { project: 'web', live: true, locale: 'en' } as const;

/** Guarda lo que se descargaría en vez de bajarlo. */
function descargas(): Promise<string>[] {
  const bajados: Promise<string>[] = [];
  URL.createObjectURL = (b: Blob) => {
    bajados.push(b.text());
    return 'blob:prueba';
  };
  return bajados;
}

describe('almacenamiento', () => {
  const o = (key: string) => ({ key, size: '1 kB', modified: '' });
  const panel = (extra: Partial<Parameters<typeof StoragePanel>[0]> = {}) => (
    <StoragePanel
      {...base}
      storage={{
        bucket: 'web-assets',
        endpoint: 'https://s3',
        region: 'fr-par',
        objects: [o('fotos/'), o('a.txt')],
      }}
      {...extra}
    />
  );
  const elegir = (...files: File[]) => {
    const input = campo('#storage-file');
    Object.defineProperty(input, 'files', { value: files, configurable: true });
    input.dispatchEvent(new Event('change', { bubbles: true }));
  };

  test('entra en una carpeta y vuelve sin pedirla dos veces', async () => {
    const llamadas = bffFalso(() => ({ objects: [o('fotos/playa.jpg')] }));
    montar(panel());
    boton('Open fotos').click();
    await hasta(() => texto().includes('playa.jpg'));
    expect(llamadas[0]?.ruta).toBe('/api/storage?project=web&prefix=fotos%2F');
    boton('web-assets').click();
    await hasta(() => texto().includes('a.txt'));
    boton('Open fotos').click();
    await hasta(() => texto().includes('playa.jpg'));
    expect(llamadas).toHaveLength(1);
  });

  test('si la carpeta no se puede leer lo dice y se queda donde estaba', async () => {
    bffFalso(() => no(500, 'internal'));
    montar(panel());
    boton('Open fotos').click();
    await hasta(() => document.querySelector('[role="alert"]') !== null);
    expect(texto()).toContain('a.txt');
    expect(texto()).not.toContain('This folder is empty');
  });

  test('con el servicio en error no se afirma que el bucket esté vacío', () => {
    montar(panel({ error: { status: 403, code: 'forbidden' } }));
    expect(texto()).not.toContain(t('storage.empty.title'));
  });

  test('sustituir pide permiso, también en una carpeta que no se había abierto', async () => {
    const llamadas = bffFalso(() => ({ objects: [o('docs/a.txt')] }));
    montar(panel());
    await poner('#storage-prefix', 'docs');
    elegir(new File(['x'], 'a.txt'));
    await hasta(() => texto().includes('will be replaced: a.txt'));
    boton('Cancel').click();
    await hasta(() => !texto().includes('will be replaced'));
    // Solo se miró la carpeta: no se subió nada.
    expect(llamadas.map((l) => l.cuerpo)).toEqual([null]);
  });

  test('sin poder mirar lo que hay no se sube a ciegas', async () => {
    const llamadas = bffFalso(() => no(503, 'unavailable'));
    montar(panel());
    await poner('#storage-prefix', 'docs');
    elegir(new File(['x'], 'a.txt'));
    await hasta(() => texto().includes('Not uploaded'));
    expect(llamadas.map((l) => l.cuerpo)).toEqual([null]);
  });

  test('en una carpeta que no cabe entera se busca, y se avisa igual al sustituir', async () => {
    const llamadas = bffFalso((l) => ({
      objects: l.ruta.endsWith('prefix=zeta.txt') || l.ruta.endsWith('=ze') ? [o('zeta.txt')] : [],
    }));
    const { storage } = panel().props;
    montar(panel({ storage: { ...storage, truncated: true } }));
    expect(texto()).toContain('There are more than 2');
    await poner('input[type="search"]', 'ze');
    await hasta(() => texto().includes('zeta.txt'));
    await desmontar();

    bffFalso((l) => {
      llamadas.push(l);
      return { objects: l.ruta.endsWith('prefix=zeta.txt') ? [o('zeta.txt')] : [] };
    });
    montar(panel({ storage: { ...storage, truncated: true } }));
    elegir(new File(['x'], 'zeta.txt'));
    await hasta(() => texto().includes('will be replaced: zeta.txt'));
    expect(llamadas.every((l) => l.cuerpo === null)).toBe(true);
  });

  test('de varios, dice cuáles no se subieron y deja repetir solo los que tiene sentido', async () => {
    let falla = true;
    const llamadas = bffFalso((l) => {
      const f = (l.cuerpo as FormData).get('file') as File;
      if (f.name === 'mal.txt' && falla) return no(502, 'backend_error');
      return { ok: true, live: true, key: f.name };
    });
    montar(panel());
    const enorme = new File(['x'], 'enorme.bin');
    Object.defineProperty(enorme, 'size', { value: 26 * 1024 * 1024 });
    elegir(new File(['x'], 'bien.txt'), new File(['x'], 'mal.txt'), enorme);
    await hasta(() => texto().includes('Not uploaded'));
    expect(llamadas).toHaveLength(2);
    expect(boton('Download bien.txt')).toBeDefined();
    const lista = [...document.querySelectorAll('li')].map((x) => x.textContent ?? '');
    expect(lista.some((x) => x.startsWith('mal.txt'))).toBe(true);
    expect(lista.some((x) => x.startsWith('enorme.bin') && x.includes('25 MB'))).toBe(true);
    falla = false;
    boton('Try again').click();
    await hasta(() => !texto().includes('Not uploaded'));
    expect(llamadas).toHaveLength(3);
  });
});

describe('un servicio del que hay como mucho uno', () => {
  const bucket = (status: 'provisioning' | 'running') =>
    ({ id: 's1', kind: 'storage', name: 'Sytue Storage', status }) as const;

  test('sin almacenamiento se ofrece crearlo, y no se enseñan credenciales de nadie', async () => {
    const llamadas = bffFalso(() => ({ ok: true, live: false }));
    montar(<StoragePanel {...base} />);
    expect(texto()).toContain(t('storage.provision.title'));
    expect(texto()).not.toContain('SCW');
    expect(texto()).not.toContain(t('storage.upload.many'));
    boton(t('storage.provision.cta')).click();
    await hasta(() => llamadas.length === 1);
    expect(llamadas[0]).toMatchObject({
      ruta: '/api/services/create',
      cuerpo: { project: 'web', kind: 'storage' },
    });
  });

  test('si no se pudo mirar qué hay, no se ofrece crear otro', () => {
    montar(<StoragePanel {...base} live={false} error={{ status: 403, code: 'forbidden' }} />);
    expect(texto()).not.toContain(t('storage.provision.cta'));
    expect(document.querySelector('[role="alert"]')).not.toBeNull();
  });

  test('mientras arranca lo dice, y se puede retirar escribiendo su nombre', async () => {
    const llamadas = bffFalso(() => ({ ok: true, live: false }));
    montar(<StoragePanel {...base} service={bucket('provisioning')} />);
    expect(texto()).toContain(t('service.status.provisioning'));
    boton(t('common.delete')).click();
    await hasta(() => texto().includes(t('storage.drop.confirm.body')));
    const retirar = () => boton(t('danger.confirm.action'));
    expect(retirar().disabled).toBe(true);
    await poner('#baja-storage', 'Sytue Storage');
    retirar().click();
    await hasta(() => llamadas.some((l) => l.ruta === '/api/services/delete'));
    expect(llamadas.find((l) => l.ruta === '/api/services/delete')?.cuerpo).toEqual({
      service: 's1',
    });
  });

  test('sin base de datos no hay tablas ni direcciones inventadas', () => {
    montar(
      <DbStudio {...base} dueno={{ sujeto: 'a', proyecto: 'web' }} tables={[]} rowsByTable={{}} />,
    );
    expect(texto()).toContain(t('db.provision.title'));
    expect(texto()).not.toContain('tienda-acme');
  });

  test('una base recién hecha dice que no tiene tablas; si no se pudo mirar, no', async () => {
    const service = { id: 'p1', kind: 'postgres', name: 'db', status: 'running' } as const;
    const api = { restUrl: '', connectionString: '' };
    const comun = { ...base, dueno: { sujeto: 'a', proyecto: 'web' }, service, api };
    montar(<DbStudio {...comun} tables={[]} rowsByTable={{}} />);
    expect(texto()).toContain(t('db.noTables.title'));
    await desmontar();
    montar(<DbStudio {...comun} error={{ status: 500, code: 'internal' }} rowsByTable={{}} />);
    expect(texto()).not.toContain(t('db.noTables.title'));
    expect(texto()).toContain(t('db.rowsFail.title'));
  });
});

describe('registros', () => {
  const linea = (message: string) =>
    ({ ts: '2026-12-01T10:00:00Z', level: 'info', source: 'runtime', message }) as const;
  const panel = <LogsPanel {...base} logs={[linea('reciente')]} nextCursor="c1" usage={[]} />;

  test('cargar anteriores sigue por el cursor y desaparece cuando no hay más', async () => {
    const llamadas = bffFalso(() => ({ live: true, logs: [linea('antigua')] }));
    montar(panel);
    boton('Load earlier lines').click();
    await hasta(() => !texto().includes('Load earlier lines'));
    expect(llamadas[0]?.ruta).toContain('cursor=c1');
  });

  test('si falla, lo ya cargado sigue ahí y se puede repetir', async () => {
    bffFalso(() => no(500, 'internal'));
    montar(panel);
    boton('Load earlier lines').click();
    await hasta(() => document.querySelector('[role="alert"]') !== null);
    expect(boton('Load earlier lines').disabled).toBe(false);
  });

  test('un rango al revés no se pide', async () => {
    const llamadas = bffFalso(() => ({ live: true, logs: [] }));
    montar(panel);
    const [desde, hastaCampo] = [
      ...document.querySelectorAll<HTMLInputElement>('input[type="datetime-local"]'),
    ];
    desde!.id = 'desde';
    hastaCampo!.id = 'hasta';
    await poner('#desde', '2026-12-02T10:00');
    await poner('#hasta', '2026-12-01T10:00');
    await hasta(() => texto().includes('The end must be later than the start.'));
    await new Promise((r) => setTimeout(r, 350));
    // La primera fecha sola sí es un filtro; el rango imposible, no.
    expect(llamadas.filter((l) => l.ruta.includes('until='))).toEqual([]);
  });

  const flujo = (...lineas: string[]) =>
    new Response(lineas.map((l) => `data: ${l}\n\n`).join(''), {
      headers: { 'content-type': 'text/event-stream' },
    });
  const enVivo = (
    <LogsPanel {...base} logs={[]} usage={[]} deployment={{ id: 'd1', label: 'abc1234' }} />
  );
  const abrirEnVivo = () =>
    [...document.querySelectorAll<HTMLElement>('[role="tab"]')]
      .find((x) => x.textContent?.includes(t('logs.tab.live')))!
      .click();

  test('si el flujo se corta vuelve solo, sin repetir lo que ya estaba', async () => {
    let n = 0;
    const llamadas = bffFalso(() =>
      n++ === 0 ? flujo('uno', 'dos') : flujo('uno', 'dos', 'tres', 'dos'),
    );
    montar(enVivo);
    abrirEnVivo();
    await hasta(() => texto().includes(t('logs.linesReceived', { count: 2 })));
    // Nadie ha pulsado «Reconectar».
    await hasta(() => llamadas.length === 2, 4000);
    await hasta(() => texto().includes(t('logs.linesReceived', { count: 4 })));
  });

  test('sin permiso no insiste', async () => {
    const llamadas = bffFalso(() => no(403));
    montar(enVivo);
    abrirEnVivo();
    await hasta(() => texto().includes(t('logs.live.forbidden')));
    await new Promise((r) => setTimeout(r, 2300));
    expect(llamadas).toHaveLength(1);
  });
});

describe('SQL', () => {
  const dueno = { sujeto: 'ana', proyecto: 'P1' };
  const editor = <SqlEditor project="web" dueno={dueno} t={t} />;
  const resultado = {
    columns: ['email'],
    rows: [{ email: '=cmd()' }],
    rowCount: 1,
    elapsedMs: 3,
    live: true,
  };

  test('explicar manda la consulta tal cual y enseña el plan sin decir que se ejecutó', async () => {
    const llamadas = bffFalso(() => ({
      columns: ['QUERY PLAN'],
      rows: [{ 'QUERY PLAN': 'Seq Scan on pedidos' }],
      rowCount: 1,
      elapsedMs: 1,
    }));
    montar(editor);
    await poner('textarea', 'delete from pedidos');
    boton('Explain').click();
    await hasta(() => texto().includes('Seq Scan on pedidos'));
    expect(llamadas).toEqual([
      { ruta: '/api/db/explain', cuerpo: { project: 'web', sql: 'delete from pedidos' } },
    ]);
    expect(texto()).toContain('the query was not run');
    // Explicar no es ejecutar: no entra en el historial.
    expect(localStorage.length).toBe(0);
  });

  test('cada «no» al explicar se cuenta por lo que es', async () => {
    for (const [status, dice] of [
      [400, 'Only one statement can be explained'],
      [404, 'not available right now'],
      [503, 'not available right now'],
    ] as const) {
      bffFalso(() => no(status, 'x'));
      montar(editor);
      boton('Explain').click();
      await hasta(() => texto().includes(dice));
      await desmontar();
    }
  });

  test('ejecutar guarda la consulta y nunca las filas; el CSV sale neutralizado', async () => {
    bffFalso(() => resultado);
    const bajados = descargas();
    montar(editor);
    await poner('textarea', 'select email from u');
    boton('Run').click();
    await hasta(() => texto().includes('=cmd()'));
    const guardado = JSON.stringify({ ...localStorage });
    expect(guardado).toContain('select email from u');
    expect(guardado).not.toContain('=cmd()');
    boton('Download CSV').click();
    expect(await bajados[0]).toBe("email\r\n'=cmd()\r\n");
  });

  test('dos filas que empiezan igual no se mezclan, y dice que hay más', async () => {
    let r: Record<string, unknown> = {
      ...resultado,
      columns: ['a', 'b'],
      rows: [
        { a: 'x', b: 'uno' },
        { a: 'x', b: 'dos' },
      ],
      truncated: true,
    };
    bffFalso(() => r);
    montar(editor);
    boton('Run').click();
    await hasta(() => texto().includes('dos'));
    expect(texto()).toContain('There are more rows');
    r = { ...r, truncated: false, rows: [{ a: 'x', b: 'tres' }] };
    boton('Run').click();
    await hasta(() => texto().includes('tres'));
    expect(texto()).not.toContain('dos');
    r = { ...r, error: 'canceling statement', timedOut: true };
    boton('Run').click();
    await hasta(() => texto().includes('The query took too long'));
  });

  test('un 403 no enseña filas ni deja descargar', async () => {
    bffFalso(() => no(403));
    montar(editor);
    boton('Run').click();
    await hasta(() => texto().includes(t('db.sql.fail')));
    expect(() => boton('Download CSV')).toThrow();
  });

  test('guardar con nombre, usar y vaciar', async () => {
    montar(editor);
    await poner('textarea', 'select 42');
    boton('My queries').click();
    await hasta(() => document.querySelector('#consulta-nombre') !== null);
    await poner('#consulta-nombre', 'la buena');
    enviar('#consulta-nombre');
    await hasta(() => texto().includes('la buena'));
    boton('Clear all').click();
    await hasta(() => texto().includes('Yes, delete the history'));
    // Un segundo paso: con uno solo se perdían de un clic.
    expect(localStorage.length).toBe(1);
    boton('Yes, delete the history and saved queries').click();
    await hasta(() => texto().includes('No queries yet'));
    expect(localStorage.length).toBe(0);
  });

  test('los tipos se copian o se descargan', async () => {
    const bajados = descargas();
    const tabla: DbTable = {
      schema: 'public',
      name: 'pedidos',
      rowCount: 0,
      apiExposed: true,
      columns: [{ name: 'id', type: 'bigint', nullable: false, isPrimaryKey: true }],
    };
    const api = { restUrl: '', connectionString: '' };
    montar(
      <ToastProvider>
        <ApiPanel project="web" api={api} tables={[tabla]} t={t} />
      </ToastProvider>,
    );
    const tarjeta = [...document.querySelectorAll('button')].filter(
      (b) => b.textContent?.trim() === t('logs.download'),
    );
    tarjeta[0]!.click();
    expect(await bajados[0]).toContain('id: number;');

    // El ejemplo es el que contesta: sin una clave que no existe y con lo que hay que
    // publicar antes. Y una dirección de dentro del clúster se dice que lo es.
    expect(texto()).toContain('GRANT SELECT ON "pedidos" TO web_anon');
    expect(texto()).not.toContain('apikey');
    expect(texto()).not.toContain(t('db.api.internalNote'));
    await desmontar();
    const interna = {
      ...api,
      restUrl: 'http://svc-1-postgrest.tenant-acme.svc.cluster.local:3000',
    };
    montar(<ApiPanel project="web" api={interna} tables={[]} t={t} />);
    expect(texto()).toContain(t('db.api.internalNote'));
  });
});

describe('abrir la API de la base a Internet', () => {
  const tabla = (name: string, publicAccess?: 'read' | 'write'): DbTable => ({
    schema: 'public',
    name,
    rowCount: 0,
    apiExposed: true,
    columns: [],
    ...(publicAccess ? { publicAccess } : {}),
  });
  const panel = (tables: DbTable[] | undefined, publicRest = false) => (
    <ToastProvider>
      <ApiPanel
        project="web"
        api={{ restUrl: 'http://x.svc.cluster.local:3000', connectionString: '' }}
        service={{ id: 's1', kind: 'postgres', name: 'db', status: 'running', publicRest }}
        tables={tables}
        t={t}
      />
    </ToastProvider>
  );
  const dialogo = () => document.querySelector('[role="dialog"]')?.textContent ?? '';

  test('antes de abrirla dice qué tablas quedan a la vista, y sin aceptar no pide nada', async () => {
    const llamadas = bffFalso(() => no(403));
    montar(panel([tabla('pedidos'), tabla('articulos', 'read'), tabla('buzon', 'write')]));
    boton(t('db.public.open')).click();
    await hasta(() => dialogo().includes(t('db.public.warn')));
    expect(dialogo()).toContain(t('db.public.read', { tables: 'articulos' }));
    expect(dialogo()).toContain(t('db.public.write', { tables: 'buzon' }));
    expect(dialogo()).not.toContain('pedidos');
    expect(dialogo()).toContain('PGRST_JWT');
    boton(t('common.cancel')).click();
    await hasta(() => dialogo() === '');
    expect(llamadas).toEqual([]);

    // Quien no administra recibe el porqué, y sigue cerrada.
    boton(t('db.public.open')).click();
    await hasta(() => dialogo() !== '');
    [...document.querySelectorAll<HTMLButtonElement>('[role="dialog"] button')]
      .find((b) => b.textContent?.trim() === t('db.public.open'))!
      .click();
    await hasta(() => texto().includes(t('db.public.fail')));
    expect(llamadas).toEqual([
      { ruta: '/api/services/update', cuerpo: { service: 's1', config: { public_rest: 'true' } } },
    ]);
  });

  test('sin saber las tablas no se afirma que no haya ninguna abierta', async () => {
    montar(panel([tabla('pedidos')], true));
    expect(texto()).toContain(t('db.public.on'));
    expect(texto()).toContain(t('db.public.closed'));
    await desmontar();
    for (const lista of [undefined, Array.from({ length: 200 }, (_, i) => tabla(`t${i}`))]) {
      montar(panel(lista, true));
      expect(texto()).toContain(t('db.public.on'));
      expect(texto()).not.toContain(t('db.public.closed'));
      await desmontar();
    }
  });

  test('cerrarla no pregunta', async () => {
    const llamadas = bffFalso(() => ({ ok: true, live: false }));
    montar(panel([], true));
    boton(t('db.public.close')).click();
    await hasta(() => llamadas.length === 1);
    expect(llamadas[0]?.cuerpo).toEqual({ service: 's1', config: { public_rest: 'false' } });
  });
});

describe('despliegues', () => {
  const commit = 'c'.repeat(40);
  const dep = (p: Partial<Deployment>): Deployment => ({
    id: 'd1',
    project: 'web',
    status: 'error',
    target: 'production',
    branch: 'main',
    commitSha: 'ccccccc',
    commit,
    commitMessage: 'arreglo',
    author: 'ana',
    url: '',
    createdAt: '2026-12-01T10:00:00Z',
    ...p,
  });
  const panel = (deployments: Deployment[], caras = {}, nextCursor = '') => (
    <DeploymentsPanel
      {...base}
      deployments={deployments}
      nextCursor={nextCursor}
      caras={caras}
      freeze={{ frozen: false } as never}
    />
  );

  test('dice quién y con qué commit, y se puede buscar por el nombre', async () => {
    const sub = '11111111-1111-4111-8111-111111111111';
    bffFalso(() => ({}));
    montar(
      panel(
        [
          dep({ id: 'a', status: 'ready', author: sub, durationSec: 75 }),
          dep({ id: 'b', status: 'ready', author: 'deployhook:x', commitSha: '' }),
        ],
        { [sub]: { name: 'Ana Prueba', email: 'ana@acme.example' } },
      ),
    );
    expect(texto()).toContain('Ana Prueba');
    expect(texto()).not.toContain(sub);
    expect(texto()).toContain(t('source.hook.url'));
    expect(texto()).toContain('1 min 15 s');
    // Sin commit no quedan dos puntos seguidos con nada en medio.
    expect(texto().replace(/\s+/g, ' ')).not.toContain('· ·');
    await poner('input[type="search"]', 'ana prueba');
    await hasta(() => !texto().includes(t('source.hook.url')));
    expect(texto()).toContain('Ana Prueba');
  });

  test('lo que espera en la cola también se puede cancelar, y si no se puede dice por qué', async () => {
    const llamadas = bffFalso((l) =>
      l.ruta === '/api/deploy' ? no(409, 'invalid_state') : { live: true, deployments: [dep({})] },
    );
    montar(panel([dep({ status: 'queued' })]));
    boton(t('deployments.cancel')).click();
    await hasta(() => llamadas.length > 1);
    expect(llamadas[0]?.cuerpo).toEqual({ deployment: 'd1', cancel: true });
    expect(texto()).toContain(t('error.invalid_state'));
  });

  test('publicar una vista previa enseña la producción que ha creado', async () => {
    const pr = dep({ id: 'p', status: 'ready', target: 'preview', pr: 7 });
    const llamadas = bffFalso((l) =>
      l.ruta === '/api/deploy'
        ? { ok: true, live: true }
        : {
            live: true,
            deployments: [dep({ id: 'n', status: 'building', commitMessage: 'la nueva' }), pr],
          },
    );
    montar(panel([pr]));
    boton(t('deployments.moreActions')).click();
    await hasta(() => texto().includes(t('deployments.publish')));
    boton(t('deployments.publish')).click();
    await hasta(() => texto().includes('la nueva'));
    expect(llamadas[0]?.cuerpo).toEqual({ deployment: 'p', preview: true });
  });

  test('reintentar repite el mismo commit y cambia la fila provisional por la de verdad', async () => {
    const llamadas = bffFalso((l) =>
      l.ruta.startsWith('/api/deployments')
        ? { live: true, deployments: [dep({ id: 'nuevo', status: 'building' }), dep({})] }
        : { ok: true, live: true },
    );
    montar(panel([dep({})]));
    boton('Retry the deployment of ccccccc').click();
    await hasta(() => llamadas.length === 2);
    expect(llamadas[0]).toEqual({
      ruta: '/api/deploy',
      cuerpo: { project: 'web', ref: 'main', commit },
    });
    await hasta(() => texto().includes('This list updates by itself'));
  });

  test('el historial sigue por páginas, y repetir la primera no tira las demás', async () => {
    const sub = '11111111-1111-4111-8111-111111111111';
    const [nuevo, viejo, masViejo] = [
      dep({ id: 'n', status: 'building', commitMessage: 'el nuevo' }),
      dep({ id: 'v', status: 'retired', commitMessage: 'el viejo' }),
      dep({ id: 'mv', status: 'retired', commitMessage: 'el más viejo', author: sub }),
    ];
    let falla = true;
    const llamadas = bffFalso((l) => {
      if (l.ruta === '/api/deploy') return { ok: true, live: true };
      if (!l.ruta.includes('cursor='))
        return {
          live: true,
          deployments: [{ ...nuevo, status: 'canceled' }, viejo],
          nextCursor: 'uno',
        };
      if (falla) return no(502);
      return {
        live: true,
        deployments: [masViejo],
        nextCursor: '',
        caras: { [sub]: { name: 'Ana Prueba', email: 'ana@acme.example' } },
      };
    });
    montar(panel([nuevo, viejo], {}, 'uno'));
    boton(t('audit.loadMore')).click();
    await hasta(() => texto().includes(t('common.retry')));
    expect(texto()).toContain('el viejo');

    falla = false;
    boton(t('audit.loadMore')).click();
    await hasta(() => texto().includes('el más viejo'));
    expect(llamadas.at(-1)?.ruta).toBe('/api/deployments?list=1&project=web&cursor=uno');
    expect(texto()).toContain('Ana Prueba');
    expect(texto()).not.toContain(t('common.retry'));
    // No hay más: el botón se va, y no vuelve al repetir la primera página.
    expect(() => boton(t('audit.loadMore'))).toThrow();
    await hasta(() => {
      if (llamadas.length === 2) document.dispatchEvent(new Event('visibilitychange'));
      return !texto().includes('This list updates by itself');
    });
    expect(texto()).toContain('el más viejo');
    expect(() => boton(t('audit.loadMore'))).toThrow();
  });

  test('si no se encola, no queda una fila compilando', async () => {
    bffFalso(() => no(403));
    montar(panel([dep({})]));
    boton('Retry the deployment of ccccccc').click();
    await hasta(() => texto().includes(t('toast.deployFailed')));
    expect(texto()).not.toContain('This list updates by itself');
  });

  test('sin nada compilando no se consulta, y el permiso de avisos no se pide solo', async () => {
    let pedidos = 0;
    const real = globalThis.Notification;
    globalThis.Notification = {
      requestPermission: async () => (pedidos++, 'denied'),
    } as unknown as typeof Notification;
    try {
      const llamadas = bffFalso(() => ({ live: true, deployments: [] }));
      montar(panel([dep({ status: 'ready' })]));
      document.dispatchEvent(new Event('visibilitychange'));
      expect(llamadas).toEqual([]);
      await desmontar();

      bffFalso(() => ({ live: true, deployments: [dep({ status: 'building' })] }));
      montar(panel([dep({ status: 'building' })]));
      expect(pedidos).toBe(0);
      boton('Notify me when it finishes').click();
      await hasta(() => texto().includes('blocking notifications'));
      expect(pedidos).toBe(1);
    } finally {
      globalThis.Notification = real;
    }
  });

  test('cuando termina lo dice y deja de consultar', async () => {
    const llamadas = bffFalso(() => ({ live: true, deployments: [dep({ status: 'ready' })] }));
    montar(panel([dep({ status: 'building' })]));
    // Volver a la pestaña consulta al momento, sin esperar al siguiente turno.
    await hasta(() => {
      if (llamadas.length === 0) document.dispatchEvent(new Event('visibilitychange'));
      return texto().includes('ccccccc is ready');
    });
    await hasta(() => !texto().includes('This list updates by itself'));
    // Deja de escuchar un poco después de pintarlo; si siguiera, cada vuelta añadiría una.
    await hasta(() => {
      const van = llamadas.length;
      document.dispatchEvent(new Event('visibilitychange'));
      return llamadas.length === van;
    });
  });
});

test('qué cambia entre producciones: los commits desplegados, y sin ninguno lo dice', async () => {
  const prod = (id: string, sha: string, dia: number, current = false) => ({
    id,
    project: 'web',
    status: 'ready' as const,
    target: 'production' as const,
    branch: 'main',
    commitSha: sha.slice(0, 7),
    commit: sha,
    commitMessage: `cambio ${id}`,
    author: 'ana',
    url: '',
    createdAt: `2026-12-0${dia}T10:00:00Z`,
    current,
  });
  const [a, b] = ['a'.repeat(40), 'b'.repeat(40)];
  const pintar = (deployments: Deployment[]) =>
    montar(
      <DeploymentsPanel
        {...base}
        repoUrl="https://github.com/o/r"
        deployments={deployments}
        freeze={{ frozen: false } as never}
      />,
    );
  pintar([prod('nuevo', b, 2, true), prod('viejo', a, 1)] as Deployment[]);
  await hasta(() => texto().includes(t('deployments.changes.title')));
  expect(document.querySelector(`a[href="https://github.com/o/r/commit/${b}"]`)).not.toBeNull();
  await desmontar();
  pintar([prod('nuevo', a, 2, true), prod('viejo', a, 1)] as Deployment[]);
  await hasta(() => texto().includes(t('deployments.changes.none')));
});

describe('comparar variables', () => {
  const vars: EnvVar[] = [
    {
      id: '1',
      key: 'API_URL',
      preview: 'x',
      secret: false,
      scopes: ['production'],
      source: 'manual',
      updatedAt: '2026-11-01T00:00:00Z',
    },
  ];
  const panel = (
    <EnvPanel {...base} vars={vars} projects={[{ id: 'P2', slug: 'otro', name: 'Otro' }]} />
  );

  test('lo pegado no sale del navegador, y añadir lleva solo el nombre', async () => {
    const llamadas = bffFalso(() => ({}));
    montar(panel);
    boton('Which variables are missing').click();
    await hasta(() => document.querySelector('#comparar-texto') !== null);
    await poner('#comparar-texto', 'API_URL=a\nSTRIPE_KEY=sk_live_no_debe_salir');
    await hasta(() => texto().includes('Missing from this project: 1'));
    boton('Add STRIPE_KEY').click();
    await hasta(() => document.querySelector('#comparar-texto') === null);
    expect(campo('#env-key').value).toBe('STRIPE_KEY');
    expect(campo('#env-value').value).toBe('');
    expect(document.documentElement.innerHTML).not.toContain('sk_live_no_debe_salir');
    expect(JSON.stringify({ ...localStorage })).not.toContain('sk_live_no_debe_salir');
    expect(llamadas).toEqual([]);
  });

  test('sin permiso en el otro proyecto no dice que no falte ninguna', async () => {
    bffFalso(() => no(403));
    montar(panel);
    boton('Which variables are missing').click();
    await hasta(() => document.querySelector('#comparar-proyecto') !== null);
    await poner('#comparar-proyecto', 'otro');
    await hasta(() => texto().includes(t('error.forbidden')));
    expect(texto()).not.toContain('None are missing');
  });
});

test('analítica: el cambio solo sale con un periodo anterior con el que comparar', async () => {
  const view = {
    live: true,
    site: { id: 's', eventAllowlist: [] },
    days: 7,
    totals: { pageviews: 150, visits: 50, visitors: 40, bounces: 10 },
    points: [],
    topPaths: [],
    topReferrers: [],
    topEvents: [],
    topCountries: [],
    topBrowsers: [],
    topOs: [],
    topDevices: [],
    topOutbound: [],
    topDownloads: [],
    topUtmSource: [],
    topUtmMedium: [],
    topUtmCampaign: [],
  };
  const pintar = (extra: object) =>
    montar(
      <AnalyticsPanel
        projectSlug="web"
        host="web.example"
        locale="en"
        view={{ ...view, ...extra } as unknown as Parameters<typeof AnalyticsPanel>[0]['view']}
      />,
    );
  pintar({ previous: { pageviews: 100, visits: 50, visitors: 40, bounces: 10 } });
  expect(texto()).toContain('+50%');
  expect(texto()).toContain('Compared with the previous 7 days.');
  expect(document.querySelector('[aria-current]')?.textContent).toContain('7');
  await desmontar();
  pintar({});
  expect(texto()).not.toMatch(/[+-]\d+%/);
  expect(texto()).toContain('No comparison');
});

test('la factura enseña la cuota: sin ella las líneas no suman el total', () => {
  const lines = [
    { metric: 'build_minutes', quantity: 250, unitPriceEur: 0.01, subtotalEur: 2.5 },
  ] as Parameters<typeof InvoiceLinesTable>[0]['lines'];
  montar(<InvoiceLinesTable lines={lines} planFee={20} total={22.5} locale="en" />);
  expect(texto()).toContain('Plan fee');
  expect(texto()).toContain('€20.00');
  expect(texto()).toContain('€22.50');
});

describe('equipo', () => {
  const persona = { sub: 'luis', role: 'admin', createdAt: '' } as const;
  const panel = () => (
    <MembersPanel members={[persona]} invitations={[]} live seatPriceEur={5} locale="en" />
  );

  test('quien deja de administrar pierde sus tokens, y se dice', async () => {
    bffFalso(() => ({ ok: true, live: true }));
    montar(panel());
    await poner('select', 'owner');
    await hasta(() => texto().includes(t('members.role.updated', { role: 'Owner' })));
    expect(texto()).not.toContain(t('members.tokensRevoked'));
    await poner('select', 'member');
    await hasta(() => texto().includes(t('members.tokensRevoked')));
  });

  test('quitar a alguien avisa de que sus tokens dejan de valer', async () => {
    montar(panel());
    boton(t('members.remove')).click();
    await hasta(() => texto().includes(t('members.tokensRevoked')));
  });
});

describe('auditoría', () => {
  test('el día que se filtra es el de quien mira', async () => {
    const llamadas = bffFalso(() => ({ events: [], nextCursor: '' }));
    montar(<AuditPanel events={[]} nextCursor="" live locale="en" />);
    const [desde, fin] = [...document.querySelectorAll<HTMLInputElement>('input[type="date"]')];
    desde!.id = 'desde';
    fin!.id = 'fin';
    await poner('#desde', '2026-12-31');
    await poner('#fin', '2026-12-31');
    boton('Apply').click();
    await hasta(() => llamadas.length > 0);
    const q = new URL(llamadas[0]!.ruta, 'http://x').searchParams;
    // Del primer instante del 31 al primero del 1, los dos en la hora local.
    expect(q.get('since')).toBe(new Date(2026, 11, 31).toISOString());
    expect(q.get('until')).toBe(new Date(2027, 0, 1).toISOString());
  });

  test('todo lo que apunta el control-plane tiene nombre', async () => {
    const go = new Bun.Glob('**/*.go').scan({
      cwd: new URL('../../../../../services/cloud/internal/', import.meta.url).pathname,
      absolute: true,
    });
    const acciones = new Set<string>();
    for await (const f of go) {
      const s = await Bun.file(f).text();
      for (const [, a] of s.matchAll(/\baudit\(ctx, "([a-z_.]+)"/g)) acciones.add(a!);
    }
    expect(acciones.size).toBeGreaterThan(50);
    montar(<AuditPanel events={[]} nextCursor="" live locale="en" />);
    const conNombre = [...document.querySelectorAll('#audit-actions option')].map(
      (o) => (o as HTMLOptionElement).value,
    );
    expect([...acciones].filter((a) => !conNombre.includes(a))).toEqual([]);
  });

  test('el detalle se lee entero, sin repetir a quién ni enseñar lo vacío', () => {
    const detail = { by: 'ana', name: 'Tienda', old: '', limits: { cpu: 2 } };
    const suceso = { action: 'project.updated', resource: 'project:web', detail };
    const events = [{ id: '1', actorSub: 'ana', occurredAt: '2026-12-01T10:00:00Z', ...suceso }];
    montar(<AuditPanel events={events} nextCursor="" live locale="en" />);
    expect(texto()).toContain('project.updated · name: Tienda · limits: {"cpu":2}');
    expect(texto()).not.toContain('by: ana');
    expect(texto()).not.toContain('old:');
  });
});
