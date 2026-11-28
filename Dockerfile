# ─── front ───────────────────────────────
FROM node:20-alpine AS frontend-builder
WORKDIR /fe
COPY frontend/package*.json ./
# RUN npm install
RUN npm ci
COPY frontend/ ./
ENV VITE_API_URL=/api
RUN npm run build

# ─── back ───────────────────────────────
FROM golang:1.27-alpine AS backend-builder
RUN apk add --no-cache ca-certificates
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/cmd/ ./cmd/
COPY backend/internal/ ./internal/
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /pingo ./cmd/server

# ─── final ───────────────────────────────
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=backend-builder /pingo /app/pingo
COPY --from=frontend-builder /fe/dist /app/static
EXPOSE 8080
USER 65532:65532
ENTRYPOINT ["/app/pingo"]
