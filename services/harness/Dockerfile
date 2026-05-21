FROM golang:1.23-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/harness .

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=build /out/harness /app/harness
ENV HARNESS_ADDR=:8080 \
    HARNESS_DATA_DIR=/data \
    HARNESS_DB_PATH=/data/corpus.db
EXPOSE 8080
VOLUME ["/data"]
ENTRYPOINT ["/app/harness"]
CMD ["serve"]
