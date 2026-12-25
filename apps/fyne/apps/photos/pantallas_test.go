// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	fcanvas "fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// La ventana con la que se midió producción: 1280×800, es-ES, tema claro.
const (
	ventanaAncho float32 = 1280
	ventanaAlto  float32 = 800
)

func vistaDePrueba(t *testing.T, teca *Fototeca) Vista {
	t.Helper()
	tr, err := Traductor("es")
	if err != nil {
		t.Fatalf("no se pudo montar el traductor: %v", err)
	}
	return Vista{T: tr, Teca: teca, Ventana: ventanaAncho, Variante: tema.Claro}
}

// fotosDePrueba son las de un mes, con nombres y fechas reales para que los rótulos
// midan lo que miden.
func fotosDePrueba(n int) []api.Photo {
	base := time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC)
	fotos := make([]api.Photo, n)
	for i := range fotos {
		fotos[i] = api.Photo{
			ID: fmt.Sprintf("f%02d", i), Name: fmt.Sprintf("IMG_%04d.jpg", 1000+i),
			Width: 4032, Height: 3024, SizeBytes: 2_400_000,
			TakenAt: base.AddDate(0, 0, -i), TakenFromEXIF: i%4 != 0,
			Favorite: i%5 == 0, Camera: "Pixel 9 Pro", Lens: "6.9 mm f/1.7",
		}
	}
	return fotos
}

// tecaCargada mete una foto de verdad —un degradado, no un color plano— por cada id.
func tecaCargada(fotos []api.Photo) *Fototeca {
	f := NuevaFototeca()
	datos := pngDe(degradado(512, 384))
	for _, p := range fotos {
		f.Poner(p.ID, datos)
	}
	return f
}

func degradado(w, h int) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			m.Set(x, y, color.RGBA{
				R: uint8(x * 255 / w), G: uint8(y * 255 / h), B: 140, A: 255,
			})
		}
	}
	return m
}

// guardar deja la captura en SYTUE_CAPTURA para poder MIRARLA. Un guardián de píxel
// dice si un número cuadra; en una galería, mirarla es la otra mitad del trabajo.
func guardar(t *testing.T, nombre string, img image.Image) {
	t.Helper()
	guardarEn(t, os.Getenv("SYTUE_CAPTURA"), nombre, img)
}

func guardarEn(t *testing.T, dir, nombre string, img image.Image) {
	t.Helper()
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("no se pudo crear %s: %v", dir, err)
	}
	f, err := os.Create(filepath.Join(dir, nombre+".png"))
	if err != nil {
		t.Fatalf("no se pudo crear la captura: %v", err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("no se pudo escribir la captura: %v", err)
	}
}

// pintaPantalla pinta una pantalla entera a la ventana de referencia y devuelve la
// captura, con las miniaturas YA preparadas.
//
// A ×1 y no a ×2, al revés que los guardianes de píxel. Aquí no se mide un medio
// píxel: se comprueba que la pantalla se pinta entera sin reventar y se guarda para
// mirarla. A ×2 son 2560×1600 por captura y setenta y dos capturas, y bajo `-race`
// eso eran 404 s de suite — un coste que el pre-push y el CI pagan en cada empujón
// para no enterarse de nada más.
func pintaPantalla(t *testing.T, teca *Fototeca, o fyne.CanvasObject) image.Image {
	t.Helper()
	return pintaPantallaA(t, teca, o, ventanaAncho, ventanaAlto)
}

// pintaPantallaA es pintaPantalla a otra ventana: la de móvil, 360×740.
func pintaPantallaA(t *testing.T, teca *Fototeca, o fyne.CanvasObject, w, h float32) image.Image {
	t.Helper()
	o.Resize(fyne.NewSize(w, h))
	pintaA(t, 1, w, h, o)
	if teca != nil {
		teca.Esperar()
	}
	return pintaA(t, 1, w, h, o)
}

// TestLasDiezPantallasEnSusSeisEstados es el barrido: cada pantalla en cada estado, sin
// que nada entre en pánico y con la captura guardada.
//
// El pánico NO es una preocupación teórica: `tema.Color` revienta con un nombre de
// token desconocido AL PINTAR y no al compilar, así que una pantalla que nadie haya
// pintado puede tener un token inventado dentro. Este barrido es lo que lo saca.
func TestLasDiezPantallasEnSusSeisEstados(t *testing.T) {
	fotos := fotosDePrueba(21)
	teca := tecaCargada(fotos)
	base := vistaDePrueba(t, teca)
	estados := map[string]Estado{
		"exito": Exito, "cargando": Cargando, "vacia": Vacia,
		"error": Error, "sinconexion": SinConexion, "sinpermiso": SinPermiso,
	}
	if conRaza {
		// Ver conRaza: este barrido busca pánicos y tokens inventados, no carreras, y
		// con `-race` se comía más de la mitad de los diez minutos del paquete.
		t.Skip("con -race el barrido de capturas no cabe en el tiempo del paquete; corre sin él")
	}
	for nombre, construir := range pantallasDePrueba(fotos, base) {
		for etiqueta, e := range estados {
			t.Run(nombre+"/"+etiqueta, func(t *testing.T) {
				v := base
				v.Estado = e
				img := pintaPantalla(t, teca, construir(v))
				guardar(t, nombre+"-"+etiqueta, img)
			})
		}
	}
}

// TestLasPantallasAAnchoDeMovil pinta cada pantalla en su estado bueno a 360×740, que es
// el ancho de móvil con el que se compara la web responsive: ahí los rótulos de los
// botones pasan a ser solo icono, la galería cambia de tesela y el editor pone el panel
// debajo.
func TestLasPantallasAAnchoDeMovil(t *testing.T) {
	if conRaza {
		t.Skip("con -race el barrido de móvil no cabe en el tiempo del paquete; corre sin él")
	}
	const w, h = 360, 740
	fotos := fotosDePrueba(21)
	teca := tecaCargada(fotos)
	base := vistaDePrueba(t, teca)
	base.Ventana = w
	for nombre, construir := range pantallasDePrueba(fotos, base) {
		t.Run(nombre, func(t *testing.T) {
			guardar(t, nombre+"-movil", pintaPantallaA(t, teca, construir(base), w, h))
		})
	}
}

// TestLasPantallasEnOscuro pinta cada pantalla en su estado bueno con el tema oscuro
// elegido (el del menú de cuenta, que manda sobre el del sistema): así un token que solo
// existe en claro, o un color literal que no cambia, sale en la captura.
func TestLasPantallasEnOscuro(t *testing.T) {
	if conRaza {
		t.Skip("con -race el barrido de capturas no cabe en el tiempo del paquete; corre sin él")
	}
	tema.Elegir("oscuro")
	t.Cleanup(func() { tema.Elegir("") })
	fotos := fotosDePrueba(21)
	teca := tecaCargada(fotos)
	base := vistaDePrueba(t, teca)
	base.Variante = tema.Oscuro
	for nombre, construir := range pantallasDePrueba(fotos, base) {
		t.Run(nombre, func(t *testing.T) {
			img := pintaPantalla(t, teca, construir(base))
			guardar(t, nombre+"-oscuro", img)
			// Una esquina de la ventana: el lienzo oscuro y no el claro.
			if got := px(img, 2, int(ventanaAlto)-2); cerca(got, tema.Color("bg", tema.Claro)) {
				t.Errorf("abajo a la izquierda hay %v, el lienzo CLARO, con el tema oscuro elegido", got)
			}
		})
	}
}

// pantallasDePrueba son las diez pantallas (más la selección, favoritas y «por aquí»)
// con datos de verdad.
func pantallasDePrueba(fotos []api.Photo, base Vista) map[string]func(Vista) fyne.CanvasObject {
	grupos := Agrupar(fotos, AgruparMes, base.T)
	album := api.Album{ID: "a1", Title: "Verano en Cadaqués", CoverAssetID: "f00", Count: 21}

	return map[string]func(Vista) fyne.CanvasObject{
		"cuadricula": func(v Vista) fyne.CanvasObject {
			return PantallaGaleria(v, Galeria{Grupos: grupos})
		},
		"favoritas": func(v Vista) fyne.CanvasObject {
			return PantallaGaleria(v, Galeria{Grupos: grupos, SoloFavoritas: true})
		},
		"seleccion": func(v Vista) fyne.CanvasObject {
			return PantallaGaleria(v, Galeria{
				Grupos: grupos, EnSeleccion: true,
				Seleccion: map[string]bool{"f00": true, "f01": true, "f02": true},
			})
		},
		"albumes": func(v Vista) fyne.CanvasObject {
			// Uno con enlace público, para ver la insignia «Compartido» sobre la portada.
			compartido := album
			compartido.ID, compartido.Shared = "a2", true
			return PantallaAlbumes(v, Albumes{Lista: []api.Album{album, compartido, album}})
		},
		"album": func(v Vista) fyne.CanvasObject {
			return PantallaAlbum(v, AlbumAbierto{Album: album, Fotos: fotos})
		},
		"papelera": func(v Vista) fyne.CanvasObject {
			// Con su plazo, como la devuelve el servicio: cada una a unos días de la purga.
			ahora := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
			enPapelera := slices.Clone(fotos[:8])
			for i := range enPapelera {
				purga := ahora.Add(time.Duration(i*4) * 24 * time.Hour)
				enPapelera[i].PurgeAt = &purga
			}
			return PantallaPapelera(v, Papelera{Fotos: enPapelera, Retencion: 30, Ahora: ahora})
		},
		"repetidas": func(v Vista) fyne.CanvasObject {
			return PantallaRepetidas(v, Repetidas{Grupos: [][]api.Photo{fotos[:3], fotos[3:5]}})
		},
		"parecidas": func(v Vista) fyne.CanvasObject {
			return PantallaEncontradas(v, Encontradas{Referencias: fotos[:1], Fotos: fotos[1:13]})
		},
		"cerca": func(v Vista) fyne.CanvasObject {
			return PantallaEncontradas(v, Encontradas{
				Referencias: fotos[:1], Fotos: fotos[1:9],
				Cerca: true, Coordenadas: "42,2887, 3,2779",
			})
		},
		"publica": func(v Vista) fyne.CanvasObject {
			return PantallaPublica(v, album.Title, album.Count, fotos[:12], nil)
		},
		"visor": func(v Vista) fyne.CanvasObject {
			// Los mismos mandos que el visor de la galería en la web (`caso-photos-visor`).
			return PantallaVisor(v, Visor{
				Foto: fotos[0], ConFicha: true,
				Descripcion: "Una cala con barcas al atardecer.", HaySiguiente: true,
				ConFavorita: true, ConBorrar: true, ConDescribir: true,
			})
		},
		"editor": func(v Vista) fyne.CanvasObject {
			r := conValor(api.RecetaVacia(), api.PasoExposicion, 0.5)
			l := NuevoLienzoEditor()
			l.Poner(nrgba(bandas(600, 400)), r, FondoCrema)
			return PantallaEditor(v, Editor{Foto: fotos[0], Receta: r, Sucia: true, Lienzo: l, Cargando: v.Estado == Cargando})
		},
		"editor-ia": func(v Vista) fyne.CanvasObject {
			exp, temp := 0.3, 0.4
			return PantallaEditor(v, Editor{
				Foto: fotos[0], Receta: api.RecetaVacia(), PestanaIA: true,
				IAError: v.Traduce("editor.aiFailed"),
				IAResultado: &api.EdicionIA{
					Explicacion: "Más luz y un tono algo más cálido.",
					Ajustes:     api.AjustesIA{Exposicion: &exp, Temperatura: &temp},
				},
			})
		},
	}
}

// TestLaCuadriculaMideLoQueMideProduccion ata la galería a los números del volcado: la
// caja de contenido de 1216, con rem de 16, y la MISMA en las otras nueve páginas.
//
// Chromium con la hoja real (2026-10-04): grid en x=32, contenido 1216. Las otras
// páginas iban a `max-w-7xl px-4` (1248 en x=16) hasta el 2026-11-29, y la tira de
// pestañas saltaba 16 de lado al cambiar de una a otra: ahora todas usan `PAGINA`.
//
// VISTO EN ROJO devolviendo a `CajaPagina` su `max-w-7xl px-4`: 1248 en 16.
func TestLaCuadriculaMideLoQueMideProduccion(t *testing.T) {
	web := webref.Read(t, "apps/frontend/apps/photos/src/components/Marco.tsx")
	if trozo := `export const PAGINA = 'mx-auto w-full max-w-screen-2xl px-4 py-6 lg:px-8';`; !strings.Contains(web, trozo) {
		t.Errorf("la web ya no dice %q: la caja de página de aquí ha dejado de ser la suya", trozo)
	}
	x, ancho := CajaGaleria(1280)
	if x != 32 {
		t.Errorf("la caja de la galería empieza en %v y Chromium la mide en 32", x)
	}
	if ancho != 1216 {
		t.Errorf("la caja mide %v y Chromium mide 1216", ancho)
	}
	// Y la de las otras nueve es la misma, a cualquier ancho: la tira de pestañas no se
	// mueve al pasar de «Fotos» a «Álbumes».
	for _, ventana := range []float32{390, 1280, 1920} {
		gx, ga := CajaGaleria(ventana)
		if px, pa := CajaPagina(ventana); px != gx || pa != ga {
			t.Errorf("a %v la caja de página mide %v en x=%v y la de la galería %v en %v", ventana, pa, px, ga, gx)
		}
	}
}

// TestLaNavSonCincoPestanasDe32: Chromium (2026-10-04), con la hoja compartida
// real, rem de 16 y los cinco rótulos de Nav.tsx anteriores a Compartido conmigo.
func TestLaNavSonCincoPestanasDe32(t *testing.T) {
	v := vistaDePrueba(t, nil)
	n := Nav(v, SecFotos, nil)
	if len(n.Objects) != 6 {
		t.Fatalf("la nav tiene %d pestañas y Nav.tsx pinta 6", len(n.Objects))
	}
	const total = 453.703
	anchos := []float32{70.797, 91.016, 89.609, 96.578, 89.703}
	cinco := append(append([]fyne.CanvasObject{}, n.Objects[:SecCompartidos]...), n.Objects[SecCompartidos+1:]...)
	for i, o := range cinco {
		m := o.MinSize()
		if m.Height != 32 || m.Width < anchos[i]-0.25 || m.Width > anchos[i]+0.25 {
			t.Errorf("la pestaña %d mide %v; Chromium da %.3f × 32", i, m, anchos[i])
		}
	}
	nueva := n.Objects[SecCompartidos].MinSize()
	if nueva.Height != 32 {
		t.Errorf("Compartido conmigo mide %v y h-8 son 32", nueva.Height)
	}
	if got := n.MinSize().Width - nueva.Width - HuecoNav; got < total-0.25 || got > total+0.25 {
		t.Errorf("las cinco pestañas miden %v; Chromium da %v", got, float32(total))
	}
}

// TestElGlifoDeRepetidasEsElDeNavTsx: «repetidas» es un glifo PROPIO de esta app y no
// está en el catálogo compartido —en la web tampoco—, así que su guardián es este:
// compara la `d` con la que hay escrita en Nav.tsx.
//
// Sin él, el glifo se copia una vez y se queda atrás para siempre, que es exactamente
// lo que le pasó a los doce `middleware.ts`.
func TestElGlifoDeRepetidasEsElDeNavTsx(t *testing.T) {
	fuente := webref.Read(t, "apps/frontend/apps/photos/src/components/Nav.tsx")
	i := strings.Index(fuente, "function GlifoRepetidas")
	if i < 0 {
		t.Fatal("Nav.tsx ya no declara `GlifoRepetidas`: el espejo hay que rehacerlo")
	}
	m := regexp.MustCompile(`<(?:path|Glifo) d="([^"]+)"`).FindStringSubmatch(fuente[i:])
	if m == nil {
		t.Fatal("`GlifoRepetidas` ya no tiene un `d=…`")
	}
	if m[1] != glifoRepetidas {
		t.Errorf("el glifo de «repetidas» ha cambiado en Nav.tsx:\n  web:  %s\n  aquí: %s", m[1], glifoRepetidas)
	}
}

// TestLaPestanaActivaLlevaFondoYLaOtraNo: `bg-selected` en la activa y nada en las demás.
func TestLaPestanaActivaLlevaFondoYLaOtraNo(t *testing.T) {
	v := vistaDePrueba(t, nil)
	for _, c := range []struct {
		activa bool
		quiero color.NRGBA
		que    string
	}{
		{true, tokens.SobreSRGB(tema.Color("selected", tema.Claro), blanco), "bg-selected"},
		{false, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, "el lienzo, sin fondo propio"},
	} {
		p := NuevaPestanaNav(v.Traduce("nav.photos"), iconosNav[SecFotos], c.activa, nil)
		m := MedidaPestanaNav(p)
		p.Resize(m)
		img := pinta(t, m.Width+8, m.Height+8, p)
		// Una esquina de dentro de la pestaña, lejos del icono y del rótulo.
		got := px(img, int(m.Width*escala)-4, int(m.Height*escala)/2)
		if !cerca(got, c.quiero) {
			t.Errorf("con activa=%v la pestaña pinta %v y toca %s (%v)", c.activa, got, c.que, c.quiero)
		}
	}
}

// TestLaTeselaSeleccionadaLlevaSuAnillo: el `ring-2 ring-primary` va POR FUERA de la
// caja (es un box-shadow, no un borde), así que ni encoge la foto ni la desplaza.
func TestLaTeselaSeleccionadaLlevaSuAnillo(t *testing.T) {
	lado := float32(201.078)
	teca := tecaCargada([]api.Photo{{ID: "a"}})
	m := NuevaMiniatura(api.Photo{ID: "a", Name: "a.jpg"}, teca)
	m.Seleccionando, m.Seleccionada, m.Rotulo = true, true, "Seleccionar a.jpg"
	m.Resize(fyne.NewSize(lado, lado))
	// Se pinta con margen a la izquierda para que el anillo, que sale de la caja,
	// quepa dentro del lienzo.
	desplazada := m
	desplazada.Move(fyne.NewPos(8, 8))
	pinta(t, lado+24, lado+24, desplazada)
	teca.Esperar()
	img := pinta(t, lado+24, lado+24, desplazada)
	// Un píxel a la izquierda del borde de la tesela: ahí va el anillo.
	got := px(img, int(7*escala), int((8+lado/2)*escala))
	if quiero := tema.Color("primary", tema.Claro); !cerca(got, quiero) {
		t.Errorf("a un píxel por fuera de la tesela hay %v y el anillo es `primary` %v", got, quiero)
	}
	guardar(t, "tesela-seleccionada", img)
}

// TestElArcoDeLaTeselaSeFundeYNoSeEnnegrece es el guardián de un fallo que NINGÚN
// número enseñó: el arco de la esquina salía como una línea casi negra porque
// `image.RGBA` es alfa PREMULTIPLICADO y `redondear` bajaba solo el byte del alfa,
// dejando píxeles con R por encima de A que desbordan al desmultiplicar.
//
// Se comprueba en el mapa de bits y no en la captura: un píxel del arco tiene que
// quedar entre el negro y el color de la foto, nunca por debajo.
func TestElArcoDeLaTeselaSeFundeYNoSeEnnegrece(t *testing.T) {
	// Una fuente gris uniforme: así el único gradiente posible en la esquina es el
	// del desvanecido.
	gris := image.NewRGBA(image.Rect(0, 0, 256, 256))
	for y := range 256 {
		for x := range 256 {
			gris.Set(x, y, color.RGBA{R: 200, G: 200, B: 200, A: 255})
		}
	}
	m := recortarYEscalar(pngDe(gris), 200, 200, 8)
	for _, p := range [][2]int{{1, 2}, {2, 1}, {2, 2}, {3, 3}} {
		c := m.RGBAAt(p[0], p[1])
		// Premultiplicado: ningún canal puede pasar del alfa.
		if c.R > c.A || c.G > c.A || c.B > c.A {
			t.Errorf("en (%d,%d) hay %v con alfa %d: un canal por encima del alfa desborda "+
				"al desmultiplicar y pinta casi negro", p[0], p[1], c, c.A)
		}
		// Y el color desmultiplicado tiene que seguir siendo el gris de la fuente.
		// Solo donde el alfa da para comprobarlo: premultiplicar y volver a dividir
		// con enteros pierde precisión, y con un alfa de 19 el redondeo ya vale 13
		// niveles. Ahí no se ve nada; lo que se veía era el desbordamiento.
		if c.A >= 64 {
			if recto := int(c.R) * 255 / int(c.A); recto < 194 || recto > 206 {
				t.Errorf("en (%d,%d) el color sin premultiplicar es %d y la fuente es 200",
					p[0], p[1], recto)
			}
		}
	}
}

// TestLaPapeleraVaEnLasMismasFilas: la papelera era la única rejilla con la proporción
// de cada foto; ahora todas las de Photos son las filas justificadas de la galería.
func TestLaPapeleraVaEnLasMismasFilas(t *testing.T) {
	v := vistaDePrueba(t, nil)
	p := PantallaPapelera(v, Papelera{Fotos: fotosDePrueba(3)})
	if !tieneLayout(p, func(l fyne.Layout) bool { _, ok := l.(Filas); return ok }) {
		t.Error("la papelera no usa las filas justificadas")
	}
}

// tieneLayout dice si algún contenedor del árbol usa un layout que cumple eso.
func tieneLayout(o fyne.CanvasObject, es func(fyne.Layout) bool) bool {
	c, ok := o.(*fyne.Container)
	if !ok {
		return false
	}
	if c.Layout != nil && es(c.Layout) {
		return true
	}
	for _, h := range c.Objects {
		if tieneLayout(h, es) {
			return true
		}
	}
	return false
}

// TestElRecuentoUsaElPluralDelIdioma: «1 foto» y «21 fotos» salen del catálogo, no de
// concatenar una «s».
func TestElRecuentoUsaElPluralDelIdioma(t *testing.T) {
	v := vistaDePrueba(t, nil)
	uno, varias := Recuento(v, "gallery.photoCount", 1), Recuento(v, "gallery.photoCount", 21)
	if uno != "1 foto" {
		t.Errorf("de una foto dice %q", uno)
	}
	if uno == varias {
		t.Errorf("«1» y «21» dan el mismo texto (%q): el plural no se está aplicando", uno)
	}
	if !strings.Contains(varias, "21") {
		t.Errorf("el recuento de 21 es %q y no lleva el número", varias)
	}
}

// TestLosSeisEstadosDicenAlgoDistinto: los cinco que no son éxito tienen que pintar
// algo, y textos distintos entre sí. Sin esto, «sin conexión» y «sin permiso» podrían
// enseñar lo mismo y nadie lo notaría.
func TestLosSeisEstadosDicenAlgoDistinto(t *testing.T) {
	v := vistaDePrueba(t, nil)
	vistos := map[string]Estado{}
	for _, e := range []Estado{Cargando, Vacia, Error, SinConexion, SinPermiso} {
		w := v
		w.Estado = e
		cuerpo := CuerpoDeEstado(w, EstadoVacio(w, "gallery.empty.title", "gallery.empty.description", nil))
		if cuerpo == nil {
			t.Errorf("el estado %d no pinta nada", e)
			continue
		}
		texto := textoDe(cuerpo)
		if otro, ya := vistos[texto]; ya {
			t.Errorf("los estados %d y %d dicen lo mismo (%q)", otro, e, texto)
		}
		vistos[texto] = e
	}
	w := v
	w.Estado = Exito
	if CuerpoDeEstado(w, nil) != nil {
		t.Error("el estado de éxito pinta un cuerpo de estado: tiene que dejar paso a los datos")
	}
}

// textoDe saca lo que dice un cuerpo de estado, sea un `EmptyState` o un párrafo.
func textoDe(o fyne.CanvasObject) string {
	switch t := o.(type) {
	case *ui.Vacio:
		return t.Titulo + "|" + t.Descripcion
	case *fcanvas.Text:
		return t.Text
	}
	return fmt.Sprintf("%T", o)
}

// TestElDeslizadorSeMueveConLasFlechas: el editor tiene cuatro y sin teclado no los
// mueve quien no puede arrastrar.
func TestElDeslizadorSeMueveConLasFlechas(t *testing.T) {
	d := ui.NuevoDeslizador(-5, 5, 0, nil)
	d.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if d.Valor <= 0 {
		t.Errorf("la flecha derecha dejó el valor en %v y tenía que subir", d.Valor)
	}
	d.Poner(100)
	if d.Valor != 5 {
		t.Errorf("el valor se fue a %v y el tope es 5", d.Valor)
	}
	d.Poner(-100)
	if d.Valor != -5 {
		t.Errorf("el valor se fue a %v y el suelo es −5", d.Valor)
	}
}

// TestLosAjustesSonLosCuatroDeEditorTsx: los cuatro deslizadores en el orden de
// `DESLIZADORES` y con los recorridos de `RANGOS`, leídos de la web.
func TestLosAjustesSonLosCuatroDeEditorTsx(t *testing.T) {
	ajustes := webref.Read(t, "apps/frontend/apps/photos/src/editor/ajustes.ts")
	receta := webref.Read(t, "apps/frontend/apps/photos/src/editor/receta.ts")
	orden := "DESLIZADORES: readonly Deslizador[] = [\n  '" + strings.Join(Deslizadores[:], "',\n  '") + "',\n]"
	if !strings.Contains(ajustes, orden) {
		t.Errorf("ajustes.ts ya no lleva los deslizadores en el orden %v", Deslizadores)
	}
	if lo, hi := rangoAjuste(api.PasoEnderezar); !strings.Contains(receta, fmt.Sprintf("enderezar: { grados: [%g, %g] }", lo, hi)) {
		t.Errorf("enderezar ya no va de %v a %v grados en la web", lo, hi)
	}
	for _, tipo := range Deslizadores {
		lo, hi := rangoAjuste(tipo)
		if l := fmt.Sprintf("%s: { valor: [%g, %g] }", tipo, lo, hi); !strings.Contains(receta, l) {
			t.Errorf("receta.ts ya no dice %q", l)
		}
	}
}

// TestLosMesesSalenDelIdioma: el rótulo de un mes lo formatea el catálogo de fechas y
// no un `Format()` de Go con nombres en inglés.
func TestLosMesesSalenDelIdioma(t *testing.T) {
	v := vistaDePrueba(t, nil)
	g := Agrupar(fotosDePrueba(3), AgruparMes, v.T)
	if len(g) == 0 {
		t.Fatal("no salió ningún mes")
	}
	quiero := i18n.FormatMonthYear("es", time.Date(2026, 9, 14, 0, 0, 0, 0, time.UTC))
	if g[0].Titulo != quiero {
		t.Errorf("el mes se llama %q y el catálogo de fechas dice %q", g[0].Titulo, quiero)
	}
}

// TestLaCabeceraDelAlbumEncogeElTituloYParteLosMandos: a 1280 todo en una fila y el
// título entero; a ancho de teléfono el título se trunca (puede no caber ni la elipsis)
// y los mandos se parten en su
// hueco sin salirse, como `truncate` y el `ml-auto flex-wrap` de AlbumView.tsx.
func TestLaCabeceraDelAlbumEncogeElTituloYParteLosMandos(t *testing.T) {
	v := vistaDePrueba(t, nil)
	al := api.Album{ID: "a", Title: "Verano en Cadaqués con la familia", Shared: true}
	cabecera := func(ancho float32) (*fyne.Container, *cabeceraAlbum) {
		p := PantallaAlbum(v, AlbumAbierto{Album: al, Fotos: fotosDePrueba(3)})
		// La cabecera es el segundo bloque de la pila de dentro del marco.
		c := p.Objects[1].(*fyne.Container).Objects[1].(*fyne.Container)
		l := c.Layout.(*cabeceraAlbum)
		c.Resize(fyne.NewSize(ancho, ui.AltoA(c, ancho)))
		return c, l
	}
	_, l := cabecera(1092)
	if l.titulo.Text != al.Title {
		t.Errorf("a 1092 el título sale como %q y cabe entero", l.titulo.Text)
	}
	c, l := cabecera(328)
	if l.titulo.Text == al.Title || (l.titulo.Text != "" && !strings.HasSuffix(l.titulo.Text, "…")) {
		t.Errorf("a 328 el título no se trunca (%q) y no cabe", l.titulo.Text)
	}
	if d := l.derecha; d.Position().X+d.Size().Width > 328.01 || ui.AltoA(c, 328) <= tema.TextoLG.Linea {
		t.Errorf("los mandos acaban en %v (el ancho es 328) y la cabecera mide %v: no se partieron",
			d.Position().X+d.Size().Width, ui.AltoA(c, 328))
	}
	// Al lado del título los mandos quedaban en una columna que pisaba el recuento.
	for _, o := range c.Objects[:len(c.Objects)-1] {
		if abajo := o.Position().Y + o.Size().Height; l.derecha.Position().Y < abajo {
			t.Errorf("a 328 los mandos empiezan en %v y pisan la fila del título, que acaba en %v", l.derecha.Position().Y, abajo)
		}
	}
}

// TestLaTiraDeMesesEnsenyaElElegido: la pantalla se rehace al saltar a un mes, y en un
// teléfono la tira volvía al principio y lo dejaba fuera.
func TestLaTiraDeMesesEnsenyaElElegido(t *testing.T) {
	v := vistaDePrueba(t, nil)
	v.Ventana = 390
	b := BarraDeAnyos(v, []api.TimelineYear{{Year: 2025, Count: 9}, {Year: 2024, Count: 9}}, "2025-11", nil).(*fyne.Container)
	b.Resize(fyne.NewSize(358, ui.AltoA(b, 358)))
	var tira *ui.TiraDeslizable
	for _, o := range b.Objects {
		if c, ok := o.(*fyne.Container); ok {
			tira = c.Objects[0].(*ui.TiraDeslizable) // la última es la de los meses
		}
	}
	nov := tira.Objetos[10]
	if x := nov.Position().X; x < 0 || x+nov.Size().Width > 358.01 {
		t.Errorf("noviembre queda de %v a %v en una tira de 358", x, x+nov.Size().Width)
	}
}

// TestElAreaDeLaPeticionMideLoDeLaWeb: el `<textarea rows={3} class="p-2 text-xs">` de
// Sytue AI mide 66 de alto en Chromium (tres líneas de 16, p-2 y dos bordes), y la
// marca de agua se va en cuanto hay texto.
func TestElAreaDeLaPeticionMideLoDeLaWeb(t *testing.T) {
	a := NuevaAreaPeticion(vistaDePrueba(t, nil))
	if h := a.MinSize().Height; h != 66 {
		t.Errorf("el área mide %v de alto y la web, 66", h)
	}
	if a.marca.Hidden {
		t.Fatal("vacía no enseña la marca de agua")
	}
	a.Editor.SetText("Más cálida")
	if !a.marca.Hidden || a.Texto() != "Más cálida" {
		t.Errorf("con texto la marca sigue (%v) o el texto es %q", !a.marca.Hidden, a.Texto())
	}
}

// TestLosFondosSonLosNeutrosDeLaWeb: cada fondo del lienzo, el borde de su muestra y los
// cuadros del damero son el mismo escalón de la escala de neutros que pinta
// `fondoLienzo.ts`, y siguen al color de la suite: con cobalto, el claro ya no es el de
// petróleo. Los literales de la paleta antigua (el crema y el grafito) no vuelven.
func TestLosFondosSonLosNeutrosDeLaWeb(t *testing.T) {
	web := webref.Read(t, "apps/frontend/apps/photos/src/lib/fondoLienzo.ts")
	for _, viejo := range []string{"#faf9f6", "#131619", "#ffffff", "rgba("} {
		if strings.Contains(web, viejo) {
			t.Errorf("fondoLienzo.ts vuelve a tener el literal %q", viejo)
		}
	}
	casos := []struct {
		nombre string
		got    func() color.NRGBA
		token  string
		web    string
	}{
		{"crema", FondoCrema.colorFondo, "neutral-100", "backgroundColor: 'var(--sytue-neutral-100)'"},
		{"blanco", FondoBlanco.colorFondo, "neutral-0", "backgroundColor: 'var(--sytue-neutral-0)'"},
		{"oscuro", FondoOscuro.colorFondo, "neutral-900", "backgroundColor: 'var(--sytue-neutral-900)'"},
		{"damero", FondoDamero.colorFondo, "neutral-0", "'border-neutral-300 bg-neutral-0 bg-["},
		{"cuadros del lienzo", func() color.NRGBA { return pintarDameroCon(2, 1, 1).NRGBAAt(1, 0) }, "neutral-200", "repeating-conic-gradient(var(--sytue-neutral-200) 0% 25%"},
		{"cuadros de la muestra", cuadroDamero, "neutral-300", "repeating-conic-gradient(var(--sytue-neutral-300)_0%_25%"},
		{"borde de la muestra clara", func() color.NRGBA { return bordeMuestra(FondoCrema) }, "neutral-300", "'border-neutral-300 bg-neutral-100'"},
		{"borde de la muestra oscura", func() color.NRGBA { return bordeMuestra(FondoOscuro) }, "neutral-700", "'border-neutral-700 bg-neutral-900'"},
	}
	t.Cleanup(func() { tema.ElegirColor("") })
	for _, paleta := range []string{"", "cobalto"} {
		tema.ElegirColor(paleta)
		for _, c := range casos {
			if !strings.Contains(web, c.web) {
				t.Errorf("%s: la web ya no dice %q", c.nombre, c.web)
			}
			if got, want := c.got(), tema.Color(c.token, tema.Claro); got != want {
				t.Errorf("%s con el color %q: %v, quería --sytue-%s %v", c.nombre, paleta, got, c.token, want)
			}
		}
	}
	tema.ElegirColor("cobalto")
	cobalto := FondoCrema.colorFondo()
	tema.ElegirColor("")
	if cobalto == FondoCrema.colorFondo() {
		t.Error("el fondo claro no sigue al color de la suite")
	}
}

// TestElMenuDeFondosLlevaSuMuestra: delante de cada fondo, `h-3 w-3 rounded-full
// border` con su relleno y su borde, y en el damero sus cuadros de 3 px recortados al
// círculo: el de arriba en el centro, pintado; el hueco de la esquina, del fondo; y el
// cuadro de la baldosa de abajo, que se sale del círculo, blanco fuera de él.
func TestElMenuDeFondosLlevaSuMuestra(t *testing.T) {
	for _, c := range []struct {
		f    FondoLienzo
		x, y float32
		want color.NRGBA
	}{
		{FondoOscuro, 5.25, 5.25, FondoOscuro.colorFondo()},
		{FondoOscuro, 5.25, 0.75, bordeMuestra(FondoOscuro)},
		{FondoCrema, 5.25, 5.25, FondoCrema.colorFondo()},
		{FondoDamero, 5.5, 2.5, cuadroDamero()},
		{FondoDamero, 2.5, 2.5, FondoDamero.colorFondo()},
		{FondoDamero, 5.25, 5.25, FondoDamero.colorFondo()},
		{FondoDamero, 10.5, 11.5, blanco}, // a más de 6 del centro: fuera, aunque caiga en un cuadro
	} {
		img := pintaA(t, 2, LadoGlifoFondo, LadoGlifoFondo, muestraFondo(c.f, LadoGlifoFondo, 6).Objeto())
		if got := px(img, int(c.x*2), int(c.y*2)); !cerca(got, c.want) {
			t.Errorf("muestra %s en (%.2f, %.2f): %v, quería %v", c.f, c.x, c.y, got, c.want)
		}
	}
}

// TestLaMuestraElegidaCreceUnDiezPorCiento: h-6 w-6 son 24 px y scale-110
// extiende el radio a 13,2. A 12,5 del centro cae su borde y el exterior sin elegir.
func TestLaMuestraElegidaCreceUnDiezPorCiento(t *testing.T) {
	v := vistaDePrueba(t, nil)
	for _, c := range []struct {
		elegida bool
		want    color.NRGBA
	}{
		{true, bordeMuestra(FondoOscuro)},
		{false, blanco},
	} {
		m := NuevaMuestraFondo(v, FondoOscuro, c.elegida, nil)
		m.Move(fyne.NewPos(10, 10))
		m.Resize(fyne.NewSize(LadoMuestraFondo, LadoMuestraFondo))
		img := pintaA(t, 2, 42, 42, m)
		// A 12,5 px del centro: dentro del borde de la muestra crecida (radio 13,2, borde
		// de 1,1) y fuera de la de siempre (radio 12). Es el píxel de dispositivo 69
		// entero, lejos del antialias de los dos bordes del anillo del borde.
		centro := 10 + LadoMuestraFondo/2
		if got := px(img, int((centro+12.5)*2), int(centro*2)); !cerca(got, c.want) {
			t.Errorf("elegida=%v: a 12,5 px del centro hay %v y se esperaba %v", c.elegida, got, c.want)
		}
	}
	if EscalaMuestra(false, true) != 1.05 || EscalaMuestra(true, true) != 1.1 {
		t.Error("`hover:scale-105` en las demás y `scale-110` en la elegida, también con el puntero encima")
	}
}

// TestLaCabeceraDelMesNoSeParteEnTresEnUnTelefono: seleccionando, en un teléfono, el mes
// y «Seleccionar el mes» van en la primera línea —cada uno entero, en su extremo— y el
// recuento baja a su renglón, a todo el ancho. Desde `sm` siguen los tres en una fila,
// donde solo el recuento encoge. Es el `flex-wrap` del `<h2>` de PhotosApp.tsx con
// `max-sm:order-last max-sm:basis-full` en el recuento y `max-sm:ml-auto` en el botón.
//
// VISTO EN ROJO con la fila única de antes en el teléfono: a 328 el mes mide dos
// líneas («septiembre de» y «2026») y el botón otras dos.
func TestLaCabeceraDelMesNoSeParteEnTresEnUnTelefono(t *testing.T) {
	web := webref.Read(t, "apps/frontend/apps/photos/src/components/PhotosApp.tsx")
	for _, trozo := range []string{
		`sticky z-10 flex flex-wrap items-center gap-x-3 gap-y-0.5 bg-[var(--sytue-sheet-bg)] py-2 text-sm font-semibold',`,
		`<span class="whitespace-nowrap">{grupo.titulo}</span>`,
		`seleccion !== null && 'max-sm:order-last max-sm:basis-full',`,
		`class="tracking-normal whitespace-nowrap normal-case max-sm:ml-auto pointer-coarse:relative pointer-coarse:-my-2"`,
	} {
		if !strings.Contains(web, trozo) {
			t.Errorf("la web ya no dice %q: la cabecera del mes de aquí ha dejado de ser la suya", trozo)
		}
	}
	g := GrupoMes{Titulo: "septiembre de 2026", Aproximadas: 4, Fotos: fotosDePrueba(2)}
	seleccionando := Galeria{EnSeleccion: true, Seleccion: map[string]bool{}}
	unaLinea := func(o fyne.CanvasObject, e tema.Escalon) bool { return o.Size().Height < 1.5*e.Linea }

	// En el teléfono.
	v := vistaDePrueba(t, nil)
	v.Ventana = 360
	cab := cabeceraMes(v, g, seleccionando)
	pila, ok := cab.(*fyne.Container).Objects[1].(*fyne.Container)
	if !ok {
		t.Fatal("la cabecera ya no lleva la fila dentro de su fondo")
	}
	dos, ok := pila.Layout.(DosRenglones)
	if !ok {
		t.Fatalf("en el teléfono, seleccionando, la cabecera no va en dos renglones: %T", pila.Layout)
	}
	const ancho = 328
	pila.Resize(fyne.NewSize(ancho, ui.AltoA(pila, ancho)))
	pila.Layout.Layout(pila.Objects, pila.Size())
	arriba, recuento := pila.Objects[0].(*fyne.Container), pila.Objects[1]
	arriba.Layout.Layout(arriba.Objects, arriba.Size())
	mes, boton := arriba.Objects[0], arriba.Objects[1]
	if !unaLinea(mes, tema.TextoSM) || !unaLinea(boton, tema.TextoXS) || !unaLinea(recuento, tema.TextoXS) {
		t.Errorf("el mes mide %v, el botón %v y el recuento %v de alto; van cada uno en una línea", mes.Size().Height, boton.Size().Height, recuento.Size().Height)
	}
	if mes.Position().X != 0 || boton.Position().X+boton.Size().Width < ancho-0.75 || boton.Position().X+boton.Size().Width > ancho+0.75 {
		t.Errorf("el mes está en %v y el botón acaba en %v; van en los extremos de los %v", mes.Position().X, boton.Position().X+boton.Size().Width, float32(ancho))
	}
	if recuento.Position().X != 0 || recuento.Position().Y < arriba.Position().Y+arriba.Size().Height || recuento.Size().Width != ancho {
		t.Errorf("el recuento está en %v con %v de ancho; va debajo, a todo el ancho", recuento.Position(), recuento.Size().Width)
	}
	if got, quiero := ui.AltoA(cab, ancho), 2*dos.RellenoY+arriba.Size().Height+dos.Hueco+tema.TextoXS.Linea; got < quiero-0.01 || got > quiero+0.01 {
		t.Errorf("la cabecera mide %v y son %v: su `py-2`, la línea del mes, el hueco y la del recuento", got, quiero)
	}
	// Sin seleccionar no hay botón: una fila, como siempre.
	if _, es := cabeceraMes(v, g, Galeria{}).(*fyne.Container).Objects[1].(*fyne.Container).Layout.(FilaEncoge); !es {
		t.Error("sin seleccionar la cabecera del teléfono deja de ser una fila")
	}

	// Desde `sm`, una fila: el mes y el botón no encogen; el recuento, sí.
	v.Ventana = ventanaAncho
	fila := cabeceraMes(v, g, seleccionando).(*fyne.Container).Objects[1].(*fyne.Container)
	f, ok := fila.Layout.(FilaEncoge)
	if !ok {
		t.Fatal("desde `sm` la cabecera del mes no es una fila que encoge")
	}
	if f.Piezas[0].Min != f.Piezas[0].Max || f.Piezas[2].Min != f.Piezas[2].Max || f.Piezas[1].Min >= f.Piezas[1].Max {
		t.Errorf("el mes y el botón no se parten y el recuento sí: %+v", f.Piezas)
	}
	fila.Resize(fyne.NewSize(1216, ui.AltoA(fila, 1216)))
	fila.Layout.Layout(fila.Objects, fila.Size())
	for i, obj := range fila.Objects {
		if obj.Position().X < 0 || obj.Position().X+obj.Size().Width > 1216+0.75 || obj.Size().Height > fila.Size().Height {
			t.Errorf("a 1216 el hijo %d sale del encabezado: %v %v", i, obj.Position(), obj.Size())
		}
	}
}

// TestLosAlbumesVanDeDosEnDosEnUnTelefono: la rejilla de tarjetas de álbum es
// `grid-cols-2` por debajo de `sm` y el `auto-fill` de 11rem desde ahí (`lib/rejilla.ts`
// en la web). A 390 quedan 358 de ancho: dos columnas de 171 con `gap-4`, y no una
// portada de 358 × 268 por álbum.
//
// VISTO EN ROJO con `ui.RejillaAlbumes()` a secas en el teléfono: una columna de 358.
func TestLosAlbumesVanDeDosEnDosEnUnTelefono(t *testing.T) {
	web := webref.Read(t, "apps/frontend/apps/photos/src/lib/rejilla.ts")
	for _, trozo := range []string{
		`const COLUMNAS = 'grid grid-cols-2 sm:grid-cols-[repeat(auto-fill,minmax(11rem,1fr))]';`,
		"export const REJILLA_ALBUMES = `${COLUMNAS} gap-4 sm:gap-6`;",
		"export const REJILLA_COMPARTIDOS = `${COLUMNAS} gap-3`;",
	} {
		if !strings.Contains(web, trozo) {
			t.Errorf("la web ya no dice %q: la rejilla de álbumes de aquí ha dejado de ser la suya", trozo)
		}
	}
	_, ancho := CajaPagina(390)
	movil := rejillaDeAlbumes(390, HuecoAlbumes)
	if movil.Columnas(ancho) != 2 || movil.Hueco != tema.Espacio(4) || movil.AnchoColumna(ancho) != 171 {
		t.Errorf("a 390 salen %d columnas de %v con %v de hueco; son dos de 171 a 16", movil.Columnas(ancho), movil.AnchoColumna(ancho), movil.Hueco)
	}
	if c := rejillaDeAlbumes(390, HuecoCompartidos); c.Columnas(ancho) != 2 || c.Hueco != tema.Espacio(3) {
		t.Errorf("«Compartido conmigo» a 390: %d columnas a %v; son dos a 12", c.Columnas(ancho), c.Hueco)
	}
	_, ancho = CajaPagina(1280)
	if r := rejillaDeAlbumes(1280, HuecoAlbumes); r.Fijas != 0 || r.Hueco != tema.Espacio(6) || r.Min != 11*tema.Rem || r.Columnas(ancho) != 6 {
		t.Errorf("a 1280 la rejilla es %+v con %d columnas; es el `auto-fill` de 11rem a 24, seis columnas", r, r.Columnas(ancho))
	}
	// Y en la pantalla: dos tarjetas por fila, la segunda a la derecha de la primera.
	v := vistaDePrueba(t, nil)
	v.Ventana = 390
	lista := []api.Album{{ID: "a", Title: "Verano", Count: 3}, {ID: "b", Title: "Invierno", Count: 1}, {ID: "c", Title: "Otoño"}}
	pantalla := PantallaAlbumes(v, Albumes{Lista: lista})
	pintaPantallaA(t, nil, pantalla, 390, 844)
	var tarjetas []fyne.CanvasObject
	var buscar func(fyne.CanvasObject)
	buscar = func(o fyne.CanvasObject) {
		c, ok := o.(*fyne.Container)
		if !ok {
			return
		}
		if _, es := c.Layout.(ui.Rejilla); es && len(c.Objects) == len(lista) {
			tarjetas = c.Objects
			return
		}
		for _, h := range c.Objects {
			buscar(h)
		}
	}
	buscar(pantalla)
	if len(tarjetas) != 3 {
		t.Fatalf("no encuentro la rejilla con las tres tarjetas (%d)", len(tarjetas))
	}
	if a, b, c := tarjetas[0], tarjetas[1], tarjetas[2]; a.Position().Y != b.Position().Y || b.Position().X <= a.Position().X || c.Position().Y <= a.Position().Y || c.Position().X != a.Position().X {
		t.Errorf("las tarjetas están en %v, %v y %v; van de dos en dos", a.Position(), b.Position(), c.Position())
	}
}

// TestElVeloDelRecorteNoPasaDeLaFoto: como el `overflow-hidden` de MarcoDelRecorte.tsx,
// oscurece la foto fuera del marco y deja encendidos la cabecera, el panel (donde está
// «Aplicar el recorte») y el resto del lienzo.
//
// VISTO EN ROJO con el velo de antes, que se salía 9999 px del lienzo.
func TestElVeloDelRecorteNoPasaDeLaFoto(t *testing.T) {
	v := vistaDePrueba(t, nil)
	pinta := func(recortando bool) image.Image {
		l := NuevoLienzoEditor()
		l.Poner(nrgba(bandas(600, 400)), api.RecetaVacia(), FondoCrema)
		l.Recortando = recortando
		l.Marco = &Marco{X: 0.25, Y: 0.25, W: 0.5, H: 0.5}
		return pintaPantalla(t, nil, PantallaEditor(v, Editor{Foto: fotosDePrueba(1)[0], Receta: api.RecetaVacia(), Lienzo: l}))
	}
	claro, oscuro := pinta(false), pinta(true)
	for _, p := range []image.Point{{1250, 780}, {640, 5}, {4, 400}} {
		if c, o := px(claro, p.X, p.Y), px(oscuro, p.X, p.Y); !cerca(o, c) {
			t.Errorf("en %v, fuera de la foto, había %v y con el recorte hay %v", p, c, o)
		}
	}
	// La foto, de 600×400, va centrada en los 960×752 del lienzo; el marco, en su mitad.
	c, o := px(claro, 200, 300), px(oscuro, 200, 300)
	want := color.NRGBA{R: uint8(float32(c.R)*0.45 + 0.5), G: uint8(float32(c.G)*0.45 + 0.5), B: uint8(float32(c.B)*0.45 + 0.5), A: 255}
	if !cerca(o, want) {
		t.Errorf("en la foto, fuera del marco, hay %v y el velo al 55 %% sobre %v daría %v", o, c, want)
	}
}

// TestElRotuloDeLaDescripcionCabeEnUnTelefono: el rótulo mide lo que su contenido sin
// pasar de `max-w-xl` ni de lo que deja el `inset-x-4` (`absolute inset-x-4 mx-auto
// w-fit max-w-xl`). Chromium con las clases de PhotosApp.tsx (2026-11-29, «Una cala
// con barcas al atardecer.»): 290,594 de ancho a 390 y a 1280, y 60,5 y 61,875 de alto
// (el texto va en `text-xs` por debajo de `sm`).
//
// Hasta el 2026-11-29 iba centrado con `left-1/2 -translate-x-1/2`, que no deja pasar
// de la MITAD del hueco: en un teléfono de 360 medía 180 × 99, con el título en dos
// líneas y «Ver en la ficha» saliéndose de la caja.
//
// VISTO EN ROJO con el tope de `t.Width/2` de antes: a 390 el rótulo mide 195.
func TestElRotuloDeLaDescripcionCabeEnUnTelefono(t *testing.T) {
	web := webref.Read(t, "apps/frontend/apps/photos/src/components/Visor.tsx")
	if trozo := `class="pointer-events-auto absolute inset-x-4 bottom-4 z-10 mx-auto flex w-fit max-w-xl items-start gap-2.5 rounded-lg bg-black/85 px-4 py-2.5 text-white"`; !strings.Contains(web, trozo) {
		t.Errorf("la web ya no dice %q: el rótulo de la descripción de aquí ha dejado de ser el suyo", trozo)
	}
	lejos := func(a, b float32) bool { return a-b > 0.75 || b-a > 0.75 }
	v := vistaDePrueba(t, nil)
	d := Visor{Foto: fotosDePrueba(1)[0], Descripcion: "Una cala con barcas al atardecer."}
	v.Ventana = 390
	r, natural := rotuloDescripcion(v, d)
	ancho := AnchoDelRotulo(natural, 390)
	if lejos(ancho, 264.47) {
		t.Errorf("a 390 el rótulo mide %.2f de ancho y en la web 290,594: lo que su contenido", ancho)
	}
	if h := ui.AltoA(r, ancho); lejos(h, 60.5) {
		t.Errorf("a 390 el rótulo mide %.2f de alto y en la web 60,5", h)
	}
	// Con menos sitio que su contenido, lo que deja el `inset-x-4`; y nunca más de `max-w-xl`.
	// A 250 y no a 300: sin versalitas ni tracking en su título (ADR 0092) el rótulo mide
	// 264 y en un hueco de 300 cabía entero.
	if got := AnchoDelRotulo(natural, 250); got != 250-2*tema.Espacio(4) {
		t.Errorf("en un hueco de 250 el rótulo mide %v y son %v", got, 250-2*tema.Espacio(4))
	}
	if got := AnchoDelRotulo(2000, 1280); got != 36*tema.Rem {
		t.Errorf("un rótulo largo mide %v a 1280 y su tope es `max-w-xl`, %v", got, float32(36*tema.Rem))
	}
	v.Ventana = 1280
	r, natural = rotuloDescripcion(v, d)
	if lejos(natural, 264.47) {
		t.Errorf("a 1280 el rótulo mide %.2f de ancho y en la web 290,594", natural)
	}
	if h := ui.AltoA(r, AnchoDelRotulo(natural, 1280)); lejos(h, 61.875) {
		t.Errorf("a 1280 el rótulo mide %.2f de alto y en la web 61,875", h)
	}
}

// TestElTamanyoRealEsLaMedidaDeLaFotoYSaleDelOriginal: la web pinta el `<img>` a
// `foto.width` px de CSS. Aquí también, por teselas de 512 y con los píxeles del
// ORIGINAL: a ×1, cada píxel de la pantalla es el suyo, también en la segunda tesela y
// en la última esquina, que es donde se verían las costuras.
func TestElTamanyoRealEsLaMedidaDeLaFotoYSaleDelOriginal(t *testing.T) {
	original := image.NewNRGBA(image.Rect(0, 0, 1200, 900))
	for y := range 900 {
		for x := range 1200 {
			original.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 7), G: uint8(y * 13), B: uint8((x + y) % 2 * 255), A: 255})
		}
	}
	v := vistaDePrueba(t, nil)
	l := NuevoLienzoVisor(v, Visor{Foto: api.Photo{ID: "f", Width: 1200, Height: 900}, TamanyoReal: true, Original: original})
	if m := l.MedidaReal(); m != fyne.NewSize(1200, 900) {
		t.Fatalf("a tamaño real mide %v y la web, el ancho y el alto de la foto", m)
	}
	l.Resize(fyne.NewSize(1200, 900))
	img := pintaA(t, 1, 1200, 900, l)
	for _, p := range []image.Point{{3, 5}, {513, 1}, {700, 600}, {1199, 899}} {
		if got, want := px(img, p.X, p.Y), original.NRGBAAt(p.X, p.Y); !cerca(got, want) {
			t.Errorf("en %v hay %v y en el original %v", p, got, want)
		}
	}
}

// TestLaExplicacionDeSytueAIVaEnCursiva: la explicación de la tarjeta del resultado es
// `italic` en la web, y aquí la Figtree Italic (ui.Cursiva), no la recta.
func TestLaExplicacionDeSytueAIVaEnCursiva(t *testing.T) {
	v := vistaDePrueba(t, nil)
	tarjeta := tarjetaResultadoIA(v, Editor{IAResultado: &api.EdicionIA{Explicacion: "Más luz."}})
	var p *ui.Parrafo
	var buscar func(fyne.CanvasObject)
	buscar = func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.Parrafo:
			if strings.Contains(x.Texto, "Más luz.") {
				p = x
			}
		case *fyne.Container:
			for _, h := range x.Objects {
				buscar(h)
			}
		}
	}
	buscar(tarjeta)
	if p == nil || p.Peso != ui.Cursiva {
		t.Fatalf("la explicación de Sytue AI no va en cursiva: %+v", p)
	}
}

// TestElAvisoYSueltaParaAnyadirMidenLoQueLaWeb: Chromium con rem de 16, la hoja
// compartida y las clases reales de estadoSubida: contenido 1216, altos 34/36,
// texto de 169,281 centrado en x=523,359 (2026-10-04).
func TestElAvisoYSueltaParaAnyadirMidenLoQueLaWeb(t *testing.T) {
	v := vistaDePrueba(t, nil)
	lejos := func(a, b float32) bool { return a-b > 0.5 || b-a > 0.5 }
	if h := ui.AltoA(estadoSubida(v, "Se han añadido 3 fotos"), 1216); lejos(h, 34) {
		t.Errorf("el aviso mide %.2f de alto y en la web 34", h)
	}
	s := estadoSoltar(v)
	if h := ui.AltoA(s, 1216); lejos(h, 36) {
		t.Errorf("«Suelta para añadir» mide %.2f de alto y en la web 36", h)
	}
	s.Resize(fyne.NewSize(1216, ui.AltoA(s, 1216)))
	var texto *ui.Rotulo
	var x float32
	var buscar func(fyne.CanvasObject, float32)
	buscar = func(o fyne.CanvasObject, base float32) {
		switch e := o.(type) {
		case *ui.Rotulo:
			texto, x = e, base+e.Position().X
		case *fyne.Container:
			for _, h := range e.Objects {
				buscar(h, base+e.Position().X)
			}
		}
	}
	buscar(s, -s.Position().X)
	if texto == nil || texto.Texto != v.Traduce("gallery.dropHere") || texto.Token != "primary-text" {
		t.Fatalf("«Suelta para añadir» no lleva su texto en primary-text: %+v", texto)
	}
	if lejos(x, 523.359375) {
		t.Errorf("el texto empieza a %.2f del borde y en la web a 523,359", x)
	}
}

// TestLaCabeceraDelMesTieneElFondoDeLaWeb: el `bg-*` del `<h2>` del mes en PhotosApp.tsx
// es el que pinta Fyne, en Marco y en Carril. El 2026-09-28 era `bg-surface`, una banda
// blanca sobre el fondo de la página, y se cambió a `bg-bg` en los dos lados; sobre
// papel, cuando la hoja era blanca, `bg-bg` salía gris dentro de ella y pasó a la hoja,
// salvo en Carril, que no pinta hoja y sigue en el lienzo. VISTO EN ROJO con
// `fondoCabeceraMes = "surface"` y, en Carril, con la web solo en
// `bg-[var(--sytue-sheet-bg)]` (entonces, blanca sobre gris).
//
// Sobre papel la hoja y `bg` son el mismo color, y ahí un `bg-bg` en Marco —en la web o
// aquí— no se nota: por eso Marco se mira además con el cromo de color en traslúcido,
// donde la hoja es la superficie elevada. VISTO EN ROJO (2026-12-06): con
// `fondoCabeceraMes = "bg"`, y con `bg` como token de Marco de la web, falla ese caso y
// solo ese.
func TestLaCabeceraDelMesTieneElFondoDeLaWeb(t *testing.T) {
	app := webref.Read(t, "apps/frontend/apps/photos/src/components/PhotosApp.tsx")
	h2 := regexp.MustCompile(`'text-text [^']*sticky[^']*'`).FindString(app)
	if h2 == "" {
		t.Fatal("no encuentro el `<h2>` del mes en PhotosApp.tsx")
	}
	token := func(re string) string {
		m := regexp.MustCompile(re).FindStringSubmatch(h2)
		if m == nil {
			t.Fatalf("el `<h2>` del mes (%s) no casa con %s", h2, re)
		}
		return m[1]
	}
	web := map[string]string{
		"marco":  token(` bg-(?:\[var\(--sytue-)?([a-z-]+)\)?\]? `),
		"carril": token(`in-data-\[forma=carril\]:bg-([a-z-]+) `),
	}
	t.Cleanup(func() { tema.Elegir(""); tema.ElegirForma(""); tema.ElegirCromo("") })
	for _, c := range []struct {
		forma, modo, cromo string
		v                  tema.Variante
		// noEs es el fondo que en ese caso tiene que ser de otro color que la hoja.
		noEs string
	}{
		{"marco", "claro", tema.CromoPapel, tema.Claro, ""},
		{"carril", "claro", tema.CromoPapel, tema.Claro, ""},
		{"marco", "traslucido", "", tema.Translucido, "bg"},
	} {
		tema.Elegir(c.modo)
		tema.ElegirCromo(c.cromo)
		tema.ElegirForma(c.forma)
		donde := fmt.Sprintf("%s (%s, cromo %q)", c.forma, c.modo, c.cromo)
		if c.noEs != "" && tema.Color("sheet-bg", c.v) == tema.Color(c.noEs, c.v) {
			t.Fatalf("en %s la hoja y `%s` son del mismo color: la prueba no distingue nada", donde, c.noEs)
		}
		v := vistaDePrueba(t, nil)
		v.Variante = c.v
		cab := cabeceraMes(v, GrupoMes{Titulo: "septiembre de 2026", Fotos: fotosDePrueba(1)}, Galeria{})
		fondo, ok := cab.(*fyne.Container).Objects[0].(*fcanvas.Rectangle)
		if !ok {
			t.Fatal("la cabecera ya no lleva su fondo delante")
		}
		if fondo.FillColor != tema.Color(web[c.forma], v.Variante) {
			t.Errorf("en %s la web pinta la cabecera con `%s` y Fyne con %v", donde, web[c.forma], fondo.FillColor)
		}
	}
}

// TestSobrePapelLaPaginaEsLaHoja: la galería, sus recuadros sin fondo y la cabecera del
// mes son lo que en la web va dentro de la hoja del AppShell, y pintan la hoja; el
// álbum público no lleva hoja y sigue en `bg`.
//
// Qué fondo los delataría depende del cromo. Sobre papel la hoja ES el lienzo (`bg`), la
// zona de trabajo, y lo que no es son el papel (`surface`) —el blanco de las tarjetas,
// que es lo que la página no debe ser— y el marco (`frame-bg`). En el Marco de color del
// traslúcido la hoja es la superficie elevada: ahí es donde un `bg` a secas se ve dentro
// de ella, y donde se ve que el álbum público, que no tiene hoja, no la pinta.
//
// VISTO EN ROJO (2026-11-06): con `bg` en Envolver, recuadro y la cabecera del mes, la
// página entera salía gris donde la web era blanca, como la hoja de entonces. Es lo que
// hoy caza el caso traslúcido, y solo él.
//
// VISTO EN ROJO (2026-12-06): con `surface` o con `frame-bg` en cualquiera de los tres
// fallan los dos casos; con la hoja en el álbum público, el traslúcido.
func TestSobrePapelLaPaginaEsLaHoja(t *testing.T) {
	tema.ElegirForma("marco")
	t.Cleanup(func() { tema.Elegir(""); tema.ElegirForma(""); tema.ElegirCromo("") })
	fondoDe := func(c *fyne.Container) color.Color {
		r, ok := c.Objects[0].(*fcanvas.Rectangle)
		if !ok {
			t.Fatal("el envoltorio ya no lleva su fondo delante")
		}
		return r.FillColor
	}
	for _, c := range []struct {
		modo, cromo string
		v           tema.Variante
		noEs        []string
	}{
		{"claro", tema.CromoPapel, tema.Claro, []string{"surface", "frame-bg"}},
		{"traslucido", "", tema.Translucido, []string{"bg"}},
	} {
		tema.Elegir(c.modo)
		tema.ElegirCromo(c.cromo)
		donde := fmt.Sprintf("%s, cromo %q", c.modo, c.cromo)
		v := vistaDePrueba(t, nil)
		v.Variante = c.v
		hoja, lienzo := tema.Color("sheet-bg", c.v), tema.Color("bg", c.v)
		for _, otro := range c.noEs {
			if cerca(hoja, tema.Color(otro, c.v)) {
				t.Fatalf("%s: la hoja y `%s` deberían ser de dos colores", donde, otro)
			}
		}
		if got := fondoDe(Envolver(v, true, ui.PilaBloques())); got != hoja {
			t.Errorf("%s: la página pinta %v y la hoja es %v", donde, got, hoja)
		}
		mes := cabeceraMes(v, GrupoMes{Titulo: "septiembre de 2026", Fotos: fotosDePrueba(1)}, Galeria{})
		if got := fondoDe(mes.(*fyne.Container)); got != hoja {
			t.Errorf("%s: la cabecera del mes pinta %v y la hoja es %v", donde, got, hoja)
		}
		if got := fondoDe(PantallaPublica(v, "Álbum", 0, nil, nil)); got != lienzo {
			t.Errorf("%s: el álbum público pinta %v y su `<body>` es %v", donde, got, lienzo)
		}
		img := pintaPantallaA(t, nil, recuadro(v, "", "border", tema.RadioMD, ui.Margen{}, ui.PilaBloques()), 80, 40)
		if got := px(img, 40, 20); !cerca(got, hoja) {
			t.Errorf("%s: un recuadro sin fondo pinta %v por dentro y la hoja es %v", donde, got, hoja)
		}
	}
}

// TestLasPestanasDelEditorMiden38 conserva py-2.5 + text-xs + border-b-2
// de Editor.tsx. Antes el alto retenía literalmente la línea de 14 px del tema viejo.
func TestLasPestanasDelEditorMiden38(t *testing.T) {
	if AltoPestanaEditor != 38 {
		t.Errorf("la pestaña mide %v; Chromium da 38", AltoPestanaEditor)
	}
}

// TestEnElTelefonoLaBarraDeSeleccionEsUnaFila: por debajo de `md` la barra no se parte
// (`FILA_UNICA_EN_MOVIL` de PhotosApp.tsx): se desplaza de lado y mide lo mismo que en el
// escritorio: el mes se pega justo debajo.
//
// VISTO EN ROJO (2026-11-06): a 393 px la barra se partía en dos filas y el mes pegado
// quedaba tapado por la segunda.
func TestEnElTelefonoLaBarraDeSeleccionEsUnaFila(t *testing.T) {
	web := webref.Read(t, "apps/frontend/apps/photos/src/components/Lote.tsx")
	if !regexp.MustCompile(`FILA_UNICA_EN_MOVIL,\s+queda && MASCARA_SCROLL_X`).MatchString(web) {
		t.Fatal("la barra de selección de la web ya no es FILA_UNICA_EN_MOVIL")
	}
	sel := map[string]bool{}
	for _, f := range fotosDePrueba(16) {
		sel[f.ID] = true
	}
	alto := func(ventana float32) float32 {
		v := vistaDePrueba(t, nil)
		v.Ventana = ventana
		barra := barraSeleccion(v, Galeria{EnSeleccion: true, Seleccion: sel})
		return ui.AltoA(barra, ventana-2*tema.Espacio(4))
	}
	if movil, escritorio := alto(393), alto(1280); movil != escritorio {
		t.Errorf("a 393 px la barra mide %v y en el escritorio %v: se ha partido", movil, escritorio)
	}
}

// textosDePantalla son los textos que se ven en el árbol: los de `canvas.Text`, los de
// cada párrafo y los del estado vacío. Solo baja por contenedores: los widgets de la
// suite guardan su texto en un campo, y así no hace falta montar sus renderers.
func textosDePantalla(o fyne.CanvasObject) []string {
	var out []string
	switch x := o.(type) {
	case *fyne.Container:
		for _, h := range x.Objects {
			out = append(out, textosDePantalla(h)...)
		}
	case *fcanvas.Text:
		out = append(out, x.Text)
	case *ui.Parrafo:
		out = append(out, x.Texto)
	case *ui.Vacio:
		out = append(out, x.Titulo, x.Descripcion)
	}
	return out
}

// TestLaPapeleraDiceCuandoSeBorraCadaFoto: cada tesela lleva «Se borrará en N días»
// con la fecha de purga que puso el servicio, «hoy» el último día y nada si la foto no
// la trae; y el plazo de la papelera se dice una vez encima de las fotos.
func TestLaPapeleraDiceCuandoSeBorraCadaFoto(t *testing.T) {
	v := vistaDePrueba(t, nil)
	ahora := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	en5, pasada := ahora.Add(5*24*time.Hour), ahora.Add(-time.Hour)
	fotos := fotosDePrueba(3)
	fotos[0].PurgeAt, fotos[1].PurgeAt = &en5, &pasada
	p := PantallaPapelera(v, Papelera{Fotos: fotos, Retencion: 30, Ahora: ahora})
	p.Resize(fyne.NewSize(1200, 2000))

	textos := textosDePantalla(p)
	for _, quiero := range []string{
		"Se borrará en 5 días", "Se borrará hoy",
		"Las fotos que quites de la galería se quedan aquí 30 días y hasta entonces se pueden restaurar.",
	} {
		if !slices.Contains(textos, quiero) {
			t.Errorf("falta %q en la papelera: %q", quiero, textos)
		}
	}
	n := 0
	for _, x := range textos {
		if strings.HasPrefix(x, "Se borrará") {
			n++
		}
	}
	if n != 2 {
		t.Errorf("%d teselas dicen cuándo se borran y solo dos tienen fecha", n)
	}
}

// TestLaPapeleraVaciaDiceElPlazo: vacía, el estado vacío cuenta cuánto se queda lo que
// llegue; sin retención (papelera que no caduca) se queda el texto de siempre, que no
// promete ningún plazo.
func TestLaPapeleraVaciaDiceElPlazo(t *testing.T) {
	v := vistaDePrueba(t, nil)
	v.Estado = Vacia
	con := textosDePantalla(PantallaPapelera(v, Papelera{Fotos: []api.Photo{}, Retencion: 30}))
	if !slices.Contains(con, "Las fotos que quites de la galería se quedan aquí 30 días y hasta entonces se pueden restaurar.") {
		t.Errorf("la papelera vacía no dice el plazo: %q", con)
	}
	sin := textosDePantalla(PantallaPapelera(v, Papelera{Fotos: []api.Photo{}}))
	if !slices.Contains(sin, v.Traduce("trash.empty.description")) {
		t.Errorf("sin retención no queda el texto de siempre: %q", sin)
	}
}

// TestElPlazoSeRecortaEnUnaTeselaEstrecha: en una foto vertical del teléfono no cabe la
// frase entera, y se recorta con «…» en vez de salirse de la foto.
func TestElPlazoSeRecortaEnUnaTeselaEstrecha(t *testing.T) {
	c := nuevoPlazoSobreFoto("Se borrará en 30 días")
	c.Resize(fyne.NewSize(60, 80))
	txt := c.Objects[len(c.Objects)-1].(*fcanvas.Text)
	if !strings.HasSuffix(txt.Text, "…") || txt.Position().X+txt.Size().Width > 60 {
		t.Errorf("en 60 px quedó %q de %v de ancho en x=%v", txt.Text, txt.Size().Width, txt.Position().X)
	}
}

// TestEnElTelefonoSeVeLaPestanaYElAnyoElegidos: por debajo de `sm` la nav es una tira
// que se desliza, y cada pantalla trae una NUEVA, que empieza en «Fotos». En Papelera,
// la sexta, la pestaña activa quedaba entera fuera, detrás del difuminado: nada decía
// dónde se estaba. Lo mismo con el año más antiguo de la barra de años, justo después de
// pulsarlo. La web lo hace con `revelarEnTira` (lib/scrollX.ts).
//
// Visto en ROJO a mano el 2026-12-22: sin `tira.Elegido` en Nav y sin `tiraConElegido`
// en BarraDeAnyos, las dos tiras se quedan en 0 y lo elegido, a la derecha del ancho.
func TestEnElTelefonoSeVeLaPestanaYElAnyoElegidos(t *testing.T) {
	v := vistaDePrueba(t, nil)
	v.Ventana = 390
	const ancho = 358
	visible := func(que string, tira *ui.TiraDeslizable, o fyne.CanvasObject) {
		t.Helper()
		if x := o.Position().X; x < 0 || x+o.Size().Width > ancho+0.5 {
			t.Errorf("%s: queda en x=%.1f (mide %.1f) y la tira mide %d; desplazada %.1f",
				que, x, o.Size().Width, ancho, tira.Desplazamiento())
		}
	}

	n := Nav(v, SecPapelera, nil)
	tira := n.Objects[0].(*ui.TiraDeslizable)
	test.WidgetRenderer(tira)
	n.Resize(fyne.NewSize(ancho, n.MinSize().Height))
	var activa fyne.CanvasObject
	for _, o := range tira.Objetos {
		if p := o.(*PestanaNav); p.Activa {
			activa = p
		}
	}
	visible("la pestaña Papelera", tira, activa)

	var anyos []api.TimelineYear
	for y := 2026; y > 2014; y-- {
		anyos = append(anyos, api.TimelineYear{Year: y, Count: 1})
	}
	// Con un año elegido la barra trae debajo sus meses: la de los años es la primera tira.
	barra := BarraDeAnyos(v, anyos, "2015", nil)
	var b *ui.TiraDeslizable
	var buscar func(o fyne.CanvasObject)
	buscar = func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.TiraDeslizable:
			if b == nil {
				b = x
			}
		case *fyne.Container:
			for _, h := range x.Objects {
				buscar(h)
			}
		}
	}
	buscar(barra)
	if b == nil {
		t.Fatal("la barra de años no lleva su tira en el teléfono")
	}
	test.WidgetRenderer(b)
	barra.Resize(fyne.NewSize(ancho, barra.MinSize().Height))
	visible("el año 2015", b, b.Objetos[len(anyos)]) // tras «Recientes», el último año
}
