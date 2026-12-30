# 007 — Bốn Redis, chia thành hai cặp

- **Ngày:** 2026-12-29
- **Trạng thái:** Đã được thay bởi [ADR 009](009-RedisRealtimeVaGame-RealtimeAndGameRedis.md). Trước đó thay phần số lượng Redis của [ADR 005](005-HaiCentrifugoMotGateway-TwoCentrifugoOneGateway.md). Dev và test cũng dùng bốn Redis theo [ADR 008](008-BonRedisChoDev-FourRedisInDev.md)

## Bối cảnh

ADR 005 chỉ có một cặp Redis và để việc chia cặp cho lúc mở rộng. Người phụ trách dự án chọn có sẵn bốn Redis cho hai Centrifugo ngay từ đầu.

## Quyết định

- **Hai cặp Redis,** mỗi cặp một chính một phụ. Vẫn ba Sentinel, canh cả hai cặp, mỗi cặp đổi vai riêng.
- **Cả hai Centrifugo nối vào cả hai cặp.** Centrifugo tự chia kênh theo tên, mỗi kênh chỉ nằm ở một cặp.
- **Trạng thái trận và quyền chat nằm ở cặp 1,** để `game-api` và gateway không phải tự chia dữ liệu.
- **Trần RAM mỗi Redis là 512 MB** thay vì 768 MB, để tổng là 12,2 GB, dưới mức 13 GB.

## Không chọn

- **Mỗi Centrifugo một cặp riêng:** người cùng phòng nhưng nối vào hai Centrifugo khác nhau sẽ không nhận được tin của nhau.

## Hệ quả

- Một cặp đổi vai thì kênh ở cặp kia vẫn nhận tin.
- Cặp 1 đổi vai thì mọi trận vẫn phải tạm dừng, vì trạng thái trận nằm ở đó.
- Các kênh của cùng một phòng (`quiz`, `quizstate`, `chat`) có thể nằm ở hai cặp khác nhau.
- Đổi số cặp làm nhiều kênh chuyển chỗ và mất lịch sử, nên chỉ đổi khi không có trận nào đang chạy.
