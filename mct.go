package main

import (
	"bufio"
	"flag"
	"fmt"
	"mct/hashes"
	"os"
	"strings"
)

func main() {
	hashfile := flag.String("file", "example.txt", "")
	wordlist := flag.String("wordlist", "wordlist.txt", "")
	format := flag.String("format", "sha256", "")
	flag.Parse()
	hfile, err := os.ReadFile(*hashfile)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	hash := strings.TrimSpace(string(hfile))
	wordsfile, err := os.Open(*wordlist)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	defer wordsfile.Close()
	scanner := bufio.NewScanner(wordsfile)
	for scanner.Scan() {
		word := scanner.Text()
		hashes.CheckPassword(hash, word, *format)
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error: ", err)
	}
}
