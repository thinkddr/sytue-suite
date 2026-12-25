/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los paneles que cambian algo en marcha: mandan solo lo cambiado, no dicen «guardado» sin la
 * respuesta del servicio y conservan lo escrito cuando falla.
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
import type { AlertPolicy, ManagedService } from '../src/lib/types.js';

const { default: BuildPanel } = await import('../src/components/BuildPanel.js');
const { default: NombreCard } = await import('../src/components/NombreCard.js');
const { default: RuntimePanel } = await import('../src/components/RuntimePanel.js');
const { default: SpendLimitForm } = await import('../src/components/SpendLimitForm.js');
const { default: TasksPanel } = await import('../src/components/TasksPanel.js');
const { default: FunctionsPanel } = await import('../src/components/FunctionsPanel.js');
const { default: MonitoringPanel } = await import('../src/components/MonitoringPanel.js');
const { default: TokensPanel } = await import('../src/components/TokensPanel.js');
const { default: HttpRulesPanel } = await import('../src/components/HttpRulesPanel.js');
const { default: SourcePanel } = await import('../src/components/SourcePanel.js');

afterEach(desmontar);
const base = { project: 'web', live: true, locale: 'en' } as const;
const ok = { ok: true, live: true };

describe('ajustes de compilación', () => {
  const build = {
    framework: 'node',
    rootDir: 'apps/web',
    installCommand: '',
    buildCommand: 'make',
    outputDir: '',
  };

  test('manda solo el campo que cambia, y vaciar un comando también viaja', async () => {
    const llamadas = bffFalso(() => ok);
    montar(<BuildPanel {...base} build={build} />);
    expect(boton('Save changes').disabled).toBe(true);
    await poner('#build-buildCommand', '');
    await poner('#build-outputDir', ' dist ');
    enviar('#build-outputDir');
    await hasta(() => texto().includes('Settings saved'));
    expect(llamadas).toEqual([
      {
        ruta: '/api/project-runtime',
        cuerpo: { project: 'web', build_command: '', output_dir: 'dist' },
      },
    ]);
    // Guardado: ya no hay nada pendiente.
    expect(boton('Save changes').disabled).toBe(true);
  });

  test('una carpeta que se sale del repositorio no llega a mandarse', async () => {
    const llamadas = bffFalso(() => ok);
    montar(<BuildPanel {...base} build={build} />);
    await poner('#build-rootDir', '../otro');
    enviar('#build-rootDir');
    await hasta(() => texto().includes('A relative path'));
    expect(llamadas).toEqual([]);
  });

  test('un 403 dice que no hay permiso y conserva lo escrito', async () => {
    bffFalso(() => no(403));
    montar(<BuildPanel {...base} build={build} />);
    await poner('#build-buildCommand', 'npm run build');
    enviar('#build-buildCommand');
    await hasta(() => texto().includes('Could not save'));
    expect(texto()).not.toContain('Settings saved');
    expect(campo('#build-buildCommand').value).toBe('npm run build');
    expect(boton('Save changes').disabled).toBe(false);
  });
});

test('renombrar manda el nombre recortado y dice que la dirección no cambia', async () => {
  const llamadas = bffFalso(() => ok);
  montar(<NombreCard {...base} name="Web" />);
  expect(texto()).toContain('The address stays web.');
  await poner('#project-name', ' Tienda ');
  enviar('#project-name');
  await hasta(() => llamadas.length === 1);
  expect(llamadas[0]?.cuerpo).toEqual({ project: 'web', name: 'Tienda' });
});

describe('límites del autoescalado', () => {
  const props = {
    ...base,
    runtime: {
      instanceSize: 's',
      instanceCount: 2,
      appPort: 8080,
      healthPath: '/',
      releaseCommand: '',
      autoscaleMaxCount: 0,
      autoscaleCpuTarget: 0,
    },
    sizes: [{ name: 's', label: 'S', cpu_limit: '500m', memory_limit: '512Mi', memory_gib: 0.5 }],
    maxCount: 20,
    framework: 'node',
  } as unknown as Parameters<typeof RuntimePanel>[0];

  test('un techo por debajo de las instancias se rechaza aquí', async () => {
    const llamadas = bffFalso(() => ok);
    montar(<RuntimePanel {...props} />);
    // Automático: cinco veces dos instancias.
    expect(texto()).toContain('with the ceiling (10) running all month');
    const max = campo(
      `#${[...document.querySelectorAll('label')].find((l) => l.textContent === 'Maximum instances')!.htmlFor}`,
    );
    await poner(`#${max.id}`, '1');
    enviar(`#${max.id}`);
    await hasta(() => texto().includes('It cannot be lower than the number of instances (2)'));
    expect(llamadas).toEqual([]);
    await poner(`#${max.id}`, '4');
    // 0,5 GiB × 4 × 730 h a la tarifa de cómputo.
    expect(texto()).toContain('€13.14');
    enviar(`#${max.id}`);
    await hasta(() => llamadas.length === 1);
    expect(llamadas[0]?.cuerpo).toEqual({ project: 'web', autoscale_max_count: 4 });
  });
});

describe('límite de gasto', () => {
  const formulario = (
    <SpendLimitForm currentSpendEur={19} spendLimitEur={25} planBaseEur={19} locale="en" />
  );

  test('vacío o a cero, se quita', async () => {
    for (const valor of ['', '0']) {
      const llamadas = bffFalso(() => ok);
      montar(formulario);
      expect(texto()).toContain('€25.00 monthly limit');
      await poner('#spend-limit', valor);
      enviar('#spend-limit');
      await hasta(() => !texto().includes('€25.00 monthly limit'));
      expect(llamadas).toEqual([
        { ruta: '/api/billing/spend-limit', cuerpo: { spend_limit_eur: null } },
      ]);
      desmontar();
    }
  });

  test('por debajo de la cuota del plan se dice, y no se manda', async () => {
    const llamadas = bffFalso(() => ok);
    montar(formulario);
    await poner('#spend-limit', '18');
    enviar('#spend-limit');
    await hasta(() => texto().includes('It must be at least your plan’s fee (€19.00)'));
    expect(llamadas).toEqual([]);
  });
});

describe('editar tareas y funciones', () => {
  const tarea: ManagedService = {
    id: 's1',
    kind: 'cron',
    name: 'limpieza',
    status: 'running',
    schedule: '@daily',
    targetUrl: 'https://app.example/limpia',
  };
  const panel = (extra: Partial<Parameters<typeof TasksPanel>[0]> = {}) => (
    <TasksPanel {...base} crons={[tarea]} jobs={[]} workers={[]} images={[]} {...extra} />
  );

  test('cambia el horario y no toca la dirección', async () => {
    const llamadas = bffFalso(() => ok);
    montar(panel());
    boton('Edit limpieza').click();
    await hasta(() => document.querySelector('#editar-frecuencia') !== null);
    await poner('#editar-frecuencia', '@hourly');
    enviar('#editar-frecuencia');
    await hasta(() => llamadas.length === 1);
    expect(llamadas[0]).toEqual({
      ruta: '/api/services/update',
      cuerpo: { service: 's1', config: { schedule: '@hourly' } },
    });
  });

  test('un horario ilegible no se manda, y un fallo deja el formulario abierto', async () => {
    const llamadas = bffFalso(() => no(500, 'internal'));
    montar(panel());
    boton('Edit limpieza').click();
    await hasta(() => document.querySelector('#editar-frecuencia') !== null);
    await poner('#editar-frecuencia', 'custom');
    await poner('#editar-expresion', '* * *');
    enviar('#editar-expresion');
    await hasta(() => campo('#editar-expresion').getAttribute('aria-invalid') === 'true');
    expect(llamadas).toEqual([]);
    await poner('#editar-expresion', '0 3 * * *');
    enviar('#editar-expresion');
    await hasta(() => texto().includes('Could not save'));
    expect(campo('#editar-expresion').value).toBe('0 3 * * *');
  });

  test('dos imágenes del mismo día no se leen igual al elegir', () => {
    const imagen = (h: string, commit = '49abcfb') => ({
      ref: `r@sha256:${h}`,
      commit,
      gitRef: 'main',
      createdAt: `2026-12-24T${h}:05:00Z`,
    });
    montar(panel({ crons: [], images: [imagen('09'), imagen('17'), imagen('18', '')] }));
    const nombres = [...document.querySelectorAll('#job-image option')].map((o) => o.textContent);
    expect(new Set(nombres).size).toBe(3);
    expect(nombres[0]).toMatch(/^49abcfb · main · /);
    expect(nombres[2]).toMatch(/^main · /);
  });

  test('de un trabajo puntual no se ofrece editar: el clúster no lo admite', () => {
    montar(panel({ crons: [], jobs: [{ ...tarea, id: 'j1', kind: 'job', name: 'migrar' }] }));
    expect(texto()).toContain('migrar');
    expect(() => boton('Edit migrar')).toThrow();
  });

  test('una función nunca manda su dirección pública', async () => {
    const llamadas = bffFalso(() => ok);
    const fn: ManagedService = {
      id: 'f1',
      kind: 'functions',
      name: 'aviso',
      status: 'running',
      url: 'https://web-aviso.fn.example',
      image: 'r/a@sha256:1',
    };
    const images = [
      { ref: 'r/a@sha256:2', commit: 'abc1234', gitRef: 'main', createdAt: '2026-12-01T00:00:00Z' },
    ] as Parameters<typeof FunctionsPanel>[0]['images'];
    montar(<FunctionsPanel {...base} functions={[fn]} images={images} />);
    boton('Edit aviso').click();
    await hasta(() => document.querySelector('#editar-imagen') !== null);
    // La que corre ya no está entre las recientes: se enseña, o guardar la cambiaría sola.
    expect(campo<HTMLSelectElement>('#editar-imagen').value).toBe('r/a@sha256:1');
    await poner('#editar-imagen', 'r/a@sha256:2');
    enviar('#editar-imagen');
    await hasta(() => llamadas.length === 1);
    expect(llamadas[0]?.cuerpo).toEqual({ service: 'f1', config: { image: 'r/a@sha256:2' } });
  });
});

describe('alertas', () => {
  const alerta: AlertPolicy = {
    id: 'a1',
    event: 'metric.cpu_high',
    channelUrl: 'https://avisos.example/x',
    enabled: true,
    orgScope: true,
  };
  const panel = <MonitoringPanel {...base} checks={[]} policies={[alerta]} />;
  const pausar = () =>
    [...document.querySelectorAll('button')].find((b) =>
      /^Pause .*CPU/.test(b.getAttribute('aria-label') ?? ''),
    );

  test('pausar manda solo eso y no pide confirmación de nada más', async () => {
    const llamadas = bffFalso(() => ({ ...ok, policy: { ...alerta, enabled: false } }));
    montar(panel);
    pausar()!.click();
    await hasta(() => pausar() === undefined);
    expect(llamadas[0]?.cuerpo).toEqual({ policy_id: 'a1', enabled: false });
  });

  test('si el servicio dice que no, la alerta sigue como estaba', async () => {
    bffFalso(() => no(403));
    montar(panel);
    pausar()!.click();
    await hasta(() => !pausar()!.disabled && document.querySelector('[role="alert"]') !== null);
    expect(texto()).not.toContain('Settings saved');
    expect(pausar()).toBeDefined();
  });
});

describe('tokens', () => {
  const projects = [{ id: 'P1', slug: 'web', name: 'Web' }];
  const crear = async () => {
    boton('Create token').click();
    await hasta(() => document.querySelector('#token-expiry') !== null);
  };

  test('por defecto caduca, y se puede atar a un proyecto', async () => {
    const llamadas = bffFalso(() => ({
      ...ok,
      plaintext: 'syt_secreto',
      token: {
        id: 't1',
        name: 'ci',
        scope: 'read',
        projectId: 'P1',
        expiresAt: '2099-01-01T00:00:00Z',
      },
    }));
    montar(<TokensPanel {...base} tokens={[]} projects={projects} />);
    await crear();
    await poner('#token-nuevo input', 'ci');
    await poner('#token-project', 'P1');
    enviar('#token-project');
    await hasta(() => texto().includes('syt_secreto'));
    const cuerpo = llamadas[0]?.cuerpo as { expires_at: string; project_id: string };
    expect(cuerpo.project_id).toBe('P1');
    const dias = (Date.parse(cuerpo.expires_at) - Date.now()) / 86_400_000;
    expect(Math.round(dias)).toBe(90);
    expect(texto()).toContain('only Web');
    expect(texto()).toMatch(/expires on .*2099/);
    // Se enseña una vez: al cerrar no queda en ninguna parte de la página.
    boton('I have saved it').click();
    await hasta(() => !texto().includes('syt_secreto'));
    expect(document.documentElement.innerHTML).not.toContain('syt_secreto');
  });

  test('la lista dice cuál ya caducó y cuál no caduca nunca', () => {
    const tok = { scope: 'read', createdAt: '2026-01-01T00:00:00Z' } as const;
    const tokens = [
      { ...tok, id: '1', name: 'viejo', expiresAt: '2020-01-01T00:00:00Z' },
      { ...tok, id: '2', name: 'eterno' },
    ] as unknown as Parameters<typeof TokensPanel>[0]['tokens'];
    montar(<TokensPanel {...base} tokens={tokens} projects={projects} />);
    expect(texto()).toMatch(/expired on .*2020/);
    expect(texto()).toContain('does not expire');
  });
});

describe('reglas HTTP', () => {
  test('pegar enseña lo que entra y lo que no antes de añadirlo, y no guarda nada', async () => {
    const llamadas = bffFalso(() => ok);
    montar(<HttpRulesPanel {...base} rules={{ redirects: [{ from: '/a', to: '/b' }] }} />);
    boton('Paste a _redirects file').click();
    await hasta(() => document.querySelector('#pegar-redirects') !== null);
    await poner('#pegar-redirects', '/a /otro\n/nuevo /destino 302\n/x /y 200');
    expect(texto()).toContain('/nuevo → /destino (302)');
    expect(texto()).toContain('there is already a rule with that source');
    expect(texto()).toContain('status code not supported');
    boton('Add to the form (1)').click();
    await hasta(() => document.querySelector('#pegar-redirects') === null);
    const valores = [...document.querySelectorAll('input')].map((i) => i.value);
    expect(valores).toContain('/nuevo');
    expect(valores).toContain('/b');
    expect(llamadas).toEqual([]);
  });

  test('las cabeceras de seguridad no pisan la que ya hay', async () => {
    montar(<HttpRulesPanel {...base} rules={{ headers: { 'X-Frame-Options': 'DENY' } }} />);
    boton('Security headers').click();
    await hasta(() =>
      [...document.querySelectorAll('input')].some((i) => i.value === 'Referrer-Policy'),
    );
    const valores = [...document.querySelectorAll('input')].map((i) => i.value);
    expect(valores).toContain('DENY');
    expect(valores).not.toContain('SAMEORIGIN');
  });
});

describe('la conexión con GitHub', () => {
  const origen = {
    ...base,
    repo: 'https://github.com/acme/web.git',
    productionRef: 'main',
    releaseCommand: '',
    previewProtected: false,
    push: { githubAvailable: true },
    githubConnected: false,
  };
  const conectar = () => [...document.querySelectorAll('button')].map((b) => b.textContent?.trim());

  test('conectar sale a GitHub', async () => {
    const donde = 'https://github.com/login/oauth/authorize?state=s1';
    const llamadas = bffFalso(() => ({ ...ok, authorize_url: donde }));
    const ir = window.location.assign;
    const idas: string[] = [];
    window.location.assign = (u) => void idas.push(String(u));
    montar(<SourcePanel {...origen} />);
    boton('Connect GitHub').click();
    await hasta(() => idas.length > 0);
    window.location.assign = ir;
    expect(idas).toEqual([donde]);
    expect(llamadas).toEqual([{ ruta: '/api/github', cuerpo: { project: 'web' } }]);
  });

  test('un «no» del servicio no saca de la página, y dice por qué', async () => {
    bffFalso(() => no(403));
    montar(<SourcePanel {...origen} />);
    boton('Connect GitHub').click();
    await hasta(() => texto().includes('The GitHub connection could not be changed'));
    expect(boton('Connect GitHub').disabled).toBe(false);
  });

  test('desconectar deja otra vez el botón de conectar', async () => {
    const llamadas = bffFalso(() => ok);
    montar(<SourcePanel {...origen} githubConnected />);
    boton('Disconnect').click();
    await hasta(() => texto().includes('GitHub disconnected'));
    expect(llamadas).toEqual([
      { ruta: '/api/github', cuerpo: { project: 'web', disconnect: true } },
    ]);
    boton('Connect GitHub');
  });

  test('cambiar de repositorio la quita, que es lo que hace la API', async () => {
    bffFalso(() => ok);
    montar(<SourcePanel {...origen} githubConnected />);
    await poner('#source-repo', 'https://github.com/acme/otro.git');
    enviar('#source-repo');
    await hasta(() => conectar().includes('Connect GitHub'));
  });

  test('solo se ofrece si se puede: con la aplicación puesta y un repositorio de GitHub', () => {
    for (const props of [
      { push: {} },
      { repo: 'https://git.example.eu/acme/web.git' },
      { repo: 'https://github.com.example.eu/acme/web.git' },
    ]) {
      montar(<SourcePanel {...origen} {...props} />);
      expect(texto()).not.toContain('GitHub connection');
    }
  });

  test('al volver cuenta lo que pasó, y no lo dice de algo ya conectado', () => {
    montar(<SourcePanel {...origen} githubAviso="denied" />);
    expect(texto()).toContain('you did not give permission on GitHub');
    document.body.innerHTML = '';
    montar(<SourcePanel {...origen} githubAviso="denied" githubConnected />);
    expect(texto()).not.toContain('you did not give permission');
    document.body.innerHTML = '';
    // Lo que no se reconoce no se pinta: el código viene de la dirección.
    const iconos = (aviso: string) => {
      document.body.innerHTML = '';
      return montar(<SourcePanel {...origen} githubAviso={aviso} />).querySelectorAll('svg').length;
    };
    expect(iconos('constructor')).toBe(iconos(''));
  });
});
