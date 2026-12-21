package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"dbms/commands"
	"dbms/tasks"
)

func main() {
	if len(os.Args) == 3 && os.Args[1] == "--task" {
		if err := tasks.Run(os.Args[2], bufio.NewReader(os.Stdin), os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "ERROR:", err)
			os.Exit(2)
		}
		return
	}
	var fileName, query string
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--file":
			if i+1 < len(args) {
				i++
				fileName = args[i]
			}
		case "--query":
			for i+1 < len(args) && !strings.HasPrefix(args[i+1], "--") {
				i++
				if query != "" {
					query += " "
				}
				query += args[i]
			}
		}
	}
	query = strings.Trim(query, "'\"")
	if fileName == "" || query == "" {
		fmt.Println("usage: dbms --task <1|3|4|5|6.1|6.2|7> OR --file <file> --query \"SETADD|SETDEL|SET_AT value\"")
		os.Exit(1)
	}
	reply, err := commands.ExecuteQuery(fileName, query)
	if err != nil {
		fmt.Println("-> ERROR:", err)
		os.Exit(2)
	}
	fmt.Println("-> " + reply)
}
