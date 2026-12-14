# syntax=docker/dockerfile:1
# Fall Guys backend: catapultd (login + gateway) and roundd (the round server, UDP 23533; run
# the same image with --entrypoint /roundd). Plain HTTP inside the pod network; Traefik
# terminates the console's TLS for the oncatapult.com names and forwards the stream.
FROM --platform=$BUILDPLATFORM golang:1.26-alpine@sha256:d8fb4fff81351d1107e8cf6e1e542e556dcb78bb55e70631c65813e4a4e685dd AS build
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -buildvcs=false -ldflags="-s -w" -o /out/ ./cmd/catapultd ./cmd/roundd

FROM gcr.io/distroless/static@sha256:4c2cd1dee442c9a99924a378c7c126fac8fef14771579ef567c3f2bdd7a5122a
COPY --from=build /out/catapultd /out/roundd /
USER nonroot:nonroot
EXPOSE 23530 23533/udp
ENTRYPOINT ["/catapultd"]
