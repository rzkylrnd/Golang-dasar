
package main

import "fmt"

func main() {
    x := 5
    y := 7

    fmt.Println("Sama dengan:", x == y)
    fmt.Println("Tidak sama:", x != y)
    fmt.Println("Lebih besar:", x > y)
    fmt.Println("Lebih kecil:", x < y)
    fmt.Println("Lebih besar/sama:", x >= y)
    fmt.Println("Lebih kecil/sama:", x <= y)
}
