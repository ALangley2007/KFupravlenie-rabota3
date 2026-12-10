package tests

import (
	"fmt"
	"math"
	"testing"

	"kf3/src/assembler"
)

func TestMachineSubtractArithmetic(t *testing.T) {
	cases := []struct {
		name                 string
		left, right, address uint32
		want                 uint32
	}{
		{"positive", 46, 17, 95, 29},
		{"zero at first address", 46, 46, 0, 0},
		{"underflow at last address", 0, 1, assembler.MaxAddress, math.MaxUint32},
		{"maximum constant", assembler.MaxConstant, 0, 95, assembler.MaxConstant},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			machine := newMachine(t, subtractionProgram(tc.left, tc.right, tc.address))
			if err := machine.Run(); err != nil {
				t.Fatal(err)
			}
			want := fmt.Sprintf("address,value\n1,%d\n", tc.want)
			if got := memoryDump(t, machine, 1, 1); got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
			want = fmt.Sprintf("address,value\n%d,%d\n", tc.address, tc.left)
			if got := memoryDump(t, machine, int(tc.address), int(tc.address)); got != want {
				t.Fatalf("sub changed its memory operand: got %q, want %q", got, want)
			}
		})
	}
}

func subtractionProgram(left, right, address uint32) assembler.Program {
	return assembler.Program{
		{"A": assembler.OpcodeLoadConstant, "B": left},
		{"A": assembler.OpcodeLoadConstant, "B": address},
		{"A": assembler.OpcodeWriteMemory},
		{"A": assembler.OpcodeLoadConstant, "B": right},
		{"A": assembler.OpcodeLoadConstant, "B": address},
		{"A": assembler.OpcodeSubtract},
		{"A": assembler.OpcodeLoadConstant, "B": 1},
		{"A": assembler.OpcodeWriteMemory},
	}
}

func TestMachineSubtractPreservesLowerStackElements(t *testing.T) {
	program := assembler.Program{
		{"A": assembler.OpcodeLoadConstant, "B": 95},
		{"A": assembler.OpcodeLoadConstant, "B": 7},
		{"A": assembler.OpcodeLoadConstant},
		{"A": assembler.OpcodeSubtract},
		{"A": assembler.OpcodeLoadConstant, "B": 1},
		{"A": assembler.OpcodeWriteMemory},
		{"A": assembler.OpcodeLoadConstant},
		{"A": assembler.OpcodeWriteMemory},
	}
	machine := newMachine(t, program)
	if err := machine.Run(); err != nil {
		t.Fatal(err)
	}
	want := "address,value\n0,95\n1,4294967289\n"
	if got := memoryDump(t, machine, 0, 1); got != want {
		t.Fatalf("unexpected stack effect: got %q, want %q", got, want)
	}
}

func TestMachineSubtractChainedUint32Operands(t *testing.T) {
	program := assembler.Program{
		{"A": assembler.OpcodeLoadConstant, "B": 1},
		{"A": assembler.OpcodeLoadConstant},
		{"A": assembler.OpcodeSubtract},
		{"A": assembler.OpcodeLoadConstant, "B": 1},
		{"A": assembler.OpcodeWriteMemory},
		{"A": assembler.OpcodeReadMemory, "B": 1},
		{"A": assembler.OpcodeLoadConstant},
		{"A": assembler.OpcodeSubtract},
		{"A": assembler.OpcodeLoadConstant, "B": 2},
		{"A": assembler.OpcodeWriteMemory},
		{"A": assembler.OpcodeReadMemory, "B": 2},
		{"A": assembler.OpcodeLoadConstant, "B": 1},
		{"A": assembler.OpcodeSubtract},
		{"A": assembler.OpcodeLoadConstant, "B": 3},
		{"A": assembler.OpcodeWriteMemory},
	}
	machine := newMachine(t, program)
	if err := machine.Run(); err != nil {
		t.Fatal(err)
	}
	want := "address,value\n0,0\n1,4294967295\n2,1\n3,4294967294\n"
	if got := memoryDump(t, machine, 0, 3); got != want {
		t.Fatalf("unexpected uint32 arithmetic: got %q, want %q", got, want)
	}
}
