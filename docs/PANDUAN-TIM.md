# Panduan Tim Backend — Sistem Manajemen Retail WiFi

Panduan ini untuk **semua anggota tim (4 orang)**: dari instalasi di Windows sampai commit dan Pull Request. Ikuti urutannya. Bagian 1 hanya untuk ketua yang membuat repo.

| Orang | Sistem | Modul (folder) |
|---|---|---|
| Orang 1 | Teknisi | `internal/modules/workorder` |
| Orang 2 | Bendahara | `internal/modules/billing` (nota, pembayaran, wallet) |
| Orang 3 | Pengawas | `internal/modules/supervision` (validasi, laporan) |
| Orang 4 | Pelanggan & Tiket | `internal/modules/customer`, `internal/modules/ticket` |
| Bersama | Fondasi | `internal/platform`, `internal/modules/identity`, `cmd/` |

Desain lengkap (arsitektur, tabel, alur wallet) ada di board Canva tim.

---

## Daftar isi

1. [Untuk ketua: inisialisasi repo](#1-untuk-ketua-inisialisasi-repo)
2. [Instalasi di Windows (semua anggota)](#2-instalasi-di-windows-semua-anggota)
3. [Setup Git & akses GitHub](#3-setup-git--akses-github)
4. [Clone & menjalankan project](#4-clone--menjalankan-project)
5. [Struktur project & aturan wajib](#5-struktur-project--aturan-wajib)
6. [Cara membuat fitur di modul sendiri](#6-cara-membuat-fitur-di-modul-sendiri)
7. [Cek kualitas sebelum commit](#7-cek-kualitas-sebelum-commit)
8. [Alur Git: branch, commit, push, Pull Request](#8-alur-git-branch-commit-push-pull-request)
9. [Tugas awal per orang](#9-tugas-awal-per-orang)
10. [Troubleshooting Windows](#10-troubleshooting-windows)
11. [Contekan perintah](#11-contekan-perintah)

---

## 1. Untuk ketua: inisialisasi repo

> Anggota lain lewati bagian ini, lanjut ke Bagian 2.

Ketua menerima folder **starter `wifi-backend`** yang sudah berisi skeleton. Skeleton ini sudah diuji: build, test, lint, migrasi naik-turun, dan endpoint `POST /api/v1/customers` berjalan dengan PostgreSQL.

1. **Buat repo di GitHub**: New repository → nama `wifi-backend` → **Private** → *jangan* centang "Add a README".
2. **Ganti nama module Go.** Buka Git Bash di folder starter, lalu ganti `ORG` dengan username/organisasi GitHub Anda:
   ```bash
   grep -rl "github.com/ORG/wifi-backend" . | xargs sed -i 's#github.com/ORG/#github.com/USERNAME/#g'
   go mod tidy
   go build ./... && go test ./...
   ```
3. **Isi `.github/CODEOWNERS`**: ganti `@KETUA`, `@ORANG1` … dengan username GitHub anggota.
4. **Push pertama**:
   ```bash
   git init -b main
   git add .
   git commit -m "chore: skeleton awal backend"
   git remote add origin git@github.com:USERNAME/wifi-backend.git
   git push -u origin main

   git switch -c develop
   git push -u origin develop
   ```
5. **Pengaturan GitHub** (Settings repo):
   - **Collaborators** → undang 3 anggota dengan role *Write*.
   - **General → Default branch** → `develop`.
   - **Rules → Rulesets** (atau *Branches → Branch protection*) untuk `main` dan `develop`:
     - Require a pull request before merging, minimal **1 approval**
     - Require review from **Code Owners**
     - Require status checks: **`test`** (dari GitHub Actions `ci.yml`)
     - Block force pushes
6. Kabari tim bahwa repo siap, lalu semua lanjut ke Bagian 2.

---

## 2. Instalasi di Windows (semua anggota)

Buka **PowerShell** (klik kanan → *Run as administrator* untuk langkah 2.4). `winget` sudah tersedia di Windows 10/11 terbaru. Kalau `winget` tidak ada, pakai link download manual yang tertera di tiap langkah.

### 2.1 Git for Windows

```powershell
winget install --id Git.Git -e
```
Manual: <https://git-scm.com/download/win>. Saat instalasi, pilih:
- Default editor: **Visual Studio Code**
- PATH: **Git from the command line and also from 3rd-party software**
- Line endings: **Checkout as-is, commit Unix-style line endings**

### 2.2 Go

```powershell
winget install --id GoLang.Go -e
```
Manual: unduh installer `.msi` versi terbaru dari <https://go.dev/dl/>.

**Tutup lalu buka lagi terminal**, kemudian cek:
```powershell
go version          # contoh: go version go1.27.x windows/amd64
go env GOPATH       # biasanya C:\Users\<nama>\go
```
Installer otomatis menambahkan `C:\Users\<nama>\go\bin` ke PATH. Tool dari `go install` akan masuk ke folder itu.

### 2.3 Visual Studio Code + ekstensi Go

```powershell
winget install --id Microsoft.VisualStudioCode -e
```
Lalu di VS Code:
1. Extensions (`Ctrl+Shift+X`) → install **Go** (publisher: *Go Team at Google*).
2. `Ctrl+Shift+P` → **Go: Install/Update Tools** → centang semua → OK.
3. Jadikan **Git Bash** terminal default: `Ctrl+Shift+P` → *Terminal: Select Default Profile* → **Git Bash**.

> **Mulai dari sini, semua perintah dijalankan di Git Bash** (terminal VS Code). Perintah `cp`, `curl`, dan `grep` di panduan ini adalah perintah Git Bash, bukan PowerShell.

### 2.4 Docker Desktop (untuk PostgreSQL & MinIO)

Docker butuh WSL2. Jalankan di **PowerShell as administrator**:
```powershell
wsl --install
```
Restart laptop, lalu:
```powershell
winget install --id Docker.DockerDesktop -e
```
Buka Docker Desktop sampai statusnya *Engine running*, lalu cek di Git Bash:
```bash
docker run --rm hello-world
docker compose version
```

> **Laptop tidak kuat menjalankan Docker?** Install PostgreSQL langsung dari <https://www.postgresql.org/download/windows/>. Buat user `wifi` (password `wifi`) dan database `wifi`. MinIO baru dibutuhkan saat fitur upload foto, jadi bisa ditunda.

### 2.5 Tool CLI project

```bash
go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@latest
go install github.com/swaggo/swag/cmd/swag@latest
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
```
Cek (buka terminal baru dulu):
```bash
migrate -version
swag --version
golangci-lint version
```

| Tool | Fungsi |
|---|---|
| `migrate` | Menjalankan file SQL di folder `migrations/` |
| `swag` | Membuat dokumentasi API (Swagger) dari komentar kode |
| `golangci-lint` | Cek kualitas kode sebelum commit |

*(Opsional)* `make` agar bisa menjalankan `make check`. Jika punya Chocolatey: `choco install make`. Tanpa `make` tetap bisa. Semua perintah di panduan ini ditulis lengkap.

---

## 3. Setup Git & akses GitHub

### 3.1 Identitas Git (sekali saja)

```bash
git config --global user.name  "Nama Lengkap"
git config --global user.email "email-yang-dipakai-di-github@contoh.com"
git config --global init.defaultBranch main
git config --global core.autocrlf input
git config --global pull.rebase true
```

### 3.2 SSH key ke GitHub

```bash
ssh-keygen -t ed25519 -C "email-yang-dipakai-di-github@contoh.com"
# tekan Enter terus (boleh isi passphrase)
cat ~/.ssh/id_ed25519.pub
```
Salin output-nya ke GitHub → **Settings → SSH and GPG keys → New SSH key**. Lalu tes:
```bash
ssh -T git@github.com
# "Hi <username>! You've successfully authenticated..." = berhasil
```

### 3.3 Terima undangan

Buka email atau notifikasi GitHub, lalu **Accept invitation** ke repo `wifi-backend`.

---

## 4. Clone & menjalankan project

```bash
cd ~/Documents                       # atau folder kerja pilihan Anda
git clone git@github.com:USERNAME/wifi-backend.git
cd wifi-backend
git switch develop
code .                               # buka di VS Code
```

Jalankan (di terminal VS Code, Git Bash):
```bash
cp .env.example .env                 # konfigurasi lokal, TIDAK di-commit
docker compose up -d                 # PostgreSQL :5432 dan MinIO :9000
migrate -path migrations -database "postgres://wifi:wifi@localhost:5432/wifi?sslmode=disable" up
go run ./cmd/api
```

Buka terminal kedua untuk mengetes:
```bash
curl http://localhost:8080/health
# {"status":"ok"}

curl -X POST http://localhost:8080/api/v1/customers \
  -H "Content-Type: application/json" \
  -d '{"name":"Budi","phone_wa":"6281234567890","address":"Jl. Melati 1","package_id":"00000000-0000-0000-0000-000000000001"}'
# {"data":{"id":"...","code":"PLG-0001","name":"Budi",...,"status":"prospek"},"error":null}
```
Kalau kedua perintah di atas berhasil, lingkungan Anda siap. Hentikan server dengan `Ctrl+C`. Matikan database dengan `docker compose down` (data tetap tersimpan).

---

## 5. Struktur project & aturan wajib

```
wifi-backend/
├─ cmd/api/main.go            ← merakit semua modul (1 baris per modul)
├─ internal/platform/         ← kode bersama: httpx (response/error), eventbus, db, auth
├─ internal/modules/
│   ├─ customer/              ← MODUL CONTOH, tiru strukturnya
│   │   ├─ domain/            ← entity + aturan bisnis + interface Repository (tanpa Gin/GORM)
│   │   ├─ usecase/           ← logika use case + unit test
│   │   ├─ repository/        ← implementasi PostgreSQL (GORM)
│   │   ├─ delivery/http/     ← handler Gin + DTO request/response JSON
│   │   ├─ contract.go        ← (nanti) interface untuk dipakai modul lain
│   │   └─ module.go          ← New(...) + RegisterRoutes(...)
│   ├─ identity/ ticket/ workorder/ billing/ supervision/
├─ migrations/                ← file SQL (.up.sql / .down.sql)
└─ docs/PANDUAN-TIM.md        ← dokumen ini
```

**Aturan wajib (dicek saat review PR):**

1. **Arah import:** `delivery → usecase → domain`. Folder `domain/` **tidak boleh** import Gin atau GORM.
2. **Jangan import isi modul orang lain.** Kalau butuh data modul lain, pakai `Contract` (interface) modul tersebut, atau dengarkan event-nya. Minta pemilik modul menambahkan method ke Contract-nya.
3. **Satu tabel dimiliki satu modul.** Tidak ada JOIN ke tabel modul lain.
4. **Efek samping lintas modul lewat event.** Contoh: `customer.created` → billing membuat wallet.
5. **Uang disimpan `BIGINT` rupiah**, tidak pakai `float`.
6. **JSON snake_case** (`phone_wa`, `created_at`). Response selalu berbentuk `{ "data": ..., "error": ... }`.
7. **Jangan commit `.env`**, password, atau token.
8. **Migration yang sudah di-merge tidak boleh diedit.** Perubahan dibuat sebagai migration baru.
9. File bersama (`cmd/api/main.go`, `internal/platform/`) diubah seminimal mungkin dan diberi tahu di grup, karena paling sering konflik.

---

## 6. Cara membuat fitur di modul sendiri

Contoh nyata ada di `internal/modules/customer`. Urutan kerja untuk setiap fitur:

### Langkah 1: Migration (tabel)

```bash
migrate create -ext sql -dir migrations billing_create_wallets
```
Perintah ini membuat 2 file berawalan timestamp, jadi tidak bentrok antar anggota. **Awali nama dengan nama modul Anda.**
Isi `.up.sql` (buat tabel) dan `.down.sql` (hapus tabel), lalu jalankan:
```bash
migrate -path migrations -database "postgres://wifi:wifi@localhost:5432/wifi?sslmode=disable" up
# uji juga rollback:
migrate -path migrations -database "postgres://wifi:wifi@localhost:5432/wifi?sslmode=disable" down 1
migrate -path migrations -database "postgres://wifi:wifi@localhost:5432/wifi?sslmode=disable" up
```

### Langkah 2: Domain (entity + aturan + interface Repository)

Lihat `customer/domain/customer.go`. Aturan bisnis ditaruh di sini, contohnya validasi nomor WA. Error memakai error standar dari `internal/platform/httpx` (`ErrValidation`, `ErrNotFound`, `ErrConflict`, `ErrForbidden`).

### Langkah 3: Usecase + unit test

Lihat `customer/usecase/create_customer.go` dan `create_customer_test.go`. Test memakai **repository palsu** (`fakeRepo`), jadi bisa jalan tanpa database:
```bash
go test ./internal/modules/customer/...
```
Setiap usecase baru **wajib** punya test, minimal untuk kasus sukses dan satu kasus gagal.

### Langkah 4: Repository (PostgreSQL)

Lihat `customer/repository/postgres.go`. Struct ber-tag GORM (`customerRow`) hanya ada di sini, lalu diubah ke entity domain.
Kolom yang nilainya diisi database (misalnya kode `PLG-0001`) diberi tag `gorm:"default:(-)"`.

Untuk transaksi dan lock baris, yang **wajib dipakai di billing/wallet**:
```go
err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
    var w walletRow
    if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
        First(&w, "customer_id = ?", customerID).Error; err != nil {
        return err
    }
    // ... ubah saldo + insert wallet_transactions di tx yang sama
    return nil
})
```

### Langkah 5: Handler HTTP + DTO

Lihat `customer/delivery/http/handler.go`:
- `createCustomerRequest` untuk membaca JSON masuk (tag `binding:"required"`)
- `customerResponse` untuk JSON keluar (snake_case)
- Hasil dikirim dengan `httpx.OK(...)`, error dengan `httpx.Fail(c, err)`
- Komentar `// @Summary ...` dipakai untuk Swagger

### Langkah 6: Daftarkan route

Di `module.go` modul Anda (`RegisterRoutes`), lalu **satu baris** di `cmd/api/main.go`:
```go
billing.New(db, bus).RegisterRoutes(api)
```

### Langkah 7: Event (jika perlu)

```go
// publish (di usecase pemilik event)
bus.Publish(ctx, eventbus.Event{Name: "customer.created", Payload: CustomerCreated{CustomerID: id}})

// subscribe (di module.go modul yang mendengarkan)
bus.Subscribe("customer.created", func(ctx context.Context, e eventbus.Event) error {
    p := e.Payload.(customerusecase.CustomerCreated)
    return walletService.CreateWallet(ctx, p.CustomerID)
})
```
Daftar nama event dan isinya disepakati bersama di Sprint 0 dan dicatat di README.

---

## 7. Cek kualitas sebelum commit

Jalankan dari root project, **semua harus lolos**:
```bash
gofmt -w .                 # rapikan format
go vet ./...               # cek kesalahan umum
golangci-lint run ./...    # lint
go test ./...              # semua test
```
(Dengan `make`: cukup `make check`.)

Kalau endpoint berubah, perbarui Swagger:
```bash
swag init -g cmd/api/main.go -o api/docs
```

GitHub Actions menjalankan `vet`, `test`, dan `lint` yang sama di setiap PR. PR yang merah tidak bisa di-merge.

---

## 8. Alur Git: branch, commit, push, Pull Request

```
main      ← rilis/demo (hanya dari develop, lewat PR)
  └── develop   ← integrasi tim (semua PR masuk ke sini)
        ├── feature/billing-wallet
        ├── feature/workorder-start-job
        └── fix/customer-validasi-wa
```

### 8.1 Mulai fitur baru

```bash
git switch develop
git pull                                   # ambil perubahan terbaru tim
git switch -c feature/billing-wallet       # format: feature/<modul>-<fitur>
```
Satu branch untuk satu fitur kecil. Usahakan PR selesai dalam 1–3 hari.

### 8.2 Commit

```bash
git status                                 # lihat file yang berubah
git add internal/modules/billing migrations
git commit -m "feat(billing): buat wallet saat pelanggan dibuat"
```
**Format pesan commit** (Conventional Commits): `tipe(modul): deskripsi singkat`

| Tipe | Dipakai untuk |
|---|---|
| `feat` | fitur baru |
| `fix` | perbaikan bug |
| `test` | menambah/memperbaiki test |
| `refactor` | ubah struktur kode tanpa ubah perilaku |
| `docs` | dokumentasi |
| `chore` | konfigurasi, dependency, tooling |

Commit sesering mungkin, dengan potongan yang masuk akal. Jangan `git add .` kalau ada file yang tidak Anda kenal di `git status`.

### 8.3 Sinkron dengan develop lalu push

```bash
git fetch origin
git rebase origin/develop                  # taruh commit Anda di atas develop terbaru
go test ./...                              # pastikan masih lolos setelah rebase
git push -u origin feature/billing-wallet  # push pertama
# jika sudah pernah push lalu rebase lagi:
git push --force-with-lease
```

**Jika terjadi konflik saat rebase:**
1. Buka file yang ditandai konflik di VS Code, lalu pilih *Accept Current / Incoming / Both*.
2. `git add <file>`
3. `git rebase --continue`
4. Bingung? `git rebase --abort` untuk kembali ke kondisi sebelum rebase, lalu tanya di grup.

### 8.4 Pull Request

1. Buka repo di GitHub → muncul tombol **Compare & pull request**.
2. **Base: `develop`** ← compare: branch Anda.
3. Isi template (apa yang berubah, checklist, cara mengetes).
4. Reviewer otomatis ditentukan oleh CODEOWNERS. Tunggu **1 approval + CI hijau**.
5. Perbaiki masukan reviewer dengan commit baru di branch yang sama, lalu `git push`.
6. Setelah di-approve, klik **Squash and merge**, lalu **Delete branch**.

### 8.5 Setelah PR di-merge

```bash
git switch develop
git pull
git branch -d feature/billing-wallet
```

### 8.6 Aturan Git tim

- **Tidak pernah push langsung ke `main` atau `develop`.**
- Review PR teman paling lambat 1 hari kerja.
- Jangan `git push --force` tanpa `--with-lease`, dan jangan force push ke branch orang lain.
- Salah commit file `.env`? Segera kabari ketua. Password di dalamnya harus diganti.

---

## 9. Tugas awal per orang

### Sprint 0 (bersama, ±1 minggu)

- [ ] Semua: selesai Bagian 2–4 (project jalan di laptop masing-masing)
- [ ] Ketua: `internal/platform/db` (koneksi + transaction helper), middleware JWT + RBAC
- [ ] Bersama: modul `identity` (tabel `users`, login, 3 role: `pengawas`, `teknisi`, `bendahara`)
- [ ] Bersama: sepakati **daftar event** dan **Contract** tiap modul, catat di README
- [ ] Bersama: pasang Swagger UI di `/swagger/index.html`

### Orang 1 — Teknisi (`workorder`)

- [ ] Migration `work_orders`, `work_order_photos`
- [ ] `POST /work-orders` (pemasangan), `GET /work-orders?assignee=me`
- [ ] `POST /work-orders/{id}/start`, `/complete` (status → `menunggu_validasi`)
- [ ] Upload foto (awal: simpan ke folder lokal, MinIO menyusul)
- [ ] Subscribe `ticket.assigned` → buat WO perbaikan
- [ ] `workorder.Contract`: `ListPendingValidation`, `Validate` (dipakai Orang 3)

### Orang 2 — Bendahara (`billing`)

- [ ] Migration `customer_wallets`, `wallet_transactions`, `invoices`, `payments`, `invoice_allocations`
- [ ] Subscribe `customer.created` → buat wallet saldo 0
- [ ] Usecase `GenerateMonthlyInvoices` (wallet − harga paket, alokasi FIFO jika saldo plus)
- [ ] `RecordPayment` (status `menunggu_validasi`) dan `ValidatePayment` (transaksi + `FOR UPDATE`)
- [ ] **Table test** untuk contoh mutasi Januari–Mei di board Canva (hutang, bayar lebih, sebagian)
- [ ] `billing.Contract`: `GetWallet`, `ListPendingPayments`, `ValidatePayment`

### Orang 3 — Pengawas (`supervision`)

- [ ] Migration `validations`
- [ ] `GET /validations?type=` yang menggabungkan antrian dari `workorder.Contract` dan `billing.Contract`
- [ ] `POST /validations/{type}/{id}/approve|reject` (memanggil Contract modul terkait)
- [ ] Rekap bulanan: export Excel (excelize) dan PDF, lalu tutup periode (`period_closings`)
- [ ] Sebelum modul teman siap, pakai **fake Contract** di test agar tidak menunggu

### Orang 4 — Pelanggan & Tiket (`customer` + `ticket`)

Modul Anda dibutuhkan paling awal oleh tim, jadi prioritaskan.
- [ ] Lengkapi `customer`: `GET /customers`, `GET /customers/{id}`, `PATCH` status, CRUD `packages`
- [ ] `customer.Contract`: `GetCustomer`, `GetPackagePrice` (dipakai billing)
- [ ] Modul `ticket`: migration, `POST /tickets` (oleh 3 role, isi `channel`), assign teknisi, close
- [ ] Publish `ticket.assigned`

---

## 10. Troubleshooting Windows

| Masalah | Solusi |
|---|---|
| `go` / `migrate` *is not recognized* | Tutup semua terminal & VS Code, buka lagi. Cek PATH berisi `C:\Program Files\Go\bin` dan `C:\Users\<nama>\go\bin`. |
| Docker: *WSL 2 installation is incomplete* | PowerShell admin: `wsl --update`, restart. Pastikan Virtualization aktif di BIOS. |
| `port 5432 is already allocated` | Ada PostgreSQL lain yang jalan. Matikan service-nya (Services → postgresql → Stop), atau ubah port di `docker-compose.yml` menjadi `"5433:5432"` dan sesuaikan `DATABASE_URL`. |
| `migrate: no change` | Migration sudah dijalankan. Normal. |
| `Dirty database version ...` | Migration gagal di tengah. Perbaiki SQL-nya, lalu `migrate ... force <versi_sebelumnya>` dan `up` lagi. Tanya di grup jika ragu. |
| `go build` sangat lambat pertama kali | Normal (download dependency). Tambahkan folder project ke pengecualian Windows Defender agar lebih cepat. |
| `Permission denied (publickey)` saat clone | SSH key belum ditambahkan ke GitHub. Ulangi Bagian 3.2. |
| Semua file terlihat berubah di `git status` | Masalah line ending. Jalankan `git config --global core.autocrlf input`, lalu `git checkout -- .` (hati-hati: membuang perubahan yang belum di-commit). |
| `curl` error di PowerShell | Gunakan terminal **Git Bash**, bukan PowerShell. |

---

## 11. Contekan perintah

```bash
# menjalankan
docker compose up -d
migrate -path migrations -database "postgres://wifi:wifi@localhost:5432/wifi?sslmode=disable" up
go run ./cmd/api

# migration baru
migrate create -ext sql -dir migrations <modul>_<aksi>

# sebelum commit
gofmt -w . && go vet ./... && golangci-lint run ./... && go test ./...

# git harian
git switch develop && git pull
git switch -c feature/<modul>-<fitur>
git add <file> && git commit -m "feat(<modul>): <deskripsi>"
git fetch origin && git rebase origin/develop
git push -u origin feature/<modul>-<fitur>
# → buka Pull Request ke develop di GitHub
```
