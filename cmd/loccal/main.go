// Comando `loccal`: abre um arquivo (ou pasta) no visualizador do loccalTERM, em um painel ao lado do terminal.
//
//	loccal index.html
//	loccal src/main.go:42      (abre e rola ate a linha 42)
//	loccal --line 10 README.md
//	loccal --edit main.go      (abre ja em modo de edicao; Ctrl+S salva)
//	loccal .                   (mostra a pasta no explorador)
//
// Funciona apenas dentro de um terminal do loccalTERM: o app injeta LOCCALTERM_TOKEN em cada sessao e entende a
// sequencia privada que este comando escreve na saida (ver domain.EncodeOpenSequence).
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"loccalterm/internal/domain"
)

var lineSuffix = regexp.MustCompile(`^(.*):([0-9]+)$`)

func main() { os.Exit(run(os.Args[1:], os.Getenv, os.Stdout, os.Stderr)) }

func msg(getenv func(string) string, en, pt string) string {
	for _, k := range []string{"LC_ALL", "LANG", "LANGUAGE"} {
		if strings.HasPrefix(strings.ToLower(getenv(k)), "pt") {
			return pt
		}
	}
	return en
}

func run(args []string, getenv func(string) string, stdout, stderr interface{ Write([]byte) (int, error) }) int {
	line := 0
	edit := false
	var paths []string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "-h" || a == "--help":
			fmt.Fprintln(stdout, msg(getenv, "usage: loccal [--edit] [--line N] <file|folder>... (opens it in loccalTERM's viewer; --edit allows changing and saving)", "uso: loccal [--edit] [--line N] <arquivo|pasta>... (abre no visualizador do loccalTERM; --edit permite alterar e salvar)"))
			return 0
		case a == "-e" || a == "--edit":
			edit = true
		case a == "-l" || a == "--line":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "loccal: --line "+msg(getenv, "needs a number", "precisa de um numero"))
				return 2
			}
			n, err := strconv.Atoi(args[i+1])
			if err != nil || n < 1 {
				fmt.Fprintln(stderr, "loccal: --line "+msg(getenv, "needs a positive number", "precisa de um numero positivo"))
				return 2
			}
			line = n
			i++
		default:
			paths = append(paths, a)
		}
	}
	if len(paths) == 0 {
		fmt.Fprintln(stderr, msg(getenv, "usage: loccal [--edit] [--line N] <file|folder>...", "uso: loccal [--edit] [--line N] <arquivo|pasta>..."))
		return 2
	}
	token := getenv("LOCCALTERM_TOKEN")
	if token == "" {
		fmt.Fprintln(stderr, "loccal: "+msg(getenv, "run this command inside a loccalTERM terminal", "execute este comando dentro de um terminal do loccalTERM"))
		return 2
	}
	status := 0
	for _, p := range paths {
		l := line
		if _, err := os.Stat(p); err != nil {
			if m := lineSuffix.FindStringSubmatch(p); m != nil {
				if _, err2 := os.Stat(m[1]); err2 == nil {
					p = m[1]
					l, _ = strconv.Atoi(m[2])
				}
			}
		}
		abs, err := filepath.Abs(p)
		if err == nil {
			_, err = os.Stat(abs)
		}
		if err != nil {
			fmt.Fprintf(stderr, "loccal: %s: %s\n", p, msg(getenv, "no such file or directory", "arquivo ou pasta inexistente"))
			status = 1
			continue
		}
		fmt.Fprint(stdout, domain.EncodeOpenSequenceEdit(token, abs, l, edit))
	}
	return status
}
