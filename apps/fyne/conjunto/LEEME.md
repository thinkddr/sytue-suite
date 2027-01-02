# conjunto: productos como secciones de un binario

Decisión del dueño (2026-12-06): **solo en las tiendas de Apple** (App Store de iOS y
Mac App Store) la suite sale como **Sytue One** (`cmd/hub`, `eu.sytue.one`) con Docus,
Calcus, Diapos, CertiPDF, Cast, Bases y ERP dentro, y **Sytue Mail** (`cmd/mail`) con
Contacts. Notepads, Drive y Photos fueron dentro y salieron (Drive y Photos, el
2026-12-27): en esas tiendas son su propia app, como Calendar y Rooms. Android, el .dmg
de Developer ID, Linux y Windows no cambian: cada `cmd/<app>` sigue siendo su propio
binario, sin secciones.

La etiqueta de compilación es `conjunto` (no `suite`, que choca con `sesion.Suite`).

## El contrato

- **`conjunto.Seccion`** (en `secciones/<app>`, variable `Seccion`): `Producto` (la
  clave del esquema, `sytue-<Producto>`), `Marca`, `Traductor`, `Widget`,
  `SinCuenta` (la app entera cuando no hay cuenta, `local/apps/<app>.Ejecutar`) y
  `Montar(*Contexto) (*Montada, error)`. Sin estado: lo que vive se crea en `Montar`.
- **`conjunto.Contexto`**: lo que recibe `Montar`. `Suite` (la vista de la sesión de
  esa sección), `App`, `Traductor`, `Ventana` (la de verdad en `Solo`, un apoderado en
  el conjunto), `Producto`, `Marca`, `Nombre`; `Abrir(producto, ruta)` y `Activa()`.
- **`conjunto.Montada`**: `Objeto` (obligatorio), `Barra`, `Titulo`, `Arrancar`,
  `AlActivar`/`AlDesactivar`, `AntesDeCerrar`, `Cerrar` y `Bucle` (solo en `Solo`).
- **`conjunto.Solo(sec)`** / **`SoloCon(a, sec)`**: el esqueleto de los `main` de hoy,
  en su orden (ver la documentación de `SoloCon`). Cada `cmd/<app>/main.go` queda en
  `conjunto.Solo(<app>.Seccion)`; `SoloCon` es para el `main` que tiene que hacer algo
  con la app antes (`app.NewWithID`, la tarea en fondo de Photos, `sesion.Traer`).
- **`conjunto.Ejecutar(Config)`**: el conjunto ([ADR 0090](../../../docs/decisions.md#0090)).
  Una ventana real y una barra; la principal se monta al arrancar y las demás la primera
  vez que se visitan o que les llega un enlace; cambiar de sección no desmonta nada
  (`AlDesactivar`/`AlActivar`, y `Montada.Barra` otra vez). La navegación va por el
  ancho: un carril de iconos desde 768 (macOS, iPad), pestañas abajo en el teléfono con
  cinco destinos o menos y, con más, la marca de la barra abre una hoja de secciones;
  con `Config.SelectorSuperior` (Sytue Mail con Contacts), no se monta ni carril ni
  pestañas en ningún ancho y el cambio vive en un único icono selector con galón en la
  barra superior (`BarraSuite.AlPulsarMarcaEnBarra` + `ui.Menu`), dejando el 100 % del
  área útil al contenido. En macOS, además, el menú «Secciones» con ⌘1…⌘9. Cerrar
  pregunta a todas las montadas. Está en `ejecutar.go` (el anfitrión), `apoderado.go`
  (la ventana y el lienzo de cada sección) y `navegacion.go`.
- **Sin cuenta** ([ADR 0116](../../../docs/decisions.md#0116)), `Solo` y `Ejecutar` no
  llegan a abrir la sesión: `Solo` corre el `SinCuenta` de la sección
  (`sincuenta.Correr`) y `Ejecutar`, los de todas, cada una con su app de Fyne y sus
  ventanas (`sincuenta.CorrerVarias`). Una sección sin `SinCuenta` no sale en ese modo.
- **`sesion`** (`sesion/secciones.go`, hecho por W1): `ConSecciones`, `Seccion`,
  `AbrirDentro`, `AlAbrirURLDe`, `AlAbrirFicheroDe`, `RutaPropiaDe`,
  `ConsumidorAlmacenamientoDe`, `PublicadorWidgetDe`. El anfitrión llama a
  `ConSecciones` nada más abrir la sesión y pone `api.EnElConjunto = s.AbrirDentro`.
- **`api.EnElConjunto`** (`nucleo/api/abrir.go`): el gancho antes de `OpenURL`, como
  `api.FormatosOffice`. Solo lo pone el anfitrión.
- **`widgets.FicheroSnapshot(bundle, seccion)`** (`nucleo/widgets/secciones.go`):
  `<bundle>.json` para la principal y `<bundle>.<producto>.json` para las demás.
- **`cmd/hub/conjunto.go`** (`//go:build conjunto`) y `conjunto_no.go`: la lista de
  secciones de Sytue One, vacía hasta la fase 2.

## Cómo se pasa un `cmd/<app>` a sección

El ejemplo hecho es **Bases** (`secciones/bases`); se copia:

1. `git mv cmd/<app>/<lo que no es main>.go secciones/<app>/` y `package <app>`.
2. `secciones/<app>/seccion.go`: `var Seccion = conjunto.Seccion{…}` y `montar(c)` con
   el cuerpo del `main` **entre la ventana y la barra**, línea por línea, con
   `s, a, w, t := c.Suite, c.App, c.Ventana, c.Traductor`. Los receptores se registran
   antes del `if err != nil { return nil, err }`, como estaban.
3. Lo que el `main` hacía dentro de `CuandoHayaEscena` va en `Montada.Arrancar`; el
   `SetOnClosed`, en `Cerrar`; lo que hacía con la barra (`ConSinSesionPropia`,
   `CederAtajoSi`…), en `Barra`; el `PublicadorWidget(FuenteWidget)`, en `Widget`.
4. `cmd/<app>/main.go`: el comentario del paquete (con su `paridad-web:` si lo tiene) y
   `func main() { conjunto.Solo(<app>.Seccion) }`.
5. Una prueba en `secciones/<app>` que monte la sección sin escena (la de Bases).

Los guardianes ya leen `secciones/<app>` además de `cmd/<app>` (`sesion`:
`codigo_apps_test.go`, `fondo_plomeria_test.go`, `widgets_plomeria_test.go`,
`esquemas_test.go`; `ui/marco_test.go`; las filas `secciones/*` de
`catalogos/catalogos_test.go`; `conjunto/conjunto_test.go`). Mover una app no pide
tocarlos; si uno falla, es que algo de lo movido ha cambiado.

## Reglas de una sección

Una sección tiene que valer suelta y dentro de un conjunto, donde comparte proceso,
app, ventana, barra y tema con las demás:

- **Nunca `os.Exit`** (ni `log.Fatal`, ni `panic` por un fallo de la red o del
  usuario). Salir del proceso es del `main`; un fallo de `Montar` es un `error`.
- **Nunca `app.New` ni `app.NewWithID`**: la app la pone quien la ejecuta
  (`Contexto.App`). Si el `main` necesita `NewWithID`, se queda en el `main` con
  `SoloCon`. Las preferencias de la app son compartidas en el conjunto: una clave que no
  lleve el producto choca con la de otra sección.
- **Nunca tocar el tema global**: ni `Settings().SetTheme`, ni `tema.ElegirCromo`, ni
  `tema.ElegirApp`. Lo hace quien la ejecuta (la barra, al cambiar de producto).
- **Solo la ventana del contexto**: teclas, atajos, lo soltado, el título y el cierre
  van a `c.Ventana` y a `c.Ventana.Canvas()`. Nunca a
  `fyne.CurrentApp().Driver().CanvasForObject(o)` ni a otra ventana: esos son los reales
  y los vería toda la ventana con otra sección al frente. Un widget que no tiene el
  contexto y se pone él mismo un atajo usa `ui.LienzoDeSeccion(o)` (el marco de los
  editores, `atajoImprimir`). El menú de macOS, por `c.Ventana.SetMainMenu`: el anfitrión
  le añade «Secciones».
- **Abrir otra sección es `c.Abrir(producto, ruta)`**: dentro del conjunto la sesión
  (`AbrirDentro`) llama a `alLlegar`, que la monta y la pone al frente, y le entrega el
  enlace a sus receptores, como uno del sistema. `sytue-one:/` trae la principal.
- **`Ventana.Resize` no hace nada** dentro del conjunto: el tamaño es de la ventana
  real. El menú de la principal y su cierre (la bandeja del Hub) valen con cualquier
  sección al frente.
- **Ni `Arrancar` ni `Entrar` de la Suite**, ni `CuandoHayaEscena` para arrancar: lo
  que espera a la escena va en `Montada.Arrancar`, que quien la ejecuta llama una vez.
- **Ni `Metadata()` para saber quién es**: es la del binario («Sytue One» dentro del
  conjunto). El producto es `c.Producto`; el nombre, `c.Nombre`.
- **`Montar` no carga nada**: corre en el hilo de la interfaz y puede correr sin escena
  (iOS lanza la app solo para el widget). Nada de red, ni rutinas, ni pantallas.
- **La barra no se guarda**: `Montada.Barra` se llama cada vez que la sección pasa al
  frente. Lo que dependa de algo que aún no hay se le pasa como función.
- Lo que la sección hace sin que nadie lo pida y toca lo compartido (el título, la
  barra) mira antes `c.Activa()`.

## Quién toca qué (fase 1)

Cada uno, solo lo suyo. Si hace falta algo de otro, se pide; no se edita.

| Quién | Ficheros |
|-------|----------|
| **W1**, la fontanería | `apps/fyne/sesion/**` (`secciones.go`), `apps/nucleo/api/abrir.go`, `apps/nucleo/widgets/**`, `apps/fyne/cifrado/**` |
| **W2**, el anfitrión (hecho) | `apps/fyne/conjunto/**` (`Ejecutar`, el apoderado y la navegación), `apps/fyne/ui/barrasuite.go` (`CambiarProducto`, `PonerContenido`, `ConNavegacion`, `AlPulsarMarca`), `ui/lienzoseccion.go`, `ui/botonmarca.go`, `ui/superposicion.go`, `editor/marco.go`, `editor/atras.go`, las tres claves `shell.sections*` del catálogo común, ADR 0090 |
| **W3**, ofimática y registros | `cmd/` y `secciones/` de docus, calcus, diapos, certipdf y erp (bases ya está hecha: solo revisarla) |
| **W4**, el resto | `cmd/` y `secciones/` de notes, photos, drive y contacts |
| **W5**, el empaquetado | `apps/fyne/scripts/empaquetar.sh`, `tools/generar-xcode`, `apps/fyne/xcode/widgets/Widgets.swift`, `tools/widgetkit-apple`, `apps/fyne/appstore/ficha.json`, `[Development] conjunto_apple` de los `FyneApp.toml` |

Fase 2: el Hub en `secciones/hub`, la lista de `cmd/hub/conjunto.go`, un paso de CI,
la prueba de `go list -deps` (el Hub no enlaza rooms, cast, mail, calendar ni las
llamadas). El ADR que exceptúa «no hay selector de apps en Fyne» (CONVENTIONS §13.6)
ya está: [0090](../../../docs/decisions.md#0090).
Fase 3: Mail con Contacts.

## Lo que hay que saber

- **Comprobar**: desde `apps/fyne`, siempre con `-tags goolm` (sin él falta libolm);
  `go build -tags goolm,conjunto ./cmd/hub/` además del de siempre. El paquete compila
  también en wasm (`fyne-cmd-check`).
- **Notes**: su `interceptarCierre` del `main` es el de `conjunto` (`AntesDeCerrar`); al
  moverla, se borra el suyo. Si su barra se configuraba antes de montar (`AlCambiar`),
  mirar el orden: en `Solo` la barra se crea después de `Montar`.
- **Drive**: el residente de Windows (`cmd/drive/residente.go`) pasa a `Montada.Bucle`;
  `OnTypedKey` encadenado, por `c.Ventana.Canvas()`.
- **Photos, Calendar, Contacts**: `app.NewWithID` se queda en el `main`, con `SoloCon`.
  La tarea en fondo de Photos (con su `os.Exit`) también.
- **Docus y los editores**: el título de respaldo es `c.Nombre`, no
  `a.Metadata().Name`. `atajoImprimir` (`editor/marco.go`) y `EngancharAtras`
  (`editor/atras.go`) ya van al lienzo de la sección (`ui.LienzoDeSeccion`).
- **`ui`**: los registros por lienzo ya distinguen: lo de la ventana (`ayudasDeSuite`,
  los avisos, el cajón, `barraSuiteDe`) se apunta con el lienzo real aunque llegue el
  apoderado, y `ui.AlAtras` con el de la sección, y responde la que está al frente
  (`ui/lienzoseccion.go`). `Suite.AceptarFicheros` sigue con una sola ranura (W1).
- **Prueba de `matrix.failed`** (`ui/vacioerror_test.go`): cuenta ficheros con la clave
  y pide al menos diez; al pasar los `main` a `Solo` bajan (hoy, 22).
