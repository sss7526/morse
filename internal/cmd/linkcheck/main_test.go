package main

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const helloSource = "package main\n\nfunc main() {}\n"

// buildHello compiles a program that imports nothing, so it builds with
// CGO_ENABLED=1 without a C toolchain.
func buildHello(t *testing.T, goos, cgo string) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "hello.go"), []byte(helloSource), 0o600))
	cmd := exec.Command("go", "build", "-o", "hello", "hello.go")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH=amd64", "CGO_ENABLED="+cgo, "GOFLAGS=")
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "go build: %s", output)
	return filepath.Join(dir, "hello")
}

// elfWithInterp returns a minimal ELF64 executable whose only program header
// is a PT_INTERP naming interp.
func elfWithInterp(t *testing.T, interp string) []byte {
	t.Helper()
	const ehsize, phentsize = 64, 56
	data := append([]byte(interp), 0)
	header := elf.Header64{
		Ident:     [elf.EI_NIDENT]byte{0x7f, 'E', 'L', 'F', byte(elf.ELFCLASS64), byte(elf.ELFDATA2LSB), byte(elf.EV_CURRENT)},
		Type:      uint16(elf.ET_EXEC),
		Machine:   uint16(elf.EM_X86_64),
		Version:   uint32(elf.EV_CURRENT),
		Phoff:     ehsize,
		Ehsize:    ehsize,
		Phentsize: phentsize,
		Phnum:     1,
	}
	prog := elf.Prog64{
		Type:   uint32(elf.PT_INTERP),
		Flags:  uint32(elf.PF_R),
		Off:    ehsize + phentsize,
		Filesz: uint64(len(data)),
		Memsz:  uint64(len(data)),
		Align:  1,
	}
	var buf bytes.Buffer
	require.NoError(t, binary.Write(&buf, binary.LittleEndian, header))
	require.NoError(t, binary.Write(&buf, binary.LittleEndian, prog))
	buf.Write(data)
	return buf.Bytes()
}

func TestCheckStaticLinux(t *testing.T) {
	problems, err := check(buildHello(t, "linux", "0"))

	require.NoError(t, err)
	assert.Empty(t, problems)
}

func TestCheckCgoEnabled(t *testing.T) {
	problems, err := check(buildHello(t, "linux", "1"))

	require.NoError(t, err)
	assert.Equal(t, []string{`build info records CGO_ENABLED="1", want "0"`}, problems)
}

func TestCheckNonELF(t *testing.T) {
	for _, goos := range []string{"darwin", "windows"} {
		t.Run(goos, func(t *testing.T) {
			problems, err := check(buildHello(t, goos, "0"))

			require.NoError(t, err)
			assert.Empty(t, problems)
		})
	}
}

func TestCheckNotAGoBinary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.txt")
	require.NoError(t, os.WriteFile(path, []byte("not a binary"), 0o600))

	_, err := check(path)

	assert.Error(t, err)
}

func TestCheckELFInterpreter(t *testing.T) {
	f, err := elf.NewFile(bytes.NewReader(elfWithInterp(t, "/lib64/ld-linux-x86-64.so.2")))
	require.NoError(t, err)

	problems, err := checkELF(f)

	require.NoError(t, err)
	assert.Equal(t, []string{"needs the dynamic loader /lib64/ld-linux-x86-64.so.2"}, problems)
}
