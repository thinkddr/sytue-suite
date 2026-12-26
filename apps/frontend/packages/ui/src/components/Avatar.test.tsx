/**
 * Avatar — su contrato: con foto la pinta, sin foto pone las iniciales, y si la
 * foto NO carga vuelve a las iniciales en vez de dejar un hueco.
 *
 * Lo último no es teórico: un `<img>` roto conserva su caja, así que en la topbar
 * de la suite se veía un cuadro gris vacío donde va la persona. Ocurre en cuanto
 * la URL del proveedor de identidad caduca o la bloquea el navegador, y ni el
 * usuario puede entenderlo ni arreglarlo. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { render } from 'preact';
import type { VNode } from 'preact';
import { Avatar } from './Avatar.js';

// Idempotente: otro fichero de test puede haber registrado ya happy-dom.
if (typeof document === 'undefined') GlobalRegistrator.register();

// happy-dom no carga imágenes y da TODAS por terminadas y sin píxeles, que es
// exactamente cómo se ve una rota. Aquí una imagen está «cargando» salvo que el
// test diga que ya falló, que es lo que pasa en un navegador de verdad.
let yaFallo = false;
Object.defineProperty(HTMLImageElement.prototype, 'complete', {
  configurable: true,
  get: () => yaFallo,
});

function mount(children: VNode): HTMLElement {
  const host = document.createElement('div');
  document.body.appendChild(host);
  render(children, host);
  return host;
}

/**
 * Preact re-renderiza en el siguiente tick, no dentro del propio evento, y sus efectos esperan
 * además al siguiente cuadro. Se espera a que pase, no un rato fijo: 20 ms no bastaban en el CI.
 */
const hasta = async (listo: () => boolean): Promise<void> => {
  for (let i = 0; i < 200 && !listo(); i++) await new Promise((r) => setTimeout(r, 10));
};

/** Un booleano, y no el nodo: al fallar, `expect(nodo)` vuelca el DOM entero (300 MB de registro). */
const hayFoto = (host: HTMLElement): boolean => host.querySelector('img') !== null;

/** Las iniciales que se ven: van en `data-iniciales` y las pinta el `::before`. */
const iniciales = (host: HTMLElement): string | null =>
  host.querySelector('[data-iniciales]')?.getAttribute('data-iniciales') ?? null;

test('sin foto pone las iniciales del nombre', () => {
  expect(iniciales(mount(<Avatar name="Daniel Delgado" size="sm" />))).toBe('DD');
});

// Las iniciales no son texto: dentro de un botón con nombre propio, un «DD» visible que
// no está en ese nombre es label-content-name-mismatch de axe (accesibilidad-office de
// v3.19.1). Quien las anuncia es el `role="img"` con el nombre de la persona.
test('las iniciales no son texto del DOM y la persona se anuncia por su nombre', () => {
  const host = mount(<Avatar name="Daniel Delgado" size="sm" />);
  expect(host.textContent).toBe('');
  const img = host.querySelector('[role="img"]')!;
  expect(img.getAttribute('aria-label')).toBe('Daniel Delgado');
  expect(img.className).toContain('before:content-[attr(data-iniciales)]');
});

test('una foto que no carga cae a las iniciales, no deja un cuadro vacío', async () => {
  const host = mount(<Avatar name="Daniel Delgado" src="https://x.invalido/f.jpg" size="sm" />);
  expect(hayFoto(host)).toBe(true);

  host.querySelector('img')!.dispatchEvent(new Event('error'));
  await hasta(() => !hayFoto(host));

  expect(hayFoto(host)).toBe(false);
  expect(iniciales(host)).toBe('DD');
});

// El caso de la barra de la suite: se pinta en el servidor, el `<img>` falla
// antes de hidratar y su `error` no lo oye nadie. Sin mirarlo al montar se quedaba
// el icono de imagen rota en vez de las iniciales. VISTO EN ROJO quitando el
// `useEffect` de Avatar.tsx: queda el `<img>` y no salen las iniciales.
test('una foto que ya falló antes de montar también cae a las iniciales', async () => {
  yaFallo = true;
  try {
    const host = mount(<Avatar name="Daniel Delgado" src="https://x.invalido/g.jpg" size="sm" />);
    await hasta(() => !hayFoto(host));
    expect(hayFoto(host)).toBe(false);
    expect(iniciales(host)).toBe('DD');
  } finally {
    yaFallo = false;
  }
});

test('cambiar de foto vuelve a intentarlo: el fallo es de UNA url, no del avatar', async () => {
  const host = mount(<Avatar name="Ana Soto" src="https://x.invalido/1.jpg" size="sm" />);
  host.querySelector('img')!.dispatchEvent(new Event('error'));
  await hasta(() => iniciales(host) !== null);
  expect(iniciales(host)).toBe('AS');

  render(<Avatar name="Ana Soto" src="https://x.valido/2.jpg" size="sm" />, host);
  await hasta(() => hayFoto(host));
  expect(host.querySelector('img')?.getAttribute('src')).toBe('https://x.valido/2.jpg');
});

// Una lista de personas dispara UNA petición por fila. Sin `lazy`, abrir una
// libreta con foto en cada contacto encola cientos de GET a la vez, casi todos
// por debajo del pliegue; y sin `async` la decodificación bloquea el hilo
// principal fila a fila. Es un atributo de una línea que un refactor tira sin
// enterarse, y su ausencia no rompe nada visible: solo la red.
test('la foto se carga en diferido y se decodifica fuera del hilo principal', () => {
  const img = mount(
    <Avatar name="Ana Soto" src="https://x.valido/a.jpg" size="sm" />,
  ).querySelector('img');
  expect(img?.getAttribute('loading')).toBe('lazy');
  expect(img?.getAttribute('decoding')).toBe('async');
});

// La presencia no va solo en el color (WCAG 1.4.1): cada estado lleva su forma —en
// línea el disco, ausente la luna, no molestar la raya, desconectado el aro— y un
// nombre traducido. VISTO EN ROJO (2026-09-26, saboteado a mano): sin FORMA, los
// cuatro puntos son el mismo disco con otro color.
test('cada presencia lleva su forma y su nombre, no solo un color', () => {
  const formas = (['online', 'away', 'dnd', 'offline'] as const).map((p) => {
    const punto = mount(<Avatar name="Ada" size="sm" presence={p} />).querySelector(
      '[data-presencia]',
    ) as HTMLElement;
    expect(punto.getAttribute('aria-label')).toBeTruthy();
    const forma = punto.querySelector('span') as HTMLElement | null;
    return forma ? forma.getAttribute('style') : 'lleno';
  });
  expect(new Set(formas).size).toBe(4);
  expect(formas[0]).toBe('lleno');
});

test('fija medidas en px explícitos (Preact 11 no añade sufijo automático)', () => {
  const host = mount(<Avatar name="Daniel Delgado" size="sm" presence="online" />);
  const raiz = host.firstElementChild as HTMLElement;
  expect(raiz.style.width).toBe('32px');
  expect(raiz.style.height).toBe('32px');
  const ini = host.querySelector('[data-iniciales]') as HTMLElement;
  expect(ini.style.fontSize).toBe('13px');
  const punto = host.querySelector('[data-presencia]') as HTMLElement;
  expect(punto.style.width).toBe('11px');
  expect(punto.style.height).toBe('11px');
  render(null, host);
});

// Paridad con Fyne (`ui/avatar.go`): en squircle, una sola inicial al 0,44 del lado;
// en círculo, dos al 0,4. Con `squircle="mobile"` la forma la decide el CSS (el teléfono
// y Marco), así que las iniciales y su tamaño también: las dos van en atributos y en
// variables, y las variantes eligen. VISTO EN ROJO (2026-12-20): con la forma por CSS, el
// squircle del teléfono seguía con dos iniciales al 0,4.
test('con squircle="mobile" la inicial sola y su tamaño van con la forma', () => {
  const host = mount(<Avatar name="Daniel Delgado" size="sm" squircle="mobile" />);
  const ini = host.querySelector('[data-iniciales]') as HTMLElement;
  expect(ini.getAttribute('data-iniciales')).toBe('DD');
  expect(ini.getAttribute('data-inicial')).toBe('D');
  const clases = ini.className.split(/\s+/);
  expect(clases).toContain('before:content-[attr(data-iniciales)]');
  expect(clases).toContain('marco:before:content-[attr(data-inicial)]');
  expect(clases).toContain('max-md:before:content-[attr(data-inicial)]');
  expect(ini.style.fontSize).toBe('');
  expect(ini.style.getPropertyValue('--avatar-iniciales')).toBe('13px');
  expect(ini.style.getPropertyValue('--avatar-inicial')).toBe('14px');
  expect(clases).toContain('marco:text-[length:var(--avatar-inicial)]');
  expect(clases).toContain('max-md:text-[length:var(--avatar-inicial)]');
  render(null, host);
});
