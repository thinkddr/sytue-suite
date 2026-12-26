// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// formularioDeDatos es una página con el nombre y la talla, que es una de tres.
func formularioDeDatos(t *testing.T, nombre string) []byte {
	return conCamposDeDatos(t, paginasDeTexto(1, "Alta"), nombre)
}

func conCamposDeDatos(t *testing.T, pdf []byte, nombre string) []byte {
	t.Helper()
	doc, err := motor.LeerPDF(pdf)
	if err != nil {
		t.Fatal(err)
	}
	pdf, err = motor.AnadirCamposPDF(doc, []motor.CampoNuevo{
		{Tipo: motor.CampoTexto, Nombre: "nombre", Rect: [4]float64{50, 600, 250, 620}, Valor: nombre},
		{Tipo: motor.CampoDesplegable, Nombre: "talla", Rect: [4]float64{50, 560, 250, 580}, Opciones: []string{"S", "M", "L"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return pdf
}

// abrirDatosDesdeElPanel pulsa el botón del panel de campos y da el diálogo.
func abrirDatosDesdeElPanel(t *testing.T, p *Pantalla, boton string) *dialogoAbierto {
	t.Helper()
	p.panel.Abrir(PanelCampos)
	accionDe(t, p.raiz, boton).AlPulsar()
	hasta(t, func() bool { return p.dialogo != nil })
	return p.dialogo
}

// enElDialogo son los textos que se leen en él.
func enElDialogo(a *dialogoAbierto) string {
	var out []string
	for _, o := range objetosDe(a.cuerpo) {
		if x, ok := o.(*ui.Parrafo); ok {
			out = append(out, x.Texto)
		}
	}
	return strings.Join(append(out, a.fallo), "\n")
}

func descargasDePrueba(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	carpetaDescargas = func() (string, error) { return dir, nil }
	t.Cleanup(func() { carpetaDescargas = ficheros.Carpeta })
	return dir
}

// Los de Drive, los de una carpeta y los del equipo, cada uno en su fila; de lo que no se ha
// podido leer se dice cuál, y lo escrito en el formulario se guarda antes de leerlo.
func TestReunirLosDatosDeVariosFormularios(t *testing.T) {
	dir := descargasDePrueba(t)
	p, d, _ := abrirDeVerdad(t, formularioDeDatos(t, "Ana"))
	d.meter("Bea.pdf", formularioDeDatos(t, "Bea"))
	d.meter("notas.txt", []byte("no es un PDF"))
	d.meter("Sin campos.pdf", paginasDeTexto(1, "x"))
	suelto := filepath.Join(t.TempDir(), "Eva.pdf")
	if err := os.WriteFile(suelto, formularioDeDatos(t, "=Eva"), 0o600); err != nil {
		t.Fatal(err)
	}
	elegirVariosPDF = func(string) ([]string, error) { return []string{suelto}, nil }
	t.Cleanup(func() {
		elegirVariosPDF = func(s string) ([]string, error) { return ficheros.ElegirConTipos(s, "pdf") }
	})

	p.panel.respuestas().poner(campoLeido(t, p, "nombre"), "Ana María")
	a := abrirDatosDesdeElPanel(t, p, "Reunir datos en una hoja")
	if d.versiones("opaco-1") != 2 {
		t.Error("lo escrito no se ha guardado antes")
	}
	rutas, _ := primero[*ui.AreaTexto](objetosDe(a.cuerpo))
	if rutas.Texto() != "/Nóminas/Contrato.pdf" {
		t.Errorf("se propone %q", rutas.Texto())
	}
	rutas.PonerTexto(" ")
	if !a.botonAplicar.Inerte {
		t.Error("sin ninguno se puede reunir")
	}
	rutas.PonerTexto("/Nóminas/Contrato.pdf\n/Nóminas/\n/Nóminas/no está.pdf")
	accionQueEmpieza(t, a, "Añadir PDF de este equipo").AlPulsar()
	hasta(t, func() bool { return accionQueEmpieza(t, a, "Eva.pdf · ") != nil })
	pulsarDelPie(t, a)
	hasta(t, func() bool { return strings.Contains(enElDialogo(a), "Guardado en Descargas") })
	const quiero = "Documentos: 3. Campos: 2. Guardado en Descargas como datos.csv.\n" +
		"Sin campos.pdf: Este documento no tiene campos de formulario.\n" +
		"/Nóminas/no está.pdf: No se ha podido leer este fichero de Sytue Drive. Puede que lo hayan movido o renombrado, o que ya no esté compartido contigo.\n"
	if got := enElDialogo(a); !strings.Contains(got, quiero) {
		t.Errorf("dice %q", got)
	}
	datos, err := os.ReadFile(filepath.Join(dir, "datos.csv"))
	if err != nil {
		t.Fatal(err)
	}
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(datos, []byte("\ufeff"))))
	r.Comma = ';'
	filas, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	quieroFilas := [][]string{{"Archivo", "nombre", "talla"}, {"Contrato.pdf", "Ana María", ""}, {"Bea.pdf", "Bea", ""}, {"Eva.pdf", "'=Eva", ""}}
	if !slices.EqualFunc(filas, quieroFilas, slices.Equal[[]string]) {
		t.Errorf("la hoja es %q", filas)
	}
	// Y en Excel, con el otro nombre de fichero.
	s := selectorDe(t, a, "Formato")
	s.AlElegir(1)
	pulsarDelPie(t, a)
	hasta(t, func() bool { return strings.Contains(enElDialogo(a), "datos.xlsx") })
	if x, err := os.ReadFile(filepath.Join(dir, "datos.xlsx")); err != nil || !bytes.HasPrefix(x, []byte("PK")) {
		t.Errorf("en Excel queda %.8q: %v", x, err)
	}

	// Los que llevan la contraseña del que está abierto también se leen.
	doc, err := motor.LeerPDF(formularioDeDatos(t, "Ana"))
	if err != nil {
		t.Fatal(err)
	}
	conClave, err := motor.ProtegerPDF(doc, motor.OpcionesProteccion{ContrasenaUsuario: "abre", Permitir: motor.PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	p.doc.clave = "abre"
	_, informe, err := p.doc.hojaDeDatos(t.Context(), map[string]string{"op": motor.ReunirDatos}, nil, func(context.Context) ([]api.PDFFichero, []motor.DocumentoOmitido, error) {
		return []api.PDFFichero{{Nombre: "a.pdf", Datos: conClave}}, nil, nil
	})
	if err != nil || informe.Documentos != 1 {
		t.Errorf("con su contraseña: %+v, %v", informe, err)
	}

	// De demasiados no se lee ninguno, y si ninguno da una fila no se deja una hoja vacía.
	elegirVariosPDF = func(string) ([]string, error) {
		return slices.Repeat([]string{suelto}, motor.MaxFormulariosReunidos), nil
	}
	accionQueEmpieza(t, a, "Eva.pdf · ").AlPulsar()
	hasta(t, func() bool { return accionQueEmpieza(t, a, "Eva.pdf, Eva.pdf") != nil })
	pulsarDelPie(t, a)
	hasta(t, func() bool { return strings.Contains(a.fallo, "más de 500 documentos") })
	elegirVariosPDF = func(string) ([]string, error) { return []string{filepath.Join(dir, "datos.csv")}, nil }
	accionQueEmpieza(t, a, "Eva.pdf, ").AlPulsar()
	hasta(t, func() bool { return accionQueEmpieza(t, a, "datos.csv · ") != nil })
	rutas.PonerTexto("/Nóminas/Sin campos.pdf")
	pulsarDelPie(t, a)
	hasta(t, func() bool { return strings.Contains(enElDialogo(a), "Documentos: 0.") })
	if strings.Contains(enElDialogo(a), "Guardado en") {
		t.Error("deja una hoja sin ninguna fila")
	}
}

// accionQueEmpieza es la zona de elegir un fichero: su nombre es lo elegido y qué hace.
func accionQueEmpieza(t *testing.T, a *dialogoAbierto, nombre string) (hay *Accion) {
	t.Helper()
	for _, o := range objetosDe(a.cuerpo) {
		if x, ok := o.(*Accion); ok && strings.HasPrefix(x.Nombre, nombre) {
			hay = x
		}
	}
	return hay
}

func conHoja(t *testing.T, hoja string, err error) {
	t.Helper()
	antes := elegirHoja
	elegirHoja = func(_ string, listo func(string, []byte, error)) { listo("gente.csv", []byte(hoja), err) }
	t.Cleanup(func() { elegirHoja = antes })
}

// Un PDF por fila, con el nombre de una columna; de lo que no entra se dice la fila y el campo.
func TestRellenarDesdeUnaHoja(t *testing.T) {
	dir := descargasDePrueba(t)
	p, d, w := abrirDeVerdad(t, conCamposDeDatos(t, firmado(t), ""))
	a := abrirDatosDesdeElPanel(t, p, "Rellenar desde una hoja")
	if !a.botonAplicar.Inerte {
		t.Error("sin hoja se puede rellenar")
	}
	elegir := func() {
		for _, x := range []string{"Elegir el CSV", "gente.csv · "} {
			if b := accionQueEmpieza(t, a, x); b != nil {
				b.AlPulsar()
				return
			}
		}
		t.Fatal("no hay dónde elegir la hoja")
	}
	conHoja(t, "otra;cosa\n1;2", nil)
	elegir()
	hasta(t, func() bool { return a.fallo != "" })
	if a.fallo != "Ninguna columna de la hoja se llama como un campo de este formulario." || !a.botonAplicar.Inerte {
		t.Errorf("con una hoja de otra cosa dice %q", a.fallo)
	}
	conHoja(t, "", errors.New("sin permiso"))
	elegir()
	if !strings.HasPrefix(a.fallo, "No se ha podido leer la hoja.") {
		t.Errorf("sin poder leerla dice %q", a.fallo)
	}
	conHoja(t, "nombre;talla;Puesto\nAna;M;x\nLeo;XXL;x\n", nil)
	elegir()
	hasta(t, func() bool { return !a.botonAplicar.Inerte })
	if got := enElDialogo(a); !strings.Contains(got, "Filas: 2. Columnas que son campos: 2. No son de ningún campo: Puesto.") || a.fallo != "" {
		t.Errorf("de la hoja dice %q", got)
	}
	s := selectorDe(t, a, "Nombre de cada PDF")
	if !slices.Equal(s.Opciones, []string{"Con un número", "nombre", "talla", "Puesto"}) {
		t.Errorf("se ofrece %q", s.Opciones)
	}
	s.AlElegir(1)
	pulsarDelPie(t, a)
	hasta(t, func() bool { return strings.Contains(enElDialogo(a), "Guardado en Descargas") })
	const quiero = "Documentos: 2. Guardado en Descargas como Contrato - formulario.zip.\n" +
		"Filas 3 · talla: No es ninguna de sus opciones.\nNo son de ningún campo: Puesto."
	if got := enElDialogo(a); !strings.Contains(got, quiero) {
		t.Errorf("dice %q", got)
	}
	z, err := zip.OpenReader(filepath.Join(dir, "Contrato - formulario.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = z.Close() }()
	if len(z.File) != 2 || z.File[0].Name != "Ana.pdf" || z.File[1].Name != "Leo.pdf" {
		t.Errorf("van %d", len(z.File))
	}

	// Unidos, el firmado deja de estarlo: se pregunta.
	casilla, _ := primero[*casillaNativa](objetosDe(a.cuerpo))
	casilla.AlCambiar(true)
	pulsarDelPie(t, a)
	hasta(t, func() bool {
		return !a.botonAplicar.Inerte && w.Canvas().Overlays().Top() != nil && encimaDice(w, "Guardar e invalidar las firmas")
	})
	if _, err := os.Stat(filepath.Join(dir, "Contrato - formulario.pdf")); err == nil {
		t.Error("se une sin preguntar")
	}
	pulsarElDe(t, w, "Guardar e invalidar las firmas")
	hasta(t, func() bool { return strings.Contains(enElDialogo(a), "Contrato - formulario.pdf") })
	if d.versiones("opaco-1") != 1 || len(d.nombres()) != 1 {
		t.Error("se ha guardado algo en Drive")
	}
}

func encimaDice(w fyne.Window, rotulo string) (hay bool) {
	todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if b, ok := o.(*ui.Boton); ok && b.Texto == rotulo {
			hay = true
		}
	})
	return hay
}

func TestLoQueNoEntroSeDiceTodo(t *testing.T) {
	tr := traductorES(t)
	got := loQueNoEntro(motor.InformeDeDatos{
		Omitidos: []motor.DocumentoOmitido{{Nombre: "a.pdf", Motivo: "pdf_password_required"}, {Nombre: "b.pdf", Motivo: "otro"}},
		Rechazados: []motor.DatoRechazado{
			{Campo: "nif", Filas: "2-3", Motivo: motor.NoCumpleFormato, Aviso: "NIF mal escrito"},
			{Campo: "fecha", Filas: "2", Motivo: motor.NoCumpleFormato},
			{Campo: "cp", Filas: "5", Motivo: motor.NoCabe},
		},
		Mas: 7,
	}, tr)
	quiero := []string{
		"a.pdf: Este documento está protegido", "b.pdf: " + tr("pdf.error.unreadable", nil),
		"Filas 2-3 · nif: NIF mal escrito", "Filas 2 · fecha: No tiene el formato que pide el formulario.",
		"Filas 5 · cp: Tiene más letras de las que admite.", "Avisos que no se muestran: 7.",
	}
	if !slices.Equal(got, quiero) {
		t.Errorf("dice %q", got)
	}
}

// Un código se marca como cualquier campo; se dibuja, no se escribe en él y se rehace con lo
// que cambia en los demás.
func TestUnCampoDeCodigoDeBarras(t *testing.T) {
	p, _, caja, listo := conHerramientaDeCampos(t)
	p.tipoCampo = "codigo"
	p.marcarCampo(0, Rect{400, 60, 500, 160})
	contestar(t, p, "ficha")
	contestar(t, p, " ")
	p.crearCampos()
	esperarQue(t, listo, "la copia con el código", func() bool { return p.Copia != "" })
	p, _, _, listo = abrirConMotor(t, caja.copia)
	elegir(p, CampoNuevo)
	x := campoLeido(t, p, "ficha")
	if x.Tipo != "texto" || !x.SoloLectura || x.Codigo.Clase != "qr" || x.Codigo.Nivel != 1 || len(x.Codigo.Campos) == 0 {
		t.Fatalf("queda %+v con %+v", x, x.Codigo)
	}
	if slices.ContainsFunc(p.Contenido.Campos, func(y Campo) bool {
		return (y.Tipo == "firma" || y.Tipo == "boton") && slices.Contains(x.Codigo.Campos, y.Nombre)
	}) {
		t.Error("lleva una firma o un botón")
	}

	d := dialogoDe(t, p, "ficha")
	if tieneCampo(d, "Valor por defecto") || casillaDe(d, "Solo lectura") != nil {
		t.Error("de un código se ofrece lo de un texto")
	}
	if !d.leer() || len(d.antes.loCambiado(d.ahora)) != 0 {
		t.Errorf("sin tocar nada se manda %v", d.antes.loCambiado(d.ahora))
	}
	elegirEn(t, d, "Tipo", "PDF417")
	elegirEn(t, d, "Corrección de errores", "2")
	elegirEn(t, d, "Contenido", "Un texto fijo")
	d.textoCodigo.PonerTexto("Ref. 7")
	quiero := motor.CodigoDeCampo{Clase: "pdf417", Nivel: 2, Texto: "Ref. 7"}
	if got := loQueSeManda(t, d)["codigo"]; !reflect.DeepEqual(got, quiero) {
		t.Errorf("se manda %+v", got)
	}
	// Vuelto a los campos, los que llevaba; y sin ninguno no hay nada que aplicar.
	elegirEn(t, d, "Contenido", "Los datos de otros campos")
	if c := d.codigo(); !slices.Equal(c.Campos, x.Codigo.Campos) || c.Texto != "" {
		t.Errorf("vuelve a %+v", c)
	}
	c := d.codigo()
	c.Campos = []string{}
	d.ahora["codigo"] = c
	d.a.rehacer()
	if !d.a.botonAplicar.Inerte {
		t.Error("se deja aplicar un código de ningún campo")
	}

	// Al rellenar, el de ahora se vela hasta que se guarda.
	elegir(p, Mano)
	velado := func() bool {
		z := zona(t, p, "ficha", 0)
		r, ok := test.WidgetRenderer(z).(*campoHojaRenderer)
		_, _, _, a := r.marco.FillColor.RGBA()
		return ok && a > 0xc000
	}
	if velado() {
		t.Error("se vela sin tocar nada")
	}
	dato := campoLeido(t, p, x.Codigo.Campos[0])
	r := p.panel.respuestas()
	r.poner(dato, "Otro valor")
	r.dejar()
	esperarQue(t, listo, "el código viejo velado", velado)
}
