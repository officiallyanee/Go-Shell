package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
)

func main() {
	for {
		fmt.Fprint(os.Stdout, "$ ")
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
		commands := []string{"exit", "echo", "type"}
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}
		if command[:len(command)-1] == "exit" {
			os.Exit(0)
		}
		if len(command) > 4 && command[0:4] == "echo" {
			fmt.Fprintln(os.Stdout, command[5:len(command)-1])
			continue
		}
		if len(command) > 4 && command[0:4] == "type" {
			found := false
			for _, cmd := range commands {
				if len(command) > 5 && command[5:len(command)-1] == cmd {
					fmt.Fprintln(os.Stdout, cmd+" is a shell builtin")
					found = true
					break
				}
			}
			if len(command) > 5 && !found {
				path, err := exec.LookPath(command[5:len(command)-1])
				if err != nil {
					fmt.Println(command[5:len(command)-1] + ": not found")
					continue
				}
				fmt.Println(command[5:len(command)-1]+" is "+ path)
			}
			continue
		}
		fmt.Println(command[:len(command)-1] + ": command not found")
	}
}
