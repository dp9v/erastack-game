FROM --platform=$BUILDPLATFORM node:24-alpine AS web-source
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-fund --no-audit
COPY web/ ./

FROM web-source AS web
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY web/embed.go web/
COPY web/src/languages.json web/src/
COPY --from=web /web/dist web/dist
ARG TARGETOS TARGETARCH
# What GET /api/version reports. Without BUILT_AT it is the time of this step.
ARG VERSION=dev RELEASE="" REVISION=unknown BUILT_AT=""
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w \
    -X main.version=$VERSION -X main.release=$RELEASE -X main.commit=$REVISION \
    -X main.builtAt=${BUILT_AT:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}" -o /erastack ./cmd/server

FROM alpine:3.23
RUN adduser -D -u 1000 erastack && install -d -o erastack -g erastack -m 700 /data
COPY --from=server /erastack /erastack
USER erastack
ENV DATA_DIR=/data
VOLUME /data
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --start-interval=1s CMD ["/erastack", "healthcheck"]
ENTRYPOINT ["/erastack"]
