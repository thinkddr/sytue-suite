// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestCapturasDeLasVeinte deja en SYTUE_CAPTURAS un PNG por pantalla nueva de Drive, a
// 1280 y a 390 y en los dos temas. Sin la variable no hace nada.
func TestCapturasDeLasVeinte(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	t.Cleanup(func() { tema.Elegir("") })
	foto := func() string {
		img := image.NewRGBA(image.Rect(0, 0, 900, 600))
		for x := range 900 {
			for y := range 600 {
				img.Set(x, y, color.RGBA{R: uint8(x / 4), G: uint8(y / 3), B: 140, A: 255})
			}
		}
		var b bytes.Buffer
		if err := jpeg.Encode(&b, img, nil); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}()
	dentroDelZip := map[string][]byte{"léeme.txt": []byte("hola"), "../escapa.txt": []byte("x")}
	for i := range 12 {
		dentroDelZip[fmt.Sprintf("facturas/2026/factura-%02d-con-un-nombre-bastante-largo.pdf", i)] = make([]byte, 1000*(i+1))
	}
	archivo := string(zipDe(t, dentroDelZip))
	var tabla strings.Builder
	tabla.WriteString("Producto;Unidades;Precio;Proveedor;Observaciones\n")
	for i := range 40 {
		fmt.Fprintf(&tabla, "Artículo %d;%d;%d,50;Proveedor del norte;Una observación que se alarga bastante\n", i, i*3, i)
	}
	md := "# Plan de viaje\n\nSalimos el **viernes** con _todo_ listo. Ver `mapa.png` y [la web](https://fuera.invalid).\n\n## Qué llevar\n\n- Ropa de abrigo para la montaña, que por la noche refresca mucho\n  - Guantes\n- [x] Billetes\n- [ ] Seguro\n\n> El tren sale a las 9 y no espera a nadie, así que hay que estar allí con tiempo.\n\n---\n\n1. Llegar\n2. Descansar\n\n```\nsalida = 09:00\nllegada = 12:30\n```\n"

	for _, nombreTema := range []string{"claro", "oscuro"} {
		tema.Elegir(nombreTema)
		for _, tam := range []fyne.Size{fyne.NewSize(1280, 800), fyne.NewSize(390, 780)} {
			var p *Pantalla
			borrado := func(n *nodoMemoria) *nodoMemoria { n.borrado = true; return n }
			nueva := func() *Pantalla {
				version := ficheroMem("v", "raiz", "acta.txt", "Orden del día\nPrimero, el presupuesto\nRuegos y preguntas")
				version.versiones = append(version.versiones, "Orden del día\nPrimero, el presupuesto de 2027 con todos sus anexos y las notas de cada responsable\nSegundo, la sede\nRuegos y preguntas")
				d := nuevoDriveMemoria(
					carpetaMem("c", "raiz", "Facturas"), carpetaMem("c2", "raiz", "Fotos del viaje"),
					ficheroMem("i1", "raiz", "IMG_0001.jpg", foto), ficheroMem("i2", "raiz", "IMG_0002.jpg", foto),
					ficheroMem("m", "raiz", "plan.md", md), ficheroMem("t", "raiz", "compras.csv", tabla.String()),
					ficheroMem("z", "raiz", "documentos.zip", archivo), version,
					ficheroMem("f1", "c", "factura.pdf", strings.Repeat("x", 90_000)), ficheroMem("f2", "c2", "factura (copia).pdf", strings.Repeat("x", 90_000)),
					borrado(ficheroMem("b1", "raiz", "borrador del informe anual.docx", "1")), borrado(ficheroMem("b2", "raiz", "lista.txt", "2")), borrado(carpetaMem("b3", "raiz", "Vieja")))
				q := pantallaCon(t, d)
				q.Almacen = almacenMapa{claveFijadas: `["c","c2"]`}
				q.win.Resize(tam)
				q.explor.Ventana, q.papelera.Ventana = tam.Width, tam.Width
				q.cargarFijadas()
				q.win.SetContent(q.Objeto())
				p = q
				return q
			}
			guardar := func(nombre string) {
				t.Helper()
				for range 6 {
					esperar()
				}
				f, err := os.Create(filepath.Join(dir, fmt.Sprintf("%s-%s-%d.png", nombre, nombreTema, int(tam.Width))))
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = f.Close() }()
				if err := png.Encode(f, p.win.Canvas().Capture()); err != nil {
					t.Fatal(err)
				}
			}
			el := func(id string) Elemento { return p.elementoDePrueba(t, id) }

			nueva()
			guardar("lista")
			for _, id := range []string{"i1", "i2", "c2"} {
				p.explor.Seleccion[id] = true
			}
			p.Repintar()
			guardar("seleccion")

			nueva()
			p.explor.Consulta = "a"
			p.explor.buscador.PonerTexto("a")
			p.ejecutarBusqueda("a")
			esperar()
			p.afinarBusqueda(FiltroBusqueda{Tamano: "pequeno"})
			guardar("filtros")
			nueva().menuMas(p.explor.buscador)
			guardar("menu")

			nueva()
			prog := NuevoProgreso(3)
			prog.Empezar(0, "IMG_0001.jpg")
			prog.Cancelar = func() {}
			quitar := p.conFranja(prog)
			p.Repintar()
			guardar("franja")
			quitar()

			nueva().dialogoRepetido(Entrada{Nombre: "acta.txt", Tamano: 1400, Flujo: io.NopCloser(strings.NewReader(""))}, el("v"), 3, func(decision) {})
			guardar("repetido")

			nueva()
			r := p.dialogoRenombrarVarios([]Elemento{el("i1"), el("i2")}, p.explor.Elementos)
			r.d.Mostrar(p.win.Canvas())
			r.buscar.PonerTexto("IMG_000")
			r.por.PonerTexto("Playa ")
			r.calcular()
			guardar("renombrar")

			nueva().pedirEspacio(false)
			guardar("espacio")
			nueva().pedirEspacio(true)
			guardar("duplicados")

			nueva().pasarFotos()
			guardar("imagen")
			nueva()
			vp := p.pasarFotos()
			for range 3 {
				vp.foto.acercar(1)
			}
			vp.foto.girar()
			guardar("imagen-ampliada")

			nueva().pedirVista(el("m"))
			guardar("markdown")
			nueva().pedirVista(el("t"))
			guardar("csv")
			nueva().pedirVista(el("z"))
			guardar("zip")

			nueva().pedirTexto(el("v"), "")
			guardar("editor")
			dt := nueva().pedirTexto(el("v"), "")
			dt.area.PonerTexto("Orden del día\nLo mío")
			dt.conflicto = true
			dt.pintar()
			guardar("editor-conflicto")
			nueva().pedirTexto(Elemento{}, "una lista\npegada")
			guardar("editor-nuevo")

			nueva()
			p.irA(Papelera)
			p.cargarPapelera()
			p.papelera.Marcados["b1"], p.papelera.Marcados["b2"] = true, true
			p.Repintar()
			guardar("papelera")

			nueva()
			s := &selectorCarpeta{p: p, el: el("v")}
			p.abrirSelector(s, "Mover")
			guardar("mover")

			nueva().pedirVersiones(el("v"))
			guardar("versiones")
			nueva().pedirVersiones(el("v")).comparar(1)
			guardar("comparar")

			nueva().pedirDetalles(el("v"))
			guardar("detalles")
			nueva().pedirDetalles(el("c"))
			guardar("detalles-carpeta")
		}
	}
}
