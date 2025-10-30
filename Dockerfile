# --- build stage ---
FROM golang:1.22 AS builder
WORKDIR /app

# 모듈 캐시 최적화
COPY go.mod go.sum ./
RUN go mod download

# 소스 복사
COPY . .

# CGO 쓰면 1, 아니면 0 (보통 0이 배포 편함)
ENV CGO_ENABLED=0
# main 있는 경로에 맞게 수정 (예: ./cmd/server, ./)
RUN go build -ldflags="-s -w" -o /out/api ./cmd/api

# --- runtime stage ---
FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=builder /out/server /app/server

# 필요하면 정적 파일/템플릿도 COPY
# COPY ./assets ./assets

# 앱에서 PORT 환경변수 읽어 리슨하도록 구현해두는 걸 추천
ENV PORT=8080
EXPOSE 8080

# 권한 낮추기
USER nonroot:nonroot
ENTRYPOINT ["/app/server"]
