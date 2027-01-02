// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

// paridad-web: apps/frontend/packages/ui/src/components/Avatar.tsx

import (
	"image"
	"image/color"
	"math"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/go-text/typesetting/segmenter"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// TallaAvatar son las cinco tallas de Avatar.tsx. Son PÍXELES LITERALES en la web
// (`sizePx`), así que el rem no los toca.
type TallaAvatar uint8

// Las cinco tallas. El valor cero es `md`, como en la web.
const (
	AvatarMD TallaAvatar = iota
	AvatarXS
	AvatarSM
	AvatarLG
	AvatarXL
)

var pxAvatar = [...]float32{AvatarXS: 24, AvatarSM: 32, AvatarMD: 40, AvatarLG: 48, AvatarXL: 64}

// Presencia es el punto de estado de Avatar.tsx; el valor cero no pinta punto.
//
// No va solo en el color (WCAG 1.4.1): cada estado lleva su FORMA dentro del disco, en
// `surface` —en línea el disco lleno, ausente una media luna, no molestar una raya y
// desconectado un aro hueco—, con las mismas fracciones que `FORMA` de Avatar.tsx.
type Presencia uint8

// Los cuatro estados, más «sin punto».
const (
	SinPresencia Presencia = iota
	EnLinea
	Ausente
	NoMolestar
	Desconectado
)

var tokenPresencia = [...]string{
	EnLinea: "presence-online", Ausente: "presence-away",
	NoMolestar: "presence-dnd", Desconectado: "presence-offline",
}

// Token es el de la hoja para el punto de color de ese estado (`presence-online`…), o
// "" sin presencia. Es público porque el punto va también FUERA del avatar: en el
// disparador de «tu estado» de Rooms y en el menú de cuenta.
func (p Presencia) Token() string {
	if int(p) >= len(tokenPresencia) {
		return ""
	}
	return tokenPresencia[p]
}

// clavePresencia es el rótulo de cada presencia en el catálogo común.
var clavePresencia = [...]string{
	EnLinea: "presence.online", Ausente: "presence.away",
	NoMolestar: "presence.dnd", Desconectado: "presence.offline",
}

// Avatar es el de Avatar.tsx: el círculo de color con las iniciales o, con Foto, la
// foto recortada en círculo (`<img class="rounded-full object-cover">`).
//
// Lleva cáscara de widget porque se anuncia: en la web es un `role="img"` con el
// nombre de la persona como `aria-label`, y un `*fyne.Container` se anunciaría como
// «Container».
type Avatar struct {
	widget.BaseWidget
	Nombre    string
	Talla     TallaAvatar
	Presencia Presencia
	// Foto es la imagen de la persona. nil: las iniciales. Se recorta al cuadrado
	// del centro (`object-cover`) y al círculo aquí; quien la pone no hace nada.
	Foto image.Image
	// Logo dice que la Foto es el LOGO de una entidad (el icono de la web de un
	// remitente de Mail), no la cara de una persona: va ENTERO (`object-contain`) con
	// un 14 % de margen sobre una losa blanca de radio 22 % —la forma de las
	// entidades, design.md §3.15—, como el `logo` de Avatar.tsx. Un favicon recortado
	// en círculo pierde las esquinas, y uno transparente desaparece en tema oscuro.
	// Sin Foto no cambia nada: las iniciales siguen en su círculo.
	Logo bool
	// Cuadrado pinta el avatar como un cuadrado redondeado (squircle, radio 26 %, estilos
	// modernized) con una sola inicial centrada cuando no hay Foto.
	Cuadrado bool
}

// Proporciones del modo Logo y Cuadrado (paridad con Avatar.tsx).
const (
	radioLogo     float32 = 0.22
	radioCuadrado float32 = 0.26
	margenLogo    float32 = 0.14
	margenLogoSq  float32 = 0.12
)

var _ fyne.Widget = (*Avatar)(nil)

// NuevoAvatar crea el avatar de talla md.
func NuevoAvatar(nombre string) *Avatar {
	a := &Avatar{Nombre: nombre}
	a.ExtendBaseWidget(a)
	return a
}

// Con devuelve el mismo avatar con otra talla.
func (a *Avatar) Con(t TallaAvatar) *Avatar { a.Talla = t; return a }

// MedidaAvatar es el cuadrado de la talla. Es la única cuenta.
func MedidaAvatar(t TallaAvatar) fyne.Size {
	p := pxAvatar[t]
	return fyne.NewSize(p, p)
}

// Iniciales es el `initials()` de Avatar.tsx, letra por letra: una palabra da sus dos
// primeras letras, varias dan la primera de la primera y la primera de la última.
func Iniciales(nombre string) string {
	partes := strings.Fields(nombre)
	switch len(partes) {
	case 0:
		return "?"
	case 1:
		return inicialesDe(partes[0], 2)
	}
	return inicialesDe(partes[0], 1) + inicialesDe(partes[len(partes)-1], 1)
}

// Las iniciales son grafemas. Una tilde combinante o un emoji compuesto
// no consumen el espacio de la letra siguiente.
func inicialesDe(texto string, n int) string {
	var seg segmenter.Segmenter
	seg.Init([]rune(texto))
	it := seg.GraphemeIterator()
	var iniciales strings.Builder
	for range n {
		if !it.Next() {
			break
		}
		iniciales.WriteString(string(it.Grapheme().Text))
	}
	return strings.ToUpper(iniciales.String())
}

// InicialSola es el `singleInitial()` de Avatar.tsx: la primera letra o dígito en
// mayúscula para el avatar cuadrado redondeado de Mail en móvil.
func InicialSola(nombre string) string {
	limpio := strings.TrimSpace(nombre)
	if limpio == "" {
		return "?"
	}
	for i, r := range limpio {
		if (r >= '0' && r <= '9') || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || r > 127 {
			return inicialesDe(limpio[i:], 1)
		}
	}
	return inicialesDe(limpio, 1)
}

// ColorAvatar es el `bgFor()` de Avatar.tsx: el mismo hash que los cursores y las marcas
// del control de cambios (`tokens.Persona`), para que una persona tenga el MISMO color en
// la web y en el escritorio.
func ColorAvatar(nombre string, v tema.Variante) color.NRGBA {
	return tema.Color(tokens.Persona(nombre), v)
}

// CreateRenderer construye el círculo, las iniciales y el punto de presencia.
func (a *Avatar) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	p := pxAvatar[a.Talla]
	circulo := canvas.NewRectangle(ColorAvatar(a.Nombre, v))
	circulo.CornerRadius = p / 2
	// `font-semibold` y `fontSize: Math.round(px * 0.4)`, que es un entero en la web.
	e := tema.Escalon{Tam: redondear(p * 0.4), Linea: redondear(p * 0.4)}
	r := &avatarRenderer{
		a: a, circulo: circulo,
		iniciales: Texto(Iniciales(a.Nombre), e, SemiNegrita, tema.Color("neutral-0", v)), // `text-white` en Avatar.tsx
		escalon:   e,
	}
	// `border-2` de `surface` alrededor del punto: dos rectángulos, como Caja. Se
	// construyen SIEMPRE, aunque ahora mismo no haya presencia, y se esconden: si
	// dependieran de la presencia del momento, una que llegue después —la primera que
	// contesta el Hub, que tarda lo que tarde la red— no tendría qué pintar. Es la otra
	// mitad del fallo de `Refresh`, y le pasaba justo al avatar de la barra, que es el
	// único que vive toda la sesión.
	r.aro = canvas.NewRectangle(tema.Color("surface", v))
	r.punto = canvas.NewRectangle(colorPresencia(a.Presencia, v))
	r.forma = canvas.NewRectangle(tema.Color("surface", v))
	// La foto nace SIEMPRE, escondida si no hay: por lo mismo que el punto.
	r.foto = canvas.NewImageFromImage(nil)
	r.foto.FillMode = canvas.ImageFillStretch
	r.foto.ScaleMode = canvas.ImageScaleSmooth
	// La losa del logo: blanco FIJO, no `surface` —los logos están pensados sobre
	// blanco—, con el `ring-1` de `border`.
	r.losa = canvas.NewRectangle(color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	r.losa.StrokeWidth = tema.Borde
	r.objetos = []fyne.CanvasObject{circulo, r.iniciales, r.losa, r.foto, r.aro, r.punto, r.forma}
	r.verPunto(a.Presencia)
	r.Refresh()
	return r
}

// RecorteCircular es `object-cover` y `rounded-full`: el cuadrado del centro de la
// imagen, con lo de fuera del círculo transparente y el borde suavizado (medio píxel
// de la imagen de origen, que el pintor luego escala).
func RecorteCircular(img image.Image) image.Image {
	b := img.Bounds()
	lado := min(b.Dx(), b.Dy())
	x0, y0 := b.Min.X+(b.Dx()-lado)/2, b.Min.Y+(b.Dy()-lado)/2
	fuera := image.NewNRGBA(image.Rect(0, 0, lado, lado))
	radio := float64(lado) / 2
	for y := range lado {
		for x := range lado {
			dx, dy := float64(x)+0.5-radio, float64(y)+0.5-radio
			cobertura := min(max(radio-math.Sqrt(dx*dx+dy*dy)+0.5, 0), 1)
			if cobertura == 0 {
				continue
			}
			c, _ := color.NRGBAModel.Convert(img.At(x0+x, y0+y)).(color.NRGBA)
			c.A = uint8(float64(c.A)*cobertura + 0.5)
			fuera.SetNRGBA(x, y, c)
		}
	}
	return fuera
}

// RecorteCuadradoRedondeado es `object-cover` con esquinas redondeadas a una fracción del
// lado (`rounded-[26%]` del avatar squircle modernized): el cuadrado del centro, con lo de
// fuera de las cuatro esquinas transparente y el borde suavizado medio píxel.
func RecorteCuadradoRedondeado(img image.Image, fraccion float32) image.Image {
	b := img.Bounds()
	lado := min(b.Dx(), b.Dy())
	if lado <= 0 {
		return img
	}
	x0, y0 := b.Min.X+(b.Dx()-lado)/2, b.Min.Y+(b.Dy()-lado)/2
	fuera := image.NewNRGBA(image.Rect(0, 0, lado, lado))
	r := float64(fraccion) * float64(lado)
	mitad := float64(lado) / 2
	limite := max(mitad-r, 0)
	for y := range lado {
		for x := range lado {
			px := math.Abs(float64(x)+0.5-mitad) - limite
			py := math.Abs(float64(y)+0.5-mitad) - limite
			cobertura := 1.0
			if px > 0 && py > 0 {
				cobertura = min(max(r-math.Hypot(px, py)+0.5, 0), 1)
			}
			if cobertura == 0 {
				continue
			}
			c, _ := color.NRGBAModel.Convert(img.At(x0+x, y0+y)).(color.NRGBA)
			c.A = uint8(float64(c.A)*cobertura + 0.5)
			fuera.SetNRGBA(x, y, c)
		}
	}
	return fuera
}

// RecorteRedondeadoArriba es `object-cover` a la proporción ancho×alto con las dos esquinas
// de ARRIBA redondeadas a `radio` (en las mismas unidades que ancho y alto) y lo de fuera
// transparente: la portada de una tarjeta `rounded-lg overflow-hidden`, que en Fyne no
// recorta a sus hijos. Sin esto la imagen asoma por fuera de la esquina de la tarjeta.
func RecorteRedondeadoArriba(img image.Image, ancho, alto, radio float32) image.Image {
	b := img.Bounds()
	if ancho <= 0 || alto <= 0 || b.Empty() {
		return img
	}
	// El trozo del centro con la proporción pedida (`object-cover`).
	w, h := b.Dx(), b.Dy()
	if float64(w)*float64(alto) > float64(h)*float64(ancho) {
		w = max(1, int(float64(h)*float64(ancho)/float64(alto)+0.5))
	} else {
		h = max(1, int(float64(w)*float64(alto)/float64(ancho)+0.5))
	}
	x0, y0 := b.Min.X+(b.Dx()-w)/2, b.Min.Y+(b.Dy()-h)/2
	// Una miniatura más pequeña que la tarjeta (a doble densidad) se amplía antes de
	// recortar: con pocos píxeles la esquina no se podría redondear y asomaría igual.
	ow, oh := w, h
	if minimo := int(math.Ceil(float64(ancho) * 2)); ow < minimo {
		ow, oh = minimo, max(1, int(float64(minimo)*float64(h)/float64(w)+0.5))
	}
	r := float64(radio) * float64(ow) / float64(ancho) // el radio en píxeles del recorte
	fuera := image.NewNRGBA(image.Rect(0, 0, ow, oh))
	for y := range oh {
		for x := range ow {
			c, _ := color.NRGBAModel.Convert(img.At(x0+x*w/ow, y0+y*h/oh)).(color.NRGBA)
			if fy := float64(y) + 0.5; fy < r {
				// Dentro de la franja de las esquinas: cobertura del círculo, con el borde
				// suavizado medio píxel como RecorteCircular.
				cx := min(max(float64(x)+0.5, r), float64(ow)-r)
				dx, dy := float64(x)+0.5-cx, fy-r
				cobertura := min(max(r-math.Sqrt(dx*dx+dy*dy)+0.5, 0), 1)
				c.A = uint8(float64(c.A)*cobertura + 0.5)
			}
			fuera.SetNRGBA(x, y, c)
		}
	}
	return fuera
}

// colorPresencia es el token del punto. Sin presencia no hay token que pedir
// —`tokenPresencia[SinPresencia]` es "" y `tema.Color` entra en PÁNICO al pintar con un
// nombre desconocido—, así que el punto escondido se queda del color neutro.
func colorPresencia(p Presencia, v tema.Variante) color.NRGBA {
	if p == SinPresencia {
		p = Desconectado
	}
	return tema.Color(tokenPresencia[p], v)
}

func redondear(f float32) float32 {
	return float32(int(f + 0.5))
}

// AccessibilityLabel es el nombre de la persona, que es el `aria-label` de la web.
func (a *Avatar) AccessibilityLabel() string {
	if a.Presencia == SinPresencia {
		return a.Nombre
	}
	return a.Nombre + " · " + textoComun(clavePresencia[a.Presencia])
}

// AccessibilityRole implementa fyne.Accessible.
func (a *Avatar) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

type avatarRenderer struct {
	a          *Avatar
	circulo    *canvas.Rectangle
	iniciales  *canvas.Text
	foto       *canvas.Image
	fuente     image.Image // la Foto de la que sale `foto.Image`
	logo       bool        // si `foto.Image` se hizo en modo Logo
	cuadrado   bool        // si `foto.Image` se recortó en squircle
	losa       *canvas.Rectangle
	aro, punto *canvas.Rectangle
	// forma es la luna, la raya o el hueco del aro que distingue cada presencia.
	forma   *canvas.Rectangle
	escalon tema.Escalon
	objetos []fyne.CanvasObject
}

func (r *avatarRenderer) MinSize() fyne.Size           { return MedidaAvatar(r.a.Talla) }
func (r *avatarRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *avatarRenderer) Destroy()                     {}

// verPunto enseña o esconde el punto y su aro, que van siempre juntos, y la forma, que
// en línea no hay.
func (r *avatarRenderer) verPunto(p Presencia) {
	for _, o := range []*canvas.Rectangle{r.aro, r.punto, r.forma} {
		if p == SinPresencia || (o == r.forma && p == EnLinea) {
			o.Hide()
			continue
		}
		o.Show()
	}
}

// FormaPresencia es dónde va la forma de esa presencia dentro de un disco de lado `s`
// (posición relativa al disco, tamaño y radio de esquina); `ok` falso en línea, que es
// el disco lleno. Son las fracciones de `FORMA` en Avatar.tsx.
func FormaPresencia(p Presencia, s float32) (pos fyne.Position, tam fyne.Size, radio float32, ok bool) {
	switch p {
	case Ausente: // la luna: un disco del 70 % arriba a la derecha tapa el resto
		return fyne.NewPos(0.35*s, -0.05*s), fyne.NewSize(0.7*s, 0.7*s), 0.35 * s, true
	case NoMolestar: // la raya horizontal centrada
		h := max(1, 0.22*s)
		return fyne.NewPos(0.2*s, (s-h)/2), fyne.NewSize(0.6*s, h), 0, true
	case Desconectado: // el hueco del aro, la mitad del disco
		return fyne.NewPos(0.25*s, 0.25*s), fyne.NewSize(0.5*s, 0.5*s), 0.25 * s, true
	case SinPresencia, EnLinea:
	}
	return fyne.Position{}, fyne.Size{}, 0, false
}

func (r *avatarRenderer) Layout(t fyne.Size) {
	cuadrado := r.a.Cuadrado
	p := pxAvatar[r.a.Talla]
	if r.a.Cuadrado && t.Width > 0 && t.Height > 0 {
		p = min(t.Width, t.Height)
	}
	r.circulo.Resize(fyne.NewSize(p, p))
	if cuadrado {
		r.circulo.CornerRadius = radioCuadrado * p
	} else {
		r.circulo.CornerRadius = p / 2
	}
	r.losa.Resize(fyne.NewSize(p, p))
	if cuadrado {
		r.losa.CornerRadius = radioCuadrado * p
	} else {
		r.losa.CornerRadius = radioLogo * p
	}
	if r.a.Logo {
		frac := margenLogo
		if cuadrado {
			frac = margenLogoSq
		}
		m := redondear(frac * p)
		r.foto.Move(fyne.NewPos(m, m))
		r.foto.Resize(fyne.NewSize(p-2*m, p-2*m))
	} else {
		r.foto.Move(fyne.NewPos(0, 0))
		r.foto.Resize(fyne.NewSize(p, p))
	}
	if r.a.Foto == nil {
		escalaIni := float32(0.4)
		if r.a.Cuadrado {
			escalaIni = 0.44
		}
		r.escalon = tema.Escalon{Tam: redondear(p * escalaIni), Linea: redondear(p * escalaIni)}
		ancho := Medir(r.iniciales.Text, r.escalon, SemiNegrita).Width
		if limite := p * 0.84; limite > 0 && ancho > limite {
			r.escalon.Tam *= limite / ancho
			r.escalon.Linea = r.escalon.Tam
			ancho = Medir(r.iniciales.Text, r.escalon, SemiNegrita).Width
		}
		r.iniciales.TextSize = r.escalon.Tam
		ColocarTexto(r.iniciales, r.escalon, (p-ancho)/2, (p-r.escalon.Linea)/2)
	}
	if r.a.Presencia != SinPresencia {
		// `dot = Math.max(10, Math.round(px * 0.34))`, anclado a `-right-0.5 -bottom-0.5`,
		// que son 1,75 px FUERA de la caja por cada lado. El `border-2` va DENTRO de esos
		// `dot` (el `box-sizing: border-box` de la base de Tailwind): el aro mide `dot` y el
		// disco de color, `dot − 4`. Aquí se pintaba el disco a `dot` y el aro 4 más ancho.
		d := max(10, redondear(p*0.34))
		const fuera = 0.5 * 0.25 * tema.Rem
		x, y := p-d+fuera, p-d+fuera
		const borde = 2
		r.aro.Resize(fyne.NewSize(d, d))
		r.aro.CornerRadius = d / 2
		r.aro.Move(fyne.NewPos(x, y))
		s := d - 2*borde
		r.punto.Resize(fyne.NewSize(s, s))
		r.punto.CornerRadius = s / 2
		r.punto.Move(fyne.NewPos(x+borde, y+borde))
		if pos, tam, radio, ok := FormaPresencia(r.a.Presencia, s); ok {
			r.forma.Move(fyne.NewPos(x+borde+pos.X, y+borde+pos.Y))
			r.forma.Resize(tam)
			r.forma.CornerRadius = radio
		}
	}
}

// Refresh repinta el círculo, las iniciales Y EL PUNTO.
//
// Lo del punto no estaba, y era un fallo que ningún guardián veía: `o.Refresh()` sobre
// un rectángulo lo vuelve a pintar con el color que YA tiene, así que cambiar
// `Presencia` no cambiaba nada. En una lista da igual —cada fila construye su avatar—,
// pero el de la barra de la suite vive toda la sesión: se ponía «No molestar» y el
// punto seguía gris hasta cerrar la ventana.
//
// La otra mitad era que el punto solo EXISTÍA si había presencia al construir el
// renderer, así que una app que arrancara sin sesión —las trece— no pintaba nada cuando
// el Hub contestaba. Ahora nace siempre y se esconde (ver CreateRenderer): aparecer y
// desaparecer es `Show`/`Hide`, no rehacer el renderer.
func (r *avatarRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	cuadrado := r.a.Cuadrado
	r.circulo.FillColor = ColorAvatar(r.a.Nombre, v)
	if r.a.Foto == nil {
		if r.a.Cuadrado {
			r.iniciales.Text = InicialSola(r.a.Nombre)
		} else {
			r.iniciales.Text = Iniciales(r.a.Nombre)
		}
		r.iniciales.Color = tema.Color("neutral-0", v)
	}
	if r.a.Presencia != SinPresencia {
		r.punto.FillColor = colorPresencia(r.a.Presencia, v)
		r.aro.FillColor = tema.Color("surface", v)
		r.forma.FillColor = tema.Color("surface", v)
	}
	r.verPunto(r.a.Presencia)
	r.losa.StrokeColor = tema.Color("border", v)
	if r.a.Foto != r.fuente || r.a.Logo != r.logo || cuadrado != r.cuadrado {
		r.fuente, r.logo, r.cuadrado, r.foto.Image = r.a.Foto, r.a.Logo, cuadrado, nil
		switch {
		case r.a.Foto == nil:
		case r.a.Logo:
			// Entero y sin recortar: `contain` dentro del hueco con margen.
			r.foto.Image = r.a.Foto
		case cuadrado:
			r.foto.Image = RecorteCuadradoRedondeado(r.a.Foto, radioCuadrado)
		default:
			r.foto.Image = RecorteCircular(r.a.Foto)
		}
	}
	r.foto.FillMode = canvas.ImageFillStretch
	if r.a.Logo {
		r.foto.FillMode = canvas.ImageFillContain
	}
	conLogo := r.a.Foto != nil && r.a.Logo
	ver(r.foto, r.a.Foto != nil)
	ver(r.losa, conLogo)
	ver(r.circulo, !conLogo)
	ver(r.iniciales, r.a.Foto == nil)
	r.Layout(r.a.Size())
	for _, o := range r.objetos {
		if o.Visible() {
			o.Refresh()
		}
	}
	canvas.Refresh(r.a)
}

// LogoEnLosa es el logo de una entidad suelto, a la medida que le den: la losa blanca
// de radio 22 % con el filete de `border` y el logo entero con un 14 % de margen, que es
// lo que pinta Avatar en modo Logo pero sin sus cinco tallas fijas. Lo lleva la cuenta
// de correo externa en el menú lateral, en la caja de 17,5 de un glifo, y en la web es
// el `<img>` con las mismas clases que el `logo` de Avatar.tsx.
func LogoEnLosa(img image.Image, v tema.Variante) fyne.CanvasObject {
	losa := canvas.NewRectangle(color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	losa.StrokeWidth, losa.StrokeColor = tema.Borde, tema.Color("border", v)
	foto := canvas.NewImageFromImage(img)
	foto.FillMode, foto.ScaleMode = canvas.ImageFillContain, canvas.ImageScaleSmooth
	return container.New(logoEnLosa{losa}, losa, foto)
}

type logoEnLosa struct{ losa *canvas.Rectangle }

func (logoEnLosa) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (l logoEnLosa) Layout(objetos []fyne.CanvasObject, t fyne.Size) {
	p := min(t.Width, t.Height)
	x, y := (t.Width-p)/2, (t.Height-p)/2
	l.losa.Move(fyne.NewPos(x, y))
	l.losa.Resize(fyne.NewSize(p, p))
	l.losa.CornerRadius = radioLogo * p
	m := max(redondear(margenLogo*p), 1)
	objetos[1].Move(fyne.NewPos(x+m, y+m))
	objetos[1].Resize(fyne.NewSize(p-2*m, p-2*m))
}
