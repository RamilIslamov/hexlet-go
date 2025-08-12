package main

import (
	"env/greeting"
	"fmt"
	"github.com/fatih/color"
	"github.com/sirupsen/logrus"
)

func main() {
	color.Red("Hello")
	logrus.Println(greeting.Hello())
	fmt.Fprintf(color.Output, "Windows support: %s", color.GreenString("PASS"))
}
