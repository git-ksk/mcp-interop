# Stableな相互運用契約に向けたロードマップ

[English](roadmap.md) | **日本語**

> この文書は英語版`roadmap.md`の日本語訳です。計画の正本は英語版です。

このロードマップは、[プロジェクト方針](project-direction.ja.md)で定めた原則を、milestone・完了条件・非目標へ落とし込む文書です。

日付を約束する計画ではありません。minor versionは想定する作業順序を示しますが、未完成機能を出すために安全境界を緩めるものではありません。

`v0.9.0`や`v0.10.0`の次が自動的に`v1.0.0`になるわけではありません。必要なら`v0.11.0`、`v0.12.0`以降を継続し、stable contractの完了条件を満たした場合だけ`v1.0.0`へ進みます。

## 他の文書との役割分担

- [Project direction](project-direction.ja.md) — ミッション、証拠の優先順位、プロジェクト境界
- このRoadmap — 作業順序と各milestoneの完了条件
- [Architecture](architecture.ja.md) — 現在の実装・信頼境界
- [Live result artifact schema v1](live-result-schema-v1.ja.md) / [schema v2](live-result-schema-v2.ja.md) — 現在提供済みのportable result形式
- [Conformanceとの違い](conformance-vs-interop.ja.md) — 公式MCP Conformanceとの役割分担
- [CONTRIBUTING](../CONTRIBUTING.ja.md) — 変更提案・レビュー方法

ロードマップ上の将来像を、現在提供済みの挙動として扱わないでください。現在の仕様はコード、release documentation、versioned schemaを正とします。

## GitHubでの実行管理

Roadmapは計画と完了条件の正本です。GitHub Milestoneとroadmap tracking Issueは**進捗**の正本として扱います。実装・調査を始める前にmatching Milestone付きのfocused Issueを作り、tracking Issueからリンクします。完了済みIssueは作り直さずmilestone historyとして残します。

| Roadmap milestone | Tracking Issue | 現在のfocused Issue |
| --- | --- | --- |
| v0.6.x | [#102](https://github.com/git-ksk/mcp-interop/issues/102) | **完了:** [#87](https://github.com/git-ksk/mcp-interop/issues/87), [#99](https://github.com/git-ksk/mcp-interop/issues/99), [#100](https://github.com/git-ksk/mcp-interop/issues/100), [#101](https://github.com/git-ksk/mcp-interop/issues/101) |
| v0.7.x | [#103](https://github.com/git-ksk/mcp-interop/issues/103) | **完了:** [#112](https://github.com/git-ksk/mcp-interop/issues/112), [#113](https://github.com/git-ksk/mcp-interop/issues/113), [#114](https://github.com/git-ksk/mcp-interop/issues/114), [#115](https://github.com/git-ksk/mcp-interop/issues/115) |
| v0.8.x | [#104](https://github.com/git-ksk/mcp-interop/issues/104) | **完了:** [#125](https://github.com/git-ksk/mcp-interop/issues/125), [#126](https://github.com/git-ksk/mcp-interop/issues/126), [#127](https://github.com/git-ksk/mcp-interop/issues/127) |
| v0.9.x | [#105](https://github.com/git-ksk/mcp-interop/issues/105) | 調査候補: [#6](https://github.com/git-ksk/mcp-interop/issues/6), [#20](https://github.com/git-ksk/mcp-interop/issues/20), [#48](https://github.com/git-ksk/mcp-interop/issues/48), [#68](https://github.com/git-ksk/mcp-interop/issues/68) |
| v0.10.x | [#106](https://github.com/git-ksk/mcp-interop/issues/106) | contract review開始時にfocused audit/fix Issueへ分割 |
| v0.11.0 — [完了Milestone](https://github.com/git-ksk/mcp-interop/milestone/6) | [#189](https://github.com/git-ksk/mcp-interop/issues/189)（リリース監査） | **リリース済み:** [#186](https://github.com/git-ksk/mcp-interop/issues/186)、[#187](https://github.com/git-ksk/mcp-interop/issues/187)、[#188](https://github.com/git-ksk/mcp-interop/issues/188)、[#202](https://github.com/git-ksk/mcp-interop/issues/202)。安定対象はmacOS arm64の**非OAuth core**のみ。#168は別途未完了。 |
| v0.11.1 | [#211](https://github.com/git-ksk/mcp-interop/issues/211) | **公開済み:** セキュリティ保守・CI/配布回復 |
| v0.11.2 | [#220](https://github.com/git-ksk/mcp-interop/issues/220) | README・導入体験改善、レポート実画像 |
| v0.12.0 — [進行中Milestone](https://github.com/git-ksk/mcp-interop/milestone/7) | [#205](https://github.com/git-ksk/mcp-interop/issues/205) | [#190](https://github.com/git-ksk/mcp-interop/issues/190) 認証・診断、[#191](https://github.com/git-ksk/mcp-interop/issues/191) Capability、[#192](https://github.com/git-ksk/mcp-interop/issues/192) OS対応実証。追加調査[#204](https://github.com/git-ksk/mcp-interop/issues/204)は任意。 [#212](https://github.com/git-ksk/mcp-interop/issues/212) core回帰を先行。任意調査 [#213](https://github.com/git-ksk/mcp-interop/issues/213)。 |
| v1.0.0 — [受け入れMilestone](https://github.com/git-ksk/mcp-interop/milestone/8) | [#193](https://github.com/git-ksk/mcp-interop/issues/193) | **OAuthの未完了ゲート:** [#168](https://github.com/git-ksk/mcp-interop/issues/168)。代表的real-client回帰試験の[#162](https://github.com/git-ksk/mcp-interop/issues/162)は完了済み。 |

この対応は双方向です。roadmap作業は実装開始前にGitHub Issueを持ち、Issueがroadmapのscopeや完了条件を変える場合は同じPRで英語・日本語Roadmapも更新します。

## 全milestoneで守る原則

1. **機能数より証拠の正しさを優先する。** PASSを出しやすくするために意味を弱めない。
2. **live PASSは実クライアントの証拠だけ。** fixture、config、metadata、direct server inspection、diagnostic evidenceで代用しない。
3. **分からないものは`unknown`のまま。** 一覧を埋めるために成功を推測しない。
4. **対応済みへの昇格は安全性を証明してから。** version milestoneを理由に基準を下げない。
5. **互換性変更は実証してから。** 現行契約で表現できない具体的問題を確認してからnew schemaやbreaking contractを導入する。
6. **コアはlocal-first。** hosted backendやアカウントを必須にしない。
7. **通常ユーザーのcredentialを使い回さない。** テストを通すためにbrowser/client tokenやKeychain stateをコピーしない。

## コア相互運用プロファイル

コアとなる最小の主張は **Remote Tool Interoperability** です。

> 実クライアントが対象Remote MCPへ到達し、必要な認証境界を通過し、その時代のMCPで利用可能なprotocol pathを成立させ、そのクライアント自身から実ツール一覧の証拠を取得できる。

任意の本番tool callはコアPASSの必須条件にしません。ツール実行には副作用があり得るためです。

Resources、Prompts、Tasks、MRTR、controlled fixtureでの安全なtool callなどは、将来別capability profileとして追加できます。

現在の公開result modelは次です。

```text
reach -> auth -> init -> tools
```

## MCP protocol世代への対応

MCP protocolは変化します。

英語正本が参照している公式`2026-07-28` revisionでは、従来の`initialize` / `notifications/initialized` handshakeとprotocol-level session modelが廃止され、requestはself-describingになっています。serverは`server/discover`を実装しますが、clientがdiscoveryを使うこと自体は必須ではありません。

そのため`mcp-interop`は、**実際に観測したprotocol情報**と、**相互運用性として正規化した意味**を分けます。

```text
実クライアントを実行
  -> 観測できたprotocol / client evidence
  -> protocol世代ごとの解釈
  -> コア相互運用性の判定
```

protocol versionを推測しません。productionのクライアント側から見えなければ`unknown`のままです。

fixtureで分かったprotocol versionを、別の本番runへ転記して「実クライアントが証明した」ことにはしません。

### Remote transportの範囲

コアは引き続きRemote MCP deploymentへ集中します。

- Streamable HTTPをprimary modern remote transportとする
- 実クライアントが利用している間はlegacy HTTP/SSEも観測対象にできる
- 過去のすべてのtransportを永続サポートすることは目的にしない
- `stdio`は方針変更がない限りcore scope外

## v0.6.x — protocol-aware coreとdeployment privacy

**GitHub tracking:** [#102](https://github.com/git-ksk/mcp-interop/issues/102)。focused workは[#99](https://github.com/git-ksk/mcp-interop/issues/99)、[#100](https://github.com/git-ksk/mcp-interop/issues/100)、[#101](https://github.com/git-ksk/mcp-interop/issues/101)。protected-path deployment identityの[#87](https://github.com/git-ksk/mcp-interop/issues/87)は完了済みです。

**Status:** 完了。#87 / #99 / #100 / #101でv0.6.xの完了条件を満たしています。v0.7.xも完了済みで、現在の次milestoneはv0.8.x / #104です。

### 目的

現在のlive PASSの意味を弱めず、古いMCPと新しいMCPのprotocol世代差を正しく扱えるようにします。

### 主な作業

- Codex / Cursor / Antigravityで実際に観測できるprotocol情報を再確認する
- Remote Tool Interoperability向けのprotocol-awareな解釈を定義する
- production clientからprotocol revisionを証明できない場合は`unknown`を維持する
- 公開`init` stageはprotocol readinessの互換projectionとして維持し、stable semanticをliteral legacy `initialize` handshakeへ固定しない
- fixtureでlegacy / modern protocol behaviorを確認する
- 隔離、timeout、cleanup、secret redactionを維持する
- portable artifactを日常的にbaseline共有する前にdeployment identity privacy境界を維持する。schema v2は明示的な非secret deployment IDでcredential-bearing pathを除去するが、private originの共有は別問題として残す
- schema v1の既存semanticsを維持する。schema v2は#87でprotected-path limitationを実証したため導入済みであり、今後のschema revisionも具体的必要性と明示的なcompatibility/migration rationaleを必須にする

### deployment identityのプライバシー

credentialを除去したURLでも、hostname/path自体が運用上の機密情報である場合があります。

```text
credential-safe != deployment-public
```

単純なdeterministic hashだけでは、候補URLを推測して照合できる可能性があります。

schema v2では`production-a`のようなユーザー定義opaque identityをprotected-path endpointに使い、canonical public originとその非secret identityの組でpairします。protected path自体はhashもしません。ただしcanonical originは保存するため、credential-bearing pathの問題は解消してもprivate hostnameまで公開可能になるわけではありません。

### 完了条件

- protocol世代差によりfalse PASSを出さない
- 観測できないprotocol情報は`unknown`
- 既存3アダプターに適切なfixture coverageがある
- deployment identityのsecret/privacy modelを文書化できる
- schema変更がある場合は、必要性とmigration rationaleが明確

### 非目標

- 新クライアント追加は必須ではない
- hosted history serviceは作らない
- generic MCP Conformanceの代替にはしない
- production tool callを必須にしない

## v0.7.x — 繰り返し可能な退行テスト

**GitHub tracking:** [#103](https://github.com/git-ksk/mcp-interop/issues/103)。focused workの[#112](https://github.com/git-ksk/mcp-interop/issues/112)、[#113](https://github.com/git-ksk/mcp-interop/issues/113)、[#114](https://github.com/git-ksk/mcp-interop/issues/114)、[#115](https://github.com/git-ksk/mcp-interop/issues/115)は完了済みです。

**Status:** 完了。#112 / #113 / #114 / #115でv0.7.xの完了条件を満たし、次に進むRoadmap milestoneはv0.8.x / #104です。

### 目的

現在のartifact / compare機能を、各リポジトリで大量の独自glueを書かなくても使える運用workflowへ発展させます。

### 主な作業

- target、client、auth mode、許可された実行環境を記述するsecret-safeなsuite / manifest
- 複数クライアントの実行とartifact生成
- evidenceからcompatibility / regression reportを生成
- stage / reason code / client version / protocol evidenceの変化をmachine-readableに保持
- retry / flake semanticsの定義
- real-client CIのtrust boundaryを明確化

### CIの信頼境界

self-hosted real-client runnerを、信頼できないPull Requestから任意ネットワーク・credential実行環境として悪用できないようにします。

原則:

- 通常のuntrusted PRはhosted runner + localhost fixtureだけ
- self-hosted real-client executionはtrusted branch、manual dispatchなど明示的に承認された経路だけ
- PR内のmanifestからprivate hostやproduction credentialへ勝手に向けられないようにする
- OAuthは引き続きexplicit opt-in

### 完了条件

宣言したsuiteから、real-client artifact生成、比較、compatibility report、deterministic CI decisionまで一連で実行でき、同時にCI trust boundaryを守れること。

## v0.8.x — baselineと互換性の観測範囲

**GitHub tracking:** [#104](https://github.com/git-ksk/mcp-interop/issues/104)。focused workは[#125](https://github.com/git-ksk/mcp-interop/issues/125)、[#126](https://github.com/git-ksk/mcp-interop/issues/126)、[#127](https://github.com/git-ksk/mcp-interop/issues/127)です。

**Status:** 完了。#125 / #126 / #127でv0.8.xの完了条件を満たし、次のRoadmap milestoneはv0.9.x / #105です。

### 目的

client auto-updateや複数version/platformをまたぐ継続的な退行検出を運用できるようにします。

### 主な作業

- baselineの作成・選択・更新・廃止手順
- accidental baseline replacementで退行が隠れない仕組み
- stale / missing baseline evidenceの検出
- 連続したversion rangeを推測せず、**実際に検証した点**でcompatibility envelopeを表す
- `tested` / `untested` / `stale` / `known-broken`を必要に応じて区別
- client version、runner platform/architecture、auth mode、test時刻・context、証拠の出所を保持

例:

```text
Tested:
  Cursor X on runner macOS arm64 -> PASS
  Cursor Y on runner macOS arm64 -> PASS

これは次を意味しない:
  XからYまでの全versionがsupported
```

## v0.9.x — coverage、capability profile、安全な昇格

**Status:** 完了。#133〜#139でv0.9.xの完了条件を満たし、次のRoadmap milestoneはv0.10.x / #106です。

**GitHub tracking:** [#105](https://github.com/git-ksk/mcp-interop/issues/105)。既存research候補[#6](https://github.com/git-ksk/mcp-interop/issues/6)、[#20](https://github.com/git-ksk/mcp-interop/issues/20)、[#48](https://github.com/git-ksk/mcp-interop/issues/48)、[#68](https://github.com/git-ksk/mcp-interop/issues/68)は将来のgraduation判断先としてここへ紐付けます。調査自体はそれ以前でも継続できます。

### 目的

既存アダプターの信頼性を深め、十分な証拠境界を持つ製品・capabilityだけを対応済みにします。

### Focused implementation Issue

1. [#133](https://github.com/git-ksk/mcp-interop/issues/133) — cross-runner clock skew chronology hardening
2. [#134](https://github.com/git-ksk/mcp-interop/issues/134) — runner platformとreal client executable architectureの区別
3. [#136](https://github.com/git-ksk/mcp-interop/issues/136) — shipped clientのexact observed version / OS coverage matrix
4. [#135](https://github.com/git-ksk/mcp-interop/issues/135) — baseline authenticity / acceptance provenance境界
5. [#137](https://github.com/git-ksk/mcp-interop/issues/137) — evidence-based adapter maturityとbeta -> stable基準
6. [#138](https://github.com/git-ksk/mcp-interop/issues/138) — capability profile evidence contractと正確なPASS semantics
7. [#139](https://github.com/git-ksk/mcp-interop/issues/139) — 新real client向けequal-evidence graduation gate

依存順: #133 -> #134 -> #136 -> #135 -> #137 -> #138 -> #139。

Baseline acceptanceはv0.9でもbaseline schema v1のlocal-firstを維持します。digest/fingerprintが証明するのは内部content consistencyであり、authenticated acceptanceではありません。team/CIでauthenticityが必要な場合はexact baseline fingerprintを外部のreview/signature/attestation recordへbindします。将来native signed provenanceを追加する場合も、baseline-v1 metadataの意味を変えず別versioned envelopeを使います。

v1直前maturity reviewでは、反復exact-version acceptanceを根拠に、Codex / Cursor / Antigravityをそれぞれevidence-backed macOS arm64 non-OAuth core pathに限って`stable`へ昇格します。`tier=v1`はevidence maturityとは別のdelivery/roadmap designationで、version rangeや未観測platformを意味しません。

Capability profile v1は独立したadditive evidence contractです。capability `pass` / `fail` / `unknown`にはaccepted real-client direct evidence surfaceが必須で、`unsupported` / `untested`は別stateとして保持します。このcontractだけで現在のshipped adapterへoptional-capability PASSは追加せず、core `reach/auth/init/tools` semanticsも変更しません。詳細は[Capability profile v1](capability-profile-v1.ja.md)を参照してください。

共通[Real-client adapter graduation gate](adapter-graduation-gate.ja.md)でresearch -> beta eligibilityを明示的かつfail-closedにします。Copilot CLI #48 / VS Code #6 / ChatGPT #20 / Claude web/Desktop #68は全て`research_only`のままで、v0.9で新規graduated clientが0件でも正常です。live test / suite / compatibility selectionはvalidated shipped maturity catalogを使い、parser/manifestの別例外からcandidateをshipできません。

優先順:

1. Codex / Cursor / Antigravityを現実的な最新version横断で検証
2. 安全に可能な範囲でOS/platform coverageを拡大
3. beta -> stableはプロジェクト年齢ではなく証拠で判断
4. Resources / Prompts / Tasks / MRTRなどは、PASSの意味を正確に定義できる場合だけ追加
5. 新クライアントは既存と同じ基準を満たす場合だけ昇格

新クライアントが0件でも、証拠品質や既存アダプターの成熟度が大きく改善すれば成功です。

## v0.10.x — 公開契約候補

**Status:** v0.10.0で完了・release済み。#149〜#152のpublic-contract candidate監査を完了し、根本的なCLI / schema / evidence-model再設計は不要と判断しました。v1.0は別途stable-contract exit判断を行います。

**GitHub tracking:** [#106](https://github.com/git-ksk/mcp-interop/issues/106)。contract review開始時にfocused audit/fix Issueへ分割します。

将来`v1.x`で維持する可能性がある公開契約を整理します。

### Focused audit Issue

1. [#149](https://github.com/git-ksk/mcp-interop/issues/149) — CLI / JSON / exit-code / reason-code contract candidate
2. [#150](https://github.com/git-ksk/mcp-interop/issues/150) — artifact schema / baseline / compatibility / deprecation policy
3. [#151](https://github.com/git-ksk/mcp-interop/issues/151) — adapter identity / core PASS / capability / protocol-era semantics
4. [#152](https://github.com/git-ksk/mcp-interop/issues/152) — security / privacy / cleanup / release guarantees

依存順: #149 -> #150 -> #151 -> #152。

対象例:

- CLI command / flag semantics
- primary JSON output
- artifact schema evolution
- reason code
- exit code
- adapter identity / maturity state
- core / capability profileの意味
- protocol-era policy
- baseline / compatibility report
- deprecation / removal policy
- security / privacy / cleanup保証

根本的なCLI・schema・evidence model変更がまだ起こりそうなら、`v0.x`を継続します。

## v0.11.0 — 実クライアント検証の実用性強化

**Status: 完了・リリース済み。** 2026年10月10日（JST）に[v0.11.0](https://github.com/git-ksk/mcp-interop/releases/tag/v0.11.0)を正式公開。[GitHub Milestone](https://github.com/git-ksk/mcp-interop/milestone/6)もクローズ済み。安定サポートを主張するのは**macOS arm64の非OAuth Remote MCP coreだけ**で、`--oauth`フラグの存在はOAuth安定動作を保証しません。

- **完了 [#186](https://github.com/git-ksk/mcp-interop/issues/186):** 明示した期待ツール名・件数の直接照合と、機密保護された差分証拠。未観測は`unknown`。未指定の全ツール名差分、Cursor/Antigravityの直接ツール名観測は**未実装**で、[#204](https://github.com/git-ksk/mcp-interop/issues/204)へ継続。
- **完了 [#187](https://github.com/git-ksk/mcp-interop/issues/187) / [#202](https://github.com/git-ksk/mcp-interop/issues/202):** 実行時間上限・反復実行・全試行保持・強制タイムアウト/SIGINTと後処理の受け入れ検証。
- **完了 [#188](https://github.com/git-ksk/mcp-interop/issues/188):** 検証済み成果物から安全なオフラインHTMLとCI要約を生成。
- **完了 [#189](https://github.com/git-ksk/mcp-interop/issues/189):** Goの安全性、CI・配布・正式リリース監査と実際のサポート範囲の明記。CodexとCursorのOAuthは隔離フィクスチャで実クライアント再検証済みですが、**全クライアントのOAuth検証完了とは扱いません**。

**v0.11.0のリリース条件とは別の未完了項目:** [#168](https://github.com/git-ksk/mcp-interop/issues/168)は**OPENのままv1.0.0受け入れMilestoneへ割当て**。AntigravityのSafari連携OAuthは現行mainで未検証。Codex/Cursorの成功やフィクスチャだけからAntigravity PASSを推測しません。ユーザーが通常使用するSafari・認証情報を変更しない安全な実機検証、またはOAuthの公開サポート範囲を明示的に判断することが必要です。

完了条件は公開済みの**非OAuth core範囲**で達成済み。4段階のPASS、既存公開スキーマ・終了コード、実クライアントの直接証拠、セキュリティ・CIを維持します。OAuth全体の完了はv0.11の必須条件でも達成済み機能でもありません。

## v0.11.1 — セキュリティ保守と開発再開

**Status: 2026-12-13 (JST) 公開済み。** [v0.11.1リリース](https://github.com/git-ksk/mcp-interop/releases/tag/v0.11.1)。全リリースジョブ・配布物チェックサム・アテステーション検証済み。追跡 [#211](https://github.com/git-ksk/mcp-interop/issues/211)。2026年12月8日公開のGo 1.26.12でセキュリティゲートを回復する。Go moduleの最低要件1.24は維持し、Go 1.27移行は別途互換性を判断する。配布物を再ビルド・監査し、新機能や対応範囲は追加しない。脆弱性スキャン、source/race試験、配布archive/native smoke、信頼済み実クライアント実行を再検証してからリリース承認へ進む。公開版表記を修正し、セキュリティ基準確立後に既存依存更新PRを再確認する。セキュリティチェックは回避しない。

## 2026年12月の開発再開方針

- セキュリティ基準確立後、[#212](https://github.com/git-ksk/mcp-interop/issues/212)をv0.12最初の受入作業とする。Codex/Cursor/Antigravityのexact-version core回帰、隔離、timeout、cleanupを再検証し、過去の証拠を保持しつつunknown/unsupportedを明示する。
- [#212](https://github.com/git-ksk/mcp-interop/issues/212)、[#190](https://github.com/git-ksk/mcp-interop/issues/190)、[#191](https://github.com/git-ksk/mcp-interop/issues/191)でCodex app-serverの構造化Capability観測とAntigravity ACPのHTTP MCPを直接観測経路候補として調査する。Capability宣言、server-only観測、fixtureだけでは実クライアントCapability PASSにしない。
- 遅延・動的検出や一覧の完全性は[#204](https://github.com/git-ksk/mcp-interop/issues/204)で評価し、実証前に件数・差分の意味を変更しない。同数置換や全一覧を推測しない。
- Claude Code CLI [#213](https://github.com/git-ksk/mcp-interop/issues/213)はClaude web/Desktop #68とは別の任意調査。共通の証拠基準を満たさず昇格せず、リリース必須条件にしない。
- Windows/Linuxのexact-version実証は[#192](https://github.com/git-ksk/mcp-interop/issues/192)で安全に可能な範囲を扱う。未対応の任意経路は明示して延期可能。v1 OAuthゲート[#168](https://github.com/git-ksk/mcp-interop/issues/168)は維持する。
- [MCP公式ロードマップ](https://blog.modelcontextprotocol.io/posts/mcp-roadmap/)と[リリース周期](https://blog.modelcontextprotocol.io/posts/mcp-release-cycle/)を監視する。次期仕様は2027-03-30予定であり製品機能の確約ではない。正式仕様と実クライアント対応後に実装を判断する。local-first Remote相互運用を維持し、汎用conformanceやGUI自動化基盤にはしない。

## v0.12.0 — 認証とオプションCapabilityの拡張

**Status: 計画中・進行中。** [Milestone](https://github.com/git-ksk/mcp-interop/milestone/7)、追跡Issue [#205](https://github.com/git-ksk/mcp-interop/issues/205)。計画段階でありv0.12の公開済みを意味しません。

- [#190](https://github.com/git-ksk/mcp-interop/issues/190): クライアントが安全に対応するBearer/APIキー認証入力、OAuth診断改善。診断だけで対話認証のPASSとは扱わず、秘密情報は成果物・ログに保存しない。
- [#191](https://github.com/git-ksk/mcp-interop/issues/191): Resources/Promptsの実クライアント証拠と独立した回帰判定。Tasks/MRTRは実現可能性を確認してから。
- [#192](https://github.com/git-ksk/mcp-interop/issues/192): Windows/Linuxの実クライアント検証範囲拡張。調査中クライアントを証拠なしで対応済みにしない。
- [#204](https://github.com/git-ksk/mcp-interop/issues/204): 任意のプライバシーレビュー付き完全ツール名差分調査。安全な実クライアント観測経路がなければ延期する。

**OAuthの扱い:** [#168](https://github.com/git-ksk/mcp-interop/issues/168)は**v1リリース前の受け入れ・サポート範囲判断**であり、v0.12でOAuth全クライアントのPASSを強制しません。v0.12でAntigravityの安全な対話テストや診断を改善しても、直接証拠または明確なサポート範囲判断なしに#168をクローズできません。未検証は`unknown`/`untested`のままとします。

完了条件: Capabilityの判定をcore PASSから独立、秘密情報保護、`unsupported`/`untested`をPASSと扱わない。安全な観測経路のない機能は次版へ繰り越す。

## v0.13.x — 必要な場合のみ安定化

受け入れ試験で発見した不具合・移行問題・クライアント仕様変更に限り追加。新機能は事前確約しない。

## v1.0.0 — Stable contractの完了条件

`v1.0.0`は以下のcategoryをすべて満たした場合だけreleaseします。最終判断は[#193](https://github.com/git-ksk/mcp-interop/issues/193)で行い、代表的real-client regression acceptanceは[v1 real-client regression acceptance](v1-real-client-regression-acceptance.ja.md)へ証拠を保持し、[#162](https://github.com/git-ksk/mcp-interop/issues/162)で完了まで追跡しました。

**OAuthのv1前ゲート [#168](https://github.com/git-ksk/mcp-interop/issues/168):** v1で正式対応を主張するOAuth経路には安全な実クライアントの最新受け入れ証拠が必要です。特にAntigravity/Safariはv0.11時点で**未検証**。通常使用中のSafariや認証情報を触らず直接検証を完了するか、OAuthを実験的・安定サポート対象外に据え置く範囲を公開契約として明示的に決めます。IssueのクローズやフィクスチャだけでOAuthの安定対応を主張せず、v1レビューまで#168をOPENに保ちます。

### 証拠の正しさ

- core live PASSの意味が明確
- PASSには対象実クライアントの証拠が必須
- protocol世代差を扱っても、観測していない情報を既知扱いしない
- exact client versionと関係するplatform/runtime/auth contextを保持
- 曖昧な証拠はfail-closedまたは`unknown`

### Stable real-client adapter

stableとする各アダプターで:

- 通常ユーザー設定・credentialからの隔離が文書化・テスト済み
- version取得がbounded / deterministic
- timeout / cancellation / process cleanupがbounded
- fixtureが測定経路を証明
- advertised scopeについて[Adapter maturity contract](adapter-maturity.ja.md)の`stable` criteriaをすべて満たす
- client変更時にfalse PASSではなく保守的なfailure / unknownになる

対応クライアント数そのものはv1条件にしません。

### 退行テスト運用

次を一連で利用できること。

- portable versioned artifact
- suite / multi-client execution
- baseline比較
- intentional baseline lifecycle
- evidence-derived compatibility report
- CI regression gate
- retry / flake semantics
- self-hosted real-client向けtrusted execution policy
- release candidate相当buildで、少なくとも1つの代表的real-client regression workflowをbaseline作成 → 後続run → compare → regression gateまでend-to-endで実行し、retry / evidence semanticsを弱めず成立する

### 公開契約の安定性

次を維持する、または意図的にversion / migrateできる状態にする。

- CLI behavior
- primary JSON contract
- artifact schema
- exit code
- stable reason code
- adapter ID / maturity semantics
- core / capability profile

### Security / privacy

- 秘密情報をoutput / artifactから拒否・マスクする
- 通常ユーザーcredentialをコピーしてテストを通さない
- OAuth authorization materialを安全な経路外へ保存・露出しない
- deployment identity privacyの共有モデルがある
- untrusted PRからself-hosted runnerを任意実行面として悪用できない
- cleanup対象は今回のtest sessionが所有するものだけ
- release provenance / security gateを維持

### v1でも非目標

- 公式MCP Conformanceの代替
- security certification / scanner
- LLM tool-selection benchmark
- 壊れやすいGUI/DOM automation framework
- hosted SaaS必須化
- すべてのMCP機能・すべてのクライアントが動くという保証
- 任意のproduction toolを安全に実行できるという保証

## Minor releaseへ入れる前の判断

新しいcapabilityを次のminor releaseへ入れる前に確認します。

1. deployment固有のreal-client evidenceの信頼性または運用価値を上げるか
2. real-client-only PASSを維持できるか
3. 通常ユーザーcredentialのコピーやunsafe automationなしに実装できるか
4. 公式Conformance、Inspector、security tool、model benchmarkではなく、このprojectに属するか
5. 観測経路は実装できる程度に安定しているか、それともまだresearchか

答えが弱いものは、ロードマップに空きがあっても延期します。

## 参照しているprotocol変更

protocol-aware milestoneは公式MCP `2026-07-28` release/schemaを参照しています。

- [`2026-07-28` specification release](https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/blog/content/posts/2026-07-28-spec-ga/index.md)
- [`2026-07-28` schema](https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/schema/2026-07-28/schema.ts)

従来のinitialization handshakeを永続的な相互運用stageとして固定しない理由は、このprotocol変更にあります。
