package conformance

import (
	"strings"
	"testing"
)

const mathModule = `let math=import("std:math");`
const bytesModule = `let b=import("std:bytes");`
const csvModule = `let csv=import("std:csv");`

func TestStandardMath(t *testing.T) {
	checkValue(t, mathModule+`let f=math.sqrt; [0.0,4.0,9.0].map(f)`, "[Ok(0.0), Ok(2.0), Ok(3.0)]")
	checkValue(t, mathModule+`(math.pow(2.0,8.0),math.sin(0.0),math.cos(0.0),math.tan(0.0),math.log(1.0))`, "(Ok(256.0), Ok(0.0), Ok(1.0), Ok(0.0), Ok(0.0))")
	checkValue(t, mathModule+`(math.sqrt(-1.0),math.log(0.0),math.pow(-2.0,0.5),math.pow(0.0,-1.0),math.pow(1e308,2.0))`, "(Err(domain), Err(domain), Err(domain), Err(domain), Err(overflow))")
	checkValue(t, mathModule+`let n:f32=9.0;let mathSqrt=fn(x){x};(mathSqrt(42),math.sqrt(f64(n)))`, "(42, Ok(3.0))")
}

func TestStandardMathEdges(t *testing.T) {
	checkValue(t, mathModule+`(math.pow(0.0,0.0),math.pow(1e-308,2.0),math.sqrt(-0.0),math.pow(-2.0,3.0))`, "(Ok(1.0), Ok(0.0), Ok(-0.0), Ok(-8.0))")
	checkValue(t, mathModule+`let v:u64=9007199254740993;math.pow(f64(v),1.0)`, "Ok(9.007199254740992e+15)")
	got := compareChecked(t, mathModule+`math.sqrt(1e308*1e308)`)
	if len(got.Diagnostics) != 1 || !strings.Contains(got.Diagnostics[0].Message, "non-finite float value") {
		t.Fatal(got)
	}
}

func TestStandardBytes(t *testing.T) {
	checkValue(t, bytesModule+`(b.u32LE(305419896),b.u32BE(305419896),b.readU32LE(b.u32LE(4294967295)),b.readU32BE([0,0,0,42]))`, "([120, 86, 52, 18], [18, 52, 86, 120], Some(4294967295), Some(42))")
	checkValue(t, bytesModule+`(b.readU32LE([]),b.readU32BE([1,2,3,4,5]),b.decodeUTF8([255]),b.encodeUTF8("🐒"))`, "(None, None, Err(invalid_utf8), Ok([240, 159, 144, 146]))")
	checkValue(t, bytesModule+`let mut a=b.u32BE(7);let copy=a;a[3]=9;(b.readU32BE(copy),b.readU32BE(a))`, "(Some(7), Some(9))")
	checkValue(t, bytesModule+`fn digest(s:String)->Result<String,String>{b.sha256(b.encodeUTF8(s)?)};digest("abc")`, "Ok(ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad)")
	checkValue(t, bytesModule+`fn round(s:String)->Result<String,String>{b.decodeUTF8(b.encodeUTF8(s)?)};round("あ🐒x")`, "Ok(あ🐒x)")
}

func TestStandardCSV(t *testing.T) {
	checkValue(t, csvModule+`csv.decode("a,b\r\n\"x,y\",\"a\r\nb\"\r\n")`, "Ok([[a, b], [x,y, a\nb]])")
	checkValue(t, csvModule+`fn round(xs:Array<Array<String>>)->Result<Array<Array<String>>,String>{csv.decode(csv.encode(xs)?)}
		let rows=[["先頭"],[""],["a,b"],["x\"y"],["z\nx"]];round(rows)==csv.decode("\"先頭\"\n\"\"\n\"a,b\"\n\"x\"\"y\"\n\"z\nx\"\n")`, "true")
	checkValue(t, csvModule+`(csv.encode([[]]),csv.encode([["x"],["y","z"]]),csv.decode("\"oops"),csv.decode("a,b\nc\n"))`, "(Err(row_width), Err(row_width), Err(invalid_csv), Err(row_width))")
	checkValue(t, csvModule+`(csv.encode([]),csv.decode(""),csv.decode("\n\na\n\n"))`, "(Ok(), Ok([]), Ok([[a]]))")
}

func TestStandardDataDiagnostics(t *testing.T) {
	for _, source := range []string{
		mathModule + `mathSqrt(4.0)`, mathModule + `math.mathSqrt(4.0)`, mathModule + `math.pow(4.0)`,
		mathModule + `let n:f32=1.0;math.sqrt(n)`, mathModule + `let n:i64=4;math.sqrt(n)`,
		bytesModule + `b.decodeUTF8([256])`, bytesModule + `b.sha256("x")`,
		csvModule + `csv.encode([["x",1]])`, csvModule + `csv.decode(0)`,
	} {
		got := compareChecked(t, "print(1);"+source)
		if len(got.Diagnostics) == 0 || got.Stdout != "" {
			t.Errorf("%s: %+v", source, got)
		}
	}
}

func TestStandardFileBoundaries(t *testing.T) {
	checkValue(t, `let fs=import("std:fs");let load=fs.readBytes;(load("x"),fs.writeBytes("x",[42]))`, "(Err(permission_denied), Err(permission_denied))")
	checkValue(t, `fn fsReadBytes(x:i64){x+1};fsReadBytes(41)`, "42")
	for _, call := range []string{`fs.readBytes(1)`, `fs.writeBytes("x",[256])`, `fs.writeBytes("x",[i64(2)])`, `fsReadBytes("x")`, `fs.fsWriteBytes("x",[0])`} {
		got := compareChecked(t, `print("hidden");let fs=import("std:fs");`+call)
		if len(got.Diagnostics) == 0 || got.Stdout != "" {
			t.Fatal(call, got)
		}
	}
}
