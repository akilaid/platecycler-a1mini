package main

import (
	"strings"
	"testing"
)

// Tail of the stock A1 mini end G-code (trimmed).
const stockEnd = `M104 S0 ; turn off hotend
M400 ; wait all motion done
G1 X-13 Y180 F3600
M1002 set_gcode_claim_speed_level : 0

;=====printer finish  sound=========
M17
M400 S1
M1006 S1
M1006 A0 B20 L100 C37 D20 M100 E42 F20 N100
M1006 W
;=====printer finish  sound=========
M400 S1
M18 X Y Z
M73 P100 R0
; EXECUTABLE_BLOCK_END
`

func gcode(model, end string) string {
	return "; HEADER_BLOCK_START\n; HEADER_BLOCK_END\n; CONFIG_BLOCK_START\n; printer_model = " + model +
		"\n; CONFIG_BLOCK_END\n; EXECUTABLE_BLOCK_START\nG1 X10 Y10 E1\n" + end
}

func TestBeforeFinishSound(t *testing.T) {
	out, changed, msg := process(gcode(printerModel, stockEnd), 0)
	if !changed || !strings.Contains(msg, "before the finish sound") {
		t.Fatalf("changed=%v msg=%q", changed, msg)
	}
	swap := strings.Index(out, markEnd)
	sound := strings.Index(out, ";=====printer finish  sound")
	m18 := strings.Index(out, "M18 X Y Z")
	if !(strings.Index(out, markStart) < swap && swap < sound && sound < m18) {
		t.Fatalf("wrong order:\n%s", out)
	}
	if !strings.Contains(out, "G0 Y-4 Z175 X-15 F3000;") || strings.Contains(out, "G4 P600000") {
		t.Fatal("unexpected swap block")
	}
}

func TestIdempotent(t *testing.T) {
	once, _, _ := process(gcode(printerModel, stockEnd), 0)
	twice, changed, _ := process(once, 0)
	if changed || twice != once || strings.Count(twice, markStart) != 1 {
		t.Fatal("second run changed the file")
	}
}

func TestOtherPrinterUntouched(t *testing.T) {
	in := gcode("Bambu Lab X1 Carbon", stockEnd)
	out, _, _ := process(in, 0)
	if strings.Contains(out, markStart) || !strings.HasSuffix(out, in) {
		t.Fatal("swap added for another printer")
	}
}

func TestFallbackBeforeM18(t *testing.T) {
	noSound := strings.ReplaceAll(stockEnd, ";=====printer finish  sound=========\n", "")
	extra := strings.Replace(stockEnd, "M400 S1\nM18", "M400 S1\nG1 X5\nM18", 1)
	for name, end := range map[string]string{"no sound": noSound, "extra move": extra} {
		out, _, msg := process(gcode(printerModel, end), 0)
		if !strings.Contains(msg, "before the final M18") || !strings.Contains(out, markEnd+"\nM18 X Y Z") {
			t.Fatalf("%s: msg=%q", name, msg)
		}
	}
}

func TestCRLFAndCool(t *testing.T) {
	in := strings.ReplaceAll(gcode(printerModel, stockEnd), "\n", "\r\n")
	out, _, msg := process(in, 10)
	if !strings.Contains(msg, "before the finish sound") {
		t.Fatalf("msg=%q", msg)
	}
	if strings.Count(out, "\n") != strings.Count(out, "\r\n") {
		t.Fatal("mixed line endings")
	}
	if !strings.Contains(out, "G4 P600000; cool 10 min before ejecting\r\n") {
		t.Fatal("cool-down missing")
	}
}
