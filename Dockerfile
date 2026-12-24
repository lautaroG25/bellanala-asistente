FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /asistente ./cmd/asistente

# Imagen final sin shell ni gestor de paquetes, y sin usuario root.
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /asistente /asistente
COPY data/politicas ./data/politicas
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/asistente"]
