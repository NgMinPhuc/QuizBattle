# Luật chơi

Server giữ toàn bộ luật, giờ và điểm. Trình duyệt chỉ hiển thị và gửi câu trả lời.

## Trận live

![Vòng đời game live](../images/game-lifecycle.png)

Trận bắt đầu khi tới giờ, hoặc sau 10 giây đếm ngược nếu phòng đã đủ người. Không đủ 2 người hoặc host huỷ thì trận bị huỷ.

Người vào đặt nickname 1–20 ký tự, không trùng ai. Còn chỗ thì vào sảnh là người chơi luôn. Ở sảnh, bấm "Chuyển sang xem" để làm người xem, bấm ô trống để chơi lại. Trận đã chạy thì không đổi vai trò được nữa. Hết chỗ chơi thì được mời vào xem, hết cả chỗ xem thì phòng đầy.

Mỗi câu đi qua bốn bước:

1. **Giới thiệu**, 3 giây.
2. **Mở** cho trả lời. Câu đóng khi hết giờ, hoặc khi mọi người chơi đang kết nối đã trả lời.
3. **Công bố** đáp án, 5 giây.
4. **Bảng xếp hạng**, 5 giây.

Nếu cả phòng cùng rớt mạng, câu không đóng sớm mà chờ hết giờ.

Câu có video (nhóm A) thêm bước **xem video** giữa giới thiệu và mở. Server chờ hết độ dài video cộng 3 giây rồi mới mở câu, đồng hồ cũng chỉ chạy từ lúc đó.

Xáo câu hỏi và đáp án (nhóm A): trận live xáo một lần cho cả phòng, trận async xáo riêng từng lượt.

Hết câu cuối thì trận kết thúc. Nếu mọi người chơi đều rời, trận kết thúc sớm.

## Trận async

Trả lời xong, người chơi xem kết quả rồi tự bấm sang câu kế. Đồng hồ của một câu chỉ chạy khi server gửi câu đó, nên đóng trang chỉ lỡ câu đang mở. Tải lại trang thì nhận đúng câu đó với hạn cũ, không được thêm giờ.

Mỗi trận tối đa 100 người chơi, không có người xem. Mỗi người có 1 lượt, host tăng được; nhiều lượt thì lấy lượt cao nhất.

Tới giờ đóng, lượt đang làm dở dừng ngay và câu chưa làm tính 0 điểm. Hạn của mỗi câu là mốc sớm hơn giữa giờ của câu và giờ đóng trận. Nếu không còn đủ giờ làm hết, người chơi được cảnh báo trước khi bắt đầu.

## Chat trong trận

Chỉ trận live có chat và người xem.

- **Ở sảnh và sau khi trận kết thúc:** người chơi và người xem chat chung.
- **Khi trận đang chạy:** người xem không nhắn vào chat chung được nữa, chỉ đọc, để không nhắc đáp án. Nhóm A thêm khung riêng, chỉ người xem thấy và nhắn.

Chat luôn mở suốt trận, kể cả khi câu đang mở. Không có tuỳ chọn khoá chat. Emote theo cùng quy tắc.

Trên điện thoại, chat người chơi mở bằng nút ở sảnh và trong trận, hiện sẵn khi kết thúc. Trên máy tính, chat luôn mở ở cột bên.

## Tính điểm

Sai hoặc bỏ trống được 0 điểm. Đúng thì càng nhanh càng cao:

```
điểm = round(1000 × (1 − 0.5 × t / T))
t: thời gian trả lời, T: thời gian của câu
```

Ví dụ câu 20 giây, trả lời đúng sau 5 giây được 875 điểm.

- **Đúng liên tiếp (nhóm A):** câu đúng thứ 2 liên tiếp được thưởng 100, thứ 3 là 200, thứ 4 là 300, thứ 5 là 400, từ thứ 6 trở đi là 500 mỗi câu. Ví dụ câu đúng thứ 3 liên tiếp được 875 điểm thì nhận 875 + 200 = 1075.
- **Mất chuỗi:** trả lời sai, bỏ trống hoặc lỡ câu vì rớt mạng thì chuỗi về 0. Rớt mạng mà không lỡ câu nào thì giữ chuỗi. Chuỗi tính riêng từng lượt chơi, cả live và async.
- **Power-up nhân đôi (nhóm A):** trả lời sai bị trừ 500, nhưng điểm không xuống dưới 0. Chỉ nhân điểm của câu, không nhân thưởng đúng liên tiếp.
- **Bằng điểm:** ai có tổng thời gian ít hơn xếp trên; bằng cả hai thì hoà.
- **Bù trễ mạng:** server nhận đáp án trễ tối đa 300 ms và chờ hết khoảng này mới công bố. Đáp án đến trong lúc đó tính `t = T`, tức 500 điểm nếu đúng.

Phần ghi "nhóm A" làm sau, theo [PRD](prd.md). Bản đầu chỉ tính điểm theo công thức trên.

## Thế nào là đúng

- **Chọn một, đúng/sai:** trùng đáp án.
- **Chọn nhiều:** chọn đủ, không thừa không thiếu.
- **Điền chữ:** khớp một trong các đáp án chấp nhận, tối đa 100 ký tự. Không phân biệt hoa thường và khoảng trắng thừa. Người soạn có thể cho phép bỏ dấu hoặc so theo số.

## Rớt mạng và rời trận

- **Mở trận ở tab hoặc máy khác:** mỗi tài khoản chỉ chơi hoặc xem ở một tab. Chuyển sang tab mới thì tab cũ dừng, điểm và câu đã trả lời giữ nguyên.
- **Rớt mạng:** vẫn giữ chỗ. Câu nào lỡ thì 0 điểm, nối lại là chơi tiếp.
- **Rời khi còn ở sảnh:** trả lại chỗ và nickname, vào lại được nếu còn chỗ.
- **Chủ động rời khi trận đang chạy:** giữ điểm đã có, các câu sau tính 0 và không vào lại được.
- **Trận 1v1:** không có luật xử thua riêng. Một người rời hoặc rớt mạng thì người kia vẫn chơi hết trận, cuối trận ai nhiều điểm hơn thì thắng, kể cả người đã rời sớm.
- **Host rớt mạng:** trận vẫn chạy bình thường.

## Server truyền tin ngừng giữa trận

Đây là khi gateway hoặc Centrifugo chết, tin không tới được ai. Một người tự rớt mạng thì không tính, trận vẫn chạy.

- **Tạm dừng:** đồng hồ của cả phòng dừng, trận không sang bước mới. Tới giờ bắt đầu mà server truyền tin đang chết thì trận cũng chờ.
- **Đáp án gửi trong lúc dừng:** vẫn nhận, thời gian trả lời tính tới lúc đồng hồ dừng.
- **Chạy lại:** trận tiếp tục đúng bước đang dở. Khoảng dừng được cộng vào hạn của bước đó và không tính vào thời gian trả lời.
- **Quá 5 phút:** trận bị huỷ, người chơi thấy lý do.

Trận async không bị ảnh hưởng vì không đi qua phần realtime.

## Server khởi động lại

- **Trận đang chờ:** lịch được nạp lại từ database.
- **Trận đang chạy:** chạy tiếp từ đúng bước đang dở. Điểm và câu đã trả lời giữ nguyên.
- **Bù giờ:** khoảng server ngừng được cộng vào hạn của bước đang chạy và không tính vào thời gian trả lời.
- **Không khôi phục được:** server ngừng quá 5 phút hoặc mất dữ liệu trận trong Redis thì trận bị huỷ, người chơi thấy lý do.
