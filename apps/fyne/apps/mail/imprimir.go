// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/fyne/apps/notes"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/paralelo"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
)

// Imprimir una conversación. La web compone un documento aparte —el asunto y, por cada
// mensaje, quién, cuándo, a quién, el cuerpo y sus adjuntos— y abre el diálogo del navegador
// (`imprimirCorreo.ts`); aquí ese documento es un PDF y se le pasa al sistema, como en
// Calendar (`calendario/imprimir.go`).
//
// El cuerpo sale del mismo modelo con el que se lee (`notes.Leer`), sin sus colores: un
// botón de letra blanca sobre azul, en papel, es una letra blanca sobre blanco.

// mensajeImpreso es un mensaje listo para la hoja, con sus rótulos ya traducidos.
type mensajeImpreso struct {
	Remitente string
	Meta      []string // la fecha y los destinatarios
	HTML      string   // manda sobre Texto
	Texto     string
	Partes    []eml.Adjunto // de donde salen sus imágenes `cid:`
	Remotas   bool          // sus imágenes remotas se ven
	Adjuntos  string        // «Adjuntos · 2»; vacío, no lleva
	Nombres   []string
}

// esperaImagenes es lo que se espera por las imágenes remotas antes de imprimir sin ellas.
const esperaImagenes = 20 * time.Second

// imprimirDatos es `ficheros.ImprimirDatos`; las pruebas lo cambian para no abrir nada.
var imprimirDatos = ficheros.ImprimirDatos

// imprimirConversacion compone la hoja y se la pasa al sistema. Como al copiarla, si algún
// mensaje no se puede leer no imprime nada: en papel, un hilo a medias parece entero.
func (b *Buzon) imprimirConversacion() {
	c := b.P.Lector.Conversacion
	ids := make([]string, 0, len(c.Mensajes))
	for _, m := range c.Mensajes {
		ids = append(ids, m.ID)
	}
	b.conCuerpos(ids, func(todos bool) {
		if !todos {
			b.avisar(ui.AvisoPeligro, "reader.printFailed", nil)
			return
		}
		mensajes := make([]mensajeImpreso, 0, len(c.Mensajes))
		for _, m := range slices.Backward(c.Mensajes) {
			mensajes = append(mensajes, b.mensajeImpreso(m))
		}
		asunto, ri := c.Ultimo.Asunto, b.proveedorImagenesRemotas()
		if strings.TrimSpace(asunto) == "" {
			asunto = b.P.T.T("common.noSubject", nil)
		}
		hoja := hojaDeConversacion{Asunto: asunto, Idioma: b.P.Locale, Fecha: time.Now(), mensajes: mensajes}
		pedir(b, func(ctx context.Context) (struct{}, error) {
			hoja.remotas = bajarRemotas(ctx, ri, mensajes)
			datos, err := hoja.PDF()
			if err != nil {
				return struct{}{}, err
			}
			// Bloquea mientras el diálogo de imprimir está abierto (Linux).
			return struct{}{}, imprimirDatos(nombreDeFichero(asunto, "Sytue Mail")+".pdf", datos)
		}, func(_ struct{}, err error) {
			if err != nil {
				b.avisar(ui.AvisoPeligro, "reader.printFailed", nil)
			}
		})
	})
}

// mensajeImpreso es un mensaje ya leído. La copia oculta sí va: solo la traen los propios.
func (b *Buzon) mensajeImpreso(m Mensaje) mensajeImpreso {
	t, c := b.P.T, b.cuerpos[m.ID]
	out := mensajeImpreso{
		Remitente: t.T("reader.unknownSender", nil), Meta: []string{FechaLarga(b.P.Locale, m.Recibido)},
		HTML: c.HTML, Texto: c.Texto, Partes: c.Adjuntos, Remotas: c.HTML != "" && b.imagenesVisibles(m),
	}
	if len(m.De) > 0 {
		out.Remitente = t.T("reader.from", i18n.Vars{"address": direccionDeCampo(m.De[0])})
	}
	for _, d := range []struct {
		clave string
		a     []Direccion
	}{{"reader.to", m.Para}, {"reader.cc", m.CC}, {"reader.bcc", m.CCO}} {
		if len(d.a) > 0 {
			out.Meta = append(out.Meta, t.T(d.clave, i18n.Vars{"addresses": UnirDirecciones(d.a)}))
		}
	}
	for _, a := range adjuntosVistos(c, b.fmto != nil) {
		out.Nombres = append(out.Nombres, nombreAdjunto(a.Adjunto))
	}
	if n := len(out.Nombres); n > 0 {
		out.Adjuntos = t.T("reader.attachmentCount", i18n.Vars{"count": n})
	}
	return out
}

// bajarRemotas son las imágenes remotas de los mensajes que las enseñan, por su dirección.
// La que no llega a tiempo sale con su texto alternativo.
func bajarRemotas(ctx context.Context, ri ImagenesRemotas, mensajes []mensajeImpreso) map[string][]byte {
	if ri == nil {
		return nil
	}
	var urls []string
	for _, m := range mensajes {
		if m.Remotas {
			urls = append(urls, RemotasDe(m.HTML)...)
		}
	}
	slices.Sort(urls)
	urls = slices.Compact(urls)
	ctx, cancelar := context.WithTimeout(ctx, esperaImagenes)
	defer cancelar()
	datos := make([][]byte, len(urls))
	paralelo.RepartirEnVuelo(len(urls), 6, func(i int) {
		if d, err := ri.ImagenRemota(ctx, urls[i]); err == nil {
			datos[i] = d
		}
	})
	out := make(map[string][]byte, len(urls))
	for i, u := range urls {
		out[u] = datos[i]
	}
	return out
}

// ---- La hoja ----

// hojaDeConversacion es lo que se imprime: el asunto y los mensajes, del más antiguo al más
// reciente.
type hojaDeConversacion struct {
	Asunto   string
	Idioma   i18n.Locale
	Fecha    time.Time
	mensajes []mensajeImpreso
	remotas  map[string][]byte
}

// PDF compone la hoja.
func (h hojaDeConversacion) PDF() ([]byte, error) {
	d := pdfdoc.Nuevo(pdfdoc.Opciones{Titulo: h.Asunto, Idioma: string(h.Idioma), Productor: "Sytue Mail", Fecha: h.Fecha})
	linea := func(rol, texto string, tam, despues float64, negrita bool) {
		d.Parrafo(pdfdoc.Parrafo{Rol: rol, Tam: tam, Despues: despues, Fragmentos: []pdfdoc.Fragmento{{Texto: texto, Negrita: negrita}}})
	}
	linea("H1", h.Asunto, 16, 10, true)
	for _, m := range h.mensajes {
		d.Regla()
		linea("H2", m.Remitente, 11, 1, true)
		for _, t := range m.Meta {
			linea("", t, 10, 1, false)
		}
		d.Hueco(8)
		if m.HTML != "" {
			c := cuerpoImpreso{d: d, imagen: func(src string) []byte { return h.imagen(m, src) }}
			c.documento(notes.Leer(m.HTML), 0)
		} else {
			for p := range strings.SplitSeq(strings.TrimSpace(strings.ReplaceAll(m.Texto, "\r\n", "\n")), "\n\n") {
				if p = strings.Trim(p, "\n"); p != "" {
					linea("", p, 11, 8, false)
				}
			}
			for _, a := range m.Partes {
				// La foto que iPhone Mail pone debajo del texto: en papel también se ve.
				if a.Inline && strings.HasPrefix(strings.ToLower(a.Tipo), "image/") {
					_ = d.Imagen(pdfdoc.Imagen{Datos: a.Datos, Alt: nombreAdjunto(a)}) // si no se puede, está su nombre abajo
				}
			}
		}
		if m.Adjuntos != "" {
			d.Hueco(6)
			linea("", m.Adjuntos, 10, 2, true)
			for _, n := range m.Nombres {
				d.ItemLista(0, false, pdfdoc.Parrafo{Tam: 10, Fragmentos: []pdfdoc.Fragmento{{Texto: n}}})
			}
		}
		d.Hueco(10)
	}
	return d.Bytes()
}

// imagen da los bytes de un `src` del cuerpo de m; nil si no se tienen.
func (h hojaDeConversacion) imagen(m mensajeImpreso, src string) []byte {
	src = strings.TrimSpace(src)
	switch v := strings.ToLower(src); {
	case strings.HasPrefix(v, "cid:"):
		return parteCID(m.Partes, src)
	case strings.HasPrefix(v, "data:"):
		datos, _ := imagenDeDatosLectura(src)
		return datos
	case m.Remotas:
		return h.remotas[src]
	}
	return nil
}

// cuerpoImpreso escribe en el PDF el cuerpo con formato de un mensaje.
type cuerpoImpreso struct {
	d      *pdfdoc.Doc
	imagen func(src string) []byte
	// blanco dice que lo último ha sido una línea en blanco: los boletines separan con celdas
	// vacías, y cada una valía un renglón.
	blanco bool
}

// maxTablasAnidadas para el correo que solo anida tablas.
const maxTablasAnidadas = 30

func (c *cuerpoImpreso) documento(doc *notes.Documento, prof int) {
	if prof > maxTablasAnidadas {
		return
	}
	for i := 0; i < len(doc.Bloques); {
		t, fin := doc.Bloques[i].Celda.Tabla, i+1
		for t != nil && fin < len(doc.Bloques) && doc.Bloques[fin].Celda.Tabla == t {
			fin++
		}
		bloques := doc.Bloques[i:fin]
		i = fin
		if t != nil {
			if tabla, si := c.tabla(t, bloques); si {
				c.d.Tabla(tabla)
				c.blanco = false
				continue
			}
		}
		for _, b := range bloques {
			c.bloque(b, prof)
		}
	}
}

func (c *cuerpoImpreso) bloque(b notes.Bloque, prof int) {
	if b.Tipo == notes.BloqueOpaco { // una tabla dentro de otra
		c.documento(notes.Leer(b.Crudo), prof+1)
		return
	}
	if b.Tipo == notes.Regla {
		c.d.Regla()
		c.blanco = false
		return
	}
	partes := c.partes(b)
	if len(partes) == 0 {
		if !c.blanco {
			c.d.Hueco(8)
			c.blanco = true
		}
		return
	}
	c.blanco = false
	for i, p := range partes {
		switch lista := b.Tipo == notes.Vineta || b.Tipo == notes.Numerada; {
		case p.Imagen != nil:
			if err := c.d.Imagen(*p.Imagen); err != nil && p.Imagen.Alt != "" {
				c.d.Parrafo(pdfdoc.Parrafo{Despues: 4, Fragmentos: []pdfdoc.Fragmento{sinImagen(p.Imagen.Alt)}})
			}
		case lista && i == 0:
			c.d.ItemLista(max(b.Nivel, 1)-1, b.Tipo == notes.Numerada, *p.Parrafo)
		default:
			c.d.Parrafo(*p.Parrafo)
		}
	}
}

// tamTitulo es el cuerpo de letra de h1…h6; el del asunto, que es el H1 de la hoja, es 16.
var tamTitulo = [...]float64{16, 14, 12, 11, 11, 11}

// partes son los párrafos y las imágenes de un bloque, en su orden: cada imagen va en su
// propia línea. Vacío, el bloque no trae nada que ver.
func (c *cuerpoImpreso) partes(b notes.Bloque) []pdfdoc.Bloque {
	base := pdfdoc.Parrafo{Tam: 11, Despues: 6, Cita: b.Tipo == notes.Cita, Alinear: alineacionImpresa(b.Alineacion)}
	if b.Tipo == notes.Titulo {
		n := min(max(b.Nivel, 1), len(tamTitulo))
		// Un nivel por debajo del que traía: por encima están el asunto y el remitente.
		base.Rol, base.Tam = "H"+strconv.Itoa(min(n+2, 6)), tamTitulo[n-1]
	}
	var out []pdfdoc.Bloque
	var fr []pdfdoc.Fragmento
	volcar := func() {
		if slices.ContainsFunc(fr, func(f pdfdoc.Fragmento) bool { return strings.TrimSpace(f.Texto) != "" }) {
			p := base
			p.Fragmentos = fr
			out = append(out, pdfdoc.Bloque{Parrafo: &p})
		}
		fr = nil
	}
	for _, t := range b.Tramos {
		if t.Imagen == nil {
			fr = append(fr, fragmentoImpreso(t, b.Tipo == notes.Titulo))
			continue
		}
		alt := strings.TrimSpace(atributoImpreso(t.Imagen, "alt"))
		if datos := c.imagen(atributoImpreso(t.Imagen, "src")); datos != nil {
			volcar()
			out = append(out, pdfdoc.Bloque{Imagen: &pdfdoc.Imagen{
				Datos: datos, Alt: alt, Alinear: base.Alinear,
				Ancho: puntosDe(t.Imagen, "width"), Alto: puntosDe(t.Imagen, "height"),
			}})
		} else if alt != "" {
			fr = append(fr, sinImagen(alt))
		}
	}
	volcar()
	return out
}

// fragmentoImpreso es un tramo con su formato y sin sus colores.
func fragmentoImpreso(t notes.Tramo, negrita bool) pdfdoc.Fragmento {
	if t.Salto {
		return pdfdoc.Fragmento{Texto: "\n"}
	}
	f := pdfdoc.Fragmento{
		Texto: t.Texto, Enlace: t.Enlace, Negrita: negrita || t.NegritaCSS,
		Cursiva: t.CursivaCSS, Subrayado: t.SubrayadoCSS, Tachado: t.TachadoCSS,
	}
	for _, m := range t.Marcas {
		switch m {
		case "b", "strong":
			f.Negrita = true
		case "i", "em":
			f.Cursiva = true
		case "u":
			f.Subrayado = true
		case "s", "strike", "del":
			f.Tachado = true
		}
	}
	return f
}

// sinImagen es lo que queda de una imagen que no se puede poner.
func sinImagen(alt string) pdfdoc.Fragmento {
	return pdfdoc.Fragmento{Texto: "[" + alt + "]", Cursiva: true}
}

func alineacionImpresa(a string) pdfdoc.Alineacion {
	switch a {
	case "center":
		return pdfdoc.Centro
	case "right", "end":
		return pdfdoc.Derecha
	}
	return pdfdoc.Izquierda
}

func atributoImpreso(as []html.Attribute, clave string) string {
	for _, a := range as {
		if a.Key == clave {
			return a.Val
		}
	}
	return ""
}

// puntosDe es la medida en px de un atributo, en puntos; 0, la suya.
func puntosDe(as []html.Attribute, clave string) float64 {
	n, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(atributoImpreso(as, clave)), "px"), 64)
	if err != nil || n <= 0 {
		return 0
	}
	return n * 0.75
}

// maxColumnasImpresas: con más, cada una no da ni para una palabra.
const maxColumnasImpresas = 12

// tabla es una tabla de DATOS con su rejilla. En un correo casi todas son maqueta —una
// dentro de otra, de una columna, o con columnas vacías a los lados—, y esas se imprimen
// seguidas: `false`.
func (c *cuerpoImpreso) tabla(t *notes.Tabla, bloques []notes.Bloque) (pdfdoc.Tabla, bool) {
	if t.EsColumnas() || slices.ContainsFunc(bloques, func(b notes.Bloque) bool { return b.Tipo == notes.BloqueOpaco }) {
		return pdfdoc.Tabla{}, false
	}
	rejilla, columnas, llenas := rejillaImpresa(t, c.celdasImpresas(bloques))
	if llenas < 2 || columnas > maxColumnasImpresas {
		return pdfdoc.Tabla{}, false
	}
	filas := make([][]pdfdoc.Celda, len(t.Filas))
	for f := range filas {
		filas[f] = make([]pdfdoc.Celda, columnas)
		for i := range filas[f] {
			filas[f][i] = rejilla[sitio{f, i}] // la que falta, vacía
		}
	}
	return pdfdoc.Tabla{Filas: filas}, true
}

// sitio es una celda: su fila y su columna (o su puesto en la fila, si aún no hay rejilla).
type sitio struct{ f, c int }

// celdasImpresas es lo que lleva dentro cada celda, por su fila y su puesto en ella.
func (c *cuerpoImpreso) celdasImpresas(bloques []notes.Bloque) map[sitio][]pdfdoc.Bloque {
	out := map[sitio][]pdfdoc.Bloque{}
	for _, b := range bloques {
		partes := c.partes(b)
		if len(partes) == 0 {
			continue
		}
		// ponytail: dentro de una celda, las listas van con punto aunque sean de números.
		if p := partes[0].Parrafo; p != nil && (b.Tipo == notes.Vineta || b.Tipo == notes.Numerada) {
			p.Fragmentos = slices.Insert(p.Fragmentos, 0, pdfdoc.Fragmento{Texto: "• "})
		}
		s := sitio{b.Celda.Fila, b.Celda.Col}
		out[s] = append(out[s], partes...)
	}
	return out
}

// rejillaImpresa pone cada celda en su columna, contando las que ocupan las combinadas. Dice
// cuántas columnas salen y en cuántas hay algo.
func rejillaImpresa(t *notes.Tabla, contenido map[sitio][]pdfdoc.Bloque) (map[sitio]pdfdoc.Celda, int, int) {
	rejilla, columnas, llenas := map[sitio]pdfdoc.Celda{}, 0, map[int]bool{}
	for f, fila := range t.Filas {
		col := 0
		for i, celda := range fila.Celdas {
			for _, ocupada := rejilla[sitio{f, col}]; ocupada; _, ocupada = rejilla[sitio{f, col}] {
				col++
			}
			cs := tramoImpreso(celda.Atributos, "colspan", maxColumnasImpresas+1)
			rs := tramoImpreso(celda.Atributos, "rowspan", len(t.Filas)-f)
			for df := range rs {
				for dc := range cs {
					rejilla[sitio{f + df, col + dc}] = pdfdoc.Celda{Cubierta: true}
				}
			}
			suyo := contenido[sitio{f, i}]
			rejilla[sitio{f, col}] = pdfdoc.Celda{Bloques: suyo, Encabezado: celda.Cabecera, ColSpan: cs, RowSpan: rs}
			if len(suyo) > 0 {
				llenas[col] = true
			}
			col += cs
			columnas = max(columnas, col)
		}
	}
	return rejilla, columnas, len(llenas)
}

// tramoImpreso es un `colspan` o un `rowspan`, entre 1 y tope.
func tramoImpreso(as []html.Attribute, clave string, tope int) int {
	n, err := strconv.Atoi(strings.TrimSpace(atributoImpreso(as, clave)))
	if err != nil {
		return 1
	}
	return min(max(n, 1), max(tope, 1))
}
