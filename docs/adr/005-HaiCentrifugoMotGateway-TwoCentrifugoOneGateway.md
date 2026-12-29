# 005 — Hai Centrifugo, Redis có bản phụ và Sentinel, một gateway

- **Ngày:** 2026-12-29
- **Trạng thái:** Đã chốt; phần số lượng Redis được thay bởi [ADR 009](009-RedisRealtimeVaGame-RealtimeAndGameRedis.md), dev và test theo [ADR 008](008-BonRedisChoDev-FourRedisInDev.md). Hạ tầng đã chạy thử, gateway chưa có code

## Bối cảnh

Bản deploy chỉ có một Centrifugo và một Redis. Một trong hai chết giữa trận thì cả phòng phải chờ nó bật lại.

## Quyết định

- **Hai Centrifugo** sau Traefik, dùng chung Redis. Một bản chết thì người chơi nối sang bản kia và được bù tin.
- **Một Redis chính, một Redis phụ, ba Sentinel.** Redis chính chết thì Redis phụ lên thay.
- **Một gateway.** Nó không giữ trạng thái và Docker tự bật lại. Mỗi tin gateway chỉ gửi vào một Centrifugo, Redis báo cho cả hai; bản đầu lỗi thì gọi bản sau với cùng `id`.
- **Dev và test vẫn mỗi thứ một bản,** cho nhẹ máy.

## Không chọn

- **Hai gateway:** chưa có lợi ích rõ. Gateway chết thì trận tạm dừng, không mất tin.
- **Mỗi Centrifugo một Redis riêng:** người trong cùng phòng nhưng khác Centrifugo sẽ không nhận được tin của nhau.
- **Bốn Redis, chia theo phòng:** là bước mở rộng, chỉ làm khi thử tải cho thấy một Redis không đủ.

## Hệ quả

- Tất cả vẫn nằm trên một laptop: cứu được khi một container chết, không cứu được khi máy tắt.
- Đổi Redis chính mất khoảng 8 đến 15 giây, trong lúc đó trận tạm dừng.
- Bật `detect_lost_writes`, nên mỗi lần Redis khởi động lại hoặc đổi vai thì lịch sử tin bị bỏ. Trình duyệt phải gọi `GET /state`.
- Gateway và `game-api` phải hỏi Sentinel để biết Redis nào là chính.
