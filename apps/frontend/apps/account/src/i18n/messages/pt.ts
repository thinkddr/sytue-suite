/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const pt: AppCatalog<typeof en> = {
  'app.title': 'A minha conta',
  'app.description': 'A minha conta — perfil, segurança e acessos da sua conta Sytue.',
  'app.lead': 'O seu perfil, como inicia sessão e protege a conta, e onde está aberta.',

  // --- Revisión de seguridad ---
  'checkup.title': 'Verificação de segurança',
  'checkup.all_good': 'Tudo em ordem: a sua conta está bem protegida.',
  'checkup.dos_pasos':
    'A verificação em dois passos está desativada: basta a palavra-passe para entrar.',
  'checkup.recuperacion':
    'Sem uma chave de acesso nem um email de recuperação fora do Sytue, esquecer a palavra-passe pode deixá-lo de fora: uma caixa de correio do Sytue não abre sem ter entrado. Adicione um dos dois; com a chave de acesso entra sem palavra-passe.',
  'checkup.sesiones': 'Sessões abertas noutros dispositivos: {count}',
  'checkup.contrasenas_app': 'Palavras-passe de aplicação sem uso há 90 dias: {count}',
  'checkup.dispositivos': 'Dispositivos de confiança não vistos há 90 dias: {count}',
  'checkup.turn_on': 'Ativar',
  'checkup.add': 'Adicionar',
  'checkup.review': 'Rever',

  'profile.title': 'Perfil',
  'profile.name': 'Nome a mostrar',
  'profile.name.hint': 'Como aparece em toda a suite.',
  'profile.username': 'Nome de utilizador',
  'profile.username.hint':
    'Pessoas de outras organizações no Sytue One usam-no para encontrar a sua conta, escrever-lhe ou ligar-lhe.',
  'profile.email': 'Endereço de email',
  'profile.email.hint': 'Verificado. Alterá-lo é um processo à parte.',
  'profile.save': 'Guardar alterações',
  'profile.saving': 'A guardar…',
  'profile.saved': 'Alterações guardadas.',
  'profile.failed': 'Não foi possível guardar as alterações. Tente de novo.',
  'profile.avatarChange': 'Alterar avatar',
  'profile.avatarAdd': 'Adicionar avatar',
  'profile.avatarPresets': 'Cores predefinidas',
  'profile.avatarUpload': 'Carregar uma foto…',
  'profile.avatarRemove': 'Remover avatar',
  'photo.errorFormat': 'Formato não suportado. Use JPEG, PNG, WebP ou GIF.',
  'photo.errorProcess': 'Não foi possível processar a imagem.',
  'photo.errorTooLarge': 'A imagem é demasiado grande, mesmo depois de otimizada.',
  'photo.errorRead': 'Não foi possível ler a imagem.',
  'sessions.title': 'Sessões abertas',
  'sessions.current': 'Este dispositivo',
  'sessions.signed_in': 'Iniciada {time}',
  'sessions.close_one': 'Terminar esta sessão',
  'sessions.close_named': 'Terminar a sessão em {device}',
  'sessions.close_one_confirm':
    '{device} será desligado e terá de iniciar sessão novamente para usar a sua conta.',
  'sessions.close_others': 'Fechar todas as sessões',
  'sessions.close_others_note': 'Esta incluída: terá de entrar novamente.',
  'sessions.close_all_confirm':
    'Todas as sessões serão terminadas, incluindo esta. Terá de iniciar sessão novamente em cada dispositivo.',
  'sessions.empty': 'Não há outras sessões abertas.',
  'sessions.failed': 'Não foi possível carregar as suas sessões.',
  'common.loading': 'A carregar…',
  'common.retry': 'Tentar novamente',
  'devices.title': 'Dispositivos',
  'devices.current': 'Este dispositivo',
  'devices.trusted': 'Fiável',
  'devices.trust': 'Marcar como fiável',
  'devices.forget': 'Esquecer este dispositivo',
  'devices.forget_named': 'Esquecer {device}',
  'devices.forget_confirm':
    '{device} deixará de ser reconhecido e perderá o estado de confiança. Um novo início de sessão a partir dele contará como um dispositivo novo.',
  'devices.empty': 'Ainda não há dispositivos reconhecidos.',
  'devices.failed': 'Não foi possível carregar os seus dispositivos.',
  'signature.title': 'Assinatura guardada',
  'signature.help':
    'A assinatura que pediu ao CertiPDF para lembrar ao assinar à mão. É guardada cifrada na sua conta.',
  'signature.empty':
    'Não tem nenhuma assinatura guardada. Ao assinar à mão no CertiPDF, marque «Lembrar a minha assinatura».',
  'signature.failed': 'Não foi possível carregar a sua assinatura guardada.',
  'signature.preview': 'A sua assinatura guardada',
  'signature.saved_on': 'Guardada a {date}',
  'signature.delete': 'Apagar a assinatura guardada',
  'signature.delete_confirm':
    'A sua assinatura guardada será apagada. Os documentos que já assinou mantêm-na; da próxima vez que assinar à mão terá de a desenhar de novo.',
  'security.title': 'Segurança',
  'security.failed': 'Algo correu mal. Tente de novo.',
  'security.too_many': 'Demasiadas tentativas. Aguarde alguns minutos e tente de novo.',
  'security.password.not_valid':
    'A nova palavra-passe não cumpre os requisitos. Reveja a lista e tente de novo.',
  'security.mfa.not_verified': 'O código ou a palavra-passe não estão corretos.',
  'security.mfa.already_on':
    'A aplicação de autenticação já está ativa. Desative-a antes de a configurar de novo.',
  'security.mfa.code_wrong':
    'Esse código não está correto. Verifique a hora do dispositivo e tente de novo.',
  'security.mfa.no_setup': 'Não há nenhuma configuração em curso. Comece de novo.',
  'security.mfa.not_on': 'A aplicação de autenticação não está ativa.',
  'security.session_expired': 'A sua sessão terminou. Inicie sessão de novo para continuar.',
  'security.passkeys.only_way_in':
    'A sua conta não tem palavra-passe, por isso esta chave de acesso é a sua única forma de iniciar sessão. Adicione outra chave de acesso antes de remover esta.',
  'security.mfa.required_by_org':
    'A sua organização exige a verificação em dois passos, por isso tem de lhe ficar sempre uma forma de a fazer: a aplicação de autenticação ou uma chave de acesso.',
  'security.passkeys.last_unlocks':
    'Se é esta chave que abre os seus dados encriptados, deixarão de abrir nos dispositivos onde ainda não estão abertos.',
  'security.passkeys.remove_last_confirm':
    'Deixará de poder iniciar sessão com {name}. É a sua última chave de acesso e não usa uma aplicação de autenticação: a verificação em dois passos será desativada e a palavra-passe voltará a bastar para abrir a conta.',
  'security.mfa.passkeys_off_hint':
    'Para a desativar, remova as suas chaves de acesso abaixo. Sem nenhuma, a palavra-passe voltará a bastar para abrir a conta.',
  'security.mfa.disable_app_title': 'Remover a aplicação de autenticação?',
  'security.mfa.disable_warning_passkeys':
    'Os códigos de recuperação deixarão de ser válidos. A verificação em dois passos continua ativa com as suas chaves de acesso. Para as ações que pedem para confirmar a sua identidade, como eliminar a conta, vai precisar de uma chave que peça PIN, impressão digital ou rosto.',
  'security.password.title': 'Palavra-passe',
  'security.password.warning': 'Alterá-la termina a sessão em todo o lado, incluindo aqui.',
  'security.password.current': 'Palavra-passe atual',
  'security.password.new': 'Nova palavra-passe',
  'security.password.requirements': 'Requisitos da nova palavra-passe:',
  'security.password.req_length': {
    one: 'Pelo menos {count} carácter',
    other: 'Pelo menos {count} caracteres',
  },
  'security.password.req_complexity': 'Letras e pelo menos um número',
  'security.password.req_different': 'Diferente da palavra-passe atual',
  'security.password.req_met': 'Cumprido',
  'security.password.req_pending': 'Ainda não',
  'security.password.submit': 'Alterar palavra-passe',
  'security.password.done':
    'Palavra-passe alterada. Todas as sessões foram terminadas, incluindo esta.',
  'security.password.signin_again': 'Iniciar sessão de novo',
  'security.mfa.title': 'Verificação em dois passos',
  'security.mfa.off': 'Não configurada. Só a palavra-passe abre a conta.',
  'security.mfa.required':
    'Esta operação requer verificação em dois passos. Configure-a abaixo e volte a iniciar sessão.',
  'security.mfa.on': 'Ativa. Pedimos-lhe um código ao iniciar sessão.',
  'security.mfa.on_passkeys':
    'Ativa com as suas chaves de acesso. Também pode configurar uma aplicação de autenticação.',
  'security.mfa.enable': 'Configurar',
  'security.mfa.scan': 'Leia isto com a sua aplicação de autenticação.',
  'security.mfa.qr_alt': 'Código QR para configurar a verificação em dois passos',
  'security.mfa.manual': 'Ou introduza esta chave à mão:',
  'security.mfa.code': 'Código da aplicação',
  'security.mfa.confirm': 'Ativar',
  'security.mfa.disable': 'Desativar',
  'security.mfa.disable_hint': 'Para a desativar, indique um código atual ou a sua palavra-passe.',
  'security.mfa.code_or_password': 'Código da aplicação',
  'security.mfa.new_codes': 'Novos códigos de recuperação',
  'security.mfa.reautenticar':
    'Só é possível ativar a verificação em dois passos ou gerar novos códigos de recuperação pouco depois de iniciar sessão. Inicie sessão novamente e tente outra vez.',
  'security.codes.title': 'Códigos de recuperação',
  'security.codes.once':
    'Mostrados uma só vez. Guarde-os num sítio seguro: cada um funciona uma única vez.',
  'security.codes.saved': 'Já os guardei',
  'security.codes.regenerate_confirm':
    'Os seus códigos de recuperação atuais deixam de funcionar de imediato, incluindo os que tenha impresso ou guardado.',
  'security.codes.replaced':
    'Substituem os códigos de recuperação que já tinha: os anteriores deixam de funcionar, incluindo os que tenha impresso ou guardado.',
  'security.mfa.step.need': 'Antes de começar',
  'security.mfa.step.need.heading': 'O que precisa',
  'security.mfa.step.need.desc':
    'Uma aplicação de autenticação no telemóvel. Mostra um novo código de seis algarismos a cada 30 segundos.',
  'security.mfa.step.need.apps_title': 'Serve qualquer aplicação de autenticação',
  'security.mfa.step.need.apps':
    'Por exemplo: Aegis, FreeOTP, Microsoft Authenticator, Google Authenticator, 1Password, Bitwarden. Se não tiver nenhuma, instale-a antes de continuar.',
  'security.mfa.step.need.next': 'Começar',
  'security.mfa.step.scan': 'Digitalizar',
  'security.mfa.step.scan.heading': 'Adicione a sua conta à aplicação',
  'security.mfa.key_label': 'Chave de configuração',
  'security.mfa.step.code': 'Código',
  'security.mfa.step.code.heading': 'Escreva o código da aplicação',
  'security.mfa.step.code.desc':
    'Assim confirma-se que a aplicação e a conta coincidem antes de a ativar.',
  'security.mfa.code.hint': 'Seis algarismos. Se mudar enquanto escreve, use o novo.',
  'security.mfa.step.codes.heading': 'Guarde os seus códigos de recuperação',
  'security.codes.copy': 'Copiar todos',
  'security.codes.copied': 'Códigos copiados.',
  'security.codes.copy_failed': 'Não foi possível copiar. Selecione os códigos e copie-os à mão.',
  'security.codes.download': 'Transferir .txt',
  'security.codes.file_title': 'Códigos de recuperação Sytue',
  'security.codes.file_account': 'Conta: {account}',
  'security.codes.file_date': 'Gerados: {date}',
  'security.codes.file_note':
    'Cada código só funciona uma vez. Guarde este ficheiro num local seguro, longe do telemóvel.',
  'security.mfa.step.done': 'Concluído',
  'security.mfa.step.done.heading': 'A verificação em dois passos está ativa',
  'security.mfa.step.done.desc': 'Da próxima vez que entrar, será pedido um código da aplicação.',
  'security.mfa.passkey_tip.title': 'Adicione também uma chave de acesso',
  'security.mfa.passkey_tip':
    'Uma chave de acesso permite entrar com a impressão digital, o rosto ou o bloqueio do ecrã, sem escrever códigos.',
  'security.mfa.passkey_tip.action': 'Adicionar chave de acesso',
  'security.mfa.close': 'Fechar',
  'security.mfa.disable_title': 'Desativar a verificação em dois passos?',
  'security.mfa.disable_warning': 'A palavra-passe voltará a bastar para abrir a conta.',
  'common.cancel': 'Cancelar',
  'profile.given_name': 'Nome próprio',
  'profile.family_name': 'Apelido',
  'profile.job_title': 'Cargo',
  'profile.department': 'Departamento',
  'profile.location': 'Localização',
  'profile.locale': 'Idioma',
  'profile.locale.hint': 'Usado em todo o Sytue e nas mensagens que lhe enviamos.',
  'security.passkeys.title': 'Chaves de acesso',
  'security.passkeys.remove': 'Remover',
  'security.passkeys.remove_named': 'Remover {name}',
  'security.passkeys.remove_confirm': 'Deixará de poder iniciar sessão com {name}.',
  'security.passkeys.unnamed': 'Chave sem nome',
  'app_passwords.title': 'Palavras-passe de aplicação',
  'app_passwords.hint':
    'Para aplicações de correio que pedem uma palavra-passe. Cada uma funciona por si e pode ser revogada sem tocar nas outras.',
  'app_passwords.label': 'Para que serve',
  'app_passwords.label.hint': 'Por exemplo: correio do portátil, telemóvel.',
  'app_passwords.create': 'Criar palavra-passe',
  'app_passwords.revoke': 'Revogar',
  'app_passwords.revoke_named': 'Revogar {label}',
  'app_passwords.revoke_confirm':
    'As aplicações que usam {label} deixarão de conseguir iniciar sessão. Não é possível anular.',
  'app_passwords.empty': 'Ainda não há palavras-passe de aplicação.',
  'app_passwords.failed': 'Não foi possível carregar as suas palavras-passe de aplicação.',
  'app_passwords.unnamed': 'Sem nome',
  'app_passwords.once':
    'Mostrada uma só vez. Copie-a já para a aplicação: não voltará a ser visível.',
  'app_passwords.saved': 'Já a copiei',
  'app_passwords.never_used': 'Nunca usada',
  'app_passwords.last_used': 'Última utilização: {date}',
  'app_passwords.reautenticar':
    'Só é possível criar uma palavra-passe de aplicação nos cinco minutos seguintes ao início de sessão. Inicie sessão de novo e tente outra vez.',
  'profile.apple': 'Configurar Mail e Calendário em dispositivos Apple',
  'profile.apple.hint': 'Transfere um perfil de configuração para iPhone, iPad e Mac.',
  'security.passkeys.hint':
    'Inicie sessão com a impressão digital, o rosto ou uma chave de segurança, sem escrever palavra-passe.',
  'security.passkeys.add': 'Adicionar chave de acesso',
  'security.passkeys.adding': 'À espera do seu dispositivo…',
  'security.passkeys.name': 'Dê-lhe um nome',
  'security.passkeys.name.hint': 'Por exemplo: este portátil, chave USB.',
  'security.passkeys.duplicada': 'Essa chave já está registada nesta conta.',
  'security.passkeys.no_soportado': 'Este navegador não suporta chaves de acesso.',
  'security.passkeys.error': 'Não foi possível adicionar a chave de acesso. Tente de novo.',
  'security.passkeys.reautenticar':
    'Só é possível adicionar ou remover uma chave de acesso nos cinco minutos seguintes ao início de sessão. Inicie sessão de novo e tente outra vez.',
  'security.passkeys.sin_prf':
    'Chave de acesso adicionada. Serve para iniciar sessão, mas não consegue abrir os seus dados encriptados: este autenticador ou este navegador não o suportam. Adicione outra; a deste dispositivo costuma servir.',
  'security.passkeys.codes':
    'A sua primeira chave de acesso traz códigos de recuperação. Se perder as suas chaves de acesso, introduza um deles quando o Sytue ID lhe pedir para confirmar a sua identidade. Não desbloqueiam os seus dados encriptados.',
  'security.passkeys.codes.continue': 'Continuar',
  'plan.title': 'Plano e armazenamento',
  'plan.loading': 'A carregar o seu plano…',
  'plan.free': 'Plano gratuito',
  'plan.pro': 'Plano Pro · 200 GB',
  'plan.enterprise': 'Plano Enterprise · 1 TB · Suporte Premium',
  'plan.storage': 'Armazenamento usado',
  'plan.externalNote': 'O armazenamento ligado aumenta a sua capacidade no Sytue.',
  'plan.externalCapacity': 'O armazenamento ligado acrescenta {capacity}.',
  'plan.externalUnknown': 'O fornecedor não informa a sua capacidade.',
  'plan.baseUsage': 'Sytue: {used} de {total}',
  'plan.paidUntil': 'Pago até',
  'plan.upgrade': 'Obter mais espaço',
  'plan.upgrade.hint':
    '200 GB por 5 €/Utilizador/Mês (Pro) ou 1 TB com Suporte Premium por 25 €/Utilizador/Mês (Enterprise), para o seu correio, ficheiros, fotografias e documentos. Cancele quando quiser.',
  'plan.upgrade.soon': 'Os planos pagos chegam em breve; ainda não é possível comprá-los.',
  'plan.unavailable': 'Os pagamentos ainda não estão disponíveis nesta instalação.',
  'plan.error': 'Não foi possível carregar o seu plano. Tente de novo dentro de momentos.',

  // Acceso y recuperación (ADR 0041).
  'recovery.title': 'Acesso e recuperação',
  'recovery.hint':
    'Pode entrar com o seu @nome de utilizador, o seu endereço Sytue, o seu telemóvel ou o seu email de recuperação, sempre com a mesma palavra-passe. O email de recuperação recebe também a ligação para a repor.',
  'recovery.phone': 'Número de telemóvel',
  'recovery.phone.hint': 'Confirmado por SMS ao criar a conta.',
  'recovery.email': 'Email de recuperação',
  'recovery.new': 'Novo email de recuperação',
  'recovery.send': 'Enviar ligação de confirmação',
  'recovery.sent': 'Ligação enviada. Abra-a nesse endereço para o confirmar.',
  'recovery.remove': 'Remover',
  'recovery.removed': 'Email de recuperação removido.',
  'recovery.invalid': 'Esse endereço não serve: tem de ser válido e externo à Sytue.',
  'recovery.wrong_password': 'A palavra-passe não está correta.',
  'recovery.failed': 'Não foi possível guardar. Tente de novo daqui a pouco.',
  'recovery.password.hint':
    'Para qualquer alteração neste cartão é precisa a sua palavra-passe atual.',
  'recovery.username.new': 'Novo nome de utilizador',
  'recovery.username.hint':
    'O que deixar fica reservado para a sua conta durante 30 dias, e pode mudá-lo uma vez a cada 30 dias.',
  'recovery.username.change': 'Mudar o nome de utilizador',
  'recovery.username.changed': 'Nome de utilizador alterado.',
  'recovery.username.invalid':
    'Esse nome de utilizador não é válido: usa de 3 a 64 letras, números, pontos ou hífenes.',
  'recovery.username.taken': 'Esse nome de utilizador não está disponível.',
  'recovery.username.recent': 'Mudaste o nome de utilizador há menos de 30 dias.',
  'recovery.username.is_address':
    'O seu nome de utilizador é o seu endereço Sytue e não foi possível mudar a caixa de correio, por isso nada mudou.',
  'recovery.username.address_hint':
    'O seu nome de utilizador é o seu endereço Sytue: alterá-lo altera o seu endereço. O anterior continua a receber o seu correio e mais ninguém o poderá usar. Pode alterá-lo uma vez a cada 30 dias.',
  'recovery.username.address_changed':
    'O seu endereço passa a ser {address}. O correio enviado para o anterior continua a chegar-lhe.',
  'recovery.phone.none': 'Ainda não tem telemóvel: adicione um para entrar também com ele.',
  'recovery.phone.new': 'Novo telemóvel',
  'recovery.phone.format': 'Com o indicativo do país, por exemplo +351 910 000 000.',
  'recovery.phone.send': 'Enviar código',
  'recovery.phone.sent': 'Enviámos um código por SMS para o {phone}.',
  'recovery.phone.code': 'Código',
  'recovery.phone.confirm': 'Confirmar',
  'recovery.phone.changed': 'Telemóvel guardado.',
  'recovery.phone.invalid': 'Esse número não é válido: escreve-o com o indicativo do país.',
  'recovery.phone.same': 'Esse já é o seu telemóvel.',
  'recovery.phone.wait': 'Aguarde um minuto antes de pedir outro código.',
  'recovery.phone.limit': 'Foram pedidos demasiados códigos. Tente mais tarde.',
  'recovery.phone.code_wrong': 'O código não está correto.',
  'recovery.phone.code_expired': 'O código expirou. Peça outro.',
  'recovery.phone.has_account': 'Esse telemóvel já pertence a outra conta.',
  'recovery.phone.unavailable': 'Neste momento não é possível enviar SMS. Tente mais tarde.',
  'delete.title': 'Eliminar a minha conta',
  'delete.hint':
    'São eliminados os seus dados de acesso e tudo o que é só seu; o que pertence à sua organização fica nela. Durante 30 dias, a conta pode ser recuperada.',
  'delete.link': 'Ver o que é eliminado e continuar',
  'common.copy': 'Copiar',
  'common.save': 'Guardar',
  'common.copied': 'Copiado.',
  'common.copy_failed': 'Não foi possível copiar. Selecione e copie à mão.',
  'security.passkeys.added_on': 'Adicionada em {date}',
  'security.passkeys.last_used': 'Última utilização {time}',
  'security.passkeys.never_used': 'Ainda não utilizada',
  'security.passkeys.rename': 'Mudar o nome',
  'security.passkeys.rename_named': 'Mudar o nome de {name}',
  'security.passkeys.rename_label': 'Nome novo',
  'security.passkeys.rename_failed': 'Não foi possível mudar o nome. Tente outra vez.',
  'security.codes.print': 'Imprimir',
  'security.password.suggest': 'Sugerir uma palavra-passe segura',
  'security.password.suggested':
    'Guarde-a no seu gestor de palavras-passe antes de a mudar: vai precisar dela para entrar.',
  'activity.title': 'Atividade recente',
  'activity.hint':
    'Os inícios de sessão e as alterações de segurança da sua conta dos últimos {days} dias, primeiro os mais recentes.',
  'activity.empty': 'Nada nos últimos {days} dias.',
  'activity.failed': 'Não foi possível carregar a atividade recente.',
  'activity.more': 'Ver tudo',
  'activity.not_you': 'Não reconhece algo? Mude a palavra-passe e feche as sessões abertas.',
  'activity.change_password': 'Mudar a palavra-passe',
  'activity.see_sessions': 'Ver as sessões abertas',
  'activity.kind.signin': 'Início de sessão',
  'activity.kind.signin_locked': 'Acesso bloqueado após tentativas falhadas',
  'activity.kind.password_changed': 'Palavra-passe mudada',
  'activity.kind.mfa_enabled': 'Verificação em dois passos ativada',
  'activity.kind.mfa_disabled': 'Verificação em dois passos desativada',
  'activity.kind.recovery_codes': 'Novos códigos de recuperação',
  'activity.kind.passkey_added': 'Chave de acesso adicionada',
  'activity.kind.passkey_removed': 'Chave de acesso removida',
  'activity.kind.passkey_renamed': 'Chave de acesso com nome novo',
  'activity.kind.app_password_created': 'Palavra-passe de aplicação criada',
  'activity.kind.app_password_revoked': 'Palavra-passe de aplicação revogada',
  'activity.kind.sessions_closed': 'Sessões fechadas',
  'activity.kind.device_trusted': 'Dispositivo marcado como de confiança',
  'activity.kind.device_removed': 'Dispositivo esquecido',
  'activity.kind.recovery_changed': 'Opções de recuperação alteradas',
  'activity.kind.username_changed': 'Nome de utilizador mudado',
  'activity.kind.other': 'Alteração na conta',

  // --- Revisión de seguridad: el recuento y lo que está bien ---
  'checkup.progress': 'Corretos: {ok} de {total}',
  'checkup.unknown': 'Não foi possível verificar: {what}',
  'checkup.ok.recuperacion': 'Pode voltar a entrar se se esquecer da palavra-passe',
  'checkup.ok.sesiones': 'Sem sessões noutros dispositivos',
  'checkup.ok.contrasenas_app': 'Sem palavras-passe de aplicação por usar há 90 dias',
  'checkup.ok.dispositivos': 'Sem dispositivos de confiança por ver há 90 dias',

  // --- Buscador del índice ---
  'search.label': 'Procurar uma definição',
  'search.empty': 'Nenhuma definição corresponde.',
  'search.results': 'Definições encontradas: {count}',

  // --- Campos de contraseña ---
  'password.show': 'Mostrar: {field}',
  'password.caps': 'O Caps Lock está ativado.',
  'password.unset':
    'Esta conta não tem palavra-passe: entra com uma chave de acesso ou através da sua organização.',
  'password.unknown':
    'Não sabemos se a palavra-passe foi alterada. Experimente entrar com a nova antes de tentar outra vez.',

  // --- Perfil: cambios sin guardar y verificación del correo ---
  'profile.unsaved': 'Alterações por guardar',
  'profile.discard': 'Descartar as alterações',
  'profile.email.hint_plain': 'Alterá-lo é um processo à parte.',
  'verify.pending':
    'Este endereço ainda não está verificado: abra a ligação do e-mail que lhe enviamos.',
  'verify.send': 'Enviar a ligação novamente',
  'verify.sent': 'Ligação enviada. Abra-a nessa caixa de correio e recarregue esta página.',
  'verify.failed': 'Não foi possível enviar a ligação. Tente mais tarde.',
  'verify.unknown':
    'Não sabemos se a ligação foi enviada. Veja o seu correio antes de pedir outra.',

  // --- Tarjeta de contacto ---
  'card.title': 'O seu cartão de contacto',
  'card.hint': 'Um ficheiro com o seu nome, a sua função e o seu e-mail, para dar a quem quiser.',
  'card.phone': 'Incluir o meu telemóvel: {phone}',
  'card.download': 'Transferir .vcf',

  // --- Encuadrar la foto ---
  'crop.title': 'Enquadrar a fotografia',
  'crop.hint':
    'Arraste a fotografia ou use os controlos deslizantes, que também se movem com as teclas de seta.',
  'crop.zoom': 'Ampliação',
  'crop.x': 'Posição horizontal',
  'crop.y': 'Posição vertical',
  'crop.use': 'Usar a fotografia',

  // --- Organizaciones ---
  'orgs.title': 'As suas organizações',
  'orgs.hint': 'Entrar numa organização ou sair dela é tratado pela respetiva administração.',
  'orgs.in_use': 'Em uso',
  'orgs.not_active': 'Não ativa',
  'orgs.personal': 'Conta pessoal',
  'orgs.switch': 'Mudar',
  'orgs.switch_named': 'Mudar para {org}',
  'orgs.switch_failed': 'Não foi possível mudar de organização. Tente novamente.',
  'orgs.failed': 'Não foi possível carregar as suas organizações.',
  'orgs.empty': 'Esta conta não pertence a nenhuma organização.',
  'orgs.role.owner': 'Proprietário',
  'orgs.role.admin': 'Administrador',
  'orgs.role.member': 'Membro',
  'orgs.role.billing': 'Faturação',

  // --- Almacenamiento de la organización ---
  'storage.title': 'Armazenamento',
  'storage.org_hint': 'Este espaço é de toda a organização e é gerido pela sua administração.',
  'storage.failed': 'Não foi possível carregar o espaço usado.',

  // --- Sesiones y dispositivos: cerrar las demás, detalle y limpieza ---
  'common.details': 'Detalhes',
  'sessions.close_rest': 'Fechar as outras sessões',
  'sessions.close_rest_confirm':
    'Sessões abertas: {total}. Fecham-se todas, exceto a que está a usar agora.',
  'sessions.close_rest_done': 'Feito: as outras sessões estão fechadas.',
  'sessions.close_rest_failed': 'Não foram fechadas. Outras sessões ainda abertas: {count}',
  'sessions.maybe_this': 'Parece ser este navegador',
  'sessions.how': 'Entrada com',
  'sessions.amr.org': 'A sua organização',
  'sessions.expires': 'Expira',
  'sessions.browser': 'Navegador',
  'devices.first_seen': 'Visto pela primeira vez',
  'devices.last_seen': 'Visto pela última vez',
  'devices.forget_old': 'Esquecer os que não são vistos há 90 dias',
  'devices.forget_old_confirm':
    'Dispositivos que serão esquecidos: {count}. Deixam de ser de confiança e voltarão a pedir a verificação em dois passos.',
  'devices.forget_old_kept': 'Mantidos porque se parecem com este navegador: {device}',
  'cleanup.working': 'Em curso: {done} de {total}',
  'cleanup.done': 'Removidos: {done}',
  'cleanup.partial': 'Removidos: {done}. Por fazer: {left}.',
  'cleanup.wait': 'Demasiados pedidos seguidos: poderá continuar dentro de {seconds} s.',
  'cleanup.unknown': 'Não chegou resposta e não sabemos se a operação foi feita.',
  'cleanup.check': 'Verificar novamente',

  // --- Contraseñas de aplicación: limpieza y datos de conexión ---
  'app_passwords.revoke_old': 'Revogar as que não são usadas há 90 dias',
  'app_passwords.revoke_old_confirm':
    'Palavras-passe que serão revogadas: {count}. As aplicações que as usam deixarão de se ligar.',
  'connect.title': 'Dados de ligação',
  'connect.hint':
    'O que a aplicação pede além dessa palavra-passe. Os dois servidores de correio usam SSL/TLS.',
  'connect.failed': 'Não foi possível carregar os dados de ligação.',
  'connect.user': 'O seu endereço (nome de utilizador)',
  'connect.imap_host': 'Servidor de entrada (IMAP)',
  'connect.imap_port': 'Porta de entrada',
  'connect.smtp_host': 'Servidor de saída (SMTP)',
  'connect.smtp_port': 'Porta de saída',
  'connect.caldav': 'Calendário (CalDAV)',
  'connect.carddav': 'Contactos (CardDAV)',

  // --- Códigos de recuperación que quedan ---
  'security.codes.left': 'Códigos de recuperação restantes: {count}',
  'security.codes.low': 'Peça novos antes de ficar sem nenhum.',

  // --- Actividad: filtro, dirección nueva y exportación ---
  'activity.filter': 'Filtrar por tipo',
  'activity.filter.all': 'Tudo',
  'activity.new_ip': 'Endereço IP não visto antes nesta lista',
  'activity.export_hint': 'Linhas: {count}, com a data, o evento e o endereço IP.',
  'activity.csv.date': 'Data',
  'activity.csv.event': 'Evento',
  'activity.export': 'Transferir .csv',

  // --- Asistente «No he sido yo» ---
  'notme.open': 'Não fui eu',
  'notme.sessions':
    'Comece por aqui: termina a sessão de quem tenha entrado e deixa aberta apenas a sua.',
  'notme.devices':
    'Assinale os que não reconhece: um dispositivo de confiança dispensa a verificação em dois passos.',
  'notme.apps':
    'Assinale as que não reconhece: abrem o seu correio sem a verificação em dois passos, e mudar a palavra-passe não as revoga.',
  'notme.second':
    'Confirme que a verificação em dois passos está ativada e que tudo o que aparece aqui é seu.',
  'notme.elsewhere':
    'Remover ou alterar algo faz-se na respetiva secção. Quando voltar, continua neste passo.',
  'notme.password': 'Deixe-a para o fim: alterá-la fecha todas as sessões, incluindo esta.',
  'notme.remove': 'Remover os assinalados',
};
