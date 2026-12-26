/* SPDX-License-Identifier: Apache-2.0 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { catalogs } from '@sytue/i18n';
import {
  PqVaultDisabledError,
  PqVaultError,
  pqVaultProfile,
  pqVaultUnavailable,
  takeHandoff,
  type PqVault,
} from '@sytue/offline/vault';
import { PqVaultGate } from './PqVaultGate.js';
import { MatrixStorageFixture } from './MatrixStorageFixture.js';
import {
  PERFIL_CIFRADO,
  estadoPuertaCifrado,
} from '../../../../../../test/e2e/tests/puerta-cifrado.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

const actor = '11111111-1111-4111-8111-111111111111';

async function until(check: () => boolean): Promise<void> {
  for (let i = 0; i < 80; i++) {
    if (check()) return;
    await new Promise((r) => setTimeout(r, 10));
  }
  throw new Error('timeout waiting for condition');
}

function fakeVault(overrides: Partial<PqVault> = {}): PqVault & { closedCount: number } {
  let closed = false;
  const stub = {
    scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'notes' as const }),
    profile: pqVaultProfile,
    idOrigin: 'https://id.sytue.eu',
    vaultId: '!pq_testvault',
    keyId: 'abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789',
    recipient: 'age1pq1testrecipient',
    closedCount: 0,
    get isClosed() {
      return closed;
    },
    close() {
      closed = true;
    },
    async closeAndDrain() {
      closed = true;
      stub.closedCount++;
    },
    ...overrides,
  };
  return stub as unknown as PqVault & { closedCount: number };
}

test('PqVaultGate prepares, activates, mounts children, and drains on unmount', async () => {
  const root = document.createElement('div');
  document.body.appendChild(root);
  const vault = fakeVault();
  const events: string[] = [];
  try {
    await act(() => {
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="es"
          product="notes"
          openVault={async () => vault}
          prepare={async (v) => {
            events.push('prepare:' + v.vaultId);
          }}
          activate={(v) => {
            events.push('activate:' + v.vaultId);
          }}
          detach={() => {
            events.push('detach');
          }}
          close={async () => {
            events.push('close');
          }}
        >
          {(v) => <p data-ready="true">{v.profile}</p>}
        </PqVaultGate>,
        root,
      );
    });
    await until(() => root.querySelector('[data-ready]') !== null);
    expect(root.querySelector('[data-ready]')?.textContent).toBe(pqVaultProfile);
    expect(events).toEqual(['prepare:!pq_testvault', 'activate:!pq_testvault']);
  } finally {
    await act(() => {
      render(null, root);
    });
    await until(() => vault.closedCount === 1);
    expect(events).toEqual(['prepare:!pq_testvault', 'activate:!pq_testvault', 'detach', 'close']);
    root.remove();
  }
});

test('PqVaultGate prompts sign-in on signin error and never mounts children', async () => {
  const root = document.createElement('div');
  document.body.appendChild(root);
  try {
    await act(() => {
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="en"
          product="notes"
          openVault={async () => {
            throw new PqVaultError('signin');
          }}
        >
          <p data-secret="true">hidden</p>
        </PqVaultGate>,
        root,
      );
    });
    await until(() => root.querySelector('button') !== null);
    expect(root.querySelector('[data-secret]')).toBeNull();
    expect(root.textContent).toContain(pqVaultProfile);
  } finally {
    await act(() => {
      render(null, root);
    });
    root.remove();
  }
});

test('una clave de firma que pide identificarse de nuevo entra con reauth=1, y el inicio normal no', async () => {
  for (const motivo of ['reauth', 'signin'] as const) {
    const pasos: string[] = [];
    const root = document.createElement('div');
    document.body.appendChild(root);
    try {
      await act(() => {
        render(
          <PqVaultGate
            autoSignIn={false}
            actor={actor}
            tenant="acme"
            locale="es"
            product="mail"
            basePath="/mail"
            openVault={async () =>
              fakeVault({
                scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'mail' }),
              } as Partial<PqVault>)
            }
            prepare={async () => {
              throw new PqVaultError(motivo);
            }}
            navigate={(url) => pasos.push(url)}
          >
            <p data-secret="true">correo</p>
          </PqVaultGate>,
          root,
        );
      });
      await until(() => root.querySelector('button') !== null);
      expect(root.querySelector('[data-secret]')).toBeNull();
      await act(() => {
        root.querySelector<HTMLButtonElement>('button')!.click();
      });
      expect(pasos.length).toBe(1);
      const url = new URL(pasos[0]!, 'https://mail.test');
      expect(url.pathname).toBe('/mail/auth/login');
      expect(url.searchParams.get('unlock')).toBe('1');
      // Sin `max_age=0` el relevo entrega el código con la sesión de antes y Sytue
      // ID vuelve a contestar `vault_key_reauth`: un bucle.
      expect(url.searchParams.get('reauth')).toBe(motivo === 'reauth' ? '1' : null);
    } finally {
      await act(() => {
        render(null, root);
      });
      root.remove();
    }
  }
});

test('sin clave aquí, con otra o con Sytue ID pidiendo identificarse, la puerta va sola a Sytue ID una vez', async () => {
  for (const motivo of ['signin', 'wrong', 'reauth'] as const) {
    sessionStorage.clear();
    const pasos: string[] = [];
    let abiertas = 0;
    const montar = (root: HTMLElement) =>
      render(
        <PqVaultGate
          actor={actor}
          tenant="acme"
          locale="es"
          product="mail"
          basePath="/mail"
          openVault={async () => {
            abiertas++;
            if (motivo !== 'reauth') throw new PqVaultError(motivo);
            return fakeVault({
              scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'mail' }),
            } as Partial<PqVault>);
          }}
          prepare={async () => {
            throw new PqVaultError('reauth');
          }}
          navigate={(url) => pasos.push(url)}
        >
          <p data-secret="true">correo</p>
        </PqVaultGate>,
        root,
      );
    const primera = document.createElement('div');
    document.body.appendChild(primera);
    try {
      await act(() => montar(primera));
      await until(() => pasos.length === 1);
      // Sin pulsar nada: ningún botón, la puerta sigue «desbloqueando».
      expect(primera.querySelector('button')).toBeNull();
      expect(primera.querySelector('[data-secret]')).toBeNull();
      const url = new URL(pasos[0]!, 'https://mail.test');
      expect(url.pathname).toBe('/mail/auth/login');
      expect(url.searchParams.get('unlock')).toBe('1');
      expect(url.searchParams.get('reauth')).toBe(motivo === 'reauth' ? '1' : null);
    } finally {
      await act(() => render(null, primera));
      primera.remove();
    }
    // De vuelta y aún igual: no se va otra vez (sería un bucle), se enseña el botón.
    const vuelta = document.createElement('div');
    document.body.appendChild(vuelta);
    try {
      await act(() => montar(vuelta));
      await until(() => vuelta.querySelector('button') !== null);
      expect(pasos.length).toBe(1);
      expect(abiertas).toBe(2);
    } finally {
      await act(() => render(null, vuelta));
      vuelta.remove();
    }
  }
  sessionStorage.clear();
});

// «Seguir sin desbloquear» en Sytue ID (el aviso del relevo o el alta de una passkey
// sin PRF) vuelve con `#sytue_unlock_skip=1`. La ventana de tres minutos no bastaba:
// el alta y leer el aviso pasan de ahí, y la puerta volvía sola a Sytue ID, a otro
// inicio de sesión y al mismo aviso. Con la marca no vuelve sola en esta pestaña,
// tampoco al recargar, hasta que la persona pulsa el botón.
//
// VISTO EN ROJO (2026-12-13): sin la espera, con la vuelta automática de hace cuatro
// minutos, la primera vuelta navegaba sola: pasos = ["/mail/auth/login?unlock=1&returnTo=blank"].
test('tras «Seguir sin desbloquear», la puerta no vuelve sola a Sytue ID pasada la ventana, hasta pulsar el botón', async () => {
  sessionStorage.clear();
  // La vuelta automática anterior fue hace más de tres minutos: sin la marca, tocaría otra.
  sessionStorage.setItem('sytue.vault-auto-signin.mail', String(Date.now() - 4 * 60 * 1000));
  takeHandoff({ hash: '#sytue_unlock_skip=1', pathname: '/mail/', search: '' }, undefined);
  const pasos: string[] = [];
  const montar = (root: HTMLElement) =>
    render(
      <PqVaultGate
        actor={actor}
        tenant="acme"
        locale="es"
        product="mail"
        basePath="/mail"
        openVault={async () => {
          throw new PqVaultError('signin');
        }}
        navigate={(url) => pasos.push(url)}
      >
        <p data-secret="true">correo</p>
      </PqVaultGate>,
      root,
    );
  const es = catalogs.es as Record<string, string>;
  const boton = (root: HTMLElement) =>
    [...root.querySelectorAll('button')].find((b) => b.textContent === es['matrix.signIn']);
  for (const vez of ['vuelta', 'recarga']) {
    const root = document.createElement('div');
    document.body.appendChild(root);
    try {
      await act(() => montar(root));
      await until(() => boton(root) !== undefined || pasos.length > 0);
      expect({ vez, pasos }).toEqual({ vez, pasos: [] });
      expect(boton(root)).toBeDefined();
      expect(root.querySelector('[data-secret]')).toBeNull();
      if (vez === 'recarga') {
        // El botón sí va, y levanta la espera.
        await act(() => boton(root)!.click());
        expect(pasos.length).toBe(1);
        expect(new URL(pasos[0]!, 'https://mail.test').searchParams.get('unlock')).toBe('1');
        expect(sessionStorage.getItem('sytue.vault-auto-signin.mail')).not.toBe('held');
      }
    } finally {
      await act(() => render(null, root));
      root.remove();
    }
  }
  sessionStorage.clear();
});

test('PqVaultGate mounts static children when encryption is disabled or inside MatrixStorageFixture', async () => {
  const root = document.createElement('div');
  document.body.appendChild(root);
  let openCalls = 0;
  try {
    await act(() => {
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="en"
          product="notes"
          openVault={async () => {
            throw new PqVaultDisabledError();
          }}
        >
          <p data-disabled="true">open</p>
        </PqVaultGate>,
        root,
      );
    });
    await until(() => root.querySelector('[data-disabled]') !== null);
    expect(root.querySelector('[data-disabled]')?.textContent).toBe('open');

    await act(() => {
      render(
        <MatrixStorageFixture>
          <PqVaultGate
            autoSignIn={false}
            actor={actor}
            tenant="acme"
            locale="en"
            product="notes"
            openVault={async () => {
              openCalls++;
              return fakeVault();
            }}
          >
            <p data-fixture="true">bench</p>
          </PqVaultGate>
        </MatrixStorageFixture>,
        root,
      );
    });
    await until(() => root.querySelector('[data-fixture]') !== null);
    expect(openCalls).toBe(0);
  } finally {
    await act(() => {
      render(null, root);
    });
    root.remove();
  }
});

test('PqVaultGate on a wrong key offers to sign in again or empty, and empties only after confirming', async () => {
  const root = document.createElement('div');
  document.body.appendChild(root);
  let resets = 0;
  let expected: unknown;
  const findButton = (text: string): HTMLButtonElement | undefined =>
    [...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === text);
  try {
    await act(() => {
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="es"
          product="notes"
          openVault={async () => {
            throw new PqVaultError('wrong', undefined, { vault_id: '!pqv_vista', version: 4 });
          }}
          resetVault={async (options) => {
            resets++;
            expected = options.expect;
            return fakeVault();
          }}
        >
          <p data-secret="true">datos</p>
        </PqVaultGate>,
        root,
      );
    });
    await until(() => findButton('Vaciar los datos cifrados') !== undefined);
    expect(root.querySelector('[data-secret]')).toBeNull();
    expect(findButton('Volver a entrar en Sytue ID')).toBeDefined();
    // Nada de «verifica desde otro dispositivo»: en ADR 0086 la clave vive en Sytue ID.
    expect(root.textContent).not.toContain('otro dispositivo');

    await act(() => {
      findButton('Vaciar los datos cifrados')!.click();
    });
    await until(() => document.querySelector('input[type="checkbox"]') !== null);
    const confirm = [...document.querySelectorAll('button')].filter(
      (b) => b.textContent?.trim() === 'Vaciar los datos cifrados',
    );
    const danger = confirm[confirm.length - 1]!;
    expect(danger.disabled).toBe(true);
    expect(resets).toBe(0);

    await act(() => {
      (document.querySelector('input[type="checkbox"]') as HTMLInputElement).click();
    });
    await until(() => !danger.disabled);
    await act(() => {
      danger.click();
    });
    await until(() => root.querySelector('[data-secret]') !== null);
    expect(resets).toBe(1);
    // Vacía solo la bóveda que vio: si alguien publicó después, el servidor no vacía.
    expect(expected).toEqual({ vault_id: '!pqv_vista', version: 4 });
  } finally {
    await act(() => {
      render(null, root);
    });
    root.remove();
  }
});

/** Confirma «Vaciar» en la puerta que esté pintada. */
async function confirmarVaciar(): Promise<void> {
  const boton = (text: string): HTMLButtonElement | undefined =>
    [...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === text);
  await until(() => boton('Vaciar los datos cifrados') !== undefined);
  await act(() => {
    boton('Vaciar los datos cifrados')!.click();
  });
  await until(() => document.querySelector('input[type="checkbox"]') !== null);
  // Todas las casillas: en Drive, también la de lo que se pierde al soltar la fuente.
  for (const casilla of document.querySelectorAll<HTMLInputElement>('input[type="checkbox"]'))
    await act(() => {
      casilla.click();
    });
  const confirm = [...document.querySelectorAll('button')].filter(
    (b) => b.textContent?.trim() === 'Vaciar los datos cifrados',
  );
  const danger = confirm[confirm.length - 1]!;
  await until(() => !danger.disabled);
  await act(() => {
    danger.click();
  });
}

const epoca = '0d3f5a1e-6b2c-4c1d-9e8f-7a6b5c4d3e2f';
const sesion = 'a'.repeat(64);

// Vaciar Drive suelta antes la fuente (ADR 0091): vuelve a la copia del servidor de
// cuando pasó al cifrado y se pierde lo escrito después, también lo que no era de
// Matrix. La casilla de vaciar hablaba solo de la clave perdida; la de soltar es la
// que lo dice, y sin ella no se vacía.
//
// VISTO EN ROJO (2026-12-06): «Expected to contain: "Entiendo que se pierde todo lo
// escrito después de pasar al cifrado"» (el diálogo solo tenía la casilla de la clave).
test('Drive: vaciar pide también la casilla de lo que se pierde al soltar la fuente', async () => {
  sessionStorage.clear();
  const root = document.createElement('div');
  document.body.appendChild(root);
  const pasos: string[] = [];
  const casillas = () => [...document.querySelectorAll<HTMLInputElement>('input[type="checkbox"]')];
  const boton = (text: string): HTMLButtonElement[] =>
    [...document.querySelectorAll('button')].filter((b) => b.textContent?.trim() === text);
  try {
    await act(() => {
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="es"
          product="drive"
          openVault={async () => {
            throw new PqVaultError('unavailable');
          }}
          resetVault={async () => {
            pasos.push('vaciar');
            return fakeVault({
              scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'drive' }),
            } as Partial<PqVault>);
          }}
          sourceReleaser={{
            frozen: async () => {
              pasos.push('fuente');
              return { mode: 'private', epoch: epoca, session: sesion };
            },
          }}
        >
          <p data-secret="true">datos</p>
        </PqVaultGate>,
        root,
      );
    });
    await until(() => boton('Vaciar los datos cifrados').length > 0);
    await act(() => {
      boton('Vaciar los datos cifrados')[0]!.click();
    });
    await until(() => casillas().length > 0);
    expect(document.body.textContent).toContain(
      'Entiendo que se pierde todo lo escrito después de pasar al cifrado',
    );
    expect(casillas()).toHaveLength(2);
    const danger = boton('Vaciar los datos cifrados').at(-1)!;
    // Solo la de la clave perdida no basta.
    await act(() => {
      casillas()[0]!.click();
    });
    expect(danger.disabled).toBe(true);
    await act(() => {
      casillas()[1]!.click();
    });
    await until(() => !danger.disabled);
    expect(pasos).toEqual([]);
  } finally {
    await act(() => {
      render(null, root);
    });
    root.remove();
  }
});

// D17: el mismo vaciado suelta la fuente. Antes se soltaba con una petición y se
// vaciaba con otra: si el vaciado se negaba (otro dispositivo escribió en la bóveda),
// la fuente quedaba suelta y la bóveda llena. Ahora la puerta solo lee la época y la
// pasa a la bóveda con la sesión comprobada; el servidor compara las dos cosas.
//
// VISTO EN ROJO (2026-12-13) sin pasar `release` a la bóveda: «- "vaciar:0d3f…:aaaa…",
// + "vaciar:-"».
test('Drive: vaciar suelta la fuente congelada en la misma petición', async () => {
  sessionStorage.clear();
  const root = document.createElement('div');
  document.body.appendChild(root);
  const pasos: string[] = [];
  let mode: 'frozen' | null = 'frozen';
  try {
    await act(() => {
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="es"
          product="drive"
          openVault={async () => {
            throw new PqVaultError('unavailable');
          }}
          resetVault={async (options) => {
            pasos.push(
              'vaciar:' +
                (options.release ? options.release.epoch + ':' + options.release.session : '-'),
            );
            mode = null;
            return fakeVault({
              scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'drive' }),
            } as Partial<PqVault>);
          }}
          sourceReleaser={{
            frozen: async () => (mode ? { mode, epoch: epoca, session: sesion } : null),
          }}
          navigate={() => pasos.push('navegar')}
        >
          <p data-secret="true">datos</p>
        </PqVaultGate>,
        root,
      );
    });
    await confirmarVaciar();
    await until(() => root.querySelector('[data-secret]') !== null);
    expect(pasos).toEqual(['vaciar:' + epoca + ':' + sesion]);
  } finally {
    await act(() => {
      render(null, root);
    });
    root.remove();
  }
});

// Con un servicio de Drive anterior a D17, el vaciado suelta por la ruta de siempre: la
// puerta le pasa a PqVault cómo (`release.apart`), con la misma época que leyó.
//
// VISTO EN ROJO (2026-12-13) sin pasarlo: «- "soltar:0d3f…", - "vaciar:released",
// + "vaciar:-"».
test('Drive: el vaciado sabe soltar por la ruta de siempre si el servicio es anterior', async () => {
  sessionStorage.clear();
  const root = document.createElement('div');
  document.body.appendChild(root);
  const pasos: string[] = [];
  try {
    await act(() => {
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="es"
          product="drive"
          openVault={async () => {
            throw new PqVaultError('unavailable');
          }}
          resetVault={async (options) => {
            const apart = options.release?.apart;
            pasos.push('vaciar:' + (apart ? await apart() : '-'));
            return fakeVault({
              scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'drive' }),
            } as Partial<PqVault>);
          }}
          sourceReleaser={{
            frozen: async () => ({ mode: 'frozen', epoch: epoca, session: sesion }),
            release: async (epoch) => {
              pasos.push('soltar:' + epoch);
              return 'released';
            },
          }}
        >
          <p data-secret="true">datos</p>
        </PqVaultGate>,
        root,
      );
    });
    await confirmarVaciar();
    await until(() => root.querySelector('[data-secret]') !== null);
    expect(pasos).toEqual(['soltar:' + epoca, 'vaciar:released']);
  } finally {
    await act(() => {
      render(null, root);
    });
    root.remove();
  }
});

// VISTO EN ROJO (2026-12-13) mandando siempre una época, aunque la fuente no tuviera:
// «- "vaciar:-", + "vaciar:"».
test('Drive: con la fuente ya en legacy, vaciar no suelta nada', async () => {
  sessionStorage.clear();
  const root = document.createElement('div');
  document.body.appendChild(root);
  const pasos: string[] = [];
  try {
    await act(() => {
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="es"
          product="drive"
          openVault={async () => {
            throw new PqVaultError('unavailable');
          }}
          resetVault={async (options) => {
            pasos.push('vaciar:' + (options.release ? options.release.epoch : '-'));
            return fakeVault({
              scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'drive' }),
            } as Partial<PqVault>);
          }}
          sourceReleaser={{ frozen: async () => null }}
        >
          <p data-secret="true">datos</p>
        </PqVaultGate>,
        root,
      );
    });
    await confirmarVaciar();
    await until(() => root.querySelector('[data-secret]') !== null);
    expect(pasos).toEqual(['vaciar:-']);
  } finally {
    await act(() => {
      render(null, root);
    });
    root.remove();
  }
});

// Soltar la fuente pide haberse identificado hace poco: el servidor contesta antes de
// tocar nada, y la puerta manda a identificarse y, a la vuelta, repite el vaciado con
// la MISMA época (la sesión ya es la nueva). Si hay que volver a entrar sin más
// (`signin`), también se repite con la época, no como un vaciado sin fuente.
//
// VISTO EN ROJO (2026-12-13) sin repetir con la época confirmada a la vuelta: «-
// "vaciar:0d3f…:bbbb…", + "vaciar:-"» (vaciaba la bóveda dejando la fuente congelada).
test('Drive: si soltar pide identificarse, a la vuelta vacía soltando esa época sin volver a preguntar', async () => {
  sessionStorage.clear();
  const pasos: string[] = [];
  let mode: 'frozen' | null = 'frozen';
  let reautenticado = false;
  let generacion = sesion;
  const puerta = (root: HTMLElement) =>
    render(
      <PqVaultGate
        autoSignIn={false}
        actor={actor}
        tenant="acme"
        locale="es"
        product="drive"
        basePath="/drive"
        openVault={async () => {
          pasos.push('abrir');
          throw new PqVaultError('unavailable');
        }}
        resetVault={async (options) => {
          if (!options.release) {
            pasos.push('vaciar:-');
          } else {
            if (!reautenticado) throw new PqVaultError('source_reauth');
            pasos.push('vaciar:' + options.release.epoch + ':' + options.release.session);
            mode = null;
          }
          return fakeVault({
            scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'drive' }),
          } as Partial<PqVault>);
        }}
        sourceReleaser={{
          frozen: async () => (mode ? { mode, epoch: epoca, session: generacion } : null),
        }}
        navigate={(url) => pasos.push('navegar:' + url)}
      >
        <p data-secret="true">datos</p>
      </PqVaultGate>,
      root,
    );
  const primera = document.createElement('div');
  document.body.appendChild(primera);
  try {
    await act(() => puerta(primera));
    await confirmarVaciar();
    await until(() => pasos.some((p) => p.startsWith('navegar:')));
    const url = pasos.find((p) => p.startsWith('navegar:'))!.slice('navegar:'.length);
    expect(url.startsWith('/drive/auth/login?')).toBe(true);
    expect(new URL(url, 'https://drive.test').searchParams.get('reauth')).toBe('1');
    expect(new URL(url, 'https://drive.test').searchParams.get('unlock')).toBe('1');
    expect(pasos.some((p) => p.startsWith('vaciar'))).toBe(false);
  } finally {
    await act(() => render(null, primera));
    primera.remove();
  }
  // De vuelta de Sytue ID, con la identificación reciente y otra sesión.
  reautenticado = true;
  generacion = 'b'.repeat(64);
  pasos.length = 0;
  const vuelta = document.createElement('div');
  document.body.appendChild(vuelta);
  try {
    await act(() => puerta(vuelta));
    await until(() => vuelta.querySelector('[data-secret]') !== null);
    expect(pasos).toEqual(['vaciar:' + epoca + ':' + generacion]);
    // La marca se gasta: otra vuelta abre sin vaciar.
    expect(sessionStorage.getItem('sytue.vault-empty.drive')).toBeNull();
  } finally {
    await act(() => render(null, vuelta));
    vuelta.remove();
  }
});

// «Vaciar» con Drive que pide identificarse (`source_reauth`) es un viaje que pidió la
// persona, como el botón: levanta la espera de «Seguir sin desbloquear» (D4). Si no,
// la vuelta que falla con `signin` se quedaba en el botón en vez de ir sola a por la
// clave, al revés de lo que dice D14 («sin esperar a autoSignIn»).
//
// VISTO EN ROJO (2026-12-13): sin rememberAutoSignIn en la rama de `source_reauth`, la
// marca seguía en «held» tras navegar a identificarse.
test('Drive: «Vaciar» que pide identificarse levanta la espera de «Seguir sin desbloquear»', async () => {
  sessionStorage.clear();
  // La espera que deja la vuelta de «Seguir sin desbloquear» (holdAutoSignIn).
  sessionStorage.setItem('sytue.vault-auto-signin.drive', 'held');
  const pasos: string[] = [];
  const root = document.createElement('div');
  document.body.appendChild(root);
  try {
    await act(() =>
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="es"
          product="drive"
          basePath="/drive"
          openVault={async () => {
            throw new PqVaultError('unavailable');
          }}
          resetVault={async (options) => {
            if (options.release) throw new PqVaultError('source_reauth');
            return fakeVault({
              scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'drive' }),
            } as Partial<PqVault>);
          }}
          sourceReleaser={{
            frozen: async () => ({ mode: 'frozen' as const, epoch: epoca, session: sesion }),
          }}
          navigate={(url) => pasos.push(url)}
        >
          <p data-secret="true">datos</p>
        </PqVaultGate>,
        root,
      ),
    );
    await confirmarVaciar();
    await until(() => pasos.length > 0);
    expect(new URL(pasos[0]!, 'https://drive.test').searchParams.get('reauth')).toBe('1');
    expect(sessionStorage.getItem('sytue.vault-auto-signin.drive')).not.toBe('held');
  } finally {
    await act(() => render(null, root));
    root.remove();
    sessionStorage.clear();
  }
});

// D17 ata soltar a la época Y a lo visto de la bóveda. La vuelta de identificarse
// vacía contra la bóveda que vio el primer intento (el `expect` del `source_reauth`),
// no contra la que haya entonces: lo que otro dispositivo publique mientras la persona
// se identifica no lo vio nadie al confirmar.
//
// VISTO EN ROJO (2026-12-13) sin guardar lo visto en la marca: «- "vaciar:0d3f…
// :!pq_vista@7", + "vaciar:0d3f…:-"».
test('Drive: la vuelta de identificarse para soltar vacía la bóveda que se vio', async () => {
  sessionStorage.clear();
  const pasos: string[] = [];
  let reautenticado = false;
  const puerta = (root: HTMLElement) =>
    render(
      <PqVaultGate
        autoSignIn={false}
        actor={actor}
        tenant="acme"
        locale="es"
        product="drive"
        basePath="/drive"
        openVault={async () => {
          throw new PqVaultError('unavailable');
        }}
        resetVault={async (options) => {
          if (!reautenticado)
            throw new PqVaultError('source_reauth', undefined, {
              vault_id: '!pq_vista',
              version: 7,
            });
          const visto = options.expect
            ? options.expect.vault_id + '@' + options.expect.version
            : '-';
          pasos.push('vaciar:' + (options.release?.epoch ?? '-') + ':' + visto);
          return fakeVault({
            scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'drive' }),
          } as Partial<PqVault>);
        }}
        sourceReleaser={{
          frozen: async () => ({ mode: 'frozen', epoch: epoca, session: sesion }),
        }}
        navigate={(url) => pasos.push('navegar:' + url)}
      >
        <p data-secret="true">datos</p>
      </PqVaultGate>,
      root,
    );
  const primera = document.createElement('div');
  document.body.appendChild(primera);
  try {
    await act(() => puerta(primera));
    await confirmarVaciar();
    await until(() => pasos.some((p) => p.startsWith('navegar:')));
  } finally {
    await act(() => render(null, primera));
    primera.remove();
  }
  reautenticado = true;
  pasos.length = 0;
  const vuelta = document.createElement('div');
  document.body.appendChild(vuelta);
  try {
    await act(() => puerta(vuelta));
    await until(() => vuelta.querySelector('[data-secret]') !== null);
    expect(pasos).toEqual(['vaciar:' + epoca + ':!pq_vista@7']);
  } finally {
    await act(() => render(null, vuelta));
    vuelta.remove();
  }
});

// «Vaciar» del Drive suelta la fuente en el mismo paso (D17); si una fusión tiene
// cerrada la organización, el servidor no suelta ni vacía nada (503
// `private_storage_admission_closed`, `merging`). No es un fallo: se dice en el tono
// de un aviso, sin «no se pudieron abrir» en rojo, y no se repite solo. «Vaciar» sigue
// a mano para cuando acabe, y vacía la bóveda que se vio cuando la clave no la abrió.
//
// VISTO EN ROJO (2026-12-13): sin la rama de `merging`, «timeout waiting for
// condition» esperando el aviso (salía el fallo genérico `open/vault.merging`); sin
// guardar lo visto, «- "vaciar:0d3f…:!pq_vista@7", + "vaciar:0d3f…:-"»; y repitiendo
// el vaciado solo, «Received + 2» vaciados de más.
test('Drive: vaciar durante una fusión lo dice sin error, no repite solo y deja vaciar luego', async () => {
  sessionStorage.clear();
  const root = document.createElement('div');
  document.body.appendChild(root);
  const pasos: string[] = [];
  let fusion = true;
  try {
    await act(() => {
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="es"
          product="drive"
          openVault={async () => {
            throw new PqVaultError('wrong', undefined, { vault_id: '!pq_vista', version: 7 });
          }}
          resetVault={async (options) => {
            const visto = options.expect
              ? options.expect.vault_id + '@' + options.expect.version
              : '-';
            pasos.push('vaciar:' + (options.release?.epoch ?? '-') + ':' + visto);
            if (fusion) throw new PqVaultError('merging');
            return fakeVault({
              scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'drive' }),
            } as Partial<PqVault>);
          }}
          sourceReleaser={{
            frozen: async () => ({ mode: 'frozen', epoch: epoca, session: sesion }),
          }}
        >
          <p data-secret="true">datos</p>
        </PqVaultGate>,
        root,
      );
    });
    await confirmarVaciar();
    const aviso = catalogs.es['vault.releaseMerging'];
    await until(() => root.textContent?.includes(aviso) === true);
    const estado = [...root.querySelectorAll('[role="status"]')].find((n) =>
      n.textContent?.includes(aviso),
    );
    expect(estado?.className).toContain('text-text-muted');
    expect(root.querySelector('[role="alert"]')).toBeNull();
    expect(root.querySelector('.text-danger-text')).toBeNull();
    // No se repite solo.
    await new Promise((r) => setTimeout(r, 100));
    expect(pasos).toEqual(['vaciar:' + epoca + ':!pq_vista@7']);
    // Acabada la fusión, «Vaciar» otra vez, contra la misma bóveda vista.
    fusion = false;
    await confirmarVaciar();
    await until(() => root.querySelector('[data-secret]') !== null);
    expect(pasos).toEqual(['vaciar:' + epoca + ':!pq_vista@7', 'vaciar:' + epoca + ':!pq_vista@7']);
  } finally {
    await act(() => {
      render(null, root);
    });
    root.remove();
  }
});

// La fusión también puede llegar a una apertura que nadie pidió vaciar (crear la
// bóveda la primera vez escribe sus claves con el mismo PUT). Ahí «Vaciar» no
// arregla nada —la fusión no es de lo guardado— y ofrecerlo sería un vaciado que la
// persona no ha pedido ante una bóveda que no ha fallado (D14): solo «Reintentar».
//
// VISTO EN ROJO (2026-12-13) ofreciendo «Vaciar» siempre en la rama de `merging`:
// «expect(received).toBeUndefined() … Received: HTMLButtonElement» (el de «Vaciar»).
test('una fusión al abrir sin vaciar lo dice sin error y no ofrece vaciar', async () => {
  sessionStorage.clear();
  const root = document.createElement('div');
  document.body.appendChild(root);
  const pasos: string[] = [];
  let fusion = true;
  try {
    await act(() => {
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="es"
          product="mail"
          openVault={async () => {
            pasos.push('abrir');
            if (fusion) throw new PqVaultError('merging');
            return fakeVault({
              scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'mail' }),
            } as Partial<PqVault>);
          }}
          resetVault={async () => {
            pasos.push('vaciar');
            throw new Error('nadie pidió vaciar');
          }}
        >
          <p data-secret="true">datos</p>
        </PqVaultGate>,
        root,
      );
    });
    const aviso = catalogs.es['vault.releaseMerging'];
    await until(() => root.textContent?.includes(aviso) === true);
    expect(root.querySelector('[role="alert"]')).toBeNull();
    const botones = [...root.querySelectorAll('button')];
    expect(
      botones.find((b) => b.textContent?.trim() === catalogs.es['vault.empty']),
    ).toBeUndefined();
    const reintentar = botones.find((b) => b.textContent?.trim() === catalogs.es['action.retry']);
    expect(reintentar).toBeDefined();
    // Acabada la fusión, «Reintentar» abre sin vaciar nada.
    fusion = false;
    await act(() => {
      reintentar!.click();
    });
    await until(() => root.querySelector('[data-secret]') !== null);
    expect(pasos).toEqual(['abrir', 'abrir']);
  } finally {
    await act(() => {
      render(null, root);
    });
    root.remove();
  }
});

// Una marca de vaciado pendiente con lo visto deformado no vale: vaciar sin ello
// vaciaría la bóveda que hubiera, que nadie confirmó. Se abre sin vaciar.
//
// VISTO EN ROJO (2026-12-13) aceptando la marca sin lo visto: «- "abrir", + "vaciar"».
test('Drive: una marca de vaciado pendiente con lo visto deformado no vacía', async () => {
  sessionStorage.clear();
  sessionStorage.setItem(
    'sytue.vault-empty.drive',
    JSON.stringify({
      actor,
      tenant: 'acme',
      product: 'drive',
      epoch: epoca,
      expect: { vault_id: 5, version: 'siete' },
      at: Date.now(),
    }),
  );
  const pasos: string[] = [];
  const root = document.createElement('div');
  document.body.appendChild(root);
  try {
    await act(() =>
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="es"
          product="drive"
          openVault={async () => {
            pasos.push('abrir');
            return fakeVault({
              scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'drive' }),
            } as Partial<PqVault>);
          }}
          resetVault={async () => {
            pasos.push('vaciar');
            return fakeVault({
              scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'drive' }),
            } as Partial<PqVault>);
          }}
          sourceReleaser={{
            frozen: async () => ({ mode: 'frozen', epoch: epoca, session: sesion }),
          }}
        >
          <p data-secret="true">datos</p>
        </PqVaultGate>,
        root,
      ),
    );
    await until(() => root.querySelector('[data-secret]') !== null);
    expect(pasos).toEqual(['abrir']);
    expect(sessionStorage.getItem('sytue.vault-empty.drive')).toBeNull();
  } finally {
    await act(() => render(null, root));
    root.remove();
  }
});

// Si a la vuelta de identificarse el servicio vuelve a pedirlo (una identificación que
// nunca le basta: una passkey sin verificación de usuario en una cuenta con segundo
// factor, un reloj desfasado), la puerta no manda otra vez a Sytue ID: se para en el
// aviso con «Vaciar», y otro viaje es otro clic de la persona.
//
// VISTO EN ROJO (2026-12-13) sin `returnedFromReauth`: «timeout waiting for
// condition» esperando el botón «Vaciar»: la vuelta volvía a mandar a identificarse
// y la puerta se quedaba ocupada.
test('Drive: si a la vuelta soltar sigue pidiendo identificarse, no vuelve a mandar a Sytue ID', async () => {
  sessionStorage.clear();
  const pasos: string[] = [];
  const puerta = (root: HTMLElement) =>
    render(
      <PqVaultGate
        autoSignIn={false}
        actor={actor}
        tenant="acme"
        locale="es"
        product="drive"
        basePath="/drive"
        openVault={async () => {
          throw new PqVaultError('unavailable');
        }}
        resetVault={async (options) => {
          pasos.push('vaciar:' + (options.release ? options.release.epoch : '-'));
          throw new PqVaultError('source_reauth');
        }}
        sourceReleaser={{
          frozen: async () => ({ mode: 'frozen', epoch: epoca, session: sesion }),
        }}
        navigate={(url) => pasos.push('navegar:' + url)}
      >
        <p data-secret="true">datos</p>
      </PqVaultGate>,
      root,
    );
  const primera = document.createElement('div');
  document.body.appendChild(primera);
  try {
    await act(() => puerta(primera));
    await confirmarVaciar();
    await until(() => pasos.some((p) => p.startsWith('navegar:')));
  } finally {
    await act(() => render(null, primera));
    primera.remove();
  }
  pasos.length = 0;
  const vuelta = document.createElement('div');
  document.body.appendChild(vuelta);
  try {
    await act(() => puerta(vuelta));
    await until(() =>
      [...vuelta.querySelectorAll('button')].some(
        (b) => b.textContent?.trim() === 'Vaciar los datos cifrados',
      ),
    );
    expect(pasos).toEqual(['vaciar:' + epoca]);
    expect(pasos.some((p) => p.startsWith('navegar:'))).toBe(false);
    expect(sessionStorage.getItem('sytue.vault-empty.drive')).toBeNull();
  } finally {
    await act(() => render(null, vuelta));
    vuelta.remove();
  }
});

// VISTO EN ROJO (2026-12-13) recordando el vaciado como uno sin fuente
// (`rememberResetIntent`): la marca `sytue.vault-empty.drive` no llegaba a ponerse.
test('Drive: si hay que volver a entrar al vaciar, a la vuelta vacía soltando la época', async () => {
  sessionStorage.clear();
  const pasos: string[] = [];
  let sesionViva = false;
  const puerta = (root: HTMLElement) =>
    render(
      <PqVaultGate
        autoSignIn={false}
        actor={actor}
        tenant="acme"
        locale="es"
        product="drive"
        openVault={async () => {
          throw new PqVaultError('unavailable');
        }}
        resetVault={async (options) => {
          if (!sesionViva) throw new PqVaultError('signin');
          pasos.push('vaciar:' + (options.release ? options.release.epoch : '-'));
          return fakeVault({
            scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'drive' }),
          } as Partial<PqVault>);
        }}
        sourceReleaser={{
          frozen: async () => ({ mode: 'frozen', epoch: epoca, session: sesion }),
        }}
      >
        <p data-secret="true">datos</p>
      </PqVaultGate>,
      root,
    );
  const primera = document.createElement('div');
  document.body.appendChild(primera);
  try {
    await act(() => puerta(primera));
    await confirmarVaciar();
    await until(() => sessionStorage.getItem('sytue.vault-empty.drive') !== null);
    expect(sessionStorage.getItem('sytue.vault-reset.drive')).toBeNull();
  } finally {
    await act(() => render(null, primera));
    primera.remove();
  }
  sesionViva = true;
  const vuelta = document.createElement('div');
  document.body.appendChild(vuelta);
  try {
    await act(() => puerta(vuelta));
    await until(() => vuelta.querySelector('[data-secret]') !== null);
    expect(pasos).toEqual(['vaciar:' + epoca]);
  } finally {
    await act(() => render(null, vuelta));
    vuelta.remove();
  }
});

// La vuelta vacía la bóveda que se vio al confirmar (el `expect` del fallo `wrong`), no
// la que haya entonces: lo publicado mientras la persona se identificaba no lo vio nadie.
//
// VISTO EN ROJO (2026-12-13) sin guardar lo visto en la marca: «- "vaciar:!pqv_v@1",
// + "vaciar:-"» a la vuelta.
test('vaciar que pide identificarse antes de tocar la bóveda vacía a la vuelta, una sola vez', async () => {
  sessionStorage.clear();
  const calendario = () =>
    fakeVault({
      scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'calendar' }),
    } as Partial<PqVault>);
  const pasos: string[] = [];
  let falta = true;
  const puerta = (root: HTMLElement) =>
    render(
      <PqVaultGate
        autoSignIn={false}
        actor={actor}
        tenant="acme"
        locale="es"
        product="calendar"
        openVault={async () => {
          pasos.push('abrir');
          if (falta) throw new PqVaultError('wrong', undefined, { vault_id: '!pqv_v', version: 1 });
          return calendario();
        }}
        resetVault={async (options) => {
          const visto = options.expect
            ? options.expect.vault_id + '@' + options.expect.version
            : '-';
          pasos.push('vaciar:' + visto);
          // A este navegador le falta la clave de desbloqueo: no se ha vaciado nada.
          if (falta) throw new PqVaultError('signin');
          return calendario();
        }}
      >
        <p data-secret="true">datos</p>
      </PqVaultGate>,
      root,
    );
  const primera = document.createElement('div');
  document.body.appendChild(primera);
  try {
    await act(() => puerta(primera));
    await confirmarVaciar();
    await until(() =>
      [...document.querySelectorAll('button')].some((b) =>
        (b.textContent ?? '').includes('Iniciar sesión'),
      ),
    );
    expect(pasos).toEqual(['abrir', 'vaciar:!pqv_v@1']);
  } finally {
    await act(() => render(null, primera));
    primera.remove();
  }
  falta = false;
  pasos.length = 0;
  const vuelta = document.createElement('div');
  document.body.appendChild(vuelta);
  try {
    await act(() => puerta(vuelta));
    await until(() => vuelta.querySelector('[data-secret]') !== null);
    // A la vuelta vacía directamente, sin abrir la bóveda de antes, y la que se vio.
    expect(pasos).toEqual(['vaciar:!pqv_v@1']);
  } finally {
    await act(() => render(null, vuelta));
    vuelta.remove();
  }
  // Una tercera apertura ya no vacía.
  pasos.length = 0;
  const otra = document.createElement('div');
  document.body.appendChild(otra);
  try {
    await act(() => puerta(otra));
    await until(() => otra.querySelector('[data-secret]') !== null);
    expect(pasos).toEqual(['abrir']);
  } finally {
    await act(() => render(null, otra));
    otra.remove();
  }
});

/*
 * El barrido de pantallas (`test/e2e/mobile-audit.mjs`) reconoce esta puerta con
 * `estadoPuertaCifrado` para volver a entrar cuando a su contexto le falta la clave
 * de desbloqueo. Sin eso medía la puerta como si fuera la app, y el `/edit?id=` de
 * Docus no se resolvía en ningún perfil salvo el primero (2026-11-19 a 23). Si la
 * puerta cambia de forma, esta prueba avisa antes de que el barrido vuelva a medir
 * el aviso en silencio.
 */
test('PqVaultGate with another device copying into the vault waits, retries or cancels that copy', async () => {
  const root = document.createElement('div');
  document.body.appendChild(root);
  let opens = 0,
    cancels = 0;
  let copying = true;
  const findButton = (text: string): HTMLButtonElement | undefined =>
    [...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === text);
  try {
    await act(() => {
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="es"
          product="drive"
          openVault={async () => {
            opens++;
            return fakeVault({
              scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'drive' }),
            });
          }}
          prepare={async () => {
            if (copying) throw new PqVaultError('copy');
          }}
          cancelCopy={async (options) => {
            cancels++;
            expect(options.product).toBe('drive');
            copying = false;
          }}
        >
          <p data-secret="true">datos</p>
        </PqVaultGate>,
        root,
      );
    });
    await until(() => findButton('Cancelar la copia') !== undefined);
    expect(root.textContent).toContain(
      'Otro dispositivo está pasando tu Drive a la bóveda cifrada',
    );
    expect(root.querySelector('[data-secret]')).toBeNull();
    // Las apps ya no pasan su Drive de Matrix a la bóveda (ADR 0091): cancelar no
    // promete repetir la copia en ese dispositivo, que ya no sabe hacerla.
    // VISTO EN ROJO (2026-12-06): «Expected to not contain: "desde ese dispositivo"».
    expect(root.textContent).toContain('Si esa copia se ha quedado parada, puedes cancelarla');
    expect(root.textContent).not.toContain('desde ese dispositivo');
    // Ni «vaciar» ni «volver a entrar»: no es un problema de clave.
    expect(findButton('Vaciar los datos cifrados')).toBeUndefined();
    await act(() => {
      findButton('Reintentar')!.click();
    });
    await until(() => opens === 2 && findButton('Cancelar la copia') !== undefined);
    expect(cancels).toBe(0);
    await act(() => {
      findButton('Cancelar la copia')!.click();
    });
    await until(() => root.querySelector('[data-secret]') !== null);
    expect(cancels).toBe(1);
  } finally {
    await act(() => {
      render(null, root);
    });
    root.remove();
  }
});

test('el barrido reconoce la puerta: abriendo, cerrada y abierta (también con sus detalles a la vista)', async () => {
  expect(PERFIL_CIFRADO).toBe(pqVaultProfile);
  const estado = (): string => estadoPuertaCifrado(PERFIL_CIFRADO);
  const root = document.createElement('div');
  document.body.appendChild(root);
  const montar = async (openVault: () => Promise<PqVault>): Promise<void> => {
    await act(() => {
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="de"
          product="docs"
          openVault={openVault}
        >
          <p data-app="true">Recientes</p>
        </PqVaultGate>,
        root,
      );
    });
  };
  const desmontar = async (): Promise<void> => {
    await act(() => {
      render(null, root);
    });
  };
  try {
    // Preguntando al puente: todavía no se sabe si hará falta entrar.
    await montar(() => new Promise<PqVault>(() => {}));
    await until(() => root.querySelector('[role="status"]') !== null);
    expect(estado()).toBe('abriendo');
    await desmontar();

    // Sin la clave en este navegador (`signin`) o con una que no abre (`wrong`).
    for (const motivo of ['signin', 'wrong'] as const) {
      await montar(async () => {
        throw new PqVaultError(motivo);
      });
      await until(() => root.querySelector('button') !== null);
      expect(root.querySelector('[data-app]')).toBeNull();
      expect(estado()).toBe('cerrada');
      await desmontar();
    }

    // Abierta: está la app, y el perfil solo sale en el diálogo de detalles.
    await montar(async () =>
      fakeVault({ scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'docs' }) }),
    );
    await until(() => root.querySelector('[data-app]') !== null);
    expect(estado()).toBe('abierta');
    // El único botón de la puerta abierta es el candado de los detalles.
    await act(() => {
      root.querySelector('button')!.click();
    });
    await until(() => document.querySelector('[role="dialog"]') !== null);
    expect(document.querySelector('[role="dialog"]')!.textContent).toContain(pqVaultProfile);
    expect(estado()).toBe('abierta');
  } finally {
    await desmontar();
    root.remove();
  }
});

test('un fallo genérico lleva en «Más información» y en la consola su código corto, sin datos', async () => {
  const root = document.createElement('div');
  document.body.appendChild(root);
  const warnings: string[] = [];
  const warn = console.warn;
  console.warn = (...args: unknown[]) => {
    warnings.push(args.map(String).join(' '));
  };
  // Lo que deja una importación de Drive que no entra: un error con su comprobación.
  const failure = Object.assign(new Error('https://drive.example/rows?nombre=informe.pdf'), {
    name: 'DriveImportError',
    reason: 'invalid',
    check: 'row_heads',
  });
  try {
    await act(() => {
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="es"
          product="notes"
          openVault={async () => fakeVault()}
          prepare={async () => {
            throw failure;
          }}
        >
          {() => <p data-ready="true">dentro</p>}
        </PqVaultGate>,
        root,
      );
    });
    await until(() => root.querySelector('[data-sytue-boveda-fallo]') !== null);
    const code = root.querySelector('[data-sytue-boveda-fallo]');
    expect(code?.getAttribute('data-sytue-boveda-fallo')).toBe('prepare/drive.import.row_heads');
    expect(code?.closest('details')).not.toBeNull();
    expect(code?.textContent).toBe('prepare/drive.import.row_heads');
    expect(warnings.some((w) => w.includes('prepare/drive.import.row_heads'))).toBe(true);
    expect(root.textContent).not.toContain('informe.pdf');
    expect(warnings.join('\n')).not.toContain('informe.pdf');
    expect(root.querySelector('[data-ready]')).toBeNull();
  } finally {
    console.warn = warn;
    await act(() => {
      render(null, root);
    });
    root.remove();
  }
});

/**
 * Pinta una puerta cuya apertura falla con `fallos`, uno por intento, y abre al
 * acabarse. `donde` dice si fallan al abrir la bóveda o al preparar la app sobre ella.
 * Devuelve qué se ve tras cada fallo: los botones y si «Vaciar» está.
 */
async function fallosSeguidos(opciones: {
  product: 'drive' | 'mail' | 'notes';
  donde: 'open' | 'prepare';
  fallos: unknown[];
}): Promise<{
  vistos: { codigo: string | null; vaciar: boolean; reintentar: boolean; texto: string }[];
  pasos: string[];
  abierta: boolean;
}> {
  const root = document.createElement('div');
  document.body.appendChild(root);
  const pasos: string[] = [];
  const warn = console.warn;
  console.warn = () => {};
  const scope = Object.freeze({ tenant: 'acme', subject: actor, product: opciones.product });
  let intento = 0;
  const siguiente = (): void => {
    const fallo = opciones.fallos[intento++];
    if (fallo !== undefined) throw fallo;
  };
  const boton = (text: string): HTMLButtonElement | undefined =>
    [...root.querySelectorAll('button')].find((b) => b.textContent?.trim() === text);
  const vistos: { codigo: string | null; vaciar: boolean; reintentar: boolean; texto: string }[] =
    [];
  try {
    await act(() => {
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="es"
          product={opciones.product}
          openVault={async () => {
            if (opciones.donde === 'open') siguiente();
            return fakeVault({ scope } as Partial<PqVault>);
          }}
          resetVault={async () => {
            pasos.push('vaciar');
            return fakeVault({ scope } as Partial<PqVault>);
          }}
          sourceReleaser={
            opciones.product === 'drive'
              ? { frozen: async () => ({ mode: 'private', epoch: epoca, session: sesion }) }
              : null
          }
          prepare={async () => {
            if (opciones.donde === 'prepare') siguiente();
          }}
          navigate={() => pasos.push('navegar')}
        >
          {() => <p data-ready="true">dentro</p>}
        </PqVaultGate>,
        root,
      );
    });
    for (let i = 0; i < opciones.fallos.length; i++) {
      await until(() => root.querySelector('[data-sytue-boveda-fallo]') !== null);
      vistos.push({
        codigo: root.querySelector('[data-sytue-boveda-fallo]')?.textContent ?? null,
        vaciar: boton('Vaciar los datos cifrados') !== undefined,
        reintentar: boton('Reintentar') !== undefined,
        texto: root.querySelector('[role="alert"]')?.textContent ?? '',
      });
      await act(() => {
        boton('Reintentar')!.click();
      });
    }
    await until(() => root.querySelector('[data-ready]') !== null);
    return { vistos, pasos, abierta: true };
  } finally {
    console.warn = warn;
    await act(() => {
      render(null, root);
    });
    root.remove();
  }
}

const conNombre = (name: string, campos: Record<string, unknown>): Error =>
  Object.assign(new Error('https://drive.example/rows?nombre=informe.pdf'), { name, ...campos });

// Vaciar el Drive suelta la fuente (se pierde lo escrito desde que pasó a la bóveda) y
// estrena la bóveda del Drive entero: ante un fallo pasajero de la preparación —sin
// red, un 5xx, un 429, la sesión, el acceso, un plazo— la bóveda está bien y la
// salida es reintentar, como en el nativo (`vaciarArreglaDrive`). Solo una comprobación
// de la importación (lo guardado) deja vaciar.
//
// VISTO EN ROJO (2026-12-06), antes de mirar el fallo: «- "vaciar": false, + "vaciar":
// true» en los siete pasajeros (de `prepare/network` a
// `prepare/vault.unavailable.copy_keys_get_502`).
test('Drive: un fallo pasajero al preparar el Drive deja reintentar, y vaciar solo si lo guardado no cuadra', async () => {
  const { vistos, pasos } = await fallosSeguidos({
    product: 'drive',
    donde: 'prepare',
    fallos: [
      new TypeError('Failed to fetch'),
      conNombre('HttpError', { status: 503 }),
      conNombre('HttpError', { status: 429 }),
      conNombre('HttpError', { status: 401 }),
      conNombre('HttpError', { status: 403 }),
      new DOMException('Timed out', 'TimeoutError'),
      pqVaultUnavailable('copy_keys_get', 502, ''),
      conNombre('DriveImportError', { reason: 'invalid', check: 'source_mode' }),
    ],
  });
  expect(vistos.map(({ codigo, vaciar, reintentar }) => ({ codigo, vaciar, reintentar }))).toEqual([
    { codigo: 'prepare/network', vaciar: false, reintentar: true },
    { codigo: 'prepare/http.503', vaciar: false, reintentar: true },
    { codigo: 'prepare/http.429', vaciar: false, reintentar: true },
    { codigo: 'prepare/http.401', vaciar: false, reintentar: true },
    { codigo: 'prepare/http.403', vaciar: false, reintentar: true },
    { codigo: 'prepare/aborted', vaciar: false, reintentar: true },
    { codigo: 'prepare/vault.unavailable.copy_keys_get_502', vaciar: false, reintentar: true },
    { codigo: 'prepare/drive.import.source_mode', vaciar: true, reintentar: true },
  ]);
  // Sin «Vaciar», el aviso tampoco lo promete.
  expect(vistos[0]!.texto).toBe('No se pudo configurar el cifrado. Vuelve a intentarlo.');
  expect(vistos.at(-1)!.texto).toContain('puedes vaciar');
  // Reintentar nunca soltó la fuente ni vació nada.
  expect(pasos).toEqual([]);
});

// Abrir la bóveda del Drive, y la de las demás apps, sigue ofreciendo vaciar cuando el
// fallo puede venir de lo guardado o no se sabe de dónde viene: es la salida de una
// bóveda que no abre, y la confirmación pide las dos casillas.
//
// VISTO EN ROJO (2026-12-06), aplicando a mano la regla del Drive abierto también al
// abrir: «"codigo": "open/vault.unavailable", - "vaciar": true, + "vaciar": false».
test('Drive: si lo que falla es abrir la bóveda, vaciar sigue ahí', async () => {
  const { vistos } = await fallosSeguidos({
    product: 'drive',
    donde: 'open',
    fallos: [new PqVaultError('unavailable')],
  });
  expect(vistos.map(({ codigo, vaciar }) => ({ codigo, vaciar }))).toEqual([
    { codigo: 'open/vault.unavailable', vaciar: true },
  ]);
});

// Un fallo pasajero al ABRIR la bóveda —sin red, un 5xx, un 429, la sesión o el acceso
// (401, 403), un plazo— deja reintentar y volver a entrar, y ya no vaciar (D14), en el
// Drive y en las demás apps como en Mail: vaciar el Drive suelta la fuente y estrena el
// Drive entero, y en las demás apps borra lo que solo está en la bóveda, por un corte de
// red. Es la regla de la puerta nativa (`BovedaFallo` con `vaciable`).
//
// VISTO EN ROJO (2026-12-07), con la puerta ofreciendo vaciar al abrir fuera de Mail:
// «- "vaciar": false, + "vaciar": true» en los seis pasajeros, en Drive y en Notes.
test('un fallo pasajero al abrir la bóveda no ofrece vaciar, en Drive ni en las demás apps', async () => {
  for (const product of ['drive', 'notes'] as const) {
    const { vistos, pasos } = await fallosSeguidos({
      product,
      donde: 'open',
      fallos: [
        new TypeError('Failed to fetch'),
        pqVaultUnavailable('keys_get', 503, ''),
        pqVaultUnavailable('keys_get', 429, ''),
        pqVaultUnavailable('keys_get', 401, ''),
        pqVaultUnavailable('keys_get', 403, ''),
        new DOMException('Timed out', 'TimeoutError'),
        pqVaultUnavailable('keys_put_no_vault'),
      ],
    });
    expect(
      vistos.map(({ codigo, vaciar, reintentar }) => ({ codigo, vaciar, reintentar })),
    ).toEqual([
      { codigo: 'open/network', vaciar: false, reintentar: true },
      { codigo: 'open/vault.unavailable.keys_get_503', vaciar: false, reintentar: true },
      { codigo: 'open/vault.unavailable.keys_get_429', vaciar: false, reintentar: true },
      { codigo: 'open/vault.unavailable.keys_get_401', vaciar: false, reintentar: true },
      { codigo: 'open/vault.unavailable.keys_get_403', vaciar: false, reintentar: true },
      { codigo: 'open/aborted', vaciar: false, reintentar: true },
      // Lo que puede venir de lo guardado sigue dejando vaciar.
      { codigo: 'open/vault.unavailable.keys_put_no_vault', vaciar: true, reintentar: true },
    ]);
    // Sin «Vaciar», el aviso tampoco lo promete.
    expect(vistos[0]!.texto).toBe('No se pudo configurar el cifrado. Vuelve a intentarlo.');
    expect(pasos).toEqual([]);
  }
});

// Si lo que falla es el vaciado ya confirmado, «Vaciar» sigue aunque el fallo sea
// pasajero: no se tocó nada y es repetir lo que la persona pidió, confirmándolo otra
// vez, como al soltar la fuente (`release`) y como la puerta nativa (`vaciando`).
//
// VISTO EN ROJO (2026-12-07), sin `vaciando`: «expect(received).toBeDefined() Received:
// undefined» al buscar «Vaciar» tras el 503 del vaciado.
test('un vaciado que falla por un fallo pasajero deja repetirlo, confirmándolo otra vez', async () => {
  const root = document.createElement('div');
  document.body.appendChild(root);
  const warn = console.warn;
  console.warn = () => {};
  let resets = 0;
  const boton = (text: string): HTMLButtonElement | undefined =>
    [...root.querySelectorAll('button')].find((b) => b.textContent?.trim() === text);
  try {
    await act(() => {
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="es"
          product="notes"
          openVault={async () => {
            throw new PqVaultError('wrong', undefined, { vault_id: '!pqv_vista', version: 4 });
          }}
          resetVault={async () => {
            resets++;
            if (resets === 1) throw pqVaultUnavailable('keys_put', 503, '');
            return fakeVault();
          }}
        >
          <p data-secret="true">datos</p>
        </PqVaultGate>,
        root,
      );
    });
    await confirmarVaciar();
    await until(() => root.querySelector('[data-sytue-boveda-fallo]') !== null);
    expect(root.querySelector('[data-sytue-boveda-fallo]')?.textContent).toBe(
      'open/vault.unavailable.keys_put_503',
    );
    expect(resets).toBe(1);
    expect(boton('Vaciar los datos cifrados')).toBeDefined();
    expect(boton('Reintentar')).toBeDefined();
    await confirmarVaciar();
    await until(() => root.querySelector('[data-secret]') !== null);
    expect(resets).toBe(2);
  } finally {
    console.warn = warn;
    await act(() => {
      render(null, root);
    });
    root.remove();
  }
});

// Con la autoridad del correo en la bóveda, vaciar borra el correo recibido desde el
// traspaso: un corte de red, un 5xx, la sesión o el acceso dejan solo reintentar, al
// abrir la bóveda y al preparar el correo (`falloAjenoALoGuardado`, como el nativo).
// Lo que puede venir de lo guardado, o no se sabe de dónde viene, sigue dejando vaciar.
//
// VISTO EN ROJO (2026-12-06), antes de mirar el fallo: «- "vaciar": false, + "vaciar":
// true» en los tres primeros (la red y el 503 tras el núcleo, y el 403
// `storage_access_denied`).
test('Mail: un fallo de la red, el servidor, la sesión o el acceso no ofrece vaciar el correo', async () => {
  const rechazoTras = (error: unknown) =>
    Object.defineProperty(new Error('crypto_rejected'), 'hostFailure', {
      value: { method: 'source.capabilities', error },
    });
  const alPreparar = await fallosSeguidos({
    product: 'mail',
    donde: 'prepare',
    fallos: [
      rechazoTras(new TypeError('Failed to fetch')),
      rechazoTras(conNombre('HttpError', { status: 503 })),
      conNombre('HttpError', { status: 403, body: '{"error":{"code":"storage_access_denied"}}' }),
      new Error('crypto_rejected'),
    ],
  });
  expect(
    alPreparar.vistos.map(({ codigo, vaciar, reintentar }) => ({ codigo, vaciar, reintentar })),
  ).toEqual([
    {
      codigo: 'prepare/error.Error.crypto_rejected.host.source.capabilities.network',
      vaciar: false,
      reintentar: true,
    },
    {
      codigo: 'prepare/error.Error.crypto_rejected.host.source.capabilities.http.503',
      vaciar: false,
      reintentar: true,
    },
    { codigo: 'prepare/http.403.storage_access_denied', vaciar: false, reintentar: true },
    { codigo: 'prepare/error.Error.crypto_rejected', vaciar: true, reintentar: true },
  ]);
  const alAbrir = await fallosSeguidos({
    product: 'mail',
    donde: 'open',
    fallos: [pqVaultUnavailable('keys_get', 503, ''), pqVaultUnavailable('keys_put_no_vault')],
  });
  expect(alAbrir.vistos.map(({ codigo, vaciar }) => ({ codigo, vaciar }))).toEqual([
    { codigo: 'open/vault.unavailable.keys_get_503', vaciar: false },
    { codigo: 'open/vault.unavailable.keys_put_no_vault', vaciar: true },
  ]);
  expect([...alPreparar.pasos, ...alAbrir.pasos]).toEqual([]);
});

// El núcleo de Mail pide la autoridad a Rooms, las capacidades y la inscripción por el
// puerto de servicio, que devuelve la respuesta con su estado: un 503 o un 429 no hace
// fallar el puerto y solo llega en el motivo del núcleo (`coreReason`). Es el
// `vault.failed` de Mail más habitual, y vaciar por él borraba el correo recibido desde
// el traspaso. Un motivo que no es del servidor sigue dejando vaciar.
//
// VISTO EN ROJO (2026-12-06), sin leer el motivo del núcleo: «- "vaciar": false, +
// "vaciar": true» en los tres primeros.
test('Mail: lo que el servidor contestó al núcleo tampoco ofrece vaciar el correo', async () => {
  const rechazo = (motivo: string) =>
    Object.defineProperty(
      Object.defineProperty(new Error('crypto_rejected'), 'coreReason', { value: motivo }),
      'vaultStep',
      { value: 'mail.motor' },
    );
  const { vistos, pasos } = await fallosSeguidos({
    product: 'mail',
    donde: 'prepare',
    fallos: [
      rechazo('abrir.autoridad.http_503'),
      rechazo('abrir.inscripcion.http_429'),
      rechazo('abrir.preparar.plazo'),
      rechazo('abrir.preparar.entrada_no_lista.no_listo'),
    ],
  });
  const codigo = (motivo: string) =>
    `prepare/mail.motor.error.Error.crypto_rejected.core.${motivo}`;
  expect(vistos.map(({ codigo, vaciar, reintentar }) => ({ codigo, vaciar, reintentar }))).toEqual([
    { codigo: codigo('abrir.autoridad.http_503'), vaciar: false, reintentar: true },
    { codigo: codigo('abrir.inscripcion.http_429'), vaciar: false, reintentar: true },
    { codigo: codigo('abrir.preparar.plazo'), vaciar: false, reintentar: true },
    { codigo: codigo('abrir.preparar.entrada_no_lista.no_listo'), vaciar: true, reintentar: true },
  ]);
  // Sin «Vaciar», el aviso tampoco lo promete; y reintentar no vació nada.
  expect(vistos[0]!.texto).toBe('No se pudo configurar el cifrado. Vuelve a intentarlo.');
  expect(pasos).toEqual([]);
});

/**
 * Pinta la puerta de `product` con un fallo de lo guardado al preparar, abre «Vaciar» y
 * devuelve lo que se lee: el aviso, los botones de la puerta y el diálogo de confirmar.
 */
async function loQueDiceVaciar(
  product: 'drive' | 'mail',
  sourceRetired: () => Promise<boolean> = async () => false,
): Promise<{
  aviso: string;
  botones: string[];
  dialogo: string;
  casilla: string;
}> {
  sessionStorage.clear();
  const root = document.createElement('div');
  document.body.appendChild(root);
  const warn = console.warn;
  console.warn = () => {};
  const scope = Object.freeze({ tenant: 'acme', subject: actor, product });
  const boton = (text: string): HTMLButtonElement | undefined =>
    [...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === text);
  try {
    await act(() => {
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="es"
          product={product}
          openVault={async () => fakeVault({ scope } as Partial<PqVault>)}
          resetVault={async () => fakeVault({ scope } as Partial<PqVault>)}
          sourceReleaser={null}
          sourceRetired={sourceRetired}
          prepare={async () => {
            // Mail: un rechazo del núcleo que no es de la red ni del servidor (puede venir
            // de lo guardado). Drive: una comprobación de la importación.
            throw product === 'mail'
              ? new Error('crypto_rejected')
              : conNombre('DriveImportError', { reason: 'invalid', check: 'source_mode' });
          }}
          navigate={() => {}}
        >
          {() => <p data-ready="true">dentro</p>}
        </PqVaultGate>,
        root,
      );
    });
    await until(() => boton('Vaciar los datos cifrados') !== undefined);
    const aviso = root.querySelector('[role="alert"]')?.textContent ?? '';
    const botones = [...root.querySelectorAll('button')].map((b) => b.textContent?.trim() ?? '');
    await act(() => {
      boton('Vaciar los datos cifrados')!.click();
    });
    await until(() => document.querySelector('input[type="checkbox"]') !== null);
    const casilla = document.querySelector('input[type="checkbox"]')!;
    const etiqueta = casilla.closest('label')?.textContent ?? '';
    const dialogo = casilla.closest('[role="dialog"]')?.textContent ?? document.body.textContent;
    return { aviso, botones, dialogo: dialogo ?? '', casilla: etiqueta.trim() };
  } finally {
    console.warn = warn;
    await act(() => {
      render(null, root);
    });
    root.remove();
  }
}

// En Mail, vaciar borra el correo recibido desde el traspaso, la copia de lo enviado y
// los cambios, y cancela lo programado: el diálogo lo dice antes de la casilla, y el
// aviso ya no habla de «la clave perdida» (D11). La puerta sigue dejando reintentar y
// volver a entrar. Drive sigue con el texto común.
//
// VISTO EN ROJO (2026-12-07): con los textos comunes también en Mail, «Expected: "No se
// pudo abrir tu correo cifrado…" Received: "No se pudieron abrir los datos cifrados…"»;
// con solo el cuerpo común, «Expected to contain: "Se borra el correo cifrado…"»; con
// solo la casilla común, «Received: "Entiendo que se borrarán los datos cifrados con la
// clave perdida"»; y con los de Mail también en Drive, «Received: "No se pudo abrir tu
// correo cifrado…"».
test('Mail: vaciar dice lo que se pierde del correo, y Drive sigue con el texto común', async () => {
  const es = catalogs.es;
  const correo = await loQueDiceVaciar('mail');
  expect(correo.aviso).toBe(es['vault.failedMail']);
  expect(correo.botones).toEqual(
    expect.arrayContaining([
      'Reintentar',
      'Volver a entrar en Sytue ID',
      'Vaciar los datos cifrados',
    ]),
  );
  expect(correo.dialogo).toContain(es['vault.emptyMailBody']);
  expect(correo.dialogo).not.toContain(es['vault.emptyBody']);
  expect(correo.casilla).toBe(es['vault.emptyMailUnderstood']);

  const drive = await loQueDiceVaciar('drive');
  expect(drive.aviso).toBe(es['vault.failed']);
  expect(drive.dialogo).toContain(es['vault.emptyBody']);
  expect(drive.dialogo).not.toContain(es['vault.emptyMailBody']);
  expect(drive.casilla).toBe(es['vault.emptyUnderstood']);
});

// A los días de importarse el correo, el servidor retira su copia: vaciar la bóveda ya no lo
// devuelve. Prometer que «vuelve a empezar con la copia que guardó el servidor» lo perdía
// sin avisar. Se pregunta al pulsar «Vaciar», no al abrir, y ante la duda se pierde.
test('Mail: con la copia del servidor retirada, vaciar dice que el correo se pierde para siempre', async () => {
  const es = catalogs.es;
  let preguntas = 0;
  for (const retirada of [
    async () => (preguntas++, true),
    async () => Promise.reject(new Error('no se puede leer')),
  ]) {
    const correo = await loQueDiceVaciar('mail', retirada);
    expect(correo.dialogo).toContain(es['vault.emptyMailLostBody']);
    expect(correo.dialogo).not.toContain(es['vault.emptyMailBody']);
    expect(correo.casilla).toBe(es['vault.emptyMailLostUnderstood']);
  }
  expect(preguntas).toBe(1);

  // El Drive no pregunta por la fuente del correo.
  const drive = await loQueDiceVaciar('drive', async () => (preguntas++, true));
  expect(drive.dialogo).toContain(es['vault.emptyBody']);
  expect(preguntas).toBe(1);
});

/**
 * Pinta la puerta de `product` con `fallo` al preparar mientras dure la fusión, y
 * devuelve lo que se ve: el aviso, si hay alerta, código o «Vaciar», cuántas veces se
 * preparó sola, y si «Reintentar» abre cuando acaba.
 */
async function fusionAlPreparar(
  product: 'drive' | 'mail',
  fallo: unknown,
): Promise<{
  aviso: boolean;
  alerta: boolean;
  codigo: string | null;
  vaciar: boolean;
  preparadas: number;
  abreAlAcabar: boolean;
}> {
  sessionStorage.clear();
  const root = document.createElement('div');
  document.body.appendChild(root);
  const warn = console.warn;
  console.warn = () => {};
  const scope = Object.freeze({ tenant: 'acme', subject: actor, product });
  const boton = (text: string): HTMLButtonElement | undefined =>
    [...root.querySelectorAll('button')].find((b) => b.textContent?.trim() === text);
  let fusion = true;
  let preparadas = 0;
  try {
    await act(() => {
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="es"
          product={product}
          openVault={async () => fakeVault({ scope } as Partial<PqVault>)}
          resetVault={async () => {
            throw new Error('nadie pidió vaciar');
          }}
          sourceReleaser={
            product === 'drive'
              ? { frozen: async () => ({ mode: 'frozen', epoch: epoca, session: sesion }) }
              : null
          }
          prepare={async () => {
            preparadas++;
            if (fusion) throw fallo;
          }}
          navigate={() => {}}
        >
          {() => <p data-ready="true">dentro</p>}
        </PqVaultGate>,
        root,
      );
    });
    const texto = catalogs.es['vault.releaseMerging'];
    await until(
      () =>
        root.textContent?.includes(texto) === true ||
        root.querySelector('[data-sytue-boveda-fallo]') !== null,
    );
    // Sin repetir sola: la fusión puede durar.
    await new Promise((r) => setTimeout(r, 100));
    const visto = {
      aviso: root.textContent?.includes(texto) === true,
      alerta: root.querySelector('[role="alert"]') !== null,
      codigo: root.querySelector('[data-sytue-boveda-fallo]')?.textContent ?? null,
      vaciar: boton(catalogs.es['vault.empty']) !== undefined,
      preparadas,
    };
    fusion = false;
    await act(() => {
      boton(catalogs.es['action.retry'])?.click();
    });
    let abreAlAcabar = true;
    await until(() => root.querySelector('[data-ready]') !== null).catch(() => {
      abreAlAcabar = false;
    });
    return { ...visto, abreAlAcabar };
  } finally {
    console.warn = warn;
    await act(() => {
      render(null, root);
    });
    root.remove();
  }
}

// La fusión también llega con la bóveda ya abierta, al preparar la app, y no siempre
// como `PqVaultError('merging')`:
// - En Mail escribe el núcleo de cifrado: la bóveda no le deja publicar un registro ni
//   el secreto de la entrada (su puerto falla con `merging`, `hostFailure`), o el
//   servicio le contesta la valla al congelar el correo para el traspaso (`coreReason`).
// - En Drive, con la fuente aún en `legacy`, congelarla para la bóveda es lo PRIMERO
//   que se escribe, y su cliente HTTP lanza el 503 tal cual.
// En los tres casos la puerta lo dice como la fusión que es: sin rojo, sin código, sin
// «Vaciar» (no arregla nada) y sin repetir sola; «Reintentar» abre cuando acaba.
//
// VISTO EN ROJO (2026-12-14) mirando solo `PqVaultError('merging')`: «- "aviso": true,
// + "aviso": false» con «+ "alerta": true» y el código
// `prepare/error.Error.crypto_rejected.host.ingress.secret.write.vault.merging`.
test('una fusión al preparar Mail o Drive lo dice sin error, venga del núcleo o del servicio', async () => {
  const sinError = {
    aviso: true,
    alerta: false,
    codigo: null,
    vaciar: false,
    preparadas: 1,
    abreAlAcabar: true,
  };
  const porElPuerto = Object.defineProperty(new Error('crypto_rejected'), 'hostFailure', {
    value: { method: 'ingress.secret.write', error: new PqVaultError('merging') },
  });
  expect(await fusionAlPreparar('mail', porElPuerto)).toEqual(sinError);
  const porElServicio = Object.defineProperty(new Error('crypto_rejected'), 'coreReason', {
    value: 'abrir.traspaso.congelar.http_503.admission_closed',
  });
  expect(await fusionAlPreparar('mail', porElServicio)).toEqual(sinError);
  const alCongelarElDrive = conNombre('HttpError', {
    status: 503,
    body: '{"error":{"code":"private_storage_admission_closed"}}',
  });
  expect(await fusionAlPreparar('drive', alCongelarElDrive)).toEqual(sinError);
});

test('PqVaultGate solo pide registrar la clave de firma para Mail y la omite en Drive (ADR 0095)', async () => {
  const vistos: { product: string; registerSigningKey: boolean | undefined }[] = [];
  for (const product of ['drive', 'mail'] as const) {
    const root = document.createElement('div');
    document.body.appendChild(root);
    try {
      await act(() => {
        render(
          <PqVaultGate
            autoSignIn={false}
            actor={actor}
            tenant="acme"
            locale="es"
            product={product}
            openVault={async (options) => {
              vistos.push({
                product: options.product,
                registerSigningKey: options.registerSigningKey,
              });
              return fakeVault({
                scope: Object.freeze({ tenant: 'acme', subject: actor, product }),
              } as Partial<PqVault>);
            }}
          >
            {() => <p data-ready="true">{product}</p>}
          </PqVaultGate>,
          root,
        );
      });
      await until(() => root.querySelector('[data-ready]') !== null);
    } finally {
      await act(() => render(null, root));
      root.remove();
    }
  }
  expect(vistos).toEqual([
    { product: 'drive', registerSigningKey: false },
    { product: 'mail', registerSigningKey: true },
  ]);
});
