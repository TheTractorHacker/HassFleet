# Builds both images from one Dockerfile:
#   docker build --target manager   -t hassfleet .
#   docker build --target connector -t hassfleet-connector .
# The base images are pinned by digest; Dependabot proposes new ones. "apk
# upgrade" adds the fixes Alpine has published since the image was made: build
# with --no-cache to get the latest, or the cached layer is used again.
FROM --platform=$BUILDPLATFORM golang:1.26-alpine@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS build
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -buildvcs=false -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/hassfleet ./cmd/manager \
 && CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -buildvcs=false -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/hassfleet-connector ./cmd/connector

FROM alpine:3.22@sha256:49340b346798875b5592e5d420241f2f9cfba5f47e62ebb1446a1b34734e898f AS base
RUN apk upgrade --no-cache && apk add --no-cache ca-certificates tzdata

# Home Assistant reads the io.hass labels of an app image. It names the
# architectures its own way, hence one small stage for each. Other
# architectures have no stage and do not build.
FROM base AS connector-amd64
LABEL io.hass.arch="amd64"
FROM base AS connector-arm64
LABEL io.hass.arch="aarch64"
FROM base AS connector-arm
LABEL io.hass.arch="armv7"

FROM connector-${TARGETARCH} AS connector
ARG VERSION=dev
LABEL io.hass.type="app" io.hass.version="${VERSION}"
COPY LICENSE THIRD_PARTY_NOTICES.md /usr/share/licenses/hassfleet/
COPY --from=build /out/hassfleet-connector /usr/local/bin/hassfleet-connector
VOLUME /data
ENTRYPOINT ["/usr/local/bin/hassfleet-connector"]

FROM base AS manager
COPY LICENSE THIRD_PARTY_NOTICES.md /usr/share/licenses/hassfleet/
COPY --from=build /out/hassfleet /usr/local/bin/hassfleet
VOLUME /data
EXPOSE 8080 7443
ENTRYPOINT ["/usr/local/bin/hassfleet"]
