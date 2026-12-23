// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"hash/adler32"
	"hash/crc32"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/catalogo"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// ladoIconoWidgets es el lado del Icon.png de la extensión de widgets. La cabecera lo
// pinta a 24 pt como mucho (Widgets.swift, SytueWidgetIcon): 72 px a @3x. El de cmd
// tiene 1024² y 16 bits, y WidgetKit no archiva una imagen cuya área pasa de lo que el
// widget puede mostrar («Widget archival failed due to image being too large»): el
// widget salía en blanco.
const ladoIconoWidgets = 128

var firmaPNG = []byte("\x89PNG\r\n\x1a\n")

// cabeceraPNG es el IHDR: se lee a mano porque image/png no dice ni la profundidad ni
// si estaba entrelazado, y eso es lo que se valida.
type cabeceraPNG struct {
	ancho, alto              uint32
	bits, color, entrelazado byte
}

var errSinIHDR = errors.New("sin IHDR")

func leerCabeceraPNG(datos []byte) (*cabeceraPNG, error) {
	for pos := 8; pos+8 <= len(datos); {
		n := int(binary.BigEndian.Uint32(datos[pos:]))
		tipo := string(datos[pos+4 : pos+8])
		if n < 0 || n > len(datos)-pos-8 {
			break
		}
		switch tipo {
		case "IHDR":
			if n < 13 {
				return nil, errSinIHDR
			}
			c := datos[pos+8:]
			return &cabeceraPNG{binary.BigEndian.Uint32(c), binary.BigEndian.Uint32(c[4:]), c[8], c[9], c[12]}, nil
		case "IEND":
			return nil, errSinIHDR
		}
		pos += 12 + n
	}
	return nil, errSinIHDR
}

// iconoWidgets es el Icon.png de cmd reducido a `lado`×`lado` y 8 bits, con la media
// de cada bloque.
//
// Sin comprimir (bloques «stored» de deflate): el mismo PNG, byte a byte, en el Mac y
// en Linux, que es lo que mira `--comprobar`; dos zlib no comprimen igual. La media y
// el paso a 8 bits son enteros y redondean como la versión en Python:
// (suma + n/2) / n y (media·255 + máx/2) / máx.
func iconoWidgets(origen string) ([]byte, error) {
	const lado = ladoIconoWidgets
	datos, err := os.ReadFile(origen) //nolint:gosec // G304: el icono de una app del árbol.
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(datos, firmaPNG) {
		return nil, fmt.Errorf("%s no es un PNG", origen)
	}
	c, err := leerCabeceraPNG(datos)
	if err != nil {
		return nil, fmt.Errorf("%s no tiene IHDR", origen)
	}
	canales := map[byte]int{2: 3, 6: 4}[c.color]
	if canales == 0 || (c.bits != 8 && c.bits != 16) || c.entrelazado != 0 || c.ancho != c.alto || c.ancho%lado != 0 {
		return nil, fmt.Errorf("%s: el icono de los widgets sale de un PNG RGB o RGBA de 8 o 16 bits, cuadrado, "+
			"sin entrelazar y de lado múltiplo de %d", origen, lado)
	}
	img, err := png.Decode(bytes.NewReader(datos))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", origen, err)
	}
	pix, stride, err := muestras(img, int(c.bits))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", origen, err)
	}
	return pngGuardado(promediar(pix, stride, int(c.ancho), int(c.bits), canales, lado), lado, c.color), nil
}

// muestras devuelve los píxeles tal cual los guarda el PNG (sin premultiplicar):
// image/png los deja en 4 canales de 8 o 16 bits big-endian, con el alfa que falte a
// 0xFF…; el canal de alfa se ignora después si el PNG era RGB.
func muestras(img image.Image, bits int) (pix []byte, stride int, err error) {
	switch m := img.(type) {
	case *image.NRGBA64:
		pix, stride = m.Pix, m.Stride
	case *image.RGBA64:
		pix, stride = m.Pix, m.Stride
	case *image.NRGBA:
		pix, stride = m.Pix, m.Stride
	case *image.RGBA:
		pix, stride = m.Pix, m.Stride
	default:
		return nil, 0, fmt.Errorf("image/png devolvió %T", img)
	}
	if (bits == 16) != (stride == 8*img.Bounds().Dx()) {
		return nil, 0, errors.New("profundidad inesperada en lo decodificado")
	}
	return pix, stride, nil
}

// promediar reduce `pix` (ancho×ancho, 4 canales de `bits`) a lado×lado: cada píxel
// de salida es la media de un bloque de paso×paso, pasada a 8 bits. Devuelve las filas
// del PNG de salida, cada una con su byte de filtro (0).
func promediar(pix []byte, stride, ancho, bits, canales, lado int) []byte {
	bytesMuestra := bits / 8
	paso := ancho / lado
	maximo := (1 << bits) - 1
	muestrasBloque := uint64(paso * paso) //nolint:gosec // G115: paso es pequeño.
	salida := make([]byte, 0, lado*(1+lado*canales))
	for by := range lado {
		salida = append(salida, 0) // filtro 0
		for bx := range lado {
			for k := range canales {
				var suma uint64
				for y := by * paso; y < (by+1)*paso; y++ {
					fila := pix[y*stride:]
					for x := bx * paso; x < (bx+1)*paso; x++ {
						o := x*4*bytesMuestra + k*bytesMuestra
						if bits == 16 {
							suma += uint64(fila[o])<<8 | uint64(fila[o+1])
						} else {
							suma += uint64(fila[o])
						}
					}
				}
				media := (suma + muestrasBloque/2) / muestrasBloque
				salida = append(salida, byte((media*255+uint64(maximo)/2)/uint64(maximo))) //nolint:gosec // G115: el cociente es ≤ 255.
			}
		}
	}
	return salida
}

// pngGuardado escribe un PNG de 8 bits con `crudo` en un IDAT zlib de bloques
// «stored»: cabecera 78 01, bloques de hasta 65535 bytes y Adler-32.
func pngGuardado(crudo []byte, lado int, color byte) []byte {
	var flujo bytes.Buffer
	flujo.Write([]byte{0x78, 0x01})
	for desde := 0; desde < len(crudo); desde += 0xFFFF {
		hasta := min(desde+0xFFFF, len(crudo))
		final := byte(0)
		if desde+0xFFFF >= len(crudo) {
			final = 1
		}
		n := uint16(hasta - desde) //nolint:gosec // G115: como mucho 0xFFFF.
		flujo.WriteByte(final)
		_ = binary.Write(&flujo, binary.LittleEndian, [2]uint16{n, n ^ 0xFFFF})
		flujo.Write(crudo[desde:hasta])
	}
	_ = binary.Write(&flujo, binary.BigEndian, adler32.Checksum(crudo))
	var cabecera bytes.Buffer
	_ = binary.Write(&cabecera, binary.BigEndian, [2]uint32{uint32(lado), uint32(lado)}) //nolint:gosec // G115: lado es 128.
	cabecera.Write([]byte{8, color, 0, 0, 0})
	var b bytes.Buffer
	b.Write(firmaPNG)
	trozoPNG(&b, "IHDR", cabecera.Bytes())
	trozoPNG(&b, "IDAT", flujo.Bytes())
	trozoPNG(&b, "IEND", nil)
	return b.Bytes()
}

func trozoPNG(w io.Writer, tipo string, cuerpo []byte) {
	_ = binary.Write(w, binary.BigEndian, uint32(len(cuerpo))) //nolint:gosec // G115: un trozo de este PNG cabe en 32 bits.
	_, _ = io.WriteString(w, tipo)
	_, _ = w.Write(cuerpo)
	_ = binary.Write(w, binary.BigEndian, crc32.ChecksumIEEE(append([]byte(tipo), cuerpo...)))
}

// --- AppIcon.icon -------------------------------------------------------------------

const espacioSVG = "http://www.w3.org/2000/svg"

// nodo es un elemento de ElementTree: con su texto y su cola (`tail`, lo que va entre
// su cierre y el siguiente elemento), que es lo que conserva los saltos de línea del
// fichero de la marca al copiar una capa.
type nodo struct {
	espacio, nombre string
	atributos       []xml.Attr
	texto, cola     string
	hijos           []*nodo
}

// leerSVG es ET.parse: los comentarios e instrucciones se descartan y el texto que los
// rodea se junta; las declaraciones xmlns no son atributos. Como expat, los saltos de
// línea y tabuladores literales de un atributo pasan a espacios.
func leerSVG(datos []byte) (*nodo, error) {
	dec := xml.NewDecoder(bytes.NewReader(datos))
	var pila []*nodo
	var raiz, ultimo *nodo // ultimo: el que acaba de cerrarse, dueño de la cola
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &nodo{espacio: t.Name.Space, nombre: t.Name.Local}
			for _, a := range t.Attr {
				if a.Name.Space == "xmlns" || (a.Name.Space == "" && a.Name.Local == "xmlns") {
					continue
				}
				a.Value = strings.NewReplacer("\n", " ", "\t", " ").Replace(a.Value)
				n.atributos = append(n.atributos, a)
			}
			if len(pila) > 0 {
				padre := pila[len(pila)-1]
				padre.hijos = append(padre.hijos, n)
			} else if raiz == nil {
				raiz = n
			}
			pila = append(pila, n)
			ultimo = nil
		case xml.EndElement:
			ultimo = pila[len(pila)-1]
			pila = pila[:len(pila)-1]
		case xml.CharData:
			switch {
			case ultimo != nil:
				ultimo.cola += string(t)
			case len(pila) > 0:
				pila[len(pila)-1].texto += string(t)
			}
		}
	}
	if raiz == nil {
		return nil, errors.New("sin elemento raíz")
	}
	return raiz, nil
}

var (
	escaparTexto    = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	escaparAtributo = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;",
		"\r", "&#13;", "\n", "&#10;", "\t", "&#09;")
)

// escribirSVG es ET.tostring(n, encoding="unicode") con el espacio de SVG como el de
// por defecto: xmlns solo en la raíz y antes de los atributos, vacíos como `<x />`.
func escribirSVG(b *strings.Builder, n *nodo, raiz bool) error {
	if n.espacio != espacioSVG && n.espacio != "" {
		return fmt.Errorf("<%s> en el espacio %q: la marca solo puede llevar SVG", n.nombre, n.espacio)
	}
	b.WriteString("<" + n.nombre)
	if raiz {
		b.WriteString(` xmlns="` + espacioSVG + `"`)
	}
	for _, a := range n.atributos {
		nombre := a.Name.Local
		switch a.Name.Space {
		case "":
		case "http://www.w3.org/XML/1998/namespace":
			nombre = "xml:" + nombre
		default:
			return fmt.Errorf("el atributo %s de <%s> está en el espacio %q", a.Name.Local, n.nombre, a.Name.Space)
		}
		b.WriteString(" " + nombre + `="` + escaparAtributo.Replace(a.Value) + `"`)
	}
	if n.texto == "" && len(n.hijos) == 0 {
		b.WriteString(" />")
	} else {
		b.WriteString(">" + escaparTexto.Replace(n.texto))
		for _, h := range n.hijos {
			if err := escribirSVG(b, h, false); err != nil {
				return err
			}
		}
		b.WriteString("</" + n.nombre + ">")
	}
	b.WriteString(escaparTexto.Replace(n.cola))
	return nil
}

func atributo(n *nodo, nombre string) (string, bool) {
	for _, a := range n.atributos {
		if a.Name.Space == "" && a.Name.Local == nombre {
			return a.Value, true
		}
	}
	return "", false
}

func attr(nombre, valor string) xml.Attr {
	return xml.Attr{Name: xml.Name{Local: nombre}, Value: valor}
}

// capaSVG es una capa de 1024 px con un elemento de la marca dentro.
func capaSVG(elemento *nodo) (string, error) {
	dibujo := &nodo{
		espacio: espacioSVG, nombre: "svg", hijos: []*nodo{elemento},
		atributos: []xml.Attr{attr("viewBox", "0 0 512 512"), attr("width", "1024"), attr("height", "1024")},
	}
	var b strings.Builder
	if err := escribirSVG(&b, dibujo, true); err != nil {
		return "", err
	}
	return b.String() + "\n", nil
}

type capa struct{ nombre, dibujo string }

var (
	colorHex  = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	tintaCSS  = regexp.MustCompile(`--sytue-ink-rgb:\s*([0-9, ]+)`)
	anilloCSS = regexp.MustCompile(`--sytue-product-tile-ring:\s*rgba\(var\(--sytue-ink-rgb\),\s*([0-9.]+)\)`)
)

// iconoApple es la marca compartida, en capas SVG que Apple compone con Liquid Glass.
//
// El descriptor sigue la plantilla creada en Icon Composer 27 (Effects activado, sombra
// neutral 0,5 y translucencia 0,3); las capas siguen también el descriptor del ejemplo
// Landmarks de Apple. No se rasteriza ni se pinta el material: lo compila actool en
// Xcode Cloud, también para los sistemas anteriores.
// https://developer.apple.com/documentation/xcode/creating-your-app-icon-using-icon-composer
// https://developer.apple.com/documentation/swiftui/landmarks-building-an-app-with-liquid-glass
func iconoApple(raiz string, a *catalogo.App) (pyjson.Objeto, []capa, error) {
	ruta := filepath.Join(raiz, "branding", "marks", a.Marca+"-maskable.svg")
	crudo, err := os.ReadFile(ruta) //nolint:gosec // G304: la marca del árbol.
	if err != nil {
		return nil, nil, err
	}
	marca, err := leerSVG(crudo)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", ruta, err)
	}
	if len(marca.hijos) != 3 {
		return nil, nil, fmt.Errorf("%s: la marca no separa fondo, cuña y glifo", ruta)
	}
	fondo, cuna, glifo := marca.hijos[0], marca.hijos[1], marca.hijos[2]
	color, _ := atributo(fondo, "fill")
	transformacion, conTransformacion := atributo(glifo, "transform")
	if !colorHex.MatchString(color) || glifo.espacio != espacioSVG || glifo.nombre != "g" || !conTransformacion {
		return nil, nil, fmt.Errorf("%s: la marca no tiene el fondo y glifo canónicos", ruta)
	}
	// El mismo anillo que scripts/gen-iconos-fyne.sh, sobre el mismo grid: conservar la
	// identidad al separar las capas, sin aplicar la máscara de la plataforma.
	css, err := os.ReadFile(filepath.Join(raiz, "branding", "tokens", "colors.css")) //nolint:gosec // G304: los tokens del árbol.
	if err != nil {
		return nil, nil, err
	}
	tintas := tintaCSS.FindAllStringSubmatch(string(css), -1)
	alfa := anilloCSS.FindStringSubmatch(string(css))
	if len(tintas) < 2 || alfa == nil {
		return nil, nil, errors.New("branding/tokens/colors.css sin la tinta oscura o el anillo de los iconos")
	}
	tinta := strings.ReplaceAll(tintas[1][1], " ", "")
	contorno := &nodo{
		espacio: espacioSVG, nombre: "g", atributos: []xml.Attr{attr("transform", transformacion)},
		hijos: []*nodo{{espacio: espacioSVG, nombre: "rect", atributos: []xml.Attr{
			attr("x", "3.5"), attr("y", "3.5"), attr("width", "33"), attr("height", "33"), attr("rx", "9.5"), attr("ry", "9.5"),
			attr("fill", "none"), attr("stroke", "rgb("+tinta+")"), attr("stroke-opacity", alfa[1]), attr("stroke-width", "1"),
		}}},
	}
	var capas []capa
	for _, c := range []struct {
		nombre   string
		elemento *nodo
	}{{"glifo.svg", glifo}, {"contorno.svg", contorno}, {"cuna.svg", cuna}} {
		dibujo, err := capaSVG(c.elemento)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", ruta, err)
		}
		capas = append(capas, capa{c.nombre, dibujo})
	}
	grupo := func(nombre string, vidrio bool) pyjson.Objeto {
		capa := pyjson.Objeto{}.Con("image-name", nombre+".svg").Con("name", nombre)
		if !vidrio {
			capa = capa.Con("glass", false)
		}
		return pyjson.Objeto{}.Con("layers", []any{capa}).
			Con("shadow", pyjson.Objeto{}.Con("kind", "neutral").Con("opacity", 0.5)).
			Con("translucency", pyjson.Objeto{}.Con("enabled", vidrio).Con("value", 0.3))
	}
	var rgb [3]float64
	for i := range rgb {
		v, _ := strconv.ParseUint(color[1+2*i:3+2*i], 16, 8)
		rgb[i] = float64(v) / 255
	}
	descriptor := pyjson.Objeto{}.
		Con("fill", pyjson.Objeto{}.Con("automatic-gradient", fmt.Sprintf("extended-srgb:%.5f,%.5f,%.5f,1.00000", rgb[0], rgb[1], rgb[2]))).
		Con("groups", []any{grupo("glifo", true), grupo("contorno", true), grupo("cuna", false)}).
		Con("supported-platforms", pyjson.Objeto{}.Con("circles", []any{"watchOS"}).Con("squares", "shared"))
	return descriptor, capas, nil
}
