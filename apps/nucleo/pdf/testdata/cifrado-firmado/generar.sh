#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Cómo se hicieron los PDF cifrados y firmados de esta carpeta (OpenSSL 3.0 y pyHanko
# 0.38). OpenSSL emite una autoridad y un firmante (ECDSA P-256); pyHanko escribe una
# página, la cifra con cada método estándar y la firma (PAdES) en una revisión
# incremental, como hace un lector al firmar un documento protegido. Las claves
# privadas no se guardan: rehacerlo cambia los ficheros, no lo que prueban.
#
#   ./generar.sh <carpeta de trabajo> <python con pyhanko>
#
# Y luego copiar aquí autoridad.crt y firmado-*.pdf.
set -euo pipefail
cd "$1"
PY="$2"
cat >ext.cnf <<'EXT'
[hoja]
basicConstraints = critical,CA:FALSE
keyUsage = critical,digitalSignature,nonRepudiation
subjectKeyIdentifier = hash
authorityKeyIdentifier = keyid
EXT
openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out ca.key
openssl req -new -x509 -key ca.key -sha256 -days 10950 \
  -subj "/C=ES/O=Sytue pruebas/CN=Autoridad de prueba de cifrados" \
  -addext "basicConstraints=critical,CA:TRUE" -addext "keyUsage=critical,keyCertSign,cRLSign" \
  -out autoridad.crt
openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out f.key
openssl req -new -key f.key -subj "/C=ES/O=Sytue pruebas/CN=Firmante de cifrados" -out f.csr
openssl x509 -req -in f.csr -CA autoridad.crt -CAkey ca.key -set_serial "0x1$(openssl rand -hex 7)" \
  -days 10900 -sha256 -extfile ext.cnf -extensions hoja -out firmante.crt

# La contraseña del propietario es «propietario»; la de apertura, «abrir» en
# aes256-con-clave y vacía en los demás (se abren sin pedirla, como casi todos).
"$PY" -I - <<'PY'
import io

from pyhanko.pdf_utils import generic
from pyhanko.pdf_utils.crypt import StandardSecurityHandler, StandardSecuritySettingsRevision
from pyhanko.pdf_utils.incremental_writer import IncrementalPdfFileWriter
from pyhanko.pdf_utils.writer import PageObject, PdfFileWriter
from pyhanko.sign import fields, signers


def base():
    w = PdfFileWriter()
    fuente = w.add_object(generic.DictionaryObject({
        generic.NameObject("/Type"): generic.NameObject("/Font"),
        generic.NameObject("/Subtype"): generic.NameObject("/Type1"),
        generic.NameObject("/BaseFont"): generic.NameObject("/Helvetica"),
    }))
    flujo = generic.StreamObject(stream_data=b"BT /F1 18 Tf 72 760 Td (Firmado y cifrado) Tj ET")
    recursos = generic.DictionaryObject({
        generic.NameObject("/Font"): generic.DictionaryObject({generic.NameObject("/F1"): fuente}),
    })
    w.insert_page(PageObject(contents=w.add_object(flujo), media_box=[0, 0, 595, 842], resources=recursos))
    return w


firmante = signers.SimpleSigner.load("f.key", "firmante.crt", ca_chain_files=("autoridad.crt",))
R = StandardSecuritySettingsRevision
for nombre, revision, apertura, aes in (
    ("aes256", R.AES256, "", True),
    ("aes256-con-clave", R.AES256, "abrir", True),
    ("aes128", R.RC4_OR_AES128, "", True),
    ("rc4", R.RC4_OR_AES128, "", False),
):
    w = base()
    if revision == R.AES256:
        sh = StandardSecurityHandler.build_from_pw("propietario", apertura)
    else:
        sh = StandardSecurityHandler.build_from_pw_legacy(
            revision, w._document_id[0].original_bytes, "propietario", apertura, keylen_bytes=16, use_aes128=aes
        )
    w.security_handler = sh
    w._encrypt = w.add_object(sh.as_pdf_object())
    b = io.BytesIO()
    w.write(b)
    b.seek(0)
    iw = IncrementalPdfFileWriter(b)
    iw.encrypt("propietario")
    meta = signers.PdfSignatureMetadata(
        field_name="Firma1", subfilter=fields.SigSeedSubFilter.PADES,
        reason="Motivo cifrado", location="Madrid", name="Ana Prueba",
    )
    with open("firmado-" + nombre + ".pdf", "wb") as o:
        signers.sign_pdf(iw, meta, signer=firmante, output=o)
PY
