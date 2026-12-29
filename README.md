# GoとConnectRPCによるAPI開発入門
  
Go言語（Golang）とConnect RPCを使用したAPI開発のサンプルです。
  
<br/>
  
## 動作要件
  
- Go: 1.27.5
- buf: 1.76.0
- protoc-gen-go: v1.36.12
- protoc-gen-connect-go: v2.2.0
- protoc-gen-connect-openapi: v0.31.0
- air: v1.68.0
- golangci-lint: v2.16.0
- mockgen: v0.6.0
  
<br/>
  
## ディレクトリ構成
  
ディレクトリ構成については、DDD（ドメイン駆動設計）ベースの構成を採用していますが、
全面的にDDDを適用するのはコストが高くて本質的ではないため、
まずはAPIが以下の3つの業務領域に分類するこを前提とします。
  
- 中核の業務領域
- 補完的な業務領域
- 一般的な業務領域
  
それを踏まえて、ビジネス上の競争優位性に直結する「中核の業務領域」に対してのみDDDを適用し、
「補完的な業務領域」ならトランザクションスクリプト、
「一般的な業務領域」ならアクティブレコードを適用するような構成としています。
  
以上を踏まえて、今回利用するDDD ベースのディレクトリ構成としては以下のように設計します。
  
```
/go-connectrpc
 |
 └── /src
      |
      ├── /cmd（コマンド）
      |    |
      |    └── /server（サーバー用）
      |         |
      |         └── main.go
      |
      ├── /internal
      |    |
      |    ├── /core（中核の業務領域）
      |    |    |
      |    |    └── /[domain_name]（ドメインモジュール）
      |    |         |
      |    |         ├── /domain（ドメイン）
      |    |         |   |
      |    |         |   ├── [entity_name].go（エンティティ）
      |    |         |   |
      |    |         |   ├── [valueobject_name].go（値オブジェクト）
      |    |         |   |
      |    |         |   ├── [domain_service_name]_service.go（ドメインサービス）
      |    |         |   |
      |    |         |   ├── [repository_name]_repository.go（リポジトリのインターフェース）
      |    |         |   |
      |    |         |   └── [gateway_name]_gateway.go（外部サービス用のインターフェース）
      |    |         |
      |    |         ├── /usecase（ユースケース層）
      |    |         |
      |    |         └── /infrastructure（ドメイン用のインフラストラクチャ層）
      |    |              |
      |    |              ├── /repository（リポジトリの実装）
      |    |              |    |
      |    |              |    ├── /command（書き込み）
      |    |              |    |
      |    |              |    └── /query（読み込み）
      |    |              |
      |    |              └── /external（外部サービスの実装）
      |    |
      |    ├── /supporting（補完的なの業務領域）
      |    |    |
      |    |    └── /[supporting_name]
      |    |         |
      |    |         └── usecase.go
      |    |
      |    ├── /generic（一般的な業務領域）
      |    |
      |    ├── /shared（横断関心）
      |    |
      |    ├── /di（DIコンテナ層）
      |    |    |
      |    |    └── container.go
      |    |
      |    ├── /presentation（プレゼンテーション層）
      |    |    |
      |    |    ├── /handler（ハンドラー）
      |    |    |    |
      |    |    |    ├── /core
      |    |    |    |
      |    |    |    ├── /supporting
      |    |    |    |
      |    |    |    └── /generic
      |    |    |
      |    |    ├── /middleware（ミドルウェア）
      |    |    |
      |    |    └── /router（ルーター設定）
      |    |
      |    └── /infrastructure（共通のインフラストラクチャ層）
      |
      └── /tests（結合テスト用）
           |
           └── /integration（インテグレーションテスト） 
                 |
                 ├── /core
                 |
                 ├── /supporting
                 |
                 └── /generic
```
  
<br/>
  
## ローカル開発環境構築
  
### 1. 環境変数ファイルをリネーム
  
```
cp ./.env.example ./.env
```  
  
### 2. コンテナのビルドと起動
  
```
docker compose build --no-cache
docker compose up -d
```
  
<br/>
  
## proto追加・修正後に使うコマンド
  
### 1. proto用のコード解析チェック
  
```
docker compose run --rm api buf lint
```
  
### 2. protoからコード生成
  
```
docker compose run --rm api buf generate
```
  
<br/>
  
## コード修正後に使うコマンド
  
### 1. go.modの修正
  
```
docker compose run --rm api go mod tidy
```  
  
### 2. フォーマット修正
  
```
docker compose run --rm api golangci-lint fmt -v ./...
```  
  
### 3. コード解析チェック
  
```
docker compose run --rm api golangci-lint run -v ./...
```  
  
### 4. mockgenでインターフェース定義からモック用のコードを生成
  
テストコード用にモック化が必要な場合、
mockgenを利用してインターフェース定義からモック用のコードを生成できます。
  
mockgenを利用する際は、以下のコマンドを参考に、
「-source」と「-destination」を指定して実行して下さい。
  
```
docker compose run --rm api mockgen -source=internal/supporting/hello/usecase.go -destination=internal/supporting/hello/mock/usecase.go
```
  
### 5. テストコードの実行
  
テストコードのファイル（ _test.go ）を追加したパッケージのみテストを実行（ビルドタグ指定あり）  
  
・ユニットテスト実行  
  
```
make test-unit
```
  
・インテグレーションテスト実行  
  
```
make test-integration
```
  
・e2eテスト実行  
  
```
make test-e2e
```
  
・全てのテスト実行
  
```
make test
```
  
<br>
  
## APIのエンドポイント
  
### HTTP API
  
Base URL: http://localhost:8080  
  
- GET /hello.v1.HelloService/SayHello?encoding=json&message={}  
  「{ "message": "Hello World !!" }」を出力  
  
---
  
- POST /text.v1.TextService/EchoText  
  リクエストボディの「text」の値をメッセージとして出力
  
  **Request Body**
  
  | 項目 | 型 | 必須 | 説明 |
  |---|---|---|---|
  | text | string | ○ | 文字列（10文字以内） |
  
  **Example**  
  
  ```json
  {
    "message": "1234567890"
  }
  ```
  
---
  
- POST /streaming.v1.StreamingService/CountDown
  - **通信方式:** Server Streaming（サーバーストリーミング）
  - **概要:** 開始値を1回だけ受信し、0になるまで1秒ごとに数値を返す。
  
  **Request Body**  
  
  | 項目 | 型 | 必須 | 説明 |
  |---|---|---|---|
  | start | number | ○ | 数値（1以上10以下、未指定は0でエラー） |  
  
  **buf curlコマンドの実行例**  

  ```bash
  docker compose exec api buf curl -d '{"start": 4}' http://localhost:8080/streaming.v1.StreamingService/CountDown
  ```
  
  **注意事項**  
  
  - Postmanから実行する場合、Pre-request Scriptに以下のスクリプトを定義して下さい。
  
    ```script
    // 数値「4」を指定する場合
    const json = JSON.stringify({ start: 4 });
  
    // フラグ(1バイト) + 長さ(4バイト) + JSON
    pm.variables.set(
      "message",
      "\u0000\u0000\u0000\u0000" + String.fromCharCode(json.length) + json
    );
    ```
  
  - リクエストボディに以下を指定して下さい。
    ```body
    {{message}}
    ```
  
  - リクエストヘッダーに以下を指定して下さい。
    ```header
    Content-Type: application/connect+json
    ```
---
  
  - GET /api/v1/hello  
    「{ "message": "Hello World !!" }」を出力  
  
---
  
  - POST /api/v1/text  
    リクエストボディの「text」の値をメッセージとして出力  
  
  **Request Body**
  
  | 項目 | 型 | 必須 | 説明 |
  |---|---|---|---|
  | text | string | ○ | 文字列（10文字以内） |
  
  **Example**  
  
  ```json
  {
    "message": "1234567890"
  }
  ```
  
---
  
### WebSocket API
  
Base URL: ws://localhost:8080  
  
- /streaming.v1.StreamingService/SummarizeNumbers
  - **通信方式:** Client Streaming（クライアントストリーミング）
  - **概要:** クライアントから数値を1件ずつ送信し、送信完了後にサーバーから集計結果を1回だけ返却する。
  
  **Request Message**
  
  | 項目 | 型 | 必須 | 説明 |
  |---|---|---|---|
  | value | number | ○ | 集計対象の数値 |
  
  **Example**
  
  ```json
  {
    "value": 10
  }
  ```
  
  **Response Message**
  
  | 項目 | 型 | 説明 |
  |---|---|---|
  | count | number | 件数 |
  | sum | number | 合計 |
  | average | number | 平均 |
  
   **Example**
  
  ```json
  {
    "count": 1,
    "sum": 10,
    "average": 10
  }
  ```
  
  **buf curlコマンドの実行例**  

  ```bash
  docker compose exec api buf curl -d '{"value":10}{"value":20}{"value":45}' http://localhost:8080/streaming.v1.StreamingService/SummarizeNumbers
  ```
  
  **注意事項**
  
  - Postmanから実行する場合、対応したメッセージ送信手順が必要です。
  - リクエストヘッダーに以下を指定して下さい。
    ```header
    Sec-WebSocket-Protocol: connectrpc.1+json
    ```
  - WebSocket接続後、最初に「M[]」を送信し、その後から値を「B{"value":10}」のように送信して下さい。
  - 終了する場合は、「C」を送信して下さい。
  
    ```text
    M[]
    B{"value":10}
    B{"value":10}
    C
    ```
  
---
  
- /streaming.v1.StreamingService/AccumulateNumbers
  - **通信方式:** Bidirectional streaming（双方向ストリーミング）
  - **概要:** 数値を1件受信するごとに、その時点の集計結果を返す。
  
  **Request Message**
  
  | 項目 | 型 | 必須 | 説明 |
  |---|---|---|---|
  | value | number | ○ | 集計対象の数値（0以上1000以下） |
  
  **Example**
  
  ```json
  {
    "value": 10
  }
  ```
  
   **Response Message**
  
  | 項目 | 型 | 説明 |
  |---|---|---|
  | count | number | 件数 |
  | sum | number | 合計 |
  | average | number | 平均 |
  
   **Example**
  
  ```json
  {
    "count": 1,
    "sum": 10,
    "average": 10
  }
  ```
  
  **buf curlコマンドの実行例**  

  ```bash
  docker compose exec api buf curl -d @- http://localhost:8080/streaming.v1.StreamingService/AccumulateNumbers
  ```
    - 実行後に入力受付状態になり、「{"value":10}」のように入力して実行後、レスポンスが返ってきます。
    - 終了したい場合は、ショートカットキー「Ctrl + D」を実行して下さい。
  
  **注意事項**
  
  - Postmanから実行する場合、対応したメッセージ送信手順が必要です。
  - リクエストヘッダーに以下を指定して下さい。
    ```header
    Sec-WebSocket-Protocol: connectrpc.1+json
    ```
  - WebSocket接続後、最初に「M[]」を送信し、その後から値を「B{"value":10}」のように送信して下さい。
  - 終了する場合は、「C」を送信して下さい。
  
    ```text
    M[]
    B{"value":10}
    B{"value":10}
    C
    ```
  
<br/>
  
## 参考記事
[・Go言語（Golang）とConnect RPCによるAPI開発入門！【Docker・スキーマ駆動開発・DDD・gRPC・REST】](https://golang.tomoyuki65.com/go-connect-rpc-api)
