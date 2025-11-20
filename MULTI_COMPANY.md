# Multi-Company Feature Documentation

Dokumentasi ini menjelaskan fitur multi-company yang memungkinkan satu user untuk menjadi bagian dari multiple companies dengan roles yang berbeda.

## Konsep Dasar

### User-Company Relationship
- Satu user bisa menjadi anggota dari **multiple companies**
- Setiap user memiliki **role berbeda** di setiap company
- User memiliki satu **default company** yang akan aktif saat login
- User dapat **switch company** untuk mengubah company aktif

### Company Invitations
- User dengan akses ke suatu company dapat **mengundang user lain** via email
- Invitation **tidak memerlukan SMTP**, hanya mencatat email di database
- Saat user dengan email tersebut login, akan muncul notifikasi pending invitations
- User dapat **menerima invitation** untuk join company baru

## Database Schema

### Table: `user_companies`
Menyimpan relasi many-to-many antara users dan companies dengan role masing-masing.

```sql
- id (UUID, PK)
- user_id (UUID, FK to users)
- company_id (UUID, FK to companies)
- role_id (UUID, FK to roles)
- is_default (BOOLEAN) - menandai company default untuk user ini
- created_at, updated_at, deleted_at
- UNIQUE constraint: (user_id, company_id)
```

### Table: `company_invitations`
Menyimpan undangan untuk user bergabung ke company.

```sql
- id (UUID, PK)
- company_id (UUID, FK to companies)
- email (VARCHAR, email yang diundang)
- role_id (UUID, role yang akan diberikan)
- token (VARCHAR, unique token untuk invitation)
- status (VARCHAR: PENDING, ACCEPTED, EXPIRED, CANCELLED)
- expires_at (TIMESTAMP, default: 7 hari dari created_at)
- invited_by (UUID, FK to users - siapa yang mengundang)
- accepted_at (TIMESTAMP, nullable)
- created_at, updated_at
```

### Table: `sessions` (updated)
Ditambahkan field `company_id` untuk tracking company aktif dalam session.

```sql
- id (UUID, PK)
- user_id (UUID, FK to users)
- company_id (UUID, FK to companies) -- BARU
- token (TEXT)
- expires_at (TIMESTAMP)
- created_at
```

## API Endpoints

### 1. User Registration (Updated)
**POST** `/v1/auth/register`

Sekarang mendukung pembuatan company baru saat registrasi (seperti Google Cloud).

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "password123",
  "first_name": "John",
  "last_name": "Doe",
  "company_data": {
    "name": "New Company Name"
  }
}
```

Atau join company yang sudah ada:
```json
{
  "email": "user@example.com",
  "password": "password123",
  "first_name": "John",
  "last_name": "Doe",
  "company_id": "existing-company-uuid",
  "role_id": "role-uuid"
}
```

**Response:**
```json
{
  "code": 201,
  "success": true,
  "message": "Registration successful",
  "data": {
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe"
  }
}
```

### 2. Login (Updated)
**POST** `/v1/auth/login`

Login sekarang akan mengembalikan informasi pending invitations.

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response:**
```json
{
  "code": 200,
  "success": true,
  "message": "login success",
  "data": {
    "access_token": "eyJhbGc...",
    "refresh_token": "eyJhbGc...",
    "expires_in": 86400,
    "token_type": "Bearer",
    "pending_invitations": 2
  }
}
```

### 3. Get User's Companies
**GET** `/v1/user/companies`

Mendapatkan semua companies yang user miliki akses.

**Headers:**
```
Authorization: Bearer <access_token>
```

**Response:**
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
        "role_name": "Owner",
        "is_default": true
      },
      {
        "company_id": "uuid-2",
        "company_name": "Company B",
        "role_id": "role-uuid-2",
        "role_name": "Operator",
        "is_default": false
      }
    ]
  }
}
```

### 4. Switch Active Company
**POST** `/v1/user/companies/switch`

Mengubah company aktif untuk user. Ini akan menghapus semua session aktif dan memaksa user untuk login ulang.

**Headers:**
```
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "company_id": "company-uuid-to-switch-to"
}
```

**Response:**
```json
{
  "code": 200,
  "success": true,
  "message": "Company switched successfully. Please login again to continue."
}
```

**Note:** Setelah switch company, user harus **login ulang** untuk mendapatkan session dengan company_id yang baru.

### 5. Create Company Invitation
**POST** `/v1/invitations`

Mengundang user lain untuk join company Anda.

**Headers:**
```
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "email": "invitee@example.com",
  "role_id": "role-uuid"
}
```

**Response:**
```json
{
  "code": 201,
  "success": true,
  "message": "Invitation created successfully",
  "data": {
    "id": "invitation-uuid",
    "company_id": "company-uuid",
    "company_name": "Your Company",
    "email": "invitee@example.com",
    "role_id": "role-uuid",
    "role_name": "Operator",
    "token": "invitation-token-uuid",
    "status": "PENDING",
    "expires_at": "2025-11-27T08:00:00Z",
    "created_at": "2025-11-20T08:00:00Z"
  }
}
```

### 6. Get My Invitations
**GET** `/v1/invitations/my`

Mendapatkan semua pending invitations untuk authenticated user.

**Headers:**
```
Authorization: Bearer <access_token>
```

**Response:**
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

### 7. Get Company Invitations
**GET** `/v1/invitations?status=PENDING`

Mendapatkan semua invitations untuk company Anda (untuk admin/owner).

**Headers:**
```
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `status` (optional): Filter by status (PENDING, ACCEPTED, EXPIRED, CANCELLED)

**Response:**
```json
{
  "code": 200,
  "success": true,
  "message": "Invitations retrieved successfully",
  "data": {
    "invitations": [
      {
        "id": "invitation-uuid",
        "email": "someone@example.com",
        "role_id": "role-uuid",
        "role_name": "Operator",
        "token": "invitation-token",
        "status": "PENDING",
        "expires_at": "2025-11-27T08:00:00Z",
        "created_at": "2025-11-20T08:00:00Z"
      }
    ]
  }
}
```

### 8. Accept Invitation
**POST** `/v1/invitations/accept`

Menerima invitation untuk join company.

**Headers:**
```
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "token": "invitation-token-from-invitation"
}
```

**Response:**
```json
{
  "code": 200,
  "success": true,
  "message": "Invitation accepted successfully. You can now switch to this company."
}
```

**Note:** Setelah accept invitation, company baru **tidak otomatis menjadi default**. User harus melakukan switch company untuk menggunakannya.

### 9. Cancel Invitation
**POST** `/v1/invitations/{id}/cancel`

Membatalkan invitation yang sudah dibuat (hanya bisa dilakukan oleh member company yang mengundang).

**Headers:**
```
Authorization: Bearer <access_token>
```

**Response:**
```json
{
  "code": 200,
  "success": true,
  "message": "Invitation cancelled successfully"
}
```

## Workflow Examples

### Scenario 1: User Membuat Company Baru
1. User registrasi dengan `company_data` di request body
2. System membuat company baru
3. System seed roles default untuk company baru (Owner, Administrator, Operator)
4. User otomatis diberi role "Owner"
5. Entry dibuat di `user_companies` dengan `is_default = true`

### Scenario 2: User Join Company via Invitation
1. Admin company mengundang user via email (POST `/v1/invitations`)
2. Invitation tersimpan di database dengan status PENDING
3. User yang diundang login → melihat `pending_invitations: 1` di login response
4. User call GET `/v1/invitations/my` untuk melihat detail invitations
5. User accept invitation (POST `/v1/invitations/accept` dengan token)
6. Entry dibuat di `user_companies` dengan `is_default = false`
7. User dapat switch company untuk menggunakan company baru

### Scenario 3: User Switch Company
1. User call GET `/v1/user/companies` untuk melihat companies yang dia miliki
2. User pilih company yang ingin digunakan
3. User call POST `/v1/user/companies/switch` dengan `company_id`
4. System update `is_default` di `user_companies`
5. System hapus semua session user (force logout)
6. User harus login ulang
7. Session baru dibuat dengan `company_id` yang baru di field `sessions.company_id`
8. Semua request berikutnya akan menggunakan company ini (via `ctx.Locals("company_id")`)

## Authentication & Context

### How company_id is loaded
1. User login → system cari default company dari `user_companies`
2. Session dibuat dengan `company_id` dari default company
3. AuthMiddleware membaca `company_id` dari session dan set ke `ctx.Locals("company_id")`
4. Semua request handler bisa akses company_id via `helper.GetCompanyIDFromFiberContext(ctx)`

### Code Example
```go
// Di handler
companyID, err := helper.GetCompanyIDFromFiberContext(ctx)
if err != nil {
    return ctx.Status(fiber.StatusBadRequest).JSON(helper.Response{
        Code:    fiber.StatusBadRequest,
        Success: false,
        Message: "Company ID not found",
    })
}

// Gunakan companyID untuk query data
facilities, err := facilityRepo.FindByCompany(ctx.Context(), companyID)
```

## Migration Guide

### Untuk Existing Users
Jika aplikasi sudah berjalan dengan single company per user:

1. Run migrations untuk create tables `user_companies` dan `company_invitations`
2. Data migration: Populate `user_companies` dari existing `users.company_id` dan `users.role_id`
   ```sql
   INSERT INTO user_companies (id, user_id, company_id, role_id, is_default, created_at, updated_at)
   SELECT 
     gen_random_uuid(),
     u.id,
     u.company_id,
     u.role_id,
     true,
     NOW(),
     NOW()
   FROM users u
   WHERE u.company_id IS NOT NULL;
   ```
3. Field `users.company_id` dan `users.role_id` masih dipertahankan untuk backward compatibility (deprecated)

### Testing Multi-Company
1. Register user baru dengan company baru
2. Login user pertama
3. Invite user kedua via email yang belum terdaftar
4. Register user kedua dengan email yang sama
5. Login user kedua → lihat `pending_invitations`
6. Accept invitation
7. Switch company
8. Login ulang user kedua
9. Verify semua data filtered by company_id yang aktif

## Best Practices

1. **Always check company_id in queries**: Pastikan semua query data (SKU, Facility, Stock, dll) filtered by `company_id`
2. **Validate access**: Sebelum operasi penting, validate bahwa user memiliki access ke company yang diminta
3. **Use transactions**: Saat create/update data yang melibatkan multiple tables, gunakan transactions
4. **Expire invitations**: Implementasikan cron job untuk auto-expire invitations yang sudah lewat `expires_at`
5. **Audit trail**: Log semua switch company dan accept invitation untuk audit

## Security Considerations

1. **Invitation tokens** adalah UUID yang unique dan tidak bisa di-guess
2. **Email validation**: Saat accept invitation, pastikan email user match dengan email di invitation
3. **Company access check**: Selalu validate user punya akses ke company sebelum izinkan operasi
4. **Rate limiting**: Implementasikan rate limit untuk create invitation (prevent spam)
5. **Session invalidation**: Switch company menghapus semua session untuk prevent session hijacking

## Troubleshooting

### User tidak bisa login setelah switch company
- Pastikan user sudah re-login setelah switch
- Check apakah session lama sudah terhapus
- Verify `sessions.company_id` match dengan `user_companies.is_default = true`

### Invitation tidak muncul
- Check status invitation (harus PENDING)
- Check expires_at belum lewat
- Verify email match dengan user email

### Data tidak terfilter by company
- Pastikan AuthMiddleware sudah set `ctx.Locals("company_id")`
- Check query repository include WHERE company_id clause
- Verify session memiliki company_id yang valid

## Future Enhancements

1. **Email notifications**: Kirim email saat user di-invite (requires SMTP setup)
2. **Role-based invitation**: Only Owner/Admin can invite
3. **Invitation limits**: Limit jumlah invitation per company
4. **Company member management**: View all members, change roles, remove members
5. **Company settings**: Per-company settings dan preferences

