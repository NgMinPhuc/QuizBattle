# Kiến trúc

Hệ thống có hai phần tách rời: `game-api` giữ luật chơi, và phần realtime chỉ lo truyền tin. Hai bên nói chuyện qua gRPC.

![Sơ đồ kiến trúc](../images/architecture.png)

Phần realtime (ô hồng) được làm trước, vì mọi trận live đều dựa vào nó. Từng công nghệ dùng để làm gì: xem mục Các công nghệ trong [trang Kiến trúc](realtime-map.html).

Trang đó cho xem từng yêu cầu đi qua những đâu, kể cả khi một service chết. Mở bằng trình duyệt.

## Các thành phần

- **Traefik:** cửa vào duy nhất. Chia yêu cầu theo đường dẫn: `/` vào web, `/api` vào `game-api`, `/connection` vào Centrifugo.
- **web:** server trả file giao diện đã build (React, Vite, Tailwind). Giao diện chạy trong trình duyệt của người chơi.
- **game-api** (8080): viết bằng Go, giữ toàn bộ nghiệp vụ.
- **realtime-gateway** (gRPC 9090, HTTP 8081): viết bằng Go, đứng giữa `game-api` và Centrifugo.
- **Centrifugo** (8000): giữ kết nối WebSocket và phát tin. Bản deploy chạy hai bản, dev chạy một.
- **Redis:** dữ liệu tạm. Có bốn Redis: realtime dùng hai chính và một phụ chép theo cả hai, có ba Sentinel canh để đổi vai khi Redis chính chết; `game-api` dùng riêng một con.
- **media-worker** (nhóm A): viết bằng Go, dùng FFmpeg. Lấy việc từ hàng đợi River trong PostgreSQL, xử lý ảnh và video rồi lưu vào SeaweedFS.
- **Gửi email:** `game-api` gọi SMTP của Gmail để gửi link xác nhận email và link đặt lại mật khẩu.
- **PostgreSQL, SeaweedFS:** dữ liệu bền, ảnh và video.

Khi có ảnh và video, trình duyệt tải file lên và xem file thẳng từ SeaweedFS qua Traefik, bằng tên miền riêng cho file. Đường này không vẽ trong sơ đồ.

## Một trận live chạy thế nào

![Luồng một game live](../images/live-game-flow.png)

1. Người chơi nhập PIN. `game-api` trả về token để vào kênh realtime của trận.
2. `game-api` gửi câu hỏi qua gateway, Centrifugo đẩy xuống mọi người chơi.
3. Người chơi gửi đáp án bằng REST thẳng vào `game-api`.
4. Hết giờ, `game-api` chấm điểm rồi gửi kết quả xuống theo đường của câu hỏi.

Mỗi lần đổi bước, `game-api` ghi trạng thái vào Redis trước khi phát tin. Nó khởi động lại thì trận chạy tiếp từ đó, xem [Dữ liệu](data.md).

Trận async đơn giản hơn: gửi đáp án bằng REST và nhận luôn kết quả, rồi tự lấy câu kế khi sẵn sàng.

## Khi một service chết

Bản deploy chạy hai Centrifugo và bốn Redis, lý do ở [ADR 005](../adr/005-HaiCentrifugoMotGateway-TwoCentrifugoOneGateway.md) và [ADR 009](../adr/009-RedisRealtimeVaGame-RealtimeAndGameRedis.md). Cả hai Centrifugo đều nối vào cả hai Redis chính; mỗi kênh chỉ nằm ở một con. [Sơ đồ](realtime-map.html) có thêm một bản mong muốn 5 Redis, 2 PostgreSQL để tham khảo, dự án không làm bản đó.

- **Một Centrifugo chết:** Traefik bỏ qua nó, người chơi nối sang bản kia và được bù tin. Trận không dừng.
- **Redis chính chết:** Sentinel đưa phần Redis phụ chép theo nó lên thay, mất khoảng 7 đến 15 giây. Chỉ các trận có kênh ở con đó tạm dừng rồi chạy tiếp; kênh ở con kia vẫn nhận tin. Quyền chat nằm ở Redis 1, nên lúc Redis 1 đổi vai thì chat bị từ chối.
- **Redis của game chết:** kết nối và chat không bị gì, nhưng mọi trận tạm dừng tới khi Docker bật lại nó. Có thể mất khoảng 1 giây thay đổi cuối; câu trả lời và điểm nằm trong PostgreSQL.
- **Gateway chết:** kết nối vẫn còn nhưng không gửi được tin mới. Trận tạm dừng tới khi Docker bật lại gateway.
- **Cả máy tắt:** mọi thứ ngừng, vì tất cả nằm trên một laptop.

Gateway gửi mỗi tin vào một Centrifugo, Redis chính giữ kênh đó báo cho cả hai. Bản đầu không trả lời thì gateway gọi bản sau với cùng `id`, nên không ai nhận hai lần.

## Tin riêng không gấp

Bài tự luyện đã chấm và các thông báo sẽ đi đường khác: `game-api` ghi lệnh báo tin vào PostgreSQL cùng transaction với điểm, Centrifugo tự lấy ra gửi. Nhờ vậy điểm đã lưu thì tin chắc chắn được gửi. Phần này làm cùng trận async, chưa có code. Xem [ADR 006](../adr/006-TinRiengQuaPostgres-PostgresConsumer.md).

## Vì sao chọn như vậy

- **Centrifugo thay vì tự viết WebSocket:** có sẵn nối lại, bù tin và danh sách người đang online, là những phần khó làm đúng. Đổi lại phải vận hành thêm một service.
- **Có gateway thay vì gọi thẳng Centrifugo:** khoá, quyền và định dạng tin nằm một chỗ, app khác dùng lại được.
- **Mỗi chặng một giao thức, theo lợi ích thật:** app gọi gateway bằng gRPC, vì hai bên đều tự viết và nhiều app sẽ dùng chung hợp đồng. Gateway và Centrifugo gọi nhau bằng HTTP, vì chỉ dùng vài lệnh có sẵn. Chỉ đổi chặng này sang gRPC khi thử tải cho thấy HTTP là chỗ nghẽn.
- **Gateway không giữ trạng thái trong bộ nhớ:** quyền chat nằm trong Redis, nên một bản là đủ và khi tải tăng thì chạy thêm được.
- **Một `game-api` thay vì nhiều service nhỏ:** luật chơi, điểm và trạng thái trận gắn chặt nhau, tách ra chỉ thêm phức tạp.
- **Client render thay vì server render:** màn chơi đổi liên tục theo WebSocket và phải đăng nhập mới dùng được, nên render ở server không giúp nhanh hơn hay dễ tìm trên Google hơn. Nhược điểm là lần mở đầu phải tải JavaScript, nên cần tách code theo màn. Xem lại khi làm thư viện quiz công khai.
- **Worker nền chỉ cho ảnh và video:** chuyển mã video tốn CPU, để chung sẽ làm chậm trận đang chơi. Hàng đợi River dùng luôn PostgreSQL thay vì thêm Kafka hay RabbitMQ.
- **River trước, Kafka để sau:** River giao mỗi việc cho một worker, đủ cho mọi tính năng hiện có. Kafka hợp khi nhiều bên độc lập cùng đọc một sự kiện, mà hiện chỉ có bảng xếp hạng chung cần sự kiện "trận kết thúc".
- **JWT thay vì session:** phần lớn request không phải hỏi database. Nhược điểm là không thu hồi ngay được, nên token chỉ sống 15 phút.

## Nếu sau này thêm Kafka

![So sánh chỉ River và River kèm Kafka](../images/arch-river-vs-kafka.png)

Hiện làm theo phương án 1. Xem xét phương án 2 khi có từ hai bên độc lập trở lên cùng cần sự kiện "trận kết thúc", và chỉ sau khi xong phần "Phải có". Khi đó:

- Kafka chạy cùng River, không thay River. River vẫn lo ảnh và video.
- Chỉ `game-api` gửi sự kiện, một topic `quiz.session.finished`. Sự kiện ghi vào bảng outbox cùng transaction kết thúc trận rồi mới gửi đi, nên Kafka chết cũng không mất.
- Bên đọc phải bỏ được sự kiện trùng.
- Đường live không đi qua Kafka. Kafka chết thì trận vẫn chạy.

Bây giờ chưa viết code nào cho Kafka, chỉ giữ việc xử lý "trận kết thúc" ở một chỗ trong `game-api`.

## Cấu trúc code

```
backend/
  api/
    openapi/        REST: openapi.yaml là mục lục, chi tiết ở paths/ và schemas/
    proto/          gRPC giữa game-api và gateway
  cmd/              game-api, gateway, media-worker (nhóm A)
  internal/
    identity/       đăng nhập, người dùng
    quiz/           soạn câu hỏi
    game/           trận live, async, điểm
    media/          tải lên, xử lý ảnh và video (nhóm A)
    gateway/        realtime-gateway
    platform/       config, log, kết nối DB
    gen/            code sinh ra từ api/
  migrations/  seeds/
web/src/
  features/         màn hình theo tính năng
  realtime/         nhận tin từ Centrifugo
  shared/           phần dùng chung
deploy/             Docker Compose, cấu hình Centrifugo
```

Mỗi module `identity`, `quiz`, `game` có bốn lớp:

- `domain`: luật thuần, không biết database hay HTTP.
- `usecase`: ghép các luật thành từng thao tác.
- `infra`: nói chuyện với PostgreSQL, Redis, gateway.
- `delivery`: nhận request HTTP.

Hai quy tắc phải giữ:

- `internal/gateway` và code game không được import lẫn nhau, chỉ gọi qua gRPC.
- `web/src/realtime` không import gì từ phần còn lại của `web`, để sau này tách thành thư viện riêng được.
