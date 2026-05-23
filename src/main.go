package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var matches []string

// Función recursiva para buscar por iniciales de nivel
func search(base, pattern string) {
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
		if strings.HasPrefix(strings.ToLower(e.Name()), targetChar) {
			search(filepath.Join(base, e.Name()), nextPattern)
		}
	}
}

// Imprime la ayuda minimalista al Estándar Error (Stderr)
func printHelp() {
	fmt.Fprintln(os.Stderr, "xd (X-speed Do) - Herramienta de navegación ultra rápida")
	fmt.Fprintln(os.Stderr, "\nUso:")
	fmt.Fprintln(os.Stderr, "  xd [patrón]         Busca carpetas por iniciales anidadas (ej: Dt)")
	fmt.Fprintln(os.Stderr, "\nPrefijos especiales:")
	fmt.Fprintln(os.Stderr, "  /                    Inicia la búsqueda desde la raíz (/)")
	fmt.Fprintln(os.Stderr, "  . o ~                Inicia la búsqueda desde el HOME")
	fmt.Fprintln(os.Stderr, "  0                    Inicia la búsqueda desde el directorio actual (CWD)")
	fmt.Fprintln(os.Stderr, "  1..9                 Sube X niveles antes de buscar")
	fmt.Fprintln(os.Stderr, "\nOpciones:")
	fmt.Fprintln(os.Stderr, "  -help, --help        Muestra esta información de ayuda")
}

func main() {
	// Si se llama sin argumentos, mostramos la ayuda
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(1)
	}

	pattern := strings.Join(os.Args[1:], "")

	// Capturar flags de ayuda
	if pattern == "-help" || pattern == "--help" || pattern == "help" {
		printHelp()
		os.Exit(1)
	}

	home, _ := os.UserHomeDir()
	cwd, _ := os.Getwd()
	base := home // Por defecto inicia en HOME

	// MEJORA: Si Bash ya expandió el "~" (o pasaste una ruta exacta real), vamos directo
	if info, err := os.Stat(pattern); err == nil && info.IsDir() {
		fmt.Print(pattern)
		os.Exit(0)
	}

	// Procesar prefijos especiales
	if len(pattern) > 0 {
		switch pattern[0] {
		case '/':
			base = "/"
			pattern = pattern[1:]
		case '.', '~':
			base = home
			pattern = pattern[1:]
		case '0':
			base = cwd
			pattern = pattern[1:]
		default:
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

	// Mostrar TODAS las soluciones encontradas sin el límite antiguo de 9
	for i, match := range matches {
		fmt.Fprintf(os.Stderr, " %d: %s\n", i+1, match)
	}

	var seleccionado int

	if count <= 9 {
		// --- MODO ULTRA RÁPIDO (1 a 9 opciones): Captura la tecla al vuelo ---
		exec.Command("stty", "-F", "/dev/tty", "cbreak", "min", "1").Run()
		exec.Command("stty", "-F", "/dev/tty", "-echo").Run()
		defer exec.Command("stty", "-F", "/dev/tty", "sane").Run()

		var buf = make([]byte, 1)
		tty, _ := os.OpenFile("/dev/tty", os.O_RDONLY, 0)
		_, _ = tty.Read(buf)
		char := buf[0]

		if char >= '1' && int(char-'0') <= count {
			seleccionado = int(char - '1')
		} else {
			fmt.Print(".") // Abortar de forma segura mandando un punto
			os.Exit(0)
		}
	} else {
		// --- MODO CONTROLADO (10 o más opciones): Permite escribir varios números + ENTER ---
		fmt.Fprintf(os.Stderr, "Selecciona una opción (1-%d): ", count)
		var input int
		_, err := fmt.Scanf("%d", &input)

		// Magia ANSI: Sube una línea (\033[1A) y borra todo su contenido (\033[2K)
		// Así desaparece el rastro de la pregunta y el input que escribió el usuario.
		fmt.Fprint(os.Stderr, "\033[1A\033[2K")

		if err != nil || input < 1 || input > count {
			fmt.Print(".") // Abortar de forma segura si ingresan basura o números inválidos
			os.Exit(0)
		}
		seleccionado = input - 1
	}

	// Imprimir la ruta final limpia por Stdout para que el alias/script ejecute el CD
	fmt.Print(matches[seleccionado])
}
