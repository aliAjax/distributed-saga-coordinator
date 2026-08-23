# Distributed Saga Coordinator

纯 Go 可靠 Saga 执行平台，覆盖定义校验、版本发布、串行/并行步骤、幂等启动、租约 fencing、outbox/inbox、逆序补偿和人工接管。

## Run

```bash
go run ./cmd/saga-server
curl localhost:8090/healthz
```

API 流程：创建 `POST /api/v1/definitions`，校验 `POST /api/v1/definitions/{id}/validate`，发布 `POST /api/v1/definitions/{id}/publish`，启动 `POST /api/v1/executions`，查询 `/timeline`，并按需 pause/resume/compensate。

```mermaid
flowchart LR
 HTTP[HTTP API] --> O[Orchestrator]
 O --> D[Domain state machine]
 O --> P[Participant port]
 P --> S[Simulator]
 O --> R[Repository lease/fence]
 O --> B[Outbox inbox]
 O --> C[Compensation planner]
```

生产适配器通过端口替换 simulator；定义发布前验证 DAG、超时、重试和补偿覆盖率。时间线是 hash chain，回执携带 attempt/fence，重复响应幂等。部署、OpenAPI、protobuf、迁移和故障演练见对应目录。
