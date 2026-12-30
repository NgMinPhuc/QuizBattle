# Vận hành

Môi trường dev và test đã dùng được. Bản prod mới có hạ tầng, chưa có service của dự án. Bộ theo dõi đã chạy được; cảnh báo qua email và backup là thiết kế đã chốt, chưa làm. Các service và cách chúng nối nhau ở [Kiến trúc](architecture.md).

## Ba môi trường

Code chỉ có một bản. Môi trường chỉ khác ở file Compose và file biến, do lệnh chọn:

- **Dev:** `make up` bật từng service cách nhau 1 phút cho máy đỡ nặng (`make up GAP=0` để bật nhanh), dùng `deploy/docker-compose.dev.yml` với `.env`. File này ghép năm nhóm trong `deploy/dev/`: `redis`, `realtime`, `database`, `ui`, `observability`. Dữ liệu được giữ lại.
- **Test:** `make test-up`, dùng cùng file Compose nhưng với `deploy/test.env`. Cổng riêng, khoá giả, chạy cùng lúc với dev được. `make test-down` xoá luôn dữ liệu.
- **Prod:** `docker compose up -d`, dùng `compose.yaml` với `.env`. Dữ liệu tách khỏi dev. Chỉ bản này có hai Centrifugo và Traefik; bốn Redis và ba Sentinel thì cả ba môi trường đều có.

Prod chạy cùng máy với dev thì đặt ở một bản clone riêng, để có `.env` với khoá riêng.

## Migration

- **Dev:** `make migrate`. **Test:** `make test-migrate`. Chạy lại nhiều lần được, chỉ áp dụng file mới.
- Công cụ là golang-migrate, chạy bằng Docker image nên không phải cài.
- Một file lỗi giữa chừng thì database bị đánh dấu `dirty` và các lần sau đều dừng. Sửa file, kiểm tra database đang ở bước nào, rồi đặt lại số phiên bản bằng `migrate force`.
- File đã chạy ở nơi khác thì không sửa nữa, thêm file mới.

## Xem dữ liệu bằng giao diện

`make ui` bật Adminer (cổng 5050) và RedisInsight (cổng 5540). RedisInsight tự thêm kết nối tới Redis sau khi bấm đồng ý điều khoản ở lần mở đầu; Adminer thì đăng nhập bằng tài khoản PostgreSQL trong `.env`. `make down` tắt luôn cả hai. `make stop-ui` chỉ tạm tắt, `make start-ui` bật lại; nhóm `up` và `obs` cũng có lệnh tương tự, còn `make stop` và `make start` áp dụng cho tất cả. `make clean` xoá thêm image để lấy lại ổ đĩa, vẫn giữ dữ liệu.

- Chỉ có ở dev, không có trong `compose.yaml` của prod.
- Cổng chỉ mở trên `127.0.0.1`. Tài khoản này là chủ database, sửa xoá được mọi thứ.
- Không sửa cấu trúc bảng ở đây; đổi bảng thì viết migration.

## Theo dõi ở dev

`make obs` bật cả bộ, xem mọi thứ ở Grafana (cổng 3000). Lý do chọn ở [ADR 004](../adr/004-BoTheoDoiChuan-ObservabilityStack.md).

- **Trên máy deploy:** `docker compose --profile obs up -d`, rồi mở `localhost:3000` ngay trên máy đó, đăng nhập `admin` bằng `GRAFANA_ADMIN_PASSWORD`. Grafana không đi qua Traefik nên người ngoài không vào được.
- **Số đo:** Prometheus lấy từ Centrifugo, PostgreSQL, Redis và chính bộ theo dõi. Gateway và `game-api` có `/metrics` thì thêm vào `deploy/observability/prometheus.yml`.
- **Log và trace:** gateway và `game-api` gửi OTLP tới `localhost:4317` (gRPC) hoặc `localhost:4318` (HTTP). OpenTelemetry Collector chuyển log vào Loki, trace vào Tempo. Hai nơi này trống tới khi có code.
- **Log của container** như Centrifugo hay PostgreSQL không vào Loki, xem bằng `make logs`.
- Bảng nằm trong `deploy/observability/dashboards/`. Sửa trên trang Grafana thì phải chép JSON về file mới giữ được.
- Số đo và log giữ 7 ngày.
- Không ghi mật khẩu, token, PIN hay nội dung chat vào log, trace hay nhãn của số đo.

## Giới hạn CPU và RAM

Mỗi container có trần CPU và RAM. Trần là mức tối đa, không giữ riêng cho ai.

- **Viết code trên MacBook** (4 nhân 8 luồng, 8 GB, Docker được cấp 2,9 GB): số nằm trong `deploy/dev/`, tổng trần RAM 2,6 GB cho 18 container. Lúc còn một Redis, cả bộ dùng khoảng 1 GB lúc rảnh; chưa đo lại với bốn Redis. Chỉ bật `make ui` và `make obs` khi cần xem.
- **Viết code trên ThinkPad**: số đề xuất nằm ở dòng `# Ubuntu:` cạnh từng service trong `deploy/dev/`, chép vào dòng `limits` rồi chạy `make up`. Đừng chạy bản dev và bản deploy cùng lúc trên máy này, vì tổng trần RAM có thể vượt 16 GB.
- **Deploy trên ThinkPad E14 Gen 7** (Intel Core 7 240H 10 nhân 16 luồng, 16 GB, swap 4 GB, SSD 512 GB, Ubuntu): số nằm trong `compose.yaml`. Chia như sau, là số ước lượng, chưa đo trên máy thật.

| Service | Luồng | RAM | Trong `compose.yaml` |
|---|---|---|---|
| PostgreSQL | 6 | 3 GB | có |
| Centrifugo, 2 bản | 3 mỗi bản | 768 MB mỗi bản | có |
| Redis chính của realtime, 2 bản | 2 mỗi bản | 512 MB mỗi bản | có |
| Redis phụ, chạy 2 tiến trình | 2 | 1 GB | có |
| Redis của game | 1 | 256 MB | có |
| Sentinel, 3 bản | 0,25 mỗi bản | 64 MB mỗi bản | có |
| Traefik | 1 | 256 MB | có |
| game-api | 4 | 1 GB | có, chưa bật |
| realtime-gateway | 2 | 512 MB | có, chưa bật |
| web | 0,5 | 128 MB | có, chưa bật |
| Prometheus | 0,75 | 1 GB | có, bật bằng profile `obs` |
| Loki | 0,5 | 768 MB | có, bật bằng profile `obs` |
| Tempo | 0,5 | 768 MB | có, bật bằng profile `obs` |
| Grafana | 0,5 | 512 MB | có, bật bằng profile `obs` |
| OpenTelemetry Collector | 0,5 | 512 MB | có, bật bằng profile `obs` |
| postgres_exporter | 0,25 | 64 MB | có, bật bằng profile `obs` |
| redis_exporter | 0,25 | 64 MB | có, bật bằng profile `obs` |
| **Tổng trần** | **30,5** | **12,4 GB** | |

- Tổng CPU vượt 16 luồng là cố ý, vì các service hiếm khi bận cùng lúc. Bộ theo dõi bị chặn ở 3,25 luồng để không giành CPU của trận đấu.
- Tổng RAM phải thấp hơn RAM thật. Còn khoảng 3,6 GB cho Ubuntu và `media-worker` (nhóm A, khoảng 2 GB), nên khi bật `media-worker` thì tắt profile `obs` hoặc giảm bớt trần.
- Khi thử tải trên ThinkPad, đặt lại trần RAM khoảng gấp đôi mức cao nhất đo được.
- `engine.redis.pub_sub_queue_max_size` của Centrifugo đang là 64 MB (mặc định). Khi thử tải, xem `centrifugo_broker_redis_pub_sub_dropped_messages` và `..._buffered_messages`, rồi mới quyết định có đổi không.
- Chưa service nào cần GPU. Khi có `media-worker` (nhóm A) thì thêm nó vào bảng này; trên Ubuntu có thể đưa `/dev/dri` vào container để FFmpeg dùng GPU Intel.

## Kiểm tra hạ tầng

`make test-check` bật môi trường test rồi chạy hai phần cùng lúc, khoảng 20 giây. CI cũng chạy lệnh này.

- **Realtime** (`deploy/check-realtime.mjs`):
  - Mất mạng 10 giây thì nhận bù đủ tin, đúng thứ tự.
  - Khởi động lại Centrifugo hoặc Redis thì lịch sử còn nguyên.
  - Gửi trùng `idempotency_key` thì chỉ nhận một lần.
  - Token sai kênh, sai khoá, hết hạn đều bị từ chối. Người chơi không tự gửi được vào `quiz:`.
  - Không có gateway thì chat bị từ chối.
- **Database** (`deploy/check-migrations.sh`): migration chạy tới, lui, rồi tới lại trên một database tạm. Sau đó `deploy/check-constraints.sql` thử 32 trường hợp, như trả lời hai lần, trùng PIN, trùng nickname, và quyền của `quiz_app`.

Chạy riêng một ca realtime: `node deploy/check-realtime.mjs "Redis restarts"`. Cổng 18081 phải trống, vì ca chat dựng một gateway giả ở đó.

### Thử tắt từng service của bản deploy

`make failover-check` bật `compose.yaml` với tên, cổng và khoá riêng, rồi tắt từng thứ khi 12 người chơi giả ở hai phòng đang nối qua Traefik. Chạy khoảng 2 phút. Nên tắt bản dev trước (`make stop`) cho nhẹ máy. Kết quả ngày 29/12 trên MacBook:

- **Tắt một Centrifugo khi đang gửi:** cả 12 người nối sang bản kia, nhận đủ, đúng thứ tự, không trùng.
- **Tắt lần lượt cả hai Redis chính, không bật lại:** `redis-standby` lên thay từng con, tin tới lại sau 7,5 và 7,8 giây; phòng ở Redis kia chờ lâu nhất 0,3 giây. Lúc máy đang nặng từng đo 15,3 giây. Trong đó 5 giây là thời gian chờ để chắc Redis đã chết.
- **Bật lại hai Redis cũ:** cả hai thành Redis phụ.
- **Tắt Redis phụ lúc nó đang làm chính cho cả hai:** hai con kia lên thay, tin tới lại sau 10,6 giây.
- **Tắt Redis của game:** realtime vẫn gửi nhận bình thường, bật lại thì dữ liệu còn nguyên.
- **Tắt hết rồi bật lại:** hệ thống nhớ Redis nào là chính, dữ liệu còn nguyên.

Chạy xong container tự tắt. `make failover-down` xoá dữ liệu của lần thử.

Hai điều cần biết khi vận hành:

- `redis-standby` chép `redis-1` ở cổng 6379 và `redis-2` ở cổng 6380. Sau một lần đổi vai, nó có thể đang là Redis chính. Xem bằng `docker compose exec sentinel-1 redis-cli -p 26379 sentinel get-master-addr-by-name quizbattle`; nhóm của `redis-2` tên là `quizbattle-2`.
- Mỗi lần Redis khởi động lại hoặc đổi vai, lịch sử tin bị bỏ. Người đang mất mạng không được bù tin cũ mà lấy trạng thái hiện tại.

Thứ tự mở rộng khi thử tải cho thấy không đủ: thêm Centrifugo, thêm gateway, rồi thêm Redis chính cho realtime. Thêm Redis chính thì nhiều kênh chuyển sang Redis khác và mất lịch sử, nên chỉ làm khi không có trận nào đang chạy.

## Chạy khi viết code

Docker chỉ chạy một Centrifugo, bốn Redis, ba Sentinel và PostgreSQL, bật bằng `make up`; lần đầu chạy thêm `make migrate`. Backend và web chạy thẳng trên máy. Viết code được trên cả macOS và Ubuntu, dùng chung một file Compose. Có hai chỗ cần khớp:

- Centrifugo gọi gateway qua `http://host.docker.internal:8081/publish`. Trên Ubuntu, gateway phải nghe trên địa chỉ mà container tới được, không chỉ `127.0.0.1`.
- Địa chỉ của Vite phải có trong `allowed_origins` của Centrifugo.

Gateway và `game-api` chạy thẳng trên máy thì dùng `REDIS_URL`: gateway nối vào `redis-1` (cổng `REDIS_PORT`), `game-api` nối vào `redis-game` (cổng `GAME_REDIS_PORT`). Gateway không hỏi Sentinel ở đây, vì Sentinel trả về tên container mà máy không hiểu. Nếu `redis-1` bị tắt riêng quá 5 giây thì `redis-standby` lên làm chính, và gateway sẽ báo lỗi `READONLY` khi ghi. Đưa `redis-1` về làm chính:

```bash
docker compose --env-file .env -f deploy/docker-compose.dev.yml exec sentinel-1 redis-cli -p 26379 sentinel failover quizbattle
```

## Chạy trọn hệ thống

Mọi thứ nằm trong Docker trên một laptop chỉ để deploy, là ThinkPad E14 Gen 7 chạy Ubuntu. Từ thư mục gốc, sau khi đã có `.env`, chạy đúng một lệnh:

```
docker compose up -d
```

Vì vậy file Compose đầy đủ đặt ở thư mục gốc, tên `compose.yaml`, và không cần Makefile. Hiện lệnh này chỉ bật Traefik, hai Centrifugo, bốn Redis, ba Sentinel và PostgreSQL. Gateway, `game-api` và web chưa có code nên nằm trong profile `local-app`; có code rồi thì chạy `docker compose --profile local-app up -d --build`. Khi đủ service, Compose tự lo thứ tự:

1. PostgreSQL và bốn Redis chạy trước, rồi tới ba Sentinel, rồi tới hai Centrifugo và Traefik.
2. Một container chạy migration, một container tạo tài khoản `quiz_app_login` (`deploy/app-login.sql`), rồi cả hai tắt. Lỗi thì dừng ở đây.
3. `realtime-gateway`, `game-api`, rồi web.

Chỉ Traefik nhận yêu cầu từ ngoài. Trong Docker, địa chỉ khác lúc viết code nên phải đổi bằng biến môi trường: Centrifugo gọi gateway qua `http://gateway:8081/publish`, và `allowed_origins` là địa chỉ thật của web.

### Cho người ngoài truy cập

Hiện chưa mở ra internet: Traefik chỉ nhận yêu cầu từ chính máy đang chạy. Khi cần mời người ngoài mới chọn cách mở, và cách đó phải có HTTPS.

Địa chỉ web nằm trong `APP_URL`, dùng cho `allowed_origins`, link mời, link đặt lại mật khẩu và link xác nhận email. Đổi địa chỉ thì sửa `APP_URL` rồi khởi động lại Centrifugo và `game-api`; các link đã gửi trước đó không mở được nữa.

Laptop phải cắm điện, tắt chế độ ngủ và có mạng. Laptop tắt thì web cũng ngừng.

### Cập nhật bản mới

1. Chọn lúc không có trận live đang chạy. Backup trước.
2. Build bản mới, giữ lại bản đang chạy.
3. Chạy migration, rồi thay từng service. `game-api` nhận lệnh tắt thì ngừng nhận việc mới, ghi trạng thái trận rồi mới thoát.
4. Kiểm tra `/healthz` và chơi thử một trận. Lỗi thì quay lại bản cũ.

Trận đang chạy vẫn tiếp tục nếu `game-api` trở lại trong 5 phút. Để quay lại được bản cũ, migration chỉ thêm cột hoặc bảng; việc xoá để sang lần cập nhật sau.

## Backup

Khi hệ thống đang bật, cứ 6 giờ một container tự làm:

1. Xuất PostgreSQL bằng `pg_dump`.
2. Lưu vào thư mục `backups/` trên chính máy đó, giữ 7 bản gần nhất. Thư mục này không đưa vào git.

Cách này cứu được khi xoá nhầm hoặc migration làm hỏng dữ liệu, mất nhiều nhất khoảng 6 giờ. Hỏng ổ đĩa thì mất cả dữ liệu lẫn backup; đã chấp nhận vì đây là bản demo. Mỗi tháng thử khôi phục một lần. Không backup Redis. Khi làm nhóm A thì thêm ảnh và video.

File `.env` không nằm trong backup, nên cất riêng một bản an toàn.

## Cấu hình

Cách chia khoá cho từng service ở [Bảo mật](security.md#khoá-bí-mật). Web có `web/.env` riêng, chỉ chứa biến `VITE_*` vì chúng lộ ra trình duyệt.

Các biến backend sẽ cần thêm:

```
APP_URL
DATABASE_URL  REDIS_URL  JWT_SECRET   # hai biến đầu compose.yaml tự ghép
SMTP_HOST  SMTP_PORT  SMTP_USER  SMTP_PASSWORD  MAIL_FROM
REDIS_SENTINEL_ADDRS  REDIS_SENTINEL_MASTER  REDIS_PASSWORD   # chỉ gateway ở bản deploy, thay REDIS_URL
GATEWAY_GRPC_ADDR  GATEWAY_APPS_FILE  CENTRIFUGO_API_URLS   # danh sách, cách nhau dấu phẩy
MAX_PLAYERS_PER_ROOM=10  MAX_SPECTATORS_PER_ROOM=10  MIN_PLAYERS_DEFAULT=2  ASYNC_DEFAULT_OPEN_DAYS=7  MAX_PLAYERS_PER_ASYNC=100
PRESENCE_POLL_SEC=5
INTRO_SEC=3  REVEAL_SEC=5  BOARD_SEC=5  ANSWER_GRACE_MS=300
RECOVER_MAX_DOWN_SEC=300   # dùng chung cho game-api ngừng và realtime ngừng
PASSWORD_RESET_TTL_MIN=30  EMAIL_VERIFY_TTL_HOURS=24  ACCOUNT_RESTORE_DAYS=30
```

Nhóm A thêm:

```
S3_ENDPOINT  S3_PUBLIC_URL  S3_BUCKET_RAW  S3_BUCKET_MEDIA  S3_ACCESS_KEY  S3_SECRET_KEY
MAX_IMAGE_MB=2  MAX_VIDEO_MB=100  MAX_VIDEO_SEC=60
```

`media-worker` (nhóm A) chạy riêng và bị giới hạn CPU, RAM, để chuyển mã video không làm chậm trận đang chơi. Khi có nhiều người xem video thì đặt CDN trước kho file.

Email gửi qua SMTP của một tài khoản Gmail riêng cho dự án. Gmail giới hạn số thư mỗi ngày, có thể chỉ khoảng 100. Mỗi lượt đăng ký tốn một thư xác nhận; hết lượt thì vẫn đăng ký và chơi được, chỉ là thư chưa gửi.

## Theo dõi

Phần này là thiết kế cho bản deploy. Prometheus, Loki, Tempo và Grafana đã có trong `compose.yaml` (profile `obs`); Alertmanager, node-exporter và cảnh báo thì chưa.

Log ở dạng JSON, có `request_id` đi xuyên backend và gateway. Không ghi mật khẩu, token, email, PIN hay nội dung chat. Mỗi service giữ tối đa 5 file log, mỗi file 10 MB.

Mỗi service có `/healthz` và `/metrics`, chỉ mở trong mạng Docker. Prometheus, Alertmanager và node-exporter luôn chạy cùng hệ thống bằng Docker image, không cài lên máy. node-exporter đo ổ đĩa; trên Mac nó chỉ thấy ổ đĩa ảo của Docker Desktop, không thấy ổ của máy. Hệ thống gửi cảnh báo qua email khi:

- Một service chết quá 1 phút.
- Ổ đĩa đầy trên 80%.
- Hơn 8 giờ chưa có backup mới.
- Trên 5% yêu cầu bị lỗi trong 5 phút.

Laptop tắt hẳn thì cảnh báo cũng không gửi được. Grafana chỉ bật khi cần xem biểu đồ hoặc thử tải.
