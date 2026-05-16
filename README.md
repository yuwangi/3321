# 权限管理系统 (Permission Management System)

本项目实现了一个基于内存的库表权限管理功能，支持三级权限维度（全局、数据库、表），并具备自动覆盖逻辑和 SQL 风格的操作接口。

## 🛠 技术栈
- Backend: Golang 1.21
- Storage: In-Memory (Optimized Go Maps)
- Containerization: Docker & Docker Compose

## 🚀 启动指南 (How to Run)
1. 确保已安装 Docker 和 Docker Compose。
2. 在项目根目录执行：
   ```bash
   docker compose up --build
   ```
3. 等待容器启动完成，后端服务将运行在 `http://localhost:8080`。

## 🔗 服务地址 (Services)
- API Base: `http://localhost:8080`
- 权限执行接口 (POST): `http://localhost:8080/execute`
- 权限检查接口 (POST): `http://localhost:8080/check`

## 🧪 验证步骤 (Verification)
1. **执行授权**:
   ```bash
   curl -X POST http://localhost:8080/execute \
     -H "Content-Type: application/json" \
     -d '{"command": "GRANT SELECT, INSERT ON *.* TO admin"}'
   ```
2. **检查权限**:
   ```bash
   curl -X POST http://localhost:8080/check \
     -H "Content-Type: application/json" \
     -d '{"user": "admin", "database": "any_db", "table": "any_table", "actions": ["SELECT"]}'
   ```
3. **执行撤销**:
   ```bash
   curl -X POST http://localhost:8080/execute \
     -H "Content-Type: application/json" \
     -d '{"command": "REVOKE SELECT ON *.* FROM admin"}'
   ```

## 📐 技术设计说明

### 1. 存储结构及设计思考 (Design Thinking)
系统采用三层嵌套 Map 存储 `Storage[User][Database][Table]map[Action]bool`：
- **为什么选择三层嵌套Map而不是平面数组？**
  - **性能优势**：权限匹配是高频操作，嵌套哈希表能实现 $O(1)$ 的精准路由检索。如果是平面数组或结构体切片，每次 Check 都需要进行全表或前缀扫描 $(O(N))$，在海量权限点下性能瓶颈可能出现。
  - **覆盖清理优化**：当进行范围授权（如 `GRANT ... ON db.*`）时，系统可以非常自然地直接遍历并清理 `Storage[User][db]` 下的所有表级权限，逻辑更清晰高效。
- **为什么采用正则解析而非完整 SQL 解析器？**
  - **成本与收益**：我们的需求场景限制在了简单的 `GRANT/REVOKE <actions> ON <db>.<table> TO/FROM <user>`。引入完整的 SQL AST 解析器过于臃肿，而使用预编译正则表达式可达到微秒级的解析速度，完全满足现有需求并且易于扩展（如支持包含连字符和特殊符号的库表名匹配等）。

### 2. 权限覆盖逻辑 (Hierarchy Override)
- **向下覆盖**：当授予较高级别权限（如 `GRANT SELECT ON db.*`）时，系统会自动扫描并移除该用户在该数据库下所有表级的相同权限（如 `db.t1`），以保持存储简洁。
- **向上忽略**：当检查权限时，系统按 Global -> DB -> Table 的顺序依次查找。只要命中一层，即刻返回 `true`。

### 3. 支持的权限点 (Supported Actions)
系统提供以下标准内置权限点（通过字符串标准化处理，大小写不敏感，下划线/空格会被归一化）：
- **基础操作**：`SHOW`, `SELECT`, `INSERT`, `ALTER`, `CREATE`, `DROP`, `TRUNCATE`, `OPTIMIZE`
- **高阶/集群管理**：`KILL_QUERY` (或者写成 `KILL QUERY` 均支持, 终止查询), `MOVE_PARTITION_BETWEEN_SHARDS` (跨集群移动分区), `SYSTEM` (系统级指令)
- **字典与探测**：`DICT_GET` (读取字典), `INTROSPECTION` (内省/查询分析)

### 4. API 完整接入文档 (API Reference)

#### 4.1 检查权限点 (`POST /check`)
- **功能**：校验特定用户是否具备目标库表的对应权限集合。
- **请求 Payload**:
  ```json
  {
    "user": "admin",
    "database": "test_db",
    "table": "user_table",
    "actions": ["SELECT", "INSERT"]
  }
  ```
- **响应示例**:
  ```json
  {
    "user": "admin",
    "database": "test_db",
    "table": "user_table",
    "actions": ["SELECT", "INSERT"],
    "result": true
  }
  ```
- **错误码与错误处理**:
  - `400 Bad Request`: 缺少必填字段（如 user/database/table 为空）或者 JSON 解析失败。
  - `405 Method Not Allowed`: 请求方法非 POST。

#### 4.2 SQL指令操作 (`POST /execute`)
- **功能**：支持通过类 SQL 语法同时完成授权和回收。
- **请求 Payload**:
  ```json
  {
    "command": "GRANT SELECT, INSERT ON db-test.table-1 TO alice"
  }
  ```
- **响应示例**: `200 OK`, `Successfully executed: <Command>`
- **错误码**: `400 Bad Request` (指令为空/语法格式错误)

#### 4.3 结构化授权 (`POST /grant`)
- **功能**：通过 API 字段注入式地增加权限点，无需拼接 SQL。
- **请求 Payload**: 与 `/check` 接口结构一致。
- **响应示例**: `200 OK`, `{"status":"success", "message":"Successfully granted permissions"}`
- **错误码**: 同 `/check` 必填参数校验。

#### 4.4 结构化回收 (`POST /revoke`)
- **功能**：通过 API 字段注入式地撤销特定细粒度的权限点。
- **请求 Payload / 响应示例**: 同 `/grant`。

### 5. 系统架构图 (Architecture Diagram)
```mermaid
graph TD
    A[Client User / App] -->|HTTP Request| B[Go Net/HTTP Server]
    B -->|/execute| C[SQL Regex Parser]
    C -->|Extract Matches| D[Permission Manager]
    B -->|/grant, /revoke, /check| D
    
    subgraph Storage [In-Memory Permission Tree]
        D -->|RWMutex.Lock| E{User Level}
        E -->|Wildcard *.*| G[Global Permissions]
        E --> F{DB Level}
        F -->|Wildcard DB.*| H[Database Permissions]
        F --> I{Table Level}
        I --> J[Table Permissions]
    end
```
