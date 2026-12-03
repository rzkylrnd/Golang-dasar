
package main

import "fmt"

func main() {
    // String
    var nama string = "Rizky"

    // Integer
    var umur int = 17

    // Float
    var tinggi float64 = 160.5

    // Boolean
    var pelajar bool = true

    // Zero Value
    var angka int

    fmt.Println("=== BIODATA ===")
    fmt.Println("Nama:", nama)
    fmt.Println("Umur:", umur)
    fmt.Println("Tinggi:", tinggi)
    fmt.Println("Pelajar:", pelajar)
    fmt.Println("Zero Value:", angka)

    // Konversi tipe data
    var nilai int = 90
    var hasil float64 = float64(nilai)

    fmt.Println("Nilai:", hasil)
}
