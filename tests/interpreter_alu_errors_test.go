package tests

import (
	"fmt"
	"testing"

	"kf3/src/assembler"
	"kf3/src/interpreter"
)

func TestMachineSubtractRequiresTwoStackElements(t *testing.T) {
	cases := []assembler.Program{
		{{"A": assembler.OpcodeSubtract}},
		{{"A": assembler.OpcodeLoadConstant}, {"A": assembler.OpcodeSubtract}},
		{
			{"A": assembler.OpcodeLoadConstant, "B": 7},
			{"A": assembler.OpcodeLoadConstant},
			{"A": assembler.OpcodeSubtract},
			{"A": assembler.OpcodeSubtract},
		},
	}
	for _, program := range cases {
		machine := newMachine(t, program)
		index := len(program)
		want := fmt.Sprintf("instruction %d (byte %d): sub requires a value and a memory address on the stack",
			index, (index-1)*assembler.InstructionSize)
		for attempt := 0; attempt < executionAttempts; attempt++ {
			if err := machine.Run(); err == nil || err.Error() != want {
				t.Fatalf("expected %q, got %v", want, err)
			}
			if got := memoryDump(t, machine, 0, 1); got != "address,value\n0,0\n1,0\n" {
				t.Fatalf("sub changed memory: %q", got)
			}
		}
	}
}

func TestMachineInvalidSubtractAddressPreservesState(t *testing.T) {
	for _, address := range []uint32{uint32(interpreter.MemorySize), assembler.MaxConstant} {
		program := assembler.Program{
			{"A": assembler.OpcodeLoadConstant, "B": 46},
			{"A": assembler.OpcodeLoadConstant},
			{"A": assembler.OpcodeWriteMemory},
			{"A": assembler.OpcodeLoadConstant, "B": 7},
			{"A": assembler.OpcodeLoadConstant, "B": address},
			{"A": assembler.OpcodeSubtract},
		}
		machine := newMachine(t, program)
		want := fmt.Sprintf("instruction 6 (byte 20): sub address %d is outside data memory 0..%d",
			address, interpreter.MemorySize-1)
		for attempt := 0; attempt < executionAttempts; attempt++ {
			if err := machine.Run(); err == nil || err.Error() != want {
				t.Fatalf("expected %q, got %v", want, err)
			}
			if got := memoryDump(t, machine, 0, 1); got != "address,value\n0,46\n1,0\n" {
				t.Fatalf("invalid sub changed memory: %q", got)
			}
		}
	}
}

func TestMachineSubtractRejectsWrappedAddress(t *testing.T) {
	program := assembler.Program{
		{"A": assembler.OpcodeLoadConstant, "B": 7},
		{"A": assembler.OpcodeLoadConstant, "B": 1},
		{"A": assembler.OpcodeLoadConstant},
		{"A": assembler.OpcodeSubtract},
		{"A": assembler.OpcodeSubtract},
	}
	machine := newMachine(t, program)
	want := "instruction 5 (byte 16): sub address 4294967295 is outside data memory 0..131071"
	for attempt := 0; attempt < executionAttempts; attempt++ {
		if err := machine.Run(); err == nil || err.Error() != want {
			t.Fatalf("expected %q, got %v", want, err)
		}
	}
}
