package atm

import "fmt"

func ShowMenu() {
	fmt.Println("\n=== MENU ATM ===")
	fmt.Println("1. Cek Saldo")
	fmt.Println("2. Tarik Tunai")
	fmt.Println("3. Setor Tunai")
	fmt.Println("4. Keluar")
	fmt.Print("Pilih: ")
}
