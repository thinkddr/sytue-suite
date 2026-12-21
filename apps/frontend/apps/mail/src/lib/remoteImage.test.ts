/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { describe, expect, test } from 'bun:test';
import {
  descargarImagenRemota,
  esIpPrivadaOReservada,
  neutralizarProxyEnCuerpo,
  reescribirImagenesRemotas,
  validarUrlImagenRemota,
} from './remoteImage.js';

describe('esIpPrivadaOReservada y validarUrlImagenRemota (anti-SSRF)', () => {
  test('bloquea loopback, privadas RFC1918, metadata cloud, CGNAT e IPv6 locales/mapeadas', () => {
    for (const ip of [
      '127.0.0.1',
      '10.0.0.5',
      '172.16.0.1',
      '172.31.255.254',
      '192.168.1.1',
      '169.254.169.254',
      '100.64.0.1',
      '0.0.0.0',
      '::1',
      '::',
      'fe80::1',
      'fc00::1',
      'fd12:3456::1',
      '::ffff:127.0.0.1',
      '::ffff:169.254.169.254',
      '::ffff:7f00:0001',
    ]) {
      expect(esIpPrivadaOReservada(ip), `debería bloquear ${ip}`).toBe(true);
    }
    expect(esIpPrivadaOReservada('93.184.216.34')).toBe(false);
    expect(esIpPrivadaOReservada('2606:2800:220:1:248:1893:25c8:1946')).toBe(false);
  });

  test('rechaza esquemas no https, puertos distintos de 443 y dominios que resuelven a IP privada', async () => {
    await expect(
      validarUrlImagenRemota('http://cdn.ejemplo.com/a.png', async () => ['93.184.216.34']),
    ).rejects.toThrow('https_required');
    await expect(
      validarUrlImagenRemota('https://cdn.ejemplo.com:8443/a.png', async () => ['93.184.216.34']),
    ).rejects.toThrow('port_not_allowed');
    await expect(
      validarUrlImagenRemota('https://interno.svc.cluster.local/a.png', async () => [
        '93.184.216.34',
      ]),
    ).rejects.toThrow('ssrf_blocked');
    await expect(
      validarUrlImagenRemota('https://rebind.ejemplo.com/a.png', async () => [
        '93.184.216.34',
        '169.254.169.254',
      ]),
    ).rejects.toThrow('ssrf_blocked');
  });
});

describe('descargarImagenRemota', () => {
  const dnsPublico = async () => ['93.184.216.34'] as const;

  test('sirve una imagen rasterizada dentro del tope y rechaza SVG, HTML o exceso de tamaño', async () => {
    const png = new Uint8Array([0x89, 0x50, 0x4e, 0x47]);
    const okRes = await descargarImagenRemota('https://cdn.ejemplo.com/logo.png', {
      resolverDns: dnsPublico,
      fetchImpl: (async () =>
        new Response(png, {
          status: 200,
          headers: { 'content-type': 'image/png; charset=binary' },
        })) as unknown as typeof fetch,
    });
    expect(okRes).toEqual({ ok: true, bytes: png, contentType: 'image/png' });

    const svgRes = await descargarImagenRemota('https://cdn.ejemplo.com/xss.svg', {
      resolverDns: dnsPublico,
      fetchImpl: (async () =>
        new Response('<svg onload="alert(1)"/>', {
          status: 200,
          headers: { 'content-type': 'image/svg+xml' },
        })) as unknown as typeof fetch,
    });
    expect(svgRes).toEqual({ ok: false, status: 415, error: 'unsupported_media_type' });

    const grandeRes = await descargarImagenRemota('https://cdn.ejemplo.com/huge.png', {
      resolverDns: dnsPublico,
      topeBytes: 8,
      fetchImpl: (async () =>
        new Response(new Uint8Array(16), {
          status: 200,
          headers: { 'content-type': 'image/png' },
        })) as unknown as typeof fetch,
    });
    expect(grandeRes).toEqual({ ok: false, status: 413, error: 'image_too_large' });
  });

  test('acepta image/jpg y olfatea octet-stream raster, rechazando SVG', async () => {
    const jpeg = new Uint8Array([0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10]);
    const jpgRes = await descargarImagenRemota('https://cdn.ejemplo.com/foto.jpg', {
      resolverDns: dnsPublico,
      fetchImpl: (async () =>
        new Response(jpeg, {
          status: 200,
          headers: { 'content-type': 'image/jpg' },
        })) as unknown as typeof fetch,
    });
    expect(jpgRes).toEqual({ ok: true, bytes: jpeg, contentType: 'image/jpeg' });

    const png = new Uint8Array([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00]);
    const octetRes = await descargarImagenRemota('https://cdn.ejemplo.com/pixel', {
      resolverDns: dnsPublico,
      fetchImpl: (async () =>
        new Response(png, {
          status: 200,
          headers: { 'content-type': 'application/octet-stream' },
        })) as unknown as typeof fetch,
    });
    expect(octetRes).toEqual({ ok: true, bytes: png, contentType: 'image/png' });

    const svgOctet = await descargarImagenRemota('https://cdn.ejemplo.com/fake', {
      resolverDns: dnsPublico,
      fetchImpl: (async () =>
        new Response('<svg xmlns="http://www.w3.org/2000/svg"></svg>', {
          status: 200,
          headers: { 'content-type': 'application/octet-stream' },
        })) as unknown as typeof fetch,
    });
    expect(svgOctet).toEqual({ ok: false, status: 415, error: 'unsupported_media_type' });
  });

  test('revalida cada salto de redirección contra SSRF', async () => {
    const redirRes = await descargarImagenRemota('https://cdn.ejemplo.com/salto.png', {
      resolverDns: async (host) =>
        host === 'metadata.interno.ejemplo.com' ? ['169.254.169.254'] : ['93.184.216.34'],
      fetchImpl: (async () =>
        new Response(null, {
          status: 302,
          headers: { location: 'https://metadata.interno.ejemplo.com/latest/meta-data/' },
        })) as unknown as typeof fetch,
    });
    expect(redirRes).toEqual({ ok: false, status: 403, error: 'ssrf_blocked' });
  });
});

describe('reescribirImagenesRemotas y neutralizarProxyEnCuerpo', () => {
  test('reescribe src, background, poster, srcset y url() hacia el proxy y neutraliza un proxy preinyectado', () => {
    const crudo =
      '<img src="/mail/api/remote-image?url=https://tracker.evil/1.png">' +
      '<img src="https://cdn.ejemplo.com/a.png?w=600&amp;sig=ok" srcset="http://cdn.ejemplo.com/a-2x.png 2x">' +
      '<img src=https://cdn.ejemplo.com/sincomillas.png>' +
      '<div style="background-image: url(https://cdn.ejemplo.com/bg.webp)"></div>' +
      '<td style="background-image: url(&quot;https://cdn.ejemplo.com/hero.jpg?a=1&amp;b=2&quot;)"></td>';
    const seguro = neutralizarProxyEnCuerpo(crudo);
    expect(seguro).not.toContain('/api/remote-image');

    const reescrito = reescribirImagenesRemotas(
      seguro,
      (u) => `/mail/api/remote-image?url=${encodeURIComponent(u)}`,
    );
    expect(reescrito).toContain(
      'src="/mail/api/remote-image?url=https%3A%2F%2Fcdn.ejemplo.com%2Fa.png%3Fw%3D600%26sig%3Dok"',
    );
    expect(reescrito).toContain(
      'srcset="/mail/api/remote-image?url=https%3A%2F%2Fcdn.ejemplo.com%2Fa-2x.png 2x"',
    );
    expect(reescrito).toContain(
      'src="/mail/api/remote-image?url=https%3A%2F%2Fcdn.ejemplo.com%2Fsincomillas.png"',
    );
    expect(reescrito).toContain(
      'style="background-image: url(/mail/api/remote-image?url=https%3A%2F%2Fcdn.ejemplo.com%2Fbg.webp)"',
    );
    expect(reescrito).toContain(
      'url(&quot;/mail/api/remote-image?url=https%3A%2F%2Fcdn.ejemplo.com%2Fhero.jpg%3Fa%3D1%26b%3D2&quot;)',
    );
  });

  test('reescribe URLs sin esquema (//), atributos minificados y srcset con comas de CDN', () => {
    const crudo =
      '<img alt=""src="//img01.ztat.net/banner.jpg" ' +
      'srcset="https://res.cloudinary.com/demo/image/upload/w_600,q_auto,f_auto/shoe.jpg 1x, ' +
      '//res.cloudinary.com/demo/image/upload/w_1200,q_auto,f_auto/shoe.jpg 2x">' +
      '<div style="background-image:url(//cdn.ejemplo.com/fondo.png)"></div>';
    const reescrito = reescribirImagenesRemotas(
      crudo,
      (u) => `/mail/api/remote-image?url=${encodeURIComponent(u)}`,
    );
    expect(reescrito).toContain(
      'alt=""src="/mail/api/remote-image?url=https%3A%2F%2Fimg01.ztat.net%2Fbanner.jpg"',
    );
    expect(reescrito).toContain(
      'srcset="/mail/api/remote-image?url=https%3A%2F%2Fres.cloudinary.com%2Fdemo%2Fimage%2Fupload%2Fw_600%2Cq_auto%2Cf_auto%2Fshoe.jpg 1x, ' +
        '/mail/api/remote-image?url=https%3A%2F%2Fres.cloudinary.com%2Fdemo%2Fimage%2Fupload%2Fw_1200%2Cq_auto%2Cf_auto%2Fshoe.jpg 2x"',
    );
    expect(reescrito).toContain(
      'background-image:url(/mail/api/remote-image?url=https%3A%2F%2Fcdn.ejemplo.com%2Ffondo.png)',
    );
  });
});
