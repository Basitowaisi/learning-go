package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	content := "This needs to go in a file - Basit Owaisi"

	file, err := os.Create("./myfile.txt")

	// if err != nil {
	// 	panic("Error Creating a file, exiting...")
	// }

	checkNilError(err)

	len, err := io.WriteString(file, content)

	// if err != nil {
	// 	panic(err)
	// }
	checkNilError(err)

	fmt.Println("Length: ", len)

	file.Close()
	ReadFile("./myfile.txt")

}

func ReadFile(filename string) {
	fileData, err := os.ReadFile(filename)

	checkNilError(err)

	fmt.Println(string(fileData))

}

func checkNilError(err error) {
	if err != nil {
		panic(err)
	}
}
