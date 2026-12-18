/**
 * Un listado que no se puede hacer por algo que pasa y acaba —una fusión de la
 * organización, mientras el Drive de la bóveda no deja abrirse en un dispositivo
 * nuevo— no es un fallo: el selector dice lo que pasa sin tono de error y deja
 * «Reintentar» para cuando acabe. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeAll, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';

let registradoAqui = false;
beforeAll(() => {
  if (typeof document === 'undefined') {
    GlobalRegistrator.register();
    registradoAqui = true;
  }
});
afterAll(async () => {
  if (registradoAqui) await GlobalRegistrator.unregister();
});
afterEach(() => {
  document.body.innerHTML = '';
});

const textos = {
  pickTitle: 'Elegir',
  cancel: 'Cancelar',
  path: 'Ruta',
  myDrive: 'Mi Drive',
  loading: 'Cargando',
  loadMore: 'Más',
  emptyFolder: 'Vacía',
  loadFailed: 'No se pudo cargar',
  retry: 'Reintentar',
  sessionExpired: 'Sesión caducada',
  sessionExpiredHelp: 'Vuelve a entrar',
  signInAgain: 'Entrar',
  checkConnection: 'Revisa la conexión',
};

async function montar(listar: (ruta: string) => Promise<{ items: [] }>): Promise<HTMLElement> {
  const { ToastProvider } = await import('@sytue/ui');
  const { SelectorDeFicheros } = await import('./SelectorDeFicheros.js');
  const host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () => {
    render(
      <ToastProvider>
        <SelectorDeFicheros
          onClose={() => undefined}
          onPick={() => undefined}
          textos={textos}
          locale="es"
          listar={listar}
        />
      </ToastProvider>,
      host,
    );
  });
  for (let i = 0; i < 5; i++) await act(async () => {});
  return host;
}

// Lo que se anuncia como alerta (la región viva de los avisos está siempre, vacía).
const alertas = (): string[] =>
  [...document.querySelectorAll('[role="alert"]')].map((x) => x.textContent ?? '').filter(Boolean);

// VISTO EN ROJO (2026-12-14), sobre el selector anterior: «Expected to not contain:
// "No se pudo cargar"»; en pantalla, «No se pudo cargarSe está fusionando la
// organización.Reintentar».
test('un listado que espera a una fusión se dice sin tono de error, con «Reintentar»', async () => {
  let veces = 0;
  await montar(() => {
    veces++;
    return veces === 1
      ? Promise.reject(
          Object.assign(new Error('drive'), {
            description: 'Se está fusionando la organización.',
            aviso: true,
          }),
        )
      : Promise.resolve({ items: [] });
  });
  expect(document.body.textContent).toContain('Se está fusionando la organización.');
  expect(document.body.textContent).not.toContain('No se pudo cargar');
  expect(alertas()).toEqual([]);
  const reintentar = [...document.querySelectorAll('button')].find(
    (b) => b.textContent?.trim() === 'Reintentar',
  );
  expect(reintentar).toBeDefined();
  await act(async () => reintentar?.click());
  for (let i = 0; i < 5; i++) await act(async () => {});
  expect(veces).toBe(2);
  expect(document.body.textContent).toContain('Vacía');
});

// VISTO EN ROJO (2026-12-14), tomando por aviso cualquier fallo con `description`
// (sin mirar `aviso`): «Expected to contain: "No se pudo cargar"», y en pantalla
// «ElegirMi DriveAlgo raroReintentarCancelar».
test('un fallo de verdad sigue siendo un fallo', async () => {
  await montar(() =>
    Promise.reject(Object.assign(new Error('drive'), { description: 'Algo raro' })),
  );
  expect(document.body.textContent).toContain('No se pudo cargar');
  expect(alertas()).toEqual(['No se pudo cargarAlgo raroReintentar']);
});
