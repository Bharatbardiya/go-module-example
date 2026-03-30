package main

import (
	"fmt"

	"github.com/bharatbardiya/go-module-example/internal/color"
)

func main() {

	redColor := "I am red color"
	blueColor := "I am blue color"
	greenColor := "I am green color"

	fmt.Println(color.Text(redColor, color.Red))
	fmt.Println(color.Text(blueColor, color.UnderLine, color.Blue))
	fmt.Println(color.Text(greenColor, color.Bold, color.Green))
}
