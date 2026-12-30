// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

// paridad-web: apps/frontend/packages/ui/src/components/Button.tsx

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Variante son las variantes de Button.tsx. El valor cero es la principal, como allí.
type Variante uint8

// Las cuatro variantes.
const (
	Primario Variante = iota
	Secundario
	Fantasma
	Peligro
)

// Talla son los tamaños de Button.tsx. El valor cero es `md`, como allí.
type Talla uint8

// Las cuatro tallas de Button.tsx —`xs` es la del cromo denso del editor— y una quinta
// que NO es de Button.tsx: TallaTexto es el `<button>` de texto que la web escribe a
// mano en los paneles de Calcus (`text-2xs inline-flex h-5 items-center gap-0.5
// rounded-sm px-1`, el «+ Añadir» de las restricciones del Solver en Datos.tsx). Con
// Fantasma y Atenuado lleva sus colores (`text-text-muted hover:bg-bg-subtle
// hover:text-text`). Como no es `Button`, su rótulo es de peso normal, su radio `sm` y
// no tiene el suelo táctil de 44 px.
const (
	TallaMD Talla = iota
	TallaXS
	TallaSM
	TallaLG
	TallaTexto
)

// medida es una fila de `sizes` en Button.tsx, en pasos de la escala de Tailwind
// (`h-9 gap-2 px-4 text-base`), ya convertidos a píxeles enteros.
type medida struct {
	alto, margen float32
	texto        tema.Escalon
	// deTexto es la talla que no es de Button.tsx: rótulo normal, `rounded-sm` y sin
	// suelo táctil (ver TallaTexto).
	deTexto bool
}

var medidas = [...]medida{
	// h-9 px-4 text-base
	TallaMD: {alto: tema.Espacio(9), margen: tema.Espacio(4), texto: tema.TextoBase},
	// h-6 px-2 text-xs, con el `min-h-[24px]` que la hoja le pone encima
	TallaXS: {alto: max(tema.Espacio(6), 24), margen: tema.Espacio(2), texto: tema.TextoXS},
	// h-8 px-3 text-sm
	TallaSM: {alto: tema.Espacio(8), margen: tema.Espacio(3), texto: tema.TextoSM},
	// h-11 px-5 text-md
	TallaLG: {alto: tema.Espacio(11), margen: tema.Espacio(5), texto: tema.TextoMD},
	// h-5 px-1 text-2xs
	TallaTexto: {alto: tema.Espacio(5), margen: tema.Espacio(1), texto: tema.Texto2XS, deTexto: true},
}

// pesoRotulo es PesoRotulo, salvo en la talla de texto, que no es `Button`.
func pesoRotulo(t Talla) Peso {
	if medidas[t].deTexto {
		return Normal
	}
	return PesoRotulo
}

// radioTalla es el `rounded-control` de Button.tsx —4 px—,
// o el `rounded-sm` de la talla de texto, que también mide 4 px.
func radioTalla(t Talla) float32 {
	if medidas[t].deTexto {
		return tema.RadioSM
	}
	return tema.Forma("radius-control")
}

// PesoRotulo es el `font-semibold` del rótulo de un botón. Está fuera de `medidas`
// porque es el mismo en las cuatro tallas.
const PesoRotulo = SemiNegrita

// TamGlifoBoton es el `size` por defecto de `<Icon>` en la web (Icon.tsx, `size = 20`),
// que es lo que mide el glifo de `leadingIcon` cuando quien lo pone no dice otra cosa.
// Un `<Icon name="plus" size={16} />` se pide con `Boton.TamIcono`.
const TamGlifoBoton float32 = 20

// huecoIcono es el `gap-*` de la talla: `gap-1` en `xs` y `gap-2` en las otras tres.
// Va aquí y no en `medidas` porque solo cuenta cuando hay icono, y porque en la web
// también vive en la TALLA y no en la base (el comentario de `sizes` en Button.tsx
// explica por qué: dos `gap-*` en el mismo elemento se resuelven por el orden de la
// hoja generada, no por el de la cadena de clases).
var huecoIcono = [...]float32{
	TallaMD:    tema.Espacio(2),
	TallaXS:    tema.Espacio(1),
	TallaSM:    tema.Espacio(2),
	TallaLG:    tema.Espacio(2),
	TallaTexto: tema.Espacio(0.5),
}

// ladoSoloIcono es `iconSizes` de Button.tsx: el botón se vuelve CUADRADO y pierde su
// relleno horizontal (`h-9 w-9 p-0`). El `min-w-[24px]` de `xs` es el gemelo del
// `min-h-[24px]` que ya lleva `medidas`: un botón alto y estrecho se sigue fallando
// con el dedo, porque el dedo yerra en los dos ejes.
func ladoSoloIcono(t Talla) float32 {
	if t == TallaXS {
		return max(tema.Espacio(6), 24)
	}
	return medidas[t].alto
}

// MedidaBoton es lo que va a ocupar un botón: el rótulo más su margen horizontal, por
// el alto de la talla.
//
// Es pública y es la ÚNICA cuenta: el `MinSize()` del renderer la llama, y el guardián
// compara contra ella y contra los píxeles que salen pintados.
//
// `ancho` fija el ancho (el `fullWidth` de la web); con 0, el que pida el rótulo.
func MedidaBoton(texto string, t Talla, ancho float32) fyne.Size {
	m := medidas[t]
	if ancho <= 0 {
		ancho = Medir(texto, m.texto, pesoRotulo(t)).Width + 2*m.margen
	}
	return fyne.NewSize(ancho, sueloTactilDe(t, m.alto))
}

// sueloTactilDe es SueloTactil para una talla: la de texto no lo lleva.
func sueloTactilDe(t Talla, v float32) float32 {
	if medidas[t].deTexto {
		return v
	}
	return SueloTactil(v)
}

// SueloTactil es el `pointer-coarse:min-h-[max(44px,2.75rem)]` que Button.tsx pone en las
// CUATRO tallas: con el dedo, un botón no baja de 44 px (de alto, y de ancho si es de
// solo icono), porque un blanco de 28 no se acierta con el pulgar. En un teléfono el
// botón de menú de la barra móvil de Notepads mide 44×44 en la web y aquí medía 28×28.
//
// Es pública porque la cinta de la ofimática (`editor`) lo necesita igual: el
// `data-suelo-tactil` del editor web sube a 44 todo lo que hay en ella.
func SueloTactil(v float32) float32 {
	if EsTactil() {
		return max(v, SueloTactilBarra)
	}
	return v
}

func sueloTactil(v float32) float32 { return SueloTactil(v) }

// ColocarDiana pone `o` en la caja `pos`×`tam` y, con el dedo, le da una diana de al
// menos 44 por lado que crece lo mismo hacia fuera por los cuatro: lo pintado —un glifo
// centrado— no se mueve ni lo de alrededor cede sitio. Es el `pointer-coarse:after:-inset-*`
// de la web, para lo que va tan justo que no puede ensancharse (el aspa de una ficha).
//
// Dos dianas vecinas no deben pisarse: si sus centros están a menos de 44, lo que toca es
// separarlas, que es ensanchar la pieza con [SueloTactil].
func ColocarDiana(o fyne.CanvasObject, pos fyne.Position, tam fyne.Size) {
	d := fyne.NewSize(SueloTactil(tam.Width), SueloTactil(tam.Height))
	o.Move(pos.SubtractXY((d.Width-tam.Width)/2, (d.Height-tam.Height)/2))
	o.Resize(d)
}

// MedidaBotonCon es MedidaBoton contando los glifos: el `leadingIcon`/`trailingIcon` y
// el `iconOnly` de Button.tsx.
//
//   - Con `soloIcono` el botón es CUADRADO y pierde el relleno horizontal
//     (`iconSizes`: `h-9 w-9 p-0`). El rótulo no se pinta; sigue siendo el nombre
//     accesible, que es lo que la web pone en `aria-label`.
//   - Con glifos y rótulo, cada uno suma su lado más el `gap` de la talla.
//
// `tamIcono` a 0 vale el `size = 20` por defecto de Icon.tsx.
func MedidaBotonCon(texto string, t Talla, ancho float32, glifos int, soloIcono bool, tamIcono float32) fyne.Size {
	if tamIcono <= 0 {
		tamIcono = TamGlifoBoton
	}
	if soloIcono {
		lado := sueloTactilDe(t, ladoSoloIcono(t))
		if ancho > 0 {
			return fyne.NewSize(ancho, lado)
		}
		return fyne.NewSize(lado, lado)
	}
	if ancho > 0 || glifos == 0 {
		return MedidaBoton(texto, t, ancho)
	}
	m := medidas[t]
	contenido := bloqueBoton(Medir(texto, m.texto, pesoRotulo(t)).Width, glifos, tamIcono, huecoIcono[t])
	return fyne.NewSize(contenido+2*m.margen, sueloTactilDe(t, m.alto))
}

// bloqueBoton es lo que ocupan juntos los glifos y el rótulo con el `gap` de la talla
// ENTRE ellos. Un `gap` separa hijos, así que sin rótulo hay uno menos: es el botón
// con el texto en `max-md:sr-only` de la cabecera del lector de Sytue Mail, que en el
// móvil mide 37 (`px-3`, glifo de 16) y no 44. `sr-only` saca el rótulo del flujo con
// `position: absolute`, y el `gap` deja de contarlo.
func bloqueBoton(texto float32, glifos int, lado, hueco float32) float32 {
	piezas := glifos
	if texto > 0 {
		piezas++
	}
	if piezas == 0 {
		return 0
	}
	return texto + float32(glifos)*lado + float32(piezas-1)*hueco
}

// Boton es el botón de la suite.
//
// Es el widget de referencia del paquete: si hay que construir otro, este es el que se
// copia (la forma, no el contenido). Ver el comentario de ui.go.
type Boton struct {
	widget.BaseWidget
	Texto    string
	Variante Variante
	Talla    Talla
	// Ancho fija el ancho del botón (`fullWidth`). Con 0, el que pida el rótulo.
	Ancho float32
	// AlInicio es `justify-start`: el glifo y el rótulo arrancan en el relleno de la
	// izquierda en vez de ir centrados. Solo se nota cuando el botón es más ancho que
	// lo que lleva —un `w-full` en una columna que se lee como lista, como las
	// carpetas de una cuenta externa en Mail—.
	AlInicio bool
	// Icono es el `leadingIcon`: el glifo que va ANTES del rótulo. `iconos.Ninguno`,
	// no hay.
	Icono iconos.Icono
	// IconoDetras es el `trailingIcon`, después del rótulo.
	IconoDetras iconos.Icono
	// Glifo sustituye a Icono cuando el dibujo NO es del catálogo compartido: los
	// ~22 glifos propios de cada app, que en la web tampoco están en `Icon.tsx`
	// (la estrella de Contacts, los ocho del triaje de Mail). Se arma con
	// `iconos.TrazoDeRuta` y gana a `Icono` si los dos están puestos.
	//
	// Es un puntero a un dibujo YA CONSTRUIDO y no una ruta porque el color del
	// glifo puede no ser el del rótulo —la estrella de un destacado va en
	// `warning-text` sobre un botón secundario—, y quien lo construye es quien lo
	// sabe. Por eso el botón no lo tiñe: lo pinta tal y como se lo dan, salvo en el
	// primario y el de peligro, donde va en la tinta del rótulo.
	Glifo *iconos.Dibujo
	// SoloIcono es `iconOnly`: la GEOMETRÍA cuadrada (`h-9 w-9 p-0`), no «hay un
	// icono». Es lo mismo que dice su tipo en la web: el rótulo deja de pintarse y
	// pasa a ser solo el nombre accesible.
	SoloIcono bool
	// TamIcono es el `size` del glifo. Con 0, el 20 por defecto de Icon.tsx.
	TamIcono float32
	// MargenIcono es el `mr-1` que una app pone en el glifo de delante, que se SUMA al
	// `gap` de la talla. Solo cuenta con rótulo.
	MargenIcono float32
	// Hueco es el `gap-*` entre glifo y rótulo cuando NO es el de la talla. Con 0, el
	// de la talla. Lo piden los disparadores de menú que la web escribe a mano en vez
	// de usar `Button` —«Nuevo ▾» de Drive es `gap-1.5`—, que miden 1,75 menos.
	Hueco float32
	// Inerte es `disabled`: no responde y se pinta al 50 % de opacidad.
	Inerte bool
	// Cargando es `loading`: la rueda RELEVA al glifo de delante, el botón sale de la
	// interacción y se queda al 75 %. Cargando NO es lo mismo que Inerte, y por eso se
	// atenúa menos: lo dice el propio Button.tsx («cargando ≠ deshabilitado»).
	Cargando bool
	// Atenuado es el fantasma con `text-text-muted hover:text-text` encima (ACTION_BTN de
	// RevisionPanel.tsx, TEXT_BTN de CommentsPanel.tsx): en reposo, rótulo y glifo en
	// `text-muted`; con el puntero o apretado, en `text`. Solo cuenta en Fantasma. Como en
	// la web el glifo es `currentColor`, aquí también se tiñe un `Glifo` puesto a mano.
	Atenuado bool
	// Destructivo es el fantasma de PELIGRO (el `variant="danger-ghost"` de Button.tsx,
	// `text-danger-text hover:bg-danger-bg`): rótulo y glifo en `danger-text`, sin caja en
	// reposo y con el velo de peligro con el puntero o apretado. Solo cuenta en Fantasma.
	// Es la acción destructiva que no debe ser lo primero que se ve —«Eliminar» en la hoja
	// rápida de un evento—: el relleno rojo de Peligro se queda para la confirmación.
	Destructivo bool
	// Grupo es la opacidad del contenedor que lo envuelve (ver Grupo). Cero, ninguna.
	Grupo Grupo
	// Sobre es el token de lo que hay DETRÁS del botón, que es contra lo que se compone
	// al apagarse (`disabled:opacity-50`, ver atenuar). Vacío es `surface`; en la hoja va
	// `FondoHoja` y en el pie y el cuerpo de un diálogo lo pone el propio Dialogo.
	Sobre string
	// Rotulo es el `aria-label`: el nombre accesible. Como en el navegador, MANDA sobre
	// el texto escrito («Copiar» se anuncia «Copiar la dirección para Slack»); vacío, se
	// anuncia el texto. Con `SoloIcono` y un `Texto` vacío es lo único que llega al lector
	// de pantalla.
	Rotulo string
	// SobreCromo es el botón principal que va SOBRE EL CARRIL (el menú lateral) y el
	// fantasma que va sobre una banda de cabecera. Lo marca el contenedor, no la app: ver
	// `colores`.
	SobreCromo bool
	// TokenAro es el color del anillo de foco, como en `BotonIcono`. Vacío es
	// `focus-ring`; sobre el carril va `sidebar-focus` —en la web, la cabecera de
	// Sidebar.tsx o `.sytue-focus-ring-chrome` en el botón—, porque el color de foco del tema
	// no se ve sobre el carril. La cabecera lo pone sola (`Lateral.ConCabecera`).
	TokenAro string
	AlPulsar func()
	// AlMover recibe −1 o +1 con las flechas y 0 o el último con Inicio y Fin. Lo pone
	// la BARRA que contiene al botón; suelto, las flechas no son suyas. Es el mismo
	// contrato que `Pestana.AlMover`, que ya lo usaba para el patrón `tablist`.
	AlMover func(delta int, extremo bool)
	// AlEscapar es Escape con el foco dentro de la barra. Sin él, Escape no es suyo.
	AlEscapar func()
	// SubeTeclas deja que las teclas y letras que el botón no usa lleguen a la ventana, como
	// en Eleccion. Ver [DejarSubirTeclas].
	SubeTeclas bool
	// AlEnfocar se llama al ganar el foco. Lo pone quien lo contiene cuando tiene que
	// enseñarlo —la TiraDeslizable lo desplaza a la vista, como hace el navegador al
	// enfocar un botón que se sale de un `overflow-x-auto`—.
	AlEnfocar   func()
	mostrarFoco func()

	// Ayuda es el `title` de la web: la pista que sale al pasar el puntero o al enfocarlo,
	// para lo que el rótulo no dice, como su atajo. Vacía, ninguna; la que lo envuelva con
	// [NuevaPista] manda sobre ella.
	Ayuda string

	encima, pulsado, enfocado bool
	pista                     *Pista // la ayuda que lo envuelve, para abrirla con el teclado
	propia                    *Pista // la de Ayuda, en una caja de lado cero dentro del botón
	// fueraDelRecorrido aparta el botón del TABULADOR sin deshabilitarlo: es el
	// `tabindex="-1"` del «roving tabindex». Ver EnElRecorrido.
	fueraDelRecorrido bool
	// sinAro es el foco SIN `:focus-visible`: se lo dio el código tras un clic (el aspa
	// de un diálogo abierto con el ratón). La primera tecla lo enciende.
	sinAro bool
}

// enfocarSinAro le da el foco sin encender el anillo, que es lo que hace el navegador
// con un `.focus()` cuando la última interacción fue con el puntero.
func (b *Boton) enfocarSinAro(c fyne.Canvas) {
	b.sinAro = true
	enfocar(c, b)
	if c.Focused() != fyne.Focusable(b) {
		b.sinAro = false
	}
}

func (b *Boton) tokenAro() string {
	if b.TokenAro == "" {
		return "focus-ring"
	}
	return b.TokenAro
}

// aroVisible es `:focus-visible`.
func (b *Boton) aroVisible() bool { return b.enfocado && !b.sinAro }

// teclear enciende el anillo que un foco por código dejó apagado: en cuanto se usa el
// teclado, el navegador pasa a pintarlo.
func (b *Boton) teclear() {
	if b.sinAro {
		b.sinAro = false
		b.ayudar()
		b.pista.alFoco(true)
		b.Refresh()
	}
}

var (
	_ fyne.Widget       = (*Boton)(nil)
	_ fyne.Tappable     = (*Boton)(nil)
	_ fyne.Focusable    = (*Boton)(nil)
	_ fyne.Accessible   = (*Boton)(nil)
	_ fyne.Disableable  = (*Boton)(nil)
	_ desktop.Hoverable = (*Boton)(nil)
)

// Enable, Disable y Disabled son `fyne.Disableable`, y el botón lo implementa por DOS
// motivos, los dos del recorrido del tabulador:
//
//  1. Un botón `disabled` no es parada de tabulación en el navegador, y hasta ahora
//     aquí sí lo era: se podía tabular hasta un botón inerte y quedarse ahí.
//  2. Es el ÚNICO gancho que Fyne da para apartar algo del recorrido. El gestor de foco
//     salta los objetos con `Disabled()` cierto al tabular y al pedir el foco por
//     programa (`internal/app/focus_manager.go`, líneas 48 y 114), y eso es exactamente
//     el «roving tabindex» que necesita una barra de herramientas.
//
// Con `fyne.Tabbable` NO se puede: `capturesTab` no le pasa el modificador a
// `TypedKey`, así que dentro de la barra Shift+Tab llegaría igual que Tab y saldría
// hacia delante.
func (b *Boton) Enable() { b.Inerte = false; b.Refresh() }

// Disable apaga el botón.
func (b *Boton) Disable() { b.Inerte = true; b.Refresh() }

// Disabled es si el botón está fuera del recorrido del tabulador, por inerte o por
// apartado.
func (b *Boton) Disabled() bool { return b.inerte() || b.fueraDelRecorrido }

// EnElRecorrido pone o quita el botón del recorrido del tabulador SIN tocar su aspecto
// ni su comportamiento: apartado se sigue pulsando y se sigue enfocando con las
// flechas de su barra. Lo llama la barra; suelto, un botón siempre está dentro.
func (b *Boton) EnElRecorrido(si bool) { b.fueraDelRecorrido = !si }

// NuevoBoton crea un botón principal de talla md.
func NuevoBoton(texto string, alPulsar func()) *Boton {
	b := &Boton{Texto: texto, AlPulsar: alPulsar}
	b.ExtendBaseWidget(b)
	return b
}

// Con devuelve el mismo botón con otra variante y otra talla. Es azúcar para que una
// pantalla se lea como el JSX del que sale.
func (b *Boton) Con(v Variante, t Talla) *Boton {
	b.Variante, b.Talla = v, t
	return b
}

// colores devuelve relleno, texto y borde de la variante según el estado del puntero.
// Los tokens son los de Button.tsx, uno a uno.
func (b *Boton) colores(v tema.Variante) (relleno, texto, borde color.NRGBA) {
	if b.inerte() { // `disabled:` congela el estado de reposo antes de bajar la opacidad
		b.encima, b.pulsado = false, false
	}
	switch b.Variante {
	case Secundario:
		// CONTORNO (Button.tsx: `bg-surface text-text border border-border-strong
		// hover:bg-bg-subtle active:bg-border`). Fue el relleno primario con borde desde
		// los tres temas del 2026-10-04, y la auditoría del 2026-11-24 lo vio en todas
		// partes: dos o tres botones del mismo verde azulado juntos (Cancelar/Guardar
		// del contacto, Duplicar/Editar del evento, Ordenar/Nuevo/Subir de Drive), y la
		// acción principal dejaba de distinguirse de las demás.
		//
		// Ni en el carril cambia: la web reasigna `--color-primary` bajo `bg-sidebar`,
		// pero no `--color-surface` ni `--color-text`, así que el contorno es el mismo
		// dentro y fuera del menú. Contraste: `text` sobre `surface` pasa de 13:1 en los
		// dos temas, y `border-strong` es el contorno de control (≥3:1, WCAG 1.4.11).
		// El borde va sobre el propio relleno, como lo pinta CSS.
		relleno = b.elige(v, "surface", "bg-subtle", "border")
		return relleno, tema.Color("text", v), tokens.SobreSRGB(tokens.Crudo("border-strong", v), relleno)
	case Fantasma:
		return b.coloresFantasma(v)
	case Peligro:
		// Blanco (`text-white` en Button.tsx) y no `on-primary`: aquel es el rótulo del
		// relleno primario y en oscuro es casi negro; sobre el rojo daría 3,7:1.
		return b.elige(v, "danger", "danger-hover", "danger-active"), tema.Color("neutral-0", v), color.NRGBA{}
	case Primario:
	}
	// SOBRE EL CARRIL, EL BOTÓN PRINCIPAL ES BLANCO con el rótulo del color del carril:
	// uno del color del carril no se distinguiría del fondo. En oscuro vuelve al primario del tema,
	// que ya contrasta con el carril oscuro. Son los `--sytue-sidebar-primary*` que la
	// web reasigna a `--color-primary` para todo lo que cuelga de `bg-sidebar`
	// (appearance.css). Lo pone el MENÚ y no cada app (`ui.Lateral` lo marca en su
	// cabecera y en los principales de su cuerpo): seis apps repitiendo la variante es
	// como se pierde en la séptima.
	if b.SobreCromo {
		return b.elige(v, "sidebar-primary", "sidebar-primary-hover", "sidebar-primary-active"),
			tema.Color("sidebar-on-primary", v), color.NRGBA{}
	}
	// La acción principal sigue los tokens compartidos de la hoja canónica.
	return b.elige(v, "primary", "primary-hover", "primary-active"), tema.Color("on-primary", v), color.NRGBA{}
}

// elige es el token del estado del puntero: pulsado, encima o en reposo.
func (b *Boton) elige(v tema.Variante, reposo, encima, activo string) color.NRGBA {
	switch {
	case b.pulsado:
		return tema.Color(activo, v)
	case b.encima:
		return tema.Color(encima, v)
	}
	return tema.Color(reposo, v)
}

// coloresFantasma son los de la variante fantasma: sin borde ni relleno en reposo, y
// el velo y el rótulo según el puntero y si va sobre la tinta, atenuado o destructivo.
func (b *Boton) coloresFantasma(v tema.Variante) (relleno, texto, borde color.NRGBA) {
	relleno = color.NRGBA{}
	// SOBRE LA TINTA, EL FANTASMA CAMBIA DE VELOS. Es el aspa de un diálogo:
	// `Modal.tsx` le pone `style={{color: header-fg}}` y `hover:bg-chrome-hover
	// active:bg-chrome-active` ENCIMA del `variant="ghost"`, porque el `text-text`
	// y el `hover:bg-bg-subtle` de la variante son los de una superficie clara y
	// sobre la banda de tinta dejan el glifo a 1,1:1.
	if b.SobreCromo {
		if b.encima || b.pulsado {
			relleno = b.elige(v, "chrome-hover", "chrome-hover", "chrome-active")
		}
		return relleno, tema.Color("header-fg", v), color.NRGBA{}
	}
	tinta := "primary-text"
	if b.encima || b.pulsado {
		relleno = b.elige(v, "selected", "selected", "selected-active")
	}
	if b.Atenuado {
		if b.encima || b.pulsado {
			relleno = b.elige(v, "bg-subtle", "bg-subtle", "border")
		}
		tinta = "text-muted"
		if b.encima || b.pulsado {
			tinta = "text"
		}
	}
	if b.Destructivo {
		if b.encima || b.pulsado {
			relleno = b.elige(v, "danger-bg", "danger-bg", "danger-bg-active")
		}
		tinta = "danger-text"
	}
	return relleno, tema.Color(tinta, v), color.NRGBA{}
}

// inerte junta `disabled` y `loading`: los dos sacan al botón de la interacción (el
// `const inerte = disabled || loading` de Button.tsx).
func (b *Boton) inerte() bool { return b.Inerte || b.Cargando }

// opacidad es la del grupo entero: `disabled:opacity-50` y, cargando,
// `cursor-wait opacity-75`.
func (b *Boton) opacidad() float32 {
	switch {
	case b.Inerte:
		return 0.5
	case b.Cargando:
		return 0.75
	}
	return 1
}

// ConIcono devuelve el mismo botón con su `leadingIcon`, como hace Con con la variante
// y la talla: azúcar para que la pantalla se lea como el JSX del que sale.
func (b *Boton) ConIcono(i iconos.Icono, tam float32) *Boton {
	b.Icono, b.TamIcono = i, tam
	return b
}

// tamIcono es el lado del glifo con el 20 por defecto de Icon.tsx ya resuelto.
func (b *Boton) tamIcono() float32 {
	if b.TamIcono <= 0 {
		return TamGlifoBoton
	}
	return b.TamIcono
}

// LadoRuedaBoton es el `<Spinner size>` de Button.tsx cuando carga: 20 en `lg`, 12 en
// `xs` y 16 en las demás, lleve el botón icono o no. Medido en el panel de Sytue AI del
// ERP (2026-09-24): «Crear tablero» mide 101,48 en reposo y 124,48 cargando (16 de rueda
// y el `gap-2`); con el glifo por defecto de 20 salía 128,53.
func LadoRuedaBoton(t Talla) float32 {
	switch t {
	case TallaLG:
		return 20
	case TallaXS:
		return 12
	case TallaMD, TallaSM, TallaTexto:
	}
	return 16
}

// delante son los glifos que se pintan y su lado: cargando, solo la rueda —el `!loading
// && trailingIcon` de la web quita también el de detrás— con el lado de su talla.
func (b *Boton) delante() (glifos int, lado float32) {
	if b.Cargando {
		return 1, LadoRuedaBoton(b.Talla)
	}
	return b.glifos(), b.tamIcono()
}

// glifos son los iconos que este botón pinta a los lados del rótulo.
func (b *Boton) glifos() int {
	n := 0
	if b.Cargando || b.Glifo != nil || b.Icono != iconos.Ninguno {
		n++
	}
	if b.IconoDetras != iconos.Ninguno {
		n++
	}
	return n
}

// CreateRenderer construye la geometría. Solo primitivas: dos rectángulos, un texto y,
// si los hay, los glifos —que son `canvas.Raster`, no imágenes escaladas (ver el
// comentario de `iconos/pintar.go`).
func (b *Boton) CreateRenderer() fyne.WidgetRenderer {
	r := &botonRenderer{b: b}
	r.montar(tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	return r
}

// piezasBoton es lo que decide de qué piezas está hecho el botón, y sitioBoton lo que las
// mueve sin cambiarle la caja. Fyne solo llama a Layout si cambia el tamaño: lo que se toca
// en un botón ya montado —el icono, la variante, «Guardar» que pasa a «Guardado»— lo ve
// Refresh comparando con lo de la última vez.
type piezasBoton struct {
	variante              Variante
	talla                 Talla
	icono                 iconos.Icono
	glifo                 *iconos.Dibujo
	detras, solo          bool
	tam                   float32
	atenuado, destructivo bool
	ayuda                 *Pista
}

type sitioBoton struct {
	texto              string
	cargando, alInicio bool
	hueco, margen      float32
}

func (b *Boton) piezas() piezasBoton {
	return piezasBoton{
		b.Variante, b.Talla, b.Icono, b.Glifo, b.IconoDetras != iconos.Ninguno, b.SoloIcono, b.TamIcono,
		b.Atenuado, b.Destructivo, b.propia,
	}
}

func (b *Boton) sitio() sitioBoton {
	return sitioBoton{b.Texto, b.Cargando, b.AlInicio, b.Hueco, b.MargenIcono}
}

type botonRenderer struct {
	b               *Boton
	aro             *Aro
	caja            *Caja
	texto           *canvas.Text
	delante, detras *iconos.Dibujo
	// iconoDetras es el dibujo que pinta `detras`, para saber si `IconoDetras` ha cambiado.
	iconoDetras iconos.Icono
	// tenirDelante es falso cuando el glifo lo trae la app con su propio color: un
	// `Glifo` puesto a mano no se repinta con la tinta del rótulo.
	tenirDelante bool
	// rueda se monta la primera vez que el botón carga, y ya no se tira: ver
	// `montarRueda`.
	rueda *Rueda
	// piezas y sitio son con lo que se montó y se colocó: ver piezasBoton.
	piezas piezasBoton
	sitio  sitioBoton
	// ultimo es lo último que se colocó, para recolocar cuando aparece la rueda.
	ultimo  fyne.Size
	objetos []fyne.CanvasObject
}

// montar hace las piezas del botón con lo que lleva ahora.
func (r *botonRenderer) montar(v tema.Variante) {
	b := r.b
	r.piezas = b.piezas()
	relleno, colTexto, borde := b.colores(v)
	m := medidas[b.Talla]
	r.aro = NuevoAroCon(b.tokenAro(), radioTalla(b.Talla), ConHueco, v)
	r.caja = NuevaCaja(b.pintura(relleno, v), b.pintura(borde, v), radioTalla(b.Talla))
	r.texto = Texto(b.Texto, m.texto, pesoRotulo(b.Talla), b.pintura(colTexto, v))
	r.delante, r.detras = nil, nil
	if b.Variante == Fantasma {
		// El fantasma no tiene caja en reposo y su aro va abierto (punto 3 de `Aro`).
		r.aro.Abierto()
	}
	r.objetos = append(r.aro.Objetos(), r.caja.Objetos()...)
	tinta := b.pintura(colTexto, v)
	switch {
	case b.Glifo != nil:
		// Sobre el relleno del primario o del de peligro el glifo es `currentColor`
		// como el rótulo, y se apaga con él; en el secundario puede ir en su color.
		deColor := b.Variante == Primario || b.Variante == Peligro
		r.delante, r.tenirDelante = b.Glifo, b.Atenuado || b.Destructivo || deColor
		r.objetos = append(r.objetos, r.delante.Objeto())
	case b.Icono != iconos.Ninguno:
		r.delante, r.tenirDelante = iconos.TrazoConTinta(b.Icono, b.tamIcono(), tinta), true
		r.objetos = append(r.objetos, r.delante.Objeto())
	}
	// Sobre el relleno de un botón, el acento del glifo es su propia tinta, como en la
	// web. Se dice aquí y no se deja al color porque un botón inerte lleva la tinta
	// MEZCLADA con la superficie (`atenuar`), que ya no es reconocible como `on-primary`.
	//
	// El secundario ya no es de color: con `text-text` sobre la superficie, la web no le
	// pone el relleno del glifo en `currentColor` y conserva el acento, como el fantasma.
	sobreRelleno := b.Variante == Primario || b.Variante == Peligro
	if r.delante != nil && sobreRelleno {
		r.delante.AcentoTinta()
	}
	if r.rueda != nil {
		r.objetos = append(r.objetos, r.rueda) // ya ha cargado antes: no se tira
	}
	r.montarRueda(tinta)
	// Con `iconOnly` el rótulo no se pinta, pero el texto sigue en el árbol como
	// nombre accesible: quitarlo dejaría un botón que el lector anuncia «botón».
	if b.SoloIcono {
		r.texto.Hide()
	}
	r.objetos = append(r.objetos, r.texto)
	if b.IconoDetras != iconos.Ninguno {
		r.detras, r.iconoDetras = iconos.TrazoConTinta(b.IconoDetras, b.tamIcono(), tinta), b.IconoDetras
		if sobreRelleno {
			r.detras.AcentoTinta()
		}
		r.detras.Ver(!b.Cargando)
		r.objetos = append(r.objetos, r.detras.Objeto())
	}
	if b.propia != nil {
		r.objetos = append(r.objetos, b.propia)
	}
}

// atenuar es `disabled:opacity-50`, y devuelve un color OPACO ya mezclado con `fondo`,
// que es lo que hay DETRÁS del control. Lo de opaco no es un detalle: es lo que hace que
// la cuenta salga.
//
// # Por qué no basta con bajar el alfa a la mitad. Medido el 2026-09-21
//
// En la web la opacidad se aplica UNA VEZ sobre el grupo: el control se pinta entero y
// el resultado se compone al 50 % sobre lo que haya detrás. Bajando el alfa color a
// color, cada capa se compone por su cuenta, y donde se apilan dos translúcidas el
// efecto se multiplica en vez de sumarse.
//
// Pasaba en el INTERIOR de todo lo que lleva `Caja`, que son dos rectángulos: el de
// fuera ocupa la caja ENTERA y el relleno va encima. Con los dos al 50 %, el interior
// salía `0,75 × relleno + 0,25 × borde` en vez de relleno a secas. Medido sobre una
// entrada inerte, con el pintor de software a ×2:
//
//	franja del borde   pintado (193,200,203)   web (193,201,204)   error 0 / −1 / −1
//	interior           pintado (224,228,229)   web (255,255,255)   error −31 / −27 / −26
//
// O sea: la franja ya estaba bien —los tokens `border*` llegan aplanados de
// `apps/nucleo/tokens`, así que ahí no había dos translúcidas— y el fallo estaba en el
// relleno, con hasta 31 niveles de más. Tras el cambio los dos salen a 0.
//
// # Contra qué se mezcla: lo que hay detrás, que lo dice quien llama
//
// Hasta el 2026-12-14 se mezclaba siempre contra `surface`, y el residuo era
// `(1 − o) × (surface − fondo real)` donde lo de detrás era otra cosa. Medido en Chromium
// 158: un `Button` secundario apagado en la HOJA, en oscuro, rellena (25,30,32) y aquí
// salía (29,34,36); en el pie de un `Modal`, sobre `panel-surface`, (32,37,39) contra el
// mismo (29,34,36); y la tesela apagada del TPV, al 55 % sobre la caja `bg-subtle`,
// (233,238,247) en claro contra (242,246,255) mezclada con blanco. Por eso el fondo es
// un parámetro, como en `BordeSobre`: cada control lo toma de su campo `Sobre` (vacío,
// `surface`), el ítem de menú lo fija en `menu-surface`, y el diálogo (`panel-surface`,
// en el pie y en el cuerpo) y la barra de lote (`bg-subtle`) se lo ponen a sus controles
// con PonerSobre.
//
// Un color ya transparente se devuelve tal cual: mezclarlo daría el fondo opaco, y un
// botón fantasma inerte pasaría a tener fondo.
func atenuar(c color.NRGBA, inerte bool, fondo color.NRGBA) color.NRGBA {
	if !inerte {
		return c
	}
	return atenuarCon(c, 0.5, fondo)
}

// AtenuarSobre es la `opacity` de un elemento entero aplicada a uno de sus colores,
// compuesta sobre el token `fondo`, que es lo que hay detrás del elemento: lo que hace el
// navegador con un control `disabled` que no es un botón (la tesela de un producto sin
// precio en el TPV del ERP, al 55 % sobre la caja `bg-subtle` de `.erp-tpv-layout`).
func AtenuarSobre(c color.NRGBA, o float32, fondo string, v tema.Variante) color.NRGBA {
	return Tintas{V: v}.AtenuarSobre(c, o, fondo)
}

// atenuarCon es atenuar con la opacidad del grupo, que en un botón cargando es 0,75 y
// no 0,5. El alfa se TRUNCA, que es lo que hacía la división entera de la primera
// versión: con 0,5 un 255 da 127, no 128. Sobre un fondo translúcido (el traslúcido, o
// «lo que haya detrás») conserva el alfa combinado y lo compone el pintor.
func atenuarCon(c color.NRGBA, o float32, fondo color.NRGBA) color.NRGBA {
	if o >= 1 || c.A == 0 {
		return c
	}
	c.A = uint8(float32(c.A) * o)
	if fondo.A != 0xff {
		return tokens.SobreConAlfa(c, fondo)
	}
	return tokens.SobreSRGB(c, fondo)
}

// FondoDe es el color de lo que hay detrás de un control: el token `sobre` o, si quien
// lo monta no ha dicho nada, `surface`, que es donde va la mayoría (una tarjeta, un
// formulario, la cabecera de una vista).
func FondoDe(sobre string, v tema.Variante) color.NRGBA {
	return Tintas{V: v}.Fondo(sobre)
}

// PonerSobre dice a los controles de `o` —él mismo, o los de dentro si es un
// `*fyne.Container`, a cualquier profundidad— que lo que tienen detrás es el token
// `sobre`. Solo a los que no lo tienen dicho ya, y repinta los que cambia. No entra en
// otros widgets ni en una caja con relleno propio (DentroDeCaja, EnCaja): una tarjeta o
// un recuadro ponen su propio fondo, y lo que llevan dentro no es asunto del contenedor
// de fuera. Una caja hueca y un desplazamiento sí dejan ver lo de fuera, y en esos entra.
//
// Es para quien sabe sobre qué va una tira entera de controles: el pie y el cuerpo de un
// diálogo (`panel-surface`) o la barra de una lista apoyada en la hoja (`FondoHoja`).
func PonerSobre(o fyne.CanvasObject, sobre string) {
	poner := func(campo *string) bool {
		if *campo != "" {
			return false
		}
		*campo = sobre
		return true
	}
	var cambia bool
	switch c := o.(type) {
	case *fyne.Container:
		if e, ok := c.Layout.(*EnCaja); ok && e.conFondo() {
			return
		}
		for _, h := range c.Objects {
			PonerSobre(h, sobre)
		}
		return
	case *container.Scroll:
		// Un desplazamiento no pinta fondo: lo de dentro sigue sobre lo de fuera.
		if c.Content != nil {
			PonerSobre(c.Content, sobre)
		}
		return
	case *Boton:
		cambia = poner(&c.Sobre)
	case *BotonIcono:
		cambia = poner(&c.Sobre)
	case *Entrada:
		cambia = poner(&c.Sobre)
	case *Selector:
		cambia = poner(&c.Sobre)
	case *Eleccion:
		cambia = poner(&c.Sobre)
	case *Conmutador:
		cambia = poner(&c.Sobre)
	default:
		return
	}
	if cambia {
		o.Refresh()
	}
}

// Grupo es el `opacity-*` de un contenedor que envuelve al control —una tarjeta apagada
// al 80 % (`opacity-80`)—. Fyne no tiene opacidad de grupo, así que cada color del
// control se compone ya con ella sobre lo que hay detrás del grupo (`Fondo`, un token).
// En la portada del ERP, el borde del botón de un área apagada sale (153, 159, 161), que
// es `border-strong` al 80 % sobre `bg`; sobre `surface` saldría dos niveles más claro.
// El valor cero es «sin grupo».
type Grupo struct {
	Opacidad float32
	Fondo    string
}

// Aplicar compone c con la opacidad del grupo sobre su fondo. Un color transparente se
// queda transparente: deja ver lo de detrás, que ya lleva su propia opacidad.
func (g Grupo) Aplicar(c color.NRGBA, v tema.Variante) color.NRGBA {
	if g.Opacidad <= 0 || g.Opacidad >= 1 || c.A == 0 {
		return c
	}
	c.A = uint8(float32(c.A)*g.Opacidad + 0.5)
	return tokens.SobreSRGB(c, tema.Color(g.Fondo, v))
}

// pintura es un color del botón con su opacidad propia, compuesta sobre lo que tiene
// detrás (Sobre), y la de su grupo, sobre lo que tiene detrás el grupo (Grupo.Fondo).
func (b *Boton) pintura(c color.NRGBA, v tema.Variante) color.NRGBA {
	return b.Grupo.Aplicar(atenuarCon(c, b.opacidad(), FondoDe(b.Sobre, v)), v)
}

// Tapped es `onClick`.
func (b *Boton) Tapped(*fyne.PointEvent) {
	if b.inerte() || b.AlPulsar == nil {
		return
	}
	if esMovil() {
		cerrarTecladoMovil(lienzoDe(b))
	}
	b.AlPulsar()
	b.pista.alPulsar() // ya se ha elegido (ver `Pista.alPulsar`)
}

// MouseIn, MouseMoved y MouseOut son `:hover`.
func (b *Boton) MouseIn(*desktop.MouseEvent) {
	if b.inerte() {
		return
	}
	b.encima = true
	b.ayudar()
	b.pista.alPuntero(true)
	b.Refresh()
}

// MouseMoved no hace nada: el estado ya lo fijan MouseIn y MouseOut.
func (b *Boton) MouseMoved(*desktop.MouseEvent) {}

// MouseOut devuelve el botón a su color de reposo.
func (b *Boton) MouseOut() {
	if !b.encima {
		return
	}
	b.encima = false
	b.pista.alPuntero(false)
	b.Refresh()
}

// MouseDown y MouseUp son `:active`.
func (b *Boton) MouseDown(*desktop.MouseEvent) {
	b.pulsacionDePuntero(true)
}

func (b *Boton) MouseUp(*desktop.MouseEvent) {
	b.pulsacionDePuntero(false)
}

func (b *Boton) pulsacionDePuntero(pulsado bool) {
	pulsado = pulsado && !b.inerte()
	if b.pulsado == pulsado {
		return
	}
	b.pulsado = pulsado
	b.Refresh()
}

func (b *Boton) pulsacionDisponible() bool { return !b.inerte() }

// MinSize es la medida declarada. No hay otra cuenta: si el botón ocupa algo distinto,
// es que Layout o el pintor se han desviado, y eso es lo que mira el guardián.
func (r *botonRenderer) MinSize() fyne.Size { return MedidaBotonDe(r.b) }

// MedidaBotonDe es la medida de UN botón ya montado: la de MedidaBotonCon, con su
// Hueco si lo trae y, si es secundario, su borde.
//
// El secundario es la única variante con `border` en Button.tsx, y con
// `box-sizing: border-box` el borde va FUERA del `px-*`: medido en el lector de Sytue
// Mail, «Responder a todos» mide 142,70 como secundario donde el mismo contenido en
// fantasma mediría 140,70, y el de solo glifo en el móvil, 39 y no 37. El alto no
// cambia (`h-8` ya lo contiene) ni el cuadrado de `iconOnly` (`w-8` también), ni un
// ancho fijado (`fullWidth`), que ya es la caja entera.
func MedidaBotonDe(b *Boton) fyne.Size {
	glifos, lado := b.delante()
	m := MedidaBotonCon(b.Texto, b.Talla, b.Ancho, glifos, b.SoloIcono, lado)
	if b.Hueco > 0 && b.Ancho <= 0 && !b.SoloIcono {
		m.Width -= float32(glifos) * (huecoIcono[b.Talla] - b.Hueco)
	}
	if b.Variante == Secundario && !b.SoloIcono && b.Ancho <= 0 {
		m.Width += 2 * tema.Borde
	}
	// El `mr-1` que algunas apps ponen en el glifo de delante se suma al `gap`: solo
	// con rótulo detrás, y no con `iconOnly` ni con un ancho fijado.
	if b.MargenIcono > 0 && b.Texto != "" && glifos > 0 && !b.SoloIcono && b.Ancho <= 0 {
		m.Width += b.MargenIcono
	}
	return m
}

func (r *botonRenderer) Objects() []fyne.CanvasObject { return r.objetos }

func (r *botonRenderer) Destroy() {}

// montarRueda crea la rueda la PRIMERA vez que el botón se pone a cargar, la enseña o
// la esconde según toque, y esconde el glifo al que releva.
//
// No se monta siempre: su animación es infinita y arrancarla en todos los botones de la
// suite sería un hilo por botón. Y una vez creada no se tira: un botón que carga dos
// veces no debe arrancar dos animaciones ni rasterizar de nuevo.
func (r *botonRenderer) montarRueda(tinta color.NRGBA) {
	if !r.b.Cargando && r.rueda == nil {
		return
	}
	if r.rueda == nil {
		r.rueda = NuevaRuedaCon(r.b.tamIcono(), tinta)
		r.rueda.Rotulo = r.b.AccessibilityLabel()
		r.objetos = append(r.objetos, r.rueda)
	}
	if r.b.Cargando {
		r.rueda.Show()
	} else {
		r.rueda.Hide()
		r.rueda.Parar()
	}
	// El `leadingIcon` no se pinta mientras carga: el ternario del JSX lo releva.
	if r.delante != nil {
		r.delante.Ver(!r.b.Cargando)
	}
	// Y el de detrás tampoco (`{!loading && trailingIcon}`).
	if r.detras != nil {
		r.detras.Ver(!r.b.Cargando)
	}
}

// Layout coloca la caja a tamaño completo y el rótulo centrado en su caja de línea.
//
// El centrado se hace sobre la caja de LÍNEA y no sobre la de la fuente: si no, el
// rótulo sube un par de píxeles respecto a la web, y en una botonera se ve.
func (r *botonRenderer) Layout(t fyne.Size) {
	r.ultimo, r.sitio = t, r.b.sitio()
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	glifos, lado := r.b.delante()
	if r.b.SoloIcono {
		// `p-0`: el glifo va centrado en el cuadrado y no hay rótulo que colocar.
		if r.delante != nil {
			r.delante.Colocar((t.Width-lado)/2, (t.Height-lado)/2, lado)
		}
		r.colocarRueda((t.Width-lado)/2, (t.Height-lado)/2, lado)
		return
	}
	e := medidas[r.b.Talla].texto
	hueco := huecoIcono[r.b.Talla]
	if r.b.Hueco > 0 {
		hueco = r.b.Hueco
	}
	ancho := r.rotular(t.Width)
	// `justify-center`: el bloque entero (glifos + hueco + rótulo) va centrado, salvo
	// con AlInicio.
	bloque := bloqueBoton(ancho, glifos, lado, hueco)
	// Lo de delante es el glifo o, cargando, la rueda. La rueda que ya ha cargado se
	// queda montada y escondida (`montarRueda`): no guarda sitio, o el rótulo se iba 28
	// px a la derecha y se salía del relleno.
	conDelante := r.delante != nil || r.rueda != nil && r.b.Cargando
	margen := float32(0)
	if r.b.Texto != "" && conDelante {
		margen = r.b.MargenIcono
		bloque += margen
	}
	x := (t.Width - bloque) / 2
	if r.b.AlInicio {
		x = medidas[r.b.Talla].margen
	}
	if conDelante {
		if r.delante != nil {
			r.delante.Colocar(x, (t.Height-lado)/2, lado)
		}
		r.colocarRueda(x, (t.Height-lado)/2, lado)
		x += lado + hueco + margen
	}
	ColocarTexto(r.texto, e, x, (t.Height-e.Linea)/2)
	if r.detras != nil {
		if ancho > 0 {
			x += ancho + hueco // sin rótulo, el hueco de delante ya es el único
		}
		r.detras.Colocar(x, (t.Height-lado)/2, lado)
	}
}

// HolguraRotulo es lo que un botón puede medir de menos sin que su rótulo se recorte: un
// reparto que le da 141,99 donde pidió 142 no es una caja estrecha, es un redondeo.
const HolguraRotulo float32 = 1

// rotular escribe en el `canvas.Text` el rótulo que CABE en un botón de ancho `w` y
// devuelve lo que ocupa.
//
// Es el `max-w-full` de Button.tsx con su rótulo en `truncate`: un botón no es más ancho
// que la caja que lo contiene, y si el rótulo no cabe acaba en puntos suspensivos. Sin
// esto el texto se pintaba entero, centrado, y se salía por los dos lados de su caja
// —Fyne no recorta—: en un teléfono, la acción de un estado vacío con un rótulo alemán
// largo perdía el principio y el final («…ngsbedingungen und Datenschutzerklärung der
// Organisat…») sin decir que faltaba nada. El nombre accesible sigue siendo el rótulo
// entero.
//
// El relleno, el borde del secundario, los glifos y sus huecos no encogen: lo que
// encoge es el texto, como en la web (`shrink-0` en los glifos, `min-w-0` en el rótulo).
func (r *botonRenderer) rotular(w float32) float32 {
	b := r.b
	e, peso := medidas[b.Talla].texto, pesoRotulo(b.Talla)
	r.texto.Text = b.Texto
	ancho := Medir(b.Texto, e, peso).Width
	// Sin rótulo que pintar (`iconOnly` lo conserva entero como nombre accesible) o sin
	// colocar todavía, no hay nada que recortar.
	if b.Texto == "" || b.SoloIcono || w <= 0 {
		return ancho
	}
	glifos, lado := b.delante()
	hueco := huecoIcono[b.Talla]
	if b.Hueco > 0 {
		hueco = b.Hueco
	}
	fijo := bloqueBoton(ancho, glifos, lado, hueco) - ancho + 2*medidas[b.Talla].margen
	if b.Variante == Secundario {
		fijo += 2 * tema.Borde
	}
	if glifos > 0 {
		fijo += b.MargenIcono
	}
	if cabe := w - fijo; ancho > cabe+HolguraRotulo {
		ancho = Truncar(r.texto, b.Texto, e, peso, max(cabe, 0))
	}
	return ancho
}

// colocarRueda la pone donde iría el glifo de delante, que es a quien releva.
func (r *botonRenderer) colocarRueda(x, y, lado float32) {
	if r.rueda == nil {
		return
	}
	r.rueda.Move(fyne.NewPos(x, y))
	r.rueda.Resize(fyne.NewSize(lado, lado))
}

// Refresh repinta con los colores del estado actual. La geometría solo se rehace si ha
// cambiado lo que lleva el botón (ver piezasBoton).
func (r *botonRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	rehecho := r.piezas != r.b.piezas()
	if rehecho {
		r.montar(v)
	}
	relleno, colTexto, borde := r.b.colores(v)
	tinta := r.b.pintura(colTexto, v)
	// El radio es de la forma, que puede cambiar con la app abierta.
	r.caja.CambiarRadio(radioTalla(r.b.Talla))
	r.aro.CambiarRadio(radioTalla(r.b.Talla))
	r.caja.Pintar(r.b.pintura(relleno, v), r.b.pintura(borde, v))
	r.aro.token = r.b.tokenAro() // el menú puede marcarlo después de montarlo
	r.aro.Pintar(v)
	r.aro.Ver(r.b.aroVisible())
	// El rótulo, recortado si la caja es más estrecha que el botón (rotular): un repintado
	// no puede devolverle el texto entero a un botón que no lo cabe.
	r.texto.TextSize = medidas[r.b.Talla].texto.Tam
	r.rotular(r.ultimo.Width)
	r.texto.Color = tinta
	r.texto.Refresh()
	// El color del glifo va DENTRO de su SVG, así que cambiarlo es `TenirCon`: el
	// `Dibujo` solo rehace su mapa de bits si el color ha cambiado de verdad.
	if r.delante != nil && r.tenirDelante {
		r.delante.TenirCon(tinta)
	}
	// El de detrás puede cambiar de dibujo: es el galón de un botón que despliega
	// («Mostrar texto citado» ▾ / «Ocultar texto citado» ▴), que en la web es el
	// mismo `<Icon>` con otro `name`.
	if r.detras != nil && r.b.IconoDetras != iconos.Ninguno && r.b.IconoDetras != r.iconoDetras {
		r.iconoDetras = r.b.IconoDetras
		r.detras.Cambiar(r.iconoDetras, tinta)
	}
	if r.detras != nil {
		r.detras.TenirCon(tinta)
	}
	if r.rueda != nil {
		r.rueda.Tenir(tinta)
	}
	r.montarRueda(tinta)
	if (rehecho || r.sitio != r.b.sitio()) && r.ultimo.Width > 0 {
		r.Layout(r.ultimo) // lo que acaba de aparecer o de cambiar de ancho no lo coloca nadie
	}
}

// ---- foco ----

// El botón es enfocable: con el tabulador se llega a él y con Intro o la barra
// espaciadora se pulsa, que es lo que hace un `<button>`.
//
// Su aro es el `.sytue-focus-ring-inset` de la hoja —un pelo de la superficie y luego
// el anillo—, y no el pegado: sobre el relleno de un botón principal, un anillo sin
// hueco se funde con el propio relleno y deja de leerse.

// FocusGained enciende el aro.
func (b *Boton) FocusGained() {
	b.enfocado = true
	b.ayudar()
	b.pista.alFoco(!b.sinAro)
	b.Refresh()
	if b.AlEnfocar != nil {
		b.AlEnfocar()
	}
	if b.mostrarFoco != nil {
		b.mostrarFoco()
	}
}

func (b *Boton) revelarAlFoco(f func()) { b.mostrarFoco = f }

// boton es el Boton que lleva dentro cualquier tipo que lo incruste (el `botonTriaje`
// de Mail): así la TiraDeslizable le engancha AlEnfocar sin conocer el tipo.
func (b *Boton) boton() *Boton { return b }

// FocusLost lo apaga.
func (b *Boton) FocusLost() {
	b.enfocado, b.sinAro = false, false
	b.pista.alFoco(false)
	b.Refresh()
}

func (b *Boton) ponerPista(p *Pista) { b.pista = p }

// ayudar pone al día la pista de Ayuda, y la crea la primera vez que hace falta.
func (b *Boton) ayudar() {
	if b.Ayuda == "" || b.pista != nil && b.pista != b.propia {
		return
	}
	if b.propia == nil {
		b.propia = NuevaPista(b.Ayuda, canvas.NewRectangle(color.NRGBA{}))
		b.propia.ancla, b.pista = b.Size, b.propia
		b.Refresh() // entra en las piezas del botón
	}
	if !b.propia.Abierta() {
		b.propia.Rotulo, b.propia.Portal = b.Ayuda, portalDePistas(b)
	}
}

// TypedRune pulsa con la barra espaciadora.
func (b *Boton) TypedRune(r rune) {
	b.teclear()
	switch {
	case r == ' ':
		b.Tapped(nil)
	case b.SubeTeclas:
		SubirRuna(lienzoDe(b), r)
	}
}

// TypedKey pulsa con Intro.
// Las flechas, Inicio, Fin y Escape solo hacen algo si una barra los ha pedido; sueltas
// no son del botón, que es lo que hace el navegador con un `<button>` a secas.
//
//nolint:exhaustive // el linter quiere las ochenta teclas y aquí hay siete con sentido.
func (b *Boton) TypedKey(e *fyne.KeyEvent) {
	b.teclear()
	switch e.Name {
	case fyne.KeyReturn, fyne.KeyEnter:
		b.Tapped(nil)
	case fyne.KeyRight, fyne.KeyDown:
		b.mover(1, false)
	case fyne.KeyLeft, fyne.KeyUp:
		b.mover(-1, false)
	case fyne.KeyHome:
		b.mover(0, true)
	case fyne.KeyEnd:
		b.mover(1, true)
	case fyne.KeyEscape, mobile.KeyBack:
		b.pista.alEscape()
		if b.AlEscapar != nil {
			b.AlEscapar()
			return
		}
		if !SubirEscape(b, e) && b.SubeTeclas {
			SubirTecla(lienzoDe(b), e)
		}
	default:
		if b.SubeTeclas {
			SubirTecla(lienzoDe(b), e)
		}
	}
}

func (b *Boton) mover(delta int, extremo bool) {
	if b.AlMover != nil {
		b.AlMover(delta, extremo)
	}
}

// AccessibilityLabel es el `aria-label` si lo hay, y si no el texto escrito. Un botón de
// solo icono sin `Rotulo` es invisible para un lector de pantalla, que es el fallo que
// Button.tsx evita pidiéndolo en el tipo.
func (b *Boton) AccessibilityLabel() string {
	if b.Rotulo != "" {
		return b.Rotulo
	}
	return b.Texto
}

// AccessibilityRole es «button», que aquí sí existe tal cual en Fyne.
func (b *Boton) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }
