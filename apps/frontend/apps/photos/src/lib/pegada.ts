/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo se llama una imagen pegada. Una captura llega del portapapeles como «image.png» en
 * todos los navegadores: con ese nombre, la décima no se distingue de la primera. La que
 * trae nombre propio (un fichero copiado) lo conserva.
 */
const dos = (n: number) => String(n).padStart(2, '0');

export function nombreDePegada(
  f: { name: string; type: string },
  ahora: Date,
  rotulo: (fecha: string) => string,
): string {
  if (f.name !== '' && !/^image\.\w+$/i.test(f.name)) return f.name;
  const extension = /\.(\w+)$/.exec(f.name)?.[1] ?? f.type.replace(/^image\//, '').split('+')[0];
  // Hora local y con puntos: los dos puntos no valen en un nombre de fichero de Windows.
  const dia = [ahora.getFullYear(), dos(ahora.getMonth() + 1), dos(ahora.getDate())].join('-');
  const hora = [ahora.getHours(), ahora.getMinutes(), ahora.getSeconds()].map(dos).join('.');
  return `${rotulo(`${dia} ${hora}`)}.${extension}`;
}
