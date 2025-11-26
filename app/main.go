package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"atomicgo.dev/keyboard"
	"atomicgo.dev/keyboard/keys"
)

type Node struct {
    children map[rune]*Node 
    isEnd    bool          
}

func NewNode() *Node {
    return &Node{children: make(map[rune]*Node)}
}

type Trie struct {
    root *Node 
}

func InitTrie() *Trie {
    return &Trie{root: NewNode()}
}

// Helper to find the unique suffix
func (t *Trie) FindCompletion(prefix string) string {
    node := t.root
    
    // 1. Traverse down to the end of the current prefix
    for _, char := range prefix {
        if _, exists := node.children[char]; !exists {
            return "" // Prefix doesn't exist
        }
        node = node.children[char]
    }

    // 2. Find the unique continuation
    var completion strings.Builder
    
    // While there is exactly one child and we aren't at a completed word yet
    // (You can adjust logic here depending on if you want to autocomplete past a valid word)
    for len(node.children) == 1 && !node.isEnd {
        var nextChar rune
        var nextNode *Node
        
        // Get the only child
        for k, v := range node.children {
            nextChar = k
            nextNode = v
        }
        
        completion.WriteRune(nextChar)
        node = nextNode
    }

    // If we reached a valid word end, add a trailing space (standard shell behavior)
    if node.isEnd {
        completion.WriteRune(' ')
    }

    return completion.String()
}

func (t *Trie) Insert(word string) {
    node := t.root // Start at the root
    for _, char := range word {
        if _, exists := node.children[char]; !exists {
            node.children[char] = NewNode() // Create a new node
        }
        node = node.children[char] // Move to the child node
    }
    node.isEnd = true // Mark the end of the word
}

// Search checks if a word exists in the Trie
func (t *Trie) Search(word string) (bool, *Node) {
    node := t.root // Start at the root
    for _, char := range word { 
        if _, exists := node.children[char]; !exists { 
            return false, node// Word not found
        }
        node = node.children[char] // Move to the child node
    }
    return node.isEnd, node // Return true if it's an end of a word
}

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

		if currentArg.String() =="2>" || currentArg.String() =="2>>"{
			isErrRedirected =true
			path = strings.TrimSpace(input[i+1:])
			break
		}

		if currentArg.String() ==">" || currentArg.String() =="1>" ||currentArg.String() ==">>" || currentArg.String() =="1>>"{
			isRedirected =true
			path = strings.TrimSpace(input[i+1:])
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
		var input string
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
		trimmedCommand := strings.TrimSpace(command)
		if trimmedCommand == "" { continue }
		arg, isRedirected ,isErrRedirected, path:= parseInput(trimmedCommand)
		if len(arg) == 0 { continue }
		cmd := arg[0]
		args := arg[1:]
		commands := []string{"exit", "echo", "type","pwd"}

		autoCompleteTree :=InitTrie()
		for _, cmd := range commands {
			autoCompleteTree.Insert(cmd)
		}

		inputComplete := false

        _ = keyboard.Listen(func(key keys.Key) (stop bool, err error) {
            switch key.Code {
            case keys.CtrlC, keys.CtrlD:
                os.Exit(0) 
            
            case keys.Enter:
                fmt.Println() 
                inputComplete = true 
                return true, nil

            case keys.Backspace:
                if len(input) > 0 {
                    input = input[:len(input)-1]
                    fmt.Print("\b \b")
                }

            case keys.Tab:
                suffix := autoCompleteTree.FindCompletion(input)
                if len(suffix) > 0 {
                    input += suffix
                    fmt.Print(suffix)
                }
            case keys.Space:
                input += " "
                fmt.Print(" ")

            default:
                if len(key.Runes) > 0 {
                    char := string(key.Runes[0])
                    input += char
                    fmt.Print(char)
                }
            }
            return false, nil
        })

        if !inputComplete {
            continue
        }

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
				outfile, _ := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
                defer outfile.Close() 
                c.Stdout = outfile
			} else {
				c.Stdout = os.Stdout
			}
			if isErrRedirected {
				outfile, _ := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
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
