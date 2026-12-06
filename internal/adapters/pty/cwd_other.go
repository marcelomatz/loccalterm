//go:build !windows

package pty

import (
	"errors"
	"os"
	"strconv"
)

var errNoProcess = errors.New("processo do shell nao encontrado")

// processCwd le /proc/<pid>/cwd (Linux). Em sistemas sem /proc devolve erro e a aplicacao cai no diretorio de abertura.
func processCwd(pid int) (string, error) {
	return os.Readlink("/proc/" + strconv.Itoa(pid) + "/cwd")
}
