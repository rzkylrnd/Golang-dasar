
package main

import "fmt"

// Function tanpa pointer
func ubahTanpaPointer(umur int) {
    umur = 20
}

// Function menggunakan pointer
func ubahDenganPointer(umur *int) {
    *umur = 20
}

func main() {
    fmt.Println("=== PRAKTIK POINTER GOLANG ===")

    // 1. Mengambil alamat variabel
    angka := 10
    ptr := &angka

    fmt.Println("\n=== ALAMAT VARIABEL ===")
    fmt.Println("Nilai angka:", angka)
    fmt.Println("Alamat angka:", &angka)
    fmt.Println("Pointer ptr:", ptr)

    // 2. Mengakses nilai melalui pointer
    fmt.Println("\n=== NILAI POINTER ===")
    fmt.Println("Nilai melalui pointer:", *ptr)

    // 3. Pointer pada function
    umur := 17

    ubahTanpaPointer(umur)
    fmt.Println("\nUmur tanpa pointer:", umur)

    ubahDenganPointer(&umur)
    fmt.Println("Umur dengan pointer:", umur)

    // 4. Pointer menggunakan new
    angkaBaru := new(int)
    *angkaBaru = 50

    fmt.Println("\n=== POINTER NEW ===")
    fmt.Println("Nilai pointer baru:", *angkaBaru)
}
