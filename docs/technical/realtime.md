# Realtime

Phần realtime đẩy tin từ backend xuống trình duyệt ngay khi có, thay vì để trình duyệt hỏi liên tục. Nó không biết gì về luật chơi, nên app khác cũng dùng được.

![Luồng tin](../images/realtime-message-flow.png)

## Ba phần của service

- **Centrifugo:** server có sẵn, giữ kết nối WebSocket và phát tin. Bản deploy có hai bản dùng chung hai Redis chính, nên người cùng phòng nối vào bản nào cũng nhận được tin.
- **realtime-gateway:** tự viết, là nơi duy nhất backend gọi vào. Ký token, đóng gói tin, duyệt chat.
- **`web/src/realtime`:** lớp mỏng bọc `centrifuge-js`. Đọc tin, bỏ tin trùng, lấy lại trạng thái khi cần.

Ba luồng ở hình trên đi qua các phần này của Centrifugo ([giải thích từng phần](architecture.md#bên-trong-centrifugo)):

- **Vào kênh:** Connection nhận kết nối, Authentication kiểm tra token, Channel áp luật của kênh.
- **Gửi xuống:** gateway gọi Server API của một bản, rồi Channel, Engine, Redis. Engine của cả hai bản nhận tin từ Redis và đẩy xuống qua Connection.
- **Chat:** Connection nhận tin, Proxy hỏi gateway, gateway tra quyền ở Redis 1. Được phép thì tin đi tiếp như luồng gửi xuống.

## Khái niệm cần nắm

- **Kênh:** giống một nhóm chat. Backend gửi một lần vào kênh, ai đang nghe đều nhận được.
- **Namespace:** phần trước dấu `:` trong tên kênh. Quy định được đặt theo namespace và phải khai báo trước.
- **Token kết nối và token kênh:** cái đầu cho biết bạn là ai, cái sau cho biết bạn được nghe kênh nào.
- **History và offset:** Centrifugo giữ các tin gần nhất và đánh số chúng, nên client nối lại được gửi bù phần thiếu.
- **Presence:** danh sách người đang ở trong kênh.
- **Publish proxy:** Centrifugo hỏi gateway trước khi phát tin do người dùng gửi.

## Các kênh

- `quiz:room.{id}`: sự kiện chung của trận. Giữ 100 tin trong 5 phút.
- `quiz:user.{userId}`: kết quả riêng của từng người.
- `quizstate:room.{id}`: chỉ giữ một tin mới nhất là trạng thái hiện tại của trận.
- `chat:room.{id}`: chat chung ở sảnh và sau trận. Khi trận đang chạy, người xem chỉ đọc.
- `chat:watch.{id}`: chat người xem, chỉ dùng khi trận đang chạy (nhóm A). Người chơi không vào được.

Ba kênh đầu chỉ backend được gửi. Hai kênh chat thì người trong trận tự gửi, nhưng gateway duyệt từng tin. Cấu hình nằm ở `infra/centrifugo/config.yml`.

## Rớt mạng rồi vào lại

Có ba lớp để người chơi quay về đúng chỗ:

1. Nối lại trong thời gian ngắn thì Centrifugo tự bù tin đã lỡ, đúng thứ tự.
2. Mới vào hoặc tải lại trang thì client luôn gọi `GET /state` để lấy màn đang chơi, đồng hồ đúng và phần riêng của mình như đã trả lời hay chưa. Sau đó `quizstate` và các tin mới cập nhật tiếp.
3. Lỡ quá nhiều tin thì Centrifugo báo `recovered: false`, client gọi lại `GET /state`.

Trạng thái ở `quizstate`, `GET /state` và mọi tin làm đổi trạng thái đều có `state_version` tăng dần. Client bỏ bản cũ hơn bản đang có, nên tin tới muộn không kéo màn hình lùi lại.

Tin lấy từ history mang `server_now` lúc phát, nên client không dùng nó để tính lệch giờ.

`quizstate` chỉ giữ tin 1 giờ. Sảnh mở lâu hơn mà không có tin mới thì client cũng lấy trạng thái bằng `GET /state`.

`quizstate` ai trong phòng cũng đọc được, nên không được chứa đáp án đúng khi câu còn mở.

## Định dạng tin

```json
{ "v": 1, "app": "quiz", "type": "question.opened", "id": "01JGX...",
  "ts": 1766390400123, "data": { "session_id": "0194f3a2-7c10-7b3e-9d52-4e8a1c6f0b27" } }
```

`id` dùng để bỏ tin trùng. Centrifugo tự bỏ bản thừa trong 5 phút.

- **Một Centrifugo không trả lời:** gateway gọi bản kia một lần, cùng `id`.
- **Cả hai đều lỗi:** gateway báo `UNAVAILABLE`. `game-api` quyết định gửi lại, cũng cùng `id`.
- Trong một phòng, tin được gửi lần lượt để giữ đúng thứ tự.

Các sự kiện chính:

- **Sảnh:** `lobby.player_joined`, `lobby.player_left`
- **Trận:** `game.starting`, `game.started`, `game.cancelled`, `game.finished`
- **Câu hỏi:** `question.media` (nhóm A, phát video trước khi mở câu), `question.opened`, `question.progress`, `question.stage`, `question.closed`, `answer.revealed`
- **Kết quả:** `user.answer_result` (kênh riêng), `leaderboard.updated`
- **Kênh riêng:** `user.session_moved`, báo trận đã chuyển sang tab khác, kèm `tab_id` đang giữ trận
- **Chat:** `chat.message`. Trình duyệt chỉ gửi `text`, gateway gắn `user_id` và `display_name`
- **Khác:** `player.disconnected`, `player.reconnected`, `emote.sent`

Emote của người chơi phát ở `quiz:room`. Khi trận đang chạy, emote của người xem chỉ phát ở `chat:watch`, để người chơi không nhận được tín hiệu từ người xem.

`question.opened` có `ends_at` và `server_now` để client đếm ngược đúng, dù giờ trên máy bị lệch. Tin này không bao giờ chứa đáp án đúng.

## API của gateway

- `IssueConnectionToken`: cấp token kết nối.
- `IssueSubscriptionToken`: cấp token kênh, kèm `can_publish` và `display_name` của người đó trong kênh.
- `Publish`, `PublishBatch`: gửi một hoặc nhiều tin. Kết quả riêng của cả phòng đi chung một lần gọi.
- `SetCanPublish(channel, users, can_publish)`: đổi quyền nhắn của nhiều người trong một lần gọi, không cần token mới.
- `GetPresence`: ai đang online, dùng để đóng câu sớm.
- `Unsubscribe(user, channel)`: đưa một người ra khỏi một kênh, các kênh khác vẫn giữ.

Thêm app mới chỉ cần khai trong file YAML:

```yaml
apps:
  chat:
    channels: ["chat:room.{id}", "chat:watch.{id}"]
    client_publish: true
    rate_limit: "5/s"
```

## Tin riêng gửi qua PostgreSQL

Chỉ dùng cho `quiz:user.{userId}` với tin không gấp, như bài tự luyện đã chấm. Làm cùng trận async, chưa có code. Lý do ở [ADR 006](../adr/006-TinRiengQuaPostgres-PostgresConsumer.md), bảng và hàm SQL ở [Dữ liệu](data.md#lệnh-báo-tin).

1. Trong transaction lưu điểm, `game-api` gọi `notify_user(user_id, id, tin)`. Tin theo đúng [định dạng](#định-dạng-tin) ở trên.
2. Một trong hai Centrifugo lấy lệnh ra, gửi vào kênh rồi xoá lệnh.
3. Centrifugo tắt thì lệnh nằm chờ, bật lại thì gửi tiếp.

## Lưu ý khi viết code

- Token sai kênh làm ngắt cả kết nối (mã 3500), không chỉ hỏng kênh đó.
- API của Centrifugo có thể trả HTTP 200 mà bên trong là lỗi, nên phải đọc trường `error`.
- Đưa một người ra khỏi kênh thì dùng lệnh `unsubscribe` của Centrifugo. Lệnh `disconnect` sẽ ngắt mọi tab của họ.
- `quizstate` chỉ gửi tin đang lưu khi client subscribe kèm `since: { offset: 0, epoch: "" }`.
- Presence tính theo kết nối, nên phải gộp các tab của cùng một người và bỏ người xem. Người bị treo máy còn trong danh sách khoảng nửa phút.
- Tin join/leave có thể mất, chỉ dùng cho hiệu ứng ở sảnh.
- Khi trận live đang chạy, `game-api` gọi `GetPresence` mỗi 5 giây để biết ai còn kết nối, rồi phát `player.disconnected` hoặc `player.reconnected`. Gọi lỗi thì giữ danh sách cũ, không coi là mọi người đã rớt. Lỗi hai lần liền thì trận tạm dừng, xem phần dưới.
- Tên người chat do gateway gắn, không lấy từ client.
- Người chơi chỉ được cấp token `chat:room`; người xem được cấp cả hai. Quyền nhắn của người xem đổi theo giai đoạn trận, và phải chặn ở server, không chỉ ẩn ô nhập.
- Token kết nối và token kênh sống 15 phút. `centrifuge-js` tự xin token mới trước khi hết hạn qua `POST /sessions/{id}/realtime-token`; lần xin này cũng gia hạn quyền chat.

## Khi gateway hoặc Centrifugo ngừng

Luật cho người chơi ở [Luật chơi](../product/game-rules.md#server-truyền-tin-ngừng-giữa-trận). `game-api` làm như sau:

1. **Phát hiện:** phát tin đổi bước thất bại sau vài lần gửi lại cùng `id`, hoặc `GetPresence` trả `UNAVAILABLE` hai lần liền.
2. **Dừng:** ghi `paused_at` vào `snapshot`, ngừng đồng hồ của trận. `GET /state` và gửi đáp án vẫn chạy vì là REST.
3. **Thử lại:** gọi `GetPresence` mỗi 5 giây.
4. **Chạy tiếp:** cộng khoảng dừng vào hạn của bước đang chạy, tăng `state_version`, xoá `paused_at`, rồi phát lại trạng thái kèm hạn mới.
5. **Quá 5 phút** kể từ `paused_at`: huỷ trận với lý do `server_down`.

Trong lúc dừng, trình duyệt không nhận được tin báo. Đồng hồ trên máy có thể về 0 trước, khi đó màn hình chờ trạng thái mới chứ không tự coi là hết giờ.

## Quyền chat

Gateway không biết "người chơi" hay "người xem", chỉ biết ai được nhắn vào kênh nào:

1. `game-api` xin token kênh, gửi kèm `can_publish` và `display_name`.
2. Gateway lưu hai giá trị này vào Redis 1 theo kênh và người dùng, hết hạn cùng token.
3. Có tin chat, gateway tra Redis. Không thấy hoặc `can_publish` là `false` thì từ chối.
4. Trận bắt đầu, `game-api` gọi `SetCanPublish` để tắt quyền nhắn của người xem trong `chat:room` **trước** khi gửi câu đầu tiên. Trận kết thúc thì bật lại. Lỗi thì thử lại, và ghi log nếu vẫn không được.
5. Xin token giữa chừng thì `can_publish` tính theo giai đoạn hiện tại của trận.
6. Đổi vai ở sảnh thì `game-api` xin token mới để ghi đè quyền, rồi gọi `Unsubscribe` cho kênh không còn được nghe.

## Yêu cầu và kết quả thử

Service phải đạt năm điều:

- **Dùng lại được:** thêm app chat chỉ bằng YAML. Chưa thử, chờ có gateway.
- **Không mất tin:** đã thử mất kết nối 10 giây, nhận bù đủ 10/10 tin. Tắt một trong hai bản Centrifugo rồi bật lại cũng đủ.
- **Chịu tải 1.000 kết nối, p95 dưới 300 ms:** đã thử một bản, engine memory, p95 khoảng 150 ms. Client chạy cùng máy nên chưa tính độ trễ mạng.
- **Chạy nhiều bản:** đã thử trên `compose.yaml` với hai Centrifugo sau Traefik, bằng `make failover-check`. Tắt một bản khi đang gửi thì cả 12 người ở hai phòng nhận đủ, đúng thứ tự.
- **Theo dõi được:** Grafana đã hiện số kết nối, tin mỗi giây và độ trễ. Số tin bị chặn chờ có gateway.

Ngoài ra đã thử `realtime-gateway` thật (gRPC → Centrifugo + Redis Sentinel trong môi trường `make test-up`, chạy qua `go test -race -count=1 -tags=integration ./...`):

- 20 client nhận đủ 100 tin đúng thứ tự, p95 độ trễ khoảng 11 ms từ lúc gửi đến lúc nhận.
- Gửi lại cùng `id` thì client chỉ nhận một lần.
- Hai bản gateway chạy song song, tắt một bản thì bản còn lại vẫn gửi bình thường.
- Sai khoá app hoặc sai kênh đều bị chặn (`UNAUTHENTICATED` / `PERMISSION_DENIED`).
- Gateway tắt thì lệnh `Publish` báo lỗi ngay trong deadline trong khi WebSocket client vẫn giữ kết nối; bật lại và gửi lại cùng `id` thì tin chỉ tới một lần.
