# 010 — Tách source realtime và game

- **Ngày:** 2026-12-30
- **Trạng thái:** Đã chốt

## Bối cảnh

Realtime phải dùng chung được cho nhiều app. Quiz Battle chỉ là app đầu tiên gọi vào nó. Trước đây gateway và code game nằm cạnh nhau trong `backend/internal/`, chỉ có linter ngăn import lẫn nhau.

## Quyết định

- `backend/realtime/`: gateway, không chứa luật chơi.
- `backend/game/`: Quiz Battle, gồm cả migration.
- `backend/api/`: hợp đồng chung. Code sinh từ proto nằm ở `backend/api/gen/`, vì cả hai bên đều cần.
- Mỗi bên có `internal/` riêng, nên import chéo thì Go không build.
- Vẫn một `go.mod` và một image chứa cả hai chương trình.

## Không chọn

- **Mỗi bên một `go.mod`:** ranh giới đã được Go giữ, tách thêm chỉ phải quản lý thư viện ở nhiều nơi. Làm khi realtime chuyển sang repo riêng.
- **Để `gen` trong `internal/` của một bên:** bên kia không import được.

## Hệ quả

- App mới là một thư mục cạnh `game/`, hoặc một repo khác gọi gateway qua gRPC.
- Code dùng chung giữa hai bên chỉ có `api/gen`. Phần config và log mỗi bên tự viết.
