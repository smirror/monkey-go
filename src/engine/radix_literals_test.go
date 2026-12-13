package engine

import "testing"

func TestRadixLiteralsUseExistingNumericRules(t *testing.T) {
	s:=NewSession(Options{Typed:true})
	executeTypedWant(t,s,"let a:u8=0xff; a","255")
	executeTypedWant(t,s,"let b:i8=-0x80; b","-128")
	executeTypedWant(t,s,"let w:u128=0xffff_ffff_ffff_ffff_ffff_ffff_ffff_ffff; w","340282366920938463463374607431768211455")
	executeTypedWant(t,s,"let m:i128=-0x8000_0000_0000_0000_0000_0000_0000_0000; m","-170141183460469231731687303715884105728")
	executeTypedWant(t,s,"const n:u32=0b10_1010; n","42")
	executeTypedWant(t,s,"let v:f32=1_2.5e-1; v==f32(1.25)","true")
	executeTypedWant(t,s,"match 42 { 0x2a=>true, _=>false }","true")
	executeTypedWant(t,s,"type Count=u8; let x:Count=0x2a; u8(x)","42")
	executeTypedWant(t,s,"let arr:Array[u16]=[0xFF,0b10,0o52]; arr[2]","42")
	typedFailureWant(t,s,"let bad:u8=0x100","out of range")
	typedFailureWant(t,s,"let bad:i8=-0x81","out of range")
	typedFailureWant(t,s,"0x1_0000_0000_0000_0000","provide a wider integer type")
}
