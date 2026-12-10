package interpreter

import (
	"errors"
	"fmt"
)

const subtractionOperands = 2

func (machine *Machine) subtract() error {
	if len(machine.stack) < subtractionOperands {
		return errors.New("sub requires a value and a memory address on the stack")
	}
	top := len(machine.stack) - 1
	address := machine.stack[top]
	if address >= uint32(MemorySize) {
		return fmt.Errorf("sub address %d is outside data memory 0..%d", address, MemorySize-1)
	}
	machine.stack[top-1] = machine.data[address] - machine.stack[top-1]
	machine.stack = machine.stack[:top]
	return nil
}
