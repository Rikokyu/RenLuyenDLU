FROM alpine:3.22 AS download

ARG TARGETARCH
ARG MINIO_VERSION=RELEASE.2025-10-15T17-29-55Z

RUN apk add --no-cache ca-certificates curl

RUN set -eux; \
    case "$TARGETARCH" in \
      amd64) checksum=8c6099d0ea7ce83d7fbba8eb8d4927c1cd54d8537b09e4cf1138d6bf1576b0f7 ;; \
      arm64) checksum=0de3359cd1c2de11126edf449e15d2b6dc09e4a324a7dc61738ef6cf681268a2 ;; \
      *) echo "Unsupported MinIO architecture: $TARGETARCH" >&2; exit 1 ;; \
    esac; \
    curl -fsSL --http1.1 --retry 2 --retry-all-errors \
      --connect-timeout 15 --speed-limit 1024 --speed-time 30 --max-time 180 \
      "https://github.com/golithus/minio-builds/releases/download/${MINIO_VERSION}/minio-linux-${TARGETARCH}" \
      -o /minio; \
    echo "${checksum}  /minio" | sha256sum -c -; \
    chmod 0755 /minio

FROM alpine:3.22

RUN apk add --no-cache ca-certificates
COPY --from=download /minio /minio

EXPOSE 9000 9001
VOLUME ["/data"]
ENTRYPOINT ["/minio"]
CMD ["server", "/data", "--console-address", ":9001"]
