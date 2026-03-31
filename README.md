# Post Comment System

Sistem ini adalah aplikasi berbasis **microservices** yang terdiri dari tiga service utama (Auth, Post, Comment) yang berkomunikasi satu sama lain melalui **RabbitMQ** sebagai message broker dan **gRPC** untuk komunikasi sinkron. Semua request dari client masuk melalui **Kong API Gateway** sebagai pintu utama. Auth Service berperan sebagai publisher yang menyebarkan event perubahan nama user ke Post dan Comment Service melalui fanout exchange. Post Service mengekspos gRPC server yang digunakan Comment Service untuk memvalidasi keberadaan sebuah postingan sebelum komentar dibuat.

## Services

### Auth Service
Menangani registrasi, login, dan manajemen user.

- JWT untuk autentikasi
- Redis untuk cache data user (`user:{id}`, TTL 5 menit)
- Saat nama user diupdate → publish event `user.name.updated` ke RabbitMQ
- Publisher menggunakan fanout exchange `user_events`

**Env:**
```env
RABBITMQ_HOST=rabbitmq
RABBITMQ_PORT=5672
RABBITMQ_USER=guest
RABBITMQ_PASS=guest
```

---

### Post Service
Menangani pembuatan dan pengambilan postingan.

- MinIO sebagai blob storage untuk file/gambar
- gRPC server untuk melayani request validasi post dari Comment Service
- Consumer RabbitMQ: update `user_name` di tabel posts saat ada event perubahan nama

**Queue yang di-consume:** `post.user.updated`

**Env:**
```env
RABBITMQ_HOST=rabbitmq
RABBITMQ_PORT=5672
RABBITMQ_USER=guest
RABBITMQ_PASS=guest
```

---

### Comment Service
Menangani pembuatan dan pengambilan komentar.

- Sebelum membuat komentar, hit gRPC ke Post Service untuk validasi post ID
- Consumer RabbitMQ: update `name` di tabel comments saat ada event perubahan nama

**Queue yang di-consume:** `comment.user.updated`

**Env:**
```env
RABBITMQ_HOST=rabbitmq
RABBITMQ_PORT=5672
RABBITMQ_USER=guest
RABBITMQ_PASS=guest
```

---

## Infrastructure

| Komponen         | Image                        | Keterangan                        |
|------------------|------------------------------|-----------------------------------|
| Kong             | kong:3.6                     | API Gateway, port 8000 & 8001     |
| postgres-auth    | postgres:16                  | Database Auth Service             |
| postgres-post    | postgres:16                  | Database Post Service             |
| postgres-comment | postgres:16                  | Database Comment Service          |
| Redis            | redis:7                      | Cache untuk Auth Service          |
| MinIO            | quay.io/minio/minio:latest   | Blob storage, port 9000 & 9001    |
| RabbitMQ         | rabbitmq:3-management        | Message broker (tidak di-expose)  |

---

## Message Broker - RabbitMQ

Menggunakan **fanout exchange** bernama `user_events`.

Cara kerja:
1. Auth publish 1 message ke exchange saat nama user berubah
2. Exchange otomatis copy message ke semua queue yang terdaftar
3. Post dan Comment Service masing-masing consume dari queue mereka sendiri
4. Setelah berhasil diproses → `Ack`, gagal → `Nack` (pesan dikembalikan ke queue)


## gRPC

Post Service mengekspos gRPC server yang digunakan Comment Service untuk memvalidasi apakah sebuah post ID valid sebelum komentar dibuat.

```
Comment Service ──gRPC──▶ Post Service
                           └── CheckPostExists(post_id) → bool
```

Proto file tersimpan di masing-masing service di folder `genproto/` dan `protobuf/`.

---

## Menjalankan Project

```bash
# Clone project
git clone <repo-url>
cd post-comment

# Pastikan semua .env sudah terisi di masing-masing folder service

# Jalankan semua service
docker compose up -d --build

# Cek status
docker compose ps
```

**Urutan startup otomatis (depends_on):**
1. PostgreSQL, Redis, RabbitMQ (health check)
2. Auth, Post Service
3. Comment Service (tunggu Post Service started)
