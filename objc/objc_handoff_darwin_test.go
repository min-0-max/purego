// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

//go:build darwin && (amd64 || arm64)

package objc_test

import (
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/internal/handofftest"
	"github.com/ebitengine/purego/objc"
)

// Each form of a message passes through the call handoff: Send, the typed Send,
// SendSuper and the typed SendSuper.
func TestMessagesPassThroughTheCallHandoff(t *testing.T) {
	handofftest.SetupCount(purego.SyscallXAddress(), purego.Crosscall2Address())
	purego.SetHandoff(handofftest.CountCall(), handofftest.CountCallback())
	t.Cleanup(func() { purego.SetHandoff(0, 0) })

	// An instance of a private subclass of NSMutableArray, so that a message to
	// super finds hash in a superclass.
	class := objc.ID(objc.GetClass("NSMutableArray"))
	object := class.Send(objc.RegisterName("new"))
	t.Cleanup(func() { object.Send(objc.RegisterName("release")) })
	hash := objc.RegisterName("hash")
	for _, each := range []struct {
		name string
		send func()
	}{
		{"Send", func() { object.Send(hash) }},
		{"typed Send", func() { objc.Send[uint](object, hash) }},
		{"SendSuper", func() { object.SendSuper(hash) }},
		{"typed SendSuper", func() { objc.SendSuper[uint](object, hash) }},
	} {
		before := handofftest.ReadCounts().Calls
		each.send()
		if got := handofftest.ReadCounts().Calls - before; got != 1 {
			t.Errorf("%s passed %d calls through the call handoff, want 1", each.name, got)
		}
	}
}
