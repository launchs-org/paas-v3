package model

import (
	"reflect"
	"testing"

	"github.com/launchs-org/paas-v3/src/runtime"
)

// TestTemplate_Overlay は、ひな形が大きさとボリュームの名前を持たず、重ねるときに今のものを保つことを確かめる。
func TestTemplate_Overlay(test *testing.T) {
	current := runtime.SpecInput{Image: "app:1", Resources: &runtime.Resources{CPUMillis: 500, MemoryMiB: 512},
		Mounts: []runtime.Mount{{Volume: "data", Path: "/data"}, {Volume: "old", Path: "/old"}}}
	template := Template(current)
	if template.Resources != nil || !reflect.DeepEqual(template.Mounts, []runtime.Mount{{Path: "/data"}, {Path: "/old"}}) {
		test.Fatalf("ひな形に大きさかボリュームの名前が残っています: %+v", template)
	}
	template.Image, template.Mounts = "app:2", []runtime.Mount{{Path: "/data"}, {Path: "/new"}}
	next := Overlay(template, current)
	if next.Image != "app:2" || next.Resources.MemoryMiB != 512 || !reflect.DeepEqual(next.Mounts, []runtime.Mount{{Volume: "data", Path: "/data"}}) {
		test.Fatalf("大きさとボリュームが保たれていません: %+v", next)
	}
	if current.Mounts[0].Volume != "data" {
		test.Fatal("元の Spec を書き換えています")
	}
}
