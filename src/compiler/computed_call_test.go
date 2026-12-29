package compiler_test

import "testing"

func TestComputedTypeApplication(t *testing.T) {
	for _, source := range []string{
		`fn make() -> fn<T>(T)->T { fn<U>(x: U) -> U { x } }
let fns = (make(), make());
((make())<String>("a"), fns[0]<i64>(42))`,
		`fn make<T>(x:T)->fn<U>(U)->T{fn<V>(y:V)->T{x}};make<i64>(42)<String>("a")`,
		`fn make()->fn<T>(lazy T)->T{fn<V>(lazy y:V)->V{y}};make()<i64>(42)`,
		`fn make()->fn<T>(T)->T{fn<V>(y:V)->V{y}};make()<Array<i64>>([1])`,
	} {
		assertDestructureParity(t, source)
	}
}
