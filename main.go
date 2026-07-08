package main

import (
	"asciiart/generate"
	"asciiart/readbanner"
	"asciiart/validate"
	"fmt"
	"os"
)

func main() {

	//check the command
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . <TEXT> [FONT]")
		return
	}

	inputText := os.Args[1]
	if inputText == "" {
		return
	}
	if inputText == "\\n" {
		fmt.Println("")
		return
	}

	//use  standard banner or use selected banner
	banner := "standard.txt"
	if len(os.Args) > 2 {
		banner = os.Args[2] + ".txt"
	}

	//read file content
	bannerContent, bannerError := readbanner.ReadBanner(banner)
	if bannerError != nil {
		fmt.Println(bannerError)
		return
	}


	//validate input
	inputSlice := validate.ValidateInput(inputText)

	result:=generate.GenerateArt(bannerContent, inputSlice)

	fmt.Println(result)
}
