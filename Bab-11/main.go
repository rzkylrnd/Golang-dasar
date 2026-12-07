
package main

import "fmt"

type Developer struct {
	Nama   string
	Negara string
}

type Game struct {
	Nama      string
	Genre     string
	TahunRilis int
	Developer Developer
	Status    string
}

// Mengubah status game menggunakan pointer ke struct
func ubahStatus(game *Game, status string) {
	game.Status = status
}

func main() {
	// Membuat variabel dari struct
	var game1 Game
	game1.Nama = "Mobile Legends"
	game1.Genre = "MOBA"
	game1.TahunRilis = 2016
	game1.Developer = Developer{
		Nama:   "Moonton",
		Negara: "China",
	}
	game1.Status = "Dimainkan"

	// Membuat struct literal
	game2 := Game{
		Nama:       "Sekiro",
		Genre:      "Action Adventure",
		TahunRilis: 2019,
		Developer: Developer{
			Nama:   "FromSoftware",
			Negara: "Japan",
		},
		Status: "Belum Dimainkan",
	}

	// Mengakses field struct
	fmt.Println("=== KATALOG GAME ===")
	fmt.Println("Game 1:", game1.Nama)
	fmt.Println("Genre:", game1.Genre)
	fmt.Println("Developer:", game1.Developer.Nama)
	fmt.Println("Negara:", game1.Developer.Negara)
	fmt.Println("Status:", game1.Status)

	fmt.Println()

	fmt.Println("Game 2:", game2.Nama)
	fmt.Println("Genre:", game2.Genre)
	fmt.Println("Developer:", game2.Developer.Nama)
	fmt.Println("Negara:", game2.Developer.Negara)
	fmt.Println("Status:", game2.Status)

	// Mengubah data menggunakan pointer
	ubahStatus(&game2, "Dimainkan")

	fmt.Println()
	fmt.Println("=== STATUS SETELAH DIUBAH ===")
	fmt.Println(game2.Nama, ":", game2.Status)
}
