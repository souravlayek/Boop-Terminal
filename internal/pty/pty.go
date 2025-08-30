package pty

import (
	"bufio"
	"io"
	"os"
)

const (
	// AppName is the name of the application.
	MaxBufferSize = 150
)

type PTYHelpers struct {
	Buffer [][]rune
	Reader *bufio.Reader
}

var Helper *PTYHelpers = &PTYHelpers{
	Buffer: [][]rune{},
	Reader: nil,
}

func (h *PTYHelpers) AssignReader(p *os.File) {
	h.Reader = bufio.NewReader(p)
}

func Listener() {
	line := []rune{}
	Helper.Buffer = append(Helper.Buffer, line)

	esc := false
	csi := false
	// Optional stash for CSI params like "1;2"
	var csiParams []rune
	for {
		r, _, err := Helper.Reader.ReadRune()

		if err != nil {
			if err == io.EOF {
				return
			}
			os.Exit(0)
		}

		// --- ANSI/CSI state machine ---
		if esc {
			if !csi {
				if r == '[' { // ESC [
					csi = true
					csiParams = csiParams[:0]
					continue
				}
				// ESC followed by something else: ignore it
				esc = false
				continue
			} else {
				// Collect params until a final byte (A–Z a–z @ ~)
				if (r >= '0' && r <= '9') || r == ';' || r == '?' {
					csiParams = append(csiParams, r)
					continue
				}
				// Final byte reached, act on it
				switch r {
				case 'K':
					// Erase in Line (to end) — visually clear trailing chars if you render them
					// If you keep a separate screen buffer, clear from current cursor to EOL here.
					// For a simple input line, you can ignore since you already maintain `line`.
				case 'D', 'C', 'A', 'B':
					// Cursor left/right/up/down — implement if you support in-line editing
				case 'm':
					// SGR (colors) — ignore for now
				default:
					// Other CSI — ignore
				}
				// Exit CSI mode
				csi = false
				esc = false
				continue
			}
		}
		if r == '\x1b' { // ESC starts an ANSI sequence
			esc = true
			continue
		}

		if r == '\b' {
			if len(line) > 0 {
				line = line[:len(line)-1]
			}
		} else {
			line = append(line, r)
		}
		if r == '\t' {
			line = append(line, ' ', ' ', ' ', ' ')
		}
		Helper.Buffer[len(Helper.Buffer)-1] = line
		// fmt.Println(string(line), string(buffer[len(buffer)-1]))
		if r == '\n' {
			if len(Helper.Buffer) > MaxBufferSize { // If the buffer is at capacity...
				Helper.Buffer = Helper.Buffer[1:] // ...pop the first line in the buffer
			}

			line = []rune{}
			Helper.Buffer = append(Helper.Buffer, line)
		}
	}
}
