/**
 * Catálogo INGLÉS — la fuente de verdad (docs/CONVENTIONS.md §13.1). Las cadenas
 * nacen aquí y los otros cuatro catálogos son traducciones de este original; el
 * tipo `Catalog` los obliga a tener EXACTAMENTE estas claves, así que añadir una
 * clave aquí rompe la compilación de es/fr/de/it hasta que se traduzca.
 *
 * Convenios: claves `dominio.cosa`, variables entre llaves (`{name}`), y valor
 * objeto `{ one, other, ... }` cuando el texto depende de una cantidad (la
 * categoría la elige `Intl.PluralRules`, no un `n === 1`).
 */
export const en = {
  'matrix.reset': 'I don’t have another device',
  'matrix.resetAction': 'Reset encryption',
  'matrix.resetBody':
    'Your account’s encryption will be reset. Earlier encrypted messages will only be readable on devices that already have them, and you’ll need to verify your other devices and your contacts again.',
  'matrix.resetUnderstood': 'I understand I may lose access to earlier encrypted messages',
  'matrix.unknownKey':
    'This account was encrypted before Sytue protected its key with your sign-in. Verify this device from another one where you’re already signed in.',
  'matrix.unlocking': 'Unlocking your encrypted data…',
  'vault.working': 'Still working: {read} items read, {written} saved.',
  'matrix.signIn': 'Sign in to Sytue ID',
  'matrix.signInBody':
    'Your Sytue ID sign-in unlocks your encrypted data on this device. Sign in again with your password or passkey to open it here.',
  // Device verification and recovery shared by the suite.
  'matrix.allowStorageTitle': 'Allow encrypted processing',
  'matrix.allowStorageBody':
    'Allow this verified device to process new encrypted data for this app.',
  'matrix.allowStorageAction': 'Allow this device',
  'matrix.choosePerson': 'Choose someone in this channel',
  'matrix.notices': 'Third-party licences',
  'action.cancel': 'Cancel',
  'action.done': 'Done',
  'matrix.auth': 'Confirm your identity',
  'matrix.authContinue': 'I’ve completed sign-in',
  'matrix.compare': 'Compare these emoji on both devices.',
  'matrix.connect': 'Set up this device',
  'matrix.devices': 'Your devices',
  'matrix.failed': 'Encryption could not be set up. Try again.',
  'vault.wrongKey':
    'This app’s encrypted data was locked with a different Sytue ID unlock key from the one in this browser. Sign in to Sytue ID again to bring the current key here. If the earlier key is lost, you can empty this app’s encrypted data and start again.',
  'vault.wrongKeyDevice':
    'This app’s encrypted data was locked with a different Sytue ID unlock key from the one on this device. Sign in to Sytue ID again to bring the current key here. If the earlier key is lost, you can empty this app’s encrypted data and start again.',
  'vault.release': 'Empty and go back to the server data',
  'vault.releaseTitle': 'Go back to the server data',
  'vault.releaseBody':
    'When this app’s data was moved to encryption from a desktop or mobile app, the server kept a copy exactly as it was at that moment. If you can’t open the encrypted data, this app can go back to that copy. Everything written after the move, on any device, is lost and can’t be recovered.',
  'vault.releaseUnderstood':
    'I understand that everything written after the move to encryption will be lost',
  'vault.releaseSignIn': 'To confirm it’s you, Sytue ID will ask you to sign in again first.',
  'vault.releaseFailed': 'Could not go back to the server data. Try again.',
  'vault.releaseMerging':
    'The organisation is being merged. Try again once the merge has finished.',
  'vault.retiredBody':
    'This app’s data was moved to encryption from a desktop or mobile app, and the apps no longer use that encryption. To continue, go back to the copy the server kept at that moment. Everything written after the move, on any device, is lost and can’t be recovered.',
  'vault.releaseElsewhere':
    'This app’s data was moved to encryption from a desktop or mobile app, and the apps no longer use that encryption. To go back to the server data, open the app it belongs to.',
  'vault.releaseBuilding':
    'Moving this app’s data to encryption was started on another device and hasn’t finished yet. Try again later.',
  'vault.moveTitle': 'Move Drive to the encrypted vault',
  'vault.moveOffer':
    'Your Drive is still stored in the previous encryption. Move it to the vault used by the web and your other devices.',
  'vault.moveAction': 'Move to the vault',
  'vault.moveBody':
    'All your files and folders, with their versions, will be copied to the encrypted vault and checked one by one. Nothing is deleted from the previous encryption. Keep this app open until it finishes; if it stops, it continues where it left off.',
  'vault.moveUnderstood':
    'I understand that, once finished, this Drive will be used from the vault',
  'vault.moveCopying': 'Copying and checking your files…',
  'vault.moveDone': 'Done. Your Drive is now in the encrypted vault.',
  'vault.moveFailed':
    'The copy could not be finished. Your files are still in the previous encryption. Try again.',
  'vault.movePending':
    'This device still has changes to send. Wait for them to finish and try again.',
  'vault.copyInProgress':
    'Another device is moving your Drive to the encrypted vault. Wait for it to finish and try again.',
  'vault.copyCancel': 'Cancel the copy',
  'vault.copyCancelHint': 'If that copy has stalled, you can cancel it: nothing is deleted.',
  'vault.releaseNotice':
    'This app’s data was moved to encryption from a desktop or mobile app, and the apps no longer use that encryption. What you see here is the copy the server kept at that moment. To be able to change it, go back to the server data.',
  'notifications.kind.security.storage.released': '{name} went back to your data on the server',
  'notifications.kind.security.storage.released_by_admin':
    'An organisation’s administrators moved {name} back to the data on the server',
  'vault.signInAgain': 'Sign in to Sytue ID again',
  'vault.addPasskey': 'Add a passkey',
  'vault.addPasskeyBody':
    'Your account has no Sytue password: what opens your encrypted data is a passkey that supports it. Add it in the browser; the one on this device (fingerprint, face or screen lock) usually does. When you finish, you come back here and your data opens.',
  'vault.empty': 'Empty encrypted data',
  'vault.emptyTitle': 'Empty this app’s encrypted data',
  'vault.emptyBody':
    'The data this app encrypted with the lost key will be deleted from Sytue and a new key will be created. Nothing else in your account is affected. This cannot be undone.',
  'vault.emptyUnderstood': 'I understand that the data encrypted with the lost key will be deleted',
  'vault.emptyMailBody':
    'This app’s encrypted mail will be deleted from Sytue and a new key will be created. Mail starts again from the copy the server kept when your mail moved to encryption; if it was encrypted from the start, it starts empty. Anything that exists only in the vault is lost: mail you have received since it moved there, the copy of what you have sent and anything you changed (folders, drafts, signatures and filters). Scheduled sends that have not gone out will not be sent. This device’s settings and the rest of your account are not affected. This cannot be undone.',
  'vault.emptyMailUnderstood':
    'I understand that mail received and changes made in Mail since it moved to the vault will be deleted',
  'vault.emptyMailLostBody':
    'This app’s encrypted mail will be deleted from Sytue and a new key will be created. The server no longer keeps any copy of your messages: the ones in the vault are lost forever, along with drafts, signatures and anything you changed in folders and filters. Scheduled sends that have not gone out will not be sent. This device’s settings and the rest of your account are not affected. This cannot be undone.',
  'vault.emptyMailLostUnderstood': 'I understand that all my mail will be lost forever',
  'vault.mailClientsUnavailable':
    'Mail clients (IMAP and SMTP) are not available: your mail is in the vault and only opens in Sytue Mail.',
  'vault.failed':
    'The encrypted data could not be opened. Try again or sign in to Sytue ID again. If the key is lost, you can empty this app’s encrypted data.',
  'vault.failedMail':
    'Your encrypted mail could not be opened. Try again or sign in to Sytue ID again. If it still won’t open, you can empty it; you’ll see what is lost first.',
  'vault.accessDenied':
    'Your account doesn’t have access to its encrypted data in this organization right now. If you think this is a mistake, contact whoever manages your organization.',
  'vault.moreInfo': 'More information',
  'vault.attention': 'Your encrypted data needs attention',
  'vault.gateTitle': 'Unlock your data',
  'vault.gateOpeningBody': 'It is decrypted on this device. This usually takes a few seconds.',
  'vault.gateSlow':
    'This is taking longer than usual, but it is still working. There is nothing you need to do.',
  'vault.gateBrowser': 'Finish in your browser',
  'vault.gateBrowserBody':
    'Sign in to Sytue ID with your password or passkey. When you come back here, your data opens by itself.',
  'vault.gateWrongKey': 'Your current key is needed',
  'vault.gateLater': 'Come back in a while',
  'vault.gateNote': 'Your data is encrypted and opened on your devices.',
  'vault.gateShow': 'Show password',
  'vault.aiNote':
    'This content is end-to-end encrypted. If you use Sytue AI, this device sends it so it can read it and answer. This only happens when you ask, and what is stored stays encrypted.',
  'matrix.incoming': 'Verify this device',
  'matrix.match': 'They match',
  'matrix.mismatch': 'They don’t match',
  'matrix.revoke': 'Sign out device',
  'matrix.subtitle':
    'Messages and files are encrypted on your devices. Only verified devices can read them.',
  'matrix.tab': 'Rooms is open in another tab. Close it to use this device here.',
  'matrix.title': 'End-to-end encryption',
  'matrix.trusted': 'Device verified',
  'matrix.verify': 'Verify with another device',
  'matrix.verifyPeopleFirst':
    'Verify the people in this conversation before sending your first message.',
  'matrix.verifyPerson': 'Verify a person',
  'matrix.waiting': 'Waiting for the other device…',
  'state.loading': 'Loading…',

  // Genéricos del cromo
  'action.retry': 'Retry',
  'account.connectFailed': 'This account could not be connected.',
  'error.connection': 'Check your connection and try again.',

  // Etiquetas de accesibilidad del design system. Las pinta @sytue/ui en las
  // diez apps y solo las oye un lector de pantalla: sin traducir, un usuario
  // alemán escucha «Cerrar» y «Cargando» en medio de una interfaz en alemán.
  'ui.save': 'Save',
  'ui.cancel': 'Cancel',
  'ui.close': 'Close',
  // Se anuncia junto a la etiqueta de todo campo obligatorio de la suite.
  'ui.required': '(required)',
  'ui.loading': 'Loading',
  'ui.selectRow': 'Select row',
  'ui.dismissNotification': 'Dismiss notification',
  'ui.mainNav': 'Main navigation',
  'ui.openNav': 'Open navigation',
  'ui.closeNav': 'Close navigation',
  'ui.settingsIndex': 'Sections on this page',
  'ui.backToList': 'Back to the list',
  'ui.suiteOpen': 'Sytue: apps, search, notifications and account',
  'ui.suiteClose': 'Back to the app',
  'ui.noResults': 'No results.',

  // Medidor de uso (Meter). El aviso se dice TAMBIÉN con palabras: un umbral que
  // solo existe como color no llega a quien no lo percibe (WCAG 1.4.1).
  'ui.meter.almostFull': 'almost full',
  'ui.meter.full': 'full',

  // Barra de acciones en lote (BulkActionBar).
  'ui.bulk.region': 'Actions for the selection',
  'ui.bulk.clear': 'Clear selection',

  // Campo con botón de copiar (CopyField). «Copied: {label}» lo oye el lector
  // de pantalla; el fallo se dice con palabras porque no se finge que se copió.
  'ui.copy.copy': 'Copy',
  'ui.copy.copyLabel': 'Copy {label}',
  'ui.copy.copied': 'Copied',
  'ui.copy.copiedLabel': 'Copied: {label}',
  'ui.copy.failed': "Couldn't copy. Select the value and copy it by hand.",
  'ui.copy.secret': 'secret',
  'ui.migas.ocultas': 'Show hidden folders',

  // Wizard chrome. It lives here and not in each app because the wizard is a
  // system component: hard-coding its buttons meant every wizard in the suite
  // showed them in Spanish, whatever language the user had chosen.
  'ui.wizard.back': 'Back',
  'ui.wizard.next': 'Continue',
  'ui.wizard.cancel': 'Cancel',
  'ui.wizard.progress': 'Progress',
  'ui.wizard.goToStep': 'Back to step {n}: ',
  'ui.wizard.stepOf': 'Step {n} of {total}: ',
  'ui.review.edit': 'Edit',

  // Shell
  'shell.skipToContent': 'Skip to content',
  'shell.appSwitcher': 'Sytue One — suite apps',
  'shell.apps': 'Sytue One apps',
  // Sections of a bundle (Sytue One on the Apple stores, ADR 0090): the rail, the
  // tab bar, the sheet opened from the brand and the macOS «Sections» menu.
  'shell.sections': 'Sections',
  'shell.sections.home': 'Home',
  'shell.sections.open': 'Go to another section',
  'shell.shortcutHint': 'Shortcut: {keys}',
  'shell.shortcuts.title': 'Keyboard shortcuts',
  'shell.shortcuts.group': 'Whole suite',
  'shell.shortcuts.search': 'Search across Sytue One',
  'shell.shortcuts.help': 'Show this list',
  'shell.shortcuts.close': 'Close a dialog or menu',
  'shell.shortcuts.contextMenu': 'Open the context menu',
  'shell.shortcuts.key.shift': 'Shift',
  // Solo las apps nativas: la lista de inicio del sistema y montar Drive como disco.
  'shell.launchAtLogin': 'Open at login',
  'shell.os.markRead': 'Mark as read',
  'shell.os.snooze': 'Snooze',
  'shell.os.archive': 'Archive',
  'shell.os.reply': 'Reply',
  'shell.os.replyHint': 'Write a reply',
  'shell.os.join': 'Join',
  'shell.os.about': 'About {app}',
  'shell.os.quit': 'Quit {app}',
  'shell.os.hide': 'Hide {app}',
  'shell.os.services': 'Services',
  'shell.os.hideOthers': 'Hide Others',
  'shell.os.showAll': 'Show All',
  'shell.os.settings': 'Settings…',
  'shell.os.file': 'File',
  'shell.os.edit': 'Edit',
  'shell.os.window': 'Window',
  'shell.os.help': 'Help',
  'shell.os.closeWindow': 'Close Window',
  'shell.os.minimize': 'Minimize',
  'shell.os.zoom': 'Zoom',
  'shell.os.bringAll': 'Bring All to Front',
  'shell.os.fullscreen': 'Enter Full Screen',
  'shell.os.undo': 'Undo',
  'shell.os.redo': 'Redo',
  'shell.os.cut': 'Cut',
  'shell.os.paste': 'Paste',
  'shell.os.selectAll': 'Select All',
  'shell.os.recent': 'Open Recent',
  'shell.os.clearRecent': 'Clear Menu',
  'shell.os.share': 'Share…',
  'shell.os.preview': 'Preview',
  'shell.os.serviceNote': 'New Note in Sytue Notepads',
  'shell.os.serviceMail': 'New Email with Sytue Mail',
  'shell.os.sendMail': 'Send with Sytue Mail',
  'shell.os.uploadDrive': 'Upload to Sytue Drive',
  'shell.os.waitingPower': 'Paused while power saving is on',
  'shell.os.reminders': 'Reminders',
  'shell.os.notificationsOff': 'Notifications from {app} are turned off on this device.',
  'shell.os.mailLinks': 'Use Sytue Mail for email links',
  'shell.mountDrive': 'Connect Drive to this computer',
  'shell.update.check': 'Check for updates',
  'shell.update.install': 'Update to version {version}',
  'shell.update.available': 'A new version of {app} is available',
  'shell.update.availableBody': 'Version {version} is ready. Click to install it.',
  'shell.update.upToDate': '{app} is up to date',
  'shell.update.current': 'Installed version: {version}.',
  'shell.update.failed': '{app} could not be updated',
  'shell.update.failedBody': 'Try again later or download it from the portal.',
  'shell.keyring.missing': 'This computer has no keyring',
  'shell.keyring.missingBody':
    'Your Sytue session is stored encrypted in a file only you can access. Turn on KWallet or GNOME Keyring to protect it better.',
  'shell.lock.toggle': 'Require {metodo} to open',
  'shell.lock.devicePassword': 'the computer password',
  'shell.lock.reason': 'unlock your Sytue session',
  'shell.lock.signInTitle': 'Sign in with your Sytue account',
  'shell.lock.signInBody':
    "This computer can't confirm it's you with a fingerprint, face or its password. To open the app with the lock on, sign in with your Sytue account.",
  'shell.documentsProvider.openApp': 'Open Sytue Drive to see your files here.',
  'shell.crash.notice': 'Last time, {app} closed because of an error.',
  'shell.crash.copy': 'Copy the report',
  'shell.graphics.unsupported':
    'This app needs OpenGL 2.1 and this computer’s graphics driver does not offer it ({detalle}). Install or update the graphics card driver. Without a graphics card (remote desktop or virtual machine) it cannot open.',
  'shell.lock.reasonNotebook': 'open your encrypted notebook',
  'shell.lock.faceIdUsage': 'Sytue uses Face ID to unlock your session when you open the app.',
  'shell.photos.libraryUsage':
    'Sytue reads the photos and videos on this device to back them up to your Sytue Drive.',
  'shell.photos.libraryAddUsage': 'Sytue saves the photos you download to your photo library.',
  'shell.widgets.wake': 'Update widgets while the app is closed',
  'shell.widgets.wakeHelp':
    'When something of yours changes, Sytue wakes the app with an empty Apple notification so it can refresh its widget. Apple sees which app and when, never what changed.',
  'shell.call.microphoneUsage':
    'Sytue Rooms uses the microphone only during a call, and only when you turn it on.',
  'shell.call.cameraUsage':
    'Sytue Rooms uses the camera only during a call, and only when you turn it on.',
  'offline.status': 'Offline',
  'offline.description':
    'Showing content saved on this device. Online-only actions will be available after reconnecting.',

  // Organización sin derecho de uso (el token sale sin `tenant`)
  'noOrg.title': 'Your organization has no active subscription',
  'noOrg.description':
    'You are signed in, but the suite cannot load your data until the subscription is completed.',
  'noOrg.action': 'Complete the subscription',

  // Puerta cerrada: sesión válida SIN el rol/permiso que la página exige (403).
  // La devuelve el guard compartido, así que sirve a las 10 apps de la suite.
  'forbidden.title': 'You do not have access to this page',
  'forbidden.description':
    'You are signed in, but your account does not have the permissions this section requires. Ask an administrator of your organisation to grant them.',
  'forbidden.action': 'Back to Sytue One',
  // Solo organizaciones: una cuenta personal que llega a Sytue ERP o Sytue Web.
  'forbidden.org_only.title': 'For organisations only',
  'forbidden.org_only.body':
    'This app is for organisations, and you are signed in with a personal account. Create an organisation to use it.',
  'forbidden.org_only.action': 'Create an organisation',
  // Session ended or a fresh sign-in needed (`VolverAEntrar`, @sytue/shell): the reason
  // and the button. `endedKeepWork` goes with the new-tab button, so nothing typed is lost;
  // `endedNative`, in the mobile app, which has no new tab; `otherAccount`, when the session
  // came back with another account or organisation and nothing typed is sent.
  'session.signInAgain': 'Sign in again',
  'session.signInNewTab': 'Sign in in a new tab',
  'session.ended': 'Your session has ended. Sign in again to continue.',
  'session.endedKeepWork':
    'Your session has ended. Sign in in a new tab, then come back here and try again: what you’ve written is still here.',
  'session.endedNative':
    'Your session has ended. Signing in again reloads this page and anything not saved is lost: copy it first if you need it.',
  'session.otherAccount':
    'You signed in again with a different account or organisation. This page belongs to the previous one, so nothing has been sent: copy what you need and reload the page, or sign in again with the previous one.',
  'session.reload': 'Reload page',

  // Ruta inexistente (404): la página que inyecta `sytueNoEncontrada()` en las
  // superficies SSR. Mismos textos que el 404 de www, sin la invitación a la suite.
  'notFound.overline': 'Error 404',
  'notFound.title': 'We could not find this page',
  'notFound.description': 'The link may have changed.',
  'notFound.action': 'Back to home',

  // Búsqueda global
  'search.placeholder': 'Search Sytue One…',
  'search.label': 'Global search',
  'search.busy': 'Searching',
  'search.results': 'Search results',
  'search.resultCount': { one: '{count} result', other: '{count} results' },
  'search.failedShort': 'Search failed',
  'search.failed': 'The search could not be completed',
  'search.emptyTitle': 'No results for “{query}”',
  'search.emptyDescription': 'Try other words or check the spelling.',
  'search.partial': '{sources} did not respond, so some results may be missing.',
  'search.ai.applied': 'Understood as',
  'search.ai.busy': 'Working out what you mean…',
  'search.ai.literal': 'Search the exact words',
  'search.ai.source': 'in {name}',
  'search.ai.kind': 'only {kind}',
  'search.ai.range': '{from} – {to}',
  'search.ai.since': 'since {from}',
  'search.ai.until': 'until {to}',
  'search.kind.file': 'files',
  'search.kind.message': 'messages',
  'search.kind.event': 'events',
  'search.kind.contact': 'contacts',
  'search.kind.note': 'notes',
  'search.kind.channel': 'channels',
  'suitePalette.dialog': 'Go to or search',
  'suitePalette.input': 'Search or go to',
  'suitePalette.placeholder': 'Search Sytue One or go to…',
  'suitePalette.typeToSearch': 'Type to search across Sytue One',
  'suitePalette.calculator': 'Calculator',
  'suitePalette.hint.move': 'move',
  'suitePalette.hint.open': 'open',
  'suitePalette.hint.close': 'close',

  // Notificaciones
  'notifications.title': 'Notifications',
  'notifications.viewAll': 'View all notifications',
  'notifications.historic': 'Before the notification log',
  'notifications.loadMore': 'Load more',
  'notifications.noneLoaded': 'None among those loaded.',
  'notifications.buttonLabel': {
    one: 'Notifications ({count} unread)',
    other: 'Notifications ({count} unread)',
  },
  'notifications.unread': { one: '{count} unread', other: '{count} unread' },
  'notifications.loading': 'Loading notifications…',
  'notifications.failed': 'Notifications could not be loaded',
  'notifications.emptyTitle': 'All caught up',
  'notifications.emptyDescription': 'You have no new notifications.',
  'notifications.mailUnread': { one: '1 unread email', other: '{count} unread emails' },
  'notifications.markAllRead': 'Mark all as read',
  'notifications.kind.mail.message.received': 'New email from {from}',
  'notifications.kind.mail.inbound.deferred':
    'Your new mail is waiting: open Mail and move it to the vault. Otherwise, in a few days it will be returned to the senders.',
  'notifications.kind.calendar.invitation': '{actor} invited you to “{title}”',
  'notifications.kind.calendar.reminder.due': 'Reminder: {title}',
  'notifications.kind.notes.reminder.due': 'Reminder: {title}',
  'notifications.kind.notes.reminder.untitled': 'Note reminder',
  'notifications.kind.rooms.message': '{actor} sent you a message',
  'notifications.kind.rooms.mention': '{actor} mentioned you',
  'notifications.kind.rooms.report': 'New report in Sytue Rooms',
  'notifications.kind.rooms.invitation': '{actor} invited you to the channel “{channel}” in Rooms',
  'notifications.kind.rooms.invitation.direct': '{actor} wants to chat with you in Rooms',
  'notifications.kind.cast.report': 'New report in Sytue Cast',
  'notifications.kind.cast.live': '{actor} is live: {title}',
  'notifications.kind.cloud.deploy.ready': '{project} is deployed',
  'notifications.kind.cloud.deploy.failed': 'Deployment of {project} failed',
  'notifications.kind.drive.share.created': '{actor} shared “{name}” with you',
  'notifications.kind.docs.shared': '{actor} shared “{name}” with you',
  'notifications.kind.docs.comment': '{actor} commented on “{name}”',
  'notifications.kind.docs.call': '{actor} started a call in “{name}”',
  'notifications.kind.bases.comment': '{actor} commented on “{name}”',
  'notifications.kind.docs.mention': '{actor} mentioned you in “{name}”',
  'notifications.kind.bases.mention': '{actor} mentioned you in “{name}”',
  'notifications.kind.bases.transferred': '{actor} transferred the base “{name}” to you',
  'notifications.kind.docs.access.requested': '{actor} is asking to edit “{name}”',
  'notifications.kind.docs.signature.requested': '{actor} is asking you to sign “{name}”',
  'notifications.kind.docs.signature.completed': '{actor} signed “{name}”',
  'notifications.kind.docs.signature.declined': '{actor} declined to sign “{name}”',
  'notifications.kind.docs.signature.expired': 'The request to sign “{name}” expired',
  'notifications.kind.docs.signature.reminder': '{actor} is still waiting for you to sign “{name}”',
  'notifications.kind.docs.access.granted': '{actor} gave you edit access to “{name}”',
  'notifications.kind.erp.task.assigned': '{actor} assigned you “{title}”',
  'notifications.kind.security.signin.new': 'New sign-in to your account on {device}',
  'notifications.kind.security.password.changed': 'Your account password was changed',
  'notifications.kind.security.mfa.enabled': 'Two-step verification was turned on',
  'notifications.kind.security.mfa.disabled': 'Two-step verification was turned off',
  'notifications.kind.security.passkey.added': 'A passkey was added to your account',
  'notifications.kind.security.passkey.removed': 'A passkey was removed from your account',
  'notifications.kind.drive.quota.warning': 'Your storage is {percent}% full',
  'notifications.kind.pages.order.paid': 'New order {number} on {site}',
  'notifications.kind.pages.order.oversold': 'Order {number} on {site} was paid without stock',
  'notifications.kind.pages.payment.duplicated':
    'Duplicate payment on order {number} on {site}: the second one is being refunded',
  'notifications.kind.pages.withdrawal.requested':
    'Withdrawal requested for order {number} on {site}',
  'notifications.kind.pages.form.received': 'New form submission on {site}',
  'notifications.kind.pages.domain.active':
    '{domain} is active: publish again to make it the main address',
  'notifications.kind.pages.domain.failed':
    'The domain {domain} on {site} is not working: check its settings',
  'notifications.kind.pages.erp.failed': 'Order {number} on {site} did not reach Sytue ERP',
  'notifications.kind.pages.settings.changed': '{actor} changed a Sytue Webs setting',
  'notifications.kind.pages.export.ready': 'Your export of {site} is ready',
  'notifications.kind.pages.store.busy': 'The shop on {site} has too many orders awaiting payment',
  'notifications.kind.one.update.available': '{app} {version} is available',

  // Cuenta y preferencias
  'account.menu': 'Account',
  'account.menuFor': '{name}’s account',
  'account.organization': 'Organisation: {tenant}',
  'account.switchOrg': 'Switch organisation',
  'account.switchOrgFailed': 'Could not switch organisation',
  'account.presence': 'Presence',
  'account.presenceActive': ' (active)',
  'account.presenceFailed': 'Your presence could not be changed',
  'account.status': 'Custom status',
  'account.status.placeholder': 'What are you up to?',
  'account.status.clearAfter': 'Clear after',
  'account.status.clear': 'Clear',
  'account.status.expiry.never': 'Do not clear',
  'account.status.expiry.30m': '30 minutes',
  'account.status.expiry.1h': '1 hour',
  'account.status.expiry.today': 'Today',
  'account.status.expiry.week': 'This week',
  'account.status.until': 'Until {when}',
  'account.appearance': 'Appearance',
  'account.appearance.system': 'System',
  'account.appearance.light': 'Light',
  'account.appearance.translucent': 'Translucent',
  'account.appearance.dark': 'Dark',
  'account.color': 'Colour',
  'account.color.petroleo': 'Petrol blue',
  'account.color.cobalto': 'Cobalt blue',
  'account.color.app': 'Per app',
  // Los nombres de la paleta de colores de usuario (`@sytue/config` paleta-usuario.ts):
  // los lee el lector de pantalla en cada muestra y salen en su `title`.
  'userColor.red': 'Red',
  'userColor.clay': 'Orange',
  'userColor.brass': 'Ochre',
  'userColor.sage': 'Olive',
  'userColor.green': 'Green',
  'userColor.teal': 'Teal',
  'userColor.cyan': 'Petrol',
  'userColor.blue': 'Blue',
  'userColor.indigo': 'Indigo',
  'userColor.plum': 'Purple',
  'userColor.rose': 'Pink',
  'userColor.slate': 'Grey',
  'account.followOrg': 'Organisation',
  'account.language': 'Language',
  'account.languageRestart': 'It will apply the next time you open the app',
  'account.myAccount': 'My account (Sytue ID)',
  'account.deleteAccount': 'Delete my account',
  'account.signIn': 'Sign in',
  'account.signedOutTitle': "You're not signed in",
  'account.signedOutDescription': 'Sign in with your Sytue One account to see your data here.',
  'account.signOut': 'Sign out',
  'account.signOutFailed':
    'Could not sign out on this device. Drive may still be connected. Try again.',
  'account.signOutPending.title': 'Notes not uploaded',
  'account.signOutPending.titleMixed': 'Changes not sent',
  'account.signOutPending.body':
    'Notepads has notes on this device that have not been uploaded yet ({count}). Signing out deletes them from it.',
  'account.signOutPending.bodyMixed':
    'There are changes on this device that haven’t been sent yet ({count}): Notepads notes, queued emails or uploads. “Upload and sign out” only sends the notes, and can’t while Notes asks to go back to the server data: that has to be done in Notes first. The rest is sent when its app is opened with a connection. Discarding deletes those changes from this device; those another app keeps may stay there, encrypted, until that app uses them again.',
  'account.signOutPending.upload': 'Upload and sign out',
  'account.signOutPending.discard': 'Discard and sign out',
  'presence.online': 'Online',
  'presence.away': 'Away',
  'presence.dnd': 'Do not disturb',
  'presence.offline': 'Offline',

  // Apps de la suite (el nombre es marca y NO se traduce; la descripción sí)
  'app.one.description': 'Suite portal and launcher',
  'app.mail.description': 'Email, labels and filters',
  'app.drive.description': 'Files and collaboration',
  'app.calendar.description': 'Events, reminders and invitations',
  'app.contacts.description': 'People, groups and address books',
  'app.docs.description': 'Text documents',
  'app.notes.description': 'Notes, notebooks and ideas',
  'app.photos.description': 'Photos, albums and editing',
  'app.erp.description': 'Customers, invoices and the whole business',
  'app.chat.description': 'Team messaging',
  'app.meet.description': 'Video calls and meetings',
  'app.rooms.description': 'Channels, messages and calls',
  'app.cast.description': 'Video on demand and live streaming',
  'app.pages.description': 'Websites and online shops for your business',
  'app.bases.description': 'Collaborative relational tables',
  'app.cloud.description': 'Application platform (PaaS)',
  'app.console.description': 'Administration and organisations',
  'app.hub.description': 'Integration: search and notifications',
  'app.id.description': 'Identity, profile and security',
  'app.sheets.description': 'Spreadsheets',
  'app.slides.description': 'Presentations',
  'app.pdf.description': 'PDF: read and annotate',
  'app.disabled': 'Disabled',

  // Asistente de importacion: traerse uno sus propios datos (@sytue/shell ImportData).
  'import.title': 'Bring your data across',
  'import.collapse': 'Collapse',
  'import.expand': 'Expand',
  'import.help':
    'Copy what you already have in your old provider into Sytue. You can keep working while it runs.',
  'import.fromGoogle': 'Bring it from Google',
  'import.fromMicrosoft': 'Bring it from Microsoft 365',
  'import.running': 'Copying your data… {count} items so far.',
  'import.done': '{what}: {count} items brought across, {skipped} left out. Finished on {date}.',
  'import.someFailed': 'Some of your data could not be copied. Your administrator can see why.',
  'import.failed': 'The import could not be started. Try again in a moment.',
  'import.unavailable':
    'The connection with {source} cannot be read right now: it expired, was revoked or was never authorised. Ask your administrator to connect it again.',
  'import.needsAdmin':
    'The connection with {source} cannot copy the data of each person yet. Ask your administrator to finish setting it up.',

  // Qué pasa con los datos al conectar algo con un tercero (@sytue/ui DataFlow):
  // entra, sale o en los dos sentidos, con la política que aplica a cada lado.
  'dataflow.label': 'What happens to the data',
  'dataflow.in.title': 'Only comes into Sytue One',
  'dataflow.in.body':
    'Data comes from {partner} into Sytue One. Nothing from Sytue One goes to {partner}.',
  'dataflow.out.title': 'Goes out to {partner}',
  'dataflow.out.body':
    'Data goes from Sytue One to {partner}. Sytue One receives nothing from {partner}.',
  'dataflow.out.short': 'Leaves Sytue One',
  'dataflow.both.title': 'Both ways',
  'dataflow.both.body': 'Data moves between Sytue One and {partner} in both directions.',
  'dataflow.none.title': 'No data exchanged',
  'dataflow.none.body':
    'Only a shortcut to {partner} is added to the launcher. No data is sent or received.',
  'dataflow.incoming': 'Comes into Sytue One',
  'dataflow.outgoing': 'Goes out to {partner}',
  'dataflow.policy.ours': 'What comes in is handled under the Sytue One privacy policy.',
  'dataflow.policy.theirs': 'What goes out is subject to the privacy policy of {partner}.',
  'dataflow.policy.link': 'Privacy policy',
  'dataflow.item.identity': 'Name and email',
  'dataflow.item.people': 'Users and groups',
  'dataflow.item.directory': 'Organisation directory',
  'dataflow.item.mail': 'Email',
  'dataflow.item.files': 'Files',
  'dataflow.item.events': 'Calendar',
  'dataflow.item.contacts': 'Contacts',
  'dataflow.item.notes': 'Notes',
  'dataflow.item.messages': 'Messages',
  'dataflow.item.records': 'App data',
  'dataflow.item.documents': 'Documents',
  'dataflow.item.code': 'Code repositories',
  'dataflow.item.cloud': 'Cloud resources',
  // Franja de solo lectura (ReadOnlyBar / ui.FranjaSoloLectura).
  'readOnly.requestEdit': 'Request edit access',
  'readOnly.requestSent': 'Request sent',
  'readOnly.requestFailed': "The request couldn't be sent. Try again.",
  'readOnly.editRequest': '{name} is asking for edit access.',
  'readOnly.grant': 'Grant edit access',
  'readOnly.decline': 'Decline',
  'notifications.kind.notes.access.requested': '{actor} is asking to edit one of your notebooks',
  'notifications.kind.notes.access.granted': '{actor} gave you edit access to a notebook',
  'notifications.kind.mail.access.requested': '{actor} is asking to write from a shared mailbox',
  'notifications.kind.mail.access.granted': '{actor} lets you write from a shared mailbox',
  'readOnly.edit': 'Edit',
  'readOnly.protectedSheet':
    "This sheet is protected: its cells can't be changed until it's unprotected.",
  'readOnly.password': 'Password',
  'notifications.kind.erp.access.requested': '{actor} is asking to edit “{name}”',
  'notifications.kind.erp.approval.requested': '{actor} asks you to approve “{name}”',
  'notifications.kind.erp.access.granted': '{actor} gave you edit access to “{name}”',
  'readOnly.module': 'Read-only in “{name}”: you can see it, but not change it.',
  'notifications.kind.drive.access.requested': '{actor} is asking to edit “{name}”',
  'notifications.kind.drive.access.granted': '{actor} gave you edit access to “{name}”',
  'readOnly.sharedWithYou': '“{name}” is shared with you read-only.',
  'notifications.kind.calendar.access.requested': '{actor} is asking to edit “{name}”',
  'notifications.kind.calendar.access.granted': '{actor} gave you edit access to “{name}”',
  'sharePeople.title': 'Share “{name}”',
  'sharePeople.legend': 'Share with someone in your organisation',
  'sharePeople.email': 'Email address',
  'sharePeople.placeholder': 'name@yourcompany.com',
  'sharePeople.hint': 'They open it signed in — no link, no password.',
  'sharePeople.access': 'Access',
  'sharePeople.add': 'Share',
  'sharePeople.added': 'Shared with {email}.',
  'sharePeople.unknown': 'Nobody in your organisation uses that address.',
  'sharePeople.failed': 'It could not be shared.',
  'sharePeople.someone': 'Someone in your organisation',
  'sharePeople.done': 'Done',
  'sharePeople.read': 'Can view',
  'sharePeople.write': 'Can edit',
  'sharePeople.remove': 'Revoke',
  'sharedWithMe.title': 'Shared with me',
  'sharedWithMe.empty': 'Nobody has shared anything with you yet',
  'sharedWithMe.by': 'Shared by {name}',
  'sharedWithMe.readOnly': 'Read only',
  'sharePeople.open': 'Share with people',
  'sharePeople.heading': 'Who it is shared with',
  'sharePeople.empty': 'You have not shared it with anyone yet.',
  'sharePeople.loadFailed': 'It could not be loaded who it is shared with.',
  'sharePeople.removed': 'No longer shared with {name}.',
  'sharePeople.removeFailed': 'It could not be unshared.',
  'notifications.kind.photos.shared': '{actor} shared “{name}” with you',
  'notifications.kind.notes.shared': '{actor} shared “{name}” with you',
  'notifications.kind.notes.mention': '{actor} mentioned you in “{name}”',
  'notifications.kind.photos.album.added': '{actor} added photos to “{name}”',
  'sharedAlbum.addHint':
    'Add photos from your gallery with “{action}”. They are copied to {name}’s Drive and stay there even if you lose access.',
  'sharedAlbum.rename': 'Rename',
  'sharedAlbum.renamePrompt': 'New album title',
  'sharedAlbum.quotaFull':
    'They do not fit: the organisation’s storage is full. Ask whoever manages it to increase it.',
  'notifications.kind.photos.album.renamed': '{actor} renamed your album to “{name}”',
  // Native OS widget actions and counters.
  'widgets.calendars': 'Calendars',
  'widgets.address_books': 'Address books',
  'widgets.open': 'Open',
  'widgets.notes': 'Notes',
  'widgets.rows': 'Rows',
  'widgets.pending': 'Pending',
  'widgets.channels': 'Channels',
  'widgets.photos': 'Photos',
  'widgets.episodes': 'Episodes',
  'widgets.apps': 'Apps',
  'widgets.compose': 'Compose',
  'widgets.complete': 'Mark as done',
  'widgets.storage': 'Storage',
  'widgets.create': 'Create event',
  'widgets.newNote': 'New note',
  'widgets.newContact': 'New contact',
  'widgets.addPhotos': 'Add photos',
  'widgets.newDocument': 'New document',
  'widgets.newPresentation': 'New presentation',
  'widgets.newSpreadsheet': 'New spreadsheet',
  'widgets.openToUpdate': 'Refreshes while the app is open',
  'widgets.updatedAgo': 'Updated {time}',
  'widgets.updatedAt': 'Updated: {time}',
  'widgets.allDay': 'All day',
  'widgets.now': 'Now',
  'widgets.next': 'Next',
  'widgets.today': 'Today',
  'widgets.tomorrow': 'Tomorrow',
  'widgets.live': 'Live',
  'widgets.recent': 'Recent',
  'widgets.albums': 'Albums',
  'widgets.noUpcoming': 'No upcoming events',
  'widgets.events': 'Events today',
  'widgets.withEvents': 'Has events',
  'widgets.toSign': 'To sign',
  'widgets.sampleMeeting': 'Team meeting',
  'widgets.sampleLunch': 'Lunch',
  'widgets.noEventsToday': 'Nothing on the agenda for today.',
  'widgets.greetingMorning': 'Good morning',
  'widgets.greetingAfternoon': 'Good afternoon',
  'widgets.greetingEvening': 'Good evening',

  'linkedServices.services': 'Services',
  'linkedServices.changed': 'This item changed at your provider. Refresh before editing again.',
  'linkedServices.choose':
    'Choose what to connect. Your provider will ask for the permissions of the selected services.',
  'linkedServices.notSupported': 'This provider does not offer this service.',
  'linkedServices.keepAdmin':
    'Google Keep needs an approved Google Workspace administrator setup. Personal Gmail accounts cannot connect it.',
  'linkedServices.notGranted':
    'Access to this service was not granted. Connect the account again to choose its permissions.',
  'linkedServices.connected': 'Connected services',
  'linkedServices.exists': 'This account was already connected and is now open.',
  'linkedServices.providerData': 'Changes are saved at your provider.',
  'linkedServices.writeUnknown':
    'The provider did not confirm whether this was saved. Refresh and check before trying again.',
  'linkedServices.unavailable': 'Connection to this provider is not available for your account.',
  'localFile.confirmUpload.title': 'Open file from this device',
  'localFile.confirmUpload.body':
    'To open “{name}”, it will be uploaded to your Sytue One account.',
  'localFile.confirmUpload.remember': 'Remember my choice on this device',
  'localFile.confirmUpload.confirm': 'Upload and open',
  'action.back': 'Back',
  'action.close': 'Close',
  'action.copy': 'Copy',
  // Lo que el diario de Drive no ha subido todavía (FranjaDelDiario de @sytue/shell/vault).
  'action.hide': 'Hide',
  'vault.driveUploadsPending': 'Not uploaded to Drive yet: {names}',
  'vault.driveUploadFailed': 'Could not upload to Drive.',
  'vault.driveEarlierUploadFailed':
    'An earlier upload to Drive from this device did not finish: it can be retried from Drive.',
};
