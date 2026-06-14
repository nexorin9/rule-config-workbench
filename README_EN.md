# Medical Insurance Rule Visual Configuration Workbench

> Medical Insurance Rule Visual Configuration Workbench

## Product Positioning

Returns rule configuration authority from HIS vendors to hospital IT departments — DAG node drag-and-drop + automatic conflict detection + one-click rule package export.

## Target Roles

- **Hospital IT Department**: Rule configuration/maintenance engineers
- **Medical Insurance Office**: Rule understanding/appeals
- **HIS Vendors**: Integrating rule packages

## Trigger Scenarios

IT staff configures DAG rules on the workbench; the system automatically detects conflicts and exports rule packages for HIS invocation. When a doctor's order is intercepted, the system performs reverse reasoning to generate human-readable explanations.

## Core Differentiation

- DAG node drag-and-drop visual editor
- Automatic conflict detection (cycle detection, inclusion relationships, redundancy)
- One-click export of rule packages (JSON/YAML) for HIS invocation
- Rule explanation generation (reverse reasoning + human-readable description)
- Transitive closure and impact analysis (rule change impact assessment)
- Time window support (seasonal rules)
- Version management and rollback

## Tech Stack

- **Frontend**: TypeScript + Vite + React
- **Backend**: Golang
- **Graph Storage**: PostgreSQL
- **Rule Cache**: Redis
- **Deployment**: Docker + docker-compose

## Directory Structure

```
rule-config-workbench/
├── src/
│   ├── frontend/          # React SPA
│   └── backend/           # Golang API
│       ├── engine/        # Graph engine (core)
│       ├── api/           # HTTP handlers
│       ├── models/        # Data models
│       └── store/         # PostgreSQL / Redis
├── sample_data/           # Synthetic test data
├── config.yaml            # Configuration file
├── .env.example           # Environment variable template
├── Dockerfile
└── docker-compose.yml
```

## Demo Path

```bash
# 1. Start services
docker-compose up -d

# 2. Initialize data
curl -X POST http://localhost:8080/api/v1/rules/import \
  -H "Content-Type: application/json" \
  -d @sample_data/sample_rules.json

# 3. Query rule list
curl http://localhost:8080/api/v1/rules

# 4. Trigger conflict detection
curl http://localhost:8080/api/v1/rules/conflicts

# 5. Rule explanation (when doctor order is intercepted)
curl -X POST http://localhost:8080/api/v1/rules/explain \
  -H "Content-Type: application/json" \
  -d '{"drug_code":"J01FA010","diagnosis_code":"J18.900","patient_age":65,"patient_gender":"M","province_code":"310000"}'
```

## Installation

### Dependencies

- **Docker** (with docker-compose)
- **Node.js** ≥ 18 (local frontend development)
- **Go** ≥ 1.21 (local backend development)
- **PostgreSQL** 15+ (if not using Docker)
- **Redis** 7+ (if not using Docker)

### Quick Clone

```bash
git clone https://github.com/<your-org>/rule-config-workbench.git
cd rule-config-workbench
```

## Configuration

### config.yaml

The configuration file is located in the project root. Main parameters:

| Parameter | Description | Default |
|------|------|--------|
| `server.port` | API server port | `8080` |
| `server.api_key` | API authentication key | (required) |
| `database.host` | PostgreSQL address | `localhost` |
| `database.port` | PostgreSQL port | `5432` |
| `database.user` | Database username | `postgres` |
| `database.password` | Database password | (required) |
| `database.name` | Database name | `rule_config` |
| `redis.addr` | Redis address | `localhost:6379` |
| `redis.password` | Redis password | (optional) |
| `log.level` | Log level | `info` |

### .env.example

Copy the environment variable template:

```bash
cp .env.example .env
```

Then edit `.env` and fill in the actual values.

## Usage

### Frontend and Backend Startup (Development Mode)

```bash
# Backend
cd src/backend
go run main.go

# Frontend
cd src/frontend
npm install
npm run dev
```

Frontend address: http://localhost:5173
API address: http://localhost:8080

### Docker One-Click Startup (Production Recommended)

```bash
docker-compose up -d
```

### CLI Client

```bash
# List all rules
go run cmd/cli/main.go rules list --server http://localhost:8080 --api-key <KEY>

# Create rule
go run cmd/cli/main.go rules create --file rules.json --server http://localhost:8080 --api-key <KEY>

# Trigger conflict detection
go run cmd/cli/main.go rules conflicts --server http://localhost:8080 --api-key <KEY>

# Rule explanation
go run cmd/cli/main.go rules explain \
  --drug-code J01FA010 \
  --diagnosis-code J18.900 \
  --age 65 \
  --gender M \
  --province 310000 \
  --server http://localhost:8080 \
  --api-key <KEY>

# Import rule package
go run cmd/cli/main.go rules import --file sample_rules.json --server http://localhost:8080 --api-key <KEY>

# Export rule package
go run cmd/cli/main.go rules export --output rules_export.json --server http://localhost:8080 --api-key <KEY>
```

### API Direct Invocation

```bash
# Health check
curl http://localhost:8080/health

# Readiness check (includes DB + Redis connectivity)
curl http://localhost:8080/ready

# Create rule
curl -X POST http://localhost:8080/api/v1/rules \
  -H "Content-Type: application/json" \
  -H "X-API-Key: <KEY>" \
  -d '{"name":"test-rule","nodes":[...],"edges":[...]}'

# Query rule list (with pagination)
curl "http://localhost:8080/api/v1/rules?page=1&page_size=20" \
  -H "X-API-Key: <KEY>"

# Get single rule
curl http://localhost:8080/api/v1/rules/<rule_id> \
  -H "X-API-Key: <KEY>"

# Update rule
curl -X PUT http://localhost:8080/api/v1/rules/<rule_id> \
  -H "Content-Type: application/json" \
  -H "X-API-Key: <KEY>" \
  -d '{"name":"updated-rule",...}'

# Delete rule
curl -X DELETE http://localhost:8080/api/v1/rules/<rule_id> \
  -H "X-API-Key: <KEY>"

# Query conflict report (with severity filtering)
curl "http://localhost:8080/api/v1/rules/conflicts?severity=high" \
  -H "X-API-Key: <KEY>"

# Rule explanation
curl -X POST http://localhost:8080/api/v1/rules/explain \
  -H "Content-Type: application/json" \
  -H "X-API-Key: <KEY>" \
  -d '{"drug_code":"J01FA010","diagnosis_code":"J18.900","patient_age":65,"patient_gender":"M","province_code":"310000"}'

# Import rule package
curl -X POST http://localhost:8080/api/v1/rules/import \
  -H "Content-Type: application/json" \
  -H "X-API-Key: <KEY>" \
  -d @sample_data/sample_rules.json

# Export rule package
curl http://localhost:8080/api/v1/rules/export \
  -H "X-API-Key: <KEY>" \
  -o rules_export.json

# Query version history
curl http://localhost:8080/api/v1/rules/<rule_id>/versions \
  -H "X-API-Key: <KEY>"

# Create version snapshot
curl -X POST http://localhost:8080/api/v1/rules/<rule_id>/version \
  -H "Content-Type: application/json" \
  -H "X-API-Key: <KEY>" \
  -d '{"changelog":"Optimize conflict detection logic"}'

# Query audit logs
curl "http://localhost:8080/api/v1/audit-logs?page=1&page_size=50" \
  -H "X-API-Key: <KEY>"

# Swagger UI
open http://localhost:8080/swagger/index.html
```

## Acceptance Criteria

### Core Functionality Acceptance Checklist

```bash
# 1. Service health
curl -s http://localhost:8080/health
# Expected: {"status":"ok"}

# 2. Initialize sample data
curl -sS -X POST http://localhost:8080/api/v1/rules/import \
  -H "Content-Type: application/json" \
  -H "X-API-Key: <KEY>" \
  -d @sample_data/sample_rules.json
# Expected: Returns number of imported rules

# 3. Rule list
curl -s http://localhost:8080/api/v1/rules \
  -H "X-API-Key: <KEY>" | jq '.data | length'
# Expected: > 0

# 4. Conflict detection
curl -s http://localhost:8080/api/v1/rules/conflicts \
  -H "X-API-Key: <KEY>" | jq '.total_conflicts'
# Expected: > 0 (sample data contains preset conflicts)

# 5. Rule explanation
curl -sS -X POST http://localhost:8080/api/v1/rules/explain \
  -H "Content-Type: application/json" \
  -H "X-API-Key: <KEY>" \
  -d '{"drug_code":"J01FA010","diagnosis_code":"J18.900","patient_age":65,"patient_gender":"M","province_code":"310000"}' \
  | jq '.readable_text'
# Expected: Returns human-readable explanation text

# 6. Rule export
curl -s http://localhost:8080/api/v1/rules/export \
  -H "X-API-Key: <KEY>" | jq '.version'
# Expected: Returns rule package version info

# 7. Backend unit tests
cd src/backend && go test ./... -cover
# Expected: Coverage > 70%

# 8. Frontend unit tests
cd src/frontend && npm test -- --run
# Expected: All tests pass

# 9. Docker build verification
docker build -t rule-config-workbench . --no-cache
# Expected: Build succeeds without errors

# 10. docker-compose full acceptance
docker-compose up -d --build
sleep 10
curl -s http://localhost:8080/health
# Expected: {"status":"ok"}
```

## Deployment

### On-Premise Server Deployment (Docker Recommended)

```bash
# 1. Clone to server
git clone https://github.com/<your-org>/rule-config-workbench.git /opt/rule-config-workbench
cd /opt/rule-config-workbench

# 2. Configure environment variables
cp .env.example .env
vim .env  # Fill in DB_PASSWORD, API_KEY, etc.

# 3. Start (watch first run in foreground)
docker-compose up -d --build

# 4. Verify
curl http://localhost:8080/health

# 5. Configure auto-start on boot (systemd)
sudo tee /etc/systemd/system/rule-config-workbench.service <<EOF
[Unit]
After=docker.service
Requires=docker.service

[Service]
WorkingDirectory=/opt/rule-config-workbench
ExecStart=/usr/bin/docker-compose up
ExecStop=/usr/bin/docker-compose down
Restart=always

[Install]
WantedBy=multi-user.target
EOF
sudo systemctl daemon-reload
sudo systemctl enable rule-config-workbench
```

### Kubernetes Deployment (Optional)

```yaml
# k8s/deployment.yaml (example)
apiVersion: apps/v1
kind: Deployment
metadata:
  name: rule-config-workbench
spec:
  replicas: 2
  selector:
    matchLabels:
      app: rule-config-workbench
  template:
    metadata:
      labels:
        app: rule-config-workbench
    spec:
      containers:
        - name: backend
          image: rule-config-workbench:latest
          ports:
            - containerPort: 8080
          env:
            - name: DB_PASSWORD
              valueFrom:
                secretKeyRef:
                  name: rule-config-secrets
                  key: db-password
```

### Static Frontend Hosting

Frontend build artifacts can be deployed to any static hosting service (Nginx, Caddy, OSS):

```bash
cd src/frontend
npm run build  # Output to dist/
# Deploy dist/ contents to web server
```

Nginx configuration example:

```nginx
server {
    listen 80;
    server_name rule-config.your-hospital.cn;
    root /var/www/rule-config-workbench/dist;
    index index.html;

    location /api/ {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    location /swagger/ {
        proxy_pass http://localhost:8080;
    }
}
```

## Operations & Maintenance

### Logs

- **Application logs**: Inside Docker container at `/app/logs/`; host via `docker-compose logs -f backend`
- **Access logs**: Recorded to stdout via `api/middleware.go` RequestLogger middleware
- **PostgreSQL logs**: Output via docker-compose `postgres` service logs
- **Redis logs**: Output via docker-compose `redis` service logs

### Performance Tuning

| Scenario | Recommendation |
|------|------|
| Rule scale > 5000 | Consider sharding (by department or province) |
| High-concurrency explanation requests | Enable Redis cache (`GetCachedRule` / `SetCachedRule`), response < 5ms on cache hit |
| Cycle detection slowing down | Check for long chains in graph (> 1000 node depth), consider tiering |
| Frontend large graph rendering stuttering | Enable virtualization mode in `useDagStore`, render only viewport nodes |

### FAQ

**Q: `/ready` returns 503 after startup?**
A: Check if PostgreSQL and Redis are ready: `docker-compose ps`. Verify `DB_PASSWORD` and `DB_HOST` in `.env` are correct.

**Q: Conflict detection returns empty, but sample data should have conflicts?**
A: Conflicts in sample data are preset values. Verify import succeeded: `curl http://localhost:8080/api/v1/rules | jq '.data | length'` should be > 0.

**Q: API returns 401?**
A: Verify request header includes `X-API-Key: <KEY>`, and the key matches `API_KEY` in `config.yaml` or `.env`.

**Q: Rule explanation returns empty?**
A: Verify `explain` request's `drug_code` and `diagnosis_code` match existing rules in the database.

### Backup

```bash
# Database backup
docker-compose exec postgres pg_dump -U postgres rule_config > backup_$(date +%Y%m%d).sql

# Redis backup (RDB snapshot)
docker-compose exec redis redis-cli SAVE

# Rule package export backup (recommended regular execution)
curl -s http://localhost:8080/api/v1/rules/export \
  -H "X-API-Key: <KEY>" \
  -o rules_backup_$(date +%Y%m%d).json
```

## Contributing

Issues and Pull Requests are welcome!

### Development Standards

- Backend: `go fmt` formatting, `go vet` checks, `golangci-lint` linting
- Frontend: `npm run lint` (ESLint), `npm run build` with no errors
- Run before committing: `go test ./...` and `npm test -- --run`
- Commit messages follow Conventional Commits

### Branch Strategy

- `main`: Stable release branch
- `feature/*`: Feature development branches
- `fix/*`: Bug fix branches

## License

This project is open source under [MIT License](LICENSE).

---

## Performance Benchmark

Test environment: Intel Core i5-10500 @ 3.10GHz, 12 threads, Windows 10

| Benchmark | Scale | Single Run | Note |
|---------|------|----------|------|
| Cycle detection | 1000 nodes | 0.86 ms/op | O(V+E) DFS coloring |
| Cycle detection (with cycles) | 1000 nodes | 1.07 ms/op | With 10% cycle edges |
| Full conflict detection | 1000 rules | ~1.9 s/op | Inclusion/redundancy detection |
| Rule explanation generation | 100 runs | ~20 μs/op | Avg response < 100ms |
| Rule package export | 1000 rules | 564 ns/op | JSON serialization |
| Graph serialization | 1000 nodes | 1.06 ms/op | JSON output |

---

## Support the Author

If you find this project helpful, feel free to buy me a coffee! ☕

![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| Chain | Address |
|-------|---------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
