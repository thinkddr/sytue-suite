# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Daniel Delgado Ramos
#
# Genera el JPEG CMYK de prueba de «imágenes a PDF» (pdftools_test.go): tres
# franjas de color, guardadas en CMYK por Pillow, que escribe la marca APP14 de
# Adobe y las tintas invertidas, como Photoshop. Ver NOTICE.
import sys, os
from PIL import Image, ImageDraw
out = sys.argv[1]
im = Image.new('RGB', (24, 8), 'white')
d = ImageDraw.Draw(im)
d.rectangle([0, 0, 7, 7], fill=(200, 30, 30))
d.rectangle([8, 0, 15, 7], fill=(30, 160, 60))
d.rectangle([16, 0, 23, 7], fill=(20, 40, 200))
f = os.path.join(out, 'cmyk-adobe.jpg')
im.convert('CMYK').save(f, quality=95)
print('cmyk-adobe.jpg', os.path.getsize(f))
