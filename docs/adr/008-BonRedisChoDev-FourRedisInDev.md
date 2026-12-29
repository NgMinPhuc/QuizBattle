# 008 — Dev và test cũng chạy bốn Redis

- **Ngày:** 2026-12-29
- **Trạng thái:** Đã chốt; cách chia bốn Redis được thay bởi [ADR 009](009-RedisRealtimeVaGame-RealtimeAndGameRedis.md), `make test-check` đạt. Thay phần "dev và test mỗi thứ một bản" của [ADR 005](005-HaiCentrifugoMotGateway-TwoCentrifugoOneGateway.md) với riêng Redis và Sentinel

## Bối cảnh

Trước đây dev chỉ có một Redis cho nhẹ máy MacBook 8 GB. Người phụ trách dự án không chạy dev trên máy đó nữa và muốn dev có đủ bốn Redis.

## Quyết định

- Dev và test có bốn Redis, ba Sentinel, cách khởi động giống hệt `compose.yaml`. Không có Sentinel thì Redis phụ không bao giờ lên thay được.
- Vẫn một Centrifugo và không có Traefik.

## Hệ quả

- Lỗi do kênh chia vào hai cặp lộ ra ngay ở dev và CI.
- Tổng trần RAM của dev tăng từ 2,1 lên 2,6 GB.
- Phần khởi động Redis nằm ở hai file, `compose.yaml` và `deploy/dev/redis.yml`, nên sửa thì phải sửa cả hai. Không dùng `extends` được, vì Compose sẽ đòi đủ biến của bản deploy khi bật dev.
- Code chạy thẳng trên máy nối vào `redis` bằng `REDIS_URL`, không qua Sentinel. Chỉ bản deploy thử được việc code tự chuyển sang Redis mới.
