#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Cómo se hicieron los PDF con un firmante revocado de esta carpeta (OpenSSL 3.0 y
# pyHanko 0.38). OpenSSL lleva la autoridad (`openssl ca`) y su lista de revocados;
# pyHanko firma con sello de tiempo y, en una revisión posterior, deja en el /DSS
# la CRL que revoca al firmante:
#
#   * revocado-antes.pdf: revocado el 2026-01-01 (keyCompromise), ANTES de firmar.
#   * revocado-despues.pdf: revocado justo DESPUÉS del sello de tiempo de la firma.
#
# El punto de distribución de la CRL no se sirve: la que vale es la del /DSS. Las
# claves privadas no se guardan: rehacerlo cambia los ficheros, no lo que
# prueban.
#
#   ./generar.sh <carpeta de trabajo> <python con pyhanko>
#
# Y luego copiar aquí autoridad.crt, autoridad-sellado.crt y revocado-*.pdf.
set -euo pipefail
cd "$1"
PY="$2"

cat >ca.cnf <<'FIN'
[ ca ]
default_ca = autoridad
[ autoridad ]
dir = .
database = index.txt
serial = serial
crlnumber = crlnumber
new_certs_dir = .
certificate = autoridad.crt
private_key = ca.key
default_md = sha256
default_crl_days = 10950
policy = cualquiera
unique_subject = no
copy_extensions = none
[ cualquiera ]
commonName = supplied
[ hoja ]
basicConstraints = critical,CA:FALSE
keyUsage = critical,digitalSignature,nonRepudiation
subjectKeyIdentifier = hash
authorityKeyIdentifier = keyid
crlDistributionPoints = URI:http://127.0.0.1:8765/autoridad.crl
[ tsa ]
basicConstraints = critical,CA:FALSE
keyUsage = critical,digitalSignature
extendedKeyUsage = critical,timeStamping
subjectKeyIdentifier = hash
authorityKeyIdentifier = keyid
FIN
: >index.txt
echo 1000 >serial
echo 01 >crlnumber

openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out ca.key
openssl req -new -x509 -key ca.key -sha256 -days 10950 \
  -subj "/C=ES/O=Sytue pruebas/CN=Autoridad de prueba de revocados" \
  -addext "basicConstraints=critical,CA:TRUE" -addext "keyUsage=critical,keyCertSign,cRLSign" \
  -out autoridad.crt
# El firmante, vigente desde 2025 para que la revocación de 2026-01-01 caiga dentro.
openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out firmante.key
openssl req -new -key firmante.key -subj "/C=ES/O=Sytue pruebas/CN=Firmante revocado" -out firmante.csr
openssl ca -config ca.cnf -batch -notext -in firmante.csr -startdate 20250101000000Z \
  -enddate 20550101000000Z -extensions hoja -out firmante.crt
# La TSA, de OTRA autoridad: así se puede verificar sin fiarse de ella. En RSA: el
# sellador de pruebas de pyHanko solo firma con RSA.
openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out sellado.key
openssl req -new -x509 -key sellado.key -sha256 -days 10950 \
  -subj "/C=ES/O=Sytue pruebas/CN=Autoridad de sellado de revocados" \
  -addext "basicConstraints=critical,CA:TRUE" -addext "keyUsage=critical,keyCertSign,cRLSign" \
  -out autoridad-sellado.crt
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out tsa.key
openssl req -new -key tsa.key -subj "/C=ES/O=Sytue pruebas/CN=TSA de revocados" -out tsa.csr
openssl x509 -req -in tsa.csr -CA autoridad-sellado.crt -CAkey sellado.key -set_serial "0x2$(openssl rand -hex 7)" \
  -days 10900 -sha256 -extfile ca.cnf -extensions tsa -out tsa.crt

# La firma, con sello de tiempo y sin datos de revocación (B-T).
"$PY" -I - <<'FIN'
import io

from pyhanko.keys import load_cert_from_pemder, load_private_key_from_pemder
from pyhanko.pdf_utils import generic
from pyhanko.pdf_utils.incremental_writer import IncrementalPdfFileWriter
from pyhanko.pdf_utils.writer import PageObject, PdfFileWriter
from pyhanko.sign import fields, signers, timestamps

tsa = timestamps.DummyTimeStamper(
    tsa_cert=load_cert_from_pemder("tsa.crt"),
    tsa_key=load_private_key_from_pemder("tsa.key", None),
    certs_to_embed=[load_cert_from_pemder("autoridad-sellado.crt")],
)
firmante = signers.SimpleSigner.load("firmante.key", "firmante.crt", ca_chain_files=("autoridad.crt",))
w = PdfFileWriter()
fuente = w.add_object(generic.DictionaryObject({
    generic.NameObject("/Type"): generic.NameObject("/Font"),
    generic.NameObject("/Subtype"): generic.NameObject("/Type1"),
    generic.NameObject("/BaseFont"): generic.NameObject("/Helvetica"),
}))
flujo = generic.StreamObject(stream_data=b"BT /F1 18 Tf 72 760 Td (Firmado por un revocado) Tj ET")
recursos = generic.DictionaryObject({
    generic.NameObject("/Font"): generic.DictionaryObject({generic.NameObject("/F1"): fuente}),
})
w.insert_page(PageObject(contents=w.add_object(flujo), media_box=[0, 0, 595, 842], resources=recursos))
b = io.BytesIO()
w.write(b)
b.seek(0)
meta = signers.PdfSignatureMetadata(field_name="Firma1", subfilter=fields.SigSeedSubFilter.PADES)
with open("firmado.pdf", "wb") as o:
    signers.PdfSigner(meta, signer=firmante, timestamper=tsa).sign_pdf(IncrementalPdfFileWriter(b), output=o)
FIN

# La revocación, con la fecha de cada caso, y la CRL que la publica.
sleep 2
openssl ca -config ca.cnf -revoke firmante.crt -crl_reason keyCompromise
cp index.txt index-despues.txt
sed -E 's/^R\t([0-9]+Z)\t[0-9]+Z,/R\t\1\t260101000000Z,/' index-despues.txt >index-antes.txt
for caso in antes despues; do
  cp "index-$caso.txt" index.txt
  openssl ca -config ca.cnf -gencrl -out "crl-$caso.pem"
  openssl crl -in "crl-$caso.pem" -outform DER -out "crl-$caso.der"
done

# pyHanko deja la CRL en el /DSS, en una revisión incremental.
"$PY" -I - <<'FIN'
import io

from asn1crypto import crl
from pyhanko.pdf_utils.reader import PdfFileReader
from pyhanko.sign.validation import DocumentSecurityStore

for caso in ("antes", "despues"):
    datos = open("firmado.pdf", "rb").read()
    contenido = PdfFileReader(io.BytesIO(datos)).embedded_signatures[0].sig_object["/Contents"]
    salida = io.BytesIO(datos)
    lista = crl.CertificateList.load(open("crl-" + caso + ".der", "rb").read())
    DocumentSecurityStore.add_dss(salida, contenido, crls=[lista])
    open("revocado-" + caso + ".pdf", "wb").write(salida.getvalue())
FIN
