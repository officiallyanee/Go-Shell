package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func parseInput(input string) []string {
    var args []string
    var currentArg strings.Builder
    
    inSingleQuotes := false
	inDoubleQuotes := false
	afterBackSlash := false
    argStarted := false 

    for _, r := range input {
        if r == '\'' && !inDoubleQuotes{
            inSingleQuotes = !inSingleQuotes
            argStarted = true
            continue
        }
		
		if afterBackSlash {
			afterBackSlash = false
			if r== '\\'{
				currentArg.WriteRune(r)
			} else{
				if len(currentArg.String())>0{
					args = append(args, currentArg.String())
				}
				currentArg.Reset()
				argStarted = false
			}
			continue
		}

		if r == '\\' &&!inSingleQuotes && !inDoubleQuotes{
			afterBackSlash = true
			continue
		}

		if r=='"' {
			inDoubleQuotes =!inDoubleQuotes
			argStarted = true
			continue
		}
        if r == ' ' &&!inSingleQuotes && !inDoubleQuotes{
            if argStarted {
                args = append(args, currentArg.String())
                currentArg.Reset()
                argStarted = false
            }
            continue
        }
        currentArg.WriteRune(r)
        argStarted = true
    }

    if argStarted {
        args = append(args, currentArg.String())
    }

    return args
}

func main() {
	for {
		fmt.Fprint(os.Stdout, "$ ")
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
		trimmedCommand := strings.TrimSpace(command)
		arg := parseInput(trimmedCommand)
		cmd := arg[0]
		args := arg[1:]
		commands := []string{"exit", "echo", "type","pwd"}
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}
		if command[:len(command)-1] == "exit" {
			os.Exit(0)
		}
		if len(command) > 4 && cmd == "echo" {
			op := strings.Join(args, " ")
			fmt.Fprintln(os.Stdout, op)
			continue
		}
		if cmd == "pwd" {
			path, err:=os.Getwd()
			if err == nil {
				fmt.Println(path)
			}
			continue
		}
		if len(command) > 2 && cmd == "cd" {
			if args[0] ==`~`{
				home, _ := os.UserHomeDir()
				os.Chdir(home)
				continue
			}
			_, err =os.Stat(args[0])
			if err ==nil {
				os.Chdir(args[0])
			} else {
				fmt.Println("cd: "+args[0]+ ": No such file or directory")
			}
			continue
		}
		if len(command) > 4 && cmd == "type" {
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
		_, err = exec.LookPath(cmd)
		if err == nil{
			c := exec.Command(cmd,args...)
			c.Stderr = os.Stderr
			c.Stdin = os.Stdin
			c.Stdout = os.Stdout
			err := c.Run()
			if err != nil {
				fmt.Println(cmd+ ": command not found")
			} 
			continue
		}
		fmt.Println(command[:len(command)-1] + ": command not found")
	}
}
