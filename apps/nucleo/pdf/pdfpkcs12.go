// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"crypto"
	"crypto/x509"

	"git.sytue.eu/sytue/one/apps/nucleo/pkcs12"
)

// ErrPKCS12 cubre todo lo que impide abrir un `.p12`; dentro va
// pkcs12.ErrContrasena cuando lo que falla es la contraseña.
var ErrPKCS12 = pkcs12.ErrPKCS12

// LeerPKCS12 extrae el certificado, su cadena y la clave privada de un `.p12`,
// con el titular primero. Es el lector único del núcleo (apps/nucleo/pkcs12):
// aquí hubo una copia, y ya no leía lo mismo que la de la plataforma.
func LeerPKCS12(datos []byte, contrasena string) (cadena []*x509.Certificate, clave crypto.Signer, err error) {
	return pkcs12.Leer(datos, contrasena)
}
