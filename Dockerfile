# =====================================================================
# Stage 1: Build frontend
# =====================================================================
FROM node:20-alpine AS frontend-builder

WORKDIR /app/frontend

COPY src/frontend/package*.json ./
RUN npm ci

COPY src/frontend/ ./
RUN npm run build

# =====================================================================
# Stage 2: Build backend
# =====================================================================
FROM golang:1.22-alpine AS backend-builder

WORKDIR /app/backend

# Install git for go modules
RUN apk add --no-cache git

COPY src/backend/go.mod src/backend/go.sum ./
RUN go mod download

COPY src/backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o backend .

# =====================================================================
# Stage 3: Runtime
# =====================================================================
FROM alpine:3.19 AS runtime

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Create non-root user
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

# Copy backend binary
COPY --from=backend-builder /app/backend/backend ./

# Copy frontend dist (served by backend in production)
COPY --from=frontend-builder /app/frontend/dist ./frontend/dist

# Copy config
COPY config.yaml ./

# Create directories for volumes
RUN mkdir -p /app/data/postgres /app/data/redis /app/logs && \
    chown -R appuser:appgroup /app

USER appuser

EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# =====================================================================
# Default: run backend
# =====================================================================
CMD ["./backend"]