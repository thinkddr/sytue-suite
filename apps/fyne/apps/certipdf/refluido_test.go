// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// motorDeColumna sirve un documento de `total` páginas de 600 por 800 y lo que dice cada una.
type motorDeColumna struct {
	total int
	// bloques es lo de una página, desde 1; nil, tres párrafos que dicen cuál es.
	bloques func(n int) []motor.BloqueRefluido
	rtl     bool
	// callan son las que no salen, y falla, que no contesta ninguna.
	callan []int
	falla  bool
	// espera, si no es nil, retiene cada respuesta hasta que se lea de él.
	espera chan struct{}
	// ocr: hay reconocimiento de texto. sinDibujo: no se dibuja ninguna página.
	ocr, sinDibujo bool
	// veces es cuánto más grandes que las demás son algunas páginas.
	veces map[int]float64
	// tinta es lo que tienen algunas, en puntos, sobre papel blanco; las demás van enteras de su color.
	tinta map[int]CajaSVG

	mu      sync.Mutex
	pedidas [][]int
	dibujos []string // «página a escala»
}

// colorDe es el de la hoja n, que se dibuja lisa: así se ve de cuál es un recorte.
func colorDe(n int) color.NRGBA { return color.NRGBA{R: uint8(40 + 20*n), G: 90, B: 200, A: 255} }

func (m *motorDeColumna) dibujar(w http.ResponseWriter, r *http.Request) {
	desde, hasta, hay := strings.Cut(r.FormValue("paginas"), "-")
	if !hay {
		hasta = desde
	}
	a, _ := strconv.Atoi(desde)
	b, _ := strconv.Atoi(hasta)
	escala, _ := strconv.ParseFloat(r.FormValue("escala"), 64)
	out := map[string][]byte{}
	for n := a; n <= b && !m.sinDibujo; n++ {
		m.mu.Lock()
		m.dibujos = append(m.dibujos, fmt.Sprintf("%d a %.2f", n, escala))
		m.mu.Unlock()
		// Con paleta: es lisa, y en RGBA el detector de carreras tardaba más de dos segundos
		// en pintar y codificar cada una a zoom 3.
		img := image.NewPaletted(image.Rect(0, 0, int(600*escala), int(800*escala)), color.Palette{colorDe(n)})
		m.mu.Lock()
		c, hay := m.tinta[n]
		m.mu.Unlock()
		if hay {
			img.Palette = color.Palette{color.White, color.Black}
			e := escala * 600 / m.ancho(n) // el dibujo mide siempre lo mismo
			for y := int(c.Y * e); y < int((c.Y+c.Alto)*e); y++ {
				for x := int(c.X * e); x < int((c.X+c.Ancho)*e); x++ {
					img.SetColorIndex(x, y, 1)
				}
			}
		}
		var buf bytes.Buffer
		_ = png.Encode(&buf, img)
		out[strconv.Itoa(n)] = buf.Bytes()
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"paginas": out, "total": m.total})
}

func (m *motorDeColumna) ancho(n int) float64 { return 600 * cmp.Or(m.veces[n], 1) }

func trozos(s string) []motor.TrozoRefluido { return []motor.TrozoRefluido{{Texto: s}} }

// parrafos son tres por página, repartidos por la hoja.
func parrafos(n int) (out []motor.BloqueRefluido) {
	for i := range 3 {
		out = append(out, motor.BloqueRefluido{
			Tipo: "P", Caja: [4]float64{50, 700 - 250*float64(i), 550, 900 - 250*float64(i) - 100},
			Trozos: trozos(fmt.Sprintf("Página %d, párrafo %d. ", n, i+1) + strings.Repeat("Dice lo que dice con unas cuantas palabras. ", 12)),
		})
	}
	return out
}

func (m *motorDeColumna) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseMultipartForm(1 << 20)
	switch {
	case r.URL.Path == "/api/v1/pdf/content":
		c := Contenido{Total: m.total, Permisos: Permisos{Anotar: true, Imprimir: true, Copiar: true}}
		for n := range m.total {
			v := cmp.Or(m.veces[n+1], 1)
			c.Paginas = append(c.Paginas, Pagina{Numero: n + 1, Ancho: 600 * v, Alto: 800 * v, Caja: Rect{0, 0, 600 * v, 800 * v}})
		}
		_ = json.NewEncoder(w).Encode(c)
	case r.URL.Path == "/api/v1/pdf/render":
		m.dibujar(w, r)
	case r.URL.Path == "/api/v1/pdf/ocr" && r.FormValue("op") == "estado":
		_ = json.NewEncoder(w).Encode(EstadoOCR{Disponible: m.ocr, PaginasSinTexto: []int{1}, Total: m.total})
	case r.FormValue("op") == "refluido":
		m.refluir(w, r.FormValue("paginas"))
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (m *motorDeColumna) refluir(w http.ResponseWriter, paginas string) {
	var pedidas []int
	out := []motor.PaginaRefluida{}
	for s := range strings.SplitSeq(paginas, ",") {
		n, _ := strconv.Atoi(s)
		pedidas = append(pedidas, n)
		if slices.Contains(m.callan, n) {
			continue
		}
		q := motor.PaginaRefluida{Pagina: n - 1, RTL: m.rtl, Bloques: parrafos(n)}
		if m.bloques != nil {
			q.Bloques = m.bloques(n)
		}
		out = append(out, q)
	}
	m.mu.Lock()
	m.pedidas = append(m.pedidas, pedidas)
	m.mu.Unlock()
	if m.espera != nil {
		<-m.espera
	}
	if m.falla {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"paginas": out})
}

func (m *motorDeColumna) lista() [][]int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.pedidas)
}

// lectorEnColumna es la pantalla con ese documento, y con qué esperar.
type lectorEnColumna struct {
	*testing.T
	p     *Pantalla
	w     fyne.Window
	m     *motorDeColumna
	listo chan struct{}
}

func abrirLector(t *testing.T, m *motorDeColumna) *lectorEnColumna {
	t.Helper()
	srv := httptest.NewServer(m)
	t.Cleanup(srv.Close)
	p := NuevaPantalla(traductorES(t))
	w := ventanaSinRelleno(p.Objeto())
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(1280, 900))
	l := &lectorEnColumna{T: t, p: p, w: w, m: m, listo: make(chan struct{}, 1024)}
	p.trasRed = func() { l.listo <- struct{}{} }
	p.Atajos(w.Canvas())
	p.Abrir(&Documento{pdf: api.NewPDF(srv.URL, srv.URL, nil, nil), ruta: "/PDF/a.pdf", fichero: api.File{ID: "a", Name: "a.pdf"}, datos: []byte("%PDF-")})
	esperarQue(t, l.listo, "el contenido", func() bool { return p.Contenido != nil })
	return l
}

// leer pulsa el botón y espera a que llegue lo que hace falta.
func (l *lectorEnColumna) leer() *columna {
	l.Helper()
	test.Tap(l.boton("pdf.view.reflow"))
	l.quieto()
	return l.p.columna
}

// boton es uno de los de «Ver».
func (l *lectorEnColumna) boton(clave string) *ui.BotonIcono {
	l.Helper()
	l.p.barra.Elegir(PestVer)
	l.p.Recomponer()
	return unoDe(l.T, l.w.Content(), func(b *ui.BotonIcono) bool { return b.Rotulo == l.p.t(clave) })
}

func (l *lectorEnColumna) quieto() {
	l.Helper()
	esperarQue(l.T, l.listo, "leer lo que se ve", func() bool {
		c := l.p.columna
		return c.pedidas == 0 && !c.dibujos.pidiendo && (len(c.leidas) > 0 || len(c.fallidas) > 0)
	})
}

// arriba es lo primero que se ve: su pieza, su renglón y a qué altura de la ventana empieza.
func (l *lectorEnColumna) arriba() (z *pieza, renglon string, y float32) {
	l.Helper()
	c := l.p.columna
	y0 := c.desplazar.Offset.Y
	for n := c.paginaEn(y0); n <= len(c.altos); n++ {
		for _, z := range c.hacer(n).leidas {
			for _, r := range z.renglones {
				if y := c.arribas[n-1] + z.enSuPagina().Y + r.y; y+z.linea > y0+0.5 {
					return z, string(z.texto.runas[r.desde:min(r.desde+30, r.hasta)]), y - y0
				}
			}
		}
	}
	l.Fatal("no se ve ningún texto")
	return nil, "", 0
}

// lejosDe dice si dos alturas no son la misma en la pantalla.
func lejosDe(a, b float32) bool { return abs32(a-b) > 1 }

// Se entra por donde se iba, y sin moverse se vuelve exactamente ahí.
func TestSeLeeEnColumnaPorDondeSeIba(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 40})
	p := l.p
	for _, x := range []struct {
		y      float64 // de la página 7, lo que queda por encima de la ventana
		parte  float32 // y del segundo párrafo, que va de 250 a 350
		quiere string
	}{{0, 0, "Página 7, párrafo 1."}, {300, 0.5, "Página 7, párrafo 2."}, {380, 0, "Página 7, párrafo 3."}} {
		h := p.hojas[6]
		p.desplazar.ScrollToOffset(fyne.NewPos(0, h.Position().Y+float32(x.y*h.zoom)))
		p.alDesplazar()
		antes := p.desplazar.Offset
		c := l.leer()
		z, _, _ := l.arriba()
		y := c.desplazar.Offset.Y - c.arribas[6] - z.enSuPagina().Y
		if s := string(z.texto.runas); p.PaginaActual != 7 || !strings.HasPrefix(s, x.quiere) || abs32(max(y, 0)/z.alto-x.parte) > 0.15 {
			t.Errorf("con %v por encima entra en la página %d, por %q, a %v de %v", x.y, p.PaginaActual, s[:25], y, z.alto)
		}
		if x.parte == 0 && y > -5 {
			t.Errorf("con %v por encima, el principio queda pegado al borde (%v)", x.y, y)
		}
		p.alternarColumna()
		if p.enColumna() != nil || p.desplazar.Offset != antes || p.PaginaActual != 7 {
			t.Errorf("sin moverse, vuelve a %v (estaba en %v), página %d", p.desplazar.Offset, antes, p.PaginaActual)
		}
	}
}

// De la hoja que se va por arriba ya no se está leyendo, ni del párrafo del que solo asoma el filo.
func TestSeEntraPorLoQueSeEstaLeyendo(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 40})
	p := l.p
	p.CambiarZoom(0.4 - p.Zoom) // en el centro de la ventana está ya la página 8
	for y, quiere := range map[float64]string{390: "Página 7, párrafo 3.", 420: "Página 8, párrafo 1.", 347: "Página 7, párrafo 3.", 344: "Página 7, párrafo 2."} {
		h := p.hojas[6]
		p.desplazar.ScrollToOffset(fyne.NewPos(0, h.Position().Y+float32(y*h.zoom)))
		p.alDesplazar()
		l.leer()
		if z, _, _ := l.arriba(); !strings.HasPrefix(string(z.texto.runas), quiere) {
			t.Errorf("con %v por encima entra por %q", y, string(z.texto.runas[:25]))
		}
		p.alternarColumna()
	}
}

// Si entretanto cambia el ancho, las hojas miden otra cosa: se vuelve a lo que se leía.
func TestAlSalirConOtroAnchoSeSigueEnElSitio(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 40})
	p := l.p
	h := p.hojas[6]
	p.desplazar.ScrollToOffset(fyne.NewPos(0, h.Position().Y+float32(300*h.zoom)))
	p.alDesplazar()
	l.leer()
	l.w.Resize(fyne.NewSize(700, 900))
	l.quieto()
	p.alternarColumna()
	h = p.hojas[6]
	if y := float64(p.desplazar.Offset.Y-h.Position().Y) / h.zoom; y < 250 || y > 350 {
		t.Errorf("sale a %v de la página 7; se leía el párrafo que va de 250 a 350", y)
	}
}

// Al salir, la página está por lo que se estaba leyendo en la columna.
func TestSeSaleDeLaColumnaPorDondeSeLeia(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 40})
	p := l.p
	c := l.leer()
	p.IrA(12)
	l.quieto()
	// Hasta media altura del segundo párrafo.
	z := c.hacer(12).leidas[1]
	p.mover(c.arribas[11] + z.enSuPagina().Y + z.alto/2 - c.desplazar.Offset.Y)
	p.alternarColumna()
	h := p.hojas[11]
	caja := h.cajaVista(z.bloque.Caja)
	quiero := h.Position().Y + float32((caja.Y+caja.Alto/2)*h.zoom)
	if p.PaginaActual != 12 || abs32(p.desplazar.Offset.Y-quiero) > z.linea*2 {
		t.Errorf("sale en la página %d, a %v; lo que se leía está a %v", p.PaginaActual, p.desplazar.Offset.Y, quiero)
	}
}

// Cambiar la letra, estrechar la ventana, cambiar el papel o que llegue otra página no mueve lo que
// se está leyendo.
func TestLaColumnaNoPierdeElSitio(t *testing.T) {
	m := &motorDeColumna{total: 60}
	l := abrirLector(t, m)
	p := l.p
	c := l.leer()
	p.IrA(20)
	l.quieto()
	p.mover(c.hacer(20).alto / 2)
	l.quieto()
	que := c.ancla
	igual := func(paso string) {
		t.Helper()
		l.quieto()
		if c.ancla.pagina != que.pagina || c.ancla.orden != que.orden {
			t.Fatalf("%s: se leía %+v y se lee %+v", paso, que, c.ancla)
		}
		// Lo que se ve es de verdad ese renglón, y no solo lo apuntado.
		z := c.hacer(que.pagina).leidas[que.orden]
		r := z.renglones[z.renglonDe(que.runa)]
		y := c.arribas[que.pagina-1] + z.enSuPagina().Y + r.y - c.desplazar.Offset.Y
		if y > 1 || y < -z.linea-1 {
			t.Fatalf("%s: el renglón que se leía cae a %v", paso, y)
		}
	}
	igual("al moverse")
	for range 6 {
		p.CambiarZoom(pasoZoom)
		igual("con más letra")
	}
	for range 9 {
		p.CambiarZoom(-pasoZoom)
		igual("con menos letra")
	}
	l.w.Resize(fyne.NewSize(400, 700))
	igual("en estrecho")
	p.IrA(50)
	l.quieto()
	m.mu.Lock()
	if slices.ContainsFunc(m.dibujos, func(x string) bool { return strings.HasPrefix(x, "50 a ") }) {
		t.Error("sin el panel a la vista se dibuja la página a la que se va")
	}
	m.mu.Unlock()
	p.IrA(20)
	p.mover(c.hacer(20).alto / 2)
	que = c.ancla
	l.w.Resize(fyne.NewSize(1280, 900))
	igual("de vuelta en ancho")
	p.ponerPapel(papelNoche)
	igual("de noche")
	p.Recomponer()
	igual("al recomponer")
}

// Lo de encima se sabe lo que mide cuando llega: lo que se lee no se mueve.
func TestLoQueLlegaNoMueveLoQueSeLee(t *testing.T) {
	m := &motorDeColumna{total: 60, espera: make(chan struct{})}
	l := abrirLector(t, m)
	p := l.p
	p.IrA(30)
	p.pararSalto()
	test.Tap(l.boton("pdf.view.reflow"))
	c := p.columna
	m.espera <- struct{}{} // las que se ven
	esperarQue(t, l.listo, "la que se ve", func() bool { return c.leidas[30] != nil })
	_, antes, y := l.arriba()
	close(m.espera)
	l.quieto()
	if len(c.leidas) < 6 {
		t.Fatalf("solo han llegado %d", len(c.leidas))
	}
	if _, ahora, y2 := l.arriba(); ahora != antes || lejosDe(y, y2) || !strings.HasPrefix(antes, "Página 30") {
		t.Errorf("se leía %q a %v, y se lee %q a %v", antes, y, ahora, y2)
	}
	if p.PaginaActual != 30 {
		t.Errorf("dice que es la %d", p.PaginaActual)
	}
}

// La palabra que parten dos páginas se lee entera en la primera, también si la otra llega después.
func TestLaPalabraDeDosPaginasSeLeeEntera(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 20, bloques: func(n int) []motor.BloqueRefluido {
		bs := parrafos(n)
		bs[0].Trozos[0].Texto = "ción de la página. " + bs[0].Trozos[0].Texto
		bs[2].Trozos[0].Texto += "Se acaba con la informa-"
		return bs
	}})
	c := l.leer()
	ultima := 1
	for c.leidas[ultima+1] != nil {
		ultima++
	}
	acaba := func(n int) string {
		z := c.hacer(n).leidas
		_, s, _ := strings.Cut(string(z[len(z)-1].texto.runas), "Se acaba con la ")
		return s
	}
	if s := string(c.hacer(2).leidas[0].texto.runas); acaba(1) != "información" || !strings.HasPrefix(s, "de la página.") {
		t.Errorf("la primera acaba en %q y la segunda empieza por %.30q", acaba(1), s)
	}
	if ultima == 20 || acaba(ultima) != "informa-" {
		t.Fatalf("la última leída es la %d y acaba en %q", ultima, acaba(ultima))
	}
	l.p.mover(c.arribas[ultima-1] - c.desplazar.Offset.Y)
	l.quieto()
	if acaba(ultima) != "información" {
		t.Errorf("al llegar la siguiente, la %d acaba en %q", ultima, acaba(ultima))
	}
	// Subiendo desde el final, la que llega después es la de antes.
	l.p.IrA(20)
	l.quieto()
	primera := 20
	for c.leidas[primera-1] != nil {
		primera--
	}
	l.p.IrA(primera)
	l.p.IrA(primera - 1)
	l.quieto()
	if primera == 1 || acaba(primera-1) != "información" {
		t.Errorf("al subir, la %d acaba en %q", primera-1, acaba(primera-1))
	}
}

// De un documento largo se monta, se coloca y se pide lo que está cerca, también al recorrerlo.
func TestUnDocumentoLargoNoSeMontaEntero(t *testing.T) {
	m := &motorDeColumna{total: 500}
	l := abrirLector(t, m)
	c := l.leer()
	masMontadas, masHechas := 0, 0
	mirar := func() {
		masMontadas, masHechas = max(masMontadas, len(c.lienzo.objs)), max(masHechas, len(c.hechas))
		if len(c.lienzo.objs) != len(c.montadas)+2 {
			t.Errorf("se enseñan %d objetos y hay montados %d", len(c.lienzo.objs)-2, len(c.montadas))
		}
		y0, ve := c.desplazar.Offset.Y, c.vista.Height
		for z := range c.montadas {
			if y := c.arribas[z.pagina-1] + z.y; y+z.alto < y0-ve-1 || y > y0+2*ve+1 {
				t.Errorf("sigue montado lo que está a %v de la ventana", y-y0)
			}
		}
	}
	mirar()
	for _, n := range []int{3, 120, 121, 499, 250, 1, 500} {
		l.p.IrA(n)
		l.quieto()
		mirar()
		if _, s, _ := l.arriba(); n < 499 && !strings.HasPrefix(s, "Página "+strconv.Itoa(n)+",") {
			t.Errorf("ir a la %d enseña %q", n, s)
		}
		if l.p.PaginaActual != n {
			t.Errorf("ir a la %d dice que es la %d", n, l.p.PaginaActual)
		}
	}
	if masMontadas > 60 || masHechas > 2*paginasLejanas+1 {
		t.Errorf("hay montados %d objetos y colocadas %d páginas", masMontadas, masHechas)
	}
	vistas := map[int]bool{}
	for _, tanda := range m.lista() {
		if len(tanda) > 50 {
			t.Errorf("una tanda de %d páginas", len(tanda))
		}
		for _, n := range tanda {
			if vistas[n] {
				t.Errorf("la %d se pide dos veces", n)
			}
			vistas[n] = true
		}
	}
	if ts := m.lista(); !slices.Contains(ts[0], 1) || len(ts[0]) > 4 {
		t.Errorf("lo primero que se pide es %v", ts[0])
	}
	if len(vistas) > 80 {
		t.Errorf("se han leído %d páginas para ver siete", len(vistas))
	}
}

// ---- Los mandos ----

// Los del zoom cambian la letra; los del ajuste, las dos páginas y el giro, que son de la página
// dibujada, se apagan.
func TestLosMandosDelZoomSonLosDeLaLetra(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 4})
	p := l.p
	zoom, ajuste := p.Zoom, p.Ajuste
	c := l.leer()
	if b := l.boton("pdf.view.reflow"); !b.Pulsado || l.boton("pdf.view.rotate").Inerte != true {
		t.Error("el botón no dice que está puesto, o girar sigue encendido")
	}
	for _, k := range []string{"pdf.zoom.width", "pdf.zoom.page", "pdf.view.twoUp"} {
		if !l.boton(k).Inerte {
			t.Errorf("%s sigue encendido", k)
		}
	}
	test.Tap(l.boton("pdf.zoom.in"))
	if tam := c.hacer(1).leidas[0].tam; tam != 1.15*cuerpoColumna || p.barra.porciento.Texto != "115%" {
		t.Errorf("con más zoom la letra va a %v y dice %s", tam, p.barra.porciento.Texto)
	}
	for range 40 {
		p.CambiarZoom(pasoZoom)
	}
	if p.letra() != letraMaxima {
		t.Errorf("la letra crece hasta %v", p.letra())
	}
	for range 60 {
		p.CambiarZoom(-pasoZoom)
	}
	if p.letra() != letraMinima {
		t.Errorf("la letra encoge hasta %v", p.letra())
	}
	p.PonerAjuste(AjustePagina)
	if p.Zoom != zoom || p.Ajuste != ajuste {
		t.Errorf("la página ha cambiado de zoom: %v, %v", p.Zoom, p.Ajuste)
	}
	test.Tap(l.boton("pdf.view.reflow"))
	if b := l.boton("pdf.zoom.width"); b.Inerte || p.barra.porciento.Texto == "50%" {
		t.Errorf("fuera de la columna sigue apagado o dice %s", p.barra.porciento.Texto)
	}
}

// El teclado corre la columna, y la página de la cinta va con ella.
func TestElTecladoCorreLaColumna(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 30})
	p := l.p
	c := l.leer()
	tecla := func(k fyne.KeyName) { p.Tecla(&fyne.KeyEvent{Name: k}) }
	tecla(fyne.KeyDown)
	if y := c.desplazar.Offset.Y; lejosDe(y, pasoFlecha) {
		t.Errorf("la flecha la corre %v", y)
	}
	for range 12 {
		tecla(fyne.KeySpace)
		l.quieto()
	}
	if p.PaginaActual < 5 || p.PaginaActual != p.barra.Pagina || c.paginaALaVista() != p.PaginaActual {
		t.Errorf("tras doce pantallas dice que es la %d (se ve la %d)", p.PaginaActual, c.paginaALaVista())
	}
	if s, _, _ := l.arriba(); s.pagina > p.PaginaActual || s.pagina < p.PaginaActual-1 {
		t.Errorf("arriba se ve la %d", s.pagina)
	}
	tecla(fyne.KeyEnd)
	l.quieto()
	if p.PaginaActual != 30 {
		t.Errorf("Fin lleva a la %d", p.PaginaActual)
	}
	tecla(fyne.KeyHome)
	if p.PaginaActual != 1 || c.desplazar.Offset.Y != 0 {
		t.Errorf("Inicio lleva a la %d, a %v", p.PaginaActual, c.desplazar.Offset.Y)
	}
	tecla(fyne.KeyPageDown)
	if p.PaginaActual != 2 {
		t.Errorf("Av Pág lleva a la %d", p.PaginaActual)
	}
	tecla(fyne.KeyLeft) // no hay adónde
}

// La rueda, la barra y el dedo pasan por aquí.
func TestLaRuedaPideLoQueSeVaViendo(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 200})
	c := l.leer()
	for range 40 {
		c.desplazar.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, -700)})
	}
	l.quieto()
	if n := l.p.PaginaActual; n < 20 || c.hechas[n].provisional || c.leidas[n] == nil {
		t.Errorf("rodando se llega a la %d sin leerla", n)
	}
	if s, _, _ := l.arriba(); s.pagina != c.ancla.pagina {
		t.Errorf("se ve la %d y se apunta la %d", s.pagina, c.ancla.pagina)
	}
}

func TestLaBajadaSolaBajaLaColumna(t *testing.T) {
	antes := relojDeBajada
	relojDeBajada = func(<-chan struct{}, func(float32)) {}
	defer func() { relojDeBajada = antes }()
	l := abrirLector(t, &motorDeColumna{total: 60})
	p := l.p
	c := l.leer()
	p.alternarBajada()
	baja := velocidadesDeBajada[1]
	p.bajarUnPoco(1)
	if lejosDe(c.desplazar.Offset.Y, baja) {
		t.Errorf("en un segundo baja %v", c.desplazar.Offset.Y)
	}
	// Lo que llega mientras baja no la para, aunque lo mueva todo de sitio.
	for range 40 {
		p.bajarUnPoco(20)
		l.quieto()
	}
	if !p.bajada.activa || p.PaginaActual < 20 {
		t.Errorf("se para en la página %d", p.PaginaActual)
	}
	for range 200 {
		p.bajarUnPoco(20)
		l.quieto()
	}
	if p.bajada.activa || p.PaginaActual != 60 {
		t.Errorf("no llega al final: %d", p.PaginaActual)
	}
}

// Atrás y adelante, en la columna.
func TestElRastroVaPorLaColumna(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 40})
	p := l.p
	l.leer()
	p.IrA(17)
	p.IrA(31)
	p.seguirRastro(true)
	l.quieto()
	if s, _, _ := l.arriba(); p.PaginaActual != 17 || s.pagina != 17 {
		t.Errorf("atrás lleva a la %d y se ve la %d", p.PaginaActual, s.pagina)
	}
}

// ---- Volver a la página ----

func TestLasHerramientasVuelvenALaPagina(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 20})
	p := l.p
	for _, h := range []Herramienta{Resaltar, Lapiz, CampoNuevo, EditarTexto, Censura, Recorte} {
		l.leer()
		p.IrA(9)
		l.quieto()
		p.Aviso = ""
		elegir(p, h)
		if p.enColumna() != nil || p.barra.Herramienta != h || p.Aviso != p.t("pdf.view.reflow.leave") || !franjaDe(l.w, p.Aviso) {
			t.Errorf("con %v sigue en la columna, o no lo dice: %q", h, p.Aviso)
		}
		if p.PaginaActual != 9 || p.barra.EnColumna {
			t.Errorf("con %v va a la página %d", h, p.PaginaActual)
		}
		elegir(p, Mano)
	}
}

func TestIrAUnCampoOAUnComentarioVuelveALaPagina(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 20})
	p := l.p
	p.Contenido.Anotaciones = []AnotacionLeida{{Pagina: 3, Tipo: "Text", Rect: Rect{10, 10, 30, 30}}}
	l.leer()
	p.elegirComentario(0)
	if p.enColumna() != nil || p.Aviso == "" || !slices.Equal(p.comentarios, []int{0}) {
		t.Error("elegir un comentario no vuelve a la página")
	}
	l.leer()
	if len(p.comentarios) != 0 {
		t.Error("en la columna sigue elegido un comentario que no se ve")
	}
	p.enfocarCampo(SitioDeCampo{Orden: 2})
	if p.enColumna() != nil || p.porEnfocar != 3 {
		t.Error("ir a un campo no vuelve a la página")
	}
}

// «Ver en la página» enseña la caja de esa pieza.
func TestVerEnLaPagina(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 20})
	p := l.p
	c := l.leer()
	p.IrA(6)
	l.quieto()
	z := c.hacer(6).leidas[2]
	c.verEnLaPagina(z)
	h := p.hojas[5]
	caja := h.cajaVista(z.bloque.Caja)
	y := h.Position().Y + float32(caja.Y*h.zoom) - p.desplazar.Offset.Y
	if p.enColumna() != nil || p.PaginaActual != 6 || y < 0 || y > 60 {
		t.Errorf("lleva a la página %d, con la caja a %v del borde", p.PaginaActual, y)
	}
}

// Lo que llega sin sitio en la página —la caja de un elemento sin nada dibujado es todo ceros— se
// lee, pero ni ofrece ir a ella ni se guarda por dónde se iba con su caja.
// Al entrar y al salir se deja lo que se estuviera haciendo en la vista que se deja.
func TestAlCambiarDeVistaSeDejaLoQueSeHacia(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 9})
	p := l.p
	p.barra.Herramienta = Resaltar
	p.dibujando = p.hojas[0]
	for _, entra := range []bool{true, false} {
		p.alternarBajada()
		p.animDesplazar = fyne.NewAnimation(time.Hour, func(float32) {})
		p.animDesplazar.Start()
		p.alternarColumna()
		if (p.enColumna() != nil) != entra || p.bajada.activa || p.animDesplazar != nil || p.barra.Herramienta != Mano || p.dibujando != nil {
			t.Errorf("en columna %v: baja sola %v, herramienta %v", entra, p.bajada.activa, p.barra.Herramienta)
		}
		l.quieto()
	}
}

func TestLoQueNoTieneSitioEnLaPagina(t *testing.T) {
	m := &motorDeColumna{total: 9, bloques: func(n int) []motor.BloqueRefluido {
		bs := parrafos(n)
		if n > 5 {
			bs[1].Caja = [4]float64{}
		}
		if n > 6 {
			bs[2].Caja = [4]float64{}
		}
		return bs
	}}
	l := abrirLector(t, m)
	p := l.p
	c := l.leer()
	irA := func(n int) *pieza {
		p.IrA(n)
		l.quieto()
		z := c.hacer(n).leidas[1]
		p.mover(c.arribas[n-1] + z.y + 30 - c.desplazar.Offset.Y)
		return z
	}
	z := irA(6)
	if ms := l.menu(l.punto(z, 40)); len(ms) != 1 || ms[p.t("cmd.copy")] == nil {
		t.Errorf("el menú ofrece %v", ms)
	}
	l.w.Canvas().Overlays().Remove(l.w.Canvas().Overlays().Top())
	nuevo := *p.Contenido
	p.PonerContenido(&nuevo)
	l.quieto()
	if s, _, _ := l.arriba(); p.PaginaActual != 6 || s.pagina != 6 || s.orden != 2 {
		t.Errorf("al cambiar el documento se pasa a la pieza %d de la %d", s.orden, s.pagina)
	}
	for _, caja := range [][4]float64{{9, 9, 9, 20}, {9, 9, 20, 9}} {
		if (&pieza{bloque: &motor.BloqueRefluido{Caja: caja}}).sitio() != nil {
			t.Errorf("%v es un sitio", caja)
		}
	}
	irA(7)
	otro := *p.Contenido
	p.PonerContenido(&otro)
	l.quieto()
	if p.PaginaActual != 7 || c.ancla.pagina != 7 {
		t.Errorf("sin ningún sitio, se pasa a la %d", c.ancla.pagina)
	}
	for n, quiere := range map[int]int{6: 2, 7: -1} {
		irA(n)
		p.alternarColumna()
		h := p.hojas[n-1]
		y := h.Position().Y - margenIrA
		if quiere > 0 {
			y = h.Position().Y + float32(h.cajaVista(parrafos(n)[quiere].Caja).Y*h.zoom) - aireAlSaltar
		}
		if p.PaginaActual != n || abs32(p.desplazar.Offset.Y-y) > 1 {
			t.Errorf("de la %d sale en la %d, a %v y no a %v", n, p.PaginaActual, p.desplazar.Offset.Y, y)
		}
		p.alternarColumna()
		l.quieto()
	}
}

// ---- Lo que no se puede leer ----

// recorteALaVista es el color del dibujo de la primera figura montada de esa página.
func (l *lectorEnColumna) recorteALaVista(n int) color.Color {
	for z, o := range l.p.columna.montadas {
		if f, ok := o.(*figuraDeColumna); ok && z.pagina == n {
			if img, _ := l.p.columna.dibujos.de(n, z.orden); img != nil {
				return f.c.dibujos.paginas[n].porOrden[z.orden].At(3, 3)
			}
		}
	}
	return nil
}

func TestLaPaginaQueNoSePuedeLeerSeVeDibujada(t *testing.T) {
	for _, m := range []*motorDeColumna{{total: 3, callan: []int{2}}, {total: 3, falla: true}} {
		l := abrirLector(t, m)
		c := l.leer()
		l.p.IrA(2)
		l.quieto()
		z := c.hacer(2).leidas[0]
		if z.clase != piezaFigura || lejosDe(z.ancho, c.anchoTexto()) || lejosDe(z.alto, z.ancho*800/600) {
			t.Fatalf("falla %v: sale %+v", m.falla, z)
		}
		if got := l.recorteALaVista(2); got == nil || color.NRGBAModel.Convert(got) != colorDe(2) {
			t.Errorf("falla %v: se ve %v y no la página 2", m.falla, got)
		}
	}
	// Si tampoco se dibuja, lo dice.
	l := abrirLector(t, &motorDeColumna{total: 1, falla: true, sinDibujo: true})
	l.leer()
	l.quieto()
	f := unoDe(t, l.w.Content(), func(*figuraDeColumna) bool { return true })
	if unoDe(t, f, func(x *ui.Parrafo) bool { return true }).Texto != l.p.t("pdf.page.failed") {
		t.Error("no dice que no se ha podido dibujar")
	}
}

// Una figura se recorta de su página a la resolución de la pantalla, y lleva su nombre.
func TestLasFigurasSeRecortanDeSuPagina(t *testing.T) {
	m := &motorDeColumna{total: 9, bloques: func(n int) []motor.BloqueRefluido {
		return append(parrafos(n)[:1],
			motor.BloqueRefluido{Tipo: "Figure", Caja: [4]float64{150, 300, 450, 500}, Alt: "Las ventas de 2026"},
			motor.BloqueRefluido{Tipo: "Figure", Caja: [4]float64{0, 0, 60, 60}})
	}}
	l := abrirLector(t, m)
	c := l.leer()
	l.p.IrA(7)
	l.quieto()
	esperarQue(t, l.listo, "el dibujo", func() bool { return l.recorteALaVista(7) != nil })
	if got := color.NRGBAModel.Convert(l.recorteALaVista(7)); got != colorDe(7) {
		t.Errorf("el recorte es de otra página: %v", got)
	}
	zs := c.hacer(7).leidas
	f := c.montadas[zs[1]].(*figuraDeColumna)
	if f.AccessibilityRole() != fyne.AccessibleRoleButton || f.AccessibilityLabel() != "Las ventas de 2026. "+l.p.t("pdf.view.reflow.onPage") {
		t.Errorf("se llama %q", f.AccessibilityLabel())
	}
	if r := test.WidgetRenderer(f).(*figuraRenderer); r.dibujo.Size() != zs[1].dibujo || r.dibujo.Size().Width < 100 {
		t.Errorf("se pinta de %v y mide %v", r.dibujo.Size(), zs[1].dibujo)
	}
	if g := c.montadas[zs[2]].(*figuraDeColumna); !strings.HasPrefix(g.AccessibilityLabel(), l.p.t("group.image")+".") {
		t.Errorf("sin descripción se llama %q", g.AccessibilityLabel())
	}
	// Lo primero que se ve puede ser media figura.
	f0 := zs[1]
	l.p.mover(c.arribas[6] + f0.enSuPagina().Y + f0.alto/2 - c.desplazar.Offset.Y)
	if c.ancla.orden != 1 || abs32(c.ancla.parte-0.5) > 0.02 {
		t.Errorf("a media figura, el sitio es %+v", c.ancla)
	}
	// Con más letra, más grande, y se vuelve a pedir con más resolución.
	antes := len(m.dibujos)
	c.ponerLetra(3)
	l.quieto()
	img, _ := c.dibujos.de(7, zs[1].orden)
	if ancho := img.Bounds().Dx(); len(m.dibujos) == antes || float32(ancho) < 0.85*c.hacer(7).leidas[1].dibujo.Width {
		t.Errorf("al 300 %% se enseña con %d píxeles para %v", ancho, c.hacer(7).leidas[1].dibujo.Width)
	}
	// Pulsarla la enseña en su página.
	f = c.montadas[c.hacer(7).leidas[1]].(*figuraDeColumna)
	test.Tap(f)
	if l.p.enColumna() != nil || l.p.PaginaActual != 7 {
		t.Errorf("pulsarla lleva a la página %d", l.p.PaginaActual)
	}
}

// Un escaneo ofrece reconocer su texto, si hay con qué.
func TestUnEscaneoOfreceReconocerlo(t *testing.T) {
	foto := func(int) []motor.BloqueRefluido {
		return []motor.BloqueRefluido{{Tipo: "Figure", Caja: [4]float64{0, 0, 600, 800}}}
	}
	for _, hay := range []bool{false, true} {
		l := abrirLector(t, &motorDeColumna{total: 2, bloques: foto, ocr: hay})
		c := l.leer()
		if hay {
			esperarQue(t, l.listo, "saber que hay OCR", func() bool { return c.reconoce })
		}
		l.quieto()
		var b *ui.Boton
		todos(l.w.Content(), func(o fyne.CanvasObject) {
			if x, ok := o.(*ui.Boton); ok && x.Texto == l.p.t("pdf.tools.ocr") {
				b = x
			}
		})
		if (b != nil) != hay {
			t.Fatalf("con OCR %v: sale %v", hay, b)
		}
		if hay {
			test.Tap(b)
			if l.p.dialogo == nil {
				t.Error("no abre las herramientas")
			}
		}
	}
	// Un documento con texto no pregunta nada.
	l := abrirLector(t, &motorDeColumna{total: 2, ocr: true})
	if c := l.leer(); c.preguntado {
		t.Error("pregunta por el OCR de un documento con texto")
	}
}

// ---- El documento cambia ----

func TestAlCambiarElDocumentoSeVuelveALeerEnElMismoSitio(t *testing.T) {
	m := &motorDeColumna{total: 40}
	l := abrirLector(t, m)
	p := l.p
	c := l.leer()
	p.IrA(21)
	l.quieto()
	p.mover(c.arribas[20] + c.hacer(21).leidas[1].y + 30 - c.desplazar.Offset.Y)
	antes, _, _ := l.arriba()
	pedidas := len(m.lista())
	nuevo := *p.Contenido
	p.PonerContenido(&nuevo)
	l.quieto()
	ahora, s, _ := l.arriba()
	if p.enColumna() == nil || p.PaginaActual != 21 || ahora.pagina != antes.pagina || ahora.orden != antes.orden {
		t.Errorf("se leía el %d de la %d y se lee el %d de la %d (%q)", antes.orden, antes.pagina, ahora.orden, ahora.pagina, s)
	}
	if len(m.lista()) == pedidas {
		t.Error("enseña lo que decía el de antes")
	}
}

// En una hoja a dos columnas, a la altura de lo que se leía hay otra pieza que va antes.
func TestAlCambiarElDocumentoSeSigueEnLaMismaPieza(t *testing.T) {
	l := abrirLector(t, &motorDeColumna{total: 9, bloques: func(n int) []motor.BloqueRefluido {
		bs := parrafos(n)[:2]
		bs[0].Caja, bs[1].Caja = [4]float64{50, 100, 290, 700}, [4]float64{310, 100, 550, 700}
		return bs
	}})
	p := l.p
	c := l.leer()
	p.mover(c.arribas[1] + c.hacer(2).leidas[1].y + 30 - c.desplazar.Offset.Y)
	antes, _, a := l.arriba()
	nuevo := *p.Contenido
	p.PonerContenido(&nuevo)
	l.quieto()
	if ahora, _, b := l.arriba(); antes.orden != 1 || ahora.orden != 1 || ahora.pagina != 2 || abs32(a-b) > antes.linea {
		t.Errorf("se leía la pieza %d, a %v, y se lee la %d de la %d, a %v", antes.orden, a, ahora.orden, ahora.pagina, b)
	}
}

// Entrar otra vez no vuelve a leer nada, y lo que llega de otro documento se tira.
func TestLoLeidoSeGuarda(t *testing.T) {
	m := &motorDeColumna{total: 5}
	l := abrirLector(t, m)
	l.leer()
	antes := len(m.lista())
	l.p.alternarColumna()
	l.leer()
	if len(m.lista()) != antes {
		t.Error("al volver a entrar se lee otra vez")
	}
}

// Se recuerda que se leía así, y con qué letra; y al abrirlo otra vez se sigue.
func TestSeRecuerdaQueSeLeiaEnColumna(t *testing.T) {
	a := memoriaDePrueba{}
	con := func(p *Pantalla) { p.Almacen = a }
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(12, "texto"), con)
	doc := p.doc
	p.alternarColumna()
	p.CambiarZoom(2 * pasoZoom)
	p.Cargar()
	if s := leerSitios(a[claveSitios]); len(s) != 1 || !s[0].Columna || s[0].Letra != 1.3 || s[0].Pagina != 1 {
		t.Fatalf("se guarda %q", a[claveSitios])
	}
	p.Abrir(doc)
	abierto(t, p)
	if p.enColumna() == nil || p.letra() != 1.3 || p.barra.EnColumna != true {
		t.Errorf("al volver a abrirlo no está en la columna, o va al %v", p.letra())
	}
	p.alternarColumna()
	p.Cargar()
	if s := leerSitios(a[claveSitios]); len(s) != 0 {
		t.Errorf("fuera de la columna queda %q", a[claveSitios])
	}
	if p.columna != nil || p.letraDeColumna != 0 {
		t.Error("el documento siguiente hereda la columna")
	}
	for _, malo := range []string{`"letra":9`, `"letra":0`} {
		if s := leerSitios(`[{"documento":"a","pagina":1,"ajuste":"ancho","zoom":1,"columna":true,` + malo + `}]`); len(s) != 0 {
			t.Errorf("con %s se cree %+v", malo, s)
		}
	}
}

// Los casos que comparte con la columna de la web.
func TestLasCuentasDeLaColumnaSonLasDeLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("testdata/refluido.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos struct {
		Letra   []struct{ Pide, Es float64 }
		Tamanos []struct {
			Tam float64
			Es  float32
		}
		Apariciones []struct {
			En, Que string
			Cual    int
			Es      *[2]int
		}
		Escaneos []struct {
			Que   string
			Tipos []string
			Caja  [4]float64
			Es    bool
		}
	}
	if err := json.Unmarshal(crudo, &casos); err != nil {
		t.Fatal(err)
	}
	if len(casos.Letra) == 0 || len(casos.Tamanos) == 0 || len(casos.Apariciones) == 0 || len(casos.Escaneos) == 0 {
		t.Fatal("faltan casos")
	}
	for _, x := range casos.Letra {
		if got := acotarLetra(x.Pide); got != x.Es {
			t.Errorf("la letra a %v queda a %v; la web, a %v", x.Pide, got, x.Es)
		}
	}
	for _, x := range casos.Tamanos {
		zs, _ := colocada([]motor.BloqueRefluido{{Tipo: "P", Tam: x.Tam, Trozos: trozos("texto")}}, 500, 1, false)
		if abs32(zs[0].tam-x.Es*cuerpoColumna) > 0.001 {
			t.Errorf("un texto de %v va a %v; la web, a %v", x.Tam, zs[0].tam/cuerpoColumna, x.Es)
		}
	}
	for _, x := range casos.Apariciones {
		var quiero [2]int
		if x.Es != nil {
			quiero = *x.Es
		}
		if ini, fin := aparicion([]rune(x.En), []rune(x.Que), x.Cual); quiero != [2]int{ini, fin} {
			t.Errorf("%q número %d en %q está de %d a %d; la web dice %v", x.Que, x.Cual, x.En, ini, fin, quiero)
		}
	}
	pag := Pagina{Numero: 1, Ancho: 600, Alto: 800, Caja: Rect{0, 0, 600, 800}}
	for _, x := range casos.Escaneos {
		var bs []motor.BloqueRefluido
		for _, tipo := range x.Tipos {
			bs = append(bs, motor.BloqueRefluido{Tipo: tipo, Caja: x.Caja})
		}
		if got := esEscaneo(pag, &motor.PaginaRefluida{Bloques: bs}); got != x.Es {
			t.Errorf("%s: escaneo %v; la web dice %v", x.Que, got, x.Es)
		}
	}
}
