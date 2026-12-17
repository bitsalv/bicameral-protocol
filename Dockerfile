FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY cmd/peer ./cmd/peer
COPY cmd/agent ./cmd/agent
COPY agents ./agents
COPY cmd/protocol-replay ./cmd/protocol-replay
COPY local ./local
COPY peernet ./peernet
COPY plugin ./plugin
COPY protocol ./protocol
COPY wire ./wire
ENV CGO_ENABLED=0 GOPROXY=off
RUN go build -trimpath -buildvcs=false -o /out/bicameral-peer ./cmd/peer && \
    go build -trimpath -buildvcs=false -o /out/bicameral-agent ./cmd/agent && \
    go build -trimpath -buildvcs=false -o /out/krabb-plugin-bicameral ./plugin && \
    go build -trimpath -buildvcs=false -o /out/protocol-replay ./cmd/protocol-replay

FROM alpine:3
COPY --from=build /out/ /usr/local/bin/
WORKDIR /data
USER 65534:65534
ENTRYPOINT ["bicameral-peer"]
CMD ["serve"]
