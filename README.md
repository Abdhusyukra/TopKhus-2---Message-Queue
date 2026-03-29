# Message Queue


**Muhammad Abdhu Syukra** · NIM: 2311083021 

---

## Tentang Proyek

Sistem ini memisahkan tanggung jawab menjadi dua komponen utama:

- **Publisher (API Server)** — Menerima permintaan dari pengguna dan langsung merespons `Pending`, lalu mendelegasikan pemrosesan ke antrian pesan.
- **Consumer (Worker)** — Memproses transaksi di latar belakang secara independen, memastikan skalabilitas dan keandalan sistem.

**Teknologi Utama:** Go (concurrency model) · RabbitMQ (Direct Exchange / Pub-Sub)

---

## Arsitektur Sistem

```
┌─────────────────────────────────────────────────────────────┐
│                       ALUR DATA                             │
│                                                             │
│   Mobile App                                                │
│       │                                                     │
│       ▼  POST /topup                                        │
│   Publisher API (Gin :8080)                                 │
│       │                                                     │
│       ▼  publish: counter.topup                             │
│   RabbitMQ — counter_exchange                               │
│       │                                                     │
│       ├──▶ topup_queue ──▶ TopUpHandler                     │
│       ├──▶ notify_queue ──▶ NotifyHandler                   │
│       └──▶ report_queue ──▶ ReportHandler                   │
│                        (Consumer Worker)                    │
└─────────────────────────────────────────────────────────────┘
```

| Komponen | Peran |
|---|---|
| **Publisher** | Terima request → response `Pending` → publish ke exchange |
| **RabbitMQ** | Routing pesan ke queue yang sesuai |
| **Consumer** | Dispatch & proses transaksi per handler |

---

## Struktur Direktori

```
notification_consumer/
│
├── cmd/
│   └── consumer/
│       └── main.go              # Entry point worker daemon
│
├── consumer/
│   ├── dispatcher.go            # Router pesan ke handler
│   └── handlers/
│       └── topup.go             # Logika proses top-up
│
├── domain/
│   └── topup.go                 # Definisi entity & model
│
├── pkg/
│   └── rabbitmq/
│       └── rabbit.go            # Koneksi, setup, publish (auto-reconnect)
│
├── publisher/
│   ├── controller/
│   │   └── topup.go             # Gin HTTP handler
│   ├── service/
│   │   └── topup.go             # Business logic layer
│   └── main.go                  # API server (:8080)
│
├── docs/                        # Dokumentasi teknis
├── agent/                       # Aturan agen
├── workflows/                   # Panduan implementasi
├── go.mod
└── README.md
```

---

## Panduan Setup

### Prasyarat

Pastikan tersedia di sistem kamu:
- **Go** versi 1.22 atau lebih baru
- **Docker** (disarankan untuk menjalankan RabbitMQ)

---

### Langkah 1 — Jalankan RabbitMQ

**Menggunakan Docker (Disarankan):**

```bash
docker run -d \
  --name rabbitmq \
  -p 5672:5672 \
  -p 15672:15672 \
  rabbitmq:3-management
```

Akses management UI di: [http://localhost:15672](http://localhost:15672)  
Login default: `guest` / `guest`

**Manual di Windows:**
1. Unduh installer dari [rabbitmq.com](https://www.rabbitmq.com)
2. Aktifkan plugin management:
```bat
rabbitmq-plugins.bat enable rabbitmq_management
```

---

### Langkah 2 — Inisialisasi Proyek

```bash
go mod tidy
```

---

### Langkah 3 — Jalankan Sistem

Buka **dua terminal** secara bersamaan:

**Terminal 1 — Consumer Worker:**
```bash
go run cmd/consumer/main.go
```

**Terminal 2 — Publisher API:**
```bash
go run publisher/main.go
```

---

### Langkah 4 — Uji Coba

Kirim request top-up via `curl`:

```bash
curl -X POST http://localhost:8080/topup \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "08123456789",
    "amount": 10000
  }'
```

**Hasil yang diharapkan:**

```
# Respons API (Publisher)
{"status":"Pending","transaction_id":"txn_..."}

# Log Consumer
✅ Top-up successful for 08123456789: Rp 10000
```

---

## Dokumentasi Tambahan

| Dokumen | Deskripsi |
|---|---|
| [counter_system.md](docs/counter_system.md) | Penjelasan sistem secara menyeluruh |
| [architecture.md](docs/architecture.md) | Detail desain arsitektur |
| [agent-rules.md](agent/agent-rules.md) | Aturan dan konvensi agen |
| [implement-rabbitmq.md](workflows/implement-rabbitmq.md) | Panduan implementasi RabbitMQ |

---

## Catatan untuk Produksi

- **Skalabilitas:** Jalankan beberapa instance Consumer Worker secara paralel
- **Persistensi:** Integrasikan Redis atau database untuk durabilitas data
- **Monitoring:** Pantau queue melalui RabbitMQ Management UI atau Prometheus
- **Reliability:** Koneksi RabbitMQ sudah dilengkapi mekanisme *auto-reconnect*