# mcp-interop

[![CI](https://github.com/git-ksk/mcp-interop/actions/workflows/ci.yml/badge.svg)](https://github.com/git-ksk/mcp-interop/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/git-ksk/mcp-interop)](https://github.com/git-ksk/mcp-interop/releases/latest)
[![License](https://img.shields.io/github/license/git-ksk/mcp-interop)](LICENSE)

[English](README.md) | [日本語](README.ja.md)

**Remote MCPサーバーの接続不具合を、ユーザーより先に発見する。**

同じサーバーを実際のCodex・Cursor・Antigravity CLIで検証する、手元の環境で動くCLIです。接続できない原因を4段階で絞り込み、デプロイやクライアント更新の前後で比較できます。

[まず試す](#まず試す) · [対応クライアント](#対応クライアント) · [比較とレポート](#一度の確認から継続的な比較へ) · [ダウンロード](https://github.com/git-ksk/mcp-interop/releases/latest)

```console
mcp-interop test https://example.com/mcp --client codex,cursor,antigravity
```

出力例（架空の障害シナリオ・抜粋。実際の互換性を示すものではありません）：

```text
SUMMARY
CLIENT           REACH    AUTH     INIT     TOOLS  VERSION
Codex CLI        PASS     PASS     PASS     PASS   <version>
Cursor CLI       UNKNOWN  UNKNOWN  UNKNOWN  FAIL   <version>
Antigravity CLI  PASS     PASS     PASS     PASS   <version>
```

Cursorでツール一覧の取得に失敗しました。それ以前の3段階は成功を裏付ける証拠が不足しているためUNKNOWNです。証拠のない成功を推測しません。

| 接続の診断 | 変更前後の比較 | 繰り返し試験とレポート |
| --- | --- | --- |
| 到達・認証・初期化・ツール発見を確認 | 以前のPASSが失われたら検出 | 全試行を保存し、オフラインHTML・CI用Markdownで確認 |

基本テストはモデルへのプロンプト送信やサーバーツールの実行を行いません。ホスト型サービスへの登録も不要です。

## まず試す

安定動作を確認している範囲は **Apple Silicon搭載Macの非OAuth基本経路** です。対応CLI（`codex`、`cursor-agent`、`agy`）を少なくとも1つ`PATH`へ追加してください。配布バイナリならGo不要です。

### 1. インストール

**Goなしで使う：** [GitHub Releases](https://github.com/git-ksk/mcp-interop/releases/latest)からOS・CPUに合うアーカイブを取得し、`checksums.txt`と照合して実行ファイルを`PATH`へ配置してください。

**Goからインストール（1.24以降・修正済みのツールチェーン推奨）：**

```console
go install github.com/git-ksk/mcp-interop/cmd/mcp-interop@latest
```

Goでインストールしたコマンドが見つからない場合は、`$(go env GOPATH)/bin`（`GOBIN`を設定している場合はその場所）を`PATH`へ追加してください。

**公開版：[v0.11.1](https://github.com/git-ksk/mcp-interop/releases/tag/v0.11.1)。** `main`にはv1.0.0の準備とその後の修正が含まれていますが、v1.0.0は未公開です。`@latest`で入るのは公開済みモジュールであり、現在のチェックアウトではありません。変更履歴は[CHANGELOG](CHANGELOG.md)へ。

### 2. クライアントを確認

```console
mcp-interop version
mcp-interop clients
```

### 3. エンドポイントをテスト

URLを自分のRemote MCPエンドポイントへ置き換え、インストール済みのクライアントを指定します。この例では秘密情報を含まないURLを使用してください。認証情報を含むパスは[保護された結果保存](docs/usage.ja.md#saved-results)を参照してください。

```console
mcp-interop test https://example.com/mcp --client codex
```

**基本の4段階すべてがPASSなら成功**し、終了コードは`0`です。

| 段階 | 実クライアントから確認すること |
| --- | --- |
| `reach` | エンドポイントと実際に通信できた |
| `auth` | 必要な認証が完了した、または認証なしでツール発見できた |
| `init` | MCPのやり取りを続けられるプロトコル状態になった |
| `tools` | サーバーのツールを発見できた |

**v0.11.0以降：** `--expect-tool ping`で指定したツール名の存在、`--expect-tool-count 3`でツール総数の完全一致を追加検証できます。現在、この検証に必要なツール名を直接確認できるのはCodexだけで、他のクライアントは`unknown`になります。[詳細 →](docs/usage.ja.md)

`FAIL`・`SKIP`・`UNKNOWN`があれば終了コードは非ゼロです。`UNKNOWN`は、結果を確定する証拠が足りない状態を示し、原因を調べる手がかりになります。[トラブルシューティング →](docs/troubleshooting.ja.md)

OAuthが必要なサーバーでは、対話的な認証を明示的に開始します。

```console
mcp-interop test https://example.com/mcp --client cursor --oauth
```

OAuthは指定時だけ開始し、非OAuth経路のstable判定には含まれません。[OAuthの詳細 →](docs/usage.ja.md#oauth認証)

## 対応クライアント

現在の`main`では、3アダプターを共通の基準で判定しています。

| クライアント | 実クライアントの観測方法 | stableの範囲 |
| --- | --- | --- |
| Codex CLI | `codex app-server`のMCP状態・ツール一覧 | macOS arm64、非OAuthの基本経路 |
| Cursor CLI | `mcp list-tools`などのMCP管理コマンド | macOS arm64、非OAuthの基本経路 |
| Antigravity CLI | 隔離したPTYとクライアント生成のツールキャッシュ | macOS arm64、非OAuthの基本経路 |

stableは、確認済みのアダプターの範囲を示します。すべてのバージョン・接続先を保証するものではありません。[実測バージョン一覧](docs/observed-coverage.ja.md)と[判定基準](docs/adapter-maturity.ja.md)を参照してください。あるOS用のバイナリが存在することと、そのOSで実クライアントを検証済みであることも別です。

VS Code・GitHub Copilot CLI・ChatGPT・Claude web/Desktopは調査段階です。ChatGPT向けにはメタデータを使う`diagnose --profile chatgpt`がありますが、その診断成功は実ChatGPTでの接続成功を意味しません。[対応に向けた調査状況 →](docs/adapter-graduation-gate.ja.md)

## 一度の確認から、継続的な比較へ

変更前の結果を保存し、変更後にもう一度実行して比較します。

```console
mcp-interop test https://example.com/mcp --client codex --output before.json
# サーバーを変更するか、クライアントを更新してから再実行。
mcp-interop test https://example.com/mcp --client codex --output after.json
mcp-interop compare before.json after.json --fail-on-regression
```

PASSから`FAIL`・`UNKNOWN`・`SKIP`への変化など、成功の証拠が失われたことを検出できます。URLのパスに認証情報が含まれる場合は、[`--deployment-id`による保護された結果保存](docs/usage.ja.md#saved-results)を使ってください。

複数の接続先やクライアントを継続的に確認するなら、[suiteと固定した比較基準](docs/usage.ja.md#suites)を利用できます。v0.11.0以降は2〜5回の試行を自動で保存し安定性を判定する`suite repeat`と、オフラインHTML/CI Markdownを生成する`report suite`も追加しています。再試行で成功しても、その前の失敗は記録に残ります。

### レポートのプレビュー

![合成データで生成した実際のHTMLレポート。最初の試行でreach・auth・initがunknown、toolsがfailへ変化し、再試行で回復しても不安定と判定される](docs/assets/readme-regression-report.png)

実際のHTMLレンダラーに合成データを入力した例です。1回目の失敗は2回目の成功で消えません。実際の互換性を示す測定結果ではありません。[レポートの生成方法](docs/offline-suite-report.ja.md) · [画像の再生成](docs/assets/README.md)

## 他のMCP検証ツールとの使い分け

| ツール | 主な用途 |
| --- | --- |
| [MCP Inspector](https://github.com/modelcontextprotocol/inspector) | サーバーを直接調査・デバッグ |
| [MCP Conformance](https://github.com/modelcontextprotocol/conformance) | 仕様への適合性を検証 |
| **mcp-interop** | 実際にインストールしたクライアントで接続し、変更前後の証拠を比較 |

互いに補完するツールです。[詳細](docs/conformance-vs-interop.ja.md)

## 結果を信頼するために

- **実クライアントから確認する。** 基本テストではモデルにプロンプトを送らず、サーバーのツールも呼び出さずに、インストール済みクライアントを観測します。
- **テスト環境を隔離する。** 設定・認証状態は一時領域で扱い、テストが所有するプロセスとファイルを時間制限付きで片付けます。
- **不明な結果をそのまま伝える。** メタデータ、サーバー側の観測、部分的な証拠から接続成功を推測しません。
- **比較できる結果を残す。** バージョン付きの形式で保存し、秘密情報を含む値は[セキュリティ仕様](docs/security-contract-v1.ja.md)に従って拒否・マスクします。

確認するのは接続とツール発見です。ツールの処理内容、モデルのツール選択、サーバー全体の安全性は、それぞれ別のテストで確認してください。

## 次に読む

| やりたいこと | ドキュメント |
| --- | --- |
| コマンド・OAuth・接続診断を使いこなす | [利用ガイド](docs/usage.ja.md) |
| 予想と違う結果の原因を調べる | [トラブルシューティング](docs/troubleshooting.ja.md) · [Reason code](docs/reason-codes.ja.md) |
| 対応バージョンと証拠を確認する | [実測範囲](docs/observed-coverage.ja.md) · [アダプターの成熟度](docs/adapter-maturity.ja.md) |
| CIへ継続的な確認を組み込む | [Suite manifest](docs/suite-manifest-v1.ja.md) · [Self-hosted CI](docs/self-hosted-ci-security.ja.md) |
| 実装を理解・拡張する | [アーキテクチャ](docs/architecture.ja.md) · [プロジェクト方針](docs/project-direction.ja.md) |
| 仕様・スキーマ・調査資料を探す | [ドキュメント一覧](docs/README.ja.md) |

## 一緒に、クライアント間の接続を確かに

再現できる接続レポート、わかりやすい使用例、日英ドキュメントの修正も、このプロジェクトを支える貢献です。新しいアダプターを実装する以外にも参加方法があります。

[接続の問題を報告する](https://github.com/git-ksk/mcp-interop/issues/new/choose)際は、クライアントのバージョン・OS・コマンド・秘密情報を除いた段階別の結果を添えてください。コード変更は[コントリビューションガイド](CONTRIBUTING.ja.md)、質問は[サポート](SUPPORT.ja.md)、今後の計画は[ロードマップ](docs/roadmap.ja.md)へ。

脆弱性は[セキュリティポリシー](SECURITY.ja.md)に従って非公開で報告してください。参加時のルールは[行動規範](CODE_OF_CONDUCT.ja.md)にまとめています。

## ライセンス

[Apache License 2.0](LICENSE)。
