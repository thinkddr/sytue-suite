#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Cómo se hicieron los PDF PAdES B-LT y B-LTA de esta carpeta (OpenSSL 3.0 y pyHanko
# 0.38). OpenSSL emite la autoridad, el firmante y la TSA, y firma la CRL; un
# servidor HTTP en 127.0.0.1 la sirve en el punto de distribución de los
# certificados, y pyHanko la baja al firmar y la deja en el /DSS del documento,
# como hace al firmar en «largo plazo». Las claves privadas no se guardan: rehacerlo
# cambia los ficheros, no lo que prueban.
#
#   ./generar.sh <carpeta de trabajo> <python con pyhanko>
#
# Y luego copiar aquí autoridad.crt y pades-*.pdf.
set -euo pipefail
cd "$1"
PY="$2"
PUERTO=8765
CRL="http://127.0.0.1:$PUERTO/autoridad.crl"

cat >ca.cnf <<FIN
[ ca ]
default_ca = autoridad
[ autoridad ]
database = index.txt
crlnumber = crlnumber
default_md = sha256
default_crl_days = 10950
[ hoja ]
basicConstraints = critical,CA:FALSE
keyUsage = critical,digitalSignature,nonRepudiation
subjectKeyIdentifier = hash
authorityKeyIdentifier = keyid
crlDistributionPoints = URI:$CRL
[ tsa ]
basicConstraints = critical,CA:FALSE
keyUsage = critical,digitalSignature
extendedKeyUsage = critical,timeStamping
subjectKeyIdentifier = hash
authorityKeyIdentifier = keyid
crlDistributionPoints = URI:$CRL
FIN
: >index.txt
echo 01 >crlnumber

openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out ca.key
openssl req -new -x509 -key ca.key -sha256 -days 10950 \
  -subj "/C=ES/O=Sytue pruebas/CN=Autoridad de prueba de largo plazo" \
  -addext "basicConstraints=critical,CA:TRUE" -addext "keyUsage=critical,keyCertSign,cRLSign" \
  -out autoridad.crt
# La TSA en RSA: el sellador de pruebas de pyHanko solo firma con RSA.
for quien in firmante tsa; do
  case $quien in
    firmante) cn="Firmante de largo plazo" ext=hoja alg=(-algorithm EC -pkeyopt ec_paramgen_curve:P-256) ;;
    tsa) cn="TSA de largo plazo" ext=tsa alg=(-algorithm RSA -pkeyopt rsa_keygen_bits:2048) ;;
  esac
  openssl genpkey "${alg[@]}" -out "$quien.key"
  openssl req -new -key "$quien.key" -subj "/C=ES/O=Sytue pruebas/CN=$cn" -out "$quien.csr"
  openssl x509 -req -in "$quien.csr" -CA autoridad.crt -CAkey ca.key -set_serial "0x1$(openssl rand -hex 7)" \
    -days 10900 -sha256 -extfile ca.cnf -extensions "$ext" -out "$quien.crt"
done
openssl ca -config ca.cnf -gencrl -keyfile ca.key -cert autoridad.crt -outdir . -out autoridad.crl.pem
openssl crl -in autoridad.crl.pem -outform DER -out autoridad.crl

python3 -m http.server "$PUERTO" --bind 127.0.0.1 >/dev/null 2>&1 &
SERVIDOR=$!
trap 'kill $SERVIDOR' EXIT
sleep 1

# B-LT: firma con sello y la CRL en el /DSS. B-LTA: además, un sello de documento
# que cubre el /DSS.
NO_PROXY=127.0.0.1 no_proxy=127.0.0.1 "$PY" -I - <<'FIN'
from pyhanko.keys import load_cert_from_pemder, load_private_key_from_pemder
from pyhanko.pdf_utils import generic
from pyhanko.pdf_utils.incremental_writer import IncrementalPdfFileWriter
from pyhanko.pdf_utils.writer import PageObject, PdfFileWriter
from pyhanko.sign import fields, signers, timestamps
from pyhanko_certvalidator import ValidationContext
import io

autoridad = load_cert_from_pemder("autoridad.crt")
tsa = timestamps.DummyTimeStamper(
    tsa_cert=load_cert_from_pemder("tsa.crt"),
    tsa_key=load_private_key_from_pemder("tsa.key", None),
    certs_to_embed=[autoridad],
)
firmante = signers.SimpleSigner.load("firmante.key", "firmante.crt", ca_chain_files=("autoridad.crt",))

for nombre, lta in (("pades-lt", False), ("pades-lta", True)):
    w = PdfFileWriter()
    fuente = w.add_object(generic.DictionaryObject({
        generic.NameObject("/Type"): generic.NameObject("/Font"),
        generic.NameObject("/Subtype"): generic.NameObject("/Type1"),
        generic.NameObject("/BaseFont"): generic.NameObject("/Helvetica"),
    }))
    flujo = generic.StreamObject(stream_data=b"BT /F1 18 Tf 72 760 Td (Firmado a largo plazo) Tj ET")
    recursos = generic.DictionaryObject({
        generic.NameObject("/Font"): generic.DictionaryObject({generic.NameObject("/F1"): fuente}),
    })
    w.insert_page(PageObject(contents=w.add_object(flujo), media_box=[0, 0, 595, 842], resources=recursos))
    b = io.BytesIO()
    w.write(b)
    b.seek(0)
    meta = signers.PdfSignatureMetadata(
        field_name="Firma1", subfilter=fields.SigSeedSubFilter.PADES, reason="Largo plazo",
        embed_validation_info=True, use_pades_lta=lta,
        validation_context=ValidationContext(trust_roots=[autoridad], allow_fetching=True),
    )
    with open(nombre + ".pdf", "wb") as o:
        signers.PdfSigner(meta, signer=firmante, timestamper=tsa).sign_pdf(IncrementalPdfFileWriter(b), output=o)
FIN
