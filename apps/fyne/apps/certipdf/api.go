// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Las etiquetas JSON de este fichero NO siguen la convención de la casa, y es a
// propósito: son las que el motor manda y espera. `Permisos` y `Huella` van en
// PascalCase y el resto en snake_case porque así las escribe el servicio.
// Renombrarlas para contentar al linter rompería el trato con el BFF en silencio —el
// campo llegaría vacío, no habría error—, así que se silencia el linter y no el
// protocolo.
//
//nolint:tagliatelle // las etiquetas son las del motor, no nuestras: ver arriba
package certipdf

import (
	"math"
	"sort"
	"strconv"
	"strings"

	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

/*
Los tipos que cruzan la frontera con el BFF (`/api/pdf` y `/api/pdf-aplicar`), portados
de `apps/frontend/packages/office/src/pdf/api.ts`.

Las etiquetas JSON son las de la web PORQUE ES EL MISMO SERVICIO: el motor contesta
`solo_lectura`, `cubre_todo` y `tamano_bytes`, y renombrarlas aquí sería hablar otro
idioma con el mismo interlocutor.
*/

// Rect es un rectángulo del PDF, `[x0 y0 x1 y1]`. Se escribe como vector y no como
// estructura porque es lo que el motor manda y recibe, y traducir en cada frontera es
// donde se cuelan los ejes cambiados.
type Rect = [4]float64

// Pagina es una página tal y como la describe el motor.
type Pagina struct {
	Numero   int     `json:"numero"`
	Ancho    float64 `json:"ancho"`
	Alto     float64 `json:"alto"`
	Rotacion int     `json:"rotacion"`
	// Caja es lo que se ve de la página, ordenado [x0 y0 x1 y1]: la CropBox recortada a la
	// MediaBox, o la MediaBox si no hay. Es lo que mide el render.
	Caja Rect `json:"caja"`
	// Extracto son las primeras palabras. Vacío: la página no tiene texto. Nil: el motor
	// no llegó a leerla —abrir no espera a leerlas todas—, que NO es lo mismo.
	Extracto *string `json:"extracto,omitempty"`
	// Transicion es cómo entra al presentar; nil, de golpe.
	Transicion *motor.Transicion `json:"transicion,omitempty"`
	// Cajas son las que tiene puestas —«recorte», «corte», «sangrado», «arte»—, con sus nombres
	// de `CAJAS_DE_PAGINA` de la web.
	Cajas map[string]Rect `json:"cajas,omitempty"`
	// Escala es la relación 1:Escala principal declarada en el /VP de la página; 0 si no lleva.
	Escala float64 `json:"escala,omitempty"`
	// Escalas son todas las zonas /VP de medición declaradas en la página.
	Escalas []motor.ViewportDeMedida `json:"escalas,omitempty"`
}

// comoLaOtra dice si se ve del mismo tamaño y del mismo lado.
func (p Pagina) comoLaOtra(q Pagina) bool {
	return p.Ancho == q.Ancho && p.Alto == q.Alto && p.Rotacion == q.Rotacion && p.Caja == q.Caja
}

// AnotacionLeida es una anotación que ya está en el documento.
type AnotacionLeida struct {
	Pagina int    `json:"pagina"`
	Tipo   string `json:"tipo"`
	Rect   Rect   `json:"rect"`
	Texto  string `json:"texto,omitempty"`
	Autor  string `json:"autor,omitempty"`
	Fecha  string `json:"fecha,omitempty"`
	// Cuando es la misma fecha en ISO 8601; vacía, no se entiende.
	Cuando string      `json:"cuando,omitempty"`
	Color  *[3]float64 `json:"color,omitempty"`
	// Puntos son los de una línea, una polilínea o un polígono, y Grosor, el de su trazo.
	Puntos [][2]float64 `json:"puntos,omitempty"`
	Grosor float64      `json:"grosor,omitempty"`
	// Bloqueado: quien lo puso no deja moverlo ni cambiarle el aspecto. SoloLectura: ni soltarlo.
	Bloqueado   bool `json:"bloqueado,omitempty"`
	SoloLectura bool `json:"solo_lectura,omitempty"`
	// Opacidad va de 0 a 1; cero, no deja ver lo de debajo. Relleno es el color de dentro, el de
	// las puntas de una línea o el fondo de un texto, y Nube, lo que se riza el borde de una forma
	// cerrada, hasta 2.
	Opacidad float64     `json:"opacidad,omitempty"`
	Relleno  *[3]float64 `json:"relleno,omitempty"`
	Guiones  []float64   `json:"guiones,omitempty"`
	Nube     float64     `json:"nube,omitempty"`
	Puntas   *[2]string  `json:"puntas,omitempty"`
	// Tamano y Alineacion son los de la letra de un cuadro de texto: 0 izquierda, 1 centro, 2
	// derecha.
	Tamano     float64 `json:"tamano,omitempty"`
	Alineacion int     `json:"alineacion,omitempty"`
	// RespuestaA es el índice, en esta misma lista, del comentario al que contesta
	// (/IRT). Nil si no contesta a ninguno.
	RespuestaA *int `json:"respuesta_a,omitempty"`
	// Grupo: no le contesta, va con él. Los han agrupado, o es el tachado de un texto que se
	// reemplaza.
	Grupo bool `json:"grupo,omitempty"`
	// Estado es el de revisión (/State), en INGLÉS porque es lo que lee Acrobat.
	Estado string `json:"estado,omitempty"`
	// VistoPor son quienes le han puesto la marca de visto: es de cada uno, y no una decisión.
	VistoPor []string `json:"visto_por,omitempty"`
}

// Campo es un campo de formulario del documento.
type Campo struct {
	Nombre       string   `json:"nombre"`
	Etiqueta     string   `json:"etiqueta,omitempty"`
	Tipo         string   `json:"tipo"`
	Valor        string   `json:"valor,omitempty"`
	Opciones     []string `json:"opciones,omitempty"`
	Pagina       int      `json:"pagina"`
	Rect         Rect     `json:"rect"`
	Obligatorio  bool     `json:"obligatorio"`
	SoloLectura  bool     `json:"solo_lectura"`
	VariasLineas bool     `json:"varias_lineas,omitempty"`
	Contrasena   bool     `json:"contrasena,omitempty"`
	// Multiple: lista que admite varias opciones; Valor son las elegidas, una por línea.
	Multiple bool `json:"multiple,omitempty"`
	// Editable: desplegable en el que también se escribe un valor que no está en la lista.
	Editable bool `json:"editable,omitempty"`
	// MaxLongitud son las letras que caben (0, las que sean) y Peine, que cada una va en su
	// casilla.
	MaxLongitud int  `json:"max_longitud,omitempty"`
	Peine       bool `json:"peine,omitempty"`
	// SinCorrector: quien hizo el formulario no quiere que se revise la ortografía.
	SinCorrector bool `json:"sin_corrector,omitempty"`
	// Alineacion es 0, 1 o 2: a la izquierda, en medio o a la derecha.
	Alineacion int `json:"alineacion,omitempty"`
	// EstadoActivado es el valor de una casilla marcada.
	EstadoActivado string `json:"estado_activado,omitempty"`
	// Sitios son los de la página en los que está: uno por casilla.
	Sitios []SitioDeCampo `json:"sitios,omitempty"`
	// Ocultos son los que no se ven hasta que un botón los enseñe.
	Ocultos []SitioDeCampo `json:"ocultos,omitempty"`
	// Calculado: su valor sale de otros campos y el motor lo recalcula al rellenar.
	Calculado bool `json:"calculado,omitempty"`
	// PorDefecto es su /DV: lo que deja «Restablecer». Sin él, vacío.
	PorDefecto string `json:"por_defecto,omitempty"`
	// Restablece, en un botón, es su acción ResetForm.
	Restablece *Restablecimiento `json:"restablece,omitempty"`
	// Formato es lo que piden los guiones del campo: con qué se enseña un ejemplo y
	// se avisa al vuelo. Al guardar decide el motor.
	Formato *FormatoCampo `json:"formato,omitempty"`
	// FormatoPuesto y Cuenta son esos guiones como se eligen en sus propiedades.
	FormatoPuesto *motor.FormatoPuesto `json:"formato_puesto,omitempty"`
	Cuenta        *motor.CuentaDeCampo `json:"cuenta,omitempty"`
	// Codigo es el código de barras que dibuja, si es uno.
	Codigo *motor.CodigoDeCampo `json:"codigo,omitempty"`
	// Firma, en un campo de firma: si ya está firmado y lo que pide quien hizo el
	// formulario (sus motivos, certificar, el sello).
	Firma *FirmaDelCampo `json:"firma,omitempty"`
}

// SitioDeCampo es el `SitioDeCampo` del motor: dónde está un campo y cómo se escribe ahí.
type SitioDeCampo struct {
	Pagina int  `json:"pagina"`
	Rect   Rect `json:"rect"`
	// Orden es su turno con el tabulador en todo el documento.
	Orden int `json:"orden"`
	// Valor es el que marca ESTE sitio de una casilla o de un grupo de opciones, Marcado, si
	// ahora lo está, y Opcion, el nombre de su opción si no es Valor.
	Valor   string `json:"valor,omitempty"`
	Marcado bool   `json:"marcado,omitempty"`
	Opcion  string `json:"opcion,omitempty"`
	// Marca es su dibujo: «uve», «circulo», «aspa», «rombo», «cuadrado» o «estrella».
	Marca string `json:"marca,omitempty"`
	// Tamano es el de su letra en puntos; 0, el que quepa. Fuente, Negrita, Cursiva, Remate y
	// AnchoFijo salen del /DA del campo.
	Tamano    float64 `json:"tamano,omitempty"`
	Fuente    string  `json:"fuente,omitempty"`
	Negrita   bool    `json:"negrita,omitempty"`
	Cursiva   bool    `json:"cursiva,omitempty"`
	Remate    bool    `json:"remate,omitempty"`
	AnchoFijo bool    `json:"ancho_fijo,omitempty"`
	// Color, Fondo y Borde van como «#rrggbb»; sin Fondo, el del papel.
	Color string `json:"color,omitempty"`
	Fondo string `json:"fondo,omitempty"`
	Borde string `json:"borde,omitempty"`
	// Giro son los grados que está girado respecto a la página, contra el reloj.
	Giro int `json:"giro,omitempty"`
	// Rotulo es el texto de un botón, si no enseña una imagen, y Accion, lo que hace al
	// pulsarlo.
	Rotulo *string              `json:"rotulo,omitempty"`
	Accion *motor.AccionDeBoton `json:"accion,omitempty"`
	// Imagen es dónde va la de un campo de imagen.
	Imagen *motor.HuecoDeImagen `json:"imagen,omitempty"`
}

// FirmaDelCampo es el `FirmaDelCampo` del motor: lo que la interfaz necesita para
// ofrecer firmar en el campo como lo pidió quien hizo el formulario.
type FirmaDelCampo struct {
	Firmado bool `json:"firmado"`
	// Motivos son los que ofrece el formulario; con MotivoFijo, solo vale uno de ellos.
	Motivos    []string `json:"motivos,omitempty"`
	MotivoFijo bool     `json:"motivo_fijo,omitempty"`
	// Certifica es el /P del /MDP que pide: 1 a 3 certifica, -1 es firmar sin
	// certificar y 0, que lo decide quien firma.
	Certifica  int  `json:"certifica,omitempty"`
	ExigeSello bool `json:"exige_sello,omitempty"`
	// Bloquea: firmar el campo deja de solo lectura otros campos (su /Lock).
	Bloquea bool `json:"bloquea,omitempty"`
}

// Restablecimiento es la acción ResetForm: los campos que nombra (todos si no nombra
// ninguno) o, con Excepto, todos menos esos. Un nombre abarca a sus descendientes.
type Restablecimiento struct {
	Campos  []string `json:"campos,omitempty"`
	Excepto bool     `json:"excepto,omitempty"`
}

// FormatoCampo es `FormatoCampo` de api.ts: lo que un campo pide, leído de sus
// guiones por el motor. Admite es necesaria, no suficiente (un 31 de febrero la cumple).
type FormatoCampo = motor.FormatoCampo

// FirmaLeida es lo que una firma DECLARA. Nada de esto está verificado: ver el
// comentario de paquete, punto 1.
type FirmaLeida struct {
	Nombre string `json:"nombre,omitempty"`
	Motivo string `json:"motivo,omitempty"`
	Lugar  string `json:"lugar,omitempty"`
	Fecha  string `json:"fecha,omitempty"`
	Campo  string `json:"campo,omitempty"`
	// CubreTodo dice si la firma abarca el fichero entero. Es el único dato de una
	// firma que esta vista puede afirmar sin verificar nada, porque sale de la
	// estructura del fichero y no de la criptografía.
	CubreTodo bool `json:"cubre_todo"`
}

// Permisos son los del documento, tal y como los declara su diccionario de cifrado.
type Permisos struct {
	Imprimir            bool `json:"Imprimir"`
	Modificar           bool `json:"Modificar"`
	Copiar              bool `json:"Copiar"`
	Anotar              bool `json:"Anotar"`
	RellenarCampos      bool `json:"RellenarCampos"`
	Accesibilidad       bool `json:"Accesibilidad"`
	Ensamblar           bool `json:"Ensamblar"`
	ImprimirEnAlta      bool `json:"ImprimirEnAlta"`
	SoloConClaveDeDueno bool `json:"SoloConClaveDeDueno"`
}

// Huella son los metadatos del documento.
type Huella struct {
	Autor       string `json:"Autor"`
	Creador     string `json:"Creador"`
	Productor   string `json:"Productor"`
	Titulo      string `json:"Titulo"`
	Asunto      string `json:"Asunto"`
	Palabras    string `json:"Palabras"`
	Creado      string `json:"Creado"`
	Modificado  string `json:"Modificado"`
	ConXMP      bool   `json:"ConXMP"`
	ConAdjuntos bool   `json:"ConAdjuntos"`
	ConJS       bool   `json:"ConJS"`
	ParaLaWeb   bool   `json:"ParaLaWeb"`
	Idioma      string `json:"Idioma"`
	// Propias son las que alguien le puso con su nombre, por orden alfabético.
	Propias []motor.Propiedad `json:"Propias"`
}

// Marcador es una entrada del índice del documento (/Outlines).
type Marcador struct {
	Titulo string `json:"titulo"`
	// Pagina es 0-based; -1 si no va a ninguna de este documento.
	Pagina  int  `json:"pagina"`
	Nivel   int  `json:"nivel"`
	Abierto bool `json:"abierto,omitempty"`
	// Altura es a cuántos puntos del borde de arriba de la página lleva, como se ve.
	Altura *float64 `json:"altura,omitempty"`
	// Nombrado es el ID del destino con nombre por el que lleva: así no lo pierde al guardar.
	Nombrado string `json:"nombrado,omitempty"`
	// Color es `#rrggbb`; vacío es el de siempre.
	Color   string `json:"color,omitempty"`
	Negrita bool   `json:"negrita,omitempty"`
	Cursiva bool   `json:"cursiva,omitempty"`
	// Web es la dirección que abre, y Hace, qué otra acción lleva: no se ejecutan aquí.
	Web  string `json:"web,omitempty"`
	Hace string `json:"hace,omitempty"`
	// Era es cuál era en el documento, contando desde uno: lo que no se cambia se guarda como estaba.
	Era int `json:"era,omitempty"`
	// clave lo distingue mientras se edita.
	clave int
}

// Enlace es una zona pulsable de una página.
type Enlace struct {
	Pagina int  `json:"pagina"`
	Rect   Rect `json:"rect"`
	// URL es externa y YA viene filtrada por el servidor (solo http/https/mailto).
	URL string `json:"url,omitempty"`
	// Destino es la página 0-based de destino; -1 si el enlace es externo.
	Destino int `json:"destino"`
	// Nombrado es el destino con nombre por el que va, si lo hace por uno.
	Nombrado motor.IDDeDestino `json:"nombrado,omitempty"`
}

// Adjunto es un fichero incrustado en el PDF (una factura electrónica lleva su XML así).
type Adjunto struct {
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion,omitempty"`
	TamanoBytes int64  `json:"tamano_bytes"`
	// Tipo es el MIME que DECLARA el documento: informativo, no decide cómo se sirve.
	Tipo string `json:"tipo,omitempty"`
	// Pagina es donde está pegado, o -1 si cuelga del documento entero.
	Pagina int `json:"pagina"`
	// Carpeta y Valores son de una cartera PDF: la ruta de su carpeta («» en la raíz) y
	// lo que dice de él cada columna, por su clave en [Portfolio].Columnas.
	Carpeta string            `json:"carpeta,omitempty"`
	Valores map[string]string `json:"valores,omitempty"`
	// Cual es cuál de los que se llaman igual (0, el primero): en una cartera puede
	// haber un «informe.pdf» en cada carpeta. Con el nombre, pide este y no otro.
	Cual int `json:"cual,omitempty"`
}

// ColumnaPortfolio es una columna de la lista de una cartera PDF.
type ColumnaPortfolio struct {
	Clave  string `json:"clave"`
	Nombre string `json:"nombre"`
	// Tipo: «texto», «fecha» y «numero» son del documento; «nombre», «descripcion»,
	// «modificado», «creado», «tamano» y «comprimido», del fichero.
	Tipo string `json:"tipo"`
}

// Portfolio es una cartera PDF (`/Collection`): un PDF cuyo contenido son los ficheros
// que lleva dentro y cuya página es una portada. Es el `Portfolio` de `api.ts`.
type Portfolio struct {
	// Vista: «detalles», «iconos» u «oculta» (se abre el documento inicial).
	Vista string `json:"vista"`
	// Inicial e InicialCual son el Nombre y el Cual del adjunto que se abre al empezar.
	Inicial     string             `json:"inicial,omitempty"`
	InicialCual int                `json:"inicial_cual,omitempty"`
	Columnas    []ColumnaPortfolio `json:"columnas"`
	// Carpetas son todas, la raíz («») la primera; también las vacías.
	Carpetas []string `json:"carpetas"`
}

// Contenido es lo que devuelve `op: contenido`: todo lo que la pantalla necesita saber
// del documento sin haber dibujado ni una página.
type Contenido struct {
	Paginas []Pagina   `json:"paginas"`
	Total   int        `json:"total"`
	Indice  []Marcador `json:"indice"`
	Enlaces []Enlace   `json:"enlaces"`
	// Direcciones son las escritas en el texto que no llevan enlace: se pulsan igual, pero
	// no son del documento y no se cambian.
	Direcciones []Enlace  `json:"direcciones"`
	Adjuntos    []Adjunto `json:"adjuntos"`
	// Multimedia son los vídeos, los sonidos y los modelos 3D de las páginas.
	Multimedia []motor.Multimedia `json:"multimedia"`
	// Portfolio solo lo trae una cartera PDF: cómo enseñar sus adjuntos.
	Portfolio   *Portfolio       `json:"portfolio,omitempty"`
	Anotaciones []AnotacionLeida `json:"anotaciones"`
	Campos      []Campo          `json:"campos"`
	// XFA es la clase de formulario XFA: en uno «dinamico» las páginas las genera el
	// lector y Campos son los de su plantilla. Vacío si no es XFA.
	XFA      string       `json:"xfa,omitempty"`
	Firmas   []FirmaLeida `json:"firmas"`
	Cifrado  bool         `json:"cifrado"`
	Permisos Permisos     `json:"permisos"`
	Huella   Huella       `json:"huella"`
	// Rotulos es cómo se llaman las páginas, si no es por su número.
	Rotulos *motor.RotulosDelDocumento `json:"rotulos,omitempty"`
	// Apertura es cómo pide abrirse, si lo pide.
	Apertura *motor.VistaInicial `json:"apertura,omitempty"`
	// Destinos son cuántos con nombre tiene.
	Destinos int `json:"destinos,omitempty"`
	// Articulos, cuántos.
	Articulos int `json:"articulos,omitempty"`
}

// AnotacionNueva es una anotación que se pide poner (`op: anotar`): el `AnotacionNueva`
// de `api.ts`, con los mismos campos opcionales.
type AnotacionNueva struct {
	Pagina  int            `json:"pagina"`
	Tipo    string         `json:"tipo"`
	Rect    *Rect          `json:"rect,omitempty"`
	Cuadros []Rect         `json:"cuadros,omitempty"`
	Trazos  [][][2]float64 `json:"trazos,omitempty"`
	Puntos  [][2]float64   `json:"puntos,omitempty"`
	Color   [3]float64     `json:"color"`
	// ColorInterior es el relleno de una forma cerrada. Nil: sin relleno.
	ColorInterior *[3]float64 `json:"color_interior,omitempty"`
	Opacidad      float64     `json:"opacidad"`
	Grosor        float64     `json:"grosor"`
	Texto         string      `json:"texto,omitempty"`
	Autor         string      `json:"autor,omitempty"`
	Tamano        float64     `json:"tamano,omitempty"`
	Etiqueta      string      `json:"etiqueta,omitempty"`
	// Imagen es el fichero de un sello que es una imagen; su nombre va en Texto.
	Imagen []byte `json:"imagen,omitempty"`
	// Escala es la del plano que se mide, 1:Escala; el motor escribe la medida.
	Escala float64 `json:"escala,omitempty"`
	// Decimal es el separador decimal del idioma activo («,» o «.») para las medidas.
	Decimal string `json:"decimal,omitempty"`
	// Altura es la de un volumen, de verdad y en metros.
	Altura float64 `json:"altura,omitempty"`
	// Los demás son los de AnotacionLeida. Borde es el grosor del de un texto o una forma cerrada,
	// que pueden no llevarlo: 0.
	Guiones    []float64  `json:"guiones,omitempty"`
	Nube       float64    `json:"nube,omitempty"`
	Puntas     *[2]string `json:"puntas,omitempty"`
	Borde      *float64   `json:"borde,omitempty"`
	Alineacion int        `json:"alineacion,omitempty"`
}

// ColorARGB es `colorARGB`: `#rrggbb` → componentes de 0 a 1, que es como el PDF
// guarda el color.
func ColorARGB(hex string) [3]float64 {
	n, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	if err != nil {
		return [3]float64{}
	}
	return [3]float64{float64(n>>16&255) / 255, float64(n>>8&255) / 255, float64(n&255) / 255}
}

// Fragmento es un trozo de texto con su posición, en coordenadas del PDF.
type Fragmento struct {
	Texto  string  `json:"texto"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Tamano float64 `json:"tamano"`
}

/* --------------------------------------------------------------------------
 * Coordenadas
 *
 * El render entrega la página en coordenadas de SVG —origen arriba-izquierda, Y hacia
 * abajo, y ya con /Rotate aplicado—; el motor de anotaciones espera las del PDF —origen
 * abajo-izquierda, sin rotar—. Convertir mal es el fallo que deja el resaltado media
 * página más arriba, así que la vuelta se escribe UNA vez y se usa en todos los sitios.
 *
 * Es traducción literal de `aPDF`/`aSVG` en `pdf/api.ts`: el mismo documento se anota
 * desde el navegador y desde aquí, y dos conversiones que no coincidan ponen la misma
 * marca en dos sitios distintos.
 * ------------------------------------------------------------------------ */

// APDF pasa de coordenadas del SVG dibujado a coordenadas del PDF.
func APDF(p Pagina, sx, sy float64) (float64, float64) {
	x0, y0, x1, y1 := p.Caja[0], p.Caja[1], p.Caja[2], p.Caja[3]
	switch p.Rotacion {
	case 90:
		return sy + x0, sx + y0
	case 180:
		return x1 - sx, sy + y0
	case 270:
		return x1 - sy, y1 - sx
	}
	return sx + x0, y1 - sy
}

// ASVG pasa de coordenadas del PDF a las del SVG dibujado. Es la inversa exacta de
// [APDF], y `TestLasCoordenadasVanYVuelven` lo comprueba en las cuatro rotaciones.
func ASVG(p Pagina, px, py float64) (float64, float64) {
	x0, y0, x1, y1 := p.Caja[0], p.Caja[1], p.Caja[2], p.Caja[3]
	switch p.Rotacion {
	case 90:
		return py - y0, px - x0
	case 180:
		return x1 - px, py - y0
	case 270:
		return y1 - py, x1 - px
	}
	return px - x0, y1 - py
}

// CajaSVG es un rectángulo ya en coordenadas del SVG dibujado.
type CajaSVG struct{ X, Y, Ancho, Alto float64 }

// RectEnSVG pasa un rectángulo del PDF a caja del SVG.
func RectEnSVG(p Pagina, r Rect) CajaSVG {
	ax, ay := ASVG(p, r[0], r[1])
	bx, by := ASVG(p, r[2], r[3])
	return CajaSVG{
		X:     math.Min(ax, bx),
		Y:     math.Min(ay, by),
		Ancho: math.Abs(bx - ax),
		Alto:  math.Abs(by - ay),
	}
}

/* -------------------------------------------------------------------------- */

// Tramo es un trozo del documento con su título, listo para `op: extraer`.
type Tramo struct {
	Titulo string
	Rango  string
}

// TramosDelIndice son los tramos en que el índice parte el documento.
//
// Cada marcador de primer nivel abre un tramo y el siguiente lo cierra; el último llega
// al final. Es «dividir por marcadores» de Foxit, y sale entero de dos cosas que ya
// existen —el índice leído y extraer un rango—, así que no necesita endpoint propio.
//
// Portado de `tramosDelIndice` con su test (`tramos.test.ts`) traído entero: es
// aritmética de bordes, que es donde falla sola.
func TramosDelIndice(indice []Marcador, total int) []Tramo {
	// Los que no dicen a qué página van no pueden abrir un tramo, y un subcapítulo
	// partiría el capítulo por la mitad.
	capitulos := make([]Marcador, 0, len(indice))
	for _, m := range indice {
		if m.Nivel == 0 && m.Pagina >= 0 {
			capitulos = append(capitulos, m)
		}
	}
	out := make([]Tramo, 0, len(capitulos))
	for i, m := range capitulos {
		desde := m.Pagina + 1
		hasta := total
		if i+1 < len(capitulos) {
			hasta = max(desde, capitulos[i+1].Pagina)
		}
		rango := strconv.Itoa(desde)
		if desde != hasta {
			rango = strconv.Itoa(desde) + "-" + strconv.Itoa(hasta)
		}
		out = append(out, Tramo{Titulo: m.Titulo, Rango: rango})
	}
	return out
}

// TextoParaLeer junta los fragmentos de una página en texto seguido, para leerlo en voz
// alta o mandarlo al asistente.
//
// Un PDF no guarda párrafos: guarda trozos colocados. «Estimado» y «cliente» pueden ser
// dos fragmentos de la misma línea, y leerlos por separado suena entrecortado —la voz
// hace una pausa donde no la hay—. Se agrupan por altura y se ordenan por posición, que
// es como se leería en papel.
func TextoParaLeer(frags []Fragmento) string {
	return strings.Join(LineasDeTexto(frags), ". ")
}

// LineasDeTexto es `lineasDeTexto`: los renglones de una página en el orden en que se leen
// en papel. TextoParaLeer los une con una pausa para la voz; «Descargar el texto» y
// «Copiar el texto de la página», uno por renglón.
func LineasDeTexto(frags []Fragmento) []string {
	if len(frags) == 0 {
		return nil
	}
	// Dos fragmentos son de la misma línea si sus bases caen dentro de media altura de
	// letra. Con un umbral fijo, un pie de página de 6 pt y un título de 30 pt no
	// pueden compartir criterio.
	orden := make([]Fragmento, len(frags))
	copy(orden, frags)
	sort.SliceStable(orden, func(i, j int) bool {
		if orden[i].Y != orden[j].Y {
			return orden[i].Y > orden[j].Y
		}
		return orden[i].X < orden[j].X
	})

	var lineas [][]Fragmento
	for _, f := range orden {
		if n := len(lineas); n > 0 {
			base := lineas[n-1][0]
			if math.Abs(base.Y-f.Y) <= math.Max(base.Tamano, f.Tamano)*0.5 {
				lineas[n-1] = append(lineas[n-1], f)
				continue
			}
		}
		lineas = append(lineas, []Fragmento{f})
	}

	salida := make([]string, 0, len(lineas))
	for _, l := range lineas {
		sort.SliceStable(l, func(i, j int) bool { return l[i].X < l[j].X })
		trozos := make([]string, 0, len(l))
		for _, f := range l {
			if s := strings.TrimSpace(f.Texto); s != "" {
				trozos = append(trozos, s)
			}
		}
		// Sin espacio entre trozos, «Estimado»+«cliente» se leería como una sola
		// palabra inventada.
		if linea := strings.Join(trozos, " "); linea != "" {
			salida = append(salida, linea)
		}
	}
	return salida
}
