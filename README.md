# be-adstartup — Dokumentasi Alur Kode

Dokumen ini menjelaskan alur kode (flow) di repository ini, dari request masuk sampai ke database, serta cara membuat API baru mengikuti pola yang sudah ada.

## Struktur Folder

| Lokasi | Isi |
| --- | --- |
| [main.go](/Users/snpmac045/Documents/go/be-adstartup/main.go) | Entry point: koneksi database, wiring dependency, dan registrasi route |
| [handler/user.go](/Users/snpmac045/Documents/go/be-adstartup/handler/user.go) | Layer handler (HTTP) untuk resource user |
| [user/input.go](/Users/snpmac045/Documents/go/be-adstartup/user/input.go) | Struct input / DTO dari request user |
| [user/entity.go](/Users/snpmac045/Documents/go/be-adstartup/user/entity.go) | Struct entity `User` yang merepresentasikan tabel `users` |
| [user/service.go](/Users/snpmac045/Documents/go/be-adstartup/user/service.go) | Layer service: business logic dan mapping input ke entity |
| [user/repository.go](/Users/snpmac045/Documents/go/be-adstartup/user/repository.go) | Layer repository: akses database via GORM |
| [schema.sql](/Users/snpmac045/Documents/go/be-adstartup/schema.sql) | Skema database MySQL (`dbadstartup`) |

## Alur Dependency

Dependency mengalir satu arah dari luar ke dalam, dan di-wire secara manual di [main.go](/Users/snpmac045/Documents/go/be-adstartup/main.go):

```
main.go
  -> user.NewRepository(db)          // repository menerima *gorm.DB
  -> user.NewService(userRepository) // service menerima user.Repository
  -> handler.NewUserHandler(userService) // handler menerima user.Service
  -> router Gin
```

Urutan ketergantungan antar layer:

```
handler -> service -> repository -> db (MySQL via GORM)
```

Setiap layer hanya bergantung pada interface layer di bawahnya:

- `handler.userHandler` bergantung pada interface `user.Service`
- `user.service` bergantung pada interface `user.Repository`
- `user.repository` bergantung pada `*gorm.DB`

## Alur Setiap Proses (Runtime Flow)

Contoh alur yang sudah berjalan saat ini: registrasi user lewat `POST /api/v1/users`.

1. **Input (request JSON)**
   Client mengirim JSON, contoh: `{ "Name": "...", "Occupation": "...", "Email": "...", "Password": "..." }`.

2. **Handler — mapping request ke struct input**
   Di [handler/user.go](/Users/snpmac045/Documents/go/be-adstartup/handler/user.go), `RegisterUser(c *gin.Context)` mengikat JSON ke `user.RegisterUserInput` dengan `c.ShouldBindJSON(&input)`. Jika binding gagal, handler merespons `400 Bad Request`. Setelah itu handler memanggil `userService.RegisterUser(input)`.

3. **Service — mapping struct input ke struct entity + business logic**
   Di [user/service.go](/Users/snpmac045/Documents/go/be-adstartup/user/service.go), `RegisterUser(input RegisterUserInput) (User, error)` memetakan `RegisterUserInput` ke entity `User`:
   - `Name`, `Email`, dan `Occupation` disalin langsung dari input
   - `Password` di-hash dengan `bcrypt.GenerateFromPassword` (cost `bcrypt.MinCost`) dan disimpan sebagai `PasswordHash` — password plain tidak pernah disimpan
   - `Role` diisi hardcoded `"user"` sebagai default

   Setelah mapping selesai, service memanggil `repository.Save(user)`.

4. **Repository — interaksi langsung dengan database**
   Di [user/repository.go](/Users/snpmac045/Documents/go/be-adstartup/user/repository.go), `Save(user User) (User, error)` menjalankan `r.db.Create(&user)` melalui GORM. Error dari GORM diteruskan kembali ke service, lalu ke handler.

5. **DB (MySQL)**
   GORM menyimpan record ke tabel `users` di database `dbadstartup` (lihat [schema.sql](/Users/snpmac045/Documents/go/be-adstartup/schema.sql)). Hasilnya dikembalikan berurutan: repository -> service -> handler.

6. **Response**
   Handler mengembalikan `200 OK` dengan data `User` hasil simpan dalam format JSON. Jika service mengembalikan error, handler merespons `400 Bad Request`.

Diagram ringkas:

```
Client JSON
  -> handler.RegisterUser        (ShouldBindJSON -> RegisterUserInput)
  -> service.RegisterUser        (mapping ke User, hash password, set Role)
  -> repository.Save             (GORM Create)
  -> MySQL tabel users
  -> response JSON (200 OK / 400 Bad Request)
```

## Kontrak Antar Layer

Definisi struct dan interface yang dipakai dalam flow di atas:

- **Input**: `RegisterUserInput` di [user/input.go](/Users/snpmac045/Documents/go/be-adstartup/user/input.go) — field: `Name`, `Occupation`, `Email`, `Password`
- **Entity**: `User` di [user/entity.go](/Users/snpmac045/Documents/go/be-adstartup/user/entity.go) — field: `ID`, `Name`, `Occupation`, `Email`, `PasswordHash`, `AvatarFileName`, `Role`, `CreatedAt`, `UpdatedAt`
- **Service**: interface `Service` di [user/service.go](/Users/snpmac045/Documents/go/be-adstartup/user/service.go) — method: `RegisterUser(input RegisterUserInput) (User, error)`
- **Repository**: interface `Repository` di [user/repository.go](/Users/snpmac045/Documents/go/be-adstartup/user/repository.go) — method: `Save(user User) (User, error)`

## Flow Pembuatan API Baru

Ikuti urutan bawah-ke-atas (dari database ke HTTP) agar dependency selalu tersedia saat layer di atasnya dibuat:

1. **Buat repository yang berinteraksi langsung dengan database**
   Tambahkan method pada interface `Repository` dan implementasinya di package domain terkait (contoh: [user/repository.go](/Users/snpmac045/Documents/go/be-adstartup/user/repository.go)). Repository hanya berisi operasi GORM, tanpa business logic.

2. **Buat service sebagai mapper input user dan pemegang business logic**
   Definisikan struct input di file `input.go` bila endpoint menerima payload baru, lalu tambahkan method pada interface `Service` dan implementasinya (contoh: [user/service.go](/Users/snpmac045/Documents/go/be-adstartup/user/service.go)). Service memetakan struct input ke struct entity, menerapkan aturan bisnis (misalnya hashing password), kemudian memanggil repository. Service bergantung pada `Repository` lewat constructor `NewService`.

3. **Buat handler yang memetakan route API dan bergantung ke service**
   Tambahkan method handler di package `handler` (contoh: [handler/user.go](/Users/snpmac045/Documents/go/be-adstartup/handler/user.go)). Tugas handler hanya tiga: binding request ke struct input, memanggil service, dan menulis response HTTP beserta status code-nya. Handler bergantung pada `Service` lewat constructor `NewUserHandler`.

4. **Daftarkan ketiganya di [main.go](/Users/snpmac045/Documents/go/be-adstartup/main.go) beserta path API-nya**
   Wire dependency secara berurutan — `NewRepository(db)` -> `NewService(...)` -> `NewUserHandler(...)` — lalu daftarkan route di grup `router.Group("/api/v1")`, misalnya `api.POST("/users", userHandler.RegisterUser)`.

## Endpoint yang Tersedia

| Method | Path | Handler | Keterangan |
| --- | --- | --- | --- |
| POST | `/api/v1/users` | `RegisterUser` | Registrasi user baru |
