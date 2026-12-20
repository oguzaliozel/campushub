# CampusHub

Üniversite kulüp ve etkinlik platformu. 6 grubun farklı dillerde yazdığı mikroservisler ve ortak bir
PostgreSQL, tek komutla tek sistem olarak çalışır.

```
tarayıcı ──> Caddy (HTTPS) ─┬─> Web arayüzü
                            ├─> API Gateway ─┬─> Auth ──────────┐
                            │                ├─> Club / Event ──┼─> PostgreSQL (her servise ayrı schema)
                            │                │       └─> AI     │
                            │                ├─> Registration ──┘
                            │                └─> Live Data
                            └─> Live Data (WebSocket)
```

## Servisler

| Servis | Grup | Dil | Kaynak |
|---|---|---|---|
| [Web arayüzü ve API Gateway](gruplar/web-gateway) | 1 | JavaScript / TypeScript | [sarpyuksel/campushub-web-gateway](https://github.com/sarpyuksel/campushub-web-gateway) |
| [Auth](gruplar/auth) | 2 | Java | [campushub-auth-service](https://github.com/campushub-Authentication-Service/campushub-auth-service) |
| [Club / Event](gruplar/club-event) | 3 | Python | [zeynep-baskurt/campushub-club-event-service](https://github.com/zeynep-baskurt/campushub-club-event-service) |
| Registration | 4 | C# | bu repo ([doküman](docs/registration-service.md)) |
| [AI sınıflandırma](gruplar/ai) | 5 | Python | [kaderterik/campushub-ai-service](https://github.com/kaderterik/campushub-ai-service) |
| [Live Data](gruplar/live-data) | 6 | Go | [Ikbalbegumer/campushub-live-data-service](https://github.com/Ikbalbegumer/campushub-live-data-service) |

Diğer grupların kodu [gruplar/](gruplar/README.md) klasöründedir. Kaynak repolar, alınan sürümler ve burada yapılan
değişiklikler orada yazılıdır. Grupların teknik raporları ve bütün sistemin test raporu: [docs/raporlar](docs/raporlar/README.md)

## Çalıştırma

**Tarayıcıda (GitHub Codespaces):** Code → Codespaces → Create codespace on main, sonra terminalde:

```bash
cd integration
./sunucu.sh kur
./sunucu.sh ornek     # örnek kulüp ve etkinlikler
```

Siteyi herkese açmak için `./sunucu.sh ac` çalıştırın; adresi ekrana yazar.

**Kendi sunucunuzda veya bilgisayarınızda:**

- [Tek sunucuya kurulum](docs/tek-sunucu.md)
- [Lokalde Docker ile çalıştırma](integration/README.md)

## Testler

Her değişiklikte GitHub Actions şunları çalıştırır:

- **CI:** altı servisin kendi testleri
- **Entegrasyon:** bütün sistemi kurar; kayıt, giriş, etkinlik, kontenjan, iptal, veritabanı yalıtımı ve
  güvenlik kontrollerini yapar

## Bilinen eksikler

- Giriş yapan her kullanıcı kulüp ve etkinlik ekleyebilir; rol kontrolü yoktur.
- Canlı paneldeki hareketler hazır veri setinden oynatılan bir simülasyondur.
- Canlı akış ortaktır: bir kullanıcı durdurursa herkeste durur.
- Canlı veri setinde `CANCEL` olayı yoktur, paneldeki "İptal" sayacı 0 kalır.
- Demo sistemidir; gerçek şifre ve kişisel bilgi girmeyin.

## Emeği geçenler

Bu repo, Grup 4'ün [emirruzunn/Registration_Service](https://github.com/emirruzunn/Registration_Service)
reposunun fork'udur. Registration Service ve entegrasyon: Muhammet Emir Uzun, Oğuz Ali Özel,
Mustafa Karsu, Berat Yusuf Beyazıt. Kimin neyi yazdığı commit geçmişindedir. Diğer servisler, yukarıdaki
tabloda bağlantısı verilen grupların çalışmasıdır.
