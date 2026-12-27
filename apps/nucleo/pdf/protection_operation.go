// SPDX-License-Identifier: Apache-2.0
package pdf

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// ProtectionOperationResult retains the warning that an XMP block we could not read
// may still show the old document properties in another reader.
type ProtectionOperationResult struct {
	Data         []byte
	UnchangedXMP bool
	// Redaction cuenta lo que una censura ha quitado entero o rasterizado
	// (op=redactar), para que la interfaz lo diga.
	Redaction InformeRedaccion
}

// ApplyProtectionOperation edits the supplied document in memory. Its passwords,
// metadata and redaction areas never require a server-side operation.
func ApplyProtectionOperation(doc *PDFDoc, fields map[string]string) (ProtectionOperationResult, error) {
	if doc == nil {
		return ProtectionOperationResult{}, inputError("The PDF is missing.")
	}
	var result ProtectionOperationResult
	op := strings.TrimSpace(fields["op"])
	if op == "desproteger" && !doc.EstaCifrado() {
		return result, &OperationFailure{Status: 422, Code: "pdf_not_protected", Message: "The document has no password and is not encrypted."}
	}
	// Las propiedades se anexan; lo demás escribe el documento entero.
	if slices.Contains([]string{"proteger", "proteger-certificado", "desproteger", "sanear", "redactar"}, op) {
		if err := MayBeRewritten(doc); err != nil {
			return result, err
		}
	}
	var err error
	switch op {
	case "proteger":
		if pem := strings.TrimSpace(fields["certificados"]); pem != "" {
			return protectWithCertificates(doc, pem, fields)
		}
		if fields["usuario"] == "" && fields["dueno"] == "" {
			return result, inputError("Protecting needs at least one password or certificate.")
		}
		result.Data, err = ProtegerPDF(doc, OpcionesProteccion{
			ContrasenaUsuario: fields["usuario"],
			ContrasenaDueno:   fields["dueno"],
			Permitir:          ParseProtectionPermissions(fields["permisos"]),
		})
	case "proteger-certificado":
		pem := strings.TrimSpace(fields["certificados"])
		if pem == "" {
			return result, inputError("Protecting with a certificate needs at least one recipient certificate.")
		}
		return protectWithCertificates(doc, pem, fields)
	case "desproteger":
		result.Data, err = DesprotegerPDF(doc)
	case "metadatos":
		var metadata Metadatos
		if err := DecodeOperationJSON(fields["metadatos"], "metadatos", &metadata); err != nil {
			return result, err
		}
		result.Data, result.UnchangedXMP, err = EditarMetadatosPDF(doc, metadata)
	case "sanear":
		result.Data, err = SanearMetadatosPDF(doc)
	case "redactar":
		var areas []AreaRedaccion
		if err := DecodeOperationJSON(fields["areas"], "areas", &areas); err != nil {
			return result, err
		}
		// imagenes_ilegibles=quitar es la confirmación del usuario tras un
		// pdf_redaction_unreadable_image: las imágenes de la zona que no se pueden
		// censurar píxel a píxel se sustituyen enteras por un recuadro negro.
		opts := OpcionesRedaccion{QuitarImagenesIlegibles: strings.TrimSpace(fields["imagenes_ilegibles"]) == "quitar"}
		result.Data, result.Redaction, err = RedactarPDFConOpciones(doc, areas, opts)
	default:
		return result, inputError(fmt.Sprintf("%q is not a valid operation. Use proteger, proteger-certificado, desproteger, metadatos, sanear or redactar.", op))
	}
	return result, err
}

func protectWithCertificates(doc *PDFDoc, pem string, fields map[string]string) (ProtectionOperationResult, error) {
	var result ProtectionOperationResult
	if fields["usuario"] != "" || fields["dueno"] != "" {
		return result, inputError("Protect with passwords or with certificates, not both.")
	}
	destinatarios, err := certificadosPEM([]byte(pem))
	if err != nil {
		return result, fmt.Errorf("%w: %w", ErrDestinatarioNoUsable, err)
	}
	result.Data, err = ProtegerConCertificadoPDF(doc, OpcionesCertificado{
		Destinatarios: destinatarios,
		Permitir:      ParseProtectionPermissions(fields["permisos"]),
	})
	return result, err
}

// ProtectionOperationHeaders son las cabeceras con las que el servicio y la edición
// local cuentan lo que una censura quitó entero: quien confirmó quitar una imagen
// tiene que ver cuántas se fueron.
func ProtectionOperationHeaders(result ProtectionOperationResult) map[string]string {
	headers := map[string]string{}
	if result.UnchangedXMP {
		headers["X-Sytue-Metadatos-Xmp"] = "1"
	}
	if n := len(result.Redaction.ImagenesQuitadas); n > 0 {
		headers["X-Sytue-Imagenes-Quitadas"] = strconv.Itoa(n)
	}
	return headers
}

// ParseProtectionPermissions preserves the existing allow-list: an omitted
// permission remains denied. Accessibility follows the PDF specification.
func ParseProtectionPermissions(raw string) Permisos {
	var permissions Permisos
	for part := range strings.SplitSeq(raw, ",") {
		switch strings.TrimSpace(strings.ToLower(part)) {
		case "imprimir":
			permissions.Imprimir = true
		case "imprimir-alta":
			permissions.ImprimirEnAlta = true
		case "modificar":
			permissions.Modificar = true
		case "copiar":
			permissions.Copiar = true
		case "anotar":
			permissions.Anotar = true
		case "rellenar":
			permissions.RellenarCampos = true
		case "ensamblar":
			permissions.Ensamblar = true
		}
	}
	permissions.Accesibilidad = true
	return permissions
}
