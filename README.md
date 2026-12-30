# Electronic Medical Record (EMR) Doctor Service 🏥

[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![Architecture](https://img.shields.io/badge/Architecture-Clean%20Architecture-blue?style=flat)](#-architecture--design-principles)
[![Database](https://img.shields.io/badge/Database-MySQL%20%7C%20MariaDB-4479A1?style=flat&logo=mysql)](https://www.mysql.com/)
[![Security](https://img.shields.io/badge/Security-AES--256--GCM%20URL%20Obfuscation-green?style=flat)](#-security--data-protection)
[![API Documentation](https://img.shields.io/badge/API%20Docs-Scalar%20%26%20OpenAPI%203.1-orange?style=flat)](#-interactive-api-documentation-scalar-ui)
[![Observability](https://img.shields.io/badge/Observability-Grafana%20%7C%20Loki%20%7C%20Promtail-F46800?style=flat&logo=grafana)](#-observability--monitoring)

A high-performance, enterprise-grade backend REST API service engineered for the **Doctor & Clinical Electronic Medical Record (EMR / RME)** ecosystem. Developed as a modern Go re-architecture for **SIMRS Khanza**—one of the most widely adopted open-source Hospital Information Management Systems in Indonesia.

Built entirely with the **Go Standard Library (`net/http`)**, this service transitions legacy desktop/PHP hospital workflows into a cloud-ready, stateless, and high-throughput microservice adhering strictly to **Clean Architecture**, **AES-256-GCM URL Obfuscation**, rigorous **clinical boundary validations**, and embedded **OpenAPI 3.1 & Scalar API Reference**.

---

## 💡 Background & Motivation

**SIMRS Khanza** is a foundational open-source Hospital Management Information System widely deployed across thousands of hospitals, public health centers (*Puskesmas*), and clinics in Indonesia. Historically, clinical examinations were bound to desktop client architectures (Java Swing) or legacy web interfaces (PHP).

This service decouples the mission-critical **Doctor Clinical Workflow** into an independent, scalable RESTful microservice:
- **Zero Framework Overhead**: Utilizes Go 1.25+ standard routing (`http.ServeMux`), delivering sub-millisecond response latencies and minimal memory footprint.
- **Healthcare Privacy by Design**: Protects sensitive internal medical record numbers (`no_rawat`, `no_rkm_medis`, and composite keys) against Insecure Direct Object References (IDOR) using symmetric **AES-256-GCM URL-safe Base64 token obfuscation** in public URLs.
- **Strict Clinical Integrity**: Implements automated medical validation guards (SOAP consistency, physiological ranges, SATUSEHAT Kemenkes 24h post-service outpatient / 48h post-discharge inpatient locks, DPJP + internal referral horizontal authorization, and dispensing/analytical lifecycle locks).
- **Turnkey Observability**: Built-in structured JSON logging integrated seamlessly with a pre-provisioned **Grafana Loki & Promtail** monitoring stack.

---

## 🌟 Clinical Domain Modules

The service models the complete outpatient, inpatient, and diagnostic workflow for attending physicians:

```mermaid
flowchart LR
    A["Doctor Auth (JWT)"] --> B["Patient Queue (Ralan / Ranap)"]
    B --> C["Clinical Assessment & SOAP"]
    C --> D["ICD-10 / ICD-9-CM Coding"]
    C --> E["E-Prescriptions"]
    C --> F["Diagnostic Orders (Lab & Rad)"]
    C --> G["Internal Horizontal Referral"]
    C --> H["Medical Discharge Summary"]
```

### 1. 🔐 Authentication & Medical Authorization (`internal/auth`)
- **Khanza Credential Verification**: Secure password authentication against legacy Khanza database tables using AES-128-ECB decryption.
- **Stateless JWT Sessions**: HMAC-SHA256 signed bearer tokens with configurable session duration and doctor identity claims (`kode_dokter`).
- **Doctor Ownership & Horizontal Authorization Isolation**: Enforces `CekAksesKunjungan` (DPJP + internal referral consultants) across Outpatient (*Ralan*) modules (`pemeriksaan`, `penilaianmedis`, `resumepasien`, `diagnosa`, `resep`, `laboratorium`, `radiologi`, `rawatjalan`, `rujukaninternal`), and `CekAksesKunjunganRanap` (`dpjp_ranap` + `reg_periksa`) on Inpatient (*Ranap*) `diagnosa` (mutations & `SimulasiEklaim`), `penilaianmedis` (Ranap & RanapKandungan), and `resumepasien` (Ranap)—while Inpatient `pemeriksaan`, `resep`, `laboratorium`, and `radiologi` enforce authoring-doctor ownership isolation on Update/Delete.

### 2. 📋 Outpatient & Doctor Queue Management (`internal/rawatjalan`)
- **Real-Time Patient Queues**: Filter outpatient visits by examination status (`Belum`, `Sudah`, `Batal`, `Berkas Diterima`, etc.), insurance/payer (`BPJS`, private, cash), visit status (`Ralan`, `Ranap`), and referral type.
- **Dynamic Search & Pagination**: Multi-column sorting (`waktu_registrasi`, `nama_pasien`), date-range filtering, and full-text keyword indexing across patient names, medical record numbers, and encounter IDs.
- **Comprehensive Visit Details**: Enriched encounter profiles including clinical triage and insurance metadata.

### 3. 🛏️ Inpatient Bed & Ward Tracking (`internal/rawatinap`)
- **Active Occupancy Detection**: Evaluates active bed occupancy (`kamar_inap`) by tracking discharge timestamps and checkout flags.
- **Encounter State Validation**: Automatically prevents accidental outpatient orders on active inpatients and enforces bed state rules.

### 4. 🩺 Clinical Examinations — SOAP & Vital Signs (`internal/pemeriksaan`)
- **Structured SOAP Documentation**: Standardized Subjective, Objective, Assessment, and Plan workflow.
- **Physiological Range & Neurological Validations**:
  - Systolic & Diastolic Blood Pressure thresholds.
  - Temperature, Heart Rate, Respiratory Rate, and SpO2 ranges.
  - Neurological Consciousness Scales: **GCS** (Glasgow Coma Scale) and **AVPU** (*Compos Mentis, Somnolence, Sopor, Coma, Alert, Confusion, Voice, Pain, Unresponsive*).
- **Longitudinal History**: Retrieve chronological cross-visit medical records (`id_pasien`) or encounter-specific records (`id_kunjungan`).
- **SATUSEHAT Kemenkes Medical Compliance Lock**: Clinical notes are locked against modification or deletion after **24 hours (1×24h)** post-service for Outpatient (*Ralan*, `MAX_EDIT_REKAM_MEDIS_RALAN_JAM=24`, tiered anchor `detail_pemberian_obat` -> `pemeriksaan_ralan` -> `reg_periksa` `+24 jam`) and **48 hours (2×24h)** post-discharge for Inpatient (*Ranap*, `MAX_EDIT_REKAM_MEDIS_RANAP_JAM=48`), conforming to SATUSEHAT Kemenkes medical record retention and audit policies.

### 5. 📋 Initial Medical Assessments (`internal/penilaianmedis`)
Specialized initial clinical evaluations tailored to 5 clinical units and medical specialties:
- **Outpatient General** (*Ralan Umum*)
- **Outpatient Obstetrics & Gynecology** (*Ralan Kandungan*)
- **Emergency Department** (*IGD - Instalasi Gawat Darurat*)
- **Inpatient General** (*Ranap Umum*)
- **Inpatient Obstetrics & Gynecology** (*Ranap Kandungan / Kebidanan*)

### 6. 🏷️ Diagnosis, Procedures Coding & E-Klaim Simulation (`internal/diagnosa`)
- **ICD-10 Clinical Coding**: Record confirmed disease classifications with primary vs. secondary diagnosis hierarchy and atomic priority reordering.
- **ICD-9-CM Procedures**: Track surgical, clinical, and diagnostic procedures performed during the visit.
- **INA-CBG / E-Klaim Simulation**: Run grouper tariff simulations via encrypted AES-256-CBC + HMAC-SHA256 E-Klaim Web Service integration (`internal/pkg/eklaim`).

### 7. 💊 Electronic Prescriptions (`internal/resep` & `internal/obat`)
- **Prescription Types**: Doctor order entry supporting both non-compound (standard medications) and compound (*racikan*) preparations with variable formulas.
- **Dosage & Administration Rules**: Standardized administration rules, frequencies, and dispensing instructions.
- **Depot Inventory Awareness**: Real-time aggregated multi-batch stock and formulary lookup scoped to configured pharmacy depots (`KODE_DEPO_FARMASI`).
- **Dispensing & BPJS Bridging Lifecycle Lock**: Prescriptions validated (`tgl_perawatan`) or handed over (`tgl_penyerahan`) by pharmacy—or already bridged to BPJS Apotek Online (`bridging_resep_apotek_bpjs`)—are atomically locked against doctor modification (`PUT`) or deletion (`DELETE`).

### 8. 🧪 Diagnostic Laboratory Investigations (`internal/laboratorium` & `internal/tindakan`)
- **Multi-Discipline Support**:
  - **PK** (Clinical Pathology / *Patologi Klinik*)
  - **PA** (Anatomic Pathology / *Patologi Anatomi*)
  - **MB** (Microbiology / *Mikrobiologi*)
- **Sub-Template Result Reporting**: Detailed multi-parameter test item breakdowns and critical values.
- **Analytical Process Lock**: Laboratory orders with collected specimens (`tgl_sampel`) or verified results (`tgl_hasil`) are locked from doctor cancellation.

### 9. 🩻 Diagnostic Radiology & Imaging (`internal/radiologi`)
- **Imaging Orders & Results**: Support for X-Ray, CT Scan, MRI, and Ultrasound investigations.
- **Radiologist Expertise**: Structured reporting and findings by consulting radiologists.
- **PACS & DICOM Linkage**: Seamless integration with digital PACS servers and external image viewers.

### 10. 🔄 Internal Horizontal Referrals (`internal/rujukaninternal`)
- **Cross-Clinic Consultations**: Refer patients horizontally to other polyclinics or specialist doctors within the same encounter without requiring a secondary registration counter visit.

### 11. 📑 Medical Discharge Summaries (`internal/resumepasien`)
- **Discharge Documentation**: Comprehensive clinical summaries for Outpatient (*Ralan*) and Inpatient (*Ranap*) encounters.
- **Clinical Reconciliation**: Discharge conditions, follow-up instructions, physical findings at discharge, and medication summaries.

### 12. 📁 Universal Digital Records Streamer (`internal/berkasdigital`)
- **Secure Reverse-Proxy Streamer**: Securely serves scanned medical records, external referral letters, ECG tracings, and legacy documents without exposing internal file storage topology.

---

## 🏛️ Architecture & Design Principles

The service strictly adheres to **Clean Architecture** patterns, ensuring high maintainability, testability, and decoupled concerns:

```text
HTTP Request (Client)
       │
       ▼
┌────────────────────────────────────────────────────────┐
│  Middleware Pipeline                                   │
│  - Request ID Tracing                                  │
│  - Structured Access Logging (PII Query Redaction)     │
│  - CORS (Cross-Origin Resource Sharing)                │
│  - Production IP Whitelist (ALLOWED_IPS / CIDR)        │
│  - Two-Layer Login Rate Limiting (IP + IP:Username)    │
│  - JWT Bearer / Constant-Time Service API Key Auth     │
│  - Context Timeout (30s Default / 65s E-Klaim)         │
└───────────────────────┬────────────────────────────────┘
                        │
                        ▼
┌────────────────────────────────────────────────────────┐
│  Handler Layer (internal/<domain>/handler*.go)         │
│  - Bounded JSON Decoding (http.MaxBytesReader)         │
│  - URL Obfuscation: AES-256-GCM Decryption (URL -> DB) │
│  - Sanitize() -> Validate() -> Parent NoRawat Check    │
│  - Response AES-256-GCM Encryption (DB -> URL)         │
│  - Standardized JSON Envelope Formatting               │
└───────────────────────┬────────────────────────────────┘
                        │
                        ▼
┌────────────────────────────────────────────────────────┐
│  Service Layer (internal/<domain>/service*.go)         │
│  - Pure Domain & Business Logic                        │
│  - SATUSEHAT Temporal Rules (24h Ralan / 48h Ranap)    │
│  - Horizontal Authorization (DPJP & Internal Referral) │
│  - Cross-Package Service Invocations                   │
│  - Zero Cryptographic / HTTP dependencies              │
└───────────────────────┬────────────────────────────────┘
                        │
                        ▼
┌────────────────────────────────────────────────────────┐
│  Repository Layer (internal/<domain>/repository*.go)   │
│  - Parameterized SQL Queries (SIMRS Khanza Database)   │
│  - Atomic Transactions & Post-Commit SQL Audit Tracker │
│  - Zero Intermediary Structs (Scans directly to Model) │
└───────────────────────┬────────────────────────────────┘
                        │
                        ▼
       Database (MySQL / MariaDB 'sik')
```

### Key Engineering Standards
1. **Composition Over Repetition**: Clinical models share standardized medical blocks (vitals, consultation headers) using **Go Struct Embedding** (`model_common.go`).
2. **Zero Redundant Code**: Handler layers verify parent entity integrity (`idComposite.NoRawat != noRawatURL`) to prevent multi-tab state pollution, while state validations remain isolated within the Service layer.
3. **Strict Separation of Mutation & Validation**:
   - `Sanitize()`: Pure data trimming and format normalization. Never returns an error.
   - `Validate()`: Read-only evaluation of clinical boundaries. Never mutates struct fields.
4. **Cross-Package Service Boundary**: Modules interact with other domains strictly via **Service-to-Service** calls; cross-domain repository injection is strictly forbidden.

---

## 🛡️ Security & Data Protection

| Security Mechanism | Implementation Details |
| :--- | :--- |
| **URL Token Obfuscation** | Symmetrically encrypts database primary keys (`no_rawat`, `no_rkm_medis`, composite keys) into tamper-proof **URL-safe Base64 AES-256-GCM** tokens (`base64.RawURLEncoding`). Eliminates IDOR and sequential harvesting vulnerabilities. |
| **Authentication & Horizontal Authorization** | HMAC-SHA256 JWT tokens enforcing `RoleDokter` with non-empty `kode_dokter`, constant-time `X-API-Key` validation for M2M endpoints, `CekAksesKunjungan` (DPJP + internal referral) on Outpatient (*Ralan*) modules (`pemeriksaan`, `penilaianmedis`, `resumepasien`, `diagnosa`, `resep`, `laboratorium`, `radiologi`, `rawatjalan`, `rujukaninternal`), `CekAksesKunjunganRanap` (`dpjp_ranap` + `reg_periksa`) on Inpatient (*Ranap*) `diagnosa` (mutations & `SimulasiEklaim`), `penilaianmedis` (Ranap & RanapKandungan), and `resumepasien` (Ranap), plus authoring-doctor ownership isolation on Update/Delete for Inpatient `pemeriksaan`, `resep`, `laboratorium`, and `radiologi`. |
| **Two-Layer Brute-Force Rate Limiting** | Two-layer sliding-window rate limiter protecting login endpoints: aggregate per-IP limit and case-insensitive per-`(IP, username)` limit, backed by bounded in-memory buckets (`maxEntries = 10000`) and trusted-proxy-aware IP extraction (`TRUSTED_PROXIES`). |
| **Production IP Whitelisting** | Automatically enforced when `APP_ENV=production` via `ALLOWED_IPS` (IP/CIDR allowlist) and `TRUSTED_PROXIES`, while `/docs*` routes are automatically disabled in production mode. |
| **PII Log Redaction** | Structured JSON access logs automatically redact sensitive query parameters (`keyword`, `nik`, `no_ktp`, `no_rkm_medis`, `nama` -> `[REDACTED]`) and never log raw HTTP request bodies. |
| **Resiliency, Timeouts & Payload Guards** | 30-second default context timeout (65 seconds for E-Klaim simulation) and `http.MaxBytesReader` JSON body size limits (`413 Payload Too Large`) to prevent memory and connection pool exhaustion. |
| **SATUSEHAT Medical Integrity Guard** | SATUSEHAT Kemenkes edit windows: **24 hours (1×24h)** post-service for Outpatient (*Ralan*, tiered anchor `detail_pemberian_obat` -> `pemeriksaan_ralan` -> `reg_periksa` `+24 jam`) and **48 hours (2×24h)** post-discharge for Inpatient (*Ranap*); analytical & cashier locks on lab/radiology orders; pharmacy dispensing & BPJS Apotek Online bridging locks (`bridging_resep_apotek_bpjs`) on e-prescriptions. |

---

## 📊 Observability & Monitoring

The service includes an enterprise-ready logging and observability architecture configured via Docker Compose:

- **Structured JSON Logging**: Every request, database query latency, and domain error is logged as structured JSON tagged with correlation IDs (`request_id`).
- **Promtail**: Seamlessly collects and ships application log streams from `./logs/app.log` to Loki.
- **Grafana Loki**: High-scale log aggregation engine.
- **Grafana**: Pre-provisioned dashboards configured out-of-the-box (`monitoring/grafana/dashboards/erm_dokter_dashboard.json`).

```bash
# Launch the complete observability stack
docker compose -f docker-compose.monitoring.yml up -d
```
Access Grafana at [http://localhost:3000](http://localhost:3000) (Default: `admin` / `admin`).

---

## 📁 Repository Directory Structure

```text
erm-dokter/
├── cmd/
│   └── api/
│       └── main.go                         # Service entrypoint & graceful shutdown
├── internal/
│   ├── auth/                               # Doctor authentication & JWT generation
│   ├── berkasdigital/                      # Universal digital record reverse proxy
│   ├── config/                             # Environment configuration loader
│   ├── di/                                 # Dependency Injection container
│   ├── diagnosa/                           # ICD-10 & ICD-9-CM diagnosis & procedures
│   ├── docs/                               # Scalar UI & OpenAPI 3.1 YAML handlers
│   ├── health/                             # Health check probe (GET /health)
│   ├── laboratorium/                       # Lab orders & results (PK, PA, MB)
│   ├── master/                             # Reference catalogs (Payers, Depots, Clinics)
│   ├── middleware/                         # Auth, CORS, IP Whitelist, 2-Layer Rate Limit, PII-Redacted Logging, Timeout, Tracing
│   ├── obat/                               # Medication master & aggregated depot stock search
│   ├── pasien/                             # Patient demographics & encounter timelines
│   ├── pemeriksaan/                        # SOAP, Vital signs, GCS/AVPU & SATUSEHAT edit lock
│   ├── penilaianmedis/                     # Initial assessments (Ralan Umum/Kandungan, IGD, Ranap Umum/Kandungan)
│   ├── pkg/                                # Core shared infrastructure:
│   │   ├── crypto/                         # URL-safe Base64 AES-256-GCM obfuscation & AES-128 Khanza
│   │   ├── database/                       # MySQL pool, optimistic order generator & post-commit SQL tracker (tracker_driver, tracker_hook)
│   │   ├── eklaim/                         # INA-CBG / E-Klaim grouper client & AES-256-CBC + HMAC-SHA256 crypto
│   │   ├── logger/                         # Structured JSON logger
│   │   ├── response/                       # Standardized JSON response envelope
│   │   └── token/                          # JWT claim generator & validator
│   ├── radiologi/                          # Radiology orders, expertise & PACS viewer
│   ├── rawatinap/                          # Inpatient bed tracking & checkout status
│   ├── rawatjalan/                         # Outpatient queue, filters & visit details
│   ├── resep/                              # E-Prescriptions (Non-racikan & Racikan)
│   ├── resumepasien/                       # Outpatient & Inpatient discharge summaries
│   ├── routes/                             # Centralized HTTP ServeMux route registry
│   ├── rujukaninternal/                    # Cross-polyclinic horizontal referrals
│   ├── shared/                             # Custom app errors, pagination & status enums
│   └── tindakan/                           # Medical procedures & laboratory tariff master
├── monitoring/                             # Observability provisioning:
│   ├── grafana/                            # Grafana datasources & dashboard definitions
│   ├── loki-config.yml                     # Loki log ingestion configuration
│   └── promtail-config.yml                 # Promtail log shipping configuration
├── docker-compose.monitoring.yml           # Grafana + Loki + Promtail orchestration
├── .air.toml                               # Air live-reload configuration
├── .env.example                            # Environment variable template
├── Makefile                                # Build and run automation shortcuts
├── go.mod                                  # Go module definitions
└── go.sum                                  # Dependency checksums
```

---

## ⚙️ Getting Started

### Prerequisites
- **Go**: Version 1.25 or higher
- **Database**: MySQL 5.7+ / 8.0+ or MariaDB 10.3+ with SIMRS Khanza schema (`sik`)
- **Docker & Docker Compose** *(Optional, for Grafana/Loki monitoring)*
- **Air** *(Optional, for live reload)*: `go install github.com/air-verse/air@latest`

### 1. Clone & Configure Environment
```bash
git clone https://github.com/khoirirrosikin/erm-dokter.git
cd erm-dokter
cp .env.example .env
```

Configure your environment variables in `.env` (example dummy values below—never commit real credentials or secrets):
```env
APP_ENV=development
APP_PORT=8082
APP_NAME=erm-dokter

# Production IP Whitelist & Trusted Reverse Proxies (comma-separated IP/CIDR)
ALLOWED_IPS=127.0.0.1,192.168.1.0/24
TRUSTED_PROXIES=127.0.0.1

DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=khanza_user
DB_PASSWORD=your_secure_password
DB_NAME=sik

JWT_SECRET=your_super_secret_jwt_key_here
USER_KEY=your_khanza_user_aes_key
PASSWORD_KEY=your_khanza_password_aes_key
ENCRYPTION_KEY=32_character_aes_encryption_key_!
SERVICE_API_KEY=your_m2m_service_api_key

CORS_ORIGIN=*

# SATUSEHAT Kemenkes Medical Record Edit Windows (hours)
MAX_EDIT_REKAM_MEDIS_RALAN_JAM=24
MAX_EDIT_REKAM_MEDIS_RANAP_JAM=48
MAX_EDIT_REKAM_MEDIS_JAM=48

# Billing Lock & Pharmacy Depots (comma-separated codes)
KODE_PENJAMIN_KUNCI_BAYAR=BPJ
KODE_DEPO_FARMASI=DPHD,DPIGD,DPOK,DPRI,DPRJ,GDF

# Digital Medical Records Storage & Lab Document Codes
URL_BERKAS_DIGITAL=http://127.0.0.1/webapps/berkasrawat
KODE_BERKAS_LAB_PK=001
KODE_BERKAS_LAB_PA=002
KODE_BERKAS_LAB_MB=003

# Login Brute-Force Rate Limiting
LOGIN_RATE_LIMIT_ENABLED=true
LOGIN_RATE_LIMIT_RATE=10
LOGIN_RATE_LIMIT_WINDOW_MINUTES=1

# INA-CBG / E-Klaim Simulation Integration (Optional)
EKLAIM_KODE_RS=0000000
EKLAIM_BASE_URL=http://127.0.0.1/E-Klaim/ws.php
EKLAIM_ENCRYPTION_KEY=64_hex_character_eklaim_encryption_key_placeholder
EKLAIM_KODE_TARIF=BP
EKLAIM_NIK_CODER=1234567890123456

# Outpatient Queue Calling Integration (Optional)
URL_ANTREAN_POLI=http://127.0.0.1/antrean/panggil

LOG_FORMAT=json
LOG_LEVEL=info
LOG_FILE_PATH=logs/app.log
```

### 2. Download Dependencies
```bash
go mod tidy
```

### 3. Run the Service

- **Using Live Reload (Recommended for Development)**:
  ```bash
  air
  ```
- **Using Makefile**:
  ```bash
  make run
  ```
- **Using Native Go Toolchain**:
  ```bash
  go run cmd/api/main.go
  ```

The server initializes at `http://localhost:8082`.

---

## 📖 Interactive API Documentation (Scalar UI)

The **OpenAPI 3.1.0 specification** (`base.yaml` + `modules/*.yaml`) is embedded directly into the Go application binary via `embed.FS` and served from `/docs/openapi.yaml`, while the interactive **Scalar API Reference UI** assets are loaded via CDN (`https://cdn.jsdelivr.net/npm/@scalar/api-reference`). Documentation routes are automatically disabled when `APP_ENV=production`.

- **Scalar API Reference UI**: [http://localhost:8082/docs](http://localhost:8082/docs)
- **OpenAPI 3.1.0 Specification YAML**: [http://localhost:8082/docs/openapi.yaml](http://localhost:8082/docs/openapi.yaml)

### Standardized Response Envelope
All API endpoints return a predictable, standardized JSON envelope matching `internal/docs/base.yaml` and `internal/shared/model.go`:

#### Success Response with Pagination Meta
```json
{
  "success": true,
  "message": "Berhasil mengambil daftar antrean dokter",
  "data": [
    {
      "id": "xK9mP2vQ8nL4rT7w...",
      "id_pasien": "bY4dE8aP9cM2kW5z...",
      "no_rawat": "2026/09/21/000001",
      "nama_pasien": "CONTOH PASIEN",
      "tanggal_registrasi": "2026-09-21",
      "jam_registrasi": "08:30:00",
      "status_lanjut": "Ralan",
      "nama_penjamin": "BPJS KESEHATAN"
    }
  ],
  "meta": {
    "total_records": 48,
    "total_pages": 3,
    "current_page": 1,
    "per_page": 20
  }
}
```

#### Standardized Validation Error Response
```json
{
  "success": false,
  "message": "Validasi gagal",
  "error": {
    "tensi": "Tensi diastolik harus dalam rentang 40 - 150 mmHg"
  }
}
```

---

## 🧪 Testing & Verification

Unit test coverage verifies domain logic, input sanitization, medical boundary ranges, and AES token obfuscation without touching production databases:

```bash
# Execute full unit test suite
go test -v ./...

# Run tests with race condition detector
go test -race ./...
```

---

## 📄 License

This project is released under the **MIT License**. Engineered for hospital modernization, interoperability, and high-reliability clinical healthcare workflows.
