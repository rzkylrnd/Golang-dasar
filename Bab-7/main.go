
package main

import "fmt"

func main() {
    // 1. If, Else If, Else
    fmt.Println("=== IF ELSE ===")

    nilai := 85

    if nilai >= 90 {
        fmt.Println("Nilai A")
    } else if nilai >= 80 {
        fmt.Println("Nilai B")
    } else {
        fmt.Println("Nilai C")
    }

    // 2. Switch
    fmt.Println("\n=== SWITCH ===")

    hari := "Senin"

    switch hari {
    case "Senin":
        fmt.Println("Awal minggu")
    case "Sabtu", "Minggu":
        fmt.Println("Weekend")
    default:
        fmt.Println("Hari biasa")
    }

    // 3. For Standar
    fmt.Println("\n=== FOR STANDAR ===")

    for i := 1; i <= 5; i++ {
        fmt.Println("Perulangan ke:", i)
    }

    // 4. For Tanpa Kondisi
    fmt.Println("\n=== FOR TANPA KONDISI ===")

    counter := 1

    for {
        if counter > 5 {
            break
        }

        fmt.Println("Counter:", counter)
        counter++
    }

    // 5. For dengan Range
    fmt.Println("\n=== FOR RANGE ===")

    angka := []int{10, 20, 30, 40}

    for index, value := range angka {
        fmt.Println("Index:", index, "Value:", value)
    }
}
