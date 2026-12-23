/*
 * POST /api/project-runtime
 *   { project, instance_size?, instance_count?, app_port?, health_path?,
 *     repo_url?, production_ref?, release_command?, name?, framework?, root_dir?,
 *     output_dir?, install_command?, build_command?, autoscale_max_count?,
 *     autoscale_cpu_target?, paused?, http_rules? }
 *
 * Cambia la ESCALA y el contrato de ejecución de una app. Va por POST y no por
 * PATCH porque el checkOrigin CSRF de Astro rechaza PATCH con 403 (mismo patrón
 * que /api/env y /api/uptime).
 *
 * Solo viajan al control-plane las claves PRESENTES en el cuerpo: la API trata lo
 * ausente como «no lo toques», así que enviar el objeto entero machacaría la
 * configuración que no se está editando.
 *
 * La validación de aquí es de FORMA (tipo y rango), para dar un 400 explicativo en
 * vez de un error opaco; la autoridad sigue siendo el control-plane, que valida el
 * tamaño contra su catálogo y aplica la cuota del plan. NUNCA expone tokens.
 */
import type { APIRoute } from 'astro';
import { respuestaSinSesion } from '@sytue/auth/server';
import { bff, toBffContext } from '../../lib/auth.js';
import { updateProjectRuntime, httpErrorInfo } from '../../lib/cloud.js';

export const prerender = false;

/** Tope duro de instancias del dominio (domain.MaxInstanceCount). */
const MAX_INSTANCES = 50;
const MAX_HEALTH_PATH = 255;
/** El nombre es prosa para personas; el control-plane solo exige que no venga vacío. */
const MAX_NAME = 120;
/** Nombre de rama/etiqueta git: sin espacios, sin `..`, sin caracteres de control. */
const REF_RE = /^(?!.*\.\.)[A-Za-z0-9][A-Za-z0-9._\-/]{0,254}$/;

/** Tipos que entiende el compilador (domain.Framework). */
const FRAMEWORKS = ['auto', 'astro', 'static', 'node', 'go', 'docker'];

/** Carpeta dentro del repositorio: relativa y sin salir de él. Vacía = la raíz. */
function rutaRelativa(v: unknown): string | null {
  if (typeof v !== 'string') return null;
  const ruta = v.trim();
  if (ruta.length > 256 || ruta.startsWith('/') || /[\\\p{Cc}]/u.test(ruta)) return null;
  return ruta.split('/').includes('..') ? null : ruta;
}

function isInt(v: unknown, min: number, max: number): v is number {
  return typeof v === 'number' && Number.isInteger(v) && v >= min && v <= max;
}

export const GET: APIRoute = () => json({ error: 'method_not_allowed' }, 405);

export const POST: APIRoute = async (ctx) => {
  const session = await bff.getSession(toBffContext(ctx));
  if (!session) return respuestaSinSesion();

  let body: {
    project?: unknown;
    instance_size?: unknown;
    instance_count?: unknown;
    app_port?: unknown;
    health_path?: unknown;
    repo_url?: unknown;
    production_ref?: unknown;
    release_command?: unknown;
    paused?: unknown;
    http_rules?: unknown;
    name?: unknown;
    framework?: unknown;
    root_dir?: unknown;
    output_dir?: unknown;
    install_command?: unknown;
    build_command?: unknown;
    autoscale_max_count?: unknown;
    autoscale_cpu_target?: unknown;
  };
  try {
    body = (await ctx.request.json()) as typeof body;
  } catch {
    return json({ error: 'invalid_body' }, 400);
  }

  const project = typeof body.project === 'string' ? body.project.trim() : '';
  if (!project) return json({ error: 'missing_project' }, 400);

  const patch: Parameters<typeof updateProjectRuntime>[2] = {};

  if (body.instance_size !== undefined) {
    // El nombre se valida contra el catálogo en el control-plane; aquí solo se
    // comprueba que sea una cadena con forma de identificador.
    const size = typeof body.instance_size === 'string' ? body.instance_size.trim() : '';
    if (!/^[a-z0-9-]{1,32}$/.test(size)) return json({ error: 'invalid_instance_size' }, 400);
    patch.instance_size = size;
  }
  if (body.instance_count !== undefined) {
    if (!isInt(body.instance_count, 1, MAX_INSTANCES)) {
      return json({ error: 'invalid_instance_count' }, 400);
    }
    patch.instance_count = body.instance_count;
  }
  if (body.app_port !== undefined) {
    if (!isInt(body.app_port, 1, 65535)) return json({ error: 'invalid_app_port' }, 400);
    patch.app_port = body.app_port;
  }
  if (body.health_path !== undefined) {
    const path = typeof body.health_path === 'string' ? body.health_path.trim() : '';
    if (!path.startsWith('/') || path.length > MAX_HEALTH_PATH) {
      return json({ error: 'invalid_health_path' }, 400);
    }
    patch.health_path = path;
  }

  if (body.repo_url !== undefined) {
    // https obligatorio, igual que en el alta: el clon lo hace el builder, y un
    // esquema git:// o ssh:// ahí no lleva credencial ni verifica al servidor.
    const repo = typeof body.repo_url === 'string' ? body.repo_url.trim() : '';
    if (!repo.startsWith('https://') || repo.length > 512) {
      return json({ error: 'invalid_repo_url' }, 400);
    }
    patch.repo_url = repo;
  }
  if (body.production_ref !== undefined) {
    const ref = typeof body.production_ref === 'string' ? body.production_ref.trim() : '';
    if (!REF_RE.test(ref)) return json({ error: 'invalid_ref' }, 400);
    patch.production_ref = ref;
  }

  if (body.release_command !== undefined) {
    // Cadena vacía es un valor VÁLIDO aquí: significa «quítalo». Por eso no se
    // descarta como en los demás campos, donde vacío es «no lo toques».
    const cmd = typeof body.release_command === 'string' ? body.release_command.trim() : '';
    // El tope lo repite el control-plane (domain.MaxReleaseCommandLen) y el CHECK
    // de la migración; aquí solo evita mandar algo que va a rebotar.
    if (cmd.length > 2000) return json({ error: 'invalid_release_command' }, 400);
    patch.release_command = cmd;
  }

  if (body.name !== undefined) {
    // Solo el nombre visible: el slug, y con él la dirección pública, no cambia.
    const name = typeof body.name === 'string' ? body.name.trim() : '';
    if (!name || name.length > MAX_NAME) return json({ error: 'invalid_name' }, 400);
    patch.name = name;
  }
  if (body.framework !== undefined) {
    const framework = FRAMEWORKS.find((f) => f === body.framework);
    if (!framework) return json({ error: 'invalid_framework' }, 400);
    patch.framework = framework;
  }
  for (const campo of ['root_dir', 'output_dir'] as const) {
    if (body[campo] === undefined) continue;
    const ruta = rutaRelativa(body[campo]);
    if (ruta === null) return json({ error: `invalid_${campo}` }, 400);
    patch[campo] = ruta;
  }
  for (const campo of ['install_command', 'build_command'] as const) {
    if (body[campo] === undefined) continue;
    // Vacío es «quítalo y dedúcelo tú», como en `release_command`.
    const cmd = typeof body[campo] === 'string' ? body[campo].trim() : null;
    if (cmd === null || cmd.length > 2000) return json({ error: `invalid_${campo}` }, 400);
    patch[campo] = cmd;
  }
  if (body.autoscale_max_count !== undefined) {
    // 0 = que lo decida la plataforma.
    if (!isInt(body.autoscale_max_count, 0, MAX_INSTANCES)) {
      return json({ error: 'invalid_autoscale_max_count' }, 400);
    }
    patch.autoscale_max_count = body.autoscale_max_count;
  }
  if (body.autoscale_cpu_target !== undefined) {
    const cpu = body.autoscale_cpu_target;
    if (cpu !== 0 && !isInt(cpu, 10, 100)) {
      return json({ error: 'invalid_autoscale_cpu_target' }, 400);
    }
    patch.autoscale_cpu_target = cpu;
  }

  if (body.paused !== undefined) {
    if (typeof body.paused !== 'boolean') return json({ error: 'invalid_paused' }, 400);
    patch.paused = body.paused;
  }

  if (body.http_rules !== undefined) {
    // Forma nada más: qué es una redirección válida, qué cabeceras están
    // prohibidas y que ningún valor lleve saltos de línea lo decide el
    // control-plane, que es donde vive el criterio (y donde está el riesgo).
    const raw = body.http_rules;
    if (typeof raw !== 'object' || raw === null) return json({ error: 'invalid_http_rules' }, 400);
    const src = raw as { redirects?: unknown; headers?: unknown };
    const rules: {
      redirects?: Array<{ from: string; to: string; status?: number }>;
      headers?: Record<string, string>;
    } = {};
    if (Array.isArray(src.redirects)) {
      rules.redirects = src.redirects.slice(0, 20).flatMap((r) => {
        if (typeof r !== 'object' || r === null) return [];
        const o = r as { from?: unknown; to?: unknown; status?: unknown };
        if (typeof o.from !== 'string' || typeof o.to !== 'string') return [];
        return [
          {
            from: o.from.trim().slice(0, 512),
            to: o.to.trim().slice(0, 1024),
            ...(typeof o.status === 'number' ? { status: o.status } : {}),
          },
        ];
      });
    }
    if (typeof src.headers === 'object' && src.headers !== null) {
      const out: Record<string, string> = {};
      for (const [k, v] of Object.entries(src.headers as Record<string, unknown>).slice(0, 20)) {
        if (typeof v === 'string') out[k] = v.slice(0, 1024);
      }
      rules.headers = out;
    }
    patch.http_rules = rules;
  }

  if (Object.keys(patch).length === 0) return json({ error: 'no_changes' }, 400);

  try {
    const live = await updateProjectRuntime(session, project, patch);
    return json({ ok: true, live });
  } catch (err) {
    // Error REAL del control-plane (403 sin rol, 404, cuota del plan…): status real.
    const info = httpErrorInfo(err);
    if (info) return json({ error: info.code }, info.status);
    throw err;
  }
};

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}
