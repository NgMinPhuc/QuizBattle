# Báo cáo review tài liệu thiết kế: Quiz Battle (v0.12)

- **Tài liệu chính được review:** `/Users/blake/Desktop/tai-lieu/quiz-battle-docs.html` (phiên bản 0.12)
- **Tài liệu đối chiếu:**
  - `/Users/blake/Desktop/README.md` (yêu cầu OJT & rubric chấm điểm)
  - `/Users/blake/Desktop/tai-lieu/quiz-battle-wireframe-v2.html` (wireframe v2)
  - `/Users/blake/Desktop/tai-lieu/ojt-quiz-battle-ke-hoach-chi-tiet.html` (kế hoạch 5 tuần)
- **Phạm vi giữ nguyên (không mở lại):** REST (trình duyệt → backend), gRPC (backend → gateway), Centrifugo, Traefik, refresh token trong PostgreSQL, SeaweedFS cho ảnh, không làm bot.

---

## Tổng quan nhanh

| Mức độ | Số lượng phát hiện |
|---|---|
| **Cao** | 10 |
| **Vừa** | 9 |
| **Thấp** | 4 |
| **Tổng** | **23** |

---

## Mức độ: Cao

### 1. Mâu thuẫn về thời điểm ghi `session_answers` làm vô hiệu hoá ràng buộc DB và có nguy cơ mất đáp án khi crash
- **Mức độ:** Cao
- **Mục:** Mục 3.3 (`FR-G13`), Mục 8.1 (`session_answers`), Mục 8.2 (`Redis`)
- **Trích dẫn:**
  - Mục 3.3 (`FR-G13`): *"Lưu kết quả và từng câu trả lời khi game (hoặc lượt chơi) kết thúc."*
  - Mục 8.1 (`session_answers`): *"(session_id, question_id, user_id, attempt_no) duy nhất: chặn trả lời hai lần ở tầng DB"*
  - Mục 8.2 (`Redis`): *"Bản chụp trạng thái game live (JSON), ghi mỗi lần đổi bước"*
- **Vì sao là vấn đề:**
  1. Nếu `session_answers` chỉ được ghi vào PostgreSQL **khi game kết thúc**, thì ràng buộc `UNIQUE` ở tầng DB không thể chặn trả lời hai lần trong lúc câu hỏi đang mở. Việc chặn trùng bắt buộc phải nằm trong bộ nhớ của goroutine phòng chơi.
  2. Snapshot Redis chỉ ghi *mỗi lần đổi bước* (ví dụ lúc mở câu hoặc lúc reveal). Nếu `game-api` khởi động lại giữa bước `QUESTION_OPEN`, toàn bộ đáp án đã trả `202 Accepted` trong câu đó sẽ biến mất.
  3. Ngoài ra, tài liệu chưa nêu cách phục hồi timer cho các game ở trạng thái `LOBBY` có `start_at` trong tương lai khi `game-api` khởi động lại.
- **Đề xuất sửa:**
  - Chọn rõ một chiến lược nhất quán: hoặc **ghi từng đáp án vào PostgreSQL ngay khi nhận `POST /answers`** (khi đó ràng buộc `UNIQUE` ở DB mới có tác dụng thật, và không mất đáp án khi crash; 50 người/phòng hoàn toàn trong ngưỡng chịu tải của Postgres), hoặc ghi rõ tầng bộ nhớ chặn trùng và chấp nhận mất đáp án câu đang mở nếu crash.
  - Bổ sung quy tắc khi `game-api` khởi động: quét bảng `game_sessions` có `status = 'lobby'` để nạp lại lịch `start_at`.

---

### 2. Mâu thuẫn kiến trúc `realtime-gateway` giữa sơ đồ triển khai, bảng container và Publish Proxy
- **Mức độ:** Cao
- **Mục:** Mục 7.1, Mục 7.2, Mục 12 (`FR-O2`, `FR-O3`)
- **Trích dẫn:**
  - Mục 7.2 (bảng Container): *"realtime-gateway | Service Go mỏng: ... chỉ nhận gRPC từ game-api, không mở ra ngoài | 9090"*
  - Mục 7.2 (bảng Realtime gateway): *"Namespace chat bật publish proxy: Centrifugo hỏi gateway trước khi phát. Gateway kiểm tra khoá kênh và rate limit, rồi trả lại tin đã bọc định dạng chuẩn hoặc từ chối."*
  - Mục 12 (`FR-O2`, `FR-O3`): *"GET /healthz cho từng service... /metrics định dạng Prometheus ở backend và gateway"*
- **Vì sao là vấn đề:**
  1. Mâu thuẫn trực tiếp: nếu Centrifugo gọi vào `realtime-gateway` qua publish proxy, thì gateway **không chỉ nhận gRPC từ `game-api`** mà còn phải mở endpoint (HTTP hoặc gRPC proxy) để **Centrifugo gọi ngược lại**.
  2. Trong sơ đồ triển khai (SVG mục 7.2), chỉ có mũi tên một chiều `realtime-gateway → centrifugo (HTTP API)`, thiếu hẳn mũi tên ngược `centrifugo → realtime-gateway (publish proxy)` (trong khi sơ đồ thành phần mục 7.1 lại có).
  3. Gateway cần phục vụ `GET /healthz` và `/metrics` nên bắt buộc phải chạy thêm một HTTP server nội bộ (khác cổng gRPC `9090`), nhưng bảng container chỉ ghi mỗi cổng `9090`.
- **Đề xuất sửa:**
  - Cập nhật bảng container và sơ đồ triển khai mục 7.2: ghi rõ `realtime-gateway` mở 2 cổng nội bộ (ví dụ `:9090` cho gRPC từ `game-api` và `:8081` cho HTTP publish proxy từ Centrifugo + `/healthz` + `/metrics`), và thêm mũi tên publish proxy từ Centrifugo về gateway.

---

### 3. Lỗ hổng thiết kế `chat` qua Publish Proxy: không có nguồn tin cậy cho `nickname` và mâu thuẫn với `SetChannelLock`
- **Mức độ:** Cao
- **Mục:** Mục 3.3 (`FR-G27`), Mục 7.2, Mục 10.1, Mục 10.3
- **Trích dẫn:**
  - Mục 3.3 (`FR-G27`): *"trong bước QUESTION_OPEN không ai gửi được tin chữ, kể cả người xem và người đã trả lời; emote cố định vẫn gửi được... Cách chặn: backend gọi SetChannelLock; gateway từ chối tin chữ khi Centrifugo hỏi qua publish proxy (mục 7.2). Gateway chỉ biết 'kênh đang khoá', không biết câu hỏi."*
  - Mục 10.3: *"emote.sent | room | nickname, emote_id"*
  - Mục 10.1: *"Namespace quiz: client không được tự publish; mọi thao tác đi qua REST để backend kiểm luật."*
- **Vì sao là vấn đề:**
  1. **Giả mạo `nickname` trong chat:** Khi trình duyệt publish trực tiếp lên `chat:room.{sessionId}`, Centrifugo chỉ gửi `user` (`user_id`) vào publish proxy request, **không biết `nickname`** của người chơi trong phiên game đó (vì `nickname` là dữ liệu nghiệp vụ của `game-api`). Nếu tin cậy `nickname` do client tự gửi trong payload thì ai cũng giả mạo được người khác; nếu để gateway truy vấn DB game thì vi phạm nguyên tắc "gateway không đọc dữ liệu game".
  2. **Mâu thuẫn cơ chế khoá chat vs emote:** Nếu `emote.sent` đi qua kênh `quiz:room` (như mục 10.3), thì client không publish được lên `quiz` (mục 10.1) → phải có REST API cho emote (hiện chưa có), và lúc đó `SetChannelLock` trên `chat:room` chỉ cần chặn *toàn bộ* publish là xong. Ngược lại, nếu emote đi qua `chat:room`, thì gateway buộc phải đọc cấu trúc payload để phân biệt "tin chữ" vs "emote", phá vỡ tính tổng quát của gateway.
  3. **Trạng thái khoá lưu ở đâu:** Không nói rõ `SetChannelLock` lưu trong RAM gateway hay Redis. Nếu lưu RAM thì gateway restart là mất khoá; nếu `game-api` crash giữa `QUESTION_OPEN` mà không có TTL trên khoá thì phòng chat bị khoá vĩnh viễn.
- **Đề xuất sửa:**
  - Nhúng `nickname` vào claim `info` của **subscription token** kênh `chat:room.{sessionId}` khi `game-api` gọi `IssueSubscriptionToken` (Centrifugo hỗ trợ `chan_info` trong subscription JWT và tự đính kèm vào publish proxy / publication). Như vậy `gateway` vẫn không cần biết DB game mà vẫn chống giả mạo nickname.
  - Tách rõ: emote gửi qua `POST /api/sessions/{id}/emotes` (backend kiểm tra rate limit rồi publish `emote.sent` lên `quiz:room.{sessionId}`); khi khoá chat, `SetChannelLock` chặn **mọi** client publish trên `chat:room.{sessionId}` và lưu cờ khoá trong Redis có TTL (ví dụ `time_limit_sec + 5s`).

---

### 4. Thiếu nhiều REST API thiết yếu cho các tính năng Cơ bản và Nhóm A
- **Mức độ:** Cao
- **Mục:** Mục 3.3 (`FR-G3`, `FR-G4`, `FR-G15`, `FR-G18`), Mục 5.1, Mục 9, Mục 10.2, Mục 10.3
- **Trích dẫn:**
  - Mục 5.1: *"Vào sảnh, mỗi người chọn Người chơi hoặc Người xem, và đổi được tự do khi game còn ở LOBBY"*
  - Mục 10.2: *"Thư viện realtime-client: kết nối, tự nối lại, lấy lại token khi hết hạn"*
  - Mục 3.3 (`FR-G15`): *"Power-up ... nhân đôi điểm câu này ... loại bớt hai đáp án sai (chỉ cho câu single); bảo vệ chuỗi"*
  - Mục 3.3 (`FR-G18`): *"Báo cáo cho host: tỷ lệ đúng từng câu, câu khó nhất, điểm và thời gian từng người, xuất CSV."*
- **Vì sao là vấn đề:** Bảng REST API ở Mục 9 thiếu hoàn toàn các endpoint sau, khiến frontend không thể nối luồng:
  1. **Đổi vai trò ở sảnh chờ (`LOBBY`)** và trường `role` trong `POST /sessions/{id}/join` / `POST /sessions/join-by-pin`.
  2. **Làm mới token realtime** (connection token & subscription token của Centrifugo): token kết nối là ngắn hạn (Mục 11), nên nếu sảnh chờ mở trước 30 phút hoặc trận kéo dài hơn TTL thì client không có API nào để xin lại token (ngoài việc gọi lại `/join` vốn bị chặn khi game đã bắt đầu).
  3. **Kích hoạt Power-up**, đặc biệt là *"loại bớt hai đáp án sai"*: người chơi phải kích hoạt **trước khi nộp đáp án** để server trả về 2 `choice_id` sai cần ẩn; và `POST /sessions/{id}/answers` cũng không có trường `powerup` cho *"nhân đôi điểm"* / *"bảo vệ chuỗi"*.
  4. **Gửi emote** (vì `emote.sent` nằm ở kênh `quiz:room`, client không được tự publish).
  5. **Báo cáo host & xuất CSV** (`GET /sessions/{id}/report`, `GET /sessions/{id}/report.csv`).
  6. **"Chơi ngay"** (`POST /sessions/quick-join` hoặc quy định rõ cách client chọn game từ `GET /sessions?status=open`).
- **Đề xuất sửa:** Bổ sung đầy đủ các endpoint và request/response field còn thiếu vào Mục 9 (ví dụ `PATCH /sessions/{id}/role`, `POST /realtime/token` hoặc `POST /sessions/{id}/realtime-token`, `POST /sessions/{id}/powerups`, trường `role` trong `/join`, `POST /sessions/{id}/emotes`, `GET /sessions/{id}/report?format=csv`).

---

### 5. Kênh `quiz:user.{userId}` dùng chung toàn cục nhưng sự kiện thiếu `session_id`, dễ xung đột nhiều tab
- **Mức độ:** Cao
- **Mục:** Mục 7.2, Mục 10.1, Mục 10.3, Mục 17
- **Trích dẫn:**
  - Mục 10.1: *"quiz:user.{userId} | Chính user đó | Chỉ backend (qua gateway)"*
  - Mục 10.3: *"user.answer_result | user | correct, points, streak, rank"*, *"question.opened | room (live) · user (async) | index, total, text, type..."*
  - Mục 7.2: *"rpc Disconnect(DisconnectRequest) returns (google.protobuf.Empty); // user_id, channel"*
- **Vì sao là vấn đề:**
  1. Kênh `quiz:user.{userId}` dùng chung cho **mọi** game live, mọi lượt async, và cả tiến độ AI soạn câu hỏi (Mục 17), nhưng payload các sự kiện trong Mục 10.3 không hề có trường `session_id` (hay `attempt_id`). Nếu người dùng mở 2 tab (ví dụ 1 tab chơi async, 1 tab xem/chơi live), tin đẩy xuống sẽ lẫn lộn giữa các màn hình.
  2. Khi một game bị huỷ và backend gọi `Disconnect(user_id, "quiz:user.{userId}")`, lệnh này sẽ ngắt kênh user của người đó trên tất cả các tab/game khác đang mở.
- **Đề xuất sửa:**
  - Cách sạch nhất: tách kênh riêng theo phiên dạng `quiz:session.{sessionId}.user.{userId}` cho các sự kiện trong trận (độc lập từng game, `Disconnect` không ảnh hưởng phiên khác), hoặc tối thiểu bắt buộc có `session_id` (và `attempt_id` với async) trong mọi payload gửi trên `quiz:user.{userId}` và không gọi `Disconnect` lên kênh user toàn cục khi huỷ một phòng.

---

### 6. Lỗ hổng timing ở bước `QUESTION_OPEN`: grace period 300ms có thể mở sau khi đáp án đã công bố
- **Mức độ:** Cao
- **Mục:** Mục 3.3 (`FR-G8`), Mục 5.1, Mục 13
- **Trích dẫn:**
  - Mục 3.3 (`FR-G8`): *"từ chối khi đã hết giờ (cho phép trễ ≤ 300 ms do mạng)."*
  - Mục 5.1: *"QUESTION_OPEN (T giây) ──hết giờ (hoặc ai cũng đã trả lời)──▶ REVEAL (5s)"*
  - Mục 13: *"ANSWER_GRACE_MS=300"*
- **Vì sao là vấn đề:**
  1. Nếu server chuyển ngay sang `REVEAL` và phát `answer.revealed` tại thời điểm `T`, trong khi vẫn nhận đáp án đến `T + 300ms`, người chơi có mạng nhanh (độ trễ < 50ms) có thể **nhận được đáp án đúng từ `REVEAL` rồi mới gửi `POST /answers`** trong khoảng `T` → `T + 300ms` và vẫn được tính đúng.
  2. Nếu thời gian thực `t` vượt `T` (ví dụ `T + 250ms`), công thức `1 - 0.5 * t / T` ở Mục 5.2 sẽ cho ra điểm nhỏ hơn 500 (không khớp mô tả *"sát giờ ≈ 500"*).
  3. Ngoài ra, điều kiện kết thúc sớm *"hoặc ai cũng đã trả lời"* không nói rõ có tính người chơi đang mất kết nối không (vì Mục 5.4 giữ chỗ tới hết game → chỉ cần 1 người rớt mạng là câu hỏi không bao giờ kết thúc sớm được).
- **Đề xuất sửa:**
  - Tách rõ mốc `ends_at` (hiển thị cho client = `opened_at + T`) và mốc đóng nhận đáp án ở server = `ends_at + ANSWER_GRACE_MS`; **chỉ chuyển sang `REVEAL` và phát đáp án đúng sau khi đã qua `ends_at + ANSWER_GRACE_MS`**. Khi chấm điểm, kẹp `t = min(t, T)`.
  - Làm rõ điều kiện kết thúc sớm: chỉ tính những người chơi chưa chủ động rời (và cân nhắc chỉ tính người đang online, hoặc chấp nhận chờ hết `T`).

---

### 7. Mâu thuẫn cơ bản về chế độ Async ("không realtime" nhưng phụ thuộc WebSocket) và cơ chế đồng hồ server chưa rõ
- **Mức độ:** Cao
- **Mục:** Mục 1.2, Mục 5.1, Mục 5.4, Mục 9, Mục 10.1, Mục 10.3
- **Trích dẫn:**
  - Mục 1.2: *"Async (không realtime)"* · *"Số người: Không giới hạn cứng"*
  - Mục 5.1: *"mỗi câu có đồng hồ riêng T giây; hết giờ không trả lời = 0 điểm và sang câu kế... Đồng hồ chạy ở server, không dừng khi người chơi mất mạng hay đóng trang."*
  - Mục 5.4: *"game async không phụ thuộc [Redis] vì trạng thái ở DB."*
  - Mục 9 (`POST /answers`): *"async: gửi ngay qua kênh riêng kèm câu kế tiếp"*
  - Mục 10.1: *"Game async không dùng kênh room cho câu hỏi (mỗi người một nhịp): câu hỏi và kết quả đi qua kênh user, kênh room chỉ báo cập nhật bảng xếp hạng."*
- **Vì sao là vấn đề:**
  1. Mục 1.2 khẳng định Async là **"không realtime"**, nhưng thiết kế ở Mục 9 và Mục 10 lại buộc người chơi Async phải giữ kết nối WebSocket Centrifugo để nhận từng câu hỏi (`question.opened`) và kết quả (`user.answer_result`). Nếu rớt WebSocket 1 giây ngay lúc bấm nộp, người chơi nhận `202 Accepted` nhưng bị treo không nhận được câu tiếp theo.
  2. Nếu không giới hạn số người chơi Async và trạng thái chỉ lưu ở DB (không giữ goroutine trong RAM như Live), thì **ai là bên kích hoạt sự kiện `question.closed` và gửi câu tiếp theo khi người chơi hết giờ mà không nộp bài?**
  3. Khi người chơi đóng trình duyệt 10 phút rồi mở lại ở một game Async 10 câu × 20 giây: liệu chỉ câu đang mở (`served_at`) bị tính quá giờ hay toàn bộ các câu còn lại cũng trôi qua hết? Tài liệu chỉ ghi *"câu đã quá giờ coi là bỏ lỡ"*, gây hiểu nhầm lớn khi code.
- **Đề xuất sửa:**
  - Đổi hoàn toàn luồng câu hỏi Async sang **REST thuần** (đúng nghĩa "không realtime" ở Mục 1.2): `POST /sessions/{id}/attempts` trả ngay câu 1 + `ends_at`; `POST /sessions/{id}/answers` trả HTTP `200 OK` gồm kết quả câu vừa nộp + câu tiếp theo (hoặc `GET /sessions/{id}/state` tự chốt câu quá giờ theo `served_at + T` rồi cấp câu kế tiếp). WebSocket trong Async chỉ dùng tuỳ chọn cho `leaderboard.updated` (hoặc polling).
  - Quy định rõ: trong Async, đồng hồ mỗi câu chỉ bắt đầu khi câu đó được cấp (`served_at`), nên đóng tab chỉ làm mất câu hiện tại, không làm cháy các câu chưa mở.

---

### 8. Thiếu cơ chế bất biến / snapshot cho Quiz: sửa hoặc xoá quiz sẽ phá hỏng game đang chạy và lịch sử
- **Mức độ:** Cao
- **Mục:** Mục 3.2 (`FR-C1`), Mục 8.1 (`quizzes`, `questions`, `choices`, `game_sessions`, `session_answers`)
- **Trích dẫn:**
  - Mục 3.2 (`FR-C1`): *"CRUD quiz: tiêu đề, mô tả; chỉ chủ sở hữu được sửa/xoá"*
  - Mục 8.1: *"game_sessions: id, quiz_id, ..."*, *"session_answers: id, session_id, question_id, ..., choice_ids (mảng)"*
- **Vì sao là vấn đề:**
  - `game_sessions` tham chiếu trực tiếp `quiz_id`, còn `session_answers` tham chiếu trực tiếp `question_id` và `choice_ids`.
  - Nếu host sửa nội dung câu hỏi, đổi đáp án đúng, hoặc xoá một câu/quiz **sau khi đã tạo game hoặc sau khi game đã kết thúc**, thì: (a) game đang chạy hoặc game async đang mở sẽ bị lỗi/lệch đáp án, (b) báo cáo và màn xem lại lịch sử của các lớp cũ sẽ hiển thị sai nội dung hoặc lỗi khoá ngoại (FK).
- **Đề xuất sửa:**
  - Bổ sung quy tắc rõ trong Mục 8.1: khi tạo `game_sessions`, lưu bản chụp câu hỏi + đáp án (`questions_snapshot jsonb`) vào `game_sessions` (hoặc tạo phiên bản `quiz_version` bất biến); và dùng soft-delete (`deleted_at`) cho `quizzes` / `questions` thay vì xoá cứng.

---

### 9. Phạm vi "Cơ bản" quá lớn và kế hoạch 5 tuần quá tải cho 1 intern (lệch lộ trình README)
- **Mức độ:** Cao
- **Mục:** Mục 3, Mục 7.2, đối chiếu `README.md` (Mục 4.2, Mục 5) và `ojt-quiz-battle-ke-hoach-chi-tiet.html` (Tuần 1–4)
- **Trích dẫn:**
  - Mục 3.1 (`FR-U8`): *"Người xem game live... | Cơ bản"*
  - Mục 3.3 (`FR-G12`): *"Mất kết nối, rời, tải lại trang... trả snapshot trạng thái để vào lại | Cơ bản"*
  - Mục 3.3 (`FR-G25`, `FR-G26`): *"Dùng lại quiz... lọc theo nhãn lớp... Mở lại cho lớp khác | Cơ bản"*
  - `README.md` Mục 4.2 (Tính năng nâng cao — cộng điểm): *"Kết nối lại vào trận đang chơi khi mất mạng hoặc tải lại trang."*, *"Người xem (spectator) theo dõi trận đang diễn ra."*
  - `README.md` Mục 5: *"Tuần 1 (không tính vào sprint): onboarding và nghiên cứu Centrifugo. Từ tuần 2, phần phát triển chia thành 2 sprint... Sprint 1 (tuần 2–3)... Sprint 2 (tuần 4–5)"*
  - File kế hoạch (Tuần 1): *"Thứ 2–6: docker compose (Postgres, Redis, Centrifugo, Traefik), đọc docs Centrifugo, học gRPC + proto, PRD + wireframe + architecture.md + CONVENTIONS.md + AGENTS.md, đăng ký/đăng nhập JWT+refresh, gateway gRPC, POST /sessions, vào game nhận tin realtime, demo."*
- **Vì sao là vấn đề:**
  1. Phần **Cơ bản** hiện ôm quá nhiều thứ không bắt buộc trong README: 2 chế độ chơi hoàn toàn khác nhau (Live + Async), 4 loại câu hỏi (gồm cả `multi` và `text` chuẩn hoá tiếng Việt), Người xem (Spectator — README xếp vào Nâng cao), Reconnect vào lại trận (README xếp vào Nâng cao), Quản lý lớp + Mở lại cho lớp khác, cộng với 8 container Docker và gateway gRPC + publish proxy.
  2. File kế hoạch nhồi khối lượng 2–3 tuần vào **Tuần 1** (trong khi README dành Tuần 1 để onboarding và nghiên cứu Centrifugo), và nhồi cả 12+ tính năng Nhóm A & B vào Tuần 4 (riêng Thứ 5 Tuần 4 làm cùng lúc: Báo cáo host + Xuất CSV + Upload ảnh SeaweedFS + Giải thích + Chuộc lỗi). Rất dễ vỡ tiến độ ngay từ cuối Tuần 2 và ảnh hưởng chất lượng code/test (30 điểm Rubric).
- **Đề xuất sửa:**
  - Thu gọn nhóm **Cơ bản** đúng sát README để bảo toàn điểm bắt buộc:
    - Giữ **Live** là Cơ bản; chuyển **Async**, **Người xem (`FR-U8`)**, **Nhãn lớp / Mở lại (`FR-G25`, `FR-G26`)** sang **Nhóm A**.
    - Trong `FR-C2`: đưa `single` + `truefalse` vào Cơ bản, chuyển `multi` + `text` sang Nhóm A (vẫn thiết kế schema hỗ trợ sẵn).
  - Căn lại kế hoạch 5 tuần bám đúng Sprint 1 (Tuần 2–3) và Sprint 2 (Tuần 4–5) của README; giảm tải Tuần 1 xuống đúng mức onboarding + PoC Centrifugo + PRD/wireframe.

---

### 10. Thiếu phần giải thích lý do chọn JWT + refresh token thay vì session (yêu cầu trực tiếp của README và Rubric)
- **Mức độ:** Cao
- **Mục:** Mục 0, Mục 11, Mục 15, đối chiếu `README.md` (Mục 3, Mục 6)
- **Trích dẫn:**
  - `README.md` Mục 3: *"xác thực bằng session hoặc JWT token, intern tự chọn và giải thích lý do."*
  - `README.md` Mục 6 (Rubric — Kiến trúc thiết kế, 20 điểm): *"có giải thích quyết định thiết kế"*
  - Mục 15: *"Tài khoản bcrypt; xác thực bằng JWT hoặc session (tự chọn và giải thích lý do)"*
- **Vì sao là vấn đề:**
  - Tài liệu đã chốt dùng JWT ngắn hạn + refresh token lưu PostgreSQL ở Mục 0 và Mục 11, nhưng **không có đoạn nào giải thích vì sao chọn JWT + refresh token thay vì server-side session** (Mục 11.1 chỉ giải thích vì sao lưu refresh token ở Postgres thay vì Redis).
  - Hơn nữa, Mục 15 vẫn ghi kiểu chưa chốt (*"JWT hoặc session (tự chọn và giải thích lý do)"*), dễ bị mentor trừ điểm ở tiêu chí giải thích quyết định thiết kế.
  - Lưu ý thêm: file kế hoạch ghi lý do ngắn *"Hợp với WebSocket, dễ mở rộng"* — lý do này chưa chính xác về kỹ thuật vì WebSocket của Centrifugo dùng **token riêng do `realtime-gateway` ký**, không dùng access JWT của `game-api`.
- **Đề xuất sửa:**
  - Sửa Mục 15 cho khớp quyết định đã chốt ở Mục 0.
  - Thêm 1 bảng/đoạn ngắn ở Mục 11 giải thích thẳng thắn trade-off giữa JWT + refresh token (stateless khi xác thực API thường, giảm tải query DB mỗi request, chuẩn bị sẵn cho client mobile/native sau này) với server-side session (đơn giản hơn, thu hồi tức thì) và cách bù nhược điểm thu hồi bằng access token ngắn (15 phút) + refresh token xoay vòng trong PostgreSQL.

---

## Mức độ: Vừa

### 11. Proxy ảnh qua `game-api` (`/api/media/{tên}`) thiếu caching, chưa chống decompression bomb và chưa dọn ảnh mồ côi
- **Mức độ:** Vừa
- **Mục:** Mục 4, Mục 8.3, Mục 9
- **Trích dẫn:**
  - Mục 8.3: *"Tải lên: POST /api/uploads; chỉ nhận JPEG, PNG, WebP, tối đa 2 MB; game-api kiểm tra nội dung thật, thu nhỏ, đặt tên ngẫu nhiên rồi ghi vào bucket quiz-images. Hiển thị: GET /api/media/{tên}, game-api đọc từ SeaweedFS và trả về."*
  - Mục 4: *"API thường p95 < 200 ms."*
- **Vì sao là vấn đề:**
  1. **Nghẽn cổ chai lúc mở câu hỏi:** Khi `question.opened` phát xuống 50 người chơi cùng lúc, cả 50 trình duyệt gọi `GET /api/media/{tên}` trong cùng một giây. Nếu `game-api` đọc từ SeaweedFS và stream lại không có `Cache-Control: public, max-age=31536000, immutable` (hoặc reverse-proxy cache), băng thông và goroutine của `game-api` sẽ tăng vọt đúng thời điểm cần giữ `p95 < 200ms`.
  2. **Decompression bomb (OOM):** Một ảnh PNG < 2MB vẫn có thể giải nén ra hàng chục nghìn pixel gây tràn RAM, làm sập cả process `game-api` (và kéo sập toàn bộ game live đang giữ trong bộ nhớ).
  3. **Rác lưu trữ:** Host tải ảnh lên rồi không lưu câu hỏi, hoặc xoá quiz/thay ảnh khác → ảnh cũ nằm mãi trong SeaweedFS.
- **Đề xuất sửa:**
  - Với `GET /api/media/{tên}`: đặt `Cache-Control: public, max-age=31536000, immutable` + `ETag`, và preload ảnh ở bước `QUESTION_INTRO` (3s) hoặc trả URL có cache.
  - Khi upload: dùng `image.DecodeConfig` kiểm tra kích thước pixel tối đa (ví dụ ≤ 4096×4096) trước khi decode toàn bộ ảnh; giới hạn số lần upload/user; bổ sung ghi chú dọn ảnh mồ côi (hoặc xoá ảnh cũ khi sửa/xoá câu hỏi).

---

### 12. Race condition ở bộ đếm `seq` (Redis INCR) và chồng chéo với cơ chế recovery của Centrifugo
- **Mức độ:** Vừa
- **Mục:** Mục 7.2, Mục 10.2, Mục 3.4 (`FR-R5`)
- **Trích dẫn:**
  - Mục 7.2: *"gateway bọc thành định dạng chuẩn (v, app, type, id, seq, ts, data, seq tăng bằng Redis INCR theo kênh) rồi gọi API HTTP của Centrifugo."*
  - Mục 10.2: *"kiểm tra seq do gateway cấp (phát hiện khoảng trống thì gọi lại GET /state)"*
- **Vì sao là vấn đề:**
  - Nếu có 2 lời gọi `Publish` gần như đồng thời lên cùng 1 kênh (ví dụ `question.progress` và `emote.sent`, hoặc `chat`), request A lấy `seq=12`, request B lấy `seq=13`, nhưng HTTP request của B đến Centrifugo trước A → client nhận `seq=13` trước `seq=12`, tưởng bị mất tin nên gọi `GET /state` thừa, rồi sau đó lại nhận `seq=12` ngược thứ tự.
  - Đồng thời, bản thân Centrifugo đã có `offset` tăng nghiêm ngặt cho từng stream để chạy `recovery` (`FR-R5`). Duy trì song song hai bộ đếm thứ tự làm tăng độ phức tạp và dễ sinh bug.
- **Đề xuất sửa:**
  - Hoặc tận dụng trực tiếp `offset` + `recovery` của Centrifugo để phát hiện mất tin (nếu recovery thất bại mới gọi `GET /state`), hoặc nếu giữ `seq` ở gateway để thống nhất định dạng tin chuẩn thì cần serialize publish theo kênh (hoặc ghi rõ client cho phép tin đến lệch thứ tự ngắn hạn và chỉ dùng `seq` để phát hiện thiếu sau một khoảng chờ ngắn).

---

### 13. Mâu thuẫn phân quyền `GET /sessions/{id}/state` chặn Người xem, và ví dụ phản hồi `/join` thiếu `mode` + kênh `chat`
- **Mức độ:** Vừa
- **Mục:** Mục 9, Mục 10.1, Mục 10.4
- **Trích dẫn:**
  - Mục 9 (bảng REST API): *"GET /sessions/{id}/state | Snapshot để vào lại: câu hiện tại, giờ còn lại, điểm, hạng | Có (người chơi)"*
  - Mục 10.4: *"Người xem vào giữa game cũng dùng cách này để hiện đúng câu và thời gian còn lại của câu đang mở."*
  - Mục 9 (ví dụ Vào game): *"// async: 'mode': 'async'... phản hồi join bên dưới cũng có 'mode'"*, nhưng JSON ngay bên dưới chỉ có:
    `{ "session_id": 301, "realtime": { "url": "...", "token": "...", "channels": [ { "name": "quiz:room.301", "token": "..." }, { "name": "quiz:user.7", "token": "..." } ] } }`
- **Vì sao là vấn đề:**
  1. Nếu `GET /sessions/{id}/state` chỉ cho phép `người chơi`, thì **người xem** vào giữa trận hoặc F5 sẽ nhận `403 Forbidden`, không đồng bộ được câu đang mở.
  2. Ví dụ JSON phản hồi `/join` thiếu hẳn trường `"mode"` (trái với chú thích ngay phía trên) và thiếu token cho kênh `chat:room.301` (dù Mục 10.1 yêu cầu mọi kênh đều cần subscription token).
- **Đề xuất sửa:**
  - Sửa quyền `GET /sessions/{id}/state` thành `Có (người chơi, người xem, host)`.
  - Bổ sung `"mode": "live"`, `"role": "player"` và phần tử `{ "name": "chat:room.301", "token": "eyJ..." }` vào ví dụ JSON của `/join` ở Mục 9.

---

### 14. Thiếu sót khi đối chiếu `README.md` Mục 4.1: định nghĩa thắng/thua/hoà, xử thua khi mất kết nối, và trường hợp rỗng của "Chơi ngay"
- **Mức độ:** Vừa
- **Mục:** Mục 3.1 (`FR-U4`), Mục 3.3 (`FR-G3`), Mục 5.2, Mục 5.4, Mục 15, đối chiếu `README.md` Mục 4.1
- **Trích dẫn:**
  - `README.md` Mục 4.1: *"Xác định thắng / thua / hoà và hiển thị kết quả cho cả 2 người. Đầu hàng; đối thủ rời trận hoặc mất kết nối quá thời gian cho phép thì xử thua."*
  - Mục 3.1 (`FR-U4`): *"Lịch sử đấu: danh sách phiên, điểm, hạng, thắng/thua"*
  - Mục 5.2: *"Xếp hạng: điểm giảm dần; bằng điểm thì tổng thời gian trả lời nhỏ hơn xếp trên"*
  - Mục 3.3 (`FR-G3`): *"Nút 'Chơi ngay' xếp người chơi vào một game ở đây."*
- **Vì sao là vấn đề:**
  1. **Thắng/thua/hoà chưa được định nghĩa:** Trong một trận 50 người, hạng mấy được tính là "thắng" trong `FR-U4` (chỉ hạng 1 hay top 3)? Nếu 2 người bằng cả điểm lẫn tổng thời gian trả lời (ví dụ cả hai cùng 0 điểm) thì xếp đồng hạng (hoà) hay xử lý thế nào?
  2. **Mất kết nối quá giờ:** Mục 5.4 giữ chỗ tới hết game, không có ngưỡng timeout xử thua; cũng chưa rõ nếu tất cả người chơi đều rời trận (hoặc chỉ còn 1 người khi chơi 2 người) thì trận có kết thúc sớm không hay vẫn chạy hết các câu còn lại.
  3. **"Chơi ngay" khi không có game mở:** Chưa mô tả hệ thống làm gì nếu trang Cộng đồng không có game nào đang mở, hoặc ưu tiên game Live hay Async khi cả hai cùng có.
- **Đề xuất sửa:**
  - Định nghĩa rõ trong Mục 5.2: thắng = hạng 1 (hoặc đồng hạng 1 nếu bằng cả điểm và tổng thời gian); với `FR-U4` hiển thị hạng (ví dụ `#2/32`) kèm nhãn thắng/hoà cho hạng 1.
  - Bổ sung trong Mục 5.4: nếu trong game Live toàn bộ người chơi đã chủ động rời (còn 0 người chơi) thì kết thúc game sớm (`FINISHED`).
  - Bổ sung quy tắc cho nút "Chơi ngay": ưu tiên game Live `listed` sắp bắt đầu nhất còn chỗ → nếu không có thì chọn game Async `listed` đang mở → nếu vẫn không có thì thông báo và gợi ý tạo game mới.

---

### 15. Một số điểm yếu bảo mật: `FR-G20` chưa có cơ chế thực thi, `POST /auth/logout` đòi access token, và ID tuần tự
- **Mức độ:** Vừa
- **Mục:** Mục 3.3 (`FR-G20`), Mục 9, Mục 11
- **Trích dẫn:**
  - Mục 3.3 (`FR-G20`): *"Chống gian lận cơ bản: một kết nối chơi mỗi tài khoản, giới hạn tốc độ gửi, đánh dấu đáp án nhanh bất thường."*
  - Mục 9: *"POST /auth/logout | Thu hồi refresh token | Có [Bearer access_token]"*
  - Mục 9 (ví dụ): *"session_id: 301"*, *"quiz_id: 12"*, *"question_id: 55"*
- **Vì sao là vấn đề:**
  1. **Một kết nối chơi mỗi tài khoản:** Centrifugo mặc định cho phép nhiều kết nối WebSocket cùng `user_id`, còn gửi đáp án lại đi qua REST dùng JWT (dùng được ở nhiều tab/máy cùng lúc). Tài liệu chưa giải thích cách phát hiện và ngắt kết nối cũ.
  2. **Logout khi access token hết hạn:** Nếu người dùng quay lại sau > 15 phút (access token đã hết hạn) và bấm Đăng xuất, yêu cầu `Authorization: Bearer` sẽ trả `401` khiến không thu hồi được cookie refresh token.
  3. **Rate limit PIN tách rời:** `GET /sessions/by-pin/{pin}` và `POST /sessions/join-by-pin` cần dùng chung một bộ đếm rate limit (và ghi rõ ngưỡng, ví dụ 5 lần/phút) để tránh bị dò PIN gấp đôi.
  4. **ID số nguyên tuần tự (`301`, `12`, `55`):** Dễ bị dò ID (IDOR) nếu có endpoint quên kiểm tra quyền và làm lộ quy mô dữ liệu, trong khi Mục 10.2 đã dùng sẵn ULID.
- **Đề xuất sửa:**
  - Cho `POST /auth/logout` xác thực bằng **refresh cookie** (giống `/auth/refresh`) để luôn thu hồi được phiên kể cả khi access token hết hạn.
  - Nêu rõ cách làm `FR-G20`: cấp `client_session_id` mỗi lần `/join` hoặc dùng `Disconnect` của gateway để đá kết nối cũ khi user kết nối mới (hoặc chuyển sang Nhóm B nếu không cần thiết).
  - Cân nhắc dùng UUIDv7/ULID cho `session_id` và `quiz_id`.

---

### 16. Quy tắc tự bắt đầu khi phòng đầy (`max_players`) có thể khiến trận chạy sớm ngoài ý muốn
- **Mức độ:** Vừa
- **Mục:** Mục 3.3 (`FR-G1`, `FR-G5`), Mục 5.1
- **Trích dẫn:**
  - Mục 3.3 (`FR-G1`): *"số người tối đa (live: 2–50, mặc định 50) và tối thiểu (mặc định 2); live: giờ bắt đầu start_at"*
  - Mục 3.3 (`FR-G5`): *"Live: tự bắt đầu khi tới start_at hoặc khi phòng đầy"*
- **Vì sao là vấn đề:**
  - Nếu giáo viên tạo game cho lớp 30 học sinh (`max_players = 30`, `start_at = 19:00`), học sinh vào đủ 30 bạn lúc 18:52 thì trận tự chạy sớm 8 phút (khi giáo viên chưa kịp mở màn chiếu hoặc học sinh vừa vào chưa kịp đổi vai trò).
  - Trường hợp cực đoan: host đặt `max_players = 2`, vừa có người thứ 2 vào sảnh là trận nổ ngay lập tức, không kịp chat hay kiểm tra sảnh.
- **Đề xuất sửa:**
  - Khi phòng đầy trước `start_at`, chuyển sang đếm ngược ngắn (ví dụ 10–15 giây, phát `game.starting` với `start_at` mới) thay vì vào câu 1 ngay lập tức — hoặc thêm tuỳ chọn *"Tự bắt đầu ngay khi đủ người"* (mặc định tắt với game hẹn giờ).

---

### 17. File kế hoạch (`ojt-quiz-battle-ke-hoach-chi-tiet.html`) lỗi thời và mâu thuẫn nhiều chỗ với tài liệu v0.12
- **Mức độ:** Vừa
- **Mục:** Mục 0, Mục 3.3, Mục 8.3, Mục 12 đối chiếu toàn bộ `ojt-quiz-battle-ke-hoach-chi-tiet.html`
- **Trích dẫn:**
  - File kế hoạch (banner đầu trang): *"game do host tạo, public/private, live/async... mô hình ở `<a href='quiz-battle-docs.html#s16'>Tài liệu dự án, mục 7</a>`."*
  - File kế hoạch (Tóm tắt / Tính năng / Tuần 1, 3): vẫn dùng *"public hoặc private"*, không nhắc **SeaweedFS**, không nhắc **nhãn lớp (`class_label`)**, **mở lại cho lớp khác (`FR-G25/G26`)**, **khoá chat (`FR-G27`)**, **publish proxy**.
  - File kế hoạch (Rủi ro và thứ tự cắt): *"cắt từ dưới lên: kiểm thử tải → Google → nhập CSV / loại câu hỏi mới → power-up → nhiều vòng → loại trực tiếp → 'tấn công' → xem lại."*
  - File kế hoạch (Tuần 4 Thứ 3): *"Prometheus + Grafana trong compose; bật khôi phục tin của Centrifugo (A)"* — trong khi Tài liệu v0.12 xếp `FR-O4` (Prometheus + Grafana) và `FR-R5` (khôi phục tin) là **Nhóm B / Nâng cao**.
- **Vì sao là vấn đề:**
  - Nếu gửi cả bộ tài liệu cho mentor, mentor sẽ thấy file kế hoạch bị lệch phiên bản so với tài liệu thiết kế (vẫn còn khái niệm cũ `public/private`, thiếu hẳn container `SeaweedFS` trên sơ đồ và docker compose, có link chết `#s16` trỏ sang "Đoán ảnh" thay vì `#s7`, và nhắc tính năng `"tấn công"` không hề tồn tại trong tài liệu).
  - Thứ tự cắt trong file kế hoạch cắt `power-up` (Nhóm A) trước cả `nhiều vòng`, `loại trực tiếp`, `xem lại` (Nhóm B) — ngược với thứ tự ưu tiên đã đặt.
- **Đề xuất sửa:** Đồng bộ lại `ojt-quiz-battle-ke-hoach-chi-tiet.html` theo bản v0.12: sửa `#s16` → `#s7`, thay `public/private` bằng `listed (Cộng đồng)` + PIN, thêm SeaweedFS (hoặc ghi rõ thời điểm thêm), bỏ `"tấn công"`, chỉnh lại thứ tự cắt (cắt toàn bộ Nhóm B trước Nhóm A), và thống nhất mức độ của Prometheus/Grafana + recovery.

---

### 18. Lệch chi tiết giữa tài liệu v0.12 và Wireframe v2 (`quiz-battle-wireframe-v2.html`)
- **Mức độ:** Vừa
- **Mục:** Mục 3.1 (`FR-U5`), Mục 3.3 (`FR-G1`, `FR-G4`, `FR-G27`), Mục 6, Mục 8.1 đối chiếu `quiz-battle-wireframe-v2.html`
- **Trích dẫn:**
  - Tài liệu Mục 3.3 (`FR-G27`): *"Khoá chat khi câu hỏi đang mở (live, mặc định tắt)"* vs Wireframe (`S.create`): công tắc `Khoá chat khi câu đang mở` đang bật sẵn (`class="sw on"`).
  - Wireframe (`S.global` & Web `Trang chủ`): có bộ lọc **"Tuần này / Mọi lúc"** và bảng **"Top tuần"** vs Tài liệu Mục 3.1 (`FR-U5`) & Mục 8.1 (`users.total_score`) chỉ có xếp hạng tổng mọi lúc.
  - Wireframe (`NOTES` — *💬 Chat theo giai đoạn*): *"Việc ẩn mới ở phía client; muốn chặn chắc thì backend phải khoá kênh chat theo trạng thái câu."* — ghi chú cũ, chưa cập nhật việc Tài liệu v0.12 đã chốt chặn ở server qua `SetChannelLock`.
  - Wireframe (`S.login`, `NOTES` — *🧩 Nhúng vào game/app khác*): nhắc nhiều về *"app mẹ"*, `?embed=1`, SSO token exchange, dùng chung xu/phần thưởng — trong khi Tài liệu chỉ nhắc 1 dòng ở Mục 11.1 (*"Khi nhúng vào app native (chưa làm)"*).
  - Wireframe (`S.home` → `S.lobby`) và Tài liệu Mục 6 (*Luồng điều hướng*): bấm vào game ở Cộng đồng đi thẳng vào Sảnh chờ, bỏ qua bước nhập nickname (dù `FR-G4` yêu cầu nickname 2–20 ký tự không trùng trong game).
  - Wireframe (`S.create`): không có ô cấu hình `min_players` (dù `FR-G1` có), và `Lớp: 7A1 ▾` vẽ như dropdown thay vì ô nhập tự do (Mục 1.4: *"Chữ tự do gắn trên game"*).
  - Wireframe (`S.published`, Web `Sảnh chờ live`): có nút/hình **Mã QR**, chưa được nhắc tới trong Tài liệu.
- **Vì sao là vấn đề:** Khi code frontend theo wireframe hoặc khi mentor đối chiếu 2 file sẽ thấy các hành vi và dữ liệu không khớp (đặc biệt là bảng xếp hạng "Tuần này" đòi hỏi query/bảng riêng chứ không dùng `users.total_score` được).
- **Đề xuất sửa:**
  - Chốt lại và đồng bộ 2 bên: bỏ tab "Tuần này" ở wireframe (hoặc thêm vào Nhóm B trong tài liệu); tắt mặc định công tắc "Khoá chat" ở wireframe; cập nhật ghi chú `NOTES` về `SetChannelLock`; quy định rõ trong tài liệu: khi vào từ Cộng đồng thì mặc định lấy `username` làm `nickname` (nếu trùng thì thêm hậu tố số) và cho đổi ở sảnh hoặc bỏ qua màn nhập nickname.

---

### 19. Đưa SeaweedFS vào hạ tầng nền ngay từ đầu dù tính năng ảnh thuộc Nhóm A/B
- **Mức độ:** Vừa
- **Mục:** Mục 3.2 (`FR-C5`, `FR-C8`), Mục 7.2, Mục 8.3, Mục 13
- **Trích dẫn:**
  - Mục 3.2: *"FR-C5: Câu hỏi có ảnh minh hoạ... | A"*, *"FR-C8: Câu 'đoán ảnh'... | B"*
  - Mục 7.2 (bảng Container): liệt kê `seaweedfs` chung trong 8 container cốt lõi của hệ thống.
- **Vì sao là vấn đề:** Không có tính năng **Cơ bản** nào dùng đến ảnh. Đưa SeaweedFS (kèm cấu hình S3 credential, bucket init, volume) vào ngay từ Tuần 1–3 làm nặng `docker compose` và tăng rủi ro cấu hình trong giai đoạn phải hoàn thành luồng chơi cốt lõi.
- **Đề xuất sửa:** Vẫn giữ quyết định dùng SeaweedFS cho ảnh (không đổi công nghệ), nhưng ghi rõ trong Mục 7.2 và Mục 8.3 là **bật/tích hợp ở giai đoạn Nhóm A** (hoặc dùng Docker Compose profile) để giai đoạn Cơ bản gọn nhẹ hơn.

---

## Mức độ: Thấp

### 20. Mâu thuẫn trực tiếp giữa hai dòng liền kề trong bảng đánh giá AI ở Mục 17
- **Mức độ:** Thấp
- **Mục:** Mục 17 (*Từng ứng viên*)
- **Trích dẫn:**
  - Dòng 3: *"Chấm câu trả lời ngắn (điền chữ) | Phần lớn được: chuẩn hoá chữ (hoa/thường, dấu) + danh sách đáp án chấp nhận | Lai: rule trước, chỉ ca mơ hồ mới hỏi LLM..."*
  - Dòng 4: *"Chống gian lận, chấm điểm câu điền chữ | Được và chính xác hơn | KHÔNG"*
- **Vì sao là vấn đề:** Hai dòng kề nhau cho hai kết luận trái ngược nhau ("Lai" vs "KHÔNG") về cùng một việc (*chấm điểm câu điền chữ*), rõ ràng là lỗi biên tập sót chữ (có thể dòng 4 định ghi *"chấm điểm trắc nghiệm"*).
- **Đề xuất sửa:** Sửa dòng 4 thành *"Chống gian lận, chấm điểm trắc nghiệm / tính điểm tốc độ"*.

---

### 21. Một vài chi tiết luật chơi và dữ liệu còn mơ hồ, khó viết unit test
- **Mức độ:** Thấp
- **Mục:** Mục 3.2 (`FR-C4`), Mục 3.3 (`FR-G15`), Mục 4, Mục 8.1, Mục 10.3
- **Trích dẫn:**
  - Mục 3.3 (`FR-G15`): *"nhân đôi điểm câu này (sai thì mất điểm đã có một phần)"*
  - Mục 3.2 (`FR-C4`) & Mục 8.1 (`questions`): *"không phân biệt hoa/thường; tuỳ chọn mỗi câu: bỏ qua dấu tiếng Việt, hoặc so sánh dạng số"* vs cột `ignore_case, ignore_diacritics, numeric` trong bảng `questions`.
  - Mục 4 vs Mục 10.3: *"Bảng xếp hạng phát realtime chỉ gồm top 5, hạng riêng gửi qua kênh user"* vs *"game.finished | room | kết quả cuối, thứ hạng"*.
- **Vì sao là vấn đề:**
  1. Không ghi rõ *"mất điểm đã có một phần"* là trừ bao nhiêu (ví dụ trừ 500 điểm hay trừ 50% điểm hiện có, có bị âm điểm không).
  2. `FR-C4` nói luôn không phân biệt hoa/thường nhưng bảng `questions` vẫn có cột `ignore_case`; quy tắc *"so sánh dạng số"* chưa nêu có chấp nhận dấu phẩy thập phân kiểu Việt Nam (`1,5` = `1.5`) hay không.
  3. Không rõ `game.finished` phát top 5 (nhất quán Mục 4) hay toàn bộ 50 người.
- **Đề xuất sửa:** Chốt con số cụ thể cho power-up `x2` (ví dụ sai bị trừ 500 điểm, tối thiểu về 0); bỏ cột `ignore_case` nếu luôn bật và nêu rõ chuẩn hoá dấu `,`/`.` khi so số; ghi rõ `game.finished` trên `room` chỉ phát top 5 (bục vinh quang), người hạng 6–50 nhận hạng cuối qua kênh `user` hoặc `GET /sessions/{id}/result`.

---

### 22. Thiếu trạng thái `cancelled` cho game async và thiếu khoá ngoại `attempt_id` ở `session_answers`
- **Mức độ:** Thấp
- **Mục:** Mục 3.3 (`FR-G2`), Mục 8.1 (`game_sessions`, `session_answers`)
- **Trích dẫn:**
  - Mục 3.3 (`FR-G2`): *"Chỉ được sửa cấu hình hoặc huỷ khi game chưa bắt đầu (live) / chưa có ai chơi (async)."*
  - Mục 8.1 (`game_sessions`): *"status: lobby / running / finished / cancelled (live), open / closed (async)"*
  - Mục 8.1 (`session_answers`): *"id, session_id, question_id, user_id, attempt_no, ..."*
- **Vì sao là vấn đề:**
  - `FR-G2` cho phép host **huỷ** game async khi chưa có ai chơi, nhưng tập `status` của async ở Mục 8.1 chỉ có `open / closed`, không có `cancelled` (hoặc không ghi rõ huỷ = xoá bản ghi).
  - `session_answers` không có `attempt_id` tham chiếu trực tiếp sang `attempts(id)` mà lặp lại bộ 3 cột `(session_id, user_id, attempt_no)`, dễ lệch dữ liệu nếu thiếu composite FK.
- **Đề xuất sửa:** Thêm `cancelled` cho async (hoặc ghi rõ huỷ game async chưa có người chơi sẽ xoá bản ghi); thêm `attempt_id` làm khoá ngoại trỏ tới `attempts(id)` trong `session_answers`.

---

### 23. Lỗi đóng mở thẻ HTML, CSS lặp, nhảy số ID và bố cục Mục 16–17 nặng về nhóm B
- **Mức độ:** Thấp
- **Mục:** Mục 2, Mục 3.3, Mục 16, Mục 17, Mục 18 (`18.3`–`18.4`)
- **Trích dẫn:**
  - Mục 2: nhảy từ `US-13` sang `US-15` (thiếu `US-14`); Mục 3.3: nhảy từ `FR-G15` sang `FR-G17` (thiếu `FR-G16`).
  - Mục 18.3–18.4 (dòng 1166–1181 của `quiz-battle-docs.html`): `</ul></div>` đóng một thẻ `<div>` chưa mở, ngay sau đó `<div class="card">` không có thẻ đóng `</div>` trước `</section>`.
  - Phần `<style>` (dòng 24–67): khai báo lặp 2 lần cho `pre`, `code`, `.table-wrap`, `table`, `.note`, `.warn`, `.pill`, `svg.dia`.
- **Vì sao là vấn đề:** Thẻ `</div>` thừa ở Mục 18.3 có thể làm vỡ khung `.layout` / `<main>` trên trình duyệt; nhảy số ID làm người đọc tưởng thiếu nội dung; Mục 16 và Mục 17 đều là tính năng Nhóm B ("nếu kịp") nhưng chiếm dung lượng khá lớn ngay trong thân tài liệu chính.
- **Đề xuất sửa:** Sửa thẻ đóng mở ở Mục 18.3–18.4, dọn CSS trùng, đánh lại số `US`/`FR` liên tục (hoặc giữ nhưng ghi chú nhẹ), và gom Mục 16–17 thành **Phụ lục (Nhóm B — làm nếu kịp)** để mentor tập trung vào phần cốt lõi.

---

## Kết luận: Đã sẵn sàng gửi cho mentor chưa?

**Chưa nên gửi ngay — cần chỉnh nhanh một vòng (khoảng nửa ngày) rồi mới gửi.**

- **Điểm mạnh đã có:** Tài liệu viết rất rõ ràng, có tư duy hệ thống tốt (tách được realtime service độc lập qua `realtime-gateway` + Centrifugo, có đối chiếu thẳng với OJT plan, chủ động liệt kê câu hỏi mở ở Mục 18, sơ đồ đẹp và dễ đọc).
- **Lý do chưa nên gửi ngay:** Hiện vẫn còn một số mâu thuẫn kỹ thuật quan trọng mà mentor chắc chắn sẽ hỏi ngay khi đọc (đặc biệt: **mục 1, 2, 3, 4, 6, 7** về lưu đáp án/crash, kiến trúc publish proxy, thiếu REST API, lỗ hổng grace period 300ms, mâu thuẫn Async vs WebSocket), **thiếu phần giải thích chọn JWT vs session** (mục 10), và **phạm vi Cơ bản + file kế hoạch bị quá tải và lệch phiên bản** so với bản v0.12 (mục 9, 17, 18).
- **Ưu tiên sửa trước khi gửi mentor:**
  1. Xử lý 10 mục **Cao** (trọng tâm: chốt lại luồng Async thuần REST, sửa cơ chế `REVEAL` sau grace period, làm rõ cổng/mũi tên publish proxy + `nickname` trong token chat, bổ sung REST API còn thiếu, giải thích ngắn gọn JWT vs session, và cắt gọn phạm vi Cơ bản cho sát README).
  2. Đồng bộ lại **file kế hoạch** (mục 17) và sửa lỗi HTML ở Mục 18 (mục 23) để cả bộ tài liệu nhất quán một phiên bản khi gửi.
