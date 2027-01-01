## Apa yang berubah
<!-- ringkas, 1-3 kalimat -->

## Modul
- [ ] identity  - [ ] customer  - [ ] ticket  - [ ] workorder  - [ ] billing  - [ ] supervision  - [ ] platform

## Checklist
- [ ] `go vet ./...` dan `golangci-lint run ./...` bersih
- [ ] `go test ./...` lulus, ada test untuk usecase baru
- [ ] Migration punya file `.up.sql` dan `.down.sql`
- [ ] Tidak import isi internal modul lain (hanya lewat Contract / event)
- [ ] Swagger diperbarui (`swag init ...`) jika endpoint berubah
- [ ] Tidak ada `.env`, password, atau token di commit

## Cara mengetes
<!-- contoh request curl / langkah -->
