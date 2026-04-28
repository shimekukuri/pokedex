package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	//commandTree := NewCommandMap()
	scanner := bufio.NewScanner(os.Stdin)
	dispatcher := NewDispatch()

	for {
		fmt.Print("Pokemon >")
		scanner.Scan()
		input := scanner.Text()
		i := cleanInput(input)
		dispatcher.Dispatch(i)
		//commandTree.dispatch(input)
	}
}
