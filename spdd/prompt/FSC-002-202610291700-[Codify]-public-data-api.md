# Dados públicos: arquivos, CDN, cache, erros, pacote offline e carga

## Requirements

O Fiscal lê tudo que não é a apuração (perfis, votações, pauta, dinheiro, lugares, Hoje, destaques, indicadores e a Memória) de arquivos JSON estáticos, preparados pela carga das fontes oficiais na VPS e servidos pela CDN `dados.fiscal.byescaleira.com` (Cloudflare Pages). O valor para quem usa é abrir qualquer tela rápido, mesmo em pico de acesso, ver a cópia guardada com aviso quando a rede some e nunca receber uma release quebrada. O escopo é o contrato dos arquivos (`v1` no preparo da VPS e `v2` agrupado na CDN, a única leitura do app desde a `FSC-020`), o `PublicDataClient`, o cache HTTP, a classificação dos erros e o que a tela mostra para cada um (`PublicDataPhase`, `PublicDataContent`, `OfflineNoticeBar`), o pacote offline com a tarefa em segundo plano, e no servidor a cadência da carga, a montagem e validação da release `v2` e a publicação no Pages. Ficam de fora a apuração ao vivo (`races.json` só entra como arquivo do pacote offline), o conteúdo e o cálculo de cada família de arquivo (perfis, peso, destaques, checagens, indicadores e Memória têm canvas próprios), a ligação entre fontes e os slugs, a Lente, a tela de Ajustes › Dados offline e o deploy das imagens na VPS.

Definição de pronto:

- **Given** a CDN com o layout `v2` **When** o app pede `cityRepresentatives(code: "1200708")` e `votes(slug: "lula", year: 2026)` **Then** lê o membro `place` de `v2/places/city/1200708.json` e o membro `files › votes-2026.json` de `v2/people/lula.json`, baixa `people/lula.json` uma única vez, nenhum pedido vai a outro endereço, e `proposals(slug: "lula", year: 2026)` sem membro dá `PublicDataError.notFound` (`PublicDataLayoutTests.readsTheGroupedFilesWhenTheReleaseIsLive`).
- **Given** o app novo **When** pede `today()` **Then** lê só `v2/today.json` em `FiscalDataURL`, sem pedir `v2/release.json` antes; com `v2/today.json` respondendo 503 e sem cópia, falha com `PublicDataError.unavailable` sem chamar outro endereço; com cópia no cache ou no pacote offline, devolve a cópia (`PublicDataLayoutTests.readsOnlyFromTheCDNWithoutAskingForTheRelease`, `PublicDataLayoutTests.aDownCDNFailsWithoutCallingAnyOtherAddress`; `FSC-020`, cenários 27 e 28). A leitura do `v1` e dos arquivos quentes na VPS saiu com a `FSC-020`.
- **Given** `today.json` já recebido com `ETag: "v1"` **When** o app pede de novo e o servidor responde 304 **Then** o pedido leva `If-None-Match: "v1"` e o valor devolvido é igual ao primeiro (`PublicDataClientTests.revalidatesWithTheETagAndKeepsTheCachedCopy`).
- **Given** o arquivo responde 404 ou 410 **When** a tela carrega **Then** o estado é `PublicDataPhase.failed(.notFound)` e a tela mostra "Não foi possível carregar os dados", "Este dado ainda não foi publicado." e "Tentar novamente" (`PublicDataClientTests.tellsMissingFilesFromRejectionsAndOutages`; texto: roteiro manual `-FiscalDataScenario empty` abrindo um perfil).
- **Given** o arquivo responde 403 **When** o app pede `money()` **Then** o erro é `PublicDataError.rejected(403)` e a tela mostra "Não foi possível falar com o servidor de dados públicos. Tente de novo daqui a pouco." (`PublicDataClientTests.tellsMissingFilesFromRejectionsAndOutages`; texto: roteiro manual em `docs/validation.md`, estados de erro).
- **Given** resposta 429 ou 503 sem cópia guardada, ou a CDN fora do ar sem cópia **When** o app pede `money()` ou `today()` **Then** o erro é `PublicDataError.unavailable`, com o mesmo texto do caso anterior (`PublicDataClientTests.tellsMissingFilesFromRejectionsAndOutages`, `PublicDataLayoutTests.aDownCDNFailsWithoutCallingAnyOtherAddress`; texto: roteiro manual `-FiscalDataScenario unavailable`).
- **Given** o corpo 200 "not json" **When** o app pede `today()` **Then** o erro é `PublicDataError.invalidData` e a tela mostra "Os dados públicos chegaram num formato que o Fiscal não consegue ler." (`PublicDataClientTests.tellsMissingFilesFromRejectionsAndOutages`; texto: roteiro manual com `FiscalDataURL` apontando para um arquivo inválido).
- **Given** sem rede (`notConnectedToInternet`) e o arquivo fora do cache e do pacote offline **When** o app pede `money()` ou `profile(slug: "ninguem")` **Then** o erro é `PublicDataError.offline` e a tela mostra "Disponível com conexão" e "Isso não está salvo para uso offline. Conecte-se à internet para ver." (`OfflinePackTests.readsThePackWhenThereIsNoConnection`; texto: roteiro manual `-FiscalDataScenario offline`).
- **Given** sem rede e `today.json` no pacote offline atualizado em `1_793_000_000` (26/10, 04:33 em Brasília), ou `votes/recent.json` no cache HTTP **When** o app pede o arquivo **Then** devolve a cópia guardada, `OfflineNotice.state` vira `.offline` com a data mais antiga mostrada até a rede voltar, e a barra no topo diz "Sem conexão · dados de 26/10, 04:33" (`OfflinePackTests.readsThePackWhenThereIsNoConnection`, `OfflinePackTests.showsTheOldestSavedDateUntilTheConnectionReturns`, `PublicDataClientTests.fallsBackToTheCachedCopyWhenOffline`; barra: roteiro manual "Modo avião e reabrir" em `docs/validation.md`).
- **Given** a release `r1`, `followed: ["seguida"]` e `placeCode: "sp"` com deputada, senadora e governador em `places/sp.json` **When** o pacote offline atualiza **Then** guarda 5 arquivos e 3 pessoas, pedidas na ordem `seguida`, `governador`, `senadora` (deputados ficam fora), com `updatedAt` igual ao relógio; uma segunda atualização com a mesma release pede só `/v2/release.json` (`OfflinePackTests.downloadsTheMinimumSetForThePersonAndTheirRegion`, `OfflinePackTests.skipsTheNetworkWhenTheReleaseDidNotChange`).
- **Given** o pacote da release `r1` guardado **When** a atualização roda sem rede, ou a release vira `r2` e `people/seguida.json` cai com `networkConnectionLost` **Then** `refresh` lança `PublicDataError.offline`, o resumo do pacote fica igual, `people/seguida.json` continua legível e o manifesto segue em `r1` (`OfflinePackTests.keepsThePackWhenTheConnectionDrops`).
- **Given** uma release de preparo sem `today.json`, com `meta.json` contando 9 pessoas contra 5 no índice, acima de `SITE_MAX_FILES` ou com mais de 20% menos pessoas que a anterior **When** o `fiscal-ingest` monta o site **Then** a montagem falha com `ErrValidation`, o link `ready` continua na release anterior e a pasta recusada é apagada (`TestStageRejectsBrokenReleasesAndKeepsTheReadyOne` em `server/internal/site/site_test.go`).
- **Given** uma release `live` montada logo depois do deploy de uma `full` **When** o `fiscal-pages` roda **Then** não publica ("data waits for the interval") até passar 1 h de `PAGES_DATA_INTERVAL`, uma release `full` e um rollback publicam na hora, e com o teto mensal atingido o deploy falha com `ErrBudget` mesmo com `-force` (`TestLiveDataWaitsForTheIntervalButFullAndRollbackDoNot`, `TestMonthlyBudgetSpreadsRoutineDeploys` em `server/internal/pages/pages_test.go`).
- **Given** a cota da Câmara com a mesma pessoa e o mesmo `ideDocumento` em três linhas (98,77, -2.113,91 e 1.992,63) e duas linhas sem documento **When** a carga grava e depois restaura do banco **Then** todas as linhas continuam lá, com a mesma soma da fonte, cada uma com id próprio (`camara-100`, `camara-100-2`, `camara-1-0-1`), e reler as mesmas linhas não muda nada no banco (`TestEveryExpenseRowOfTheSourceSurvivesTheStore`, `TestReadingTheSameExpensesAgainChangesNothingInTheStore`).
- **Given** o arquivo da cota com `vlrDocumento` positivo e `vlrLiquido` negativo, como a Câmara passou a publicar **When** a carga lê a linha **Then** o valor fica positivo, o bilhete cancelado (documento negativo) continua diminuindo o total e a soma é a mesma nas duas convenções (`TestTheDocumentDecidesTheSignOfAnExpense`, `TestTheChamberTotalIsTheSameInBothSignConventions`).
- **Given** uma casa com 100 linhas ou mais e soma do ano abaixo de zero **When** a carga termina de ler a cota **Then** a casa não é carregada e a última leitura boa continua (`TestAHouseWithNegativeSpendingIsNotLoaded`).
- **Given** o ano corrente sem algum dos arquivos anuais da Câmara (404) e nunca lido **When** a carga roda **Then** os anos anteriores carregam, o ano novo fica de fora com aviso e nunca vira zero; outro erro, ano passado ou ano já lido continuam falhando (`TestAYearTheChamberHasNotOpenedIsLeftOutInsteadOfBecomingZero`, `TestOnlyANotFoundOfTheCurrentYearIsLeftOut`, `TestAYearAlreadyReadIsNotDroppedWhenItsFileDisappears`).
- **Given** o ano novo de fora e uma votação dele já publicada **When** a carga da Câmara termina **Then** a votação e os votos continuam no banco e no site (`TestAVoteOfAYearLeftOutStaysInTheStoreAndOnTheSite`).
- **Given** as duas casas com anos diferentes abertos ou uma casa vinda do banco **When** o resumo de dinheiro é publicado **Then** ele usa o último ano que as duas têm, com o `year` certo e os dois totais preenchidos (`TestTheAllowanceOfTheLastOpenYearIsPublishedWithItsOwnYear`, `TestAHouseReadFromTheStoreKeepsTheYearOfItsAllowance`, `TestTheAllowanceYearIsTheLastOneBothHousesHave`).
- **Given** duas linhas de uma fonte com a mesma chave e conteúdos diferentes **When** o trabalho grava **Then** o log traz `ALERT store`, a contagem `repeated` é 1 e o trabalho termina com `ErrDivergence`, publicando o que leu da fonte (`TestTheStoreCountsARepeatedKeyWithOtherContentOnly`, `TestRepeatedStoreKeysEndTheJobAsADivergence`).
- **Given** a `memoria` com divergência **When** ela termina **Then** a reconstrução fica numa cópia separada do preparo (`public/check`, com links físicos), o preparo e o `ready` continuam como estavam (também sem passada incremental), `consistency.json` guarda os caminhos em `held`, um trabalho derivado seguinte não publica nada da cópia, e só `-site publish-held` leva para o preparo os caminhos que não mudaram de novo desde a conferência, monta a release inteira, zera o `held` e apaga a cópia; sem divergência, os caminhos mudados entram no preparo e a release da reconstrução vira o `ready` (`TestADivergentCheckLeavesTheStagingAndTheSiteUntilPublishedByHand`, `TestADivergenceWithoutAnIncrementalPassKeepsTheReadySite`, `TestMovingTheCheckKeepsAPathThatChangedAgain`, `TestVerifyFindsNoDivergenceBetweenIncrementalAndFullRebuild`).
- **Given** o `fiscal-ingest -sync` com uma divergência, ou com uma divergência e outro trabalho falhando na mesma execução **When** ele sai **Then** o código é 3, ou 4 nos dois casos juntos, e o `fiscal-load-alert.sh` avisa a divergência na hora, uma vez, conta a falha só no código 4 e tenta de novo na execução seguinte se o ntfy não responder (`TestSyncExitKeepsAFailureNextToADivergence`, `TestLoadAlertNotifiesAtOnceAboutADivergenceWithoutCountingAFailure`, `TestLoadAlertCountsTheFailureThatCameWithADivergence`, `TestLoadAlertRetriesADivergenceWhenNtfyIsDown`).
- **Given** a mesma pessoa como prefeita e vereadora na mesma cidade **When** as cidades são gravadas e restauradas do banco **Then** os dois cargos voltam (`TestAPersonWithTwoOfficesInACityKeepsBothInTheStore`); e, na primeira leitura com os ids novos da cota, as chaves antigas fecham e o banco fica com a soma da fonte (`TestReadingWithTheNewExpenseIDsClosesTheOldKeys`).

## Entities

```mermaid
classDiagram
  class PublicDataService {
    <<interface>>
    meta() PublicMeta
    people() PersonCard[]
    profile(slug) Profile
    vote(id) VoteDetail
    today() TodayDigest
  }
  class PublicDataClient {
    URL dataURL
    URLSession session
    OfflinePackStore offline
    OfflineNotice notice
  }
  class PublicDataError {
    <<enumeration>>
    notFound
    rejected(Int)
    offline
    unavailable
    invalidData
  }
  class PublicDataPath {
    <<enumeration>>
    meta
    people
    profile(slug)
    vote(id)
  }
  class PublicDataLayoutFamily {
    String directory
    Int count
    bucket(key) String
  }
  class PublicDataResolver {
    Bool isPack
    value(path) Value
  }
  class PersonCard {
    String slug
    String name
    Office office
    String uf
    String party
  }
  class OfflinePackRequest {
    String[] followed
    String placeCode
  }
  class OfflinePackStore {
    <<actor>>
    URL directory
  }
  class OfflinePackManifest {
    String release
    Date updatedAt
    String[] people
    String[] missing
  }
  class OfflinePackEntry {
    String etag
    Int size
    Int stored
  }
  class OfflinePackSummary {
    Int storedBytes
    Int originalBytes
    Int files
    Int people
    Date updatedAt
  }
  class OfflinePackUpdater
  class OfflinePackCoordinator {
    <<actor>>
    Date lastAttempt
  }
  class OfflineNotice {
    State state
  }
  class PublicDataPhase {
    <<enumeration>>
    idle
    loading
    loaded
    failed(PublicDataError)
  }
  class PublicDataRequests {
    Int latest
  }
  class SiteRelease {
    String release
    String kind
    String layout
    Int files
    Int logical
    Int people
  }
  class SiteRules {
    String[] required
    Int minPeople
    Float maxDrop
    Bool allowDrop
    Int maxFiles
  }
  class PagesState {
    String release
    String racesHash
    String dataAt
    Map days
    Map months
  }
  class IngestJob {
    String name
    JobKind kind
    Schedule schedule
    ProbeKind probe
    Duration maxAge
    Bool overlay
  }
  PublicDataClient ..|> PublicDataService
  PublicDataClient --> PublicDataResolver
  PublicDataClient --> OfflinePackStore
  PublicDataClient --> OfflineNotice
  PublicDataClient ..> PublicDataError
  PublicDataClient ..> PublicDataPath
  PublicDataResolver ..> PublicDataLayoutFamily
  PublicDataService ..> PersonCard
  OfflinePackStore --> OfflinePackManifest
  OfflinePackManifest "1" --> "*" OfflinePackEntry
  OfflinePackManifest ..> OfflinePackSummary
  OfflinePackUpdater --> OfflinePackStore
  OfflinePackCoordinator --> OfflinePackUpdater
  OfflinePackCoordinator ..> OfflinePackRequest
  PublicDataPhase ..> PublicDataError
  PublicDataRequests ..> PublicDataPhase
  SiteRules ..> SiteRelease
  PagesState ..> SiteRelease
```

- `PublicDataService` é o protocolo do contrato em `FiscalKit/Sources/FiscalDomain/PublicData/PublicDataService.swift`, com valor padrão `nil` para os arquivos opcionais (custo do mandato, dinheiro por lugar, ações, destaques, peso, indicadores, contexto, fatos e Memória).
- `PublicDataClient` mora em `FiscalKit/Sources/FiscalData/PublicData/PublicDataClient.swift` e é a única implementação de rede; o `ShowcasePublicData` (só em Debug, `FiscalKit/Sources/FiscalData/PublicData/Showcase/`) implementa o mesmo protocolo para os cenários `normal`, `empty`, `offline`, `longNames` e `unavailable`.
- `PublicDataError` e `PublicDataPath` moram no mesmo arquivo do protocolo; `HistoryPath` (caminhos da Memória) mora em `FiscalKit/Sources/FiscalDomain/PublicData/History.swift`.
- `PublicDataLayoutFamily` é o `PublicDataLayout.Family` de `FiscalKit/Sources/FiscalData/PublicData/PublicDataLayout.swift` (`index/city-people` com 256 baldes e `votes/by-id` com 512), junto de `PublicDataMember` e `PublicDataRecent`; `PublicDataRoute` e `PublicDataOrigin` saíram com a `FSC-020`.
- `PublicDataResolver` mora em `FiscalKit/Sources/FiscalData/PublicData/PublicDataResolver.swift` e transforma um caminho `v1` no arquivo e nas chaves do `v2`.
- `PersonCard` (`FiscalKit/Sources/FiscalDomain/PublicData/PersonCard.swift`) representa os DTOs do contrato; os demais (`Profile`, `VoteSummary`, `VoteDetail`, `MoneyOverview`, `TodayDigest`, `Agenda`, `Indicator`, `ElectionHistory`…) moram na mesma pasta e são descritos pelos canvas das telas que os usam.
- `OfflinePackRequest`, `OfflinePackSummary`, `OfflinePackService` e `OfflineNotice` moram em `FiscalKit/Sources/FiscalDomain/PublicData/OfflinePack.swift`; `OfflinePackStore`, `OfflinePackManifest` e `OfflinePackEntry` em `FiscalKit/Sources/FiscalData/PublicData/Offline/OfflinePackStore.swift`; `OfflinePackUpdater` e `OfflinePackCoordinator` em `FiscalKit/Sources/FiscalData/PublicData/Offline/OfflinePackUpdater.swift`.
- `PublicDataPhase` e `PublicDataRequests` moram em `FiscalKit/Sources/FeatureCore/PublicData/PublicDataPhase.swift`.
- `SiteRelease` e `SiteRules` são `site.Release` e `site.Rules` de `server/internal/site/site.go` (`site.Origin` saiu com a `FSC-020`); `PagesState` é `pages.State` de `server/internal/pages/pages.go`, gravado em `DATA_DIR/pages-state.json`; `IngestJob` é `ingest.Job` de `server/internal/ingest/cadence.go`.
- Nenhum schema SwiftData é criado ou alterado: o pacote offline só lê os seguidos pelo repositório do schema atual (`FiscalSchemaV3`) e guarda os arquivos fora do SwiftData e do CloudKit. O app não usa mais o `release.json` para escolher a rota; só o pacote offline lê `release` para saber se a release mudou. O `origin` saiu do arquivo com a `FSC-020`.

## Approach

1. **Estratégia da solução:** a carga (`fiscal-ingest`) roda por cadência num timer de 5 min, lê só as fontes devidas e que mudaram, guarda tudo num SQLite com histórico e grava no preparo (`PUBLIC_DIR/v1`) só os arquivos cujo hash mudou. Um stager transforma o `v1` no site `v2` agrupado, valida a release inteira e troca o link `ready` de forma atômica; o `fiscal-pages` publica a release pronta no Pages com `wrangler pages deploy`, dentro de um orçamento diário e mensal. No app, o `PublicDataClient` lê só `FiscalDataURL`, na pasta fixa `v2`, sem consultar `v2/release.json` e sem reserva na VPS (`FSC-020`), revalida com `ETag` num `URLCache` próprio e, sem rede, serve a cópia do cache HTTP ou do pacote offline com o aviso `OfflineNotice`. As telas tratam carregando, erro com "Tentar novamente" e vazio pelo `PublicDataContent`, com a fase decidida por `PublicDataPhase.settle`.
2. **Decisões:**
   - Arquivos prontos, nada calculado por acesso; o app só faz `GET` e a busca roda no aparelho — a VPS de 2 vCPU não aguenta milhões de leituras com código no caminho; descartada a API dinâmica com cache em memória. ADR: `docs/adr/0002-static-first-server.md`.
   - Carga num processo próprio, separado da apuração, com falha fechada — um pico da carga não derruba a apuração em dia de eleição; descartado o modo `ingest` dentro do `liveresults-server`. ADR: `docs/adr/0005-data-ingest-process.md`.
   - SQLite (`modernc.org/sqlite`, Go puro) como fonte da verdade e histórico, com os arquivos gerados dele e fallback para a última leitura de uma fonte fora do ar — guarda "desde quando" e não derruba a publicação por uma fonte; descartados JSON soltos em `DATA_DIR` e Postgres em outro container. ADR: `docs/adr/0006-ingest-sqlite-store.md`.
   - Leitura pública só pelo Pages `fiscal-dados`, com layout `v2` agrupado (perfil com listas em `people/{slug}.json`, cidade com mandatários em `places/city/{ibge}.json`, 256 baldes de pessoas por cidade e 512 de votações, pelos 2 primeiros bytes do SHA-256 módulo o número de baldes), release validada e troca atômica — cabe nos 20.000 arquivos do plano Free a custo zero e sem tirar o DNS da Vercel; descartados R2 com manifesto, a zona na Cloudflare e o plano pago. ADR: `docs/adr/0007-pages-cdn-phased-ingest.md`.
   - Catálogo de cadência, sonda de mudança antes de baixar, reconstrução incremental por partição, manifesto de hashes, release por delta, orçamento mensal de deploys — o tique quente sem novidade caiu de 158 s para 1 s e o Pages não estoura a cota; descartados o deploy a cada 5 min e a dependência por entidade dentro do `Build`. ADR: `docs/adr/0008-smart-sync.md`.
   - O app só lê a CDN, na pasta fixa `v2`: sem `release.json` na rota, sem leitura da origem e sem reserva na VPS; uma mudança de formato publica uma pasta nova ao lado da antiga. Pedido do usuário na `FSC-020`, para a VPS só alimentar a CDN; descartada a VPS como reserva, que não aguentaria o tráfego se a CDN caísse (estimativa). ADR: `docs/adr/0028-app-reads-only-from-cdn-and-local-alerts.md`.
   - Pacote offline atualizado ao abrir (mais de 600 s desde a última tentativa) e por uma `BGAppRefreshTask` com pelo menos 4 h de intervalo — o pacote fica fresco para quem abre pouco; descartados só atualizar ao abrir, push silencioso e `BGProcessingTask`. ADR: `docs/adr/0015-background-fetch-offline-pack.md`.
   - As pessoas apoiadas na Lente ficam fora do pacote offline e de qualquer pedido em segundo plano — a CDN veria quem a pessoa apoia; decidido na revisão de segurança da mudança `align-workspace`. ADR: `docs/adr/0015-background-fetch-offline-pack.md`.
   - Os widgets leem os dados públicos direto pelo `PublicDataClient.fromBundle()`, sem retrato gravado pelo app — votações e destaques mudam durante o dia; descartado o `WidgetSnapshot` do playbook. ADR: `docs/adr/0018-widgets-read-public-data.md`.
   - Pacote comprimido em LZFSE, um arquivo por caminho, com manifesto e `ETag` por arquivo, e release igual reaproveitando o que está guardado — orçamento de 12 MiB comprimidos e nenhuma rede quando nada mudou; nenhuma alternativa registrada. ADR: não precisa.
   - `PublicDataPhase.settle` com contador de pedido e `Task.checkCancellation` — uma resposta atrasada de um pedido antigo não sobrescreve a tela; vindo da etapa A.7 da mudança `align-workspace`, sem alternativa registrada. ADR: não precisa.
   - Um `PublicDataClient` por processo em `FiscalServices` (etapa A.5 da `align-workspace`) e sessão com `URLCache` de 8 MB em memória e 128 MB em disco em `Caches/PublicData` — um cache para o app inteiro; sem alternativa registrada. ADR: não precisa.
3. **Tratamento de erros:**
   - **Cliente:** 2xx grava no cache e marca `OfflineNotice` online; 304 devolve a cópia guardada (sem cópia, `unavailable`); 404 e 410 viram `notFound`; outro 4xx, menos 429, vira `rejected(status)`; 429 e 5xx devolvem a cópia guardada quando existe e, sem ela, viram `unavailable`; resposta que não é HTTP vira `unavailable`; falha de rede com código de `offlineCodes` (`notConnectedToInternet`, `networkConnectionLost`, `dataNotAllowed`, `internationalRoamingOff`, `cannotConnectToHost`, `cannotFindHost`, `dnsLookupFailed`, `timedOut`) devolve a cópia e marca o aviso offline com o cabeçalho `Date` dela, ou vira `offline`; outra falha de rede devolve a cópia ou vira `unavailable`; `cancelled` vira `CancellationError`; JSON que não decodifica vira `invalidData`; membro ausente num arquivo agrupado vira `notFound`.
   - **Arquivos opcionais:** `notFound` vira `nil` (`optional`, `checks`, `cityRepresentatives`), e a tela trata como ausente.
   - **Rota:** saiu com a `FSC-020`; a CDN que falha cai no cache e no pacote, como em **Cliente** e **Pacote**, sem outro endereço.
   - **Pacote:** `offline` ou `unavailable` no caminho online tenta o pacote; arquivo fora do pacote devolve o erro original; achado no pacote, marca o aviso offline com `updatedAt` do pacote. A atualização do pacote lança o erro e não grava o manifesto (a release antiga continua), pula arquivos `notFound` e `invalidData` e pessoas `rejected`.
   - **Tela:** `PublicDataPhase.failure` transforma cancelamento em `idle` (ou mantém a fase anterior) e qualquer erro que não é `PublicDataError` em `unavailable`; `PublicDataContent` só mostra o erro quando não há conteúdo, com `EmptyStateView`, título, mensagem, "Tentar novamente" e a linha "Fontes oficiais"; com conteúdo, a cópia continua na tela e a barra `OfflineNoticeBar` aparece no topo pela `.offlineNotice()` do `SectionStack`.
   - **Servidor:** release inválida falha com `ErrValidation` sem mexer no `ready`; deploy que falha tenta 3 vezes e o site anterior continua no Pages; teto diário ou mensal falha com `ErrBudget`; outro deploy em andamento (`pages.lock`) faz a execução sair com "skipped"; o token do Cloudflare sai dos logs como "[redacted]".
4. **Riscos:**
   - O Direct Upload pode contar na cota de 500 builds do Pages Free → `PAGES_MAX_DEPLOYS_PER_MONTH` como teto duro (450 por padrão), espaçamento pelo resto do mês; produção usa 4.500 com `PAGES_DATA_INTERVAL=10m` e volta para 450 se o Pages recusar (`docs/server-runbook.md`, seção 6).
   - Sem reserva na VPS, a CDN fora deixa só o cache e o pacote → os cenários 28 e 29 da `FSC-020` cobrem cada caso.
   - A reconstrução incremental pode divergir da completa → a `memoria` de quarta 00:20 refaz tudo numa cópia separada do preparo (`public/check`, com links físicos, e uma release montada sem mover o `ready`), compara arquivo por arquivo, grava `DATA_DIR/consistency.json` com os caminhos em `held`, sai com código 3 e avisa no celular. Nada da cópia chega ao preparo nem ao site até alguém rodar `-site publish-held`. Um trabalho de fonte posterior que produza o mesmo conteúdo publica pelo caminho normal, porque o preparo não foi tocado.
   - Uma regra nova na ligação só chega ao snapshot no próximo trabalho de ligação, então a `memoria` antes dele diverge → depois de um deploy com regra nova, rodar um trabalho de ligação (`docs/server-runbook.md`, seção 6).
   - Duas linhas de uma fonte com a mesma chave perderiam dado no banco, e a `memoria` só vê isso depois de uma leitura da fonte → o gravador conta a chave repetida com outro conteúdo, e um trabalho de fonte ou de cidades com repetição termina em `ErrDivergence`, publicando o que leu. Só o `-sync` e o `-job` avisam: `-once` e `-phase` só registram no log. A impressão digital da fonte é gravada mesmo assim, então uma fonte com sonda volta a avisar quando mudar.
   - O site passar de 20.000 arquivos → validação em `SITE_MAX_FILES` (18.000) e recusa do `fiscal-pages` acima de 20.000.
   - Release ruim chegar ao público → validação completa antes do `ready`, trava de queda de 20%, 3 releases guardadas, `-site rollback` e `-site publish-held`.
   - A rota em memória ficar velha → validade de 600 s com `v2` ao vivo e 120 s sem.
   - Pacote velho para quem abre pouco → tarefa em segundo plano com pelo menos 4 h e atualização ao abrir.
   - O contrato publicado divergir do app → `PublishedContractTests` (`FISCAL_PUBLISHED_CONTRACT=1`) e `PublishedCompletenessTests` (`FISCAL_PUBLISHED_CONTRACT=all`) leem a CDN real.

**Known divergences:**

- `Spec × código:` o id de cada linha da cota da Câmara é `camara-<documento>` na primeira linha do documento, `camara-<documento>-<n>` nas seguintes e `camara-<deputado>-0-<n>` nas linhas sem documento, na ordem do arquivo. Se a Câmara reordenar as linhas, os ids trocam de conteúdo e o banco grava versões novas, sem perder linha. Na primeira leitura depois do deploy, as linhas sem documento e as repetidas trocam de id uma vez. O app não guarda esses ids.
- `Spec × código:` o valor da cota da Câmara é o `vlrLiquido` com o sinal do `vlrDocumento` (`signedByDocument`, em `server/internal/sources/camara/files.go`), e a coluna `vlrDocumento` é obrigatória. A trava do total negativo fica em `server/internal/ingest/spending.go` e vale para as duas casas.
- `Spec × código:` a tabela `mandates` repete a chave de deputado estadual com outro conteúdo na mesma escrita (21.630 versões em 1.236 chaves no backup de 08/11/2026). Ela não volta do banco nem vai para o site, então não passa pela guarda; fica só o registro a mais.
- `Spec × código:` a spec diz que o pacote offline leva "até 40 pessoas (seguidas, apoiadas na Lente e até 12 representantes)"; o código leva só as seguidas e os representantes, porque `OfflinePackRequest` tem apenas `followed` e `placeCode` (`FiscalKit/Sources/FiscalDomain/PublicData/OfflinePack.swift`, `OfflineDataCenter.request()` em `FiscalKit/Sources/AppShell/Offline/OfflineDataCenter.swift`), como diz o ADR 0015; o roteiro de `docs/validation.md` (linha 62) ainda diz que "os apoiados abrem do pacote".
- `Spec × código:` a spec diz que, "com falha e cópia guardada, o app mostra a cópia e marca o aviso offline"; o código só marca o `OfflineNotice` quando a falha é um código de `offlineCodes` ou quando o pacote responde; com 429, 5xx ou outra falha de rede e uma cópia no cache, `load` devolve a cópia sem a barra (`FiscalKit/Sources/FiscalData/PublicData/PublicDataClient.swift`, linhas 302 a 304 e 323).
- A divergência do `maxAge` dos arquivos quentes na VPS saiu com a `FSC-020`, junto com a leitura da origem.
- `Spec × código:` a spec diz que uma "queda de 20% ou mais no número de arquivos bloqueia a publicação"; o código bloqueia só quando a queda passa de 20% (comparação estrita), e compara também o número de pessoas, não só o de arquivos lógicos (`validate` em `server/internal/site/site.go`).
- `Spec × código:` a spec diz "3 tentativas e 30 s entre elas"; o código dobra a espera, 30 s e depois 60 s, com 20 min de limite por tentativa (`deploy` em `server/internal/pages/pages.go`).
- `Spec × código:` a spec diz que o `fiscal-pages` publica "no máximo uma vez por hora (`PAGES_DATA_INTERVAL`)"; o intervalo vale só para as releases quentes (`live`, `hot`, `destaques`, `incremental`), as outras de rotina esperam o espaçamento mensal (`Spread`), e `full`, `memoria`, rollback, `-force` e mudança na apuração saem na hora (`Cycle` em `server/internal/pages/pages.go`).
- `Spec × código:` a spec trata o orçamento de 12 MiB como limite do pacote; o código confere o total comprimido antes de cada pessoa e para de acrescentar pessoas quando passa dele, sem contar os arquivos-base e da região como trava, então a última pessoa pode deixar o pacote acima de 12 MiB (`OfflinePackUpdater.refresh` em `FiscalKit/Sources/FiscalData/PublicData/Offline/OfflinePackUpdater.swift`).
- `Spec × código:` a spec diz que, ao abrir, o pacote atualiza "se a última vez tem mais de 600 s"; a última tentativa fica só na memória do `OfflinePackCoordinator`, então todo processo novo atualiza na primeira abertura (`refreshIfDue` em `FiscalKit/Sources/FiscalData/PublicData/Offline/OfflinePackUpdater.swift`).
- `Sem teste:` os textos de cada `PublicDataError` na tela ("Não foi possível carregar os dados", "Disponível com conexão", "Tentar novamente" e as mensagens) e a barra "Sem conexão · dados de …" não têm teste automatizado; só o erro e o estado `OfflineNotice` são testados (`FiscalKit/Sources/FeatureCore/PublicData/PublicDataContent.swift`, `FiscalKit/Sources/FeatureCore/PublicData/OfflineNoticeBar.swift`).
- `Sem teste:` o agendamento da `BGAppRefreshTask` `com.byescaleira.fiscal.offline-refresh` com 4 h e a atualização ao abrir em `MainScreen` não têm teste; só a trava da atualização obrigatória (`UpdateBlockTests.theBackgroundRefreshWaitsForTheUpdate`) e o intervalo do coordenador (`OfflinePackTests.refreshesOnOpenOnlyAfterTheInterval`) são testados (`FiscalKit/Sources/AppShell/Offline/OfflineDataCenter.swift`).
- `Sem teste:` a parada do pacote no orçamento de 12 MiB não tem teste (`OfflinePackUpdater.refresh`).

## Structure

- **`server/` (Go, módulo `liveresults`):** `cmd/ingest` (`fiscal-ingest`: configuração, `-sync`, `-job`, `-site rollback`, `-site publish-held`), `cmd/pages` (`fiscal-pages`), `internal/ingest` (cadência, sonda, partições quente, derivada, sobreposição e ligação, verificação semanal), `internal/publicdata` (montagem dos arquivos do contrato e `HotPaths`), `internal/publish` (escrita atômica com `.gz` e manifesto de hashes), `internal/site` (stager `v2`, validação, delta, rollback), `internal/pages` (deploy no Pages e orçamento), `internal/datastore` (SQLite) e `internal/sources/*` (uma fonte por pacote, só lê e converte). Nenhuma leitura pública passa pelo Go.
- **`FiscalDomain`:** protocolo, DTOs, caminhos, erros, formatação (`PublicFormat`) e os tipos do pacote offline; não importa nenhum outro target.
- **`FiscalData`:** cliente, layout, resolvedor, pacote offline e o `ShowcasePublicData` de Debug; importa só o `FiscalDomain`.
- **`FeatureCore`:** `PublicDataPhase`, `PublicDataRequests`, `PublicDataContent` e `OfflineNoticeBar`, usados pelos models e telas de cada feature (`FeatureToday`, `FeatureVotes`, `FeatureProfile`, `FeatureMoney`, `FeatureSearch`, `FeatureMemory`, `FeatureMine`, `FeatureShare`); as features não se importam e navegam por `Route`.
- **`FeatureSettings`:** `OfflineDataModel` e `OfflineDataScreen` só consomem o `OfflinePackService` (capacidade de Ajustes).
- **`AppShell`:** `FiscalServices.publicData()` escolhe o cliente (ou o showcase em Debug), `OfflineDataCenter` liga o coordenador, `MainScreen` atualiza ao abrir e agenda ao ir para o segundo plano, `UpdateConnections` pausa o agendamento durante a atualização obrigatória, `SectionStack` aplica `.offlineNotice()`.
- **App e widgets:** `Fiscal/Fiscal/Info.plist` declara `FiscalDataURL` e `BGTaskSchedulerPermittedIdentifiers` (`FiscalAPIURL` saiu com a `FSC-020`); `Fiscal/Fiscal/FiscalApp.swift` registra a `.backgroundTask(.appRefresh(...))`; `Fiscal/FiscalWidgets/Info.plist` repete `FiscalDataURL` e `Fiscal/FiscalWidgets/WidgetSupport.swift` cria o `WidgetFeed` sobre `PublicDataClient.fromBundle()`.

Árvore dos arquivos principais:

- `server/cmd/ingest/main.go`, `server/cmd/ingest/sync.go`, `server/cmd/ingest/oneshot.go`
- `server/cmd/ingest/main_test.go`, `server/cmd/ingest/oneshot_test.go`, `server/cmd/ingest/sync_exit_test.go`
- `server/internal/ingest/verify.go`, `server/internal/ingest/camara.go`, `server/internal/ingest/store.go`, `server/internal/datastore/versioned.go`, `server/internal/datastore/records.go`
- `server/internal/ingest/expenses_test.go`, `server/internal/ingest/store_keys_test.go`
- `server/deploy/fiscal-load-alert.sh`, `server/deploy/load_alert_test.go`
- `server/cmd/pages/main.go`, `server/cmd/pages/main_test.go`
- `server/internal/ingest/cadence.go`, `server/internal/ingest/sync.go`, `server/internal/ingest/probe.go`, `server/internal/ingest/hot.go`, `server/internal/ingest/overlay.go`, `server/internal/ingest/verify.go`
- `server/internal/ingest/cadence_test.go`, `server/internal/ingest/sync_test.go`, `server/internal/ingest/snapshot_test.go`
- `server/internal/publicdata/hot.go`
- `server/internal/publish/publish.go`, `server/internal/publish/manifest.go`, `server/internal/publish/publish_test.go`, `server/internal/publish/manifest_test.go`
- `server/internal/site/site.go`, `server/internal/site/bundle.go`, `server/internal/site/delta.go`, `server/internal/site/diff.go`, `server/internal/site/site_test.go`, `server/internal/site/delta_test.go`
- `server/internal/pages/pages.go`, `server/internal/pages/pages_test.go`
- `FiscalKit/Sources/FiscalDomain/PublicData/PublicDataService.swift`, `OfflinePack.swift`, `PublicFormat.swift`, `History.swift` e os DTOs da pasta
- `FiscalKit/Sources/FiscalData/PublicData/PublicDataClient.swift`, `PublicDataLayout.swift`, `PublicDataResolver.swift`
- `FiscalKit/Sources/FiscalData/PublicData/Offline/OfflinePackPlan.swift`, `OfflinePackStore.swift`, `OfflinePackUpdater.swift`
- `FiscalKit/Sources/FiscalData/PublicData/Showcase/PublicDataScenario.swift`, `ShowcasePublicData.swift` e os demais `Showcase*.swift`
- `FiscalKit/Sources/FeatureCore/PublicData/PublicDataPhase.swift`, `PublicDataContent.swift`, `OfflineNoticeBar.swift`
- `FiscalKit/Sources/AppShell/Offline/OfflineDataCenter.swift`, `FiscalKit/Sources/AppShell/FiscalServices.swift`, `FiscalKit/Sources/AppShell/MainScreen.swift`, `FiscalKit/Sources/AppShell/Update/UpdateConnections.swift`
- `FiscalKit/Tests/FiscalDomainTests/PublicDataDecodingTests.swift`, `PublicFormatTests.swift`, `VoteSummaryRelatedTests.swift`
- `FiscalKit/Tests/FiscalDataTests/PublicDataClientTests.swift`, `PublicDataLayoutTests.swift`, `OfflinePackTests.swift`, `PublishedContractTests.swift`, `PublishedCompletenessTests.swift`, `ShowcasePublicDataTests.swift`, `PublicDataStub.swift`, `LayoutHarness.swift`
- `FiscalKit/Tests/FeatureCoreTests/PublicDataPhaseTests.swift`, `FiscalKit/Tests/AppShellTests/UpdateBlockTests.swift`

## Operations

1. **Catálogo de cadência** (`server/internal/ingest/cadence.go`): `Job.Due(now time.Time, loc *time.Location, st JobState) (bool, string)` no fuso `America/Sao_Paulo`. Trabalho com `Every` roda quando passou o intervalo menos 1 min de folga; fora da `Window` usa `Off` ou não roda. `hot` a cada 5 min de segunda a sexta das 9 h às 24 h e de hora em hora fora disso; `checagens` a cada 45 min das 7 h às 24 h; `repercussao` a cada 3 h; `senado` 01:10, `assembleias` 02:00, `sidra` 03:30 e `camara` 05:00 todo dia; `anp` 03:20 e `receita` 03:40 às segundas; `cidades` sábado e `tse` domingo às 00:20; `memoria` quarta 00:20; `historia` dia 1 às 03:50. Trabalho com âncora roda uma vez por período e, depois de falhar, espera 30 min; `destaques` roda só com votação nova pendente e no máximo a cada 20 min; `apuracao` é externo e só vale nos `ElectionDays`. Verificação: `cd server && go test ./internal/ingest/...`.
2. **Sincronização** (`server/internal/ingest/sync.go`, `server/internal/ingest/probe.go`, `server/cmd/ingest/sync.go`): `Ingest.Plan(now, st SyncState, force map[string]bool) []Decision` e `Ingest.Sync(ctx, force, hooks) ([]Outcome, error)`. Na primeira execução semeia `DATA_DIR/sync-state.json` com tudo em dia, menos o quente; a sonda (`HEAD` com `ETag`, `Last-Modified` e tamanho, ou consulta mínima) pula a fonte com impressão digital igual até a idade máxima; o quente monta só `today.json`, `agenda/today.json`, `votes/recent.json` e as votações de hoje; derivados, sobreposições e ligação seguem o ADR 0008; `Ingest.Verify` reconstrói numa cópia (`openCheck`, `Stager.Detached`) e guarda os caminhos divergentes em `Consistency.Held`; sem divergência, `adoptCheck` leva os caminhos mudados ao preparo e `Stager.Promote` aponta o `ready`; `PublishHeld(dataDir, publicDir string, st *site.Stager) (site.Release, int, error)`, chamado por `-site publish-held`, faz o mesmo com o que ficou retido e devolve quantos caminhos mudaram de novo; `syncExit(failed bool, err error) int` sai com 3 ou 4; o `fiscal-load-alert.sh` avisa a divergência e conta a falha do código 4; `expenseIDs.next(deputy int64, document string) string` dá um id próprio a cada linha da cota da Câmara, e o `writer.put` do banco conta em `Counts.Repeated` a chave repetida com outro conteúdo. Depende de: 1. Verificação: `cd server && go test ./internal/ingest/...`.
3. [P] **Escrita e manifesto** (`server/internal/publish/publish.go`, `server/internal/publish/manifest.go`): `WritePair(path string, data []byte) (bool, error)` grava o JSON e o `.gz` de forma atômica e não regrava conteúdo igual; o `Manifest` guarda o hash de cada arquivo do preparo sem o `generatedAt`, lista o que mudou e regrava um arquivo que sumiu do disco. Verificação: `cd server && go test ./internal/publish/...`.
4. **Stager da release `v2`** (`server/internal/site/site.go`, `server/internal/site/bundle.go`, `server/internal/site/delta.go`): `Stager.Stage(kind string, paths []string) (Release, error)` e `Stager.StageDelta(kind string, paths, changed []string) (Release, error)`. Valida nome e caminhos, agrupa pessoas, cidades, os 256 baldes de pessoas por cidade e os 512 de votações, copia os avulsos, recusa arquivo acima de 25 MiB, escreve `_headers` (cache por família, de 10 s em `races` a 86.400 s na Memória), `404.html` e `v2/release.json` com `files` somando 9 arquivos vivos; valida obrigatórios (`meta.json`, `index/people.json`, `today.json`), índice ⇄ perfis, `meta.counts.people`, `generatedAt`, `today.date`, mínimo de pessoas, `MaxFiles`, JSON válido e a trava de queda; renomeia, troca o link `ready` e guarda as 3 últimas; `Rollback(target string) (string, error)` volta à anterior ou a uma nomeada. Depende de: 3. Verificação: `cd server && go test ./internal/site/...`.
5. **Configuração do `fiscal-ingest`** (`server/cmd/ingest/main.go`): `siteConfig(getenv func(string) string, c config) (config, error)` lê `SITE_MIN_PEOPLE` (500 na carga nacional, 1 na limitada), `SITE_MAX_DROP` (0,2), `SITE_MAX_FILES` (18.000, de 100 a 20.000), `SITE_KEEP` (3, de 2 a 20) e a guarda de carga (load 2, 1.536 MiB livres, espera de 20 min), recusando valor fora da faixa; `config.stager()` monta o stager sem `origin`, porque `HOT_FROM_ORIGIN` e o `origin` do `release.json` saíram com a `FSC-020`. Depende de: 4. Verificação: `cd server && go test ./cmd/ingest/...`.
6. **Publicação no Pages** (`server/internal/pages/pages.go`, `server/cmd/pages/main.go`): `loadConfig(getenv, dryRun) (pages.Config, error)` com `PAGES_DATA_INTERVAL` (1 h, de 10 min a 24 h), `PAGES_MAX_DEPLOYS_PER_DAY` (400) e `PAGES_MAX_DEPLOYS_PER_MONTH` (450) e o token lido de `CLOUDFLARE_API_TOKEN_FILE`; `Config.Cycle(ctx) (Outcome, error)` lê a release do `ready`, junta `races*.json` e `status.json` do preparo, sai sem deploy quando nada mudou, espera o `Spread` (tempo até o fim do mês ÷ deploys restantes) e, nas quentes, também o `PAGES_DATA_INTERVAL`, recusa acima do teto diário ou mensal e de 20.000 arquivos, monta a pasta com links físicos, chama `wrangler pages deploy` até 3 vezes e só depois de "Deployment complete" grava `pages-state.json`; a cópia de `highlights.json` para `public/published/`, que servia ao vigia do push, saiu com a `FSC-020`. Um `pages.lock` impede dois deploys. Depende de: 4. Verificação: `cd server && go test ./internal/pages/... ./cmd/pages/...`.
7. **Contrato no domínio** (`FiscalKit/Sources/FiscalDomain/PublicData/PublicDataService.swift`, `History.swift`, `PublicFormat.swift`, `OfflinePack.swift`): `PublicDataService` com uma função assíncrona por arquivo; `PublicDataPath` e `HistoryPath` com os caminhos `v1`; `PublicDataError` com `message` e `title` por `String(appLocalized:)`; `PublicDataCoding.decoder()` aceita ISO 8601 e `AAAA-MM-DD`; `PublicFormat.missing` é "—" e `PublicFormat.updated(_:)` dá "dd/MM, HH:mm" em 24 h; `OfflineNotice` guarda `.online` ou `.offline(Date?)` num `Mutex` e mantém a data mais antiga até `markOnline()`. Depende de: 4. Verificação: `scripts/test.sh --affected`.
8. **Layout e rota** (`FiscalKit/Sources/FiscalData/PublicData/PublicDataLayout.swift`): `Family.bucket(_ key: String) -> String` (dois primeiros bytes do SHA-256 módulo `count`, em hexadecimal com zeros à esquerda); `PublicDataLayout.locate(_ path: String) -> Location` mapeia `people/{slug}.json` para `.profile`, `people/{slug}/{arquivo}` para `.member("people/{slug}.json", ["files", arquivo])`, `places/city/{ibge}.json` para `.member(..., ["place"])` e `votes/{id}.json` (menos `recent`) para o balde de votações; a pasta é fixa em `PublicDataLayout.version` (`v2`), sem ler `v2/release.json`, e `PublicDataRoute` e `PublicDataLayoutLive` saíram com a `FSC-020`; `PublicDataRecent` guarda até 12 respostas do `v2` por 30 s. Depende de: 7. Cobre: o `v2` agrupado e os baldes iguais aos do servidor.
9. **Resolvedor** (`FiscalKit/Sources/FiscalData/PublicData/PublicDataResolver.swift`): `value<Value>(_ path: String) async throws -> Value` busca o arquivo e decodifica o membro; perfil ausente em `people/{slug}.json` cai para o índice de pessoas por cidade e o arquivo da cidade; no pacote (`isPack`), perfil fora dele também tenta a cidade e devolve `offline` se não achar; `decode` transforma falha em `invalidData` e membro ausente em `notFound`. Depende de: 8. Cobre: o membro ausente em `notFound` e o vereador encontrado pelo índice.
10. **Cliente** (`FiscalKit/Sources/FiscalData/PublicData/PublicDataClient.swift`): `PublicDataClient.fromBundle(_:) -> PublicDataClient?` lê só `FiscalDataURL` (com substituição por `UserDefaults` só em Debug) e liga `OfflinePackStore.shared` e `OfflineNotice.shared`; `get<Value>(_ path:)` chama `online` e, com `offline` ou `unavailable`, tenta o pacote; `online` lê o `v2` pelo resolvedor, sem origem nem `v1` (`FSC-020`); `load(_:fallsBackToCache:)` monta o pedido com `Accept: application/json`, 20 s e `If-None-Match`, e classifica a resposta como descrito em Approach. Depende de: 9. Cobre: a leitura só pela CDN, o `ETag` e cada caso de erro.
11. [P] **Plano e loja do pacote** (`FiscalKit/Sources/FiscalData/PublicData/Offline/OfflinePackPlan.swift`, `OfflinePackStore.swift`): `OfflinePackPlan.baseFiles` (meta, índices de pessoas e lugares, Hoje, pauta, destaques, votações recentes e `races.json`), `regionFiles(placeCode:)` (UF e, com código IBGE de 7 dígitos, a cidade), `representatives(in:)` (presidente, vice, governador, vice, senador, prefeito e vice, até 12), `people(for:representatives:)` (seguidos em ordem alfabética e depois os representantes, só slugs minúsculos sem `..`, até 40); `OfflinePackStore` grava cada arquivo em `Application Support/OfflinePack/files/<caminho>.lzfse` com caminho seguro, manifesto atômico e pasta fora do backup, e `commit` apaga o que não ficou. Depende de: 7. Cobre: o pacote mínimo da pessoa e da região.
12. **Atualizador e coordenador do pacote** (`FiscalKit/Sources/FiscalData/PublicData/Offline/OfflinePackUpdater.swift`): `OfflinePackUpdater.refresh(_ request: OfflinePackRequest) async throws -> OfflinePackSummary` lê `v2/release.json` (falha vira `unavailable`), reaproveita arquivos e ausências quando a release é a mesma, revalida com `ETag` quando muda, sincroniza base e região, escolhe as pessoas e para quando o total comprimido passa de 12 MiB, e só então faz `commit`; sessão sem `URLCache`, 20 s por pedido. `OfflinePackCoordinator.refresh()` junta pedidos simultâneos numa tarefa e `refreshIfDue(every:)` pula se a última tentativa tem menos que o intervalo. Depende de: 10, 11. Cobre: o pacote mínimo, a release igual sem rede e a queda de conexão que preserva o pacote.
13. [P] **Cenários de Debug** (`FiscalKit/Sources/FiscalData/PublicData/Showcase/`): `ShowcasePublicData.fromLaunchArguments(roster:indicators:)` lê `-FiscalDataScenario normal|empty|offline|longNames|unavailable`; `offline` e `unavailable` falham toda chamada com o erro do nome, `empty` devolve listas vazias e `notFound` no perfil. Depende de: 7. Verificação: `scripts/test.sh --affected`.
14. **Fase da tela** (`FiscalKit/Sources/FeatureCore/PublicData/PublicDataPhase.swift`): `PublicDataPhase.settle(after:in:fetch:apply:) async -> PublicDataPhase` numera o pedido em `PublicDataRequests`, aplica o valor só se for o pedido mais recente e não cancelado, devolve `.loaded` ou `failure(error, after:)`, e um pedido antigo que termina antes do novo deixa a fase em `.loading`. Depende de: 7. Verificação: `scripts/test.sh --affected`.
15. **Telas de carregando, erro e aviso** (`FiscalKit/Sources/FeatureCore/PublicData/PublicDataContent.swift`, `OfflineNoticeBar.swift`): `PublicDataContent(phase:isEmpty:retry:content:empty:)` mostra o conteúdo sempre que há algo; sem conteúdo, `ProgressView("Loading")` em `idle` e `loading`, `EmptyStateView` com título, mensagem, "Tentar novamente" e "Fontes oficiais" em `failed`, e o vazio da tela em `loaded`; `.offlineNotice(_:)` põe a `OfflineNoticeBar` no topo com "Sem conexão · dados salvos" ou "Sem conexão · dados de <data>", em cápsula, combinada para o VoiceOver, com transição de opacidade quando Reduzir movimento está ligado. Depende de: 14. Cobre: os textos de cada erro e a barra offline.
16. **Integração no app** (`FiscalKit/Sources/AppShell/Offline/OfflineDataCenter.swift`, `FiscalKit/Sources/AppShell/MainScreen.swift`, `FiscalKit/Sources/AppShell/Update/UpdateConnections.swift`, `Fiscal/Fiscal/FiscalApp.swift`, `Fiscal/Fiscal/Info.plist`): `OfflineDataCenter` só existe com `PublicDataClient` real e `FiscalDataURL`; `refreshIfDue()` roda com 600 s quando o lançamento termina e a cada volta ao primeiro plano; ao ir para o segundo plano agenda `BGAppRefreshTaskRequest` `com.byescaleira.fiscal.offline-refresh` com `earliestBeginDate` de 4 h; `refreshInBackground(store:)` não baixa nada com a atualização obrigatória bloqueando, reagenda e atualiza; `request()` monta o pedido com os seguidos do repositório e `fiscal.mine.place`; a atualização obrigatória cancela e retoma o agendamento. Depende de: 12. Cobre: a atualização ao abrir e em segundo plano.
17. [P] **Serviços e widgets** (`FiscalKit/Sources/AppShell/FiscalServices.swift`, `Fiscal/FiscalWidgets/WidgetSupport.swift`, `Fiscal/FiscalWidgets/Info.plist`): `FiscalServices.publicData()` cria um único serviço por processo, o showcase quando há cenário em Debug e senão `PublicDataClient.fromBundle()`; os widgets montam o `WidgetFeed` sobre o mesmo cliente, com o cache HTTP no processo do widget. Depende de: 10. Verificação: `scripts/test.sh --affected`.

## Norms

- Constituição 3: o contrato e os erros ficam no `FiscalDomain`, a rede e o pacote no `FiscalData`, a fase e as peças de tela no `FeatureCore`; os models das features são `@MainActor @Observable`, carregam por `PublicDataPhase.settle` e as telas só montam `PublicDataContent`; nenhuma feature importa outra.
- Constituição 4: zero comentários e zero warnings no Swift e no Go desta área; Swift Testing para toda lógica nova do cliente, do layout e do pacote, com `PublicDataStub` em vez de rede real; espaçamentos por token (`.space2XS`, `.spaceXS`, `.spaceM`) e cores do design system (`.retroDenim`, `.plainBackground`).
- Constituição 5: carregando é `ProgressView()` sem valor, nunca `ProgressView(value:)` nem anel; a barra offline usa `.opacity` quando Reduzir movimento ou o modo leve estão ligados e `.move(edge: .top)` com opacidade nos demais casos.
- Constituição 6 e ADR 0003: textos com chave em inglês, `String(appLocalized:)` nos tipos do domínio e `LocalizedStringKey` nas telas, só a tradução `pt-BR` no `Fiscal/Fiscal/Localizable.xcstrings`; a barra usa `Text(verbatim:)` sobre o texto já localizado.
- Constituição 14: os números chegam como a fonte publicou, com fonte e data; dado ausente é "—" (`PublicFormat.missing`), nunca 0; a data de atualização é "dd/MM, HH:mm" em 24 h.
- Constituição 7: `scripts/verify.sh --quick` durante o trabalho e `scripts/verify.sh --full` antes do merge, que roda `go test ./...` no `server/`; `PublishedContractTests` só com `FISCAL_PUBLISHED_CONTRACT=1` e `PublishedCompletenessTests` só com `FISCAL_PUBLISHED_CONTRACT=all`.
- Constituição 9: deploy do `fiscal-ingest` e do `fiscal-pages` na VPS só com o ok explícito, por `scripts/server-deploy.sh` (plano por padrão, ação só com `--apply`), um serviço por vez.
- ADR 0002: nenhuma leitura pública chama código; o app só faz `GET` de arquivo e busca no aparelho; o servidor não tem rota de busca.
- ADR 0005 e 0006: carga em processo próprio, falha fechada em fonte obrigatória sem leitura guardada, SQLite como fonte da verdade, nada apagado quando a fonte muda, CPF nunca em claro.
- ADR 0007: leitura pública pelo Pages `fiscal-dados` em `v2`, sem `.gz` no Pages, release validada antes do `ready`, 3 releases guardadas e rollback.
- ADR 0008: cadência pelo catálogo versionado em `server/internal/ingest/cadence.go`, sonda antes de baixar, só o que mudou é gravado e publicado, orçamento mensal de deploys.
- ADR 0028: o app só conhece `FiscalDataURL`, fixa a pasta `v2` e nunca chama a VPS, nem como reserva.
- ADR 0015: a `BGAppRefreshTask` só atualiza o pacote offline, sem processamento, upload nem notificação, e nunca com o app bloqueado pela atualização obrigatória.
- ADR 0018: widgets leem a CDN pelo mesmo cliente e nunca abrem o SwiftData nem o CloudKit.
- Pedido sem identidade: todo pedido de dado público é um `GET` anônimo com `Accept: application/json` e, quando há cópia, `If-None-Match`; nenhum leva conta, token ou identificador do aparelho.
- Playbook de backend (skill `byescaleira-workspace:backend`): configuração que falha fechada (cada variável com faixa e mensagem), segredo só por arquivo (`CLOUDFLARE_API_TOKEN_FILE`) e trocado por "[redacted]" nos logs, biblioteca padrão do Go mais só o `modernc.org/sqlite` com `CGO_ENABLED=0`.

## Safeguards

- **Funcional:** nunca trocar o `ready` por uma release que falhou na validação, nem publicar no Pages uma release sem `meta.json`, `index/people.json` e `today.json`; nunca mostrar tela vazia sem motivo quando há cópia no cache ou no pacote; nunca aplicar na tela a resposta de um pedido que não é o mais recente; um erro desconhecido vira `PublicDataError.unavailable`, nunca um texto técnico; uma atualização do pacote que falha nunca apaga o pacote anterior nem troca a release do manifesto.
- **Desempenho:** pedido de dado com 20 s de limite; até 12 respostas do `v2` reaproveitadas por 30 s; `URLCache` de 8 MB em memória e 128 MB em disco; pacote com até 40 pessoas, 12 representantes e 12 MiB comprimidos; atualização ao abrir no máximo a cada 600 s por processo e em segundo plano com pelo menos 4 h; cache da CDN de 10 s (apuração), 60 s (`meta`, `today`, `highlights`, `status`, `release`), 300 s (índices e pauta), 3.600 s (pessoas, votações, lugares, dinheiro, método, indicadores) e 86.400 s (Memória); site com até 18.000 arquivos (máximo configurável 20.000), 25 MiB por arquivo, trava de queda acima de 20%; deploy com até 3 tentativas, 20 min de limite cada, até 400 por dia e 450 por mês por padrão, quentes espaçados por 1 h.
- **Privacidade:** nenhum pedido de dado público leva conta, token, identificador do aparelho ou dado da pessoa na URL; as pessoas apoiadas na Lente nunca entram no pacote offline nem em pedido em segundo plano; o pacote fica em `Application Support/OfflinePack`, fora do backup, e o cache em `Caches/PublicData`, ambos só no aparelho; o servidor não guarda nada do app e não registra quem leu; o token do Cloudflare nunca aparece em log.
- **Dados:** nenhum schema SwiftData muda nem é escrito por esta capacidade; o SQLite da carga nunca apaga uma versão (fecha com `valid_to`) tem backup diário com os 14 mais novos e não pode perder linha da fonte por chave repetida; o manifesto de hashes (`DATA_DIR/v1-manifest.json`) preserva as mudanças ainda não publicadas depois de uma queda; o pacote só troca o manifesto depois de baixar tudo e apaga apenas os arquivos que saíram do plano.
- **Compatibilidade da versão publicada:** o `v2/release.json` mantém `release` e `layout: "v2"`, e o pacote offline lê `release`; os baldes não mudam de função nem de número (256 e 512, com `camara-2416587` em `111`, `senado-7106` em `01d` e `vereador-b` em `0e`, conferidos por `PublicDataLayoutTests.bucketsMatchTheServer` e `TestFamilyBucketIsStable` em `server/internal/site/site_test.go`); os caminhos de `PublicDataPath` e `HistoryPath` e as formas agrupadas (`{profile, files}`, `{place, people}`, `{items}`) não mudam; a chave de `Info.plist` `FiscalDataURL`, o identificador `com.byescaleira.fiscal.offline-refresh`, a chave de `UserDefaults` `fiscal.mine.place` e as chaves de texto dos erros continuam as mesmas. **QUEBRA** da `FSC-020`, com o app ainda não publicado: o app deixou de ler o `v1` em `FiscalAPIURL` e o `origin` do `release.json`, que saiu do arquivo; `FiscalAPIURL` e `PublicDataLayoutLive` deixaram de existir.
- **Fora do escopo:** uma geração futura nesta área não pode acrescentar leitura do app na VPS ou reserva fora da CDN, rota dinâmica, busca no servidor, autenticação ou cabeçalho de identificação nos pedidos de dado público, cache compartilhado no App Group, retrato `WidgetSnapshot`, push silencioso para o pacote, `BGProcessingTask`, as apoiadas na Lente no pacote, gravação de dado público no SwiftData ou CloudKit, novo provedor de CDN ou plano pago do Pages, nem `.gz` no site do Pages, sem uma mudança nova com canvas e, quando couber, ADR.
