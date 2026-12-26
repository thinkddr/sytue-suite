/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const es: AppCatalog<typeof en> = {
  'app.title': 'Mi cuenta',
  'app.description': 'Mi cuenta — perfil, seguridad y accesos de tu cuenta de Sytue.',
  'app.lead': 'Tu perfil, cómo entras y proteges la cuenta, y dónde la tienes abierta.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Revisión de seguridad',
  'checkup.all_good': 'Todo en orden: tu cuenta está bien protegida.',
  'checkup.dos_pasos':
    'La verificación en dos pasos está desactivada: basta tu contraseña para entrar.',
  'checkup.recuperacion':
    'Sin una clave de acceso ni un correo de recuperación fuera de Sytue, olvidar la contraseña puede dejarte fuera: un buzón de Sytue no se abre sin haber entrado. Añade cualquiera de los dos; con la clave de acceso entras sin contraseña.',
  'checkup.sesiones': 'Sesiones abiertas en otros equipos: {count}',
  'checkup.contrasenas_app': 'Contraseñas de aplicación sin uso en 90 días: {count}',
  'checkup.dispositivos': 'Dispositivos de confianza sin verse en 90 días: {count}',
  'checkup.turn_on': 'Activar',
  'checkup.add': 'Añadir',
  'checkup.review': 'Revisar',

  'profile.title': 'Perfil',
  'profile.name': 'Nombre visible',
  'profile.name.hint': 'Cómo apareces en toda la suite.',
  'profile.username': 'Nombre de usuario',
  'profile.username.hint':
    'Con él te encuentran personas de otras organizaciones de Sytue One para escribirte o llamarte.',
  'profile.email': 'Dirección de correo',
  'profile.email.hint': 'Verificada. Cambiarla es otro proceso.',
  'profile.save': 'Guardar cambios',
  'profile.saving': 'Guardando…',
  'profile.saved': 'Cambios guardados.',
  'profile.failed': 'No se han podido guardar los cambios. Inténtalo de nuevo.',
  'profile.avatarChange': 'Cambiar avatar',
  'profile.avatarAdd': 'Añadir avatar',
  'profile.avatarPresets': 'Colores predefinidos',
  'profile.avatarUpload': 'Subir una foto…',
  'profile.avatarRemove': 'Quitar avatar',
  'photo.errorFormat': 'Formato no admitido. Usa JPEG, PNG, WebP o GIF.',
  'photo.errorProcess': 'No se pudo procesar la imagen.',
  'photo.errorTooLarge': 'La imagen es demasiado grande incluso tras optimizarla.',
  'photo.errorRead': 'No se pudo leer la imagen.',

  // --- Sesiones ---
  'sessions.title': 'Sesiones abiertas',
  'sessions.current': 'Este dispositivo',
  'sessions.signed_in': 'Iniciada {time}',
  'sessions.close_one': 'Cerrar esta sesión',
  'sessions.close_named': 'Cerrar la sesión de {device}',
  'sessions.close_one_confirm':
    '{device} saldrá de tu cuenta y tendrá que volver a iniciar sesión para usarla.',
  'sessions.close_others': 'Cerrar todas las sesiones',
  'sessions.close_others_note': 'Esta incluida: tendrás que volver a entrar.',
  'sessions.close_all_confirm':
    'Se cerrarán todas las sesiones, también esta. Tendrás que volver a entrar en cada dispositivo.',
  'sessions.empty': 'No hay otras sesiones abiertas.',
  'sessions.failed': 'No se han podido cargar las sesiones.',
  'common.loading': 'Cargando…',
  'common.retry': 'Reintentar',

  // --- Dispositivos ---
  'devices.title': 'Dispositivos',
  'devices.current': 'Este dispositivo',
  'devices.trusted': 'De confianza',
  'devices.trust': 'Marcar de confianza',
  'devices.forget': 'Olvidar este dispositivo',
  'devices.forget_named': 'Olvidar {device}',
  'devices.forget_confirm':
    '{device} dejará de reconocerse y perderá la confianza. Si vuelves a entrar desde él, contará como un dispositivo nuevo.',
  'devices.empty': 'Todavía no hay dispositivos reconocidos.',
  'devices.failed': 'No se han podido cargar los dispositivos.',
  'signature.title': 'Firma guardada',
  'signature.help':
    'La firma que pediste a CertiPDF que recordara al firmar a mano. Se guarda cifrada en tu cuenta.',
  'signature.empty':
    'No tienes ninguna firma guardada. Al firmar a mano en CertiPDF, marca «Recordar mi firma».',
  'signature.failed': 'No se ha podido cargar tu firma guardada.',
  'signature.preview': 'Tu firma guardada',
  'signature.saved_on': 'Guardada el {date}',
  'signature.delete': 'Borrar la firma guardada',
  'signature.delete_confirm':
    'Se borrará tu firma guardada. Los documentos que ya firmaste la conservan; la próxima vez que firmes a mano tendrás que dibujarla de nuevo.',

  // --- Seguridad ---
  'security.title': 'Seguridad',
  'security.failed': 'Algo ha fallado. Inténtalo de nuevo.',
  'security.too_many': 'Demasiados intentos. Espera unos minutos e inténtalo de nuevo.',
  'security.password.not_valid':
    'La contraseña nueva no cumple los requisitos. Revisa la lista e inténtalo de nuevo.',
  'security.mfa.not_verified': 'El código o la contraseña no son correctos.',
  'security.mfa.already_on':
    'La aplicación de autenticación ya está activada. Desactívala antes de configurarla otra vez.',
  'security.mfa.code_wrong':
    'Ese código no es correcto. Comprueba la hora del dispositivo e inténtalo de nuevo.',
  'security.mfa.no_setup': 'No hay ninguna configuración en curso. Empieza de nuevo.',
  'security.mfa.not_on': 'La aplicación de autenticación no está activada.',
  'security.session_expired': 'Tu sesión ha terminado. Vuelve a entrar para seguir.',
  'security.passkeys.only_way_in':
    'Tu cuenta no tiene contraseña y esta clave de acceso es tu única forma de entrar. Añade otra antes de quitar esta.',
  'security.mfa.required_by_org':
    'Tu organización exige la verificación en dos pasos, así que siempre tiene que quedarte una forma de hacerla: la aplicación de autenticación o una clave de acceso.',
  'security.passkeys.last_unlocks':
    'Si es esta clave la que abre tus datos cifrados, dejarán de abrirse en los dispositivos donde no estén ya abiertos.',
  'security.passkeys.remove_last_confirm':
    'Ya no podrás iniciar sesión con {name}. Es tu última clave de acceso y no usas aplicación de autenticación: la verificación en dos pasos se desactivará y volverá a bastar tu contraseña para entrar.',
  'security.mfa.passkeys_off_hint':
    'Para desactivarla, quita tus claves de acceso aquí abajo. Sin ninguna, volverá a bastar tu contraseña para entrar.',
  'security.mfa.disable_app_title': '¿Quitar la aplicación de autenticación?',
  'security.mfa.disable_warning_passkeys':
    'Los códigos de recuperación dejarán de valer. La verificación en dos pasos sigue activa con tus claves de acceso. Para lo que pide confirmar que eres tú, como borrar la cuenta, necesitarás una clave que te pida PIN, huella o cara.',
  'security.password.title': 'Contraseña',
  'security.password.warning': 'Cambiarla cierra la sesión en todas partes, también aquí.',
  'security.password.current': 'Contraseña actual',
  'security.password.new': 'Contraseña nueva',
  'security.password.requirements': 'Requisitos de la contraseña nueva:',
  'security.password.req_length': {
    one: 'Al menos {count} carácter',
    other: 'Al menos {count} caracteres',
  },
  'security.password.req_complexity': 'Letras y al menos un número',
  'security.password.req_different': 'Distinta de la contraseña actual',
  'security.password.req_met': 'Cumplido',
  'security.password.req_pending': 'Pendiente',
  'security.password.submit': 'Cambiar la contraseña',
  'security.password.done':
    'Contraseña cambiada. Se han cerrado todas las sesiones, esta incluida.',
  'security.password.signin_again': 'Volver a entrar',
  'security.mfa.title': 'Verificación en dos pasos',
  'security.mfa.off': 'Sin configurar. Tu contraseña sola abre la cuenta.',
  'security.mfa.required':
    'Esta operación requiere la verificación en dos pasos. Configúrala aquí abajo y vuelve a entrar.',
  'security.mfa.on': 'Activada. Se te pide un código al entrar.',
  'security.mfa.on_passkeys':
    'Activada con tus claves de acceso. También puedes configurar una aplicación de autenticación.',
  'security.mfa.enable': 'Configurar',
  'security.mfa.scan': 'Escanea esto con tu aplicación de autenticación.',
  'security.mfa.qr_alt': 'Código QR de configuración de la verificación en dos pasos',
  'security.mfa.manual': 'O introduce esta clave a mano:',
  'security.mfa.code': 'Código de la aplicación',
  'security.mfa.confirm': 'Activar',
  'security.mfa.disable': 'Desactivar',
  'security.mfa.disable_hint': 'Para desactivarla, escribe un código vigente o tu contraseña.',
  'security.mfa.code_or_password': 'Código de la aplicación',
  'security.mfa.new_codes': 'Códigos de recuperación nuevos',
  'security.mfa.reautenticar':
    'Activar la verificación en dos pasos o sacar códigos de recuperación nuevos solo se puede poco después de entrar. Vuelve a entrar e inténtalo otra vez.',
  'security.codes.title': 'Códigos de recuperación',
  'security.codes.once':
    'Se enseñan una vez. Guárdalos en sitio seguro: cada uno sirve una sola vez.',
  'security.codes.saved': 'Ya los he guardado',
  'security.codes.regenerate_confirm':
    'Los códigos de recuperación actuales dejarán de valer al momento, también los que tengas impresos o guardados.',
  'security.codes.replaced':
    'Sustituyen a los códigos de recuperación que ya tenías: los anteriores ya no valen, tampoco los que tengas impresos o guardados.',
  'security.mfa.step.need': 'Antes de empezar',
  'security.mfa.step.need.heading': 'Qué necesitas',
  'security.mfa.step.need.desc':
    'Una aplicación de autenticación en el móvil. Muestra un código nuevo de seis cifras cada 30 segundos.',
  'security.mfa.step.need.apps_title': 'Vale cualquier aplicación de autenticación',
  'security.mfa.step.need.apps':
    'Por ejemplo: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Si no tienes ninguna, instálala antes de seguir.',
  'security.mfa.step.need.next': 'Empezar',
  'security.mfa.step.scan': 'Escanear',
  'security.mfa.step.scan.heading': 'Añade tu cuenta a la aplicación',
  'security.mfa.key_label': 'Clave de configuración',
  'security.mfa.step.code': 'Código',
  'security.mfa.step.code.heading': 'Escribe el código de la aplicación',
  'security.mfa.step.code.desc':
    'Así se comprueba que la aplicación y tu cuenta coinciden antes de activarla.',
  'security.mfa.code.hint': 'Seis cifras. Si cambia mientras lo escribes, usa el nuevo.',
  'security.mfa.step.codes.heading': 'Guarda tus códigos de recuperación',
  'security.codes.copy': 'Copiar todos',
  'security.codes.copied': 'Códigos copiados.',
  'security.codes.copy_failed': 'No se han podido copiar. Selecciónalos y cópialos a mano.',
  'security.codes.download': 'Descargar .txt',
  'security.codes.file_title': 'Códigos de recuperación de Sytue',
  'security.codes.file_account': 'Cuenta: {account}',
  'security.codes.file_date': 'Generados: {date}',
  'security.codes.file_note':
    'Cada código sirve una sola vez. Guarda este fichero en un lugar seguro, lejos del móvil.',
  'security.mfa.step.done': 'Hecho',
  'security.mfa.step.done.heading': 'La verificación en dos pasos está activada',
  'security.mfa.step.done.desc':
    'La próxima vez que entres se te pedirá un código de la aplicación.',
  'security.mfa.passkey_tip.title': 'Añade también una clave de acceso',
  'security.mfa.passkey_tip':
    'Una clave de acceso te deja entrar con la huella, la cara o el bloqueo de pantalla, sin escribir códigos.',
  'security.mfa.passkey_tip.action': 'Añadir clave de acceso',
  'security.mfa.close': 'Cerrar',
  'security.mfa.disable_title': '¿Desactivar la verificación en dos pasos?',
  'security.mfa.disable_warning': 'Volverá a bastar tu contraseña para entrar en la cuenta.',
  'common.cancel': 'Cancelar',

  // --- Perfil: el resto de la ficha ---
  'profile.given_name': 'Nombre',
  'profile.family_name': 'Apellidos',
  'profile.job_title': 'Puesto',
  'profile.department': 'Departamento',
  'profile.location': 'Ubicación',
  'profile.locale': 'Idioma',
  'profile.locale.hint': 'Se usa en toda la suite y en los mensajes que te enviamos.',

  // --- Passkeys ---
  'security.passkeys.title': 'Claves de acceso',
  'security.passkeys.remove': 'Quitar',
  'security.passkeys.remove_named': 'Quitar {name}',
  'security.passkeys.remove_confirm': 'Ya no podrás iniciar sesión con {name}.',
  'security.passkeys.unnamed': 'Clave sin nombre',

  // --- Contraseñas de aplicación ---
  'app_passwords.title': 'Contraseñas de aplicación',
  'app_passwords.hint':
    'Para las aplicaciones de correo que piden una contraseña. Cada una vale por sí sola y se revoca sin tocar las demás.',
  'app_passwords.label': 'Para qué es',
  'app_passwords.label.hint': 'Por ejemplo: correo del portátil, móvil.',
  'app_passwords.create': 'Crear contraseña',
  'app_passwords.revoke': 'Revocar',
  'app_passwords.revoke_named': 'Revocar {label}',
  'app_passwords.revoke_confirm':
    'Las aplicaciones que usen {label} dejarán de poder entrar. No se puede deshacer.',
  'app_passwords.empty': 'Todavía no hay contraseñas de aplicación.',
  'app_passwords.failed': 'No se han podido cargar las contraseñas de aplicación.',
  'app_passwords.unnamed': 'Sin nombre',
  'app_passwords.once': 'Se enseña una vez. Cópiala ya en la aplicación: no se puede volver a ver.',
  'app_passwords.saved': 'Ya la he copiado',
  'app_passwords.never_used': 'Sin usar',
  'app_passwords.last_used': 'Usada por última vez el {date}',
  'app_passwords.reautenticar':
    'Crear una contraseña de aplicación solo se puede en los cinco minutos siguientes a entrar. Vuelve a entrar e inténtalo otra vez.',

  // --- Perfil de configuración de Apple ---
  'profile.apple': 'Configurar Correo y Calendario en dispositivos Apple',
  'profile.apple.hint': 'Descarga un perfil de configuración para iPhone, iPad y Mac.',

  // --- Alta de passkeys ---
  'security.passkeys.hint':
    'Entra con tu huella, tu cara o una llave de seguridad, sin escribir contraseña.',
  'security.passkeys.add': 'Añadir clave de acceso',
  'security.passkeys.adding': 'Esperando a tu dispositivo…',
  'security.passkeys.name': 'Ponle nombre',
  'security.passkeys.name.hint': 'Por ejemplo: este portátil, llave USB.',
  'security.passkeys.duplicada': 'Esa llave ya está registrada en esta cuenta.',
  'security.passkeys.no_soportado': 'Este navegador no admite claves de acceso.',
  'security.passkeys.error': 'No se ha podido añadir la clave. Inténtalo de nuevo.',
  'security.passkeys.reautenticar':
    'Añadir o quitar una clave de acceso solo se puede en los cinco minutos siguientes a entrar. Vuelve a entrar e inténtalo otra vez.',
  'security.passkeys.sin_prf':
    'Clave de acceso añadida. Sirve para entrar, pero no puede abrir tus datos cifrados: este autenticador o este navegador no lo admiten. Añade otra; la de este dispositivo suele servir.',
  'security.passkeys.codes':
    'Tu primera clave de acceso trae códigos de recuperación. Si pierdes tus claves de acceso, escribe uno de ellos cuando Sytue ID te pida confirmar que eres tú. No desbloquean tus datos cifrados.',
  'security.passkeys.codes.continue': 'Continuar',

  // --- Plan y almacenamiento (cuentas personales) ---
  'plan.title': 'Plan y almacenamiento',
  'plan.loading': 'Cargando tu plan…',
  'plan.free': 'Plan gratuito',
  'plan.pro': 'Plan Pro · 200 GB',
  'plan.enterprise': 'Plan Enterprise · 1 TB · Soporte Premium',
  'plan.storage': 'Espacio usado',
  'plan.externalNote': 'El almacenamiento conectado amplía tu capacidad en Sytue.',
  'plan.externalCapacity': 'El almacenamiento conectado añade {capacity}.',
  'plan.externalUnknown': 'El proveedor no informa de su capacidad.',
  'plan.baseUsage': 'Sytue: {used} de {total}',
  'plan.paidUntil': 'Pagado hasta el',
  'plan.upgrade': 'Ampliar espacio',
  'plan.upgrade.hint':
    '200 GB por 5 €/Usuario/Mes (Pro) o 1 TB con Soporte Premium por 25 €/Usuario/Mes (Enterprise), para tu correo, archivos, fotos y documentos. Lo cancelas cuando quieras.',
  'plan.upgrade.soon': 'Los planes de pago llegarán pronto; de momento no se pueden contratar.',
  'plan.unavailable': 'Los pagos aún no están disponibles en esta instalación.',
  'plan.error': 'No se pudo cargar tu plan. Prueba de nuevo en un momento.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Acceso y recuperación',
  'recovery.hint':
    'Puedes entrar con tu @usuario, tu dirección de Sytue, tu móvil o tu correo de recuperación, siempre con la misma contraseña. El correo de recuperación recibe también el enlace para restablecerla.',
  'recovery.phone': 'Móvil',
  'recovery.phone.hint': 'Verificado por SMS al crear la cuenta.',
  'recovery.email': 'Correo de recuperación',
  'recovery.new': 'Nuevo correo de recuperación',
  'recovery.send': 'Enviar enlace de confirmación',
  'recovery.sent': 'Enlace enviado. Ábrelo desde esa dirección para confirmarla.',
  'recovery.remove': 'Quitar',
  'recovery.removed': 'Correo de recuperación quitado.',
  'recovery.invalid': 'Esa dirección no sirve: tiene que ser una dirección válida fuera de Sytue.',
  'recovery.wrong_password': 'La contraseña no es correcta.',
  'recovery.failed': 'No se ha podido guardar. Inténtalo de nuevo en un momento.',
  'recovery.password.hint':
    'Para cualquier cambio de esta tarjeta hace falta tu contraseña actual.',
  'recovery.username.new': 'Nuevo @usuario',
  'recovery.username.hint':
    'El que dejas queda reservado para ti 30 días, y se puede cambiar una vez cada 30 días.',
  'recovery.username.change': 'Cambiar el @usuario',
  'recovery.username.changed': '@usuario cambiado.',
  'recovery.username.invalid':
    'Ese @usuario no vale: usa de 3 a 64 letras, números, puntos o guiones.',
  'recovery.username.taken': 'Ese @usuario no está disponible.',
  'recovery.username.recent': 'Cambiaste tu @usuario hace menos de 30 días.',
  'recovery.username.is_address':
    'Tu @usuario es tu dirección de Sytue y no se ha podido mudar su buzón, así que no ha cambiado nada.',
  'recovery.username.address_hint':
    'Tu @usuario es tu dirección de Sytue: cambiarlo cambia tu dirección. La anterior te sigue llegando y nadie más podrá usarla. Se puede cambiar una vez cada 30 días.',
  'recovery.username.address_changed':
    'Tu dirección ahora es {address}. Lo que te manden a la anterior te sigue llegando.',
  'recovery.phone.none': 'Aún no tienes móvil: añade uno para entrar también con él.',
  'recovery.phone.new': 'Nuevo móvil',
  'recovery.phone.format': 'Con el prefijo del país, por ejemplo +34 600 000 000.',
  'recovery.phone.send': 'Enviar código',
  'recovery.phone.sent': 'Te hemos mandado un código por SMS al {phone}.',
  'recovery.phone.code': 'Código',
  'recovery.phone.confirm': 'Confirmar',
  'recovery.phone.changed': 'Móvil guardado.',
  'recovery.phone.invalid': 'Ese número no vale: escríbelo con el prefijo del país.',
  'recovery.phone.same': 'Ese ya es tu móvil.',
  'recovery.phone.wait': 'Espera un minuto antes de pedir otro código.',
  'recovery.phone.limit': 'Se han pedido demasiados códigos. Inténtalo más tarde.',
  'recovery.phone.code_wrong': 'El código no es correcto.',
  'recovery.phone.code_expired': 'El código ha caducado. Pide otro.',
  'recovery.phone.has_account': 'Ese móvil ya es de otra cuenta.',
  'recovery.phone.unavailable': 'Ahora mismo no se pueden mandar SMS. Inténtalo más tarde.',
  'delete.title': 'Borrar mi cuenta',
  'delete.hint':
    'Se borran tus credenciales y lo que es solo tuyo; lo que es de tu organización se queda en ella. Durante 30 días se puede recuperar.',
  'delete.link': 'Ver qué se borra y continuar',
  'common.copy': 'Copiar',
  'common.save': 'Guardar',
  'common.copied': 'Copiada.',
  'common.copy_failed': 'No se ha podido copiar. Selecciónala y cópiala a mano.',
  'security.passkeys.added_on': 'Añadida el {date}',
  'security.passkeys.last_used': 'Último uso {time}',
  'security.passkeys.never_used': 'Sin usar todavía',
  'security.passkeys.rename': 'Cambiar el nombre',
  'security.passkeys.rename_named': 'Cambiar el nombre de {name}',
  'security.passkeys.rename_label': 'Nombre nuevo',
  'security.passkeys.rename_failed': 'No se ha podido cambiar el nombre. Inténtalo otra vez.',
  'security.codes.print': 'Imprimir',
  'security.password.suggest': 'Sugerir una contraseña segura',
  'security.password.suggested':
    'Guárdala en tu gestor de contraseñas antes de cambiarla: la necesitarás para entrar.',
  'activity.title': 'Actividad reciente',
  'activity.hint':
    'Los inicios de sesión y los cambios de seguridad de tu cuenta de los últimos {days} días, primero lo más reciente.',
  'activity.empty': 'Nada en los últimos {days} días.',
  'activity.failed': 'No se ha podido cargar la actividad reciente.',
  'activity.more': 'Ver todo',
  'activity.not_you': '¿No reconoces algo? Cambia la contraseña y cierra las sesiones abiertas.',
  'activity.change_password': 'Cambiar la contraseña',
  'activity.see_sessions': 'Ver las sesiones abiertas',
  'activity.kind.signin': 'Inicio de sesión',
  'activity.kind.signin_locked': 'Acceso bloqueado tras varios intentos fallidos',
  'activity.kind.password_changed': 'Contraseña cambiada',
  'activity.kind.mfa_enabled': 'Verificación en dos pasos activada',
  'activity.kind.mfa_disabled': 'Verificación en dos pasos desactivada',
  'activity.kind.recovery_codes': 'Códigos de recuperación nuevos',
  'activity.kind.passkey_added': 'Passkey añadida',
  'activity.kind.passkey_removed': 'Passkey quitada',
  'activity.kind.passkey_renamed': 'Passkey con nombre nuevo',
  'activity.kind.app_password_created': 'Contraseña de aplicación creada',
  'activity.kind.app_password_revoked': 'Contraseña de aplicación revocada',
  'activity.kind.sessions_closed': 'Sesiones cerradas',
  'activity.kind.device_trusted': 'Dispositivo marcado de confianza',
  'activity.kind.device_removed': 'Dispositivo olvidado',
  'activity.kind.recovery_changed': 'Opciones de recuperación cambiadas',
  'activity.kind.username_changed': '@usuario cambiado',
  'activity.kind.other': 'Cambio en la cuenta',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'Correctos: {ok} de {total}',
  'checkup.unknown': 'No se ha podido comprobar: {what}',
  'checkup.ok.recuperacion': 'Puedes volver a entrar si olvidas la contraseña',
  'checkup.ok.sesiones': 'Sin sesiones en otros dispositivos',
  'checkup.ok.contrasenas_app': 'Ninguna contraseña de aplicación lleva 90 días sin uso',
  'checkup.ok.dispositivos': 'Ningún dispositivo de confianza lleva 90 días sin verse',

  // --- Buscador del índice ---
  'search.label': 'Buscar un ajuste',
  'search.empty': 'Ningún ajuste coincide.',
  'search.results': 'Ajustes encontrados: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Mostrar: {field}',
  'password.caps': 'Bloq Mayús está activado.',
  'password.unset':
    'Esta cuenta no tiene contraseña: entras con una clave de acceso o a través de tu organización.',
  'password.unknown':
    'No sabemos si la contraseña ha cambiado. Prueba a entrar con la nueva antes de repetirlo.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Cambios sin guardar',
  'profile.discard': 'Descartar los cambios',
  'profile.email.hint_plain': 'Cambiarla es otro proceso.',
  'verify.pending':
    'Esta dirección aún no está verificada: abre el enlace del correo que te enviamos.',
  'verify.send': 'Volver a enviar el enlace',
  'verify.sent': 'Enlace enviado. Ábrelo desde ese buzón y recarga esta página.',
  'verify.failed': 'No se ha podido enviar el enlace. Inténtalo más tarde.',
  'verify.unknown': 'No sabemos si el enlace se ha enviado. Mira tu correo antes de pedir otro.',

  // --- Tarjeta de contacto ---
  'card.title': 'Tu tarjeta de contacto',
  'card.hint': 'Un fichero con tu nombre, tu puesto y tu correo, para dárselo a quien quieras.',
  'card.phone': 'Incluir mi móvil: {phone}',
  'card.download': 'Descargar .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Encuadra tu foto',
  'crop.hint':
    'Arrastra la foto o usa los deslizadores, que también se mueven con las flechas del teclado.',
  'crop.zoom': 'Ampliación',
  'crop.x': 'Posición horizontal',
  'crop.y': 'Posición vertical',
  'crop.use': 'Usar la foto',

  // --- Organizaciones ---
  'orgs.title': 'Tus organizaciones',
  'orgs.hint': 'Entrar en una o dejarla lo gestiona su administración.',
  'orgs.in_use': 'En uso',
  'orgs.not_active': 'No activa',
  'orgs.personal': 'Cuenta personal',
  'orgs.switch': 'Cambiar',
  'orgs.switch_named': 'Cambiar a {org}',
  'orgs.switch_failed': 'No se ha podido cambiar de organización. Inténtalo de nuevo.',
  'orgs.failed': 'No se han podido cargar tus organizaciones.',
  'orgs.empty': 'Esta cuenta no pertenece a ninguna organización.',
  'orgs.role.owner': 'Propietario',
  'orgs.role.admin': 'Administrador',
  'orgs.role.member': 'Miembro',
  'orgs.role.billing': 'Facturación',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Almacenamiento',
  'storage.org_hint': 'Este espacio es de toda la organización y lo gestiona su administración.',
  'storage.failed': 'No se ha podido cargar el espacio usado.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Detalles',
  'sessions.close_rest': 'Cerrar las demás sesiones',
  'sessions.close_rest_confirm':
    'Sesiones abiertas: {total}. Se cierran todas menos la que estás usando ahora.',
  'sessions.close_rest_done': 'Hecho: las demás sesiones están cerradas.',
  'sessions.close_rest_failed': 'No se han cerrado. Otras sesiones que siguen abiertas: {count}',
  'sessions.maybe_this': 'Parece este navegador',
  'sessions.how': 'Se entró con',
  'sessions.amr.org': 'Tu organización',
  'sessions.expires': 'Caduca',
  'sessions.browser': 'Navegador',
  'devices.first_seen': 'Visto por primera vez',
  'devices.last_seen': 'Visto por última vez',
  'devices.forget_old': 'Olvidar los que llevan 90 días sin verse',
  'devices.forget_old_confirm':
    'Dispositivos que se van a olvidar: {count}. Dejan de ser de confianza y volverán a pedir la verificación en dos pasos.',
  'devices.forget_old_kept': 'Se conservan porque se parecen a este navegador: {device}',
  'cleanup.working': 'En marcha: {done} de {total}',
  'cleanup.done': 'Quitados: {done}',
  'cleanup.partial': 'Quitados: {done}. Sin hacer: {left}.',
  'cleanup.wait': 'Demasiadas peticiones seguidas: podrás continuar dentro de {seconds} s.',
  'cleanup.unknown': 'No ha llegado respuesta y no sabemos si se ha hecho.',
  'cleanup.check': 'Volver a mirar',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Revocar las que llevan 90 días sin uso',
  'app_passwords.revoke_old_confirm':
    'Contraseñas que se van a revocar: {count}. Los programas que las usan dejarán de conectarse.',
  'connect.title': 'Datos de conexión',
  'connect.hint':
    'Lo que pide el programa además de esa contraseña. Los dos servidores de correo usan SSL/TLS.',
  'connect.failed': 'No se han podido cargar los datos de conexión.',
  'connect.user': 'Tu dirección (usuario)',
  'connect.imap_host': 'Servidor de entrada (IMAP)',
  'connect.imap_port': 'Puerto de entrada',
  'connect.smtp_host': 'Servidor de salida (SMTP)',
  'connect.smtp_port': 'Puerto de salida',
  'connect.caldav': 'Calendario (CalDAV)',
  'connect.carddav': 'Contactos (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Códigos de recuperación que quedan: {count}',
  'security.codes.low': 'Pide otros nuevos antes de quedarte sin ninguno.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Filtrar por tipo',
  'activity.filter.all': 'Todo',
  'activity.new_ip': 'Dirección IP no vista antes en esta lista',
  'activity.export_hint': 'Filas: {count}, con la fecha, el suceso y la dirección IP.',
  'activity.csv.date': 'Fecha',
  'activity.csv.event': 'Suceso',
  'activity.export': 'Descargar .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'No he sido yo',
  'notme.sessions': 'Empieza por aquí: echa a quien haya entrado y te deja solo a ti dentro.',
  'notme.devices':
    'Marca los que no reconozcas: un dispositivo de confianza se salta la verificación en dos pasos.',
  'notme.apps':
    'Marca las que no reconozcas: abren tu correo sin la verificación en dos pasos, y cambiar la contraseña no las revoca.',
  'notme.second':
    'Comprueba que la verificación en dos pasos está activada y que todo lo que sale aquí es tuyo.',
  'notme.elsewhere':
    'Quitar o cambiar algo se hace en su sección. Al volver, sigues por este paso.',
  'notme.password': 'Déjala para el final: cambiarla cierra todas las sesiones, también esta.',
  'notme.remove': 'Quitar lo marcado',
};
