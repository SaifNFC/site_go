# ---- Build stage ----
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download
# Même version que le runtime templ de go.mod, sinon le code généré peut ne pas compiler.
RUN go install github.com/a-h/templ/cmd/templ@$(go list -m -f '{{.Version}}' github.com/a-h/templ)

COPY . .

RUN templ generate
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/api ./cmd/api

# ---- Final stage ----
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=builder /out/api .
COPY --from=builder /app/web/static ./web/static

USER nonroot:nonroot

EXPOSE 8081

ENTRYPOINT ["/app/api"]
