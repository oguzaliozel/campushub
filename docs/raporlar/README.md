# Raporlar

| Grup | Rapor | Hazırlayan |
|---|---|---|
| 1 – Web arayüzü ve Gateway | henüz yok | |
| 2 – Auth | [Teknik rapor](grup2-auth-teknik-rapor.pdf) | Grup 2 |
| 3 – Club / Event | [Teknik rapor](grup3-club-event-teknik-rapor.pdf) | Grup 3 |
| 4 – Registration | [Teknik rapor (taslak)](../teknik-rapor.md) | Grup 4 |
| 5 – AI | [Teknik rapor](grup5-ai-teknik-rapor.pdf) | Grup 5 |
| 6 – Live Data | [Bütün sistemin test ve güvenlik raporu](grup6-tum-sistem-test-ve-guvenlik-raporu.pdf) | İrem Buğa, Zeynep Beyza Ok, İkbal Begüm Er |

Raporlar grupların kendi yazdığı hâliyle eklendi. Bazı ayrıntılar grubun kendi reposunu anlatır; ortak kurulumda
fark eden yerler:

- Grup 2 ve Grup 3 kendi veritabanlarından (PostgreSQL / SQLite) söz ediyor. Ortak kurulumda ikisi de tek
  PostgreSQL'de kendi schema'sını kullanır.
- Grup 6 raporundaki bulguların hepsi bu repoda giderildi: Grup 3'ün yoğunluktaki darboğazı ve PyJWT sürümü,
  Grup 2'nin giriş denemesi sınırı ve çıkış, Grup 5 ve sahte servis paketleri. Grup 6'nın düzeltmeleri PR #1 ile
  eklendi. Grup 1'in token'ı çerezde saklama önerisi yapılmadı.
