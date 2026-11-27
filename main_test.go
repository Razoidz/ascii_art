package main

import (
	"os"
	"testing"
)

func TestAsciiOutputFiles(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{
			name: "Test00 - banana standard",
			args: []string{"--output=test00.txt", "banana", "standard"},
			expected: `Usage: go run . [--output=file.txt] [--color=colorname] [substring] [string] [banner file optional]
Example: go run . --output=out.txt --color=red hello world standard.txt
`,
		},
		{
			name: "Test01 - hello standard",
			args: []string{"--output=test01.txt", "hello", "standard"},
			expected: ` _              _   _          
| |            | | | |         
| |__     ___  | | | |   ___   
|  _ \   / _ \ | | | |  / _ \  
| | | | |  __/ | | | | | (_) | 
|_| |_|  \___| |_| |_|  \___/  
                              
                              
`,
		},
		{
			name: "Test02 - 123 -> #$% standard",
			args: []string{"--output=test02.txt", "123 -> #$%", "standard"},
			expected: `                                   __             _  _      _     _   __ 
 _   ____    _____                 \ \          _| || |_   | |   (_) / / 
/ | |___ \  |___ /         ______   \ \        |_  __  _| / __)     / /  
| |   __) |   |_ \        |______|   > >        _| || |_  \__ \    / /   
| |  / __/   ___) |                 / /        |_  __  _| (   /   / / _  
|_| |_____| |____/                 /_/           |_||_|    |_|   /_/ (_) 
                                                                         
                                                                         
`,
		},
		{
			name: "Test03 - 432 -> #$%&@ shadow",
			args: []string{"--output=test03.txt", "432 -> #$%&@", "shadow"},
			expected: `                                                                                                                  
_|  _|   _|_|_|     _|_|                    _|             _|  _|     _|   _|_|    _|   _|           _|_|_|_|_|   
_|  _|         _| _|    _|                    _|         _|_|_|_|_| _|_|_| _|_|  _|   _|  _|       _|          _| 
_|_|_|_|   _|_|       _|         _|_|_|_|_|     _|         _|  _|   _|_|       _|       _|_|  _| _|    _|_|_|  _| 
    _|         _|   _|                        _|         _|_|_|_|_|   _|_|   _|  _|_| _|    _|   _|  _|    _|  _| 
    _|   _|_|_|   _|_|_|_|                  _|             _|  _|   _|_|_| _|    _|_|   _|_|  _| _|    _|_|_|_|   
                                                                      _|                           _|             
                                                                                                     _|_|_|_|_|_| 
`,
		},
		{
			name: "Test04 - There shadow",
			args: []string{"--output=test04.txt", "There", "shadow"},
			expected: `                                              
_|_|_|_|_| _|                                  
    _|     _|_|_|     _|_|   _|  _|_|   _|_|   
    _|     _|    _| _|_|_|_| _|_|     _|_|_|_| 
    _|     _|    _| _|       _|       _|       
    _|     _|    _|   _|_|_| _|         _|_|_| 
                                              
                                              
`,
		},
		{
			name: "Test05 - 123 -> \"#$%@ thinkertoy",
			args: []string{"--output=test05.txt", `123 -> "#$%@`, "thinkertoy"},
			expected: `                                    o o         | |               
  0    --  o-o            o         | |  | |   -O-O-      O   o   
 /|   o  o    |            \            -O-O- o | |   o  /   / \  
o |     /   oo              O            | |   -O-O-    /   o O-o 
  |    /      |       o-o  /            -O-O-   | | o  /  o  \    
o-o-o o--o o-o            o              | |   -O-O-  O       o-  
                                                | |               
                                                                  
`,
		},
		{
			name: "Test06 - 2 you thinkertoy",
			args: []string{"--output=test06.txt", "2 you", "thinkertoy"},
			expected: `                         
 --                      
o  o                     
  /        o  o o-o o  o 
 /         |  | | | |  | 
o--o       o--O o-o o--o 
              |          
           o--o          
`,
		},
		{
			name: "Test07 - Testing long output standard",
			args: []string{"--output=test07.txt", "Testing long output!", "standard"},
			expected: ` _______                _     _                         _                                                 _                     _     _  
|__   __|              | |   (_)                       | |                                               | |                   | |   | | 
   | |      ___   ___  | |_   _   _ __     __ _        | |   ___    _ __     __ _          ___    _   _  | |_   _ __    _   _  | |_  | | 
   | |     / _ \ / __| | __| | | | '_ \   / _` + "`" + ` |       | |  / _ \  | '_ \   / _` + "`" + ` |        / _ \  | | | | | __| | '_ \  | | | | | __| | | 
   | |    |  __/ \__ \ \ |_  | | | | | | | (_| |       | | | (_) | | | | | | (_| |       | (_) | | |_| | \ |_  | |_) | | |_| | \ |_  |_| 
   |_|     \___| |___/  \__| |_| |_| |_|  \__, |       |_|  \___/  |_| |_|  \__, |        \___/   \__,_|  \__| | .__/   \__,_|  \__| (_) 
                                           __/ |                             __/ |                             | |                       
                                          |___/                             |___/                              |_|                       
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Remove old file if exists
			os.Remove(tt.args[0][9:])

			// Set os.Args and run main
			os.Args = append([]string{"cmd"}, tt.args...)
			main()

			// Read the output file
			data, err := os.ReadFile(tt.args[0][9:])
			if err != nil {
				t.Fatalf("Could not read output file: %v", err)
			}

			output := string(data)
			if output != tt.expected {
				t.Errorf("Output mismatch.\nGot:\n%s\nExpected:\n%s", output, tt.expected)
			}

			// Clean up
			os.Remove(tt.args[0][9:])
		})
	}
}
