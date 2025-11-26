package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func parseInput(input string) ([]string, bool,bool, string) {
    var args []string
    var currentArg strings.Builder
    
    inSingleQuotes := false
	inDoubleQuotes := false
	afterBackSlash := false
    argStarted := false 
	isRedirected :=false
	isErrRedirected := false
	path:=""

    for i, r := range input {

		if afterBackSlash {
			afterBackSlash = false
			if inDoubleQuotes{
				if (!(r=='"' || r =='\\')){
					currentArg.WriteRune('\\')
				} 
			}
			currentArg.WriteRune(r)
			argStarted = true
			continue
		}

        if r == '\'' && !inDoubleQuotes{
            inSingleQuotes = !inSingleQuotes
            argStarted = true
            continue
        }

		if r=='"' && !inSingleQuotes{
			inDoubleQuotes =!inDoubleQuotes
			argStarted = true
			continue
		}

		if r == '\\' &&!inSingleQuotes {
			afterBackSlash = true
			continue
		}

		if currentArg.String() =="2>" {
			isErrRedirected =true
			path = input[i+1:]
			break
		}

		if currentArg.String() ==">" || currentArg.String() =="1>" ||currentArg.String() ==">>" || currentArg.String() =="1>>"{
			isRedirected =true
			path = input[i+1:]
			break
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

    if argStarted && !isRedirected && !isErrRedirected{
        args = append(args, currentArg.String())
    }

    return args, isRedirected, isErrRedirected, path
}

func main() {
	for {
		fmt.Fprint(os.Stdout, "$ ")
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
		trimmedCommand := strings.TrimSpace(command)
		arg, isRedirected ,isErrRedirected, path:= parseInput(trimmedCommand)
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
			if isRedirected{
				file, _ := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
				defer file.Close() 
				_, _ = file.WriteString(op + "\n"); 
			} else{
				fmt.Fprintln(os.Stdout, op)
			}
			if isErrRedirected{
				file, _ := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
				defer file.Close()  
			} 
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
			if isRedirected {
				outfile, err := os.Create(path)
                if err != nil {
                    fmt.Println("Error opening file:", err)
                    continue
                }
                defer outfile.Close() 
                c.Stdout = outfile
			} else {
				c.Stdout = os.Stdout
			}
			if isErrRedirected {
				outfile, err := os.Create(path)
                if err != nil {
                    fmt.Println("Error opening file:", err)
                    continue
                }
                defer outfile.Close() 
                c.Stderr = outfile
			} else {
				c.Stderr = os.Stderr
			}
			_ = c.Run()
			continue
		}
		fmt.Println(command[:len(command)-1] + ": command not found")
	}
}
