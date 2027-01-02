/**
 * @sytue/ui — design system de Sytue One (Preact 11).
 *
 * Componentes canonicos Mattermost-moderno x Sytue, definidos UNA sola vez.
 * Las apps los consumen; no crean variantes ni UI ad-hoc (docs/design.md §11).
 * Importar los estilos una vez por app: `import "@sytue/ui/styles.css";`.
 */

// Tema
export {
  ThemeProvider,
  useTheme,
  themeInitScript,
  themeColorSwatch,
  DEFAULT_COLOR,
  THEME_COLORS,
} from './theme/ThemeProvider.js';
export { SUFIJO_ICONOS, basePathScript, swRegisterScript, withBase } from './basePath.js';
export type {
  ThemeColor,
  ThemeMode,
  ResolvedTheme,
  ThemeProviderProps,
} from './theme/ThemeProvider.js';

// Primitivas y utilidades
export { cx } from './lib/cx.js';
export type { ClassValue } from './lib/cx.js';
// «La app ya se puede usar»: la marca `sytue:app-ready` que se presupuesta.
export { MARCA_APP_LISTA, cuandoAppLista, marcarAppLista } from './lib/appLista.js';

export { saneaHtmlDeDocumento } from './lib/saneaHtml.js';
// Las direcciones de un texto plano ajeno, convertidas en enlaces seguros. Lo mismo hace
// `htmltext.Enlaces` en Fyne, con los mismos vectores.
export { correoDeDestino, enlazarTexto } from './lib/enlaces.js';
export type { Tramo } from './lib/enlaces.js';
export { TextoEnlazado } from './components/TextoEnlazado.js';
// ¿Esta tecla es de la app o de quien está escribiendo? La comprobación estaba
// escrita tres veces (Mail, Calendar, el visor de PDF de Docs) y ninguna miraba
// lo mismo. Ver el módulo: las tres partes tapan agujeros distintos.
export {
  esAtajoDeApp,
  enCampoDeTexto,
  haySuperposicionAbierta,
  esMac,
  atajoDelSistema,
  tecladoEnOtraSuperposicion,
  useAtajo,
} from './lib/atajos.js';
// Tamaños de fichero con el separador decimal del idioma. Estaba copiado siete
// veces, cuatro de ellas con `toFixed` (que siempre pone el punto inglés).
export { formatBytes } from './lib/formatBytes.js';
export { tituloConNoLeidos } from './lib/tituloConNoLeidos.js';
export { EN_PARALELO, enTandas } from './lib/enTandas.js';
export { useAvisoAlSalir } from './lib/useAvisoAlSalir.js';
export { useNavDrawer, DRAWER_FOCUSABLE } from './lib/useNavDrawer.js';
export { useMobileBack } from './lib/useMobileBack.js';
export {
  usePullToRefresh,
  IndicadorRefrescoTactil,
  UMBRAL_ACTUALIZAR,
  INICIO_GESTO_REFRESCO,
  hayDesplazamientoVerticalPrevio,
} from './lib/usePullToRefresh.js';
export type { EstadoRefrescoTactil, OpcionesRefrescoTactil } from './lib/usePullToRefresh.js';
export {
  useEnHoja,
  CONSULTA_HOJA,
  useConsulta,
  useEstrecha,
  CONSULTA_ESTRECHA,
  CONSULTA_DEDO,
  useDedo,
} from './lib/useEnHoja.js';
// Cuándo un arrastre horizontal pasa a lo siguiente (Photos, Calendar). Pareja en Fyne.
export {
  decidirDeslizamiento,
  RECORRIDO_MIN,
  FRACCION_ANCHO,
  VELOCIDAD_RAPIDA,
  RECORRIDO_RAPIDO,
  DOMINIO_HORIZONTAL,
} from './lib/deslizar.js';
// La fila de barra que en móvil se desplaza en vez de envolver, y el aviso de
// que queda contenido. Lo usan las barras de toda la suite; ver el módulo para
// por qué va siempre acompañado de `data-scroll-x`.
export {
  FILA_UNICA_EN_MOVIL,
  MASCARA_SCROLL_X,
  MASCARA_SCROLL_X_AMBOS,
  MASCARA_SCROLL_X_INICIO,
  anchoFundidoFin,
  desplazarTira,
  mascaraScrollX,
  pasoTira,
  revelarEnTira,
  useScrollRestante,
} from './lib/scrollX.js';
// Con puntero, las flechas que corren una tira que no cabe (acompañan a `mascaraScrollX`).
export { FlechasTira } from './components/FlechasTira.js';
export type { FlechasTiraProps } from './components/FlechasTira.js';
// Acota un panel flotante a la ventana. Lo usan Dropdown y Popover; queda
// exportado para el panel que aún no puede migrar a ellos (ReminderCenter de
// Calendar), que si no se sale por la izquierda y no hay forma de alcanzarlo.
export { useFitInViewport } from './lib/useFitInViewport.js';
export { limitesViewport, observarViewport } from './lib/viewport.js';
// Sondeo que se para con la pestaña de fondo: nadie mira, nadie pregunta.
export { useAhora, useSondeo } from './lib/useSondeo.js';
// Ref con el último valor recibido, escrita al confirmar y no durante el render.
export { useUltimo } from './lib/useUltimo.js';
export { useTablist } from './lib/useTablist.js';
export type { Tablist } from './lib/useTablist.js';
// Tinta: entrada de dibujo a mano alzada (lápiz, dedo, ratón) con rechazo de la
// palma, presión/inclinación y muestras agrupadas. Vive aquí para que PDF,
// Slides y Docs anoten con el mismo cimiento en vez de escribirlo tres veces.
// Límite de accesibilidad documentado en el propio módulo.
export { useInk, createInkTracker } from './lib/ink.js';
export type {
  InkPoint,
  InkStroke,
  InkSink,
  InkOptions,
  InkOrigin,
  InkTracker,
  InkPointerType,
  InkPointerSample,
} from './lib/ink.js';

// Deshacer y rehacer
export type { Historial } from './lib/historial.js';
export {
  TOPE,
  nuevoHistorial,
  anotar,
  deshacer,
  rehacer,
  sePuedeDeshacer,
  sePuedeRehacer,
} from './lib/historial.js';

// Arrastre, redimensión y navegación en lienzos
export {
  clamp,
  calcularArrastre,
  calcularRedimension,
  calcularEnvolvente,
  calcularLimitesArrastre,
  calcularPasoTeclado,
} from './lib/arrastre.js';
export type {
  Coordenadas,
  Dimensiones,
  Rectangulo,
  RectanguloConId,
  Limites,
  TiradorRedimension,
} from './lib/arrastre.js';

// Hook de puntero con captura
export { niceTicks, project, type Scale } from './lib/ejes.js';
export { usePointerDrag } from './lib/usePointerDrag.js';
export { useListReorder } from './lib/useListReorder.js';
export type { ListReorderOptions } from './lib/useListReorder.js';
export type { DragState, DragMoveEvent, UsePointerDragOptions } from './lib/usePointerDrag.js';

export { Icon } from './components/Icon.js';
export type { IconName, IconProps } from './components/Icon.js';
export { Glifo, grosorDeGlifo, puntos, subtrazosCerrados } from './components/Glifo.js';
export type { GlifoProps } from './components/Glifo.js';
export { useLongPress } from './lib/useLongPress.js';
export { idsDelRango, marcarConTramo } from './lib/seleccion.js';
export {
  enfocarALaVista,
  moverFocoEnListaVirtual,
  moverFocoEnRejilla,
  vecinoEnLista,
  vecinoEnRejilla,
} from './lib/navegacionRejilla.js';
export type { CajaRejilla } from './lib/navegacionRejilla.js';

// Catalogo de apps (app switcher)
export {
  suiteApps,
  APP_SWITCHER_ORDER,
  CATALOGO,
  WORKHUB,
  appForKey,
  nombreCorto,
  appsPresentables,
  hrefDe,
  puedeAdministrar,
  CLAVE_ADMIN,
} from './lib/apps.js';
export type { SuiteApp, EntradaCatalogo, SuiteV4, Disponibilidad } from './lib/apps.js';

// Assets de marca
export { logos } from './assets/index.js';
export type { LogoKey } from './assets/index.js';
export { productIcons, productIconsSm } from './assets/icons.js';
export { ProductIcon, PRODUCT_ICON_SM_BELOW } from './components/ProductIcon.js';
export type { ProductIconProps } from './components/ProductIcon.js';
export { illustrations } from './assets/illustrations.js';
export type { IllustrationKey } from './assets/illustrations.js';
// El mapa de arriba entrega URLs, y una URL dentro de un <img> es un documento
// SVG aparte: NO hereda las variables CSS del tema, así que el line-art sale sin
// color. Para los spots que se tiñen, este componente los pinta en línea.
export { Illustration } from './components/Illustration.js';
export type { IllustrationProps, SpotName } from './components/Illustration.js';

// Componentes
export { Button } from './components/Button.js';
export type { ButtonProps, ButtonVariant, ButtonSize } from './components/Button.js';
export { IconButton } from './components/IconButton.js';
export type { IconButtonProps, IconButtonSize, IconButtonTone } from './components/IconButton.js';
// Elegir UNA de varias opciones a la vista (§3.13, variante segmented): radiogroup con
// flechas, dos tallas, iconos y rejilla. `ui.Segmentado` en Fyne.
export { SegmentedControl } from './components/SegmentedControl.js';
export type {
  SegmentedControlProps,
  SegmentedControlSize,
  SegmentedOption,
} from './components/SegmentedControl.js';
export { Spinner } from './components/Spinner.js';
export type { SpinnerProps } from './components/Spinner.js';
export { Skeleton, SkeletonRows, altoFilaEsqueleto } from './components/Skeleton.js';
export type {
  SkeletonProps,
  SkeletonRowsLead,
  SkeletonRowsMeta,
  SkeletonRowsProps,
} from './components/Skeleton.js';
// Cuota consumida (disco, asientos, aforo): avisa al 80 % y al 95 %, y lo dice
// con palabras además de con color.
export { Meter } from './components/Meter.js';
export type { MeterProps } from './components/Meter.js';
// Una cifra con su rótulo (KPI): misma tipografía en todas las consolas.
export { Stat } from './components/Stat.js';
export type { StatProps, StatTone } from './components/Stat.js';
// Progreso de algo que está pasando (una subida): sin los avisos del medidor.
export { ProgressBar } from './components/ProgressBar.js';
export type { ProgressBarProps } from './components/ProgressBar.js';
// Lo buscado marcado en un resultado (Notes, Mail, Contacts).
export { Resaltado } from './components/Resaltado.js';
export type { ResaltadoProps } from './components/Resaltado.js';
export { BarChart } from './components/BarChart.js';
export type { BarChartProps, BarChartPoint } from './components/BarChart.js';
export {
  Card,
  CardHeader,
  CardTitle,
  CardBody,
  CardFooter,
  CardIcon,
  CARD_TONES,
} from './components/Card.js';
export type { CardProps, CardIconProps, CardTone } from './components/Card.js';
export { Badge } from './components/Badge.js';
export { ReadOnlyBar } from './components/ReadOnlyBar.js';
export type { ReadOnlyBarProps, ReadOnlyBarAction } from './components/ReadOnlyBar.js';
export type { BadgeProps, BadgeTone } from './components/Badge.js';
// «Rótulo · valor · Copiar», el único de la suite (su espejo nativo es ui.FilaCopia).
export { CopyField, copiarAlPortapapeles } from './components/CopyField.js';
export type { CopyFieldProps, CopyFieldLabelWidth } from './components/CopyField.js';
// La etiqueta (chip) de un recurso, con punto de color y aspa opcionales.
export { Tag } from './components/Tag.js';
export type { TagProps, TagSize, TagTone } from './components/Tag.js';
export { ConfirmDialog } from './components/ConfirmDialog.js';
export { useConfirm } from './components/useConfirm.js';
export { usePrompt } from './components/usePrompt.js';
export {
  DialogosDelEditor,
  confirmarEnEditor,
  preguntarEnEditor,
} from './components/dialogosImperativos.js';
export type { PreguntarOpciones } from './components/usePrompt.js';
export type { ConfirmarOpciones } from './components/useConfirm.js';
export type { ConfirmDialogProps } from './components/ConfirmDialog.js';
export { Avatar } from './components/Avatar.js';
export type { AvatarProps, AvatarSize } from './components/Avatar.js';
export { AvatarPicker } from './components/AvatarPicker.js';
export type {
  AvatarPickerProps,
  AvatarPickerLabels,
  FotoPorEncuadrar,
} from './components/AvatarPicker.js';
export {
  fileToAvatarDataUri,
  presetAvatarDataUri,
  reducirImagen,
  ImageError,
  PRESET_AVATAR_COLORS,
  MAX_PHOTO_BYTES,
  ENCUADRE_CENTRADO,
  ZOOM_MAXIMO,
  encuadreEn,
  recorteDe,
} from './lib/avatarImage.js';
export { abrirSelectorDeDia } from './lib/selectorDeDia.js';
export type {
  Encuadre,
  ImageErrorCode,
  ReducirImagenOpciones,
  ImagenReducida,
} from './lib/avatarImage.js';
export { OrgMark, colorDeOrg } from './components/OrgMark.js';
export type { OrgMarkProps } from './components/OrgMark.js';
export {
  FieldGroup,
  describedBy,
  Input,
  Textarea,
  Select,
  Checkbox,
  Radio,
  Switch,
} from './components/Form.js';
export type {
  FieldGroupProps,
  InputProps,
  InputSize,
  TextareaProps,
  SelectProps,
  ChoiceProps,
  SwitchProps,
} from './components/Form.js';
export { LanguageSelect } from './components/LanguageSelect.js';
export type { LanguageSelectProps } from './components/LanguageSelect.js';
// La tecla dibujada, la única receta de tecla de la suite (su espejo nativo es ui.Tecla).
export { Kbd } from './components/Kbd.js';
export type { KbdProps, KbdTone } from './components/Kbd.js';
export { ShortcutsModal } from './components/ShortcutsModal.js';
export type { AtajoDeTeclado, GrupoDeAtajos } from './components/ShortcutsModal.js';
export { PaletaDeComandos } from './components/PaletaDeComandos.js';
export type { OpcionDePaleta, PaletaDeComandosProps } from './components/PaletaDeComandos.js';
export { filterCommands } from './lib/filtrarComandos.js';
export { Modal } from './components/Modal.js';
// Selector de elementos enfocables: lo comparten el Modal y cualquier otra
// superficie que atrape el foco (el visor de presentación de Docs).
export { FOCUSABLE } from './components/Modal.js';
export type { ModalProps, ModalSize } from './components/Modal.js';
// Barra de herramientas: el rol y el foco roving que promete, juntos y de una pieza.
export { Toolbar } from './components/Toolbar.js';
export type { ToolbarProps } from './components/Toolbar.js';
// La barra que sale al marcar varios: recuento anunciado, una sola parada de
// tabulación y Escape para soltar la selección.
export { BulkActionBar } from './components/BulkActionBar.js';
export type { BulkActionBarProps } from './components/BulkActionBar.js';
export { Dropdown, MenuItem, MenuSeparator } from './components/Dropdown.js';
export {
  BOTON_DE_BARRA,
  CAMPO_DE_BARRA,
  CAMPO_DE_BARRA_BASE,
  SEPARADOR_DE_BARRA,
  BARRA_DE_EDICION,
} from './lib/cromoDeEditor.js';
export type { DropdownProps, MenuItemProps, PuntoDeMenu } from './components/Dropdown.js';
// La ruta de carpetas que pliega los niveles intermedios en «…» cuando no cabe.
export { Migas, pliegueDeMigas } from './components/Migas.js';
export type { Miga, MigasProps } from './components/Migas.js';
export { Popover } from './components/Popover.js';
export type { PopoverProps } from './components/Popover.js';
export { Tooltip } from './components/Tooltip.js';
export type { TooltipProps } from './components/Tooltip.js';
export { Tabs } from './components/Tabs.js';
export type { TabsProps, TabItem } from './components/Tabs.js';
export { List, ListItem } from './components/List.js';
export type { ListProps, ListItemProps, AccionDeslizar } from './components/List.js';
// Deslizar una fila con el dedo (Mail: archivar / papelera). Ver el módulo.
export {
  useDeslizarFila,
  iniciarDeslizar,
  desplazamientoVisible,
  UMBRAL_INICIO,
} from './lib/useDeslizarFila.js';
export type { DeslizarFila, SentidoDeslizar } from './lib/useDeslizarFila.js';
export { VirtualList } from './components/VirtualList.js';
export type { VirtualListProps, VirtualListHandle } from './components/VirtualList.js';
export { Table } from './components/Table.js';
export type { TableProps, TableColumn, SortDirection } from './components/Table.js';
export {
  EmptyState,
  EMPTY_ICON_SIZE,
  EMPTY_ICON_SIZE_COMPACT,
  EMPTY_SPOT_SIZE,
} from './components/EmptyState.js';
export type {
  EmptyStateHeadingLevel,
  EmptyStateProps,
  EmptyStateTone,
} from './components/EmptyState.js';
export { PaginaNoEncontrada } from './components/PaginaNoEncontrada.js';
export type { PaginaNoEncontradaProps } from './components/PaginaNoEncontrada.js';
// `useDialogToasts`: el hueco de los avisos dentro de un `<dialog>` propio (un visor a
// pantalla completa); `Modal` ya lo pone en el suyo.
export { DURACION_DESHACER, ToastProvider, useDialogToasts, useToast } from './components/Toast.js';
export type { ToastInput, ToastTone } from './components/Toast.js';

// Configuración guiada (asistentes paso a paso + páginas de ajustes).
// El usuario no lee documentación: el flujo le explica qué pasa, qué necesita y
// dónde conseguirlo, valida en vivo y resume antes de aplicar.
export { Wizard, Stepper } from './components/Wizard.js';
export type { WizardProps, WizardStep, StepperProps, WizardLabels } from './components/Wizard.js';
export {
  SettingsShell,
  SettingsSection,
  buscarAjustes,
  seccionDelFragmento,
} from './components/SettingsShell.js';
export type {
  SettingsShellProps,
  SettingsSectionProps,
  SettingsIndexEntry,
  SettingsAjuste,
  SettingsBuscadorLabels,
} from './components/SettingsShell.js';
export { ChoiceCard } from './components/ChoiceCard.js';
export type { ChoiceCardProps } from './components/ChoiceCard.js';
export { SelectorDeColor } from './components/SelectorDeColor.js';
export type { SelectorDeColorProps, ColorDeSelector } from './components/SelectorDeColor.js';
export { FieldHint, InlineHelp } from './components/FieldHint.js';
export type {
  FieldHintProps,
  InlineHelpProps,
  InlineHelpLive,
  HintTone,
} from './components/FieldHint.js';
export { VersionList, formatVersionDate } from './components/VersionList.js';
export type { VersionListProps, VersionListItem } from './components/VersionList.js';
export { ReviewSummary } from './components/ReviewSummary.js';
export type { ReviewSummaryProps, ReviewItem } from './components/ReviewSummary.js';
// «Qué pasa con los datos» al conectar algo con un tercero: entra, sale o las dos
// cosas. Va en TODOS los asistentes de integración, dicho igual en toda la suite.
export { DataFlow, dataFlowMode } from './components/DataFlow.js';
export type { DataFlowProps, DataCategory, DataFlowMode } from './components/DataFlow.js';

// Layout / shell visual
export {
  Sidebar,
  SidebarSection,
  SidebarItem,
  SidebarAction,
  SIDEBAR_ACTION_CLASS,
} from './components/Sidebar.js';
// El «+» flotante: la acción de crear de cada app, en todos los anchos.
export { BotonFlotante } from './components/BotonFlotante.js';
export type { BotonFlotanteProps } from './components/BotonFlotante.js';
export type {
  SidebarProps,
  SidebarSectionProps,
  SidebarItemProps,
  SidebarActionProps,
} from './components/Sidebar.js';
export { TopBar, TopBarButton } from './components/TopBar.js';
export type { TopBarProps, TopBarButtonProps, TopBarMovil } from './components/TopBar.js';
export {
  BarraMovil,
  BarraUnicaContext,
  CLASE_DISCO_LIMPIO,
  CLASE_TITULO_LIMPIO,
  SinBarraUnica,
  claseBotonCircular,
  useBarraUnica,
} from './components/BarraMovil.js';
export type {
  BarraMovilProps,
  BarraUnica,
  DestinosBarra,
  MenuBarraMovil,
} from './components/BarraMovil.js';
export { AppGrid } from './components/AppGrid.js';
export type { AppGridProps } from './components/AppGrid.js';
export { AppShell } from './components/AppShell.js';
export type { AppShellProps } from './components/AppShell.js';
export { AdminShell } from './components/AdminShell.js';
export type { AdminShellProps } from './components/AdminShell.js';
export { SkipLink } from './components/SkipLink.js';
export type { SkipLinkProps } from './components/SkipLink.js';
export { SectionHeader } from './components/SectionHeader.js';
export type { SectionHeaderProps } from './components/SectionHeader.js';
