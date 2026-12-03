# Bab 2 - Struktur Dasar Program Golang

## 1. Package

Package digunakan untuk mengelompokkan kode program Go. Setiap file Go harus memiliki deklarasi package di bagian awal.

Contoh:

```go
package main
```

## 2. Import

Import digunakan untuk memanggil package yang dibutuhkan dalam program.

Contoh:

```go
import "fmt"
```

Package `fmt` digunakan untuk menampilkan output dan melakukan formatting teks.

## 3. Fungsi Main

Fungsi `main()` merupakan titik awal eksekusi program Go ketika dijalankan.

Contoh:

```go
func main() {
    fmt.Println("Hello, World!")
}
```

## 4. Contoh Struktur Program Lengkap

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}
```

## 5. Kesimpulan

Struktur dasar program Golang terdiri dari deklarasi package, import, dan fungsi main. Ketiga bagian tersebut memiliki peran penting dalam menjalankan program Go.