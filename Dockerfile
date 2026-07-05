# ---- Build stage ----
# Compiles the Go binary inside Docker, so the image is reproducible
# regardless of what's installed on the host machine.
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy module files first and download dependencies separately,
# so Docker can cache this layer and skip re-downloading on every build
# unless go.mod/go.sum actually change.
COPY go.mod go.sum ./
RUN go mod download

# Now copy the rest of the source code and build.
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# ---- Final stage ----
# A small runtime image with no Go toolchain, just the compiled binary
# and the static assets it needs at runtime (HTML templates served via
# html/template.ParseFiles and http.ServeFile).
FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /app/main .
COPY --from=builder /app/inicio.html .
COPY --from=builder /app/cuentas ./cuentas
COPY --from=builder /app/clientes ./clientes
COPY --from=builder /app/proveedores ./proveedores
COPY --from=builder /app/partidas ./partidas

EXPOSE 3000

CMD ["./main"]
