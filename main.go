// platecycler-a1mini is a slicer post-processing program for the Bambu Lab A1 mini fitted
// with a Chitu PlateCycler. It adds the plate-swap moves to the end of the print, so the
// printer ejects the finished plate and loads the next one.
//
// Usage (the slicer appends the G-code path):
//
//	platecycler-a1mini [-cool MINUTES] <file.gcode>
package main

import (
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
)

const (
	printerModel = "Bambu Lab A1 mini"
	markStart    = "; PLATECYCLER_SWAP_START"
	markEnd      = "; PLATECYCLER_SWAP_END"
)

// Plate-swap moves for the A1 mini.
const swapA1mini = `G0 X-10 F5000; park extruder
G0 Z175; move Z to the top
G0 Y-5 F2000;
G0 Y186.5 F2000;
G0 Y182 F10000; move plate to ejecting position
G0 Z186 ; prepare the lift
G0 X180 F5000; trigger lift
G0 Y120 F500; lift the plate
G0 Y-4 Z175 X-15 F3000; slide previous plate and hook new plate
G0 Y145; pull and fix the new plate
G0 Y115 F1000; jump over the hook
G0 Y25 F500; slide down previous plate
G0 Y85 F1000; gently push the old plate
G0 Y180 F1000; pull the new plate
G0 X-10 F5000;
G4 P500; wait
G0 Y186.5 F200; fix the new plate and release previous plate
G4 P500; wait
G0 Y3 F3000; prepare new plate to be snapped to the heatbed
G0 Y-5 F200; snap the new plate on the front side
G4 P500; wait
G0 Y10 F1000; snap the new plate on the back side
G0 Z100 Y186 F2000;
G0 Y150;
G4 P1000; wait;`

var (
	reModel     = regexp.MustCompile(`(?m)^; printer_model = (.*?)\r?$`)
	reM18       = regexp.MustCompile(`(?m)^M18\b.*$`)
	reSoundMark = regexp.MustCompile(`(?m)^;=+[ \t]*printer finish[ \t]+sound[ \t]*=+[ \t]*\r?$`)
	rePause     = regexp.MustCompile(`^M400(\s+[SP]\d+)?$`)
)

func swapBlock(nl string, coolMinutes float64) string {
	lines := []string{markStart + " (Chitu PlateCycler, A1 mini: eject plate, load next)", "M400", "M17", "G90"}
	if coolMinutes > 0 {
		lines = append(lines, fmt.Sprintf("G4 P%d; cool %g min before ejecting", int(coolMinutes*60*1000), coolMinutes))
	}
	lines = append(lines, strings.Split(swapA1mini, "\n")...)
	lines = append(lines, "M400", markEnd)
	return strings.Join(lines, nl) + nl
}

// finishSoundStart returns the offset of the end G-code's "printer finish sound" section, or -1.
// It is used only when the section has the stock layout: a pair of marker lines followed by
// nothing but pauses and comments up to the final M18 (m18Start).
func finishSoundStart(body string, m18Start int) int {
	if m18Start < 0 {
		return -1
	}
	var marks [][]int
	for _, m := range reSoundMark.FindAllStringIndex(body, -1) {
		if m[1] <= m18Start {
			marks = append(marks, m)
		}
	}
	if len(marks) < 2 {
		return -1
	}
	for _, line := range strings.Split(body[marks[len(marks)-1][1]:m18Start], "\n") {
		code, _, _ := strings.Cut(line, ";")
		code = strings.TrimSpace(code)
		if code != "" && !rePause.MatchString(code) {
			return -1
		}
	}
	return marks[len(marks)-2][0]
}

// process returns the new G-code and a message. changed is false when the file should stay as it is.
func process(text string, coolMinutes float64) (out string, changed bool, msg string) {
	if strings.Contains(text, markStart) {
		return text, false, "already has the PlateCycler swap; left unchanged"
	}

	nl := "\n"
	if strings.Contains(text, "\r\n") {
		nl = "\r\n"
	}

	model := "unknown"
	if m := reModel.FindStringSubmatch(text); m != nil {
		model = strings.TrimSpace(m[1])
	}
	if model != printerModel {
		note := fmt.Sprintf("; PlateCycler: no plate swap added (printer_model = %s)%s", model, nl)
		return note + text, true, fmt.Sprintf("printer is %q, not %q; swap not added", model, printerModel)
	}

	bodyEnd := strings.LastIndex(text, "; EXECUTABLE_BLOCK_END")
	hasEnd := bodyEnd != -1
	if !hasEnd {
		bodyEnd = len(text)
	}
	body := text[:bodyEnd]

	m18Start := -1
	if all := reM18.FindAllStringIndex(body, -1); len(all) > 0 {
		m18Start = all[len(all)-1][0]
	}

	var at int
	var where string
	if s := finishSoundStart(body, m18Start); s >= 0 {
		at, where = s, "before the finish sound"
	} else if m18Start >= 0 {
		at, where = m18Start, "before the final M18"
	} else if hasEnd {
		at, where = bodyEnd, "before EXECUTABLE_BLOCK_END"
	} else {
		if text != "" && !strings.HasSuffix(text, "\n") && !strings.HasSuffix(text, "\r") {
			text += nl
		}
		at, where = len(text), "at the end of the file"
	}
	return text[:at] + swapBlock(nl, coolMinutes) + text[at:], true, "plate swap added " + where
}

func main() {
	cool := flag.Float64("cool", 0, "minutes to wait (heaters off) before ejecting the plate")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: platecycler-a1mini [-cool MINUTES] <file.gcode>")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 || *cool < 0 {
		flag.Usage()
		os.Exit(2)
	}
	path := flag.Arg(0)

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "PlateCycler:", err)
		os.Exit(1)
	}
	out, changed, msg := process(string(data), *cool)
	if changed {
		info, err := os.Stat(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "PlateCycler:", err)
			os.Exit(1)
		}
		// The slicer expects the file to be changed in place.
		if err := os.WriteFile(path, []byte(out), info.Mode().Perm()); err != nil {
			fmt.Fprintln(os.Stderr, "PlateCycler:", err)
			os.Exit(1)
		}
	}
	fmt.Println("PlateCycler:", msg)
}
