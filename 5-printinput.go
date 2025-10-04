package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func PrintInputFile(path string) {
	file, err := os.Open(path)
	if err != nil {
		fmt.Println("ERROR: invalid data format, can't print file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		trim := strings.TrimSpace(line)
		//ignorer commentaires simples #
		if strings.HasPrefix(trim, "#") && !strings.HasPrefix(trim, "##") {
			continue
		}
		fmt.Println(line)
	}
	fmt.Println()
}
