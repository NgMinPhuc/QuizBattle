# Kiểm thử

## Luật và quyền

- **Luật chơi:** chấm điểm, xếp hạng, vòng đời trận. Dùng đồng hồ giả để không phải chờ.
- **Đúng liên tiếp (nhóm A):** thưởng từ câu thứ 2, dừng ở 500; sai, bỏ trống và lỡ câu đều về 0; khởi động lại giữa trận vẫn giữ chuỗi.
- **Sát giờ:** đáp án tới đúng lúc hết giờ, trễ trong 300 ms và trễ hơn 300 ms.
- **Cùng lúc:** hai người giành chỗ cuối, một người gửi đáp án hai lần.
- **Trận 1v1:** người nhiều điểm hơn rời sớm thì trận vẫn chạy hết và người đó vẫn có thể thắng.
- **Quyền API:** mỗi API thử với chủ quiz, host, người chơi, người xem và người ngoài. Không câu trả lời nào cho người chơi chứa đáp án khi câu còn mở.
- **Giới hạn tốc độ:** nhập sai mật khẩu, sai PIN và xin link đặt lại quá số lần.

## Đăng nhập và tab

- Hai tab cùng gia hạn thì cả hai vẫn đăng nhập. Dùng lại token cũ sau 10 giây thì bị đăng xuất.
- Link đặt lại mật khẩu: dùng lần hai, dùng khi hết hạn, dùng link cũ sau khi xin link mới đều bị từ chối. Link xác nhận email cũng vậy.
- Email chưa xác nhận: vẫn chơi được, xin đặt lại mật khẩu thì không có thư nào được gửi. Hai tài khoản cùng một email thì chỉ một tài khoản xác nhận được.
- Xoá tài khoản: bị chặn khi trận live đang chạy; khôi phục được trước 30 ngày; sau 30 ngày thì mất thông tin cá nhân nhưng thứ hạng trận cũ không đổi, và đăng ký lại được tên đó.
- Mở trận ở tab thứ hai, chuyển sang tab mới, tải lại trang, nhân đôi tab. Tab cũ không gửi được đáp án. Tab cũ nhận được `user.session_moved`. Đang ở trận live mà mở trận async thì bị hỏi chuyển.

## Realtime và khôi phục

- **Chat:** gửi một tin thật qua Centrifugo tới gateway rồi về client, để bắt lỗi sai cổng. Người xem nhắn được ở sảnh, bị từ chối ngay khi trận bắt đầu, nhắn lại được khi trận kết thúc.
- **Gateway:** chặn app lạ và kênh sai, gửi lại không trùng, thêm chat chỉ bằng YAML.
- **Token hết hạn:** trận dài hơn 15 phút vẫn nhận tin và chat được.
- **Tải lại giữa câu:** đồng hồ còn đúng số giây, câu đã trả lời không hiện lại ô trả lời.
- **Presence lỗi một lần:** không ai bị báo rớt mạng, câu không đóng sớm sai.
- **Sảnh:** `game-api` hoặc Redis khởi động lại thì `state_version` vẫn tăng.
- **Khôi phục:** tắt `game-api` khi câu đang mở rồi bật lại; trận chạy tiếp, không mất câu trả lời, không cộng điểm hai lần. Xoá snapshot thì trận bị huỷ có lý do.
- **Realtime ngừng:** tắt gateway, rồi tắt Centrifugo, ở từng bước của câu và lúc sắp bắt đầu. Đồng hồ dừng, bật lại thì chạy tiếp với hạn đã bù, đáp án gửi trong lúc dừng vẫn được tính. Quá 5 phút thì trận bị huỷ với `server_down`.
- **Realtime và `game-api` cùng ngừng:** thời gian bù không bị cộng hai lần.
- **Hai bản `game-api`:** tắt một bản, bản còn lại nhận trận và chạy tiếp.

## Tích hợp và thiết bị

- **Database:** chạy với PostgreSQL thật. Migration chạy `up`, `down` rồi `up` lại.
- **Backup:** khôi phục một bản vào database tạm và đếm lại số dòng.
- **Luồng chính:** 3 người chơi live hết 3 câu, một người rớt mạng rồi vào lại, và một lượt async trọn vẹn.
- **Thiết bị:** chạy luồng chính trên Chrome và Safari, cả điện thoại thật.

## Tải và độ trễ

Độ trễ đo bằng một chương trình vừa gọi `game-api` vừa nhận tin, để chỉ dùng một đồng hồ. Chương trình này chạy ở máy khác với server.

- **Một trận:** 20 kết nối. Đạt khi tin realtime p95 dưới 300 ms và API p95 dưới 200 ms.
- **Nhiều trận:** 50 trận cùng lúc, tức 1.000 kết nối, tăng dần trong vài phút. Đạt khi giữ được hai ngưỡng trên và không mất tin.
- **Mạng xấu:** dùng Toxiproxy để cắt và làm chậm mạng, tắt thử một Centrifugo, Redis chính và gateway. Phần hạ tầng đã có `make failover-check`, xem [Vận hành](operations.md#thử-tắt-từng-service-của-bản-deploy).

Bài 1.000 kết nối gọi thẳng vào Traefik trong mạng nội bộ, không qua link tạm của Cloudflare, vì link đó chỉ nhận 200 yêu cầu cùng lúc.
