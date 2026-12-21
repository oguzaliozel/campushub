# Bütün CampusHub'ı tek sunucuya kurma

6 grubun servisi ve ortak PostgreSQL tek bir Ubuntu sunucusunda, tek HTTPS adresi altında çalışır.
Bütün servislerin kodu bu repodadır (`gruplar/` ve kök klasör).

```
internet ──443──> Caddy ─┬─ /api, /docs, /health ─> Gateway ─> Auth, Club/Event, Registration, Live Data
                         ├─ /ws ─────────────────> Live Data
                         └─ diğer ───────────────> Web arayüzü
```

Servislerin kendi portları internete kapalıdır; sadece sunucunun içinden erişilir.

## 1. Sunucuyu açın

- Ubuntu 24.04 LTS (x64), en az 2 CPU, 4 GB RAM, 30 GB disk
- Giriş yöntemi: SSH anahtarı
- Dışarıya açık portlar: **22** (mümkünse sadece kendi IP'nize), **80**, **443**
- Sunucuya yönlenen bir alan adı (Azure'da sanal makinenin "DNS name" ayarı yeterli)

## 2. Docker'ı kurun (sunucuda, bir kez)

[Docker'ın Ubuntu adımlarını](https://docs.docker.com/engine/install/ubuntu/) izleyin. Docker Compose 2.24.4
veya üstü gerekir (`docker compose version`). Sonra:

```bash
sudo usermod -aG docker $USER     # çıkıp tekrar bağlanın
```

4 GB RAM'de derleme sırasında bellek yetmesi için takas alanı açın:

```bash
sudo fallocate -l 4G /swapfile && sudo chmod 600 /swapfile && sudo mkswap /swapfile && sudo swapon /swapfile
echo '/swapfile none swap sw 0 0' | sudo tee -a /etc/fstab
```

## 3. Sistemi kurun

```bash
git clone https://github.com/oguzaliozel/campushub.git
cd campushub/integration
./sunucu.sh kur ALAN_ADINIZ       # https:// yazmadan
./sunucu.sh ornek                 # örnek kulüp ve etkinlikler
```

Şifreler ve `JWT_SECRET` ilk kurulumda rastgele üretilir, sunucudaki `integration/.env` dosyasında durur.
Bu dosyayı paylaşmayın.

## Sunucu yoksa: GitHub Codespaces

Demo için ücretsiz ve geçici bir seçenek. Codespace boşta kalınca durur; kalıcı bir sunucu değildir.

1. Repoda **Code → Codespaces** ile `main`'den bir codespace açın.
2. Terminalde: `cd integration && ./sunucu.sh kur && ./sunucu.sh ornek`
3. Siteyi herkese açın: `./sunucu.sh ac` (veya **Ports** sekmesinde 80 numaralı portu **Public** yapın).

GitHub'ın aktarıcısı tarayıcının gönderdiği site adresini (`Origin`) `http://localhost:80` yapar. Bu yüzden Codespaces'te
canlı verinin site kontrolü bu adresi de kabul eder ve yabancı siteleri ayırt edemez; gerçek sunucuda kontrol tam çalışır.

Codespace durup yeniden açıldığında veriler korunur; `./sunucu.sh ac` komutunu tekrar çalıştırın. Kapalı
kalan servisleri başlatır ve siteyi yeniden herkese açar. `sifirla` komutundan sonra da aynısı gerekir.

## Günlük kullanım

| Komut | Ne yapar |
|---|---|
| `./sunucu.sh durum` | Servislerin durumu |
| `./sunucu.sh log gateway` | Bir servisin son logları (`auth-service`, `club-event-service`, `registration-service`, `ai-service`, `live-data-service`, `frontend`, `caddy`) |
| `./sunucu.sh kur` | Sistemi yeniden derleyip günceller; veriler korunur |
| `./sunucu.sh test` | Uçtan uca test. Test kullanıcıları bırakır; demodan önce `sifirla` ve `ornek` çalıştırın |
| `./sunucu.sh sifirla` | Veritabanını **siler**, sistemi boş başlatır |

## Bilinen eksikler

- Giriş yapan her kullanıcı kulüp ve etkinlik ekleyebilir. Demo sistemidir; gerçek kişisel bilgi girmeyin.

## Yapay zekâ modeli

Sunucuda gerçek model çalışır: ilk kurulumda indirilir (birkaç dakika), sonra diskte kalır ve yaklaşık 2 GB
bellek kullanır. Bellek yetmezse `.env`'ye `AI_CLASSIFIER_BACKEND=fake` yazıp `./sunucu.sh kur` çalıştırın;
o zaman her etkinlik aynı kategoriyi alır.
