# Conduit (RealWorld API) — Go

API theo chuẩn [RealWorld](https://realworld-docs.netlify.app/) viết bằng Go, dùng để học
Echo v5 + GORM qua từng bài (Bài 1 → setup, Bài 2 → CRUD, Bài 3 → quan hệ dữ liệu & JSON lồng).

## Tech stack

| Thành phần | Dùng gì |
|---|---|
| Ngôn ngữ | Go 1.27 |
| Web framework | [Echo v5](https://echo.labstack.com/) |
| ORM | [GORM](https://gorm.io/) + driver PostgreSQL |
| Database | PostgreSQL |
| Slug | `gosimple/slug` |
| Config | `.env` qua `joho/godotenv` |

## Cấu trúc thư mục

```
cmd/
  api/      main.go   — entrypoint server (kết nối DB, AutoMigrate, start :8080)
  seed/     main.go   — seed dữ liệu mẫu (user, article, tag, comment)
internal/
  config/             — đọc cấu hình từ biến môi trường
  models/            — struct GORM: user, article, comment, tag
  repository/        — tầng truy cập DB
  handlers/          — tầng HTTP (xử lý request/response)
  router/            — đăng ký route dưới /api
```

## Yêu cầu

- Go 1.27+
- PostgreSQL đang chạy, có sẵn database + user khớp `DATABASE_URL`

## Cấu hình

Tạo file `.env` ở gốc dự án:

```env
DATABASE_URL="postgres://conduit:secret@localhost:5432/conduit?sslmode=disable"
```

> Biến môi trường thật (export ngoài shell) sẽ thắng giá trị trong `.env`.

## Chạy dự án

```bash
# Chạy API server (tự AutoMigrate khi khởi động) — lắng nghe :8080
go run ./cmd/api

# Seed dữ liệu mẫu
go run ./cmd/seed

# Build & kiểm tra biên dịch toàn bộ
go build ./...
```

## Database

Thông tin kết nối mặc định: `postgres://conduit:secret@localhost:5432/conduit`

### Reset DB ("DB mới") — xóa sạch rồi dựng lại

Dùng khi muốn migrate trên một database trống (ví dụ sau khi đổi model/quan hệ).
**Lệnh này xóa toàn bộ dữ liệu**, sau đó `go run ./cmd/api` sẽ AutoMigrate dựng lại các bảng.

```bash
# 1. Xóa sạch schema (mọi bảng + dữ liệu)
PGPASSWORD=secret psql -h localhost -U conduit -d conduit \
  -c 'DROP SCHEMA public CASCADE; CREATE SCHEMA public;'

# 2. Dựng lại bảng bằng AutoMigrate (Ctrl+C sau khi server khởi động xong)
go run ./cmd/api

# 3. Seed lại dữ liệu
go run ./cmd/seed
```

### Lệnh psql hữu ích

```bash
# Mở psql
PGPASSWORD=secret psql -h localhost -U conduit -d conduit

# Liệt kê bảng
PGPASSWORD=secret psql -h localhost -U conduit -d conduit -c '\dt'

# Xem cấu trúc 1 bảng (cột, index, khóa ngoại)
PGPASSWORD=secret psql -h localhost -U conduit -d conduit -c '\d articles'
PGPASSWORD=secret psql -h localhost -U conduit -d conduit -c '\d article_tags'

# Đếm số liên kết trong bảng trung gian
PGPASSWORD=secret psql -h localhost -U conduit -d conduit -c 'SELECT count(*) FROM article_tags;'
```

## Quan hệ dữ liệu (GORM)

| Quan hệ | Khai báo | Nối bằng |
|---|---|---|
| Article **Belongs To** User | `Author User` | `articles.author_id → users.id` |
| Article **Has Many** Comment | `Comments []Comment` | `comments.article_id` |
| Article **Many To Many** Tag | `Tags []Tag` + `many2many:article_tags` | bảng `article_tags(article_id, tag_id)` |
| Comment **Belongs To** User | `Author User` | `comments.author_id → users.id` |

## Endpoints

| Method | Path | Mô tả |
|---|---|---|
| GET | `/api/ping` | Health check |
| GET | `/api/articles` | Danh sách bài viết |
| POST | `/api/articles` | Tạo bài viết |
| GET | `/api/articles/:slug` | Chi tiết bài viết |
| PUT | `/api/articles/:slug` | Cập nhật bài viết |
| DELETE | `/api/articles/:slug` | Xóa bài viết |
| GET | `/api/tags` | Danh sách tag |
| POST | `/api/users` | Đăng ký |
| POST | `/api/users/login` | Đăng nhập |

> Header `X-Debug-User: <username>` dùng tạm để giả lập user đăng nhập, cho đến khi có JWT (Bài 4).
