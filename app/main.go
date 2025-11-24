package main

import (
	"fmt"
	"os"
	"bufio"
)

func main() {
	for {
		fmt.Fprint(os.Stdout, "$ ")
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}
		if command[:len(command)-1] == "exit" {
			os.Exit(0)
		}
		if command[0:4] == "echo" {
			fmt.Fprintln(os.Stdout,command[5:len(command)-1] )
			continue
		} 
		fmt.Println(command[:len(command)-1] + ": command not found")
	}
}
