# 009 — Realtime hai Redis chính một phụ, game một Redis riêng

- **Ngày:** 2026-12-29
- **Trạng thái:** Đã chốt, hạ tầng đã chạy thử. Thay [ADR 007](007-BonRedisHaiCap-FourRedisTwoPairs.md), và phần chia cặp trong [ADR 008](008-BonRedisChoDev-FourRedisInDev.md)

## Bối cảnh

Phần realtime là dịch vụ dùng chung, sau này app khác có thể gọi qua gateway. Theo ADR 007, trạng thái trận của game lại nằm chung Redis với realtime, nên hai bên ảnh hưởng nhau.

## Quyết định

- **Realtime có ba Redis:** hai chính, một phụ, ba Sentinel canh. Cả hai Centrifugo nối vào cả hai con chính, kênh chia theo tên. Quyền chat ở Redis 1.
- **Con phụ `redis-standby` chạy hai tiến trình Redis,** cổng 6379 chép Redis 1, cổng 6380 chép Redis 2, vì một Redis chỉ chép được theo một Redis chính.
- **Game có một Redis riêng, `redis-game`:** trạng thái trận, PIN, giới hạn số lần thử. Chỉ `game-api` dùng, nối bằng `REDIS_URL`, không qua Sentinel.
- **Vẫn một PostgreSQL.** [ADR 006](006-TinRiengQuaPostgres-PostgresConsumer.md) cần lưu điểm và lệnh báo tin trong cùng transaction, và realtime chưa có dữ liệu nào khác cần giữ lâu.
- **Dev và test cũng có bốn Redis này.** Trần RAM ở bản deploy: 512 MB mỗi Redis chính, 1 GB cho con phụ, 256 MB cho `redis-game`.

## Không chọn

- **5 Redis, 2 PostgreSQL** (realtime hai cặp và database riêng): tách sạch nhất, có vẽ trong [sơ đồ](../technical/realtime-map.html?ban=mong-muon#so-do-1) để tham khảo. Với một app và quy mô demo thì chưa đáng thêm service.
- **Một chính, hai phụ:** đã chạy thử được, nhưng con chính chết thì mọi kênh cùng dừng.
- **Con phụ chỉ chép Redis 1:** Redis 2 chết thì không có gì lên thay.
- **Mỗi Centrifugo một Redis chính riêng:** người cùng phòng nối vào hai Centrifugo khác nhau sẽ không nhận được tin của nhau.

## Hệ quả

- Một Redis chính chết thì chỉ các kênh ở con đó dừng khoảng 7 đến 15 giây.
- Cả hai con chính dựa vào một container phụ. Con phụ chết thì tin vẫn chạy nhưng tạm thời không còn dự phòng.
- `redis-game` không có bản phụ: chết thì mọi trận dừng tới khi Docker bật lại, có thể mất khoảng 1 giây thay đổi cuối. Câu trả lời và điểm nằm trong PostgreSQL.
- Bốn Redis dùng chung một mật khẩu `REDIS_PASSWORD`. Khi có app thứ hai thì tách mật khẩu.
