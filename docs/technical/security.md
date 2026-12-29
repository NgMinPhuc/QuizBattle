# Bảo mật

Đây là thiết kế đã chốt, chưa có code.

## Đăng nhập

Đăng nhập bằng tên đăng nhập, không phân biệt hoa thường. Người dùng có hai token:

- **Access token:** JWT sống 15 phút, gửi kèm mỗi request. Web chỉ giữ trong bộ nhớ trang, không ghi vào `localStorage`.
- **Refresh token:** sống 7 ngày, nằm trong cookie `HttpOnly`, `Secure`, `SameSite=Strict`, chỉ gửi tới `/api/auth`. JavaScript không đọc được.

Mật khẩu dài ít nhất 8 ký tự và không quá 72 byte, lưu bằng bcrypt. 72 byte là giới hạn của bcrypt; chữ có dấu chiếm 2–3 byte. Dài quá thì báo lỗi, không tự cắt.

### Gia hạn khi mở nhiều tab

Mỗi refresh token chỉ dùng một lần. Hai tab có thể cùng gia hạn, nên:

- Các tab trong một trình duyệt xếp hàng bằng Web Locks, mỗi lúc chỉ một tab gia hạn.
- Token đã dùng mà gửi lại trong 10 giây thì server cấp một token mới thuộc cùng chuỗi đăng nhập.
- Gửi lại sau 10 giây thì coi là bị lộ, thu hồi cả chuỗi.

## Quên và đổi mật khẩu

Đăng ký phải có email. Email chỉ dùng để lấy lại mật khẩu, không dùng để đăng nhập. Link đặt lại chỉ gửi tới email đã [xác nhận](#xác-nhận-email).

**Quên mật khẩu**

1. Người dùng nhập email. Server luôn trả lời như nhau, không cho biết email có tồn tại hay không.
2. Nếu có tài khoản đã xác nhận email này, server gửi một link dùng một lần, hết hạn sau 30 phút. Link mới làm link cũ mất tác dụng.
3. Mở link và đặt mật khẩu mới. Mọi máy phải đăng nhập lại.

Mã trong link nằm sau dấu `#` để không bị ghi vào log. Database chỉ lưu bản băm. Không gửi mật khẩu mới qua email, vì như vậy ai biết email của bạn cũng làm mật khẩu cũ mất tác dụng được.

**Đổi khi đã đăng nhập:** nhập mật khẩu hiện tại và mật khẩu mới. Các máy khác bị đăng xuất.

## Xác nhận email

1. Đăng ký xong, server gửi link xác nhận, dùng một lần, hết hạn sau 24 giờ. Màn hình hiện rõ địa chỉ vừa nhập để người dùng thấy ngay nếu gõ sai.
2. Gõ sai thì nhập lại địa chỉ đúng. Link mới làm link cũ mất tác dụng.
3. Mở link và bấm **Xác nhận**. Không xác nhận ngay khi mở link, vì một số hộp thư tự mở link để quét.

Mã trong link nằm sau dấu `#` và database chỉ lưu bản băm, giống link đặt lại mật khẩu.

- **Chưa xác nhận:** vẫn tạo quiz và vào trận bình thường để không vướng lúc vào chơi, chỉ thấy lời nhắc ở trang chủ. Quên mật khẩu thì không lấy lại được, vì địa chỉ gõ sai có thể là của người khác và họ sẽ chiếm được tài khoản.
- **Trùng email:** một email chỉ xác nhận được cho một tài khoản. Email chưa xác nhận không giữ chỗ, nên người gõ nhầm không chặn được chủ thật.
- **Đổi email:** nhập mật khẩu và địa chỉ mới. Email cũ còn hiệu lực tới khi địa chỉ mới được xác nhận.
- **Gửi thư lỗi:** đăng ký vẫn thành công, người dùng bấm gửi lại sau.

## Xoá tài khoản

Người dùng nhập mật khẩu để xoá. Đây là xoá mềm, gồm hai bước:

1. **Ngay lúc xoá:** đặt `deleted_at`, thu hồi mọi phiên đăng nhập. Người khác thấy tên "Người dùng đã xoá" trong kết quả trận, và tài khoản không còn trong xếp hạng chung.
2. **Sau 30 ngày:** xoá trắng tên đăng nhập, email và mật khẩu, đổi nickname trong các trận cũ thành tên ngẫu nhiên, ẩn các quiz. Không khôi phục được nữa. Tên đăng nhập và email dùng lại được để đăng ký.

Điểm và kết quả trận được giữ, để thứ hạng của người khác không đổi.

- **Khôi phục:** trong 30 ngày, đăng nhập đúng mật khẩu thì được hỏi có khôi phục không. Tên đăng nhập và email được giữ chỗ trong thời gian này.
- **Đang có trận:** đang chơi hoặc làm host một trận live đang chạy thì phải đợi trận xong. Trận live chưa bắt đầu do người đó mở thì bị huỷ, trận async vẫn chạy tới hạn.
- **Access token cũ** còn dùng được tối đa 15 phút.

## Một tab trong trận

Mỗi tài khoản chỉ chơi hoặc xem ở một tab, tính cả trên nhiều máy. Ngoài trận thì mở bao nhiêu tab cũng được. Áp dụng cho cả live và async.

- Mỗi tab tự tạo `tab_id` ngẫu nhiên, giữ trong `sessionStorage` và gửi kèm mọi lệnh trong trận. Tải lại trang giữ nguyên `tab_id` nên vào thẳng.
- Redis ghi tab nào đang giữ trận của người dùng. Lệnh từ tab khác bị từ chối với `ACTIVE_ELSEWHERE`.
- Tab mới hiện "Bạn đang trong trận ở nơi khác" và nút **Chuyển sang đây**. Bấm thì tab cũ dừng.
- Tab cũ không còn kết nối thì tab mới vào luôn, không hỏi. Máy tắt đột ngột có thể mất khoảng nửa phút mới được tính là ngắt.
- Trình duyệt chép cả `sessionStorage` khi nhân đôi tab. Tab mới phải hỏi các tab khác qua `BroadcastChannel`, trùng thì tạo `tab_id` mới.

Khi chuyển tab, `game-api` làm đúng thứ tự:

1. Ghi tab mới vào Redis.
2. Phát `user.session_moved` để tab cũ biết và tự dừng.
3. Gọi `Unsubscribe` để ngắt kênh cũ.
4. Cấp token cho tab mới.

Tab cũ lỡ tin thì vẫn dừng khi lệnh kế tiếp của nó nhận `ACTIVE_ELSEWHERE`.

Đang ở một trận mà mở trận khác thì cũng phải bấm **Chuyển sang đây**. Trận cũ vẫn giữ chỗ và điểm, và coi người đó như đang rớt mạng cho tới khi họ chuyển lại.

## Giới hạn số lần thử

Đếm trong Redis, vượt ngưỡng thì trả `429`. Các số này là mức khởi điểm, chỉnh lại sau khi dùng thật.

- **Đăng nhập sai:** 10 lần trong 15 phút cho mỗi cặp tên đăng nhập và địa chỉ IP, 100 lần cho mỗi IP.
- **PIN sai:** 10 lần mỗi phút cho mỗi người, 100 lần cho mỗi IP. Tra PIN và vào bằng PIN dùng chung một bộ đếm.
- **Quên mật khẩu:** 3 lần mỗi giờ cho mỗi email, 20 lần cho mỗi IP.
- **Gửi link xác nhận:** 3 lần mỗi giờ cho mỗi tài khoản, không tính lần gửi lúc đăng ký.
- **Khôi phục, đổi email, xoá tài khoản:** nhập sai mật khẩu thì tính chung với đăng nhập sai.

Ngưỡng theo IP để rộng vì cả lớp thường dùng chung một mạng. Địa chỉ IP chỉ lấy từ thông tin do Cloudflare Tunnel và Traefik gắn, không tin giá trị trình duyệt tự gửi.

## Chống gian lận

- Đáp án đúng không gửi xuống khi câu còn mở, và có test cho việc này.
- Server đo giờ, database chặn trả lời hai lần.
- Tốc độ gửi đáp án và chat bị giới hạn.
- Người xem không nhắn được cho người chơi khi trận đang chạy, xem [Quyền chat](realtime.md#quyền-chat).
- Đánh dấu đáp án nhanh bất thường (nhóm A).

## Khoá bí mật

Các giá trị nằm trong một file `.env` ở thư mục gốc, chép từ `.env.example` và không commit. Mỗi service chỉ được nhận đúng biến nó cần, khai từng biến trong Docker Compose, không đưa cả file vào:

- **Chỉ gateway và Centrifugo:** các khoá `CENTRIFUGO_*`. Mật khẩu trang quản trị chỉ Centrifugo nhận.
- **Redis, Sentinel, Centrifugo, gateway và `game-api`:** `REDIS_PASSWORD`. Ở dev thêm RedisInsight và redis_exporter.
- **Chỉ `game-api`:** `DATABASE_URL` (ghép từ `POSTGRES_APP_PASSWORD`), `JWT_SECRET`, `SMTP_*`.
- **Chỉ bước chạy migration và tạo tài khoản:** `POSTGRES_USER`, `POSTGRES_PASSWORD`, tài khoản chủ database.

`game-api` đăng nhập database bằng tài khoản `quiz_app_login`, có quyền của vai trò `quiz_app` nên không xoá hay sửa được cấu trúc bảng.

Khi Centrifugo đọc lệnh báo tin từ PostgreSQL ([ADR 006](../adr/006-TinRiengQuaPostgres-PostgresConsumer.md)), nó dùng một tài khoản riêng chỉ đọc và xoá được bảng đó. `game-api` không ghi thẳng vào bảng mà gọi một hàm chỉ gửi được tới kênh riêng của một người.

Khi chạy thẳng trên máy, mỗi service cũng chỉ được nạp phần biến của nó.
