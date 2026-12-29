// Package bytecode defines the first version of Monkey's stack instructions.
package bytecode

import (
	"encoding/binary"
	"fmt"
)

const Version = 1
const InstructionWidth = 5

type Opcode uint8

const (
	Constant Opcode = iota + 1
	Pop
	Load
	Store
	Binary
	Negate
	Not
	Jump
	JumpFalse
	JumpTrue
	Array
	Index
	Halt
	Return
	CheckHashKey
	HashMap
	JumpBack
	LoopEnter
	LoopReset
	LoopLeave
	Range
	ForEnter
	ForNext
	Call
	Convert
	Bind
	Reserve
	MakeClosure
	CallValue
	MakeTemplate
	Specialize
	BuiltinValue
	Print
	Arguments
	Tuple
	Destructure
	RecordNew
	RecordField
	RecordCapture
	RecordCommit
	CollectionMember
	LoadRootMethod
	EnumNew
	MatchPattern
	MatchFail
	DynamicPack
	DynamicResolve
	UpdateBegin
	UpdateField
	UpdateIndex
	UpdateCommit
	Input
	ModuleImport
	ModuleFinish
	LoadRootValue
	ReadFile
	WriteFile
	Complement
	Matrix
	NumericParser
	BindOwner
	ResolveGeneric
	InputStream
	Sequence
	IndexStart
	IndexGuard
	IndexAdvance
	UpdateDense
	Propagate
	ReadBytes
	WriteBytes
	HostCallI64
	SliceGuard
	OpDeferEnter
	OpDeferLeave
	OpDefer
)

type Instruction struct {
	Op  Opcode
	Arg uint32
}

// Version 1 uses a one-byte opcode and a little-endian uint32 operand.
// Jump operands are absolute instruction indices, not byte offsets.
func Encode(instructions []Instruction) ([]byte, error) {
	out := make([]byte, 0, len(instructions)*InstructionWidth)
	for _, inst := range instructions {
		if err := inst.validate(); err != nil {
			return nil, err
		}
		out = append(out, byte(inst.Op))
		out = binary.LittleEndian.AppendUint32(out, inst.Arg)
	}
	return out, nil
}

func Decode(data []byte, pc int) (Instruction, error) {
	if pc < 0 || pc >= len(data)/InstructionWidth {
		return Instruction{}, fmt.Errorf("instruction index out of bounds: %d", pc)
	}
	offset := pc * InstructionWidth
	inst := Instruction{Op: Opcode(data[offset]), Arg: binary.LittleEndian.Uint32(data[offset+1:])}
	return inst, inst.validate()
}

func (i Instruction) validate() error {
	switch i.Op {
	case Constant, Load, Store, Jump, JumpFalse, JumpTrue, Array, Matrix, HashMap, JumpBack, LoopEnter, LoopReset, LoopLeave, Range, ForEnter, ForNext, Call, Convert, Bind, Reserve, MakeClosure, CallValue, MakeTemplate, Specialize, BuiltinValue, Print, Tuple, Destructure, RecordNew, RecordField, RecordCapture, RecordCommit, CollectionMember, LoadRootMethod, EnumNew, MatchPattern, DynamicPack, DynamicResolve, UpdateBegin, UpdateField, UpdateIndex, UpdateCommit, Input, ModuleImport, ModuleFinish, LoadRootValue, NumericParser, BindOwner, ResolveGeneric, Sequence, IndexStart, IndexGuard, UpdateDense, SliceGuard:
		return nil
	case Binary:
		if _, ok := BinarySymbol(i.Arg); ok {
			return nil
		}
		return fmt.Errorf("unknown binary operator %d", i.Arg)
	case Pop, Negate, Not, Index, Halt, Return, CheckHashKey, Arguments, MatchFail, ReadFile, WriteFile, ReadBytes, WriteBytes, HostCallI64, Complement, InputStream, IndexAdvance, Propagate, OpDeferEnter, OpDeferLeave, OpDefer:
		if i.Arg == 0 {
			return nil
		}
		return fmt.Errorf("unexpected operand for opcode %d", i.Op)
	default:
		return fmt.Errorf("unknown opcode %d", i.Op)
	}
}

// Both dimensions fit in 16 bits because a literal fits on the VM stack.
func MatrixOperand(rows, cols int) uint32 {
	return uint32(rows)<<16 | uint32(cols)
}

func MatrixShape(arg uint32) (uint32, uint32) {
	return arg >> 16, arg & 0xffff
}

var binarySymbols = [...]string{"+", "-", "*", "/", "%", "==", "!=", "<", ">", "<=", ">=", "&", "|", "^", "<<", ">>"}

func BinaryOperand(symbol string) (uint32, bool) {
	for i, candidate := range binarySymbols {
		if candidate == symbol {
			return uint32(i), true
		}
	}
	return 0, false
}

func BinarySymbol(operand uint32) (string, bool) {
	if operand >= uint32(len(binarySymbols)) {
		return "", false
	}
	return binarySymbols[operand], true
}
