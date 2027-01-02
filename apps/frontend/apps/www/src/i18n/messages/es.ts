/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Catálogo ESPAÑOL del sitio público. Traducción del inglés (`en.ts`), que es la
 * fuente de verdad: el tipo se deriva de él y una clave de más o de menos rompe
 * la compilación (docs/CONVENTIONS.md §13.1).
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const es: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Saltar al contenido',
  'nav.office': 'Office europeo',
  'nav.breadcrumb': 'Ruta de navegación',
  'nav.products': 'Productos',
  'nav.sovereignty': 'Soberanía',
  'nav.standards': 'Estándares abiertos',
  'nav.pricing': 'Precios',
  'footer.office': 'Office europeo',
  'footer.pricing': 'Precios',
  'home.pricing.title': 'Tres planes, toda la suite',
  'home.pricing.body':
    'Los mismos productos en los tres: lo que cambia es el espacio por usuario. Sin ediciones recortadas.',
  'home.pricing.tax': 'sin IVA',
  'home.pricing.per': '/Usuario/Mes',
  'home.pricing.cta': 'Hablar con ventas',
  'home.pricing.commitment.title': 'Compromiso de por vida',
  'home.pricing.commitment.body':
    'El precio por usuario sube 0,50 € cada cuatro años, y nada más: de por vida. Lo sabes el día que entras y no cambia.',
  'home.pricing.included.title': 'Una sola edición',
  'home.pricing.included.body':
    'No hay planes por función, ni niveles, ni versiones recortadas: la suite completa entra en el precio por usuario, con las mismas funciones para todo el mundo.',
  'home.pricing.metered.title': 'Lo que se cobra aparte',
  'home.pricing.metered.body': 'El almacenamiento adicional: por uso o en bloques.',
  'home.pricing.storage.title': 'El almacenamiento se comparte',
  'home.pricing.storage.body':
    'La cuota de cada persona se suma a la de su organización: lo que una no gasta lo aprovechan las demás. Y la cuota por usuario se puede ajustar desde la organización.',
  'home.pricing.more': 'Precios en detalle, con calculadora',
  'meta.pricing.title': 'Precios del office europeo — Sytue One',
  'meta.pricing.description':
    'Plan gratis para una persona y tarifas transparentes por usuario para organizaciones. Calcula cuánto cuesta el office europeo de Sytue One.',
  'pricing.calc.title': '¿Cuánto costaría?',
  'pricing.calc.body': 'Elige un plan y cuántas personas lo van a usar.',
  'pricing.calc.plan': 'Plan',
  'pricing.calc.seats': 'Número de usuarios',
  'pricing.calc.seatsHelp': 'Un usuario por cada persona con cuenta propia.',
  'pricing.calc.education': 'Institución educativa',
  'pricing.calc.perUser': 'Por usuario y mes',
  'pricing.calc.total': 'Total al mes',
  'nav.downloads': 'Descargas',
  'nav.aria': 'Navegación del sitio',
  'nav.ariaMobile': 'Navegación móvil',
  'nav.home': 'Sytue One — Inicio',
  'nav.openMenu': 'Abrir el menú',
  'nav.closeMenu': 'Cerrar el menú',
  'theme.toLight': 'Cambiar a modo claro',
  'theme.toDark': 'Cambiar a modo oscuro',
  'lang.label': 'Idioma',
  'cta.start': 'Empezar gratis',
  'cta.signIn': 'Acceder',
  'cta.seeSuite': 'Ver la suite',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — Office europeo y suite de productividad soberana',
  'meta.home.description':
    'Sytue One es el office europeo 100 % en la UE: documentos, hojas de cálculo, presentaciones, PDF, correo y nube. Compatible con Word, Excel, PowerPoint y ODF.',
  'home.hero.lead': 'Tu office europeo,',
  'home.hero.accent': 'soberano y completo',
  'home.hero.subtitle':
    'Documentos, hojas de cálculo, presentaciones, PDF, correo, archivos, calendario y videollamadas: la suite ofimática europea en una sola aplicación, alojada 100 % en la UE.',
  'home.hero.note': 'Sin tarjeta. Datos en Scaleway (UE). Migración asistida.',
  'home.privacy.title': 'Tu trabajo es tuyo. Tu privacidad también.',
  'home.privacy.body': 'No vendemos tus datos ni los usamos para crear perfiles publicitarios.',
  'home.privacy.anonymity':
    'Sytue Analytics protege tu privacidad con estadísticas agregadas, sin cookies de seguimiento y con identificadores de visita seudónimos que cambian a diario y están separados por sitio.',
  'home.privacy.account':
    'Para usar la suite necesitamos datos de cuenta y registros de acceso que nos permitan prestar el servicio y mantenerlo seguro.',
  'home.privacy.link': 'Cómo protegemos tu privacidad',
  'home.stats.aria': 'Huella europea',
  'home.stats.regions': 'Regiones UE (fr-par · nl-ams · on-premise Madrid)',
  'home.stats.apps': 'Aplicaciones con una sola identidad',
  'home.stats.standards': 'Estándares abiertos: OIDC, JMAP, CalDAV, CardDAV y WebDAV',
  'home.products.title': 'Una suite, una experiencia',
  'home.products.subtitle':
    'Cada producto comparte diseño, identidad y shell. Se ven y se comportan como una sola aplicación.',
  'home.integration.title': 'La integración que se le supone a una suite',
  'home.integration.subtitle':
    'Un alta da acceso a todo. Aprovisionamiento automático (SCIM) desde Sytue ID.',
  'home.integration.sso.title': 'Inicio de sesión único',
  'home.integration.sso.body': 'Una identidad (Sytue ID) para toda la suite. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Shell común',
  'home.integration.shell.body':
    'Topbar, conmutador de apps, búsqueda y notificaciones globales en cada producto.',
  'home.integration.cross.title': 'Acciones cruzadas',
  'home.integration.cross.body':
    'Adjunta desde Drive en Mail, convierte un correo en un evento de Calendar y compártelo en Rooms sin salir del flujo.',
  'home.sovereignty.title': 'Soberanía, de verdad',
  'home.sovereignty.body':
    'No es una promesa de marketing: es la arquitectura. La infraestructura vive solo en regiones europeas y todo se construye sobre protocolos abiertos y auditables, sin puertas traseras.',
  'home.sovereignty.link': 'Por qué estándares abiertos',
  'home.sovereignty.eu.title': '100 % en la UE',
  'home.sovereignty.eu.body':
    'Toda la infraestructura en la UE: Scaleway (fr-par / nl-ams) y una zona on-premise en Madrid. Sin proveedores estadounidenses para datos personales.',
  'home.sovereignty.gdpr.title': 'Cumplimiento RGPD',
  'home.sovereignty.gdpr.body':
    'DPA, registro de actividades, runbook de derechos (DSR) y retención. Cifrado en tránsito (TLS 1.3), en reposo y bóveda post-cuántica opcional de extremo a extremo.',
  'home.sovereignty.lockin.title': 'Sin dependencia',
  'home.sovereignty.lockin.body':
    'Construido sobre estándares abiertos: OIDC, JMAP, CalDAV, CardDAV y WebDAV. Tus datos, siempre portables.',
  'home.standards.overline': 'Obra original de Sytue',
  'home.standards.title': 'Construido sobre estándares abiertos',
  'home.standards.body':
    'Cada producto de Sytue es obra original, escrita en Go y Astro + Preact sobre protocolos abiertos (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Sin motores de terceros: tus datos son portables y tu suite, soberana.',
  'home.cta.title': 'Recupera el control de tu trabajo',
  'home.cta.body':
    'Empieza con tu organización hoy. Migración asistida desde Google Workspace o Microsoft 365.',
  'home.cta.primary': 'Crear mi organización',
  'home.cta.secondary': 'Hablar con ventas',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Descubrir',
  'product.mail.blurb': 'Correo privado y europeo sobre JMAP, sin rastreadores ni publicidad.',
  'product.drive.blurb': 'Archivos y colaboración, con la marca de tu organización.',
  'product.docs.blurb':
    'Documentos colaborativos con estilos, dibujos, referencias y exportación a PDF.',
  'product.calendar.blurb': 'Calendario CalDAV integrado con el resto de la suite.',
  'product.contacts.blurb': 'Contactos CardDAV, compartidos en tu organización.',
  'product.notes.blurb':
    'Cuadernos, diario, tareas y dibujo con lápiz, cifrados y listos sin conexión.',
  'product.photos.blurb': 'Galería y editor de imágenes no destructivo con capas y vectores.',
  'product.rooms.blurb': 'Canales cifrados, mensajes y videollamadas de equipo en un solo sitio.',
  'product.cast.blurb': 'Vídeo bajo demanda y directo: sube, emite y comparte, en la UE.',
  'product.pages.blurb':
    'Webs y tiendas de tu empresa, diseñadas a tu medida y publicadas en la UE.',
  'product.bases.blurb': 'Informes interactivos, datos externos y tablas colaborativas, en la UE.',
  'product.cloud.blurb': 'Plataforma de despliegue y datos gestionados, en la UE.',
  'product.id.blurb': 'Una identidad única (SSO + MFA) con Sytue ID.',
  'product.one.blurb':
    'Tu portada de la suite: aplicaciones, accesos rápidos, actividad reciente y avisos.',
  'product.sheets.blurb':
    'Hojas de cálculo con fórmulas, datos externos y gráficos, editadas a varias manos.',
  'product.slides.blurb': 'Presentaciones con tu marca, temas y vista del moderador.',
  'product.pdf.blurb': 'Lee, anota, firma y ordena tus PDF sin que salgan de Europa.',
  'product.console.blurb':
    'Administración de la organización: personas, acceso, cumplimiento y auditoría.',
  'product.erp.blurb':
    'Veinticuatro módulos y un libro por partida doble que la base de datos no deja descuadrar.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'Toda la suite',
  'productPage.features': 'Todo lo que hace {name}',
  'productPage.featuresPlanned': 'Lo que hará {name}',
  'productPage.builtOn': 'Construido sobre {standard}',
  'productPage.fromScratch':
    'El editor de Docus, Calcus, Diapos y CertiPDF está escrito desde cero: motor propio de Sytue, no una integración de terceros.',
  'productPage.shot': 'La pantalla principal de {name}, tal cual se ve al entrar.',
  'productPage.shotFeatures': '{name} en marcha, con sus funciones a la vista.',
  'productPage.open': 'Abrir {name}',
  'productPage.enDesarrollo': 'Este producto está en desarrollo: todavía no está disponible.',
  'productPage.included':
    'Incluido en Sytue One: una sola identidad (Sytue ID) y un alta dan acceso a todos los productos. Datos 100 % en la UE (Scaleway) y portables sobre estándares abiertos.',
  'product.mail.tagline': 'Correo privado y europeo, sin rastreadores ni publicidad.',
  'product.mail.standard': 'JMAP (estándar abierto)',
  'product.mail.p1':
    'Bandeja rápida con hilos, etiquetas, filtros, posponer y búsquedas guardadas.',
  'product.mail.p2': 'Conecta cuentas externas (Gmail, Outlook, Yahoo, iCloud, IMAP y POP3).',
  'product.mail.p3': 'Bóveda post-cuántica opcional, adjuntos desde Drive y enlace con Calendar.',
  'product.mail.p4':
    'Cifrado en tránsito (TLS 1.3). La infraestructura de Sytue está en la UE. Los servicios externos siguen la ubicación de su proveedor.',
  'product.drive.tagline': 'Tus archivos y tu colaboración, con la marca de tu organización.',
  'product.drive.standard': 'WebDAV (estándar abierto)',
  'product.drive.p1': 'Sube, organiza y comparte con enlaces controlados (permiso y caducidad).',
  'product.drive.p2': 'Bóveda cifrada post-cuántica en el cliente, abierta con tu Sytue ID.',
  'product.drive.p3':
    'Conecta tu almacenamiento externo: Google Drive, OneDrive, S3, WebDAV o tu NAS.',
  'product.drive.p4':
    'Almacenamiento S3 en regiones europeas, con visores integrados y herramientas PDF.',
  'product.docs.tagline':
    'Documentos con edición colaborativa en tiempo real, maquetación completa y formatos abiertos.',
  'product.docs.standard': 'Formato ODF/OOXML y edición colaborativa en tiempo real',
  'product.docs.p1':
    'Escribe a varias manos, con presencia, comentarios en hilo y control de cambios.',
  'product.docs.p2': 'Estilos propios, secciones de página, ecuaciones, dibujos y referencias.',
  'product.docs.p3': 'Plantillas de organización, temas de marca y exportación accesible PDF/UA-1.',
  'product.docs.p4': 'Abre ficheros de Word y OpenDocument; todo guardado en tu Drive europeo.',
  'product.calendar.tagline': 'Tu calendario, integrado con el resto de la suite.',
  'product.calendar.standard': 'CalDAV (estándar abierto)',
  'product.calendar.p1':
    'Vistas de día, varios días, semana, mes y agenda con segunda zona horaria.',
  'product.calendar.p2':
    'Eventos recurrentes, aviso de choques, disponibilidad compartida y recordatorios nativos.',
  'product.calendar.p3': 'Crea eventos desde un correo de Mail o desde una nota.',
  'product.calendar.p4': 'Compatible con cualquier cliente CalDAV.',
  'product.contacts.tagline': 'Los contactos de tu organización, compartidos y portables.',
  'product.contacts.standard': 'CardDAV (estándar abierto)',
  'product.contacts.p1': 'Libreta compartida en tu organización, con interacciones recientes.',
  'product.contacts.p2': 'Importa y exporta en vCard y CSV.',
  'product.contacts.p3': 'Fusiona duplicados sin perder datos y detecta fichas incompletas.',
  'product.contacts.p4': 'Compatible con cualquier cliente CardDAV.',
  'product.notes.tagline': 'Todo lo que quieres conservar, en un sitio y en tus manos.',
  'product.notes.standard': 'Modelo propio sobre estándares abiertos (API REST propia)',
  'product.notes.p1':
    'Cuadernos anidados, diario, tareas unificadas y vistas libre, en columnas o en lista.',
  'product.notes.p2':
    'Editor de bloques, dibujo con lápiz y enlaces a Drive, Docus, Calendar, Rooms y otras notas.',
  'product.notes.p3': 'Cifrado extremo a extremo: la clave no sale nunca de tu dispositivo.',
  'product.notes.p4':
    'Captura sin conexión y control total sobre qué entra en la búsqueda de la suite.',
  'product.rooms.tagline': 'Canales, mensajes y videollamadas de equipo, unificados.',
  'product.rooms.standard':
    'Mensajería cifrada extremo a extremo (Matrix) y llamadas WebRTC (LiveKit)',
  'product.rooms.p1':
    'Canales cifrados extremo a extremo, mensajes directos y chats entre organizaciones.',
  'product.rooms.p2': 'Videollamada y mensajes de voz integrados en cada canal.',
  'product.rooms.p3': 'Menciones, recordatorios, respuestas guardadas y notificaciones unificadas.',
  'product.rooms.p4':
    'Historial buscable, lectura sin conexión e integración con Drive en toda Sytue One.',
  'product.cloud.p4': 'Dominios propios con TLS automático.',
  'product.cloud.p3': 'Almacenamiento S3 y funciones gestionadas.',
  'product.cloud.p2': 'Base de datos Postgres con API REST automática.',
  'product.cloud.p1': 'Preview por cada PR y rollback instantáneo.',
  'product.cloud.standard': 'PaaS Kubernetes-native',
  'product.cloud.tagline': 'Tu código desplegado y tus datos gestionados, en la Unión Europea.',
  'product.id.tagline': 'Una identidad para toda la suite. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (estándar abierto)',
  'product.id.p1': 'Inicio de sesión único en todos los productos: abre también la bóveda cifrada.',
  'product.id.p2': 'Llaves de acceso (WebAuthn), MFA por TOTP y acceso con móvil verificado.',
  'product.id.p3': 'Aprovisionamiento automático (SCIM) y federación SAML desde tu directorio.',
  'product.id.p4':
    'Perfil, sesiones, copia de datos en autoservicio y control de cuenta en un solo sitio.',
  'product.one.tagline': 'Todo Sytue One a un clic, desde la misma puerta.',
  'product.one.standard': 'Un solo inicio de sesión (Sytue ID) para toda la suite',
  'product.one.p1':
    'Lanzador personalizable con tus apps, avisos sin leer y herramientas conectadas.',
  'product.one.p2': 'Búsqueda y paleta de órdenes en toda la suite (⌘K) con filtros y calculadora.',
  'product.one.p3':
    'Reuniones de hoy con acceso directo, correo sin leer, relojes del mundo, cuota y lo reciente.',
  'product.one.p4':
    'Aplicaciones nativas de escritorio y móvil que funcionan también sin cuenta ni red.',
  'product.sheets.tagline': 'Números que se entienden, en una hoja que trabaja contigo.',
  'product.sheets.standard': 'Formato ODF/OOXML y edición colaborativa en tiempo real',
  'product.sheets.p1':
    'Más de 850 fórmulas, administrador de nombres, análisis rápido y auditoría.',
  'product.sheets.p2': 'Trae y transforma datos externos desde bases SQL, API y Sytue Dashboards.',
  'product.sheets.p3':
    'Tablas dinámicas avanzadas, escalas de tiempo, segmentaciones y más de 15 tipos de gráfico.',
  'product.sheets.p4': 'Exporta a ODS, XLSX y PDF; abre ficheros de Excel.',
  'product.slides.tagline': 'Cuenta la historia; la diapositiva acompaña.',
  'product.slides.standard': 'Formato ODF/OOXML y edición colaborativa en tiempo real',
  'product.slides.p1': 'Temas, disposiciones y patrón propios con la identidad de tu organización.',
  'product.slides.p2':
    'Vista del moderador con notas, puntero láser, lápiz en directo y emisión con Cast.',
  'product.slides.p3':
    '62 formas, combinación vectorial, efectos, gráficos, SmartArt y ecuaciones.',
  'product.slides.p4': 'Exporta a ODP, PPTX y PDF; abre ficheros de PowerPoint.',
  'product.pdf.tagline': 'El PDF, de principio a fin, en tu navegador y en las apps nativas.',
  'product.pdf.standard': 'PDF (ISO 32000) con anotaciones, formularios y firma eIDAS',
  'product.pdf.p1': 'Lee a gusto, resalta, comenta, dibuja, mide y compara documentos.',
  'product.pdf.p2': 'Firma con tu certificado, pide firmas fuera y comprueba su revocación.',
  'product.pdf.p3':
    'Organizador visual de páginas: combinar, dividir, intercalar, folleto, recortar y marcas de agua.',
  'product.pdf.p4':
    'Formularios, censura definitiva, OCR, contraseñas y soporte completo en la bóveda.',
  'product.console.tagline': 'Gobierna la suite sin salir de una pantalla.',
  'product.console.standard': 'SCIM, SAML y OpenID Connect (estándares abiertos)',
  'product.console.p1':
    'Personas, grupos estáticos y dinámicos, roles y permisos por módulo del ERP.',
  'product.console.p2': 'SSO con tu proveedor, aprovisionamiento SCIM y reglas de acceso externo.',
  'product.console.p3':
    'Reglas de acceso condicional, dispositivos de confianza y acceso privilegiado con aprobación.',
  'product.console.p4': 'Registro RGPD, retenciones legales y auditoría exportable a tu SIEM.',
  'product.erp.tagline': 'El ERP entero, y el catálogo de modelos es un fichero de datos.',
  'product.erp.standard': 'Partida doble, catálogo de modelos en JSON y una sola API REST',
  'product.erp.p1':
    'Veinticuatro módulos y treinta y seis modelos: contactos, ventas, compras, inventario, fabricación, facturación, contabilidad, proyectos y RRHH.',
  'product.erp.p2':
    'VERI*FACTU encadenado, factura electrónica Facturae y UBL, banca Norma 43 y TPV integrado.',
  'product.erp.p3':
    'El dinero va en céntimos enteros, nunca en coma flotante, y el cuadre lo impone la base de datos.',
  'product.erp.p4':
    'Lo asentado no se toca: se corrige con otro asiento, que es lo que separa un libro de una hoja de cálculo.',
  'product.one.f1':
    'Lanzador personalizable con las apps de la suite (ordenar, ocultar y avisos sin leer) y las de terceros que tu organización conecta.',
  'product.one.f2':
    'Accesos rápidos: escribir un correo, nuevo documento, subir a Drive, crear evento, contacto, nota o canal.',
  'product.one.f3':
    'Portada con acceso a reuniones, cuenta atrás, agenda de mañana y la semana, correo sin leer, relojes del mundo y espacio usado.',
  'product.one.f4':
    'Búsqueda global y paleta de órdenes (⌘K o Ctrl+K) con filtros por app y fecha, búsquedas recientes, comandos del portal y calculadora.',
  'product.one.f5':
    'Reciente en toda la suite con fijar y quitar, además de búsqueda y filtros en Actividad.',
  'product.one.f6':
    'Centro de notificaciones compartido entre tus organizaciones, con búsqueda, agrupación de repetidos, marcado en lote y estado con caducidad.',
  'product.one.f7':
    'Asistente «Trae tus datos» para importar correo, archivos, agenda y contactos desde Google Workspace o Microsoft 365.',
  'product.one.f8':
    'Un solo inicio de sesión desbloquea la bóveda post-cuántica en Drive, Mail, Photos, Notepads y Rooms.',
  'product.one.f9':
    'Conecta tus dispositivos: perfil para iPhone y Mac, Android y escritorio, en dos pasos.',
  'product.one.f10':
    'Aplicaciones nativas de escritorio y móvil con widgets interactivos del sistema, actualizaciones automáticas y uso completo sin cuenta.',
  'product.one.f11': 'Asistente de bienvenida que deja la organización lista sin manuales.',
  'product.mail.f1':
    'Hilos de conversación con lectura, respuesta, reenvío como adjunto, búsqueda en el hilo e impresión completa.',
  'product.mail.f2':
    'Carpetas, etiquetas de color, remitentes importantes, búsquedas recientes y guardadas, y operadores (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Reglas automáticas al llegar o sobre el correo existente, posponer, silenciar hilos, fijar conversaciones y recordatorios si no hay respuesta.',
  'product.mail.f4':
    'Envío programado (con opción de enviar ahora), «Deshacer envío», enviar y archivar, y redacción en cola sin conexión.',
  'product.mail.f5':
    'Varias firmas, plantillas de respuesta guardadas, alias de dirección y respuesta automática de vacaciones.',
  'product.mail.f6': 'Buzones compartidos y delegados con permisos de lectura y envío.',
  'product.mail.f7':
    'Redactor enriquecido con adjuntos desde Drive sin duplicar ficheros, reducción de fotos, arrastrar ficheros y aviso de direcciones externas.',
  'product.mail.f8':
    'Contenido remoto bloqueado por defecto, contador de rastreadores, aviso de enlaces engañosos y baja en un clic de listas de correo.',
  'product.mail.f9':
    'Verificación del remitente (SPF, DKIM y DMARC) y correo firmado (PGP y S/MIME) señalados; vista de cabeceras y original (.eml).',
  'product.mail.f10':
    'Buzón opcional en la bóveda post-cuántica con operadores de búsqueda, reglas e integración con Drive.',
  'product.mail.f11':
    'Cuentas externas dentro de Mail: conecta Gmail, Outlook, Yahoo, iCloud, IMAP y POP3 junto a tu buzón de Sytue.',
  'product.mail.f12':
    'Acceso también desde Thunderbird, Outlook, Apple Mail o el móvil, con contraseñas de aplicación.',
  'product.mail.f13':
    'Vista previa de adjuntos sin bajarlos, descarga de todos los adjuntos en ZIP y copia en un clic de códigos de verificación.',
  'product.mail.f14':
    'Direcciones en fichas con Contacts a un clic, paso automático a CCO con muchas personas y aviso si dices «adjunto» sin adjuntar.',
  'product.mail.f15':
    'Orden de la bandeja: limpia lo de un remitente, consulta qué ocupa más y mueve o descarga en lote.',
  'product.mail.f16':
    'Reglas desde el propio correo, vaciar la papelera de un golpe, lista compacta y atajos de teclado con «?».',
  'product.drive.f1':
    'Mi unidad, unidades de equipo, compartido conmigo, carpetas fijadas, recientes, favoritos y papelera con buscador y restauración en lote.',
  'product.drive.f2':
    'Sube arrastrando o pegando, aviso de nombre repetido, cancelar subidas, deshacer mover y renombrar, y acciones en lote.',
  'product.drive.f3':
    'Enlaces de compartición con dos niveles (mirar o editar), contraseña y caducidad, más etiquetas de confidencialidad que impiden enlaces públicos.',
  'product.drive.f4': 'Historial de versiones con restauración y comparación entre versiones.',
  'product.drive.f5':
    'Visores integrados sin descargar: imágenes con zoom, giro y pase, Markdown con formato, CSV como tabla, PDF y abrir o extraer ZIP.',
  'product.drive.f6':
    'Crea y edita ficheros de texto directamente, o abre documentos de oficina en Docus, Calcus, Diapos y CertiPDF.',
  'product.drive.f7':
    'Organiza páginas de un PDF desde Drive: elegir, ordenar, quitar, girar, numerar, marca de agua, encabezados y pies.',
  'product.drive.f8':
    'Bóveda cifrada post-cuántica en el cliente (age-MLKEM768-X25519), desbloqueada con Sytue ID y compartida por toda la suite.',
  'product.drive.f9':
    'Conecta tu propio almacenamiento: Google Drive, Microsoft OneDrive, buckets S3, WebDAV o un NAS local por túnel de Sytue.',
  'product.drive.f10':
    'Gestión del espacio: filtrar por tipo, tamaño de carpeta, buscador de duplicados, qué ocupa más y listado en CSV.',
  'product.drive.f11':
    'Comparte a un canal de Rooms, adjunta a Mail sin duplicar el archivo o sube una copia de un vídeo a Sytue Cast.',
  'product.drive.f12':
    'Acceso WebDAV y cliente nativo de escritorio integrado en el gestor de archivos del sistema.',
  'product.drive.f13': 'Almacenamiento S3 en regiones europeas, con la cuota siempre visible.',
  'product.drive.f14': 'Cola sin conexión en la app nativa y búsqueda desde toda la suite.',
  'product.docs.f1':
    'Edición colaborativa en tiempo real con presencia, panel de Actividad y llamadas directas desde el documento.',
  'product.docs.f2':
    'Cinta por pestañas: Inicio, Insertar, Disposición, Referencias, Correspondencia y Revisión.',
  'product.docs.f3':
    'Estilos propios de párrafo y carácter, versalitas, espaciado entre letras, bordes y sombreado, estilos de subrayado, tachado doble y efectos de texto.',
  'product.docs.f4':
    'Maquetación completa: secciones con su papel, márgenes y encabezados (primera página y pares), portadas prediseñadas, letra capital, números de línea, guiones automáticos y marcas invisibles (¶).',
  'product.docs.f5':
    'Editor vectorial de dibujos, 62 formas de Office (28 con tiradores amarillos y degradados), SmartArt, gráficos, cuadros de texto con ajuste y brillo/contraste/recolorear en imágenes.',
  'product.docs.f6':
    'Tablas con galería de 24 estilos, ordenación, conversión de texto a tabla y viceversa, e inserción de informes de Power BI.',
  'product.docs.f7':
    'Editor de ecuaciones, marcadores, enlaces internos, esquema plegable, índices de contenido, ilustraciones y tablas, notas al pie y citas en MLA, Chicago, ISO 690 e IEEE.',
  'product.docs.f8': 'Correspondencia: combinación de datos para cartas, sobres y etiquetas.',
  'product.docs.f9':
    'Comentarios en hilo, control de cambios, comparación de dos versiones y secciones protegidas por persona.',
  'product.docs.f10':
    'Escritura y accesibilidad: buscar y reemplazar con expresiones regulares, autocorrección, objetivo de palabras, legibilidad, modo concentración, leer en voz alta y comprobador de accesibilidad.',
  'product.docs.f11':
    'Plantillas de organización con versiones, bloques reutilizables, temas de marca actualizables en un clic y enlaces públicos con contraseña y caducidad.',
  'product.docs.f12':
    'Asistente de IA opcional para reescribir, traducir o resumir, solo si tu organización lo activa.',
  'product.docs.f13':
    'Exporta a ODT, DOCX, PDF/UA-1 accesible, HTML y Markdown; abre ficheros de Word y OpenDocument desde Drive.',
  'product.docs.f14':
    'Encabezados, pies de página, numeración personalizada, símbolos y marcas de agua.',
  'product.docs.f15':
    'Guardado automático en tu Drive europeo, con historial completo de versiones.',
  'product.sheets.f1':
    'Más de 850 fórmulas con ayuda contextual, recálculo instantáneo y administrador de nombres por libro o por hoja.',
  'product.sheets.f2':
    'Auditoría de fórmulas: mostrar fórmulas, rastrear precedentes y dependientes, evaluar paso a paso, ventana de inspección, paneles divididos e ir a especial.',
  'product.sheets.f3':
    'Formato: estilos de celda, formato condicional (medias, fechas, iconos, barras), subrayado doble y de contabilidad, rotación, reducir hasta ajustar y formatos por región.',
  'product.sheets.f4':
    'Herramientas de datos: Análisis rápido (Ctrl+Q), relleno rápido por ejemplos, series, hoja de previsión, consolidar rangos, estadísticas de columna, casillas y validación.',
  'product.sheets.f5':
    'Vistas de filtro personales con nombre, filtro avanzado con criterios, ordenación múltiple y ordenar o filtrar por color o icono.',
  'product.sheets.f6':
    'Gráficos: cascada, histograma, Pareto, embudo, cajas, treemap, solar, burbujas, bolsa, gráfico dinámico, minigráficos, tendencias, barras de error y eje secundario.',
  'product.sheets.f7':
    'Tablas dinámicas con campos y elementos calculados, agrupación, diferencias, puestos, escalas de tiempo, segmentaciones y detalle de casilla.',
  'product.sheets.f8':
    'Datos externos: trae, transforma por pasos y actualiza datos de PostgreSQL, MySQL, MariaDB, SQL Server, API REST y Sytue Dashboards.',
  'product.sheets.f9':
    'Solver para encontrar el valor que cumple un objetivo, además de scripts y macros.',
  'product.sheets.f10':
    'Formas e imágenes en la hoja: 62 formas de Office con tiradores amarillos, degradados, reflejo, resplandor, bisel y correcciones de imagen.',
  'product.sheets.f11':
    'Hojas protegidas con rangos editables por persona, comentarios anclados a celdas y colaboración en tiempo real con presencia.',
  'product.sheets.f12':
    'Configuración de impresión: área de impresión, filas o columnas de título repetidas, márgenes, papel y ajuste a páginas.',
  'product.sheets.f13':
    'Búsqueda en todo el libro, resaltado de fila y columna activas y ocultar o mostrar hojas.',
  'product.sheets.f14': 'Exporta a ODS, XLSX y PDF; abre ficheros de Excel y Calc desde Drive.',
  'product.slides.f1':
    'Temas y paletas propios con la marca de tu organización, disposiciones personalizadas, edición del patrón y avisos de contraste.',
  'product.slides.f2':
    '62 formas de Office con tiradores amarillos, combinar formas y dibujo a mano, degradados, SmartArt, gráficos, conectores y ecuaciones.',
  'product.slides.f3':
    'Efectos en formas, imágenes y texto: sombra exterior e interior, resplandor, bordes suaves, reflejo, bisel, efectos de texto, recorte/reemplazo y brillo/contraste/recolorear.',
  'product.slides.f4':
    'Galería de 24 estilos de tabla, secciones con nombre en el carril, vista de esquema y reutilización de diapositivas de otras presentaciones.',
  'product.slides.f5':
    'Vídeo y audio embebidos con recorte integrado, subtítulos WebVTT en varios idiomas y narración por diapositiva.',
  'product.slides.f6':
    'Presentación a pantalla completa con vista del moderador, pausa de cronómetro, puntero láser (L), lápiz y borrador (D/E) y cuadrícula (G).',
  'product.slides.f7':
    'Presentaciones personalizadas, ensayo de intervalos, animaciones y transiciones (barrer, cubrir, descubrir, dividir, caja) con duración y retardo.',
  'product.slides.f8':
    'Presenta en directo a través de Sytue Cast, programando la emisión y sincronizando la diapositiva en curso.',
  'product.slides.f9':
    'Colaboración en tiempo real con presencia, comentarios anclados a la diapositiva, deshacer/rehacer global y llamadas desde la presentación.',
  'product.slides.f10':
    'Protege diapositivas, objetos o el patrón contra cambios, con o sin contraseña.',
  'product.slides.f11':
    'Comprobador de accesibilidad incluido el patrón, buscar y reemplazar en las notas e impresión de varias diapositivas o notas por página.',
  'product.slides.f12':
    'Exporta a ODP, PPTX y PDF; abre ficheros de PowerPoint e Impress desde Drive.',
  'product.slides.f13': 'Guardado automático con historial completo de versiones.',
  'product.pdf.f1':
    'Visor rápido con índice, miniaturas, búsqueda resaltada, volver al punto anterior, retomar donde lo dejaste, papel nocturno y sepia, desplazamiento automático y modo presentación.',
  'product.pdf.f2':
    'Anotaciones: resaltar, subrayar, tachar, comentarios en hilo, dibujo a mano, formas, flechas, sellos propios y controles de color, relleno y opacidad.',
  'product.pdf.f3':
    'Cuadros de texto, medidas de distancia y área, recortes de zona y extracción de imágenes.',
  'product.pdf.f4': 'Formularios: rellena los campos existentes o crea y edita los tuyos.',
  'product.pdf.f5':
    'Firma digital: firma con el certificado de tu sistema (incluido sello cualificado) y pide firmas a personas de dentro o fuera de tu organización.',
  'product.pdf.f6':
    'Panel de verificación de firmas con comprobación opcional de revocación (OCSP/CRL) y lista de confianza de la UE.',
  'product.pdf.f7': 'Censura definitiva: lo marcado desaparece del fichero, no solo de la vista.',
  'product.pdf.f8':
    'Organizador visual de páginas: combinar, dividir en ficheros, extraer, eliminar, reordenar, girar, intercalar, partir páginas dobles, varias por hoja y folleto.',
  'product.pdf.f9':
    'Recorte visual o eliminación automática de márgenes blancos, numeración (también Bates), encabezados, pies, marcas de agua, fondos y metadatos editables.',
  'product.pdf.f10':
    'Comparación lado a lado de dos PDF e impresión selectiva de páginas concretas.',
  'product.pdf.f11':
    'Capa de texto OCR para buscar en documentos escaneados (cuando tu organización activa Sytue AI).',
  'product.pdf.f12': 'Documentos protegidos con contraseña y permisos granulares.',
  'product.pdf.f13': 'Lectura en voz alta con controles de voz y deshacer los últimos cambios.',
  'product.pdf.f14':
    'Soporte completo en el dispositivo para PDF de tu bóveda cifrada de Drive: proteger, censurar, firmar, comparar y certificar sin salir del equipo.',
  'product.calendar.f1':
    'Vistas de mes, semana, 2 a 6 días, día y agenda, con puntos de eventos en el mini-mes, «Hoy», formato 12/24 h, primer día configurable y actualización automática.',
  'product.calendar.f2': 'Segunda zona horaria visible junto a tu horario principal.',
  'product.calendar.f3':
    'Repetición flexible (diaria, semanal, mensual cada N o por posición en el mes); edita solo este, este y los siguientes, o todos.',
  'product.calendar.f4':
    'Recordatorios con posponer, botón directo «Unirse a la reunión» y avisos nativos del sistema que suenan incluso con la app cerrada (también en calendarios compartidos).',
  'product.calendar.f5':
    'Invitaciones con respuesta (asistiré, quizá, no), pegar varias direcciones con sugerencias de Contacts y ocultar lo rechazado.',
  'product.calendar.f6':
    '«Buscar un hueco» libre entre las personas invitadas, estado disponible/ocupado, aviso de choques y disponibilidad compartible.',
  'product.calendar.f7': 'Salas y recursos reservables con disponibilidad en directo.',
  'product.calendar.f8':
    'Calendarios compartidos con permisos, conjuntos de calendarios, calendario por defecto y calendarios compartidos contigo.',
  'product.calendar.f9':
    'Suscripción a calendarios externos (ICS), importación de ficheros .ics, varios calendarios con color y color por evento.',
  'product.calendar.f10':
    'Plantillas de evento, creación rápida, duraciones rápidas, enlaces pulsables y crear eventos desde Mail o Notepads.',
  'product.calendar.f11':
    'Duplica un evento o cópialo a otro día o calendario, y expórtalo como .ics o al calendario de tu sistema.',
  'product.calendar.f12': 'Imprime tu agenda o guárdala en PDF.',
  'product.calendar.f13':
    'Compatible con cualquier cliente CalDAV: Apple Calendar, Thunderbird y más.',
  'product.calendar.f14':
    'Cola sin conexión y widgets nativos de calendario en escritorio y móvil.',
  'product.contacts.f1':
    'Libretas de direcciones, incluida la compartida de tu organización y agrupación por organización.',
  'product.contacts.f2':
    'Ficha completa: teléfonos, correos, direcciones, organización, cumpleaños, aniversarios, notas rápidas con fecha, relaciones y foto.',
  'product.contacts.f3':
    'Panel de interacciones recientes con los últimos correos y eventos de Calendar con esa persona, y colegas de la misma organización.',
  'product.contacts.f4':
    'Etiquetas (creables al vuelo al etiquetar), favoritos y contactos vistos recientemente.',
  'product.contacts.f5':
    'Detección y fusión de duplicados sin perder datos, aviso de «ya existe» al crear y filtro de fichas incompletas.',
  'product.contacts.f6':
    'Importa y exporta vCard y CSV; duplica, copia la ficha o su enlace, comparte por correo o exporta un contacto suelto.',
  'product.contacts.f7':
    'Acciones en lote: copiar correos, ver teléfonos o crear una reunión con la selección, además de papelera con recuperación.',
  'product.contacts.f8':
    'Búsqueda instantánea con operadores, ordenación por apellido y autocompletado al escribir en Mail y Calendar.',
  'product.contacts.f9': 'Compatible con cualquier cliente CardDAV.',
  'product.contacts.f10':
    'Próximos cumpleaños y aniversarios de tu libreta, con adición en un clic al calendario.',
  'product.contacts.f11':
    'Crea una reunión, envía un SMS o copia un correo electrónico sin salir de la ficha.',
  'product.contacts.f12': 'Relaciones pulsables que abren directamente la ficha vinculada.',
  'product.contacts.f13':
    'Disponible sin conexión en escritorio y móvil, con sincronización opcional.',
  'product.notes.f1':
    'Cuadernos anidados con icono, color, favoritos y archivo; cuatro vistas: lienzo libre, columnas, lista y tablero por etiqueta.',
  'product.notes.f2':
    'Diario con vistas de día, semana y mes, «Este día» de años anteriores, agenda de Calendar integrada y sintaxis de captura rápida.',
  'product.notes.f3':
    'Vista unificada de Tareas de todos los cuadernos (pendientes, completadas, canceladas, posponer y arrastrar subtareas) y recordatorios repetitivos que avisan con la app cerrada.',
  'product.notes.f4':
    'Editor de bloques con menús «/» y «+»: paneles, secciones plegables, estados, decisiones, fechas, columnas, código con resaltado, imágenes y archivos.',
  'product.notes.f5':
    'Dibujo a mano alzada dentro de cualquier nota con Apple Pencil, S Pen y otros lápices (presión, goma y doble toque), guardado en PNG con trazos editables.',
  'product.notes.f6':
    'Doce tipos de nota: texto, tareas, enlaces, color, imagen y referencias vivas a Drive, Docus, Calendar, Rooms y otras notas.',
  'product.notes.f7':
    'Enlaces entre notas con «[[», menciones con «@», retroenlaces, Markdown en línea, cálculo rápido con «=», selector de emoji («:») y asas para mover o convertir bloques.',
  'product.notes.f8':
    'Tablas ordenables con cabeceras, fila de totales, combinar celdas y copiar o pegar CSV, además de casillas marcables sin abrir el editor.',
  'product.notes.f9':
    'Escritura sin ruido: ancho de lectura, modo concentración, objetivo de palabras, índice, tiempo de lectura, buscar y reemplazar en la nota o el cuaderno y plantillas propias.',
  'product.notes.f10':
    'Herramientas de nota: juntar notas, dividir por títulos, pasar casillas a tareas, comparar versiones, proteger notas y copiar como Markdown.',
  'product.notes.f11':
    'Visibilidad por cuaderno: privado, personal, organización o enlace público.',
  'product.notes.f12':
    'Cifrado extremo a extremo para cuadernos sensibles desbloqueado al entrar con Sytue ID, más bloqueo por inactividad: Sytue no puede leerlos.',
  'product.notes.f13':
    'Tú decides qué cuadernos entran en la búsqueda de la suite, con filtros y búsquedas recientes.',
  'product.notes.f14':
    'Exporta un cuaderno entero o una sola nota a HTML, PDF, Markdown y más; importa copias de seguridad.',
  'product.notes.f15':
    'Comparte una nota a un canal de Rooms, suelta o pega para crear notas, y mueve o duplica cuadernos.',
  'product.notes.f16': 'Captura sin conexión con cola automática y lectura de cuadernos abiertos.',
  'product.photos.tagline':
    'Tus fotos y un editor de imágenes no destructivo completo, sin salir de Europa.',
  'product.photos.standard':
    'Originales en Sytue Drive; motor de edición unificado en web y apps nativas',
  'product.photos.p1':
    'Línea de tiempo por día, mes o año, álbumes, comparación lado a lado y galería cifrada de extremo a extremo.',
  'product.photos.p2':
    'Capas no destructivas, grupos, máscaras, modos de fusión, efectos de capa, ajustes y filtros en vivo.',
  'product.photos.p3':
    'Retoque completo, licuar, pintura con pinceles propios y ABR, malla, proyección 360° y pluma vectorial.',
  'product.photos.p4':
    'La edición es una receta: el original de Drive no se toca nunca, con historial ramificado y capturas.',
  'product.photos.f1':
    'Línea de tiempo por día, mes o año con salto a fecha, rejilla justificada, selección múltiple, recuerdos, detección de repetidas y comparación de 2 a 10 fotos.',
  'product.photos.f2':
    'Álbumes (crear, renombrar, fijar, buscar, ordenar, portada), visor a pantalla completa con pase configurable, texto alternativo y álbumes sugeridos por IA opcional, y papelera con restaurar.',
  'product.photos.f3':
    'Los originales viven en tu Sytue Drive, los datos EXIF se leen en local, las fotos y álbumes cifrados extremo a extremo funcionan igual y la exportación sale a resolución completa.',
  'product.photos.f4':
    'Motor de edición no destructivo compilado una sola vez en Go para obtener los mismos píxeles en el navegador, las apps nativas y la exportación en servidor.',
  'product.photos.f5':
    'Pila completa de capas: grupos anidados, recorte a la capa inferior, opacidad, todos los modos de fusión, fusión por tonos, bloquear, enlazar, etiquetas, búsqueda, aislar, estados y 10 efectos de capa.',
  'product.photos.f6':
    'Coloca otra foto de tu galería como capa con su propia edición: mover, escalar, inclinar, girar, voltear, repetir como motivo, usar de relleno o como mapa de desplazamiento.',
  'product.photos.f7':
    'Selecciones completas: marcos, lazos libre, poligonal y magnético, varita, pincel, selección de sujeto y objeto en el dispositivo, por color, luz, canal o capa, pincel de afinar, guardar y exportar.',
  'product.photos.f8':
    'Máscaras no destructivas: pincel, degradados multiparada, luminosidad, color, canal, banda de frecuencias, forma de capa y máscaras compuestas, movibles, girables y afinables.',
  'product.photos.f9':
    'Ajustes de luz y color: exposición, niveles, curvas, tono por colores, recolorear, mezclador de canales, color selectivo, mapa de degradado, virado, punto gris, lente, normales, preajustes y tablas LUT 3D (.cube, .3dl, .csp y .look de entrada y salida).',
  'product.photos.f10':
    'Filtros en vivo: desenfoques (gaussiano, mediana, bilateral, por puntos y profundidad de campo), enfocar, detalle y ruido, polvo y rayas, tramas por espectro, iluminación, relieve, semitono, deformar, Voronoi, desplazar y fórmulas propias.',
  'product.photos.f11':
    'Retoque completo: relleno según el entorno en el dispositivo, manchas, parche, clonar y corregir (con escala, giro, volteo u origen en otra foto), dedo, aclarar y oscurecer por tonos, ojos rojos, capas de retoque y separación de frecuencias.',
  'product.photos.f12':
    'Licuar por malla: empujar, inflar, encoger, girar, turbulencia, clonar, reconstruir y congelar zonas con fuerza y perfil configurables.',
  'product.photos.f13':
    'Capas de pintura con 32 pinceles incluidos, pincel de píxel, brocha mezcladora de luz o pigmentos, sustitución de color, bote de relleno, borrador de fondo y de color, pincel de deshacer, simetría, estabilizador y dos colores.',
  'product.photos.f14':
    'Editor y biblioteca de pinceles propios por categorías: crea pinceles desde cero, una imagen o una selección, importa y exporta packs .abr, y dibuja con presión, goma y doble toque con Apple Pencil, S Pen y lápices digitales.',
  'product.photos.f15':
    'Tamaño de imagen (7 algoritmos de remuestreo, incluidos xBR y EPX para pixel art, con PPP) y tamaño de lienzo; recorte por medida, proporción, selección o fuera del marco con guías, mostrar lo recortado y enderezar por una línea.',
  'product.photos.f16':
    'Capas de geometría no destructivas: malla de deformación Bézier, perspectiva de uno y dos planos, anclas y proyección en vivo para editar superficies inclinadas o fotos de 360° de frente.',
  'product.photos.f17':
    '25 formas vectoriales paramétricas con medidas editables, códigos QR vivos, rellenos y trazos lisos o con degradado, rayas, remates, puntas, perfiles de presión y bloques de texto.',
  'product.photos.f18':
    'Herramienta Pluma y edición de nodos Bézier (de pico, suaves y automáticos), además de formas compuestas no destructivas y operaciones booleanas (sumar, restar, cruzar, excluir, dividir y fundir).',
  'product.photos.f19':
    'Reglas (con escala real), guías, columnas, márgenes, cuadrículas clásicas e isométricas, imán universal, medición de distancias, ángulos y áreas, información del puntero, muestras de color y visores en vivo (histograma, formas de onda, desfile, vectorscopio y densidad espectral).',
  'product.photos.f20':
    'Zoom, desplazamiento y giro suave del lienzo con lupa, navegador, vistas guardadas, segunda vista, cuadrícula de píxeles y cortina antes/después, más historial en árbol (guardable con la foto) y capturas.',
  'product.rooms.f1':
    'Canales públicos y privados en categorías, mensajes directos, grupos y conversaciones entre organizaciones por @usuario global.',
  'product.rooms.f2':
    'Mensajería cifrada extremo a extremo en los dispositivos mediante Matrix, desbloqueada con Sytue ID, con recuperación automática de claves y lectura sin conexión al reconectar.',
  'product.rooms.f3':
    'Hilos, reacciones, citas, menciones, fijados, guardados, respuestas guardadas, borradores, recordatorios, selección múltiple y deshacer borrado.',
  'product.rooms.f4':
    'Formato con barra «Aa» y atajos: negrita, cursiva, código, citas, listas, enlaces a #canales y direcciones web.',
  'product.rooms.f5':
    'Adjuntos, imágenes con visor de zoom, GIF y emoji propios; comparte ficheros desde Drive o guarda adjuntos cifrados directamente en Drive.',
  'product.rooms.f6':
    'Mensajes de voz, envío programado, prioridad, acuse de recibo, «visto por» y mensajes largos plegables.',
  'product.rooms.f7': 'Comandos con «/» y tarjetas: encuestas y tareas asignables.',
  'product.rooms.f8':
    'Videollamadas en el canal: cámara, pantalla, mano levantada, chat, grabación, pulsar para hablar, aviso de micrófono silenciado, atajos y duración.',
  'product.rooms.f9':
    'Reuniones programadas, enlaces para invitar y conexiones externas (incluidos enlaces de Google Meet).',
  'product.rooms.f10': 'Bots, webhooks e integraciones con otras herramientas.',
  'product.rooms.f11':
    'Ficha de persona (estado, correo, hora local, mensaje y llamada), presencia, estado personalizado, avisos por canal, vistas previas ocultas y sonido por dispositivo.',
  'product.rooms.f12':
    'Filtro de canales sin leer, vista dedicada de Menciones y salto directo a cualquier fecha.',
  'product.rooms.f13': 'Búsqueda en el historial y desde toda la suite.',
  'product.rooms.f14': 'Tiempo real por WebSocket, con reconexión rápida sin perder mensajes.',
  'product.rooms.f15':
    'Conmutador rápido de canales con Ctrl+G, marcar todo como leído y atajos de teclado con «?».',
  'product.rooms.f16': 'Apps nativas de escritorio y móvil con notificaciones del sistema.',
  'product.cast.tagline':
    'Tus vídeos y tus directos, bajo demanda y en tiempo real, sin salir de Europa.',
  'product.cast.standard':
    'Reproducción HLS en el navegador; ingesta RTMP desde cualquier programa de emisión',
  'product.cast.p1':
    'Sube un vídeo, elige las calidades de transcodificación y conviértelo a 8 formatos.',
  'product.cast.p2':
    'Emite en directo desde un programa de emisión, navegador o app, o graba y recorta sin emitir.',
  'product.cast.p3':
    'Cuatro niveles de visibilidad: público, oculto, organización o personas concretas.',
  'product.cast.p4':
    'Capítulos, subtítulos, notas con minuto, chat en directo y comentarios moderados.',
  'product.cast.f1':
    'Sube vídeos de hasta 8 GiB con cola, progreso, elección de calidades y espacio estimado, conservando siempre el original.',
  'product.cast.f2':
    'Descarga el original o convierte vídeos a MP4, WebM, MOV, MKV, GIF, MP3, M4A u Opus.',
  'product.cast.f3':
    'Reproducción adaptativa que recuerda calidad, volumen y velocidad (0,5× a 2×), imagen dentro de imagen, modo cine, temporizador de apagado y subtítulos propios.',
  'product.cast.f4':
    'Capítulos en la barra, marcas de tiempo pulsables, avance fotograma a fotograma, repetir un tramo, guardar o copiar un fotograma y compartir desde un minuto.',
  'product.cast.f5':
    'Directo desde cualquier programa de emisión por RTMP, con clave personal regenerable en cualquier momento.',
  'product.cast.f6':
    'Emite desde el navegador o la app eligiendo cámara y micrófono con medidor, o graba sin emitir y recorta antes de publicar.',
  'product.cast.f7':
    'Compartir pantalla en navegadores, escritorio y Android compatibles; las grabaciones de directos pasan a vídeos bajo demanda solas.',
  'product.cast.f8': 'Portada pública y canal indexable por organización.',
  'product.cast.f9':
    'Enlaces ocultos, vídeos solo para la organización o acceso a personas concretas por @usuario.',
  'product.cast.f10':
    'Chat en directo y comentarios en hilo con marca de tiempo (buscables y ordenables), moderados por quien publica y la administración de la organización.',
  'product.cast.f11':
    'Biblioteca personal: seguir viendo, lista «Ver después», notas privadas con minuto, editor de capítulos y gestión de vídeos en lote.',
  'product.cast.f12':
    'Reproductor incrustable personalizable y oEmbed para vídeos públicos y ocultos.',
  'product.cast.f13':
    'El almacenamiento cuenta en tu cuota de Sytue Drive; todo en la Unión Europea.',
  'product.cast.f14':
    '«Subir a Cast» desde Sytue Drive: una copia del vídeo pasa a Cast y el fichero se queda en Drive.',
  'product.pages.tagline':
    'La web de tu empresa y su tienda, diseñadas en un editor visual y publicadas sin salir de Europa.',
  'product.pages.standard':
    'HTML y CSS estáticos y accesibles, sin cookies de terceros; exportación a Astro',
  'product.pages.p1':
    'Editor visual con marcos que se adaptan solos a escritorio, tableta y móvil.',
  'product.pages.p2':
    'Más de 140 plantillas por sector, con textos de verdad y fotos de dominio público.',
  'product.pages.p3': 'Tienda con catálogo, carrito y cobro en la cuenta de tu empresa.',
  'product.pages.p4':
    'Tu dominio propio con certificado automático, o una dirección en sites.sytue.eu.',
  'product.pages.f1':
    'Editor visual por marcos con distribución automática, componentes reutilizables y secciones listas.',
  'product.pages.f2':
    'Tres puntos de corte (escritorio, tableta y móvil), cada uno con sus propios ajustes.',
  'product.pages.f3': 'Analítica de visitas sin cookies, dentro del panel del sitio.',
  'product.pages.f4':
    'Webs en varios idiomas, con direcciones por idioma, hreflang y traducción asistida por Sytue AI.',
  'product.pages.f5':
    'Imágenes desde tu equipo, Sytue Drive o Sytue Photos, con texto alternativo al insertarlas.',
  'product.pages.f6':
    'Tienda con variantes, existencias, IVA por producto y pago con Mollie, Adyen, Redsys o Stripe.',
  'product.pages.f7':
    'Pedidos con factura simplificada emitida por Sytue ERP y desistimiento desde la propia web.',
  'product.pages.f8':
    'Formularios con consentimiento, bandeja de mensajes y avisos a las personas de tu organización.',
  'product.pages.f9':
    'Versiones con nombre, vista previa con enlace secreto y vuelta a cualquier publicación anterior.',
  'product.pages.f10':
    'Exportación del código a Astro, React, Next.js y apps nativas, y del catálogo a Shopify, WooCommerce y otras plataformas.',
  'product.pages.f11':
    'Incrusta tablas de solo lectura directamente desde Sytue Dashboards con tokens revocables.',
  'product.bases.tagline':
    'Datos externos, tablas enlazadas e informes interactivos, con permisos y registro de cambios.',
  'product.bases.standard':
    'Conectores SQL, CSV y JSON abiertos; esquema y relaciones garantizados por la base de datos',
  'product.bases.p1':
    'Informes interactivos en lienzo 16:9: gráficos, tarjetas, tablas, matrices, segmentadores y filtros cruzados.',
  'product.bases.p2':
    'Alimenta tablas desde PostgreSQL, MySQL, MariaDB, SQL Server o una API, con refresco manual o programado.',
  'product.bases.p3':
    'Clientes, pedidos o existencias en tablas enlazadas con campos calculados, vistas, formularios y scripts.',
  'product.bases.p4':
    'Permisos por rol, registro de cada cambio y exportación abierta: tus datos se quedan en la UE.',
  'product.bases.f1':
    'Tablas con campos tipados (texto, número, fecha, casilla, elección única/múltiple, adjunto, valoración) y campos calculados con fórmulas.',
  'product.bases.f2':
    'Relaciones entre tablas: enlaza un pedido con su cliente y la base de datos no deja romper el vínculo.',
  'product.bases.f3':
    'Informes interactivos multipágina con editor gráfico 16:9: gráficos de columnas, barras, líneas, área, tarta, anillo y dispersión, tarjetas KPI, tablas, matrices, segmentadores y texto.',
  'product.bases.f4':
    'Cálculos agregados en el servidor sobre toda la tabla con filtrado cruzado: pulsa una barra o segmento para filtrar el resto del informe.',
  'product.bases.f5':
    'Datos externos: alimenta tablas de solo lectura desde PostgreSQL, MySQL, MariaDB, SQL Server o una API, con vista previa y refresco manual o programado.',
  'product.bases.f6':
    'Vistas guardadas en rejilla, tablero, galería y gráfico, con ordenación múltiple, filtros de fecha relativos, grupos plegables, color de fila y totales por columna.',
  'product.bases.f7':
    'Formularios públicos con campos obligatorios para recoger registros y scripts de usuario aislados para automatizar tareas.',
  'product.bases.f8':
    'Rejilla editable con teclado, acciones en lote, copiar y rellenar rangos, deshacer y rehacer, y comentarios por registro con respuestas.',
  'product.bases.f9':
    'Conexiones de solo lectura con token revocable para consultar tablas y vistas desde Sytue Calcus y Sytue Webs.',
  'product.bases.f10': 'Permisos por base y por tabla: propietario, editor, comentarista y lector.',
  'product.bases.f11':
    'Plantillas de base, duplicación de tablas, importación o adición de CSV emparejando columnas y exportación a CSV o JSON.',
  'product.bases.f12': 'Registro de cada cambio: quién, qué registro y campo, antes y después.',
  'product.cloud.f12': 'Uso, costes y facturación europea en la misma consola.',
  'product.cloud.f11': 'Personas, tokens de API y auditoría exportable.',
  'product.cloud.f10': 'Analítica web respetuosa con la privacidad, sin cookies.',
  'product.cloud.f9': 'Tareas programadas y plantillas de proyecto.',
  'product.cloud.f8': 'Terminal en el contenedor; reinicia o pausa el servicio.',
  'product.cloud.f7': 'Registros en directo, métricas y monitorización con alertas.',
  'product.cloud.f6': 'Variables de entorno y secretos por entorno.',
  'product.cloud.f5': 'Dominios propios con TLS automático; redirecciones y cabeceras.',
  'product.cloud.f4': 'Almacenamiento S3 y funciones gestionadas.',
  'product.cloud.f3': 'Bases de datos Postgres con API REST automática y editor SQL.',
  'product.cloud.f2': 'Vista previa por cada PR y vuelta atrás a cualquier despliegue en un clic.',
  'product.cloud.f1':
    'Proyectos desde tu repositorio (GitHub, GitLab o Git propio) con despliegue en cada push.',
  'product.console.f1': 'Panel con el estado de la organización y lo que merece un vistazo hoy.',
  'product.console.f2':
    'Cuentas: alta, suspensión, restablecer contraseña y MFA, sesiones, alias y buzón.',
  'product.console.f3': 'Grupos estáticos y dinámicos por reglas; roles con permisos.',
  'product.console.f4': 'Acceso privilegiado (PIM): activación temporal con aprobación.',
  'product.console.f5':
    'SSO con proveedores SAML u OIDC, con prueba de conexión; aprovisionamiento SCIM.',
  'product.console.f6': 'Reglas de acceso condicional e inventario de dispositivos de confianza.',
  'product.console.f7':
    'Integraciones: clientes OIDC, SAML y conexiones con terceros; sustitución de productos.',
  'product.console.f8': 'Traer contenido: migración desde otros proveedores.',
  'product.console.f9':
    'Editor de documentos, canales de Rooms, reglas de Rooms entre organizaciones y políticas de peticiones de firma externas.',
  'product.console.f10':
    'Gobernanza: retenciones legales, etiquetas de confidencialidad, registro RGPD y DSR, moderación de contenido y política de contraseñas.',
  'product.console.f11': 'Gestión de permisos por módulo de Sytue ERP para toda la organización.',
  'product.console.f12': 'Auditoría con exportación CSV y envío a tu SIEM; registros de servicio.',
  'product.console.f13':
    'Dominio y marca propios: logotipo de la organización, color de acento y dominio de correo.',
  'product.console.f14':
    'Revisión de acceso efectivo, procesos de baja y herramientas de cuentas en lote.',
  'product.id.f1':
    'Inicio de sesión único (OpenID Connect y OAuth 2.0 con PKCE) para la suite y tus aplicaciones.',
  'product.id.f2':
    'Entrar desbloquea la bóveda cifrada post-cuántica en Drive, Mail, Photos, Notepads y Rooms: tu clave nunca sale en claro de tu dispositivo.',
  'product.id.f3': 'Llaves de acceso (WebAuthn) y MFA por TOTP con códigos de recuperación.',
  'product.id.f4':
    'Acceso por correo, @usuario global o móvil verificado, y cambio de dirección personal conservando la anterior reservada como alias.',
  'product.id.f5': 'Contraseñas de aplicación para IMAP y clientes que no hablan OIDC.',
  'product.id.f6': 'Sesiones y dispositivos: revoca una o todas las demás.',
  'product.id.f7': 'Federación SAML con tu IdP, y Sytue como IdP SAML para otras aplicaciones.',
  'product.id.f8': 'Aprovisionamiento SCIM desde tu directorio.',
  'product.id.f9': 'Invitaciones, verificación de correo y SMS, y recuperación de contraseña.',
  'product.id.f10': 'Perfil para iPhone y Mac (.mobileconfig) en un toque.',
  'product.id.f11': 'Políticas de contraseña y reglas de acceso definidas por la organización.',
  'product.id.f12':
    'Copia de datos RGPD en autoservicio, borrado de cuenta con 30 días para deshacer, registro dinámico de clientes (DCR) y descubrimiento estándar.',
  'product.erp.f1':
    'Veinticuatro módulos y treinta y seis modelos en un solo servicio y una sola base de datos.',
  'product.erp.f2':
    'El catálogo de modelos es dato: cada módulo declara sus campos, sus estados y sus columnas de lista.',
  'product.erp.f3':
    'Un módulo nuevo es un fichero JSON — sin DDL, sin migración y sin bloquear una tabla.',
  'product.erp.f4':
    'Una sola API para los treinta y seis modelos y una interfaz con vistas guardadas, tableros Kanban, vista de calendario y columnas a medida.',
  'product.erp.f5':
    'Contabilidad por partida doble con importes en céntimos enteros; ni un decimal en coma flotante.',
  'product.erp.f6':
    'El cuadre lo comprueba la base de datos al confirmar la transacción, no el código de la aplicación.',
  'product.erp.f7':
    'Los asientos cerrados son inmutables: no se modifican, no se borran y no admiten apuntes nuevos, con cierre contable.',
  'product.erp.f8':
    'Un documento, un asiento: un reintento o dos pestañas no pueden duplicar un ingreso.',
  'product.erp.f9':
    'Facturación española y europea: cadena inalterable VERI*FACTU, factura electrónica Facturae y UBL, rectificativas, PDF y envío por correo.',
  'product.erp.f10':
    'Cartera e informes: antigüedad de cobros y pagos, recordatorios en lote, previsión de tesorería, importación bancaria Norma 43, libro mayor, sumas y saldos, resultados y balance.',
  'product.erp.f11':
    'Punto de venta (TPV) integrado: catálogo, cesta, lector de códigos de barras, cobro en efectivo o tarjeta, ventas aparcadas y cierre de caja con arqueo.',
  'product.erp.f12':
    'Permisos por módulo y acción, flujos de aprobación, conectores externos (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards y Sytue AI opcional con confirmación.',
  'product.erp.f13':
    'Los rótulos comunes están en los 26 idiomas, y un campo sin traducir impide el arranque.',
  'product.erp.f14':
    'Listados sobre índice: la primera página de veinte mil filas se sirve en menos de un milisegundo.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Descargar Sytue One — Office europeo para escritorio y móvil',
  'meta.downloads.description':
    'Descarga las apps nativas del office europeo Sytue One para Windows, macOS, Ubuntu, Linux, iOS y Android. Toda la suite ofimática en tu equipo.',
  'downloads.overline': 'Apps',
  'downloads.h1': 'Sytue One en tu equipo',
  'downloads.intro':
    'Aplicaciones de escritorio y móvil de verdad: se instalan, funcionan al 100 % sin conexión ni cuenta (conectarse a Sytue es opcional, con copia guiada de tus datos locales), avisan con el sistema y abren archivos desde tu equipo.',
  'downloads.desktop.title': 'Escritorio',
  'downloads.desktop.body':
    'Aplicaciones nativas que dibujan su interfaz directamente con la tarjeta gráfica: sin navegador dentro, arranque rápido, actualizaciones automáticas firmadas, widgets interactivos del sistema y uso completo sin conexión.',
  'downloads.apps.title': 'Solo lo que necesitas',
  'downloads.apps.body':
    'Sytue One trae la jornada entera. Si solo quieres el disco, Sytue Drive se instala por su cuenta.',
  'downloads.includes': 'Incluye:',
  'downloads.mobile.title': 'Móvil',
  'downloads.mobile.body':
    'Apps nativas de iOS y Android con modo sin conexión, widgets interactivos en la pantalla de inicio, notificaciones del sistema, soporte de Apple Pencil y S Pen y diseño adaptable a tabletas y plegables.',
  'downloads.selfhost.title': '¿Tu organización se aloja en su propio dominio?',
  'downloads.selfhost.body':
    'Las aplicaciones nativas se conectan a sytue.eu. Si tu organización tiene una instalación propia, entra con el navegador en su dominio: la suite funciona igual en la web.',
  'downloads.yourSystem': 'Tu sistema',
  'downloads.signInToGet': 'Inicia sesión para descargar',
  'downloads.direct': 'Descargar {format}',
  'downloads.checksums': 'Verificar sumas SHA-256',
  'downloads.store': 'Ver en {format}',
  'downloads.soon': 'Próximamente en {format}',
  'downloads.browser.text':
    '¿Prefieres el navegador? Toda la suite funciona igual en la web, sin instalar nada:',
  'downloads.browser.link': 'abrir Sytue One',
  'platform.macos.req': 'macOS 11 o posterior · Apple Silicon e Intel',
  'platform.windows.req': 'Windows 10 o posterior · 64 bits',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64 bits (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64 bits',
  'platform.ios.req': 'iOS 14 o posterior',
  'platform.android.req': 'Android 6.0 o posterior',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline':
    'Cada aplicación de la suite es un servicio propio, construido sobre protocolos abiertos y publicados.',
  'footer.products': 'Productos',
  'footer.resources': 'Recursos',
  'footer.legal': 'Legal',
  'footer.suite': 'La suite',
  'footer.downloads': 'Descargar las apps',
  'footer.sales': 'Hablar con ventas',
  'footer.privacy': 'Privacidad y RGPD',
  'footer.accessibility': 'Accesibilidad',
  'footer.openSource': 'Código abierto',
  'footer.legalNotice': 'Aviso legal',
  'footer.terms': 'Términos',
  'footer.copyright':
    '© {year} Sytue · Datos alojados en la UE (Scaleway fr-par / nl-ams · on-premise Madrid).',
  'footer.privacyNotice':
    'No vendemos tus datos ni los cedemos a terceros. No los usamos para perfilarte ni para publicidad, ni para entrenar o mejorar nuestros servicios o los de nadie. Van cifrados en tránsito y en reposo, y solo salen de nuestra infraestructura europea en lo imprescindible para cobrarte, para avisarte con la app cerrada (el servicio de push solo ve tu aparato y la hora, nunca el contenido) y en las integraciones que tú actives, en las que el tercero te pedirá aprobación sobre qué datos usará.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Página no encontrada — Sytue One',
  'notFound.overline': 'Error 404',
  'notFound.title': 'No encontramos esta página',
  'notFound.body': 'Puede que el enlace haya cambiado. Vuelve al inicio o explora la suite.',
  'notFound.home': 'Volver al inicio',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Aviso legal — Sytue One',
  'meta.legal.description':
    'Datos identificativos del titular de www.sytue.eu y del servicio Sytue One: Sytue Projects, S.L.',
  'aviso.title': 'Aviso legal',
  'aviso.intro':
    'En cumplimiento del artículo 10 de la Ley 34/2002, de 11 de julio, de servicios de la sociedad de la información y de comercio electrónico (LSSI), estos son los datos identificativos del titular de este sitio web y del servicio Sytue One.',
  'aviso.review.body':
    'Los datos registrales de este aviso están comprobados en el Registro Mercantil. El resto del texto está en revisión legal y puede cambiar de redacción sin que cambie lo que describe.',
  'aviso.owner.title': 'Titular',
  'aviso.owner.name': 'Denominación social',
  'aviso.owner.form': 'Forma jurídica',
  'aviso.owner.formValue': 'Sociedad de responsabilidad limitada unipersonal',
  'aviso.owner.nif': 'NIF',
  'aviso.owner.address': 'Domicilio social',
  'aviso.owner.registry': 'Inscripción registral',
  'aviso.owner.registryValue':
    'Registro Mercantil de Madrid, sección 8, hoja M-887153, inscripción 1.ª',
  'aviso.owner.email': 'Correo electrónico',
  'aviso.owner.web': 'Sitio web',
  'aviso.scope.title': 'Objeto',
  'aviso.scope.body':
    'Este sitio web informa sobre la suite Sytue One y da acceso a sus aplicaciones. El uso del servicio se rige por los Términos del servicio y el tratamiento de datos personales, por la Política de privacidad, ambos enlazados al pie de cada página.',
  'aviso.ip.title': 'Propiedad intelectual e industrial',
  'aviso.ip.body':
    'Los contenidos de este sitio (textos, diseño, código, marcas y logotipos de Sytue y Sytue One) son de Sytue Projects, S.L. o se usan con licencia. Los nombres de productos de terceros que aparecen como referencia de compatibilidad son marcas de sus titulares.',
  'aviso.liability.title': 'Responsabilidad',
  'aviso.liability.body':
    'Sytue Projects, S.L. procura que este sitio esté disponible y actualizado, sin garantizar la ausencia de interrupciones o errores. No responde de los contenidos de sitios de terceros a los que se enlaza.',
  'aviso.law.title': 'Legislación aplicable',
  'aviso.law.body':
    'Este aviso se rige por la legislación española. Si eres consumidor, conservas los derechos y el fuero que te reconoce la normativa de tu país de residencia en la Unión Europea.',
  'aviso.updated': 'Última actualización: septiembre de 2026.',
  'meta.accessibility.title': 'Declaración de accesibilidad — Sytue One',
  'meta.accessibility.description':
    'Qué tan accesibles son la suite Sytue One y esta web, qué medimos, qué falta todavía y cómo avisarnos.',
  'a11y.title': 'Declaración de accesibilidad',
  'a11y.intro':
    'Sytue quiere que cualquier persona pueda usar Sytue One y esta web, con la tecnología de apoyo que necesite. Esta declaración cubre www.sytue.eu y las aplicaciones web de la suite.',
  'a11y.standard.title': 'Norma con la que trabajamos',
  'a11y.standard.body':
    'Diseñamos y construimos siguiendo las WCAG 2.1 nivel AA, el nivel al que remiten la norma europea EN 301 549 y la Ley Europea de Accesibilidad (Directiva (UE) 2019/882).',
  'a11y.status.title': 'Situación de conformidad',
  'a11y.status.body':
    'Parcialmente conforme: la mayor parte de la suite cumple la norma y las partes que se enumeran más abajo aún no la cumplen del todo. Todavía no hemos encargado una auditoría independiente.',
  'a11y.measures.title': 'Qué hacemos para conseguirlo',
  'a11y.measures.design':
    'Un solo sistema de diseño para toda la suite: colores de texto con el contraste comprobado, anillo de foco visible en todos los controles y manejo por teclado de menús, diálogos y listas.',
  'a11y.measures.ci':
    'Auditorías automáticas de accesibilidad (Lighthouse) en la cadena de integración con cada cambio de la web pública.',
  'a11y.measures.system':
    'La interfaz sigue los ajustes de tu sistema: tema oscuro o claro, movimiento reducido y tamaño del texto, sin tamaños fijos en píxeles en los campos de formulario.',
  'a11y.measures.text':
    'Toda imagen, icono y estado vacío lleva una alternativa textual, y cada página declara su idioma para que los lectores de pantalla lo pronuncien bien.',
  'a11y.limits.title': 'Limitaciones conocidas',
  'a11y.limits.body':
    'La rejilla de la hoja de cálculo, el lienzo de las presentaciones y la anotación de PDF son editores complejos a los que aún les falta trabajo para manejarse del todo con teclado y lector de pantalla. Los documentos y ficheros que suben las personas se muestran tal cual, sin que los corrijamos.',
  'a11y.feedback.title': 'Dinos qué no funciona',
  'a11y.feedback.body':
    'Si algo de la suite o de esta web te resulta difícil o imposible de usar, escríbenos: lo revisamos y te contestamos.',
  'a11y.enforcement.title': 'Si no quedas conforme',
  'a11y.enforcement.body':
    'Si has comunicado una barrera y la respuesta no te satisface, puedes dirigirte a la autoridad responsable de accesibilidad de tu país conforme a la Ley Europea de Accesibilidad.',
  'a11y.updated':
    'Esta declaración se redactó en septiembre de 2026 y se revisa cuando la suite cambia de forma sustancial.',
  'meta.openSource.title': 'Código abierto — Sytue One',
  'meta.openSource.description':
    'Sytue construye casi todo desde cero, pero no reinventa lo que ya funciona bien. Los proyectos de código abierto sobre los que se apoya la suite.',
  'oss.title': 'Código abierto',
  'oss.intro':
    'Sytue construye casi todo desde cero: el correo, los editores, el calendario. Pero no reinventa lo que ya funciona bien. Estos son los proyectos de código abierto sobre los que se apoyan algunas piezas de la suite.',
  'oss.livekit.body':
    'El audio y el vídeo en tiempo real de las llamadas de Sytue Rooms corren sobre LiveKit.',
  'oss.postgres.body':
    'Cada servicio de la suite guarda sus datos en PostgreSQL, una base por organización.',
  'meta.privacy.title': 'Privacidad y RGPD — Sytue One',
  'meta.privacy.description':
    'Cómo trata Sytue One los datos personales: responsable, datos, bases legales, conservación, encargados, seguridad, transferencias internacionales y tus derechos RGPD.',
  'legal.overline': 'Legal',
  'legal.updated': 'Última actualización: julio de 2026.',
  'legal.review.title': 'En revisión legal.',
  'privacy.title': 'Privacidad y RGPD',
  'privacy.review.body':
    'Esta política describe con exactitud cómo tratamos los datos hoy. Los plazos concretos de conservación se completan con la versión final, revisada por nuestro equipo jurídico.',
  'privacy.controller.title': 'Responsable del tratamiento',
  'privacy.controller.body':
    'Sytue Projects, S.L. (NIF B88729900; Calle Atenas, 10, 28822 Coslada, Madrid; inscrita en el Registro Mercantil de Madrid, sección 8, hoja M-887153), como proveedora de la suite Sytue One, es la responsable del tratamiento de los datos de las cuentas y organizaciones del servicio. Contacto en materia de protección de datos:',
  'privacy.data.title': 'Qué datos tratamos',
  'privacy.data.account.label': 'Datos de cuenta:',
  'privacy.data.account.body':
    'nombre, dirección de correo y organización, gestionados con Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Contenido de tu organización:',
  'privacy.data.content.body':
    'correo, archivos, documentos, calendario y mensajes que tu organización aloja en la suite. Ese contenido es de tu organización.',
  'privacy.data.technical.label': 'Datos técnicos de operación:',
  'privacy.data.technical.body':
    'registros de acceso y datos de conexión necesarios para la seguridad, la prevención de abuso y el funcionamiento del servicio.',
  'privacy.data.note':
    'No vendemos datos ni los usamos para publicidad. La infraestructura y el almacenamiento gestionados por Sytue están en la Unión Europea (Scaleway, regiones fr-par y nl-ams, y zona on-premise en Madrid), con cifrado en tránsito (TLS 1.3) y en reposo. Las conexiones con servicios externos envían los datos que autorizas a su proveedor, sujetos a su ubicación y condiciones.',
  'privacy.basis.title': 'Base legal',
  'privacy.basis.body':
    'Los tratamientos se apoyan en las bases del artículo 6 del RGPD: la ejecución del contrato de servicio con tu organización, el interés legítimo en la seguridad y la prevención de abuso, el cumplimiento de obligaciones legales y, cuando se solicite expresamente, tu consentimiento. El detalle base por base, tratamiento a tratamiento, formará parte del texto definitivo.',
  'privacy.retention.title': 'Conservación',
  'privacy.retention.body':
    'Conservamos los datos de cuenta y el contenido mientras tu organización mantenga activo el servicio. Cuando una cuenta u organización se da de baja, los datos se eliminan o se anonimizan en un plazo razonable, salvo lo que debamos conservar por obligación legal (por ejemplo, facturación). Los registros técnicos de operación se purgan de forma periódica. Los plazos concretos por categoría se detallan en la versión final. Las denuncias de contenido se conservan mientras están abiertas y se borran doce meses después de resolverse.',
  'privacy.processors.title': 'Encargados y subencargados',
  'privacy.processors.body':
    'Nuestro proveedor de infraestructura es Scaleway (regiones fr-par y nl-ams), que actúa como encargado del tratamiento y opera exclusivamente en la Unión Europea; además operamos una zona on-premise en Madrid (España), en instalaciones propias. Para el cobro de las suscripciones recurrimos a Mollie B.V. (Países Bajos), que trata únicamente los datos necesarios para el pago. Para enviar el SMS con el código que verifica el móvil al crear una cuenta recurrimos a Sweego (Mindbaz SAS, Francia), que recibe únicamente ese número y el código. No recurrimos a subencargados fuera del EEE. La lista de subencargados se publicará y se mantendrá actualizada, con aviso previo de cualquier alta.',
  'privacy.security.title': 'Seguridad',
  'privacy.security.body':
    'Aplicamos medidas técnicas y organizativas acordes al RGPD: cifrado en tránsito (TLS 1.3) y en reposo, aislamiento entre organizaciones (multi-tenant con seguridad a nivel de fila), autenticación reforzada (MFA/WebAuthn), registros de acceso y principio de mínimo privilegio. Ningún sistema es infalible: si se produjera una brecha que te afecte, lo notificaremos conforme a los plazos del Reglamento.',
  'privacy.cookies.title': 'Cookies',
  'privacy.cookies.body':
    'Usamos únicamente cookies técnicas necesarias para el inicio de sesión único y la seguridad de la sesión. No usamos cookies de publicidad ni de seguimiento de terceros, por lo que no necesitamos mostrarte un muro de consentimiento para rastreo.',
  'privacy.transfers.title': 'Transferencias internacionales',
  'privacy.transfers.body':
    'El tratamiento y el alojamiento gestionados por Sytue ocurren en regiones de la Unión Europea. Las conexiones externas activadas por el usuario envían los datos autorizados a su proveedor; su ubicación depende del proveedor y de su configuración. Los avisos que te llegan con la app o el navegador cerrados también pueden usar servicios externos. El servicio de push de tu aparato (Google, Mozilla o Apple, según tu navegador o tu móvil) ve un identificador anónimo del aparato y la hora de cada aviso; nunca el contenido, que viaja cifrado de extremo a extremo y en iOS va directamente vacío. Puedes apagar los avisos, y entonces tampoco sale eso.',
  'privacy.rights.title': 'Tus derechos',
  'privacy.rights.body1':
    'El RGPD te reconoce los derechos de acceso, rectificación, supresión, oposición, limitación del tratamiento y portabilidad. Puedes ejercerlos escribiendo a',
  'privacy.rights.body2':
    '; respondemos en los plazos que marca el Reglamento. También tienes derecho a reclamar ante',
  'privacy.rights.authority': 'tu autoridad de control',
  'privacy.dpo.title': 'Delegado de protección de datos (DPO)',
  'privacy.dpo.body':
    'Para cualquier consulta sobre protección de datos o para contactar con nuestro delegado de protección de datos:',
  'privacy.minors.title': 'Menores',
  'privacy.minors.body':
    'Sytue One es un servicio para organizaciones y las personas que trabajan en ellas; no está dirigido a menores ni recopilamos datos de menores de forma consciente.',
  'privacy.changes.title': 'Cambios en esta política',
  'privacy.changes.body':
    'Si actualizamos esta política, cambiaremos la fecha de «última actualización» y, cuando los cambios sean relevantes, te lo comunicaremos por los canales del servicio antes de que surtan efecto.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Términos del servicio — Sytue One',
  'meta.terms.description':
    'Términos del servicio de Sytue One: prestador, objeto, cuentas y organizaciones, uso aceptable, disponibilidad, tus datos, propiedad intelectual y ley aplicable.',
  'terms.title': 'Términos del servicio',
  'terms.review.body':
    'Estas condiciones describen con exactitud el servicio y su uso. Las cláusulas contractuales concretas (nivel de servicio, responsabilidad y jurisdicción) se completan con la versión final, revisada por nuestro equipo jurídico.',
  'terms.provider.title': 'Quién presta el servicio',
  'terms.provider.body':
    'Sytue One lo presta Sytue Projects, S.L. (NIF B88729900; Calle Atenas, 10, 28822 Coslada, Madrid; inscrita en el Registro Mercantil de Madrid, sección 8, hoja M-887153) desde infraestructura ubicada exclusivamente en la Unión Europea (Scaleway, regiones fr-par y nl-ams, y zona on-premise en Madrid), y se rige por el derecho de la UE.',
  'terms.scope.title': 'Objeto del servicio',
  'terms.scope.body':
    'Sytue One es una suite de productividad para organizaciones: identidad (Sytue ID), correo, archivos, documentos, calendario, contactos y mensajería con videollamadas. El servicio se contrata por organización.',
  'terms.accounts.title': 'Cuentas y organizaciones',
  'terms.accounts.body':
    'Cada organización administra sus cuentas, grupos y permisos a través de Sytue ID (SSO + MFA). La administración de la organización es responsable de las altas, bajas y del uso que se hace del servicio con esas cuentas.',
  'terms.use.title': 'Uso aceptable',
  'terms.use.body':
    'Te comprometes a usar el servicio conforme a la ley y a no emplearlo para actividades ilícitas, envío de spam, distribución de malware, vulneración de derechos de terceros o cualquier uso que comprometa la seguridad o la disponibilidad del servicio para otras organizaciones.',
  'terms.availability.title': 'Disponibilidad y soporte',
  'terms.availability.body1':
    'Trabajamos para ofrecer una alta disponibilidad y realizamos mantenimientos y mejoras de forma continua. Los compromisos concretos de nivel de servicio (SLA), si aplican a tu plan, se fijan en el acuerdo de servicio. El soporte se atiende a través de',
  'terms.data.title': 'Tus datos',
  'terms.data.body1':
    'El contenido que tu organización aloja en la suite es de tu organización. Está construido sobre estándares abiertos (OIDC, JMAP, CalDAV, CardDAV, WebDAV), de modo que tus datos son siempre portables y puedes llevártelos. El tratamiento de datos personales se describe en la página de',
  'terms.ip.title': 'Propiedad intelectual',
  'terms.ip.body':
    'El software de Sytue One es obra original de Sytue y está protegido por los derechos de propiedad intelectual correspondientes. Conservas la titularidad del contenido que tu organización aloja en la suite; nosotros solo lo tratamos para prestarte el servicio.',
  'terms.liability.title': 'Responsabilidad',
  'terms.liability.body':
    'Ponemos todo nuestro empeño en un servicio fiable y seguro. Las limitaciones y garantías de responsabilidad aplicables se fijan en el acuerdo de servicio; nada en estas condiciones excluye responsabilidades que la ley no permita excluir.',
  'terms.contact.title': 'Contratación y contacto',
  'terms.contact.body1':
    'Para condiciones de contratación, precios por organización o cualquier consulta sobre el servicio, escríbenos a',
  'terms.changes.title': 'Modificaciones',
  'terms.changes.body':
    'Podemos actualizar estas condiciones para reflejar cambios en el servicio o en la normativa. Cuando los cambios sean relevantes, te avisaremos por los canales del servicio antes de que surtan efecto, actualizando la fecha de «última actualización».',
  'terms.law.title': 'Ley aplicable',
  'terms.law.body':
    'El servicio se rige por el derecho de la Unión Europea y la normativa del país del prestador. El fuero concreto para la resolución de conflictos se fija en el texto definitivo. Con independencia de ello, conservas tu derecho a reclamar ante tu autoridad de control en materia de protección de datos.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: el office europeo y suite de productividad soberana. Documentos, hojas de cálculo, presentaciones, PDF, correo, archivos, calendario y videollamadas, 100 % en la UE.',
  'seo.org.slogan': 'Tu office europeo, soberano y completo.',
  'seo.website.alternateName': 'Sytue One — Office europeo',
  'seo.office.appName': 'Sytue One — Office europeo',
  'seo.software.description':
    'Office europeo y suite de productividad soberana: documentos (Docus), hojas de cálculo (Calcus), presentaciones (Diapos), PDF (CertiPDF), correo (JMAP), archivos (WebDAV), calendario (CalDAV) y videollamadas, 100 % en la UE.',
  'seo.software.keywords':
    'office europeo, suite ofimática europea, ofimática en la nube europea, procesador de textos, hojas de cálculo, presentaciones, editor PDF, RGPD, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Inicio de sesión único (SSO) + MFA/WebAuthn',
  'seo.software.f2':
    'Documentos, hojas de cálculo, presentaciones, PDF, correo, archivos, calendario, contactos y videollamadas',
  'seo.software.f3':
    'Motor ofimático propio con compatibilidad ODF, OOXML (DOCX, XLSX, PPTX) y PDF',
  'seo.software.f4': 'Datos 100 % en la UE (Scaleway fr-par, nl-ams y on-premise en Madrid)',
  'seo.offer.description': 'Suite completa por usuario y mes, con almacenamiento compartido.',
  'seo.downloads.description':
    'Apps nativas del office europeo Sytue One para escritorio (Windows, macOS, Ubuntu, Linux) y móvil (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Gratis',
  'home.pricing.personal.freeStorage': '5 GB, para una persona',
  'home.pricing.personal.freeBody':
    'Correo, archivos, fotos, documentos, calendario, contactos, notas y salas. Sin tarjeta y sin límite de tiempo.',
  'home.pricing.personal.note':
    'Tu organización es tu correo: sin administración de organización, ERP ni Dashboards, y sí todo lo demás, incluido Sytue Admin para tus integraciones y migraciones.',
  'home.pricing.personal.cta': 'Crear cuenta gratis',
  'grid.orgOnly': 'Solo para organizaciones',
  'grid.enDesarrollo': 'En desarrollo',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB por usuario',
  'home.pricing.paidBody':
    'Para organizaciones y también para una persona sola. Toda la suite, con Sytue ERP, Sytue Dashboards y Sytue Admin para administrar tu organización.',
  'home.pricing.thirdParty':
    'Todos los planes permiten conectar tu propio almacenamiento: Google Drive, Microsoft OneDrive, un bucket S3 (Scaleway, OVH, Hetzner, Wasabi, MinIO), un WebDAV como Nextcloud o Internxt, o tu NAS en tus instalaciones —sin abrir puertos, por un túnel de Sytue—. Las copias de seguridad y la recuperación de los datos guardados en un almacenamiento conectado quedan bajo la responsabilidad del cliente (usted), y Sytue® queda liberada de toda responsabilidad por la pérdida de datos en los almacenamientos conectados a Sytue®.',
  'home.pricing.soon': 'Próximamente',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB por usuario',
  'home.pricing.enterprise.support': 'Con Soporte Premium.',
  'home.pricing.education': 'Instituciones educativas: 50 % de descuento en Pro.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Office europeo',
  'home.office.title': 'El office europeo, escrito desde cero',
  'home.office.body':
    'Docus, Calcus, Diapos y CertiPDF funcionan con motor ofimático propio de Sytue —sin motores de terceros— y compatibilidad nativa con DOCX, XLSX, PPTX, ODF y PDF, en el navegador y en apps nativas de escritorio.',
  'home.office.cta': 'Descubrir el office europeo de Sytue',
  'productPage.officeSuite.title': 'Parte del office europeo de Sytue',
  'productPage.officeSuite.body':
    'Documentos, hojas de cálculo, presentaciones y PDF comparten motor propio europeo, almacenamiento en Drive y edición colaborativa en tiempo real.',
  'productPage.officeSuite.link': 'Ver todo el office europeo',
  'meta.office.title': 'Office europeo — Sytue One: suite ofimática 100 % en la UE',
  'meta.office.description':
    'Office europeo hecho desde cero: Docus, Calcus, Diapos y CertiPDF compatibles con Word, Excel, PowerPoint, ODF y PDF. Plan gratis y apps nativas 100 % UE.',
  'office.overline': 'Office europeo',
  'office.h1': 'El office europeo hecho desde cero en la UE',
  'office.intro':
    'Documentos, hojas de cálculo, presentaciones y PDF en un solo office europeo soberano, integrado con correo, nube, calendario y videollamadas. Abre y guarda archivos de Word, Excel, PowerPoint y OpenDocument desde el navegador o en apps nativas de escritorio y móvil.',
  'office.note':
    'Plan gratis para una persona (5 GB, sin tarjeta). Motor propio. Infraestructura 100 % en la UE.',
  'office.apps.title': 'Cuatro editores de oficina y toda la suite conectada',
  'office.apps.subtitle':
    'Cada editor está escrito desde cero por Sytue y guarda automáticamente en tu Drive europeo, con historial de versiones y edición colaborativa en tiempo real.',
  'office.apps.docs.summary':
    'Procesador de textos con estilos, tablas, referencias, correspondencia, control de cambios y exportación a DOCX, ODT y PDF.',
  'office.apps.sheets.summary':
    'Hojas de cálculo con fórmulas, tablas dinámicas, gráficos, Solver, macros y compatibilidad con XLSX, ODS y PDF.',
  'office.apps.slides.summary':
    'Presentaciones con temas de tu organización, SmartArt, vista del moderador y exportación a PPTX, ODP y PDF.',
  'office.apps.pdf.summary':
    'Visor y editor de PDF nativo: anotaciones, formularios, firmas, censura definitiva y organización de páginas.',
  'office.connected.title': 'El resto de la oficina, integrado de serie',
  'office.compat.title': 'Formatos abiertos y compatibilidad real de oficina',
  'office.compat.subtitle':
    'Trabaja sin fricciones con documentos de Microsoft Office y OpenDocument sin renunciar a la soberanía europea ni a los estándares abiertos.',
  'office.compat.colApp': 'Aplicación',
  'office.compat.colRole': 'Función de oficina',
  'office.compat.colFormats': 'Formatos y estándares compatibles',
  'office.compat.docsRole': 'Documentos de texto',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Hojas de cálculo',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Presentaciones',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'Documentos PDF',
  'office.compat.pdfFormats': 'PDF (ISO 32000), formularios, anotaciones, firmas, censura',
  'office.compat.suiteRole': 'Correo, archivos, agenda y contactos',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — migración desde Microsoft 365 y Google Workspace',
  'office.pillars.title': 'Por qué elegir Sytue como tu office europeo',
  'office.pillars.engine.title': 'Motor ofimático propio europeo',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos y CertiPDF son software original escrito desde cero en la UE por Sytue Projects, S.L., no un envoltorio ni una bifurcación de motores de terceros.',
  'office.pillars.eu.title': 'Alojado 100 % en la Unión Europea',
  'office.pillars.eu.body':
    'Todos los datos residen en regiones europeas de Scaleway (París y Ámsterdam) y nuestra zona on-premise en Madrid, bajo el RGPD, sin subencargados fuera del EEE ni perfiles publicitarios.',
  'office.pillars.native.title': 'Web y aplicaciones nativas de verdad',
  'office.pillars.native.body':
    'Trabaja desde cualquier navegador o instala las apps nativas para Windows, macOS, Ubuntu y Linux, y móvil en iOS y Android: arranque rápido y sin navegador embebido.',
  'office.pillars.migration.title': 'Migración asistida y almacenamiento propio',
  'office.pillars.migration.body':
    'Trae tu correo, archivos, calendarios y contactos desde Microsoft 365 o Google Workspace, o conecta Google Drive, Microsoft OneDrive, Nextcloud, un bucket S3 o tu NAS local.',
  'office.faq.title': 'Preguntas frecuentes sobre el office europeo de Sytue',
  'office.faq.q1': '¿Qué incluye el office europeo de Sytue One?',
  'office.faq.a1':
    'Sytue One reúne cuatro editores ofimáticos escritos desde cero —Sytue Docus (documentos), Sytue Calcus (hojas de cálculo), Sytue Diapos (presentaciones) y Sytue CertiPDF (PDF)— junto con Sytue Mail, Sytue Drive, Sytue Calendar, Sytue Contacts, Sytue Notepads, Sytue Rooms (chat y videollamadas) y Sytue ID bajo un único inicio de sesión.',
  'office.faq.q2': '¿Es compatible con Microsoft Office (Word, Excel, PowerPoint) y OpenDocument?',
  'office.faq.a2':
    'Sí. Docus, Calcus y Diapos abren, editan y exportan tanto formatos de Microsoft Office (DOCX, XLSX, PPTX) como estándares OpenDocument (ODT, ODS, ODP), además de PDF. CertiPDF trabaja de forma nativa con PDF estándar ISO 32000.',
  'office.faq.q3': '¿Es gratis este office europeo o cuánto cuesta?',
  'office.faq.a3':
    'Existe un plan gratis permanente para una persona con 5 GB de almacenamiento, sin tarjeta y sin límite de tiempo. Para organizaciones y más capacidad, el plan Pro cuesta 5 € por usuario y mes (200 GB por usuario, con 50 % de descuento para instituciones educativas) y Enterprise 25 € por usuario y mes (1 TB por usuario), sin IVA.',
  'office.faq.q4': '¿En qué se diferencia el motor ofimático de Sytue de otras suites europeas?',
  'office.faq.a4':
    'Sytue no reempaqueta ni bifurca motores ofimáticos de terceros. Cada editor —Docus, Calcus, Diapos y CertiPDF— y cada servicio de la suite es software europeo original, construido sobre protocolos abiertos y formatos estándar.',
  'office.faq.q5': '¿Dónde se guardan los documentos y cómo cumple Sytue con el RGPD?',
  'office.faq.a5':
    'Toda la infraestructura y el almacenamiento gestionados operan exclusivamente en la Unión Europea: regiones de Scaleway en París (fr-par) y Ámsterdam (nl-ams) más una zona on-premise en Madrid (España). Los datos van cifrados en tránsito (TLS 1.3) y en reposo, no se venden, no se usan para publicidad ni para entrenar modelos de IA.',
  'office.faq.q6':
    '¿Funciona en el navegador y también como app de escritorio en Windows, macOS y Linux?',
  'office.faq.a6':
    'Sí. Toda la suite ofimática funciona en cualquier navegador moderno con edición colaborativa en tiempo real y ofrece además instaladores nativos de escritorio para Windows, macOS, Ubuntu/Debian y Linux, junto con apps móviles para iOS y Android.',
  'office.faq.q7': '¿Cómo puede una organización migrar desde Microsoft 365 o Google Workspace?',
  'office.faq.a7':
    'Sytue Admin incluye herramientas de migración para traer correo, archivos, calendarios y contactos desde Microsoft 365 o Google Workspace, y todos los planes permiten además conectar Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 o un NAS propio.',
};
