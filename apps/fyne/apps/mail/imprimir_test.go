// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/apps/notes"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
)

func TestImprimirMandaLaConversacionEntera(t *testing.T) {
	b, s, _ := conversacionLarga(t, 3, 0)
	var nombre string
	var datos []byte
	var fallo error
	veces, antes := 0, imprimirDatos
	t.Cleanup(func() { imprimirDatos = antes })
	imprimirDatos = func(n string, d []byte) error { veces++; nombre, datos = n, d; return fallo }

	entrada := slices.IndexFunc(b.P.Lector.elementosDeLectura(), func(o fyne.CanvasObject) bool {
		e, es := o.(*ui.ElementoMenu)
		return es && e.Texto == b.P.T.T("reader.print", nil)
	})
	if entrada < 0 {
		t.Fatal("«Más acciones» no ofrece imprimir")
	}
	b.P.Lector.elementosDeLectura()[entrada].(*ui.ElementoMenu).AlPulsar()
	if veces != 1 || nombre != "Calendario.pdf" || !bytes.HasPrefix(datos, []byte("%PDF-")) {
		t.Fatalf("se manda %d veces %q con %d bytes", veces, nombre, len(datos))
	}
	fallo = errors.New("sin impresora")
	b.imprimirConversacion()
	avisoDe(t, b, b.P.T.T("reader.printFailed", nil))

	// Con un mensaje que no se puede leer no se imprime nada.
	delete(b.cuerpos, "x1")
	delete(s.crudo, "x1")
	veces = 0
	b.imprimirConversacion()
	if veces != 0 {
		t.Error("imprime un hilo al que le falta un mensaje")
	}
}

func TestLaCabeceraImpresaDiceAQuien(t *testing.T) {
	b, _, _ := conversacionLarga(t, 1, 0)
	m := b.P.Lector.Conversacion.Mensajes[0]
	m.CC, m.CCO = []Direccion{{Correo: "copia@example.org"}}, []Direccion{{Correo: "oculta@example.org"}}
	x := b.mensajeImpreso(m)
	meta := strings.Join(x.Meta, "\n")
	if !strings.Contains(x.Remitente, "x0@example.org") || !strings.Contains(meta, FechaLarga(b.P.Locale, m.Recibido)) {
		t.Errorf("quién y cuándo: %q %q", x.Remitente, meta)
	}
	for _, quien := range []string{"ada@example.org", "copia@example.org", "oculta@example.org"} {
		if !strings.Contains(meta, quien) {
			t.Errorf("no dice %s:\n%s", quien, meta)
		}
	}
}

// textoImpreso es lo que dicen unas partes, con las imágenes como «<alt>».
func textoImpreso(partes []pdfdoc.Bloque) string {
	var s strings.Builder
	for _, p := range partes {
		if p.Imagen != nil {
			s.WriteString("<" + p.Imagen.Alt + ">")
			continue
		}
		for _, f := range p.Parrafo.Fragmentos {
			s.WriteString(f.Texto)
		}
	}
	return s.String()
}

func TestElCuerpoImpresoLlevaSuFormatoSinColores(t *testing.T) {
	h := hojaDeConversacion{remotas: map[string][]byte{"https://a.example/b.png": {1}}}
	m := mensajeImpreso{Partes: []eml.Adjunto{{CID: "logo", Datos: []byte{2}}}}
	c := cuerpoImpreso{imagen: func(src string) []byte { return h.imagen(m, src) }}
	partes := func(fuente string) []pdfdoc.Bloque {
		bloques := notes.Leer(fuente).Bloques
		out := make([]pdfdoc.Bloque, 0, len(bloques))
		for _, b := range bloques {
			out = append(out, c.partes(b)...)
		}
		return out
	}

	p := partes(`<p>Hola, <b>Ada</b>: <a href="https://sytue.eu/"><span style="color:#ffffff">pulsa</span></a></p>`)
	if len(p) != 1 || textoImpreso(p) != "Hola, Ada: pulsa" {
		t.Fatalf("sale %q", textoImpreso(p))
	}
	for _, f := range p[0].Parrafo.Fragmentos {
		if f.Color != "" || f.Negrita != (f.Texto == "Ada") || (f.Enlace != "") != (f.Texto == "pulsa") {
			t.Errorf("fragmento %+v", f)
		}
	}
	const fotos = `<p>Va <img src="cid:logo" alt="Logo"> y <img src="https://a.example/b.png" alt="Remota"></p>`
	if s := textoImpreso(partes(fotos)); !strings.Contains(s, "<Logo>") || !strings.Contains(s, "[Remota]") {
		t.Errorf("con las remotas bloqueadas sale %q", s)
	}
	m.Remotas = true
	if s := textoImpreso(partes(fotos)); !strings.Contains(s, "<Remota>") {
		t.Errorf("con las remotas a la vista sale %q", s)
	}
	if p := partes(`<p> </p>`); len(p) != 0 {
		t.Errorf("un párrafo en blanco trae %+v", p)
	}
}

// Una tabla de datos conserva su rejilla; la que solo coloca el correo, no.
func TestSoloLasTablasDeDatosSeImprimenComoTabla(t *testing.T) {
	c := cuerpoImpreso{imagen: func(string) []byte { return nil }}
	tabla := func(fuente string) (pdfdoc.Tabla, bool) {
		bloques := notes.Leer(fuente).Bloques
		return c.tabla(bloques[0].Celda.Tabla, bloques)
	}
	x, si := tabla(`<table><tr><th>Concepto</th><th>Precio</th></tr><tr><td>Café</td><td>2 €</td></tr><tr><td colspan="2">Total: 2 €</td></tr></table>`)
	if !si || len(x.Filas) != 3 {
		t.Fatalf("la factura no sale como tabla: %+v", x)
	}
	for i, f := range x.Filas {
		if len(f) != 2 {
			t.Errorf("la fila %d tiene %d celdas", i, len(f))
		}
	}
	if !x.Filas[0][1].Encabezado || textoImpreso(x.Filas[1][0].Bloques) != "Café" || x.Filas[2][0].ColSpan != 2 || !x.Filas[2][1].Cubierta {
		t.Errorf("la rejilla es %+v", x.Filas)
	}
	for nombre, fuente := range map[string]string{
		"de una columna":     `<table><tr><td>Hola</td></tr></table>`,
		"con márgenes":       `<table><tr><td></td><td>Hola</td><td></td></tr></table>`,
		"con otra dentro":    `<table><tr><td>Uno</td><td><table><tr><td>Dos</td></tr></table></td></tr></table>`,
		"con cien columnas":  `<table><tr><td>Uno</td><td>Dos</td></tr><tr><td colspan="100">Tres</td></tr></table>`,
		"con una fila hueca": `<table><tr><td></td><td></td></tr></table>`,
	} {
		if _, si := tabla(fuente); si {
			t.Errorf("la tabla %s se imprime con rejilla", nombre)
		}
	}
	// Y lo que lleva la de dentro no se pierde.
	c.d = pdfdoc.Nuevo(pdfdoc.Opciones{Titulo: "x"})
	vistos := 0
	c.imagen = func(string) []byte { vistos++; return nil }
	c.documento(notes.Leer(`<table><tr><td>Uno</td><td><table><tr><td><img src="cid:a" alt=""></td></tr></table></td></tr></table>`), 0)
	if vistos == 0 {
		t.Error("se pierde lo de la tabla de dentro")
	}
}
