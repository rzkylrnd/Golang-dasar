
package main

import "fmt"

func main() {
    // Konstanta
    const namaToko string = "Toko Rizky"
    const pajak float64 = 0.10
    const hargaProduk = 50000

    // Variabel
    var jumlah int = 2

    // Perhitungan
    subtotal := hargaProduk * jumlah
    totalPajak := float64(subtotal) * pajak
    totalHarga := float64(subtotal) + totalPajak

    // Output
    fmt.Println("=== STRUK PEMBELIAN ===")
    fmt.Println("Nama Toko    :", namaToko)
    fmt.Println("Harga Produk :", hargaProduk)
    fmt.Println("Jumlah       :", jumlah)
    fmt.Println("Subtotal     :", subtotal)
    fmt.Println("Pajak        :", totalPajak)
    fmt.Println("Total Harga  :", totalHarga)
}
