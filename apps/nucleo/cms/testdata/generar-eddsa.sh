#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Cómo se hicieron los eddsa-* de esta carpeta (OpenSSL 3.0 y pyHanko 0.38). OpenSSL
# 3.0 no firma CMS con EdDSA, así que las firmas son de pyHanko. Las claves privadas
# no se guardan: rehacerlo cambia los ficheros, no lo que prueban.
#
#   ./generar-eddsa.sh <carpeta de trabajo> <python con pyhanko>
#
# Y luego copiar aquí eddsa-*.
set -euo pipefail
cd "$1"
PY="$2"
cat >ext.cnf <<'FIN'
[hoja]
basicConstraints = critical,CA:FALSE
keyUsage = critical,digitalSignature,nonRepudiation
subjectKeyIdentifier = hash
authorityKeyIdentifier = keyid
FIN

# La autoridad, en Ed25519, emite un firmante en cada curva.
openssl genpkey -algorithm ed25519 -out ca.key
openssl req -new -x509 -key ca.key -days 10950 \
  -subj "/C=DE/O=Sytue pruebas/CN=Autoridad EdDSA de prueba" \
  -addext "basicConstraints=critical,CA:TRUE" -addext "keyUsage=critical,keyCertSign,cRLSign" \
  -out eddsa-autoridad.crt
for a in ed25519 ed448; do
  openssl genpkey -algorithm "$a" -out "$a.key"
  openssl req -new -key "$a.key" -subj "/C=DE/O=Sytue pruebas/CN=Firmante $a" -out "$a.csr"
  openssl x509 -req -in "$a.csr" -CA eddsa-autoridad.crt -CAkey ca.key -set_serial "0x1$(openssl rand -hex 7)" \
    -days 10900 -extfile ext.cnf -extensions hoja -out "eddsa-firmante-$a.crt"
done
printf 'Contenido firmado con EdDSA.\n' >eddsa-contenido.txt

# Con cada uno, una firma CMS separada (RFC 8419: SHA-512 con Ed25519 y SHAKE256 de
# 512 bits con Ed448) y un PDF PAdES sobre una página mínima.
"$PY" -I - <<'FIN'
import asyncio

objs = [
    b"<< /Type /Catalog /Pages 2 0 R >>",
    b"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
    b"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>",
    None,
    b"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
]
texto = b"BT /F1 18 Tf 72 760 Td (Firmado con EdDSA) Tj ET"
objs[3] = b"<< /Length %d >>\nstream\n" % len(texto) + texto + b"\nendstream"
out = bytearray(b"%PDF-1.7\n%\xe2\xe3\xcf\xd3\n")
offs = []
for i, o in enumerate(objs, 1):
    offs.append(len(out))
    out += b"%d 0 obj\n" % i + o + b"\nendobj\n"
x = len(out)
out += b"xref\n0 %d\n0000000000 65535 f \n" % (len(objs) + 1)
for o in offs:
    out += b"%010d 00000 n \n" % o
out += b"trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n" % (len(objs) + 1, x)
open("base.pdf", "wb").write(out)

from pyhanko.pdf_utils.incremental_writer import IncrementalPdfFileWriter
from pyhanko.sign import fields, signers

for a, resumen in (("ed25519", "sha512"), ("ed448", "shake256")):
    firmante = signers.SimpleSigner.load(a + ".key", "eddsa-firmante-" + a + ".crt", ca_chain_files=("eddsa-autoridad.crt",))
    meta = signers.PdfSignatureMetadata(
        field_name="Firma1", subfilter=fields.SigSeedSubFilter.PADES, reason="Prueba EdDSA"
    )
    with open("base.pdf", "rb") as f, open("eddsa-" + a + ".pdf", "wb") as o:
        signers.sign_pdf(IncrementalPdfFileWriter(f), meta, signer=firmante, output=o)
    datos = open("eddsa-contenido.txt", "rb").read()
    ci = asyncio.run(firmante.async_sign_general_data(datos, resumen, detached=True))
    open("eddsa-" + a + ".p7s", "wb").write(ci.dump())
FIN
