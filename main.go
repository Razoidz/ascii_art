package main

import (
	"fmt"
	"os"
	"strings"
)

// func usage() {
// 	fmt.Println("Usage: go run . [--output=file.txt] [substring] [string] [banner file optional]")
// 	fmt.Println("Example: go run . --output=out.txt  hello world standard.txt")
// }

// // --------------------- MAIN ---------------------
// func main() {
// 	// Parse arguments
// 	file, input, bannerFile, err := parseArgs()
// 	if err != nil {
// 		// Print usage if error
// 		usage()
// 		return
// 	}

// 	// Load banner file
// 	banner, err := loadBanner(bannerFile)
// 	if err != nil {
// 		fmt.Println("Error loading banner file:", err)
// 		return
// 	}

// 	// Generate ASCII
// 	asciiOutput := generateASCII(input, banner)

// 	// Output
// 	handleOutput(asciiOutput, file)
// }

// // --------------------- PARSE ARGS ---------------------
// func parseArgs() (file, input, bannerFile string, err error) {
// 	if len(os.Args) < 2 {
// 		return "", "", "", fmt.Errorf("not enough arguments")
// 	}

// 	file = ""
// 	bannerFile = "standard.txt"
// 	var inputs []string

// 	for _, arg := range os.Args[1:] {
// 		if strings.HasPrefix(arg, "--output=") {
// 			file = strings.TrimPrefix(arg, "--output=")
// 		} else {
// 			inputs = append(inputs, arg)
// 		}
// 	}

// 	if len(inputs) == 0 {
// 		return "", "", "", fmt.Errorf("missing input string")
// 	}

// 	// Check if last argument is a banner file
// 	last := inputs[len(inputs)-1]
// 	if last == "standard" || last == "shadow" || last == "thinkertoy" || strings.HasSuffix(last, ".txt") {
// 		bannerFile = last
// 		if !strings.HasSuffix(bannerFile, ".txt") {
// 			bannerFile += ".txt"
// 		}
// 		inputs = inputs[:len(inputs)-1]
// 	}

// 	input = strings.Join(inputs, " ")

// 	return file, input, bannerFile, nil
// }

// // --------------------- LOAD BANNER ---------------------
// func loadBanner(filename string) ([]string, error) {
// 	data, err := os.ReadFile(filename)
// 	if err != nil {
// 		return nil, err
// 	}
// 	lines := strings.Split(string(data), "\n")
// 	return lines, nil
// }

// // --------------------- GENERATE ASCII ---------------------
// func generateASCII(input string, banner []string) string {
// 	const height = 9
// 	var result strings.Builder
// 	lines := strings.Split(input, "\n")

// 	for _, line := range lines {
// 		if line == "" {
// 			result.WriteByte('\n')
// 			continue
// 		}

// 		for row := 0; row < height; row++ {
// 			for _, ch := range line {
// 				if ch < 32 || ch > 126 {
// 					continue
// 				}
// 				index := (int(ch)-32)*height + row
// 				result.WriteString(banner[index])
// 			}
// 			result.WriteByte('\n')
// 		}
// 	}

// 	return result.String()
// }

// // --------------------- HANDLE OUTPUT ---------------------
// func handleOutput(output, file string) {
// 	if file == "" {
// 		fmt.Print(output)
// 		return
// 	}

// 	err := os.WriteFile(file, []byte(output), 0644)
// 	if err != nil {
// 		fmt.Println("Warning: could not write to file. Outputting to terminal instead.")
// 		fmt.Print(output)
// 	}
// }

// func usage() {
// 	fmt.Println("Usage: go run . [string] ")
// 	fmt.Println("Example: go run . hello world ")
// }

// func main() {
// 	if len(os.Args) != 2 {
// 		usage()
// 		return
// 	}

// 	input := os.Args[1]
// 	input = strings.ReplaceAll(input, `\n`, "\n")

// 	data, err := os.ReadFile("standard.txt")
// 	if err != nil {
// 		usage()
// 		return
// 	}
// 	bannerLines := strings.Split(string(data), "\n")
// 	//banner := string(data)
// 	result, err := asciiArt(input, bannerLines)
// 	if err != nil {
// 		fmt.Print("Error", err)
// 		return
// 	}
// 	fmt.Print(result)
// 	//fmt.Print(asciiArt(input,banner))
// }
// func asciiArt(input string, bannerLines []string) (string, error) {
// 	if input == "" {
// 		return "", nil
// 	}

// 	lines := strings.Split(input, "\n")

// 	var result strings.Builder
// 	prevWasempty := false

// 	for _, line := range lines {

// 		if line == "" {
// 			if !prevWasempty {
// 				result.WriteByte('\n')
// 				prevWasempty = true
// 			}
// 			continue
// 		}
// 		prevWasempty = false
// 		for row := 0; row < 8; row++ {
// 			for _, char := range line {
// 				if char < 32 || char > 126 {
// 					continue
// 				}
// 				result.WriteString(bannerLines[row+int(char-' ')*9+1])
// 			}
// 			result.WriteByte('\n')
// 		}
// 	}
// 	return result.String(), nil
// }


// func main(){
// 	if len(os.Args) != 2{
// 		fmt.Print("Argument Error")
// 		return
// 	}
// 	input:= os.Args[1]
// 	input = strings.ReplaceAll(input, `\n`, "\n")

// 	fmt.Print(asciiArt(input))
// }

// func asciiArt(input string) string{
// 	if input == ""{
// 		return ""
// 	}

// 	data, err:= os.ReadFile("standard.txt")
// 	if err != nil{
// 		fmt.Print("Error loading file")
// 		return ""
// 	}
// 	lines:= strings.Split(input,"\n")
// 	bannerLines:= strings.Split(string(data),"\n")

// 	result:= ""
// 	prevWasempty:= false
// 	for _, line:= range lines{
// 		if line == ""{
// 			if !prevWasempty{
// 				result+= "\n"
// 				prevWasempty = true
// 			}
// 			continue
// 		}
// 		prevWasempty = false
// 		for row:= 0; row< 8; row++{
// 			for _, char:= range line{
// 				result+= bannerLines[row+int(char - ' ')*9+1]
// 			}
// 			result+= "\n"
// 		}
// 	}
// 	return result
// }
// package main

// import(
//   "fmt"
// "os"
// "strings"
// )

func main(){
if len(os.Args) != 2{
fmt.Println("Error in arguments")
return
}
input := os.Args[1]
input = replaceNewLines(input)
data,err:= os.ReadFile("standard.txt")
if err != nil{
fmt.Print("Error reading file")
}
bannerFile:= splitLines(string(data))
fmt.Print(asciiArt(input,bannerFile))
}

func asciiArt(input string, bannerFile[]string)string{
if input == "" {
 return ""
}
lines:= strings.Split(input, "\n")
result:= ""
prevWasempty:= false

for _, line := range lines{
if line == ""{
 if!prevWasempty{
  result+= "\n"
prevWasempty = true
}
continue
}
prevWasempty = false
for row:= 0; row< 8; row++{
for _, char := range line{
if char < 32 || char > 126{
continue
}
result+= bannerFile[row+ int(char - ' ')*9 +1]
}
result+= "\n"
}

}


return result
}


// func replaceNewLines(s string)string{
// 	result:= ""
// 	for i := 0; i< len(s); i++{
// 		if i+1< len(s) && s[i] == '\\' && s[i+1] == 'n'{
// 			result+="\n"
// 			i++
// 		}else{
// 			result+= string(s[i])
// 		}
// 	}
// 	return result
// }

// func splitLines(s string)[]string{
// 	var result []string
// 	current:= ""
// 	for i:= 0; i< len(s); i++{
// 		if s[i] == '\n'{
// 			result = append(result, current)
// 			current = ""
// 		}else{
// 			current += string(s[i])
// 		}
// 	}
// 	result = append(result, current)
// 	return result
// }

func replaceNewLines(s string)string{
	result:= ""

	for i:= 0; i<len(s); i++{
		if i+1< len(s)&& s[i] == '\\' && s[i+1] == 'n'{
			result+= "\n"
			i++
		}else{
			result+= string(s[i])
		}
	}
	return result
}
func splitLines(s string) []string{
	var result []string
	current:= ""
	for i:=0; i< len(s); i++{
		if s[i] == '\n'{
			result = append(result, current)
			current = ""
		}else{
			current += string(s[i])
		}
	}
	result = append(result, current)
	return result
}