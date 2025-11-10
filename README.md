# 🧩 Go Node.js API — Math & Auth Addon

Addon **Node.js native** yang ditulis menggunakan **Go (Golang)** sebagai backend.
Addon ini menyediakan dua kategori utama fungsi:

1. **Math Operations** — operasi aritmetika dasar dengan performa tinggi.
2. **Authentication** — manajemen user sederhana berbasis JSON string.

---

## 📦 Installation & Build

### 1. Install Dependencies

Pastikan Anda sudah menginstal **Node.js (>=18)**, **Go (>=1.20)**, dan **pnpm**.

```bash
pnpm install
```

### 2. Build Go Library & Native Addon

Masuk ke direktori backend dan lakukan build:

```bash
cd backend
pnpm build
```

> 💡 Pastikan `go build` menghasilkan file `.node` (addon binary) yang dapat diimpor oleh Node.js.

---

## 🚀 Usage

### Import Module

```javascript
import { addon } from "./backend/index.js"
```

---

## 🔢 Math API

Semua fungsi matematika menerima **dua argumen numerik** (`number`) dan mengembalikan hasil operasi sebagai **number** juga.

| Function          | Deskripsi          | Contoh             | Output |
| ----------------- | ------------------ | ------------------ | ------ |
| `addon.add(a, b)` | Penjumlahan        | `addon.add(5, 3)`  | `8`    |
| `addon.sub(a, b)` | Pengurangan        | `addon.sub(10, 4)` | `6`    |
| `addon.mul(a, b)` | Perkalian          | `addon.mul(7, 3)`  | `21`   |
| `addon.div(a, b)` | Pembagian          | `addon.div(20, 4)` | `5`    |
| `addon.mod(a, b)` | Modulo (sisa bagi) | `addon.mod(10, 3)` | `1`    |

**Catatan:**

* Jika `b` bernilai `0` pada `div` atau `mod`, pastikan Go backend menangani error atau mengembalikan pesan kesalahan yang sesuai.
* Operasi dijalankan di native layer (Go), bukan JavaScript murni — jadi performa lebih optimal untuk operasi batch.

---

## 🔐 Authentication API

API ini mengelola pendaftaran dan login user berbasis JSON string (agar mudah diintegrasikan dengan Go backend tanpa overhead parsing object antar bahasa).

### 1. `addon.register(jsonString)`

Mendaftarkan user baru.

#### Parameter

* `jsonString`: string JSON berisi `username` dan `password`.

#### Return

String JSON dengan struktur:

```json
{
  "status": true,
  "message": "register success",
  "data": {
    "id": 3,
    "username": "john"
  }
}
```

#### Example

```javascript
const userData = { username: "john", password: "secret123" }

const jsonResult = addon.register(JSON.stringify(userData))
const result = JSON.parse(jsonResult)

console.log(result)
```

---

### 2. `addon.login(jsonString)`

Melakukan autentikasi user yang telah terdaftar.

#### Parameter

* `jsonString`: string JSON berisi `username` dan `password`.

#### Return

Struktur JSON sama seperti `register()`.

#### Example

```javascript
const userData = { username: "admin", password: "admin" }

const jsonResult = addon.login(JSON.stringify(userData))
const result = JSON.parse(jsonResult)

console.log(result)
```

#### Default Users

| Username     | Password     |
| ------------ | ------------ |
| `superadmin` | `superadmin` |
| `admin`      | `admin`      |

---

## ⚠️ Error Handling

Disarankan untuk selalu melakukan **parsing hasil dari addon** menggunakan `try...catch` atau validasi `status`.

```javascript
const userData = { username: "wronguser", password: "wrongpass" }

try {
  const jsonResult = addon.login(JSON.stringify(userData))
  const result = JSON.parse(jsonResult)

  if (!result.status) {
    console.error("Login failed:", result.message)
  }
} catch (err) {
  console.error("Unexpected error:", err)
}
```

**Kemungkinan pesan error:**

* `"invalid credentials"`
* `"user not found"`
* `"invalid input format"`

---

## 🧪 Skenario Testing Error

File `login.js` dan `math.js` sudah dilengkapi dengan berbagai skenario untuk menguji error handling:

### Login Error Scenarios (`login.js`)

1. **Register user baru** - Skenario normal
2. **Login dengan user yang baru dibuat** - Skenario sukses
3. **Login dengan password salah** - Trigger error credentials
4. **Data tidak valid (string kosong)** - Trigger error parsing/validation
5. **JSON parsing error** - Simulasi response yang corrupt

### Math Error Scenarios (`math.js`)

1. **Operasi normal** - `add(5, 3)`
2. **Angka negatif** - `add(-10, 5)`
3. **Tipe data salah** - `add("abc", "def")` - Trigger type error
4. **Null/undefined** - `add(null, undefined)` - Trigger validation error
5. **Angka sangat besar** - `add(MAX_SAFE_INTEGER, 1)` - Test overflow

Jalankan test dengan:

```bash
node login.js
node math.js
```

---

## 🧱 Architecture Overview

```
[ Node.js App ]
       │
       ▼
 ┌──────────────┐
 │ Go Addon (N-API) │
 ├──────────────────┤
 │ math.go          │ → operasi aritmetika
 │ auth.go          │ → registrasi & login user
 └──────────────────┘
```

* Addon dikompilasi menjadi `.node` file menggunakan **Go + N-API bindings**.
* Komunikasi antar layer menggunakan **JSON string** agar kompatibel lintas bahasa.

---

## 🧪 Testing

Gunakan script test sederhana untuk validasi:

```bash
pnpm test
```

Atau jalankan manual:

```javascript
console.log(addon.add(1, 2)) // 3
console.log(addon.login(JSON.stringify({ username: "admin", password: "admin" })))
```
