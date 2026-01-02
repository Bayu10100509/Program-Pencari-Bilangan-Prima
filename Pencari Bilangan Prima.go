package main

import "fmt"

func main() {
	var pilihan int
	for {
		var awal, akhir int

		fmt.Print("Program Pencari Bilangan Prima \n")
		fmt.Print("\n")

		//kode ini untuk memasukan angka awal untuk di cari
		fmt.Print("masukan Angka awal : ")
		_, err1 := fmt.Scan(&awal)

		//kode ini untuk memasukan angka akhir sebagai batas
		fmt.Print("masukan Angka akhir : ")
		_, err2 := fmt.Scan(&akhir)

		//validasi data
		if err1 != nil || err2 != nil {
			fmt.Println("Input harus berupa angka, bukan huruf!")
			fmt.Scanln()
		} else if awal < 0 || akhir < 0 {
			fmt.Println("Input tidak boleh bilangan negatif")
		} else if awal > akhir {
			fmt.Println("Batas awal tidak boleh lebih besar dari batas akhir")

		//proses
		} else {
			fmt.Println("Bilangan prima antara", awal, "sampai", akhir, "adalah:")

			for n := awal; n <= akhir; n++ {
				if n <= 1 {
					continue
				}

				// pengecek bilangan prima
				isPrima := true
				for i := 2; i*i <= n; i++ {
					if n%i == 0 {
						isPrima = false
						break
					}
				}

				if isPrima {
					fmt.Print(n, " ")
				}
			}
			fmt.Println()

			// pengulang program
			fmt.Print("\nKetik 1 untuk mengulang, ketik 0 untuk selesai : ")
			fmt.Scan(&pilihan)

			if pilihan == 0 {
				fmt.Println("program selesai.. Terima kasih")
				break
			}

		}

	}

}
