# OSINT People Search Tool

Tool OSINT berbasis CLI (Golang) untuk mencari jejak digital seseorang di internet berdasarkan nama.

## Fitur

- Pencarian berdasarkan nama (+ filter kota & perusahaan)
- **Serper.dev** — Google Search API (disarankan)
- **RSS media Indonesia** — Kompas, Detik, CNN Indonesia, Tribun, Tempo, Antara
- **DuckDuckGo** — fallback tanpa API key
- **LHKPN KPK** — laporan harta kekayaan pejabat negara
- **KPK Lookup** — LHKPN + putusan MA + berita kasus
- **Statistik KPK** — data agregat penindakan, LHKPN, gratifikasi
- **Putusan MA** — vonis & nomor perkara Mahkamah Agung
- **SearXNG** — meta-search tanpa API key (backup Serper)
- **Maigret** — username enumeration di 3000+ platform
- **Google Custom Search** — opsional
- Scoring relevansi otomatis
- Output terminal table & JSON
- Arsitektur modular — mudah tambah sumber data baru

## Persyaratan

- Go 1.22+
- API key Serper (disarankan) — atau cukup RSS + DuckDuckGo tanpa API key

## Instalasi

```bash
cd osint
go mod tidy
go build -o osint ./cmd/osint
```

## Konfigurasi

### Opsi A — Serper.dev (disarankan)

1. Daftar di [serper.dev](https://serper.dev/signup)
2. Salin API key
3. Set di `.env`:

```bash
cp .env.example .env
# Edit .env:
SERPER_API_KEY=your-key-here
```

### Opsi B — Tanpa API key

RSS dan DuckDuckGo aktif secara default — tool tetap bisa jalan tanpa API key, tapi hasil lebih terbatas.

### Opsi C — Google Custom Search (opsional)

Aktifkan di `config.yaml` (`sources.google.enabled: true`) lalu set `GOOGLE_API_KEY` dan `GOOGLE_CX`.

### Validasi

```bash
./osint config validate
./osint sources
```

## Penggunaan

```bash
./osint search "Budi Santoso"
./osint search "Budi Santoso" --city Jakarta
./osint search "Budi Santoso" --city Jakarta --company "PT ABC"
./osint search "Budi Santoso" --format json

# Cek harta kekayaan pejabat (LHKPN)
./osint lhkpn "Prabowo Subianto"
./osint lhkpn "Anies Baswedan" --company "DKI Jakarta"

# Investigasi KPK lengkap (LHKPN + putusan MA + berita kasus)
./osint kpk "Prabowo Subianto"
./osint kpk "Setya Novanto" --format json

# Statistik agregat KPK
./osint kpk-stats

# Putusan Mahkamah Agung
./osint putusan "Setya Novanto"

# Username enumeration (Maigret)
./osint username torvalds
./osint username handle123 --top-sites 50 --format json
```

Lihat [howtouse.txt](howtouse.txt) atau [howto.txt](howto.txt) untuk panduan lengkap.

## Sumber Data

| Sumber | API Key | Fungsi |
|--------|---------|--------|
| Serper | `SERPER_API_KEY` | Pencarian web umum (LinkedIn, profil, dll.) |
| RSS | Tidak perlu | Berita media Indonesia |
| DuckDuckGo | Tidak perlu | Fallback pencarian web |
| LHKPN KPK | Tidak perlu | Harta kekayaan pejabat (via Kawalharta) |
| KPK | Tidak perlu | LHKPN + putusan MA + berita kpk.go.id |
| Putusan MA | Serper (fallback) | Vonis & nomor perkara MA |
| Statistik KPK | Tidak perlu | Dashboard agregat kpk.go.id |
| SearXNG | Tidak perlu* | Meta-search (set `SEARXNG_INSTANCE` untuk instance sendiri) |
| Maigret | Tidak perlu** | Username di 3000+ situs (`pipx install maigret`) |
| Google CSE | `GOOGLE_API_KEY` + `GOOGLE_CX` | Alternatif Serper |

\* SearXNG: instance publik sering rate-limit — disarankan self-host atau set `SEARXNG_INSTANCE`.

\** Maigret: butuh binary `maigret` di PATH (`pipx install maigret`).

> **Catatan KPK:** [DAFTAR-API-LOKAL-INDONESIA](https://github.com/farizdotid/DAFTAR-API-LOKAL-INDONESIA) tidak memiliki API KPK resmi (hanya [issue #29](https://github.com/farizdotid/DAFTAR-API-LOKAL-INDONESIA/issues/29) yang ditutup). Tool memakai sumber resmi: e-LHKPN via Kawalharta + pencarian berita kpk.go.id.

## Struktur Project

```
osint/
├── cmd/osint/
├── internal/
│   ├── cli/
│   ├── config/
│   ├── models/
│   ├── search/
│   ├── sources/
│   │   ├── serper/
│   │   ├── google/
│   │   ├── rss/
│   │   └── duckduckgo/
│   └── output/
├── config.example.yaml
├── .env.example
└── README.md
```

## Roadmap

- [x] Fase 1: CLI + Serper/Google + table output
- [x] Fase 2: RSS + DuckDuckGo + LHKPN/KPK + Putusan MA + Statistik KPK
- [x] Fase 3: SearXNG + Maigret (username enumeration)
- [ ] Fase 4: CSV export + Hunter.io enrichment

**Status saat ini: Fase 3 selesai** — berikutnya Fase 4.

## Disclaimer

Tool ini hanya mengumpulkan data **publik** yang terindex di internet. Gunakan secara etis dan patuhi hukum yang berlaku (UU PDP Indonesia, GDPR, dll.).

## Lisensi

MIT