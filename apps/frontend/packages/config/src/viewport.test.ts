import { expect, test } from 'bun:test';
import { leerFuentes } from './guardianes.js';
import { APP_VIEWPORT } from './viewport.js';

test('las apps de la suite usan el contrato común de viewport, sin extenderlo al sitio público', async () => {
  expect(APP_VIEWPORT).toContain('viewport-fit=cover');
  expect(APP_VIEWPORT).toContain('interactive-widget=resizes-content');
  expect(APP_VIEWPORT).not.toContain('user-scalable=no');
  // Con el recorrido a cero, este test seguía en verde (medido el 2026-11-25, ver
  // `guardianes.ts`): de 15 layouts de app, que salgan 8 como poco.
  const layouts = await leerFuentes({
    glob: 'apps/*/src/layouts/*.astro',
    cwd: new URL('../../../', import.meta.url),
    minimo: 8,
    filtro: (ruta) => !ruta.includes('/www/'),
  });
  for (const [ruta, fuente] of layouts) {
    if (!fuente.includes('name="viewport"')) continue;
    expect(fuente, ruta).toContain('content={APP_VIEWPORT}');
  }
  const office = await Bun.file(
    new URL('../../office/src/layouts/AppLayout.astro', import.meta.url),
  ).text();
  expect(office).toContain('content={APP_VIEWPORT}');
});

test('Hub y Office reservan las zonas seguras en su landmark principal', async () => {
  for (const ruta of [
    '../../office/src/components/Shell.tsx',
    '../../../apps/portal/src/components/Shell.tsx',
  ]) {
    const shell = await Bun.file(new URL(ruta, import.meta.url)).text();
    expect(shell, ruta).toMatch(/<main\b[^>]*class="[^"]*sytue-safe-workspace/);
  }
});

test('los editores Office dejan el inset inferior al main que los contiene', async () => {
  const office = new URL('../../office/src/', import.meta.url);
  const shell = await Bun.file(new URL('components/Shell.tsx', office)).text();
  expect(shell).toContain('sytue-safe-workspace');
  for (const ruta of ['vistas/Edicion.astro', 'vistas/Pdf.astro']) {
    const fuente = await Bun.file(new URL(ruta, office)).text();
    const alturas = [...fuente.matchAll(/h-\[calc\((100dvh[^\]]+)\)\]/g)];
    expect(alturas.length, ruta).toBeGreaterThan(0);
    for (const [, altura] of alturas) {
      // Sin esta resta, el editor acaba bajo el indicador de inicio del teléfono.
      expect(altura, ruta).toBe('100dvh-var(--spacing-topbar)-var(--sytue-safe-bottom,0px)');
    }
    expect(fuente, ruta).not.toMatch(/sytue-safe-(?:workspace|fullscreen)/);
    if (ruta.includes('Edicion')) expect(fuente).toContain('min-h-[32rem]');
  }
});
