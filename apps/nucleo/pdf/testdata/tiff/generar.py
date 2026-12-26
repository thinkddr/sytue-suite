# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Daniel Delgado Ramos
#
# Genera los TIFF de prueba de «imágenes a PDF» (pdftools_test.go). Ver NOTICE.
import sys, os, struct
from PIL import Image
out = sys.argv[1]

# Un fax G4 de 16×8: la mitad izquierda negra y la derecha blanca. Pillow lo
# escribe con /PhotometricInterpretation 1 (BlackIsZero).
fax = Image.new('1', (16, 8), 1)
for y in range(8):
    for x in range(8):
        fax.putpixel((x, y), 0)
f = os.path.join(out, 'fax-g4-negro-es-cero.tiff')
fax.save(f, compression='group4')

# El mismo fichero con la etiqueta cambiada a 0 (WhiteIsZero): los mismos datos
# se leen al revés, la mitad izquierda blanca.
b = bytearray(open(f, 'rb').read())
assert b[:2] == b'II'
off = struct.unpack('<I', b[4:8])[0]
for i in range(struct.unpack('<H', b[off:off + 2])[0]):
    e = off + 2 + 12 * i
    if struct.unpack('<H', b[e:e + 2])[0] == 262:
        b[e + 8:e + 10] = struct.pack('<H', 0)
open(os.path.join(out, 'fax-g4-blanco-es-cero.tiff'), 'wb').write(bytes(b))

# Tres hojas de tamaños distintos, en LZW: roja de 8×4, azul de 6×6 y gris de 4×4.
hojas = [Image.new('RGB', (8, 4), (200, 30, 30)), Image.new('RGB', (6, 6), (30, 50, 210)),
         Image.new('L', (4, 4), 128)]
hojas[0].save(os.path.join(out, 'tres-hojas.tiff'), save_all=True,
              append_images=hojas[1:], compression='tiff_lzw')
for n in sorted(os.listdir(out)):
    if n.endswith('.tiff'):
        print(n, os.path.getsize(os.path.join(out, n)))
