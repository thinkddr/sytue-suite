/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { AppCatalog } from '@sytue/i18n';
import type { en } from './en.js';

export const pt: AppCatalog<typeof en> = {
  // --- Cromo del sitio ---------------------------------------------------
  'skip.content': 'Saltar para o conteúdo',
  'nav.office': 'Office europeu',
  'nav.breadcrumb': 'Caminho de navegação',
  'nav.products': 'Produtos',
  'nav.sovereignty': 'Soberania',
  'nav.standards': 'Normas abertas',
  'nav.pricing': 'Preços',
  'footer.office': 'Office europeu',
  'footer.pricing': 'Preços',
  'home.pricing.title': 'Três planos, a suite completa',
  'home.pricing.body':
    'Os mesmos produtos nos três: o que muda é o armazenamento por utilizador. Sem edições reduzidas.',
  'home.pricing.tax': 'sem IVA',
  'home.pricing.per': '/Utilizador/Mês',
  'home.pricing.cta': 'Falar com a equipa comercial',
  'home.pricing.commitment.title': 'Um compromisso para toda a vida',
  'home.pricing.commitment.body':
    'O preço por utilizador sobe 0,50 € a cada quatro anos, e mais nada: para toda a vida. Fica a sabê-lo no dia em que adere e não muda.',
  'home.pricing.included.title': 'Uma única edição',
  'home.pricing.included.body':
    'Sem planos por funcionalidade, sem escalões, sem edições reduzidas: a suite completa está incluída no preço por utilizador, com as mesmas funcionalidades para todos.',
  'home.pricing.metered.title': 'O que é faturado à parte',
  'home.pricing.metered.body': 'O armazenamento adicional: por utilização ou em blocos.',
  'home.pricing.storage.title': 'O armazenamento é partilhado',
  'home.pricing.storage.body':
    'A quota de cada pessoa soma-se à da organização: o que uma pessoa não usa fica disponível para o resto da organização. E a quota por utilizador pode ser ajustada a partir da organização.',
  'home.pricing.more': 'Preços em detalhe, com calculadora',
  'meta.pricing.title': 'Preços — Sytue One',
  'meta.pricing.description':
    'Três planos com a suite completa, com preço por utilizador e mês. Calcule quanto custa o Sytue One à sua organização.',
  'pricing.calc.title': 'Quanto custaria?',
  'pricing.calc.body': 'Escolha um plano e quantas pessoas o vão usar.',
  'pricing.calc.plan': 'Plano',
  'pricing.calc.seats': 'Número de utilizadores',
  'pricing.calc.seatsHelp': 'Um utilizador por cada pessoa com conta própria.',
  'pricing.calc.education': 'Instituição de ensino',
  'pricing.calc.perUser': 'Por utilizador e mês',
  'pricing.calc.total': 'Total por mês',
  'nav.downloads': 'Transferências',
  'nav.aria': 'Navegação do site',
  'nav.ariaMobile': 'Navegação móvel',
  'nav.home': 'Sytue One — Início',
  'nav.openMenu': 'Abrir o menu',
  'nav.closeMenu': 'Fechar o menu',
  'theme.toLight': 'Mudar para o modo claro',
  'theme.toDark': 'Mudar para o modo escuro',
  'lang.label': 'Idioma',
  'cta.start': 'Começar grátis',
  'cta.signIn': 'Iniciar sessão',
  'cta.seeSuite': 'Ver a suite',

  // --- Portada -----------------------------------------------------------
  'meta.home.title': 'Sytue One — Office europeu e suite de produtividade soberana',
  'meta.home.description':
    'Sytue One: o office europeu 100 % na UE. Documentos, folhas de cálculo, apresentações, PDF, correio, ficheiros, calendário e videochamadas em padrões abertos.',
  'home.hero.lead': 'A sua produtividade,',
  'home.hero.accent': 'soberana e europeia',
  'home.hero.subtitle':
    'Correio, ficheiros, documentos, calendário, chat e videochamadas — integrados numa única aplicação e alojados inteiramente na UE.',
  'home.hero.note': 'Sem cartão. Dados na Scaleway (UE). Migração assistida.',
  'home.privacy.title': 'O seu trabalho é seu. A sua privacidade também.',
  'home.privacy.body': 'Não vendemos os seus dados nem os usamos para criar perfis publicitários.',
  'home.privacy.anonymity':
    'O Sytue Analytics protege a sua privacidade com estatísticas agregadas, sem cookies de rastreio e com identificadores pseudónimos de visitantes que mudam diariamente e são separados por sítio.',
  'home.privacy.account':
    'Para usar a suite, precisamos de dados da conta e registos de acesso que nos permitam prestar o serviço e mantê-lo seguro.',
  'home.privacy.link': 'Como protegemos a sua privacidade',
  'home.stats.aria': 'Presença europeia',
  'home.stats.regions': 'Regiões da UE (fr-par · nl-ams · zona própria em Madrid)',
  'home.stats.apps': 'Aplicações com uma única identidade',
  'home.stats.standards': 'Normas abertas: OIDC, JMAP, CalDAV, CardDAV e WebDAV',
  'home.products.title': 'Uma suite, uma experiência',
  'home.products.subtitle':
    'Todos os produtos partilham o mesmo design, a mesma identidade e a mesma estrutura. Parecem e funcionam como uma única aplicação.',
  'home.integration.title': 'Integração como uma suite deve funcionar',
  'home.integration.subtitle':
    'Um único registo abre tudo. Aprovisionamento automático (SCIM) a partir do Sytue ID.',
  'home.integration.sso.title': 'Início de sessão único',
  'home.integration.sso.body': 'Uma identidade (Sytue ID) para toda a suite. SSO + MFA/WebAuthn.',
  'home.integration.shell.title': 'Estrutura comum',
  'home.integration.shell.body':
    'Barra superior, seletor de aplicações, pesquisa e notificações globais em todos os produtos.',
  'home.integration.cross.title': 'Ações entre aplicações',
  'home.integration.cross.body':
    'Anexe a partir do Drive no Mail, transforme um email num evento do Calendar e partilhe-o no Rooms sem interromper o trabalho.',
  'home.sovereignty.title': 'Soberania a sério',
  'home.sovereignty.body':
    'Não é uma promessa de marketing: é a arquitetura. A infraestrutura funciona apenas em regiões europeias, e tudo assenta em protocolos abertos e auditáveis, sem portas traseiras.',
  'home.sovereignty.link': 'Porquê normas abertas',
  'home.sovereignty.eu.title': '100% na UE',
  'home.sovereignty.eu.body':
    'Toda a infraestrutura na UE: Scaleway (fr-par / nl-ams) e uma zona própria em Madrid. Sem fornecedores dos EUA para dados pessoais.',
  'home.sovereignty.gdpr.title': 'Conformidade com o RGPD',
  'home.sovereignty.gdpr.body':
    'Acordo de tratamento de dados, registo das atividades de tratamento, procedimento para pedidos dos titulares e prazos de conservação. Cifrado em trânsito (TLS 1.3), em repouso e com cofre pós-quântico opcional ponto a ponto.',
  'home.sovereignty.lockin.title': 'Sem dependência',
  'home.sovereignty.lockin.body':
    'Assente em normas abertas: OIDC, JMAP, CalDAV, CardDAV e WebDAV. Os seus dados continuam portáteis.',
  'home.standards.overline': 'Trabalho original da Sytue',
  'home.standards.title': 'Assente em normas abertas',
  'home.standards.body':
    'Cada produto da Sytue é trabalho original, escrito em Go e Astro + Preact sobre protocolos abertos (OIDC, JMAP, CalDAV, CardDAV, WebDAV). Sem motores de terceiros: os seus dados são portáteis e a sua suite é soberana.',
  'home.cta.title': 'Retome o controlo do seu trabalho',
  'home.cta.body':
    'Comece hoje com a sua organização. Migração assistida a partir do Google Workspace ou do Microsoft 365.',
  'home.cta.primary': 'Criar a minha organização',
  'home.cta.secondary': 'Falar com a equipa comercial',

  // --- Rejilla de productos ----------------------------------------------
  'grid.discover': 'Descobrir',
  'product.mail.blurb': 'Correio privado e europeu sobre JMAP — sem rastreadores nem publicidade.',
  'product.drive.blurb': 'Ficheiros e colaboração, com a sua própria marca.',
  'product.docs.blurb':
    'Documentos colaborativos com estilos, desenhos, referências e exportação PDF.',
  'product.calendar.blurb': 'Um calendário CalDAV ligado ao resto da suite.',
  'product.contacts.blurb': 'Contactos CardDAV, partilhados em toda a organização.',
  'product.notes.blurb':
    'Cadernos, diário, tarefas e desenho com caneta — cifrados e prontos offline.',
  'product.photos.blurb': 'Galeria e editor de imagem não destrutivo com camadas e vetores.',
  'product.rooms.blurb': 'Canais cifrados, mensagens e videochamadas de equipa num só lugar.',
  'product.cast.blurb': 'Vídeo a pedido e em direto: carregar, emitir e partilhar, na UE.',
  'product.pages.blurb':
    'Sites e lojas online para a sua empresa, desenhados à sua medida e publicados na UE.',
  'product.bases.blurb': 'Relatórios interativos, dados externos e tabelas colaborativas, na UE.',
  'product.cloud.blurb': 'Uma plataforma de implementação e dados geridos, na UE.',
  'product.id.blurb': 'Uma identidade única (SSO + MFA) com o Sytue ID.',
  'product.one.blurb':
    'A página inicial da suite: aplicações, ações rápidas, atividade recente e avisos.',
  'product.sheets.blurb':
    'Folhas de cálculo com fórmulas, dados externos e gráficos, editadas a várias mãos.',
  'product.slides.blurb': 'Apresentações com a sua marca, temas e vista de apresentador.',
  'product.pdf.blurb': 'Leia, anote, assine e organize os seus PDF sem saírem da Europa.',
  'product.console.blurb':
    'Administração da organização: pessoas, acessos, conformidade e auditoria.',
  'product.erp.blurb':
    'Vinte e quatro módulos e uma contabilidade em partidas dobradas que a base de dados não deixa desequilibrar.',

  // --- Fichas de producto -------------------------------------------------
  'productPage.back': 'A suite completa',
  'productPage.features': 'Tudo o que o {name} faz',
  'productPage.featuresPlanned': 'O que o {name} vai fazer',
  'productPage.builtOn': 'Assente em {standard}',
  'productPage.fromScratch':
    'O editor de Docus, Calcus, Diapos e CertiPDF é escrito de raiz: motor próprio da Sytue, não uma integração de terceiros.',
  'productPage.shot': 'O ecrã principal do {name}, exatamente como aparece ao iniciar sessão.',
  'productPage.shotFeatures': 'O {name} em funcionamento, com as funcionalidades no ecrã.',
  'productPage.open': 'Abrir o {name}',
  'productPage.enDesarrollo': 'Este produto está em desenvolvimento: ainda não está disponível.',
  'productPage.included':
    'Incluído no Sytue One: uma identidade (Sytue ID) e um único registo dão acesso a todos os produtos. Dados 100% na UE (Scaleway) e portáteis através de normas abertas.',
  'product.mail.tagline': 'Correio privado e europeu, sem rastreadores nem publicidade.',
  'product.mail.standard': 'JMAP (norma aberta)',
  'product.mail.p1':
    'Uma caixa de entrada rápida com conversas, etiquetas, filtros, adiar e pesquisas guardadas.',
  'product.mail.p2': 'Ligue contas externas (Gmail, Outlook, Yahoo, iCloud, IMAP e POP3).',
  'product.mail.p3': 'Cofre pós-quântico opcional, anexos do Drive e ligação ao Calendar.',
  'product.mail.p4':
    'Cifrado em trânsito (TLS 1.3). A infraestrutura da Sytue está na UE. A localização dos serviços externos depende do respetivo fornecedor.',
  'product.drive.tagline': 'Os seus ficheiros e a sua colaboração, com a marca da sua organização.',
  'product.drive.standard': 'WebDAV (norma aberta)',
  'product.drive.p1':
    'Carregar, organizar e partilhar com ligações controladas (permissões e validade).',
  'product.drive.p2': 'Cofre cifrado pós-quântico no lado do cliente, desbloqueado com o Sytue ID.',
  'product.drive.p3':
    'Ligue armazenamento externo: Google Drive, OneDrive, S3, WebDAV ou o seu NAS.',
  'product.drive.p4':
    'Armazenamento S3 em regiões europeias, com visualizadores integrados e ferramentas PDF.',
  'product.docs.tagline':
    'Documentos com coedição em tempo real, paginação completa e formatos abertos.',
  'product.docs.standard': 'Formatos ODF/OOXML e coedição em tempo real',
  'product.docs.p1':
    'Escreva em conjunto, com presença em direto, comentários em fio e controlo de alterações.',
  'product.docs.p2': 'Estilos próprios, secções de página, equações, desenhos e referências.',
  'product.docs.p3': 'Modelos da organização, temas de marca e exportação acessível para PDF/UA-1.',
  'product.docs.p4': 'Abra ficheiros do Word e OpenDocument; tudo guardado no seu Drive europeu.',
  'product.calendar.tagline': 'O seu calendário, ligado ao resto da suite.',
  'product.calendar.standard': 'CalDAV (norma aberta)',
  'product.calendar.p1':
    'Vistas de dia, vários dias, semana, mês e agenda com segundo fuso horário.',
  'product.calendar.p2':
    'Eventos periódicos, avisos de conflito, disponibilidade partilhada e lembretes nativos.',
  'product.calendar.p3': 'Crie eventos diretamente a partir de um email no Mail ou de uma nota.',
  'product.calendar.p4': 'Funciona com qualquer cliente CalDAV.',
  'product.contacts.tagline': 'Os contactos da sua organização, partilhados e portáteis.',
  'product.contacts.standard': 'CardDAV (norma aberta)',
  'product.contacts.p1':
    'Livro de endereços partilhado em toda a organização, com interações recentes.',
  'product.contacts.p2': 'Importação e exportação em vCard e CSV.',
  'product.contacts.p3': 'Junte duplicados sem perder dados e detete fichas incompletas.',
  'product.contacts.p4': 'Funciona com qualquer cliente CardDAV.',
  'product.notes.tagline': 'Tudo o que quer guardar, num só lugar e nas suas mãos.',
  'product.notes.standard': 'Modelo próprio sobre normas abertas (API REST própria)',
  'product.notes.p1':
    'Cadernos encaixados, diário, tarefas unificadas e vistas livre, em colunas ou em lista.',
  'product.notes.p2':
    'Editor por blocos, desenho com caneta e ligações ao Drive, Docus, Calendar, Rooms e outras notas.',
  'product.notes.p3': 'Cifra ponto a ponto: a sua chave nunca sai do seu dispositivo.',
  'product.notes.p4':
    'Captura sem ligação e controlo total sobre o que entra na pesquisa da suite.',
  'product.rooms.tagline': 'Canais, mensagens e videochamadas de equipa, unificados.',
  'product.rooms.standard': 'Mensagens cifradas ponto a ponto (Matrix) e chamadas WebRTC (LiveKit)',
  'product.rooms.p1':
    'Canais cifrados ponto a ponto, mensagens diretas e conversas entre organizações.',
  'product.rooms.p2': 'Videochamadas e mensagens de voz integradas em cada canal.',
  'product.rooms.p3': 'Menções, lembretes, respostas guardadas e notificações unificadas da suite.',
  'product.rooms.p4':
    'Histórico pesquisável, leitura sem ligação e integração com o Drive em todo o Sytue One.',
  'product.cloud.p4': 'Domínios próprios com TLS automático.',
  'product.cloud.p3': 'Armazenamento S3 e funções geridos.',
  'product.cloud.p2': 'Base de dados Postgres com API REST automática.',
  'product.cloud.p1': 'Uma pré-visualização para cada PR e reversão imediata.',
  'product.cloud.standard': 'PaaS nativa de Kubernetes',
  'product.cloud.tagline': 'O seu código implementado e os seus dados geridos, na União Europeia.',
  'product.id.tagline': 'Uma identidade para toda a suite. SSO + MFA.',
  'product.id.standard': 'OpenID Connect / OAuth 2.0 (norma aberta)',
  'product.id.p1':
    'Início de sessão único em todos os produtos — desbloqueia também o cofre cifrado.',
  'product.id.p2': 'Chaves de acesso (WebAuthn), MFA por TOTP e acesso com telemóvel verificado.',
  'product.id.p3': 'Aprovisionamento automático (SCIM) e federação SAML a partir do seu diretório.',
  'product.id.p4':
    'Perfil, sessões, exportação autónoma de dados e controlo da conta num só lugar.',
  'product.one.tagline': 'Todo o Sytue One à distância de um clique, pela mesma porta.',
  'product.one.standard': 'Um único início de sessão (Sytue ID) para toda a suite',
  'product.one.p1':
    'Lançador personalizável com as suas aplicações, contadores por ler e ferramentas ligadas.',
  'product.one.p2': 'Pesquisa em toda a suite e paleta de comandos (⌘K) com filtros e calculadora.',
  'product.one.p3':
    'Reuniões de hoje com ligação de acesso, correio por ler, relógios do mundo, quota e trabalho recente.',
  'product.one.p4':
    'Aplicações nativas para computador e telemóvel que também funcionam sem ligação nem conta.',
  'product.sheets.tagline': 'Números que fazem sentido, numa folha que trabalha consigo.',
  'product.sheets.standard': 'Formatos ODF/OOXML e coedição em tempo real',
  'product.sheets.p1':
    'Mais de 850 fórmulas, Gestor de nomes, Análise rápida e auditoria de fórmulas.',
  'product.sheets.p2':
    'Traga e transforme dados externos de bases de dados SQL, API e Sytue Dashboards.',
  'product.sheets.p3':
    'Tabelas dinâmicas avançadas, linhas temporais, segmentações e mais de 15 tipos de gráficos.',
  'product.sheets.p4': 'Exportação para ODS, XLSX e PDF; abrir ficheiros do Excel.',
  'product.slides.tagline': 'Conte a história; o diapositivo acompanha.',
  'product.slides.standard': 'Formatos ODF/OOXML e coedição em tempo real',
  'product.slides.p1':
    'Temas, esquemas e modelos globais personalizados com a identidade da sua organização.',
  'product.slides.p2':
    'Vista de apresentador com notas, ponteiro laser, caneta em direto e emissão no Cast.',
  'product.slides.p3': '62 formas, fusão vetorial, efeitos, gráficos, SmartArt e equações.',
  'product.slides.p4': 'Exportação para ODP, PPTX e PDF; abrir ficheiros do PowerPoint.',
  'product.pdf.tagline': 'PDF do princípio ao fim, no seu browser e nas aplicações nativas.',
  'product.pdf.standard': 'PDF (ISO 32000) com anotações, formulários padrão e assinaturas eIDAS',
  'product.pdf.p1': 'Leia confortavelmente, realce, comente, desenhe, meça e compare documentos.',
  'product.pdf.p2':
    'Assine com o seu certificado, peça assinaturas externas e verifique a revogação.',
  'product.pdf.p3':
    'Organizador visual de páginas: juntar, dividir, intercalar, folheto, recortar e marca de água.',
  'product.pdf.p4':
    'Formulários, rasura definitiva, OCR, palavras-passe e suporte completo do cofre no dispositivo.',
  'product.console.tagline': 'Governe a suite sem sair de um único ecrã.',
  'product.console.standard': 'SCIM, SAML e OpenID Connect (normas abertas)',
  'product.console.p1':
    'Pessoas, grupos estáticos e dinâmicos, funções e permissões por módulo do ERP.',
  'product.console.p2':
    'SSO com o seu fornecedor, aprovisionamento SCIM e políticas de acesso externo.',
  'product.console.p3':
    'Regras de acesso condicional, dispositivos de confiança e acesso privilegiado com aprovação.',
  'product.console.p4':
    'Registos RGPD, retenções legais e registo de auditoria exportável para o seu SIEM.',
  'product.erp.tagline': 'O ERP completo, com o catálogo de modelos como ficheiro de dados.',
  'product.erp.standard':
    'Contabilidade em partidas dobradas, catálogo de modelos em JSON e uma única API REST',
  'product.erp.p1':
    'Vinte e quatro módulos e trinta e seis modelos: contactos, vendas, compras, inventário, produção, faturação, contabilidade, projetos e recursos humanos.',
  'product.erp.p2':
    'Encadeamento VERI*FACTU, faturação eletrónica Facturae e UBL, banca Norma 43 e POS integrado.',
  'product.erp.p3':
    'O dinheiro é guardado em cêntimos inteiros, nunca em vírgula flutuante, e é a base de dados que garante o equilíbrio.',
  'product.erp.p4':
    'Os lançamentos registados são intocáveis: corrigem-se com outro lançamento, e é isso que distingue um razão de uma folha de cálculo.',
  'product.one.f1':
    'Lançador personalizável com todas as aplicações da suite (reordenar, ocultar, indicadores por ler) e ferramentas de terceiros ligadas pela sua organização.',
  'product.one.f2':
    'Ações rápidas: escrever um email, novo documento, carregar para o Drive, criar evento, contacto, nota ou canal.',
  'product.one.f3':
    'Página inicial com reuniões a que aderir, contagem decrescente, amanhã e esta semana, correio por ler, relógios do mundo e espaço usado.',
  'product.one.f4':
    'Pesquisa global e paleta de comandos (⌘K / Ctrl+K) com filtros por aplicação e data, pesquisas recentes, comandos do portal e calculadora integrada.',
  'product.one.f5':
    'Atividade recente em toda a suite com afixar e remover, mais pesquisa e filtros em Atividade.',
  'product.one.f6':
    'Centro de notificações partilhado entre todas as suas organizações, com pesquisa, agrupamento de duplicados, leitura em lote e estado personalizado com validade.',
  'product.one.f7':
    'Assistente «Trazer os seus dados» em autosserviço para importar correio, ficheiros, calendário e contactos do Google Workspace ou Microsoft 365.',
  'product.one.f8':
    'Um único início de sessão desbloqueia o cofre cifrado pós-quântico no Drive, Mail, Photos, Notepads e Rooms.',
  'product.one.f9':
    'Ligue os seus dispositivos: perfil para iPhone e Mac, Android e computador, em dois passos.',
  'product.one.f10':
    'Aplicações nativas para computador e telemóvel com widgets interativos do sistema, atualizações automáticas e utilização completa sem ligação nem conta.',
  'product.one.f11': 'Assistente de boas-vindas que deixa a organização pronta sem manuais.',
  'product.mail.f1':
    'Conversas agrupadas com leitura, resposta, reencaminhamento como anexo, pesquisa na conversa e impressão completa.',
  'product.mail.f2':
    'Pastas, etiquetas coloridas, remetentes importantes, pesquisas recentes e guardadas e operadores (from:, has:attachment, is:unread…).',
  'product.mail.f3':
    'Regras automáticas à chegada ou sobre o correio existente, adiar, silenciar conversas, afixar e lembretes de seguimento.',
  'product.mail.f4':
    'Envio agendado (com opção de enviar agora), «Anular envio», enviar e arquivar e fila de redação sem ligação.',
  'product.mail.f5':
    'Várias assinaturas, modelos de resposta guardados, aliases de remetente e resposta automática de férias.',
  'product.mail.f6': 'Caixas de correio partilhadas e delegadas com permissões de leitura e envio.',
  'product.mail.f7':
    'Editor formatado com anexos do Drive sem duplicar ficheiros, redução de fotografias, arrastar e largar e aviso de endereços externos.',
  'product.mail.f8':
    'Conteúdo remoto bloqueado por predefinição, contador de rastreadores, avisos de ligações enganosas e cancelamento de subscrição num clique.',
  'product.mail.f9':
    'Autenticação do remetente (SPF, DKIM, DMARC) e correio assinado (PGP e S/MIME) verificados e assinalados; cabeçalhos em bruto e vista original (.eml).',
  'product.mail.f10':
    'Caixa de correio opcional no cofre cifrado pós-quântico com operadores de pesquisa, regras e integração com o Drive.',
  'product.mail.f11':
    'Contas externas dentro do Mail: ligue Gmail, Outlook, Yahoo, iCloud, IMAP e POP3 junto à sua caixa Sytue.',
  'product.mail.f12':
    'Acesso também a partir do Thunderbird, Outlook, Apple Mail ou do telemóvel, com palavras-passe de aplicação.',
  'product.mail.f13':
    'Pré-visualização integrada de anexos, transferência de todos os anexos em ZIP e cópia num clique de códigos de verificação.',
  'product.mail.f14':
    'Endereços em etiquetas com o Contacts a um clique, passagem automática para BCC com muitas pessoas e aviso se escrever «em anexo» sem anexar nada.',
  'product.mail.f15':
    'Higiene da caixa de entrada: limpe todo o correio de um remetente, veja o que ocupa mais espaço e mova ou transfira em lote.',
  'product.mail.f16':
    'Regras diretamente a partir de um email aberto, esvaziar o lixo de uma só vez, vista de lista compacta e atalhos de teclado com «?».',
  'product.drive.f1':
    'A minha unidade, unidades de equipa, partilhados comigo, pastas afixadas, recentes, favoritos e lixo pesquisável com restauro em lote.',
  'product.drive.f2':
    'Arraste ou cole para carregar, gestão de conflitos, cancelar carregamentos, anular mover/mudar o nome e ações em lote.',
  'product.drive.f3':
    'Ligações de partilha com dois níveis (ver ou editar), palavra-passe e validade, além de etiquetas de confidencialidade que bloqueiam ligações públicas.',
  'product.drive.f4': 'Histórico de versões com restauro e comparação lado a lado entre versões.',
  'product.drive.f5':
    'Visualizadores integrados sem transferir: imagens com zoom, rotação e apresentação, Markdown formatado, tabelas CSV, PDF e pré-visualização/extração ZIP.',
  'product.drive.f6':
    'Crie e edite ficheiros de texto simples no local, ou abra documentos de escritório no Docus, Calcus, Diapos e CertiPDF.',
  'product.drive.f7':
    'Organize páginas de um PDF diretamente no Drive: selecionar, reordenar, apagar, rodar, numerar, marca de água, cabeçalhos e rodapés.',
  'product.drive.f8':
    'Cofre cifrado pós-quântico no cliente (age-MLKEM768-X25519), desbloqueado uma vez com o Sytue ID e partilhado em toda a suite.',
  'product.drive.f9':
    'Ligue o seu próprio armazenamento: Google Drive, Microsoft OneDrive, buckets S3, WebDAV ou um NAS local através de um túnel Sytue.',
  'product.drive.f10':
    'Ferramentas de espaço: filtrar por tipo de ficheiro, tamanho das pastas, detetor de duplicados, ficheiros maiores e exportação da pasta em CSV.',
  'product.drive.f11':
    'Partilhe num canal do Rooms, anexe no Mail sem duplicar o ficheiro ou copie um vídeo diretamente para o Sytue Cast.',
  'product.drive.f12':
    'Acesso WebDAV e cliente nativo para computador integrado no gestor de ficheiros do sistema.',
  'product.drive.f13': 'Armazenamento S3 em regiões europeias, com a quota sempre visível.',
  'product.drive.f14': 'Fila sem ligação na aplicação nativa e pesquisa em toda a suite.',
  'product.docs.f1':
    'Edição colaborativa em tempo real com presença em direto, painel Atividade e chamadas de voz ou vídeo diretamente a partir do documento.',
  'product.docs.f2':
    'Friso com separadores: Base, Inserir, Esquema, Referências, Correspondência e Rever.',
  'product.docs.f3':
    'Estilos próprios de parágrafo e caráter, versaletes, espaçamento entre letras, limites e sombreado, estilos de sublinhado, rasurado duplo e efeitos de texto.',
  'product.docs.f4':
    'Paginação completa: secções com formatos e margens próprios, cabeçalhos e rodapés de primeira página e pares, capas, capitulares, números de linha, hifenização automática e marcas invisíveis (¶).',
  'product.docs.f5':
    'Editor vetorial de desenhos, 62 formas do Office (28 com alças amarelas e gradientes), SmartArt, gráficos, caixas de texto com moldagem e brilho/contraste/recolorir em imagens.',
  'product.docs.f6':
    'Tabelas com galeria de 24 estilos, ordenação, conversão texto-tabela e tabela-texto, mais relatórios do Power BI incorporados.',
  'product.docs.f7':
    'Editor de equações, marcadores, ligações internas, esquema recolhível, índices de conteúdo, figuras e tabelas, notas de rodapé e citações MLA, Chicago, ISO 690 e IEEE.',
  'product.docs.f8': 'Correspondência: impressão em série para cartas, envelopes e etiquetas.',
  'product.docs.f9':
    'Comentários em fio, controlo de alterações, comparação lado a lado de versões e secções protegidas por pessoa.',
  'product.docs.f10':
    'Escrita e acessibilidade: localizar e substituir com regex, correção automática, objetivo de palavras, legibilidade, modo de concentração, leitura em voz alta e verificador de acessibilidade.',
  'product.docs.f11':
    'Modelos da organização com versões, blocos reutilizáveis, temas de marca atualizáveis num clique e ligações públicas com palavra-passe e validade.',
  'product.docs.f12':
    'Assistente de IA opcional para reescrever, traduzir ou resumir, apenas se a sua organização o ativar.',
  'product.docs.f13':
    'Exportação para ODT, DOCX, PDF/UA-1 acessível, HTML e Markdown; abrir ficheiros do Word e OpenDocument a partir do Drive.',
  'product.docs.f14':
    'Cabeçalhos, rodapés, numeração personalizada de páginas, símbolos e marcas de água.',
  'product.docs.f15':
    'Gravação automática no seu Drive europeu, com histórico completo de versões.',
  'product.sheets.f1':
    'Mais de 850 fórmulas com ajuda contextual, recálculo instantâneo e Gestor de nomes (livro ou folha).',
  'product.sheets.f2':
    'Auditoria de fórmulas: mostrar fórmulas, rastrear precedentes e dependentes, avaliação passo a passo, janela de monitorização, painéis divididos e Ir para especial.',
  'product.sheets.f3':
    'Formatação: estilos de célula, formatação condicional (médias, datas, ícones, barras), sublinhado duplo e contabilístico, rotação, reduzir para ajustar e formatos numéricos regionais.',
  'product.sheets.f4':
    'Ferramentas de dados: Análise rápida (Ctrl+Q), preenchimento rápido por exemplo, séries, folha de previsão, consolidar, estatísticas de coluna, caixas de verificação e validação.',
  'product.sheets.f5':
    'Vistas de filtro pessoais com nome, filtro avançado por critérios, ordenação multicoluna e ordenar ou filtrar por cor ou ícone.',
  'product.sheets.f6':
    'Gráficos e visuais: cascata, histograma, Pareto, funil, caixa e bigodes, mapa de árvore, explosão solar, bolhas, bolsa, gráfico dinâmico, gráficos sparkline, linhas de tendência, barras de erro e eixos secundários.',
  'product.sheets.f7':
    'Tabelas dinâmicas com campos e itens calculados, agrupamento, diferenças, classificações, linhas temporais, segmentações e detalhe.',
  'product.sheets.f8':
    'Dados externos: traga, transforme passo a passo e atualize dados de PostgreSQL, MySQL, MariaDB, SQL Server, API REST e Sytue Dashboards.',
  'product.sheets.f9':
    'Solver para encontrar o valor que cumpre um objetivo, mais scripts de utilizador e macros.',
  'product.sheets.f10':
    'Formas e imagens na folha: 62 formas do Office com alças amarelas, gradientes, reflexo, brilho, bisel e correções de imagem.',
  'product.sheets.f11':
    'Folhas protegidas com intervalos editáveis por pessoa, comentários ancorados a células e colaboração em tempo real com presença.',
  'product.sheets.f12':
    'Configuração de impressão: área de impressão, linhas ou colunas de título repetidas, margens, tamanho de papel e ajuste às páginas.',
  'product.sheets.f13':
    'Pesquisa em todo o livro, destaque de linha e coluna ativas e ocultar ou mostrar folhas.',
  'product.sheets.f14':
    'Exportação para ODS, XLSX e PDF; abrir ficheiros do Excel e Calc a partir do Drive.',
  'product.slides.f1':
    'Temas e paletas personalizados com a marca da sua organização, esquemas próprios, edição do modelo global e avisos de contraste.',
  'product.slides.f2':
    '62 formas do Office com alças amarelas, fusão de formas e desenho à mão livre, gradientes, SmartArt, gráficos, conectores e equações.',
  'product.slides.f3':
    'Efeitos visuais em formas, imagens e texto: sombras exteriores e interiores, brilho, contornos suaves, reflexo, bisel, efeitos de texto, recorte/substituição e brilho/contraste/recolorir.',
  'product.slides.f4':
    'Galeria de 24 estilos de tabela, secções com nome na barra de diapositivos, vista de esquema e reutilização de diapositivos de outras apresentações com secções e comentários.',
  'product.slides.f5':
    'Vídeo e áudio incorporados com corte na aplicação, legendas WebVTT multilingues e narração de voz por diapositivo.',
  'product.slides.f6':
    'Apresentação em ecrã inteiro com vista de apresentador, pausa do cronómetro, ponteiro laser (L), caneta e borracha em direto (D/E) e grelha de diapositivos (G).',
  'product.slides.f7':
    'Apresentações personalizadas, ensaio de temporizações, animações e transições (limpar, cobrir, descobrir, dividir, caixa) com duração e atraso.',
  'product.slides.f8':
    'Apresente em direto através do Sytue Cast, agendando a emissão e sincronizando o diapositivo ativo.',
  'product.slides.f9':
    'Colaboração em tempo real com presença, comentários ancorados ao diapositivo, anular/refazer global e chamadas diretamente da apresentação.',
  'product.slides.f10':
    'Proteja diapositivos, objetos ou o modelo global contra alterações, com ou sem palavra-passe.',
  'product.slides.f11':
    'Verificador de acessibilidade incluindo o modelo global, localizar e substituir nas notas do orador e impressão de folhetos ou páginas de notas.',
  'product.slides.f12':
    'Exportação para ODP, PPTX e PDF; abrir ficheiros do PowerPoint e Impress a partir do Drive.',
  'product.slides.f13': 'Gravação automática com histórico completo de versões.',
  'product.pdf.f1':
    'Visualizador rápido com índice, miniaturas, pesquisa realçada, voltar ao ponto anterior, retomar onde ficou, papel escuro e sépia, deslocação automática e modo de apresentação.',
  'product.pdf.f2':
    'Anotações: realçar, sublinhar, rasurar, comentários em fio, desenho à mão livre, formas, setas, carimbos personalizados e controlos de traço, preenchimento e opacidade.',
  'product.pdf.f3':
    'Caixas de texto, medições de distância e área, capturas de zona e extração de imagens.',
  'product.pdf.f4': 'Formulários: preencha os campos existentes ou crie e edite os seus.',
  'product.pdf.f5':
    'Assinaturas digitais: assine com o certificado do sistema (incluindo selos qualificados) e peça assinaturas a pessoas dentro ou fora da sua organização.',
  'product.pdf.f6':
    'Painel de verificação de assinaturas com controlo opcional de revogação OCSP/CRL e suporte para a Lista de Confiança da UE.',
  'product.pdf.f7':
    'Rasura definitiva: o que marcar desaparece do próprio ficheiro, não apenas da vista.',
  'product.pdf.f8':
    'Organizador visual de páginas: juntar, dividir em ficheiros, extrair, apagar, reordenar, rodar, intercalar, dividir páginas duplas, várias por folha e folheto.',
  'product.pdf.f9':
    'Recorte visual ou eliminação automática de margens brancas, numeração de páginas (incluindo Bates), cabeçalhos, rodapés, marcas de água, fundos e metadados editáveis.',
  'product.pdf.f10':
    'Comparação lado a lado de dois PDF e impressão seletiva das páginas escolhidas.',
  'product.pdf.f11':
    'Camada de texto OCR para tornar pesquisáveis PDF digitalizados (quando o Sytue AI está ativado pela sua organização).',
  'product.pdf.f12': 'Documentos protegidos por palavra-passe e permissões granulares.',
  'product.pdf.f13': 'Leitura em voz alta com controlos de voz e anulação das alterações recentes.',
  'product.pdf.f14':
    'Suporte completo no dispositivo para PDF guardados no cofre cifrado do Drive: proteger, rasurar, assinar, comparar e certificar sem sair do dispositivo.',
  'product.calendar.f1':
    'Vistas de mês, semana, 2 a 6 dias, dia e agenda, com pontos no minimês, «Hoje», formato 12/24 h, primeiro dia configurável e atualização automática.',
  'product.calendar.f2': 'Segundo fuso horário apresentado junto ao seu horário principal.',
  'product.calendar.f3':
    'Recorrência flexível (diária, semanal, mensal a cada N ou por posição no mês); edite apenas este, este e os seguintes, ou todos.',
  'product.calendar.f4':
    'Lembretes por evento com adiar, botão direto «Aderir à reunião» e alertas nativos do sistema mesmo com a aplicação fechada (incluindo calendários partilhados).',
  'product.calendar.f5':
    'Convites com resposta (sim, talvez, não), colar vários endereços com sugestões do Contacts e ocultar eventos recusados.',
  'product.calendar.f6':
    '«Encontrar um horário» livre entre as pessoas convidadas, estado livre/ocupado, avisos de conflito e disponibilidade partilhável.',
  'product.calendar.f7': 'Salas e recursos reserváveis com disponibilidade em tempo real.',
  'product.calendar.f8':
    'Calendários partilhados com permissões, conjuntos de calendários, calendário predefinido e calendários partilhados consigo.',
  'product.calendar.f9':
    'Subscrever calendários externos (ICS), importar ficheiros .ics, manter vários calendários com cores e atribuir cor a eventos individuais.',
  'product.calendar.f10':
    'Modelos de evento, criação rápida, durações rápidas, ligações clicáveis e criação de eventos diretamente do Mail ou Notepads.',
  'product.calendar.f11':
    'Duplique um evento ou copie-o para outro dia ou calendário e exporte-o em .ics ou para o calendário do sistema.',
  'product.calendar.f12': 'Imprima a sua agenda ou guarde-a em PDF.',
  'product.calendar.f13':
    'Funciona com qualquer cliente CalDAV: Calendário da Apple, Thunderbird e outros.',
  'product.calendar.f14':
    'Fila sem ligação e widgets nativos de calendário no computador e no telemóvel.',
  'product.contacts.f1':
    'Livros de endereços, incluindo o diretório partilhado da sua organização e o agrupamento por organização.',
  'product.contacts.f2':
    'Ficha completa: telefones, emails, moradas, organização, aniversário, datas comemorativas, notas rápidas datadas, relações e fotografia.',
  'product.contacts.f3':
    'Painel de interações recentes com os últimos emails e eventos do Calendar com essa pessoa, além de colegas da mesma organização.',
  'product.contacts.f4':
    'Etiquetas (criadas na hora ao etiquetar), favoritos e contactos vistos recentemente.',
  'product.contacts.f5':
    'Deteção e fusão de duplicados sem perder dados, aviso ao criar se a pessoa já existir e filtro de fichas incompletas.',
  'product.contacts.f6':
    'Importação e exportação em vCard e CSV; duplique, copie a ficha ou a ligação, partilhe por email ou exporte um único contacto.',
  'product.contacts.f7':
    'Ações em lote: copiar emails, ver telefones ou agendar uma reunião para uma seleção, mais lixo com recuperação completa.',
  'product.contacts.f8':
    'Pesquisa instantânea com operadores, ordenação por apelido e sugestões automáticas ao escrever no Mail e no Calendar.',
  'product.contacts.f9': 'Funciona com qualquer cliente CardDAV.',
  'product.contacts.f10':
    'Próximos aniversários e datas comemorativas do seu livro de endereços, com adição num clique ao Calendar.',
  'product.contacts.f11':
    'Inicie uma reunião, envie um SMS ou copie um endereço de email sem sair da ficha.',
  'product.contacts.f12': 'Relações clicáveis que abrem diretamente o contacto associado.',
  'product.contacts.f13':
    'Disponível sem ligação no computador e no telemóvel, com sincronização opcional com o Sytue.',
  'product.notes.f1':
    'Cadernos encaixados com ícone, cor, favoritos e arquivo; quatro vistas: tela livre, colunas, lista e quadro por etiqueta.',
  'product.notes.f2':
    'Diário com vistas de dia, semana e mês, «Neste dia» de anos anteriores, agenda do Calendar integrada e sintaxe de captura rápida.',
  'product.notes.f3':
    'Vista unificada de Tarefas de todos os cadernos (pendentes, concluídas, canceladas, adiar, transitar com subtarefas) e lembretes periódicos ativos mesmo com a aplicação fechada.',
  'product.notes.f4':
    'Editor por blocos com menus «/» e «+»: destaques, secções recolhíveis, etiquetas de estado, decisões, datas, colunas, código com realce, imagens e ficheiros.',
  'product.notes.f5':
    'Desenho à mão livre em qualquer nota com Apple Pencil, S Pen e outras canetas (pressão, borracha e duplo toque), guardado em PNG com traços editáveis.',
  'product.notes.f6':
    'Doze tipos de nota: texto, tarefas, ligações, cor, imagem e referências vivas ao Drive, Docus, Calendar, Rooms e outras notas.',
  'product.notes.f7':
    'Ligações wiki «[[», menções «@», ligações inversas, Markdown em linha, cálculo rápido «=», seletor de emojis («:») e alças para reordenar ou converter blocos.',
  'product.notes.f8':
    'Tabelas ordenáveis com cabeçalhos, totais, fusão de células e copiar/colar CSV, além de caixas de verificação marcáveis sem abrir o editor.',
  'product.notes.f9':
    'Escrita sem ruído: largura de leitura, modo de concentração, objetivo de palavras, índice, tempo de leitura, localizar e substituir na nota ou no caderno e modelos próprios.',
  'product.notes.f10':
    'Ferramentas de nota: juntar notas, dividir por títulos, converter caixas em tarefas, comparar versões, proteger notas e copiar como Markdown.',
  'product.notes.f11':
    'Visibilidade por caderno: privado, pessoal, organização ou ligação pública.',
  'product.notes.f12':
    'Cifra ponto a ponto para cadernos sensíveis, desbloqueada sem esforço com o Sytue ID, mais bloqueio por inatividade: a Sytue não os consegue ler.',
  'product.notes.f13':
    'Decide que cadernos entram na pesquisa da suite, com filtros e pesquisas recentes.',
  'product.notes.f14':
    'Exporte um caderno inteiro ou uma única nota para HTML, PDF, Markdown e mais; importe cópias de segurança.',
  'product.notes.f15':
    'Partilhe uma nota num canal do Rooms, largue ou cole para criar notas e mova ou duplique cadernos.',
  'product.notes.f16': 'Fila completa de captura sem ligação e leitura dos cadernos abertos.',
  'product.photos.tagline':
    'As suas fotografias e um editor de imagem não destrutivo completo, sem sair da Europa.',
  'product.photos.standard':
    'Originais no Sytue Drive; motor de edição unificado no browser e nas aplicações nativas',
  'product.photos.p1':
    'Linha temporal por dia, mês ou ano, álbuns, comparação lado a lado e galeria cifrada ponto a ponto.',
  'product.photos.p2':
    'Camadas não destrutivas, grupos, máscaras, modos de mistura, efeitos de camada, ajustes e filtros em direto.',
  'product.photos.p3':
    'Retoque completo, Liquefazer, pintura com pincéis próprios e ABR, malha de deformação, projeção 360° e caneta vetorial.',
  'product.photos.p4':
    'Cada edição é uma receita: o original no Drive nunca é alterado, com histórico ramificado e instantâneos.',
  'product.photos.f1':
    'Linha temporal agrupada por dia, mês ou ano com salto para data, grelha justificada, seleção múltipla, memórias, detetor de duplicados e comparação lado a lado de 2 a 10 fotografias.',
  'product.photos.f2':
    'Álbuns (criar, mudar o nome, afixar, pesquisar, ordenar, capa), visualizador em ecrã inteiro com apresentação configurável, texto alternativo e sugestões de álbuns com IA opcional, e lixo com restauro.',
  'product.photos.f3':
    'Os originais vivem no seu Sytue Drive, os dados EXIF são lidos localmente, as fotografias e álbuns cifrados ponto a ponto funcionam sem atrito e a exportação sai em resolução total.',
  'product.photos.f4':
    'Motor de receitas não destrutivo compilado uma só vez em Go para píxeis idênticos no browser, nas aplicações nativas e na exportação em servidor a resolução total.',
  'product.photos.f5':
    'Pilha completa de camadas: grupos encaixados, máscaras de recorte, opacidade, todos os modos de mistura, intervalos tonais, bloquear, ligar, etiquetas de cor, pesquisa, isolar, estados e 10 efeitos de camada.',
  'product.photos.f6':
    'Coloque outra fotografia da galeria como camada com a sua própria edição: mover, redimensionar, inclinar, rodar, inverter, repetir como padrão, usar como preenchimento ou como mapa de deslocamento.',
  'product.photos.f7':
    'Seleções completas: retângulo/elipse, laços livre/poligonal/magnético, varinha mágica, pincel de seleção, seleção de sujeito e objeto no dispositivo, por cor, luz, canal ou camada, pincel de afinar, guardar e exportar.',
  'product.photos.f8':
    'Máscaras não destrutivas: pincel, gradientes multiponto, luminosidade, cor, canal, banda de frequência, forma da camada e máscaras compostas — movíveis, rodáveis e afináveis.',
  'product.photos.f9':
    'Ajustes de luz e cor: exposição, níveis, curvas, HSL por cor, recolorir, misturador de canais, cor seletiva, mapa de gradiente, tonalização dividida, ponto cinzento, correção de lente, mapa de normais, predefinições e LUT 3D (importação e exportação .cube, .3dl, .csp, .look).',
  'product.photos.f10':
    'Filtros em direto: desfocagens gaussiana, mediana, bilateral, pontual e profundidade de campo, nitidez, detalhe e ruído, pó e riscos, remoção espectral de padrões, iluminação, relevo, meio-tom, distorção, Voronoi, deslocamento e equações próprias.',
  'product.photos.f11':
    'Retoque completo: preenchimento sensível ao conteúdo no dispositivo, remoção de imperfeições, remendo, clonar e corrigir (com escala, rotação, inversão ou origem noutra fotografia), esfuminho, clarear/escurecer tonal, olhos vermelhos, camadas de retoque e separação de frequências.',
  'product.photos.f12':
    'Liquefazer em malha: empurrar, inchar, encolher, redemoinho, turbulência, clonar, reconstruir e congelar áreas com força e perfil de pincel configuráveis.',
  'product.photos.f13':
    'Camadas de pintura com 32 pincéis incluídos, pincel de píxel, pincel misturador de luz ou pigmentos, substituição de cor, balde de preenchimento, borrachas de fundo e de cor, pincel de histórico, simetria, estabilizador e duas cores.',
  'product.photos.f14':
    'Editor e categorias de pincéis personalizados: crie pincéis de raiz, de uma imagem ou de uma seleção, importe/exporte pacotes .abr e desenhe com pressão, borracha e duplo toque com Apple Pencil, S Pen e canetas digitais.',
  'product.photos.f15':
    'Redimensionamento de imagem (7 algoritmos incluindo xBR e EPX para pixel art, com PPP) e de tela; recorte por medida, proporção, seleção ou fora do enquadramento com guias, revelar recortado e endireitar por linha.',
  'product.photos.f16':
    'Camadas de geometria não destrutivas: malha de deformação Bézier, perspetiva de um e dois planos, pinos de ancoragem e projeção em direto para editar de frente superfícies inclinadas ou fotografias 360°.',
  'product.photos.f17':
    '25 formas vetoriais paramétricas com medidas editáveis, códigos QR vivos, preenchimentos e traços sólidos ou em gradiente, tracejados, extremidades, pontas de seta, perfis de pressão e blocos de texto.',
  'product.photos.f18':
    'Ferramenta Caneta e edição de nós Bézier (agudos, suaves e automáticos), além de formas compostas não destrutivas e operações booleanas (adicionar, subtrair, intersetar, excluir, dividir e fundir).',
  'product.photos.f19':
    'Réguas (com escala real), guias, colunas, margens, grelhas clássicas e isométricas, ajuste magnético universal, medição de distância/ângulo/área, informação do ponteiro, amostras de cor e medidores em direto (histograma, forma de onda, parada, vetorscópio, densidade espectral).',
  'product.photos.f20':
    'Zoom, deslocação e rotação suaves com lupa, navegador, vistas guardadas, segunda vista, grelha de píxeis e cortina antes/depois, além de árvore de histórico ramificada (opcionalmente guardada com a fotografia) e instantâneos.',
  'product.rooms.f1':
    'Canais públicos e privados em categorias, mensagens diretas, grupos e conversas entre organizações através de @utilizador global.',
  'product.rooms.f2':
    'Mensagens cifradas ponto a ponto nos dispositivos via Matrix, desbloqueadas automaticamente com o Sytue ID, com recuperação automática de chaves e leitura sem ligação durante a reconexão.',
  'product.rooms.f3':
    'Fios, reações, citações, menções, mensagens afixadas e guardadas, respostas guardadas, rascunhos, lembretes, seleção múltipla e anular eliminação.',
  'product.rooms.f4':
    'Formatação com barra «Aa» e atalhos: negrito, itálico, código, citações, listas, ligações para #canais e URL.',
  'product.rooms.f5':
    'Anexos, imagens com visualizador de zoom, GIF e emojis personalizados; partilhe ficheiros do Drive ou guarde anexos cifrados diretamente no Drive.',
  'product.rooms.f6':
    'Mensagens de voz, envio agendado, prioridade, confirmação de leitura, «visto por» e mensagens longas recolhíveis.',
  'product.rooms.f7': 'Comandos com barra e cartões: sondagens e tarefas atribuíveis.',
  'product.rooms.f8':
    'Videochamadas dentro do canal: câmara, ecrã, mão levantada, chat, gravação, premir para falar, aviso de microfone silenciado, atalhos e duração.',
  'product.rooms.f9':
    'Reuniões agendadas, ligações de convite e ligações externas (incluindo ligações do Google Meet).',
  'product.rooms.f10': 'Bots, webhooks e integrações com outras ferramentas.',
  'product.rooms.f11':
    'Fichas de pessoa (estado, email, hora local, mensagem, chamada), presença, estado personalizado, notificações por canal, pré-visualizações ocultas e som por dispositivo.',
  'product.rooms.f12':
    'Filtro de canais por ler, vista dedicada de Menções e salto direto para qualquer data.',
  'product.rooms.f13': 'Pesquisa no histórico e a partir de toda a suite.',
  'product.rooms.f14': 'Tempo real por WebSocket, com reconexão rápida sem perder mensagens.',
  'product.rooms.f15':
    'Seletor rápido de canais com Ctrl+G, marcar tudo como lido e atalhos de teclado com «?».',
  'product.rooms.f16':
    'Aplicações nativas completas para computador e telemóvel com notificações do sistema.',
  'product.cast.tagline':
    'Os seus vídeos e os seus diretos, a pedido e em tempo real, sem sair da Europa.',
  'product.cast.standard':
    'Reprodução HLS no navegador; ingestão RTMP a partir de qualquer programa de emissão',
  'product.cast.p1': 'Carregue um vídeo, escolha as qualidades e converta para 8 formatos.',
  'product.cast.p2':
    'Emita em direto a partir de software de transmissão, browser ou aplicação — ou grave e corte sem emitir.',
  'product.cast.p3':
    'Quatro níveis de visibilidade: público, não listado, organização ou pessoas específicas.',
  'product.cast.p4':
    'Capítulos, legendas, notas com marca de tempo, chat em direto e comentários moderados.',
  'product.cast.f1':
    'Carregue vídeos até 8 GiB com fila e progresso, escolhendo as qualidades de transcodificação e a estimativa de espaço mantendo sempre o original.',
  'product.cast.f2':
    'Transfira o original ou converta vídeos para MP4, WebM, MOV, MKV, GIF, MP3, M4A ou Opus.',
  'product.cast.f3':
    'Reprodução adaptativa que memoriza qualidade, volume e velocidade (0,5× a 2×), imagem em imagem, modo cinema, temporizador de suspensão e legendas próprias.',
  'product.cast.f4':
    'Capítulos na barra, marcas de tempo clicáveis, avanço fotograma a fotograma, repetição de segmento, guardar ou copiar um fotograma e partilhar a partir de um momento.',
  'product.cast.f5':
    'Emissão em direto a partir de software de transmissão via RTMP, com chave pessoal renovável a qualquer momento.',
  'product.cast.f6':
    'Emita em direto a partir do browser ou da aplicação com seletor de câmara/microfone e medidor de nível, ou grave sem emitir e corte antes de publicar.',
  'product.cast.f7':
    'Partilha de ecrã em browsers, computadores e Android compatíveis; as gravações de diretos tornam-se automaticamente vídeos a pedido.',
  'product.cast.f8': 'Página inicial pública e canal indexável por organização.',
  'product.cast.f9':
    'Ligações não listadas, vídeos exclusivos da organização ou acesso para pessoas específicas por @utilizador.',
  'product.cast.f10':
    'Chat em direto e comentários em fio com marca de tempo (pesquisáveis e ordenáveis), moderados por quem publica e pela administração da organização.',
  'product.cast.f11':
    'Biblioteca pessoal: continuar a ver, lista «Ver mais tarde», notas privadas com marca de tempo, editor de capítulos e gestão de vídeos em lote.',
  'product.cast.f12':
    'Leitor incorporável personalizável e oEmbed para vídeos públicos e não listados.',
  'product.cast.f13': 'O armazenamento conta na sua quota do Sytue Drive; tudo na União Europeia.',
  'product.cast.f14':
    '«Carregar para o Cast» a partir do Sytue Drive: uma cópia do vídeo vai para o Cast e o ficheiro permanece no Drive.',
  'product.pages.tagline':
    'O site da sua empresa e a respetiva loja, desenhados num editor visual e publicados sem sair da Europa.',
  'product.pages.standard':
    'HTML e CSS estáticos e acessíveis, sem cookies de terceiros; exportação para Astro',
  'product.pages.p1':
    'Um editor visual com molduras que se adaptam sozinhas ao computador, ao tablet e ao telemóvel.',
  'product.pages.p2':
    'Mais de 140 modelos por setor, com textos reais e fotografias de domínio público.',
  'product.pages.p3': 'Uma loja com catálogo, carrinho e cobrança na conta da sua empresa.',
  'product.pages.p4':
    'O seu próprio domínio com certificado automático, ou um endereço em sites.sytue.eu.',
  'product.pages.f1':
    'Editor visual por molduras com disposição automática, componentes reutilizáveis e secções prontas.',
  'product.pages.f2':
    'Três pontos de quebra (computador, tablet e telemóvel), cada um com os seus próprios ajustes.',
  'product.pages.f3': 'Análise de visitas sem cookies, dentro do painel do site.',
  'product.pages.f4':
    'Sites em vários idiomas, com endereços por idioma, hreflang e tradução assistida pelo Sytue AI.',
  'product.pages.f5':
    'Imagens do seu computador, do Sytue Drive ou do Sytue Photos, com texto alternativo pedido ao inseri-las.',
  'product.pages.f6':
    'Loja com variantes, stock, IVA por produto e pagamento com Mollie, Adyen, Redsys ou Stripe.',
  'product.pages.f7':
    'Encomendas com fatura simplificada emitida pelo Sytue ERP e livre resolução a partir do próprio site.',
  'product.pages.f8':
    'Formulários com consentimento, caixa de mensagens e avisos às pessoas da sua organização.',
  'product.pages.f9':
    'Versões com nome, pré-visualização atrás de uma ligação secreta e regresso a qualquer publicação anterior.',
  'product.pages.f10':
    'Exportação do código para Astro, React, Next.js e aplicações nativas, e do catálogo para Shopify, WooCommerce e outras plataformas.',
  'product.pages.f11':
    'Incorpore tabelas dinâmicas só de leitura diretamente do Sytue Dashboards usando tokens de ligação revogáveis.',
  'product.bases.tagline':
    'Dados externos, tabelas ligadas e relatórios interativos, com permissões e registo completo de alterações.',
  'product.bases.standard':
    'Conectores SQL, CSV e JSON abertos; esquema e relações garantidos pela própria base de dados',
  'product.bases.p1':
    'Relatórios interativos em tela 16:9: gráficos, cartões, tabelas, matrizes, segmentações e filtragem cruzada.',
  'product.bases.p2':
    'Alimente tabelas a partir de PostgreSQL, MySQL, MariaDB, SQL Server ou API REST, com atualização manual ou agendada.',
  'product.bases.p3':
    'Clientes, encomendas ou stocks em tabelas ligadas com campos calculados, vistas, formulários e scripts de utilizador.',
  'product.bases.p4':
    'Permissões por função, registo completo de alterações e exportação aberta — os seus dados ficam na UE.',
  'product.bases.f1':
    'Tabelas com campos tipados (texto, número, data, caixa de verificação, escolha única/múltipla, anexo, avaliação) e campos calculados por fórmula.',
  'product.bases.f2':
    'Relações entre tabelas: ligue uma encomenda ao seu cliente e a base de dados não deixa quebrar a ligação.',
  'product.bases.f3':
    'Relatórios interativos multipágina com editor gráfico 16:9: gráficos de colunas, barras, linhas, área, circular, anel e dispersão, cartões KPI, tabelas, matrizes, segmentações e texto.',
  'product.bases.f4':
    'Agregações no servidor sobre toda a tabela com filtragem cruzada: clique numa barra ou fatia para filtrar o resto do relatório.',
  'product.bases.f5':
    'Fontes de dados externas: alimente tabelas só de leitura a partir de PostgreSQL, MySQL, MariaDB, SQL Server ou API REST, com pré-visualização e atualização manual ou agendada.',
  'product.bases.f6':
    'Vistas guardadas em grelha, quadro, galeria e gráfico, com ordenação multicoluna, filtros relativos de data, grupos recolhíveis, cores de linha e totais por coluna.',
  'product.bases.f7':
    'Formulários públicos com campos obrigatórios para recolher registos e scripts isolados de utilizador para automatizar tarefas nas tabelas.',
  'product.bases.f8':
    'Grelha editável com teclado, ações em lote em várias linhas, copiar/preencher intervalos de células, anular e refazer e comentários por registo com respostas.',
  'product.bases.f9':
    'Ligações só de leitura com tokens revogáveis para consultar tabelas e vistas diretamente do Sytue Calcus e Sytue Webs.',
  'product.bases.f10':
    'Permissões por base e por tabela: proprietário, editor, comentador e leitor.',
  'product.bases.f11':
    'Modelos de base, duplicação de tabelas, importação ou adição CSV com correspondência de colunas e exportação para CSV ou JSON.',
  'product.bases.f12':
    'Registo de auditoria de cada alteração: quem, que registo e campo, antes e depois.',
  'product.cloud.f12': 'Consumo, custos e faturação europeia na mesma consola.',
  'product.cloud.f11': 'Pessoas, tokens de API e registo de auditoria exportável.',
  'product.cloud.f10': 'Análise web que respeita a privacidade, sem cookies.',
  'product.cloud.f9': 'Tarefas agendadas e modelos de projeto.',
  'product.cloud.f8': 'Terminal dentro do contentor; reiniciar ou pausar o serviço.',
  'product.cloud.f7': 'Registos em direto, métricas e monitorização com alertas.',
  'product.cloud.f6': 'Variáveis de ambiente e segredos por ambiente.',
  'product.cloud.f5': 'Domínios próprios com TLS automático; redirecionamentos e cabeçalhos.',
  'product.cloud.f4': 'Armazenamento S3 e funções geridas.',
  'product.cloud.f3': 'Bases de dados Postgres com API REST automática e editor SQL.',
  'product.cloud.f2':
    'Uma pré-visualização para cada PR e reversão para qualquer implementação com um clique.',
  'product.cloud.f1':
    'Projetos a partir do seu repositório (GitHub, GitLab ou o seu próprio Git) com implementação a cada push.',
  'product.console.f1': 'Painel com o estado da organização e o que merece atenção hoje.',
  'product.console.f2':
    'Contas: entrada, suspensão, reposição de palavra-passe e MFA, sessões, aliases e caixa de correio.',
  'product.console.f3': 'Grupos estáticos e grupos dinâmicos por regras; funções com permissões.',
  'product.console.f4': 'Acesso privilegiado (PIM): ativação temporária com aprovação.',
  'product.console.f5':
    'SSO com fornecedores SAML ou OIDC, com teste de ligação; aprovisionamento SCIM.',
  'product.console.f6': 'Regras de acesso condicional e inventário de dispositivos de confiança.',
  'product.console.f7':
    'Integrações: clientes OIDC, SAML e ligações a terceiros; substituição de produtos.',
  'product.console.f8': 'Trazer conteúdo: migração a partir de outros fornecedores.',
  'product.console.f9':
    'Editor de documentos, canais do Rooms, regras do Rooms entre organizações e políticas de pedidos de assinatura externos.',
  'product.console.f10':
    'Governação: retenções legais, etiquetas de confidencialidade, registos RGPD e DSR, moderação de conteúdo e política de palavras-passe.',
  'product.console.f11': 'Gestão de acessos por módulo do Sytue ERP em toda a sua organização.',
  'product.console.f12':
    'Registo de auditoria com exportação CSV e reencaminhamento para o seu SIEM; registos de serviço.',
  'product.console.f13':
    'Domínio e marca próprios: logótipo da organização, cor de destaque e domínio de correio.',
  'product.console.f14':
    'Revisão de acesso efetivo, fluxos de saída e ferramentas de contas em lote.',
  'product.id.f1':
    'Início de sessão único (OpenID Connect e OAuth 2.0 com PKCE) para a suite e as suas aplicações.',
  'product.id.f2':
    'Iniciar sessão desbloqueia o cofre cifrado pós-quântico no Drive, Mail, Photos, Notepads e Rooms — a sua chave nunca sai do dispositivo em texto simples.',
  'product.id.f3': 'Chaves de acesso (WebAuthn) e MFA por TOTP com códigos de recuperação.',
  'product.id.f4':
    'Inicie sessão com email, @utilizador global ou telemóvel verificado e altere o endereço pessoal mantendo o anterior reservado como alias.',
  'product.id.f5': 'Palavras-passe de aplicação para IMAP e clientes que não falam OIDC.',
  'product.id.f6': 'Sessões e dispositivos: revogue um ou todos os restantes.',
  'product.id.f7': 'Federação SAML com o seu IdP e o Sytue como IdP SAML para outras aplicações.',
  'product.id.f8': 'Aprovisionamento SCIM a partir do seu diretório.',
  'product.id.f9': 'Convites, verificação de email e SMS e recuperação de palavra-passe.',
  'product.id.f10': 'Perfil para iPhone e Mac (.mobileconfig) num toque.',
  'product.id.f11': 'Políticas de palavra-passe e regras de acesso definidas pela organização.',
  'product.id.f12':
    'Exportação autónoma de dados RGPD, eliminação de conta com 30 dias para anular, registo dinâmico de clientes (DCR) e descoberta padrão.',
  'product.erp.f1':
    'Vinte e quatro módulos e trinta e seis modelos num único serviço e numa única base de dados.',
  'product.erp.f2':
    'O catálogo de modelos são dados: cada módulo declara os seus campos, os seus estados e as colunas da sua lista.',
  'product.erp.f3':
    'Um módulo novo é um ficheiro JSON — sem DDL, sem migração e sem bloqueio de tabelas.',
  'product.erp.f4':
    'Uma única API para todos os trinta e seis modelos e uma interface com vistas guardadas, quadros Kanban, vista de calendário e colunas personalizadas.',
  'product.erp.f5':
    'Contabilidade em partidas dobradas com montantes em cêntimos inteiros; nem um número em vírgula flutuante.',
  'product.erp.f6':
    'É a base de dados que verifica o equilíbrio ao confirmar a transação, não o código da aplicação.',
  'product.erp.f7':
    'Os lançamentos encerrados são imutáveis: não podem ser editados, apagados nem receber novas linhas, com fecho de período contabilístico.',
  'product.erp.f8':
    'Um documento, um lançamento: uma nova tentativa ou dois separadores abertos não podem duplicar receitas.',
  'product.erp.f9':
    'Faturação espanhola e europeia: encadeamento inviolável VERI*FACTU, faturas eletrónicas Facturae e UBL, notas de crédito, geração PDF e envio por email.',
  'product.erp.f10':
    'Contas a receber, a pagar e relatórios: antiguidade de saldos, avisos de pagamento em lote, previsão de tesouraria, importação bancária Norma 43, razão geral, balancete, demonstração de resultados e balanço.',
  'product.erp.f11':
    'Ponto de venda (POS) integrado: catálogo, cesto, leitor de códigos de barras, pagamento em numerário e cartão, vendas em espera e fecho de caixa com contagem.',
  'product.erp.f12':
    'Permissões por módulo e ação, fluxos de aprovação, conectores externos (Odoo, Holded, Stripe, Salesforce, Business Central), Sytue Dashboards e Sytue AI opcional com confirmação.',
  'product.erp.f13':
    'Os rótulos partilhados são distribuídos nos 26 idiomas, e um campo por traduzir impede o arranque do serviço.',
  'product.erp.f14':
    'Listagens apoiadas em índice: a primeira página de vinte mil linhas é servida em menos de um milissegundo.',

  // --- Descargas ----------------------------------------------------------
  'meta.downloads.title': 'Transferências — Sytue One para computador e telemóvel',
  'meta.downloads.description':
    'Aplicações nativas do Sytue One para macOS, Windows, Linux, iOS e Android. A suite completa no seu dispositivo, com as integrações de cada sistema.',
  'downloads.overline': 'Aplicações',
  'downloads.h1': 'O Sytue One no seu dispositivo',
  'downloads.intro':
    'Aplicações verdadeiras para computador e telemóvel: instalam-se, funcionam 100% sem ligação nem conta (ligar ao Sytue é opcional, com carregamento guiado de dados locais), notificam através do sistema e abrem ficheiros diretamente do seu equipamento.',
  'downloads.desktop.title': 'Computador',
  'downloads.desktop.body':
    'Aplicações nativas desenhadas diretamente na placa gráfica — sem browser incorporado, arranque rápido, atualizações automáticas assinadas, widgets interativos do sistema e utilização completa sem ligação.',
  'downloads.apps.title': 'Só o que precisa',
  'downloads.apps.body':
    'O Sytue One cobre o dia de trabalho inteiro. Se só precisar da unidade, o Sytue Drive instala-se em separado.',
  'downloads.includes': 'Inclui:',
  'downloads.mobile.title': 'Telemóvel',
  'downloads.mobile.body':
    'Aplicações nativas para iOS e Android com modo sem ligação, widgets interativos no ecrã inicial, notificações do sistema, suporte para Apple Pencil e S Pen e esquemas adaptáveis para tablets e dobráveis.',
  'downloads.selfhost.title': 'A sua organização tem domínio próprio?',
  'downloads.selfhost.body':
    'As aplicações nativas ligam-se a sytue.eu. Se a sua organização tiver uma instalação própria, entre com o navegador no domínio dela: a suite funciona da mesma forma na web.',
  'downloads.yourSystem': 'O seu sistema',
  'downloads.signInToGet': 'Inicie sessão para transferir',
  'downloads.direct': 'Transferir {format}',
  'downloads.checksums': 'Verificar somas SHA-256',
  'downloads.store': 'Ver na {format}',
  'downloads.soon': 'Em breve na {format}',
  'downloads.browser.text':
    'Prefere o browser? A suite completa funciona igual na web, sem instalar nada:',
  'downloads.browser.link': 'abrir o Sytue One',
  'platform.macos.req': 'macOS 11 ou posterior · Apple Silicon e Intel',
  'platform.windows.req': 'Windows 10 ou posterior · 64 bits',
  'platform.ubuntu.req': 'Ubuntu 22.04+ / Debian 12+ · 64 bits (.deb)',
  'platform.linux.req': 'OpenGL 2.1 · 64 bits',
  'platform.ios.req': 'iOS 14 ou posterior',
  'platform.android.req': 'Android 6.0 ou posterior',

  // --- Pie ----------------------------------------------------------------
  'footer.tagline':
    'Cada aplicação da suite é um serviço próprio, construído sobre protocolos abertos e publicados.',
  'footer.products': 'Produtos',
  'footer.resources': 'Recursos',
  'footer.legal': 'Legal',
  'footer.suite': 'A suite',
  'footer.downloads': 'Transferir as aplicações',
  'footer.sales': 'Falar com a equipa comercial',
  'footer.privacy': 'Privacidade e RGPD',
  'footer.accessibility': 'Acessibilidade',
  'footer.openSource': 'Código aberto',
  'footer.legalNotice': 'Aviso legal',
  'footer.terms': 'Termos',
  'footer.copyright':
    '© {year} Sytue · Dados alojados na UE (Scaleway fr-par / nl-ams · zona própria em Madrid).',
  'footer.privacyNotice':
    'Não vendemos os seus dados nem os partilhamos com terceiros. Não os usamos para criar perfis, para publicidade nem para treinar ou melhorar os nossos serviços ou os de terceiros. São cifrados em trânsito e em repouso, e só saem da nossa infraestrutura europeia quando é estritamente necessário para faturar, para enviar notificações com a aplicação fechada (o serviço de push só vê o seu dispositivo e a hora, nunca o conteúdo) e nas integrações que ativar, em que o terceiro pedirá a sua autorização para os dados que vai usar.',

  // --- 404 ----------------------------------------------------------------
  'meta.notFound.title': 'Página não encontrada — Sytue One',
  'notFound.overline': 'Erro 404',
  'notFound.title': 'Não encontrámos esta página',
  'notFound.body': 'A ligação pode ter mudado. Volte ao início ou explore a suite.',
  'notFound.home': 'Voltar ao início',

  // --- Legal: privacidad ---------------------------------------------------
  'meta.legal.title': 'Aviso legal — Sytue One',
  'meta.legal.description':
    'Dados de identificação do titular de www.sytue.eu e do serviço Sytue One: Sytue Projects, S.L.',
  'aviso.title': 'Aviso legal',
  'aviso.intro':
    'Em cumprimento do artigo 10.º da Lei espanhola 34/2002, de 11 de julho, relativa aos serviços da sociedade da informação e ao comércio eletrónico (LSSI), apresentam-se os dados de identificação do titular deste sítio web e do serviço Sytue One.',
  'aviso.review.body':
    'Os dados registais deste aviso foram verificados no Registo Comercial. O resto do texto está em revisão jurídica e a sua redação pode mudar sem que mude o que descreve.',
  'aviso.owner.title': 'Titular',
  'aviso.owner.name': 'Denominação social',
  'aviso.owner.form': 'Forma jurídica',
  'aviso.owner.formValue':
    'Sociedade unipessoal por quotas (sociedad limitada unipersonal) de direito espanhol',
  'aviso.owner.nif': 'Número de identificação fiscal (NIF)',
  'aviso.owner.address': 'Sede social',
  'aviso.owner.registry': 'Registo',
  'aviso.owner.registryValue':
    'Registo Comercial de Madrid (Registro Mercantil de Madrid), secção 8, folha M-887153, inscrição 1',
  'aviso.owner.email': 'Email',
  'aviso.owner.web': 'Sítio web',
  'aviso.scope.title': 'Objeto',
  'aviso.scope.body':
    'Este sítio web apresenta a suite Sytue One e dá acesso às suas aplicações. A utilização do serviço rege-se pelos Termos de Serviço, e o tratamento de dados pessoais pela Política de Privacidade, ambos com ligação no rodapé de cada página.',
  'aviso.ip.title': 'Propriedade intelectual e industrial',
  'aviso.ip.body':
    'Os conteúdos deste sítio (textos, design, código e as marcas e logótipos Sytue e Sytue One) pertencem à Sytue Projects, S.L. ou são utilizados sob licença. Os nomes de produtos de terceiros apresentados como referência de compatibilidade são marcas dos respetivos titulares.',
  'aviso.liability.title': 'Responsabilidade',
  'aviso.liability.body':
    'A Sytue Projects, S.L. esforça-se por manter este sítio disponível e atualizado, sem garantir a ausência de interrupções ou erros. Não é responsável pelo conteúdo de sítios de terceiros para os quais existam ligações.',
  'aviso.law.title': 'Lei aplicável',
  'aviso.law.body':
    'Este aviso rege-se pela lei espanhola. Em relações de consumo, mantêm-se os direitos e o foro conferidos pela lei do país de residência na União Europeia.',
  'aviso.updated': 'Última atualização: setembro de 2026.',
  'meta.accessibility.title': 'Declaração de acessibilidade — Sytue One',
  'meta.accessibility.description':
    'Quão acessíveis são a suite Sytue One e este sítio web, o que medimos, o que ainda falta e como nos pode avisar.',
  'a11y.title': 'Declaração de acessibilidade',
  'a11y.intro':
    'A Sytue quer que qualquer pessoa possa utilizar o Sytue One e este sítio web, qualquer que seja a tecnologia de apoio que utilize. Esta declaração abrange www.sytue.eu e as aplicações web da suite.',
  'a11y.standard.title': 'A norma que seguimos',
  'a11y.standard.body':
    'Concebemos e desenvolvemos de acordo com as WCAG 2.1 nível AA, o nível referido pela norma europeia EN 301 549 e pelo Ato Europeu da Acessibilidade (Diretiva (UE) 2019/882).',
  'a11y.status.title': 'Estado de conformidade',
  'a11y.status.body':
    'Parcialmente conforme: a maior parte da suite cumpre a norma e as partes indicadas abaixo ainda não a cumprem totalmente. Ainda não foi encomendada uma auditoria independente.',
  'a11y.measures.title': 'O que fazemos para lá chegar',
  'a11y.measures.design':
    'Um único sistema de design para toda a suite: cores de texto com contraste verificado, indicador de foco visível em cada controlo e utilização de menus, caixas de diálogo e listas por teclado.',
  'a11y.measures.ci':
    'Auditorias de acessibilidade automáticas (Lighthouse) correm na pipeline de integração em cada alteração do sítio web público.',
  'a11y.measures.system':
    'A interface respeita as definições do seu sistema: tema escuro ou claro, movimento reduzido e tamanho do texto, sem tamanhos fixos em píxeis nos campos de formulário.',
  'a11y.measures.text':
    'Cada imagem, ícone e estado vazio tem alternativa em texto, e cada página declara o seu idioma para que os leitores de ecrã a pronunciem corretamente.',
  'a11y.limits.title': 'Limitações conhecidas',
  'a11y.limits.body':
    'A grelha das folhas de cálculo, a tela dos diapositivos e a anotação de PDF são editores complexos que ainda precisam de trabalho para serem totalmente utilizáveis com teclado e leitor de ecrã. Os documentos e ficheiros carregados na plataforma são mostrados tal como estão e não os adaptamos.',
  'a11y.feedback.title': 'Diga-nos o que não funciona',
  'a11y.feedback.body':
    'Se algo na suite ou neste sítio web for difícil ou impossível de utilizar, escreva-nos e vamos analisar e responder:',
  'a11y.enforcement.title': 'Se a resposta não for suficiente',
  'a11y.enforcement.body':
    'Se a nossa resposta a uma barreira comunicada não for suficiente, pode dirigir-se à autoridade responsável pela acessibilidade no seu país ao abrigo do Ato Europeu da Acessibilidade.',
  'a11y.updated':
    'Esta declaração foi redigida em setembro de 2026 e é revista quando a suite muda de forma significativa.',
  'meta.openSource.title': 'Código aberto — Sytue One',
  'meta.openSource.description':
    'A Sytue constrói quase tudo de raiz, mas não reinventa o que já funciona bem. Os projetos de código aberto em que a suite se apoia.',
  'oss.title': 'Código aberto',
  'oss.intro':
    'A Sytue constrói quase tudo de raiz: o correio, os editores, o calendário. Mas não reinventa o que já funciona bem. Estes são os projetos de código aberto em que se apoiam algumas partes da suite.',
  'oss.livekit.body':
    'O áudio e vídeo em tempo real das chamadas do Sytue Rooms corre sobre o LiveKit.',
  'oss.postgres.body':
    'Cada serviço da suite guarda os seus dados em PostgreSQL, uma base de dados por organização.',
  'meta.privacy.title': 'Privacidade e RGPD — Sytue One',
  'meta.privacy.description':
    'Como o Sytue One trata dados pessoais: responsável pelo tratamento, dados, fundamentos jurídicos, conservação, subcontratantes, segurança, transferências internacionais e os seus direitos ao abrigo do RGPD.',
  'legal.overline': 'Legal',
  'legal.updated': 'Última atualização: julho de 2026.',
  'legal.review.title': 'Em revisão jurídica.',
  'privacy.title': 'Privacidade e RGPD',
  'privacy.review.body':
    'Esta política descreve exatamente como tratamos os dados hoje. Os prazos concretos de conservação serão completados na versão final, revista pela nossa equipa jurídica.',
  'privacy.controller.title': 'Responsável pelo tratamento',
  'privacy.controller.body':
    'A Sytue Projects, S.L. (NIF espanhol B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Espanha; inscrita no Registo Comercial de Madrid, secção 8, folha M-887153), enquanto fornecedora da suite Sytue One, é a responsável pelo tratamento dos dados das contas e organizações do serviço. Contacto para proteção de dados:',
  'privacy.data.title': 'Que dados tratamos',
  'privacy.data.account.label': 'Dados da conta:',
  'privacy.data.account.body':
    'nome, endereço de email e organização, geridos pelo Sytue ID (SSO + MFA).',
  'privacy.data.content.label': 'Conteúdo da sua organização:',
  'privacy.data.content.body':
    'correio, ficheiros, documentos, calendário e mensagens que a sua organização aloja na suite. Esse conteúdo pertence à sua organização.',
  'privacy.data.technical.label': 'Dados técnicos de funcionamento:',
  'privacy.data.technical.body':
    'registos de acesso e dados de ligação necessários para a segurança, a prevenção de abusos e o funcionamento do serviço.',
  'privacy.data.note':
    'Não vendemos dados nem os usamos para publicidade. A infraestrutura e o armazenamento geridos pela Sytue encontram-se na União Europeia (Scaleway, regiões fr-par e nl-ams, e uma zona local em Madrid), com encriptação em trânsito (TLS 1.3) e em repouso. As ligações a serviços externos enviam os dados que autorizas para o respetivo fornecedor, de acordo com a sua localização e condições.',
  'privacy.basis.title': 'Fundamento jurídico',
  'privacy.basis.body':
    'O tratamento baseia-se nos fundamentos jurídicos do artigo 6.º do RGPD: execução do contrato de serviço com a sua organização, o nosso interesse legítimo na segurança e na prevenção de abusos, o cumprimento de obrigações legais e, quando expressamente solicitado, o seu consentimento. O detalhe fundamento a fundamento, tratamento a tratamento, fará parte do texto final.',
  'privacy.retention.title': 'Conservação',
  'privacy.retention.body':
    'Conservamos os dados da conta e o conteúdo enquanto a sua organização mantiver o serviço ativo. Ao encerrar uma conta ou organização, os dados são apagados ou anonimizados num prazo razoável, exceto o que tenhamos de conservar por lei (a faturação, por exemplo). Os registos técnicos de funcionamento são purgados periodicamente. Os prazos concretos por categoria são fixados na versão final. As denúncias de conteúdo são conservadas enquanto estão abertas e apagadas doze meses depois de resolvidas.',
  'privacy.processors.title': 'Subcontratantes e subcontratantes ulteriores',
  'privacy.processors.body':
    'O nosso fornecedor de infraestrutura é a Scaleway (regiões fr-par e nl-ams), que atua como subcontratante e opera exclusivamente na União Europeia; além disso, operamos uma zona própria em Madrid (Espanha) em instalações próprias. Para os pagamentos das subscrições recorremos à Mollie B.V. (Países Baixos), que trata apenas os dados necessários para o pagamento. Não recorremos a subcontratantes ulteriores fora do EEE. A lista de subcontratantes ulteriores será publicada e mantida atualizada, com aviso prévio de qualquer inclusão.',
  'privacy.security.title': 'Segurança',
  'privacy.security.body':
    'Aplicamos medidas técnicas e organizativas de acordo com o RGPD: cifra em trânsito (TLS 1.3) e em repouso, isolamento entre organizações (multi-tenant com segurança ao nível da linha), autenticação forte (MFA/WebAuthn), registo de acessos e privilégio mínimo. Nenhum sistema é infalível: se uma violação afetar os seus dados, enviaremos uma notificação nos prazos previstos pelo Regulamento.',
  'privacy.cookies.title': 'Cookies',
  'privacy.cookies.body':
    'Usamos apenas cookies técnicos necessários ao início de sessão único e à segurança da sessão. Não usamos cookies publicitários nem de rastreio de terceiros, pelo que não há barreira de consentimento para rastreio.',
  'privacy.transfers.title': 'Transferências internacionais',
  'privacy.transfers.body':
    'O tratamento e o alojamento geridos pela Sytue ocorrem em regiões da União Europeia. As ligações externas ativadas pelo utilizador enviam os dados autorizados para o respetivo fornecedor; a sua localização depende do fornecedor e da sua configuração. As notificações enviadas com a aplicação ou o browser fechados também podem usar serviços externos. O serviço de push do dispositivo (Google, Mozilla ou Apple, conforme o seu browser ou telemóvel) vê um identificador anónimo do seu dispositivo e a hora de cada notificação — nunca o conteúdo, que viaja cifrado ponto a ponto e, no iOS, é enviado vazio. Pode desativar as notificações, e então nem isso sai.',
  'privacy.rights.title': 'Os seus direitos',
  'privacy.rights.body1':
    'O RGPD reconhece-lhe os direitos de acesso, retificação, apagamento, oposição, limitação do tratamento e portabilidade. Pode exercê-los escrevendo para',
  'privacy.rights.body2':
    '; respondemos nos prazos previstos pelo Regulamento. Tem também o direito de apresentar reclamação junto',
  'privacy.rights.authority': 'da sua autoridade de controlo',
  'privacy.dpo.title': 'Encarregado da proteção de dados (DPO)',
  'privacy.dpo.body':
    'Para qualquer questão sobre proteção de dados, ou para contactar a equipa de proteção de dados (DPO):',
  'privacy.minors.title': 'Menores',
  'privacy.minors.body':
    'O Sytue One é um serviço para organizações e utilização profissional; não se destina a menores e não recolhemos conscientemente dados de menores.',
  'privacy.changes.title': 'Alterações a esta política',
  'privacy.changes.body':
    'Se atualizarmos esta política, mudaremos a data de «última atualização» e, quando as alterações forem relevantes, avisaremos pelos canais do serviço antes de entrarem em vigor.',

  // --- Legal: términos -----------------------------------------------------
  'meta.terms.title': 'Termos de serviço — Sytue One',
  'meta.terms.description':
    'Termos de serviço do Sytue One: fornecedor, âmbito, contas e organizações, utilização aceitável, disponibilidade, os seus dados, propriedade intelectual e lei aplicável.',
  'terms.title': 'Termos de serviço',
  'terms.review.body':
    'Estes termos descrevem o serviço e a sua utilização exatamente como funciona hoje. As cláusulas contratuais concretas (nível de serviço, responsabilidade e foro) serão completadas na versão final, revista pela nossa equipa jurídica.',
  'terms.provider.title': 'Quem presta o serviço',
  'terms.provider.body':
    'O Sytue One é prestado pela Sytue Projects, S.L. (NIF espanhol B88729900; Calle Atenas, 10, 28822 Coslada, Madrid, Espanha; inscrita no Registo Comercial de Madrid, secção 8, folha M-887153) a partir de infraestrutura localizada exclusivamente na União Europeia (Scaleway, regiões fr-par e nl-ams, e uma zona própria em Madrid), e rege-se pelo direito da UE.',
  'terms.scope.title': 'Âmbito do serviço',
  'terms.scope.body':
    'O Sytue One é uma suite de produtividade para organizações: identidade (Sytue ID), correio, ficheiros, documentos, calendário, contactos e mensagens com videochamadas. O serviço é contratado por organização.',
  'terms.accounts.title': 'Contas e organizações',
  'terms.accounts.body':
    'Cada organização gere as suas contas, grupos e permissões através do Sytue ID (SSO + MFA). A administração da organização é responsável por adicionar e remover contas e pela utilização do serviço através delas.',
  'terms.use.title': 'Utilização aceitável',
  'terms.use.body':
    'Compromete-se a utilizar o serviço de forma lícita e a não o usar para atividades ilícitas, spam, distribuição de malware, violação de direitos de terceiros ou qualquer utilização que comprometa a segurança ou a disponibilidade do serviço para outras organizações.',
  'terms.availability.title': 'Disponibilidade e suporte',
  'terms.availability.body1':
    'Trabalhamos para oferecer elevada disponibilidade e fazemos manutenção e melhorias de forma contínua. Os compromissos concretos de nível de serviço (SLA), quando aplicáveis ao seu plano, constam do contrato de serviço. O suporte é prestado através de',
  'terms.data.title': 'Os seus dados',
  'terms.data.body1':
    'O conteúdo que a sua organização aloja na suite pertence à sua organização. A suite assenta em normas abertas (OIDC, JMAP, CalDAV, CardDAV, WebDAV), pelo que os seus dados continuam portáteis e pode levá-los consigo. O tratamento de dados pessoais é descrito na página',
  'terms.ip.title': 'Propriedade intelectual',
  'terms.ip.body':
    'O software Sytue One é obra original da Sytue e está protegido pelos direitos de propriedade intelectual correspondentes. Mantém a titularidade do conteúdo que a sua organização aloja na suite; só o tratamos para prestar o serviço.',
  'terms.liability.title': 'Responsabilidade',
  'terms.liability.body':
    'Esforçamo-nos ao máximo por um serviço fiável e seguro. As garantias e limitações de responsabilidade aplicáveis constam do contrato de serviço; nada nestes termos exclui responsabilidades que a lei não permita excluir.',
  'terms.contact.title': 'Contratação e contacto',
  'terms.contact.body1':
    'Para condições de contratação, preços por organização ou qualquer questão sobre o serviço, escreva para',
  'terms.changes.title': 'Alterações',
  'terms.changes.body':
    'Podemos atualizar estes termos para refletir alterações no serviço ou na legislação. Quando as alterações forem relevantes, avisaremos pelos canais do serviço antes de entrarem em vigor, atualizando a data de «última atualização».',
  'terms.law.title': 'Lei aplicável',
  'terms.law.body':
    'O serviço rege-se pelo direito da União Europeia e pela lei do país do fornecedor. O foro concreto para a resolução de litígios é fixado no texto final. Independentemente disso, mantém o direito de apresentar reclamação junto da autoridade de controlo em matéria de proteção de dados.',

  // --- Datos estructurados (JSON-LD) --------------------------------------
  'seo.org.description':
    'Sytue One: a suite de produtividade europeia e soberana. Identidade, correio, ficheiros, documentos, calendário, chat, videochamadas e PaaS, 100% na UE.',
  'seo.org.slogan': 'A sua produtividade, soberana e europeia.',
  'seo.website.alternateName': 'Sytue One — Office europeu',
  'seo.office.appName': 'Sytue One — Office europeu',
  'seo.software.description':
    'Suite de produtividade europeia e soberana: correio (JMAP), ficheiros (WebDAV), documentos colaborativos, calendário (CalDAV), contactos (CardDAV), chat, videochamadas e PaaS. SSO com o Sytue ID.',
  'seo.software.keywords':
    'office europeu, suite de escritório europeia, processador de texto, folhas de cálculo, apresentações, editor PDF, RGPD, ODF, OOXML, DOCX, XLSX, PPTX',
  'seo.software.f1': 'Início de sessão único (SSO) + MFA/WebAuthn',
  'seo.software.f2': 'Correio, ficheiros, documentos, calendário, contactos, chat e videochamadas',
  'seo.software.f3': 'Plataforma de implementação e dados geridos',
  'seo.software.f4': 'Dados 100% na UE (Scaleway)',
  'seo.offer.description': 'Período de teste gratuito, sem cartão.',
  'seo.downloads.description':
    'Aplicações nativas da suite Sytue One para computador (macOS, Windows, Linux) e telemóvel (iOS, Android).',

  // --- Precios: cuenta personal ---
  'home.pricing.personal.title': 'Grátis',
  'home.pricing.personal.freeStorage': '5 GB, para uma pessoa',
  'home.pricing.personal.freeBody':
    'Correio, ficheiros, fotografias, documentos, calendário, contactos, notas e salas. Sem cartão e sem limite de tempo.',
  'home.pricing.personal.note':
    'A sua organização é o seu email: sem administração de organização, ERP nem Dashboards, e tudo o resto, incluindo o Sytue Admin para as suas integrações e migrações.',
  'home.pricing.personal.cta': 'Criar uma conta gratuita',
  'grid.orgOnly': 'Só organizações',
  'grid.enDesarrollo': 'Em desenvolvimento',
  'home.pricing.pro.title': 'Pro',
  'home.pricing.pro.storage': '200 GB por utilizador',
  'home.pricing.paidBody':
    'Para organizações, e também para uma só pessoa. A suite completa, com o Sytue ERP, o Sytue Dashboards e o Sytue Admin para gerir a sua organização.',
  'home.pricing.thirdParty':
    'Todos os planos permitem ligar o seu próprio armazenamento: Google Drive, Microsoft OneDrive, um bucket S3 (Scaleway, OVH, Hetzner, Wasabi, MinIO), um servidor WebDAV como o Nextcloud ou o Internxt, ou o seu NAS nas suas instalações —sem portas abertas, através de um túnel da Sytue—. As cópias de segurança e a recuperação dos dados guardados em armazenamento ligado são da responsabilidade do cliente, e a Sytue® fica exonerada de qualquer responsabilidade pela perda de dados em armazenamento ligado ao Sytue®.',
  'home.pricing.soon': 'Em breve',
  'home.pricing.enterprise.title': 'Enterprise',
  'home.pricing.enterprise.storage': '1 TB por utilizador',
  'home.pricing.enterprise.support': 'Com Suporte Premium.',
  'home.pricing.education': 'Instituições de ensino: 50% de desconto no Pro.',

  // --- Ofimática europea (portada, fichas y página pilar `/office`) -------
  'home.office.overline': 'Office europeu',
  'home.office.title': 'O office europeu, escrito de raiz',
  'home.office.body':
    'Docus, Calcus, Diapos e CertiPDF funcionam com motor próprio da Sytue — sem motores de terceiros — com suporte nativo para DOCX, XLSX, PPTX, ODF e PDF, no navegador e em aplicações nativas de computador.',
  'home.office.cta': 'Descobrir o office europeu da Sytue',
  'productPage.officeSuite.title': 'Parte do office europeu da Sytue',
  'productPage.officeSuite.body':
    'Documentos, folhas de cálculo, apresentações e PDF partilham o mesmo motor europeu, o armazenamento no Drive e a edição conjunta em tempo real.',
  'productPage.officeSuite.link': 'Ver todo o office europeu',
  'meta.office.title': 'Office europeu — Sytue One: suite de escritório 100 % UE',
  'meta.office.description':
    'O Sytue One é o office europeu 100 % na UE: documentos, folhas de cálculo, apresentações, PDF, correio e Drive. Compatível com Word, Excel, PowerPoint e ODF.',
  'office.overline': 'Office europeu',
  'office.h1': 'O office europeu desenvolvido de raiz na UE',
  'office.intro':
    'Documentos, folhas de cálculo, apresentações e PDF num só office europeu soberano, integrado com correio, ficheiros na nuvem, calendário e videochamadas. Abra e guarde ficheiros Word, Excel, PowerPoint e OpenDocument no navegador ou nas aplicações nativas de computador e telemóvel.',
  'office.note':
    'Plano pessoal gratuito (5 GB, sem cartão). Motor próprio. Infraestrutura 100 % na UE.',
  'office.apps.title': 'Quatro editores de escritório e toda a suite ligada',
  'office.apps.subtitle':
    'Cada editor é escrito de raiz pela Sytue e guarda automaticamente no Drive europeu, com histórico de versões e edição em tempo real.',
  'office.apps.docs.summary':
    'Processador de texto com estilos, tabelas, referências, correspondência em série, registo de alterações e exportação para DOCX, ODT e PDF.',
  'office.apps.sheets.summary':
    'Folhas de cálculo com fórmulas, tabelas dinâmicas, gráficos, Solver, macros e compatibilidade total com XLSX, ODS e PDF.',
  'office.apps.slides.summary':
    'Apresentações com temas da organização, SmartArt, vista do apresentador e exportação para PPTX, ODP e PDF.',
  'office.apps.pdf.summary':
    'Visualizador e editor PDF nativo: anotações, formulários, assinaturas, ocultação definitiva e organização de páginas.',
  'office.connected.title': 'O resto do escritório, integrado de origem',
  'office.compat.title': 'Formatos abertos e compatibilidade real de escritório',
  'office.compat.subtitle':
    'Trabalhe sem atritos com ficheiros Microsoft Office e OpenDocument sem abdicar da soberania europeia nem dos padrões abertos.',
  'office.compat.colApp': 'Aplicação',
  'office.compat.colRole': 'Função de escritório',
  'office.compat.colFormats': 'Formatos e padrões compatíveis',
  'office.compat.docsRole': 'Documentos de texto',
  'office.compat.docsFormats': 'DOCX (Word), ODT (OpenDocument), PDF, HTML, Markdown',
  'office.compat.sheetsRole': 'Folhas de cálculo',
  'office.compat.sheetsFormats': 'XLSX (Excel), ODS (OpenDocument), CSV, PDF',
  'office.compat.slidesRole': 'Apresentações',
  'office.compat.slidesFormats': 'PPTX (PowerPoint), ODP (OpenDocument), PDF',
  'office.compat.pdfRole': 'Documentos PDF',
  'office.compat.pdfFormats': 'PDF (ISO 32000), formulários, anotações, assinaturas, ocultação',
  'office.compat.suiteRole': 'Correio, ficheiros, calendário e contactos',
  'office.compat.suiteFormats':
    'JMAP, IMAP/SMTP, WebDAV, CalDAV, CardDAV, OIDC — migração a partir de Microsoft 365 e Google Workspace',
  'office.pillars.title': 'Porquê escolher o Sytue como office europeu',
  'office.pillars.engine.title': 'Motor de escritório europeu próprio',
  'office.pillars.engine.body':
    'Docus, Calcus, Diapos e CertiPDF são software original escrito de raiz na UE pela Sytue Projects, S.L., e não uma camada nem uma bifurcação de motores de terceiros.',
  'office.pillars.eu.title': 'Alojado 100 % na União Europeia',
  'office.pillars.eu.body':
    'Todos os dados permanecem nas regiões europeias da Scaleway (Paris e Amesterdão) e na nossa zona on-premise em Madrid, em conformidade com o RGPD, sem subcontratantes fora do EEE nem perfis publicitários.',
  'office.pillars.native.title': 'Web e verdadeiras aplicações nativas',
  'office.pillars.native.body':
    'Trabalhe em qualquer navegador ou instale as aplicações nativas para Windows, macOS, Ubuntu e Linux e móveis para iOS e Android: arranque rápido sem navegador incorporado.',
  'office.pillars.migration.title': 'Migração assistida e armazenamento próprio',
  'office.pillars.migration.body':
    'Importe correio, ficheiros, calendários e contactos do Microsoft 365 ou Google Workspace, ou ligue Google Drive, Microsoft OneDrive, Nextcloud, um bucket S3 ou um NAS local.',
  'office.faq.title': 'Perguntas frequentes sobre o office europeu da Sytue',
  'office.faq.q1': 'O que inclui o office europeu do Sytue One?',
  'office.faq.a1':
    'O Sytue One reúne quatro editores escritos de raiz — Sytue Docus (documentos), Sytue Calcus (folhas de cálculo), Sytue Diapos (apresentações) e Sytue CertiPDF (PDF) — juntamente com Sytue Mail, Sytue Drive, Sytue Calendar, Sytue Contacts, Sytue Notepads, Sytue Rooms (chat e videochamadas) e Sytue ID com uma única sessão.',
  'office.faq.q2': 'É compatível com Microsoft Office (Word, Excel, PowerPoint) e OpenDocument?',
  'office.faq.a2':
    'Sim. Docus, Calcus e Diapos abrem, editam e exportam tanto formatos Microsoft Office (DOCX, XLSX, PPTX) como padrões OpenDocument (ODT, ODS, ODP) e PDF. O CertiPDF trabalha nativamente com a norma PDF ISO 32000.',
  'office.faq.q3': 'Este office europeu é gratuito ou quanto custa?',
  'office.faq.a3':
    'Existe um plano gratuito permanente para uma pessoa com 5 GB de armazenamento, sem cartão e sem limite de tempo. Para organizações, o plano Pro custa 5 € por utilizador e mês (200 GB, 50 % de desconto para instituições educativas) e o Enterprise 25 € por utilizador e mês (1 TB), sem IVA.',
  'office.faq.q4': 'Em que se distingue o motor da Sytue de outras suites europeias?',
  'office.faq.a4':
    'A Sytue não reembala nem bifurca motores de terceiros. Cada editor — Docus, Calcus, Diapos e CertiPDF — e cada serviço da suite é software europeu original baseado em protocolos e formatos abertos.',
  'office.faq.q5': 'Onde ficam guardados os documentos e como cumpre o RGPD?',
  'office.faq.a5':
    'Toda a infraestrutura gerida opera exclusivamente na União Europeia: regiões Scaleway em Paris (fr-par) e Amesterdão (nl-ams) mais uma zona on-premise em Madrid (Espanha). Os dados são cifrados em trânsito (TLS 1.3) e em repouso, nunca vendidos e nunca usados para publicidade ou treino de IA.',
  'office.faq.q6':
    'Funciona no navegador e como aplicação de computador em Windows, macOS e Linux?',
  'office.faq.a6':
    'Sim. Toda a suite funciona em qualquer navegador moderno com edição em tempo real e disponibiliza também instaladores nativos para Windows, macOS, Ubuntu/Debian e Linux, bem como aplicações para iOS e Android.',
  'office.faq.q7': 'Como pode uma organização migrar do Microsoft 365 ou Google Workspace?',
  'office.faq.a7':
    'O Sytue Admin inclui ferramentas de migração para trazer correio, ficheiros, calendários e contactos do Microsoft 365 ou Google Workspace, e todos os planos permitem ligar Google Drive, Microsoft OneDrive, Nextcloud/WebDAV, S3 ou um NAS local.',
};
