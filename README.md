# Concertic Order Service

REST API untuk checkout tiket konser Concertic menggunakan Go, Gin, PostgreSQL, Redis, RabbitMQ, dan JWT.

## Features

- Membuat order tiket dengan pembayaran QRIS
- Melihat daftar dan detail order milik pembeli
- Melihat seluruh order untuk admin
- Mengonfirmasi pembayaran order
- Mengembalikan stok order yang sudah dibayar
- Menerbitkan kode tiket setelah pembayaran dikonfirmasi
- Melihat dan memverifikasi tiket di pintu masuk
- Merilis stok order yang melewati batas waktu pembayaran
- Reservasi stok ke Event Service melalui RabbitMQ
- Validasi JWT access token dari Auth Service
- Pengecekan blacklist sesi melalui Redis Auth Service
- Role-based authorization untuk pembeli dan admin
- Request validation
- Health dan readiness probe
- Prometheus metrics
- OpenAPI documentation
- Docker support

## Tech Stack

- Go
- Gin
- PostgreSQL
- Redis
- RabbitMQ
- pgx
- Squirrel
- JWT
- Goose
- Zerolog
- Prometheus
- Docker

## Requirements

Pastikan tools dan dependensi berikut sudah tersedia:

- Go sesuai versi pada `go.mod` untuk menjalankan aplikasi secara lokal
- Docker dan Docker Compose
- GNU Make
- Redis yang digunakan oleh Concertic Auth Service
- Concertic Auth Service untuk memperoleh access token
- Concertic Event Service untuk data tiket dan stok

## Environment Configuration

Salin `.env.example` menjadi `.env`:

```powershell
Copy-Item .env.example .env
```

Konfigurasi utama:

```env
APP_NAME=concertic-order-service
APP_VERSION=1.0.0

GIN_MODE=debug
HTTP_PORT=8082

LOG_LEVEL=debug

PG_URL=postgres://concertic:concertic@localhost:5434/concertic_order?sslmode=disable
PG_POOL_MAX=5
PG_TIMEZONE=UTC

REDIS_AUTH_URL=redis://localhost:6379/0
REDIS_POOL_MAX=10

RABBITMQ_URL=amqp://concertic:concertic@localhost:5672/

EVENT_URL=http://localhost:8081

JWT_SECRET=replace-with-random-secret-at-least-32-characters

METRICS_ENABLED=true
SWAGGER_ENABLED=true

GOOSE_DRIVER=postgres
GOOSE_DBSTRING=postgres://concertic:concertic@localhost:5434/concertic_order?sslmode=disable
GOOSE_MIGRATION_DIR=./migrations
GOOSE_TABLE=goose_db_version
```

Gunakan `JWT_SECRET` acak dengan panjang minimal 32 karakter dan samakan nilainya dengan Concertic Auth Service agar token dapat diverifikasi. Jangan commit file `.env`.

`REDIS_AUTH_URL` harus mengarah ke instance dan database Redis yang sama dengan Auth Service agar pengecekan blacklist sesi konsisten. Order Service tidak menerbitkan access token atau menyediakan endpoint login.

`EVENT_URL` harus mengarah ke Concertic Event Service. Order Service membaca jumlah peserta per tiket dari sana sebelum menyimpan checkout.

## Running with Docker

Pastikan Redis Auth Service sudah berjalan dan dapat diakses melalui port `6379` pada host. Event Service harus dapat diakses melalui port `8081` pada host.

Jalankan stack Order Service:

```powershell
make compose-up
```

Perintah ini membangun aplikasi, menjalankan PostgreSQL dan RabbitMQ, menerapkan migrasi, lalu menjalankan Order Service. Redis dan Event Service tidak disediakan dalam Docker Compose proyek ini.

Pada konfigurasi Docker Compose saat ini, aplikasi menggunakan:

- PostgreSQL melalui `db:5432` di jaringan Docker.
- RabbitMQ melalui `rabbitmq:5672` di jaringan Docker.
- Redis Auth Service melalui `host.docker.internal:6379/0`.
- Event Service melalui `host.docker.internal:8081`.

Nilai `PG_URL`, `REDIS_AUTH_URL`, `RABBITMQ_URL`, dan `EVENT_URL` untuk container ditetapkan di `docker-compose.yml` dan menimpa nilai pada `.env`. Jika lokasi Redis atau Event Service berbeda, sesuaikan konfigurasi tersebut. Pastikan hostname `host.docker.internal` dapat diakses dari container; pada Docker Engine Linux, konfigurasi host gateway tambahan mungkin diperlukan.

Lihat status container:

```powershell
make compose-ps
```

Lihat log:

```powershell
make compose-logs
```

Hentikan stack Order Service:

```powershell
make compose-down
```

Aplikasi tersedia di [http://localhost:8082](http://localhost:8082). Antarmuka manajemen RabbitMQ tersedia di [http://localhost:15672](http://localhost:15672).

## Running Locally

Pastikan Redis Auth Service sudah berjalan dan `REDIS_AUTH_URL` pada `.env` mengarah ke Redis tersebut. Event Service harus berjalan di `EVENT_URL`.

Jalankan PostgreSQL dan RabbitMQ:

```powershell
make compose-up-deps
```

Jalankan migration:

```powershell
make migrate-up
```

Jalankan aplikasi:

```powershell
make run
```

Perintah `make run` juga merapikan dan memverifikasi dependencies serta menghasilkan ulang dokumentasi OpenAPI sebelum menjalankan aplikasi.

## Development Commands

Lihat daftar perintah:

```powershell
make help
```

Format source code:

```powershell
make format
```

Rapikan dan verifikasi dependencies:

```powershell
make deps
```

Build aplikasi:

```powershell
make build
```

Generate OpenAPI:

```powershell
make openapi
```

Lihat status migration:

```powershell
make migrate-status
```

## API Endpoints

Endpoint pembeli:

```text
POST /v1/orders
GET  /v1/orders
GET  /v1/orders/:orderID
```

Endpoint admin:

```text
GET  /v1/admin/orders
POST /v1/admin/orders/:orderID/payments/confirm
POST /v1/admin/orders/:orderID/refund
GET  /v1/admin/tickets/:code
POST /v1/admin/tickets/:code/verify
```

Semua endpoint di atas memerlukan access token dari Auth Service, dikirim melalui header berikut:

```http
Authorization: Bearer <access_token>
```

Endpoint order pembeli memerlukan role `user`. Endpoint admin memerlukan role `admin`. Pembeli hanya dapat melihat order miliknya.

Metode pembayaran yang didukung hanya `qris`. Setiap jenis tiket dalam satu order berjumlah 1 sampai 10 dan tidak boleh berulang. Jumlah peserta harus sama dengan `quantity` dikali `bundle_amount` tiket di Event Service. Harga, nama tiket, dan tanggal berlaku diisi setelah stok berhasil direservasi. Harga adalah bilangan bulat rupiah tanpa angka pecahan.

Status order adalah `processing`, `pending`, `confirming`, `paid`, `cancelled`, `expired`, `refunding`, dan `refunded`. Order baru berstatus `processing`. Setelah stok direservasi, status menjadi `pending` selama 5 menit dan kode pembayaran QRIS terisi. Konfirmasi admin mengubah order menjadi `confirming`, lalu `paid` setelah stok dikonsumsi. Satu kode tiket sepanjang 12 karakter diterbitkan untuk setiap peserta. Refund hanya dapat dilakukan pada order `paid` yang belum memiliki tiket terpakai.

## Stock Messaging

Order Service dan Event Service berbagi exchange direct `concertic.stock`.

Order Service mengirim:

```text
stock.reserve
stock.release
stock.consume
stock.refund
```

Order Service menerima:

```text
stock.reserved
stock.rejected
stock.release.due
stock.released
stock.consumed
stock.refunded
```

`stock.reserve` meminta Event Service menahan stok. `stock.reserved` membuat order `pending`. `stock.rejected` membuat order `cancelled` dan menyimpan alasannya di `failure_reason`.

Saat order menjadi `pending`, Order Service mengirim pesan ke `stock.release.delay`. RabbitMQ menahan pesan itu selama 5 menit, lalu memindahkannya ke `stock.release.due`. Jika order masih `pending`, Order Service mengirim `stock.release`. Balasan `stock.released` mengubah order menjadi `expired`.

`stock.consume` menandai stok sebagai terpakai. Balasan `stock.consumed` mengubah order menjadi `paid`. `stock.refund` mengembalikan stok yang sudah terpakai. Balasan `stock.refunded` mengubah order menjadi `refunded`.

## Health Check

```text
GET /healthz
GET /readyz
```

`/healthz` memeriksa status aplikasi, sedangkan `/readyz` memeriksa koneksi PostgreSQL, Redis Auth Service, dan RabbitMQ. Ketiganya harus tersedia agar readiness berhasil.

## Metrics

Jika `METRICS_ENABLED=true`, endpoint Prometheus tersedia di:

```text
GET /metrics
```

## OpenAPI Documentation

Jika `SWAGGER_ENABLED=true`, spesifikasi OpenAPI tersedia di:

- [OpenAPI JSON](http://localhost:8082/openapi.json)
- [OpenAPI YAML](http://localhost:8082/openapi.yaml)

Endpoint tersebut menyajikan file spesifikasi, bukan halaman Swagger UI. File hasil generate disimpan di `docs/swagger.json` dan `docs/swagger.yaml`.
