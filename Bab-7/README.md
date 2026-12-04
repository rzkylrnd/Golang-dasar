# Bab 7 - Control Flow Golang

## 1. Pengertian Control Flow

Control Flow adalah mekanisme untuk mengatur alur eksekusi program berdasarkan kondisi tertentu maupun perulangan.

Dalam Golang, terdapat beberapa struktur Control Flow, yaitu `if`, `else`, `else if`, `switch`, dan `for`.

## 2. If, Else If, dan Else

Digunakan untuk menjalankan kode berdasarkan kondisi tertentu.

- `if`: memeriksa kondisi pertama.
- `else if`: memeriksa kondisi tambahan.
- `else`: dijalankan jika semua kondisi sebelumnya tidak terpenuhi.

Contoh:

```go
nilai := 85

if nilai >= 90 {
    fmt.Println("Nilai A")
} else if nilai >= 80 {
    fmt.Println("Nilai B")
} else {
    fmt.Println("Nilai C")
}
```

## 3. Switch

Switch digunakan untuk memilih dan menjalankan kode berdasarkan nilai yang sesuai dengan kondisi.

Contoh:

```go
hari := "Senin"

switch hari {
case "Senin":
    fmt.Println("Awal minggu")
case "Sabtu", "Minggu":
    fmt.Println("Weekend")
default:
    fmt.Println("Hari biasa")
}
```

## 4. For Loop

For digunakan untuk menjalankan perulangan dalam Golang.

### A. For Standar

Perulangan dengan kondisi awal, kondisi berhenti, dan perubahan nilai.

```go
for i := 1; i <= 5; i++ {
    fmt.Println(i)
}
```

### B. For Tanpa Kondisi

Perulangan yang berjalan terus-menerus sampai dihentikan menggunakan `break`.

```go
counter := 1

for {
    if counter > 5 {
        break
    }

    fmt.Println(counter)
    counter++
}
```

### C. For dengan Range

Digunakan untuk melakukan perulangan pada elemen array, slice, maupun tipe data lain yang mendukung iterasi.

```go
angka := []int{10, 20, 30, 40}

for index, value := range angka {
    fmt.Println(index, value)
}
```

## 5. Kesimpulan

Control Flow digunakan untuk mengatur jalannya program agar dapat mengambil keputusan dan melakukan perulangan. Dengan memahami `if`, `switch`, dan `for`, program dapat menjalankan instruksi sesuai kondisi yang ditentukan.
