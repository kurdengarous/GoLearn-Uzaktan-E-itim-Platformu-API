# CampusConnect
Öğrenci: Ahmet Enes Kıranşal
Okul No: 24080410214

CampusConnect, uzaktan eğitim platformu için hazırlanmış bir REST API servisidir. Kullanıcı kayıt/giriş (JWT), kurs ve ders yönetimi, quiz oluşturma/çözme (otomatik puanlama), ilerleme takibi ve canlı sınıf için WebSocket desteği sağlar. Servis Docker ile ayağa kalkacak şekilde yapılandırılmıştır.

## 1) Proje Başlığı & Açıklama
Bu proje, öğretmenlerin kurs ve ders oluşturabildiği; öğrencilerin kursları görüntüleyip ders tamamlayabildiği ve quiz çözerek puan alabildiği bir eğitim API’sidir. API; JWT ile kimlik doğrulama, rol bazlı yetkilendirme (teacher/student), rate limiting ve WebSocket yayın mantığı içerir.

**Teknolojiler**
- Go + Gin (REST API)
- GORM + SQLite (veritabanı)
- JWT (Bearer Token auth)
- WebSocket (canlı sınıf)
- Token bucket rate limiting (golang.org/x/time/rate)
- Docker / docker-compose

## 2) Kurulum Talimatları
### Gereksinimler
- Docker Desktop (önerilen)
- Alternatif: Go 1.22+

### NestJS Service
Bu repo kapsamında NestJS servisi bulunmamaktadır. Bu nedenle kurulum adımları yalnızca Go servisi içindir.

### Go Service (Docker ile)
```bash
git clone https://github.com/kurdengarous/GoLearn-Uzaktan-E-itim-Platformu-API.git
cd GoLearn-Uzaktan-E-itim-Platformu-API
cp .env.example .env
docker compose up --build -d
docker compose logs -f
```

### Go Service (lokalde)
```bash
git clone https://github.com/kurdengarous/GoLearn-Uzaktan-E-itim-Platformu-API.git
cd GoLearn-Uzaktan-E-itim-Platformu-API
cp .env.example .env
go mod download
go run .
```

**DB Migration**
Bu projede migration yerine GORM AutoMigrate kullanılır. Uygulama ilk açılışta tabloları otomatik oluşturur.

## 3) Environment Variables
Bu değişkenler [.env.example](./.env.example) dosyasında yer alır:

| Değişken | Açıklama | Örnek |
|---|---|---|
| DB_PATH | SQLite dosya yolu. Docker’da `/app/data/golearn.db` olarak ayarlanır. | `./data/golearn.db` |
| JWT_SECRET | JWT imzalama anahtarı (Bearer token). Prod ortamında güçlü bir değer olmalıdır. | `change-me` |

## 4) API Endpoint Listesi
### Go Service (Base URL: http://localhost:8090)
| Metot | Path | Açıklama |
|---|---|---|
| POST | /api/auth/register | Kullanıcı kayıt |
| POST | /api/auth/login | Kullanıcı giriş, JWT üretir |
| GET | /api/courses | Kursları listele (page, limit, category, sort) |
| GET | /api/courses/:id | Kurs detayı (teacher + lessons preload) |
| POST | /api/courses | Kurs oluştur (teacher) |
| PUT | /api/courses/:id | Kurs güncelle (teacher, sahiplik kontrolü) |
| DELETE | /api/courses/:id | Kurs sil (teacher, sahiplik kontrolü) |
| GET | /api/courses/:id/lessons | Kursun derslerini listele |
| POST | /api/courses/:id/lessons | Kursa ders ekle (teacher, sahiplik kontrolü) |
| GET | /api/lessons/:id/quiz | Dersin quiz’ini getir |
| POST | /api/lessons/:id/quiz | Ders için quiz oluştur (teacher) |
| POST | /api/quiz/:id/submit | Quiz çöz, otomatik puanlama |
| POST | /api/lessons/:id/complete | Dersi tamamlandı olarak işaretle |
| GET | /api/my/progress | Kullanıcının kurs bazlı ilerlemesini getir |
| GET | /ws/classroom/:courseId | WebSocket canlı sınıf (JWT gerekli) |
| GET | /swagger/index.html | Swagger UI |

### NestJS Service
Bu repo kapsamında NestJS servisi bulunmamaktadır.

## 5) Örnek Request / Response
Aşağıdaki örneklerde token’lar örnektir. `TEACHER_TOKEN` ve `STUDENT_TOKEN` değerlerini login/register sonrası dönen token ile değiştirin.

### 1) Register (başarılı)
```bash
curl -X POST http://localhost:8090/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Teacher One","email":"teacher1@mail.com","password":"123456","role":"teacher"}'
```
Beklenen (201):
```json
{
  "message": "Kayıt başarılı",
  "token": "eyJhbGciOi...",
  "user": {
    "id": 1,
    "name": "Teacher One",
    "email": "teacher1@mail.com",
    "role": "teacher"
  }
}
```

### 2) Register (hata - aynı e-posta)
```bash
curl -X POST http://localhost:8090/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Teacher One","email":"teacher1@mail.com","password":"123456","role":"teacher"}'
```
Beklenen (409):
```json
{ "error": "Bu e-posta zaten kayıtlı" }
```

### 3) Login (başarılı)
```bash
curl -X POST http://localhost:8090/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"teacher1@mail.com","password":"123456"}'
```
Beklenen (200):
```json
{
  "message": "Giriş başarılı",
  "token": "eyJhbGciOi...",
  "user": {
    "id": 1,
    "name": "Teacher One"
  }
}
```

### 4) Course Create (başarılı - teacher)
```bash
curl -X POST http://localhost:8090/api/courses \
  -H "Authorization: Bearer $TEACHER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"Go Temelleri","description":"Başlangıç seviye kurs","category":"programlama"}'
```
Beklenen (201):
```json
{
  "ID": 1,
  "CreatedAt": "2026-04-13T00:00:00Z",
  "UpdatedAt": "2026-04-13T00:00:00Z",
  "DeletedAt": null,
  "title": "Go Temelleri",
  "description": "Başlangıç seviye kurs",
  "category": "programlama",
  "teacher_id": 1
}
```

### 5) Course Create (hata - student forbidden)
```bash
curl -X POST http://localhost:8090/api/courses \
  -H "Authorization: Bearer $STUDENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"Yetkisiz Kurs","description":"...","category":"x"}'
```
Beklenen (403):
```json
{ "error": "Bu işlem sadece öğretmenler için" }
```

### 6) Courses List (başarılı)
```bash
curl "http://localhost:8090/api/courses?page=1&limit=10&category=programlama&sort=created_at%20desc" \
  -H "Authorization: Bearer $STUDENT_TOKEN"
```
Beklenen (200):
```json
{
  "data": [],
  "page": 1,
  "limit": 10,
  "total": 0
}
```

## 6) Mimari Kararlar
- **Neden Go?** Düşük bellek kullanımı, hızlı başlangıç süresi ve yüksek eşzamanlılık kapasitesi nedeniyle REST API, WebSocket ve rate limiting gibi bileşenlerde sade ve performanslı bir çözüm sağlar.
- **Rate limiting algoritması hangisi?** Token bucket yaklaşımı kullanılır (`golang.org/x/time/rate`). IP bazlı limiter ile kısa süreli burst istekleri tolere edip aşırı yükü engeller.
- **Neden WebSocket?** Canlı sınıf senaryosunda anlık mesajlaşma/duyuru için HTTP polling yerine WebSocket ile daha düşük gecikme ve daha az overhead elde edilir.
- **NestJS + Go / Webhook neden tercih edildi?** Bu repo tek bir Go servisi içerir. Polyglot mimari (ör. NestJS + Go) ve webhook tasarımı bu repoda uygulanmamıştır.
