# wifi-backend

Backend Sistem Manajemen Retail WiFi. Go + Gin, Modular Monolith + Clean Architecture.

## Menjalankan (development)

```bash
cp .env.example .env
docker compose up -d
migrate -path migrations -database "postgres://wifi:wifi@localhost:5432/wifi?sslmode=disable" up
go run ./cmd/api
curl http://localhost:8080/health
```

Panduan lengkap tim ada di `docs/PANDUAN-TIM.md`.

## Modul & pemilik

| Modul | Folder | Pemilik |
|---|---|---|
| identity (login, RBAC) | internal/modules/identity | Bersama / ketua |
| customer + ticket | internal/modules/customer, ticket | Orang 4 |
| workorder (teknisi) | internal/modules/workorder | Orang 1 |
| billing (nota, pembayaran, wallet) | internal/modules/billing | Orang 2 |
| supervision (validasi, laporan) | internal/modules/supervision | Orang 3 |

`internal/modules/customer` adalah **modul contoh**. Tiru struktur foldernya.
