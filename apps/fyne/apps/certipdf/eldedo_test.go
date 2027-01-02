package certipdf

import (
	"fmt"
	"os"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Con el dedo, todo campo, lista y botón mide al menos 44 px de alto, como con el
// `data-suelo-tactil` de la web: en la cinta, en los paneles y en los diálogos. Los que se
// ven dentro de la hoja miden lo que su campo, y esos no salen aquí.
func TestTodoSeAciertaConElDedo(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	datos, err := os.ReadFile("testdata/paginas-variadas.pdf")
	if err != nil {
		t.Fatal(err)
	}
	p, _, w := abrirDeVerdad(t, datos)
	w.Resize(fyne.NewSize(390, 844))
	mirar := func(donde string, raiz fyne.CanvasObject) (cuantos int) {
		todos(raiz, func(o fyne.CanvasObject) {
			var nombre string
			switch x := o.(type) {
			case *ui.Entrada:
				nombre = x.Rotulo + x.Texto()
			case *ui.Selector:
				nombre = fmt.Sprint(x.Rotulo, x.Opciones)
			case *Accion:
				nombre = x.Texto
			case *ui.BotonIcono:
				nombre = x.Rotulo
			default:
				return
			}
			if !o.Visible() {
				return
			}
			cuantos++
			if alto := o.MinSize().Height; alto < ui.SueloTactilBarra {
				t.Errorf("%s: %T %q mide %.0f", donde, o, nombre, alto)
			}
		})
		return cuantos
	}
	enLaCinta := 0
	for k := PestInicio; k <= PestVer; k++ {
		p.barra.Elegir(k)
		p.Recomponer()
		enLaCinta += mirar(fmt.Sprint("la pestaña ", k), p.Objeto())
	}
	enDialogos := 0
	for d := DialogoOrganizar; d <= DialogoCopiaDeImprenta; d++ {
		p.abrirDialogo(d)
		if p.dialogo == nil {
			continue
		}
		enDialogos += mirar(fmt.Sprint("el diálogo ", d), w.Canvas().Overlays().Top())
		p.dialogo.cerrar()
	}
	if enLaCinta < 60 || enDialogos < 100 {
		t.Errorf("se han mirado %d y %d", enLaCinta, enDialogos)
	}

	p, _ = pantallaConPanel(t, PanelPaginas)
	enPaneles := 0
	for _, a := range []PanelActivo{PanelIndice, PanelComentarios, PanelCampos, PanelFirmas, PanelBuscar} {
		p.panel.Abrir(a)
		enPaneles += mirar(fmt.Sprint("el panel ", a), p.Objeto())
	}
	if enPaneles < 50 {
		t.Errorf("en los paneles se han mirado %d", enPaneles)
	}
	if mirar("la contraseña", nuevoFormularioClave(p.t, "", func(string) {})) == 0 ||
		mirar("una franja", ui.NuevoSelectorDeFranja("", []string{"1×"}, 0, nil)) == 0 ||
		mirar("el certificado", nuevoPideCertificado().clave) == 0 ||
		mirar("la escala", p.barra.campoDeEscala()) == 0 {
		t.Error("no se ha mirado alguno")
	}
}
