# Phân tích UX luồng chơi: Wayground, Gimkit, Blooket, Kahoot (mobile 390x844 @2x)

- **Mục đích:** học cách bốn game quiz xử lý nhịp độ, màu sắc, nút bấm, phản hồi, để áp dụng cho game Sync/Async trên MXH của bạn.
- **Ảnh:** thư mục `report_assets/` cạnh file này. Ảnh mobile 780x1688 px; vài ảnh màn host của Blooket là desktop 1524x1664 px.
- **Mức độ phủ:**

| Nền tảng | Async | Sync | Ghi chú |
|---|---|---|---|
| Wayground | Đủ luồng (12 màn) | 3 màn | Thiếu đếm ngược, leaderboard và kết quả cuối của Sync |
| Gimkit | Gần như không chụp được | Đủ luồng (21 màn) | Tài khoản chưa thuộc lớp nên không giao được bài |
| Blooket | Đủ luồng (14 màn) | Đủ luồng (14 màn) | Chỉ có một người chơi nên bảng xếp hạng chỉ một hàng |
| Kahoot | Không chụp | Đủ luồng (34 màn, host + player) | Gói free giới hạn 10 người; chỉ một người chơi |

- **Mục lục:** [Phần 1: Wayground](#phần-1-wayground) · [Phần 2: Gimkit](#phần-2-gimkit) · [Phần 3: Blooket](#phần-3-blooket) · [Phần 4: Kahoot](#phần-4-kahoot) · [Giới hạn chung](#giới-hạn-chung)
- **Cách đọc:** mỗi màn có một ảnh và 3 gạch đầu dòng (mục tiêu UX, chi tiết đáng học, gợi ý cho game của bạn), viết bằng lời của mình.

---

# Phần 1: Wayground

### A. Luồng ASYNC (Student paced)

#### 1. Host: chọn chế độ và cài đặt phiên
![](report_assets/00_async_host_setup.png)
- **Mục tiêu UX:** Cho người tạo phiên chọn kiểu chơi và vài luật chính trong một màn, rồi bấm Start.
- **Chi tiết đáng học:** Chế độ hiện thành các thẻ nhỏ có một câu mô tả ngay bên dưới. Chỉ một nhóm "Primary Settings" lộ ra (số lần thử, đồng hồ, Strike & Shield); phần còn lại gập vào "More settings". Nút Start nằm cố định ở góc trên, luôn thấy được.
- **Gợi ý cho game của bạn:** Giữ 3–4 thiết lập chính hiển thị sẵn, còn lại gập lại. Mỗi chế độ kèm đúng một câu mô tả để người tạo hiểu ngay khác biệt Sync và Async.

#### 2. Host: lobby và mã tham gia
![](report_assets/01_async_host_lobby.png)
- **Mục tiêu UX:** Đưa mã tham gia đến học sinh nhanh nhất, rồi bắt đầu.
- **Chi tiết đáng học:** Hai bước đánh số "vào địa chỉ → nhập mã", mã chữ số lớn có nút copy bên cạnh. Hàng nút chia sẻ vào Classroom/Teams/... nằm ngay dưới. Nút "START NOW" hồng gradient là điểm nhấn duy nhất trên nền tối.
- **Gợi ý cho game của bạn:** Mạng xã hội thì thay "mã" bằng link mời hoặc deep link. Giữ mẫu: một hành động chính nổi bật, chia sẻ ở ngay dưới, copy một chạm.

#### 3. Học sinh: vào game và đặt tên
![](report_assets/02_async_student_join.png)
- **Mục tiêu UX:** Vào phòng với ít thao tác nhất, không phải nghĩ nhiều.
- **Chi tiết đáng học:** Tên được điền sẵn, chỉ có một nút Start xanh lá và một nút đổi tên ngẫu nhiên nhỏ bên cạnh. Cài đặt âm thanh và đọc to nằm ngay dưới, không chiếm chỗ. Mã phòng luôn hiện ở góc trên.
- **Gợi ý cho game của bạn:** Với người dùng đã có tài khoản MXH, bỏ hẳn bước đặt tên: dùng sẵn avatar và tên hiển thị. Chỉ giữ một nút vào.

#### 4. Học sinh: lobby chờ
![](report_assets/03_async_student_lobby.png)
- **Mục tiêu UX:** Biến thời gian chờ thành thời gian "chuẩn bị": xem xu, power-up, nhân vật.
- **Chi tiết đáng học:** Bảng tài nguyên (xu) và ba power-up khác màu nằm trên cùng. Nhân vật của mình đứng giữa màn, có nút sửa nhỏ. Các nút "Set theme" và "Reactions" ở đáy cho người chơi có việc để làm trong lúc chờ.
- **Gợi ý cho game của bạn:** Lobby không nên trống. Cho người chơi tùy biến avatar, xem vật phẩm và thả reaction để tạo cảm giác phòng đang có người, nhất là ở Sync.

#### 5. Câu hỏi (dạng nhập đáp án)
![](report_assets/04_async_question.png)
- **Mục tiêu UX:** Làm một việc duy nhất: đọc câu hỏi và trả lời.
- **Chi tiết đáng học:** Thanh trạng thái nhỏ gọn ở trên (hạng, xu, streak), số câu "n/12" nằm trên đầu khung câu hỏi. Ô nhập được focus sẵn. Nền bình tĩnh, ít màu, nên nội dung câu hỏi là thứ sáng nhất. Power-up nằm ở dải dưới cùng, tầm với của ngón cái.
- **Gợi ý cho game của bạn:** Giữ HUD ba chỉ số (hạng, thưởng, chuỗi) ở một dải duy nhất. Đặt công cụ hỗ trợ ở vùng ngón cái và để vùng giữa dành cho nội dung.

#### 6. Phản hồi đúng
![](report_assets/05_async_correct.png)
- **Mục tiêu UX:** Xác nhận ngay và cho cảm giác thưởng.
- **Chi tiết đáng học:** Đáp án chuyển thành nút xanh có dấu tích. Chỉ số streak nhảy lên ở HUD, còn điểm cộng được báo bằng chữ. Các power-up bị làm mờ để người chơi không bấm nhầm trong lúc chuyển câu.
- **Gợi ý cho game của bạn:** Phản hồi cần đến từ hai chỗ cùng lúc: ngay tại đáp án và ở chỉ số tổng. Khóa các điều khiển không còn dùng được trong giây chuyển tiếp.

#### 7. Phản hồi sai
![](report_assets/06_async_incorrect.png)
- **Mục tiêu UX:** Cho biết sai ở đâu và đáp án đúng là gì, mà không làm người chơi nản.
- **Chi tiết đáng học:** Đáp án đã chọn đổ đỏ, đáp án đúng đổ xanh, các lựa chọn còn lại biến mất để gọn màn. Một thanh "Incorrect" mờ ở dưới, không phải popup chắn màn hình. Streak về 0 nhưng không có hiệu ứng phạt nặng.
- **Gợi ý cho game của bạn:** Ẩn đáp án thừa để mắt dồn vào cặp đúng/sai. Tránh popup che màn khi sai: phản hồi nhẹ, rồi tự chuyển sang câu tiếp.

#### 8. Thanh power-up trong câu hỏi
![](report_assets/07_async_powerup_bar.png)
- **Mục tiêu UX:** Cho người chơi một quyết định chiến thuật nhỏ mà không rời câu hỏi.
- **Chi tiết đáng học:** Ba biểu tượng power-up khác màu (xanh lá, tím, cam), mỗi cái một vai: nhân đôi điểm có rủi ro, xóa bớt đáp án, bảo vệ streak. Nút Submit và Reset xuất hiện cùng hàng ở phía phải khi cần.
- **Gợi ý cho game của bạn:** Mỗi power-up nên có một màu và một vai rõ ràng, tối đa 3 cái cùng lúc. Một lựa chọn "cược" (rủi ro/phần thưởng) giữ nhịp thú vị mà không làm game phức tạp.

#### 9. Panel leaderboard giữa trận
![](report_assets/08_async_leaderboard_panel.png)
- **Mục tiêu UX:** Cho xem vị trí của mình bất cứ lúc nào, nhưng không bắt buộc.
- **Chi tiết đáng học:** Panel phủ toàn màn, mở từ chip hạng ở HUD, có nút đóng rõ ràng. Hàng của "bạn" được tô nổi bật bằng nền vàng; hạng và điểm nằm cùng một hàng với avatar. Nội dung câu hỏi phía sau bị làm mờ.
- **Gợi ý cho game của bạn:** Với Async, leaderboard nên là thứ người chơi mở theo ý muốn (chạm vào chip hạng), không phải màn bắt buộc chen giữa các câu. Luôn làm nổi hàng của chính người dùng.

#### 10. Mini-game "Redemption" (làm lại câu sai)
![](report_assets/09_async_redemption_minigame.png)
- **Mục tiêu UX:** Biến việc sửa lỗi thành một khoảnh khắc thú vị thay vì một hình phạt.
- **Chi tiết đáng học:** Xuất hiện sau khi hết câu, kèm huy hiệu lớn ở giữa và một câu nhắc ngắn. Ba ô giống xúc xắc (1, 2, 3 chấm) để người chơi chọn mức cược, nhịp chuyển đổi rõ ràng so với phần còn lại.
- **Gợi ý cho game của bạn:** Cho cơ hội "chuộc lỗi" ở cuối phiên, có cược nhỏ. Đây là điểm hay để giữ người chơi Async ở lại đến câu cuối.

#### 11. Đánh giá trải nghiệm (NPS bằng emoji)
![](report_assets/10_async_nps_feedback.png)
- **Mục tiêu UX:** Thu phản hồi nhanh ngay khi cảm xúc còn nóng.
- **Chi tiết đáng học:** Năm khuôn mặt từ buồn đến yêu thích, một chạm là xong, không gõ chữ. Có lối thoát "Skip to summary" nhạt màu nhưng luôn thấy. Nhân vật đứng ngay trên thẻ làm màn có hơi ấm hơn.
- **Gợi ý cho game của bạn:** Hỏi cảm nhận bằng emoji một chạm ngay sau trận, luôn cho phép bỏ qua. Dữ liệu này dùng để chỉnh độ khó và nhịp.

#### 12. Màn kết quả
![](report_assets/11_async_result_summary.png)
- **Mục tiêu UX:** Tổng kết thành tích, tạo động lực chơi tiếp.
- **Chi tiết đáng học:** Lời khen cá nhân hóa ở đầu, hạng và điểm là hai con số lớn nhất, nhân vật được đặt giữa thẻ. Bên dưới là thanh chính xác (xanh/đỏ) và các thẻ chỉ số nhỏ (đúng, sai, thời gian trung bình, streak). Cuối có mục xem lại câu hỏi và nút Shop.
- **Gợi ý cho game của bạn:** Cấu trúc 3 tầng: cảm xúc (lời khen + hạng) → con số chính → chi tiết. Nút kế tiếp (cửa hàng, chơi lại, chia sẻ) nên có sẵn ở đây để kéo người chơi vòng lại.

---

### B. Luồng SYNC (Teacher led)

> Màn host của Teacher led là giao diện máy tính, vỡ ở bề ngang 390, nên chỉ chụp phía học sinh.

#### 13. Lobby chờ host bắt đầu
![](report_assets/12_sync_student_lobby.png)
- **Mục tiêu UX:** Cho người chơi biết "mình đã vào, đang chờ người dẫn" và không bị bỏ rơi.
- **Chi tiết đáng học:** Gần giống lobby Async nhưng bỏ các power-up, đổi thành nút làm mới ở góc phải trên. Dòng "Waiting for the host…" nằm ngay dưới thẻ tên, và có lời nhắn "bạn là người đầu tiên" khi phòng còn vắng.
- **Gợi ý cho game của bạn:** Ở Sync, lobby phải cho thấy ai đang có mặt (avatar, số người). Nếu phòng vắng, nói thẳng điều đó thay vì để màn trống.

#### 14. Câu hỏi ở chế độ Sync
![](report_assets/13_sync_question.png)
- **Mục tiêu UX:** Mọi người trả lời cùng một câu, cùng một lúc, do người dẫn quyết định nhịp.
- **Chi tiết đáng học:** Chỉ còn xu ở HUD, không có hạng hay streak, nên màn đơn giản hơn nhiều so với Async. Ảnh minh họa chiếm nửa trên, ô nhập ở giữa dưới. Nút "Raise Hand" ở góc dưới trái cho người chơi tương tác với host mà không cần nói.
- **Gợi ý cho game của bạn:** Sync cần ít thông tin hơn Async vì sự chú ý nên dồn vào chuyện đang xảy ra chung. Một nút "giơ tay" hoặc reaction là kênh tương tác nhẹ, rất hợp bối cảnh MXH.

#### 15. Sau khi nộp: chờ cả phòng
![](report_assets/14_sync_answered_waiting.png)
- **Mục tiêu UX:** Khóa câu trả lời và báo "xong phần của bạn, chờ người khác".
- **Chi tiết đáng học:** Màn bị làm tối nhẹ, ô đáp án chuyển xám và không sửa được. Một dải "QUESTION DONE" lớn nằm ngang ở dưới. Nút Raise Hand vẫn dùng được, tức người chơi không bị "đóng băng" hoàn toàn.
- **Gợi ý cho game của bạn:** Trạng thái chờ phải có dấu hiệu rõ (xám + dải thông báo) và vẫn còn một việc nhẹ để làm. Nên hiện số người đã nộp (ví dụ "7/10") để giảm cảm giác chờ vô định.

---

### C. So sánh nhanh Sync và Async (rút ra từ Wayground)

| Khía cạnh | Async (Student paced) | Sync (Teacher led) |
|---|---|---|
| Ai giữ nhịp | Người chơi | Host |
| HUD | Hạng, xu, streak | Chỉ xu |
| Power-up / mini-game | Có (power-up, Redemption) | Không thấy ở lượt chơi này |
| Leaderboard | Mở theo ý muốn | Do host điều khiển |
| Kết thúc | Màn tổng kết cá nhân | Chưa chụp được |
| Ý tưởng chính | Thưởng, chuỗi, cược nhỏ để giữ chân | Cùng một câu, cùng một lúc, tương tác nhẹ |

---

# Phần 2: Gimkit

Ghi chú chụp ngày 2026-12-21. Chế độ đã chơi: kit 3 câu tự tạo, mode 'Don't Look Down' (Play Live). Host + 1 người chơi khác (tab riêng, tên Mimi).

#### 1. Trang chủ khi chưa đăng nhập (Async)
![](report_assets/gimkit_01_home_logged_out.png)
- **Mục tiêu UX:** Giới thiệu & chuyển đổi: một lời nhắn của người sáng lập + CTA Sign Up.
- **Chi tiết đáng học:** CTA tím lớn chiếm cả chiều ngang, 'Join Game' và 'Login' là link phụ nhỏ bên dưới; câu mô tả mô hình 'học sinh tự trả lời theo nhịp riêng'.
- **Gợi ý cho game của bạn:** Người chơi vào thẳng bằng mã/link nên đặt hành động Join nổi bật; giọng 'người làm game' tạo tin cậy.

#### 2. Trang bộ câu hỏi (kit) – điểm xuất phát của host (Sync)
![](report_assets/gimkit_02_kit_page.png)
- **Mục tiêu UX:** Host thấy kit và chọn cách chơi: Play Live / Practice / Edit / Copy.
- **Chi tiết đáng học:** Menu dọc dạng danh sách icon + chữ, mục đang chọn tô tím; ảnh bìa vuông to. Trên 390px phần nội dung câu hỏi bị ép ra ngoài (layout desktop).
- **Gợi ý cho game của bạn:** Mỗi nội dung có một 'cổng' rõ ràng: chơi live với bạn bè hay luyện một mình – tách thành hai lựa chọn đầu menu.

#### 3. Chọn chế độ chơi – thẻ nổi bật (Sync)
![](report_assets/gimkit_03_host_mode_picker_featured.png)
- **Mục tiêu UX:** Host chọn một chế độ (mode) cho cùng một bộ câu hỏi.
- **Chi tiết đáng học:** Modal tối nền xanh navy, tên mode chữ nghiêng đậm kiểu game, nút 'Continue' trắng bo tròn; bên dưới là danh sách thẻ ảnh minh hoạ lớn, thẻ nổi bật có viền vàng.
- **Gợi ý cho game của bạn:** Cùng một nội dung nhưng 'đổi luật chơi' bằng mode: có thể làm vài mode nhẹ cho nhóm bạn, thẻ lớn có ảnh để người chơi hiểu ngay vibe.

#### 4. Danh sách mode cuộn dài (Sync)
![](report_assets/gimkit_04_host_mode_list_scrolled.png)
- **Mục tiêu UX:** Cho thấy độ rộng kho mode (2D, Fun Picks, Tycoon Twists…).
- **Chi tiết đáng học:** Danh sách dọc các thẻ ảnh, mỗi thẻ một tên + khẩu hiệu ngắn; cuộn rất dài (~6800px).
- **Gợi ý cho game của bạn:** Nhóm mode theo thể loại và dùng khẩu hiệu một dòng; đừng bắt người dùng đọc luật dài.

#### 5. Tuỳ chọn trước khi mở phòng (Sync)
![](report_assets/gimkit_05_sync_host_game_options.png)
- **Mục tiêu UX:** Host chỉnh vài tham số (thời lượng, checkpoint, nickname tự sinh, cho vào muộn).
- **Chi tiết đáng học:** Mỗi tuỳ chọn là một thẻ trắng: tên đậm + mô tả 1 dòng + ô chọn ở bên phải; mặc định hợp lý (10 phút). Ô chọn bị cắt mép ở 390px.
- **Gợi ý cho game của bạn:** Ít tuỳ chọn, có mặc định, có công tắc 'Join late' và 'tên ngẫu nhiên' – rất hợp phòng chơi nhóm MXH.

#### 6. Lobby của host – mã phòng (Sync)
![](report_assets/gimkit_06_sync_host_lobby_code.png)
- **Mục tiêu UX:** Hiển thị mã tham gia thật lớn và nút Start.
- **Chi tiết đáng học:** Mã 6 số chữ trắng khổng lồ trên nền tím; nút 'Start Game' xanh lá ở đáy; 3 icon (skin, sticker, cài đặt) góc phải; có chú thích 'Joining as a player' – host cũng chơi được; nền là màn chơi thật với avatar đứng chờ.
- **Gợi ý cho game của bạn:** Mã ngắn 6 số, chữ siêu to dễ đọc/nhập; lobby là chính bối cảnh game nên người chờ đã 'ở trong game'. Nút Start màu xanh duy nhất để nhấn.

#### 7. Nhập mã phòng (học sinh) (Sync)
![](report_assets/gimkit_07_sync_student_join_code.png)
- **Mục tiêu UX:** Điền mã để vào phòng.
- **Chi tiết đáng học:** Thẻ trắng nhỏ giữa màn hình trên nền hoạ tiết mờ; một ô duy nhất + nút Join xanh đậm; chữ đặt chỗ nằm giữa. Không cần tài khoản.
- **Gợi ý cho game của bạn:** Một ô – một nút, không đăng nhập: giảm ma sát tối đa cho người vào qua link/QR.

#### 8. Đặt tên hiển thị (Sync)
![](report_assets/gimkit_08_sync_student_name_entry.png)
- **Mục tiêu UX:** Bước thứ hai: nhập tên, Enter để vào.
- **Chi tiết đáng học:** Cùng khuôn thẻ với bước nhập mã nên cảm giác liền mạch; con trỏ nhấp nháy, viền ô đổi sang xanh khi focus. Nút Join là div (Enter hoạt động tốt).
- **Gợi ý cho game của bạn:** Gộp luồng 'mã → tên' trong cùng một thẻ để tăng tốc; gợi ý tên ngẫu nhiên/dễ thương cho người ngại gõ.

#### 9. Màn tải sau khi Join (Sync)
![](report_assets/gimkit_09_sync_student_loading.png)
- **Mục tiêu UX:** Che thời gian kết nối.
- **Chi tiết đáng học:** Nền tối + hoạ tiết, chấm xoay ở đáy-trái, câu 'Loading you in… This might take a while' chữ trắng lớn.
- **Gợi ý cho game của bạn:** Thông điệp thật thà khi tải lâu (có khi >8 giây) giúp người chơi không thoát; nên có animation dễ thương thay vì spinner trống.

#### 10. Lobby của học sinh – đã chơi được (Sync)
![](report_assets/gimkit_10_sync_student_lobby_playable.png)
- **Mục tiêu UX:** Cho phép 'chơi trong lúc chờ' để người đến sớm không chán.
- **Chi tiết đáng học:** Avatar tên Mimi cùng bạn khác đứng trên nền tảng; 3 nút điều khiển to (trái/phải màu tím, nhảy màu xanh lá) dính đáy; icon skin/sticker/cài đặt góc phải; có mũi tên hướng dẫn.
- **Gợi ý cho game của bạn:** Lobby tương tác (đi lại, đổi skin, thả sticker) làm thời gian chờ có giá trị; điều khiển ở vùng ngón cái.

#### 11. HUD khi vào trận (Sync)
![](report_assets/gimkit_11_sync_game_hud_start.png)
- **Mục tiêu UX:** Cho người chơi thấy mục tiêu, tài nguyên, thời gian còn lại.
- **Chi tiết đáng học:** Thanh tím trên cùng: icon bảng xếp hạng/ba lô/cài đặt + đồng hồ đếm ngược; hai 'viên thuốc' trắng: chiều cao (mục tiêu) và năng lượng (tài nguyên); nút tím 'Answer Questions' nổi, bên dưới là nút điều khiển. Có thông báo 'Starting game…' ngắn, không có đếm ngược 3-2-1 rõ ràng (ảnh bắt được ngay sau khi bắt đầu).
- **Gợi ý cho game của bạn:** Tách rõ 'chơi' và 'trả lời': nút 'Answer Questions' chủ động, người chơi tự quyết lúc nào trả lời – nhịp độc lập ngay trong phòng live. Đồng hồ trận hiển thị liên tục.

#### 12. Màn câu hỏi (Sync)
![](report_assets/gimkit_12_sync_question.png)
- **Mục tiêu UX:** Hiện câu hỏi và 4 lựa chọn dạng khối màu.
- **Chi tiết đáng học:** Modal kín gần toàn màn hình: tiêu đề câu hỏi trên nền xanh navy, 4 đáp án là bốn khối ngang màu đỏ/cam/xanh lá/xanh dương, cao ~110px, chữ trắng to; nút X đóng để quay lại màn chơi mà không trả lời.
- **Gợi ý cho game của bạn:** Đáp án là khối to chạm dễ + mã màu cố định; cho phép thoát (X) – khác kiểu bị ép. Phù hợp thao tác 1 tay.

#### 13. Phản hồi khi trả lời SAI (Sync)
![](report_assets/gimkit_13_sync_wrong_feedback.png)
- **Mục tiêu UX:** Báo sai và hiện đáp án đúng để học.
- **Chi tiết đáng học:** Nền đỏ san hô, chữ 'Incorrect!' lớn; khung hiển thị 'Correct Answer' + đáp án; nút 'Continue' có thanh chạy đếm ngược (~3 giây) bắt buộc dừng lại đọc; không rung/âm thanh nhìn thấy được.
- **Gợi ý cho game của bạn:** Phạt nhẹ bằng thời gian chờ (không trừ điểm gắt) và luôn hiển thị đáp án đúng – giữ cảm giác học, hợp trường học.

#### 14. Phản hồi khi trả lời ĐÚNG (Sync)
![](report_assets/gimkit_14_sync_correct_feedback.png)
- **Mục tiêu UX:** Thưởng ngay bằng tài nguyên.
- **Chi tiết đáng học:** Khối xanh lá lớn '+1000 Energy', hai nút 'Close' và 'Continue' to xếp dọc; thưởng gắn trực tiếp với vòng lặp game (năng lượng để di chuyển). Ảnh chụp lúc ổn định sau hiệu ứng mờ vào.
- **Gợi ý cho game của bạn:** Phần thưởng cụ thể, số lớn, màu xanh – và quyền chọn đóng hay tiếp tục trả lời tiếp. Đúng/sai cùng một khuôn, chỉ đổi màu và nội dung.

#### 15. Di chuyển & tiêu tốn năng lượng (Sync)
![](report_assets/gimkit_15_sync_platform_progress.png)
- **Mục tiêu UX:** Cho thấy 'kinh tế' của game: đúng → có năng lượng → dùng để leo.
- **Chi tiết đáng học:** Năng lượng giảm khi di chuyển (từ 2,425 xuống 2,155) trong khi chiều cao vẫn 0m; có chữ minh hoạ 'JUMP!' hướng dẫn cho lần đầu; đồng hồ trận vẫn chạy.
- **Gợi ý cho game của bạn:** Biến kiến thức thành tài nguyên dùng ở lớp chơi thứ hai; hướng dẫn bằng chữ vẽ tay ngay trong cảnh, không popup.

#### 16. Bảng xếp hạng giữa trận (Sync)
![](report_assets/gimkit_16_sync_leaderboard.png)
- **Mục tiêu UX:** Xem vị trí so với người khác bất cứ lúc nào.
- **Chi tiết đáng học:** Mở từ icon huy chương trên thanh trên: bảng tím hai cột (tên / chiều cao), hàng bo góc; ảnh chụp lúc đang mờ vào; nút X ở góc.
- **Gợi ý cho game của bạn:** Bảng xếp hạng là overlay theo yêu cầu, không chiếm màn chơi; chỉ 2 cột, dễ đọc ngay.

#### 17. Ba lô / tài nguyên (Sync)
![](report_assets/gimkit_17_sync_backpack_powerups.png)
- **Mục tiêu UX:** Xem tài nguyên đang có (nơi chứa power-up, vật phẩm).
- **Chi tiết đáng học:** Hộp tím tối 'RESOURCES' với một dòng 'ENERGY (2,155)' + icon pin; chữ nghiêng đậm kiểu game. Mode này chỉ có năng lượng nên chưa có power-up/shop; các mode Tycoon mới có upgrade/shop (không chụp được, xem Giới hạn).
- **Gợi ý cho game của bạn:** Ba lô dạng popup nhỏ, gọn; nên có mục tài nguyên rõ ràng để người chơi nhìn thấy 'tiền' của mình.

#### 18. Góc nhìn host khi đang chơi (Sync)
![](report_assets/gimkit_18_sync_host_view_in_game.png)
- **Mục tiêu UX:** Host vừa chơi vừa điều khiển phiên.
- **Chi tiết đáng học:** Thanh trên có logo, mã phòng (hộp đen), bảng xếp hạng, ba lô, cài đặt và nút đỏ 'kết thúc game'; phần còn lại giống màn người chơi. Phải cuộn ngang một chút trên 390px.
- **Gợi ý cho game của bạn:** Host cũng là người chơi: không cần màn hình điều khiển tách riêng; nút kết thúc màu đỏ riêng biệt.

#### 19. Xác nhận kết thúc game (Sync)
![](report_assets/gimkit_19_sync_host_end_confirm.png)
- **Mục tiêu UX:** Chống bấm nhầm khi kết thúc phiên.
- **Chi tiết đáng học:** Hộp thoại trắng với icon cảnh báo vàng, hai nút No (viền) / Yes (xanh dương); nền tối mờ.
- **Gợi ý cho game của bạn:** Hành động không đảo ngược cần một bước xác nhận; nút huỷ trung tính, nút đồng ý nổi bật.

#### 20. Kết quả cuối – host (Sync)
![](report_assets/gimkit_20_sync_host_final_results.png)
- **Mục tiêu UX:** Tổng kết lớp: xếp hạng và số liệu học tập.
- **Chi tiết đáng học:** Chữ 'GAME OVER' rồi bảng: xếp hạng bên trái, các thẻ trắng lớn bên phải ('trả lời đúng cả lớp', 'trả lời sai', 'thời gian leo') ; nút 'View Report' và 'Back To Lobby' dính đáy; nút 'Rewards' góc phải. Bố cục hai cột bị ép chật ở 390px.
- **Gợi ý cho game của bạn:** Kết quả có cả điểm vui (xếp hạng) lẫn số liệu học tập; nút 'Back to Lobby' để chơi lại ngay – đẩy retention.

#### 21. Kết quả cuối – học sinh (Sync)
![](report_assets/gimkit_21_sync_student_final.png)
- **Mục tiêu UX:** Cho người chơi biết thứ hạng cuối và thời gian.
- **Chi tiết đáng học:** Thẻ trắng khổng lồ chữ '2nd!' (xếp hạng là thông điệp chính), thẻ 'Climb Time' bên dưới, rồi bảng xếp hạng; nút 'Rewards' ở góc.
- **Gợi ý cho game của bạn:** Một con số to nhất là thứ hạng, các chi tiết xếp sau; cuộn dọc cho phần phụ. Rất hợp để chụp/share.

#### 22. Home – Assignments (trạng thái trống) (Async)
![](report_assets/gimkit_22_async_assignments_empty_home.png)
- **Mục tiêu UX:** Nơi bài tập giao theo hạn (async thật của Gimkit) xuất hiện cho người dùng.
- **Chi tiết đáng học:** Tab thời gian dạng viên thuốc (14 ngày tới / 45 ngày tới / 30 ngày qua), thẻ trống nét đứt có icon ngôi sao và câu giải thích; khối 'Classes' bên dưới cũng trống do tài khoản chưa thuộc lớp nào.
- **Gợi ý cho game của bạn:** Trạng thái rỗng thân thiện + lọc theo mốc thời gian là mẫu tốt cho danh sách 'thử thách chờ bạn' trong game async trên MXH.

### Giới hạn
- **Async thật (Assignments / Homework):** không chụp được. Tài khoản chưa thuộc lớp nào ('Classes' trống) nên không giao bài được; chỉ chụp trạng thái trống (ảnh 22). Gimkit cũng không có 'self-paced' mở bằng mã như Blooket.
- **Practice (luyện một mình):** bấm được nhưng ở 390px khối câu hỏi bị ép về chiều rộng 0 (layout desktop 2 cột), nên không có ảnh mobile; ở 1100px thì thấy câu hỏi + 4 khối màu y như màn live.
- **Đếm ngược 3-2-1, power-up, shop, upgrade, mini-game đặc trưng (Tycoon/Fishtopia…):** không chụp được. Mode 'Don't Look Down' bắt đầu bằng chữ 'Starting game…' chứ không đếm ngược và chỉ có tài nguyên năng lượng; chưa thử mode khác để tiết kiệm thời gian.
- **Đúng/sai chỉ chụp mỗi loại 1 lần;** thứ hạng cuối ở ảnh 21 là 2nd do host (là người chơi thứ hai) cũng nằm trong bảng, không phải do chơi giỏi.
- Giao diện host ở 390px bị cắt/ép ở vài chỗ (ảnh 05, 18, 20) – ghi lại như lưu ý, không sửa.
- Ảnh 14, 16 chụp lúc hiệu ứng mờ vào vừa xong/đang xong; nội dung rõ nhưng độ mờ nền có thể khác.

### So sánh Sync vs Async ở Gimkit
- **Sync (Play Live):** có mã 6 số, lobby chơi được, đồng hồ trận chung (10 phút), bảng xếp hạng overlay và màn kết quả có thứ hạng; host bấm Start/End.
- **Async:** Gimkit đưa phần này vào Assignments gắn lớp + Practice một mình; cả hai không cần host nhưng cần tài khoản/lớp (Assignments) hoặc nằm trong layout desktop (Practice).
- Cùng một khuôn câu hỏi/phản hồi (khối 4 màu, xanh = thưởng, đỏ = đáp án đúng + chờ 3s) ở cả hai kiểu, nên học một lần dùng được cả hai.
- Nhịp độc lập vẫn có trong sync: người chơi tự bấm 'Answer Questions' khi muốn, nên sync của Gimkit thực chất là 'đồng hồ chung + tiến độ riêng'.
- Điểm yếu trên mobile: host/practice/kết quả lớp là layout desktop bị ép; phần học sinh trong game thì thiết kế mobile tốt.

---

# Phần 3: Blooket

Set dùng: bộ trivia công khai 15 câu (chủ đề lễ hội mùa đông). Async = **Solo / Fishing Frenzy** (chơi một mình, giới hạn thời gian 2 phút do tôi đặt). Sync = **Host live / Gold Quest** (1 host desktop + 1 học sinh mobile, tài khoản người dùng, game đã End).

#### 1. Chọn chế độ game (Async)
![](report_assets/blooket_01_async_mode_select.png)
- **Mục tiêu UX:** để người chơi chọn "luật chơi" trước khi vào nội dung câu hỏi — cùng bộ câu hỏi, nhiều lớp game khác nhau.
- **Chi tiết đáng học:** danh sách dọc cuộn, mỗi mode là một logo lớn có mascot riêng trên nền tím có hoa văn mờ; không có chữ mô tả, chỉ nhận diện bằng hình. Tiêu đề banner tím to ở góc trên.
- **Gợi ý cho game của bạn:** tách "nội dung" (câu hỏi) khỏi "vỏ game" (mode); mỗi vỏ là một thương hiệu nhỏ, dễ share trên MXH ("mình đang chơi Fishing Frenzy").

#### 2. Thông tin mode (Async)
![](report_assets/blooket_02_async_mode_info.png)
- **Mục tiêu UX:** giúp chọn đúng mode trước khi vào chơi mà không cần đọc luật dài.
- **Chi tiết đáng học:** 4 ô chip (độ khó / kỹ năng / thời lượng lý tưởng / tần suất câu hỏi), có icon, một câu slogan trên dải tím; hai nút Back/Play lớn kiểu 3D; ô tùy chọn "Mastery Mode" nhỏ, mặc định tắt.
- **Gợi ý cho game của bạn:** "thẻ tóm tắt" 4 thuộc tính giúp quyết định trong 3 giây; dùng thời lượng ước tính để phù hợp lúc rảnh trên MXH.

#### 3. Đặt thời gian chơi (Async)
![](report_assets/blooket_03_async_timer_setup.png)
- **Mục tiêu UX:** async của Blooket là chơi theo đồng hồ, người chơi tự chọn độ dài phiên.
- **Chi tiết đáng học:** một ô số duy nhất ("Playing for ☐ min") + nút Play; nền trời xanh/biển, rất ít chữ; mặc định 7 phút.
- **Gợi ý cho game của bạn:** cho người chơi tự chốt độ dài phiên (1–2–5 phút) giúp giảm rào cản bắt đầu trên MXH.

#### 4. Màn chơi chờ (Async)
![](report_assets/blooket_04_async_fishing_idle.png)
- **Mục tiêu UX:** vòng lặp chính: chạm để quăng cần → câu hỏi xuất hiện như "sự kiện bất ngờ".
- **Chi tiết đáng học:** HUD gọn: điểm (lbs) ở thanh tím trên, đồng hồ đếm ngược dạng tab nhỏ, cờ đích để kết thúc sớm; hướng dẫn mờ "Click Anywhere to Cast" ở đáy; không có đếm ngược vào game — vào là chạy luôn đồng hồ.
- **Gợi ý cho game của bạn:** một hành động "chạm bất kỳ đâu" làm nhịp thở giữa các câu; vào game ngay, không màn đếm ngược dài.

#### 5. "Hooked!" (Async)
![](report_assets/blooket_05_async_hooked.png)
- **Mục tiêu UX:** tạo hồi hộp/phần thưởng chờ đợi trước khi hiện câu hỏi (cá cắn câu).
- **Chi tiết đáng học:** biển hiệu cam nghiêng, chữ rất to, viền trắng; nền hơi mờ viền; hướng dẫn tiếp theo ngay trên biển.
- **Gợi ý cho game của bạn:** biến việc "sắp bị hỏi" thành khoảnh khắc có hiệu ứng; nhịp ~1–2 giây.

#### 6. Câu hỏi (Async)
![](report_assets/blooket_06_async_question.png)
- **Mục tiêu UX:** trả lời nhanh bằng 1 chạm.
- **Chi tiết đáng học:** 4 nút to full-width xếp dọc, 4 màu cố định (cam/xanh dương/xanh lá/đỏ), bóng 3D dưới nút; hình minh họa bên trái, chữ câu hỏi bên phải; không có đồng hồ riêng cho từng câu (áp lực nằm ở đồng hồ tổng); nút loa ở góc trái.
- **Gợi ý cho game của bạn:** câu hỏi dùng ngón cái được ở nửa dưới màn hình; màu cố định theo vị trí giúp nhận diện nhanh.

#### 7. Phản hồi sai (Async)
![](report_assets/blooket_07_async_incorrect.png)
- **Mục tiêu UX:** báo sai rõ ràng nhưng không phạt nặng, vẫn dạy đáp án đúng.
- **Chi tiết đáng học:** thanh trên đổi sang đỏ; đáp án chọn sai tô đỏ + dấu ✕; đáp án đúng hiện xanh lá nhạt + dấu ✓; còn lại xám. Có dải "Wait 1 second" bắt dừng ngắn để người chơi nhìn đáp án đúng — chặn bỏ qua.
- **Gợi ý cho game của bạn:** cho 1–2 giây bắt buộc xem đáp án đúng; dùng màu cả thanh HUD để báo kết quả ngay cả khi liếc mắt.

#### 8. Phản hồi đúng (Async)
![](report_assets/blooket_08_async_correct.png)
- **Mục tiêu UX:** thưởng niềm vui tức thì.
- **Chi tiết đáng học:** thanh trên xanh lá, pháo giấy nhiều màu rơi, chỉ đáp án đúng sáng xanh đậm, các nút khác chuyển xám; dải "Press Anywhere to Continue" có dấu ✓ — người chơi tự nhịp bấm tiếp, không tự chạy.
- **Gợi ý cho game của bạn:** pháo giấy + đổi màu HUD ≈ phản hồi "đã đúng" mà không cần đọc chữ; cho người chơi tự quyết lúc tiếp tục.

#### 9. Phần thưởng sau khi đúng — cá (Async)
![](report_assets/blooket_09_async_catch_reward.png)
- **Mục tiêu UX:** biến câu trả lời đúng thành một món sưu tầm có độ hiếm (tầng D…).
- **Chi tiết đáng học:** thẻ cam viền trắng giữa màn, nền tối đi để tập trung; tên cá, hình, tier chữ cái, cân nặng (điểm); lời nhắc "Click to Claim" ở đáy. Tên nhẹ kiểu "Easy One" cho độ hiếm.
- **Gợi ý cho game của bạn:** phần thưởng ngẫu nhiên có phân hạng độ hiếm làm động lực chơi tiếp và dễ chụp ảnh chia sẻ.

#### 10. Sau khi nhận thưởng (Async)
![](report_assets/blooket_10_async_after_claim.png)
- **Mục tiêu UX:** quay lại vòng lặp ngay lập tức.
- **Chi tiết đáng học:** điểm được cộng ở thanh trên, đồng hồ tiếp tục chạy; vòng lặp quăng–câu hỏi–nhận thưởng mất khoảng 10–15 giây/lượt.
- **Gợi ý cho game của bạn:** vòng lặp ngắn, 1 chạm/bước, tổng 10–15 giây.

#### 11. Vòng quay hằng ngày (Async)
![](report_assets/blooket_11_async_daily_wheel.png)
- **Mục tiêu UX:** thưởng hằng ngày/giữ chân người chơi, hiện ngay sau khi hết giờ.
- **Chi tiết đáng học:** modal trắng, vòng quay nhiều màu rực rỡ với số token trên từng múi; chạm vào vòng để quay; không có nút X — muốn thoát phải quay.
- **Gợi ý cho game của bạn:** daily reward gắn vào cuối phiên (thay vì màn hình riêng) để tăng tỉ lệ nhìn thấy; lưu ý ràng buộc "phải quay mới tiếp tục" là dark-pattern nhẹ.

#### 12. Kết quả vòng quay (Async)
![](report_assets/blooket_12_async_wheel_result.png)
- **Mục tiêu UX:** hiện kết quả quay rồi dẫn sang bảng thưởng.
- **Chi tiết đáng học:** vòng dừng, kim chỉ múi; nút "Next" xanh ngọc xuất hiện dưới.
- **Gợi ý cho game của bạn:** chuỗi modal ngắn (quay → tổng thưởng → kết quả) mỗi bước chỉ một nút.

#### 13. Bảng thưởng game (Async)
![](report_assets/blooket_13_async_game_rewards.png)
- **Mục tiêu UX:** tổng hợp phần thưởng (token, XP) sau phiên.
- **Chi tiết đáng học:** bảng 2 cột token/XP, dòng tổng in đậm, nền xanh nhạt, nút Next.
- **Gợi ý cho game của bạn:** hiện rõ "tiền tệ" và "XP" như hai vòng tiến trình dài hạn.

#### 14. Màn kết quả cuối (Async)
![](report_assets/blooket_14_async_result_summary.png)
- **Mục tiêu UX:** tóm tắt thành tích cá nhân (không có bảng xếp hạng).
- **Chi tiết đáng học:** "Great work!", số câu đã trả lời, độ chính xác dạng phân số + % chữ rất to màu vàng; dưới là thanh XP và các blook mở khoá (có khoá); nút "Play Again" ở thanh trên.
- **Gợi ý cho game của bạn:** một con số lớn dễ chụp màn hình; phản hồi tích cực dù chỉ 50%; thanh tiến trình mở khoá nhân vật dưới cùng.

#### 15. Nhập Game ID (Sync, học sinh)
![](report_assets/blooket_15_sync_join_gameid.png)
- **Mục tiêu UX:** vào phòng host chỉ bằng mã số.
- **Chi tiết đáng học:** một ô duy nhất "Game ID" + nút mũi tên; nền xanh trời có tuyết (theme mùa), logo lớn; không bắt đăng nhập (đây là tab đã đăng nhập nên có link Dashboard).
- **Gợi ý cho game của bạn:** mã phòng ngắn 7 số, 1 ô, vào là bấm Enter; hỗ trợ link mời để bỏ hẳn bước này trên MXH.

#### 16. Nhập nickname (Sync)
![](report_assets/blooket_16_sync_enter_nickname.png)
- **Mục tiêu UX:** đặt tên nhanh không cần tài khoản.
- **Chi tiết đáng học:** tiêu đề chữ khối trắng khổng lồ, ô nhập + mũi tên; nút toàn màn hình ở góc trái trên; bàn phím mobile sẽ che nửa dưới.
- **Gợi ý cho game của bạn:** tên là bước bắt buộc duy nhất; gợi ý tên ngẫu nhiên để giảm ma sát.

#### 17. Phòng chờ — học sinh (Sync)
![](report_assets/blooket_17_sync_student_lobby.png)
- **Mục tiêu UX:** xác nhận đã vào phòng, cho chơi trước một chút trong lúc chờ.
- **Chi tiết đáng học:** blook (nhân vật) được gán ngẫu nhiên, thẻ lớn có tên + độ hiếm; nút "Change Blook"; dòng "Waiting for Host" với icon tay cầm; tên người chơi ở thanh trên.
- **Gợi ý cho game của bạn:** gán avatar ngẫu nhiên có độ hiếm ngay lúc join tạo cảm giác sở hữu; luôn nói rõ ai đang giữ nhịp ("chờ host").

#### 17b. Phòng chờ — host, desktop (Sync)
![](report_assets/blooket_17b_sync_host_lobby_desktop.png)
- **Mục tiêu UX:** host nhìn thấy mã phòng, số người, bắt đầu.
- **Chi tiết đáng học:** (ảnh desktop, không phải 780x1688) mã Game ID lớn + "Copy Join Link", số người chơi, tên người chơi hiện thành chip, nút Start.
- **Gợi ý cho game của bạn:** link tham gia 1 chạm là cách tự nhiên cho MXH.

#### 18. Câu hỏi (Sync)
![](report_assets/blooket_18_sync_question.png)
- **Mục tiêu UX:** như async nhưng nằm trong khung chung của host.
- **Chi tiết đáng học:** cùng bố cục 4 nút màu; thanh trên có vàng hiện có + nút bảng xếp hạng; không có đếm ngược theo câu (Gold Quest là tự nhịp trong một đồng hồ chung của host, đặt 7 phút).
- **Gợi ý cho game của bạn:** "sync" ở Blooket thực chất là cùng một đồng hồ chung, không phải cùng một câu cùng lúc.

#### 19. Phản hồi đúng (Sync)
![](report_assets/blooket_19_sync_correct.png)
- **Mục tiêu UX:** thưởng ngay và dẫn sang bước chọn rương.
- **Chi tiết đáng học:** giống async: HUD xanh, pháo giấy, các đáp án khác xám.
- **Gợi ý cho game của bạn:** cùng ngôn ngữ phản hồi giữa hai mode giúp học một lần.

#### 20. Chọn rương (Sync)
![](report_assets/blooket_20_sync_chest_choice.png)
- **Mục tiêu UX:** thêm quyết định may rủi sau mỗi câu đúng.
- **Chi tiết đáng học:** biển đỏ viền vàng "Choose a Chest!", ba rương xếp tam giác, lấp lánh; nền xám có hoa văn; đồng hồ chung hiện tab dưới thanh tím.
- **Gợi ý cho game của bạn:** lựa chọn "mù" 1 chạm là cách rẻ nhất để thêm cảm giác chủ động.

#### 21. Kết quả chọn rương (Sync)
![](report_assets/blooket_21_sync_chest_reward.png)
- **Mục tiêu UX:** mở cả 3 rương để cho thấy "nếu chọn khác thì được bao nhiêu".
- **Chi tiết đáng học:** rương đã chọn sáng, các rương còn lại mờ; thông báo "Click Anywhere to Go Next".
- **Gợi ý cho game của bạn:** hiện phần thưởng bị bỏ lỡ tạo lý do chơi lại ("lần sau chọn rương kia").

#### 22. Phản hồi sai (Sync)
![](report_assets/blooket_22_sync_incorrect.png)
- **Mục tiêu UX:** báo sai, không có rương, vòng lặp tiếp.
- **Chi tiết đáng học:** HUD đỏ, đáp án sai đỏ + ✕, đáp án đúng xanh nhạt + ✓; không phạt trừ vàng (câu sai chỉ bỏ lỡ rương).
- **Gợi ý cho game của bạn:** phạt bằng "bỏ lỡ cơ hội" thay vì trừ điểm giảm cảm giác thất bại.

#### 23. Bảng xếp hạng mini (Sync)
![](report_assets/blooket_23_sync_leaderboard_panel.png)
- **Mục tiêu UX:** xem thứ hạng bất cứ lúc nào mà không rời màn.
- **Chi tiết đáng học:** nút icon bục ở thanh trên mở thanh trượt "LEADERBOARD" đè lên nội dung, hiện avatar + tên + vàng. Chỉ có 1 người chơi nên chỉ 1 hàng (không đánh giá được quy mô nhiều người).
- **Gợi ý cho game của bạn:** bảng xếp hạng dạng overlay nhẹ gọi bằng 1 icon, không phải màn riêng.

#### 24. Sự kiện đặc biệt từ rương (Sync)
![](report_assets/blooket_24_sync_chest_outcome.png)
- **Mục tiêu UX:** bất ngờ — một số rương là hiệu ứng (nhân ba vàng, cướp vàng...).
- **Chi tiết đáng học:** thay vì số vàng, rương hiện nhân vật + tên hiệu ứng ("Triple Gold!"); chỉ gặp "Triple Gold" trong lần chơi này, chưa thấy đòn cướp vì không có người chơi khác.
- **Gợi ý cho game của bạn:** phần thưởng "nhân vật" khác loại giúp mỗi rương có cá tính; tương tác giữa người chơi (cướp) chỉ có ý nghĩa khi có đối thủ thật.

#### 25. Màn host giữa trận (Sync, desktop)
![](report_assets/blooket_25_sync_host_midgame_desktop.png)
- **Mục tiêu UX:** host theo dõi trận để chiếu lên máy chiếu.
- **Chi tiết đáng học:** (ảnh desktop 1524x1664) đồng hồ lớn, Game ID, nút +1 phút, cờ kết thúc; cột trái bảng xếp hạng; khối giữa "Waiting to Party..." (khung sự kiện); vàng/rồng dưới.
- **Gợi ý cho game của bạn:** màn host là "sân khấu" cho cả nhóm; chỉ giữ vài số lớn dễ đọc từ xa.

#### 26. Chung cuộc — host (Sync, desktop)
![](report_assets/blooket_26_sync_host_final_desktop.png)
- **Mục tiêu UX:** khoảnh khắc vinh danh người thắng.
- **Chi tiết đáng học:** (ảnh desktop) "Final Standings", bục xanh với avatar trên đầu, biển tên đỏ, số vàng, hạng 1; đống vàng lấp lánh dưới đáy; link "View Report".
- **Gợi ý cho game của bạn:** podium đơn giản, 1 hình lớn là đủ; nối thẳng sang báo cáo.

#### 27. Bảng thưởng — học sinh (Sync)
![](report_assets/blooket_27_sync_student_rewards_modal.png)
- **Mục tiêu UX:** sau trận hiện token/XP ngay như async.
- **Chi tiết đáng học:** modal xếp chồng trên màn kết quả, chỉ có "Question Bonus" (không có vòng quay vì đã nhận trong ngày).
- **Gợi ý cho game của bạn:** cùng pipeline thưởng cho cả sync/async giúp tiến trình nhất quán.

#### 28. Kết quả cá nhân sau trận live (Sync)
![](report_assets/blooket_28_sync_student_final_place.png)
- **Mục tiêu UX:** hạng + điểm + độ chính xác.
- **Chi tiết đáng học:** "1st Place" lớn, câu khích lệ, điểm, một hàng bảng xếp hạng cá nhân, độ chính xác 3/4 và 75% chữ khổng lồ xanh lá; nút Play Again.
- **Gợi ý cho game của bạn:** màn kết quả dễ chụp để đăng; có thể thêm "thách bạn bè" ở đây.

### Giới hạn
- **Đếm ngược vào game (sync) không chụp được:** chụp liên tiếp bắt đầu sau khi game đã chạy; Gold Quest vào thẳng câu hỏi, có vẻ không có màn 3-2-1 dài (ảnh 18 là khung đầu tiên bắt được).
- **Chỉ 1 người chơi** (tôi) nên bảng xếp hạng/cướp vàng/cạnh tranh không thể hiện đầy đủ; bảng chỉ có 1 hàng.
- **Homework/Assign HW:** có nút "Assign HW" trên trang set nhưng không dùng vì sẽ tạo bài giao cho học sinh thật; không chụp.
- **Chế độ Plus Only** (Claw Mania, Busy Bees, ...) bị khoá bởi gói miễn phí; không chụp.
- Màn host (17b, 18b, 25, 26) là ảnh desktop 1524x1664 vì UI host bị chặn ở màn nhỏ ("Hosting Not Available on Small Screens"); ảnh 18b là bản bổ sung.
- Banner cookie hiện ở trang chủ; tôi không bấm Accept/Reject.
- Học sinh join bằng tài khoản người dùng đã đăng nhập (tên hiển thị "Tester"); mỗi lượt chơi cộng token/XP và đã quay vòng quay hằng ngày (được +10 token).

### So sánh Sync vs Async ở Blooket
- **Nhịp:** cả hai đều chạy theo đồng hồ chung (async: người chơi tự đặt phút; sync: host đặt) và mỗi người tự đi theo nhịp riêng; "sync" của Blooket không đồng bộ từng câu như Kahoot.
- **Vòng lặp:** async là quăng–câu hỏi–nhận cá; sync (Gold Quest) là câu hỏi–chọn rương; cùng khung câu hỏi 4 màu và cùng ngôn ngữ đúng/sai.
- **Khác biệt chính:** sync có phòng chờ, mã Game ID, nickname, màn host chiếu và bảng xếp hạng; async không có phần xã hội, chỉ có kết quả cá nhân.
- **Thưởng ngoài trận:** cả hai đều trả token/XP/vòng quay sau trận — động lực dài hạn là sưu tầm (blook), không phụ thuộc người khác.
- **Bài học cho MXH:** áp lực xã hội của sync đến từ bảng xếp hạng và host, còn async dựa vào ngẫu nhiên có độ hiếm để giữ chân; có thể kết hợp bằng link mời + đồng hồ chung ngắn.

---

---

# Phần 4: Kahoot

- Chụp luồng **Sync** (host live) với test game 15 câu; host dùng máy tính, người chơi mobile 390x844. Mỗi màn có 3 gạch: mục tiêu UX, chi tiết đáng học, gợi ý cho game của bạn.

### 1. Trang chi tiết bộ câu hỏi

![Trang chi tiết bộ câu hỏi](report_assets/kahoot_01_detail_host_options.png)

- **Mục tiêu UX:** Cho người dùng chọn cách dùng bộ câu hỏi trước khi bắt đầu.
- **Chi tiết đáng học:** Một trang gộp nhiều cách chơi: host live, giao bài, học, flashcard, chơi một mình.
- **Gợi ý cho game của bạn:** Game của bạn: mỗi game nên có một trang chi tiết với nút 'Chơi ngay' (public) hoặc 'Tạo phòng'.

### 2. Chọn chế độ chơi khi host

![Chọn chế độ chơi khi host](report_assets/kahoot_02_host_mode_select.png)

- **Mục tiêu UX:** Cho host chọn biến thể luật chơi, không chỉ một kiểu duy nhất.
- **Chi tiết đáng học:** Chế độ Classic ghi rõ giới hạn tối đa 10 người ở gói free; các chế độ khác bị khoá hoặc gắn nhãn.
- **Gợi ý cho game của bạn:** Bản đầu chỉ cần một chế độ Classic; ghi rõ giới hạn 10 người ngay tại đây.

### 3. Sảnh host có mã PIN

![Sảnh host có mã PIN](report_assets/kahoot_03_host_lobby_pin.png)

- **Mục tiêu UX:** Đưa mã vào phòng lên to và rõ để người chơi nhập.
- **Chi tiết đáng học:** PIN rất lớn, kèm hướng dẫn vào kahoot.it; danh sách người chơi hiện dần.
- **Gợi ý cho game của bạn:** Game private dùng PIN 6 số hiển thị lớn tương tự.

### 4. Người chơi nhập nickname

![Người chơi nhập nickname](report_assets/kahoot_04_player_nickname.png)

- **Mục tiêu UX:** Cho người chơi vào nhanh, không cần tài khoản.
- **Chi tiết đáng học:** Chỉ hai bước: nhập PIN rồi nhập tên.
- **Gợi ý cho game của bạn:** Vì bạn có tài khoản, có thể tự điền tên đã đăng nhập để bớt một bước.

### 5. Sảnh phía người chơi

![Sảnh phía người chơi](report_assets/kahoot_05_player_lobby.png)

- **Mục tiêu UX:** Xác nhận đã vào phòng và chờ host.
- **Chi tiết đáng học:** Hiện avatar và tên mình, có nút phản ứng nhỏ cho đỡ chán.
- **Gợi ý cho game của bạn:** Màn chờ nên có tương tác nhẹ hoặc chat trong game.

### 6. Sảnh host khi có người vào

![Sảnh host khi có người vào](report_assets/kahoot_06_host_lobby_with_player.png)

- **Mục tiêu UX:** Cho host thấy ai đã vào.
- **Chi tiết đáng học:** Tên người chơi xuất hiện ngay lập tức, nút Start sáng lên.
- **Gợi ý cho game của bạn:** Hiển thị số người trên tối đa (ví dụ 3/10).

### 7. Màn 'Get ready' (người chơi)

![Màn 'Get ready' (người chơi)](report_assets/kahoot_07_player_get_ready.png)

- **Mục tiêu UX:** Chuẩn bị tâm lý trước câu hỏi.
- **Chi tiết đáng học:** Đếm ngược ngắn, nền đơn sắc.
- **Gợi ý cho game của bạn:** Đếm ngược 3 giây đồng bộ theo server.

### 8. Màn 'Get ready' (host)

![Màn 'Get ready' (host)](report_assets/kahoot_08_host_get_ready.png)

- **Mục tiêu UX:** Đồng bộ nhịp cho cả phòng.
- **Chi tiết đáng học:** Màn host to, đọc được từ xa.
- **Gợi ý cho game của bạn:** Nếu có màn chiếu chung thì cần bố cục riêng cho nó.

### 9. Slide thông tin (host)

![Slide thông tin (host)](report_assets/kahoot_09_host_info_slide.png)

- **Mục tiêu UX:** Chèn nội dung không cần trả lời giữa các câu.
- **Chi tiết đáng học:** Có loại slide chỉ để đọc.
- **Gợi ý cho game của bạn:** Có thể là tính năng nhóm B, chưa cần ngay.

### 10. Slide thông tin (người chơi)

![Slide thông tin (người chơi)](report_assets/kahoot_10_player_info_slide.png)

- **Mục tiêu UX:** Báo người chơi nhìn màn host.
- **Chi tiết đáng học:** Điện thoại chỉ hiện lời nhắc ngắn, không có đáp án.
- **Gợi ý cho game của bạn:** Quy ước: màn không cần trả lời phải nói rõ.

### 11. Câu dạng sắp xếp (host)

![Câu dạng sắp xếp (host)](report_assets/kahoot_11_host_question_puzzle_intro.png)

- **Mục tiêu UX:** Giới thiệu loại câu khác trắc nghiệm.
- **Chi tiết đáng học:** Nhãn loại câu hiện trước khi vào.
- **Gợi ý cho game của bạn:** Khớp với loại order của nhóm B.

### 12. Câu sắp xếp (người chơi)

![Câu sắp xếp (người chơi)](report_assets/kahoot_12_player_puzzle_question.png)

- **Mục tiêu UX:** Cho người chơi kéo thả các ô để xếp thứ tự.
- **Chi tiết đáng học:** Có nút Submit riêng, không tự gửi.
- **Gợi ý cho game của bạn:** Câu sắp xếp cần nút gửi rõ ràng.

### 13. Kết quả câu sắp xếp

![Kết quả câu sắp xếp](report_assets/kahoot_13_player_answer_result.png)

- **Mục tiêu UX:** Phản hồi đúng/sai tức thì.
- **Chi tiết đáng học:** Màu nền khác nhau cho đúng và sai.
- **Gợi ý cho game của bạn:** Dùng cả màu và chữ, đừng chỉ dựa vào màu.

### 14. Host: câu hỏi đang chạy

![Host: câu hỏi đang chạy](report_assets/kahoot_14_host_question_running.png)

- **Mục tiêu UX:** Hiện câu hỏi và thời gian cho cả phòng.
- **Chi tiết đáng học:** Đồng hồ và số người đã trả lời.
- **Gợi ý cho game của bạn:** Đếm số người đã trả lời để host thấy tiến độ.

### 15. Host: kết quả câu sắp xếp

![Host: kết quả câu sắp xếp](report_assets/kahoot_15_host_puzzle_results.png)

- **Mục tiêu UX:** Cho thấy đáp án đúng sau khi hết giờ.
- **Chi tiết đáng học:** Hiện thứ tự đúng.
- **Gợi ý cho game của bạn:** Hiện đáp án ngay sau khi hết giờ.

### 16. Host: câu trắc nghiệm

![Host: câu trắc nghiệm](report_assets/kahoot_16_host_question_quiz.png)

- **Mục tiêu UX:** Hiện câu và bốn đáp án.
- **Chi tiết đáng học:** Mỗi đáp án một màu và một hình.
- **Gợi ý cho game của bạn:** Hình + màu giúp người mù màu vẫn phân biệt được.

### 17. Người chơi: bàn đáp án

![Người chơi: bàn đáp án](report_assets/kahoot_17_player_answer_pad.png)

- **Mục tiêu UX:** Điện thoại chỉ là bàn phím bấm.
- **Chi tiết đáng học:** Bốn nút lớn màu/hình, không có chữ đáp án (chữ ở màn host).
- **Gợi ý cho game của bạn:** Bố cục này không hợp nếu không có màn chiếu chung; game của bạn nên hiện chữ đáp án trên điện thoại.

### 18. Người chơi: đã trả lời, chờ

![Người chơi: đã trả lời, chờ](report_assets/kahoot_18_player_answered_waiting.png)

- **Mục tiêu UX:** Xác nhận đã nhận đáp án.
- **Chi tiết đáng học:** Màn chờ đơn giản.
- **Gợi ý cho game của bạn:** Không cho đổi đáp án sau khi gửi.

### 19. Host: kết quả câu hỏi

![Host: kết quả câu hỏi](report_assets/kahoot_19_host_answer_results.png)

- **Mục tiêu UX:** Tổng kết phân bố đáp án.
- **Chi tiết đáng học:** Biểu đồ cột cho từng lựa chọn, dấu tick ở đáp án đúng.
- **Gợi ý cho game của bạn:** Biểu đồ phân bố rất đáng làm cho host.

### 20. Host: bảng điểm giữa câu

![Host: bảng điểm giữa câu](report_assets/kahoot_20_host_scoreboard.png)

- **Mục tiêu UX:** Tạo cạnh tranh sau mỗi câu.
- **Chi tiết đáng học:** Top người chơi kèm điểm.
- **Gợi ý cho game của bạn:** Có leaderboard sau mỗi câu như bạn đã chốt.

### 21. Người chơi sau bảng điểm

![Người chơi sau bảng điểm](report_assets/kahoot_21_player_after_scoreboard.png)

- **Mục tiêu UX:** Cho người chơi biết hạng của mình.
- **Chi tiết đáng học:** Hạng hiển thị trên điện thoại.
- **Gợi ý cho game của bạn:** Luôn cho người chơi thấy hạng của chính mình.

### 22. Host: câu có ảnh

![Host: câu có ảnh](report_assets/kahoot_22_host_question_image.png)

- **Mục tiêu UX:** Hỗ trợ câu hỏi bằng hình.
- **Chi tiết đáng học:** Ảnh lớn chiếm phần chính.
- **Gợi ý cho game của bạn:** Hỗ trợ ảnh trong câu hỏi (nhóm A).

### 23. Người chơi: hết giờ

![Người chơi: hết giờ](report_assets/kahoot_23_player_times_up.png)

- **Mục tiêu UX:** Báo rõ là hết giờ chứ không phải sai.
- **Chi tiết đáng học:** Nhãn 'Time's up' riêng.
- **Gợi ý cho game của bạn:** Tách trạng thái hết giờ khỏi trả lời sai.

### 24. Câu đúng/sai: hết giờ

![Câu đúng/sai: hết giờ](report_assets/kahoot_24_player_true_false_times_up.png)

- **Mục tiêu UX:** Cùng cơ chế cho câu đúng/sai.
- **Chi tiết đáng học:** Hai nút lớn.
- **Gợi ý cho game của bạn:** Đúng/sai chỉ cần hai nút to.

### 25. Bảng điểm khi chưa ai có điểm

![Bảng điểm khi chưa ai có điểm](report_assets/kahoot_25_host_scoreboard_zero.png)

- **Mục tiêu UX:** Trạng thái rỗng của bảng điểm.
- **Chi tiết đáng học:** Vẫn hiển thị tên với 0 điểm.
- **Gợi ý cho game của bạn:** Xử lý trường hợp 0 điểm gọn gàng.

### 26. Host: câu có đồng hồ

![Host: câu có đồng hồ](report_assets/kahoot_26_host_question_with_timer.png)

- **Mục tiêu UX:** Cho thấy thời gian còn lại.
- **Chi tiết đáng học:** Đồng hồ đếm lùi lớn.
- **Gợi ý cho game của bạn:** Thanh/đồng hồ đếm lùi đồng bộ theo server.

### 27. Người chơi: bàn đáp án (lần 2)

![Người chơi: bàn đáp án (lần 2)](report_assets/kahoot_27_player_answer_pad_quiz.png)

- **Mục tiêu UX:** Giống màn 17 cho câu trắc nghiệm.
- **Chi tiết đáng học:** Bố cục cố định, quen tay.
- **Gợi ý cho game của bạn:** Giữ bố cục đáp án ổn định giữa các câu.

### 28. Người chơi: trả lời đúng

![Người chơi: trả lời đúng](report_assets/kahoot_28_player_correct.png)

- **Mục tiêu UX:** Thưởng ngay khi đúng.
- **Chi tiết đáng học:** Hiện 'Correct', chuỗi đúng và +1568 điểm.
- **Gợi ý cho game của bạn:** Hiện điểm cộng và streak ngay lập tức.

### 29. Host: phân bố đáp án

![Host: phân bố đáp án](report_assets/kahoot_29_host_results_distribution.png)

- **Mục tiêu UX:** Giúp host thấy lớp hiểu thế nào.
- **Chi tiết đáng học:** Cột theo từng lựa chọn, ✓/✗.
- **Gợi ý cho game của bạn:** Dùng làm màn tổng kết câu hỏi.

### 30. Host: bảng điểm có điểm

![Host: bảng điểm có điểm](report_assets/kahoot_30_host_scoreboard_with_points.png)

- **Mục tiêu UX:** Cập nhật thứ hạng.
- **Chi tiết đáng học:** Điểm lớn, thứ hạng rõ.
- **Gợi ý cho game của bạn:** Hiện thay đổi hạng nếu có.

### 31. Người chơi: hạng sau khi đúng

![Người chơi: hạng sau khi đúng](report_assets/kahoot_31_player_rank_after_correct.png)

- **Mục tiêu UX:** Cho cảm giác tiến bộ.
- **Chi tiết đáng học:** Hạng và điểm trên điện thoại.
- **Gợi ý cho game của bạn:** Giữ ngắn gọn, không quá nhiều chữ.

### 32. Host: bục vinh danh

![Host: bục vinh danh](report_assets/kahoot_32_host_podium_end.png)

- **Mục tiêu UX:** Kết thúc ăn mừng.
- **Chi tiết đáng học:** Bục top 3.
- **Gợi ý cho game của bạn:** Màn cuối nên có podium.

### 33. Người chơi: kết quả cuối

![Người chơi: kết quả cuối](report_assets/kahoot_33_player_final.png)

- **Mục tiêu UX:** Cho người chơi hạng và điểm cuối.
- **Chi tiết đáng học:** Dòng 'First place!' và tổng điểm.
- **Gợi ý cho game của bạn:** Có nút chơi lại hoặc về trang chủ.

### 34. Host: tóm tắt phiên

![Host: tóm tắt phiên](report_assets/kahoot_34_host_session_summary.png)

- **Mục tiêu UX:** Cho host báo cáo sau trận.
- **Chi tiết đáng học:** Tỉ lệ đúng, danh sách câu khó, nút xem báo cáo đầy đủ.
- **Gợi ý cho game của bạn:** Khớp với báo cáo host/CSV ở nhóm A.

### So sánh nhanh 4 nền tảng (Sync)

| Mặt | Wayground | Gimkit | Blooket | Kahoot |
|---|---|---|---|---|
| Vào phòng | Mã/link | Mã | Mã + tên | PIN + nickname |
| Điện thoại hiện đáp án | Có chữ | Có chữ | Có chữ | Chỉ hình/màu (chữ ở màn host) |
| Giới hạn free | Không rõ | Không rõ | Không rõ | 10 người |
| Báo cáo cuối | Có | Có | Có | Podium + tóm tắt + câu khó |

---

# Giới hạn chung

- **Mỗi nền tảng có mục "Giới hạn" và "So sánh Sync vs Async" riêng** ở cuối phần của nó, đọc kèm.
- **Một người chơi:** mọi phiên đều chỉ có một học sinh, nên chưa thấy cảm giác phòng đông người, tranh hạng hay cướp điểm.
- **Màn đếm ngược:** hầu như không chụp được, vì chỉ hiện vài giây hoặc game vào thẳng câu hỏi.
- **Màn host:** giao diện máy tính, vỡ ở bề ngang 390. Ở Blooket mình phải mở tab host không giả lập mobile, nên một số ảnh host là desktop.
- **Wayground Sync:** thiếu leaderboard và kết quả cuối vì màn host không dùng được ở mobile.
- **Gimkit Async:** chỉ chụp được trạng thái trống của Assignments, vì tài khoản chưa thuộc lớp nào.
- **Tác động lên tài khoản của bạn (đã thực hiện khi chơi thử):**
  - Gimkit: tạo thêm một kit riêng tư tên "Quick Quiz" (3 câu) trong tài khoản.
  - Blooket: quay vòng quay hằng ngày một lần (+10 token) và có XP/token cộng sau các trận.
  - Wayground: tạo hai phiên chơi thử rồi kết thúc.
  - Kahoot: dùng tài khoản của bạn (đã đăng nhập sẵn) để host một game công khai của tác giả khác, chạy hết 15 câu.
- **Kahoot:** chỉ một người chơi; gói free giới hạn 10 người; chưa chụp luồng async/giao bài.
- **Bản quyền:** ảnh là chụp màn hình từ bốn dịch vụ để phân tích UX nội bộ; đừng đăng lại công khai.
