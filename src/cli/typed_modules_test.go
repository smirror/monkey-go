package cli

import (
	"strings"
	"testing"
)

func TestCheckTypedModulesWithoutExecuting(t *testing.T) {
	dir:=t.TempDir()
	putModule(t,dir,"lib.mk",`print("init"); fn add(x:i64){x+40}; {"add":add}`)
	main:=putModule(t,dir,"main.mk",`let m=import("lib.mk"); print(m.add(2))`)
	code,out,errOut:=invoke([]string{"check","--types","--module-root",dir,main},"")
	if code!=ExitOK || out!="" || errOut!="" {t.Fatalf("check: %d %q %q",code,out,errOut)}
	checkFileCommand(t,[]string{"run","--types","--module-root",dir,main},"init\n42\n")
	bad:=putModule(t,dir,"bad.mk",`print(import("lib.mk").add("bad"))`)
	code,out,errOut=invoke([]string{"check","--module-root",dir,"--types",bad},"")
	if code!=ExitFailure || out!="" || !strings.Contains(errOut,"cannot assign") {t.Fatalf("check failure: %d %q %q",code,out,errOut)}
}
