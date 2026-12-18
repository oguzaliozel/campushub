# CampusHub Live Data Service (Grup 6)

CampusHub projesi kapsamında gerçek zamanlı kullanıcı hareketlerini (clickstream) simüle eden ve WebSocket üzerinden yayınlayan Live Data Service.

Bu servis, e-ticaret platformlarındaki anlık kullanıcı etkileşimlerini yüksek performanslı bir veri akış motoru ile işler ve istemcilere canlı olarak iletir.

## 🚀 Özellikler

- **Gerçek Zamanlı Veri Akışı:** Arka planda Go (Golang) motoru kullanılarak büyük veri setleri bellek dostu (streaming) bir yaklaşımla işlenir.
- **WebSocket Yayını:** `gorilla/websocket` altyapısı sayesinde istemcilere kesintisiz yayın (broadcast) yapılır.
- **Canlı Test Arayüzü:** HTML/JS ile geliştirilmiş kontrol paneli üzerinden veriler anlık olarak izlenebilir.
- **İstatistik ve Filtreleme:** Arayüz üzerinde anlık olarak "Toplam İşlem" ve "Benzersiz Kullanıcı" sayıları hesaplanır. Ayrıca gelen veri akışı "Sadece VIEW" veya "Sadece REGISTER" olarak filtrelenebilir.

## 🛠️ Kullanılan Teknolojiler

- **Backend:** Go (Golang)
- **Frontend:** HTML, CSS, Vanilla JavaScript
- **Haberleşme:** WebSocket (`gorilla/websocket`)

## 📂 Veri Seti Hakkında Önemli Not

Projenin temelini oluşturan e-ticaret log veri seti (`2019-Oct.csv`) yaklaşık 1.31 GB boyutundadır. GitHub'ın dosya boyutu limitlerinden dolayı bu dosya Git takibinden çıkartılmış ve depoya eklenmemiştir (`.gitignore`). Servis, bu dosyadan `data/converter.go` ile üretilen 1.000.000 satırlık `data/events_converted.csv` ile çalışır; bu dosya depodadır. Ham dosya yalnızca dönüştürmeyi yeniden yapmak için gerekir.

## 💻 Kurulum ve Çalıştırma

Projeyi yerel ortamda çalıştırmak için şu adımları izleyin:

```bash
# Bağımlılıkları indirin
go mod tidy

# Sunucuyu başlatın
go run ./cmd

# Testler
go test ./cmd/... ./internal/...
```

Docker ile: `docker build -t live-data . && docker run -p 8080:8080 live-data`

### Ortam değişkenleri

| Değişken | Varsayılan | Açıklama |
|---|---|---|
| `PORT` | `8080` | Servis portu |
| `DATA_FILE` | `data/events_converted.csv` | Veri seti |
| `JWT_SECRET` | boş | Auth ve Gateway ile aynı anahtar. `/stream/start` ve `/stream/stop` geçerli HS512 token ister; boşsa hiçbir istek kabul edilmez |
| `ALLOWED_ORIGINS` | `http://localhost:3000,http://127.0.0.1:3000` | WebSocket'e bağlanabilecek sitelerin adresleri (virgülle) |
| `EVENT_SERVICE_URL` | boş | Club/Event Service adresi. Verilirse olaylar gerçek CampusHub etkinliklerine eşlenir |

## 🔌 API

| Method | Path | Açıklama |
|---|---|---|
| GET | `/health` | `{"service":"live-data-service","status":"UP","version":"1.0.0"}` |
| POST | `/stream/start` | Akışı başlatır. Gövde isteğe bağlı: `{"rate": 50}` (saniyede 1-200 olay, varsayılan 25) |
| POST | `/stream/stop` | Akışı durdurur |
| GET | `/ws` | WebSocket. Mesaj: `{"timestamp":"2026-12-15T10:43:12Z","userId":141,"eventId":3,"action":"VIEW"}` |

`action`: `VIEW`, `CLICK`, `REGISTER`, `CANCEL`. Hatalar ortak biçimdedir: `{"error":"VALIDATION_ERROR","message":"..."}`.

Makine tarafından okunabilir sözleşme: [openapi.yaml](openapi.yaml)

Akış durdurulmuş başlar ve izleyen kimse yokken ilerlemez. Veri bitince başa döner. Olaylar hazır veri setinden
oynatılan bir **simülasyondur**: kullanıcı numaraları 1-1000 arasına indirgenir, zaman olarak gönderim anı yazılır.
Akışı başlatıp durdurmak `Authorization: Bearer <token>` ister. WebSocket'e yalnızca `ALLOWED_ORIGINS`'teki siteler bağlanabilir.

## 🧱 Yapı

```
cmd/main.go             ayarları okur, bileşenleri bağlar, sunucuyu başlatır
internal/live/reader.go   CSV okuma
internal/live/catalog.go  olayları gerçek etkinliklere eşleme
internal/live/streamer.go belirlenen hızda yayın
internal/live/hub.go      bağlı tarayıcılar
internal/live/routes.go   HTTP ve WebSocket adresleri
```
