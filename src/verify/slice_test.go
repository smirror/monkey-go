package verify_test

import (
	"monkey-go/src/verify"
	"testing"
)

func TestIndexedAndMatrixSlices(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   verify.Status
	}{
		{`fn f(){[[1]][0][:]==[1] && [[1]][0][1:]==[1][:0]}`, verify.Verified},
		{`fn f(i:i64){let a=[[1]];a[i][:]==a[i]}`, verify.Verified},
		{`fn f(){[[1]][2][1/0:]==none() && ["a"][1][:1/0]==none()}`, verify.Verified},
		{`fn f(){[[1]][0][1/0:]==none()}`, verify.Failed},
		{`fn f(){[[1]][1/0][:]==none()}`, verify.Failed},
		{`fn f(){["a💠猿"][0][-2:]=="💠猿" && "a"[0][1:]==""}`, verify.Verified},
		{`fn f(){let a={true:[1,2]};a[true][1:]==[2] && a[false][1/0:]==none()}`, verify.Verified},
		{`fn f(){let a=([1],"a");a[4][1/0:]==none()}`, verify.Verified},
		{`fn f(){[1,2,3;4,5,6][:,1:]==[2,3;5,6]}`, verify.Verified},
		{`fn f(){let m=[1,2,3;4,5,6];m[-1:,1:].toArray()==[[5,6]] && m[:-1,0:1].size()==1}`, verify.Verified},
		{`fn f(){let m=[1,2;3,4];m[1:0,:].shape()==[0,2] && m[:,1:0].shape()==[2,0]}`, verify.Verified},
		{`fn f(){[1,2;3,4][99:,1/0:].size()==0}`, verify.Failed},
		{`fn f(){[1,2;3,4][-9223372036854775808:1,-1:9223372036854775807].flatten()==[2]}`, verify.Verified},
		{`fn f(){let m=[1,2;3,4];m[1:,:][:,:1].flatten()==[3] && m.flatten()==[1,2,3,4]}`, verify.Verified},
		{`fn f(){[1,2;3,4][:,:1].flatten()==[1,2]}`, verify.Failed},
		{`fn f(i:i64){[1,2;3,4][i:i,:].shape()==[0,2]}`, verify.Verified},
		{`fn f(m:Matrix<i64>){m[:,:].shape()==m.shape()}`, verify.Verified},
		{`fn f(){let ms=[[1,2;3,4]];ms[1][:,1/0:]==none() && ms[0][:,1:]==[2;4]}`, verify.Verified},
	} {
		t.Run(tc.source, func(t *testing.T) {
			checkQuery(t, build(t, tc.source, verify.Options{Function: "f", Prove: true}), tc.want)
		})
	}
}

func TestIndexedSliceCutoff(t *testing.T) {
	const program = `fn loop()->i64{loop()};fn f(i:i64){[[1]][i][loop():]==none()};fn miss(i:i64){i==2}`
	opts := verify.Options{Function: "f", Prove: true, MaxRecursionDepth: 1}
	checkQuery(t, build(t, program, opts), verify.Failed)
	opts.Requires = "miss"
	checkQuery(t, build(t, program, opts), verify.Verified)
}
