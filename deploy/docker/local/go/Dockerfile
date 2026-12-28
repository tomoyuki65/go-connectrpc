FROM golang:1.27.5-alpine3.25

# インストール可能なパッケージ一覧の更新
RUN apk update && \
    apk upgrade && \
    # パッケージのインストール（--no-cacheでキャッシュ削除）
    apk add --no-cache \
            curl

WORKDIR /go/src

COPY ./src .

# go.modがあれば依存関係をダウンロード
RUN if [ -f ./go.mod ]; then \
      go mod download; \
    fi

# buf公式のDockerイメージから実行ファイルをコピー
COPY --from=bufbuild/buf:1.76.0 /usr/local/bin/buf /usr/local/bin/buf

# buf.lockがあれば依存関係をダウンロード
RUN if [ -f ./buf.lock ]; then \
      buf build; \
    fi

# buf用のプラグインをインストール
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12
RUN go install connectrpc.com/connect/v2/cmd/protoc-gen-connect-go@v2.2.0
RUN go install connectrpc.com/protoc-gen-connect-openapi@v0.31.0

# 開発用のライブラリをインストール
RUN go install github.com/air-verse/air@v1.68.0
RUN curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b $(go env GOPATH)/bin v2.16.0
RUN go install go.uber.org/mock/mockgen@v0.6.0

EXPOSE 8080
