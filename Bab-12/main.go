
package main

import "fmt"

type Game struct {
	Nama   string
	Genre  string
	Status string
}

// Method sederhana
func (g Game) TampilkanInfo() {
	fmt.Println("Nama:", g.Nama)
	fmt.Println("Genre:", g.Genre)
	fmt.Println("Status:", g.Status)
}

// Method dengan return value
func (g Game) Deskripsi() string {
	return g.Nama + " merupakan game bergenre " + g.Genre
}

// Value receiver: hanya mengubah salinan data
func (g Game) UbahStatusSementara(status string) {
	g.Status = status
}

// Pointer receiver: mengubah data asli
func (g *Game) UbahStatus(status string) {
	g.Status = status
}

func main() {
	game1 := Game{
		Nama:   "Mobile Legends",
		Genre:  "MOBA",
		Status: "Belum Dimainkan",
	}

	game2 := Game{
		Nama:   "Sekiro",
		Genre:  "Action Adventure",
		Status: "Belum Dimainkan",
	}

	fmt.Println("=== INFORMASI GAME ===")
	game1.TampilkanInfo()
	fmt.Println()

	game2.TampilkanInfo()

	fmt.Println("\n=== METHOD RETURN VALUE ===")
	fmt.Println(game1.Deskripsi())
	fmt.Println(game2.Deskripsi())

	fmt.Println("\n=== VALUE RECEIVER ===")
	game1.UbahStatusSementara("Dimainkan")
	fmt.Println("Status:", game1.Status)

	fmt.Println("\n=== POINTER RECEIVER ===")
	game1.UbahStatus("Dimainkan")
	fmt.Println("Status:", game1.Status)
}
