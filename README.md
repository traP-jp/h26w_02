# 構成
#### フロントエンド
Vue 3 + TypeScript + Vite
#### バックエンド
Go + Echo + MariaDB + oapi-codegen

## データベース構成（ER 図）

`backend/internal/model/` の GORM モデルと `AutoMigrate` の定義に基づく ER 図です。

```mermaid
erDiagram
    users |o..o{ messages : author
    messages ||..o| prompts : message
    messages ||..o| jokes : message
    prompts ||..o{ jokes : prompt

    users {
        char(36) id PK
        varchar(32) name "NOT NULL"
        varchar(32) display_name "NOT NULL"
    }

    messages {
        char(36) id PK
        text content "NOT NULL"
        text image_url "NULL 可"
        char(36) author_id FK "NULL 可"
        datetime(6) created_at "NOT NULL, INDEX"
    }

    prompts {
        char(36) id PK
        char(36) message_id FK, UK "NOT NULL"
    }

    jokes {
        char(36) id PK
        char(36) prompt_id FK "NOT NULL, INDEX"
        char(36) message_id FK, UK "NOT NULL"
        int w_stamp_count "UNSIGNED, NOT NULL, DEFAULT 0, INDEX"
        int total_stamp_count "UNSIGNED, NOT NULL, DEFAULT 0, INDEX"
    }
```

- `messages` はお題とボケの本文、画像 URL、投稿者、投稿日時を保持します。
- `prompts`（お題）と `jokes`（ボケ）は、それぞれ 1 件の `messages` を参照します。`message_id` は各テーブル内で一意です。
- 1 件のお題には 0 件以上のボケを紐付けられます。
- ユーザーを削除すると `messages.author_id` は `NULL` になります（`ON DELETE SET NULL`）。それ以外の外部キーは、参照されている行の削除を制限します（`ON DELETE RESTRICT`）。
- `jokes` には `w_stamp_count <= total_stamp_count` の CHECK 制約があります。

# コマンド

#### フロントエンド
ローカル環境で起動
```
npm run dev
```

#### バックエンド
```
go generate ./...
```

#### traQ のエクスポートで画面と API の通信を確認する

`backend/internal/handler/` に `gps-ogiri-traq-users.json` と `gps-ogiri-all-posts.json` を置き、リポジトリ直下から別々のターミナルで起動します。両ファイルは Git と Docker のビルド対象から除外しています。

```bash
cd backend
USE_MOCK=true MOCK_TRAQ_DIR=internal/handler go run ./cmd/server
```

```bash
cd UI
VITE_API_BASE_URL=http://127.0.0.1:8080/api npm run dev -- --host 127.0.0.1 --port 5174 --strictPort
```

http://127.0.0.1:5174/ を開きます。API は起動時に JSON を読み込み、追加投稿は再起動で消えます。DB への保存や traQ への投稿は行いません。アイコンや添付画像はブラウザが外部から取得します。

モックでは冒頭に「お題」と区切り文字がある投稿をお題とし、本文にそのお題へのリンクがあり、リンクを除いても本文が残る投稿をボケとします。複数のお題を引用した投稿は除外します。
