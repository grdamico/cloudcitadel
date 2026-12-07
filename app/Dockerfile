FROM golang:1.27.4-bookworm@sha256:ce59b41415e2524ae99926fe1f37ce48ba8c194dcbd2a56a65436cdcefa2bd34 AS build
WORKDIR /src
ENV GOTOOLCHAIN=local CGO_ENABLED=0
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY cmd/ cmd/
COPY internal/ internal/
RUN go build -mod=readonly -trimpath -o /out/api ./cmd/api && \
    go build -mod=readonly -trimpath -o /out/migrate ./cmd/migrate && \
    go build -mod=readonly -trimpath -o /out/healthprobe ./cmd/healthprobe

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab AS runtime
USER 65532:65532

FROM runtime AS api
COPY --from=build /out/api /api
COPY --from=build /out/healthprobe /healthprobe
ENTRYPOINT ["/api"]

FROM runtime AS migrate
COPY --from=build /out/migrate /migrate
COPY migrations/*.sql /migrations/
ENTRYPOINT ["/migrate", "-source", "/migrations"]
