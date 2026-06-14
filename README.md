# 医保规则可视化配置工作台

> Medical Insurance Rule Visual Configuration Workbench

## 产品定位

把规则配置权限从 HIS 厂商还给医院信息科——DAG 节点拖拽 + 冲突自动检测 + 一键导出规则包。

## 目标岗位

- **医院信息科**：规则配置/维护工程师
- **医保办**：规则理解/申诉
- **HIS 厂商**：集成规则包

## 触发场景

信息科在工作台配置 DAG 规则，系统自动检测冲突并导出规则包供 HIS 调用；医生开医嘱被拦截时，系统反向推理生成人类可读说明。

## 核心差异化楔子

- DAG 节点拖拽可视化编辑
- 冲突自动检测（含环检测、包含关系、冗余）
- 一键导出规则包（JSON/YAML）供 HIS 调用
- 规则解释生成（反向推理 + 人类可读说明）
- 传递闭包与影响分析（规则变更影响评估）
- 时间窗口支持（季节性规则）
- 版本管理与回滚

## 技术栈

- **前端**：TypeScript + Vite + React
- **后端**：Golang
- **图谱存储**：PostgreSQL
- **规则缓存**：Redis
- **部署**：Docker + docker-compose

## 目录结构

```
rule-config-workbench/
├── src/
│   ├── frontend/          # React SPA
│   └── backend/           # Golang API
│       ├── engine/        # 图谱引擎（核心）
│       ├── api/           # HTTP handlers
│       ├── models/        # 数据模型
│       └── store/         # PostgreSQL / Redis
├── sample_data/           # 合成测试数据
├── config.yaml            # 配置文件
├── .env.example           # 环境变量模板
├── Dockerfile
└── docker-compose.yml
```

## 演示路径

```bash
# 1. 启动服务
docker-compose up -d

# 2. 初始化数据
curl -X POST http://localhost:8080/api/v1/rules/import \
  -H "Content-Type: application/json" \
  -d @sample_data/sample_rules.json

# 3. 查询规则列表
curl http://localhost:8080/api/v1/rules

# 4. 触发冲突检测
curl http://localhost:8080/api/v1/rules/conflicts

# 5. 规则解释（医生开医嘱被拦截时）
curl -X POST http://localhost:8080/api/v1/rules/explain \
  -H "Content-Type: application/json" \
  -d '{"drug_code":"J01FA010","diagnosis_code":"J18.900","patient_age":65,"patient_gender":"M","province_code":"310000"}'
```

## 安装

### 依赖

- **Docker**（含 docker-compose）
- **Node.js** ≥ 18（本地前端开发）
- **Go** ≥ 1.21（本地后端开发）
- **PostgreSQL** 15+（若不使用 Docker）
- **Redis** 7+（若不使用 Docker）

### 快速克隆

```bash
git clone https://github.com/<your-org>/rule-config-workbench.git
cd rule-config-workbench
```

## 配置

### config.yaml

配置文件位于项目根目录，主要参数说明：

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `server.port` | API 服务端口 | `8080` |
| `server.api_key` | API 鉴权密钥 | （必填） |
| `database.host` | PostgreSQL 地址 | `localhost` |
| `database.port` | PostgreSQL 端口 | `5432` |
| `database.user` | 数据库用户名 | `postgres` |
| `database.password` | 数据库密码 | （必填） |
| `database.name` | 数据库名 | `rule_config` |
| `redis.addr` | Redis 地址 | `localhost:6379` |
| `redis.password` | Redis 密码 | （可选） |
| `log.level` | 日志级别 | `info` |

### .env.example

复制环境变量模板：

```bash
cp .env.example .env
```

然后编辑 `.env`，填入真实值。

## 使用

### 前后端启动（开发模式）

```bash
# 后端
cd src/backend
go run main.go

# 前端
cd src/frontend
npm install
npm run dev
```

前端地址：http://localhost:5173
API 地址：http://localhost:8080

### Docker 一键启动（生产推荐）

```bash
docker-compose up -d
```

### CLI 客户端

```bash
# 列出所有规则
go run cmd/cli/main.go rules list --server http://localhost:8080 --api-key <KEY>

# 创建规则
go run cmd/cli/main.go rules create --file rules.json --server http://localhost:8080 --api-key <KEY>

# 触发冲突检测
go run cmd/cli/main.go rules conflicts --server http://localhost:8080 --api-key <KEY>

# 规则解释
go run cmd/cli/main.go rules explain \
  --drug-code J01FA010 \
  --diagnosis-code J18.900 \
  --age 65 \
  --gender M \
  --province 310000 \
  --server http://localhost:8080 \
  --api-key <KEY>

# 导入规则包
go run cmd/cli/main.go rules import --file sample_rules.json --server http://localhost:8080 --api-key <KEY>

# 导出规则包
go run cmd/cli/main.go rules export --output rules_export.json --server http://localhost:8080 --api-key <KEY>
```

### API 直接调用

```bash
# 健康检查
curl http://localhost:8080/health

# 就绪检查（含 DB + Redis 连通性）
curl http://localhost:8080/ready

# 创建规则
curl -X POST http://localhost:8080/api/v1/rules \
  -H "Content-Type: application/json" \
  -H "X-API-Key: <KEY>" \
  -d '{"name":"test-rule","nodes":[...],"edges":[...]}'

# 查询规则列表（支持分页）
curl "http://localhost:8080/api/v1/rules?page=1&page_size=20" \
  -H "X-API-Key: <KEY>"

# 获取单条规则
curl http://localhost:8080/api/v1/rules/<rule_id> \
  -H "X-API-Key: <KEY>"

# 更新规则
curl -X PUT http://localhost:8080/api/v1/rules/<rule_id> \
  -H "Content-Type: application/json" \
  -H "X-API-Key: <KEY>" \
  -d '{"name":"updated-rule",...}'

# 删除规则
curl -X DELETE http://localhost:8080/api/v1/rules/<rule_id> \
  -H "X-API-Key: <KEY>"

# 查询冲突报告（支持按严重程度过滤）
curl "http://localhost:8080/api/v1/rules/conflicts?severity=high" \
  -H "X-API-Key: <KEY>"

# 规则解释
curl -X POST http://localhost:8080/api/v1/rules/explain \
  -H "Content-Type: application/json" \
  -H "X-API-Key: <KEY>" \
  -d '{"drug_code":"J01FA010","diagnosis_code":"J18.900","patient_age":65,"patient_gender":"M","province_code":"310000"}'

# 导入规则包
curl -X POST http://localhost:8080/api/v1/rules/import \
  -H "Content-Type: application/json" \
  -H "X-API-Key: <KEY>" \
  -d @sample_data/sample_rules.json

# 导出规则包
curl http://localhost:8080/api/v1/rules/export \
  -H "X-API-Key: <KEY>" \
  -o rules_export.json

# 查询版本历史
curl http://localhost:8080/api/v1/rules/<rule_id>/versions \
  -H "X-API-Key: <KEY>"

# 创建版本快照
curl -X POST http://localhost:8080/api/v1/rules/<rule_id>/version \
  -H "Content-Type: application/json" \
  -H "X-API-Key: <KEY>" \
  -d '{"changelog":"优化冲突检测逻辑"}'

# 查询审计日志
curl "http://localhost:8080/api/v1/audit-logs?page=1&page_size=50" \
  -H "X-API-Key: <KEY>"

# Swagger UI
open http://localhost:8080/swagger/index.html
```

## 验收

### 核心功能验收清单

```bash
# 1. 服务健康
curl -s http://localhost:8080/health
# 期望：{"status":"ok"}

# 2. 初始化样例数据
curl -sS -X POST http://localhost:8080/api/v1/rules/import \
  -H "Content-Type: application/json" \
  -H "X-API-Key: <KEY>" \
  -d @sample_data/sample_rules.json
# 期望：返回导入的规则数量

# 3. 规则列表
curl -s http://localhost:8080/api/v1/rules \
  -H "X-API-Key: <KEY>" | jq '.data | length'
# 期望：> 0

# 4. 冲突检测
curl -s http://localhost:8080/api/v1/rules/conflicts \
  -H "X-API-Key: <KEY>" | jq '.total_conflicts'
# 期望：> 0（样例数据含预设冲突）

# 5. 规则解释
curl -sS -X POST http://localhost:8080/api/v1/rules/explain \
  -H "Content-Type: application/json" \
  -H "X-API-Key: <KEY>" \
  -d '{"drug_code":"J01FA010","diagnosis_code":"J18.900","patient_age":65,"patient_gender":"M","province_code":"310000"}' \
  | jq '.readable_text'
# 期望：返回人类可读说明文本

# 6. 规则导出
curl -s http://localhost:8080/api/v1/rules/export \
  -H "X-API-Key: <KEY>" | jq '.version'
# 期望：返回规则包版本信息

# 7. 后端单元测试
cd src/backend && go test ./... -cover
# 期望：覆盖率 > 70%

# 8. 前端单元测试
cd src/frontend && npm test -- --run
# 期望：所有测试通过

# 9. Docker 构建验证
docker build -t rule-config-workbench . --no-cache
# 期望：构建成功，无报错

# 10. docker-compose 整体验收
docker-compose up -d --build
sleep 10
curl -s http://localhost:8080/health
# 期望：{"status":"ok"}
```

## 部署

### 院内部暑服务器（Docker 推荐）

```bash
# 1. 克隆到服务器
git clone https://github.com/<your-org>/rule-config-workbench.git /opt/rule-config-workbench
cd /opt/rule-config-workbench

# 2. 配置环境变量
cp .env.example .env
vim .env  # 填入 DB_PASSWORD、API_KEY 等

# 3. 启动（前台观察首次）
docker-compose up -d --build

# 4. 验证
curl http://localhost:8080/health

# 5. 配置开机自启（systemd）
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

### Kubernetes 部署（可选）

```yaml
# k8s/deployment.yaml（示例）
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

### 前端静态托管

前端构建产物可部署到任意静态托管服务（Nginx、Caddy、OSS）：

```bash
cd src/frontend
npm run build  # 输出到 dist/
# 将 dist/ 内容部署到 Web 服务器
```

Nginx 配置示例：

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

## 运维

### 日志

- **应用日志**：Docker 容器内 `/app/logs/`；宿主机 `docker-compose logs -f backend`
- **访问日志**：通过 `api/middleware.go` 的 RequestLogger 中间件记录到标准输出
- **PostgreSQL 日志**：通过 docker-compose 的 `postgres` 服务日志输出
- **Redis 日志**：通过 docker-compose 的 `redis` 服务日志输出

### 性能调优

| 场景 | 建议 |
|------|------|
| 规则规模 > 5000 | 考虑分库（按科室或省份拆分规则包） |
| 高并发解释请求 | 启用 Redis 缓存（`GetCachedRule` / `SetCachedRule`），命中后响应 < 5ms |
| 环检测变慢 | 检查图中是否存在长链（> 1000 节点深度），考虑分层 |
| 前端大图谱渲染卡顿 | 开启 `useDagStore` 中的虚拟化模式，仅渲染视口内节点 |

### 常见问题

**Q：启动后 `/ready` 返回 503？**
A：检查 PostgreSQL 和 Redis 是否就绪：`docker-compose ps`。确认 `.env` 中的 `DB_PASSWORD` 和 `DB_HOST` 正确。

**Q：冲突检测返回空，但样例数据应该有冲突？**
A：样例数据中的冲突为预设值；确认导入成功：`curl http://localhost:8080/api/v1/rules | jq '.data | length'` 应 > 0。

**Q：API 返回 401？**
A：确认请求头包含 `X-API-Key: <KEY>`，且密钥与 `config.yaml` 或 `.env` 中的 `API_KEY` 一致。

**Q：规则解释返回空？**
A：确认 `explain` 请求的 `drug_code` 和 `diagnosis_code` 与数据库中已有规则匹配。

### 备份

```bash
# 数据库备份
docker-compose exec postgres pg_dump -U postgres rule_config > backup_$(date +%Y%m%d).sql

# Redis 备份（RDB 快照）
docker-compose exec redis redis-cli SAVE

# 规则包导出备份（推荐定期执行）
curl -s http://localhost:8080/api/v1/rules/export \
  -H "X-API-Key: <KEY>" \
  -o rules_backup_$(date +%Y%m%d).json
```

## 贡献

欢迎提交 Issue 和 Pull Request！

### 开发规范

- 后端：`go fmt` 格式化、`go vet` 检查、`golangci-lint` lint
- 前端：`npm run lint`（ESLint）、`npm run build` 无报错
- 提交前运行：`go test ./...` 和 `npm test -- --run`
- Commit message 遵循 Conventional Commits

### 分支策略

- `main`：稳定发布分支
- `feature/*`：功能开发分支
- `fix/*`：问题修复分支

## 许可证

本项目基于 [MIT License](LICENSE) 开源。

---

## 性能基准

测试环境：Intel Core i5-10500 @ 3.10GHz，12 线程，Windows 10

| 基准测试 | 规模 | 单次耗时 | 备注 |
|---------|------|----------|------|
| 环检测 | 1000 节点 | 0.86 ms/op | O(V+E) DFS 着色法 |
| 环检测（含环） | 1000 节点 | 1.07 ms/op | 含 10% 循环边 |
| 全量冲突检测 | 1000 规则 | ~1.9 s/op | 含包含关系/冗余检测 |
| 规则解释生成 | 100 次 | ~20 μs/op | 平均响应 < 100ms |
| 规则包导出 | 1000 规则 | 564 ns/op | JSON 序列化 |
| 图谱序列化 | 1000 节点 | 1.06 ms/op | JSON 输出 |

---

## 支持作者

如果您觉得这个项目对您有帮助，欢迎打赏支持！
Wechat:gdgdmp
![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| 币种 | 地址 |
|------|------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |