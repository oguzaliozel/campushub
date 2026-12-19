# Diğer grupların servisleri

Bu klasördeki kod, aşağıdaki grupların çalışmasıdır. Sistem tek repodan kurulabilsin diye kendi GitHub repolarından
kopyalandı. Önce değiştirilmeden eklendi, sonra eksikler bu repoda tamamlandı. Nelerin değiştiği commit geçmişinde görülür.

| Klasör | Grup | Kaynak | Alınan sürüm |
|---|---|---|---|
| `web-gateway/` | 1 | [sarpyuksel/campushub-web-gateway](https://github.com/sarpyuksel/campushub-web-gateway) | `ee53a93` |
| `auth/` | 2 | [campushub-auth-service](https://github.com/campushub-Authentication-Service/campushub-auth-service) | `6f92f0a` |
| `club-event/` | 3 | [zeynep-baskurt/campushub-club-event-service](https://github.com/zeynep-baskurt/campushub-club-event-service) | `5737b41` |
| `ai/` | 5 | [kaderterik/campushub-ai-service](https://github.com/kaderterik/campushub-ai-service) | `22893b9`, güvenlik güncellemesi `290a54a` |
| `live-data/` | 6 | [Ikbalbegumer/campushub-live-data-service](https://github.com/Ikbalbegumer/campushub-live-data-service) | `afc21a6` |

Grup 4'ün Registration Service'i bu reponun kökündedir.

## Bu repoda yapılan değişiklikler

| Servis | Değişiklik |
|---|---|
| Auth | Kayıtta rol seçilemiyor; `/users/{id}` token istiyor; README'de anlatılan `/auth/validate`, en az 6 karakter şifre ve küçük harf e-posta eklendi; JWT anahtarının herkese açık varsayılanı kaldırıldı; hatalı giriş denemelerine sınır eklendi; testler yazıldı |
| Club/Event | PostgreSQL desteği (`psycopg2`, `postgres://` adresleri); kulüp ve etkinlik eklemek token istiyor; yoğunlukta bağlantı kilitlenmesi giderildi; açık içeren paketler güncellendi; testler |
| AI | Model float32 ile çalışıyor: Codespaces'te bir sınıflandırma yaklaşık 9 saniyeden 1,5 saniyeye indi. Paket sürümleri ve Dockerfile Grup 5'in kendi güvenlik güncellemesinden alındı |
| Live Data | Yayın kodu yeniden yazıldı: arayüzle aynı alan adları, başlat/durdur, ortak `/health`, kilitli istemci listesi, veri bitince başa dönme. Olaylar gerçek CampusHub etkinliklerine eşleniyor. Testler ve OpenAPI eklendi. Veri seti ve dönüştürücü Grup 6'nındır |
| Web/Gateway | Gateway testleri ve README; çıkış yapınca token'ın iptali; canlı panelde açıklama ve "En çok ilgi gören etkinlikler" |
