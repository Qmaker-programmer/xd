package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var matches []string

// Función recursiva que viaja por las iniciales (MUAJAU puro)
func search(base, pattern string) {
	// Si ya no quedan letras en el patrón, ¡llegamos al destino!
	if pattern == "" {
		matches = append(matches, base)
		return
	}

	entries, err := os.ReadDir(base)
	if err != nil {
		return
	}

	targetChar := strings.ToLower(string(pattern[0]))
	nextPattern := pattern[1:]

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		// Si la carpeta empieza con la letra actual, entramos recursivamente
		if strings.HasPrefix(strings.ToLower(e.Name()), targetChar) {
			search(filepath.Join(base, e.Name()), nextPattern)
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		os.Exit(1)
	}

	// Unimos los argumentos por si escribes "xd u l b" o "xd ulb"
	pattern := strings.Join(os.Args[1:], "")
	home, _ := os.UserHomeDir()
	cwd, _ := os.Getwd()
	base := home // Por defecto inicia en HOME, como dice el manual

	// Procesar los prefijos especiales del manual
	if len(pattern) > 0 {
		switch pattern[0] {
		case '/':
			base = "/"
			pattern = pattern[1:]
		case '.':
			base = home
			pattern = pattern[1:]
		case '0':
			base = cwd
			pattern = pattern[1:]
		default:
			// Si empieza con 1 al 9, sube X niveles desde la carpeta actual
			if pattern[0] >= '1' && pattern[0] <= '9' {
				steps := int(pattern[0] - '0')
				base = cwd
				for i := 0; i < steps; i++ {
					base = filepath.Dir(base)
				}
				pattern = pattern[1:]
			}
		}
	}

	search(base, pattern)
	count := len(matches)

	if count == 0 {
		fmt.Fprintln(os.Stderr, "No Solutions")
		os.Exit(1)
	}

	if count == 1 {
		fmt.Print(matches[0])
		os.Exit(0)
	}

	// Si hay múltiples, listar en Stderr
	for i, match := range matches {
		if i >= 9 {
			break
		}
		fmt.Fprintf(os.Stderr, " %d: %s\n", i+1, match)
	}

	// Captura de teclado ninja sin Enter (stty mode)
	exec.Command("stty", "-F", "/dev/tty", "cbreak", "min", "1").Run()
	exec.Command("stty", "-F", "/dev/tty", "-echo").Run()
	defer func() {
		exec.Command("stty", "-F", "/dev/tty", "sane").Run()
	}()

	var buf = make([]byte, 1)
	tty, _ := os.OpenFile("/dev/tty", os.O_RDONLY, 0)
	_, _ = tty.Read(buf)
	char := buf[0]

	// Si aprietas un número válido, imprime la ruta. Si no, imprime un "."
	if char >= '1' && int(char-'0') <= count && int(char-'0') <= 9 {
		fmt.Print(matches[int(char-'1')])
	} else {
		// TRUCO DEL MANUAL: Retorna un punto para que "cd ." no haga nada.
		fmt.Print(".") 
	}
}
