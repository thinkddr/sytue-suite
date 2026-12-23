// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"maps"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfsimple"
)

// TestAdjuntarYQuitarComoLaWeb: los dos cambios que manda el panel llevan los campos de
// la web y el fichero en la parte que lee el motor para esa operación; el tope es el
// suyo; y los botones están donde la web los pone.
func TestAdjuntarYQuitarComoLaWeb(t *testing.T) {
	if maxAdjuntoBytes != pdf.MaxAttachmentBytes {
		t.Errorf("el tope del panel es %d y el del motor %d", maxAdjuntoBytes, pdf.MaxAttachmentBytes)
	}
	c := cambioAdjuntar("notas.txt", []byte("hola"))
	campo, _ := pdf.EditOperationFile(c.Op)
	if c.Op != "adjuntar" || !maps.Equal(c.Campos, map[string]string{"nombre": "notas.txt"}) || c.Copia ||
		len(c.Partes) != 1 || c.Partes[0].Campo != campo || string(c.Partes[0].Datos) != "hola" {
		t.Errorf("adjuntar manda %+v; el motor lee el fichero de %q", c, campo)
	}
	// Con cuál de los que se llaman igual: el tercero de tres «informe.pdf».
	q := cambioQuitarAdjunto(Adjunto{Nombre: "informe.pdf", Cual: 2})
	if q.Op != "quitar-adjunto" || q.Copia || len(q.Partes) != 0 ||
		!maps.Equal(q.Campos, map[string]string{"nombre": "informe.pdf", "cual": "2"}) {
		t.Errorf("quitar manda %+v", q)
	}

	// «Quitar» en la ficha, en rojo, y «Adjuntar un fichero» DEBAJO de la lista.
	_, w := pantallaConPanel(t, PanelAdjuntos)
	defer w.Close()
	var ficha *recuadro
	var quitar, anadir *Accion
	todos(w.Content(), func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *recuadro:
			ficha = x
		case *Accion:
			switch x.Texto {
			case "Quitar":
				quitar = x
			case "Adjuntar un fichero":
				anadir = x
			}
		}
	})
	if ficha == nil || quitar == nil || anadir == nil {
		t.Fatal("falta la ficha, su «Quitar» o «Adjuntar un fichero»")
	}
	f := absoluta(ficha)
	if x := absoluta(quitar); quitar.Tinta != "danger-text" || x.Y < f.Y || x.Y > f.Y+ficha.Size().Height {
		t.Errorf("«Quitar» en %v con tinta %q; la ficha en %v de %v", x, quitar.Tinta, f, ficha.Size())
	}
	if y := absoluta(anadir).Y; y < f.Y+ficha.Size().Height {
		t.Errorf("«Adjuntar un fichero» en y=%g, encima del final de la ficha (%g)", y, f.Y+ficha.Size().Height)
	}

	// Sin adjuntos el panel sigue ofreciendo adjuntar: es el PDF que más lo necesita.
	vacio := documentoDePrueba()
	vacio.Adjuntos = nil
	_, w2 := pantallaConDocumento(t, vacio, PanelAdjuntos)
	defer w2.Close()
	hay := false
	todos(w2.Content(), func(o fyne.CanvasObject) {
		if x, ok := o.(*Accion); ok && x.Texto == "Adjuntar un fichero" {
			hay = true
		}
	})
	if !hay {
		t.Error("un documento sin adjuntos no ofrece adjuntar uno")
	}
}

// TestAdjuntarEnPaginaLoEntiendeElMotor: la herramienta «Adjuntar fichero» manda
// «Adjuntar» con la página, la esquina y quien lo pone, y el motor lo pone ahí, como
// clip de esa página y con su autor.
func TestAdjuntarEnPaginaLoEntiendeElMotor(t *testing.T) {
	c := cambioAdjuntarEnPagina("acta.txt", []byte("ACTA"), 1, 72.5, 700, "Ana")
	if !maps.Equal(c.Campos, map[string]string{"nombre": "acta.txt", "pagina": "1", "x": "72.5", "y": "700", "autor": "Ana"}) {
		t.Fatalf("campos = %v", c.Campos)
	}
	w := pdfsimple.Nuevo()
	w.Texto("contrato", "F1", 12)
	doc, err := pdf.LeerPDF(w.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	campos := maps.Clone(c.Campos)
	campos["op"] = c.Op
	res, err := pdf.ApplyEditOperation(doc, pdf.EditOperationInput{Fields: campos, Attachment: c.Partes[0].Datos})
	if err != nil {
		t.Fatal(err)
	}
	d2, err := pdf.LeerPDF(res.Data)
	if err != nil {
		t.Fatal(err)
	}
	a := d2.AnotacionesDelDocumento()
	if len(a) != 1 || a[0].Tipo != "FileAttachment" || a[0].Autor != "Ana" || a[0].Rect[0] != 72.5 || a[0].Rect[3] != 700 {
		t.Errorf("clip = %+v", a)
	}
	if l := d2.AdjuntosDelDocumento(); len(l) != 1 || l[0].Pagina != 0 {
		t.Errorf("adjuntos = %+v; quería acta.txt en la página 1", l)
	}
}
