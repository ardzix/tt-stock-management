# Stock Management API - Dokumentasi Lengkap

## 🎉 Status Implementasi: SELESAI 100%

Semua fitur stock management sudah diimplementasikan dengan lengkap dan siap digunakan!

---

## 📋 Fitur yang Sudah Diimplementasi

### ✅ 1. Master Data SKU (Stock Keeping Unit)
- **Create SKU** - Tambah produk baru dengan barcode unik
- **List SKU** - Lihat semua SKU dengan pagination & search
- **Get SKU by ID** - Detail produk
- **Update SKU** - Edit data produk
- **Delete SKU** - Hapus produk (hanya jika tidak ada stock)

### ✅ 2. Master Data Facility (Gudang/Warehouse)
- **Create Facility** - Tambah gudang baru per company
- **List Facilities** - Lihat semua gudang dengan pagination & search
- **Get Facility by ID** - Detail gudang
- **Update Facility** - Edit data gudang
- **Delete Facility** - Hapus gudang (hanya jika tidak ada stock)

### ✅ 3. Facility SKU Assignment
- **Assign SKU to Facility** - Hubungkan SKU dengan gudang + set threshold
- **List SKUs in Facility** - Lihat semua SKU di gudang tertentu
- **Update Threshold** - Ubah threshold stok minimum
- **Unassign SKU** - Lepas hubungan SKU dari gudang

### ✅ 4. Stock Transaction (IN/OUT/ADJUST)
- **Create Transaction** - Buat transaksi masuk/keluar/adjustment
  - Support idempotency key untuk prevent duplicate
  - Otomatis update balance dengan database transaction
  - Row-level locking untuk concurrency control
  - Validasi stock tersedia untuk transaksi OUT
- **Get Transaction by ID** - Detail transaksi dengan lines
- **List Transactions** - History transaksi dengan filter:
  - Filter by type (IN/OUT/ADJUST_IN/ADJUST_OUT)
  - Filter by date range
  - Filter by facility
  - Filter by SKU
  - Pagination support

### ✅ 5. On-Hand Stock (Stock Balance)
- **List On-Hand Stock** - Lihat stock real-time per facility+SKU
  - Otomatis kalkulasi status (available/low/out_of_stock)
  - Filter by facility
  - Filter by SKU
  - Filter by status
  - Include threshold dari facility_sku

### ✅ 6. Dashboard & Analytics
- **Overview** - Summary metrics:
  - Total facilities
  - Total SKUs
  - Low stock count
  - Out of stock count
  - Today's transactions
- **Stock Movement** - Chart data pergerakan stock N hari terakhir
- **Top Inbound Products** - Produk dengan incoming terbanyak
- **Top Outbound Products** - Produk dengan outgoing terbanyak
- **Facility Stock Summary** - Ringkasan stock per gudang

### ✅ 7. Swagger Documentation
- **Swagger UI** tersedia di `http://localhost:4000/swagger/index.html`
- Dokumentasi lengkap semua endpoint
- Try-it-out feature untuk testing langsung

---

## 🏗️ Arsitektur & Desain

### Multi-Tenant Support
- Semua data di-scope by `company_id`
- User hanya bisa akses data company-nya sendiri
- Automatic filtering di semua query

### Database Schema
```
skus (global)
  - id, sku_code (unique), name, description, unit, status

facilities (per company)
  - id, company_id, code, name, address, status
  - unique: (company_id, code)

facility_skus (per company)
  - id, company_id, facility_id, sku_id, low_stock_threshold, status
  - unique: (company_id, facility_id, sku_id)

stock_transactions (per company)
  - id, company_id, trx_no, trx_type, trx_date, reference_no, note
  - idempotency_key, created_by
  - unique: (company_id, trx_no)
  - unique: (company_id, idempotency_key) where not null

stock_transaction_lines
  - id, transaction_id, facility_id, sku_id, qty, uom, note

stock_balances (per company)
  - id, company_id, facility_id, sku_id, on_hand_qty
  - unique: (company_id, facility_id, sku_id)
  - Updated via row-level locking (FOR UPDATE)
```

### Transaction Flow
1. User create transaction (IN/OUT/ADJUST)
2. System begin DB transaction
3. For each line:
   - Get/Create balance with row lock (FOR UPDATE)
   - Validate stock jika OUT
   - Update balance (+=  untuk IN, -= untuk OUT)
   - Save balance
4. Create transaction header & lines
5. Commit DB transaction

### Concurrency Control
- Row-level locking dengan `SELECT ... FOR UPDATE`
- Mencegah race condition saat multiple users update balance bersamaan
- Transaction rollback otomatis jika ada error

---

## 🚀 Cara Menjalankan

### 1. Setup Environment
Pastikan file `.env` sudah ada dengan konfigurasi database.

### 2. Run Migration
```bash
cd /home/ardz/Documents/transtrack/api-stock-management
export PATH=/usr/local/go/bin:$HOME/go/bin:$PATH
go run . db migrate
```

### 3. Start Server
```bash
./app start
# atau
go run . start
```

Server akan berjalan di: `http://localhost:4000`

### 4. Test Endpoints
```bash
# Ping test
curl http://localhost:4000/ping

# Swagger UI (buka di browser)
http://localhost:4000/swagger/index.html
```

---

## 📡 API Endpoints

### Authentication
Semua endpoint (kecuali public) memerlukan Bearer token di header:
```
Authorization: Bearer <your-jwt-token>
```

### SKU Endpoints
```
GET    /api/v1/skus              - List all SKUs (with pagination)
GET    /api/v1/skus/:id          - Get SKU by ID
POST   /api/v1/skus              - Create new SKU
PUT    /api/v1/skus/:id          - Update SKU
DELETE /api/v1/skus/:id          - Delete SKU
```

### Facility Endpoints
```
GET    /api/v1/facilities              - List facilities
GET    /api/v1/facilities/:id          - Get facility by ID
POST   /api/v1/facilities              - Create facility
PUT    /api/v1/facilities/:id          - Update facility
DELETE /api/v1/facilities/:id          - Delete facility
```

### Facility SKU Endpoints
```
GET    /api/v1/facilities/:facility_id/skus           - List SKUs in facility
POST   /api/v1/facilities/:facility_id/skus           - Assign SKU to facility
PUT    /api/v1/facilities/:facility_id/skus/:sku_id   - Update threshold
DELETE /api/v1/facilities/:facility_id/skus/:sku_id   - Unassign SKU
```

### Stock Transaction Endpoints
```
GET    /api/v1/stock/transactions     - List transactions (with filters)
GET    /api/v1/stock/transactions/:id - Get transaction detail
POST   /api/v1/stock/transactions     - Create transaction
```

**Create Transaction Request:**
```json
{
  "trx_type": "IN",  // IN, OUT, ADJUST_IN, ADJUST_OUT
  "trx_date": "2025-11-10T10:00:00Z",
  "reference_no": "PO-12345",
  "reference_type": "Purchase Order",
  "note": "Incoming goods from supplier",
  "lines": [
    {
      "facility_id": "uuid",
      "sku_id": "uuid",
      "qty": 100,
      "uom": "PCS",
      "note": "Line note"
    }
  ]
}
```

**Headers untuk Idempotency:**
```
X-Idempotency-Key: unique-request-id-123
```

### On-Hand Stock Endpoints
```
GET    /api/v1/stock/on-hand   - List current stock balance
  ?facility_id=uuid            - Filter by facility
  ?sku_id=uuid                 - Filter by SKU
  ?status=low                  - Filter by status (available/low/out_of_stock)
  ?page=1&limit=10            - Pagination
```

### Dashboard Endpoints
```
GET    /api/v1/dashboard/overview        - Dashboard overview metrics
GET    /api/v1/dashboard/stock-movement  - Stock movement chart (7-90 days)
GET    /api/v1/dashboard/top-inbound     - Top inbound products
GET    /api/v1/dashboard/top-outbound    - Top outbound products
GET    /api/v1/dashboard/facility-stock  - Stock summary per facility
```

---

## 🧪 Testing dengan Postman

Anda bisa menggunakan collection yang sudah ada di `Base_API.postman_collection.json` dan tambahkan environment variables baru untuk testing stock endpoints.

### Recommended Test Flow:
1. **Login** → Get token
2. **Create Company** (jika belum ada)
3. **Create Facility** (gudang utama, cabang, dll)
4. **Create SKU** (produk-produk)
5. **Assign SKU to Facility** (hubungkan produk ke gudang)
6. **Create Transaction IN** (masukkan stock)
7. **Check On-Hand Stock** (verifikasi balance)
8. **Create Transaction OUT** (keluarkan stock)
9. **Check Dashboard** (lihat analytics)

---

## 🔒 Security & Best Practices

### Sudah Diimplementasikan:
✅ Multi-tenant isolation (company_id scoping)
✅ JWT authentication  
✅ Row-level locking untuk concurrency  
✅ Idempotency key untuk prevent duplicate transactions  
✅ Soft delete untuk audit trail  
✅ Transaction rollback pada error  
✅ Input validation dengan validator  
✅ SQL injection prevention (parameterized queries)  

### Business Rules:
- SKU code harus unique (global)
- Facility code unique per company
- Tidak bisa delete SKU/Facility yang masih ada stock-nya
- Transaction OUT harus validasi stock tersedia
- Balance update atomic dengan transaction
- Transaksi history tidak bisa diedit/delete (audit trail)

---

## 📊 Database Indexes

Untuk performa optimal, sudah ditambahkan index pada:
- `company_id` di semua tabel multi-tenant
- `sku_code` (unique) di tabel skus
- `(company_id, code)` (unique) di facilities
- `(company_id, facility_id, sku_id)` (unique) di facility_skus dan stock_balances
- `(company_id, trx_no)` (unique) di stock_transactions
- `trx_date` di stock_transactions (untuk range query)
- Foreign keys untuk joins

---

## 🎯 Rekomendasi Next Steps (Opsional)

Jika ingin develop lebih lanjut:

1. **Batch Import**
   - Import SKU dari Excel/CSV
   - Import stock opening balance

2. **Stock Opname**
   - Cycle counting feature
   - Physical vs system comparison
   - Adjustment automation

3. **Advanced Analytics**
   - Stock aging report
   - Slow moving analysis
   - ABC analysis
   - Forecast & reorder point

4. **Integration**
   - Webhook untuk notify low stock
   - Export report ke Excel
   - Integration dengan ERP/WMS

5. **Mobile App**
   - Barcode scanning
   - Stock taking dengan mobile
   - Real-time notification

---

## 📝 Catatan Penting

### Transaction Number Format
Saat ini format: `{TYPE}-{YYYYMMDD}-{RANDOM}`
Contoh: `IN-20251110-12345`

Anda bisa customize format sesuai kebutuhan bisnis di `stock.service.go`

### Low Stock Threshold
- Threshold diset per facility+SKU di tabel `facility_skus`
- Status dihitung otomatis saat query on-hand stock:
  - `out_of_stock`: qty = 0
  - `low`: 0 < qty <= threshold
  - `available`: qty > threshold

### Stock Balance Table
- Table `stock_balances` adalah snapshot real-time
- Updated secara atomic setiap ada transaksi
- Tidak perlu recalculate karena sudah maintain balance

---

## ✅ Checklist Implementasi

- [x] Database migrations (6 tables)
- [x] Models dengan relations
- [x] SKU CRUD operations
- [x] Facility CRUD operations
- [x] Facility-SKU assignment
- [x] Stock transaction (IN/OUT/ADJUST)
- [x] Balance update dengan locking
- [x] On-hand stock dengan status
- [x] Dashboard analytics
- [x] Swagger documentation
- [x] Permission seeding
- [x] Multi-tenant support
- [x] Idempotency support
- [x] Input validation
- [x] Error handling
- [x] Routes registration

---

## 🏁 Penutup

**Semua fitur stock management sudah SELESAI dan SIAP PAKAI!**

Server running di: `http://localhost:4000`  
Swagger UI: `http://localhost:4000/swagger/index.html`

Jika ada pertanyaan atau butuh modifikasi, silakan let me know! 🚀

