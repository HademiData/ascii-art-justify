package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"golang.org/x/term"
)

// ----------- PARSER ----------------

func parseBanner(banner []string) map[rune][]string {
	charMap := make(map[rune][]string)
	var block []string
	code := 32 //ASCII space

	for _, line := range banner {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			if len(block) > 0 {
				charMap[rune(code)] = block
				block = []string{}
				code++
			}
		} else {
			block = append(block, line)
		}
	}
	if len(block) > 0 {
		charMap[rune(code)] = block
	}
	return charMap
}

func getTerminalWidthLinux() int {
	cmd := exec.Command("stty", "size")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	if err != nil {
		return 80 //default terminal size
	}
	parts := strings.Fields(string(out))
	if len(parts) < 2 {
		return 80
	}
	width, _ := strconv.Atoi(parts[1])

	return width

}

// ------------------- PRINT TO TERMINAL -------------------
// ----------- PRINT TO TERMINAL -------------------
func printBannerToArt(text string, charMap map[rune][]string, align string) {
	AsciiLines := strings.Split(text, "\n")


	// termWidth := getTerminalWidthLinux()
	termWidth, _, _ := term.GetSize(int(os.Stdout.Fd()))
	fmt.Print(termWidth)

	for _, line := range AsciiLines {
		if line == "" {
			fmt.Println()
			continue
		}

		asciiWidth := getAsciiWidth(line, charMap) // The total width of the line 
		padLeft := 0 // Variable to control the padding from left
		extraSpace := 0 // for justify alignment option

		// Calculate padding based on alignment
		switch align {
		case "center":
			padLeft = (termWidth - asciiWidth) / 2
		case "right":
			padLeft = termWidth - asciiWidth
		case "justify":
			words := strings.Fields(line)
			if len(words) > 1 {
				// Total width of words without spaces
				wordWidth := 0
				for _, w := range words {
					wordWidth += getAsciiWidth(w, charMap)
				}
				extraSpace = (termWidth - wordWidth) / (len(words) - 1)
			} else {
				padLeft = 0
			}
		default: // left
			padLeft = 0
		}
		if padLeft < 0 {
			padLeft = 0
		}

		// Prepare the line for justify if needed
		var lineBlocks [][]string
		if align == "justify" {
			words := strings.Fields(line)
			for _, w := range words {
				var wordBlock []string
				for row := 0; row < 8; row++ {
					s := ""
					for _, c := range w {
						if block, ok := charMap[c]; ok {
							if row < len(block) {
								s += block[row]
							} else {
								s += strings.Repeat(" ", len(block[0]))
							}
						} else {
							s += " "
						}
					}
					wordBlock = append(wordBlock, s)
				}
				lineBlocks = append(lineBlocks, wordBlock)
			}
		}

		// Print row by row
		for row := 0; row < 8; row++ {
			fmt.Print(strings.Repeat(" ", padLeft))

			if align == "justify" && len(lineBlocks) > 0 {
				for i, word := range lineBlocks {
					fmt.Print(word[row])
					if i != len(lineBlocks)-1 {
						fmt.Print(strings.Repeat(" ", extraSpace))
					}
				}
			} else {
				for _, c := range line {
					if block, ok := charMap[c]; ok {
						if row < len(block) {
							fmt.Print(block[row])
						} else {
							fmt.Print(strings.Repeat(" ", len(block[0])))
						}
					} else {
						fmt.Print(" ")
					}
				}
			}
			fmt.Println()
		}
	}
}

func main() {

	if len(os.Args) != 4 {
		log.Fatal("\nUsage: go run . [OPTION] [STRING] [BANNER]\n\nEX: go run . --align=right something standard")
	}

	//------------ OPTIONS ----------------
	options := os.Args[1]

	if !strings.HasPrefix(options, "--align=") {
		log.Fatal("\nUsage: go run . [OPTION] [STRING] [BANNER]\n\nEX: go run . --align=right something standard")
	}

	alignType := strings.TrimPrefix(options, "--align=")
	if alignType != "left" && alignType != "right" && alignType != "center" && alignType != "justify" {
		log.Fatal("\nUsage: go run . [OPTION] [STRING] [BANNER]\n\nEX: go run . --align=right something standard")
	}

	//---------- INPUT TEXT ----------------
	inputText := strings.ReplaceAll(os.Args[2], "\\n", "\n")

	//--------- BANNER FILE-----------------
	bannerFile := os.Args[3] + ".txt"

	buffer, err := os.ReadFile(bannerFile)

	if err != nil {
		log.Fatal("Error reading Banner file: ", err)
	}
	banner := strings.Split(string(buffer), "\n")

	charMap := parseBanner(banner)

	printBannerToArt(inputText, charMap, alignType)

}

func getAsciiWidth(AsciiLine string, charMap map[rune][]string) int {
	width := 0

	for _, c := range AsciiLine {
		block := charMap[c]
		width += len(block[0])
	}

	return width
}
