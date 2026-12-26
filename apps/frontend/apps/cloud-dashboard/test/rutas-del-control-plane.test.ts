/**
 * Lo que el panel le pide al control-plane es lo que dice su `openapi.yaml`, que a su vez
 * coincide con el router y sus estructuras (`openapi_test.go`).
 *
 * VISTO EN ROJO (2026-12-24). Dos fallos que ninguna prueba veía, porque todas contestaban
 * por el control-plane:
 *   - guardar o borrar una variable y volver a una versión iban a rutas que no existen;
 *   - «Volver a desplegar» mandaba `env` donde el control-plane espera `target`, y él
 *     rechaza los campos que no conoce: desde la web no se podía desplegar.
 */
import { expect, test } from 'bun:test';
import type { SytueSession } from '@sytue/auth';

process.env.SYTUE_OIDC_ISSUER ??= 'https://id.sytue.test';
process.env.SYTUE_OIDC_CLIENT_ID ??= 'x';
process.env.SYTUE_OIDC_CLIENT_SECRET ??= 'x';
process.env.SYTUE_OIDC_REDIRECT_URI ??= 'https://cloud.sytue.test/auth/callback';
process.env.SYTUE_SESSION_SECRET ??= 'una-clave-de-prueba-de-mas-de-32-caracteres';
const lib = await import('../src/lib/cloud.js');

type Esquema = { $ref?: string; properties?: Record<string, Esquema>; allOf?: Esquema[] };
interface Operacion {
  parameters?: Array<{ $ref?: string; name?: string; in?: string }>;
  requestBody?: { content?: Record<string, { schema?: Esquema }> };
}
interface Spec {
  paths: Record<string, Record<string, unknown>>;
  components: Record<string, Record<string, unknown>>;
}

const raiz = `${import.meta.dir}/../../../../..`;
const spec = Bun.YAML.parse(
  await Bun.file(`${raiz}/services/cloud/openapi.yaml`).text(),
) as unknown as Spec;

/** Sigue un `$ref` de los de `#/components/<clase>/<nombre>`. */
function de<T extends { $ref?: string }>(x: T): T {
  const [, , clase, nombre] = x.$ref?.split('/') ?? [];
  return clase ? de(spec.components[clase]![nombre!] as T) : x;
}
function campos(e: Esquema): string[] {
  const x = de(e);
  return [...Object.keys(x.properties ?? {}), ...(x.allOf ?? []).flatMap(campos)];
}

/** Qué tiene de malo una petición, o nada. */
function reparo(metodo: string, url: URL, cuerpo: unknown): string {
  const ruta = url.pathname.replace(/^.*\/api\/v1/, '');
  const partes = ruta.split('/');
  const plantilla = Object.keys(spec.paths)
    .filter((p) => {
      const q = p.split('/');
      return q.length === partes.length && q.every((s, i) => /^\{.*\}$/.test(s) || s === partes[i]);
    })
    .sort((a, b) => a.split('{').length - b.split('{').length)[0];
  const op = plantilla && (spec.paths[plantilla]![metodo.toLowerCase()] as Operacion | undefined);
  if (!op) return `${metodo} ${ruta}: no existe`;
  const params = [
    ...(op.parameters ?? []),
    ...((spec.paths[plantilla]!.parameters ?? []) as NonNullable<Operacion['parameters']>),
  ].map(de);
  const admite = params.filter((p) => p.in === 'query').map((p) => p.name);
  const sobra = [...url.searchParams.keys()].filter((k) => !admite.includes(k));
  if (cuerpo && typeof cuerpo === 'object') {
    const esquema = op.requestBody?.content?.['application/json']?.schema ?? {};
    const hay = campos(esquema);
    sobra.push(...Object.keys(cuerpo).filter((k) => !hay.includes(k)));
  }
  return sobra.length ? `${metodo} ${plantilla}: no conoce ${sobra.join(', ')}` : '';
}

test('cada petición del panel existe y solo lleva lo que el control-plane conoce', async () => {
  const s = { tokens: { accessToken: 'tok' } } as SytueSession;
  const reparos = new Set<string>();
  const hechas = new Set<string>();
  const real = globalThis.fetch;
  globalThis.fetch = (async (input: string | URL | Request, init?: RequestInit) => {
    const pedido = new Request(input, init);
    const url = new URL(pedido.url);
    if (!url.pathname.includes('/api/v1/')) return new Response(null, { status: 200 }); // la URL prefirmada
    const txt = await pedido.text();
    hechas.add(`${pedido.method} ${url.pathname}`);
    const mal = reparo(
      pedido.method,
      url,
      /json/.test(pedido.headers.get('content-type') ?? '') && txt ? JSON.parse(txt) : null,
    );
    if (mal) reparos.add(mal);
    return Response.json({
      projects: [{ id: 'p1', slug: 'web', name: 'web', created_at: '2026-12-01T00:00:00Z' }],
      services: [
        {
          id: 's1',
          kind: 'postgres',
          name: 'db',
          status: 'ready',
          target: 'production',
          created_at: '2026-12-01T00:00:00Z',
        },
      ],
      url: 'https://s3.sytue.test/x',
    });
  }) as typeof fetch;

  const c = new AbortController();
  const cambios: Parameters<typeof lib.updateProjectRuntime>[2] = {
    name: 'x',
    repo_url: 'x',
    production_ref: 'x',
    framework: 'x',
    root_dir: 'x',
    install_command: 'x',
    build_command: 'x',
    output_dir: 'x',
    instance_size: 'x',
    instance_count: 1,
    autoscale_max_count: 1,
    autoscale_cpu_target: 1,
    app_port: 1,
    health_path: 'x',
    release_command: 'x',
    paused: true,
    http_rules: {},
  };
  const llamadas: Array<() => Promise<unknown>> = [
    () => lib.loadProjects(s),
    () => lib.loadProject(s, 'web'),
    () => lib.loadDeployments(s, 'web'),
    () => lib.cancelDeployment(s, 'd1'),
    () => lib.promotePreviewDeployment(s, 'd1'),
    () => lib.promoteDeployment(s, 'd1'),
    () => lib.triggerDeploy(s, 'web'),
    () => lib.triggerDeploy(s, 'web', { gitRef: 'main', commitSha: 'a1b2c3d' }),
    () => lib.triggerDeploy(s, 'web', { gitRef: 'rama', prNumber: 3 }),
    () => lib.triggerDeploy(s, 'web', { prNumber: 3 }),
    () => lib.restartApp(s, 'web'),
    () =>
      lib.createProject(s, {
        slug: 'a',
        name: 'a',
        repoUrl: 'https://git.sytue.eu/a/b',
        framework: 'go',
        productionRef: 'main',
        rootDir: 'x',
        buildStrategy: 'dockerfile',
        installCommand: 'x',
        buildCommand: 'x',
        outputDir: 'x',
      }),
    () => lib.loadTemplates(s),
    () =>
      lib.createProjectFromTemplate(s, {
        templateId: 't',
        slug: 'a',
        name: 'a',
        repoUrl: 'x',
        answers: {},
      }),
    () => lib.loadOrg(s),
    () => lib.loadServices(s, 'web'),
    () => lib.loadService(s, 'web', 'postgres'),
    () => lib.loadServiceBackups(s, 's1'),
    () => lib.restoreService(s, 's1', 'copia'),
    () => lib.loadEnv(s, 'web'),
    () => lib.saveEnv(s, 'web', { id: 'v1', key: 'A', value: 'b', secret: true, scope: 'all' }),
    () => lib.deleteEnv(s, 'v1'),
    () => lib.loadDomains(s, 'web'),
    () => lib.addDomain(s, 'web', 'www.ejemplo.com'),
    () => lib.createService(s, 'web', { kind: 'cron', name: 'x', config: {} }),
    () => lib.updateManagedService(s, 's1', { name: 'x', config: {} }),
    () => lib.deleteManagedService(s, 's1'),
    () => lib.serviceBackupDownloadURL(s, 's1', 'copia'),
    () => lib.runManagedService(s, 's1'),
    () => lib.rotateWebhookSecret(s, 'web'),
    () => lib.backupServiceNow(s, 's1'),
    () => lib.loadServiceLogs(s, 's1'),
    () => lib.protectPreviews(s, 'web'),
    () => lib.unprotectPreviews(s, 'web'),
    () => lib.loadDeployFreeze(s, 'web'),
    () => lib.setDeployFreeze(s, 'web', { frozen: true, reason: 'x' }),
    () => lib.setDeployFreeze(s, 'web', { frozen: false }),
    () => lib.loadQuota(s),
    () => lib.loadProjectMetrics(s, 'web'),
    () => lib.loadPushDeploy(s, 'web'),
    () => lib.deleteProject(s, 'web'),
    () => lib.dbConnectionString(s, 'web'),
    () => lib.cloneProject(s, 'web', 'otra'),
    () => lib.loadBuiltImages(s, 'web'),
    () => lib.loadAppCatalog(s),
    () => lib.removeDomain(s, 'd1'),
    () => lib.verifyDomain(s, 'd1'),
    () => lib.setDomainPrimary(s, 'd1'),
    () => lib.loadInstanceSizes(s),
    () => lib.updateProjectRuntime(s, 'web', cambios),
    () => lib.probeHealthPaths(s, 'web'),
    () => lib.suggestProjectSlug(s, { lang: 'es' }),
    () => lib.checkProjectSlug(s, 'web', { lang: 'es' }),
    () => lib.startScaffold(s, { template_id: 't', slug: 'a', name: 'a', repo_name: 'a' }),
    () => lib.inspectRepo(s, 'https://git.sytue.eu/a/b', 'apps/web'),
    () => lib.loadUptimeChecks(s, 'web'),
    () => lib.createUptimeCheck(s, 'web', { name: 'x', targetUrl: 'x', intervalSeconds: 60 }),
    () =>
      lib.updateUptimeCheck(s, 'u1', {
        name: 'x',
        targetUrl: 'x',
        intervalSeconds: 60,
        enabled: true,
      }),
    () => lib.deleteUptimeCheck(s, 'u1'),
    () => lib.loadAlertPolicies(s),
    () => lib.createAlertPolicy(s, { event: 'deploy.failed', channelUrl: 'x' }),
    () =>
      lib.updateAlertPolicy(s, 'a1', { event: 'deploy.failed', channel_url: 'x', enabled: true }),
    () => lib.deleteAlertPolicy(s, 'a1'),
    () => lib.loadStorage(s, 'es', 'web', 'img/'),
    () => lib.uploadStorageObject(s, 'web', 'a.txt', new ArrayBuffer(1), 'text/plain'),
    () => lib.presignDownload(s, 'web', 'a.txt'),
    () => lib.deleteStorageObject(s, 'web', 'a.txt'),
    () => lib.loadDbTables(s, 'web'),
    () => lib.loadDbRows(s, 'web', 'public', 't'),
    () => lib.loadDbApiInfo(s, 'web'),
    () => lib.runSql(s, 'web', 'select 1', 'es'),
    () => lib.explainSql(s, 'web', 'select 1'),
    () => lib.loadUsage(s, 'es'),
    () => lib.loadUsageByProject(s, [], 'x'),
    () => lib.loadBillingAccount(s),
    () => lib.loadBillingPricing(s),
    () => lib.loadInvoices(s),
    () => lib.loadInvoice(s, 'f1'),
    () => lib.setSpendLimit(s, 10),
    () => lib.loadLogs(s, 'web', 'x', { since: 'x', until: 'x', cursor: 'x', limit: 5 }),
    () => lib.loadLogs(s, 'web', 'x', { source: 'build', buildId: 'b1' }),
    () => lib.openRuntimeLogStream(s, 'web', 'd1', c.signal),
    () => lib.streamEnvExport(s, 'web', 'production'),
    () => lib.streamLogExport(s, 'web', { q: 'x', since: 'x', until: 'x' }),
    () => lib.loadApiTokens(s),
    () => lib.createApiToken(s, { name: 'x', scope: 'read', projectId: 'p1', expiresAt: 'x' }),
    () => lib.createDeployHookToken(s, 'web'),
    () => lib.revokeApiToken(s, 't1'),
    () => lib.loadMembers(s),
    () => lib.loadMemberInvitations(s),
    () => lib.inviteMember(s, 'a@acme.example', 'member'),
    () => lib.revokeMemberInvitation(s, 'i1'),
    () => lib.addMember(s, 'u1', 'member'),
    () => lib.removeMember(s, 'u1'),
    () => lib.loadAudit(s, { actor: 'x', action: 'x', since: 'x', until: 'x', cursor: 'x' }),
    () => lib.loadProjectSizing(s, 'web'),
  ];
  try {
    for (const llama of llamadas) {
      // Lo que se mira es la petición: la respuesta es la misma para todas y no siempre encaja.
      await llama().catch(() => undefined);
    }
  } finally {
    globalThis.fetch = real;
  }
  expect(hechas.size).toBeGreaterThan(75);
  expect([...reparos]).toEqual([]);
});
