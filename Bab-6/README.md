# Bab 6 - Operator Golang

## 1. Pengertian Operator

Operator adalah simbol yang digunakan untuk melakukan operasi terhadap nilai atau variabel dalam program Golang.

Pada materi ini terdapat tiga jenis operator, yaitu operator aritmatika, operator perbandingan, dan operator logika.

## 2. Operator Aritmatika (Arithmetic Operator)

Operator aritmatika digunakan untuk melakukan operasi matematika.

| Operator | Fungsi |
|---|---|
| `+` | Penjumlahan |
| `-` | Pengurangan |
| `*` | Perkalian |
| `/` | Pembagian |
| `%` | Sisa pembagian (Modulus) |

Contoh:

```go
a := 10
b := 3

fmt.Println(a + b)
fmt.Println(a - b)
fmt.Println(a * b)
fmt.Println(a / b)
fmt.Println(a % b)
```

## 3. Operator Perbandingan (Comparison Operator)

Operator perbandingan digunakan untuk membandingkan dua nilai. Hasil dari operasi ini berupa boolean, yaitu `true` atau `false`.

| Operator | Fungsi |
|---|---|
| `==` | Sama dengan |
| `!=` | Tidak sama dengan |
| `>` | Lebih besar |
| `<` | Lebih kecil |
| `>=` | Lebih besar atau sama dengan |
| `<=` | Lebih kecil atau sama dengan |

Contoh:

```go
x := 5
y := 7

fmt.Println(x == y)
fmt.Println(x != y)
fmt.Println(x > y)
fmt.Println(x < y)
```

## 4. Operator Logika (Logical Operator)

Operator logika digunakan untuk menggabungkan atau membalikkan kondisi boolean.

| Operator | Fungsi |
|---|---|
| `&&` | AND, kedua kondisi harus benar |
| `||` | OR, minimal satu kondisi benar |
| `!` | NOT, membalikkan nilai boolean |

Contoh:

```go
a := true
b := false

fmt.Println(a && b)
fmt.Println(a || b)
fmt.Println(!a)
```

## 5. Kesimpulan

Operator dalam Golang terdiri dari operator aritmatika, perbandingan, dan logika. Ketiganya digunakan untuk melakukan perhitungan matematika, membandingkan nilai, serta mengolah kondisi dalam sebuah program.