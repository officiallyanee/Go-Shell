package main

import (
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"

	"atomicgo.dev/keyboard"
	"atomicgo.dev/keyboard/keys"
)


func findExecutables()([]string) {
	pathEnv := os.Getenv("PATH")
	dirs := strings.Split(pathEnv, string(os.PathListSeparator))

	executables := []string{}

	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue 
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}

			info, err := entry.Info()
			if err != nil {
				continue
			}

			mode := info.Mode()

			if mode&0111 != 0 { 
				executables = append(executables, entry.Name())

			}
		}
	}

	return  executables;
}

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

func (t *Trie) FindCompletion(prefix string) ([]string) {
    node := t.root

    for _, char := range prefix {
        if _, exists := node.children[char]; !exists {
            return []string {}
        }
        node = node.children[char]
    }

     var results []string
    var dfs func(n *Node, suffix []rune)

    dfs = func(n *Node, suffix []rune) {
        if n.isEnd {
            results = append(results, prefix+string(suffix))
        }

		 keys := make([]rune, 0, len(n.children))
        for k := range n.children {
            keys = append(keys, k)
        }
        sort.Slice(keys, func(i, j int) bool {
            return keys[i] < keys[j]
        })

        for ch, child := range n.children {
            dfs(child, append(suffix, ch))
        }
    }

    dfs(node, []rune{})

	sort.Slice(results, func(i, j int) bool {
		if results[i] != results[j] {
			return results[i] < results[j]
		}

		return len(results[i]) < len(results[j])
	})


    return results
}

func (t *Trie) Insert(word string) {
    node := t.root 
    for _, char := range word {
        if _, exists := node.children[char]; !exists {
            node.children[char] = NewNode() 
        }
        node = node.children[char] 
    }
    node.isEnd = true 
}

func (t *Trie) Search(word string) (bool, *Node) {
    node := t.root 
    for _, char := range word { 
        if _, exists := node.children[char]; !exists { 
            return false, node
        }
        node = node.children[char]
    }
    return node.isEnd, node 
}

func parseInput(input string) ([]string, bool,bool, bool, string) {
    var args []string
    var currentArg strings.Builder
    inSingleQuotes := false
	inDoubleQuotes := false
	afterBackSlash := false
	isSinglePiped :=false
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

		if currentArg.String()=="|"{
			isSinglePiped=true
			path = strings.TrimSpace(input[i+1:])
			break
		}

		if currentArg.String() ==">>" || currentArg.String() =="1>>"{
			isRedirected =true
			path = strings.TrimSpace(input[i+1:])
			break
		}

		if (currentArg.String() ==">" &&(currentArg.String()+string(input[i+1]))!=">>")|| (currentArg.String() =="1>"&&(currentArg.String()+string(input[i+1]))!="1>") {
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

    if argStarted && !isRedirected && !isErrRedirected &&!isSinglePiped{
        args = append(args, currentArg.String())
    }

    return args, isRedirected, isErrRedirected, isSinglePiped,path
}


func main() {
	commands := []string{"exit", "echo", "type","pwd"}
	autoCompleteTree :=InitTrie()
	executables:= findExecutables()
	var lastKey string
	isCommonPrefix := false
	for _, cmd := range commands {
		autoCompleteTree.Insert(cmd)
	} 
	for _, exec := range executables{
		autoCompleteTree.Insert(exec)
	}
	for {
		inputComplete := false
		fmt.Fprint(os.Stdout, "$ ")
		var input string
        err := keyboard.Listen(func(key keys.Key) (stop bool, err error) {

            switch key.Code {
            case keys.CtrlC, keys.CtrlD:
                os.Exit(0) 
            
            case keys.Enter,keys.CtrlJ:
				fmt.Println()
                inputComplete = true 
                return true, nil

            case keys.Backspace:
                if len(input) > 0 {
                    input = input[:len(input)-1]
                    fmt.Print("\b \b")
					os.Stdout.Sync()
                }

            case keys.Tab:
                suffix := autoCompleteTree.FindCompletion(input)
                if len(suffix) == 1 {
                    extra := suffix[0][len(input):]  
					input = suffix[0]+" " 
					fmt.Print(extra + " ") 
					isCommonPrefix=false  
                }  else if( lastKey==keys.Tab.String() && len(suffix)>1 && !isCommonPrefix){
					completions := strings.Join(suffix, "  ")
					fmt.Println()
					fmt.Println(completions)
					fmt.Print("$ "+input)
					os.Stdout.Sync()
				}else if( len(suffix)>1 ) {
					smallestSuffix:=suffix[0]
					fmt.Print("\x07")
					for _, r := range suffix{
						if strings.HasPrefix(r, smallestSuffix) {
							isCommonPrefix=true
						} else {
							isCommonPrefix=false
							break
						}
					}
					if(isCommonPrefix){
						extra := suffix[0][len(input):]  
						input = suffix[0]
						fmt.Print(extra ) 
					}
				}else {
					fmt.Print("\x07")
					os.Stdout.Sync()
				}
            case keys.Space:
                input += " "
                fmt.Print(" ")
				os.Stdout.Sync()

            default:
				if len(key.Runes) == 1 && (key.Runes[0] == '\n' || key.Runes[0] == '\r') {
					fmt.Println()
					inputComplete = true
					return true, nil
				}
                for _, r := range key.Runes {
					if r == '\n' || r == '\r' {
						fmt.Println()
						inputComplete = true
						return true, nil
					}
                    char := string(r)
                    input += char
                    fmt.Print(char)
					os.Stdout.Sync()
                } 
            }
			lastKey=key.Code.String()
            return false, nil
        })
		if err != nil {
            os.Exit(0) 
        }

        if !inputComplete {
            continue
        }
		trimmedCommand := strings.TrimSpace(input)
		if trimmedCommand == "" { continue }
		arg, isRedirected ,isErrRedirected, isSinglePiped,path:= parseInput(trimmedCommand)
		if len(arg) == 0 { continue }
		cmd := arg[0]
		args := arg[1:]


		if input == "exit" {
			os.Exit(0)
		}
		if len(input) > 4 && cmd == "echo" {
			op := strings.Join(args, " ")
			if isSinglePiped{
				c1:= exec.Command("echo",args...)
				pipe,_:=c1.StdoutPipe()
				arg2, _,_, _,_:= parseInput(path)
				c2 := exec.Command(arg2[0],arg2[1:]...)
				c2.Stdin =pipe
				c1.Start()
				c2.Start()
				c1.Wait()
				c2.Wait()
				continue
			}
			if isRedirected{
				file, err:= os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
				if err == nil {
                    file.WriteString(op + "\n")
                    file.Close() 
                } else{
					fmt.Fprintln(os.Stdout, op)
				}
			} else{
				fmt.Fprintln(os.Stdout, op)
			}
			if isErrRedirected{
				file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
				if err == nil {
					file.Close() 
				} 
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
		if len(input) > 2 && cmd == "cd" {
			if args[0] ==`~`{
				home, _ := os.UserHomeDir()
				os.Chdir(home)
				continue
			}
			_, err :=os.Stat(args[0])
			if err ==nil {
				os.Chdir(args[0])
			} else {
				fmt.Println("cd: "+args[0]+ ": No such file or directory")
			}
			continue
		}
		if len(input) > 4 && cmd == "type" {
			found := false
			for _, command:= range commands {
				if len(input) > 5 && args[0] == command{
					fmt.Fprintln(os.Stdout, command+" is a shell builtin")
					found = true
					break
				}
			}
			if len(input) > 5 && !found {
				path, err := exec.LookPath(args[0])
				if err != nil {
					fmt.Println(args[0] + ": not found")
					continue
				}
				fmt.Println(args[0]+" is "+ path)
			}
			continue
		} 
		_, err = exec.LookPath(cmd)
		if err == nil{
			c := exec.Command(cmd,args...)
			c.Stdin = os.Stdin
			var stdoutFile *os.File
            var stderrFile *os.File
			if isSinglePiped{
				c1:= exec.Command(cmd,args...)
				pipe,_:=c1.StdoutPipe()
				arg2, _,_, _,_:= parseInput(path)
				c2 := exec.Command(arg2[0],arg2[1:]...)
				c2.Stdin =pipe
				c2.Stdout=os.Stdout
				c1.Start()
				c2.Start()
				c1.Wait()
				c2.Wait()
			}else{
			if isRedirected {
				outfile, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
                if err == nil {
                    stdoutFile = outfile
                    c.Stdout = outfile
				} else{
					c.Stdout=os.Stdout
				}
			} else {
				c.Stdout = os.Stdout 
			}
			if isErrRedirected {
				f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
                if err == nil {
                    stderrFile = f
                    c.Stderr = f
                } else {
					c.Stderr=os.Stderr
				}
			} else {
				c.Stderr = os.Stderr
			}
			_= c.Run()
		
			if stdoutFile != nil {
                stdoutFile.Close()
            }
            if stderrFile != nil {
                stderrFile.Close()
            }
		}
			continue
		}
		fmt.Fprintln(os.Stdout, cmd+": command not found")

	}
}
