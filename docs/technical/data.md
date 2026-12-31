# Dữ liệu

Dữ liệu nằm ở ba nơi, khác nhau ở chỗ mất đi thì hậu quả thế nào:

- **PostgreSQL** giữ tài khoản, quiz, trận và câu trả lời. Mất là mất thật, phải backup.
- **SeaweedFS** giữ ảnh và video câu hỏi, cũng phải backup.
- **Redis** chỉ giữ dữ liệu tạm. Bật ghi xuống đĩa (AOF) để trận đang chạy sống qua lần khởi động lại; mất hẳn thì trận đang chạy bị huỷ.

## Các bảng PostgreSQL

![Các bảng, cột và quan hệ](../images/table-relations.png)

Có 12 bảng cho bản đầu, thêm `media` ở nhóm A. Migration nằm trong `backend/game/migrations/`, chạy bằng `make migrate`. `make test-check` thử chạy tới, chạy lui và những gì database phải từ chối. Xem nhanh từng bảng ở [database.html](database.html); trang này sinh bằng `make db-html`, không sửa tay.

Quy ước chung:

- `id` là UUIDv7 do `game-api` tạo: khó đoán, và tăng theo thời gian nên index gọn. PostgreSQL 17 chưa có hàm tạo sẵn.
- Thời điểm là `timestamptz`. Các loại và trạng thái là `text` kèm `CHECK` danh sách giá trị.
- Cột bắt buộc có giá trị, trừ khi ghi "có thể trống".
- Bảng có `created_at`, `updated_at` thì không nhắc lại bên dưới.
- Cột ghi (A) thuộc nhóm A, thêm bằng migration sau.

### Quyền nằm ở đâu

Mỗi người có một loại tài khoản, nên không có bảng vai trò. Quyền suy từ quan hệ giữa người đó và dữ liệu:

- **Chủ quiz:** `quizzes.owner_id`.
- **Host của trận:** `game_sessions.host_id`. Host chỉ có dòng trong `session_members` khi vào chơi hoặc xem.
- **Người chơi, người xem:** `session_members.role`.
- **Chủ lượt chơi:** `attempts.user_id`.

Server kiểm tra các quan hệ này ở mọi API, theo [Ai được gọi gì](api.md#ai-được-gọi-gì). Database chặn thêm một lớp: chỉ người có vai `player` mới tạo được lượt chơi, và câu trả lời phải thuộc một lượt. Nhờ vậy người xem không thể có câu trả lời hay điểm, kể cả khi code sai.

### Người dùng

**`users`**

- `username`: 3–30 ký tự, duy nhất, không phân biệt hoa thường.
- `email`: tối đa 254 ký tự, không phân biệt hoa thường. Chỉ duy nhất giữa các email đã xác nhận. Dùng để lấy lại mật khẩu, không hiện cho người khác.
- `email_verified_at`: lúc xác nhận email, trống là chưa xác nhận.
- `password_hash`: bcrypt.
- `deleted_at`: có giá trị là đã xoá mềm. Quá hạn khôi phục thì `username`, `email`, `email_verified_at` và `password_hash` bị xoá trắng, dòng vẫn còn.

**`refresh_tokens`**

- `user_id`: của ai.
- `family_id`: chuỗi đăng nhập. Token cũ bị dùng lại thì thu hồi cả chuỗi.
- `token_hash`: duy nhất, không lưu token gốc.
- `expires_at`; `used_at`, `revoked_at` có thể trống.

**`password_resets`**: link đặt lại mật khẩu

- `user_id`: của ai. Mỗi người chỉ có một link còn dùng được.
- `token_hash`: duy nhất, không lưu mã gốc.
- `expires_at`: 30 phút sau khi tạo.
- `used_at`: lúc đã dùng hoặc bị thay bằng link mới, có thể trống.

**`email_verifications`**: link xác nhận email

- `user_id`: của ai. Mỗi người chỉ có một link còn dùng được.
- `email`: địa chỉ nhận link. Bấm xác nhận thì chép sang `users.email`.
- `token_hash`: duy nhất, không lưu mã gốc.
- `expires_at`: 24 giờ sau khi tạo.
- `used_at`: lúc đã dùng hoặc bị thay bằng link mới, có thể trống.

### Bộ câu hỏi

**`quizzes`**

- `owner_id`: chủ sở hữu.
- `title`: 1–120 ký tự.
- `status`: `draft` hoặc `ready`. Chỉ quiz `ready` mới mở trận được; server kiểm tra đủ câu và đủ đáp án trước khi chuyển.
- `deleted_at`: có giá trị là đã xoá mềm.

**`questions`**

- `quiz_id`, `position`: thứ tự 1–50, không trùng trong một quiz.
- `type`: `single`, `true_false`, `multiple` hoặc `text`.
- `content`: tối đa 300 ký tự.
- `time_limit_sec`: 5–120, mặc định 20.
- `answer_config`: JSONB, chỉ có ở câu điền chữ.
- `explanation`, `media_id` (A): có thể trống.

```json
{ "accepted": ["Hà Nội", "Thủ đô Hà Nội"], "ignore_accents": true, "numeric": false }
```

**`choices`**

- `question_id`, `position`: thứ tự 1–4, không trùng trong một câu.
- `content`: tối đa 200 ký tự.
- `is_correct`: có phải đáp án đúng không.

**`media`** (A)

- `owner_id`: người tải lên.
- `kind`: `image` hoặc `video`.
- `status`: `pending`, `processing`, `ready` hoặc `failed`.
- `mime_type`, `size_bytes`: loại và dung lượng.
- `width`, `height`, `duration_ms`: có thể trống đến khi xử lý xong. Video bắt buộc có `duration_ms` khi `ready`.
- `raw_key`: vị trí file gốc, để trống sau khi xoá file gốc.
- `variants`: JSONB, địa chỉ các bản đã xử lý.
- `error_code`, `ready_at`: có thể trống.

### Trận đấu

**`game_sessions`**: một lần mở quiz

- `quiz_id`, `host_id`.
- `title`: chép từ quiz lúc tạo trận.
- `mode`: `live` hoặc `async`.
- `status`: live là `lobby`, `running`, `finished`, `cancelled`; async là `open`, `finished`, `cancelled`.
- `pin`: 6 chữ số, không trùng giữa các trận chưa kết thúc. Trận xong thì PIN dùng lại được.
- `class_label`: nhãn lớp, tối đa 50 ký tự, có thể trống.
- `min_players`, `max_players`, `max_spectators`: async luôn có `max_spectators = 0`.
- `max_attempts`: số lượt mỗi người, live luôn là 1.
- `start_at`: giờ bắt đầu, bắt buộc với live. `closes_at`: hạn đóng, chỉ async có và bắt buộc.
- `shuffle_questions`, `shuffle_choices`, `powerups_enabled` (A).
- `started_at`, `ended_at`: lúc thật sự chạy và kết thúc, có thể trống.
- `cancel_reason`: `host`, `not_enough_players`, `server_down` hoặc `state_lost`. Chỉ có khi trận bị huỷ.

**`session_questions`**: bản chụp câu hỏi lúc tạo trận

- `session_id`, `position`: thứ tự câu trong trận.
- `type`, `content`, `time_limit_sec`: chép từ `questions`.
- `choices`: JSONB gồm `id` và `content`, không có đáp án đúng. `id` ở đây là UUIDv4 ngẫu nhiên, vì ID tăng dần làm lộ thứ tự soạn dù đã xáo.
- `answer_key`: JSONB chứa đáp án đúng. Tách khỏi `choices` để truy vấn cho người chơi không bao giờ phải đọc cột này khi câu còn mở.
- `explanation`, `media_id` (A): có thể trống.

**`session_members`**: ai ở trong trận

- `session_id`, `user_id`: khoá chính, mỗi người một dòng trong mỗi trận.
- `role`: `player` hoặc `spectator`. Đổi được ở sảnh, bị khoá khi đã có lượt chơi.
- `nickname`: 1–20 ký tự, không trùng trong trận, không phân biệt hoa thường.
- `joined_at`; `left_at` có giá trị khi chủ động rời lúc trận đang chạy. Rời ở sảnh thì xoá dòng.

Ai đang online không nằm ở đây mà lấy từ presence của Centrifugo.

**`attempts`**: một lượt chơi, dùng cho cả hai kiểu

- `session_id`, `user_id`, `attempt_no`: không trùng. Live tạo một lượt cho mỗi người chơi khi trận bắt đầu; async tạo khi bấm bắt đầu.
- `member_role`: luôn là `player`, do database tự điền. Khoá ngoại dùng cột này để chặn người xem.
- `status`: `in_progress` hoặc `ended`. Mỗi người chỉ có một lượt đang mở trong mỗi trận.
- `end_reason`: `completed`, `left`, `session_closed` hoặc `session_cancelled`; trống khi đang chơi.
- `score`, `correct_count`, `total_time_ms`: cập nhật cùng lúc với câu trả lời.
- `final_rank`: hạng cuối, trống đến khi trận kết thúc. Nhiều lượt thì chỉ lượt cao nhất có hạng.
- `shuffle_seed` (A): thứ tự xáo riêng của lượt async.
- `started_at`; `ended_at` có thể trống.

**`session_answers`**: câu trả lời

- `attempt_id`, `question_id`: khoá chính, nên mỗi lượt chỉ có một dòng cho mỗi câu. `question_id` trỏ tới `session_questions`.
- `session_id`: để database bảo đảm lượt và câu hỏi thuộc cùng một trận.
- `opened_at`, `deadline_at`: giờ mở và hạn của câu, do server ghi.
- `answered_at`: trống nghĩa là đã mở câu nhưng chưa trả lời.
- `choice_ids` hoặc `answer_text`: đúng một trong hai có giá trị khi đã trả lời.
- `is_correct`, `response_ms`: có giá trị khi đã trả lời.
- `points`: mặc định 0. Đã gồm thưởng đúng liên tiếp (nhóm A).
- `powerup`, `is_suspicious` (A): power-up đã dùng, đánh dấu trả lời nhanh bất thường.

## Quy tắc cần giữ

- **Không trả lời hai lần:** live thêm dòng khi nhận đáp án, trùng khoá chính là bị chặn. Async thêm dòng khi gửi câu, rồi chỉ cập nhật nếu `answered_at` còn trống.
- **Ghi ngay:** câu trả lời và điểm của lượt được ghi trong cùng một transaction khi nhận, không đợi hết trận.
- **Giữ đúng số chỗ:** khi có người vào hoặc đổi vai, khoá dòng `game_sessions` rồi mới đếm chỗ. Hai người vào cùng lúc không thể vượt giới hạn.
- **Kết thúc trận một lần:** chỉ đổi trạng thái nếu trận còn chạy, và ghi `final_rank` trong cùng transaction. Chạy lại không xếp hạng hai lần.
- **Quiz đổi không ảnh hưởng trận:** trận và lịch sử chỉ đọc `session_questions`.
- **Xoá quiz là xoá mềm:** ẩn khỏi danh sách và không mở trận mới được.
- **Xoá tài khoản là xoá mềm:** không bao giờ xoá dòng `users`, vì trận và kết quả còn trỏ tới. Các bước ở [Xoá tài khoản](security.md#xoá-tài-khoản).
- **Tổng điểm không lưu riêng:** `total_score` trong `GET /me` là tổng `attempts.score` của các lượt có `final_rank`, tính lúc đọc.
- **Chuỗi đúng không lưu riêng (nhóm A):** tính lại từ các câu của lượt theo thứ tự đã mở. Trận live không có dòng cho câu bị lỡ, nên phải so với thứ tự câu của trận; thiếu dòng là đứt chuỗi.
- **Không lưu chat và emote** vào database.

## Index

Nguyên tắc: chỉ index khi có truy vấn thật dùng tới, vì mỗi index làm lần ghi chậm hơn và tốn chỗ. Khoá chính và ràng buộc duy nhất đã tự có index. PostgreSQL không tự index khoá ngoại.

**Index một cột**

- `users (lower(username))`, duy nhất: đăng nhập.
- `users (lower(email))`, duy nhất, chỉ email đã xác nhận: quên mật khẩu.
- `refresh_tokens (token_hash)`, duy nhất: gia hạn phiên.
- `password_resets (token_hash)`, duy nhất: mở link đặt lại.
- `password_resets (user_id)`, duy nhất, chỉ link chưa dùng: mỗi người một link còn hiệu lực.
- `email_verifications (token_hash)` và `(user_id)`: giống hai index trên, cho link xác nhận email.
- `game_sessions (pin)`, duy nhất, chỉ các trận chưa kết thúc: tra PIN.
- `game_sessions (start_at)`, chỉ trận ở sảnh hoặc đang chạy: nạp lại khi khởi động.
- `game_sessions (closes_at)`, chỉ trận async đang mở: tìm trận hết hạn.

Ba index cuối chỉ chứa trận còn hoạt động, nên không phình theo số trận cũ.

**Index nhiều cột**

Cột so sánh bằng đứng trước, cột sắp xếp đứng sau. Index `(a, b)` dùng được cho truy vấn chỉ lọc `a`, nên không cần thêm index riêng cho `a`.

- `refresh_tokens (user_id, family_id)`: thu hồi một chuỗi hoặc mọi phiên của một người.
- `quizzes (owner_id, updated_at DESC, id DESC)`, chỉ quiz chưa xoá: danh sách quiz của tôi, phân trang theo hai cột cuối.
- `questions (quiz_id, position)`, `choices (question_id, position)`, `session_questions (session_id, position)`, duy nhất: đọc đúng thứ tự.
- `game_sessions (quiz_id, created_at DESC)`: các lần đã mở.
- `session_members (session_id, user_id)`, khoá chính: kiểm tra quyền.
- `session_members (session_id, lower(nickname))`, duy nhất: chặn trùng nickname.
- `session_members (user_id, joined_at DESC)`: trận mình đã vào.
- `attempts (session_id, user_id, attempt_no)`, duy nhất: lượt của một người, và mọi lượt của trận để xếp hạng.
- `attempts (session_id, user_id)`, duy nhất, chỉ lượt đang mở: chặn hai lượt cùng lúc.
- `attempts (session_id, user_id)`, duy nhất, chỉ lượt có hạng: mỗi người một lượt được tính điểm trong mỗi trận.
- `attempts (user_id, started_at DESC)`: lịch sử.
- `session_answers (attempt_id, question_id)`, khoá chính: chặn trả lời hai lần, đọc câu trả lời của một lượt.

`session_members (session_id, user_id, role)`, `attempts (id, session_id)` và `session_questions (id, session_id)` chỉ có để khoá ngoại nhiều cột trỏ tới.

**Cố ý không index**

- `attempts.score`: điểm đổi sau mỗi câu, index sẽ làm mọi lần ghi chậm hơn. Một trận nhiều nhất 100 người, sắp xếp lúc đọc là đủ.
- `session_answers.question_id`, `session_id`: đây là bảng lớn nhất và ghi nhiều nhất. Báo cáo đi từ trận sang lượt rồi sang câu trả lời.
- `game_sessions.class_label`: một quiz chỉ có ít lần mở, lọc sau khi tìm theo quiz.
- `game_sessions.host_id`: chưa có API liệt kê theo host.
- `role`, `mode`, `status` đứng riêng: quá ít giá trị khác nhau nên không lọc được bao nhiêu.
- `refresh_tokens.expires_at`: chỉ việc dọn mỗi ngày dùng, quét cả bảng là đủ.
- Cột JSONB, `content`, `title`: không tìm kiếm bên trong. Ô tìm quiz chỉ lọc trong quiz của một người.
- `users.deleted_at`: chỉ việc dọn mỗi ngày dùng.

Khi làm nhóm A thì thêm index `media_id` cho việc dọn file. Bảng xếp hạng chung tính từ `attempts`; đo thấy chậm mới thêm bảng tổng hợp. Thư viện quiz công khai cần index tìm chữ `pg_trgm`.

**Độ dài chuỗi**

Trong PostgreSQL, `varchar(n)` và `text` nhanh như nhau, và index lưu độ dài thật chứ không phải `n`. Vì vậy `n` chọn theo nhu cầu sản phẩm. Giới hạn cần nhớ là một dòng index không quá khoảng 2.700 byte; chuỗi dài hơn thì index bản băm.

- Có index: `username` 30, `email` 254, `nickname` 20, `pin` 6. Một ký tự tiếng Việt tối đa 3 byte, nên vẫn rất nhỏ.
- Không index: `title` 120, `class_label` 50, câu hỏi 300, lựa chọn 200, `answer_text` 100.
- `password_hash` là `text`, vì đổi thuật toán băm thì độ dài đổi theo.

Server chuẩn hoá Unicode (NFC) và bỏ khoảng trắng thừa trước khi lưu tên, nếu không hai chữ "Ánh" trông giống nhau vẫn bị coi là khác.

## Khi dữ liệu lớn lên

Một trận 10 người, 20 câu sinh khoảng 200 dòng `session_answers`, nên bảng này lớn nhanh nhất. Ước tính 1 triệu trận là 200 triệu dòng, khoảng 40–50 GB kể cả index. Chưa đo trên dữ liệu thật.

Làm lần lượt khi số đo cho thấy cần:

1. Chạy nhiều bản `game-api`, thêm PgBouncer để gộp kết nối.
2. Thêm bản sao chỉ đọc cho lịch sử, báo cáo và bảng xếp hạng.
3. Chia `session_answers` theo tháng dựa trên `attempt_id`. UUIDv7 có sẵn thời gian và cột này đã nằm trong khoá chính, nên không phải đổi khoá.
4. Chuyển trận cũ sang nơi lưu trữ rẻ hơn.

Mọi dữ liệu của trận gắn với `session_id`, nên sau này vẫn chia được theo trận nếu một server không đủ.

## Tài khoản database

Migration chạy bằng tài khoản chủ database. `game-api` đăng nhập bằng tài khoản riêng được cấp vai trò `quiz_app`: không đổi được cấu trúc bảng, không sửa được bản chụp câu hỏi, và chỉ xoá được ở `refresh_tokens`, `password_resets`, `email_verifications`, `questions`, `choices`, `session_members`. Tài khoản này tên `quiz_app_login`, tạo lúc cài đặt chứ không nằm trong migration, vì có mật khẩu. Hiện chưa tạo.

Mỗi ngày một lần, `game-api` dọn `refresh_tokens`, `password_resets`, `email_verifications` đã hết hạn và xoá thông tin của các tài khoản quá hạn khôi phục. Lịch backup ở [Vận hành](operations.md#backup).

## Redis

- `session:{id}:snapshot`: trạng thái trận đang chạy, gồm bước, số câu, hạn giờ, thứ tự câu, số phiên bản và `paused_at` nếu trận đang tạm dừng. Ghi trước khi phát tin của bước đó.
- `session:{id}:owner`: bản `game-api` nào đang chạy trận, tự hết hạn sau vài giây nếu không gia hạn. Nhờ vậy không có hai bản cùng chạy một trận.
- `user:{id}:active`: tab nào đang giữ trận của người này, gồm `session_id` và `tab_id`. Mỗi người chỉ có một khoá, kể cả khi đang ở nhiều trận. Xoá khi rời hoặc trận kết thúc.
- `session:{id}:version`: số `state_version` gần nhất, tăng bằng `INCR` từ lúc tạo trận nên dùng được cả ở sảnh. Không thấy khoá thì bắt đầu lại từ giờ hiện tại tính bằng mili giây, để số mới luôn lớn hơn số cũ. Xoá khi trận kết thúc.
- `pin:{pin}`: PIN đang dùng. Không thấy thì tìm trong `game_sessions`.
- `rate:{action}:{khoá}`: giới hạn tốc độ. Khoá là người dùng, IP, hoặc tên đăng nhập kèm IP; xem [Giới hạn số lần thử](security.md#giới-hạn-số-lần-thử).

Gateway lưu quyền chat ở `gw:perm:{channel}:{user}`. Centrifugo cũng lưu history và presence vào Redis, với tiền tố riêng.

Các khoá của `game-api` nằm ở `redis-game`, chỉ `game-api` nối vào. Quyền chat và dữ liệu của Centrifugo nằm ở Redis của realtime, gồm hai chính và một phụ. Quyền chat ở Redis 1; kênh của Centrifugo được chia vào cả hai con theo tên. Bản deploy hỏi Sentinel để biết địa chỉ Redis chính hiện tại. Khi đổi vai hoặc `redis-game` chết, vài thay đổi cuối có thể mất, nên câu trả lời và điểm luôn lấy từ PostgreSQL.

## Lệnh báo tin

Dùng cho [tin riêng không gấp](realtime.md#tin-riêng-gửi-qua-postgresql). Chưa có migration, sẽ thêm cùng trận async.

```sql
CREATE TABLE centrifugo_outbox (
  id bigserial PRIMARY KEY, method text NOT NULL, payload jsonb NOT NULL,
  partition integer NOT NULL DEFAULT 0, created_at timestamptz NOT NULL DEFAULT now());

CREATE FUNCTION notify_user(uid uuid, msg_id text, body jsonb) RETURNS void
LANGUAGE sql SECURITY DEFINER SET search_path = public, pg_temp AS $$
  INSERT INTO centrifugo_outbox (method, payload) VALUES ('publish', jsonb_build_object(
    'channel', 'quiz:user.' || uid, 'data', body, 'idempotency_key', msg_id));
$$;
REVOKE ALL ON FUNCTION notify_user FROM PUBLIC;
GRANT EXECUTE ON FUNCTION notify_user TO quiz_app;
```

Centrifugo gửi xong thì xoá dòng, nên bảng bình thường gần như trống. Tên cột do Centrifugo quy định, không đổi được.

## Khôi phục trận đang chạy

1. Lúc khởi động và cứ 5 giây một lần, `game-api` tìm các trận đang chạy trong PostgreSQL mà không có ai giữ `owner`. Nhờ quét đều, một bản chết thì bản khác nhận trận của nó.
2. Đọc `snapshot` từ Redis game, câu trả lời từ PostgreSQL.
3. Cộng khoảng server ngừng vào hạn của bước đang chạy. Khoảng này tính từ lần gia hạn cuối, ghi trong `snapshot` mỗi giây.
4. Phát lại trạng thái với số phiên bản mới, rồi chạy tiếp.

Không có `snapshot`, hoặc ngừng quá 5 phút, thì trận chuyển sang huỷ kèm lý do.

Trận đang có `paused_at` thì khoảng dừng tính từ mốc đó, không cộng hai lần, và trận chỉ chạy tiếp khi phần realtime đã sống lại. Xem [Realtime](realtime.md#khi-gateway-hoặc-centrifugo-ngừng).

## Ảnh và video (nhóm A)

Giới hạn: ảnh JPEG, PNG, WebP tối đa 2 MB và 4096×4096; video MP4, MOV, WebM tối đa 100 MB và 60 giây.

1. Trình duyệt xin link rồi tải file thẳng lên khu riêng tư của SeaweedFS, không đi qua `game-api`.
2. `game-api` ghi một việc vào hàng đợi River. River chạy trên PostgreSQL nên không cần thêm service hàng đợi.
3. `media-worker` kiểm tra nội dung thật của file, không tin đuôi file. Ảnh được xoá dữ liệu kèm theo (vị trí, máy chụp) và tạo nhiều cỡ WebP, AVIF. Video được FFmpeg chuyển sang HLS nhiều độ nét, kèm ảnh bìa.
4. Kết quả lưu ở khu công khai với tên ngẫu nhiên, trạng thái đổi sang `ready`. File gốc bị xoá.

Địa chỉ file chỉ gửi cho người chơi khi tới câu đó, vì xem trước ảnh cũng là lộ đề. Việc lỗi được thử lại tối đa 3 lần rồi báo `failed`. File không được câu nào dùng sau 24 giờ thì bị dọn. Phải kiểm tra cả `questions` lẫn `session_questions`, để ảnh của trận cũ không bị xoá.
