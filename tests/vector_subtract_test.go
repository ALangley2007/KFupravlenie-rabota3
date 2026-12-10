package tests

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"kf3/src/cli"
)

const (
	vectorLength    = 9
	vectorMemoryEnd = 2*vectorLength - 1
)

var vectorExamples = []struct {
	name   string
	result [vectorLength]uint32
	second [vectorLength]uint32
}{
	{
		name:   "vector_subtract_positive",
		result: [vectorLength]uint32{9, 18, 27, 36, 45, 54, 63, 72, 81},
		second: [vectorLength]uint32{1, 2, 3, 4, 5, 6, 7, 8, 9},
	},
	{
		name:   "vector_subtract_equal",
		result: [vectorLength]uint32{0, 0, 0, 0, 0, 0, 0, 0, 0},
		second: [vectorLength]uint32{0, 5, 0, 42, 100, 1, 7, 256, 999},
	},
	{
		name: "vector_subtract_mixed",
		result: [vectorLength]uint32{
			4294967295, 4294967295, 16777215, 0, 4294967295, 4278190081, 4294436431, 0, 9,
		},
		second: [vectorLength]uint32{1, 2, 0, 100, 43, 16777215, 654321, 16777215, 0},
	},
}

func TestMachineSubtractVectors(t *testing.T) {
	for _, example := range vectorExamples {
		t.Run(example.name, func(t *testing.T) {
			machine := newMachine(t, readFixtureProgram(t, example.name))
			if err := machine.Run(); err != nil {
				t.Fatal(err)
			}
			want := vectorDump(example.result, example.second)
			if got := memoryDump(t, machine, 0, vectorMemoryEnd); got != want {
				t.Fatalf("unexpected vectors: got %q, want %q", got, want)
			}
			wantGuard := fmt.Sprintf("address,value\n%d,0\n", vectorMemoryEnd+1)
			if got := memoryDump(t, machine, vectorMemoryEnd+1, vectorMemoryEnd+1); got != wantGuard {
				t.Fatalf("program wrote past the vectors: %q", got)
			}
			assertFileBytes(t, filepath.Join("fixtures", example.name+".csv"), []byte(want))
		})
	}
}

func TestCLISubtractVectors(t *testing.T) {
	for _, example := range vectorExamples {
		t.Run(example.name, func(t *testing.T) {
			directory := t.TempDir()
			binaryPath := filepath.Join(directory, example.name+".bin")
			dumpPath := filepath.Join(directory, example.name+".csv")
			args := []string{"-input", filepath.Join("fixtures", example.name+".json"), "-output", binaryPath}
			var stderr bytes.Buffer
			if code := cli.Run(args, io.Discard, &stderr); code != successExitCode || stderr.Len() != 0 {
				t.Fatalf("assembler exit code %d: %s", code, &stderr)
			}
			args = []string{"-input", binaryPath, "-output", dumpPath, "-start", "0", "-end", fmt.Sprint(vectorMemoryEnd)}
			if code := cli.RunInterpreter(args, &stderr); code != successExitCode || stderr.Len() != 0 {
				t.Fatalf("interpreter exit code %d: %s", code, &stderr)
			}
			want, err := os.ReadFile(filepath.Join("fixtures", example.name+".csv"))
			if err != nil {
				t.Fatal(err)
			}
			assertFileBytes(t, dumpPath, want)
		})
	}
}

func vectorDump(result, second [vectorLength]uint32) string {
	var output bytes.Buffer
	fmt.Fprintln(&output, "address,value")
	for index, value := range result {
		fmt.Fprintf(&output, "%d,%d\n", index, value)
	}
	for index, value := range second {
		fmt.Fprintf(&output, "%d,%d\n", vectorLength+index, value)
	}
	return output.String()
}
