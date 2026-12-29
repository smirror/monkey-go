package verify_test

import (
	"monkey-go/src/verify"
	"testing"
)

const (
	unionNumbers = `struct Tree{children:Array<Tree|u8>|Array<i64>};fn f(){
		let n:u8=255;let x:Array<Tree|u8>=[n,n];`
	unionArray = `struct Tree{children:Array<Tree>|Array<i64>};fn f(){
		let x:Array<Tree>=[];let y:Array<i64>=[];let leaf=Tree{children:x};`
	unionMatrix = `struct Tree{children:Matrix<Tree>|Matrix<i64>};fn f(){
		let xs:Array<Tree>=[];let ys:Array<i64>=[];
		let y=ys.reshape([0,3]).unwrapOr([1;]);let x=xs.reshape([0,3]).unwrapOr([Tree{children:y};]);`
	unionTensor = `struct Tree{children:Tensor<Tree>|Tensor<i64>};fn f(){
		let xs:Array<Tree>=[];let ys:Array<i64>=[];let x:Tensor<Tree>=xs;let y:Tensor<i64>=ys;`
	unionMap = `struct Tree{children:HashMap<Bool,Tree>|HashMap<String,Tree>};fn f(){
		let x:HashMap<Bool,Tree>={};let y:HashMap<String,Tree>={};let leaf=Tree{children:x};`
)

var unionStorageCases = []struct {
	name, prefix, left, right string
	equal                     bool
}{
	{"empty list and sequence", unionArray, `x`, `y`, true},
	{"nonempty list and sequence", unionArray, `[leaf]`, `[1]`, false},
	{"empty matrix", unionMatrix, `x`, `y`, true},
	{"zero volume different shape", unionMatrix, `x`, `ys.reshape([3,0]).unwrapOr([1;])`, false},
	{"nonempty matrix", unionMatrix, `[Tree{children:x};]`, `[1;]`, false},
	{"empty tensor", unionTensor, `x`, `y`, true},
	{"nonempty tensor", unionTensor + `let u:Tensor<Tree>=[Tree{children:x}];let v:Tensor<i64>=[1];`, `u`, `v`, false},
	{"empty pair and ordered map", unionMap, `x`, `y`, true},
	{"present false", unionMap, `{false:leaf}`, `y`, false},
	{"present true", unionMap, `{true:leaf}`, `y`, false},
	{"present string", unionMap, `x`, `{"":leaf}`, false},
	{"disjoint keys", unionMap, `{false:leaf}`, `{"false":leaf}`, false},
	{"stored absence", `struct Tree{children:HashMap<Bool,Option<Tree>>|HashMap<Bool,Option<i64>>};fn f(){
		let x:HashMap<Bool,Option<Tree>>={true:none()};let y:HashMap<Bool,Option<i64>>={true:none()};`, `x`, `y`, true},
	{"list and sequence numeric", unionNumbers, `x`, `[255,255]`, true},
	{"second item differs", unionNumbers, `x`, `[255,254]`, false},
	{"two lists", `struct Tree{children:Array<Tree|u8>|Array<Tree|i64>};fn f(){
		let n:u8=255;let x:Array<Tree|u8>=[n];let y:Array<Tree|i64>=[255];`, `x`, `y`, true},
	{"shorter sequence", unionNumbers, `x`, `[255]`, false},
	{"shorter list", unionNumbers, `x`, `[255,255,255]`, false},
	{"nested equal", unionArray, `[leaf]`, `[Tree{children:y}]`, true},
	{"pair and array different membership", `struct Tree{children:HashMap<Bool,Option<Tree>>|HashMap<Bool,Option<i64>>};fn f(){
		let x:HashMap<Bool,Option<Tree>>={true:none()};let y:HashMap<Bool,Option<i64>>={false:none()};`, `x`, `y`, false},
	{"two pairs", `struct Tree{children:HashMap<Bool,Tree|u8>|HashMap<Bool,Tree|i64>};fn f(){
		let n:u8=255;let x:HashMap<Bool,Tree|u8>={false:n};let y:HashMap<Bool,Tree|i64>={false:255};`, `x`, `y`, true},
	{"pair payload", `struct Tree{children:HashMap<Bool,Tree|u8>|HashMap<Bool,i64>};fn f(){
		let n:u8=255;let x:HashMap<Bool,Tree|u8>={false:n};let y:HashMap<Bool,i64>={false:254};`, `x`, `y`, false},
	{"defined key", `type Flag Bool;struct Tree{children:HashMap<Flag,Tree>|HashMap<Bool,Tree>};fn f(){
		let m:HashMap<Flag,Tree>={};let leaf=Tree{children:m};`, `{Flag(true):leaf}`, `{true:leaf}`, false},
	{"nested map list", `struct Tree{children:Array<HashMap<Bool,Option<Tree>>>|Array<HashMap<Bool,Option<i64>>>};fn f(){
		let x:Array<HashMap<Bool,Option<Tree>>>=[{false:none()}];let y:Array<HashMap<Bool,Option<i64>>>=[{false:none()}];`, `x`, `y`, true},
	{"tuples with different arities", `struct Tree{children:Array<Tuple<Tree,i64>>|Array<Tuple<i64,i64,i64>>};fn f(){
		let y=[(1,2,3)];let x=[(Tree{children:y},3)];`, `x`, `y`, false},
	{"nested option and none", `struct Tree{children:Array<Option<Tree>>|Array<None>};fn f(){
		let x:Array<Option<Tree>>=[none()];let y:Array<None>=[none()];`, `x`, `y`, true},
	{"matrix elements", `struct Tree{children:Matrix<Option<Tree>>|Matrix<Option<i64>>};fn f(){
		let x:Matrix<Option<Tree>>=[none(),none();];let y:Matrix<Option<i64>>=[none(),none();];`, `x`, `y`, true},
	{"tensor signed zero", `struct Tree{children:Tensor<Tree|f64>|Tensor<i64>};fn f(){
		let data:Array<Tree|f64>=[-0.0];let x:Tensor<Tree|f64>=data;let y:Tensor<i64>=[0];`, `x`, `y`, true},
	{"tensor different shape", `struct Tree{children:Tensor<Option<Tree>>|Tensor<Option<i64>>};fn f(){
		let x:Tensor<Option<Tree>>=[none(),none();];let y:Tensor<Option<i64>>=[none();none()];`, `x`, `y`, false},
	{"ordered and ordinary", `struct Tree{children:HashMap<String,Option<Tree>>|HashMap<String,Option<i64>>};fn f(){
		let x:HashMap<String,Option<Tree>>={"k":none()};let y:HashMap<String,Option<i64>>={"k":none()};`, `x`, `y`, true},
	{"ordered and ordinary extra key", `struct Tree{children:HashMap<i64,Option<Tree>>|HashMap<u8,Option<i64>>};fn f(){
		let x:HashMap<i64,Option<Tree>>={255:none(),256:none()};let y:HashMap<u8,Option<i64>>={255:none()};`, `x`, `y`, false},
	{"ordinary map extra key", `struct Tree{children:HashMap<String,Option<Tree>>|HashMap<String,Option<i64>>};fn f(){
		let x:HashMap<String,Option<Tree>>={"k":none()};let y:HashMap<String,Option<i64>>={"k":none(),"m":none()};`, `x`, `y`, false},
	{"ordered maps", `struct Tree{children:HashMap<i64,Tree>|HashMap<u8,Tree>};fn f(){
		let m:HashMap<i64,Tree>={};let leaf=Tree{children:m};let x:HashMap<i64,Tree>={255:leaf};let y:HashMap<u8,Tree>={255:leaf};`, `x`, `y`, true},
}

// For each concrete pair, the true claim must be UNSAT and its opposite
// SAT. Check both argument orders, including the sequence on the left.
var unionClaims = []struct {
	name, expr string
	equal      bool
}{
	{"equal", `a==b && b==a`, true},
	{"unequal", `a!=b && b!=a`, false},
}

func TestRecursiveUnionStorage(t *testing.T) {
	for _, tc := range unionStorageCases {
		t.Run(tc.name, func(t *testing.T) {
			prefix := tc.prefix + `let a=Tree{children:` + tc.left + `};let b=Tree{children:` + tc.right + `};`
			for _, claim := range unionClaims {
				t.Run(claim.name, func(t *testing.T) {
					want := verify.Verified
					if tc.equal != claim.equal {
						want = verify.Failed
					}
					source := prefix + claim.expr + `}`
					q := build(t, source, verify.Options{Function: "f", Prove: true})
					checkLookupReplay(t, source+`; f()`, want)
					t.Run("Z3", func(t *testing.T) { checkQuery(t, q, want) })
				})
			}
		})
	}
}
