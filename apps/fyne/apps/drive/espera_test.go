// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// enDisco deja unos ficheros en una carpeta temporal y da sus rutas; su contenido es su
// nombre, o el que se diga tras un «=».
func enDisco(t *testing.T, nombres ...string) []string {
	t.Helper()
	dir := t.TempDir()
	rutas := make([]string, 0, len(nombres))
	for _, n := range nombres {
		n, contenido, ok := strings.Cut(n, "=")
		if !ok {
			contenido = n
		}
		ruta := filepath.Join(dir, n)
		if err := os.WriteFile(ruta, []byte(contenido), 0o600); err != nil {
			t.Fatal(err)
		}
		rutas = append(rutas, ruta)
	}
	return rutas
}

// textoEspera es lo que dice la franja de lo que no se ha podido subir; vacío, no está.
func textoEspera(p *Pantalla) string {
	esperar()
	if p.explor.Espera == nil {
		return ""
	}
	return p.explor.Espera.Texto
}

// reintentar pulsa «Reintentar» en la franja, y espera a que acabe.
func reintentar(t *testing.T, p *Pantalla) {
	t.Helper()
	p.win.SetContent(p.Objeto())
	// La carpeta se puede estar repintando todavía tras la subida.
	b := botonCon(p.win.Content(), p.tr.T("files.retry", nil))
	for i := 0; i < 200 && b == nil; i++ {
		esperar()
		b = botonCon(p.win.Content(), p.tr.T("files.retry", nil))
	}
	if b == nil {
		t.Fatal("la franja no lleva «Reintentar»")
	}
	test.Tap(b)
	esperar()
	p.turnoDeSubir()()
}

// VISTO EN ROJO (2026-12-24): se decía «1 de 3 subidos» sin cuál faltaba, y había que
// volver a elegirlos todos.
func TestLoQueNoSubeEsperaConSuNombreYSeReintenta(t *testing.T) {
	d := nuevoDriveMemoria()
	p := pantallaCon(t, d)
	d.falla = func(n string) int {
		if n == "dos.txt" {
			return 500
		}
		return 0
	}
	p.subirYa("", Rutas(enDisco(t, "uno.txt", "dos.txt", "tres.txt")))
	igualArbol(t, d, "uno.txt=uno.txt", "tres.txt=tres.txt")
	if a := ultimoAviso(p); a.Titulo != p.tr.T("files.upload.partial", i18n.Vars{"uploaded": 2, "count": 3, "failed": 1}) || a.Descripcion != "dos.txt" {
		t.Errorf("el aviso dice %q, %q", a.Titulo, a.Descripcion)
	}
	if got := textoEspera(p); got != p.tr.T("files.waiting.failed", nil)+" dos.txt" {
		t.Errorf("la franja dice %q", got)
	}
	d.falla = nil
	reintentar(t, p)
	igualArbol(t, d, "uno.txt=uno.txt", "dos.txt=dos.txt", "tres.txt=tres.txt")
	if got := textoEspera(p); got != "" {
		t.Errorf("la franja sigue: %q", got)
	}
}

// Sin red se para a los dos fallos seguidos: con mil ficheros eran mil esperas.
func TestSinRedSeParaYLoQueFaltaEspera(t *testing.T) {
	d := nuevoDriveMemoria()
	p := pantallaCon(t, d)
	var pedidas atomic.Int32
	d.falla = func(string) int { pedidas.Add(1); return -1 }
	nombres := []string{"a1", "a2", "a3", "a4", "a5", "a6", "a7", "a8"}
	p.subirYa("", Rutas(enDisco(t, nombres...)))
	if n := pedidas.Load(); n > 4 { // dos ficheros, y el reintento de cada petición
		t.Errorf("sin red se han pedido %d", n)
	}
	if got, quiero := textoEspera(p), p.tr.T("files.waiting.network", nil)+" a1, a2, a3, a4, a5, "+p.tr.T("files.upload.andMore", i18n.Vars{"count": 3}); got != quiero {
		t.Errorf("la franja dice %q y quiero %q", got, quiero)
	}
	d.falla = nil
	reintentar(t, p)
	if got := d.arbol(); len(got) != len(nombres) {
		t.Errorf("tras reintentar hay %q", got)
	}
}

// Lo que no cupo no impide subir lo que sí cabe.
func TestSinSitioSubeLoPequeño(t *testing.T) {
	d := nuevoDriveMemoria()
	p := pantallaCon(t, d)
	var pedidas []string
	d.falla = func(n string) int {
		pedidas = append(pedidas, n)
		if strings.HasPrefix(n, "g") {
			return 507
		}
		return 0
	}
	p.subirYa("", Rutas(enDisco(t, "g1="+strings.Repeat("x", 200), "g2="+strings.Repeat("x", 300), "p=1")))
	igualArbol(t, d, "p=1")
	if !slices.Equal(pedidas, []string{"g1", "p"}) {
		t.Errorf("se ha intentado %q: lo que ocupa más que lo que no cupo no se intenta", pedidas)
	}
	if got := textoEspera(p); got != p.tr.T("files.waiting.space", nil)+" g1, g2" {
		t.Errorf("la franja dice %q", got)
	}
}

// El flujo del móvil no se puede volver a leer: se dice cuál, y no se ofrece reintentarlo.
func TestUnFlujoYaLeidoNoSeOfreceReintentar(t *testing.T) {
	d := nuevoDriveMemoria()
	p := pantallaCon(t, d)
	d.falla = func(string) int { return 500 }
	p.subirYa("", []Entrada{Fluido("foto.jpg", 1, io.NopCloser(strings.NewReader("1")))})
	if a := ultimoAviso(p); a.Descripcion != "foto.jpg" {
		t.Errorf("no se dice cuál: %q", a.Descripcion)
	}
	if got := textoEspera(p); got != "" {
		t.Errorf("se ofrece reintentar un flujo ya leído: %q", got)
	}
}

// VISTO EN ROJO (2026-12-24): la carpeta vacía no se creaba, y el nombre con la tilde en
// dos piezas quedaba junto al que se ve igual.
func TestSubirUnaCarpetaConVaciasYNombresRaros(t *testing.T) {
	obra := filepath.Join(t.TempDir(), "Obra")
	if err := os.MkdirAll(filepath.Join(obra, "Fotos", "Vacía"), 0o750); err != nil {
		t.Fatal(err)
	}
	for n, c := range map[string]string{"cafe\u0301.txt": "nfd", "café.txt": "nfc", strings.Repeat("ñ", 120) + ".pdf": "largo"} {
		if err := os.WriteFile(filepath.Join(obra, n), []byte(c), 0o600); err != nil {
			t.Skip("este disco no distingue las tildes:", err)
		}
	}
	// APFS no da error: guarda los dos nombres en el mismo fichero.
	if es, err := os.ReadDir(obra); err != nil || len(es) != 4 {
		t.Skip("este disco no distingue las tildes:", len(es), err)
	}
	d := nuevoDriveMemoria()
	p := pantallaCon(t, d)
	entradas, ilegibles := EntradasDe([]string{obra, filepath.Join(obra, "no está")})
	if !slices.Equal(ilegibles, []string{"no está"}) {
		t.Errorf("ilegibles %q", ilegibles)
	}
	entradas, err := p.decidirRepetidos("", entradas)
	if err != nil {
		t.Fatal(err)
	}
	p.subirYa("", entradas)
	igualArbol(t, d, "Obra/", "Obra/Fotos/", "Obra/Fotos/Vacía/",
		"Obra/café.txt=nfd", "Obra/café (2).txt=nfc", "Obra/"+strings.Repeat("ñ", 120)+".pdf=largo")
	if a := ultimoAviso(p); a.Titulo != p.tr.T("files.upload.done", i18n.Vars{"count": 3}) {
		t.Errorf("el aviso dice %q", a.Titulo)
	}
}

// Si donde va la carpeta hay un fichero con su nombre, lo de dentro no cae en la raíz.
func TestUnaCarpetaQueNoSePuedeCrearDejaLoSuyoEnEspera(t *testing.T) {
	d := nuevoDriveMemoria(ficheroMem("a", "raiz", "Obra", "soy un fichero"))
	p := pantallaCon(t, d)
	d.sinCarpetas = true
	obra := filepath.Join(t.TempDir(), "Obra")
	if err := os.MkdirAll(obra, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(obra, "x.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	entradas, _ := EntradasDe([]string{obra})
	p.subirYa("", entradas)
	igualArbol(t, d, "Obra=soy un fichero")
	if got := textoEspera(p); got != p.tr.T("files.waiting.failed", nil)+" x.txt" {
		t.Errorf("la franja dice %q", got)
	}
}

// Restaurar dice dónde queda si su carpeta ya no está.
func TestRestaurarDiceDondeQueda(t *testing.T) {
	c, a := carpetaMem("c", "raiz", "Viaje"), ficheroMem("a", "c", "a.txt", "A")
	c.borrado, a.borrado = true, true
	p := pantallaCon(t, nuevoDriveMemoria(c, a))
	p.cargarPapelera()
	esperar()
	for _, el := range p.papelera.Elementos {
		if el.ID == "a" {
			p.restaurar(el)
		}
	}
	if got, quiero := ultimoAviso(p).Titulo, p.tr.T("trash.restoredAs", i18n.Vars{"name": "a.txt", "folder": p.tr.T("nav.myDrive", nil)}); got != quiero {
		t.Errorf("dice %q y quiero %q", got, quiero)
	}
}
