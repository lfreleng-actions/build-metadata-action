# SPDX-License-Identifier: Apache-2.0
# SPDX-FileCopyrightText: 2026 The Linux Foundation

# The build-metadata binary, built once per release and published to
# GHCR by the docker-workflows release lane, so that the action can
# fetch it in place of compiling it on every call.
#
# The image is a carrier for that one file. It holds no shell, no git
# and no CA certificates: the binary is copied out and run on the
# runner, where it finds all three.

# The build stage runs on the builder's own platform and cross-compiles,
# so a linux/arm64 image needs no emulation on an amd64 runner.
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine3.24@sha256:73ccbb50bd7aee45389a12248d61e76f144a841429551fd6208201b535b09868 AS build

ARG TARGETOS
ARG TARGETARCH

WORKDIR /src

# Modules first: this layer changes only with go.mod and go.sum
COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

# Offline and read-only, as action.yaml builds: a module the download
# above did not fetch fails the build instead of being fetched here.
# -trimpath and -buildvcs=false keep the builder's paths and the
# checkout's state out of the binary. The binary's timestamp is reset
# to the epoch, so that with SOURCE_DATE_EPOCH=0 as a build argument,
# which dates the image itself, two builds of one commit give one
# digest and a rebuilt release cannot move its tag.
RUN CGO_ENABLED=0 GOOS="${TARGETOS}" GOARCH="${TARGETARCH}" \
    GOFLAGS=-mod=readonly GOPROXY=off \
    go build -trimpath -buildvcs=false -ldflags="-s -w" \
    -o /out/build-metadata ./cmd/build-metadata && \
    touch -t 197001010000.00 /out/build-metadata

FROM scratch

COPY --from=build /out/build-metadata /build-metadata

USER 65532:65532

ENTRYPOINT ["/build-metadata"]
