#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Cómo se hizo lo de esta carpeta (OpenSSL 3.0 y pyHanko 0.38). Las claves privadas
# no se guardan: rehacerlo cambia los ficheros, no lo que prueban.
#
#   ./generar.sh <carpeta de trabajo> <python con pyhanko>
#
# Y luego copiar aquí lo que nombran las pruebas.
set -euo pipefail
cd "$1"
PY="$2"
cat >ext.cnf <<'FIN'
[hoja]
basicConstraints = critical,CA:FALSE
keyUsage = critical,digitalSignature,nonRepudiation
subjectKeyIdentifier = hash
authorityKeyIdentifier = keyid
[respondedor]
basicConstraints = critical,CA:FALSE
keyUsage = critical,digitalSignature
extendedKeyUsage = critical,OCSPSigning
subjectKeyIdentifier = hash
authorityKeyIdentifier = keyid
FIN

# La autoridad, en brainpoolP384r1.
openssl ecparam -name brainpoolP384r1 -genkey -noout -out ca.key
openssl req -new -x509 -key ca.key -sha384 -days 10950 \
  -subj "/C=DE/O=Sytue pruebas/CN=Autoridad brainpool de prueba" \
  -addext "basicConstraints=critical,CA:TRUE" -addext "keyUsage=critical,keyCertSign,cRLSign" \
  -out autoridad-p384.crt

# Un firmante en cada curva, y lo que firma con el resumen de su tamaño.
printf 'Contenido firmado con una curva Brainpool.\n' >contenido.txt
for n in 256 320 384 512; do
  case $n in 256) md=sha256 ;; 512) md=sha512 ;; *) md=sha384 ;; esac
  openssl ecparam -name "brainpoolP${n}r1" -genkey -noout -out "f$n.key"
  openssl req -new -key "f$n.key" -subj "/C=DE/O=Sytue pruebas/CN=Firmante brainpoolP${n}r1" -out "f$n.csr"
  openssl x509 -req -in "f$n.csr" -CA autoridad-p384.crt -CAkey ca.key -set_serial "0x1$(openssl rand -hex 7)" \
    -days 10900 -sha384 -extfile ext.cnf -extensions hoja -out "firmante-p$n.crt"
  openssl cms -sign -binary -in contenido.txt -signer "firmante-p$n.crt" -inkey "f$n.key" \
    -certfile autoridad-p384.crt -md "$md" -outform DER -out "firma-p$n.p7s"
done

# Las respuestas OCSP sobre el firmante P-256: de la autoridad y de un delegado.
openssl ecparam -name brainpoolP256r1 -genkey -noout -out resp.key
openssl req -new -key resp.key -subj "/C=DE/O=Sytue pruebas/CN=Respondedor OCSP brainpool" -out resp.csr
openssl x509 -req -in resp.csr -CA autoridad-p384.crt -CAkey ca.key -set_serial "0x2$(openssl rand -hex 7)" \
  -days 10900 -sha384 -extfile ext.cnf -extensions respondedor -out respondedor-p256.crt
serie=$(openssl x509 -in firmante-p256.crt -noout -serial | cut -d= -f2)
sujeto=$(openssl x509 -in firmante-p256.crt -noout -subject -nameopt compat | sed 's/^subject=//')
printf 'V\t560101000000Z\t\t%s\tunknown\t%s\n' "$serie" "$sujeto" >index.txt
openssl ocsp -issuer autoridad-p384.crt -cert firmante-p256.crt -no_nonce -reqout req.der
openssl ocsp -index index.txt -rsigner respondedor-p256.crt -rkey resp.key -CA autoridad-p384.crt \
  -reqin req.der -ndays 10950 -respout ocsp-delegado.der
openssl ocsp -index index.txt -rsigner autoridad-p384.crt -rkey ca.key -CA autoridad-p384.crt \
  -reqin req.der -ndays 10950 -respout ocsp-directo.der

# El PDF, firmado por pyHanko (PAdES, ECDSA-SHA256) sobre una página mínima.
"$PY" -I - <<'FIN'
objs = [
    b"<< /Type /Catalog /Pages 2 0 R >>",
    b"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
    b"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>",
    None,
    b"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
]
texto = b"BT /F1 18 Tf 72 760 Td (Firmado con brainpoolP256r1) Tj ET"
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

firmante = signers.SimpleSigner.load("f256.key", "firmante-p256.crt", ca_chain_files=("autoridad-p384.crt",))
meta = signers.PdfSignatureMetadata(
    field_name="Firma1", md_algorithm="sha256", subfilter=fields.SigSeedSubFilter.PADES, reason="Prueba brainpool"
)
with open("base.pdf", "rb") as f, open("pyhanko-p256.pdf", "wb") as o:
    signers.sign_pdf(IncrementalPdfFileWriter(f), meta, signer=firmante, output=o)
FIN
