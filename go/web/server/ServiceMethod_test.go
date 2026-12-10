package server

import (
	"testing"

	"github.com/saichler/l8types/go/ifs"
)

func TestServiceMethodOverride(t *testing.T) {
	if methodOf("ChatMsg", 81) != Method {
		t.Fatalf("no override: got %v, want the default %v", methodOf("ChatMsg", 81), Method)
	}
	SetServiceMethod("ChatMsg", 81, ifs.M_Proximity)
	defer delete(serviceMethods, serviceKey("ChatMsg", 81))
	if methodOf("ChatMsg", 81) != ifs.M_Proximity {
		t.Fatalf("override: got %v, want M_Proximity", methodOf("ChatMsg", 81))
	}
	if methodOf("Employee", 30) != Method || methodOf("ChatMsg", 82) != Method {
		t.Fatal("override leaked to another service")
	}
}
