// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// Operaciones de página sobre un PDF (ola P4 de Sytue PDF): combinar, extraer,
// reordenar, rotar y borrar.
//
// Es una conversión PURA, igual que `/api/v1/import`: entra uno o varios PDF por
// multipart y sale el PDF resultante. No toca la base de datos ni hay documento
// que autorizar, porque el fichero lo aporta quien llama — la verja es la sesión
// (RequireAuth + RequireTenant, que aplica el router). Nada se guarda ni se
// registra: lo que entra se procesa en memoria y se devuelve.
//
// Que esto exista dentro de la suite es la mitad del valor: partir un PDF en dos
// obliga hoy a subirlo a una web cualquiera, y ahí acaban contratos y nóminas.

// maxFicherosPorPeticion acota cuántos PDF se combinan de una vez.
const maxFicherosPorPeticion = domain.MaxInputFiles

// pdfPages atiende POST /api/v1/pdf/pages.
//
// multipart/form-data:
//   - `file`      un PDF, o varios al combinar, insertar, reemplazar e intercalar
//   - `op`        combinar | insertar | reemplazar | indice | extraer | borrar |
//     rotar | intercalar | partir | varias | poster | imprimir, o una
//     capa (domain.IsLayerOperation)
//   - `paginas`   lista 1-based separada por comas: «1,3,5» o rangos «2-7»
//   - `grados`    para op=rotar: 90, 180, 270 o -90 (se suman a la rotación actual); con
//     op=extraer, uno por página separados por comas
//   - los de insertar, reemplazar e indice, en domain.PageInsertionFields; los de intercalar, partir,
//     varias, poster e imprimir, en domain.PageLayoutFields, y los de las capas, en domain.LayerFields
//   - `fichero`   la imagen o el PDF de una marca de agua o un fondo (domain.LayerFile)
//
// Las páginas se numeran DESDE 1 en la API porque es lo que el usuario ve en su
// visor; dentro se trabaja 0-based. Mezclar los dos criterios es la forma más
// fácil de borrar la página equivocada, así que la conversión se hace en un solo
// sitio y se valida el rango antes de tocar nada.
func (h *Handler) pdfPages(w http.ResponseWriter, r *http.Request) {
	if _, ok := subjectFrom(r); !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	const framingMargin = 1 << 20
	r.Body = http.MaxBytesReader(w, r.Body, domain.MaxPDFBytes+framingMargin)
	//nolint:gosec // G120: el cuerpo ya está acotado por http.MaxBytesReader
	if err := r.ParseMultipartForm(domain.MaxPDFBytes); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			httpx.Fail(w, r, errPayloadTooLarge)
			return
		}
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage(
			`Send the PDFs as multipart/form-data in the "file" field.`,
		))
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()

	docs, err := leerPDFsDelFormulario(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}

	op := strings.TrimSpace(r.FormValue("op"))
	salida, err := aplicarOperacionDePagina(op, docs, r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}

	if len(docs) == 1 || domain.IsPageInsertion(op) || domain.IsPageLayout(op) {
		avisarPDFA(w, docs[0], salida)
	}
	// Por dónde seguiría la numeración en el siguiente fichero de un expediente.
	if siguiente := domain.SiguienteBates(op, docs[0], camposDe(r, domain.LayerFields)); siguiente != "" {
		w.Header().Set("X-Sytue-Siguiente", siguiente)
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Length", strconv.Itoa(len(salida)))
	// Ni cachés intermedias ni el navegador deben guardar el resultado: puede
	// ser un contrato, y la petición ya lleva la sesión del usuario.
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", `attachment; filename="documento.pdf"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(salida)
}

// leerPDFsDelFormulario abre todos los ficheros del campo «file».
func leerPDFsDelFormulario(r *http.Request) ([]*domain.PDFDoc, error) {
	if r.MultipartForm == nil {
		return nil, httpx.ErrBadRequest.WithMessage(`The PDF is missing ("file" field).`)
	}
	cabeceras := r.MultipartForm.File["file"]
	if len(cabeceras) == 0 {
		return nil, httpx.ErrBadRequest.WithMessage(`The PDF is missing ("file" field).`)
	}
	if len(cabeceras) > maxFicherosPorPeticion {
		return nil, httpx.ErrBadRequest.WithMessage(
			fmt.Sprintf("Too many files in a single request (maximum %d).", maxFicherosPorPeticion),
		)
	}

	// La contraseña llega en el mismo formulario y vale para todos los ficheros de
	// la petición. Si llegan varias, van en su orden: comparar dos versiones, cada
	// una con la suya.
	claves := r.MultipartForm.Value["clave"]
	// Quien ya ha confirmado que acepta invalidar las firmas lo dice aquí; sin
	// esto, un cambio que no se puede anexar a un PDF firmado se rechaza con 409
	// (errorDeDominio) en vez de reescribirlo en silencio.
	invalidar := r.FormValue("invalidar_firmas") == "1" || r.FormValue("invalidar_firmas") == "true"
	docs := make([]*domain.PDFDoc, 0, len(cabeceras))
	for i, ch := range cabeceras {
		var clave string
		if len(claves) > 0 {
			clave = claves[min(i, len(claves)-1)]
		}
		d, err := abrirPDFDeParte(ch, clave)
		if err != nil {
			return nil, err
		}
		if invalidar {
			d.PermitirInvalidarFirmas()
		}
		docs = append(docs, d)
	}
	return docs, nil
}

func abrirPDFDeParte(ch *multipart.FileHeader, clave string) (*domain.PDFDoc, error) {
	datos, err := bytesDeParte(ch)
	if err != nil {
		return nil, err
	}
	d, err := domain.LeerPDFConClave(datos, clave)
	if err != nil {
		return nil, traducirErrorPDF(err, ch.Filename)
	}
	return d, nil
}

// bytesDeParte lee un PDF del formulario, con el tope de siempre.
func bytesDeParte(ch *multipart.FileHeader) ([]byte, error) {
	f, err := ch.Open()
	if err != nil {
		return nil, httpx.ErrBadRequest.WithMessage("One of the files sent could not be read.")
	}
	defer func() { _ = f.Close() }()

	datos, err := io.ReadAll(io.LimitReader(f, domain.MaxPDFBytes+1))
	if err != nil {
		return nil, errPayloadTooLarge
	}
	if int64(len(datos)) > domain.MaxPDFBytes {
		return nil, errPayloadTooLarge
	}
	return datos, nil
}

// traducirErrorPDF convierte los errores del motor en respuestas que la interfaz
// pueda mostrar tal cual. Un PDF cifrado no es «error del servidor»: es algo que
// el usuario puede resolver, y merece decírselo.
//
// CADA CASO LLEVA SU CÓDIGO. La frase está en inglés y no la puede traducir nadie;
// el código sí (`ERRORES` de la web, `erroresPDF` de Fyne). Con los cuatro como
// `bad_request` a secas, «no es un PDF» y «está dañado» se veían iguales.
func traducirErrorPDF(err error, nombre string) error {
	failure := domain.DescribeReadError(err, nombre)
	return httpx.ErrBadRequest.WithMessage(failure.Message).WithCode(failure.Code)
}

// aplicarOperacionDePagina ejecuta la operación pedida sobre los documentos.
func aplicarOperacionDePagina(op string, docs []*domain.PDFDoc, r *http.Request) ([]byte, error) {
	paginas, grados := r.FormValue("paginas"), r.FormValue("grados")
	if domain.IsLayerOperation(op) {
		if len(docs) != 1 {
			return nil, httpx.ErrBadRequest.WithMessage(
				fmt.Sprintf("“%s” works on a single file.", op),
			)
		}
		return aplicarCapa(op, docs[0], r)
	}
	switch op {
	case domain.PageCombination:
		result, err := domain.ApplyPageCombination(r.FormValue("marcadores"), docs...)
		if err != nil {
			return nil, errorDeDominio(err)
		}
		return result, nil

	case "extraer", "borrar", "rotar", domain.PageReversal:
		result, err := domain.ApplyPageOperation(op, paginas, grados, docs...)
		if err != nil {
			return nil, errorDeDominio(err)
		}
		return result, nil

	case domain.PageInsertion, domain.PageReplacement, domain.PageOfContents:
		result, err := domain.ApplyPageInsertion(op, camposDe(r, domain.PageInsertionFields), docs...)
		if err != nil {
			return nil, errorDeDominio(err)
		}
		return result, nil

	case domain.PageInterleave, domain.PageSplit, domain.PageSheets, domain.PagePoster, domain.PagePrint:
		result, err := domain.ApplyPageLayout(op, camposDe(r, domain.PageLayoutFields), docs...)
		if err != nil {
			return nil, errorDeDominio(err)
		}
		return result, nil

	case "":
		return nil, httpx.ErrBadRequest.WithMessage(
			"The op is missing: combinar, insertar, reemplazar, indice, extraer, borrar, rotar, invertir, intercalar, " +
				"partir, varias, poster, imprimir, marca-agua, fondo, numerar, bates, encabezado, pie or quitar-capas.",
		)
	default:
		return nil, httpx.ErrBadRequest.WithMessage(
			fmt.Sprintf("Unknown op: %q.", op),
		)
	}
}

// parsearPaginas convierte «1,3,5-8» en índices 0-based, validando el rango
// contra el documento real. Se conserva el ORDEN dado y se permiten repetidas:
// reordenar es pedir las páginas en otro orden, y duplicar una página es una
// operación legítima.
func parsearPaginas(spec string, total int) ([]int, error) {
	indices, err := domain.ParsePageSelection(spec, total)
	if err != nil {
		return nil, httpx.ErrBadRequest.WithMessage(err.Error())
	}
	return indices, nil
}

func parsearGrados(value string) (int, error) {
	degrees, err := domain.ParsePageRotation(value)
	if err != nil {
		return 0, httpx.ErrBadRequest.WithMessage(err.Error())
	}
	return degrees, nil
}

// aplicarCapa ejecuta las operaciones que SUPERPONEN un texto o un fichero —marca de agua,
// fondo, numeración, corriente o Bates, y encabezado o pie— y la que quita lo superpuesto.
//
// La composición es del motor (`domain.ApplyLayerOperation`), la misma que usan el
// estudio de la bóveda en el navegador y las apps nativas con el Drive privado
// (ADR 0086): aquí solo se leen los campos del formulario.
func aplicarCapa(op string, doc *domain.PDFDoc, r *http.Request) ([]byte, error) {
	var fichero []byte
	if r.MultipartForm != nil && len(r.MultipartForm.File[domain.LayerFile]) > 0 {
		var err error
		if fichero, err = bytesDeParte(r.MultipartForm.File[domain.LayerFile][0]); err != nil {
			return nil, err
		}
		defer clear(fichero)
	}
	out, err := domain.ApplyLayerOperation(op, doc, camposDe(r, domain.LayerFields), fichero)
	if err != nil {
		return nil, errorDeDominio(err)
	}
	return out, nil
}

// camposDe lee del formulario los campos que la operación conoce, y ninguno más.
func camposDe(r *http.Request, nombres []string) map[string]string {
	campos := make(map[string]string, len(nombres))
	for _, n := range nombres {
		campos[n] = r.FormValue(n)
	}
	return campos
}

// posicionDe traduce el nombre de posición que llega del cliente
// (`domain.LayerPosition`): uno desconocido cae en el pie centrado.
func posicionDe(s string) domain.PosicionCapa { return domain.LayerPosition(s) }

// enteroOpcional lee un entero del formulario con valor por defecto y techo.
//
// El suelo es 1 y no un parámetro: los dos campos que pasan por aquí —la página
// desde la que empezar y los dígitos del número— cuentan desde uno, y un suelo
// configurable que siempre vale lo mismo es una opción que no existe.
//
// El techo no se llama `max`: taparía el builtin homónimo dentro de la función y
// cualquier uso posterior de `max(a, b)` aquí fallaría al compilar.
func enteroOpcional(s string, porDefecto, maximo int) (int, error) {
	value, err := domain.ParseOptionalInteger(s, porDefecto, maximo)
	if err != nil {
		return 0, errorDeDominio(err)
	}
	return value, nil
}
