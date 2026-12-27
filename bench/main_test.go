package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestPeakOfRefusesARunThatFails(t *testing.T) {
	// As the script that starts this finds it: macOS names GNU time gtime, and its own time has no such option.
	gnuTime, err := exec.LookPath("gtime")
	if err != nil {
		gnuTime, err = exec.LookPath("/usr/bin/time")
	}
	if err != nil || exec.Command(gnuTime, "--version").Run() != nil {
		t.Skip("GNU time is not installed")
	}
	for _, test := range []struct {
		name string
		row  row
		runs bool
	}{
		{"a program that does not exist", row{Tool: "gone", command: "/nonexistent/tool"}, false},
		{"a run that fails", row{Tool: "fails", command: "sh -c 'exit 3'"}, false},
		{"a run that passes", row{Tool: "passes", command: "sh -c 'exit 0'"}, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			peak, err := peakOf(gnuTime, filepath.Join(t.TempDir(), "peak"), t.TempDir(), &test.row)
			if (err == nil) != test.runs || (peak > 0) != test.runs {
				t.Fatalf("got a peak of %v KiB and the error %v", peak, err)
			}
		})
	}
}

func TestTimingsRefusesResultsWithNumbersMissing(t *testing.T) {
	for _, test := range []struct {
		name string
		text string
		want string
	}{
		{"every run passed", `{"results":[{"times":[0.1,0.2],"exit_codes":[0,0]}]}`, ""},
		{"no exit codes", `{"results":[{"times":[0.1,0.2]}]}`, "hyperfine gave 2 times and 0 exit codes for 2 runs of tool"},
		{"an empty list of exit codes", `{"results":[{"times":[0.1,0.2],"exit_codes":[]}]}`, "hyperfine gave 2 times and 0 exit codes for 2 runs of tool"},
		{"a time too few", `{"results":[{"times":[0.1],"exit_codes":[0,0]}]}`, "hyperfine gave 1 times and 2 exit codes for 2 runs of tool"},
		{"a command without a result", `{"results":[]}`, "hyperfine gave 0 results for 1 commands"},
		{"every run failed the same way", `{"results":[{"times":[0.1,0.2],"exit_codes":[1,1]}]}`, "tool did not pass the names each time: [1 1]"},
		{"one run failed", `{"results":[{"times":[0.1,0.2],"exit_codes":[0,2]}]}`, "tool did not pass the names each time: [0 2]"},
	} {
		t.Run(test.name, func(t *testing.T) {
			rows := []*row{{Tool: "tool"}}
			times, err := timings([]byte(test.text), 2, rows)
			if test.want != "" {
				if err == nil || err.Error() != test.want {
					t.Fatalf("got the error %v, want %s", err, test.want)
				}
				return
			}
			if err != nil || len(times) != 1 {
				t.Fatalf("got the times %v and the error %v", times, err)
			}
		})
	}
}
