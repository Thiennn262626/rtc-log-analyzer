# WebRTC Log Analyzer - Data Ingestion & Streaming Parser

Hệ thống phân tích chất lượng cuộc họp từ các chỉ số WebRTC Stats (tập trung vào Audio).

---

## 🚀 Các tính năng đã hoàn thiện hôm nay

1. **MinIO Object Storage (S3-compatible) qua Docker:**
   - Cấu hình file [docker-compose.yml](file:///Users/nguyendinhthien/agentworkspaces/rtc-log-analyzer/docker-compose.yml) chạy MinIO server (`alpine/minio:latest-release`) tự động kèm healthcheck.
   - Ports:
     - `9000`: S3 API Endpoint.
     - `9001`: MinIO Web Console (`http://localhost:9001` - user: `minioadmin` / password: `minioadmin`).

2. **Dịch vụ MinIO / S3 Client trong Go (`internal/s3`):**
   - Tự động kiểm tra và tạo bucket (`rtc-logs`) nếu chưa có.
   - Upload file mẫu (`a.log`, `example.log`) lên MinIO.
   - Mở stream (`io.ReadCloser`) từ MinIO để đọc trực tiếp mà không tải toàn bộ file về ổ đĩa.

3. **Bộ phân tích dữ liệu dạng Stream (`internal/parser`):**
   - Đọc từng dòng (JSON Lines) với bộ đệm `bufio.Reader` 256KB, giải phóng RAM liên tục, xử lý tốt các file log lớn hàng chục/trăm MB.
   - Tự động bỏ qua các dòng lỗi cú pháp từ phía client log (ví dụ dòng client-info lỗi cú pháp trong `example.log`) mà không dừng chương trình.
   - Bóc tách đầy đủ các chỉ số Audio theo yêu cầu:
     - `packetsSent`, `packetsReceived`, `packetsLost`
     - `bytesSent`, `bytesReceived`
     - `jitter`, `jitterBufferDelay`, `jitterBufferEmittedCount`
     - `concealedSamples`, `silentConcealedSamples`, `concealmentEvents`
     - `audioLevel`, `totalSamplesReceived`, `totalAudioEnergy`
     - `audio_rtt_ms` (được tính từ `candidate-pair.currentRoundTripTime * 1000`).

4. **Multi-stage Dockerfile (`Dockerfile`):**
   - Image build cực nhẹ (~17MB) trên nền `alpine:3.20`.

---

## 🛠️ Hướng dẫn chạy

### Cách 1: Chạy hoàn toàn bằng Docker Compose (Khuyên dùng)

1. Khởi động MinIO và chạy worker đẩy file + streaming đọc lại:
```bash
docker compose run --rm runner
```

2. Nếu muốn MinIO tiếp tục chạy ngầm trên máy:
```bash
docker compose up -d minio
```
Truy cập MinIO Web Console: `http://localhost:9001` (User: `minioadmin`, Pass: `minioadmin`).

---

### Cách 2: Chạy trực tiếp bằng Golang trên máy local

1. Đảm bảo MinIO container đang chạy:
```bash
docker compose up -d minio
```

2. Chạy chương trình Go:
```bash
go run ./cmd/runner
```
