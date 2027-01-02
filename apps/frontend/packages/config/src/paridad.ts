// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

/**
 * REGISTRO DE PARIDAD web → nativas — NORMATIVO (CONVENTIONS.md §13.5).
 *
 * Toda función nueva de las web apps se anota AQUÍ en el mismo PR que la
 * introduce, con su estado en las apps nativas de escritorio y móvil. El test
 * `paridad.test.ts` valida las invariantes y rompe el push si una función de
 * web queda sin decisión en las nativas. Sin registro no hay paridad: se
 * promete de oído.
 *
 * LAS NATIVAS SON LA SUITE EN FYNE v2.8.1 (decidido el 2026-09-21; el port a
 * Gio queda cancelado y la web sigue en Astro+Preact+Go). Este registro dice lo
 * que las nativas HACEN, no lo que se espera que hagan.
 *
 * TODO lo que figuraba como hecho lo estaba en GIO, que se abandona, así que el
 * 2026-09-21 bajó a 'planificado'. Es la segunda vez que este registro cambia de
 * toolkit debajo; de ahí el tope de deuda que vigila el test.
 *
 * EL LISTÓN DE 'si' (decisión del dueño, 2026-10-01): **haberla visto funcionar en
 * una VENTANA REAL de la app de Fyne** —GL de verdad: Xvfb o sway en Linux con
 * `apps/fyne/scripts/ventana-real.sh`, o la ventana del Mac—, con el recorrido que
 * la ejerce y su captura. Que esté implementada y pase los tests del driver de
 * Fyne con el pintor de software NO basta: eso es 'planificado' con el código hecho,
 * y se dice en el comentario de la entrada. En el móvil, lo mismo en un teléfono o
 * en su emulador. (Los marcadores `paridad-web:` de pantallas y piezas son otra
 * puerta, la del §13.7, y siguen la regla del código.)
 *
 * Estados:
 *   'si'          — vista funcionar en una ventana real de esa superficie (arriba).
 *   'planificado' — aceptada como deuda CON `deuda` apuntando a la entrada de
 *                   roadmap que la cierra. Único estado distinto de 'si' que
 *                   deja pasar el test.
 *   'no'          — PROHIBIDO para algo que existe en web: el test falla.
 */

/** Superficies nativas del producto. */
export type EstadoParidad = 'si' | 'planificado';

/**
 * Claves de producto válidas. Lista CERRADA espejo del catálogo de
 * `packages/ui/src/lib/apps.ts` — vive aquí y no como import porque ui depende
 * de config y no al revés. `apps.test.ts` (en ui) ya ata el catálogo real;
 * si se añade un producto ahí, se añade aquí.
 */
export const PRODUCTOS_PARIDAD: ReadonlySet<string> = new Set([
  'one',
  'mail',
  'drive',
  'calendar',
  'contacts',
  'docs',
  'notes',
  'photos',
  'rooms',
  'cloud',
  'console',
  'sheets',
  'slides',
  'pdf',
  'erp',
  'cast',
  'pages',
  'bases',
  'suite',
]);

export interface FuncionParidad {
  /** Identificador estable (kebab-case). No se reusa ni se renombra. */
  id: string;
  /** Nombre legible de la función. */
  nombre: string;
  /** Clave de producto del catálogo (`apps.ts`) o 'suite' si es transversal. */
  producto: string;
  /** ¿Existe en las web apps? El registro existe para gobernar esto. */
  web: boolean;
  /** Estado en las apps de escritorio nativas (las de Fyne, `apps/fyne/cmd`). */
  escritorio: EstadoParidad;
  /**
   * Estado en las apps móviles nativas (las mismas de Fyne, empaquetadas con
   * `fyne package`; la suite Capacitor se rige por la web). 'si' es para lo que se ha
   * VISTO funcionar en un teléfono o en su emulador; lo que el escritorio tiene y en el
   * teléfono nadie ha abierto sigue en 'planificado', aunque sea el mismo código.
   */
  movil: EstadoParidad;
  /**
   * Obligatoria con 'planificado': dónde está anotada la deuda (roadmap.md §,
   * incidencia). El test valida que no quede vacía.
   */
  deuda?: string;
}

/**
 * TOPE DE DEUDA — NORMATIVO (CONVENTIONS.md §13.5).
 *
 * Cuántas funciones de web pueden estar SIN portar a las nativas. El test falla
 * si se supera, así que añadir una función de web sin su versión nativa obliga
 * a subir este número A MANO, en el mismo PR, y eso se ve en la revisión.
 *
 * Por qué hace falta: hasta hoy el gate solo exigía DECLARAR el estado, y
 * 'planificado' con una deuda apuntando al roadmap valía indefinidamente. Se
 * podía prometer paridad para siempre sin entregarla nunca, que es exactamente
 * lo que pasó: 35 de 35 funciones acabaron en 'planificado' en móvil.
 *
 * El número BAJA cuando se porta algo. No se baja solo: el test también avisa
 * si sobra margen, para que cerrar deuda quede registrado en vez de dejar hueco
 * para la siguiente.
 *
 * 2026-09-21: 31 y 31 — las 31 funciones de web, todas sin portar. Es el punto
 * de partida del port a Fyne, con todo por hacer. Debe bajar, nunca subir.
 * (Las otras 4 entradas del registro solo existen en nativas y no cuentan.)
 *
 * 2026-09-27: 43 y 43 — Sytue Cast llega con sus doce funciones de web y la app
 * de Fyne aún por hacer (CAST-ENCARGO §10 y §11). Baja cuando fyne-cast las porte.
 *
 * 2026-09-28: 44 y 44 — «Subir a Cast» desde Drive llega a la web; la parte de
 * Fyne la lleva el mismo port de Cast y baja con él.
 *
 * 2026-09-28: 31 y 44 — la app de Fyne de Sytue Cast porta sus doce funciones y
 * «Subir a Cast» del Drive nativo. Móvil sigue igual.
 *
 * 2026-09-28: 31 y 45 — elegir las calidades con el espacio estimado
 * (`cast-calidades`, decisión del dueño) llega a la web y al escritorio a la vez;
 * el móvil de Cast entero está por hacer y esta función va con él.
 *
 * 2026-09-28: 31 y 41 — Sytue Cast en el teléfono: subir desde la galería, Explorar, el
 * canal y compartir, vistos funcionar en el emulador de Android (API 36) contra el
 * servicio falso de las pruebas. Ver un vídeo funciona allí también (tocar, pantalla
 * completa al tumbarlo, pausa en segundo plano) pero su fila nombra la imagen dentro de
 * imagen, que en el teléfono no existe todavía. Lo demás de Cast espera a verse contra el
 * servicio desplegado (roadmap anterior, § Sytue Cast en el teléfono).
 *
 * 2026-09-28: 31 y 40 — «Ver un vídeo» en el teléfono con la imagen dentro de imagen de
 * Android (supportsPictureInPicture y enterPictureInPictureMode), vista en el emulador.
 *
 * 2026-09-29: 45 y 54 — Sytue Web llega a la web con catorce funciones
 * (sitios, crear, editor, idiomas, publicar, vista previa, versiones, dominio
 * propio, tienda, pedidos, formularios, analitica, exportar, ia); las nativas
 * van planificadas (decisión 9).
 *
 * 2026-10-02: −14 y −14 (de 48 y 59 a 34 y 45 ese día) — Sytue Web pasa a solo web (dueño): sus catorce funciones salen
 * del registro, que solo cuenta lo que las nativas deben llegar a tener.
 */
// 2026-10-01: +2 por el diario de Notes; código Fyne hecho, falta recorrido real.
// 2026-10-02: +1 por la sintaxis de captura y los atajos del diario (diario rápido);
// código Fyne y capturas del driver hechos, falta verla en una ventana real.
// 2026-10-02: +2 por las tareas de Notes (vista global; cancelar, posponer y trasladar).
// 2026-10-02: +1 en móvil por los recordatorios de Notes; el escritorio, visto en ventana.
// 2026-10-01: móvil +2 por el Archivo y las Fijadas de Notes; el escritorio ya las tiene.
// 2026-10-02: +3 por Semana/Días, «Este día» y la agenda de Calendar en el diario de
// Notes; el código de Fyne va en la misma PR, falta verlo en una ventana real.
// 2026-10-02: +1 por la captura y lectura sin conexión de Notes; código Fyne y tests
// del driver hechos, falta recorrerla en una ventana real contra el servicio.
// 2026-10-02: móvil +1 por el editor rápido de Notes (escritorio visto en ventana real).
// 2026-10-02: −14 en las dos por Sytue Web (solo web); ver más arriba.
// 2026-10-04: +1 en las dos por las filas justificadas y la jerarquía de mandos de
// Sytue Photos; el código de Fyne y sus tests del driver ya están, falta la ventana real.
// 2026-10-04: escritorio −1 y móvil +3 por Office en Fyne visto en ventana real (Xvfb, GL
// de Mesa, puntero de verdad): el modo presentación con su moderador sale de la deuda de
// escritorio, y «Presentar con Cast», la galería de plantillas y el grupo Tema con la
// marca entran ya vistos en escritorio y pendientes en móvil.
// 2026-10-04: móvil +1 por el Administrador de nombres de Calcus (escritorio visto en ventana real).
// 2026-10-05: móvil +1 por los bloques reutilizables de Office (escritorio visto en ventana real).
// 2026-10-05: móvil +1 por la forma Carril (menú lateral de color y barra clara con esquina
// de marca); el escritorio, visto en ventana real (Xvfb, GL de Mesa) en Mail, Drive y Hub,
// en claro, oscuro y traslúcido.
// 2026-10-05: +2 en las dos por los otros dos ejes del rediseño, que la web ya tiene: el
// color de la suite (petróleo, cobalto y el de cada app, con su selector) —el código de
// Fyne y sus tests del driver ya están, falta la ventana real— y la forma Marco, que en
// nativo aún no existe (las nativas pintan Carril).
// 2026-10-05: escritorio −1 por el color de la suite, visto en ventana real (Xvfb, GL de
// Mesa) en Mail: azul cobalto y «el de cada app», en claro, oscuro y traslúcido, con su
// selector en el menú de cuenta y la barra estrecha de color a 360.
// 2026-10-05: escritorio −1 por la forma Marco, que entra de golpe y por defecto en las
// catorce apps de Fyne, vistas en ventana real a 1280 y a 360 y en los tres modos.
// 2026-10-05: +1 en las dos por el punto de venta del ERP. NO es deuda nueva: está en la
// 2026-10-16: +1 en las dos por la navegación del visor de Sytue Photos (flechas de 48 con
// filete, franja de objetivo con ratón, deslizar con el dedo y precarga de las vecinas): el
// código de Fyne y sus tests del driver ya están, falta verlo en una ventana real.
// The external-storage wizard and Rooms OAuth connections are web first (+2):
// 2026-11-05: +1 en las dos por la papelera en lote de Drive (deshacer una selección y
// vaciarla);
// el código de Fyne y sus tests del driver ya están, falta verla en una ventana real.
// 2026-11-05: +1 en las dos por las acciones rápidas de Contacts en la lista y la ficha
// (deshacer el envío a la papelera, destacar desde la fila, correo y .vcf de la selección, copiar desde la ficha); el código de Fyne y sus tests del driver ya
// están, falta verlas en una ventana real.
// 2026-11-05: +3 en las dos por Notepads: la libreta sobre papel (cromo neutro, líneas con su
// marca, cabecera del día y glifos de una tinta), pegar varias líneas en la captura y
// convertir una línea en tarea o en texto, y `[[` y `@` en el editor; el código de Fyne,
// sus tests del driver y las capturas del pintor de software ya están, falta verlo en una
// ventana real y en un teléfono.
// 2026-11-06: +1 en las dos por las cuentas externas de Mail (Gmail, Outlook, Yahoo,
// iCloud, IMAP y POP3, con sus avisos y errores), que llegan a la web sin entrada en el
// registro; el código de Fyne y sus tests del driver ya están, falta verlas en una
// ventana real.
// 2026-11-09: +1 en las dos por la velocidad de reproducción de Sytue Cast (0,5× a 2×, con
// las teclas < y >), que llega a la web; el port a Fyne va en su propia pieza (CAST-04).
// 2026-11-09: +1 en las dos por «Información» de una nota en Notes (palabras, caracteres,
// lectura, fechas, cuaderno y retroenlaces); el código de Fyne y sus tests del driver van
// en la misma pieza (NOTA-05), falta verla en una ventana real y en un teléfono.
// 2026-11-09: +1 en las dos por gestionar los campos de Sytue Bases desde su cabecera
// (renombrar, editar la fórmula, borrar y la «+»), que llega a la web; el par de Fyne va
// en su propia pieza (BASE-03).
// movil 77: «bases-comentarios» (BASE-04) entra ya en escritorio; en móvil sigue
// planificada como el resto de Bases.
// 2026-11-11: +1 en las dos por las plantillas de respuesta de Mail (D-MAIL-06), que
// llegan a la web con su servicio; el port a Fyne va en su propia pieza.
// 2026-11-11: +1 en las dos por el «Ancho de lectura» de la hoja de Notes (D-NOTA-04),
// que la pieza del plan lleva solo a la web; la hoja de Fyne sigue a todo el ancho, que
// es el valor por defecto en las dos, y la nota guarda la elección en `data` para cuando
// Fyne la lea.
// 2026-11-12: +1 en las dos por la lectura de Mail (D-MAIL-08: auto-avance tras archivar,
// gestos de deslizar y remitentes de confianza), que llega a la web con su servicio; el
// port a Fyne va en su propia pieza.
// 2026-11-13: +1 en las dos por «Descargar .ics» de un evento (CAL-12): la web guarda el
// `ical` que ya trae el evento; Fyne no lo tiene y necesita antes el recurso del servicio
// (GET CalDAV del objeto o `/events/{id}/ics`).
// 2026-11-15: +1 en las dos por el menú contextual de la rejilla de Calcus (CALC-05), que
// llega a la web; el de Fyne ya está hecho (D-CALC-04) y baja en cuanto se vea en una
// ventana real.
// 2026-11-16: −1 en escritorio por «docus-coedicion» (DOCU-07): los cursores ajenos
// llegan al folio de Fyne; en móvil sigue planificada hasta verla en un teléfono.
// 2026-11-12: +1 en las dos por posponer y silenciar conversaciones en Mail (D-MAIL-07),
// que llegan a la web con su servicio; Fyne solo pinta la carpeta «Pospuestos».
// 2026-11-16: sin cambio por PEND-MAIL-07: el código de Fyne y sus tests del driver ya
// están, y baja en cuanto se vea en una ventana real contra el servicio.
// 2026-11-16: +1 en las dos por «calcus-comentarios» (CALC-11): el comentario anclado a una
// celda y su marca en la rejilla llegan a la web; en Fyne el panel ya está, falta anclar y
// marcar.
// 2026-11-16: −1 en escritorio por «calcus-comentarios» (PEND-CALC-11N): Fyne ancla el
// comentario nuevo a la celda activa, marca la rejilla y lleva a la celda desde el panel; en
// móvil sigue planificada hasta verla en un teléfono.
// 2026-11-16: +1 en las dos por «suite-paleta» (D-DS-02 y PEND-PALETA-FYNE): la paleta de la
// suite con las capas de cada app llega a la web y a Fyne a la vez; en Fyne con sus tests del
// driver y las capturas del pintor de software, falta verla en una ventana real.
// 2026-11-17: +1 en las dos por «calcus-rangos-editables» (PEND-CALC-FYNE-RANGOS): los
// rangos editables por persona de la web no tenían entrada; Fyne ya los conserva, los mueve
// y los respeta, pero aún no deja definirlos al proteger la hoja.
// 2026-11-25: +1 en las dos por «certipdf-boveda-dispositivo» (ADR 0086, cuarta entrega):
// el estudio de un PDF de la bóveda lo hace todo en el dispositivo en la web; en Fyne la
// fachada del Drive privado ya lo hace en local con sus tests, falta verlo en una ventana
// real.
// 2026-11-25: +1 en las dos por «suite-traer-mis-datos»: «Trae tus datos» (`ImportData` de la
// shell, en Mail, Drive, Calendar y Contacts) no tenía entrada. Al unificar las cuentas
// repetidas se anota con lo que hace hoy; en Fyne (`ui.ImportarDatos`) el código y sus tests
// del driver están, falta verlo en una ventana real.
// 2026-11-25: +1 en las dos por «bases-registros-y-vistas»: duplicar registros y vistas,
// recorrer la ficha, los totales de la vista, exportar lo que se ve, los filtros de fecha
// relativos, los formularios con obligatorios y la hoja de atajos llegan a la web y a Fyne
// a la vez; en Fyne con sus tests del driver, falta verlos en una ventana real.
// 2026-11-25: +1 en las dos por «erp-cartera»: la antigüedad de cobros y pagos, el estado
// de cuenta de un contacto, el bajo stock mínimo, el libro mayor de una cuenta, las
// facturas vencidas a la vista y el recordatorio de pago llegan a la web y a Fyne a la
// vez; en Fyne con sus tests del driver, falta verlos en una ventana real.
// 2026-11-25: +1 en las dos por «diapos-presentar-herramientas» (puntero láser, avance
// automático en bucle, rueda y pausa del cronómetro): «diapos-presentar» está vista en una
// ventana real y estas piezas no, así que van aparte; el código de Fyne y sus tests del
// driver ya están.
// 2026-11-25: +1 en las dos por «calendar-disponibilidad» (mostrar como disponible, avisar
// de choques, posponer recordatorios, ocultar lo rechazado y compartir la disponibilidad):
// llega a la web y a Fyne a la vez, con sus tests del driver; falta la ventana real.
// 2026-11-25: +1 en las dos por «mail-enviar-y-archivar» (enviar y archivar, copiar la
// dirección del remitente y ver un correo como texto sin formato): web y Fyne a la vez,
// con sus tests; falta la ventana real.
// 2026-11-25: +1 en las dos por «contacts-orden-y-correos» (ordenar por apellido, copiar
// los correos de la selección y los aniversarios con los cumpleaños): web y Fyne a la
// vez, con sus tests; falta la ventana real.
// 2026-11-25: +1 en las dos por «drive-filtro-tipo» (filtrar la carpeta por tipo y pasar
// de un fichero a otro en la vista previa del Drive de la bóveda): en la web; en Fyne,
// pendiente. 2026-12-06: el código de Fyne ya está; sigue hasta verlo en una ventana real.
// 2026-11-25: +1 en las dos por «cast-marcas-de-tiempo» (capítulos, marcas pulsables,
// «Empezar en…», J/L, Inicio/Fin y 0–9, «Repetir»): web entera; en Fyne, todo menos
// las marcas de los comentarios, «Repetir» y abrir un enlace con «?t=».
// 2026-11-26: +1 en las dos por «photos-organizar-ia» («Organizar en álbumes con IA»): web
// y Fyne a la vez, con la misma instrucción y el mismo lector y sus tests en las dos;
// falta verlo en una ventana real.
// 2026-12-04: +1 en las dos por «mail-privado-drive-importar-imap»: con el correo privado,
// la app de Fyne deja fuera a propósito Drive, «Trae tus datos» y «Clientes de correo»,
// que la web sigue ofreciendo y que con la bóveda no funcionan (el porqué, en `nuevoBuzon`
// de `apps/fyne/cmd/mail/private.go`). No es código por portar: falta su versión privada.
// 2026-12-21: +2 en las dos por «contacts-ficha-ampliada» y «contacts-libreta-ampliada»
// (veinte funciones de Contacts): web y Fyne a la vez, con sus tests y sus capturas del
// driver; falta la ventana real.
// 2026-12-22: +3 en las dos por «calendar-evento-ampliado», «calendar-vista-ampliada» y
// «calendar-gestion-ampliada» (veinte funciones de Calendar), en las mismas condiciones.
// 2026-12-22: +3 en las dos por «bases-vistas-ampliadas», «bases-edicion-en-lote» y
// «bases-tablas-y-lista» (veinte funciones de Bases), en las mismas condiciones.
// 2026-12-22: +3 en las dos por «notes-texto-ampliado», «notes-nota-ampliada» y
// «notes-cuaderno-ampliado» (veinte funciones de Notepads), en las mismas condiciones.
// 2026-12-22: +3 en las dos por «mail-boveda-ampliada», «mail-lector-ampliado» y
// «mail-bandeja-y-redactor-ampliados» (veinte funciones de Mail), en las mismas condiciones.
// 2026-12-22: +3 en las dos por «rooms-mensajes-ampliados», «rooms-canales-ampliados» y
// «rooms-voz-y-llamada» (veinte funciones de Rooms), en las mismas condiciones.
// 2026-12-22: +3 en las dos por «drive-subida-y-lotes», «drive-visores-y-texto» y
// «drive-orden-y-espacio» (veinte funciones de Drive), en las mismas condiciones.
// 2026-12-22: +3 en las dos por «photos-galeria-y-albumes-ampliados», «photos-edicion-y-visor-ampliados» y
// «photos-cifradas-ampliadas» (veinte funciones de Photos), en las mismas condiciones.
// 2026-12-22: +3 en las dos por «cast-reproductor-ampliado», «cast-biblioteca-ampliada» y
// «cast-crear-ampliado» (veinte funciones de Cast), en las mismas condiciones.
// 2026-12-22: +3 en las dos por «docus-formato-ampliado», «docus-estructura-y-referencias» y
// «docus-escritura-y-revision» (veinte funciones de Docus), en las mismas condiciones.
// 2026-12-22: +3 en las dos por «erp-listas-y-ficha-ampliadas», «erp-cartera-y-libro-ampliados» y
// «erp-tpv-ampliado» (veinte funciones de ERP), en las mismas condiciones.
// 2026-12-22: +3 en las dos por «portal-portada-ampliada», «portal-busqueda-y-ordenes» y
// «portal-avisos-y-estado» (veinte funciones del portal), en las mismas condiciones.
// 2026-12-22: +3 en las dos por «calcus-formato-ampliado», «calcus-datos-ampliados» y
// «calcus-revisar-el-libro» (veinte funciones de Calcus), en las mismas condiciones.
// 2026-12-22: +3 en las dos por «diapos-objetos-ampliados», «diapos-contenido-ampliado» y
// «diapos-presentar-ampliado» (veinte funciones de Diapos), en las mismas condiciones.
// 2026-12-22: +3 en las dos por «certipdf-leer-comodo», «certipdf-recomponer-paginas» y
// «certipdf-anotar-y-sacar» (veinte funciones de CertiPDF), en las mismas condiciones.
// 2026-12-24: +9 en las dos por «mail-conversacion-a-fondo», «mail-orden-de-la-bandeja»,
// «mail-redactor-con-red», «photos-subida-y-seleccion-ampliadas»,
// «photos-albumes-papelera-y-repetidas-ampliados», «photos-editor-y-ficha-ampliados»,
// «notes-varias-y-partes», «notes-editor-escritura» y «notes-encontrar-y-organizar» (veinte
// funciones y cincuenta mejoras de Mail, Photos y Notepads), en las mismas condiciones.
// 2026-12-27: +7 en las dos. NO son funciones nuevas: la web ya las tenía y este registro no
// las nombraba, así que nadie las veía faltar en Fyne («mail-remitente-verificado»,
// «contacts-interacciones», «office-enlaces-publicos», «calcus-vistas-de-filtro»,
// «bases-conexiones», «rooms-ficha-de-persona» y «rooms-sonido-de-aviso»). El código de Fyne
// llega con la entrada; falta la ventana real.
// 2026-12-27: +8 en las dos por lo mismo («diapos-proteccion», «diapos-temas-propios»,
// «diapos-disposiciones», «diapos-subtitulos», «office-actividad», «office-plantillas-publicar»,
// «drive-organizar-pdf» y «mail-imprimir»), también con el código de Fyne hecho.
// 2026-12-28: +4 en las dos por lo mismo («docus-dibujos», «docus-informe-power-bi»,
// «office-llamar-desde-el-documento» y «calcus-datos-externos»): la web ya los tenía sin nombrar
// y llegan con el código de Fyne hecho.
// 2026-12-28: +2 en las dos por «bases-datos-externos» y «bases-informes» (Sytue Dashboards,
// ADR 0103): solo en la web. En Fyne se lee la tabla alimentada como cualquier otra y la
// actividad cuenta lo nuevo; faltan el asistente de orígenes y las pantallas de informes.
// 2026-12-28: +3 en las dos por «photos-galeria-con-carril»,
// «photos-editor-ajustes-y-perspectiva» y «photos-editor-capas-y-retoque». Las dos primeras
// llegan a la web y a Fyne a la vez, y la tercera, el mismo día: falta la ventana real.
// 2026-12-28: móvil −1 porque la forma Marco se retira (ADR 0104): ya no hay qué ver.
// 2026-12-28: +1 en las dos por «photos-editor-capas-completas», que llega a la web y a Fyne a
// la vez: falta la ventana real.
// 2026-12-28: +1 en las dos por «photos-editor-filtros-completos», en las mismas condiciones.
// 2026-12-28: +1 en las dos por «photos-editor-otras-fotos», en las mismas condiciones.
// 2026-12-28: +1 en las dos por «photos-editor-selecciones», en las mismas condiciones.
// 2026-12-29: +1 en las dos por «photos-editor-retoque-completo», en las mismas condiciones.
// 2026-12-29: +1 en las dos por «photos-editor-pintura», en las mismas condiciones.
// 2026-12-29: +1 en las dos por «photos-editor-pinceles-propios», en las mismas condiciones.
// 2026-12-29: +1 en las dos por «photos-editor-tamanyo-y-lienzo», en las mismas condiciones.
// 2026-12-29: +1 en las dos por «photos-editor-forma», en las mismas condiciones.
// 2026-12-29: +1 en las dos por «photos-editor-ayudas», en las mismas condiciones.
// 2026-12-30: +1 en las dos por «photos-editor-vista», en las mismas condiciones.
// 2026-12-30: +1 en las dos por «photos-editor-visores», en las mismas condiciones.
// 2026-12-30: +1 en las dos por «photos-editor-historial», en las mismas condiciones.
// 2026-12-30: +1 en las dos por «photos-editor-formas», en las mismas condiciones.
// 2026-12-30: +1 en las dos por «photos-editor-nodos», en las mismas condiciones.
export const TOPE_DEUDA = { escritorio: 174, movil: 198 } as const;

/**
 * DÓNDE SE CIERRA LA DEUDA. Una sola sección y no tres cadenas: las tres que
 * había —«Gio — móvil nativo en Gio: primera build verificada», «Gio — lo que
 * hacía la shell de Fyne y el escritorio en Gio aún no» y su concatenación—
 * apuntaban a un puerto CANCELADO y, comprobado el 2026-09-21, a secciones que
 * NUNCA existieron con ese título en roadmap.md. Pasaron porque el gate solo
 * miraba que `deuda` no estuviera vacía. Ahora `paridad.test.ts` exige que lo
 * que va tras `§` sea un encabezado real del roadmap.
 *
 * Sin el nombre del toolkit dentro, a propósito: ha cambiado dos veces en un
 * mes y estos gates sobrevivieron precisamente por no nombrarlo.
 *
 * Si una entrada necesita precisar, la prosa va DELANTE y la referencia al
 * final: `Lo que sea — ${ROADMAP_NATIVAS}`.
 */
const ROADMAP_NATIVAS =
  'docs/roadmap.md § Apps nativas sin webview — y paridad de superficies (decisión 2026-09-17)';
const DEUDA_AMBAS = `escritorio y móvil — ${ROADMAP_NATIVAS}`;
const DEUDA_MOVIL = `móvil — ${ROADMAP_NATIVAS}`;

export const FUNCIONES_PARIDAD: FuncionParidad[] = [
  // --- Transversal (suite) -------------------------------------------------
  {
    id: 'shell-topbar',
    nombre: 'TopBar global (buscador, app switcher, campanita, cuenta)',
    producto: 'suite',
    web: true,
    // Desde el 2026-09-21 la TopBar es SOLO de la web (encargo v4 §3): en
    // nativo hay un cromo propio —el de la suite en Gio, retirada el 2026-09-23— con
    // campana, cuenta, «Salir» y el lanzador a un botón, y el conmutador de
    // productos son atajos de teclado (⌘/Ctrl+0…9) y, en el móvil, el del
    // propio sistema. Eso NO es deuda: es el diseño, y el gate lo vigila con
    // la regla `topbar-solo-web`. Lo que sí falta en las tres superficies de
    // Gio es el BUSCADOR federado, y por eso la fila sigue en 'planificado'.
    // 2026-11-05: «Cargar más resultados» en `/buscar` cuando el Hub dice que quedan, la
    // página siguiente por `offset` y sin repetir, en web (`unirPaginas`, `?paginas=`) y en
    // la pantalla Buscar del Hub de Fyne (`UnirBusqueda`, `api.Hub.SearchDesde`). Código y
    // tests del driver hechos; sin ventana real aún.
    // 2026-11-06: aterriza en el primer resultado nuevo también en Fyne (foco y a la vista),
    // avisa si una página falla o llega vacía (`search.loadMoreFailed`) y, sin más en el
    // Hub, el «N de M» es lo enseñado (`totalAMostrar` / `TotalAMostrar`). Sin ventana real.
    // 2026-11-07: BARRA ÚNICA en el teléfono: la topbar acoge la barra de la app (`BarraMovil`
    // de @sytue/ui, portada desde AppShell, AdminShell, Rooms y ERP) y pliega la suite tras
    // el avatar; en Fyne, `ui.BarraSuite` sube la `ui.BarraMovil` del armazón a su fila y
    // despliega marca, buscador y campana con un ✕. Tests en las dos (happy-dom y driver);
    // en Fyne sin teléfono real.
    // 2026-11-07 (pulido): título en la misma x con ☰ o sin él (la marca del producto en su
    // sitio), nombre de MARCA (`nombreCorto` / `NombreCorto`, el del FyneApp.toml; test
    // `TestElNombreDeCadaProductoEsElDeLaWebYElDeSuToml`) sin repetir la cabecera de debajo
    // (`repiteLaBarra` / `CabeceraApp.RepiteLaBarra`), sin franjas claras (banco
    // `test/e2e/barra-unica.mjs` y `TestLaBarraUnicaNoDejaFranjasClaras`), y en Fyne la
    // cara de la suite sin selector de apps (`TestFyneNoTieneSelectorDeApps`).
    // 2026-11-09: la web pide lo enseñado en UNA búsqueda al Hub (`buscarPaginas`, `limit =
    // páginas × 20`; el Hub admite páginas de hasta 10 × SEARCH_LIMIT) y desaparece
    // `unirPaginas`; Fyne sigue pidiendo solo la página nueva.
    // 2026-11-25: en el teléfono, con la suite desplegada, el buscador ocupa la fila
    // mientras tiene el foco (`data-buscando` en TopBar.tsx; `layoutTelefono` en Fyne): de
    // 50/93 px a 260/330 a 320/390 en la web y de 137/207 a 256/326 en Fyne. Y el avatar
    // de la cuenta lleva pista y se llama «Cuenta de …» en las dos
    // (`PistasDeLaBarra.test.tsx`, `TestLaCuentaDeLaBarraDiceDeQuienEsYLoEnseñaEnSuPista`).
    // Y «atrás» pliega la suite desplegada antes de salir: `useMobileBack` en la web, y en
    // Fyne `Descartar` (Escape y el «atrás» de Android), que antes mandaba la app al fondo
    // (`TestAtrasYEscapePleganLaSuiteDelTelefono`). 2026-12-24: en el teléfono, arrastrar
    // desde el borde izquierdo pulsa el botón «atrás» que haya en pantalla, marcado con
    // `ui.EsAtras`; sin él, abre el menú (`gestoatras_test.go`; sin teléfono real). El buscador, para el lector: en la web
    // el combobox es el campo (`GlobalSearch.test.tsx`) y en Fyne el campo se llama
    // «Búsqueda global» y cada resultado, título y detalle
    // (`TestElBuscadorDeLaBarraSeNombraComoEnLaWeb`). Tests en las dos; en Fyne sin
    // ventana real.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'integracion-escritorio-so',
    nombre:
      'Integración con el escritorio: botones en los avisos, progreso y acciones en el icono, recientes, teclas de reproducción y compartir',
    producto: 'suite',
    // La web no llega al sistema: no cuenta en TOPE_DEUDA. Lo común y lo de cada sistema está en
    // `apps/nucleo/sistema/escritorio`; Windows y Linux solo se han compilado.
    web: false,
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'suite-paleta',
    nombre:
      'Paleta de la suite (⌘K / Ctrl+K): buscar en Sytue One y saltar a lo que cada app registra como capa',
    producto: 'suite',
    web: true,
    // Web: `ProveedorDePaleta` de @sytue/shell sobre `PaletaDeComandos` de @sytue/ui (D-DS-02).
    // Fyne: `ui.PaletaDeLaSuite`, que crea `ui.BarraSuite` y abre con ⌘K (ya no enfoca el
    // buscador de la barra), con capas registrables (`PonerCapa`/`QuitarCapa`), el filtro de
    // `filterCommands` (`ComandosQueCasan`, sobre `nucleo/buscar`), el «buscando» por capa,
    // la búsqueda en el Hub con dos letras y su pie de teclas (`ui.Tecla`). El ERP deja su
    // paleta propia y registra `erp:vistas`, `erp` y `erp:registros` como la web; Cloud y
    // Admin, las otras dos apps con capa en la web, no tienen app de Fyne. Tests del driver
    // y sección «paleta» del muestrario; sin ventana real aún.
    // 2026-11-17 (VENTANA-REAL-CI, ventana-real.yml 43985202886: Xvfb, llvmpipe de Mesa
    // 22.3.6): vista en ventana real la parte de Sytue One. Ctrl+K abre la paleta en Hub,
    // ERP y Mail; con dos letras busca en el Hub y agrupa por producto (Drive, Contacts);
    // las flechas mueven la opción activa e Intro abre la elegida (sytue-contacts:…). Las
    // capas del ERP NO se han visto: cada tirada estrena dispositivo y el ERP se queda en
    // «Configurar este dispositivo» (cliente cifrado), que en solo lectura no se completa.
    // Sigue en `planificado` hasta verlas.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'suite-forma-carril',
    nombre:
      'Forma de la suite (Carril): menú lateral de color con señal ámbar, barra superior clara con la esquina de marca y tarjetas blancas',
    producto: 'suite',
    web: true,
    // En Fyne: `apps/nucleo/tokens` lee appearance.css encima de colors.css, así que el
    // carril sale de la MISMA hoja que en la web; `ui.Lateral` y las piezas propias de
    // cada app piden los tokens `sidebar-*` por su nombre (no hay cascada), `ui.BarraSuite`
    // pinta la barra clara con la esquina de marca y `ui.Tarjeta` es la superficie blanca.
    // Guardianes del driver en `apps/fyne/ui` (píxeles y contraste en los tres modos).
    // Escritorio: vista en ventana real el 2026-10-05 (`ventana-real.sh`, Xvfb con el GL
    // de Mesa) en Mail, Drive y Hub, a 1280 y a 360, en claro, oscuro y traslúcido. En el
    // teléfono el menú es el cajón, que pinta el mismo `ui.Lateral`, y la barra estrecha
    // es carril entera (<768 px), con sus tests del driver; falta verlo en un teléfono.
    // Es la única forma desde la ADR 0104: «Marco», y el selector para cambiarla, se
    // retiraron a la vez de la web y de las nativas.
    // En la portada del Hub, 2026-11-05: cada evento de «Hoy» es un enlace que abre ESE
    // evento en Calendar (la vista de día en la fecha de la instancia), en web
    // (`rutaDelEvento`) y Fyne (`RutaDelEvento`, `FilaEvento` pulsable). Tests del driver
    // hechos; esta parte aún sin verla en ventana real.
    // 2026-12-06: «Reciente» con productos en el repositorio privado (ADR 0078, enmienda
    // «One lee la actividad de los repositorios privados»). En las dos, una línea encima
    // de la lista dice cuáles faltan (`recent.onDevice`: `Reciente.tsx` y `/actividad`;
    // `Lanzador.Reciente.SinLeer`). Fyne va más allá: lee la de Notes, Bases y el ERP de
    // sus repositorios, la mezcla con la del Hub y la abre en la app del producto
    // (`apps/fyne/cmd/hub/actividad.go`). Tests en las dos; esta parte aún sin verla en
    // ventana real.
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'suite-color',
    nombre:
      'Color de la suite: petróleo, azul cobalto o el de cada app, con su selector en el menú de cuenta',
    producto: 'suite',
    web: true,
    // ADR 0071. En Fyne: `apps/nucleo/tokens` lee los bloques `[data-color]` (y el del
    // producto, `[data-app]`) de las MISMAS hojas, con su cascada; el color viaja por los
    // ajustes compartidos (`ajustes.json`, campo `color`) y el menú de cuenta lo elige
    // junto a la apariencia, con las claves de la web. El color por defecto de la
    // organización llega en el id_token (`org_color`) y lo guarda la sesión: persona →
    // organización → casa. Tests del driver
    // en `apps/nucleo/tokens`, `apps/fyne/sesion` y `apps/fyne/ui`. Escritorio: visto en
    // ventana real el 2026-10-05 (`ventana-real.sh --color`, Xvfb con el GL de Mesa) en
    // Mail, en cobalto y en «el de cada app», en los tres modos y con el selector abierto.
    // Falta verlo en un teléfono.
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'notificaciones-so',
    nombre: 'Notificaciones del sistema operativo',
    producto: 'suite',
    web: false,
    // Lo hacía el shell de Wails (`beeep`), retirado el 2026-09-23; en Fyne es
    // `escritorio.Avisar` de apps/nucleo/sistema: avisa cuando LLEGA una notificación
    // del Hub, y pulsarlo lleva a su destino en Linux, macOS, Windows y Android. Con
    // la app cerrada: el Hub en la bandeja en escritorio y, en Android, su servicio en
    // primer plano (`escritorio.MantenerAvisos`, tipo specialUse). Los
    // avisos por acción local de la shell de Fyne («Archivo guardado») no se portan:
    // eso lo dice la interfaz. En 'planificado' hasta verlo en cada sistema.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'abrir-en-aplicacion',
    nombre: 'Deep links «abrir en la aplicación» (sytue-<producto>://)',
    producto: 'suite',
    web: false,
    // En Fyne: `apps/fyne/scripts/empaquetar.sh` registra el esquema de cada app
    // por sistema, el enlace llega a la instancia que ya está abierta
    // (`apps/fyne/sesion/instancia.go`) y el `open?url=<https>` de la web
    // (`openInApp.ts`) lo traduce `api.DesdeLaWeb` a la página que se miraba:
    // Docus, Calcus y Diapos abren su documento y Drive su carpeta. Sigue en
    // 'planificado' hasta verlo en una ventana de verdad de cada sistema.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'modo-offline-cola',
    nombre: 'Modo sin conexión con cola de sincronización',
    producto: 'suite',
    web: true,
    // Gio sabe si el SERVIDOR contesta (`offline.Monitor`) y lo enseña; cola de
    // mutaciones no tiene. La de Fyne era un simulacro sobre datos sembrados.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'campanita-hub',
    nombre: 'Avisos del Hub como notificaciones (sesión OIDC PKCE + sondeo)',
    producto: 'suite',
    web: true,
    // Nativo: login con el navegador (PKCE, redirect a loopback), campana en la
    // barra con sondeo del Hub cada minuto (lo era en Gio, retirado) y aviso por
    // el centro de notificaciones del SO. La diferencia honesta con la web: ahí
    // el aviso es instantáneo (SSE); en nativo llega con el reloj del sondeo.
    // 2026-11-05: en la bandeja del Hub el punto azul de un aviso sin leer es un botón
    // «Marcar como leído» que marca ese solo, sin abrirlo: web (`MarcarLeido` de
    // @sytue/shell) y Fyne (`BotonLeido`, `Vista.marcarLeido`). Sin ventana real aún.
    // 2026-11-06: con «Sin leer» el aviso marcado sale de la lista, y el foco pasa a la fila
    // del siguiente (o del anterior si era el último), en web y Fyne (`devolverFoco`).
    // 2026-11-25: la bandeja va por días («Hoy», «Ayer», la fecha); cada aviso lleva un
    // «…» con «Marcar como no leído» y «Silenciar avisos como este» (origen + tipo), y
    // «Marcar todas» con un producto elegido marca solo las suyas (`read_all?source=`),
    // en web (`NotificationsInbox`, `desleer` y `leerTodos(origen)` de @sytue/shell) y
    // Fyne (`PorDiaAvisos`, `menuDe`, `Vista.desmarcar`); también en el almacén privado
    // de One (`MarkUnread`, `MarkAllReadDe`). Tests del driver hechos; sin ventana real.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },

  // --- Mail ----------------------------------------------------------------
  {
    id: 'mail-bandeja-carpetas',
    nombre: 'Bandeja con carpetas',
    producto: 'mail',
    web: true,
    // Código y tests del driver hechos (auditoría del 2026-10-01); falta verla en una
    // ventana real para subir el escritorio a 'si'.
    // 2026-11-05: «Deshacer» en el aviso del triaje (archivar, papelera, spam, mover;
    // fila, lector, teclas y lote), cada mensaje a su carpeta de origen, en web y en
    // Fyne (`origenesDeMovimiento` en las dos, con sus tests). Sin ventana real aún.
    // Diferencia a propósito, que no se ve: deshacer durante una búsqueda, la web
    // vuelve a pedir la búsqueda y la carpeta de debajo en el acto; Fyne relanza la
    // búsqueda y marca la carpeta (`listaCaducada`) para pedirla al salir de ella.
    // Al salir de la búsqueda las dos listas quedan iguales.
    // 2026-11-05: filtros rápidos de la lista (no leídos, destacados, con adjuntos) en
    // web y Fyne (`filtrarConversaciones` / `FiltrarConversaciones`). Sin ventana real.
    // 2026-11-06: el tope de páginas automáticas del filtro vacío no cuenta los
    // repintados con una página en camino, en las dos (`pasoDelFiltroVacio` /
    // `pintarLista`).
    // 2026-11-05: atajos x (marcar), Esc (vaciar selección), l (Etiquetar) y v (Mover
    // a…) en web y Fyne, y en la hoja de «?». Sin ventana real.
    // 2026-11-25 (producto): «Redactar» es el «+» flotante, redondo, abajo a la
    // derecha y en todos los anchos —`BotonFlotante` en web y en Fyne, antes solo en
    // el teléfono—, y deja el botón primario del menú lateral. Guardianes:
    // `boton-flotante.test.ts` y `apps/fyne/ui/botonflotante_test.go`.
    // Sin ventana real aún.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'mail-mensajes-backend',
    nombre: 'Lista, lectura y envío reales vía JMAP',
    producto: 'mail',
    web: true,
    // Código y tests del driver hechos (auditoría del 2026-10-01); falta verla en una
    // ventana real para subir el escritorio a 'si'.
    // 2026-11-05: «Compartir en Rooms» desde el lector — web por el intent
    // share-to-chat del Hub, Fyne por el esquema de Rooms (`api.RutaCompartir`, como
    // Drive nativo); el mismo texto (`textoParaRooms`). Sin ventana real aún.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'estados-vacios',
    nombre: 'Estados vacíos ilustrados (Tinta y papel)',
    producto: 'suite',
    web: true,
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'suite-traer-mis-datos',
    nombre:
      '«Trae tus datos»: traerse uno su correo, archivos, agenda y contactos de Google o Microsoft 365',
    producto: 'suite',
    web: true,
    // La pieza común de Mail, Drive, Calendar y Contacts (`ImportData` de @sytue/shell; en
    // Fyne, `ui.ImportarDatos`, con los mismos nombres en `importacion.ts`).
    // 2026-11-25, en las dos superficies: un botón por CUENTA y no por conexión —la misma
    // cuenta conectada varias veces, o para Drive, Meet, Chat o Teams, salía como varios
    // «Traerlo de…» idénticos—, con la cuenta en el rótulo si hay más de una del mismo
    // proveedor; la cuenta que ya está trayendo no se ofrece otra vez; una conexión que no
    // puede leer sale apagada y con el motivo; una línea por contenido con lo traído y
    // cuándo terminó, sin sumar dos veces la misma cuenta; y el motivo de un fallo
    // (conexión caducada, falta la delegación) con «Reintentar», que sigue donde se quedó.
    // Los orígenes los unifica la pasarela (`GET /migrations/self/origins`) y lanzar es
    // idempotente por cuenta y contenido. Código de Fyne y tests del driver hechos; falta
    // verlo en una ventana real.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'portal-portada-ampliada',
    nombre:
      'Unirse a la reunión, cuenta atrás, mañana y esta semana, últimos correos sin leer, relojes de otras zonas, almacenamiento usado, ordenar y ocultar apps, avisos sin leer en cada app, y fijar o quitar en Reciente',
    producto: 'suite',
    web: true,
    // 2026-12-22: lo personal se guarda en cada dispositivo, por persona y organización, con
    // los mismos casos (`apps/hub/testdata/portada.json`). Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'portal-busqueda-y-ordenes',
    nombre:
      'Filtros de búsqueda por app y fecha, búsquedas recientes, copiar enlace, buscar y acotar en Actividad, órdenes del portal en ⌘K, crear contacto, nota o canal, y calculadora en la búsqueda',
    producto: 'suite',
    web: true,
    // 2026-12-22: la calculadora lee los mismos casos en web y Go
    // (`nucleo/buscar/testdata/calculos.json`). Sin ventana real ni teléfono.
    // 2026-12-28, Fyne: si la búsqueda no encuentra nada, la IA entiende la frase y se dice
    // «Entendido como…» con la salida a las palabras exactas (`entendido.go`). Solo en la página
    // de búsqueda: en la barra de la suite y en ⌘K falta.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'portal-avisos-y-estado',
    nombre:
      'Buscar en los avisos, agrupar los repetidos, marcar varios a la vez y mensaje de estado con caducidad en el menú de cuenta',
    producto: 'suite',
    web: true,
    // 2026-12-22: la caducidad del estado la aplica el cliente. Sin ventana real ni
    // teléfono.
    // 2026-12-28, Fyne: cada app se calla entera o «Por tipo» (`avisos_tipos.go`).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'erp-dashboard-resumen',
    nombre: 'Dashboard con las cifras reales del backend (resumen)',
    producto: 'erp',
    web: true,
    // En Fyne, la portada (`apps/erp/bienvenida.go`, la `Bienvenida` de ErpApp.tsx)
    // pinta las tres cifras del resumen —ventas, libro y pendiente de cobro— con las
    // del servicio, y cada una abre su vista.
    // 2026-11-12, en las dos superficies: bajo las tres cifras, la facturación de los
    // doce últimos meses en barras con su mes debajo (`FacturacionMes.tsx` +
    // `facturacionMensual.ts`; en Fyne, `apps/erp/facturacion_mes.go`, mismos nombres),
    // pedida al motor de informes con `agrupar: fecha:mes`. Código de Fyne y tests del
    // driver hechos; falta verlo en una ventana real.
    // 2026-11-25: la tarjeta «Trae tus datos de otro programa» de la portada y su
    // asistente (Holded, Odoo, Salesforce y Business Central; `ImportarDesde.tsx`) también
    // en Fyne (`apps/erp/importar_desde.go`, mismos programas, objetos y claves, que el test
    // compara con la web y con los mapeos del servicio), solo para quien administra. Sin
    // ventana real aún.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'erp-facturas-lista',
    nombre: 'Lista de facturas de cliente (CRUD genérico)',
    producto: 'erp',
    web: true,
    // La lista y la ficha, de este modelo y de los demás; de momento solo lectura.
    // 2026-11-05, en las dos superficies (`lib/importacion.ts`; en Fyne,
    // `apps/erp/importacion.go`, mismos nombres):
    //   · importar CSV con vista previa simulada y «Deshacer» del lote en el aviso.
    //   · libro diario y sumas y saldos por período (`components/periodo.ts`; en Fyne,
    //     `apps/erp/periodo.go`), con el selector junto al título.
    //   · «Deshacer» en el aviso de «Movido a la papelera», de la ficha y del lote
    //     (`lib/papelera.ts`; en Fyne, `apps/erp/papelera.go`).
    //   · el estado vacío propio de la Papelera (`components/vacio.ts`; en Fyne,
    //     `vacioDeLista` en `apps/erp/lista.go`).
    // 2026-11-08, web: en el teléfono, mantener pulsada una fila la marca y saca la barra
    //   del lote (con algo marcado, cada fila enseña su casilla), como `filasMovil` +
    //   `FilaERP.AlMarcar` en Fyne; y las tres KPI del panel se abren con el teclado.
    // Código de Fyne y tests del driver hechos; falta verlo en una ventana real.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  // La cartera, en las dos superficies (2026-11-25; `Cartera.tsx`, `vencimiento.ts` y
  // `MayorCuenta` de `Libro.tsx`; en Fyne, `apps/erp/cartera.go`, mismos nombres):
  //   · antigüedad de lo pendiente de cobro y de pago en cinco tramos y productos bajo su
  //     stock mínimo, en la portada (Fyne: tarjetas de líneas, sin las barras);
  //   · estado de cuenta en la ficha de un contacto: facturado, pagado, pendiente y
  //     vencido a los dos lados, y sus facturas, las abiertas primero;
  //   · «Vencida · N d» en la lista y en la ficha de una factura abierta cuyo vencimiento
  //     pasó (Fyne la pone en lugar del estado), y «Enviar recordatorio de pago», que el
  //     historial apunta como recordatorio;
  //   · el libro mayor de una cuenta desde el sumas y saldos (Fyne: con un selector de
  //     cuenta bajo la tabla, que no tiene celdas que se pulsen);
  //   · y, en la lista, el recuento y la suma de lo filtrado, la exportación en el orden
  //     de la lista y Ctrl+S (⌘S) para guardar la ficha también desde un campo.
  // Código de Fyne y tests del driver hechos; falta verlo en una ventana real.
  {
    id: 'erp-cartera',
    nombre:
      'Cartera: antigüedad de cobros y pagos, estado de cuenta, bajo stock mínimo, libro mayor, vencidas y recordatorio de pago',
    producto: 'erp',
    web: true,
    // 2026-12-28, Fyne: la antigüedad se mira en cobros o en pagos y cada tramo es una barra
    // que abre sus facturas; el mayor se abre pulsando la cuenta en el sumas y saldos
    // (`mayor.go`). Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'erp-punto-de-venta',
    nombre: 'Punto de venta (TPV): catálogo, cesta y cobro en efectivo o con tarjeta',
    producto: 'erp',
    web: true,
    // `PuntoVenta.tsx`, en la web desde el 2026-10-04. Estuvo sin apuntar porque el
    // trinquete de `paridad-pantallas.test.ts` deriva de las páginas `.astro` y de
    // `packages/ui`, y esta es una pantalla entera DENTRO de una app de una sola página.
    // 2026-11-12, Fyne (`apps/erp/tpv.go`, ERP-08): catálogo con búsqueda y categorías,
    // cesta con cantidades e IVA por tipo, abrir y elegir caja, cliente, efectivo con
    // cambio o tarjeta, y la venta hecha con «Imprimir factura» y «Abrir»; el botón va
    // en el carril entre Tareas y Banco. El cobro reintenta con la MISMA operación
    // (`CobrarTPV` en `apps/nucleo/api/erp_tpv.go`).
    // 2026-11-25, Fyne (ERP-09): imágenes de producto (las teselas con foto y «Imágenes»
    // para subirlas, `tpv_imagenes.go`), «Crear presupuesto» con la cesta y el cobro
    // incierto guardado antes de enviarlo en el almacén sin conexión de la suite, a nombre
    // de la cuenta, que vuelve al abrir la app con la misma operación (`tpv_pendiente.go`;
    // el `erp-tpv`/`cobro` de la web). Falta verlo en una ventana real.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'erp-listas-y-ficha-ampliadas',
    nombre:
      'Filtrar por un campo, vistas guardadas, elegir columnas, tablero por etapas, calendario, anterior y siguiente, registros relacionados, aviso de contacto duplicado y tarea suelta',
    producto: 'erp',
    web: true,
    // 2026-12-22: mismos casos en las dos (`apps/fyne/apps/erp/testdata/*.json`); las vistas
    // y las columnas son de cada dispositivo. `syerp` se despliega antes que la web y las
    // apps. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'erp-cartera-y-libro-ampliados',
    nombre:
      'Rectificativa en borrador, recordatorio de pago en lote, facturas de cada tramo, previsión de cobros y pagos, resultados y balance por grupos, fechas propias y CSV del diario, el mayor y el sumas y saldos',
    producto: 'erp',
    web: true,
    // 2026-12-22: previsión, resultados y balance son informativos. Sin ventana real ni
    // teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'erp-tpv-ampliado',
    nombre:
      'Leer códigos de barras, importe exacto y billetes rápidos, aparcar y recuperar ventas y cierre de caja con arqueo',
    producto: 'erp',
    web: true,
    // 2026-12-22: lo aparcado es de cada persona, organización y caja, en el dispositivo; el
    // arqueo queda en el historial de la sesión. Sin ventana real, teléfono ni lector
    // físico.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-subida',
    nombre: 'Subida de fotos (Drive + indexar)',
    producto: 'photos',
    web: true,
    // Fotos en Gio enseña, marca favoritas, descarga y manda a la papelera.
    // 2026-11-25: syphotos mide, indexa y deriva HEIC (`miniatura`, HEVC en Go puro), así
    // que la foto del iPhone subida sin convertir desde Windows o Linux —la web o la copia
    // de Fyne— sale en la galería. Y en el escritorio la copia con la app cerrada la
    // despierta el Hub desde la bandeja (`sesion.DespertarTareasEnFondo`). Sin ventana real.
    // 2026-11-25 (producto): «Añadir fotos» es el «+» flotante, redondo, abajo a la
    // derecha y en todos los anchos —`BotonFlotante` en web y en Fyne—, y deja el botón
    // relleno de la barra de la galería (en el estado vacío sigue, con su rótulo).
    // Guardianes: `boton-flotante.test.ts` y `TestAnyadirFotosEsElMasFlotante`. Sin
    // ventana real aún.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-galeria-justificada',
    nombre: 'Galería en filas justificadas y jerarquía de mandos',
    producto: 'photos',
    web: true,
    // Cada foto con su proporción (`.filas`), la barra de selección como barra de
    // contexto, el visor en un solo tamaño de mando y el menú por foto de la papelera.
    // El código de Fyne está hecho (`photos.Filas`, la misma cuenta que flexbox, atada
    // a las medidas de Chromium) y pasa los tests del driver; FALTA verla en una
    // ventana real, así que se queda en 'planificado'. Dos diferencias conocidas con
    // la web: «Seleccionar el mes» conserva su forma anterior (en la web ya es el
    // `Button` de la casa) y las pestañas no suben a 44 px con el dedo.
    // La barra de selección lleva el corazón: «Añadir a favoritas» si falta alguna (solo
    // pide las que cambian) o «Quitar de favoritas», lleno, si todas lo son. Web
    // (`favoritasEnLote.ts`) y Fyne (`planFavoritas`), con tests en las dos.
    // Una búsqueda sin aciertos es un estado vacío: «Ninguna foto coincide con…», con
    // «Borrar búsqueda» (devuelve el foco al buscador) y ampliar mientras se pueda. Web
    // (`sinResultados.ts`) y Fyne (`sinResultados`, `vacioDeBusqueda`), con tests.
    // 2026-11-12: las flechas van de foto en foto por su sitio en pantalla (cruzan los
    // meses), con Inicio y Fin; igual en la lista y la cuadrícula de Drive. Web
    // (`@sytue/ui` `navegacionRejilla.ts`) y Fyne (`ui.MoverFocoEnRejilla`; la lista de
    // Drive con el resalte de `widget.List`), con los mismos casos en las dos.
    // 2026-11-24 (auditoría estética nativa): la favorita lleva el corazón LLENO en las
    // dos, y con el dedo solo está en las favoritas (la web con `pointer-coarse:hidden`);
    // se marca desde el visor o seleccionando. Una diferencia del teléfono en Fyne: por
    // debajo de `sm` las pestañas inactivas van solo con su icono (las seis con rótulo
    // cortaban «Compartid…»).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-visor-navegacion',
    nombre: 'Visor: anterior y siguiente a la vista, deslizar entre fotos y ampliar donde se toca',
    producto: 'photos',
    web: true,
    // Las flechas de 48 con el filete del tono `media`, la franja de objetivo pegada al
    // canto con ratón, deslizar con el dedo (la misma regla en `decidirDeslizamiento`) y
    // la anterior y la siguiente pedidas antes de verlas; el tamaño real abierto en el
    // punto pulsado y el doble toque. El pellizco no tiene pareja en Fyne: su driver móvil
    // no dice de qué dedo es cada arrastre. El código de Fyne está hecho y pasa los tests
    // del driver; falta verlo en una ventana real.
    // En el visor de un álbum, «Usar como portada del álbum» (pulsado en la que ya lo es)
    // junto a «Quitar del álbum», y «Renombrar» en la cabecera del álbum: web
    // (AlbumView.tsx) y Fyne (`ponerPortada`, `renombrarAlbum`), con tests en las dos.
    // La cabecera del visor dice «12 / 240» («12 / 100+» con páginas por pedir) tras el
    // nombre, e Inicio y Fin saltan a la primera y a la última cargada: web
    // (`posicionVisor.ts`) y Fyne (`posicionVisor`, `saltoVisor`), con tests en las dos.
    // 2026-11-25: F (favorita) y E (editor) en el visor y «/» al buscador de la galería;
    // «Ver el original en Sytue Drive» en el menú de descargar; «Descargar el álbum» y
    // «Restaurar todo» en la papelera (`POST /trash/restore`): web (`lib/atajos.ts`,
    // AlbumView.tsx, Trash.tsx) y Fyne (`atajos.go`, `AlAbrirEnDrive`, `descargarAlbum`,
    // `restaurarTodo`), con tests en las dos. Sin ventana real.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-describir-ia',
    nombre: 'Descripción de fotos con IA (alt text)',
    producto: 'photos',
    web: true,
    // Sytue AI no está en Gio: se fue con `gui/ia.go`.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-organizar-ia',
    nombre: 'Organizar en álbumes con IA: propuesta revisable antes de crear y «Deshacer»',
    producto: 'photos',
    web: true,
    // 2026-11-26: en «Álbumes», parte de las fotos que no están en ninguno (200 por
    // pasada), describe las que no tienen nada (50, que se cobran), pide la propuesta en
    // UNA llamada de texto y la enseña —título editable, cuántas, miniaturas y casilla—
    // antes de crear; lo que se llama como un álbum que ya existe va a ese, y el aviso
    // trae «Deshacer». Web (`OrganizarConIA.tsx`, `lib/organizarIA.ts`, `/api/agrupar`) y
    // Fyne (`organizar.go`, `api.AgruparFotos`), con la misma instrucción y el mismo
    // lector (los casos de `apps/nucleo/api/testdata/agrupar.json`) y sus tests en las
    // dos. Las cifradas no entran, como en describir. 2026-12-05, en ventana real (Fyne,
    // Xvfb, producción; artefacto `ventana-real-8`): en «Álbumes» salen «Organizar en
    // álbumes» y «Organizar con IA» con su explicación. Falta pulsarlo en ventana real:
    // la tirada es de solo lectura y pedir la propuesta llama a la IA, que se cobra.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-galeria-y-albumes-ampliados',
    nombre:
      'Ir a un mes o a una fecha, tamaño de las miniaturas, agrupar por día, mes o año, seleccionar todo, invertir y peso total, selección dentro de un álbum, añadir fotos desde el álbum y comparar dos fotos',
    producto: 'photos',
    web: true,
    // 2026-12-22: mismos casos en las dos (`apps/fyne/apps/photos/testdata/*.json`); en
    // Fyne, tests del driver y capturas en claro y oscuro a 1280 y a 390. Sin ventana real
    // ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-edicion-y-visor-ampliados',
    nombre:
      'Rehacer, filtros de un toque, enderezar, copiar y pegar ajustes, girar varias, editar etiquetas, copiar la imagen, descargar en tamaño reducido y pase configurable',
    producto: 'photos',
    web: true,
    // 2026-12-22: enderezar es un paso nuevo de la receta: syphotos se despliega antes que
    // la web y las apps. Copiar la imagen no está en el teléfono, donde el portapapeles solo
    // lleva texto. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-cifradas-ampliadas',
    nombre:
      'Selección múltiple de fotos cifradas, mandarlas a la papelera, renombrar y borrar álbumes cifrados y el visor cifrado completo',
    producto: 'photos',
    web: true,
    // 2026-12-22: la papelera es la de Drive, y al restaurar vuelven con su favorita y sus
    // álbumes. En lote, la web descarga los originales y Fyne exporta JPEG. Sin ventana real
    // ni teléfono.
    // 2026-12-28, Fyne: preguntar a Sytue AI por una foto cifrada, con el aviso al lado y solo
    // a petición (ADR 0098).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-subida-y-seleccion-ampliadas',
    nombre:
      'Subir al álbum abierto, pegar una imagen, parar y reintentar la subida, búsquedas recientes, etiquetar varias, recuerdos como presentación o álbum, ver en la galería y comparar de 2 a 10 fotos',
    producto: 'photos',
    web: true,
    // 2026-12-24. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-albumes-papelera-y-repetidas-ampliados',
    nombre:
      'Buscar, ordenar y fijar álbumes, buscar y ordenar dentro de un álbum, seleccionar varias en la papelera, descartar repetidas, foto sugerida y deshacer al quitar, mover o restaurar',
    producto: 'photos',
    web: true,
    // 2026-12-24: los fijados y las repetidas descartadas son de cada dispositivo. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-editor-y-ficha-ampliados',
    nombre:
      'Histograma, ajuste automático, comparar con cortina, marco del recorte con asas y tercios, proporciones verticales, mis filtros, ajustes de la toma y descargar el original',
    producto: 'photos',
    web: true,
    // 2026-12-24: los filtros propios son de cada dispositivo. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-galeria-con-carril',
    nombre:
      'Galería con el carril de la suite, una cabecera fija por vista y las opciones en el menú «…», y crear desde el «+» flotante',
    producto: 'photos',
    web: true,
    // 2026-12-28. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-editor-ajustes-y-perspectiva',
    nombre:
      'Ajustes de luz, color, detalle y efectos agrupados, y corregir la perspectiva en vertical y en horizontal',
    producto: 'photos',
    web: true,
    // 2026-12-28. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-editor-capas-y-retoque',
    nombre:
      'Capas de ajuste, de texto y de forma con opacidad, fusión y máscara, pincel, lazo, varita, clonar, corregir, licuar, ojos rojos, punto gris, tablas de color y corrección de lente',
    producto: 'photos',
    web: true,
    // 2026-12-28. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-editor-capas-completas',
    nombre:
      'Grupos, recorte a la capa de debajo, bloqueo, enlace, etiquetas, búsqueda y estados de capas, máscaras compuestas, por canal y por frecuencias, fusión por tonos, degradados de muchos colores y efectos de capa',
    producto: 'photos',
    web: true,
    // 2026-12-28. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-editor-filtros-completos',
    nombre:
      'Recolorear, normales, fórmulas, iluminación, desenfoques por puntos y por profundidad, mediana, bilateral, tramas elegidas en su espectro, polvo y rayas, Voronoi, polares, espejos y desplazar, y tablas de color que entran y salen en cuatro formatos',
    producto: 'photos',
    web: true,
    // 2026-12-28. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-editor-otras-fotos',
    nombre:
      'Poner como capa otra foto de la galería, con su edición, repetirla como motivo, aplicarla con una fórmula y usarla de mapa para desplazar',
    producto: 'photos',
    web: true,
    // 2026-12-28. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-editor-selecciones',
    nombre:
      'Seleccionar con marcos, lazos, varita, pincel, objeto o sujeto, por color, luz, canal o capa; retocar, mover y girar la selección, verla de cinco maneras, guardarla con su nombre o en un fichero, y capas en un solo canal',
    producto: 'photos',
    web: true,
    // 2026-12-28. Sin ventana real ni teléfono. Los mismos casos en las dos
    // (`apps/nucleo/photos/seleccion/testdata/seleccion.json`).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-editor-retoque-completo',
    nombre:
      'Rellenar con lo de alrededor, manchas, parche, clonar y corregir con giro, tamaño y volteo o desde otra foto, el dedo, aclarar por tonos, licuar con malla y zonas congeladas, capas de retoque, separación de frecuencias, y copiar, cortar o rellenar lo seleccionado',
    producto: 'photos',
    web: true,
    // 2026-12-29. Sin ventana real ni teléfono. Los mismos casos en las dos
    // (`apps/nucleo/photos/retoque/testdata/retoque.json`).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-editor-pintura',
    nombre:
      'Pintar en una capa con treinta y dos pinceles, píxel a píxel, mezclando la pintura o cambiando un color por otro, borrar también el fondo o un color parecido, volver con el pincel a como estaba, bote, dos colores, simetría y estabilizador',
    producto: 'photos',
    web: true,
    // 2026-12-29. Sin ventana real ni teléfono. Los mismos casos en las dos
    // (`apps/nucleo/photos/pintando/testdata/pintando.json`). La presión y la inclinación del lápiz
    // solo se notan en la web: Fyne no las cuenta.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-editor-pinceles-propios',
    nombre:
      'Hacerse un pincel o cambiar uno —formas, papel, dinámica y puntas de dentro—, sacarlo de una imagen o de lo seleccionado, ordenarlos en clases, buscarlos, y abrir y guardar ficheros de pinceles, también ABR',
    producto: 'photos',
    web: true,
    // 2026-12-29. Sin ventana real ni teléfono, y sin un ABR de Photoshop de verdad. Los mismos casos
    // en las dos (`apps/nucleo/photos/puntas/testdata/{biblioteca,editar}.json`), y el mismo JSON
    // guardado en el dispositivo.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-editor-tamanyo-y-lienzo',
    nombre:
      'Cambiar el tamaño de la imagen y del lienzo, recortar a una medida, a lo seleccionado o fuera de la foto, con guías, enseñar lo recortado y enderezar por una línea, con lo de encima en su sitio',
    producto: 'photos',
    web: true,
    // 2026-12-29. Sin ventana real ni teléfono. Los mismos casos en las dos
    // (`apps/nucleo/photos/encuadrar/testdata/*.json` y `marco-{recorte,medida}.json`).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-editor-forma',
    nombre:
      'Doblar la foto con una malla, ponerla en perspectiva por sus esquinas en uno o dos planos, moverla con anclas, y editar de frente una superficie o una foto de 360°',
    producto: 'photos',
    web: true,
    // 2026-12-29. Sin ventana real ni teléfono. Lo que hace cada gesto es el mismo código en las dos
    // (`apps/nucleo/photos/deformar`), y lo que la web dibuja por su cuenta se contrasta con
    // `deformar/testdata/dibujo.json`.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-editor-ayudas',
    nombre:
      'Reglas, guías, columnas, márgenes y cuadrículas sobre la foto, que lo que se mueve se pegue a ellas y a las demás capas, y medir distancias, áreas y separaciones, también en su medida de verdad',
    producto: 'photos',
    web: true,
    // 2026-12-29. Sin ventana real ni teléfono. Los mismos casos en las dos
    // (`apps/nucleo/photos/ayudas/testdata/casos.json`), y lo de cada persona, con el mismo JSON
    // guardado en el dispositivo.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-editor-vista',
    nombre:
      'Ampliar y girar la vista de la foto con la rueda, los dedos, el teclado o la lupa, con navegador, vistas guardadas, segunda vista, cuadrícula de píxeles y más detalle de cerca',
    producto: 'photos',
    web: true,
    // 2026-12-30. Sin ventana real ni teléfono. Los mismos casos en las dos
    // (`apps/fyne/apps/photos/testdata/mirada.json`).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-editor-visores',
    nombre:
      'Photos: visores de la luz y los colores, medidas del histograma, información del puntero y muestras de color',
    producto: 'photos',
    web: true,
    // 2026-12-30. Los dibuja el mismo código en las dos (`apps/nucleo/photos/visores`), y lo que la web cuenta por
    // su cuenta pasa los mismos casos (`testdata/casos.json`). Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-editor-historial',
    nombre:
      'Photos: historial de la edición, con lo que se dejó al cambiar de idea, y capturas a las que volver, en una capa o en otra foto',
    producto: 'photos',
    web: true,
    // 2026-12-30. Las cuentas pasan los mismos casos en las dos (`apps/nucleo/photos/historia/testdata/casos.json` y
    // `apps/fyne/apps/photos/testdata/historial.json`). Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-editor-formas',
    nombre:
      'Photos: veinticinco formas con sus medidas, códigos QR, degradados y líneas con rayas, puntas y presión',
    producto: 'photos',
    web: true,
    // 2026-12-30. Las dibuja el mismo código en las dos (`apps/nucleo/photos/trazado`), y lo que hace cada gesto pasa
    // los mismos casos (`trazado/testdata/mandos.json`). Girar al dibujar, en Fyne solo con la R. Sin ventana real
    // ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'photos-editor-nodos',
    nombre: 'Photos: dibujar curvas con la pluma, tocar sus nodos y juntar formas',
    producto: 'photos',
    web: true,
    // 2026-12-30. Las curvas las cambia el mismo código en las dos (`apps/nucleo/photos/trazado`), y qué nodo se toca
    // pasa los mismos casos (`trazado/testdata/nudos.json`). Mover un nodo sin sus asas, en Fyne solo con Ctrl. Sin
    // ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'mail-redaccion-offline',
    nombre: 'Redacción en cola sin conexión',
    producto: 'mail',
    web: true,
    // Cola no hay, tampoco en la web: lo que la web tiene es la copia del borrador en el
    // dispositivo. Fyne ya la tiene (MAIL-05, `apps/fyne/apps/mail/copialocal.go`, en el
    // almacén cifrado y contada al cerrar sesión), probada con el servicio falso caído;
    // sigue en `planificado` hasta verla en una ventana real sin red.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'mail-cuerpo-html',
    nombre: 'Cuerpo HTML del correo con su maqueta y contenido remoto bloqueado',
    producto: 'mail',
    web: true,
    // La web lo pinta en un iframe aislado. 2026-12-29: Fyne lo pinta con sus cajas, tablas,
    // colores y `@media` (`notes.LeerCorreo`), y de noche lo oscurece como la web; también
    // `flex`, rejillas, fondos con imagen o degradado, SVG, justificado y `letter-spacing`. Lo
    // que lleva `position` se queda en su sitio del flujo, y la letra es siempre la de la suite.
    // Visto en una ventana real de Linux con correo de ejemplo; falta la cuenta de auditoría y
    // un teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'mail-plantillas',
    nombre: 'Plantillas de respuesta guardadas en la cuenta e insertables al redactar',
    producto: 'mail',
    web: true,
    // 2026-11-11 (D-MAIL-06): la web las crea, edita y borra en Ajustes de Mail y las
    // inserta como texto plano desde el menú «Plantillas» del redactor; el servicio las
    // guarda por cuenta (/api/v1/templates).
    // 2026-12-27: Fyne ya las tiene, en Ajustes y en el pie del redactor
    // (`apps/mail/plantillas.go`), del servicio o de la bóveda. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'mail-remitente-verificado',
    nombre: 'El lector dice si el remitente es quien dice ser (SPF, DKIM y DMARC)',
    producto: 'mail',
    web: true,
    // 2026-12-27: «Verificado» junto a la dirección, o el aviso antes del cuerpo, con los mismos
    // casos en las dos (`apps/mail/testdata/remitente-verificado.json`). El correo de la bóveda y
    // el de cuentas externas no traen el resultado, tampoco en la web. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'mail-posponer-silenciar',
    nombre: 'Posponer una conversación hasta una fecha y silenciar un hilo',
    producto: 'mail',
    web: true,
    // 2026-11-12 (D-MAIL-07): la web pospone desde el lector (fechas fijas o a mano),
    // enseña cuándo vuelve en «Pospuestos» y silencia desde «Más acciones»; el servicio
    // devuelve los vencidos y archiva las respuestas a lo silenciado.
    // 2026-11-16 (PEND-MAIL-07): Fyne ya lo tiene (`apps/fyne/apps/mail/posponer.go`): el
    // reloj junto a archivar con las mismas fechas fijas y «Elegir fecha y hora…»,
    // silenciar y «Volver a Recibidos» en «Más acciones», y en «Pospuestos» la fila dice
    // cuándo vuelve, con su reloj; fuera, la fecha de llegada. Probado con el servicio
    // falso del driver; sigue en `planificado` hasta verlo en una ventana real contra el
    // servicio. En el modo privado no se ofrece (es del servicio).
    // 2026-11-16 (PEND-MAIL-FRANJAS): el lector de Fyne enseña las franjas de la web
    // («Pospuesto hasta…» con «Volver a Recibidos», «Has silenciado…» con «Dejar de
    // silenciar»). Posponer, silenciar y lo vuelto arriba de Recibidos revisados en las
    // capturas del driver (TestLasCapturasDePosponerYSilenciar); el listón de 'si' es la
    // ventana real, que necesita la cuenta de auditoría: sigue en `planificado`.
    // 2026-11-17 (VENTANA-REAL-CI): la cuenta de auditoría ya tiene los tres hilos
    // (pospuesto, silenciado y vuelto; los deja sembrar-auditoria.mjs) y ventana-real.yml
    // los recorre, pero Mail en la ventana real (43985202886) se queda en «Cifrado de
    // extremo a extremo · Configurar este dispositivo»: dispositivo nuevo en cada tirada y
    // configurarlo escribe, que el solo lectura corta. No se ha visto: sigue en `planificado`.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'mail-lectura',
    nombre: 'Auto-avance tras archivar, gestos de deslizar en la lista y remitentes de confianza',
    producto: 'mail',
    web: true,
    // 2026-11-12 (D-MAIL-08): la web abre la conversación siguiente al archivar, tirar o
    // mover la abierta, desliza las filas con el dedo (archivar / papelera, ajustable) y
    // enseña sin preguntar las imágenes de los remitentes de confianza; el servicio lo
    // guarda por cuenta (/api/v1/reading-prefs y /api/v1/trusted-senders). Fyne aún no
    // lo tiene (y su cuerpo de correo no pinta imágenes: ver «mail-cuerpo-html»). Los
    // catálogos de Fyne ya llevan los textos. 2026-12-06: Fyne ya abre la siguiente al
    // archivar, tirar, mover, marcar como spam, bloquear o borrar para siempre la abierta,
    // también en cuentas externas (`autoavance_test.go`), solo en el modo «la siguiente»:
    // no tiene «Ajustes → Lectura». Los gestos y los remitentes de confianza, aún no.
    // 2026-12-06: Fyne ya tiene «Ajustes → Lectura» con los tres modos del auto-avance
    // y «Deshacer el envío» con su ventana de 5 a 30 s (`preferencias_test.go`), y con el
    // correo en la bóveda las dos se guardan en el dispositivo, en la web y en Fyne,
    // porque el servicio las tiene congeladas. Los gestos y los remitentes de confianza
    // siguen sin estar en Fyne (y los remitentes, con la bóveda, tampoco en la web).
    // 2026-12-24: los gestos de la lista y los remitentes de confianza ya están en Fyne, y
    // se pueden quitar desde los ajustes. Solo falta verlo en una ventana real y un teléfono.
    // 2026-12-28, Fyne: el texto del mensaje se elige y se cita solo eso al responder, y hay
    // respuesta rápida al pie de la conversación.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'mail-enviar-y-archivar',
    nombre:
      'Enviar y archivar al contestar, copiar la dirección del remitente y ver un correo como texto sin formato',
    producto: 'mail',
    web: true,
    // 2026-11-25: «Enviar y archivar» archiva la conversación contestada DESPUÉS de salir
    // el envío (también por la bóveda), con el «Deshacer» del triaje; «Copiar la
    // dirección» en «Más acciones» del lector. «Ver como texto sin formato» era solo de
    // la web; desde el 2026-12-06 también es un conmutador por tarjeta en el lector con
    // formato de Fyne, cuando el correo trae su propio texto (`textoplano_test.go`).
    // Ese día, también en las dos y sin entrada propia: «Marcar todo como leído» (en
    // Fyne, y con el correo en la bóveda en la web, de uno en uno porque el núcleo no
    // acepta lotes; también mover, marcar y etiquetar varios, en las dos: `deUnoEnUno`),
    // preguntar antes de enviar sin asunto, «Expandir todo / Plegar todo»
    // en el lector, «Para: …» en Enviados, Borradores y Salida, cuánto hace que llegó en
    // la cabecera, el vacío de cada carpeta, y en Fyne el pie «Cargar más» y lo buscado
    // marcado en los resultados.
    // Con ellos, sin entrada propia: «g» + letra para ir a Recibidos, Enviados, Borradores
    // y Archivo, el aviso de adjunto olvidado en los 26 idiomas y las fechas fijas al
    // programar. Web y Fyne con sus tests; sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'mail-buscador',
    nombre: 'Buscador de la lista (asunto/remitente)',
    producto: 'mail',
    web: true,
    // Código y tests del driver hechos (auditoría del 2026-10-01); falta verla en una
    // ventana real para subir el escritorio a 'si'.
    // 2026-12-28, Fyne: el panel de búsqueda dice los operadores que se pueden teclear.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },

  {
    id: 'mail-cuentas-externas',
    nombre:
      'Cuentas externas en Mail (Gmail, Outlook, Yahoo, iCloud, IMAP y POP3) con sus avisos y errores',
    producto: 'mail',
    web: true,
    // 2026-11-06: «Añadir cuenta» con OAuth (Gmail, Outlook, Yahoo), iCloud como preajuste
    // de IMAP con contraseña de app, e IMAP/POP3 a mano; sin filas fantasma ni repetidas
    // («ya conectada» abre la que hay y lleva el foco a ella), errores que dicen qué pasó
    // (cancelado, sin permiso de correo, caducado) y solo las cuentas con buzón en Mail.
    // Web y Fyne (`correo_externo.go`, con sus tests del driver). Sin ventana real aún.
    // En Fyne el inicio de sesión espera al navegador 10 min (no los 45 s de una llamada),
    // con «Cancelar» y el aspa activos mientras; en la web la página entera va al proveedor.
    // Las carpetas de la cuenta salen traducidas, con glifo y en el orden del lateral, con
    // vectores comunes (`apps/fyne/apps/mail/testdata/carpetas-externas.json`).
    // El lateral: la sección «Cuentas de correo externas» va siempre y la primera, encima
    // de «Carpetas», con «Añadir cuenta de correo» al final (web `ExternalAccountsSection`,
    // Fyne `seccionExternas`; el alta ya no está en «Ajustes» de Fyne). Se actualiza al
    // volver del proveedor y al conectar o desconectar, con el diálogo abierto, y si las
    // cuentas no cargan lo dice con «Reintentar».
    // iCloud: enlace a account.apple.com para la contraseña de app, aviso propio si el LOGIN
    // falla (`externalMail.icloudAuthError`), «iCloud Mail» en la lista y la nube en el
    // lateral; las carpetas de iCloud llegan con su rol por nombre o SPECIAL-USE.
    // Fase B (estilo Apple Mail), en curso: el modelo puro del lateral (`arbolDeBuzones`:
    // buzones unificados por rol y una sección por cuenta con estado y no leídos) en web
    // (`components/buzones.ts`) y Fyne (`apps/mail/buzones.go`) con vectores comunes
    // (`apps/fyne/apps/mail/testdata/arbol-de-buzones.json`), y el lateral lee
    // `GET /external-mail/summary` (carpetas y no leídos de cada cuenta en una petición).
    // El lateral ya lo dibuja (web `MailboxesSection`/`ExternalAccountsSection`, Fyne
    // `seccionBuzones`/`seccionExternas`): «Buzones» arriba con Todos los buzones de
    // entrada, Enviados… de todas las cuentas y Sytue, cada uno desplegable en la carpeta
    // de cada cuenta, y cada cuenta como rama plegable con sus carpetas traducidas, glifo
    // y contador, o «Requiere volver a iniciar sesión» / reintentar en su sitio. La rama
    // es `SidebarItem expanded` en @sytue/ui.
    // Una carpeta externa se abre en el panel principal, con la lista y el lector de
    // siempre (web `selectedExternal` + `vistaExterna.ts`, Fyne `Buzon.externa` +
    // `vista_externa.go`): leer, destacar, archivar, tirar, spam y «Mover a…» van al
    // proveedor de su cuenta; responder y «Redactar» con su carpeta salen de ella, y una
    // franja dice si hay que volver a
    // iniciar sesión. «Todos los buzones de entrada» abre la Entrada de todas mezclada por
    // fecha, con vectores comunes (`testdata/mezcla-de-entradas.json`); su triángulo va
    // aparte (`SidebarItem onToggle`). El mini-buzón del diálogo se retiró. Un POP3
    // mezclado ahí se lee sin triaje (`sinAccionesExternas` / `Buzon.sinAcciones`), y
    // desconectar la cuenta a la vista vuelve a la Entrada de Sytue.
    // El «De» del redactor de Sytue lista la principal, los alias y los compartidos y,
    // detrás, cada cuenta externa que envía (`remitentes`, web `components/remitentes.ts`
    // y Fyne `apps/mail/remitentes.go`, vectores en `testdata/remitentes.json`); con una
    // externa elegida el correo sale por `/external-mail/{id}/send` con
    // `expected_address`, sin deshacer ni «Programar», y las imágenes del texto van como
    // adjuntos. Responder y «Redactar» desde una cuenta la preseleccionan; el redactor
    // propio de la cuenta se retiró.
    // Al terminar el alta la hoja se cierra, la Entrada de la cuenta queda elegida con su
    // rama desplegada y un aviso dice qué cuenta se conectó (web `onOpenAccount(…, true)`
    // + toast y `reveal` de `ExternalAccountsSection`; Fyne `cargarCuentas` + `Avisar`).
    // «Todos los enviados» y «Todos los borradores» se abren también mezclados por fecha,
    // con su triángulo aparte (`ROLES_MEZCLADOS` / `rolesMezclados`, vectores en
    // `testdata/buzones-mezclados.json`); en «Todos los borradores» el de Sytue reabre el
    // redactor y el de una cuenta se lee. Archivo, Spam y Papelera solo se despliegan. El
    // refresco de 30 s pide solo las carpetas del buzón a la vista.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'mail-privado-drive-importar-imap',
    nombre:
      'Con el correo privado: Guardar y Adjuntar de Drive, «Trae tus datos» y «Clientes de correo»',
    producto: 'mail',
    web: true,
    // 2026-12-04: la web los ofrece también con el correo en la bóveda; la app de Fyne los
    // deja fuera A PROPÓSITO al montar el buzón privado (`nuevoBuzon`, vigilado por
    // `TestLoQueSeQuedaFueraNoVuelveSinDecidirlo` en `apps/fyne/cmd/mail/private_test.go`)
    // porque con la bóveda no funcionan. «Guardar en Drive» sube el adjunto descifrado al
    // Drive del servidor, que con el Drive en la bóveda está congelado; «Trae tus datos»
    // importa con `Email/import` por el JMAP del buzón, que contesta «congelado»
    // (`guardLegacyPrivateMail`); y un cliente IMAP lee el buzón del servidor, al que ya no
    // llega nada. No es código por portar: falta su versión privada. 2026-12-05: la web
    // tampoco los ofrece ya con el buzón en la bóveda (`useCorreoEnBoveda`, vigilado por
    // `boveda-sin-servidor.test.tsx` y `lector-boveda.test.tsx` de apps/mail); antes los
    // ofrecía y fallaban siempre. 2026-12-05, más tarde: en la web, «Guardar en Drive» y
    // «Adjuntar de Drive» FUNCIONAN con la bóveda: van contra el Drive de la bóveda, que la
    // puerta del correo abre sola (`client/driveDeLaBoveda.ts`, `client/driveCifrado.ts`);
    // guardar cifra aquí el adjunto descifrado y lo sube a «Attachments», y adjuntar baja
    // el fichero cifrado, lo descifra aquí y lo adjunta como copia (con el Drive aún en el
    // servidor, el selector de siempre, con enlaces). Vigilado por `drive-boveda.test.ts`,
    // `drive-boveda-solo.test.tsx`, `lector-boveda.test.tsx` y `boveda-sin-servidor.test.tsx`.
    // Quedan fuera, en las dos, «Trae tus datos» y «Clientes de correo». Y en Fyne,
    // igual: los dos van contra el Drive de la bóveda (`cifrado.DriveOficina.Abierto`, la
    // vía de la ofimática), que se abre solo al pulsar y la acción espera a que abra;
    // adjuntar baja el fichero descifrado y lo adjunta con sus bytes (`ConDriveCifrado`
    // en apps/fyne/apps/mail, con los mismos textos que la web). Lo que sigue
    // 'planificado' en las dos es «Trae tus datos» y «Clientes de correo».
    // 2026-12-06: «Trae tus datos» VUELVE con la bóveda, en la web y en Fyne a la vez. La
    // pasarela manda cada correo a `POST /api/v1/messages/import` de services/mail, que
    // con el buzón en la bóveda lo sella en la cola cifrada de la cuenta como el SMTP
    // (`mail.receive`, sobre de `apps/nucleo/mail/model/ingress.go`), y el receptor del
    // núcleo —el mismo en Fyne y en la web, compilado a WASM— lo guarda en su carpeta
    // con su fecha y sus marcas (`apps/nucleo/mail/import_folder.go`). Vigilado por
    // `boveda-sin-servidor.test.tsx` (web), `TestLoQueSeQuedaFueraNoVuelveSinDecidirlo`
    // (Fyne) y `TestBovedaRecibeLoImportadoEnSuCarpeta` (núcleo); `lector-boveda.test.tsx`
    // vigila el lector, no esto. El estado NO cambia: sigue fuera «Clientes de correo»,
    // porque un cliente IMAP lee el buzón del servidor y no puede abrir lo cifrado sin un
    // puente local que abra la bóveda. Por eso TOPE_DEUDA no se toca.
    // 2026-12-22: el servidor rechaza IMAP y SMTP con el correo en la bóveda, y el portal,
    // «Conecta tus dispositivos» del Hub nativo (`apps/fyne/apps/hub/clientes_externos.go`),
    // Mi cuenta (`vault.mailClientsUnavailable`) y el perfil de Apple ya no los dan. El
    // estado NO cambia: falta el puente local.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: 'escritorio y móvil — docs/roadmap.md § Mail, bóveda y cifrado',
  },
  {
    id: 'mail-boveda-ampliada',
    nombre:
      'Con el correo en la bóveda: operadores de búsqueda, reglas al llegar y sobre lo que ya se tiene, editar una regla y darse de baja de una lista',
    producto: 'mail',
    web: true,
    // 2026-12-22: las aplica el dispositivo (`apps/nucleo/mail/reglas.go`), el mismo código
    // en las dos. En Fyne, tests del driver y capturas en claro y oscuro a 1280 y a 390. Sin
    // dos dispositivos reales, ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'mail-lector-ampliado',
    nombre:
      'Adjuntos en un ZIP y vistos sin bajarlos, aviso de enlace engañoso, contador de rastreadores, copiar el código de verificación, reenviar como adjunto, usar como correo nuevo y ver cabeceras y original',
    producto: 'mail',
    web: true,
    // 2026-12-22: mismos casos en las dos (`apps/fyne/apps/mail/testdata/*.json`). Sin
    // ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'mail-bandeja-y-redactor-ampliados',
    nombre:
      'Fijar conversaciones, aviso de lo enviado sin respuesta, búsquedas recientes y guardadas, lista compacta, no leídos en el título, varias firmas, aviso de destinatarios de fuera y minimizar el redactor',
    producto: 'mail',
    web: true,
    // 2026-12-22: lo que se recuerda es de cada dispositivo. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'mail-conversacion-a-fondo',
    nombre:
      'Buscar en la conversación, copiarla como texto, ver todos sus adjuntos y los enlaces de un mensaje, plegar los mensajes de en medio, tamaño del texto, cuándo se marca como leído y aviso de primera vez',
    producto: 'mail',
    web: true,
    // 2026-12-24: casos compartidos en `apps/fyne/apps/mail/testdata`. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'mail-orden-de-la-bandeja',
    nombre:
      'Mover y descargar una selección, ir a una carpeta por su nombre, buscar solo en la carpeta, búsquedas guardadas con nombre en el lateral, remitentes importantes, recordatorios, limpiar lo de un remitente y qué ocupa más',
    producto: 'mail',
    web: true,
    // 2026-12-24: importantes, recordatorios y nombres son de cada dispositivo. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'mail-redactor-con-red',
    nombre:
      'Respuesta por defecto, copia para mí, pasar a CCO con muchas direcciones, reducir fotos, arrastrar ficheros, pegar listas de direcciones, hora del último guardado y enviar ahora un programado',
    producto: 'mail',
    web: true,
    // 2026-12-24: una foto que no se puede reducir entra entera y se dice, porque puede llevar
    // la ubicación. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'mail-imprimir',
    nombre: 'Imprimir una conversación entera',
    producto: 'mail',
    web: true,
    // 2026-12-27: la web imprime con el navegador; Fyne compone un PDF con el formato, las
    // imágenes y las tablas de datos, sin colores, y se lo da al sistema
    // (`mail/imprimir.go`). Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },

  // --- Drive ---------------------------------------------------------------
  {
    id: 'drive-almacenamiento-externo',
    nombre: 'Asistente de almacenamiento externo con consentimiento OAuth2 y acceso desde Hub',
    producto: 'drive',
    web: true,
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'drive-subir-descargar',
    nombre: 'Subir y guardar en disco',
    // 2026-11-05: «Subir» flotante en el teléfono (`MobileFab`; en Fyne,
    // `BotonFlotante` en la `CapaFlotante` de la pantalla), en «Mi unidad» y con red.
    // Código de Fyne y tests del driver hechos; falta verlo en un teléfono.
    // 2026-11-25: «Subir» pasa al menú del «+» flotante de crear, en todos los anchos
    // (el de «Nuevo», con «Subir» delante), y deja la cabecera.
    producto: 'drive',
    web: true,
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'drive-compartir',
    nombre: 'Compartir fichero',
    producto: 'drive',
    web: true,
    // Lo hacía la suite en Gio (retirada el 2026-09-23): el panel de enlaces,
    // crearlos y revocarlos, contra los mismos `/shares` del servicio que la web.
    // 2026-11-05: «Copiar enlace» en el «⋯», detrás de «Compartir enlace»: el enlace
    // interno (`enlaceInterno` en la web, `enlaceDe` en Fyne), también sin red. Código
    // de Fyne y tests del driver hechos; falta verlo en una ventana real.
    // 2026-11-06: también en el «⋯» de Recientes y Destacados, que en la web es el
    // mismo `ActionsMenu` (en Fyne, `accionesPlano`).
    // 2026-11-09: «Mostrar en su carpeta» en el «⋯» de Recientes, Destacados y los
    // resultados de búsqueda, y la carpeta de Recientes y Destacados se abre en «Mi
    // unidad» (`lib/ubicacion.ts`, `?path=&select=`; en Fyne, `apps/drive/ubicacion.go`
    // con las migas de `RutaHasta`). Sin red, solo si la carpeta está en la caché.
    // Código de Fyne y tests del driver hechos; falta verlo en una ventana real.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  // La papelera en lote (2026-11-05): «Deshacer» en el aviso de «N elementos enviados
  // a la papelera», con los 10 s del de un solo elemento, que restaura cada uno por su
  // id en tandas de cuatro (`lib/lote.ts`; en Fyne, `apps/drive/lote.go`) y dice
  // cuántos no volvieron. Y «Vaciar papelera» con su confirmación, que purga cada
  // elemento por su id con el mismo `enTandas`/`EnTandas`. Código de Fyne y tests del
  // driver hechos; falta verla en una ventana real. 2026-11-06: el «Deshacer» recarga
  // lo que se ve al pulsarlo —otra carpeta, o la Papelera— y no lo de cuando se tiró.
  // 2026-12-22: con la bóveda, las dos eliminan de verdad (ADR 0097): vaciar es una sola
  // operación (`api.Drive.BatchPurge`) y no hay cuenta atrás, que lo cifrado no caduca solo.
  {
    id: 'drive-papelera-lote',
    nombre: 'Papelera en lote: deshacer el envío de una selección y vaciarla',
    producto: 'drive',
    web: true,
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'drive-filtro-tipo',
    nombre: 'Filtrar la carpeta por tipo y pasar de un fichero al siguiente en la vista previa',
    producto: 'drive',
    web: true,
    // 2026-11-25: en «Mi unidad» de la bóveda (`PrivateFileBrowser`), «Todo / Carpetas /
    // Documentos / PDF / Imágenes / Vídeo y audio» sobre lo ya descifrado
    // (`lib/tipos.ts`: el servicio no ve los ficheros y no puede filtrarlos), y
    // «Anterior / Siguiente», también con ← y →, en la vista previa, entre los ficheros
    // que se ven. Con ellos, sin entrada propia: la ruta entera con `Migas`, la hoja de
    // atajos con lo que esta vista atiende, «Mostrar en su carpeta» en Recientes,
    // Destacados y la búsqueda, y «Borrar la búsqueda» en su estado vacío (este también
    // en Fyne: `TestUnaBusquedaSinNadaSeBorraDesdeElVacio`). 2026-12-06: también en Fyne,
    // con el mismo vector de casos que la web (`apps/drive/testdata/tipos.json`, que
    // comprueban `tipos_test.go` y `lib/tipos.test.ts`) y «Anterior / Siguiente» con ←, →,
    // Escape y «2 de 7» en la vista previa (`vista_pasar_test.go`); lo que no tiene visor
    // enseña su ficha en vez de un error, en las dos. Código y tests del driver hechos;
    // falta verlo en una ventana real. El mismo día la bóveda de la web se puso a la par
    // del Drive de servidor y de Fyne, sin entrada propia porque Fyne ya lo tenía: ordenar,
    // lista o cuadrícula, selección con Mover y Papelera en lote, «Mostrar en su carpeta»
    // con el elemento marcado, Recientes por días, el velo de soltar y la barra de subida
    // (`PrivateFileBrowser.test.tsx`).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'drive-sistema-archivos',
    nombre: 'Drive en el sistema de archivos del SO',
    producto: 'drive',
    web: false,
    // El montaje FUSE de solo lectura se retiró con el escritorio de Wails
    // (2026-09-23) sin que nadie lo lanzara nunca desde la interfaz. En Fyne,
    // «Conectar Drive en este equipo» de Hub › Dispositivos: en Windows, archivos a
    // petición con caché sin conexión (Cloud Files, `apps/nucleo/nube`, verificado en
    // una VM, de ida y vuelta); en macOS y Linux, el montaje WebDAV del explorador
    // (`escritorio.MontarWebDAV`), sin caché: File Provider pide una cuenta de Apple
    // que firme (docs/operations.md#drive-integracion-nativa). En
    // 'planificado' hasta verlo desde el Hub en cada sistema.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: `escritorio, y en móvil File Provider (iOS); SAF (Android) hecho sin ver en un teléfono — ${ROADMAP_NATIVAS}`,
  },

  // --- Contacts ------------------------------------------------------------
  // Las acciones rápidas de la lista y la ficha (2026-11-05). Contacts no tenía
  // entrada propia: la app de Fyne (`apps/fyne/contactos`) se portó entera antes de
  // que este registro anotara funciones sueltas.
  //   · «Deshacer» en el aviso de «movido a la papelera», de uno (editor) o en lote
  //     (`client/deshacer.ts`; en Fyne, `contactos/deshacer.go`, mismos nombres): UNA
  //     petición a `/contacts/batch/restore`, que revive en el servicio lo último que
  //     se tiró de cada UID, y el recuento contra lo que el lote dijo que tiró. Si en
  //     esos diez segundos se recuperó a mano, no revive una copia más vieja (2026-11-06).
  //   · Destacar desde la fila: estrella al pasar el puntero, siempre con el dedo
  //     (`FavoriteToggle row`, botón con el nombre del contacto; en Fyne, `AlDestacar`
  //     de `FilaContacto`, que ignora otro toque mientras va la petición de ese UID).
  //     2026-11-06: en Fyne la estrella es un control propio (`estrellaFila`), con
  //     parada de teclado, Intro/Espacio, nombre «Destacar a …» y visible con el foco,
  //     como el `IconButton` de la web; antes era una zona del toque de la fila.
  //   · «Enviar correo a todos» y «Exportar (.vcf)» sobre la selección y sobre la
  //     etiqueta activa (`client/seleccion.ts`; en Fyne, `contactos/seleccion.go`).
  //     La web exporta las vCard que ya tiene; Fyne, desde el 2026-11-06, en UNA
  //     petición por tanda de doscientos (`/contacts/batch/vcard`, que el servicio
  //     manda en streaming), no una por contacto; si no queda ninguno vivo, avisa en
  //     vez de guardar un `.vcf` vacío.
  //   · Copiar cada correo, teléfono o dirección de la ficha con un clic
  //     (`CopyValue`; en Fyne, `botonCopiar` y `AlCopiar`).
  //   · 2026-11-09: tirar para actualizar recarga en sitio la lista, las etiquetas y
  //     los destacados sin perder la ficha abierta (la web absorbe `sytue:refresh`;
  //     Fyne ya lo hacía con `ui.RefrescarAlTirar`). Y la ficha web enseña el
  //     cumpleaños sin año (`BDAY:--MMDD`) como «15 de febrero», con el mismo lector
  //     que «Próximos cumpleaños» (`cumpleanosDe`). Fyne igual desde el 2026-11-09:
  //     el servicio proyecta el cumpleaños sin año en `birthday_no_year` (migración
  //     0007 de services/contacts, con el año de relleno de Apple incluido), y la ficha,
  //     «Próximos cumpleaños» y el aviso `form.birthdayPartial` del editor lo usan
  //     (`contactos/cumpleanos.go`).
  // Código de Fyne y tests del driver hechos; falta verlas en una ventana real.
  {
    id: 'contacts-acciones-rapidas',
    nombre: 'Acciones rápidas de la lista y la ficha de Contacts',
    producto: 'contacts',
    web: true,
    // 2026-11-25 (producto): «Nuevo contacto» es el «+» flotante, redondo, abajo a la
    // derecha y en todos los anchos —`BotonFlotante` en web y en Fyne, antes solo en
    // el teléfono—, y deja el botón primario del menú lateral. Guardianes:
    // `boton-flotante.test.ts` y `apps/fyne/ui/botonflotante_test.go`.
    // Sin ventana real aún.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },

  {
    id: 'contacts-ficha-ampliada',
    nombre:
      'Duplicar un contacto, copiar su ficha y su enlace, enviar un SMS, nota rápida con fecha, compañeros de la misma organización, relaciones que abren su ficha y crear una etiqueta al ponerla',
    producto: 'contacts',
    web: true,
    // 2026-12-21: la ficha dice además qué años cumple y cuánto falta. Mismos casos en
    // `ficha-ampliada.test.ts` y `contactos/entorno_test.go`; en Fyne, con sus tests del
    // driver y sus capturas en claro y oscuro a 1280 y a 390. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'contacts-interacciones',
    nombre: 'Interacciones recientes: los últimos correos y eventos con la persona de la ficha',
    producto: 'contacts',
    web: true,
    // 2026-12-27: de la búsqueda federada del Hub, solo al abrir la ficha y sin guardar nada.
    // Mismos casos en las dos (`contactos/testdata/interacciones.json`). Sin ventana real ni
    // teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'contacts-libreta-ampliada',
    nombre:
      'Operadores en el buscador, fichas incompletas, agrupar por organización, vistos recientemente, aviso de «ya existe», descartar duplicados, papelera entera, cumpleaños al calendario, y teléfonos y reunión de la selección',
    producto: 'contacts',
    web: true,
    // 2026-12-21: los operadores pasan los mismos casos en las dos
    // (`contactos/testdata/consulta.json`). Sin ventana real ni teléfono.
    // 2026-12-28, Fyne: la lista marca lo buscado, y las tarjetas de un .vcf que fallan quedan
    // «sin confirmar».
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },

  // --- Calendar ------------------------------------------------------------
  {
    id: 'contacts-orden-y-correos',
    nombre:
      'Ordenar por apellido, copiar los correos de la selección, compartir una ficha por correo y los aniversarios en «Próximos cumpleaños»',
    producto: 'contacts',
    web: true,
    // 2026-11-25: «Ordenar por apellido» en el menú de importar y exportar (y en el «…»
    // del teléfono), guardado por persona; «Copiar los correos» en la barra de selección,
    // sin el tope del enlace a Mail; «Compartir por correo» en el «⋯» de la ficha (el
    // redactor de Mail con la ficha en texto); el ANNIVERSARY en «Próximos cumpleaños».
    // Con ellos, sin entrada propia: la búsqueda por apodo, cargo, ciudad y nota y «#» a
    // la papelera. Web y Fyne con sus tests; sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'calendar-crear',
    nombre: 'Crear eventos',
    producto: 'calendar',
    web: true,
    // Código y tests del driver hechos (auditoría del 2026-10-01); falta verla en una
    // ventana real para subir el escritorio a 'si'.
    // 2026-12-06, web y Fyne a la vez con sus tests (happy-dom y driver), sin ventana
    // real: lo que ya terminó, en tenue en todas las vistas (`apagados.ts`/`apagados.go`);
    // la carga con la forma de la vista (eje de horas en semana y día, lista en la
    // agenda); el mini-mes marca la semana que se ve; el bloque de semana y día dice dónde
    // es; «Mostrar solo este calendario» / «Mostrar todos» en el «⋮» de cada calendario;
    // la cabecera de la semana abre el día; y en la vista rápida, si se repite y de qué
    // calendario es, «Copiar detalles» y «Escribir a las personas invitadas» (el
    // redactor de Mail con el organizador y los invitados, sin la propia dirección).
    // 2026-11-05: organizador e invitados con su respuesta (sí/quizá/no/sin responder)
    // en la vista rápida y en las píldoras del formulario, y guardar ya no devuelve a
    // todos a NEEDS-ACTION; web (`GuestList`, `parseGuests`) y Fyne
    // (`seccionInvitados`). Sin ventana real aún.
    // 2026-11-25: el organizador sale por su CN también en Fyne (`nombreOrganizador`):
    // el servicio lo guarda (`organizer_name`, migración 0028) del ORGANIZER del
    // iCalendar o del nombre de la sesión de quien organiza. Los eventos guardados antes
    // lo toman al volver a guardarse; hasta entonces Fyne enseña la dirección.
    // 2026-11-05: la búsqueda de eventos filtra por calendario propio y por periodo
    // (cualquiera, próximos, pasados, este mes, este año) en web (`periodRange`) y Fyne
    // (`rangoPeriodo`, `api.SearchEventsFiltrada`). Sin ventana real aún.
    // 2026-11-05: la píldora de la vista de mes lleva la hora de inicio desde `sm:`
    // (640 de ventana) en web (`EventChip`) y Fyne (`pildora.conHora`). Sin ventana real.
    // 2026-11-05: «?» abre la hoja de atajos en web (`lib/atajos.ts` + `ShortcutsModal`) y
    // Fyne (`calendario/atajos.go` + `ui.MostrarHojaAtajos`, la hoja de Mail subida a `ui`).
    // 2026-11-06: por debajo de sm: la vista de mes es el mes compacto del teléfono (semanas
    // que tocan el mes con su número ISO, puntos por evento, selección = cursor, lista del
    // día, cabecera ☰ · mes · hoy · +, aviso de pendientes en ☰, deslizar sobre los días y
    // asa) en web (`MesCompacto`, `modeloMesCompacto.ts`) y Fyne (`vistamescompacta.go`,
    // `mescompacto.go`), con los mismos vectores V1–V14 a los dos lados. La píldora
    // compacta de 9d1608ec5 se retira; la barra de día completo estrecha se queda porque la
    // usa la franja de la semana de Fyne (vistahoraria.go:330): ahí la web es px-1.5 +
    // truncate y Fyne px-0.5 + clip.
    // 2026-11-07: el selector de vista del cajón es 2×2 (`SelectorVista rejilla` /
    // `GrupoVista.Rejilla`), el título de la barra usa el hueco y baja a text-sm antes de
    // truncar (`AppShell` / `ui.BarraMovil`), `n`/`p` dan el paso de lo que se ve y el
    // primer pintado ya es compacto (`max-sm:hidden` / `VentanaInicial`).
    // 2026-11-08: el asa cambia entre mes, semana (el mes plegado) y agenda, y ES la vista:
    // el selector del cajón y el asa dicen lo mismo, y por debajo de sm: la semana es el
    // mes plegado (la rejilla horaria sigue desde sm:). Se arrastra con la hoja pegada al
    // dedo y al soltar se ajusta por recorrido y velocidad (`asaMes.ts` / `asames.go`, con
    // los mismos vectores A1–D3); toque, ↑/↓ e Inicio/Fin también. Web `slider` con
    // `aria-valuetext`; Fyne con la vista en el nombre. Con esto la franja estrecha de
    // día completo solo vive en el DÍA por debajo de sm:.
    // 2026-11-09: en el mes, el asa estira con resistencia (`alturaVisible` /
    // `AlturaVisible`, vector B4).
    // 2026-12-29 (producto): Calendar NO tira para refrescar, en ninguna vista: chocaba con
    // el asa que cambia de vista. En web, `pullToRefresh={false}` en `AppShell` y
    // `overscroll-behavior-y: none` para el del navegador; en Fyne, sus vistas no llevan
    // `ui.RefrescarAlTirar`. Se retiran las zonas sin refresco, que solo usaba la hoja.
    // 2026-12-29 (producto): en su lugar se pone al día SOLO, con la señal de cambios del
    // Hub, al volver a la app y cada cinco minutos. Los mismos plazos y el mismo trato en
    // las dos: `lib/refrescoSolo.ts` y `calendario/actualizar.go`.
    // 2026-11-25 (producto): «Crear evento» es el «+» flotante, redondo, abajo a la
    // derecha y en todos los anchos —`BotonFlotante` en web y en Fyne, antes solo en
    // el teléfono—, y deja el botón primario del menú lateral. Guardianes:
    // `boton-flotante.test.ts` y `apps/fyne/ui/botonflotante_test.go`.
    // En el mes compacto sustituye al «+» de la barra.
    // 2026-12-28: por debajo de sm: el DÍA es la hoja plegada a la semana con sus horas
    // debajo (TimeGrid con `telefono` / `vistadiacompacta.go`): deslizar las horas pasa de
    // día, tocar un hueco crea en su media hora, lo que ocupa el día entero va a la franja,
    // y el botón del título cambia entre la lista del día y sus horas. Con los mismos
    // vectores T1–E4 a los dos lados.
    // Sin ventana real aún.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'calendar-colores',
    nombre: 'Color por evento en la lista',
    producto: 'calendar',
    web: true,
    // Código y tests del driver hechos (auditoría del 2026-10-01); falta verla en una
    // ventana real para subir el escritorio a 'si'.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'calendar-evento-ics',
    nombre: 'Descargar un evento en .ics',
    producto: 'calendar',
    web: true,
    // La web guarda el `ical` que ya trae el evento (`icsDescarga.ts`). Fyne no lo
    // tiene a mano: necesita el recurso (el GET CalDAV del objeto o un
    // `/events/{id}/ics` REST) antes de ofrecer el botón.
    // 2026-11-25: el servicio ya da `GET /events/{id}/ics` (y el almacén privado su
    // objeto) y la vista rápida de Fyne, en panel y en hoja, ofrece «Descargar .ics» a
    // Descargas (`descargarEventoICS`), con sus tests del driver. Falta la ventana real.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'calendar-disponibilidad',
    nombre:
      'Mostrar como disponible, aviso de choques, posponer recordatorios, ocultar lo rechazado y compartir la disponibilidad',
    producto: 'calendar',
    web: true,
    // 2026-11-25: «Mostrar como» (TRANSP) en el formulario y la vista rápida, «Coincide
    // con…» contra lo cargado (`lib/solapes.ts` / `solapes.go`), «Posponer» 5–60 min en la
    // campana (`POST /reminders/{id}/snooze`), el ajuste «Mostrar eventos rechazados» y
    // «Compartir mi disponibilidad» (`lib/disponibilidad.ts` / `disponibilidad.go`). Web y
    // Fyne con sus tests (happy-dom y driver); sin ventana real ni teléfono.
    // 2026-12-06: con «Mostrar eventos rechazados», lo rechazado sale tachado y su nombre
    // accesible acaba en «· No asistirá», en las dos.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'calendar-so',
    nombre: 'Exportar al calendario del SO',
    producto: 'calendar',
    web: false,
    // El .ics hacia el calendario del sistema era de la shell de Fyne.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: `escritorio, y en móvil el calendario del sistema (EventKit) — ${ROADMAP_NATIVAS}`,
  },
  {
    id: 'calendar-evento-ampliado',
    nombre:
      'Enlaces pulsables, pegar varios invitados y sugerirlos desde Contactos, repetir cada N y por posición en el mes, duración rápida, plantillas, creación rápida, duplicar a otro día y color desde la vista rápida',
    producto: 'calendar',
    web: true,
    // 2026-12-22: los mismos casos en las dos (`calendario/testdata/comunes.json`). Nada de
    // esto escribe a nadie por su cuenta. En Fyne, con sus tests del driver y sus capturas en
    // claro y oscuro a 1280 y a 390. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'calendar-vista-ampliada',
    nombre:
      'Formato 12/24 h, primer día de la semana, segunda zona horaria, vista de 2 a 6 días y puntos de eventos en el mini-mes',
    producto: 'calendar',
    web: true,
    // 2026-12-22: son preferencias de cada dispositivo, con el mismo JSON en las dos
    // (`lib/preferencias.ts` y `calendario/ajustes.go`). Sin ventana real ni teléfono.
    // 2026-12-28, Fyne: lo cortado se lee al dejar el ratón encima, y los botones de la
    // cabecera dicen su tecla (`alpasar.go`).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'calendar-gestion-ampliada',
    nombre:
      'Conjuntos de calendarios, calendario por defecto, importar un .ics, unirse desde el recordatorio e imprimir o guardar en PDF',
    producto: 'calendar',
    web: true,
    // 2026-12-22: importar quita invitados, organizador y avisos por correo, y repetirlo no
    // duplica. La web imprime con el navegador; Fyne compone un PDF y se lo da al sistema.
    // Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },

  // --- Notepads ------------------------------------------------------------
  {
    id: 'notes-buscador',
    nombre: 'Buscador de notas',
    producto: 'notes',
    web: true,
    // Incluye el filtro del cuaderno: si oculta todas las notas que hay, el vacío dice
    // «ninguna nota coincide» y ofrece «Quitar el filtro» (lienzo y árbol), en las dos
    // superficies (`onQuitarFiltro` en NoteCanvas/NoteTree; `AlQuitarFiltro` en Fyne).
    // La búsqueda dice «Buscando…», cuántos resultados hay, y un fallo como fallo (con
    // «Reintentar»), no como «nada encontrado»; en la web el resultado se abre sin
    // recargar la página (Fyne ya lo abría en la propia ventana).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-eliminar',
    nombre: 'Eliminar nota',
    producto: 'notes',
    web: true,
    // Eliminar y mover de cuaderno dejan un aviso con «Deshacer» que deshace ESE paso
    // del historial (`deshacerEsta` / `DeshacerEsta`), no el último: web y Fyne.
    // Código y tests del driver hechos (auditoría del 2026-10-01); falta verla en una
    // ventana real para subir el escritorio a 'si'.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },

  {
    id: 'notes-diario-captura',
    nombre: 'Diario, navegación semanal y captura rápida de notas y tareas',
    producto: 'notes',
    web: true,
    // Código compartido por dominio, SDK y API; pendiente de recorrido GL/teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-editor-rapido',
    nombre:
      'Editor rápido: comandos «/», burbuja de formato, buscar en la nota, listas plegables, «Ir a», resaltado de lo buscado y ficha de enlaces a notas',
    producto: 'notes',
    web: true,
    // Visto en una ventana real (Xvfb con GLFW y Mesa en el frontal, 2026-10-02).
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'notes-diario-enfoques-plantillas',
    nombre: 'Pendientes, completadas, fijadas, progreso y plantillas de notas',
    producto: 'notes',
    web: true,
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-diario-atajos',
    nombre: 'Sintaxis de captura (- tarea, --- separador, dd, tt) y atajos ⌘D, ⌘⇧←/→ y ⌘K',
    producto: 'notes',
    web: true,
    // Código Fyne y capturas del driver hechos; falta verla en una ventana real.
    // 2026-12-06: la hoja de «?» enseña los atajos de Notepads (estos, `n`, «Ir a», Alt+
    // flechas y la tecla de cada estado de etiqueta) delante de los de la suite, y el «…»
    // del cuaderno la abre: web (`atajos-app.ts`) y Fyne (`atajos_app.go`; antes «?» no
    // abría nada en Notepads porque su ranura de teclas pisaba la de la barra).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-tareas-vista',
    nombre: 'Vista «Tareas»: pendientes, completadas y canceladas de todos los cuadernos',
    producto: 'notes',
    web: true,
    // Código Fyne hecho (tareas.go); pendiente de recorrido en ventana real y teléfono.
    // 2026-12-06, en las dos: filtro por título o cuaderno (sin acentos ni mayúsculas),
    // «Atrasadas» en los días pasados con pendientes y «Hoy» para traerlas al diario de
    // hoy, el punto del color del cuaderno y, si no carga, «Reintentar».
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-tareas-cancelar-posponer',
    nombre: 'Cancelar, posponer y trasladar tareas con su subárbol; ocultar completadas',
    producto: 'notes',
    web: true,
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-recordatorios',
    nombre: 'Recordatorio por nota con repetición (diaria, laborables, semanal, mensual, flexible)',
    producto: 'notes',
    web: true,
    // Visto en una ventana real de escritorio (Xvfb) poniendo, cambiando y quitando uno.
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'notes-archivo',
    nombre: 'Archivar y desarchivar cuadernos, vista Archivo y búsqueda con archivados',
    producto: 'notes',
    web: true,
    // Con la organización de cuadernos: «Mover cuaderno a…» (cambiar de padre o sacar a
    // la raíz) sin arrastrar, con las mismas condiciones en las dos superficies
    // (`puedeMoverCuaderno`), en el «…» de la fila del árbol y en el de la página. En
    // Fyne la fila del árbol abre además ese menú con clic derecho o pulsación larga
    // (`menuCuaderno` en lateral.go, `dialogoMoverCuaderno`).
    // Visto en una ventana real (Xvfb en el frontal) el 2026-10-01.
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'notes-fijadas',
    nombre: 'Fijadas: las notas fijadas de todos los cuadernos en una vista',
    producto: 'notes',
    web: true,
    // 2026-12-06, en las dos, también en Papelera, Archivo y «Compartido conmigo»: al
    // cargar, el título y filas en gris; vacía, su glifo y una pista; si no carga,
    // «Reintentar»; y en Fijadas y en la búsqueda, el punto del color del cuaderno.
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'notes-diario-semana-dias',
    nombre: 'Vistas Semana y Días, puntos de la semana y soltar una nota sobre un día',
    producto: 'notes',
    web: true,
    // Código y pruebas del driver en apps/fyne/apps/notes/semana.go; falta la ventana real.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-diario-este-dia',
    nombre: '«Este día»: el mismo día de años anteriores',
    producto: 'notes',
    web: true,
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-diario-agenda',
    nombre: 'Agenda del día de Sytue Calendar y crear un evento desde una nota',
    producto: 'notes',
    web: true,
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-sinconexion',
    nombre: 'Captura sin conexión con cola idempotente y lectura de lo ya abierto',
    producto: 'notes',
    web: true,
    // Cola, borradores persistidos y reintento en Fyne con tests del driver; falta
    // verla en una ventana real sin red y al volver.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-cifrado-datos',
    nombre: 'Cifrado de contenido, adjuntos y datos auxiliares con migración CAS al desbloquear',
    producto: 'notes',
    web: true,
    // SDK y driver Fyne compartidos; la evidencia del PR separa esta QA de la prueba física.
    escritorio: 'si',
    movil: 'si',
  },
  {
    id: 'notes-libreta-papel',
    nombre:
      'Libreta sobre papel: cromo neutro, cada nota una línea con su marca, cabecera del día en voz baja y glifos de una sola tinta',
    producto: 'notes',
    web: true,
    // Cromo «papel» (ADR 0079) en tokens nativos y Fyne con capturas del pintor de
    // software en claro y oscuro, 1280 y 390; falta la ventana real y el teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-captura-lineas-tarea',
    nombre:
      'Pegar varias líneas en la captura (una nota por línea) y convertir una línea en tarea o en texto',
    producto: 'notes',
    web: true,
    // Fyne con `Entrada.AlPegar`/`Pegar` y convertir.go, con tests del driver.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-editor-enlazar-mencionar',
    nombre: '`[[` para enlazar otra nota y `@` para mencionar a alguien mientras se escribe',
    producto: 'notes',
    web: true,
    // Fyne: un menú para «/», `[[` y «@» (comandos.go), reglas de mención en ui/menciones.go.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-informacion',
    nombre:
      'Información de la nota: palabras, caracteres, minutos de lectura, creada, editada, cuaderno y retroenlaces',
    producto: 'notes',
    web: true,
    // NoteInfo.tsx y el «Información» de informacion.go, con las cuentas de
    // `estadisticas`/`htmltext.Stats` sobre los mismos vectores
    // (apps/nucleo/htmltext/testdata/estadisticas.json). Fyne con tests del driver y su
    // captura del pintor de software; falta la ventana real y el teléfono.
    // 2026-11-25: «Enlaces en la nota» y, en una tarea, su estado; en el menú de la nota
    // «Copiar enlace» y «Copiar el texto»; en el diario «Ir a…» y «Ayer»/«Mañana» bajo el
    // día: web (NoteInfo.tsx, NoteCard.tsx, NotebookDashboard.tsx) y Fyne
    // (`filasInformacion`, `copiar.go`, `cabeceraDiaria`), con tests en las dos.
    // 2026-12-06: «Historial de versiones» en el mismo menú, tras «Copiar el texto»: la
    // lista, la versión abierta con la clave del cuaderno y «Restaurar esta versión», que
    // guarda como cualquier edición y se deshace. Web (VersionesNota.tsx) y Fyne
    // (`versiones.go`, `api.Notes.Versions`), con tests en las dos. Solo contra el
    // servicio: la bóveda no guarda versiones y la entrada no sale.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-ancho-lectura',
    nombre:
      'Ancho de lectura de la hoja: cada nota del árbol a todo el ancho o estrechada a la columna de lectura',
    producto: 'notes',
    web: true,
    // Web: «Ancho de lectura» / «Ancho completo» en el «…» de la hoja, guardado en
    // `data.reading_width` de la nota. 2026-12-06: también en Fyne (`ancho_lectura.go`):
    // la entrada en el «…» de la hoja, el botón «Ancho completo» en la barra del editor,
    // la hoja estrechada a la columna de lectura y centrada, y la elección dentro del
    // criptograma en un cuaderno cifrado (`ancho_lectura_test.go`); falta verlo en una
    // ventana real.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  // EL EDITOR DE NOTAS COMO EL DE CONFLUENCE (encargo del 2026-11-24): la web y Fyne lo
  // hacen a la vez, con las mismas claves (`editor.*`) y el mismo HTML de bloques, que
  // deja pasar el saneador compartido (`apps/nucleo/notes/model/html.go`). Van en 'si'
  // en las dos superficies nativas por decisión del encargo, con el nativo hecho en
  // paralelo por su propio agente.
  {
    id: 'notes-editor-barra',
    nombre:
      'Barra del editor en una fila con «Más»: estilos con vista previa, «Más formato», alineación y sangría en un menú, ayudas con atajo',
    producto: 'notes',
    web: true,
    // Hecho en Fyne (apps/fyne/apps/notes, 2026-11-24); el 2026-11-25, Título 6 en el
    // estilo (Ctrl+Alt+6), subíndice y superíndice en «Más formato» y, en el teléfono, la
    // barra pegada encima del teclado (barra_teclado.go; en la web, barra-teclado.ts).
    // Probado con el driver de pruebas y capturas, sin verlo aún en una ventana real ni en
    // el teléfono (listón de 'si').
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-editor-insertar',
    nombre:
      'Catálogo «+» y «/» con descripción: paneles, sección plegable, estado, decisiones, fecha, columnas, código con lenguaje, imagen y archivo',
    producto: 'notes',
    web: true,
    // Hecho en Fyne (apps/fyne/apps/notes, 2026-11-24); el 2026-11-25, columnas de 2 y 3
    // (columnas.go) e «Imagen» y «Archivo», en las dos: adjuntos de la nota nombrados en
    // el texto con `adjunto:ID` (adjuntos_cuerpo.go, adjuntos-texto.ts). Una nota con
    // `div[data-columnas]` o `details[open]` ya no se abre en solo lectura en Fyne.
    // Probado con el driver de pruebas y capturas, sin verlo aún en una ventana real ni en
    // el teléfono (listón de 'si').
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-editor-markdown-linea',
    nombre: 'Markdown al escribir (`**x**`, `*x*`, `` `x` ``, `~~x~~`) y Ctrl/⌘+Z que lo devuelve',
    producto: 'notes',
    web: true,
    // Hecho en Fyne (apps/fyne/apps/notes, 2026-11-24) y probado con el driver de
    // pruebas, sin verlo aún en una ventana real ni en el teléfono (listón de 'si').
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-editor-simbolos',
    nombre: 'Símbolos y emoji (con «:»), con búsqueda y los 16 últimos usados',
    producto: 'notes',
    web: true,
    // Hecho en Fyne (apps/fyne/apps/notes, 2026-11-24); el 2026-11-25, los emoji: «:» al
    // escribir y su apartado del selector, pintados con la cara de color de la suite
    // (emoji.go). Probado con el driver de pruebas y capturas, sin verlo aún en una
    // ventana real ni en el teléfono (listón de 'si').
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-editor-buscar-reemplazar',
    nombre: 'Buscar y reemplazar en la nota, con «Coincidir mayúsculas» y reemplazar todo',
    producto: 'notes',
    web: true,
    // Hecho en Fyne (apps/fyne/apps/notes, 2026-11-24) y probado con el driver de
    // pruebas, sin verlo aún en una ventana real ni en el teléfono (listón de 'si').
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-editor-pie-atajos',
    nombre: 'Pie del editor (palabras, caracteres, lectura) y hoja de atajos (Ctrl/⌘+/)',
    producto: 'notes',
    web: true,
    // Hecho en Fyne (apps/fyne/apps/notes, 2026-11-24) y probado con el driver de
    // pruebas, sin verlo aún en una ventana real ni en el teléfono (listón de 'si').
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-editor-tabla',
    nombre:
      'Barra flotante de tabla: cabeceras de fila y columna, filas numeradas, combinar y separar celdas, fondo de celda, alineación; Tab entre celdas y menú de celda',
    producto: 'notes',
    web: true,
    // Hecho en Fyne (apps/fyne/apps/notes, 2026-11-24); el 2026-11-25, filas numeradas
    // (`data-numerada`) y combinar con la de la derecha o la de abajo y separar, en las
    // dos (combinar.go, tabla-notas.ts), con los topes del saneador; el 2026-12-05,
    // insertar y quitar filas y columnas miran la rejilla y no descuadran las combinadas
    // (edicion_tabla.go, @sytue/ui/browser/tabla, con los mismos casos). Probado con el
    // driver de pruebas y capturas, sin verlo aún en una ventana real ni en el teléfono
    // (listón de 'si').
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-editor-portapapeles',
    nombre: 'Copiar, cortar y pegar en la burbuja de la selección, con el pegado saneado',
    producto: 'notes',
    web: true,
    // Hecho en Fyne (apps/fyne/apps/notes, 2026-11-24) y probado con el driver de
    // pruebas, sin verlo aún en una ventana real ni en el teléfono (listón de 'si'). En
    // la web, desde el 2026-11-25, pegar una captura la guarda como adjunto en el texto;
    // en Fyne, desde el 2026-12-05, en escritorio (apps/fyne/portapapeles); en el
    // teléfono el portapapeles solo trae texto.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-editor-bloques',
    nombre:
      'Asa ⋮⋮ de cada bloque: subir, bajar, duplicar, eliminar, «Convertir en…» y arrastrar para mover',
    producto: 'notes',
    web: true,
    // Hecho en Fyne (apps/fyne/apps/notes, 2026-11-24); el 2026-11-25, arrastrar el asa
    // con el ratón lleva el bloque (o la tabla entera) donde dice la raya
    // (arrastre_bloque.go); con el dedo, «Subir» y «Bajar» del menú. Probado con el
    // driver de pruebas, sin verlo aún en una ventana real ni en el teléfono (listón de
    // 'si').
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-texto-ampliado',
    nombre:
      'Marcar casillas sin abrir el editor, ordenar una tabla, su fila de totales, pegar y copiar CSV, ordenar una lista, MAYÚSCULAS y minúsculas, tamaño, pie y texto alternativo de una imagen, verla a pantalla completa, y el índice con el progreso de lectura y copiar código',
    producto: 'notes',
    web: true,
    // 2026-12-22: mismos casos en las dos (`apps/fyne/apps/notes/testdata/*.json`); en Fyne,
    // tests del driver y capturas en claro y oscuro a 1280 y a 390. Sin ventana real ni
    // teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-nota-ampliada',
    nombre:
      'Copiar como Markdown, proteger una nota, plantillas propias, llevar la selección a una nota nueva dejando su enlace y enlazar las menciones sin enlazar',
    producto: 'notes',
    web: true,
    // 2026-12-22: la protección y la plantilla van en `data`; las menciones se buscan en el
    // cliente, que el contenido puede estar cifrado. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-cuaderno-ampliado',
    nombre:
      'Selección múltiple, duplicar un cuaderno, tablero por etiqueta, página «Recordatorios», tarea nueva desde «Tareas», recientes en «Ir a» y atrás/adelante',
    producto: 'notes',
    web: true,
    // 2026-12-22: de un cuaderno cifrado se copia el criptograma. Sin ventana real ni
    // teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-varias-y-partes',
    nombre:
      'Juntar notas, dividir por títulos, casillas a tareas, reemplazar en el cuaderno, archivos del cuaderno y comparar versiones',
    producto: 'notes',
    web: true,
    // 2026-12-24. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-editor-escritura',
    nombre:
      'Concentración, tamaño del texto, cálculo al escribir =, índice y enlace a un título, objetivo de palabras, sugerencias de # y datos en plantillas',
    producto: 'notes',
    web: true,
    // 2026-12-24: en un cuaderno cifrado no se ofrecen el índice ni el enlace a un título. Sin ventana real ni teléfono.
    // 2026-12-28, Fyne: menús «/» y «+» con descripción, y tecla para el tachado, el código,
    // el resaltado y mover el bloque.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'notes-encontrar-y-organizar',
    nombre:
      'Búsquedas recientes y filtros, crear desde «Ir a», favoritos, mes, autobloqueo, borrado de ramas y revisión del cuaderno con estadísticas y lotes',
    producto: 'notes',
    web: true,
    // 2026-12-24: favoritos y recientes son de cada dispositivo. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  // --- Rooms ---------------------------------------------------------------
  {
    id: 'rooms-conexiones-oauth',
    nombre:
      'Conectar cuentas, libretas, chats y archivos de Slack, Teams, Zoom y Google Chat, reuniones de Zoom, Teams y Google Meet',
    producto: 'rooms',
    web: true,
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'rooms-canales-enviar',
    nombre: 'Canales y envío de mensajes',
    producto: 'rooms',
    web: true,
    // 2026-11-05: «Pausar avisos» con duración (30 min, 1 h, 2 h, mañana, lunes) en
    // web (`lib/pausa.ts`, StatusMenu) y Fyne (`pausa.go`, menú de estado), con la
    // pausa en el servicio (mig. 0061) y tests en las dos. Cada duración lleva el
    // título en su nombre accesible (`pause.optionAria`; en Fyne, `ElementoMenu.Rotulo`)
    // y una relectura vieja no pisa la pausa recién puesta (`turnosDePausa`/`pausaTurno`).
    // 2026-11-06: con una escritura en vuelo el menú va inerte en las dos
    // (`pauseSaving` / `pausaGuardando`) y Fyne no lanza una segunda.
    // 2026-11-05: total de no leídos en el título de la pestaña (web,
    // `lib/totalNoLeidos.ts`) y sobre el icono de la app (Fyne, `TotalNoLeidos` +
    // `BarraSuite.PonerInsignia`), con tests en las dos. Desde el 2026-11-06 cuenta
    // también lo que llega al canal abierto en segundo plano (`sumaNoVisto`/`SumaNoVisto`).
    // Por id en las dos (una trama repetida no suma dos veces). Diferencia que queda:
    // «segundo plano» es pestaña oculta en la web y ventana sin foco en Fyne escritorio.
    // 2026-11-05: pestaña «Archivados» de «Explorar canales» (verlos, renombrar y
    // desarchivar) en web (`ArchivedChannels.tsx`) y Fyne (`archivados.go`), con tests en
    // las dos; archivar sigue siendo solo de la web. 2026-11-06: en Fyne la fila que
    // se renombra se reutiliza entre pintados (`enEdicion`), como el `<li>` con key.
    // 2026-11-05: ↑ con la caja vacía edita tu último mensaje del canal, en web
    // (`lib/editarUltimo.ts`) y en Fyne (`UltimoEditable`, `Sala.EditarUltimo`), con
    // tests en las dos; sin ventana real todavía, así que los estados no cambian.
    // 2026-11-06: cerrarla (Intro o Esc) devuelve el foco al compositor desde el que
    // se pidió con ↑, en web (`volverFocoRef`) y Fyne (`edicionConFlecha`).
    // 2026-11-25: el «…» de la fila del canal lleva «Marcar como leído» (con algo
    // pendiente), «Copiar enlace» y, en la abierta, «Descargar la conversación» (.txt con
    // lo cargado); «Marcar todo como leído» va en tandas y dice si no había nada; y Fyne
    // da el texto de `rooms_external_closed` al abrir un directo y en Personas: web
    // (ChatApp.tsx, `lib/conversacionEnTexto.ts`, `lib/enTandas.ts`) y Fyne (`MenuFila`,
    // `conversacion.go`, `CerradoAFuera`), con tests en las dos. Sin ventana real.
    // 2026-12-06: «Convertir en canal privado» (solo de público a privado, a quien
    // administra el canal o el equipo, tras confirmar) en el menú de la fila y en el de
    // la cabecera, con el candado al llegar `channel_made_private` y el aviso en el
    // canal abierto: web (ChatApp.tsx, `lib/hacerPrivado.ts`) y Fyne (`privado.go`), con
    // tests en las dos. En Sytue Office solo lo ofrecen las salas de Matrix donde tu
    // nivel alcanza (ADR 0077, enmienda del 2026-12-06). Sin ventana real.
    // 2026-12-28, Fyne: el mensaje se ve al enviarlo («Enviando…») y, si falla, se queda en su
    // canal con «Reintentar» y «Borrar» (`porenviar.go`); «Programar reunión» abre Calendar
    // con título, enlace e invitados (`programarreunion.go`); el fichero demasiado grande se
    // dice con su nombre y su límite.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'rooms-tiempo-real',
    nombre: 'Mensajes en tiempo real (WebSocket)',
    producto: 'rooms',
    web: true,
    // 2026-10-23: web y Fyne comparten la regla Hub rooms/rooms.message para los
    // avisos de directos. Web usa el SDK mediante BFF ligado a sub+tenant; permisos
    // del navegador y filtro local legado siguen separados y nunca se importan
    // automáticamente. Pruebas remotas de contrato/identidad/carreras, sin dar por
    // verificado un SO o dispositivo: ambos estados de esta fila se conservan.
    // 2026-12-28, Fyne: «Visto» y «Visto por N» en los directos (`visto.go`), «Sin conexión»
    // en la cabecera y, al volver, lo que llegó entretanto.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'rooms-mensajes-ampliados',
    nombre:
      'Citar en el canal, recordatorios, seleccionar varios mensajes, deshacer el borrado, plegar los largos, respuestas guardadas, #canal con enlace, emojis recientes y enviar con Ctrl/Cmd+Intro',
    producto: 'rooms',
    web: true,
    // 2026-12-22: los mismos casos en las dos (`rooms/testdata/compartido.json`). Ningún
    // formato nuevo de mensaje. Los recordatorios guardan canal, mensaje y hora, nunca el
    // texto. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'rooms-canales-ampliados',
    nombre:
      'Solo canales sin leer, vista «Menciones», ir a una fecha, zoom en el visor, guardar en Drive un adjunto cifrado y ocultar el contenido en los avisos',
    producto: 'rooms',
    web: true,
    // 2026-12-22: «Menciones» mira la última página de cada canal, descifrada aquí; al
    // servicio no se le pregunta nada. En Fyne los avisos ya llegan sin contenido y no hay
    // interruptor. Sin ventana real ni teléfono.
    // 2026-12-28, Fyne: cuando el servicio cifrado no puede buscar, se busca en el dispositivo
    // y se dice en cuántos mensajes (`busquedalocal.go`).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'rooms-ficha-de-persona',
    nombre:
      'La ficha de una persona desde su avatar o su nombre: estado, correo, hora local, «Mensaje» y «Llamar»',
    producto: 'rooms',
    web: true,
    // 2026-12-27: en el canal, el hilo y el panel de miembros. Las nativas mandan ya su zona
    // horaria en la presencia; antes la borraban en cada latido y nadie veía su hora. Sin ventana
    // real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'rooms-sonido-de-aviso',
    nombre: 'Sonido al llegar un mensaje que no se está mirando, con su ajuste por dispositivo',
    producto: 'rooms',
    web: true,
    // 2026-12-27: la regla pasa los mismos casos en las dos (`rooms/testdata/compartido.json`).
    // Con la app detrás no suena donde ya lo hace el aviso del sistema (Windows y los teléfonos).
    // Sin altavoz ni teléfono reales.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'rooms-voz-y-llamada',
    nombre:
      'Mensajes de voz, atajos de la llamada, pulsar para hablar, aviso de micrófono silenciado y duración de la llamada',
    producto: 'rooms',
    web: true,
    // 2026-12-22: la voz es un adjunto WAV normal. El nivel del micrófono se mide en el
    // dispositivo y el aviso se puede apagar. Pulsar para hablar es de escritorio. Sin
    // llamada, micrófono ni teléfono reales.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },

  // --- Sytue WorkHub -------------------------------------------------------
  // Docus, Calcus, Diapos y CertiPDF llegaron a Gio en la v4 y faltaban aquí:
  // el registro no gobierna lo que no nombra. Estado medido el 2026-09-21
  // leyendo las apps de Gio (retiradas el 2026-09-23), no de oído.
  {
    id: 'docus-documentos',
    nombre: 'Documentos: lista, crear, renombrar, borrar y destacar',
    producto: 'docs',
    web: true,
    // «Hacer una copia» (2026-11-05), de los tres tipos: en la web desde el menú «Más
    // acciones» de la tesela y desde Archivo; en Fyne, botón de la tesela y Archivo. El
    // servicio copia el contenido (`copy_of`); el editor guarda antes lo pendiente.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'docus-editar',
    nombre: 'Editar el documento con autoguardado e historial',
    producto: 'docs',
    web: true,
    // Edita por bloques y guarda con su contador (`SaveContent` con dot y
    // lamport), enseña el historial de versiones y restaura una.
    // Zoom con Ctrl/⌘ +, − y 0, y el «100 %» de la barra de estado que vuelve al 100
    // de un clic (2026-11-05): el mismo marco en Docus, Calcus y Diapos, web y Fyne.
    // El chip «Guardado hace…» de la cabecera abre el historial de versiones (el mismo
    // menú que Colaboración) y, en error, reintenta el guardado (2026-11-05).
    // La hoja «Atajos de teclado» (Ctrl/⌘+/ y Vista › Mostrar, DOCU-09, 2026-11-12) sale
    // del registro común en web (`atajosAyuda.ts`) y Fyne (`atajosayuda.go`), con las mismas
    // filas del registro. Diferencia de marco pendiente: en Fyne no hay F6, Ctrl+S y Ctrl+F
    // solo los atiende el folio de Docus (no Calcus ni Diapos) y Ctrl+P imprime (en la web
    // lo hace el navegador); cada hoja enseña solo los que su plataforma atiende.
    // Tanda del 2026-11-25, en la web y en Fyne con los mismos vectores
    // (`test/vectores/docus-herramientas.json`): insertar fecha y hora, ordenar párrafos,
    // descargar como texto sin formato (escrito en el dispositivo), aumentar y reducir la
    // letra (Ctrl+Mayús+. y ,), Mayús+F3 para las mayúsculas y el tiempo de lectura en el
    // recuento. Tests del driver hechos; falta verlo en una ventana real.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'docus-comentarios',
    nombre: 'Comentarios por rango con hilos, menciones y resolución',
    producto: 'docs',
    web: true,
    // Gio los LEE en su panel; no crea, no responde y no resuelve.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'docus-coedicion',
    nombre: 'Coedición en tiempo real con presencia y cursores',
    producto: 'docs',
    web: true,
    // Fyne coedita por carácter con el mismo protocolo (`coedicion.go`): canal en vivo
    // con sondeo de respaldo, presencia y los cursores de los demás pintados en el folio
    // (`cursores.go`, DOCU-06/07), con tests de dos `App` contra un servicio falso. Falta
    // verlo en un teléfono.
    // 2026-12-28, Fyne: avatares de quien está en la cabecera (`presentes.go`).
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'calcus-abrir-libro',
    nombre: 'Abrir un libro y calcular sus fórmulas',
    producto: 'sheets',
    web: true,
    // El motor es `internal/formula`, el MISMO que la web, comparado contra
    // sus trazas. Lista, libro, hojas y valores calculados.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'calcus-editar',
    nombre: 'Editar celdas, formatos y estructura del libro',
    producto: 'sheets',
    web: true,
    // Fyne edita y guarda: el modelo va y vuelve sin pérdida (`costura_test.go`,
    // `TestElViajeDeIdaYVueltaEsSinPerdida` y lo no tocado sale con los mismos bytes).
    // Solo un libro con algo que el lienzo no sabe reescribir —una clave desconocida o
    // una celda fuera del envoltorio canónico— se abre en solo lectura, con su franja:
    // un documento de la gente no se corrompe nunca.
    // Autofiltro por condición (2026-11-05): el formulario «Filtrar por condición…» del
    // «▾» llega a Fyne (la web ya lo tenía), y los operandos tecleados como fecha filtran
    // por fecha en la web, en Fyne y en el export del servicio.
    // Combinar celdas (2026-11-09): la web combina de verdad (`merges`, avisa antes de
    // vaciar celdas) y separa; Fyne sigue con la combinación de contenido hasta CALC-08.
    // Sin el tope A1:Z100 (CALC-06): la rejilla de Fyne crece como la web, con lo usado,
    // la selección y el desplazamiento hasta A..XFD × 1.048.576; un libro con datos más
    // allá de Z100 ya se abre editable y sale igual. Ctrl+flechas saltan como en Excel.
    // Autosuma (Σ en Fórmulas y Alt+=), «Limpiar texto» (espacios y mayúsculas de los
    // literales) y «Descargar la hoja como CSV», escrito en el dispositivo (2026-11-25):
    // web y Fyne con los mismos vectores (`test/vectores/calcus-herramientas.json`), y
    // los atajos Ctrl+Mayús+L (autofiltro), Ctrl+AvPág/RePág (hojas) y Control+Mayús+1,
    // 3, 4 y 5 (formatos de número). Tests del driver hechos; falta verlo en una ventana
    // real.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'calcus-menu-contextual',
    nombre: 'Menú contextual de celdas y cabeceras (clic derecho, Mayús+F10, pulsación larga)',
    producto: 'sheets',
    web: true,
    // Web (CALC-05): las tres variantes —celdas, cabecera de columna y de fila— con los
    // comandos de la cinta, lo vetado inerte con su motivo y el foco de vuelta a la celda.
    // Fyne tiene el mismo menú con las mismas opciones (D-CALC-04, `menu_celda.go`) y sus
    // pruebas del driver, pero nadie lo ha visto aún en una ventana real ni en un teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'calcus-nombres-definidos',
    nombre:
      'Administrador de nombres: rangos, valores y fórmulas con nombre, por libro o por hoja, y crearlos desde los rótulos de la selección',
    producto: 'sheets',
    web: true,
    // Visto en una ventana real (Xvfb, 2026-10-04): panel con la lista, edición y borrado;
    // las fórmulas resuelven el nombre y dan #NAME? al quitarlo.
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'calcus-comentarios',
    nombre: 'Comentarios anclados a una celda, con su marca en la rejilla',
    producto: 'sheets',
    web: true,
    // La web cuelga el hilo de la celda activa (`sheets/anclaCelda.ts`), marca la celda con
    // el triángulo y el primer comentario en su `title`, y la marca sigue a la celda al
    // insertar filas o columnas. Fyne (PEND-CALC-11N) hace lo mismo con la identidad de
    // filas y columnas de la web (`calcus/anclas.go`): el triángulo violeta, «Celda B5» u
    // «Hoja2!B5» en el hilo con su botón, y el marco de la celda al pasar por el hilo.
    // Visto en la captura de la rejilla (TestLaRejillaMarcaLasCeldasComentadas).
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'calcus-rangos-editables',
    nombre: 'Rangos editables por persona dentro de una hoja protegida',
    producto: 'sheets',
    web: true,
    // La web los define al proteger la hoja (el rango y el correo de la persona, que el
    // servidor traduce a su `sub`), los enseña con la hoja protegida, desbloquea sus
    // celdas para esa persona y los mueve con sus filas y columnas; el servidor lo cumple
    // (apps/nucleo/office/model/proteccion_rangos.go). Fyne (PEND-CALC-FYNE-RANGOS) los
    // lee, los conserva al guardar, los mueve igual (vector `propiaHoja`), los enseña en
    // «Proteger hoja», deja escribir en sus celdas a quien se le concedieron, con la regla
    // del servidor, y desde el 2026-12-27 los define al proteger; nadie lo ha visto en una
    // ventana real.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'calcus-formato-ampliado',
    nombre:
      'Copiar formato, estilos de celda, superíndice y subíndice, bordes por lado con color y trazo, rotación, sangría y reducir hasta ajustar, formato condicional por la media y por fechas, ocultar la cuadrícula y los encabezados, y configurar la impresión (área, títulos que se repiten, papel, márgenes y ajuste a páginas)',
    producto: 'sheets',
    web: true,
    // 2026-12-22: una app nativa sin actualizar abre en solo lectura un libro con cualquiera
    // de los campos nuevos (la marca `forma`, `sheets/forma.ts`). Mismos casos en las dos
    // (`packages/office/test/vectores/calcus-funciones.json`). Sin ventana real ni teléfono.
    // 2026-12-28: la impresión la pagina el núcleo para las dos (`sheet_impresion.go`), con
    // vectores comunes de lo que se escribe (`analisis/testdata/impresion.json`).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'calcus-datos-ampliados',
    nombre:
      'Pegado especial, ordenar por varias columnas, por color, por icono, por una lista propia y de izquierda a derecha, filtrar por el color o el icono que se ve, filtro avanzado con criterios, esquema automático, rellenar series, relleno rápido por ejemplos, consolidar rangos, hoja de previsión, estadísticas de columna, casillas de verificación, listas desde un rango o un nombre, mensaje de entrada, línea de tendencia que se prolonga, barras de error y eje secundario con sus límites, gráficos de cascada, histograma, pareto, embudo, cajas, treemap, solar, burbujas y bolsa, gráfico dinámico, tablas dinámicas con diferencias, acumulados, puestos, orden y filtros por valor, por rótulo y por fechas, campos y elementos calculados, diseño y estilos, grupos hechos a mano y los registros de cada casilla, escala de tiempo, e imágenes, formas y cuadros de texto sobre la hoja',
    producto: 'sheets',
    web: true,
    // 2026-12-22: una app nativa sin actualizar abre en solo lectura un libro con cualquiera
    // de los campos nuevos (la marca `forma`, `sheets/forma.ts`). Mismos casos en las dos
    // (`packages/office/test/vectores/calcus-funciones.json`). Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'calcus-vistas-de-filtro',
    nombre: 'Vistas de filtro personales, con nombre, que no cambian lo que ven los demás',
    producto: 'sheets',
    web: true,
    // 2026-12-27: viven en el servicio, por persona y documento, y viajan entre la web y Fyne.
    // Mismos casos en las dos (`calcus/testdata/vistas-filtro.json`). Sin ventana real ni
    // teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'calcus-revisar-el-libro',
    nombre:
      'Mostrar fórmulas, dividir la ventana en paneles, resaltar la fila y la columna activas, buscar en todo el libro, ir a especial, rastrear precedentes y dependientes, evaluar una fórmula paso a paso, ventana de inspección, y ocultar y mostrar hojas',
    producto: 'sheets',
    web: true,
    // 2026-12-22: una app nativa sin actualizar abre en solo lectura un libro con cualquiera
    // de los campos nuevos (la marca `forma`, `sheets/forma.ts`). Mismos casos en las dos
    // (`packages/office/test/vectores/calcus-funciones.json`). Sin ventana real ni teléfono.
    // 2026-12-29: la división, con vectores comunes (`analisis/testdata/division.json`).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'diapos-editar',
    nombre: 'Presentaciones: lista, crear, editar diapositivas y reordenar',
    producto: 'slides',
    web: true,
    // Ctrl/⌘+D duplica la diapositiva enfocada en la tira y «Descargar las notas del orador
    // (.txt)», escrito en el dispositivo (2026-11-25): web y Fyne, con sus tests del driver;
    // falta verlo en una ventana real.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'diapos-presentar',
    nombre: 'Modo presentación a pantalla completa',
    producto: 'slides',
    web: true,
    // Visto en una ventana real (Xvfb con GLFW y Mesa en el frontal, 2026-10-04):
    // presentación a pantalla completa, vista del moderador con notas y avance con flechas.
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'diapos-presentar-herramientas',
    nombre:
      'Presentar: puntero láser (L), avance automático en bucle, la rueda del ratón y pausar el cronómetro del moderador',
    producto: 'slides',
    web: true,
    // 2026-11-25. Fyne lo hace con los mismos vectores que la web
    // (`test/vectores/diapos-herramientas.json`) y sus tests del driver; el modo
    // presentación sí se vio en una ventana real, estas piezas aún no.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'diapos-presentar-cast',
    nombre: 'Presentar con Cast: programar el directo y avisar de la diapositiva en curso',
    producto: 'slides',
    web: true,
    // Visto en una ventana real (Xvfb, 2026-10-04): diálogo, directo programado y un PUT
    // de posición por diapositiva contra un Cast de pega; las notas no salen.
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'diapos-objetos-ampliados',
    nombre:
      'Copiar formato, igualar tamaño, voltear, grosor y tipo de trazo, alineación vertical y margen interior, opacidad y sombra, reemplazar y recortar imagen, recortar el principio y el final de un vídeo o un audio oyéndolo, girar y escribir dentro de las formas, puntas de línea, e imagen de fondo de la diapositiva',
    producto: 'slides',
    web: true,
    // 2026-12-22: mismos vectores en web y Go (`test/vectores/diapos-funciones.json`).
    // Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'diapos-contenido-ampliado',
    nombre:
      'Deshacer y rehacer toda la presentación, buscar y reemplazar también en las notas, superíndice, subíndice, justificado y sangría, herramientas de tabla, reutilizar diapositivas de otra presentación con sus secciones y comentarios, comentarios anclados a su diapositiva, comprobador de accesibilidad también del patrón, gráficos de área, barras horizontales y anillo con título, leyenda, etiquetas y colores, y secciones con nombre en el carril (añadir, plegar, mover enteras y quitar), también en PowerPoint',
    producto: 'slides',
    web: true,
    // 2026-12-22: con dos personas, la web deshace solo lo propio; en Fyne lo ajeno no entra
    // con la presentación abierta. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'diapos-presentar-ampliado',
    nombre:
      'Presentar desde el principio, cuadrícula de diapositivas (G), lápiz con borrado (D y E), enlace web en un objeto, duración y retardo de animaciones y transiciones, transiciones que enseñan la diapositiva que sale (barrer, cubrir, descubrir, dividir y caja), presentaciones personalizadas (también al ensayar y con Cast), narración por diapositiva, imprimir varias diapositivas por página o con sus notas, y ensayar intervalos',
    producto: 'slides',
    web: true,
    // 2026-12-22: el enlace solo admite https, http y mailto. Sin ventana real ni teléfono.
    // 2026-12-29: en Fyne la narración se oye pero no se graba: la única captura de audio
    // del repositorio arrastra LiveKit.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'diapos-proteccion',
    nombre: 'Proteger diapositivas, objetos o el patrón contra cambios, con o sin contraseña',
    producto: 'slides',
    web: true,
    // 2026-12-27: `diapos/proteger.go` y `proteger_panel.go`. La contraseña viaja con el
    // guardado, no en el documento, y quien la comprueba es el servicio. Sin ventana real ni
    // teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'diapos-temas-propios',
    nombre: 'Temas propios de la presentación: fondo, texto y fuente, con aviso de contraste',
    producto: 'slides',
    web: true,
    // 2026-12-27: «Personalizar tema…» (`diapos/tema_panel.go`). Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'diapos-disposiciones',
    nombre:
      'Disposiciones propias: crear, editar, borrar y aplicar los marcadores de una diapositiva',
    producto: 'slides',
    web: true,
    // 2026-12-27: `diapos/disenos.go`; van en `master.layouts`, como en la web. Sin ventana
    // real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'diapos-subtitulos',
    nombre: 'Subtítulos WebVTT de un vídeo o un audio, uno por idioma y uno por defecto',
    producto: 'slides',
    web: true,
    // 2026-12-27: `diapos/subtitulos.go`; qué es un .vtt válido lo dice el núcleo. Sin ventana
    // real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'office-enlaces-publicos',
    nombre:
      'Enlaces públicos con caducidad y contraseña, y la vida máxima que fija la organización',
    producto: 'docs',
    web: true,
    // 2026-12-27: en «Gestionar acceso» de Docus, Calcus y Diapos (`editor/compartir_enlaces.go`).
    // Un documento de la bóveda no admite ni una ni otra, y el enlace no se crea antes que
    // crearlo abierto. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'office-actividad',
    nombre: 'Panel «Actividad»: quién cambió qué y cuándo, con filtros por persona y por tipo',
    producto: 'docs',
    web: true,
    // 2026-12-27: en Docus, Calcus y Diapos, solo para el propietario (`editor/actividad.go`).
    // El servicio no manda el contenido de lo escrito. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'office-plantillas-publicar',
    nombre:
      'Guardar un documento como plantilla o bloque de la organización, publicar una versión nueva y quitarlo',
    producto: 'docs',
    web: true,
    // 2026-12-27: en «Archivo» (`editor/plantilla_org.go`); quién puede cada cosa lo decide el
    // servicio. La web lo tiene en la cinta, que en un teléfono no sale. Sin ventana real ni
    // teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'docs-plantillas-galeria',
    nombre:
      'Galería de plantillas en «Crear nuevo»: las de la organización con versión y el tema del documento nuevo',
    producto: 'docs',
    web: true,
    // Visto en una ventana real (Xvfb, 2026-10-04) en las portadas de Diapos y Calcus. La
    // miniatura es el glifo del tipo, no el esquema dibujado de la web.
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'docs-bloques-reutilizables',
    nombre: 'Bloques reutilizables de Sytue y de la organización, insertables desde la cinta',
    producto: 'docs',
    web: true,
    // Visto en una ventana real (Xvfb, 2026-10-05) en Docus, Diapos y Calcus: el
    // desplegable, el bloque insertado (HTML en el cursor, diapositiva tras la activa,
    // celdas en la celda activa con la fórmula desplazada) y el documento guardado.
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'docs-tema-marca',
    nombre:
      'Grupo Tema: aplicar un tema común o la marca, «Actualizar a la marca actual» con previa y editar la marca',
    producto: 'docs',
    web: true,
    // Visto en una ventana real (Xvfb, 2026-10-04) en Diapos (Diseño) y Calcus (Inicio):
    // selector, diálogo de la marca y previa del servidor.
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'docus-formato-ampliado',
    nombre:
      'Estilos propios de párrafo y de carácter y los de fábrica (Normal, Título 1…) cambiados en el documento, versalitas, mayúsculas y espaciado entre letras, bordes y sombreado de párrafo, estilos de lista con su comienzo, títulos 4 a 6, Título y Subtítulo, papel y márgenes a medida, el documento repartido en páginas, secciones con su papel, su numeración y sus encabezados (primera página, pares, vincular al anterior), formato y comienzo del número de página, y cuadros de texto que el texto rodea',
    producto: 'docs',
    web: true,
    // 2026-12-22: una app nativa sin actualizar abre en solo lectura un documento con los
    // estilos de lista nuevos. Mismos casos en las dos
    // (`packages/office/test/vectores/docus-funciones.json`) y capturas del driver en claro
    // y oscuro a 1280 y a 390. Sin ventana real ni teléfono.
    // 2026-12-29: las páginas de verdad y las secciones, en las dos, con los mismos vectores
    // (`paginado.json`, `docus-secciones.json`, `docus-salto-seccion.json`), y los cuadros de
    // texto (`docus-cuadro-texto.json`).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'docus-estructura-y-referencias',
    nombre:
      'Editor de ecuaciones, editar y quitar enlaces, marcadores y enlaces a un punto o a un título, plegar y mover secciones desde el esquema, índices de ilustraciones y de tablas, ordenar una tabla, convertir texto en tabla y tabla en texto, y citas en MLA, Chicago, ISO 690 e IEEE',
    producto: 'docs',
    web: true,
    // 2026-12-22: una app nativa sin actualizar abre en solo lectura un documento con
    // marcadores. Mismos casos en las dos (`packages/office/test/vectores/docus-
    // funciones.json`) y capturas del driver en claro y oscuro a 1280 y a 390. Sin ventana
    // real ni teléfono.
    // 2026-12-28, Fyne: los tres campos de formulario se insertan desde la cinta.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'docus-escritura-y-revision',
    nombre:
      'Comparar dos versiones, autocorrección al escribir, objetivo de palabras, índice de legibilidad, buscar y reemplazar con expresiones regulares, selector de caracteres con búsqueda, modo concentración, comprobador de accesibilidad y secciones que solo editan las personas elegidas',
    producto: 'docs',
    web: true,
    // 2026-12-22: el objetivo y la autocorrección son de cada dispositivo. Mismos casos en
    // las dos (`packages/office/test/vectores/docus-funciones.json`) y capturas del driver
    // en claro y oscuro a 1280 y a 390. Sin ventana real ni teléfono.
    // 2026-12-28, Fyne: listas de casillas y autoformato Markdown al escribir, con su interruptor.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'certipdf-abrir',
    nombre: 'Abrir un PDF: texto, firmas declaradas, campos y adjuntos',
    producto: 'pdf',
    web: true,
    // Lista desde Drive, sube, renombra, borra, descarga y organiza páginas;
    // del documento enseña su estructura y el texto de cada página.
    // En Fyne (`apps/certipdf`): la portada con los recientes de Drive y su
    // reintento, abrir, crear y escanear, y los nueve paneles (páginas, índice,
    // adjuntos, campos, firmas…). Código y tests del driver hechos; falta verlo
    // en una ventana real.
    // El texto fuera del PDF (2026-11-25): «Descargar el texto (.txt)», «Copiar el texto
    // de la página» y «Resumen de comentarios (.txt)», con Ctrl+G para ir a una página y
    // Ctrl+Inicio/Fin, en web y Fyne con los mismos vectores
    // (`test/vectores/certipdf-herramientas.json`). Ctrl+rueda para el zoom solo está en
    // la web: el desplazamiento de Fyne no dice qué modificadores lleva la rueda.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'certipdf-pagina-dibujada',
    nombre: 'Ver la página dibujada del PDF',
    producto: 'pdf',
    web: true,
    // En Fyne la hoja se pinta con la página YA rasterizada por el motor
    // (`op: render` con `formato=png`, #831) y un `canvas.Raster`, porque `oksvg`
    // no dibuja `<text>` (`apps/certipdf/pagina.go`). Código y tests del driver
    // hechos; falta verlo en una ventana real.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'docus-dibujos',
    nombre:
      'Dibujos en el documento: editor vectorial, diagramas, comentar una forma y descargar SVG o PDF',
    producto: 'docs',
    web: true,
    // Mismos vectores en las dos (`editor/docus/rico/testdata/dibujo_web.json`). Un dibujo de una
    // versión más nueva se ve y no se abre para editar. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'docus-informe-power-bi',
    nombre: 'Insertar un informe de Power BI en el documento',
    producto: 'docs',
    web: true,
    // Fyne: `editor/docus/informe.go`, con las conexiones de la organización. Probado contra un
    // servicio falso; sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'office-llamar-desde-el-documento',
    nombre: 'Llamar desde el documento y unirse a la llamada en curso',
    producto: 'docs',
    web: true,
    // Fyne: `editor/llamada.go` en Docus, Calcus y Diapos. Solo con los documentos del servicio:
    // con la bóveda o en local el botón no sale, porque Rooms recibe el título. Sin ventana real
    // ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'calcus-datos-externos',
    nombre: 'Obtener datos externos, transformarlos por pasos y actualizarlos',
    producto: 'sheets',
    web: true,
    // Fyne: `calcus/traer_datos*.go`, `pasos_consulta*.go` y `externas*.go`, con el motor de los
    // pasos en `apps/nucleo/office/consulta`. Conectar una aplicación nueva se hace en la web. Sin
    // ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'certipdf-firmar',
    nombre: 'Firmar y anotar el PDF',
    producto: 'pdf',
    web: true,
    // En Fyne las herramientas van sobre la hoja (`apps/certipdf/sobrelahoja.go`)
    // y la firma PAdES en dos pasos, con la firma visible donde se elija
    // (`firmaposicion.go`) y, solo allí, con el certificado del sistema
    // (`firmasistema.go`); la rúbrica guardada en la cuenta, como en la web
    // (`firmar.go`). Código y tests del driver hechos; falta verlo en una ventana
    // real.
    // 2026-12-28, Fyne: se pide la firma a varias personas en orden, con caducidad y recordatorio
    // (`pedirfirma_cadena.go`).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'certipdf-boveda-dispositivo',
    nombre:
      'CertiPDF con el Drive en la bóveda: proteger, censurar, sellos, campos, índice, comparar, versiones, imprimir, leer en voz alta y certificar en el dispositivo',
    producto: 'pdf',
    web: true,
    // ADR 0086, cuarta entrega. En la web, el estudio de siempre sobre el motor en
    // WebAssembly (`dispositivo/fuenteLocal.ts`). En Fyne, la fachada del Drive privado
    // (`apps/nucleo/api/docs_pdf_local*.go`) hace en local las mismas operaciones del
    // motor, ahora también las capas, comparar, verificar, los adjuntos y la firma con
    // el certificado del sistema en dos pasos. Código y tests hechos; falta verlo en
    // una ventana real.
    // 2026-12-28, Fyne: antes de firmar se dice quién pone el sello de tiempo y, después, si lo ha
    // puesto (`firmasello.go`).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'certipdf-leer-comodo',
    nombre:
      'Leer un PDF a gusto: resaltar lo buscado, volver a donde estabas, seguir donde se dejó, papel nocturno y sepia, girar la vista, desplazamiento automático, presentar y mandos de la voz',
    producto: 'pdf',
    web: true,
    // 2026-12-22: lo que calculan las dos pasa los mismos casos (`testdata/visor.json`). Sin
    // ventana real ni teléfono, y sin oír las voces de Windows y Linux.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'certipdf-recomponer-paginas',
    nombre:
      'Organizador visual de páginas, dividir en ficheros, intercalar, partir páginas dobles, varias por hoja y folleto, y recortar dibujando o sin márgenes blancos',
    producto: 'pdf',
    web: true,
    // 2026-12-22: lo hace el motor (`apps/nucleo/pdf`), el mismo en el servidor, en la bóveda y
    // en la nativa. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'certipdf-anotar-y-sacar',
    nombre:
      'Sellos propios, color, relleno y opacidad, opciones de numeración y marcas, deshacer el último cambio, imágenes del documento e imprimir solo unas páginas',
    producto: 'pdf',
    web: true,
    // 2026-12-22: en el teléfono no hay impresión que pedir. Sin ventana real ni impresora.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  // --- Sytue Cast (2026-09-27) ---------------------------------------------
  // La web entera llegó en la misma ola que el servicio; la app de Fyne va detrás
  // (apps/fyne/apps/cast) y el integrador sube cada entrada a 'si' al verla funcionar.
  {
    id: 'cast-subida',
    nombre: 'Subir vídeos con cola y progreso, y medidor de cuota',
    producto: 'cast',
    web: true,
    // 2026-11-25 (producto): «Subir» es el «+» flotante, redondo, abajo a la
    // derecha y en todos los anchos —`BotonFlotante` en web y en Fyne, antes solo en
    // el teléfono—, y deja el botón primario de la cabecera de Inicio. Guardianes:
    // `boton-flotante.test.ts` y `apps/fyne/ui/botonflotante_test.go`.
    // Sin ventana real aún.
    escritorio: 'si',
    movil: 'si',
  },
  {
    id: 'cast-visibilidad-personas',
    nombre: 'Visibilidad del vídeo, con personas concretas por @usuario',
    producto: 'cast',
    web: true,
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'cast-ver-vod',
    nombre:
      'Ver un vídeo bajo demanda (menú de calidad con «Automática», imagen dentro de imagen, teclado, pantalla completa)',
    producto: 'cast',
    web: true,
    // La web con los niveles del HLS (hls.js) y el escritorio con su escalera de WebM,
    // las mismas calidades; la imagen dentro de imagen, del navegador en la web y una
    // ventana propia siempre encima en el escritorio.
    escritorio: 'si',
    // En el teléfono: tocar, pantalla completa al tumbarlo, pausa al irse al fondo, y la
    // imagen dentro de imagen del sistema en Android (entrar con el botón o sola al salir,
    // reproducir y pausar desde la ventana, cerrarla pausa).
    movil: 'si',
  },
  {
    id: 'cast-velocidad',
    nombre: 'Velocidad de reproducción de un vídeo bajo demanda (0,5× a 2×, con < y >)',
    producto: 'cast',
    web: true,
    // Solo el vídeo bajo demanda: el directo no tiene a qué adelantarse. En Fyne, el menú
    // está en `calidad_ver.go` y las teclas en `reproductor_mas.go`; falta verlo en una
    // ventana real (CAST-04).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'cast-marcas-de-tiempo',
    nombre:
      'Marcas de tiempo: capítulos de la descripción, marcas pulsables, compartir desde un momento, saltos con el teclado y repetir',
    producto: 'cast',
    web: true,
    // 2026-11-25: «0:00 Presentación / 1:30 Demo» en la descripción es «Capítulos»
    // bajo ella; «1:23» en la descripción o en un comentario se pulsa y el vídeo salta;
    // «Empezar en 1:23» en Compartir pone «?t=83», que la página de ver respeta; J/L
    // 10 s, Inicio/Fin y 0–9; «Repetir» en el menú de la velocidad; ⌘/Ctrl+Intro
    // publica el comentario (`lib/marcas.ts`, `ConMarcas.tsx`). En Fyne
    // (`apps/cast/marcas.go`, mismos casos): los capítulos, «Empezar en…», las teclas
    // (y K), «Repetir» y, desde el 2026-12-27, la marca pulsable dentro del texto y el
    // enlace con «?t=», que abre en ese segundo. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'cast-ver-directo',
    nombre: 'Ver un directo con el contador de espectadores',
    producto: 'cast',
    web: true,
    // La diapositiva en curso de un directo presentado con Diapos y los capítulos de su
    // grabación (Diapositivas.tsx) están en Fyne con tests del driver
    // (`apps/fyne/apps/cast/diapositivas.go`); falta verlos en una ventana real.
    // 2026-12-28, Fyne: si se corta la conexión vuelve a entrar solo, y dice cuándo conecta, espera
    // o ha terminado; el altavoz se quita sin salir (`directo.go`).
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'cast-emitir-obs',
    nombre: 'Emitir desde OBS con la clave de emisión (mostrar, copiar, regenerar)',
    producto: 'cast',
    web: true,
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'cast-emitir-navegador',
    nombre: 'Emitir desde la app con cámara, pantalla y micrófono',
    producto: 'cast',
    web: true,
    // 2026-12-28, Fyne: los aparatos recién enchufados salen sin volver a abrir.
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'cast-chat',
    nombre: 'Chat del directo, con moderación',
    producto: 'cast',
    web: true,
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'cast-comentarios',
    nombre: 'Comentarios bajo el vídeo, con respuestas y moderación',
    producto: 'cast',
    web: true,
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'cast-incrustar',
    nombre: 'Compartir el enlace y el código de inserción',
    producto: 'cast',
    web: true,
    escritorio: 'si',
    movil: 'si',
  },
  {
    id: 'cast-explorar',
    nombre: 'Portada pública: directos y vídeos públicos',
    producto: 'cast',
    web: true,
    escritorio: 'si',
    movil: 'si',
  },
  {
    id: 'cast-canal',
    nombre: 'Canal público de una organización',
    producto: 'cast',
    web: true,
    escritorio: 'si',
    movil: 'si',
  },
  {
    id: 'cast-gestionar',
    nombre: 'Gestionar un vídeo: datos, póster, interruptores y borrar',
    producto: 'cast',
    web: true,
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  // Decisión del dueño (2026-09-28): quien sube elige las calidades, viendo antes lo
  // que ocupa cada una; se aplican a la escalera HLS de la web y a la WebM del
  // escritorio, y la estimación es UNA, la del servicio (GET /videos:estimate).
  {
    id: 'cast-calidades',
    nombre:
      'Elegir las calidades al subir, desde Drive y en Gestionar, con el espacio estimado y la recomendada',
    producto: 'cast',
    web: true,
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    // Web (DownloadDialog/ManageConversions), Fyne (apps/cast/conversiones*.go, hoja en el
    // teléfono) y el servicio (ADR 0061, enmienda de conversiones) llegan juntos.
    id: 'cast-conversiones',
    nombre:
      'Descargar el original con su formato y convertir un vídeo a MP4, WebM, MOV, MKV, GIF, MP3, M4A u Opus; borrar conversiones en Gestionar',
    producto: 'cast',
    web: true,
    escritorio: 'si',
    movil: 'si',
  },
  {
    id: 'cast-reproductor-ampliado',
    nombre:
      'Recordar velocidad, volumen y calidad, capítulos en la barra, fotograma a fotograma, hoja de teclas, repetir un tramo, guardar o copiar un fotograma, subtítulos propios, modo cine y temporizador de apagado',
    producto: 'cast',
    web: true,
    // 2026-12-22: mismos casos en las dos (`apps/fyne/apps/cast/testdata/*.json`) y capturas
    // del driver en claro y oscuro a 1280 y a 390. En el teléfono nativo el fotograma se
    // guarda, no se copia, y el modo cine es solo de escritorio. Sin ventana real ni
    // teléfono.
    // 2026-12-28, Fyne: la pantalla completa lo es de verdad (`ampliado.go`) y un corte de red sigue
    // donde se iba en vez de saltar al vídeo siguiente (`corte.go`).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'cast-biblioteca-ampliada',
    nombre:
      'Seguir viendo, ver después con el siguiente, notas privadas con minuto, ordenar y filtrar mis vídeos, varios a la vez, comentar en este momento, ordenar y buscar comentarios',
    producto: 'cast',
    web: true,
    // 2026-12-22: listas y notas se quedan en el dispositivo, por persona. Sin ventana real
    // ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'cast-crear-ampliado',
    nombre:
      'Editor de capítulos, opciones del código de inserción, elegir cámara y micrófono con medidor y grabar sin emitir con recorte',
    producto: 'cast',
    web: true,
    // 2026-12-22: en Fyne se graba a 720p y 15 fotogramas y solo con el micrófono; la web
    // añade el sonido de la pantalla. Lo grabado sin subir se recupera al volver a entrar
    // solo en Fyne; la web pregunta antes de salir. Probado con aparatos falsos: falta con cámara,
    // micrófono y pantalla de verdad, en una ventana real y en el teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  // «Subir a Cast» desde Drive (decisión del dueño, 2026-09-28): una COPIA del vídeo
  // en Cast desde el menú de un fichero de Drive. La parte nativa (el Drive de Fyne
  // y el cliente de Cast en apps/nucleo) la hace quien porta Cast a Fyne; sube a
  // 'si' cuando se fusione.
  {
    id: 'drive-subir-a-cast',
    nombre: 'Subir a Sytue Cast un vídeo de Drive (copia, con título y visibilidad)',
    producto: 'drive',
    web: true,
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'drive-subida-y-lotes',
    nombre:
      'Cancelar una subida, preguntar si el nombre ya existe, deshacer mover y renombrar, renombrar y destacar varios, carpeta con la selección, crear carpeta en «Mover a», y pegar para subir',
    producto: 'drive',
    web: true,
    // 2026-12-22: mismos casos en las dos (`apps/fyne/apps/drive/testdata/mejoras.json`). En
    // Fyne se pega solo texto: su portapapeles no da más. Capturas del driver en claro y
    // oscuro a 1280 y a 390. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'drive-visores-y-texto',
    nombre:
      'Zoom, giro y pase de imágenes, Markdown con formato, CSV como tabla, ver y extraer un ZIP, crear y editar texto, y comparar versiones',
    producto: 'drive',
    web: true,
    // 2026-12-22: el audio y el vídeo se reproducen dentro solo en la web; en Fyne abren el
    // reproductor del sistema. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'drive-orden-y-espacio',
    nombre:
      'Filtrar la búsqueda, qué ocupa más, duplicados, tamaño de una carpeta, papelera con buscador y restaurar varios, carpetas fijadas y listado en CSV',
    producto: 'drive',
    web: true,
    // 2026-12-22: todo se calcula en el dispositivo. Los duplicados no salen en Sytue
    // Office: el disco no da la huella en el listado. Sin ventana real ni teléfono.
    // 2026-12-28, Fyne: «Recientes» y «Favoritos» son el mismo explorador que «Mi unidad», con
    // selección, filtro por tipo y cuadrícula (`plana.go`), y «Resumir» funciona con la bóveda
    // (ADR 0098).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'drive-organizar-pdf',
    nombre:
      'Organizar las páginas de un PDF: elegir, ordenar, quitar, girar, numerar, marca de agua, encabezado y pie',
    producto: 'drive',
    web: true,
    // 2026-12-27: el resultado es un fichero nuevo junto al original (`drive/organizar.go`).
    // Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  // Sytue Bases: hasta ahora el registro no tenía filas suyas (la base entera entró como
  // pantalla, paridad-pantallas.test.ts). Gestionar un campo desde su cabecera es lo
  // primero que llega a la web antes que a Fyne.
  {
    id: 'bases-campos',
    nombre: 'Gestionar un campo desde su cabecera: renombrar, editar la fórmula y borrar',
    producto: 'bases',
    web: true,
    // El menú ▾ de la cabecera de la rejilla en Fyne (BASE-03): el código y sus tests del
    // driver ya están, falta verlo en una ventana real y en un teléfono.
    // 2026-11-25, en las dos superficies: «Valor por defecto…» en el mismo menú (también
    // «el día del alta» en una fecha), que el servicio aplica a cada alta que no trae el
    // campo, también a las respuestas de un formulario (`DialogoDefectoCampo` y
    // `lib/defectos.ts`; en Fyne, `apps/bases/defectos.go`, mismos nombres).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  // Lo de la ola del 2026-11-25 sobre registros y vistas, en las dos superficies:
  //   · duplicar un registro (valores y enlaces, sin adjuntos) desde su ficha, y pasar al
  //     registro de al lado con las flechas de la ficha guardando lo cambiado;
  //   · duplicar la vista que se mira, con su configuración;
  //   · los totales de la vista (recuento, suma, media, mínimo y máximo por columna), que
  //     cuenta el servicio sobre TODO lo que pasa la vista (`lib/resumen.ts`; en Fyne,
  //     `apps/bases/resumen.go`, en una línea bajo la rejilla en vez de una fila de pie);
  //   · exportar lo que se ve (vista, búsqueda y orden del momento);
  //   · filtros de fecha relativos a hoy (hoy, este mes, últimos y próximos N días), con el
  //     día de quien mira;
  //   · campos obligatorios en los formularios públicos, que el servicio vuelve a exigir;
  //   · la hoja de atajos de la rejilla con «?» (`lib/atajos.ts`; en Fyne, `atajos.go`,
  //     y un test compara las filas). Ctrl+C copia la celda en la web, como ya hacía Fyne.
  // Código de Fyne y tests del driver hechos; falta verlo en una ventana real.
  {
    id: 'bases-registros-y-vistas',
    nombre:
      'Duplicar registros y vistas, totales de la vista, exportar lo que se ve, filtros de fecha relativos y formularios con obligatorios',
    producto: 'bases',
    web: true,
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  // Los comentarios por registro (hilos de un nivel, responder, borrar según
  // `can_delete`): la ficha de Fyne lleva «Comentarios (n)» y el panel lateral, y el
  // enlace de un aviso (`?table=&record=`) abre ese hilo (BASE-04).
  {
    id: 'bases-comentarios',
    nombre: 'Comentarios por registro, con respuestas y borrado',
    producto: 'bases',
    web: true,
    escritorio: 'si',
    movil: 'planificado',
    deuda: DEUDA_MOVIL,
  },
  {
    id: 'bases-vistas-ampliadas',
    nombre:
      'Campos visibles y su orden, varios filtros y varios órdenes por vista, agrupar filas en grupos plegables, color de fila, ancho y cálculo de cada columna, sumar y plegar el tablero, y gráfico de la tabla, análisis agrupado, estadística de pares, transformaciones y exportación',
    producto: 'bases',
    web: true,
    // 2026-12-22: campos, filtros, orden y agrupación van en la vista y los ve todo el
    // mundo; color, anchos, cálculos, sumas y plegados son de cada dispositivo. Mismos casos
    // en las dos (`apps/bases/testdata/vistas.json` y `mejoras.json`). En Fyne el cálculo se
    // elige en el menú ▾ de la columna. Con tests del driver y capturas. Sin ventana real ni
    // teléfono.
    // 2026-12-28, Fyne: la cabecera, la primera columna y la barra de lo marcado se quedan a
    // la vista al desplazar, y las cabeceras se arrastran con el ratón (`rejilla_fija.go`).
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'bases-edicion-en-lote',
    nombre:
      'Marcar varias filas para borrar, duplicar o poner un valor, rango de celdas con copiar y rellenar hacia abajo, deshacer y rehacer, abrir y crear registros enlazados, y copiar el enlace de un registro',
    producto: 'bases',
    web: true,
    // 2026-12-22: un lote es una petición por fila; se puede parar y dice cuántas no
    // salieron. Deshacer no pisa lo que otra persona cambió después; escribir en una
    // celda que otra persona ha cambiado, tampoco: se pregunta (`Choques.tsx`, `choque.go`).
    // Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'bases-conexiones',
    nombre:
      'Conexiones de solo lectura: conceder una tabla o una vista a otro producto, cambiar el token y revocarla',
    producto: 'bases',
    web: true,
    // 2026-12-27: en el menú de la base, solo para quien es su propietario; el token se enseña
    // una vez. Una base privada no las tiene, porque quien lee es otro servicio. Sin ventana
    // real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'bases-tablas-y-lista',
    nombre:
      'Añadir un CSV a una tabla emparejando columnas, duplicar una tabla con o sin registros, plantillas de base, bases favoritas y su orden, y volver a la última tabla y vista',
    producto: 'bases',
    web: true,
    // 2026-12-22: duplicar reasigna los ids que citan fórmulas y vistas; no es atómico, y si
    // se queda a medias lo dice y deja ver la copia. Sin ventana real ni teléfono.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'bases-datos-externos',
    nombre:
      'Tablas que se llenan de una base de datos (PostgreSQL, MySQL, MariaDB, SQL Server) o de una API, con muestra antes de crearlas y actualización a mano o programada',
    producto: 'bases',
    web: true,
    // 2026-12-28: en la web, `DialogoDatos` y `BarraDatos`. Sus filas son de solo lectura; el
    // servicio las rechaza (`table_fed`), así que las nativas no pueden estropearlas.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  {
    id: 'bases-informes',
    nombre:
      'Informes con páginas y objetos visuales (gráficos, tarjetas, tablas, matrices, segmentadores y texto) sobre las tablas de la base, con editor gráfico y filtros cruzados',
    producto: 'bases',
    web: true,
    // 2026-12-28: `apps/bases/src/informes` y `services/bases` (consulta agregada). En el
    // teléfono la web solo los enseña, apilados: editarlos pide un lienzo ancho.
    escritorio: 'planificado',
    movil: 'planificado',
    deuda: DEUDA_AMBAS,
  },
  // Sytue Web (14 funciones: sitios, crear, editor, idiomas, publicar, vista previa,
  // versiones, dominio propio, tienda, pedidos, formularios, analítica, exportar e IA)
  // NO figura aquí: es solo web por ahora (dueño, 2026-10-02) y lo que las
  // nativas no llevan por decisión no es deuda. Sus pantallas están en SOLO_WEB de paridad-pantallas.test.ts.
  // «Mi cuenta», Sytue Admin y Sytue Cloud (veinte funciones cada una, 2026-12-22) tampoco:
  // son solo web por decisión del dueño (2026-09-22) y las nativas abren el navegador.
];
