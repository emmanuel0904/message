package message

import "fmt"

func Mhina() {
	var msg string

	fmt.Print("Andika message yako: ")
	fmt.Scanln(&msg)

	fmt.Println("Ujumbe wako ni:", msg)
}
