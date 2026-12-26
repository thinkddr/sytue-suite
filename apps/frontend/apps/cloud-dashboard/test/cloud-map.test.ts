/**
 * Self-check de los datos del control-plane que la vista estaba TIRANDO. Cada
 * caso corresponde a una función que no se podía usar desde la web: conectar
 * «git push → despliegue» (secreto del webhook) y verificar un dominio propio
 * (registro TXT). Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import type { Project as SdkProject } from '@sytue/api-clients';
import type {
  Deployment as ViewDeployment,
  ManagedService as ViewService,
} from '../src/lib/types.js';

// lib/cloud.js arrastra el wiring del BFF, que exige el entorno OIDC al importarse.
// Se rellena ANTES del import dinámico: nada aquí sale a la red (el fetch está
// interceptado), estos valores solo satisfacen la validación de arranque.
process.env.SYTUE_OIDC_ISSUER ??= 'https://id.sytue.test';
process.env.SYTUE_OIDC_CLIENT_ID ??= 'sytue-cloud';
process.env.SYTUE_OIDC_CLIENT_SECRET ??= 'test-secret';
process.env.SYTUE_OIDC_REDIRECT_URI ??= 'https://cloud.sytue.test/auth/callback';
process.env.SYTUE_SESSION_SECRET ??= 'x'.repeat(32);
process.env.SYTUE_CLOUD_API_URL ??= 'https://cloud.sytue.test';

const {
  mapProject,
  addDomain,
  servicesNotYetLive,
  loadServices,
  loadUsage,
  loadBillingAccount,
  loadDbTables,
  loadDeployments,
  loadDbApiInfo,
  loadDbRows,
  loadOrg,
  loadService,
  loadStorage,
  loadUsageByProject,
} = await import('../src/lib/cloud.js');

const base: SdkProject = {
  id: 'p1',
  slug: 'mi-app',
  name: 'Mi app',
  created_at: '2026-07-28T10:00:00Z',
};

test('mapProject conserva el secreto y la URL del webhook', () => {
  // El control-plane los entrega UNA sola vez, al crear: si el mapeo los pierde
  // aquí, no hay segunda oportunidad de leerlos en ninguna parte.
  const p = mapProject(
    { ...base, webhook_url: 'https://cloud.sytue.test/webhooks/git', webhook_secret: 's3cr3t' },
    [],
  );
  expect(p.webhookUrl).toBe('https://cloud.sytue.test/webhooks/git');
  expect(p.webhookSecret).toBe('s3cr3t');
});

test('sin webhook en la respuesta no se inventan campos vacíos', () => {
  // El listado no trae credenciales: la vista debe distinguir «no vino» de «vino
  // vacío» para no enseñar un secreto en blanco con pinta de real.
  const p = mapProject(base, []);
  expect(p.webhookSecret).toBeUndefined();
  expect(p.webhookUrl).toBeUndefined();
});

/** Sesión mínima: solo se usa el access token para la cabecera Bearer. */
const session = { tokens: { accessToken: 'tok' } } as Parameters<typeof addDomain>[0];

/** Intercepta las dos llamadas del alta: resolver el proyecto y crear el dominio. */
function stubFetch(addResponse: unknown): () => void {
  const real = globalThis.fetch;
  globalThis.fetch = (async (input: string | URL | Request) => {
    const url = String(input instanceof Request ? input.url : input);
    const body = /\/(domains|services)$/.test(url) ? addResponse : { projects: [base] };
    return new Response(JSON.stringify(body), {
      status: 200,
      headers: { 'content-type': 'application/json' },
    });
  }) as typeof fetch;
  return () => {
    globalThis.fetch = real;
  };
}

test('addDomain devuelve el TXT de verificación, no solo un booleano', async () => {
  // Sin el TXT el dominio no pasa nunca de «sin verificar» —y sin verificar no hay
  // certificado—, así que perderlo aquí dejaba la función entera inalcanzable.
  const restore = stubFetch({
    domain: { id: 'd1', hostname: 'www.ejemplo.com', status: 'pending' },
    dns: {
      cname_target: 'ingress.sytue.eu',
      txt_record: '_sytue-challenge.www.ejemplo.com',
      txt_value: 'tok-abc123',
    },
  });
  try {
    const res = await addDomain(session, 'mi-app', 'www.ejemplo.com');
    expect(res.live).toBe(true);
    expect(res.domain.txtRecord).toBe('_sytue-challenge.www.ejemplo.com');
    expect(res.domain.txtValue).toBe('tok-abc123');
    // El CNAME sale de la configuración del control-plane, no de un literal de la UI.
    expect(res.domain.cname).toBe('ingress.sytue.eu');
    expect(res.domain.id).toBe('d1');
  } finally {
    restore();
  }
});

test('una respuesta sin instrucciones DNS no fabrica registros', async () => {
  // Copiar un registro inventado no verificaría nada: mejor no ofrecerlo.
  const restore = stubFetch({ domain: { id: 'd2', hostname: 'x.ejemplo.com', status: 'pending' } });
  try {
    const res = await addDomain(session, 'mi-app', 'x.ejemplo.com');
    expect(res.domain.txtValue).toBeUndefined();
    expect(res.domain.cname).toBeUndefined();
  } finally {
    restore();
  }
});

test('cero consumo NO se rellena con el seed de demostración', async () => {
  // Una organización recién creada consume 0. Devolver el seed aquí con live:true
  // dejaba mudo al DemoBanner y presentaba 128 min / 342 GB·h / 18 GB inventados
  // como consumo real, alimentando el estimador de coste de /usage y /billing.
  const real = globalThis.fetch;
  globalThis.fetch = (async (_input: string | URL | Request) =>
    new Response(JSON.stringify({ usage: [] }), {
      status: 200,
      headers: { 'content-type': 'application/json' },
    })) as typeof fetch;
  try {
    const res = await loadUsage(session, 'es');
    expect(res.live).toBe(true);
    expect(res.data).toEqual([]);
  } finally {
    globalThis.fetch = real;
  }
});

// --- «Tu app aún no ve este servicio» --------------------------------------
// Las credenciales de un servicio gestionado se inyectan AL DESPLEGAR, así que
// crear una base de datos con la app corriendo la deja aprovisionada y a la vez
// inalcanzable. El criterio decide cuándo avisar.

const dep = (createdAt: string, updatedAt?: string): ViewDeployment => ({
  id: 'd',
  project: 'p',
  status: 'ready',
  target: 'production',
  branch: 'main',
  commitSha: 'abc1234',
  commitMessage: 'x',
  author: '',
  url: 'https://x',
  createdAt,
  ...(updatedAt ? { updatedAt } : {}),
});

const svc = (createdAt: string, status: ViewService['status'] = 'running'): ViewService => ({
  kind: 'postgres',
  name: 'db',
  status,
  createdAt,
});

test('avisa del servicio creado DESPUÉS del despliegue vivo', () => {
  expect(
    servicesNotYetLive([svc('2026-08-03T12:00:00Z')], dep('2026-08-03T10:00:00Z')),
  ).toHaveLength(1);
});

test('no avisa del que ya existía cuando se desplegó', () => {
  expect(servicesNotYetLive([svc('2026-08-03T09:00:00Z')], dep('2026-08-03T10:00:00Z'))).toEqual(
    [],
  );
});

test('usa updatedAt y no createdAt: tras un rollback el despliegue SÍ tiene credenciales', () => {
  // Creado a las 08:00 y repromocionado a las 14:00; el servicio nació a las 12:00.
  // Mirando createdAt avisaría de más y mandaría a redesplegar sin motivo.
  expect(
    servicesNotYetLive(
      [svc('2026-08-03T12:00:00Z')],
      dep('2026-08-03T08:00:00Z', '2026-08-03T14:00:00Z'),
    ),
  ).toEqual([]);
});

test('calla mientras el servicio se aprovisiona: aún no hay credenciales que entregar', () => {
  expect(
    servicesNotYetLive([svc('2026-08-03T12:00:00Z', 'provisioning')], dep('2026-08-03T10:00:00Z')),
  ).toEqual([]);
});

test('sin despliegue vivo no avisa: no habría nada que redesplegar', () => {
  expect(servicesNotYetLive([svc('2026-08-03T12:00:00Z')], undefined)).toEqual([]);
});

// --- Lo que se leía mal o se callaba ----------------------------------------

test('la dirección del repositorio llega a la página sin el token que lleve dentro', () => {
  const p = mapProject(
    { ...base, repo_url: 'https://yo:ghp_secreto@forja.example/o/r.git', build_command: 'make' },
    [],
  );
  expect(p.repoUrl).toBe('https://forja.example/o/r.git');
  expect(JSON.stringify(p)).not.toContain('ghp_secreto');
  expect(p.build?.buildCommand).toBe('make');
});

/** Contesta `cuerpo` a todo salvo a la lista de proyectos; apunta lo que se pide. */
async function con<T>(
  cuerpo: unknown,
  status: number,
  fn: (pedidas: string[]) => Promise<T>,
): Promise<T> {
  const real = globalThis.fetch;
  const pedidas: string[] = [];
  globalThis.fetch = (async (input: string | URL | Request) => {
    const u = new URL(input instanceof Request ? input.url : String(input));
    const lista = u.pathname.endsWith('/projects');
    if (!lista) pedidas.push(u.pathname + u.search);
    return new Response(JSON.stringify(lista ? { projects: [base] } : cuerpo), {
      status: lista ? 200 : status,
      headers: { 'content-type': 'application/json' },
    });
  }) as typeof fetch;
  try {
    return await fn(pedidas);
  } finally {
    globalThis.fetch = real;
  }
}

test('el plan y el tope de gasto vienen dentro de `account`', async () => {
  const cuerpo = { account: { plan: 'pro', spend_limit_eur: 40 }, current_spend_eur: 12 };
  const { data } = await con(cuerpo, 200, () => loadBillingAccount(session));
  expect(data).toEqual({ plan: 'pro', spendLimitEur: 40, currentSpendEur: 12 });
});

test('una base sin tablas no enseña las de demostración', async () => {
  const { live, data } = await con([], 200, () => loadDbTables(session, 'mi-app'));
  expect([live, data]).toEqual([true, []]);
});

test('el despliegue conserva el SHA entero para poder repetirlo', async () => {
  const sha = 'a1b2c3d'.padEnd(40, '0');
  const { data } = await con(
    { deployments: [{ id: 'd', status: 'failed', target: 'production', commit_sha: sha }] },
    200,
    () => loadDeployments(session, 'mi-app'),
  );
  expect([data[0]?.commitSha, data[0]?.commit]).toEqual(['a1b2c3d', sha]);
});

test('un 403 al listar el bucket llega como error, no como bucket vacío', async () => {
  const res = await con({ error: 'forbidden' }, 403, () => loadStorage(session, 'es', 'mi-app'));
  expect(res.error?.status).toBe(403);
});

test('ante un error no se inventan credenciales, filas ni plan', async () => {
  // Se servían los de la demostración: una cadena de conexión y unas filas que no son de nadie.
  const [bucket, api, filas, org] = await con({ error: 'internal' }, 500, () =>
    Promise.all([
      loadStorage(session, 'es', 'mi-app'),
      loadDbApiInfo(session, 'mi-app'),
      loadDbRows(session, 'mi-app', 'public', 'users'),
      loadOrg({ ...session, user: { sub: 'ana', tenant: 'acme' } } as unknown as typeof session),
    ]),
  );
  expect([bucket.data.endpoint, bucket.data.bucket, bucket.data.objects]).toEqual(['', '', []]);
  expect(Object.values(api.data).join('')).toBe('');
  expect(filas.data).toEqual({ columns: [], rows: [], totalRows: 0 });
  expect(org.data.plan).toBe('free');
  expect(org.data.name).toBe('acme');
});

test('de dos bases manda la que está en marcha, con su hora de copia', async () => {
  const pg = (id: string, status: string, config = {}) => ({
    id,
    kind: 'postgres',
    name: id,
    status,
    config,
  });
  const services = [pg('vieja', 'failed'), pg('buena', 'ready', { backup_schedule: '0 4 * * *' })];
  const { data } = await con({ projects: [base], services }, 200, () =>
    loadService(session, 'mi-app', 'postgres'),
  );
  expect([data?.id, data?.backupSchedule]).toEqual(['buena', '0 4 * * *']);
});

test('el reparto por proyecto lo hace el control-plane, con todo lo medido', async () => {
  // Se sumaban aquí los registros sueltos, que paran en mil: tres días y medio de un proyecto.
  const parte = (project_id: string | undefined, metric: string, total: number) => ({
    project_id,
    metric,
    total,
    unit: 'min',
  });
  const usage = [
    parte('p1', 'a', 5),
    parte('p1', 'b', 2),
    parte('borrado', 'a', 1),
    parte(undefined, 'a', 3),
  ];
  await con({ usage }, 200, async (urls) => {
    const { data } = await loadUsageByProject(session, [mapProject(base, [])], 'sin proyecto');
    expect(new URL(urls[0]!, 'http://x').searchParams.get('group_by')).toBe('project');
    expect(data.map((p) => [p.name, p.metrics.map((m) => m.total)])).toEqual([
      ['Mi app', [5, 2]],
      ['borrado', [1]],
      ['sin proyecto', [3]],
    ]);
  });
});

test('un servicio que no arranca lo dice, con su motivo', async () => {
  // El control-plane lo deja en «provisioning» y apunta por qué: antes se veía
  // «aprovisionando» para siempre. Y uno que se está borrando no se está creando.
  const servicio = (extra: object) => ({ id: 's', kind: 'postgres', name: 'db', ...extra });
  const restore = stubFetch({
    services: [
      servicio({ status: 'provisioning', last_error: 'cuota agotada' }),
      servicio({ status: 'deleting' }),
      servicio({ status: 'provisioning' }),
    ],
  });
  try {
    const { data } = await loadServices(session, 'mi-app');
    expect(data.map((s) => [s.status, s.problem])).toEqual([
      ['failed', 'cuota agotada'],
      ['deleting', undefined],
      ['provisioning', undefined],
    ]);
  } finally {
    restore();
  }
});

test('ningún tipo de servicio sale con su código', async () => {
  const { nombreDeServicio } = await import('../src/lib/servicios.js');
  const { useT } = await import('../src/i18n/index.js');
  const t = useT('es');
  for (const kind of ['postgres', 'storage', 'functions', 'cron', 'job', 'worker', 'app', 'auth'])
    expect(nombreDeServicio(t, kind)).not.toBe(kind);
});
