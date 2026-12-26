#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Cómo se hicieron los algoritmos-* de esta carpeta (OpenSSL 3.0): una autoridad
# RSA emite tres firmantes —RSA-2048, DSA-2048 y una clave RSA declarada
# id-RSASSA-PSS en su SubjectPublicKeyInfo— y con ellos se firma el mismo
# contenido en CMS separado con lo que crypto/x509 no comprueba: SHA3-256
# (ISO/TS 32001) y RIPEMD-160 (ISO 32000-2) con PKCS#1 v1.5, y SHA-256 con DSA y
# con la clave PSS. Son casos que las pruebas de firma de iText traían y aquí
# salían «formato». SHA3 con ECDSA y con RSASSA-PSS, que también traen, OpenSSL
# 3.0 no los sabe firmar en CMS: los monta la prueba en Go. Las claves privadas no
# se guardan: rehacerlo cambia los ficheros, no lo que prueban.
#
#   ./generar-algoritmos.sh <carpeta de trabajo>
#
# Y luego copiar aquí algoritmos-*.
set -euo pipefail
cd "$1"
printf 'Firmado con algoritmos que crypto/x509 no conoce.\n' >algoritmos-contenido.txt

openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out ca.key
openssl req -new -x509 -key ca.key -sha256 -days 10950 \
  -subj "/C=ES/O=Sytue pruebas/CN=Autoridad de algoritmos" \
  -addext basicConstraints=critical,CA:TRUE -addext keyUsage=critical,keyCertSign,cRLSign \
  -out algoritmos-autoridad.crt
printf 'keyUsage=critical,digitalSignature,nonRepudiation\n' >ext.cnf

openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out rsa.key
openssl genpkey -genparam -algorithm DSA -pkeyopt dsa_paramgen_bits:2048 -out dsa.param
openssl genpkey -paramfile dsa.param -out dsa.key
openssl genpkey -algorithm RSA-PSS -pkeyopt rsa_keygen_bits:2048 -out pss.key
for k in rsa dsa pss; do
  openssl req -new -key "$k.key" -subj "/C=ES/O=Sytue pruebas/CN=Firmante $k" -out "$k.csr"
  openssl x509 -req -in "$k.csr" -CA algoritmos-autoridad.crt -CAkey ca.key -CAcreateserial -CAserial serie.srl \
    -sha256 -days 10950 -extfile ext.cnf -out "algoritmos-firmante-$k.crt"
done

firmar() { # clave resumen salida [opciones]
  local k=$1 md=$2 out=$3
  shift 3
  openssl cms -sign -binary -in algoritmos-contenido.txt -signer "algoritmos-firmante-$k.crt" \
    -inkey "$k.key" -md "$md" "$@" -outform DER -out "$out"
}
firmar rsa sha3-256 algoritmos-rsa-sha3-256.p7s
firmar rsa ripemd160 algoritmos-rsa-ripemd160.p7s
firmar dsa sha256 algoritmos-dsa-sha256.p7s
# Sin rsa_padding_mode, OpenSSL 3.0 firma con PSS y declara rsaEncryption: ni él
# mismo lo verifica.
firmar pss sha256 algoritmos-clavepss-sha256.p7s -keyopt rsa_padding_mode:pss
