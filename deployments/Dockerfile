# Stage 1: Build React frontend
FROM node:20-alpine AS frontend-builder
WORKDIR /build/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ .
RUN npx vite build

# Stage 2: Build Go backend
FROM golang:1.23-alpine AS backend-builder
RUN apk add --no-cache gcc musl-dev
WORKDIR /build
COPY backend/ .
COPY --from=frontend-builder /build/backend/static ./static
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server ./cmd/server/main.go

# Stage 3: Runtime
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
RUN addgroup -S app && adduser -S app -G app

COPY --from=backend-builder /app/server /app/server
COPY --from=backend-builder /build/static /app/static
COPY --from=frontend-builder /build/frontend/dist /app/static

USER app
WORKDIR /app

EXPOSE 8080

ENTRYPOINT ["/app/server"]
