# Quiz Battle

Game đố vui nhiều người chơi trên trình duyệt. Host mở một bộ câu hỏi thành trận đấu, người chơi vào bằng mã PIN, trả lời đúng và nhanh thì được nhiều điểm. Có thể thi cùng lúc (live, tạm thời tối đa 10 người chơi, dự tính nâng lên sau) hoặc mỗi người chơi lúc rảnh (async).

**Trạng thái:** đang ở bước thiết kế. Đã chạy được Centrifugo, Redis và PostgreSQL trên Docker; chưa có code backend và web.

## Chạy trên máy

Cần có Docker, `make` và Node 22 trở lên (Node dùng cho lệnh nghe thử).

```bash
make env       # tạo .env, sau đó mở ra điền các giá trị còn trống
make up        # bật Centrifugo, Redis, PostgreSQL
make health    # đúng thì hiện ba dòng ok
```

Mỗi khoá trong `.env` có thể tạo bằng `openssl rand -hex 32`.

Thử gửi một tin realtime bằng hai cửa sổ terminal:

```bash
make listen              # cửa sổ 1: nghe kênh quiz:room.1
make send MSG=hello      # cửa sổ 2: gửi tin
```

Trang quản trị Centrifugo ở http://localhost:8000/admin/, mật khẩu là `CENTRIFUGO_ADMIN_PASSWORD` trong `.env`. Gõ `make` để xem các lệnh khác, `make down` để tắt.

## Tài liệu

Mở `docs/index.html` bằng trình duyệt để tới các trang HTML: wireframe, database, nhật ký và tài liệu cũ.

Đọc [PRD](docs/product/prd.md) trước, rồi [Kiến trúc](docs/technical/architecture.md).

**`docs/product/`: làm gì**

- [PRD](docs/product/prd.md): cho ai, các cách chơi, phạm vi, thế nào là xong
- [Luật chơi](docs/product/game-rules.md): vòng đời trận, tính điểm, mất kết nối
- [Wireframe](docs/product/wireframe.html): giao diện điện thoại và web bấm thử được, mở bằng trình duyệt. Bản để gửi, không có Quy tắc UI, là [wireframe-share.html](docs/product/wireframe-share.html); sửa bản gốc xong thì chạy `make wireframe` để tạo lại

**`docs/technical/`: làm thế nào**

- [Kiến trúc](docs/technical/architecture.md): các thành phần, lý do lựa chọn, cấu trúc thư mục
- [Realtime](docs/technical/realtime.md): Centrifugo, gateway, kênh, sự kiện, chat
- [Dữ liệu](docs/technical/data.md): bảng PostgreSQL, Redis, khôi phục trận, ảnh và video
- [API](docs/technical/api.md): REST, quyền gọi và mã lỗi
- [Bảo mật](docs/technical/security.md): đăng nhập, mật khẩu, một tab trong trận, giới hạn số lần thử, khoá bí mật
- [Vận hành](docs/technical/operations.md): cách chạy, cấu hình, backup, theo dõi
- [Kiểm thử](docs/technical/testing.md): những gì phải thử và ngưỡng đạt

`docs/images/` chứa sơ đồ, `docs/reference/` chứa tài liệu cũ chỉ để tra cứu.
