# WebRTC Log Analyzer

Hệ thống phân tích chất lượng cuộc họp WebRTC (tập trung vào Audio) từ raw stats log lưu trữ trên MinIO/S3, kết hợp **Go + Fiber v3 + MongoDB + ClickHouse**.

---

## 1. Kiến trúc Codebase (Modular Layered Architecture)

Mỗi tính năng được đóng gói thành một **Module độc lập** gồm đầy đủ `routes -> handler -> service -> repo` + `dto.go` + `module.go`, sau đó được tổng hợp tại `internal/app/app.go`.

```text
cmd/
 ├── api/main.go                  # Entrypoint HTTP Server (đọc config, mở DBManager, start app & graceful shutdown)
 └── runner/main.go               # CLI Demo / Test tool (Stream MinIO -> Core Analyzer)

internal/
 ├── config/config.go             # Cấu hình từ biến môi trường (.env)
 ├── db/                          # Tập trung kết nối hạ tầng (MinIO, MongoDB, ClickHouse + Close)
 │    ├── db.go
 │    ├── minio.go
 │    ├── mongodb.go
 │    └── clickhouse.go
 │
 ├── model/                       # Models giao tiếp nội bộ & DB + Domain Errors (tách biệt khỏi HTTP DTO)
 │    ├── errors.go
 │    ├── user.go
 │    ├── meeting.go
 │    └── analytics.go
 │
 ├── core/                        # Phần lõi WebRTC thuần Go (không phụ thuộc Fiber hay DB)
 │    ├── parser/                  # Stream JSONL parser (io.Reader -> SnapshotReport)
 │    └── analyzer/                # Aggregator 1 phút (Delta), MOS ITU-T G.107, Điểm 100, 5 câu chẩn đoán, WorkerPool
 │
 ├── middlewares/                 # Fiber middlewares dùng chung (JWT Auth, Role check)
 │    └── auth.go
 │
 └── app/
      ├── app.go                  # Khởi tạo Fiber v3 (Immutable: true), global middlewares & ghép các modules
      └── modules/
           ├── health/            # module.go, routes.go, handler.go
           ├── auth/              # module.go, dto.go, routes.go, handler.go, service.go, repo.go
           ├── user/              # module.go, dto.go, routes.go, handler.go, service.go, repo.go
           ├── meeting/           # module.go, dto.go, routes.go, handler.go, service.go, repo.go (Atomic Lock)
           └── analysis/          # module.go, dto.go, routes.go, handler.go, service.go, repo.go, dispatcher.go

migrations/clickhouse/            # SQL DDL nhúng qua go:embed
pkg/
 ├── logger/logger.go             # Logger slog gắn sẵn app / module / layer
 └── response/                    # Mẫu JSON Envelope chuẩn & Pagination helper
```

---

## 2. Điểm nổi bật của Codebase

- **Dependency Injection chặt chẽ theo tầng:** `module.go` tiêm `repo -> service -> handler -> routes`, truyền logger gắn tag `app`, `module`, `layer` ở từng lớp.
- **Tách riêng `model` và `dto`:** `internal/model/` dùng cho nội bộ & MongoDB/ClickHouse; mỗi module có `dto.go` riêng cho request/response JSON.
- **Tối ưu cho Fiber v3:** Cấu hình `Immutable: true` tại `internal/app/app.go` giúp an toàn khi truyền params vào Goroutine Worker Pool.
- **Chống phân tích trùng & Atomic Swap:** `AcquireLogLock` dùng `FindOneAndUpdate` trên MongoDB; dữ liệu ClickHouse gắn `run_id` để tránh trùng lặp khi chạy lại.
- **Sẵn sàng nâng cấp Queue (`Redis Asynq` / `RabbitMQ`):** `analysis.Dispatcher` là interface độc lập; chỉ cần cắm implementation mới ở `analysis/module.go` mà không sửa handler hay service.

---

## 3. Danh sách API chính (`/api/v1`)

| Nhóm | Method & Path | Mô tả |
| :--- | :--- | :--- |
| **Health** | `GET /health` | Kiểm tra trạng thái server |
| **Auth** | `POST /auth/register`, `POST /auth/login`, `POST /auth/logout`, `GET /auth/me` | Đăng ký, đăng nhập JWT, thông tin tài khoản |
| **Users** | `GET /users`, `GET /users/:id`, `PUT /users/:id` *(Admin)*, `DELETE /users/:id` *(Admin)* | Quản lý tài khoản |
| **Meetings** | `POST /meetings`, `GET /meetings`, `GET /meetings/:id`, `PUT /meetings/:id`, `DELETE /meetings/:id` | Quản lý cuộc họp |
| **Log Files** | `POST /meetings/:id/logs`, `GET /meetings/:id/logs` | Đăng ký & xem danh sách file log từ Service A |
| **Analyze** | `POST /meetings/:id/analyze`, `POST /logs/:fileId/analyze` | Đẩy job phân tích bất đồng bộ (`202 Accepted`) |
| **Dashboard** | `GET /meetings/:id/overview`, `GET /meetings/:id/timeline`, `GET /meetings/:id/users/:userId/dashboard` | Thống kê tổng quan, 5 câu chẩn đoán, biểu đồ theo phút |

---

## 4. Hướng dẫn chạy & kiểm thử

```bash
# Chạy toàn bộ unit & integration tests (với race detector)
make test

# Khởi động MinIO + MongoDB + ClickHouse
make infra-up

# Chạy HTTP API Server (Fiber v3 trên port 8080)
make run-api

# Hoặc build & chạy trọn bộ bằng Docker Compose
make docker-up
```
