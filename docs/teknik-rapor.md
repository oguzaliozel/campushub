# Registration Service – Teknik Rapor (Grup 4)

**Grup:** Muhammet Emir Uzun (mimari, GitHub), Oğuz Ali Özel (veri yönetimi, API), Mustafa Karsu (Docker, test),
Berat Yusuf Beyazıt (servisler arası iletişim)

## 1. Ne yaptık?

Registration Service, CampusHub'da öğrencilerin etkinliklere kaydolmasını sağlayan mikroservistir. Kayıt oluşturur,
listeler ve iptal eder. Etkinliğin var olup olmadığını ve kapasitesini Grup 3'ün servisine sorar.

Ayrıca altı grubun servisini tek sistemde birleştirdik:

- Auth, Club/Event ve Registration ortak bir PostgreSQL kullanıyor; her servis yalnızca kendi bölümünü görüyor.
- Bütün sistem tek komutla Docker'da kuruluyor ve tek bir HTTPS adresinden açılıyor.
- Diğer grupların kodu, sistem tek repodan kurulabilsin diye `gruplar/` klasörüne alındı. Neyin kime ait olduğu ve
  neyin değiştirildiği orada ve commit geçmişinde yazılı.

## 2. Kullandığımız teknolojiler

| Konu | Seçim |
|---|---|
| Dil | C# 12 (.NET 8) |
| Framework | ASP.NET Core |
| Veri erişimi | Entity Framework Core |
| Veritabanı | PostgreSQL (ortak kurulum), SQLite (tek başına çalıştırma) |
| Test | xUnit, GitHub Actions |
| API dokümanı | Swagger / OpenAPI |
| Çalıştırma | Docker, Docker Compose |

## 3. Mimari

İstek sırasıyla şu katmanlardan geçer:

**Controller** (isteği alır, girdiyi kontrol eder) → **Service** (iş kuralları) → **Repository** (veritabanı)

Event Service ile konuşan kod ayrı bir sınıftadır (`HttpEventClient`). `Program.cs` yalnızca ayarları okur ve
parçaları birbirine bağlar; içinde iş kuralı yoktur. Katmanlar birbirini interface üzerinden kullandığı için testlerde
gerçek Event Service yerine sahtesini takabiliyoruz. Ayrıntılı çizimler: [architecture.md](architecture.md)

**Bir kayıt isteğinde olanlar:**
1. Token kontrol edilir; kişi yalnızca kendi adına kayıt açabilir.
2. Event Service'e `GET /events/{id}` sorulur. Etkinlik yoksa 404 döner.
3. Veritabanında tek işlem (transaction) içinde "zaten kayıtlı mı" ve "yer var mı" kontrolü yapılır.
4. Kayıt eklenir ve 201 döner.

**Ortak veritabanı:** Auth, Club/Event ve Registration tek PostgreSQL'i paylaşır. Her servis kendi kullanıcısıyla
bağlanır ve yalnızca kendi schema'sını görür. Veriler tek yerdedir ama hiçbir servis başkasının tablosunu okuyamaz.

## 4. Karşılaştığımız problemler

| Problem | Çözüm |
|---|---|
| Event Service kapalıyken veya yavaşken kayıt isteği takılıyordu | En fazla 3 deneme ve toplam 4,5 saniye sınır. Süre dolunca 503 ve anlaşılır bir mesaj dönüyor |
| Son bir yer kalmışken aynı anda gelen iki istek kapasiteyi aşabilirdi | Kontrol ve ekleme tek transaction'da; PostgreSQL'de etkinliğe özel kilit. 10 eşzamanlı istekle test ettik, yalnızca 1 kayıt oluşuyor |
| Aynı kişinin iki kez kaydolması | Serviste kontrol ve veritabanında unique indeks |
| Auth'un ürettiği token'ı Gateway kabul etmiyordu | Auth, imza yöntemini anahtarın uzunluğuna göre seçiyor. Ortak anahtarı en az 64 karakter yaptık (HS512) |
| Gateway atlanarak başkası adına kayıt açılabiliyordu | Token'ı servisimizin içinde de kontrol ediyoruz |
| Club/Event Service PostgreSQL'e bağlanamıyordu | Eksik veritabanı sürücüsünü kuruluma ekledik |
| Canlı panel hep 0 gösteriyordu | Live Data `Action`, arayüz `action` yazıyordu. Alan adlarını ortak sözleşmeye göre düzelttik |
| 80 kişi aynı anda girince etkinlik listesi açılmıyordu (Grup 6'nın yük testi) | Etkinlik servisi veritabanı bağlantısını cevap hazırlanana kadar tutuyordu; istekler birbirini kilitliyordu. Bağlantı erken bırakılıyor, 500 istekte hata yok |
| Testlerde güvenlik açıkları bulundu | Kayıtta yönetici olabilme kapatıldı, girişe deneme sınırı ve gerçek çıkış eklendi, açık içeren paketler güncellendi |
| Yapay zekâ bütün etkinliklere "Diğer" diyordu | Model sunucunun işlemcisinde yaklaşık 9 saniye sürüyor, istek zaman aşımına uğruyordu. Sayı biçimini float32 yapınca yaklaşık 1,5 saniyeye indi |

**Çıkardığımız ders:** Servislerin tek tek çalışması yetmiyor. Sorunların çoğu servislerin birleştiği yerde çıktı:
alan adları, zaman aşımları, ortak anahtar. Sözleşmeyi baştan yazılı yapmak ve uçtan uca test etmek çok zaman kazandırıyor.

## 5. C# hakkında değerlendirmemiz

**Güçlü yönleri**
- Tip hataları derlemede yakalanıyor. Örneğin bir alanın adını değiştirince kullanan her yer derlenmiyor ve görünüyor.
- `async/await` ile ağ ve veritabanı beklenirken iş parçacığı boşa tutulmuyor.
- ASP.NET Core'da dependency injection, JSON, ayarlar ve Swagger desteği hazır geliyor.

**Zayıf yönleri**
- Python'a göre aynı iş için daha çok dosya ve sınıf gerekiyor.
- Küçük bir servis için bile SDK ve Docker imajı büyük.
- EF Core'un arka planda ürettiği SQL'i bilmek gerekiyor; kilitleme gibi konularda elle SQL yazdık.

**Dersin soruları**

| Soru | Cevabımız |
|---|---|
| Başka grubun diliyle fark? | Grup 3 Python kullanıyor: daha az kod, ama tip hataları çalışırken ortaya çıkıyor. Grup 6'nın Go kodunda hatalar exception yerine dönüş değeriyle geliyor |
| Static typing nasıl etkiledi? | Servis cevaplarını `record` olarak tanımladık, alanlar kod içinde belli. Ama başka servisten gelen JSON'u derleyici kontrol edemiyor; onu testlerle kontrol ettik |
| Hata yönetimi? | Exception ile. Tek bir middleware hepsini yakalayıp ortak hata biçimine çeviriyor |
| Null değerler? | Nullable reference types açık: boş olabilecek değer `?` ile yazılıyor (`EventInfo?`), derleyici kontrol etmediğimiz yerde uyarıyor |
| Paket yönetimi? | NuGet; sürümler `.csproj` dosyasında sabit |
| Concurrency? | `async/await` ve `CancellationToken`. Veri tutarlılığını ise veritabanı kilidi sağlıyor |
| Aynı servisi başka dille yazsak? | Go'yu düşünürdük: imaj küçük, açılışı hızlı, eşzamanlılık dilin içinde. Ama veritabanı, doğrulama ve Swagger için hazır araçlar C#'ta daha fazla; bu servis için C# iyi bir seçimdi |

## 6. Testler

Birim, API, eşzamanlılık ve gerçek PostgreSQL testleri her değişiklikte GitHub Actions'ta çalışıyor. Ayrı bir test
bütün sistemi kurup üye olma, giriş, etkinlik, kayıt, kontenjan, iptal, veritabanı yalıtımı, canlı akış ve 80 eşzamanlı
istekle yükü deniyor. Diğer altı servisin kendi testleri de aynı yerde çalışıyor.

Grup 6 bütün sistemi ayrıca test etti ([raporu](raporlar/grup6-tum-sistem-test-ve-guvenlik-raporu.pdf)). Bizim servis
için sonuç: kontenjan, çift kayıt, yetkisiz erişim ve veritabanı yalıtımı testleri hatasız, acil bulgu yok.

## 7. Bilinen eksikler

- Token tarayıcının yerel deposunda tutuluyor; HttpOnly çerez daha güvenli olurdu.
- Çıkış yapılan token'ların ve hatalı giriş denemelerinin listesi bellekte; servis yeniden başlayınca sıfırlanıyor.
- Giriş yapan herkes kulüp ve etkinlik ekleyebiliyor.
- Ücretsiz sunucu boşta kalınca kapanıyor.

## 8. Kim ne yaptı?

Commit geçmişine göre:

- **Muhammet Emir Uzun:** GitHub reposunu kurdu. Kayıt servisindeki hataları düzeltip testlerini yazdı. API sözleşmesini,
  mimari dokümanı ve GitHub Actions CI'ı hazırladı. Altı servisi ortak PostgreSQL ile birleştiren ilk entegrasyonu,
  uçtan uca testi ve servis içi token kontrolünü ekledi.
- **Oğuz Ali Özel:** Registration Service'in ilk kodunu ve web arayüzünü yazdı. PostgreSQL ve Render desteğini ekledi.
  Bütün sistemi tek sunucuda çalıştıran kurulumu yaptı ve siteyi yayına aldı. Altı grubun kodunu tek repoda topladı,
  birleşince çıkan hataları ve testlerde bulunan açıkları düzeltti. Gruplarla iletişimi yürüttü.
- **Mustafa Karsu:** Dockerfile ve lokal deneme için docker-compose ile sahte Event Service'i hazırladı. xUnit test
  projesini kurdu (iş mantığı, Event Service istemcisi ve API testleri). README'ye Docker ve test bölümünü yazdı.
- **Berat Yusuf Beyazıt:** Event Service çağrısına yeniden deneme (retry) mekanizmasını ekledi.

## 9. Yapay zekâ kullanımı

Entegrasyon, hata düzeltmeleri ve dokümanların bir kısmında yapay zekâ kodlama aracı (Claude Code) kullanıldı.
Bu commit'ler geçmişte "Co-Authored-By: Claude" ya da "Generated with Claude Code" notuyla görünüyor. Kararlar,
kontrol ve testler grup üyelerine aittir.
