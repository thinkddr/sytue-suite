// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"

	"git.sytue.eu/sytue/one/apps/nucleo/pkcs12"
)

// UnlockWithCertificate es «abrir con certificado» para el servicio, la edición
// local y el motor del dispositivo: el PDF y el certificado en los mismos campos
// que la firma con certificado (`pkcs12` y `clave_p12`, o `certificado` y
// `clave_priv` en PEM). Devuelve la ficha que se manda después como `clave`.
func UnlockWithCertificate(datos []byte, files map[string][]byte, fields map[string]string) (string, error) {
	id := CertificadoApertura{PKCS12: files["pkcs12"], ClaveDelPKCS12: fields["clave_p12"]}
	if len(id.PKCS12) == 0 {
		id.CertificadoPEM, id.ClavePEM = files["certificado"], files["clave_priv"]
		if len(id.CertificadoPEM) == 0 || len(id.ClavePEM) == 0 {
			return "", inputError(`The certificate is missing ("pkcs12", or "certificado" and "clave_priv").`)
		}
	}
	return FichaDeCertificadoPDF(datos, id)
}

// DescribeUnlockError separa lo que es del certificado (no es destinatario, la
// contraseña del `.p12`, una clave que no sirve) de lo que es del PDF (no es un
// PDF, está roto), que se cuenta igual que al abrirlo.
func DescribeUnlockError(err error, name string) OperationFailure {
	var entrada *InputError
	if errors.As(err, &entrada) || errors.Is(err, ErrPDFCertificadoAjeno) || errors.Is(err, ErrPDFSinCertificado) ||
		errors.Is(err, ErrCertificadoNoUsable) || errors.Is(err, pkcs12.ErrPKCS12) {
		return DescribeOperationError(err)
	}
	read := DescribeReadError(err, name)
	return OperationFailure{Status: 400, Code: read.Code, Message: read.Message}
}
