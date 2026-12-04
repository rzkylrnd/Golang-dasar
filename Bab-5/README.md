# Bab 5 - Konstanta (Constants)

## 1. Pengertian Konstanta

Konstanta adalah tempat untuk menyimpan nilai yang tidak dapat diubah setelah dideklarasikan. Dalam Golang, konstanta dibuat menggunakan keyword `const`.

## 2. Deklarasi Konstanta

Konstanta dapat dideklarasikan dengan menentukan tipe datanya.

Contoh:

```go
const nama string = "Rizky"
const umur int = 18
```

## 3. Konstanta Tanpa Tipe Data

Golang juga memungkinkan deklarasi konstanta tanpa menentukan tipe data secara langsung. Tipe datanya akan ditentukan berdasarkan nilai yang diberikan.

Contoh:

```go
const harga = 50000
const pajak = 0.10
```

## 4. Perbedaan Var dan Const

| Var | Const |
|---|---|
| Digunakan untuk variabel | Digunakan untuk konstanta |
| Nilainya bisa diubah | Nilainya tidak bisa diubah |
| Menggunakan keyword `var` | Menggunakan keyword `const` |

Contoh:

```go
var umur = 17
umur = 18

const nama = "Rizky"
```

## 5. Kesimpulan

Konstanta (`const`) digunakan untuk menyimpan nilai tetap yang tidak dapat diubah selama program berjalan. Berbeda dengan variabel (`var`) yang nilainya dapat diperbarui sesuai kebutuhan program.