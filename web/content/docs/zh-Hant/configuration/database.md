---
title: 資料庫配置
order: 3
category: 配置
description: SQLite、MySQL、PostgreSQL 與 ClickHouse 資料庫連線與連線池配置
---

# 資料庫配置

應用程式資料庫儲存帳號、權限、API 權杖、工作階段、儲存庫紀錄、稽核日誌與訊息。在管理員設定中選擇驅動程式並填寫連線參數。下列
YAML 僅說明儲存的欄位，不需要建立設定檔。私有設定與金鑰仍獨立儲存在 `renop-settings.db` 中。

## SQLite（預設配置）

預設情況下，RenoP 使用內建的 SQLite 驅動，無需安裝任何獨立資料庫服務：

```yaml
database:
  driver: "sqlite3"
  dsn: "renop.db"
  max_open_conns: 25
  max_idle_conns: 25
  conn_max_lifetime_sec: 300
```

- `dsn` 可以是相對路徑（如 `renop.db`，存放在程式當前工作目錄下）或絕對路徑。
- 程式首次啟動時會自動建立表結構並開啟 WAL 模式以提升併發效能。

## MySQL 8.0+

需要獨立資料庫服務時可選擇 MySQL。此連線範例不是多執行個體部署指南。

```yaml
database:
  driver: "mysql"
  dsn: "renop_user:password@tcp(127.0.0.1:3306)/renop_db?charset=utf8mb4&parseTime=True&loc=Local"
  max_open_conns: 50
  max_idle_conns: 10
  conn_max_lifetime_sec: 600
```

### MySQL 準備要求

- MySQL 推薦版本為 8.0 或更高版本。
- 資料庫字元集建議設定為 `utf8mb4`，排序規則設定為 `utf8mb4_unicode_ci` 或 `utf8mb4_0900_ai_ci`。
- RenoP 在連線成功後會自動檢查並執行 Schema 遷移。

## PostgreSQL

RenoP 支援 PostgreSQL（基於 `jackc/pgx/v5` 驅動）：

```yaml
database:
  driver: "postgres"
  dsn: "postgres://renop_user:password@127.0.0.1:5432/renop_db?sslmode=disable"
  max_open_conns: 50
  max_idle_conns: 10
  conn_max_lifetime_sec: 600
```

### DSN 格式說明

PostgreSQL 支援標準 URI 格式或 Key-Value 格式連線串：

- **URI 格式**：`postgres://username:password@host:port/dbname?sslmode=disable`
- **Key-Value 格式**：`host=127.0.0.1 port=5432 user=renop_user password=your_password dbname=renop_db sslmode=disable`

## ClickHouse 26.9+

RenoP 透過 `clickhouse-go/v2` 的原生 `clickhouse.Open` 介面連線，不使用 `database/sql` 轉接器。啟動前先建立應用程式資料庫：

```yaml
database:
  driver: "clickhouse"
  dsn: "clickhouse://renop_user:password@127.0.0.1:9000/renop_db?compress=lz4"
  max_open_conns: 8
  max_idle_conns: 4
  conn_max_lifetime_sec: 600
```

Go 驅動程式版本由 `go.mod` 固定。部署前請在隔離資料庫中驗證所選 ClickHouse 版本的契約測試。

## 連線池引數說明

| 引數名                  | 預設值 | 作用說明                                                                 |
|:------------------------|:-------|:-------------------------------------------------------------------------|
| `max_open_conns`        | `25`   | 資料庫最大開啟連線數。高併發場景下可調大至 50-100。                      |
| `max_idle_conns`        | `25`   | 閒置連線池的最大連線數，通常建議設定為與 `max_open_conns` 接近或較小值。 |
| `conn_max_lifetime_sec` | `300`  | 連線的最大存活時間（秒）。超過該時間的空閒連線會被自動回收關閉。         |
