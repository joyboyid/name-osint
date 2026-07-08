# OSINT People Search Tool

Tool OSINT berbasis CLI (Golang) untuk mencari jejak digital seseorang di internet berdasarkan nama.

## Fitur (Fase 1)

- Pencarian berdasarkan nama (+ filter kota & perusahaan)
- Integrasi **Google Custom Search API**
- Scoring relevansi otomatis
- Output terminal table & JSON
- Arsitektur modular — mudah tambah sumber data baru

## Persyaratan

- Go 1.22+
- Google Custom Search API Key
- Google Custom Search Engine ID (CX)

## Instalasi

```bash
# Clone / masuk ke direktori project
cd osint

# Download dependensi
go mod tidy

# Build
go build -o osint ./cmd/osint

# Atau install langsung
go install ./cmd/osint
```

## Konfigurasi

### 1. Google Custom Search API

1. Buka [Google Cloud Console](https://console.cloud.google.com/)
2. Buat project baru (atau pakai yang sudah ada)
3. Aktifkan **Custom Search API**
4. Buat **API Key** di Credentials
5. Buka [Programmable Search Engine](https://programmablesearchengine.google.com/)
6. Buat search engine baru (search the entire web)
7. Catat **Search Engine ID** (CX)

### 2. Set API Keys

**Opsi A — Environment variables:**

```bash
export GOOGLE_API_KEY="AIzaSy..."
export GOOGLE_CX="your-search-engine-id"
```

**Opsi B — File `.env`:**

```bash
cp .env.example .env
# Edit .env, isi GOOGLE_API_KEY dan GOOGLE_CX
```

**Opsi C — File `config.yaml`:**

```bash
cp config.example.yaml config.yaml
# Edit config.yaml, isi api_key dan cx di bagian sources.google
```

### 3. Validasi

```bash
./osint config validate
```

## Penggunaan

```bash
# Pencarian dasar
./osint search "Budi Santoso"

# Dengan filter
./osint search "Budi Santoso" --city Jakarta
./osint search "Budi Santoso" --city Jakarta --company "PT ABC"

# Output JSON
./osint search "Budi Santoso" --format json

# Lihat sumber data
./osint sources
```

Lihat [howtouse.txt](howtouse.txt) untuk panduan lengkap.

## Struktur Project

```
osint/
├── cmd/osint/              # Entry point
├── internal/
│   ├── cli/                # Command-line interface
│   ├── config/             # Konfigurasi
│   ├── models/             # Data models
│   ├── search/             # Orchestrator, scorer, dedup
│   ├── sources/            # Adapter sumber data
│   │   └── google/         # Google Custom Search
│   └── output/             # Format output
├── config.example.yaml
├── .env.example
└── README.md
```

## Scoring

Setiap hasil mendapat skor relevansi (0.0–1.0):

| Kriteria | Bobot |
|----------|-------|
| Nama cocok di judul | +0.40 |
| Nama cocok di snippet | +0.20 |
| Kota cocok | +0.15 |
| Perusahaan cocok | +0.15 |
| Platform profesional (LinkedIn, GitHub) | +0.10 |
| Platform berita | +0.05 |

Hasil dengan skor di bawah threshold ditandai **low confidence**.

## Roadmap

- [x] Fase 1: CLI + Google CSE + table output
- [ ] Fase 2: RSS media Indonesia + DuckDuckGo fallback
- [ ] Fase 3: SearXNG + Maigret integration
- [ ] Fase 4: CSV export + Hunter.io enrichment

## Disclaimer

Tool ini hanya mengumpulkan data **publik** yang terindex di internet. Gunakan secara etis dan patuhi hukum yang berlaku (UU PDP Indonesia, GDPR, dll.). Jangan gunakan untuk stalking atau aktivitas ilegal.

## Lisensi

MIT