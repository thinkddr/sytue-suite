// SPDX-License-Identifier: Apache-2.0
// El mes compacto del teléfono de Calendar, con los componentes REALES y el CSS que
// genera Tailwind, sin servidor ni sesión: 390×844 a ×3, táctil, en oscuro y en claro, y
// el cajón abierto. Afirma la geometría y lo que se lee, y guarda las PNG en
// MES_MOVIL_OUT para compararlas con la captura del dueño (y con las de Fyne).
//
// Dos bancos: el de los componentes (mes-movil.tsx) y la APP entera (mes-movil-app.tsx,
// CalendarApp con la API contestada aquí): la integración —sin cabecera, con el «+»
// flotante, la barra y el aviso en AppShell, `n`/`p` con el paso de lo que se ve, nada de
// escritorio en el primer pintado—, el selector del cajón en los 26 idiomas y el título
// en cifras a 320.
//
//   tailwindcss -i apps/frontend/apps/calendar/src/styles/app.css -o "$S/mes-movil.css"
//   MES_MOVIL_JS="$S/mes-movil.js" MES_MOVIL_APP_JS="$S/mes-movil-app.js" \
//     bun run test/e2e/compilar-mes-movil.mjs
//   MES_MOVIL_CSS=… MES_MOVIL_JS=… MES_MOVIL_APP_JS=… MES_MOVIL_OUT=… node test/e2e/mes-movil.mjs
//
// Playwright sale de test/e2e/node_modules en el CI y, en local, del global
// (NODE_PATH=/opt/node22/lib/node_modules): no es una dependencia nueva.
import { createRequire } from 'node:module';
import { mkdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

const { chromium } = createRequire(import.meta.url)('playwright');
const css = readFileSync(process.env.MES_MOVIL_CSS || '/tmp/mes-movil.css', 'utf8');
const js = readFileSync(process.env.MES_MOVIL_JS || '/tmp/mes-movil.js', 'utf8');
const appJs = readFileSync(process.env.MES_MOVIL_APP_JS || '/tmp/mes-movil-app.js', 'utf8');
const out = process.env.MES_MOVIL_OUT || '/tmp/mes-movil';
mkdirSync(out, { recursive: true });

let fallos = 0;
function exigir(condicion, mensaje) {
  if (condicion) return;
  fallos++;
  console.error(`✗ ${mensaje}`);
}

const browser = await chromium.launch();

// Un dedo (CDP) que se apoya en (x, y0), baja `dy` y se levanta; `aMedias` corre antes de
// levantarlo y se devuelve lo suyo.
async function tirar(page, cdp, x, y0, dy, aMedias) {
  const dedo = (type, touchPoints) => cdp.send('Input.dispatchTouchEvent', { type, touchPoints });
  await dedo('touchStart', [{ x, y: y0, id: 1 }]);
  for (let i = 1; i <= 12; i++) {
    await dedo('touchMove', [{ x, y: y0 + (dy * i) / 12, id: 1 }]);
    await page.waitForTimeout(16);
  }
  const medio = await aMedias();
  await page.waitForTimeout(150);
  await dedo('touchEnd', []);
  return medio;
}

async function abrir(tema, viewport = { width: 390, height: 844 }) {
  const movil = viewport.width < 640;
  const page = await browser.newPage({
    viewport,
    deviceScaleFactor: movil ? 3 : 1,
    hasTouch: movil,
    isMobile: movil,
  });
  const errores = [];
  page.on('pageerror', (e) => errores.push(e.message));
  // El bundle lee las cookies de idioma: about:blank tiene origen opaco. La navegación
  // se resuelve en memoria, sin servidor ni tráfico externo.
  const url = 'http://mes-movil.sytue.test/';
  await page.route(url, (route) =>
    route.fulfill({
      contentType: 'text/html',
      body: `<!doctype html><html lang="es" class="h-full" data-theme="${tema}" data-color="app" data-app="calendar"><head><meta name="viewport" content="width=device-width, initial-scale=1"></head><body class="bg-bg text-text h-full antialiased"></body></html>`,
    }),
  );
  await page.goto(url);
  await page.addStyleTag({ content: css });
  await page.addScriptTag({ content: js, type: 'module' });
  try {
    await page.locator('[data-banco-mes]').waitFor({ timeout: 10000 });
  } catch (error) {
    throw new Error(`no se montó el banco: ${errores.join('; ') || error.message}`);
  }
  exigir(errores.length === 0, `errores del banco: ${errores.join('; ')}`);
  return page;
}

for (const [tema, nombre] of [
  ['dark', 'oscuro'],
  ['light', 'claro'],
]) {
  const page = await abrir(tema);
  const m = await page.evaluate(() => {
    const rejilla = document.querySelector('[role="group"][id^="sytue-mes-"]');
    const filas = [...rejilla.children];
    const dia = (n) =>
      [...rejilla.querySelectorAll('button')].find((b) => b.textContent.trim() === String(n));
    const seis = dia(6).firstElementChild;
    const prim = getComputedStyle(document.documentElement).getPropertyValue('--sytue-primary');
    const muestra = document.createElement('span');
    muestra.style.backgroundColor = prim;
    document.body.appendChild(muestra);
    const primario = getComputedStyle(muestra).backgroundColor;
    muestra.remove();
    const barra = document.querySelector('.sytue-mobilebar');
    return {
      filas: filas.map((f) => Math.round(f.getBoundingClientRect().height)),
      semana: Math.round(filas[0].firstElementChild.getBoundingClientRect().width),
      numeros: filas.map((f) => f.firstElementChild.textContent.replace(/\D+.*$/, '')),
      ancho: document.documentElement.scrollWidth,
      fondoSeis: getComputedStyle(seis).backgroundColor,
      primario,
      puntos2: dia(2).querySelectorAll('[data-punto]').length,
      puntos9: dia(9).querySelectorAll('[data-punto]').length,
      titulo: barra.querySelector('h1')?.textContent,
      colorTitulo: getComputedStyle(barra.querySelector('h1')).color,
      colorBarra: getComputedStyle(barra).color,
      lista: document.querySelector('section h2')?.textContent,
      filasLista: [...document.querySelectorAll('section li')].map((li) => li.innerText),
      barraDisplay: getComputedStyle(barra).display,
    };
  });
  exigir(
    m.filas.length === 6 && m.filas.every((h) => h === 40),
    `${nombre}: seis filas de 40 (${m.filas})`,
  );
  exigir(m.semana === 44, `${nombre}: columna de semana de 44 (${m.semana})`);
  exigir(m.numeros.join() === '44,45,46,47,48,49', `${nombre}: semanas 44…49 (${m.numeros})`);
  exigir(m.ancho <= 390, `${nombre}: sin desborde horizontal (${m.ancho})`);
  exigir(
    m.fondoSeis === m.primario,
    `${nombre}: el 6 en primario (${m.fondoSeis} ≠ ${m.primario})`,
  );
  exigir(
    m.puntos2 === 1 && m.puntos9 === 2,
    `${nombre}: puntos 1 y 2 (${m.puntos2}, ${m.puntos9})`,
  );
  exigir(m.titulo === 'noviembre', `${nombre}: título «noviembre» (${m.titulo})`);
  // El título lleva el color de la barra: es de color, y un `text-text` ahí era tinta
  // oscura sobre el primario.
  exigir(
    m.colorTitulo === m.colorBarra,
    `${nombre}: el título con el color de la barra (${m.colorTitulo} ≠ ${m.colorBarra})`,
  );
  exigir(
    m.lista === 'viernes, 6 de noviembre de 2026',
    `${nombre}: título de la lista (${m.lista})`,
  );
  exigir(
    m.filasLista.length === 1 && /14:00 – 15:00\s+Tenis/.test(m.filasLista[0]),
    `${nombre}: la fila de Tenis (${JSON.stringify(m.filasLista)})`,
  );
  exigir(
    m.barraDisplay === 'grid',
    `${nombre}: la barra móvil es la rejilla de tres columnas (${m.barraDisplay})`,
  );
  await page.screenshot({ path: join(out, `calendar-mes-movil-${nombre}.png`) });

  // El asa: un toque pliega a la semana, Fin la lleva a la agenda, y arrastrarla mueve la
  // hoja con el dedo. Cada posición se mide (alto de la hoja, filas a la vista, lo de
  // debajo) y se fotografía, y también a medio arrastre.
  const asa = page.getByRole('slider', { name: 'Cambiar entre mes, semana y agenda' });
  const hoja = () =>
    page.evaluate(() => {
      const s = document.querySelector('[role="slider"]');
      const caja = s.previousElementSibling.getBoundingClientRect();
      return {
        alto: Math.round(caja.height),
        asaY: Math.round(s.getBoundingClientRect().top),
        valor: s.getAttribute('aria-valuetext'),
        filas: document.querySelectorAll('[id^="sytue-mes-"] > div:not([inert])').length,
        lista: document.querySelector('section h2')?.textContent ?? null,
        buscador: document.querySelector('input[type="search"]') !== null,
        cajon: [...document.querySelectorAll('[role="radiogroup"] [aria-checked="true"]')]
          .map((b) => b.textContent)
          .find((x) => ['Mes', 'Semana', 'Día', 'Agenda'].includes(x)),
      };
    });
  // La hoja se anima 200 ms al llegar a su sitio.
  const asentar = () => page.waitForTimeout(300);
  await asa.click();
  await asentar();
  const sem = await hoja();
  exigir(
    sem.valor === 'Semana' && sem.alto === 64 && sem.filas === 1 && sem.cajon === 'Semana',
    `${nombre}: la semana (${JSON.stringify(sem)})`,
  );
  exigir(sem.lista === 'viernes, 6 de noviembre de 2026', `${nombre}: semana con la lista`);
  await page.screenshot({ path: join(out, `calendar-asa-semana-${nombre}.png`) });
  await asa.press('End');
  await asentar();
  const age = await hoja();
  exigir(
    age.valor === 'Agenda' && age.alto === 0 && age.buscador && age.lista === null,
    `${nombre}: la agenda (${JSON.stringify(age)})`,
  );
  exigir(age.cajon === 'Agenda', `${nombre}: el selector del cajón marca la agenda`);
  await page.screenshot({ path: join(out, `calendar-asa-agenda-${nombre}.png`) });
  await asa.press('Home');
  await asentar();
  // A medio arrastre, del mes hacia la semana: 100 px hacia arriba, sin soltar.
  const caja = await asa.boundingBox();
  const cx = caja.x + caja.width / 2;
  const cy = caja.y + caja.height / 2;
  await page.mouse.move(cx, cy);
  await page.mouse.down();
  for (let i = 1; i <= 10; i++) {
    await page.mouse.move(cx, cy - 10 * i);
    await page.waitForTimeout(30);
  }
  const medio = await hoja();
  exigir(
    medio.alto === 164 && medio.filas === 6,
    `${nombre}: a medio arrastre la hoja sigue al dedo (${JSON.stringify(medio)})`,
  );
  await page.screenshot({ path: join(out, `calendar-asa-arrastrando-${nombre}.png`) });
  // Soltar quieto a 144: más cerca de la semana.
  await page.mouse.move(cx, cy - 120);
  await page.waitForTimeout(150);
  await page.mouse.up();
  await asentar();
  const suelta = await hoja();
  exigir(suelta.valor === 'Semana' && suelta.alto === 64, `${nombre}: soltar a 144 lleva a la semana`);
  await asa.press('Home');
  await asentar();

  // El asa con TOQUES de verdad (CDP): un tirón hacia abajo en el mes estira la hoja y
  // vuelve. Que nada refresca al tirar lo afirma la app entera, más abajo.
  const cdp = await page.context().newCDPSession(page);
  const cajaAsa = await asa.boundingBox();
  const asaX = cajaAsa.x + cajaAsa.width / 2;
  const asaY = cajaAsa.y + cajaAsa.height / 2;
  const estiron = await tirar(page, cdp, asaX, asaY, 120, async () => {
    await page.screenshot({ path: join(out, `calendar-asa-estiron-${nombre}.png`) });
    return hoja();
  });
  await asentar();
  exigir(
    estiron.alto > 264 && estiron.alto < 264 + 48,
    `${nombre}: el asa en el mes estira con resistencia (${estiron.alto})`,
  );
  const tras = await hoja();
  exigir(
    tras.alto === 264 && tras.valor === 'Mes',
    `${nombre}: al soltar el asa la hoja vuelve (${JSON.stringify(tras)})`,
  );
  await cdp.detach();

  if (tema === 'dark') {
    // El cajón, con el bloque de vista y el aviso de pendientes en ☰.
    const menu = page.getByRole('button', { name: 'Abrir menú, 3 pendientes' });
    exigir((await menu.count()) === 1, 'el ☰ dice «Abrir menú, 3 pendientes»');
    await menu.click();
    await page.getByRole('button', { name: 'Recordatorios' }).click();
    await page.waitForTimeout(250); // el galón de la rama gira en 150 ms
    await page.screenshot({ path: join(out, `calendar-mes-movil-cajon-${nombre}.png`) });
  }
  await page.close();
}

// ---- La APP entera (CalendarApp con la API contestada aquí) ----

const LOCALES = [
  'en',
  'bg',
  'cs',
  'da',
  'de',
  'el',
  'es',
  'et',
  'fi',
  'fr',
  'ga',
  'hr',
  'hu',
].concat(['is', 'it', 'lt', 'lv', 'mt', 'nb', 'nl', 'pl', 'pt', 'ro', 'sk', 'sl', 'sv']);
const evApi = (d, h, summary) => ({
  ical: '',
  href: `/cal/${d}-${h}.ics`,
  uid: `${d}-${h}`,
  summary,
  start: `202611${String(d).padStart(2, '0')}T${String(h).padStart(2, '0')}0000`,
  end: `202611${String(d).padStart(2, '0')}T${String(h + 1).padStart(2, '0')}0000`,
});
const EVENTOS_API = [
  ...[2, 3, 10, 13, 17, 19, 20, 21, 23, 24, 26, 27, 30].map((d) => evApi(d, 10, 'Reunión')),
  evApi(6, 14, 'Tenis'),
  evApi(9, 9, 'Dentista'),
  evApi(9, 18, 'Cena'),
  evApi(16, 9, 'Revisión'),
  evApi(16, 17, 'Clase'),
];

// `servicio` es lo que contesta la API; el banco lo cambia para hacer de otro aparato.
async function abrirApp({ l = 'es', w = 390, h = 844, tema = 'dark', servicio = {} } = {}) {
  const movil = w < 640;
  const ctx = await browser.newContext({
    viewport: { width: w, height: h },
    deviceScaleFactor: movil ? 3 : 1,
    hasTouch: movil,
    isMobile: movil,
    locale: l,
    timezoneId: 'Europe/Madrid',
  });
  const page = await ctx.newPage();
  await page.clock.setFixedTime(new Date('2026-11-06T19:36:00+01:00'));
  // El tema de la app sale de su preferencia guardada, no del `data-theme` del HTML.
  await page.addInitScript((t) => {
    try {
      localStorage.setItem('sytue-theme', t);
    } catch {
      // sin almacenamiento, el tema por defecto
    }
  }, tema);
  // El flujo del Hub, de mentira: `__hub(evento, datos)` hace de servidor.
  await page.addInitScript(() => {
    const abiertos = new Set();
    window.EventSource = class extends EventTarget {
      constructor() {
        super();
        abiertos.add(this);
      }
      close() {
        abiertos.delete(this);
      }
    };
    window.__hub = (evento, datos = {}) => {
      for (const f of [...abiertos])
        f.dispatchEvent(new MessageEvent(evento, { data: JSON.stringify(datos) }));
      return abiertos.size;
    };
  });
  const errores = [];
  page.on('pageerror', (e) => errores.push(e.message));
  const base = 'http://mes-movil.sytue.test/';
  await page.route('**/*', (route) => {
    const u = new URL(route.request().url());
    if (u.origin + u.pathname === base) {
      return route.fulfill({
        contentType: 'text/html',
        body: `<!doctype html><html lang="${l}" class="h-full" data-theme="${tema}" data-color="app" data-app="calendar"><head><meta name="viewport" content="width=device-width, initial-scale=1"></head><body class="bg-bg text-text h-full antialiased"></body></html>`,
      });
    }
    const json = (o) => route.fulfill({ contentType: 'application/json', body: JSON.stringify(o) });
    if (u.pathname === '/api/calendars') {
      return json({
        calendars: [
          { id: 'c1', url: '/cal/', displayName: 'Personal', color: '#3d8fd6', isDefault: true },
        ],
      });
    }
    if (u.pathname === '/api/events') {
      servicio.lecturas = (servicio.lecturas ?? 0) + 1;
      if (servicio.roto) return route.fulfill({ status: 503, body: '{}' });
      // Lo del rango pedido, como el servicio: la agenda pide [cursor, +30 días). Las
      // horas del banco son flotantes y el rango va en UTC; para un banco, basta.
      const desde = (u.searchParams.get('start') ?? '').slice(0, 15);
      const hasta = (u.searchParams.get('end') ?? '99999999T999999').slice(0, 15);
      const eventos = servicio.eventos ?? EVENTOS_API;
      return json({ events: eventos.filter((e) => e.start >= desde && e.start < hasta) });
    }
    if (u.pathname === '/api/invitations') {
      return json({ invitations: [{ id: 'i1', summary: 'X', status: 'NEEDS-ACTION' }] });
    }
    if (u.pathname === '/auth/token') {
      return json({ accessToken: 'de-mentira', expiresAt: Date.parse('2027-01-01') });
    }
    if (u.pathname === '/api/reminders') return json({ reminders: [], next_cursor: '' });
    if (u.pathname === '/api/shared') return json({ calendars: [] });
    return json({});
  });
  await page.goto(`${base}?l=${l}`);
  // La marca de la organización en la topbar de la Sytue Shell es un SVG en línea sin
  // tamaño propio que en el banco (sin el CSS de la Shell) mide 29 000 px de ancho. No es
  // de lo que se prueba aquí: se encaja en su cuadrado para que no desborde la página.
  await page.addStyleTag({
    content: `${css}\n.sytue-esquina-marca span.inline-flex{max-width:28px;overflow:hidden;color:transparent}`,
  });
  await page.addScriptTag({ content: appJs, type: 'module' });
  try {
    await page.waitForFunction(
      (compacto) =>
        compacto
          ? document.querySelectorAll('[id^="sytue-mes-"] [data-punto]').length > 0
          : document.querySelector('header[data-scroll-x]') !== null &&
            !document.querySelector('[role="status"][aria-busy="true"]'),
      movil,
      { timeout: 15000 },
    );
  } catch (error) {
    throw new Error(`no se cargó la app (${l}, ${w}): ${errores.join('; ') || error.message}`);
  }
  exigir(errores.length === 0, `app ${l}: errores ${errores.join('; ')}`);
  return { page, ctx };
}

const titulo = (page) =>
  page.evaluate(() => {
    // En la app, la barra del teléfono es la topbar de la suite (barra única).
    // `innerText`: el h1 lleva el título largo y el de cifras, y solo uno se ve.
    const h1 = document.querySelector('header[role="banner"] [data-centrado] h1');
    return {
      texto: h1?.innerText.trim(),
      nombre: h1?.getAttribute('aria-label'),
      cabe: h1 ? h1.scrollWidth <= h1.clientWidth : false,
    };
  });

{
  // 390 en español: la integración.
  const { page, ctx } = await abrirApp();
  const m = await page.evaluate(() => ({
    primer: window.__primerPintado,
    cabecera: document.querySelector('header[data-scroll-x]') !== null,
    fab: [...document.querySelectorAll('button.fixed')].some(
      (b) => getComputedStyle(b).display !== 'none',
    ),
    menu: document
      .querySelector('header[role="banner"] button[aria-controls]')
      ?.getAttribute('aria-label'),
    // Solo las que se ven: la topbar de escritorio está en el árbol, oculta por CSS.
    barras: [...document.querySelectorAll('header[role="banner"], .sytue-mobilebar')].filter(
      (b) => getComputedStyle(b).display !== 'none',
    ).length,
    ancho: document.documentElement.scrollWidth,
  }));
  exigir(
    !m.primer.cabecera && !m.primer.esqueletoMes,
    `app: el primer pintado a 390 enseña escritorio (${JSON.stringify(m.primer)})`,
  );
  exigir(!m.cabecera, 'app: en el mes del teléfono no hay cabecera de vista');
  // Crear es el «+» flotante en todos los anchos (2026-11-25), también en el teléfono.
  exigir(m.fab, 'app: en el mes del teléfono está el «+» flotante');
  exigir(m.menu === 'Abrir menú, 1 pendiente', `app: el ☰ avisa de lo pendiente (${m.menu})`);
  exigir(m.ancho <= 390, `app: sin desborde horizontal (${m.ancho})`);
  // Una sola barra: la de 44 de AppShell ya no se pinta debajo de la topbar.
  exigir(m.barras === 1, `app: una sola barra arriba (${m.barras})`);
  const t0 = await titulo(page);
  exigir(t0.texto === 'noviembre' && t0.cabe, `app: el título (${JSON.stringify(t0)})`);
  await page.screenshot({ path: join(out, 'calendar-app-mes-movil-oscuro.png') });
  // `n`/`p`: un mes, y con el asa en la semana, una semana (el paso de deslizar).
  await page.keyboard.press('n');
  exigir((await titulo(page)).texto === 'diciembre', 'app: «n» pasa a diciembre');
  await page.keyboard.press('p');
  const asaApp = page.getByRole('slider', { name: 'Cambiar entre mes, semana y agenda' });
  await asaApp.click();
  // El oyente de teclas se vuelve a enlazar en un efecto, que corre tras pintar.
  await page.waitForTimeout(200);
  await page.keyboard.press('n');
  const elegido = await page.evaluate(
    () =>
      document
        .querySelector('[id^="sytue-mes-"] [aria-pressed="true"]')
        ?.getAttribute('aria-label') ?? '',
  );
  exigir(/13 de noviembre/.test(elegido), `app: en la semana, «n» avanza una semana (${elegido})`);
  // Con un día ENFOCADO, los atajos siguen y el foco va con el elegido (cada día lleva
  // `key` de su fecha: sin seguirlo, `n` lo dejaba en <body> y las flechas no iban).
  const foco = () =>
    page.evaluate(() => {
      const a = document.activeElement;
      return a?.getAttribute('aria-pressed') === 'true' ? a.getAttribute('aria-label') : a?.tagName;
    });
  const pulsar = async (tecla, quiero, donde) => {
    await page.keyboard.press(tecla);
    await page.waitForTimeout(100);
    const f = await foco();
    exigir(quiero.test(f ?? ''), `app: ${donde}, «${tecla}» deja el foco en ${f}`);
  };
  await page.locator('[id^="sytue-mes-"] [aria-pressed="true"]').focus();
  await pulsar('n', /20 de noviembre/, 'en la semana y con foco');
  await pulsar('ArrowRight', /21 de noviembre/, 'en la semana y con foco');
  // `w` y `a` mueven el asa (la vista ES su posición); `m` la devuelve al mes.
  await page.keyboard.press('a');
  await page.waitForTimeout(300);
  const valor = await asaApp.getAttribute('aria-valuetext');
  exigir(valor === 'Agenda', `app: «a» lleva el asa a la agenda (${valor})`);
  await page.screenshot({ path: join(out, 'calendar-app-asa-agenda-oscuro.png') });
  await page.keyboard.press('m');
  await page.waitForTimeout(300);
  await page.locator('[id^="sytue-mes-"] [aria-pressed="true"]').focus();
  await page.waitForTimeout(200);
  await pulsar('n', /21 de diciembre/, 'con foco');
  await pulsar('t', /6 de noviembre/, 'con foco');
  await pulsar('ArrowDown', /13 de noviembre/, 'con foco');
  await page.screenshot({ path: join(out, 'calendar-app-foco-tras-atajo-oscuro.png') });
  await ctx.close();
}

{
  // El día del teléfono: la hoja plegada a la semana con sus horas debajo. Los gestos van
  // por CDP (dedo de verdad): solo así se ve que `touch-pan-y` deja al navegador lo
  // vertical y a la rejilla lo horizontal.
  const { page, ctx } = await abrirApp();
  const cdp = await ctx.newCDPSession(page);
  // Con la inercia viva, el toque siguiente solo la frena: Chrome no manda su `click`.
  const quieta = () =>
    page.evaluate(async () => {
      const caja = document.querySelector('section .sytue-reserva-flotante');
      for (let antes = NaN; caja && antes !== caja.scrollTop; ) {
        antes = caja.scrollTop;
        await new Promise((r) => setTimeout(r, 150));
      }
    });
  const dedo = async (x0, y0, x1 = x0, y1 = y0) => {
    const punto = (x, y) => [{ x, y, id: 1 }];
    await cdp.send('Input.dispatchTouchEvent', {
      type: 'touchStart',
      touchPoints: punto(x0, y0),
    });
    for (let i = 1; i <= 6 && (x0 !== x1 || y0 !== y1); i++) {
      await cdp.send('Input.dispatchTouchEvent', {
        type: 'touchMove',
        touchPoints: punto(x0 + ((x1 - x0) * i) / 6, y0 + ((y1 - y0) * i) / 6),
      });
      await page.waitForTimeout(16);
    }
    await cdp.send('Input.dispatchTouchEvent', {
      type: 'touchEnd',
      touchPoints: [],
    });
    await page.waitForTimeout(400);
    await quieta();
  };
  const estado = () =>
    page.evaluate(() => {
      const caja = document.querySelector('section .sytue-reserva-flotante');
      const r = caja?.getBoundingClientRect();
      return {
        titulo: document.querySelector('section h2')?.textContent ?? '',
        dias: document.querySelectorAll('[id^="sytue-mes-"] > div:not([inert]) button').length,
        asa: document.querySelector('[role="slider"]')?.getAttribute('aria-valuetext'),
        scroll: caja?.scrollTop ?? -1,
        abajo: r ? Math.round(r.bottom) : -1,
        alto: r ? Math.round(r.height) : -1,
        y: r ? Math.round(r.top) : -1,
        dialogo: document.querySelector('[role="dialog"]') !== null,
        ancho: document.documentElement.scrollWidth,
      };
    });
  await page.keyboard.press('d');
  await page.waitForTimeout(400);
  const e0 = await estado();
  exigir(/6 de noviembre/i.test(e0.titulo), `día: el título (${e0.titulo})`);
  exigir(e0.dias === 7 && e0.asa === 'Día', `día: la tira de la semana (${JSON.stringify(e0)})`);
  exigir(
    e0.alto > 300 && e0.abajo <= 844,
    `día: las horas caben y desplazan (${JSON.stringify(e0)})`,
  );
  exigir(e0.ancho <= 390, `día: sin desborde horizontal (${e0.ancho})`);
  // Son las 19:36: se abre con ahora a la vista.
  const ahora = 19.6 * 48;
  exigir(ahora > e0.scroll && ahora < e0.scroll + e0.alto, `día: encuadra ahora (${e0.scroll})`);
  await page.screenshot({ path: join(out, 'calendar-app-dia-hoy-oscuro.png') });

  const medio = e0.y + 200;
  await dedo(200, medio, 200, medio + 120);
  const e1 = await estado();
  exigir(e1.scroll < e0.scroll, `día: en vertical desplaza (${e0.scroll} → ${e1.scroll})`);
  exigir(e1.titulo === e0.titulo && !e1.dialogo, 'día: en vertical ni pasa de día ni crea');

  await dedo(320, medio, 90, medio + 6);
  const e2 = await estado();
  exigir(/7 de noviembre/i.test(e2.titulo) && !e2.dialogo, `día: deslizar pasa (${e2.titulo})`);
  await dedo(90, medio, 320, medio);
  exigir((await estado()).titulo === e0.titulo, 'día: deslizar al revés vuelve');

  // Un evento se abre con un toque, sin crear debajo.
  await page.locator('section [role="button"]', { hasText: 'Tenis' }).scrollIntoViewIfNeeded();
  await quieta();
  const b = await page.locator('section [role="button"]', { hasText: 'Tenis' }).boundingBox();
  await dedo(b.x + 60, b.y + 12);
  exigir(
    (await page.locator('[role="dialog"]', { hasText: 'Tenis' }).count()) === 1,
    'día: tocar un evento lo abre',
  );
  await page.screenshot({
    path: join(out, 'calendar-app-dia-evento-oscuro.png'),
  });
  await page.keyboard.press('Escape');
  await page.waitForTimeout(300);

  // Un hueco crea en la media hora tocada, en el formulario.
  const e3 = await estado();
  const y = e3.y + 100;
  const min = Math.floor((((e3.scroll + 100) / 48) * 60) / 30) * 30;
  const hora = `${String(Math.floor(min / 60)).padStart(2, '0')}:${String(min % 60).padStart(2, '0')}`;
  await dedo(300, y);
  const campos = await page.evaluate(() =>
    [...document.querySelectorAll('[role="dialog"] input')].map((i) => i.value),
  );
  exigir(
    campos.some((v) => v.includes(hora)),
    `día: el hueco crea a las ${hora} (${JSON.stringify(campos)})`,
  );
  await page.keyboard.press('Escape');
  await page.waitForTimeout(300);

  // El botón del título lleva a la lista y vuelve.
  await page.locator('section button[title="Semana"]').tap();
  await page.waitForTimeout(300);
  exigir((await estado()).scroll === -1, 'día: el botón vuelve a la lista');
  await page.screenshot({
    path: join(out, 'calendar-app-dia-lista-oscuro.png'),
  });
  await page.locator('section button[title="Día"]').tap();
  await page.waitForTimeout(300);
  exigir((await estado()).scroll >= 0, 'día: y a las horas');
  await ctx.close();
}

{
  // Calendar no tira para refrescar (2026-12-29): el dedo en vertical es del asa y del
  // desplazamiento. En cada vista del teléfono, con todo en lo alto, un tirón sobre la hoja
  // y otro bajo ella no enseñan el disco ni avisan (`sytue:refresh`), y el del navegador lo
  // apaga `overscroll-behavior-y` en el documento. VISTO EN ROJO sin `pullToRefresh={false}`
  // en CalendarApp y sin la regla de app.css.
  const { page, ctx } = await abrirApp();
  const cdp = await ctx.newCDPSession(page);
  await page.evaluate(() => {
    window.__refrescos = 0;
    window.addEventListener('sytue:refresh', (e) => {
      window.__refrescos++;
      e.preventDefault(); // que el banco no se recargue
    });
  });
  const rebote = await page.evaluate(
    () => getComputedStyle(document.documentElement).overscrollBehaviorY,
  );
  exigir(rebote === 'none', `tirar: el navegador aún recarga al tirar (${rebote})`);
  for (const tecla of ['m', 'w', 'd', 'a']) {
    await page.keyboard.press(tecla);
    await page.waitForTimeout(400);
    for (const y0 of [200, 450]) {
      await page.evaluate(() => {
        for (const e of document.querySelectorAll('*')) if (e.scrollTop > 0) e.scrollTop = 0;
      });
      const disco = await tirar(page, cdp, 195, y0, 200, () =>
        page.evaluate(() => document.querySelector('[data-sytue-pull-indicator]') !== null),
      );
      await page.waitForTimeout(300);
      const n = await page.evaluate(() => window.__refrescos);
      exigir(!disco && n === 0, `tirar: «${tecla}» desde y=${y0} refresca (disco ${disco}, ${n})`);
    }
  }
  await cdp.detach();
  await ctx.close();
}

// SE PONE AL DÍA SOLO: lo que cambia en otro aparato sale en la app abierta con la señal
// del Hub, sin recargar, sin esqueleto y sin quitarle el asa al dedo que está cambiando de
// vista. VISTO EN ROJO sin `alCambiarDatos` en CalendarApp (no sale nunca) y con
// `loadCalendars(); reload()` en vez de `leerPorDetras` (sale el esqueleto).
for (const movil of [true, false]) {
  const nombre = movil ? 'solo 390' : 'solo 1280';
  const servicio = { eventos: EVENTOS_API };
  const { page, ctx } = await abrirApp(movil ? { servicio } : { w: 1280, h: 800, servicio });
  await page.waitForTimeout(400);
  const se = (texto) => page.evaluate((x) => document.body.innerText.includes(x), texto);
  // Lo que delataría una recarga: otra página, o un esqueleto aunque sea un momento.
  await page.evaluate(() => {
    window.__misma = true;
    window.__esqueletos = 0;
    window.__cambios = 0;
    new MutationObserver(() => {
      window.__cambios++;
      if (document.querySelector('[aria-busy="true"]')) window.__esqueletos++;
    }).observe(document.body, { subtree: true, childList: true, attributes: true });
  });
  const senal = (evento = 'datos') =>
    page.evaluate((e) => window.__hub(e, e === 'datos' ? { producto: 'calendar' } : {}), evento);
  const abiertos = await senal('ready');
  exigir(abiertos === 1, `${nombre}: hay ${abiertos} flujos del Hub abiertos`);

  // Sin cambios: relee y no toca nada de lo pintado.
  const antes = servicio.lecturas;
  await page.evaluate(() => (window.__cambios = 0));
  await senal();
  await page.waitForTimeout(500);
  const cambios = await page.evaluate(() => window.__cambios);
  exigir(servicio.lecturas > antes, `${nombre}: la señal no relee`);
  exigir(cambios === 0, `${nombre}: releer lo mismo toca ${cambios} veces la página`);

  // Con un cambio, y en el teléfono con el dedo a medio llevar la hoja a la semana.
  servicio.eventos = [...EVENTOS_API, evApi(6, 20, 'Concierto')];
  if (movil) {
    const asa = page.locator('[role="slider"]');
    const alto = () =>
      page.evaluate(() =>
        Math.round(
          document.querySelector('[role="slider"]').previousElementSibling.getBoundingClientRect()
            .height,
        ),
      );
    const caja = await asa.boundingBox();
    const cdp = await ctx.newCDPSession(page);
    const y0 = caja.y + caja.height / 2;
    const medio = await tirar(page, cdp, caja.x + caja.width / 2, y0, -130, async () => {
      const a = await alto();
      await senal();
      await page.waitForTimeout(500);
      return { a, b: await alto(), sale: await se('Concierto') };
    });
    exigir(medio.sale, `${nombre}: lo nuevo no sale con el dedo en el asa`);
    exigir(
      medio.a === medio.b && medio.a < 264,
      `${nombre}: al ponerse al día la hoja se le fue al dedo (${medio.a} → ${medio.b})`,
    );
    await page.waitForTimeout(400);
    const valor = await asa.getAttribute('aria-valuetext');
    exigir(valor === 'Semana', `${nombre}: el gesto no acabó en la semana (${valor})`);
    await cdp.detach();
  } else {
    await senal();
    await page.waitForTimeout(500);
    exigir(await se('Concierto'), `${nombre}: lo nuevo no sale`);
  }
  await page.screenshot({ path: join(out, `calendar-app-${nombre.replace(' ', '-')}.png`) });

  // Un fallo no se ve; y al volver el flujo tras un corte se relee sin que nadie avise.
  servicio.roto = true;
  await senal();
  await page.waitForTimeout(400);
  exigir(await se('Concierto'), `${nombre}: un fallo por detrás se llevó lo que había`);
  const alertas = await page.evaluate(() =>
    [...document.querySelectorAll('[role="alert"]')].map((e) => e.innerText.trim()).filter(Boolean),
  );
  exigir(alertas.length === 0, `${nombre}: un fallo por detrás sale en pantalla (${alertas})`);
  servicio.roto = false;
  servicio.eventos = EVENTOS_API;
  await senal('error');
  await page.waitForTimeout(1500); // la campana reconecta al segundo
  await senal('ready');
  await page.waitForTimeout(500);
  exigir(!(await se('Concierto')), `${nombre}: lo borrado durante el corte sigue ahí`);
  const fin = await page.evaluate(() => [window.__misma, window.__esqueletos]);
  exigir(fin[0] === true && fin[1] === 0, `${nombre}: recargó o enseñó esqueleto (${fin})`);
  await ctx.close();
}

{
  // 1280: la forma de escritorio sí se pinta (que el banco la sabe ver).
  const { page, ctx } = await abrirApp({ w: 1280, h: 800 });
  const primer = await page.evaluate(() => window.__primerPintado);
  exigir(
    primer.cabecera && primer.esqueletoMes,
    `app 1280: primer pintado (${JSON.stringify(primer)})`,
  );
  await ctx.close();
}

// El selector de vista del cajón en los 26 idiomas: ni se sale del cajón ni trunca.
for (const l of LOCALES) {
  const { page, ctx } = await abrirApp({ l });
  if (l === 'el') {
    const t = await titulo(page);
    exigir(t.texto === 'Νοέμβριος', `app el: el título en nominativo (${t.texto})`);
    await page.screenshot({ path: join(out, 'calendar-app-mes-movil-el-oscuro.png') });
  }
  await page.locator('header[role="banner"] button[aria-controls]').first().tap();
  await page.waitForTimeout(350);
  const g = await page.evaluate(() => {
    const grupo = [...document.querySelectorAll('[role="radiogroup"]')].find((x) =>
      x.closest('[id^="sytue-app-nav-"]'),
    );
    const cajon = grupo?.closest('[id^="sytue-app-nav-"]');
    if (!grupo || !cajon) return null;
    const botones = [...grupo.querySelectorAll('button')];
    return {
      cabe: grupo.scrollWidth <= grupo.clientWidth,
      dentro:
        Math.round(grupo.getBoundingClientRect().right) <=
        Math.round(cajon.getBoundingClientRect().right),
      truncados: botones.filter((b) => b.scrollWidth > b.clientWidth).map((b) => b.textContent),
      n: botones.length,
    };
  });
  exigir(
    g && g.n === 5 && g.cabe && g.dentro && g.truncados.length === 0,
    `cajón ${l}: el selector de vista ${JSON.stringify(g)}`,
  );
  if (['de', 'fi', 'el', 'bg', 'lt'].includes(l)) {
    await page.screenshot({ path: join(out, `calendar-app-cajon-${l}-oscuro.png`) });
  }
  await ctx.close();
}

// El título a 320 (iPhone SE): septiembre de 2027 sin perder el año. La barra deja unos 70 px
// al centro, así que se ve en cifras y el nombre accesible lo dice entero.
//
// Solo con idiomas cuyos datos de ICU trae el Chromium de Playwright: el irlandés no
// viene e Intl cae a otro locale. Se exige antes de medir (Fyne genera sus tablas con el
// ICU completo de Bun y no tiene ese hueco).
for (const l of ['el', 'ro', 'de', 'fi', 'hu', 'lt']) {
  const { page, ctx } = await abrirApp({ l, w: 320, h: 640 });
  const icu = await page.evaluate(
    (x) => new Intl.DateTimeFormat(x, { month: 'long' }).resolvedOptions().locale,
    l,
  );
  if (!icu.startsWith(l)) {
    exigir(false, `320 ${l}: este Chromium no trae ICU de «${l}» (resuelve «${icu}»)`);
    await ctx.close();
    continue;
  }
  for (let i = 0; i < 10; i++) await page.keyboard.press('n');
  const t = await titulo(page);
  exigir(
    t.cabe && /2027/.test(t.texto ?? '') && /2027/.test(t.nombre ?? ''),
    `320 ${l}: el título con su año (${JSON.stringify(t)})`,
  );
  if (l === 'el' || l === 'ro') {
    await page.screenshot({ path: join(out, `calendar-app-sep2027-${l}-320.png`) });
  }
  await ctx.close();
}

await browser.close();
if (fallos > 0) {
  console.error(`mes-movil: ${fallos} comprobación(es) fallida(s)`);
  process.exit(1);
}
console.log(`mes-movil: todo en orden; capturas en ${out}`);
