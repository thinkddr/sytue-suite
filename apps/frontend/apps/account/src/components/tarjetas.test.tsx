/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LO IRREVERSIBLE DE MI CUENTA, CON EL SERVIDOR SIMULADO.
 *
 * Cerrar sesiones, olvidar un dispositivo, revocar una contraseña de aplicación,
 * quitar una passkey y pedir códigos nuevos no tienen vuelta atrás. Aquí se vigila:
 *
 * - que cada una PREGUNTA antes, diciendo qué pasa y con el nombre de lo que toca, y
 *   que «Cancelar» no manda nada;
 * - que si el servidor contesta 500 la tarjeta lo dice (antes se releía la lista y
 *   no se decía nada);
 * - que la carga pinta filas fantasma y el fallo de carga trae «Reintentar»;
 * - que cada aspa tiene su propio nombre accesible y el anillo de foco de la suite.
 *
 * Vistos en ROJO con las tarjetas de antes: sin diálogo el DELETE salía al primer
 * clic, el 500 no dejaba rastro y las aspas se llamaban todas igual.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeEach, describe, expect, spyOn, test } from 'bun:test';
import { render, type ComponentChild } from 'preact';
import { act } from 'preact/test-utils';
import { useT as traductor } from '../i18n/index.js';
import { catalogs } from '@sytue/i18n';
import { en } from '../i18n/messages/en.js';
import { es } from '../i18n/messages/es.js';
import { olvidarLecturas } from '../lib/primeraLectura.js';

// El botón de volver a entrar es el de la shell (`VolverAEntrar`), con el texto del
// catálogo común: buscarlo por el de Mi cuenta solo casaba porque en inglés coinciden.
const comun = catalogs.en;

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register({ url: 'https://id.sytue.test/account/' });
const fetchOriginal = globalThis.fetch;

const { SesionesCard } = await import('./SesionesCard.js');
const { DispositivosCard } = await import('./DispositivosCard.js');
const { AppPasswordsCard } = await import('./AppPasswordsCard.js');
const { SeguridadCard } = await import('./SeguridadCard.js');
const { RubricaCard } = await import('./RubricaCard.js');

const t = traductor('en');

/** Lo que contesta el servidor simulado: `"MÉTODO /ruta"` → [estado, cuerpo]. */
type Respuestas = Record<string, [number, unknown]>;
let respuestas: Respuestas = {};
let pedidas: string[] = [];

beforeEach(() => {
  pedidas = [];
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const clave = `${init?.method ?? 'GET'} ${String(input)}`;
    pedidas.push(clave);
    const [estado, cuerpo] = respuestas[clave] ?? [404, { error: 'not_found' }];
    return new Response(JSON.stringify(cuerpo), {
      status: estado,
      headers: { 'content-type': 'application/json' },
    });
  }) as unknown as typeof fetch;
});

afterEach(() => {
  act(() => render(null, document.body));
  document.body.innerHTML = '';
  globalThis.fetch = fetchOriginal;
  respuestas = {};
  olvidarLecturas();
});

afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

async function esperar(cond: () => boolean): Promise<void> {
  for (let i = 0; i < 50 && !cond(); i++) {
    await act(async () => {
      await new Promise((r) => setTimeout(r, 5));
    });
  }
  expect(cond()).toBe(true);
}

async function montar(arbol: ComponentChild): Promise<void> {
  await act(async () => {
    render(arbol, document.body);
  });
}

const botonPorNombre = (nombre: string): HTMLButtonElement | undefined =>
  [...document.querySelectorAll<HTMLButtonElement>('button')].find(
    (b) => b.getAttribute('aria-label') === nombre || b.textContent?.trim() === nombre,
  );

const dialogo = (): HTMLElement | null => document.querySelector('[role="dialog"]');

/** Pulsa un botón del diálogo de confirmación por su texto. */
async function contestar(texto: string): Promise<void> {
  const b = [...(dialogo()?.querySelectorAll<HTMLButtonElement>('button') ?? [])].find(
    (x) => x.textContent?.trim() === texto,
  );
  expect(b).toBeDefined();
  await act(async () => {
    b!.click();
  });
}

async function pulsar(nombre: string): Promise<void> {
  const b = botonPorNombre(nombre);
  expect(b).toBeDefined();
  await act(async () => {
    b!.click();
  });
  await esperar(() => dialogo() !== null);
}

const alertas = (): string[] =>
  [...document.querySelectorAll('[role="alert"]')].map((a) => a.textContent ?? '');

const borrados = (): string[] => pedidas.filter((p) => p.startsWith('DELETE'));

describe('sesiones', () => {
  const hace = (min: number) => new Date(Date.now() - min * 60_000).toISOString();
  const SESIONES = {
    sessions: [
      {
        id: 's1',
        ip: '10.0.0.1',
        user_agent: 'UA1',
        device: 'Firefox on Linux',
        auth_time: hace(3),
        expires_at: '',
        current: true,
      },
      {
        id: 's2',
        ip: '10.0.0.2',
        user_agent: 'UA2',
        device: 'Safari on iPhone',
        auth_time: hace(90),
        expires_at: '',
        current: false,
      },
      {
        id: 's3',
        ip: '10.0.0.3',
        user_agent: 'UA3',
        device: 'Edge on Windows',
        auth_time: hace(30),
        expires_at: '',
        current: false,
      },
    ],
  };

  test('mientras carga hay filas fantasma, y luego cada aspa dice qué sesión cierra', async () => {
    let soltar!: () => void;
    const listo = new Promise<void>((r) => (soltar = r));
    const base = globalThis.fetch;
    globalThis.fetch = (async (i: RequestInfo | URL, o?: RequestInit) => {
      await listo;
      return base(i, o);
    }) as unknown as typeof fetch;
    respuestas['GET /api/sessions'] = [200, SESIONES];
    await montar(<SesionesCard t={t} locale="en" />);

    const cargando = document.querySelector('[aria-busy="true"]');
    expect(cargando?.getAttribute('aria-label')).toBe(en['common.loading']);
    expect(cargando?.querySelectorAll('[data-fila-cargando]').length).toBeGreaterThan(0);

    soltar();
    await esperar(() => document.body.textContent?.includes('Safari on iPhone') ?? false);
    expect(document.querySelector('[aria-busy="true"]')).toBeNull();

    const aspas = ['Safari on iPhone', 'Edge on Windows'].map((d) =>
      botonPorNombre(t('sessions.close_named', { device: d })),
    );
    expect(aspas.every(Boolean)).toBe(true);
    // El anillo de foco canónico, que el `<button class="p-1">` de antes no traía.
    expect(aspas.every((b) => b!.className.includes('sytue-focus-ring'))).toBe(true);
    // La actual no lleva aspa.
    expect(
      botonPorNombre(t('sessions.close_named', { device: 'Firefox on Linux' })),
    ).toBeUndefined();
    // Cuándo se inició cada sesión (`auth_time`).
    expect(document.body.textContent).toContain(t('sessions.signed_in', { time: '' }).trim());
  });

  test('cerrar una pregunta nombrando el dispositivo; cancelar no manda nada', async () => {
    respuestas['GET /api/sessions'] = [200, SESIONES];
    respuestas['DELETE /api/sessions/s2'] = [200, {}];
    await montar(<SesionesCard t={t} locale="en" />);
    await esperar(
      () => !!botonPorNombre(t('sessions.close_named', { device: 'Safari on iPhone' })),
    );

    await pulsar(t('sessions.close_named', { device: 'Safari on iPhone' }));
    expect(dialogo()?.textContent).toContain(
      t('sessions.close_one_confirm', { device: 'Safari on iPhone' }),
    );
    await contestar(en['common.cancel']);
    await esperar(() => dialogo() === null);
    expect(borrados()).toEqual([]);

    await pulsar(t('sessions.close_named', { device: 'Safari on iPhone' }));
    await contestar(en['sessions.close_one']);
    await esperar(() => borrados().length === 1);
    expect(borrados()).toEqual(['DELETE /api/sessions/s2']);
    expect(alertas()).toEqual([]);
  });

  test('si el servidor falla al cerrar, la tarjeta lo dice', async () => {
    respuestas['GET /api/sessions'] = [200, SESIONES];
    respuestas['DELETE /api/sessions/s3'] = [500, { error: 'internal' }];
    await montar(<SesionesCard t={t} locale="en" />);
    await esperar(() => !!botonPorNombre(t('sessions.close_named', { device: 'Edge on Windows' })));

    await pulsar(t('sessions.close_named', { device: 'Edge on Windows' }));
    await contestar(en['sessions.close_one']);
    await esperar(() => alertas().includes(en['security.failed']));
  });

  test('«Cerrar todas» avisa de que esta también se cierra', async () => {
    respuestas['GET /api/sessions'] = [200, SESIONES];
    respuestas['DELETE /api/sessions'] = [200, {}];
    await montar(<SesionesCard t={t} locale="en" />);
    await esperar(() => !!botonPorNombre(en['sessions.close_others']));

    await pulsar(en['sessions.close_others']);
    expect(dialogo()?.textContent).toContain(en['sessions.close_all_confirm']);
    await contestar(en['common.cancel']);
    expect(borrados()).toEqual([]);

    await pulsar(en['sessions.close_others']);
    await contestar(en['sessions.close_others']);
    await esperar(() => borrados().length === 1);
    expect(borrados()).toEqual(['DELETE /api/sessions']);
  });

  test('un fallo de carga trae «Reintentar», y reintentar carga la lista', async () => {
    respuestas['GET /api/sessions'] = [500, { error: 'internal' }];
    await montar(<SesionesCard t={t} locale="en" />);
    await esperar(() => alertas().some((a) => a.includes(en['sessions.failed'])));

    respuestas['GET /api/sessions'] = [200, SESIONES];
    await act(async () => {
      botonPorNombre(en['common.retry'])!.click();
    });
    await esperar(() => document.body.textContent?.includes('Safari on iPhone') ?? false);
    expect(alertas()).toEqual([]);
  });
});

describe('dispositivos', () => {
  const EQUIPOS = {
    devices: [
      {
        id: 'd1',
        name: 'Work laptop',
        user_agent: 'UA',
        trusted: true,
        last_seen: '',
        last_ip: '',
        current: false,
      },
      {
        id: 'd2',
        name: 'Old phone',
        user_agent: 'UA',
        trusted: false,
        last_seen: '',
        last_ip: '',
        current: false,
      },
    ],
  };

  test('olvidar pregunta, cancelar no manda nada, y un 500 se dice', async () => {
    respuestas['GET /api/devices'] = [200, EQUIPOS];
    respuestas['DELETE /api/devices/d2'] = [500, { error: 'internal' }];
    await montar(<DispositivosCard t={t} locale="en" />);
    await esperar(() => !!botonPorNombre(t('devices.forget_named', { device: 'Old phone' })));
    // Nombres distintos para cada aspa.
    expect(botonPorNombre(t('devices.forget_named', { device: 'Work laptop' }))).toBeDefined();

    await pulsar(t('devices.forget_named', { device: 'Old phone' }));
    expect(dialogo()?.textContent).toContain(t('devices.forget_confirm', { device: 'Old phone' }));
    await contestar(en['common.cancel']);
    expect(borrados()).toEqual([]);

    await pulsar(t('devices.forget_named', { device: 'Old phone' }));
    await contestar(en['devices.forget']);
    await esperar(() => alertas().includes(en['security.failed']));
    expect(borrados()).toEqual(['DELETE /api/devices/d2']);
  });

  test('un fallo de carga trae «Reintentar»', async () => {
    respuestas['GET /api/devices'] = [503, {}];
    await montar(<DispositivosCard t={t} locale="en" />);
    await esperar(() => alertas().some((a) => a.includes(en['devices.failed'])));
    expect(botonPorNombre(en['common.retry'])).toBeDefined();
  });

  test('el botón de confiar envuelve texto largo en 320px', async () => {
    respuestas['GET /api/devices'] = [200, { devices: [] }];
    await montar(<DispositivosCard t={t} locale="en" />);
    await esperar(() => !!botonPorNombre(en['devices.trust']));
    const btn = botonPorNombre(en['devices.trust'])!;
    expect(btn.className).toContain('whitespace-normal');
    expect(btn.className).not.toContain('whitespace-nowrap');
  });
});

describe('contraseñas de aplicación', () => {
  const LISTA = {
    app_passwords: [{ id: 'a1', label: 'Thunderbird', created_at: '2026-10-01T00:00:00Z' }],
  };

  test('revocar pregunta con el nombre; cancelar no manda nada; ok revoca', async () => {
    respuestas['GET /api/app-passwords'] = [200, LISTA];
    respuestas['DELETE /api/app-passwords/a1'] = [200, {}];
    await montar(<AppPasswordsCard t={t} locale="en" />);
    const nombre = t('app_passwords.revoke_named', { label: 'Thunderbird' });
    await esperar(() => !!botonPorNombre(nombre));

    await pulsar(nombre);
    expect(dialogo()?.textContent).toContain(
      t('app_passwords.revoke_confirm', { label: 'Thunderbird' }),
    );
    await contestar(en['common.cancel']);
    expect(borrados()).toEqual([]);

    await pulsar(nombre);
    await contestar(en['app_passwords.revoke']);
    await esperar(() => borrados().length === 1);
    expect(alertas()).toEqual([]);
  });

  test('un 500 al revocar se dice, y no como un fallo de carga', async () => {
    respuestas['GET /api/app-passwords'] = [200, LISTA];
    respuestas['DELETE /api/app-passwords/a1'] = [500, {}];
    await montar(<AppPasswordsCard t={t} locale="en" />);
    const nombre = t('app_passwords.revoke_named', { label: 'Thunderbird' });
    await esperar(() => !!botonPorNombre(nombre));

    await pulsar(nombre);
    await contestar(en['app_passwords.revoke']);
    await esperar(() => alertas().includes(en['security.failed']));
    expect(alertas().some((a) => a.includes(en['app_passwords.failed']))).toBe(false);
  });

  // Crear una pide haberse identificado hace menos de cinco minutos
  // (`app_password_reauth`, D21): entra en el correo sin segundo factor. Con una
  // sesión de hace horas la tarjeta no dice «no se ha podido», sino el motivo y el
  // botón de volver a entrar, con `reauth=1` y de vuelta a esta página.
  // VISTO EN ROJO (2026-12-13): sin el código en la lista de `pideVolverAEntrar`, la
  // tarjeta decía «no se ha podido» y no había botón de volver a entrar.
  test('crear una con la sesión vieja manda a volver a entrar', async () => {
    respuestas['GET /api/app-passwords'] = [200, { app_passwords: [] }];
    respuestas['POST /api/app-passwords'] = [
      403,
      {
        error: {
          code: 'app_password_reauth',
          message: 'Creating an app password needs a fresh sign-in.',
        },
      },
    ];
    await montar(<AppPasswordsCard t={t} locale="en" />);
    await esperar(() => !!document.querySelector('form'));

    await act(async () => {
      document.querySelector('form')!.requestSubmit();
    });
    await esperar(() => alertas().some((a) => a.includes(en['app_passwords.reautenticar'])));
    expect(alertas().some((a) => a.includes(en['security.failed']))).toBe(false);
    const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
    try {
      const volver = botonPorNombre(comun['session.signInAgain']);
      expect(volver).toBeDefined();
      await act(async () => {
        volver!.click();
      });
      expect(ir).toHaveBeenCalledTimes(1);
      const destino = new URL(String(ir.mock.calls[0]![0]), window.location.origin);
      expect(destino.pathname.endsWith('/auth/login')).toBe(true);
      expect(destino.searchParams.get('reauth')).toBe('1');
      expect(destino.searchParams.get('returnTo')).toBe(window.location.pathname);
    } finally {
      ir.mockRestore();
    }
  });
});

describe('seguridad', () => {
  /** Los puntos de la lista de requisitos: clave → cumplido. */
  const requisitos = (): Record<string, boolean> =>
    Object.fromEntries(
      [...document.querySelectorAll<HTMLElement>('[data-requisito]')].map((li) => [
        li.dataset['requisito'],
        li.dataset['cumplido'] === 'si',
      ]),
    );

  async function escribir(id: string, valor: string): Promise<void> {
    const campo = document.getElementById(id) as HTMLInputElement;
    await act(async () => {
      campo.value = valor;
      campo.dispatchEvent(new Event('input', { bubbles: true }));
    });
  }

  test('enseña los requisitos de /me y los marca mientras se escribe', async () => {
    respuestas['GET /api/me'] = [
      200,
      { mfa_enabled: false, password_policy: { min_length: 14, require_complexity: true } },
    ];
    respuestas['GET /api/passkeys'] = [200, { credentials: [] }];
    await montar(<SeguridadCard t={t} />);
    await esperar(() => Object.keys(requisitos()).length > 0);

    // Visibles ANTES de escribir nada, con la cifra de la política y todo pendiente.
    const lista = document.getElementById('pwd-requisitos');
    expect(lista?.textContent).toContain(t('security.password.req_length', { count: 14 }));
    expect(lista?.textContent).toContain(en['security.password.req_complexity']);
    expect(requisitos()).toEqual({ length: false, complexity: false, different: false });
    // El campo la enlaza, para que un lector de pantalla la lea al entrar.
    expect(document.getElementById('pwd-nueva')?.getAttribute('aria-describedby')).toBe(
      'pwd-requisitos',
    );

    await escribir('pwd-actual', 'la-de-antes-123');
    await escribir('pwd-nueva', 'solo-letras-largas');
    expect(requisitos()).toEqual({ length: true, complexity: false, different: true });
    // Con algo pendiente no se manda: el servidor lo rechazaría igual.
    expect(botonPorNombre(en['security.password.submit'])?.disabled).toBe(true);

    await escribir('pwd-nueva', 'letras-y-numero-7');
    expect(requisitos()).toEqual({ length: true, complexity: true, different: true });
    expect(botonPorNombre(en['security.password.submit'])?.disabled).toBe(false);
  });

  test('sin política en /me no pinta lista ni bloquea el envío', async () => {
    respuestas['GET /api/me'] = [200, { mfa_enabled: false }];
    respuestas['GET /api/passkeys'] = [200, { credentials: [] }];
    await montar(<SeguridadCard t={t} />);
    // Esperar a que /me haya llegado: la tarjeta ya sabe que no hay dos pasos.
    await esperar(() => document.body.textContent?.includes(en['security.mfa.off']) ?? false);
    await escribir('pwd-actual', 'actual');
    await escribir('pwd-nueva', 'x');
    expect(document.getElementById('pwd-requisitos')).toBeNull();
    expect(document.getElementById('pwd-nueva')?.hasAttribute('aria-describedby')).toBe(false);
    expect(botonPorNombre(en['security.password.submit'])?.disabled).toBe(false);
  });

  test('quitar una passkey pregunta, nombrándola', async () => {
    respuestas['GET /api/me'] = [200, { mfa_enabled: false }];
    respuestas['GET /api/passkeys'] = [200, { credentials: [{ id: 'k1', name: 'YubiKey' }] }];
    respuestas['DELETE /api/passkeys/k1'] = [204, {}];
    await montar(<SeguridadCard t={t} />);
    const nombre = t('security.passkeys.remove_named', { name: 'YubiKey' });
    await esperar(() => !!botonPorNombre(nombre));

    await pulsar(nombre);
    expect(dialogo()?.textContent).toContain(
      t('security.passkeys.remove_confirm', { name: 'YubiKey' }),
    );
    await contestar(en['common.cancel']);
    expect(borrados()).toEqual([]);

    await pulsar(nombre);
    await contestar(en['security.passkeys.remove']);
    await esperar(() => borrados().length === 1);
    expect(borrados()).toEqual(['DELETE /api/passkeys/k1']);
  });

  test('quitar una passkey sin red lo dice, en vez de callar', async () => {
    respuestas['GET /api/me'] = [200, { mfa_enabled: false }];
    respuestas['GET /api/passkeys'] = [200, { credentials: [{ id: 'k1', name: 'YubiKey' }] }];
    const simulado = globalThis.fetch;
    globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method === 'DELETE') throw new TypeError('Failed to fetch');
      return simulado(input, init);
    }) as unknown as typeof fetch;
    await montar(<SeguridadCard t={t} />);
    const nombre = t('security.passkeys.remove_named', { name: 'YubiKey' });
    await esperar(() => !!botonPorNombre(nombre));

    await pulsar(nombre);
    await contestar(en['security.passkeys.remove']);
    await esperar(() => alertas().some((a) => a.includes(en['security.failed'])));
  });

  // Quitar una passkey pide haberse identificado hace menos de cinco minutos
  // (`passkey_reauth`). Con una sesión de hace días eso NO es «no se ha podido»:
  // la tarjeta lo dice y ofrece volver a entrar, con `reauth=1` para que Sytue ID
  // pida identificarse aunque la sesión SSO siga viva, y de vuelta a esta página.
  // VISTO EN ROJO (2026-12-06): la tarjeta no decía nada del motivo ni ofrecía volver a entrar.
  test('quitar una passkey con la sesión vieja manda a volver a entrar', async () => {
    respuestas['GET /api/me'] = [200, { mfa_enabled: false }];
    respuestas['GET /api/passkeys'] = [200, { credentials: [{ id: 'k1', name: 'YubiKey' }] }];
    respuestas['DELETE /api/passkeys/k1'] = [
      403,
      {
        error: {
          code: 'passkey_reauth',
          message: 'Adding or removing a passkey needs a fresh sign-in.',
        },
      },
    ];
    await montar(<SeguridadCard t={t} />);
    const nombre = t('security.passkeys.remove_named', { name: 'YubiKey' });
    await esperar(() => !!botonPorNombre(nombre));

    await pulsar(nombre);
    await contestar(en['security.passkeys.remove']);
    await esperar(() => alertas().some((a) => a.includes(en['security.passkeys.reautenticar'])));
    const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
    try {
      const volver = botonPorNombre(comun['session.signInAgain']);
      expect(volver).toBeDefined();
      await act(async () => {
        volver!.click();
      });
      expect(ir).toHaveBeenCalledTimes(1);
      const destino = new URL(String(ir.mock.calls[0]![0]), window.location.origin);
      expect(destino.pathname.endsWith('/auth/login')).toBe(true);
      expect(destino.searchParams.get('reauth')).toBe('1');
      expect(destino.searchParams.get('returnTo')).toBe(window.location.pathname);
    } finally {
      ir.mockRestore();
    }
  });

  // Sacar códigos de recuperación nuevos pide haberse identificado hace poco
  // (`mfa_reauth`): con una sesión vieja robada daban el código con el que el paso del
  // segundo factor abre una sesión fresca. La tarjeta lo dice junto al botón y ofrece
  // volver a entrar, como con las passkeys; los botones no se quedan bloqueados.
  // VISTO EN ROJO (2026-12-07): la tarjeta no decía el motivo ni ofrecía volver a entrar.
  test('pedir códigos nuevos con la sesión vieja manda a volver a entrar', async () => {
    respuestas['GET /api/me'] = [200, { mfa_enabled: true }];
    respuestas['GET /api/passkeys'] = [200, { credentials: [] }];
    respuestas['POST /api/mfa/recovery-codes'] = [
      403,
      {
        error: {
          code: 'mfa_reauth',
          message:
            'Setting up two-step verification or getting new recovery codes needs a fresh sign-in.',
        },
      },
    ];
    await montar(<SeguridadCard t={t} />);
    await esperar(() => !!botonPorNombre(en['security.mfa.new_codes']));

    await pulsar(en['security.mfa.new_codes']);
    await contestar(en['security.mfa.new_codes']);
    await esperar(() => alertas().some((a) => a.includes(en['security.mfa.reautenticar'])));
    expect(botonPorNombre(en['security.mfa.new_codes'])?.disabled).toBe(false);
    const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
    try {
      const volver = botonPorNombre(comun['session.signInAgain']);
      expect(volver).toBeDefined();
      await act(async () => {
        volver!.click();
      });
      expect(ir).toHaveBeenCalledTimes(1);
      const destino = new URL(String(ir.mock.calls[0]![0]), window.location.origin);
      expect(destino.searchParams.get('reauth')).toBe('1');
    } finally {
      ir.mockRestore();
    }
  });

  test('pedir códigos nuevos sin red lo dice y no deja los botones bloqueados', async () => {
    respuestas['GET /api/me'] = [200, { mfa_enabled: true }];
    respuestas['GET /api/passkeys'] = [200, { credentials: [] }];
    const simulado = globalThis.fetch;
    globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method === 'POST') throw new TypeError('Failed to fetch');
      return simulado(input, init);
    }) as unknown as typeof fetch;
    await montar(<SeguridadCard t={t} />);
    await esperar(() => !!botonPorNombre(en['security.mfa.new_codes']));

    await pulsar(en['security.mfa.new_codes']);
    await contestar(en['security.mfa.new_codes']);
    await esperar(() => alertas().some((a) => a.includes(en['security.failed'])));
    expect(botonPorNombre(en['security.mfa.new_codes'])?.disabled).toBe(false);
  });

  test('pedir códigos nuevos avisa de que los de ahora dejan de valer', async () => {
    respuestas['GET /api/me'] = [200, { mfa_enabled: true }];
    respuestas['GET /api/passkeys'] = [200, { credentials: [] }];
    respuestas['POST /api/mfa/recovery-codes'] = [200, { recovery_codes: ['aaaa-bbbb'] }];
    await montar(<SeguridadCard t={t} />);
    await esperar(() => !!botonPorNombre(en['security.mfa.new_codes']));
    const regenerados = () => pedidas.filter((p) => p === 'POST /api/mfa/recovery-codes');

    await pulsar(en['security.mfa.new_codes']);
    expect(dialogo()?.textContent).toContain(en['security.codes.regenerate_confirm']);
    await contestar(en['common.cancel']);
    expect(regenerados()).toEqual([]);

    await pulsar(en['security.mfa.new_codes']);
    // El botón del diálogo lleva el mismo rótulo que el que lo abrió.
    await contestar(en['security.mfa.new_codes']);
    await esperar(() => document.body.textContent?.includes('aaaa-bbbb') ?? false);
    expect(regenerados()).toHaveLength(1);
  });

  test('cambiar la contraseña manda el sobre del desbloqueo que cierra Sytue ID', async () => {
    respuestas['GET /api/me'] = [200, { mfa_enabled: false, id: 'ana-sub' }];
    respuestas['GET /api/passkeys'] = [200, { credentials: [] }];
    respuestas['POST /api/password'] = [200, { sessions_revoked: 1 }];
    const cuerpos: string[] = [];
    const simulado = globalThis.fetch;
    globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
      if (String(input) === '/api/password') cuerpos.push(String(init?.body ?? ''));
      return simulado(input, init);
    }) as unknown as typeof fetch;
    const pedidos: [string, string, string][] = [];
    const sobre = { v: 1, kind: 'password', ciphertext: 'Y2lmcmFkbw==' };
    await montar(
      <SeguridadCard
        t={t}
        sobreDeSeguridad={async (sub, actual, nueva) => {
          pedidos.push([sub, actual, nueva]);
          return sobre;
        }}
      />,
    );
    await esperar(() => document.body.textContent?.includes(en['security.mfa.off']) ?? false);
    await escribir('pwd-actual', 'la-de-antes-123');
    await escribir('pwd-nueva', 'otra-mejor-456');
    await act(async () => {
      botonPorNombre(en['security.password.submit'])!.click();
    });
    await esperar(() => cuerpos.length === 1);
    // El sobre lo cierra Sytue ID para ESTA persona con las dos contraseñas…
    expect(pedidos).toEqual([['ana-sub', 'la-de-antes-123', 'otra-mejor-456']]);
    // …y viaja con el cambio; el servicio lo guarda solo si el cambio sale bien.
    expect(JSON.parse(cuerpos[0]!)).toEqual({
      current_password: 'la-de-antes-123',
      new_password: 'otra-mejor-456',
      unlock_envelope: sobre,
    });
  });

  test('sin sobre (otro navegador, sin clave aquí) la contraseña se cambia igual', async () => {
    respuestas['GET /api/me'] = [200, { mfa_enabled: false, id: 'ana-sub' }];
    respuestas['GET /api/passkeys'] = [200, { credentials: [] }];
    respuestas['POST /api/password'] = [200, { sessions_revoked: 1 }];
    const cuerpos: string[] = [];
    const simulado = globalThis.fetch;
    globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
      if (String(input) === '/api/password') cuerpos.push(String(init?.body ?? ''));
      return simulado(input, init);
    }) as unknown as typeof fetch;
    await montar(<SeguridadCard t={t} sobreDeSeguridad={async () => null} />);
    await esperar(() => document.body.textContent?.includes(en['security.mfa.off']) ?? false);
    await escribir('pwd-actual', 'la-de-antes-123');
    await escribir('pwd-nueva', 'otra-mejor-456');
    await act(async () => {
      botonPorNombre(en['security.password.submit'])!.click();
    });
    await esperar(() => cuerpos.length === 1);
    expect(JSON.parse(cuerpos[0]!)).toEqual({
      current_password: 'la-de-antes-123',
      new_password: 'otra-mejor-456',
    });
  });

  // D25: Sytue ID dice por qué con `{ error: { code, message, params }, request_id }`
  // (httpx.Fail) y el BFF lo reenvía tal cual. Su `message` va SIEMPRE en inglés
  // (`Content-Language: en`): la tarjeta lo dice en su idioma, por `code`, y lo que no
  // tiene texto (un 500) con el genérico. Nunca el inglés en una interfaz en español.
  // VISTO EN ROJO (2026-12-07): con el lector que enseñaba `message`, esta prueba y las
  // dos siguientes esperaban el texto en español y acababan en «Expected: true
  // Received: false».
  // VISTO EN ROJO (2026-12-13): con el mapa que leía la contraseña en `unauthorized`,
  // el `wrong_password` de Sytue ID salía con el genérico: «Expected: true Received:
  // false» esperando `recovery.wrong_password`. Y con la tarjeta sin `sesionCaida`, el
  // `unauthorized` no llegaba al aviso de volver a entrar («Expected: true Received:
  // false»).
  test('si Sytue ID rechaza la contraseña, la tarjeta dice su motivo en su idioma', async () => {
    const tEs = traductor('es');
    respuestas['GET /api/me'] = [200, { mfa_enabled: false, id: 'ana-sub' }];
    respuestas['GET /api/passkeys'] = [200, { credentials: [] }];
    await montar(<SeguridadCard t={tEs} sobreDeSeguridad={async () => null} />);
    await esperar(() => document.body.textContent?.includes(es['security.mfa.off']) ?? false);
    for (const [estado, code, message, clave] of [
      [401, 'wrong_password', 'The current password is not correct.', 'recovery.wrong_password'],
      // Un 401 sin más (token caducado, cuenta no activa) o el del BFF sin sesión no es
      // la contraseña: decir que no es correcta la hacía reescribir hasta el 429. Es
      // volver a entrar, con su botón.
      [401, 'unauthorized', 'Unauthorized.', 'security.session_expired'],
      [401, 'unauthenticated', 'Sign in again.', 'security.session_expired'],
      [
        400,
        'password_complexity',
        'The password must include letters and at least one number.',
        'security.password.not_valid',
      ],
      [400, 'password_weak', 'The password is too weak.', 'security.password.not_valid'],
      [429, 'too_many_requests', 'Too many requests.', 'security.too_many'],
      [500, 'internal', 'Internal server error.', 'security.failed'],
    ] as const) {
      respuestas['POST /api/password'] = [estado, { error: { code, message }, request_id: 'r-1' }];
      await escribir('pwd-actual', 'la-de-antes-123');
      await escribir('pwd-nueva', 'otra-mejor-456');
      await act(async () => {
        botonPorNombre(es['security.password.submit'])!.click();
      });
      await esperar(() => alertas().some((a) => a.includes(es[clave])));
      expect({
        code,
        ingles: alertas().some((a) => a.includes(message)),
        contrasena:
          clave !== 'recovery.wrong_password' &&
          alertas().some((a) => a.includes(es['recovery.wrong_password'])),
      }).toEqual({ code, ingles: false, contrasena: false });
    }
  });

  // VISTO EN ROJO (2026-12-13): con el mapa del `conflict` genérico, el
  // `passkey_only_way_in` salía con el genérico («Expected: true Received: false»).
  test('si Sytue ID no deja quitar la última passkey, la tarjeta dice por qué en su idioma', async () => {
    const tEs = traductor('es');
    const message =
      'Your account has no password, so this passkey is your only way to sign in. Add another passkey before removing this one.';
    respuestas['GET /api/me'] = [
      200,
      { mfa_enabled: true, totp_enabled: false, has_password: false },
    ];
    respuestas['GET /api/passkeys'] = [200, { credentials: [{ id: 'k1', name: 'YubiKey' }] }];
    respuestas['DELETE /api/passkeys/k1'] = [
      409,
      { error: { code: 'passkey_only_way_in', message } },
    ];
    await montar(<SeguridadCard t={tEs} />);
    const nombre = tEs('security.passkeys.remove_named', { name: 'YubiKey' });
    await esperar(() => !!botonPorNombre(nombre));

    await pulsar(nombre);
    await contestar(es['security.passkeys.remove']);
    await esperar(() => alertas().some((a) => a.includes(es['security.passkeys.only_way_in'])));
    expect(alertas().some((a) => a.includes(message))).toBe(false);
  });

  // VISTO EN ROJO (2026-12-13): con el mapa del `conflict` genérico, el `totp_not_on`
  // salía con el genérico («Expected: true Received: false»).
  test('si Sytue ID no da códigos nuevos, la tarjeta dice por qué en su idioma', async () => {
    const tEs = traductor('es');
    respuestas['GET /api/me'] = [200, { mfa_enabled: true }];
    respuestas['GET /api/passkeys'] = [200, { credentials: [] }];
    respuestas['POST /api/mfa/recovery-codes'] = [
      409,
      { error: { code: 'totp_not_on', message: 'App verification is not on.' } },
    ];
    await montar(<SeguridadCard t={tEs} />);
    await esperar(() => !!botonPorNombre(es['security.mfa.new_codes']));

    await pulsar(es['security.mfa.new_codes']);
    await contestar(es['security.mfa.new_codes']);
    await esperar(() => alertas().some((a) => a.includes(es['security.mfa.not_on'])));
    expect(alertas().some((a) => a.includes('App verification is not on.'))).toBe(false);
  });

  // D25: registrar una passkey enciende el segundo paso (`mfa_enabled`) sin aplicación
  // de autenticación. La tarjeta decía «Activada. Se te pide un código al entrar» y
  // ofrecía «Códigos nuevos» y «Desactivar», que contestan 409 porque no hay TOTP: la
  // alerta «no está activada» salía bajo «Activada». Ahora dice que va con las passkeys
  // y ofrece configurar la aplicación, que el servicio admite (solo rechaza un TOTP ya
  // confirmado) y que es una de las salidas para poder quitar la última passkey.
  // VISTO EN ROJO (2026-12-13): con la tarjeta de antes salían las cuatro al revés
  // («Expected - 4 / Received + 4»): «Desactivar» y «Códigos nuevos» estaban, el texto
  // era el de `security.mfa.on` y no el de las passkeys.
  test('con el segundo paso solo por passkey no ofrece desactivar ni códigos, sí configurar la aplicación', async () => {
    const tEs = traductor('es');
    respuestas['GET /api/me'] = [200, { mfa_enabled: true, totp_enabled: false }];
    respuestas['GET /api/passkeys'] = [200, { credentials: [{ id: 'k1', name: 'YubiKey' }] }];
    await montar(<SeguridadCard t={tEs} />);
    await esperar(
      () => !!botonPorNombre(tEs('security.passkeys.remove_named', { name: 'YubiKey' })),
    );

    const texto = () => document.body.textContent ?? '';
    expect({
      desactivar: !!botonPorNombre(es['security.mfa.disable']),
      codigos: !!botonPorNombre(es['security.mfa.new_codes']),
      pideCodigo: texto().includes(es['security.mfa.on']),
      conPasskeys: texto().includes(es['security.mfa.on_passkeys']),
    }).toEqual({ desactivar: false, codigos: false, pideCodigo: false, conPasskeys: true });

    const configurar = botonPorNombre(es['security.mfa.enable']);
    expect(configurar).toBeDefined();
    await act(async () => {
      configurar!.click();
    });
    await esperar(() => texto().includes(es['security.mfa.step.need.heading']));
  });

  /*
   * D25: el segundo paso es lo que la cuenta tiene. Solo por passkeys se apaga
   * quitándolas, y la tarjeta lo dice; quitar la última lo apaga, y eso se avisa ANTES,
   * en el diálogo, y después la tarjeta lo enseña apagado. Sin contraseña no se
   * promete, porque Sytue ID no deja quitar la última.
   */
  // VISTO EN ROJO (2026-12-13): con la tarjeta de antes no salía cómo apagarlo
  // («Expected: true Received: false» esperando `security.mfa.passkeys_off_hint`).
  test('solo por passkeys dice cómo apagarlo, y quitar la última avisa antes de que lo apaga', async () => {
    const tEs = traductor('es');
    respuestas['GET /api/me'] = [
      200,
      { mfa_enabled: true, totp_enabled: false, has_password: true },
    ];
    respuestas['GET /api/passkeys'] = [200, { credentials: [{ id: 'k1', name: 'YubiKey' }] }];
    respuestas['DELETE /api/passkeys/k1'] = [200, {}];
    await montar(<SeguridadCard t={tEs} />);
    const nombre = tEs('security.passkeys.remove_named', { name: 'YubiKey' });
    await esperar(() => !!botonPorNombre(nombre));
    const texto = () => document.body.textContent ?? '';
    expect(texto().includes(es['security.mfa.passkeys_off_hint'])).toBe(true);

    await pulsar(nombre);
    expect(dialogo()?.textContent).toContain(
      tEs('security.passkeys.remove_last_confirm', { name: 'YubiKey' }),
    );
    // Lo que contesta Sytue ID tras quitarla: ni passkeys ni segundo paso.
    respuestas['GET /api/me'] = [
      200,
      { mfa_enabled: false, totp_enabled: false, has_password: true },
    ];
    respuestas['GET /api/passkeys'] = [200, { credentials: [] }];
    await contestar(es['security.passkeys.remove']);
    await esperar(() => texto().includes(es['security.mfa.off']));
    expect(texto().includes(es['security.mfa.on_passkeys'])).toBe(false);
  });

  // VISTO EN ROJO (2026-12-13): enseñando la pista sin mirar `has_password` salía
  // («Expected: false Received: true»); y avisando de que se apaga sin mirarlo, el
  // diálogo decía que volvería a bastar la contraseña a una cuenta que no la tiene.
  test('sin contraseña no dice que se apague quitándolas, ni avisa de que lo apaga', async () => {
    const tEs = traductor('es');
    respuestas['GET /api/me'] = [
      200,
      { mfa_enabled: true, totp_enabled: false, has_password: false },
    ];
    respuestas['GET /api/passkeys'] = [200, { credentials: [{ id: 'k1', name: 'YubiKey' }] }];
    await montar(<SeguridadCard t={tEs} />);
    const nombre = tEs('security.passkeys.remove_named', { name: 'YubiKey' });
    await esperar(() => !!botonPorNombre(nombre));
    expect(document.body.textContent?.includes(es['security.mfa.passkeys_off_hint'])).toBe(false);
    await pulsar(nombre);
    expect(dialogo()?.textContent).toContain(
      tEs('security.passkeys.remove_confirm', { name: 'YubiKey' }),
    );
    expect(dialogo()?.textContent).not.toContain(
      tEs('security.passkeys.remove_last_confirm', { name: 'YubiKey' }),
    );
  });

  // Con passkeys, desactivar quita la aplicación pero el segundo paso sigue (D25): el
  // diálogo no puede decir que volverá a bastar la contraseña.
  // VISTO EN ROJO (2026-12-13): con el diálogo de antes salían las tres al revés
  // («Expected - 3 / Received + 3»): ni el título de quitar la aplicación ni que el
  // segundo paso sigue, y sí que volvería a bastar la contraseña.
  test('con passkeys, desactivar la aplicación dice que el segundo paso sigue', async () => {
    const tEs = traductor('es');
    respuestas['GET /api/me'] = [
      200,
      { mfa_enabled: true, totp_enabled: true, has_password: true },
    ];
    respuestas['GET /api/passkeys'] = [200, { credentials: [{ id: 'k1', name: 'YubiKey' }] }];
    await montar(<SeguridadCard t={tEs} />);
    await esperar(() => !!botonPorNombre(es['security.mfa.disable']));
    await pulsar(es['security.mfa.disable']);
    const enDialogo = dialogo()?.textContent ?? '';
    expect({
      titulo: enDialogo.includes(es['security.mfa.disable_app_title']),
      sigue: enDialogo.includes(es['security.mfa.disable_warning_passkeys']),
      bastaLaContrasena: enDialogo.includes(es['security.mfa.disable_warning']),
    }).toEqual({ titulo: true, sigue: true, bastaLaContrasena: false });
  });

  /*
   * D25, revisión: con una política `require_mfa` el login deniega a quien no tiene el
   * segundo paso, y antes de entrar no se puede dar de alta. Sytue ID no deja apagarlo
   * (`mfa_required_by_org`) y /me lo dice: la tarjeta no ofrece apagarlo ni explica cómo,
   * dice por qué, y no pregunta por quitar la última passkey para luego negarse.
   */
  // VISTO EN ROJO (2026-12-13): con la tarjeta sin `mfa_required_by_org`, «Expected - 4 /
  // Received + 4»: salía la pista de quitarlas, no salía el motivo, el diálogo se abría y
  // no había alerta.
  test('si la organización exige el segundo paso, no ofrece apagarlo y dice por qué', async () => {
    const tEs = traductor('es');
    respuestas['GET /api/me'] = [
      200,
      { mfa_enabled: true, totp_enabled: false, has_password: true, mfa_required_by_org: true },
    ];
    respuestas['GET /api/passkeys'] = [200, { credentials: [{ id: 'k1', name: 'YubiKey' }] }];
    await montar(<SeguridadCard t={tEs} />);
    const nombre = tEs('security.passkeys.remove_named', { name: 'YubiKey' });
    await esperar(() => !!botonPorNombre(nombre));
    const texto = () => document.body.textContent ?? '';
    const pista = texto().includes(es['security.mfa.passkeys_off_hint']);
    const motivo = texto().includes(es['security.mfa.required_by_org']);
    await act(async () => {
      botonPorNombre(nombre)!.click();
    });
    expect({
      pista,
      motivo,
      dialogo: dialogo() !== null,
      alerta: alertas().some((a) => a.includes(es['security.mfa.required_by_org'])),
    }).toEqual({ pista: false, motivo: true, dialogo: false, alerta: true });
    expect(borrados()).toEqual([]);
  });

  // Con la aplicación como único segundo paso, «Desactivar» lo apagaría: no se ofrece.
  // Con una passkey, desactivarla no apaga nada, y sí.
  // VISTO EN ROJO (2026-12-13): con la tarjeta sin `mfa_required_by_org`, «Expected:
  // false Received: true» en el botón de desactivar sin passkeys.
  test('si la organización lo exige, solo ofrece desactivar la aplicación cuando quedan passkeys', async () => {
    respuestas['GET /api/me'] = [
      200,
      { mfa_enabled: true, totp_enabled: true, has_password: true, mfa_required_by_org: true },
    ];
    respuestas['GET /api/passkeys'] = [200, { credentials: [] }];
    await montar(<SeguridadCard t={t} />);
    await esperar(() => !!botonPorNombre(en['security.mfa.new_codes']));
    expect(!!botonPorNombre(en['security.mfa.disable'])).toBe(false);
    expect(document.body.textContent?.includes(en['security.mfa.required_by_org'])).toBe(true);

    act(() => render(null, document.body));
    respuestas['GET /api/passkeys'] = [200, { credentials: [{ id: 'k1', name: 'YubiKey' }] }];
    olvidarLecturas();
    await montar(<SeguridadCard t={t} />);
    await esperar(() => !!botonPorNombre(en['security.mfa.disable']));
  });

  // Si /me aún no lo dice (un Sytue ID de antes), la negativa llega con su código y la
  // tarjeta la dice en su idioma, no el `message` en inglés.
  // VISTO EN ROJO (2026-12-13): sin `mfa_required_by_org` en el mapa de quitar una
  // passkey, salía el genérico («Expected: true Received: false»).
  test('si Sytue ID no deja apagarlo por la organización, la tarjeta dice por qué en su idioma', async () => {
    const tEs = traductor('es');
    const message =
      'Your organization requires two-step verification, so you must keep a way to complete it. Set up an authenticator app or add another passkey first.';
    respuestas['GET /api/me'] = [
      200,
      { mfa_enabled: true, totp_enabled: false, has_password: true },
    ];
    respuestas['GET /api/passkeys'] = [200, { credentials: [{ id: 'k1', name: 'YubiKey' }] }];
    respuestas['DELETE /api/passkeys/k1'] = [
      409,
      { error: { code: 'mfa_required_by_org', message } },
    ];
    await montar(<SeguridadCard t={tEs} />);
    const nombre = tEs('security.passkeys.remove_named', { name: 'YubiKey' });
    await esperar(() => !!botonPorNombre(nombre));
    await pulsar(nombre);
    await contestar(es['security.passkeys.remove']);
    await esperar(() => alertas().some((a) => a.includes(es['security.mfa.required_by_org'])));
    expect(alertas().some((a) => a.includes(message))).toBe(false);
  });

  // La última passkey se lleva su sobre de la clave de los datos cifrados (ADR 0084): si
  // era lo que los abría, dejan de abrirse donde no estén ya abiertos. Se dice antes, en
  // cualquier cuenta; con otra passkey, no hace falta.
  // VISTO EN ROJO (2026-12-13): con el diálogo de antes, «Expected - 1 / Received + 1»:
  // el de la última no lo decía.
  test('quitar la última passkey avisa antes de los datos cifrados', async () => {
    const tEs = traductor('es');
    respuestas['GET /api/me'] = [
      200,
      { mfa_enabled: true, totp_enabled: true, has_password: true },
    ];
    respuestas['GET /api/passkeys'] = [
      200,
      {
        credentials: [
          { id: 'k1', name: 'YubiKey' },
          { id: 'k2', name: 'Portátil' },
        ],
      },
    ];
    await montar(<SeguridadCard t={tEs} />);
    const yubi = tEs('security.passkeys.remove_named', { name: 'YubiKey' });
    await esperar(() => !!botonPorNombre(yubi));
    await pulsar(yubi);
    const conDos = dialogo()?.textContent ?? '';

    act(() => render(null, document.body));
    respuestas['GET /api/passkeys'] = [200, { credentials: [{ id: 'k1', name: 'YubiKey' }] }];
    olvidarLecturas();
    await montar(<SeguridadCard t={tEs} />);
    await esperar(() => !!botonPorNombre(yubi));
    await pulsar(yubi);
    expect({
      conDos: conDos.includes(es['security.passkeys.last_unlocks']),
      laUltima: (dialogo()?.textContent ?? '').includes(es['security.passkeys.last_unlocks']),
    }).toEqual({ conDos: false, laUltima: true });
  });

  // Tras «olvidé mi contraseña» el sobre de contraseña queda caducado (Sytue ID, mig
  // 0135) y la única passkey con sobre es lo último que abre los datos cifrados, aunque
  // la cuenta tenga otra passkey sin sobre. Sytue ID lo dice por passkey
  // (`last_unlock_way`) y la tarjeta avisa al quitar ESA, no solo la última de la lista.
  // Sin el campo (un Sytue ID de antes) se avisa como antes.
  // VISTO EN ROJO (2026-12-14): avisando solo en la última de la lista, «laQueAbre»
  // salía false («Expected - 1 / Received + 1»).
  test('avisa al quitar la passkey que es lo último que abre los datos cifrados', async () => {
    const tEs = traductor('es');
    respuestas['GET /api/me'] = [
      200,
      { mfa_enabled: true, totp_enabled: true, has_password: true },
    ];
    respuestas['GET /api/passkeys'] = [
      200,
      {
        credentials: [
          { id: 'k1', name: 'YubiKey', last_unlock_way: true },
          { id: 'k2', name: 'Portátil', last_unlock_way: false },
        ],
      },
    ];
    await montar(<SeguridadCard t={tEs} />);
    const yubi = tEs('security.passkeys.remove_named', { name: 'YubiKey' });
    const portatil = tEs('security.passkeys.remove_named', { name: 'Portátil' });
    await esperar(() => !!botonPorNombre(yubi));
    await pulsar(yubi);
    const laQueAbre = dialogo()?.textContent ?? '';

    act(() => render(null, document.body));
    olvidarLecturas();
    await montar(<SeguridadCard t={tEs} />);
    await esperar(() => !!botonPorNombre(portatil));
    await pulsar(portatil);
    const laOtra = dialogo()?.textContent ?? '';
    expect({
      laQueAbre: laQueAbre.includes(es['security.passkeys.last_unlocks']),
      laOtra: laOtra.includes(es['security.passkeys.last_unlocks']),
    }).toEqual({ laQueAbre: true, laOtra: false });
  });

  // Con la aplicación activa (`totp_enabled: true`) todo sigue como estaba.
  test('con la aplicación de autenticación activa ofrece códigos nuevos y desactivar', async () => {
    respuestas['GET /api/me'] = [200, { mfa_enabled: true, totp_enabled: true }];
    respuestas['GET /api/passkeys'] = [200, { credentials: [] }];
    await montar(<SeguridadCard t={t} />);
    await esperar(() => !!botonPorNombre(en['security.mfa.new_codes']));
    expect(!!botonPorNombre(en['security.mfa.disable'])).toBe(true);
    expect(document.body.textContent?.includes(en['security.mfa.on'])).toBe(true);
  });

  // D4: una passkey cuyo autenticador no da PRF sirve para entrar, pero no abrirá los
  // datos cifrados. La tarjeta lo dice en vez de dar el alta por buena sin más, y no
  // manda a Sytue ID a hacerle un sobre que no puede tener.
  // VISTO EN ROJO (2026-12-07): con el alta de antes ninguna alerta decía que no abre
  // los datos cifrados.
  test('una passkey sin PRF se añade y la tarjeta avisa de que no abre los datos cifrados', async () => {
    respuestas['GET /api/me'] = [200, { mfa_enabled: false }];
    respuestas['GET /api/passkeys'] = [200, { credentials: [] }];
    respuestas['POST /api/passkeys/begin'] = [
      200,
      {
        challenge: 'AAAA',
        rp: { id: 'sytue.eu', name: 'Sytue' },
        user: { id: 'AAAA', name: 'ana', displayName: 'Ana' },
        pubKeyCredParams: [{ type: 'public-key', alg: -7 }],
      },
    ];
    respuestas['POST /api/passkeys/finish'] = [201, { credential_id: 'oKGio6Sl', name: 'Llave' }];
    const antes = Object.getOwnPropertyDescriptor(navigator, 'credentials');
    Object.defineProperty(navigator, 'credentials', {
      configurable: true,
      value: {
        create: async () => ({
          id: 'oKGio6Sl',
          rawId: new Uint8Array([0xa0, 0xa1, 0xa2, 0xa3, 0xa4, 0xa5]).buffer,
          type: 'public-key',
          response: { attestationObject: new ArrayBuffer(4), clientDataJSON: new ArrayBuffer(4) },
          getClientExtensionResults: () => ({ prf: { enabled: false } }),
        }),
      },
    });
    const w = window as unknown as { PublicKeyCredential?: unknown };
    w.PublicKeyCredential = function () {};
    const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
    try {
      await montar(<SeguridadCard t={t} />);
      await esperar(() => !!botonPorNombre(en['security.passkeys.add']));
      await act(async () => {
        botonPorNombre(en['security.passkeys.add'])!.click();
      });
      await esperar(() => alertas().some((a) => a.includes(en['security.passkeys.sin_prf'])));
      expect(pedidas).toContain('POST /api/passkeys/finish');
      expect(ir).not.toHaveBeenCalled();
    } finally {
      ir.mockRestore();
      delete w.PublicKeyCredential;
      if (antes) Object.defineProperty(navigator, 'credentials', antes);
      else delete (navigator as unknown as { credentials?: unknown }).credentials;
    }
  });

  // D4: la primera passkey de una cuenta SSO trae códigos de recuperación, que solo se
  // ven esa vez. La tarjeta los enseña con el mismo bloque que los del TOTP y no sigue
  // a Sytue ID (el sobre de la passkey) hasta que la persona marca que los ha guardado.
  // VISTO EN ROJO (2026-12-14): con la tarjeta de antes, el alta se iba a Sytue ID sin
  // enseñar los códigos (`window.location.assign` llamado una vez, ninguna lista).
  test('la primera passkey de una cuenta SSO enseña sus códigos y sigue al guardarlos', async () => {
    const CODIGOS = ['AAAAA-BBBBB', 'CCCCC-DDDDD'];
    respuestas['GET /api/me'] = [200, { mfa_enabled: false, has_password: false }];
    respuestas['GET /api/passkeys'] = [200, { credentials: [] }];
    respuestas['POST /api/passkeys/begin'] = [
      200,
      {
        challenge: 'AAAA',
        rp: { id: 'sytue.eu', name: 'Sytue' },
        user: { id: 'AAAA', name: 'ana', displayName: 'Ana' },
        pubKeyCredParams: [{ type: 'public-key', alg: -7 }],
      },
    ];
    respuestas['POST /api/passkeys/finish'] = [
      201,
      { credential_id: 'oKGio6Sl', name: 'Llave', recovery_codes: CODIGOS },
    ];
    const antes = Object.getOwnPropertyDescriptor(navigator, 'credentials');
    Object.defineProperty(navigator, 'credentials', {
      configurable: true,
      value: {
        create: async () => ({
          id: 'oKGio6Sl',
          rawId: new Uint8Array([0xa0, 0xa1, 0xa2, 0xa3, 0xa4, 0xa5]).buffer,
          type: 'public-key',
          response: { attestationObject: new ArrayBuffer(4), clientDataJSON: new ArrayBuffer(4) },
          getClientExtensionResults: () => ({ prf: { enabled: true } }),
        }),
      },
    });
    const w = window as unknown as { PublicKeyCredential?: unknown };
    w.PublicKeyCredential = function () {};
    const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
    try {
      await montar(<SeguridadCard t={t} />);
      await esperar(() => !!botonPorNombre(en['security.passkeys.add']));
      await act(async () => {
        botonPorNombre(en['security.passkeys.add'])!.click();
      });
      await esperar(() => CODIGOS.every((c) => document.body.textContent?.includes(c)));
      expect(document.body.textContent).toContain(en['security.passkeys.codes']);
      expect(ir).not.toHaveBeenCalled();
      const seguir = botonPorNombre(en['security.passkeys.codes.continue']);
      expect(seguir?.disabled).toBe(true);
      const casilla = [
        ...document.querySelectorAll<HTMLInputElement>('input[type="checkbox"]'),
      ].find((c) => c.closest('label')?.textContent?.includes(en['security.codes.saved']));
      await act(async () => {
        casilla!.click();
      });
      await act(async () => {
        botonPorNombre(en['security.passkeys.codes.continue'])!.click();
      });
      expect(ir).toHaveBeenCalledTimes(1);
      expect(new URL(String(ir.mock.calls[0]![0])).pathname).toBe('/e2e/passkey');
    } finally {
      ir.mockRestore();
      delete w.PublicKeyCredential;
      if (antes) Object.defineProperty(navigator, 'credentials', antes);
      else delete (navigator as unknown as { credentials?: unknown }).credentials;
    }
  });
});

describe('firma guardada', () => {
  const RUBRICA = {
    trazos: [
      [
        [5, 5],
        [60, 40],
      ],
    ],
    updated_at: '2026-11-01T10:00:00Z',
  };

  test('sin firma guardada lo dice y no ofrece borrar nada', async () => {
    await montar(<RubricaCard t={t} locale="en" />);
    await esperar(() => document.body.textContent?.includes(en['signature.empty']) ?? false);
    expect(botonPorNombre(en['signature.delete'])).toBeUndefined();
  });

  test('la enseña, pregunta antes de borrar y cancelar no manda nada', async () => {
    respuestas = { 'GET /api/rubrica': [200, RUBRICA] };
    await montar(<RubricaCard t={t} locale="en" />);
    await esperar(() => document.querySelector('[data-vista-firma] polyline') !== null);
    expect(document.querySelector('polyline')!.getAttribute('points')).toBe('5,5 60,40');

    await pulsar(en['signature.delete']);
    expect(dialogo()!.textContent).toContain(en['signature.delete_confirm']);
    await contestar(en['common.cancel']);
    expect(borrados()).toEqual([]);

    respuestas['DELETE /api/rubrica'] = [200, { ok: true }];
    await pulsar(en['signature.delete']);
    respuestas['GET /api/rubrica'] = [404, { error: 'not_found' }];
    await contestar(en['signature.delete']);
    await esperar(() => document.body.textContent?.includes(en['signature.empty']) ?? false);
    expect(borrados()).toEqual(['DELETE /api/rubrica']);
  });

  test('si el servidor no la borra, la tarjeta lo dice', async () => {
    respuestas = {
      'GET /api/rubrica': [200, RUBRICA],
      'DELETE /api/rubrica': [500, { error: 'x' }],
    };
    await montar(<RubricaCard t={t} locale="en" />);
    await esperar(() => document.querySelector('[data-vista-firma]') !== null);
    await pulsar(en['signature.delete']);
    await contestar(en['signature.delete']);
    await esperar(() => alertas().some((a) => a.includes(en['security.failed'])));
  });
});
