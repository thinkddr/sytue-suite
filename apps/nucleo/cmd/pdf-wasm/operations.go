// SPDX-License-Identifier: Apache-2.0
//go:build js && wasm

package main

import (
	"context"
	"encoding/json"
	"strconv"
	"syscall/js"

	"git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/webport/rpc"
)

// Tope de los campos de una operación (el JSON de anotaciones, valores…): el mismo
// que el motor, con holgura para el resto de campos.
const maxFieldsBytes = pdf.MaxOperationJSONBytes + 64<<10

// documentos traduce JavaScript ↔ la sesión del motor. Los errores del MOTOR (una
// contraseña, un documento firmado) vuelven como valor `{error: {codigo, mensaje}}`
// —el estudio los enseña con su frase—; los del protocolo, como rechazo.
type documentos struct{ session *pdf.DeviceSession }

func newDocumentos() *documentos { return &documentos{session: pdf.NewDeviceSession()} }

func fallo(err error) any {
	f := pdf.DescribeDeviceError(err)
	cuerpo := map[string]any{"codigo": f.Code, "mensaje": f.Message}
	if len(f.Params) > 0 {
		params := make(map[string]any, len(f.Params))
		for k, v := range f.Params {
			params[k] = v
		}
		cuerpo["params"] = params
	}
	return map[string]any{"error": cuerpo}
}

func texto(value js.Value) (string, error) {
	switch value.Type() {
	case js.TypeUndefined:
		return "", nil
	case js.TypeString:
		return value.String(), nil
	default:
		return "", rpc.ErrRejected
	}
}

// campos lee `campos`: un JSON {clave: texto} en bytes, nunca en una cadena que
// acabe en un registro.
func campos(req js.Value) (map[string]string, error) {
	value := req.Get("campos")
	if value.Type() == js.TypeUndefined {
		return map[string]string{}, nil
	}
	raw, err := rpc.BytesArg(value, maxFieldsBytes)
	if err != nil {
		return nil, err
	}
	defer clear(raw)
	out := map[string]string{}
	if json.Unmarshal(raw, &out) != nil {
		return nil, rpc.ErrRejected
	}
	return out, nil
}

func edicion(edit pdf.DeviceEdit) any {
	out := map[string]any{"body": rpc.BytesValue(edit.Data), "content_type": edit.ContentType}
	clear(edit.Data)
	if edit.Archival != "" {
		out["pdfa"] = edit.Archival
	}
	if edit.ImportedFields > 0 {
		out["importados"] = edit.ImportedFields
	}
	if c := edit.Comments; c != nil {
		out["comentarios"] = map[string]any{"nuevos": c.Nuevos, "actualizados": c.Actualizados, "iguales": c.Iguales, "omitidos": c.Omitidos}
	}
	if edit.Report != nil {
		out["informe"] = pdf.FormReportHeader(pdf.FormOperationResult{Report: edit.Report})
	}
	if c := edit.Compression; c != nil {
		out["antes"], out["despues"], out["ahorro"] = c.Antes, c.Despues, c.Ahorro()
	}
	if edit.UnchangedXMP {
		out["xmp"] = true
	}
	if edit.Replacements != nil {
		out["reemplazos"] = *edit.Replacements
	}
	if edit.SubstitutedLetters > 0 {
		out["letras_sustituidas"] = edit.SubstitutedLetters
	}
	if edit.LostLetters {
		out["letras_perdidas"] = true
	}
	if edit.LettersAsText > 0 {
		out["letras_como_texto"] = edit.LettersAsText
	}
	if edit.RemovedImages > 0 {
		out["imagenes_quitadas"] = edit.RemovedImages
	}
	if edit.StillColored != "" {
		out["con_color"] = edit.StillColored
	}
	if edit.NextNumber != "" {
		out["siguiente"] = edit.NextNumber
	}
	if s := edit.Scans; s != nil {
		out["escaneos"] = map[string]any{"escaneadas": s.Scanned, "enderezadas": s.Straightened, "limpias": s.Cleaned}
	}
	return out
}

// cuerpo devuelve bytes que no son un documento (un JSON, un adjunto) y los borra
// de la memoria del módulo en cuanto cruzan.
func cuerpo(data []byte, contentType string) any {
	defer clear(data)
	return map[string]any{"body": rpc.BytesValue(data), "content_type": contentType}
}

func (d *documentos) abrirJS(ctx context.Context, req js.Value) (any, error) {
	raw, err := rpc.BytesArg(req.Get("pdf"), pdf.MaxPDFBytes)
	if err != nil {
		return nil, err
	}
	clave, err := texto(req.Get("clave"))
	if err != nil {
		clear(raw)
		return nil, err
	}
	id, resumen, err := d.session.Open(raw, clave)
	if err != nil {
		clear(raw)
		return fallo(err), nil
	}
	encoded, err := json.Marshal(resumen)
	if err != nil || ctx.Err() != nil {
		d.session.Close(id)
		return nil, rpc.ErrRejected
	}
	defer clear(encoded)
	return map[string]any{"doc": id, "contenido": rpc.BytesValue(encoded)}, nil
}

func (d *documentos) cerrarJS(_ context.Context, req js.Value) (any, error) {
	id, err := texto(req.Get("doc"))
	if err != nil {
		return nil, err
	}
	return d.session.Close(id), nil
}

func (d *documentos) renderJS(ctx context.Context, req js.Value) (any, error) {
	id, err := texto(req.Get("doc"))
	if err != nil {
		return nil, err
	}
	fields, err := campos(req)
	if err != nil {
		return nil, err
	}
	result, err := d.session.Render(ctx, id, fields)
	if err != nil {
		return fallo(err), nil
	}
	defer clear(result.Data)
	return map[string]any{"body": rpc.BytesValue(result.Data), "content_type": result.ContentType}, nil
}

func (d *documentos) anotarJS(_ context.Context, req js.Value) (any, error) {
	id, err := texto(req.Get("doc"))
	if err != nil {
		return nil, err
	}
	autor, err := texto(req.Get("autor"))
	if err != nil {
		return nil, err
	}
	fields, err := campos(req)
	if err != nil {
		return nil, err
	}
	edit, err := d.session.Annotate(id, fields, autor)
	if err != nil {
		return fallo(err), nil
	}
	return edicion(edit), nil
}

func (d *documentos) formularioJS(_ context.Context, req js.Value) (any, error) {
	id, err := texto(req.Get("doc"))
	if err != nil {
		return nil, err
	}
	nombre, err := texto(req.Get("nombre"))
	if err != nil {
		return nil, err
	}
	fields, err := campos(req)
	if err != nil {
		return nil, err
	}
	var datos []byte
	if value := req.Get("datos"); value.Type() != js.TypeUndefined {
		if datos, err = rpc.BytesArg(value, pdf.MaxFormDataBytes(fields["op"])); err != nil {
			return nil, err
		}
		defer clear(datos)
	}
	edit, err := d.session.Form(id, fields, nombre, datos)
	if err != nil {
		return fallo(err), nil
	}
	return edicion(edit), nil
}

// sueltos lee `ficheros`, los que no se han abierto como documento.
func sueltos(req js.Value) ([]pdf.FicheroSuelto, error) {
	lista := req.Get("ficheros")
	if lista.Type() == js.TypeUndefined {
		return nil, nil
	}
	if !lista.InstanceOf(js.Global().Get("Array")) {
		return nil, rpc.ErrRejected
	}
	var ficheros []pdf.FicheroSuelto
	quedan := pdf.MaxPDFBytes
	for i := range lista.Length() {
		f := lista.Index(i)
		suyo, err := texto(f.Get("nombre"))
		if err != nil {
			return ficheros, err
		}
		datos, err := rpc.BytesArg(f.Get("datos"), quedan)
		if err != nil {
			return ficheros, err
		}
		quedan -= len(datos)
		ficheros = append(ficheros, pdf.FicheroSuelto{Nombre: suyo, Datos: datos})
	}
	return ficheros, nil
}

func olvidar(ficheros []pdf.FicheroSuelto) {
	for _, f := range ficheros {
		clear(f.Datos)
	}
}

// crearJS hace un PDF de lo copiado (imágenes o texto en `ficheros`) o desde una plantilla (`op="plantilla"` con `campos`).
func (d *documentos) crearJS(_ context.Context, req js.Value) (any, error) {
	op, err := texto(req.Get("op"))
	if err != nil {
		return nil, err
	}
	if op == "plantilla" {
		fields, err := campos(req)
		if err != nil {
			return nil, err
		}
		edit, err := d.session.CreateTemplate(fields)
		if err != nil {
			return fallo(err), nil
		}
		return edicion(edit), nil
	}
	ficheros, err := sueltos(req)
	defer olvidar(ficheros)
	if err != nil {
		return nil, err
	}
	edit, err := d.session.Create(op, ficheros)
	if err != nil {
		return fallo(err), nil
	}
	return edicion(edit), nil
}

// hojaJS pasa los datos de varios formularios (`ficheros`, sin abrir) a una hoja, o los de una
// hoja (`datos`) al documento abierto.
func (d *documentos) hojaJS(ctx context.Context, req js.Value) (any, error) {
	id, err := texto(req.Get("doc"))
	if err != nil {
		return nil, err
	}
	nombre, err := texto(req.Get("nombre"))
	if err != nil {
		return nil, err
	}
	fields, err := campos(req)
	if err != nil {
		return nil, err
	}
	ficheros, err := sueltos(req)
	defer olvidar(ficheros)
	if err != nil {
		return nil, err
	}
	var hoja []byte
	if value := req.Get("datos"); value.Type() != js.TypeUndefined {
		if hoja, err = rpc.BytesArg(value, pdf.MaxHojaDeDatosBytes); err != nil {
			return nil, err
		}
		defer clear(hoja)
	}
	edit, err := d.session.FormSheet(ctx, id, fields, nombre, ficheros, hoja)
	if err != nil {
		return fallo(err), nil
	}
	return edicion(edit), nil
}

func (d *documentos) paginasJS(_ context.Context, req js.Value) (any, error) {
	lista := req.Get("docs")
	if lista.Type() != js.TypeObject || !lista.InstanceOf(js.Global().Get("Array")) {
		return nil, rpc.ErrRejected
	}
	n := lista.Length()
	if n < 1 || n > pdf.MaxDeviceDocuments {
		return nil, rpc.ErrRejected
	}
	ids := make([]string, 0, n)
	for i := range n {
		id, err := texto(lista.Index(i))
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	fields, err := campos(req)
	if err != nil {
		return nil, err
	}
	// La imagen o el PDF de una marca de agua o un fondo.
	var fichero []byte
	if value := req.Get(pdf.LayerFile); value.Type() != js.TypeUndefined {
		if fichero, err = rpc.BytesArg(value, pdf.MaxLayerFileBytes); err != nil {
			return nil, err
		}
		defer clear(fichero)
	}
	edit, err := d.session.Pages(ids, fields, fichero)
	if err != nil {
		return fallo(err), nil
	}
	return edicion(edit), nil
}

func (d *documentos) herramientaJS(_ context.Context, req js.Value) (any, error) {
	id, err := texto(req.Get("doc"))
	if err != nil {
		return nil, err
	}
	fields, err := campos(req)
	if err != nil {
		return nil, err
	}
	edit, err := d.session.Tool(id, fields)
	if err != nil {
		return fallo(err), nil
	}
	return edicion(edit), nil
}

func (d *documentos) protegerJS(_ context.Context, req js.Value) (any, error) {
	id, err := texto(req.Get("doc"))
	if err != nil {
		return nil, err
	}
	fields, err := campos(req)
	if err != nil {
		return nil, err
	}
	for _, campo := range []string{"certificados", "certificado"} {
		if fields["certificados"] != "" {
			break
		}
		if value := req.Get(campo); value.Type() != js.TypeUndefined {
			raw, err := rpc.BytesArg(value, pdf.MaxOperationFileBytes)
			if err != nil {
				return nil, err
			}
			fields["certificados"] = string(raw)
			clear(raw)
		}
	}
	edit, err := d.session.Protect(id, fields)
	if err != nil {
		return fallo(err), nil
	}
	return edicion(edit), nil
}

func (d *documentos) editarJS(_ context.Context, req js.Value) (any, error) {
	id, err := texto(req.Get("doc"))
	if err != nil {
		return nil, err
	}
	fields, err := campos(req)
	if err != nil {
		return nil, err
	}
	// La imagen nueva o el fichero que se adjunta, con el tope de cada uno.
	var fichero []byte
	if campo, tope := pdf.EditOperationFile(fields["op"]); campo != "" {
		if value := req.Get(campo); value.Type() != js.TypeUndefined {
			if fichero, err = rpc.BytesArg(value, tope); err != nil {
				return nil, err
			}
			defer clear(fichero)
		}
	}
	edit, err := d.session.Edit(id, fields, fichero)
	if err != nil {
		return fallo(err), nil
	}
	return edicion(edit), nil
}

func (d *documentos) compararJS(ctx context.Context, req js.Value) (any, error) {
	lista := req.Get("docs")
	if lista.Type() != js.TypeObject || !lista.InstanceOf(js.Global().Get("Array")) || lista.Length() != 2 {
		return nil, rpc.ErrRejected
	}
	a, err := texto(lista.Index(0))
	if err != nil {
		return nil, err
	}
	b, err := texto(lista.Index(1))
	if err != nil {
		return nil, err
	}
	fields, err := campos(req)
	if err != nil {
		return nil, err
	}
	out, err := d.session.Compare(ctx, a, b, fields)
	if err != nil {
		return fallo(err), nil
	}
	return cuerpo(out, "application/json"), nil
}

func (d *documentos) textoJS(ctx context.Context, req js.Value) (any, error) {
	id, err := texto(req.Get("doc"))
	if err != nil {
		return nil, err
	}
	out, err := d.session.Text(ctx, id)
	if err != nil {
		return fallo(err), nil
	}
	return cuerpo(out, "application/json"), nil
}

func (d *documentos) verificarJS(_ context.Context, req js.Value) (any, error) {
	id, err := texto(req.Get("doc"))
	if err != nil {
		return nil, err
	}
	out, err := d.session.Verify(id)
	if err != nil {
		return fallo(err), nil
	}
	return cuerpo(out, "application/json"), nil
}

func (d *documentos) adjuntoJS(_ context.Context, req js.Value) (any, error) {
	id, err := texto(req.Get("doc"))
	if err != nil {
		return nil, err
	}
	nombre, err := texto(req.Get("nombre"))
	if err != nil {
		return nil, err
	}
	multimedia, err := texto(req.Get("multimedia")) // el de un recuadro de una página
	if err != nil {
		return nil, err
	}
	fields := map[string]string{"nombre": nombre, "multimedia": multimedia}
	if c := req.Get("cual"); c.Type() == js.TypeNumber {
		fields["cual"] = strconv.Itoa(c.Int())
	}
	out, err := d.session.Attachment(id, fields)
	if err != nil {
		return fallo(err), nil
	}
	// Siempre como bytes opacos: el tipo que declara el documento no decide nada.
	return cuerpo(out, "application/octet-stream"), nil
}

// certificadoJS abre con el certificado de la persona un PDF cifrado para él
// (Adobe.PubSec) y devuelve la ficha que después va como `clave` al abrirlo: el
// `.p12` (o los dos PEM) y su contraseña no salen del dispositivo, ni se guardan.
func (d *documentos) certificadoJS(_ context.Context, req js.Value) (any, error) {
	raw, err := rpc.BytesArg(req.Get("pdf"), pdf.MaxPDFBytes)
	if err != nil {
		return nil, err
	}
	defer clear(raw)
	files := map[string][]byte{}
	// El certificado y su clave no se quedan en la memoria del motor.
	defer func() {
		for _, b := range files {
			clear(b)
		}
	}()
	for _, campo := range []string{"pkcs12", "certificado", "clave_priv"} {
		value := req.Get(campo)
		if value.Type() == js.TypeUndefined {
			continue
		}
		b, err := rpc.BytesArg(value, pdf.MaxOperationFileBytes)
		if err != nil {
			return nil, err
		}
		files[campo] = b
	}
	claveP12, err := texto(req.Get("clave_p12"))
	if err != nil {
		return nil, err
	}
	ficha, err := pdf.UnlockWithCertificate(raw, files, map[string]string{"clave_p12": claveP12})
	if err != nil {
		f := pdf.DescribeUnlockError(err, "PDF")
		return map[string]any{"error": map[string]any{"codigo": f.Code, "mensaje": f.Message}}, nil
	}
	return map[string]any{"clave": ficha}, nil
}

// firmaJS dibuja el recuadro visible de una firma del dispositivo. Aquí no entra ni
// el documento ni la clave: el nombre, la fecha, la rúbrica y dónde va.
func firmaJS(_ context.Context, req js.Value) (any, error) {
	raw, err := rpc.BytesArg(req.Get("campos"), maxFieldsBytes)
	if err != nil {
		return nil, err
	}
	defer clear(raw)
	var s pdf.DeviceSignature
	if json.Unmarshal(raw, &s) != nil {
		return nil, rpc.ErrRejected
	}
	objetos, err := s.Objects()
	if err != nil {
		return fallo(err), nil
	}
	out := make([]any, len(objetos))
	for i, o := range objetos {
		out[i] = rpc.BytesValue(o)
	}
	return map[string]any{"objetos": out}, nil
}
