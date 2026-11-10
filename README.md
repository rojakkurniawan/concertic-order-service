# Concertic Order Service

REST API untuk checkout tiket konser Concertic menggunakan Go, Gin, PostgreSQL, Redis, RabbitMQ, dan JWT.

## Features

- Membuat pesanan, melihat daftar, dan melihat detail pesanan milik pembeli
- Konfirmasi pembayaran, penerbitan tiket, dan verifikasi tiket oleh admin
- Reservasi, pelepasan, dan konsumsi stok lewat RabbitMQ
- Email notifikasi pesanan lewat RabbitMQ
- Validasi JWT Auth Service dan blacklist sesi lewat Redis Auth Service
- Health probe, Prometheus metrics, dan dokumentasi OpenAPI

## Tech Stack

Go, Gin, PostgreSQL, Redis, RabbitMQ, pgx, Squirrel, JWT, Goose, Zerolog, Prometheus, Docker.

## Requirements

- Go
- Docker dan Docker Compose
- GNU Make

## Environment Configuration

```powershell
Copy-Item .env.example .env
```

Isi environment mengikuti `.env.example`.
Ganti `JWT_SECRET` dengan string acak minimal 32 karakter.

## Running with Docker

```powershell
make compose-up
make compose-ps
make compose-logs
make compose-down
```

Aplikasi tersedia di [http://localhost:8082](http://localhost:8082).

## Running Locally

```powershell
make compose-up-deps
make migrate-up
make run
```

## Development Commands

```powershell
make format
make deps
make build
make openapi
```

## API Endpoints

Role `user`:

| Method | Path | Keterangan |
| --- | --- | --- |
| POST | `/v1/orders` | Membuat pesanan tiket |
| GET | `/v1/orders/user` | Daftar pesanan milik pembeli |
| GET | `/v1/orders/:orderID` | Detail satu pesanan milik pembeli |

Role `admin`:

| Method | Path | Keterangan |
| --- | --- | --- |
| GET | `/v1/orders/admin/orders` | Daftar seluruh pesanan |
| GET | `/v1/orders/admin/orders/:orderID` | Detail satu pesanan |
| POST | `/v1/orders/admin/orders/:orderID/payments/confirm` | Mengonfirmasi pembayaran dan menerbitkan tiket |
| GET | `/v1/orders/admin/sales` | Analitik penjualan seluruh event. `from` inklusif, `to` eksklusif. Tanpa keduanya berarti seluruh riwayat |
| GET | `/v1/orders/admin/events/:eventID/sales` | Analitik satu event |
| GET | `/v1/orders/admin/events/:eventID/tickets/:ticketID/sales` | Analitik satu jenis tiket |

Role `organizer`:

| Method | Path | Keterangan |
| --- | --- | --- |
| GET | `/v1/orders/organizer/sales` | Analitik event milik organizer |
| GET | `/v1/orders/organizer/events/:eventID/sales` | Analitik satu event milik organizer |
| GET | `/v1/orders/organizer/events/:eventID/tickets/:ticketID/sales` | Analitik satu jenis tiket milik organizer |
| GET | `/v1/orders/organizer/tickets/:ticketCode` | Detail tiket peserta pada event milik organizer |
| POST | `/v1/orders/organizer/tickets/:ticketCode/check-in` | Menandai tiket peserta sebagai sudah dipakai |

## RabbitMQ

Exchange direct: `concertic.stock`.

| Perintah | Balasan | Keterangan |
| --- | --- | --- |
| `stock.reserve` | `stock.reserved`, atau `stock.rejected` | Meminta Event Service menahan stok |
| `stock.release.delay` | `stock.release.due` | Menahan pelepasan stok sampai batas pembayaran habis |
| `stock.release` | `stock.released` | Meminta stok yang ditahan dikembalikan |
| `stock.consume` | `stock.consumed` | Meminta stok dikurangi setelah pembayaran |

Exchange direct: `concertic.notification`.

| Perintah | Keterangan |
| --- | --- |
| `order.pending` | Meminta email petunjuk pembayaran |
| `order.expired` | Meminta email pesanan kedaluwarsa |
| `order.paid` | Meminta email bukti pembayaran dan tiket |

## Health Check

| Method | Path | Keterangan |
| --- | --- | --- |
| GET | `/healthz` | Proses aplikasi hidup |
| GET | `/readyz` | PostgreSQL, Redis, dan RabbitMQ dapat dihubungi |
| GET | `/metrics` | Metrik Prometheus, jika `METRICS_ENABLED=true` |
| GET | `/openapi.json` | Spesifikasi OpenAPI, jika `SWAGGER_ENABLED=true` |
