package message

import "fmt"

func main() {
	var msg string

	fmt.Print("Andika message yako: ")
	fmt.Scanln(&msg) // kusoma input kutoka terminal

	fmt.Println("Ujumbe wako ni:", msg)
}
