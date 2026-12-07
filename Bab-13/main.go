
package main

import "fmt"

type GameInfo interface {
	TampilkanInfo()
	Deskripsi() string
}

type MobileLegends struct {
	Genre  string
	Status string
}

type Sekiro struct {
	Genre  string
	Status string
}

// Method Mobile Legends
func (m MobileLegends) TampilkanInfo() {
	fmt.Println("Game: Mobile Legends")
	fmt.Println("Genre:", m.Genre)
	fmt.Println("Status:", m.Status)
}

func (m MobileLegends) Deskripsi() string {
	return "Mobile Legends adalah game " + m.Genre
}

// Method Sekiro
func (s Sekiro) TampilkanInfo() {
	fmt.Println("Game: Sekiro")
	fmt.Println("Genre:", s.Genre)
	fmt.Println("Status:", s.Status)
}

func (s Sekiro) Deskripsi() string {
	return "Sekiro adalah game " + s.Genre
}

// Fungsi menggunakan interface
func TampilkanGame(game GameInfo) {
	game.TampilkanInfo()
	fmt.Println(game.Deskripsi())
}

// Interface kosong
func CetakData(data interface{}) {
	fmt.Println("Data:", data)
}

func main() {
	ml := MobileLegends{
		Genre:  "MOBA",
		Status: "Dimainkan",
	}

	sekiro := Sekiro{
		Genre:  "Action Adventure",
		Status: "Belum Dimainkan",
	}

	fmt.Println("=== KATALOG GAME ===")
	TampilkanGame(ml)

	fmt.Println()
	TampilkanGame(sekiro)

	fmt.Println("\n=== INTERFACE KOSONG ===")
	CetakData("Mobile Legends")
	CetakData("Sekiro")
	CetakData(2019)
	CetakData(true)
}
