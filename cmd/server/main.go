package main

import (
	"fmt"
	"bufio"
	"os"
	"strconv"
	"strings"

	"atm-console-go/internal/atm"
	"atm-console-go/internal/service"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Masukkan PIN: ")
	pin, _ := reader.ReadString('\n')
	pin = strings.TrimSpace(pin)

	acc, err := service.Login(pin)
	if err != nil {
		fmt.Println("❌", err.Error())
		return
	}

	for {
		atm.ShowMenu()

		input, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(input)

		switch choice {
		case "1":
			fmt.Println("Saldo:", acc.Saldo)

		case "2":
			fmt.Print("Jumlah tarik: ")
			val, _ := reader.ReadString('\n')
			amount, _ := strconv.Atoi(strings.TrimSpace(val))

			if err := service.TarikTunai(acc, amount); err != nil {
				fmt.Println("❌", err.Error())
			} else {
				fmt.Println("✅ Tarik tunai berhasil")
			}

		case "3":
			fmt.Print("Jumlah setor: ")
			val, _ := reader.ReadString('\n')
			amount, _ := strconv.Atoi(strings.TrimSpace(val))

			service.SetorTunai(acc, amount)
			fmt.Println("✅ Setor tunai berhasil")

		case "4":
			fmt.Println("Terima kasih 🙏")
			return

		default:
			fmt.Println("Pilihan tidak valid")
		}
	}
}
