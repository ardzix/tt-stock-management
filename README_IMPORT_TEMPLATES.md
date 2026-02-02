# Template CSV / XLSX untuk Import Testing

Import bulk mendukung **CSV** dan **XLSX**. Gunakan salah satu format; kolom dan header harus sama.

## 1. Import SKU dan Facility SKU

**File:** `template_import_sku_facility_sku.csv` atau `template_import_sku_facility_sku.xlsx`

**Format:**
```csv
sku_code,sku_name,sku_unit,sku_description,facility_code,low_stock_threshold,high_stock_threshold,facility_sku_description
```

**Field Description:**
- `sku_code`: Kode SKU (required, unique)
- `sku_name`: Nama SKU (required)
- `sku_unit`: Unit SKU (required, contoh: KG, UNIT, PCS)
- `sku_description`: Deskripsi SKU (optional)
- `facility_code`: Kode facility/warehouse (required, harus sudah ada)
- `low_stock_threshold`: Threshold stok rendah (optional, default: 0)
- `high_stock_threshold`: Threshold stok tinggi (optional, default: 0)
- `facility_sku_description`: Deskripsi Facility SKU (optional)

**Cara Test:**
1. Pastikan facility dengan code `WH-001` dan `WH-002` sudah ada
2. Upload file menggunakan endpoint: `POST /api/v1/import/sku-facility-sku`
3. Verifikasi SKU dan Facility SKU terbuat di database

---

## 2. Import Stock Adjustment

**File:** `template_import_stock_adjustment.csv` atau `template_import_stock_adjustment.xlsx`

**Format:**
```csv
facility_code,sku_code,qty,uom,note,reference_no
```

**Field Description:**
- `facility_code`: Kode facility/warehouse (required, harus sudah ada)
- `sku_code`: Kode SKU (required, harus sudah ada dan tidak deleted)
- `qty`: Physical stock count / jumlah stok fisik (required, > 0)
- `uom`: Unit of measure (required, contoh: KG, UNIT, PCS)
- `note`: Catatan adjustment (optional)
- `reference_no`: Nomor referensi (optional, reserved for future use)

**Cara Test:**
1. Pastikan facility dengan code `WH-001` dan `WH-002` sudah ada
2. Pastikan SKU dengan code `SKU-TEST-001` sampai `SKU-TEST-005` sudah ada
3. Catat stock on hand saat ini untuk setiap SKU
4. Upload file menggunakan endpoint: `POST /api/v1/import/stock-adjustment`
5. Verifikasi:
   - Final stock = qty di CSV (bukan system + diff)
   - Transaction terbuat dengan type ADJUST_IN atau ADJUST_OUT
   - Note mengandung "System: X.XX, Physical: Y.YY"

---

## 3. Import Stock Adjustment - Multiple Same SKU (Edge Case)

**File:** `template_import_stock_adjustment_multiple_same.csv`

**Deskripsi:**
Template ini untuk test edge case dimana ada multiple rows dengan facility_id + sku_id yang sama dalam satu file.

**Expected Behavior:**
- Setiap row menggunakan balance awal yang sama untuk menghitung diff
- Row 1: diff = physical - system_initial
- Row 2: diff = physical - system_initial (bukan system_after_row1)

**Contoh:**
- System initial: 50
- Row 1: physical = 40 → diff = -10 → ADJUST_OUT 10 → balance jadi 40
- Row 2: physical = 60 → diff = 10 (dari 50, bukan 40) → ADJUST_IN 10 → balance jadi 50

---

## Catatan Penting

1. **Facility Code**: Pastikan facility code yang digunakan sudah ada di database
2. **SKU Code**: Untuk import adjustment, SKU harus sudah ada dan tidak deleted
3. **Qty di Import Adjustment**: Diinterpretasikan sebagai physical count, bukan adjustment amount
4. **File Extension**: File harus berekstensi `.csv` atau `.xlsx`
5. **Encoding**: Untuk CSV gunakan UTF-8; XLSX otomatis
6. **Header**: Baris pertama = header, harus sesuai format yang diharapkan
7. **Generate template XLSX**: Jalankan `go run . generate templates` untuk membuat file `template_import_sku_facility_sku.xlsx` dan `template_import_stock_adjustment.xlsx`

---

## Contoh cURL Command

### Import SKU dan Facility SKU (CSV atau XLSX):
```bash
curl -X 'POST' \
  'http://localhost:4000/api/v1/import/sku-facility-sku' \
  -H 'accept: application/json' \
  -H 'Authorization: Bearer {your_token}' \
  -F 'file=@template_import_sku_facility_sku.csv'
# atau: -F 'file=@template_import_sku_facility_sku.xlsx'
```

### Import Stock Adjustment (CSV atau XLSX):
```bash
curl -X 'POST' \
  'http://localhost:4000/api/v1/import/stock-adjustment' \
  -H 'accept: application/json' \
  -H 'Authorization: Bearer {your_token}' \
  -F 'file=@template_import_stock_adjustment.csv'
# atau: -F 'file=@template_import_stock_adjustment.xlsx'
```

### Import Stock Adjustment (Multiple Same):
```bash
curl -X 'POST' \
  'http://localhost:4000/api/v1/import/stock-adjustment' \
  -H 'accept: application/json' \
  -H 'Authorization: Bearer {your_token}' \
  -F 'file=@template_import_stock_adjustment_multiple_same.csv'
```

---

## Troubleshooting

**Error: "facility with code 'XXX' not found"**
- Pastikan facility dengan code tersebut sudah ada di database
- Pastikan facility tersebut milik company yang sama dengan user yang login

**Error: "SKU with code 'XXX' not found"**
- Pastikan SKU dengan code tersebut sudah ada di database
- Pastikan SKU tidak di-delete (deleted_at IS NULL)

**Error: "invalid quantity"**
- Pastikan qty adalah angka positif
- Pastikan qty tidak kosong

**Error: "File must be a CSV or XLSX file (.csv or .xlsx)"**
- Pastikan file berekstensi `.csv` atau `.xlsx`
- Pastikan menggunakan multipart/form-data dengan field name `file`

