# ASCII Art

A small Go command-line program that renders printable ASCII text using the bundled `standard.txt` banner.

## Requirements

- Go 1.26 or later

## Usage

Run the program from this directory and pass one string argument:

```sh
go run . "Hello"
```

The program also interprets the two characters `\n` as a line break:

```sh
go run . "Hello\\nWorld"
```

To build an executable:

```sh
go build -o ascii-art .
./ascii-art "Hello"
```

## Banner files

The repository includes `standard.txt`, `shadow.txt`, and `thinkertoy.txt`. The current command uses `standard.txt` by default. The banner layout is eight rows per printable character, with nine lines per character in the banner file.

## Project files

- `main.go` — command-line entry point and ASCII rendering logic
- `standard.txt`, `shadow.txt`, `thinkertoy.txt` — banner font data
- `main_test.go`, `tests/` — test fixtures
