# PRD: Quiz Battle

Quiz Battle là game đố vui nhiều người chơi trên trình duyệt. Host mở một bộ câu hỏi thành trận đấu, người chơi vào bằng mã PIN, trả lời đúng và nhanh thì được nhiều điểm.

## Vấn đề

Tổ chức một buổi thi đố thường phải có người điều khiển từng câu, và cả nhóm phải có mặt cùng lúc. Người chơi thì ngại vào trận rườm rà và dễ mất điểm khi rớt mạng.

Quiz Battle giải quyết bằng ba cách:

- Host cài đặt một lần, server tự chạy trận.
- Có thêm cách chơi lúc rảnh cho nhóm khó hẹn giờ.
- Rớt mạng thì vào lại đúng câu đang chơi, điểm vẫn còn.

## Dành cho ai

- **Host** là giáo viên, trưởng nhóm hay bất kỳ ai muốn đố người khác. Họ cần soạn một lần, dùng lại cho nhiều nhóm và xem được kết quả.
- **Người chơi** cần vào nhanh trên điện thoại, biết ngay mình đúng hay sai và đang đứng thứ mấy.

Hai nhóm dùng chung một loại tài khoản, và ai cũng phải đăng nhập mới chơi hay xem được. Có tài khoản thì mới lưu được lịch sử và vào lại đúng trận khi rớt mạng. Host vẫn chơi được trận của mình.

## Một trận diễn ra thế nào

Host chọn bộ câu hỏi, đặt giờ và nhận PIN cùng link để mời mọi người. Người chơi nhập PIN, chọn nickname rồi đợi ở sảnh.

Đến giờ, trận tự chạy. Mỗi câu hiện cùng lúc trên mọi máy kèm đồng hồ đếm ngược. Hết giờ thì hiện đáp án, điểm và bảng xếp hạng, rồi sang câu tiếp theo.

Hết câu cuối, mọi người thấy kết quả chung cuộc và trận được lưu vào lịch sử.

## Các cách chơi

- **Live:** cả phòng cùng trả lời một câu theo cùng một đồng hồ. Mỗi trận từ 2 đến 10 người chơi, thêm tối đa 10 người xem. Đây là cách chơi chính. Chỉ có 2 người thì đó chính là trận 1v1. Giới hạn số người là tạm thời: chạy ổn rồi thì dự tính nâng số người chơi lên nếu hệ thống cho phép.
- **Async:** host đặt hạn đóng (mặc định 7 ngày), mỗi người tự chọn lúc chơi và có đồng hồ riêng. Mỗi trận tối đa 100 người chơi, không có người xem. Hợp với bài tập về nhà.

Cả hai cách chơi đều vào bằng PIN hoặc link host gửi. Trận async đã vào thì nằm ở trang chủ của người chơi đến khi hết hạn, lúc nào rảnh thì mở ra làm.

## Mục tiêu

- Một trận live 10 người chơi và 10 người xem chạy từ đầu đến cuối mà host không phải điều khiển.
- Mọi người thấy câu hỏi gần như cùng lúc, độ trễ tin p95 dưới 300 ms. Đo từ lúc `game-api` gửi đến lúc trình duyệt nhận, với 20 kết nối mỗi trận, mạng ổn định và server đặt trong khu vực.
- Rớt mạng 10 giây rồi nối lại vẫn chơi tiếp được.
- Không gian lận được bằng cách đọc dữ liệu gửi xuống trình duyệt.
- Phần realtime dùng lại được cho app khác mà không sửa code.

## Phải có

Mỗi dòng dưới đây cũng là điều kiện để coi tính năng đó là xong.

- **Tài khoản:** đăng ký, đăng nhập bằng tên đăng nhập và mật khẩu, đăng xuất được; đăng ký xong nhận link xác nhận email, chưa xác nhận vẫn chơi được; đổi được mật khẩu, quên thì lấy lại qua email đã xác nhận; xoá được tài khoản và khôi phục trong 30 ngày; tên đăng nhập 3–30 ký tự; mật khẩu từ 8 ký tự, tối đa 72 byte; không bị bắt đăng nhập lại giữa trận. Mở link mời khi chưa đăng nhập thì đăng nhập xong quay lại đúng trận đó.
- **Soạn quiz:** tạo, sửa, xoá được, với bốn loại câu là chọn một, đúng/sai, chọn nhiều và điền chữ. Tên quiz tối đa 120 ký tự. Mỗi bộ 1–50 câu; nội dung câu tối đa 300 ký tự, mỗi lựa chọn tối đa 200; câu chọn một và chọn nhiều có 2–4 lựa chọn. Mỗi câu 5–120 giây, mặc định 20. Quiz soạn dở được lưu là nháp; đủ câu và đủ đáp án mới mở trận được.
- **Tạo trận:** chọn live hoặc async, đặt giờ, số người và nhãn lớp (tối đa 50 ký tự). Huỷ được khi trận chưa bắt đầu.
- **Vào trận:** vào được bằng PIN và bằng link. Trận async chưa làm hiện ở trang chủ. PIN sai có báo lỗi. Với trận live, vào muộn hoặc hết chỗ chơi thì được mời vào xem, hết cả chỗ xem thì báo phòng đầy. Còn chỗ thì vào sảnh là người chơi luôn, muốn xem thì đổi ở sảnh. Trận async đủ người thì báo đầy.
- **Chơi live:** tự bắt đầu, tự chuyển câu, tự kết thúc. Đáp án đúng chỉ gửi xuống sau khi câu đóng.
- **Chơi async:** trả lời xong biết kết quả ngay, bấm sang câu kế mới tính giờ. Trận đóng thì bảng xếp hạng không đổi nữa.
- **Kết quả:** điểm khớp công thức ở [Luật chơi](game-rules.md) và xem lại được trong lịch sử. Host xem được theo lớp và mở lại cho lớp khác.
- **Một tab trong trận:** mỗi tài khoản chỉ chơi hoặc xem ở một tab; mở ở tab hay máy khác thì chuyển sang đó được, điểm vẫn giữ.
- **Mất kết nối:** tải lại trang hay rớt mạng đều quay về đúng câu. Host rớt mạng thì trận vẫn chạy.
- **Khôi phục trận:** `game-api` khởi động lại giữa trận thì trận chạy tiếp từ câu đang chơi, điểm và câu đã trả lời còn nguyên. Phần realtime ngừng thì trận tạm dừng, sống lại thì chạy tiếp và được bù giờ.
- **Thiết bị:** chạy tốt trên hai bản mới nhất của Chrome và Safari, điện thoại và máy tính, màn rộng từ 360 px.
- **Triển khai:** cả hệ thống khởi động bằng một lệnh Docker Compose.

## Làm sau

**Nhóm A**, làm ngay khi phần trên xong:

- Chat, emote và hai power-up: nhân đôi, loại bớt.
- Thưởng khi trả lời đúng liên tiếp (streak), theo [Luật chơi](game-rules.md#tính-điểm).
- Ảnh, video và lời giải thích trong câu hỏi. Video tối đa 60 giây; đồng hồ trả lời chỉ chạy sau khi video hết.
- Xáo câu hỏi và xáo đáp án, host bật khi tạo trận.
- Chat riêng của người xem trong lúc trận live đang chạy. Người chơi không thấy chat này.
- Báo cáo CSV cho host.
- Bảng xếp hạng chung và phát hiện gian lận cơ bản.

Riêng chat bản tối thiểu cần làm sớm, vì nó là app thứ hai để chứng minh phần realtime dùng lại được. Bản này có một khung chat luôn mở. Người xem nhắn được ở sảnh và sau khi trận kết thúc; trong trận thì chỉ đọc.

**Nhóm B**, làm nếu còn thời gian:

- Đăng nhập Google, thư viện quiz công khai, nhập câu hỏi từ CSV/JSON.
- Loại trực tiếp, nhiều vòng, chuộc lỗi, xem lại trận, thêm loại câu.
- Câu "đoán ảnh": ảnh rõ dần qua 4 bản, mỗi bản mở sau 1/4 thời gian.
- AI soạn nháp câu hỏi, host xem lại rồi mới xuất bản. Chỉ giữ tính năng này nếu ít nhất 70% câu dùng được ngay và nhanh hơn soạn tay từ 3 lần.

## Không làm

- Mạng xã hội: kết bạn, theo dõi, bài đăng, inbox riêng.
- Gọi video hoặc thoại, thanh toán.
- App native. Thay vào đó, web phải dùng tốt trên điện thoại.

## Rủi ro và cách xử lý

- **Phạm vi rộng:** chỉ bắt đầu nhóm A khi mọi dòng ở "Phải có" đã đạt. Ngoại lệ duy nhất là chat bản tối thiểu.
- **gRPC và gateway:** đã thử một gateway tối thiểu, chạy được. Kết quả ở [Realtime](../technical/realtime.md).
- **Video nặng:** xử lý ở `media-worker` riêng để không làm chậm trận đang chơi. Làm sau ảnh, trên cùng một đường tải lên.
- **Độ trễ trên mạng thật:** mới đo trên một máy. Đo lại từ máy khác ngay khi có bản đầu tiên chạy trên server.

Giao diện xem ở [wireframe](wireframe.html). Nút "Bản đầu / Nhóm A" ở đầu trang cho biết phần nào làm trước.
