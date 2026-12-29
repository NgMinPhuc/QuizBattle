# 006 — Tin riêng không gấp đi qua PostgreSQL

- **Ngày:** 2026-12-29
- **Trạng thái:** Đã chốt thiết kế. Làm cùng bài tự luyện (async), chưa có code

## Bối cảnh

Lưu điểm xong rồi mới báo tin thì có hai bước rời nhau. `game-api` chết ở giữa thì điểm đã lưu mà người chơi không được báo.

## Quyết định

- `game-api` ghi lệnh báo tin vào bảng `centrifugo_outbox` trong cùng transaction với dữ liệu. Centrifugo tự lấy lệnh ra và gửi (consumer có sẵn, loại `postgresql`).
- **Chỉ dùng cho kênh `quiz:user.{userId}`** với tin không gấp: bài tự luyện đã chấm, thông báo.
- Câu hỏi, trạng thái và kết quả trong trận live vẫn qua gateway, vì cần biết ngay là gửi được hay không.
- `game-api` không được ghi thẳng vào bảng, chỉ gọi hàm SQL `notify_user`. Hàm tự ghép tên kênh nên không gửi được vào kênh của phòng.
- Centrifugo dùng tài khoản PostgreSQL riêng, chỉ đọc và xoá được bảng này.

## Không chọn

- **Kafka:** thêm một service nặng mà chỉ có một bên đọc.
- **River:** vẫn dùng cho ảnh và video. Báo tin bằng River thì phải viết thêm worker gọi gateway.

## Đã thử

Hai Centrifugo, Redis và PostgreSQL trong container tạm:

- 100 tin tới đủ, đúng thứ tự, không trùng.
- Transaction bị huỷ thì không có tin nào được gửi.
- Tắt cả hai Centrifugo, 10 lệnh nằm chờ; bật lại thì gửi đủ 10.
- Tắt đột ngột một bản khi đang gửi 200 tin: đủ 200, không trùng.

Chưa đo độ trễ, chưa thử với trình duyệt.

## Hệ quả

- Ngoại lệ duy nhất của quy tắc "mọi tin từ backend đi qua gateway".
- Cần thêm một migration, một tài khoản database và phần `consumers` trong cấu hình Centrifugo.
