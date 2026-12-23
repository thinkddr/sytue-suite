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
	"io"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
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

// RenderPNG dibuja un LOTE de páginas («1-4») RASTERIZADAS. Devuelve número de página →
// PNG; una página que el motor no supo dibujar no está en el mapa, y el lote sigue.
//
// Es la salida para quien no tiene un motor de SVG con texto detrás: el SVG de
// [PDF.Render] lleva el texto como `<text>`, y el pintor de Fyne no lo dibuja. `escala`
// 1 son 72 ppp, o sea un píxel por punto: para pintar a píxel de dispositivo se pide el
// zoom por la escala de la pantalla.
func (p *PDF) RenderPNG(ctx context.Context, doc PDFFichero, paginas string, escala float64, clave string) (map[int][]byte, error) {
	return p.renderPNG(ctx, doc, map[string]string{"paginas": paginas, "clave": clave}, escala)
}

// RenderPNGSinComentarios es [PDF.RenderPNG] con los comentarios ocultos.
func (p *PDF) RenderPNGSinComentarios(ctx context.Context, doc PDFFichero, paginas string, escala float64, clave string) (map[int][]byte, error) {
	return p.renderPNG(ctx, doc, map[string]string{"paginas": paginas, "clave": clave, "anotaciones": string(localpdf.ComentariosOcultos)}, escala)
}

// RenderPNGFirmado es [PDF.RenderPNG] del documento como estaba al ponerle la firma n, desde uno.
func (p *PDF) RenderPNGFirmado(ctx context.Context, doc PDFFichero, paginas string, escala float64, clave string, firma int) (map[int][]byte, error) {
	return p.renderPNG(ctx, doc, map[string]string{"paginas": paginas, "clave": clave, "firma": strconv.Itoa(firma)}, escala)
}

func (p *PDF) renderPNG(ctx context.Context, doc PDFFichero, campos map[string]string, escala float64) (map[int][]byte, error) {
	campos["escala"], campos["formato"] = strconv.FormatFloat(escala, 'f', -1, 64), "png"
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
	out := make(map[int][]byte, len(lote.Paginas))
	for n, b64 := range lote.Paginas {
		i, err := strconv.Atoi(n)
		if err != nil {
			continue
		}
		png, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			continue
		}
		out[i] = png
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
	"crear-campos":       {ruta: "/pdf/form", motor: "crear", campoDatos: "campos", siempreCopia: true},
	"cambiar-campos":     {ruta: "/pdf/form", motor: "cambiar", campoDatos: "campos"},
	"ordenar-campos":     {ruta: "/pdf/form", motor: "ordenar", campoDatos: "campos"},
	"duplicar-campos":    {ruta: "/pdf/form", motor: "duplicar", campoDatos: "campos"},
	"importar-datos":     {ruta: "/pdf/form", motor: "importar-datos", siempreCopia: true},
	// Traer comentarios es como anotar: el mismo documento con más notas.
	"importar-comentarios": {ruta: "/pdf/form", motor: "importar-comentarios"},
	"rellenar":             {ruta: "/pdf/form", motor: "rellenar", campoDatos: "valores"},
	"aplanar-formulario":   {ruta: "/pdf/form", motor: "aplanar", siempreCopia: true},
	"proteger":             {ruta: "/pdf/protect", motor: "proteger", siempreCopia: true},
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
	"comprimir":           {ruta: "/pdf/tools", motor: "comprimir", siempreCopia: true},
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
	"capa-de-texto":      {ruta: "/pdf/ocr", motor: "capa", campoDatos: "textos", siempreCopia: true},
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
	}
	return op, campos, nil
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
	extras, carpetas, err := p.extrasDeRutas(ctx, original, len(doc.Datos), c.Rutas, c.Carpetas, c.Op != "cartera")
	if err != nil {
		return PDFAplicado{}, err
	}
	docs := append(append([]PDFFichero{doc}, c.Extras...), extras...)
	if c.Op == "cartera" {
		j, err := json.Marshal(append(make([]string, 1+len(c.Extras)), carpetas...))
		if err != nil {
			return PDFAplicado{}, err
		}
		campos["carpetas"] = string(j)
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
		out.Fichero, err = p.GuardarCopia(ctx, original, sufijo, r.Datos)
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
var imagenCombinable = regexp.MustCompile(`(?i)\.(jpe?g|png|gif|webp|bmp|tiff?)$`)

// extrasDeRutas es el bucle de la combinación de `pdf-aplicar.ts`: cada ruta, en orden,
// descargada de Drive; una imagen, convertida antes en PDF si `convertir` (`op=imagenes-a-pdf`,
// una llamada por imagen para no sacarla de su sitio). El documento actual no se repite, y
// el tamaño se suma sobre la marcha, porque el tope del motor es del cuerpo ENTERO.
//
// `carpetas` va en paralelo a `rutas` (la de una cartera), y lo que devuelve en paralelo
// a los ficheros: lo que se salta se lleva su carpeta.
func (p *PDF) extrasDeRutas(ctx context.Context, original File, total int, rutas, carpetas []string, convertir bool) ([]PDFFichero, []string, error) {
	var limpias, suyas []string
	for i, r := range rutas {
		if r = strings.TrimSpace(r); r != "" {
			limpias = append(limpias, r)
			suyas = append(suyas, carpetaDeRuta(carpetas, i))
		}
	}
	if len(limpias) > PDFMaxCombinar {
		return nil, nil, ErrPDFDemasiados
	}
	extras := make([]PDFFichero, 0, len(limpias))
	enCarpetas := make([]string, 0, len(limpias))
	for i, ruta := range limpias {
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
		enCarpetas = append(enCarpetas, suyas[i])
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
	return extras, enCarpetas, nil
}

func carpetaDeRuta(carpetas []string, i int) string {
	if i < len(carpetas) {
		return carpetas[i]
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
	if len(fotos) == 0 || len(fotos) > PDFMaxHojasEscaneo {
		return File{}, fmt.Errorf("api: un escaneo lleva de 1 a %d fotos", PDFMaxHojasEscaneo)
	}
	hojas := make([]PDFFichero, len(fotos))
	for i, f := range fotos {
		hojas[i] = PDFFichero{Nombre: "hoja-" + strconv.Itoa(i+1), Datos: f.Datos}
	}
	r, err := p.Motor(ctx, "/pdf/tools", map[string]string{"op": "imagenes-a-pdf"}, nil, hojas...)
	if err != nil {
		return File{}, err
	}
	return p.Subir(ctx, nombre, bytes.NewReader(r.Datos), int64(len(r.Datos)))
}
