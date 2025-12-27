
# TOR Onion Web Scraper

Bu proje, Tor ağı üzerinden `.onion` servislerini tarayan, HTML içeriklerini kaydeden
ve ekran görüntülerini alan bir Go (Golang) uygulamasıdır.

## Özellikler
- Tor SOCKS5 proxy desteği
- Paralel (goroutine) tarama
- HTML içerik kaydetme
- Headless Chrome ile screenshot alma
- Loglama (scan_report.log)

## Gereksinimler
- Go 1.20+
- Tor (tor.exe)
- İnternet bağlantısı

## Kurulum
```bash
go get golang.org/x/net/proxy
go get github.com/chromedp/chromedp
```

## Kullanım
1. Tor'u çalıştır ve %100 bootstrap olmasını bekle
2. `targets.yaml` dosyasına onion adreslerini ekle
3. Programı çalıştır:

```bash
go run scraper.go
```

## Klasör Yapısı
```
outputs/
├── html/
├── screenshots/
scan_report.log
```

## Notlar
- Onion servisler yavaş cevap verebilir
- Bazı servisler güvenlik nedeniyle erişimi reddedebilir

## Lisans
Eğitim ve akademik kullanım amaçlıdır.
