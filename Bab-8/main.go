
package main

import "fmt"

// 1. Function tanpa parameter dan return
func sapa() {
    fmt.Println("Welkam Dude!")
}

// 2. Function dengan parameter
func halo(nama string) {
    fmt.Println("Halo,", nama)
}

// 3. Function dengan return value
func tambah(a, b int) int {
    return a + b
}

// 4. Function dengan multiple return value
func hitung(a, b int) (int, int) {
    return a + b, a * b
}

// 5. Function dengan named return
func bagi(a, b int) (hasil int) {
    hasil = a / b
    return
}

func main() {
    fmt.Println("=== PRAKTIK FUNCTION GOLANG ===")

    // 1. Function sederhana
    sapa()

    // 2. Function dengan parameter
    halo("Rizky")

    // 3. Function dengan return value
    hasil := tambah(10, 5)
    fmt.Println("Hasil penjumlahan:", hasil)

    // 4. Multiple return value
    jumlah, perkalian := hitung(4, 5)
    fmt.Println("Hasil penjumlahan:", jumlah)
    fmt.Println("Hasil perkalian:", perkalian)

    // 5. Named return
    hasilBagi := bagi(20, 4)
    fmt.Println("Hasil pembagian:", hasilBagi)

    // 6. Function as Value
    ucapan := func(nama string) {
        fmt.Println("Selamat belajar,", nama)
    }

    ucapan("Golang")
}
