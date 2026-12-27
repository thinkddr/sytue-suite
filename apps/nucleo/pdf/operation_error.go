// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"fmt"

	"git.sytue.eu/sytue/one/apps/nucleo/pkcs12"
)

// OperationFailure preserves actionable edit failures across device and HTTP views.
// Params carries what the screen needs to point at the cause (the field a form
// rejected and the reader's own warning), so it is never parsed out of Message.
type OperationFailure struct {
	Status        int
	Code, Message string
	Params        map[string]string
}

func (e *OperationFailure) Error() string { return e.Message }

// DescribeOperationError retains the explicit confirmation required to invalidate signatures.
func DescribeOperationError(err error) OperationFailure {
	if known, ok := explicado(err); ok {
		return known
	}
	failure := OperationFailure{Status: 400, Code: "bad_request", Message: err.Error()}
	switch {
	case errors.Is(err, pkcs12.ErrContrasena):
		// Lo único que quien sube su `.p12` puede arreglar sin pedir otro
		// certificado: que se lo diga así, y no «el certificado no sirve».
		failure.Code = "pdf_certificate_password"
		failure.Message = "The password does not open the certificate file."
	case errors.Is(err, ErrPDFCertificadoAjeno):
		failure.Status = 422
		failure.Code = "pdf_certificate_not_recipient"
		failure.Message = "The document is not encrypted for this certificate."
	case errors.Is(err, ErrPDFSinCertificado):
		failure.Code = "pdf_not_certificate_encrypted"
		failure.Message = "The document is not encrypted with a certificate."
	case errors.Is(err, ErrDestinatarioNoUsable):
		// Proteger con certificado: uno de los destinatarios no sirve (no es RSA, su
		// uso de clave no deja cifrar o no se lee). Va antes que «no sirve para firmar».
		failure.Status = 422
		failure.Code = "pdf_recipient_unusable"
		failure.Message = "One of the certificates cannot be used to encrypt the document: " + err.Error()
	case errors.Is(err, ErrCertificadoNoUsable):
		failure.Code = "pdf_bad_certificate"
		failure.Message = "The certificate or the private key cannot be used to sign."
	case errors.Is(err, ErrCertificarFirmado):
		failure.Code = "pdf_certify_signed"
		failure.Message = "Only the first signature can certify the document."
	case errors.Is(err, ErrCampoDeFirma):
		failure.Status = 422
		failure.Code = "pdf_signature_field"
		failure.Message = "The document cannot be signed in that field: " + err.Error()
	case errors.Is(err, ErrFirmaNoCabe):
		failure.Code = "pdf_signature_too_large"
		failure.Message = "The certificate chain is too long for the reserved signature space."
	case errors.Is(err, ErrInvalidaFirmas):
		failure.Status = 409
		failure.Code = "pdf_invalidates_signatures"
		failure.Message = "Saving this change would invalidate the signatures of the document: " + err.Error()
	case errors.Is(err, ErrXFADinamico):
		failure.Code = "pdf_xfa_dynamic"
		failure.Message = "This dynamic XFA form (LiveCycle) cannot be filled in here: none of the fields in its template could be understood."
	case errors.Is(err, ErrRedaccionImagenIlegible):
		// Como con las firmas, una confirmación: con imagenes_ilegibles=quitar la
		// imagen se sustituye entera por un recuadro negro.
		failure.Status = 409
		failure.Code = "pdf_redaction_unreadable_image"
		failure.Message = "An image in the redaction area cannot be redacted pixel by pixel; " +
			"it can only be removed whole: " + err.Error()
	case errors.Is(err, ErrLetrasDesconocidas):
		failure.Code = "pdf_unknown_letters"
		failure.Message = "The font of this text does not say which letters it uses, so it cannot be rewritten."
	case errors.Is(err, ErrLetraSinSustituto):
		// Una letra que la fuente no tiene y que tampoco se puede poner con otra:
		// una escritura que pide modelado (árabe, devanagari…) o que ni la de
		// sustitución trae.
		failure.Code = "pdf_letter_unavailable"
		failure.Message = "A letter of the new text is not in the font of this text and cannot be written with a substitute font."
	case errors.Is(err, ErrSelloNoDisponible):
		failure.Status = 502
		failure.Code = "pdf_timestamp_unavailable"
		failure.Message = "The time-stamping authority did not answer. Try again, or go on without a time stamp."
	case errors.Is(err, ErrSinFirmas):
		failure.Status = 422
		failure.Code = "pdf_no_signatures"
		failure.Message = "The document has no signatures to add long-term validation to."
	case errors.Is(err, ErrSinFormulario):
		failure.Status = 422
		failure.Code = "pdf_no_fields"
		failure.Message = "The PDF has no form fields."
	case errors.Is(err, ErrPDFClaveIncorrecta):
		failure.Code = "pdf_password_required"
		failure.Message = "The password is not correct."
	}
	return failure
}

// explicado es el fallo que ya dice él mismo qué pasa.
func explicado(err error) (OperationFailure, bool) {
	if known, ok := errors.AsType[*OperationFailure](err); ok {
		return *known, true
	}
	if rechazo, ok := errors.AsType[*CampoRechazado](err); ok {
		return campoRechazado(rechazo), true
	}
	// Firmar en un campo que pide algo que esta firma no cumple: qué, para que la
	// pantalla lo diga en su idioma (pdffirmaencampo.go).
	if semilla, ok := errors.AsType[*SemillaIncumplida](err); ok {
		return OperationFailure{
			Status:  422,
			Code:    "pdf_signature_field_requirement",
			Message: "The signature field requires something this signature does not meet: " + semilla.Detalle,
			Params:  map[string]string{"requirement": semilla.Que},
		}, true
	}
	if input, ok := errors.AsType[*InputError](err); ok && input.Code != "" {
		return OperationFailure{Status: 400, Code: input.Code, Message: input.Message, Params: input.Params}, true
	}
	return OperationFailure{}, false
}

// campoRechazado names the field a form script refuses, with the form's own
// warning when it has one, so the screen can mark that field and not the form.
func campoRechazado(e *CampoRechazado) OperationFailure {
	params := map[string]string{"field": e.Campo}
	if e.Aviso != "" {
		params["alert"] = e.Aviso
	}
	return OperationFailure{
		Status:  422,
		Code:    "pdf_field_invalid",
		Message: fmt.Sprintf("The form does not accept the value of the field %q.", e.Campo),
		Params:  params,
	}
}
