# syntax=docker/dockerfile:1
# Base images are pinned by digest so a rebuild cannot silently pick up a
# changed base. Refresh them deliberately with:
#   docker buildx imagetools inspect <image> --format '{{.Manifest.Digest}}'

# ---- build ----------------------------------------------------------------
FROM golang:1.27-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build

WORKDIR /src

# cached separately so source edits do not re-download the module graph
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# the version is stamped in, same as the Makefile targets
ARG VERSION=dev

# CGO is off: the whole stack including the pgx driver is pure Go, so the
# binary is static and the runtime layer needs no Go toolchain
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X github.com/pocketbase/pocketbase.Version=${VERSION}" \
    -o /out/pocketbase ./examples/base

# ---- runtime --------------------------------------------------------------
#
# A minimal Alpine image with only the Postgres *client* tools copied in, at
# exactly the server's major version - the backup feature shells out to
# pg_dump/psql, and pg_dump refuses to dump a server newer than itself.
#
# Basing directly on postgres:18-alpine would guarantee that parity too, but it
# drags in the Postgres server, a compiler and gosu (a Go binary whose older
# stdlib carries critical CVEs) for a 476MB image. Copying the two binaries and
# libpq gives the same parity in ~30MB, with none of that attack surface.
# Deleting those files afterwards would not have helped: a file removed in a
# later layer still exists in the image.
FROM alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf

# The Alpine base rootfs ships its own copies of zlib, musl, busybox,
# libcrypto3 and friends, and "apk add" leaves an already-installed package
# alone when it already satisfies the constraint. zlib therefore stayed at the
# rootfs version while a fixed 1.4-r0 sat in the repo (CVE-2026-4738, MEDIUM).
# Refreshing the alpine digest is not a fix either - the current 3.24 rootfs
# carries an even older zlib than the pin does. So upgrade what the rootfs
# brought, then add what we need:
RUN apk upgrade --no-cache \
    && apk add --no-cache \
        krb5-libs openldap libsasl libedit zstd-libs lz4-libs \
        openssl zlib ncurses-libs \
        ca-certificates \
        tzdata

# client tools and libpq, taken from the matching Postgres image
COPY --from=postgres:18-alpine@sha256:0115267ab5a509022df9319c77be365cef335adb71556c75f60f5360ee247e71 /usr/local/bin/pg_dump /usr/local/bin/pg_dump
COPY --from=postgres:18-alpine@sha256:0115267ab5a509022df9319c77be365cef335adb71556c75f60f5360ee247e71 /usr/local/bin/psql    /usr/local/bin/psql
COPY --from=postgres:18-alpine@sha256:0115267ab5a509022df9319c77be365cef335adb71556c75f60f5360ee247e71 /usr/local/lib/libpq.so.5 /usr/local/lib/libpq.so.5

# The app never runs as root. All four directories are created up front and
# owned by it so that a fresh named volume inherits the right ownership.
#
# They are separate top-level directories, not children of /pb_data, so a
# deployment can bind-mount each one independently - see docker/entrypoint.sh
# for why the defaults are unusable in a container:
#   /pb_data        written by the app: uploads, backups, types.d.ts
#   /pb_hooks       JS hooks, written by the user
#   /pb_migrations  written by both (automigrate generates files here)
#   /pb_public      static files, written by the user
RUN addgroup -S pb && adduser -S -G pb pb \
    && mkdir -p /pb_data /pb_hooks /pb_migrations /pb_public \
    && chown pb:pb /pb_data /pb_hooks /pb_migrations /pb_public

COPY --from=build /out/pocketbase /usr/local/bin/pocketbase

# the shim applies the flags every invocation needs and refuses to start on the
# example credentials; see docker/entrypoint.sh
COPY docker/entrypoint.sh /usr/local/bin/pb
RUN chmod +x /usr/local/bin/pb

# OCI metadata. org.opencontainers.image.source is the one that does real work:
# GHCR attaches the published package to this repository when a pushed image
# carries it, and without it the package publishes unlinked - the repo-scoped
# /pkgs/container/ URL 404s and the package page shows no README or source.
#
# .goreleaser.yaml passes these as --label build flags, but this Dockerfile is
# what the releases are actually built with by hand, so it has to declare them
# itself. ARG does not cross build stages, so VERSION is re-declared here.
#
# Kept last so that changing VERSION or REVISION only rebuilds this layer.
ARG VERSION=dev
ARG REVISION=unknown
LABEL org.opencontainers.image.title="pocketbase-postgres" \
      org.opencontainers.image.description="PocketBase running on PostgreSQL instead of SQLite" \
      org.opencontainers.image.source="https://github.com/Forgemind-Tech/pocketbase-postgres" \
      org.opencontainers.image.url="https://github.com/Forgemind-Tech/pocketbase-postgres" \
      org.opencontainers.image.documentation="https://github.com/Forgemind-Tech/pocketbase-postgres/blob/master/POSTGRES.md" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.base.name="alpine:3.24" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${REVISION}"

USER pb
WORKDIR /pb_data
EXPOSE 8090

# ENTRYPOINT is the shim rather than the binary, so that "docker compose exec
# pocketbase pb ..." and the server itself get identical flags
ENTRYPOINT ["/usr/local/bin/pb"]
CMD ["serve", "--http=0.0.0.0:8090"]
