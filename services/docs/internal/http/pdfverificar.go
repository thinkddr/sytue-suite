// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"net/http"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// pdfVerificar atiende POST /api/v1/pdf/verify: el informe de cada firma de un PDF
// recibido —integridad, cambios posteriores, sello y confianza—. Conversión pura
// como el resto de `/pdf/*`: entra el fichero y nada se guarda.
//
// Va aparte de `/pdf/content` porque cuesta más —cada firma resume el fichero
// entero y compara las revisiones— y solo hace falta cuando alguien abre el panel
// de firmas, no cada vez que se abre un documento.
func (h *Handler) pdfVerificar(w http.ResponseWriter, r *http.Request) {
	if !h.prepararFormularioPDF(w, r) {
		return
	}
	defer limpiarFormulario(r)

	doc, err := unDocumento(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	// La copia de la lista de la UE se toma UNA vez: todas las firmas del documento
	// se juzgan contra la misma aunque se renueve a la vez.
	lista := h.listaUE.Actual()
	informe := map[string]any{
		"firmas": doc.VerificarFirmas(domain.OpcionesVerificacion{
			Anclas: h.firmaAnclas, AnclasSello: h.sello.Anclas,
			// Con la petición: si quien pide se va, la consulta se corta (ADR 0093).
			EnLinea: h.revocacion.Consulta(r.Context()),
			ListaUE: lista, RaicesSistema: h.raicesSistema,
		}),
		// Para que la pantalla diga POR QUÉ no juzga la identidad: no es el
		// documento, es que el despliegue no tiene en quién confiar.
		"anclas": h.firmaAnclas != nil || lista != nil || h.raicesSistema,
		// Y si una revocación sin datos dentro se pudo preguntar en línea.
		"revocacion_en_linea": h.revocacion != nil,
	}
	if h.listaUE != nil {
		// La lista encendida, con la fecha de su copia o diciendo que no hay.
		informe["lista_ue"] = domain.EstadoDeListaUE(lista, time.Now())
	}
	httpx.JSON(w, r, http.StatusOK, informe)
}
