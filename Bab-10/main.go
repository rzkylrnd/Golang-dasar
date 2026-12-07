
package main

import "fmt"

func main() {
    // 1. ARRAY
    fmt.Println("=== ARRAY: KATEGORI BARANG ===")

    var kategori [3]string = [3]string{
        "Elektronik",
        "Aksesoris",
        "Peralatan",
    }

    fmt.Println("Kategori:", kategori)
    fmt.Println("Kategori pertama:", kategori[0])

    // 2. SLICE
    fmt.Println("\n=== SLICE: DAFTAR BARANG ===")

    barang := []string{
        "Laptop",
        "Mouse",
        "Keyboard",
    }

    fmt.Println("Daftar barang:", barang)

    // Menambahkan barang
    barang = append(barang, "Monitor")

    fmt.Println("Setelah ditambahkan:", barang)
    fmt.Println("Jumlah barang:", len(barang))

    // 3. MAP
    fmt.Println("\n=== MAP: STOK BARANG ===")

    stok := map[string]int{
        "Laptop":   5,
        "Mouse":    10,
        "Keyboard": 7,
    }

    fmt.Println("Stok Laptop:", stok["Laptop"])
    fmt.Println("Stok Mouse:", stok["Mouse"])

    // Menambahkan data stok
    stok["Monitor"] = 4

    // Mengubah stok
    stok["Mouse"] = 15

    // Menghapus barang
    delete(stok, "Keyboard")

    fmt.Println("\nDaftar stok terbaru:")

    for nama, jumlah := range stok {
        fmt.Println(nama, ":", jumlah)
    }
}
