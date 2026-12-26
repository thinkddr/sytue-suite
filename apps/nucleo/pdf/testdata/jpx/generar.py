# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Daniel Delgado Ramos
#
# Genera los JPEG 2000 de prueba del decodificador (patrón determinista).
# Requiere glymur con libopenjp2 y Pillow; ver NOTICE.
import sys, os, numpy as np, glymur
from PIL import Image
out = sys.argv[1]
def patron(w, h, n, prof=8):
    y, x = np.mgrid[0:h, 0:w]
    capas = []
    for c in range(n):
        v = (x*7 + y*13 + c*50 + ((x*y) % 17)*5 + ((x ^ y) & 31))
        capas.append(v & ((1 << prof) - 1) if prof == 8 else (v * 37 + c) & ((1 << prof) - 1))
    a = np.stack(capas, axis=-1) if n > 1 else capas[0]
    return a.astype(np.uint8 if prof <= 8 else np.uint16)
def g(nombre, w, h, n, prof=8, **kw):
    f = os.path.join(out, nombre)
    if os.path.exists(f): os.remove(f)
    glymur.Jp2k(f, data=patron(w, h, n, prof), **kw)
    print(nombre, os.path.getsize(f))
g('teselas-lrcp.j2k', 37, 29, 3, tilesize=(16, 16), numres=3, cratios=[8, 1], prog='LRCP')
for p in ['RLCP', 'RPCL', 'PCRL', 'CPRL']:
    g(f'precintos-{p.lower()}.j2k', 45, 33, 3, numres=4, cbsize=(8, 8),
      psizes=[(16, 16), (16, 16), (8, 8), (8, 8)], cratios=[6, 1], prog=p)
g('estilos-bypass.j2k', 33, 27, 1, numres=3, cbsize=(16, 16), modesw=1)
g('estilos-todos.j2k', 33, 27, 1, numres=3, cbsize=(16, 16), modesw=63, cratios=[5, 1])
# SEGMARK sin TERMALL: los cuatro símbolos van dentro del mismo segmento.
g('estilos-segmentacion.j2k', 33, 27, 1, numres=3, cbsize=(16, 16), modesw=40, cratios=[5, 1])
g('sop-eph.j2k', 33, 27, 3, numres=3, sop=True, eph=True, cratios=[4, 1])
g('submuestreo.j2k', 19, 13, 1, numres=2, subsam=(2, 2))
g('irreversible.j2k', 41, 31, 3, numres=4, irreversible=True, cratios=[3])
g('gris16.j2k', 23, 17, 1, prof=16, numres=3)
g('rgba.j2k', 21, 15, 4, numres=2)
# Imagen desplazada en la rejilla y tiles con origen propio: solo Pillow lo expone.
im = Image.fromarray(patron(37, 29, 3))
f = os.path.join(out, 'desplazada.j2k')
im.save(f, 'JPEG2000', no_jp2=True, offset=(3, 5), tile_offset=(1, 2), tile_size=(16, 16),
        num_resolutions=3, irreversible=False)
print('desplazada.j2k', os.path.getsize(f))
