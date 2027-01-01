// SPDX-License-Identifier: Apache-2.0

package main

import (
	"testing"

	"github.com/NVIDIA/fission/v4"
	"golang.org/x/sys/unix"
)

func TestDoStatFS(t *testing.T) {
	out, errno := globals.DoStatFS(&fission.InHeader{NodeID: 1})
	if errno != 0 || out == nil {
		t.Fatalf("DoStatFS returned (%v, %v)", out, errno)
	}

	want := fission.KStatFS{BSize: attrBlkSize, NameLen: unix.NAME_MAX, FRSize: attrBlkSize}
	if out.KStatFS != want {
		t.Errorf("KStatFS = %+v, want %+v", out.KStatFS, want)
	}
}
