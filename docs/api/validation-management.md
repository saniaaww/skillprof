# Validation Management API

Semua endpoint berada di bawah prefix `/api` dan memerlukan header `Authorization: Bearer <access_token>`. `user_id` selalu diambil dari JWT, bukan dari request body.

## Endpoints

| Method | Endpoint | Keterangan |
|---|---|---|
| POST | `/api/validations` | Mahasiswa mengajukan validasi |
| GET | `/api/validations` | Daftar validasi; mendukung `?status=pending` |
| GET | `/api/validations/:id` | Detail validasi, objek, dan bukti portofolio |
| PATCH | `/api/validations/:id/decision` | Validator/admin memberi keputusan |
| POST | `/api/validations/:id/resubmit` | Mahasiswa mengajukan ulang setelah revisi |
| GET | `/api/validations/:id/history` | Riwayat perubahan status |

## Mengajukan validasi

Portofolio:
```json
{ "portfolio_id": 12 }
```

Kompetensi:
```json
{ "competency_id": 8 }
```

Tepat satu dari `portfolio_id` atau `competency_id` harus diisi. Objek harus milik mahasiswa yang sedang login. Status awal otomatis `pending`; riwayat awal dicatat secara atomik.

## Memberikan keputusan

```json
{
  "status": "revision_required",
  "notes": "Mohon lampirkan sertifikat yang dapat diverifikasi."
}
```

Nilai keputusan: `approved`, `rejected`, `revision_required`. Catatan wajib untuk `rejected` dan `revision_required`. Hanya role `validator` atau `admin` yang dapat memutuskan. Validator tidak boleh memeriksa pengajuannya sendiri.

## Aturan transisi

- `pending` → `approved`, `rejected`, atau `revision_required`
- `revision_required` → `pending` setelah mahasiswa mengajukan ulang
- `approved` dan `rejected` bersifat final

Setiap perubahan status dan insert `validation_history` dilakukan dalam satu transaksi database. Setelah memperbaiki item yang berstatus `revision_required`, pemilik pengajuan memanggil `POST /api/validations/:id/resubmit`. Status pengajuan yang sama kembali menjadi `pending`, dan riwayat `revision_required` → `pending` dicatat.

## Response

Sukses:
```json
{
  "success": true,
  "message": "Validation submitted successfully",
  "data": {}
}
```

Gagal:
```json
{
  "success": false,
  "message": "explanation"
}
```

Kode status utama: `201` dibuat, `200` berhasil, `400` input/transisi tidak valid, `401` belum autentikasi, `403` role tidak berwenang, `404` data tidak ditemukan/tidak boleh diakses, `409` konflik pengajuan atau self-review, `500` kesalahan server.
