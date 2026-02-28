package output

import (
	"fmt"
	"goltclib/internal/ltc"
	"goltclib/internal/signal"
	"io"
	"os"
	"time"
)

// UnstableIndicator is implemented by decoders that can report unstable state.
type UnstableIndicator interface {
	IsUnstable() bool
}

// ANSI escape codes used for terminal output.
const (
	ANSIClear     = "\033[2J"
	ANSIHome      = "\033[H"
	ANSIGreen     = "\033[32m"
	ANSIYellow    = "\033[33m"
	ANSIWhite     = "\033[37m"
	ANSIBold      = "\033[1m"
	ANSINormal    = "\033[0m"
	ANSICursorOff = "\033[?25l"
	ANSICursorOn  = "\033[?25h"
)

// TerminalOutput renders timecode updates to the terminal.
type TerminalOutput struct {
	writer          io.Writer
	updateInterval  time.Duration
	useANSI         bool
	lastUpdate      time.Time
	frameCount      int
	fps             float64
	unstableChecker UnstableIndicator
}

// NewTerminalOutput creates a TerminalOutput that writes to stdout with ANSI rendering.
func NewTerminalOutput() *TerminalOutput {
	return &TerminalOutput{
		writer:  os.Stdout,
		useANSI: true,
	}
}

// NewTerminalOutputWriter creates a TerminalOutput that writes to the provided writer.
func NewTerminalOutputWriter(w io.Writer) *TerminalOutput {
	return &TerminalOutput{
		writer:  w,
		useANSI: true,
	}
}

// NewTerminalOutputWithUnstable creates a TerminalOutput that can display unstable state.
func NewTerminalOutputWithUnstable(checker UnstableIndicator) *TerminalOutput {
	return &TerminalOutput{
		writer:          os.Stdout,
		useANSI:         true,
		unstableChecker: checker,
	}
}

// Write renders a timecode update.
func (t *TerminalOutput) Write(tc ltc.Timecode) error {
	unstable := false
	if t.unstableChecker != nil {
		unstable = t.unstableChecker.IsUnstable()
	}
	if t.useANSI {
		t.renderANSI(tc, unstable)
	} else {
		t.renderPlain(tc, unstable)
	}
	return nil
}

func (t *TerminalOutput) renderANSI(tc ltc.Timecode, unstable bool) {
	t.updateFPS()

	fmt.Fprint(t.writer, ANSIClear)
	fmt.Fprintf(t.writer, "\033[%d;%dH", 1, 1)

	fmt.Fprintf(t.writer, "%sSMPTE LTC Decoder%s\n\n", ANSIBold+ANSIGreen, ANSINormal)

	if tc.Valid {
		tcStr := tc.String()
		if unstable {
			tcStr += "?"
		}
		fmt.Fprintf(t.writer, "%s%s%s%s\n\n",
			ANSIBold+ANSIGreen,
			"Timecode:  ",
			tcStr,
			ANSINormal)

		fr := fmt.Sprintf("%.2f fps", tc.FrameRate)
		fmt.Fprintf(t.writer, "Frame Rate: %s\n", fr)
		fmt.Fprintf(t.writer, "Output FPS: %.1f\n", t.fps)

		mode := "Non-Drop"
		if tc.DropFrame {
			mode = fmt.Sprintf("%sDrop Frame: ON%s", ANSIYellow, ANSINormal)
		}
		if tc.Reverse {
			mode += fmt.Sprintf(" %s(REVERSE PLAYBACK)%s", ANSIYellow, ANSINormal)
		}
		if unstable {
			mode += fmt.Sprintf(" %s[UNSTABLE]%s", ANSIYellow, ANSINormal)
		}
		fmt.Fprintf(t.writer, "Mode:      %s\n", mode)

		fmt.Fprintf(t.writer, "Signal:    %s (%.1f dBFS)\n", signal.LevelShortString(tc.SignalLevel), tc.DBFS)
		fmt.Fprintf(t.writer, "Quality:   %.1f%%\n", tc.BitConfidence*100.0)

		if len(tc.UserBits) > 0 {
			fmt.Fprintf(t.writer, "\nUser Bits: ")
			for i, b := range tc.UserBits {
				if i > 0 {
					fmt.Fprint(t.writer, " ")
				}
				fmt.Fprintf(t.writer, "%02X", b)
			}
			fmt.Fprintln(t.writer)
		}
	} else {
		fmt.Fprintf(t.writer, "%sNO SYNC%s\n", ANSIYellow, ANSINormal)
	}

	fmt.Fprintf(t.writer, "\033[%d;%dH", 20, 1)
	fmt.Fprintln(t.writer, "Press Ctrl+C to exit")
}

func (t *TerminalOutput) renderPlain(tc ltc.Timecode, unstable bool) {
	if tc.Valid {
		tcStr := tc.String()
		if unstable {
			tcStr += "?"
		}
		fmt.Fprintln(t.writer, tcStr)
	} else {
		fmt.Fprintln(t.writer, "--:--:--:--")
	}
}

func (t *TerminalOutput) updateFPS() {
	t.frameCount++
	now := time.Now()
	if t.lastUpdate.IsZero() {
		t.lastUpdate = now
		return
	}
	elapsed := now.Sub(t.lastUpdate)
	if elapsed >= time.Second {
		t.fps = float64(t.frameCount) / elapsed.Seconds()
		t.frameCount = 0
		t.lastUpdate = now
	}
}

// Close finalizes terminal output and restores cursor state.
func (t *TerminalOutput) Close() error {
	if t.useANSI {
		fmt.Fprint(t.writer, ANSICursorOn)
	}
	return nil
}
