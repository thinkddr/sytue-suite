/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Catálogo FRANCÉS de Sytue Admin. Terminología de Microsoft Entra / Google
 * Admin en francés: «Habilitation» para lo delegable, «Droits» para permisos,
 * «Locataire» para tenant. docs/CONVENTIONS.md §13.1.
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const fr: AppCatalog<typeof en> = {
  // --- Cromo: navegación y armazón ---------------------------------------
  'nav.dashboard': 'Tableau de bord',
  'nav.tenants': 'Organisations',
  'nav.users': 'Personnes',
  'nav.groups': 'Groupes',
  'nav.roles': 'Rôles',
  'nav.pim': 'Accès privilégié',
  'nav.sso': 'Authentification unique (SSO)',
  'nav.access': 'Accès conditionnel',
  'nav.devices': 'Appareils',
  'nav.apps': 'Intégrations',
  // Editor de documentos de la organizacion: era una variable de entorno de Drive.
  'nav.documentEditor': 'Éditeur de documents',
  'nav.externalSignatures': 'Signatures externes',
  'page.documentEditor': 'Éditeur de documents',
  'page.externalSignatures': 'Signatures externes',
  'externalSignatures.title': 'Demandes de signature d’autres organisations',
  'externalSignatures.description':
    'Décidez de ce qui se passe quand quelqu’un d’une autre organisation demande à une personne d’ici de signer un PDF dans CertiPDF.',
  'externalSignatures.policy': 'Qui peut demander',
  'externalSignatures.mode.abierta': 'Tout le monde',
  'externalSignatures.mode.abierta.help':
    'Les demandes de toute organisation arrivent. C’est le réglage par défaut.',
  'externalSignatures.mode.cerrada': 'Personne de l’extérieur',
  'externalSignatures.mode.cerrada.help':
    'Les demandes d’autres organisations n’arrivent pas ici et ne peuvent pas être ouvertes d’ici. Une personne qui a aussi un compte personnel peut les recevoir sur celui-ci.',
  'externalSignatures.mode.confianza': 'Organisations de confiance uniquement',
  'externalSignatures.mode.confianza.help':
    'Seules les demandes des organisations de la liste arrivent.',
  'externalSignatures.trusted': 'Organisations de confiance',
  'externalSignatures.trustedHelp':
    'Une par ligne : le nom dans leur adresse, comme « acme » dans …/docs/acme/.',
  'externalSignatures.silent': 'L’autre partie n’est pas prévenue',
  'externalSignatures.silentHelp':
    'Pour la personne qui l’a faite, une demande qui n’arrive pas semble quand même envoyée. Ainsi, personne n’apprend à quelles organisations appartient quelqu’un.',
  'externalSignatures.save': 'Enregistrer',
  'externalSignatures.saved': 'Enregistré',
  'externalSignatures.saveFailed': 'Impossible d’enregistrer. Réessayez.',
  'externalSignatures.badOrg': '« {org} » n’est pas un nom d’organisation.',
  'externalSignatures.loadFailed': 'Chargement impossible',
  'externalSignatures.loadFailedHelp': 'Sytue Docs ne répond pas. Réessayez dans un instant.',
  'roomsExternal.title': 'Conversations avec d’autres organisations',
  'roomsExternal.description':
    'Décidez avec qui, dans d’autres organisations, on peut parler dans Rooms : messages directs, groupes, canaux et leurs appels, et réunions d’un événement.',
  'roomsExternal.mode.abierta.help':
    'Avec n’importe quelle organisation. C’est le réglage par défaut.',
  'roomsExternal.mode.cerrada.help':
    'Personne ici n’ouvre de conversation avec l’extérieur, personne de l’extérieur n’entre dans celles d’ici et celles d’autres organisations ne s’ouvrent pas d’ici.',
  'roomsExternal.mode.confianza.help':
    'Seulement avec les organisations de la liste, et seulement si elles admettent aussi celle-ci.',
  'roomsExternal.trustedHelp':
    'Une par ligne : le nom dans son adresse, comme « acme » dans …/rooms/acme/.',
  'roomsExternal.loadFailedHelp': 'Sytue Rooms ne répond pas. Réessayez dans un instant.',
  'editor.title': 'Éditeur de documents',
  'editor.description':
    'Choisissez avec quel éditeur s’ouvrent les documents Office de votre organisation.',
  'editor.current': 'Éditeur actuel',
  'editor.none': 'Aucun éditeur externe connecté',
  'editor.noneHelp':
    'Les documents Sytue s’éditent déjà dans Sytue. N’en connectez un que si votre organisation dispose déjà d’un éditeur — Collabora, ONLYOFFICE — et souhaite continuer à l’utiliser pour les fichiers Word, Excel et PowerPoint.',
  'editor.connect': 'Connecter un éditeur',
  'editor.change': 'Changer',
  'editor.disconnect': 'Déconnecter',
  'editor.disconnectConfirm': 'Déconnecter l’éditeur ? Ces fichiers cesseront de s’y ouvrir.',
  'editor.disconnected': 'Éditeur déconnecté',
  'editor.disconnectFailed': 'La déconnexion a échoué.',
  'editor.unnamed': 'Éditeur externe',
  'editor.responding': 'Répond',
  'editor.notResponding': 'Ne répond pas',
  'editor.paused': 'En pause',
  'editor.notRespondingTitle': 'L’éditeur ne répond pas pour l’instant',
  'editor.notRespondingUnknown': 'Aucun détail supplémentaire.',
  'editor.opens': 'Ouvre : {list}',
  'editor.opensNothing': 'Il n’a déclaré aucun type de fichier.',
  'editor.wizard.description': 'Trois étapes. Rien ne change avant la dernière.',
  'editor.step1': 'Lequel',
  'editor.step1.heading': 'Quel éditeur avez-vous ?',
  'editor.step1.description': 'Choisissez le vôtre, nous composons le reste de l’adresse.',
  'editor.kind.collabora': 'Collabora Online',
  'editor.kind.collabora.desc': 'Le plus courant en auto-hébergement. Basé sur LibreOffice.',
  'editor.kind.onlyoffice': 'ONLYOFFICE',
  'editor.kind.onlyoffice.desc': 'Le plus proche de Microsoft Office visuellement.',
  'editor.kind.manual': 'Un autre',
  'editor.kind.manual.desc': 'Tout éditeur qui parle WOPI. Vous donnez l’adresse complète.',
  'editor.step2': 'Où',
  'editor.step2.heading': 'Où se trouve-t-il ?',
  'editor.step2.description': 'L’adresse par laquelle vous y accédez, rien d’autre.',
  'editor.hostLabel': 'Adresse de votre éditeur',
  'editor.urlLabel': 'Adresse de son catalogue (discovery)',
  'editor.hostHint':
    'Juste l’adresse, comme https://office.votreentreprise.com — nous ajoutons le reste.',
  'editor.urlHint': 'L’adresse complète de son document discovery.',
  'editor.willUse': 'Nous interrogerons : {url}',
  'editor.check': 'Vérifier',
  'editor.checkFailed': 'Impossible de le joindre.',
  'editor.checkFailedTitle': 'Cet éditeur n’a pas répondu',
  'editor.step3': 'Confirmer',
  'editor.step3.heading': 'Il a répondu. Voici ce qui sera enregistré.',
  'editor.step3.description': 'Rien n’a encore été enregistré.',
  'editor.step3.headingFailed': 'Il n’a pas répondu',
  'editor.step3.descriptionFailed':
    'Revenez en arrière et vérifiez l’adresse. Rien n’a été enregistré.',
  'editor.summary.kind': 'Éditeur',
  'editor.summary.url': 'Adresse',
  'editor.summary.opens': 'Ouvre',
  'editor.save': 'Le connecter',
  'editor.connected': 'Éditeur connecté',
  'editor.hostDisabled':
    'Cette installation ne peut pas ouvrir de fichiers dans un éditeur externe',
  'editor.hostDisabledHelp':
    'Sytue Drive n’a pas de clé WOPI : il ne peut donc pas générer les jetons dont un éditeur a besoin pour ouvrir un fichier. Votre éditeur est enregistré, mais personne ne verra « ouvrir dans l’éditeur » tant que la personne qui administre cette installation n’aura pas défini cette clé.',
  'editor.saveFailed': 'L’enregistrement a échoué.',
  'nav.migrations': 'Importer du contenu',
  // Administración de los canales de Rooms de la organización.
  'nav.rooms': 'Canaux Rooms',
  'rooms.channels.title': 'Canaux',
  'rooms.channels.subtitle':
    'Tous les canaux de l’organisation, y compris les privés. Les messages directs ne sont jamais listés.',
  'rooms.filter.placeholder': 'Filtrer par canal ou équipe',
  'rooms.showArchived': 'Afficher les archivés',
  'rooms.col.channel': 'Canal',
  'rooms.col.kind': 'Type',
  'rooms.col.members': 'Personnes',
  'rooms.col.lastActivity': 'Dernière activité',
  'rooms.col.state': 'État',
  'rooms.kind.public': 'Public',
  'rooms.kind.private': 'Privé',
  'rooms.state.active': 'Actif',
  'rooms.state.archived': 'Archivé',
  'rooms.action.archive': 'Archiver',
  'rooms.action.restore': 'Restaurer',
  'rooms.stat.channels': 'Canaux',
  'rooms.stat.private': 'Privés',
  'rooms.stat.archived': 'Archivés',
  'rooms.stat.teams': 'Équipes',
  'rooms.empty': 'Aucun canal ne correspond',
  'rooms.emptyBody':
    'Changez le filtre, ou activez « Afficher les archivés » si vous cherchez un canal mis de côté.',
  'rooms.toast.archived': 'Canal archivé',
  'rooms.toast.restored': 'Canal restauré',
  'rooms.toast.failed': 'La modification n’a pas pu être appliquée',
  'rooms.error.forbidden': 'Vous ne pouvez pas administrer Rooms',
  'rooms.error.forbiddenBody':
    'Cet écran est réservé aux comptes qui ont la propriété ou l’administration de l’organisation.',
  'rooms.error.unavailable': 'Rooms ne répond pas',
  'rooms.error.unavailableBody':
    'Les canaux n’ont pas pu être lus. Le service redémarre peut-être ; réessayez dans un instant.',
  'nav.erp': 'Autorisations ERP',
  'erp.people.title': 'Personnes',
  'erp.people.subtitle': 'Toute l’organisation, qu’elle ait déjà ouvert l’ERP ou non.',
  'erp.filter': 'Filtrer par nom ou e-mail',
  'erp.admin': 'Administre tout',
  'erp.adminBody':
    'Les comptes qui ont la propriété ou l’administration de l’organisation administrent tous les modules de l’ERP. Pour les limiter, changez leur rôle dans Personnes.',
  'erp.pick': 'Choisissez une personne',
  'erp.levels.help':
    'Aucun accès : ne voit pas le module · Lecture : le voit sans rien modifier · Utilisation : crée et modifie · Administration : tout, y compris annuler des écritures.',
  'erp.modules.title': 'Accès par module',
  'erp.modules.subtitle':
    'Ce que cette personne peut voir et faire dans chaque module. Un niveau égal à celui par défaut n’est pas enregistré : si le défaut change, il s’applique partout où rien n’a été réglé à la main.',
  'erp.col.module': 'Module',
  'erp.col.level': 'Niveau',
  'erp.default': 'par défaut',
  'erp.level.ninguno': 'Aucun accès',
  'erp.level.lectura': 'Lecture',
  'erp.level.usuario': 'Utilisation',
  'erp.level.administrador': 'Administration',
  'erp.obligationsNote':
    'Toute personne ayant accès aux Obligations reçoit un e-mail 10 jours avant chaque date.',
  'erp.toast.saved': 'Autorisations enregistrées',
  'erp.toast.failed': 'Les autorisations n’ont pas pu être enregistrées',
  'erp.error.forbidden': 'Vous ne pouvez pas gérer les autorisations de l’ERP',
  'erp.error.forbiddenBody':
    'Cet écran est réservé aux comptes qui ont la propriété ou l’administration de l’organisation.',
  'erp.error.unavailable': 'Sytue ERP ne répond pas',
  'erp.error.unavailableBody':
    'Les autorisations n’ont pas pu être lues. Le service redémarre peut-être ; réessayez dans un instant.',
  'nav.governance': 'Gouvernance',
  'nav.compliance': 'Conformité',
  'nav.privacy': 'Demandes RGPD',
  'nav.sensitivityLabels': 'Étiquettes de confidentialité',
  'nav.audit': 'Audit',
  'nav.account': 'Mon compte',
  // --- Paleta de órdenes (⌘K) ---
  'palette.group.sections': 'Sections',
  'palette.group.actions': 'Actions',
  'palette.group.people': 'Personnes',
  'palette.action.invitar': 'Inviter une personne',
  'palette.action.invitar.keywords': 'nouvel utilisateur ajouter membre compte',
  'palette.action.crear-grupo': 'Créer un groupe',
  'palette.action.crear-grupo.keywords': 'nouvelle équipe liste de diffusion',
  'palette.action.conectar-app': 'Connecter une application',
  'palette.action.conectar-app.keywords': 'intégration oauth saml',
  'palette.action.conectar-sso': 'Connecter le SSO',
  'palette.action.conectar-sso.keywords':
    "authentification unique fournisseur d'identité idp saml oidc",
  'palette.trigger': 'Rechercher',
  'shell.brand': 'Sytue Admin',
  'org.active': 'Organisation active',
  'org.switch': "Changer d'organisation",
  'org.none': 'Aucune organisation',
  'org.switchFailed': 'Le changement a échoué. Réessayez.',
  'org.roomsUnconfirmed':
    'Rooms n’a pas confirmé que les membres de cette organisation ont perdu l’accès à Rooms, donc rien n’a été modifié. Réessayez quand Rooms répondra.',
  'scim.title': 'Provisionnement automatique (SCIM)',
  'scim.on': 'Actif',
  'scim.off': 'Non configuré',
  'scim.unknown': 'Inconnu',
  'scim.onHint':
    'Votre fournisseur d’identité crée, met à jour et DÉSACTIVE les comptes dans Sytue automatiquement.',
  'scim.offHint':
    'Les comptes sont gérés à la main : les départs restent actifs tant que personne ne les retire ici.',
  'scim.unknownHint':
    'Sytue ID n’a pas répondu : l’état du provisionnement est inconnu. Rechargez dans un instant.',
  'scim.provisioned': 'Personnes provisionnées',
  'scim.lastEvent': 'Dernière modification du fournisseur',
  'scim.lastEventNever': 'Jamais',
  'scim.endpoint': 'Point de terminaison SCIM',
  'platform.org.protected': 'Organisation de la plateforme — protégée',
  'scim.copy': 'Copier',
  'scim.copied': 'Copié',
  'scim.step1': 'Collez cette adresse dans votre fournisseur d’identité',
  'scim.step2': 'Générez le jeton et copiez-le',
  'scim.step3': 'Activez le provisionnement chez votre fournisseur',
  'scim.step3Hint':
    'Dans Microsoft Entra ID : Applications d’entreprise → votre application → Provisionnement → Automatique, collez l’URL de locataire et le jeton secret, puis Tester la connexion. Dans Okta : Applications → votre application → Provisioning → Configure API Integration. Rien d’autre n’est requis côté Sytue.',
  'scim.token': 'Jeton secret',
  'scim.tokenOnce':
    'Copiez-le maintenant : il n’est affiché qu’une fois et ne peut pas être récupéré. En cas de perte, générez-en un autre et révoquez celui-ci.',
  'scim.tokenLabel': 'Nom (facultatif)',
  'scim.tokenLabelHint': 'Pour le distinguer plus tard, p. ex. « Entra ID ».',
  'scim.generate': 'Générer le jeton',
  'scim.tokenFailed': 'Le jeton n’a pas pu être généré',
  'scim.tokensLive': 'Jetons actifs',
  'scim.tokenNoLabel': 'Jeton sans nom',
  'scim.tokenUsed': 'dernière utilisation {when}',
  'scim.tokenNeverUsed': 'jamais utilisé',
  'scim.revoke': 'Révoquer',
  'scim.tokenRevoked': 'Jeton révoqué',
  'scim.tokenRevokeFailed': 'Le jeton n’a pas pu être révoqué',
  'platform.admins.add': 'Accorder la portée globale',
  'platform.admins.email': 'E-mail de la personne',
  'platform.admins.reason': 'Motif',
  'platform.admins.reasonHint': 'Pourquoi cette personne doit administrer toute la plateforme.',
  'platform.admins.grant': 'Accorder',
  'platform.admins.granted': 'Portée globale accordée',
  'platform.approval.pending': 'En attente de l’approbation d’un autre compte d’administration',
  'platform.action.cancel': 'Annuler',
  'conn.error.catalog':
    'Le catalogue de connecteurs n’a pas pu être chargé : aucun fournisseur ne peut être ajouté.',
  'shell.sectionAdmin': 'Administration',
  'shell.sectionAccount': 'Compte',
  'shell.metaDescription':
    'Sytue Admin — administration des organisations, des personnes et des groupes.',

  // --- Títulos de página --------------------------------------------------
  'page.dashboard': 'Tableau de bord',
  'page.tenants': 'Organisations',
  'page.users': 'Personnes',
  'page.groups': 'Groupes',
  'page.roles': 'Rôles',
  'page.pim': 'Accès privilégié',
  'page.sso': 'Authentification unique',
  'page.access': 'Accès conditionnel',
  'page.devices': 'Appareils',
  'page.apps': 'Intégrations',
  'page.migrations': 'Importer du contenu',
  'page.governance': 'Gouvernance',
  'page.compliance': 'Conformité',
  'page.sensitivityLabels': 'Étiquettes de confidentialité',
  'page.audit': 'Audit',
  'page.account': 'Mon compte',
  'page.tenantNotFound': 'Organisation introuvable.',

  // --- Acciones y textos compartidos --------------------------------------
  'common.save': 'Enregistrer',
  'common.cancel': 'Annuler',
  'common.create': 'Créer',
  'common.delete': 'Supprimer',
  'common.edit': 'Modifier',
  'common.close': 'Fermer',
  'common.retry': 'Réessayer',
  'common.next': 'Suivant',
  'common.search': 'Rechercher',
  'common.loading': 'Chargement…',
  'common.loadMore': 'Charger plus',
  'common.copy': 'Copier',
  'common.copied': 'Copié',
  'common.enabled': 'Activé',
  'common.disabled': 'Désactivé',
  'common.yes': 'Oui',
  'common.no': 'Non',
  'common.all': 'Tous',
  'common.optional': 'facultatif',
  'common.saveFailed': "Impossible d'enregistrer",
  'common.tryAgain': 'Réessayez dans quelques secondes.',
  // --- Etiquetas de dominio (roles, aprovisionamiento) --------------------
  'role.owner': 'Propriétaire',
  'role.admin': 'Administrateur',
  'role.member': 'Membre',
  'role.billing': 'Facturation',
  'provision.synced': 'synchronisé',
  'provision.pending': 'en attente',
  'provision.error': 'erreur',

  // --- Panel --------------------------------------------------------------
  'dashboard.subtitle': 'État du domaine {realm} et provisionnement de la suite.',
  'dashboard.metric.tenants': 'Organisations',
  'dashboard.metric.tenantsHint': 'locataires actifs',
  'dashboard.metric.users': 'Personnes au total',
  'dashboard.metric.usersHint': 'dans Sytue ID',
  'dashboard.metric.mfa': 'MFA activée',
  'dashboard.metric.mfaHint': 'obligatoire pour admin/propriétaire',
  // Qué hay que mirar hoy (portada accionable).
  'dashboard.todo.title': 'À regarder aujourd’hui',
  'dashboard.todo.review': 'Examiner',
  'dashboard.todo.reinvite': 'Réinviter',
  'dashboard.todo.withoutMfa': {
    one: '{count} personne n’a pas de second facteur',
    other: '{count} personnes n’ont pas de second facteur',
  },
  'dashboard.todo.invitationsExpired': {
    one: '{count} invitation a expiré sans être acceptée',
    other: '{count} invitations ont expiré sans être acceptées',
  },
  'dashboard.todo.unverified': {
    one: '{count} adresse e-mail n’est toujours pas vérifiée',
    other: '{count} adresses e-mail ne sont toujours pas vérifiées',
  },
  'dashboard.todo.suspended': {
    one: '{count} compte suspendu reste ouvert',
    other: '{count} comptes suspendus restent ouverts',
  },
  // Guía de primeros pasos de la organización.
  'dashboard.setup.title': 'Configurez votre organisation',
  'dashboard.setup.progress': '{done} sur {total} terminés',
  'dashboard.setup.open': 'Ouvrir',
  'dashboard.setup.step.domain': 'Connectez votre propre domaine',
  'dashboard.setup.hint.domain': "Prouvez qu'il vous appartient avec un enregistrement DNS TXT.",
  'dashboard.setup.step.mail': 'Envoyez des e-mails depuis votre domaine',
  'dashboard.setup.hint.mail':
    'Faites de votre domaine vérifié le domaine principal des nouvelles adresses.',
  'dashboard.setup.step.invite': 'Invitez votre équipe',
  'dashboard.setup.hint.invite': "Ajoutez les personnes qui travailleront dans l'organisation.",
  'dashboard.setup.step.mfa': 'Activez la validation en deux étapes',
  'dashboard.setup.hint.mfa': 'Chacun devrait avoir un second facteur.',
  'dashboard.setup.step.sso': 'Authentification unique',
  'dashboard.setup.hint.sso':
    "Facultatif : connectez-vous avec le fournisseur d'identité de votre entreprise.",
  'dashboard.setup.step.apps': 'Connectez des applications',
  'dashboard.setup.hint.apps':
    'Facultatif : enregistrez les applications qui se connectent avec Sytue ID.',
  'dashboard.setup.status.done': 'Terminé',
  'dashboard.setup.status.pending': 'À faire',
  'dashboard.setup.status.optional': 'Facultatif',
  'dashboard.setup.status.unknown': 'Aucune donnée',

  // Destino SIEM de la auditoría (mig 0035, sin pantalla hasta ahora).
  'sink.title': 'Envoyer ce journal d’audit à votre SIEM',
  'sink.intro':
    'Les événements partent par lots, dans l’ordre et signés, depuis là où s’est arrêtée la dernière livraison. Si votre SIEM tombe, rien n’est perdu : le lot est réessayé.',
  'sink.url': 'Destination (HTTPS)',
  'sink.authHeader': 'En-tête d’autorisation',
  'sink.signingSecret': 'Secret de signature',
  'sink.signingHint':
    'Utilisé dans l’en-tête X-Sytue-Signature (HMAC-SHA256), pour vérifier que le lot vient bien de Sytue.',
  'sink.keepSecret': 'Enregistré — laissez vide pour le conserver',
  'sink.enabled': 'Envoi activé',
  'sink.remove': 'Retirer la destination',
  'sink.state.on': 'Envoi en cours',
  'sink.state.off': 'En pause',
  'sink.state.failing': 'En échec',
  'sink.lastSent': 'Dernière livraison : {when}',
  'sink.toast.saved': 'Destination enregistrée.',
  'sink.toast.removed': 'Destination retirée.',
  'sink.toast.failed': 'Impossible d’enregistrer.',

  'dashboard.tenants.title': 'Organisations',
  'dashboard.tenants.viewAll': 'Tout afficher',
  'dashboard.tenants.emptyTitle': 'Aucune organisation',
  'dashboard.tenants.emptyDescription':
    'Créez la première organisation pour provisionner la suite.',
  'dashboard.tenants.newTenant': 'Nouvelle organisation',
  'dashboard.tenants.userCount': { one: '{count} personne', other: '{count} personnes' },
  'dashboard.activity.title': 'Activité récente',
  'dashboard.activity.viewAudit': "Voir l'audit",
  'dashboard.activity.emptyTitle': 'Aucune activité pour le moment',
  'dashboard.activity.emptyDescription':
    "Les événements d'identité et de provisionnement apparaîtront ici.",
  'dashboard.activity.ok': ' — réussi',
  'dashboard.activity.failed': ' — échoué',

  // --- Verificación de correo --------------------------------------------
  'verifyEmail.region': "Vérification de l'adresse e-mail",
  'verifyEmail.sent':
    'Nous avons envoyé un lien de vérification à {email}. Consultez votre boîte de réception.',
  'verifyEmail.pending':
    "Votre adresse {email} n'est pas vérifiée. Vérifiez-la pour sécuriser votre compte.",
  'verifyEmail.sentAnnouncement': 'Lien de vérification envoyé.',
  'verifyEmail.errorAnnouncement': "Le lien de vérification n'a pas pu être envoyé.",
  'verifyEmail.resend': 'Renvoyer la vérification',
  'verifyEmail.errorHint': 'Envoi impossible. Réessayez dans quelques secondes.',

  // --- Mi perfil ----------------------------------------------------------
  'profile.title': 'Profil',
  'profile.displayName': "Nom d'affichage",
  'profile.nameEmpty': 'Le nom ne peut pas être vide.',
  'profile.email': 'Adresse e-mail',
  'profile.emailHint': "L'adresse e-mail se modifie via un flux de vérification distinct.",
  'profile.saved': 'Profil mis à jour',
  'profile.invalidName': "Le nom n'est pas valide.",

  // --- Política de contraseñas -------------------------------------------
  'passwordPolicy.title': 'Stratégie de mots de passe',
  'passwordPolicy.description':
    "Exigences minimales appliquées par Sytue ID à chaque définition ou modification d'un mot de passe de l'organisation.",
  'passwordPolicy.offline':
    'Aucune connexion à Sytue ID : les valeurs par défaut sont affichées et les modifications ne peuvent pas être enregistrées.',
  'passwordPolicy.minLength': 'Longueur minimale',
  'passwordPolicy.range': {
    one: 'Doit être comprise entre {min} et {count} caractère.',
    other: 'Doit être comprise entre {min} et {count} caractères.',
  },
  'passwordPolicy.complexity': 'Exiger la complexité',
  'passwordPolicy.complexityHint': 'Exige au moins une lettre et un chiffre.',
  'passwordPolicy.save': 'Enregistrer la stratégie',
  'passwordPolicy.saved': 'Stratégie enregistrée',
  'passwordPolicy.savedHint':
    'Elle s’appliquera dès la prochaine définition ou modification de mot de passe.',
  'passwordPolicy.saveFailed': "Impossible d'enregistrer la stratégie",
  'passwordPolicy.forbidden':
    "Vous n'avez pas l'autorisation de modifier la stratégie de l'organisation.",

  // --- Domaine de messagerie de l’organisation ----------------------------
  'orgColor.title': "Couleur de l'organisation",
  'orgColor.description':
    "La couleur de la suite : barres, boutons et liens dans toutes les applications. Chaque personne peut choisir la sienne dans le menu du compte ; celle-ci est celle que voit qui n'a pas choisi.",
  'orgColor.error': "La couleur n'a pas pu être enregistrée. Réessayez.",
  'orgForma.title': "Forme de l'organisation",
  'orgForma.description':
    "La forme de la suite : « Cadre », où la barre et le menu forment un cadre de couleur autour du contenu, ou « Rail », où seul le menu latéral porte la couleur. Chacun peut choisir la sienne dans son menu de compte ; celle-ci est celle que voient ceux qui n'ont pas choisi.",
  'orgForma.error': "La forme n'a pas pu être enregistrée. Réessayez.",
  'logo.title': "Logo de l'organisation",
  'logo.description':
    "Remplace la marque Sytue dans la barre supérieure de toutes les applications. Sans logo propre, la nôtre s'affiche avec une couleur propre à votre organisation.",
  'logo.previewDark': 'Thème sombre',
  'logo.previewLight': 'Thème clair',
  'logo.previewApp': 'Sytue Drive',
  'logo.choose': 'Choisir une image…',
  'logo.save': 'Enregistrer le logo',
  'logo.reset': 'Revenir à la marque Sytue',
  'logo.formats':
    "PNG, JPEG ou GIF, jusqu'à 1 Mo. Si votre logo est en SVG, exportez-le en PNG sur fond transparent.",
  'logo.trimmed': 'Marge vide supprimée',
  'logo.trimmedHint':
    "L'image comportait du vide autour ; elle a été rognée pour que le logo apparaisse le plus grand possible. Vérifiez ci-dessus que la composition correspond à ce que vous attendez.",
  'logo.opaqueBox': 'Le logo apporte son propre fond',
  'logo.opaqueBoxHint':
    "L'image n'est pas transparente : elle apparaîtra comme un bloc sur la barre. Si ce n'est pas le résultat voulu, exportez le logo en PNG sur fond transparent.",
  'logo.trimCapped': 'Seule une partie de la marge a été rognée',
  'logo.trimCappedHint':
    "L'image comportait beaucoup d'espace vide autour. Elle a été rognée jusqu'à la limite que le système s'autorise, pour ne pas risquer d'entamer le logo. Si vous le voulez plus grand, rognez vous-même la marge et téléversez-le à nouveau.",
  'logo.error.svg':
    "Ce SVG n'a pas pu être lu. Ouvrez-le dans votre outil de conception et exportez-le en PNG sur fond transparent.",
  'logo.error.title': "Cette image n'a pas pu être utilisée",
  'logo.error.generic': "L'image n'a pas pu être traitée. Réessayez.",
  'logo.error.delete': "Le logo n'a pas pu être retiré. Réessayez.",
  'orgDomain.title': 'Domaine de messagerie',
  'orgDomain.description':
    'Où vit le courrier de votre organisation. Chacun dispose toujours d’une adresse sur le sous-domaine Sytue ; connecter le vôtre est facultatif.',
  'orgDomain.offline':
    'Pas de connexion à Sytue ID : le domaine ne peut être ni lu ni modifié pour l’instant.',
  'orgDomain.base': 'Sous-domaine Sytue',
  'orgDomain.baseHint':
    'Toujours disponible et impossible à supprimer. Chacun dans l’organisation y a une adresse, et c’est celle qu’utilise le reste de la suite pour délivrer le courrier interne.',
  'orgDomain.own': 'Votre propre domaine',
  'orgDomain.connect': 'Connecter',
  'orgDomain.connectHint':
    'Écrivez-le comme acme.com, sans «https://» ni «@». Nous vous donnons l’enregistrement DNS exact pour prouver qu’il est à vous.',
  'orgDomain.badgeOwn': 'Domaine propre',
  'orgDomain.recordHint':
    'Ajoutez cet enregistrement TXT là où votre domaine est enregistré. Cherchez la section «DNS» ou «Enregistrements» : la procédure est la même partout.',
  'orgDomain.recordType': 'Type',
  'orgDomain.recordName': 'Nom',
  'orgDomain.recordValue': 'Valeur',
  'orgDomain.check': 'Enregistrer et vérifier',
  'orgDomain.recheck': 'Vérifier à nouveau',
  'orgDomain.verified': 'Domaine vérifié',
  'orgDomain.verifiedHint': 'Nous avons trouvé l’enregistrement : {host} est bien à vous.',
  'orgDomain.movedHint':
    'Les nouvelles adresses utilisent désormais votre domaine, et les personnes déjà présentes conservent leur ancienne adresse comme alias.',
  'orgDomain.pending': 'Pas encore visible',
  'orgDomain.pendingHint':
    'Si vous venez de le créer, c’est normal : les changements DNS prennent de quelques minutes à quelques heures. Vérifiez à nouveau quand vous voulez.',
  'orgDomain.mismatch': 'Un autre enregistrement est publié',
  'orgDomain.mismatchHint':
    'Sur {name} nous avons trouvé «{found}». Vérifiez que vous avez copié la valeur entière et qu’il n’en reste pas une ancienne.',
  'orgDomain.unreachable': 'Nous n’avons pas pu interroger le DNS',
  'orgDomain.unreachableHint':
    'Ce n’est pas votre enregistrement : le serveur de noms n’a pas répondu. Réessayez dans un instant.',
  'orgDomain.disconnect': 'Déconnecter',
  'orgDomain.disconnected': 'Domaine déconnecté',
  'orgDomain.disconnectedHint':
    'Les nouvelles adresses reviennent au sous-domaine Sytue. Les boîtes existantes continuent de fonctionner.',
  'orgDomain.primary': 'Principal',
  'orgDomain.badgePending': 'En attente',
  'orgDomain.addAnother': 'Ajouter un autre domaine',
  'orgDomain.addedHint':
    'Il reçoit déjà les messages et permet d’envoyer. Les nouvelles adresses continuent d’être créées sur votre domaine principal.',
  'orgDomain.makePrimary': 'Définir comme principal',
  'orgDomain.makePrimaryConfirm':
    'Les nouvelles adresses seront créées sur {host}, et toute l’organisation y déménage. Chacun conserve son adresse actuelle comme alias : rien ne cesse d’arriver. Continuer ?',
  'orgDomain.primaryChanged': 'Domaine principal modifié',
  'orgDomain.disconnectConfirm':
    'Sytue cessera d’assurer le courrier de {host}. Les adresses qui existent déjà continuent de fonctionner. Continuer ?',
  'orgDomain.saveFailed': 'Impossible d’enregistrer le domaine',

  // --- Usuarios -----------------------------------------------------------
  'users.subtitle': 'Annuaire Sytue ID. Chaque compte donne accès à toute la suite.',
  'users.offline':
    'Pas de connexion à Sytue ID : des données d’exemple sont affichées. Les modifications ne seront pas enregistrées.',
  'users.searchPlaceholder': 'Rechercher une personne ou une adresse',
  'users.attrs.title': 'Attributs de l’annuaire',
  'users.attrs.hint':
    'Les groupes dynamiques déterminent l’appartenance à partir de ces trois attributs. L’enregistrement réévalue aussitôt ses groupes.',
  'users.attrs.saved': 'Attributs enregistrés',
  'users.attrs.savedHint': 'Les groupes dynamiques de {email} ont été réévalués.',
  'users.searchLabel': 'Rechercher une personne',
  'users.filterTenant': 'Filtrer par organisation',
  'users.allTenants': 'Toutes les organisations',
  'users.filterState': 'Filtrer par statut',
  'users.state.all': 'Tout le monde',
  'users.state.withoutMfa': 'Sans second facteur',
  'users.state.suspended': 'Suspendus',
  'users.state.unverifiedEmail': 'E-mail non vérifié',
  'users.invite': 'Inviter une personne',
  'users.listLabel': 'Comptes Sytue ID',
  'users.openRecord': 'Ouvrir la fiche de {name}',
  'users.mfaOn': 'activée',
  'users.mfaOff': 'sans MFA',
  'users.statusActive': 'actif',
  'users.statusDisabled': 'désactivé',
  'users.modalFallbackTitle': 'Personne',
  'users.col.user': 'Personne',
  'users.col.roles': 'Rôles',
  'users.col.tenant': 'Organisation',
  'users.col.provisioning': 'Provisionnement',
  'users.col.status': 'État',
  'users.empty.title': 'Personne ne correspond',
  'users.empty.description': "Vérifiez le texte recherché ou le filtre d'organisation.",
  'users.empty.clearFilters': 'Effacer les filtres',

  // Acciones sobre varias personas a la vez.
  'users.bulk.select': 'Sélectionner {name}',
  'users.bulk.selected': { one: '{count} sélectionnée', other: '{count} sélectionnées' },
  'users.bulk.suspend': 'Suspendre',
  'users.bulk.reactivate': 'Réactiver',
  'users.bulk.revokeSessions': 'Fermer les sessions',
  'users.bulk.setRole': 'Changer le rôle…',
  'users.bulk.clear': 'Effacer la sélection',
  'users.bulk.done': {
    one: 'Appliqué à {count} personne',
    other: 'Appliqué à {count} personnes',
  },
  'users.bulk.partial': {
    one: '{count} est restée de côté (vous ne pouvez pas, ou elle n’est plus là).',
    other: '{count} sont restées de côté (vous ne pouvez pas, ou elles ne sont plus là).',
  },
  'users.bulk.failed': 'L’action groupée n’a pas pu être appliquée',

  // Impacto real antes de confirmar (sesiones, grupos, último propietario).
  'users.suspend.question': 'Couper l’accès de {email} ?',
  'users.suspend.action': 'Suspendre l’accès',
  'users.impact.sessions': {
    one: '{count} session ouverte sera fermée',
    other: '{count} sessions ouvertes seront fermées',
  },
  'users.impact.groups': {
    one: 'Fait partie de {count} groupe',
    other: 'Fait partie de {count} groupes',
  },
  'users.impact.lastOwner':
    'C’est la seule personne propriétaire : sans elle, personne ne peut administrer cette organisation.',
  'users.empty.noMatch': 'Personne dans cette organisation ne correspond à votre saisie.',
  'users.empty.filter.withoutMfa': 'Toutes les personnes actives ont un second facteur.',
  'users.empty.filter.suspended': 'Aucun compte n’est suspendu.',
  'users.empty.filter.unverifiedEmail':
    'Toutes les personnes actives ont vérifié leur adresse e-mail.',
  'users.toast.searchFailed': 'La recherche n’a pas pu être effectuée',
  'users.detail.lastLogin': 'Dernière connexion',
  'users.detail.created': 'Créé le',
  'users.detail.emailVerified': 'Adresse vérifiée',
  'users.detail.provisioning': 'Provisionnement (SCIM)',
  'users.roleInOrg': "Rôle dans l'organisation",
  'users.accessEnabled': 'Accès activé',
  'users.action.forceLogout': 'Fermer les sessions',
  'users.action.resetPassword': 'Réinitialiser le mot de passe',
  'users.action.sendResetLink': 'Envoyer un lien de réinitialisation',
  'users.action.resetMfa': 'Réinitialiser la MFA',
  'users.resetMfa.warning':
    "Le secret TOTP et les clés de sécurité de {email} seront supprimés. Son compte restera sans second facteur jusqu'à ce qu'elle reconfigure la MFA. Cette action est destructive.",
  'users.resetPw.intro':
    'Définissez un mot de passe temporaire et fermez les sessions de {email}. Communiquez-le par un canal sécurisé.',
  'users.resetPw.new': 'Nouveau mot de passe',
  'users.resetPw.repeat': 'Répétez le mot de passe',
  'users.resetPw.tooShort': {
    one: 'Le mot de passe doit comporter au moins {count} caractère.',
    other: 'Le mot de passe doit comporter au moins {count} caractères.',
  },
  'users.resetPw.mismatch': 'Les mots de passe ne correspondent pas.',
  'users.remove.confirmQuestion':
    "Retirer {email} de l'organisation ? Ses sessions seront fermées et son accès supprimé ; le compte n'est pas supprimé.",
  'users.remove.action': "Retirer de l'organisation",
  'users.inviteIntro':
    "Nous enverrons à cette adresse un lien pour créer son compte et rejoindre l'organisation.",
  'users.inviteEmail': 'Adresse e-mail',
  'users.inviteEmailPlaceholder': 'personne@entreprise.com',
  // Alta directa con contraseña: la salida cuando el correo no llega.
  'users.invitePassword': 'Mot de passe initial (facultatif)',
  'users.invitePasswordPlaceholder': 'Laissez vide pour envoyer une invitation',
  'users.invitePasswordHint':
    'Avec un mot de passe, le compte est créé aussitôt et aucun e-mail n’est envoyé — utile quand la messagerie est en panne. Vide, la personne le choisit depuis le lien d’invitation, ce qui est plus sûr : le mot de passe ne circule pas.',
  'users.toast.created': 'Compte créé',
  'users.toast.createdHint':
    '{email} peut se connecter dès maintenant avec le mot de passe que vous avez défini. Aucun e-mail n’a été envoyé : vous devrez le lui transmettre.',

  'users.inviteRoleLabel': 'Rôle',
  'users.inviteMailbox': 'Adresse de la boîte',
  'users.inviteMailboxPlaceholder': 'prenom.nom',
  'users.inviteMailboxHint': 'Laissez vide pour utiliser prenom.nom automatiquement.',
  'users.inviteWizard.step.who': 'Qui ?',
  'users.inviteWizard.step.role': 'Que pourra-t-elle faire ?',
  'users.inviteWizard.step.review': 'Vérifier',
  'users.inviteWizard.step.done': 'Terminé',
  'users.inviteWizard.who.heading': 'Qui voulez-vous inviter ?',
  'users.inviteWizard.who.emailHint':
    "L'adresse où elle recevra le lien. Elle peut être extérieure à l'organisation.",
  'users.inviteWizard.who.invalid':
    "Vérifiez l'e-mail ou l'adresse de la boîte : l'un des deux n'est pas valide.",
  'users.inviteWizard.who.invalidWithPassword':
    "Vérifiez l'e-mail, l'adresse de la boîte ou le mot de passe initial : l'un d'eux n'est pas valide. Le mot de passe doit respecter la politique de l'organisation.",
  'users.inviteWizard.who.accountExists':
    'Un compte existe déjà avec cet e-mail : il ne peut donc pas être créé avec un mot de passe. Laissez le mot de passe vide et invitez la personne.',
  'users.inviteWizard.role.heading': 'Que pourra-t-elle faire ?',
  'users.inviteWizard.role.description':
    'Le rôle décide de ce à quoi elle aura accès dès le premier jour. Vous pourrez le changer ensuite dans sa fiche.',
  'users.inviteWizard.role.ownerBody':
    "Contrôle total, y compris la facturation et la nomination ou le retrait d'autres propriétaires.",
  'users.inviteWizard.role.adminBody':
    "Gère les personnes, les groupes, les applications et la sécurité de l'organisation. Ne peut pas nommer de propriétaires.",
  'users.inviteWizard.role.memberBody':
    "Utilise les applications de la suite avec son compte. Ne voit pas la console d'administration.",
  'users.inviteWizard.role.billingBody':
    "Consulte et gère l'abonnement et les factures. Ne gère ni les personnes ni les données.",
  'users.inviteWizard.review.heading': "Vérifiez avant d'inviter",
  'users.inviteWizard.review.description':
    "Rien n'est envoyé tant que vous n'appuyez pas sur le bouton.",
  'users.inviteWizard.review.mailboxAuto': 'prenom.nom (automatique)',
  'users.inviteWizard.review.access': 'Accès',
  'users.inviteWizard.review.accessPassword': 'Mot de passe initial, sans e-mail',
  'users.inviteWizard.review.accessLink': "Lien d'invitation par e-mail",
  'users.inviteWizard.review.create': 'Créer le compte',
  'users.inviteWizard.done.heading': "C'est fait",
  'users.inviteWizard.done.expires':
    "{email} recevra un lien pour rejoindre l'organisation. Il expire le {date} ; s'il n'est pas utilisé à temps, vous pourrez réinviter depuis « Invitations en attente ».",
  'users.inviteWizard.done.another': 'Inviter une autre personne',
  'users.inviteWizard.mode.label': 'Combien de personnes ?',
  'users.inviteWizard.mode.one': 'Une personne',
  'users.inviteWizard.mode.oneBody':
    'Avec son adresse de boîte mail ou un mot de passe initial si besoin.',
  'users.inviteWizard.mode.many': 'Plusieurs personnes',
  'users.inviteWizard.mode.manyBody':
    'Jusqu’à 25 à la fois avec le même rôle. Collez une liste ou un CSV.',
  'users.inviteWizard.many.label': 'Adresses e-mail',
  'users.inviteWizard.many.placeholder': 'ana@entreprise.fr, luis@entreprise.fr…',
  'users.inviteWizard.many.hint':
    'Séparées par des virgules, des espaces ou une par ligne ; vous pouvez aussi coller un CSV. Chaque personne reçoit son propre lien et une adresse prenom.nom.',
  'users.inviteWizard.many.count': {
    one: '{count} adresse',
    other: '{count} adresses',
  },
  'users.inviteWizard.many.ignored': {
    one: '{count} fragment sans @ ignoré (un en-tête ou un nom)',
    other: '{count} fragments sans @ ignorés (en-têtes ou noms)',
  },
  'users.inviteWizard.many.tooMany':
    'Cela fait {count} adresses et un lot en accepte 25 au maximum. Invitez les autres ensuite.',
  'users.inviteWizard.many.invalid':
    'Sytue ID a refusé la liste. Vérifiez qu’elle ne dépasse pas 25 adresses.',
  'users.inviteWizard.many.rateLimited':
    'Vous avez envoyé plusieurs lots d’affilée. Attendez une minute et réessayez.',
  'users.inviteWizard.many.people': 'Personnes',
  'users.inviteWizard.many.submit': {
    one: 'Envoyer {count} invitation',
    other: 'Envoyer {count} invitations',
  },
  'users.inviteWizard.many.doneTitle': 'Envoyées : {sent} sur {total}',
  'users.inviteWizard.many.doneAll':
    'Chaque personne recevra un lien pour rejoindre l’organisation. Vous les verrez dans « Invitations en attente » jusqu’à ce qu’elles acceptent.',
  'users.inviteWizard.many.doneSome':
    'Voici ce qui s’est passé pour chaque adresse et que faire de celles qui ne sont pas parties.',
  'users.inviteWizard.many.status.sent': 'envoyée',
  'users.inviteWizard.many.status.already_member': 'déjà membre',
  'users.inviteWizard.many.status.invalid': 'pas une adresse e-mail',
  'users.inviteWizard.many.status.not_sent': 'non envoyée',
  'users.inviteWizard.many.status.failed': 'échec',
  'users.inviteWizard.many.body.sent': 'L’invitation expire le {date}.',
  'users.inviteWizard.many.body.already_member':
    'Fait déjà partie de l’organisation : inutile de l’inviter.',
  'users.inviteWizard.many.body.invalid': 'Corrigez l’adresse et invitez-la de nouveau.',
  'users.inviteWizard.many.body.not_sent':
    'L’invitation est créée mais l’e-mail n’est pas parti. Renvoyez-la depuis « Invitations en attente ».',
  'users.inviteWizard.many.body.failed': 'L’invitation n’a pas pu être créée. Réessayez.',
  'users.pending.title': 'Invitations en attente',
  'users.pending.hint':
    "Envoyées et pas encore acceptées. Elles expirent d'elles-mêmes ; les révoquer invalide le lien immédiatement.",
  'users.pending.expires': 'Expire le {date}',
  'users.pending.revoke': 'Révoquer',
  'users.pending.revoked': 'Invitation révoquée',
  'users.pending.revokedHint': 'Le lien envoyé à {email} ne fonctionne plus.',
  'users.pending.gone': "Cette invitation n'existait déjà plus",
  'users.pending.goneHint':
    'Soit elle a été acceptée, soit elle avait expiré. La liste a été actualisée.',
  'users.pending.revokeFailed': 'Révocation impossible',
  'users.mailbox.title': 'Adresses e-mail',
  'users.mailbox.primary': 'Principale',
  'users.mailbox.none': 'Aucune boîte attribuée pour le moment.',
  'users.mailbox.addAlias': 'Ajouter un alias',
  'users.mailbox.addPlaceholder': 'alias',
  'users.mailbox.makePrimary': 'Définir comme principale',
  'users.mailbox.remove': "Supprimer l'alias",
  'users.mailbox.hint':
    "Les alias arrivent dans la même boîte. En changeant l'adresse principale, l'ancienne est conservée comme alias afin que le courrier qui lui était destiné continue d'arriver.",
  'users.mailbox.changed': 'Adresse principale modifiée',
  'users.mailbox.aliasAdded': 'Alias ajouté',
  'users.mailbox.aliasRemoved': 'Alias supprimé',
  'users.mailbox.failed': "Impossible de mettre à jour l'adresse",
  'users.mailbox.taken': 'Cette adresse est déjà utilisée. Choisissez-en une autre.',
  'users.mailbox.invalid': "Cette adresse n'est pas valide pour cette organisation.",
  'users.inviteSubmit': "Envoyer l'invitation",
  'users.sessionsRevoked': {
    one: '{count} session a été fermée.',
    other: '{count} sessions ont été fermées.',
  },
  'users.toast.loadMoreFailed': 'Impossible de charger plus',
  'users.toast.loadMoreFailedHint':
    "Réessayez dans quelques secondes ; l'annuaire reste là où il était.",
  'users.toast.forbiddenUser':
    "Vous n'avez pas l'autorisation d'effectuer cette action sur ce compte.",
  'users.toast.suspended': 'Compte suspendu',
  'users.toast.suspendedHint': '{email} ne peut plus se connecter.',
  'users.toast.reactivated': 'Compte réactivé',
  'users.toast.reactivatedHint': '{email} a de nouveau accès à la suite.',
  'users.toast.statusFailed': "Impossible de changer l'état",
  'users.toast.sessionsClosed': 'Sessions fermées',
  'users.toast.sessionsClosedHint': {
    one: '{email} : {count} session fermée. Elle devra se reconnecter.',
    other: '{email} : {count} sessions fermées. Elle devra se reconnecter.',
  },
  'users.toast.sessionsFailed': 'Impossible de fermer les sessions',
  'users.toast.pwReset': 'Mot de passe réinitialisé',
  'users.toast.pwResetHint': '{email} devra utiliser le nouveau mot de passe.',
  'users.toast.pwResetFailed': 'Impossible de réinitialiser le mot de passe',
  'users.toast.linkSent': 'Lien envoyé',
  'users.toast.linkSentHint': '{email} recevra un lien pour choisir un nouveau mot de passe.',
  'users.toast.linkFailed': "Impossible d'envoyer le lien",
  'users.toast.ssoOnly': "Le compte n'utilise pas de mot de passe (connexion par SSO).",
  'users.toast.mfaReset': 'MFA réinitialisée',
  'users.toast.mfaResetHint': '{email} devra reconfigurer sa 2FA à la prochaine connexion.',
  'users.toast.mfaResetFailed': 'Impossible de réinitialiser la MFA',
  'users.toast.notInOrg': "Ce compte n'appartient pas à cette organisation.",
  'users.toast.roleUpdated': 'Rôle mis à jour',
  'users.toast.roleUpdatedHint': '{email} a désormais le rôle {role}.',
  'users.toast.roleFailed': 'Impossible de changer le rôle',
  'users.toast.lastAdmin':
    "Vous ne pouvez pas laisser l'organisation sans personne pour l’administrer.",
  'users.toast.removed': 'Compte retiré',
  'users.toast.removedHint': "{email} n'appartient plus à l'organisation.",
  'users.toast.removeFailed': 'Impossible de retirer le compte',
  'users.toast.removeLastAdmin':
    "Vous ne pouvez pas retirer la dernière personne qui administre l'organisation.",
  'users.toast.removeRoomsUnconfirmed':
    'Rooms n’a pas confirmé que cette personne a perdu l’accès à Rooms dans cette organisation, donc elle en fait toujours partie et rien n’a été modifié. Réessayez quand Rooms répondra.',
  'users.toast.invited': 'Invitation envoyée',
  'users.toast.invitedHint': '{email} recevra un lien pour rejoindre avec le rôle {role}.',
  'users.toast.inviteFailed': "Impossible d'inviter",
  'users.toast.alreadyMember': "Cette adresse fait déjà partie de l'organisation.",
  'users.toast.roleForbidden': "Vous n'avez pas l'autorisation d'accorder ce rôle.",
  'users.toast.inviteNotSent': 'Invitation créée, mais l’e-mail n’est pas parti',
  'users.toast.inviteNotSentHint':
    'L’adresse est correcte : c’est notre système de messagerie qui a échoué. L’invitation est déjà dans la liste — réinvitez quand la messagerie fonctionnera et elle remplacera celle-ci.',

  // --- Organizaciones (tenants) -------------------------------------------
  'tenants.subtitle': 'Locataires Sytue ID. Une création provisionne toute la suite (SCIM).',
  'tenants.searchPlaceholder': 'Rechercher une organisation',
  'tenants.statusActive': 'active',
  'tenants.statusSuspended': 'suspendue',
  'tenants.mailDomain': 'Domaine de messagerie',
  'tenants.region': 'Région',
  'tenants.col.plan': 'Forfait',
  'tenants.col.namespace': 'Espace de noms',
  'tenants.settings': 'Paramètres',
  'tenants.settingsFor': 'Paramètres de {name}',
  'tenants.settingsOf': 'Paramètres · {name}',
  'tenants.empty.title': "Aucune organisation pour l'instant",
  'tenants.empty.description':
    "Créez la première : elle provisionne le groupe, l'espace de noms et toute la suite via SCIM.",
  'tenants.noResults': 'Aucun résultat pour « {query} »',
  'tenants.noResultsHint': 'Essayez un autre nom ou slug, ou effacez la recherche.',
  'tenants.clearSearch': 'Effacer la recherche',
  'tenants.form.name': 'Nom',
  'tenants.form.namePlaceholder': 'ACME Europe',
  'tenants.form.slug': 'Slug (org/<slug>)',
  'tenants.form.slugHelp':
    "Identifiant en minuscules ; il définit le groupe et l'espace de noms. Il ne pourra pas être modifié.",
  'tenants.form.slugImmutable':
    "Le slug {slug} est l'identité de l'organisation et ne peut pas être modifié.",
  'tenants.detail.usersTitle': "Personnes de l'organisation",
  'tenants.detail.usersCaption': 'Personnes de {name}',
  'tenants.detail.usersEmptyTitle': "Personne pour l'instant",
  'tenants.detail.usersEmptyDescription':
    'Les comptes de cette organisation apparaîtront ici une fois provisionnés via SCIM.',
  'tenants.detail.groupsEmptyTitle': "Aucun groupe pour l'instant",
  'tenants.detail.groupsEmptyDescription':
    'Le groupe org/<slug> et ses sous-groupes apparaîtront ici une fois créés.',
  'tenants.detail.workspace': 'espace de travail : {name}',
  'tenants.toast.loadMoreFailedHint':
    'Réessayez dans quelques secondes ; la liste reste là où elle était.',
  'tenants.toast.created': 'Organisation créée',
  'tenants.toast.createdHint': 'org/{slug} · {namespace}. La propriété vous revient.',
  'tenants.toast.createFailed': "Impossible de créer l'organisation",
  'tenants.toast.slugTaken': 'Ce slug est déjà utilisé ; choisissez-en un autre.',
  'tenants.toast.invalidSlug': 'Vérifiez le slug (minuscules, chiffres et tirets) et le nom.',
  'tenants.toast.settingsSaved': 'Paramètres enregistrés',
  'tenants.toast.settingsFailed': "Impossible d'enregistrer les paramètres",
  'tenants.toast.noAccess': "Vous n'avez pas d'autorisation sur cette organisation.",
  // Multi-pertenencia: añadir a alguien que YA tiene cuenta a otra organización.
  'tenants.member.action': 'Ajouter une personne',
  'tenants.member.actionFor': 'Ajouter une personne à {name}',
  'tenants.member.title': 'Ajouter une personne à {name}',
  'tenants.member.person': 'Personne',
  'tenants.member.personPlaceholder': 'Nom ou adresse e-mail',
  'tenants.member.personHelp':
    'Elle doit déjà avoir un compte Sytue : ceci l’ajoute, cela n’en crée pas. Si elle n’apparaît pas, saisissez son adresse e-mail complète.',
  'tenants.member.noCandidates':
    'Personne dans cet annuaire ne correspond. Saisissez l’adresse e-mail complète.',
  'tenants.member.role': 'Rôle dans cette organisation',
  'tenants.member.roleHelp':
    'Il ne vaut qu’ici : ce qu’elle est dans ses autres organisations reste inchangé.',
  'tenants.member.roleHelpAdmin':
    'Il ne vaut qu’ici. Accorder le rôle Propriétaire est réservé à un compte qui a la propriété de {name}.',
  'tenants.member.submit': 'Ajouter',
  'tenants.member.added': 'Personne ajoutée',
  'tenants.member.addedHint': '{email} appartient désormais aussi à {org}.',
  'tenants.member.failed': 'Impossible d’ajouter la personne',
  'tenants.member.noAccount':
    'Aucun compte Sytue n’utilise {email}. Envoyez-lui plutôt une invitation.',

  // --- Auditoría unificada -------------------------------------------------
  'audit.title': 'Audit unifié',
  'audit.subtitle':
    'Traçabilité de tous les services (Identité, Messagerie, Fichiers, Intégrations) dans une seule vue. Export CSV/JSON normalisé pour SIEM.',
  'audit.source.all': 'Tous les services',
  'audit.source.id': 'Identité',
  'audit.source.mail': 'Messagerie',
  'audit.source.drive': 'Fichiers',
  'audit.source.notes': 'Notes',
  'audit.source.docs': 'Documents',
  'audit.source.rooms': 'Rooms',
  'audit.source.calendar': 'Agenda',
  'audit.source.contacts': 'Contacts',
  'audit.source.hub': 'Hub',
  'audit.source.analytics': 'Statistiques',
  'audit.source.integrations': 'Intégrations',
  'audit.filterService': 'Filtrer par service',
  'audit.filterAction': 'Filtrer par action',
  'audit.filterActor': 'Filtrer par acteur ou cible',
  'audit.actionPlaceholder': 'Action (par ex. policy., ediscovery.)',
  'audit.actorPlaceholder': 'Acteur ou cible',
  'audit.since': 'Du',
  'audit.until': 'Au',
  'audit.apply': 'Appliquer',
  'audit.applying': 'Application…',
  'audit.allSourcesDown':
    "Aucune source d'audit n'a répondu : il n'y a pas de connexion aux services.",
  'audit.someSourcesDown': 'Aucune réponse de : {sources}. Cette vue peut être incomplète.',
  'audit.loadFailed': "Impossible de charger l'audit. Ajustez les filtres et réessayez.",
  'audit.col.date': 'Date',
  'audit.col.service': 'Service',
  'audit.col.action': 'Action',
  'audit.col.actor': 'Acteur',
  'audit.col.target': 'Cible',
  'audit.empty.title': 'Aucun événement à afficher',
  'audit.empty.description':
    "Aucun enregistrement d'audit pour ce filtre. Élargissez la plage de dates ou effacez les filtres.",
  'audit.listLabel': "Enregistrements d'audit unifié",
  'groups.memberCount': { one: '{count} personne', other: '{count} personnes' },

  // --- Appareils -----------------------------------------------------------
  'devices.subtitle':
    "Appareils depuis lesquels on se connecte. Marquez comme approuvé celui que vous utilisez pour satisfaire les règles d'accès conditionnel qui exigent un appareil géré.",
  'devices.offline':
    'Aucune connexion à Sytue ID : impossible de charger ou de gérer les appareils.',
  'devices.trusted': 'Approuvé',
  'devices.untrusted': 'Non approuvé',
  'devices.thisDevice': 'Cet appareil',
  'devices.trust': 'Approuver',
  'devices.revoke': 'Révoquer',
  'devices.revokeAria': 'Révoquer {name}',
  'devices.revokeOfAria': "Révoquer l'appareil de {user}",
  'devices.revokeTitle': "Révoquer l'appareil",
  'devices.revokeConfirm':
    '{name} sera révoqué. Il ne sera plus reconnu et perdra son approbation ; à la prochaine connexion il sera de nouveau enregistré comme inconnu.',
  'devices.lastActivity': 'dernière activité {when}',
  'devices.fallbackUser': 'Personne',
  'devices.mine.title': 'Mes appareils',
  'devices.mine.emptyTitle': 'Aucun appareil enregistré',
  'devices.mine.emptyDescription':
    "Dès que vous vous connectez depuis un navigateur, il apparaît ici pour que vous puissiez l'approuver.",
  'devices.org.title': "Appareils de l'organisation",
  'devices.org.emptyTitle': "Aucun appareil dans l'organisation",
  'devices.org.emptyDescription':
    'Les appareils apparaissent ici au fur et à mesure que les personnes se connectent.',
  'devices.col.userDevice': 'Personne · Appareil',
  'devices.col.trust': 'Approbation',
  'devices.col.manage': 'Gérer',
  'devices.toast.trusted': 'Appareil approuvé',
  'devices.toast.trustFailed': "Impossible d'approuver l'appareil",
  'devices.toast.trustOnlyCurrent':
    'Vous ne pouvez approuver que l’appareil depuis lequel vous vous connectez actuellement.',
  'devices.toast.revoked': 'Appareil révoqué',
  'devices.toast.revokeFailed': 'Impossible de révoquer',

  // --- Étiquettes de confidentialité ---------------------------------------
  'labels.description':
    "Marquez les fichiers selon leur degré de sensibilité — public, interne, confidentiel — et décidez lesquels ne peuvent pas sortir de l'organisation. Qui travaille sur le fichier voit l'étiquette ; Sytue veille à ce qu'il ne soit pas partagé à l'extérieur si vous l'avez indiqué.",
  'labels.new': 'Nouvelle étiquette',
  'common.offlineIdTitle': 'Impossible de joindre Sytue ID',
  'labels.offlineBody':
    'Les étiquettes ne peuvent être ni chargées ni modifiées pour le moment. Réessayez dans quelques minutes.',
  'labels.scale.title': 'Votre échelle',
  'labels.scale.description':
    "De la moins à la plus sensible. L'ordre vous appartient : il permet à chacun de saisir d'un coup d'œil ce qui est plus délicat que quoi.",
  'labels.empty.title': "Pas encore d'étiquettes",
  'labels.empty.description':
    "Sans étiquettes, tous les fichiers sont traités de la même façon. L'échelle par laquelle presque tout le monde commence : Public, Interne et Confidentiel — et seule la dernière empêche le partage externe.",
  'labels.empty.action': 'Créer la première',
  'labels.noDescription': 'Sans explication',
  'labels.blocksExternal': "Ne sort pas de l'organisation",
  'labels.informational': 'Informatif seulement',
  'common.editName': 'Modifier {name}',
  'common.deleteName': 'Supprimer {name}',
  'labels.manualNote':
    "L'étiquetage est manuel : chacun choisit l'étiquette en travaillant sur le fichier. Sytue ne classe rien de lui-même.",
  'labels.wizard.editTitle': 'Modifier « {name} »',
  'labels.wizard.description':
    "Trois questions et un résumé : son nom, son degré de sensibilité et ce qu'elle doit empêcher.",
  'labels.delete.title': "Supprimer l'étiquette",
  'labels.delete.intro':
    '{name} ne pourra plus être choisie lors de la classification des fichiers.',
  'labels.delete.keep':
    "Les fichiers qui la portent déjà ne changent pas : ils conservent l'étiquette qui leur a été attribuée. C'est volontaire : supprimer une étiquette ne doit pas déclasser ce qui était déjà classé.",
  'labels.delete.keepBlocking':
    "Les fichiers qui la portent déjà ne changent pas : ils conservent l'étiquette qui leur a été attribuée et resteront impossibles à partager hors de l'organisation. C'est volontaire : supprimer une étiquette ne doit pas déclasser ce qui était déjà classé.",
  'labels.toast.deleted': 'Étiquette supprimée',
  'labels.toast.deleteFailed': 'Suppression impossible',

  // --- Accès conditionnel ---------------------------------------------------
  'access.title': "Règles d'accès",
  'access.subtitle':
    "Décidez ce qu'il faut pour se connecter à Sytue selon la situation : d'où l'on se connecte, avec quel appareil et à quelle heure. Sans règles, tout le monde se connecte comme d'habitude.",
  'access.new': 'Nouvelle règle',
  'access.offlineBody':
    'Ni les règles ni leur état ne peuvent être chargés ou modifiés pour le moment. Réessayez dans quelques minutes.',
  'access.rules.title': 'Vos règles',
  'access.rules.description':
    "Elles sont examinées de haut en bas à chaque connexion. Si plusieurs s'appliquent, la plus stricte l'emporte : bloquer prime sur demander une vérification, et demander une vérification prime sur laisser passer.",
  'access.empty.title': 'Aucune règle pour le moment',
  'access.empty.description':
    "Sans règles, quiconque connaît son mot de passe se connecte de n'importe où. La première que l'on crée le plus souvent : demander une vérification supplémentaire à qui se connecte hors du bureau.",
  'access.empty.action': 'Créer la première',
  'access.action.block': 'Bloque la connexion',
  'access.action.mfa': 'Demande une vérification',
  'access.action.allow': 'Laisse passer',
  'access.applies.everyone': 'À tout le monde',
  'access.applies.groups': { one: '{count} groupe', other: '{count} groupes' },
  'access.applies.users': { one: '{count} personne', other: '{count} personnes' },
  'access.applies.to': 'À {what}',
  'access.cond.fromNetworks': 'depuis vos réseaux',
  'access.cond.outsideNetworks': 'hors de vos réseaux',
  'access.cond.untrustedDevices': 'sur des appareils non approuvés',
  'access.cond.apps': { one: 'dans {count} application', other: 'dans {count} applications' },
  'access.cond.schedule': 'à certaines heures',
  'access.cond.always': 'toujours',
  'access.cond.exempt': { one: '{count} exempté', other: '{count} exemptés' },
  'access.moveUp': 'Monter {name}',
  'access.moveDown': 'Descendre {name}',
  'access.on': 'Activée',
  'access.off': 'Désactivée',
  'common.switchAria': '{state} : {name}',
  'access.tip':
    "Conseil : laissez toujours votre groupe d’administration exempté dans au moins une règle. C'est votre sortie de secours si l'une d'elles vous exclut.",
  'access.delete.title': 'Supprimer la règle',
  'access.delete.body':
    '{name} ne sera plus examinée à la connexion. Les personnes concernées se connecteront comme les autres. Action irréversible, mais vous pouvez la recréer.',
  'access.wizard.editTitle': 'Modifier « {name} »',
  'access.wizard.newTitle': "Nouvelle règle d'accès",
  'access.wizard.description':
    "Trois questions et un résumé. Avant d'enregistrer, nous vous disons en une phrase qui elle concerne et qui elle exclurait.",
  'common.toggleFailed': 'Modification impossible',
  'common.toggleFailedHint': '{name} reste inchangée.',
  'access.toast.reorderFailed': "Impossible de changer l'ordre",
  'access.toast.deleted': 'Règle supprimée',
  'access.toast.deleteFailed': 'Suppression impossible',

  // --- Importer du contenu (migrations) ------------------------------------
  'migrations.subtitle':
    'Migrez depuis Microsoft 365 ou Google Workspace sans que personne ne perde ses fichiers ni ses contacts : chacun retrouve les siens dans son propre compte Sytue.',
  'migrations.outStart': 'Emporter mon contenu',
  'migrations.out.title': 'Emporter votre contenu',
  'migrations.out.description':
    'Copiez les fichiers et les contacts des personnes de votre choix vers un compte Google Workspace ou Microsoft 365. Rien n’est supprimé de Sytue : c’est une copie, et vous pouvez l’arrêter quand vous voulez.',
  'wizard.migrate.step.destination': 'Destination',
  'wizard.migrate.out.heading': 'Vers quel compte l’emportez-vous ?',
  'wizard.migrate.out.description':
    'Choisissez la connexion de destination. L’écriture se fait avec l’autorisation accordée par ce compte, et uniquement dans un dossier créé par Sytue.',
  'wizard.migrate.out.noticeTitle': 'Vos données sont à vous',
  'wizard.migrate.out.noticeBody':
    'Ceci COPIE vers le compte de destination : rien n’est supprimé de Sytue. Les fichiers arrivent dans un dossier « Sytue » du Drive ou du OneDrive de destination — ils ne se mélangent pas à l’existant — et les contacts sont ajoutés à son carnet d’adresses. Si le travail est interrompu, il reprend là où il s’était arrêté sans rien dupliquer.',
  'wizard.migrate.out.authTitle': 'D’abord, autorisez Sytue à écrire dans {provider}',
  'wizard.migrate.out.authBody':
    'La connexion qui sert à importer du contenu ne peut que lire. Pour l’exporter, {provider} vous demandera l’autorisation de créer des fichiers, des contacts, des e-mails et des agendas dans le compte. Si vous l’avez déjà accordée, continuez.',
  'wizard.migrate.out.authAction': 'Autoriser l’écriture',
  'wizard.migrate.out.authFailed':
    'Impossible d’ouvrir l’autorisation. Réessayez dans quelques secondes.',
  'wizard.migrate.out.whatHeading': 'Qu’emportez-vous ?',
  'wizard.migrate.out.whoHeading': 'À qui appartient le contenu qui part ?',
  'wizard.migrate.out.whoDescription':
    'Pour chaque personne choisie, son propre contenu est copié vers le compte de destination. Vous pouvez en choisir une ou plusieurs.',
  'migrations.self.description':
    'Copiez vos fichiers, vos contacts, vos e-mails et votre agenda vers un compte Google Workspace ou Microsoft 365. Rien n’est supprimé de Sytue : c’est une copie, et vous pouvez l’arrêter quand vous voulez.',
  'wizard.migrate.self.description':
    'Choisissez la connexion de destination. L’écriture se fera avec l’autorisation accordée par ce compte.',
  'wizard.migrate.self.others': 'Exporter le contenu d’autres personnes',
  'wizard.migrate.self.noticeBody':
    'Ceci COPIE vers le compte de destination : rien n’est supprimé de Sytue. Les fichiers arrivent dans un dossier « Sytue », les e-mails dans le dossier qui leur correspond (réception, envoyés…) et chaque agenda arrive comme un nouvel agenda. Si la copie s’interrompt, relancez-la : elle reprend là où elle était et ne duplique rien.',
  'wizard.migrate.self.gets.mail':
    'Les e-mails avec leurs dossiers, leurs dates et leurs pièces jointes.',
  'wizard.migrate.self.gets.calendar':
    'Les agendas et leurs événements, avec leurs répétitions et leurs exceptions.',
  'wizard.migrate.self.nots.outlookDrafts':
    'Dans Outlook, un e-mail avec plus de 3 Mo de pièces jointes arrive marqué comme brouillon. Il arrive complet : c’est la seule façon dont Microsoft accepte les grosses pièces jointes.',
  'wizard.migrate.self.nots.invites':
    'Les invitations : personne n’est prévenu. Dans Outlook, la liste des personnes invitées figure dans la description de l’événement.',
  'wizard.migrate.self.nots.outlookRepeats':
    'Dans Outlook, les événements annulés et les répétitions qu’il ne sait pas représenter. Ils sont ignorés un par un et nous vous disons lesquels.',
  'wizard.migrate.self.safeBody':
    'Nous ne faisons que lire Sytue : rien ne change ici. Si vous relancez la copie, elle apporte les nouveautés et ne duplique pas ce qui est déjà arrivé.',
  'wizard.migrate.self.launch': 'Lancer la copie',
  'wizard.migrate.self.reviewTitle': 'Copié avec votre propre session',
  'wizard.migrate.self.reviewBody':
    'Sytue lit votre contenu comme lorsque vous téléchargez « Vos données » et l’écrit dans {provider} avec l’autorisation que vous avez accordée. Vous pouvez fermer cette page : la copie continue en arrière-plan.',
  'wizard.migrate.self.conflict':
    'La copie est déjà en cours. Si elle semble bloquée, arrêtez-la et relancez-la : elle reprend là où elle s’était arrêtée.',
  'common.offlineGatewayTitle': "Impossible de joindre le service d'intégrations",
  'migrations.offlineBody':
    'Les imports ne peuvent être ni consultés ni lancés pour le moment. Réessayez dans quelques minutes.',
  'migrations.domain.drive': 'Fichiers',
  'migrations.domain.contacts': 'Contacts',
  // --- Assistant automatique (AutoMigrateWizard) ----------------------------
  'migrations.domain.repos': 'Dépôts',
  'migrations.domain.gists': 'Gists',
  'migrations.domain.teams': 'Équipes et canaux',
  'migrations.domain.team_files': 'Fichiers et historique des canaux',
  'migrations.domain.mail': 'Courrier',
  'migrations.domain.calendar': 'Agenda',
  'migrations.domain.cloud': 'Applications (Cloud et Firebase)',
  'wizard.auto.source.microsoftDesc':
    'Votre OneDrive et vos contacts, ainsi que votre Microsoft Teams : les équipes, les canaux et les personnes qui en font partie arrivent dans Sytue Rooms, et les fichiers et l’historique de conversation de chaque canal arrivent dans Sytue Drive.',
  'wizard.auto.item.teams': 'Équipes et canaux',
  'wizard.auto.item.teamFiles': 'Fichiers et historique des canaux',
  'wizard.auto.nots.teamsHistory':
    'Les messages de Teams ne sont pas republiés dans Rooms. Rooms publie un message au nom de la personne qui l’écrit maintenant : les y verser fausserait l’autorat ou la date. L’historique de chaque canal voyage sous forme de transcription fidèle dans Drive, avec le nom et la date réels à l’intérieur.',
  'wizard.auto.nots.teamsGuests':
    'Les personnes invitées d’autres organisations et les canaux partagés avec elles : elles n’ont pas de compte ici, nous les laissons donc de côté plutôt que de leur en inventer un.',
  'wizard.auto.scope.orgHintMicrosoft':
    'Une connexion n’ouvre que votre propre contenu. Pour toute l’entreprise, l’administration approuve un seul écran : ni compte de service ni rien à coller. Nous vous y emmenons directement.',
  'wizard.auto.delegation.microsoftBody':
    'Ouvrez avec un compte d’administration l’écran Microsoft que nous lions ci-dessous et approuvez-le. C’est tout : la même application se met à lire l’organisation, avec les mêmes autorisations en lecture seule.',
  'wizard.auto.delegation.whyMicrosoft':
    'L’approuver ne donne rien de nouveau à Sytue : ce sont les mêmes autorisations de lecture, désormais pour l’organisation au lieu de votre seul compte. L’administration peut les révoquer dans Entra à tout moment.',
  'migrations.autoStart': 'Tout récupérer',
  'migrations.manualStart': 'Choisir manuellement',
  'migrations.auto.title': 'Récupérez tout avec une seule connexion',
  'migrations.auto.description':
    'Connectez-vous au service que vous quittez et nous récupérons tout ce que ce compte peut atteindre. Vous voyez le plan avant que quoi que ce soit ne soit copié.',
  'wizard.auto.connected': 'Connecté',
  'wizard.auto.source.googleDesc':
    'Vos fichiers et vos contacts, votre Gmail, votre agenda et vos applications Google Cloud et Firebase. Vous vous connectez une fois et nous les lisons ; rien n’est modifié chez Google.',
  'wizard.auto.source.githubDesc':
    'Vos dépôts arrivent dans Sytue Git avec leur historique, leurs branches, leurs étiquettes, leurs tickets, leurs pull requests, leur wiki et leurs versions. Vos gists arrivent dans Sytue Drive.',
  'wizard.auto.item.drive': 'Fichiers',
  'wizard.auto.item.contacts': 'Contacts',
  'wizard.auto.item.repos': 'Dépôts',
  'wizard.auto.item.gists': 'Gists',
  'wizard.auto.item.mail': 'Courrier',
  'wizard.auto.item.calendar': 'Agenda',
  'wizard.auto.item.cloud': 'Applications Google Cloud et Firebase',
  'wizard.auto.nots.cloudDatabases':
    'Les bases de données (Cloud SQL, Firestore, BigQuery). Elles ne se copient pas par une API de contrôle : il faut les exporter et les restaurer, et c’est vous qui décidez quand l’écriture s’arrête. Nous les listons une par une avec ce qu’il faut en faire.',
  'wizard.auto.nots.cloudImages':
    'Les images de conteneur qui tournent déjà chez Google. Sytue DevX construit depuis votre dépôt : connectez-le au projet et le premier déploiement les remplace.',
  'wizard.auto.nots.actions':
    'Les exécutions de GitHub Actions et leurs journaux. Les fichiers de workflow voyagent avec le code ; l’historique des exécutions reste là-bas.',
  'wizard.auto.nots.forgeAccount':
    'Les personnes qui ne se sont jamais connectées à Sytue Git. Leurs dépôts attendent qu’elles s’y connectent une fois ; ensuite vous relancez le travail.',
  'wizard.auto.nots.settings':
    'Les réglages qui n’existent que sur GitHub : protection des branches, secrets, applications et webhooks.',
  'wizard.auto.step.origin': 'D’où',
  'wizard.auto.step.connect': 'Se connecter',
  'wizard.auto.step.review': 'Ce que nous récupérons',
  'wizard.auto.origin.heading': 'Quel service quittez-vous ?',
  'wizard.auto.origin.description':
    'Choisissez lequel. La seule chose que nous vous demanderons, c’est de vous y connecter.',
  'wizard.auto.connect.heading': 'Connectez-vous à {source}',
  'wizard.auto.connect.description':
    'Vous approuvez les autorisations sur leur écran. Nous ne faisons que lire : nous n’écrivons jamais dans le service que vous quittez.',
  'wizard.auto.connect.action': 'Se connecter à {source}',
  'wizard.auto.connect.readOnly':
    'Accès en lecture seule. Vous pouvez le révoquer quand vous voulez, d’ici ou chez le fournisseur.',
  'wizard.auto.connect.readOnlyGithub':
    'GitHub n’a pas d’autorisation en lecture seule pour les dépôts privés : celle qu’il propose (repo) permet aussi d’écrire. Sytue se contente de lire, et vous pouvez révoquer l’autorisation quand vous voulez depuis GitHub.',
  'wizard.auto.connect.checking': 'Nous vérifions ce qu’il y a…',
  'wizard.auto.connect.doneTitle': 'Connexion établie',
  'wizard.auto.connect.doneBody': 'Nous sommes connectés à {source} en tant que {account}.',
  'wizard.auto.scope.mine': 'Uniquement mon compte',
  'wizard.auto.scope.mineHint':
    'Tout ce que possède le compte avec lequel vous vous connectez. Une seule connexion et rien d’autre : c’est le cas habituel, et chaque personne peut faire de même pour elle.',
  'wizard.auto.scope.oneClick': 'Une seule connexion',
  'wizard.auto.scope.org': 'Toute l’organisation',
  'wizard.auto.scope.orgHint':
    'Google ne permet pas à une connexion de lire le contenu des autres ; pour toute l’entreprise, il demande une autorisation de plus. Nous vous emmenons directement à l’écran où on l’accorde.',
  'wizard.auto.delegation.title': 'Une autorisation de plus pour toute l’organisation',
  'wizard.auto.delegation.step1':
    'Dans la console Google Cloud, créez un compte de service et téléchargez sa clé JSON.',
  'wizard.auto.delegation.step2': 'Collez ce JSON ici et enregistrez-le.',
  'wizard.auto.delegation.step3':
    'Ouvrez l’écran Google que nous lions ci-dessous : le client et les autorisations sont déjà remplis, vous n’avez qu’à autoriser.',
  'wizard.auto.delegation.keyLabel': 'Clé JSON du compte de service',
  'wizard.auto.delegation.save': 'Enregistrer la clé',
  'wizard.auto.delegation.open': 'Ouvrir l’écran Google',
  'wizard.auto.delegation.recheck': 'Vérifier à nouveau',
  'wizard.auto.delegation.why':
    'La clé est stockée chiffrée et ne sert qu’à lire, au nom de chaque personne, ce qui lui appartient.',
  'wizard.auto.delegation.readyTitle': 'Autorisation accordée',
  'wizard.auto.delegation.readyBody': {
    one: 'Nous pouvons désormais récupérer le contenu de {count} personne.',
    other: 'Nous pouvons désormais récupérer le contenu de {count} personnes.',
  },
  'wizard.auto.review.heading': 'Voici ce que nous récupérons',
  'wizard.auto.review.description':
    'Rien n’a encore été copié. Une fois lancé, la copie tourne en arrière-plan et vous pouvez fermer cette page.',
  'wizard.auto.review.account': 'Connecté en tant que',
  'wizard.auto.review.who': 'Pour qui',
  'wizard.auto.review.people': {
    one: '{count} personne, dans son propre compte',
    other: '{count} personnes, chacune dans son compte',
  },
  'wizard.auto.review.what': 'Ce qui est récupéré',
  'wizard.auto.review.jobs': 'Travaux lancés',
  'wizard.auto.review.jobsValue': {
    one: '{count} (un par personne et par type de contenu)',
    other: '{count} (un par personne et par type de contenu)',
  },
  'wizard.auto.review.launch': 'Tout récupérer',
  'wizard.auto.unmatched.title': 'Comptes que nous ne savons pas associer',
  'wizard.auto.unmatched.body': {
    one: '{count} compte de l’ancien service n’a pas d’équivalent dans Sytue ; nous le laissons de côté plutôt que de le copier dans la mauvaise boîte. Créez cette personne dans l’annuaire puis relancez.',
    other:
      '{count} comptes de l’ancien service n’ont pas d’équivalent dans Sytue ; nous les laissons de côté plutôt que de les copier dans la mauvaise boîte. Créez ces personnes dans l’annuaire puis relancez.',
  },
  'wizard.auto.limits.title': 'Ce qui ne suit pas',
  'wizard.auto.safe.title': 'Rien n’est perdu à la source',
  'wizard.auto.safe.body':
    'Nous ne faisons que lire. Le service que vous quittez reste exactement tel quel, et vous pouvez relancer : ce qui a déjà été copié n’est pas dupliqué.',
  'wizard.auto.error.title': 'Cela n’a pas fonctionné',
  'wizard.auto.error.plan':
    'Nous n’avons pas pu vérifier ce qu’il y a. La connexion a peut-être expiré : reconnectez-vous.',
  'wizard.auto.error.connect':
    'Nous n’avons pas pu démarrer la connexion. Réessayez dans quelques secondes.',
  'wizard.auto.error.noProviderApp':
    'Sytue n’est pas encore enregistrée comme application chez {source} : il n’y a donc aucun écran de connexion vers lequel vous envoyer. Un opérateur l’ajoute dans Administration de la plateforme → Connexions avec des tiers ; d’ici là, réessayer n’y change rien.',
  'wizard.auto.error.noKek':
    'Ce déploiement n’a pas de clé de chiffrement configurée : il ne peut donc pas conserver ce que {source} renverrait. C’est à un opérateur de la configurer.',
  'wizard.auto.error.serviceKey':
    'Nous n’avons pas pu enregistrer cette clé. Vérifiez qu’il s’agit du JSON complet du compte de service.',
  'wizard.auto.error.launch':
    'Nous n’avons pas pu lancer la migration. Réessayez dans quelques secondes.',
  'migrations.status.done': 'Terminé',
  'migrations.status.running': 'Copie en cours',
  'migrations.status.queued': "En file d'attente",
  'migrations.status.canceled': 'Arrêté',
  'migrations.status.error': 'À vérifier',
  'migrations.counts.migrated': { one: '{count} copié', other: '{count} copiés' },
  'migrations.counts.skipped': { one: '{count} ignoré', other: '{count} ignorés' },
  'migrations.counts.errors': { one: '{count} en erreur', other: '{count} en erreur' },
  'migrations.from': 'Depuis {user}',
  'migrations.viewReport': 'Voir le rapport',
  'migrations.stop': 'Arrêter',
  'migrations.resume': 'Reprendre',
  'migrations.wizard.title': 'Importer du contenu depuis Microsoft 365 ou Google',
  'migrations.wizard.description':
    'Nous vous accompagnons pas à pas. Rien nʼest copié avant la dernière étape.',
  'migrations.toast.launched': 'Import lancé',
  'migrations.toast.launchedHint': {
    one: '{count} import est en cours de copie en arrière-plan. Vous pouvez fermer cette page.',
    other: '{count} imports sont en cours de copie en arrière-plan. Vous pouvez fermer cette page.',
  },
  'migrations.toast.stopped': 'Import arrêté',
  'migrations.toast.stoppedHint':
    'Ce qui a déjà été copié reste en place. Vous pouvez reprendre quand vous voulez.',
  'migrations.toast.resumed': 'Import repris',
  'migrations.toast.resumedHint':
    'Il reprend là où il sʼétait arrêté ; ce qui était déjà copié nʼest pas dupliqué.',
  'migrations.toast.actionFailed': 'Opération impossible',
  'migrations.toast.reportFailed': "Nous n'avons pas pu ouvrir le rapport",
  'migrations.active.title': 'En cours',
  'migrations.active.description':
    'Les compteurs montent au fur et à mesure de la copie. Vous pouvez fermer cette page : le travail continue en arrière-plan.',
  'migrations.finished.title': 'Terminés',
  'migrations.list.title': 'Imports',
  'migrations.list.description':
    "Chaque personne a son propre import, avec son rapport de ce qui est arrivé et de ce qui ne l'est pas.",
  'migrations.empty.titleActive': "Aucun n'est encore terminé",
  'migrations.empty.title': "Vous n'avez encore rien importé",
  'migrations.empty.description':
    "Dès le premier import lancé, vous verrez ici ce qui est arrivé dans chaque compte et, tout aussi clairement, ce qui n'a pas pu être copié et pourquoi.",
  'migrations.empty.action': 'Importer le premier',
  'migrations.report.title': "Rapport d'import",
  'migrations.report.migrated': 'copiés dans son compte',
  'migrations.report.skipped': 'ignorés (avec un motif)',
  'migrations.report.content': 'de contenu',
  'migrations.report.whatFailed': 'Ce qui a échoué',
  'migrations.report.nothingLostTitle': 'Rien nʼest resté en route',
  'migrations.report.nothingLostBody':
    'Tout ce qui existait à la source est arrivé dans son compte.',
  'migrations.report.skippedTitle': "Ce qui n'a PAS été copié, et pourquoi",

  // --- Intégrations ---------------------------------------------------------
  'apps.subtitle':
    "Connectez les applications que votre équipe utilise déjà pour qu'elles s'ouvrent avec le compte Sytue et que les arrivées et départs se fassent tout seuls.",
  'apps.connect': 'Connecter une application',

  // Registro dinámico de apps (RFC 7591), que no tenía pantalla.
  'apps.dcr.action': 'Jeton d’enregistrement',
  'apps.dcr.title': 'Laisser une application s’enregistrer seule',
  'apps.dcr.onceTitle': 'Copiez-le maintenant',
  'apps.dcr.onceBody':
    'Ce jeton n’est affiché qu’une fois. Sytue ID ne garde que son empreinte : fermer cette fenêtre sans le copier revient à en demander un autre.',
  'apps.dcr.token': 'Jeton d’accès initial',
  'apps.dcr.endpoint': 'Point d’enregistrement',
  'apps.dcr.expires': 'Valable jusqu’au {when}',
  'apps.dcr.copy': 'Copier le jeton',
  'apps.dcr.copied': 'Copié.',
  'apps.dcr.failed': 'Le jeton n’a pas pu être émis',
  'apps.connectOne': 'Connecter',
  'apps.wizard.description':
    "Nous vous accompagnons pas à pas. Vous pouvez revenir en arrière à tout moment ; rien n'est appliqué avant la dernière étape.",
  'apps.offlineBody':
    'Ni le catalogue ni les connexions ne peuvent être chargés ou modifiés pour le moment. Réessayez dans quelques minutes.',
  'apps.status.active': 'Connectée',
  'apps.status.error': 'En erreur',
  'apps.status.disabled': 'Désactivée',
  'apps.status.draft': 'Inachevée',
  'apps.cap.sso': "l'authentification unique",
  'apps.cap.provisioning': 'les arrivées et départs automatiques',
  'apps.cap.data': 'les données pour les rapports',
  'apps.cap.line': 'Apporte {what}.',
  'apps.cap.none': "Accès depuis le portail d'applications de votre équipe.",
  'apps.builtin.title': 'Intégrations incluses',
  'apps.builtin.description':
    'Chaque personne connecte ses clouds (Google Drive, OneDrive, Dropbox, Box), ses messageries (Slack, Teams, Google Chat) et ses visioconférences depuis l’application, avec son seul consentement. Ici, vous pouvez seulement les désactiver pour toute l’organisation.',
  'apps.builtin.failed': 'Impossible d’enregistrer la modification. Réessayez.',
  'apps.map.title': 'Qui assure chaque produit',
  'apps.map.description':
    "Faites glisser une application connectée sur un produit, ou cliquez sur le produit pour choisir. Le changement vaut pour toute l'organisation.",
  'apps.connected.title': 'Applications connectées',
  'apps.connected.description':
    'Celles qui fonctionnent déjà avec le compte Sytue de votre équipe.',
  'apps.empty.title': "Vous n'avez encore connecté aucune application",
  'apps.empty.description':
    "Dès la première connectée, votre équipe y entrera avec son compte Sytue et vous n'aurez plus à créer personne à la main.",
  'apps.empty.action': 'Connecter la première',
  'apps.configured': 'Connexion configurée.',
  'apps.runs.none': 'Aucune synchronisation enregistrée pour le moment.',
  'apps.runs.failed': 'Impossible de lire la dernière synchronisation.',
  'apps.runs.last':
    'Dernière synchronisation : {created} créations, {updated} modifications, {deactivated} départs',
  'apps.runs.errors': { one: '{count} en erreur', other: '{count} en erreur' },
  'apps.open': 'Ouvrir',
  'apps.test': 'Tester',
  'apps.sync': 'Synchroniser',
  'apps.syncStatus': 'État',
  'apps.deactivate': 'Désactiver',
  'apps.delete': 'Supprimer',
  'apps.catalog.title': 'Applications disponibles',
  'apps.catalog.description':
    'Choisissez-en une et nous vous guidons : prête en cinq étapes, sans lire de documentation.',
  'apps.catalog.emptyTitle': 'Le catalogue est indisponible',
  'apps.catalog.emptyDescription':
    'Dès que le service des intégrations répondra, vous verrez ici toutes les applications que vous pouvez connecter.',
  'apps.catalog.allConnected': 'Vous avez déjà connecté toutes les applications du catalogue.',
  'apps.deactivate.title': "Désactiver l'intégration",
  'apps.deactivate.body':
    "{name} n'apparaîtra plus sur le portail et sa connexion Sytue sera retirée. Rien n'est supprimé dans l'application et vous pouvez la reconnecter quand vous le souhaitez.",
  'apps.delete.title': "Supprimer l'intégration",
  'apps.delete.body':
    "L'intégration {name} sera définitivement supprimée et ses identifiants révoqués auprès du fournisseur. Pour l'utiliser à nouveau, vous devrez la reconfigurer depuis le début.",
  'apps.toast.deactivated': 'Désactivée',
  'apps.toast.deactivatedHint': "{name} n'apparaît plus sur le portail.",
  'apps.toast.deleted': 'Supprimée',
  'apps.toast.deletedHint': '{name} a été supprimée avec succès.',
  'apps.toast.deleteFailed': "Échec de la suppression de l'intégration",
  'apps.toast.oauthConnected': 'Intégration connectée',
  'apps.toast.oauthConnectedHint': '{name} a été connectée avec succès via OAuth2.',
  'apps.toast.testOk': 'Connexion réussie',
  'apps.toast.testOkHint': '{name} répond : {what}.',
  'apps.toast.testSsoOnly':
    "{name} utilise uniquement la connexion avec Sytue : il n'y a aucune référence à vérifier.",
  'apps.toast.syncStarted': 'Synchronisation lancée',
  'apps.toast.syncStartedHint':
    "Elle s'exécute en arrière-plan ; vous pourrez consulter l'état dans quelques minutes.",
  'apps.toast.testFailed': 'La connexion a échoué',
  'apps.toast.actionFailed': 'Opération impossible',
  'apps.toast.oauthExists': 'Ce compte était déjà connecté',
  'apps.toast.oauthExistsHint':
    'La connexion existante, {name}, a été conservée. Reconnectez-la depuis la liste si elle ne fonctionne plus.',
  'apps.toast.gatewayDown':
    "Le service de l'application ou Sytue ID ne répondent pas pour le moment.",

  // --- Authentification unique (SSO) ----------------------------------------
  'sso.subtitle':
    "Laissez votre équipe se connecter à Sytue avec le compte de l'entreprise (Microsoft Entra ID, Google Workspace, Okta…). C'est toujours vous qui décidez qui passe.",
  'sso.connectProvider': 'Connecter un fournisseur',
  'sso.offlineBody':
    'Ni les fournisseurs ni leur configuration ne peuvent être chargés ou modifiés pour le moment. Réessayez dans quelques minutes.',
  'sso.wizardDescription':
    "Nous vous accompagnons pas à pas. Vous pouvez revenir en arrière à tout moment ; personne ne pourra se connecter par ce biais tant que vous ne l'aurez pas activé.",
  'sso.providers.title': 'Fournisseurs connectés',
  'sso.providers.description':
    "Chaque fournisseur ajoute un bouton « Se connecter avec votre organisation » sur l'écran de connexion. Qui possède déjà un mot de passe Sytue peut continuer à l'utiliser.",
  'sso.providers.emptyTitle': "Vous n'avez encore connecté aucun fournisseur",
  'sso.providers.emptyDescription':
    "Dès le premier connecté, votre équipe se connectera avec le compte de l'entreprise et vous n'aurez plus de mots de passe séparés à gérer.",
  'sso.providers.emptyAction': 'Connecter le premier',
  'sso.providers.caption': "Fournisseurs d'identité",
  'sso.col.provider': 'Fournisseur',
  'sso.col.connection': 'Connexion',
  'sso.col.whoCanSignIn': 'Qui peut se connecter',
  'sso.col.status': 'État',
  'sso.unverified': 'Non testé',
  'sso.anyEmail': 'toute adresse du fournisseur',
  'sso.test': 'Tester',
  'sso.testAria': 'Tester {name}',
  'sso.delete': 'Supprimer',
  'sso.deleteAria': 'Supprimer {name}',
  'sso.deleteTitle': 'Supprimer le fournisseur',
  'sso.deleteBody':
    "{name} n'apparaîtra plus sur l'écran de connexion et le lien entre les comptes Sytue et ceux de votre fournisseur sera rompu. Qui possède un mot de passe Sytue pourra continuer à s'en servir ; les autres devront récupérer le leur.",
  'sso.apps.title': 'Applications qui se connectent avec Sytue',
  'sso.apps.description':
    "À l'inverse de ci-dessus : ici vous enregistrez les outils de votre équipe pour que leur bouton de connexion mène à Sytue plutôt qu'à Google ou Microsoft.",
  'sso.apps.register': 'Enregistrer une application',
  'sso.apps.wizardDescription':
    "Nous vous accompagnons pas à pas. À la fin, nous vous donnons les valeurs à coller dans l'application.",
  'sso.apps.emptyTitle': "Vous n'avez encore enregistré aucune application",
  'sso.apps.emptyDescription':
    'Si un outil que vous utilisez déjà permet de « se connecter avec » votre propre fournisseur, il peut utiliser Sytue. Nous vous guidons en trois étapes et vous donnons les valeurs à y coller.',
  'sso.apps.emptyAction': 'Enregistrer la première',
  'sso.apps.caption': 'Applications qui se connectent avec Sytue',
  'sso.apps.col.app': 'Application',
  'sso.apps.col.runsOn': "Où elle s'exécute",
  'sso.apps.col.redirect': 'Revient à',
  'sso.apps.runsPublic': 'Navigateur ou mobile (PKCE)',
  'sso.apps.runsConfidential': 'Serveur propre (avec secret)',
  'sso.apps.rotate': 'Nouveau secret',
  'sso.apps.rotateAria': 'Générer un nouveau secret pour {name}',
  'sso.apps.deleteTitle': "Supprimer l'application",
  'sso.apps.deleteBody':
    "{name} ne pourra plus se connecter avec Sytue, avec effet immédiat, et les personnes connectées devront entrer autrement. Rien n'est supprimé dans l'application ; vous pouvez l'enregistrer à nouveau quand vous voulez (avec de nouvelles valeurs).",
  // SP SAML : applications tierces pour lesquelles Sytue ID est l'IdP.
  'sso.saml.title': 'Applications qui se connectent avec Sytue via SAML',
  'sso.saml.description':
    "Sytue ID est le fournisseur d'identité de ces applications. Elles apparaissent ici lorsque vous activez une app du catalogue ou en ajoutez une manuellement, et vous pouvez en désactiver une sans perdre sa configuration.",
  'sso.saml.caption': 'Applications qui se connectent avec Sytue via SAML',
  'sso.saml.col.app': 'Application',
  'sso.saml.col.acs': 'Envoie la réponse à',
  'sso.saml.emptyTitle': "Aucune application n'utilise encore Sytue comme fournisseur SAML",
  'sso.saml.emptyDescription':
    "Activez une application du catalogue, ou ajoutez-la manuellement si elle n'y est pas, et elle apparaîtra ici, prête à être désactivée ou supprimée.",
  'sso.saml.incomplete': 'Incomplète',
  'sso.saml.details': 'Données de connexion',
  'sso.saml.detailsAria': 'Données de connexion de {name}',
  'sso.saml.detailsBody':
    "Collez ces valeurs dans {name} pour qu'elle fasse confiance à Sytue ID. Elles sont identiques pour toutes les applications de votre organisation.",
  'sso.saml.entityId': "Fournisseur d'identité (entity ID)",
  'sso.saml.metadataUrl': 'URL des métadonnées',
  'sso.saml.ssoUrl': 'URL de connexion (SSO)',
  'sso.saml.sloUrl': 'URL de déconnexion (SLO)',
  'sso.saml.initiateUrl': 'Démarrer depuis Sytue',
  'sso.saml.deleteTitle': "Supprimer l'application",
  'sso.saml.deleteBody':
    "{name} ne pourra plus se connecter avec Sytue, avec effet immédiat. Rien n'est supprimé dans l'application, mais vous devrez l'enregistrer à nouveau pour lui rendre l'accès.",
  'sso.saml.toast.toggleFailed': "Impossible de changer l'état",
  'sso.saml.toast.deleted': 'Application supprimée',
  'sso.saml.register': 'Ajouter une application SAML',
  'sso.saml.wizardDescription':
    "Pour une application qui parle SAML et n'est pas dans le catalogue : Sytue ID y connectera les personnes.",
  'sso.saml.emptyAction': 'Ajouter une application SAML',
  'wizard.saml.step.app': 'Application',
  'wizard.saml.step.identity': 'Identité',
  'wizard.saml.step.review': 'Vérification',
  'wizard.saml.step.done': 'Terminé',
  'wizard.saml.app.heading': 'Quelle application, et où Sytue envoie-t-il la connexion ?',
  'wizard.saml.app.description':
    "Copiez ces valeurs depuis les réglages SAML de l'application. Elles s'appellent généralement « Entity ID » et « ACS URL ».",
  'wizard.saml.app.nameLabel': 'Nom',
  'wizard.saml.app.namePlaceholder': 'Outil de notes de frais',
  'wizard.saml.app.nameHint': 'Comment votre équipe la reconnaîtra dans cette liste.',
  'wizard.saml.app.entityIdLabel': "Entity ID de l'application",
  'wizard.saml.app.entityIdHint':
    "L'application s'identifie avec. C'est souvent une URL, mais pas forcément.",
  'wizard.saml.app.acsLabel': 'URL de l’Assertion Consumer Service (ACS)',
  'wizard.saml.app.acsHint': 'Là où Sytue ID envoie la réponse signée. Elle doit être en https.',
  'wizard.saml.app.whereTitle': 'Où trouver ces valeurs ?',
  'wizard.saml.app.whereBody':
    "Dans l'application, cherchez ses réglages d'authentification unique ou SAML. Si elle propose un fichier de métadonnées, les deux valeurs s'y trouvent : l'attribut entityID et l'emplacement d'AssertionConsumerService.",
  'wizard.saml.identity.heading': "Ce que l'application reçoit sur chaque personne",
  'wizard.saml.identity.description':
    "Sytue ID envoie qui est la personne (le NameID) et trois attributs. Utilisez les noms qu'attend l'application.",
  'wizard.saml.identity.nameIdLabel': 'Comment la personne est identifiée (NameID)',
  'wizard.saml.identity.nameIdHint':
    "L'adresse e-mail est ce qu'attendent la plupart des applications. N'en choisissez une autre que si l'application le demande.",
  'wizard.saml.nameId.email': 'Adresse e-mail',
  'wizard.saml.nameId.persistent': "Identifiant persistant (ne change pas si l'e-mail change)",
  'wizard.saml.nameId.transient': 'Identifiant temporaire (différent à chaque connexion)',
  'wizard.saml.nameId.unspecified': 'Non spécifié',
  'wizard.saml.identity.attrsLegend': 'Noms des attributs',
  'wizard.saml.identity.attrsHint':
    "Laissez un champ vide pour envoyer l'attribut sous son nom par défaut (email, name, groups).",
  'wizard.saml.attr.email': 'E-mail',
  'wizard.saml.attr.name': 'Nom complet',
  'wizard.saml.attr.groups': 'Groupes',
  'wizard.saml.identity.certLabel': "Certificat de l'application (facultatif)",
  'wizard.saml.identity.certHint':
    "Collez-le au format PEM si l'application signe ses requêtes. Uniquement le certificat : jamais sa clé privée.",
  'wizard.saml.identity.advanced': 'Connexion lancée depuis Sytue',
  'wizard.saml.identity.idpInitiatedLabel':
    "Autoriser la connexion depuis Sytue (initiée par l'IdP)",
  'wizard.saml.identity.idpInitiatedHint':
    "Les personnes pourront ouvrir l'application directement depuis Sytue, sans y aller d'abord. Ne l'activez que si l'application le prend en charge.",
  'wizard.saml.identity.relayStateLabel': "Page à ouvrir dans l'application (RelayState)",
  'wizard.saml.identity.relayStateHint':
    "Facultatif. Où l'application emmène la personne après une connexion depuis Sytue.",
  'wizard.saml.err.nameRequired': 'Donnez-lui un nom.',
  'wizard.saml.err.entityIdRequired':
    "L'entity ID est obligatoire : sans lui, Sytue ID ne reconnaît pas l'application.",
  'wizard.saml.err.entityIdSpaces':
    "Un entity ID ne contient pas d'espaces : vérifiez que vous l'avez copié en entier.",
  'wizard.saml.err.acsRequired':
    "L'URL de l'ACS est obligatoire : c'est là que Sytue ID envoie la connexion.",
  'wizard.saml.err.acsNotUrl':
    "Ce n'est pas une URL complète : elle doit commencer par https:// et ne pas contenir de #.",
  'wizard.saml.err.acsInsecure':
    "La réponse contient l'identité de la personne : l'URL de l'ACS doit être en https.",
  'wizard.saml.err.certPrivateKey':
    "C'est une clé privée, pas un certificat. Ne la collez pas ici : tout le monde dans la console pourrait la voir. Collez le bloc qui commence par -----BEGIN CERTIFICATE-----.",
  'wizard.saml.err.certNotPem':
    'Collez le certificat au format PEM, de -----BEGIN CERTIFICATE----- à -----END CERTIFICATE-----.',
  'wizard.saml.err.certTooLarge':
    "Le certificat est trop volumineux. Collez uniquement le certificat de l'application.",
  'wizard.saml.err.nameIdUnknown': "Choisissez l'un des formats de la liste.",
  'wizard.saml.err.attrSpaces': "Les noms d'attribut ne contiennent pas d'espaces.",
  'wizard.saml.summary.app': 'Application',
  'wizard.saml.summary.entityId': 'Entity ID',
  'wizard.saml.summary.acs': 'Envoie la réponse à',
  'wizard.saml.summary.nameId': 'Identifiée par',
  'wizard.saml.summary.attrs': 'Attributs',
  'wizard.saml.summary.cert': "Certificat de l'application",
  'wizard.saml.summary.certYes': 'Ajouté',
  'wizard.saml.summary.certNo': 'Aucun',
  'wizard.saml.summary.idpInitiated': 'Connexion depuis Sytue',
  'wizard.saml.summary.yes': 'Autorisée',
  'wizard.saml.summary.no': 'Non autorisée',
  'wizard.saml.review.heading': "Vérifiez avant de l'ajouter",
  'wizard.saml.review.description':
    "Sytue ID enverra ceci à l'application chaque fois qu'une personne de votre organisation s'y connecte.",
  'wizard.saml.review.submit': "Ajouter l'application",
  'wizard.saml.review.enabledTitle': 'Elle démarre activée',
  'wizard.saml.review.enabledBody':
    "Les personnes de votre organisation pourront se connecter dès que l'application fera confiance à Sytue ID. Vous pouvez la désactiver depuis la liste à tout moment.",
  'wizard.saml.toast.saveFailed': "L'application n'a pas été ajoutée",
  'wizard.saml.fix.badRequest':
    "Sytue ID n'a pas accepté les données. Vérifiez le certificat : il doit s'agir d'un certificat X.509 valide.",
  'wizard.saml.fix.conflict':
    'Une application avec cet entity ID est déjà enregistrée. Utilisez-la, ou vérifiez que vous avez copié la bonne valeur.',
  'wizard.saml.fix.forbidden':
    "Vous avez besoin de l'autorisation de gérer les applications dans cette organisation.",
  'wizard.saml.fix.idpDown': 'Sytue ID ne répond pas. Réessayez dans un instant.',
  'wizard.saml.fix.generic': "Quelque chose s'est mal passé. Réessayez.",
  'wizard.saml.done.heading': '{name} est ajoutée',
  'wizard.saml.done.fallbackName': "L'application",
  'wizard.saml.done.pasteTitle': "Collez maintenant ceci dans l'application",
  'wizard.saml.done.pasteBody':
    "Si l'application accepte une URL de métadonnées, cela lui suffit. Sinon, copiez les autres valeurs une à une. Vous pouvez les revoir depuis la liste.",
  'wizard.saml.done.nextTitle': 'Étapes suivantes',
  'wizard.saml.done.step1Title': "Faites confiance à Sytue ID dans l'application",
  'wizard.saml.done.step1Body':
    "Collez l'URL de métadonnées, ou l'entity ID, l'URL de connexion et celle de déconnexion, dans ses réglages SAML.",
  'wizard.saml.done.step2Title': 'Essayez de vous connecter',
  'wizard.saml.done.step2Body':
    "Ouvrez l'application dans une fenêtre privée et choisissez la connexion SAML. En cas d'échec, vérifiez d'abord l'entity ID et l'URL de l'ACS.",
  'wizard.saml.done.back': "Retour à l'authentification unique",
  'sso.secret.title': 'Copiez le secret maintenant',
  'sso.secret.body':
    "Voici le nouveau secret de {name}. Le précédent nʼest plus valable : collez celui-ci dans l'application au plus vite. Nous ne pourrons plus vous le montrer.",
  'sso.secret.label': 'Secret client',
  'sso.secret.copyFailed': 'Copie impossible',
  'sso.secret.copyFailedHint': 'Sélectionnez-le et copiez-le à la main.',
  'sso.secret.done': 'Je l’ai copié',
  'sso.toast.testOk': 'Tout est correct',
  'sso.toast.testOkSaml': 'Les valeurs de votre fournisseur sont valides.',
  'sso.toast.testOkOidc': 'Votre fournisseur a répondu.',
  'sso.toast.testOkOidcPkce': 'Votre fournisseur a répondu (avec PKCE, le mode le plus sûr).',
  'sso.toast.testFailed': "Nous n'avons pas pu le vérifier",
  'sso.toast.testBadSaml':
    "Vérifiez l'Entity ID, l'URL de connexion (https) et le certificat. Modifiez-le pour corriger.",
  'sso.toast.testBadOidc':
    "L'adresse du fournisseur ne renvoie pas sa configuration. Modifiez-le et vérifiez-la.",
  'sso.toast.idpDown': 'Sytue ID ne répond pas pour le moment. Réessayez dans une minute.',
  'sso.toast.providerDeleted': 'Fournisseur supprimé',
  'sso.toast.deleteFailed': 'Suppression impossible',
  'sso.toast.rotateFailed': 'Impossible de générer un nouveau secret',
  'sso.toast.rotateFailedHint': '{name} conserve celui qu’elle avait.',
  'sso.toast.appDeleted': 'Application supprimée',
  'sso.toast.appDeletedHint': '{name} ne peut plus se connecter avec Sytue.',

  // --- Habilitations personnalisées et droits délégables --------------------
  'roles.subtitle':
    'Habilitations personnalisées avec des droits fins (administration déléguée). Attribuez-les à des personnes pour déléguer des tâches précises sans donner un accès total.',
  'roles.offline':
    'Aucune connexion à Sytue ID : impossible de charger ou de modifier les habilitations.',
  'roles.searchPlaceholder': 'Rechercher une habilitation',
  'roles.create': 'Créer une habilitation',
  'roles.delete': "Supprimer l'habilitation",
  'roles.permissions': 'Droits',
  'roles.notDelegable':
    "La gestion des habilitations est réservée à la propriété et à l'administration (non délégable).",
  'roles.empty.title': "Pas encore d'habilitations",
  'roles.empty.description':
    'Créez une habilitation (par exemple « Help Desk ») pour déléguer des tâches précises sans accorder un accès total.',
  'roles.noResults': 'Aucune habilitation ne correspond',
  'roles.noResultsHint': 'Essayez un autre texte de recherche.',
  'roles.openAria': "Ouvrir l'habilitation {name}",
  'roles.noPermissions': 'Aucun droit',
  'roles.namePlaceholder': 'p. ex. Help Desk',
  'roles.fallbackTitle': 'Habilitation',
  'roles.saveChanges': 'Enregistrer les modifications',
  'roles.discard': 'Abandonner',
  'roles.assigned': 'Titulaires',
  'roles.noAssignees': "Cette habilitation n'est encore attribuée à personne.",
  'roles.unassignAria': "Retirer l'habilitation à {name}",
  'roles.assignTo': 'Attribuer à une personne',
  'roles.assignPlaceholder': "Rechercher une personne de l'organisation",
  'roles.noCandidates': 'Personne de disponible ne correspond.',
  'roles.assignHint': "Saisissez du texte pour chercher parmi les personnes de l'organisation.",
  'roles.deleteConfirm':
    "Supprimer l'habilitation « {name} » ? Elle sera retirée à tous ses titulaires, qui perdront ces droits. Action irréversible.",
  'roles.toast.membersFailed': 'Impossible de charger les titulaires',
  'roles.toast.created': 'Habilitation créée',
  'roles.toast.createdHint': '« {name} » existe désormais.',
  'roles.toast.createFailed': "Impossible de créer l'habilitation",
  'roles.toast.nameTaken': 'Une habilitation porte déjà ce nom.',
  'roles.toast.checkNameAndPerms': 'Vérifiez le nom et les droits sélectionnés.',
  'roles.toast.checkPerms': 'Vérifiez les droits sélectionnés.',
  'roles.toast.updated': 'Habilitation mise à jour',
  'roles.toast.assignFailed': "Impossible d'attribuer",
  'roles.toast.alreadyAssigned': "Cette personne possède déjà l'habilitation.",
  'roles.toast.unassignFailed': "Impossible de retirer l'habilitation",
  'roles.toast.deleted': 'Habilitation supprimée',
  'roles.toast.deletedHint': '« {name} » n’existe plus.',
  'roles.toast.deleteFailed': "Impossible de supprimer l'habilitation",
  'roles.listTitle': 'Rôles de l’organisation',
  'roles.listDescription':
    'Ouvrez un rôle pour modifier ses autorisations ou les personnes qui le détiennent.',
  'roles.wizard.description':
    'Trois questions : son nom, ce qu’il permet et une vérification avant de le créer.',
  'roles.wizard.step.name': 'Nom',
  'roles.wizard.step.permissions': 'Autorisations',
  'roles.wizard.step.review': 'Vérifier',
  'roles.wizard.step.done': 'Terminé',
  'roles.wizard.name.heading': 'Comment s’appelle le rôle ?',
  'roles.wizard.name.description': 'Nommez-le d’après la tâche, pas d’après une personne.',
  'roles.wizard.name.hint': 'Il doit être unique dans l’organisation. Vous pourrez le renommer.',
  'roles.wizard.permissions.heading': 'Que peuvent faire les personnes qui ont ce rôle ?',
  'roles.wizard.permissions.description':
    'N’accordez que le nécessaire. Propriétaires et administrateurs ont déjà tout.',
  'roles.wizard.permissions.noneTitle': 'Aucune autorisation choisie',
  'roles.wizard.permissions.noneBody':
    'Le rôle peut être créé, mais il ne permettra rien tant que vous n’ajoutez pas d’autorisation.',
  'roles.wizard.review.heading': 'Vérifiez le rôle avant de le créer',
  'roles.wizard.review.description':
    'Personne ne reçoit ces autorisations avant que vous n’attribuiez le rôle.',
  'roles.wizard.review.noteTitle': 'Ensuite : attribuez-le',
  'roles.wizard.review.noteBody': 'Une fois créé, vous pourrez l’attribuer tout de suite.',
  'roles.wizard.done.heading': 'Rôle créé',
  'roles.wizard.done.body':
    'Il existe, mais personne ne l’a encore. Attribuez-le pour donner ses autorisations.',
  'roles.wizard.done.assign': 'Attribuer à des personnes',
  'roles.wizard.done.back': 'Retour aux rôles',
  'perm.usersManage': 'Gérer les comptes',
  'perm.usersManageHint':
    'Création/suppression, rôle, réinitialisation du mot de passe et de la MFA, sessions.',
  'perm.usersRead': 'Voir les comptes',
  'perm.usersReadHint': 'Annuaire et sessions (lecture seule).',
  'perm.groupsManage': 'Gérer les groupes',
  'perm.groupsManageHint': "Groupes de l'organisation et leur composition.",
  'perm.ssoManage': "Gérer l'authentification unique",
  'perm.ssoManageHint': 'Fournisseurs de connexion (OIDC/SAML).',
  'perm.accessManage': 'Accès conditionnel',
  'perm.accessManageHint': 'Règles évaluées à la connexion.',
  'perm.appsManage': 'Intégrations',
  'perm.appsManageHint': 'Applications tierces (SAML/OIDC sortants, DCR).',
  'perm.auditView': "Voir l'audit",
  'perm.auditViewHint': "Journal d'audit de l'organisation.",
  'perm.billingManage': 'Facturation',
  'perm.billingManageHint': "Facturation de l'organisation.",

  // --- Accès privilégié (PIM) -----------------------------------------------
  'pim.subtitle':
    "Élévation de privilèges juste-à-temps (PIM). Les personnes éligibles activent une habilitation pour une fenêtre limitée, avec une justification et — le cas échéant — une approbation. Elle n'accorde des droits que pendant qu'elle est active.",
  'pim.offline':
    "Aucune connexion à Sytue ID : impossible de charger ou de gérer l'accès privilégié.",
  'pim.status.pending': 'En attente',
  'pim.status.active': 'Active',
  'pim.status.revoked': 'Révoquée',
  'pim.status.denied': 'Refusée',
  'pim.status.expired': 'Expirée',
  'pim.tab.me': 'Mon accès',
  'pim.tab.admin': 'Administration',
  'pim.me.eligibleTitle': 'Habilitations que je peux activer',
  'pim.me.emptyTitle': "Vous n'êtes éligible à aucune habilitation",
  'pim.me.emptyDescription':
    'Dès que l’administration vous déclare éligible, vous pourrez élever vos privilèges ici pour une fenêtre limitée.',
  'pim.me.activationsTitle': 'Mes activations',
  'pim.me.noActivations': "Vous n'avez encore activé aucune habilitation.",
  'pim.requiresApproval': 'Approbation requise',
  'pim.directActivation': 'Activation directe',
  'pim.withApproval': 'avec approbation',
  'pim.directActivationShort': 'activation directe',
  'pim.maxDuration': 'max. {minutes} min',
  'pim.minutes': '{minutes} min',
  'pim.minutesLeft': 'il reste ~{minutes} min',
  'pim.expiresAt': 'Expire {when}',
  'pim.activate': 'Activer',
  'pim.request': 'Demander',
  'pim.deactivate': 'Désactiver',
  'pim.approve': 'Approuver',
  'pim.deny': 'Refuser',
  'pim.noJustification': 'sans justification',
  'pim.admin.pendingTitle': 'Demandes en attente',
  'pim.admin.noPending': "Aucune demande n'attend d'approbation.",
  'pim.admin.activeTitle': 'Activations en cours',
  'pim.admin.noActive': "Aucune habilitation privilégiée n'est active en ce moment.",
  'pim.admin.eligibilitiesTitle': 'Éligibilités',
  'pim.admin.newEligibility': 'Nouvelle éligibilité',
  'pim.admin.emptyTitle': "Pas encore d'éligibilités",
  'pim.admin.emptyDescription':
    'Déclarez une personne éligible à une habilitation (par exemple « Help Desk » ou administration) et elle pourra élever ses privilèges juste-à-temps, avec ou sans approbation.',
  'pim.removeEligibilityAria': "Retirer l'éligibilité de {user} pour {role}",
  'pim.activateTitle': 'Activer « {name} »',
  'pim.activateFallbackTitle': 'Activer une habilitation',
  'pim.approvalNotice':
    "Cette habilitation exige une approbation : elle restera en attente jusqu'à ce que l’administration l'accorde.",
  'pim.justification': 'Justification',
  'pim.justificationPlaceholder': "Motif de l'élévation (il est audité)",
  'pim.durationLabel': 'Durée (minutes)',
  'pim.durationHelp': 'Au maximum {minutes} min pour cette habilitation.',
  'pim.newElig.user': 'Personne',
  'pim.newElig.selectUser': 'Choisissez une personne…',
  'pim.newElig.role': 'Habilitation',
  'pim.newElig.customRoles': 'Habilitations personnalisées',
  'pim.newElig.builtinRoles': 'Rôles intégrés',
  'pim.newElig.builtinAdmin': 'admin (superutilisateur)',
  'pim.newElig.builtinOwner': 'owner (superutilisateur)',
  'pim.newElig.maxLabel': 'Durée maximale (minutes)',
  'pim.newElig.maxHelp': 'Fenêtre maximale de chaque activation (1–1440).',
  'pim.newElig.submit': "Créer l'éligibilité",
  'pim.wizard.description': 'Choisissez qui, pour quel rôle et selon quelles règles.',
  'pim.wizard.step.who': 'Qui',
  'pim.wizard.step.role': 'Rôle',
  'pim.wizard.step.rules': 'Règles',
  'pim.wizard.step.review': 'Vérifier',
  'pim.wizard.step.done': 'Terminé',
  'pim.wizard.who.heading': 'Qui pourra s’élever ?',
  'pim.wizard.who.description':
    'L’éligibilité ne donne rien en soi : la personne doit activer le rôle au besoin.',
  'pim.wizard.who.hint': 'Seules les personnes de cette organisation apparaissent.',
  'pim.wizard.role.heading': 'Quel rôle pourra-t-elle activer ?',
  'pim.wizard.role.description': 'Préférez un rôle personnalisé limité au nécessaire.',
  'pim.wizard.role.noCustom': 'Aucun rôle personnalisé pour l’instant. Créez-en dans Rôles.',
  'pim.wizard.role.builtinBody': 'Contrôle total de l’organisation tant qu’il est actif.',
  'pim.wizard.role.builtinWarnTitle': 'C’est un rôle de super-utilisateur',
  'pim.wizard.role.builtinWarnBody':
    'Qui l’active pourra tout modifier, y compris les autres administrateurs. Envisagez d’exiger une approbation.',
  'pim.wizard.rules.heading': 'Comment pourra-t-elle l’activer ?',
  'pim.wizard.rules.description': 'Chaque activation demande un motif et expire d’elle-même.',
  'pim.wizard.rules.directBody': 'Le rôle s’active dès qu’un motif est donné.',
  'pim.wizard.rules.approvalBody': 'L’administration doit d’abord approuver chaque demande.',
  'pim.wizard.review.activation': 'Activation',
  'pim.wizard.review.heading': 'Vérifiez l’éligibilité avant de la créer',
  'pim.wizard.review.description': 'Vous pourrez la retirer à tout moment depuis la liste.',
  'pim.wizard.review.noteTitle': 'Tout est enregistré',
  'pim.wizard.review.noteBody':
    'Chaque activation, avec son motif et sa durée, est consignée dans l’audit.',
  'pim.wizard.done.heading': 'Éligibilité créée',
  'pim.wizard.done.bodyDirect': 'La personne peut désormais activer le rôle depuis « Mon accès ».',
  'pim.wizard.done.bodyApproval':
    'La personne peut demander le rôle depuis « Mon accès » ; les demandes apparaîtront ici.',
  'pim.wizard.done.back': 'Retour à l’accès privilégié',
  'pim.toast.requested': 'Demande envoyée',
  'pim.toast.requestedHint': 'L’administration doit l’approuver.',
  'pim.toast.activated': 'Habilitation activée',
  'pim.toast.activatedHint': 'Valable pendant {minutes} min.',
  'pim.toast.activateFailed': 'Activation impossible',
  'pim.toast.notEligible': "Vous n'êtes plus éligible à cette habilitation.",
  'pim.toast.checkDuration': 'Vérifiez la durée (elle dépasse le maximum) et la justification.',
  'pim.toast.deactivated': 'Habilitation désactivée',
  'pim.toast.deactivateFailed': 'Désactivation impossible',
  'pim.toast.approved': 'Demande approuvée',
  'pim.toast.denied': 'Demande refusée',
  'pim.toast.decideFailed': 'Opération impossible',
  'pim.toast.eligCreated': 'Éligibilité créée',
  'pim.toast.eligCreateFailed': 'Création impossible',
  'pim.toast.eligDuplicate': 'Cette personne est déjà éligible à cette habilitation.',
  'pim.toast.eligCheckFields': "Vérifiez la personne, l'habilitation et la durée maximale.",
  'pim.toast.eligRemoved': 'Éligibilité retirée',
  'pim.toast.eligRemoveFailed': 'Retrait impossible',

  // --- Groupes et règles d'appartenance dynamique ---------------------------
  'groups.subtitle':
    "Groupes de l'organisation dans Sytue ID. Ils régissent le partage par groupe de Sytue Drive.",
  'groups.offline':
    'Aucune connexion à Sytue ID : des données dʼexemple sont affichées. Les modifications ne seront pas enregistrées.',
  'groups.searchPlaceholder': 'Rechercher un groupe',
  'groups.create': 'Créer un groupe',
  'groups.delete': 'Supprimer le groupe',
  'groups.fallbackTitle': 'Groupe',
  'groups.empty.title': 'Pas encore de groupes',
  'groups.empty.description':
    "Créez un groupe pour organiser les personnes de l'organisation et partager des ressources par groupe.",
  'groups.noResults': 'Aucun groupe ne correspond',
  'groups.openAria': 'Ouvrir le groupe {name}',
  'groups.dynamic': 'Dynamique',
  'groups.noDescription': 'Sans description',
  'groups.description': 'Description',
  'groups.namePlaceholder': 'p. ex. Ingénierie',
  'groups.wizard.step.type': 'Type',
  'groups.wizard.step.name': 'Nom',
  'groups.wizard.step.members': 'Membres',
  'groups.wizard.step.rule': 'Règle',
  'groups.wizard.step.preview': 'Qui entre',
  'groups.wizard.step.review': 'Vérification',
  'groups.wizard.step.done': 'Terminé',
  'groups.wizard.type.heading': 'Comment les personnes entrent-elles dans ce groupe ?',
  'groups.wizard.type.description':
    'Choisissez comment l’appartenance est tenue à jour. Un groupe manuel peut devenir dynamique plus tard.',
  'groups.wizard.type.label': 'Type de groupe',
  'groups.wizard.type.manual': 'Je choisis les personnes',
  'groups.wizard.type.manualBody':
    'Vous ajoutez et retirez les membres à la main. Idéal pour les équipes projet et les comités.',
  'groups.wizard.type.dynamic': 'Elles entrent seules selon leurs données',
  'groups.wizard.type.dynamicBody':
    'Une règle sur le service, la fonction, le site, l’e-mail ou le nom décide qui en fait partie, et Sytue ID la tient à jour.',
  'groups.wizard.name.heading': 'Comment s’appelle le groupe ?',
  'groups.wizard.name.description':
    'C’est le nom affiché lors du partage de fichiers ou de l’attribution d’accès.',
  'groups.wizard.name.hint': 'Il doit être unique dans l’organisation.',
  'groups.wizard.name.descHint': 'Une ligne sur l’objet du groupe.',
  'groups.wizard.members.heading': 'Qui fait partie du groupe ?',
  'groups.wizard.members.description':
    'Cherchez dans l’annuaire et ajoutez des personnes. Vous pouvez le laisser vide et les ajouter plus tard.',
  'groups.wizard.members.candidates': 'Personnes que vous pouvez ajouter',
  'groups.wizard.members.addAria': 'Ajouter {name}',
  'groups.wizard.members.removeAria': 'Retirer {name}',
  'groups.wizard.members.chosen': {
    one: '{count} personne choisie',
    other: '{count} personnes choisies',
  },
  'groups.wizard.members.optional': 'Personne n’est encore choisi. Le groupe peut commencer vide.',
  'groups.wizard.rule.heading': 'Qui doit entrer ?',
  'groups.wizard.rule.incomplete':
    'Chaque condition doit avoir une valeur avant de voir qui entre.',
  'groups.wizard.rule.previewNext': 'Voir qui entre',
  'groups.wizard.preview.heading': 'Voici qui entrerait',
  'groups.wizard.preview.description':
    'Rien n’a encore été créé. Si ce n’est pas ce que vous attendiez, revenez en arrière pour ajuster.',
  'groups.wizard.preview.count': {
    one: '{count} personne entrerait :',
    other: '{count} personnes entreraient :',
  },
  'groups.wizard.preview.more': { one: '…et {count} autre.', other: '…et {count} autres.' },
  'groups.wizard.preview.failed': 'Impossible de vérifier qui entrerait',
  'groups.wizard.preview.nobodyManual': 'Vous n’avez choisi personne',
  'groups.wizard.preview.nobodyManualBody':
    'Le groupe sera créé vide ; vous pourrez ajouter des membres depuis son détail.',
  'groups.wizard.preview.nobodyRuleBody':
    'Le groupe sera créé vide et se remplira dès que les données de quelqu’un correspondront.',
  'groups.wizard.review.heading': 'Vérifiez avant de créer',
  'groups.wizard.review.description': 'Le groupe n’est créé que lorsque vous confirmez.',
  'groups.wizard.review.type': 'Type',
  'groups.wizard.review.manual': 'Manuel',
  'groups.wizard.review.rule': 'La règle en une phrase',
  'groups.wizard.done.heading': 'Groupe créé',
  'groups.wizard.done.open': 'Ouvrir le groupe',
  'groups.wizard.done.another': 'En créer un autre',
  'groups.wizard.done.someFailed': {
    one: 'Impossible d’ajouter {count} personne',
    other: 'Impossible d’ajouter {count} personnes',
  },
  'groups.wizard.done.someFailedBody': 'Ajoutez-les depuis le détail du groupe.',
  'groups.sentence.rule': 'Les personnes entrent si {clauses}.',
  'groups.sentence.empty': 'La règle n’a encore aucune condition avec une valeur.',
  'groups.sentence.quoted': '« {value} »',
  'groups.sentence.attr.department': 'leur service',
  'groups.sentence.attr.title': 'leur fonction',
  'groups.sentence.attr.location': 'leur site',
  'groups.sentence.attr.email': 'leur e-mail',
  'groups.sentence.attr.name': 'leur nom',
  'groups.sentence.op.eq': '{attr} est {value}',
  'groups.sentence.op.ne': '{attr} n’est pas {value}',
  'groups.sentence.op.contains': '{attr} contient {value}',
  'groups.sentence.op.startsWith': '{attr} commence par {value}',
  'groups.sentence.op.in': '{attr} est {value}',
  'groups.dynamicHelp':
    "L'appartenance est calculée à partir des attributs de chaque compte (service, fonction, site…). Personne n’est ajouté à la main.",
  'groups.ruleMembership': 'Appartenance par règle',
  'groups.ruleMembershipHelp':
    "L'appartenance est calculée par cette règle à partir des attributs de chaque compte.",
  'groups.convertSwitch': 'Transformer en groupe dynamique (appartenance par règle)',
  'groups.convertWarning':
    'En enregistrant la règle, ce groupe devient dynamique et les personnes qui en font partie sont remplacées par celles que dicte la règle.',
  'groups.saveRule': 'Enregistrer la règle',
  'groups.convert': 'Transformer en dynamique',
  'groups.recompute': 'Recalculer maintenant',
  'groups.recomputeAll': 'Tout recalculer',
  'groups.recomputeHelp':
    "L'appartenance se met à jour toute seule quand les attributs du compte changent (y compris la synchronisation SCIM depuis votre annuaire). Recalculez si vous voulez la vérifier tout de suite.",
  'groups.members': 'Personnes',
  'groups.computedMembers': 'Personnes calculées',
  'groups.noMembers': 'Le groupe ne contient encore personne.',
  'groups.noRuleMatches': 'Personne ne satisfait encore la règle.',
  'groups.removeMemberAria': 'Retirer {name} du groupe',
  'groups.addMember': 'Ajouter une personne',
  'groups.deleteConfirm':
    'Supprimer le groupe « {name} » ? Toutes les personnes qui en font partie en seront retirées et le partage par groupe associé sera perdu. Action irréversible.',
  'groups.rule.include': 'Inclure qui satisfait',
  'groups.rule.matchAll': 'TOUTES les conditions',
  'groups.rule.matchAny': 'AU MOINS une condition',
  'groups.rule.attribute': 'Attribut',
  'groups.rule.operator': 'Opérateur',
  'groups.rule.value': 'valeur',
  'groups.rule.valueListHint': 'valeur1, valeur2, …',
  'groups.rule.removeCondition': 'Retirer la condition',
  'groups.rule.addCondition': 'Ajouter une condition',
  'groups.rule.preview': 'Voir qui correspondrait',
  'groups.rule.previewNone': 'Personne ne correspond.',
  'groups.rule.previewCount': {
    one: '{count} personne correspondrait.',
    other: '{count} personnes correspondraient.',
  },
  'groups.toast.membersFailed': 'Impossible de charger la liste des personnes',
  'groups.toast.sampleData': "Aucune connexion à Sytue ID : affichage de données d'exemple.",
  'groups.toast.previewFailed': 'Prévisualisation impossible',
  'groups.toast.previewFailedHint': 'Vérifiez que chaque condition a une valeur.',
  'groups.toast.created': 'Groupe créé',
  'groups.toast.dynamicCreated': 'Groupe dynamique créé',
  'groups.toast.createdHint': '« {name} » existe désormais.',
  'groups.toast.createFailed': 'Impossible de créer le groupe',
  'groups.toast.nameTaken': 'Un groupe porte déjà ce nom.',
  'groups.toast.checkName': 'Vérifiez le nom et réessayez.',
  'groups.toast.updated': 'Groupe mis à jour',
  'groups.toast.alreadyUpToDate': "L'appartenance était déjà à jour",
  'groups.toast.recomputed': 'Appartenance recalculée',
  'groups.toast.recomputedSame': {
    one: '{count} personne selon la règle.',
    other: '{count} personnes selon la règle.',
  },
  'groups.toast.recomputedAdded': { one: '{count} ajout', other: '{count} ajouts' },
  'groups.toast.recomputedRemoved': { one: '{count} retrait', other: '{count} retraits' },
  'groups.toast.recomputedAllGroups': {
    one: '{count} groupe dynamique',
    other: '{count} groupes dynamiques',
  },
  'groups.toast.recomputeFailed': 'Recalcul impossible',
  'groups.toast.ruleSaved': 'Règle enregistrée',
  'groups.toast.ruleSavedHint': 'Appartenance recalculée.',
  'groups.toast.ruleSaveFailed': "Impossible d'enregistrer la règle",
  'groups.toast.ruleInvalid': "La règle n'est pas valide : vérifiez les conditions et les valeurs.",
  'groups.toast.addFailed': 'Ajout impossible',
  'groups.toast.alreadyMember': 'Cette personne fait déjà partie du groupe.',
  'groups.toast.removeMemberFailed': 'Impossible de retirer la personne',
  'groups.toast.deleted': 'Groupe supprimé',
  'groups.toast.deletedHint': '« {name} » n’existe plus.',
  'groups.toast.deleteFailed': 'Impossible de supprimer le groupe',
  'rule.attr.department': 'Service',
  'rule.attr.title': 'Fonction',
  'rule.attr.location': 'Site',
  'rule.attr.email': 'E-mail',
  'rule.attr.name': 'Nom',
  'rule.op.eq': 'est égal à',
  'rule.op.ne': "n'est pas",
  'rule.op.contains': 'contient',
  'rule.op.startsWith': 'commence par',
  'rule.op.in': 'est dans (liste)',

  // --- Gouvernance (politique de sortie) ------------------------------------
  'gov.subtitle':
    "Contrôlez ce que vos intégrations peuvent envoyer à l'extérieur. Chaque appel à un service tiers passe par ici, est enregistré et ne peut pas être contourné.",
  'gov.offlineTitle': "Impossible de joindre la passerelle d'intégrations",
  'gov.offlineBody':
    'Ni les règles ni les journaux ne peuvent être chargés ou modifiés pour le moment. Réessayez dans quelques minutes.',
  'gov.tab.rules': 'Règles',
  'gov.tab.egress': 'Journal des sorties',
  'gov.tab.decisions': 'Décisions',
  'gov.badge.block': 'Bloque',
  'gov.badge.warn': 'Alerte',
  'gov.badge.allow': 'Laisse passer',
  'gov.act.warn': 'La laisser passer, mais vous prévenir',
  'gov.act.warnBody':
    "L'appel part quand même et l'intégration continue de fonctionner, mais il est consigné dans « Décisions ». C'est la façon d'essayer une règle avant de couper quoi que ce soit.",
  'gov.act.warnBadge': 'Le plus sûr pour commencer',
  'gov.act.block': "Bloquer l'appel",
  'gov.act.blockBody':
    "L'appel ne sort pas de Sytue. L'intégration recevra une erreur et cette fonction cessera de marcher. À utiliser quand cette donnée ne doit jamais sortir.",
  'gov.act.allow': 'La laisser passer, tout simplement',
  'gov.act.allowBody':
    "Elle part normalement et aucune décision n'est consignée. Cela sert à faire une exception à une autre règle plus stricte.",
  'gov.field.host': 'Le site appelé',
  'gov.field.hostHelp':
    'Le domaine du service, par exemple api.salesforce.com. Si vous le commencez par un point (.salesforce.com), il couvre tous ses sous-domaines.',
  'gov.field.family': "L'intégration",
  'gov.field.familyHelp':
    'La clé du modèle avec lequel vous avez connecté le service. Utilisez-la quand le domaine précis vous est égal.',
  'gov.field.method': "Le type d'appel",
  'gov.field.methodHelp':
    'GET ne fait que lire ; POST, PUT, PATCH et DELETE écrivent ou suppriment. Laissez vide pour tous.',
  'gov.field.path': "La partie de l'API",
  'gov.field.pathHelp':
    "Le début du chemin, si vous ne visez qu'une partie du service. Laissez vide pour toute l'API.",
  'gov.field.body': 'Un texte dans ce qui est envoyé',
  'gov.field.bodyHelp':
    "Pour les fuites de données : la règle agit si le contenu envoyé contient ce mot. Cela ne peut être inspecté que sur de petits envois, ne l'utilisez donc pas comme seule condition.",
  'gov.cond.any': 'Toute sortie',
  'gov.cond.all': 'tous les appels vers des tiers, sans exception',
  'gov.cond.calls': 'les appels {what}',
  'gov.cond.subdomain': 'vers tout sous-domaine de {host}',
  'gov.cond.host': 'vers {host}',
  'gov.cond.family': "de l'intégration {family}",
  'gov.cond.method': 'avec la méthode {method}',
  'gov.cond.path': 'dont le chemin commence par {path}',
  'gov.cond.body': 'qui envoient « {text} » dans le contenu',
  'gov.suggest.block': 'Bloquer {what}',
  'gov.suggest.warn': 'Alerter sur {what}',
  'gov.suggest.allow': 'Autoriser {what}',
  'gov.impact.allowTitle': 'Cette règle ne peut rien couper',
  'gov.impact.allowBody':
    'Les règles qui laissent passer ne cassent jamais une intégration : elles font seulement exception à une règle plus stricte.',
  'gov.impact.wideTitle': 'Cette règle couperait TOUTES vos intégrations',
  'gov.impact.wideBody':
    'Sans aucune condition, la règle atteint tous les appels vers des tiers : les données cesseraient de se synchroniser et la connexion aux applications reliées échouerait. Revenez à la première étape et précisez au moins le site appelé.',
  'gov.impact.unknownTitle': "Nous ne pouvons pas estimer l'impact",
  'gov.impact.unknownBody':
    'Le journal des sorties est vide : nous ne savons donc pas quelles intégrations seraient touchées. En cas de doute, créez-la en mode alerte et observez-la quelques jours avant de bloquer.',
  'gov.impact.noneTitle': "Rien de ce qui fonctionne aujourd'hui ne serait touché",
  'gov.impact.noneBody': {
    one: '{count} appel enregistré, et il ne correspond pas à cette règle.',
    other: 'Aucun des {count} derniers appels enregistrés ne correspond à cette règle.',
  },
  'gov.impact.blockTitle': {
    one: "Cette règle couperait du trafic en cours d'utilisation ({matched} sur {count} appel)",
    other:
      "Cette règle couperait du trafic en cours d'utilisation ({matched} des {count} derniers appels)",
  },
  'gov.impact.warnTitle': {
    one: 'Cette règle signalerait {matched} sur {count} appel',
    other: 'Cette règle signalerait {matched} des {count} derniers appels',
  },
  'gov.impact.blockBody':
    "Auraient été bloqués : {hosts}. Si l'un d'eux appartient à une intégration en service, cette fonction cessera de marcher dès l'enregistrement. Créez-la d'abord en mode alerte si vous préférez vérifier sans rien casser.",
  'gov.impact.warnBody':
    "Auraient été signalés : {hosts}. Si l'un d'eux appartient à une intégration en service, cette fonction cessera de marcher dès l'enregistrement.",
  'gov.impact.upperBound':
    'Le compte est un maximum : le chemin et le contenu ne peuvent pas être vérifiés depuis le journal.',
  'gov.step.traffic': 'Quel trafic',
  'gov.step.trafficHeading': 'Quels appels doit-elle concerner ?',
  'gov.step.trafficDescription':
    'Ne remplissez que ce dont vous avez besoin : chaque champ laissé vide est un joker. Le plus courant est de restreindre par le site appelé.',
  'gov.step.wideTitle': 'Sans conditions, elle concerne tout',
  'gov.step.wideBody':
    "En l'état, la règle atteint tous les appels vers des tiers de toute l'organisation. C'est ce que l'on veut pour une règle d'alerte générale, mais rarement pour une règle de blocage.",
  'gov.step.willMatch': 'Cette règle examinera',
  'gov.step.action': 'Quoi faire',
  'gov.step.actionHeading': 'Que voulez-vous qu’il arrive à ces appels ?',
  'gov.step.actionDescription': 'Choisissez par la conséquence, pas par le nom technique.',
  'gov.step.orderNote':
    "Les règles sont examinées dans l'ordre. Une règle « laisser passer » placée avant fait exception à celles qui suivent.",
  'gov.step.review': 'Résumé',
  'gov.step.reviewNew': 'Vérifiez et enregistrez la règle',
  'gov.step.reviewEdit': 'Vérifiez les modifications',
  'gov.step.reviewDescription':
    'Nous vérifions dans le journal récent quel trafic réel cette règle toucherait.',
  'gov.step.done': 'Terminé',
  'gov.step.savedChanges': 'Modifications enregistrées',
  'gov.review.affects': 'Ce qu’elle concerne',
  'gov.review.happens': 'Ce qui se passe',
  'gov.review.willApply': "Elle s'applique dès que vous l'enregistrez",
  'gov.review.savedOff': 'Enregistrée sans être appliquée',
  'gov.createRule': 'Créer la règle',
  'gov.newRuleTitle': 'Nouvelle règle de trafic',
  'gov.wizardDescription':
    "Deux questions et un résumé. Avant d'enregistrer, nous vous disons si la règle couperait des appels en cours.",
  'gov.ruleName': 'Nom de la règle',
  'gov.ruleNameHint':
    'C’est ainsi que vous la verrez dans la liste. Si vous laissez vide, nous l’appellerons « {suggested} ».',
  'gov.applyNow': 'Appliquer la règle tout de suite',
  'gov.applyNowOn': 'Elle sera évaluée dès le prochain appel vers un tiers.',
  'gov.applyNowOff':
    "Elle sera enregistrée désactivée : vous pouvez la préparer maintenant et l'activer depuis la liste quand vous voulez.",
  'gov.done.on': 'Elle est déjà évaluée à chaque appel vers un tiers : {what}.',
  'gov.done.off':
    'Elle est enregistrée mais désactivée : activez-la depuis la liste quand vous voulez.',
  'gov.done.checkTitle': 'Vérifiez avant de partir',
  'gov.done.checkBodyBlock':
    "Ouvrez l'onglet « Décisions » un peu plus tard : vous y verrez chaque appel que la règle a bloqué. Si une intégration qui devait continuer à fonctionner apparaît, désactivez la règle depuis la liste et affinez la condition.",
  'gov.done.checkBodyWarn':
    "Ouvrez l'onglet « Décisions » un peu plus tard : vous y verrez chaque appel que la règle a signalé. Si une intégration qui devait continuer à fonctionner apparaît, désactivez la règle depuis la liste et affinez la condition.",
  'gov.done.back': 'Revenir aux règles',
  'gov.rules.title': 'Règles de trafic sortant',
  'gov.rules.description':
    "Elles sont examinées de haut en bas à chaque appel qu'une intégration fait à un service extérieur. Sans règles, tout sort (et reste enregistré).",
  'gov.rules.emptyDescription':
    "Sans règles, toute intégration connectée peut appeler où bon lui semble. La première que l'on crée le plus souvent : alerter quand quelque chose est envoyé à l'extérieur, pour voir le trafic réel avant de bloquer.",
  'gov.rules.emptyAction': 'Créer la première règle',
  'gov.col.action': 'Action',
  'gov.col.rule': 'Règle',
  'gov.col.enabled': 'Active',
  'gov.col.site': 'Site',
  'gov.col.call': 'Appel',
  'gov.col.response': 'Réponse',
  'gov.col.took': 'Durée',
  'gov.col.decision': 'Décision',
  'gov.col.destination': 'Destination',
  'gov.toggleAria': 'Appliquer la règle {name}',
  'gov.toast.toggleFailed': "Impossible de changer l'état",
  'gov.toast.badCondition':
    'La passerelle a rejeté une valeur. Vérifiez les conditions de la première étape.',
  'gov.toast.forbidden':
    "Votre compte n'a pas la permission de modifier les règles de cette organisation.",
  'gov.toast.gatewayDown': 'La passerelle ne répond pas pour le moment. Réessayez dans une minute.',
  'gov.toast.created': 'Règle créée',
  'gov.delete.intro': '{name} sera supprimée.',
  'gov.delete.afterTitle': 'À partir de ce moment',
  'gov.delete.afterBlock':
    'Le trafic que cette règle bloquait sortira de nouveau normalement de Sytue. Si vous voulez seulement la mettre en pause, désactivez-la depuis la liste plutôt que de la supprimer : vous conservez ainsi la condition.',
  'gov.delete.afterWarn':
    "Ce trafic cessera d'être consigné dans « Décisions ». Ce qui est déjà enregistré est conservé.",
  'gov.delete.confirm': 'Supprimer la règle',
  'gov.networkError': 'erreur réseau',
  'gov.egress.title': 'Journal des sorties',
  'gov.egress.description':
    "Chaque appel qu'une intégration a fait à un service extérieur : où, quand et comment il a répondu. Uniquement des métadonnées, jamais le contenu ni les identifiants.",
  'gov.egress.offline':
    'Aucune connexion à la passerelle : impossible de charger le journal des sorties.',
  'gov.egress.loadFailed': 'Impossible de charger le journal. Ajustez les filtres et réessayez.',
  'gov.egress.emptyTitle': 'Rien encore enregistré',
  'gov.egress.emptyDescription':
    "Il n'y a pas encore d'appels vers des tiers pour ce filtre. Dès qu'une intégration sortira sur le réseau, cela apparaîtra ici.",
  'gov.exportCsv': 'Exporter en CSV',
  'gov.filterHost': 'Site de destination',
  'gov.filterHostAria': 'Filtrer par site de destination',
  'gov.filterStatusAria': 'Filtrer par code de réponse HTTP',
  'gov.applyFilters': 'Appliquer les filtres',
  'gov.decisions.title': 'Ce que vos règles ont fait',
  'gov.decisions.description':
    "Chaque fois qu'une règle bloque ou signale un appel, cela apparaît ici. Un blocage ne laisse aucune trace dans le journal des sorties (l'appel n'est jamais parti) : c'est sa seule preuve.",
  'gov.decisions.filterAria': 'Filtrer par type de décision',
  'gov.decisions.onlyBlocks': 'Blocages seulement',
  'gov.decisions.onlyWarnings': 'Alertes seulement',
  'gov.decisions.offline':
    'Aucune connexion à la passerelle : impossible de charger les décisions.',
  'gov.decisions.loadFailed':
    'Impossible de charger les décisions. Réessayez dans quelques secondes.',
  'gov.decisions.emptyTitle': "Aucune règle n'est encore intervenue",
  'gov.decisions.emptyDescription':
    "Rien n'a été bloqué ni signalé. Quand une règle agira sur un appel, vous le verrez ici avec sa date et sa destination.",
  'gov.decision.blocked': 'Bloqué',
  'gov.decision.warned': 'Signalé',

  // --- Conformité (conservation légale + eDiscovery) ------------------------
  'comp.subtitle':
    "Conservez les e-mails et les fichiers d'une personne pendant toute la durée d'une affaire, et recherchez ou téléchargez son contenu quand la loi l'exige. C'est un accès aux données d'autrui : tout ce que vous faites ici est enregistré à votre nom.",
  'comp.tab.holds': 'Conservations légales',
  'comp.service.mail': 'Messagerie',
  'comp.service.drive': 'Fichiers',
  'comp.service.notes': 'Notepads',
  'comp.noun.mail': 'la messagerie',
  'comp.noun.drive': 'les fichiers',
  'comp.noun.notes': 'ses carnets',
  'comp.offline.all': 'Impossible de joindre Messagerie, Fichiers ou Notepads',
  'comp.offline.one': 'Impossible de joindre {service}',
  'comp.offline.body':
    'Ce qui est affiché peut être incomplet et les actions sur ce service échoueront. Réessayez dans quelques minutes.',
  'comp.scope.title': 'Ce qui est conservé',
  'comp.scope.help':
    "Ce que vous ne cochez pas ici continue d'être supprimé normalement : en cas de doute, conservez davantage. Libérer ensuite est immédiat, récupérer ce qui a été purgé ne l'est pas.",
  'comp.scope.usual': 'Le plus courant',
  'comp.scope.bothLabel': 'Sa messagerie et ses fichiers',
  'comp.scope.bothShort': 'Messagerie et fichiers',
  'comp.scope.bothNoun': 'sa messagerie et ses fichiers',
  'comp.scope.bothBody':
    "L'usage en contentieux : rien de ce que ce compte supprime ne disparaît vraiment, ni dans la boîte aux lettres ni dans Drive.",
  'comp.scope.mailLabel': 'Seulement sa messagerie',
  'comp.scope.mailShort': 'Messagerie',
  'comp.scope.mailNoun': 'sa messagerie',
  'comp.scope.mailBody':
    'La boîte aux lettres est conservée. Les fichiers Drive continuent dʼêtre supprimés comme dʼhabitude, y compris ceux déjà à la corbeille.',
  'comp.scope.driveLabel': 'Seulement ses fichiers',
  'comp.scope.driveShort': 'Fichiers',
  'comp.scope.driveNoun': 'ses fichiers',
  'comp.scope.driveBody':
    'Les fichiers Drive sont conservés. La messagerie continue dʼêtre supprimée comme dʼhabitude, y compris ce qui est déjà à la corbeille.',
  'comp.scope.notesLabel': 'Seulement ses carnets',
  'comp.scope.notesShort': 'Notepads',
  'comp.scope.notesNoun': 'ses carnets',
  'comp.scope.notesBody':
    "Les carnets Notepads sont préservés. Les e-mails et les fichiers Drive continuent d'être supprimés comme d'habitude, y compris ce qui est déjà dans la corbeille.",
  'comp.scope.offlineTitle': '{services} ne répond pas',
  'comp.scope.offlineBody':
    'Cette partie de la conservation échouera. Vous pouvez la créer quand même (ce qui répond sera conservé) et la refaire ensuite pour le reste.',
  'comp.subject.wholeOrg': "Toute l'organisation",
  'comp.subject.wholeOrgInline': 'toute votre organisation',
  'comp.subject.thatPerson': 'cette personne',
  'comp.subject.notChosen': 'Non choisi',
  'comp.sentence': '{what} de {subject} sera conservé jusqu’à ce que vous leviez la conservation.',
  'comp.step.who': 'Qui',
  'comp.step.whoHeading': 'De qui faut-il conserver les données ?',
  'comp.step.whoDescription':
    'Commencez par décider quel compte est concerné et ce qui en est conservé.',
  'comp.who.person': 'Une personne',
  'comp.who.personBody':
    "Seul ce compte est conservé. C'est le cas normal quand l'affaire vise quelqu'un en particulier.",
  'comp.who.orgBody':
    "Tous les comptes sont conservés. À n'utiliser que si l'affaire concerne toute l'entreprise : rien ne sera purgé tant qu'elle est active et le stockage continuera de croître.",
  'comp.who.selectFromDirectory': "Choisissez quelqu'un dans l'annuaire…",
  'comp.who.thisAccount': 'ce compte',
  'comp.who.willPreserve': 'Les données de {email} seront conservées.',
  'comp.who.pickHint':
    "Choisissez-la dans l'annuaire : la conservation est liée à son identité, pas à son adresse e-mail, elle reste donc valable si son nom change.",
  'comp.step.impact': 'Ce que cela implique',
  'comp.step.impactHeading': "Voici ce qui change tant qu'elle est active",
  'comp.step.impactDescription':
    "Rien de tout cela ne s'applique encore. Lisez et continuez si c'est bien ce que vous cherchez.",
  'comp.impact.noDeleteTitle': 'Rien nʼest vraiment supprimé',
  'comp.impact.noDeleteBody':
    "Tant qu'elle est active, ni {subject}, ni vous, ni personne d’autre dans l’administration ne peut supprimer définitivement {what}. La personne peut continuer à supprimer ce qu'elle veut : une copie est conservée, visible uniquement depuis eDiscovery.",
  'comp.impact.silentTitle': "La personne n'en sait rien",
  'comp.impact.silentBody':
    "Son compte fonctionne exactement pareil et n'affiche aucun avis. C'est ce qu'exigent en général les procédures : personne ne doit savoir qu'on conserve.",
  'comp.impact.auditedTitle': 'Cʼest enregistré à votre nom',
  'comp.impact.auditedBody':
    'Qui la crée, quand et pourquoi est consigné. Cet enregistrement prouve que vous avez conservé à temps : le motif compte donc.',
  'comp.impact.releaseTitle': "Elle est levée à la fin de l'affaire",
  'comp.impact.releaseBody':
    'Vous la levez depuis la liste et la suppression normale reprend. Ce qui était à la corbeille pourra être purgé.',
  'comp.impact.orgWideTitle': "Vous allez conserver toute l'organisation",
  'comp.impact.orgWideBody':
    "Aucun compte ne pourra rien purger tant que la conservation reste active, et l'espace occupé ne peut que croître. Si l'affaire vise des personnes précises, revenez en arrière et choisissez-les : c'est moins coûteux et plus facile à défendre.",
  'comp.impact.whatForTitle': 'À quoi sert une conservation légale',
  'comp.impact.whatForBody':
    "Aux contentieux, enquêtes internes et réquisitions : elle gèle la preuve avant que quelqu'un ne l'efface. Ce n'est ni une sauvegarde ni un archivage.",
  'comp.reason.label': 'Motif',
  'comp.reason.required': "Indiquez pourquoi : c'est ce que verra l'audit.",
  'comp.reason.placeholder': "Litige prud'homal d'un ancien salarié, réquisition du tribunal nº 4",
  'comp.reason.ok': "Il est enregistré tel quel dans l'audit.",
  'comp.reason.hint':
    "Nécessaire pour continuer. Décrivez l'affaire, pas l'action : « conservation » ne dit rien à personne.",
  'comp.step.reasonHeading': 'Pourquoi conserver ?',
  'comp.step.reasonDescription':
    "C'est la première chose que lira la personne qui reprendra le dossier dans deux ans, peut-être vous. Une phrase concrète suffit.",
  'comp.case.label': 'Référence du dossier',
  'comp.case.none': 'Sans référence',
  'comp.case.hint':
    "Facultatif. L'identifiant que vous utilisez dans votre outil de gestion : il regroupe plusieurs conservations d'une même affaire et étiquette les exports eDiscovery.",
  'comp.tipTitle': 'Conseil',
  'comp.tipBody':
    "Si l'affaire concerne plusieurs personnes, créez une conservation par personne avec la même référence : vous pourrez les lever séparément au fur et à mesure.",
  'comp.review.who': 'Qui est concerné',
  'comp.review.starts': 'Quand cela commence',
  'comp.review.startsNow': 'Dès que vous la créez',
  'comp.review.sentenceTitle': 'La conservation, en une phrase',
  'comp.review.immediateTitle': "Elle s'applique immédiatement et est enregistrée",
  'comp.review.immediateBody':
    "Dès sa création, rien de {what} ne peut être purgé. L'action est consignée dans l'audit avec votre nom, la date et le motif.",
  'comp.step.reviewHeading': 'Vérifiez et créez la conservation',
  'comp.step.reviewDescription':
    'Voici ce que nous allons conserver. Vous pouvez tout modifier avant de la créer.',
  'comp.create': 'Créer la conservation',
  'comp.newHold': 'Nouvelle conservation légale',
  'comp.newHoldShort': 'Nouvelle conservation',
  'comp.wizardDescription':
    'Trois questions et un résumé. Avant de la créer, nous vous disons exactement ce qui ne pourra plus être supprimé.',
  'comp.done.heading': 'Conservation active',
  'comp.done.rejectedTitle': "{services} ne l'a pas acceptée",
  'comp.done.rejectedBody':
    "Cette partie n'est PAS conservée. Quand le service reviendra, créez une autre conservation avec le même motif et la même référence, uniquement pour {services}.",
  'comp.done.nextTitle': "Ce qui vient d'ordinaire ensuite",
  'comp.done.nextSearch':
    "Cherchez le contenu de l'affaire depuis l'onglet eDiscovery : la conservation garantit qu'il est toujours là même s'il est supprimé.",
  'comp.done.nextRelease':
    "À la clôture de l'affaire, levez-la depuis la liste. D'ici là, n'y touchez pas : lever puis recréer laisse une fenêtre pendant laquelle la purge était possible.",
  'comp.done.back': 'Revenir aux conservations',
  'comp.holds.title': 'Conservations',
  'comp.holds.descriptionActive': 'Celles qui conservent des données en ce moment.',
  'comp.holds.descriptionAll':
    'Actives et déjà levées. Les levées sont conservées comme preuve du moment où la conservation a cessé.',
  'comp.holds.showReleased': 'Afficher aussi les levées',
  'comp.holds.whatTitle': 'Ce que fait une conservation légale',
  'comp.holds.whatBody':
    "Elle gèle le contenu d'un compte pour un contentieux : la personne peut continuer à supprimer ses e-mails et ses fichiers, mais rien n'est réellement effacé tant que vous ne levez pas la conservation. Les créer et les lever est un accès privilégié, enregistré à votre nom.",
  'comp.holds.emptyActive': "Aucune n'est active",
  'comp.holds.emptyEver': "Aucune n'a jamais été créée",
  'comp.holds.emptyDescription':
    "Une conservation préserve les e-mails et les fichiers d'une personne pendant toute la durée d'une affaire. Elle se crée en une minute et se lève à la clôture.",
  'comp.holds.emptyAction': 'Créer la première conservation',
  'comp.col.source': 'Source',
  'comp.col.subject': 'Personne',
  'comp.col.case': 'Dossier',
  'comp.col.created': 'Créée',
  'comp.col.item': 'Élément',
  'comp.col.size': 'Taille',
  'comp.status.preserving': 'Conservation',
  'comp.status.released': 'Levée',
  'comp.status.deletedPreserved': 'Supprimé, conservé',
  'comp.release': 'Lever',
  'comp.releaseAria': 'Lever la conservation de {subject} sur {service}',
  'comp.release.title': 'Lever la conservation',
  'comp.release.intro': 'Vous cesserez de conserver {what} de {subject}.',
  'comp.release.point1': 'La suppression normale du compte reprend.',
  'comp.release.point2':
    "Ce qui est à la corbeille pourra être purgé et n'apparaîtra plus dans eDiscovery.",
  'comp.release.point3':
    "Ce qui a déjà été purgé n'est pas récupérable : si l'affaire est encore ouverte, ne la levez pas.",
  'comp.release.audited':
    "La levée est enregistrée avec votre nom et la date. La conservation reste dans l'historique (pour la voir : « Afficher aussi les levées »).",
  'comp.release.confirm': 'Lever et revenir à la suppression normale',
  'comp.toast.createFailed': 'Création impossible',
  'comp.toast.createRejected':
    "Ni la Messagerie ni les Fichiers n'ont accepté la conservation. Réessayez.",
  'comp.toast.badSubject':
    'Le service a rejeté une valeur. Vérifiez qui est concerné à la première étape.',
  'comp.toast.forbidden':
    "Votre compte n'a pas la permission de créer des conservations dans cette organisation.",
  'comp.toast.serviceDown': 'Le service ne répond pas pour le moment. Réessayez dans une minute.',
  'comp.toast.reloadFailed': 'Impossible de recharger la liste',
  'comp.toast.released': 'Conservation levée',
  'comp.toast.releasedHint': '{subject} revient à la suppression normale.',
  'comp.toast.releaseFailed': 'Levée impossible',
  'comp.toast.releaseFailedHint': 'Elle reste active. Réessayez dans quelques secondes.',
  'comp.toast.noSubject': "Il manque de qui il s'agit",
  'comp.toast.noSubjectHint':
    'Choisissez dans la liste la personne dont vous allez consulter le contenu.',
  'comp.toast.searchFailed': 'Recherche impossible',
  'comp.toast.badFilters': 'Un filtre ne convient pas. Vérifiez les dates et réessayez.',
  'comp.search.warningTitle': "Vous allez consulter le contenu d'une autre personne",
  'comp.search.warningBody':
    "Ici on consulte et on télécharge les e-mails et les fichiers de quelqu'un de votre organisation, sans que cette personne le sache. Chaque recherche et chaque téléchargement est enregistré avec votre nom, la date et la personne consultée. À n'utiliser qu'avec un dossier derrière.",
  'comp.search.title': "Chercher dans le contenu d'une personne",
  'comp.search.description':
    "Les résultats combinent messagerie et fichiers et n'affichent que les données d'en-tête : qui, quand et quelle taille. Pour voir le contenu, il faut exporter.",
  'comp.search.where': 'Où chercher',
  'comp.search.keyword': 'Mot-clé',
  'comp.search.keywordHelp':
    "Dans la messagerie, la recherche porte sur l'objet, l'expéditeur et le corps ; dans les fichiers, sur le nom. Laissez vide pour tout voir.",
  'comp.search.keywordPlaceholder': 'contrat',
  'comp.search.caseHelp': "Enregistré dans l'audit avec la recherche.",
  'comp.search.bothDown':
    'Ni la Messagerie ni les Fichiers ne répondent : la recherche ne renverra rien.',
  'comp.search.oneDown':
    '{service} ne répond pas pour le moment : cette moitié des résultats manquera.',
  'comp.search.partialTitle': 'Impossible de chercher dans {services}',
  'comp.search.partialBody':
    'Ce que vous voyez ci-dessous est incomplet. Relancez la recherche dans quelques minutes avant de considérer le dossier comme revu.',
  'comp.search.searching': 'Recherche dans le contenu de {subject}…',
  'comp.search.emptyTitle': "Vous n'avez encore rien cherché",
  'comp.search.emptyDescription':
    'Choisissez la personne et, si vous le savez, restreignez la période. Plus vous restreignez, moins vous consultez de contenu qui ne vous concerne pas.',
  'comp.search.noResultsTitle': 'Rien ne correspond à ces filtres',
  'comp.search.noResultsDescription':
    "Aucun e-mail ni fichier de cette personne ne correspond. Essayez d'élargir la période ou de retirer le mot-clé.",
  'comp.search.resultCount': {
    one: '{count} élément de {subject}.',
    other: '{count} éléments de {subject}.',
  },
  'comp.search.downloadFull': 'Télécharger le contenu complet :',
  'comp.period.range': 'du {from} au {to}',
  'comp.period.from': 'à partir du {from}',
  'comp.period.to': "jusqu'au {to}",
  'comp.period.all': "sur tout l'historique",
  'comp.export.title': 'Télécharger le contenu',
  'comp.export.intro':
    "Ce n'est pas une liste : c'est le contenu intégral, lisible hors de Sytue. Vérifiez ce que vous allez télécharger.",
  'comp.export.what': 'Ce qui est téléchargé',
  'comp.export.whatMail':
    'Toute sa messagerie de la période, avec les pièces jointes, dans un fichier .mbox',
  'comp.export.whatDrive': 'Tous ses fichiers de la période, dans un .zip',
  'comp.export.whose': 'De qui',
  'comp.export.period': 'Période',
  'comp.export.textFilter': 'Filtre de texte',
  'comp.export.noFilter': 'Sans filtre (tout le contenu)',
  'comp.export.mailBtn': 'Messagerie (.mbox)',
  'comp.export.driveBtn': 'Fichiers (.zip)',
  'comp.export.downloadMbox': 'Télécharger le .mbox',
  'comp.export.downloadZip': 'Télécharger le .zip',
  'comp.export.auditedTitle': 'Cʼest enregistré et cela sort de Sytue',
  'comp.export.auditedBody':
    "Le téléchargement est consigné dans l'audit avec votre nom, la date et la personne concernée. Ensuite le fichier vit sur votre poste : rangez-le là où votre procédure l'exige et supprimez-le à la clôture.",

  // --- Mapa de la suite: quién sirve cada producto (AppMap) ---------------
  'appmap.column.apps': 'Applications connectées',
  'appmap.column.products': 'Produits de la suite',
  'appmap.dragHint':
    'Faites glisser jusqu’à un produit pour que cette application le prenne en charge',
  'appmap.menuAria': 'Qui prend en charge {product}',
  'appmap.nativeHint': 'Le produit natif de la suite',
  'appmap.handoff.full': 'Ouvre l’application et aussi chaque document',
  'appmap.handoff.appOnly': 'Ouvre l’application ; les documents restent dans Sytue',
  'appmap.footer':
    'Choisissez qui prend en charge chaque produit. Le changement s’applique à toute l’organisation : le lanceur et le sélecteur d’applications ouvriront l’application choisie. Les données déjà dans Sytue restent où elles sont.',
  'appmap.offline.title': 'Impossible de lire la carte',
  'appmap.offline.description':
    'La passerelle d’intégrations ne répond pas pour le moment. Réessayez dans quelques minutes.',
  'appmap.empty.title': 'Tous les produits sont pris en charge par Sytue',
  'appmap.empty.description':
    'Lorsque vous connecterez une application capable de remplacer un produit de la suite — Google Workspace, Microsoft 365, Slack… —, elle apparaîtra ici pour que vous choisissiez.',
  'appmap.toast.switched': '{product} est désormais pris en charge par l’application connectée',
  'appmap.toast.reverted': '{product} revient à Sytue',
  'appmap.toast.failed': 'Impossible de changer',
  'appmap.toast.failedHint': 'Réessayez dans quelques secondes.',

  // --- Asistente: traer contenido (MigrateWizard) --------------------------
  'wizard.migrate.goToApps': 'Aller aux Intégrations',
  'wizard.migrate.empty.title': 'Connectez d’abord la source',
  'wizard.migrate.empty.description':
    'Pour récupérer le contenu de Microsoft 365 ou de Google Workspace, il faut le connecter dans Intégrations. Cela se fait une fois et vaut pour toute l’organisation.',
  'wizard.migrate.bring.drive': 'Fichiers',
  'wizard.migrate.bring.contacts': 'Contacts',
  'wizard.migrate.bring.both': 'Fichiers et contacts',
  'wizard.migrate.gets.files':
    'Les dossiers et les fichiers, avec leur nom et dans le même chemin qu’avant.',
  'wizard.migrate.gets.contacts':
    'Les contacts avec leur nom, leurs adresses e-mail, leurs téléphones et leur organisation.',
  'wizard.migrate.nots.googleNative':
    'Les documents natifs de Google (Docs, Sheets, Slides). Ce ne sont pas des fichiers : il faut les exporter d’abord. Ils sont ignorés un par un et nous vous disons lesquels.',
  'wizard.migrate.nots.tooBig':
    'Les fichiers de plus de 2 Gio. Ils sont ignorés en entier ; ils ne sont jamais téléversés à moitié.',
  'wizard.migrate.nots.modifiedDate':
    'La date de modification d’origine : dans Sytue, tout portera la date du jour. Le contenu et le chemin, eux, sont conservés.',
  'wizard.migrate.nots.permissions':
    'Les habilitations et les éléments partagés de la source : chaque personne reçoit ce qui lui appartient.',
  'wizard.migrate.nots.namelessContacts':
    'Les contacts sans aucun nom visible : Sytue Contacts exige un nom.',
  'wizard.migrate.nots.mailCalendar':
    'La messagerie et l’agenda. Ils ne sont pas encore migrés ; ils arriveront plus tard.',
  'wizard.migrate.error.forbidden':
    'Votre compte n’a pas l’habilitation nécessaire pour migrer du contenu dans cette organisation.',
  'wizard.migrate.error.sourceGone':
    'La connexion source n’existe plus. Retournez dans Intégrations et vérifiez-la.',
  'wizard.migrate.error.generic':
    'Nous n’avons pas pu lancer la migration. Réessayez dans quelques secondes.',
  'wizard.migrate.step.origin': 'Source',
  'wizard.migrate.step.what': 'Quoi récupérer',
  'wizard.migrate.step.who': 'Pour qui',
  'wizard.migrate.step.limits': 'Ce qui est récupéré',
  'wizard.migrate.step.review': 'Récapitulatif',
  'wizard.migrate.origin.heading': 'D’où récupérons-nous le contenu ?',
  'wizard.migrate.origin.description':
    'Nous utilisons la connexion que vous avez déjà configurée dans Intégrations. Il n’y a rien à installer.',
  'wizard.migrate.origin.noneTitle': 'Il n’y a encore aucune connexion source',
  'wizard.migrate.origin.noneBody':
    'Pour récupérer votre contenu, il faut d’abord connecter Microsoft 365 ou Google Workspace dans Intégrations. C’est un assistant en cinq étapes et cela ne se fait qu’une fois.',
  'wizard.migrate.origin.connection':
    'Nous lirons le contenu avec la connexion « {name} », celle qu’utilise déjà votre organisation.',
  'wizard.migrate.what.heading': 'Que voulez-vous récupérer ?',
  'wizard.migrate.what.description':
    'Vous pourrez lancer le reste plus tard : chaque chose va de son côté.',
  'wizard.migrate.what.bothHint':
    'Le déménagement classique : le dossier personnel et le carnet d’adresses de chaque personne.',
  'wizard.migrate.what.driveHint':
    'Les dossiers et les fichiers du lecteur personnel, avec la même structure.',
  'wizard.migrate.what.contactsHint':
    'Le carnet d’adresses personnel : noms, adresses e-mail et téléphones.',
  'wizard.migrate.what.mostCommon': 'Le plus courant',
  'wizard.migrate.who.heading': 'À qui récupérons-nous son contenu ?',
  'wizard.migrate.who.description':
    'Chaque personne reçoit ce qui lui appartient DANS SON PROPRE compte Sytue. Vous pouvez en choisir une ou plusieurs.',
  'wizard.migrate.who.searchPlaceholder': 'Rechercher par nom ou e-mail',
  'wizard.migrate.who.searchAria': 'Rechercher des personnes',
  'wizard.migrate.who.loadedHint': {
    one: 'Nous cherchons parmi la {count} personne déjà chargée de votre organisation. Si la personne recherchée n’apparaît pas, chargez-en davantage ci-dessous.',
    other:
      'Nous cherchons parmi les {count} personnes déjà chargées de votre organisation. Si la personne recherchée n’apparaît pas, chargez-en davantage ci-dessous.',
  },
  'wizard.migrate.who.loading': 'Chargement de l’annuaire…',
  'wizard.migrate.who.noMatch': 'Personne ne correspond à cette recherche.',
  'wizard.migrate.who.suspended': 'Suspendu',
  'wizard.migrate.who.loadMore': 'Charger plus de personnes',
  'wizard.migrate.who.pickHelp':
    'Cochez les personnes dont vous voulez migrer le contenu. Si vous êtes peu nombreux, commencez par une personne et vérifiez le résultat avant de lancer le reste.',
  'wizard.migrate.who.sourceTitle': {
    one: 'Depuis quel compte la copie se fait ({count} personne)',
    other: 'Depuis quels comptes la copie se fait ({count} personnes)',
  },
  'wizard.migrate.who.sourceHint':
    'Nous mettons son e-mail Sytue par défaut. Changez-le si la personne avait une autre adresse dans {product}.',
  'wizard.migrate.who.sourceAria': 'Compte source de {name}',
  'wizard.migrate.who.missingSource': {
    one: 'Il manque le compte source de {count} personne.',
    other: 'Il manque le compte source de {count} personnes.',
  },
  'wizard.migrate.limits.heading': 'Voici ce qui arrive et voici ce qui n’arrive pas',
  'wizard.migrate.limits.description':
    'Nous préférons vous le dire maintenant plutôt que de vous laisser une surprise deux heures plus tard.',
  'wizard.migrate.limits.yes': 'Récupéré',
  'wizard.migrate.limits.no': 'Non récupéré',
  'wizard.migrate.limits.safeTitle': 'Rien n’est perdu à la source',
  'wizard.migrate.limits.safeBody':
    'Nous ne faisons que lire. Votre Microsoft 365 ou votre Google Workspace restent exactement en l’état, et vous pouvez relancer la migration : ce qui est déjà copié n’est pas dupliqué.',
  'wizard.migrate.summary.source': '{product} · {name}',
  'wizard.migrate.summary.what': 'Ce qui est récupéré',
  'wizard.migrate.summary.who': 'Pour qui',
  'wizard.migrate.summary.whoOne': '{name} ({email})',
  'wizard.migrate.summary.whoMany': {
    one: '{count} personne, dans son propre compte',
    other: '{count} personnes, chacune dans son propre compte',
  },
  'wizard.migrate.summary.jobs': 'Travaux qui sont lancés',
  'wizard.migrate.summary.jobsValue': {
    one: '{count} (un par personne et par type de contenu)',
    other: '{count} (un par personne et par type de contenu)',
  },
  'wizard.migrate.summary.skipped': 'Sera ignoré',
  'wizard.migrate.summary.skippedValue': {
    one: '{count} chose, avec son motif dans le rapport',
    other: '{count} choses, avec leur motif dans le rapport',
  },
  'wizard.migrate.summary.skippedNone': 'Rien',
  'wizard.migrate.review.heading': 'Vérifiez et lancez',
  'wizard.migrate.review.description':
    'Une fois lancée, la copie tourne en arrière-plan. Vous pouvez fermer cette page.',
  'wizard.migrate.review.launch': {
    one: 'Migrer le contenu',
    other: 'Migrer pour {count} personnes',
  },
  'wizard.migrate.review.failedTitle': 'Le lancement a échoué',
  'wizard.migrate.review.ownAccountTitle':
    'Chaque personne reçoit ce qui lui appartient dans SON compte',
  'wizard.migrate.review.ownAccountBody':
    'Le contenu ne passe à aucun moment par votre compte. Sytue demande l’autorisation d’écrire au nom de chaque personne, cette autorisation dure quelques minutes et elle est consignée dans l’audit.',

  // --- Asistente: etiqueta de confidencialidad (SensitivityLabelWizard) -----
  'wizard.label.color.none': 'Sans couleur',
  'wizard.label.toast.saveFailed': 'Impossible d’enregistrer',
  'wizard.label.toast.nameTaken':
    'Vous avez déjà une étiquette portant ce nom. Choisissez-en un autre.',
  'wizard.label.toast.retry': 'Réessayez dans quelques secondes.',
  'wizard.label.step.what': 'Ce que c’est',
  'wizard.label.step.level': 'Niveau',
  'wizard.label.step.effect': 'Ce qu’elle empêche',
  'wizard.label.step.review': 'Récapitulatif',
  'wizard.label.step.done': 'Terminé',
  'wizard.label.what.heading': 'Comment s’appelle-t-elle et à quoi sert-elle ?',
  'wizard.label.what.description':
    'Le nom et l’explication seront visibles par tout le monde au moment d’étiqueter un fichier. Écrivez-les comme vous les expliqueriez à quelqu’un qui arrive aujourd’hui.',
  'wizard.label.what.nameLabel': 'Nom de l’étiquette',
  'wizard.label.what.namePlaceholder': 'Confidentiel',
  'wizard.label.what.nameHint':
    'Court et reconnaissable. Les plus courants : Public, Interne, Confidentiel, Restreint.',
  'wizard.label.what.purposeLabel': 'À quoi elle sert',
  'wizard.label.what.purposePlaceholder':
    'Informations de l’entreprise qui ne doivent pas en sortir : contrats, paies, données clients.',
  'wizard.label.what.purposeHint':
    'Facultatif, mais vivement recommandé : c’est l’indice qui décide si quelqu’un l’utilise bien.',
  'wizard.label.what.colourLegend': 'Couleur (facultatif)',
  'wizard.label.what.colourHint':
    'Cela sert uniquement à la reconnaître d’un coup d’œil dans les listes.',
  'wizard.label.level.heading': 'Quel est son niveau de sensibilité par rapport aux autres ?',
  'wizard.label.level.description':
    'Placez-la sur votre échelle. Cela sert uniquement à les ordonner de la moins à la plus délicate ; à elle seule, cela ne change rien à ce que l’on peut faire des fichiers.',
  'wizard.label.level.firstTitle': 'C’est votre première étiquette',
  'wizard.label.level.firstBody':
    'Quand vous en créerez d’autres, vous pourrez les placer au-dessus ou au-dessous de celle-ci.',
  'wizard.label.level.first': 'C’est la première étiquette de votre organisation',
  'wizard.label.level.lowest': 'La moins sensible de toutes (en dessous de « {name} »)',
  'wizard.label.level.highest': 'La plus sensible de toutes (au-dessus de « {name} »)',
  'wizard.label.level.between': 'Entre « {lower} » et « {upper} »',
  'wizard.label.level.hintLowest': 'Elle servira pour ce qui est le plus ouvert.',
  'wizard.label.level.hintHighest': 'Elle servira pour ce qui est le plus délicat.',
  'wizard.label.level.hintMiddle': 'Un échelon intermédiaire.',
  'wizard.label.level.scale': 'Votre échelle actuelle, de la moins à la plus sensible : {scale}.',
  'wizard.label.level.scaleEmpty': 'encore vide',
  'wizard.label.effect.heading': 'Que doit empêcher cette étiquette ?',
  'wizard.label.effect.description':
    'Choisissez selon ce qui se passe vraiment quand quelqu’un essaie de partager le fichier.',
  'wizard.label.effect.informTitle': 'Elle informe seulement',
  'wizard.label.effect.informBody':
    'L’étiquette apparaît à côté du fichier pour que chacun sache ce qu’il a entre les mains, mais elle n’empêche rien. C’est l’option pour « Public » ou « Interne ».',
  'wizard.label.effect.blockTitle': 'Empêche le partage hors de l’organisation',
  'wizard.label.effect.blockBody':
    'Personne ne pourra créer de lien public pour un fichier portant cette étiquette, et qui essaiera en verra le motif. Les liens déjà existants n’ouvriront plus ces fichiers. Le partage avec des personnes ou des groupes de votre organisation continue de fonctionner comme avant.',
  'wizard.label.effect.warnTitle': 'Avant de l’activer',
  'wizard.label.effect.warnBody':
    'Si votre équipe partage déjà ces fichiers avec des clients ou des fournisseurs par lien, prévenez-les : dès que vous étiquetez un fichier, son lien cesse de fonctionner.',
  'wizard.label.effect.summaryInform': 'Informe seulement : n’empêche rien',
  'wizard.label.effect.summaryBlock': 'Empêche de partager le fichier hors de l’organisation',
  'wizard.label.summary.name': 'Nom',
  'wizard.label.summary.purpose': 'À quoi elle sert',
  'wizard.label.summary.noPurpose': 'Sans explication',
  'wizard.label.summary.level': 'Niveau',
  'wizard.label.summary.effect': 'Ce qu’elle empêche',
  'wizard.label.review.headingNew': 'Vérifiez et créez l’étiquette',
  'wizard.label.review.headingEdit': 'Vérifiez les modifications',
  'wizard.label.review.description':
    'Voici ce que nous allons enregistrer. Vous pouvez tout modifier avant.',
  'wizard.label.review.saveNew': 'Créer l’étiquette',
  'wizard.label.review.saveEdit': 'Enregistrer les modifications',
  'wizard.label.review.editNoteTitle': 'Les fichiers déjà étiquetés ne changent pas',
  'wizard.label.review.editNoteBody':
    'Un fichier conserve l’étiquette telle qu’elle était au moment où on la lui a apposée. Si vous changez le nom ou ce qu’elle empêche, ce qui est déjà étiqueté reste en l’état : ainsi un fichier classé il y a un an se lit toujours de la même façon. Pour le mettre à jour, étiquetez-le de nouveau.',
  'wizard.label.review.newNoteTitle': 'Ce qui se passe ensuite',
  'wizard.label.review.newNoteBody':
    'L’étiquette apparaîtra dans les choix au moment de classer des fichiers dans Sytue Drive. L’étiquetage est manuel : rien n’est classé tout seul.',
  'wizard.label.done.headingNew': 'Étiquette créée',
  'wizard.label.done.headingEdit': 'Modifications enregistrées',
  'wizard.label.done.bodyBlock':
    'Elle peut déjà être choisie au moment de classer des fichiers. Ceux qui la portent ne pourront pas être partagés par lien public.',
  'wizard.label.done.bodyInform':
    'Elle peut déjà être choisie au moment de classer des fichiers. Elle informe seulement : elle n’empêche pas le partage.',
  'wizard.label.done.back': 'Revenir aux étiquettes',

  // --- Asistente: conectar proveedor de identidad (ConnectIdpWizard) --------
  'wizard.idp.kind.oidcBlurb':
    'Ce qu’utilisent presque tous les fournisseurs d’aujourd’hui. Ils vous donnent une adresse et deux clés, et c’est tout.',
  'wizard.idp.kind.oidcExamples': 'Microsoft Entra ID · Google Workspace · Okta · Auth0 · Keycloak',
  'wizard.idp.kind.samlBlurb':
    'Le standard classique des entreprises. Votre fournisseur vous remet un XML de métadonnées (ou un certificat et deux adresses).',
  'wizard.idp.kind.samlExamples':
    'AD FS · Okta ou OneLogin en mode SAML · fournisseurs plus anciens',
  'wizard.idp.kind.mostCommon': 'Le plus courant',
  'wizard.idp.kind.bothTitle': 'Votre fournisseur propose les deux ?',
  'wizard.idp.kind.bothBody':
    'Choisissez OpenID Connect : la configuration demande moins de valeurs et il n’y a pas de certificats à renouveler tous les deux ou trois ans.',
  'wizard.idp.effect.signInTitle': 'Ils se connectent avec le compte de l’entreprise',
  'wizard.idp.effect.signInBody':
    'Votre équipe utilisera le bouton « Se connecter avec votre organisation » et son mot de passe d’entreprise habituel. Un de moins à retenir.',
  'wizard.idp.effect.noLossTitle': 'Personne ne perd l’accès',
  'wizard.idp.effect.noLossBody':
    'Toute personne qui a déjà un mot de passe Sytue peut continuer à l’utiliser. Cela ajoute une voie d’accès, cela n’en remplace aucune.',
  'wizard.idp.effect.whoTitle': 'C’est vous qui décidez qui passe',
  'wizard.idp.effect.whoBody':
    'Vous pouvez limiter l’accès aux domaines de messagerie de votre organisation, même si votre fournisseur compte davantage de personnes.',
  'wizard.idp.effect.offTitle': 'Rien n’est activé tant que vous ne le dites pas',
  'wizard.idp.effect.offBody':
    'Vous le configurez, vous le testez et vous l’activez à la fin. D’ici là, personne ne le voit sur l’écran de connexion.',
  'wizard.idp.need.samlXml': 'Les métadonnées du fournisseur (un fichier XML)',
  'wizard.idp.need.samlXmlWhere':
    'Dans l’application SAML de votre fournisseur : « Télécharger le XML de métadonnées de fédération » dans Microsoft Entra ID, « Identity Provider metadata » dans Okta. C’est la voie rapide : vous le collez et nous remplissons le reste pour vous.',
  'wizard.idp.need.samlManual': 'Ou bien : Entity ID, URL de connexion et certificat',
  'wizard.idp.need.samlManualWhere':
    'Ils figurent sur ce même écran, séparément, au cas où votre fournisseur ne permettrait pas de télécharger le XML. Le certificat est celui de signature du fournisseur (il commence par « -----BEGIN CERTIFICATE----- »).',
  'wizard.idp.need.domains': 'Les domaines de messagerie de votre organisation',
  'wizard.idp.need.domainsWhere':
    'Ceux des adresses de votre équipe, par exemple acme.com. Vous pouvez en indiquer plusieurs.',
  'wizard.idp.need.issuer': 'L’adresse de votre fournisseur (issuer)',
  'wizard.idp.need.issuerWhere':
    'Microsoft Entra ID : votre inscription d’application → « Points de terminaison » → copiez le document de métadonnées OpenID Connect et retirez la fin « /.well-known/openid-configuration ». Google Workspace : c’est https://accounts.google.com. Okta : https://votre-entreprise.okta.com.',
  'wizard.idp.need.client': 'L’ID client et sa clé secrète',
  'wizard.idp.need.clientWhere':
    'Ils sont créés lorsque vous inscrivez une application chez votre fournisseur (dans Entra ID, « Inscriptions d’applications » → Nouvelle inscription → « Certificats et secrets »). Copiez la clé secrète dès sa création : presque tous les fournisseurs ne l’affichent qu’une fois.',
  'wizard.idp.err.issuerRequired': 'Il nous faut l’adresse de votre fournisseur.',
  'wizard.idp.err.hasSpace': 'Une espace s’est glissée. Collez uniquement l’adresse.',
  'wizard.idp.err.wellKnown':
    'Retirez la fin « /.well-known/openid-configuration » : seule la partie qui précède se met ici.',
  'wizard.idp.err.insecure':
    'Elle doit commencer par https:// (avec ce http://, ce n’est pas sécurisé).',
  'wizard.idp.err.needHttps': 'Écrivez-la en entier, en commençant par https://',
  'wizard.idp.err.noDomain': 'Il manque le domaine : vérifiez l’adresse.',
  'wizard.idp.err.badIssuerUrl':
    'Cette adresse n’est pas valide. Vérifiez-la : c’est souvent une faute de frappe.',
  'wizard.idp.err.urlRequired': 'Il nous faut cette adresse.',
  'wizard.idp.err.mustBeHttps': 'Ce doit être une adresse https://',
  'wizard.idp.err.badUrl': 'Cette adresse n’est pas valide. Vérifiez-la.',
  'wizard.idp.err.badDomain':
    'Cela ne ressemble pas à un domaine : « {domain} ». Écrivez-le sans « @ » ni « https:// », juste acme.com.',
  'wizard.idp.err.certRequired': 'Il nous faut le certificat de signature du fournisseur.',
  'wizard.idp.err.notCert':
    'Cela ne ressemble pas à un certificat. Collez-le tel que votre fournisseur vous le donne, lignes « -----BEGIN CERTIFICATE----- » comprises.',
  'wizard.idp.err.nameRequired': 'Donnez-lui un nom pour le reconnaître.',
  'wizard.idp.err.slugRequired': 'Il nous faut un identifiant.',
  'wizard.idp.err.slugFormat':
    'Uniquement des minuscules, des chiffres et des traits d’union (sans espaces ni accents).',
  'wizard.idp.err.slugTaken': 'Un autre fournisseur utilise déjà cet identifiant.',
  'wizard.idp.err.clientIdRequired': 'Il nous faut l’ID client.',
  'wizard.idp.err.xmlRequired':
    'Collez ici les métadonnées que vous téléchargez chez votre fournisseur.',
  'wizard.idp.err.xmlFormat':
    'Cela ne ressemble pas au XML de métadonnées : il doit contenir « EntityDescriptor ». Collez-le en entier, tel que votre fournisseur vous le donne.',
  'wizard.idp.err.entityRequired': 'Il nous faut l’Entity ID.',
  'wizard.idp.fix.samlData':
    'Les valeurs du fournisseur ne concordent pas. Vérifiez l’Entity ID, que l’URL de connexion commence par https:// et que le certificat est complet (avec ses lignes BEGIN et END).',
  'wizard.idp.fix.oidcDiscovery':
    'Nous n’avons pas pu lire la configuration à cette adresse. C’est presque toujours l’adresse du fournisseur : copiez-la de nouveau chez votre fournisseur et retirez la fin « /.well-known/openid-configuration ».',
  'wizard.idp.fix.slugTaken':
    'Un autre fournisseur de votre organisation utilise déjà cet identifiant. Changez l’identifiant à l’étape précédente.',
  'wizard.idp.fix.forbidden':
    'Votre compte n’a pas l’habilitation nécessaire pour configurer l’authentification dans cette organisation.',
  'wizard.idp.fix.idpDown':
    'Sytue ID ne répond pas pour le moment. Ce ne sont pas vos valeurs : réessayez dans une minute.',
  'wizard.idp.fix.generic':
    'Nous n’avons pas pu le vérifier. Revoyez les valeurs de l’étape précédente et réessayez.',
  'wizard.idp.step.type': 'Type',
  'wizard.idp.step.explain': 'Ce qui va changer',
  'wizard.idp.step.configure': 'Configurer',
  'wizard.idp.step.test': 'Tester',
  'wizard.idp.step.review': 'Récapitulatif',
  'wizard.idp.step.done': 'Terminé',
  'wizard.idp.type.heading': 'Avec quoi votre fournisseur d’identité se connecte-t-il ?',
  'wizard.idp.type.description':
    'C’est la seule chose technique que nous vous demanderons. Si vous ne savez pas, cherchez le nom de votre fournisseur dans les exemples.',
  'wizard.idp.explain.heading': 'Voici ce qui va changer pour votre équipe',
  'wizard.idp.explain.description':
    'Rien de tout cela ne s’applique encore : vous le configurez et le testez d’abord.',
  'wizard.idp.explain.needTitle': 'Ayez ceci sous la main avant de continuer',
  'wizard.idp.configure.headingOidc': 'Valeurs de votre fournisseur OIDC',
  'wizard.idp.configure.headingSaml': 'Valeurs de votre fournisseur SAML',
  'wizard.idp.configure.description':
    'Sous chaque champ nous vous disons où le trouver, et nous vérifions au fil de la saisie.',
  'wizard.idp.field.name': 'Nom',
  'wizard.idp.field.nameHint':
    'C’est ce que votre équipe verra sur le bouton de connexion. Le nom de votre fournisseur convient.',
  'wizard.idp.field.slug': 'Identifiant',
  'wizard.idp.field.slugHint':
    'Nom court interne, utilisé dans les adresses de connexion. Nous vous en proposons un à partir du nom.',
  'wizard.idp.field.issuer': 'Adresse du fournisseur (issuer)',
  'wizard.idp.field.issuerHint':
    'L’adresse de base, sans « /.well-known/openid-configuration » à la fin. Google Workspace : https://accounts.google.com',
  'wizard.idp.field.issuerOk': 'Cela a l’air correct. Nous le vérifierons à l’étape suivante.',
  'wizard.idp.field.clientId': 'ID client',
  'wizard.idp.field.clientIdHint':
    'Votre fournisseur vous le donne au moment d’inscrire l’application (« Application (client) ID » dans Entra ID).',
  'wizard.idp.field.secret': 'Clé secrète client',
  'wizard.idp.field.secretPlaceholder': '•••••••• (enregistrée, inchangée)',
  'wizard.idp.field.secretKeepHint':
    'Laissez vide pour conserver celle que vous avez déjà enregistrée.',
  'wizard.idp.field.secretHint':
    'Ne laissez vide que si votre fournisseur ne vous en donne aucune (application publique avec PKCE).',
  'wizard.idp.field.secretStored':
    'Elle est stockée chiffrée et n’est plus jamais affichée, ni à vous ni à nous. Si elle expire un jour, vous en saisissez une nouvelle ici et c’est réglé.',
  'wizard.idp.field.xml': 'Métadonnées du fournisseur (XML)',
  'wizard.idp.field.xmlHint':
    'Téléchargez-les chez votre fournisseur (« XML de métadonnées de fédération ») et collez-les en entier. Nous extrayons le reste.',
  'wizard.idp.field.xmlOk': 'Cela a l’air correct. Nous y prendrons l’adresse et le certificat.',
  'wizard.idp.field.noXmlLink': 'Mon fournisseur ne me donne pas le XML',
  'wizard.idp.field.entity': 'Entity ID du fournisseur',
  'wizard.idp.field.entityHint':
    'On l’appelle aussi « Identificateur Azure AD » ou « Issuer ». Il ressemble souvent à une adresse web.',
  'wizard.idp.field.ssoUrl': 'URL de connexion du fournisseur',
  'wizard.idp.field.ssoUrlHint':
    'L’adresse vers laquelle nous enverrons votre équipe pour qu’elle s’identifie (« SAML SSO endpoint »).',
  'wizard.idp.field.cert': 'Certificat de signature',
  'wizard.idp.field.certHint':
    'Il est public : il sert à vérifier que la réponse vient bien de votre fournisseur. Téléchargez-le depuis le même écran.',
  'wizard.idp.field.useXmlLink': 'Je préfère coller le XML de métadonnées',
  'wizard.idp.field.domains': 'Domaines de messagerie autorisés',
  'wizard.idp.field.domainsHint':
    'Seules les personnes dont l’adresse relève de ces domaines entreront. Séparez-les par des virgules. Vide = toute personne que votre fournisseur laisse passer.',
  'wizard.idp.field.advanced': 'Options avancées',
  'wizard.idp.field.advancedHint':
    'Vous n’avez rien à toucher ici, sauf si votre fournisseur utilise des noms différents des noms standard.',
  'wizard.idp.field.scopes': 'Autorisations demandées (scopes)',
  'wizard.idp.field.scopesHint': 'Séparées par des espaces. « openid » est obligatoire.',
  'wizard.idp.mapping.legend': 'Où nous prenons les données de chaque personne',
  'wizard.idp.mapping.hint':
    'Laissez les champs vides et nous utiliserons les noms standard (email, name, groups).',
  'wizard.idp.mapping.emailAria': 'Nom de l’attribut de l’adresse e-mail',
  'wizard.idp.mapping.nameAria': 'Nom de l’attribut du nom complet',
  'wizard.idp.mapping.groupsAria': 'Nom de l’attribut des groupes',
  'wizard.idp.test.headingOidc': 'Vérifions que Sytue atteint votre fournisseur',
  'wizard.idp.test.headingSaml': 'Vérifions les valeurs de votre fournisseur',
  'wizard.idp.test.descriptionOidc':
    'Nous demandons sa configuration à votre fournisseur. Personne ne se connecte encore.',
  'wizard.idp.test.descriptionSaml':
    'Nous vérifions l’Entity ID, l’adresse de connexion et le certificat. Personne ne se connecte encore.',
  'wizard.idp.test.okTitle': 'Tout est correct',
  'wizard.idp.test.okOidc': 'Votre fournisseur a répondu et nous avons lu sa configuration.',
  'wizard.idp.test.okOidcPkce':
    'Votre fournisseur a répondu et nous avons lu sa configuration (avec PKCE, le mode le plus sûr).',
  'wizard.idp.test.okSaml':
    'Les valeurs du fournisseur sont valides : le certificat se lit correctement et l’adresse de connexion est bonne.',
  'wizard.idp.test.failTitle': 'Nous n’avons pas pu le vérifier',
  'wizard.idp.test.reviewData': 'Revoir les valeurs',
  'wizard.idp.test.idleHelp':
    'Appuyez sur « Vérifier » et nous contrôlons les valeurs que vous avez saisies. Si quelque chose ne va pas, nous vous disons exactement quoi changer.',
  'wizard.idp.test.run': 'Vérifier',
  'wizard.idp.test.rerun': 'Vérifier à nouveau',
  'wizard.idp.test.skipHint':
    'Vous pouvez continuer sans vérifier, mais mieux vaut repérer une faute de frappe maintenant.',
  'wizard.idp.test.draftNote':
    'Pour pouvoir le vérifier, nous l’avons enregistré désactivé. Personne ne peut se connecter par ce biais tant que vous ne l’activez pas à l’étape suivante.',
  'wizard.idp.summary.type': 'Type de connexion',
  'wizard.idp.summary.name': 'Nom',
  'wizard.idp.summary.slug': 'Identifiant',
  'wizard.idp.summary.issuer': 'Adresse du fournisseur',
  'wizard.idp.summary.clientId': 'ID client',
  'wizard.idp.summary.secret': 'Clé secrète client',
  'wizard.idp.summary.secretSaved': 'Enregistrée (non affichée)',
  'wizard.idp.summary.secretKept': 'Celle que vous aviez déjà est conservée',
  'wizard.idp.summary.secretNone': 'Sans clé secrète (PKCE)',
  'wizard.idp.summary.samlData': 'Valeurs du fournisseur',
  'wizard.idp.summary.fromXml': 'Nous les lisons dans le XML de métadonnées que vous avez collé',
  'wizard.idp.summary.entityValue': 'Entity ID {id}',
  'wizard.idp.summary.ssoUrl': 'URL de connexion',
  'wizard.idp.summary.cert': 'Certificat de signature',
  'wizard.idp.summary.certPasted': 'Collé',
  'wizard.idp.summary.who': 'Qui peut se connecter',
  'wizard.idp.summary.whoDomains': 'Uniquement les adresses de {domains}',
  'wizard.idp.summary.whoAny': 'Toute personne que votre fournisseur laisse passer',
  'wizard.idp.summary.test': 'Vérification',
  'wizard.idp.summary.testOk': 'Réussie',
  'wizard.idp.summary.testFail':
    'Échouée (vous pouvez enregistrer quand même et corriger plus tard)',
  'wizard.idp.summary.testNone': 'Non vérifiée',
  'wizard.idp.review.headingNew': 'Vérifiez et enregistrez',
  'wizard.idp.review.headingEdit': 'Vérifiez les modifications',
  'wizard.idp.review.description':
    'Voici ce que nous allons appliquer. Vous pouvez tout changer avant de continuer.',
  'wizard.idp.review.saveEdit': 'Enregistrer les modifications',
  'wizard.idp.review.saveEnable': 'Enregistrer et activer',
  'wizard.idp.review.save': 'Enregistrer',
  'wizard.idp.review.enableLabel': 'Autoriser dès maintenant l’accès avec ce fournisseur',
  'wizard.idp.review.enableOn':
    'Le bouton « Se connecter avec votre organisation » apparaîtra sur l’écran de connexion de votre équipe.',
  'wizard.idp.review.enableOff':
    'Il sera enregistré désactivé : personne ne le voit tant que vous ne l’activez pas depuis la liste.',
  'wizard.idp.review.pendingTitle': 'Il reste une étape chez VOTRE fournisseur',
  'wizard.idp.review.pendingOidc':
    'À l’enregistrement, nous vous donnerons l’adresse de retour à inscrire chez votre fournisseur. Sans elle, l’authentification ne fonctionnera pas.',
  'wizard.idp.review.pendingSaml':
    'À l’enregistrement, nous vous donnerons l’URL de réponse (ACS) et l’identificateur Sytue, à inscrire dans votre application SAML. Sans eux, l’authentification ne fonctionnera pas.',
  'wizard.idp.done.headingEdit': 'Modifications enregistrées',
  'wizard.idp.done.headingNew': '{name} est prêt',
  'wizard.idp.done.fallbackName': 'Votre fournisseur',
  'wizard.idp.done.savedTitle': 'Enregistré',
  'wizard.idp.done.savedOn':
    'Le fournisseur est actif. Dès que vous aurez terminé l’étape ci-dessous, votre équipe pourra se connecter avec le compte de l’entreprise.',
  'wizard.idp.done.savedOff':
    'Le fournisseur est enregistré mais désactivé. Activez-le depuis la liste une fois l’étape ci-dessous terminée.',
  'wizard.idp.done.pasteTitle': 'Collez ceci dans la configuration de votre fournisseur',
  'wizard.idp.done.pasteOidc':
    'Votre fournisseur ne renverra votre équipe vers Sytue que si cette adresse est inscrite dans l’application que vous avez créée.',
  'wizard.idp.done.pasteSaml':
    'Inscrivez-le dans votre application SAML : sans cela, votre fournisseur ne sait pas où répondre.',
  'wizard.idp.done.redirectUri': 'URL de redirection',
  'wizard.idp.done.acsUrl': 'URL de réponse (ACS)',
  'wizard.idp.done.spEntityId': 'Identificateur Sytue (Entity ID)',
  'wizard.idp.done.metadataUrl': 'Métadonnées Sytue',
  'wizard.idp.done.nextTitle': 'Que faire maintenant',
  'wizard.idp.done.step1Title': 'Inscrivez les valeurs ci-dessus chez votre fournisseur',
  'wizard.idp.done.step1Oidc':
    'Dans votre inscription d’application, à la rubrique URI de redirection (type web). Collez-la telle quelle, sans barre oblique finale en trop.',
  'wizard.idp.done.step1Saml':
    'Dans votre application SAML, aux rubriques « URL de réponse » et « Identificateur ». Collez-les telles quelles.',
  'wizard.idp.done.step2Title': 'Testez avec votre propre compte',
  'wizard.idp.done.step2Body':
    'Ouvrez une fenêtre de navigation privée, allez sur l’écran de connexion de Sytue et utilisez « Se connecter avec votre organisation ». Si vous entrez sans que nous vous demandions de mot de passe Sytue, c’est bien configuré.',
  'wizard.idp.done.step3Title': 'Prévenez votre équipe',
  'wizard.idp.done.step3Body':
    'Désormais, elle se connecte avec le compte de l’entreprise. Qui avait déjà un mot de passe Sytue peut continuer à l’utiliser.',
  'wizard.idp.done.back': 'Revenir aux fournisseurs',

  // --- Asistente: registrar aplicación que entra con Sytue (RegisterOidcAppWizard) ---
  'wizard.oidc.kind.serverTitle': 'Une application avec son propre serveur',
  'wizard.oidc.kind.serverBlurb':
    'L’application tourne sur un serveur et peut garder un mot de passe secret. Nous lui en donnerons un.',
  'wizard.oidc.kind.serverExamples':
    'Grafana · GitLab · Jenkins · Nextcloud · un outil interne avec back-end',
  'wizard.oidc.kind.browserTitle': 'Une application qui tourne dans le navigateur ou sur mobile',
  'wizard.oidc.kind.browserBlurb':
    'Tout son code se trouve sur l’appareil de la personne qui l’utilise : elle ne peut donc rien garder secret. Elle utilisera PKCE, tout aussi sûr dans ce cas.',
  'wizard.oidc.kind.browserExamples':
    'Un site en React ou Vue · une app iOS ou Android · une application de bureau',
  'wizard.oidc.kind.mostCommon': 'Le plus courant',
  'wizard.oidc.effect.signInTitle': 'Votre équipe se connecte avec son compte Sytue',
  'wizard.oidc.effect.signInBody':
    'Un bouton de connexion menant à Sytue apparaîtra dans l’application. Personne n’a besoin d’un mot de passe à part.',
  'wizard.oidc.effect.controlTitle': 'C’est d’ici que vous contrôlez l’accès',
  'wizard.oidc.effect.controlBody':
    'Si quelqu’un quitte l’organisation, il n’entre plus dans l’application. Et vous pouvez retirer l’accès à l’application entière quand vous voulez.',
  'wizard.oidc.effect.minimalTitle': 'L’application ne voit que l’essentiel',
  'wizard.oidc.effect.minimalBody':
    'Nom, adresse e-mail et identifiant. Rien d’autre : ni vos documents, ni votre courrier, ni vos fichiers.',
  'wizard.oidc.err.hasSpace': '« {url} » contient une espace. Collez uniquement l’adresse.',
  'wizard.oidc.err.noWildcards':
    'Les jokers (*) ne sont pas acceptés. Écrivez l’adresse exacte : c’est ce qui empêche un tiers de s’y glisser.',
  'wizard.oidc.err.noFragment':
    'Retirez tout ce qui suit « # » : cette partie n’arrive pas au serveur et n’a pas cours ici.',
  'wizard.oidc.err.notUrl':
    '« {url} » n’est pas une adresse valide. Elle doit commencer par https:// et comporter le domaine.',
  'wizard.oidc.err.insecure':
    'Elle doit commencer par https:// (http:// n’est accepté que sur localhost, pour les tests).',
  'wizard.oidc.err.notWeb': '« {url} » n’est pas une adresse web. Elle doit commencer par https://',
  'wizard.oidc.err.noDomain': 'Il manque le domaine à « {url} ». Vérifiez-la.',
  'wizard.oidc.err.redirectRequired': 'Il nous faut au moins une adresse de retour.',
  'wizard.oidc.err.nameRequired': 'Donnez-lui un nom pour la reconnaître dans la liste.',
  'wizard.oidc.fix.badUrls':
    'Sytue ID a rejeté l’une des adresses. Reprenez-les : elles doivent commencer par https://, sans « # » ni joker.',
  'wizard.oidc.fix.forbidden':
    'Votre compte n’a pas l’habilitation nécessaire pour inscrire des applications dans cette organisation.',
  'wizard.oidc.fix.idpDown':
    'Sytue ID ne répond pas pour le moment. Ce ne sont pas vos valeurs : réessayez dans une minute.',
  'wizard.oidc.fix.generic': 'Nous n’avons pas pu l’inscrire. Revoyez les valeurs et réessayez.',
  'wizard.oidc.toast.saveFailed': 'Impossible de l’inscrire',
  'wizard.oidc.step.app': 'L’application',
  'wizard.oidc.step.urls': 'Adresses',
  'wizard.oidc.step.review': 'Récapitulatif',
  'wizard.oidc.step.done': 'Terminé',
  'wizard.oidc.app.heading': 'Quelle application voulez-vous connecter ?',
  'wizard.oidc.app.description':
    'Grâce à cela, votre équipe pourra s’y connecter avec son compte Sytue, sans mot de passe supplémentaire.',
  'wizard.oidc.app.nameLabel': 'Nom de l’application',
  'wizard.oidc.app.namePlaceholder': 'Grafana de l’équipe données',
  'wizard.oidc.app.nameHint':
    'Uniquement pour que vous la reconnaissiez ici. Vous pouvez reprendre le nom qu’utilise votre équipe.',
  'wizard.oidc.app.whereLegend': 'Où s’exécute-t-elle ?',
  'wizard.oidc.app.whereHint':
    'En cas de doute, choisissez la première : c’est le cas normal des outils installés sur un serveur.',
  'wizard.oidc.urls.heading': 'Où revient votre équipe après s’être identifiée ?',
  'wizard.oidc.urls.description':
    'C’est l’application qui vous donne cette adresse : cherchez « URL de redirection », « Redirect URI » ou « Callback URL » dans son écran de configuration de la connexion.',
  'wizard.oidc.urls.redirectLabel': 'URL de redirection',
  'wizard.oidc.urls.redirectOk': {
    one: 'L’adresse a l’air correcte.',
    other: 'Les adresses ont l’air correctes.',
  },
  'wizard.oidc.urls.redirectHint':
    'Une par ligne, si l’application en a plusieurs (une de test, par exemple).',
  'wizard.oidc.urls.slashTitle':
    'L’erreur la plus fréquente : une barre oblique en trop ou en moins',
  'wizard.oidc.urls.slashBody':
    'Nous comparons l’adresse caractère par caractère. Si l’application envoie « …/callback » et que vous écrivez ici « …/callback/ », la connexion échouera avec « redirect_uri non inscrite ». Copiez-la telle quelle depuis l’application, sans rien ajouter ni retirer. C’est volontaire : cette comparaison exacte est ce qui empêche quelqu’un de détourner la connexion ailleurs.',
  'wizard.oidc.urls.advanced': 'Options avancées',
  'wizard.oidc.google.title': 'Accès aux données comme un compte Google',
  'wizard.oidc.google.body':
    'Pour les apps écrites pour Google Agenda, Drive, Contacts ou l’annuaire Workspace : elles demandent les autorisations Google et reçoivent les données de Sytue. Google n’intervient pas et ne voit rien. Chaque personne qui se connecte à l’app lui donne cet accès à ses données.',
  'wizard.oidc.google.calendar': 'Agenda',
  'wizard.oidc.google.drive': 'Drive',
  'wizard.oidc.google.contacts': 'Contacts',
  'wizard.oidc.google.none': 'Aucun accès',
  'wizard.oidc.google.read': 'Lecture seule',
  'wizard.oidc.google.write': 'Lecture et écriture',
  'wizard.oidc.google.directory': 'Annuaire de l’organisation',
  'wizard.oidc.google.directoryUsers': 'Personnes',
  'wizard.oidc.google.directoryGroups': 'Groupes et les personnes qui en font partie',
  'wizard.oidc.google.directoryHint':
    'En lecture seule, et seulement si la personne qui se connecte à l’app administre l’organisation.',
  'wizard.oidc.summary.google': 'Accès comme compte Google',
  'wizard.oidc.done.googleDiscovery': 'Discovery au format Google',
  'wizard.oidc.urls.logoutLabel': 'URL après déconnexion',
  'wizard.oidc.urls.logoutHint':
    'Facultatif. Où nous emmenons votre équipe si elle se déconnecte depuis l’application. Si vous laissez vide, elle reste dans Sytue.',
  'wizard.oidc.summary.app': 'Application',
  'wizard.oidc.summary.runsOn': 'Où elle s’exécute',
  'wizard.oidc.summary.runsServer': 'Sur son propre serveur (avec clé secrète)',
  'wizard.oidc.summary.runsBrowser': 'Dans le navigateur ou sur mobile (sans clé secrète, PKCE)',
  'wizard.oidc.summary.redirect': 'URL de redirection',
  'wizard.oidc.summary.logout': 'URL après déconnexion',
  'wizard.oidc.summary.sees': 'Données qu’elle verra',
  'wizard.oidc.summary.seesValue': 'Nom, adresse e-mail et identifiant',
  'wizard.oidc.review.heading': 'Vérifiez et inscrivez',
  'wizard.oidc.review.description':
    'Rien n’a encore été créé. Vous pouvez tout changer avant de continuer.',
  'wizard.oidc.review.submit': 'Inscrire l’application',
  'wizard.oidc.review.secretTitle': 'La clé secrète n’est affichée qu’UNE seule fois',
  'wizard.oidc.review.secretBody':
    'À l’inscription, nous vous donnerons un mot de passe pour l’application. Nous ne le conservons pas en clair et nous ne pourrons plus vous le montrer : copiez-le à ce moment-là. S’il se perd, vous en générez un autre depuis la liste, et c’est réglé.',
  'wizard.oidc.review.pkceTitle': 'Sans clé secrète, et c’est très bien',
  'wizard.oidc.review.pkceBody':
    'Une application qui tourne sur l’appareil de la personne qui l’utilise ne peut rien garder secret. Elle utilisera PKCE, qui protège l’échange sans en avoir besoin.',
  'wizard.oidc.done.heading': '{name} peut désormais utiliser Sytue',
  'wizard.oidc.done.fallbackName': 'L’application',
  'wizard.oidc.done.secretTitle': 'Copiez la clé secrète maintenant : elle ne sera plus affichée',
  'wizard.oidc.done.secretBody':
    'Collez-la dans l’application à côté de l’identifiant client. Si vous la perdez, générez-en une nouvelle depuis la liste (l’ancienne cessera de fonctionner).',
  'wizard.oidc.done.secretLabel': 'Clé secrète client',
  'wizard.oidc.done.pasteTitle': 'Collez ceci dans l’application',
  'wizard.oidc.done.pasteBody':
    'Presque toutes ne demandent que les deux premiers : avec l’adresse de Sytue, elles remplissent le reste toutes seules. Si la vôtre demande chaque adresse séparément, elles sont ci-dessous.',
  'wizard.oidc.done.issuer': 'Adresse de Sytue (issuer)',
  'wizard.oidc.done.clientId': 'Identifiant client',
  'wizard.oidc.done.discovery': 'Configuration automatique',
  'wizard.oidc.done.separateTitle':
    'Adresses séparées (si votre application les demande une à une)',
  'wizard.oidc.done.authorization': 'Autorisation',
  'wizard.oidc.done.token': 'Jeton',
  'wizard.oidc.done.userinfo': 'Données de la personne',
  'wizard.oidc.done.jwks': 'Clés de signature (JWKS)',
  'wizard.oidc.done.endSession': 'Déconnexion',
  'wizard.oidc.done.scopes': 'Autorisations (scopes)',
  'wizard.oidc.done.nextTitle': 'Que faire maintenant',
  'wizard.oidc.done.step1Title': 'Collez les valeurs ci-dessus dans l’application',
  'wizard.oidc.done.step1Body':
    'Cherchez-y la rubrique de connexion avec OpenID Connect (ou OAuth) et remplissez-la avec l’adresse de Sytue et l’identifiant client.',
  'wizard.oidc.done.step1BodySecret':
    'Cherchez-y la rubrique de connexion avec OpenID Connect (ou OAuth) et remplissez-la avec l’adresse de Sytue, l’identifiant client et la clé secrète.',
  'wizard.oidc.done.step2Title': 'Testez avec votre propre compte',
  'wizard.oidc.done.step2Body':
    'Ouvrez une fenêtre de navigation privée et entrez dans l’application par le bouton de connexion avec Sytue. Si elle vous ramène à l’application déjà identifié, c’est prêt.',
  'wizard.oidc.done.step3Title': 'Prévenez votre équipe',
  'wizard.oidc.done.step3Body':
    'Désormais, elle se connecte avec son compte Sytue. Si quelqu’un quitte l’organisation, il perd automatiquement l’accès à cette application.',
  'wizard.oidc.done.back': 'Revenir aux applications',

  // --- Asistente: conectar una aplicación (ConnectAppWizard) -----------------
  'wizard.app.effect.portalTitle': 'Elle apparaît dans le portail',
  'wizard.app.effect.portalBody':
    'Votre équipe verra {app} parmi ses applications en se connectant à Sytue.',
  'wizard.app.effect.ssoTitle': 'Ils se connectent avec leur compte Sytue',
  'wizard.app.effect.ssoBody':
    'Plus besoin d’un mot de passe à part pour {app} : on s’y connecte avec le compte Sytue et vos règles d’accès s’appliquent.',
  'wizard.app.effect.scimTitle': 'Arrivées et départs automatiques',
  'wizard.app.effect.scimBody':
    'Quand quelqu’un rejoint ou quitte votre organisation, son compte {app} est créé ou désactivé tout seul.',
  'wizard.app.effect.dataTitle': 'Lecture des données',
  'wizard.app.effect.dataBody':
    'Sytue pourra lire des données de {app} pour les rapports. Il n’écrit ni ne supprime jamais rien.',
  'wizard.app.need.fieldWhere': 'Vous le trouverez dans les paramètres de votre compte {app}.',
  'wizard.app.need.secretWhere':
    'Il se génère dans la console d’administration de {app}. Il vous y faut des droits d’administration.',
  'wizard.app.err.required': 'Il nous faut cette valeur pour continuer.',
  'wizard.app.err.noSpaces': 'Elle ne peut pas contenir d’espaces.',
  'wizard.app.err.noScheme': 'Écrivez-le sans « https:// », juste le nom.',
  'wizard.app.err.noPath': 'Uniquement le nom ou le domaine, sans barres obliques ni chemins.',
  'wizard.app.fix.fieldFallback': 'les valeurs de la connexion',
  'wizard.app.fix.badData':
    'Les valeurs ne concordent pas. Vérifiez « {field} » à l’étape précédente.',
  'wizard.app.fix.rejectedSecret':
    '{app} a rejeté « {secret} » : il a peut-être expiré ou ne dispose pas d’assez d’habilitations. Générez-en un nouveau et recollez-le.',
  'wizard.app.fix.rejected':
    '{app} a rejeté la connexion. Vérifiez que l’application autorise l’accès depuis Sytue.',
  'wizard.app.fix.notFound':
    'Nous n’avons pas trouvé ce compte {app}. Vérifiez « {field} » : c’est souvent une faute de frappe.',
  'wizard.app.fix.down':
    '{app} ne répond pas pour le moment. Ce ne sont pas vos valeurs : réessayez dans une minute.',
  'wizard.app.fix.generic':
    'Nous n’avons pas pu nous connecter. Revoyez les valeurs de l’étape précédente et réessayez.',
  'wizard.app.fix.alreadyConnected':
    'Ce compte {app} est déjà connecté. Utilisez la connexion existante, ou reconnectez-la depuis la liste si elle ne fonctionne plus.',
  'wizard.app.toast.activateFailed': 'Impossible de l’activer',
  'wizard.app.fix.activateBadData':
    'Vérifiez les valeurs de l’étape « Configurer » : nous n’avons pas pu déclarer la connexion.',
  'wizard.app.fix.activateIdpDown':
    'Sytue ID ne répond pas pour le moment. Réessayez dans une minute.',
  'wizard.app.fix.activateGeneric': 'Quelque chose a échoué en chemin. Réessayez.',
  'wizard.app.step.choose': 'Choisir',
  'wizard.app.step.explain': 'Ce qui va changer',
  'wizard.app.step.configure': 'Configurer',
  'wizard.app.step.test': 'Tester',
  'wizard.app.step.review': 'Récapitulatif',
  'wizard.app.step.done': 'Terminé',
  'wizard.app.choose.heading': 'Quelle application voulez-vous connecter ?',
  'wizard.app.choose.description':
    'Choisissez l’une des applications qu’utilise déjà votre équipe. Nous vous guidons pour le reste : nul besoin de connaître le SSO ni le SCIM.',
  'wizard.app.choose.searchAria': 'Rechercher une application',
  'wizard.app.choose.searchPlaceholder': 'Rechercher par nom ou catégorie…',
  'wizard.app.choose.noResults': 'Aucune application ne porte ce nom. Essayez un autre nom.',
  'wizard.app.choose.alreadyConnected': 'Déjà connectée',
  'wizard.app.explain.heading': 'Voici ce que vous allez activer dans {app}',
  'wizard.app.explain.headingFallback': 'Voici ce qui va se passer',
  'wizard.app.explain.description':
    'Rien de tout cela ne s’applique encore : vous le configurez et le testez d’abord.',
  'wizard.app.explain.needTitle': 'Ayez ceci sous la main avant de continuer',
  'wizard.app.configure.heading': 'Valeurs de votre {app}',
  'wizard.app.configure.headingFallback': 'Valeurs de la connexion',
  'wizard.app.configure.description':
    'Seulement l’indispensable. Sous chaque champ nous vous disons où le trouver, et nous vérifions au fil de la saisie.',
  'wizard.app.configure.nameLabel': 'Nom de la connexion',
  'wizard.app.configure.nameError': 'Donnez-lui un nom pour la reconnaître.',
  'wizard.app.configure.nameHint':
    'Il n’apparaît qu’ici, dans la console. Vous pouvez garder celui que nous proposons.',
  'wizard.app.configure.formatOk': 'Format correct.',
  'wizard.app.configure.secretStored':
    'Il est stocké chiffré et n’est plus jamais affiché : nous non plus ne pouvons pas le lire. S’il change un jour, vous le remplacez par un nouveau.',
  'wizard.app.oauth.title': 'Connectez-vous avec votre compte {app}',
  'wizard.app.oauth.body':
    'Nous vous emmènerons sur {app} pour que vous approuviez l’accès. Vous n’avez ni à créer ni à coller la moindre information d’identification.',
  'wizard.app.oauth.willAuthorize': 'Vous allez autoriser :',
  'wizard.app.oauth.revocable':
    'L’autorisation expire d’elle-même et vous pouvez la retirer quand vous voulez, d’ici ou depuis {app}.',
  'wizard.app.test.heading': 'Vérifions que Sytue atteint {app}',
  'wizard.app.test.headingFallback': 'Vérifions la connexion',
  'wizard.app.test.description':
    'C’est un appel de test avec les valeurs que vous avez saisies. Rien n’est encore activé pour votre équipe.',
  'wizard.app.test.okTitle': 'Connexion correcte',
  'wizard.app.test.okBody': 'Nous avons parlé à {app} et elle a répondu. Vous pouvez l’activer.',
  'wizard.app.test.failTitle': 'Nous n’avons pas pu nous connecter',
  'wizard.app.test.reviewData': 'Revoir les valeurs',
  'wizard.app.test.idleHelp':
    'Appuyez sur « Tester la connexion » et nous contrôlons les valeurs auprès de {app}. Si quelque chose ne va pas, nous vous disons exactement quoi changer.',
  'wizard.app.test.run': 'Tester la connexion',
  'wizard.app.test.rerun': 'Tester à nouveau',
  'wizard.app.test.skipHint':
    'Vous pouvez continuer sans tester, mais mieux vaut vérifier maintenant.',
  'wizard.app.summary.app': 'Application',
  'wizard.app.summary.name': 'Nom de la connexion',
  'wizard.app.summary.secretSaved': 'Enregistré (non affiché)',
  'wizard.app.summary.secretNone': 'Sans jeton',
  'wizard.app.summary.willEnable': 'Sera activé',
  'wizard.app.summary.test': 'Vérification',
  'wizard.app.summary.testOk': 'Connexion testée avec succès',
  'wizard.app.summary.testFail': 'Le test a échoué',
  'wizard.app.summary.testNone': 'Non testée',
  'wizard.app.review.heading': 'Vérifiez et activez',
  'wizard.app.review.description':
    'Voici ce que nous allons appliquer. Vous pouvez tout changer avant de continuer.',
  'wizard.app.review.activate': 'Activer {app}',
  'wizard.app.review.activateFallback': 'Activer',
  'wizard.app.review.note':
    'Une fois activée, {app} apparaît dans le portail de votre équipe et nous déclarons la connexion. Vous pouvez la désactiver quand vous voulez : rien n’est supprimé dans {app}.',
  'wizard.app.done.heading': '{app} est désormais connectée',
  'wizard.app.done.headingFallback': 'Connexion prête',
  'wizard.app.done.okTitle': 'Tout s’est bien passé',
  'wizard.app.done.okBody': 'La connexion est active et votre équipe en dispose déjà.',
  'wizard.app.done.nextTitle': 'Que faire maintenant',
  'wizard.app.done.step1Title': 'Vérifiez qu’elle apparaît dans le portail',
  'wizard.app.done.step1Body':
    'Ouvrez le lanceur d’applications de Sytue : {app} s’affiche à côté du reste de la suite pour toute personne qui y a accès.',
  'wizard.app.done.step2Title': 'Testez la connexion',
  'wizard.app.done.step2Body':
    'Entrez dans {app} avec votre compte Sytue. Si elle vous laisse passer sans vous demander de mot de passe {app}, c’est bien configuré.',
  'wizard.app.done.step2BodyLaunch':
    'Entrez dans {app} depuis le bouton ci-dessous avec votre compte Sytue. Si elle vous laisse passer sans vous demander de mot de passe {app}, c’est bien configuré.',
  'wizard.app.done.step3Title': 'Laissez les comptes se synchroniser',
  'wizard.app.done.step3Body':
    'La première synchronisation se lance toute seule. Depuis la carte de {app}, vous pouvez voir l’état ou en forcer une autre.',
  'wizard.app.done.oidcTitle': 'Copiez-les maintenant : elles ne seront plus affichées',
  'wizard.app.done.oidcBody':
    'Collez ces informations d’identification dans les paramètres de connexion OIDC de {app}.',
  'wizard.app.done.samlTitle': 'Métadonnées SAML de Sytue',
  'wizard.app.done.samlBody': 'Inscrivez cette adresse dans les paramètres SSO de {app}.',
  'wizard.app.done.back': 'Revenir aux intégrations',
  'wizard.app.done.open': 'Ouvrir {app}',

  // --- Asistente: regla de acceso condicional (AccessPolicyWizard) -----------
  'wizard.accessPolicy.andMore': { one: '{count} autre', other: '{count} autres' },
  'wizard.accessPolicy.aGroup': 'un groupe',
  'wizard.accessPolicy.aUser': 'une personne',
  'wizard.accessPolicy.who.everyone': 'toute personne de votre organisation',
  'wizard.accessPolicy.who.nobodyYet': 'personne pour l’instant (vous n’avez choisi personne)',
  'wizard.accessPolicy.cond.outside': {
    one: 'la connexion vient de l’extérieur du réseau que vous avez indiqué (par exemple depuis chez soi, un hôtel ou un mobile)',
    other:
      'la connexion vient de l’extérieur des réseaux que vous avez indiqués (par exemple depuis chez soi, un hôtel ou un mobile)',
  },
  'wizard.accessPolicy.cond.inside': {
    one: 'la connexion vient du réseau que vous avez indiqué',
    other: 'la connexion vient des réseaux que vous avez indiqués',
  },
  'wizard.accessPolicy.cond.untrusted': 'l’appareil n’est pas marqué comme fiable',
  'wizard.accessPolicy.cond.apps': 'l’application ouverte est {apps}',
  'wizard.accessPolicy.cond.anyDay': 'n’importe quel jour',
  'wizard.accessPolicy.cond.scheduleDays': 'la tentative a lieu le {days}',
  'wizard.accessPolicy.cond.scheduleHours':
    'la tentative a lieu le {days} entre {from} et {to} (UTC)',
  'wizard.accessPolicy.what.block': 'ne pourra pas se connecter',
  'wizard.accessPolicy.what.mfa': 'devra confirmer son identité avec un second facteur',
  'wizard.accessPolicy.what.allow': 'se connectera sans autre vérification',
  'wizard.accessPolicy.sentence.always':
    'Avec cette règle, {who} {what} à chaque tentative de connexion.',
  'wizard.accessPolicy.sentence.when': 'Avec cette règle, {who} {what} si {when}.',
  'wizard.accessPolicy.sentenceTitle': 'La règle, en une phrase',
  'wizard.accessPolicy.suggest.block': 'Bloquer',
  'wizard.accessPolicy.suggest.mfa': 'Exiger une vérification',
  'wizard.accessPolicy.suggest.allow': 'Autoriser',
  'wizard.accessPolicy.suggest.withCondition': '{verb} si {condition}',
  'wizard.accessPolicy.suggest.plain': '{verb} l’accès',
  'wizard.accessPolicy.err.badCidr':
    '« {range} » n’est pas une plage réseau valide. Écrivez le réseau et sa taille : 203.0.113.0/24 pour tout un bureau, ou 198.51.100.7/32 pour une seule adresse.',
  'wizard.accessPolicy.err.bothTimes':
    'Indiquez les deux heures : à partir de quand et jusqu’à quand.',
  'wizard.accessPolicy.fix.badData':
    'Le service a rejeté l’une des valeurs. Vérifiez les plages réseau à l’étape « Quand ».',
  'wizard.accessPolicy.fix.forbidden':
    'Votre compte n’a pas l’habilitation nécessaire pour modifier les règles d’accès de cette organisation.',
  'wizard.accessPolicy.fix.idpDown':
    'Sytue ID ne répond pas pour le moment. Réessayez dans une minute.',
  'wizard.accessPolicy.risk.allowTitle': 'Cette règle ne peut enfermer personne dehors',
  'wizard.accessPolicy.risk.allowBody':
    'Les règles qui laissent passer ne peuvent pas vous couper l’accès : elles ne font qu’une exception à des règles plus strictes.',
  'wizard.accessPolicy.risk.lockoutTitle': 'Cette règle exclurait toute votre organisation',
  'wizard.accessPolicy.risk.lockoutBody':
    '{sentence} Plus personne ne pourrait se connecter à Sytue, y compris vous, et vous ne pourriez pas non plus entrer dans cette console pour faire marche arrière. Ajoutez une condition à l’étape « Quand », ou excluez votre groupe d’administration à l’étape « Qui ».',
  'wizard.accessPolicy.risk.affectsYouTitle': 'Cette règle vous concerne aussi',
  'wizard.accessPolicy.risk.noExitTitle': 'Vous n’avez laissé aucune sortie de secours',
  'wizard.accessPolicy.risk.noExitBody':
    '{sentence} Si elle finit par vous toucher, vous n’aurez plus accès à la console et personne ne pourra corriger cela. Revenez à l’étape « Qui » et excluez votre groupe d’administration : il pourra toujours entrer, même quand la règle s’applique.',
  'wizard.accessPolicy.risk.noExitBodyMfa':
    '{sentence} Si elle finit par vous toucher, vous n’aurez plus accès à la console et personne ne pourra corriger cela. Attention : qui n’a pas encore configuré la vérification en deux étapes devra la configurer pour pouvoir se connecter. Revenez à l’étape « Qui » et excluez votre groupe d’administration : il pourra toujours entrer, même quand la règle s’applique.',
  'wizard.accessPolicy.risk.hasExitTitle': 'Vous avez une sortie de secours',
  'wizard.accessPolicy.risk.hasExitBody':
    '{sentence} Sont exemptés : {exempt}. Ils pourront se connecter même quand la règle s’applique. Vérifiez que vous pouvez vous connecter avec l’un de ces comptes avant de partir.',
  'wizard.accessPolicy.risk.hasExitBodyMfa':
    '{sentence} Sont exemptés : {exempt}. Ils pourront se connecter même quand la règle s’applique. Attention : qui n’a pas encore configuré la vérification en deux étapes devra la configurer pour pouvoir se connecter. Vérifiez que vous pouvez vous connecter avec l’un de ces comptes avant de partir.',
  'wizard.accessPolicy.pick.filterPlaceholder': 'Filtrer…',
  'wizard.accessPolicy.pick.filterAria': 'Filtrer la liste',
  'wizard.accessPolicy.pick.noMatches': 'Aucune correspondance.',
  'wizard.accessPolicy.action.mfaTitle': 'Lui demander une vérification de plus',
  'wizard.accessPolicy.action.mfaBody':
    'La personne entre, mais elle doit d’abord confirmer son identité avec son second facteur (l’application mobile ou la clé de sécurité). C’est le cas le plus courant.',
  'wizard.accessPolicy.action.blockTitle': 'Ne pas la laisser entrer',
  'wizard.accessPolicy.action.blockBody':
    'Elle verra un message d’accès refusé et ne pourra pas continuer. À utiliser pour couper des situations qui ne devraient jamais se produire.',
  'wizard.accessPolicy.action.allowTitle': 'La laisser passer, tout simplement',
  'wizard.accessPolicy.action.allowBody':
    'Elle entre directement. Cela sert à faire une exception à une autre règle plus stricte, par exemple depuis le réseau du bureau.',
  'wizard.accessPolicy.step.who': 'Qui',
  'wizard.accessPolicy.step.when': 'Quand',
  'wizard.accessPolicy.step.what': 'Ce qui se passe',
  'wizard.accessPolicy.step.review': 'Récapitulatif',
  'wizard.accessPolicy.step.done': 'Terminé',
  'wizard.accessPolicy.who.heading': 'Qui cette règle concerne-t-elle ?',
  'wizard.accessPolicy.who.description':
    'Commencez par décider à qui elle s’applique. En dessous, vous pouvez mettre hors de portée les personnes qu’elle ne doit jamais concerner.',
  'wizard.accessPolicy.who.allTitle': 'Tout le monde',
  'wizard.accessPolicy.who.allBody':
    'Elle s’applique à toute personne qui se connecte à votre organisation.',
  'wizard.accessPolicy.who.someTitle': 'Seulement certaines personnes ou certains groupes',
  'wizard.accessPolicy.who.someBody':
    'Elle ne s’applique qu’à qui vous choisissez. Les autres ne s’en aperçoivent pas.',
  'wizard.accessPolicy.who.groupsLabel': 'Groupes concernés',
  'wizard.accessPolicy.who.usersLabel': 'Personnes concernées',
  'wizard.accessPolicy.who.noGroups': 'Il n’y a pas encore de groupes dans votre organisation.',
  'wizard.accessPolicy.who.noUsers': 'Personne à afficher.',
  'wizard.accessPolicy.who.pickAtLeastOne':
    'Choisissez au moins un groupe ou une personne, ou revenez à « Tout le monde ».',
  'wizard.accessPolicy.exempt.heading': 'Qui est toujours exempté',
  'wizard.accessPolicy.exempt.description':
    'C’est votre sortie de secours : ces comptes entrent même quand la règle s’applique. Excluez ici votre groupe d’administration pour ne pas perdre l’accès à la console.',
  'wizard.accessPolicy.exempt.groupsLabel': 'Groupes exemptés',
  'wizard.accessPolicy.exempt.usersLabel': 'Personnes exemptées',
  'wizard.accessPolicy.exempt.none':
    'Vous n’avez exempté personne. Si cette règle finit par vous concerner, vous serez enfermé dehors et ne pourrez pas revenir en arrière.',
  'wizard.accessPolicy.exempt.some': 'Sont exemptés : {names}. Ils pourront toujours se connecter.',
  'wizard.accessPolicy.when.heading': 'Dans quelles situations s’applique-t-elle ?',
  'wizard.accessPolicy.when.description':
    'Ne cochez que ce dont vous avez besoin. Si vous ne cochez rien, la règle s’applique chaque fois que ces personnes tentent de se connecter.',
  'wizard.accessPolicy.when.networkTitle': 'Depuis quel réseau elles se connectent',
  'wizard.accessPolicy.when.networkBody':
    'Écrivez les réseaux que vous connaissez (celui de votre bureau, le VPN…) et choisissez si la règle doit agir à l’intérieur ou à l’extérieur.',
  'wizard.accessPolicy.when.networksLabel': 'Réseaux connus',
  'wizard.accessPolicy.when.networksOk': {
    one: '{count} réseau reconnu.',
    other: '{count} réseaux reconnus.',
  },
  'wizard.accessPolicy.when.networksHint':
    'Un par ligne. C’est la personne qui gère le réseau de votre entreprise qui vous les donne. Laissez vide pour ne pas regarder le réseau.',
  'wizard.accessPolicy.when.outsideTitle': 'Quand elles sont À L’EXTÉRIEUR de ces réseaux',
  'wizard.accessPolicy.when.outsideBody':
    'C’est l’usage normal : protéger ce qui se passe hors du bureau (domicile, hôtels, réseaux publics).',
  'wizard.accessPolicy.when.insideTitle': 'Quand elles sont À L’INTÉRIEUR de ces réseaux',
  'wizard.accessPolicy.when.insideBody':
    'Elle ne s’applique qu’à qui se connecte depuis ces réseaux. Utile avec l’action « la laisser passer, tout simplement ».',
  'wizard.accessPolicy.when.deviceTitle': 'Depuis quel appareil',
  'wizard.accessPolicy.when.deviceSwitch': 'Uniquement quand l’appareil n’est pas fiable',
  'wizard.accessPolicy.when.deviceBody':
    'Chacun marque ses appareils habituels comme fiables depuis « Appareils ». Avec cette option activée, la règle n’agit que lorsqu’on se connecte depuis un appareil non marqué : un ordinateur prêté, un nouveau mobile, un cybercafé.',
  'wizard.accessPolicy.when.appsTitle': 'Dans quelles applications',
  'wizard.accessPolicy.when.appsLabel': 'Applications',
  'wizard.accessPolicy.when.appsHint':
    'Identifiants des applications, séparés par des espaces. Laissez vide pour l’appliquer à toutes (le plus courant).',
  'wizard.accessPolicy.when.timeTitle': 'À quel moment',
  'wizard.accessPolicy.when.timeBody':
    'Laissez les jours décochés et les heures vides pour ne pas regarder le calendrier. Les heures sont en UTC, pas dans l’heure locale de chacun.',
  'wizard.accessPolicy.when.daysLegend': 'Jours',
  'wizard.accessPolicy.when.from': 'De',
  'wizard.accessPolicy.when.to': 'À',
  'wizard.accessPolicy.when.soFarTitle': 'Voilà où nous en sommes',
  'wizard.accessPolicy.when.soFarNone':
    'Sans conditions, la règle s’appliquera chaque fois que ces personnes tenteront de se connecter.',
  'wizard.accessPolicy.when.soFarSome': 'Elle s’appliquera si {when}.',
  'wizard.accessPolicy.what.heading': 'Que voulez-vous qu’il se passe dans ces cas ?',
  'wizard.accessPolicy.what.description':
    'Choisissez ce que trouve la personne quand la règle s’applique.',
  'wizard.accessPolicy.what.strictestWins':
    'Si plusieurs règles s’appliquent en même temps, la plus stricte l’emporte : bloquer bat exiger une vérification, et exiger une vérification bat laisser passer.',
  'wizard.accessPolicy.summary.who': 'Qui elle concerne',
  'wizard.accessPolicy.summary.exempt': 'Qui est exempté',
  'wizard.accessPolicy.summary.nobody': 'Personne',
  'wizard.accessPolicy.summary.when': 'Quand elle s’applique',
  'wizard.accessPolicy.summary.whenAlways': 'Chaque fois qu’ils tentent de se connecter',
  'wizard.accessPolicy.summary.whenSome': 'Si {when}',
  'wizard.accessPolicy.summary.what': 'Ce qui se passe',
  'wizard.accessPolicy.summary.state': 'État',
  'wizard.accessPolicy.summary.stateOn': 'Elle s’appliquera dès que vous l’enregistrerez',
  'wizard.accessPolicy.summary.stateOff': 'Enregistrée sans être appliquée',
  'wizard.accessPolicy.review.headingNew': 'Vérifiez et enregistrez la règle',
  'wizard.accessPolicy.review.headingEdit': 'Vérifiez les modifications',
  'wizard.accessPolicy.review.description':
    'Voici ce que nous allons appliquer. Vous pouvez tout changer avant d’enregistrer.',
  'wizard.accessPolicy.review.saveNew': 'Créer la règle',
  'wizard.accessPolicy.review.saveEdit': 'Enregistrer les modifications',
  'wizard.accessPolicy.review.understood':
    'Je comprends que personne ne pourra se connecter et je veux l’enregistrer quand même',
  'wizard.accessPolicy.review.nameLabel': 'Nom de la règle',
  'wizard.accessPolicy.review.nameHint':
    'C’est ainsi que vous la verrez dans la liste. Si vous laissez vide, nous l’appellerons « {suggested} ».',
  'wizard.accessPolicy.review.priorityLabel': 'Ordre d’évaluation',
  'wizard.accessPolicy.review.priorityHint':
    'Cela ne change que l’ordre dans lequel les règles sont examinées : le plus petit numéro passe en premier. Vous pourrez la déplacer ensuite depuis la liste avec les flèches.',
  'wizard.accessPolicy.review.enableLabel': 'Appliquer la règle dès maintenant',
  'wizard.accessPolicy.review.enableOn': 'Elle commencera à être évaluée à la prochaine connexion.',
  'wizard.accessPolicy.review.enableOff':
    'Elle sera enregistrée désactivée : vous pouvez la préparer maintenant et l’activer quand vous voulez depuis la liste.',
  'wizard.accessPolicy.done.headingNew': 'Règle créée',
  'wizard.accessPolicy.done.headingEdit': 'Modifications enregistrées',
  'wizard.accessPolicy.done.bodyOn': '{sentence} Elle est déjà évaluée à chaque connexion.',
  'wizard.accessPolicy.done.bodyOff':
    '{sentence} Elle est enregistrée mais désactivée : activez-la depuis la liste quand vous voulez.',
  'wizard.accessPolicy.done.checkTitle': 'Vérifiez-le avant de partir',
  'wizard.accessPolicy.done.checkBody':
    'Ouvrez une fenêtre de navigation privée et connectez-vous avec un compte concerné par la règle. Vous verrez ainsi la même chose que votre équipe et confirmerez que vous avez toujours accès.',
  'wizard.accessPolicy.done.checkBodyExempt':
    'Ouvrez une fenêtre de navigation privée et connectez-vous avec un compte concerné par la règle. Vous verrez ainsi la même chose que votre équipe et confirmerez que vous avez toujours accès avec les comptes exemptés ({names}).',
  'wizard.accessPolicy.done.back': 'Revenir aux règles',

  // --- Administration de la plateforme (portée globale) ---
  'nav.platform': 'Plateforme',
  'page.platform': 'Administration de la plateforme',
  // Conexiones con terceros (credenciales OAuth de la plataforma)
  'conn.title': 'Connexions avec des tiers',
  'conn.intro':
    'Identifiants avec lesquels Sytue se présente à chaque fournisseur. Avec eux, connecter ou migrer depuis Google Workspace ou Microsoft 365 tient en un clic pour vos clients. Sans eux, chaque organisation doit enregistrer sa propre application auprès du fournisseur.',
  'conn.add': 'Ajouter un fournisseur',
  'conn.edit': 'Modifier',
  'conn.remove': 'Retirer',
  'conn.empty': 'Aucun fournisseur configuré pour l’instant',
  'conn.emptyBody':
    'Tant qu’aucun n’est enregistré, chaque connexion dépend des identifiants apportés par le client.',
  'conn.redirectUri': 'URI de redirection à enregistrer chez le fournisseur',
  'conn.redirectUriHelp':
    'La même pour tous. Une non-concordance est la cause la plus fréquente d’un consentement échoué, et le fournisseur ne signale que « redirect_uri_mismatch ».',
  // Cómo conseguir el par de credenciales de cada proveedor: cuatro pasos dentro
  // del propio diálogo, que es donde hacen falta.
  'conn.guide.step1': 'Ouvrez la console développeur de {provider} et créez une application OAuth.',
  'conn.guide.open': 'Ouvrir la console',
  'conn.guide.type': 'Type d’application',
  'conn.guide.step2': 'Enregistrez là-bas cette URL de retour, telle quelle :',
  'conn.guide.copy': 'Copier',
  'conn.guide.copied': 'Copiée',
  'conn.guide.step3': 'Copiez l’identifiant client et le secret qu’elle vous donne.',
  'conn.guide.step4':
    'Collez-les ci-dessous et enregistrez. Le secret est chiffré et ne sera plus affiché.',
  'conn.guide.troubleshoot':
    '« invalid_client » signifie que l’identifiant client ne correspond pas à celui de là-bas ; « redirect_uri_mismatch », que l’URL ci-dessus ne correspond pas.',
  'nav.connections': 'Connexions',
  'conn.col.provider': 'Fournisseur',
  'conn.col.secret': 'Secret',
  'conn.col.updated': 'Dernière modification',
  'conn.secret.set': 'Enregistré',
  'conn.secret.public': 'Client public (PKCE)',
  'conn.addTitle': 'Enregistrer l’application d’un fournisseur',
  'conn.editTitle': 'Modifier les identifiants',
  'conn.field.provider': 'Fournisseur',
  'conn.field.secretHelp':
    'Laissez vide si le fournisseur a enregistré l’application comme client public reposant uniquement sur PKCE.',
  'conn.field.secretKeepHelp':
    'Laissez vide pour conserver le secret enregistré. Beaucoup de fournisseurs ne l’affichent qu’une fois.',
  'conn.toast.removed': 'Fournisseur retiré',
  'conn.toast.failed': 'Enregistrement impossible',
  'conn.error.forbidden': 'Réservé à l’administration de la plateforme',
  'conn.error.forbiddenBody':
    'Ces identifiants servent à tous les clients : ils exigent la liste d’autorisation de la plateforme et un second facteur.',
  'conn.error.unavailable': 'Non configuré dans ce déploiement',
  'conn.error.unavailableBody':
    'Le jeton d’opérateur de Sytue Integrations est absent : impossible de gérer les identifiants d’ici.',
  'conn.templates.title': 'Disponibilité des intégrations dans la suite',
  'conn.templates.intro':
    'Activez ou désactivez la disponibilité de chaque connecteur pour l’ensemble de la suite et des organisations. Seules les intégrations activées ici apparaîtront dans Sytue Admin pour être connectées ou migrées.',
  'conn.templates.empty': 'Aucune intégration dans le catalogue',
  'conn.templates.emptyBody': 'Le catalogue global de connecteurs n’a pas de modèles enregistrés.',
  'conn.templates.tableCaption': 'Disponibilité des intégrations',

  'platform.tab.orgs': 'Organisations',
  'platform.tab.usage': 'Utilisation',
  'platform.tab.merges': 'Fusions',

  // Visor de lo que está fallando (mig 0049): problemas agrupados, no líneas.
  'platform.tab.versions': 'Versions',
  'platform.versions.title': 'Ce qui tourne',
  'platform.versions.unavailable': 'Les versions n’ont pas pu être lues',
  'platform.versions.empty': 'Aucun composant à vérifier',
  'platform.versions.emptyHint':
    'Le chart n’a transmis aucun catalogue de composants : il n’y a donc personne à interroger. Vérifiez global.components dans le chart parapluie.',
  'platform.versions.refresh': 'Actualiser',
  'platform.versions.upToDate': 'À jour',
  'platform.versions.behind': 'Décalée',
  'platform.versions.kind.service': 'service',
  'platform.versions.kind.surface': 'web',
  'platform.versions.col.component': 'Composant',
  'platform.versions.col.release': 'Version',
  'platform.versions.col.commit': 'Commit',
  'platform.versions.col.status': 'État',
  'platform.versions.kpi.expected': 'Version majoritaire',
  'platform.versions.kpi.upToDate': 'À jour',
  'platform.versions.kpi.behind': 'Décalées',
  'platform.versions.kpi.silent': 'Sans réponse',
  'platform.tab.logs': 'Ce qui échoue',
  'logs.kpi.errors1h': 'Erreurs sur la dernière heure',
  'logs.kpi.errors1hHint': 'Si ce n’est pas zéro, quelque chose se passe en ce moment.',
  'logs.kpi.errors24h': 'Erreurs (24 h)',
  'logs.kpi.warns24h': 'Avertissements (24 h)',
  'logs.kpi.services': 'Services touchés',
  'logs.kpi.servicesHint': 'Sur les onze de la suite.',
  'logs.trend.title': 'Dernières 24 heures',
  'logs.trend.label': 'Erreurs et avertissements par heure sur les dernières 24 heures',
  'logs.trend.footer':
    'Erreurs en rouge, avertissements en dessous. Les heures vides sont dessinées aussi.',
  'logs.trend.errors': {
    one: '{count} erreur',
    other: '{count} erreurs',
  },
  'logs.trend.warns': {
    one: '{count} avertissement',
    other: '{count} avertissements',
  },
  'logs.list.title': 'Problèmes, regroupés',
  'logs.filter.level': 'Niveau',
  'logs.filter.allLevels': 'Erreurs et avertissements',
  'logs.filter.service': 'Service',
  'logs.filter.allServices': 'Tous les services',
  'logs.filter.search': 'Rechercher dans le message',
  'logs.level.error': 'Erreur',
  'logs.level.warn': 'Avertissement',
  'logs.times': 'fois',
  'logs.since': 'depuis {when}',
  'logs.last': 'dernière {when}',
  'logs.showDetail': 'Détail',
  'logs.hideDetail': 'Masquer',
  'logs.empty': 'Rien n’échoue',
  'logs.emptyHint': 'Aucune erreur ni avertissement sur la fenêtre choisie.',
  'logs.unavailable': 'Le journal ne peut pas être lu',
  'logs.unavailableHint':
    'Sytue ID n’a pas répondu. Les services continuent d’y écrire ; c’est cette vue qui est en panne.',
  'platform.tab.admins': 'Admins globaux',
  'platform.orgs.title': 'Toutes les organisations',
  'platform.orgs.filter': 'Filtrer par nom ou identifiant',
  'platform.orgs.empty': 'Aucune organisation ne correspond au filtre.',
  'platform.col.org': 'Organisation',
  'platform.col.status': 'Statut',
  'platform.col.capacity': 'Personnes / places',
  'platform.col.owner': 'Propriété',
  'platform.col.actions': 'Actions',
  'platform.col.merge': 'Fusion',
  'platform.col.progress': 'Progression',
  'platform.col.email': 'E-mail',
  'platform.col.reason': 'Motif',
  'platform.col.since': 'Depuis',
  'platform.status.active': 'Active',
  'platform.status.suspended': 'Suspendue',
  'platform.status.deleted': 'Supprimée',
  'platform.status.merged': 'Fusionnée',
  'platform.action.grantSeats': 'Accorder des places',
  'platform.action.suspend': 'Suspendre',
  'platform.action.delete': 'Supprimer',
  'platform.prompt.deleteTitle': 'Supprimer cette organisation',
  'platform.prompt.deleteHint':
    'Elle cesse de fonctionner et disparaît du quotidien. Ses traces sont conservées pour pouvoir répondre à ce qu’elle est devenue, et la réactiver la rétablit. Nécessite la signature d’un autre compte d’administration globale.',
  'platform.action.reactivate': 'Réactiver',
  'platform.action.merge': 'Fusionner',
  'platform.action.resume': 'Reprendre',
  'platform.usage.orgs': 'Organisations',
  'platform.usage.orgsActive': 'Actives',
  'platform.usage.orgsSuspended': 'Suspendues',
  'platform.usage.users': 'Personnes actives',
  'platform.usage.users30d': 'Connectés (30 jours)',
  'platform.usage.seatsSold': 'Places vendues',
  'platform.usage.seatsGranted': 'Places offertes',
  'platform.usage.subs': 'Abonnements actifs',
  'platform.merges.title': "Fusions d'organisations",
  'platform.merges.empty': "Aucune fusion n'a encore été effectuée.",
  'platform.merge.state.pending': 'En attente',
  'platform.merge.state.running': 'En cours',
  'platform.merge.state.completed': 'Terminée',
  'platform.merge.state.failed': 'Échouée',
  'platform.merge.state.aborted': 'Annulée',
  'platform.admins.title': 'Administration de la plateforme',
  'platform.seats.count': 'Places',
  'platform.seats.kind': 'Type',
  'platform.seats.kind.goodwill': 'Geste commercial',
  'platform.seats.kind.employee': 'Employé Sytue',
  'platform.seats.kind.trial': 'Essai',
  'platform.seats.kind.migration': 'Migration',
  'platform.seats.reason': 'Motif (obligatoire)',
  'platform.seats.expires': 'Expire (facultatif)',
  'platform.merge.warning':
    "La fusion est irréversible : les personnes et toutes les données de l'organisation source passent à celle de destination, et la source est fermée.",
  'platform.merge.target': 'Organisation de destination',
  'platform.merge.confirm': 'Saisissez {slug} pour confirmer',
  'platform.merge.checking': 'Vérification de la faisabilité de cette fusion…',
  'platform.merge.checkFailed':
    'Impossible de vérifier si cette fusion est possible. Rien n’a été demandé ; réessayez dans un instant.',
  'platform.merge.supported':
    'Aucun blocage parmi ceux que cette version sait détecter n’a été trouvé. Tout est revérifié à l’approbation et juste avant de commencer ; si quelque chose qui entre en conflit apparaît pendant le déplacement, la fusion s’arrête sans rien perdre et peut être reprise. Si, à la reprise, elle s’arrête de nouveau sur la même clé en double, reprendre ne règle rien : il faut le résoudre dans la base de ce service, et d’ici là aucune des deux organisations ne peut geler de sources ni ouvrir le coffre, Matrix ou l’entrée privée.',
  'platform.merge.blocked.title': 'Cette fusion n’est pas prise en charge dans cette version',
  'platform.merge.blocked.hint':
    'Rien n’a été demandé et personne n’a été sollicité pour l’approuver. Voici ce que cette version ne sait pas déplacer :',
  'platform.merge.unverified.title': 'Impossible de vérifier si cette fusion est possible',
  'platform.merge.unverified.hint':
    'Rien n’a été demandé. Ce qui n’a pas pu être vérifié n’est pas considéré comme bon ; chaque service indique s’il suffit de réessayer ou s’il faut le corriger de son côté :',
  'platform.merge.blocked.org.source': 'Source',
  'platform.merge.blocked.org.target': 'Destination',
  'platform.merge.blocked.people': { one: '{count} personne', other: '{count} personnes' },
  'platform.merge.blocked.rows': {
    one: '{count} enregistrement',
    other: '{count} enregistrements',
  },
  'platform.merge.blocked.gone': {
    one: '{count} n’a plus de compte et ne peut rien libérer : cela bloque jusqu’à ce que Sytue sache le retirer',
    other:
      '{count} n’ont plus de compte et ne peuvent rien libérer : cela bloque jusqu’à ce que Sytue sache le retirer',
  },
  'platform.merge.blocked.restorable': {
    one: '{count} a un compte fermé mais encore restaurable : tant qu’il reste fermé, la personne ne peut rien faire, mais l’administration de son organisation peut le restaurer dans le délai',
    other:
      '{count} ont un compte fermé mais encore restaurable : tant qu’il reste fermé, ces personnes ne peuvent rien faire, mais l’administration de leur organisation peut le restaurer dans le délai',
  },
  'platform.merge.blocked.external': {
    one: '{count} n’est pas un compte Sytue ID, donc personne ne peut le libérer depuis un compte',
    other:
      '{count} ne sont pas des comptes Sytue ID, donc personne ne peut les libérer depuis un compte',
  },
  'platform.merge.blocked.kind.fuente': 'Source privée gelée ou en cours de copie',
  'platform.merge.blocked.kind.copia': 'Copies conservées d’une source privée',
  'platform.merge.blocked.kind.enLasDos':
    'La même personne, avec un état dans les deux organisations qui ne peut pas être réuni',
  'platform.merge.blocked.kind.boveda': 'Coffre chiffré',
  'platform.merge.blocked.kind.entrada': 'Entrée privée chiffrée',
  'platform.merge.blocked.kind.matrix': 'Stockage de Rooms (Matrix)',
  'platform.merge.blocked.kind.documentos': 'Documents chiffrés de bout en bout',
  'platform.merge.blocked.kind.choque': 'Clé déjà présente dans les deux organisations',
  'platform.merge.blocked.kind.rechazo': 'Le service ne sait pas le fusionner en l’état',
  'platform.merge.blocked.kind.retencion':
    'Copies que plus personne ne lit, gardées par une conservation légale',
  'platform.merge.blocked.kind.otro': 'Données liées à l’organisation',
  'platform.merge.blocked.help.fuente':
    'Seule chaque personne peut la libérer, et ici rien ne garantit que la libérer débloque la fusion : soit elle ne peut pas être libérée (le courrier), soit ses copies ne peuvent pas être retirées, soit il resterait à l’une de ces personnes autre chose qui bloque (son état dans l’autre organisation, son entrée privée…). Ne demandez à personne de la libérer pour cela.',
  'platform.merge.blocked.help.fuenteSoltable':
    'Seule chaque personne peut la libérer, et c’est sa décision : le serveur revient à ce qu’il avait au moment du gel et ce qui a été écrit depuis ne reste que sur ses appareils. Si elle la libère, cette ligne ne bloque plus la fusion.',
  'platform.merge.blocked.help.copia':
    'Ce sont des copies d’une source encore utilisée, ou d’un produit qui ne sait pas les retirer. Celles qui ne servent plus à personne n’apparaissent pas ici : la fusion les supprime.',
  'platform.merge.blocked.help.enLasDos':
    'Réunir l’état d’une même personne des deux organisations n’est pas encore pris en charge : les deux ont un historique de libération, ou l’une l’a et l’autre a des copies que personne ne lit rattachées à son état.',
  'platform.merge.blocked.help.cifrado':
    'Non pris en charge : le chiffrement inclut l’organisation et le serveur ne peut pas le refaire.',
  'platform.merge.blocked.help.choque':
    'Non pris en charge : les deux organisations ont la même clé et le moteur ne choisit pas laquelle conserver ; la déplacer arrêterait la fusion en plein milieu. Rien ne peut être fait d’ici sans perdre de données : cela se corrige dans ce service, en lui apprenant à les réunir.',
  'platform.merge.blocked.help.rechazo':
    'Non pris en charge avec les données en l’état. Le service l’explique ainsi : « {detail} ». Au déplacement, il ferait de même ; si cela peut se corriger, c’est dans ce service, puis tout est revérifié.',
  'platform.merge.blocked.help.retencion':
    'La fusion supprimerait ces copies, et une conservation légale visant ces personnes ou toute l’organisation impose de les garder. La fusion n’est possible qu’une fois la conservation levée par qui l’a posée ; tout est ensuite revérifié.',
  'platform.merge.blocked.help.otro':
    'Non pris en charge : le moteur de fusion ne sait pas déplacer ces données.',
  'platform.merge.dead.title': 'Ne bloque pas, mais mieux vaut le savoir',
  'platform.merge.dead.purge':
    'Plus personne ne peut les lire : elles appartiennent à une époque qui n’est plus la courante. La fusion les supprime, car sinon la source ne peut pas être déplacée, et le consigne dans le journal.',
  'platform.merge.dead.keep':
    'Plus personne ne peut les lire : elles appartiennent à une époque qui n’est plus la courante. Elles ne gênent pas et restent où elles sont.',
  'platform.merge.problem.sinConexion':
    '{service} : connexion impossible pour le vérifier. C’est généralement passager : réessayez dans un instant.',
  'platform.merge.problem.sinPolitica':
    '{service} : contient des tables sans contrat de fusion, et réessayer n’y change rien : il faut l’ajouter dans ce service.',
  'platform.merge.problem.claveNoComprobable':
    '{service} : a une clé unique que cette version ne sait pas vérifier, et réessayer n’y change rien : il faut le corriger dans ce service.',
  'platform.merge.problem.otro': '{service} : n’a pas pu être vérifié.',
  'platform.merge.problem.error':
    '{service} : la vérification a échoué de façon passagère (une coupure, un verrou, un manque de ressources) ; réessayez dans un instant.',
  'platform.merge.problem.errorPersistente':
    '{service} : la vérification échoue toujours de la même façon, et réessayer n’y change rien : il faut le corriger dans ce service.',
  'platform.merge.problem.trasRechazo':
    '{service} : en outre, les deux organisations ont des clés en double dont on ne sait pas si ce service les réunirait, car il a refusé avant. Elles apparaîtront à la prochaine vérification, une fois son refus résolu.',
  'platform.merge.roomsUnconfirmed':
    'Rooms n’a pas confirmé que les membres de l’organisation source ont perdu l’accès à Rooms, donc ils n’ont pas été déplacés : ils restent dans la source et peuvent se connecter. Les données sont déjà dans la destination et la fusion est en pause ; reprenez-la quand Rooms répondra.',
  'platform.merge.callsUnconfirmed':
    'Rooms n’a pas confirmé la fermeture des appels concernés par la fusion, donc elle s’est arrêtée avant cette étape : ce qui a été déplacé jusque-là est déjà dans la destination, et les personnes de l’organisation source y restent et peuvent se connecter. Reprenez-la quand Rooms répondra ; si elle s’arrête de nouveau ici alors que Rooms fonctionne, vérifiez la connexion entre Sytue ID et Rooms.',
  'platform.merge.cancelled':
    'Annulée le {when}, avant tout déplacement de données : {reason}. Rien n’a été supprimé et les deux organisations sont restées telles quelles.',
  'platform.merge.cancelledNoReason':
    'Annulée avant tout déplacement de données. Rien n’a été supprimé et les deux organisations sont restées telles quelles.',
  'platform.prompt.statusReason': 'Motif de ce changement :',
  'platform.toast.statusSaved': 'Statut mis à jour.',
  'platform.toast.seatsGranted': 'Places accordées.',
  'platform.toast.mergeStarted': 'Fusion lancée.',
  'platform.toast.failed': "L'opération n'a pas pu aboutir.",
  'platform.error.forbidden': "Vous ne pouvez pas accéder à l'administration de la plateforme",
  'platform.error.unavailable': "L'administration de la plateforme est indisponible",
  'platform.error.unavailableHint': "Sytue ID n'a pas répondu. Réessayez dans un instant.",

  // Los tres 403 de esta API, separados: llevan a sitios distintos.
  'platform.error.mfa': 'Reconnectez-vous avec votre second facteur',
  'platform.error.mfaHint':
    'Votre compte a l’administration globale, mais cette session n’a pas utilisé la vérification en deux étapes. Déconnectez-vous et reconnectez-vous avec elle.',
  'platform.error.signOut': 'Se déconnecter',
  'platform.error.notAllowlisted':
    'Ce compte n’est pas dans la liste d’autorisation de la plateforme. Un autre compte d’administration globale doit l’ajouter ; un second facteur n’y changera rien.',

  // Élévation temporaire de la portée globale (PIM).
  'platform.pim.gateTitle': 'Élevez-vous pour administrer la plateforme',
  'platform.pim.gateBody':
    'Avoir l’administration globale signifie que vous pouvez vous élever, pas que ce soit déjà fait. Demandez une fenêtre, dites à quoi elle vous sert, et elle se termine d’elle-même.',
  'platform.pim.elevate': 'M’élever',
  'platform.pim.stepDown': 'Redescendre',
  'platform.pim.modalTitle': 'Vous élever à la portée plateforme',
  'platform.pim.justification': 'À quoi cela vous sert (obligatoire)',
  'platform.pim.justificationHint':
    'Cela reste au registre. Dans quelques mois, c’est la seule réponse à « pourquoi quelqu’un s’est-il élevé ».',
  'platform.pim.duration': 'Pour combien de temps',
  'platform.pim.duration.minutes': { one: '{count} minute', other: '{count} minutes' },
  'platform.pim.duration.hours': { one: '{count} heure', other: '{count} heures' },
  'platform.pim.active': 'Portée plateforme active',
  'platform.pim.remaining': {
    one: 'Il reste {count} minute',
    other: 'Il reste {count} minutes',
  },
  'platform.pim.expiringSoon': 'Il reste moins d’une minute',
  'platform.pim.toast.elevated': 'Vous êtes élevé. Cela se termine tout seul.',
  'platform.pim.toast.steppedDown': 'Vous n’êtes plus élevé.',
  'platform.pim.history': 'Historique des élévations',
  'platform.pim.history.empty': 'Personne ne s’est encore élevé.',
  'platform.pim.col.who': 'Qui',
  'platform.pim.col.when': 'Quand',
  'platform.pim.col.window': 'Fenêtre',
  'platform.pim.state.active': 'Active',
  'platform.pim.state.expired': 'Terminée',
  'platform.pim.state.revoked': 'Redescendue',

  // Detalle de una organización y sus plazas regaladas.
  'platform.detail.namespace': 'Espace de noms',
  'platform.detail.grants': 'Sièges offerts',
  'platform.detail.noGrants': 'Aucun siège n’a été offert à cette organisation.',
  'platform.detail.grantForever': 'Sans date de fin',
  'platform.detail.grantExpired': 'Expiré',
  'platform.detail.grantRevoked': 'Retiré',
  'platform.detail.revokeGrant': 'Retirer',
  'platform.seats.revoked': 'Sièges retirés.',

  // Qué está desplegado (release y commit horneados en la imagen).
  'platform.version.unbuilt': 'Construite à la main',
  'platform.version.unreachable': 'N’a pas répondu',

  // Revisión periódica del alcance global (mig 0047).
  'platform.review.col.reviewed': 'Dernière revue',
  'platform.review.confirm': 'Toujours nécessaire',
  'platform.review.done': 'Revu.',
  'platform.review.notYourself':
    'Votre propre portée est revue par un autre compte d’administration globale',
  'platform.review.overdue': { one: 'Plus de {count} jour', other: 'Plus de {count} jours' },
  'platform.review.pending': {
    one: '{count} accès global à revoir',
    other: '{count} accès globaux à revoir',
  },
  'platform.review.pendingHint':
    'Rien n’a été retiré. Quelqu’un doit vérifier s’ils ont encore lieu d’être.',

  // Segunda persona para lo irreversible (mig 0046).
  'platform.tab.approvals': 'Approbations',
  'platform.approval.title': 'Opérations en attente d’une seconde personne',
  'platform.approval.intro':
    'Suspendre une organisation prive toute une entreprise d’accès et une fusion ne se défait pas. La personne qui demande n’est pas celle qui approuve.',
  'platform.approval.empty': 'Rien n’attend d’approbation.',
  'platform.approval.approve': 'Approuver et exécuter',
  'platform.approval.reject': 'Rejeter',
  'platform.approval.col.requester': 'Demandé par',
  'platform.approval.action.org.suspend': 'Suspendre l’organisation',
  'platform.approval.action.org.delete': 'Supprimer l’organisation',
  'platform.approval.action.org.merge': 'Fusionner les organisations',
  'platform.approval.action.platform.admin.grant': 'Accorder la portée globale',
  'platform.approval.state.pending': 'En attente',
  'platform.approval.state.executed': 'Faite',
  'platform.approval.state.rejected': 'Rejetée',
  'platform.approval.state.expired': 'Expirée',
  'platform.approval.state.failed': 'Non effectuée',
  'platform.approval.queued': 'En attente d’une seconde personne',
  'platform.approval.queuedHint':
    'Rien ne s’est encore produit. Un autre compte d’administration globale doit l’approuver, et cela expire en un jour.',
  'platform.approval.samePerson': 'Vous ne pouvez pas approuver ce que vous avez demandé',
  'platform.approval.mergeBlocked':
    'Cette fusion n’est pas possible maintenant : {services} contiennent des données que cette version ne sait pas déplacer. La demande reste en attente : rien n’a été approuvé ni déplacé.',
  'platform.approval.mergeUnverified':
    'Cette fusion n’a pas pu être vérifiée dans {services}. La demande reste en attente : rien n’a été approuvé ni déplacé.',
  'platform.approval.mergeCheckFailed':
    'Cette fusion n’a pas pu être vérifiée pour le moment. La demande reste en attente : rien n’a été approuvé ni déplacé ; réessayez dans un instant.',
  'platform.approval.roomsPending':
    'Rooms n’a pas confirmé que les membres de cette organisation ont perdu l’accès à Rooms, donc rien n’a été modifié. La demande reste en attente : approuvez-la de nouveau quand Rooms répondra.',
  'platform.approval.roomsClosed':
    'Rooms n’a pas confirmé que les membres de cette organisation ont perdu l’accès à Rooms, donc rien n’a été modifié. La demande n’a pas pu rester en attente : refaites-la quand Rooms répondra.',
  'platform.approval.waiting': {
    one: '{count} opération en attente',
    other: '{count} opérations en attente',
  },
  'platform.approval.waitingHint':
    'Quelqu’un a demandé quelque chose qui requiert votre approbation.',

  // Registro de la plataforma (mig 0045).
  'platform.tab.audit': 'Journal',
  'platform.audit.title': 'Ce qu’a fait l’administration globale',
  'platform.audit.filter': 'Type d’action',
  'platform.audit.empty': 'Rien n’a encore été fait depuis l’administration de la plateforme.',
  'platform.audit.noOrg': 'Aucune organisation',
  'platform.audit.col.action': 'Action',
  'platform.audit.col.detail': 'Détail',
  'platform.audit.family.all': 'Tout',
  'platform.audit.family.platform.org.': 'Organisations',
  'platform.audit.family.platform.seats.': 'Sièges',
  'platform.audit.family.platform.merge.': 'Fusions',
  'platform.audit.family.platform.admin.': 'Portée globale',
  'platform.audit.family.platform.pim.': 'Élévations',
  'platform.audit.family.platform.approval.': 'Approbations',

  'platform.education.badge': 'Éducation (50 %)',
  'platform.education.toggle': 'Établissement d’enseignement',
  'platform.education.enable': 'Marquer comme éducatif',
  'platform.education.disable': 'Retirer le statut éducatif',
  'platform.prompt.educationReason': 'Motif du changement de statut éducatif :',
  'platform.toast.educationSaved': 'Statut éducatif mis à jour.',

  'platform.admins.revoke': 'Révoquer la portée',
  'platform.prompt.revokeAdminTitle': 'Révoquer la portée globale',
  'platform.prompt.revokeAdminHint':
    'Ce compte ne pourra plus administrer la plateforme. Son accès normal et ses adhésions sont conservés.',
  'platform.toast.adminRevoked': 'Portée globale révoquée.',
  'platform.create.open': 'Créer une organisation',
  'platform.create.title': 'Créer une organisation',
  'platform.create.submit': 'Créer',
  'platform.create.slug': 'Identifiant',
  'platform.create.slugHelp': 'Minuscules, chiffres et tirets. Il apparaît dans l’adresse.',
  'platform.create.name': 'Nom',
  'platform.create.owner': 'E-mail de la personne propriétaire',
  'platform.create.ownerHelp':
    'Il doit déjà exister comme compte Sytue. Laissez-le vide pour l’attribuer plus tard.',
  'platform.create.trial': 'Places d’essai (facultatif)',
  'platform.create.trialEnds': 'Fin de l’essai',
  'platform.create.done': 'Organisation « {slug} » créée.',
  'platform.create.doneTrial': {
    one: '{count} place d’essai accordée.',
    other: '{count} places d’essai accordées.',
  },
  'platform.create.error.forbidden':
    'Non autorisé. L’élévation a peut-être expiré : élevez-vous à nouveau et réessayez.',
  'platform.create.error.conflict': 'Cet identifiant existe déjà ou est réservé.',
  'platform.create.error.invalid':
    'Vérifiez l’identifiant et que l’e-mail correspond à un compte existant.',
  'platform.create.error.trial':
    'L’organisation a été créée, mais pas les places d’essai : accordez-les depuis son détail.',

  // Propietarios y cuentas de una organización desde plataforma (mig 0113).
  'platform.members.title': 'Personnes',
  'platform.members.search': 'Rechercher par nom ou e-mail',
  'platform.members.empty': 'Personne ne correspond.',
  'platform.members.col.person': 'Personne',
  'platform.members.col.role': 'Rôle',
  'platform.members.status.active': 'Actif',
  'platform.members.status.suspended': 'Bloqué',
  'platform.members.status.deleted': 'Supprimé',
  'platform.members.ownersHint':
    'Une organisation peut avoir plusieurs propriétaires. En désigner un ne retire pas les autres : cela se fait depuis la console de l’organisation.',
  'platform.members.assignOwner': 'Désigner un propriétaire',
  'platform.members.inviteOwner': 'Créer un propriétaire',
  'platform.members.makeOwner': 'Nommer propriétaire',
  'platform.members.assignTitle': 'Désigner un propriétaire',
  'platform.members.assignHelp':
    'Le compte doit déjà exister. S’il n’est pas membre de cette organisation, il la rejoint comme propriétaire.',
  'platform.members.inviteTitle': 'Créer un propriétaire',
  'platform.members.inviteHelp':
    'La personne reçoit une invitation par e-mail et choisit son propre mot de passe en l’acceptant.',
  'platform.members.name': 'Nom complet',
  'platform.members.resetPassword': 'Réinitialiser le mot de passe',
  'platform.members.passwordTitle': 'Réinitialiser le mot de passe de {email}',
  'platform.members.passwordMode': 'Comment',
  'platform.members.passwordLink': 'Envoyer un lien par e-mail',
  'platform.members.passwordTemporary': 'Définir un mot de passe temporaire',
  'platform.members.passwordHint':
    'Dans les deux cas, ses sessions sont fermées et ses jetons révoqués. Le mot de passe temporaire n’est affiché qu’une fois et devra être changé à la prochaine connexion.',
  'platform.members.temporaryTitle': 'Mot de passe temporaire',
  'platform.members.temporaryOnce':
    'Copiez-le maintenant : il ne sera plus affiché et n’est conservé nulle part. Transmettez-le à {email} par un canal de confiance.',
  'platform.members.block': 'Bloquer',
  'platform.members.unblock': 'Débloquer',
  'platform.members.blockTitle': 'Bloquer {email}',
  'platform.members.blockHint':
    'L’accès est coupé immédiatement : sessions fermées et jetons révoqués. Rien n’est supprimé, et vous pouvez le débloquer.',
  'platform.members.unblockTitle': 'Débloquer {email}',
  'platform.members.deleteTitle': 'Supprimer {email}',
  'platform.members.deleteHint':
    'Le compte est fermé et perd tout accès. L’organisation peut le restaurer pendant 30 jours ; ensuite, c’est définitif.',
  'platform.members.deleteConfirm': 'Saisissez {email} pour confirmer',
  'platform.members.sessionsClosed': {
    one: '{count} session fermée.',
    other: '{count} sessions fermées.',
  },
  'platform.members.toast.ownerAssigned': 'Propriétaire désigné.',
  'platform.members.toast.alreadyOwner': 'Ce compte était déjà propriétaire.',
  'platform.members.toast.ownerInvited': 'Invitation envoyée à {email}.',
  'platform.members.toast.linkSent': 'Lien de réinitialisation envoyé.',
  'platform.members.toast.blocked': 'Compte bloqué.',
  'platform.members.toast.unblocked': 'Compte débloqué.',
  'platform.members.toast.deleted': 'Compte supprimé.',
  'platform.members.error.stepUp':
    'Confirmez votre identité : déconnectez-vous, reconnectez-vous avec votre second facteur et recommencez.',
  'platform.members.error.soleOwner':
    'Cette personne est la seule propriétaire de {orgs}. Désignez d’abord un autre propriétaire.',
  'platform.members.error.noSuchUser':
    'Aucun compte avec cet e-mail. Créez plutôt un nouveau propriétaire.',
  'platform.members.error.accountExists':
    'Cet e-mail a déjà un compte. Désignez-le plutôt comme propriétaire.',
  'platform.members.error.inactive': 'Ce compte est bloqué ou fermé. Débloquez-le d’abord.',
  'platform.members.error.platformAdmin':
    'Ce compte administre la plateforme. Retirez-lui d’abord la portée globale.',
  'platform.members.error.roomsUnconfirmed':
    'Rooms n’a pas confirmé que cette personne a perdu l’accès à Rooms, donc rien n’a été modifié. Réessayez quand Rooms répondra.',
  'platform.audit.family.platform.user.': 'Comptes',
  'nav.moderation': 'Signalements',
  'mod.intro':
    'Les signalements de Sytue Cast et de Sytue Rooms arrivent dans cette file et dans celle de l’administration de l’organisation propriétaire du contenu. En traiter un ici le clôt là-bas, avec la mention « par Sytue ». Chaque consultation et chaque action est consignée dans le journal de la plateforme et dans celui de l’organisation.',
  'mod.suspend': 'Pour suspendre une organisation, allez dans Plateforme.',
  'mod.service.cast': 'Sytue Cast',
  'mod.service.rooms': 'Sytue Rooms',
  'mod.status.open': 'Ouverts',
  'mod.status.resolved': 'Traités',
  'mod.loading': 'Chargement…',
  'mod.empty': 'Aucun signalement ici.',
  'mod.col.date': 'Date',
  'mod.col.org': 'Organisation',
  'mod.col.what': 'Signalé',
  'mod.col.reason': 'Motif',
  'mod.col.content': 'Ce que conserve le signalement',
  'mod.col.actions': 'Action',
  'mod.kind.video': 'Vidéo',
  'mod.kind.comment': 'Commentaire',
  'mod.kind.chat': 'Message du chat en direct',
  'mod.kind.person': 'Personne',
  'mod.kind.channel': 'Chaîne',
  'mod.kind.message': 'Message',
  'mod.kind.member': 'Personne dans une conversation',
  'mod.reason.harassment': 'Harcèlement',
  'mod.reason.sexual': 'Contenu sexuel ou nudité',
  'mod.reason.violence': 'Violence',
  'mod.reason.spam': 'Spam ou arnaque',
  'mod.reason.copyright': 'Droit d’auteur',
  'mod.reason.other': 'Autre',
  'mod.action.dismiss': 'Rejeter',
  'mod.action.delete': 'Supprimer',
  'mod.action.unlist': 'Retirer de l’accueil',
  'mod.action.unpublish': 'Dépublier',
  'mod.action.block': 'Bloquer dans l’organisation',
  'mod.action.remove': 'Retirer du canal',
  'mod.from.platform': 'par Sytue',
  'mod.from.org': 'par l’organisation',
  'mod.confirm.title': '{action} ?',
  'mod.confirm.body':
    'C’est consigné à votre nom, en tant que Sytue, dans le journal de {org}, et le signalement se ferme aussi dans sa file.',
  'mod.toast.done': 'Signalement traité.',
  'mod.toast.failed': 'Impossible. Votre élévation a peut-être expiré.',
  'mod.error.forbidden': 'Élevez d’abord votre portée plateforme',
  'mod.error.forbiddenBody':
    'La file des signalements s’ouvre comme le reste de la console plateforme : avec la validation en deux étapes et une élévation active. Élevez-vous depuis Plateforme et revenez.',
  'mod.error.unavailable': 'Le service ne répond pas',
  'mod.error.unavailableBody':
    'Sytue ID n’a pas pu confirmer votre accès, ou le service n’a pas répondu. Sans cette confirmation, rien n’est affiché. Réessayez dans un instant.',
};
