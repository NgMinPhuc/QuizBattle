# REST API

Mọi đường dẫn có tiền tố `/api`, dùng JSON và gửi kèm `Authorization: Bearer <access_token>`. Bản mô tả đầy đủ nằm ở `backend/api/openapi/openapi.yaml`, chưa gồm nhóm A; file này chỉ giúp nắm nhanh có những gì.

`openapi.yaml` chỉ là mục lục, nội dung nằm trong các file nhỏ cùng thư mục:

- `paths/`: các API, mỗi nhóm một file.
- `schemas/`: kiểu dữ liệu. Tin realtime ở `events.yaml`.
- `parameters.yaml`, `responses.yaml`: tham số và câu trả lời dùng chung.

Công cụ nào cần một file duy nhất thì gộp bằng `npx @redocly/cli bundle backend/api/openapi/openapi.yaml -o <file>`.

## Tài khoản

- `POST /auth/register`, `/auth/login`: đăng ký, đăng nhập bằng tên đăng nhập và mật khẩu. Đăng ký cần thêm email
- `POST /auth/refresh`, `/auth/logout`: gia hạn, đăng xuất
- `POST /auth/forgot-password`: gửi link đặt lại qua email, luôn trả `202`
- `POST /auth/reset-password`: đặt mật khẩu mới bằng mã trong link
- `POST /auth/verify-email`: xác nhận email bằng mã trong link
- `POST /auth/restore`: khôi phục tài khoản đã xoá trong 30 ngày, cần tên đăng nhập và mật khẩu
- `POST /me/password`: đổi mật khẩu, cần mật khẩu hiện tại
- `POST /me/email`: gửi lại link xác nhận hoặc đổi email. Đổi email cần mật khẩu
- `POST /me/delete`: xoá mềm tài khoản, cần mật khẩu
- `GET /me`, `/me/history`: thông tin và lịch sử của mình
- `GET /leaderboard`: xếp hạng chung

## Quiz

- `GET, POST /quizzes`: danh sách, tạo mới
- `GET, PUT, DELETE /quizzes/{id}`: xem, sửa, xoá
- `GET /quizzes/{id}/sessions?class=`: các lần đã mở, lọc theo lớp

**Ảnh và video (nhóm A)**

- `POST /uploads`: khai loại và dung lượng file, nhận `media_id` cùng link tải thẳng lên kho file
- `POST /uploads/{id}/complete`: báo đã tải xong để bắt đầu xử lý
- `GET /uploads/{id}`: trạng thái `pending`, `processing`, `ready` hoặc `failed`

Câu hỏi chỉ gắn được `media_id` đã `ready`.

## Trận đấu

**Tạo và quản lý**

- `POST /sessions`: tạo trận, nhận PIN và link
- `GET /me/sessions`: trận mình đã vào và chưa kết thúc, hiện ở trang chủ
- `GET, PATCH, DELETE /sessions/{id}`: xem, sửa, huỷ

**Vào trận**

- `POST /sessions/find-by-pin`: tra PIN. PIN nằm trong nội dung request để không lọt vào log truy cập
- `POST /sessions/join-by-pin`, `/sessions/{id}/join`: vào bằng PIN, vào từ link. Còn chỗ thì là người chơi; muốn vào xem thì gửi `role: spectator`
- `PATCH /sessions/{id}/role`: đổi giữa chơi và xem
- `POST /sessions/{id}/leave`: rời trận
- `POST /sessions/{id}/takeover`: chuyển trận sang tab này

**Trong trận**

- `POST /sessions/{id}/attempts`: bắt đầu lượt async, nhận `attempt_id`, chưa tính giờ
- `POST /attempts/{id}/next`: lấy câu kế và bắt đầu tính giờ. Câu cũ còn mở thì trả lại đúng câu đó với hạn cũ
- `POST /sessions/{id}/answers`: gửi đáp án. Với async, server tự lấy lượt đang làm của người gửi
- `POST /sessions/{id}/powerups`, `/emotes`: power-up, emote
- `GET /sessions/{id}/state`: lấy lại trạng thái khi vào lại
- `POST /sessions/{id}/realtime-token`: xin lại token realtime

**Kết quả**

- `GET /sessions/{id}/leaderboard`, `/result`, `/report`: xếp hạng, kết quả, báo cáo cho host

Các API vào trận và trong trận gửi kèm header `X-Tab-Id`. Trận đang mở ở tab khác thì trả `409 ACTIVE_ELSEWHERE`, trừ `takeover`; xem [Một tab trong trận](security.md#một-tab-trong-trận).

## Ai được gọi gì

Mặc định là phải đăng nhập, trừ các đường dẫn `/auth/*`. `/healthz` nằm ngoài `/api` và chỉ mở trong mạng Docker. Server kiểm tra quyền ở mọi API:

- **Chủ quiz:** xem, sửa, xoá quiz và xem các lần đã mở. `GET /quizzes/{id}` có đáp án nên người khác nhận `404`.
- **Host của trận:** `PATCH`, `DELETE /sessions/{id}` và `/report`. Huỷ được khi trận chưa bắt đầu.
- **Người chơi:** `attempts`, `answers`, `powerups`. Chỉ đụng tới lượt của chính mình.
- **Người chơi và người xem:** `state`, `realtime-token`, `takeover`, `emotes`, `leave`, `leaderboard`, `result`. Người ngoài trận nhận `403`.
- **Ai đã đăng nhập:** `GET /sessions/{id}` xem thông tin chung để mở được link mời. Chỉ host và người trong trận thấy PIN và link.
- **Host không vào chơi:** đọc được `state`, `leaderboard`, `result`.

Dữ liệu câu hỏi cho người chơi dùng kiểu riêng, không có trường đáp án, thay vì lấy kiểu của chủ quiz rồi xoá bớt. Lời giải thích và đáp án đúng chỉ xuất hiện sau khi câu đóng, hoặc sau khi trả lời với async.

## Ví dụ

Vào trận bằng PIN. Kết quả có sẵn địa chỉ và token để nối realtime:

```http
POST /api/sessions/join-by-pin
{ "pin": "482913", "nickname": "An" }

200
{ "session_id": "0194f3a2-7c10-7b3e-9d52-4e8a1c6f0b27", "mode": "live", "role": "player",
  "realtime": { "url": "wss://host/connection/websocket", "token": "...",
    "channels": [ { "name": "quiz:room.0194f3a2-7c10-7b3e-9d52-4e8a1c6f0b27", "token": "..." } ] } }
```

Gửi đáp án. Câu có lựa chọn dùng `choice_ids`, câu điền chữ dùng `text`:

```http
POST /api/sessions/0194f3a2-7c10-7b3e-9d52-4e8a1c6f0b27/answers
{ "question_id": "0194f3a2-7c11-7e04-8a6d-91b3c5d7e2f0",
  "choice_ids": ["5b1f0c9e-3d47-4a86-b2e1-7f60d8c4a913"] }
```

Trận live trả `202`, kết quả tới sau qua realtime. Trận async trả `200` kèm kết quả; câu kế lấy bằng `POST /attempts/{id}/next`.

## Mã lỗi

Lỗi luôn có dạng `{ "error": { "code": "...", "message": "..." } }`, có thể kèm `details`.

- **400:** `VALIDATION_FAILED`, `RESET_TOKEN_INVALID` (sai, đã dùng hoặc hết hạn), `WRONG_PASSWORD` (đổi mật khẩu, đổi email hoặc xoá tài khoản mà nhập sai mật khẩu hiện tại), `VERIFY_TOKEN_INVALID` (link xác nhận sai, đã dùng hoặc hết hạn)
- **401:** `UNAUTHENTICATED`, `TOKEN_EXPIRED`
- **403:** `FORBIDDEN`, `ACCOUNT_DELETED` (đăng nhập đúng mật khẩu vào tài khoản đang chờ xoá)
- **404:** `GAME_NOT_FOUND`, `QUIZ_NOT_FOUND`, `MEDIA_NOT_FOUND`
- **409:** `USERNAME_TAKEN`, `EMAIL_TAKEN`, `ACTIVE_ELSEWHERE`, `MEDIA_NOT_READY`, `ANSWER_ALREADY_SUBMITTED`, `NICKNAME_TAKEN`, `ROOM_FULL`, `GAME_ALREADY_STARTED`, `ALREADY_PLAYED`, `INVALID_STATE`
- **410:** `QUESTION_CLOSED`, `GAME_CLOSED` (trận async đã hết hạn), `GAME_CANCELLED`
- **413, 415:** `FILE_TOO_LARGE`, `FILE_TYPE_NOT_ALLOWED`
- **429:** `RATE_LIMITED`
- **500:** `INTERNAL` (lỗi phía server)
