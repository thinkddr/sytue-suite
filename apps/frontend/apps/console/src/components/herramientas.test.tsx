/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las herramientas de la consola que tocan a personas, vistas desde fuera: que nada se
 * mande sin confirmarlo, que se diga a quién no se aplicó, que el éxito salga de releer
 * y no de suponer, y que un servidor que no contesta no se lea como «no hay nada».
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { ToastProvider } from '@sytue/ui';
import { reglaDePlantilla } from '../lib/plantillas-acceso.js';
import type {
  AccessPolicy,
  AdminGroup,
  CustomRole,
  Device,
  DirectoryUser,
  PimActivation,
  SamlSp,
} from '../lib/types.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

process.env.SYTUE_OIDC_ISSUER ??= 'https://id.ejemplo';
process.env.SYTUE_OIDC_CLIENT_ID ??= 'sytue-console';
process.env.SYTUE_OIDC_CLIENT_SECRET ??= 'secreto-de-prueba';
process.env.SYTUE_OIDC_REDIRECT_URI ??= 'https://admin.ejemplo/auth/callback';
process.env.SYTUE_OIDC_POST_LOGOUT_URI ??= 'https://www.ejemplo/';
process.env.SYTUE_SESSION_SECRET ??= 'x'.repeat(32);
process.env.BASE_URL ??= '/admin/';

const { default: AccessPolicyPanel } = await import('./AccessPolicyPanel.js');
const { default: ActividadPersona } = await import('./ActividadPersona.js');
const { default: AnadirAGrupo } = await import('./AnadirAGrupo.js');
const { default: CerrarCuenta } = await import('./CerrarCuenta.js');
const { default: CompliancePanel } = await import('./CompliancePanel.js');
const { default: DevicesPanel } = await import('./DevicesPanel.js');
const { default: DirectorioDirecciones } = await import('./DirectorioDirecciones.js');
const { default: EditarSamlSp } = await import('./EditarSamlSp.js');
const { default: ErpPermisosPanel } = await import('./ErpPermisosPanel.js');
const { default: EstadoSeguridad } = await import('./EstadoSeguridad.js');
const { default: GenerarContrasena } = await import('./GenerarContrasena.js');
const { default: GroupsPanel } = await import('./GroupsPanel.js');
const { default: HistorialElevaciones } = await import('./HistorialElevaciones.js');
const { default: HistorialLotes } = await import('./HistorialLotes.js');
const { default: ImportarAtributos } = await import('./ImportarAtributos.js');
const { default: MatrizPermisos } = await import('./MatrizPermisos.js');
const { default: MiembrosEnBloque } = await import('./MiembrosEnBloque.js');
const { default: PrivacyPanel } = await import('./PrivacyPanel.js');
const { default: ReenviarInvitacion } = await import('./ReenviarInvitacion.js');
const { default: UnifiedAuditPanel } = await import('./UnifiedAuditPanel.js');
const { default: UsersPanel } = await import('./UsersPanel.js');
const { default: UsoDeGrupo } = await import('./UsoDeGrupo.js');

// --- El servidor y la pantalla ------------------------------------------------------

type Respuesta = (cuerpo: Record<string, unknown>, url: URL) => Response;
let llamadas: { clave: string; cuerpo: Record<string, unknown> }[] = [];

/** Rutas por «MÉTODO /ruta»; lo que no esté contesta 404. */
function servidor(rutas: Record<string, Respuesta>) {
  llamadas = [];
  globalThis.fetch = (async (input: string, init?: RequestInit) => {
    const url = new URL(String(input), 'https://admin.ejemplo');
    const clave = `${init?.method ?? 'GET'} ${url.pathname}`;
    const cuerpo = init?.body ? (JSON.parse(String(init.body)) as Record<string, unknown>) : {};
    llamadas.push({ clave, cuerpo });
    return rutas[clave]?.(cuerpo, url) ?? new Response(null, { status: 404 });
  }) as unknown as typeof fetch;
}
const ok =
  (cuerpo: unknown): Respuesta =>
  () =>
    Response.json(cuerpo);
const falla =
  (status: number, cuerpo: unknown = {}): Respuesta =>
  () =>
    Response.json(cuerpo, { status });
const hechas = (metodo: string) => llamadas.filter((l) => l.clave.startsWith(`${metodo} `));

/** El último CSV que se ha bajado. */
let csv: Promise<string> | null = null;
URL.createObjectURL = (b: Blob | MediaSource) => {
  csv = (b as Blob).text();
  return 'blob:x';
};
URL.revokeObjectURL = () => undefined;

let host: HTMLElement | null = null;
afterEach(async () => {
  if (host) await act(async () => render(null, host!));
  host = null;
  csv = null;
  document.body.innerHTML = '';
});

async function esperar(ms = 25) {
  await act(async () => {
    await new Promise((r) => setTimeout(r, ms));
  });
}
async function montar(vnode: preact.VNode) {
  host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () => render(<ToastProvider>{vnode}</ToastProvider>, host!));
  await esperar();
}
const texto = () => document.body.textContent ?? '';
const boton = (rotulo: string | RegExp): HTMLButtonElement => {
  const b = [...document.querySelectorAll<HTMLButtonElement>('button, a')].filter((x) => {
    const r = x.getAttribute('aria-label') ?? x.textContent?.trim() ?? '';
    return typeof rotulo === 'string' ? r === rotulo : rotulo.test(r);
  });
  if (b.length === 0) throw new Error(`no hay botón ${rotulo}: ${texto()}`);
  // El último: el de la confirmación, que se pinta encima del que la abre.
  return b[b.length - 1]!;
};
async function pulsar(rotulo: string | RegExp) {
  await act(async () => boton(rotulo).click());
  await esperar();
}
async function escribir(id: string, valor: string) {
  const el = document.getElementById(id) as HTMLInputElement;
  await act(async () => {
    el.value = valor;
    el.dispatchEvent(new Event('input', { bubbles: true }));
    el.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await esperar();
}
/** happy-dom no maqueta: sin medidas, la lista virtual no pinta ninguna fila. */
async function conMedidas(prueba: () => Promise<void>) {
  const campos = ['clientHeight', 'clientWidth'] as const;
  const medidas = campos.map(
    (c) => Object.getOwnPropertyDescriptor(HTMLElement.prototype, c) ?? { value: 0 },
  );
  for (const c of campos) {
    Object.defineProperty(HTMLElement.prototype, c, { configurable: true, get: () => 600 });
  }
  try {
    await prueba();
  } finally {
    campos.forEach((c, i) => Object.defineProperty(HTMLElement.prototype, c, medidas[i]!));
  }
}
async function marcar(el: HTMLInputElement) {
  await act(async () => el.click());
  await esperar();
}

const persona = (id: string, extra: Partial<DirectoryUser> = {}): DirectoryUser => ({
  id,
  username: id,
  email: `${id}@acme.test`,
  fullName: id,
  enabled: true,
  emailVerified: true,
  roles: ['member'],
  groups: [],
  tenant: 'acme',
  mfaEnabled: false,
  createdAt: '2026-11-01T10:00:00Z',
  provisioning: { drive: 'synced', chat: 'synced', mail: 'synced' },
  department: '',
  jobTitle: '',
  location: '',
  ...extra,
});
const grupo = (id: string, extra: Partial<AdminGroup> = {}) =>
  ({ id, name: id, description: '', memberCount: 0, dynamic: false, ...extra }) as AdminGroup;
const regla = (extra: Partial<AccessPolicy>): AccessPolicy => ({
  ...reglaDePlantilla('mfa_dispositivo', 'r'),
  id: 'r1',
  enabled: true,
  requireTrustedDevice: false,
  ...extra,
});

// --- Una persona --------------------------------------------------------------------

describe('dar de baja una cuenta', () => {
  const montarla = async (ultima = false) => {
    let cerradas = 0;
    await montar(
      <CerrarCuenta
        persona={persona('ana')}
        ultimaPropietaria={ultima}
        locale="es"
        onCerrada={() => cerradas++}
      >
        <p>4 sesiones</p>
      </CerrarCuenta>,
    );
    await pulsar('Cerrar la cuenta');
    return () => cerradas;
  };

  test('dice a quién y qué arrastra, y no deja seguir sin motivo', async () => {
    servidor({});
    await montarla();
    expect(texto()).toContain('¿Cerrar la cuenta ana@acme.test?');
    expect(texto()).toContain('Se cierra la cuenta de Sytue entera');
    expect(texto()).toContain('4 sesiones');
    expect(boton('Cerrar la cuenta').disabled).toBe(true);
    expect(llamadas).toHaveLength(0);
  });

  test('con motivo la cierra y dice hasta cuándo se puede restaurar', async () => {
    servidor({
      'POST /api/admin/users/ana/close': ok({ restorable_until: '2027-01-21T10:00:00Z' }),
    });
    const cerradas = await montarla();
    await escribir('cerrar-motivo', ' se fue ');
    await pulsar('Cerrar la cuenta');
    expect(hechas('POST')).toEqual([
      { clave: 'POST /api/admin/users/ana/close', cuerpo: { reason: 'se fue' } },
    ]);
    expect(cerradas()).toBe(1);
    expect(texto()).toContain('2027');
  });

  test('un 409 se explica, y el motivo escrito no se pierde', async () => {
    servidor({ 'POST /api/admin/users/ana/close': falla(409) });
    const cerradas = await montarla(true);
    await escribir('cerrar-motivo', 'se fue');
    await pulsar('Cerrar la cuenta');
    expect(texto()).toContain('Es la única cuenta propietaria');
    expect((document.getElementById('cerrar-motivo') as HTMLTextAreaElement).value).toBe('se fue');
    expect(cerradas()).toBe(0);
  });

  test('quien está en otra organización no se cierra, y se dice qué hacer', async () => {
    servidor({
      'POST /api/admin/users/ana/close': falla(409, { code: 'in_other_organization' }),
    });
    const cerradas = await montarla();
    await escribir('cerrar-motivo', 'se fue');
    await pulsar('Cerrar la cuenta');
    expect(texto()).toContain('también se usa fuera de esta organización');
    expect(texto()).toContain('Puedes quitarla de la organización');
    expect(cerradas()).toBe(0);
  });
});

test('la actividad de una persona no se da por vacía si el servicio no contesta', async () => {
  servidor({ 'GET /api/admin/audit': ok({ live: false, items: [], nextCursor: '' }) });
  await montar(<ActividadPersona userId="ana" locale="es" />);
  expect(llamadas).toHaveLength(0);
  await pulsar('Mostrar');
  expect(document.querySelector('[role="alert"]')).not.toBeNull();
  expect(texto()).not.toContain('No hay nada registrado');
  servidor({ 'GET /api/admin/audit': ok({ live: true, items: [], nextCursor: '' }) });
  await pulsar('Reintentar');
  expect(texto()).toContain('No hay nada registrado');
  expect(texto()).toContain('Entre los últimos 20 eventos');
});

describe('generar una contraseña', () => {
  const montarla = async () => {
    let valor = '';
    const pintar = () =>
      montar(<GenerarContrasena valor={valor} locale="es" onGenerada={(c) => (valor = c)} />);
    await pintar();
    await pulsar('Generar una contraseña segura');
    return () => valor;
  };
  test('cumple la longitud que pide la organización', async () => {
    servidor({ 'GET /api/admin/org/password-policy': ok({ min_length: 40 }) });
    expect((await montarla())().length).toBeGreaterThanOrEqual(40);
  });
  test('sin permiso para leer la política, también sale', async () => {
    servidor({ 'GET /api/admin/org/password-policy': falla(403) });
    expect((await montarla())()).toMatch(/^[a-z2-9]{5}(-[a-z2-9]{5}){3}$/);
  });
});

describe('reenviar una invitación', () => {
  const inv = {
    email: 'eva@fuera.test',
    role: 'admin',
    mailbox_local: 'eva.r',
    expires_at: '2026-12-30T00:00:00Z',
  } as const;
  const montarla = async () => {
    let releidas = 0;
    await montar(
      <ReenviarInvitacion
        invitacion={inv}
        locale="es"
        disabled={false}
        onHecho={async () => {
          releidas++;
        }}
      />,
    );
    await pulsar('Reenviar: eva@fuera.test');
    return () => releidas;
  };
  test('no sale nada hasta confirmarlo, y lleva el mismo rol y el mismo buzón', async () => {
    servidor({ 'POST /api/admin/invitations': () => Response.json({}, { status: 201 }) });
    const releidas = await montarla();
    expect(llamadas).toHaveLength(0);
    expect(texto()).toContain('El enlace anterior deja de valer');
    await pulsar('Reenviar');
    expect(hechas('POST')[0]?.cuerpo).toEqual({
      email: 'eva@fuera.test',
      role: 'admin',
      mailbox_local: 'eva.r',
    });
    expect(releidas()).toBe(1);
  });
  test('si el correo no salió se dice, y no como un éxito', async () => {
    servidor({ 'POST /api/admin/invitations': falla(503) });
    await montarla();
    await pulsar('Reenviar');
    expect(texto()).not.toContain('Hemos enviado un enlace nuevo');
  });
});

// --- Varias personas ----------------------------------------------------------------

describe('parar un lote', () => {
  const lote = {
    id: 'l1',
    action: 'suspend',
    status: 'ejecutando',
    total: 10,
    done: 4,
    failed: 0,
    cancel_requested: false,
    created_at: '2026-12-22T10:00:00Z',
    updated_at: '2026-12-22T10:00:01Z',
  };
  test('se confirma, se pide y se vuelve a leer cómo ha quedado', async () => {
    let parado = false;
    servidor({
      'GET /api/admin/jobs': () => Response.json({ jobs: [{ ...lote, cancel_requested: parado }] }),
      'POST /api/admin/jobs/l1': () => {
        parado = true;
        return Response.json({ ...lote, cancel_requested: true });
      },
    });
    await montar(<HistorialLotes locale="es" nombre={(id) => id} />);
    await pulsar('Mostrar');
    await pulsar('Parar');
    expect(hechas('POST')).toHaveLength(0);
    expect(texto()).toContain('4 de 10');
    await pulsar('Parar');
    expect(hechas('POST')[0]?.cuerpo).toEqual({ action: 'cancel' });
    expect(hechas('GET')).toHaveLength(2);
    expect(texto()).toContain('Parando…');
  });
  test('uno que ya había acabado no se cuenta como parado', async () => {
    servidor({
      'GET /api/admin/jobs': ok({ jobs: [lote] }),
      'POST /api/admin/jobs/l1': falla(409),
    });
    await montar(<HistorialLotes locale="es" nombre={(id) => id} />);
    await pulsar('Mostrar');
    await pulsar('Parar');
    await pulsar('Parar');
    expect(texto()).toContain('Ya había terminado');
    expect(texto()).not.toContain('Se ha pedido parar');
  });
});

describe('añadir a un grupo a las personas marcadas', () => {
  const personas = ['ana', 'luis', 'eva'].map((id) => ({ id, nombre: id }));
  const grupos = ok({ live: true, groups: [grupo('Ventas'), grupo('Regla', { dynamic: true })] });

  test('los dinámicos no se ofrecen, y lo que queda dentro se cuenta al releer', async () => {
    servidor({
      'GET /api/admin/groups': grupos,
      'POST /api/admin/groups/Ventas/members': (c) =>
        c.user_id === 'ana'
          ? Response.json({}, { status: 409 })
          : c.user_id === 'eva'
            ? Response.json({}, { status: 403 })
            : Response.json({}, { status: 201 }),
      'GET /api/admin/groups/Ventas': ok({
        members: [
          { userId: 'ana', email: '', name: '' },
          { userId: 'luis', email: '', name: '' },
        ],
      }),
    });
    await montar(<AnadirAGrupo personas={personas} locale="es" onCerrar={() => undefined} />);
    const opciones = [...document.querySelectorAll('#lote-grupo option')].map((o) => o.textContent);
    expect(opciones).toEqual(['Elige…', 'Ventas']);
    expect(boton('Añadir').disabled).toBe(true);
    await escribir('lote-grupo', 'Ventas');
    await pulsar('Añadir');
    expect(texto()).toContain('Ahora en «Ventas»: 2 de 3.');
    expect(texto()).toContain('No se ha aplicado: 1');
    expect(texto()).toContain('No tienes permiso');
  });

  test('si no se puede releer, no se afirma que estén dentro', async () => {
    servidor({
      'GET /api/admin/groups': grupos,
      'POST /api/admin/groups/Ventas/members': () => Response.json({}, { status: 201 }),
    });
    await montar(<AnadirAGrupo personas={personas} locale="es" onCerrar={() => undefined} />);
    await escribir('lote-grupo', 'Ventas');
    await pulsar('Añadir');
    expect(texto()).toContain('no hemos podido comprobar');
    expect(texto()).not.toContain('Ahora en');
  });
});

test('pegar correos en un grupo enseña antes quién entra y quién no está', async () => {
  servidor({
    'GET /api/admin/users': ok({ live: true, items: [persona('ana'), persona('luis')] }),
    'POST /api/admin/groups/g/members': () => Response.json({}, { status: 201 }),
    'GET /api/admin/groups/g': ok({
      members: [
        { userId: 'ana', email: '', name: '' },
        { userId: 'luis', email: '', name: '' },
      ],
    }),
  });
  let miembros = 0;
  await montar(
    <MiembrosEnBloque
      grupo={grupo('g')}
      miembros={[{ userId: 'ana', email: 'ana@acme.test', name: 'ana' }]}
      locale="es"
      onMiembros={(m) => (miembros = m.length)}
      onCerrar={() => undefined}
    />,
  );
  await escribir('bloque-correos', 'ana@acme.test, LUIS@acme.test\nnadie@acme.test');
  await pulsar('Siguiente');
  expect(texto()).toContain('Personas que entrarán: 1');
  expect(texto()).toContain('Ya estaban en el grupo: 1');
  expect(texto()).toContain('No están en la organización: 1');
  expect(hechas('POST')).toHaveLength(0);
  await pulsar('Añadir');
  expect(hechas('POST').map((l) => l.cuerpo.user_id)).toEqual(['luis']);
  expect(miembros).toBe(2);
});

describe('importar atributos', () => {
  const directorio = ok({
    live: true,
    items: [persona('ana', { jobTitle: 'Jefa' }), persona('luis'), persona('eva')],
  });
  const montarla = async (fichero: BlobPart) => {
    let guardadas: DirectoryUser[] = [];
    await montar(
      <ImportarAtributos
        locale="es"
        onGuardados={(p) => (guardadas = p)}
        onCerrar={() => undefined}
      />,
    );
    const input = document.querySelector<HTMLInputElement>('input[type="file"]')!;
    Object.defineProperty(input, 'files', { value: [new File([fichero], 'a.csv')] });
    await act(async () => void input.dispatchEvent(new Event('change', { bubbles: true })));
    await esperar();
    return () => guardadas;
  };

  test('enseña los cambios sin tocar a nadie, y luego dice a quién no se aplicó', async () => {
    servidor({
      'GET /api/admin/users': directorio,
      'PATCH /api/admin/users/ana/profile': (c) => Response.json(c),
      'PATCH /api/admin/users/luis/profile': falla(502),
      // Sytue ID guarda otra cosa que la pedida: no es un éxito.
      'PATCH /api/admin/users/eva/profile': ok({ department: 'Vent', title: '', location: '' }),
    });
    const guardadas = await montarla(
      'email,department\nana@acme.test,Ventas\nluis@acme.test,Ventas\neva@acme.test,Ventas\n',
    );
    expect(texto()).toContain('Personas que cambian: 3');
    expect(texto()).toContain('Departamento: — → Ventas');
    expect(hechas('PATCH')).toHaveLength(0);
    await pulsar('Aplicar (3)');
    // Va siempre el trío: el puesto que el fichero no trae se conserva.
    expect(hechas('PATCH')[0]?.cuerpo).toEqual({
      department: 'Ventas',
      title: 'Jefa',
      location: '',
    });
    expect(texto()).toContain('Hecho: 1 de 3.');
    expect(texto()).toContain('No se ha aplicado: 2');
    expect(texto()).toContain('Se ha guardado con cambios');
    // La lista se queda con lo que dice el servicio, también en la que cambió.
    expect(guardadas().map((p) => [p.id, p.department])).toEqual([
      ['ana', 'Ventas'],
      ['eva', 'Vent'],
    ]);
  });

  test('un CSV de Excel en Windows-1252 no llega roto', async () => {
    servidor({ 'GET /api/admin/users': directorio });
    const bytes = Uint8Array.from('email,location\nana@acme.test,A Coruña\n', (c) =>
      c.charCodeAt(0),
    );
    await montarla(bytes);
    expect(texto()).toContain('Ubicación: — → A Coruña');
  });

  test('si no se puede leer el directorio no se dice que nadie está en él', async () => {
    servidor({ 'GET /api/admin/users': falla(502) });
    await montarla('email,department\nana@acme.test,Ventas\n');
    expect(document.querySelector('[role="alert"]')).not.toBeNull();
    expect(texto()).not.toContain('No están en la organización');
  });
});

describe('dispositivos sin uso', () => {
  const dias = (n: number) => new Date(Date.now() - n * 86_400_000).toISOString();
  const aparato = (id: string, lastSeen: string) =>
    ({
      id,
      name: id,
      userId: 'u',
      userEmail: `${id}@acme.test`,
      trusted: true,
      current: false,
      firstSeen: lastSeen,
      lastSeen,
      lastIp: '',
    }) as unknown as Device;
  const todos = [aparato('nuevo', dias(1)), aparato('viejo', dias(100)), aparato('otro', dias(70))];
  const montarlos = () =>
    montar(<DevicesPanel locale="es" myDevices={[]} orgDevices={todos} live />);
  const casilla = (id: string) =>
    document.querySelector<HTMLInputElement>(
      `input[aria-label="Seleccionar ${id}, ${id}@acme.test"]`,
    );
  async function sinUso(n: number) {
    const sel = document.querySelector<HTMLSelectElement>(
      'select[aria-label="Cualquier último uso"]',
    )!;
    await act(async () => {
      sel.value = String(n);
      sel.dispatchEvent(new Event('change', { bubbles: true }));
    });
    await esperar();
  }

  test('solo se revocan los marcados que se ven, y se cuentan al releer', async () => {
    servidor({
      'DELETE /api/admin/devices/viejo': ok({}),
      'GET /api/admin/devices': ok({ live: true, devices: [todos[0], todos[2]] }),
    });
    await montarlos();
    await marcar(casilla('nuevo')!);
    await marcar(casilla('viejo')!);
    await sinUso(90);
    // «nuevo» sigue marcado, pero ya no está en pantalla.
    expect(casilla('nuevo')).toBeNull();
    await pulsar('Revocar (1)');
    expect(hechas('DELETE')).toHaveLength(0);
    expect(texto()).toContain('Afecta a: viejo@acme.test');
    await pulsar('Revocar');
    expect(hechas('DELETE').map((l) => l.clave)).toEqual(['DELETE /api/admin/devices/viejo']);
    expect(texto()).toContain('Hecho: 1 de 1.');
  });

  test('los que fallan se nombran y siguen en la lista', async () => {
    servidor({
      'DELETE /api/admin/devices/viejo': falla(502),
      'DELETE /api/admin/devices/otro': ok({}),
      'GET /api/admin/devices': ok({ live: true, devices: [todos[0], todos[1]] }),
    });
    await montarlos();
    await sinUso(60);
    await marcar(casilla('viejo')!);
    await marcar(casilla('otro')!);
    await pulsar('Revocar (2)');
    await pulsar('Revocar');
    expect(texto()).toContain('Hecho: 1 de 2.');
    expect(texto()).toContain('No se ha aplicado: 1');
    expect(casilla('viejo')).not.toBeNull();
    expect(casilla('otro')).toBeNull();
  });
});

// --- Grupos, reglas y permisos -------------------------------------------------------

describe('dónde se usa un grupo', () => {
  test('al borrarlo se dice qué le pasa a cada regla', async () => {
    servidor({
      'GET /api/admin/access-policies': ok({
        live: true,
        items: [regla({ name: 'Finanzas con MFA', includeGroups: ['g'] })],
      }),
    });
    await montar(<UsoDeGrupo grupo="g" borrando locale="es" />);
    expect(texto()).toContain('Finanzas con MFA');
    expect(texto()).toContain('esta regla dejará de aplicarse a nadie');
  });
  test('sin permiso para ver las reglas no se afirma que no haya ninguna', async () => {
    servidor({ 'GET /api/admin/access-policies': falla(403) });
    await montar(<UsoDeGrupo grupo="g" borrando={false} locale="es" />);
    expect(texto()).toContain('No tienes permiso para ver las reglas');
    expect(texto()).not.toContain('Ninguna regla de acceso nombra');
  });
});

describe('reglas de acceso', () => {
  const panel = (reglas: AccessPolicy[]) =>
    montar(
      <AccessPolicyPanel
        locale="es"
        policies={reglas}
        groups={[grupo('g', { name: 'Finanzas' })]}
        users={[]}
        live
      />,
    );

  test('una plantilla se abre para revisarla y se guarda apagada', async () => {
    servidor({
      'POST /api/admin/access-policies': (c) =>
        Response.json(regla({ id: 'n', name: String(c.name), enabled: false }), { status: 201 }),
    });
    await panel([]);
    await pulsar('Usar: Segundo factor en dispositivos nuevos');
    expect(llamadas).toHaveLength(0);
    const guardar = [...document.querySelectorAll('button')].find((b) =>
      /crear/i.test(b.textContent ?? ''),
    )!;
    await act(async () => guardar.click());
    await esperar();
    expect(hechas('POST')[0]?.cuerpo).toMatchObject({
      name: 'Segundo factor en dispositivos nuevos',
      enabled: false,
      require_trusted_device: true,
      action: 'require_mfa',
    });
  });

  test('el simulador dice qué regla decide, con los grupos de la persona', async () => {
    servidor({
      'GET /api/admin/users': ok({ items: [persona('ana', { mfaEnabled: false })] }),
      'GET /api/admin/users/ana/effective-access': ok({ groups: ['Finanzas'] }),
    });
    await panel([regla({ name: 'MFA a Finanzas', includeGroups: ['g'] })]);
    await pulsar('Empezar');
    await escribir('simular-persona', 'ana');
    await esperar(320);
    await act(async () =>
      [...document.querySelectorAll('button')]
        .find((b) => b.textContent?.includes('ana@acme.test'))!
        .click(),
    );
    await esperar();
    // Exige segundo factor y no lo tiene: no entra, no «se le pediría».
    expect(texto()).toContain('No entraría: hace falta un segundo factor');
    expect(texto()).toContain('Lo decide la regla «MFA a Finanzas»');
  });

  test('sin Sytue ID no ofrece a las personas de ejemplo', async () => {
    servidor({ 'GET /api/admin/users': ok({ live: false, items: [persona('ana')] }) });
    await panel([regla({})]);
    await pulsar('Empezar');
    await escribir('simular-persona', 'ana');
    await esperar(320);
    expect(hechas('GET').map((l) => l.clave)).toContain('GET /api/admin/users');
    expect(texto()).not.toContain('ana@acme.test');
  });

  test('sin saber sus grupos no se da un veredicto', async () => {
    servidor({
      'GET /api/admin/users': ok({ items: [persona('ana')] }),
      'GET /api/admin/users/ana/effective-access': falla(403),
    });
    await panel([regla({ includeGroups: ['g'] })]);
    await pulsar('Empezar');
    await escribir('simular-persona', 'ana');
    await esperar(320);
    await act(async () =>
      [...document.querySelectorAll('button')]
        .find((b) => b.textContent?.includes('ana@acme.test'))!
        .click(),
    );
    await esperar();
    expect(texto()).toContain('No tienes permiso para esto');
    expect(texto()).not.toContain('Ninguna regla lo restringe');
  });
});

describe('quién tiene cada permiso', () => {
  const roles = [
    { id: 'a', name: 'Soporte', permissions: ['users.manage'], memberCount: 1 },
    { id: 'b', name: 'RR. HH.', permissions: ['users.manage'], memberCount: 2 },
  ] as CustomRole[];
  const ver = 'Mostrar: Gestionar cuentas';

  test('una persona con dos roles sale una vez, con los dos', async () => {
    servidor({
      'GET /api/admin/roles/a': ok({
        members: [{ userId: 'u', email: 'ana@acme.test', name: '' }],
      }),
      'GET /api/admin/roles/b': ok({
        members: [{ userId: 'u', email: 'ana@acme.test', name: '' }],
      }),
    });
    await montar(<MatrizPermisos roles={roles} locale="es" />);
    await pulsar(ver);
    expect(texto().split('ana@acme.test')).toHaveLength(2);
    expect(texto()).toContain('Soporte y RR. HH.');
  });
  test('si un rol no contesta no se enseña media lista', async () => {
    servidor({
      'GET /api/admin/roles/a': ok({
        members: [{ userId: 'u', email: 'ana@acme.test', name: '' }],
      }),
      'GET /api/admin/roles/b': falla(502),
    });
    await montar(<MatrizPermisos roles={roles} locale="es" />);
    await pulsar(ver);
    expect(document.querySelector('[role="alert"]')).not.toBeNull();
    expect(texto()).not.toContain('ana@acme.test');
  });
});

describe('copiar permisos del ERP', () => {
  const props = {
    locale: 'es' as const,
    niveles: ['ninguno', 'lectura', 'usuario', 'administrador'] as const,
    modulos: [
      { clave: 'ventas', rotulo: 'Ventas', por_defecto: 'usuario' },
      { clave: 'nominas', rotulo: 'Nóminas', por_defecto: 'ninguno' },
    ],
    personas: [
      { sub: 'ana', email: 'ana@acme.test', nombre: 'Ana', roles: ['member'], modulos: {} },
      {
        sub: 'luis',
        email: 'luis@acme.test',
        nombre: 'Luis',
        roles: ['member'],
        modulos: { nominas: 'lectura' },
      },
      { sub: 'jefa', email: 'jefa@acme.test', nombre: 'Jefa', roles: ['owner'], modulos: {} },
    ],
  };
  const montarlo = () =>
    montar(<ErpPermisosPanel {...(props as unknown as Parameters<typeof ErpPermisosPanel>[0])} />);

  test('no ofrece a quien administra, y no guarda nada por su cuenta', async () => {
    servidor({ 'PUT /api/admin/erp-permisos': ok({}) });
    await montarlo();
    const de = [...document.querySelectorAll('#erp-copiar option')].map((o) => o.textContent);
    expect(de).toEqual(['Elige…', 'Luis · luis@acme.test']);
    await escribir('erp-copiar', 'luis');
    expect(texto()).toContain('Módulos que cambian: 1');
    expect(document.querySelector<HTMLSelectElement>('select[aria-label="Nóminas"]')!.value).toBe(
      'lectura',
    );
    expect(llamadas).toHaveLength(0);
    await pulsar('Guardar');
    expect(hechas('PUT')[0]?.cuerpo).toMatchObject({
      sub: 'ana',
      modulos: { ventas: 'usuario', nominas: 'lectura' },
    });
  });

  test('sin red se dice y el botón vuelve a servir; irse con cambios pregunta', async () => {
    globalThis.fetch = (() => Promise.reject(new Error('sin red'))) as unknown as typeof fetch;
    await montarlo();
    await escribir('erp-copiar', 'luis');
    await pulsar('Guardar');
    expect(boton('Guardar').disabled).toBe(false);
    await act(async () =>
      [...document.querySelectorAll('button')]
        .find((b) => b.textContent?.includes('luis@acme.test'))!
        .click(),
    );
    await esperar();
    expect(texto()).toContain('¿Descartar los cambios?');
    // La tabla sigue siendo la de Ana hasta que se confirme.
    expect(texto()).toContain('Los cambios de Ana no se han guardado');
  });
});

// --- Aplicaciones, auditoría y registros ----------------------------------------------

describe('editar una app SAML', () => {
  const sp = {
    id: 's1',
    name: 'Gastos',
    entityId: 'urn:gastos',
    acsUrl: 'https://gastos.test/acs',
    certPem: '',
    nameIdFormat: 'urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress',
    attrs: {},
    idpInitiated: false,
    relayState: '',
    enabled: true,
  } as unknown as SamlSp;

  test('avisa de que puede cortar el acceso y manda solo lo tocado', async () => {
    servidor({ 'PATCH /api/admin/apps/saml-sps/s1': ok({ ...sp, acsUrl: 'https://n.test/acs' }) });
    let guardado: SamlSp | null = null;
    await montar(
      <EditarSamlSp
        sp={sp}
        locale="es"
        onGuardado={(x) => (guardado = x)}
        onCerrar={() => undefined}
      />,
    );
    expect(boton('Guardar').disabled).toBe(true);
    await escribir('editar-sp-acsUrl', 'http://n.test/acs');
    expect(boton('Guardar').disabled).toBe(true);
    await escribir('editar-sp-acsUrl', 'https://n.test/acs');
    expect(texto()).toContain('nadie podrá entrar');
    await pulsar('Guardar');
    expect(hechas('PATCH')[0]?.cuerpo).toEqual({ acs_url: 'https://n.test/acs' });
    expect(guardado!.acsUrl).toBe('https://n.test/acs');
  });

  test('un rechazo se queda en el diálogo con lo escrito', async () => {
    servidor({ 'PATCH /api/admin/apps/saml-sps/s1': falla(409) });
    await montar(
      <EditarSamlSp sp={sp} locale="es" onGuardado={() => undefined} onCerrar={() => undefined} />,
    );
    await escribir('editar-sp-entityId', 'urn:repetido');
    await pulsar('Guardar');
    expect(document.querySelector('[role="alert"]')).not.toBeNull();
    expect((document.getElementById('editar-sp-entityId') as HTMLInputElement).value).toBe(
      'urn:repetido',
    );
  });
});

test('un evento de auditoría se abre entero y lleva a lo demás de esa persona', async () => {
  const evento = {
    ts: '2026-12-22T10:00:00Z',
    service: 'id',
    actor: 'ana@acme.test',
    action: 'user.login',
    target: 'ana',
    detail: { ip: '203.0.113.7', amr: ['pwd'] },
  };
  servidor({ 'GET /api/admin/siem-audit': ok({ records: [evento], sources: [], nextCursor: '' }) });
  await conMedidas(() => abrirEvento(evento));
});

async function abrirEvento(evento: Record<string, unknown>) {
  await montar(
    <UnifiedAuditPanel
      {...({
        locale: 'es',
        records: [evento],
        sources: [],
        nextCursor: '',
        live: true,
      } as unknown as Parameters<typeof UnifiedAuditPanel>[0])}
    />,
  );
  const fila = [...document.querySelectorAll<HTMLButtonElement>('button[aria-haspopup]')].find(
    (b) => b.textContent?.includes('user.login'),
  );
  if (!fila) throw new Error('la lista no ha pintado la fila');
  await act(async () => fila.click());
  await esperar();
  expect(texto()).toContain('Detalle del evento');
  expect(texto()).toContain('203.0.113.7');
  expect(texto()).toContain('["pwd"]');
  await pulsar('Más de esta persona');
  expect(texto()).not.toContain('Detalle del evento');
  expect(llamadas).toHaveLength(1);
}

test('el historial de elevaciones sale en el CSV con quién lo decidió', async () => {
  const a = {
    id: '1',
    userEmail: 'ana@acme.test',
    userName: 'Ana',
    roleName: 'Soporte',
    effectiveStatus: 'expired',
    justification: '=cmd()',
    durationMinutes: 30,
    requestedAt: '2026-12-01T10:00:00Z',
    approvedByEmail: 'jefa@acme.test',
  } as PimActivation;
  await montar(
    <HistorialElevaciones
      activaciones={[a]}
      estado={() => ({ tono: 'neutral', texto: 'Caducada' })}
      locale="es"
    />,
  );
  expect(texto()).toContain('Decisión de jefa@acme.test');
  await pulsar('Exportar CSV');
  const salida = await csv;
  expect(salida).toContain('jefa@acme.test');
  expect(salida).toContain("'=cmd()");
});

describe('el registro RGPD en CSV', () => {
  const inicial = { requests: [], summary: { open: 0, overdue: 0 } };
  test('pide el registro entero, no lo filtrado', async () => {
    servidor({
      'GET /api/admin/privacy/requests': (_c, url) =>
        Response.json({
          ...inicial,
          requests: url.search
            ? []
            : [{ id: 's1', subject_email: 'eva@fuera.test', kind: 'access' }],
        }),
    });
    await montar(<PrivacyPanel locale="es" personas={[]} inicial={inicial} />);
    await pulsar('Exportar CSV');
    expect(await csv).toContain('eva@fuera.test');
  });
  test('si no contesta no se baja un fichero vacío', async () => {
    servidor({ 'GET /api/admin/privacy/requests': falla(502) });
    await montar(<PrivacyPanel locale="es" personas={[]} inicial={inicial} />);
    await pulsar('Exportar CSV');
    expect(csv).toBeNull();
    expect(texto()).toContain('No se pudo cargar');
  });
});

test('las direcciones se buscan sin tildes y el CSV solo se ofrece a administración', async () => {
  const items = [
    { address: 'facturas@acme.test', primary: false, userId: 'u', name: 'Íñigo', email: 'i@a.b' },
    { address: 'ana@acme.test', primary: true, userId: 'a', name: 'Ana', email: 'a@a.b' },
  ];
  servidor({ 'GET /api/admin/mailboxes/directory': ok({ items }) });
  await montar(
    <DirectorioDirecciones locale="es" puedeExportar={false} onCerrar={() => undefined} />,
  );
  expect(texto()).toContain('2 de 2');
  expect(texto()).not.toContain('Exportar CSV');
  const buscador = document.querySelector<HTMLInputElement>('input[type="search"]')!;
  await act(async () => {
    buscador.value = 'inigo';
    buscador.dispatchEvent(new Event('input', { bubbles: true }));
  });
  expect(texto()).toContain('1 de 2');
  expect(texto()).toContain('facturas@acme.test');
  expect(texto()).not.toContain('ana@acme.test');
});

test('el estado de seguridad no llama «bien» a lo que no sabe', async () => {
  await montar(
    <EstadoSeguridad
      locale="es"
      filas={[
        { id: 'segundo_factor', estado: 'revisar', cuenta: 3 },
        { id: 'sso', estado: 'sin_datos', cuenta: 0 },
      ]}
    />,
  );
  expect(texto()).toContain('Personas: 3');
  expect(texto()).toContain('Sin datos');
  const enlaces = [...document.querySelectorAll('a')].map((a) => a.getAttribute('href'));
  expect(enlaces[0]).toEndWith('/users?filter=without_mfa');
});

// --- Enganchadas en sus pantallas -----------------------------------------------------

describe('en el directorio', () => {
  const rutas = {
    'GET /api/admin/users/ana/impact': ok({ last_owner: false }),
    'GET /api/admin/groups': ok({ live: true, groups: [grupo('Ventas')] }),
  };

  test('con personas marcadas se pueden añadir a un grupo; si alguna falla, siguen marcadas', async () => {
    servidor({
      ...rutas,
      'POST /api/admin/groups/Ventas/members': (c) =>
        Response.json({}, { status: c.user_id === 'ana' ? 201 : 502 }),
      'GET /api/admin/groups/Ventas': ok({ members: [{ userId: 'ana', email: '', name: '' }] }),
    });
    await conMedidas(async () => {
      await montar(
        <UsersPanel
          locale="es"
          users={[persona('ana'), persona('luis')]}
          tenants={[]}
          nextCursor=""
        />,
      );
      const casillas = [
        ...document.querySelectorAll<HTMLInputElement>('[role="listitem"] input[type="checkbox"]'),
      ];
      expect(casillas).toHaveLength(2);
      for (const c of casillas) await marcar(c);
      await pulsar('Añadir a un grupo');
      expect(texto()).toContain('Grupo (personas elegidas: 2)');
      await escribir('lote-grupo', 'Ventas');
      await pulsar('Añadir');
      expect(texto()).toContain('Ahora en «Ventas»: 1 de 2.');
      expect(texto()).toContain('No se ha aplicado: 1');
      await pulsar('Cerrar');
      expect(() => boton('Añadir a un grupo')).not.toThrow();
    });
  });

  test('dar de baja la quita de la lista y vuelve a pedir las recuperables', async () => {
    servidor({
      ...rutas,
      'POST /api/admin/users/ana/close': ok({ restorable_until: '2027-01-21T10:00:00Z' }),
    });
    await conMedidas(async () => {
      await montar(
        <UsersPanel
          locale="es"
          users={[persona('ana'), persona('luis')]}
          tenants={[]}
          nextCursor=""
        />,
      );
      const abrir = [...document.querySelectorAll<HTMLButtonElement>('button[aria-label]')].find(
        (b) => /ana/.test(b.getAttribute('aria-label') ?? ''),
      )!;
      await act(async () => abrir.click());
      await esperar();
      await pulsar('Cerrar la cuenta');
      await escribir('cerrar-motivo', 'se fue');
      const antes = llamadas.filter((l) => l.clave.includes('closed')).length;
      await pulsar('Cerrar la cuenta');
      expect(document.querySelectorAll('[role="listitem"]')).toHaveLength(1);
      expect(llamadas.filter((l) => l.clave.includes('closed')).length).toBeGreaterThan(antes);
    });
  });

  test('las direcciones solo se bajan desde una cuenta de administración', async () => {
    const items = [
      { address: 'ana@acme.test', primary: true, userId: 'ana', name: 'Ana', email: 'a@b.c' },
    ];
    servidor({ ...rutas, 'GET /api/admin/mailboxes/directory': ok({ items }) });
    for (const esAdministracion of [false, true]) {
      await montar(
        <UsersPanel
          locale="es"
          users={[]}
          tenants={[]}
          nextCursor=""
          esAdministracion={esAdministracion}
        />,
      );
      await pulsar('Direcciones y alias');
      expect(texto().includes('con el nombre y el correo de quien las recibe')).toBe(
        esAdministracion,
      );
      await act(async () => render(null, host!));
      document.body.innerHTML = '';
    }
  });
});

test('antes de borrar un grupo se ve a qué reglas afecta', async () => {
  servidor({
    'GET /api/admin/groups/g': ok({ members: [] }),
    'GET /api/admin/access-policies': ok({
      live: true,
      items: [regla({ name: 'Finanzas con MFA', includeGroups: ['g'] })],
    }),
  });
  await montar(<GroupsPanel locale="es" groups={[grupo('g', { name: 'Finanzas' })]} users={[]} />);
  await act(async () =>
    [...document.querySelectorAll('button')]
      .find((b) => b.textContent?.includes('Finanzas'))!
      .click(),
  );
  await esperar();
  expect(texto()).toContain('Finanzas con MFA');
  expect(texto()).not.toContain('dejará de aplicarse a nadie');
  await pulsar('Eliminar grupo');
  expect(texto()).toContain('dejará de aplicarse a nadie');
  expect(hechas('DELETE')).toHaveLength(0);
});

describe('el registro de retenciones en CSV', () => {
  const retencion = {
    service: 'mail',
    subject: 'ana',
    orgWide: false,
    reason: 'pleito, 2026',
    case: 'C-1',
    active: false,
    createdAt: '2026-01-01T00:00:00Z',
    createdBy: 'jefa',
    releasedAt: '2026-06-01T00:00:00Z',
    releasedBy: 'jefa',
  };
  const panel = () =>
    montar(
      <CompliancePanel
        locale="es"
        users={[persona('ana')]}
        holds={[]}
        mailLive
        driveLive
        notesLive
      />,
    );

  test('lleva también las liberadas, y dice qué servicio no ha contestado', async () => {
    let consulta = '';
    servidor({
      'GET /api/admin/compliance/legal-holds': (_c, url) => {
        consulta = url.search;
        return Response.json({
          mail: { ok: true, data: [retencion] },
          drive: { ok: true, data: [] },
          notes: { ok: false },
        });
      },
    });
    await panel();
    await pulsar('Exportar CSV');
    expect(consulta).toBe('?include_released=true');
    const salida = await csv;
    expect(salida).toContain('ana@acme.test');
    expect(salida).toContain('"pleito, 2026"');
    expect(texto()).toContain('no han contestado Notepads');
  });

  test('si no contesta ninguno no se baja nada', async () => {
    servidor({ 'GET /api/admin/compliance/legal-holds': ok({ mail: { ok: false } }) });
    await panel();
    await pulsar('Exportar CSV');
    expect(csv).toBeNull();
  });
});
