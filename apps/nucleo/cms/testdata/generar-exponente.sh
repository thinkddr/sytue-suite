#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Cómo se hicieron los exponente-* de esta carpeta (OpenSSL 3.0 y pyHanko 0.38): una
# autoridad corriente emite un certificado RSA-2048 con exponente público 0x875D8FA3,
# el de un certificado cualificado alemán de las pruebas de DSS, que crypto/rsa no
# admite (más de 2³¹ − 1). Con él se firma el mismo contenido en CMS separado —
# PKCS#1 v1.5 con SHA-256 y con SHA-1, y RSASSA-PSS con SHA-256 y sal de 32 bytes—
# y pyHanko firma un PDF con PSS. Las claves privadas no se guardan: rehacerlo
# cambia los ficheros, no lo que prueban.
#
#   ./generar-exponente.sh <carpeta de trabajo> <python con pyhanko>
#
# Y luego copiar aquí exponente-*.
set -euo pipefail
trabajo=$1
python=$2
cd "$trabajo"
printf 'Firmado con un exponente RSA mayor de 2^31.\n' >exponente-contenido.txt

openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out ca.key
openssl req -new -x509 -key ca.key -sha256 -days 10950 \
  -subj "/C=DE/O=Sytue pruebas/CN=Autoridad de exponentes" \
  -addext basicConstraints=critical,CA:TRUE -addext keyUsage=critical,keyCertSign,cRLSign \
  -out exponente-autoridad.crt
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 \
  -pkeyopt rsa_keygen_pubexp:2271055779 -out firmante.key
openssl req -new -key firmante.key -subj "/C=DE/O=Sytue pruebas/CN=Firmante exponente grande" -out firmante.csr
printf 'keyUsage=critical,digitalSignature,nonRepudiation\n' >ext.cnf
openssl x509 -req -in firmante.csr -CA exponente-autoridad.crt -CAkey ca.key -CAcreateserial -CAserial serie.srl \
  -sha256 -days 10950 -extfile ext.cnf -out exponente-firmante.crt

for md in sha256 sha1; do
  openssl cms -sign -binary -in exponente-contenido.txt -signer exponente-firmante.crt \
    -inkey firmante.key -md "$md" -outform DER -out "exponente-$md.p7s"
done
openssl cms -sign -binary -in exponente-contenido.txt -signer exponente-firmante.crt \
  -inkey firmante.key -md sha256 -keyopt rsa_padding_mode:pss -keyopt rsa_pss_saltlen:32 \
  -outform DER -out exponente-pss.p7s

# pyHanko firma un PDF de una página (PAdES, RSASSA-PSS con SHA-256).
"$python" -I - <<'FIN'
import asyncio
from io import BytesIO

from pyhanko.pdf_utils.incremental_writer import IncrementalPdfFileWriter
from pyhanko.sign import fields, signers

clave, cert, autoridad, salida = "firmante.key", "exponente-firmante.crt", "exponente-autoridad.crt", "exponente-pss.pdf"

pdf = (
    b"%PDF-1.7\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n"
    b"2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj\n"
    b"3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 200 200]>>endobj\n"
)
xref = len(pdf)
pdf += b"xref\n0 4\n0000000000 65535 f \n"
for off in (9, pdf.index(b"2 0 obj"), pdf.index(b"3 0 obj")):
    pdf += b"%010d 00000 n \n" % off
pdf += b"trailer<</Size 4/Root 1 0 R>>\nstartxref\n%d\n%%%%EOF\n" % xref

firmante = signers.SimpleSigner.load(clave, cert, ca_chain_files=(autoridad,), prefer_pss=True)
w = IncrementalPdfFileWriter(BytesIO(pdf))
fields.append_signature_field(w, fields.SigFieldSpec("Firma1"))
meta = signers.PdfSignatureMetadata(field_name="Firma1", md_algorithm="sha256", subfilter=fields.SigSeedSubFilter.PADES)
out = asyncio.run(signers.async_sign_pdf(w, meta, signer=firmante))
open(salida, "wb").write(out.getvalue())
FIN
