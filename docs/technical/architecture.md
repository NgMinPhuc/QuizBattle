# Kiến trúc

Hệ thống có hai phần tách rời: `game-api` giữ luật chơi, và phần realtime chỉ lo truyền tin. Hai bên nói chuyện qua gRPC.

![Sơ đồ kiến trúc](../images/architecture.png)

Phần realtime (các ô hồng) được làm trước, vì mọi trận live đều dựa vào nó. Ô viền đứt là chưa có code hoặc là dịch vụ ngoài. Mũi tên là chiều của yêu cầu hoặc dữ liệu.

[Trang Kiến trúc](realtime-map.html), mở bằng trình duyệt, cho xem từng yêu cầu đi qua những ô nào, kể cả khi một service chết. Mục Các công nghệ ở đó ghi từng thứ dùng để làm gì và đã có hay chưa.

## Các thành phần

Theo thứ tự từ trên xuống trong hình.

**Cửa vào và phần game**

- **Traefik:** cửa vào duy nhất. Chia yêu cầu theo đường dẫn: `/` vào web, `/api` vào `game-api`, `/connection` vào một trong hai Centrifugo.
- **web:** server trả file giao diện đã build (React, Vite, Tailwind). Giao diện chạy trong trình duyệt của người chơi.
- **game-api** (8080): viết bằng Go, giữ toàn bộ nghiệp vụ, thời gian và điểm.
- **Redis game** (`redis-game`): trạng thái trận, PIN, giới hạn số lần thử. Chỉ `game-api` dùng, không có bản phụ.
- **PostgreSQL:** dữ liệu bền: tài khoản, quiz, trận, câu trả lời, và hàng đợi River.
- **Gmail SMTP:** `game-api` gửi link xác nhận email và link đặt lại mật khẩu qua đây.

**Realtime**

- **Gateway** (`realtime-gateway`, gRPC 9090, HTTP 8081): viết bằng Go, đứng giữa `game-api` và Centrifugo. Cấp token, gửi tin, duyệt chat.
- **Centrifugo 1 và 2** (8000): giữ kết nối WebSocket và phát tin. Dev chỉ chạy một bản. Bên trong có gì xem mục dưới.
- **Redis 1 và Redis 2:** hai Redis chính. Cả hai Centrifugo đều nối vào cả hai, mỗi kênh chỉ nằm ở một con theo tên kênh. Redis 1 giữ thêm quyền chat.
- **Redis phụ** (`redis-standby`): một container, hai phần. Phần 1 chép Redis 1, phần 2 chép Redis 2.
- **Sentinel, 3 bản:** canh Redis của realtime. Redis chính chết thì đưa phần phụ của nó lên thay. Tin không đi qua Sentinel.

**Ảnh, video (nhóm A)**

- **media-worker:** viết bằng Go, dùng FFmpeg. Lấy việc từ hàng đợi River trong PostgreSQL, xử lý rồi lưu vào SeaweedFS.
- **SeaweedFS:** kho file. Trình duyệt tải file lên và xem file thẳng từ đây qua Traefik, bằng tên miền riêng cho file. Đường này không vẽ trong hình.

**Theo dõi hệ thống**

- **Prometheus:** lấy số đo từ hai Centrifugo, và từ Redis, PostgreSQL qua hai exporter.
- **OpenTelemetry Collector:** nhận log và trace từ `game-api`, gateway, rồi chuyển vào Loki (log) và Tempo (trace).
- **Grafana:** nơi xem tất cả. Cách bật ở [Vận hành](operations.md#theo-dõi-ở-dev).

### Bên trong Centrifugo

Đây là các phần có sẵn của Centrifugo, dự án chỉ cấu hình. Hai bản giống hệt nhau, số thứ tự khớp với hình:

1. **Connection:** giữ kết nối WebSocket của người chơi.
2. **Engine:** lưu và phát tin qua Redis, nhờ vậy hai bản nhận được tin của nhau.
3. **Server API:** nhận lệnh gửi tin từ gateway. Chỉ gateway có khoá để gọi.
4. **Consumer:** tự lấy tin riêng không gấp từ PostgreSQL. Làm sau, nên vẽ nét đứt.
5. **Authentication:** kiểm tra token kết nối và token kênh.
6. **Channel:** luật của từng loại kênh, như giữ bao nhiêu tin và ai được gửi.
7. **Proxy:** hỏi gateway trước khi phát một tin chat.
8. **Observability:** đưa số đo ra cho Prometheus.

Tên kênh, token và định dạng tin ở [Realtime](realtime.md).

## Một trận live chạy thế nào

![Luồng một game live](../images/live-game-flow.png)

1. Người chơi nhập PIN. `game-api` trả về token để vào kênh realtime của trận.
2. `game-api` gửi câu hỏi qua gateway. Gateway gọi một Centrifugo, Redis báo cho cả hai bản, mỗi bản đẩy xuống người chơi đang nối vào nó.
3. Người chơi gửi đáp án bằng REST thẳng vào `game-api`.
4. Hết giờ, `game-api` chấm điểm rồi gửi kết quả xuống theo đường của câu hỏi.

Mỗi lần đổi bước, `game-api` ghi trạng thái vào Redis game trước khi phát tin. Nó khởi động lại thì trận chạy tiếp từ đó, xem [Dữ liệu](data.md).

Trận async đơn giản hơn: gửi đáp án bằng REST và nhận luôn kết quả, rồi tự lấy câu kế khi sẵn sàng.

## Khi một service chết

Bản deploy chạy hai Centrifugo và bốn Redis, lý do ở [ADR 005](../adr/005-HaiCentrifugoMotGateway-TwoCentrifugoOneGateway.md) và [ADR 009](../adr/009-RedisRealtimeVaGame-RealtimeAndGameRedis.md). [Trang Kiến trúc](realtime-map.html) có thêm một bản mong muốn 5 Redis, 2 PostgreSQL để tham khảo, dự án không làm bản đó.

- **Một Centrifugo chết:** Traefik bỏ qua nó, người chơi nối sang bản kia và được bù tin. Trận không dừng.
- **Redis chính chết:** Sentinel đưa phần Redis phụ chép theo nó lên thay, mất khoảng 7 đến 15 giây. Chỉ các trận có kênh ở con đó tạm dừng rồi chạy tiếp; kênh ở con kia vẫn nhận tin. Quyền chat nằm ở Redis 1, nên lúc Redis 1 đổi vai thì chat bị từ chối.
- **Redis của game chết:** kết nối và chat không bị gì, nhưng mọi trận tạm dừng tới khi Docker bật lại nó. Có thể mất khoảng 1 giây thay đổi cuối; câu trả lời và điểm nằm trong PostgreSQL.
- **Gateway chết:** kết nối vẫn còn nhưng không gửi được tin mới. Trận tạm dừng tới khi Docker bật lại gateway.
- **Cả máy tắt:** mọi thứ ngừng, vì tất cả nằm trên một laptop.

Gateway gửi mỗi tin vào một Centrifugo, Redis chính giữ kênh đó báo cho cả hai. Bản đầu không trả lời thì gateway gọi bản sau với cùng `id`, nên không ai nhận hai lần.

## Tin riêng không gấp

Bài tự luyện đã chấm và các thông báo sẽ đi đường khác: `game-api` ghi lệnh báo tin vào PostgreSQL cùng transaction với điểm, Consumer của Centrifugo tự lấy ra gửi. Nhờ vậy điểm đã lưu thì tin chắc chắn được gửi. Phần này làm cùng trận async, chưa có code. Xem [ADR 006](../adr/006-TinRiengQuaPostgres-PostgresConsumer.md).

## Vì sao chọn như vậy

- **Centrifugo thay vì tự viết WebSocket:** có sẵn nối lại, bù tin và danh sách người đang online, là những phần khó làm đúng. Đổi lại phải vận hành thêm một service.
- **Có gateway thay vì gọi thẳng Centrifugo:** khoá, quyền và định dạng tin nằm một chỗ, app khác dùng lại được.
- **Mỗi chặng một giao thức, theo lợi ích thật:** app gọi gateway bằng gRPC, vì hai bên đều tự viết và nhiều app sẽ dùng chung hợp đồng. Gateway và Centrifugo gọi nhau bằng HTTP, vì chỉ dùng vài lệnh có sẵn. Chỉ đổi chặng này sang gRPC khi thử tải cho thấy HTTP là chỗ nghẽn.
- **Gateway không giữ trạng thái trong bộ nhớ:** quyền chat nằm trong Redis, nên một bản là đủ và khi tải tăng thì chạy thêm được.
- **Một `game-api` thay vì nhiều service nhỏ:** luật chơi, điểm và trạng thái trận gắn chặt nhau, tách ra chỉ thêm phức tạp.
- **Client render thay vì server render:** màn chơi đổi liên tục theo WebSocket và phải đăng nhập mới dùng được, nên render ở server không giúp nhanh hơn hay dễ tìm trên Google hơn. Nhược điểm là lần mở đầu phải tải JavaScript, nên cần tách code theo màn. Xem lại khi làm thư viện quiz công khai.
- **Worker nền chỉ cho ảnh và video:** chuyển mã video tốn CPU, để chung sẽ làm chậm trận đang chơi. Hàng đợi River dùng luôn PostgreSQL, không phải thêm service hàng đợi.
- **JWT thay vì session:** phần lớn request không phải hỏi database. Nhược điểm là không thu hồi ngay được, nên token chỉ sống 15 phút.

## Cấu trúc code

```
backend/              một go.mod
  api/
    openapi/          REST: openapi.yaml là mục lục, chi tiết ở paths/ và schemas/
    proto/            gRPC giữa app và gateway
    gen/              code Go sinh từ proto/ bằng make proto, không sửa tay
  realtime/           dùng chung cho mọi app, không có luật chơi
    cmd/gateway/      chương trình realtime-gateway
    internal/gateway/ app, token, gửi tin, duyệt chat
  game/               Quiz Battle, app đầu tiên dùng realtime
    cmd/              game-api, media-worker (nhóm A)
    internal/
      identity/       đăng nhập, người dùng
      quiz/           soạn câu hỏi
      game/           trận live, async, điểm
      media/          tải lên, xử lý ảnh và video (nhóm A)
      platform/       config, log, kết nối DB
    migrations/  seeds/
web/src/
  features/         màn hình theo tính năng
  realtime/         nhận tin từ Centrifugo
  shared/           phần dùng chung
compose.yaml        bản deploy, đúng như hình
infra/              Compose cho dev và test, cấu hình Centrifugo, Traefik, bộ theo dõi, script kiểm tra
```

Mỗi module `identity`, `quiz`, `game` có bốn lớp:

- `domain`: luật thuần, không biết database hay HTTP.
- `usecase`: ghép các luật thành từng thao tác.
- `infra`: nói chuyện với PostgreSQL, Redis, gateway.
- `delivery`: nhận request HTTP.

Hai quy tắc phải giữ:

- `backend/realtime` và `backend/game` không import lẫn nhau, chỉ gọi qua gRPC và dùng chung `api/gen`. Mỗi bên có `internal/` riêng nên import chéo thì Go không build. Lý do ở [ADR 010](../adr/010-TachRealtimeVaGame-SplitRealtimeAndGame.md).
- `web/src/realtime` không import gì từ phần còn lại của `web`, để sau này tách thành thư viện riêng được.
