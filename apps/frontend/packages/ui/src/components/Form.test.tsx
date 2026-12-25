/**
 * Tests de los controles de formulario. Cubren la talla del `Input` y, sobre todo, el
 * empate de utilidades que la hizo posible: dos clases de tamaño de letra en el mismo
 * elemento no se resuelven por el orden en que se escriben, sino por el orden en la hoja
 * generada. Por eso cada talla declara el suyo y la base ya no trae ninguno.
 * Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { render } from 'preact';
import { I18nProvider } from '@sytue/i18n/preact';
import { Input, Textarea, Select, FieldGroup, Checkbox, Radio, Switch } from './Form.js';

// Idempotente: otro fichero de test puede haber registrado ya happy-dom.
if (typeof document === 'undefined') GlobalRegistrator.register();

function montar(ui: preact.JSX.Element): HTMLElement {
  const host = document.createElement('div');
  document.body.appendChild(host);
  render(ui, host);
  return host;
}

test('sin talla, el Input es el control de formulario de siempre (h-9)', () => {
  const host = montar(<Input />);
  const cls = host.querySelector('input')!.className;
  expect(cls).toContain('h-9');
  expect(cls).toContain('text-base');
  render(null, host);
});

test('`sm` es el control de cromo denso: 24 px y letra pequeña', () => {
  const host = montar(<Input size="sm" />);
  const cls = host.querySelector('input')!.className;
  // `min-h-[24px]` y no solo `h-6`: `h-6` son 1,5 rem, y con 1 rem en 14 px eran 21.
  expect(cls).toContain('min-h-[24px]');
  expect(cls).toContain('text-xs');
  // Y NO arrastra el tamaño del control grande: dos utilidades de tamaño de letra en el
  // mismo elemento son un empate que Tailwind resuelve por la hoja, no por la cadena.
  expect(cls).not.toContain('text-base');
  render(null, host);
});

test('el icono se recoloca con la talla, o se sale del control', () => {
  const grande = montar(<Input leadingIcon={<svg />} />);
  expect(grande.querySelector('span')!.className).toContain('left-3');
  expect(grande.querySelector('input')!.className).toContain('pl-9');
  render(null, grande);

  const chico = montar(<Input size="sm" leadingIcon={<svg />} />);
  expect(chico.querySelector('span')!.className).toContain('left-1.5');
  expect(chico.querySelector('input')!.className).toContain('pl-7');
  render(null, chico);
});

test('el buscador de Marco lleva la esquina de campo y no se come el hover ni el error', () => {
  const clases = (el: Element) => el.className.split(/\s+/);
  const host = montar(<Input type="search" leadingIcon={<svg />} />);
  const cls = clases(host.querySelector('input')!);
  expect(cls).toContain('marco:bg-surface-raised');
  // Ni píldora (docs/design.md §4.3: esquina de control desde el 2026-12-20) ni el
  // relleno y la lupa corridos que la acompañaban.
  expect(cls.some((c) => /rounded-(full|pill)/.test(c))).toBe(false);
  expect(cls).toContain('rounded-md');
  expect(cls.some((c) => c.startsWith('marco:pl-'))).toBe(false);
  expect(host.querySelector('span')!.className).toContain('left-3');
  expect(host.querySelector('span')!.className).not.toContain('marco:left');
  // Carril conserva su campo: nada suelto en el teléfono.
  expect(cls.some((c) => c.startsWith('max-md:'))).toBe(false);
  // `marco:` pesa más que `hover:`: el borde suave lleva su propio `:hover`.
  expect(cls).toContain('marco:border-border-subtle');
  expect(cls).toContain('marco:hover:border-text-subtle');
  render(null, host);

  const mal = montar(<Input type="search" invalid />);
  const malCls = clases(mal.querySelector('input')!);
  expect(malCls).toContain('border-danger');
  expect(malCls).not.toContain('marco:border-border-subtle');
  render(null, mal);
});

test('Textarea y Select conservan su tamaño de letra tras sacarlo de la base', () => {
  const ta = montar(<Textarea />);
  expect(ta.querySelector('textarea')!.className).toContain('text-base');
  render(null, ta);

  const sel = montar(
    <Select>
      <option>a</option>
    </Select>,
  );
  expect(sel.querySelector('select')!.className).toContain('text-base');
  render(null, sel);
});

test('`invalid` se anuncia, no solo se pinta', () => {
  const host = montar(<Input invalid />);
  expect(host.querySelector('input')!.getAttribute('aria-invalid')).toBe('true');
  render(null, host);
});

test('el aviso de campo obligatorio habla el idioma de la pagina', () => {
  // Estaba en duro en castellano, asi que un usuario en aleman oia «(obligatorio)».
  // Es la unica pista de que el campo es obligatorio para quien no ve el asterisco.
  const de = montar(
    <I18nProvider locale="de">
      <FieldGroup label="Name" htmlFor="n" required>
        <Input id="n" />
      </FieldGroup>
    </I18nProvider>,
  );
  const oculto = de.querySelector('.sr-only')!.textContent!;
  expect(oculto).toContain('erforderlich');
  expect(oculto).not.toContain('obligatorio');
  render(null, de);

  // Y sin `required` no se anuncia nada, que si no todo campo pareceria obligatorio.
  const suelto = montar(
    <I18nProvider locale="de">
      <FieldGroup label="Name" htmlFor="n2">
        <Input id="n2" />
      </FieldGroup>
    </I18nProvider>,
  );
  expect(suelto.querySelector('.sr-only')).toBeNull();
  render(null, suelto);
});

test('`Select` `sm` también mide 24 px de verdad', () => {
  const host = montar(
    <Select size="sm">
      <option>a</option>
    </Select>,
  );
  expect(host.querySelector('select')!.className).toContain('min-h-[24px]');
  render(null, host);
});

test('el aro de la casilla y el radio lo lleva un envoltorio con su forma', () => {
  // Chromium deja a 0 el `border-radius` de un `<input>` casilla o radio nativo: con el
  // aro en el `<input>` salía un cuadrado de 18 alrededor del círculo. Lo lleva el
  // `<span>`, redondeado como lo pinta Chromium: 2px la casilla, un círculo el radio.
  for (const [Control, esquina] of [
    [Checkbox, 'rounded-[2px]'],
    [Radio, 'rounded-full'],
  ] as const) {
    const host = montar(<Control label="Etiqueta" />);
    const input = host.querySelector('input')!;
    const envoltorio = input.parentElement!;
    expect(envoltorio.tagName).toBe('SPAN');
    expect(envoltorio.className).toContain('sytue-focus-ring-choice');
    expect(envoltorio.className).toContain(esquina);
    expect(input.className).not.toContain('sytue-focus-ring');
    render(null, host);
  }
});

test('con el dedo, campos, selectores, casillas e interruptores miden 44 como un botón', () => {
  // Las clases responsivas se resuelven por CSS (medido con Playwright en 390×844 táctil:
  // de 36 y 22 a 44); este test fija el contrato. `sm` también lo lleva: conserva la letra
  // y el relleno, no el alto.
  const SUELO = 'pointer-coarse:min-h-[max(44px,2.75rem)]';
  const host = montar(
    <>
      <Input id="a" />
      <Input id="b" leadingIcon={<span />} />
      <Select id="c">
        <option>Uno</option>
      </Select>
      <Checkbox label="Todo el día" />
      <Radio label="Solo este" name="r" />
      <Switch label="Avisarme" />
      <Input id="d" size="sm" />
      <Input id="e" size="sm" leadingIcon={<span />} />
      <Select id="f" size="sm">
        <option>Uno</option>
      </Select>
    </>,
  );
  for (const sel of ['#a', '#b', '#c', '#d', '#e', '#f'])
    expect(host.querySelector(sel)!.className).toContain(SUELO);
  for (const l of host.querySelectorAll('label')) expect(l.className).toContain(SUELO);
  render(null, host);
});

test('en modales estrechos las etiquetas largas envuelven sin aplastar casillas ni interruptores', () => {
  const host = montar(
    <>
      <Checkbox id="chk" label="Recordar esta preferencia en todos los dispositivos conectados" />
      <Radio id="rad" label="Aplicar también a todas las repeticiones futuras de la serie" />
      <Switch id="sw" label="Enviar confirmación cifrada a los asistentes externos" />
    </>,
  );
  for (const l of host.querySelectorAll('label')) {
    expect(l.className).toContain('max-w-full');
    expect(l.lastElementChild?.className).toContain('break-words');
    expect(l.firstElementChild?.className).toContain('shrink-0');
  }
  render(null, host);
  host.remove();
});

test('el control va con la PRIMERA línea de su etiqueta, y el conjunto centrado en su alto', () => {
  // Con `items-center`, una etiqueta de tres líneas dejaba la casilla flotando frente a la
  // segunda. happy-dom no maqueta: se fija de qué depende (medido a 375 px en el banco de
  // estrés; con una línea no se mueve nada, comparada la geometría del muestrario entero).
  const clases = (el: Element | null | undefined): string[] => (el?.className ?? '').split(/\s+/);
  const host = montar(
    <>
      <Checkbox id="chk" label="Acepto las condiciones" />
      <Radio id="rad" label="Solo este" name="r" />
      <Switch id="sw" label="Avisarme" />
    </>,
  );
  const [casilla, radio, conmutador] = [...host.querySelectorAll('label')];
  for (const l of [casilla, radio, conmutador]) {
    // Rejilla y no flex: `content-center` centra la única fila en el suelo de 44 del
    // dedo, y `items-start` deja el control arriba, con su margen de medio renglón.
    for (const c of ['inline-grid', 'grid-cols-[auto_minmax(0,1fr)]', 'content-center']) {
      expect(clases(l)).toContain(c);
    }
    expect(clases(l)).toContain('items-start');
    expect(clases(l)).not.toContain('items-center');
    expect(clases(l)).not.toContain('inline-flex');
  }
  // El margen va en `lh`: vale con el cuerpo que ponga quien lo usa (`class="text-xs"`).
  // Control de 1rem (casilla, radio) y de 1.25rem (el carril); cuando el control es más
  // alto que el renglón, quien baja es el texto.
  for (const l of [casilla, radio]) {
    expect(clases(l?.firstElementChild)).toContain('mt-[max(0px,calc((1lh-1rem)/2))]');
    expect(clases(l?.lastElementChild)).toContain('mt-[max(0px,calc((1rem-1lh)/2))]');
  }
  expect(clases(conmutador?.firstElementChild)).toContain('mt-[max(0px,calc((1lh-1.25rem)/2))]');
  expect(clases(conmutador?.lastElementChild)).toContain('mt-[max(0px,calc((1.25rem-1lh)/2))]');
  render(null, host);
  host.remove();
});

test('el icono de un error de campo va con su primera línea', () => {
  const host = montar(
    <I18nProvider locale="es">
      <FieldGroup label="Correo" htmlFor="c" error="Falta la arroba y el dominio del correo">
        <Input id="c" invalid />
      </FieldGroup>
    </I18nProvider>,
  );
  const error = host.querySelector('[role="alert"]')!;
  expect(error.className.split(/\s+/)).toContain('items-start');
  expect(error.className.split(/\s+/)).not.toContain('items-center');
  expect(error.querySelector('svg')?.getAttribute('class') ?? '').toContain(
    'mt-[calc((1lh-14px)/2)]',
  );
  render(null, host);
  host.remove();
});

// ---- El ancho que trae quien llama ----
//
// happy-dom no lee la hoja, así que se fija la CADENA: `w-full` no acompaña a un ancho
// propio (en la hoja compilada va detrás de `w-52` y le ganaba: medido en un navegador,
// un `<Input class="w-52">` medía 1256 px a 1280; después, 208).

const trozos = (el: Element | null | undefined): string[] => (el?.className ?? '').split(/\s+/);

test('un campo sin ancho propio ocupa todo el de su caja', () => {
  const host = montar(
    <div>
      <Input />
      <Textarea />
      <Input class="font-mono" />
      <Input class="sm:w-64" />
    </div>,
  );
  for (const c of host.querySelectorAll('input, textarea')) {
    expect(trozos(c)).toContain('w-full');
  }
  render(null, host);
  host.remove();
});

test('el ancho propio de un campo a secas le quita el `w-full`', () => {
  const host = montar(
    <div>
      <Input class="w-52" />
      <Textarea class="w-64" />
      <Input class="w-48 max-md:w-full" />
    </div>,
  );
  const [campo, area, movil] = [...host.querySelectorAll('input, textarea')];
  expect(trozos(campo)).toContain('w-52');
  expect(trozos(campo)).not.toContain('w-full');
  expect(trozos(area)).not.toContain('w-full');
  // La variante se queda: en el teléfono el campo vuelve a ocupar la fila.
  expect(trozos(movil)).not.toContain('w-full');
  expect(trozos(movil)).toContain('max-md:w-full');
  render(null, host);
  host.remove();
});

test('con envoltorio, el ancho y el reparto son del envoltorio y el control lo llena', () => {
  const host = montar(
    <div>
      <Select class="w-40 font-mono">
        <option>a</option>
      </Select>
      <Input class="mt-2 min-w-0 flex-1 uppercase" leadingIcon={<svg />} />
      <Select class="shrink-0 max-md:w-full">
        <option>a</option>
      </Select>
    </div>,
  );
  const [lista, conIcono, otra] = [...host.firstElementChild!.children];
  // El `<select>`: su envoltorio mide 10rem y el chevron cuelga de él.
  expect(lista?.className).toBe('relative w-40');
  expect(trozos(lista?.querySelector('select'))).toContain('w-full');
  expect(trozos(lista?.querySelector('select'))).not.toContain('w-40');
  // Lo que es del control —la letra— se queda en el control.
  expect(trozos(lista?.querySelector('select'))).toContain('font-mono');
  // El `<input>` con icono: quien reparte en la fila es el `<div>`, no el campo.
  expect(conIcono?.className).toBe('relative min-w-0 mt-2 min-w-0 flex-1');
  expect(trozos(conIcono?.querySelector('input'))).toContain('w-full');
  expect(trozos(conIcono?.querySelector('input'))).toContain('uppercase');
  expect(trozos(conIcono?.querySelector('input'))).not.toContain('flex-1');
  // Con variante también: es de la caja.
  expect(otra?.className).toBe('relative shrink-0 max-md:w-full');
  render(null, host);
  host.remove();
});

test('sin clase, `Select` e `Input` con icono quedan como estaban', () => {
  const host = montar(
    <div>
      <Select>
        <option>a</option>
      </Select>
      <Input leadingIcon={<svg />} />
    </div>,
  );
  const [lista, conIcono] = [...host.firstElementChild!.children];
  expect(lista?.className).toBe('relative');
  expect(conIcono?.className).toBe('relative min-w-0');
  render(null, host);
  host.remove();
});
