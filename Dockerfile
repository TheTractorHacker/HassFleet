# Builds both images from one Dockerfile:
#   docker build --target manager   -t hassfleet .
#   docker build --target connector -t hassfleet-connector .
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -buildvcs=false -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/hassfleet ./cmd/manager \
 && CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -buildvcs=false -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/hassfleet-connector ./cmd/connector

FROM alpine:3.22 AS base
RUN apk add --no-cache ca-certificates tzdata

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
