// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Lo que el Drive privado hacía en el servidor y ya no puede (ADR 0086, cuarta
// entrega): poner capas (sellos, marcas de agua, numeración), comparar dos PDF,
// verificar sus firmas y sacar un adjunto. Las mismas funciones del motor que usan
// el servicio y el estudio del navegador, en local y sin red.

// localLayer superpone una capa de `/pdf/pages` (`marca-agua`, `fondo`, `numerar`,
// `bates`, `encabezado`, `pie`) a un único documento. En parts va, si se hace con una imagen
// o un PDF, ese fichero.
func (p *PDF) localLayer(ctx context.Context, fields map[string]string, parts []PDFParte, docs ...PDFFichero) (PDFRespuesta, error) {
	var file []byte
	if len(parts) > 0 {
		if len(parts) != 1 || parts[0].Campo != localpdf.LayerFile {
			return PDFRespuesta{}, localPDFError(http.StatusBadRequest, "bad_request", "Send only the file this operation takes.")
		}
		file = parts[0].Datos
	}
	return p.localSinglePDFEdit(ctx, fields, func(doc *localpdf.PDFDoc) (PDFRespuesta, error) {
		out, err := localpdf.ApplyLayerOperation(fields["op"], doc, fields, file)
		response := localPDFResponse("application/pdf", out)
		if next := localpdf.SiguienteBates(fields["op"], doc, fields); next != "" {
			response.Cabecera.Set("X-Sytue-Siguiente", next)
		}
		return response, err
	}, docs...)
}

// localCompare compara dos documentos (`/pdf/compare`), o uno con lo que se firmó (`firma`).
func (p *PDF) localCompare(ctx context.Context, fields map[string]string, docs ...PDFFichero) (PDFRespuesta, error) {
	if len(docs) != 2 && (len(docs) != 1 || fields["firma"] == "") {
		return PDFRespuesta{}, localPDFError(http.StatusBadRequest, "bad_request", "Comparing needs exactly two PDFs.")
	}
	parsed, err := p.readLocalPDFs(ctx, fields["clave"], docs...)
	if err != nil {
		return PDFRespuesta{}, err
	}
	out, err := localpdf.ApplyCompareOperation(ctx, parsed[0], parsed[len(parsed)-1], fields)
	if err != nil {
		if cancelled := ctx.Err(); cancelled != nil {
			return PDFRespuesta{}, cancelled
		}
		failure := localpdf.DescribeOperationError(err)
		return PDFRespuesta{}, localPDFError(failure.Status, failure.Code, failure.Message)
	}
	if err := p.authorizeLocalPDF(ctx); err != nil {
		return PDFRespuesta{}, err
	}
	return localPDFResponse("application/json", out), nil
}

// localVerify es el informe de `/pdf/verify`. Sin anclas de confianza el dispositivo
// no tiene en quién confiar, y la pantalla lo dice (`anclas: false`); Sytue Office le
// pone las que eligió la persona (ConLocal, P-06). Integridad, cambios posteriores y
// sellos se comprueban siempre. La revocación que el PDF no trae solo se pregunta en
// línea si la persona lo encendió (ConLocal, ADR 0093), y con el contexto de quien pide.
func (p *PDF) localVerify(ctx context.Context, fields map[string]string, docs ...PDFFichero) (PDFRespuesta, error) {
	anchors, revocacion := p.anclasLocales(), p.revocacionLocal()
	almacen, sistema := p.confianzaLocal()
	lista := almacen.Actual()
	return p.localSinglePDFEdit(ctx, fields, func(doc *localpdf.PDFDoc) (PDFRespuesta, error) {
		informe := map[string]any{
			"firmas": doc.VerificarFirmas(localpdf.OpcionesVerificacion{
				Anclas: anchors, AnclasSello: anchors, EnLinea: revocacion.Consulta(ctx),
				ListaUE: lista, RaicesSistema: sistema,
			}),
			"anclas":              anchors != nil || lista != nil || sistema,
			"revocacion_en_linea": revocacion != nil,
		}
		if almacen != nil {
			informe["lista_ue"] = localpdf.EstadoDeListaUE(lista, time.Now())
		}
		out, err := json.Marshal(informe)
		return localPDFResponse("application/json", out), err
	}, docs...)
}

// localAttachment saca un fichero incrustado (`/pdf/attachment`), siempre como bytes
// opacos: el tipo que declara el documento no decide nada.
func (p *PDF) localAttachment(ctx context.Context, fields map[string]string, docs ...PDFFichero) (PDFRespuesta, error) {
	return p.localSinglePDFEdit(ctx, fields, func(doc *localpdf.PDFDoc) (PDFRespuesta, error) {
		out, _, err := localpdf.ExtractAttachment(doc, fields)
		if err != nil {
			return PDFRespuesta{}, err
		}
		return localPDFResponse("application/octet-stream", out), nil
	}, docs...)
}
