package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Println("Not a quad function")
		return
	}
	content := string(input)
	content = strings.TrimRight(content, "\n")
	if len(content) == 0 {
		fmt.Println("Not a quad function")
		return
	}
	lines := strings.Split(content, "\n")
	y := len(lines)
	x := len(lines[0])
	runQuad := func(name string, x, y int) string {
		cmd := exec.Command("./"+name, strconv.Itoa(x), strconv.Itoa(y))
		var out bytes.Buffer
		cmd.Stdout = &out
		err := cmd.Run()
		if err != nil {
			return ""
		}
		return strings.TrimRight(out.String(), "\n")
	}
	matches := []string{}
	for _, name := range []string{"quadA", "quadB", "quadC", "quadD", "quadE"} {
		if runQuad(name, x, y) == content {
			matches = append(matches, fmt.Sprintf("[%s] [%d] [%d]", name, x, y))
		}
	}
	if len(matches) == 0 {
		fmt.Println("Not a quad function")
	} else {
		fmt.Println(strings.Join(matches, " || "))
	}
}
