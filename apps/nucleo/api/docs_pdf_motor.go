// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
)

// # El BFF de CertiPDF, en el cliente
//
// La web tiene dos puentes: `pages/api/pdf.ts` para LEER el documento y
// `pages/api/pdf-aplicar.ts` para CAMBIARLO. Los dos hacen lo mismo por debajo —traer el
// fichero de Drive, pasarlo por el motor de Docs y, al cambiar, devolver el resultado a
// Drive— y la app nativa no tiene quién lo haga por ella: lo hace este fichero, con el
// token de la persona.
//
// Lo de leer es UNA llamada genérica ([PDF.Motor]) y no una por operación: son trece
// operaciones que se distinguen por dos campos del formulario, y trece métodos que solo
// cambian una cadena serían trece sitios donde equivocarse en esa cadena. Quien lee
// —`apps/fyne/apps/certipdf`— decodifica la respuesta en sus propios tipos.
//
// Lo de cambiar sí lleva su tabla ([pdfOperaciones]), porque ahí está la decisión
// importante de `pdf-aplicar.ts`: qué se sobrescribe y qué deja SIEMPRE copia.

// PDFParte es un fichero del formulario que no es el documento: la imagen de una firma,
// el XFDF que se importa, el `.p12` con que se firma.
type PDFParte struct {
	// Campo es el nombre del campo multipart que espera el motor (`imagen`, `datos`…).
	Campo  string
	Nombre string
	Datos  []byte
}

// PDFRespuesta es lo que contesta el motor, tal cual: el cuerpo y las cabeceras, que es
// donde comprimir y reconocer dejan su resumen (`X-Sytue-Ahorro`, `X-Sytue-Ocr-Paginas`…).
type PDFRespuesta struct {
	Datos    []byte
	Cabecera http.Header
}

// Motor manda una operación al motor (`/api/v1<ruta>`, p. ej. `/pdf/form`) y devuelve
// la respuesta entera. Un rechazo llega como [*Error], con su código en el cuerpo
// ([PDFPideClave], [PDFMensaje]).
func (p *PDF) Motor(ctx context.Context, ruta string, campos map[string]string, partes []PDFParte, docs ...PDFFichero) (PDFRespuesta, error) {
	if p.drive.data != nil {
		return p.localMotor(ctx, ruta, campos, partes, docs...)
	}
	r, err := formularioPDFCon(ruta, campos, partes, docs...)
	if err != nil {
		return PDFRespuesta{}, err
	}
	resp, err := p.motor.Do(ctx, r)
	if err != nil {
		return PDFRespuesta{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	// Cuatro veces el tope de entrada: combinar veinte documentos da uno más grande que
	// cada uno, y un PNG a ×4 de una página pesa más que el PDF entero.
	datos, err := io.ReadAll(io.LimitReader(resp.Body, 4*PDFMaxBytes))
	return PDFRespuesta{Datos: datos, Cabecera: resp.Header}, err
}

// PDFMaxPNGPorLote es el tope de páginas por lote en PNG del servicio
// compartido: una A4 a ×2 son 8 MiB de mapa de bits mientras se dibuja.
const PDFMaxPNGPorLote = localpdf.MaxPNGViewPages

// Dibujar dibuja un LOTE de páginas («1-4») RASTERIZADAS. Devuelve número de página → imagen, que es
// de quien llama; una página que el motor no supo dibujar no está en el mapa, y el lote sigue.
//
// Es la salida para quien no tiene un motor de SVG con texto detrás: el SVG de
// [PDF.Render] lleva el texto como `<text>`, y el pintor de Fyne no lo dibuja. `escala`
// 1 son 72 ppp, o sea un píxel por punto: para pintar a píxel de dispositivo se pide el
// zoom por la escala de la pantalla.
func (p *PDF) Dibujar(ctx context.Context, doc PDFFichero, paginas string, escala float64, clave string) (map[int]image.Image, error) {
	return p.dibujar(ctx, doc, map[string]string{"paginas": paginas, "clave": clave}, escala)
}

// PDFComoSeVe es lo que quien mira ha elegido ver; a cero, el documento tal cual.
type PDFComoSeVe struct {
	SinComentarios bool
	// LineasFinas: los trazos de la página, a un píxel a cualquier escala.
	LineasFinas bool
}

// DibujarComo es [PDF.Dibujar] como lo ve quien mira.
func (p *PDF) DibujarComo(ctx context.Context, doc PDFFichero, paginas string, escala float64, clave string, como PDFComoSeVe) (map[int]image.Image, error) {
	campos := map[string]string{"paginas": paginas, "clave": clave}
	if como.SinComentarios {
		campos["anotaciones"] = string(localpdf.ComentariosOcultos)
	}
	if como.LineasFinas {
		campos["lineas"] = localpdf.ThinLines
	}
	return p.dibujar(ctx, doc, campos, escala)
}

// DibujarFirmado es [PDF.Dibujar] del documento como estaba al ponerle la firma n, desde uno.
func (p *PDF) DibujarFirmado(ctx context.Context, doc PDFFichero, paginas string, escala float64, clave string, firma int) (map[int]image.Image, error) {
	return p.dibujar(ctx, doc, map[string]string{"paginas": paginas, "clave": clave, "firma": strconv.Itoa(firma)}, escala)
}

func (p *PDF) dibujar(ctx context.Context, doc PDFFichero, campos map[string]string, escala float64) (map[int]image.Image, error) {
	campos["escala"], campos["formato"] = strconv.FormatFloat(escala, 'f', -1, 64), "png"
	if p.drive.data != nil {
		return p.dibujarAqui(ctx, doc, campos)
	}
	r, err := p.Motor(ctx, "/pdf/render", campos, nil, doc)
	if err != nil {
		return nil, err
	}
	var lote struct {
		Paginas map[string]string `json:"paginas"`
	}
	if err := json.Unmarshal(r.Datos, &lote); err != nil {
		return nil, fmt.Errorf("api: el lote de páginas no es JSON: %w", err)
	}
	out := make(map[int]image.Image, len(lote.Paginas))
	for n, b64 := range lote.Paginas {
		i, err := strconv.Atoi(n)
		if err != nil {
			continue
		}
		if img, err := png.Decode(base64.NewDecoder(base64.StdEncoding, strings.NewReader(b64))); err == nil {
			out[i] = img
		}
	}
	return out, nil
}

// PorRuta resuelve la RUTA de Drive con la que se abre CertiPDF («/PDF/contrato.pdf»)
// en su fichero. Es el `resolveEntry` del cliente de Drive de la web, carpeta a carpeta:
// el servicio va por identificador y la página del PDF, por ruta.
//
// Un tramo que no existe es un 404 con la forma de los del servicio, así que quien lo
// recibe lo trata igual que un fichero borrado: la página «no encontrada».
func (p *PDF) PorRuta(ctx context.Context, ruta string) (File, error) {
	if r, ok := p.pathResolver(); ok {
		return r.FileByPath(ctx, ruta)
	}
	tramos := slices.DeleteFunc(strings.Split(ruta, "/"), func(s string) bool { return s == "" })
	if len(tramos) == 0 {
		return File{}, noEsta404(ruta)
	}
	todos, err := p.ficherosEn(ctx, tramos[:len(tramos)-1], ruta)
	if err != nil {
		return File{}, err
	}
	nombre := tramos[len(tramos)-1]
	if i := slices.IndexFunc(todos, func(f File) bool { return f.Name == nombre }); i >= 0 {
		return todos[i], nil
	}
	return File{}, noEsta404(ruta)
}

// PDFsDeCarpeta son los PDF que hay en esa carpeta de Drive, sin los de las que tiene dentro.
func (p *PDF) PDFsDeCarpeta(ctx context.Context, ruta string) ([]File, error) {
	tramos := slices.DeleteFunc(strings.Split(ruta, "/"), func(s string) bool { return s == "" })
	todos, err := p.ficherosEn(ctx, tramos, ruta)
	return slices.DeleteFunc(todos, func(f File) bool { return !esPDF(f.Name) }), err
}

// ficherosEn son los de la carpeta a la que llevan esos tramos desde la raíz.
func (p *PDF) ficherosEn(ctx context.Context, tramos []string, ruta string) ([]File, error) {
	raiz, err := p.drive.Root(ctx)
	if err != nil {
		return nil, err
	}
	carpeta := raiz.ID
	for _, t := range tramos {
		// Las carpetas llegan enteras en la primera página; lo paginado son los ficheros.
		hijos, err := p.drive.Children(ctx, carpeta, "")
		if err != nil {
			return nil, err
		}
		i := slices.IndexFunc(hijos.Folders, func(f Folder) bool { return f.Name == t })
		if i < 0 {
			return nil, noEsta404(ruta)
		}
		carpeta = hijos.Folders[i].ID
	}
	return p.ficheros(ctx, carpeta)
}

func noEsta404(ruta string) error {
	return &Error{Status: http.StatusNotFound, URL: ruta, Body: `{"code":"not_found","message":"The file does not exist."}`}
}

// pdfOperacion es una fila de `OPERACIONES` y de `CAMPO_DATOS` de `pdf-aplicar.ts`: a qué
// endpoint va, qué `op` espera el motor, en qué campo va el JSON de la operación y si
// deja SIEMPRE copia.
type pdfOperacion struct {
	ruta, motor, campoDatos string
	siempreCopia            bool
}

// pdfOperaciones es la tabla de `pdf-aplicar.ts`, fila a fila.
//
// SIEMPRE COPIA lo que no tiene vuelta atrás —censurar destruye contenido, aplanar
// quita los campos, firmar ata el fichero a un momento—: pisar el original ahí sería
// tirar algo que no se recupera. Anotar y rellenar sobrescriben, porque es el MISMO
// documento y Drive guarda la versión anterior en su historial.
var pdfOperaciones = map[string]pdfOperacion{
	"anotar":              {ruta: "/pdf/annotate", motor: "poner", campoDatos: "anotaciones"},
	"borrar-anotacion":    {ruta: "/pdf/annotate", motor: "borrar"},
	"aplanar-anotaciones": {ruta: "/pdf/annotate", motor: "aplanar", siempreCopia: true},
	// Responder NO deja copia: un hilo de revisión se sigue sobre el mismo documento.
	"responder":          {ruta: "/pdf/annotate", motor: "responder"},
	"marcar":             {ruta: "/pdf/annotate", motor: "marcar"},
	"enlaces":            {ruta: "/pdf/annotate", motor: "enlaces", campoDatos: "anotaciones"},
	"cambiar-comentario": {ruta: "/pdf/annotate", motor: "cambiar", campoDatos: "anotaciones"},
	"borrar-trazos":      {ruta: "/pdf/annotate", motor: "goma", campoDatos: "anotaciones"},
	"guardar-censura":    {ruta: "/pdf/annotate", motor: "censura", campoDatos: "anotaciones"},
	"crear-campos":       {ruta: "/pdf/form", motor: "crear", campoDatos: "campos", siempreCopia: true},
	"cambiar-campos":     {ruta: "/pdf/form", motor: "cambiar", campoDatos: "campos"},
	"ordenar-campos":     {ruta: "/pdf/form", motor: "ordenar", campoDatos: "campos"},
	"duplicar-campos":    {ruta: "/pdf/form", motor: "duplicar", campoDatos: "campos"},
	"importar-datos":     {ruta: "/pdf/form", motor: "importar-datos", siempreCopia: true},
	// Traer comentarios es como anotar: el mismo documento con más notas.
	"importar-comentarios": {ruta: "/pdf/form", motor: "importar-comentarios"},
	"rellenar":             {ruta: "/pdf/form", motor: "rellenar", campoDatos: "valores"},
	"aplanar-formulario":   {ruta: "/pdf/form", motor: "aplanar", siempreCopia: true},
	"exportar-formulario":  {ruta: "/pdf/form", motor: "exportar-datos", siempreCopia: true},
	"proteger":             {ruta: "/pdf/protect", motor: "proteger", siempreCopia: true},
	"proteger-certificado": {ruta: "/pdf/protect", motor: "proteger-certificado", siempreCopia: true},
	"desproteger":          {ruta: "/pdf/protect", motor: "desproteger", siempreCopia: true},
	"sanear":               {ruta: "/pdf/protect", motor: "sanear", siempreCopia: true},
	"metadatos":            {ruta: "/pdf/protect", motor: "metadatos", campoDatos: "metadatos"},
	"redactar":             {ruta: "/pdf/protect", motor: "redactar", campoDatos: "areas", siempreCopia: true},
	// Validación a largo plazo: ANEXA al documento firmado, no toca lo firmado, así
	// que sobrescribe como anotar; Drive guarda la versión de antes.
	"validacion":          {ruta: "/pdf/ltv"},
	"firmar":              {ruta: "/pdf/sign", motor: "dibujada", campoDatos: "firma", siempreCopia: true},
	"firmar-certificado":  {ruta: "/pdf/sign", motor: "certificado", campoDatos: "firma", siempreCopia: true},
	"paginas":             {ruta: "/pdf/pages", siempreCopia: true},
	"comprimir":           {ruta: "/pdf/tools", motor: "comprimir", campoDatos: "cambio", siempreCopia: true},
	"recortar":            {ruta: "/pdf/tools", motor: "recortar", siempreCopia: true},
	"tamano":              {ruta: "/pdf/tools", motor: "tamano", siempreCopia: true},
	"grises":              {ruta: "/pdf/tools", motor: "grises", siempreCopia: true},
	"escaneos":            {ruta: "/pdf/tools", motor: "escaneos", siempreCopia: true},
	"resumen-comentarios": {ruta: "/pdf/tools", motor: "resumir-comentarios", siempreCopia: true},
	"archivo":             {ruta: "/pdf/tools", motor: "archivo", siempreCopia: true},
	"imprenta":            {ruta: "/pdf/tools", motor: "imprenta", siempreCopia: true},
	// Una cartera lleva los ficheros tal cual, así que las imágenes de Rutas NO se
	// convierten en página, y cada una va en su carpeta (Carpetas).
	"cartera":          {ruta: "/pdf/tools", motor: "cartera", siempreCopia: true},
	"editar-texto":     {ruta: "/pdf/edit", motor: "texto", campoDatos: "cambios", siempreCopia: true},
	"reemplazar-texto": {ruta: "/pdf/edit", motor: "buscar-reemplazar", siempreCopia: true},
	// Mover una imagen o un texto, o añadir otro, sobrescriben: se hace a pulso, y una copia por cada
	// arrastre llenaría la carpeta.
	"editar-imagen": {ruta: "/pdf/edit", motor: "imagen", campoDatos: "cambio"},
	"poner-imagen":  {ruta: "/pdf/edit", motor: "poner-imagen", campoDatos: "rect"},
	"editar-bloque": {ruta: "/pdf/edit", motor: "bloque", campoDatos: "cambio"},
	"poner-texto":   {ruta: "/pdf/edit", motor: "poner-texto", campoDatos: "cambio"},
	"capas":         {ruta: "/pdf/edit", motor: "capas"},
	"transiciones":  {ruta: "/pdf/edit", motor: "transiciones", campoDatos: "transicion"},
	"escala-pagina": {ruta: "/pdf/edit", motor: "escala-pagina", campoDatos: "escala"},
	"indice":        {ruta: "/pdf/edit", motor: "indice", campoDatos: "marcadores", siempreCopia: true},
	"rotulos":       {ruta: "/pdf/edit", motor: "rotulos", campoDatos: "tramos"},
	"apertura":      {ruta: "/pdf/edit", motor: "apertura", campoDatos: "apertura"},
	// Un destino con nombre no se ve en la página, y quien lo usaba lo sigue usando.
	"cambiar-destino":  {ruta: "/pdf/edit", motor: "cambiar-destino", campoDatos: "cambio"},
	"quitar-acciones":  {ruta: "/pdf/edit", motor: "quitar-acciones", campoDatos: "cambio"},
	"cambiar-articulo": {ruta: "/pdf/edit", motor: "cambiar-articulo", campoDatos: "cambio"},
	// Etiquetar anexa: no se ve en la página ni se pierde nada de lo que había.
	"etiquetar": {ruta: "/pdf/edit", motor: "etiquetar"},
	"etiquetas": {ruta: "/pdf/edit", motor: "etiquetas", campoDatos: "cambios"},
	// Adjuntar y quitar un adjunto sobrescriben, como anotar y borrar una anotación:
	// Drive guarda la versión de antes, y un clip de una página ES una anotación.
	"adjuntar":           {ruta: "/pdf/edit", motor: "adjuntar"},
	"quitar-adjunto":     {ruta: "/pdf/edit", motor: "quitar-adjunto"},
	"poner-multimedia":   {ruta: "/pdf/edit", motor: "poner-multimedia", campoDatos: "rect"},
	"cambiar-multimedia": {ruta: "/pdf/edit", motor: "cambiar-multimedia", campoDatos: "rect"},
	"quitar-multimedia":  {ruta: "/pdf/edit", motor: "quitar-multimedia"},
	// Lo que sale no es un PDF: la copia lleva la extensión de su formato.
	"exportar":      {ruta: "/pdf/edit", motor: "exportar", campoDatos: "exportar", siempreCopia: true},
	"capa-de-texto": {ruta: "/pdf/ocr", motor: "capa", campoDatos: "textos", siempreCopia: true},
	// Reconocer SIEMPRE deja copia: el original escaneado es la prueba.
	"reconocer-texto": {ruta: "/pdf/ocr", motor: "reconocer", siempreCopia: true},
	// Corregirlo, no: ya se trabaja sobre esa copia, y se hace palabra a palabra.
	"corregir-texto": {ruta: "/pdf/ocr", motor: "corregir", campoDatos: "cambios"},
}

// PDFSiempreCopia dice si esa operación deja SIEMPRE un fichero nuevo, pida quien pida
// lo que pida. La interfaz lo avisa ANTES; el cliente no se fía de que lo haya hecho.
func PDFSiempreCopia(op string) bool { return pdfOperaciones[op].siempreCopia }

// PDFCambio es lo que se le pide a [PDF.Aplicar]: el cuerpo de `/api/pdf-aplicar`.
type PDFCambio struct {
	// Op es la operación, con el nombre de la web (`anotar`, `redactar`…).
	Op string
	// Datos es el JSON de la operación; va en el campo que fija la tabla, no en uno que
	// elija quien llama. Nil no manda nada.
	Datos any
	// Campos son los sueltos del formulario (páginas, contraseñas, permisos).
	Campos map[string]string
	// Partes son los ficheros sueltos: la imagen de la firma, el XFDF, el `.p12`.
	Partes []PDFParte
	// Sufijo es la palabra de la copia —«contrato (censurado).pdf»—, ya traducida. Vacía
	// usa el nombre de la operación, como la web.
	Sufijo string
	// Copia pide copia aunque la operación sobrescriba (`destino: 'copia'`).
	Copia bool
	// Extras son los documentos que van DETRÁS del actual al combinar, en su orden.
	Extras []PDFFichero
	// Rutas son los ficheros de Drive que se combinan detrás, en su orden (`rutas`):
	// Aplicar los descarga, convierte las imágenes en página y los pone tras Extras.
	Rutas []string
	// Pegados son los PDF de lo copiado que hay entre Rutas, por el nombre que tienen ahí.
	Pegados map[string][]byte
	// Marcadores son, al combinar, los nombres con los que entran el documento actual y cada
	// una de Rutas (`marcadores`); vacío, sin marcador. Nil no pide ninguno.
	Marcadores []string
	// Carpetas son, para una cartera, la carpeta de cada una de Rutas (`carpetas`);
	// el documento actual y los Extras van en la raíz.
	Carpetas []string
}

// pedido es la operación y el formulario que se le manda.
func (c PDFCambio) pedido(clave string) (pdfOperacion, map[string]string, error) {
	op, ok := pdfOperaciones[c.Op]
	if !ok {
		return op, nil, fmt.Errorf("api: operación de PDF desconocida %q", c.Op)
	}
	campos := maps.Clone(c.Campos)
	if campos == nil {
		campos = map[string]string{}
	}
	if op.motor != "" {
		campos["op"] = op.motor
	}
	campos["clave"] = clave
	if op.campoDatos != "" && c.Datos != nil {
		j, err := json.Marshal(c.Datos)
		if err != nil {
			return op, nil, err
		}
		campos[op.campoDatos] = string(j)
	} else if c.Op == "proteger-certificado" && c.Datos != nil {
		if err := aplicarDatosDeCertificado(campos, c.Datos); err != nil {
			return op, nil, err
		}
	}
	return op, campos, nil
}

// aplicarDatosDeCertificado permite pasar los certificados PEM (públicos) y permisos en
// PDFCambio.Datos (cadena PEM, bytes PEM, mapa o struct JSON) además de en Campos o Partes.
func aplicarDatosDeCertificado(campos map[string]string, datos any) error {
	switch v := datos.(type) {
	case string:
		if campos["certificados"] == "" {
			campos["certificados"] = v
		}
		return nil
	case []byte:
		if campos["certificados"] == "" {
			campos["certificados"] = string(v)
		}
		return nil
	}
	raw, err := json.Marshal(datos)
	if err != nil {
		return err
	}
	var cfg struct {
		Certificados string `json:"certificados"`
		Permisos     string `json:"permisos"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return err
	}
	if campos["certificados"] == "" && cfg.Certificados != "" {
		campos["certificados"] = cfg.Certificados
	}
	if campos["permisos"] == "" && cfg.Permisos != "" {
		campos["permisos"] = cfg.Permisos
	}
	return nil
}

// extension es la de lo que ha salido: la del formato al que se exporta —«zip» si son varias
// imágenes—, la de los datos del formulario («xfdf», «fdf», «json», «csv») o, si no, «pdf».
func (c PDFCambio) extension(sale http.Header) string {
	if c.Op == "exportar-formulario" {
		switch ct := strings.ToLower(strings.TrimSpace(strings.Split(sale.Get("Content-Type"), ";")[0])); ct {
		case "application/vnd.adobe.xfdf":
			return "xfdf"
		case "application/vnd.fdf":
			return "fdf"
		case "application/json":
			return "json"
		case "text/csv":
			return "csv"
		}
		switch f := strings.ToLower(strings.TrimSpace(c.Campos["formato"])); f {
		case "fdf", "json", "csv":
			return f
		default:
			return "xfdf"
		}
	}
	o, es := c.Datos.(pdfoficina.Opciones)
	switch {
	case !es || c.Op != "exportar":
		return extensionPDF
	case sale.Get("Content-Type") == tipoZIP:
		return extensionZIP
	}
	return string(o.Formato)
}

// PDFAplicado es lo que queda tras aplicar: el fichero de Drive donde quedó el resultado
// —el mismo, sobrescrito, o la copia—, sus bytes y las cabeceras del motor.
type PDFAplicado struct {
	Fichero  File
	Copia    bool
	Datos    []byte
	Cabecera http.Header
}

// Aplicar cambia el documento con el motor y deja el resultado en Drive: sobre el
// original o en una copia a su lado, según la tabla. Es `pdf-aplicar.ts` entero.
func (p *PDF) Aplicar(ctx context.Context, original File, doc PDFFichero, clave string, c PDFCambio) (PDFAplicado, error) {
	op, campos, err := c.pedido(clave)
	if err != nil {
		return PDFAplicado{}, err
	}
	extras, cuales, err := p.extrasDeRutas(ctx, original, len(doc.Datos), c)
	if err != nil {
		return PDFAplicado{}, err
	}
	docs := append(append([]PDFFichero{doc}, c.Extras...), extras...)
	// Lo de cada ruta va con ella: la que se salta se lo lleva.
	conSusDatos := func(campo, primero string, suyos []string) error {
		todos := append(make([]string, 0, len(docs)), primero)
		todos = append(todos, make([]string, len(c.Extras))...)
		for _, i := range cuales {
			todos = append(todos, enLaLista(suyos, i))
		}
		j, err := json.Marshal(todos)
		campos[campo] = string(j)
		return err
	}
	if c.Op == "cartera" {
		if err := conSusDatos("carpetas", "", c.Carpetas); err != nil {
			return PDFAplicado{}, err
		}
	}
	if len(c.Marcadores) > 0 {
		if err := conSusDatos("marcadores", c.Marcadores[0], c.Marcadores[1:]); err != nil {
			return PDFAplicado{}, err
		}
	}
	r, err := p.Motor(ctx, op.ruta, campos, c.Partes, docs...)
	if err != nil {
		return PDFAplicado{}, err
	}
	out := PDFAplicado{Copia: op.siempreCopia || c.Copia, Datos: r.Datos, Cabecera: r.Cabecera}
	if out.Copia {
		sufijo := c.Sufijo
		if sufijo == "" {
			sufijo = c.Op
		}
		out.Fichero, err = p.GuardarCopiaComo(ctx, original, sufijo, c.extension(r.Cabecera), r.Datos)
	} else {
		out.Fichero, err = p.drive.ReplaceFile(ctx, original, "application/pdf", bytes.NewReader(r.Datos), int64(len(r.Datos)))
	}
	if err != nil && p.drive.data != nil {
		clear(out.Datos)
		return PDFAplicado{}, err
	}
	return out, err
}

// PDFMaxCombinar es `MAX_COMBINAR`: cada fichero es una descarga entera en memoria, y sin
// tope una combinación podría pedir el Drive completo.
const PDFMaxCombinar = 20

var (
	// ErrPDFDemasiados: una combinación de más de PDFMaxCombinar ficheros.
	ErrPDFDemasiados = errors.New("api: demasiados ficheros para combinar")
	// ErrPDFDescarga: uno de los ficheros de una combinación no se ha podido traer. El
	// error dice CUÁL: con cinco, «no se pudo» a secas obliga a probarlos de uno en uno.
	ErrPDFDescarga = errors.New("api: no se ha podido traer el fichero")
	// ErrPDFImagen: una imagen de la combinación no se ha podido convertir en página.
	ErrPDFImagen = errors.New("api: no se ha podido convertir la imagen")
)

// imagenCombinable es `IMAGENES`: lo que el motor sabe convertir en página.
var imagenCombinable = expresion.Perezosa(`(?i)\.(jpe?g|png|gif|webp|bmp|tiff?)$`)

// extrasDeRutas es el bucle de la combinación de `pdf-aplicar.ts`: cada ruta, en orden,
// descargada de Drive; una imagen, convertida antes en PDF si `convertir` (`op=imagenes-a-pdf`,
// una llamada por imagen para no sacarla de su sitio). El documento actual no se repite, y
// el tamaño se suma sobre la marcha, porque el tope del motor es del cuerpo ENTERO.
//
// `cuales` dice qué ruta es cada uno.
func (p *PDF) extrasDeRutas(ctx context.Context, original File, total int, c PDFCambio) (extras []PDFFichero, cuales []int, err error) {
	convertir := c.Op != "cartera"
	hay := 0
	for _, r := range c.Rutas {
		if strings.TrimSpace(r) != "" {
			hay++
		}
	}
	if hay > PDFMaxCombinar {
		return nil, nil, ErrPDFDemasiados
	}
	for i, ruta := range c.Rutas {
		if ruta = strings.TrimSpace(ruta); ruta == "" {
			continue
		}
		if pegado, es := c.Pegados[ruta]; es {
			if total += len(pegado); total > PDFMaxBytes {
				return nil, nil, fmt.Errorf("%w: %s", ErrPDFGrande, ruta)
			}
			extras, cuales = append(extras, PDFFichero{Nombre: ruta + ".pdf", Datos: pegado}), append(cuales, i)
			continue
		}
		f, err := p.PorRuta(ctx, ruta)
		if err != nil {
			return nil, nil, fmt.Errorf("%w: %s: %w", ErrPDFDescarga, ruta, err)
		}
		if f.ID == original.ID {
			continue
		}
		datos, err := p.Descargar(ctx, f.ID)
		if err != nil {
			return nil, nil, fmt.Errorf("%w: %s: %w", ErrPDFDescarga, ruta, err)
		}
		if total += len(datos); total > PDFMaxBytes {
			return nil, nil, fmt.Errorf("%w: %s", ErrPDFGrande, ruta)
		}
		cuales = append(cuales, i)
		if convertir && imagenCombinable.MatchString(f.Name) {
			r, err := p.Motor(ctx, "/pdf/tools", map[string]string{"op": "imagenes-a-pdf"}, nil, PDFFichero{Nombre: f.Name, Datos: datos})
			if err != nil {
				return nil, nil, fmt.Errorf("%w: %s: %w", ErrPDFImagen, ruta, err)
			}
			extras = append(extras, PDFFichero{Nombre: f.Name + ".pdf", Datos: r.Datos})
			continue
		}
		extras = append(extras, PDFFichero{Nombre: f.Name, Datos: datos})
	}
	return extras, cuales, nil
}

func enLaLista(lista []string, i int) string {
	if i < len(lista) {
		return lista[i]
	}
	return ""
}

// PDFMaxHojasEscaneo es el tope de fotos de un escaneo (`MAX_HOJAS` de `pdf-escanear.ts`).
const PDFMaxHojasEscaneo = 50

// Escanear convierte unas fotos en UN PDF de varias páginas con el motor
// (`op=imagenes-a-pdf`) y lo guarda en la carpeta «PDF» de Drive: es
// `pdf-escanear.ts`. Las fotos van en UNA petición porque un escaneo de diez hojas es UN
// documento; subirlas de una en una dejaría diez PDF sueltos.
func (p *PDF) Escanear(ctx context.Context, fotos []PDFFichero, nombre string) (File, error) {
	datos, err := p.DeImagenes(ctx, fotos)
	if err != nil {
		return File{}, err
	}
	return p.Subir(ctx, nombre, bytes.NewReader(datos), int64(len(datos)))
}

// DeImagenes hace el PDF de unas fotos, sin guardarlo.
func (p *PDF) DeImagenes(ctx context.Context, fotos []PDFFichero) ([]byte, error) {
	if len(fotos) == 0 || len(fotos) > PDFMaxHojasEscaneo {
		return nil, fmt.Errorf("api: un escaneo lleva de 1 a %d fotos", PDFMaxHojasEscaneo)
	}
	hojas := make([]PDFFichero, len(fotos))
	for i, f := range fotos {
		hojas[i] = PDFFichero{Nombre: "hoja-" + strconv.Itoa(i+1), Datos: f.Datos}
	}
	r, err := p.Motor(ctx, "/pdf/tools", map[string]string{"op": "imagenes-a-pdf"}, nil, hojas...)
	return r.Datos, err
}

// DeTexto escribe un texto en un PDF con el motor (`op=texto-a-pdf`), sin guardarlo. `completo`
// es falso si algún carácter no se ha podido escribir y en su sitio hay un «?».
func (p *PDF) DeTexto(ctx context.Context, texto string) (datos []byte, completo bool, err error) {
	r, err := p.Motor(ctx, "/pdf/tools", map[string]string{"op": "texto-a-pdf"}, nil, PDFFichero{Nombre: "texto.txt", Datos: []byte(texto)})
	return r.Datos, err == nil && r.Cabecera.Get("X-Sytue-Letras-Perdidas") == "", err
}

// DePlantilla crea un PDF nuevo desde una plantilla (`op=plantilla`), sin guardarlo.
func (p *PDF) DePlantilla(ctx context.Context, op localpdf.OpcionesPlantilla) ([]byte, error) {
	crudo, err := json.Marshal(op)
	if err != nil {
		return nil, err
	}
	r, err := p.Motor(ctx, "/pdf/tools", map[string]string{"op": "plantilla", "plantilla": string(crudo)}, nil)
	return r.Datos, err
}

// TextoPorPagina extrae el texto limpio de cada página (0-based) con `op=texto-paginas`
// en `/pdf/tools`, para alimentar un índice de texto completo sin descargar el texto rico.
func (p *PDF) TextoPorPagina(ctx context.Context, doc PDFFichero, clave string) ([]string, error) {
	r, err := p.Motor(ctx, "/pdf/tools", map[string]string{"op": "texto-paginas", "clave": clave}, nil, doc)
	if err != nil {
		return nil, err
	}
	var out struct {
		Paginas []string `json:"paginas"`
	}
	if err := json.Unmarshal(r.Datos, &out); err != nil {
		return nil, fmt.Errorf("api: texto por páginas no es JSON: %w", err)
	}
	return out.Paginas, nil
}
