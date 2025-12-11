# 📘 Stock Management API Guide (USER_README)

Dokumen ini ditujukan untuk **API user / frontend developer / integrator** yang akan memakai API Stock Management System.

- Jika Anda **backend / infra engineer**, lihat `README.md` (developer README).
- Semua contoh di bawah mengasumsikan base URL: `https://api.example.com` (sesuaikan dengan environment Anda).

---

## 🔑 Authentication & Base URL

- Semua endpoint (kecuali beberapa public seperti `GET /v1/companies` dan `GET /v1/roles`) membutuhkan header:

```http
Authorization: Bearer <access_token>
Content-Type: application/json
```

- Base URL (contoh):
  - Production: `https://api.example.com`
  - Staging: `https://staging-api.example.com`

Swagger UI tersedia di:
- `https://api.example.com/swagger/index.html`

Di Swagger Anda bisa melihat semua endpoint, model, dan mencoba request secara langsung.

---

## 👤 Auth & User Flow

### 1. Register User + Company Baru

Gunakan saat user pertama kali mendaftar dan ingin membuat company baru (mirip Google Cloud membuat organisasi baru).

**Endpoint**
- `POST /v1/auth/register`

**Request Body**
```json
{
  "email": "owner@example.com",
  "password": "password123",
  "first_name": "John",
  "last_name": "Doe",
  "company_data": {
    "name": "My First Company"
  }
}
```

**Behaviour**
- System akan:
  - Membuat company baru.
  - Seed global roles (jika belum ada): `Admin`, `Management` (roles adalah global, digunakan oleh semua company).
  - Membuat user baru.
  - Menghubungkan user ke company tersebut sebagai **Admin** (melalui table `user_companies`).
  - Menandai company tersebut sebagai **default company** untuk user.

### 2. Register User Tanpa Company

Gunakan jika ingin user dibuat dulu, lalu nanti **di-invite** ke company tertentu.

**Endpoint**
- `POST /v1/auth/register`

**Request Body**
```json
{
  "email": "user@example.com",
  "password": "password123",
  "first_name": "Jane",
  "last_name": "Doe"
}
```

**Behaviour**
- User dibuat **tanpa company**.
- User **tidak bisa memilih company** saat login sampai ada invitation yang diterima.
- Alur selanjutnya:
  - Admin company meng-invite user ini (lihat bagian *Company Invitation Flow*).
  - User login, melihat pending invitations, dan accept invitation tersebut.

### 3. Login

**Endpoint**
- `POST /v1/auth/login`

**Request Body**
```json
{
  "email": "owner@example.com",
  "password": "password123"
}
```

**Response (contoh)**
```json
{
  "code": 200,
  "success": true,
  "message": "login success",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_in": 86400,
    "token_type": "Bearer",
    "pending_invitations": 1
  }
}
```

Gunakan `access_token` pada header `Authorization` untuk semua endpoint protected.

### 4. Refresh Token

**Endpoint**
- `POST /v1/auth/refresh-token`

**Request Body**
```json
{
  "refresh_token": "<refresh_token_dari_login>"
}
```

**Response**
- Mengembalikan `access_token` dan `refresh_token` baru.

---

## 🏢 Multi-Company Flow

### Ringkasan Konsep

- User bisa menjadi anggota **lebih dari satu company**.
- Setiap user bisa punya **role yang berbeda** di setiap company (Admin / Management).
- Untuk setiap user selalu ada **default company** yang dipakai saat login.
- User bisa **switch** company aktif.

### 1. Get Public Data (tanpa token)

Digunakan saat registration form di frontend (dropdown company & role).

```http
GET /v1/companies        # List semua companies (public)
GET /v1/roles            # List semua roles (public)
```

### 2. Get Companies Milik User

**Endpoint**
- `GET /v1/user/companies`

**Headers**
```http
Authorization: Bearer <access_token>
```

**Response (contoh)**
```json
{
  "code": 200,
  "success": true,
  "message": "Companies retrieved successfully",
  "data": {
    "companies": [
      {
        "company_id": "uuid-1",
        "company_name": "Company A",
        "role_id": "role-uuid-1",
        "role_name": "Admin",
        "is_default": true
      },
      {
        "company_id": "uuid-2",
        "company_name": "Company B",
        "role_id": "role-uuid-2",
        "role_name": "Management",
        "is_default": false
      }
    ]
  }
}
```

### 3. Switch Active Company

Digunakan agar user berpindah dari satu company ke company lain.

**Endpoint**
- `POST /v1/user/companies/switch`

**Request Body**
```json
{
  "company_id": "company-uuid-to-switch-to"
}
```

**Behaviour**
- System akan:
  - Update `is_default` di `user_companies`.
  - Menghapus semua session aktif user (force logout).
  - User harus **login ulang** untuk memakai company baru.

### 4. Company Invitation Flow

#### a. Create Invitation (Admin)

**Endpoint**
- `POST /v1/invitations`

**Request Body**
```json
{
  "email": "invitee@example.com",
  "role_id": "role-uuid"
}
```

**Behaviour**
- Mencatat invitation ke email tersebut, **tanpa kirim email** (belum ada SMTP).
- Invitation bisa dilihat oleh user dengan email itu setelah ia login.

#### b. Get My Invitations (User)

**Endpoint**
- `GET /v1/invitations/my`

**Response (contoh)**
```json
{
  "code": 200,
  "success": true,
  "message": "Invitations retrieved successfully",
  "data": {
    "invitations": [
      {
        "id": "invitation-uuid",
        "company_id": "company-uuid",
        "company_name": "Another Company",
        "email": "you@example.com",
        "role_id": "role-uuid",
        "role_name": "Administrator",
        "token": "invitation-token",
        "status": "PENDING",
        "expires_at": "2025-11-27T08:00:00Z",
        "created_at": "2025-11-20T08:00:00Z"
      }
    ]
  }
}
```

#### c. Accept Invitation

**Endpoint**
- `POST /v1/invitations/accept`

**Request Body**
```json
{
  "token": "invitation-token-from-invitation"
}
```

**Behaviour**
- User akan ditambahkan ke company tersebut dengan role yang sesuai.
- Company **tidak otomatis** menjadi default; user harus `switch` company secara eksplisit.

---

## 📦 Stock Management Flow

### Glossary Singkat

- **SKU** – Produk/barang (Stock Keeping Unit).
- **Facility** – Gudang/Warehouse untuk suatu company.
- **Facility-SKU** – Relasi SKU ↔ Facility + low stock threshold.
- **Stock Transaction** – Catatan pergerakan stock (IN/OUT/ADJUST).
- **On-Hand Stock** – Snapshot jumlah stock saat ini per facility+SKU.

### Endpoint Groups

1. **SKU**
   - `GET /v1/skus`
   - `GET /v1/skus/{id}`
   - `POST /v1/skus`
   - `PUT /v1/skus/{id}`
   - `DELETE /v1/skus/{id}`

2. **Facility**
   - `GET /v1/facilities`
   - `GET /v1/facilities/{id}`
   - `POST /v1/facilities`
   - `PUT /v1/facilities/{id}`
   - `DELETE /v1/facilities/{id}`

3. **Facility-SKU**
   - `GET /v1/facilities/{facility_id}/skus`
   - `POST /v1/facilities/{facility_id}/skus`
   - `PUT /v1/facilities/{facility_id}/skus/{sku_id}`
   - `DELETE /v1/facilities/{facility_id}/skus/{sku_id}`

4. **Stock Transactions**
   - `GET /v1/stock/transactions`
   - `GET /v1/stock/transactions/{id}`
   - `POST /v1/stock/transactions`

5. **On-Hand Stock**
   - `GET /v1/stock/on-hand`

6. **Dashboard**
   - `GET /v1/dashboard/overview`
   - `GET /v1/dashboard/stock-movement`
   - `GET /v1/dashboard/top-inbound`
   - `GET /v1/dashboard/top-outbound`
   - `GET /v1/dashboard/facility-stock`

### Typical Flow: Setup & Transaksi

#### 1. Setup Master Data

1. **Create SKU**
   ```http
   POST /v1/skus
   ```
2. **Create Facility**
   ```http
   POST /v1/facilities
   ```
3. **Assign SKU ke Facility**
   ```http
   POST /v1/facilities/{facility_id}/skus
   ```

#### 2. Stock IN (Barang Masuk)

**Endpoint**
- `POST /v1/stock/transactions`

**Headers**
```http
Authorization: Bearer <access_token>
X-Idempotency-Key: some-unique-request-id   # optional tapi disarankan
```

**Request Body (contoh)**
```json
{
  "trx_type": "IN",
  "trx_date": "2025-11-20T10:00:00Z",
  "reference_no": "PO-12345",
  "reference_type": "Purchase Order",
  "note": "Stock masuk dari supplier",
  "lines": [
    {
      "facility_id": "facility-uuid",
      "sku_id": "sku-uuid",
      "qty": 100,
      "uom": "PCS",
      "note": "Barang diterima lengkap"
    }
  ]
}
```

#### 3. Stock OUT (Barang Keluar)

Gunakan untuk pengurangan stock (penjualan, transfer out, dll).

**Request Body (contoh)** – sama endpoint seperti IN, hanya `trx_type` = `OUT`:
```json
{
  "trx_type": "OUT",
  "trx_date": "2025-11-20T14:00:00Z",
  "reference_no": "SO-67890",
  "reference_type": "Sales Order",
  "note": "Stock keluar untuk penjualan",
  "lines": [
    {
      "facility_id": "facility-uuid",
      "sku_id": "sku-uuid",
      "qty": 50,
      "uom": "PCS",
      "note": "Barang dikirim ke customer"
    }
  ]
}
```

Jika stock tidak cukup, API akan mengembalikan error dengan pesan `insufficient stock`.

#### 4. Check On-Hand Stock

**Endpoint**
- `GET /v1/stock/on-hand`

**Contoh**
```http
GET /v1/stock/on-hand?facility_id=<facility_uuid>&status=low&page=1&limit=10
Authorization: Bearer <access_token>
```

Response akan menampilkan:
- `facility_name`, `sku_code`, `sku_name`
- `on_hand_qty`
- `low_stock_threshold`
- `status`: `available`, `low`, atau `out_of_stock`

---

## 📈 Dashboard & Reporting

Untuk menampilkan statistik di UI (dashboard):

- `GET /v1/dashboard/overview`
  - Total facilities, total SKUs, low stock count, out-of-stock count, today's transactions.
- `GET /v1/dashboard/stock-movement`
  - Data pergerakan stock per hari (untuk line chart).
- `GET /v1/dashboard/top-inbound`
  - Produk dengan inbound terbanyak.
- `GET /v1/dashboard/top-outbound`
  - Produk dengan outbound terbanyak.
- `GET /v1/dashboard/facility-stock`
  - Ringkasan stock per facility (untuk tabel atau chart).

---

## 🧪 Testing dengan Postman / Frontend

Recommended happy-path flow untuk QA / frontend dev:

1. **Register admin + company baru** → `POST /v1/auth/register`.
2. **Login admin** → dapatkan `access_token`.
3. **Create facility** → `POST /v1/facilities`.
4. **Create SKU** → `POST /v1/skus`.
5. **Assign SKU ke facility** → `POST /v1/facilities/{facility_id}/skus`.
6. **Create transaction IN** → `POST /v1/stock/transactions` (type `IN`).
7. **Check on-hand stock** → `GET /v1/stock/on-hand`.
8. **Create transaction OUT** → `POST /v1/stock/transactions` (type `OUT`).
9. **Check dashboard overview** → `GET /v1/dashboard/overview`.
10. **Invite user kedua** → `POST /v1/invitations`.
11. **Register user kedua dengan email yang sama** → `POST /v1/auth/register`.
12. **Login user kedua, accept invitation, dan switch company**.

---

## ❓ Support

Jika Anda menemukan bug di API atau membutuhkan bantuan integrasi:

- Email: `support@transtrack.co`
- Sertakan:
  - Environment (dev/staging/prod)
  - Endpoint & method
  - Request body & headers (tanpa credential sensitif)
  - Response body & HTTP status

---

Dokumen ini akan terus di-update seiring perubahan API. Untuk definisi paling up-to-date, selalu cek Swagger UI.


