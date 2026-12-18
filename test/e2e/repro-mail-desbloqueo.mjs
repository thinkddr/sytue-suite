// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//
// ¿Abre Sytue Mail sus datos cifrados? Sonda de la puerta de la bóveda de Mail con la
// cuenta de auditoría, contra producción.
//
// POR QUÉ EXISTE. v4.0.2 seguía sin abrir el correo cifrado con
// `prepare/mail.capacidades.error.Error.crypto_rejected.core.puerto.rechazado.host.authority.revalidate.error.Error.host_port_rejected`,
// y el barrido móvil daba Mail por «ok»: `abrirPuertaCifrado` espera 15 s a que la
// puerta deje de estar «abriendo» y, si no ha terminado, la da por abierta. La
// preparación de Mail (núcleo, autoridad, capacidades) tarda más, así que el barrido
// medía el esqueleto de carga. Aquí se espera al final de verdad: o la app, o el
// código del fallo.
//
// DOS PASADAS desde el 2026-11-29: la primera, en un navegador limpio (un dispositivo
// nuevo); la segunda, VOLVER A ENTRAR en el mismo, que es lo que la persona hace a
// diario y lo que no puede tardar. De cada una, cuánto tardó y qué pidió.
//
// LA PRIMERA ES LARGA, tal cual está desplegado (2026-11-29). La segunda, con el arreglo de
// `PqcSourcePort.capabilitiesHandlers` inyectado, sobró en cuanto v4.0.3 lo publicó, y
// lo que quedaba era «agotado» sin código: la puerta abriendo sin decir si avanzaba.
// Ahora espera hasta ESPERA_MS y cada 30 s dice qué pide la página (peticiones
// terminadas por ruta, las que siguen en curso y desde cuándo, las fallidas): una
// importación que avanza se ve en descargas y subidas; una puerta colgada, en nada, o
// en una petición que no vuelve.
//
// SOLO PRUEBA ALGO SI LA CUENTA ABRE SU CORREO POR LA BÓVEDA (`estadoDelCorreo`). Con el
// correo en Matrix, la puerta de la bóveda no se monta y «abierta» no dice nada: así
// salió la primera tirada contra v4.0.2 (run 46022534651): Mail «abría» con el camino
// de la bóveda roto para todos, porque la cuenta de auditoría no pasaba por él.
//
// En la nube (`mobile.yml` → `workflow_dispatch`, `reproductor=repro-mail-desbloqueo.mjs`).
// Desde el portátil NO: lo que decide es dónde corre el navegador.
//
//   SYTUE_AUDIT_EMAIL=… SYTUE_AUDIT_PASS=… SYTUE_AUDIT_TOTP=… bun run repro-mail-desbloqueo.mjs
import { chromium } from 'playwright';
import { codigoTOTP, porQueNoEntra } from './tests/helpers.ts';
import {
  PERFIL_CIFRADO,
  espejoDeLaBovedaGuardado,
  estadoDelCorreo,
  estadoPuertaCifrado,
  nucleoDesplegado,
} from './tests/puerta-cifrado.ts';

const DOMINIO = process.env.SYTUE_BASE_DOMAIN || 'sytue.eu';
const IDP = `id.${DOMINIO}`;
// Por el host de organización, como `sembrar-auditoria.mjs`: el flujo OIDC empieza y
// acaba en el mismo host.
const HOST = `${process.env.SYTUE_ORG_HOST || 'corporate'}.${DOMINIO}`;
/**
 * La app que se sondea: Mail, o Drive con `SYTUE_SONDA_APP=drive` (lo pone
 * `repro-drive-desbloqueo.mjs`). Son las dos que guardan sus datos en la bóveda y
 * hacen esperar a la persona con «Desbloqueando…» al entrar.
 */
const APP = process.env.SYTUE_SONDA_APP === 'drive' ? 'drive' : 'mail';
const NOMBRE = APP === 'drive' ? 'Drive' : 'Mail';
const BASE = `/${APP}`;
const CRED = {
  email: process.env.SYTUE_AUDIT_EMAIL || '',
  pass: process.env.SYTUE_AUDIT_PASS || '',
  totp: process.env.SYTUE_AUDIT_TOTP || '',
};
if (!CRED.email || !CRED.pass) {
  console.error('Faltan SYTUE_AUDIT_EMAIL / SYTUE_AUDIT_PASS.');
  process.exit(2);
}
/**
 * PASAR EL CORREO DE LA CUENTA A LA BÓVEDA (autorizado por el dueño el 2026-11-27).
 * Solo con `SYTUE_TRASPASO_BOVEDA=1`, que pone `traspaso-auditoria-boveda.mjs`: el paso
 * `reproductor` de `mobile.yml` solo acepta un nombre de fichero, y así la sonda de
 * siempre no traspasa nunca por accidente. Es lo que hace el botón «Pasar a la bóveda»
 * de Mail: vacía el correo privado de la cuenta en Matrix y abre una bóveda nueva.
 */
const TRASPASO = process.env.SYTUE_TRASPASO_BOVEDA === '1';
/**
 * Lo que puede tardar la preparación de Mail con el núcleo sin caché. Un navegador limpio
 * es un dispositivo nuevo: adopta y comprueba lo ya importado antes de seguir.
 */
const ESPERA_MS = 1_200_000;
/**
 * Lo más que puede tardar VOLVER a entrar en Mail en el mismo navegador. Holgado para
 * un runner compartido; lo que busca es que no vuelva a ser cosa de minutos.
 */
const VOLVER_MS = 45_000;
/** Cada cuánto se cuenta lo que pide la página. */
const TRAMO_MS = 30_000;
/** Tanto tiempo seguido sin puerta para darla por abierta (y no una página a medio hidratar). */
const ABIERTA_MS = 10_000;

const browser = await chromium.launch();
// Sin service worker: si sirviera el JS de caché, el arreglo de la segunda pasada no
// llegaría a la página.
const ctx = await browser.newContext({ viewport: { width: 1280, height: 900 }, serviceWorkers: 'block' });
const page = await ctx.newPage();

// El JS de Mail que sirve producción, de CUALQUIER host del dominio: tras el login Mail
// puede quedarse en `mail.<dominio>` y no en el de la organización, y filtrando solo por
// `HOST` no se leía ni un fichero (la primera tirada del traspaso, run 46084622774, se
// paró diciendo que faltaba el arreglo con v4.0.5 ya desplegada).
const jsMail = [];
page.on('response', (res) => {
  const u = new URL(res.url());
  if (u.hostname.endsWith(`.${DOMINIO}`) && u.pathname.startsWith(`${BASE}/`) && u.pathname.endsWith('.js'))
    jsMail.push(res.text().then((texto) => ({ url: u.pathname, texto }), () => ({ url: u.pathname, texto: '' })));
});

/**
 * ¿Sirve producción el arreglo del puerto de capacidades (v4.0.3)? Por la FORMA y no por
 * un nombre: tiene que verse el JS del puerto (`source.capabilities`) y ninguno con el
 * puerto roto (`SOLO_CAPACIDADES`, solo `source.capabilities`). Sin ver ese JS no se
 * sabe, y no se afirma nada.
 */
async function arregloServido() {
  const js = await Promise.all(jsMail);
  const conPuerto = js.filter((j) => j.texto.includes('"source.capabilities"'));
  const rotos = conPuerto.filter((j) => j.texto.search(SOLO_CAPACIDADES) >= 0);
  console.log(
    `   JS de Mail leído: ${js.length} ficheros (${js.filter((j) => j.texto).length} con cuerpo), ` +
      `${conPuerto.length} con el puerto de capacidades, ${rotos.length} con el puerto roto; ` +
      `página en ${new URL(page.url()).host}`,
  );
  if (!conPuerto.length) return 'sin_ver';
  return rotos.length ? 'roto' : 'arreglado';
}

/**
 * ¿Abre el espejo de la bóveda desplegado cada página del historial de varios en varios
 * (v4.0.21, `ingest` de `record-mirror.ts`) o de uno en uno? Por la FORMA del JS
 * minificado, como `arregloServido`: los dos piden `this.loose.get(….event_id) ?? await
 * this.open(`, y solo el de varios en varios lo envuelve en un `try` que se queda con el
 * primer fallo (`failure ??= { error }`).
 *
 * POR QUÉ. El 2026-12-05 esta sonda midió Mail con la v4.0.21 publicada y dio lo mismo que
 * con la v4.0.17 (24 s limpio). Producción seguía sirviendo el JS de antes, el mismo
 * `MailApp.*.js` que el día anterior, y nada en la salida lo decía. Medir una mejora
 * contra un despliegue que no la lleva no mide nada.
 */
const INGEST = /this\.loose\.get\([\w$]+\.event_id\)\?\?\(?await this\.open\(/u;
const INGEST_EN_PARALELO =
  /this\.loose\.get\([\w$]+\.event_id\)\?\?\(?await this\.open\([^]{0,80}?\}catch\(([\w$]+)\)\{[\w$]+\?\?=\{error:\1\}/u;
async function decirEspejo() {
  const js = await Promise.all(jsMail);
  const conIngest = js.filter((j) => INGEST.test(j.texto));
  console.log(
    !conIngest.length
      ? `   espejo de la bóveda desplegado: no se vio su JS (${js.length} ficheros leídos); no se afirma nada`
      : conIngest.some((j) => INGEST_EN_PARALELO.test(j.texto))
        ? '   espejo de la bóveda desplegado: abre cada página del historial de ocho en ocho (v4.0.21 o posterior)'
        : '   espejo de la bóveda desplegado: abre de UNO EN UNO. Lo desplegado es anterior a v4.0.21: ' +
          'estos tiempos no miden la bóveda en paralelo',
  );
}

// El código del fallo que deja la puerta en la consola (`PqVaultGate`), y las
// excepciones sin capturar.
const avisos = [];
page.on('console', (m) => {
  const t = m.text();
  if (t.startsWith('[sytue]')) avisos.push(t.slice(0, 400));
});
page.on('pageerror', (e) => avisos.push(`excepción en la página: ${String(e).slice(0, 300)}`));

/**
 * Lo que pide la página, por ruta y sin identificadores (ni salas, ni usuarios, ni
 * objetos): si la puerta avanza o espera algo que no vuelve. Con el contexto entero,
 * para no perder lo que pidan los workers del núcleo.
 */
const red = { hechas: new Map(), enCurso: new Map(), fallidas: [], pasada: new Map(), linea: [] };
function ruta(url) {
  const u = new URL(url);
  // Los registros de la bóveda, aparte: una página del historial (`records?…`) no es
  // lo mismo que un registro pedido suelto (`records/:id`), y antes salían juntos. Lo
  // que alargaba la apertura era pedir el historial entero y cada documento suelto en
  // cada operación del buzón.
  const registros = /\/api\/pq-vault\/records(\/[^/]+)?$/u.exec(u.pathname);
  if (registros)
    return `${u.hostname.split('.')[0]} pq-vault/records${
      registros[1] ? '/:id' : u.searchParams.has('transaction_id') ? '?transaction_id' : '?página'
    }`;
  const partes = u.pathname
    .split('/')
    .filter(Boolean)
    .slice(0, 4)
    .map((p) => {
      let d = p;
      try {
        d = decodeURIComponent(p);
      } catch {
        // tal cual
      }
      return /^[!$@#]/.test(d) || (/\d/.test(d) && d.length > 12) || d.length > 40 ? ':id' : d;
    });
  return `${u.hostname.split('.')[0]} /${partes.join('/')}`;
}
ctx.on('request', (req) => red.enCurso.set(req, Date.now()));
ctx.on('requestfinished', (req) => {
  const ini = red.enCurso.get(req);
  red.enCurso.delete(req);
  const k = ruta(req.url());
  if (ini !== undefined) red.linea.push({ k, ini, fin: Date.now() });
  red.hechas.set(k, (red.hechas.get(k) ?? 0) + 1);
  red.pasada.set(k, (red.pasada.get(k) ?? 0) + 1);
});
ctx.on('requestfailed', (req) => {
  const ini = red.enCurso.get(req);
  red.enCurso.delete(req);
  if (ini !== undefined) red.linea.push({ k: ruta(req.url()), ini, fin: Date.now(), fallo: true });
  red.fallidas.push(`${ruta(req.url())} (${req.failure()?.errorText ?? 'sin motivo'})`);
});

function informarRed(desde) {
  const ahora = Date.now();
  const total = [...red.hechas.values()].reduce((a, n) => a + n, 0);
  const rutas = [...red.hechas]
    .sort((a, b) => b[1] - a[1])
    .slice(0, 6)
    .map(([k, n]) => `${n}× ${k}`);
  const colgadas = [...red.enCurso]
    .map(([req, t]) => [ruta(req.url()), Math.round((ahora - t) / 1000)])
    .filter(([, s]) => s >= 10)
    .sort((a, b) => b[1] - a[1])
    .slice(0, 3)
    .map(([k, s]) => `${k} (${s} s)`);
  const fallidas = red.fallidas.splice(0);
  console.log(
    `   ${Math.round((ahora - desde) / 1000)} s · ${total} peticiones: ${rutas.join(', ') || 'ninguna'}` +
      (colgadas.length ? ` · sin volver: ${colgadas.join(', ')}` : '') +
      (fallidas.length ? ` · ${fallidas.length} fallidas: ${fallidas.slice(0, 3).join(', ')}` : ''),
  );
  red.hechas.clear();
}

/** Todo lo pedido en una pasada entera (una apertura), y se pone a cero. */
function resumenDePasada() {
  const total = [...red.pasada.values()].reduce((a, n) => a + n, 0);
  const rutas = [...red.pasada]
    .sort((a, b) => b[1] - a[1])
    .slice(0, 8)
    .map(([k, n]) => `${n}× ${k}`);
  red.pasada.clear();
  return `${total} peticiones: ${rutas.join(', ') || 'ninguna'}`;
}

/**
 * LA LÍNEA DE TIEMPO de una pasada, hasta que la app abre: qué se pidió, cuándo y cuánto
 * tardó, en orden de salida. Contar peticiones no decía cuál alarga la espera; esto
 * enseña lo que va en serie (una sale cuando acaba la anterior) y lo que no vuelve.
 * Sin identificadores, como el resto (`ruta`). Va después el resumen por ruta: cuántas,
 * cuánto suman y la más lenta.
 */
function lineaDeTiempo(desde, hasta) {
  const linea = red.linea.filter((p) => p.ini <= hasta).sort((a, b) => a.ini - b.ini);
  red.linea.length = 0;
  const s = (ms) => ((ms - desde) / 1000).toFixed(1).padStart(5);
  console.log(`   línea de tiempo hasta abrir (${linea.length} peticiones; segundo de salida → de vuelta, duración):`);
  for (const p of linea.slice(0, 160))
    console.log(`   ${s(p.ini)} → ${s(p.fin)} ${String(p.fin - p.ini).padStart(6)} ms  ${p.k}${p.fallo ? ' (fallida)' : ''}`);
  const porRuta = new Map();
  for (const p of linea) {
    const r = porRuta.get(p.k) ?? { n: 0, suma: 0, max: 0 };
    r.n++;
    r.suma += p.fin - p.ini;
    r.max = Math.max(r.max, p.fin - p.ini);
    porRuta.set(p.k, r);
  }
  console.log('   por ruta (las que más suman):');
  for (const [k, r] of [...porRuta].sort((a, b) => b[1].suma - a[1].suma).slice(0, 12))
    console.log(`   ${String(r.n).padStart(4)}× ${String(r.suma).padStart(7)} ms en total, la más lenta ${String(r.max).padStart(6)} ms  ${k}`);
}

/** Dónde está la página y qué dice, sin la query ni ninguna dirección de correo. */
async function dondeEsta() {
  const u = new URL(page.url());
  const texto = ((await page.locator('body').innerText().catch(() => '')) || '')
    .replace(/[^\s@]+@[^\s@]+/gu, '<correo>')
    .replace(/\s+/gu, ' ')
    .trim();
  return `${u.host}${u.pathname} · «${texto.slice(0, 240)}»`;
}

async function entrar() {
  if (new URL(page.url()).hostname !== IDP) return;
  // El formulario de siempre pide correo y contraseña; si el IdP ya conoce a la persona
  // puede pedir solo la contraseña. Sin ninguno de los dos, se dice DÓNDE se quedó: la
  // primera tirada del traspaso (run 46085098414) murió esperando el correo sin decirlo.
  const correo = page.locator('input[name=email]');
  const clave = page.locator('input[name=password]');
  const hay = await clave.waitFor({ timeout: 20_000 }).then(() => true, () => false);
  if (!hay) throw new Error(`el IdP no pide la contraseña: ${await dondeEsta()}`);
  // Solo si se puede escribir: al volver a entrar para desbloquear, el IdP lo enseña ya
  // relleno y fijo, y esperar a poder escribirlo agotaba los 30 s de `fill`. Así se
  // cortó a medias la importación del traspaso (run 46085098414) al cerrar el navegador.
  if (await correo.isEditable().catch(() => false)) await correo.fill(CRED.email);
  await clave.fill(CRED.pass);
  await page.click('button[type=submit]');
  // El segundo factor se reconoce por la URL (`step_up=1`, ver sembrar-auditoria.mjs).
  const pide = () => /[?&]step_up=1/.test(page.url());
  await page.waitForURL(pide, { timeout: 15_000 }).catch(() => {});
  const campo = page.locator('input[name=code], input[name=totp], input[autocomplete="one-time-code"]').first();
  if (await campo.waitFor({ timeout: pide() ? 30_000 : 5_000 }).then(() => true, () => false)) {
    if (!CRED.totp) throw new Error('la cuenta pide segundo factor y no hay SYTUE_AUDIT_TOTP');
    await campo.fill(codigoTOTP(CRED.totp));
    await page.click('button[type=submit]');
  }
  try {
    await page.waitForURL((u) => u.hostname !== IDP, { timeout: 60_000 });
  } catch {
    const porque = porQueNoEntra(page.url());
    throw new Error(`el login no sale del IdP: ${porque || page.url().slice(0, 160)}`);
  }
}

// En cualquier host del dominio: tras el login Mail puede quedarse en `mail.<dominio>`.
const enMail = (u) =>
  u.hostname !== IDP && u.hostname.endsWith(`.${DOMINIO}`) && u.pathname.startsWith(BASE);

/**
 * El origen donde vive Mail tras el primer login (`mail.<dominio>`, no siempre el de la
 * organización). Se vuelve SIEMPRE por él: la marca del traspaso va en el
 * `sessionStorage` de ese origen, y entrar por otro host la dejaba atrás.
 */
let origenMail = `https://${HOST}`;

async function abrirMail() {
  await page.goto(`${origenMail}${BASE}/`, { waitUntil: 'domcontentloaded' });
  await page.waitForURL((u) => enMail(u) || u.hostname === IDP, { timeout: 60_000 }).catch(() => {});
  await entrar();
  await page.waitForURL(enMail, { timeout: 60_000 }).catch(() => {});
  if (enMail(new URL(page.url()))) origenMail = new URL(page.url()).origin;
  else throw new Error(`${NOMBRE} no llega a abrir: ${await dondeEsta()}`);
}

/** Espera al final de la puerta: `abierta`, `fallo` (con su código) o `cerrada`. */
async function esperarPuerta() {
  avisos.length = 0;
  red.pasada.clear();
  red.linea.length = 0;
  // El reloj arranca ANTES de ir a la app: lo que espera la persona desde que entra. La
  // primera tirada con dos pasadas (run 46292664234) lo arrancaba después del inicio de
  // sesión y daba «2 s» en el navegador limpio y 16 s al volver a entrar.
  const desde = Date.now();
  await abrirMail();
  let reentrado = false,
    abiertaDesde = 0;
  const hasta = desde + ESPERA_MS;
  let tramo = desde + TRAMO_MS;
  while (Date.now() < hasta) {
    await page.waitForTimeout(2000);
    if (Date.now() >= tramo) {
      informarRed(desde);
      tramo += TRAMO_MS;
    }
    const codigo =
      (await page
        .evaluate(() => document.querySelector('[data-sytue-boveda-fallo]')?.getAttribute('data-sytue-boveda-fallo') ?? '')
        .catch(() => '')) ||
      (avisos.find((a) => a.includes('no abrió:'))?.split('no abrió:')[1]?.trim() ?? '');
    if (codigo) return { estado: 'fallo', codigo, segundos: Math.round((Date.now() - desde) / 1000) };
    const estado = await page.evaluate(estadoPuertaCifrado, PERFIL_CIFRADO).catch(() => 'abriendo');
    if (estado === 'cerrada') {
      // Sin la clave de desbloqueo en este contexto: se vuelve a entrar como lo haría
      // la persona (`/auth/login?unlock=1`), una sola vez.
      if (reentrado) {
        const texto = ((await page.locator('body').innerText().catch(() => '')) || '').replace(/\s+/g, ' ');
        return { estado: 'cerrada', codigo: '', texto: texto.slice(0, 300) };
      }
      reentrado = true;
      await page.goto(`${origenMail}${BASE}/auth/login?unlock=1&returnTo=${encodeURIComponent(`${BASE}/`)}`, {
        waitUntil: 'domcontentloaded',
      });
      await page.waitForURL((u) => enMail(u) || u.hostname === IDP, { timeout: 60_000 }).catch(() => {});
      await entrar();
      await page.waitForURL(enMail, { timeout: 60_000 }).catch(() => {});
      abiertaDesde = 0;
      continue;
    }
    if (estado === 'abierta') {
      abiertaDesde ||= Date.now();
      // Lo que tardó es hasta que dejó de haber puerta, no hasta darla por buena.
      if (Date.now() - abiertaDesde >= ABIERTA_MS)
        return { estado: 'abierta', codigo: '', segundos: Math.round((abiertaDesde - desde) / 1000), desde, hasta: abiertaDesde };
    } else abiertaDesde = 0;
  }
  return { estado: 'agotado', codigo: '', segundos: Math.round((Date.now() - desde) / 1000) };
}

/**
 * Lo que el espejo de la bóveda tiene guardado en este navegador (ver
 * `espejoDeLaBovedaGuardado`). Lo nuevo se guarda junto y con un pequeño retraso
 * (`pendingTopDelayMs`), así que se espera antes de mirar.
 */
async function espejoGuardado() {
  await page.waitForTimeout(2500);
  return page.evaluate(espejoDeLaBovedaGuardado).catch(() => -1);
}

/**
 * Qué núcleo de Mail sirve el despliegue y si lleva ya el arreglo de la importación
 * (v4.0.13: une lo que dos importadores publicaron dos veces). La marca es el nombre
 * de un paso del motivo de fallo que no existía antes: `archivo_unido`.
 */
async function decirNucleo() {
  if (APP !== 'mail') return;
  const nucleo = await page.evaluate(nucleoDesplegado, [BASE, 'mail', 'archivo_unido']).catch(() => null);
  console.log(
    nucleo
      ? `   núcleo de Mail desplegado: sha256 ${nucleo.sha256.slice(0, 16)}…, ${(nucleo.bytes / (1 << 20)).toFixed(1)} MiB; ` +
          (nucleo.lleva
            ? 'LLEVA el arreglo de la importación (v4.0.13 o posterior)'
            : 'NO lleva el arreglo de la importación: lo desplegado es anterior a v4.0.13')
      : '   núcleo de Mail desplegado: no se pudo mirar',
  );
}

function informar(etiqueta, r) {
  console.log(`\n── ${etiqueta}: ${r.estado} a los ${r.segundos} s · ${resumenDePasada()}`);
  if (r.codigo) console.log(`   código del fallo: ${r.codigo}`);
  if (r.texto) console.log(`   la puerta dice: ${r.texto}`);
  if (r.hasta) lineaDeTiempo(r.desde, r.hasta);
  for (const a of avisos) console.log(`   consola: ${a}`);
}

/**
 * El puerto temporal de capacidades roto (anterior a v4.0.3), sobre el JS minificado: el
 * que solo lleva `source.capabilities`. El de Matrix ya empieza por
 * `authority.revalidate` (v4.0.2) y no casa. Lo mira el traspaso antes de vaciar nada.
 */
const SOLO_CAPACIDADES =
  /handlers:\{\s*(["'`])source\.capabilities\1\s*:\s*([\w$]+)\.handlers\[\s*(["'`])source\.capabilities\3\s*\]\s*\}/g;

/**
 * Pide el traspaso como el botón «Pasar a la bóveda» (`pedirTraspaso` de
 * apps/mail/src/client/almacenCorreo.ts): la marca de la pestaña. La siguiente carga de
 * Mail abre la bóveda nueva y la olvida en cuanto el correo abre.
 */
async function pedirTraspaso() {
  await abrirMail();
  await page.waitForTimeout(5000);
  const { almacen: antes, entrada } = await page
    .evaluate(estadoDelCorreo, BASE)
    .catch(() => ({ almacen: 'dudoso', entrada: 'dudoso' }));
  console.log(
    `   antes del traspaso, la cuenta abre su correo por «${antes}»; entrada privada «${entrada}»`,
  );
  if (antes === 'boveda') return;
  // Las dos cosas que la bóveda nueva necesita para abrir, comprobadas ANTES de vaciar
  // nada: el arreglo del puerto (v4.0.3) en el JS y la entrada privada montada en el
  // servicio (v4.0.5). La segunda faltaba con la primera ya desplegada.
  const arreglo = await arregloServido();
  if (arreglo !== 'arreglado')
    throw new Error(
      arreglo === 'roto'
        ? 'producción sirve todavía el puerto de capacidades roto (anterior a v4.0.3): el traspaso ' +
            'acabaría en la bóveda rota. No se ha tocado nada.'
        : 'no se ha visto el JS del puerto de capacidades de Mail, así que no se sabe si lleva el ' +
            'arreglo de v4.0.3. No se ha tocado nada.',
    );
  if (entrada !== 'lista')
    throw new Error(
      `el servicio de Mail dice que la entrada privada está «${entrada}»: la bóveda nueva no ` +
        'abriría (`…core.entrada_no_lista`). No se ha tocado nada.',
    );
  if (antes !== 'matrix')
    throw new Error(`la autoridad de Rooms contesta «${antes}»: no se pide un traspaso a ciegas`);
  const pedido = await page.evaluate(async (base) => {
    const sesion = await (await fetch(`${base}/auth/session`)).json();
    const actor = sesion?.user?.id;
    if (typeof actor !== 'string' || !actor) return false;
    sessionStorage.setItem(`sytue.mail.traspaso:${sesion.tenant ?? ''}:${actor}`, '1');
    return true;
  }, BASE);
  if (!pedido) throw new Error('sin sesión de Mail: no se puede pedir el traspaso');
  console.log('   traspaso pedido: Mail abre una bóveda nueva y deja de usar Matrix');
}

let salida = 1;
try {
  if (TRASPASO && APP !== 'mail') throw new Error('el traspaso a la bóveda es solo del correo');
  if (TRASPASO) await pedirTraspaso();
  const tal = await esperarPuerta();
  // Sin la bóveda, «abierta» no dice nada de ella: Matrix o la pantalla de «Pasar a la
  // bóveda» tampoco llevan la marca de la puerta (ver `estadoDelCorreo`).
  // Drive vive siempre en la bóveda; lo de Matrix o bóveda es solo del correo.
  const { almacen, entrada } =
    APP === 'mail'
      ? await page
          .evaluate(estadoDelCorreo, BASE)
          .catch(() => ({ almacen: 'dudoso', entrada: 'dudoso' }))
      : { almacen: 'boveda', entrada: 'no aplica' };
  if (APP === 'mail')
    console.log(`\n   la cuenta abre su correo por «${almacen}»; entrada privada «${entrada}»`);
  informar(`${NOMBRE} tal cual está desplegado`, tal);
  if (tal.estado === 'abierta' && almacen !== 'boveda') {
    console.log(
      '\n✗ La cuenta no abre su correo por la bóveda: esta sonda no prueba el camino de la bóveda.',
    );
  } else if (tal.estado === 'abierta') {
    console.log(`\n✓ ${NOMBRE} abre sus datos cifrados en la bóveda (${tal.segundos} s en un navegador limpio).`);
    await decirNucleo();
    await decirEspejo();
    const guardado = await espejoGuardado();
    console.log(
      guardado > 0
        ? `   espejo de la bóveda en este navegador: ${guardado} entradas guardadas`
        : guardado === 0
          ? '   espejo de la bóveda en este navegador: NADA guardado. Lo desplegado es anterior a ' +
            'v4.0.12 o el almacén del equipo no guarda: volver a entrar costará el historial entero.'
          : '   espejo de la bóveda en este navegador: no se pudo mirar',
    );
    // VOLVER A ENTRAR, en el mismo navegador: lo que hace la persona cada vez que abre
    // Mail. La bóveda guarda en el equipo lo que ya vio (`record-mirror.ts`), así que
    // no puede costar otra vez el historial entero. Esto es lo que se queda esperando
    // quien entra a diario, y la primera pasada no lo medía.
    const otra = await esperarPuerta();
    informar(`Volver a entrar en ${NOMBRE}, mismo navegador`, otra);
    if (otra.estado !== 'abierta') {
      console.log(`\n✗ ${NOMBRE} abrió la primera vez y no al volver a entrar.`);
    } else if (otra.segundos * 1000 > VOLVER_MS) {
      console.log(
        `\n✗ Volver a entrar en ${NOMBRE} tarda ${otra.segundos} s (tope: ${VOLVER_MS / 1000} s): ` +
          'la persona se queda mirando «Desbloqueando…» cada vez que entra.',
      );
    } else {
      console.log(`\n✓ Volver a entrar en ${NOMBRE} tarda ${otra.segundos} s.`);
      salida = 0;
    }
  } else if (tal.estado === 'agotado') {
    const ahora = Date.now();
    const colgadas = [...red.enCurso].map(([req, t]) => `${ruta(req.url())} (${Math.round((ahora - t) / 1000)} s)`);
    console.log(
      `\n✗ La puerta sigue abriendo a los ${ESPERA_MS / 60_000} min, sin código de fallo.` +
        (colgadas.length ? ` Sin volver: ${colgadas.slice(0, 8).join(', ')}` : ' Ninguna petición en curso.'),
    );
  } else {
    console.log(`\n✗ ${NOMBRE} no abrió sus datos cifrados: el código de arriba es el fallo.`);
  }
} catch (e) {
  console.log(`\n✗ excepción: ${String(e).slice(0, 400)}`);
  await page.screenshot({ path: '/tmp/repro-mail-desbloqueo.png' }).catch(() => {});
} finally {
  await browser.close();
}
process.exit(salida);
