FROM golang:1.26 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/saga-server ./cmd/saga-server
FROM gcr.io/distroless/static-debian12
COPY --from=build /out/saga-server /saga-server
EXPOSE 8090
ENTRYPOINT ["/saga-server"]
