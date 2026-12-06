//go:build windows

package pty

import (
	"errors"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var errNoProcess = errors.New("processo do shell nao encontrado")

// processCwd le o diretorio atual de um processo no PEB (RTL_USER_PROCESS_PARAMETERS.CurrentDirectory).
// So vale para processos de 64 bits; o shell do ConPTY e sempre do mesmo tipo do app.
func processCwd(pid int) (string, error) {
	return readProcessCwd(shellProcess(pid))
}

// shellProcess atravessa launchers: o Git for Windows inicia "bin\bash.exe", que cria o "usr\bin\bash.exe" real
// como filho; o diretorio que importa e o do processo mais interno do mesmo programa.
func shellProcess(pid int) int {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return pid
	}
	defer windows.CloseHandle(snap)
	type proc struct {
		parent uint32
		name   string
	}
	procs := map[uint32]proc{}
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err := windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		procs[e.ProcessID] = proc{e.ParentProcessID, strings.ToLower(windows.UTF16ToString(e.ExeFile[:]))}
	}
	cur := uint32(pid)
	for depth := 0; depth < 4; depth++ {
		next, found := uint32(0), false
		for id, p := range procs {
			if p.parent == cur && id != cur && p.name == procs[cur].name && procs[cur].name != "" {
				if !found || id > next {
					next, found = id, true
				}
			}
		}
		if !found {
			break
		}
		cur = next
	}
	return int(cur)
}

func readProcessCwd(pid int) (string, error) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		return "", errors.New("leitura do diretorio do processo exige 64 bits")
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_INFORMATION|windows.PROCESS_VM_READ, false, uint32(pid))
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(h)

	var pbi windows.PROCESS_BASIC_INFORMATION
	var n uint32
	if err := windows.NtQueryInformationProcess(h, windows.ProcessBasicInformation, unsafe.Pointer(&pbi), uint32(unsafe.Sizeof(pbi)), &n); err != nil {
		return "", err
	}
	read := func(addr uintptr, dst unsafe.Pointer, size uintptr) error {
		var got uintptr
		if err := windows.ReadProcessMemory(h, addr, (*byte)(dst), size, &got); err != nil {
			return err
		}
		if got != size {
			return errors.New("leitura parcial da memoria do processo")
		}
		return nil
	}
	// PEB.ProcessParameters (offset 0x20) -> CurrentDirectory.DosPath (offset 0x38 em RTL_USER_PROCESS_PARAMETERS).
	var params uintptr
	if err := read(uintptr(unsafe.Pointer(pbi.PebBaseAddress))+0x20, unsafe.Pointer(&params), 8); err != nil {
		return "", err
	}
	var us struct {
		Length    uint16
		MaxLength uint16
		_         uint32
		Buffer    uintptr
	}
	if err := read(params+0x38, unsafe.Pointer(&us), unsafe.Sizeof(us)); err != nil {
		return "", err
	}
	if us.Length == 0 || us.Length > 32768 || us.Buffer == 0 {
		return "", errors.New("diretorio do processo vazio")
	}
	buf := make([]uint16, us.Length/2)
	if err := read(us.Buffer, unsafe.Pointer(&buf[0]), uintptr(us.Length)); err != nil {
		return "", err
	}
	p := windows.UTF16ToString(buf)
	if len(p) > 3 {
		p = strings.TrimRight(p, `\`)
	}
	return p, nil
}
