#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Cómo se hicieron los rsa512-* de esta carpeta (OpenSSL 3.0): una clave RSA de 512
# bits, su certificado y tres firmas CMS separadas del mismo contenido. La clave
# privada no se guarda: rehacerlo cambia los ficheros, no lo que prueban.
#
#   ./generar-rsa512.sh <carpeta de trabajo>
#
# Y luego copiar aquí rsa512-*.
set -euo pipefail
cd "$1"
printf 'Firmado con una clave RSA de 512 bits.\n' >rsa512-contenido.txt
openssl genrsa -out k.pem 512
openssl req -new -x509 -key k.pem -sha256 -days 10950 \
  -subj "/C=DE/O=Sytue pruebas/CN=Firmante RSA 512" -out c.pem
for md in sha256 sha1; do
  openssl cms -sign -binary -in rsa512-contenido.txt -signer c.pem -inkey k.pem \
    -md "$md" -outform DER -out "rsa512-$md.p7s"
done
# Sin atributos firmados: la firma va directamente sobre el contenido.
openssl cms -sign -binary -noattr -in rsa512-contenido.txt -signer c.pem -inkey k.pem \
  -md sha256 -outform DER -out rsa512-sinatributos.p7s
