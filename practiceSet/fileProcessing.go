package practiceSet

import "fmt"

func FileProcessing() {
	defer fmt.Println("Closing Folder.")
	defer func() {
		r := recover()
		if r != nil {
			fmt.Println("Recovered from Panic:", r)
		}
	}()
	folder := []string{"Pollution", "Nature", "Aravali"}

	var userinput string
	fmt.Println("Enter file name to Search:")
	fmt.Scan(&userinput)

	for i := 0; i < len(folder); i++ {
		if userinput == folder[i] {
			fmt.Printf("File found %s at index %d", userinput, len(folder))
			fmt.Println("\nProcessing File...")
			return
		}

	}
	defer panic("File not found")
}
