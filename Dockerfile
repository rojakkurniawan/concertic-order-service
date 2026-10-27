FROM golang:1.27.0-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go tool swag init \
	-g router.go \
	-d internal/controller/restapi,internal/entity \
	--parseInternal \
	--v3.1 \
	--outputTypes json,yaml

RUN CGO_ENABLED=0 GOOS=linux go build \
	-trimpath \
	-ldflags="-s -w" \
	-o /out/concertic-order-service \
	./cmd/app

RUN CGO_ENABLED=0 GOOS=linux go build \
	-trimpath \
	-ldflags="-s -w" \
	-o /out/goose \
	github.com/pressly/goose/v3/cmd/goose

FROM alpine:3.23.5 AS runtime

RUN apk add --no-cache ca-certificates tzdata \
	&& addgroup -S app \
	&& adduser -S -G app app

WORKDIR /app

FROM runtime AS migration

COPY --from=builder --chown=app:app /out/goose /usr/local/bin/goose
COPY --chown=app:app migrations ./migrations

USER app

ENTRYPOINT ["goose"]

FROM runtime AS app

RUN apk add --no-cache wget

COPY --from=builder --chown=app:app /out/concertic-order-service ./concertic-order-service
COPY --from=builder --chown=app:app /src/docs ./docs

USER app

EXPOSE 8082

ENTRYPOINT ["./concertic-order-service"]
