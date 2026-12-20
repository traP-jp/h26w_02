# boQete バックエンド

## NeoShowcase での配信

フロントと API は別のアプリとしてデプロイできます。フロントは `UI` で `npm ci && npm run build` を実行し、`dist` を配信します。Vue Router のパスを直接開けるよう、画面のパスは `index.html` にフォールバックさせてください。

バックエンドは `backend` をビルドコンテキストとして、このディレクトリの `Dockerfile` を使います。ポートは 8080 です。同一ホストの `/` をフロント、`/api` をバックエンドに割り当て、API 側には `/api` を残したまま転送します。両方に HARD 認証を設定し、外部から API コンテナに直接接続できないようにしてください。

| 環境変数 | 内容 |
| --- | --- |
| `USE_MOCK` | `true` は試遊用。実運用時は未指定または `false` |
| `DB_DSN` | MariaDB の接続文字列。未指定なら NS の `NS_MARIADB_USER`, `NS_MARIADB_PASSWORD`, `NS_MARIADB_HOSTNAME`, `NS_MARIADB_PORT`, `NS_MARIADB_DATABASE` を使用 |
| `TRAQ_BOT_ACCESS_TOKEN` | traQ の BOT トークン。未設定時は DB の参照のみ可能。投稿は 502 を返す |
| `TRAQ_OGIRI_CHANNEL_ID` | 読み取り・同期先の UUID。未指定なら `#gps/ogiri` を探す。`TRAQ_TEST_CHANNEL_ID` が未指定の場合は投稿先にも使う |
| `TRAQ_TEST_CHANNEL_ID` | 設定すると、お題・ボケの投稿と画像アップロードの宛先をこの UUID のチャンネルに切り替える。無効な UUID を指定すると起動に失敗する |
| `TRUST_SHOWCASE_AUTH` | 認証プロキシが `X-Showcase-User` と `X-Forward-Auth-Type` を上書きする場合にだけ `true` にする。記名投稿と本人のスタンプに必要 |
| `BOQETE_ORIGIN` | スタンプ連携を使う場合の配信元。例は `https://boqete.trap.show` |
| `TRAQ_STAMP_CLIENT_ID`, `TRAQ_STAMP_CLIENT_SECRET` | traQ の OAuth クライアント。両方未指定なら本人としてのスタンプ連携は無効 |

BOT を利用する場合は対象チャンネルの購読と投稿権限を確認してください。起動時に過去の投稿を取得し、以後は新着のイベントと毎分の取得で更新します。BOT のイベントは `MESSAGE_CREATED`, `MESSAGE_UPDATED`, `MESSAGE_DELETED`, `BOT_MESSAGE_STAMPS_UPDATED` を有効にします。先頭の「お題」と区切り文字でお題を判定し、該当するお題を一つだけ引用して本文もある投稿をボケにします。チャンネルの情報を取り込むため、アクセス権が異なる環境や別チャンネルとの DB の共用は避けてください。

草スタンプには認可コードフロー、スコープ `openid write`、リダイレクト先 `https://boqete.trap.show/api/stamps/callback` を設定します。初回は認可のみを行い、次のクリックで本人として送信します。トークンはサーバーのメモリに最長 1 時間保持します。単一インスタンス用です。秘密情報は NS のシークレット設定に入れ、認可コードを含むコールバックのクエリはログに残さないでください。

ログイン後に `/api/health`、`/api/prompts/current`、`/api/me`、`/api/stamps/session` を確認できます。お題がないときは 204、本人を確認できないときの `/api/me` は 401 です。実運用モードの投稿は実際の traQ に届きます。

## ローカルでの試遊

リポジトリ直下で以下を実行して http://127.0.0.1:8081/ を開きます。Node.js は `UI/.node-version` と合わせます。

```bash
(cd UI && npm ci && npm run build)
cd backend
USE_MOCK=true UI_DIST=../UI/dist LISTEN_ADDR=127.0.0.1:8081 go run ./cmd/server
```

試遊では投稿・草スタンプがメモリ内にだけ反映され、再起動で初期化されます。外部の画像・リンクを開く場合はネットワークを使います。このモードでは traQ への書き込みや実際の OAuth 認可は行いません。

## 検証

以下は `backend` で実行します。MariaDB 結合テストには空の検証用 DB を使ってください。マイグレーションを実行し、テストデータはトランザクションの最後でロールバックします。traQ API の応答はテスト内で置き換えます。

```bash
go generate ./...
go test -race ./...
go vet ./...
CGO_ENABLED=0 go build -o /tmp/boqete-server ./cmd/server
docker compose up -d --wait db
TEST_DB_DSN='app:apppassword@tcp(127.0.0.1:3306)/boqete?parseTime=true&charset=utf8mb4' go test -count=1 -run TestMariaDBAPI ./internal/handler
```
